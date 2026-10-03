# Deploying Sealr on AWS EC2 with a Namecheap domain

This is the exact setup behind `https://dirtytanu.me`: one EC2 instance running Postgres, Sealr and Caddy with Docker Compose, plus a Namecheap Dynamic DNS updater that repoints the domain at the instance's public IP on every boot.

Follow the steps in order. Each one says what it does and why. Values in `<angle brackets>` are yours to fill in. **Never commit or paste real secrets anywhere.**

## What you end up with

```
Internet ──443/80──▶ Caddy (TLS, Let's Encrypt) ──edge network──▶ Sealr :8080 ──internal network──▶ Postgres
                                                     ▲
                       /opt/sealr/secrets/* (root-only files, mounted read-only)
```

- **Caddy** terminates HTTPS and renews certificates automatically.
- **Sealr** runs as a non-root user on a read-only filesystem, with every Linux capability dropped.
- **Postgres** is on an internal network with no route to the internet.
- **Secrets** are files readable only by the container that needs them. They are never stored in `.env` or environment variables.
- **`namecheap-ddns`** points the domain at the instance 30 seconds after boot and checks again every 15 minutes.

## 1. Launch the instance

| Setting | Value used | Notes |
|---|---|---|
| AMI | Amazon Linux 2023, x86_64 | The commands below use `dnf`. |
| Type | 2 vCPU, 1 GB RAM (e.g. `t3.micro`) | Enough for about 10 users. Larger teams: see `.env.example`. |
| Disk | 8 GB gp3 | Data uses well under 1 GB. Docker images and build cache take the rest. |
| Key pair | `sealr-key.pem` | Save it to `~/.ssh/` and run `chmod 600 ~/.ssh/sealr-key.pem`. |

Inbound rules in the security group:

| Port | Source | Why |
|---|---|---|
| 22/tcp | **your IP only** | SSH. Never leave it open to `0.0.0.0/0`. |
| 443/tcp and 443/udp | `0.0.0.0/0` | HTTPS and HTTP/3. |
| 80/tcp | `0.0.0.0/0` | Recommended. See [Do I need port 80?](#do-i-need-port-80). |

Connect:

```sh
ssh -i ~/.ssh/sealr-key.pem ec2-user@<public-ip>
```

All remaining commands run **on the server** unless noted.

## 2. Add swap

1 GB of RAM is not enough to build the image (`npm run build` and `go build`). 2 GB of swap avoids out-of-memory kills. Swap never holds Sealr's keys, which stay in locked (`mlock`) memory.

```sh
sudo dd if=/dev/zero of=/swapfile bs=1M count=2048 status=none
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
echo "/swapfile none swap sw 0 0" | sudo tee -a /etc/fstab
free -m          # Swap: 2047
```

## 3. Install Docker, Compose and Buildx

Amazon Linux ships Docker but not the Compose or Buildx plugins, so install them from their GitHub releases.

```sh
sudo dnf install -y docker
sudo systemctl enable --now docker          # also starts Docker on every boot
sudo usermod -aG docker ec2-user            # optional; takes effect at next login

d=/usr/local/lib/docker/cli-plugins
sudo mkdir -p $d
sudo curl -fsSL -o $d/docker-compose \
  https://github.com/docker/compose/releases/latest/download/docker-compose-linux-x86_64
bx=$(curl -fsSL https://api.github.com/repos/docker/buildx/releases/latest \
  | grep -o '"tag_name": *"[^"]*"' | cut -d'"' -f4)
sudo curl -fsSL -o $d/docker-buildx \
  https://github.com/docker/buildx/releases/download/$bx/buildx-$bx.linux-amd64
sudo chmod +x $d/docker-compose $d/docker-buildx

docker --version && docker compose version && docker buildx version
```

## 4. Point the domain at the instance automatically (Namecheap DDNS)

Without an Elastic IP, an EC2 instance gets a new public IP every time it is stopped and started. This step makes the server update its own DNS record whenever it boots.

### 4a. Enable Dynamic DNS in Namecheap

1. Open Namecheap, go to **Domain List**, click **Manage** next to your domain and open **Advanced DNS**.
2. The domain must use **Namecheap BasicDNS** (nameservers `dns1/dns2.registrar-servers.com`).
3. Under **Dynamic DNS**, switch it on and copy the **Dynamic DNS Password**. Treat it like any other password. If it ever leaks, regenerate it on the same page.

### 4b. Store the password (root-only)

```sh
sudo install -m 600 -o root -g root /dev/null /etc/namecheap-ddns.env
sudo nano /etc/namecheap-ddns.env
```

```sh
# Namecheap Dynamic DNS (Advanced DNS > Dynamic DNS). Root-only.
DDNS_DOMAIN=<your-domain>          # e.g. dirtytanu.me
# Comma-separated hosts: @ is the bare domain, e.g. "@,www".
DDNS_HOSTS=@
DDNS_PASSWORD=<dynamic-dns-password>
```

### 4c. The update script

`sudo nano /usr/local/bin/namecheap-ddns`, then `sudo chmod 755 /usr/local/bin/namecheap-ddns`:

```bash
#!/bin/bash
# Points Namecheap DNS records at this instance's public IP.
set -euo pipefail
. /etc/namecheap-ddns.env

# Public IP from EC2 instance metadata (IMDSv2), falling back to an echo service.
token=$(curl -fsS -m 5 -X PUT http://169.254.169.254/latest/api/token \
  -H "X-aws-ec2-metadata-token-ttl-seconds: 60" || true)
ip=$(curl -fsS -m 5 -H "X-aws-ec2-metadata-token: $token" \
  http://169.254.169.254/latest/meta-data/public-ipv4 || curl -fsS -m 5 https://checkip.amazonaws.com)
ip=$(echo "$ip" | tr -d "[:space:]")
[[ $ip =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "could not determine public IP" >&2; exit 1; }

IFS=, read -ra hosts <<< "$DDNS_HOSTS"
status=0
for host in "${hosts[@]}"; do
  # Pass the URL on stdin so the password never shows up in the process list.
  resp=$(curl -fsS -m 15 --retry 5 --retry-delay 10 --retry-all-errors -K - <<CFG
url = "https://dynamicdns.park-your-domain.com/update?host=${host}&domain=${DDNS_DOMAIN}&password=${DDNS_PASSWORD}&ip=${ip}"
CFG
  ) || { echo "$host: request failed" >&2; status=1; continue; }
  if grep -q "<ErrCount>0</ErrCount>" <<< "$resp"; then
    echo "$host.$DDNS_DOMAIN -> $ip"
  else
    echo "$host: namecheap error: $(grep -o "<Err1>[^<]*" <<< "$resp" | cut -c7-)" >&2
    status=1
  fi
done
exit $status
```

### 4d. Run it at boot and every 15 minutes (systemd)

`/etc/systemd/system/namecheap-ddns.service`:

```ini
[Unit]
Description=Update Namecheap DNS with this instance public IP
Wants=network-online.target
After=network-online.target

[Service]
Type=oneshot
ExecStart=/usr/local/bin/namecheap-ddns
```

`/etc/systemd/system/namecheap-ddns.timer`:

```ini
[Unit]
Description=Run namecheap-ddns at boot and every 15 minutes

[Timer]
OnBootSec=30s
OnUnitActiveSec=15min

[Install]
WantedBy=timers.target
```

Enable it and run it once:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now namecheap-ddns.timer
sudo systemctl start namecheap-ddns.service
journalctl -u namecheap-ddns -n 5 -o cat      # expect: @.<domain> -> <public-ip>
```

Check from your laptop. Namecheap can take a few minutes to apply the change.

```sh
dig +short <your-domain> A @dns1.registrar-servers.com
```

## 5. Get the image

**Normal path:** pull the release image. Tagging `v*` publishes `ghcr.io/moin84/sealr-server` through `.github/workflows/release.yml`, so there's nothing to do on the server; Compose pulls it in step 8.

**Before a release exists (what was done here):** build the image on the server from a commit. On your laptop:

```sh
git archive --format=tar HEAD | ssh -i ~/.ssh/sealr-key.pem ec2-user@<public-ip> \
  'sudo mkdir -p /opt/sealr/src && sudo chown -R ec2-user: /opt/sealr && tar -x -C /opt/sealr/src'
```

On the server (takes several minutes on 1 GB of RAM):

```sh
cd /opt/sealr/src
sudo docker buildx build --load -f backend/Dockerfile \
  --build-arg VERSION=<commit> -t sealr-server:<commit> .
```

The result is about 17.5 MB: a static binary plus CA certificates, in a `scratch` image.

## 6. Configure: `.env` (no secrets)

`/opt/sealr` needs only `docker-compose.yml` and `.env`. Copy both from this repo's `deploy/` folder:

```sh
cd /opt/sealr
cp src/deploy/docker-compose.yml .
cp src/deploy/.env.example .env
chmod 600 .env
nano .env
```

Set at least:

```sh
SEALR_DOMAIN=<your-domain>
# Only when using a locally built image (step 5); omit both for the GHCR release:
SEALR_IMAGE=sealr-server
SEALR_VERSION=<commit>
```

Every other option (resources, rate limits, lockout, password hashing cost, audit retention, log rotation) is documented in `.env.example`. The defaults fit a 1 GB server.

## 7. Create the secrets (root-only files)

Each secret is a separate file, mode `400`, owned by the user **inside** the container that reads it:

| File | Owner | Read by |
|---|---|---|
| `master_key` | `65532` | Sealr. Encrypts every stored secret. **Back it up.** |
| `super_admin_code` | `65532` | Sealr. Entered once at `/setup`. |
| `database_url` | `65532` | Sealr. |
| `postgres_password` | `70` | Postgres (`postgres` user in `postgres:alpine`). |

```sh
cd /opt/sealr
sudo install -d -m 700 secrets
sudo docker run --rm <image> gen-key | sudo tee secrets/master_key >/dev/null
openssl rand -hex 24 | sudo tee secrets/super_admin_code >/dev/null
openssl rand -hex 32 | sudo tee secrets/postgres_password >/dev/null
printf 'postgres://sealr:%s@db:5432/sealr?sslmode=disable' \
  "$(sudo cat secrets/postgres_password)" | sudo tee secrets/database_url >/dev/null
sudo chown 65532:65532 secrets/master_key secrets/super_admin_code secrets/database_url
sudo chown 70:70 secrets/postgres_password
sudo sh -c 'chmod 400 secrets/*'
sudo ls -ln secrets
```

`<image>` is `sealr-server:<commit>` or `ghcr.io/moin84/sealr-server:<version>`.

Why files and not `.env`: Compose can inject `.env`-sourced secrets only by copying them into the container, which fails on a read-only filesystem (`cannot create secret ... in read-only service`). Bind-mounted files work with `read_only: true`, never show up in `docker inspect`, and can be locked down per container.

## 8. Start

```sh
cd /opt/sealr
sudo docker compose up -d db
sudo docker compose run --rm sealr migrate up      # migrations are always manual
sudo docker compose up -d
sudo docker compose ps
sudo docker compose logs --tail 5 sealr            # "sealr-server listening"
sudo docker compose logs caddy | grep -i certificate   # "certificate obtained successfully"
```

Every service has `restart: unless-stopped` and Docker is enabled at boot, so the stack comes back after a reboot. The DDNS timer updates DNS at the same time, and Caddy keeps the certificate in a volume.

## 9. Verify

From your laptop:

```sh
curl -sI https://<your-domain>/setup | head -1                   # HTTP/2 200
curl -sI https://<your-domain> | grep -i strict-transport          # HSTS present
```

On the server:

```sh
id=$(sudo docker compose ps -q sealr)
sudo docker inspect -f 'readonly={{.HostConfig.ReadonlyRootfs}} user={{.Config.User}} caps={{.HostConfig.CapDrop}}' $id
# readonly=true user=65532:65532 caps=[ALL]
sudo docker inspect $id | grep -c 'postgres://'                    # 0: no secrets in the config
systemctl is-enabled docker namecheap-ddns.timer                   # enabled, enabled
```

## 10. Finish setup and back up

1. Get the code with `sudo cat /opt/sealr/secrets/super_admin_code`, open `https://<your-domain>/setup` and create the super admin. **Do this right away**, because setup is first come, first served.
2. Copy `sudo cat /opt/sealr/secrets/master_key` into a password manager. **Without it, the data cannot be decrypted.**
3. In AWS, add a daily EBS snapshot policy (Data Lifecycle Manager) for the instance volume. It holds the database and the secrets.

## Do I need port 80?

Not for HTTPS to work, but opening it is recommended and does not weaken security.

- **Certificates:** Caddy can prove domain ownership on port 443 alone (the TLS-ALPN challenge), which is how the first certificate here was issued. With port 80 open, it also has the HTTP challenge as a fallback if 443 has trouble.
- **Usability:** with port 80 closed, anyone who types `dirtytanu.me` or `http://…` gets a timeout. With it open, Caddy answers with a redirect to HTTPS.
- **Security:** nothing is served over HTTP except that redirect and certificate challenges. Session cookies are `Secure` with the `__Host-` prefix, so browsers never send them over HTTP. HSTS (two years, including subdomains) makes browsers skip HTTP entirely after their first visit. The CLI should always be given an `https://` URL.

Keep it closed only if every user and the CLI always use `https://` and you accept losing the fallback challenge.

## Operations

| Task | Command (in `/opt/sealr`) |
|---|---|
| Status / logs | `sudo docker compose ps` / `sudo docker compose logs -f sealr` |
| Change a setting | edit `.env`, then `sudo docker compose up -d` |
| Upgrade | back up, set `SEALR_VERSION`, `sudo docker compose pull`, `sudo docker compose run --rm sealr migrate up`, `sudo docker compose up -d` |
| Force DNS update | `sudo systemctl start namecheap-ddns && journalctl -u namecheap-ddns -n 3` |
| Rotate DDNS password | regenerate in Namecheap, update `/etc/namecheap-ddns.env`, force a DNS update |
| Rotate master key | see "Rotating the master key" in the main README |
| Free disk space | `sudo docker system prune -af` (removes unused images and build cache) |

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `cannot create secret ... in read-only service` | Secrets were defined as `environment:` sources. Use files (step 7). |
| `reading SEALR_..._FILE: no such file or directory` | A stale container from a failed start. Run `sudo docker compose up -d --force-recreate sealr`. |
| `permission denied` on a secret | Wrong owner. Sealr files must be owned by `65532` and the Postgres file by `70`. |
| `chmod: cannot access 'secrets/*'` | Your shell can't list the root-only folder. Wrap the command: `sudo sh -c 'chmod 400 secrets/*'`. |
| Caddy logs `lookup sealr ... no such host` | Sealr isn't running yet. Check `sudo docker compose logs sealr`. |
| DNS still shows the old IP | Namecheap needs a few minutes. Check with `dig @dns1.registrar-servers.com`. |
| Build killed / exit 137 | Out of memory. Make sure the swap from step 2 is on (`free -m`). |
| `uid/mode is not supported outside Swarm mode` | Harmless warning from older compose files. Set ownership on the host (step 7) instead. |

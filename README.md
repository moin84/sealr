# Sealr

Self-hosted dotenv sharing for small teams. The Go backend, Node.js frontend, and Go CLI live in separate service directories and build as separate images. PostgreSQL stores signed project history. Compose provides a Caddy-free development stack and a Caddy HTTPS production stack.

**Development build. Use synthetic secrets only.** The protocol and implementation have not received independent security review. Read [security limits](docs/security.md) before evaluating it.

## Local quick start

The quick start uses the development stack: a loopback HTTP frontend and a private API without Caddy. Use it with synthetic data only. For Caddy HTTPS, use the [production stack](docs/deployment.md#production-option).

Use Docker Compose v2 and OpenSSL. From the repository root, run the following commands. The setup script creates local credentials once and refuses to overwrite them.

```sh
test -d deployment/credentials || ./deployment/setup.sh
make build
docker compose -f deployment/compose.dev.yaml up -d
export PATH="$PWD/sealr-cli/bin:$PATH"
export SEALR_HOME="$HOME/.sealr"
mkdir -p -m 700 "$HOME/sealr-demo"
```

To install a persistent `sealr` command instead of using the repo wrapper, see [Install](docs/cli.md#install) (`SEALR_URL=... make install-cli`).

[Open the local frontend](http://localhost:8080). The separate frontend service listens on loopback and forwards requests to the private API. The Docker wrapper detects the running stack and mounts the current directory and key directory into the CLI container. Use a dedicated working directory.

### Browser workspace

The first visit shows the one-time super-admin setup page. The development stack uses the synthetic default master key `sealr-dev-master-key`; set `SEALR_MASTER_KEY` in the environment to override it. Enter the master key, name, email, and a password of at least 8 characters. After that, the setup route closes.

From the workspace you can create projects (each gets a unique lowercase slug), invite people by email as `admin`, `editor`, or `viewer`, copy the invitation link, update your password, and log out. Invitees open the link and create an account with the locked email and code. Browser accounts and projects hold metadata only; secret values and private keys remain in the client-encrypted CLI workflow below.

```sh
(cd "$HOME/sealr-demo" && sealr init)
```

Choose a strong passphrase of at least 16 bytes. Save the encrypted identity and passphrase separately. Copy the **entire public ID** printed by the command. From the repository root, register it as the instance operator.

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate allow PUBLIC_ID
```

Replace `PUBLIC_ID` with the actual public ID. Create the first project and review a sample file.

```sh
cd "$HOME/sealr-demo"
sealr create payments
printf 'DEMO_KEY=example\n' > demo.env
sealr diff payments development demo.env
sealr push payments development demo.env
sealr history payments development
sealr pull payments development copy.env
sealr dashboard payments payments.html
```

Open `payments.html` locally to see the access list, environment revisions, and signed history. Generate a new report to refresh it. See the [usage walkthrough](docs/usage.md) for the complete workflow, the [CLI guide](docs/cli.md) to add a teammate or roll back an edit.

## Repository

| Path | What lives here |
| --- | --- |
| [sealr-frontend](sealr-frontend/) | [Browser workspace and presentation tests](docs/frontend.md) |
| [sealr-backend](sealr-backend/) | [Business modules, HTTP and database ownership](docs/backend.md#module-ownership) |
| [sealr-cli](sealr-cli/) | [Commands, Docker wrapper, offline reports and client encryption](docs/cli.md) |
| [deployment](deployment/) | [Container build, development and production Compose stacks](docs/deployment.md) |
| [tests](tests/) | [Cross-component verification](docs/testing.md) |

Use Go 1.27.5 for native backend and CLI development. Use Node 24 for native frontend work or run `make test-frontend` with Docker. Run `make test` for formatting, vet, module verification, unit tests, and race detection. See [PLAN.md](PLAN.md) for remaining work and [docs/secrets-implementation.md](docs/secrets-implementation.md) for the explicit status of browser secrets.

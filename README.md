# 🔐 Sealr

Self-hosted dotenv sharing for small teams. The Go backend, Node.js frontend, and Go CLI live in separate service directories and build as separate images. PostgreSQL stores signed project history. Compose provides a Caddy-free development stack and a Caddy HTTPS production stack.

![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8) ![Node](https://img.shields.io/badge/Node-24-339933) ![DockerCompose](https://img.shields.io/badge/DockerCompose-2496ED) ![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1)

> ⚠️ **Development build. Use synthetic secrets only.** The protocol and implementation have not received independent security review. Read [security limits](docs/security.md) before evaluating it.


## ✨ Features

- 🔐 **Client-side encryption** — private keys and plaintext secrets stay on the client; the server stores signed history and ciphertext.
- 🧾 **Signed project history** — append-only, verifiable events with client-side previews and restore.
- 👥 **Team roles** — admin, editor, and viewer memberships with email invitations and Active/Invited states.
- 🖥️ **Browser workspace** — project setup, invitations, members, archive, and password rotation in the browser.
- 💻 **Go CLI** — encrypted dotenv sync, signed history, trust checkpoints, dashboards, and offline reports.
- 🐘 **PostgreSQL** — transactional persistence with append-only audit and module-owned migrations.
- 🐳 **Docker Compose** — a Caddy-free development stack and a Caddy HTTPS production stack.
- 📦 **Release images** — versioned production builds with optional multi-platform support and attestations, plus a one-command CLI install.
- 🧩 **Modular design** — a Go modular monolith, a feature-based frontend, and independently buildable services.

## ⚡ Local quick start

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

To install a persistent `sealr` command instead of using the repo wrapper, see [Install](docs/cli.md#install). The published installer pulls the CLI image, so one command is enough:

```sh
curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com sh -s --
```

Use your default branch or a release tag in place of `main` if the installer is not on `main`.

## 🚀 Publish and deploy production

Build and push the three production images (API, frontend, CLI) to a registry, then deploy them with Compose:

```sh
export SEALR_REGISTRY=ghcr.io/moin84
export SEALR_VERSION=1.0.0
sh deployment/publish.sh
```

For a GHCR-focused walkthrough, see [docs/ghcr.md](docs/ghcr.md). Follow [docs/production.md](docs/production.md) for `.env` configuration, credentials, readiness, upgrades, rollback, and the full CLI install. `deployment/publish.sh` refuses development versions and never publishes the local `:dev` images. Production Compose pulls published images; use `deployment/compose.prod.build.yaml` only for an explicit source-build override. Pin a version or digest, not `latest`, for reproducible deployments. Set `GHCR_TOKEN`/`GHCR_USER` to let `publish.sh` log in to GHCR automatically (or run `docker login` first).

### 🌐 Browser workspace

[Open the local frontend](http://localhost:8080). The separate frontend service listens on loopback and forwards requests to the private API. The Docker wrapper detects the running stack and mounts the current directory and key directory into the CLI container. Use a dedicated working directory.

The first visit shows the one-time super-admin setup page. The development stack uses the synthetic default master key `sealr-dev-master-key`; set `SEALR_MASTER_KEY` in the environment to override it. Enter the master key, name, email, and a password of at least 8 characters. After that, the setup route closes.

As super admin you can:

- 🔐 Create projects by name (no admin-email field); each gets a unique lowercase slug.
- 👥 Open a project to manage members: accepted members show **Active**, pending invitations show **Invited**. Use **Add member** at the top right to invite an `admin`, `editor`, or `viewer` and copy invitation links. This super admin page intentionally has no member update/removal or project rename.
- 📋 Archive a project to hide it from the project list and direct access; its data is retained.
- 🔑 Update your account password from the user menu; this rotates the secure sign-in credential and signs out other sessions.

Invitees open the link and create an account with the locked email and code. Browser accounts and projects hold metadata only; secret values and private keys remain in the client-encrypted CLI workflow below. Project admins get role changes/removal in the project's Members tab.

### 💻 CLI quick start

```sh
(cd "$HOME/sealr-demo" && sealr init)
```

`sealr init` creates a standalone/operator identity. If you want to use an existing browser account, run `sealr login EMAIL` instead; it imports the same identity and asks for a separate local vault passphrase. The passphrase protects `identity.age` locally, and the server cannot recover the private key.

Choose a strong passphrase of at least 16 bytes. Save the encrypted identity and passphrase separately. Copy the **entire public ID** printed by the command. From the repository root, register it as the instance operator.

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate allow PUBLIC_ID
```

Replace `PUBLIC_ID` with the actual public ID. Then create the first project and review a sample file.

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


## 📚 Documentation

| Area | Guide |
| --- | --- |
| 🚀 Getting started | [Usage walkthrough](docs/usage.md) · [CLI guide](docs/cli.md) |
| 🚢 Deployment | [Development/production](docs/deployment.md) · [Production images](docs/production.md) · [GHCR](docs/ghcr.md) |
| 🔒 Security | [Security model](docs/security.md) · [Secrets implementation](docs/secrets-implementation.md) |
| ✅ Verification | [Test plan and verification](docs/testing.md) |
| 🧱 Architecture | [Backend](docs/backend.md) · [Frontend](docs/frontend.md) · [Concepts](docs/concepts.md) |
| 📋 Plan | [PLAN.md](PLAN.md) |

## 📁 Repository

| Path | What lives here |
| --- | --- |
| [🖥️ sealr-frontend](sealr-frontend/) | [Browser workspace, feature-based client, and presentation tests](docs/frontend.md) |
| [🐹 sealr-backend](sealr-backend/) | [Go modular monolith, HTTP/API, persistence, and migrations](docs/backend.md#module-ownership) |
| [💻 sealr-cli](sealr-cli/) | [Commands, Docker wrapper, reports, and client encryption](docs/cli.md) |
| [🐳 deployment](deployment/) | [Builds, Compose stacks, Caddy, and publishing](docs/deployment.md) |
| [✅ tests](tests/) | [Cross-component integration and end-to-end verification](docs/testing.md) |

## 🧰 Developing

Use Go 1.27.5 for native backend and CLI development. Use Node 24 for native frontend work or run `make test-frontend` with Docker. Run `make test` for formatting, vet, module verification, unit/race tests, frontend tests, and publish/installer script tests. Run `make integration` for Docker/PostgreSQL end-to-end tests (it requires Docker and a test database). See [PLAN.md](PLAN.md) for remaining work and [docs/secrets-implementation.md](docs/secrets-implementation.md) for the explicit status of browser secrets.

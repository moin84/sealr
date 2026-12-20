# Using Sealr

This is the end-to-end walkthrough for the development build. **Use synthetic secrets only.** The protocol and implementation have not received an independent security review; read [security limits](security.md) before evaluating Sealr with real data.

Sealr keeps private keys and plaintext secrets on the client. PostgreSQL stores signed history and ciphertext snapshots. Every command below runs through the Docker CLI wrapper unless it is marked as an operator command.

## Published production (short path)

For a production deployment, publish the images and install the CLI with one command, then follow [production.md](production.md) for configuration and recovery:

```sh
export SEALR_REGISTRY=ghcr.io/moin84 SEALR_VERSION=1.0.0
sh deployment/publish.sh

export SEALR_IMAGE_TAG=1.0.0
docker compose -f deployment/compose.prod.yaml pull
docker compose -f deployment/compose.prod.yaml up -d

curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com sh -s --
```

Use your default branch or release tag in place of `main` if needed. The rest of this page uses the development stack and synthetic data. Replace `deployment/compose.dev.yaml` with `deployment/compose.prod.yaml` and use the published image tag for a production run.

## 1. Choose a deployment option

Sealr provides two Compose stacks. Both run PostgreSQL on a private Docker network, a one-shot migration, and separate read-only API and frontend containers running as a non-root user. The API image is `sealr-backend:dev`; the frontend image is `sealr-frontend:dev`. `make build` also builds the separate `sealr-cli:dev` image.

| Option | Compose file | Exposure | Caddy |
| --- | --- | --- | --- |
| Development | `deployment/compose.dev.yaml` | Frontend on loopback HTTP, default `127.0.0.1:8080` | No |
| Production | `deployment/compose.prod.yaml` | Caddy HTTPS, default `127.0.0.1:8443` | Yes |

Run these common commands from the repository root. You need Docker Compose v2 and OpenSSL. The setup script creates credentials once and refuses to overwrite existing ones.

```sh
test -d deployment/credentials || ./deployment/setup.sh
make build
export PATH="$PWD/sealr-cli/bin:$PATH"
export SEALR_HOME="$HOME/.sealr"
mkdir -p -m 700 "$HOME/sealr-demo"
```

### Development option: no Caddy

Recommended for this walkthrough. The frontend publishes a single loopback HTTP endpoint and forwards API calls.

```sh
docker compose -f deployment/compose.dev.yaml up -d
```

Open <http://localhost:8080>. Plain HTTP is accepted only for loopback development addresses (`localhost`, `127.0.0.1`, or `::1`). Use synthetic data only and never bind the development port to a public interface. Change it with `SEALR_DEV_BIND` in `deployment/.env` if 8080 is busy.

### Production option: Caddy HTTPS

Copy `deployment/.env.example` to `deployment/.env`, set `DOMAIN`, `SEALR_BIND`, and `SEALR_MASTER_KEY` for your deployment, then start the production stack. The defaults (`localhost` and `127.0.0.1:8443`) support local evaluation with Caddy's private development CA; see [deployment](deployment.md#production-option).

```sh
cp deployment/.env.example deployment/.env
docker compose -f deployment/compose.prod.yaml up -d
```

The Docker wrapper detects the running local stack: it uses Caddy HTTPS for production and the API's loopback HTTP namespace for development, reading Caddy's private local CA automatically when needed. For a public domain, set `SEALR_URL=https://your.domain` for the wrapper or use a native client with a trusted certificate. This guide uses the development stack commands below; to follow it on production, substitute `deployment/compose.prod.yaml` wherever `deployment/compose.dev.yaml` appears. It mounts the current directory and the private key directory into the CLI container. Run commands from a dedicated working directory containing only project files.

## 2. Browser workspace (accounts and invitations)

The web workspace provides the onboarding flow from [CONCEPTS.md](../CONCEPTS.md) and includes a Secrets tab. Account passwords use OPAQUE; the browser encrypts secret values locally and the API stores only signed ciphertext and encrypted key envelopes.

The super-admin signup page appears when no browser account exists. Enter the master key configured by the deployer (`SEALR_MASTER_KEY`; the development stack defaults to `sealr-dev-master-key`), then name, email, and a password. OPAQUE protects account authentication and derives the client identity unlock key. The master key only authorizes this first account; it is not an encryption key. After setup succeeds, first-account signup is permanently closed.

Sign in with email and password. The home page lists only the projects you belong to and offers a **Create project** form. A project name generates a unique lowercase slug stored in the database. Open a project and choose **Secrets** to edit encrypted environment snapshots, review history, restore an earlier revision, or copy the checkpoint for CLI trust.

Project admins can invite people by email as:

- `admin` — project admin, including inviting more people;
- `editor` — project member without invitation controls;
- `viewer` — read-only project member.

Inviting creates a private join link containing a random code. Copy it from the pending invitations list and send it to the invitee. Opening the link shows the invited email and code as locked fields; the invitee chooses a name and account password, creates an OPAQUE account, and joins the project. After account creation, an admin grants the project key from the Secrets tab. If the email already has an account, the invitee signs in and accepts from the link instead. Members cannot see or operate on projects they do not belong to.

The user icon in the top-right corner opens your name and email and **Log out**. Password reset and recovery are not available yet.

Browser sessions use `HttpOnly`, `SameSite=Lax` cookies (marked `Secure` over HTTPS) and forms carry per-browser CSRF tokens. OPAQUE records, session handling, and invitation behavior are documented in [security](security.md#browser-accounts-and-client-identity).

## 3. Create a CLI identity

Each person has their own private `SEALR_HOME` and passphrase. Do not share an identity directory.

```sh
cd "$HOME/sealr-demo"
sealr init
```

`sealr init` prompts for the passphrase twice. It must be at least 16 bytes. The command creates `identity.age` in `SEALR_HOME` and prints your **public ID**. Save the passphrase and `identity.age` separately. Confirm the entire public ID with the operator and any project owner through a trusted channel.

Print the public ID again later with:

```sh
sealr id
```

Every other command unlocks the encrypted identity with your passphrase.

## 4. Enroll identities as operator

From the repository root, enroll the public ID you independently confirmed:

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate allow PUBLIC_ID
```

Disable an identity at the instance level with:

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate disable PUBLIC_ID
```

For the production stack, replace `deployment/compose.dev.yaml` with `deployment/compose.prod.yaml` in both commands.

Disabling blocks API access. It does not remove the identity from projects; each project owner must also run `sealr remove`. A disabled identity cannot create projects or access existing ones.

## 5. Create and edit a project

Back in your dedicated working directory:

```sh
cd "$HOME/sealr-demo"
sealr create payments
```

Create a local dotenv file and inspect the proposed change:

```sh
printf 'DEMO_KEY=example\n' > demo.env
sealr diff payments development demo.env
sealr push payments development demo.env
```

Environments are `development`, `staging`, and `production`. `diff` and `push` preview changed key names only, never values. Publishing asks for confirmation; type `yes` to continue.

Pull the current snapshot into a new local file:

```sh
sealr pull payments development copy.env
```

`pull` shows a key-name preview, asks for confirmation, rejects symlinks, and writes the file with mode `0600`.

### Work with individual keys

```sh
sealr keys payments development
sealr get payments development DEMO_KEY
sealr set payments development API_KEY
sealr unset payments development DEMO_KEY
```

- `keys` prints sorted key names.
- `get` prints one raw value followed by a newline to the terminal.
- `set` without a value reads the value at a hidden prompt. `set PROJECT ENV KEY VALUE` accepts a value as an argument; `set PROJECT ENV KEY -` reads one value from stdin. Use the hidden prompt for interactive work. The stdin form is intended for non-interactive clients configured with `SEALR_PASSPHRASE_FILE`, because the passphrase cannot be prompted from the same redirected stdin.
- `unset` removes one entry.

Key edits require owner or editor access. They preview changed key names and ask for confirmation before publishing. Keys and values are single-line and literal: single-quoted values are literal, double-quoted values decode common backslash escapes, and unquoted values drop inline ` #` comments. Values are never expanded or executed. See the [CLI reference](cli.md#file-commands) for the exact format and limits.

## 6. Inspect history and roll back

```sh
sealr history payments development
sealr verify payments
sealr rollback payments development REVISION_HASH
```

`history` prints the signed revision chain for the environment, including membership changes and the checkpoint. `verify` replays the signed history against the locally trusted checkpoint and prints the verified revision count and current checkpoint. Investigate any missing checkpoint or verification failure with the owner instead of clearing local state.

`rollback` creates a new revision that restores only the keys changed by the selected revision. It keeps unrelated later edits, stops if a later change touched the same keys, and does not rewrite history. Membership changes are not file rollbacks.

## 7. Generate an offline report

```sh
sealr dashboard payments payments.html
```

The output must be a new path ending in `.html`; existing files are not overwritten. Open it locally. The report contains project metadata only: members, roles, environment revisions, the trusted checkpoint, and signed history. It contains no secret values, ciphertext, or decryption keys. Reports are static and can be edited after export, so regenerate from the CLI to recheck the signed history. Treat reports as private because they reveal project and member metadata.

## 8. Share a project

The recipient must first create an identity and give the owner their full public ID; the operator must enroll it. The owner then grants membership:

```sh
sealr grant payments PUBLIC_ID reader
# or, to allow publishing:
sealr grant payments PUBLIC_ID editor
```

Granting covers all three environments. The command prints the new checkpoint. Send that full checkpoint to the recipient through a trusted channel. On the recipient's own machine, in their own private `SEALR_HOME` and working directory:

```sh
sealr trust payments CHECKPOINT
```

Once trusted, the recipient can use `pull`, `history`, `verify`, and `dashboard`. An editor can also `push`, `set`, and `unset`. A reader sees key names and history but cannot publish.

To revoke a member, the owner runs:

```sh
sealr remove payments PUBLIC_ID
```

Removal re-encrypts every current environment for the remaining members and appends a signed membership revision. Also disable the identity at the instance level and rotate any application secrets the removed member could access. New members receive current file contents and future updates; older snapshots remain encrypted to their original recipients. The project has one fixed owner; losing that identity prevents future membership administration.

## CLI commands

The CLI reference, including permissions and failure behavior, is in [cli.md](cli.md). The walkthrough above uses the common commands. Operator commands (`migrate`, `allow PUBLIC_ID`, `disable PUBLIC_ID`, `serve`, `opaque-setup`) run through the backend image, not the developer CLI.

## Operational and safety notes

- Never source a pulled dotenv file as shell code. Treat `get` output and `set` input as sensitive terminal data.
- Back up `identity.age` and your latest verified `*.head` files separately from database credentials. A lost private key cannot be recovered from the server.
- `SEALR_YES=1` skips confirmation prompts, and `SEALR_PASSPHRASE_FILE` reads the passphrase from a local file. Use them only for isolated testing, never for normal interactive work. The standard Docker wrapper does not pass these variables or mount a passphrase file.
- Project names and environments are fixed by the signed protocol: each project uses `development`, `staging`, and `production`, with one encrypted snapshot per environment. See [concepts](concepts.md) for the model and deferred features.
- Plain HTTP transport is available only in the Caddy-free development stack and only on loopback. Use it with synthetic data; production requires HTTPS through Caddy with certificate verification.
- Browser and CLI use the same account identity and v2 project event format. `sealr login EMAIL` restores that identity in the CLI, which stores a local encrypted copy protected by a separate vault passphrase.
- Role changes append signed history events. Removing a member rotates the project key, re-encrypts current snapshots for remaining members, and revokes future workspace access. A removed member may have retained data already downloaded. The one-time transition migration deletes legacy app data as documented in [secrets implementation](secrets-implementation.md#upgrade-and-recovery).
- The browser master key is a deployment secret used once to authorize the super-admin signup. Store it separately from database credentials. OPAQUE registration records and session token hashes remain in PostgreSQL.

See the [CLI reference](cli.md), [deployment and recovery guide](deployment.md), and [security model](security.md) for configuration, verification, backup, and limitations.

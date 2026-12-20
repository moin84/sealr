# Developer CLI

The [Docker wrapper](../sealr-cli/bin/sealr) lives in `sealr-cli/bin/`. Add that directory to PATH. The [entry point](../sealr-cli/cmd/sealr/main.go) dispatches developer commands. The CLI in `sealr-cli/` owns local key storage, checkpoint files, verified synchronization, dotenv parsing and previews. Operator actions such as `migrate`, `allow`, and `disable` run through the backend image. Use the wrapper from the [quick start](../README.md). Each person uses a separate private directory. Use separate directories for separate instances.

## Install

Install a persistent `sealr` wrapper with one command. The installer pulls the published CLI image if it is missing, then installs a launcher and runtime into `~/.local/bin` (override with `SEALR_INSTALL_DIR` or `--install-dir`; use `/usr/local/bin` with sudo if preferred). The wrapper runs the image with `/keys` backed by `~/.sealr` and the current directory at `/work`. It requires Docker. The installer does not create or enroll an identity.

One-liner (replace the domain and, if needed, the branch):

```sh
curl -fsSL https://raw.githubusercontent.com/moin84/sealr/main/sealr-cli/install.sh \
  | SEALR_URL=https://sealr.example.com sh -s --
```

From a checkout:

```sh
SEALR_URL=https://sealr.example.com sh sealr-cli/install.sh
```

The default image is `ghcr.io/moin84/sealr-cli:latest`; pin a published version with `SEALR_CLI_IMAGE=ghcr.io/moin84/sealr-cli:1.0.0` or `--image`. For the local development stack, install against the running API container so the wrapper uses its network namespace and loopback HTTP:

```sh
SEALR_API_CONTAINER=$(docker compose -f deployment/compose.dev.yaml ps -q api) \
  sh sealr-cli/install.sh
```

Add `~/.local/bin` to `PATH` if it is not already there. The repo wrapper at `sealr-cli/bin/sealr` remains for development against local `sealr-cli:dev` images and auto-detects the Compose stack. After `sealr init`, have the backend operator run `migrate allow PUBLIC_ID` before `sealr create`.

For production, use the public HTTPS origin. If `~/.local/bin` is not in PATH, add it or set `SEALR_INSTALL_DIR`. After `sealr init`, have the backend operator run `migrate allow PUBLIC_ID` before `sealr create`.

For a browser account, run `sealr login EMAIL`, enter the account password, then choose a local CLI vault passphrase. OPAQUE authenticates to the same account and unlocks the same portable signing and encryption identity used by the browser. The CLI stores that identity encrypted in `identity.age`; later CLI commands unlock it with the local vault passphrase. `SEALR_PASSWORD_FILE` and `SEALR_PASSPHRASE_FILE` support automation and must point to private files.

## Sharing a project

1. A browser-account user runs `sealr login EMAIL`; a standalone operator-managed identity can run `sealr init`. Both operator and project admin must independently confirm the full public ID with the recipient. Compare all characters through a trusted channel.
2. The operator runs the registration command in [deployment](deployment.md). Registration permits project creation. Existing project access requires an owner grant.
3. A project admin runs `sealr grant payments PUBLIC_ID viewer`. Substitute `editor` to allow publishing or `admin` to allow project administration. The grant covers all environments. The admin shares the printed checkpoint; the browser Secrets view also displays the current checkpoint for CLI trust.
4. The recipient runs `sealr trust payments CHECKPOINT` with that verified hash. The CLI requires this hash in the signed history and persists its verified head. Repeat on fresh devices.
5. Use `sealr remove payments PUBLIC_ID` to revoke membership, rotate the project key, and re-encrypt current snapshots for remaining members. Disable a compromised identity at the instance level too. Rotate any application secrets that were accessible.

History metadata is available to current members. New members receive current file contents and future updates. Earlier snapshots remain encrypted to their original recipients. The project has one fixed owner. Losing that identity prevents future membership administration.

## Command reference

The CLI has one command surface. `version`, `init`, `login`, and `id` are local/account commands; every other command syncs with the server and needs `SEALR_URL`. Mutations that publish a revision print `proposed revision <id>` before syncing and `checkpoint <head>` after the sync succeeds.

### At a glance

| Command | Syntax | Purpose | Access |
| --- | --- | --- | --- |
| `version` | `sealr version` | Print the CLI version (`sealr 0.1.0-dev`). | none |
| `init` | `sealr init` | Create a local identity (`identity.age`), prompt for a vault passphrase, and print the public ID. | local only |
| `login` | `sealr login EMAIL` | Sign in to a browser account with OPAQUE and create the local identity. | account |
| `id` | `sealr id` | Print the local public identity ID. | local only |
| `create` | `sealr create PROJECT` | Create a v2 project; you become its admin. | enabled account |
| `trust` | `sealr trust PROJECT CHECKPOINT` | Adopt a checkpoint after independently verifying it; sync the signed history. | member |
| `grant` | `sealr grant PROJECT PUBLIC_ID ROLE` | Add a member with a project role for all environments. | project admin (v2) / owner (v1) |
| `remove` | `sealr remove PROJECT PUBLIC_ID` | Remove a member and rotate the project key. | project admin (v2) / owner (v1) |
| `verify` | `sealr verify PROJECT` | Replay the signed history; print the revision count and checkpoint. | member |
| `dashboard` | `sealr dashboard PROJECT OUTPUT.html` | Write an offline HTML report with metadata only (no secrets). | member |
| `history` | `sealr history PROJECT ENV` | Print signed revisions for ENV and the checkpoint. | member |
| `keys` | `sealr keys PROJECT ENV` | Print sorted key names from the current ENV snapshot. | member |
| `get` | `sealr get PROJECT ENV KEY` | Print one decrypted value. Sensitive. | member |
| `set` | `sealr set PROJECT ENV KEY [VALUE\|-]` | Create or update one key; prompt or read stdin. | owner/admin/editor |
| `unset` | `sealr unset PROJECT ENV KEY` | Delete one key. | owner/admin/editor |
| `diff` | `sealr diff PROJECT ENV FILE` | Compare a local file with the current ENV; preview key names; never publish. | any current member (read-only) |
| `push` | `sealr push PROJECT ENV FILE` | Replace the ENV snapshot with a local file; preview and confirm. | owner/admin/editor |
| `pull` | `sealr pull PROJECT ENV FILE` | Download the current ENV snapshot to a local file; preview and confirm. | member |
| `rollback` | `sealr rollback PROJECT ENV REVISION` | Append a revision restoring only the keys changed by REVISION. | owner/admin/editor |

`ROLE` for `grant` is `admin`, `editor`, or `viewer` on v2 projects. `reader` is a legacy v1 role; current v2 projects and the browser use admin/editor/viewer.

### Global behavior

#### Invocation and exit status

- `sealr` with no arguments, or with an unknown command or wrong argument count, prints the usage block to stderr and exits 1.
- Successful commands exit 0. Errors print `sealr: <error>` to stderr and exit 1.
- `init`, `id`, and `version` do not need `SEALR_URL`; every other command, including `login` and read-only inspection, needs it.

#### Identity and checkpoints

- `init` and `login` create `identity.age` in `SEALR_HOME` (default `~/.sealr`; the container uses `/keys`), encrypted with a vault passphrase of at least 16 bytes. `init` refuses to run if an identity already exists. `login` also refuses and asks you to back up the existing identity first.
- Project commands other than `create` and `trust` require a trusted `PROJECT.head` file containing a 64-character checkpoint. Without one, the CLI stops with `first verify a checkpoint independently and use trust`.
- Trust workflow: a project admin or owner shares the current checkpoint through a trusted channel after you have independently verified it. Run `sealr trust PROJECT CHECKPOINT`. The CLI replays the signed history, requires that checkpoint to be present, and syncs the project. The local head then becomes the latest checkpoint in the returned history.
- `verify` replays the signed history against the trusted checkpoint and prints the number of revisions and the current checkpoint. Treat a missing checkpoint or verification failure as something to investigate with the project owner; do not delete or reset `.head` to silence the error.
- `SEALR_HOME` must be a private directory (`0700`), and the CLI holds an exclusive lock on it. Concurrent commands fail with `client directory locked`.

#### Configuration

| Variable | Purpose | Notes |
| --- | --- | --- |
| `SEALR_URL` | HTTPS origin of the Sealr API. | HTTP is accepted only for `localhost`, `127.0.0.1`, or `::1` on the Caddy-free development stack. Required for login and every project command. |
| `SEALR_HOME` | Private directory for `identity.age` and `PROJECT.head`. | Default `~/.sealr`; container value `/keys`. Must be `0700`. |
| `SEALR_PASSPHRASE_FILE` | File containing the local vault passphrase. | Read for `init`, `login`, and every command that unlocks the identity. Max 4096 bytes, one line, one trailing LF trimmed. For non-interactive use only. |
| `SEALR_PASSWORD_FILE` | File containing the account password for `login`. | Max 4096 bytes, one trailing LF trimmed. For non-interactive use only. |
| `SEALR_YES=1` | Skips the `Continue? Type yes:` confirmation. | Use only for isolated automation. It does not bypass authorization or validation. |

The standard Docker wrapper does not pass `SEALR_PASSPHRASE_FILE` or `SEALR_PASSWORD_FILE` and does not mount a passphrase file. Keep both out of interactive use.

#### Permissions

| Operation | v2 project | v1/legacy project |
| --- | --- | --- |
| `grant`, `remove` | project admin | project owner |
| `set`, `unset`, `push`, `rollback` | owner, admin, or editor | owner or editor |
| `diff`, `verify`, `history`, `keys`, `get`, `dashboard`, `pull`, `trust` | any current member | any current member |

`create` makes the creator the project admin and includes a project-key grant for that member. `grant` adds a new member; it cannot change an existing member's role. Use the browser for role changes. Removal is denied for the last admin in v2 and for the owner in v1.

### `sealr version`

Prints `sealr 0.1.0-dev`. Needs no identity, passphrase, or server.

### `sealr init`

Creates a standalone local identity:

```sh
sealr init
```

Prompts for a vault passphrase twice (minimum 16 bytes), creates `SEALR_HOME/identity.age` with mode `0600`, and prints the public identity ID. Use this for an operator-managed identity that is not attached to a browser account. Back up `identity.age` and the passphrase separately; the private key cannot be recovered from the server.

### `sealr login EMAIL`

```sh
sealr login EMAIL
```

Signs in to a browser account with OPAQUE, then creates the local `identity.age` protected by a new vault passphrase (prompted twice, or read from `SEALR_PASSPHRASE_FILE`). The email is trimmed and lowercased; it must contain `@` and be at most 254 characters. The account password must be 8–1024 bytes and can be read from `SEALR_PASSWORD_FILE`. The command prints `Signed in as EMAIL` to stderr. It requires `SEALR_URL` and refuses to run if `identity.age` already exists. The CLI and browser share the same portable signing and encryption identity.

### `sealr id`

Prints the local public identity ID. It unlocks the local identity, so it needs the vault passphrase (or `SEALR_PASSPHRASE_FILE`) but not `SEALR_URL`.

### `sealr create PROJECT`

```sh
sealr create payments
```

Creates a v2 project and makes the caller its admin, including a project-key grant for the caller. It requires `SEALR_URL` and an enabled account. It refuses if this CLI already has a checkpoint for the project (`checkpoint already exists`); the server also rejects creating a project that already has history. On success it prints the proposed revision and the new checkpoint. Share that checkpoint with collaborators only after they have independently verified it.

### `sealr trust PROJECT CHECKPOINT`

```sh
sealr trust payments <CHECKPOINT>
```

Adopts a checkpoint after you have independently verified it through a trusted channel. The checkpoint must be present in the signed history (`trusted checkpoint missing` otherwise). The CLI syncs the project, requires the caller to be a member, and prints the current checkpoint. If this CLI already has a checkpoint for the project, it refuses with `already trusted`. Use `trust` on every fresh device. After a membership removal rotates the project key, run any sync command (for example `verify`) so the client receives the new key grant.

### `sealr grant PROJECT PUBLIC_ID ROLE`

```sh
sealr grant payments PUBLIC_ID viewer
```

Adds a member for all environments. On a v2 project, `ROLE` is `admin`, `editor`, or `viewer`, and the grant includes a project-key grant so the new member can read current content. On a legacy v1 project, the protocol supports `reader` and `editor` grants and removal. It requires project admin in v2 or project owner in v1 and a valid public ID. In v2 the target must not already be a member. It prints the role, target, project, and `for ALL environments`, asks for confirmation, then publishes and prints the new checkpoint. On v2, use the browser for role changes; the CLI only adds new members.

### `sealr remove PROJECT PUBLIC_ID`

```sh
sealr remove payments PUBLIC_ID
```

Removes a member. In v2 it rotates the project key, re-encrypts every current environment snapshot for the remaining members, and replaces their key grants; in v1 it re-seals the snapshots for the remaining members. It requires project admin in v2 or project owner in v1, refuses to remove a non-member, and refuses the last admin (v2) or the owner (v1). It prints the action, asks for confirmation, publishes, and prints the new checkpoint. Removed members lose access; remaining members should sync before further use. Also disable the identity at the instance level and rotate any application secrets it could access.

### `sealr verify PROJECT`

```sh
sealr verify payments
```

Replays the signed history from the trusted checkpoint and prints:

```text
verified N revisions
checkpoint <HEAD>
```

`N` is the total number of signed events in the log, including membership events. Any current member can run it. A missing checkpoint, invalid signature, or conflicting head is an error; investigate it with the project owner rather than clearing local state.

### `sealr dashboard PROJECT OUTPUT.html`

```sh
sealr dashboard payments payments.html
```

Writes a new offline HTML report containing project metadata only: project name, trusted head, members and roles, signed history entries (revision hash, author, role/target, environments), and per-environment revision counts and latest revisions. It contains no secret values, ciphertext, or decryption keys. The path must end in `.html` and must not already exist; the file is written atomically with mode `0600`. Any current member can run it. Reports are static and can be edited after export, so regenerate from the CLI to recheck the signed history. Treat the report as private because it reveals project and member metadata.

### `sealr history PROJECT ENV`

```sh
sealr history payments development
```

Prints the signed revisions relevant to ENV: membership events as `<ID> <AUTHOR> <ROLE> <TARGET>` and file revisions for ENV as `<ID> <AUTHOR> <ENV>`, then `checkpoint <HEAD>`. It prints no values. Any current member can run it. Use the printed IDs as `REVISION` arguments to `rollback`.

### `sealr keys PROJECT ENV`

```sh
sealr keys payments development
```

Prints the key names in the current ENV snapshot, one per line, sorted. It errors if the environment has no revisions. It prints no values. Any current member can run it.

### `sealr get PROJECT ENV KEY`

```sh
sealr get payments development API_KEY
```

Prints the decrypted value for KEY followed by a newline. It errors if the environment has no revisions or the key is not found. The output is sensitive terminal data; avoid logging or screen sharing it. Any current member can run it.

### `sealr set PROJECT ENV KEY [VALUE|-]`

```sh
sealr set payments staging API_KEY
sealr set payments staging API_KEY - < value.txt
sealr set payments staging API_KEY 'a # b'
```

Creates or updates one key and publishes a new snapshot. It requires owner, admin, or editor access. Without VALUE, it prompts hidden on a terminal; if stdin is not a terminal, it errors with `pass VALUE or - to read stdin`. With `-`, it reads one value from stdin and trims a single trailing newline (LF or CRLF); input is limited to slightly more than the 128 KiB file maximum. The key must match the key pattern and the value must be single-line with no CR, LF, or NUL.

The command previews the changed key names, asks for confirmation, and publishes. It replaces the matching line in place, preserving its line ending and unrelated formatting/comments, or appends `KEY=value` when the key is new. If the resulting snapshot is identical, it prints the preview and creates no revision. The value is written literally; use dotenv quoting in the value for characters that the reader would otherwise trim or treat as an inline comment. `SEALR_YES=1` skips the confirmation.

### `sealr unset PROJECT ENV KEY`

```sh
sealr unset payments staging OLD_KEY
```

Deletes one key and publishes a new snapshot. It requires owner, admin, or editor access, errors if the key is not found, previews the changed key names, asks for confirmation, and publishes. Unrelated lines, comments, and formatting are preserved. `SEALR_YES=1` skips the confirmation.

### `sealr diff PROJECT ENV FILE`

```sh
sealr diff payments development .env
```

Reads a local dotenv file (regular file, no symlink, UTF-8, no NUL, at most 128 KiB), parses it, and compares it with the current ENV snapshot. It prints changed key names with `+`, `-`, or `~`, then `identical` or `file bytes differ (values hidden)`. It is read-only and does not require editor access; it never publishes and never prints values. Any current member can run it. For an identical file with an existing snapshot, it exits successfully after the preview.

### `sealr push PROJECT ENV FILE`

```sh
sealr push payments development .env
```

Reads and validates a local dotenv file, previews the changed key names, asks for confirmation, and replaces the entire ENV snapshot with the file bytes. Publishing requires owner, admin, or editor access; readers/viewers are denied when the content differs. Normal sync preserves exact bytes, including comments and formatting. If the content is identical to the current snapshot (and one exists), it prints `identical` and creates no revision; if the environment has no revisions, the file becomes the first snapshot. A conflict means the project changed; inspect the new history and repeat the preview rather than forcing the write. `SEALR_YES=1` skips the confirmation.

### `sealr pull PROJECT ENV FILE`

```sh
sealr pull payments development copy.env
```

Downloads the current ENV snapshot to a local file. Any current member can run it. The environment must have a revision. It previews the replacement against the existing destination (missing is allowed), asks for confirmation, re-checks that the destination was not modified concurrently, and then writes it atomically with mode `0600`. It refuses to overwrite `identity.age` or any `*.head` file, and refuses symlink or non-regular destinations. Pull does not merge; it writes the full current snapshot. A destination conflict returns `project changed, review again`.

### `sealr rollback PROJECT ENV REVISION`

```sh
sealr rollback payments development REVISION_HASH
```

Appends a new snapshot that restores only the variable entries changed by the selected file revision in ENV, using the values from that revision's parent. It keeps comments and unrelated current lines, re-adds keys that the revision removed, and removes keys that the revision added. It requires owner, admin, or editor access and an environment with revisions.

The command fails if REVISION is not in the local log (`revision not found`), if the event is a membership change (`cannot undo membership as a file change`), if the revision made no variable changes (`no variable changes to undo`), or if a later revision changed one of the same keys (`project changed, review again`). Rollback does not rewrite history; it adds a new revision. It cannot undo membership changes.

### Operator commands (backend image, not the developer CLI)

The backend image has separate maintenance commands. They are run through the backend image, for example:

```sh
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate allow PUBLIC_ID
docker compose -f deployment/compose.dev.yaml run --rm --no-deps migrate disable PUBLIC_ID
```

- `migrate` applies SQL migrations.
- `allow PUBLIC_ID` and `disable PUBLIC_ID` enable or disable an identity at the instance level. The public ID must parse; disabling blocks API access but does not remove the identity from projects.
- `serve` runs the API server (normally started by Compose).
- `opaque-setup` prints an OPAQUE server setup for deployment.

These commands are not `sealr` client commands, do not use a local CLI identity, and should not be confused with the commands above.

## File workflows

Use `development`, `staging`, or `production` as the environment. Each project name starts with a lowercase letter and uses at most 63 lowercase letters, digits, or hyphens.

```sh
sealr verify payments
sealr keys payments staging
sealr get payments staging API_KEY
sealr set payments staging API_KEY
sealr set payments staging API_KEY - < value.txt
sealr unset payments staging OLD_KEY
sealr diff payments staging .env
sealr push payments staging .env
sealr pull payments staging .env
sealr history payments staging
sealr rollback payments staging REVISION_HASH
```

Dotenv files are UTF-8, up to 128 KiB, contain no NUL bytes, and use unique `KEY=value` entries, comments, and blank lines. Keys match `^[A-Za-z_][A-Za-z0-9_]*$` and cannot start with a digit. Values are single-line and cannot contain newlines or NUL. In files, single-quoted values are literal, double-quoted values decode `\n`, `\r`, `\t`, `\"`, `\\`, `\$`, `` \` ``, and `\'`, and unquoted values drop an inline ` #` comment. There is no interpolation or shell execution.

`set` writes the supplied value literally. The dotenv reader trims surrounding whitespace and treats ` #` as an inline comment, so use dotenv quoting in the value (for example `'a # b'` or `"a # b"`) when you need those characters to round-trip. Previews show changed key names only, marked `+`, `-`, or `~`, followed by `identical` or `file bytes differ (values hidden)`; they never show values. `get` output and `set` input are sensitive terminal data. Pull previews the replacement, rejects symlinks, refuses to overwrite `identity.age` or `*.head`, and writes with mode `0600`. Use trusted local directories and avoid concurrent local writers. Never source a retrieved file as shell code.

Normal sync preserves exact bytes. Single-key edits replace or remove only the matching line and keep unrelated formatting. Rollback reverses variable edits, retains current comments and unrelated changes, and appends restored entries; it cannot reconstruct formatting-only changes. A conflicting later change or inaccessible historical key stops rollback.

If a concurrent write wins, inspect the new history and repeat the preview. If the network fails after submission, check history for the proposed revision before retrying. A missing checkpoint requires investigation with the owner; never clear it simply to silence an error. Back up `identity.age` and the latest verified `*.head` files separately from database credentials, and restore only into a private directory.

## Native configuration and tests

The Docker wrapper detects the running production Caddy stack (HTTPS with its local CA) or the Caddy-free development API (loopback HTTP at `http://localhost:8080`). Plain HTTP is accepted only for `localhost`, `127.0.0.1`, or `::1` on the development stack with synthetic data.

Verify with `cd sealr-cli && go test ./...` and [the two-client workflow](../tests/e2e.sh). Browser and CLI v2 flows share encrypted snapshots and project key grants. Browser member role changes and removals share signed protocol transitions with the CLI. Removal rotates the project key; clients must sync before further use.
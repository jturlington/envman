<div align="center">

# 🔐 envman

**Zero-dependency Go CLI for managing `.env` templates and CI/CD secrets—without ever committing a value to Git.**

[![Release](https://img.shields.io/github/v/release/jturlington/envman?include_prereleases&style=flat-square)](https://github.com/jturlington/envman/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/jturlington/envman?style=flat-square&logo=go)](https://go.dev/)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-brightgreen?style=flat-square)](go.mod)
[![Release Workflow](https://img.shields.io/github/actions/workflow/status/jturlington/envman/release.yml?style=flat-square&label=build)](https://github.com/jturlington/envman/actions)

</div>

---

## Why `envman`?

Keeping `.env.example` in sync by hand breaks down fast, and discovering a missing secret halfway through a production deploy is worse.

With **`envman`**, you commit a single strict `env-manifest.yml` that defines your sections, key order, and which keys are `secret` vs `variable`:

- ⚡ **Blazing fast & zero dependencies** — Pure Go standard library, ~3 MB static binary, runs in milliseconds.
- 🛡️ **Leak-proof manifest** — Strictly rejects `=` signs, values, duplicates, and malformed keys.
- 🧩 **Ordered sections** — Intermingle `variable:` and `secret:` under logical areas (`Database`, `Auth`, `Payments`, etc.).
- 🔄 **Non-destructive `--sync`** — Reorders `.env` to match your manifest, preserves every local value, adds new keys, and safely moves removed keys into `# --- NotUsed ---`.
- 🚀 **Universal CI/CD validation** — `--ci` validates `SECRETS_JSON` / `VARS_JSON` on GitHub & Gitea Actions, or falls back automatically to process environment variables on GitLab CI, CircleCI, Jenkins, and Azure DevOps.

---

## Installation

### Quick Install (recommended)

**macOS / Linux:**
```sh
curl -fsSL https://raw.githubusercontent.com/jturlington/envman/main/scripts/install.sh | sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/jturlington/envman/main/scripts/install.ps1 | iex
```

Both installers automatically detect your OS/architecture, verify the SHA-256 checksum, and install `envman` into your `PATH` (set `ENVMAN_VERSION=v0.1.0-beta.2` to pin a specific version).

### Download manually
Grab a pre-built binary for Linux, macOS, or Windows (`amd64` / `arm64`) from the [Releases](https://github.com/jturlington/envman/releases) page.

### Build from source
Requires Go 1.21+:

```sh
# Linux / macOS
go build -o envman ./cmd/envman

# Windows (PowerShell)
go build -o envman.exe ./cmd/envman
```

---

## Quick Start

### 1. Define `env-manifest.yml`

Commit `env-manifest.yml` to Git with your sections and keys in the exact order you want:

```yaml
Application:
  - variable: APP_ENV
  - variable: PORT

Database:
  - variable: DB_HOST
  - secret: DB_PASSWORD

Payments:
  - variable: STRIPE_PUBLIC_KEY
  - secret: STRIPE_SECRET_KEY
```

> *(Shorthand top-level `secrets:` and `variables:` sections with untagged `- KEY_NAME` items are also supported. See [env-manifest.yml](env-manifest.yml) for a full-stack example.)*

### 2. Generate a local `.env`

```sh
envman --generate
```

Creates a cleanly sectioned `.env` template (and aborts if `.env` already exists so you never overwrite local secrets):

```dotenv
# --- Application ---
APP_ENV=
PORT=

# --- Database ---
DB_HOST=
DB_PASSWORD=

# --- Payments ---
STRIPE_PUBLIC_KEY=
STRIPE_SECRET_KEY=
```

### 3. Sync `.env` as the manifest evolves

```sh
envman --sync
```

Atomically updates your `.env` in place:
- Reorders sections and keys to match `env-manifest.yml`
- Preserves all existing local values verbatim
- Adds empty `KEY=` placeholders for newly added keys
- Moves keys no longer in the manifest into `# --- NotUsed ---` at the bottom so nothing is ever lost

### 4. Check manifest syntax

```sh
envman --check-manifest
```

---

## CI/CD Integration

Run `envman --ci` early in your pipeline to fail fast if any required secret or variable is missing. Values are checked strictly in memory and are never printed to logs.

### GitHub Actions / Gitea Actions

```yaml
- name: Validate environment configuration
  env:
    SECRETS_JSON: ${{ toJSON(secrets) }}
    VARS_JSON: ${{ toJSON(vars) }}
  run: ./envman --ci
```

### GitLab CI / CircleCI / Jenkins / Azure DevOps

When `SECRETS_JSON` and `VARS_JSON` are not set, `envman --ci` automatically checks the runner's process environment:

```yaml
validate-env:
  script:
    - ./envman --check-manifest
    - ./envman --ci
```

Missing keys emit clear CI annotations and exit with status code `1`:

```text
::error::Missing required secret: DB_PASSWORD
::error::Missing required variable: APP_ENV
```

---

## CLI Reference

### Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--manifest` | `-m` | `env-manifest.yml` | Path to the manifest file |
| `--output` | `-o` | `.env` | Target `.env` file path |
| `--version` | | | Print the `envman` version and exit |

### Actions *(choose one)*

| Action | Description |
| --- | --- |
| `--generate` | Create a new `.env` template from the manifest (aborts if target exists) |
| `--sync` | Reorder and sync an existing `.env` with the manifest, moving removed keys to `NotUsed` |
| `--check-manifest` | Validate `env-manifest.yml` syntax and ensure no values are leaked |
| `--ci` | Verify all manifest keys exist in `SECRETS_JSON`/`VARS_JSON` or process env |

---

## Development & Releases

```sh
# Run the full test suite with coverage
go test -v -cover ./...

# Build all 6 cross-platform release binaries locally into dist/
.\scripts\build-release.ps1 -Version v0.1.0-beta.1
```

Pushing a `v*` tag triggers [.github/workflows/release.yml](.github/workflows/release.yml) to test, cross-compile (`linux`, `darwin`, `windows` × `amd64`, `arm64`), generate `checksums.txt`, and publish a GitHub Release (tags containing `-` like `v0.1.0-beta.1` are automatically marked as **Pre-releases**).

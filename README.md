# envman

**`envman`** is a lightweight, zero-dependency Go CLI tool for managing environment variable templates across local development and CI/CD pipelines—without ever committing secrets to Git.

Instead of manually maintaining `.env.example` files or discovering missing secrets mid-deployment, you define your required keys in a single `env-manifest.yml` file and let `envman` handle the rest.

---

## Features

- **Zero dependencies** — Built strictly with the Go standard library into a single binary.
- **Leak protection** — Strictly rejects `=` signs or arbitrary values in `env-manifest.yml`.
- **Safe local updates** — `--generate` refuses to overwrite an existing `.env`, and `--sync` appends only newly added keys without touching your local values.
- **CI/CD ready** — `--ci` validates `SECRETS_JSON` and `VARS_JSON` and emits native `::error::` annotations for GitHub/Gitea Actions.

---

## Installation

Requires Go 1.21+.

```sh
# Build the binary in the project directory
go build -o envman ./cmd/envman
```

On Windows:

```powershell
go build -o envman.exe ./cmd/envman
```

---

## Quick Start

### 1. Define your manifest (`env-manifest.yml`)

Create an `env-manifest.yml` file in your repository root and commit it to Git. You can group keys into custom sections with intermingled `variable:` and `secret:` entries in the exact order you want them generated:

```yaml
Area1:
  - variable: APP_ENV
  - secret: DATABASE_PASSWORD

Area2:
  - variable: LOG_LEVEL
  - secret: API_KEY
```

*(Shorthand top-level `secrets:` and `variables:` sections with untagged `- KEY_NAME` items are also supported.)*

**Manifest rules:**
- Keys must be uppercase snake case (`^[A-Z][A-Z0-9_]*$`).
- Duplicate keys, duplicate sections, and `=` characters are rejected to prevent accidental value leaks.

### 2. Generate your local `.env`

When onboarding to a project for the first time, generate an empty `.env` template:

```sh
./envman --generate
```

This creates a `.env` file grouped by your sections in exact order:

```dotenv
# --- Area1 ---
APP_ENV=
DATABASE_PASSWORD=

# --- Area2 ---
LOG_LEVEL=
API_KEY=
```

> **Note:** If `.env` already exists, `--generate` aborts with an error so you never accidentally wipe your local configuration.

### 3. Keep `.env` in sync

When keys are added, removed, or reordered in `env-manifest.yml`, run:

```sh
./envman --sync
```

`envman` safely rewrites `.env` (atomically via a temporary file):
- Preserves all of your existing local values.
- Reorders keys and section headers to match `env-manifest.yml`.
- Adds empty `KEY=` placeholders for newly added keys.
- Moves any keys no longer in the manifest into a `# --- NotUsed ---` section at the bottom so nothing is ever lost.

### 4. Validate the manifest

Check that `env-manifest.yml` is properly formatted and contains no leaked values (great for pre-commit hooks or PR checks):

```sh
./envman --check-manifest
```

---

## CI/CD Integration

Use `--ci` in your pipeline to fail fast if any required secret or variable is missing before building or deploying.

`envman --ci` automatically adapts to your CI provider:
- **JSON mode (GitHub Actions / Gitea Actions):** If `SECRETS_JSON` or `VARS_JSON` is set, keys are validated against those JSON objects.
- **Environment mode (GitLab CI, CircleCI, Jenkins, Azure DevOps, Bitbucket, Buildkite):** If `SECRETS_JSON` / `VARS_JSON` are not set, `envman` automatically checks each key directly in the runner's process environment.

### GitHub Actions / Gitea Actions

```yaml
jobs:
  validate-env:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Validate manifest syntax
        run: ./envman --check-manifest

      - name: Verify CI secrets and variables
        env:
          SECRETS_JSON: ${{ toJSON(secrets) }}
          VARS_JSON: ${{ toJSON(vars) }}
        run: ./envman --ci
```

### GitLab CI / CircleCI / Jenkins / Azure DevOps

No extra JSON mapping is needed—just run `envman --ci` in any job where your pipeline injects its secrets and variables:

```yaml
validate-env:
  script:
    - ./envman --check-manifest
    - ./envman --ci
```

If any key from `env-manifest.yml` is missing or empty, `envman` prints an error for each missing item and exits with status code `1`:

```text
::error::Missing required secret: DATABASE_PASSWORD
::error::Missing required variable: APP_ENV
```

Values are validated strictly in memory and are never printed to logs.

---

## CLI Reference

### Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--manifest` | `-m` | `env-manifest.yml` | Path to the manifest file |
| `--output` | `-o` | `.env` | Target `.env` file path |

### Actions (choose one)

| Action | Description |
| --- | --- |
| `--generate` | Create a new `.env` template from the manifest (fails if target exists) |
| `--sync` | Append newly added manifest keys to an existing `.env` file |
| `--check-manifest` | Validate `env-manifest.yml` syntax and ensure no values are leaked |
| `--ci` | Verify all manifest keys exist in `SECRETS_JSON` and `VARS_JSON` |

### Custom paths example

```sh
./envman -m config/env-manifest.yml -o .env.local --sync
```

---

## Development

Run the test suite:

```sh
go test -v ./...
```

## Releases

Cross-platform static binaries (`linux`, `darwin`, `windows` × `amd64`, `arm64`) with SHA-256 `checksums.txt` are built automatically when pushing a version tag (tags with a hyphen like `-beta.1` are automatically marked as GitHub **Pre-releases**):

```sh
git tag v0.1.0-beta.1
git push origin v0.1.0-beta.1
```

To build all release targets locally into `dist/`:

```powershell
.\scripts\build-release.ps1 -Version v0.1.0-beta.1
```

<div align="center">

<img src="https://raw.githubusercontent.com/itskdhere/envlock/main/winres/icon.png" alt="EnvLock logo" width="128">

# EnvLock (`el`)

[![CI](https://github.com/itskdhere/envlock/actions/workflows/ci.yml/badge.svg)](https://github.com/itskdhere/envlock/actions/workflows/ci.yml)
&nbsp;
[![Release](https://github.com/itskdhere/envlock/actions/workflows/release.yml/badge.svg)](https://github.com/itskdhere/envlock/actions/workflows/release.yml)
&nbsp;
[![Downloads](https://img.shields.io/github/downloads/itskdhere/envlock/total?logo=github&label=Downloads)](https://github.com/itskdhere/envlock/releases)
&nbsp;
[![Version](https://img.shields.io/github/v/release/itskdhere/envlock?logo=semver&label=Version)](https://github.com/itskdhere/envlock/releases/latest)
&nbsp;
[![License](https://img.shields.io/github/license/itskdhere/envlock?logo=opensourceinitiative&label=License)](LICENSE)

</div>

Zero-cloud, tamper-evident encryption for your `.env` files.  
Keep `.env` local and out of Git, and commit an encrypted snapshot (`env.lock`) instead. Each teammate decrypts it with their own key.

📖 **Docs:** [envlock.itskdhere.com/docs](https://envlock.itskdhere.com/docs) · **Changelog:** [envlock.itskdhere.com/changelog](https://envlock.itskdhere.com/changelog) ([`CHANGELOG.md`](CHANGELOG.md))

## 🚀 Key Features

- **Zero Cloud & Zero SaaS:** Curve25519 (X25519) key exchange and AES-256-GCM envelope encryption. No accounts, tokens, or servers. The only network call is an optional GitHub Releases update check at most once every 6 hours (skipped in CI/non-TTY; disable with `ENVLOCK_NO_UPDATE_CHECK=1`).
- **Fast:** Push and pull are near-instant, using Go's hardware-accelerated standard library cryptography.
- **Byte-for-Byte Fidelity:** Comments, blank lines, section dividers, multiline values, and quoting come back exactly as written.
- **Tamper-Evident:** Every `env.lock` is authenticated by whoever pushed it (pairwise X25519 + HMAC-SHA256), so hand edits and forged files are caught.
- **No Keys on the Command Line:** Private keys are never accepted as CLI arguments, so they can't leak into `ps aux` or shell history.
- **Short Alias:** Use `envlock` or just `el`.

## ⚡ Install

Use one method per machine. To switch, uninstall with the old one first.

**Bash script (macOS & Linux)**

```bash
curl -fsSL https://envlock.itskdhere.com/install | bash
```

**PowerShell script (Windows)**

```powershell
irm https://envlock.itskdhere.com/install | iex
```

**Homebrew (macOS & Linux)**

```bash
brew install itskdhere/tap/envlock
```

**Go**

```bash
go install github.com/itskdhere/envlock@latest
```

This installs only `envlock`. The other methods also add the `el` alias.

For updating, uninstalling, pinning a specific version, or reading the scripts directly ([`install.sh`](https://envlock.itskdhere.com/install.sh), [`install.ps1`](https://envlock.itskdhere.com/install.ps1)), see the [installation docs](https://envlock.itskdhere.com/docs/installation).

## 🛠️ Quick Start

```bash
el init               # add safety rules to .gitignore and .gitattributes
el keygen             # create your keypair
el push               # encrypt .env -> env.lock (commit this file)
el pull               # decrypt env.lock -> .env
el run -- npm start   # or run directly with secrets in memory, no .env on disk
```

## 📖 Command Reference

| Command             | Alias                       | Description                                                                                                                                                                                              |
| :------------------ | :-------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `envlock init`      | `el init`                   | Prepares project safety defaults (`.gitignore`, `.gitattributes`, sample `.env`)                                                                                                                         |
| `envlock keygen`    | `el keygen`                 | Generates a Curve25519 X25519 keypair (`-l` / `--local`, `-g` / `--global`, `-o` / `--out`, `--stdout`, `-y` / `--force`)                                                                                |
| `envlock whoami`    | `el whoami`, `id`           | Prints your active public key and vault authorization status (`-a` / `--all` to list all key sources)                                                                                                    |
| `envlock push`      | `el push`, `enc`, `encrypt` | Encrypts `.env` into `env.lock` for all authorized recipients (`-r` / `--recursive`, `-y` / `--force`)                                                                                                   |
| `envlock pull`      | `el pull`, `dec`, `decrypt` | Decrypts `env.lock` into `.env`, asking before overwriting local changes (`-r` / `--recursive`, `-y` / `--force`)                                                                                        |
| `envlock run`       | `el run`                    | Runs `-- <command>` with vault variables injected in memory (`--no-override`)                                                                                                                            |
| `envlock recipient` | `el recipient`, `rec`       | `list` (`ls`), `add <pubkey>` (`-n` / `--name`), `name <pubkey\|name> <new-name>` (`--clear`), `remove` (`rm`) `<pubkey\|name>` (`-r` / `--recursive` on all; `-y` / `--force` on `add`/`name`/`remove`) |
| `envlock version`   | `el version`, `el -v`       | Prints version, commit hash, and target OS/architecture                                                                                                                                                  |

Common flags: `-e` / `--env <name>` and `-f` / `--file <path>` on `init`, `whoami`, `push`, `pull`, `run`, and `recipient`; `--key-file <path>` (or `-` for stdin) on `whoami`, `push`, `pull`, `run`, and `recipient` (optional for `recipient list`).

Shell completion (including `-e` environment names): `envlock completion bash|zsh|fish|powershell`. Set `NO_COLOR=1` for plain output.

## 📚 Documentation

Full guides and reference live at [envlock.itskdhere.com/docs](https://envlock.itskdhere.com/docs):

- **Getting Started:** [Quick Start](https://envlock.itskdhere.com/docs/quick-start) · [Installation, Updating & Uninstalling](https://envlock.itskdhere.com/docs/installation)
- **Concepts:** [Keys](https://envlock.itskdhere.com/docs/keys) · [Security & Tamper Detection](https://envlock.itskdhere.com/docs/security) · [How It Works](https://envlock.itskdhere.com/docs/how-it-works)
- **Guides:** [Team Access & `CODEOWNERS`](https://envlock.itskdhere.com/docs/team-access) · [Multiple Environments](https://envlock.itskdhere.com/docs/environments) · [Monorepos](https://envlock.itskdhere.com/docs/monorepos) · [CI/CD (Zero-Disk)](https://envlock.itskdhere.com/docs/ci-cd) · [Troubleshooting](https://envlock.itskdhere.com/docs/troubleshooting)
- **Reference:** [Commands](https://envlock.itskdhere.com/docs/commands) · [Configuration](https://envlock.itskdhere.com/docs/configuration)
- **AI Resources:** [MCP Server](https://envlock.itskdhere.com/docs/mcp) · [`llms.txt` & Markdown](https://envlock.itskdhere.com/docs/llms-txt)

## 🔒 Verifying Releases

All release binaries and archives carry signed build provenance (Sigstore and GitHub Artifact Attestations). Verify one with the GitHub CLI:

```bash
# Installed binary (macOS / Linux)
gh attestation verify "$(command -v envlock)" --repo itskdhere/envlock

# Installed binary (Windows PowerShell)
gh attestation verify (Get-Command envlock.exe).Source --repo itskdhere/envlock

# Downloaded release archive
gh attestation verify envlock_*_linux_amd64.tar.gz --repo itskdhere/envlock
```

`go install` and source builds are compiled on your machine, so only binaries from the other install methods can be verified.

## 🧑‍💻 Building from Source

Requires the Go version in [`go.mod`](go.mod) and `make`.

```bash
make build   # bin/envlock and bin/el
make test    # go test -v ./...
```

Without `make`, `go build .` builds `envlock` in the current directory.

## 📄 License

Licensed under the [Apache License 2.0](LICENSE).

## 🎨 Credits

Logo by: [@saptarshiroy39](https://github.com/saptarshiroy39)

<br>

<p align="center">
  <a href="https://youtu.be/dQw4w9WgXcQ">🔐</a>
</p>

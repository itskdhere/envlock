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

Zero-cloud, tamper-evident asymmetric envelope encryption for environment secrets.  
Keep your `.env` files local and uncommitted while securely checking encrypted snapshots (`env.lock`) directly into Git.

## 🚀 Key Features

- **Zero Cloud & Zero SaaS:** Pure Curve25519 (X25519 ECDH) asymmetric key exchange and AES-256-GCM envelope encryption. No cloud accounts, tokens, or servers.
- **Sub-10ms Latency:** Instantaneous push/pull operations with hardware-accelerated standard library cryptography.
- **Byte-for-Byte Fidelity:** Preserves 100% of formatting, comments (`#`), section dividers, multiline values, and custom quoting.
- **Process-Table Hardened:** Strictly disallows passing private keys as CLI argument strings to prevent leaking secrets to `ps aux` or shell histories.
- **Ergonomic Short Alias (`el`):** Ships with both `envlock` and the short alias `el` out of the box.

## ⚡ Quick Install / Update

### macOS & Linux

```bash
curl -fsSL https://envlock.itskdhere.com/install | bash
```

### Windows (PowerShell)

```powershell
irm https://envlock.itskdhere.com/install | iex
```

### Go Developers

```bash
go install github.com/itskdhere/envlock@latest
```

> [!TIP]
> **Prefer direct scripts or want to inspect before running?**
>
> - **macOS / Linux:** [`https://envlock.itskdhere.com/install.sh`](https://envlock.itskdhere.com/install.sh)
> - **Windows:** [`https://envlock.itskdhere.com/install.ps1`](https://envlock.itskdhere.com/install.ps1)

To install a specific release or change the install location, set `ENVLOCK_VERSION` (e.g. `v0.10.0`) or `ENVLOCK_INSTALL_DIR`. With the shell installer, put them right before `bash`: `curl -fsSL https://envlock.itskdhere.com/install | ENVLOCK_VERSION=v0.10.0 bash`.

EnvLock checks GitHub for a new release at most every 6 hours and prints a notice when one is out. That single HTTPS request to github.com is the only network call EnvLock makes. It is skipped in CI and when stderr isn't a terminal. Set `ENVLOCK_NO_UPDATE_CHECK=1` to turn it off.

### Uninstall

#### macOS & Linux

```bash
curl -fsSL https://envlock.itskdhere.com/uninstall | bash
```

#### Windows (PowerShell)

```powershell
irm https://envlock.itskdhere.com/uninstall | iex
```

Or use **Settings > Apps**, or winget:

```powershell
winget uninstall envlock
```

#### Go Developers

```bash
rm "$(go env GOPATH)/bin/envlock"   # envlock.exe on Windows
```

Uninstalling never deletes your keys.

> [!TIP]
> **Prefer direct scripts or want to inspect before running?**
>
> - **macOS / Linux:** [`https://envlock.itskdhere.com/uninstall.sh`](https://envlock.itskdhere.com/uninstall.sh)
> - **Windows:** [`https://envlock.itskdhere.com/uninstall.ps1`](https://envlock.itskdhere.com/uninstall.ps1)

## 🛠️ Quick Start

### 1. Initialize your repository

```bash
envlock init
# or: el init
```

Adds safety rules to `.gitignore` (ignoring `.env`, `.env.*`, `*.key`, and `*.pub` while keeping `.env.example`, `env.lock` and `env.*.lock` tracked) and `.gitattributes` (binary merge protection).

### 2. Generate your identity keypair

```bash
envlock keygen
# or: el keygen
```

Interactively prompts you to choose between saving the keypair locally (in the current project) or globally (in your user config directory). You can bypass the prompt by specifying `--local` (`-l`) or `--global` (`-g`).

Creates `envlock.key` (readable only by you, on every OS) and `envlock.pub` (or `default.key` and `default.pub` when global). EnvLock warns if a local key isn't gitignored, or if another key or existing `env.lock` is already present. In terminals that support OSC 52, the public key is also copied to your clipboard.

> **Tip:** Use `envlock keygen --global` (or `-g`) to store your keypair centrally in your user config directory (`~/.config/envlock/keys/` on Linux, `~/Library/Application Support/envlock/keys/` on macOS, `%APPDATA%\envlock\keys\` on Windows) across all projects.
>
> **Key Precedence:** EnvLock picks the first key found from `--key-file` (path or `-` for stdin), `ENVLOCK_KEY`, `ENVLOCK_KEY_PATH`, `./envlock.key` (walking up to the Git root), then global `default.key`. `push` and `pull` print which key source was used; use `--key-file <path>` or `ENVLOCK_KEY_PATH` to switch keys or authorize a new local key using an existing global key.

### 3. Encrypt local `.env` into `env.lock`

```bash
envlock push
# or: el push
```

Encrypts your plaintext `.env` into a tamper-evident `env.lock` file. You can safely commit `env.lock` to Git. Later pushes re-encrypt for the same recipients and need a key that can decrypt the current `env.lock`.

Editing `env.lock` by hand, including its recipient list, makes decryption fail. Each push also signs the envelope with the pusher's key (`pusher` and per-recipient `pusher_auth`), and `pull` and `run` refuse an `env.lock` signed by a key your machine hasn't verified before. Treat unexpected `env.lock` recipient additions in pull requests with care.

### 4. Decrypt `env.lock` into local `.env`

```bash
envlock pull
# or: el pull
```

Restores the exact `.env` file byte-for-byte. If local unpushed changes exist, EnvLock lists which variables were added, modified, or removed locally and asks before overwriting (`--force` / `-y` to bypass).

### 5. Run commands with secrets injected in memory

```bash
envlock run -- npm start
# or: el run -e prod -- ./deploy.sh
```

Decrypts `env.lock` in memory and runs the command with its variables in the environment. No plaintext `.env` is ever written to disk. Vault variables override host variables unless you pass `--no-override`. Stdin/stdout/stderr, `Ctrl+C`, and the exit code pass straight through. If your local `.env` differs from `env.lock`, EnvLock warns you and uses the vault's values.

`$VAR` and `${VAR}` in unquoted and double-quoted values expand from earlier keys, then the host environment (unknown references are left as-is). Use single quotes, or `\$` inside double quotes, to keep a literal `$`.

## 👥 Team Access

Each teammate runs `envlock keygen` and shares their `el_pub_...` key. Anyone who can already decrypt `env.lock` can manage who else can:

```bash
el recipient ls                  # list the public keys env.lock is encrypted for
el recipient add el_pub_...      # authorize a teammate
el recipient rm el_pub_...       # revoke a teammate
```

In a terminal, `ls` marks your own key with `(you)` and shows the active (and any shadowed) key source. When piped, it prints one bare key per line for scripts (deduplicated when using `-r`).

`add` and `rm` decrypt `env.lock` with your key and re-encrypt it under a fresh key for the new recipient list, then you commit the result. A removed key can't decrypt the new `env.lock`, but it can still decrypt older versions in Git history and has already seen the secrets, so rotate them after revoking access.

Each `push`, `add`, and `rm` signs `env.lock` with the pusher's X25519 key (`pusher` + per-recipient `pusher_auth` HMAC-SHA256) and verifies it before decrypting. `push`, `pull`, `run`, `add`, and `rm` remember which keys were verified for each `env.lock` (updating when keys are removed). Anyone with write access, including a removed teammate, can still commit a new `env.lock` that adds their own key and signs it with that key, so on a machine that has verified this `env.lock` before:

- If the signing key is one you haven't verified, `run` refuses to decrypt, and `pull` asks before trusting it (even with `-y`). A new teammate's first push needs this one-time confirmation, so check the key with your team first.
- If a verified teammate signed it but added unexpected keys, `pull` and `run` warn about them, and `push`, `add`, and `rm` ask before encrypting for them (`-y` / `--force` skips the question).
- Once a signed `env.lock` has been verified, unsigned ones are rejected.

The very first run on a fresh machine or CI runner still trusts whatever `recipients` `env.lock` lists, so review `recipients` changes in pull requests.

Each `push`, `add`, and `rm` rewrites the whole file, so changes to `env.lock` on two branches can't be merged: Git makes you keep one side, and keeping the side without an `rm` restores the removed key. `pull` and `run` warn about the restored key on any machine that has verified this `env.lock` after the removal, and `push`, `add`, and `rm` ask before encrypting for it again; always pull the latest `env.lock` before running these commands. `rm` also asks before removing your own key.

To make sure no one can merge an `env.lock` change without approval, give the lock files owners on GitHub (or the equivalent on your Git host) with a `.github/CODEOWNERS` file:

```
env.lock      @your-org/secrets-admins
env.*.lock    @your-org/secrets-admins
```

Then protect your default branch with **Require a pull request before merging** and **Require review from Code Owners**. GitHub then blocks merging any change to `env.lock`, including a forged one or a merge that restores a removed key, until one of those owners approves it.

## ⚙️ CI/CD (Zero-Disk)

Store your private key as a CI secret and expose it as `ENVLOCK_KEY`:

```yaml
- run: envlock run -- npm test
  env:
    ENVLOCK_KEY: ${{ secrets.ENVLOCK_KEY }}
```

The key itself is never passed on to the command. If no key can be resolved, EnvLock fails immediately instead of waiting for input.

Exit codes are the command's own, or `125` if EnvLock fails (e.g. no key), `126` if the command can't be executed, and `127` if it isn't found, so CI can tell a secrets failure from a test failure.

## 📁 Multi-Environment Support

Work seamlessly with multiple environments using the `-e` / `--env` flag:

```bash
# Encrypt .env.staging -> env.staging.lock
el push -e staging

# Decrypt env.staging.lock -> .env.staging
el pull -e staging

# Production
el push -e prod
el pull -e prod
```

## 🗂️ Monorepos & Subdirectories

Vault commands (`push`, `pull`, `run`, `recipient`) act on the current directory by default. Run `el init` once at the repo root—its `.gitignore` and `.gitattributes` rules cover all subdirectories automatically, and a local `envlock.key` at the repo root works from any subdirectory.

To cover the whole tree from the repo root, add `-r` / `--recursive` to `push`, `pull`, or `recipient ls|add|rm`:

```bash
el push -r                       # every .env below here -> its own env.lock next to it
el pull -r                       # every env.lock below here -> its own .env next to it
el pull -r -e prod               # every env.prod.lock -> .env.prod
el recipient add -r el_pub_...   # authorize a teammate across every vault (skips vaults they already have)
```

To target a single subdirectory from the repo root without `cd`, pass `-f` / `--file` with either `.env` or `env.lock` (`-f` cannot be combined with `-e` or `-r`):

```bash
el recipient add el_pub_... -f apps/api/env.lock   # authorize in apps/api/env.lock only
el pull -f apps/api/.env.prod                      # decrypt apps/api/env.prod.lock -> apps/api/.env.prod
el run -f apps/api/.env -- npm start               # inject only apps/api/env.lock into memory
```

Hidden directories (`.git`, `.venv`, ...), `node_modules`, `vendor`, and `__pycache__` are skipped by `-r`. Under `recipient add -r` / `rm -r`, vaults where the key is already present (`add`) or absent (`rm`) are skipped; any real failure in one directory is reported while the rest still run, and the command exits non-zero if any failed.

## 📖 Command Reference

| Command             | Alias                 | Description                                                                                                               |
| :------------------ | :-------------------- | :------------------------------------------------------------------------------------------------------------------------ |
| `envlock init`      | `el init`             | Prepares project safety defaults (`.gitignore`, `.gitattributes`, sample `.env`)                                          |
| `envlock keygen`    | `el keygen`           | Generates a Curve25519 X25519 keypair (`-l` / `--local`, `-g` / `--global`, `-o` / `--out`, `--stdout`, `-y` / `--force`) |
| `envlock push`      | `el push`, `enc`      | Encrypts raw `.env` bytes into `env.lock` for all authorized recipients (`-r`, `-y` / `--force`)                          |
| `envlock pull`      | `el pull`, `dec`      | Decrypts `env.lock` with uncommitted changes warning/prompt (`-y` / `--force`, `-r`)                                      |
| `envlock run`       | `el run`              | Runs `-- <command>` with vault variables injected in memory (`--no-override`)                                             |
| `envlock recipient` | `el recipient`, `rec` | Lists (`ls`), adds (`add <pubkey>`), or removes (`rm <pubkey>`) authorized public keys (`-r`, `-y` / `--force`)           |
| `envlock version`   | `el version`          | Prints semantic version, commit hash, and target architecture                                                             |

Global flags on vault commands: `-e` / `--env <name>`, `-f` / `--file <path>`, and `--key-file <path>` (or `-` for stdin). Shell completion (including `-e` environment names) is available via `envlock completion bash|zsh|fish|powershell`. Set `NO_COLOR=1` for plain, uncolored output.

## 🔒 Security & Verification

All official release binaries and archives are signed with **cryptographic build provenance** using Sigstore and GitHub Artifact Attestations.

You can verify the authenticity and integrity of any downloaded binary or release asset using the GitHub CLI:

```bash
gh attestation verify <path-to-binary-or-archive> --repo itskdhere/envlock
```

#### Examples:

```bash
# Verify your installed binary (macOS / Linux)
gh attestation verify $(which envlock) --repo itskdhere/envlock

# Verify Windows binary (PowerShell)
gh attestation verify (Get-Command envlock.exe).Source --repo itskdhere/envlock

# Verify a downloaded release archive
gh attestation verify envlock_*_linux_amd64.tar.gz --repo itskdhere/envlock
```

## 🎨 Credits

Logo by: [@saptarshiroy39](https://github.com/saptarshiroy39)

<br>

<p align="center">
  <a href="https://youtu.be/dQw4w9WgXcQ">🔐</a>
</p>

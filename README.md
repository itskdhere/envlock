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
[![WinGet](https://img.shields.io/winget/v/itskdhere.envlock?label=WinGet&logo=data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAACAAAAAgCAYAAABzenr0AAAACXBIWXMAAAsTAAALEwEAmpwYAAAAAXNSR0IArs4c6QAAAARnQU1BAACxjwv8YQUAAATKSURBVHgBvVY9iFxVFD7vZzbObLI7QiCFK5l0CtEmEBFXK0khCJZaJGkk2CjYWFmMYLFabaGFYqOtrtgFJMKu7rQJiII27hhIQgjkZzc72X377jk59%2Bfcn%2FdmSLPkMY%2F35t5zz%2FnOd7577sugcX13af4iIK3yax8O88pgDFk2fP%2Fb3e%2Fj4bxlSDg89ODGLwxcYslVNgcO6mxAxIAzs0gjFwfuYQez2Lf7k5iS%2FW%2Bs%2BcX57D8RwI27yIvcCrnEU5ROiiCyicbJmWWZIKRmuGB%2B5fMXuPYFU0SHT396jSHH4Zuf%2FmO0EDSA%2BfApBNcXayH3WvAlqGoaTDV3xTN1RDPgBAItytN1M%2BYaWvAAxneqtO5ga0ezxoxzV%2FhYaRDeja1E9TaCzpluXf7kIipaJdl6vJB0qiSKBxvQAyHzPx4zdjImwYzdlDnxBzTm7TMsOfiQB%2Fpk%2BfWBBYRfhOSD28QjIAnQENTb%2B2QCGNJaIFotEdXA2mKMLnKkfxhKoRdjkkk611pP0RMCa5bBPjOgfD3aDhGCb0wcSwkooTzSi%2FOFwoCsb5S0TIOm2cTGng0NiscXT74Kz515F%2BpqArf%2B%2FAUebI3SzA1%2B9LSHBNMEciJlDI1jvcBQbN%2B5PPZ2c8Tv2q6qDuDES29DMdeDI0ePw9KZ92Cfx2SduVXtfIpWbAztjzTrLmZpDQK9njapaaJie%2B1xsLn5434s73QNgE7RcbYwk9WmaFmEtZtsiybWhYhIA1ZKBTrdUznGAvBQRqulAExiGABBENQ2knFx5kGohBGzTtNKRaNHxNoR%2B1jAWoQadTP7hC6I9m5w1mTA136GqD0oSUJ3StAMYLr%2FwwIMZZAAAGZRCBQAaKEqVadlSzKGBJj%2BodGABIozjDSg5xcHy7B09jyoahduXluDe39dcar2VeD6Iyyceh2eP3uBtybbXf0RHvy30aIc4gQtAypMesEEtNWBghMvvwMFK13fJ1%2B7BNsP9xzmgKB%2FahkGyx%2BYd709l165ALf%2F%2FQ2OFOHwmsa2F6GpSWYzieu%2BX9UcuOdLoK%2FT5z70dgLi9LmPEpvJw22o9mvoPFPYYBgOOHuG2paek2s2pkm47WXeSRk2cv6MuvbrN144%2BkZESA4iGadwQP298QOvdY3HC9Q%2BlY6p7FyOfsIBcZ1KDDucwPbWBmz%2B%2FKV3Ht%2BIIbAwMlr7Ana21s1akO4XAbdlVq4VR9snZB%2Faslb9QreEveubMJoBIl47WluB3f83YKFX8loESdCC0InVJnsLSOmzIPR9iujCiBFdhoVeAY%2Bu%2FwGbnJ1kiglwMnMTDr7Itq3gaM%2BFmHH9zBPqKQISBcAExO8caCVRsgn%2B0wpMxuscvDS1F3%2F%2BgCPlS2FiujKXaf9uNwyK%2BoL%2BhNbZ3eMsR2sIL75xHrq9Y3D18tec%2BTr05zu8k8IJmDSlRn8RLWSjr94iajSH0LanH0y1ItiZVHB358CsefZoB451C87cN5Oo5WKyPmnvQI6BZpdqHMGhtdpMcq6vDtidsztaB86ilkuNwyxlIvIL5osI7%2FNbX3%2F3%2BYNGmgXR1NKIszKHNOg04BGLoXH6JjbOea9%2FzCDGKDvBUBaU67%2BGnIiEMWuPvmnJDkKMd1VoPuT2PlHthEj32dFnjwHyoyxxYbuU3QAAAABJRU5ErkJggg%3D%3D)](https://github.com/microsoft/winget-pkgs/tree/master/manifests/i/itskdhere/envlock)
&nbsp;
[![License](https://img.shields.io/github/license/itskdhere/envlock?logo=opensourceinitiative&label=License)](LICENSE)

</div>

Zero-cloud, tamper-evident encryption for your `.env` files.  
Keep `.env` local and out of Git, and commit an encrypted snapshot (`env.lock`) instead. Each teammate decrypts it with their own key.

📖 **Docs:** [envlock.itskdhere.com/docs](https://envlock.itskdhere.com/docs)

## 🚀 Key Features

- **Zero Cloud & Zero SaaS:** Curve25519 (X25519) key exchange and AES-256-GCM envelope encryption. No accounts, tokens, or servers.
- **Fast:** Push and pull are near-instant, using Go's hardware-accelerated standard library cryptography.
- **Byte-for-Byte Fidelity:** Comments, blank lines, section dividers, multiline values, and quoting come back exactly as written.
- **Tamper-Evident:** Every `env.lock` is signed by whoever pushed it, so hand edits and forged files are caught.
- **No Keys on the Command Line:** Private keys are never accepted as CLI arguments, so they can't leak into `ps aux` or shell history.
- **Short Alias:** Use `envlock` or just `el`.

## ⚡ Install

Use one method per machine. To switch, uninstall with the old one first.

**Homebrew (macOS & Linux)**

```bash
brew install itskdhere/tap/envlock
```

**WinGet (Windows)**

```powershell
winget install itskdhere.envlock
```

**Bash script (macOS & Linux)**

```bash
curl -fsSL https://envlock.itskdhere.com/install | bash
```

**PowerShell script (Windows)**

```powershell
irm https://envlock.itskdhere.com/install | iex
```

**Go**

```bash
go install github.com/itskdhere/envlock@latest
```

This installs only `envlock`. The other methods also add the `el` alias.

The scripts are also available directly: [`install.sh`](https://envlock.itskdhere.com/install.sh), [`install.ps1`](https://envlock.itskdhere.com/install.ps1).

To install a specific release or change the install location with them, set `ENVLOCK_VERSION` (e.g. `v0.11.0`) or `ENVLOCK_INSTALL_DIR`. With the Bash script, put them right before `bash`:

```bash
curl -fsSL https://envlock.itskdhere.com/install | ENVLOCK_VERSION=v0.11.0 bash
```

With the PowerShell script, set them first:

```powershell
$env:ENVLOCK_VERSION = "v0.11.0"; irm https://envlock.itskdhere.com/install | iex
```

## 🔄 Update

Update with the same method you installed with.

**Homebrew**

```bash
brew upgrade envlock
```

**WinGet**

```powershell
winget upgrade itskdhere.envlock
```

**Bash script (macOS & Linux)**

```bash
curl -fsSL https://envlock.itskdhere.com/install | bash
```

**PowerShell script (Windows)**

```powershell
irm https://envlock.itskdhere.com/install | iex
```

**Go**

```bash
go install github.com/itskdhere/envlock@latest
```

**Update notices:** EnvLock checks GitHub for a new release at most every 6 hours and prints a notice, with the update command for the way you installed it, when one is out. That single HTTPS request to github.com is the only network call EnvLock makes. It is skipped in CI and when stderr isn't a terminal. Set `ENVLOCK_NO_UPDATE_CHECK=1` to turn it off.

## 🗑️ Uninstall

**Homebrew**

```bash
brew uninstall envlock
```

**WinGet**

```powershell
winget uninstall itskdhere.envlock
```

**Bash script (macOS & Linux)**

```bash
curl -fsSL https://envlock.itskdhere.com/uninstall | bash
```

**PowerShell script (Windows)**

```powershell
irm https://envlock.itskdhere.com/uninstall | iex
```

**Settings > Apps (Windows)**

Open **Settings > Apps > Installed apps**, find **EnvLock**, and choose **Uninstall**. This works for WinGet and install script installs.

**Go**

```bash
rm "$(go env GOPATH)/bin/envlock"   # envlock.exe on Windows
```

Uninstalling never deletes your keys. The scripts are also available directly: [`uninstall.sh`](https://envlock.itskdhere.com/uninstall.sh), [`uninstall.ps1`](https://envlock.itskdhere.com/uninstall.ps1).

## 🛠️ Quick Start

```bash
el init               # add safety rules to .gitignore and .gitattributes
el keygen             # create your keypair
el push               # encrypt .env -> env.lock (commit this file)
el pull               # decrypt env.lock -> .env
el run -- npm start   # run a command with secrets in memory, no .env on disk
```

### `el init`

- Adds rules to `.gitignore`: ignore `.env`, `.env.*`, `*.key`, and `*.pub`, but keep `.env.example`, `env.lock`, and `env.*.lock` tracked.
- Adds rules to `.gitattributes` that tell Git never to merge lock files line by line.
- Creates a sample `.env` if neither `.env` nor `env.lock` exists yet.

### `el keygen`

Asks where to save your keypair: in the project (`envlock.key` / `envlock.pub`) or globally (`default.key` / `default.pub`, see [Keys](#-keys)). Skip the question with `--local` (`-l`) or `--global` (`-g`).

The private key is readable only by you, on every OS. Share the public key (`el_pub_...`) with your team. In terminals that support OSC 52, it's also copied to your clipboard. EnvLock warns if a local key isn't gitignored, if another key takes precedence over it, or if an existing `env.lock` isn't encrypted for it yet.

### `el push`

Encrypts `.env` into `env.lock`, which is safe to commit.

- The first push encrypts for your key only. Later pushes keep the same recipients and need a key that can decrypt the current `env.lock`.
- If `env.lock` changed since your last pull or push (say, a teammate pushed), EnvLock lists the variables your push would modify or delete and asks first.

### `el pull`

Restores `.env` exactly as it was pushed. If your local `.env` differs, EnvLock lists which variables were added, modified, or removed locally and asks before overwriting.

Use `-y` / `--force` on `push` or `pull` to skip these questions.

### `el run`

```bash
el run -- npm start
el run -e prod -- ./deploy.sh
```

Decrypts `env.lock` in memory and runs the command with its variables in the environment. No plaintext `.env` is written to disk.

- Vault variables override host variables, unless you pass `--no-override`.
- Stdin/stdout/stderr, `Ctrl+C`, and the exit code pass straight through.
- If your local `.env` differs from `env.lock`, EnvLock warns you and uses the vault's values.
- `$VAR` and `${VAR}` in unquoted and double-quoted values expand from earlier keys, then the host environment. Unknown references are left as-is. Use single quotes, or `\$` inside double quotes, for a literal `$`.

## 🔑 Keys

Global keys live in your user config directory:

- **Linux:** `~/.config/envlock/keys/`
- **macOS:** `~/Library/Application Support/envlock/keys/`
- **Windows:** `%APPDATA%\envlock\keys\`

EnvLock uses the first key it finds, in this order:

1. `--key-file <path>` (or `--key-file -` to read it from stdin)
2. `ENVLOCK_KEY` (the key itself)
3. `ENVLOCK_KEY_PATH` (path to a key file)
4. `envlock.key` in the current directory, then each parent directory up to the Git root
5. The global `default.key`

`push` and `pull` print which key they used. To use a different one, pass `--key-file` or set `ENVLOCK_KEY_PATH`.

## 👥 Team Access

Each teammate runs `el keygen` and shares their `el_pub_...` key. Anyone who can already decrypt `env.lock` can manage who else can:

```bash
el recipient ls                  # list the public keys env.lock is encrypted for
el recipient add el_pub_...      # authorize a teammate
el recipient rm el_pub_...       # revoke a teammate
```

`add` and `rm` re-encrypt `env.lock` under a fresh key. Commit the result. In a terminal, `ls` marks your own key with `(you)` and shows which key source is active. When piped, it prints one key per line for scripts.

A removed key can't decrypt the new `env.lock`, but it can still decrypt older versions in Git history, and that person has already seen the secrets. **Rotate the secrets after revoking access.**

### How tampering is caught

- Editing `env.lock` by hand, including its recipient list, makes decryption fail.
- Every `push`, `add`, and `rm` signs `env.lock` with the pusher's key. Each machine remembers which keys it has verified for each `env.lock`.
- If `env.lock` is signed by a key you haven't verified, `run` refuses to decrypt it and `pull` asks before trusting it (even with `-y`). A new teammate's first push needs this one-time confirmation, so check their key with your team first.
- If a verified teammate signed it but added unexpected keys, `pull` and `run` warn you, and `push`, `add`, and `rm` ask before encrypting for those keys (`-y` skips the question).
- Once a signed `env.lock` has been verified, unsigned ones are rejected.

**What it can't stop:** anyone with write access to the repo, including a removed teammate, can commit a new `env.lock` that adds their own key. Also, the first run on a fresh machine or CI runner trusts whatever recipients `env.lock` lists. So **review every `env.lock` change in pull requests.**

### Merge conflicts

Each `push`, `add`, and `rm` rewrites the whole file, so `env.lock` changes on two branches can't be merged. Git makes you keep one side. If you keep the side without an `rm`, the removed key comes back. EnvLock warns about it on machines that saw the removal, but to avoid it, always get the latest `env.lock` from Git before running `push`, `add`, or `rm`. `rm` also asks before removing your own key.

### Require approval for `env.lock` changes (GitHub)

Add a `.github/CODEOWNERS` file:

```
env.lock      @your-org/secrets-admins
env.*.lock    @your-org/secrets-admins
```

Then protect your default branch with **Require a pull request before merging** and **Require review from Code Owners**. No change to `env.lock` can then be merged, forged or not, until one of those owners approves it.

## ⚙️ CI/CD (Zero-Disk)

1. Create a key for CI: `el keygen --stdout` prints a keypair without writing any files.
2. Authorize it: `el recipient add el_pub_...`, then commit `env.lock`.
3. Store the private key as a CI secret and expose it as `ENVLOCK_KEY`:

```yaml
- run: envlock run -- npm test
  env:
    ENVLOCK_KEY: ${{ secrets.ENVLOCK_KEY }}
```

The key is never passed on to the command. If no key is found, EnvLock fails right away instead of waiting for input.

Exit codes are the command's own, or `125` if EnvLock fails (e.g. no key), `126` if the command can't be executed, and `127` if it isn't found, so CI can tell a secrets failure from a test failure.

## 📁 Multiple Environments

Use `-e` / `--env` to pick an environment:

```bash
el push -e staging   # .env.staging -> env.staging.lock
el pull -e staging   # env.staging.lock -> .env.staging
el run -e prod -- ./deploy.sh
```

## 🗂️ Monorepos & Subdirectories

Commands work on the current directory. Run `el init` once at the repo root. Its rules cover every subdirectory, and a root `envlock.key` is found from any subdirectory.

To act on the whole tree, add `-r` / `--recursive` to `push`, `pull`, or `recipient ls|add|rm`:

```bash
el push -r                       # every .env below here -> its own env.lock
el pull -r                       # every env.lock below here -> its own .env
el pull -r -e prod               # every env.prod.lock -> .env.prod
el recipient add -r el_pub_...   # authorize a teammate in every vault
```

`-r` skips hidden directories (`.git`, `.venv`, ...), `node_modules`, `vendor`, and `__pycache__`. `recipient add -r` / `rm -r` skip vaults that already have (or don't have) the key. If one directory fails, the rest still run and the command exits non-zero.

To target one subdirectory without `cd`, pass `-f` / `--file` with a `.env` or `env.lock` path (it can't be combined with `-e` or `-r`):

```bash
el recipient add el_pub_... -f apps/api/env.lock   # only apps/api/env.lock
el pull -f apps/api/.env.prod                      # apps/api/env.prod.lock -> apps/api/.env.prod
el run -f apps/api/.env -- npm start               # only apps/api/env.lock
```

## 📖 Command Reference

| Command             | Alias                       | Description                                                                                                               |
| :------------------ | :-------------------------- | :------------------------------------------------------------------------------------------------------------------------ |
| `envlock init`      | `el init`                   | Prepares project safety defaults (`.gitignore`, `.gitattributes`, sample `.env`)                                          |
| `envlock keygen`    | `el keygen`                 | Generates a Curve25519 X25519 keypair (`-l` / `--local`, `-g` / `--global`, `-o` / `--out`, `--stdout`, `-y` / `--force`) |
| `envlock push`      | `el push`, `enc`, `encrypt` | Encrypts `.env` into `env.lock` for all authorized recipients (`-r`, `-y` / `--force`)                                    |
| `envlock pull`      | `el pull`, `dec`, `decrypt` | Decrypts `env.lock` into `.env`, asking before overwriting local changes (`-r`, `-y` / `--force`)                         |
| `envlock run`       | `el run`                    | Runs `-- <command>` with vault variables injected in memory (`--no-override`)                                             |
| `envlock recipient` | `el recipient`, `rec`       | Lists (`ls`), adds (`add <pubkey>`), or removes (`rm <pubkey>`) authorized public keys (`-r`, `-y` / `--force`)           |
| `envlock version`   | `el version`, `el -v`       | Prints version, commit hash, and target OS/architecture                                                                   |

Flags on `push`, `pull`, `run`, and `recipient`: `-e` / `--env <name>`, `-f` / `--file <path>`, and `--key-file <path>` (or `-` for stdin).

Shell completion (including `-e` environment names): `envlock completion bash|zsh|fish|powershell`. Set `NO_COLOR=1` for plain output.

## 🔒 Verifying Releases

All release binaries and archives carry signed build provenance (Sigstore and GitHub Artifact Attestations). Verify one with the GitHub CLI:

```bash
gh attestation verify <path-to-binary-or-archive> --repo itskdhere/envlock
```

For example:

```bash
# Installed binary (macOS / Linux)
gh attestation verify $(which envlock) --repo itskdhere/envlock

# Installed binary (Windows PowerShell)
gh attestation verify (Get-Command envlock.exe).Source --repo itskdhere/envlock

# Downloaded release archive
gh attestation verify envlock_*_linux_amd64.tar.gz --repo itskdhere/envlock
```

`go install` builds are compiled on your machine, so only binaries from the other install methods can be verified.

## 🧑‍💻 Building from Source

Requires the Go version in [`go.mod`](go.mod).

```bash
make build   # bin/envlock and bin/el
make test    # go test -v ./...
```

## 🎨 Credits

Logo by: [@saptarshiroy39](https://github.com/saptarshiroy39)

<br>

<p align="center">
  <a href="https://youtu.be/dQw4w9WgXcQ">🔐</a>
</p>

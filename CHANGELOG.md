# Changelog

All notable changes to EnvLock are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.12.0] - 2026-12-27

### Added

- Optional authenticated recipient names in `env.lock` (`version: 1`, `name` field with `omitempty`): `recipient add --name` (`-n`), `recipient name <pubkey|name> <new-name>` (`--clear`), and `recipient rm <pubkey|name>`, shown in `recipient ls`, `whoami`, and warnings/trust prompts. Vaults without names stay compatible with older releases; once a name is set, `<= v0.11.0` clients must upgrade.
- `whoami` command (alias `id`) to print your active public identity key (`el_pub_...`), check `env.lock` authorization, list all key sources with `--all` / `-a`, and emit bare keys when piped.
- Documentation website built with Fumadocs and Next.js at `envlock.itskdhere.com`, including `/docs`, `sitemap.xml`, `robots.txt`, and Open Graph image routes.
- Agent-friendly docs routes: `/llms.txt`, `/llms-full.txt`, per-page `.md` URLs (plus `Accept: text/markdown` negotiation), and an MCP server at `/mcp` and `/api/mcp`.
- Standalone `/changelog` page backed by `CHANGELOG.md`, with a 3-layer major/minor/patch TOC, RSS feed (`/changelog/rss.xml`), pre-release badges, and GitHub release metadata (immutability, commit SHA, verified tag/commit signatures, and direct attestation links).
- Automated Homebrew tap (`itskdhere/tap`) and WinGet (`itskdhere.envlock`) publishing in the release workflow.
- Windows Installed Apps icon and metadata details in `install.ps1`.
- Repository `CHANGELOG.md` bundled into release archives and used for GitHub Release notes (with a warning on missing sections).
- `make bump` release helper (`scripts/bump.go`) and Linux CI version consistency check across `Makefile`, `cmd/version.go`, and `CHANGELOG.md`.

### Changed

- Printed the full active public key in `recipient list` when the active key is not authorized in `env.lock`.
- Printed a confirmation message when `recipient add --name` sets a name, and tightened `whoami --all` (warns on invalid keys to stderr when piped and reports missing or unreadable vaults when `-e`/`-f` is passed) and `whoami` shadowed-key discovery.
- Updated `pull` diff summary to show what pulling will apply (`add from vault`, `overwrite from vault`, `remove, local only`) instead of local-side phrasing.
- Replaced the Cloudflare Worker installer proxy with a Next.js proxy on Vercel.
- Served `/update` (and `/update.sh` / `/update.ps1`) with the install script; re-runs now report `Updating` and update notices point to `/update`.
- Streamlined `README.md` to link full guides to the docs website, listed install scripts before package managers, and temporarily hid WinGet until the package is published.

### Fixed

- Made `recipient name -r` and `recipient rm -r` return an error when a name matches no lock file at all.
- Surfaced non-`ErrNotExist` errors when reading the global private key instead of reporting that no key was found.
- Rejected empty `--name ""` on `recipient add` and errored on ambiguous duplicate names when resolving recipients by name.
- Fixed hero section layout on mobile viewports.

### Security

- Rejected invalid UTF-8 and control or invisible formatting characters (`Cf`) in recipient names, and sanitized unsafe control, formatting, and line/paragraph separator (`Zl`/`Zp`) runes when displaying them.
- Labeled unverified pusher names as `(self-named <name>)` in `pull` trust prompts and errors so an untrusted signer cannot impersonate a teammate.

## [0.11.0] - 2026-12-06

### Added

- Signed vault envelopes with pusher authentication so `push` signs `env.lock` and `pull` rejects vaults from unverified pushers.
- Windows ARM64 release binaries, archive, and installer support.
- Windows executable icon and embedded file/product version metadata.
- Apache License 2.0 (`LICENSE`) and generated `THIRD_PARTY_LICENSES.txt` notices bundled into every release archive.

### Changed

- Protected `push` against stale vault overwrites.
- Skipped recipient confirmation prompts when the recipient list is unchanged.
- Showed long descriptions and global flags in command help output.
- Named the missing `.env` file and its relevant flags in file-not-found errors.
- Showed the active install method's own update command in update notices.
- Deferred to existing Homebrew, WinGet, and `go install` copies inside the install scripts.
- Restructured and simplified `README.md` with logo header, badges, and credits.

## [0.10.0] - 2026-12-05

### Added

- Cross-platform uninstall scripts (`uninstall.sh` and `uninstall.ps1`), Windows Installed Apps registration, and the `/uninstall` installer route.

### Changed

- Pointed update notices and `install.sh` usage examples at `/install`.

### Fixed

- Corrected the macOS key directory comment in `DefaultKeyDir`.

## [0.9.0] - 2026-12-04

### Added

- Recursive monorepo support (`-r`) for discovering and processing vaults across subdirectories, plus single-file targeting (`-f` / `--file`).
- Upward key lookup from nested project directories.

### Changed

- Added stricter flag compatibility checks and improved update notice formatting.

### Fixed

- Fixed commit hint paths and the missing-key search list output.

## [0.8.0] - 2026-11-28

### Added

- Interactive arrow-key selector with fallback for terminal prompts.
- `-l` / `--local` and `-o` / `--out` flags, interactive prompt, and compact banner for `keygen`.
- Active key source reporting and warnings when multiple keys are found.
- Crypto envelope benchmarks.

### Changed

- Improved update notice formatting and removed unused UI badge styles.

## [0.7.0] - 2026-10-31

### Added

- Icons, error cards, and `NO_COLOR` support in CLI output.
- Changed-variable summary before `pull` overwrites local `.env` changes.
- Fix hints for common errors and git commit hints after commands.
- Shell completion improvements, including showing `completion` in top-level help and noting OSC 52 clipboard copying and script-friendly `recipient ls` output.

### Changed

- Restyled CLI help and command output.

### Fixed

- Set `SilenceErrors` on the root command so argument parse errors are printed cleanly without duplicate output.

## [0.6.0] - 2026-10-30

### Added

- `recipient` command (alias `rec`) with `ls`, `add`, and `rm` subcommands for managing authorized public keys.
- Confirmation prompts for unfamiliar recipients and self-removal.
- Warnings on `pull` and `run` when unfamiliar recipients are present.
- Documentation on protecting `env.lock` with `CODEOWNERS`.

### Changed

- Deduplicated recipient keys so `rm` revokes every copy, and failed explicitly on mistyped `recipient` subcommands.
- Printed file paths relative to the current working directory.
- Clarified recipient setup and piped prompt messages.

### Fixed

- Stripped the UTF-8 BOM that Windows PowerShell adds to piped stdin.

## [0.5.0] - 2026-10-29

### Added

- Automatic GitHub release check that prints a notice when a newer version is available.

## [0.4.0] - 2026-10-28

### Security

- Bound the recipient list into the vault payload so hand-added recipients are rejected.
- Bound the ephemeral public key into KEK derivation.
- Restricted secret files to owner-only permissions on every OS and warned when the private key is not gitignored.
- Wiped local `.env` byte buffers that `pull` and `run` compare against.
- Verified installer downloads and guarded against truncated pipe execution; pinned `ENVLOCK_VERSION` support in installers.

### Changed

- Refused to overwrite unreadable vaults, skipped creating the `init` sample template when a vault exists, and pushed first to your own key.
- Ignored `.env.<name>` files while keeping `.env.example` tracked.
- Wrote `env.lock` with mode `0644` and dropped the non-atomic rename fallback.
- Read only the first stdin line for `--key-file -` so remaining input reaches the command or prompt.
- Served installers from the latest GitHub release instead of `main`.
- Added test execution to the release workflow and ensured shell scripts check out with LF line endings.
- Named the actual `.gitattributes` rules in `init` help output.

### Fixed

- Preserved unexpanded entries when adding to the Windows user `PATH`.

## [0.3.0] - 2026-10-27

### Added

- `run` command for executing child processes with vault secrets injected in memory without writing `.env` to disk.
- `$VAR` and `${VAR}` reference expansion inside dotenv values.
- Exit codes `125`–`127` for `run` and warnings when local `.env` is stale.
- Process-tree termination when `envlock` is force-killed on Windows.

### Changed

- Printed errors once, showed usage only on misuse, and let commands set explicit exit codes.
- Stripped `ENVLOCK_KEY` from the `run` child environment and unset it before parsing so vault values cannot expand it.
- Gave `--key-file` precedence over `ENVLOCK_KEY`.
- Made `build` and `clean` targets in `Makefile` work on Windows.

### Fixed

- Rejected unexpected trailing text after closing quotes in the dotenv parser.

## [0.2.1] - 2026-10-26

### Added

- Cloudflare Worker and Wrangler config for serving installers from the custom domain.

### Changed

- Updated `init` to ignore `*.pub` files in `.gitignore` and keep `env.lock` and `env.*.lock` force-tracked (`!env.lock`, `!env.*.lock`).
- Added CI, Release, and Version badges to `README.md`.

## [0.2.0] - 2026-10-26

### Changed

- Switched the default lockfile name from `.env.lock` to `env.lock`.

## [0.1.1] - 2026-10-26

### Fixed

- Fixed the `keygen` force flag alias.

## [0.1.0] - 2026-10-26

### Added

- Initial release of EnvLock (`el`) with Curve25519 (X25519) ECDH key exchange and AES-256-GCM envelope encryption.
- Core commands: `init`, `keygen`, `push`, and `pull`.
- Envelope schema, atomic file I/O, permission handling, and CLI UI styling.
- Cross-platform release packaging, install scripts (`install.sh` and `install.ps1`), and GitHub Actions CI and release workflows.

[Unreleased]: https://github.com/itskdhere/envlock/compare/v0.12.0...HEAD
[0.12.0]: https://github.com/itskdhere/envlock/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/itskdhere/envlock/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/itskdhere/envlock/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/itskdhere/envlock/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/itskdhere/envlock/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/itskdhere/envlock/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/itskdhere/envlock/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/itskdhere/envlock/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/itskdhere/envlock/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/itskdhere/envlock/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/itskdhere/envlock/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/itskdhere/envlock/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/itskdhere/envlock/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/itskdhere/envlock/releases/tag/v0.1.0

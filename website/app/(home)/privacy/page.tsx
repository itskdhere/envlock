import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import { IconAlignLeft, IconExternalLink } from "@tabler/icons-react";
import type { TOCItemType } from "fumadocs-core/toc";
import { TOCProvider } from "fumadocs-ui/components/toc";
import { ChangelogToc } from "@/components/changelog-toc";
import { appName, gitConfig, repoUrl, siteUrl } from "@/lib/shared";

export const revalidate = false;

const lastUpdated = "January 1, 2027";
const lastUpdatedIso = "2027-01-01";
const privacyDescription = `Privacy policy for the ${appName} CLI and ${new URL(siteUrl).host}: local-first handling of .env files and keys, optional GitHub update check, retention, security, and user controls.`;
const privacyOgImage = "/og/image.png";

export const metadata: Metadata = {
  title: "Privacy Policy",
  description: privacyDescription,
  alternates: { canonical: "/privacy" },
  openGraph: {
    siteName: appName,
    title: `Privacy Policy | ${appName}`,
    description: privacyDescription,
    url: "/privacy",
    type: "website",
    images: privacyOgImage,
  },
  twitter: {
    card: "summary_large_image",
    title: `Privacy Policy | ${appName}`,
    description: privacyDescription,
    images: privacyOgImage,
  },
};

const toc: TOCItemType[] = [
  { title: "Overview", url: "#overview", depth: 2 },
  { title: "Collection and access", url: "#collection-and-access", depth: 2 },
  { title: "Local persistence", url: "#local-persistence", depth: 2 },
  {
    title: "Transmission & processors",
    url: "#transmission-and-processors",
    depth: 2,
  },
  { title: "Purpose", url: "#purpose", depth: 2 },
  { title: "Retention and deletion", url: "#retention-and-deletion", depth: 2 },
  { title: "Security", url: "#security", depth: 2 },
  { title: "Notice and consent", url: "#notice-and-consent", depth: 2 },
  { title: "User controls", url: "#user-controls", depth: 2 },
  { title: "Website and scripts", url: "#website-and-scripts", depth: 2 },
  { title: "Changes to this policy", url: "#changes", depth: 2 },
  { title: "Contact", url: "#contact", depth: 2 },
];

function Code({ children }: { children: ReactNode }) {
  return (
    <code className="rounded-md border bg-fd-muted/60 px-1.5 py-0.5 font-mono text-[0.8125rem] text-fd-foreground">
      {children}
    </code>
  );
}

function ExternalLink({
  href,
  children,
}: {
  href: string;
  children: ReactNode;
}) {
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer noopener"
      className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
    >
      {children}
    </a>
  );
}

function Section({
  id,
  title,
  children,
}: {
  id: string;
  title: string;
  children: ReactNode;
}) {
  return (
    <section
      aria-labelledby={id}
      className="flex flex-col gap-3 border-b pb-10 last:border-b-0 last:pb-0"
    >
      <h2
        id={id}
        className="scroll-mt-24 text-2xl tracking-tight text-fd-foreground"
      >
        <a href={`#${id}`} className="transition-colors hover:text-fd-primary">
          {title}
        </a>
      </h2>
      <div className="flex flex-col gap-3 text-sm leading-6 text-fd-muted-foreground md:text-[0.9375rem]">
        {children}
      </div>
    </section>
  );
}

function Table({ headers, rows }: { headers: string[]; rows: ReactNode[][] }) {
  return (
    <div className="my-1 overflow-x-auto rounded-xl border bg-fd-card">
      <table className="w-full border-collapse text-left text-sm">
        <thead>
          <tr className="border-b bg-fd-muted/40">
            {headers.map((header) => (
              <th
                key={header}
                className="px-4 py-2.5 font-medium text-fd-foreground"
              >
                {header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y">
          {rows.map((row, rowIdx) => (
            <tr key={rowIdx}>
              {row.map((cell, cellIdx) => (
                <td
                  key={cellIdx}
                  className="px-4 py-3 align-top leading-relaxed text-fd-muted-foreground"
                >
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export default function PrivacyPage() {
  const siteHost = new URL(siteUrl).host;

  return (
    <TOCProvider toc={toc}>
      <div className="mx-auto grid w-full max-w-(--fd-layout-width) grid-cols-1 gap-12 px-4 py-12 md:py-16 xl:grid-cols-[minmax(0,1fr)_auto]">
        <main className="flex min-w-0 flex-col gap-10">
          <header className="flex flex-col gap-4 border-b pb-8">
            <span className="w-fit whitespace-nowrap rounded-full bg-fd-secondary px-3 py-1 font-mono text-xs font-medium text-fd-muted-foreground dark:bg-fd-card">
              Last updated <time dateTime={lastUpdatedIso}>{lastUpdated}</time>
            </span>
            <h1 className="text-4xl tracking-tight md:text-5xl">
              Privacy Policy
            </h1>
            <p className="max-w-2xl text-base text-fd-muted-foreground md:text-lg">
              How the {appName} CLI (<Code>envlock</Code> / <Code>el</Code>) and{" "}
              <Code>{siteHost}</Code> handle environment files, keys, local
              state, and network requests.
            </p>
            <div className="flex flex-wrap items-center gap-3 pt-1 text-sm">
              <Link
                href="/docs/security"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                Security Docs
              </Link>
              <Link
                href="/docs/configuration"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                Files &amp; Configuration
              </Link>
              <a
                href={repoUrl}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                Source Code
                <IconExternalLink aria-hidden="true" className="size-3.5" />
              </a>
            </div>
            <details className="group mt-2 rounded-xl border bg-fd-card text-sm xl:hidden">
              <summary className="flex cursor-pointer list-none items-center gap-2 px-4 py-2.5 text-fd-muted-foreground [&::-webkit-details-marker]:hidden">
                <IconAlignLeft aria-hidden="true" className="size-4" />
                On this page
              </summary>
              <nav
                aria-label="On this page"
                className="flex flex-wrap gap-1.5 border-t px-4 py-3"
              >
                {toc.map((item) => (
                  <a
                    key={item.url}
                    href={item.url}
                    className="rounded-md border bg-fd-background px-2 py-1 text-xs text-fd-muted-foreground transition-colors hover:border-fd-primary/40 hover:text-fd-foreground"
                  >
                    {item.title}
                  </a>
                ))}
              </nav>
            </details>
          </header>

          <div className="flex flex-col gap-10">
            <Section id="overview" title="Overview">
              <p>
                {appName} is an open-source, local-first command-line tool
                published by{" "}
                <ExternalLink href={`https://github.com/${gitConfig.user}`}>
                  {gitConfig.user}
                </ExternalLink>{" "}
                under the Apache License 2.0. It encrypts and decrypts{" "}
                <Code>.env</Code> files on your own device so you can keep
                plaintext secrets out of Git while storing an encrypted{" "}
                <Code>env.lock</Code> file in your repository.
              </p>
              <p>
                There are no {appName} accounts, cloud services, telemetry
                endpoints, or developer-operated servers. The CLI never uploads
                your <Code>.env</Code> contents, encrypted <Code>env.lock</Code>{" "}
                files, or cryptographic keys anywhere. The only outbound network
                request made by the CLI is an optional version check against
                GitHub Releases, described below.
              </p>
              <p>
                This policy applies to both the {appName} CLI (including
                packages distributed via Windows Package Manager /{" "}
                <Code>winget</Code>, Homebrew, GitHub Releases, and Go) and the
                documentation website at <Code>{siteHost}</Code>. Where their
                behavior differs, each is described separately.
              </p>
            </Section>

            <Section id="collection-and-access" title="Collection and access">
              <p>
                <strong className="font-semibold text-fd-foreground">
                  What the CLI accesses locally.
                </strong>{" "}
                When you run {appName} commands, the CLI reads and processes the
                following data strictly on your machine:
              </p>
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Environment files:
                  </strong>{" "}
                  plaintext <Code>.env</Code>, <Code>.env.&lt;name&gt;</Code>,
                  or the file path you specify with <Code>-f</Code> /{" "}
                  <Code>--file</Code>. These files may contain credentials, API
                  keys, tokens, connection strings, and other sensitive secrets
                  you place in them.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Encrypted vault files:
                  </strong>{" "}
                  <Code>env.lock</Code>, <Code>env.&lt;name&gt;.lock</Code>, or
                  a custom lock file path. Each vault contains the encrypted
                  payload (ciphertext and IV), the pusher&apos;s public key, and
                  recipient entries (public key, optional human-readable
                  recipient name/label, ephemeral public key, wrapped data
                  encryption key, and authentication tag).
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Cryptographic keys:
                  </strong>{" "}
                  X25519 private keys (<Code>el_sec_...</Code>) and public keys
                  (<Code>el_pub_...</Code>) provided via <Code>--key-file</Code>{" "}
                  (or stdin with <Code>--key-file -</Code>),{" "}
                  <Code>ENVLOCK_KEY</Code>, <Code>ENVLOCK_KEY_PATH</Code>, a
                  project <Code>envlock.key</Code>, or your global{" "}
                  <Code>default.key</Code>.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Environment variables and terminal state:
                  </strong>{" "}
                  <Code>ENVLOCK_KEY</Code>, <Code>ENVLOCK_KEY_PATH</Code>,{" "}
                  <Code>ENVLOCK_NO_UPDATE_CHECK</Code>, <Code>CI</Code>,{" "}
                  <Code>NO_COLOR</Code>, <Code>TERM</Code>, and whether stderr
                  is attached to an interactive terminal. When running{" "}
                  <Code>el run -- &lt;command&gt;</Code>, vault variables are
                  injected into the child process&apos;s environment in memory
                  without writing a plaintext <Code>.env</Code> file.
                </li>
              </ul>
              <p>
                <strong className="font-semibold text-fd-foreground">
                  Clipboard access on key generation.
                </strong>{" "}
                When you run <Code>el keygen</Code> to write a key pair,{" "}
                {appName} emits an OSC 52 terminal escape sequence to copy the
                newly generated{" "}
                <strong className="font-semibold text-fd-foreground">
                  public
                </strong>{" "}
                key (<Code>el_pub_...</Code>) to your clipboard if your terminal
                supports it. Your private key is never copied to the clipboard.
              </p>
              <p>
                <strong className="font-semibold text-fd-foreground">
                  What the CLI does not collect.
                </strong>{" "}
                The {appName} CLI does not collect telemetry, usage metrics,
                crash reports, analytics, device fingerprints, usernames, email
                addresses, or account credentials, and does not send any data to{" "}
                {gitConfig.user}.
              </p>
            </Section>

            <Section id="local-persistence" title="Local persistence">
              <p>
                {appName} persists files locally in two places: your project
                directory and your operating system&apos;s per-user config and
                cache folders.
              </p>
              <h3 className="pt-2 text-lg text-fd-foreground">Project files</h3>
              <Table
                headers={["File", "Contents", "Notes"]}
                rows={[
                  [
                    <>
                      <Code>.env</Code>, <Code>.env.&lt;name&gt;</Code>
                    </>,
                    "Your plaintext environment variables and secrets.",
                    <>
                      Written by <Code>el pull</Code> (and a placeholder sample
                      by <Code>el init</Code> if absent) with owner-only
                      permissions. <Code>el init</Code> adds ignore rules to{" "}
                      <Code>.gitignore</Code>.
                    </>,
                  ],
                  [
                    <>
                      <Code>env.lock</Code>, <Code>env.&lt;name&gt;.lock</Code>
                    </>,
                    "Encrypted JSON vault, recipient public keys, optional recipient names, pusher public key, and authentication tags.",
                    <>
                      Intended to be committed to Git. Saved with mode{" "}
                      <Code>0644</Code> (contains no plaintext secrets).{" "}
                      <Code>el init</Code> marks it <Code>merge=binary</Code> in{" "}
                      <Code>.gitattributes</Code>.
                    </>,
                  ],
                  [
                    <Code key="local-key">envlock.key</Code>,
                    <>
                      Project-local X25519 private key (<Code>el_sec_...</Code>
                      ).
                    </>,
                    <>
                      Created only when you choose local key generation. Saved
                      with owner-only permissions and ignored by Git after{" "}
                      <Code>el init</Code>.
                    </>,
                  ],
                  [
                    <Code key="local-pub">envlock.pub</Code>,
                    <>
                      Project-local X25519 public key (<Code>el_pub_...</Code>).
                    </>,
                    <>
                      Safe to share with teammates. Saved with mode{" "}
                      <Code>0644</Code>.
                    </>,
                  ],
                  [
                    <>
                      <Code>.gitignore</Code>, <Code>.gitattributes</Code>
                    </>,
                    "Safety rules to ignore secret/key files and prevent text merges of lock files.",
                    <>
                      Updated only when you run <Code>el init</Code>.
                    </>,
                  ],
                ]}
              />
              <h3 className="pt-2 text-lg text-fd-foreground">
                User config and cache directories
              </h3>
              <p>
                Per-user config files are stored in{" "}
                <Code>%APPDATA%\envlock\</Code> on Windows,{" "}
                <Code>~/.config/envlock/</Code> (or{" "}
                <Code>$XDG_CONFIG_HOME/envlock/</Code>) on Linux, and{" "}
                <Code>~/Library/Application Support/envlock/</Code> on macOS.
              </p>
              <Table
                headers={["Path", "Contents", "Purpose"]}
                rows={[
                  [
                    <>
                      <Code>keys/default.key</Code> &amp;{" "}
                      <Code>keys/default.pub</Code>
                    </>,
                    "Your global X25519 private and public key pair (if you ran global keygen).",
                    <>
                      Used across projects when no local key is provided.{" "}
                      <Code>default.key</Code> is saved with owner-only
                      permissions.
                    </>,
                  ],
                  [
                    <Code key="known">known/&lt;sha256&gt;</Code>,
                    "List of recipient public keys previously seen for a lock file.",
                    "Detects unexpected signers or newly added recipients (trust-on-first-use baseline).",
                  ],
                  [
                    <Code key="signed">signed/&lt;sha256&gt;</Code>,
                    <>
                      A single marker (<Code>1</Code>) indicating a lock file
                      has been seen signed.
                    </>,
                    "Prevents silent downgrade from signed vaults back to unsigned files.",
                  ],
                  [
                    <Code key="synced">synced/&lt;sha256&gt;</Code>,
                    "SHA-256 digest of the last pushed or pulled lock file.",
                    "Warns before overwriting changes pushed by a teammate.",
                  ],
                  [
                    <Code key="cache">envlock/latest-release</Code>,
                    <>
                      Latest release version tag string (e.g.{" "}
                      <Code>v0.12.0</Code>) in the OS user cache directory (
                      <Code>%LocalAppData%\envlock\</Code> on Windows,{" "}
                      <Code>~/.cache/envlock/</Code> on Linux,{" "}
                      <Code>~/Library/Caches/envlock/</Code> on macOS).
                    </>,
                    "Rate-limits the optional GitHub Releases update check to at most once every 6 hours.",
                  ],
                ]}
              />
              <p>
                In <Code>known/</Code>, <Code>signed/</Code>, and{" "}
                <Code>synced/</Code>, <Code>&lt;sha256&gt;</Code> is the SHA-256
                hash of the lock file&apos;s absolute path (lowercased on
                Windows). Those files contain no secret values from your{" "}
                <Code>.env</Code> files.
              </p>
            </Section>

            <Section
              id="transmission-and-processors"
              title="Transmission, sharing, and third-party processors"
            >
              <p>
                {appName} has no backend servers of its own and never transmits
                your plaintext <Code>.env</Code> contents, encrypted{" "}
                <Code>env.lock</Code> contents, private keys, or public keys to{" "}
                {gitConfig.user} or any {appName}-operated service.
              </p>
              <ul className="flex list-disc flex-col gap-3 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Optional CLI update check (GitHub, Inc.):
                  </strong>{" "}
                  In release builds running in an interactive terminal outside
                  CI (unless disabled), the CLI sends one HTTPS{" "}
                  <Code>HEAD</Code> request to{" "}
                  <Code>
                    https://github.com/itskdhere/envlock/releases/latest
                  </Code>{" "}
                  at most once every 6 hours (with a 2-second timeout). It does
                  not follow redirects, does not send any project files, keys,
                  or custom identifiers, and reads only the{" "}
                  <Code>Location</Code> response header to compare version
                  numbers. As with any HTTPS request, GitHub receives standard
                  connection metadata (such as IP address, timestamp, TLS
                  details, and Go&apos;s default HTTP <Code>User-Agent</Code>),
                  processed under the{" "}
                  <ExternalLink href="https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement">
                    GitHub Privacy Statement
                  </ExternalLink>
                  .
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Git repositories and sharing you choose:
                  </strong>{" "}
                  <Code>env.lock</Code> is designed to be committed to Git and
                  shared via whatever hosting provider or workflow you choose
                  (for example GitHub, GitLab, Bitbucket, or a self-hosted
                  server). Anyone with access to that repository can see the
                  encrypted ciphertext, pusher public key, recipient public
                  keys, and any optional recipient names you added. That
                  service&apos;s privacy policy governs data you push to it.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Package managers:
                  </strong>{" "}
                  If you install or update {appName} through Windows Package
                  Manager (<Code>winget</Code>), Homebrew, or{" "}
                  <Code>go install</Code>, those tools fetch packages and
                  manifests under their own privacy policies.
                </li>
              </ul>
            </Section>

            <Section id="purpose" title="Purpose">
              <p>Data accessed or processed by {appName} is used solely to:</p>
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  Encrypt, decrypt, and inject your environment variables
                  locally without transmitting secrets over the network.
                </li>
                <li>
                  Manage authorized recipient public keys and optional display
                  labels inside <Code>env.lock</Code>.
                </li>
                <li>
                  Verify vault integrity and authorship, warn about untrusted
                  signers or new recipients, prevent downgrades to unsigned
                  files, and warn before overwriting concurrent changes.
                </li>
                <li>
                  Optionally notify you in interactive terminals when a newer
                  release of {appName} is available.
                </li>
              </ul>
            </Section>

            <Section id="retention-and-deletion" title="Retention and deletion">
              <p>
                Because {appName} does not store your secrets, keys, or state on
                any server, {gitConfig.user} retains no copy of your data.
              </p>
              <p>
                Local files persist on your machine until you delete them.{" "}
                <strong className="font-semibold text-fd-foreground">
                  Uninstalling {appName} leaves your keys, state files, cache
                  file, and project files in place
                </strong>{" "}
                so you do not lose access to your vaults on upgrade or
                reinstall.
              </p>
              <p>To permanently delete {appName}&apos;s local data:</p>
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Windows:
                  </strong>{" "}
                  remove <Code>%APPDATA%\envlock</Code> (global keys and
                  trust/sync state) and <Code>%LocalAppData%\envlock</Code>{" "}
                  (update-check cache).
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    macOS:
                  </strong>{" "}
                  remove <Code>~/Library/Application Support/envlock</Code> and{" "}
                  <Code>~/Library/Caches/envlock</Code>.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Linux:
                  </strong>{" "}
                  remove <Code>~/.config/envlock</Code> (or{" "}
                  <Code>$XDG_CONFIG_HOME/envlock</Code>) and{" "}
                  <Code>~/.cache/envlock</Code> (or{" "}
                  <Code>$XDG_CACHE_HOME/envlock</Code>).
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Per project:
                  </strong>{" "}
                  delete <Code>.env</Code>, <Code>.env.&lt;name&gt;</Code>,{" "}
                  <Code>envlock.key</Code>, <Code>envlock.pub</Code>, and{" "}
                  <Code>env.lock</Code> as needed. (Note: historical commits in
                  Git remain until rewritten or removed from your repository.)
                </li>
              </ul>
              <p>
                Any HTTP logs or analytics retained by third-party processors
                (GitHub, Vercel) are governed by their respective retention
                policies.
              </p>
            </Section>

            <Section id="security" title="Security">
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Envelope encryption:
                  </strong>{" "}
                  Every <Code>el push</Code> generates a fresh random 256-bit
                  data encryption key (DEK) and encrypts the <Code>.env</Code>{" "}
                  payload with AES-256-GCM, binding the recipient list as
                  additional authenticated data (AAD). The DEK is wrapped
                  separately for each recipient using X25519 (Curve25519 ECDH)
                  with a fresh ephemeral key pair, HKDF-SHA256, and AES-256-GCM.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Tamper detection &amp; authentication:
                  </strong>{" "}
                  Every vault update signs the canonical envelope with pairwise
                  X25519 + HMAC-SHA256 (<Code>pusher_auth</Code>) tags, paired
                  with local baselines in <Code>known/</Code> and{" "}
                  <Code>signed/</Code> to catch tampering, unexpected signers,
                  and unsigned downgrades.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Restrictive local permissions:
                  </strong>{" "}
                  Private keys and <Code>.env</Code> files written by {appName}{" "}
                  are restricted to the current user (<Code>0600</Code> on Unix;
                  a protected owner-only ACL granting access only to the current
                  user SID on Windows). On Unix, <Code>known/</Code>,{" "}
                  <Code>signed/</Code>, and <Code>synced/</Code> are written
                  with <Code>0700</Code> directories and <Code>0600</Code>{" "}
                  files; on Windows, they live under your per-user{" "}
                  <Code>%APPDATA%</Code> profile directory.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Exposure reduction:
                  </strong>{" "}
                  Private keys are never accepted as command-line arguments (so
                  they cannot leak into shell history or process listings).{" "}
                  <Code>el run</Code> unsets <Code>ENVLOCK_KEY</Code> and{" "}
                  <Code>ENVLOCK_KEY_PATH</Code> before starting the child
                  process, never writes a plaintext <Code>.env</Code> file to
                  disk, and best-effort zeroes sensitive byte buffers in memory
                  after use. Parse error messages report line numbers, not
                  secret values.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Verified releases:
                  </strong>{" "}
                  Official release binaries and archives carry signed build
                  provenance using Sigstore and GitHub Artifact Attestations.
                  See the{" "}
                  <Link
                    href="/docs/installation#verify-a-release"
                    className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
                  >
                    release verification guide
                  </Link>
                  .
                </li>
              </ul>
              <p>
                <strong className="font-semibold text-fd-foreground">
                  Limitations.
                </strong>{" "}
                A decrypted <Code>.env</Code> file is plaintext on disk and
                readable by any process running as your user. Anyone you remove
                from <Code>env.lock</Code> can still decrypt older Git commits
                they previously had access to; rotate secrets after removing a
                recipient. For more details, see the{" "}
                <Link
                  href="/docs/security"
                  className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
                >
                  Security documentation
                </Link>
                .
              </p>
            </Section>

            <Section id="notice-and-consent" title="Notice and consent">
              <p>
                {appName}&apos;s local-first architecture, file locations, and
                optional GitHub Releases update check are documented publicly on{" "}
                <Code>{siteHost}</Code>, in the repository{" "}
                <ExternalLink
                  href={`${repoUrl}/blob/${gitConfig.branch}/README.md`}
                >
                  README
                </ExternalLink>
                , and on this page.
              </p>
              <p>
                By default, the optional update check runs only for release
                builds in interactive terminal sessions outside CI (when stderr
                is a TTY, <Code>CI</Code> is unset, and{" "}
                <Code>ENVLOCK_NO_UPDATE_CHECK</Code> is unset). It is
                automatically skipped in CI pipelines, scripts, and piped or
                non-interactive invocations.
              </p>
              <p>
                When a lock file changes unexpectedly, {appName} asks for
                explicit confirmation before trusting an unknown signer on{" "}
                <Code>el pull</Code> (refusing on <Code>el run</Code>) and
                before encrypting secrets for newly added recipients.
              </p>
            </Section>

            <Section id="user-controls" title="User controls">
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Disable the update check:
                  </strong>{" "}
                  set <Code>ENVLOCK_NO_UPDATE_CHECK=1</Code> (any non-empty
                  value) in your environment. Setting <Code>CI=1</Code> also
                  skips it.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Avoid plaintext secrets on disk:
                  </strong>{" "}
                  use <Code>el run -- &lt;command&gt;</Code> instead of{" "}
                  <Code>el pull</Code>.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Avoid storing keys on disk:
                  </strong>{" "}
                  supply a key via <Code>ENVLOCK_KEY</Code> or pipe it to{" "}
                  <Code>--key-file -</Code> from a password manager.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Manage access and revoke recipients:
                  </strong>{" "}
                  inspect recipients with <Code>el recipient ls</Code>, remove
                  access with <Code>el recipient rm</Code>, rotate compromised
                  secrets, and run <Code>el push</Code>.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Delete local data:
                  </strong>{" "}
                  remove the config, cache, and project files listed in{" "}
                  <a
                    href="#retention-and-deletion"
                    className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
                  >
                    Retention and deletion
                  </a>{" "}
                  at any time.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Audit or build from source:
                  </strong>{" "}
                  the full CLI and website source code is publicly available on{" "}
                  <ExternalLink href={repoUrl}>GitHub</ExternalLink>.
                </li>
              </ul>
            </Section>

            <Section
              id="website-and-scripts"
              title="Website, docs, and install scripts"
            >
              <p>
                This section applies to <Code>{siteHost}</Code>, not the local{" "}
                {appName} CLI binary:
              </p>
              <ul className="flex list-disc flex-col gap-2 pl-5 marker:text-fd-muted-foreground/50">
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Hosting and analytics (Vercel Inc.):
                  </strong>{" "}
                  <Code>{siteHost}</Code> is hosted on Vercel and loads Vercel
                  Analytics (<Code>@vercel/analytics</Code>) and Vercel Speed
                  Insights (<Code>@vercel/speed-insights</Code>) to measure
                  aggregate page views and web performance. Standard request
                  metadata and analytics events are processed under the{" "}
                  <ExternalLink href="https://vercel.com/legal/privacy-policy">
                    Vercel Privacy Policy
                  </ExternalLink>
                  .
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Docs search and MCP endpoint:
                  </strong>{" "}
                  Requests to <Code>/api/search</Code>, <Code>/mcp</Code> (and{" "}
                  <Code>/api/mcp</Code>), and <Code>/llms*.txt</Code> serve and
                  search only public {appName} documentation; no user secrets or
                  accounts are accepted or stored.
                </li>
                <li>
                  <strong className="font-semibold text-fd-foreground">
                    Install, update, and uninstall scripts:
                  </strong>{" "}
                  Endpoints such as <Code>/install</Code>, <Code>/update</Code>,{" "}
                  <Code>/uninstall</Code>, and their <Code>.sh</Code> /{" "}
                  <Code>.ps1</Code> variants proxy the latest script directly
                  from GitHub Releases, and those scripts download release
                  archives and checksums from GitHub. Both Vercel and GitHub
                  process standard HTTP metadata for those requests under their
                  respective policies.
                </li>
              </ul>
              <p>
                You can block website analytics with standard browser content
                blockers or Do Not Track / privacy extensions, and you can
                install {appName} directly from GitHub Releases or{" "}
                <Code>go install</Code> without visiting <Code>{siteHost}</Code>
                .
              </p>
            </Section>

            <Section id="changes" title="Changes to this policy">
              <p>
                If {appName}&apos;s data handling changes in a future release,
                this page will be updated with a new &ldquo;Last updated&rdquo;
                date. The full edit history of this policy is publicly auditable
                in the{" "}
                <ExternalLink href={repoUrl}>
                  {gitConfig.user}/{gitConfig.repo}
                </ExternalLink>{" "}
                Git repository.
              </p>
            </Section>

            <Section id="contact" title="Contact">
              <p>
                For privacy questions, security disclosures, or feedback about{" "}
                {appName}, open an issue on GitHub at{" "}
                <ExternalLink href={`${repoUrl}/issues`}>
                  {repoUrl}/issues
                </ExternalLink>
                . Please do not post plaintext secrets, private keys, or
                sensitive personal data in public issues.
              </p>
            </Section>
          </div>

          <footer className="flex flex-col items-center justify-between gap-4 border-t pt-8 font-mono text-sm text-fd-muted-foreground sm:flex-row">
            <Link
              href="/"
              className="transition-colors hover:text-fd-foreground"
            >
              ← Back to {appName}
            </Link>
            <nav
              aria-label="Footer links"
              className="flex flex-wrap items-center justify-center gap-x-2.5 gap-y-1"
            >
              <Link
                href="/docs"
                className="transition-colors hover:text-fd-foreground"
              >
                Docs
              </Link>
              <span aria-hidden="true">·</span>
              <Link
                href="/changelog"
                className="transition-colors hover:text-fd-foreground"
              >
                Changelog
              </Link>
              <span aria-hidden="true">·</span>
              <a
                target="_blank"
                rel="noreferrer noopener"
                href={`${repoUrl}/releases/latest`}
                className="transition-colors hover:text-fd-foreground"
              >
                Releases
              </a>
              <span aria-hidden="true">·</span>
              <a
                target="_blank"
                rel="noreferrer noopener"
                href={`${repoUrl}/blob/${gitConfig.branch}/LICENSE`}
                className="transition-colors hover:text-fd-foreground"
              >
                Apache-2.0
              </a>
            </nav>
          </footer>
        </main>

        <ChangelogToc />
      </div>
    </TOCProvider>
  );
}

import type { Metadata } from "next";
import Link from "next/link";
import {
  IconArrowRight,
  IconBolt,
  IconCloudOff,
  IconFileDigit,
  IconKey,
  IconShieldLock,
  IconTerminal2,
} from "@tabler/icons-react";
import Github from "@thesvg/react/github";
import Go from "@thesvg/react/go";
import { getLatestVersion } from "@/lib/changelog";
import {
  appName,
  gitConfig,
  repoUrl,
  siteDescription,
  siteUrl,
} from "@/lib/shared";
import { InstallTabs } from "@/components/install-tabs";
import { InteractiveHoverLink } from "@/components/interactive-hover-link";

const features = [
  {
    icon: IconCloudOff,
    title: "Zero cloud, zero SaaS",
    body: "X25519 key exchange and AES-256-GCM envelope encryption. No accounts, tokens, or servers.",
  },
  {
    icon: IconBolt,
    title: "Fast",
    body: "Push and pull are near-instant, using Go's hardware-accelerated standard library cryptography.",
  },
  {
    icon: IconFileDigit,
    title: "Byte-for-byte fidelity",
    body: "Comments, blank lines, multiline values, and quoting come back exactly as written.",
  },
  {
    icon: IconShieldLock,
    title: "Tamper-evident",
    body: "Every env.lock is signed by whoever pushed it, so hand edits and forged files are caught.",
  },
  {
    icon: IconKey,
    title: "No keys on the command line",
    body: "Private keys are never accepted as arguments, so they can't leak into ps or shell history.",
  },
  {
    icon: IconTerminal2,
    title: "Short alias",
    body: (
      <>
        Use{" "}
        <code className="rounded border bg-fd-muted/60 px-1 py-0.5 font-mono text-[0.8125rem] text-fd-foreground">
          envlock
        </code>
        , or just{" "}
        <code className="rounded border bg-fd-muted/60 px-1 py-0.5 font-mono text-[0.8125rem] text-fd-foreground">
          el
        </code>
        .
      </>
    ),
  },
];

const homeOgImage = "/og/image.png";

export const metadata: Metadata = {
  alternates: { canonical: "/" },
  openGraph: {
    siteName: appName,
    title: appName,
    description: siteDescription,
    url: "/",
    type: "website",
    images: homeOgImage,
  },
  twitter: {
    card: "summary_large_image",
    title: appName,
    description: siteDescription,
    images: homeOgImage,
  },
};

const websiteJsonLd = {
  "@context": "https://schema.org",
  "@type": "WebSite",
  name: appName,
  alternateName: new URL(siteUrl).host,
  url: siteUrl,
};

export default function HomePage() {
  const appVersion = getLatestVersion();

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-20 px-4 pb-8 md:pb-12">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{
          __html: JSON.stringify(websiteJsonLd).replace(/</g, "\\u003c"),
        }}
      />
      <section className="grid min-h-[calc(100svh-3.5rem)] content-center items-center gap-10 py-12 md:grid-cols-[1fr_auto]">
        <img
          src="/logo.svg"
          alt="EnvLock logo"
          width={256}
          height={256}
          draggable={false}
          className="mx-auto size-32 select-none motion-safe:animate-float md:order-last md:size-80"
        />
        <div className="min-w-0 text-center md:text-start">
          <Link
            href="/changelog"
            className="mb-6 inline-flex items-center gap-2 rounded-full border px-3 py-1 text-sm text-fd-muted-foreground transition-colors hover:bg-fd-accent"
          >
            Latest Release
            <span className="h-4 w-px bg-fd-border" />
            <span className="font-mono text-[13px] font-medium text-fd-primary">
              {appVersion}
            </span>
            <IconArrowRight className="size-3.5" />
          </Link>
          <h1 className="text-4xl font-bold tracking-tight md:text-5xl">
            Zero-cloud, tamper-evident encryption for your{" "}
            <span className="text-fd-primary">.env</span> files
          </h1>
          <p className="mt-5 max-w-2xl text-lg text-fd-muted-foreground">
            Keep <code>.env</code> local and out of Git, and commit an encrypted
            snapshot (<code>env.lock</code>) instead. Each teammate decrypts it
            with their own key.
          </p>
          <div className="mt-8 flex flex-wrap justify-center gap-3 md:justify-start">
            <InteractiveHoverLink href="/docs">
              Get Started
            </InteractiveHoverLink>
            <a
              target="_blank"
              rel="noreferrer noopener"
              href={repoUrl}
              className="inline-flex h-11 items-center gap-2 rounded-full border px-6 font-medium transition-colors hover:bg-fd-accent"
            >
              <Github
                aria-hidden="true"
                className="size-4 text-fd-muted-foreground [&_path]:fill-current"
              />
              View on GitHub
            </a>
          </div>
          <div className="mt-10 max-w-2xl text-start">
            <InstallTabs />
            <p className="mt-3 text-center text-sm text-fd-muted-foreground md:text-start">
              Updating, uninstalling, or pinning a version?{" "}
              <Link href="/docs/installation" className="font-medium underline">
                See the install guide
              </Link>
              .
            </p>
          </div>
        </div>
      </section>

      <section>
        <h2 className="mb-6 text-center text-3xl">Why EnvLock?</h2>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {features.map(({ icon: Icon, title, body }) => (
            <div key={title} className="rounded-xl border bg-fd-card p-5">
              <Icon className="mb-3 size-5 text-fd-primary" />
              <h3 className="font-semibold">{title}</h3>
              <p className="mt-1 text-sm text-fd-muted-foreground">{body}</p>
            </div>
          ))}
        </div>
      </section>

      <footer className="flex flex-col items-center justify-between gap-4 border-t pt-8 font-mono text-sm text-fd-muted-foreground sm:flex-row">
        <div className="flex flex-wrap items-center justify-center gap-x-3 gap-y-1 sm:justify-start">
          <span className="inline-flex items-baseline gap-1.5">
            Built with
            <a
              target="_blank"
              rel="noreferrer noopener"
              href="https://go.dev"
              aria-label="Go"
              className="inline-flex text-fd-foreground/80 transition-colors hover:text-[#00ADD8]"
            >
              <Go
                variant="mono"
                viewBox="0 7.4 24 9.2"
                aria-hidden="true"
                className="h-2.75 w-auto shrink-0 translate-y-[0.5px]"
              />
            </a>
            by
            <a
              target="_blank"
              rel="noreferrer noopener"
              href={`https://github.com/${gitConfig.user}`}
              className="font-medium text-fd-foreground transition-colors hover:text-fd-primary"
            >
              {gitConfig.user}
            </a>
          </span>
          <span
            className="hidden h-3.5 w-px bg-fd-border sm:inline-block"
            aria-hidden="true"
          />
          <span>
            Logo by{" "}
            <a
              target="_blank"
              rel="noreferrer noopener"
              href="https://github.com/saptarshiroy39"
              className="font-medium text-fd-foreground transition-colors hover:text-fd-primary"
            >
              saptarshiroy39
            </a>
          </span>
        </div>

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
            href="/changelog/rss.xml"
            className="transition-colors hover:text-fd-foreground"
          >
            RSS
          </a>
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
          <span aria-hidden="true">·</span>
          <Link
            href="/privacy"
            className="transition-colors hover:text-fd-foreground"
          >
            Privacy
          </Link>
        </nav>
      </footer>
    </div>
  );
}

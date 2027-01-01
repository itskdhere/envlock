import type { Metadata } from "next";
import Link from "next/link";
import type { ReactNode } from "react";
import {
  IconAlignLeft,
  IconCertificate,
  IconExternalLink,
  IconFileText,
  IconGitCommit,
  IconGitCompare,
  IconLock,
  IconRosetteDiscountCheck,
  IconRss,
  IconTag,
  IconTags,
} from "@tabler/icons-react";
import type { TOCItemType } from "fumadocs-core/toc";
import { TOCProvider } from "fumadocs-ui/components/toc";
import { ChangelogToc } from "@/components/changelog-toc";
import {
  findLatestRelease,
  getChangelog,
  isPrerelease,
  type ChangelogRelease,
} from "@/lib/changelog";
import {
  getGitHubReleaseMeta,
  type GitHubReleaseMeta,
} from "@/lib/github-releases";
import { appName, gitConfig, repoUrl } from "@/lib/shared";

export const revalidate = false;

const changelogDescription = `Release history and notable changes in ${appName}.`;
const changelogOgImage = "/og/changelog/image.png";

export const metadata: Metadata = {
  title: "Changelog",
  description: changelogDescription,
  alternates: {
    canonical: "/changelog",
    types: { "application/rss+xml": "/changelog/rss.xml" },
  },
  openGraph: {
    siteName: appName,
    title: `Changelog | ${appName}`,
    description: changelogDescription,
    url: "/changelog",
    type: "website",
    images: changelogOgImage,
  },
  twitter: {
    card: "summary_large_image",
    title: `Changelog | ${appName}`,
    description: changelogDescription,
    images: changelogOgImage,
  },
};

const INLINE_TOKEN_RE =
  /`([^`]+)`|\[([^\]]+)\]\(([^)\s]+)\)|\*\*([^*]+)\*\*|\*([^*]+)\*/g;

function isSafeHref(href: string): boolean {
  return (
    href.startsWith("https://") ||
    href.startsWith("http://") ||
    href.startsWith("/") ||
    href.startsWith("#")
  );
}

function renderInline(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  let lastIndex = 0;
  let key = 0;

  for (const match of text.matchAll(INLINE_TOKEN_RE)) {
    const start = match.index ?? 0;
    if (start > lastIndex) {
      nodes.push(text.slice(lastIndex, start));
    }

    if (match[1] !== undefined) {
      nodes.push(
        <code
          key={key++}
          className="rounded-md border bg-fd-muted/60 px-1.5 py-0.5 font-mono text-[0.8125rem] text-fd-foreground"
        >
          {match[1]}
        </code>
      );
    } else if (match[2] !== undefined && match[3] !== undefined) {
      const label = match[2];
      const href = match[3];
      if (!isSafeHref(href)) {
        nodes.push(label);
      } else if (href.startsWith("/") || href.startsWith("#")) {
        nodes.push(
          <Link
            key={key++}
            href={href}
            className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
          >
            {label}
          </Link>
        );
      } else {
        nodes.push(
          <a
            key={key++}
            href={href}
            target="_blank"
            rel="noreferrer noopener"
            className="font-medium text-fd-foreground underline decoration-fd-border underline-offset-4 transition-colors hover:decoration-fd-primary"
          >
            {label}
          </a>
        );
      }
    } else if (match[4] !== undefined) {
      nodes.push(
        <strong key={key++} className="font-semibold text-fd-foreground">
          {match[4]}
        </strong>
      );
    } else if (match[5] !== undefined) {
      nodes.push(<em key={key++}>{match[5]}</em>);
    }

    lastIndex = start + match[0].length;
  }

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }

  return nodes;
}

function formatDate(date: string): string {
  const parsed = new Date(`${date}T00:00:00Z`);
  if (Number.isNaN(parsed.getTime())) return date;
  return new Intl.DateTimeFormat("en-US", {
    year: "numeric",
    month: "short",
    day: "numeric",
    timeZone: "UTC",
  }).format(parsed);
}

type ReleaseItem = { kind: "release"; release: ChangelogRelease };

type MinorGroup = {
  kind: "minor";
  label: string;
  id: string;
  releases: ChangelogRelease[];
};

type MajorGroup = {
  kind: "major";
  label: string;
  id: string;
  children: (ReleaseItem | MinorGroup)[];
};

type ChangelogEntry = ReleaseItem | MajorGroup;

function parseSemver(
  release: ChangelogRelease
): { major: string; minor: string } | null {
  if (release.unreleased) return null;
  const match = release.version.match(/^v?(\d+)\.(\d+)\.\d+/);
  if (!match) return null;
  return { major: match[1], minor: match[2] };
}

function getMajorSeries(release: ChangelogRelease): string | null {
  const ver = parseSemver(release);
  return ver ? `v${ver.major}.x` : null;
}

function getMinorSeries(release: ChangelogRelease): string | null {
  const ver = parseSemver(release);
  return ver ? `v${ver.major}.${ver.minor}.x` : null;
}

function groupMinorSeries(
  releases: ChangelogRelease[],
  latestMinorSeries: string | null
): (ReleaseItem | MinorGroup)[] {
  const children: (ReleaseItem | MinorGroup)[] = [];

  for (let i = 0; i < releases.length;) {
    const release = releases[i];
    const series = getMinorSeries(release);

    if (series && series !== latestMinorSeries) {
      let j = i + 1;
      while (j < releases.length && getMinorSeries(releases[j]) === series) {
        j++;
      }
      if (j - i >= 2) {
        children.push({
          kind: "minor",
          label: series,
          id: series,
          releases: releases.slice(i, j),
        });
        i = j;
        continue;
      }
    }

    children.push({ kind: "release", release });
    i++;
  }

  return children;
}

function groupReleases(releases: ChangelogRelease[]): ChangelogEntry[] {
  const latestReleased = findLatestRelease(releases);
  const latestMajorSeries = latestReleased
    ? getMajorSeries(latestReleased)
    : null;
  const latestMinorSeries = latestReleased
    ? getMinorSeries(latestReleased)
    : null;
  const entries: ChangelogEntry[] = [];

  for (let i = 0; i < releases.length;) {
    const release = releases[i];
    const majorSeries = getMajorSeries(release);

    if (majorSeries) {
      let j = i + 1;
      while (
        j < releases.length &&
        getMajorSeries(releases[j]) === majorSeries
      ) {
        j++;
      }
      if (j - i >= 2) {
        entries.push({
          kind: "major",
          label: majorSeries,
          id: majorSeries,
          children: groupMinorSeries(
            releases.slice(i, j),
            majorSeries === latestMajorSeries ? latestMinorSeries : null
          ),
        });
        i = j;
        continue;
      }
    }

    entries.push({ kind: "release", release });
    i++;
  }

  return entries;
}

function buildToc(entries: ChangelogEntry[]): TOCItemType[] {
  const toc: TOCItemType[] = [];

  for (const entry of entries) {
    if (entry.kind === "major") {
      toc.push({
        title: entry.label,
        url: `#${entry.id}`,
        depth: 2,
      });
      for (const child of entry.children) {
        if (child.kind === "minor") {
          toc.push({
            title: child.label,
            url: `#${child.id}`,
            depth: 3,
          });
          for (const release of child.releases) {
            toc.push({
              title: `v${release.version}`,
              url: `#${release.id}`,
              depth: 4,
            });
          }
        } else {
          toc.push({
            title: `v${child.release.version}`,
            url: `#${child.release.id}`,
            depth: 3,
          });
        }
      }
    } else {
      toc.push({
        title: entry.release.unreleased
          ? "Unreleased"
          : `v${entry.release.version}`,
        url: `#${entry.release.id}`,
        depth: 2,
      });
    }
  }

  return toc;
}

function VerifiedIcon({ label }: { label: string }) {
  return (
    <span className="group/verified relative inline-flex items-center">
      <IconRosetteDiscountCheck
        aria-label={label}
        className="size-4 text-emerald-600 dark:text-emerald-500"
      />
      <span
        aria-hidden="true"
        className="pointer-events-none invisible absolute bottom-full left-1/2 z-10 mb-1.5 -translate-x-1/2 whitespace-nowrap rounded-md border bg-fd-popover px-2.5 py-1 font-sans text-xs font-medium text-fd-popover-foreground opacity-0 shadow-md transition-opacity duration-150 group-hover/verified:visible group-hover/verified:opacity-100"
      >
        {label}
      </span>
    </span>
  );
}

function ReleaseArticle({
  release,
  isLatest,
  meta,
  showBorder = true,
}: {
  release: ChangelogRelease;
  isLatest: boolean;
  meta?: GitHubReleaseMeta;
  showBorder?: boolean;
}) {
  return (
    <article
      className={`relative grid gap-4 md:grid-cols-[12.5rem_1fr] md:gap-8 ${
        showBorder ? "border-b pb-12 last:border-b-0 last:pb-0" : ""
      }`}
    >
      {/* Keep the anchor non-sticky and heading-sized so Fumadocs' 0.9 IntersectionObserver ratio triggers reliably. */}
      <span
        id={release.id}
        aria-hidden="true"
        className="pointer-events-none absolute inset-x-0 top-0 h-5 scroll-mt-24"
      />
      <div className="flex flex-col items-start gap-2 md:sticky md:top-24 md:self-start">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-xl leading-none">
            <a
              href={`#${release.id}`}
              className="font-mono font-semibold tracking-tight text-fd-foreground transition-colors hover:text-fd-primary"
            >
              {release.unreleased ? "Unreleased" : `v${release.version}`}
            </a>
          </h2>
          {release.unreleased && (
            <span className="whitespace-nowrap rounded-full bg-fd-muted px-2 py-0.5 font-mono text-xs font-medium text-fd-muted-foreground">
              Upcoming
            </span>
          )}
          {!release.unreleased && isPrerelease(release.version) && (
            <span className="whitespace-nowrap rounded-full bg-amber-500/15 px-2 py-0.5 font-mono text-xs font-medium text-amber-700 dark:text-amber-400">
              Pre-Release
            </span>
          )}
          {isLatest && (
            <span className="whitespace-nowrap rounded-full bg-emerald-500/15 px-2 py-0.5 font-mono text-xs font-medium text-emerald-700 dark:text-emerald-400">
              Latest
            </span>
          )}
        </div>

        {release.date && (
          <time
            dateTime={release.date}
            className="font-mono text-[13px] text-fd-muted-foreground"
          >
            {formatDate(release.date)}
          </time>
        )}

        {release.unreleased ? (
          release.compareUrl && (
            <a
              href={release.compareUrl}
              target="_blank"
              rel="noreferrer noopener"
              className="mt-1 inline-flex items-center gap-1.5 text-sm text-fd-muted-foreground transition-colors hover:text-fd-foreground"
            >
              <IconGitCompare aria-hidden="true" className="size-4" />
              Compare
            </a>
          )
        ) : (
          <div className="mt-1 flex flex-col items-start gap-2 text-sm text-fd-muted-foreground">
            {meta?.immutable && (
              <span className="inline-flex items-center gap-1.5">
                <IconLock aria-hidden="true" className="size-4" />
                Immutable
              </span>
            )}
            <a
              href={`${repoUrl}/releases/tag/${release.id}`}
              target="_blank"
              rel="noreferrer noopener"
              className="inline-flex items-center gap-1.5 font-mono transition-colors hover:text-fd-foreground"
            >
              <IconTag aria-hidden="true" className="size-4" />
              {release.id}
              {meta?.tagVerified && (
                <VerifiedIcon label="Verified tag signature" />
              )}
            </a>
            {meta?.commitSha && (
              <a
                href={`${repoUrl}/commit/${meta.commitSha}`}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 font-mono transition-colors hover:text-fd-foreground"
              >
                <IconGitCommit aria-hidden="true" className="size-4" />
                {meta.commitSha.slice(0, 7)}
                {meta.commitVerified && (
                  <VerifiedIcon label="Verified commit signature" />
                )}
              </a>
            )}
            {release.compareUrl?.includes("/compare/") && (
              <a
                href={release.compareUrl}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 transition-colors hover:text-fd-foreground"
              >
                <IconGitCompare aria-hidden="true" className="size-4" />
                Compare
              </a>
            )}
            {meta?.attestationUrl || meta?.runUrl ? (
              <a
                href={meta.attestationUrl ?? meta.runUrl}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 transition-colors hover:text-fd-foreground"
              >
                <IconCertificate aria-hidden="true" className="size-4" />
                Provenance
              </a>
            ) : (
              <Link
                href="/docs/installation#verify-a-release"
                className="inline-flex items-center gap-1.5 transition-colors hover:text-fd-foreground"
              >
                <IconCertificate aria-hidden="true" className="size-4" />
                Provenance
              </Link>
            )}
          </div>
        )}
      </div>

      <div className="flex min-w-0 flex-col gap-7">
        {release.sections.map((section) => (
          <section key={section.title} className="flex flex-col gap-2">
            <h3 className="text-lg leading-snug text-fd-foreground">
              {section.title}
            </h3>
            <ul className="flex list-disc flex-col gap-2 pl-5 text-sm leading-6 text-fd-muted-foreground marker:text-fd-muted-foreground/50 md:text-[0.9375rem]">
              {section.items.map((item, idx) => (
                <li key={idx}>{renderInline(item)}</li>
              ))}
            </ul>
          </section>
        ))}
      </div>
    </article>
  );
}

export default async function ChangelogPage() {
  const [releases, metaMap] = await Promise.all([
    getChangelog(),
    getGitHubReleaseMeta(),
  ]);
  const latestReleasedId = findLatestRelease(releases)?.id;
  const entries = groupReleases(releases);
  const toc = buildToc(entries);

  return (
    <TOCProvider toc={toc}>
      <div className="mx-auto grid w-full max-w-(--fd-layout-width) grid-cols-1 gap-12 px-4 py-12 md:py-16 xl:grid-cols-[minmax(0,1fr)_auto]">
        <main className="flex min-w-0 flex-col gap-12">
          <header
            className={`flex flex-col gap-4 ${
              entries[0]?.kind === "major" ? "pb-2" : "border-b pb-8"
            }`}
          >
            <h1 className="text-4xl tracking-tight md:text-5xl">Changelog</h1>
            <p className="max-w-2xl text-base text-fd-muted-foreground md:text-lg">
              All notable changes to {appName}, rendered directly from{" "}
              <code className="rounded-md border bg-fd-muted/60 px-1.5 py-0.5 font-mono text-sm text-fd-foreground">
                CHANGELOG.md
              </code>
              .
            </p>
            <div className="flex flex-wrap items-center gap-3 pt-1 text-sm">
              <a
                href={`${repoUrl}/releases`}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                <IconTags aria-hidden="true" className="size-4" />
                GitHub Releases
                <IconExternalLink aria-hidden="true" className="size-3.5" />
              </a>
              <a
                href={`${repoUrl}/blob/${gitConfig.branch}/CHANGELOG.md`}
                target="_blank"
                rel="noreferrer noopener"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                <IconFileText aria-hidden="true" className="size-4" />
                View CHANGELOG.md
                <IconExternalLink aria-hidden="true" className="size-3.5" />
              </a>
              <a
                href="/changelog/rss.xml"
                className="inline-flex items-center gap-1.5 rounded-full border bg-fd-card px-3.5 py-1.5 text-fd-muted-foreground transition-colors hover:bg-fd-accent hover:text-fd-accent-foreground"
              >
                <IconRss aria-hidden="true" className="size-4" />
                RSS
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
                    className="rounded-md border bg-fd-background px-2 py-1 font-mono text-xs text-fd-muted-foreground transition-colors hover:border-fd-primary/40 hover:text-fd-foreground"
                  >
                    {item.title}
                  </a>
                ))}
              </nav>
            </details>
          </header>

          <div className="relative flex flex-col gap-12">
            {entries.map((entry, entryIdx) => {
              const nextIsMajor = entries[entryIdx + 1]?.kind === "major";

              return entry.kind === "major" ? (
                <section
                  key={entry.id}
                  aria-labelledby={entry.id}
                  className={`flex flex-col gap-10 ${
                    nextIsMajor
                      ? ""
                      : "border-b pb-12 last:border-b-0 last:pb-0"
                  }`}
                >
                  <div
                    id={entry.id}
                    className="scroll-mt-24 flex items-center gap-3 font-mono text-sm font-medium text-fd-foreground/80"
                  >
                    <a
                      href={`#${entry.id}`}
                      className="transition-colors hover:text-fd-primary"
                    >
                      {entry.label}
                    </a>
                    <span
                      className="h-px flex-1 bg-fd-border"
                      aria-hidden="true"
                    />
                  </div>
                  <div className="flex flex-col gap-12">
                    {entry.children.map((child, childIdx) => {
                      const nextIsMinor =
                        entry.children[childIdx + 1]?.kind === "minor";

                      return child.kind === "minor" ? (
                        <section
                          key={child.id}
                          aria-labelledby={child.id}
                          className={`flex flex-col gap-10 ${
                            nextIsMinor
                              ? ""
                              : "border-b pb-12 last:border-b-0 last:pb-0"
                          }`}
                        >
                          <div
                            id={child.id}
                            className="scroll-mt-24 flex items-center gap-3 font-mono text-xs text-fd-muted-foreground"
                          >
                            <a
                              href={`#${child.id}`}
                              className="transition-colors hover:text-fd-foreground"
                            >
                              {child.label}
                            </a>
                            <span
                              className="h-px flex-1 bg-fd-border/70"
                              aria-hidden="true"
                            />
                          </div>
                          <div className="flex flex-col gap-12">
                            {child.releases.map((release) => (
                              <ReleaseArticle
                                key={release.id}
                                release={release}
                                isLatest={release.id === latestReleasedId}
                                meta={metaMap.get(release.id)}
                              />
                            ))}
                          </div>
                        </section>
                      ) : (
                        <ReleaseArticle
                          key={child.release.id}
                          release={child.release}
                          isLatest={child.release.id === latestReleasedId}
                          meta={metaMap.get(child.release.id)}
                          showBorder={!nextIsMinor}
                        />
                      );
                    })}
                  </div>
                </section>
              ) : (
                <ReleaseArticle
                  key={entry.release.id}
                  release={entry.release}
                  isLatest={entry.release.id === latestReleasedId}
                  meta={metaMap.get(entry.release.id)}
                  showBorder={!nextIsMajor}
                />
              );
            })}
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
              <Link
                href="/privacy"
                className="transition-colors hover:text-fd-foreground"
              >
                Privacy
              </Link>
            </nav>
          </footer>
        </main>

        <ChangelogToc />
      </div>
    </TOCProvider>
  );
}

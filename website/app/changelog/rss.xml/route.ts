import { getChangelog, type ChangelogRelease } from "@/lib/changelog";
import { appName, siteUrl } from "@/lib/shared";

export const revalidate = false;

const FEED_URL = `${siteUrl}/changelog/rss.xml`;
const CHANGELOG_URL = `${siteUrl}/changelog`;
const INLINE_TOKEN_RE =
  /`([^`]+)`|\[([^\]]+)\]\(([^)\s]+)\)|\*\*([^*]+)\*\*|\*([^*]+)\*/g;

function escapeXml(text: string): string {
  return text
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&apos;");
}

function isSafeHref(href: string): boolean {
  return (
    href.startsWith("https://") ||
    href.startsWith("http://") ||
    href.startsWith("/") ||
    href.startsWith("#")
  );
}

function inlineMarkdownToHtml(text: string): string {
  let out = "";
  let lastIndex = 0;

  for (const match of text.matchAll(INLINE_TOKEN_RE)) {
    const start = match.index ?? 0;
    if (start > lastIndex) {
      out += escapeXml(text.slice(lastIndex, start));
    }

    if (match[1] !== undefined) {
      out += `<code>${escapeXml(match[1])}</code>`;
    } else if (match[2] !== undefined && match[3] !== undefined) {
      const label = escapeXml(match[2]);
      const rawHref = match[3];
      if (!isSafeHref(rawHref)) {
        out += label;
      } else {
        const href = rawHref.startsWith("/")
          ? `${siteUrl}${rawHref}`
          : rawHref.startsWith("#")
            ? `${CHANGELOG_URL}${rawHref}`
            : rawHref;
        out += `<a href="${escapeXml(href)}">${label}</a>`;
      }
    } else if (match[4] !== undefined) {
      out += `<strong>${escapeXml(match[4])}</strong>`;
    } else if (match[5] !== undefined) {
      out += `<em>${escapeXml(match[5])}</em>`;
    }

    lastIndex = start + match[0].length;
  }

  if (lastIndex < text.length) {
    out += escapeXml(text.slice(lastIndex));
  }

  return out;
}

function releaseToHtml(release: ChangelogRelease): string {
  return release.sections
    .map((section) => {
      const items = section.items
        .map((item) => `<li>${inlineMarkdownToHtml(item)}</li>`)
        .join("");
      return `<h3>${escapeXml(section.title)}</h3><ul>${items}</ul>`;
    })
    .join("");
}

function toRfc822(date: string): string | null {
  const parsed = new Date(`${date}T00:00:00Z`);
  if (Number.isNaN(parsed.getTime())) return null;
  return parsed.toUTCString();
}

export async function GET() {
  const releases = (await getChangelog()).filter((r) => !r.unreleased);
  const newestDate = releases.map((r) => r.date).find(Boolean);
  const lastBuildDate = newestDate ? toRfc822(newestDate) : null;

  const itemsXml = releases
    .map((release) => {
      const url = `${CHANGELOG_URL}#${release.id}`;
      const pubDate = release.date ? toRfc822(release.date) : null;
      const lines = [
        "    <item>",
        `      <title>${escapeXml(`${appName} ${release.id}`)}</title>`,
        `      <link>${escapeXml(url)}</link>`,
        `      <guid isPermaLink="true">${escapeXml(url)}</guid>`,
      ];
      if (pubDate) {
        lines.push(`      <pubDate>${escapeXml(pubDate)}</pubDate>`);
      }
      lines.push(
        `      <description>${escapeXml(releaseToHtml(release))}</description>`,
        "    </item>"
      );
      return lines.join("\n");
    })
    .join("\n");

  const channelLines = [
    `    <title>${escapeXml(`${appName} Changelog`)}</title>`,
    `    <link>${escapeXml(CHANGELOG_URL)}</link>`,
    `    <description>${escapeXml(`Release history and notable changes in ${appName}.`)}</description>`,
    "    <language>en-us</language>",
    `    <atom:link href="${escapeXml(FEED_URL)}" rel="self" type="application/rss+xml" />`,
  ];
  if (lastBuildDate) {
    channelLines.push(
      `    <lastBuildDate>${escapeXml(lastBuildDate)}</lastBuildDate>`
    );
  }

  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
${channelLines.join("\n")}
${itemsXml}
  </channel>
</rss>
`;

  return new Response(xml, {
    headers: {
      "Content-Type": "application/rss+xml; charset=utf-8",
      "Cache-Control": "public, max-age=3600",
    },
  });
}

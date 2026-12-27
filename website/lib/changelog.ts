import { readFileSync } from "node:fs";
import { readFile } from "node:fs/promises";
import path from "node:path";

const CHANGELOG_PATH = path.resolve(process.cwd(), "..", "CHANGELOG.md");

export interface ChangelogSection {
  title: string;
  items: string[];
}

export interface ChangelogRelease {
  version: string;
  id: string;
  date?: string;
  unreleased: boolean;
  compareUrl?: string;
  sections: ChangelogSection[];
}

const HEADING_RE = /^## \[([^\]]+)\](?:\s*-\s*(\d{4}-\d{2}-\d{2}))?\s*$/;
const SECTION_RE = /^### (.+?)\s*$/;
const ITEM_RE = /^[-*]\s+(.+)$/;
const REF_LINK_RE = /^\[([^\]]+)\]:\s+(\S+)\s*$/;
const PRERELEASE_RE = /^v?\d+\.\d+\.\d+-/;

export function isPrerelease(version: string): boolean {
  return PRERELEASE_RE.test(version.trim());
}

export function findLatestRelease(
  releases: ChangelogRelease[]
): ChangelogRelease | undefined {
  return (
    releases.find((r) => !r.unreleased && !isPrerelease(r.version)) ??
    releases.find((r) => !r.unreleased)
  );
}

function toAnchorId(version: string, unreleased: boolean): string {
  if (unreleased) return "unreleased";
  const cleaned = version.trim().replace(/[^a-zA-Z0-9._-]+/g, "-");
  return cleaned.startsWith("v") ? cleaned : `v${cleaned}`;
}

export function parseChangelog(markdown: string): ChangelogRelease[] {
  const lines = markdown.replace(/\r\n/g, "\n").split("\n");
  const releases: ChangelogRelease[] = [];
  const refs = new Map<string, string>();

  let currentRelease: ChangelogRelease | null = null;
  let currentSection: ChangelogSection | null = null;

  for (const line of lines) {
    const refMatch = line.match(REF_LINK_RE);
    if (refMatch) {
      refs.set(refMatch[1].toLowerCase(), refMatch[2]);
      currentRelease = null;
      currentSection = null;
      continue;
    }

    const headingMatch = line.match(HEADING_RE);
    if (headingMatch) {
      const version = headingMatch[1].trim();
      const unreleased = version.toLowerCase() === "unreleased";
      currentRelease = {
        version,
        id: toAnchorId(version, unreleased),
        date: headingMatch[2],
        unreleased,
        sections: [],
      };
      releases.push(currentRelease);
      currentSection = null;
      continue;
    }

    if (!currentRelease) continue;

    const sectionMatch = line.match(SECTION_RE);
    if (sectionMatch) {
      currentSection = {
        title: sectionMatch[1].trim(),
        items: [],
      };
      currentRelease.sections.push(currentSection);
      continue;
    }

    if (!currentSection) continue;

    const itemMatch = line.match(ITEM_RE);
    if (itemMatch) {
      currentSection.items.push(itemMatch[1].trim());
      continue;
    }

    // Join indented continuation lines onto the previous bullet item.
    if (/^\s+\S/.test(line) && currentSection.items.length > 0) {
      const last = currentSection.items.length - 1;
      currentSection.items[last] =
        `${currentSection.items[last]} ${line.trim()}`;
    }
  }

  for (const release of releases) {
    release.compareUrl = refs.get(release.version.toLowerCase());
    release.sections = release.sections.filter((s) => s.items.length > 0);
  }

  return releases.filter((r) => r.sections.length > 0);
}

export async function getChangelog(): Promise<ChangelogRelease[]> {
  const raw = await readFile(CHANGELOG_PATH, "utf8");
  return parseChangelog(raw);
}

export function getLatestVersion(): string {
  const raw = readFileSync(CHANGELOG_PATH, "utf8");
  const latest = findLatestRelease(parseChangelog(raw));
  if (!latest) {
    throw new Error("No released version found in CHANGELOG.md");
  }
  return latest.id;
}

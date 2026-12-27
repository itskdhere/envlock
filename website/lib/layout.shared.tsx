import type { BaseLayoutProps, LinkItemType } from "fumadocs-ui/layouts/shared";
import Link from "next/link";
import { IconHistory, IconMcp } from "@tabler/icons-react";
import Github from "@thesvg/react/github";
import { getLatestVersion } from "./changelog";
import { appName, gitConfig, repoUrl } from "./shared";

const githubIcon = (
  <Github aria-hidden="true" className="size-4.5 [&_path]:fill-current" />
);

export const githubIconLink: LinkItemType = {
  type: "icon",
  url: repoUrl,
  label: "GitHub",
  text: "GitHub",
  icon: githubIcon,
  external: true,
};

export function baseOptions({ showVersion = true } = {}): BaseLayoutProps {
  const appVersion = showVersion ? getLatestVersion() : null;

  return {
    nav: {
      title: (
        <>
          <img
            src="/logo.svg"
            alt=""
            width={24}
            height={24}
            draggable={false}
            className="select-none"
          />
          <span className="font-mono text-base font-bold tracking-wide">
            {appName}
          </span>
          {showVersion && (
            <span className="rounded-md bg-fd-primary/10 px-1.5 py-0.5 font-mono text-[11px] font-medium tracking-normal text-fd-primary">
              {appVersion}
            </span>
          )}
        </>
      ),
    },
    links: [
      {
        type: "custom",
        secondary: true,
        children: (
          <Link
            href="/changelog"
            className="me-2 inline-flex items-center gap-1.5 text-sm text-fd-muted-foreground transition-colors hover:text-fd-accent-foreground"
          >
            <IconHistory aria-hidden="true" className="size-4.5" />
            Changelog
          </Link>
        ),
      },
      {
        type: "custom",
        secondary: true,
        children: (
          <Link
            href="/docs/mcp"
            className="me-2 inline-flex items-center gap-1.5 text-sm text-fd-muted-foreground transition-colors hover:text-fd-accent-foreground"
          >
            <IconMcp aria-hidden="true" className="size-4.5" />
            MCP
          </Link>
        ),
      },
      {
        type: "custom",
        secondary: true,
        children: (
          <a
            href={repoUrl}
            target="_blank"
            rel="noreferrer noopener"
            className="me-2 inline-flex items-center gap-1.5 text-sm text-fd-muted-foreground transition-colors hover:text-fd-accent-foreground"
          >
            {githubIcon}
            {`${gitConfig.user}/${gitConfig.repo}`}
          </a>
        ),
      },
    ],
  };
}

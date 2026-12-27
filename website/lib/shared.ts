import { createGetUrl } from "fumadocs-core/source";

export const appName = "EnvLock";
export const siteUrl = "https://envlock.itskdhere.com";
export const siteDescription =
  "Zero-cloud, tamper-evident encryption for your .env files.";
// ponytail: bumped by hand on release; read the latest GitHub release at build time if this goes stale
export const appVersion = "v0.11.0";

export const codeThemes = { light: "one-light", dark: "one-dark-pro" } as const;

export const gitConfig = {
  user: "itskdhere",
  repo: "envlock",
  branch: "main",
};

export const repoUrl = `https://github.com/${gitConfig.user}/${gitConfig.repo}`;

const getImageUrl = createGetUrl("/og/docs");

export function getPageImageUrl(page: { slugs: string[] }) {
  const segments = [...page.slugs, "image.png"];

  return { segments, url: getImageUrl(segments) };
}

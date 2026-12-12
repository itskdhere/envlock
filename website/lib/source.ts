import { llms, loader } from "fumadocs-core/source";
import {
  IconBook,
  IconCertificate,
  IconDownload,
  IconFolders,
  IconHammer,
  IconInfinity2,
  IconKey,
  IconRocket,
  IconStack2,
  IconTerminal2,
  IconUsers,
} from "@tabler/icons-react";
import { createElement, type ReactNode } from "react";
import { asMarkdown } from "fumadocs-core/server";
import { codeThemes } from "./shared";
import { InstallTabs } from "@/components/install-tabs";
import { defineDocs } from "fumadocs-mdx/macro";
import { applyMdxPreset } from "fumadocs-mdx/config";
import { metaSchema, pageSchema } from "fumadocs-core/source/schema";

const docs = defineDocs({
  docs: {
    schema: pageSchema,
    // a collection-level mdxOptions drops the defaults, so rebuild the default preset with our theme
    mdxOptions: applyMdxPreset({ rehypeCodeOptions: { themes: codeThemes } }),
    postprocess: {
      includeProcessedMarkdown: true,
    },
  },
  meta: {
    schema: metaSchema,
  },
});

// Listed explicitly: importing all of Tabler adds ~10s to every compile.
const icons = {
  Book: IconBook,
  Certificate: IconCertificate,
  Download: IconDownload,
  Folders: IconFolders,
  Hammer: IconHammer,
  Infinity2: IconInfinity2,
  Key: IconKey,
  Rocket: IconRocket,
  Stack2: IconStack2,
  Terminal2: IconTerminal2,
  Users: IconUsers,
};

export const source = loader({
  baseUrl: "/docs",
  source: docs.toFumadocsSource(),
  icon(name) {
    if (!name) return;
    const icon = icons[name as keyof typeof icons];
    if (!icon)
      throw new Error(
        `Icon "${name}" is not in the icons map in lib/source.ts`
      );
    return createElement(icon);
  },
});

// The real InstallTabs, not the getMDXComponents() wrapper: a component that doesn't call asMarkdown() stays raw JSX.
const markdownComponents = {
  InstallTabs,
  Callout: ({ title, children }: { title?: string; children?: ReactNode }) =>
    asMarkdown() &&
    createElement(
      "blockquote",
      null,
      title && createElement("p", null, createElement("strong", null, title)),
      children
    ),
  Cards: ({ children }: { children?: ReactNode }) =>
    asMarkdown() && createElement("ul", null, children),
  Card: ({
    title,
    href,
    description,
  }: {
    title: string;
    href: string;
    description?: string;
  }) =>
    asMarkdown() &&
    createElement(
      "li",
      null,
      createElement("a", { href }, title),
      description && `: ${description}`
    ),
};

export const docsLlms = llms(source, {
  renderPage: async (page) => `# ${page.data.title} (${page.url})

${await source
  .getPage(page.slugs, { props: { components: markdownComponents } })!
  .data.getText("processed")}`,
  renderUrl: (item) =>
    /^\/.*\.(md|txt)$/.test(item.url) ? `/llms.mdx${item.url}` : item.url,
});

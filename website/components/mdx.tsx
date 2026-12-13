import defaultMdxComponents from "fumadocs-ui/mdx";
import { Card, type CardProps } from "fumadocs-ui/components/card";
import type { MDXComponents } from "mdx/types";
import { icons, source } from "@/lib/source";
import { InstallTabs } from "./install-tabs";
import { McpTabs } from "./mcp-tabs";

function PageCard({ title, ...props }: CardProps) {
  const docs = props.href?.match(/^\/docs(\/[^#?]*)?$/);
  const slugs = docs?.[1]?.split("/").filter(Boolean) ?? [];
  const name = docs && source.getPage(slugs)?.data.icon;
  const Icon = name ? icons[name as keyof typeof icons] : null;
  // Card's icon prop puts the icon above the title, not beside it.
  const label = Icon ? (
    <span className="flex items-center gap-2">
      <Icon className="size-4 shrink-0" />
      {title}
    </span>
  ) : (
    title
  );
  return <Card {...props} title={label} />;
}

export function getMDXComponents(components?: MDXComponents) {
  return {
    ...defaultMdxComponents,
    Card: PageCard,
    InstallTabs: (props: Parameters<typeof InstallTabs>[0]) => (
      <InstallTabs className="my-6" {...props} />
    ),
    McpTabs,
    ...components,
  } satisfies MDXComponents;
}

declare global {
  type MDXProvidedComponents = ReturnType<typeof getMDXComponents>;
}

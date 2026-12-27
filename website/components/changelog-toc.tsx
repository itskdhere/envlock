"use client";

import { IconAlignLeft } from "@tabler/icons-react";
import { TOCScrollArea, useTOCItems } from "fumadocs-ui/components/toc";
import { TOCItem, TOCItems } from "fumadocs-ui/components/toc/default";

export function ChangelogToc() {
  const items = useTOCItems();
  if (items.length === 0) return null;

  return (
    <aside aria-label="On this page" className="hidden xl:block">
      <div className="sticky top-24 flex max-h-[calc(100svh-7rem)] flex-col pe-1">
        <h3
          id="toc-title"
          className="inline-flex items-center gap-1.5 whitespace-nowrap text-sm text-fd-muted-foreground"
        >
          <IconAlignLeft aria-hidden="true" className="size-4" />
          On this page
        </h3>
        <TOCScrollArea className="ms-px">
          <TOCItems>
            {items.map((item) => (
              <TOCItem
                key={item.url}
                item={item}
                className="whitespace-nowrap tabular-nums"
              />
            ))}
          </TOCItems>
        </TOCScrollArea>
      </div>
    </aside>
  );
}

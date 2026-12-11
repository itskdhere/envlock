import Link from "next/link";
import type { ComponentProps } from "react";
import { IconArrowRight } from "@tabler/icons-react";

// Adapted from Magic UI's Interactive Hover Button (by @AayushBharti)
export function InteractiveHoverLink({
  children,
  ...props
}: ComponentProps<typeof Link>) {
  return (
    <Link
      className="group relative inline-flex h-11 w-auto items-center justify-center overflow-hidden rounded-full border border-fd-primary bg-fd-primary px-6 text-center font-medium text-fd-primary-foreground"
      {...props}
    >
      <div className="flex items-center justify-center gap-2">
        <div className="size-2 rounded-full bg-fd-background transition-all duration-300 group-hover:scale-[100.8] group-focus-visible:scale-[100.8]" />
        <span className="inline-block transition-all duration-300 group-hover:translate-x-12 group-hover:opacity-0 group-focus-visible:translate-x-12 group-focus-visible:opacity-0">
          {children}
        </span>
      </div>
      <div
        aria-hidden="true"
        className="absolute inset-0 z-10 flex translate-x-12 items-center justify-center gap-2 text-fd-foreground opacity-0 transition-all duration-300 group-hover:translate-x-0 group-hover:opacity-100 group-focus-visible:translate-x-0 group-focus-visible:opacity-100"
      >
        <span>{children}</span>
        <IconArrowRight className="size-4" />
      </div>
    </Link>
  );
}

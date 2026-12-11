import type { ReactNode } from "react";
import { HomeLayout } from "fumadocs-ui/layouts/home";
import { baseOptions, githubIconLink } from "@/lib/layout.shared";

// Also wraps app/not-found.tsx, which has no params to pass.
export default function Layout({ children }: { children: ReactNode }) {
  return (
    <HomeLayout
      {...baseOptions({ showVersion: false })}
      links={[{ text: "Documentation", url: "/docs" }, githubIconLink]}
      className="[--fd-layout-width:var(--container-6xl)]"
    >
      {children}
    </HomeLayout>
  );
}

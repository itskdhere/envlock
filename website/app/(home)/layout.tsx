import { HomeLayout } from "fumadocs-ui/layouts/home";
import { baseOptions, githubIconLink } from "@/lib/layout.shared";

export default function Layout({ children }: LayoutProps<"/">) {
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

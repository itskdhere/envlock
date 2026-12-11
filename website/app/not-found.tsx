import type { Metadata } from "next";
import { InteractiveHoverLink } from "@/components/interactive-hover-link";
import HomeLayout from "./(home)/layout";

export const metadata: Metadata = { title: "Not Found" };

export default function NotFound() {
  return (
    <HomeLayout>
      <div className="flex flex-1 flex-col items-center justify-center gap-4 px-8 text-center">
        <h1 className="text-6xl text-fd-muted-foreground">404</h1>
        <h2 className="text-2xl">Page Not Found</h2>
        <p className="max-w-md text-fd-muted-foreground">
          The page you are looking for might have been removed, had its name
          changed, or is temporarily unavailable.
        </p>
        <div className="mt-4">
          <InteractiveHoverLink href="/">Back to Home</InteractiveHoverLink>
        </div>
      </div>
    </HomeLayout>
  );
}

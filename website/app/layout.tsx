import { GeistSans } from "geist/font/sans";
import { GeistSerif } from "geist/font/serif/variable";
import { GeistMono } from "geist/font/mono";
import type { Metadata } from "next";
import { Provider } from "@/components/provider";
import { pickOs } from "@/components/install-tabs";
import { siteUrl } from "@/lib/shared";
import "./global.css";

export const metadata: Metadata = {
  metadataBase: new URL(siteUrl),
  title: { template: "%s | EnvLock", default: "EnvLock" },
  description: "Zero-cloud, tamper-evident encryption for your .env files.",
};

export default function Layout({ children }: LayoutProps<"/">) {
  return (
    <html
      lang="en"
      className={`${GeistSans.variable} ${GeistSerif.variable} ${GeistMono.variable} antialiased`}
      suppressHydrationWarning
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: pickOs }} />
      </head>
      <body className="flex flex-col min-h-screen font-sans">
        <Provider>{children}</Provider>
      </body>
    </html>
  );
}

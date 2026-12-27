import { generateOGImage } from "fumadocs-ui/og";
import { appName, siteUrl } from "@/lib/shared";

export const revalidate = false;

export function GET() {
  return generateOGImage({
    title: "Changelog",
    description: `Release history and notable changes in ${appName}.`,
    site: new URL(siteUrl).host,
  });
}

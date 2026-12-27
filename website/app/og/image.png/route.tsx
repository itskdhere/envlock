import { generateOGImage } from "fumadocs-ui/og";
import { appName, siteDescription, siteUrl } from "@/lib/shared";

export const revalidate = false;

export function GET() {
  return generateOGImage({
    title: appName,
    description: siteDescription,
    site: new URL(siteUrl).host,
  });
}

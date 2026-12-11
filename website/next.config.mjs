import { createMDX } from "fumadocs-mdx/next";

const withMDX = createMDX();

/** @type {import('next').NextConfig} */
const config = {
  output: "export",
  turbopack: {
    resolveAlias: { "lucide-react": "./lib/lucide-tabler.ts" },
  },
};

export default withMDX(config);

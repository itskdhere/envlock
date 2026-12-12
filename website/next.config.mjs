import { createMDX } from "fumadocs-mdx/next";

const withMDX = createMDX();

/** @type {import('next').NextConfig} */
const config = {
  turbopack: {
    resolveAlias: { "lucide-react": "./lib/lucide-tabler.ts" },
  },
  async rewrites() {
    return [
      { source: "/docs.md", destination: "/llms.mdx/docs.md" },
      { source: "/docs/:path*.md", destination: "/llms.mdx/docs/:path*.md" },
      { source: "/api/mcp", destination: "/mcp" },
    ];
  },
};

export default withMDX(config);

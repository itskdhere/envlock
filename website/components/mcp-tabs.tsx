import type { ReactNode } from "react";
import { asMarkdown } from "fumadocs-core/server";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "fumadocs-ui/components/tabs";
import { ServerCodeBlock } from "fumadocs-ui/components/codeblock.rsc";
import ClaudeCode from "@thesvg/react/claude-code";
import Codex from "@thesvg/react/codex";
import Cursor from "@thesvg/react/cursor";
import Devin from "@thesvg/react/devin";
import Kiro from "@thesvg/react/kiro";
import ModelContextProtocol from "@thesvg/react/model-context-protocol";
import { codeThemes, siteUrl } from "@/lib/shared";
import { GoogleAntigravity, VisualStudioCode, Zed } from "./brand-icons";
import { themed } from "./themed-icon";

const url = `${siteUrl}/mcp`;
const json = (servers: object) => JSON.stringify(servers, null, 2);

type Client = {
  name: string;
  icon: ReactNode;
  // Only `code` and **bold**: Inline renders just those, and /docs/mcp.md uses the text as-is.
  text: string;
  code: string;
  lang: "bash" | "json";
  file?: string;
};

const clients: Client[] = [
  {
    name: "MCP",
    icon: themed(ModelContextProtocol),
    text: "The server uses the **Streamable HTTP** transport and needs no API key or sign-in. Most clients accept this entry:",
    code: json({ mcpServers: { "envlock-docs": { url } } }),
    lang: "json",
  },
  {
    name: "Claude Code",
    icon: <ClaudeCode />,
    text: "Run this to add it for every project. To share it with your team instead, use `--scope project`, which writes `.mcp.json`:",
    code: `claude mcp add --scope user --transport http envlock-docs ${url}`,
    lang: "bash",
  },
  {
    name: "Codex",
    icon: themed(Codex),
    text: "Run this to add it for every project:",
    code: `codex mcp add envlock-docs --url ${url}`,
    lang: "bash",
  },
  {
    name: "Cursor",
    icon: themed(Cursor),
    text: "Add this to `~/.cursor/mcp.json` for every project, or to `.cursor/mcp.json` for one project:",
    code: json({ mcpServers: { "envlock-docs": { url } } }),
    lang: "json",
    file: "~/.cursor/mcp.json",
  },
  {
    name: "VS Code",
    icon: <VisualStudioCode />,
    text: "Add this to `~/.copilot/mcp-config.json` for every project, or to `.mcp.json` at the root of one project:",
    code: json({
      mcpServers: { "envlock-docs": { type: "http", url, tools: ["*"] } },
    }),
    lang: "json",
    file: "~/.copilot/mcp-config.json",
  },
  {
    name: "Antigravity",
    icon: <GoogleAntigravity />,
    text: "Add this to `~/.gemini/config/mcp_config.json` for every project, or to `.agents/mcp_config.json` for one project:",
    code: json({ mcpServers: { "envlock-docs": { serverUrl: url } } }),
    lang: "json",
    file: "~/.gemini/config/mcp_config.json",
  },
  {
    name: "Devin",
    icon: <Devin />,
    text: "Run this to add it for every project. To share it with your team instead, use `-s project`. In the Devin app, open **Customize > MCPs**, choose **New MCP**, select the **HTTP** transport, and enter the server URL:",
    code: `devin mcp add -s user envlock-docs ${url}`,
    lang: "bash",
  },
  {
    name: "Kiro",
    icon: <Kiro />,
    text: "Add this to `~/.kiro/settings/mcp.json` for every project, or to `.kiro/settings/mcp.json` for one project:",
    code: json({ mcpServers: { "envlock-docs": { url } } }),
    lang: "json",
    file: "~/.kiro/settings/mcp.json",
  },
  {
    name: "Zed",
    icon: themed(Zed),
    text: "Add this to your Zed user `settings.json` for every project, or use **Settings > AI > MCP Servers > Add Remote Server**:",
    code: json({ context_servers: { "envlock-docs": { url } } }),
    lang: "json",
    file: "settings.json",
  },
];

const toValue = (name: string) => name.toLowerCase().replace(/\s+/g, "-");

function Inline({ text }: { text: string }) {
  return text.split(/(`[^`]+`|\*\*[^*]+\*\*)/).map((part, i) => {
    if (part.startsWith("`")) return <code key={i}>{part.slice(1, -1)}</code>;
    if (part.startsWith("**"))
      return <strong key={i}>{part.slice(2, -2)}</strong>;
    return part;
  });
}

export function McpTabs() {
  if (asMarkdown()) {
    return clients
      .map(
        (c) => `**${c.name}**: ${c.text}\n\n\`\`\`${c.lang}\n${c.code}\n\`\`\``
      )
      .join("\n\n");
  }

  return (
    <Tabs groupId="mcp-client" defaultValue={toValue(clients[0].name)}>
      <TabsList>
        {clients.map((c) => (
          <TabsTrigger key={c.name} value={toValue(c.name)}>
            {c.icon}
            <span>{c.name}</span>
          </TabsTrigger>
        ))}
      </TabsList>
      {clients.map((c) => (
        <TabsContent key={c.name} value={toValue(c.name)}>
          <p>
            <Inline text={c.text} />
          </p>
          <ServerCodeBlock
            lang={c.lang}
            themes={codeThemes}
            code={c.code}
            codeblock={c.file ? { title: c.file } : undefined}
          />
        </TabsContent>
      ))}
    </Tabs>
  );
}

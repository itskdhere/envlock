import { NextResponse, type NextRequest } from "next/server";
import { isMarkdownPreferred, rewritePath } from "fumadocs-core/negotiation";

// /install, /update and /uninstall are hardcoded in released binaries (cmd/update.go), so they must keep working.
const SCRIPTS_BASE =
  "https://github.com/itskdhere/envlock/releases/latest/download";

const { rewrite: rewriteDocs } = rewritePath(
  "/docs{/*path}",
  "/llms.mdx/docs{/*path}.md"
);

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;

  if (pathname === "/docs" || pathname.startsWith("/docs/")) {
    const target =
      isMarkdownPreferred(request) &&
      !/\.(md|txt)$/.test(pathname) &&
      rewriteDocs(pathname);
    return target
      ? NextResponse.rewrite(new URL(target, request.nextUrl), {
          headers: { Vary: "Accept" },
        })
      : NextResponse.next();
  }

  const path = pathname.replace(/\/+$/, "") || "/";
  const userAgent = (request.headers.get("user-agent") || "").toLowerCase();

  const [, base, ext] = path.match(/^(\/\w+)\.(sh|ps1)$/) ?? [];
  const name = (base ?? path) === "/uninstall" ? "uninstall" : "install";
  if (ext) return script(name, ext);

  if (userAgent.includes("curl") || userAgent.includes("wget")) {
    return script(name, "sh");
  }
  if (
    userAgent.includes("powershell") ||
    userAgent.includes("pwsh") ||
    userAgent.includes("winhttp")
  ) {
    return script(name, "ps1");
  }
  if (path === "/") return NextResponse.next();

  const hash = path === "/install" ? "" : `#${path.slice(1)}`;
  return NextResponse.redirect(
    new URL(`/docs/installation${hash}`, request.url),
    302
  );
}

export const config = {
  matcher: [
    {
      source: "/",
      has: [
        {
          type: "header",
          key: "user-agent",
          value:
            ".*([Cc][Uu][Rr][Ll]|[Ww][Gg][Ee][Tt]|[Pp][Oo][Ww][Ee][Rr][Ss][Hh][Ee][Ll][Ll]|[Pp][Ww][Ss][Hh]|[Ww][Ii][Nn][Hh][Tt][Tt][Pp]).*",
        },
      ],
    },
    "/install",
    "/update",
    "/uninstall",
    "/install.sh",
    "/install.ps1",
    "/update.sh",
    "/update.ps1",
    "/uninstall.sh",
    "/uninstall.ps1",
    {
      source: "/docs/:path*",
      has: [
        {
          type: "header",
          key: "accept",
          value: ".*text/(markdown|x-markdown|plain).*",
        },
      ],
    },
  ],
};

async function script(name: string, ext: string) {
  const upstream = await fetch(`${SCRIPTS_BASE}/${name}.${ext}`, {
    headers: { "User-Agent": "EnvLock-Website" },
  });

  if (!upstream.ok) {
    return new Response(`Error fetching script: HTTP ${upstream.status}`, {
      status: upstream.status,
    });
  }

  const contentType = ext === "sh" ? "text/x-shellscript" : "text/plain";
  return new Response(await upstream.text(), {
    headers: {
      "Content-Type": `${contentType}; charset=utf-8`,
      "Cache-Control": "public, max-age=300",
      "Access-Control-Allow-Origin": "*",
    },
  });
}

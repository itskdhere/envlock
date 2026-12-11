// /install and /uninstall are hardcoded in released binaries (cmd/update.go), so they must keep working.

const SCRIPTS_BASE =
  "https://github.com/itskdhere/envlock/releases/latest/download";

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const userAgent = (request.headers.get("User-Agent") || "").toLowerCase();
    const path = url.pathname.replace(/\/+$/, "") || "/";

    const direct = path.match(/^\/((?:un)?install)\.(sh|ps1)$/);
    if (direct) {
      return script(direct[1], direct[2]);
    }

    if (path === "/" || path === "/install" || path === "/uninstall") {
      const name = path === "/uninstall" ? "uninstall" : "install";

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

      if (path === "/") {
        return env.ASSETS.fetch(request);
      }

      const hash = name === "uninstall" ? "#uninstall" : "";
      return Response.redirect(new URL(`/docs/installation${hash}`, url), 302);
    }

    return env.ASSETS.fetch(request);
  },
};

async function script(name, ext) {
  const upstream = await fetch(`${SCRIPTS_BASE}/${name}.${ext}`, {
    headers: { "User-Agent": "EnvLock-Cloudflare-Worker" },
    cf: { cacheTtl: 300, cacheEverything: true },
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

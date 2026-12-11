# EnvLock Website

Landing page and docs for [envlock.itskdhere.com](https://envlock.itskdhere.com), built with [Fumadocs](https://fumadocs.dev) on Next.js as a static export.

Docs pages live in `content/docs`, the landing page in `app/(home)/page.tsx`.

```bash
pnpm install
pnpm dev       # http://localhost:3000, docs and landing page only
pnpm build     # static site in out/
pnpm preview   # serve out/ through the Worker, as in production: http://localhost:8787
```

## Deployment

One Cloudflare Worker serves the whole domain ([`wrangler.jsonc`](wrangler.jsonc)):

- [`worker.js`](worker.js) handles `/`, `/install*`, and `/uninstall*`. curl, wget, and PowerShell get the install scripts. Browsers get the landing page at `/` and are redirected to the install docs from `/install` and `/uninstall`.
- Every other path is served from `out/`.

`/install` and `/uninstall` are hardcoded in released binaries, so they must keep working. After changing the Worker, check them with `pnpm preview`:

```bash
curl -s localhost:8787/install | head -1                   # install.sh
curl -s -A PowerShell localhost:8787/install | head -1     # install.ps1
curl -sI -A Mozilla localhost:8787/install | grep -i location
```

Pushes to `main` that touch `website/` deploy through [`.github/workflows/website.yml`](../.github/workflows/website.yml), which needs the `CLOUDFLARE_API_TOKEN` and `CLOUDFLARE_ACCOUNT_ID` repository secrets. To deploy by hand: `pnpm run deploy`.

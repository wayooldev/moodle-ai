---
linear_story_id: "4029d559-cf22-43a9-808f-1d4ecf681263"
linear_story_identifier: "WAY-185"
linear_story_title: "[MAI] Migrar web a Vite+Bun y backend Go en VPS"
linear_story_url: "https://linear.app/wayool/issue/WAY-185/mai-migrar-web-a-vitebun-y-backend-go-en-vps"
linear_story_state: "In Progress"
linear_team: "Wayool"
linear_project: "moodle-ai"
linear_label: "MAI"
---

## Why

moodle-ai ya es un producto usable (Clerk, campus BYOK, dashboard, chat, MCP y Alexa+), pero opera fuera del stack profesional del resto de Wayool: Next.js + Express, Neon y Cloudflare Tunnel. Hay que llevar la web a Vite+Bun en Vercel y el backend a Go en la VPS Hetzner, con Postgres compartido y nginx, sin romper los flujos de usuario ni los clientes MCP.

Negocio: [WAY-185](https://linear.app/wayool/issue/WAY-185/mai-migrar-web-a-vitebun-y-backend-go-en-vps).

## What Changes

- **BREAKING**: la web deja de ser Next.js; pasa a SPA Vite + Bun desplegada en Vercel, con Clerk en cliente, Husky, Sentry y PostHog.
- **BREAKING**: las APIs de campus, chat y create-code dejan Vercel y viven en un proceso Go (`cmd/api`) detrás de nginx.
- **BREAKING**: MCP + OAuth 2.1 de Alexa+ dejan Express y viven en un segundo proceso Go (`cmd/mcp`) del mismo módulo, detrás de nginx en `mcp-lms.wayool.com`.
- **BREAKING**: los datos pasan de Neon a `shared-postgres` (DB/rol `moodle_ai`). Los wstokens cifrados MUST seguir abriendo con la misma `TOKEN_ENCRYPTION_KEY`.
- El chat se reescribe: Gemini y tools Moodle en Go; el browser deja el cliente AI SDK / `useChat`.
- Rate limit distribuido pasa a Redis local en la VPS. Secretos de DB, cifrado y Gemini salen de Vercel.
- Se retiran Next.js, Express MCP, Cloudflare Tunnel de MCP y Neon como runtime de producción tras el corte.
- Se actualiza el contexto OpenSpec del repo (hoy exige Next.js, Express y Neon).

## Capabilities

### New Capabilities

- `spa-web-product`: SPA Vite con landing, onboarding, dashboard, settings, chat UI y consentimiento Alexa; Clerk en cliente; guards de ruta.
- `campus-http-api`: API Go autenticada con JWT Clerk para estado/credenciales/prueba de campus, site/courses/assignments/calendar y create-code de Alexa.
- `campus-chat-agent`: chat Gemini en Go con tools Moodle allowlisted, rate limit, anti prompt-injection, stream al browser y traces sin secretos.
- `mcp-oauth-surface`: proceso MCP Go con tools actuales, Streamable HTTP, SSE legado, OAuth 2.1 (authorize/token/PKCE) y auth Cursor/Alexa.
- `credential-store`: Postgres compartido, schema actual y AES-GCM compatible con ciphertext existente.
- `platform-delivery`: un módulo Go, dos procesos, GHCR, nginx/TLS, DNS de API y MCP, web estática en Vercel, corte desde Neon/Tunnel.
- `observability-and-quality`: env tipado, Sentry con scrubbing, PostHog en web, rate limit Redis, CI Bun + Go, Playwright.

### Modified Capabilities

Ninguna. `openspec/specs/` no tiene specs canónicos; los changes previos no se archivaron.

## Impact

`apps/web` (reescritura SPA), nuevo `apps/api` Go, retiro de `apps/mcp` Node y `packages/*` JS, Vercel (framework estático + Bun), VPS (`/opt/moodle-ai`, nginx, `shared-postgres`, Redis), DNS `api.moodle-ai.wayool.com` y `mcp-lms.wayool.com`, GitHub Actions, env de web/API/MCP. Clerk, contrato MCP/OAuth y UX de producto se conservan.

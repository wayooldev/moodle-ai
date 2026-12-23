## Context

See proposal.md — Why. Hoy `apps/web` es Next.js 15 en Vercel (`moodle-ai.wayool.com`); `apps/mcp` es Express en la VPS, publicado solo por Cloudflare Tunnel en `mcp-lms.wayool.com`; Postgres es Neon. El resto de productos Wayool usa SPA Vite+Bun en Vercel y API Go en Hetzner (`shared-postgres` en red `postgres_default`, nginx en `127.0.0.1`, GHCR + SSH). Watchily ya verificó Clerk JWT en Go con JWKS. No hay specs canónicos en `openspec/specs/`.

Decisiones ya cerradas con el usuario: SPA Vite+Bun; Go en VPS; un módulo y dos procesos; Postgres compartido; chat reescrito; nginx para API y MCP.

## Goals / Non-Goals

**Goals:**
- Conservar UX, Clerk, BYOK, contrato MCP/OAuth y host `mcp-lms.wayool.com`
- Aislar ciclo de vida de API y MCP
- Compatibilidad binaria del cifrado AES-GCM
- Tooling Bun/Husky/Sentry/PostHog alineado a Watchily/MangaTrack
- Corte con rollback de origen público

**Non-Goals:**
- Nuevas features de producto (semana escolar, visión, i18n, billing)
- Prisma, tRPC, Zustand, cambiar Clerk
- Unificar API+MCP en un solo proceso
- E2E Alexa con skill real
- Mantener Neon o el Tunnel como runtime de producción tras el corte

## Decisions

### 1. Web: Vite + Bun + React Router + `@clerk/react`
- **Choice:** `apps/web` se reescribe como SPA. Rutas actuales se conservan. Guards de auth/onboarding pasan a cliente + `GET /api/moodle/status`. Env público `VITE_*`.
- **Rationale:** mismo patrón que Watchily; la UI actual ya es casi toda client-side.
- **Alternatives:** shims `next/*` como muleta permanente — solo aceptable como puente temporal; TanStack Router — MangaTrack lo usa, Watchily no; se elige React Router por cercanía a Watchily.

### 2. Un módulo Go, dos binarios
- **Choice:** `apps/api` con `cmd/api` (HTTP campus/chat/create-code) y `cmd/mcp` (MCP+OAuth). Paquetes `internal/` compartidos: `config`, `db`, `crypto`, `moodle`, `clerk`, `oauth`, `ratelimit`, `observability`.
- **Rationale:** sesiones MCP en memoria; un restart de API no debe tumbar Cursor/Alexa. El dominio (crypto, wstoken, schema) no se duplica.
- **Alternatives:** un proceso — más simple, peor aislamiento; dos módulos — duplica crypto/OAuth.

### 3. Auth web → API
- **Choice:** la SPA envía `Authorization: Bearer <Clerk JWT>`. `cmd/api` verifica JWKS (`CLERK_JWKS_URL`), igual que Watchily. CORS allowlist: `https://moodle-ai.wayool.com` + orígenes locales Vite.
- **Rationale:** Vercel ya no tiene servidor; cookies de Next desaparecen.
- **Alternatives:** proxy Vercel `/api` → VPS (Watchily lo hace) — útil para same-origin; se puede añadir rewrite `/api/*` hacia `https://api.moodle-ai.wayool.com/api/*` para evitar CORS en prod. **Decisión:** rewrite Vercel `/api` + CORS para local/preview.

### 4. Create-code Alexa
- **Choice:** la SPA llama a `cmd/api` `POST /api/oauth/create-code` con JWT. El API upserta `users` y escribe `oauth_authorization_codes` en Postgres. `cmd/mcp` solo canjea el code. Se elimina el hop `INTERNAL_API_KEY` web→MCP.
- **Rationale:** el API ya tiene identidad Clerk; MCP no necesita hablar con Clerk.
- **Alternatives:** API llama a MCP interno — conserva el hop y acopla deploys.

### 5. Chat reescrito
- **Choice:** `POST /api/chat` en Go: rate limit, anti-injection, carga campus, loop Gemini + tools allowlisted (máx. 5 steps), stream SSE o chunked JSON de texto/eventos de tool. UI propia, sin `useChat`.
- **Rationale:** el usuario pidió reescritura; el protocolo AI SDK ataría el backend Go a un formato de Vercel.
- **Alternatives:** emitir UI message stream del AI SDK — menos cambio de UI, más acoplamiento.

### 6. Postgres compartido
- **Choice:** DB/rol `moodle_ai` en `shared-postgres`, contenedores unidos a `postgres_default`, `DATABASE_URL=postgres://moodle_ai:...@shared-postgres:5432/moodle_ai`. Schema = `packages/db/schema.sql`. Migración: `pg_dump` Neon → restore, misma `TOKEN_ENCRYPTION_KEY`.
- **Rationale:** patrón VPS; Neon deja de ser dependencia de runtime.
- **Alternatives:** Go contra Neon — menos corte, deja el outlier.

### 7. Crypto
- **Choice:** portar exactamente `packages/db/crypto.js` (clave hex 64 o SHA-256; nonce 12 bytes; tag GCM al final del ciphertext; base64).
- **Rationale:** sin esto los wstokens migrados no abren.

### 8. Rate limit
- **Choice:** Redis local `moodle-ai-redis` en la compose, no Upstash. Política: fail-closed en `/oauth/token` y writes de credentials; fail-open documentado en lecturas si Redis cae. Nginx mantiene `limit_req zone=wayool_api`.
- **Rationale:** Upstash no está en el VPS actual; el resto de APIs usa Redis local.
- **Alternatives:** conservar Upstash REST — funciona, pero diverge del VPS.

### 9. Puertos, hosts, deploy
- **Choice:** API `127.0.0.1:8095`, MCP `127.0.0.1:8096`. Nginx + Certbot: `api.moodle-ai.wayool.com` y `mcp-lms.wayool.com`. MCP: `proxy_buffering off`, timeouts largos. DNS de ambos hosts al VPS (hoy `mcp-lms` está en Cloudflare). Compose en `/opt/moodle-ai`. CI: tests Go + imagen GHCR + deploy SSH como Watchily. Web: Vercel root `apps/web`, install/build Bun, `outputDirectory: dist`, rewrite SPA.
- **Rationale:** 8090–8094 ocupados; nginx es el ingress del VPS.
- **Alternatives:** conservar Tunnel solo para MCP — el usuario pidió nginx para ambos.

### 10. MCP SDK y transportes
- **Choice:** `github.com/modelcontextprotocol/go-sdk` Streamable HTTP. Conservar SSE legado mientras Cursor/clientes actuales lo usen. OAuth metadata/issuer = `https://mcp-lms.wayool.com`.
- **Rationale:** contrato público no cambia de host.

### 11. Calidad
- **Choice:** Bun (`packageManager bun@1.5.0`), `bun lint` / `bun check` / `bun test`, Husky + lint-staged, Playwright contra Vite preview + API local. Go: `go test ./...` + govulncheck. Quality workflow deja npm/Next.
- **Rationale:** paridad con Watchily/MangaTrack.

## Risks / Trade-offs

- [Ciphertext incompatible] → tests de roundtrip Go vs vectores generados por el JS actual antes del restore.
- [DNS/TLS de mcp-lms] → emitir cert en nginx antes de cambiar DNS; TTL bajo; Tunnel queda arriba hasta health 200.
- [Sesiones MCP en memoria] → reinicio de `cmd/mcp` corta sesiones; documentar; no reiniciar MCP en deploys solo-API.
- [Chat rewrite regresiona UX] → conservar tools, idioma, errores 429/400/503 y scrubbing; e2e de errores de chat.
- [Preview Vercel vs API prod] → CORS + `VITE_API_BASE_URL`; previews no escriben prod si se usa API local/staging.
- [VPS 4GB] → binarios Go + Redis chico; `mem_limit` como MangaTrack.
- [Clerk JWKS / clock skew] → RS256, exp obligatorio, cache JWKS.

## Migration Plan

1. Scaffold Bun web + módulo Go; CI en `dev`.
2. Port crypto/schema; crear DB `moodle_ai`; tests de compatibilidad.
3. Implementar `cmd/api` y `cmd/mcp`; compose/nginx en staging local VPS si hace falta.
4. Copiar datos Neon → shared-postgres en ventana; verificar decrypt de una fila.
5. Publicar API/MCP en nginx; smoke health; cambiar DNS MCP; desplegar SPA.
6. Verificar Clerk, onboarding, dashboard, chat, Cursor MCP, consent Alexa.
7. Apagar Express, Tunnel y desconectar Neon. Rollback: DNS/origen anterior + misma encryption key; no rotar secretos en el corte.

## Open Questions

- ¿Los previews Vercel hablan con `api.moodle-ai.wayool.com` o con un API staging? Por defecto: producción API; local usa proxy Vite. Staging API no está en alcance salvo que se pida.
- ¿Cloudflare proxy (naranja) delante de nginx tras el cambio de DNS? Por defecto: DNS al VPS como `api.watchily.wayool.com`, salvo que Alexa exija el proxy actual.

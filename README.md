# Moodle AI

Producto multi-usuario: SPA Vite + Bun (Clerk + BYOK wstoken) y backend Go (API campus + MCP Cursor/Alexa+ OAuth 2.1).

## Flujo Git (obligatorio)

```
dev  = trabajo diario (commits / push)
main = producción (solo via PR merge)
```

1. Trabaja siempre en `dev`
2. `git commit` + `git push origin dev`
3. Abre PR `dev` → `main`
4. Al hacer **merge a `main`**:
   - **Vercel** despliega la SPA (GitHub integration, root `apps/web`)
   - **GHCR** construye la imagen Go (`go-ghcr.yml`)

## Monorepo

```
apps/web    Vite + React Router + Clerk → Vercel
apps/api    cmd/api (campus/chat/create-code) y cmd/mcp (MCP + OAuth) → VPS
```

Hosts:
- Web: `https://moodle-ai.wayool.com`
- API: `https://api.moodle-ai.wayool.com`
- MCP: `https://mcp-lms.wayool.com`

## Setup local

1. Copia `.env.example` a `apps/api/.env` y `apps/web/.env.local`
2. Postgres local o `shared-postgres` con DB/rol `moodle_ai` (`docs/sql/create-moodle-ai-db.sql` + `packages/db/schema.sql`)
3. `bun install`
4. API: `bun run dev:api`
5. MCP: `bun run dev:mcp`
6. Web: `bun run dev:web` (proxy `/api` → `cmd/api`)

Clerk: aplicación **moodle-ai**. En la SPA solo va `VITE_CLERK_PUBLISHABLE_KEY`. La API verifica JWT con `CLERK_JWKS_URL`. Para dejar una sola cuenta, define `ALLOWED_CLERK_USER_IDS` en la API/MCP y `VITE_ALLOWED_CLERK_USER_ID` en la web.

## Calidad

```bash
bun run lint
bun run typecheck
bun run test
bun run test:api
bun run test:e2e:list
```

## Deploy

- Web: merge a `main` → Vercel (estático, rewrite SPA y `/api` al host público de la API)
- API/MCP: imagen GHCR + compose en `/opt/moodle-ai` (`deploy/moodle-ai/docker-compose.yml`) detrás de nginx
- Corte y rollback: `docs/cutover-rollback.md`

Nunca commits de `.env` ni secretos reales.

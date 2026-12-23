## 1. Scaffold y contexto

- [x] 1.1 Crear rama de trabajo desde `dev` y verificar `git status` limpio en esa rama
- [x] 1.2 Actualizar `openspec/config.yaml` (quitar Keep Next/Express/Neon; declarar Vite+Bun, Go API/MCP, shared-postgres) y verificar el texto nuevo
- [x] 1.3 Añadir raíz Bun (`packageManager`, workspaces, husky, lint-staged) y verificar `bun install` genera `bun.lock`
- [x] 1.4 Crear módulo Go `apps/api` con `cmd/api`, `cmd/mcp` e `internal/` vacío compilable y verificar `go test ./...` en ese módulo

## 2. Store, crypto y Moodle

- [x] 2.1 Portar AES-GCM a Go con la misma derivación y encoding y verificar roundtrip + rechazo de ciphertext alterado con `go test`
- [x] 2.2 Verificar que Go descifra un vector generado por `packages/db/crypto.js` con la misma `TOKEN_ENCRYPTION_KEY`
- [x] 2.3 Portar acceso pgx al schema actual (`users`, credentials, OAuth) y verificar queries de upsert/lookup con Postgres de test o skip documentado
- [x] 2.4 Portar cliente Moodle (site, courses, contents, assignments normalizados, calendar con fallback) y verificar tests de normalización
- [x] 2.5 Documentar SQL de alta de DB/rol `moodle_ai` en shared-postgres y verificar que el script no incluye secretos reales

## 3. API campus

- [x] 3.1 Validar env de `cmd/api` al boot y verificar que falta `TOKEN_ENCRYPTION_KEY` impide listen
- [x] 3.2 Verificar JWT Clerk vía JWKS y verificar 401 sin Bearer en `GET /api/moodle/status`
- [x] 3.3 Implementar CORS + health `/healthz` y verificar preflight desde origen SPA allowlisted
- [x] 3.4 Implementar status/credentials/test y verificar que credentials no devuelve wstoken
- [x] 3.5 Implementar site/courses/assignments/calendar y verificar 404/not-connected sin credencial
- [x] 3.6 Implementar `POST /api/oauth/create-code` autenticado que escribe el code en Postgres y verificar rechazo anónimo
- [x] 3.7 Rate limit Redis en writes/chat/create-code y verificar 429 al exceder el cupo

## 4. Chat

- [x] 4.1 Implementar `POST /api/chat` con policy, allowlist de tools, tope de steps y modelo free-tier documentado; verificar 404/not-connected sin campus
- [x] 4.2 Stream de respuesta al cliente y UI de chat sin `useChat`; verificar en browser local un turno con tool de cursos
- [x] 4.3 Rechazar injection y falta de Gemini key; verificar 400 y 503
- [x] 4.4 Langfuse/Sentry scrub en chat; verificar que un trace de prueba no contiene wstoken ni Authorization

## 5. MCP y OAuth

- [x] 5.1 Validar env de `cmd/mcp` al boot y verificar health HTTP 200
- [x] 5.2 Auth `X-Api-Key` y Bearer; verificar 401 Alexa sin `WWW-Authenticate`
- [x] 5.3 Montar Streamable HTTP `/mcp` y SSE legado con las 5 tools; verificar initialize + `get_site_info` con API key de test
- [x] 5.4 Portar metadata OAuth, authorize redirect, token PKCE/refresh/client_credentials; verificar exchange válido e rechazo de verifier inválido
- [x] 5.5 Rate limit fail-closed en `/oauth/token`; verificar 429 sin emitir token

## 6. SPA Vite

- [x] 6.1 Scaffold Vite+React+Tailwind en `apps/web` con React Router y `@clerk/react`; verificar `bun run dev` sirve `/`
- [x] 6.2 Portar landing, privacy, terms, header/footer y verificar landing signed-out con CTA Clerk
- [x] 6.3 Portar onboarding, settings, dashboard (cursos/tareas/calendario) y verificar redirect a `/onboarding` sin campus
- [x] 6.4 Portar consent Alexa y verificar approve llama create-code y redirige con `code`
- [x] 6.5 Cliente API con Bearer Clerk, Sentry y PostHog opcionales; verificar que la SPA arranca sin key de PostHog
- [x] 6.6 `vercel.json` Bun + rewrite SPA + rewrite `/api` al host público de la API; verificar build `bun run build` genera `dist`
- [x] 6.7 Proxy Vite `/api` a `cmd/api` local y verificar dashboard carga datos contra API local

## 7. Calidad y CI

- [x] 7.1 Husky pre-commit con lint-staged; verificar que el hook existe y corre lint/fmt en staged
- [x] 7.2 Sustituir quality workflow a Bun + `go test` + govulncheck; verificar el YAML ya no usa `npm ci` ni `next build`
- [x] 7.3 Workflow GHCR/deploy SSH para la imagen Go; verificar build de imagen local con ambos binarios
- [x] 7.4 Actualizar Playwright a Vite preview + API; verificar spec unauth `/dashboard` y smoke consent
- [x] 7.5 Actualizar README/.env.example (hosts, Bun, Go, shared-postgres, sin Neon/Tunnel) y verificar que no hay secretos reales

## 8. VPS, datos y corte

- [x] 8.1 Compose `/opt/moodle-ai` (api, mcp, redis) en `postgres_default`, puertos 8095/8096; verificar health local en la VPS
- [x] 8.2 Nginx+Certbot para `api.moodle-ai.wayool.com` y `mcp-lms.wayool.com` (MCP sin buffering); verificar configs y `nginx -t`
- [x] 8.3 Dump Neon → restore `moodle_ai` y verificar decrypt de al menos una credencial migrada
- [ ] 8.4 Cambiar DNS MCP/API al VPS solo tras health público 200; verificar `https://mcp-lms.wayool.com/health` y health de la API
- [ ] 8.5 Smoke prod: Clerk, dashboard, chat, MCP Cursor, consent Alexa; verificar cada flujo
- [ ] 8.6 Retirar Next/Express/Tunnel/Neon del runtime, conmutar Vercel a SPA y verificar rollback documentado (origen anterior + misma encryption key)
- [x] 8.7 `openspec validate vite-bun-go-platform --strict` y verificar salida sin errores

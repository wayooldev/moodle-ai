# Corte y rollback

## Antes del corte

1. Crear DB/rol `moodle_ai` con `docs/sql/create-moodle-ai-db.sql` y aplicar `packages/db/schema.sql`.
2. `pg_dump` de Neon y restore en `moodle_ai`.
3. Verificar decrypt de al menos una fila `moodle_credentials` con la misma `TOKEN_ENCRYPTION_KEY`.
4. Publicar API/MCP en nginx y comprobar health local `127.0.0.1:8095/healthz` y `127.0.0.1:8096/health`.

## Corte

1. Emitir TLS (Certbot) con DNS todavía en el origen anterior si hace falta un certificado previo; si no, apuntar DNS y emitir.
2. Cambiar DNS de `api.moodle-ai.wayool.com` al VPS tras health público 200. El API nuevo puede publicarse antes que la SPA porque la web Next actual sigue usando sus propias rutas y Neon.
3. Conmutar Vercel a la SPA y comprobar que consent escribe el código OAuth con `POST /api/oauth/create-code` en la API Go. Quitar de Vercel `DATABASE_URL`, `TOKEN_ENCRYPTION_KEY` y `GOOGLE_GENERATIVE_AI_API_KEY`.
4. Cambiar DNS de `mcp-lms.wayool.com` al VPS solo cuando la web de producción ya escriba esos códigos en `moodle_ai`. Si el MCP nuevo sale antes, consent escribe en Neon y el canje lee otra base.
5. Dejar Express + Cloudflare Tunnel arriba hasta smoke de Clerk, dashboard, chat, MCP Cursor y consent Alexa.

## Rollback

- Restaurar el origen público anterior (Vercel Next.js + Tunnel MCP).
- No rotar `TOKEN_ENCRYPTION_KEY`.
- Neon permanece disponible hasta confirmar el corte.

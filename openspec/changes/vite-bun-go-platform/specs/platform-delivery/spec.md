## Purpose

Publica la SPA en Vercel y los dos procesos Go en la VPS con nginx, TLS y un corte controlado desde el runtime anterior.

## ADDED Requirements

### Requirement: Static web deploy on Vercel
Production web SHALL be a static SPA build on Vercel for `moodle-ai.wayool.com`. The Vercel project MUST NOT require database, encryption or Gemini secrets after the cutover.

#### Scenario: Merge to main deploys web
- **WHEN** a change to the web app is merged to `main`
- **THEN** Vercel MUST build and publish the SPA without running a Node campus API

### Requirement: Two Go processes on the VPS
Production backend SHALL run two processes from one Go module and one image: campus API and MCP/OAuth. Each process MUST have its own health check and MUST be restartable without taking down the other.

#### Scenario: API deploy does not drop MCP
- **WHEN** the campus API process is restarted
- **THEN** the MCP process MUST keep serving `/health` and authenticated MCP traffic

### Requirement: Nginx TLS for API and MCP
The VPS SHALL publish the campus API and MCP/OAuth through nginx with TLS. MCP locations MUST disable proxy buffering and use timeouts suitable for Streamable HTTP and SSE. Public MCP hostname SHALL remain `mcp-lms.wayool.com`.

#### Scenario: Public MCP health after cutover
- **WHEN** an operator requests `https://mcp-lms.wayool.com/health` after DNS points at nginx
- **THEN** the response MUST be HTTP 200 from the Go MCP process

#### Scenario: Public API health
- **WHEN** an operator requests the campus API health URL on its public host
- **THEN** the response MUST be HTTP 200 from the Go API process

### Requirement: Cutover and rollback
The migration SHALL copy existing Neon data into the shared database before production traffic switches, SHALL keep the previous MCP runtime available until public health checks pass, and SHALL document how to restore the previous origin if the cutover fails.

#### Scenario: Data copy before switch
- **WHEN** operators start the production cutover
- **THEN** users, credentials and OAuth rows MUST already exist in the shared database and decrypt with the current encryption key

#### Scenario: Failed public health after switch
- **WHEN** MCP or API health fails after the new origin is published
- **THEN** operators MUST be able to restore the previous public origin without rotating `TOKEN_ENCRYPTION_KEY`

## Purpose

Asegura arranque con entorno válido, telemetría sin secretos, límites de abuso y puertas de calidad para web Bun y backend Go.

## ADDED Requirements

### Requirement: Typed environment for web, API and MCP
The SPA SHALL validate public env at build time. The API and MCP processes SHALL validate required env at boot and MUST refuse to listen if validation fails. Public web bundles MUST NOT include database URLs, encryption keys, Gemini keys or Clerk secrets.

#### Scenario: API missing encryption key
- **WHEN** `TOKEN_ENCRYPTION_KEY` is absent at API boot
- **THEN** the process MUST exit before accepting traffic

#### Scenario: Web build without publishable Clerk key
- **WHEN** the public Clerk publishable key is missing at web build
- **THEN** the build MUST fail with an error naming that variable

### Requirement: Error reporting and secret scrubbing
Web, API and MCP SHALL report unexpected errors to Sentry in production-like environments and MUST scrub wstokens, Bearer tokens, API keys, encryption keys and database URLs.

#### Scenario: API handler throws
- **WHEN** an authenticated campus API handler throws
- **THEN** Sentry MUST receive the error without Authorization or wstoken values

### Requirement: Product analytics on the SPA
The SPA SHALL initialize privacy-preserving product analytics when a public analytics key is present, and MUST keep working if the key is absent.

#### Scenario: Analytics key missing
- **WHEN** the SPA loads without a public analytics key
- **THEN** the app MUST render normally and MUST NOT throw

### Requirement: Distributed rate limits
The system SHALL rate-limit chat, credential writes, OAuth token issuance, create-code and MCP entry. Keys MUST prefer authenticated user id or OAuth client id over a shared IP bucket. Token issuance MUST fail closed if the limiter backend is unavailable.

#### Scenario: Excess token requests
- **WHEN** a client exceeds the `/oauth/token` limit
- **THEN** the MCP process MUST respond with HTTP 429 and MUST NOT issue a token

### Requirement: Automated quality gates
Pull requests to `dev` and `main` SHALL run web lint, typecheck, unit tests and production build with Bun, plus Go tests for the backend. Playwright SHALL cover Clerk-protected dashboard access and Alexa consent smoke without requiring a live Alexa device.

#### Scenario: Pull request to main
- **WHEN** a pull request targets `main`
- **THEN** the quality workflow MUST fail if web checks, Go tests or the web build fail

#### Scenario: Unauthenticated dashboard e2e
- **WHEN** Playwright opens `/dashboard` without a session
- **THEN** the test MUST observe the sign-in protection behavior

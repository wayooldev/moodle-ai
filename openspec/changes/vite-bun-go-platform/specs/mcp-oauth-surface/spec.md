## Purpose

Mantiene el MCP público y el Authorization Server de Alexa+ con el mismo contrato externo que usan Cursor y Alexa.

## ADDED Requirements

### Requirement: MCP tools for authenticated callers
The MCP process SHALL expose `get_site_info`, `get_enrolled_courses`, `get_course_contents`, `get_user_assignments` and `get_calendar_events` over Streamable HTTP `/mcp` and legacy SSE `/sse`.

#### Scenario: Cursor calls a tool with API key
- **WHEN** a client presents a valid `X-Api-Key` and initializes `/mcp`
- **THEN** the server MUST run tools with the configured service Moodle credential

#### Scenario: Alexa calls a tool with Bearer token
- **WHEN** a client presents a valid OAuth Bearer token for a linked user
- **THEN** the server MUST run tools with that user's stored campus credential

### Requirement: MCP authentication failures
Unauthenticated MCP requests MUST return HTTP 401. Alexa-facing 401 responses MUST NOT include a `WWW-Authenticate` header.

#### Scenario: Missing MCP credentials
- **WHEN** a client calls `/mcp` with neither a valid API key nor a valid Bearer token
- **THEN** the server MUST respond with HTTP 401 and MUST NOT execute tools

### Requirement: Alexa OAuth 2.1 authorization server
The MCP process SHALL publish authorization-server and protected-resource metadata, SHALL redirect `/oauth/authorize` to the web consent page, SHALL issue tokens for `authorization_code` with PKCE S256, `refresh_token` and `client_credentials`, and SHALL keep `PUBLIC_BASE_URL` as the issuer.

#### Scenario: Alexa starts authorize
- **WHEN** Alexa requests `/oauth/authorize` with a valid client and PKCE challenge
- **THEN** the server MUST redirect the browser to the web consent route with the OAuth query params

#### Scenario: Token exchange with PKCE
- **WHEN** a client posts `/oauth/token` with a valid authorization code and matching `code_verifier`
- **THEN** the server MUST issue an access token and MUST mark the code used

#### Scenario: Invalid PKCE verifier
- **WHEN** a client posts `/oauth/token` with a code whose verifier does not match
- **THEN** the server MUST reject the exchange and MUST NOT issue an access token

### Requirement: Public health endpoint
The MCP process SHALL expose an unauthenticated health endpoint that reports service liveness without secrets.

#### Scenario: Health probe
- **WHEN** an operator or load balancer requests the MCP health URL
- **THEN** the response MUST be HTTP 200 with a non-secret status payload

## Purpose

Expone la API HTTP autenticada del campus para la SPA: credenciales, datos Moodle y creación del authorization code de Alexa.

## ADDED Requirements

### Requirement: Clerk JWT required on campus API
Campus API routes SHALL require a valid Clerk session JWT in `Authorization: Bearer`. Missing or invalid tokens MUST return HTTP 401 and MUST NOT read or write campus credentials.

#### Scenario: Missing bearer token
- **WHEN** a client calls `GET /api/moodle/status` without a Bearer token
- **THEN** the API MUST respond with HTTP 401

#### Scenario: Valid signed-in user
- **WHEN** a signed-in user calls `GET /api/moodle/status` with a valid Clerk JWT
- **THEN** the API MUST return whether campus credentials exist for that user without returning the wstoken

### Requirement: Persist and test campus credentials
The API SHALL accept Moodle URL and wstoken from the signed-in user, SHALL persist the wstoken encrypted, and SHALL test a candidate connection without storing a failed token as success.

#### Scenario: Save credentials
- **WHEN** a signed-in user posts a valid Moodle URL and wstoken to the credentials endpoint
- **THEN** the API MUST store encrypted credentials for that user and MUST confirm success without echoing the wstoken

#### Scenario: Test connection
- **WHEN** a signed-in user posts a Moodle URL and wstoken to the test endpoint
- **THEN** the API MUST report whether Moodle accepted the token and MUST NOT persist the token unless the credentials endpoint is used

### Requirement: Moodle read endpoints for the dashboard
The API SHALL provide authenticated reads for site info, enrolled courses, assignments and calendar events using the current user's stored campus credential.

#### Scenario: Load courses
- **WHEN** a connected user requests enrolled courses
- **THEN** the API MUST return the Moodle course list for that user's token or a structured error if Moodle fails

#### Scenario: User without campus credentials
- **WHEN** a signed-in user without stored credentials requests site info
- **THEN** the API MUST respond with HTTP 404 or an equivalent not-connected error and MUST NOT call Moodle with a service token

### Requirement: Alexa create-code from the SPA
The API SHALL let a signed-in user create an OAuth authorization code after consent, bound to that Clerk user, and MUST reject unauthenticated create-code calls.

#### Scenario: Authenticated consent approval
- **WHEN** a signed-in user posts valid Alexa consent parameters to the create-code endpoint
- **THEN** the API MUST return an authorization code bound to that user

### Requirement: CORS for the production SPA
The campus API SHALL allow browser calls from the production web origin and local Vite origin, including `Authorization` and `Content-Type`, and MUST reject credentialed browser calls from unknown origins.

#### Scenario: Preflight from production web
- **WHEN** the production SPA origin sends an OPTIONS preflight for an authenticated API route
- **THEN** the API MUST allow that origin and the Authorization header

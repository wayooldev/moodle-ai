## Purpose

Guarda usuarios, wstokens cifrados y artefactos OAuth en el Postgres compartido de la VPS, compatible con los secretos ya emitidos.

## ADDED Requirements

### Requirement: Shared Postgres schema
The system SHALL persist `users`, `moodle_credentials`, `oauth_clients`, `oauth_authorization_codes`, `oauth_access_tokens` and `oauth_refresh_tokens` in the dedicated application database on the shared VPS Postgres instance.

#### Scenario: New Clerk user saves campus
- **WHEN** a previously unseen Clerk user saves campus credentials
- **THEN** the store MUST create a `users` row keyed by `clerk_user_id` and a related encrypted credential row

### Requirement: AES-GCM compatibility with existing wstokens
Encryption SHALL remain AES-256-GCM with the existing key derivation (`TOKEN_ENCRYPTION_KEY` as 64 hex chars or SHA-256 of the raw string) and the existing `ciphertext||tag` plus nonce encoding so previously stored wstokens MUST decrypt after the cutover.

#### Scenario: Decrypt migrated credential
- **WHEN** the API or MCP loads a credential row migrated from the previous database with the same encryption key
- **THEN** decryption MUST return the original wstoken

#### Scenario: Tampered ciphertext
- **WHEN** ciphertext or nonce is tampered
- **THEN** decryption MUST fail and MUST NOT return partial plaintext

### Requirement: Hashed OAuth secrets
Authorization codes MAY be stored as opaque values already in the schema, but access tokens, refresh tokens and client secrets MUST be stored hashed. Lookups MUST compare hashes, never log raw tokens.

#### Scenario: Resolve Bearer token
- **WHEN** MCP receives an access token
- **THEN** the store MUST look up the token by hash and MUST treat expired or unknown hashes as unauthorized

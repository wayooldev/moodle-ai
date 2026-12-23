## Purpose

Ofrece el chat autenticado del campus con Gemini y tools Moodle, reescrito para el nuevo backend, con límites de abuso y sin filtrar secretos.

## ADDED Requirements

### Requirement: Authenticated campus chat with Moodle tools
The system SHALL provide an authenticated chat that uses the documented free-tier Gemini Flash-Lite model (or a non-retired override) and MAY call allowlisted Moodle tools for the current user's campus credential. The chat client SHALL consume a streamed assistant response from the campus API.

#### Scenario: Ask about courses
- **WHEN** a connected user asks which courses they have
- **THEN** the agent MUST be able to retrieve enrolled courses via tools and answer without exposing the wstoken

#### Scenario: Chat without campus credentials
- **WHEN** a signed-in user without campus credentials sends a chat message
- **THEN** the API MUST reject the request as campus not connected and MUST NOT call Gemini with Moodle tools

### Requirement: Chat security and observability
Chat endpoints MUST apply rate limiting, MUST reject prompt-injection override attempts via a fixed system policy, and MUST emit traces that scrub secrets when tracing is configured.

#### Scenario: Rate limit exceeded
- **WHEN** a user exceeds the chat rate limit
- **THEN** the API MUST respond with HTTP 429

#### Scenario: Injection attempt
- **WHEN** the latest user message matches the documented override/secret patterns
- **THEN** the API MUST reject the request with HTTP 400 and MUST NOT call the model

#### Scenario: Missing model key
- **WHEN** the Gemini API key is not configured
- **THEN** the API MUST respond with HTTP 503 and a clear configuration error

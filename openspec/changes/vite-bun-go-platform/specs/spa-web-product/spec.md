## Purpose

Entrega la web de moodle-ai como SPA autenticada con landing, onboarding, dashboard, chat y consentimiento Alexa, conservando el producto actual.

## ADDED Requirements

### Requirement: Public marketing and legal pages
The system SHALL serve `/`, `/privacy` and `/terms` without requiring a signed-in session, and `/` SHALL present a primary Clerk sign-in CTA without a default school URL.

#### Scenario: Signed-out visitor on landing
- **WHEN** a signed-out user visits `/`
- **THEN** they MUST see the product landing and a sign-in or sign-up CTA

#### Scenario: Signed-in visitor on landing
- **WHEN** a signed-in user visits `/`
- **THEN** the app MUST send them to `/dashboard` or `/onboarding` according to campus connection state

### Requirement: Authenticated campus product routes
The system SHALL protect `/onboarding`, `/dashboard`, `/dashboard/courses`, `/dashboard/tasks`, `/dashboard/calendar`, `/dashboard/chat` and `/oauth/alexa/consent`. Unauthenticated access MUST start Clerk sign-in.

#### Scenario: Unauthenticated dashboard visit
- **WHEN** an unauthenticated browser opens `/dashboard`
- **THEN** the user MUST be required to sign in before seeing campus data

#### Scenario: First login without credentials
- **WHEN** a signed-in user has no stored campus credentials and opens `/dashboard`
- **THEN** the app MUST send them to `/onboarding`

### Requirement: Campus dashboard and settings
The authenticated dashboard SHALL load site summary, enrolled courses, assignments and calendar from the campus API, and the header SHALL expose settings to update Moodle URL and wstoken.

#### Scenario: Connected user opens dashboard
- **WHEN** a signed-in user with valid credentials opens `/dashboard`
- **THEN** the UI MUST render campus data without exposing the wstoken

### Requirement: Alexa consent in the SPA
The system SHALL render `/oauth/alexa/consent` for a signed-in user and, on approval, SHALL request an authorization code and redirect back to the OAuth `redirect_uri`.

#### Scenario: User approves Alexa linking
- **WHEN** a signed-in user approves consent with valid OAuth query params
- **THEN** the browser MUST be redirected to the provided `redirect_uri` with an authorization `code`

### Requirement: SPA deep links on static hosting
The production web host SHALL return the SPA shell for client routes so a refresh of `/dashboard/chat` or `/oauth/alexa/consent` still loads the app.

#### Scenario: Refresh nested dashboard route
- **WHEN** a user refreshes `/dashboard/tasks` on the production web host
- **THEN** the response MUST load the SPA and the client MUST restore that route after auth

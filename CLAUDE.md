# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Garage is a car-service platform: a public catalog of auto service points with search and map, online booking, a personal garage (vehicles, maintenance, fuel, reminders), a cabinet for service owners and an admin panel. The project was previously called Pasat; that name survives in the Go module (`pasat/apps/api`), the Kotlin packages (`by.pasat.android`, while the application ID is `pl.garage.android`) and the `PASAT_TEST_DATABASE_URL` variable.

- `apps/api`: Go 1.26, Echo v4, pgx, PostgreSQL 18 + PostGIS
- `apps/web`: public site and service-owner cabinet, Next.js 16 / React 19 / Tailwind 4
- `apps/admin`: moderation panel, Next.js 16 / React 19, plain CSS in `app/globals.css`
- `apps/android`: Kotlin, Jetpack Compose, Retrofit

## Commands

From the repository root:

```bash
make up              # create .env from .env.example if missing, build and run the whole stack
make down
make logs
make check           # compose config, API vet/test/build, lint + build for web and admin
make check-android   # unit tests, lint and debug assembly
docker compose watch web   # sync web sources into the dev container
```

Default host ports: web 3000, admin 3001, API 18080 (8080 in the container), PostgreSQL 5432.

`make import-catalog` and `make check-importer` reference `tools/importer`, which is not present in this checkout.

API (from `apps/api`):

```bash
go test ./...
go test ./internal/bookings -run TestLocalBookingHTTPScenarios -v    # single test
PASAT_TEST_DATABASE_URL=postgres://... go test ./...                 # include integration tests
```

`*_integration_test.go` tests are silently skipped without `PASAT_TEST_DATABASE_URL`, so a green `make check` does not cover them. They need a database with all migrations applied, and the HTTP scenarios commit rows to it, so use a disposable one.

Web and admin (from the app directory): `npm run dev`, `npm run lint`, `npm run build`; admin also has `npm run typecheck`. Neither has a test suite.

Android (from `apps/android`):

```bash
./gradlew testDebugUnitTest --tests "by.pasat.android.feature.catalog.CatalogViewModelTest"
./gradlew assembleDebug -PGARAGE_API_BASE_URL=http://192.168.0.10:18080/   # must end with /
```

The debug build defaults to `http://10.0.2.2:18080/`, the host as seen from the emulator.

Grant the admin role in a running stack (sign in with the OTP from `OTP_TEST_CODE`):

```bash
docker compose exec api bootstrap-admin -config /etc/garage/config.yaml -phone +48501002003
```

## Configuration

- API: non-secret settings live in `apps/api/config.yaml` (unknown keys are rejected); secrets come from the environment. The binary does not load `.env` files itself. With `environment: production`, `OTP_TEST_CODE` must be unset and the development `AUTH_TOKEN_SECRET` is refused.
- Web and admin: non-secret settings live in `config/app.ts`. The API URL there is chosen by `NODE_ENV`: `http://api:8080` in production, `http://localhost:18080` otherwise. Running the API directly on the host listens on 8080, so it does not match the development URL by default.
- Regional settings (currency, time zone, language, phone prefix) are duplicated in `apps/api/config.yaml`, `apps/web/config/app.ts`, `apps/admin/config/app.ts` and `apps/android/regional.properties`. Change them together.

## API architecture

`internal/httpserver/server.go` is the composition root: it builds every domain handler with the shared pgx pool and calls its `Register` with the routes. Domain packages under `internal/` are split into handler (HTTP, input validation), service (transactions, rules) and store (raw SQL; there is no ORM or code generation).

- Errors: return `echo.NewHTTPError` with a client-safe message, or a wrapped error for a 500. `httpserver/errors.go` renders both into `{"error": {code, message, request_id}}`. `bookings` uses its own application errors, converted with `asHTTPError`.
- Request bodies: decode with `request.JSON`, which rejects unknown fields and bodies over 16 KiB. Adding a field to a client therefore requires adding it to the API input first.
- Auth: phone OTP, then an access token plus a rotating refresh token. `RequireAuth` reloads session, user status and roles from the database on each request; `RequireRoles` guards `/api/v1/admin/*`. Access to `/api/v1/service/*` depends on membership of the specific service point, not only on role.
- Search: `internal/search` holds the query, cursor and ranking types; `internal/search/postgres` builds the SQL (full-text rank with weights from `config.yaml`, plus PostGIS distance).
- Tags: specializations ("works") and vehicle makes share the `tags` table, distinguished by `kind`. A service offer links to a work through `services.work_tag_id`.

Booking is at a "local skeleton" stage:

- Creating and deciding bookings and requests, and everything under `/api/v1/local/*`, is unauthenticated. Only the `/api/v1/my/*` lists require auth.
- Reading slots is not read-only: `ensureLocalBookingPoint` lazily creates the default service, resource, schedule and slots for the point.
- Overlaps are prevented in the database. Triggers mirror bookings and confirmed requests into `booking_resource_intervals`, which has an exclusion constraint.
- Tag moderation filtering is disabled in catalog and search for the same reason (see the `TODO: Restore moderation filtering` comments).

Migrations are golang-migrate `up`/`down` pairs in `apps/api/migrations`, applied by the `migrate` service before the API starts. Several of them have dedicated integration tests that read the SQL files.

## Web and admin architecture

The browser never calls the Go API directly. Route handlers in `app/api/**` act as a backend-for-frontend, and tokens are kept in httpOnly cookies.

- `lib/protected-api.ts`: `fetchWithSession` attaches the access token and refreshes once on a 401; `protectedResponse` writes the rotated cookies back. Use the pair for any authenticated proxy route.
- `lib/public-api.ts` (web): `proxyPublicApi` for unauthenticated endpoints. It does not forward `Authorization` or `Idempotency-Key`.
- `proxy.ts` (the Next.js 16 name for middleware) refreshes the session before server components render, because they cannot set cookies. Its `matcher` lists specific paths, so a new server-rendered page that needs a session must be added there.
- In web, `/api/service/[...path]` and `/api/garage/[...path]` are catch-all proxies, so new API endpoints under those prefixes need no new route file. They export only specific HTTP methods.

Web and admin share no package. Session code, `service-point-image.ts` and similar helpers are separate copies in each app.

## Android architecture

`AppContainer` is manual dependency injection (no Hilt or Koin). Features live in `feature/{auth,catalog,garage}` with their own Retrofit API, repository, view model and Compose screens, wired together in `navigation/PasatNavigation.kt`. `core/network` adds the bearer token and refreshes it through an OkHttp `Authenticator`; tokens are stored by `EncryptedTokenStore`. The app talks to the Go API directly, not through the Next.js routes.

## Conventions

- User-facing text in web, admin, Android and seeded data is in Russian, while regional settings target Poland. API error messages and code comments in Go are in English.

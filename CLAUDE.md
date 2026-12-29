# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Garage is a car-service platform: a public catalog of auto service points with search and map, online booking, a personal garage (vehicles, maintenance, fuel, reminders), a cabinet for service owners and an admin panel. The project was previously called Pasat; that name survives in the Go module (`pasat/apps/api`), the Kotlin packages (`by.pasat.android`, while the application ID is `pl.garage.android`) and the `PASAT_TEST_DATABASE_URL` variable.

- `apps/api`: Go 1.26, Echo v4, pgx, PostgreSQL 18 + PostGIS
- `apps/web`: public site and service-owner cabinet, Next.js 16 / React 19 / Tailwind 4
- `apps/admin`: moderation panel, Next.js 16 / React 19 / Tailwind 4
- `apps/android`: Kotlin, Jetpack Compose, Retrofit

## Commands

From the repository root:

```bash
make up              # create .env from .env.example if missing, build and run the whole stack
make down
make logs
make seed           # demo services, accounts, garage and bookings; needs a database created from the current migrations
make seed-catalog   # optional, after make seed: about 230 more services covering every work, make and district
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
PASAT_TEST_DATABASE_URL=postgres://... go test -p 1 ./...           # include integration tests; packages in parallel deadlock on DDL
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

- API: non-secret settings live in `apps/api/config.yaml` (unknown keys are rejected). An optional sibling `config.local.yaml` overrides any of those settings and is ignored by Git; use `config.local.yaml.example` as a starting point. The Docker build includes the local file when present. Secrets come from the environment. The binary does not load `.env` files itself. With `environment: production`, `OTP_TEST_CODE` must be unset and the development `AUTH_TOKEN_SECRET` is refused. Production also needs `PROXY_SHARED_SECRET` (shared with web and admin, which pass the client address for OTP limits) and `SMS_GATEWAY_URL`.
- Web and admin: non-secret defaults live in `config/app.ts`. Optional public overrides for the name, domain, regional formats, phone mask and web map defaults live in `config/app.local.json`, which is ignored by Git; copy `app.local.example.json` and rebuild after changes. The API URL comes from `API_INTERNAL_URL` (set for the web dev container in `compose.override.yaml`), otherwise from `NODE_ENV`: `http://api:8080` in production, `http://localhost:18080` in development. Running the API directly on the host listens on 8080, so it does not match the development URL by default.
- Regional defaults (currency, time zone, language, phone prefix) are duplicated in `apps/api/config.yaml`, `apps/web/config/app.ts`, `apps/admin/config/app.ts` and `apps/android/regional.properties`. Change them together; each local config overrides only its own application.

## API architecture

`internal/httpserver/server.go` is the composition root: it builds every domain handler with the shared pgx pool and calls its `Register` with the routes. Domain packages under `internal/` are split into handler (HTTP, input validation), service (transactions, rules) and store (raw SQL; there is no ORM or code generation).

- Errors: return `echo.NewHTTPError` with a client-safe message, or a wrapped error for a 500. `httpserver/errors.go` renders both into `{"error": {code, message, request_id}}`. `bookings` uses its own application errors, converted with `asHTTPError`.
- Request bodies: decode with `request.JSON`, which rejects unknown fields and bodies over 16 KiB. Adding a field to a client therefore requires adding it to the API input first.
- Auth: phone OTP, then an access token plus a rotating refresh token. `RequireAuth` reloads session, user status and roles from the database on each request; `RequireRoles` guards `/api/v1/admin/*`. Access to `/api/v1/service/*` depends on membership of the specific service point, not only on role.
- Search: `internal/search` holds the query, cursor and ranking types; `internal/search/postgres` builds the SQL (weights come from `config.yaml`). The score has two layers: relevance, rounded to whole points (`query.go`), and quality signals such as distance or verification, which together stay below one point and only order equally relevant services. To prefer services for a new reason, add a signal to `qualitySignals` in `postgres/quality.go`, its weight to `search.QualityWeights` (with `Total`) and `config.SearchQuality`, and a case in `layers_integration_test.go`; leave the relevance alone. Symptom rules are in `symptoms.go`; free time comes from `bookings` through `WithFreeTime`, wired in `server.go`. The catalog also filters by `area` (map viewport), `free_on` (day with free time), `bookable` and `ids`, and `sort` replaces the ranking order. A make hides garages that do not list it, but not washes, tyre shops, inspections and detailing without listed makes once a category or a work is chosen (`forMake`). In web, `features/catalog/choices.ts` decides which earlier choices a new one replaces.
- Tags: specializations ("works") and vehicle makes share the `tags` table, distinguished by `kind`. A service offer links to a work through `services.work_tag_id`.

Booking:

- Everything except reading free time requires auth. Drivers act on their own records under `/api/v1/my/*`; the service side is `/api/v1/service/points/:point_id/{bookings,booking-requests,booking-schedule}` and checks the membership role of that point. Someone without access gets 404.
- Free time is computed on read from the booking hours saved by the service minus booked intervals. Without saved hours, or with `auto_service_points.time_booking_enabled` off, there is no free time. Public GETs must not write.
- Day booking is separate: `day_booking_settings` holds the cars per weekday and the drop-off window, and each booked day takes a numbered row in `booking_day_places`, whose unique constraint prevents overfilling. Create and move accept either `date` or `starts_at`.
- Overlaps are prevented in the database by the exclusion constraint on `booking_resource_intervals`. Go writes these rows: call `bookings.SyncBookedInterval` in the same transaction whenever the status, time, days or resource of a booking or request changes; it keeps the day places too.
- The service adds visits itself with `POST …/points/:point_id/bookings` (`point_visits.go`). Such a booking has no `client_id`, and an empty `customer_name` means time kept by the service. Code that reads bookings must handle both; no outbox event is written without a client.
- One car at a time is one "post" (`booking_resources`). `posts` in the booking schedule sets their number, and all posts share the same hours.
- Tag moderation filtering is disabled in catalog and search (see the `TODO: Restore moderation filtering` comments).

Work reports: `internal/workreports` covers the service side (`/api/v1/service/points/:point_id/work-reports`) and the driver side (`/api/v1/my/work-reports`). Sending completes the visit and writes `report.ready`; accepting records the work in the garage in one transaction and moves reminders, and repeated acceptance updates the same entry. The mock recogniser runs only in development and test. A sent report can be shared by a link (`shares.go`): the token travels in the `Work-Report-Token` header, only its hash is stored, and the public answer has no name, phone, plate or photos.

Notifications: domain code writes `outbox_events` in the transaction of the change; a worker inside the API process delivers them (in-app, SMS, Telegram) at least once. A driver may connect a personal chat (`personal_telegram_connections`), which replaces SMS; maintenance reminders go only to Telegram and the site. Service chats are separate (`telegram_connections`).

Migrations are golang-migrate `up`/`down` pairs in `apps/api/migrations`, applied by the `migrate` service before the API starts. Several of them have dedicated integration tests that read the SQL files.

## Web and admin architecture

The browser never calls the Go API directly. Route handlers in `app/api/**` act as a backend-for-frontend, and tokens are kept in httpOnly cookies.

- `lib/protected-api.ts`: `fetchWithSession` attaches the access token and refreshes once on a 401; `protectedResponse` writes the rotated cookies back. Use the pair for any authenticated proxy route.
- `lib/public-api.ts` (web): `proxyPublicApi` for unauthenticated endpoints. It does not forward `Authorization` or `Idempotency-Key`.
- `proxy.ts` (the Next.js 16 name for middleware) refreshes an expired session before pages render, because server components cannot set cookies. It runs for all pages except prefetches; route handlers refresh through `fetchWithSession`.
- `lib/session-refresh.ts`: the API accepts each refresh token once, so parallel requests share one exchange, kept in process memory for 10 seconds. This does not work across several replicas.
- `lib/api-client.ts`: browser-side `apiRequest` for `/api/*`. API messages are in English, so it shows Russian texts by status; pass `messages` for context-specific ones.
- In web, `/api/service/[...path]` and `/api/garage/[...path]` are catch-all proxies, so new API endpoints under those prefixes need no new route file. They export only specific HTTP methods.

Web screens live in `features/{catalog,service,booking,my-bookings,service-bookings,cabinet,favorites,garage,notifications,reports}`; `app/` holds routes and the site shell. Client data in web goes through TanStack Query with implicit refetching disabled. Admin renders data on the server and does not use it.

UI primitives (Radix, cva, lucide icons) are in `components/ui`, theme tokens in `app/globals.css`. Web and admin share no package: `components/ui` and `lib/{cn,api-client,safe-next,session-refresh}.ts` are copies, so apply changes to both.

## Android architecture

`AppContainer` is manual dependency injection (no Hilt or Koin). Features live in `feature/{auth,catalog,garage}` with their own Retrofit API, repository, view model and Compose screens, wired together in `navigation/PasatNavigation.kt`. `core/network` adds the bearer token and refreshes it through an OkHttp `Authenticator`; tokens are stored by `EncryptedTokenStore`. The app talks to the Go API directly, not through the Next.js routes.

## Conventions

- Validation and business logic live in Go and run before the write. Migrations contain tables, constraints (`CHECK`, `UNIQUE`, foreign keys, `EXCLUDE`) and indexes, but no functions or triggers.
- Until the first production release migrations contain no `ALTER`: edit the `CREATE TABLE` in place and recreate the database.
- In web and admin, import through the `@/` alias (the app root). ESLint rejects `../` imports; `./` is fine.
- User-facing text in web, admin, Android and seeded data is in Russian, while regional settings target Poland. API error messages and code comments in Go are in English.

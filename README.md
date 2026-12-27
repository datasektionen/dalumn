# dAlumn

dAlumn is a single Go application for browsing alumni mailing lists, managing memberships and private-list requests, administering members, and exporting recipient addresses. It renders HTML and serves its HTTP routes from the same process.

## Local development

Requirements: Go 1.27+ and Docker Compose. Start the app, PostgreSQL, and the local OIDC provider with:

```sh
docker compose up --build
```

Open `http://localhost:3000`. Sign in with one of the Nyckeln test users: `turetek`, `diadat`, `marmed`, or `doufis`, or choose email sign-in for alumni without SSO. Email links are single-use and expire after 15 minutes; in development, the link is printed to the app log because the local Spam adapter does not deliver email. The local Hive, SSO-profile, and Spam adapters run in-process with deterministic development data.

To use the real Hive instead of the Hive mock, copy `.env.example` to `.env` and set `HIVE_API_TOKEN` to an API token for the Hive `dalumn` system (Compose reads `.env` automatically). SSO and Spam remain mocked. Only groups tagged in Hive with `email-list-public` or `email-list-private` show up.

The token needs these Hive permissions:

| Permission                             | Purpose                                                                  |
| -------------------------------------- | ------------------------------------------------------------------------ |
| `$hive:api-list-tagged`                | Discover lists, user memberships, and external emails                    |
| `$hive:manage-members:@dalumn.internal` | Read members and managers, add members, and remove members of list groups |
| `$hive:assign-tags:dalumn`             | Add and remove plain email members (`#dalumn:external-email-user`)        |

The `manage-members` scope is the Hive group domain of the lists. `assign-tags` is scoped by system ID (`dalumn`), not by group domain. If discovery works but the app reports “Unable to load list members”, the token is missing `manage-members` for the list domain. To manage a list in dAlumn, your signed-in username must be a Hive manager of that group.

Hive limits membership length unless the group is tagged with `$hive:appointment-bounds-exemption`. Every list must have that tag; without it, joining fails. Compose applies pending PostgreSQL schema migrations before starting the app.

Run the opt-in live Hive read checks for the `dalumn.internal/public` and `dalumn.internal/private` test groups with:

```sh
docker-compose run --rm --build --no-deps -e HIVE_LIVE_TEST=1 app go test ./internal/integrations -run '^TestHiveLiveListReads$' -v
```

The check uses the `HIVE_API_TOKEN` already configured in Compose and performs read-only requests for list discovery, members, managers, and external emails. It is skipped in normal `go test ./...` runs.

When running the app directly, apply the schema after PostgreSQL is available and before starting the server:

```sh
go run ./cmd/migrate up
go run .
```

Roll back the latest schema migration with `go run ./cmd/migrate down`. Running `up` applies all pending numbered migrations.

Run the Go checks with:

```sh
go test ./...
go vet ./...
```

## Configuration

| Variable             | Local default                                                          | Purpose                                                                                                 |
| -------------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `APP_ENV`            | `development`                                                          | Selects local mock adapters (Hive is live if `HIVE_API_TOKEN` is set); other values use HTTP clients    |
| `SERVER_PORT`        | `3000`                                                                 | HTTP listen port                                                                                        |
| `SERVER_URL`         | `http://localhost:3000`                                                | Public app URL used in email sign-in links                                                              |
| `DATABASE_URL`       | `postgresql://postgres:postgres@localhost:5432/dalumn?sslmode=disable` | PostgreSQL connection                                                                                   |
| `OIDC_PROVIDER`      | `http://localhost:7003`                                                | OIDC discovery endpoint                                                                                 |
| `OIDC_CLIENT_ID`     | `client-id`                                                            | OIDC client ID                                                                                          |
| `OIDC_CLIENT_SECRET` | `client-secret`                                                        | OIDC client secret; required outside development                                                        |
| `OIDC_REDIRECT_URL`  | `http://localhost:3000/auth/callback`                                  | OIDC callback URL                                                                                       |
| `APP_SECRET_KEY`     | local-only development key                                             | GO-auth-yourself session signing key; required outside development (use a random value of at least 32 bytes) |
| `HIVE_BASE_URL`      | `https://hive.datasektionen.se/api/v1`                                 | Hive v1 API base URL                                                                                    |
| `HIVE_API_TOKEN`     | empty                                                                  | Hive API token (Bearer); required outside development, enables live Hive in development when set       |
| `SSO_BASE_URL`       | `http://localhost:8092`                                                | SSO internal API base URL (`/api/users`) outside development; `http://sso.nomad.dsekt.internal` in prod |
| `SPAM_BASE_URL`      | `http://localhost:8093`                                                | Spam base URL outside development (`/api/legacy/sendmail` is appended)                                  |
| `SPAM_API_KEY`       | empty                                                                  | Spam API key; required outside development                                                              |

The Hive client in `internal/integrations/http.go` follows Hive's v1 API: managers come from `/members/details`, members are removed by direct membership ID, and external emails are `external-email-user` tag contents. The SSO and Spam payloads are still provisional contracts; confirm them against the live systems before production use.

## Routes

The approved routes are implemented in `internal/web/server.go`. GET pages render HTML; mutation routes accept JSON and form-encoded requests. API errors use `{ "error": { "code": "...", "message": "...", "details": null } }`. Health is reported at `GET /health`.

Hive is authoritative for membership and per-list manager access. Private join requests and the notification outbox are persisted in PostgreSQL. Recipient addresses are resolved at request time, deduplicated case-insensitively, and never written to export files.

### System-admin member directory

`GET /members` lists current members across public and private mailing lists. Access requires the unscoped `admin` permission on dAlumn's system in Hive (in Compose, `turetek` has it). Hive list-manager status does not grant system-admin access, and email sign-ins never qualify. Permissions are read at SSO login, so a user must sign in again after the permission changes. The Members navigation link is only shown to system admins.

The directory combines memberships by case-insensitive email address, falling back to SSO username when no email is available. It includes actual members, not non-member list managers. When an email has multiple identity types, SSO takes precedence over Magic link, then Email. Each row retains all mailing lists and concatenates their current motivations, prefixed with the list name.

One search field matches name, email, or motivation case-insensitively. Results update automatically 300 ms after typing stops; mailing-list and user-type changes apply immediately. Controls retain focus while the results and export link update without reloading the page. Pressing Enter also applies the filters, including when JavaScript is disabled. `GET /members.csv` accepts the same `q`, `list` (`domain/id`), and `type` (`sso`, `magic-link`, or `email`) parameters. Export CSV downloads exactly the currently filtered users, including all their memberships and motivations. CSV cells are protected against spreadsheet formula injection. Neither directory nor export responses are cacheable.

Column headers toggle ascending and descending sorting without reloading the page. The selected `sort` (`name`, `email`, `type`, `lists`, or `motivations`) and `direction` (`asc` or `desc`) persist through live filtering and apply to CSV exports. The default order is name ascending; multi-valued columns sort alphabetically by their displayed concatenated text.

## Database contract for migrations

Schema migrations live in `migrations/` and are applied by `go run ./cmd/migrate up`. `internal/database/requests.go` expects:

- `join_requests`: request ID, username, group domain/ID, motivation, status, created/updated/decision/cancellation timestamps, deciding actor, and denial reason. Enforce `status IN ('pending','approved','denied','canceled')`, denial-reason consistency, and a partial unique index on `(username, group_domain, group_id) WHERE status = 'pending'`.
- `notification_outbox`: unique request ID, recipient, subject, body, attempts, next-attempt timestamp, sent timestamp, and last error.

Request decisions update only pending rows inside a transaction and insert the notification into the outbox in that transaction. Hive membership is confirmed before approval is stored; if PostgreSQL fails after Hive succeeds, a repeated approval checks current Hive membership before attempting the add again.

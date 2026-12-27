# SimpleBank (local edition)

A banking backend in Go with a web frontend. It runs entirely on your machine: PostgreSQL and Redis in Docker, the Go app on your host. No cloud account is needed.

## Features

- Sign up, sign in, profile update
- Mandatory email verification (link valid 15 minutes, single use, only the latest works)
- A new email replaces the old one only after it is verified
- Accounts in USD, EUR, CAD and transfers inside one DB transaction
- Roles: `depositor` (default) and `banker` (list accounts, deposit, withdraw)
- REST, gRPC, Swagger, CORS, graceful shutdown

## Prerequisites

- Docker with Compose
- Go 1.26.8
- `make`
- [golang-migrate](https://github.com/golang-migrate/migrate)
- For development only: [sqlc](https://sqlc.dev), [mockgen](https://github.com/uber-go/mock), `protoc` with Go and gateway plugins, `statik`
- Optional: TablePlus, Postman, Evans

## Quick start

```bash
git clone -b local https://github.com/vaibhav4280/simplebank
cd simplebank
cp app.env.example app.env      # then fill in the email settings
docker compose up -d            # PostgreSQL + Redis
make migrateup                  # create the tables
make server                     # start the app
```

| What | Where |
|---|---|
| Web app | http://localhost:8080/app/ |
| Swagger | http://localhost:8080/swagger/ |
| gRPC | `localhost:9090` |
| PostgreSQL | `localhost:5433`, user `root`, password `secret`, database `simple_bank` |
| Redis | `localhost:6379` |

These credentials are for local use only.

## Email setup

Verification mail is sent through Gmail. Set `EMAIL_SENDER_ADDRESS` to your Gmail and `EMAIL_SENDER_PASSWORD` to an [App Password](https://support.google.com/accounts/answer/185833).

Without it, you can verify a test user by hand:

```sql
UPDATE users SET is_email_verified = true WHERE username = '<username>';
```

## Make a banker

```sql
UPDATE users SET role = 'banker' WHERE username = '<username>';
```

Then sign in with **Sign in as banker** ticked.

Open a SQL shell with:

```bash
docker compose exec postgres psql -U root -d simple_bank
```

## Configuration (`app.env`)

| Key | Meaning |
|---|---|
| `ENVIRONMENT` | `development` gives readable logs |
| `DB_SOURCE` | PostgreSQL connection string |
| `HTTP_SERVER_ADDRESS` | REST and frontend, `0.0.0.0:8080` |
| `GRPC_SERVER_ADDRESS` | gRPC, `0.0.0.0:9090` |
| `TOKEN_SYMMETRIC_KEY` | exactly 32 characters |
| `ACCESS_TOKEN_DURATION`, `REFRESH_TOKEN_DURATION` | token lifetimes |
| `REDIS_ADDRESS`, `REDIS_TLS` | `localhost:6379`, `false` |
| `EMAIL_SENDER_*` | Gmail sender |
| `FRONTEND_URL` | base of the link in emails |
| `ALLOWED_ORIGINS` | comma-separated CORS origins |

Never commit `app.env`.

## How it works

One Go process runs three things: an HTTP server, a gRPC server and a background worker.

- `/v1/*` is the gRPC gateway (users and email)
- `/bank/*` is Gin (accounts, transfers, banker)
- Signup queues an email task in Redis, and the worker sends it
- Every deposit, withdrawal and transfer writes rows in `entries`
- Transfers update accounts in ID order, which prevents deadlocks

## CORS

**Intuition:** a browser blocks a page from reading another origin's API unless that API allows it. An origin is scheme + host + port.

**Here:** `rs/cors` wraps the whole HTTP mux, so it covers `/v1`, `/bank`, `/app` and `/swagger`.

| Setting | Value |
|---|---|
| Origins | `ALLOWED_ORIGINS` |
| Methods | GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS |
| Headers | `Content-Type`, `Authorization` |
| Credentials | allowed |

The bundled frontend is served by the same server, so it is same-origin and needs no CORS. It matters when a frontend runs elsewhere, for example `http://localhost:3000`: add that origin and restart.

Always set `ALLOWED_ORIGINS`. An empty list makes this library allow **every** origin.

CORS is enforced by browsers only. Postman and curl ignore it, so it does not replace authentication.

## Graceful shutdown

**Intuition:** stop taking new work, finish the work in hand, then exit.

**How:**

1. `signal.NotifyContext` cancels a shared context on `Ctrl+C` (SIGINT) or SIGTERM.
2. An `errgroup` holds the servers, and each has a goroutine waiting on that context.
3. On cancel:
   - HTTP: `Shutdown` closes the listener and waits for active requests
   - gRPC: `GracefulStop` rejects new calls and waits for running ones
   - Worker: `Shutdown` stops pulling tasks and waits for active ones. Unfinished tasks go back to the queue.
4. `main` waits for the group, then the deferred DB pool close runs.

Press `Ctrl+C` in the server terminal to see the shutdown logs. The HTTP shutdown has no timeout, so one stuck request can delay the exit.

## API

Protected routes need `Authorization: Bearer <access_token>`. Amounts are in cents.

| Method | Path | Access |
|---|---|---|
| POST | `/v1/create_user` | public |
| POST | `/v1/login_user` | verified users |
| PATCH | `/v1/update_user` | self or banker |
| GET | `/v1/verify_email` | link from mail |
| POST | `/bank/tokens/renew_access` | refresh token |
| POST, GET | `/bank/accounts` | signed in |
| GET | `/bank/accounts/:id` | owner |
| POST | `/bank/transfers` | owner of source |
| GET | `/bank/banker/check` | banker |
| GET | `/bank/banker/accounts` | banker |
| POST | `/bank/banker/accounts/:id/deposit` | banker |
| POST | `/bank/banker/accounts/:id/withdraw` | banker |

gRPC: `CreateUser`, `LoginUser`, `UpdateUser`, `VerifyEmail` (try with `make evans`).

## Commands

| Command | Does |
|---|---|
| `docker compose up -d` / `down` | start / stop containers, data kept |
| `docker compose down -v` | stop and **delete the database** |
| `make migrateup` / `migratedown1` | apply all / revert one migration |
| `make new_migration name=x` | new migration files |
| `make sqlc && make mock` | regenerate code after editing SQL |
| `make proto` | regenerate gRPC and Swagger |
| `make test` | run tests (database must be up and migrated) |

## Troubleshooting

| Symptom | Fix |
|---|---|
| Port already in use | stop the other container or local PostgreSQL/Redis |
| `password authentication failed` | old volume with another password: `docker compose down -v` |
| `relation "users" does not exist` | `make migrateup` |
| `cannot load config` | create `app.env` |
| No email | check the App Password and server logs |
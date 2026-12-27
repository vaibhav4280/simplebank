# SimpleBank

A banking backend in Go with a small web frontend, built to learn backend engineering and AWS deployment.

## Contents

1. [Features](#features)
2. [How it works](#how-it-works)
3. [Tech stack](#tech-stack)
4. [Project layout](#project-layout)
5. [Local setup](#local-setup)
6. [Configuration](#configuration)
7. [API reference](#api-reference)
8. [AWS setup](#aws-setup)
9. [CI/CD and releasing](#cicd-and-releasing)
10. [Verify a deployment](#verify-a-deployment)
11. [Tools](#tools)
12. [Troubleshooting](#troubleshooting)
13. [Cost and teardown](#cost-and-teardown)
14. [Known limitations](#known-limitations)

## Features

- Sign up, sign in, profile update
- Mandatory email verification (link valid 15 minutes, single use, only the latest works)
- A new email replaces the old one only after it is verified
- Accounts in USD, EUR, CAD (one per currency per user)
- Transfers with balance and currency checks, inside one DB transaction
- Two roles: `depositor` (default) and `banker`
- Banker console: list all accounts, deposit, withdraw
- REST, gRPC and Swagger

## How it works

- **One binary, three jobs:** HTTP server (`:8080`), gRPC server (`:9090`) and a background worker.
- **Two HTTP styles on one port:** `/v1/*` is the gRPC gateway (users, email). `/bank/*` is Gin (accounts, transfers, banker).
- **Email is asynchronous:** signup writes the user and queues a task in Redis. The worker sends the mail, so the request never waits on SMTP.
- **Ledger:** every balance change writes a row in `entries` in the same transaction.
- **No deadlocks in transfers:** rows are always updated in account ID order, so a wait cycle cannot form.
- **Auth:** PASETO access and refresh tokens. Refresh sessions are stored in the DB.
- **Migrations:** run automatically when the container starts (`start.sh`).

## Tech stack

| Area | Used |
|---|---|
| Language | Go 1.26.8 |
| API | Gin, gRPC, grpc-gateway |
| Database | PostgreSQL 14 (local), Amazon RDS (production) |
| DB code | sqlc, golang-migrate, pgx |
| Queue | asynq on Redis (local), ElastiCache (production) |
| Deploy | Docker, ECR, EKS, ALB, Secrets Manager, GitHub Actions |

## Project layout

| Path | Contents |
|---|---|
| `api/` | Gin handlers |
| `gapi/` | gRPC handlers |
| `db/migration/`, `db/query/`, `db/sqlc/` | Schema, SQL, generated Go |
| `db/mock/`, `worker/mock/` | Generated mocks |
| `worker/`, `mail/` | Background tasks, Gmail sender |
| `proto/`, `pb/` | Protobuf definitions, generated code |
| `frontend/` | Static web app, served at `/app/` |
| `doc/` | DBML, schema, Swagger |
| `eks/` | Kubernetes manifests |
| `.github/workflows/` | Test and deploy pipelines |

## Local setup

### Prerequisites

Go 1.26.8, Docker, `make`, [golang-migrate](https://github.com/golang-migrate/migrate), [sqlc](https://sqlc.dev), [mockgen](https://github.com/uber-go/mock), and a Gmail account with an **App Password**.

Only when editing `.proto` files: `protoc`, its Go and gateway plugins, `statik`.

### Steps

1. Create `app.env` in the project root (see [Configuration](#configuration)). Never commit it.
2. Start the containers:

```bash
docker network create bank-network
make postgres
make redis
make createdb
make migrateup
```

3. Run:

```bash
make server
```

4. Open `http://localhost:8080/app/` (Swagger: `http://localhost:8080/swagger/`).

The Makefile publishes Postgres on host port **5433**. Its `DB_URL` and password must match your `app.env`.

### Make your first banker

Register, verify the email, then run:

```sql
UPDATE users SET role = 'banker' WHERE username = '<username>';
```

Sign in with **Sign in as banker** ticked. A normal sign in always shows the normal dashboard.

## Configuration

| Key | Local value | Production value |
|---|---|---|
| `ENVIRONMENT` | `development` | `production` |
| `DB_SOURCE` | `postgresql://root:<pwd>@localhost:5433/simple_bank?sslmode=disable` | `postgresql://<user>:<pwd>@<rds-endpoint>:5432/simple_bank?sslmode=require` |
| `HTTP_SERVER_ADDRESS` | `0.0.0.0:8080` | same |
| `GRPC_SERVER_ADDRESS` | `0.0.0.0:9090` | same |
| `TOKEN_SYMMETRIC_KEY` | exactly 32 characters | a different random 32 characters |
| `ACCESS_TOKEN_DURATION` | `15m` | `15m` |
| `REFRESH_TOKEN_DURATION` | `24h` | `24h` |
| `REDIS_ADDRESS` | `localhost:6379` | `<elasticache-endpoint>:6379` |
| `REDIS_TLS` | `false` | `true` (TLS **and** cluster mode, e.g. ElastiCache Serverless) |
| `EMAIL_SENDER_NAME` | `Simple Bank` | same |
| `EMAIL_SENDER_ADDRESS` | your Gmail | same |
| `EMAIL_SENDER_PASSWORD` | Gmail App Password | same |
| `FRONTEND_URL` | `http://localhost:8080/app` | `http://<alb-dns>/app` |
| `ALLOWED_ORIGINS` | `http://localhost:8080` | `http://<alb-dns>` |

URL-encode special characters in the DB password (`@` becomes `%40`).

## API reference

Protected routes need the header `Authorization: Bearer <access_token>`.

| Method | Path | Access |
|---|---|---|
| POST | `/v1/create_user` | public |
| POST | `/v1/login_user` | public, verified email only |
| PATCH | `/v1/update_user` | self, or banker |
| GET | `/v1/verify_email?email_id=&secret_code=` | link from mail |
| POST | `/bank/tokens/renew_access` | refresh token |
| POST, GET | `/bank/accounts` | signed in (`?page_id=1&page_size=5`) |
| GET | `/bank/accounts/:id` | owner |
| POST | `/bank/transfers` | owner of source account |
| GET | `/bank/banker/check` | banker |
| GET | `/bank/banker/accounts?after_id=0&limit=10` | banker |
| POST | `/bank/banker/accounts/:id/deposit` | banker |
| POST | `/bank/banker/accounts/:id/withdraw` | banker |

Amounts are integers in cents (`1050` means 10.50).

```json
POST /v1/create_user
{"username":"john_1","full_name":"John Doe","email":"john@gmail.com","password":"secret123"}

POST /bank/accounts
{"owner":"john_1","currency":"USD"}

POST /bank/transfers
{"from_account_id":1,"to_account_id":2,"amount":500,"currency":"USD"}

POST /bank/banker/accounts/1/deposit
{"amount":10000}
```

gRPC methods: `CreateUser`, `LoginUser`, `UpdateUser`, `VerifyEmail`.

## AWS setup

Region used: `ap-south-1`. Replace `<ACCOUNT_ID>` with your own.

> **This is not a zero-cost setup.** New AWS accounts get credits, not unlimited free usage. EKS charges per cluster hour, and Auto Mode nodes, the load balancer, RDS and ElastiCache also consume credits. Some services may be limited on the Free plan. Create a **budget alert** first and follow [teardown](#cost-and-teardown).

Create the resources in this order.

### 1. IAM user for CI

Create user `github-ci` with an access key. It needs:

- Push to ECR (`AmazonEC2ContainerRegistryPowerUser`)
- `secretsmanager:GetSecretValue` on the `simple_bank` secret
- `eks:DescribeCluster` on the cluster

Never use root access keys.

### 2. ECR

```bash
aws ecr create-repository --repository-name simplebank --region ap-south-1
```

Update the image URL in `eks/deployment.yaml` with your account ID.

### 3. RDS (PostgreSQL)

- PostgreSQL, `db.t4g.micro` or `db.t3.micro`, Single-AZ
- Initial database name: `simple_bank`
- Same VPC as EKS
- Enable public access only if you want TablePlus from your laptop

### 4. ElastiCache (Redis-compatible)

- Same VPC, in-transit encryption **on**
- Use a cluster-mode endpoint (the app uses a cluster client when `REDIS_TLS=true`)

### 5. EKS

- Create cluster `simple-bank` with **Auto Mode** (the ingress class uses `eks.amazonaws.com/alb`). Auto Mode launches the EC2 nodes, so you do not create them by hand.
- Authentication mode: **EKS API and ConfigMap**
- Tag public subnets `kubernetes.io/role/elb=1` so the load balancer can use them
- Put your IAM ARN for `github-ci` in `eks/aws-auth.yaml`, then apply it once as the cluster creator:

```bash
aws eks update-kubeconfig --name simple-bank --region ap-south-1
kubectl apply -f eks/aws-auth.yaml
```

This grants `system:masters` (full admin). Fine for learning, too broad for real production.

### 6. Security groups

Keep the default group, and add only these inbound rules:

| On | Port | Source |
|---|---|---|
| RDS | 5432 | EKS cluster security group |
| RDS | 5432 | **My IP** (only for TablePlus) |
| ElastiCache | 6379 | EKS cluster security group |

Do not open 5432 or 6379 to `0.0.0.0/0`. The load balancer's rules for 80 and 443 are managed by EKS.

### 7. TLS certificate for gRPC

gRPC goes through the ALB on 443. Without a domain, this project uses a self-signed certificate for `*.ap-south-1.elb.amazonaws.com`.

```bash
openssl req -x509 -newkey rsa:2048 -nodes -days 365 \
  -keyout tls.key -out tls.crt -subj "/CN=simple-bank" \
  -addext "subjectAltName=DNS:*.ap-south-1.elb.amazonaws.com"

aws acm import-certificate --region ap-south-1 \
  --certificate fileb://tls.crt --private-key fileb://tls.key
```

Put the returned ARN in `eks/ingress-grpc.yaml`. `tls.key` is git-ignored.

### 8. Secrets Manager

Create a secret named `simple_bank` (key/value type) with every key from [Configuration](#configuration), using production values.

The pipeline turns it into `app.env` and **copies it into the image**. So after changing a secret, you must rebuild and redeploy.

### 9. GitHub repository secrets

| Secret | Used by |
|---|---|
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | deploy |
| `POSTGRES_PASSWORD` | test database |
| `POSTGRES_PASSWORD_URLENCODED` | test `DB_SOURCE` |

## CI/CD and releasing

| Event | What runs |
|---|---|
| Push to a feature branch | nothing |
| Pull request to `main` | tests |
| Push or merge to `main` | tests, image build, push to ECR, deploy to EKS |

```bash
git checkout -b feature/banker-and-email-verify
make sqlc && make mock && make test
git add -A
git status          # app.env and tls.key must NOT be listed
git commit -m "add banker console and mandatory email verification"
git push -u origin feature/banker-and-email-verify
```

Open a pull request to `main`, wait for green tests, then merge. **Only the merge deploys.**

Generated files (`db/sqlc`, `db/mock`) must be committed, because CI does not regenerate them.

### First deployment only

The load balancer DNS does not exist before the first deploy.

1. Merge and let the pipeline finish.
2. Get the DNS name: `kubectl get ingress`
3. Set `FRONTEND_URL` and `ALLOWED_ORIGINS` in the secret.
4. Re-run the deploy workflow, then `kubectl rollout restart deployment/simple-bank-api-deployment`.

The restart is needed because a re-run uses the same image tag, so Kubernetes sees no change.

### Upgrading an existing database

Users who never verified their email can no longer sign in. Signing in sends them a new link. For test users with fake emails:

```sql
UPDATE users SET is_email_verified = true WHERE username = '<username>';
```

## Verify a deployment

**1. Image in ECR.** The tags should include `latest` and your merge commit SHA.

```bash
git checkout main && git pull && git rev-parse HEAD
aws ecr describe-images --repository-name simplebank --region ap-south-1 \
  --image-ids imageTag=latest
```

**2. Pod is running that image.**

```bash
kubectl get pods
kubectl get deployment simple-bank-api-deployment \
  -o jsonpath='{.spec.template.spec.containers[0].image}'
kubectl logs deployment/simple-bank-api-deployment --tail=100
```

The logs should show migrations, then the HTTP server, gRPC server and task processor starting.

**3. Frontend and features** at `http://<alb-dns>/app/`:

- [ ] Register with a real email, and the mail arrives
- [ ] Sign in before verifying is rejected
- [ ] Link verifies, then sign in works
- [ ] Create two accounts in the same currency (two users)
- [ ] Banker deposit, then the balance changes
- [ ] Transfer works, and overspending fails
- [ ] Non-banker cannot sign in as banker
- [ ] Email change keeps the old email until the link is clicked
- [ ] In RDS, `entries` has a row for each deposit

## Tools

| Tool | Use | Command |
|---|---|---|
| Docker | local Postgres and Redis | `docker ps`, `docker logs postgres` |
| Makefile | shortcuts | `make test`, `make server`, `make sqlc`, `make mock`, `make proto` |
| Migrations | schema changes | `make new_migration name=x`, `make migrateup1`, `make migratedown1` |
| sqlc | SQL to Go | edit `db/query/*.sql`, then `make sqlc && make mock` |
| DBML | schema docs | `make db_docs`, `make db_schema` |
| TablePlus | browse DB | local: `localhost:5433`. RDS: endpoint, port 5432, SSL required |
| Postman | REST testing | base URL `http://localhost:8080` or `http://<alb-dns>` |
| Evans | gRPC testing | see below |
| k9s | cluster UI | `k9s`, then `:pods`, `l` for logs, `d` to describe |

```bash
# local
make evans
# AWS
evans --host <alb-dns> --port 443 --tls --cacert tls.crt -r repl
```

In Evans: `package pb`, `service SimpleBank`, `call LoginUser`.

Edit `doc/db.dbml` by hand when you add a migration. It is not generated from the database.

## Troubleshooting

| Symptom | Check |
|---|---|
| Deploy did not run | Did you merge into `main`? |
| `ImagePullBackOff` | Image URL and account ID in `deployment.yaml` |
| `CrashLoopBackOff` | `kubectl logs`: usually `DB_SOURCE`, migration or security group |
| Signup hangs or fails | `REDIS_ADDRESS`, `REDIS_TLS`, port 6379 rule |
| No mail | App Password, worker logs, spam folder |
| Mail link points to localhost | `FRONTEND_URL`, then rebuild |
| Ingress has no address | `kubectl describe ingress`, subnet tags |
| `kubectl` unauthorized in CI | `aws-auth` mapping |
| Old UI after deploy | hard refresh (`Ctrl+Shift+R`) |

## Cost and teardown

Delete in this order when you are done:

```bash
kubectl delete -f eks/ingress-http.yaml -f eks/ingress-grpc.yaml   # removes the ALB
```

Wait for the load balancer to disappear, then delete the EKS cluster, RDS (and unwanted snapshots), ElastiCache, the ECR repository, the secret and the ACM certificate. Finally check Billing for leftovers.

Stopping pods is not enough: the cluster and databases still cost money.

## Known limitations

- HTTP has no TLS, so passwords and tokens travel unencrypted. Use test data only.
- Secrets are baked into the image. Anyone who can pull it can read them.
- Banker actions have no audit record or idempotency key.
- A banker can change another user's password.
- An email change does not apply to the signed-in browser until the next sign in.
- A mistyped email at signup leaves that username unusable.
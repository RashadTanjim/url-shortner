# Production Grade URL Shortener

Production-grade URL shortener platform with a Go API, Vue 3 frontend, Redis caching/rate limiting, DynamoDB persistence, Prometheus/Grafana observability, Terraform IaC, and GitHub Actions CI/CD.

## Architecture
```mermaid
flowchart LR
    U[User / Client] -->|Shorten API| FE[Vue 3 Frontend]
    FE -->|REST API| API[Go API - Gin]
    U -->|GET /:shortCode| API

    API -->|Read/Write URL metadata| DDB1[(DynamoDB urls)]
    API -->|Write click events| DDB2[(DynamoDB click_events)]
    API -->|Cache, rate limit, click buffers| R[(Redis)]
    API -->|Geo lookup| GEO[ip-api / GeoIP]

    API -->|/metrics| P[Prometheus]
    P --> G[Grafana Dashboards]

    CI[GitHub Actions] --> ECR[ECR]
    CI --> ECS[ECS Fargate]
    CI --> VERCEL[Vercel Frontend]
    TF[Terraform] --> AWS[AWS Infrastructure]

    CF[CloudFront] --> S3[S3 Static Frontend]
```

## Features
- Short URL generation (base62-style random code)
- Custom alias support
- Permanent/temporary redirect (301/302)
- URL expiration and TTL
- Bulk URL shortening endpoint
- Enterprise API key authentication
- Redis-based sliding-window rate limiting per IP
- Redis URL cache (hot key acceleration)
- Click tracking with IP, User-Agent, referrer, country
- Time-series analytics with unique vs total counts
- DynamoDB-backed URL and click event storage
- Redis write-behind click counter flush to DynamoDB
- Prometheus metrics endpoint and Grafana dashboards
- Dockerized local stack (API, frontend, Redis, DynamoDB Local, Prometheus, Grafana)
- Terraform modules for AWS infrastructure
- GitHub Actions CI/CD for app + infra

## Repository Layout
```text
.
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── metrics/
│   │   ├── models/
│   │   ├── repository/
│   │   └── service/
│   ├── tests/
│   └── Dockerfile
├── frontend/
│   ├── src/
│   ├── tests/
│   ├── vercel.json
│   └── Dockerfile
├── terraform/
│   ├── modules/
│   └── environments/
├── prometheus/
├── grafana/
├── .github/workflows/
├── docker-compose.yml
├── docker-compose.prod.yml
├── Makefile
└── README.md
```

## Local Development
### Prerequisites
- Docker + Docker Compose
- Go 1.26+
- Node 22+
- Terraform 1.12+

### One-command startup
```bash
cp .env.example .env
make dev
```

### Local URLs
- Frontend: `http://localhost:3000`
- API: `http://localhost:8080`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3001`

### DynamoDB migration (local)
```bash
make migrate
```

## Environment Variables
Use `.env.example` as baseline.

| Variable | Required | Default | Purpose |
|---|---|---|---|
| `SERVER_PORT` | Yes | `8080` | Go API listen port |
| `APP_BASE_URL` | Yes | `http://localhost:8080` | Base URL used to build short URLs |
| `DYNAMODB_REGION` | Yes | `us-east-1` | AWS region for DynamoDB |
| `DYNAMODB_ENDPOINT` | Local only | `http://localhost:8000` | DynamoDB Local endpoint |
| `DYNAMODB_URLS_TABLE` | Yes | `urls` | URL metadata table name |
| `DYNAMODB_CLICK_EVENTS_TABLE` | Yes | `click_events` | Click events table name |
| `DYNAMODB_USER_INDEX_NAME` | Yes | `userId-index` | URL listing GSI |
| `DYNAMODB_DATE_INDEX_NAME` | Yes | `shortCode-date-index` | Analytics date-range GSI |
| `REDIS_ADDR` | Yes | `localhost:6379` | Redis address |
| `REDIS_PASSWORD` | No | empty | Redis password |
| `REDIS_DB` | No | `0` | Redis DB index |
| `RATE_LIMIT_REQUESTS` | Yes | `120` | Allowed requests/window/IP |
| `RATE_LIMIT_WINDOW` | Yes | `1m` | Sliding window duration |
| `AUTH_API_KEYS` | Yes | `demo-key:demo-user` | API keys map (`key:user`) |
| `ANALYTICS_GEOIP_API_BASE_URL` | Yes | `http://ip-api.com` | GeoIP provider base URL |
| `ANALYTICS_GEOIP_TIMEOUT` | Yes | `3s` | GeoIP request timeout |
| `ANALYTICS_COUNTER_FLUSH_INTERVAL` | Yes | `30s` | Redis click-buffer flush interval |
| `ANALYTICS_CLICK_EVENT_TTL_DAYS` | Yes | `90` | Click event retention period |
| `VITE_API_BASE_URL` | Yes | `http://localhost:8080/api/v1` | Frontend API base URL |
| `VITE_API_KEY` | Yes | `demo-key` | Frontend API key |
| `GRAFANA_ADMIN_USER` | Yes | `admin` | Grafana admin username |
| `GRAFANA_ADMIN_PASSWORD` | Yes | `admin` | Grafana admin password |

## API Documentation
Base URL: `http://localhost:8080`

Auth header for protected endpoints:
```http
X-API-Key: <enterprise-api-key>
```

### Health & Metrics
- `GET /healthz`
- `GET /metrics`

### Create Short URL
`POST /api/v1/urls`

Request:
```json
{
  "originalUrl": "https://example.com/very/long/path",
  "customAlias": "campaign-q4",
  "ttlSeconds": 3600,
  "redirectType": 301
}
```

Response `201`:
```json
{
  "shortCode": "campaign-q4",
  "shortUrl": "http://localhost:8080/campaign-q4",
  "originalUrl": "https://example.com/very/long/path",
  "createdAt": 1765286400,
  "clickCount": 0,
  "expiresAt": 1765290000
}
```

### Bulk Shorten
`POST /api/v1/urls/bulk`

Request:
```json
{
  "urls": [
    {"originalUrl": "https://a.example.com", "customAlias": "a-link"},
    {"originalUrl": "https://b.example.com", "ttlSeconds": 86400}
  ]
}
```

Response `201`:
```json
{
  "results": [
    {
      "shortCode": "a-link",
      "shortUrl": "http://localhost:8080/a-link",
      "originalUrl": "https://a.example.com",
      "createdAt": 1765286400,
      "clickCount": 0
    },
    {
      "shortCode": "X1b2Yz9",
      "shortUrl": "http://localhost:8080/X1b2Yz9",
      "originalUrl": "https://b.example.com",
      "createdAt": 1765286400,
      "clickCount": 0,
      "expiresAt": 1765372800
    }
  ]
}
```

### List User URLs
`GET /api/v1/urls?limit=50&lastKey=<optional>`

Response `200`:
```json
{
  "items": [
    {
      "shortCode": "a-link",
      "shortUrl": "http://localhost:8080/a-link",
      "originalUrl": "https://a.example.com",
      "createdAt": 1765286400,
      "clickCount": 42
    }
  ],
  "nextKey": ""
}
```

### Redirect
`GET /:shortCode`
- Returns `301` or `302`
- Tracks analytics event

### URL Analytics
`GET /api/v1/urls/:shortCode/analytics?from=<unix>&to=<unix>&granularity=minute|hour|day`

Response `200`:
```json
{
  "shortCode": "a-link",
  "from": 1765200000,
  "to": 1765286400,
  "granularity": "hour",
  "totalClicks": 1200,
  "uniqueClicks": 430,
  "timeSeries": [
    {"bucket": "2025-12-08T10:00", "total": 44, "unique": 21}
  ],
  "topCountries": [
    {"name": "United States", "count": 610}
  ],
  "topReferrers": [
    {"name": "direct", "count": 505}
  ]
}
```

## DynamoDB Schema
### `urls`
- Partition key: `shortCode`
- Attributes: `originalUrl`, `createdAt`, `expiresAt`, `userId`, `clickCount`, `isActive`, `redirectType`
- GSI: `userId-index` for user URL listing

### `click_events`
- Partition key: `shortCode`
- Sort key: `eventKey` (`timestamp#uuid`)
- Attributes: `ip`, `country`, `userAgent`, `referer`, `timestamp`, `date`, `expiresAt`
- TTL attribute: `expiresAt`
- GSI: `shortCode-date-index` for time range access by day

## Redis Usage
- URL cache: `url:<shortCode>` (TTL 1h or URL expiry bound)
- Rate limiting: `ratelimit:<ip>` sorted set (sliding window)
- API key cache: `auth:api_keys` hash
- Click write-behind buffer: `clickbuf:<shortCode>` flushed to DynamoDB every 30s

## Docker
### Build images
```bash
make build
```

### Start/stop local stack
```bash
make dev
make down
```

## Monitoring Setup
- Prometheus config: `prometheus/prometheus.yml`
- Alerts: `prometheus/alerts.yml`
- Metrics endpoint: `GET /metrics`
- Grafana provisioning:
  - Datasource: `grafana/datasources/datasource.yml`
  - Dashboard provider: `grafana/dashboards/dashboard-provider.yml`
  - Dashboards:
    - `grafana/dashboards/service-health-overview.json`
    - `grafana/dashboards/url-redirect-rate.json`
    - `grafana/dashboards/data-layer-capacity.json`

## Deployment Guide
### Backend (AWS)
1. Build and push backend image to ECR.
2. Apply Terraform for target environment:
   ```bash
   terraform -chdir=terraform/environments/prod init
   terraform -chdir=terraform/environments/prod apply -var-file=terraform.tfvars
   ```
3. Update ECS service/task definition to new image.
4. Run smoke test on `/healthz`.

### Frontend (Vercel + CloudFront)
1. Configure Vercel project environment variables (`VITE_API_BASE_URL`, `VITE_API_KEY`).
2. Deploy with `frontend/vercel.json` settings.
3. Invalidate CloudFront cache after production release.

## CI/CD Pipelines
- `.github/workflows/ci.yml`
  - Go + frontend lint
  - Unit tests with coverage
  - Integration tests (Redis + DynamoDB/Testcontainers)
  - Security scanning (`gosec`, `trivy`)
  - Docker image build validation

- `.github/workflows/cd-backend.yml`
  - Build and push image to ECR
  - Register ECS task definition revision
  - Rolling ECS deployment
  - Smoke test and Slack notification

- `.github/workflows/cd-frontend.yml`
  - Vercel preview deployment on PR
  - Vercel production deployment on `main`
  - CloudFront invalidation on production release

- `.github/workflows/terraform.yml`
  - `plan` on PR and comment plan output
  - `apply` on merge to `main`

## Contributing
1. Create a feature branch from `main`.
2. Run checks locally before opening PR:
   ```bash
   cd backend && go test ./...
   cd frontend && npm run lint && npm run test -- --run
   ```
3. Keep commits focused and atomic.
4. Update documentation when API or infrastructure changes.
5. Use PRs with clear rollback notes for production-impacting changes.

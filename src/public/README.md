# OKRS API - Hướng dẫn cấu hình, build và cấu trúc thư mục

## 1) Cấu hình hệ thống (config/*.yml)

```yaml
app:
  swagger:
    enabled: true
  middlewares:
    # SSO JWT authentication
    sso_required_audience: ""       # Required client ID / audience
    sso_required_issuer: ""         # SSO issuer URL
    sso_jwks_uri: ""                 # JWKS endpoint for JWT signature verification
    sso_clock_skew_seconds: 60       # Allowed clock skew
  datasource:
    driver: postgres
    host: localhost
    port: 5432
    database: app_db
    username: app
    password: ""
  redis:
    enabled: false
  rabbitmq:
    enabled: false
    url: "amqp://guest:guest@localhost:5672/"
```

## 2) Build & Chạy cục bộ

```bash
cd src/public

go mod tidy

go build ./...

go run .
```

Override config bằng biến môi trường:
```bash
export APP_DATASOURCE_HOST=localhost
export APP_DATASOURCE_PASSWORD=secret
```

## 3) Cấu trúc thư mục

```
src/
├── core/                          # Domain layer
│   ├── entities/                  # Domain entities
│   ├── port/                      # Port interfaces (repository, service)
│   └── share/
│       ├── helper/                # Shared helpers (RabbitMQ, Redis, Claims)
│       └── utils/                 # Utilities (mapper, exception, pagination, validation...)
├── adapter/                       # Infrastructure layer
│   ├── properties/                # Adapter config properties (Redis, RabbitMQ)
│   └── migrate.go                 # DB migrations placeholder
└── public/                        # HTTP layer
    ├── bootstrap/all.go           # DI wiring, Fiber app setup
    ├── controllers/               # Response helpers (Success, Error, Paginated)
    ├── middlewares/              # Auth (SSO JWT), CORS, Swagger, RabbitMQ
    ├── properties/               # App config properties
    ├── routers/router.go        # Route registration (add new routes here)
    ├── config/                  # Environment configs (default, dev, prod)
    ├── docs/                     # Swagger (auto-generated)
    └── main.go                  # Entry point
```

## 4) Thêm module mới

1. Thêm entity: `core/entities/your_entity.go`
2. Thêm port: `core/port/your_port.go`
3. Thêm repository impl: `adapter/your_repository.go`
4. Thêm controller: `public/controllers/your_controller.go`
5. Thêm route: `public/routers/router.go`
6. Wire trong `bootstrap/all.go`

## 5) Swagger

- Bật/tắt: `app.swagger.enabled` trong config
- Truy cập: `GET /swagger/index.html`
- Generate: `swag init -g public/main.go -o public/docs`

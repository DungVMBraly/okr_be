# Tài Liệu Kỹ Thuật — optima-enduser-backend

> **Ngày tạo:** 2026-03-20
> **Ngôn ngữ:** Go 1.24+
> **Framework Web:** Fiber v2
> **ORM:** GORM v1.31
> **DI:** Uber FX
> **Database:** PostgreSQL
> **Cache:** Redis
> **Message Broker:** RabbitMQ (AMQP 0.9.1)
> **API Doc:** Swagger / Swaggo

---

## Mục lục

1. [Tổng quan kiến trúc](#1-tổng-quan-kiến-trúc)
2. [Thiết kế Database](#2-thiết-kế-database)
3. [Đặc tả API](#3-đặc-tả-api)
4. [Luồng hoạt động API chi tiết](#4-luồng-hoạt-động-api-chi-tiết)
5. [Trạng thái và quy tắc nghiệp vụ](#5-trạng-thái-và-quy-tắc-nghiệp-vụ)
6. [Cấu hình môi trường](#6-cấu-hình-môi-trường)
7. [Cấu trúc phản hồi API](#7-cấu-trúc-phản-hồi-api)

---

## 1. Tổng quan kiến trúc

### 1.1 Clean Architecture — Multi-module Go Workspace

Dự án sử dụng mô hình **Clean Architecture (Ports & Adapters)** với 3 module Go trong cùng một workspace:

```
src/
├── go.work              # Unified workspace file
├── core/                # MODULE 1: Domain
│   ├── entities/        # Entity + status constants
│   ├── port/           # Repository interfaces (ports)
│   └── share/          # Shared helpers & utilities
├── adapter/            # MODULE 2: Infrastructure
│   ├── models/         # GORM model definitions
│   ├── migrate.go      # AutoMigrate entry point
│   ├── content_repository.go
│   ├── request_pull_repository.go
│   └── properties/     # Redis, RabbitMQ config adapters
└── public/             # MODULE 3: HTTP Presentation
    ├── main.go         # Entry point (fx.New(...).Run())
    ├── bootstrap/      # DI wiring (All() function)
    ├── routers/        # Fiber route registrations
    ├── controllers/    # HTTP handlers
    ├── dto/            # Request/Response DTOs
    ├── middlewares/   # Auth, CORS, Swagger, RabbitMQ
    ├── converter/      # Category tree converter
    ├── bus/rabbitmq/  # Message consumers
    ├── config/        # YAML config files
    └── docs/           # Swagger generated files
```

### 1.2 Sơ đồ luồng dữ liệu

```
                    ┌─────────────────────┐
                    │   Fiber HTTP Server  │  :8080
                    │   (src/public)       │
                    └──────────┬──────────┘
                               │
              ┌────────────────┼────────────────┐
              │                │                │
              ▼                ▼                ▼
       ┌──────────┐     ┌──────────┐     ┌──────────────┐
       │ Contents │     │ Request  │     │   Swagger    │
       │Controller│     │ Pulls    │     │   UI         │
       │          │     │Controller│     │ /swagger/    │
       └────┬─────┘     └────┬─────┘     └──────────────┘
            │                │
  ┌─────────┴────────┐      │
  │  SSO JWT Auth     │      │  (Bearer token required)
  └─────────┬────────┘      │
            │      ┌─────────┴────────┐
            ▼      ▼                  ▼
    ┌────────────┐  ┌────────────────────────┐
    │   Redis    │  │   ContentRepository   │
    │   Cache    │  └───────────┬───────────┘
    │  (5m TTL)  │              │
    └────────────┘    ┌─────────┴─────────┐
            ▲          │ RequestPullRepo   │
            │          └─────────┬─────────┘
            │                    │
            └──────────┬─────────┘
                       ▼
              ┌─────────────────┐
              │   GORM / PostgreSQL │
              └─────────────────┘
```

---

## 2. Thiết kế Database

### 2.1 Chiến lược Migration

- **ORM:** GORM v1.31.1
- **Migration:** `AutoMigrate` — toàn bộ schema được định nghĩa trong `src/adapter/migrate.go`
- **Hỗ trợ driver:** `postgres` (mặc định), `mysql`, `sqlite`
- **Cấu hình datasource** qua YAML (`app.datasource.driver`)

### 2.2 Bảng `content_data`

```sql
CREATE TABLE content_data (
  id              BIGSERIAL PRIMARY KEY,
  app_id          VARCHAR(255),            -- App sở hữu nội dung (nullable)
  category_id     VARCHAR(255),            -- Danh mục nội dung (nullable)
  segment_id      VARCHAR(255),            -- Phân khúc; NULL = default segment
  json_data       JSONB,                   -- Payload nội dung chính
  meta_data       JSONB,                   -- Metadata bổ sung
  version         VARCHAR(255),            -- Mã phiên bản
  status          INTEGER DEFAULT 1,        -- Trạng thái nội dung
  created_date    TIMESTAMP DEFAULT NOW(),  -- Thời điểm tạo

  CONSTRAINT uniq_app_segment_category_version
    UNIQUE (app_id, segment_id, category_id, version)
);

CREATE INDEX idx_content_data_app_id      ON content_data(app_id);
CREATE INDEX idx_content_data_category   ON content_data(category_id);
CREATE INDEX idx_content_data_segment    ON content_data(segment_id);
CREATE INDEX idx_content_data_status     ON content_data(status);
CREATE INDEX idx_content_data_app_cat_seg ON content_data(app_id, category_id, segment_id);
```

**Mapping entity (src/adapter/models/content_data.go → core/entities/content.go):**

| DB Column | Entity Field | Type |
|-----------|-------------|------|
| `id` | `Id` | `uint64` |
| `app_id` | `AppId` | `*string` |
| `category_id` | `CategoryId` | `*string` |
| `segment_id` | `SegmentId` | `*string` |
| `json_data` | `JsonData` | `jsonb` |
| `meta_data` | `MetaData` | `jsonb` |
| `version` | `Version` | `string` |
| `status` | `Status` | `int` |
| `created_date` | `CreatedDate` | `timestamp` |

### 2.3 Bảng `request_pull`

```sql
CREATE TABLE request_pull (
  id                BIGSERIAL PRIMARY KEY,
  content_id_push   BIGINT NOT NULL,        -- Nội dung mới được đề xuất
  content_id_pull   BIGINT,                 -- Nội dung đang published bị thay thế (nullable)
  reason            TEXT,                   -- Lý do tạo pull request
  creator           VARCHAR(255) NOT NULL,  -- User tạo request
  created_date      TIMESTAMP DEFAULT NOW(), -- Thời điểm tạo
  status            INTEGER DEFAULT 1,      -- Trạng thái duyệt
  approver          VARCHAR(255),           -- User duyệt
  approved_date     TIMESTAMP,              -- Thời điểm duyệt (nullable)

  FOREIGN KEY (content_id_push) REFERENCES content_data(id),
  FOREIGN KEY (content_id_pull) REFERENCES content_data(id)
);

CREATE INDEX idx_request_pull_push    ON request_pull(content_id_push);
CREATE INDEX idx_request_pull_pull    ON request_pull(content_id_pull);
CREATE INDEX idx_request_pull_status  ON request_pull(status);
CREATE INDEX idx_request_pull_creator ON request_pull(creator);
```

### 2.4 Sơ đồ ER

```
┌─────────────────────┐         ┌──────────────────────┐
│   content_data     │         │    request_pull       │
│─────────────────────│         │──────────────────────│
│ id (PK)             │         │ id (PK)              │
│ app_id              │◄────────│ content_id_push (FK) │
│ category_id         │         │ content_id_pull (FK) │──┐
│ segment_id         │         │ reason                │  │
│ json_data (jsonb)  │         │ creator               │  │
│ meta_data (jsonb)  │         │ status                │  │
│ version            │         │ approver              │  │
│ status             │         │ approved_date         │  │
│ created_date       │         │ created_date          │  │
└─────────────────────┘         └──────────────────────┘  │
       ▲                                                        │
       │ content_id_push                               content_id_pull
       └────────────────────────────────────────────────────────┘
```

---

## 3. Đặc tả API

### 3.1 Thông tin chung

| Thông tin          | Giá trị |
|--------------------|---------|
| **Base URL**       | `/v1/api` |
| **Swagger UI**     | `http://host:8080/swagger/index.html` |
| **Swagger JSON**   | `http://host:8080/swagger/doc.json` |
| **Auth method**    | Bearer JWT (SSO JWKS validation) |
| **Auth header**    | `Authorization: Bearer <token>` |
| **Môi trường prod** | SSO: `api.sso.bralyvn.com` |
| **Môi trường dev** | SSO: `dev.api.sso.bralyvn.com` |

### 3.2 Response format chuẩn

**Thành công:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Lỗi:**
```json
{
  "error": true,
  "code": 400,
  "message": "Mô tả lỗi",
  "details": "Chi tiết lỗi"
}
```

**HTTP Status Codes:**

| Code | Ý nghĩa |
|------|---------|
| `200` | Thành công |
| `201` | Tạo mới thành công |
| `400` | Bad request / Validation error |
| `401` | Unauthorized (token thiếu hoặc không hợp lệ) |
| `403` | Forbidden (không có quyền) |
| `404` | Not found |
| `500` | Internal server error |

### 3.3 Contents API — `/v1/api/contents`

| Method | Endpoint | Auth | Mô tả | Ghi chú |
|--------|----------|------|--------|---------|
| `POST` | `/` | ✅ | Tạo content mới | Tạo bản ghi trong `content_data` |
| `GET` | `/checker` | ✅ | List tất cả content | Filter theo `appId` + `categoryId` (query params) |
| `GET` | `/enduser` | ❌ | Lấy content **done** mới nhất | Redis cache 5 phút; app-specific conversion |
| `GET` | `/maker` | ✅ | List tất cả phiên bản | Sắp xếp `version` DESC |
| `GET` | `/done` | ✅ | Lấy content **done** duy nhất | Theo app + category + segment |
| `GET` | `/:id` | ✅ | Lấy một content theo ID | — |
| `PUT` | `/:id` | ✅ | Cập nhật content | Chỉ update: `jsonData`, `metaData`, `version`, `status` |
| `DELETE` | `/:id` | ✅ | Xóa content theo ID | — |

#### Chi tiết query params

**`GET /contents/checker`**

| Param | Type | Required | Mô tả |
|-------|------|----------|-------|
| `appId` | string | ✅ | Lọc theo app |
| `categoryId` | string | ❌ | Lọc theo danh mục |

**`GET /contents/enduser`**

| Param | Type | Required | Mô tả |
|-------|------|----------|-------|
| `appId` | string | ✅ | Lấy content của app này |
| `categoryId` | string | ❌ | Lọc theo danh mục |
| `segmentId` | string | ❌ | Lọc theo phân khúc (default: NULL) |

**`GET /contents/done`**

| Param | Type | Required | Mô tả |
|-------|------|----------|-------|
| `appId` | string | ✅ | App ID |
| `categoryId` | string | ❌ | Category ID |
| `segmentId` | string | ❌ | Segment ID (nullable) |

### 3.4 Request Pulls API — `/v1/api/request-pulls`

> ⚠️ **Lưu ý:** Tất cả các endpoint trong nhóm này **yêu cầu Bearer JWT authentication**.

| Method | Endpoint | Auth | Mô tả | Ghi chú |
|--------|----------|------|--------|---------|
| `POST` | `/with-content` | ✅ | Tạo content + request pull | Tự động tìm done content → tạo request pull |
| `GET` | `/count/pending` | ✅ | Đếm pending request | Filter theo `appId` |
| `GET` | `/` | ✅ | List tất cả request | Sắp xếp `created_date` DESC |
| `GET` | `/:id` | ✅ | Lấy request pull theo ID | — |
| `PUT` | `/:id` | ✅ | Cập nhật request | Duyệt → auto-promote content |
| `DELETE` | `/:id` | ✅ | Xóa request pull | — |

#### Chi tiết request body

**`POST /request-pulls/with-content`**

```json
{
  "appId": "app-001",
  "categoryId": "cat-banner",
  "segmentId": "segment-vip",
  "jsonData": { "title": "...", "body": "..." },
  "metaData": { "author": "..." },
  "version": "1.2.0",
  "reason": "Cập nhật banner khuyến mãi Tết 2026"
}
```

**`PUT /request-pulls/:id`**

```json
{
  "status": 2,
  "reason": "Lý do cập nhật (tùy chọn)"
}
```

---

## 4. Luồng hoạt động API chi tiết

### 4.1 Luồng End-User Content (Public) — `GET /contents/enduser`

```
┌─────────┐
│  Client │
└────┬────┘
     │ GET /v1/api/contents/enduser?appId=XX&categoryId=YY
     ▼
┌─────────────────────────────────────────────────────────┐
│                   Fiber HTTP Server                      │
│              middleware: TryAuthenticateSSO()            │
│              (auth không bắt buộc — pass through)      │
└─────────────────────────┬───────────────────────────────┘
                          │
                          ▼
              ┌─────────────────────────┐
              │   ContentController      │
              │   GetLatestDoneContent() │
              └───────────┬──────────────┘
                          │
                          ▼
              ┌─────────────────────────┐
              │   Redis Cache?          │
              │ Key: contents:enduser:  │
              │      sha1(params_json)  │
              │ TTL: 5 phút             │
              └───────────┬─────────────┘
                          │
           ┌──────────────┴──────────────┐
           │                             │
     cache HIT                     cache MISS
           │                             │
           ▼                             ▼
    Return cached JSON           ┌──────────────────────┐
           │                     │   GORM Query         │
           │                     │   SELECT * FROM      │
           │                     │   content_data       │
           │                     │   WHERE app_id=?     │
           │                     │     AND status=2      │
           │                     │     AND category_id=? │
           │                     │   ORDER BY           │
           │                     │     created_date DESC│
           │                     └──────────┬───────────┘
           │                                │
           │          ┌────────────────────┴──────────────────┐
           │          │                                       │
           │    App ID ∈                                  App ID ∉
           │  {131, 196, 225, 43, 44}                      {131, 196, 225, 43, 44}
           │          │                                       │
           │          ▼                                       ▼
           │  category_tree_converter              return jsonData as-is
           │  (reshape JSON: extract                        │
           │   thumbnail, image,                            │
           │   background fields)                           │
           │          │                                       │
           │          └───────────────┬───────────────────────┘
           │                          │
           │                          ▼
           │                 Set Redis cache (TTL 5m)
           │                          │
           └──────────────────────────┴──────────┐
                                                  ▼
                                        ┌─────────────────┐
                                        │ Response JSON   │
                                        │ {               │
                                        │   success: true,│
                                        │   data: { ... } │
                                        │ }               │
                                        └─────────────────┘
```

**Logic đặc biệt:**

- Nếu không tìm thấy content cho `segmentId` cụ thể → tự động fallback sang `segmentId = NULL` (default segment)
- App-specific conversion: reshape JSON cho các app ID 131, 196, 225, 43, 44

---

### 4.2 Luồng Tạo & Duyệt Content — Protected Flow

```
┌──────────────┐
│   Creator    │
└──────┬───────┘
       │
       │ POST /v1/api/request-pulls/with-content
       │ Authorization: Bearer <SSO_JWT>
       │ {
       │   "appId": "app-001",
       │   "categoryId": "cat-banner",
       │   "segmentId": "segment-vip",
       │   "jsonData": { ... },
       │   "metaData": { ... },
       │   "version": "1.2.0",
       │   "reason": "Cập nhật banner Tết"
       │ }
       ▼
┌─────────────────────────────────────────────────────────┐
│                   Fiber HTTP Server                      │
│         middleware: AuthenticateSSO() — REQUIRED        │
│         (reject 401 if token missing/invalid)           │
└─────────────────────────┬───────────────────────────────┘
                          │
                          ▼
              ┌─────────────────────────────┐
              │  RequestPullController      │
              │  CreateWithContent()        │
              └──────────────┬──────────────┘
                             │
                             ▼
              ┌─────────────────────────────┐
              │  Tìm DONE content hiện tại │
              │  WHERE app_id = ?           │
              │    AND category_id = ?      │
              │    AND segment_id = ?       │
              │    AND status = 2 (DONE)    │
              └──────────────┬───────────────┘
                             │
              ┌──────────────┴─────────────────┐
              │                                │
       Tìm thấy                          KHÔNG tìm thấy
       done content                     done content
              │                                │
              ▼                                ▼
    ┌──────────────────┐              ┌──────────────────┐
    │ Tạo content mới  │              │ Tạo content mới  │
    │ status = 1       │              │ status = 2 (DONE)│
    │ (PENDING)         │              │ (auto-publish    │
    └────────┬─────────┘              │ cho lần đầu)    │
              │                        └────────┬─────────┘
              │                                 │
              ▼                                 ▼
    ┌──────────────────────────┐      ┌──────────────────┐
    │ Tạo request_pull mới:   │      │ RETURN 201       │
    │ content_id_push = new_id │      │ { success: true, │
    │ content_id_pull = done_id│      │   data: {...} }  │
    │ status = 1 (PENDING)     │      └──────────────────┘
    │ creator = token.sub      │
    └────────┬─────────────────┘
              │
              ▼
    ┌──────────────────┐
    │ RETURN 201       │
    │ { success: true, │
    │   data: {...} }  │
    └──────────────────┘
```

---

### 4.3 Luồng Duyệt Request Pull — `PUT /request-pulls/:id`

```
┌──────────────┐
│   Approver  │
└──────┬───────┘
       │
       │ PUT /v1/api/request-pulls/:id
       │ Authorization: Bearer <SSO_JWT>
       │ { "status": 2 }  ← APPROVED
       ▼
┌─────────────────────────────────────────────────────────┐
│         AuthenticateSSO() — REQUIRED                     │
└─────────────────────────┬───────────────────────────────┘
                          │
                          ▼
              ┌─────────────────────────────┐
              │  RequestPullController      │
              │  Update()                    │
              └──────────────┬──────────────┘
                             │
                             ▼
              ┌─────────────────────────────┐
              │ Kiểm tra request tồn tại?   │
              │ Validate request_pull.id     │
              └──────────────┬──────────────┘
                             │
                             ▼
              ┌─────────────────────────────┐
              │ Update request_pull:       │
              │   status = 2 (APPROVED)    │
              │   approver = token.sub      │
              │   approved_date = NOW()     │
              └──────────────┬──────────────┘
                             │
              ┌──────────────┴──────────────────┐
              │                                │
        status = 2                        status ≠ 2
        (APPROVED)                       (REJECTED /
                                          PENDING)
              │                                │
              ▼                                ▼
    ┌──────────────────────┐                  │
    │ Auto-Promotion Logic │                  │
    │                      │                  │
    │ ① UPDATE            │                  │
    │   content_data       │                  │
    │   SET status = 2     │                  │
    │   WHERE id =         │                  │
    │   content_id_push    │                  │
    │   (DONE — published) │                  │
    │                      │                  │
    │ ② UPDATE            │                  │
    │   content_data       │                  │
    │   SET status = 1    │                  │
    │   WHERE id =         │                  │
    │   content_id_pull    │                  │
    │   (PENDING — demoted)│                  │
    └──────────┬───────────┘                  │
               │                              │
               └───────────────┬──────────────┘
                               │
                               ▼
                     ┌──────────────────┐
                     │ RETURN 200      │
                     │ { success: true,│
                     │   data: {...} }  │
                     └──────────────────┘
```

---

### 4.4 Luồng Authentication — SSO JWT Validation

```
                    HTTP Request
                    (Authorization: Bearer <token>)
                           │
                           ▼
            ┌──────────────────────────────┐
            │     TryAuthenticateSSO()     │  ← Content APIs (optional)
            │     AuthenticateSSO()        │  ← RequestPull APIs (required)
            └──────────────┬───────────────┘
                           │
                           ▼
              ┌──────────────────────────┐
              │ Extract Bearer token      │
              │ from Authorization header  │
              └──────────────┬────────────┘
                             │
                             ▼
              ┌──────────────────────────┐
              │ Fetch JWKS from SSO      │
              │ https://api.sso.bralyvn  │
              │   .com/.well-known/jwks   │
              │ (cached, lazy-init)       │
              └──────────────┬────────────┘
                             │
                             ▼
              ┌──────────────────────────┐
              │ Validate JWT:            │
              │  ✓ Signature              │
              │  ✓ Issuer (iss)           │
              │  ✓ Audience (aud)         │
              │  ✓ Expiry (exp)           │
              │  ✓ Clock skew (60s)        │
              └──────────────┬────────────┘
                             │
              ┌──────────────┴──────────────┐
              │                               │
           Hợp lệ                      Không hợp lệ
              │                               │
              ▼                               ▼
    ┌─────────────────────┐        ┌──────────────────┐
    │ Policy checks:      │        │ 401 Unauthorized │
    │  RequireClaim()      │        │ or 403 Forbidden │
    │  RequireHeader()    │        └──────────────────┘
    │  RequireDeptPerm()  │
    └──────────┬──────────┘
               │
        ┌──────┴──────┐
        │             │
    PASS           FAIL
        │             │
        ▼             ▼
    Next        403 Forbidden
    handler
```

**Claims được extract từ JWT:**

| Claim | Mô tả |
|-------|-------|
| `sub` | User ID / Subject |
| `username` | Tên user |
| `iss` | Issuer |
| `aud` | Audience |
| `exp` | Expiry timestamp |
| `jti` | JWT ID |
| `token_type` | Loại token |
| `role_permission` | Danh sách quyền |
| `company_ids` | Danh sách company ID |
| `department_ids` | Danh sách department ID |

---

## 5. Trạng thái và quy tắc nghiệp vụ

### 5.1 Content Status

| Giá trị | Hằng số (entities/content.go) | Ý nghĩa | Luồng |
|---------|------------------------------|---------|-------|
| `1` | `SegmentStatusPending` | Bản nháp — mới tạo, chưa publish | Content → pending → done |
| `2` | `SegmentStatusDone` | **Đã publish** — visible cho end-user | Content → live |
| `3` | `SegmentStatusTesting` | Đang test nội bộ | Testing |
| `4` | `SegmentStatusRequest` | Đang chờ duyệt request pull | Pending approval |
| `5` | `SegmentStatusError` | Lỗi xử lý | Error |

### 5.2 RequestPull Status

| Giá trị | Hằng số (entities/request_pull.go) | Ý nghĩa |
|---------|-----------------------------------|---------|
| `1` | `RequestPullStatusPending` | Chờ duyệt |
| `2` | `RequestPullStatusApproved` | Đã duyệt → trigger auto-promotion |
| `3` | `RequestPullStatusRejected` | Từ chối |

### 5.3 Các quy tắc nghiệp vụ tự động

#### Quy tắc 1: Tạo content đầu tiên

```
KHI tạo content mới (POST /request-pulls/with-content)
  NẾU chưa có content DONE nào cho (app_id, category_id, segment_id)
  THÌ tự động set status = 2 (DONE — published ngay)
  NGƯỢC LẠI set status = 1 (PENDING)
```

#### Quy tắc 2: Duyệt request pull

```
KHI approver duyệt request_pull (PUT /request-pulls/:id, status=2)
  ① SET content_id_push.status = 2  ← publish content mới
  ② SET content_id_pull.status  = 1  ← demote content cũ về pending
  ③ SET request_pull.approver = token.sub
  ④ SET request_pull.approved_date = NOW()
```

#### Quy tắc 3: Segment fallback

```
KHI truy vấn /contents/enduser hoặc /contents/done
  NẾU không tìm thấy content với segment_id cụ thể
  THÌ fallback tìm với segment_id = NULL (default)
```

#### Quy tắc 4: Category tree conversion

```
KHI trả về /contents/enduser
  NẾU app_id ∈ {131, 196, 225, 43, 44}
  THÌ reshape jsonData: extract thêm thumbnail, image, background
  TỪ cấu trúc category tree
```

#### Quy tắc 5: Redis cache key

```
Key = "contents:enduser:" + SHA1(sorted_query_params_json)
TTL = 5 phút
```

---

## 6. Cấu hình môi trường

### 6.1 Cấu trúc config files

Cấu hình qua YAML file trong `src/public/config/`:

| File | Môi trường | Ghi đè |
|------|------------|---------|
| `default.yml` | Template fallback | Base config |
| `local.yml` | Development local | Dev settings |
| `dev.yml` | Dev server | Server-side dev |
| `prod.yml` | Production | Production |

### 6.2 Các config keys chính

```yaml
app:
  port: 8080

  # Swagger
  swagger:
    enabled: true        # local/dev: true | prod: false

  # Logging
  logging:
    development: true
    JsonOutputMode: true

  # Middleware config
  middlewares:
    AuthenticationEnabled: true
    SSORequiredAudience: "App-Optima"
    SSORequiredIssuer: "https://api.sso.bralyvn.com"
    SSOJWKSUri: "https://api.sso.bralyvn.com/.well-known/jwks"
    SSOClockSkewSeconds: 60

  # Database
  datasource:
    driver: postgres        # postgres | mysql | sqlite
    host: ${DATABASE_HOST}
    port: ${DATABASE_PORT}
    database: ${DATABASE_NAME}
    username: ${DATABASE_USERNAME}
    password: ${DATABASE_PASSWORD}
    maxOpenConns: 10
    connMaxLifetime: 30m
    maxIdleConns: 2
    connMaxIdleTime: 10m
    logLevel: INFO

  # Redis
  redis:
    enabled: false          # local: false | dev/prod: true
    host: localhost
    port: 6379
    password: ""
    db: 0

  # RabbitMQ
  rabbitmq:
    enabled: false          # local: false | dev/prod: true
    url: "amqp://admin:admin@localhost:5672/"
```

### 6.3 Biến môi trường

| Variable | Mô tả | Ví dụ |
|----------|-------|-------|
| `DATABASE_HOST` | PostgreSQL host | `localhost`, `postgres` |
| `DATABASE_PORT` | PostgreSQL port | `5432` |
| `DATABASE_NAME` | Tên database | `optima_db` |
| `DATABASE_USERNAME` | DB username | `postgres` |
| `DATABASE_PASSWORD` | DB password | `secret` |

### 6.4 Docker Compose services

| Service | Port | Mục đích |
|---------|------|----------|
| `postgres` | `5432` | Dev database |
| `postgres-production` | `5433` | Prod database |
| `app-optima-backend` | `8080:8088` | Dev backend |
| `optima-enduser-backend-production` | `8081:8080` | Prod backend |
| `app-optima-web` | `80:3000` | Dev frontend |
| `app-optima-web-production` | `443:3001` | Prod frontend |
| `optima-enduser-backend-worker` | — | Dev async worker |
| `optima-enduser-backend-worker-production` | — | Prod async worker |

---

## 7. Cấu trúc phản hồi API

### 7.1 Content Response

**`POST /contents` — Tạo content mới**

Request:
```json
{
  "appId": "app-001",
  "categoryId": "cat-banner",
  "segmentId": "segment-vip",
  "jsonData": { "title": "Banner Tết 2026", "image": "url/to/image.jpg" },
  "metaData": { "author": "nguyen.van.a", "tags": ["tet", "khuyen-mai"] },
  "version": "1.0.0",
  "status": 1
}
```

Response `201`:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "appId": "app-001",
    "categoryId": "cat-banner",
    "segmentId": "segment-vip",
    "jsonData": "{\"title\":\"Banner Tết 2026\",\"image\":\"url/to/image.jpg\"}",
    "metaData": "{\"author\":\"nguyen.van.a\",\"tags\":[\"tet\",\"khuyen-mai\"]}",
    "version": "1.0.0",
    "status": 1,
    "createdDate": "2026-03-20T10:00:00Z"
  }
}
```

**`GET /contents/enduser` — Content cho end-user**

Response `200`:
```json
{
  "success": true,
  "data": {
    "id": 5,
    "appId": "app-001",
    "categoryId": "cat-banner",
    "segmentId": "segment-vip",
    "jsonData": "{\"title\":\"Banner Tết 2026\",\"image\":\"url/to/image.jpg\"}",
    "metaData": "{\"author\":\"nguyen.van.a\"}",
    "version": "1.2.0",
    "status": 2,
    "createdDate": "2026-03-20T09:00:00Z"
  }
}
```

**`GET /contents/checker` — List content cho checker**

Response `200`:
```json
{
  "success": true,
  "data": [
    {
      "id": 5,
      "appId": "app-001",
      "categoryId": "cat-banner",
      "segmentId": "segment-vip",
      "jsonData": "...",
      "metaData": "...",
      "version": "1.2.0",
      "status": 2,
      "createdDate": "2026-03-20T09:00:00Z"
    },
    {
      "id": 3,
      "appId": "app-001",
      "categoryId": "cat-banner",
      "segmentId": "segment-vip",
      "jsonData": "...",
      "metaData": "...",
      "version": "1.1.0",
      "status": 1,
      "createdDate": "2026-03-19T14:00:00Z"
    }
  ]
}
```

### 7.2 RequestPull Response

**`POST /request-pulls/with-content` — Tạo content + request pull**

Response `201`:
```json
{
  "success": true,
  "data": {
    "id": 1,
    "contentIdPush": 10,
    "contentIdPull": 5,
    "reason": "Cập nhật banner khuyến mãi Tết 2026",
    "creator": "nguyen.van.a@company.com",
    "createdDate": "2026-03-20T09:00:00Z",
    "status": 1,
    "approver": null,
    "approvedDate": null
  }
}
```

**`GET /request-pulls` — List tất cả request pulls**

Response `200`:
```json
{
  "success": true,
  "data": [
    {
      "id": 2,
      "contentIdPush": 12,
      "contentIdPull": 8,
      "reason": "Fix lỗi ảnh banner",
      "creator": "tran.thi.b@company.com",
      "createdDate": "2026-03-20T11:00:00Z",
      "status": 1,
      "approver": null,
      "approvedDate": null
    },
    {
      "id": 1,
      "contentIdPush": 10,
      "contentIdPull": 5,
      "reason": "Cập nhật banner Tết 2026",
      "creator": "nguyen.van.a@company.com",
      "createdDate": "2026-03-20T09:00:00Z",
      "status": 2,
      "approver": "admin@company.com",
      "approvedDate": "2026-03-20T10:30:00Z"
    }
  ]
}
```

**`GET /request-pulls/count/pending` — Đếm pending**

Response `200`:
```json
{
  "success": true,
  "data": {
    "count": 3
  }
}
```

### 7.3 Error Response

```json
{
  "error": true,
  "code": 400,
  "message": "Bad Request",
  "details": "appId is required"
}
```

---

## Phụ lục

### Makefile targets

| Target | Command | Mô tả |
|--------|---------|-------|
| `make tidy` | `go mod tidy` (all 3 modules) | Dọn dẹp dependencies |
| `make swagger` | `swag init --parseDependency --parseDepth=3` | Generate Swagger docs |
| `make test` | `go test` (public module) | Chạy unit tests |
| `make public` | Build + push Docker image (dev) | Deploy dev |
| `make public_prod` | Build + push Docker image (prod) | Deploy production |

### Cấu trúc thư mục đầy đủ

```
optima_enduser_backend/
├── docker/
│   ├── Dockerfile              # Multi-stage build (alpine → scratch)
│   └── docker-compose.yml      # Dev + prod service definitions
├── src/
│   ├── go.work                 # Multi-module workspace
│   ├── core/
│   │   ├── entities/
│   │   │   ├── content.go          # Content entity + status constants
│   │   │   └── request_pull.go     # RequestPull entity + status + filter
│   │   ├── port/
│   │   │   ├── content_port.go     # ContentRepositoryPort interface
│   │   │   └── request_pull_port.go # RequestPullRepositoryPort interface
│   │   └── share/
│   │       ├── helper/
│   │       │   ├── claim_helper.go     # JWT claim extraction
│   │       │   ├── rabbitmq_helper.go  # RabbitMQ lazy-init + publish/consume
│   │       │   └── redis_helper.go     # Redis get/set/delete with lazy-init
│   │       └── utils/
│   │           ├── date_utils.go
│   │           ├── exception_utils.go  # AppError + error constructors
│   │           ├── json_utils.go
│   │           ├── mapper.go            # Struct-to-struct mapper (MapStruct)
│   │           ├── pagination_utils.go
│   │           ├── slice_utils.go
│   │           ├── string_utils.go
│   │           └── validation_utils.go
│   ├── adapter/
│   │   ├── go.mod / go.sum
│   │   ├── migrate.go                  # GORM AutoMigrate entry point
│   │   ├── content_repository.go       # GORM implementation of ContentRepositoryPort
│   │   ├── request_pull_repository.go  # GORM implementation of RequestPullRepositoryPort
│   │   ├── models/
│   │   │   ├── content_data.go          # GORM model → content_data table
│   │   │   └── request_pull.go          # GORM model → request_pull table
│   │   └── properties/
│   │       ├── rabbitmq_adapter/
│   │       │   └── rabbitmq_properties.go # app.rabbitmq config binding
│   │       └── redis_adapter/
│   │           ├── redis_properties.go    # app.redis config binding
│   │           └── redis_adapter.go      # Redis client factory (fx lifecycle-aware)
│   └── public/
│       ├── go.mod / go.sum
│       ├── main.go                  # Entry: fx.New(bootstrap.All()).Run()
│       ├── bootstrap/
│       │   ├── all.go               # DI wiring: All() function
│       │   └── build.go             # Version, CommitHash, BuildTime (ldflags)
│       ├── routers/
│       │   └── router.go            # Fiber route registrations
│       ├── controllers/
│       │   ├── content_controller.go           # Content CRUD + special endpoints
│       │   ├── request_pull_controller.go       # RequestPull CRUD + with-content
│       │   └── error_handler.go                # Success() / Error() response helpers
│       ├── dto/
│       │   ├── requests/
│       │   │   ├── segment_data_create.go
│       │   │   ├── segment_data_update.go
│       │   │   ├── request_pull_update.go
│       │   │   └── request_pull_with_content_create.go
│       │   └── responses/
│       │       ├── segment_data_response.go
│       │       ├── segment_data_delete.go
│       │       └── request_pull_response.go
│       ├── middlewares/
│       │   ├── authentication_validator.go   # SSO JWT validation
│       │   ├── cors.go                       # Custom CORS headers
│       │   ├── extra_header_logger.go        # X-Session-ID, X-Agent, X-App-Version
│       │   ├── fiber_server_hook.go          # Server start/stop lifecycle hook
│       │   ├── register_swagger.go           # Swagger UI registration
│       │   ├── rabbitmq_consumers.go         # Consumer registration + startup
│       │   └── rabbitmq_registry.go          # Consumer DI struct
│       ├── converter/
│       │   └── category_tree_converter.go    # App-specific JSON transformations
│       ├── bus/rabbitmq/
│       │   ├── config/
│       │   │   └── registry.go               # FX module wiring all consumers
│       │   ├── consumers/
│       │   │   ├── demo_consumer.go          # Demo consumer (queue: "demo")
│       │   │   └── demo2_consumer.go        # Demo2 consumer (queue: "demo2")
│       │   └── spec/
│       │       └── types.go                  # ConsumerSpec struct
│       ├── properties/
│       │   ├── middlewares_properties.go     # SSO config binding
│       │   ├── swagger_properties.go         # Swagger enabled flag
│       │   └── tls_properties.go            # TLS cert/key paths
│       ├── config/
│       │   ├── default.yml
│       │   ├── local.yml
│       │   ├── dev.yml
│       │   └── prod.yml
│       └── docs/
│           ├── docs.go       # Generated by swag
│           ├── swagger.json  # Generated by swag
│           └── swagger.yaml  # Generated by swag
├── go.work
├── go.work.sum
├── Makefile
└── README.md
```

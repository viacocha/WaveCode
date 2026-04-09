# 接口与服务设计

## 1. API 划分

### 1.1 api-gateway

接口：

1. `GET /healthz`
2. `GET /api/v1/transmissions`
3. `GET /api/v1/transmissions/{id}`
4. `POST /api/v1/transmissions`

### 1.2 record-service

接口：

1. `GET /healthz`
2. `GET /api/v1/records`
3. `GET /api/v1/records/{id}`

### 1.3 file-service

接口：

1. `GET /healthz`
2. `GET /api/v1/audio-assets/{id}`
3. `GET /api/v1/audio-stream/{id}`

### 1.4 audit-service

接口：

1. `GET /healthz`
2. `GET /api/v1/audit-logs`
3. `GET /api/v1/audit-logs/{id}`

## 2. 当前服务边界

1. `api-gateway` 负责写
2. `record-service` 负责记录查
3. `file-service` 负责文件查
4. `audit-service` 负责审计查

## 3. 后续演进方向

1. 将 `api-gateway` 的查询代理到 `record-service` / `file-service`
2. 把本地音频归档切换为 MinIO
3. 增加分页、条件过滤和鉴权

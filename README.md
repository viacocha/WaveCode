# WaveCode

WaveCode 是一套面向离线声学传输与联网归档的信息交换系统，包含终端和后台两大模块。

系统支持以下核心能力：

- A 端 Android 离线输入 100 位数字串并编码为音频
- 结合设备特征摘要生成可校验的结构化报文
- B 端 Ubuntu 通过内置麦克风接收音频并完成解码、纠错、校验
- B 端将音频原件、解码结果、审计信息上传后台
- 后台基于 Go 微服务提供归档、查询、审计和文件管理能力
- 高安能力基于 Rust FFI 实现，支持 SM2、SM3、CBOR Canonical 和声学编解码

## 项目概述

WaveCode 由三部分组成：

1. `terminal/wavecode-app`
   - Flutter 应用层
   - 面向 Android 和 Ubuntu/Linux
   - 包含 A 端发码、B 端接收、上传与结果展示能力

2. `terminal/wavecode-sdk`
   - 高安 SDK
   - 由 Rust 实现核心密码学、协议编解码、信道编码和声学算法
   - 通过 Dart FFI 暴露给 Flutter 调用

3. `backend`
   - Go 1.21 微服务后台
   - 提供接收、归档、查询、审计、对象存储管理能力
   - 默认对接 PostgreSQL、Redis、MinIO WORM

## 快速开始

### 1. 环境要求

- Flutter 3.19.x
- Dart 3.x
- Rust stable
- Go 1.21.x
- Docker / Docker Compose
- kubectl
- Make
- Git

### 2. 获取代码

```bash
git clone <your-repo-url> WaveCodeProj
cd WaveCodeProj
```

### 3. 初始化开发环境

```bash
./scripts/bootstrap/setup.sh
```

### 4. 启动本地基础设施

```bash
cd backend
make infra-up
```

### 5. 启动后台服务

```bash
cd backend
make run-gateway
make run-ingest
make run-record
make run-file
make run-audit
```

默认端口：

- `api-gateway`: `:8080`
- `record-service`: `:8082`
- `file-service`: `:8083`
- `audit-service`: `:8084`

### 6. 启动终端应用

```bash
cd terminal/wavecode-app
flutter pub get
flutter run -d linux
```

### 7. 基础验证

1. Flutter 应用可正常启动
2. Rust FFI 可正常加载
3. 后台服务可连接 PostgreSQL、Redis、MinIO
4. B 端可上传测试音频到后台
5. 后台可查询信息交换记录和音频元数据

### 8. 后台最小接口

启动服务后，可使用以下接口进行联调：

```text
api-gateway
GET  http://127.0.0.1:8080/healthz
GET  http://127.0.0.1:8080/api/v1/transmissions
GET  http://127.0.0.1:8080/api/v1/transmissions/{id}
POST http://127.0.0.1:8080/api/v1/transmissions

record-service
GET  http://127.0.0.1:8082/healthz
GET  http://127.0.0.1:8082/api/v1/records
GET  http://127.0.0.1:8082/api/v1/records/{id}

file-service
GET  http://127.0.0.1:8083/healthz
GET  http://127.0.0.1:8083/api/v1/audio-assets/{id}
GET  http://127.0.0.1:8083/api/v1/audio-stream/{id}

audit-service
GET  http://127.0.0.1:8084/healthz
GET  http://127.0.0.1:8084/api/v1/audit-logs
GET  http://127.0.0.1:8084/api/v1/audit-logs/{id}
```

上传示例：

```bash
curl -X POST http://127.0.0.1:8080/api/v1/transmissions \
  -F 'metadata={"session_id":"ES-20260408-01A3F9","protocol_version":1,"modulation_profile":1,"captured_at":"2026-04-08T10:00:00Z","decode_result":{"decode_status":"SUCCESS","verify_status":"PASS","confidence_score":0.97,"numeric_payload":"1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890","device_digest":"demo-digest","crc_passed":true,"signature_present":false,"signature_passed":false,"error_correction_count":0,"decoder_version":"b-0.1.0","error_code":""},"audio_meta":{"sample_rate":44100,"duration_ms":1000,"channels":1,"format":"wav","sha256":"demo"},"client_meta":{"client_id":"ubuntu-b-01","os_version":"Ubuntu","app_version":"0.1.0","mic_name":"built-in"}}' \
  -F audio_file=@sample.wav
```

默认情况下：

- 上传的音频和元数据会落到 `backend/data/ingest/`
- 结构化记录会写入 PostgreSQL
- `record-service` 从 PostgreSQL 查询报送记录
- `file-service` 从 PostgreSQL 查询音频元数据，并从本地归档目录读取音频内容

## 目录说明

```text
terminal/
  wavecode-app/     Flutter 应用层，承载 Android 和 Ubuntu 客户端
  wavecode-sdk/     高安 SDK，包含 Rust 核心与 Dart FFI 封装

backend/
  cmd/              微服务入口
  pkg/              后台共享库
  internal/         服务内部实现
  deploy/           Docker 和 Kubernetes 配置
  migrations/       数据库迁移

docs/
  architecture/     架构设计与时序图
  contracts/        协议契约与接口文档
  compliance/       合规与高安要求
  standards/        编码、提交、分支规范

scripts/
  bootstrap/        初始化脚本
  ci/               CI 校验脚本
  release/          构建与发布脚本
  tooling/          本地联调与样本生成脚本
  verify/           协议和样本校验脚本
```

## 贡献指南

1. 提交代码前同步协议与接口文档。
2. 涉及 `[高安]` 目录的改动，必须补充测试向量或校验样本。
3. 不要提交密钥、证书、原始音频和本地环境配置。
4. 新增微服务时，在 `backend/cmd` 增加入口，在 `backend/internal` 增加实现，在 `backend/pkg` 仅抽公共能力。
5. 新增终端能力时，页面逻辑放在 `wavecode-app`，核心算法放在 `wavecode-sdk`。
6. 所有接口变更必须同步更新 `docs/contracts` 和测试向量。

## 联调脚本

生成本地样本音频：

```bash
./scripts/tooling/generate-sample-wav.sh ./artifacts/sample.wav
```

执行端到端联调：

前提：`api-gateway`、`record-service`、`file-service` 已启动，PostgreSQL 已可用。

```bash
./scripts/tooling/run-e2e-demo.sh
```

脚本会自动完成：

1. 健康检查
2. 生成或复用样本 WAV
3. 上传报文
4. 查询网关详情
5. 查询记录服务详情
6. 查询文件服务元数据

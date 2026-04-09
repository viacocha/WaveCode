# 本地开发运行手册

## 启动顺序

1. 启动基础设施：PostgreSQL、Redis、MinIO
2. 启动后台服务
3. 启动终端应用

## 常用命令

```bash
cd backend
make infra-up
make run-gateway
```

# 技术路线

## 1. 技术栈

### 终端

1. Flutter 3.19
2. Dart 3.x
3. Rust FFI

### 后台

1. Go 1.21
2. Docker
3. Kubernetes

### 存储

1. PostgreSQL
2. Redis
3. MinIO WORM

### 协议与算法

1. SM2
2. SM3
3. CBOR Canonical
4. BCD100
5. CRC/FEC/交织
6. MFSK

## 2. 当前已落地

1. Go 微服务骨架
2. PostgreSQL 入库与查询
3. Rust workspace 骨架
4. Flutter 页面骨架
5. 协议 V1 文档

## 3. 下一阶段

1. 真实 BCD100 与 message 编解码
2. 真实 FFI 接口
3. Flutter 上传与查询联调
4. MinIO 替代本地文件归档
5. Redis 引入异步任务

## 4. 最终阶段

1. SM2/SM3 生产实现
2. 声学算法生产实现
3. 真实对象锁/WORM
4. 权限与审计加固
5. Kubernetes 部署完善

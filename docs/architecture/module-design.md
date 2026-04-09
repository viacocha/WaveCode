# 模块设计

## 1. 终端模块

### 1.1 wavecode-app

职责：

1. 页面与交互
2. 终端状态管理
3. 发码、接收、上传的业务流程编排
4. 通过 Dart 封装调用 wavecode-sdk

### 1.2 wavecode-sdk

职责：

1. 协议消息建模
2. 设备摘要
3. 摘要与签名
4. BCD 编码
5. 信道编码
6. 声学调制与解调
7. FFI 导出

## 2. 后台模块

### 2.1 api-gateway

职责：

1. 接收上传
2. 做参数校验
3. 写本地音频归档
4. 写 PostgreSQL
5. 自动执行数据库初始化脚本

### 2.2 record-service

职责：

1. 查询报送记录列表
2. 查询报送记录详情

### 2.3 file-service

职责：

1. 查询音频元数据
2. 输出音频流

### 2.4 audit-service

职责：

1. 查询审计记录
2. 支持按资源、操作者、动作过滤

## 3. 基础设施模块

1. PostgreSQL：结构化记录、音频元数据、审计日志
2. Redis：预留缓存与任务队列
3. MinIO WORM：预留正式音频归档

## 4. 依赖约束

1. `wavecode-app` 不依赖 Rust crate 内部实现
2. `wavecode-ffi` 只做导出
3. `backend/cmd` 不承载业务逻辑
4. `backend/internal` 不被外部直接依赖

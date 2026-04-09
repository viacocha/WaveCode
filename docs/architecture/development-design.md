# 开发设计说明

## 1. 开发原则

1. 先闭环，后增强
2. 先协议，后业务
3. 先本地联调，后平台化部署

## 2. 代码组织策略

### Flutter

1. `app/` 放应用启动与路由
2. `modules/` 按场景拆分
3. `shared/` 放公共组件和常量

### Rust

1. `wavecode-crypto` 放摘要和签名
2. `wavecode-codec` 放协议和 BCD
3. `wavecode-channel` 放 CRC/FEC/交织
4. `wavecode-acoustic` 放声学编解码
5. `wavecode-ffi` 放稳定导出层

### Go

1. `cmd/` 放服务入口
2. `internal/` 放服务实现
3. `pkg/` 放共享能力

## 3. 联调设计

1. 使用 `scripts/tooling/generate-sample-wav.sh` 生成测试音频
2. 使用 `scripts/tooling/run-e2e-demo.sh` 完成最小闭环
3. 使用 `scripts/verify/run-test-vectors.sh` 做静态检查

## 4. 已有联调能力

1. 上传接口
2. 记录查询接口
3. 音频元数据和音频流接口
4. 审计查询接口

## 5. 后续开发建议

1. 优先补 Rust 真实协议实现
2. 再补 Flutter 到后台的真实调用
3. 最后引入 MinIO、Redis 与 K8s 部署细节

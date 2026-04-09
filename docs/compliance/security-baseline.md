# 安全与合规基线

## 高安目录

以下目录属于 `[高安]` 范围：

- `terminal/wavecode-sdk/rust/crates/wavecode-crypto`
- `terminal/wavecode-sdk/rust/crates/wavecode-codec`
- `terminal/wavecode-sdk/rust/crates/wavecode-channel`
- `terminal/wavecode-sdk/rust/crates/wavecode-acoustic`
- `terminal/wavecode-sdk/rust/crates/wavecode-ffi`

## 基线要求

1. 设备特征只传摘要，不落原始敏感标识。
2. 音频原件存储在支持 WORM 的对象存储中。
3. 关键接口必须保留审计日志。
4. 协议变更必须同步更新测试向量。

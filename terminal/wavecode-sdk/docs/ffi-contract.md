# FFI 合同说明

## 目标

为 Flutter 提供统一、高安、稳定的 FFI 入口。

## 约束

1. Dart 只依赖 `wavecode-ffi` 导出的稳定符号。
2. Rust 内部 crate 变更不得直接影响 Dart 层。
3. 涉及协议字段变更必须同步更新测试向量。

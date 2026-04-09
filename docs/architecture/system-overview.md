# 系统总览

## 架构目标

WaveCode 面向离线声学传输与联网归档的信息交换场景，分为：

1. A 端 Android 离线发码
2. B 端 Ubuntu 录音接收与上传
3. Go 微服务后台归档与审计

## 模块边界

- `terminal/wavecode-app` 只负责 UI 和应用编排
- `terminal/wavecode-sdk` 负责高安和音频算法
- `backend` 负责接收、存储、查询、审计

## 关键依赖约束

- Flutter 不直接依赖 Rust crate 内部细节，只依赖 FFI 导出
- `backend/cmd` 只放服务入口
- `backend/pkg` 只放共享能力
- `[高安]` 模块必须单独评审

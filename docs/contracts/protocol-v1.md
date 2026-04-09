# WaveCode Protocol V1

## 1. 文档目标

本协议用于约束 WaveCode 终端与后台之间的信息交换格式，统一以下内容：

- A 端离线发码消息结构
- B 端解码结果结构
- 后台上传与查询接口字段
- 校验规则、状态枚举、错误码

本版协议仅覆盖“100 位数字串 + 设备摘要”的基础场景。

## 2. 协议分层

1. 业务层
   - 100 位数字串
   - 设备摘要
   - 会话标识
2. 消息层
   - `WaveCodeMessage` 结构
   - Canonical CBOR 编码
3. 信道层
   - 长度字段
   - CRC32
   - FEC
   - 交织
4. 声学层
   - 前导码
   - 同步字
   - 调制参数

## 3. 版本信息

- `protocol_version = 1`
- `device_profile_version = dpv1`
- `payload_type = 1` 表示 `NUMERIC100`
- `payload_encoding = 1` 表示 `BCD100`
- `payload_hash_alg = 1` 表示 `SM3`
- `signature_alg = 1` 表示 `SM2`

## 4. WaveCodeMessage

| 字段名 | Key | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| version | v | uint | 是 | 协议版本 |
| session_id | sid | text | 是 | 会话编号 |
| timestamp | ts | int64 | 是 | Unix 秒级时间戳 |
| device_profile_version | dpv | text | 是 | 设备摘要规则版本 |
| sender_device_digest | dd | bytes | 是 | 32 字节设备摘要 |
| payload_type | pt | uint | 是 | 负载类型 |
| payload_encoding | pe | uint | 是 | 负载编码方式 |
| payload_data | pd | bytes | 是 | 50 字节 BCD 数据 |
| payload_hash_alg | ha | uint | 是 | 摘要算法 |
| payload_hash | ph | bytes | 是 | 32 字节摘要 |
| signature_alg | sa | uint | 否 | 签名算法 |
| signature | sig | bytes | 否 | 签名值 |

## 5. 状态枚举

### decode_status

- `SUCCESS`
- `FAILED`

### verify_status

- `PASS`
- `NO_SIGNATURE`
- `SIGNATURE_FAILED`
- `HASH_FAILED`
- `UNSUPPORTED_VERSION`
- `NOT_APPLICABLE`

### record_status

- `RECEIVED`
- `AUDIO_STORED`
- `DECODED`
- `VERIFIED`
- `ARCHIVED`
- `FAILED`

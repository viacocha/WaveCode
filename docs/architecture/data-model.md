# 数据模型设计

## 1. 设计目标

数据模型用于支撑：

1. 一次信息交换记录
2. 音频原件与元数据关联
3. 解码与校验结果持久化
4. 审计查询

## 2. 核心表

### 2.1 transmission_record

作用：

1. 保存一条报送主记录

关键字段：

1. `transmission_id`
2. `session_id`
3. `protocol_version`
4. `modulation_profile`
5. `device_digest`
6. `numeric_payload`
7. `decode_status`
8. `verify_status`
9. `confidence_score`
10. `record_status`

### 2.2 audio_asset

作用：

1. 保存音频归档信息

关键字段：

1. `audio_asset_id`
2. `transmission_id`
3. `object_key`
4. `bucket_name`
5. `file_name`
6. `content_type`
7. `file_size`
8. `duration_ms`
9. `sample_rate`
10. `channels`
11. `sha256`

### 2.3 decode_detail

作用：

1. 保存解码质量与校验信息

关键字段：

1. `transmission_id`
2. `crc_passed`
3. `signature_present`
4. `signature_passed`
5. `error_correction_count`
6. `decoder_version`
7. `error_code`
8. `runtime_meta`

### 2.4 audit_log

作用：

1. 保存上传与访问审计

关键字段：

1. `audit_id`
2. `actor`
3. `action`
4. `resource_type`
5. `resource_id`
6. `result`
7. `detail`
8. `created_at`

## 3. 关系说明

1. `transmission_record` 与 `audio_asset` 为一对一或一对多扩展关系
2. `transmission_record` 与 `decode_detail` 为一对一关系
3. `audit_log` 通过 `resource_type + resource_id` 关联业务对象

# 时序与流程

## 1. 主流程

1. A 输入 100 位数字串
2. A 生成 `WaveCodeMessage`
3. A 将消息编码为音频并播放
4. B 录音、同步、解调、纠错
5. B 恢复数字串和设备摘要
6. B 上传音频与元数据
7. 后台写库、归档并生成审计记录

## 2. A 端内部流程

1. 输入校验
2. 设备摘要生成
3. BCD 编码
4. CBOR Canonical 编码
5. payload hash 计算
6. 可选 SM2 签名
7. CRC/FEC/交织
8. 声学调制
9. 播放

## 3. B 端内部流程

1. 录音
2. 带通滤波
3. 前导码检测
4. 同步与频偏修正
5. MFSK 解调
6. 去交织与纠错
7. CRC 校验
8. 解析消息
9. 可选验签
10. 上传

## 4. 后台流程

### 4.1 上传流程

1. 接收 multipart 请求
2. 解析 `metadata`
3. 校验协议版本与核心字段
4. 保存音频到本地归档目录
5. 写 `transmission_record`
6. 写 `audio_asset`
7. 写 `decode_detail`
8. 写 `audit_log`

### 4.2 查询流程

1. record-service 读取 `transmission_record`
2. file-service 读取 `audio_asset`
3. audit-service 读取 `audit_log`

## 5. 异常处理流程

1. CRC 失败：不进入消息解析
2. metadata 缺失：上传接口直接拒绝
3. 音频为空：上传接口直接拒绝
4. 数据库不可用：服务 healthz 降级为失败

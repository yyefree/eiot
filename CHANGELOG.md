# 更新日志

本项目的所有重要变更记录在此文件中，版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [v1.0.1] - 2026-12-14

### 修复

- 统一修复其余四个模型的 `Enabled` 字段 `default:true` 陷阱：`Scene`（场景）、`AlertRule`（告警规则）、`DataFlow`（数据流转）、`ProtocolGateway`（协议网关）改为 `not null;default:false`。此前以禁用状态创建时，GORM 会跳过零值，写入被数据库默认值覆盖为 `true`，导致本应关闭的实体实际处于启用状态。各创建入口（`CreateScene` / `CreateAlertRule` / `CreateDataFlow` / `CreateProtocolGateway`）本就显式置为 `true`，业务默认行为不变。
- 新增回归测试 `enabled_flag_test.go`，覆盖四个模型的禁用状态持久化与创建入口的启用默认值。

### 工程化

- 从仓库与历史提交中移除误提交的 17.4MB 已编译二进制 `deploy/eiot-server`，并加入 `.gitignore`。

## [v1.0.0] - 2026-12-14

首个正式发布版本，覆盖「设备接入 → 数据采集 → 状态监控 → 控制下发 → 设备共享 → 移动端管理 → 规则引擎 → 配网 → 网关子设备 → 数据流转」完整闭环。

### 新增

- **物模型与产品体系**：产品即物模型，属性 / 事件 / 服务三要素一体化，兼容阿里云飞燕 Topic 体系与 Alink JSON。
- **设备接入与管理**：设备注册、密钥与三元组、在线状态、批量导入、设备影子（期望值 / 上报值同步与离线指令下发）。
- **MQTT 接入**：基于 EMQX 的标准 Topic 路由，支持设备上下线事件、属性上报、事件上报、服务调用。
- **规则引擎**：属性 / 事件 / 定时触发，控制、服务、场景、通知、Webhook 五类动作，规则缓存与热失效。
- **场景联动与数据流转**：可视化规则配置，支持 SQL / 重发布 / 转发 / HTTP 目标类型。
- **配网管理**：BLE / SoftAP / 扫码 / 零配，PIN 码与二维码生成，配网记录全生命周期。
- **网关与子设备**：网关-子设备拓扑维护、批量添加移除、状态同步。
- **多协议网关**：CoAP / HTTP / Modbus 接入配置与协议映射。
- **设备诊断与监控**：连接性、性能、固件、安全诊断，在线时长 / 消息量 / 错误率 / 延迟统计。
- **多租户与设备共享**：严格数据隔离，跨用户授权仅通过设备共享机制。
- **Web 管理后台**：Vue 3 + Vite + Element Plus，全响应式，产品级移动端 UI 支持拖拽生成。
- **移动端 App**：Flutter 单代码库支持 Android / iOS，含设备控制、场景、消息与个人中心。
- **部署方案**：Docker Compose 一键拉起（MySQL / Redis / EMQX / TDengine / 后端 / 前端 + nginx）。

### 修复

- 修正 `go.mod` 中错误的 `replace gorm.io/driver/sqlite => modernc.org/sqlite` 指令，该指令导致单元测试无法编译。
- 补齐 `go.mod` 缺失的直接依赖（MQTT 客户端、WebSocket、go-redis v9），此前需联网时由工具链自动推断。
- 单元测试改用纯 Go 的 `github.com/glebarez/sqlite` 驱动，无需 CGO，可在任意平台直接 `go test ./...`。
- 修复规则 `Enabled` 字段的 `default:true` 标签导致「创建时置为禁用」被数据库默认值覆盖、禁用规则仍被规则引擎加载的问题。

### 工程化

- 新增 GitHub Actions CI：后端 `build` / `vet` / `race test` / `go mod tidy` 校验，前端 `npm ci` + 生产构建。
- 新增 `CONTRIBUTING.md`、`SECURITY.md`、`CHANGELOG.md`。
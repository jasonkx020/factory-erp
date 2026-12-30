# 管理端交付边界（ADMIN_DELIVERY）

对齐员工 App 的 [`mobile/DELIVERY.md`](../mobile/DELIVERY.md)。默认产品面为 **50–200 人木薯粗加工厂 · plan=lean**。

## 范围内（lean 默认）

| 能力 | 说明 |
|------|------|
| 产线闭环 | **App：过磅 → 溯源进入生产 → 工人领料 → 仓管复磅 → 退库/下道/入库 → 主任确认结束**；Admin：工序在制、溯源生产、领料台账、工序流水、**产量日结**（锁定量并同步 ERP，不发薪）。现场录入仅 App。工艺流程与过磅流程编排共用同一套 Admin 画布 |
| 数据血缘 | 层层有父单；库存改动走统一过账；确认结束前物料必须退净或转下道；`GET /production/lineage` 上下可查 |
| 库存口径 | **可用** = on_hand − reservation；**可售**仅成品仓；原料按板领料；WIP 以 `pd_process_issue` 为准；发货 `assertSellableShip` + `PostStockMove`；旧 `AfterReportWork` 旁路不计经营量。已过账流水作废时另开冲销单并回滚结存。工序利用率以溯源级 `pd_trace_process_yield` 为准，板级出成表停写 |
| 销售 CRM 与出货 | lean 含客户档案、导入/分配/保护/公海、跟进、商机、任务提醒，以及销售订单、预发货、发货、出厂结算；发货扣库存走 `PostStockMove` |
| lean IA | 工作台「精简五组」：原料入厂 / 生产过站 / 库存成品 / 销售出货 / 人财看数；老板驾驶舱四指标（入厂/在制/可售/待付）可下钻 |
| 原料收购 | 同产品能力包：**App「供应商录入」+过磅+入厂**（个人/企业 KYC）；单据挂 `supplier_id`；Admin「供应商录入」查补去重、「农户结算」核价支付。微信扫码自建档为后续可选，本期不做 |
| 采购任务 | **Admin 下发今日目标**（物料/数量/负责人/截止；可选供应商，填了则过磅直接绑定）；**App 收货·任务** 去过磅/认领/完成。未指定供应商时现场过磅须补填。不自动累计过磅量 |
| 证件 OCR | 可插拔：`ocr.enabled` + `provider=mock|baidu`；接口 `POST /hr/id-card/ocr`、`/purchase/ocr/id-card`、`/purchase/ocr/business-license`。未配置返回 `OCR_NOT_CONFIGURED`（App 手填）。百度密钥：`ocr.baidu` 或 `ERP_OCR_BAIDU_API_KEY` / `ERP_OCR_BAIDU_SECRET_KEY` |
| 磅显 OCR | `POST /purchase/ocr/scale` 只写草稿和原图证据；未配置或提供方不支持磅显时返回 `OCR_NOT_CONFIGURED`。人工确认走 `POST /purchase/weigh-tickets/{id}/ocr-confirm`。详情回读 `ocr_draft_json` |
| 结算发薪 | 农户结算、工序工价、工资批量/薪酬核算、工人档案。临时工可计件日结或按出勤日工资 |
| 基本账 | 资金账户/流水/核单/科目/凭证/**发票**/月结/报表；业务确认同步写流水+简易凭证 |
| 税务辅助 | 纳税人档案（小规模/一般）、进销项发票拆税过账、增值税台账/申报工作底稿导出、票账核对（**辅助填报电子税务局，非税局认证开票软件**；不对接税控/数电票 API） |
| 人事开户 | **员工档案**（新建=完整入职表单→草稿→确认开户；无独立「入职登记」菜单）、公司架构、角色管理。用工类型含临时工，可设计件或按天 |
| 考勤围栏 | **打卡范围**（高德多边形）；App/Admin 正常打卡须在围栏内，补卡可绕过；基础设置填高德 Key |
| 看板 | 老板驾驶舱 |
| 系统 | 登录控制、基础设置、操作日志、集成同步 |
| 监控运维 | `/api/v1/health`、`/ready`、`/live`、`/metrics` |

范围内菜单由 [`deliveryOnline.ts`](../web/packages/shared/src/constants/deliveryOnline.ts) 按租户 **plan** 过滤：

- **lean**：仅 `LEAN_ONLINE` 白名单（销售 CRM + 出货闭环等）。生产管理含工艺配置（工序定义、工艺流程、产线班次：多日/自动开工、沿用上一班花名册，仅当天开工中可领料）与现场台账（工序在制、溯源生产、领料台账、工序流水、产量日结）；专用页路径**不**绕过可见性
- **full**：`LEAN_ONLINE ∪ FULL_EXTRA`（种植/BOM 类、厚人事、工单中心、自定义菜单等）
- **现场录入仅 App**：`FIELD_INPUT_APP_ONLY` 含过磅收货、**供应商录入**、仓管待入库——Admin 不做排队建档/现场建单

## 多租户 / 单端口

运维细则见 **[SaaS多租户运维.md](./SaaS多租户运维.md)**。

- 登录需 `tenant_code`（演示：`demo`）+ `login_name` + `password`；JWT 含 `tenant_id` / `tenant_code` / `tenant_plan`
- 子域：`{code}.<saas.base_domain>` 或 `*.localhost` 可自动解析租户编码（也可 `X-Tenant-Code`）
- 平台控制台：Admin `/platform/login`（`platform` / `platform123`）→ `/platform/tenants` 开通/改套餐/席位/到期/续期/停用（**订阅台账，无支付**）
- **只跑单端口** `runtime.role: combined`（`:18080`）；Admin/App 全部走 `/api/v1`，不起 mes-api
- 运营助手只读：`/api/v1/ops/health|alerts|daily-brief`（**建议非凭证**，不写账）

## 范围外（lean 不渲染）

- 种植全域、BOM/MRP/委外、固定资产、询价/合同/锁价等销售厚模块、审批大域、学堂/知识库、外币/小程序壳、系统自定义菜单公式
- 客户自助 Web
- AI 自动过账 / 发薪

## 已知限制

- 生产环境必须：`seed.demo: false`、强 `jwt.secret` / `ERP_JWT_SECRET`（≥16 且非占位符）、收紧 CORS；`/_debug/routes` 仅 demo 且需 sys_admin
- 已月结期间禁止凭证录入/过账；借贷不平衡不可过账；核销行金额不可超额
- MQTT 异常、DB 探活失败会写入 `[ALERT]` 日志（见 `internal/alert`）
- 库存改动：域写与 `int_outbox` 同事务；投递失败返回 `SYNC_PENDING`（已入队、可幂等重试）；死信/积压见 `/ops/alerts` 与「集成同步」页；**禁止手改 `inv_balance`**
- 操作审计：`sys_operation_log` 写失败时追加 `data/logs/audit-fallback.log`（或 `ERP_AUDIT_FALLBACK_PATH`）并 `[ALERT] audit_db`
- 故障矩阵与重放步骤见 [MES-ERP同步运维.md](./MES-ERP同步运维.md) 第 7 节
- **升级必须打在 API 实际 DSN 上**（`configs/erp.dev.yaml` 常为 `192.168.1.116`，勿只升本机 `127.0.0.1`）；改名后可用 `.\scripts\Check-SchemaDrift.ps1` 自检 `inv_board_code` / mes·public 漂移

## 运维手册要点

### 健康与指标

```bash
curl -s http://127.0.0.1:18080/api/v1/live
curl -s http://127.0.0.1:18080/api/v1/ready
curl -s http://127.0.0.1:18080/api/v1/health
curl -s http://127.0.0.1:18080/api/v1/metrics
```

### Docker 部署

```bash
# 必须设置强 JWT
export ERP_JWT_SECRET='replace-with-strong-secret-16+'
docker compose up -d
```

### 演示登录

- 租户：`demo` · 账号：`admin` / `admin123`（Admin `/login`）
- 平台超管：浏览器 `/platform/login` 或 `POST /api/v1/platform/auth/login` · `platform` / `platform123`
- 迁移：`.\scripts\db-migrate.ps1 upgrade --all`（含 `v1.0.29` 租户、`v1.0.30` 订阅字段）

# SaaS 多租户运维（控制台 · 订阅台账 · 子域）

面向平台运营与运维。产品交付边界见 [ADMIN_DELIVERY.md](./ADMIN_DELIVERY.md)；厂内用户手册见 [用户使用手册.md](./用户使用手册.md)。

## 1. 角色

| 角色 | 入口 | 账号（演示） | 能力 |
|------|------|--------------|------|
| 平台超管 | Admin `/platform/login` 或 `POST /api/v1/platform/auth/login` | `platform` / `platform123` | 开通/改套餐/席位/到期/续期/停用租户 |
| 租户业主管理员 | Admin `/login` + `tenant_code` | 租户 `demo`：`admin` / `admin123` | 本厂业务；不可管其他租户 |
| 员工 App | Flutter 登录 | 同上租户 + 现场账号 | 现场过磅/过站；需填 `tenant_code` |

平台 JWT（`user_type=platform`）与厂内 token **分 key 存储**，互不串用。

## 2. 平台控制台（Admin UI）

1. 浏览器打开管理端，厂内登录页底部点「平台控制台」，或直达 `/platform/login`。
2. 登录后进入 `/platform/tenants`：
   - **开通租户**：编码、名称、`plan=lean|full`、业主账号密码、席位、计费周期、可选到期日、演示种子。
   - **编辑**：改套餐、席位、周期、到期日、到期自动停用、备注。
   - **续期**：延长 `expires_at`（1 月 / 1 年），并置为 `active`。
   - **停用 / 启用**：改 `status`。

> 计费为**订阅台账**，不接微信/支付宝/Stripe。

## 3. 订阅字段（`saas_tenant`）

| 字段 | 说明 |
|------|------|
| `plan` | `lean`（默认精简菜单）/ `full` |
| `status` | `active` / `suspended` |
| `seat_limit` | 席位上限（台账，默认 50） |
| `billing_cycle` | `monthly` / `yearly` / `manual` |
| `subscribed_at` / `expires_at` | 开通/到期；`expires_at` 空 = 不过期 |
| `auto_suspend` | `1` 时到期登录返回 `TENANT_SUSPENDED` 并可写回 `suspended` |

迁移：`migrations/erp/upgrades/v1.0.29_saas_tenant.sql`、`v1.0.30_saas_subscription.sql`。

```powershell
.\scripts\db-migrate.ps1 upgrade --all
```

## 4. 平台 API（摘要）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/platform/auth/login` | 平台登录（无需厂内 JWT） |
| GET | `/api/v1/platform/tenants` | 列表（需平台 JWT） |
| POST | `/api/v1/platform/tenants` | 开通 |
| GET/PUT | `/api/v1/platform/tenants/:id` | 详情 / 更新订阅 |
| POST | `/api/v1/platform/tenants/:id/suspend` | 停用 |
| POST | `/api/v1/platform/tenants/:id/activate` | 启用 |
| POST | `/api/v1/platform/tenants/:id/renew` | body：`{"months":1}` 或 `{"days":30}` |
| POST | `/api/v1/platform/seed/demo` | 确保演示租户 |

厂内登录：

```http
POST /api/v1/auth/login
Content-Type: application/json

{"tenant_code":"demo","login_name":"admin","password":"admin123","client_type":"admin"}
```

解析顺序：`body.tenant_code` → `X-Tenant-Code` → Host 子域 → 配置 `saas.default_tenant`（demo 环境常为 `demo`）。

## 5. 子域自动解析

配置（[`configs/erp.dev.yaml`](../configs/erp.dev.yaml)）：

```yaml
saas:
  base_domain: "example.com"   # 生产填真实根域；空则仍允许 *.localhost
  default_tenant: "demo"       # 开发兜底；生产可置空强制必填
```

环境变量：`ERP_SAAS_BASE_DOMAIN`、`ERP_SAAS_DEFAULT_TENANT`。

| Host 示例 | 解析结果 |
|-----------|----------|
| `plant_a.example.com` | `plant_a` |
| `demo.localhost` | `demo` |
| `www.example.com` / 纯 IP / `localhost` | 不解析（走 body / 默认） |

Admin / Portal 登录页若检测到子域，会预填并锁定租户编码。

## 6. 菜单与套餐

- 侧栏可见性：[`deliveryOnline.ts`](../web/packages/shared/src/constants/deliveryOnline.ts) 的 `isMenuVisibleForPlan`（**专用页不绕过** plan）。
- `lean`：小厂闭环白名单；`full`：白名单 + `FULL_EXTRA`。
- **原料收购**（农户过磅闭环）与工业品供应商采购同属「采购管理」域、同一租户；**不**单独开「过磅采购」产品或独立部署。侧栏分组「原料 · 档案与结算（后台）」= 查档/结算；建档与过磅在 App。
- `FIELD_INPUT_APP_ONLY`：过磅收货、供应商录入、仓管待入库——现场主路径在 App；微信扫码自建档为后续路线，本期不交付。

## 7. 单端口

- 默认 `runtime.role: combined`，公网只开 `:18080`。
- App/Admin 只配 `API_BASE`（`:18080` combined）；不起 mes-api、不配 `MES_BASE`。

## 8. 验收清单

- [ ] 平台登录控制台可开通租户并续期/停用
- [ ] 厂内 `tenant_code` 登录成功；停用/过期返回 `TENANT_SUSPENDED`
- [ ] 子域或 `X-Tenant-Code` 能解析租户
- [ ] lean 侧栏无种植/BOM/销售大域等入口
- [ ] `go run ./cmd/erp-db validate` 通过

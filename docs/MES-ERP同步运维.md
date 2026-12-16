# MES 与 ERP 同步运维

面向值班和运维：两个进程之间的库存、计件、农户结算如何投递，失败后去哪里看、怎么重放、怎么对账。  
不使用外部消息队列。MES 在业务提交时写入 `int_outbox`，后台再调用 ERP 集成接口。同一个幂等键在 ERP 只入账一次。

配套：[PostgreSQL运维手册.md](PostgreSQL运维手册.md)、[openapi-integration.yaml](openapi-integration.yaml)。

| 项 | 开发约定 |
|----|----------|
| ERP 进程 | `cmd/erp-api`，`configs/erp.dev.yaml`，`:18080`，`runtime.role: erp` |
| MES 进程 | `cmd/mes-api`，`configs/mes.dev.yaml`，`:18081`，`runtime.role: mes` |
| 合并进程 | `runtime.role` 为空或 `combined` 时一个进程同时提供两端，仍然走 outbox |
| 服务令牌 | 两边 `integration.service_token` 必须相同。请求头 `X-Integration-Token` |
| ERP 对端 | MES 配置 `integration.peer_base`，开发为 `http://127.0.0.1:18080/api/v1` |
| MES 对端 | ERP 配置 `integration.peer_base`，开发为 `http://127.0.0.1:18081/api/v1` |
| JWT | 两边 `jwt.secret` 必须相同。登录在 ERP，同一令牌访问 MES |
| 账务库 | ERP 的 `database.dsn`，表在 `public`。`deploy/postgresql/config.ini` 的库名是 `erp_factory` |
| 执行库 | 同一个 `erp_factory` 的 schema `mes`。MES 的 `database.dsn` 带 `search_path=mes,public`。`int_outbox` 在 `mes` |
| 入账连接 | `integration.erp_dsn` 指向同一库，且不带 `search_path`，避免把流水写进 `mes` |
| 管理页 | 管理端「系统管理 → 运维 → 集成同步」，地址 `/system/integration-sync`。接口走 MES |

库和 schema 的安装步骤见 [PostgreSQL运维手册.md](PostgreSQL运维手册.md) 第 3.6 节。下面只列和投递有关的对象：

| 位置 | 对象 | 谁写 |
|------|------|------|
| `mes.int_outbox` | 待投递、死信、已发送 | `mes-api` 或 `combined` |
| `mes` 执行表 | 过站、过磅、板码、计件汇总等 | MES |
| `public.int_stock_move` | 库存幂等行，`txn_id` 指向流水 | ERP |
| `public.int_piecework_entry` | 计件幂等行 | ERP |
| `public.int_farmer_receipt` | 农户结算幂等行 | ERP |
| `public.inv_stock_txn` / `inv_balance` | 库存流水与结存 | ERP |
| `public.wf_task` | 死信待办，`event_key=integration.dead` | ERP 库，由 MES 投递失败时写入 |

查 MES 队列前先：

```sql
SET search_path TO mes, public;
```

---

## 1. 正常路径

```text
现场单据提交
    → 同一数据库事务写入业务表和 int_outbox（status=pending）
    → 提交成功后立即投递一次
    → ERP 写入库存流水 / 计件 / 农户结算，并写入幂等行
    → outbox 标为 sent，记下 remote_id
```

投递进程只在 `mes`、`combined` 或未填角色时启动。`role: erp` 不投递。  
后台每 2 秒领取到期的 `pending` 行（`FOR UPDATE SKIP LOCKED`）。  
卡在 `sending` 超过 2 分钟的行会回到 `pending`。

失败退避：第 1 次 2 秒，第 2 次 8 秒，第 3 次 30 秒，第 4 次 2 分钟，之后 10 分钟。第 8 次标为 `dead`。

---

## 2. 启动与升级顺序

### 2.1 库与 schema

1. 备份数据库（见 PostgreSQL 手册）。
2. 对 ERP 库执行增量，至少包含 `v1.0.27`（给 `int_stock_move`、`int_farmer_receipt` 补 `id`，给 `inv_stock_txn_line` 补 `batch_no`）：

```powershell
cd D:\workplace\source\factory-erp
$env:ERP_DATABASE_DSN = "postgres://erp:密码@主机:5432/erp_factory?sslmode=disable"
go run ./cmd/erp-db status
go run ./cmd/erp-db upgrade --all
```

3. 首次部署或本机新建库后，建立 schema `mes` 并拷入执行表（账号不能建库时会自动落到同一库的 `mes`）：

```powershell
go run ./cmd/erp-db split-mes --dsn $env:ERP_DATABASE_DSN --source-dsn $env:ERP_DATABASE_DSN
```

### 2.2 启动 MES（开发）

默认配置：`configs/mes.dev.yaml`（端口 `:18081`）。也可用环境变量 `MES_CONFIG` 指定配置文件。

1. 确认 `mes.dev.yaml` 与 `erp.dev.yaml` 中 `jwt.secret`、`integration.service_token` 相同；MES 的 `peer_base` 指向 ERP（开发为 `http://127.0.0.1:18080/api/v1`）；MES 的 `database.dsn` 带 `search_path=mes,public`，`integration.erp_dsn` 不带该参数。
2. **先启动 ERP，再启动 MES**（两个终端）：

```powershell
cd D:\workplace\source\factory-erp
go run ./cmd/erp-api -config configs/erp.dev.yaml
```

```powershell
cd D:\workplace\source\factory-erp
go run ./cmd/mes-api -config configs/mes.dev.yaml
# 或：$env:MES_CONFIG = "configs/mes.dev.yaml"; go run ./cmd/mes-api
```

3. 健康检查：

```powershell
curl http://127.0.0.1:18080/api/v1/live
curl http://127.0.0.1:18081/api/v1/live
```

4. MES 启动时会 `CREATE TABLE IF NOT EXISTS int_outbox`，不要求单独再跑一遍 MES 迁移才能起来。打开管理端「系统管理 → 运维 → 集成同步」。待投递应能在数秒内变成已入账；长期停留在待投递，按第 5 节排查。

当前 `mes.dev.yaml` 示例连 `192.168.1.116`。若改用本机 `deploy/postgresql`，把 DSN 主机改成 `127.0.0.1`，并保留 `search_path=mes,public`。

生产配置保持 `init_schema: false`。不要用开发种子初始化生产库。

---

## 3. 状态与幂等键

| 状态 | 含义 | 值班动作 |
|------|------|----------|
| `pending` | 未入账，等待或退避中 | 看 `last_error` 和 `next_retry_at`。ERP 恢复后会自动补 |
| `sending` | 正在投递 | 超过 2 分钟仍不变，查进程是否卡住，一般会自动回到 pending |
| `sent` | ERP 已入账 | `remote_id` 是库存流水、计件行或结算单 ID |
| `dead` | 已失败 8 次 | 财务、仓管待办里有「集成死信」。修原因后在管理页重放 |
| `last_error=mismatch` | 对账发现 ERP 没有这条已发送记录，已重新入队 | 可重放。若反复出现，查 ERP 库是否被还原到旧备份 |

重放只接受 `dead`、`pending`，以及 `last_error=mismatch`。已入账的行不能重放，避免误操作。重放不更换幂等键。

| 业务 | 幂等键 | ERP 落点 |
|------|--------|----------|
| 过站出库 | `issue-out:{过站单ID}` | `int_stock_move` → `inv_stock_txn` |
| 板码扣减 | `board-take:{过站单ID}:{板ID}` | 同上 |
| 关板 | `board-close:{板ID}` | 同上，并清该板结存 |
| 过磅分批入库 | `weigh-in:{过磅单ID}:{本批首板ID}` | 同上 |
| 入库损耗 | `weigh-loss:{过磅单ID}` | 同上 |
| 完工入库 | `produce-in:{板ID}` | 同上 |
| 工序损耗 | `process-loss:{报工单ID}` | 同上 |
| 板码回收 | `box-recycle:{流水ID}` | 同上 |
| 板码销毁 | `box-destroy:{板ID}` | 同上 |
| 流程自动库存 | `flow-stock:{板ID}:{单据类型}` | 同上 |
| 计件日结 | `DAY:{日期}:I{过站单ID}` | `int_piecework_entry` |
| 农户结算 | `weigh-{过磅单ID}` | `int_farmer_receipt` → `pur_farmer_settlement` |

计件日结若投递失败，接口返回 `LEDGER_PENDING`，并带上未同步的过站单。本地公斤数已经记下，outbox 会继续重试，不要把接口失败当成“没日结”再人工加一笔。

**计件 ≠ 发薪：** MES「产量日结」只锁定事实并写入 `int_piecework_entry`。ERP「工资批量」按日或按月生成工资单时，计件金额 **SUM(`int_piecework_entry`)**；MES 侧 `.../piecework-summaries/:id/pay` 已关闭，勿再做单笔劳动支付。

---

## 4. 管理端与接口

页面每行最多 200 条，顶部数字是全表计数：待投递、投递中、差异、死信。

这些接口在 **MES**（开发环境管理端前缀 `/mes-api/v1`），使用登录用户，不使用集成令牌。系统管理员、财务、仓管、管理员，或权限「系统管理:集成同步:查看 / 编辑」可访问。

| 方法 | 路径 | 作用 |
|------|------|------|
| GET | `/api/v1/integration/outbox?status=` | 列表。`status` 可省略，或为 `pending` / `sending` / `sent` / `dead` / `mismatch` |
| POST | `/api/v1/integration/outbox/{id}/replay` | 重放。返回当时的 `status`、`attempts`、`last_error`、`remote_id` |
| POST | `/api/v1/integration/reconcile` | 立即对账并再投递一轮 |

对账结果：

| 字段 | 含义 |
|------|------|
| `checked` | 近 2 日状态为 `sent` 的条数 |
| `missing` | ERP 查无此键、已改回 `pending` 的条数 |
| `pending_old` | 创建超过 10 分钟仍为 `pending` 的条数 |
| `dead` | 当前死信条数 |

进程启动后每 24 小时自动对账一次。重启会重新计时，所以值班日切请在管理页点一次「立即对账」，不要只依赖自动任务。

ERP 侧对账查询（服务令牌，不是登录用户）：

```http
POST /api/v1/integration/inbox-exists
X-Integration-Token: <service_token>

{"keys":["issue-out:12","DAY:2026-12-07:I3"]}
```

`data.items[].exists` 为真表示 ERP 已有幂等行。

死信待办写在 ERP 库 `wf_task`：`event_key=integration.dead`，`to_role` 为 `finance` 和 `warehouse`。同一条死信对同一角色只写一次。

---

## 5. 故障处理

**待投递一直增加，`last_error` 含连接失败或超时**

1. 看 MES 日志里的 ERP 地址是否就是正在跑的 `erp-api`。
2. 在 MES 所在机器访问 `http://<erp>/api/v1/live`。
3. 核对两边 `service_token`。令牌不对会一直失败，第 8 次进入死信。
4. ERP 恢复后无需改键，刷新管理页或等下一轮退避。

**`last_error` 含 `column ... does not exist` 或 `INSUFFICIENT_STOCK`**

这是 ERP 库结构或结存问题，重试不会自己好。

1. `erp-db status` 确认已应用到 `v1.0.27`。
2. 结存不足要先查 `inv_balance` 与对应板码，补数据或确认业务是否多扣，再重放死信。
3. 不要直接删 `int_stock_move` 后再改键重推，否则会多出一张库存流水。

**业务单据已成功，账上没有**

1. 用幂等键在 MES 查 `int_outbox`。有行就按状态重放或等待。
2. 没有行：该笔没有进队列。把单据 ID、时间和操作人记下来交给研发，不要在 ERP 手工补一张同业务流水后再等自动投递，否则可能重复。
3. 对账只覆盖近 2 日且曾经 `sent` 的行，以及超过 10 分钟的 `pending`。它发现不了“单据有、outbox 没有”。

**ERP 用备份恢复过**

MES 里可能仍是 `sent`，ERP 幂等行已经没了。点「立即对账」。`missing` 大于 0 的行会回到待投递并自动补账，键不变。

**重放后仍是 pending / dead**

看返回的 `last_error`。先排除 ERP 不可用、令牌、表结构、库存不足，再重放。连续重放不会新开单据。

**计件日结提示 `LEDGER_PENDING`**

产量日结数据已保存。在集成同步里按键 `DAY:` 过滤，确认最终变为 `sent`。不要重复日结，也不要在 MES 里发薪；发薪到 ERP 工资单。

---

## 6. 值班 SQL

在 MES 库执行（若使用 schema `mes`，先 `SET search_path TO mes, public`）。

```sql
SELECT status, COUNT(*) FROM int_outbox GROUP BY status ORDER BY status;

SELECT id, kind, idempotency_key, status, attempts, last_error, next_retry_at, remote_id
FROM int_outbox
WHERE status IN ('pending', 'sending', 'dead')
   OR last_error = 'mismatch'
ORDER BY updated_at DESC
LIMIT 50;
```

在 ERP 库按键核对是否真的入账：

```sql
SELECT idempotency_key, txn_id FROM int_stock_move WHERE idempotency_key = 'issue-out:12';
SELECT idempotency_key, id FROM int_piecework_entry WHERE idempotency_key = 'DAY:2026-12-07:I3';
SELECT idempotency_key, settlement_id FROM int_farmer_receipt WHERE idempotency_key = 'weigh-12';
```

`remote_id` 应等于上面的 `txn_id` / `id` / `settlement_id`。库存再查 `inv_stock_txn` 是否只有一条相同 `doc_no`。

死信待办：

```sql
SELECT id, to_role, doc_no, status, payload_json, created_at
FROM wf_task
WHERE event_key = 'integration.dead' AND status = 'pending'
ORDER BY id DESC;
```

---

## 7. 故障矩阵（数据是否丢账 / 怎么修）

| 场景 | 现象 | 是否丢账 | 处理 |
|------|------|----------|------|
| DB 事务中途失败 | API `DB_ERROR`；域表与 outbox 均未提交 | 否（已回滚） | 查 `X-Trace-Id`；修库后客户端重试 |
| Commit 成功、立即投递失败 | API `SYNC_PENDING`；域单已成功，outbox=`pending` | 否（已入队） | 等 worker 补投；可幂等重试同一操作；查集成同步页 |
| 投递对端（ERP）挂 | outbox 退避重试；≥8 次 → `dead` + `wf_task` + `[ALERT] outbox_dead` | 否 | 恢复对端后 `POST /integration/outbox/{id}/replay`；**禁止手改 `inv_balance`** |
| outbox 积压 >10 分钟 | `/ops/alerts` → `OUTBOX_PENDING_BACKLOG`；摘要含积压数 | 否 | 确认 `mes`/`combined` 起了 OutboxWorker；查 `peer_base` / token |
| outbox 死信 | `/ops/alerts` → `OUTBOX_DEAD`；`[ALERT] outbox_dead` | 否（待重放） | 集成同步页 replay 或 reconcile；同幂等键只入账一次 |
| 可售不足发货 | `INSUFFICIENT_SELLABLE` / `SELLABLE_WAREHOUSE_REQUIRED` | 否 | 不入队、不改发货状态 |
| 审计表不可写 | 写请求仍成功；`data/logs/audit-fallback.log` 追加行；`[ALERT] audit_db` | 业务不丢 | 修 `sys_operation_log` 后可从文件回补；路径可用 `ERP_AUDIT_FALLBACK_PATH` |
| DB 整体不可用 | `/ready` 503；`[ALERT] db` | 新业务写不进 | 修库；已 Commit 的 outbox 在库恢复后由 worker 继续 |
| 迁移只打了本机库 | App 连远程库报 `relation "inv_board_code" does not exist` | 否 | **对 API 实际 DSN 执行** `erp-db upgrade --all`（见 `configs/erp.dev.yaml`） |
| public/mes 双副本漂移 | combined 读 public，现场曾写 mes；板码/过磅数对不上 | 否（数在另一 schema） | 跑 `v1.0.43` 同步；以后 combined 只写 public，或 mes-api 与 combined 不要混写同一业务表 |
| 幽灵表名 | 代码/告警查 `pd_piecework_day` 等不存在的表 | 否 | 日结真源为 `pd_piecework_summary`；运维助手已改 |

**`SYNC_PENDING` 语义**：业务事务与 `int_outbox` 已同提交；账本投递尚未 `sent`。客户端可安全重试（幂等键不变）；结存只会出现一次。

值班入口：管理端「系统管理 → 集成同步」、`/api/v1/ops/alerts`、`wf_task(event_key=integration.dead)`。

### 7.1 改名/升级后自检（防同类问题）

```powershell
# 必须指向 App/API 正在用的库（例如 192.168.1.116，而不是 127.0.0.1）
$env:ERP_DATABASE_DSN = "postgres://erp:...@192.168.1.116:5432/erp_factory?sslmode=disable"
go run ./cmd/erp-db status
go run ./cmd/erp-db upgrade --all
.\scripts\Check-SchemaDrift.ps1 -Dsn $env:ERP_DATABASE_DSN
```

重点确认：`public.inv_board_code` 存在；`mes`/`public` 板码与过磅行数接近；无 pending `v1.0.42+`。

---

## 8. 禁止事项

- 不要为同一业务另造新的幂等键再推一次。旧键仍可能成功，结果是两笔记账。
- 不要删除 `sent` 行来“清理”。对账和审计靠这些行。
- 不要在 MES 进程里直接 `INSERT` ERP 的 `inv_stock_txn` 或 `inv_balance`。
- 不要只重启 ERP 却不看死信。MES 会继续按原键补投，ERP 侧同键会返回已有单据。
- 生产不要把 `service_token`、JWT 密钥留成开发默认值。

---

## 9. 发布检查

- [ ] ERP、MES 都已用同一版本启动，`peer_base` 互相指向对方  
- [ ] `erp-db status` 已含 `v1.0.27`  
- [ ] MES 库存在 `int_outbox`，ERP 库存在 `int_stock_move.id`  
- [ ] 集成同步页能打开，待投递 / 死信计数可见  
- [ ] 抽一笔过站或过磅，数秒内 `sent`，ERP 只有一条对应流水  
- [ ] 停掉 ERP 再提交一笔，MES 单据仍成功，outbox 为 `pending`；ERP 恢复后同一键自动变成 `sent`  
- [ ] 点一次「立即对账」，`missing` 为 0  

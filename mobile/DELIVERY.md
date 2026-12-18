# 员工 App 交付清单（木薯产线 · 小厂精简）

## 登录与默认壳

- **无自助注册**：账号由管理端 **员工档案 → 新建员工**（入职全表确认开户）或「我的 → 更多 → 人事开户」创建
- 登录：`tenant_code` + 账号密码；**只配一个 `API_BASE`**（默认 `:18080`，ERP/MES 同址）
- 多租户说明见 [`docs/SaaS多租户运维.md`](../docs/SaaS多租户运维.md)
- 登录后默认 **FactoryShell**（按角色底部 Tab）
- 质检角色进 `QcShell`

## 模块（木薯小厂 · 5 项）

| 模块 | 路由 | 验收要点 |
|------|------|----------|
| 工序过站 | `/station` | 本人领料 · 退库 · 入库申请（代人领料/溯源台在「更多」） |
| 过磅收货 | `/receiving` | 搜/自动建农户档案→建单→质检→出码推仓（散户勿依赖 Admin 预建档） |
| 仓管作业 | `/warehouse` | 待入库核对、箱码、库存 |
| 班组管理 | `/workshop` | 首页：待确认结束、工人占用、退库待办、开工班次人数；派工/任务/旧板码退库在「更多」并标明例外 |
| 我的 | Tab | 工牌、打卡（定位+围栏校验）、工资只读；假勤/审批/资料等在「更多」 |

**已移出 App 入口**：销售外勤、固定资产、收款协同（页面文件可保留，路由不再挂载）。

## 角色 Tab 裁剪

| 角色 | 底部 Tab |
|------|----------|
| 计件工/固定工 | 过站 · 我的 |
| 过磅 | 收货 · 我的 |
| 仓管 | 仓管 · 我的 |
| 班组长 | 过站 · 班组 · 我的 |
| 管理员 | 过站 · 收货 · 仓管 · 班组 · 我的 |

## Debug 账号（密码 `admin123`，租户 `demo`）

`u_piece`、`u_fixed`、`u_foreman`、`u_purchase`、`u_qc`、`u_warehouse`、`admin`

## 自动化冒烟（单端口）

```bash
go run ./cmd/erp-api -config configs/erp.dev.yaml    # :18080 combined
API_BASE=http://127.0.0.1:18080/api/v1 \
  go run ./cmd/mobile_delivery_smoke   # DELIVERY_SMOKE_OK
go run ./cmd/station_pass_smoke        # STATION_PASS_SMOKE_OK
bash scripts/delivery_loop.sh          # DELIVERY_LOOP_OK
```

小厂只起 `erp-api` combined（`:18080`），不起 `mes-api`。

## 已知边界

- 日常过站/过磅 **仅 App**；Admin 做配置/查询/结算发薪
- 原料收购为同 SaaS 能力包（非独立系统）；新农户确认过磅时自动建档；微信扫码自建档本期不做
- App「工资」只读：计件事实 ≠ 已发薪
- 第三方 OAuth / OCR 需配置后开通

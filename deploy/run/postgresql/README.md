# PostgreSQL launcher (Windows + Ubuntu 24.04)

Aligned with [`scripts/service-postgres.sh`](../../../scripts/service-postgres.sh) and [`scripts/db-init.sh`](../../../scripts/db-init.sh) / [`scripts/db-init.ps1`](../../../scripts/db-init.ps1).

| Platform | Scripts | Config |
|----------|---------|--------|
| Windows | `*.bat`, `read-postgres-config.ps1` | `config.ini` (`run_mode=service` or `pg_ctl`) |
| Ubuntu 24.04 | `*.sh`, `read-postgres-config.sh` | `config.ini` (`run_mode=systemd` or `pg_ctl`) |

Windows PostgreSQL [download](https://get.enterprisedb.com/postgresql/postgresql-18.4-2-windows-x64-binaries.zip).

## Layout

```
deploy/run/postgresql/
  config.ini                    # shared INI (Windows + Linux)
  config.linux.ini.example      # Ubuntu defaults template
  read-postgres-config.ps1      # Windows config parser
  read-postgres-config.sh       # Linux config parser
  render-postgresql-conf.ps1 / .sh
  postgresql.conf.template
  pg_hba.conf.template
  start-postgres.bat / .sh
  stop-postgres.bat / .sh
  status-postgres.bat / .sh
  init-db.bat / .sh
  psql-client.bat / .sh
  install-postgres.sh           # Ubuntu apt install (optional)
  data/                         # pg_ctl mode only (gitignored)
```

## config.ini

| Section | Key | Description |
|---------|-----|-------------|
| PostgreSQL | `install_path` | PG root with `bin/psql`; `.` = auto-detect |
| PostgreSQL | `data_path` | Cluster data (`pg_ctl` mode only) |
| PostgreSQL | `port` / `listen_bind` | Listen port and bind address |
| PostgreSQL | `run_mode` | Windows: `service` \| `pg_ctl`; Linux: `systemd` \| `pg_ctl` |
| PostgreSQL | `windows_service_name` | Windows service (empty = auto-detect) |
| PostgreSQL | `systemd_service_name` | Linux systemd unit (empty = auto-detect) |
| Superuser | `user` / `password` | Superuser for init-db |
| Application | `user` / `password` | 业务用户，与 `configs/erp.dev.yaml`、`configs/mes.dev.yaml` 的 DSN 相同 |
| Application | `db_edge` / `db_cloud` | 都填 `erp_factory`。MES 用 schema `mes`，不另建库 |

Print resolved config:

```powershell
.\read-postgres-config.ps1 -PrintSummary
```

```bash
./read-postgres-config.sh --print-summary
```

## Ubuntu 24.04 usage

**First-time install (apt):**

```bash
cd deploy/run/postgresql
chmod +x *.sh
# optional: cp config.linux.ini.example config.ini && edit passwords
sudo ./install-postgres.sh
```

**systemd mode (recommended after apt install):**

```ini
[PostgreSQL]
run_mode = systemd
```

```bash
./start-postgres.sh
./status-postgres.sh
./init-db.sh tenant --schema
./psql-client.sh
./stop-postgres.sh
```

`start-postgres.sh` / `stop-postgres.sh` use `sudo systemctl` when not root.

**Portable pg_ctl mode:**

```ini
[PostgreSQL]
run_mode = pg_ctl
install_path = .
data_path = ./data
```

First start runs `initdb` and renders `postgresql.conf` / `pg_hba.conf`.

## Windows usage

**Installed PostgreSQL:** `run_mode = service`

```bat
start-postgres.bat
status-postgres.bat
init-db.bat tenant --schema
psql-client.bat
stop-postgres.bat
```

**Portable pg_ctl:**

```ini
[PostgreSQL]
run_mode = pg_ctl
install_path = .
data_path = .\data
```

## ERP 与 MES

`config.ini` 的 `[Application]` 对应该项目唯一业务库。ERP 账务在 `public`，MES 执行表和 `int_outbox` 在 schema `mes`。

```yaml
# configs/erp.dev.yaml
database:
  dsn: postgres://erp:erp123456@192.168.1.116:5432/erp_factory?sslmode=disable

# configs/mes.dev.yaml
database:
  dsn: postgres://erp:erp123456@192.168.1.116:5432/erp_factory?sslmode=disable&search_path=mes,public
integration:
  erp_dsn: postgres://erp:erp123456@192.168.1.116:5432/erp_factory?sslmode=disable
```

建 `mes` 并拷入执行数据：`go run ./cmd/erp-db split-mes`。说明见 [docs/PostgreSQL运维手册.md](../../../docs/PostgreSQL运维手册.md) 第 3.6 节。

启动进程（仓库根目录，两个终端，先 ERP 后 MES）：

```powershell
go run ./cmd/erp-api -config configs/erp.dev.yaml
go run ./cmd/mes-api -config configs/mes.dev.yaml
```

同步、对账与启动细则见 [docs/MES-ERP同步运维.md](../../../docs/MES-ERP同步运维.md) 第 2 节。

## init-db

写出 `postgres.env`，再调用 `scripts/db-init.ps1`（Windows）或 `scripts/db-init.sh`（Linux）。`tenant`、`platform`、`all` 在本项目都指向 `erp_factory`。`--schema` 会做 ERP baseline、增量升级，并在同一库建立 schema `mes`。

```bat
init-db.bat all --schema
```

## Ports

| Service | Default | Purpose |
|---------|---------|---------|
| PostgreSQL | 5432 | `erp_factory`，ERP 用 `public`，MES 用 schema `mes` |
| erp-api | 18080 | 账务与登录 |
| mes-api | 18081 | 现场执行与 outbox 投递 |

## See also

- [deploy/run/README.md](../README.md) — full Windows ops manual
- [docs/部署指南-v1.0.0.md](../../../docs/部署指南-v1.0.0.md)
- [scripts/postgres.env.example](../../../scripts/postgres.env.example)

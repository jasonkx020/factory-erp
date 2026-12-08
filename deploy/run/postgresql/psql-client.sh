#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=read-postgres-config.sh
source "$SCRIPT_DIR/read-postgres-config.sh" --load

if [[ -z "$PSQL_EXE" || ! -x "$PSQL_EXE" ]]; then
    echo "[ERROR] psql not found: $PSQL_EXE" >&2
    exit 1
fi

if [[ $# -gt 0 ]]; then
    export PGPASSWORD="$POSTGRES_PASSWORD"
    exec "$PSQL_EXE" -h "$POSTGRES_HOST" -p "$PG_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB_EDGE" "$@"
fi

menu() {
    echo "========================================"
    echo "数据库客户端"
    echo "地址: ${POSTGRES_HOST}:${PG_PORT}"
    echo "业务用户: $POSTGRES_USER    库: ${POSTGRES_DB:-$POSTGRES_DB_EDGE}"
    echo "========================================"
    echo "请输入左边的数字后回车。不要输入库名、用户名或密码。"
    echo "  1  用 $POSTGRES_USER 连接业务库 ${POSTGRES_DB:-$POSTGRES_DB_EDGE}"
    echo "  2  同上（本项目只有这一个库）"
    echo "  3  用超级用户 $POSTGRES_SUPERUSER 连接管理库 postgres"
    echo "  4  查看 ERP 迁移版本"
    echo "  0  退出"
    echo "========================================"
    read -r -p "请输入 0、1、2、3 或 4: " choice
    case "$choice" in
        1)
            export PGPASSWORD="$POSTGRES_PASSWORD"
            "$PSQL_EXE" -h "$POSTGRES_HOST" -p "$PG_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB_EDGE"
            ;;
        2)
            export PGPASSWORD="$POSTGRES_PASSWORD"
            "$PSQL_EXE" -h "$POSTGRES_HOST" -p "$PG_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB_CLOUD"
            ;;
        3)
            export PGPASSWORD="$POSTGRES_SUPERUSER_PASSWORD"
            "$PSQL_EXE" -h "$POSTGRES_HOST" -p "$PG_PORT" -U "$POSTGRES_SUPERUSER" -d postgres
            ;;
        4)
            if [[ -f "$DB_MIGRATE_SCRIPT" ]]; then
                bash "$DB_MIGRATE_SCRIPT" status
            else
                echo "Missing $DB_MIGRATE_SCRIPT"
            fi
            ;;
        0)
            exit 0
            ;;
        *)
            echo "输入无效。只能是 0、1、2、3 或 4。"
            ;;
    esac
}

while true; do
    menu
done

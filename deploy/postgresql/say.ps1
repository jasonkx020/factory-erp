param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Id,
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Rest
)

function Line([string]$Text) {
    [Console]::Out.WriteLine($Text)
}

switch ($Id) {
    'hold' {
        Line ''
        Line '此窗口不需要填写参数或密码。看完上面的说明后，按任意键关闭。'
    }
    'init-bad-arg' {
        Line "无法识别的参数: $($Rest[0])"
        Line ''
        Line '用法: init-db.bat [all] [--schema]'
        Line '  all       可省略。本项目只有库 erp_factory，tenant / platform 同样是这个库'
        Line '  --schema  建 ERP 表，并在同一库建立 MES 用的 schema mes'
        Line '  不加 --schema 时只创建用户和空库'
        Line ''
    }
    'config-fail' { Line '读取 config.ini 失败。' }
    'env-fail' { Line '写 postgres.env 失败。' }
    'missing-init' { Line "找不到初始化脚本: $($Rest[0])" }
    'psql-path' {
        Line 'config.ini 的 install_path 下没有 psql.exe'
        Line '请把 install_path 改成含 bin\psql.exe 的 PostgreSQL 目录'
    }
    'psql-missing' { Line "找不到 psql: $($Rest[0])" }
    'init-params' {
        Line ''
        Line '参数说明（本次不会再询问输入）:'
        Line "  范围     $($Rest[0])"
        Line "  --schema $($Rest[1])    1=建 ERP 表和 schema mes，0=只建用户和空库"
        Line "  实际库名 $($Rest[2])"
        Line ''
    }
    'init-fail' { Line '初始化失败。上面的英文报错是原因，不需要在这里补填参数。' }
    'init-done' {
        Line ''
        Line "初始化完成。库 $($Rest[0])，用户 $($Rest[1])。"
        Line '查看迁移版本请执行:'
        Line "powershell -File `"$($Rest[2])`" status"
    }
    'run-mode' {
        Line "无法识别的 run_mode: $($Rest[0])"
        Line 'config.ini 里应填写 service（系统服务）或 pg_ctl（本目录 data 集群）。'
    }
    'service-start-fail' { Line "服务启动失败。请安装 PostgreSQL $($Rest[0])，或在 config.ini 填写 windows_service_name。" }
    'pgctl-missing' {
        Line "找不到 pg_ctl.exe: $($Rest[0])"
        Line '请在 config.ini 把 install_path 指到含 bin\pg_ctl.exe 的目录。'
    }
    'initdb-missing' { Line "找不到 initdb.exe: $($Rest[0])" }
    'initdb-fail' { Line 'initdb 失败。上面的输出是原因，这里不需要再输入参数。' }
    'start-fail' { Line "启动失败。请查看日志 $($Rest[0])\postgresql.log，这里不需要再输入参数。" }
    'waiting' { Line "正在等待数据库接受连接 $($Rest[0]):$($Rest[1]) ，最多 30 秒，不用输入。" }
    'started' {
        Line ''
        Line '========================================'
        Line 'PostgreSQL 已启动'
        Line "模式:   $($Rest[0])"
        Line "地址:   $($Rest[1]):$($Rest[2])"
        Line "用户:   $($Rest[3])"
        Line "库名:   $($Rest[4])"
        Line '下一步: init-db.bat all --schema'
        Line '  all      创建用户和库 erp_factory'
        Line '  --schema 写入 ERP 表，并建立 MES 的 schema mes'
        Line "连接串: $($Rest[5])"
        Line '========================================'
    }
    'stop-run-mode' { Line "无法识别的 run_mode: $($Rest[0])（应为 service 或 pg_ctl）" }
    'stopping-service' { Line "正在停止 Windows 服务: $($Rest[0])" }
    'service-stopped' { Line '服务已停止' }
    'service-already-stopped' { Line '服务本来就是停止的' }
    'stop-service-fail' { Line '停止失败。请用管理员身份运行，或检查 config.ini 里的服务名。' }
    'data-missing' { Line "数据目录还没有初始化: $($Rest[0])" }
    'stopping-cluster' { Line "正在停止本目录的数据库: $($Rest[0])" }
    'cluster-stopped' { Line '数据库已停止' }
    'stop-cluster-fail' { Line '停止失败，或数据库本来就没在运行。' }
    'status-psql-missing' { Line '找不到 psql。请检查 config.ini 的 install_path。' }
    'status-hold' { Line ''; Line '此窗口只展示状态，不需要填写参数或密码。按任意键关闭。' }
    'psql-menu' {
        Line '========================================'
        Line '数据库客户端'
        Line "地址: $($Rest[0]):$($Rest[1])"
        Line "业务用户: $($Rest[2])    库: $($Rest[3])"
        Line '========================================'
        Line '请输入左边的数字后回车。不要输入库名、用户名或密码。'
        Line "  1  用 $($Rest[2]) 连接业务库 $($Rest[3])"
        Line '  2  同上（本项目只有这一个库）'
        Line "  3  用超级用户 $($Rest[4]) 连接管理库 postgres"
        Line '  4  查看 ERP 迁移版本'
        Line '  0  退出'
        Line '========================================'
    }
    'psql-back' { Line '已退出该连接。按任意键返回菜单。' }
    'psql-migrate-missing' { Line "找不到 $($Rest[0])" }
    'psql-back-key' { Line '按任意键返回菜单。' }
    'psql-bad-choice' { Line "输入无效: [$($Rest[0])] 。只能是 0、1、2、3 或 4。" }
    default { Line "未知提示: $Id" }
}

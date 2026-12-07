# Create the factory-erp role and database from deploy/postgresql/postgres.env.
# Usage (called by deploy/postgresql/init-db.bat):
#   .\scripts\db-init.ps1 -Scope all -ConfigFile deploy\postgresql\postgres.env [-Schema]
# tenant / platform / all all use the databases named in the env file.
# -Schema applies ERP baseline + upgrades, then copies execution tables into schema mes.

param(
    [Parameter(Mandatory = $true)][string]$Scope,
    [Parameter(Mandatory = $true)][string]$ConfigFile,
    [switch]$Schema
)

$ErrorActionPreference = "Stop"
if (-not (Test-Path $ConfigFile)) {
    throw "config file not found: $ConfigFile"
}

$cfg = @{}
foreach ($line in Get-Content $ConfigFile) {
    $trim = $line.Trim()
    if ($trim -eq "" -or $trim.StartsWith("#")) { continue }
    $i = $trim.IndexOf("=")
    if ($i -lt 1) { continue }
    $cfg[$trim.Substring(0, $i).Trim()] = $trim.Substring($i + 1).Trim()
}

function Need([string]$Key) {
    if (-not $cfg.ContainsKey($Key) -or [string]::IsNullOrWhiteSpace($cfg[$Key])) {
        throw "missing $Key in $ConfigFile"
    }
    return $cfg[$Key]
}

$psql = Need "POSTGRES_PSQL"
$hostName = Need "POSTGRES_HOST"
$port = Need "POSTGRES_HOST_PORT"
$super = Need "POSTGRES_SUPERUSER"
$appUser = Need "POSTGRES_USER"
$appPassword = Need "POSTGRES_PASSWORD"
$dbs = @($cfg["POSTGRES_DB_EDGE"], $cfg["POSTGRES_DB_CLOUD"], $cfg["POSTGRES_DB"]) |
    Where-Object { -not [string]::IsNullOrWhiteSpace($_) } |
    Select-Object -Unique
if ($dbs.Count -eq 0) { throw "no database name in $ConfigFile" }
$appDb = if ($cfg["POSTGRES_DB"]) { $cfg["POSTGRES_DB"] } else { $dbs[0] }

$env:PGPASSWORD = $cfg["POSTGRES_SUPERUSER_PASSWORD"]
$psqlArgs = @("-h", $hostName, "-p", $port, "-U", $super, "-d", "postgres", "-v", "ON_ERROR_STOP=1", "-X", "-q")

function Invoke-Psql([string]$Sql) {
    $tmp = [System.IO.Path]::GetTempFileName()
    try {
        [System.IO.File]::WriteAllText($tmp, $Sql)
        & $psql @psqlArgs "-f" $tmp
        if ($LASTEXITCODE -ne 0) { throw "psql failed ($LASTEXITCODE)" }
    } finally {
        Remove-Item $tmp -Force -ErrorAction SilentlyContinue
    }
}

function SqlLiteral([string]$Value) { return "'" + ($Value -replace "'", "''") + "'" }
function SqlIdent([string]$Value) {
    if ($Value -notmatch '^[A-Za-z_][A-Za-z0-9_]*$') { throw "unsafe identifier: $Value" }
    return $Value
}

Write-Host "db-init scope=$Scope user=$appUser databases=$($dbs -join ',')"

$roleSql = @"
DO `$`$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $(SqlLiteral $appUser)) THEN
    CREATE ROLE $(SqlIdent $appUser) WITH LOGIN PASSWORD $(SqlLiteral $appPassword) NOSUPERUSER NOCREATEDB NOCREATEROLE;
  ELSE
    ALTER ROLE $(SqlIdent $appUser) WITH LOGIN PASSWORD $(SqlLiteral $appPassword);
  END IF;
END
`$`$;
"@
Invoke-Psql $roleSql

foreach ($db in $dbs) {
    $name = SqlIdent $db
    $exists = & $psql @psqlArgs "-tAc" "SELECT 1 FROM pg_database WHERE datname = $(SqlLiteral $db)"
    if ($LASTEXITCODE -ne 0) { throw "psql failed while checking $db" }
    if (($exists | Out-String).Trim() -ne "1") {
        Write-Host "creating database $db"
        Invoke-Psql "CREATE DATABASE $name OWNER $(SqlIdent $appUser) ENCODING 'UTF8' TEMPLATE template0;"
    } else {
        Write-Host "database $db already exists"
    }
    Invoke-Psql "GRANT ALL ON DATABASE $name TO $(SqlIdent $appUser);"
}

$env:PGPASSWORD = $appPassword
$psqlArgs = @("-h", $hostName, "-p", $port, "-U", $appUser, "-d", $appDb, "-v", "ON_ERROR_STOP=1", "-X", "-q")
Invoke-Psql @"
GRANT ALL ON SCHEMA public TO $(SqlIdent $appUser);
ALTER SCHEMA public OWNER TO $(SqlIdent $appUser);
"@

if (-not $Schema) {
    Write-Host "role and database ready. Re-run with --schema to apply ERP and MES structures."
    exit 0
}

$dsn = "postgres://${appUser}:$appPassword@${hostName}:${port}/${appDb}?sslmode=disable"
$env:ERP_DATABASE_DSN = $dsn
$root = Split-Path -Parent $PSScriptRoot
$migrate = Join-Path $root "scripts\db-migrate.ps1"
$hasLedger = & $psql @psqlArgs "-tAc" "SELECT to_regclass('public.erp_schema_migration') IS NOT NULL"
if ($LASTEXITCODE -ne 0) { throw "psql failed while checking schema ledger" }
if (($hasLedger | Out-String).Trim() -eq "t") {
    Write-Host "ERP baseline already applied; running upgrades"
} else {
    Write-Host "applying ERP baseline"
    & $migrate baseline
    if ($LASTEXITCODE -ne 0) { throw "erp-db baseline failed" }
}
Write-Host "applying ERP upgrades"
& $migrate upgrade --all
if ($LASTEXITCODE -ne 0) { throw "erp-db upgrade failed" }

$hasMes = & $psql @psqlArgs "-tAc" "SELECT to_regclass('mes.pd_process') IS NOT NULL"
if ($LASTEXITCODE -ne 0) { throw "psql failed while checking schema mes" }
if (($hasMes | Out-String).Trim() -eq "t") {
    Write-Host "schema mes already present"
    exit 0
}

Write-Host "creating schema mes and copying execution tables"
$mesDsn = "postgres://${appUser}:$appPassword@${hostName}:${port}/erp_mes?sslmode=disable"
& $migrate split-mes --dsn $mesDsn --source-dsn $dsn --schema (Join-Path $root "migrations\mes\schema.sql")
if ($LASTEXITCODE -ne 0) { throw "erp-db split-mes failed" }
Write-Host "MES schema ready on $appDb (search_path=mes,public)"

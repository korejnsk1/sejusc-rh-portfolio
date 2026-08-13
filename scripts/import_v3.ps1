# Importa um dump do SEJUSC RH V3 (schema `sistema_frequenciarh`, texto
# claro) para o banco criptografado do V4, usando backend/cmd/importv3.
#
# Ver scripts/import_v3.sh para a explicação passo a passo (este script
# faz exatamente a mesma coisa, em PowerShell).
#
# Uso:
#   powershell -File scripts/import_v3.ps1 -DumpFile caminho\para\dump.sql [-Force]
#
# Pré-requisitos: .env já preenchido (ver .env.example / gen-secrets.ps1);
# rodar a partir da raiz do repositório.

param(
    [Parameter(Mandatory = $true)]
    [string]$DumpFile,

    [switch]$Force
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $DumpFile)) {
    Write-Error "Arquivo não encontrado: $DumpFile"
    exit 1
}
if (-not (Test-Path ".env")) {
    Write-Error ".env não encontrado — copie .env.example, preencha e gere os segredos com scripts/gen-secrets.ps1 antes de importar."
    exit 1
}

$LegacyContainer = "mysql_v3_legacy_import"
$LegacyRootPassword = "import-temp-$([DateTimeOffset]::UtcNow.ToUnixTimeSeconds())"
$LegacyDb = "sistema_frequenciarh"
$BuilderImage = "sejuscrh-import-builder"

function Remove-LegacyContainer {
    Write-Output "Removendo container temporário $LegacyContainer..."
    docker rm -f $LegacyContainer *> $null
}

try {
    Write-Output "==> Subindo o serviço db (destino V4)..."
    docker compose up -d db
    if ($LASTEXITCODE -ne 0) { throw "falha ao subir o serviço db" }

    Write-Output "==> Descobrindo a rede docker do projeto..."
    $Network = (docker network ls --filter "label=com.docker.compose.project=sejuscrh-v4" --format "{{.Name}}" | Select-Object -First 1)
    if ([string]::IsNullOrWhiteSpace($Network)) {
        throw "Não encontrei a rede docker do projeto sejuscrh-v4. O serviço db subiu corretamente?"
    }
    Write-Output "    rede: $Network"

    Write-Output "==> Aguardando db ficar saudável..."
    $healthy = $false
    for ($i = 0; $i -lt 60; $i++) {
        $health = (docker compose ps db --format "{{.Health}}")
        if ($health -eq "healthy") { $healthy = $true; break }
        Start-Sleep -Seconds 2
    }
    if (-not $healthy) { throw "db não ficou saudável a tempo" }

    Write-Output "==> Subindo MariaDB temporário para receber o dump do V3..."
    docker rm -f $LegacyContainer *> $null
    docker run -d --name $LegacyContainer --network $Network `
        -e "MARIADB_ROOT_PASSWORD=$LegacyRootPassword" `
        -e "MARIADB_DATABASE=$LegacyDb" `
        mariadb:10.6 | Out-Null

    Write-Output "==> Aguardando MariaDB temporário aceitar conexões..."
    $ready = $false
    for ($i = 0; $i -lt 60; $i++) {
        docker exec $LegacyContainer mariadb -uroot -p"$LegacyRootPassword" -e "SELECT 1" *> $null
        if ($LASTEXITCODE -eq 0) { $ready = $true; break }
        Start-Sleep -Seconds 2
    }
    if (-not $ready) { throw "MariaDB temporário não respondeu a tempo" }

    Write-Output "==> Carregando o dump ($DumpFile) no container temporário..."
    Get-Content $DumpFile -Raw | docker exec -i $LegacyContainer mariadb -uroot "$LegacyRootPassword" $LegacyDb
    # Nota: se seu dump tiver caracteres acentuados e o import falhar por
    # encoding, prefira rodar via Git Bash com scripts/import_v3.sh —
    # PowerShell 5.1 nem sempre preserva UTF-8 ao repassar stdin a um
    # processo externo.

    Write-Output "==> Buildando a imagem de build do backend (toolchain Go)..."
    docker build --target build -t $BuilderImage ./backend
    if ($LASTEXITCODE -ne 0) { throw "falha ao buildar a imagem de build" }

    Write-Output "==> Rodando a importação..."
    $forceFlag = if ($Force) { "--force" } else { "" }
    $sourceDsn = "root:$LegacyRootPassword@tcp(${LegacyContainer}:3306)/$LegacyDb`?parseTime=true&charset=utf8mb4"
    docker run --rm --network $Network `
        --env-file .env `
        -e DB_HOST=db `
        -e DB_PORT=3306 `
        $BuilderImage `
        sh -c "cd /src && go run ./cmd/importv3 --source-dsn='$sourceDsn' $forceFlag"
    if ($LASTEXITCODE -ne 0) { throw "importação falhou" }

    Write-Output "==> Importação concluída."
}
finally {
    Remove-LegacyContainer
}

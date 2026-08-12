# Gera os segredos necessários para o .env (JWT_SECRET, FIELD_ENCRYPTION_KEY,
# BLIND_INDEX_KEY) e imprime prontos para colar no arquivo.
#
# Uso:
#   powershell -File scripts/gen-secrets.ps1
#
# Usa RNGCryptoServiceProvider (em vez de RandomNumberGenerator.Fill, que só
# existe a partir do .NET 6) para funcionar também no Windows PowerShell 5.1.

$rng = [System.Security.Cryptography.RNGCryptoServiceProvider]::new()

function New-Base64Key {
    param([int]$Bytes = 32)
    $buffer = New-Object byte[] $Bytes
    $rng.GetBytes($buffer)
    return [Convert]::ToBase64String($buffer)
}

function New-HexSecret {
    param([int]$Bytes = 32)
    $buffer = New-Object byte[] $Bytes
    $rng.GetBytes($buffer)
    return ([BitConverter]::ToString($buffer) -replace '-', '').ToLower()
}

Write-Output "JWT_SECRET=$(New-HexSecret -Bytes 32)"
Write-Output "FIELD_ENCRYPTION_KEY=$(New-Base64Key -Bytes 32)"
Write-Output "BLIND_INDEX_KEY=$(New-Base64Key -Bytes 32)"

$rng.Dispose()

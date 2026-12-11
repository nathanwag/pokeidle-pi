# Instala o atalho "PokeIdle Server" no Menu Iniciar (num PC novo: `ssh` até o servidor já funcionando e
# POKEIDLE_HOST com o host dela, ver README). Se faltar o visualizador, baixa o TigerVNC Viewer e só aceita o arquivo com o hash conferido em 02/12/2026.
$ErrorActionPreference = 'Stop'
$destino = "$env:LOCALAPPDATA\Programs\PokeIdleServer"
New-Item -ItemType Directory -Force $destino | Out-Null
Copy-Item "$PSScriptRoot\abrir-tela.ps1" $destino -Force

$viewer = "$destino\vncviewer64.exe"
if (-not (Test-Path $viewer)) {
    $url = 'https://sourceforge.net/projects/tigervnc/files/stable/1.16.2/vncviewer64-1.16.2.exe/download'
    $sha256 = '58396D99556026DA6B906C9ED51AD6CB5C840CC3FB65E53653C52CA5A80BFAD9'
    $tmp = "$viewer.baixando"
    Invoke-WebRequest $url -OutFile $tmp -UserAgent 'Wget' -UseBasicParsing
    $hash = (Get-FileHash $tmp -Algorithm SHA256).Hash
    $assinatura = Get-AuthenticodeSignature $tmp
    if ($hash -ne $sha256 -or $assinatura.Status -ne 'Valid') {
        Remove-Item $tmp -Force
        throw "O TigerVNC baixado não confere (hash $hash, assinatura $($assinatura.Status)). Baixe à mão de https://sourceforge.net/projects/tigervnc/files/stable/ e ponha em $viewer"
    }
    Move-Item $tmp $viewer
    "TigerVNC Viewer 1.16.2 baixado e conferido."
}

$shell = New-Object -ComObject WScript.Shell
# No Menu Iniciar (e não na área de trabalho) para aparecer na pesquisa do Windows.
$atalho = $shell.CreateShortcut("$([Environment]::GetFolderPath('Programs'))\PokeIdle Server.lnk")
# conhost --headless: no Windows 11 o terminal padrão (Windows Terminal) ignora o -WindowStyle Hidden e deixa uma
# janela aberta; o console sem janela roda o script e o túnel sem mostrar nada.
$atalho.TargetPath = "$env:WINDIR\System32\conhost.exe"
$atalho.Arguments = "--headless `"$env:WINDIR\System32\WindowsPowerShell\v1.0\powershell.exe`" -NoProfile -ExecutionPolicy Bypass -File `"$destino\abrir-tela.ps1`""
$atalho.IconLocation = "$destino\vncviewer64.exe,0"
$atalho.Description = 'Tela das contas do PokeIdle no servidor de casa'
$atalho.Save()
"Atalho criado: PokeIdle Server"

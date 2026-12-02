# Instala o atalho "PokeIdle Server" na área de trabalho. O vncviewer64.exe (TigerVNC, assinado) fica na mesma pasta;
# baixe de https://sourceforge.net/projects/tigervnc/files/stable/ se faltar.
$ErrorActionPreference = 'Stop'
$destino = "$env:LOCALAPPDATA\Programs\PokeIdleServer"
New-Item -ItemType Directory -Force $destino | Out-Null
Copy-Item "$PSScriptRoot\abrir-tela.ps1" $destino -Force
if (-not (Test-Path "$destino\vncviewer64.exe")) { throw "Falta $destino\vncviewer64.exe" }

$shell = New-Object -ComObject WScript.Shell
$atalho = $shell.CreateShortcut("$([Environment]::GetFolderPath('Desktop'))\PokeIdle Server.lnk")
$atalho.TargetPath = "$env:WINDIR\System32\WindowsPowerShell\v1.0\powershell.exe"
$atalho.Arguments = "-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File `"$destino\abrir-tela.ps1`""
$atalho.IconLocation = "$destino\vncviewer64.exe,0"
$atalho.Description = 'Tela das contas do PokeIdle no servidor de casa'
$atalho.Save()
"Atalho criado: PokeIdle Server"

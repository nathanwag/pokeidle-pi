# Abre a tela das contas do servidor: túnel SSH até o socket do VNC e o TigerVNC Viewer. Fechar o visualizador fecha só o
# túnel; o jogo continua rodando no servidor. Instalado em %LOCALAPPDATA%\Programs\PokeIdleServer pelo instalar-atalho.ps1.
$ErrorActionPreference = 'Stop'
$pasta = Split-Path -Parent $MyInvocation.MyCommand.Path
$porta = 5911

$tunel = Start-Process ssh -WindowStyle Hidden -PassThru -ArgumentList @(
    '-N', '-o', 'ExitOnForwardFailure=yes', '-o', 'ServerAliveInterval=30',
    '-L', "${porta}:/run/pokeidle/vnc.sock", 'servidor')
try {
    $pronto = $false
    for ($i = 0; $i -lt 40 -and -not $tunel.HasExited; $i++) {
        $c = New-Object Net.Sockets.TcpClient
        try { $c.Connect('127.0.0.1', $porta); $pronto = $true; break } catch { Start-Sleep -Milliseconds 250 } finally { $c.Dispose() }
    }
    if (-not $pronto) {
        Add-Type -AssemblyName PresentationFramework
        [Windows.MessageBox]::Show("Não conectou no servidor. Confira se 'ssh servidor' funciona.", 'PokeIdle Server') | Out-Null
        return
    }
    # RemoteResize=0: redimensionar a janela não muda a tela do servidor (as contas ficam na grade 2×2).
    Start-Process "$pasta\vncviewer64.exe" -Wait -ArgumentList @(
        "localhost::$porta", '-RemoteResize=0', '-Shared=1', '-SecurityTypes=None')
} finally {
    if (-not $tunel.HasExited) { Stop-Process -Id $tunel.Id -Force }
}

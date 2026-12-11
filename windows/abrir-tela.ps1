# Abre a tela das contas do servidor: túnel SSH até o socket do VNC e o TigerVNC Viewer. Fechar o visualizador fecha só o
# túnel; o jogo continua rodando no servidor. Instalado em %LOCALAPPDATA%\Programs\PokeIdleServer pelo instalar-atalho.ps1.
$ErrorActionPreference = 'Stop'
$pasta = Split-Path -Parent $MyInvocation.MyCommand.Path
$porta = 5911
$hostServidor = $env:POKEIDLE_HOST
if (-not $hostServidor) {
    Add-Type -AssemblyName PresentationFramework
    [Windows.MessageBox]::Show('Defina a variável de ambiente POKEIDLE_HOST com o host SSH do servidor (ver README).', 'PokeIdle Server') | Out-Null
    return
}

# -NoNewWindow: o ssh usa o console invisível deste script (o atalho roda com conhost --headless), sem abrir terminal.
$tunel = Start-Process ssh -NoNewWindow -PassThru -ArgumentList @(
    '-N', '-o', 'ExitOnForwardFailure=yes', '-o', 'ServerAliveInterval=30',
    '-L', "${porta}:/run/pokeidle/vnc.sock", $hostServidor)
try {
    $pronto = $false
    for ($i = 0; $i -lt 40 -and -not $tunel.HasExited; $i++) {
        $c = New-Object Net.Sockets.TcpClient
        try { $c.Connect('127.0.0.1', $porta); $pronto = $true; break } catch { Start-Sleep -Milliseconds 250 } finally { $c.Dispose() }
    }
    if (-not $pronto) {
        Add-Type -AssemblyName PresentationFramework
        [Windows.MessageBox]::Show("Não conectou no servidor. Confira se 'ssh $hostServidor' funciona.", 'PokeIdle Server') | Out-Null
        return
    }
    # Maximizada e com RemoteResize: a tela do servidor passa a ter o tamanho exato desta janela (sem barras de rolagem, em
    # qualquer monitor), e os quadros das contas se reorganizam. F8 → Full screen também acompanha.
    # Qualidade fixa no máximo (a escolha automática baixa o JPEG pela rede): só pesa com a tela aberta.
    Start-Process "$pasta\vncviewer64.exe" -Wait -ArgumentList @(
        "localhost::$porta", '-Maximize=1', '-RemoteResize=1', '-Shared=1', '-SecurityTypes=None',
        '-AutoSelect=0', '-QualityLevel=9', '-CompressLevel=2', '-FullColor=1')
} finally {
    if (-not $tunel.HasExited) { Stop-Process -Id $tunel.Id -Force }
}

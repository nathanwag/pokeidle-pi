package sistema

import (
	"os"
	"strings"
)

// SocketVnc é onde o Xvnc da tela virtual escuta (pokeidle-tela.service); o túnel do atalho do PC chega nele.
const SocketVnc = "/run/pokeidle/vnc.sock"

// Visualizadores conta as conexões abertas (St 03) no socket do VNC, a partir do conteúdo de /proc/net/unix.
func Visualizadores(procNetUnix, caminho string) int {
	n := 0
	for _, linha := range strings.Split(procNetUnix, "\n") {
		c := strings.Fields(linha)
		if len(c) >= 8 && c[5] == "03" && c[7] == caminho {
			n++
		}
	}
	return n
}

// VisualizadorConectado diz se alguém está olhando a tela agora (o TigerVNC Viewer do PC pelo túnel).
func VisualizadorConectado() bool {
	b, err := os.ReadFile("/proc/net/unix")
	return err == nil && Visualizadores(string(b), SocketVnc) > 0
}

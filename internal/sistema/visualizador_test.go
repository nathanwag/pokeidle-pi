package sistema_test

import (
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/sistema"
)

// Linhas reais do /proc/net/unix do servidor: o socket ouvindo (St 01) e um visualizador conectado pelo túnel (St 03).
const procNetUnix = `Num       RefCount Protocol Flags    Type St Inode Path
0000000000000000: 00000002 00000000 00010000 0001 01 274383 /run/pokeidle/vnc.sock
0000000000000000: 00000003 00000000 00000000 0001 03 791731 /run/pokeidle/vnc.sock
0000000000000000: 00000003 00000000 00000000 0001 03 12345 /run/user/1000/bus
`

func TestVisualizadorConectadoContaSoAsConexoesDoSocketDoVnc(t *testing.T) {
	if n := sistema.Visualizadores(procNetUnix, "/run/pokeidle/vnc.sock"); n != 1 {
		t.Fatalf("visualizadores = %d, quer 1", n)
	}
}

func TestSoOSocketOuvindoNaoEVisualizador(t *testing.T) {
	ouvindo := "Num       RefCount Protocol Flags    Type St Inode Path\n" +
		"0000000000000000: 00000002 00000000 00010000 0001 01 274383 /run/pokeidle/vnc.sock\n"

	if n := sistema.Visualizadores(ouvindo, "/run/pokeidle/vnc.sock"); n != 0 {
		t.Fatalf("visualizadores = %d, quer 0", n)
	}
}

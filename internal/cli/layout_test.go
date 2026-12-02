package cli_test

import (
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestGradePoeCadaContaNoSeuQuadroAbaixoDaBarra(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "grade"})

	want := map[int]cli.Retangulo{
		1: {X: 0, Y: 36, L: 960, A: 522},
		2: {X: 960, Y: 36, L: 960, A: 522},
		3: {X: 0, Y: 558, L: 960, A: 522},
		4: {X: 960, Y: 558, L: 960, A: 522},
	}
	for n, r := range want {
		if got[n] != r {
			t.Errorf("conta %d: %+v, quer %+v", n, got[n], r)
		}
	}
}

func TestColunasDividemALarguraEmQuatro(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "colunas"})

	if got[3] != (cli.Retangulo{X: 960, Y: 36, L: 480, A: 1044}) {
		t.Fatalf("conta 3 em colunas: %+v", got[3])
	}
}

func TestAmpliadaOcupaATelaEAsOutrasSaemDaVistaSemFechar(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "ampliada", Conta: 2})

	if got[2] != (cli.Retangulo{X: 0, Y: 36, L: 1920, A: 1044}) {
		t.Fatalf("conta ampliada: %+v", got[2])
	}
	if got[1].X < 1920 {
		t.Fatalf("conta 1 continua à vista na ampliada: %+v", got[1])
	}
}

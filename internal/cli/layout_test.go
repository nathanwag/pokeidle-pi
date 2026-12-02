package cli_test

import (
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestGradePoeCadaContaNoSeuQuadroAbaixoDaBarra(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "grade"}, fullHD)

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
	got := cli.Posicoes(cli.Layout{Modo: "colunas"}, fullHD)

	if got[3] != (cli.Retangulo{X: 960, Y: 36, L: 480, A: 1044}) {
		t.Fatalf("conta 3 em colunas: %+v", got[3])
	}
}

func TestAmpliadaOcupaATelaEAsOutrasSaemDaVistaSemFechar(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "ampliada", Conta: 2}, fullHD)

	if got[2] != (cli.Retangulo{X: 0, Y: 36, L: 1920, A: 1044}) {
		t.Fatalf("conta ampliada: %+v", got[2])
	}
	if got[1].X < 1920 {
		t.Fatalf("conta 1 continua à vista na ampliada: %+v", got[1])
	}
}

var fullHD = cli.Tela{L: 1920, A: 1080}

func TestQuadrosAcompanhamOTamanhoDaJanelaDoVisualizador(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "grade"}, cli.Tela{L: 2048, A: 1104})

	if got[4] != (cli.Retangulo{X: 1024, Y: 570, L: 1024, A: 534}) {
		t.Fatalf("conta 4 numa tela de 2048×1104: %+v", got[4])
	}
}

func TestTamanhoImparNaoDeixaFrestaNemSobra(t *testing.T) {
	got := cli.Posicoes(cli.Layout{Modo: "grade"}, cli.Tela{L: 1919, A: 1033})

	// A coluna e a linha de baixo/direita levam o pixel que sobra: os quadros cobrem a tela inteira, sem se sobrepor.
	if got[1] != (cli.Retangulo{X: 0, Y: 36, L: 959, A: 498}) || got[4] != (cli.Retangulo{X: 959, Y: 534, L: 960, A: 499}) {
		t.Fatalf("conta 1 = %+v, conta 4 = %+v", got[1], got[4])
	}
}

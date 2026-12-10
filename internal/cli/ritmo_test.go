package cli_test

import (
	"slices"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestComOVisualizadorAbertoAsContasVaoA30Quadros(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.dep.Visualizador = func() bool { return true }
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Fps: 15}

	a.rodar("ritmo")

	enviados := a.nav.ritmos[1]
	if !slices.Equal(enviados, []int{30}) {
		t.Fatalf("ritmo mandado = %v, quer 30 quadros", enviados)
	}
}

func TestSemVisualizadorAsContasVoltamA15Quadros(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.dep.Visualizador = func() bool { return false }
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Fps: 30}

	a.rodar("ritmo")

	enviados := a.nav.ritmos[1]
	if !slices.Equal(enviados, []int{15}) {
		t.Fatalf("ritmo mandado = %v, quer 15 quadros (o do Deck)", enviados)
	}
}

func TestRitmoJaCertoNaoEMandadoDeNovo(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.dep.Visualizador = func() bool { return true }
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Fps: 30}

	a.rodar("ritmo")

	if n := len(a.nav.ritmos[1]); n != 0 {
		t.Fatalf("ritmo mandado %d vezes, quer nenhuma", n)
	}
}

func TestOVigiaCorrigeOritmoDaPaginaQueRecarregou(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.dep.Visualizador = func() bool { return true }
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Fps: 15, Ultra: "ligado"}

	a.rodar("watch", "--once")

	if n := len(a.nav.ritmos[1]); n != 1 {
		t.Fatalf("ritmo mandado %d vezes pelo vigia, quer 1", n)
	}
}

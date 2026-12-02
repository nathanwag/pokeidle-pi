package cli_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestContaAbertaEmOutroLugarFicaEmEsperaENaoReabre(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{Tomada: true}

	a.rodar("watch", "--once")
	saida := a.rodar("ensure")

	if !slices.Equal(a.u.paradas, []int{1}) {
		t.Fatalf("paradas = %v, quer [1]: a conta tomada fecha", a.u.paradas)
	}
	if len(a.u.iniciadas) != 0 {
		t.Fatalf("iniciadas = %v: o ensure não pode reabrir conta em espera", a.u.iniciadas)
	}
	if !strings.Contains(saida, "conta 1: em espera (conta aberta em outro lugar)") {
		t.Fatalf("o ensure não diz o motivo da espera:\n%s", saida)
	}
}

func TestTelaDeLoginSoViraEsperaNaSegundaLeituraSeguida(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{Login: true}

	a.rodar("watch", "--once")
	if len(a.u.paradas) != 0 {
		t.Fatalf("parou na primeira leitura de login (pode ser a página carregando)")
	}
	a.rodar("watch", "--once")

	if !slices.Equal(a.u.paradas, []int{1}) {
		t.Fatalf("paradas = %v, quer [1] depois de duas leituras de login", a.u.paradas)
	}
	if saida := a.rodar("ensure"); !strings.Contains(saida, "conta 1: em espera (o jogo pediu login)") {
		t.Fatalf("o ensure não diz o motivo:\n%s", saida)
	}
}

func TestLoginQueSomeNaLeituraSeguinteNaoViraEspera(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	a.nav.leituras[1] = cli.Leitura{Login: true}
	a.rodar("watch", "--once")
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")
	a.nav.leituras[1] = cli.Leitura{Login: true}
	a.rodar("watch", "--once")

	if len(a.u.paradas) != 0 {
		t.Fatalf("paradas = %v: logins não seguidos não podem virar espera", a.u.paradas)
	}
}

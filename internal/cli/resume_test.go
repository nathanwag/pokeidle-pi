package cli_test

import (
	"slices"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestResumeLiberaContaEmEsperaEReabre(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{Tomada: true}
	a.rodar("watch", "--once")

	a.rodar("resume", "1")
	a.rodar("ensure")

	if !slices.Equal(a.u.iniciadas, []int{1}) {
		t.Fatalf("iniciadas = %v, quer [1] uma vez: o resume reabre e o ensure não repete", a.u.iniciadas)
	}
}

func TestResumeTiraAPausa(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.rodar("pause", "1")

	a.rodar("resume", "1")

	if !slices.Equal(a.u.iniciadas, []int{1}) {
		t.Fatalf("iniciadas = %v, quer [1]", a.u.iniciadas)
	}
}

func TestDuranteOLoginManualATelaDeLoginNaoViraEspera(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.rodar("login", "1")
	a.nav.leituras[1] = cli.Leitura{Login: true}

	a.rodar("watch", "--once")
	a.rodar("watch", "--once")
	a.rodar("watch", "--once")

	if !slices.Equal(a.u.iniciadas, []int{1}) || len(a.u.paradas) != 0 {
		t.Fatalf("iniciadas = %v, paradas = %v: o login abre a conta e o vigia espera o operador entrar", a.u.iniciadas, a.u.paradas)
	}
}

func TestDepoisDeEntrarNoJogoOLoginVoltaASerVigiado(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.rodar("login", "1")
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")

	a.nav.leituras[1] = cli.Leitura{Login: true}
	a.rodar("watch", "--once")
	a.rodar("watch", "--once")

	if !slices.Equal(a.u.paradas, []int{1}) {
		t.Fatalf("paradas = %v, quer [1]: a sessão caiu depois do login", a.u.paradas)
	}
}

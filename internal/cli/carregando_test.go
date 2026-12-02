package cli_test

import (
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func (a *ambiente) passadas(n int) {
	a.t.Helper()
	for i := 0; i < n; i++ {
		a.rodar("watch", "--once")
	}
}

func TestJogoPresoCarregandoERecarregadoNaSegundaPassada(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{} // nem jogo, nem login, nem tomada: a tela de abertura

	a.passadas(1)
	if len(a.nav.recarregadas) != 0 {
		t.Fatalf("recarregou na primeira passada (pode estar só abrindo)")
	}
	a.passadas(1)

	if len(a.nav.recarregadas) != 1 {
		t.Fatalf("recarregadas = %v, quer 1 depois de ~1 min preso", a.nav.recarregadas)
	}
}

func TestRecargasSeguidasEsperamCadaVezMaisAte5Minutos(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{}

	// Como o Deck: 1ª recarga em ~1 min, depois espera 2, 3, 4 e 5 min, e fica em 5.
	var quando []int
	for i := 1; i <= 30; i++ {
		antes := len(a.nav.recarregadas)
		a.passadas(1)
		if len(a.nav.recarregadas) > antes {
			quando = append(quando, i)
		}
	}

	quer := []int{2, 4, 7, 11, 16, 21, 26}
	if len(quando) != len(quer) {
		t.Fatalf("recargas nas passadas %v, quer %v", quando, quer)
	}
	for i := range quer {
		if quando[i] != quer[i] {
			t.Fatalf("recargas nas passadas %v, quer %v", quando, quer)
		}
	}
}

func TestJogoQueAbreZeraAsRecargas(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{}
	a.passadas(2)

	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.passadas(1)
	a.nav.leituras[1] = cli.Leitura{}
	a.passadas(2)

	if len(a.nav.recarregadas) != 2 {
		t.Fatalf("recarregadas = %v, quer 2: depois de abrir, a próxima volta a esperar ~1 min", a.nav.recarregadas)
	}
}

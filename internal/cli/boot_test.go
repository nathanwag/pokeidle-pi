package cli_test

import (
	"bytes"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// O boot sobe toda unit habilitada; a unit pergunta antes (ExecCondition) se a conta pode abrir.
func codigo(a *ambiente, args ...string) int {
	var out bytes.Buffer
	return cli.Run(args, a.dep, &out)
}

func TestNoBootContaDesligadaOuEmEsperaNaoAbre(t *testing.T) {
	a := novoAmbiente(t, 1, 2, 3)
	a.u.ativas[2] = true
	a.nav.leituras[2] = cli.Leitura{Tomada: true}

	a.rodar("pause", "1")
	a.rodar("watch", "--once")

	if c := codigo(a, "pode-abrir", "1"); c == 0 {
		t.Errorf("conta 1 desligada: pode-abrir = 0, quer recusa")
	}
	if c := codigo(a, "pode-abrir", "2"); c == 0 {
		t.Errorf("conta 2 em espera: pode-abrir = 0, quer recusa")
	}
	if c := codigo(a, "pode-abrir", "3"); c != 0 {
		t.Errorf("conta 3 livre: pode-abrir = %d, quer 0", c)
	}
}

func TestContaReligadaPeloPainelPodeAbrir(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.rodar("pause", "1")
	a.rodar("login", "1")

	if c := codigo(a, "pode-abrir", "1"); c != 0 {
		t.Fatalf("conta religada: pode-abrir = %d, quer 0", c)
	}
}

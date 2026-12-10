package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// O ⏻ desligar do painel chega enquanto o vigia recarrega a página (o serve roda os dois juntos): a pausa não pode se perder
// quando o vigia grava o que ele mesmo mudou na conta.
func TestPausaFeitaDuranteAPassadaDoVigiaNaoSePerde(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{} // preso carregando: a 2ª passada recarrega e grava a recarga
	a.nav.aoRecarregar = func(n int) {
		a.nav.aoRecarregar = nil
		var out bytes.Buffer
		if code := cli.Run([]string{"pause", "1"}, a.dep, &out); code != 0 {
			t.Fatalf("pause: %s", out.String())
		}
	}

	a.passadas(2)

	if s := a.rodar("status"); !strings.Contains(s, "conta 1: fechada, pausada") {
		t.Fatalf("status depois da passada:\n%s\nquer a conta 1 pausada", s)
	}
}

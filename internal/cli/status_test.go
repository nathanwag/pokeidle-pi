package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func TestStatusMostraEsperaPausaEORegistroDaRecompra(t *testing.T) {
	a := novoAmbiente(t, 1, 2, 3)
	a.u.ativas[1] = true
	a.u.ativas[2] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Ultra: "ligado", RecompraConfigurada: true,
		Recompra: json.RawMessage(`{"on":true,"connected":true,"gold":123456,"log":["10:00 recompra ligada","10:01 comprou Ultra Ball ×50 (−60.000 ouro)"]}`)}
	a.nav.leituras[2] = cli.Leitura{Tomada: true}
	a.rodar("watch", "--once")
	a.rodar("pause", "3")

	saida := a.rodar("status")

	for _, quer := range []string{
		"conta 1: rodando, no jogo, ULTRA ligado, recompra ligada, ouro 123456",
		"comprou Ultra Ball ×50",
		"conta 2: fechada, em espera desde 02/12 00:00 (conta aberta em outro lugar)",
		"conta 3: fechada, pausada",
		"conta 4: desabilitada",
	} {
		if !strings.Contains(saida, quer) {
			t.Errorf("status sem %q:\n%s", quer, saida)
		}
	}
}

func TestEvalRodaOScriptNaPaginaDaConta(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	a.rodar("eval", "1", "document.title")

	if len(a.nav.executados[1]) != 1 || a.nav.executados[1][0] != "document.title" {
		t.Fatalf("executados = %q", a.nav.executados[1])
	}
}

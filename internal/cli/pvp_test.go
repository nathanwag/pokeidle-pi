package cli_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func (a *ambiente) gravarPvp(n int, json string) {
	a.t.Helper()
	if err := os.WriteFile(filepath.Join(a.dep.Dir, "pvp-"+string(rune('0'+n))+".json"), []byte(json), 0o644); err != nil {
		a.t.Fatal(err)
	}
}

func TestFilaDePvpLigadaNaContaEMandadaParaAPagina(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarPvp(1, `{"on":true,"tela":"off","vel":0}`)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}

	a.rodar("watch", "--once")

	enviados := a.nav.pvps[1]
	if len(enviados) != 1 || !enviados[0].On {
		t.Fatalf("pedidos = %+v, quer a fila ligada", enviados)
	}
}

func TestFilaJaLigadaNaPaginaNaoEReenviada(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarPvp(1, `{"on":true,"tela":"off","vel":0}`)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")

	a.nav.leituras[1] = cli.Leitura{NoJogo: true, PvpLigado: true}
	a.rodar("watch", "--once")
	a.rodar("watch", "--once")

	if n := len(a.nav.pvps[1]); n != 1 {
		t.Fatalf("set mandado %d vezes, quer 1", n)
	}
}

func TestPaginaRecarregadaVoltaParaAFila(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarPvp(1, `{"on":true,"tela":"off","vel":0}`)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, PvpLigado: true}
	a.rodar("watch", "--once")

	a.nav.leituras[1] = cli.Leitura{NoJogo: true, PvpLigado: false}
	a.rodar("watch", "--once")

	if n := len(a.nav.pvps[1]); n != 2 {
		t.Fatalf("set mandado %d vezes, quer 2 (a página nova começa fora da fila)", n)
	}
}

func TestSemArquivoDePvpNaoMexeNaFila(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, PvpLigado: true}

	a.rodar("watch", "--once")

	if n := len(a.nav.pvps[1]); n != 0 {
		t.Fatalf("set mandado %d vezes sem arquivo", n)
	}
}

func TestDesligarAFilaPeloPainelGravaEMandaNaHora(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	code, corpo := a.api("PUT", "/api/contas/1/pvp", `{"on":false,"tela":"mini","vel":4}`)

	if code != http.StatusOK {
		t.Fatalf("código %d: %s", code, corpo)
	}
	enviados := a.nav.pvps[1]
	if len(enviados) != 1 || enviados[0] != (cli.Pvp{On: false, Tela: "mini", Vel: 4}) {
		t.Fatalf("pedidos = %+v", enviados)
	}
	if _, corpo := a.api("GET", "/api/contas/1/pvp", ""); !strings.Contains(corpo, `"vel":4`) {
		t.Fatalf("pvp guardado = %s", corpo)
	}
}

func TestPvpDeFabricaEDesligadoEEscondido(t *testing.T) {
	a := novoAmbiente(t, 1)

	_, corpo := a.api("GET", "/api/contas/1/pvp", "")

	if !strings.Contains(corpo, `"on":false`) || !strings.Contains(corpo, `"tela":"off"`) {
		t.Fatalf("pvp de fábrica = %s", corpo)
	}
}

func TestTelaDePvpDesconhecidaViraEscondida(t *testing.T) {
	a := novoAmbiente(t, 1)

	_, corpo := a.api("PUT", "/api/contas/1/pvp", `{"on":true,"tela":"gigante","vel":3}`)

	if !strings.Contains(corpo, `"tela":"off"`) || !strings.Contains(corpo, `"vel":0`) {
		t.Fatalf("pvp normalizado = %s (Deck: tela completa, mini ou off; vel 0 ou 1, 2, 4, 8, 16, 32)", corpo)
	}
}

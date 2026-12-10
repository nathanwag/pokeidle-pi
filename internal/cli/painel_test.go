package cli_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

func (a *ambiente) api(metodo, caminho, corpo string) (int, string) {
	a.t.Helper()
	req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	cli.Painel(a.dep).ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func TestLigarContaDesabilitadaHabilitaEAbre(t *testing.T) {
	a := novoAmbiente(t, 1)

	code, corpo := a.api("POST", "/api/contas/3/ligar", "")

	if code != http.StatusOK {
		t.Fatalf("código %d: %s", code, corpo)
	}
	if !a.u.habilitadas[3] || !slices.Equal(a.u.iniciadas, []int{3}) {
		t.Fatalf("habilitadas = %v, iniciadas = %v: quer a 3 habilitada e aberta", a.u.habilitadas, a.u.iniciadas)
	}
}

func TestDesligarPausaEFechaEAListaMostra(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	a.api("POST", "/api/contas/1/desligar", "")
	_, corpo := a.api("GET", "/api/contas", "")

	var contas []struct {
		N       int  `json:"n"`
		Ativa   bool `json:"ativa"`
		Pausada bool `json:"pausada"`
	}
	if err := json.Unmarshal([]byte(corpo), &contas); err != nil {
		t.Fatalf("lista não é JSON: %v\n%s", err, corpo)
	}
	if len(contas) != 4 || contas[0].N != 1 || contas[0].Ativa || !contas[0].Pausada {
		t.Fatalf("contas = %+v, quer a 1 fechada e pausada", contas)
	}
	if !slices.Equal(a.u.paradas, []int{1}) {
		t.Fatalf("paradas = %v", a.u.paradas)
	}
}

func TestReligarContaDesligadaTiraAPausa(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.api("POST", "/api/contas/1/desligar", "")

	a.api("POST", "/api/contas/1/ligar", "")

	if !slices.Equal(a.u.iniciadas, []int{1}) {
		t.Fatalf("iniciadas = %v", a.u.iniciadas)
	}
	if saida := a.rodar("ensure"); strings.Contains(saida, "pausada") {
		t.Fatalf("continua pausada:\n%s", saida)
	}
}

func TestRecompraSemArquivoVemComOsValoresDeFabricaDoDeckDesligada(t *testing.T) {
	a := novoAmbiente(t, 1)

	_, corpo := a.api("GET", "/api/contas/1/recompra", "")

	var r struct {
		On    bool `json:"on"`
		Balls struct {
			On         bool
			ID         int `json:"id"`
			Buy, Below int64
		} `json:"balls"`
		GoldFloor int64 `json:"goldFloor"`
	}
	if err := json.Unmarshal([]byte(corpo), &r); err != nil {
		t.Fatalf("%v: %s", err, corpo)
	}
	if r.On || r.Balls.ID != 1 || r.Balls.Buy != 500 || r.Balls.Below != 100 || r.GoldFloor != 10000 {
		t.Fatalf("recompra de fábrica = %+v (Deck: desligada, Poke Ball 500 abaixo de 100, ouro mínimo 10.000)", r)
	}
}

func TestSalvarRecompraGravaOArquivoEMandaNaHoraParaAContaAberta(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	code, corpo := a.api("PUT", "/api/contas/1/recompra", recompraPequena)

	if code != http.StatusOK {
		t.Fatalf("código %d: %s", code, corpo)
	}
	b, err := os.ReadFile(filepath.Join(a.dep.Dir, "recompra-1.json"))
	if err != nil || !strings.Contains(string(b), `"buy": 50`) {
		t.Fatalf("arquivo = %s (%v)", b, err)
	}
	if n := len(a.nav.recompras[1]); n != 1 {
		t.Fatalf("configure mandado %d vezes, quer 1 na hora", n)
	}
}

// Reenviar zera a pausa da recompra depois de falhas: o que o painel já mandou o vigia não manda de novo.
func TestRecompraSalvaPeloPainelNaoEReenviadaPeloVigia(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.api("PUT", "/api/contas/1/recompra", recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: true}

	a.rodar("watch", "--once")

	if n := len(a.nav.recompras[1]); n != 1 {
		t.Fatalf("configure mandado %d vezes, quer só o do painel", n)
	}
}

func TestRecompraInvalidaERecusada(t *testing.T) {
	a := novoAmbiente(t, 1)

	code, _ := a.api("PUT", "/api/contas/1/recompra", `{"on": tr`)

	if code != http.StatusBadRequest {
		t.Fatalf("código %d, quer 400", code)
	}
}

func TestLayoutPosicionaAsContasAbertasEFicaGuardado(t *testing.T) {
	a := novoAmbiente(t, 1, 2)
	a.u.ativas[1] = true
	a.u.ativas[2] = true

	a.api("POST", "/api/layout", `{"modo":"ampliada","conta":2}`)
	_, corpo := a.api("GET", "/api/layout", "")

	if a.nav.janelas[2] != (cli.Retangulo{X: 0, Y: 36, L: 1920, A: 1044}) || a.nav.janelas[1].X < 1920 {
		t.Fatalf("janelas = %+v", a.nav.janelas)
	}
	if !strings.Contains(corpo, `"ampliada"`) {
		t.Fatalf("layout guardado = %s", corpo)
	}
}

func TestUltraDeTodasMandaParaCadaContaAberta(t *testing.T) {
	a := novoAmbiente(t, 1, 2, 3)
	a.u.ativas[1] = true
	a.u.ativas[3] = true

	a.api("POST", "/api/ultra", `{"on":true}`)

	if !slices.Equal(a.nav.ultra[1], []bool{true}) || !slices.Equal(a.nav.ultra[3], []bool{true}) || len(a.nav.ultra[2]) != 0 {
		t.Fatalf("ULTRA pedido = %v", a.nav.ultra)
	}
}

func TestRecarregar(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	a.api("POST", "/api/contas/1/recarregar", "")

	if !slices.Equal(a.nav.recarregadas, []int{1}) {
		t.Fatalf("recarregadas = %v", a.nav.recarregadas)
	}
}

func TestLigarPeloPainelEsperaOLoginSemPorEmEspera(t *testing.T) {
	a := novoAmbiente(t)

	a.api("POST", "/api/contas/2/ligar", "")
	a.nav.leituras[2] = cli.Leitura{Login: true}
	a.rodar("watch", "--once")
	a.rodar("watch", "--once")

	if len(a.u.paradas) != 0 {
		t.Fatalf("paradas = %v: conta ligada pelo ⏻ na tela de login espera você entrar", a.u.paradas)
	}
}

func TestTamanhoNovoDaTelaReposicionaAsContasAbertas(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true

	code, corpo := a.api("POST", "/api/tela", `{"l":2048,"a":1104}`)

	if code != http.StatusOK {
		t.Fatalf("código %d: %s", code, corpo)
	}
	if a.nav.janelas[1] != (cli.Retangulo{X: 0, Y: 36, L: 1024, A: 534}) {
		t.Fatalf("janela da conta 1 = %+v", a.nav.janelas[1])
	}
	if _, corpo := a.api("GET", "/api/layout", ""); !strings.Contains(corpo, `"quadros"`) {
		t.Fatalf("o layout não diz onde fica cada quadro (o fundo desenha as contas desligadas): %s", corpo)
	}
}

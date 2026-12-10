package cli_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// O cabeçalho dentro do jogo não sabe (nem precisa saber) o número da conta: a ponte de cada conta resolve.
func TestCabecalhoPedeAcaoEAPonteResolveAConta(t *testing.T) {
	a := novoAmbiente(t, 2)
	a.u.ativas[2] = true
	atender := cli.AtenderPagina(cli.Painel(a.dep), 2)

	code, corpo := atender("POST", "recarregar", "")

	if code != http.StatusOK || !slices.Equal(a.nav.recarregadas, []int{2}) {
		t.Fatalf("código %d (%s), recarregadas = %v: quer a conta 2", code, corpo, a.nav.recarregadas)
	}
}

func TestCabecalhoDeUmaContaNaoMexeEmOutra(t *testing.T) {
	a := novoAmbiente(t, 1, 2)
	a.u.ativas[1] = true
	atender := cli.AtenderPagina(cli.Painel(a.dep), 2)

	for _, caminho := range []string{"/api/contas/1/desligar", "../1/desligar", "../../contas/1/desligar"} {
		if code, _ := atender("POST", caminho, ""); code != http.StatusNotFound {
			t.Errorf("%s: código %d, quer 404", caminho, code)
		}
	}
	if len(a.u.paradas) != 0 {
		t.Fatalf("paradas = %v", a.u.paradas)
	}
}

func TestDuploCliqueAmpliaAContaEDepoisVoltaParaAGrade(t *testing.T) {
	a := novoAmbiente(t, 1, 3)
	a.u.ativas[3] = true
	atender := cli.AtenderPagina(cli.Painel(a.dep), 3)

	atender("POST", "ampliar", "")
	if a.nav.janelas[3] != (cli.Retangulo{X: 0, Y: 36, L: 1920, A: 1044}) {
		t.Fatalf("janela da 3 = %+v, quer ampliada", a.nav.janelas[3])
	}
	atender("POST", "ampliar", "")
	if a.nav.janelas[3].L != 960 {
		t.Fatalf("janela da 3 = %+v, quer de volta na grade", a.nav.janelas[3])
	}
}

// O cabeçalho pergunta à ponte qual conta ele mostra: nada precisa ser injetado na página a cada documento novo.
func TestCabecalhoPerguntaAContaAPonte(t *testing.T) {
	a := novoAmbiente(t, 3)
	atender := cli.AtenderPagina(cli.Painel(a.dep), 3)

	code, corpo := atender("GET", "conta", "")

	var c cli.ContaPainel
	if code != http.StatusOK || json.Unmarshal([]byte(corpo), &c) != nil || c.N != 3 || !c.Habilitada {
		t.Fatalf("código %d, corpo %s: quer a conta 3", code, corpo)
	}
}

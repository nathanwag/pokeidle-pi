package sistema

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// jogoFalso imita o pedaço do app.html que a sonda e o Ultra tocam: o #app à vista, o interruptor das Configurações
// (liga o ULTRA e grava cfg-ultra) e o "Voltar ao jogo" da tela ULTRA.
const jogoFalso = `
globalThis.window = globalThis;
const store = {};
globalThis.localStorage = { getItem: (k) => (k in store ? store[k] : null), setItem: (k, v) => { store[k] = String(v); } };
const classes = new Set();
const lista = { contains: (c) => classes.has(c), add: (c) => classes.add(c), remove: (c) => classes.delete(c) };
const el = (click) => ({ classList: { contains: () => false }, click });
const elementos = {
  '#app': el(() => {}),
  '#btn-config': el(() => {}),
  '#cfg-ultra': el(() => { lista.add('modo-ultra'); store['cfg-ultra'] = '1'; }),
  '#ultra-sair': el(() => { lista.remove('modo-ultra'); store['cfg-ultra'] = '0'; }),
};
globalThis.document = { documentElement: { classList: lista }, querySelector: (s) => elementos[s] || null };
// O jogo abre já no ULTRA quando o jogador o escolheu antes (cfg-ultra).
globalThis.entrarSozinho = () => { store['cfg-ultra'] = '1'; lista.add('modo-ultra'); return true; };
globalThis.sairPeloJogo = () => { elementos['#ultra-sair'].click(); return true; };
`

// expressao devolve o JavaScript que o adaptador manda à página para f.
func expressao(t *testing.T, f func(Chromium)) string {
	t.Helper()
	porta, cmds := cdpFalso(t, `{"ultra":"fora"}`)
	f(Chromium{PortaBase: porta - 1})
	m := <-cmds
	js, _ := m["params"].(map[string]any)["expression"].(string)
	return js
}

// ultraLido roda os passos na página falsa e devolve o ULTRA que a sonda lê no fim.
func ultraLido(t *testing.T, passos ...string) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sem node: o JavaScript da página não roda aqui")
	}
	sonda := expressao(t, func(c Chromium) { _, _ = c.Ler(1) })
	var js strings.Builder
	js.WriteString(jogoFalso)
	for _, p := range passos {
		js.WriteString(p + ";\n")
	}
	js.WriteString("console.log(JSON.stringify((" + sonda + ").ultra));")
	saida, err := exec.Command(node, "-e", js.String()).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, saida)
	}
	var u string
	if err := json.Unmarshal(saida, &u); err != nil {
		t.Fatalf("a sonda devolveu %s", saida)
	}
	return u
}

func TestUltraDesligadoPeloPainelNaoEReligado(t *testing.T) {
	sonda := expressao(t, func(c Chromium) { _, _ = c.Ler(1) })
	desligar := expressao(t, func(c Chromium) { _ = c.Ultra(1, false) })

	if u := ultraLido(t, "entrarSozinho()", sonda, desligar); u != "saiu" {
		t.Fatalf("o jogo entrou no ULTRA sozinho e o ⚡ desligou: sonda lê %q, quer \"saiu\" (o vigia não religa)", u)
	}
}

func TestUltraDeixadoPeloJogoNaoEReligado(t *testing.T) {
	sonda := expressao(t, func(c Chromium) { _, _ = c.Ler(1) })

	if u := ultraLido(t, "entrarSozinho()", sonda, "sairPeloJogo()"); u != "saiu" {
		t.Fatalf("o jogador saiu do ULTRA pelo jogo: sonda lê %q, quer \"saiu\"", u)
	}
}

func TestUltraLigadoPeloVigiaEDeixadoNaoEReligado(t *testing.T) {
	ligar := expressao(t, func(c Chromium) { _ = c.Ultra(1, true) })

	if u := ultraLido(t, ligar, "sairPeloJogo()"); u != "saiu" {
		t.Fatalf("sonda lê %q, quer \"saiu\"", u)
	}
}

func TestPaginaQueNuncaEsteveNoUltraLeNormal(t *testing.T) {
	if u := ultraLido(t); u != "normal" {
		t.Fatalf("sonda lê %q, quer \"normal\" (o vigia liga uma vez)", u)
	}
}

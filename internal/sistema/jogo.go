package sistema

import (
	"encoding/json"
	"fmt"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// Tudo o que o painel e o vigia sabem do DOM do jogo (app.html) e das peças do Deck na página (recompra.js, pvp.js,
// limites.js) está neste arquivo. O cabeçalho (extensao/deck/deck-ui.js) repete os seletores da sonda.

// sonda lê a página sem mexer no jogo: o modal #sessao-tomada, o #login dentro do #portal e o #app. O ULTRA vem como no
// PokeIdle Deck; "saiu" é a página que já esteve no ULTRA (ligado pelo vigia ou pelo próprio jogo, visto pela sonda) e
// saiu dele, pelo jogo ou pelo ⚡ (para trocar a hunt, por exemplo): o vigia só religa uma vez por carregamento. A marca
// window.__pokeidleUltra é a única escrita da sonda e some quando a página recarrega.
const sonda = `(() => {
  const vis = (s) => { const el = document.querySelector(s); return !!el && !el.classList.contains('hidden'); };
  const r = window.__deckRecompra ? window.__deckRecompra.summary() : null;
  const ligado = document.documentElement.classList.contains('modo-ultra');
  if (ligado) window.__pokeidleUltra = 1;
  const ultra = ligado ? 'ligado'
    : window.__pokeidleUltra ? 'saiu'
    : localStorage.getItem('cfg-ultra') === '1' ? 'escolhido'
    : vis('#app') ? 'normal' : 'fora';
  return { tomada: vis('#sessao-tomada'), login: vis('#portal') && vis('#login'), noJogo: vis('#app'),
    recompraConfigurada: !!(r && r.configured), ultra, recompra: r,
    fps: +window.__deckFps || 0,
    pvpLigado: (() => { try { return !!window.__deckPvp?.status().on; } catch { return false; } })() };
})()`

func (c Chromium) Ler(n int) (cli.Leitura, error) {
	var l cli.Leitura
	v, err := c.avaliar(n, sonda)
	if err != nil {
		return l, err
	}
	return l, json.Unmarshal(v, &l)
}

// executar roda um pedido que devolve true quando a página o fez; qualquer outra resposta é erro.
func (c Chromium) executar(n int, js string) error {
	v, err := c.avaliar(n, js)
	if err != nil {
		return err
	}
	if string(v) != "true" {
		return fmt.Errorf("a página não fez o pedido (respondeu %s)", v)
	}
	return nil
}

// Ultra segue o caminho do jogador, como o SetUltraScript do Deck: liga pelo interruptor das Configurações e
// desliga pelo "Voltar ao jogo" da tela ULTRA; a escolha fica no localStorage do jogo (cfg-ultra).
// window.__pokeidleUltra marca a página que já esteve no ULTRA ou que o jogador tirou dele: a sonda passa a ler "saiu" e
// o vigia não religa. Ligar só marca se ligou: o interruptor fora da tela fica para a próxima passada.
func (c Chromium) Ultra(n int, on bool) error {
	js := `(() => { const ligado = () => document.documentElement.classList.contains('modo-ultra'); if (ligado()) return true;` +
		` document.querySelector('#btn-config')?.click(); document.querySelector('#cfg-ultra')?.click();` +
		` if (ligado()) window.__pokeidleUltra = 1; return ligado(); })()`
	if !on {
		js = `(() => { window.__pokeidleUltra = 1; document.querySelector('#ultra-sair')?.click(); localStorage.setItem('cfg-ultra', '0');` +
			` return !document.documentElement.classList.contains('modo-ultra'); })()`
	}
	return c.executar(n, js)
}

// Ritmo: o limites.js lê os dois valores a cada quadro.
func (c Chromium) Ritmo(n int, fps, spriteMs int) error {
	return c.executar(n, fmt.Sprintf("window.__deckFps = %d; window.__deckSpriteMs = %d; true", fps, spriteMs))
}

func (c Chromium) Recompra(n int, cfg cli.Recompra) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return c.executar(n, "window.__deckRecompra ? window.__deckRecompra.configure("+string(b)+") : false")
}

// Pvp é o SetScript do Deck: a tela e a velocidade primeiro, para a 1ª volta ligada já usar a tela.
func (c Chromium) Pvp(n int, p cli.Pvp) error {
	cfg, _ := json.Marshal(struct {
		Tela string  `json:"tela"`
		Vel  float64 `json:"vel"`
	}{p.Tela, p.Vel})
	return c.executar(n, fmt.Sprintf("window.__deckPvp ? (window.__deckPvp.config(%s), window.__deckPvp.set(%t)) : false", cfg, p.On))
}

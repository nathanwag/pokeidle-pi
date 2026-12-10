package sistema

import (
	"encoding/json"
	"fmt"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// Tudo o que o painel e o vigia sabem do DOM do jogo (app.html) e das peças do Deck na página (recompra.js, pvp.js,
// limites.js) está neste arquivo. O cabeçalho (extensao/deck/deck-ui.js) repete os seletores da sonda.

// sonda lê a página sem mexer nela: o modal #sessao-tomada, o #login dentro do #portal e o #app. O ULTRA vem como no
// PokeIdle Deck; "saiu" é o ULTRA que o vigia já religou nesta página e o jogador desligou (para trocar a hunt, por
// exemplo): o vigia só religa uma vez por carregamento.
const sonda = `(() => {
  const vis = (s) => { const el = document.querySelector(s); return !!el && !el.classList.contains('hidden'); };
  const r = window.__deckRecompra ? window.__deckRecompra.summary() : null;
  const ultra = document.documentElement.classList.contains('modo-ultra') ? 'ligado'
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

// Ultra segue o caminho do jogador, como o SetUltraScript do Deck: liga pelo interruptor das Configurações e
// desliga pelo "Voltar ao jogo" da tela ULTRA; a escolha fica no localStorage do jogo (cfg-ultra).
// window.__pokeidleUltra marca a página: se o jogador sair do ULTRA nela, a sonda lê "saiu" e o vigia não religa.
func (c Chromium) Ultra(n int, on bool) error {
	js := `(() => { if (document.documentElement.classList.contains('modo-ultra')) return true;` +
		` window.__pokeidleUltra = 1; document.querySelector('#btn-config')?.click(); document.querySelector('#cfg-ultra')?.click();` +
		` return document.documentElement.classList.contains('modo-ultra'); })()`
	if !on {
		js = `(() => { document.querySelector('#ultra-sair')?.click(); localStorage.setItem('cfg-ultra', '0');` +
			` return !document.documentElement.classList.contains('modo-ultra'); })()`
	}
	_, err := c.avaliar(n, js)
	return err
}

// Ritmo: o limites.js lê os dois valores a cada quadro.
func (c Chromium) Ritmo(n int, fps, spriteMs int) error {
	_, err := c.avaliar(n, fmt.Sprintf("window.__deckFps = %d; window.__deckSpriteMs = %d; true", fps, spriteMs))
	return err
}

func (c Chromium) Recompra(n int, cfg cli.Recompra) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = c.avaliar(n, "window.__deckRecompra ? window.__deckRecompra.configure("+string(b)+") : false")
	return err
}

// Pvp é o SetScript do Deck: a tela e a velocidade primeiro, para a 1ª volta ligada já usar a tela.
func (c Chromium) Pvp(n int, p cli.Pvp) error {
	cfg, _ := json.Marshal(map[string]any{"tela": p.Tela, "vel": p.Vel})
	_, err := c.avaliar(n, fmt.Sprintf("window.__deckPvp ? ((window.__deckPvp.config && window.__deckPvp.config(%s)), window.__deckPvp.set(%t)) : false", cfg, p.On))
	return err
}

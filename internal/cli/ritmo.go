package cli

import (
	"fmt"
	"io"
)

// O ritmo do jogo: o do Deck (15 quadros/s, sprites a cada 660 ms) quando ninguém olha, e mais fluido com o
// visualizador aberto, para navegar no jogo. O limites.js lê os dois valores a cada quadro: muda na hora.
const (
	fpsSozinho, spriteSozinho = 15, 660
	fpsVendo, spriteVendo     = 30, 330
)

func ritmoQuerido(d Deps) (fps, sprite int, ok bool) {
	if d.Visualizador == nil {
		return 0, 0, false
	}
	if d.Visualizador() {
		return fpsVendo, spriteVendo, true
	}
	return fpsSozinho, spriteSozinho, true
}

// ajustarRitmo põe a página no ritmo de agora, se ela estiver em outro.
func ajustarRitmo(d Deps, n int, l Leitura, out io.Writer) {
	fps, sprite, ok := ritmoQuerido(d)
	if !ok || int(l.Fps) == fps {
		return
	}
	js := fmt.Sprintf("window.__deckFps = %d; window.__deckSpriteMs = %d; true", fps, sprite)
	if err := d.Navegador.Executar(n, js); err != nil {
		fmt.Fprintf(out, "conta %d: ritmo não mudou: %v\n", n, err)
		return
	}
	fmt.Fprintf(out, "conta %d: %d quadros/s\n", n, fps)
}

// ritmo é o `pokeidle ritmo`: o painel chama quando o visualizador conecta ou desconecta.
func ritmo(d Deps, out io.Writer) int {
	for n := 1; n <= d.Contas; n++ {
		if !d.Unidades.Ativa(n) {
			continue
		}
		l, err := d.Navegador.Ler(n)
		if err != nil {
			continue
		}
		ajustarRitmo(d, n, l, out)
	}
	return 0
}

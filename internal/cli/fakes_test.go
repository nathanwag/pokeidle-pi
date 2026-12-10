package cli_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// unidades finge o systemd: as contas habilitadas e as que estão rodando.
type unidades struct {
	habilitadas map[int]bool
	ativas      map[int]bool
	iniciadas   []int
	paradas     []int
}

func novasUnidades(habilitadas ...int) *unidades {
	u := &unidades{habilitadas: map[int]bool{}, ativas: map[int]bool{}}
	for _, n := range habilitadas {
		u.habilitadas[n] = true
	}
	return u
}

func (u *unidades) Habilitada(n int) bool { return u.habilitadas[n] }
func (u *unidades) Ativa(n int) bool      { return u.ativas[n] }
func (u *unidades) Iniciar(n int) error {
	u.iniciadas = append(u.iniciadas, n)
	u.ativas[n] = true
	return nil
}
func (u *unidades) Parar(n int) error {
	u.paradas = append(u.paradas, n)
	u.ativas[n] = false
	return nil
}
func (u *unidades) Habilitar(n int) error {
	u.habilitadas[n] = true
	return nil
}

// navegador finge as páginas do jogo: o que cada conta mostra, o que foi pedido a ela e onde fica a janela.
type navegador struct {
	leituras     map[int]cli.Leitura
	ultra        map[int][]bool
	ritmos       map[int][]int
	recompras    map[int][]cli.Recompra
	pvps         map[int][]cli.Pvp
	avaliados    map[int][]string
	janelas      map[int]cli.Retangulo
	recarregadas []int
}

func novoNavegador() *navegador {
	return &navegador{leituras: map[int]cli.Leitura{}, ultra: map[int][]bool{}, ritmos: map[int][]int{},
		recompras: map[int][]cli.Recompra{}, pvps: map[int][]cli.Pvp{}, avaliados: map[int][]string{},
		janelas: map[int]cli.Retangulo{}}
}

// pedidos conta tudo o que mudou a página da conta (fora ler, recarregar e posicionar).
func (b *navegador) pedidos(n int) int {
	return len(b.ultra[n]) + len(b.ritmos[n]) + len(b.recompras[n]) + len(b.pvps[n])
}

func (b *navegador) Ler(n int) (cli.Leitura, error) { return b.leituras[n], nil }
func (b *navegador) Ultra(n int, on bool) error {
	b.ultra[n] = append(b.ultra[n], on)
	return nil
}
func (b *navegador) Ritmo(n int, fps, spriteMs int) error {
	b.ritmos[n] = append(b.ritmos[n], fps)
	return nil
}
func (b *navegador) Recompra(n int, cfg cli.Recompra) error {
	b.recompras[n] = append(b.recompras[n], cfg)
	return nil
}
func (b *navegador) Pvp(n int, p cli.Pvp) error {
	b.pvps[n] = append(b.pvps[n], p)
	return nil
}
func (b *navegador) Avaliar(n int, js string) (json.RawMessage, error) {
	b.avaliados[n] = append(b.avaliados[n], js)
	return json.RawMessage(`"ok"`), nil
}
func (b *navegador) Recarregar(n int) error {
	b.recarregadas = append(b.recarregadas, n)
	return nil
}
func (b *navegador) Posicionar(n int, r cli.Retangulo) error {
	b.janelas[n] = r
	return nil
}

type ambiente struct {
	t   *testing.T
	dep cli.Deps
	u   *unidades
	nav *navegador
}

func novoAmbiente(t *testing.T, habilitadas ...int) *ambiente {
	u := novasUnidades(habilitadas...)
	nav := novoNavegador()
	agora := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	return &ambiente{t: t, u: u, nav: nav, dep: cli.Deps{
		Dir: t.TempDir(), Contas: 4, Unidades: u, Navegador: nav, Agora: func() time.Time { return agora },
	}}
}

func (a *ambiente) rodar(args ...string) string {
	a.t.Helper()
	var out bytes.Buffer
	if code := cli.Run(args, a.dep, &out); code != 0 {
		a.t.Fatalf("pokeidle %v: código %d, saída:\n%s", args, code, out.String())
	}
	return out.String()
}

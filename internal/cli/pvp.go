package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"

	"github.com/nathanwag/pokeidle-server/internal/conta"
)

// Pvp é a fila de PvP do Deck (⚔): ligada, a pvp.js mantém a conta na fila do ranqueado. Tela é como as partidas
// aparecem (completa, mini ou off = escondida) e Vel a velocidade do replay (0 = a do jogo).
type Pvp struct {
	On   bool    `json:"on"`
	Tela string  `json:"tela"`
	Vel  float64 `json:"vel"`
}

// As de PvpScreens no Pvp.cs do Deck.
var velocidadesPvp = []float64{1, 2, 4, 8, 16, 32}

func (p Pvp) normalizado() Pvp {
	if p.Tela != "completa" && p.Tela != "mini" {
		p.Tela = "off"
	}
	if !slices.Contains(velocidadesPvp, p.Vel) {
		p.Vel = 0
	}
	return p
}

// scriptPvp é o SetScript do Deck: a tela e a velocidade primeiro, para a 1ª volta ligada já usar a tela.
func (p Pvp) script() string {
	cfg, _ := json.Marshal(map[string]any{"tela": p.Tela, "vel": p.Vel})
	return fmt.Sprintf("window.__deckPvp ? ((window.__deckPvp.config && window.__deckPvp.config(%s)), window.__deckPvp.set(%t)) : false", cfg, p.On)
}

func arquivoPvp(d Deps, n int) string { return filepath.Join(d.Dir, fmt.Sprintf("pvp-%d.json", n)) }

func lerPvp(d Deps, n int) (Pvp, bool, error) {
	b, err := os.ReadFile(arquivoPvp(d, n))
	if errors.Is(err, os.ErrNotExist) {
		return Pvp{Tela: "off"}, false, nil
	}
	if err != nil {
		return Pvp{}, false, err
	}
	var p Pvp
	if err := json.Unmarshal(b, &p); err != nil {
		return Pvp{}, false, err
	}
	return p.normalizado(), true, nil
}

func marcaPvp(p Pvp) string {
	b, _ := json.Marshal(p)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// configurarPvp põe a página no estado do pvp-N.json. A página recarregada começa fora da fila; fora isso só manda
// quando a configuração muda.
func configurarPvp(d Deps, n int, l Leitura, e *conta.Estado, out io.Writer) {
	p, existe, err := lerPvp(d, n)
	if err != nil {
		fmt.Fprintf(out, "conta %d: pvp-%d.json ilegível: %v\n", n, n, err)
		return
	}
	if !existe {
		return
	}
	marca := marcaPvp(p)
	if l.PvpLigado == p.On && marca == e.PvpEnviado {
		return
	}
	if err := d.Navegador.Executar(n, p.script()); err != nil {
		fmt.Fprintf(out, "conta %d: fila de PvP não configurada: %v\n", n, err)
		return
	}
	e.PvpEnviado = marca
	if p.On {
		fmt.Fprintf(out, "conta %d: fila de PvP ligada\n", n)
	} else {
		fmt.Fprintf(out, "conta %d: fila de PvP desligada\n", n)
	}
}

func rotasPvp(m *http.ServeMux, d Deps, store conta.Store) {
	m.HandleFunc("GET /api/contas/{n}/pvp", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		p, _, err := lerPvp(d, n)
		if err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		responder(w, p)
	}))
	m.HandleFunc("PUT /api/contas/{n}/pvp", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		var p Pvp
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			falhar(w, http.StatusBadRequest, "pvp inválido: "+err.Error())
			return
		}
		p = p.normalizado()
		b, _ := json.Marshal(p)
		if err := os.WriteFile(arquivoPvp(d, n), b, 0o644); err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		if d.Unidades.Ativa(n) {
			if err := d.Navegador.Executar(n, p.script()); err == nil {
				_ = mudar(store, n, func(e *conta.Estado) { e.PvpEnviado = marcaPvp(p) })
			}
		}
		responder(w, p)
	}))
}

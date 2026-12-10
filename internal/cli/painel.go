package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/nathanwag/pokeidle-server/internal/conta"
)

// Painel é a API do fundo do deck e dos cabeçalhos das contas. Só escuta em 127.0.0.1: o fundo é
// uma janela da própria tela virtual, e os botões dentro do jogo chegam pela ponte do CDP, não pela rede.
func Painel(d Deps) http.Handler {
	store := conta.Store{Dir: d.Dir}
	m := http.NewServeMux()

	m.HandleFunc("GET /api/contas", func(w http.ResponseWriter, r *http.Request) {
		responder(w, listarContas(d, store))
	})
	// O cabeçalho dentro do jogo pergunta qual conta ele mostra (a ponte da conta põe o número no caminho).
	m.HandleFunc("GET /api/contas/{n}/conta", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		responder(w, contaPainel(d, store, n))
	}))
	m.HandleFunc("POST /api/contas/{n}/ligar", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		if !d.Unidades.Habilitada(n) {
			if err := d.Unidades.Habilitar(n); err != nil {
				falhar(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
		// Ligar pelo ⏻ é você na frente da tela: se o jogo pedir login, a conta espera você entrar em vez de fechar.
		rodarComando(w, func(out io.Writer) int { return login(d, store, n, out) })
	}))
	m.HandleFunc("POST /api/contas/{n}/desligar", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		rodarComando(w, func(out io.Writer) int { return pause(d, store, n, out) })
	}))
	m.HandleFunc("POST /api/contas/{n}/recarregar", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		if err := d.Navegador.Recarregar(n); err != nil {
			falhar(w, http.StatusBadGateway, err.Error())
			return
		}
		responder(w, map[string]bool{"ok": true})
	}))
	m.HandleFunc("POST /api/contas/{n}/ultra", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		var p struct{ On bool }
		if json.NewDecoder(r.Body).Decode(&p) != nil {
			falhar(w, http.StatusBadRequest, "corpo: {\"on\": true|false}")
			return
		}
		if err := d.Navegador.Ultra(n, p.On); err != nil {
			falhar(w, http.StatusBadGateway, err.Error())
			return
		}
		responder(w, map[string]bool{"ok": true})
	}))
	m.HandleFunc("POST /api/ultra", func(w http.ResponseWriter, r *http.Request) {
		var p struct{ On bool }
		if json.NewDecoder(r.Body).Decode(&p) != nil {
			falhar(w, http.StatusBadRequest, "corpo: {\"on\": true|false}")
			return
		}
		for n := 1; n <= d.Contas; n++ {
			if d.Unidades.Ativa(n) {
				_ = d.Navegador.Ultra(n, p.On)
			}
		}
		responder(w, map[string]bool{"ok": true})
	})
	m.HandleFunc("GET /api/contas/{n}/recompra", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		cfg, _, err := lerRecompra(d, n)
		if err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		responder(w, cfg)
	}))
	m.HandleFunc("PUT /api/contas/{n}/recompra", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		var cfg Recompra
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			falhar(w, http.StatusBadRequest, "recompra inválida: "+err.Error())
			return
		}
		cfg = cfg.normalizada()
		b, _ := json.MarshalIndent(cfg, "", "  ")
		if err := os.WriteFile(arquivoRecompra(d, n), b, 0o644); err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		// Manda na hora para a conta aberta, sem esperar a próxima passada do vigia.
		if d.Unidades.Ativa(n) {
			if err := d.Navegador.Recompra(n, cfg); err == nil {
				_ = mudar(store, n, func(e *conta.Estado) { e.RecompraEnviada = marca(cfg) })
			}
		}
		responder(w, cfg)
	}))
	rotasPvp(m, d, store)
	m.HandleFunc("GET /api/layout", func(w http.ResponseWriter, r *http.Request) {
		l, t := lerLayout(d), lerTela(d)
		responder(w, map[string]any{"modo": l.Modo, "conta": l.Conta, "tela": t, "quadros": Posicoes(l, t)})
	})
	m.HandleFunc("POST /api/tela", func(w http.ResponseWriter, r *http.Request) {
		var t Tela
		if json.NewDecoder(r.Body).Decode(&t) != nil || t.L < 640 || t.A < 400 {
			falhar(w, http.StatusBadRequest, "tela: {\"l\": largura, \"a\": altura}, no mínimo 640×400")
			return
		}
		if t != lerTela(d) {
			b, _ := json.Marshal(t)
			if err := os.WriteFile(filepath.Join(d.Dir, "tela.json"), b, 0o644); err != nil {
				falhar(w, http.StatusInternalServerError, err.Error())
				return
			}
			posicionar(d, lerLayout(d))
		}
		responder(w, t)
	})
	// Duplo clique no cabeçalho: amplia a conta, ou volta para a grade se ela já está ampliada (como no Deck).
	m.HandleFunc("POST /api/contas/{n}/ampliar", comConta(d, func(w http.ResponseWriter, r *http.Request, n int) {
		l := Layout{Modo: "ampliada", Conta: n}
		if atual := lerLayout(d); atual.Modo == "ampliada" && atual.Conta == n {
			l = Layout{Modo: "grade"}
		}
		if err := gravarLayout(d, l); err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		responder(w, l)
	}))
	m.HandleFunc("POST /api/layout", func(w http.ResponseWriter, r *http.Request) {
		var l Layout
		if json.NewDecoder(r.Body).Decode(&l) != nil || (l.Modo != "grade" && l.Modo != "colunas" && l.Modo != "ampliada") {
			falhar(w, http.StatusBadRequest, "layout: grade, colunas ou ampliada (com conta)")
			return
		}
		if err := gravarLayout(d, l); err != nil {
			falhar(w, http.StatusInternalServerError, err.Error())
			return
		}
		responder(w, l)
	})
	return m
}

func comConta(d Deps, f func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil || n < 1 || n > d.Contas {
			falhar(w, http.StatusNotFound, "conta inválida")
			return
		}
		f(w, r, n)
	}
}

// rodarComando reaproveita os comandos da CLI (pause, resume) e devolve a saída deles.
func rodarComando(w http.ResponseWriter, f func(io.Writer) int) {
	var out bytes.Buffer
	if f(&out) != 0 {
		falhar(w, http.StatusInternalServerError, out.String())
		return
	}
	responder(w, map[string]string{"saida": out.String()})
}

func responder(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

func falhar(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

// ContaPainel é uma conta como o fundo do deck e o cabeçalho mostram.
type ContaPainel struct {
	N               int            `json:"n"`
	Habilitada      bool           `json:"habilitada"`
	Ativa           bool           `json:"ativa"`
	Pausada         bool           `json:"pausada"`
	Espera          *conta.Espera  `json:"espera,omitempty"`
	AguardandoLogin bool           `json:"aguardandoLogin,omitempty"`
	Leitura         *ultimaLeitura `json:"leitura,omitempty"`
}

func listarContas(d Deps, store conta.Store) []ContaPainel {
	var r []ContaPainel
	for n := 1; n <= d.Contas; n++ {
		r = append(r, contaPainel(d, store, n))
	}
	return r
}

func contaPainel(d Deps, store conta.Store, n int) ContaPainel {
	e, _ := store.Load(n)
	c := ContaPainel{N: n, Habilitada: d.Unidades.Habilitada(n), Ativa: d.Unidades.Ativa(n), Pausada: e.Pausada,
		Espera: e.Espera, AguardandoLogin: e.AguardandoLogin}
	if c.Ativa {
		var u ultimaLeitura
		if b, err := os.ReadFile(arquivoLeitura(d, n)); err == nil && json.Unmarshal(b, &u) == nil {
			c.Leitura = &u
		}
	}
	return c
}

// Recompra é o RestockConfig do PokeIdle Deck (deck.json → Restock), no formato que o recompra.js recebe.
type Recompra struct {
	On          bool        `json:"on"`
	Balls       RegraCompra `json:"balls"`
	Revives     RegraCompra `json:"revives"`
	Potions     RegraCompra `json:"potions"`
	PotionFirst bool        `json:"potionFirst"`
	GoldFloor   int64       `json:"goldFloor"`
}

type RegraCompra struct {
	On    bool  `json:"on"`
	ID    int   `json:"id"`
	Buy   int64 `json:"buy"`
	Below int64 `json:"below"`
}

// Os valores de fábrica do Deck (Restock.cs): pequenos, para quem está começando, e desligada.
func recompraDeFabrica() Recompra {
	return Recompra{
		Balls:       RegraCompra{On: true, ID: 1, Buy: 500, Below: 100},
		Revives:     RegraCompra{On: true, Buy: 10, Below: 3},
		Potions:     RegraCompra{On: true, Buy: 100, Below: 30},
		PotionFirst: true,
		GoldFloor:   10_000,
	}
}

const maxEstoque = 10_000_000 // Restock.MaxStock do Deck

func (c Recompra) normalizada() Recompra {
	for _, r := range []*RegraCompra{&c.Balls, &c.Revives, &c.Potions} {
		r.Buy = min(max(r.Buy, 0), maxEstoque)
		r.Below = min(max(r.Below, 0), maxEstoque)
		r.ID = max(r.ID, 0)
	}
	c.GoldFloor = max(c.GoldFloor, 0)
	return c
}

func arquivoRecompra(d Deps, n int) string {
	return filepath.Join(d.Dir, fmt.Sprintf("recompra-%d.json", n))
}

// lerRecompra completa o arquivo com os valores de fábrica; sem arquivo, são eles, e existe diz que não há.
func lerRecompra(d Deps, n int) (cfg Recompra, existe bool, err error) {
	b, err := os.ReadFile(arquivoRecompra(d, n))
	if errors.Is(err, os.ErrNotExist) {
		return recompraDeFabrica(), false, nil
	}
	if err != nil {
		return Recompra{}, false, err
	}
	cfg = recompraDeFabrica()
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Recompra{}, false, err
	}
	return cfg.normalizada(), true, nil
}

func lerLayout(d Deps) Layout {
	l := Layout{Modo: "grade"}
	if b, err := os.ReadFile(filepath.Join(d.Dir, "layout.json")); err == nil {
		_ = json.Unmarshal(b, &l)
	}
	return l
}

// gravarLayout guarda o layout e põe as janelas abertas no lugar dele.
func gravarLayout(d Deps, l Layout) error {
	b, _ := json.Marshal(l)
	if err := os.WriteFile(filepath.Join(d.Dir, "layout.json"), b, 0o644); err != nil {
		return err
	}
	posicionar(d, l)
	return nil
}

func posicionar(d Deps, l Layout) {
	pos := Posicoes(l, lerTela(d))
	for n := 1; n <= d.Contas; n++ {
		if d.Unidades.Ativa(n) {
			_ = d.Navegador.Posicionar(n, pos[n])
		}
	}
}

package sistema

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// Chromium fala com o navegador de cada conta pela porta de depuração (só 127.0.0.1): conta N em PortaBase+N.
type Chromium struct{ PortaBase int }

// sonda lê a página sem mexer nela. Os seletores são os do jogo (app.html): o modal #sessao-tomada, o #login dentro
// do #portal e o #app. O ULTRA vem como no PokeIdle Deck; "saiu" é o ULTRA que o vigia já religou nesta página e
// o jogador desligou (para trocar a hunt, por exemplo): o vigia só religa uma vez por carregamento.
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

func (c Chromium) Executar(n int, js string) error {
	_, err := c.avaliar(n, js)
	return err
}

func (c Chromium) Recarregar(n int) error {
	return c.comSessao(n, func(ctx context.Context, s *sessao) error {
		_, err := s.chamar(ctx, "Page.reload", map[string]any{"ignoreCache": true})
		return err
	})
}

// Posicionar move a janela da conta; só mexe se ela não estiver no lugar (o vigia chama a cada passada).
func (c Chromium) Posicionar(n int, r cli.Retangulo) error {
	return c.comSessao(n, func(ctx context.Context, s *sessao) error {
		v, err := s.chamar(ctx, "Browser.getWindowForTarget", nil)
		if err != nil {
			return err
		}
		var w struct {
			WindowID int `json:"windowId"`
			Bounds   struct {
				Left, Top, Width, Height int
				WindowState              string
			} `json:"bounds"`
		}
		if err := json.Unmarshal(v, &w); err != nil {
			return err
		}
		b := w.Bounds
		if b.WindowState == "normal" && b.Left == r.X && b.Top == r.Y && b.Width == r.L && b.Height == r.A {
			return nil
		}
		if b.WindowState != "normal" {
			if _, err := s.chamar(ctx, "Browser.setWindowBounds", map[string]any{"windowId": w.WindowID,
				"bounds": map[string]any{"windowState": "normal"}}); err != nil {
				return err
			}
		}
		_, err = s.chamar(ctx, "Browser.setWindowBounds", map[string]any{"windowId": w.WindowID,
			"bounds": map[string]any{"left": r.X, "top": r.Y, "width": r.L, "height": r.A}})
		return err
	})
}

func (c Chromium) avaliar(n int, js string) (json.RawMessage, error) {
	var valor json.RawMessage
	err := c.comSessao(n, func(ctx context.Context, s *sessao) error {
		var err error
		valor, err = s.avaliar(ctx, js)
		return err
	})
	return valor, err
}

func (c Chromium) comSessao(n int, f func(context.Context, *sessao) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	s, err := c.abrir(ctx, n)
	if err != nil {
		return err
	}
	defer s.conn.CloseNow()
	return f(ctx, s)
}

// Ponte mantém uma sessão aberta com a página da conta para os botões do cabeçalho dentro do jogo: a página chama
// window.__deckChamar(json) (um binding do CDP, sem rede) e recebe a resposta em window.__deckResposta. A
// página também fica sabendo qual conta ela é (window.__deckConta). Se a janela fecha, tenta de novo a cada 5 s.
func (c Chromium) Ponte(ctx context.Context, n int, atender func(metodo, caminho, corpo string) (int, string)) {
	for ctx.Err() == nil {
		if err := c.ponte(ctx, n, atender); err != nil && ctx.Err() == nil {
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
			}
		}
	}
}

func (c Chromium) ponte(ctx context.Context, n int, atender func(metodo, caminho, corpo string) (int, string)) error {
	abrir, cancel := context.WithTimeout(ctx, 15*time.Second)
	s, err := c.abrir(abrir, n)
	cancel()
	if err != nil {
		return err
	}
	defer s.conn.CloseNow()
	conta := fmt.Sprintf("window.__deckConta = %d;", n)
	for _, passo := range []struct {
		metodo string
		params map[string]any
	}{
		{"Runtime.enable", nil},
		{"Runtime.addBinding", map[string]any{"name": "__deckChamar"}},
		{"Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": conta}},
		{"Runtime.evaluate", map[string]any{"expression": conta + " window.__deckPronto?.();"}},
	} {
		if _, err := s.chamar(ctx, passo.metodo, passo.params); err != nil {
			return err
		}
	}
	for {
		ev, err := s.evento(ctx)
		if err != nil {
			return err
		}
		if ev.Method == "Runtime.executionContextCreated" {
			// Documento novo na aba (o jogo redireciona e recarrega): o addScriptToEvaluateOnNewDocument nem sempre
			// chega a ele, e sem o __deckConta os botões do cabeçalho pedem /api/contas/undefined.
			var c struct {
				Context struct {
					ID      int `json:"id"`
					AuxData struct {
						IsDefault bool `json:"isDefault"`
					} `json:"auxData"`
				} `json:"context"`
			}
			if json.Unmarshal(ev.Params, &c) == nil && c.Context.AuxData.IsDefault {
				if err := s.enviar(ctx, "Runtime.evaluate", map[string]any{"contextId": c.Context.ID,
					"expression": conta + " window.__deckPronto?.();"}); err != nil {
					return err
				}
			}
			continue
		}
		if ev.Method != "Runtime.bindingCalled" {
			continue
		}
		var b struct{ Name, Payload string }
		if json.Unmarshal(ev.Params, &b) != nil || b.Name != "__deckChamar" {
			continue
		}
		var p struct {
			ID      int    `json:"id"`
			Metodo  string `json:"metodo"`
			Caminho string `json:"caminho"`
			Corpo   string `json:"corpo"`
		}
		if json.Unmarshal([]byte(b.Payload), &p) != nil || !strings.HasPrefix(p.Caminho, "/api/") {
			continue
		}
		code, corpo := atender(p.Metodo, p.Caminho, p.Corpo)
		resposta, _ := json.Marshal(corpo)
		js := fmt.Sprintf("window.__deckResposta?.(%d, %d, %s)", p.ID, code, resposta)
		if err := s.enviar(ctx, "Runtime.evaluate", map[string]any{"expression": js}); err != nil {
			return err
		}
	}
}

// sessao é uma conexão CDP com a aba do jogo de uma conta.
type sessao struct {
	conn    *websocket.Conn
	proximo int
	fila    []mensagem // eventos que chegaram enquanto esperava uma resposta
}

type mensagem struct {
	ID     int             `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (c Chromium) abrir(ctx context.Context, n int) (*sessao, error) {
	ws, err := c.pagina(ctx, n)
	if err != nil {
		return nil, err
	}
	conn, _, err := websocket.Dial(ctx, ws, nil)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(8 << 20)
	return &sessao{conn: conn}, nil
}

func (s *sessao) enviar(ctx context.Context, metodo string, params map[string]any) error {
	s.proximo++
	if params == nil {
		params = map[string]any{}
	}
	b, _ := json.Marshal(map[string]any{"id": s.proximo, "method": metodo, "params": params})
	return s.conn.Write(ctx, websocket.MessageText, b)
}

func (s *sessao) ler(ctx context.Context) (mensagem, error) {
	var m mensagem
	_, b, err := s.conn.Read(ctx)
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(b, &m)
}

func (s *sessao) chamar(ctx context.Context, metodo string, params map[string]any) (json.RawMessage, error) {
	if err := s.enviar(ctx, metodo, params); err != nil {
		return nil, err
	}
	id := s.proximo
	for {
		m, err := s.ler(ctx)
		if err != nil {
			return nil, err
		}
		if m.Method != "" {
			s.fila = append(s.fila, m)
			continue
		}
		if m.ID != id {
			continue
		}
		if m.Error != nil {
			return nil, errors.New(m.Error.Message)
		}
		return m.Result, nil
	}
}

func (s *sessao) evento(ctx context.Context) (mensagem, error) {
	if len(s.fila) > 0 {
		m := s.fila[0]
		s.fila = s.fila[1:]
		return m, nil
	}
	for {
		m, err := s.ler(ctx)
		if err != nil || m.Method != "" {
			return m, err
		}
	}
}

func (s *sessao) avaliar(ctx context.Context, js string) (json.RawMessage, error) {
	v, err := s.chamar(ctx, "Runtime.evaluate", map[string]any{"expression": js, "returnByValue": true, "awaitPromise": true})
	if err != nil {
		return nil, err
	}
	var r struct {
		Result           struct{ Value json.RawMessage } `json:"result"`
		ExceptionDetails *struct{ Text string }          `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(v, &r); err != nil {
		return nil, err
	}
	if r.ExceptionDetails != nil {
		return nil, fmt.Errorf("erro na página: %s", r.ExceptionDetails.Text)
	}
	return r.Result.Value, nil
}

// pagina acha a aba do jogo da conta e devolve o endereço de depuração dela.
func (c Chromium) pagina(ctx context.Context, n int) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/json/list", c.PortaBase+n), nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var abas []struct {
		Type                 string `json:"type"`
		URL                  string `json:"url"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&abas); err != nil {
		return "", err
	}
	for _, a := range abas {
		if a.Type == "page" && strings.HasPrefix(a.URL, "https://pokeidle.io/") {
			return a.WebSocketDebuggerURL, nil
		}
	}
	return "", fmt.Errorf("conta %d: nenhuma aba do pokeidle.io aberta", n)
}

// Avaliar roda o JS na página e devolve o valor (o pokeidle eval).
func (c Chromium) Avaliar(n int, js string) (json.RawMessage, error) { return c.avaliar(n, js) }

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
    recompraConfigurada: !!(r && r.configured), ultra, recompra: r };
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

func (c Chromium) avaliar(n int, js string) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ws, err := c.pagina(ctx, n)
	if err != nil {
		return nil, err
	}
	conn, _, err := websocket.Dial(ctx, ws, nil)
	if err != nil {
		return nil, err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(8 << 20)
	pedido, _ := json.Marshal(map[string]any{"id": 1, "method": "Runtime.evaluate",
		"params": map[string]any{"expression": js, "returnByValue": true, "awaitPromise": true}})
	if err := conn.Write(ctx, websocket.MessageText, pedido); err != nil {
		return nil, err
	}
	for {
		_, b, err := conn.Read(ctx)
		if err != nil {
			return nil, err
		}
		var r struct {
			ID     int `json:"id"`
			Result struct {
				Result           struct{ Value json.RawMessage } `json:"result"`
				ExceptionDetails *struct{ Text string }          `json:"exceptionDetails"`
			} `json:"result"`
			Error *struct{ Message string } `json:"error"`
		}
		if json.Unmarshal(b, &r) != nil || r.ID != 1 {
			continue // eventos do CDP
		}
		if r.Error != nil {
			return nil, errors.New(r.Error.Message)
		}
		if r.Result.ExceptionDetails != nil {
			return nil, fmt.Errorf("erro na página: %s", r.Result.ExceptionDetails.Text)
		}
		return r.Result.Result.Value, nil
	}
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

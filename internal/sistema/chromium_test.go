package sistema

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// cdpFalso faz o papel da página da conta: responde a todo comando com o valor dado e repassa as expressões avaliadas.
func cdpFalso(t *testing.T, valor string, aoConectar func(ctx context.Context, c *websocket.Conn)) (int, <-chan map[string]any) {
	t.Helper()
	cmds := make(chan map[string]any, 100)
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/json/list", func(w http.ResponseWriter, r *http.Request) {
		ws := "ws" + strings.TrimPrefix(srv.URL, "http") + "/pagina"
		fmt.Fprintf(w, `[{"type":"page","url":"https://pokeidle.io/app","webSocketDebuggerUrl":%q}]`, ws)
	})
	mux.HandleFunc("/pagina", func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		for {
			_, b, err := c.Read(ctx)
			if err != nil {
				return
			}
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			cmds <- m
			_ = c.Write(ctx, websocket.MessageText, []byte(fmt.Sprintf(`{"id":%v,"result":{"result":{"value":%s}}}`, m["id"], valor)))
			if m["method"] == "Runtime.evaluate" && aoConectar != nil {
				f := aoConectar
				aoConectar = nil
				f(ctx, c)
			}
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	_, porta, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(porta)
	return p, cmds
}

func TestPonteInformaAContaAPaginaQueNavegou(t *testing.T) {
	porta, cmds := cdpFalso(t, "true", func(ctx context.Context, c *websocket.Conn) {
		// O jogo trocou de documento depois que a ponte conectou (redireciona para /app, recarrega).
		_ = c.Write(ctx, websocket.MessageText, []byte(
			`{"method":"Runtime.executionContextCreated","params":{"context":{"id":7,"auxData":{"isDefault":true}}}}`))
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go Chromium{PortaBase: porta - 3}.Ponte(ctx, 3, func(string, string, string) (int, string) { return 200, "{}" })

	prazo := time.After(3 * time.Second)
	for {
		select {
		case m := <-cmds:
			p, _ := m["params"].(map[string]any)
			expr, _ := p["expression"].(string)
			if m["method"] == "Runtime.evaluate" && p["contextId"] == float64(7) && strings.Contains(expr, "window.__deckConta = 3;") {
				return
			}
		case <-prazo:
			t.Fatal("a página nova não ficou sabendo que é a Conta 3")
		}
	}
}

func TestRecompraChegaInteiraAoRecompraJs(t *testing.T) {
	porta, cmds := cdpFalso(t, "true", nil)
	cfg := cli.Recompra{On: true, Balls: cli.RegraCompra{On: true, ID: 4, Buy: 50, Below: 20}, GoldFloor: 10_000}

	if err := (Chromium{PortaBase: porta - 1}).Recompra(1, cfg); err != nil {
		t.Fatal(err)
	}

	m := <-cmds
	expr, _ := m["params"].(map[string]any)["expression"].(string)
	_, depois, _ := strings.Cut(expr, ".configure(")
	arg, _, achou := strings.Cut(depois, ") : false")
	var recebida cli.Recompra
	if !achou || json.Unmarshal([]byte(arg), &recebida) != nil || recebida != cfg {
		t.Fatalf("a página recebeu %q, quer configure(%+v)", expr, cfg)
	}
}

// A página devolve false quando não fez o pedido (a peça do Deck ainda não carregou, o ULTRA não ligou).
func TestPedidoQueAPaginaNaoFezVoltaComoErro(t *testing.T) {
	porta, _ := cdpFalso(t, "false", nil)
	c := Chromium{PortaBase: porta - 1}

	for nome, err := range map[string]error{
		"ultra":    c.Ultra(1, true),
		"ritmo":    c.Ritmo(1, 15, 660),
		"recompra": c.Recompra(1, cli.Recompra{}),
		"pvp":      c.Pvp(1, cli.Pvp{On: true}),
	} {
		if err == nil {
			t.Errorf("%s: sem erro, quer erro", nome)
		}
	}
}

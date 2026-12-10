package sistema

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

// cdpFalso faz o papel da página da conta: responde a todo comando com o valor dado e repassa as expressões avaliadas.
func cdpFalso(t *testing.T, valor string) (int, <-chan map[string]any) {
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
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	_, porta, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(porta)
	return p, cmds
}

func TestRecompraChegaInteiraAoRecompraJs(t *testing.T) {
	porta, cmds := cdpFalso(t, "true")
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
	porta, _ := cdpFalso(t, "false")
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

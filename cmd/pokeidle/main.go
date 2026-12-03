package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nathanwag/pokeidle-server/internal/cli"
	"github.com/nathanwag/pokeidle-server/internal/sistema"
	"github.com/nathanwag/pokeidle-server/internal/ui"
)

func main() {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		casa, _ := os.UserHomeDir()
		dir = filepath.Join(casa, "data", "pokeidle")
	}
	chromium := sistema.Chromium{PortaBase: 9220}
	d := cli.Deps{Dir: dir, Contas: 4, Unidades: sistema.Systemd{}, Navegador: chromium, Agora: time.Now,
		Visualizador: sistema.VisualizadorConectado}
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serve(d, chromium)
		return
	}
	os.Exit(cli.Run(os.Args[1:], d, os.Stdout))
}

// serve é o pokeidle-painel.service: o vigia a cada minuto, a API e o fundo do deck em 127.0.0.1:3010, o ritmo pelo visualizador e a ponte com os
// cabeçalhos dentro do jogo de cada conta.
func serve(d cli.Deps, chromium sistema.Chromium) {
	painel := cli.Painel(d)
	mux := http.NewServeMux()
	mux.Handle("/api/", painel)
	mux.Handle("/", http.FileServerFS(ui.Arquivos))

	atender := func(metodo, caminho, corpo string) (int, string) {
		req := httptest.NewRequest(metodo, caminho, strings.NewReader(corpo))
		rec := httptest.NewRecorder()
		painel.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	ctx := context.Background()
	for n := 1; n <= d.Contas; n++ {
		go chromium.Ponte(ctx, n, atender)
	}
	// O visualizador conectou ou saiu: o ritmo das contas muda na hora (o vigia confere de novo a cada minuto).
	go func() {
		vendo := sistema.VisualizadorConectado()
		for {
			time.Sleep(3 * time.Second)
			if agora := sistema.VisualizadorConectado(); agora != vendo {
				vendo = agora
				var out bytes.Buffer
				cli.Run([]string{"ritmo"}, d, &out)
				_, _ = io.Copy(os.Stdout, &out)
			}
		}
	}()
	go func() {
		for {
			var out bytes.Buffer
			cli.Run([]string{"watch", "--once"}, d, &out)
			if out.Len() > 0 {
				_, _ = io.Copy(os.Stdout, &out)
			}
			time.Sleep(time.Minute)
		}
	}()
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:3010"
	}
	log.Printf("painel em http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

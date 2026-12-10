package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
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
	d := cli.Deps{Dir: dir, Contas: 4, Unidades: &sistema.Systemd{Contas: 4}, Navegador: chromium, Agora: time.Now,
		Visualizador: sistema.VisualizadorConectado}
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		serve(d, chromium)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "eval" {
		os.Exit(avaliar(os.Args[2:], d.Contas, chromium))
	}
	os.Exit(cli.Run(os.Args[1:], d, os.Stdout))
}

// avaliar é o `pokeidle eval N 'js'`: roda JavaScript na página da conta, só para diagnóstico. Fica fora da CLI
// porque o cli.Navegador fala em operações do jogo, não em JavaScript.
func avaliar(args []string, contas int, chromium sistema.Chromium) int {
	if len(args) != 2 {
		fmt.Println("uso: pokeidle eval N 'js'")
		return 2
	}
	n, err := strconv.Atoi(args[0])
	if err != nil || n < 1 || n > contas {
		fmt.Printf("conta inválida: %s (de 1 a %d)\n", args[0], contas)
		return 2
	}
	v, err := chromium.Avaliar(n, args[1])
	if err != nil {
		fmt.Printf("conta %d: %v\n", n, err)
		return 1
	}
	fmt.Println(string(v))
	return 0
}

// serve é o pokeidle-painel.service: o vigia a cada minuto, a API e o fundo do deck em 127.0.0.1:3010, o ritmo pelo visualizador e a ponte com os
// cabeçalhos dentro do jogo de cada conta.
func serve(d cli.Deps, chromium sistema.Chromium) {
	painel := cli.Painel(d)
	mux := http.NewServeMux()
	mux.Handle("/api/", painel)
	mux.Handle("/", http.FileServerFS(ui.Arquivos))

	ctx := context.Background()
	for n := 1; n <= d.Contas; n++ {
		go chromium.Ponte(ctx, n, cli.AtenderPagina(painel, n))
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

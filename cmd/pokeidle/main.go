package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/nathanwag/pokeidle-server/internal/cli"
	"github.com/nathanwag/pokeidle-server/internal/sistema"
)

func main() {
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		casa, _ := os.UserHomeDir()
		dir = filepath.Join(casa, "data", "pokeidle")
	}
	os.Exit(cli.Run(os.Args[1:], cli.Deps{
		Dir:       dir,
		Contas:    4,
		Unidades:  sistema.Systemd{},
		Navegador: sistema.Chromium{PortaBase: 9220},
		Agora:     time.Now,
	}, os.Stdout))
}

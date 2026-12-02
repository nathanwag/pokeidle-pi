// Package ui guarda a barra de cima do painel (servida pelo pokeidle serve em 127.0.0.1:3010/barra.html).
package ui

import "embed"

//go:embed barra.html
var Arquivos embed.FS

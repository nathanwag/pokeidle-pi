// Package ui guarda o fundo do deck: a janela maximizada atrás das contas, com a faixa de cima (layout e ULTRA) e os
// quadros das contas desligadas (servida pelo pokeidle serve em 127.0.0.1:3010/deck.html).
package ui

import "embed"

//go:embed deck.html
var Arquivos embed.FS

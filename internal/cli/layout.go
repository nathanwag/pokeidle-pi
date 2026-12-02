package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// A faixa de cima do deck (a janela de fundo, deck.html): layout e ULTRA. Os quadros das contas ficam abaixo dela.
const barraA = 36

// Tela é o tamanho da tela virtual. Segue a janela do TigerVNC Viewer (redimensionamento remoto): o fundo do deck,
// maximizado, informa o tamanho dele sempre que muda.
type Tela struct {
	L int `json:"l"`
	A int `json:"a"`
}

var telaPadrao = Tela{L: 1920, A: 1080}

// Layout é como as contas aparecem na tela, como no PokeIdle Deck: grade 2×2, colunas ou uma conta ampliada.
type Layout struct {
	Modo  string `json:"modo"`            // grade, colunas ou ampliada
	Conta int    `json:"conta,omitempty"` // a ampliada
}

type Retangulo struct {
	X int `json:"x"`
	Y int `json:"y"`
	L int `json:"l"`
	A int `json:"a"`
}

// Posicoes devolve o quadro de cada conta (1 a 4). Os quadros cobrem a área abaixo da faixa sem fresta nem
// sobreposição: a última coluna e a última linha levam o pixel que sobra. Na ampliada as outras vão para fora da
// tela, sem fechar nem minimizar, e seguem caçando no ritmo normal.
func Posicoes(l Layout, t Tela) map[int]Retangulo {
	r := map[int]Retangulo{}
	util := t.A - barraA
	corte := func(total, partes, i int) (inicio, tamanho int) {
		inicio = total * i / partes
		return inicio, total*(i+1)/partes - inicio
	}
	for n := 1; n <= 4; n++ {
		switch l.Modo {
		case "colunas":
			x, w := corte(t.L, 4, n-1)
			r[n] = Retangulo{X: x, Y: barraA, L: w, A: util}
		case "ampliada":
			if n == l.Conta {
				r[n] = Retangulo{X: 0, Y: barraA, L: t.L, A: util}
			} else {
				r[n] = Retangulo{X: t.L, Y: barraA, L: t.L, A: util}
			}
		default:
			x, w := corte(t.L, 2, (n-1)%2)
			y, h := corte(util, 2, (n-1)/2)
			r[n] = Retangulo{X: x, Y: barraA + y, L: w, A: h}
		}
	}
	return r
}

func lerTela(d Deps) Tela {
	t := telaPadrao
	if b, err := os.ReadFile(filepath.Join(d.Dir, "tela.json")); err == nil {
		_ = json.Unmarshal(b, &t)
	}
	if t.L < 640 || t.A < 400 {
		return telaPadrao
	}
	return t
}

package cli

// A tela virtual do servidor (pokeidle-tela.service) e a barra do painel no topo dela.
const (
	telaL  = 1920
	telaA  = 1080
	barraA = 36
)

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

// Posicoes devolve onde fica a janela de cada conta (1 a 4). Na ampliada as outras vão para fora da tela, sem
// fechar nem minimizar, e seguem caçando no ritmo normal.
func Posicoes(l Layout) map[int]Retangulo {
	r := map[int]Retangulo{}
	util := telaA - barraA
	for n := 1; n <= 4; n++ {
		switch l.Modo {
		case "colunas":
			r[n] = Retangulo{X: (n - 1) * telaL / 4, Y: barraA, L: telaL / 4, A: util}
		case "ampliada":
			if n == l.Conta {
				r[n] = Retangulo{X: 0, Y: barraA, L: telaL, A: util}
			} else {
				r[n] = Retangulo{X: telaL, Y: barraA, L: telaL, A: util}
			}
		default:
			r[n] = Retangulo{X: (n - 1) % 2 * telaL / 2, Y: barraA + (n-1)/2*util/2, L: telaL / 2, A: util / 2}
		}
	}
	return r
}

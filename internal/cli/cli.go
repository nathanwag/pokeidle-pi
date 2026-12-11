package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/nathanwag/pokeidle-server/internal/conta"
)

// Unidades é o systemd: uma unit pokeidle@N por conta. Habilitada quer dizer "deveria estar rodando".
type Unidades interface {
	Habilitada(n int) bool
	Ativa(n int) bool
	Iniciar(n int) error
	Parar(n int) error
	Habilitar(n int) error
}

// Leitura é o que a página de uma conta mostra.
type Leitura struct {
	Tomada bool `json:"tomada"` // o modal "Conta aberta em outro lugar"
	Login  bool `json:"login"`  // a tela de login do portal
	NoJogo bool `json:"noJogo"` // a tela do jogo (#app) à vista
	// RecompraConfigurada: o recompra.js da página já recebeu configuração (summary().configured).
	RecompraConfigurada bool `json:"recompraConfigurada"`
	// Ultra é o estado do ULTRA do jogo: ligado, escolhido (liga ao entrar), normal ou fora (sem jogo na tela).
	Ultra string `json:"ultra"`
	// Fps é o limite de quadros da página agora (window.__deckFps do limites.js).
	Fps float64 `json:"fps"`
	// PvpLigado: a fila de PvP do pvp.js está ligada nesta página (status().on).
	PvpLigado bool `json:"pvpLigado"`
	// Recompra é o summary() do recompra.js (estoque, ouro, registro), guardado para o status.
	Recompra json.RawMessage `json:"recompra,omitempty"`
}

// ultimaLeitura é a última leitura da página de uma conta, gravada pelo vigia em leitura-N.json.
type ultimaLeitura struct {
	Em      time.Time `json:"em"`
	Leitura Leitura   `json:"leitura"`
}

// Navegador é a página do jogo de cada conta. Tudo o que o vigia e o painel fazem nela passa por aqui, sem
// JavaScript do lado de cá: o conhecimento do DOM do jogo fica no adapter (sistema.Chromium).
type Navegador interface {
	Ler(n int) (Leitura, error)
	// Ultra liga ou desliga o ULTRA pelo caminho do jogador (o interruptor das Configurações, o "Voltar ao jogo").
	Ultra(n int, on bool) error
	// Ritmo é o limite de quadros e o intervalo dos sprites do limites.js; vale no quadro seguinte.
	Ritmo(n int, fps, spriteMs int) error
	// Recompra configura o recompra.js. Configurar de novo zera a pausa dele depois de falhas.
	Recompra(n int, cfg Recompra) error
	// Pvp põe a fila de PvP do pvp.js no estado pedido (a tela e a velocidade antes de entrar na fila).
	Pvp(n int, p Pvp) error
	Recarregar(n int) error
	Posicionar(n int, r Retangulo) error
}

type Deps struct {
	Dir       string
	Contas    int
	Unidades  Unidades
	Navegador Navegador
	Agora     func() time.Time
	// Visualizador diz se há alguém olhando a tela (o TigerVNC do PC); nil: não sabe, e o ritmo não muda.
	Visualizador func() bool
}

const uso = `uso: pokeidle <comando>
  status          estado de cada conta, ouro e o registro da recompra
  ensure          abre as contas habilitadas que estão fechadas (sem pausa nem espera)
  pause N         pausa a conta N e fecha o navegador dela
  resume N        tira a pausa e a espera da conta N e abre de novo
  login N         abre a conta N para entrar à mão pela tela remota
  pode-abrir N    sai com 0 se a conta N não está pausada nem em espera (a unit pergunta antes de abrir)
  watch [--once]  vigia as contas abertas (a cada minuto; --once: uma passada)
  ritmo           30 quadros/s com o visualizador conectado, 15 sem ele
  serve           o painel: vigia, API do deck, ponte dos cabeçalhos e ritmo
  eval N 'js'     roda JavaScript na página da conta N (diagnóstico)
`

const (
	motivoTomada = "conta aberta em outro lugar"
	motivoLogin  = "o jogo pediu login"
)

func Run(args []string, d Deps, out io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(out, uso)
		return 2
	}
	store := conta.Store{Dir: d.Dir}
	switch args[0] {
	case "ensure":
		return ensure(d, store, out)
	case "status":
		return status(d, store, out)
	case "ritmo":
		return ritmo(d, out)
	case "watch":
		if len(args) > 1 && args[1] == "--once" {
			return vigiar(d, store, out)
		}
		for {
			vigiar(d, store, out)
			time.Sleep(time.Minute)
		}
	case "pause", "resume", "login", "pode-abrir":
		n, ok := numeroConta(args, d, out)
		if !ok {
			return 2
		}
		switch args[0] {
		case "pause":
			return pause(d, store, n, out)
		case "resume":
			return resume(d, store, n, out)
		case "pode-abrir":
			return podeAbrir(store, n, out)
		default:
			return login(d, store, n, out)
		}
	}
	fmt.Fprintf(out, "comando desconhecido: %s\n%s", args[0], uso)
	return 2
}

func numeroConta(args []string, d Deps, out io.Writer) (int, bool) {
	if len(args) != 2 {
		fmt.Fprintf(out, "uso: pokeidle %s N\n", args[0])
		return 0, false
	}
	n, err := strconv.Atoi(args[1])
	if err != nil || n < 1 || n > d.Contas {
		fmt.Fprintf(out, "conta inválida: %s (de 1 a %d)\n", args[1], d.Contas)
		return 0, false
	}
	return n, true
}

func ensure(d Deps, store conta.Store, out io.Writer) int {
	for n := 1; n <= d.Contas; n++ {
		if !d.Unidades.Habilitada(n) || d.Unidades.Ativa(n) {
			continue
		}
		e, err := store.Load(n)
		if err != nil {
			fmt.Fprintf(out, "conta %d: estado ilegível: %v\n", n, err)
			return 1
		}
		if e.Pausada {
			fmt.Fprintf(out, "conta %d: pausada\n", n)
			continue
		}
		if e.Espera != nil {
			fmt.Fprintf(out, "conta %d: em espera (%s)\n", n, e.Espera.Motivo)
			continue
		}
		if err := d.Unidades.Iniciar(n); err != nil {
			fmt.Fprintf(out, "conta %d: não abriu: %v\n", n, err)
			return 1
		}
		fmt.Fprintf(out, "conta %d: aberta\n", n)
	}
	return 0
}

// podeAbrir é o ExecCondition da unit pokeidle@N: no boot o systemd sobe toda unit habilitada, e a conta desligada
// pelo ⏻ ou em espera tem de ficar fechada.
func podeAbrir(store conta.Store, n int, out io.Writer) int {
	e, err := store.Load(n)
	if err != nil {
		fmt.Fprintf(out, "conta %d: estado ilegível: %v\n", n, err)
		return 1
	}
	if e.Pausada {
		fmt.Fprintf(out, "conta %d: pausada\n", n)
		return 1
	}
	if e.Espera != nil {
		fmt.Fprintf(out, "conta %d: em espera (%s)\n", n, e.Espera.Motivo)
		return 1
	}
	return 0
}

func pause(d Deps, store conta.Store, n int, out io.Writer) int {
	if err := store.Mudar(n, func(e *conta.Estado) { e.Pausada = true }); err != nil {
		fmt.Fprintf(out, "conta %d: %v\n", n, err)
		return 1
	}
	if d.Unidades.Ativa(n) {
		if err := d.Unidades.Parar(n); err != nil {
			fmt.Fprintf(out, "conta %d: pausada, mas o navegador não fechou: %v\n", n, err)
			return 1
		}
	}
	fmt.Fprintf(out, "conta %d: pausada\n", n)
	return 0
}

func resume(d Deps, store conta.Store, n int, out io.Writer) int {
	if err := store.Mudar(n, func(e *conta.Estado) { *e = conta.Estado{} }); err != nil {
		fmt.Fprintf(out, "conta %d: %v\n", n, err)
		return 1
	}
	if !d.Unidades.Habilitada(n) {
		fmt.Fprintf(out, "conta %d: liberada, mas não está habilitada (sudo systemctl enable pokeidle@%d)\n", n, n)
		return 0
	}
	return abrir(d, n, out)
}

// login abre a conta para o operador entrar pela tela remota; até a conta chegar ao jogo, a tela de login é esperada.
func login(d Deps, store conta.Store, n int, out io.Writer) int {
	if err := store.Mudar(n, func(e *conta.Estado) { *e = conta.Estado{AguardandoLogin: true} }); err != nil {
		fmt.Fprintf(out, "conta %d: %v\n", n, err)
		return 1
	}
	return abrir(d, n, out)
}

func abrir(d Deps, n int, out io.Writer) int {
	if d.Unidades.Ativa(n) {
		fmt.Fprintf(out, "conta %d: já está aberta\n", n)
		return 0
	}
	if err := d.Unidades.Iniciar(n); err != nil {
		fmt.Fprintf(out, "conta %d: não abriu: %v\n", n, err)
		return 1
	}
	fmt.Fprintf(out, "conta %d: aberta\n", n)
	return 0
}

// vigiar dá uma passada pelas contas abertas. Página que não responde (o navegador subindo) fica para a próxima.
func vigiar(d Deps, store conta.Store, out io.Writer) int {
	for n := 1; n <= d.Contas; n++ {
		if !d.Unidades.Ativa(n) {
			continue
		}
		l, err := d.Navegador.Ler(n)
		if err != nil {
			continue
		}
		if b, err := json.Marshal(ultimaLeitura{Em: d.Agora(), Leitura: l}); err == nil {
			if err := os.WriteFile(arquivoLeitura(d, n), b, 0o644); err != nil {
				fmt.Fprintf(out, "conta %d: %v\n", n, err)
			}
		}
		if l.Tomada {
			esperar(d, store, n, motivoTomada, out)
			continue
		}
		ajustarRitmo(d, n, l, out)
		e, err := store.Load(n)
		if err != nil {
			fmt.Fprintf(out, "conta %d: estado ilegível: %v\n", n, err)
			continue
		}
		antes := e
		if l.NoJogo {
			e.AguardandoLogin = false
		}
		// A página que carrega pode passar pela tela de login: só a segunda leitura seguida conta. Durante o login
		// manual a tela de login é o esperado.
		if l.Login && !e.AguardandoLogin {
			e.LoginSeguidos++
		} else {
			e.LoginSeguidos = 0
		}
		if e.LoginSeguidos >= 2 {
			e.LoginSeguidos = 0
			if err := gravarDoVigia(store, n, antes, e); err != nil {
				fmt.Fprintf(out, "conta %d: %v\n", n, err)
				continue
			}
			esperar(d, store, n, motivoLogin, out)
			continue
		}
		// Jogo que não abre (nem jogo, nem login): como o Deck, recarrega em ~1 min e depois espera 2, 3… até 5 min.
		if l.NoJogo || l.Login {
			e.Carregando, e.Recargas = 0, 0
		} else {
			e.Carregando++
			espera := 2
			if e.Recargas > 0 {
				espera = min(e.Recargas+1, 5)
			}
			if e.Carregando >= espera {
				if err := d.Navegador.Recarregar(n); err != nil {
					fmt.Fprintf(out, "conta %d: o jogo não abriu e a recarga falhou: %v\n", n, err)
				} else {
					e.Recargas++
					fmt.Fprintf(out, "conta %d: o jogo não abriu; recarregada (%dª vez)\n", n, e.Recargas)
				}
				e.Carregando = 0
			}
		}
		if l.NoJogo {
			configurarRecompra(d, n, l, &e, out)
			configurarPvp(d, n, l, &e, out)
			if l.Ultra == "normal" {
				if err := d.Navegador.Ultra(n, true); err != nil {
					fmt.Fprintf(out, "conta %d: não religou o ULTRA: %v\n", n, err)
				} else {
					fmt.Fprintf(out, "conta %d: ULTRA religado pelo interruptor do jogo\n", n)
				}
			}
		}
		if e != antes {
			if err := gravarDoVigia(store, n, antes, e); err != nil {
				fmt.Fprintf(out, "conta %d: %v\n", n, err)
			}
		}
	}
	// Janela reaberta (ou arrastada) volta ao lugar do layout, como os painéis fixos do Deck.
	posicionar(d, lerLayout(d))
	return 0
}

// gravarDoVigia relê a conta e aplica só o que a passada mudou: o painel pode ter pausado ou liberado a conta enquanto
// o vigia falava com a página, e gravar a cópia lida no começo desfaria isso.
func gravarDoVigia(store conta.Store, n int, antes, depois conta.Estado) error {
	return store.Mudar(n, func(e *conta.Estado) {
		if depois.AguardandoLogin != antes.AguardandoLogin {
			e.AguardandoLogin = depois.AguardandoLogin
		}
		if depois.LoginSeguidos != antes.LoginSeguidos {
			e.LoginSeguidos = depois.LoginSeguidos
		}
		if depois.Carregando != antes.Carregando {
			e.Carregando = depois.Carregando
		}
		if depois.Recargas != antes.Recargas {
			e.Recargas = depois.Recargas
		}
		if depois.RecompraEnviada != antes.RecompraEnviada {
			e.RecompraEnviada = depois.RecompraEnviada
		}
		if depois.PvpEnviado != antes.PvpEnviado {
			e.PvpEnviado = depois.PvpEnviado
		}
	})
}

func arquivoLeitura(d Deps, n int) string {
	return filepath.Join(d.Dir, fmt.Sprintf("leitura-%d.json", n))
}

func status(d Deps, store conta.Store, out io.Writer) int {
	local := d.Agora().Location()
	for n := 1; n <= d.Contas; n++ {
		ativa := d.Unidades.Ativa(n)
		if !ativa && !d.Unidades.Habilitada(n) {
			fmt.Fprintf(out, "conta %d: desabilitada\n", n)
			continue
		}
		e, err := store.Load(n)
		if err != nil {
			fmt.Fprintf(out, "conta %d: estado ilegível: %v\n", n, err)
			continue
		}
		linha := "fechada"
		if ativa {
			linha = "rodando"
		}
		if e.Pausada {
			linha += ", pausada"
		}
		if e.Espera != nil {
			linha += fmt.Sprintf(", em espera desde %s (%s)", e.Espera.Desde.In(local).Format("02/01 15:04"), e.Espera.Motivo)
		}
		var registro []string
		if ativa {
			var u ultimaLeitura
			if b, err := os.ReadFile(arquivoLeitura(d, n)); err == nil && json.Unmarshal(b, &u) == nil {
				linha += descreverLeitura(u.Leitura)
				var r struct {
					On   bool     `json:"on"`
					Gold float64  `json:"gold"`
					Log  []string `json:"log"`
				}
				if len(u.Leitura.Recompra) > 0 && json.Unmarshal(u.Leitura.Recompra, &r) == nil {
					if r.On {
						linha += ", recompra ligada"
					} else {
						linha += ", recompra desligada"
					}
					linha += fmt.Sprintf(", ouro %.0f", r.Gold)
					registro = r.Log
				}
				linha += fmt.Sprintf(" (lido às %s)", u.Em.In(local).Format("15:04"))
			}
		}
		fmt.Fprintf(out, "conta %d: %s\n", n, linha)
		if len(registro) > 5 {
			registro = registro[len(registro)-5:]
		}
		for _, l := range registro {
			fmt.Fprintf(out, "    %s\n", l)
		}
	}
	return 0
}

func descreverLeitura(l Leitura) string {
	s := ""
	switch {
	case l.Tomada:
		s = ", conta aberta em outro lugar"
	case l.Login:
		s = ", na tela de login"
	case l.NoJogo:
		s = ", no jogo"
	default:
		s = ", carregando"
	}
	if l.Ultra != "" && l.Ultra != "fora" {
		s += ", ULTRA " + l.Ultra
	}
	return s
}

// configurarRecompra manda a recompra-N.json, completada com os valores de fábrica como o painel mostra, ao recompra.js
// da página. A página recarregada começa sem configuração; fora isso só reenvia quando a configuração muda, porque
// configurar de novo zera a pausa da recompra depois de falhas.
func configurarRecompra(d Deps, n int, l Leitura, e *conta.Estado, out io.Writer) {
	cfg, existe, err := lerRecompra(d, n)
	if err != nil {
		fmt.Fprintf(out, "conta %d: recompra-%d.json ilegível: %v\n", n, n, err)
		return
	}
	if !existe {
		return
	}
	m := marca(cfg)
	if l.RecompraConfigurada && m == e.RecompraEnviada {
		return
	}
	if err := d.Navegador.Recompra(n, cfg); err != nil {
		fmt.Fprintf(out, "conta %d: recompra não configurada: %v\n", n, err)
		return
	}
	e.RecompraEnviada = m
	fmt.Fprintf(out, "conta %d: recompra configurada\n", n)
}

// marca identifica a configuração mandada à página (os 8 primeiros bytes do SHA-256 do JSON).
func marca(v any) string {
	b, _ := json.Marshal(v)
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:8])
}

// esperar deixa a conta parada até o operador liberar: fecha o navegador para não disputar a sessão.
func esperar(d Deps, store conta.Store, n int, motivo string, out io.Writer) {
	err := store.Mudar(n, func(e *conta.Estado) { e.Espera = &conta.Espera{Motivo: motivo, Desde: d.Agora()} })
	if err != nil {
		fmt.Fprintf(out, "conta %d: %v\n", n, err)
		return
	}
	if err := d.Unidades.Parar(n); err != nil {
		fmt.Fprintf(out, "conta %d: em espera, mas o navegador não fechou: %v\n", n, err)
		return
	}
	fmt.Fprintf(out, "conta %d: em espera (%s)\n", n, motivo)
}

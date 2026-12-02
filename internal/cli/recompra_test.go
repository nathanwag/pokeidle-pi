package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/cli"
)

const recompraPequena = `{"on":true,"balls":{"on":true,"id":4,"buy":50,"below":20},"revives":{"on":false},"potions":{"on":false},"goldFloor":10000}`

func (a *ambiente) gravarRecompra(n int, json string) {
	a.t.Helper()
	nome := filepath.Join(a.dep.Dir, "recompra-"+string(rune('0'+n))+".json")
	if err := os.WriteFile(nome, []byte(json), 0o644); err != nil {
		a.t.Fatal(err)
	}
}

func configuracoes(scripts []string) []string {
	var r []string
	for _, js := range scripts {
		if strings.Contains(js, "__deckRecompra.configure(") {
			r = append(r, js)
		}
	}
	return r
}

func TestPaginaSemRecompraConfiguradaRecebeAConfiguracaoDaConta(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: false}

	a.rodar("watch", "--once")

	enviadas := configuracoes(a.nav.executados[1])
	if len(enviadas) != 1 || !strings.Contains(enviadas[0], `"buy":50`) {
		t.Fatalf("configurações enviadas = %q, quer uma com o arquivo da conta", enviadas)
	}
}

func TestRecompraJaConfiguradaNaoEReenviadaACadaPassada(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")

	// Reenviar zera a pausa de 2 min da recompra depois de 3 falhas: só manda de novo se algo mudou.
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: true}
	a.rodar("watch", "--once")
	a.rodar("watch", "--once")

	if n := len(configuracoes(a.nav.executados[1])); n != 1 {
		t.Fatalf("configure mandado %d vezes, quer 1", n)
	}
}

func TestArquivoDeRecompraAlteradoEReenviado(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")

	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: true}
	a.gravarRecompra(1, strings.Replace(recompraPequena, `"buy":50`, `"buy":80`, 1))
	a.rodar("watch", "--once")

	enviadas := configuracoes(a.nav.executados[1])
	if len(enviadas) != 2 || !strings.Contains(enviadas[1], `"buy":80`) {
		t.Fatalf("configurações enviadas = %q, quer a nova depois da mudança", enviadas)
	}
}

func TestPaginaRecarregadaRecebeAConfiguracaoDeNovo(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}
	a.rodar("watch", "--once")
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: true}
	a.rodar("watch", "--once")

	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: false}
	a.rodar("watch", "--once")

	if n := len(configuracoes(a.nav.executados[1])); n != 2 {
		t.Fatalf("configure mandado %d vezes, quer 2 (a página nova começa sem configuração)", n)
	}
}

func TestContaSemArquivoDeRecompraNaoCompraNada(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}

	a.rodar("watch", "--once")

	if n := len(configuracoes(a.nav.executados[1])); n != 0 {
		t.Fatalf("configure mandado %d vezes sem arquivo da conta", n)
	}
}

func TestUltraDesligadoNoJogoEReligadoPeloControleDoJogo(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Ultra: "normal"}

	a.rodar("watch", "--once")

	var ligou bool
	for _, js := range a.nav.executados[1] {
		ligou = ligou || strings.Contains(js, "#cfg-ultra")
	}
	if !ligou {
		t.Fatalf("scripts = %q: quer o clique no interruptor do ULTRA do jogo", a.nav.executados[1])
	}
}

func TestUltraLigadoNaoMexe(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Ultra: "ligado"}

	a.rodar("watch", "--once")

	if len(a.nav.executados[1]) != 0 {
		t.Fatalf("scripts = %q, quer nenhum", a.nav.executados[1])
	}
}

package cli_test

import (
	"os"
	"path/filepath"
	"slices"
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

func TestPaginaSemRecompraConfiguradaRecebeAConfiguracaoDaConta(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, recompraPequena)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, RecompraConfigurada: false}

	a.rodar("watch", "--once")

	enviadas := a.nav.recompras[1]
	if len(enviadas) != 1 || enviadas[0].Balls.Buy != 50 {
		t.Fatalf("configurações enviadas = %+v, quer uma com o arquivo da conta", enviadas)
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

	if n := len(a.nav.recompras[1]); n != 1 {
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

	enviadas := a.nav.recompras[1]
	if len(enviadas) != 2 || enviadas[1].Balls.Buy != 80 {
		t.Fatalf("configurações enviadas = %+v, quer a nova depois da mudança", enviadas)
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

	if n := len(a.nav.recompras[1]); n != 2 {
		t.Fatalf("configure mandado %d vezes, quer 2 (a página nova começa sem configuração)", n)
	}
}

func TestContaSemArquivoDeRecompraNaoCompraNada(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}

	a.rodar("watch", "--once")

	if n := len(a.nav.recompras[1]); n != 0 {
		t.Fatalf("configure mandado %d vezes sem arquivo da conta", n)
	}
}

func TestUltraDesligadoNoJogoEReligadoPeloControleDoJogo(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Ultra: "normal"}

	a.rodar("watch", "--once")

	if !slices.Equal(a.nav.ultra[1], []bool{true}) {
		t.Fatalf("ULTRA pedido = %v: quer ligar pelo interruptor do jogo", a.nav.ultra[1])
	}
}

func TestUltraLigadoNaoMexe(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.nav.leituras[1] = cli.Leitura{NoJogo: true, Ultra: "ligado"}

	a.rodar("watch", "--once")

	if n := a.nav.pedidos(1); n != 0 {
		t.Fatalf("%d pedidos à página, quer nenhum", n)
	}
}

// O arquivo escrito à mão sem ouro mínimo não pode chegar à página sem piso: ela recebe o que o painel mostra.
func TestRecompraSemOuroMinimoNoArquivoVaiComOPisoDeFabrica(t *testing.T) {
	a := novoAmbiente(t, 1)
	a.u.ativas[1] = true
	a.gravarRecompra(1, `{"on":true,"balls":{"on":true,"id":1,"buy":50,"below":20}}`)
	a.nav.leituras[1] = cli.Leitura{NoJogo: true}

	a.rodar("watch", "--once")

	enviadas := a.nav.recompras[1]
	if len(enviadas) != 1 || enviadas[0].GoldFloor != 10_000 || !enviadas[0].On {
		t.Fatalf("configurações enviadas = %+v, quer a ligada com o ouro mínimo de fábrica (10.000)", enviadas)
	}
}

package cli_test

import (
	"slices"
	"strings"
	"testing"
)

func TestEnsureAbreSoAsContasHabilitadasFechadas(t *testing.T) {
	a := novoAmbiente(t, 1, 3)
	a.u.ativas[3] = true

	a.rodar("ensure")

	if !slices.Equal(a.u.iniciadas, []int{1}) {
		t.Fatalf("iniciadas = %v, quer [1] (2 e 4 não habilitadas, 3 já rodando)", a.u.iniciadas)
	}
}

func TestEnsureDuasVezesNaoReabreNemMexeNaContaRodando(t *testing.T) {
	a := novoAmbiente(t, 1, 2)
	a.u.ativas[2] = true

	a.rodar("ensure")
	a.rodar("ensure")

	if !slices.Equal(a.u.iniciadas, []int{1}) || len(a.u.paradas) != 0 {
		t.Fatalf("iniciadas = %v, paradas = %v; quer só [1] iniciada uma vez e nada parado", a.u.iniciadas, a.u.paradas)
	}
}

func TestEnsurePulaContaPausada(t *testing.T) {
	a := novoAmbiente(t, 1, 2)

	a.rodar("pause", "1")
	saida := a.rodar("ensure")

	if !slices.Equal(a.u.iniciadas, []int{2}) {
		t.Fatalf("iniciadas = %v, quer [2] (1 pausada)", a.u.iniciadas)
	}
	if !strings.Contains(saida, "conta 1: pausada") {
		t.Fatalf("saída não diz que a conta 1 está pausada:\n%s", saida)
	}
}

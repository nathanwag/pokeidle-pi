package conta_test

import (
	"sync"
	"testing"

	"github.com/nathanwag/pokeidle-server/internal/conta"
)

// O serve muda a mesma conta por várias goroutines (o vigia, o painel, a ponte de cada página): nenhuma mudança se perde.
func TestMudancasAoMesmoTempoNaoSePerdem(t *testing.T) {
	s := conta.Store{Dir: t.TempDir()}
	var g sync.WaitGroup
	for i := 0; i < 40; i++ {
		g.Add(1)
		go func() {
			defer g.Done()
			if err := s.Mudar(1, func(e *conta.Estado) { e.Carregando++ }); err != nil {
				t.Error(err)
			}
		}()
	}
	g.Wait()

	e, err := s.Load(1)
	if err != nil {
		t.Fatal(err)
	}
	if e.Carregando != 40 {
		t.Fatalf("Carregando = %d depois de 40 mudanças", e.Carregando)
	}
}

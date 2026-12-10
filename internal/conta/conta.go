// Package conta guarda, por conta, o que o operador e o vigia decidiram: pausa, espera e o último retrato.
package conta

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Espera struct {
	Motivo string    `json:"motivo"`
	Desde  time.Time `json:"desde"`
}

type Estado struct {
	Pausada bool    `json:"pausada,omitempty"`
	Espera  *Espera `json:"espera,omitempty"`
	// LoginSeguidos conta as leituras seguidas da tela de login (a primeira pode ser só a página carregando).
	LoginSeguidos int `json:"loginSeguidos,omitempty"`
	// AguardandoLogin: aberta com `pokeidle login` e ainda não chegou ao jogo; a tela de login é o esperado.
	AguardandoLogin bool `json:"aguardandoLogin,omitempty"`
	// RecompraEnviada marca o recompra-N.json mandado por último à página (os 8 primeiros bytes do SHA-256).
	RecompraEnviada string `json:"recompraEnviada,omitempty"`
	// PvpEnviado marca o pvp-N.json mandado por último à página.
	PvpEnviado string `json:"pvpEnviado,omitempty"`
	// Carregando conta as passadas do vigia com a página presa na abertura; Recargas, as recargas seguidas por isso.
	Carregando int `json:"carregando,omitempty"`
	Recargas   int `json:"recargas,omitempty"`
}

type Store struct{ Dir string }

func (s Store) arquivo(n int) string { return filepath.Join(s.Dir, fmt.Sprintf("conta-%d.json", n)) }

func (s Store) Load(n int) (Estado, error) {
	var e Estado
	b, err := os.ReadFile(s.arquivo(n))
	if errors.Is(err, os.ErrNotExist) {
		return e, nil
	}
	if err != nil {
		return e, err
	}
	return e, json.Unmarshal(b, &e)
}

// trava faz do ler-mudar-gravar uma operação só dentro do processo: o vigia, o painel e as pontes mudam as contas
// em goroutines do mesmo serve.
var trava sync.Mutex

// Mudar lê o estado da conta, aplica f e grava, sem outra mudança do processo no meio.
func (s Store) Mudar(n int, f func(*Estado)) error {
	trava.Lock()
	defer trava.Unlock()
	e, err := s.Load(n)
	if err != nil {
		return fmt.Errorf("estado ilegível: %w", err)
	}
	f(&e)
	return s.gravar(n, e)
}

// gravar grava num temporário de nome único e renomeia: o `pokeidle` rodado pelo SSH é outro processo, fora da trava,
// e nenhum dos dois deixa JSON pela metade.
func (s Store) gravar(n int, e Estado) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.Dir, filepath.Base(s.arquivo(n))+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.arquivo(n))
}

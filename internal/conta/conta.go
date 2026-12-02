// Package conta guarda, por conta, o que o operador e o vigia decidiram: pausa, espera e o último retrato.
package conta

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// Save grava num temporário e renomeia: o vigia e a CLI podem escrever ao mesmo tempo sem deixar JSON pela metade.
func (s Store) Save(n int, e Estado) error {
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.arquivo(n) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.arquivo(n))
}

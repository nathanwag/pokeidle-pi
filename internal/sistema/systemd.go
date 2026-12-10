// Package sistema liga a CLI ao que existe de verdade no servidor: o systemd e o Chromium de cada conta.
package sistema

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Systemd controla as units pokeidle@N. Ligar e desligar usam sudo -n (o servidor tem sudo sem senha para usuario).
// O estado das contas sai de um `systemctl show` só para todas e vale por validadeEstado: o fundo do deck pergunta
// as 4 contas a cada 3 s, e um systemctl por pergunta custava mais CPU que o próprio serve.
type Systemd struct {
	Contas int
	// Rodar roda um comando e devolve a saída (exec.Command de verdade quando nil).
	Rodar func(nome string, args ...string) ([]byte, error)
	Agora func() time.Time

	mu     sync.Mutex
	lido   time.Time
	estado map[string]estadoUnit
}

type estadoUnit struct{ ativa, habilitada bool }

const validadeEstado = 2 * time.Second

func unit(n int) string { return fmt.Sprintf("pokeidle@%d.service", n) }

func (s *Systemd) Habilitada(n int) bool { return s.unidade(n).habilitada }
func (s *Systemd) Ativa(n int) bool      { return s.unidade(n).ativa }

func (s *Systemd) unidade(n int) estadoUnit {
	s.mu.Lock()
	defer s.mu.Unlock()
	agora := s.agora()
	if s.estado == nil || agora.Sub(s.lido) >= validadeEstado {
		s.estado = s.consultar()
		s.lido = agora
	}
	return s.estado[unit(n)]
}

// consultar lê todas as contas de uma vez. Consulta que falha não fica guardada: a próxima pergunta tenta de novo.
func (s *Systemd) consultar() map[string]estadoUnit {
	args := []string{"show", "-p", "Id,ActiveState,UnitFileState"}
	for n := 1; n <= s.Contas; n++ {
		args = append(args, unit(n))
	}
	saida, err := s.rodar("systemctl", args...)
	if err != nil {
		return nil
	}
	r := map[string]estadoUnit{}
	for _, bloco := range strings.Split(string(saida), "\n\n") {
		var id string
		var e estadoUnit
		for _, linha := range strings.Split(bloco, "\n") {
			chave, valor, _ := strings.Cut(strings.TrimSpace(linha), "=")
			switch chave {
			case "Id":
				id = valor
			case "ActiveState":
				e.ativa = valor == "active" || valor == "activating"
			case "UnitFileState":
				e.habilitada = valor == "enabled"
			}
		}
		if id != "" {
			r[id] = e
		}
	}
	return r
}

// esquecer descarta o estado guardado: depois de ligar ou desligar, a próxima pergunta vê a mudança.
func (s *Systemd) esquecer() {
	s.mu.Lock()
	s.estado = nil
	s.mu.Unlock()
}

func (s *Systemd) agora() time.Time {
	if s.Agora != nil {
		return s.Agora()
	}
	return time.Now()
}

// Iniciar é sempre um pedido (⏻, login, resume, meia-noite): zera o limite de aberturas da unit, que existe para
// segurar o navegador que cai em laço sozinho, não para recusar o operador.
func (s *Systemd) Iniciar(n int) error {
	defer s.esquecer()
	_ = s.systemctl("reset-failed", unit(n))
	return s.systemctl("start", unit(n))
}
func (s *Systemd) Parar(n int) error {
	defer s.esquecer()
	return s.systemctl("stop", unit(n))
}

func (s *Systemd) Habilitar(n int) error {
	defer s.esquecer()
	return s.systemctl("enable", unit(n))
}

func (s *Systemd) rodar(nome string, args ...string) ([]byte, error) {
	if s.Rodar != nil {
		return s.Rodar(nome, args...)
	}
	if nome == "sudo" {
		return exec.Command(nome, args...).CombinedOutput() // o erro do systemctl vem no stderr
	}
	return exec.Command(nome, args...).Output()
}

func (s *Systemd) systemctl(args ...string) error {
	saida, err := s.rodar("sudo", append([]string{"-n", "systemctl"}, args...)...)
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(saida)))
	}
	return nil
}

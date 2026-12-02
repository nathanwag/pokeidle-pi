// Package sistema liga a CLI ao que existe de verdade no servidor: o systemd e o Chromium de cada conta.
package sistema

import (
	"fmt"
	"os/exec"
	"strings"
)

// Systemd controla as units pokeidle@N. Ligar e desligar usam sudo -n (o servidor tem sudo sem senha para usuario).
type Systemd struct{}

func unit(n int) string { return fmt.Sprintf("pokeidle@%d.service", n) }

func (Systemd) Habilitada(n int) bool {
	saida, _ := exec.Command("systemctl", "is-enabled", unit(n)).Output()
	return strings.TrimSpace(string(saida)) == "enabled"
}

func (Systemd) Ativa(n int) bool {
	saida, _ := exec.Command("systemctl", "is-active", unit(n)).Output()
	estado := strings.TrimSpace(string(saida))
	return estado == "active" || estado == "activating"
}

// Iniciar é sempre um pedido (⏻, login, resume, meia-noite): zera o limite de aberturas da unit, que existe para
// segurar o navegador que cai em laço sozinho, não para recusar o operador.
func (Systemd) Iniciar(n int) error {
	_ = systemctl("reset-failed", unit(n))
	return systemctl("start", unit(n))
}
func (Systemd) Parar(n int) error { return systemctl("stop", unit(n)) }
func (Systemd) Habilitar(n int) error {
	return systemctl("enable", unit(n))
}

func systemctl(args ...string) error {
	saida, err := exec.Command("sudo", append([]string{"-n", "systemctl"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(saida)))
	}
	return nil
}

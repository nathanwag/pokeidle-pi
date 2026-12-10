package sistema

import (
	"strings"
	"testing"
	"time"
)

// systemctlFalso responde como o `systemctl show` do servidor e guarda cada comando rodado.
type systemctlFalso struct {
	estados  map[string][2]string // unit → ActiveState, UnitFileState
	comandos []string
}

func (f *systemctlFalso) rodar(nome string, args ...string) ([]byte, error) {
	f.comandos = append(f.comandos, nome+" "+strings.Join(args, " "))
	if nome != "systemctl" || args[0] != "show" {
		return nil, nil
	}
	var blocos []string
	for _, a := range args {
		if e, ok := f.estados[a]; ok {
			blocos = append(blocos, "Id="+a+"\nActiveState="+e[0]+"\nUnitFileState="+e[1]+"\n")
		}
	}
	return []byte(strings.Join(blocos, "\n")), nil
}

func (f *systemctlFalso) consultas() int {
	n := 0
	for _, c := range f.comandos {
		if strings.HasPrefix(c, "systemctl show") {
			n++
		}
	}
	return n
}

func novoSystemdFalso() (*Systemd, *systemctlFalso, *time.Time) {
	f := &systemctlFalso{estados: map[string][2]string{
		"pokeidle@1.service": {"active", "enabled"},
		"pokeidle@2.service": {"activating", "enabled"},
		"pokeidle@3.service": {"inactive", "enabled"},
		"pokeidle@4.service": {"inactive", "disabled"},
	}}
	agora := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	s := &Systemd{Contas: 4, Rodar: f.rodar, Agora: func() time.Time { return agora }}
	return s, f, &agora
}

// O fundo do deck pergunta as 4 contas a cada 3 s: um pedido inteiro custa uma consulta só ao systemd.
func TestUmPedidoDoPainelConsultaOSystemdUmaVez(t *testing.T) {
	s, f, _ := novoSystemdFalso()

	var ativas, habilitadas []bool
	for n := 1; n <= 4; n++ {
		ativas = append(ativas, s.Ativa(n))
		habilitadas = append(habilitadas, s.Habilitada(n))
	}

	if got, quer := ativas, []bool{true, true, false, false}; !iguais(got, quer) {
		t.Fatalf("ativas = %v, quer %v (activating conta como ativa)", got, quer)
	}
	if got, quer := habilitadas, []bool{true, true, true, false}; !iguais(got, quer) {
		t.Fatalf("habilitadas = %v, quer %v", got, quer)
	}
	if f.consultas() != 1 {
		t.Fatalf("consultas ao systemd = %d, quer 1:\n%s", f.consultas(), strings.Join(f.comandos, "\n"))
	}
}

func TestEstadoDasContasEnvelheceERecomecaAConsulta(t *testing.T) {
	s, f, agora := novoSystemdFalso()
	s.Ativa(1)
	f.estados["pokeidle@3.service"] = [2]string{"active", "enabled"} // caiu ou subiu sozinha (Restart=on-failure)

	*agora = agora.Add(3 * time.Second)

	if !s.Ativa(3) {
		t.Fatalf("a conta 3 subiu, mas o estado velho continua valendo")
	}
	if f.consultas() != 2 {
		t.Fatalf("consultas = %d, quer 2", f.consultas())
	}
}

// Ligar ou desligar pelo painel é seguido de uma leitura que precisa ver a mudança (o ⏻ e o quadro do fundo).
func TestLigarEDesligarRefazemAConsulta(t *testing.T) {
	s, f, _ := novoSystemdFalso()
	s.Ativa(3)

	f.estados["pokeidle@3.service"] = [2]string{"activating", "enabled"}
	if err := s.Iniciar(3); err != nil {
		t.Fatal(err)
	}
	if !s.Ativa(3) {
		t.Fatalf("depois de iniciar, a conta 3 segue fechada no estado guardado")
	}

	f.estados["pokeidle@4.service"] = [2]string{"inactive", "enabled"}
	if err := s.Habilitar(4); err != nil {
		t.Fatal(err)
	}
	if !s.Habilitada(4) {
		t.Fatalf("depois de habilitar, a conta 4 segue desabilitada no estado guardado")
	}

	f.estados["pokeidle@1.service"] = [2]string{"inactive", "enabled"}
	if err := s.Parar(1); err != nil {
		t.Fatal(err)
	}
	if s.Ativa(1) {
		t.Fatalf("depois de parar, a conta 1 segue aberta no estado guardado")
	}
}

func iguais(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

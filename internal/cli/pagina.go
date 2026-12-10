package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
)

var acaoDaPagina = regexp.MustCompile(`^[a-z]+$`)

// AtenderPagina atende o cabeçalho dentro do jogo da conta n, que chega pela ponte do CDP. A página pede só a ação
// ("recarregar", "recompra"); a conta vem da ponte, não da página, que perde o que guarda quando recarrega e não
// pode mexer em outra conta.
func AtenderPagina(painel http.Handler, n int) func(metodo, acao, corpo string) (int, string) {
	return func(metodo, acao, corpo string) (int, string) {
		if !acaoDaPagina.MatchString(acao) {
			return http.StatusNotFound, `{"erro":"ação desconhecida"}`
		}
		req := httptest.NewRequest(metodo, fmt.Sprintf("/api/contas/%d/%s", n, acao), strings.NewReader(corpo))
		rec := httptest.NewRecorder()
		painel.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
}

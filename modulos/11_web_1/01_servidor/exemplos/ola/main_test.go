package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInicio(t *testing.T) {
	h := (&servidor{}).rotas()
	for _, esperado := range []string{"Visitas: 1", "Visitas: 2"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), esperado) {
			t.Errorf("veio %d, %q; esperado 200, %q", w.Code, w.Body.String(), esperado)
		}
	}
}

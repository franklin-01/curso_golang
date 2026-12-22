package web

import (
	"net/http/httptest"
	"testing"
)

func TestIP(t *testing.T) {
	for _, c := range []struct {
		proxy     bool
		cabecalho string
		certo     string
	}{
		{false, "", "192.0.2.1"}, {false, "9.9.9.9", "192.0.2.1"},
		{true, "9.9.9.9", "9.9.9.9"}, {true, "1.1.1.1, 9.9.9.9", "9.9.9.9"},
		{true, "", "192.0.2.1"}, {true, "lixo", "192.0.2.1"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		if c.cabecalho != "" {
			r.Header.Set("X-Forwarded-For", c.cabecalho)
		}
		if ip := (&site{proxy: c.proxy}).ip(r); ip != c.certo {
			t.Errorf("com proxy = %v e %q, o IP e %q; esperado %q", c.proxy, c.cabecalho, ip, c.certo)
		}
	}
}

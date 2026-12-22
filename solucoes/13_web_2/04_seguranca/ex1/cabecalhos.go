// Package cabecalhos liga as protecoes do navegador.
package cabecalhos

import "net/http"

// Proteger poe os cabecalhos de seguranca e recusa pedidos de outros
// sites, a nao ser os das origens confiaveis.
func Proteger(h http.Handler, https bool, confiaveis ...string) (http.Handler, error) {
	csrf := http.NewCrossOriginProtection()
	for _, origem := range confiaveis {
		if err := csrf.AddTrustedOrigin(origem); err != nil {
			return nil, err
		}
	}
	h = csrf.Handler(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := w.Header()
		c.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "same-origin")
		if https {
			c.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	}), nil
}

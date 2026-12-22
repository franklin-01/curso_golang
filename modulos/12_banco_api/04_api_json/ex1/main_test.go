package main

import (
	"sync"
	"testing"
)

func TestMoedas(t *testing.T) {
	h := rotas()
	confere(t, "GET /moedas", pedir(h, "GET", "/moedas", ""), 200, `[{"sigla":"EUR","centavos":630},{"sigla":"USD","centavos":545}]`)
	confere(t, "GET /moedas/USD", pedir(h, "GET", "/moedas/USD", ""), 200, `{"sigla":"USD","centavos":545}`)
	confere(t, "GET /moedas/usd", pedir(h, "GET", "/moedas/usd", ""), 200, `{"sigla":"USD","centavos":545}`)
	confere(t, "GET /moedas/XYZ", pedir(h, "GET", "/moedas/XYZ", ""), 404, `{"erro":"moeda nao encontrada"}`)
	confere(t, "PUT de uma nova", pedir(h, "PUT", "/moedas/ars", `{"centavos": 1}`), 201, `{"sigla":"ARS","centavos":1}`)
	confere(t, "PUT de uma que existe", pedir(h, "PUT", "/moedas/USD", `{"centavos": 550}`), 200, `{"sigla":"USD","centavos":550}`)
	confere(t, "GET depois do PUT", pedir(h, "GET", "/moedas/USD", ""), 200, `{"sigla":"USD","centavos":550}`)
	for corpo, status := range map[string]int{``: 400, `{"centavos": 5`: 400, `{"centavos": "5"}`: 400, `{"centavo": 5}`: 400, `{"centavos": 5} x`: 400, `{"centavos": 0}`: 422, `{"centavos": -5}`: 422, `{}`: 422} {
		confere(t, "PUT com "+corpo, pedir(h, "PUT", "/moedas/BAD", corpo), status, "erro")
	}
	confere(t, "GET /moedas/BAD", pedir(h, "GET", "/moedas/BAD", ""), 404, "erro")
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { pedir(h, "PUT", "/moedas/USD", `{"centavos": 7}`); pedir(h, "GET", "/moedas/USD", "") })
	}
	wg.Wait()
}

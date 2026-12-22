package acessos

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

func registro(linhas, rotas int) string {
	sorte := rand.New(rand.NewPCG(1, 2))
	var b strings.Builder
	for range linhas {
		fmt.Fprintf(&b, "%s /pagina/%d %d %d\n", []string{"GET", "POST"}[sorte.IntN(2)], sorte.IntN(rotas), []int{200, 200, 404, 500, 503}[sorte.IntN(5)], sorte.IntN(900))
	}
	return b.String()
}

func TestIgual(t *testing.T) {
	ruins := "\nGET /a 200\nget /a 200 5\nGET a 200 5\nGET /a 20 5\nGET /a 2000 5\nGET  /a 200 5\nGET /a 200 5 \nGET /a 200 -5\nGET /a 200 +5\nGET / 200 7\nGET /a 200 99999999999999999999\n GET /a 200 5\nGET /a 200 5\r\nGET /ã 500 0\nGE1 /a 200 5\nGET /a\t200 5\nGET /b 200 5\nGET /a 200 5"
	for nome, texto := range map[string]string{"vazio": "", "linhas ruins": ruins, "uma": "GET /x 599 3", "muitas": registro(1000, 20), "empates": "GET /b 200 5\nGET /a 200 5\nGET /c 200 5\n"} {
		if a, b := Resumo(texto), resumoOriginal(texto); a != b {
			t.Errorf("%s: o resumo mudou. Agora:\n%.500s\nantes:\n%.500s", nome, a, b)
		}
	}
}

func TestVelocidade(t *testing.T) {
	texto := registro(5000, 40)
	medir := func(f func(string) string) time.Duration {
		menor := time.Hour
		for range 3 {
			inicio := time.Now()
			f(texto)
			menor = min(menor, time.Since(inicio))
		}
		return menor
	}
	antes, agora := medir(resumoOriginal), medir(Resumo)
	t.Logf("original %v, agora %v: %.0f vezes", antes, agora, float64(antes)/float64(agora))
	if agora*20 > antes {
		t.Errorf("a original leva %v, e a sua, %v: precisa ser pelo menos 20 vezes mais rapida", antes, agora)
	}
}

func BenchmarkResumo(b *testing.B) {
	texto := registro(3000, 40)
	for b.Loop() {
		Resumo(texto)
	}
}

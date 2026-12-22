package notas

import (
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNotas(t *testing.T) {
	a, err := Novo(filepath.Join(t.TempDir(), "n.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fechar()
	confere(t, "sem notas", pedir(a, "GET", "/notas", ""), 200, `{"itens":[]}`)
	for i := range 25 {
		confere(t, "POST", pedir(a, "POST", "/notas", fmt.Sprintf(`{"texto":"t%d"}`, i+1)), 201, fmt.Sprintf(`{"id":%d,"texto":"t%d","versao":1}`, i+1, i+1))
	}
	confere(t, "GET com limite", pedir(a, "GET", "/notas?limite=2", ""), 200, `{"itens":[{"id":1,"texto":"t1","versao":1},{"id":2,"texto":"t2","versao":1}],"proximo":2}`)
	confere(t, "GET do fim", pedir(a, "GET", "/notas?limite=2&depois=23", ""), 200, `{"itens":[{"id":24,"texto":"t24","versao":1},{"id":25,"texto":"t25","versao":1}]}`)
	confere(t, "GET depois do fim", pedir(a, "GET", "/notas?depois=25", ""), 200, `{"itens":[]}`)
	confere(t, "GET com 5 no fim", pedir(a, "GET", "/notas?depois=24", ""), 200, `{"itens":[{"id":25,"texto":"t25","versao":1}]}`)
	for _, q := range []string{"limite=0", "limite=101", "limite=x", "depois=x", "depois=-1"} {
		confere(t, "GET /notas?"+q, pedir(a, "GET", "/notas?"+q, ""), 400, "erro")
	}
	confere(t, "PUT", pedir(a, "PUT", "/notas/1", `{"texto":"novo","versao":1}`), 200, `{"id":1,"texto":"novo","versao":2}`)
	confere(t, "PUT com a versao velha", pedir(a, "PUT", "/notas/1", `{"texto":"x","versao":1}`), 409, `{"erro":"a nota mudou","atual":{"id":1,"texto":"novo","versao":2}}`)
	confere(t, "GET /notas/1", pedir(a, "GET", "/notas/1", ""), 200, `{"id":1,"texto":"novo","versao":2}`)
	confere(t, "PUT sem texto", pedir(a, "PUT", "/notas/1", `{"texto":"","versao":2}`), 422, "erro")
	confere(t, "PUT em 99", pedir(a, "PUT", "/notas/99", `{"texto":"x","versao":1}`), 404, "erro")
	confere(t, "POST sem texto", pedir(a, "POST", "/notas", `{}`), 422, "erro")
	confere(t, "DELETE com a versao velha", pedir(a, "DELETE", "/notas/1?versao=1", ""), 409, `{"erro":"a nota mudou","atual":{"id":1,"texto":"novo","versao":2}}`)
	confere(t, "DELETE sem versao", pedir(a, "DELETE", "/notas/1", ""), 400, "erro")
	confere(t, "DELETE", pedir(a, "DELETE", "/notas/1?versao=2", ""), 204, "")
	confere(t, "DELETE de novo", pedir(a, "DELETE", "/notas/1?versao=2", ""), 404, "erro")

	var certas, conflitos atomic.Int64
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			switch w := pedir(a, "PUT", "/notas/2", fmt.Sprintf(`{"texto":"p%d","versao":1}`, i)); w.Code {
			case 200:
				certas.Add(1)
			case 409:
				conflitos.Add(1)
			default:
				t.Errorf("um PUT ao mesmo tempo respondeu %d", w.Code)
			}
		})
	}
	wg.Wait()
	if certas.Load() != 1 || conflitos.Load() != 19 {
		t.Errorf("com 20 PUT juntos, %d deram certo e %d deram conflito; o certo e 1 e 19", certas.Load(), conflitos.Load())
	}
}

package sincronizar

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type falso struct {
	paginas map[string]string // por ?depois
	erros   []int             // status a devolver antes de funcionar
	pedidos []string
}

func (f *falso) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.pedidos = append(f.pedidos, r.URL.String())
	if len(f.erros) > 0 {
		s := f.erros[0]
		f.erros = f.erros[1:]
		if s == 0 { // derruba a conexao
			panic(http.ErrAbortHandler)
		}
		w.WriteHeader(s)
		return
	}
	fmt.Fprint(w, f.paginas[r.URL.Query().Get("depois")])
}

func preparar(t *testing.T) (*falso, Cliente, *sql.DB) {
	t.Helper()
	f := &falso{paginas: map[string]string{
		"":  `{"itens":[{"id":1,"nome":"cafe","preco":1500},{"id":2,"nome":"pao","preco":80}],"proximo":2}`,
		"2": `{"itens":[{"id":5,"nome":"copo d'agua","preco":100}],"proximo":5}`,
		"5": `{"itens":[]}`,
	}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	db, err := Abrir(filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return f, Cliente{HTTP: srv.Client(), Base: srv.URL, Tentativas: 3, Pausa: time.Millisecond}, db
}

func tabela(t *testing.T, db *sql.DB, certo string) {
	t.Helper()
	var s sql.NullString
	err := db.QueryRow("SELECT group_concat(id || ':' || nome || ':' || preco, ' | ') FROM (SELECT * FROM produtos ORDER BY id)").Scan(&s)
	if err != nil || s.String != certo {
		t.Errorf("a tabela ficou %q (%v); o certo e %q", s.String, err, certo)
	}
}

func TestSincronizar(t *testing.T) {
	f, c, db := preparar(t)
	ctx := context.Background()
	r, err := c.Sincronizar(ctx, db)
	if err != nil || r != (Resultado{Novos: 3}) {
		t.Errorf("a primeira vez devolveu %+v e %v; o certo e 3 novos", r, err)
	}
	if s := strings.Join(f.pedidos, " "); s != "/produtos /produtos?depois=2 /produtos?depois=5" {
		t.Errorf("os pedidos foram %s", s)
	}
	inicial := "1:cafe:1500 | 2:pao:80 | 5:copo d'agua:100"
	tabela(t, db, inicial)
	if r, err := c.Sincronizar(ctx, db); err != nil || r != (Resultado{}) {
		t.Errorf("sem mudancas, devolveu %+v e %v", r, err)
	}

	f.paginas[""] = `{"itens":[{"id":1,"nome":"cafe","preco":1700}],"proximo":2}`
	f.paginas["2"] = `{"itens":[{"id":5,"nome":"copo","preco":100},{"id":7,"nome":"suco","preco":9}]}`
	f.erros = []int{400}
	if _, err := c.Sincronizar(ctx, db); err == nil {
		t.Errorf("com o status 400, nao houve erro")
	}
	tabela(t, db, inicial)
	f.erros, f.pedidos = []int{503, 429, 500}, nil
	if _, err := c.Sincronizar(ctx, db); err == nil || len(f.pedidos) != 3 {
		t.Errorf("com 3 falhas seguidas, foram %d pedidos, e o erro foi %v; o certo e 3 e um erro", len(f.pedidos), err)
	}
	f.erros = []int{503, 0}
	if r, err := c.Sincronizar(ctx, db); err != nil || r != (Resultado{Novos: 1, Mudados: 2, Apagados: 1}) {
		t.Errorf("com 2 falhas e depois sucesso, devolveu %+v e %v; o certo e 1 novo, 2 mudados e 1 apagado", r, err)
	}
	tabela(t, db, "1:cafe:1700 | 5:copo:100 | 7:suco:9")

	f.paginas["2"] = `{"itens":[],"proximo":2}`
	f.pedidos = nil
	if _, err := c.Sincronizar(ctx, db); err == nil {
		t.Errorf("com um proximo que nao aumenta, nao houve erro")
	}
	f.paginas["2"] = `{"itens":`
	if _, err := c.Sincronizar(ctx, db); err == nil {
		t.Errorf("com um JSON cortado, nao houve erro")
	}
	tabela(t, db, "1:cafe:1700 | 5:copo:100 | 7:suco:9")
}

func TestContexto(t *testing.T) {
	f, c, db := preparar(t)
	f.erros = []int{503, 503, 503}
	c.Pausa = time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	inicio := time.Now()
	if _, err := c.Sincronizar(ctx, db); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("com o prazo esgotado na pausa, o erro foi %v", err)
	}
	if time.Since(inicio) > 2*time.Second {
		t.Errorf("o contexto nao interrompeu a pausa")
	}
}

func TestPausaDobra(t *testing.T) {
	f, c, db := preparar(t)
	f.erros = []int{503, 503, 503}
	c.Tentativas, c.Pausa = 4, 20*time.Millisecond
	inicio := time.Now()
	if _, err := c.Sincronizar(context.Background(), db); err != nil {
		t.Errorf("devolveu %v", err)
	}
	if d := time.Since(inicio); d < 140*time.Millisecond {
		t.Errorf("tres pausas a partir de 20ms levaram %v; o certo e pelo menos 140ms (20 + 40 + 80)", d)
	}
}

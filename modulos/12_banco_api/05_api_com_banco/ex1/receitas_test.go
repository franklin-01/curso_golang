package receitas

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestReceitas(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "r.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	h := Nova(b)
	bolo, pao, ovo := `{"id":1,"nome":"bolo","minutos":60}`, `{"id":2,"nome":"pao d'alho","minutos":15}`, `{"id":3,"nome":"ovo","minutos":15}`
	confere(t, "GET sem receitas", pedir(h, "GET", "/receitas", ""), 200, `[]`)
	confere(t, "POST do bolo", pedir(h, "POST", "/receitas", `{"id":9,"nome":"bolo","minutos":60}`), 201, bolo)
	confere(t, "POST do pao", pedir(h, "POST", "/receitas", `{"nome":"pao d'alho","minutos":15}`), 201, pao)
	confere(t, "POST do ovo", pedir(h, "POST", "/receitas", `{"nome":"ovo","minutos":15}`), 201, ovo)
	confere(t, "POST repetido", pedir(h, "POST", "/receitas", `{"nome":"ovo","minutos":1}`), 409, "erro")
	confere(t, "GET /receitas", pedir(h, "GET", "/receitas", ""), 200, "["+ovo+","+pao+","+bolo+"]")
	confere(t, "GET com maximo", pedir(h, "GET", "/receitas?maximo=15", ""), 200, "["+ovo+","+pao+"]")
	confere(t, "GET /receitas/2", pedir(h, "GET", "/receitas/2", ""), 200, pao)
	confere(t, "DELETE", pedir(h, "DELETE", "/receitas/2", ""), 204, "")
	confere(t, "DELETE de novo", pedir(h, "DELETE", "/receitas/2", ""), 404, "erro")
	confere(t, "GET da apagada", pedir(h, "GET", "/receitas/2", ""), 404, "erro")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err1 := b.Criar(ctx, Receita{Nome: "x", Minutos: 1})
	_, err2 := b.Ver(ctx, 1)
	_, err3 := b.Listar(ctx, 0)
	for nome, err := range map[string]error{"Criar": err1, "Ver": err2, "Listar": err3, "Apagar": b.Apagar(ctx, 1)} {
		if !errors.Is(err, context.Canceled) {
			t.Errorf("com o contexto cancelado, %s devolveu %v", nome, err)
		}
	}
	b.Fechar()
	confere(t, "com o banco fechado", pedir(h, "GET", "/receitas", ""), 500, `{"erro":"erro interno"}`)
}

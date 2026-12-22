package catalogo

import (
	"path/filepath"
	"testing"
)

func TestCatalogo(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "c.db")
	c, err := Novo(arquivo)
	if err != nil {
		t.Fatal(err)
	}
	confere(t, "sem categorias", pedir(c, "GET", "/categorias", ""), 200, `[]`)
	confere(t, "sem produtos", pedir(c, "GET", "/produtos", ""), 200, `[]`)
	confere(t, "POST /categorias", pedir(c, "POST", "/categorias", `{"nome":"padaria"}`), 201, `{"id":1,"nome":"padaria"}`)
	confere(t, "POST /categorias", pedir(c, "POST", "/categorias", `{"nome":"bebidas"}`), 201, `{"id":2,"nome":"bebidas"}`)
	confere(t, "categoria repetida", pedir(c, "POST", "/categorias", `{"nome":"bebidas"}`), 409, "erro")
	confere(t, "categoria sem nome", pedir(c, "POST", "/categorias", `{"nome":" "}`), 422, "erro")
	confere(t, "categoria com JSON errado", pedir(c, "POST", "/categorias", `{"nom":"x"}`), 400, "erro")

	w := pedir(c, "POST", "/produtos", `{"nome":"suco","preco":900,"categoria_id":2}`)
	confere(t, "POST /produtos", w, 201, "")
	confere(t, "POST /produtos", pedir(c, "POST", "/produtos", `{"nome":"cafe","preco":0,"categoria_id":2}`), 201, "")
	confere(t, "POST /produtos", pedir(c, "POST", "/produtos", `{"nome":"pao","preco":80,"categoria_id":1}`), 201, "")
	for corpo, status := range map[string]int{`{"nome":"x","preco":1,"categoria_id":9}`: 422, `{"nome":"","preco":1,"categoria_id":1}`: 422, `{"nome":"x","preco":-1,"categoria_id":1}`: 422, `{"nome":"x"`: 400} {
		confere(t, "POST /produtos com "+corpo, pedir(c, "POST", "/produtos", corpo), status, "erro")
	}
	cafe, suco, pao := `{"id":2,"nome":"cafe","preco":0,"categoria":"bebidas"}`, `{"id":1,"nome":"suco","preco":900,"categoria":"bebidas"}`, `{"id":3,"nome":"pao","preco":80,"categoria":"padaria"}`
	confere(t, "GET /produtos", pedir(c, "GET", "/produtos", ""), 200, "["+cafe+","+pao+","+suco+"]")
	confere(t, "GET com filtro", pedir(c, "GET", "/produtos?categoria=2", ""), 200, "["+cafe+","+suco+"]")
	confere(t, "GET com filtro vazio", pedir(c, "GET", "/produtos?categoria=9", ""), 200, "[]")
	confere(t, "GET com filtro errado", pedir(c, "GET", "/produtos?categoria=x", ""), 400, "erro")
	confere(t, "DELETE com produtos", pedir(c, "DELETE", "/categorias/2", ""), 409, "erro")
	pedir(c, "POST", "/categorias", `{"nome":"vazia"}`)
	confere(t, "GET /categorias", pedir(c, "GET", "/categorias", ""), 200, `[{"id":2,"nome":"bebidas","produtos":2},{"id":1,"nome":"padaria","produtos":1},{"id":3,"nome":"vazia","produtos":0}]`)
	confere(t, "DELETE", pedir(c, "DELETE", "/categorias/3", ""), 204, "")
	confere(t, "DELETE de novo", pedir(c, "DELETE", "/categorias/3", ""), 404, "erro")
	c.Fechar()
	confere(t, "com o banco fechado", pedir(c, "GET", "/produtos", ""), 500, `{"erro":"erro interno"}`)
	if c, err = Novo(arquivo); err != nil {
		t.Fatalf("abrir de novo devolveu %v", err)
	}
	defer c.Fechar()
	confere(t, "depois de reabrir", pedir(c, "GET", "/produtos?categoria=1", ""), 200, "["+pao+"]")
}

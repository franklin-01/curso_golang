package main

import (
	"sync"
	"testing"
)

func TestContatos(t *testing.T) {
	h := rotas()
	ana := `{"id":1,"nome":"Ana","email":"ana@x.com","fones":["99","88"]}`
	rui := `{"id":2,"nome":"Rui","email":"rui@x.com","fones":[]}`
	confere(t, "lista vazia", pedir(h, "GET", "/contatos", ""), 200, `{"itens":[],"total":0}`)
	w := pedir(h, "POST", "/contatos", `{"nome":"Ana","email":"ana@x.com","fones":["99","88"]}`)
	confere(t, "POST da Ana", w, 201, ana)
	if l := w.Header().Get("Location"); l != "/contatos/1" {
		t.Errorf("o Location e %q", l)
	}
	confere(t, "POST do Rui", pedir(h, "POST", "/contatos", `{"nome":" Rui ","email":"rui@x.com"}`), 201, rui)
	confere(t, "GET /contatos", pedir(h, "GET", "/contatos", ""), 200, `{"itens":[`+ana+`,`+rui+`],"total":2}`)
	confere(t, "busca", pedir(h, "GET", "/contatos?busca=AN", ""), 200, `{"itens":[`+ana+`],"total":1}`)
	confere(t, "GET /contatos/2", pedir(h, "GET", "/contatos/2", ""), 200, rui)

	confere(t, "dois erros", pedir(h, "POST", "/contatos", `{"nome":" ","email":"x"}`), 422, `{"erro":"dados invalidos","campos":{"nome":"obrigatorio","email":"invalido"}}`)
	confere(t, "email repetido", pedir(h, "POST", "/contatos", `{"nome":"A","email":"ANA@x.com"}`), 409, "erro")
	confere(t, "id no corpo", pedir(h, "POST", "/contatos", `{"id":7,"nome":"A","email":"a@b"}`), 400, "erro")
	confere(t, "JSON errado", pedir(h, "POST", "/contatos", `{"nome":`), 400, "erro")

	confere(t, "PATCH vazio", pedir(h, "PATCH", "/contatos/1", `{}`), 200, ana)
	confere(t, "PATCH do nome", pedir(h, "PATCH", "/contatos/1", `{"nome":"Ana L"}`), 200, `{"id":1,"nome":"Ana L","email":"ana@x.com","fones":["99","88"]}`)
	confere(t, "PATCH do proprio email", pedir(h, "PATCH", "/contatos/1", `{"email":"Ana@x.com"}`), 200, `{"id":1,"nome":"Ana L","email":"Ana@x.com","fones":["99","88"]}`)
	confere(t, "PATCH com email de outro", pedir(h, "PATCH", "/contatos/1", `{"nome":"Z","email":"RUI@x.com"}`), 409, "erro")
	confere(t, "PATCH invalido", pedir(h, "PATCH", "/contatos/1", `{"nome":"","fones":[]}`), 422, `{"erro":"dados invalidos","campos":{"nome":"obrigatorio"}}`)
	confere(t, "nada mudou", pedir(h, "GET", "/contatos/1", ""), 200, `{"id":1,"nome":"Ana L","email":"Ana@x.com","fones":["99","88"]}`)
	confere(t, "PATCH que esvazia", pedir(h, "PATCH", "/contatos/1", `{"fones":[]}`), 200, `{"id":1,"nome":"Ana L","email":"Ana@x.com","fones":[]}`)

	confere(t, "DELETE", pedir(h, "DELETE", "/contatos/2", ""), 204, "")
	for _, p := range [][2]string{{"GET", "/contatos/2"}, {"DELETE", "/contatos/2"}, {"PATCH", "/contatos/2"}, {"GET", "/contatos/x"}} {
		confere(t, p[0]+" "+p[1], pedir(h, p[0], p[1], `{}`), 404, "erro")
	}
	confere(t, "o id nao volta", pedir(h, "POST", "/contatos", `{"nome":"Bia","email":"rui@x.com"}`), 201, `{"id":3,"nome":"Bia","email":"rui@x.com","fones":[]}`)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			pedir(h, "POST", "/contatos", `{"nome":"Eva","email":"eva@x.com","fones":["1"]}`)
			pedir(h, "PATCH", "/contatos/4", `{"fones":["2"]}`)
			pedir(h, "GET", "/contatos", "")
		})
	}
	wg.Wait()
	confere(t, "20 POST iguais ao mesmo tempo", pedir(h, "GET", "/contatos?busca=eva", ""), 200, `{"itens":[{"id":4,"nome":"Eva","email":"eva@x.com","fones":["2"]}],"total":1}`)
}

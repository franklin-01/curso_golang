package documentos

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestDocumentos(t *testing.T) {
	a, err := Novo(filepath.Join(t.TempDir(), "d.db"), func(r *http.Request) string { return r.Header.Get("Quem") })
	if err != nil {
		t.Fatal(err)
	}
	defer a.Fechar()
	deve := func(quem, metodo, url, corpo string, status int, certo string) {
		t.Helper()
		if certo == "" && status >= 400 {
			certo = "erro"
		}
		confere(t, metodo+" "+url+" "+corpo+" de "+quem, pedir(a, metodo, url, corpo, "Quem: "+quem), status, certo)
	}
	for _, p := range [][2]string{{"GET", "/documentos"}, {"POST", "/documentos"}, {"GET", "/documentos/1"}, {"DELETE", "/documentos/1"}, {"PUT", "/documentos/1/pessoas/x"}} {
		deve("", p[0], p[1], `{}`, 401, "")
	}
	deve("ana", "GET", "/documentos", "", 200, `[]`)
	deve("ana", "POST", "/documentos", `{"texto":"oi"}`, 201, `{"id":1,"dono":"ana","texto":"oi","papel":"dono"}`)
	deve("rui", "POST", "/documentos", `{"texto":"do rui"}`, 201, `{"id":2,"dono":"rui","texto":"do rui","papel":"dono"}`)
	deve("ana", "POST", "/documentos", `{"texto":""}`, 422, "")
	deve("ana", "POST", "/documentos", `{`, 400, "")

	deve("bia", "GET", "/documentos/1", "", 404, `{"erro":"documento nao existe"}`)
	deve("bia", "GET", "/documentos/99", "", 404, `{"erro":"documento nao existe"}`)
	deve("bia", "PUT", "/documentos/1", `{"texto":"x"}`, 404, "")
	deve("bia", "DELETE", "/documentos/1", "", 404, "")
	deve("bia", "PUT", "/documentos/1/pessoas/bia", `{"papel":"editor"}`, 404, "")
	deve("bia", "DELETE", "/documentos/1/pessoas/bia", "", 404, "")

	deve("ana", "PUT", "/documentos/1/pessoas/bia", `{"papel":"chefe"}`, 422, "")
	deve("ana", "PUT", "/documentos/1/pessoas/ana", `{"papel":"leitor"}`, 422, "")
	deve("ana", "PUT", "/documentos/1/pessoas/bia", `{"papel":"leitor"}`, 204, "")
	deve("bia", "GET", "/documentos/1", "", 200, `{"id":1,"dono":"ana","texto":"oi","papel":"leitor"}`)
	deve("bia", "PUT", "/documentos/1", `{"texto":"x"}`, 403, "")
	deve("bia", "DELETE", "/documentos/1", "", 403, "")
	deve("bia", "PUT", "/documentos/1/pessoas/bia", `{"papel":"editor"}`, 403, "")
	deve("ana", "PUT", "/documentos/1/pessoas/bia", `{"papel":"editor"}`, 204, "")
	deve("ana", "PUT", "/documentos/1/pessoas/leo", `{"papel":"leitor"}`, 204, "")
	deve("bia", "PUT", "/documentos/1", `{"texto":"mudado"}`, 200, `{"id":1,"dono":"ana","texto":"mudado","papel":"editor"}`)
	deve("bia", "DELETE", "/documentos/1", "", 403, "")
	deve("bia", "DELETE", "/documentos/1/pessoas/leo", "", 403, "")
	deve("rui", "PUT", "/documentos/2/pessoas/ana", `{"papel":"leitor"}`, 204, "")
	deve("ana", "GET", "/documentos", "", 200, `[{"id":1,"dono":"ana","texto":"mudado","papel":"dono"},{"id":2,"dono":"rui","texto":"do rui","papel":"leitor"}]`)
	deve("leo", "GET", "/documentos", "", 200, `[{"id":1,"dono":"ana","texto":"mudado","papel":"leitor"}]`)
	deve("leo", "DELETE", "/documentos/1/pessoas/leo", "", 204, "")
	deve("leo", "GET", "/documentos/1", "", 404, "")
	deve("ana", "DELETE", "/documentos/1/pessoas/leo", "", 404, "")
	deve("ana", "DELETE", "/documentos/1/pessoas/bia", "", 204, "")
	deve("ana", "PUT", "/documentos/1/pessoas/leo", `{"papel":"leitor"}`, 204, "")
	deve("ana", "DELETE", "/documentos/1", "", 204, "")
	deve("leo", "GET", "/documentos", "", 200, `[]`)
	deve("ana", "GET", "/documentos/1", "", 404, "")
}

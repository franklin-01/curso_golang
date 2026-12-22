package main

import (
	"strings"
	"testing"
)

func TestMedia(t *testing.T) {
	h := rotas()
	confere(t, "POST /media", pedir(h, "POST", "/media", `{"notas":[7,8.5,10]}`), 200, `{"media":8.5,"maior":10,"menor":7}`)
	confere(t, "POST /media com uma", pedir(h, "POST", "/media", `{"notas":[0]}`), 200, `{"media":0,"maior":0,"menor":0}`)
	for corpo, status := range map[string]int{`{"notas":[]}`: 422, `{}`: 422, `{"notas":[11]}`: 422, `{"notas":[5,-1]}`: 422, `[1]`: 400, `{"notas":["a"]}`: 400, `{"notas":[1],"x":1}`: 400, `{"notas":[1]}{}`: 400, ``: 400} {
		confere(t, "POST /media com "+corpo, pedir(h, "POST", "/media", corpo), status, "erro")
	}
}

func TestTroco(t *testing.T) {
	h := rotas()
	confere(t, "POST /troco", pedir(h, "POST", "/troco", `{"total":3790,"pago":5000}`), 200,
		`{"troco":1210,"notas":[{"valor":1000,"quantidade":1},{"valor":200,"quantidade":1},{"valor":10,"quantidade":1}]}`)
	confere(t, "troco de 0,09", pedir(h, "POST", "/troco", `{"total":1,"pago":10}`), 200,
		`{"troco":9,"notas":[{"valor":5,"quantidade":1},{"valor":1,"quantidade":4}]}`)
	confere(t, "sem troco", pedir(h, "POST", "/troco", `{"total":100,"pago":100}`), 200, `{"troco":0,"notas":[]}`)
	for corpo, status := range map[string]int{`{"total":100,"pago":99}`: 422, `{"total":-1,"pago":5}`: 422, `{"total":1.5,"pago":5}`: 400, `{"totall":1,"pago":5}`: 400} {
		confere(t, "POST /troco com "+corpo, pedir(h, "POST", "/troco", corpo), status, "erro")
	}
	grande := `{"total":1,"pago":` + strings.Repeat(" ", 1<<20) + `5}`
	confere(t, "corpo de mais de 1 MB", pedir(h, "POST", "/troco", grande), 413, "erro")
	confere(t, "GET /troco", pedir(h, "GET", "/troco", ""), 405, "")
}

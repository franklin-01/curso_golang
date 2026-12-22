package main

import "testing"

func TestContas(t *testing.T) {
	h := rotas()
	for _, c := range []struct {
		url    string
		status int
		texto  string
	}{
		{"/somar/2/3", 200, "5"}, {"/somar/-2/1", 200, "-1"}, {"/somar/abc/1", 400, "numero invalido: abc"}, {"/somar/1/2x", 400, "numero invalido: 2x"},
		{"/dividir/9/2", 200, "4"}, {"/dividir/9/0", 400, "divisao por zero"}, {"/dividir/9/z", 400, "numero invalido: z"},
		{"/repetir/go/3", 200, "gogogo"}, {"/repetir/x/100", 200, "xxx"}, {"/repetir/x/0", 400, ""}, {"/repetir/x/101", 400, ""}, {"/repetir/x/y", 400, "numero invalido: y"},
		{"/somar/1", 404, ""},
	} {
		w := pedir(h, "GET", c.url, "")
		confere(t, "GET "+c.url, w, c.status, c.texto)
	}
	confere(t, "POST /somar/1/2", pedir(h, "POST", "/somar/1/2", ""), 405)
}

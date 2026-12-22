package main

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var pagina = template.Must(template.New("").Parse(`<!DOCTYPE html>
<html lang="pt-br">
<head><meta charset="utf-8"><title>Conversor</title></head>
<body>
  <form method="get" action="/">
    <input name="valor" value="{{.Valor}}">
    <select name="para">
      <option value="f"{{if eq .Para "f"}} selected{{end}}>para Fahrenheit</option>
      <option value="c"{{if eq .Para "c"}} selected{{end}}>para Celsius</option>
    </select>
    <button>Converter</button>
  </form>
  {{with .Erro}}<p class="erro">{{.}}</p>{{end}}
  {{with .Resultado}}<p>{{.}}</p>{{end}}
</body>
</html>
`))

type dados struct {
	Valor, Para     string // como foram mandados
	Erro, Resultado string
}

func converter(valor, para string) (string, error) {
	n, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", 1), 64)
	if err != nil {
		return "", fmt.Errorf("valor invalido")
	}
	switch para {
	case "f":
		return fmt.Sprintf("%s C = %.1f F", valor, n*9/5+32), nil
	case "c":
		return fmt.Sprintf("%s F = %.1f C", valor, (n-32)*5/9), nil
	}
	return "", fmt.Errorf("escala invalida")
}

func inicio(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	d := dados{Valor: strings.TrimSpace(q.Get("valor")), Para: q.Get("para")}
	status := http.StatusOK
	if d.Valor != "" {
		var err error
		if d.Resultado, err = converter(d.Valor, d.Para); err != nil {
			d.Erro = err.Error()
			status = http.StatusUnprocessableEntity
		}
	}
	var buf bytes.Buffer
	if err := pagina.Execute(&buf, d); err != nil {
		log.Println("template:", err)
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", inicio)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}

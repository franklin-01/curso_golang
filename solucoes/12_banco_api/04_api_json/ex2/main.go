package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
)

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func falhar(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func ler(w http.ResponseWriter, r *http.Request, destino any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		return err
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return errors.New("ha mais de um valor")
	}
	return nil
}

// lerOuFalhar le o corpo. Se houver um erro, ja responde.
func lerOuFalhar(w http.ResponseWriter, r *http.Request, destino any) bool {
	err := ler(w, r, destino)
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		falhar(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
	case err != nil:
		falhar(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
	}
	return err == nil
}

func media(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Notas []float64 `json:"notas"`
	}
	if !lerOuFalhar(w, r, &dados) {
		return
	}
	if len(dados.Notas) == 0 {
		falhar(w, http.StatusUnprocessableEntity, "informe as notas")
		return
	}
	soma := 0.0
	for _, n := range dados.Notas {
		if n < 0 || n > 10 {
			falhar(w, http.StatusUnprocessableEntity, "as notas vao de 0 a 10")
			return
		}
		soma += n
	}
	responder(w, http.StatusOK, map[string]float64{
		"media": soma / float64(len(dados.Notas)),
		"maior": slices.Max(dados.Notas),
		"menor": slices.Min(dados.Notas),
	})
}

type Nota struct {
	Valor      int `json:"valor"`
	Quantidade int `json:"quantidade"`
}

type Troco struct {
	Troco int    `json:"troco"`
	Notas []Nota `json:"notas"`
}

func calcularTroco(valor int) Troco {
	t := Troco{Troco: valor, Notas: []Nota{}}
	for _, nota := range []int{10000, 5000, 2000, 1000, 500, 200, 100, 50, 25, 10, 5, 1} {
		if n := valor / nota; n > 0 {
			t.Notas = append(t.Notas, Nota{Valor: nota, Quantidade: n})
			valor -= n * nota
		}
	}
	return t
}

func troco(w http.ResponseWriter, r *http.Request) {
	var dados struct {
		Total int `json:"total"`
		Pago  int `json:"pago"`
	}
	if !lerOuFalhar(w, r, &dados) {
		return
	}
	if dados.Total < 0 || dados.Pago < dados.Total {
		falhar(w, http.StatusUnprocessableEntity, "o valor pago nao cobre o total")
		return
	}
	responder(w, http.StatusOK, calcularTroco(dados.Pago-dados.Total))
}

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /media", media)
	mux.HandleFunc("POST /troco", troco)
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", rotas()))
}

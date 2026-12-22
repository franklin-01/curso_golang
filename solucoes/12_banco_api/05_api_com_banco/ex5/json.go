package reservas

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

func responder(w http.ResponseWriter, status int, dados any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(dados); err != nil {
		log.Println("responder:", err)
	}
}

func responderErro(w http.ResponseWriter, status int, mensagem string) {
	responder(w, status, map[string]string{"erro": mensagem})
}

func falhar(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, errNaoExiste):
		responderErro(w, http.StatusNotFound, err.Error())
	case errors.Is(err, errSala):
		responderErro(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, errRepetida), errors.Is(err, errOcupada), errors.Is(err, errComecou):
		responderErro(w, http.StatusConflict, err.Error())
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		responderErro(w, http.StatusInternalServerError, "erro interno")
	}
}

func ler(w http.ResponseWriter, r *http.Request, destino any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	err := d.Decode(destino)
	if err == nil && d.Decode(&struct{}{}) != io.EOF {
		err = errors.New("ha mais de um valor")
	}
	if err != nil {
		responderErro(w, http.StatusBadRequest, "JSON invalido: "+err.Error())
	}
	return err == nil
}

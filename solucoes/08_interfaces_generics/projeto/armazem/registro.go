package armazem

import (
	"fmt"
	"io"
)

type registro struct {
	dentro Armazem
	w      io.Writer
}

// ComRegistro embrulha um armazem e escreve em w cada operacao.
func ComRegistro(a Armazem, w io.Writer) Armazem {
	return &registro{dentro: a, w: w}
}

func (r *registro) anotar(operacao string, err error) {
	if err != nil {
		fmt.Fprintf(r.w, "%s: %v\n", operacao, err)
		return
	}
	fmt.Fprintf(r.w, "%s: ok\n", operacao)
}

func (r *registro) Guardar(chave, texto string) error {
	err := r.dentro.Guardar(chave, texto)
	r.anotar("guardar "+chave, err)
	return err
}

func (r *registro) Pegar(chave string) (string, error) {
	texto, err := r.dentro.Pegar(chave)
	r.anotar("pegar "+chave, err)
	return texto, err
}

func (r *registro) Apagar(chave string) error {
	err := r.dentro.Apagar(chave)
	r.anotar("apagar "+chave, err)
	return err
}

func (r *registro) Chaves() ([]string, error) {
	chaves, err := r.dentro.Chaves()
	r.anotar("listar", err)
	return chaves, err
}

package main

import (
	"errors"
	"fmt"
)

var ErrPermissao = errors.New("sem permissao")

func autorizar(usuario string) error {
	if usuario != "admin" {
		return ErrPermissao
	}
	return nil
}

func apagar(usuario, item string) error {
	if err := autorizar(usuario); err != nil {
		return fmt.Errorf("apagar %q: %w", item, err)
	}
	return nil
}

func main() {
	for _, usuario := range []string{"admin", "ana"} {
		err := apagar(usuario, "fotos")
		if err == nil {
			fmt.Printf("%s: ok\n", usuario)
			continue
		}
		fmt.Printf("%s: %v\n", usuario, err)
		if errors.Is(err, ErrPermissao) {
			fmt.Println("Chame o administrador")
		}
	}
}

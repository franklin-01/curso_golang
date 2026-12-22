// Package relatorio monta os textos do relatorio da turma.
package relatorio

import (
	"fmt"

	"turma/aluno"
)

const mediaMinima = 7

// Linha descreve um aluno em uma linha.
func Linha(a aluno.Aluno) string {
	situacao := "reprovado"
	if a.Media() >= mediaMinima {
		situacao = "aprovado"
	}
	return fmt.Sprintf("%-10s%6.2f  %s", a.Nome, a.Media(), situacao)
}

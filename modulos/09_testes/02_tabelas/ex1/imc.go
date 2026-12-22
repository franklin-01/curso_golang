// Package imc classifica o indice de massa corporal.
package imc

// Faixa descreve um valor de IMC.
func Faixa(imc float64) string {
	switch {
	case imc < 18.5:
		return "abaixo do peso"
	case imc < 25:
		return "normal"
	case imc < 30:
		return "sobrepeso"
	}
	return "obesidade"
}

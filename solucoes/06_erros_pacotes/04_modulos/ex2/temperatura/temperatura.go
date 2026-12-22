// Package temperatura converte temperaturas.
package temperatura

// ParaFahrenheit converte graus Celsius em Fahrenheit.
func ParaFahrenheit(c float64) float64 {
	return c*9/5 + 32
}

// ParaCelsius converte graus Fahrenheit em Celsius.
func ParaCelsius(f float64) float64 {
	return (f - 32) * 5 / 9
}

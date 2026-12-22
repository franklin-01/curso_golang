package temperatura

import (
	"math"
	"testing"
)

func TestTemperatura(t *testing.T) {
	if r := ParaFahrenheit(100); math.Abs(r-212) > 0.01 {
		t.Errorf("ParaFahrenheit(100) devolveu %v; o certo e 212", r)
	}
	if r := ParaCelsius(-40); math.Abs(r+40) > 0.01 {
		t.Errorf("ParaCelsius(-40) devolveu %v; o certo e -40", r)
	}
}

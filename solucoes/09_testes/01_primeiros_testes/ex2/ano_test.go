package ano

import "testing"

func TestComum(t *testing.T) {
	if Bissexto(2023) {
		t.Error("Bissexto(2023) = true; esperado false")
	}
	if Bissexto(2022) {
		t.Error("Bissexto(2022) = true; esperado false")
	}
}

func TestDivisivelPor4(t *testing.T) {
	if !Bissexto(2024) {
		t.Error("Bissexto(2024) = false; esperado true")
	}
}

func TestDivisivelPor100(t *testing.T) {
	if Bissexto(1900) {
		t.Error("Bissexto(1900) = true; esperado false")
	}
}

func TestDivisivelPor400(t *testing.T) {
	if !Bissexto(2000) {
		t.Error("Bissexto(2000) = false; esperado true")
	}
}

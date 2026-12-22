package tranca_test

import (
	"fmt"
	"testing"
	"time"

	"tranca"
)

type bancada struct {
	*tranca.Tranca
	t    *testing.T
	hora time.Time
}

func nova(t *testing.T, maximo int) *bancada {
	b := &bancada{t: t, hora: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
	b.Tranca = tranca.Nova(maximo, func() time.Time { return b.hora })
	return b
}

func (b *bancada) falhar(n int, nome, ip string) {
	for range n {
		b.Falhou(nome, ip)
	}
}

func (b *bancada) deve(nome, ip string, certo time.Duration) {
	b.t.Helper()
	if d := b.Espera(nome, ip); d != certo {
		b.t.Errorf("Espera(%q, %q) = %v; esperado %v", nome, ip, d, certo)
	}
}

func TestQuintaFalha(t *testing.T) {
	b := nova(t, 99)
	b.falhar(4, "ana", "a")
	b.deve("ana", "a", 0)
	b.falhar(1, "ana", "a")
	b.deve("ana", "a", time.Minute)
	b.hora = b.hora.Add(time.Minute)
	b.deve("ana", "a", 0)
}

func TestDobra(t *testing.T) {
	b := nova(t, 99)
	b.falhar(7, "ana", "a")
	b.deve("ana", "a", 4*time.Minute)
}

func TestMaximoDeUmaHora(t *testing.T) {
	b := nova(t, 99)
	b.falhar(15, "ana", "a")
	b.deve("ana", "a", time.Hour)
}

func TestOutrosNaoSaoAfetados(t *testing.T) {
	b := nova(t, 99)
	b.falhar(5, "ana", "a")
	b.deve("ana", "b", 0)
	b.deve("bia", "a", 0)
}

func TestMesmoNome(t *testing.T) {
	b := nova(t, 99)
	b.falhar(5, " Ana", "a")
	b.deve("ana", "a", time.Minute)
}

func TestAcertou(t *testing.T) {
	b := nova(t, 99)
	b.falhar(4, "ana", "a")
	b.Acertou("ana", "a")
	b.falhar(4, "ana", "a")
	b.deve("ana", "a", 0)
}

func TestEsquece(t *testing.T) {
	b := nova(t, 99)
	b.falhar(4, "ana", "a")
	b.hora = b.hora.Add(24 * time.Hour)
	b.falhar(1, "ana", "a")
	b.deve("ana", "a", 0)
}

func TestMuitasContasDoMesmoIP(t *testing.T) {
	b := nova(t, 99)
	for i := range 20 {
		b.falhar(1, fmt.Sprint(i), "a")
	}
	b.deve("ana", "a", 10*time.Minute)
	b.deve("ana", "b", 0)
	b.hora = b.hora.Add(10 * time.Minute)
	b.deve("ana", "a", 0)
	b.falhar(1, "ana", "a")
	b.deve("ana", "a", 0)
}

func TestMemoria(t *testing.T) {
	b := nova(t, 3)
	for i := range 9 {
		b.hora = b.hora.Add(time.Second)
		b.falhar(5, fmt.Sprint(i), fmt.Sprint(i))
	}
	if n := b.Tamanho(); n != 6 {
		t.Errorf("Tamanho = %d; esperado 6", n)
	}
	b.deve("8", "8", time.Minute)
	b.deve("0", "0", 0)
}

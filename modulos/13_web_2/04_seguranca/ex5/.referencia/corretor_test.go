package tranca_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"tranca"
)

func TestCorretor(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	x := tranca.Nova(100, func() time.Time { return hora })
	ver := func(quando, nome, ip string, certo time.Duration) {
		t.Helper()
		if d := x.Espera(nome, ip); d != certo {
			t.Errorf("%s: Espera(%q, %q) devolveu %v; o certo e %v", quando, nome, ip, d, certo)
		}
	}
	falhar := func(n int, nome, ip string) {
		for range n {
			x.Falhou(nome, ip)
		}
	}
	ver("no comeco", "ana", "a", 0)
	falhar(4, "ana", "a")
	ver("4 falhas", "ana", "a", 0)
	falhar(1, " ANA ", "a")
	ver("5 falhas", "Ana", "a", time.Minute)
	ver("outro ip", "ana", "b", 0)
	ver("outro nome", "bia", "a", 0)
	hora = hora.Add(20 * time.Second)
	ver("20 segundos depois", "ana", "a", 40*time.Second)
	hora = hora.Add(40 * time.Second)
	ver("um minuto depois", "ana", "a", 0)
	for i, certo := range []time.Duration{2, 4, 8, 16, 32, 60, 60} {
		hora = hora.Add(11 * time.Minute) // a janela do ip tambem acaba
		falhar(1, "ana", "a")
		ver(fmt.Sprint(i+6, " falhas"), "ana", "a", certo*time.Minute)
	}
	hora = hora.Add(time.Hour)
	x.Acertou("ana", "a")
	falhar(4, "ana", "a")
	ver("4 falhas depois de acertar", "ana", "a", 0)
	hora = hora.Add(24 * time.Hour)
	falhar(4, "ana", "a")
	ver("4 falhas no outro dia", "ana", "a", 0)

	hora = hora.Add(time.Hour)
	for i := range 19 {
		falhar(1, fmt.Sprint("n", i), "z")
	}
	ver("19 falhas do ip", "ana", "z", 0)
	hora = hora.Add(3 * time.Minute)
	falhar(1, "n1", "z")
	x.Acertou("n2", "z")
	ver("20 falhas do ip", "ana", "z", 7*time.Minute)
	ver("outro ip ainda", "ana", "y", 0)
	hora = hora.Add(7 * time.Minute)
	ver("a janela acabou", "ana", "z", 0)
	falhar(1, "n1", "z")
	ver("uma nova janela", "ana", "z", 0)
	falhar(4, "eva", "w")
	hora = hora.Add(time.Minute)
	falhar(16, "bob", "w")
	ver("trancado pelos dois", "bob", "w", time.Hour)
	ver("trancado so pelo ip", "eva", "w", 9*time.Minute)
}

func TestCorretorMemoria(t *testing.T) {
	hora := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	x := tranca.Nova(10, func() time.Time { return hora })
	for i := range 200 {
		hora = hora.Add(time.Second)
		x.Falhou(fmt.Sprint("n", i), fmt.Sprint("ip", i))
	}
	if n := x.Tamanho(); n != 20 {
		t.Errorf("depois de 200 pares e IPs, com maximo 10, Tamanho e %d; o certo e 20", n)
	}
	for range 4 {
		x.Falhou("n195", "ip195")
	}
	if d := x.Espera("n195", "ip195"); d != time.Minute {
		t.Errorf("um dos mais novos foi esquecido: Espera devolveu %v; o certo e 1m0s", d)
	}
}

func TestCorretorJuntos(t *testing.T) {
	x := tranca.Nova(5, time.Now)
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Go(func() {
			nome := fmt.Sprint(i % 7)
			x.Falhou(nome, "a")
			x.Espera(nome, "a")
			x.Acertou(nome, "a")
			x.Tamanho()
		})
	}
	wg.Wait()
	if x.Espera("ana", "a") == 0 {
		t.Errorf("100 falhas do mesmo ip ao mesmo tempo nao o trancaram")
	}
}

package contas

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestContas(t *testing.T) {
	c := Novo(4)
	ver := func(nome string, err, certo error) {
		t.Helper()
		if !errors.Is(err, certo) {
			t.Errorf("%s devolveu %v; o certo e %v", nome, err, certo)
		}
	}
	ver("Cadastrar", c.Cadastrar("Ana_1", "cavalo na chuva"), nil)
	ver("Cadastrar repetido", c.Cadastrar("ana_1", "outra senha qualquer"), ErrExiste)
	for _, nome := range []string{"", "ab", strings.Repeat("a", 21), "ana maria", "joão", "a-b-c"} {
		ver("Cadastrar "+nome, c.Cadastrar(nome, "cavalo na chuva"), ErrNome)
	}
	ver("Cadastrar com senha curta", c.Cadastrar("rui", "123456789"), ErrSenha)
	ver("Cadastrar com senha longa", c.Cadastrar("rui", strings.Repeat("a", 73)), ErrSenha)
	ver("Entrar", c.Entrar("ana_1", "cavalo na chuva"), nil)
	ver("Entrar com maiusculas", c.Entrar("ANA_1", "cavalo na chuva"), nil)
	ver("Entrar com a senha errada", c.Entrar("ana_1", "Cavalo na chuva"), ErrLogin)
	ver("Entrar com nome desconhecido", c.Entrar("bia", "cavalo na chuva"), ErrLogin)
	ver("Entrar com senha enorme", c.Entrar("ana_1", strings.Repeat("a", 100)), ErrLogin)
	ver("TrocarSenha com a atual errada", c.TrocarSenha("ana_1", "x", "uma senha nova"), ErrLogin)
	ver("TrocarSenha por uma curta", c.TrocarSenha("ana_1", "cavalo na chuva", "curta"), ErrSenha)
	ver("a antiga ainda vale", c.Entrar("ana_1", "cavalo na chuva"), nil)
	ver("TrocarSenha", c.TrocarSenha("Ana_1", "cavalo na chuva", "uma senha nova"), nil)
	ver("a nova vale", c.Entrar("ana_1", "uma senha nova"), nil)
	ver("a antiga nao vale mais", c.Entrar("ana_1", "cavalo na chuva"), ErrLogin)
}

func TestMesmoTempo(t *testing.T) {
	c := Novo(10)
	c.Cadastrar("ana", "cavalo na chuva")
	medir := func(nome string) time.Duration {
		menor := time.Hour
		for range 3 {
			inicio := time.Now()
			c.Entrar(nome, "senha errada mesmo")
			menor = min(menor, time.Since(inicio))
		}
		return menor
	}
	existe, naoExiste := medir("ana"), medir("bia")
	if naoExiste < existe/2 {
		t.Errorf("com um nome desconhecido, a resposta leva %v; com a senha errada, %v. O tempo entrega quem tem conta", naoExiste, existe)
	}
}

func TestCadastrosJuntos(t *testing.T) {
	c := Novo(4)
	var certos atomic.Int64
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if c.Cadastrar("ana", "cavalo na chuva") == nil {
				certos.Add(1)
			}
		})
	}
	wg.Wait()
	if certos.Load() != 1 {
		t.Errorf("20 cadastros do mesmo nome ao mesmo tempo: %d deram certo", certos.Load())
	}
}

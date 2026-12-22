package conf

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type Config struct {
	Porta int           `conf:"porta" padrao:"8080"`
	Nome  string        `conf:"nome,obrigatorio"`
	Prazo time.Duration `conf:"prazo" padrao:"1m"`
	Taxa  float64       `conf:"taxa"`
	Log   bool          `conf:"log"`
	Tags  []string      `conf:"tags" padrao:"a,b"`
	Outro int
	Banco struct {
		Arquivo string `conf:"arquivo"`
		Copia   struct {
			Horas int `conf:"horas" padrao:"24"`
		} `conf:"copia"`
	} `conf:"banco"`
}

func TestCerto(t *testing.T) {
	c := Config{Outro: 5, Taxa: 1.5}
	err := Ler("# loja\nporta = 9000\n\n  nome=Minha loja = 1 \nprazo = 30s\nlog = true\ntags = x, y z ,w\nbanco.arquivo = /tmp/a b.db\nbanco.copia.horas=2\n", &c)
	if s := fmt.Sprintf("%+v", c); err != nil || s != "{Porta:9000 Nome:Minha loja = 1 Prazo:30s Taxa:1.5 Log:true Tags:[x y z w] Outro:5 Banco:{Arquivo:/tmp/a b.db Copia:{Horas:2}}}" {
		t.Errorf("Ler deu %s e %v", s, err)
	}
	if len(c.Tags) != 3 {
		t.Errorf("tags ficou com %d itens: %q; o certo e 3", len(c.Tags), c.Tags)
	}
	c = Config{}
	if err := Ler("nome = x\ntags =\ntaxa = 0.5", &c); err != nil || c.Porta != 8080 || c.Prazo != time.Minute || len(c.Tags) != 0 || c.Taxa != 0.5 || c.Banco.Copia.Horas != 24 {
		t.Errorf("com os padroes, Ler deu %+v e %v", c, err)
	}
}

func TestErros(t *testing.T) {
	var c Config
	err := Ler("porta = x\nsem igual\nprazo = 5\nbanco.copia.horas = 1\nbanco.copia.horas = 2\ncor = azul\nlog = talvez\noutro = 1", &c)
	if err == nil {
		t.Fatal("Ler nao devolveu um erro")
	}
	for _, s := range []string{"porta", "linha 2", "prazo", "banco.copia.horas", "cor", "log", "outro", "nome"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("os erros nao falam de %q:\n%v", s, err)
		}
	}
	if err := Ler("nome = x\nbanco.nada = 1", &c); err == nil || !strings.Contains(err.Error(), "banco.nada") {
		t.Errorf("com banco.nada, o erro foi %v", err)
	}
	var ruim struct {
		M map[string]int `conf:"m"`
	}
	if err := Ler("", &ruim); err == nil || !strings.Contains(err.Error(), "m") {
		t.Errorf("com um campo map, o erro foi %v", err)
	}
	for _, d := range []any{nil, c, 5, (*Config)(nil), new(int)} {
		if err := Ler("nome = x", d); err == nil {
			t.Errorf("Ler aceitou o destino %T", d)
		}
	}
}

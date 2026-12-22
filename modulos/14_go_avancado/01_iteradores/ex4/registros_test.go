package registros

import (
	"errors"
	"fmt"
	"io"
	"iter"
	"runtime"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func texto(s iter.Seq2[Linha, error], maximo int) (string, error) {
	r, n := "", 0
	for l, err := range s {
		if err != nil {
			return r, err
		}
		if n++; n > maximo {
			break
		}
		r += l.Hora.Format("05") + l.Texto + " "
	}
	return r, nil
}

func linhas(pares ...string) string {
	s := ""
	for _, p := range pares {
		s += "2026-03-10T12:00:" + p[:2] + "Z " + p[2:] + "\n"
	}
	return s
}

func TestLer(t *testing.T) {
	if s, err := texto(Ler(strings.NewReader(linhas("01um dois", "02b")+"\n"+linhas("03c"))), 99); s != "01um dois 02b 03c " || err != nil {
		t.Errorf("Ler deu %q e %v", s, err)
	}
	s, err := texto(Ler(strings.NewReader(linhas("01a")+"\nontem b\n"+linhas("03c"))), 99)
	if s != "01a " || err == nil || !strings.Contains(err.Error(), "linha 3") {
		t.Errorf("com a linha 3 errada, Ler deu %q e %v", s, err)
	}
	if s, err := texto(Ler(io.MultiReader(strings.NewReader(linhas("01a")), iotest.ErrReader(errors.New("disco")))), 99); s != "01a " || err == nil || !strings.Contains(err.Error(), "disco") {
		t.Errorf("com um erro de leitura, Ler deu %q e %v", s, err)
	}
	vezes := 0
	for _, err := range Ler(strings.NewReader("x\ny\nz\n")) {
		if vezes++; err == nil {
			t.Errorf("uma linha errada foi entregue sem erro")
		}
	}
	if vezes != 1 {
		t.Errorf("com tres linhas erradas, foram %d voltas; o certo e parar na primeira", vezes)
	}
}

func fonte(pares ...string) iter.Seq2[Linha, error] { return Ler(strings.NewReader(linhas(pares...))) }

func TestIntercalar(t *testing.T) {
	for _, c := range []struct {
		fontes []iter.Seq2[Linha, error]
		maximo int
		certo  string
	}{
		{[]iter.Seq2[Linha, error]{fonte("01a", "04d", "05e"), fonte("02b", "03c", "09z")}, 99, "01a 02b 03c 04d 05e 09z "},
		{[]iter.Seq2[Linha, error]{fonte("02b"), fonte("01a", "02c"), fonte("02d")}, 99, "01a 02b 02c 02d "},
		{[]iter.Seq2[Linha, error]{fonte(), fonte("01a"), fonte()}, 99, "01a "},
		{nil, 99, ""},
		{[]iter.Seq2[Linha, error]{fonte("01a", "03c"), fonte("02b")}, 2, "01a 02b "},
	} {
		if s, err := texto(Intercalar(c.fontes...), c.maximo); s != c.certo || err != nil {
			t.Errorf("Intercalar deu %q e %v; o certo e %q", s, err, c.certo)
		}
	}
	s, err := texto(Intercalar(fonte("01a", "05e"), Ler(strings.NewReader(linhas("02b")+"ops\n"))), 99)
	if err == nil || !strings.HasPrefix("01a 02b ", s) {
		t.Errorf("com um erro na segunda fonte, Intercalar deu %q e %v", s, err)
	}
}

// infinito e um registro sem fim, que conta o que foi lido.
type infinito struct {
	n, lidos int
	resto    string
}

func (f *infinito) Read(b []byte) (int, error) {
	if f.resto == "" {
		f.n++
		f.resto = time.Unix(int64(f.n), 0).UTC().Format(time.RFC3339) + " x\n"
	}
	n := copy(b, f.resto)
	f.resto = f.resto[n:]
	f.lidos += n
	return n, nil
}

func TestAosPoucosEEncerra(t *testing.T) {
	antes := runtime.NumGoroutine()
	for range 20 {
		a, b := &infinito{}, &infinito{}
		if _, err := texto(Intercalar(Ler(a), Ler(b)), 100); err != nil {
			t.Fatal(err)
		}
		if a.lidos > 1<<20 {
			t.Fatalf("para 100 linhas, foram lidos %d bytes", a.lidos)
		}
	}
	time.Sleep(20 * time.Millisecond)
	if n := runtime.NumGoroutine(); n > antes+5 {
		t.Errorf("sobraram %d fontes sem encerrar", n-antes)
	}
	fechou := 0
	f := func(yield func(Linha, error) bool) {
		defer func() { fechou++ }()
		for i := 0; yield(Linha{Hora: time.Unix(int64(i), 0)}, nil); i++ {
		}
	}
	if s, _ := texto(Intercalar(f, f), 3); fechou != 2 {
		t.Errorf("o for parou (%s), mas %d de 2 fontes foram encerradas", fmt.Sprintf("%q", s), fechou)
	}
}

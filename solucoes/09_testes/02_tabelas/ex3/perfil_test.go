package perfil_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"perfil"
)

func criarArquivo(t *testing.T, conteudo string) string {
	t.Helper()
	arquivo := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(arquivo, []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
	return arquivo
}

func TestSalvarECarregar(t *testing.T) {
	arquivo := filepath.Join(t.TempDir(), "p.json")
	p := perfil.Perfil{Nome: "Ana", Tema: "escuro", Fotos: []string{"a.jpg", "b.jpg"}}
	if err := perfil.Salvar(arquivo, p); err != nil {
		t.Fatalf("Salvar: %v", err)
	}
	r, err := perfil.Carregar(arquivo)
	if err != nil || !reflect.DeepEqual(r, p) {
		t.Errorf("Carregar = %+v, %v; esperado %+v", r, err, p)
	}
}

func TestSalvarSemNome(t *testing.T) {
	arquivo := criarArquivo(t, "antigo")
	if err := perfil.Salvar(arquivo, perfil.Perfil{Tema: "x"}); !errors.Is(err, perfil.ErrSemNome) {
		t.Errorf("Salvar sem nome devolveu %v; esperado ErrSemNome", err)
	}
	if dados, _ := os.ReadFile(arquivo); string(dados) != "antigo" {
		t.Errorf("o arquivo mudou para %q", dados)
	}
}

func TestCarregarSemArquivo(t *testing.T) {
	p, err := perfil.Carregar(filepath.Join(t.TempDir(), "nada"))
	if err != nil || !reflect.DeepEqual(p, perfil.Padrao()) {
		t.Errorf("Carregar = %+v, %v; esperado o padrao e nil", p, err)
	}
}

func TestCarregarCorrompido(t *testing.T) {
	if _, err := perfil.Carregar(criarArquivo(t, "{")); err == nil {
		t.Error("um arquivo corrompido foi aceito")
	}
}

func TestCaminhoDaVariavel(t *testing.T) {
	t.Setenv("PERFIL_ARQUIVO", "/tmp/x.json")
	if c := perfil.Caminho(); c != "/tmp/x.json" {
		t.Errorf("Caminho() = %q; esperado o valor da variavel", c)
	}
}

func TestCaminhoPadrao(t *testing.T) {
	t.Setenv("PERFIL_ARQUIVO", "")
	if c := perfil.Caminho(); c != "perfil.json" {
		t.Errorf("Caminho() = %q; esperado \"perfil.json\"", c)
	}
}

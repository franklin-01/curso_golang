// Package publicar instala versoes de um programa, e sabe voltar atras.
package publicar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Publicador de um programa.
type Publicador struct {
	Pasta      string
	Reiniciar  func(ctx context.Context) error
	Pronto     func(ctx context.Context) error
	Tentativas int
	Espera     time.Duration
}

func nomeValido(versao string) bool {
	estranho := func(c rune) bool {
		return !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '.' || c == '-')
	}
	return versao != "" && versao[0] != '.' && !strings.ContainsFunc(versao, estranho)
}

func (p Publicador) pastaDe(versao string) string {
	return filepath.Join(p.Pasta, "versoes", versao)
}

// Atual devolve a versao que esta no ar, ou "".
func (p Publicador) Atual() (string, error) {
	alvo, err := os.Readlink(filepath.Join(p.Pasta, "atual"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return filepath.Base(alvo), err
}

// apontar troca o link de uma vez so. Com "", apaga o link.
func (p Publicador) apontar(versao string) error {
	link := filepath.Join(p.Pasta, "atual")
	if versao == "" {
		return os.Remove(link)
	}
	novo := link + ".novo"
	os.Remove(novo) // de uma tentativa interrompida
	if err := os.Symlink(filepath.Join("versoes", versao), novo); err != nil {
		return err
	}
	return os.Rename(novo, link)
}

func copiar(origem, destino string) (err error) {
	de, err := os.Open(origem)
	if err != nil {
		return err
	}
	defer de.Close()
	para, err := os.Create(destino)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, para.Close()) }()
	if _, err := io.Copy(para, de); err != nil {
		return err
	}
	return para.Chmod(0o755)
}

// instalar poe o executavel na pasta da versao, inteiro ou nada.
func (p Publicador) instalar(versao, executavel string) error {
	if _, err := os.Lstat(p.pastaDe(versao)); err == nil {
		return fmt.Errorf("a versao %s ja existe", versao)
	}
	parcial := p.pastaDe("." + versao + ".parcial")
	if err := os.RemoveAll(parcial); err != nil {
		return err
	}
	defer os.RemoveAll(parcial)
	if err := os.MkdirAll(parcial, 0o755); err != nil {
		return err
	}
	if err := copiar(executavel, filepath.Join(parcial, filepath.Base(executavel))); err != nil {
		return err
	}
	return os.Rename(parcial, p.pastaDe(versao))
}

// ativar reinicia e espera o programa ficar pronto.
func (p Publicador) ativar(ctx context.Context) error {
	if err := p.Reiniciar(ctx); err != nil {
		return fmt.Errorf("reiniciar: %w", err)
	}
	var err error
	for i := 0; i < p.Tentativas; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return errors.Join(ctx.Err(), err)
			case <-time.After(p.Espera):
			}
		}
		if err = p.Pronto(ctx); err == nil {
			return nil
		}
	}
	return fmt.Errorf("nao ficou pronto: %w", err)
}

// desfazer volta para a versao anterior, mesmo com o ctx cancelado.
func (p Publicador) desfazer(ctx context.Context, versao, anterior string) error {
	if err := p.apontar(anterior); err != nil {
		return err
	}
	var err error
	if anterior != "" {
		err = p.Reiniciar(context.WithoutCancel(ctx))
	}
	return errors.Join(err, os.RemoveAll(p.pastaDe(versao)))
}

func (p Publicador) anotar(anterior string) error {
	return os.WriteFile(filepath.Join(p.Pasta, "anterior"), []byte(anterior+"\n"), 0o644)
}

// Publicar instala e ativa uma versao. Se ela nao ficar pronta, volta.
func (p Publicador) Publicar(ctx context.Context, versao, executavel string) error {
	if !nomeValido(versao) {
		return fmt.Errorf("versao invalida: %q", versao)
	}
	anterior, err := p.Atual()
	if err != nil {
		return err
	}
	if err := p.instalar(versao, executavel); err != nil {
		return fmt.Errorf("instalar: %w", err)
	}
	if err = p.apontar(versao); err == nil {
		err = p.ativar(ctx)
	}
	if err != nil {
		if errVolta := p.desfazer(ctx, versao, anterior); errVolta != nil {
			return errors.Join(err, fmt.Errorf("voltar: %w", errVolta))
		}
		return err
	}
	return p.anotar(anterior)
}

// Voltar ativa a versao que estava no ar antes da atual.
func (p Publicador) Voltar(ctx context.Context) error {
	dados, err := os.ReadFile(filepath.Join(p.Pasta, "anterior"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	anterior := strings.TrimSpace(string(dados))
	if anterior == "" {
		return errors.New("nao ha uma versao anterior")
	}
	atual, err := p.Atual()
	if err != nil {
		return err
	}
	if err := p.apontar(anterior); err != nil {
		return err
	}
	if err := p.ativar(ctx); err != nil {
		return errors.Join(err, p.anotar(atual))
	}
	return p.anotar(atual)
}

package main

import (
	"testing"
	"time"
)

func TestPorta(t *testing.T) {
	p := NovaPorta(2)
	p.Sair()
	if !p.Tentar() || !p.Tentar() || p.Tentar() {
		t.Fatalf("com 2 lugares, so as duas primeiras tentativas dao certo")
	}
	inicio := time.Now()
	if p.Esperar(80 * time.Millisecond) {
		t.Errorf("Esperar conseguiu entrar com a sala cheia")
	}
	if d := time.Since(inicio); d < 70*time.Millisecond || d > 500*time.Millisecond {
		t.Errorf("Esperar(80ms) levou %v", d)
	}
	p.Sair()
	if !p.Esperar(time.Second) {
		t.Errorf("depois de uma saida, ha lugar")
	}
	go func() { time.Sleep(50 * time.Millisecond); p.Sair() }()
	if !p.Esperar(2 * time.Second) {
		t.Errorf("Esperar nao percebeu a saida")
	}
}

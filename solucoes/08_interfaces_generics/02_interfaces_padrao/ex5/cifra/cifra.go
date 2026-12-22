// Package cifra implementa a cifra de Cesar sobre leitores e escritores.
package cifra

import (
	"io"
	"slices"
)

func normalizar(passo int) byte {
	return byte((passo%26 + 26) % 26)
}

func trocar(p []byte, passo byte) {
	for i, b := range p {
		switch {
		case b >= 'a' && b <= 'z':
			p[i] = 'a' + (b-'a'+passo)%26
		case b >= 'A' && b <= 'Z':
			p[i] = 'A' + (b-'A'+passo)%26
		}
	}
}

type leitor struct {
	origem io.Reader
	passo  byte
}

// NovoLeitor devolve um leitor que cifra o que le da origem.
func NovoLeitor(origem io.Reader, passo int) io.Reader {
	return &leitor{origem: origem, passo: normalizar(passo)}
}

func (l *leitor) Read(p []byte) (int, error) {
	n, err := l.origem.Read(p)
	trocar(p[:n], l.passo)
	return n, err
}

type escritor struct {
	destino io.Writer
	passo   byte
}

// NovoEscritor devolve um escritor que cifra antes de escrever.
func NovoEscritor(destino io.Writer, passo int) io.Writer {
	return &escritor{destino: destino, passo: normalizar(passo)}
}

func (e *escritor) Write(p []byte) (int, error) {
	copia := slices.Clone(p)
	trocar(copia, e.passo)
	return e.destino.Write(copia)
}

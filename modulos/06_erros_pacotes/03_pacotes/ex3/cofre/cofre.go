// Package cofre guarda itens protegidos por senha.
package cofre

// Cofre guarda itens.
type Cofre struct {
	Senha  string
	Aberto bool
	Itens  []string
}

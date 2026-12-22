package banco

import (
	"context"
	"errors"

	"exemplo.com/financas/copia"
)

// Conferir diz se o banco responde.
func (b *Banco) Conferir(ctx context.Context) error {
	var n int
	return b.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM contas").Scan(&n)
}

// LimparSessoes apaga as sessoes vencidas.
func (b *Banco) LimparSessoes(ctx context.Context) error {
	_, err := b.db.ExecContext(ctx, "DELETE FROM sessoes WHERE usada <= ?", b.agora().Add(-validade).Unix())
	return err
}

// Copiar faz uma copia do banco na pasta, e deixa so as manter mais
// novas. Com 0, nao apaga nenhuma.
func (b *Banco) Copiar(ctx context.Context, pasta string, manter int) (string, error) {
	arquivo, err := copia.Fazer(ctx, b.db, pasta, b.agora())
	if err != nil || manter == 0 {
		return arquivo, err
	}
	_, err = copia.Limpar(pasta, manter)
	return arquivo, errors.Join(err)
}

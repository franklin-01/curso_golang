compila
base=$'livro;Dom Casmurro;Machado de Assis\nlivro;Vidas Secas;Graciliano Ramos\nleitor;Ana'
caso "exemplo do enunciado" "$base"$'\nemprestar;Dom Casmurro;Ana\nemprestar;Dom Casmurro;Ana\nemprestar;Iracema;Ana\nemprestar;Vidas Secas;Rui\nrelatorio' "Dom Casmurro emprestado para Ana
Erro: Dom Casmurro ja esta com Ana
Erro: livro nao encontrado
Erro: leitor nao encontrado
Dom Casmurro (Machado de Assis) - com Ana
Vidas Secas (Graciliano Ramos) - disponivel
Ana: 1 livro(s)"
caso "limite, devolucao e repetidos" "$base"$'\nlivro;Iracema;Jose de Alencar\nleitor;Rui\nleitor;Ana\nemprestar;Iracema;Ana\nemprestar;Vidas Secas;Ana\nemprestar;Dom Casmurro;Ana\ndevolver;Iracema\ndevolver;Iracema\ndevolver;Nada\nemprestar;Iracema;Rui\nrelatorio' "Erro: ja cadastrado
Iracema emprestado para Ana
Vidas Secas emprestado para Ana
Erro: Ana ja tem 2 livros
Iracema devolvido
Erro: Iracema nao esta emprestado
Erro: livro nao encontrado
Iracema emprestado para Rui
Dom Casmurro (Machado de Assis) - disponivel
Vidas Secas (Graciliano Ramos) - com Ana
Iracema (Jose de Alencar) - com Rui
Ana: 1 livro(s)
Rui: 1 livro(s)"
for tipo in Livro Leitor Biblioteca; do exige "^type $tipo struct" "ha uma struct $tipo"; done
exige '\*Leitor' "usa ponteiro para Leitor"

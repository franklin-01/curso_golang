compila
exata "+--- BIBLIOTECA GO ---+
Titulo:	Vidas Secas
Autor:	Graciliano Ramos
Paginas:	176
Nota:	4.7
Emprestado:	false

Codigo: Vidas Secas-176
Letras no titulo: 11
Estrelas: 4
Emprestado: true"
exige '(^|[[:space:]])const[[:space:]]' "usa uma constante"
exige 'len\(' "as letras sao contadas com len"
exige '(^|[^a-z])int\(' "as estrelas sao calculadas com int"
verifica "o titulo aparece so uma vez no codigo" \
    test "$(codigo | grep -o 'Vidas Secas' | wc -l)" -eq 1
verifica "o codigo tem comentarios" grep -Eq '^[[:space:]]*//' main.go
formatado

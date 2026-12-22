banco biblioteca.sql
consulta "os livros que ficaram" $'Dom Casmurro|Machado de Assis|1899|256|1\nLivro dos Dias|Autor Desconhecido||100|0\nVidas Secas|Graciliano Ramos|1938|176|1' \
    "SELECT titulo, autor, ano, paginas, lido FROM livros ORDER BY titulo;"
arquivo_contem biblioteca.sql "copo d''agua" "o copo d'agua foi incluido (e depois apagado)"
campos="INSERT INTO livros (titulo, autor, ano, paginas, lido) VALUES"
recusa "recusa um livro sem titulo" "$campos (NULL, 'a', 1, 1, 0);"
recusa "recusa um livro sem autor" "$campos ('t', NULL, 1, 1, 0);"
recusa "recusa o ano 0" "$campos ('t', 'a', 0, 1, 0);"
recusa "recusa 0 paginas" "$campos ('t', 'a', 1, 0, 0);"
recusa "recusa um livro sem paginas" "$campos ('t', 'a', 1, NULL, 0);"
recusa "recusa lido = 2" "$campos ('t', 'a', 1, 1, 2);"
recusa "recusa o mesmo titulo do mesmo autor" "$campos ('Vidas Secas', 'Graciliano Ramos', 1, 1, 0);"
consulta "aceita o mesmo titulo de outro autor, e lido comeca em 0" "0" \
    "INSERT INTO livros (titulo, autor, paginas) VALUES ('Vidas Secas', 'Outro', 5); SELECT lido FROM livros WHERE autor = 'Outro';"

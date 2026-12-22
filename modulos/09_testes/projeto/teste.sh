l=lista/lista.go a=lista/arquivo.go
for t in lista arquivo; do
    arquivo_contem lista/${t}_test.go '^package lista_test' "lista/${t}_test.go fica no pacote lista_test"
done
codigo_certo
testes_do_aluno 20
cobertura 85 ./lista
vet
verifica "defeitos.txt descreve os 5 defeitos" test "$(grep -c '[^[:space:]]' defeitos.txt 2>/dev/null || echo 0)" -ge 5
echo "  Os seus testes, com cada defeito:"
com_ref() { # copia os dois arquivos certos antes de testar os defeitos
    area_ref=$(mktemp -d -p "$TMP")
    cp -r ./. "$area_ref/" && cp .referencia/lista/lista.go .referencia/lista/arquivo.go "$area_ref/lista/"
    cd "$area_ref" || exit 1
}
com_ref
referencia $l
mutante "uma tarefa so com espacos e aceita" $l 's/if texto == ""/if len(texto) == 0/; s/^\ttexto = strings\.TrimSpace\(texto\)$//'
mutante "a prioridade segue a ordem alfabetica" $l 's/peso\(a\.Prioridade\) ?- ?peso\(b\.Prioridade\)/strings.Compare(a.Prioridade, b.Prioridade)/'
mutante "Tarefas(true) devolve a propria lista" $l 's/resultado := \[\]Tarefa\{\}/resultado := []Tarefa{}; if todas \&\& len(l.tarefas) > 0 { return l.tarefas }/'
mutante "um ID removido e reaproveitado depois de carregar" $a 's/proximo: max\(d\.Proximo, 1\)/proximo: len(d.Tarefas) + 1/'
mutante "atrasada no proprio dia do vencimento" $l 's/data\.AddDate\(0, 0, 1\)\.After\(hoje\)/data.After(hoje)/'
mutante "nunca fica atrasada" $l 's/err == nil \&\& !data/err != nil \&\& !data/'
mutante "uma tarefa concluida fica atrasada" $l 's/t\.Feita \|\| t\.Vence == ""/t.Vence == ""/'
mutante "as concluidas vem primeiro" $l 's/^\t\t\t\treturn 1$/\t\t\t\treturn -2/; s/^\t\t\treturn -1$/\t\t\treturn 2/'
mutante "as concluidas aparecem entre as pendentes" $l 's/todas \|\| !t\.Feita/true || todas/'
mutante "aceita qualquer prioridade" $l 's/peso\(prioridade\) == -1/false/'
mutante "aceita qualquer data" $l 's/; err != nil \{$/; err == nil \&\& false {/'
mutante "concluir duas vezes nao e um erro" $l 's/if l\.tarefas\[i\]\.Feita/if false/'
mutante "Remover apaga a tarefa errada" $l 's/slices\.Delete\(l\.tarefas, i, i\+1\)/slices.Delete(l.tarefas, 0*i, 1)/'
mutante "Salvar perde a data" $l 's/`json:"vence,omitempty"`/`json:"-"`/'
mutante "Salvar deixa o arquivo temporario" $a 's/return os\.Rename\(temporario, arquivo\)/return os.WriteFile(arquivo, conteudo, 0o600)/'
mutante "um arquivo corrompido vira uma lista vazia" $a 's/return nil, fmt\.Errorf\(.*/_ = fmt.Sprint(); return \&Lista{proximo: 1}, nil/'

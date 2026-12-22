CORRIDA=1
f=lote.go
codigo_certo
testes_do_aluno 4
referencia $f
mutante "perde o que sobrou no fim" $f 's/^\t\t\t\t\tentregar\(\)$/\t\t\t\t\t_ = entregar/'
mutante "o tempo e ignorado" $f 's/prazo = time\.After\(espera\)/prazo = time.After(999 * time.Hour)/'
mutante "itens novos recomecam a contagem" $f 's/if len\(lote\) == 1 \{/if len(lote) >= 1 {/'
mutante "o lote sai com um item a mais" $f 's/len\(lote\) >= maximo/len(lote) > maximo/'
mutante "a saida nao e fechada" $f 's/defer close\(saida\)/_ = 0/'

CORRIDA=1
f=tranca.go
codigo_certo
testes_do_aluno 8
vet
cobertura 90
referencia $f
mutante "tranca so na sexta falha" $f 's/falhasDoPar += 5/falhasDoPar = 6/'
mutante "a espera nao dobra" $f 's/espera \*= 2/espera *= 1/'
mutante "a espera passa de uma hora" $f 's/return min\(espera, esperaMaxima\)/return espera/; s/&& espera < esperaMaxima//'
mutante "acertar nao zera" $f 's/delete\(t\.pares, chave\) \/\/ zera/_ = chave/'
mutante "tranca a conta para todos os ips" $f 's/par\{strings\.ToLower\(strings\.TrimSpace\(nome\)\), ip\}/par{strings.ToLower(strings.TrimSpace(nome)), ip[:0]}/'
mutante "nao conta as falhas do ip" $f 's/j\.quantas >= falhasDoIP/false/'
mutante "a janela do ip nunca acaba" $f 's/agora\.Sub\(j\.inicio\) >= janelaDoIP/false/'
mutante "a memoria cresce sem limite" $f 's/len\(m\) > maximo/len(m) > 1000*maximo/'

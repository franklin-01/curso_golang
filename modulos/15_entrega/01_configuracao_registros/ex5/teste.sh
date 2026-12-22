f=config.go
codigo_certo
testes_do_aluno 10
vet
cobertura 85
referencia $f
mutante "o ambiente vence a opcao" $f 's/^\tdasOpcoes\(fs, valores\)$/\tdefer dasOpcoes(fs, valores)/'
mutante "o arquivo e ignorado" $f 's/if caminho != "" \{/if caminho == "nunca" {/'
mutante "a chave aparece no fmt" $f 's/String\(\) string  +\{ return oculto \}/String() string { return string(s) }/'
mutante "a chave aparece no JSON" $f 's/return \[\]byte\(oculto\), nil/return []byte(s), nil/'
mutante "a chave curta e aceita" $f 's/len\(chave\) < chaveMinima/len(chave) < 1/'
mutante "a porta 0 e aceita" $f 's/porta < 1/porta < 0/'
mutante "as duas chaves juntas sao aceitas" $f 's/direta != "" && caminho != ""/false/'
mutante "a variavel vazia conta" $f 's/if v, _ := buscar\(nome\); v != "" \{/if v, ok := buscar(nome); ok {/'

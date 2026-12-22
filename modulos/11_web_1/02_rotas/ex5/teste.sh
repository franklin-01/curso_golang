CORRIDA=1
f=chaves.go
codigo_certo
testes_do_aluno 8
referencia $f
mutante "criar responde 204" $f 's/^\t\tw\.WriteHeader\(http\.StatusCreated\)/\t\tw.WriteHeader(http.StatusNoContent)/'
mutante "a lista sai sem ordem" $f 's/slices\.Sort\(lista\)/slices.Sort(lista); slices.Reverse(lista)/'
mutante "ignora o prefixo" $f 's/strings\.HasPrefix\(chave, prefixo\)/strings.HasPrefix(chave, prefixo[:0])/'
mutante "ignora o If-Match" $f 's/m != "" \&\& /m == "?" \&\& /'
mutante "If-Match vale para uma chave que nao existe" $f 's/\(!i\.existe \|\| m != etag\(i\.versao\)\)/(i.existe \&\& m != etag(i.versao))/'
mutante "ignora o If-None-Match" $f 's/r\.Header\.Get\("If-None-Match"\) == /"?" == /'
mutante "a versao nao aumenta" $f 's/i\.versao\+\+/i.versao = 1/'
mutante "apagar perde a versao" $f 's/^\ti\.existe, i\.texto = false, ""/\t*i = item{}/'
mutante "aceita textos grandes" $f 's/limite = 1000/limite = 100000/'
mutante "a chave apagada continua na lista" $f 's/if i\.existe \&\& strings/if (i.existe || true) \&\& strings/'

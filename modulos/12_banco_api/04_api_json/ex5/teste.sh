CORRIDA=1
f=trabalhos.go
codigo_certo
testes_do_aluno 8
proibe 'time\.Sleep\((time\.Second|[0-9]{3,} ?\*)' "os testes nao dormem" trabalhos_test.go
referencia $f
mutante "POST responde 201" $f 's/http\.StatusAccepted/http.StatusCreated/'
mutante "a fila cheia nao tem Retry-After" $f 's/^\t\tw\.Header\(\)\.Set\("Retry-After", "1"\)//'
mutante "o trabalho cancelado e executado" $f 's/^\tif t\.Estado != esperando \{/\tif false {/'
mutante "cancelar nao cancela o contexto" $f 's/^\tt\.cancelar\(\)$/\t_ = t.cancelar/'
mutante "o cancelado vira pronto" $f 's/^\tif t\.Estado != executando \{/\tif false {/'
mutante "cancela um que ja acabou" $f 's/if t\.Estado != esperando \&\& t\.Estado != executando/if false/'
mutante "o erro nao aparece" $f 's/t\.Erro = err\.Error\(\)/t.Erro = ""/'
mutante "aceita texto vazio" $f 's/if dados\.Texto == ""/if false/'
mutante "aceita trabalhos depois de Encerrar" $f 's/^\tif s\.fechado \{/\tif false {/'

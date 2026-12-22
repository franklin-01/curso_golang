f=publicar.go
codigo_certo
testes_do_aluno 8
vet
cobertura 75
referencia $f
mutante "nao volta quando falha" $f 's/if errVolta := p\.desfazer\(ctx, versao, anterior\); errVolta != nil/if errVolta := error(nil); errVolta != nil/'
mutante "so tenta Pronto uma vez" $f 's/i < p\.Tentativas/i < 1/'
mutante "nao chama Reiniciar" $f 's/if err := p\.Reiniciar\(ctx\); err != nil/if err := ctx.Err(); err != nil/'
mutante "o executavel nao pode ser executado" $f 's/0o755\)$/0o644)/'
mutante "aceita qualquer nome de versao" $f 's/!nomeValido\(versao\)/versao == ""/'
mutante "Voltar nao anota de onde saiu" $f 's/^\treturn p\.anotar\(atual\)$/\treturn nil/'
mutante "a pasta da versao que falhou fica" $f 's/os\.RemoveAll\(p\.pastaDe\(versao\)\)/error(nil)/'

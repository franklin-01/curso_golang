compila
log=$(cat servidor.log)
pasta_limpa
caso "sem o arquivo de log" "" "Erro: open servidor.log: no such file or directory"
verifica "sem log, nao cria o relatorio" nao_existe relatorio.txt
confere() {
    executa "" || return
    verifica "$1: a tela mostra so o aviso" test "$SAIDA" = "Relatorio gravado em relatorio.txt"
    SAIDA=$(limpa 2>/dev/null <relatorio.txt)
    if [[ $SAIDA == "$2" ]]; then ok "$1: relatorio certo"; else
        falha "$1: relatorio diferente"
        mostra_diferenca "$2"
    fi
}
echo "$log" >servidor.log
confere "log do exercicio" "RELATORIO DO LOG
Linhas: 9
Ignoradas: 1

Por nivel:
  AVISO 2
  ERRO  3
  INFO  3

Erros por origem:
  banco 2
  disco 1

Ultimo erro: 2026-03-01 11:40:00 disco: sem espaco"
printf '%s\n' "d h INFO a: b" "lixo" "d h DEBUG a: b" "d h INFO sem dois pontos" >servidor.log
confere "log sem erros" "RELATORIO DO LOG
Linhas: 4
Ignoradas: 3

Por nivel:
  INFO  1

Erros por origem:
  nenhum"

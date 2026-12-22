compila
testa_go
caso "desconto e taxa" $'200\ndesconto 10\ntaxa 15\nfim' "Preco final: 195.00
Obrigado!"
caso "outra ordem" $'200\ntaxa 15\ndesconto 10\nfim' "Preco final: 193.50
Obrigado!"
caso "sem regras" $'50\nfim' "Preco final: 50.00
Obrigado!"
caso "regra desconhecida" $'50\nbrinde 1\ntaxa 1\nfim' "Regra ignorada
Preco final: 51.00
Obrigado!"
caso "preco invalido" "0" "Preco invalido
Obrigado!"
exige 'defer ' "usa defer"
verifica "Obrigado aparece uma vez so no codigo" test "$(codigo | grep -c 'Obrigado')" -eq 1

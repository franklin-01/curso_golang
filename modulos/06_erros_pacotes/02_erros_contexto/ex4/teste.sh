compila
testa_go
caso "todas as situacoes" $'guardar parafuso 10\nretirar parafuso 5\nretirar parafuso 8\nretirar prego 1\nretirar parafuso 1' "Retirado: 5 parafuso
Compre 3 parafuso
Cadastre o item prego
Compre 1 parafuso
Tipos de item: 1"
exige 'errors\.As\(' "usa errors.As"
exige 'errors\.Is\(' "usa errors.Is"

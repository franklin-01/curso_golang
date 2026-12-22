compila
exata "Ana tem 20 anos"
exige '(nome[^"]*:?= *"Ana")' "a variavel nome foi criada"
exige '(idade[^"]*:?= *20)' "a variavel idade foi criada"
exige 'Println\(nome,' "o programa mostra as variaveis"

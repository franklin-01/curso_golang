compila
caso "exemplo do enunciado" $'42\n50\n150\n40\n42\nn' "O numero e menor
Palpite invalido
O numero e maior
Acertou em 3 tentativas
Partidas: 1
Vitorias: 1"
caso "derrota" $'10\n1\n2\n3\n4\n5\n6\n7\nn' "O numero e maior
Voce perdeu! Era 10
Partidas: 1
Vitorias: 0"
caso "acerto na setima tentativa" $'10\n1\n2\n3\n4\n5\n6\n10\nn' "Acertou em 7 tentativas
Partidas: 1
Vitorias: 1"
caso "duas partidas" $'5\n5\ns\n9\n1\n1\n1\n1\n1\n1\n1\nn' "Acertou em 1 tentativas
Voce perdeu! Era 9
Partidas: 2
Vitorias: 1"
caso "palpites invalidos nao gastam tentativas" $'5\n0\n101\n-3\n0\n0\n0\n0\n0\n5\nn' "Palpite invalido
Acertou em 1 tentativas"
exige 'rand\.' "o programa sabe sortear"
formatado
verifica "o programa adivinha foi compilado" test -x adivinha
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem leia.txt '\./adivinha' "leia.txt explica como executar"

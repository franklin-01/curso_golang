compila
testa_go
caso "exemplo do enunciado" $'escrever bom dia\nescrever , mundo\nmostrar\ndesfazer\nmostrar\ndesfazer\ndesfazer' "[bom dia, mundo]
[bom dia]
Nada para desfazer"
caso "desfazer tudo e recomecar" $'escrever a\ndesfazer\nescrever b\nmostrar' "[b]"

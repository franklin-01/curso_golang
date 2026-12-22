compila
exata "Soma: 22
Subtracao: 12
Multiplicacao: 85
Divisao inteira: 3
Resto: 2
a maior que b: true
a igual a b: false"
exige '(a *\+ *b|b *\+ *a)' "a soma e calculada"
exige 'a *- *b' "a subtracao e calculada"
exige '(a *\* *b|b *\* *a)' "a multiplicacao e calculada"
exige 'a */ *b' "a divisao e calculada"
exige 'a *% *b' "o resto e calculado"
exige '(a *> *b|b *< *a)' "o programa compara se a e maior"
exige '(a *== *b|b *== *a)' "o programa compara se sao iguais"

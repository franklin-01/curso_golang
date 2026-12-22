compila
exata "Antes
Copo 1: suco
Copo 2: agua

Depois
Copo 1: agua
Copo 2: suco"
verifica "suco e agua aparecem so uma vez no codigo" \
    test "$(codigo | grep -Eo 'suco|agua' | wc -l)" -eq 2
verifica "o codigo tem um comentario" grep -Eq '//' main.go

for campo in Data Estudei Duvidas; do
    arquivo_contem diario/modelos/dia.txt "^$campo:[[:space:]]*\$" "o modelo tem a linha $campo: vazia"
    for dia in dia1 dia2; do
        arquivo_contem "diario/semana1/$dia.txt" "^$campo: *[^ ]" "$dia.txt tem a linha $campo preenchida"
    done
done
arquivo_contem indice.txt '^dia1\.txt' "indice.txt tem dia1.txt"
arquivo_contem indice.txt '^dia2\.txt' "indice.txt tem dia2.txt"

compila
caso "10 km, 25 C, 70 kg" $'10\n25\n70' "CONVERSOR DE MEDIDAS
Distancia: 10.00 km = 6.21 mi
Temperatura: 25.0 C = 77.0 F
Peso: 70.00 kg = 154.32 lb
Viagem longa: false
Clima agradavel: true"
caso "301 km, -40 C, 5 kg" $'301\n-40\n5' "CONVERSOR DE MEDIDAS
Distancia: 301.00 km = 187.03 mi
Temperatura: -40.0 C = -40.0 F
Peso: 5.00 kg = 11.02 lb
Viagem longa: true
Clima agradavel: false"
caso "limites: 300 km e 18 C" $'300\n18\n1.5' "Distancia: 300.00 km = 186.41 mi
Temperatura: 18.0 C = 64.4 F
Peso: 1.50 kg = 3.31 lb
Viagem longa: false
Clima agradavel: true"
caso "limite de 28 C" $'1.5\n28\n1' "Distancia: 1.50 km = 0.93 mi
Temperatura: 28.0 C = 82.4 F
Peso: 1.00 kg = 2.20 lb
Viagem longa: false
Clima agradavel: true"
exige '(^|[[:space:]])const([[:space:]]|\()' "os fatores sao constantes"
for parte in entrada processamento 'sa(i|í)da'; do
    verifica "ha um comentario para a parte: ${parte/(i|í)/i}" grep -Eiq "//.*$parte" main.go
done
formatado
verifica "o programa conversor foi compilado" test -x conversor
arquivo_contem leia.txt 'go build' "leia.txt explica como compilar"
arquivo_contem leia.txt '\./conversor' "leia.txt explica como executar"

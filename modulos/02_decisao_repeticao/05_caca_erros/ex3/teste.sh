arquivo_contem avisos.txt 'Printf format %' "avisos.txt tem os avisos do go vet"
compila
caso "Ana, 3 faltas, media 7.5" "Ana 3 7.5" "Aluno: Ana
Faltas: 3
Media: 7.5
Presenca: 85%"
caso "Rui, 0 faltas, media 10" "Rui 0 10" "Aluno: Rui
Faltas: 0
Media: 10.0
Presenca: 100%"
vet

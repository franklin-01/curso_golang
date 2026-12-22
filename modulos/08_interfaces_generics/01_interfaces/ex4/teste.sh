compila
testa_go ./...
espera "de tarde" "Boa tarde, Ana!" -hora 14:30 Ana
espera "de madrugada" "Boa noite, Rui!" -hora 03:00 Rui
roda Ana
verifica "sem -hora, usa a hora atual" grep -Eq '^(Bom dia|Boa tarde|Boa noite), Ana!$' <<<"$SAIDA"
espera_erro "sem o nome" 2 '^Uso: portaria \[-hora HH:MM\] NOME$'
espera_erro "hora invalida" 2 '^Erro: hora invalida: "25:00"$' -hora 25:00 Ana
verifica "o pacote saudacao nao usa time.Now" bash -c '! grep -q "time\.Now" saudacao/saudacao.go'

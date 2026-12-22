CORRIDA=1
compila
porta_livre
sobe -porta "$PORTA"
verifica "avisa onde esta servindo" grep -q "^Servindo 3 frase(s) em http://localhost:$PORTA$" "$TMP/servidor.txt"
i=0
for f in "Devagar se vai ao longe." "Quem testa, dorme tranquilo." "Erros sao valores." "Devagar se vai ao longe."; do
    pede GET /frase
    i=$((i + 1))
    resposta "frase $i" 200 "$f"
done
pede GET /total
resposta "/total" 200 3
espera_erro "a porta esta ocupada" 1 '^Erro: listen tcp' -porta "$PORTA"
espera_erro "o arquivo nao existe" 1 '^Erro: open x.txt' -arquivo x.txt
printf '\n\n' >"$TMP/vazio.txt"
espera_erro "o arquivo nao tem frases" 1 '^Erro: .*vazio.txt nao tem frases$' -arquivo "$TMP/vazio.txt"

compila
testa_go
porta_livre
sobe -porta "$PORTA"
pede GET /
resposta "a pasta posts" 200 '<a href="/posts/go-na-web">Go na web</a>' '<a href="/posts/ola">Ola, mundo</a>'
mkdir "$TMP/ruim" && echo x >"$TMP/ruim/2026-13-01-a.txt"
espera_erro "um texto com a data errada" 1 '^Erro: .*2026-13-01-a.txt' -pasta "$TMP/ruim"

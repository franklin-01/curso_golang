compila
proibe 'FileServer|ServeFile|ServeContent|ReadAll|ReadFile' "nao usa as funcoes prontas nem carrega tudo na memoria"
cp -r site "$TMP/site"
echo privado >"$TMP/segredo.txt"
ln -s "$TMP/segredo.txt" "$TMP/site/fuga.txt"
mkdir "$TMP/site/.git"
echo privado >"$TMP/site/.git/config"
rm -f "$TMP/site/fuga-lista"
porta_livre
sobe -porta "$PORTA" -pasta "$TMP/site"
pede GET /docs/
resposta "lista de uma pasta" 200
verifica "so os nomes, em ordem" test "$SAIDA" = $'a.txt\nb.xyzw'
pede GET /
verifica "as pastas terminam com barra" grep -qx 'docs/' <<<"$SAIDA"
verifica "os ocultos nao aparecem" test "$(grep -c '^\.' <<<"$SAIDA")" -eq 0
pede GET /docs
resposta "/docs redireciona" 301
verifica "para /docs/" grep -Eiq '^location: /docs/' "$TMP/cabecalhos"
pede GET /nota.txt
resposta "um arquivo" 200 "Uma nota."
verifica "o tipo de .txt" grep -Eiq '^content-type: text/plain' "$TMP/cabecalhos"
pede GET /pagina.html
verifica "o tipo de .html" grep -Eiq '^content-type: text/html' "$TMP/cabecalhos"
pede GET /docs/b.xyzw
verifica "uma extensao desconhecida" grep -Eiq '^content-type: application/octet-stream' "$TMP/cabecalhos"
for c in /nada /docs/nada /.oculto /.git/config /.git/ /fuga.txt; do
    pede GET "$c"
    resposta "$c nao existe" 404
done
for c in /../segredo.txt /docs/../../segredo.txt /..%2fsegredo.txt /docs/..%2f..%2fsegredo.txt; do
    pede GET "$c"
    verifica "$c nao escapa da pasta" test "$STATUS" != 200 -a "$SAIDA" != privado
done
pede POST /nota.txt
resposta "POST nao e aceito" 405
verifica "o cabecalho Allow" grep -Eiq '^allow: GET, HEAD' "$TMP/cabecalhos"
pede HEAD /nota.txt
resposta "HEAD e aceito" 200
espera_erro "a pasta nao existe" 1 '^Erro: .*nada' -pasta nada

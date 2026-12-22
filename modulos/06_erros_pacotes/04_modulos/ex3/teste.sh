arquivo_contem app/go.mod '^module exemplo\.com/app$' "o modulo se chama exemplo.com/app"
arquivo_contem app/go.mod 'exemplo\.com/texto.*=> *\.\./texto' "o go.mod do app tem o replace"
if [[ -d app ]]; then cd app || exit 1; fi
compila
exata "+-------------+
| Ola, Gopher |
+-------------+"
exige 'texto\.Moldura\(' "o app usa texto.Moldura"

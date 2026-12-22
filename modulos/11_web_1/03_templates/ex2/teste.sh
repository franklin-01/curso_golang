compila
testa_go
exige 'html/template' "usa html/template"
exige 'bytes\.Buffer|strings\.Builder' "monta a pagina em um buffer antes de mandar"
proibe 'template\.(HTML|URL|JS)\(' "nao desliga a protecao"
verifica "a pagina usa go:embed" grep -Eq '^//go:embed' main.go

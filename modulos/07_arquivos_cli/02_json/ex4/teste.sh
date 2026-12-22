compila
csv=$(cat vendas.csv)
pasta_limpa
echo "$csv" >vendas.csv
exata "Vendedores: 2"
verifica "vendas.json esta certo" test "$(cat vendas.json)" = '[
  {
    "vendedor": "Ana",
    "total": 350,
    "itens": [
      {
        "produto": "mesa",
        "valor": 300
      },
      {
        "produto": "lampada",
        "valor": 50
      }
    ]
  },
  {
    "vendedor": "Rui",
    "total": 200,
    "itens": [
      {
        "produto": "cadeira",
        "valor": 120
      },
      {
        "produto": "estante",
        "valor": 80
      }
    ]
  }
]'
mkdir -p outra && cd outra || exit 1
printf 'v;p;x\nAna;a;1\nAna;b;abc\n' >vendas.csv
caso "valor invalido" "" 'Erro: linha 3: valor invalido: "abc"'
printf 'v;p;x\nAna;a\n' >vendas.csv
caso "formato invalido" "" "Erro: linha 2: formato invalido"
verifica "com erro, nao grava o JSON" nao_existe vendas.json

compila
exige 'type [A-Z][A-Za-z]* interface' "ha uma interface"
exige 'map\[string\][A-Z]' "os formatos ficam em um map"
espera "texto e o padrao" "Dom Casmurro (1899) - Machado de Assis
Vidas Secas (1938) - Graciliano Ramos"
espera "csv" "titulo;autor;ano
Dom Casmurro;Machado de Assis;1899
Vidas Secas;Graciliano Ramos;1938" -formato csv
espera "html" "<ul>
  <li>Dom Casmurro, 1899</li>
  <li>Vidas Secas, 1938</li>
</ul>" -formato html
espera_erro "formato desconhecido" 2 '^Erro: formato desconhecido: "pdf" \(use csv, html, texto\)$' -formato pdf
espera_erro "arquivo que nao existe" 1 '^Erro: open nada' -arquivo nada
echo '[{"titulo":"A < B & C","autor":"x","ano":1}]' >"$TMP/l.json"
espera "o html e protegido" "<ul>
  <li>A &lt; B &amp; C, 1</li>
</ul>" -arquivo "$TMP/l.json" -formato html

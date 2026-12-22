compila
espera "de janeiro a marco" "59 dia(s)" 2026-01-01 2026-03-01
espera "ano bissexto" "2 dia(s)" 2028-02-28 2028-03-01
espera "a segunda vem antes" "-1 dia(s)" 2026-01-01 2025-12-31
espera "no mesmo dia" "0 dia(s)" 2026-05-05 2026-05-05
espera_erro "data impossivel" 1 '^Erro: parsing time "2026-02-30"' 2026-02-30 2026-03-01
espera_erro "segunda data em outro formato" 1 '^Erro: parsing time "01/03/2026"' 2026-02-20 01/03/2026

CORRIDA=1
f=show.go
codigo_certo
testes_do_aluno 6
proibe 'time\.Sleep' "os testes nao usam time.Sleep" show_test.go
referencia $f
mutante "aceita um assento que nao existe" $f 's/numero > len\(s\.assentos\)/numero > len(s.assentos)+1/; s/\*assento, error\) \{/*assento, error) { if numero == len(s.assentos)+1 { return \&assento{}, nil }/'
mutante "a reserva nunca vence" $f 's/!agora\.Before\(a\.vence\)/false/'
mutante "vence so depois do prazo exato" $f 's/!agora\.Before\(a\.vence\)/agora.After(a.vence)/'
mutante "um assento vendido volta a ficar livre" $f 's/return !a\.vendido \&\& /return /'
mutante "segurar de novo nao renova o prazo" $f 's/^\ta\.vence = agora\.Add\(s\.prazo\)$/\tif a.vence.Before(agora) || a.vence.Equal(agora) { a.vence = agora.Add(s.prazo) }/'
mutante "qualquer um pode pagar" $f 's/a\.cliente != cliente \|\| //'
mutante "outro cliente pega um assento seguro" $f 's/ \&\& a\.cliente != cliente \{/ \&\& a.cliente == "?" {/'
mutante "Vendidos nao conta" $f 's/s\.vendidos\+\+/s.vendidos += 0/'

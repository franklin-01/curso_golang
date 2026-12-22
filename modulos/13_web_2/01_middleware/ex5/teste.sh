CORRIDA=1
f=cache.go
codigo_certo
testes_do_aluno 8
vet
cobertura 85
referencia $f
mutante "a copia nunca vence" $f 's/c\.agora\(\)\.Sub\(p\.hora\) >= c\.prazo/false/'
mutante "usa copias para quem tem cookie" $f 's/r\.Header\.Get\("Cookie"\) != ""/false/'
mutante "guarda respostas com erro" $f 's/g\.status != http\.StatusOK/false/'
mutante "guarda respostas com Set-Cookie" $f 's/g\.cabecalhos\.Get\("Set-Cookie"\) != ""/false/'
mutante "um POST nao limpa as copias" $f 's/g\.status < 400/false/'
mutante "ignora o maximo" $f 's/len\(c\.ordem\) > c\.maximo/len(c.ordem) > 1000/'
mutante "a chave ignora o que vem depois de ?" $f 's/r\.URL\.RequestURI\(\)/r.URL.Path/'
mutante "a copia perde os cabecalhos" $f 's/maps\.Copy\(w\.Header\(\), p\.cabecalhos\)/maps.Copy(http.Header{}, p.cabecalhos)/'

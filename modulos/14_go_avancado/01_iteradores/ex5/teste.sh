f=paginas.go
codigo_certo
testes_do_aluno 7
vet
cobertura 80
referencia $f
mutante "ignora o status" $f 's/resp\.StatusCode != http\.StatusOK/false/'
mutante "um cursor repetido vira um laco sem fim" $f 's/p\.Proximo <= depois/p.Proximo < 0 || p.Proximo == depois \&\& depois > 90/'
mutante "para na primeira pagina" $f 's/if p\.Proximo == 0 \{/if p.Proximo >= 0 {/'
mutante "para em uma pagina vazia" $f 's/if p\.Proximo == 0 \{/if p.Proximo == 0 || len(p.Itens) == 0 {/'
mutante "ignora o contexto" $f 's/http\.NewRequestWithContext\(ctx, /http.NewRequestWithContext(context.WithoutCancel(ctx), /'
mutante "nao manda o limite" $f 's/"limite": \{strconv\.Itoa\(c\.Limite\)\}//'
mutante "os erros somem" $f 's/yield\(Produto\{\}, err\)$/_ = err/'

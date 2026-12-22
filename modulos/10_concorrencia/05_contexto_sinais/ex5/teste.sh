CORRIDA=1
f=fila.go
codigo_certo
testes_do_aluno 5
vet
referencia $f
mutante "usa um trabalhador so" $f 's/for range max\(trabalhadores, 1\)/for range 1/'
mutante "aceita trabalhos depois de encerrar" $f 's/return ErrFechada/return nil/'
mutante "Enviar ignora o contexto" $f 's/case <-ctx\.Done\(\): \/\/ enviar/case <-(chan struct{})(nil):/'
mutante "Encerrar nao espera os trabalhos" $f 's/^\tcase <-q\.parados:$/\tcase <-time.After(0):/; s/^\t"sync"$/\t"sync"\n\t"time"/'
mutante "os trabalhos nao sao cancelados no prazo" $f 's/^\t\tq\.cancel\(\)$/\t\tif ctx == nil { q.cancel() }; return ctx.Err()/'
mutante "Encerrar nao informa o prazo vencido" $f 's/return ctx\.Err\(\) \/\/ encerrar/return nil/'

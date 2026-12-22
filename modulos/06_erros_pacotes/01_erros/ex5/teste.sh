compila
caso "operacoes basicas" $'abrir Ana\nabrir Ana\ndepositar Ana 80\nsacar Ana 50\nsacar Ana 50\ndepositar Leo 1\ndepositar Ana -5' "ok
erro: conta ja existe: Ana
ok
ok
erro: saldo insuficiente: tem 30, precisa de 50
erro: conta nao encontrada: Leo
erro: valor invalido: -5
Ana: 30"
caso "transferencias" $'abrir Rui\nabrir Ana\ndepositar Rui 10\ntransferir Rui Ana 4\ntransferir Rui Leo 4\ntransferir Rui Ana 40\ntransferir Leo Ana 1' "ok
ok
ok
ok
erro: transferencia: conta nao encontrada: Leo
erro: transferencia: saldo insuficiente: tem 6, precisa de 40
erro: transferencia: conta nao encontrada: Leo
Ana: 4
Rui: 6"
caso "comandos errados" $'abrir\nvoar Ana\nabrir Ana\nsacar Ana x' 'erro: comando invalido
erro: comando invalido
ok
erro: numero invalido: "x"
Ana: 0'
exige '^type Banco struct' "ha uma struct Banco"

testa_go
for p in ReadHeaderTimeout ReadTimeout WriteTimeout IdleTimeout; do exige "$p:" "tem o prazo $p" servir.go; done

f=perfil.go t=perfil_test.go
arquivo_contem $t '^package perfil_test' "os testes ficam no pacote perfil_test"
exige 't\.TempDir\(\)' "usa t.TempDir" $t
exige 't\.Helper\(\)' "ha uma funcao auxiliar com t.Helper" $t
testes_do_aluno 6
mutante "Salvar nao grava o tema" $f 's/`json:"tema"`/`json:"-"`/'
mutante "Salvar nao grava as fotos" $f 's/`json:"fotos"`/`json:"-"`/'
mutante "Salvar aceita um perfil sem nome" $f 's/if p\.Nome == ""/if false/'
mutante "Salvar apaga o arquivo antes de conferir o nome" $f 's/if p\.Nome == "" \{/if p.Nome == "" { os.WriteFile(arquivo, nil, 0o600)/'
mutante "Carregar devolve um perfil vazio quando o arquivo nao existe" $f 's/return Padrao\(\), nil/return Perfil{}, nil/'
mutante "Carregar devolve erro quando o arquivo nao existe" $f 's/return Padrao\(\), nil/return Padrao(), err/'
mutante "Carregar ignora um arquivo corrompido" $f 's/return Perfil\{\}, fmt.Errorf\(.*/_ = fmt.Sprint(); return Perfil{}, nil/'
mutante "Caminho ignora a variavel de ambiente" $f 's/c != ""/c == "?"/'
mutante "Caminho nao tem um valor padrao" $f 's/return "perfil\.json"/return ""/'

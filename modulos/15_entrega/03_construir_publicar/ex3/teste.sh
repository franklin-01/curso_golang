for a in loja.service loja.env Caddyfile; do
    if [[ ! -f $a ]]; then
        falha "o arquivo $a nao existe"
        exit 1
    fi
done
# tem ARQUIVO SECAO NOME REGEX DESCRICAO: o valor de uma linha NOME=valor.
tem() {
    local v
    v=$(awk -v s="[$2]" -v n="$3" '/^\[/{d=($1==s)} d && index($0, n "=")==1 {print substr($0, length(n)+2)}' "$1")
    if grep -Eqx -- "$4" <<<"$v"; then ok "$5"; else falha "$5 (veio: ${v:-nada})"; fi
}
sim='yes|true|on|1'
tem loja.service Service ExecStart '/opt/loja/atual/loja' "executa /opt/loja/atual/loja"
tem loja.service Service EnvironmentFile '/etc/loja/loja\.env' "le /etc/loja/loja.env"
if grep -Eq '^User=root' loja.service || ! grep -Eq '^(DynamicUser=(yes|true|on|1)|User=[a-z_][a-z0-9_-]*)$' loja.service; then
    falha "um usuario sem poderes"
else
    ok "um usuario sem poderes"
fi
tem loja.service Service StateDirectory 'loja' "os dados ficam em /var/lib/loja"
tem loja.service Service Restart 'on-failure|always' "volta sozinho"
tem loja.service Service RestartSec '5s?' "espera 5 segundos"
tem loja.service Service TimeoutStopSec '45s?' "tem 45 segundos para encerrar"
tem loja.service Unit After '.*network(-online)?\.target.*' "comeca depois da rede"
tem loja.service Install WantedBy 'multi-user\.target' "comeca com o computador"
tem loja.service Service NoNewPrivileges "$sim" "nao ganha privilegios"
tem loja.service Service ProtectSystem 'strict' "nao escreve no sistema"
tem loja.service Service ProtectHome "$sim" "nao ve as pastas dos usuarios"
tem loja.service Service PrivateTmp "$sim" "tem um /tmp so dele"
if command -v systemd-analyze >/dev/null; then
    mkdir "$TMP/u"
    sed 's|^ExecStart=.*|ExecStart=/bin/true|' loja.service >"$TMP/u/loja.service"
    # Sem o systemd em execucao, a conferencia nao e possivel.
    if ! systemd-analyze verify "$TMP/u/loja.service" >"$TMP/v" 2>&1 || grep -q loja.service "$TMP/v"; then
        if grep -q loja.service "$TMP/v"; then
            falha "o systemd reclama da unidade:"
            grep loja.service "$TMP/v" | head -n 5 | indenta
        fi
    else
        ok "o systemd aceita a unidade"
    fi
fi
arquivo_contem loja.env '^LOJA_ENDERECO="?(localhost|127\.0\.0\.1):8090"?$' "escuta so no proprio computador, na porta 8090"
arquivo_contem loja.env '^LOJA_BANCO="?/var/lib/loja/loja\.db"?$' "o banco fica no lugar dos dados"
arquivo_contem loja.env '^LOJA_CHAVE_ARQUIVO="?/etc/loja/[^ "]+"?$' "so o caminho da chave"
verifica "nao ha uma chave em loja.env" bash -c '! grep -Eq "^LOJA_CHAVE=" loja.env'
verifica "loja.env so tem NOME=valor e comentarios" bash -c '! grep -Evq "^([A-Z_]+=.*|#.*|)$" loja.env'
arquivo_contem Caddyfile '^livros\.exemplo\.com\.br[[:space:]]*\{' "o Caddyfile tem o nome do site"
arquivo_contem Caddyfile 'reverse_proxy[[:space:]]+(http://)?(localhost|127\.0\.0\.1):8090' "e manda os pedidos para a loja"

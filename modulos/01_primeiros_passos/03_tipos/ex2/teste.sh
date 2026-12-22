compila
exata "string
int
float64
bool"
for v in cidade habitantes temperatura chovendo; do
    exige "$v *:=" "$v foi criada com :="
    exige "Printf\(.*%T.*$v" "o tipo de $v e mostrado com %T"
done

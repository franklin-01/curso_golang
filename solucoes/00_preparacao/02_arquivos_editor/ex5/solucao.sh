mkdir -p diario/semana1 diario/modelos
# Os textos podem ser digitados no editor. Aqui usamos echo.
echo "Data:" > diario/modelos/dia.txt
echo "Estudei:" >> diario/modelos/dia.txt
echo "Duvidas:" >> diario/modelos/dia.txt
cp diario/modelos/dia.txt diario/semana1/dia1.txt
cp diario/modelos/dia.txt diario/semana1/dia2.txt
# Preenchendo as copias:
echo "Data: segunda" > diario/semana1/dia1.txt
echo "Estudei: o terminal" >> diario/semana1/dia1.txt
echo "Duvidas: nenhuma" >> diario/semana1/dia1.txt
echo "Data: terca" > diario/semana1/dia2.txt
echo "Estudei: arquivos" >> diario/semana1/dia2.txt
echo "Duvidas: atalhos do RSCode" >> diario/semana1/dia2.txt
ls diario/semana1 > indice.txt

mkdir backup
cp rascunho.txt backup/
mv rascunho.txt final.txt
# No editor, troque a palavra. O comando abaixo faz a mesma troca:
sed -i 's/linguajem/linguagem/' final.txt

#!/bin/bash

# Parametre (argüman) sayısını kontrol edelim
# Kullanıcıdan tam olarak 2 dosya bekliyoruz (TXT ve JSON)
if [ "$#" -ne 2 ]; then
    echo "Hata: Eksik dosya girdin."
    echo "Kullanım: ./secici.sh <liste_dosyasi.txt> <json_dosyasi.json>"
    exit 1
fi

txt_dosya=$1
json_dosya=$2

# txt dosyasının var olup olmadığını kontrol edelim
if [ ! -f "$txt_dosya" ] || [ ! -f "$json_dosya" ]; then
    echo "Hata: Dosyalardan biri veya ikisi bulunamadı!"
    exit 1
fi

# Sihirli kısım: 
# 1. sed 's/^/./' -> txt içindeki her satırın başına nokta (.) ekler.
# 2. paste -sd, - -> alt alta olan bu satırları aralarına virgül (,) koyarak tek satırda birleştirir.
jq_filtresi=$(sed 's/^/./' "$txt_dosya" | paste -sd, -)

echo "Uygulanan Filtre: jq '$jq_filtresi' $json_dosya"
echo "---"

# Hazırladığımız dinamik filtre ile jq komutunu çalıştır
jq "$jq_filtresi" "$json_dosya"

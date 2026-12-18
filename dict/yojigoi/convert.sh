#!/bin/sh
../yoji yojigoi/yojigoi.txt > yojigoi.temp
cat yojigoi.temp | sed 's/ ;.*//' > yojigoi.txt
../yoji ehongoi/ehongoi.txt > ehongoi.temp
cat ehongoi.temp | sed 's/ ;.*//' > ehongoi.txt

../sakub sakubungoi/sakubungoi.txt > sakubungoi.temp
cat sakubungoi.temp | sed 's/ ;.*//' | grep -v '戸柵\|藤柵\|本柵' > sakubungoi.txt

# no kanji on kyokashogoi

../kanj kanjigoi/kanjigoi.txt > kanjigoi.temp
cat kanjigoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > kanjigoi-invalid.temp
../merge-dict kanjigoi.temp > kanjigoi-dict.temp
../merge-dict kanjigoi-invalid.txt > kanjigoi-invalid-dict.temp
../subt-dict kanjigoi-dict.temp kanjigoi-invalid-dict.temp > kanjigoi.txt

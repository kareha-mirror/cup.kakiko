#!/bin/sh

../conv-yojigoi yojigoi/yojigoi.txt > yojigoi-annot.temp
cat yojigoi-annot.temp | sed 's/ ;.*//' > yojigoi.temp
cat yojigoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > yojigoi-exclude.temp
../merge-dict yojigoi.temp > yojigoi-dict.temp
../merge-dict yojigoi-exclude.txt > yojigoi-exclude-dict.temp
../subt-dict yojigoi-dict.temp yojigoi-exclude-dict.temp > yojigoi.txt

../conv-yojigoi ehongoi/ehongoi.txt > ehongoi-annot.temp
cat ehongoi-annot.temp | sed 's/ ;.*//' > ehongoi.temp
cat ehongoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > ehongoi-exclude.temp
../merge-dict ehongoi.temp > ehongoi-dict.temp
../merge-dict ehongoi-exclude.txt > ehongoi-exclude-dict.temp
../subt-dict ehongoi-dict.temp ehongoi-exclude-dict.temp > ehongoi.txt

../conv-sakubungoi sakubungoi/sakubungoi.txt > sakubungoi.temp
cat sakubungoi.temp | sed 's/ ;.*//' | grep -v '戸柵\|藤柵\|本柵' > sakubungoi-refine.temp
cat sakubungoi-refine.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > sakubungoi-exclude.temp
../merge-dict sakubungoi-refine.temp > sakubungoi-dict.temp
../merge-dict sakubungoi-exclude.txt > sakubungoi-exclude-dict.temp
../subt-dict sakubungoi-dict.temp sakubungoi-exclude-dict.temp > sakubungoi.txt

# no kanji on kyokashogoi

../conv-kanjigoi kanjigoi/kanjigoi.txt > kanjigoi.temp
cat kanjigoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > kanjigoi-exclude.temp
../merge-dict kanjigoi.temp > kanjigoi-dict.temp
../merge-dict kanjigoi-exclude.txt > kanjigoi-exclude-dict.temp
../subt-dict kanjigoi-dict.temp kanjigoi-exclude-dict.temp > kanjigoi.txt

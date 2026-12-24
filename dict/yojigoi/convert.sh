#!/bin/sh

../conv-yojigoi yojigoi/yojigoi.txt > yojigoi-annot.temp
cat yojigoi-annot.temp | sed 's/ ;.*//' > yojigoi.temp
cat yojigoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > yojigoi-exclude.temp
../subt-dict yojigoi.temp yojigoi-exclude.txt > yojigoi.txt

../conv-yojigoi ehongoi/ehongoi.txt > ehongoi-annot.temp
cat ehongoi-annot.temp | sed 's/ ;.*//' > ehongoi.temp
cat ehongoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > ehongoi-exclude.temp
../subt-dict ehongoi.temp ehongoi-exclude.txt > ehongoi.txt

../conv-sakubungoi sakubungoi/sakubungoi.txt > sakubungoi.temp
cat sakubungoi.temp | sed 's/ ;.*//' | grep -v '戸柵\|藤柵\|本柵' > sakubungoi-refine.temp
cat sakubungoi-refine.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > sakubungoi-exclude.temp
../subt-dict sakubungoi-refine.temp sakubungoi-exclude.txt > sakubungoi.txt

# no kanji on kyokashogoi

../conv-kanjigoi kanjigoi/kanjigoi.txt > kanjigoi.temp
cat kanjigoi.temp | grep '[a-z]' | sort | uniq | sed 's/^/;/' > kanjigoi-exclude.temp
../subt-dict kanjigoi.temp kanjigoi-exclude.txt > kanjigoi.txt

#!/bin/sh
../conv-kyoikukihongoi kyoikukihongoi_2009A.csv 2 3 4 > kyoikukihongoi-a.temp
cat kyoikukihongoi-a.temp | sed 's/ ;.*//' > kyoikukihongoi-a.txt
../conv-kyoikukihongoi kyoikukihongoi_2009B-utf8.csv 2 3 4 > kyoikukihongoi-b.temp
cat kyoikukihongoi-b.temp | sed 's/ ;.*//' > kyoikukihongoi-b.txt
../conv-kyoikukihongoi rokusyutaisyo-utf8.csv 1 2 3 > rokusyutaisyo.temp
cat rokusyutaisyo.temp | sed 's/ ;.*//' > rokusyutaisyo.txt

../merge-dict -sort kyoikukihongoi-a.txt kyoikukihongoi-b.txt rokusyutaisyo.txt > kyoikukihongoi-dict.temp
cat kyoikukihongoi-dict.temp | grep '[a-z]' | grep -v '^[a-zA-Z]' | sort | uniq | sed 's/^/;/' > kyoikukihongoi-exclude.temp
cat kyoikukihongoi-dict.temp | ../exclude-dict kyoikukihongoi-exclude.txt > kyoikukihongoi.txt

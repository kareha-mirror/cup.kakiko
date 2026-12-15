#!/bin/sh
../kkg kyoikukihongoi_2009A.csv 2 3 4 > kyoikukihongoi-a.temp
cat kyoikukihongoi-a.temp | sed 's/ ;.*//' > kyoikukihongoi-a.txt
../kkg kyoikukihongoi_2009B-utf8.csv 2 3 4 > kyoikukihongoi-b.temp
cat kyoikukihongoi-b.temp | sed 's/ ;.*//' > kyoikukihongoi-b.txt
../kkg rokusyutaisyo-utf8.csv 1 2 3 > rokusyutaisyo.temp
cat rokusyutaisyo.temp | sed 's/ ;.*//' > rokusyutaisyo.txt

#!/bin/sh
export LANG=en_US.UTF-8
export LC_COLLATE=C

nkf kyoikukihongoi_2009A.csv \
| grep '^[^,]*,[^,]*,[^,]*,[a-zA-Z][a-zA-Z]*,名,' \
| sed 's/^[^,]*,[^,]*,\([^,]*\),\([^,]*\),.*$/\2 \/\1\//' \
> gairai-coarse-a.txt

nkf kyoikukihongoi_2009B.csv \
| grep '^[^,]*,[^,]*,[^,]*,[a-zA-Z][a-zA-Z]*,名,' \
| sed 's/^[^,]*,[^,]*,\([^,]*\),\([^,]*\),.*$/\2 \/\1\//' \
> gairai-coarse-b.txt

nkf rokusyutaisyo.csv \
| grep '^[^,]*,[^,]*,[a-zA-Z][a-zA-Z]*,名,' \
| sed 's/^[^,]*,\([^,]*\),\([^,]*\),.*$/\2 \/\1\//' \
> gairai-coarse-r.txt

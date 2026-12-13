#!/bin/sh
export LANG=en_US.UTF-8
export LC_COLLATE=C

nkf kyoikukihongoi_2009A.csv \
| grep '^[^,]*,[^,]*,[^,]*,[^,]*,名,' \
| grep -v '^[^,]*,[^,]*,[^,]*,,名,' \
| grep -vE '・|〔' \
| sed 's/^[^,]*,[^,]*,\([^,]*\),\([^,]*\),.*$/\1 \/\2\//' \
| sed -e 's/×//g' -e 's/△//g' -e 's/〈//g' -e 's/〉//g' -e 's/《//g' -e 's/》//g' \
> noun-coarse-a.txt

nkf kyoikukihongoi_2009B.csv \
| grep '^[^,]*,[^,]*,[^,]*,[^,]*,名,' \
| grep -v '^[^,]*,[^,]*,[^,]*,,名,' \
| grep -vE '・|〔' \
| sed 's/^[^,]*,[^,]*,\([^,]*\),\([^,]*\),.*$/\1 \/\2\//' \
| sed -e 's/×//g' -e 's/△//g' -e 's/〈//g' -e 's/〉//g' -e 's/《//g' -e 's/》//g' \
> noun-coarse-b.txt

nkf rokusyutaisyo.csv \
| grep '^[^,]*,[^,]*,[^,]*,名,' \
| grep -v '^[^,]*,[^,]*,,名,' \
| grep -vE '・|〔' \
| sed 's/^[^,]*,\([^,]*\),\([^,]*\),.*$/\1 \/\2\//' \
| sed -e 's/×//g' -e 's/△//g' -e 's/〈//g' -e 's/〉//g' -e 's/《//g' -e 's/》//g' \
> noun-coarse-r.txt

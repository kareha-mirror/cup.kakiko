#!/bin/sh
cat utf_ken_all.csv \
| sed 's/^[^,]*,[^,]*,[^,]*,\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),.*/\1 \/\4\//' \
| grep -v '（\|）' \
| grep -v '０\|１\|２\|３\|４\|５\|６\|７\|８\|９' \
| sed 's/"//g' \
| sort | uniq > post-pref-coarse.temp
../katatohira post-pref-coarse.temp > post-pref-coarse.txt

cat utf_ken_all.csv \
| sed 's/^[^,]*,[^,]*,[^,]*,\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),.*/\2 \/\5\//' \
| grep -v '（\|）' \
| grep -v '０\|１\|２\|３\|４\|５\|６\|７\|８\|９' \
| sed 's/"//g' \
| sort | uniq > post-city-coarse.temp
../katatohira post-city-coarse.temp > post-city-coarse.txt

cat utf_ken_all.csv \
| sed 's/^[^,]*,[^,]*,[^,]*,\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),\([^,]*\),.*/\3 \/\6\//' \
| grep -v '（\|）' \
| grep -v '０\|１\|２\|３\|４\|５\|６\|７\|８\|９' \
| sed 's/"//g' \
| sort | uniq > post-town-coarse.temp
../katatohira post-town-coarse.temp > post-town-coarse.txt

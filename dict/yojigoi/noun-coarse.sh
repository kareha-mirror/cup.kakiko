#!/bin/sh
export LANG=en_US.UTF-8
export LC_COLLATE=C

cat yojigoi/yojigoi.txt \
| grep '^[^,]*,名,' \
| grep '（' \
| grep -v '（.*名）' \
| sed 's/^\([^,]*\)（\([^,]*\)）,.*$/\1 \/\2\//' \
> noun-coarse-yojigoi.txt

cat ehongoi/ehongoi.txt \
| grep '^[^,]*,名,' \
| grep '（' \
| grep -v '（.*名）' \
| sed 's/^\([^,]*\)（\([^,]*\)）,.*$/\1 \/\2\//' \
> noun-coarse-ehongoi.txt

cat sakubungoi/sakubungoi.txt \
| grep '^[^,]*,[^,]*,,' \
| grep -v '^[^,]*,,' \
| grep -v '（' \
| grep -v '（.*名）' \
| grep -v '戸柵\|藤柵\|本柵' \
| sed 's/^\([^,]*\),\([^,]*\),.*$/\1 \/\2\//' \
> noun-coarse-sakubungoi.txt

# no kanji on kyokashogoi

cat kanjigoi/kanjigoi.txt \
| sed 's/^[^,],[^,],\(　\)*\([^,]*\),\([^,]*\),.*$/\2 \/\3\//' \
> noun-coarse-kanjigoi.txt.temp
../merge-dict noun-coarse-kanjigoi.txt.temp > noun-coarse-kanjigoi.txt

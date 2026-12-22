#!/bin/sh
cat 2_nihongokyoiku01.csv \
| grep '^[^,]*,[^,]*,[^,]*),[^,]*,[1][0123456789][0123456789][0123456789],' \
| grep -v '/' \
| sed 's/^[^,]*,[^,]*,\([^,/]*\)(\([^,]*\)),[^,]*,\([^,]*\),.*/\1 \/\2\//' \
| sed 's/-//g' \
| grep -v '･' \
| sort \
> kyoiku-1-coarse.temp
../katatohira kyoiku-1-coarse.temp > kyoiku-1-coarse.txt

cat 2_nihongokyoiku02.csv \
| grep '^[^,]*,[^,]*,[^,]*,[^,]*,[^,]*,[^,]*([^,]*),' \
| sed 's/^[^,]*,[^,]*,[^,]*,[^,]*,[^,]*,\([^,]*\)(\([^,]*\)),.*/\2 \/\1\//' \
| grep -v '･' \
> kyoiku-2-coarse.temp
../katatohira kyoiku-2-coarse.temp > kyoiku-2-coarse.txt

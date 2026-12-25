#!/bin/sh

cat sei.csv | grep -v '^surname' \
| grep -v '^[^,]*,[^,]*,,' \
| sed 's/^[^,]*,\([^,]*\),\([^,]*\),[^,]*$/\2 \/\1\//' \
| grep -v '^\([^ ]*\) /\1/' \
> sei-coarse.txt

cat mei.csv | grep -v '^name' \
| grep -v '^[^,]*,[^,]*,[^,]*,$' \
| sed 's/[:][0-9][0-9]*//g' \
| sed 's/^[^,]*,\([^,]*\),[^,]*,\([^,]*\)$/\1 \/\2\//' \
| grep -v '^\([^ ]*\) /\1/' \
> mei-coarse.txt

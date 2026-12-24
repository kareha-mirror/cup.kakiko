#!/bin/sh
../merge-dict yojigoi.txt ehongoi.txt sakubungoi.txt kanjigoi.txt \
| ../sort-dict ../rune-freq.txt > ../SKK-JISYO.yojigoi

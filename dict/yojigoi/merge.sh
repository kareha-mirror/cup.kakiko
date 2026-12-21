#!/bin/sh
../merge-dict noun-coarse-*.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.yojigoi-noun-coarse
../merge-dict yojigoi.txt ehongoi.txt sakubungoi.txt kanjigoi.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.yojigoi

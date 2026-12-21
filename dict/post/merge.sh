#!/bin/sh
../merge-dict post-pref-coarse.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-pref-coarse
../merge-dict post-city-coarse.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-city-coarse
../merge-dict post-town-coarse.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-town-coarse

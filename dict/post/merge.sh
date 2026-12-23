#!/bin/sh
../merge-dict post-pref.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-pref
../merge-dict post-city.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-city
../merge-dict post-town.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.post-town

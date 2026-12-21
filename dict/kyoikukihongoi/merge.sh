#!/bin/sh
../merge-dict noun-coarse-*.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.kyoikukihongoi-noun-coarse
../merge-dict gairai-coarse-*.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.kyoikukihongoi-gairai-coarse
../merge-dict kyoikukihongoi.txt | ../sort-dict ../rune-stat.txt > ../SKK-JISYO.kyoikukihongoi

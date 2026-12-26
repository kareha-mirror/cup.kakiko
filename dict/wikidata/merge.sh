#!/bin/sh
../merge-dict sei-coarse.txt mei-coarse.txt > ../SKK-JISYO.wikidata-seimei-coarse
../merge-dict sei.txt mei.txt > ../SKK-JISYO.wikidata-seimei
../merge-dict sei-large.txt mei-large.txt > ../SKK-JISYO.wikidata-seimei-large
../merge-dict lexeme.txt > ../SKK-JISYO.wikidata-lexeme

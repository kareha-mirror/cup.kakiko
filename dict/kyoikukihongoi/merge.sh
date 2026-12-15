#!/bin/sh
../merge-dict noun-coarse-*.txt > ../SKK-JISYO.kyoikukihongoi-noun-coarse
../merge-dict gairai-coarse-*.txt > ../SKK-JISYO.kyoikukihongoi-gairai-coarse
../merge-dict kyoikukihongoi-a.txt kyoikukihongoi-b.txt rokusyutaisyo.txt > ../SKK-JISYO.kyoikukihongoi

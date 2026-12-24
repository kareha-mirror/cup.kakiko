#!/bin/sh
../merge-dict kyoikukihongoi.txt | ../sort-dict ../rune-freq.txt \
> ../SKK-JISYO.kyoikukihongoi

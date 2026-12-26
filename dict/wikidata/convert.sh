#!/bin/sh

../conv-sei sei.csv > sei.txt
../conv-mei -limit=8 mei.csv > mei.txt

../conv-sei sei-large.csv > sei-large.txt
../conv-mei mei-large.csv > mei-large.txt

../conv-lexeme lexeme.csv > lexeme.txt

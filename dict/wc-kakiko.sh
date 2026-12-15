#!/bin/sh
wc SKK-JISYO.kakiko-base SKK-JISYO.kakiko-extended
echo
echo base:
./stat-dict SKK-JISYO.kakiko-base
echo
echo extended:
./stat-dict SKK-JISYO.kakiko-extended

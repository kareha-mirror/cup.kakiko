#!/bin/sh

cd kyoikukihongoi
./convert.sh
./merge.sh
cd ..

cd yojigoi
./convert.sh
./merge.sh
cd ..

cd post
./convert.sh
./merge.sh
cd ..

cd wikidata
./convert.sh
./merge.sh
cd ..

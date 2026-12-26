# kakikoのSKK辞書たち

[kakiko](../)の開発に伴い独自に作られたSKK辞書たち。
通常のSKK辞書の形式に従っているので、各種SKK実装で使える。
文字コードはUTF-8にしてある。

## kakiko用に構成された辞書たち

[SKK-JISYO.kakiko-base](SKK-JISYO.kakiko-base) :
「kakiko特別辞書」「写経辞書」および「常用漢字表」「送り仮名の付け方」「外来語の表記」「教育基本語彙データベース」「幼児絵本作文漢字語彙」「日本語教育のための基本語彙調査」から起こしたSKK辞書たちをマージしたもの。
さらに県名と市名と姓名を追加している。
CC BY 4.0ライセンス。
教育基本語彙データベースなどのCC BY 4.0ライセンスのものが含まれるので、マージしたこの辞書もそれに倣っている。
詳細は含まれるそれぞれの辞書の説明を参照。

[SKK-JISYO.kakiko-special](SKK-JISYO.kakiko-special) :
「kakiko特別辞書」と呼んでいる。
年号、暦、県名、特殊な記号を含む。
パブリックドメインまたはMITライセンス。
県名は
[統計でみる都道府県のすがた](https://www.stat.go.jp/data/k-sugata/)
から抽出した。
他は常識の範囲内。
作業ディレクトリは [kakiko-special/](kakiko-special/) にある。

[SKK-JISYO.kakiko-extended](SKK-JISYO.kakiko-extended) :
kakiko用の拡張辞書。
今のところ町名辞書と姓名辞書を含んでいる。
パブリックドメインまたはMITライセンス。
なお、将来別の辞書を含めた場合、ライセンスを変更する可能性はある。

## 公共文書に由来した辞書たち

[SKK-JISYO.joyo](SKK-JISYO.joyo) :
[常用漢字表](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/kanji/)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [joyo/](joyo/) にある。

[SKK-JISYO.okuri](SKK-JISYO.okuri) :
[送り仮名の付け方](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/okurikana/index.html)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [okuri/](okuri/) にある。

[SKK-JISYO.gairai](SKK-JISYO.gairai) :
[外来語の表記](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/gairai/index.html)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [gairai/](gairai/) にある。

## 語彙データベースに由来する辞書たち

[SKK-JISYO.kyoikukihongoi](SKK-JISYO.kyoikukihongoi) :
[教育基本語彙データベース](https://mmsrv.ninjal.ac.jp/brfvep/)
から起こしたSKK辞書たち。
CC BY 4.0ライセンス。
作業ディレクトリは [kyoikukihongoi/](kyoikukihongoi/) にある。

[SKK-JISYO.yojigoi](SKK-JISYO.yojigoi) :
[幼児語彙・絵本語彙・作文語彙・教科書語彙・漢字語彙](https://mmsrv.ninjal.ac.jp/bev/)
から起こしたSKK辞書たち。
CC BY 4.0ライセンス。
作業ディレクトリは [yojigoi/](yojigoi/) にある。

## 郵便番号に由来する辞書たち

[郵便番号データ](https://www.post.japanpost.jp/service/search/zipcode/download/utf-readme.html)
から起こしたSKK辞書たち。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [post/](post/) にある。

* [SKK-JISYO.post-pref-coarse](SKK-JISYO.post-pref) : 県名
* [SKK-JISYO.post-city-coarse](SKK-JISYO.post-city) : 市名
* [SKK-JISYO.post-town-coarse](SKK-JISYO.post-town) : 町名

## Wikidataに由来する辞書たち

[Wikidata](https://wikidata.org/)
から起こしたSKK辞書たち。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [wikidata/](wikidata/) にある。

* [SKK-JISYO.wikidata-seimei](SKK-JISYO.wikidata-seimei) : 姓と名
* [SKK-JISYO.wikidata-seimei-large](SKK-JISYO.wikidata-seimei-large) : 姓と名、沢山

## 生成AIによる文書の「写経」によって作られた辞書たち

[SKK-JISYO.kakiko-handcopy](SKK-JISYO.kakiko-handcopy) :
テーマ別またはランダムで生成AI(ChatGPT)が出力した文章をkakikoを使って手動で書き写す過程(「写経」と呼んでいる)で登録された語彙からなるSKK辞書。
「写経辞書」と呼んでいる。
気分次第で常時追加されている。
MITライセンス。
作業ディレクトリは [kakiko-handcopy/](kakiko-handcopy/) にある。

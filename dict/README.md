# kakikoのSKK辞書たち。

[kakiko](../)の開発に伴い独自に作られたSKK辞書たち。
通常のSKK辞書の形式に従っているので、各種SKKで使える。
文字コードはUTF-8にしてある。

## 公共文書と語彙データベースに由来する辞書をマージしたもの

[SKK-JISYO.kakiko-base](SKK-JISYO.kakiko-base) :
「kakiko特別辞書」および「常用漢字表」「送り仮名の付け方」「外来語の表記」「教育基本語彙データベース」から起こしたSKK辞書たちをマージしたもの。
CC BY 4.0ライセンス。
教育基本語彙データベースがCC BY 4.0ライセンスなので、マージしたこの辞書もそれに倣っている。
詳細は含まれるそれぞれの辞書の説明を参照。

[SKK-JISYO.kakiko-special](SKK-JISYO.kakiko-special) :
「kakiko特別辞書」と呼んでいる。
年号、暦、県名、特殊な記号を含む。
パブリックドメインまたはMITライセンス。
県名は
[統計でみる都道府県のすがた](https://www.stat.go.jp/data/k-sugata/pdf/all_ken2026.pdf)
から抽出した。
他は常識の範囲内。
作業ディレクトリは [kakiko-special/](kakiko-special/) にある。

## 公共文書に由来した辞書たち

[SKK-JISYO.joyo](SKK-JISYO.joyo) :
[常用漢字表](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/pdf/joyokanjihyo_20101130.pdf)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [joyo/](joyo/) にある。

[SKK-JISYO.okuri](SKK-JISYO.okuri) :
[送り仮名の付け方](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/okurikana/pdf/94380801_02.pdf)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [okuri/](okuri/) にある。

[SKK-JISYO.gairai](SKK-JISYO.gairai) :
[外来語の表記](https://www.bunka.go.jp/kokugo_nihongo/sisaku/joho/joho/kijun/naikaku/gairai/pdf/94380801_03.pdf)
から起こしたSKK辞書。
パブリックドメインまたはMITライセンス。
作業ディレクトリは [gairai/](gairai/) にある。

## 語彙データベースに由来する辞書たち

[教育基本語彙データベース](https://mmsrv.ninjal.ac.jp/brfvep/)
から起こしたSKK辞書たち。
CC BY 4.0ライセンス。
作業ディレクトリは [kyoikukihongoi/](kyoikukihongoi/) にある。

[SKK-JISYO.kyoikukihongoi-noun-coarse](SKK-JISYO.kyoikukihongoi-noun-coarse) :
名詞のみ。

[SKK-JISYO.kyoikukihongoi-gairai-coarse](SKK-JISYO.kyoikukihongoi-gairai-coarse) :
外来語のみ。

まだSKK辞書化作業は半端で、簡単に出来る部分だけを粗く抽出しただけ。
今後の開発に期待して欲しい。

## 生成AIによる文書の「写経」によって作られた辞書たち

[SKK-JISYO.kakiko-extended](SKK-JISYO.kakiko-extended) : テーマ別またはランダムで生成AI(ChatGPT)が出力した文章をkakikoを使って手動で書き写す過程(「写経」と呼んでいる)で登録された語彙からなるSKK辞書。
気分次第で常時追加されている。
MITライセンス。
作業ディレクトリは [kakiko-handcopy/](kakiko-handcopy/) にある。

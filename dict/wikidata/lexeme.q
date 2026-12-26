SELECT DISTINCT ?lexeme ?kana ?word
                ?category ?categoryLabel
                ?conjugation ?conjugationLabel
                ?stem
WHERE {
  ?lexeme dct:language wd:Q5287 ;
          wikibase:lexicalCategory ?category ;
          wikibase:lemma ?word .

  FILTER(LANG(?word) = "ja")

  {
    ?lexeme wikibase:lemma ?kana .
    FILTER(LCASE(LANG(?kana)) = "ja-hira")
  }
  UNION
  {
    ?lexeme wdt:P1814 ?kana .
  }

  FILTER(STR(?kana) != STR(?word))

  OPTIONAL {
    ?lexeme wdt:P5186 ?conjugation .
  }
  OPTIONAL {
    ?lexeme wdt:P5187 ?stem .
  }

  SERVICE wikibase:label {
    bd:serviceParam wikibase:language "ja,en" .
  }
}

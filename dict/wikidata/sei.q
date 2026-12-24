SELECT ?surname ?label ?kana
       (COUNT(DISTINCT ?person) AS ?count)
WHERE {
  ?person wdt:P31 wd:Q5 .
  ?person wdt:P27 wd:Q17 .
  ?person wdt:P734 ?surname .
  ?surname rdfs:label ?label .
  FILTER(LANG(?label) = "ja")

  OPTIONAL {
    {
      ?surname wdt:P1814 ?kana .
    }
    UNION
    {
      ?surname p:P1705 ?statement .
      ?statement pq:P1814 ?kana .
    }
  }
}
GROUP BY ?surname ?label ?kana
ORDER BY DESC(?count)
LIMIT 2000

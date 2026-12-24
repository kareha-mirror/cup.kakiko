SELECT ?name ?label ?count
       (GROUP_CONCAT(DISTINCT ?entry;
                     SEPARATOR="/") AS ?kanji)
WHERE {
  {
    SELECT ?name ?label
           (COUNT(DISTINCT ?person) AS ?count)
    WHERE {
      ?person wdt:P31 wd:Q5 .
      ?person wdt:P27 wd:Q17 .
      ?person wdt:P735 ?name .
      ?name rdfs:label ?label .
      FILTER(LANG(?label) = "ja")
      FILTER(REGEX(STR(?label), "^[ぁ-ゖ]+$"))
    }
    GROUP BY ?name ?label
    ORDER BY DESC(?count)
    LIMIT 2000
  }

  OPTIONAL {
    ?name p:P527 ?statement .
    ?statement ps:P527 ?part .
    ?statement pq:P1705 ?native .
    FILTER(LANG(?native) = "ja")

    OPTIONAL {
      SELECT ?part
             (COUNT(DISTINCT ?p) AS ?freq)
      WHERE {
        ?p wdt:P31 wd:Q5 .
        ?p wdt:P27 wd:Q17 .
        ?p wdt:P735 ?part .
      }
      GROUP BY ?part
    }

    BIND(CONCAT(STR(?native), ":",
                STR(COALESCE(?freq, 0))) AS ?entry)
  }
}
GROUP BY ?name ?label ?count
ORDER BY DESC(?count)

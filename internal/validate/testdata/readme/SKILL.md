---
name: search-web
description: Search the web and collect every result, not just the first page. Use when a question needs a complete list of results rather than one good answer.
metadata:
  technes: "technes/0.1"
---

# Search the web

1. Run the search with the narrowest query that still covers the question.
2. Count the results. If there are exactly 100, assume there are more: the
   tool stops there and does not say so.
3. Split the query by date range and repeat until every part returns fewer
   than 100.
4. Merge the parts and remove duplicates by URL.

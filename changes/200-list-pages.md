---
section: Upgrade notes
---
- **The SLO and journey lists are paged.** `GET /api/slos` and `GET /api/journeys` return up to 100 items in ID order (set `limit` up to 500) and a `Link: <…>; rel="next"` header while more remain. Responses are still JSON arrays, so a client that reads only the first page keeps working but sees at most 100 items: follow the `Link` header to read them all. The portal does. The MCP `list_slos` and `list_journeys` tools now return `{items, nextCursor}` pages of 25. A page of SLOs is read in a fixed number of database queries instead of several per SLO, and recent burn records are read once per page.

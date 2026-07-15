# Phase 12 — The warehouse chatbot inside MIC (teacher demo)

The teacher shows it live to close the Phase 11 arc: a chatbot on
MIC's Articoli page whose only capabilities are the MCP tools students built,
behind the Phase 07 identity and policy.

How it works: the facade injects `chat-overlay.js` into the MIC page (same
sub_filter trick as the Phase 07 auth overlay); the widget posts to
`chatbot-backend` (FastAPI + OpenAI Agents SDK), which runs the agent against
the Phase 11 MCP server served over Streamable HTTP; every tool call becomes
authenticated HTTP to the BC as `svc-warehouse-agent`, decided by the Rego
policy. Article creates go through the Phase 04 dual-write: same id in both
stores, and the new article appears in the legacy table after a refresh.

## Run

Needs `OPENAI_API_KEY` in `./.env` (git-ignored, never commit it). Optional:
`OPENAI_MODEL` (default `gpt-4.1-mini`).

```bash
docker compose up -d --build
docker compose --profile tools run --rm backfill-articles
# open http://localhost:8081/#/articles  ->  blue AI button, bottom right
```

Smoke check without the browser:

```bash
curl -s http://localhost:8081/chatbot/health
curl -s -X POST http://localhost:8081/chatbot/chat -H 'Content-Type: application/json' \
  -d '{"messages":[{"role":"user","content":"Quali articoli costano meno di 10 euro?"}]}'
```

## Demo script (tested)

1. "Quali sono i 3 articoli piu economici a magazzino?" — read answer, point
   at the `list_articles` chip: that is a student's tool.
2. "Crea un articolo di prova: SKU DEMO-CHAT-01, nome Guanti da lavoro,
   prezzo 7,50 euro" — the model converts euros to cents by itself (the
   schema description at work). Refresh the page: the article is in the
   legacy list too (dual-write), same id in both stores (Adminer, :8082).
3. "Aggiungi 20 pezzi di DEMO-CHAT-01 in MAIN, motivo: primo carico" — then
   "Quanto stock abbiamo di DEMO-CHAT-01?" to show it reads back.
4. The closing line: nothing here was built for AI. Tools from Phase 11,
   identity and policy from Phase 07, dual-write from Phase 04.

## Notes

- The widget renders only on the `#/articles` route.
- Conversation state lives in the browser; every request resends the history.
- If the model misbehaves, say it out loud: the tool descriptions are the
  only thing steering it, which is the Phase 11 lesson repeating itself.

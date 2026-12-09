# ctxpack-cli

Retrieval returns more snippets than a prompt can hold. ctxpack-cli takes a
ranked set of snippets, sorts them, and appends whole snippets until the token
budget is full, so a request never ships half a document.

## Behaviour

- Snippets are ordered by descending score; ties break on ID so runs are stable.
- A snippet is kept only if its estimated cost fits the remaining budget.
- Cost is `ceil(len(content)/chars-per-token)`, plus one separator between parts.
- Blank content is dropped before ranking.
- Skipped IDs are reported in the block metadata for later inspection.

## Usage

    ctxpack snippets/ --budget 2048

Snippets come from a directory (`.json`, `.txt`, `.md`), a single JSON file, or
an HTTP endpoint that returns the same shape:

```json
{"snippets": [{"id": "hook-1", "source": "webhook", "score": 0.8, "content": "..."}]}
```

Remote targets use a 10 second timeout and are capped at 4 MiB.

## Caveats

- Token counts are estimated from characters, not a real tokenizer.
- A single snippet larger than the budget is skipped, never truncated.
- The separator is charged per join, so estimates drift slightly on long blocks.

## Tests

    go test ./...

# The cleanup review as it is today

This is the "before" of [milestone 1](../1-decide.md): the page that runs on Tinkerdown v0.12.5, with 60 made-up cloud resources. Milestone 1 moves it to the gallery and rewrites it.

Create an empty `decisions.jsonl` beside the page first. Then run this from the folder:

```sh
tinkerdown serve --allow-exec index.md \
  --source 'proposals=jq -c --slurpfile d decisions.jsonl -f p.jq proposals.jsonl' \
  --source 'counts=jq -cn --slurpfile p proposals.jsonl --slurpfile d decisions.jsonl -f c.jq' \
  --source 'approve=jq -cn --arg id "$TD_id" --arg note "$TD_note" --arg by "$USER" '\''{id: $id, decision: "delete", note: $note, by: $by, at: (now | todate)}'\'' >> decisions.jsonl && echo "Saved $TD_id: delete"' \
  --source 'reject=jq -cn --arg id "$TD_id" --arg note "$TD_note" --arg by "$USER" '\''{id: $id, decision: "keep", note: $note, by: $by, at: (now | todate)}'\'' >> decisions.jsonl && echo "Saved $TD_id: keep"'
```

| File | What it is |
|---|---|
| `index.md` | the page, with four sources |
| `proposals.jsonl` | the 60 resources, one per line |
| `p.jq` | joins each resource with its last decision |
| `c.jq` | counts what is left |

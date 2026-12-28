---
title: Cleanup review
# Serve this page next to proposals.jsonl; see README.md for what each flag runs:
#   tinkerdown serve --allow-exec index.md --port 8102 \
#     --source 'proposals=…' --source 'counts=…' --source 'approve=…' --source 'reject=…'
sources:
  queue:
    type: merge
    inputs: [proposals]
    every: 2s
    key: [fields.id]
  tally:
    type: merge
    inputs: [counts]
    every: 2s
  approved:
    type: merge
    inputs: [approve]
    on: approve
    params:
      id: {in: queue.fields.id}
      note: {typed: true}
  rejected:
    type: merge
    inputs: [reject]
    on: reject
    params:
      id: {in: queue.fields.id}
      note: {typed: true}
---

# Cleanup review

```lvt
<section class="tally" lvt-source="tally" aria-label="Progress">
  {{if .Error}}<p><mark>{{.Error}}</mark></p>{{end}}
  {{range .Data}}
    <p data-key="{{.seq}}"><b class="left">{{.fields.left}}</b> left to decide of {{.fields.total}}
      <span class="second-left">{{.fields.second_left}} of them in production</span></p>
  {{end}}
</section>
```

```lvt
<section class="saved" lvt-source="approved" aria-label="Last approval">
  {{if .Running}}<p aria-busy="true">Saving</p>{{end}}
  {{if .Error}}<p><mark>{{.Error}}</mark></p>{{end}}
  <ol class="out">
    {{range .Data}}
      <li data-key="{{.seq}}" class="s-{{.stream}}">{{.line}}</li>
    {{end}}
  </ol>
</section>
```

```lvt
<section class="saved" lvt-source="rejected" aria-label="Last rejection">
  {{if .Running}}<p aria-busy="true">Saving</p>{{end}}
  {{if .Error}}<p><mark>{{.Error}}</mark></p>{{end}}
  <ol class="out">
    {{range .Data}}
      <li data-key="{{.seq}}" class="s-{{.stream}}">{{.line}}</li>
    {{end}}
  </ol>
</section>
```

## [All] | [To decide] fields.decision = pending | [Decided] fields.decision != pending | [Production] fields.second = yes

```lvt
<section class="queue" lvt-source="queue" aria-label="Resources the agent proposes to delete">
  <form name="Filter">
    <input type="search" name="f.fields.text" placeholder="Search id, name, kind or reason" aria-label="Search" lvt-on:input="Filter" lvt-mod:debounce="250">
  </form>
  <small>{{len .Data}} shown</small>
  {{if .Error}}<p><mark>{{.Error}}</mark></p>{{end}}
  <ol class="refunds">
    {{range .Data}}
      <li data-key="{{.key}}" class="d-{{.fields.decision}} second-{{.fields.second}}">
        <header>
          <code class="id">{{.fields.id}}</code>
          <b class="customer">{{.fields.name}}</b>
          <b class="amount">{{.fields.amount_text}}</b>
          <span class="flag">in production: needs the owning team</span>
        </header>
        <p class="reason">{{.fields.kind}} in {{.fields.account}}. {{.fields.reason}}</p>
        <p class="meta">Bill: <span class="bill">{{.fields.amount_text}} a month</span> · Logs: <span class="logs">idle {{.fields.idle_days}} days</span> · Deploys: <span class="deploys">last {{.fields.last_deploy}}</span> · agent confidence <span class="confidence">{{.fields.confidence}}</span></p>
        <p class="verdict"><b class="what">{{.fields.decision}}</b> by <span class="by">{{.fields.by}}</span> at <span class="at">{{.fields.at}}</span>: <q class="note">{{.fields.note}}</q></p>
        <form>
          <input type="hidden" name="id" value="{{.fields.id}}">
          <input name="note" maxlength="200" placeholder="Short note" aria-label="Note for {{.fields.id}}" required>
          <button name="approve" class="approve">Delete</button>
          <button name="reject" class="reject secondary">Keep</button>
        </form>
      </li>
    {{end}}
  </ol>
  {{if and (not .Data) (not .Error)}}<p class="hint">No resources to show.</p>{{end}}
</section>
```

<style>
.hint { color: var(--pico-muted-color); }
.tally p { font-size: 1.1rem; margin: 0; }
.tally .left { font-size: 1.6rem; }
.tally .second-left { color: var(--pico-muted-color); }
.tally .second-left::before { content: "("; }
.tally .second-left::after { content: ")"; }
ol.out, ol.refunds { padding: 0; margin: 0; list-style: none; }
.saved .out li { font: .85rem/1.4 var(--pico-font-family-monospace); white-space: pre-wrap; overflow-wrap: anywhere; }
.saved .out li.s-stderr, .saved .out li.s-system { color: var(--pico-del-color); }

.refunds li { padding: .75rem; margin: .5rem 0; border: 1px solid var(--pico-muted-border-color); border-left-width: .35rem; border-radius: .25rem; }
.refunds header { display: flex; flex-wrap: wrap; gap: .25rem .75rem; align-items: baseline; }
.refunds .customer { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.refunds .amount { font-variant-numeric: tabular-nums; font-size: 1.1rem; }
.refunds p { margin: .25rem 0; overflow-wrap: anywhere; }
.refunds .meta { color: var(--pico-muted-color); font-size: .85rem; }

/* In production: one markup for every row, and the flag shows by class. */
.refunds .flag { display: none; flex-basis: 100%; font-weight: bold; color: var(--pico-del-color); }
.refunds li.second-yes { border-color: var(--pico-del-color); }
.refunds li.second-yes .flag { display: block; }
.refunds li.second-yes .amount { color: var(--pico-del-color); }

/* A decided row shows what was decided; a pending one hides that line. */
.refunds li.d-pending .verdict { display: none; }
.refunds .verdict .what { text-transform: uppercase; }
.refunds li.d-delete .verdict .what { color: var(--pico-ins-color); }
.refunds li.d-keep .verdict .what { color: var(--pico-del-color); }
.refunds li.d-delete, .refunds li.d-keep { background: var(--pico-card-sectioning-background-color); }
.refunds li.d-delete:not(.second-yes) { border-left-color: var(--pico-ins-color); }

.refunds form { display: flex; gap: .5rem; margin: .5rem 0 0; }
.refunds form input, .refunds form button { margin: 0; }
.refunds form button { width: auto; padding: .3rem .8rem; }
/* A decided row keeps its buttons, quieter, so a decision can be changed. */
.refunds li.d-delete form, .refunds li.d-keep form { opacity: .65; }
.refunds li.d-keep:not(.second-yes) { border-left-color: var(--pico-muted-color); }

/* The two save panes take no room until one has something to say. */
.tinkerdown-interactive-block:has(.saved):not(:has(.saved li, .saved mark, .saved [aria-busy])) { display: none; }

@media (max-width: 600px) {
  .refunds form { flex-wrap: wrap; }
  .refunds form input { flex-basis: 100%; }
  .refunds form button { flex: 1; }
}
</style>

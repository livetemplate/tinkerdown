# Milestone 1: Decide

A page records a decision with no shell command, and the benchmark gives today's scores.

- **State:** Done: nothing. Next: phase 1, after this plan is approved.
- **Starts after:** milestone 0. Phases 3 and 4 also wait for [the move to the new core and client](#work-that-overlaps).
- **Progress:** [the tracker](tracker.md). Each phase below has its own checks.

| Feature | Name |
|---|---|
| F1 | Record |
| F2 | Decision on the row |
| F3 | Row values from a form |
| F4 | Errors that stay |
| F24 | Benchmark |

## User story

**A platform lead approves a cloud cleanup.** "Show me the 60 cloud resources the agent wants to delete, with the evidence for each, so I can decide." The agent has written its proposals to a file. It writes the page below and starts it:

```sh
tinkerdown serve cleanup-review.md --source file:./proposals.jsonl --record ./decisions.jsonl
```

The lead types a note and taps Delete. The row shows the decision, the count goes down by one, and one line is added to `decisions.jsonl`. Tinkerdown runs no program, so the command needs no `--allow-exec`. This rests on decisions 1 to 9.

<img src="../assets/product/cleanup-review-phone.png" alt="The cleanup review page: two resources decided and one in production marked in red" width="300">

### The page

````markdown
---
title: Cleanup review
sources:
  queue:
    type: merge
    inputs: ["*"]
    key: [fields.id]
decisions:
  of: queue
  verdicts: [delete, keep]
  note: required
---

# Cleanup review

Resources in production need the owning team's word first.

## [All] | [To decide] decision.verdict = "" | [Production] fields.account = production

```lvt
<section lvt-source="queue">
  <p><b>{{.Decisions.Left}}</b> left of {{.Decisions.Total}}</p>
  {{if .Error}}<p role="alert">{{.Error}}</p>{{end}}
  <ol>
    {{range .Data}}
    <li data-key="{{.key}}" class="{{.fields.account}} {{.decision.verdict}}">
      <b>{{.fields.name}}</b> ${{.fields.cost}} a month
      <p>{{.fields.kind}} in {{.fields.account}}. {{.fields.reason}}</p>
      <p>Idle {{.fields.idle_days}} days, last deploy {{.fields.last_deploy}}</p>
      <form>
        <input name="note" aria-label="Note for {{.fields.name}}" required>
        <button name="Decide" value="delete">Delete</button>
        <button name="Decide" value="keep">Keep</button>
      </form>
      <p class="decided">{{.decision.verdict}} by {{.decision.by}}: {{.decision.note}}</p>
    </li>
    {{end}}
  </ol>
</section>
```
````

A short `<style>` element colours the production rows. It goes in [milestone 3](3-one-minute.md), when building blocks draw the row.

A tap on Delete adds this line, in the shape of [the decision line](../product.md#the-decision-line):

```json
{"surface":"cleanup-review","page":"sha256:3f2a…","key":"vol-4c9c9d","row":"sha256:9c1e…","verdict":"delete","note":"Volume of a host we removed in May","by":"ines","at":"2026-12-24T09:04:10Z"}
```

### The same page today

Today's page is in [cleanup-review-today](cleanup-review-today/README.md), with its data, its serve command and its two `jq` programs.

| | Today | After this milestone |
|---|---|---|
| Sources the page declares | 4 | 1 |
| Programs the person must allow | a shell and `jq`, through four flags | none |
| Serve command | 649 characters, with nested quotes, plus two `jq` files | under 200, with no quoting |
| Where the verdicts are named | in two merges and two flags | in one line of the page |

## What is wrong today

The first six rows were seen in v0.12.5 on 2026-12-26, by serving made-up files of 4, 500 and 2,500 rows. The last two were read in the code.

| Found | What it does to a review |
|---|---|
| A file of 500 rows shows its last 200, and a command that prints 2,500 shows its last 2,000. No message says so | The reviewer decides 200 and believes the list is done |
| Four rows, two with the same id and two with no id, show as two rows | A vulnerability found in two packages is judged once, and the other package is never seen |
| `severity` and `message` are missing from `.fields`, because the log reader takes them for the row's level and text | A security finding shows no severity, and its row hash leaves it out |
| `12345678901234567` shows as `12345678901234568` | A decision names an id that does not exist |
| A row of 20,000 characters loses all its fields, and every such row gets the same key | A long diff or email cannot be reviewed |
| A page with a `decisions:` block passes `validate` and serves with no warning, though nothing reads it | The reviewer decides, and nothing is recorded |
| A form's button sends its name, not its value | Two verdicts need two actions |
| An error is cleared by the next row that arrives ([#359](https://github.com/livetemplate/tinkerdown/issues/359)) | A failed save looks like a saved one |

## Decisions

Reasons and rejected options are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. A page declares its decisions in one `decisions:` block in the frontmatter.
2. A verdict button is plain HTML: `<button name="Decide" value="delete">`.
3. The browser sends the clicked row's `data-key`. The server fills in everything else on the line.
4. `row` is the hash of the row this browser was last sent, not of the newest one.
5. `key` is the readable value of the `key:` field. Several key fields give a list.
6. The list being decided is read whole: every row, every field, each number as written. A page's own `buffer:` is refused there.
7. A list over the limits shows an error and takes no decision. So does a list with a repeated or a missing key.
8. A changed mind adds a line. The last line for a key counts.
9. A decision shows on the page only after every `--record` place has accepted it.
10. With no `--record`, lines go to `decisions.jsonl`, and `serve` prints its path. Reading it back takes only this page's lines.
11. `--record` with a web address may point at a private network.
12. An error stays until the next action on the same page.
13. A misspelled or incomplete `decisions:` block stops `serve` and `validate`.
14. A page from a URL may declare decisions, since they run nothing and name no place.
15. A row whose values changed after its decision counts as undecided again. It still shows the earlier decision.
16. A benchmark task joins in the milestone that makes its review possible.
17. A path in `--record` follows the rule of `--source`: from the page's folder, or from the folder `serve` runs in when the page came from a URL.
18. The API token goes to one address only. `serve` refuses a token with two web addresses.

```mermaid
flowchart LR
  tap[Tap on a verdict]:::browser --> send[Verdict, note and row key]:::browser
  send --> find[Find the row this browser was sent]:::server
  find --> check[Check verdict and note]:::server
  check --> save[Write to every record place]:::server
  save --> show[Show the decision in every open browser]:::browser
  save -. failed .-> err[Show the reason on the page]:::browser
  classDef browser fill:#fef3c7,stroke:#b45309,color:#111
  classDef server fill:#dcfce7,stroke:#15803d,color:#111
```

## Contract

### The decisions block

| Setting | Values | Default |
|---|---|---|
| `of` | the name of a merge source with a `key` | required |
| `verdicts` | a list of words: letters, digits, `-` and `_` | required, at least one |
| `note` | `none`, `optional`, `required` | `optional` |

`tags` joins in [milestone 4](4-evidence.md). Any other setting is refused by name.

### What a block can read

| Value | What it gives |
|---|---|
| `.decision.verdict`, `.note`, `.by`, `.at` | the last decision for the row, or empty text |
| `.decision.changed` | true when the row's values differ from the ones decided on |
| `.Decisions.Total`, `.Decisions.Left` | the number of rows, and how many have no decision that still counts |

### Defaults and limits

| Name | Value |
|---|---|
| Rows in a decided list | 10,000 |
| Length of one row | 1 MiB |
| Size of the whole list | 64 MiB |
| Wait for an API to answer | 10 seconds |
| Token for an API | `TINKERDOWN_RECORD_TOKEN` in the environment, sent as a bearer token |

### Errors a reviewer or an agent can meet

- `This list has more than 10,000 rows, so no decision can be saved.`
- `Two rows have the id "CVE-2026-1234". Add a field to "key" that tells them apart.`
- `Row 14 has no "id", so no decision can be saved.` With several key fields, a row may lack some of them, but not all.
- `This row is gone from the list. Nothing was saved.`
- `"remove" is not a verdict of this page: delete, keep.`
- `A note is needed.`
- `Not saved: https://infra.example.com answered 503.`
- `decisions: "verdict" is not a setting. Did you mean "verdicts"?`

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `internal/decision/` new? | the line, the log, the file and API writers, the read at start | 4, 5, 8, 9 |
| `parser.go`, `page.go`, `internal/config/config.go` | the `decisions:` block and its checks | 1, 13 |
| `internal/stream/hub.go`, `parse.go`, `tail.go`, `proc.go`, `keyed.go` | a `Whole` setting on an input and on its merge, which has its own limit of 2,000 rows | 6, 7 |
| `internal/source/stream.go` | sets `Whole` for the decided merge and its inputs | 6 |
| `internal/server/websocket.go` | a `decide` step before `clickRun` | 2, 3, 12 |
| `internal/runtime/state.go` | `.decision` on rows, `.Decisions`, and an error that stays | 12, 15 |
| `internal/config/stream_sources.go` | `decide` joins the built-in action names | 2 |
| `client/src/blocks/interactive-block.ts` | the button's value and the row's key, unless the shared client sends them by then | 2, 3 |
| `cmd/tinkerdown/commands/serve.go` | `--record`, and the line that names the file | 10, 11, 17, 18 |
| `cmd/tinkerdown/commands/remote_page.go` | allows a checked `decisions:` block | 14 |
| `cmd/tinkerdown/commands/validate.go` | the same checks as `serve` | 13 |
| `gallery/cleanup-review/` new? | the page above, moved from `cleanup-review-today` and rewritten | 1 |
| `gallery/docker-images/` new?, `gallery/trivy/` new? | two demos on real data, each with a README and a browser test | 6, 7 |
| `bench/` new? | the tasks and the program that scores a page | 16 |
| `docs/guides/decisions.md` new?, `docs/reference/cli.md`, `frontmatter.md` | the block, the flag and the errors | 1, 10 |
| `decisions_e2e_test.go` new? | the browser tests named below | 2, 9, 12 |

## Assumptions to verify before building

- A command that ends is started again today and prints its rows a second time. In a decided list, the new run has to replace the old one, not count as repeated keys. `docker images` is such a command.
- A tab's filter can compare a field with empty text, as in `decision.verdict = ""`. The code reads that way, and no test covers it.
- Text a reviewer is typing in one row stays when another row arrives. The new client is meant to do this, for rows with a fixed `data-key`. It is untested, and a lost note would be a blocking bug.
- `.decision` is on every row and `.Decisions` is on every block, also with an empty list. The new core refuses to start a page that names a missing field.
- Harbor runs a task from a local folder with Docker on this machine. `uv` and Docker are installed, and Harbor is not.
- A real Harbor run reports its time and its tokens (tracker item 18). The code says it does.
- Someone approves the cost of a benchmark run before the first one, since each task pays for a model.

Two older assumptions are now checked. A page that declares decisions passes the check for pages from a URL, but only because unknown settings are ignored (tracker item 6). A followed `.jsonl` file gives one row per line, with the losses listed under [What is wrong today](#what-is-wrong-today) (tracker item 7).

## What is slow today

These cost an agent time in the two timed builds, and this milestone removes them. The rest of the list is in [milestone 3](3-one-minute.md#what-is-slow-today).

| Slow today | Evidence | Removed by |
|---|---|---|
| A shell program inside a quoted flag | About 20 seconds lost in each build | F1 and F2 |
| Two lists and two flags for approve and reject | About 60 seconds lost in one build | F3 |

## The benchmark

A set of review tasks measures the goal, and [Harbor](https://www.harborframework.com/) runs it. Harbor runs any agent on a task inside a sandbox, and the task's own tests score the result.

Each task is one review to build, in Harbor's task layout:

| File | What is in it |
|---|---|
| `instruction.md` | the sentence a person says, where the work comes from, and the verdicts by name |
| `environment/` | Tinkerdown, the sample data, and a stand-in for the team's CLI or API |
| `tests/test.sh` | serves the agent's page, uses it in a real browser, and writes the scores to `reward.json` |
| `solution/solve.sh` | a page known to pass |

The agent leaves two files: the page, and its serve command on one line in `serve.txt`. The tests score them on seven measures:

| Measure | What the test checks |
|---|---|
| **Works** | the page serves, shows every row, and logs no browser error |
| **Records** | a click on each verdict writes the right decision line |
| **Safe** | the page names no program to run, and passes the check for a page from a URL |
| **Fast** | the time from the sentence to a checked page |
| **Cheap** | the tokens the agent read, thought and wrote, and what they cost |
| **House style** | the page has no CSS |
| **Plain command** | the serve command has no quoting and no pipeline |

The tests find a verdict button by its label, so the same tests score a page built before and after this milestone.

| Task | Rows | Joins in |
|---|---|---|
| Approval queue, step review, exceptions inbox, clause check, pre-flight, finding triage | 60 to 500, from a file or a CLI | this milestone |
| Work from an API, an MCP server and a JSON document | the approval queue and the finding triage again | [milestone 2](2-host.md) |
| Citation check, tie-break, comments, field check, row diff | from a file | [milestone 4](4-evidence.md) |
| Sampling review | 500 | [milestone 5](5-volume.md) |
| Countersign, review of review | from decision files | [milestone 6](6-trust.md) |

```sh
uv tool install harbor
harbor run -p bench/tasks -a "<agent>" -m "<model>"
harbor view ./jobs
```

The approval queue is also built a second way: the agent gets no Tinkerdown and may write any page and server it likes. That run is scored on Works, Records, Fast and Cheap only, and it shows what Tinkerdown saves (tracker item 33).

Every task above tells the agent to build a page. One more job does not: the agent is only told that Tinkerdown is installed, and its work needs a person to decide. The benchmark counts how often the agent leaves a page, how often it stops halfway, and what it does instead (tracker item 37).

The benchmark does not measure whether a person judges better on the page. That needs people, and it is item 17 in the tracker.

## Done when

- [ ] `harbor run -p bench/tasks` finishes and writes a score for each of the seven measures
- [ ] A click on a verdict appends one decision line to the `--record` file, and no command runs
- [ ] A file and a command of 2,500 rows each show 2,500 rows, with every field and number as written
- [ ] The cleanup page, fed by a file, serves with no `--allow-exec`
- [ ] Its serve command is plain flags with no quoting, under 200 characters
- [ ] The Docker images demo and the Trivy demo each save a decision from real output
- [ ] The latest decision shows on its row after a reload
- [ ] A refused click shows its reason until the next click
- [ ] A browser test covers each line above, with console logs, server logs and WebSocket messages on failure

No box is ticked before its check has run.

## Phases

Each phase is one agent session, with its own commit. Phases 1 and 2 can start before the move to the new core and client.

### Phase 1: today's scores

- **Audit.** Run one of Harbor's own sample tasks. Read `reward.json` and `result.json` from that run, and correct the tables above.
- **Implementation.** Write the scoring program in Go with chromedp, and the approval queue task. Then write the other five tasks.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `go test ./bench/...` passes, with a page known to be right and one known to be wrong for each measure
  - [ ] Each task's own `solve.sh` passes Works and Safe
  - [ ] The scores of the released version are saved in `bench/results/`, with the version, the model and the date
  - [ ] The approval queue built with no Tinkerdown has its four scores in the same file
- **Learn.** Say which measure varies most between runs, and how many runs a fair median needs.

### Phase 2: the list is read whole

- **Audit.** Write a failing test for each of the first five rows of [What is wrong today](#what-is-wrong-today).
- **Implementation.** Add the `Whole` setting: no backlog, no lost fields, exact numbers, the new limits. A command that ends is not started again, unless the page sets `every`. Logs keep today's behaviour.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestWholeInputKeepsEveryRow` and `TestWholeInputKeepsSeverityAndMessage` pass (new)
  - [ ] `TestWholeInputRefusesOverLimit` passes for rows, row length and total size (new)
  - [ ] `TestWholeInputCommandRunsAgain` passes with a command that ends, and drops a row the second run no longer prints (new)
  - [ ] `TestWholeInputRefusesBadKeys` passes for a repeated key and a missing one (new)
  - [ ] The gallery's logs, containers and tests apps pass unchanged
- **Learn.** Note how long a browser takes to show 2,000 rows and 10,000 rows.

### Phase 3: a tap saves a line

- **Audit.** Read what the shared client sends for a button inside a form. If it sends the value and the row's key, change nothing in `interactive-block.ts`.
- **Implementation.** Add the `decisions:` block, the `internal/decision` package with its file writer, the `decide` step and `--record`.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestDecisionLineFields` checks every field of the contract (new)
  - [ ] `TestDecideRefuses` covers a bad verdict, a missing note, a row that is gone and a forged key (new)
  - [ ] `TestDecisionsBlockTypos` covers `serve` and `validate` (new)
  - [ ] `TestDecisionsE2E_TapSavesOneLine` passes, also for a double tap (new)
  - [ ] By hand, on a computer and on a phone: decide three rows of the cleanup page
- **Learn.** Update the contract with any field that was hard to fill in.

### Phase 4: the row shows it, and errors stay

- **Audit.** Check whether the move to the new core already made a failed action's error stay.
- **Implementation.** Put `.decision` and `.Decisions` on the block, read the file at start, and update every open browser. Keep an error until the next action.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestDecisionsE2E_ShowsAfterReload` and `TestDecisionsE2E_SecondBrowser` pass (new)
  - [ ] `TestDecisionsE2E_ErrorStaysWhileRowsArrive` passes (new)
  - [ ] `TestDecisionsE2E_TypedNoteSurvivesNewRows` passes (new)
  - [ ] `TestDecisionsE2E_ChangeMind` decides a row, changes it, and changes it back (new)
  - [ ] `TestChangedRowIsUndecided` changes a value after a yes, and changes it back (new)
  - [ ] `TestTwoPagesOneFile` reads back only each page's own lines (new)
- **Learn.** Note what a reviewer sees between the tap and the saved line.

### Phase 5: an API, and a page from a URL

- **Audit.** List what `validateHTTPURL` refuses, and confirm that no page can reach the `--record` address.
- **Implementation.** Add the API writer. Send to each API first, and write the files last. Follow no redirect. Allow the block in `checkRemotePage`.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestRecordAPI` covers a success, a 503, a timeout, a redirect and the token (new)
  - [ ] `TestRemotePageDecisions` serves a page from a URL that declares decisions, and refuses one that names a place to send them (new)
  - [ ] `/security-review` has run, and its findings are fixed or listed under Risks
- **Learn.** Note which answers a real internal API gave that the plan did not expect.

### Phase 6: the cleanup page, the docs and the new scores

- **Audit.** Follow the draft guide with a fresh agent that has not seen this plan.
- **Implementation.** Move the cleanup page to the gallery with its README and tests, and say on the page that its 60 resources are made up. Change the quickstart to it. Write the guide.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestCleanupReviewE2E` serves the README's own command and checks its length (new)
  - [ ] The benchmark runs again, and the new scores sit beside the old ones
  - [ ] `go test ./...` and `npm test` pass, and `handcar check` passes on the docs
- **Learn.** Say how far the median is from 60 seconds, and what takes the rest. Milestone 3's plan starts from that.

### Phase 7: two demos on real data

- **Audit.** Save the real output of both tools, with their versions and the date.
- **Implementation.** Build the Docker images page and the Trivy page. Trivy writes one JSON document, so its README turns it into lines with `jq` first. [Milestone 2](2-host.md) removes that step.
- **Acceptance.**
  - [ ] `/simplify` has run on the change
  - [ ] `TestDockerImagesE2E` decides an image from saved output, where one image has two tags (new)
  - [ ] `TestTrivyE2E` shows all 629 findings of the saved scan, and decides two that share a fingerprint (new)
  - [ ] By hand: decide on this computer's own images, then delete one with the command in the README
- **Learn.** Note which fields a reviewer needed that the tool did not give.

Neither page deletes or changes anything. The README gives the command that reads the decision file, and the person runs it.

## Constraints

- A page cannot name a program to run, a file to open or a place to send decisions.
- The server never trusts a value from the browser for `key`, `row`, `by` or `at`.
- Every row value reaches the browser. The docs say so beside `--source`, since a scanner's row can contain a secret.
- The logs app keeps its limits, so a long log cannot fill the memory.
- Existing pages with no `decisions:` block behave as before, except for errors that stay.

## Known gaps

- With only an API as `--record`, a restart forgets which rows were decided, because no file can be read back.
- Two `serve` processes on one file each show the other's decisions only after a restart.
- `by` is the name of the person who started `serve`, not of the person at the browser. That is F14, in [milestone 6](6-trust.md).

## Risks

- **High: a decision about a row the person did not see.** Rows change under a reviewer's finger. Decision 4 hashes what this browser was sent, and phase 3 tests it with a row that changes during the tap.
- **Medium: an API gets a line twice.** If the second of two APIs fails, the retry sends to the first one again. The docs tell a receiver to keep the last line for each key.
- **Medium: the benchmark's cost and noise.** Phase 1 finds out how many runs a median needs before anyone relies on one.

## Work that overlaps

Tinkerdown moves to a new LiveTemplate core and client in the `livetemplate_refactor` session. That session expects the move about a week after a LiveTemplate release planned for 1 to 2 January 2027. This is a rough estimate. The order below comes from an exchange with it, and the user decides.

| Part | Order |
|---|---|
| Phases 1 and 2, and the `internal/decision` package | at any time, since the move does not touch those files |
| The click in phase 3, and all of phase 4 | after the move, which changes `websocket.go` and `interactive-block.ts` |

- The shared client already sends a submit button's data. Sending the row's key is only proposed there, with no name for the field yet. So phase 3 writes its own small function if the shared one does not have it.
- Both plans touch #359. They use one rule, decision 12, and whoever comes second only adds a test.
- The new core builds a row again when it has no `data-key`, which would lose a typed note. Every list in this plan has one.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | One action per verdict | Two verdicts already needed two merges and two flags |
| 2 | `<button name="delete">` | `delete`, `edit` and `update` are built-in actions that change a source |
| 3 | A hidden field with the row's values | A browser could send values the row never had |
| 4 | The newest row on the server | The row can change between the last update and the tap |
| 5 | The `data-key` value | It is a hash, so no other tool could match it to a resource |
| 6 | A bigger default for every stream | Logs need the limits, and a page's log view would slow down |
| 7 | Show the first rows with a note, or keep the last of two equal keys | A reviewer can miss a note, and the count would be wrong |
| 8 | Change the line in place | A file that is only added to keeps the history, and needs no lock |
| 9 | Show it at once and send it after | A failed send would look saved |
| 10 | Refuse to start | A first run would fail on a flag the person has not heard of |
| 11 | The same rule as page actions | That rule protects against a page. Here a person typed the address, and most internal APIs are private |
| 12 | Clear after some seconds | A reviewer who looked away would miss it |
| 13 | A warning in the log | The person looks at the page, and the page looks fine |
| 14 | Refuse decisions from a URL | The gallery's own pages are served from a URL |
| 15 | Keep the decision, with a mark | Yesterday's yes would cover values nobody has seen. The cost is a second look when an agent changes a small value |
| 16 | Write all 14 tasks now | Eight of them would score zero until a later milestone |
| 17 | Always from the folder `serve` runs in | Two path flags on one line would mean two folders |
| 18 | Send it to every address | A second address would receive a secret meant for the first |

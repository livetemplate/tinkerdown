# Milestone 4: Evidence

A row shows its source. A reviewer can correct a value, comment on the work, pick the better of two answers and tap a reason. On a risky row, they decide before they see the agent's advice.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 1 and 3.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F10 | Evidence beside the row |
| F11 | Correct, then approve |
| F27 | Comment on the work |
| F29 | Pick the better of two |
| F30 | Reason tags |
| F35 | Decide first |

Each feature is described once, in [Features](../product.md#features).

## User stories

**A research editor checks claims.** "Let me check every claim in market-report.md against its source with tinkerdown." Each row has the claim, the passage it cites and the words that matter in it:

```sh
tinkerdown serve citation-check.md --source file:./claims.jsonl --record ./decisions.jsonl
```

```html
<review-queue key="id" title="claim">
  <evidence-pane text="passage" mark="quote" from="source"></evidence-pane>
  <verdict-bar></verdict-bar>
</review-queue>
```

<img src="../assets/product/citation-check-phone.png" alt="Mockup of a citation check: four claims, each with the quoted source passage under it" width="300">

This rests on decisions 1 and 2.

**A platform lead corrects a value.** "Let me change the cost before I approve it." The lead changes a value in the row and taps Delete. The line keeps the old value and the new one. This rests on decision 3.

**A security engineer says why.** "Show me the 37 vulnerabilities Trivy found in the api image, so I can say which ones affect us." Two taps give a verdict and a reason that a script can count. This rests on decision 4.

<img src="../assets/product/vulnerability-triage-phone.png" alt="Mockup of vulnerability triage: 35 of 37 left, one marked not affected with a reason, one marked affected, and one open with five reasons to tap" width="300">

**A lawyer breaks a tie.** "Show me both answers and let me pick." Two answers show side by side, or one above the other on a narrow screen. This rests on decision 5.

**An editor comments on a paragraph.** "Let me mark what to change in this draft." The editor selects a passage and types a note. This rests on decisions 6 and 7.

**A platform lead decides before the agent's advice.** "For anything in production, don't show me what the agent thinks until I have picked." The page names the risky rows, and the fields that hold the advice:

```yaml
decisions:
  of: queue
  verdicts: [delete, keep]
  decide_first: fields.in_production = true
  advice: [reason]
```

The row shows the facts and the buttons, and says "The agent's reason shows after you pick". After the tap, the reason appears with two buttons: "Keep my answer" and "Change it". This rests on decisions 11 to 13. The first phase draws this row for a phone, before any code.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. Evidence is a field of the row: a passage, or an image with a region.
2. An image comes from a folder named with `--files`. A row that names a file outside it shows an error.
3. A corrected value goes into `edits`, with the value before and after. The row's hash still names the row as it was shown.
4. A page lists its reasons as `tags` in the `decisions:` block. Tapping one is optional, unless the page says `tags: required`.
5. A pick is a verdict. The page names the fields of the two answers, and the verdict is the name of the better one.
6. A comment is a decision line with a `where`: a line, a passage or a region.
7. A passage keeps its own words in the line, so it is found again after the text moves.
8. The order of two answers is mixed per row, and the line says which one came first.
9. A page can list its verdicts per value of one field, so each row offers only the answers its tool takes.
10. The citation check runs on the claims of the product document. Four more demos run on made-up data and say so on the page.
11. `decide_first` takes the same conditions as a tab's filter. It is off unless the page names it.
12. The server does not send the advice to the browser until the reviewer has picked.
13. The decision is saved once, after "Keep my answer" or "Change it". The line adds `first`, the verdict picked before the advice.

`where` in decision 6 and `first` in decision 13 are new fields of the decision line (tracker item 30). Decision 9 is a proposal, tracker item 35. The waiting runs would use it like this:

```yaml
decisions:
  of: queue
  verdicts:
    by: tool
    langgraph: [approve, change, reject]
    openai-agents: [approve, reject]
    crewai: [continue, redo]
```

## Contract

```json
{"key":"vol-4c9c9d","verdict":"delete","edits":{"cost":{"from":"30.3","to":"28.1"}},"tags":["no owner"]}
{"key":"draft.md","verdict":"change","note":"Say which market","where":{"passage":"the market grew 12%","line":14}}
{"key":"scan-07","verdict":"wrong","where":{"region":[120,340,180,40]}}
{"key":"db-prod-2","verdict":"keep","first":"keep"}
```

These lines show only the fields this milestone adds or fills. A region is left, top, width and height, in pixels of the original image.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `internal/decision/` | `edits`, `tags`, `where` and `first`, each checked against the page | 3, 4, 6, 13 |
| `internal/reviewblocks/` | the evidence pane, the edit box, the reason list, the pick and the comment | 1 to 6 |
| `cmd/tinkerdown/commands/serve.go`, `internal/server/server.go` | `--files`, and a route that serves only that folder | 2 |
| `client/src/blocks/` | selecting a passage and drawing a region, by mouse and by touch | 6, 7 |
| `gallery/citation-check/` new? | the page, its README and its browser test, on the product document's own claims | 1, 10 |
| `gallery/tool-calls/` new?, `gallery/waiting-runs/` new?, `gallery/expert-scoring/` new?, `gallery/ai-security-review/` new? | the same, on made-up data | 3, 9, 10 |
| `gallery/trivy/` | reasons to tap | 4 |
| `internal/config/config.go`, `internal/decision/` | verdicts per value of a field, `decide_first` and `advice` | 9, 11 |
| `internal/server/websocket.go` | the advice left out of a row until its pick | 12 |
| `bench/tasks/` | the five tasks that join here | all |

## Assumptions to verify before building

- handcar's code for finding a passage again after an edit can be shared. [#282](https://github.com/livetemplate/tinkerdown/issues/282) proposes that.
- The browser can select text on a phone without the page's own update taking the selection away.
- A value with a type, such as a price, can be checked before it is saved. Today every form value is text.
- The five reasons of the vulnerability story are OpenVEX's own words, checked again on the day.

## Done when

- [ ] `TestCitationCheckE2E` marks one claim and reads its line (new)
- [ ] `TestEditKeepsBothValues` corrects a cost on the cleanup page and reads both values (new)
- [ ] `TestCommentPassageE2E` comments on a line of a document, and finds it again after a paragraph is added above it (new)
- [ ] `TestCommentRegionE2E` draws a region on an image, by mouse and by touch (new)
- [ ] `TestPickE2E` picks one of two answers, and the line names it (new)
- [ ] `TestTagsE2E` taps a reason, and refuses one the page does not list (new)
- [ ] `TestVerdictsByField` shows each row its own buttons, and refuses a verdict of another tool (new)
- [ ] `TestMadeUpDemosE2E` decides a row on the tool call, waiting run, expert and AI security pages, and finds the made-up data note (new)
- [ ] `TestDecideFirstE2E` finds no advice in the HTML or the WebSocket messages before the pick. It then keeps one answer and changes another, and reads one line for each (new)
- [ ] Real screenshots of the citation check and the four demos replace their mockups in the user stories

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- Evidence is shown as text. HTML inside a passage never runs, and `TestEvidenceIsText` proves it (new).
- `--files` serves no dotfile and follows no link out of its folder.
- Tracker item 5: these pages can look alike. Each gallery page is judged beside the others before it lands.

## Not in this milestone

The four demos on made-up data send nothing to Inspect AI, LangGraph, Langfuse, GitHub or any other tool. The scripts that would do so are described in [milestone 7](7-other-tools.md#evaluation-tools).

Sampling is F12, in milestone 5. The row diff becomes an example in milestone 7, with handcar.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | Fetch the source from its web address | The page would show today's text, not the text the agent read |
| 2 | Any path in the row | The data would choose which files leave the machine |
| 3 | Save only the new value | An audit could not see what the agent proposed |
| 4 | Free text only | A script cannot count why people said no |
| 5 | A score for each answer | Experts who picked the better one tracked quality far better, as [the evidence](../product.md#evidence) shows |
| 6 | A separate comment file | An agent would read two formats |
| 7 | The line number alone | It is wrong after the first edit above it |
| 8 | A fixed order | People favour the answer they read first |
| 9 | One list for every row | A reviewer could tap an answer that the row's tool does not take |
| 9 | One page per tool | The story is one place for every waiting run |
| 10 | Keep the four stories as mockups | The user chose to build them. The note on the page stops a reader from taking them as proof |
| 11 | On for every row | People [liked this way of working less](../product.md#what-makes-a-reviewer-more-accurate), and one study found they also followed good advice less |
| 12 | Hide the advice with CSS | It would still be in the page for anyone who looks |
| 13 | Save the first pick at once, and a second line for a change | The system that acts could act on the first line before the reviewer has seen the advice |

# Milestone 3: One minute

An agent builds a working review surface in under 60 seconds on the benchmark.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 1 and 2.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F8 | Check with data |
| F9 | Guide for review surfaces |
| F18 | Building blocks |
| F19 | House style on any page |
| F22 | Start from blocks |
| F33 | Evidence on every row |

Each feature is described once, in [Features](../product.md#features).

## User story

**An agent builds the cleanup review.** "Show me the 60 cloud resources the agent wants to delete, with the evidence for each, so I can decide." The agent runs two commands and edits one file:

```sh
tinkerdown new cleanup-review.md --source file:./proposals.jsonl
tinkerdown check cleanup-review.md --source file:./proposals.jsonl
```

`new` reads the first rows and writes a page that already runs, with the real field names in it. It then prints a short guide:

```text
wrote  cleanup-review.md   queue, verdict-bar, 60 rows
edit   facts="..."         the fields to show as evidence
       warn="..."          a yes-or-no field that marks a row
add    detail-pane, filter, task-list
rules  style-guide.md      Mark production in red.
next   tinkerdown check cleanup-review.md --source file:./proposals.jsonl
```

The agent adds one yes-or-no field to its own data, `in_production`. This is the whole page after its edit:

````markdown
---
title: Cleanup review
decisions:
  of: queue
  verdicts: [delete, keep]
  note: required
---

# Cleanup review

Resources in production need the owning team's word first.

```lvt
<review-queue key="id" title="name" facts="kind, account, cost, idle_days, last_deploy"
              text="reason" warn="in_production">
  <verdict-bar></verdict-bar>
</review-queue>
```
````

`check` then prints what a browser would show:

```text
ok    queue         60 rows, 0 errors
ok    evidence      60 of 60 rows show kind, account, cost, idle_days or last_deploy
ok    verdict-bar   delete, keep, note required
ok    phone         .tinkerdown/check/phone.png
ok    desktop       .tinkerdown/check/desktop.png
```

This rests on decisions 1 to 7, 11 and 15.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. A building block is an HTML element with its own name. The server turns it into plain HTML before the browser sees it.
2. A block takes field names, never code. A row stands out when the field named by `warn` is true.
3. A page with one `<review-queue>` needs no `sources:`. The block makes the list from every `--source`, under the name `queue`.
4. The house style draws the blocks. On a page that takes decisions, `serve` and `check` refuse CSS, and verdict buttons outside the verdict bar.
5. `new` writes only what the data has. A block it cannot fill is left out, with a comment that says why.
6. `check` fails on a block with no rows, a block in error, an unknown field name and a browser error.
7. Without Chrome on the machine, `check` still tests rows and errors, and says that it took no screenshots.
8. `guide` prints the gallery's `AGENTS.md`, built into the program. It is there for a review that needs more than the short guide.
9. A page from a URL takes the house style of the folder `serve` runs in, and nothing else from it.
10. The 11 old templates of `new` go when their use is covered by a block or a gallery app.
11. `check` refuses a decision page where a row shows no evidence. The fields in `facts` count, and the agent's own reason in `text` does not.
12. The guide tells the agent to show the source, not how sure it is. For a risky item, a second agent argues against the proposal, and the row shows both sides.
13. A verdict button shows the exact word that gets saved, and a fact shows its field's name. A page cannot rename either.
14. All verdict buttons have the same size, colour and weight, in the default style and in every house style.
15. `new` prints a short guide after it writes the page: what to edit, the other blocks, the team's rules and the next command. Without `--blocks` it starts with a queue and a verdict bar.

The first phase builds decision 1 as a mockup on three pages before anything else.

Decision 4 covers a `<style>` element, a `style` attribute and a linked stylesheet. The error names the line:

```text
error cleanup-review.md:14: this page takes decisions, so it cannot have CSS. Set the look in tinkerdown.yaml.
```

Pages that take no decision, such as the logs app, can still have CSS.

The error of decision 11 names the rows:

```text
error cleanup-review.md: 2 rows show no evidence: vol-4c9c9d, ip-0a11. Fill a field listed in facts.
```

Rows can arrive after `check` has run. On a served page, such a row says "No evidence" above its buttons.

## What is slow today

Each of these cost an agent time in the two timed builds, or costs lines in every page.

| Slow today | Evidence | Rebuild or remove |
|---|---|---|
| CSS in every page | 312 of 876 lines in the onefile pages. 48 of 149 in the cleanup page | Rebuild: building blocks, F18 |
| Showing or hiding a part of a row by CSS class | The agent guide lists it as a pitfall | Rebuild: building blocks, F18 |
| Layout rules that reach into Tinkerdown's own class names | Five of seven onefile pages have them | Rebuild: the detail pane is a building block |
| Checking the page in a browser by hand | 20 to 45 seconds in each build | Rebuild: F8 |
| Go template code in a page | Not measured | Keep it for what building blocks cannot do |

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `internal/reviewblocks/` new? | the elements and the HTML they become | 1, 2, 3 |
| `internal/server/styling.go`, `internal/assets/` | the blocks drawn from the 14 named values | 4, 13, 14 |
| `cmd/tinkerdown/commands/new.go`, `templates/` | `--blocks`, `--source` and the short guide. The old templates go | 5, 10, 15 |
| `cmd/tinkerdown/commands/check.go` new? | the command, sharing `validate.go`'s checks | 6, 7, 11 |
| `internal/security/markup.go` | the check for CSS and stray verdict buttons, for local pages too | 4 |
| `cmd/tinkerdown/commands/guide.go` new?, `gallery/AGENTS.md` | the guide | 8, 12 |
| `cmd/tinkerdown/commands/remote_page.go` | `remoteConfig` reads `styling` from the local file | 9 |
| `internal/blocks/registry.go` | an empty type that nothing fills. It goes, or becomes the list of blocks | 1 |

## Assumptions to verify before building

- 60 seconds is within reach (tracker item 8). The scores of milestone 1 say what takes the time.
- House style reaches a page from a URL (tracker item 15). Today it does not: `remoteConfig` never reads a local `tinkerdown.yaml`.
- A block's rows keep a fixed `data-key`, so a typed note stays when other rows change.
- `guide` can be built in, since Go cannot embed a file from a parent folder. The root package can.
- An unknown element name does not already mean something in the check for pages from a URL.

## Done when

- [ ] `harbor run -p bench/tasks` gives a median build under 60 seconds
- [ ] Every benchmark page passes Works, Records and Safe
- [ ] No benchmark page has CSS
- [ ] `TestCheckFails` covers an empty block, a block in error, an unknown field and a browser error (new)
- [ ] `TestDecisionPageRefusesCSS` covers `serve`, `check` and a page from a URL. It tries each kind of CSS, a stray verdict button, and a page with no decisions (new)
- [ ] `TestCheckNeedsEvidence` refuses a page with no `facts`, a row with all of them empty, and a row with only the agent's reason (new)
- [ ] `TestGuideMatchesBinary` finds each flag and block that the full and the short guide name in the program (new)
- [ ] `TestLabelsMatchTheRecord` reads each button and fact on the page, taps a verdict, and finds the same word in the saved line. It also compares the look of the buttons (new)
- [ ] The refund review takes no more time and no more tokens than one written from scratch, in the median of five builds each, on the same day and model ([the first test](from-scratch-test/README.md))
- [ ] `TestNewServesUnedited` writes a page for each block, and serves it with no edit (new)

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- A block adds no way to name a program, a file or an address.
- Tinkerdown runs no model. The agent writes, and the commands answer.
- The cleanup page from milestone 1 has a `<style>` element. It loses it in the same change as decision 4, or it would no longer open.
- Each block works at 390 pixels wide, with the keyboard, and in the light and the dark theme.

## Not in this milestone

- The blocks for evidence, edits, comments and picks are in milestone 4. The sample and the counts are in milestone 5.
- Ready pages for known tools are F28, in milestone 7.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | Go template calls such as `{{template "queue" .}}` | An agent writes HTML with no guide. Go's template syntax is where the timed builds went wrong |
| 1 | A YAML list of blocks | A second language in the page, and free text between blocks gets hard |
| 2 | Conditions inside a block | It would become a template language again |
| 3 | Always write the source | It is the same seven lines in every page |
| 4 | A style per page | Two pages of one team would look different, and a page could steer the reviewer with colour |
| 4 | Refuse only shared pages, or add a setting that allows CSS | The user chose one rule for every page that takes decisions |
| 5 | A page with sample data | The agent would spend its time replacing it |
| 6 | Warnings | An agent reads the exit code first |
| 7 | Require Chrome | A CI job or a server often has none |
| 8 | Read the guide from the web | It would describe another version |
| 9 | The page's own style | A shared page could hide a button with it |
| 10 | Keep both | An agent would have to choose between two ways to start |
| 11 | A warning | An agent reads the exit code first |
| 11 | Count the agent's reason as evidence | An explanation helps a reviewer only when it is [quick to check](../product.md#what-makes-a-reviewer-more-accurate) |
| 12 | Show how sure the agent is | In one study, marking single words as uncertain made people agree with the AI more |
| 13 | Let a page set its own labels | A Reject button could say "Approve", and nobody would see it in the page's look |
| 14 | A solid button for the likely answer | It pushes the reviewer. An agent [did this](from-scratch-test/README.md) on a Tinkerdown page, and nothing stopped it |
| 15 | Two steps, `guide` and then `new` | It is one more command on every page, and the agent reads about blocks before it knows its data |
| 15 | Only `guide` | The agent would type the field names itself, and get some wrong |

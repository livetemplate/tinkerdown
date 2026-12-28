# Milestone 6: Trust

A decision names the person at the browser, and a second person can countersign without seeing the first answer. Test items measure how many errors reviewers catch, and a short quiz closes each review. A page shows what happened after each decision.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 1 and 3.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F14 | Who is at the browser |
| F15 | Countersign |
| F17 | Time on a row |
| F31 | Outcomes beside decisions |
| F34 | Test items |
| F36 | Closing quiz |

Each feature is described once, in [Features](../product.md#features).

## User stories

**Two people share one page.** "Let Ines and Tom both work through the cleanup list." Each opens the same address. The page asks for a name once, and each line carries the right one. This rests on decisions 1 to 3.

**A large refund needs two people.** "Anything over 500 needs a second pair of eyes." The page names the limit, and the row waits after the first yes:

```yaml
decisions:
  of: queue
  verdicts: [approve, reject]
  countersign: fields.amount > 500
```

The first person cannot be the second. The row tells the second person that Ines has decided, not what she chose. This rests on decisions 4 to 6 and 10.

**A compliance lead audits the reviewers.** "Show me who approved what last week, and how fast." One page reads the decision files, and a second feed says what happened since:

```sh
tinkerdown serve review-of-review.md \
  --source decisions=file:./decisions.jsonl --source outcomes=file:./reopened.jsonl
```

An approval made in under two seconds is marked. So is one whose ticket was opened again. This rests on decisions 7 to 9.

**A team lead checks how many errors the reviewers catch.** "Mix five resources we know are in use into the cleanup list, and tell me how many we catch." The agent writes five rows with a known answer. The person who starts `serve` adds them with two flags:

```sh
tinkerdown serve cleanup-review.md --source file:./proposals.jsonl --record ./decisions.jsonl \
  --test-items file:./known.jsonl --record-tests ./test-answers.jsonl
```

```json
{"id":"vol-test-1","name":"billing-archive","kind":"volume","last_read":"yesterday","reason":"No host uses it","expect":"keep","why":"The billing job read it yesterday"}
```

The page says "5 of these 65 rows are test items" before the first decision. When the reviewer answers one, the page says so, and shows the right answer and why. At the end it shows "You caught 4 of 5". This rests on decisions 11 to 14.

**A platform lead finishes a review.** The lead has decided all 60 resources and taps "Done". Tinkerdown asks up to three questions about them:

> What did you decide for `billing-archive`?
> **delete** · **keep**
>
> When did a host last read `vol-4c9c9d`?
> **yesterday** · **3 weeks ago** · **211 days ago**

The lead gets the second one wrong. The row opens again with its evidence and two buttons: "Keep my decision" and "Change it". This rests on decisions 15 to 19.

## The screens

There is no mockup of the name question, the row that waits for a second person, the answered test item, the quiz or the review of review. The first phase draws all five for a phone, before any code.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. The page asks for a name before the first decision, not before the first look.
2. The name stays in that browser. A "Not you?" link changes it.
3. Each line says where the name came from: typed, given by `--operator`, or passed by a host tool.
4. `countersign` takes the same conditions as a tab's filter.
5. A row over the limit counts as decided after two different names chose the same verdict.
6. When the two disagree, the row goes back to undecided and shows both notes.
7. `shown` is when at least half of the row first stood on the reviewer's screen, with the tab in front.
8. The review of review is a gallery page like any other. It uses `decisions.jsonl` as its work.
9. Outcomes join on `surface` and `key`. The page names which outcome means the approval went wrong.
10. Until the second person has decided, the server sends their browser the first person's name, and neither the verdict nor the note.
11. Test items come in through `--test-items`, never from the page. Each one names the verdict it expects.
12. The page says how many test items there are, and never which rows. The server keeps `expect` and `why` until the row is answered.
13. An answer to a test item goes only to the `--record-tests` file. It never reaches `--record` or `--serve-decisions`.
14. `serve` refuses a test item whose key is also the key of a real row, and `--test-items` without `--record-tests`.
15. The quiz has three questions at most. A review where the person decided fewer than five rows has none.
16. Tinkerdown makes the questions from the person's own decisions and the values of those rows. Neither the page nor an agent can add one.
17. A question asks for the verdict, the tapped reason, or a value the row showed. The wrong options come from the page's verdicts and reasons, and from other rows.
18. A wrong answer opens the row again, and the person keeps or changes the decision. They can skip the quiz, and no answer blocks the review.
19. The quiz is on by default. The team turns it off with `review.quiz: false` in its own `tinkerdown.yaml`, and a page cannot.

Decision 3 adds the field `by_from` to the decision line (tracker item 30).

```mermaid
flowchart LR
  first[First person approves]:::person --> over{Over the limit}:::rule
  over -- no --> done[Decided]:::ok
  over -- yes --> wait[Waits for a second person]:::rule
  wait --> same[Same verdict, other name]:::person
  wait --> other[Other verdict]:::person
  same --> done
  other --> back[Back to undecided, both notes shown]:::rule
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
  classDef rule fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef ok fill:#dcfce7,stroke:#15803d,color:#111
```

## Contract

```json
{"key":"re-8812","verdict":"approve","by":"tom","by_from":"typed","shown":"2026-12-26T09:03:41Z","at":"2026-12-26T09:04:10Z"}
```

| `by_from` | How the name got there |
|---|---|
| `typed` | the person at the browser typed it, and nothing proves it |
| `operator` | `--operator` or the computer's user name, as in milestone 1 |
| `host` | a host tool that knows the person passed it |

The quiz adds its result to the done line of [milestone 2](2-host.md), which has no `key`:

```json
{"done":true,"by":"ines","quiz":{"asked":3,"right":2,"changed":1,"skipped":false}}
```

A host tool passes the name in a header that `serve` trusts only with `--trust-user-header`. The header's name is the flag's value.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `internal/server/websocket.go`, `internal/server/server.go` | the name for each connection, in place of one for the whole server. The first verdict is left out of the second person's rows | 1, 2, 3, 10 |
| `internal/config/config.go` | `GetOperator` becomes the fallback, and `countersign` is read | 3, 4 |
| `internal/decision/` | two names on one row, `by_from`, `shown`, and the separate file for test answers | 3, 5, 6, 13 |
| `cmd/tinkerdown/commands/serve.go`, `internal/stream/` | `--test-items` and `--record-tests`, and the test rows mixed in at random places | 11, 12, 14 |
| `client/src/blocks/` | the name question, and the moment a row is seen | 1, 7 |
| `internal/reviewblocks/` | the waiting row, an outcome on its row, the answered test item and the quiz | 5, 9, 12, 18 |
| `internal/quiz/` new? | the choice of rows, the questions and their wrong options | 15, 16, 17 |
| `internal/config/config.go` | `review.quiz` | 19 |
| `gallery/review-of-review/` new? | the page, its README and its browser test, on the decision files of the earlier demos | 8, 9 |

## Assumptions to verify before building

- Two people can open one page today, and each keeps their own filter. The state is kept per connection.
- A merge can join two sources on `surface` and `key`, and keep both rows' fields. Today the newer row replaces the older one, so this needs a change in `internal/stream/keyed.go`.
- The browser can tell when half of a row is on the screen, also for a row taller than a phone.

## Done when

- [ ] `TestTestItemsE2E` answers one test item right and one wrong, and reads the score on the page. It finds no `expect` in the HTML or the WebSocket messages before the answer (new)
- [ ] `TestTestItemsStayOut` finds no test item in `--record`, a file or an API, nor in `/decisions.json` (new)
- [ ] `TestTwoNamesE2E` decides from two browsers, and each line has that person's name (new)
- [ ] `TestCountersignE2E` covers the second yes, the same person twice, a disagreement and a changed mind. It finds no first verdict in the second browser before its answer (new)
- [ ] `TestShownE2E` scrolls to a row, waits, decides, and reads a time that fits (new)
- [ ] `TestReviewOfReviewE2E` marks approvals made in under two seconds (new)
- [ ] The same test joins a feed of outcomes, and marks each approval that went wrong
- [ ] `TestClosingQuizE2E` answers one question right and one wrong, changes the decision, and reads the result in the done line. It also covers a skipped quiz, a review of four rows and a quiz the team turned off (new)

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- A typed name is a claim, not proof. The page and the docs say so.
- The server ignores a name in a header unless the flag names that header.
- A test item never reaches the system that acts on decisions (tracker item 40).
- Time on a row is recorded for the team's own audit. The reviewer sees that it is recorded.

## Not in this milestone

Accounts and sign-in are not part of Tinkerdown. A host tool that knows the person passes the name.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | Ask when the page opens | Someone who only looks should not have to answer |
| 2 | Ask each time | A review of 60 rows would ask 60 times |
| 3 | One `by` for all cases | An audit must know which names are proven |
| 4 | A limit on one number | A policy can also be "in production" |
| 5 | Any two decisions | One person could sign twice |
| 6 | The second person wins | Two people who disagree is what the rule is there to find |
| 7 | When the page opened | Row 60 would seem to take an hour |
| 8 | A built-in report | Each team audits something else |
| 9 | Join on `key` alone | Two reviews can use the same key for different things |
| 10 | Show the first verdict | The second person could agree without looking |
| 11 | Let the page hold them | Anyone who reads the page would see the answers |
| 12 | Say nothing about test items | Reviewers would feel tricked, and stop trusting the page |
| 13 | Mark the line as a test, in the same file | A tool that does not know the mark would act on it |
| 14 | The real row wins | The test item would vanish with no warning |
| 15 | One question for each row | A long quiz after a long review makes people guess |
| 16 | The agent writes the questions, alone or beside Tinkerdown's | The agent that did the work would write its own test |
| 17 | Free text answers | Checking them needs an AI model, and Tinkerdown runs none |
| 18 | Block the decisions until every answer is right, or only save the score | A block makes people guess. A score alone teaches the reviewer nothing at that moment |
| 19 | Off until the team turns it on | Most teams would never see it |

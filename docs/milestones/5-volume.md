# Milestone 5: Volume

A reviewer checks a sample chosen by risk, and a review can come due on a schedule.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 1 and 3.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F12 | Sample by risk |
| F13 | Counts by field |
| F21 | Scheduled reviews |

Each feature is described once, in [Features](../product.md#features).

## User stories

**A finance controller accepts a batch.** "I can't read all 500 expense categories. Show me a sample I can trust." The page names the sample and the limit:

```yaml
decisions:
  of: queue
  verdicts: [right, wrong]
  sample:
    random: 30
    lowest: {field: confidence, count: 10}
    accept_at: 90%
```

<img src="../assets/product/sampling-review-phone.png" alt="Mockup of a sampling review: 34 of 40 left, a note that only the 30 random picks count for the rest, and a button to accept all 500 that is still off" width="300">

This rests on decisions 1 to 5.

**A team lead gets a weekly access review.** "Remind me every Monday to review who has admin rights." The person who starts `serve` sets the time and the channel:

```sh
tinkerdown serve --allow-exec access-review.md \
  --due weekly:mon:9am --notify slack:#reviews --public-url https://reviews.example.com \
  --record ./decisions.jsonl -- iam list-admins --json
```

On Monday the channel gets "Access review is due: 14 to decide", with the link. This rests on decisions 6 to 8.

**A support manager watches the queue.** "How many refunds are waiting, and how old is the oldest?" A count block shows both. This rests on decision 9.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. The server draws the random rows first, from the whole batch, and the risky ones after that. The draw stays the same after a reload or a restart.
2. Only the random rows count for the number the page states. Rows picked on purpose never do.
3. The number is the exact binomial bound at 95% confidence, rounded down.
4. The batch button is off until every row of the sample is decided and the number reaches `accept_at`.
5. Accepting writes one line with `checked`, `random` and `unseen`. It also writes the seed of the draw.
6. The schedule, the channel and the link are flags. A page cannot set them.
7. Each due review starts a new round. A round's name is in its decision lines, so last week's answers do not count for this week.
8. A notice says how many rows wait, and never includes a row's content.
9. A count block groups by one field. The oldest row's age comes from a field the page names.

The seed in decision 5 and the round in decision 7 add two fields to the decision line. Both are settled (tracker item 30).

```mermaid
flowchart LR
  rows[500 rows]:::data --> risk[10 with the lowest confidence]:::pick
  rows --> rand[30 at random]:::pick
  risk --> judge[Reviewer decides 40]:::person
  rand --> judge
  rand --> bound[Bound from the random 30 only]:::calc
  judge --> bound
  bound --> button[Batch button turns on at the limit]:::person
  classDef data fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef pick fill:#dcfce7,stroke:#15803d,color:#111
  classDef calc fill:#f3e8ff,stroke:#7e22ce,color:#111
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
```

## Contract

| Wrong among 30 random rows | The page states |
|---|---|
| 0 | at least 90% of the batch is right |
| 1 | at least 85% |
| 2 | at least 80% |

The bound is worked out for a draw from an endless batch. For a batch of 500 the true figure is a little better, so the page never claims too much.

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `internal/sample/` new? | the draw and the bound | 1, 2, 3 |
| `internal/decision/` | the batch line, the seed and the round | 4, 5, 7 |
| `internal/config/config.go`, `commands/validate.go` | the `sample` setting | 4 |
| `internal/reviewblocks/` | the sample, the batch button and the counts | 4, 9 |
| `commands/serve.go`, `internal/schedule/runner.go` | `--due`, using the existing schedule words | 6, 7 |
| `internal/server/server.go`, `internal/output/` | the notice is sent, see below | 6, 8 |
| `gallery/issue-labels/` new? | the page, its README and its browser test, on 500 public GitHub issues that an agent labelled | 1 |
| `gallery/expense-categories/` new? | the same, on made-up data, with a note on the page that says so | 1 |

## Assumptions to verify before building

- **Notices are not connected today.** `internal/output` can write to Slack and email, but no code calls it. A scheduled notice is only written to the log, in `handleScheduledNotification`.
- `--due` can reuse `internal/schedule/parser.go`. It reads `@weekly:mon` and `@daily:9am` from page text today, and a page's own schedules are refused from a URL.
- The 500 issues come from a project whose license lets us keep a copy. Names and email addresses of people are left out.
- 500 rows reach the server but only 40 reach the browser, so the unseen rows stay unseen.
- A batch that grows while it is reviewed needs a new draw. The page has to say so.
- GLIDE or a like method could let rows picked on purpose count too (tracker item 21). It is not needed here.

## Done when

- [ ] `TestSamplingReviewE2E` serves the 500 rows of each demo and shows 40: 10 by field and 30 at random (new)
- [ ] `TestBoundMatchesExact` checks the bound for every count from 0 to 30 against known values (new)
- [ ] `TestBatchButtonE2E` finds the button off before the sample is done, and off while the number is under the limit (new)
- [ ] `TestBatchLine` reads the checked keys, the random ones, the unseen count and the seed (new)
- [ ] `TestCountsE2E` shows rows by a field and the age of the oldest row (new)
- [ ] `TestDueNotice` moves the clock to Monday, and reads the message a stand-in for Slack received (new)

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- No line claims a person approved a row they never saw.
- A page from a URL may declare a sample. It may not declare a schedule, a channel or a link.
- A failed notice is written to the log and tried again. It never stops the page.

## Not in this milestone

Who checked the sample, under their own name, is F14, in milestone 6.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | Draw in the browser | A reload would give an easier sample |
| 2 | Count all 40 | The 10 were picked because they look wrong, so they say nothing about the rest |
| 3 | A plain percentage | 30 right out of 30 would read as 100% |
| 4 | Warn, and let the person go on | The policy sets the limit, not the person in a hurry |
| 5 | One line per unseen row | It would record approvals nobody gave |
| 6 | Schedules in the page | A shared page could send messages in your name |
| 7 | Clear the decision file | The history would be gone |
| 8 | Put the first rows in the message | Slack and email keep copies of what they are sent |
| 9 | Work out the age from when Tinkerdown first saw the row | It would restart with each run |

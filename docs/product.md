# Tinkerdown: review surfaces for agent work

This is a pivot. Tinkerdown stops being a tool for one-file apps. It turns one Markdown file into a review surface: a live app where a person judges an agent's work. An agent writes the page in the team's house style. Each decision is one JSON line, written to a file, sent to an API or read on request. Tools such as handcar start one. The page holds no commands, so a shared page is safe to run.

## What is wrong today

- **Review is the slow step.** Median review time rose 441.5% in one study ([source](#evidence)).
- **People approve without judging.** Reviewers accepted half of the planted false alerts ([source](#evidence)).
- **Tinkerdown records no decision.** Saving one took four shell commands.
- **Pages are slow to write.** CSS is 36% of the lines in the onefile pages.

## Goal

An agent builds a working review surface from one sentence in under 60 seconds.

| Measure | Today | Goal |
|---|---|---|
| Time to a correct page | 3.4 to 6.7 minutes | under 60 seconds |
| Length of the serve command | 1,600 characters | under 200 |
| Shell commands to save a decision | 4 | 0 |
| Lines of CSS per page | 17 to 68 | 0 |

## Decisions

1. Review surfaces are Tinkerdown's one purpose.
2. A page holds no commands and no file paths.
3. A decision is built in. The page names the verdicts, and a flag names where it goes.
4. Every review surface writes the same decision line.
5. Tinkerdown is a standalone tool first, and a Go library second.
6. The layout puts the evidence beside the claim.
7. A feature that is slow to generate is rebuilt or removed.
8. House style supplies the look. A page carries no CSS.
9. The docs follow the pivot. The repository loses only what nothing uses.
10. A page stays Markdown and HTML, for [six reasons](#why-markdown-and-html).

## Vision and roadmap

People will spend their working time judging what agents did. Each team judges by its own policy.

0. **Reposition.** The docs lead with review surfaces, and unused parts go.
1. **Decide.** A page records a decision with no shell command.
2. **Host.** A tool starts a review surface and reads the decisions.
3. **One minute.** An agent builds a page in under 60 seconds.
4. **Evidence.** A row shows its source, and a reviewer can correct a value.
5. **Volume.** A reviewer checks a sample chosen by risk.
6. **Trust.** A decision names the person at the browser.
7. **Spin-off.** handcar starts review surfaces.

## Settled in review

- **onefile** moves into the Tinkerdown repository, as its gallery.
- **Flags:** `--record` and `--serve-decisions` stay.
- **Field names** of the [decision line](#the-decision-line) stay.
- **Countersign:** a typed name is enough.
- **Removed:** only WASM sources and 21 unused examples. See [the list](#what-the-pivot-removes).

## Risks

- **Medium: more than one purpose.** The desktop app, literate docs and docs site mode stay.
- **High: a page can mislead.** A page from a URL can label the reject button "Approve".
- **High: framing.** Milestone 7 lets one named host tool frame a page.

## For the agent

### When to use it

Use Tinkerdown when no product has a screen for the review. Where a tested workflow exists, such as the refund screen of a payments product, use that workflow.

| Situation | Example |
|---|---|
| **The work is done once** | An agent finds 212 customer accounts that look like duplicates and proposes merging them. Nobody builds a product screen for a job that runs once |
| **The agent is newer than the product** | A team tries an agent for two weeks. The product it works in has no queue for what an agent proposes |
| **The policy belongs to one team** | The team's rule needs evidence the product's screen leaves out, such as the customer's last three tickets beside the claim |
| **The work spans several systems** | An agent proposes deleting 60 unused cloud resources. The evidence is in the bills, the logs and the deploy history, and no one product shows all three |

In each case the page records the decision. The system that owns the work still carries it out, with its own checks.

### User stories

Each story starts with the sentence a person says to their agent.

**A platform lead approves a cloud cleanup.** "Show me the 60 cloud resources the agent wants to delete, with the evidence for each, so I can decide." An agent read the cloud bill, the request logs and the deploy history. It proposes deleting 60 resources that look unused, and it cannot delete one. The job runs once, and no one product shows the bill, the logs and the deploys side by side. The resources come from the company's own `infra` CLI. Each decision goes back to its API, which does the deleting. The agent writes a page with Delete and Keep on each resource and a note box, in the team's house style. Each row shows the three pieces of evidence, and resources in production stand out. This page runs on Tinkerdown today, on 60 sample resources. It rests on decisions 2, 3 and 6.

<img src="assets/product/cleanup-review-phone.png" alt="A cleanup review page on a phone: 58 of 60 resources left to decide, one marked delete, one marked keep, and one in production marked in red" width="300">

**A research editor checks claims.** "Let me check every claim in market-report.md against its source with tinkerdown." Each claim shows beside the passage it cites. The editor marks it supported, not supported or misread. It rests on decisions 3 and 6. This is a mockup.

<img src="assets/product/citation-check-phone.png" alt="Mockup of a citation check on a phone: four claims, each with the quoted source passage under it" width="300">

**A finance controller accepts a batch.** "I can't read all 500 expense categories. Show me a sample I can trust." The page shows 20 of the 500: the 10 the agent was least sure of and 10 at random. The batch button stays off until the sample is done. It also stays off while the share of wrong items is over the policy's limit. Accepting writes one line for the batch. That line lists the 20 rows the controller checked and says 480 were not seen. No line claims a person approved a row they never saw. It rests on decisions 3 and 6. This is a mockup.

<img src="assets/product/sampling-review-phone.png" alt="Mockup of a sampling review on a phone: 14 of 20 left, one wrong so far, and a button to accept all 500 that is still off" width="300">

**An engineering manager reviews a plan in handcar.** "Review the migration plan with handcar." The plan changes 40 database rows, which handcar's page cannot show as rows. handcar's agent writes a review surface for the row changes and starts Tinkerdown. The manager decides there, and handcar reads the decisions. It rests on decisions 4 and 5.

**A compliance lead audits the reviewers.** "Show me who approved what last week, and how fast." One page reads the decision files of every review surface. It shows approvals made in under two seconds. This needs each reviewer's own name and the time each row was shown, which arrive in milestone 6. It rests on decision 4.

### Why Markdown and HTML

A review surface has to be quick for an agent to write and safe for a person to run. Markdown and HTML give both, for six reasons.

| Reason | What it gives |
|---|---|
| **Agents already write both** | No new language to learn. The agent guide teaches the building blocks, not a syntax |
| **A person can read it** | A page reads as a document, top to bottom. A person sees what it shows and asks before they run it. A YAML or JSON description of the same page needs a tool to make sense of |
| **A page is one text file** | A person compares two versions and shares it by a link |
| **Tinkerdown can check a text file** | `serve` refuses a page from a URL that holds a script, an event handler or a command. That check is what makes "a page holds no commands" true |
| **Markdown holds the policy** | The team's rule sits on the page as plain text, beside the work it applies to |
| **HTML takes the house style** | The style draws a table, a button or a form by what it is, so the page needs no CSS |

The two other ways to make a review surface each lose one of these.

| | Tinkerdown page | App code written by an agent | A form described in JSON |
|---|---|---|---|
| An agent writes it with no guide to the format | ✓ | ✓ | ✗ |
| Runs with no build step | ✓ | ✗ | ✓ |
| A tool can check that it holds no commands | ✓ | ✗ | ✓ |
| Holds free text and any layout | ✓ | ✓ | ✗ |
| A person can read it as written | ✓ | ✗ | ✗ |

### How an agent builds a page

Three commands take an agent from a sentence to a checked page. Tinkerdown runs no model: the agent writes, and the commands remove the slow steps.

```sh
# 1. Read the guide that ships in the binary, so it matches this version
tinkerdown guide

# 2. Start a page from building blocks and the real fields of the data
tinkerdown new --allow-exec cleanup-review.md --blocks queue,verdict-bar,counts -- infra unused --json

# 3. Check it against the data: rows, errors and two screenshots
tinkerdown check --allow-exec cleanup-review.md -- infra unused --json
```

| Command | What it gives the agent | Feature |
|---|---|---|
| `guide` | The patterns and one page to copy for each building block | F9 |
| `new` | A page that already runs, with the data's own field names filled in | F22 |
| `check` | The row count, each error with its line, and a screenshot at phone and desktop width | F8 |

The agent edits the page between steps 2 and 3, and repeats step 3 until it passes. `check` ends with a failure code when a block shows no rows or an error, so the agent knows without a browser.

### How a host tool uses it

```mermaid
flowchart LR
  host[Host tool]:::host --> new[tinkerdown new]:::td
  new --> page[Page file]:::td
  page --> check[tinkerdown check]:::td
  check --> serve[tinkerdown serve]:::td
  serve --> person[Reviewer in a browser]:::person
  person --> file[Decision file]:::td
  file --> host
  classDef host fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef td fill:#dcfce7,stroke:#15803d,color:#111
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
```

Whoever starts `serve` passes every command and path as a flag. That is a person, or a host tool a person runs. It is never the page. Tinkerdown checks the page the same way for both.

### The decision line

This is the contract of decision 4. Every review surface appends one line of this shape. The field names are a proposal.

```json
{"surface": "cleanup-review", "page": "sha256:3f2a…", "key": "vol-4c9c9d", "row": "sha256:9c1e…",
 "verdict": "delete", "note": "Volume of a host we removed in May", "edits": {"snapshot_first": "yes"},
 "by": "ines", "shown": "2026-12-24T09:03:41Z", "at": "2026-12-24T09:04:10Z"}
```

| Field | Holds |
|---|---|
| `surface` | the page's title, as a short name |
| `page` | the hash of the page that collected the decision |
| `key` | which row was decided |
| `row` | the hash of the row's values as the reviewer saw them |
| `verdict` | one of the verdicts the page names |
| `note` | what the reviewer typed |
| `edits` | values the reviewer corrected before approving |
| `by` | until milestone 6, the name given with `--operator` when `serve` started. From milestone 6, the name the person at the browser gave |
| `at` | when the reviewer decided |
| `shown` | from milestone 6, when the row first showed on the reviewer's screen. `at` minus `shown` is the time spent |

A batch decision, as in the sampling review, is one line with `"key": "*"`. It adds `checked`, the keys the reviewer saw, and `unseen`, the number of rows they did not see.

The page declares what a decision is. The flag says where it goes:

```yaml
decisions:
  of: queue                      # the list whose rows are decided
  verdicts: [delete, keep]
  note: required
```

```sh
tinkerdown serve --allow-exec cleanup-review.md \
  --record https://infra.example.com/decisions \
  -- infra unused --json
```

The work to judge comes in through a flag too. It comes from a system the team already owns:

| The work comes from | Flag | Status |
|---|---|---|
| A CLI | `-- infra unused --json` | today |
| A file | `--source file:./proposals.jsonl` | today |
| An API | `--source https://infra.example.com/unused` | F23. Today it needs a `.http` file |
| An MCP server | `--source mcp:infra/list_unused` | F23 |

A decision line leaves Tinkerdown in three ways. Whoever starts `serve` turns each one on with a flag, so a page cannot send a decision anywhere.

| Way | Flag | What happens |
|---|---|---|
| A file | `--record ./decisions.jsonl` | Tinkerdown appends the line to the file |
| An API | `--record https://api.example.com/decisions` | Tinkerdown sends the line as a JSON `POST`, and shows a failed send on the page |
| On request | `--serve-decisions` | A tool reads all lines as JSON from `/decisions.json` on the page's address |

`--record` can be given more than once. A token for the API comes from the environment of whoever starts `serve`, never from the page.

### Review surfaces to build

A review surface differs by what the reviewer judges. handcar covers the first row today.

The milestones build four of these as working examples: the approval queue, the citation check, the sampling review and the row diff. The roadmap does not build the others. The last column says which milestone gives an agent the features to build each one on request.

| What is judged | Review surface | The reviewer decides | Possible after |
|---|---|---|---|
| A document, a diff, a page or an image | Conversation on the work (handcar) | What to change, by comment | today, in handcar |
| An action before it runs | Approval queue | Approve or deny each one. Correct a value from milestone 4 | milestone 1, built as an example |
| A batch of small decisions | Sampling review | Accept or reject the batch from a sample | milestone 5, built as an example |
| A claim and its source | Citation check | Supported, not supported or misread | milestone 4, built as an example |
| The steps an agent took | Step review | Whether each step was the right one | milestone 1 |
| Two answers that differ | Tie-break | Which answer stands, and why | milestone 4 |
| What the agent left undecided | Exceptions inbox | The answer, with what the agent tried | milestone 1 |
| A change to data | Row diff | Accept each changed row | milestone 4, built as an example in milestone 7 |
| A case against a policy | Clause check | Met, not met or not applicable, per clause | milestone 1 |
| A plan and its cost | Pre-flight | Go or stop, before the agent starts | milestone 1 |
| A value read from a scan | Field check | Right or wrong, beside the region it came from | milestone 4 |
| A first reviewer's decision | Countersign | Agree or overrule, for items over a limit | milestone 6 |
| The reviewers | Review of review | Who approves too fast or too often | milestone 6 |

### Building blocks

A review surface is a few building blocks put together. An agent picks blocks by name, and the house style draws them. Each block works alone, so an agent can combine them into a review surface this document does not list.

| Building block | What the reviewer gets | Status |
|---|---|---|
| **Queue** | The rows to judge, kept current as the work arrives | today |
| **Filter and tabs** | The rows narrowed by a search or a field | today |
| **Detail pane** | More about the row they clicked | today, with CSS by hand |
| **Task list** | Tasks to tick, edit or add, saved to the file | today |
| **Diagram** | The steps or the flow as a drawing | today |
| **Verdict bar** | The verdict buttons and a note box | F1, F3 |
| **Decision badge** | The latest decision, shown on its row | F2 |
| **Evidence pane** | The source passage or image region beside the row | F10 |
| **Before and after** | What changed in a value or a row | F10 |
| **Editable value** | A value they correct before they approve | F11 |
| **Sample** | Some of the rows, chosen by risk or at random | F12 |
| **Counts** | Rows by field, and the age of the oldest one | F13 |
| **Name and countersign** | Who decided, and a second person for rows over a limit | F14, F15 |
| **Notice** | A message with a link when a review comes due | F21 |

Three examples show how blocks combine. The third is in no table above.

| Review surface | Building blocks |
|---|---|
| Citation check | Queue, evidence pane, verdict bar |
| Row diff | Queue, before and after, verdict bar, counts |
| A weekly spot check of prices an agent set | Notice, sample, editable value, verdict bar |

A new block is added when two review surfaces need the same thing and no existing blocks give it.

### What the pivot changes

Milestone 0 changes four things: the docs, the repository, the features that are slow to generate, and where onefile lives. Nothing below is removed until this document is approved.

#### Docs to rewrite

Every doc below still presents Tinkerdown as a tool for throwaway internal apps.

| Doc | Change |
|---|---|
| `README.md` | Lead with a review surface and the cleanup screenshot. Drop "Internal UIs cheap enough to throw away" and the v0.4.x banner |
| `docs/llms.txt`, `docs/llm-system-prompt.md`, `docs/guides/ai-generation.md` | Teach an agent to write a review surface first |
| `skills/tinkerdown`, `skills/tinkerdown-save` | The generator skill writes review surfaces. Its house style part stays |
| `docs/getting-started/` | The quickstart builds an approval queue |
| `docs/guides/auto-rendering.md` | Stays, and shows a task list under review |
| `docs/guides/progressive-complexity.md`, `literate-docs.md` | Stay, and move below the review surface guides |
| `docs/sources/wasm.md` | Removed with WASM sources |
| `docs/reference/` | Stay, and lose the entries of removed features |
| The templates of `tinkerdown new` | Replaced by building blocks (F22) |
| `AGENTS.md` in onefile | Moves into the Tinkerdown repository with the apps. Its patterns table leads with decide, evidence and sample. `tinkerdown guide` prints it (F9) |

#### What the pivot removes

The review settled this list. Only two lines remove anything: WASM sources and the unused examples.

| Area | Size today | Outcome | Reason |
|---|---|---|---|
| Stream and merge sources, source flags, pages from a URL | 2,489 lines in `internal/stream` | keep | Every review surface is built from these |
| File, command, `.sql` and `.http` sources | part of `internal/source` | keep | They feed the work to be judged |
| House style: design tokens and a style guide file | in `tinkerdown.yaml` and the generator skill | keep, and extend | Decision 8 rests on it |
| `validate`, the skills, `pkg/embedded` | 216 lines in `pkg/embedded` | keep | Agents and host tools use them |
| The `pii-access-approval` example | used by 5 tests | keep | It is already a review surface |
| Desktop app | 584 lines of Go in `desktop/`, with its own release workflow | keep | It opens a page with no terminal, which suits a reviewer |
| Schedules, with Slack and email notices | 1,828 lines in `internal/schedule`, 453 in `internal/output` | keep, and rebuild | A review comes due on a schedule and the reviewer is told. See F21 |
| WASM sources | 270 lines in `internal/wasm`, plus the wazero dependency | remove | It runs a compiled module as a source. An agent cannot write one in a minute |
| Task lists and tables made from plain Markdown | `auto_tasks.go`, `auto_tables.go` | keep | A reviewer checks and edits an agent's task list. The edit is saved to the file |
| Literate docs, show-source and presentation mode | 815 lines in `internal/include` | keep | Settled in review |
| Docs site mode | 619 lines in `internal/site`, used by 4 tests | keep | Settled in review |
| Mermaid diagrams | 136 lines in `internal/diagrams` | keep | The diagram is a [building block](#building-blocks) |
| SQLite, Postgres, REST and GraphQL sources | part of `internal/source` | keep | A review surface reads rows straight from a database or an API. They work only in your own config file, never in a page from a URL |
| `tinkerdown new` | one command, 12 app templates | rebuild | It starts a review surface from building blocks (F22) |
| `tinkerdown build` | one command | keep | Settled in review |
| Examples | 39 folders, 21 used by no test | remove the 21, then sort the rest | Most show features that go |
| The onefile repository | 7 apps, their READMEs, plans and browser tests | move in, as `gallery/` | One repository holds the tool, its agent guide and its gallery, so they cannot drift apart. The audit found three Tinkerdown versions named across onefile's docs |

#### onefile moves in

onefile becomes the `gallery/` folder of the Tinkerdown repository. Review surfaces are added there, beside the seven apps.

| What | After the move |
|---|---|
| The seven apps | `gallery/logs`, `gallery/ci` and so on, each still one `index.md` |
| The address a person types | `github.com/livetemplate/tinkerdown/gallery/logs` |
| Old addresses | Keep working: the onefile repository is archived, not deleted, with a note that points here |
| The browser tests | Run in Tinkerdown's own test run, against the code in the same commit |
| The agent guide | One file, in the Tinkerdown repository |
| Git history | Kept, by merging the onefile history in |

#### What is slow to generate

Decision 7 applies to these. Each cost an agent time in the two timed builds, or costs lines in every page.

| Slow today | Evidence | Rebuild or remove |
|---|---|---|
| CSS in every page | 312 of 876 lines in the onefile pages. 48 of 149 in the cleanup page | Rebuild: building blocks, F18 |
| Showing or hiding a part of a row by CSS class | The agent guide lists it as a pitfall | Rebuild: building blocks, F18 |
| Layout rules that reach into Tinkerdown's own class names | Five of seven onefile pages have them | Rebuild: the detail pane is a building block |
| A shell program inside a quoted flag | About 20 seconds lost in each build | Remove the need: F1 and F2 |
| Two lists and two flags for approve and reject | About 60 seconds lost in one build | Rebuild: F3 |
| Checking the page in a browser by hand | 20 to 45 seconds in each build | Rebuild: F8 |
| Go template code in a page | Not measured | Keep it for what building blocks cannot do |

### Features

Milestones point at these features. The features do not change when a milestone moves.

- **F1 Record.** A page declares its verdicts, and `--record` names where decision lines go: a file or an API address.
- **F20 Decisions on request.** With `--serve-decisions`, a tool reads the decision lines as JSON from the page's address.
- **F2 Decision on the row.** The latest decision for a row shows on that row as fields, with no second command.
- **F3 Row values from a form.** A button inside a form sends the row's key and which button was pressed. Today both are dropped.
- **F4 Errors that stay.** A refused click shows its reason until the next click ([#359](https://github.com/livetemplate/tinkerdown/issues/359)).
- **F5 Start line.** `serve` prints one fixed line with the address, for a host tool to read.
- **F6 Done signal.** The reviewer ends the review, and the host tool learns it the same way it gets decisions.
- **F7 Free port and real version.** `serve` picks a free port, and `version` prints a version on a source build.
- **F8 Check with data.** `tinkerdown check` renders a page against its sources. It reports rows, errors and screenshots, and fails when a block is empty or in error.
- **F9 Guide for review surfaces.** `tinkerdown guide` prints the agent guide for the installed version. It leads with the building blocks, each with a page to copy.
- **F23 Work from an API or an MCP server.** A `--source` flag takes an API address or an MCP tool. The flag names it, never the page.
- **F22 Start from blocks.** `tinkerdown new` writes a running page from named building blocks and the fields of the real data.
- **F10 Evidence beside the row.** A row shows a source passage or an image region next to it.
- **F11 Correct, then approve.** A reviewer changes a value, and the decision line keeps both.
- **F12 Sample by risk.** A page shows some of the rows, chosen by a field or at random.
- **F13 Counts by field.** A block counts rows by a field, for progress and the age of the oldest item.
- **F14 Who is at the browser.** The page asks each person for their name once, and a decision carries it. The name is typed, not proven: there is no account. A host tool that knows the person passes the name in place of the question.
- **F15 Countersign.** A row over a limit needs a second person's decision. A typed name is enough, and the decision line says the name was typed.
- **F16 Inside a host page.** A host tool shows a review surface in its own page. Tinkerdown forbids all framing today, which stops another site from hiding a page under its own buttons. F16 keeps that as the default. A flag names the one address allowed to frame the page.
- **F18 Building blocks.** A page names its [building blocks](#building-blocks), and the house style draws them. The page holds no CSS.
- **F19 House style on any page.** The team's tokens and style guide apply to every page, also one from a URL.
- **F21 Scheduled reviews.** A review comes due on a schedule, such as a weekly access review. Tinkerdown tells the reviewer by Slack or email with a link. Whoever starts `serve` sets the schedule and the address, never the page.
- **F17 Time on a row.** A decision line records when the row first showed, so a review of review can measure speed.

### Milestones

Each milestone is done when its check passes in a real browser.

| # | Milestone | Features | Done when | Status |
|---|---|---|---|---|
| 0 | Reposition | the three lists in [What the pivot changes](#what-the-pivot-changes) | The README leads with a review surface, the accepted removals are done, and all tests pass | not started |
| 1 | Decide | F1, F2, F3, F4 | Saving a decision runs no command. The cleanup page, fed by a file, needs no `--allow-exec` and a command under 200 characters | not started |
| 2 | Host | F5, F6, F7, F20, F23 | A script starts a page, reads the address, and stops when the reviewer is done | not started |
| 3 | One minute | F8, F9, F18, F19, F22 | A fresh agent builds the cleanup page in under 60 seconds, three runs in a row | not started |
| 4 | Evidence | F10, F11 | The citation check and a corrected cleanup row both work as real pages | not started |
| 5 | Volume | F12, F13, F21 | The sampling review works on 500 rows | not started |
| 6 | Trust | F14, F15, F17 | Two people decide on one page under their own names, and one countersigns | not started |
| 7 | Spin-off | F16 | handcar starts a row diff from a plan review and reads its decisions | not started |

### What exists today

Checked against Tinkerdown v0.12.5 on 2026-12-24.

| Exists | Missing |
|---|---|
| One-file pages that hold no commands | A recorded decision (F1, F2) |
| A check that refuses an unsafe page from a URL | A row's key from a button inside a form (F3) |
| A hash pin for a shared page | A start line and a done signal for host tools (F5, F6) |
| Typed values from a form, and values checked against rows | A check that runs a page against data (F8) |
| `--operator`, the name of whoever started `serve` | The name of the person at the browser (F14) |
| `validate`, which checks a page's syntax | Counts by field, sampling, evidence beside a row (F10 to F13) |
| A Go package, `pkg/embedded`, that serves pages | Framing: `X-Frame-Options: DENY` blocks it (F16) |
| House style: design tokens and a style guide file in `tinkerdown.yaml` | Building blocks, so a page needs no CSS (F18) |

### Compared with annotation queues

LangSmith's annotation queues are the closest existing tool. They hand a person agent runs to give feedback on.

| | Tinkerdown today | Tinkerdown after milestone 5 | LangSmith annotation queues |
|---|---|---|---|
| Records a decision with a name and a time | ✗ | ✓ (the name of whoever started `serve`) | ✓ |
| The screen is made for the task | ✓ | ✓ | ✓ |
| Judges any work, not only agent runs | ✓ | ✓ | ✗ |
| Runs on the reviewer's machine with no account | ✓ | ✓ | ✗ |
| Decisions go to a plain file or an API of your own | ✗ | ✓ | ✗ |
| A shared page cannot run a command by itself | ✓ | ✓ | does not apply |

### Evidence

Each source below was opened and checked on 2026-12-24.

| Claim | Source | Note |
|---|---|---|
| Median review time up 441.5% among 22,000 developers | [Addy Osmani, Agentic Code Review](https://addyosmani.com/blog/agentic-code-review/), citing [Faros AI](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways) | Second-hand |
| AI changes carried about 1.7 times more issues, 470 pull requests | Same post, citing [CodeRabbit](https://www.businesswire.com/news/home/20251217666881/en/CodeRabbits-State-of-AI-vs-Human-Code-Generation-Report-Finds-That-AI-Written-Code-Produces-1.7x-More-Issues-Than-Human-Code) | Second-hand |
| Reviewers accepted 50% of false alerts put in on purpose | [ZenML summary of a Duolingo talk](https://www.zenml.io/llmops-database/designing-human-ai-interaction-for-critical-decision-making-in-high-stakes-testing) | Second-hand: the talk was not watched |
| Watch the age of the oldest item, and review candidates, not actions | [WorkOS, Curating queues beats approving actions](https://workos.com/blog/curating-queues-beats-approving-actions) | One team's practice |
| High-risk AI systems need interface tools for human oversight | [EU AI Act, Article 14](https://artificialintelligenceact.eu/article/14/), paragraph 1 | Applies from 2 December 2027 for Annex III systems |
| The person must stay aware of over-reliance on the output | Same article, paragraph 4(b) | |
| Annotation queues attach feedback to runs or threads, in LangSmith Cloud or self-hosted | [LangSmith docs](https://docs.langchain.com/langsmith/annotation-queues) | |
| Build times of 3.4 and 6.7 minutes, and the 1,600-character command | Two timed agent builds on 2026-12-24, in the onefile audit | Two runs only |

### Open questions, assumptions and risks

| # | Item | Kind | Severity | Status |
|---|---|---|---|---|
| 1 | Does onefile become the gallery of review surfaces? | question | high | settled: it moves into the Tinkerdown repository as the gallery, and its 20 planned tools are dropped |
| 2 | Are `--record` and `--serve-decisions` the right flags? | question | high | settled: yes |
| 3 | Does issue [#282](https://github.com/livetemplate/tinkerdown/issues/282), comments on rendered Markdown, move to handcar? | question | medium | open |
| 4 | A page from a URL can mislead with its labels | risk | high | partly covered by the page hash |
| 5 | Generated review surfaces look alike, more so with one house style | risk | medium | open, milestone 4 |
| 6 | A page that declares decisions still passes the check for pages from a URL | assumption | high | not checked |
| 7 | A followed `.jsonl` file gives one row per line with its fields | assumption | medium | not checked |
| 8 | 60 seconds is reachable with a check command and a better guide | assumption | medium | not checked, two runs measured |
| 9 | New issues for F1 to F16 are not filed yet | follow-up | low | waits for approval of this document |
| 10 | Is a typed name enough to countersign? | question | high | settled: yes, and a host tool passes the name when it knows the person |
| 11 | F16 loosens the rule that forbids framing | risk | high | open: default stays forbidden, one named address allowed |
| 12 | Are the decision line's field names right? | question | high | settled: yes |
| 13 | Which parts of the repository go? | question | high | settled: WASM sources and 21 unused examples |
| 14 | The desktop app, literate docs and docs site mode stay, so the README can drift back to several purposes | risk | medium | open: the README leads with review surfaces only |
| 15 | House style reaches a page served from a URL | assumption | medium | not checked |
| 16 | Does Go template code stay in a page? | question | medium | settled: yes, for what building blocks cannot do |

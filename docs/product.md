# Tinkerdown: instant review surfaces that teach agents your standards and taste

Agents do more and more of a team's work, and people decide whether it is good. Tinkerdown gives each of those decisions a page, and turns the decisions into rules that the next agent follows. An agent writes the page in under 60 seconds, from one sentence and in the team's house style. The reviewer sees the evidence beside each item, decides, and says why. Tinkerdown saves every decision as the same standard record, which other tools can read from a file or an API. An agent then proposes rules from what people corrected, and a person accepts the ones that are right. A page someone shares with you cannot run programs on your computer. Only the person who starts Tinkerdown chooses what runs.

## Why not let the agent write the page from scratch

An agent can already write a review page by itself, and for a single look at some data that works well. A team that acts on its reviews needs three more things. The page must not bias the reviewer towards one decision. And every review must save its decisions as the same standard record, so a script, a CI job or the next agent can read any of them. The third is that the reviews add up: what people correct today has to reach the agent that does the work tomorrow.

A page written from scratch can mislead the reviewer through its design or its labels. In one study of web shop parts written by AI models, more than half had a deceptive design, most often colour used to steer a choice ([source](#evidence)). A review page does the same when Approve is a bright button and Reject is a grey one, or when a button says one thing and saves another.

With a house style, the team decides once how its reviews look. Tinkerdown refuses a page with a look of its own. All verdict buttons look alike, and each shows the exact word that gets saved. A reviewer who has used one page knows how to use the next.

An agent can still write something false in a text or a value. To help the reviewer notice, each item shows its source, and a team can mix in [test items](#what-makes-a-reviewer-more-accurate).

Tinkerdown also saves every decision as [the same record](#the-decision-line): what was decided, by whom, when and why. A script that deletes the approved resources can read the record of any review, and a team can search all its reviews together. Each page written from scratch makes up its own format, so every script has to be written again for it. In our test, one page saved `approved` and another saved `approve`.

The shared record is also what lets a team teach its agents. Tinkerdown finds the corrections people make again and again, across all reviews. An agent proposes a rule for each, and a person accepts it. A page written from scratch ends with its own review, so the team makes the same correction next week.

Building the page takes under 60 seconds, which is faster than writing one from scratch. The agent writes [about 20 lines](milestones/3-one-minute.md#user-story) that name the building blocks, the fields and the team's policy. In [a test of the same review](milestones/from-scratch-test/README.md), an agent that wrote the page from scratch needed about 3.5 minutes. It wrote about 350 lines, because the page needed its own server, save format and layout.

## Who it is for

Tinkerdown is for people who have to approve an agent's work, and whose tools have no screen for that review.

For example, an agent proposes deleting 60 unused cloud resources, and a platform lead has to decide on each one. The evidence is spread over the bill, the request logs and the deploy history, so the lead would have to open three tools for each resource. The agent builds one page that shows all three, and the lead decides there:

<img src="assets/product/cleanup-review-phone.png" alt="A cleanup review page: 58 of 60 resources left to decide, one marked delete, one marked keep, and one in production marked in red" width="300">

Other teams get to the same point in other ways. Some jobs run once, such as merging hundreds of duplicate customer accounts, and a screen for one job is not worth building. Some agents are new, and the product they work in cannot show what they propose. And some teams have a policy that asks for evidence the product's screen leaves out.

[The user stories](user-stories.md) follow three groups of people through such reviews:

- **Teams with an agent of their own.** A research editor checks claims, a finance controller accepts a batch from a sample, and a compliance lead audits who approved what. An engineering manager starts a review from inside handcar.
- **People who evaluate agents.** They overrule a wrong score from Harbor, or correct a tool call in Inspect AI before it runs. They clear waiting runs from LangGraph, CrewAI and the OpenAI Agents SDK in one place. They ask an outside expert to rate answers kept in Langfuse or Arize Phoenix.
- **Security teams.** They decide which findings matter, and save each decision with its reason. The findings come from scanners such as Trivy, Grype and Gitleaks, or from Anthropic's security review action.

If a product already has a tested screen for the job, use that one. For example, a developer reviews an ordinary code change in a GitHub pull request, and a security team that runs Dependency-Track rules on its findings there.

Tinkerdown records the decision, and the system that owns the work carries it out.

## Vision and roadmap

### Vision

Agents do the work, and people direct it. A person says what is right, what is safe and what is good enough to carry the team's name. Tinkerdown gives every such decision a page made for it, and keeps the answer. Each answer teaches the next agent what the team wants, so the work that comes to the next review is closer to it:

```mermaid
flowchart LR
  work[Agent does the work]:::agent --> review[Person reviews it on one page]:::person
  review --> decide[Person decides and says why]:::person
  decide --> learn[Agent proposes rules, a person accepts them]:::learn
  learn --> work
  classDef agent fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
  classDef learn fill:#dcfce7,stroke:#15803d,color:#111
```

These are the problems it solves:

**People approve without judging.** As agents do more, review takes more time. In one study of software teams, the median review time rose more than fivefold. In one company's test, reviewers accepted half of the false alerts planted to check them ([sources](#evidence)). A Tinkerdown page puts the evidence beside each item. The review ends with a short quiz about the items the reviewer decided. It shows them what they missed, and helps them remember what they chose and why.

**Taste is subjective, so a person has to choose.** Which headline sounds like the company? Which of two screens feels calmer? An agent can offer versions, but the choice belongs to the team. In one test, experts picked the best and the worst image correctly in 69% of tasks, and the best AI model in 27%. Work made with AI ideas also grows more alike ([sources](#evidence)). In Tinkerdown a person puts versions side by side, picks one and says why. Those picks become the team's written taste, which an agent reads before it makes the next version.

**Each reviewer persona needs a different page.** A finance controller checks a batch of expenses against the accounting rules. A security engineer wants the line of code behind a finding. A lawyer reads an answer beside the contract clause, and an art director compares two posters. Many of these reviews happen once. The agent that did the work builds the page in under a minute, in the style the team already knows.

**Teams make the same correction again and again.** Each decision names who decided, when, and what they were shown. After some months, a team can see which approvals went wrong and who approves too fast, and can change its policy. Tinkerdown uses the same record to improve the next review. It collects the corrections, the picks and the missed errors, and an agent turns them into proposed rules. A person accepts or rejects each rule, and the next agent reads the accepted ones before it starts its work.

Tinkerdown supplies the page and the record of decisions. It works alone, and tools such as handcar build on it. It runs no AI model, and it does not carry out the work it shows.

### Goal

The goal is that agents' work meets the team's standards and taste, and needs fewer corrections with each review. Tinkerdown measures four things:

1. **Corrections stop coming back.** After a team accepts a rule, does a person still have to make the same correction? The measure is the share of rules after which they do not.
2. **Reviewers catch the errors.** Test items measure this. They are items with a known error, mixed in with the real ones, and the measure is the share that reviewers catch.
3. **Reviewers know what they decided.** The quiz at the end of a review measures this, as the share of questions answered correctly.
4. **The page is ready in under 60 seconds.** A [benchmark](#the-benchmark) measures the time from one sentence to a correct page. It covers a set of different reviews, and the agent starts with only Tinkerdown's own guide.

The first real reviews set the targets for the first three.

An [insights page](#features) shows these numbers week by week. It also shows how much work people accept unchanged, always beside the share of errors they catch. If people accept more and catch less, they have stopped looking. Where a team has a result for an item, such as the clicks on one headline, the page shows it beside the decision. It does not show company numbers such as revenue, because those change for many other reasons.

A review page alone does not make people more accurate. In one study, people looked for errors in an agent's work. A new screen helped them find errors faster and feel more confident, but their final answers were about as accurate as before ([source](#what-others-have-studied)). So Tinkerdown also does three other things:

- **Proof.** Each item shows its source, so the reviewer can check it quickly.
- **Own judgement first.** On a risky item, the page can hide the agent's advice until the reviewer has picked.
- **Feedback.** Test items and the quiz show the reviewer what they missed.

Speed matters most when somebody is waiting. Agents often finish their work overnight, and then the page is ready before anyone looks at it. But a reviewer who already has the page open may ask for a change, such as "show me the last deploy too". They wait until the agent has made it.

A fast build also costs less. One refund review cost about $2.60 in tokens with a top model, and half of what the agent wrote went on checking and fixing the page ([source](#evidence)). If the agent has less to write, each page takes less time and less money.

### Roadmap

Each stage needs the one before it.

1. **Get one review right.** A person decides on a page that shows every item, and each decision is saved. This comes first because v0.12.5 cuts off a long list with no warning. *Milestones 0 and 1.*
2. **Close the loop once.** One corrected item becomes one rule, and the next agent follows it. Any tool can start a review and read the answers. This tests the main promise before the rest is built. *Milestone 2.*
3. **Make it instant.** An agent builds the page in under 60 seconds, in the team's style. *Milestone 3.*
4. **Handle harder judgements.** A reviewer checks a claim against its source, corrects a value, or judges 500 items from a sample. A second person can sign off without seeing the first answer. The review ends with a quiz, and the team sees how many errors its reviewers catch. *Milestones 4, 5 and 6.*
5. **Open reviews inside other tools.** A review opens inside handcar. Known tools, such as Trivy and Harbor, get ready pages. *Milestone 7.*
6. **Learn from every review.** Picks, reasons, missed errors and later results become rules too, for the team's policy, style and taste. An insights page shows whether the rules work. *Milestone 8.*

[The milestones](#milestones) below list the features and the check for each one.

## How it works

### Decisions

1. Review surfaces are Tinkerdown's one purpose, and each review teaches the next agent.
2. A page cannot name a program to run or a file to open. The person who starts Tinkerdown names both.
3. A decision is built in. The page names the verdicts, and a flag names where it goes.
4. Every review surface writes the same decision line.
5. Tinkerdown is a standalone tool first, and a Go library second.
6. The layout puts the evidence beside the claim.
7. A feature that is slow to generate is rebuilt or removed.
8. House style supplies the look. A page that takes decisions cannot have CSS of its own. A team sets the style [once, in one file](#how-a-team-sets-its-house-style).
9. The docs follow the pivot. The repository loses only what nothing uses.
10. A page stays Markdown and HTML, for [six reasons](#why-markdown-and-html).

### Why Markdown and HTML

A review surface has to be quick for an agent to write and safe for a person to run. Markdown and HTML give both, for six reasons.

| Reason | What it gives |
|---|---|
| **Familiarity** | Agents already write both, so there is no new language to learn. The agent guide teaches the building blocks, not a syntax |
| **Readability** | A page reads as a document, top to bottom. A person sees what it shows and asks before they run it. A YAML or JSON description of the same page needs a tool to make sense of |
| **Shareability** | A page is one text file. A person compares two versions and shares it by a link |
| **Security** | Tinkerdown can check a text file. `serve` refuses a page from a URL if it contains a script, an event handler or a command. That check is why a shared page cannot run programs on your computer |
| **Transparency** | The policy is part of the page. The team's rule sits on the page as plain text, beside the work it applies to |
| **Consistency** | HTML takes the house style. The style draws a table, a button or a form by what it is, so the page needs no CSS |

Every other format loses at least one of these. A format that is code cannot be checked for commands. A format that is data can be checked, but it can only show the parts its schema names, and a person needs a tool to read it.

| Format | An agent writes it with no guide | Runs with no build step | A tool can check that it runs no programs | Allows free text and any layout | A person can read it as written |
|---|---|---|---|---|---|
| **Tinkerdown page**: Markdown and HTML | ✓ | ✓ | ✓ | ✓ | ✓ |
| **App code**, such as React | ✓ | ✗ | ✗ | ✓ | ✗ |
| **A Python script**, such as Streamlit or a notebook | ✓ | ✓ | ✗ | ✓ | ✗ |
| **Markdown with components**, such as MDX | ✓ | ✗ | ✗ | ✓ | ✓ |
| **A JSON format for interfaces**, such as A2UI or Adaptive Cards | ✗ | ✓ | ✓ | ✗ | ✗ |
| **A YAML file for a low-code tool** | ✗ | ✓ | ✓ | ✗ | ✗ |

### How an agent builds a page

An agent builds and checks a page with two commands:

```sh
# 1. Write a page from the real fields of the data, and print a short guide to edit it
tinkerdown new --allow-exec cleanup-review.md -- infra unused --json

# 2. Check it against the data: rows, errors and two screenshots
tinkerdown check --allow-exec cleanup-review.md -- infra unused --json
```

| Command | What it gives the agent | Feature |
|---|---|---|
| `new` | A page that already runs, with the data's own field names filled in. Then a short guide: how to edit the page, the other building blocks, and the team's rules | F22, F9 |
| `check` | The row count, each error with its line, and a screenshot at phone and desktop width | F8 |

The page starts with a queue and a verdict bar. The agent edits it between the two steps, for example to add a detail pane, and repeats `check` until it passes. `check` ends with a failure code when a block shows no rows or an error, so the agent knows without a browser. `tinkerdown guide` prints the full guide, with a page to copy for each building block, for a review that needs more.

### How a host tool uses it

A host tool is a program that starts Tinkerdown for its own user and reads the decisions back. handcar is one: its agent writes a page, and handcar starts `serve`. A CI job or a chat assistant can be one too.

```mermaid
flowchart LR
  host[Host tool]:::host --> new[tinkerdown new, with a short guide]:::td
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

Whoever starts `serve` passes every command and path as a flag. That is a person, or a host tool a person runs. A page cannot pass one. Tinkerdown checks the page the same way for both.

Any tool that can run a command and read a file can be a host tool. It does four things:

| Step | The host tool does | It gets back |
|---|---|---|
| 1 | has its agent run `tinkerdown new`, edit the page, and run `tinkerdown check` | a pass, or the errors |
| 2 | runs `tinkerdown serve` with the work and `--record` as flags | one start line with the address (F5) |
| 3 | gives the address to its user | nothing |
| 4 | reads the decision lines from the file, the API or `/decisions.json` | each decision, and a done signal (F6) |

These kinds of tools are worth looking into beyond handcar. None is checked against the tool yet, and which comes first is item 19 in the tracker.

| Kind | Examples | How it would start a review |
|---|---|---|
| **Coding agents** | Claude Code, Codex, Cursor | a skill, or Tinkerdown as an MCP server (F25) |
| **Agent frameworks with a human step** | LangGraph, n8n | the step starts `serve` and waits for the done signal |
| **CI** | GitHub Actions | a job starts `serve`, and passes or fails on the decisions |
| **Chat** | Slack | a message has the link, as a scheduled review does (F21) |
| **Evaluation tools** | Harbor, Inspect AI | a page reads the finished runs, and a person confirms or overrules each score |
| **Security scanners** | Trivy, Grype, Gitleaks | a page reads the findings, and the decisions become a VEX file or the tool's ignore file |
| **Agent runtimes in the terminal** | herdr | a plugin adds a "Review" action that starts `serve`, opens the page, and sends the decision back to the agent's pane |

Harbor is the proposed first tool after handcar, because the [benchmark](#the-benchmark) already uses it. Harbor keeps each run as files in a `jobs` folder, and its viewer records no answer from a person. A gallery page reads that folder as its work. The reviewer confirms or overrules each score, and the decisions go to a file beside the job. The file and field names are read in Harbor's code. No page has read a real run yet.

### The decision line

Every review surface saves each decision as one line in this format, which is decision 4. The field names are settled, except `tags` and `random`, which are proposals.

```json
{"surface": "cleanup-review", "page": "sha256:3f2a…", "key": "vol-4c9c9d", "row": "sha256:9c1e…",
 "verdict": "delete", "tags": ["no owner"], "note": "Volume of a host we removed in May", "edits": {"snapshot_first": "yes"},
 "by": "ines", "shown": "2026-12-24T09:03:41Z", "at": "2026-12-24T09:04:10Z"}
```

| Field | What it says |
|---|---|
| `surface` | the page's title, as a short name |
| `page` | the hash of the page that collected the decision |
| `key` | which row was decided |
| `row` | the hash of the row's values as the reviewer saw them |
| `verdict` | one of the verdicts the page names |
| `tags` | the reasons the reviewer tapped, from the list the page names (F30) |
| `note` | what the reviewer typed |
| `edits` | values the reviewer corrected before approving |
| `first` | the verdict picked before the agent's advice showed (F35) |
| `by` | the name the person at the browser gave. Before milestone 6, the name given with `--operator` |
| `at` | when the reviewer decided |
| `shown` | when the row first showed on the reviewer's screen (F17). `at` minus `shown` is the time spent |

A batch decision, as in the sampling review, is one line with `"key": "*"`. It adds `checked`, the keys the reviewer saw, `random`, the keys among them that were picked at random, and `unseen`, the number of rows they did not see.

The page declares what a decision is. The flag says where it goes:

```yaml
decisions:
  of: queue                      # the list whose rows are decided
  verdicts: [delete, keep]
  tags: [no owner, no traffic, still billed]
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
| A JSON or SARIF document | `--source file:./trivy.json`, with the list inside it named | F32. Today a flag reads one row per line |

A decision line leaves Tinkerdown in three ways. Whoever starts `serve` turns each one on with a flag, so a page cannot send a decision anywhere.

| Way | Flag | What happens |
|---|---|---|
| A file | `--record ./decisions.jsonl` | Tinkerdown appends the line to the file |
| An API | `--record https://api.example.com/decisions` | Tinkerdown sends the line as a JSON `POST`, and shows a failed send on the page |
| On request | `--serve-decisions` | A tool reads all lines as JSON from `/decisions.json` on the page's address |

`--record` can be given more than once. A token for the API comes from the environment of whoever starts `serve`.

### Review surfaces to build

A review surface differs by what the reviewer judges. Tinkerdown covers every row itself. handcar already does the first row, and Tinkerdown builds it too, so handcar can use it later.

The last column says which milestone gives an agent the features to build each one on request. [The demos](milestones/tracker.md#demos) cover six of them.

| What is judged | Review surface | The reviewer decides | Possible after |
|---|---|---|---|
| A document, a diff, a page or an image | Conversation on the work | What to change, by comment | milestone 4 (F27) |
| An action before it runs | Approval queue | Approve or deny each one. Correct a value from milestone 4 | milestone 1 |
| A batch of small decisions | Sampling review | Accept or reject the batch from a sample | milestone 5 |
| A claim and its source | Citation check | Supported, not supported or misread | milestone 4 |
| The steps an agent took | Step review | Whether each step was the right one | milestone 1 |
| Two answers that differ | Tie-break | Which answer stands, and why | milestone 4 (F29) |
| What the agent left undecided | Exceptions inbox | The answer, with what the agent tried | milestone 1 |
| A change to data | Row diff | Accept each changed row | milestone 4 |
| A finding from a scanner | Finding triage | Real or not, with a reason | milestone 1, with reasons from milestone 4 (F30) |
| A case against a policy | Clause check | Met, not met or not applicable, per clause | milestone 1 |
| A plan and its cost | Pre-flight | Go or stop, before the agent starts | milestone 1 |
| A value read from a scan | Field check | Right or wrong, beside the region it came from | milestone 4 |
| A first reviewer's decision | Countersign | Agree or overrule, for items over a limit | milestone 6 |
| The reviewers | Review of review | Who approves too fast or too often, and which approvals went wrong | milestone 6 (F31) |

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
| **Comment** | A note on a line, a passage or a region of an image | F27 |
| **Pick A or B** | Two answers side by side, and one tap for the better one | F29 |
| **Reason tags** | Reasons to tap, so a script can count why | F30 |
| **Outcome** | What happened after an earlier decision, shown on its row | F31 |
| **Sample** | Some of the rows, chosen by risk or at random | F12 |
| **Counts** | Rows by field, and the age of the oldest one | F13 |
| **Name and countersign** | Who decided, and a second person for rows over a limit | F14, F15 |
| **Advice after the pick** | The agent's reason, shown once they have picked | F35 |
| **Test item result** | Whether they caught a planted error, and how many so far | F34 |
| **Closing quiz** | A few questions about what they decided | F36 |
| **Notice** | A message with a link when a review comes due | F21 |

Three examples show how blocks combine:

| Review surface | Building blocks |
|---|---|
| Citation check | Queue, evidence pane, verdict bar |
| Row diff | Queue, before and after, verdict bar |
| A weekly spot check of prices an agent set | Notice, sample, editable value, verdict bar |

A new block is added when two review surfaces need the same thing and no existing blocks give it.

#### How a team sets its house style

A team sets its house style once, in the `tinkerdown.yaml` of the folder it serves from. No page changes when the style does.

```yaml
styling:
  theme: auto
  font: Inter
  tokens:
    accent: "#0b5fff"
    card_bg: "#ffffff"
    border_color: "#d9dee5"
  site_css: assets/brand.css
generation:
  style_guide: style-guide.md
```

The style has four parts. Tinkerdown applies three of them when it serves a page, and the agent reads the fourth before it writes one.

| Part | Where the team sets it | What it changes | Status |
|---|---|---|---|
| **Colours, font and theme** | `styling` | 14 named values for the background, text, borders, cards and code. A name Tinkerdown does not know is refused when it starts | today |
| **The team's stylesheet** | `styling.site_css` | What the names do not cover, such as the team's own font files. One file, loaded on every page | today |
| **Written rules** | the Markdown file that `generation.style_guide` names | Layout and wording, in plain sentences: "Put the verdict buttons on the right. Mark production in red." | today in the generator skill. `tinkerdown new` prints it with F9 |
| **How each building block looks** | the same colours and stylesheet | A verdict bar or an evidence pane, drawn with no CSS in the page | F18 |

A page from a URL takes the style of the person who serves it, not of the person who wrote it (F19). So a shared page looks like the reader's own team. If it takes decisions, it cannot bring CSS of its own, such as a style that hides a button.

## How it gets built

All milestones land on one branch. `main` gets them together, when the last one is done. The text of this document describes the finished product in the present tense, and the README uses the same text. [The tracker](milestones/tracker.md#claims-to-check-before-the-merge) lists each claim to check before the merge.

### What the pivot changes

Milestone 0 changes the docs, the repository and where onefile lives. The lists are in [its document](milestones/0-reposition.md#docs-to-rewrite), with [what goes and what stays](milestones/0-reposition.md#what-goes-and-what-stays). Only WASM sources and unused examples are removed.

The features that are slow to generate are rebuilt in milestones [1](milestones/1-decide.md#what-is-slow-today) and [3](milestones/3-one-minute.md#what-is-slow-today), each with the time it cost.

### The benchmark

The benchmark measures the speed and the cost of a page, which is the fourth measure of the [goal](#goal), in five numbers:

| Measure | Today | Goal |
|---|---|---|
| Time to a correct page | 3.4 to 15 minutes. A page written from scratch took about 3.5 | under 60 seconds |
| Tokens an agent writes for one page, code and commands | 12,900 to 26,200 | under 5,000 |
| What an agent writes to serve a page | 1,600 characters of quoted shell and `jq` | A few plain flags, the same for every page, with no quoting and no pipeline |
| Shell commands to save a decision | 4 | 0 |
| Lines of CSS per page | 17 to 68 | 0 |

| Goal | How Tinkerdown reaches it |
|---|---|
| Under 60 seconds | `tinkerdown new` starts the page from building blocks and the real fields of the data. One `check` command replaces serving the page and reading its errors (F8, F9, F22) |
| Under 5,000 tokens | The page itself took about 3,500 tokens to write. `check` replaces the browser test each agent wrote for itself, and the building blocks replace the CSS (F8, F18) |
| No build for a known tool | The gallery has a ready page for each known host tool, such as a review of Harbor's runs. The tool serves it by its address, and no agent writes anything (F28) |
| A few plain flags | Work comes in through one flag, from a CLI, a file, an API or an MCP server (F23) |
| No shell command to save | The decision is built in. The page names the verdicts, and a flag names where they go (F1, F2, F3) |
| No CSS | The house style draws the building blocks (F18, F19) |

It runs once before any feature changes, and again after each later milestone.

A set of review tasks, run with [Harbor](https://www.harborframework.com/), scores the pages an agent builds. The seven measures are Works, Records, Safe, Fast, Cheap, House style and Plain command. [Milestone 1](milestones/1-decide.md#the-benchmark) says what each one checks, and which tasks join in which milestone.

It also has an agent build the refund review from scratch, with no Tinkerdown, to compare the time, the tokens and the saved decisions. In [the first run](milestones/from-scratch-test/README.md), the page written from scratch was faster and used fewer tokens.

The benchmark does not measure whether a person judges better on the page. That needs people, and it is item 17 in the tracker.

### Features

Milestones point at these features. The features do not change when a milestone moves.

- **F1 Record.** A page declares its verdicts, and `--record` names where decision lines go: a file or an API address.
- **F2 Decision on the row.** The latest decision for a row shows on that row as fields, with no second command.
- **F3 Row values from a form.** A button inside a form sends the row's key and which button was pressed. In v0.12.5 both are dropped.
- **F4 Errors that stay.** A refused click shows its reason until the next click ([#359](https://github.com/livetemplate/tinkerdown/issues/359)).
- **F5 Start line.** `serve` prints one fixed line with the address, for a host tool to read.
- **F6 Done signal.** The reviewer ends the review, and the host tool learns it the same way it gets decisions.
- **F7 Free port and real version.** `serve` picks a free port, and `version` prints a version on a source build.
- **F8 Check with data.** `tinkerdown check` renders a page against its sources. It reports rows, errors and screenshots, and fails when a block is empty or in error.
- **F9 Guide for review surfaces.** `tinkerdown guide` prints the agent guide for the installed version. It leads with the building blocks, each with a page to copy. `new` prints a short form of it, so most builds do not need this command.
- **F10 Evidence beside the row.** A row shows a source passage or an image region next to it.
- **F11 Correct, then approve.** A reviewer changes a value, and the decision line keeps both.
- **F12 Sample by risk.** A page shows some of the rows, chosen by a field or at random. It says what the random rows prove about the rest, and claims nothing from rows picked on purpose.
- **F13 Counts by field.** A block counts rows by a field, for progress and the age of the oldest item.
- **F14 Who is at the browser.** The page asks each person for their name once, and saves it with each decision. Nothing proves the name, because there is no account. A host tool that knows the person passes the name in place of the question.
- **F15 Countersign.** A row over a limit needs a second person's decision, made without seeing the first one. A typed name is enough, and the decision line says the name was typed.
- **F16 Inside a host page.** A host tool shows a review surface in its own page. Tinkerdown forbids all framing by default, which stops another site from hiding a page under its own buttons. A flag names the one address allowed to frame the page.
- **F17 Time on a row.** A decision line records when the row first showed, so a review of review can measure speed.
- **F18 Building blocks.** A page names its [building blocks](#building-blocks), and the house style draws them. Tinkerdown refuses CSS on a page that takes decisions.
- **F19 House style on any page.** The team's tokens and style guide apply to every page, also one from a URL.
- **F20 Decisions on request.** With `--serve-decisions`, a tool reads the decision lines as JSON from the page's address.
- **F21 Scheduled reviews.** A review comes due on a schedule, such as a weekly access review. Tinkerdown tells the reviewer by Slack or email with a link. Whoever starts `serve` sets the schedule and the address.
- **F22 Start from blocks.** `tinkerdown new` writes a running page from the fields of the real data, and prints a short guide to edit it. It starts with a queue and a verdict bar, or with the blocks that `--blocks` names.
- **F23 Work from an API or an MCP server.** A `--source` flag takes an API address or an MCP tool. A page cannot name one.
- **F24 Benchmark.** A set of review tasks, run with Harbor, scores an agent's pages on the seven measures in [The benchmark](#the-benchmark).
- **F25 Tinkerdown as an MCP server.** An agent in any tool calls `guide`, `new`, `check` and `serve` as MCP tools. The caller still passes every command. This is a proposal.
- **F26 Open in the desktop app.** An agent or a host tool opens a review surface in the desktop app.
- **F27 Comment on the work.** A reviewer comments on a line, a passage or a region of an image. Each comment is a decision line, so an agent reads it the same way. Issue [#282](https://github.com/livetemplate/tinkerdown/issues/282) is part of this.
- **F28 Ready pages for known tools.** The gallery has a ready page for each known host tool. The tool serves it by its address, pinned by hash, so no page is built. An agent builds a page only for a review no ready page covers.
- **F29 Pick the better of two.** A row shows two answers side by side, and the verdict names the one the reviewer picked.
- **F30 Reason tags.** A page names a short list of reasons. The reviewer taps one or more, and the decision line lists them as `tags`.
- **F31 Outcomes beside decisions.** A page joins earlier decision lines with a feed of what happened later, on the same key. It shows where the two disagree. The feed comes through a `--source` flag, as all work does.
- **F32 Rows from a JSON document.** A `--source` flag reads a list inside a JSON or SARIF document, and each item becomes a row. In v0.12.5 a flag reads one row per line, so a document needs a quoted `jq` pipeline.
- **F33 Evidence on every row.** `check` refuses a decision page where a row shows no evidence. The agent's own reason does not count.
- **F34 Test items.** Whoever starts `serve` can mix in rows with a known answer. The page says how many there are, and shows how many the reviewer caught. The answers go to a file of their own, so the system that acts does not get them.
- **F35 Decide first.** On the rows a page names, the agent's advice shows only after the reviewer has picked. They can then keep their answer or change it.
- **F36 Closing quiz.** A review ends with a few questions about the items the reviewer decided. A wrong answer shows the item again, and the reviewer can change the decision. Tinkerdown makes the questions from the reviewer's own decisions. It is on by default, and a team can turn it off.
- **F37 Lessons from decisions.** Tinkerdown collects the corrections, the picks, the missed test items and the approvals that went wrong. An agent reads them and proposes rules for the policy or the house style. A named person accepts or rejects each one on a review surface.
- **F38 Team taste.** The team's taste is a text file of short rules. An agent proposes them from the picks, and one named person accepts them. The team's agent instructions point to the file, so an agent reads it before it does the work.
- **F39 First rule.** `tinkerdown lessons` lists the items a reviewer rejected, each with its note. An agent proposes a rule, a person accepts it on a review surface, and `lessons accept` adds it to one rules file.
- **F40 Insights.** A page shows whether corrections come back, how much work people accept unchanged beside the errors they catch, and the result of each item.

### Milestones

Each milestone is done when its check passes in a real browser. Each has its own document, and [the tracker](milestones/tracker.md) shows the status of every milestone and feature.

| # | Milestone | Features | Done when |
|---|---|---|---|
| 0 | [Reposition](milestones/0-reposition.md) | the docs, the removals and the gallery in [What the pivot changes](#what-the-pivot-changes) | The README leads with the pitch, the accepted removals are done, onefile is in `gallery/`, and all tests pass |
| 1 | [Decide](milestones/1-decide.md) | F1, F2, F3, F4, F24 | The benchmark runs and gives today's scores. Saving a decision runs no command. The cleanup page, fed by a file, needs no `--allow-exec`. Its serve command is plain flags with no quoting, under 200 characters |
| 2 | [Host](milestones/2-host.md) | F5, F6, F7, F20, F23, F26, F32, F39 | A script starts a page fed by an API, reads the address, and stops when the reviewer is done. The same page opens in the desktop app. A page reads its rows from a scanner's JSON document. An agent follows a rule that came from one correction |
| 3 | [One minute](milestones/3-one-minute.md) | F8, F9, F18, F19, F22, F33 | On the benchmark, the median build takes under 60 seconds, and every page passes Works, Records and Safe. A row with no evidence is refused. The refund review takes no more time and no more tokens than one written from scratch |
| 4 | [Evidence](milestones/4-evidence.md) | F10, F11, F27, F29, F30, F35 | The citation check and a corrected cleanup row both work as real pages. A comment, a pick of two answers and a tapped reason are each saved in a decision line. The advice on a risky row stays hidden until the pick |
| 5 | [Volume](milestones/5-volume.md) | F12, F13, F21 | The sampling review works on 500 rows and states only what its random rows prove. A scheduled review sends its notice |
| 6 | [Trust](milestones/6-trust.md) | F14, F15, F17, F31, F34, F36 | Two people decide on one page under their own names, and one countersigns. The page says how many test items they caught, and none reaches the system that acts. A review ends with a quiz, and a wrong answer opens the item again. A page shows last week's approvals beside what happened to them |
| 7 | [Other tools](milestones/7-other-tools.md) | F16, F25, F28 | handcar starts a row diff from a plan review and reads its decisions. One other tool, with Harbor proposed, serves a ready page |
| 8 | [Learn](milestones/8-learn.md) | F37, F38, F40 | An agent proposes rules from picks, reasons and missed errors. The right person accepts each one. The insights page marks a correction that came back |

## Background

### What exists today

Checked against Tinkerdown v0.12.5 on 2026-12-24.

| Exists | Missing |
|---|---|
| One-file pages that cannot run programs by themselves | A recorded decision (F1, F2) |
| A check that refuses an unsafe page from a URL | A row's key from a button inside a form (F3) |
| A hash pin for a shared page | A start line and a done signal for host tools (F5, F6) |
| Typed values from a form, and values checked against rows | A check that runs a page against data (F8) |
| `--operator`, the name of whoever started `serve` | The name of the person at the browser (F14) |
| `validate`, which checks a page's syntax | Counts by field, sampling, evidence beside a row (F10 to F13) |
| A Go package, `pkg/embedded`, that serves pages | Framing: `X-Frame-Options: DENY` blocks it (F16) |
| House style: design tokens and a style guide file in `tinkerdown.yaml` | Building blocks, so a page needs no CSS (F18) |

### What others have studied

No study was found of an agent that builds one review page for one job, and what that costs. The studies below each cover a part of it. The papers are from 2026, and most are preprints. Only their abstracts were read, on 2026-12-26.

| Question | What they found | What it means here |
|---|---|---|
| Is a page from ready parts cheaper than one written from scratch? | [Not always](https://arxiv.org/abs/2610.32129). Models wrote 25% to 48% less in a compact format, but often thought longer first. No model was significantly faster | The benchmark counts the tokens an agent spends on thinking, and compares both ways |
| Can the format itself be made cheap? | [OpenUI's maker](https://www.openui.com/benchmarks) reports half the tokens of two rival formats, over 46 screens | A short format helps, but a maker's own test needs checking |
| Where do an agent's tokens go? | [Reading costs more than writing](https://arxiv.org/abs/2604.22750), and the same task can cost twice as much on another run. In one system, [59% went on reviewing code](https://arxiv.org/abs/2601.14470) | Keep the guide short and the steps few, and run each benchmark task several times |
| Does a better page make people judge better? | [Faster and more confident, but not more accurate](https://arxiv.org/abs/2602.16844), in a small study | Speed is not proof of good review (tracker item 17) |
| Does a person's approval stop a bad action? | [Often not](https://arxiv.org/abs/2608.27443). 113 people supervised an agent. In one group, 148 unwanted actions ran, and a person had approved 133 of them | The page has to show why an item is risky, not only ask |
| How much should an agent ask? | People can only check so much. In [one model](https://arxiv.org/abs/2606.08919), more approvals made a system less safe. [Another](https://arxiv.org/abs/2610.41129) cut the cost of asking by 18% to 31% through better timing | Put the risky items first, and accept safe batches from a sample (F12) |

### What makes a reviewer more accurate

The studies below point to five changes that can make a reviewer more accurate. All five are in the plan.

| Change | What the studies found | What Tinkerdown does |
|---|---|---|
| **Show proof** | An explanation helps only when it makes the answer [quicker to check](https://arxiv.org/abs/2212.06823) (731 people). Marking single words as uncertain made people [agree with the AI more](https://arxiv.org/abs/2605.28571) (192 people) | `check` refuses a decision page where a row has no evidence (F33). The guide says to show the source, not the agent's confidence |
| **Mix in test items** | People miss errors when errors are rare. Airport screeners did [better on rare threats](https://doi.org/10.1167/13.3.33) after a short run with many threats and feedback (125 officers) | A page can hold some rows with a known answer, and say so. The reviewer sees how many they caught, and a test row never reaches the system that acts (F34) |
| **Decide first on risky rows** | Making people think before they saw or accepted the AI's advice [cut blind agreement](https://arxiv.org/abs/2102.09692) (199 people). They liked it less. [A study of 19 vets](https://arxiv.org/abs/2205.09696) found a cost too: those who decided first also agreed less when the AI was right. | A page can hide the agent's advice on chosen rows until the reviewer has picked (F35). It is off unless the page asks for it |
| **Show the arguments against** | AI critics [found more bugs than paid reviewers](https://arxiv.org/abs/2407.00215), and also reported bugs that were not there | No new feature. The guide tells the agent to have a second agent argue against each risky item, and to show both sides |
| **Keep the second person independent** | No study was checked for this one. It follows from the third row | A countersign hides the first person's verdict until the second has decided (F15) |

Test items also give the first measure of accuracy in real use: the share of known errors that reviewers catch.

### Compared with annotation queues

LangSmith's annotation queues are the closest existing tool. They hand a person agent runs to give feedback on.

| | Tinkerdown today | Tinkerdown after milestone 5 | LangSmith annotation queues |
|---|---|---|---|
| Records a decision with a name and a time | ✗ | ✓ (the name of whoever started `serve`) | ✓ |
| The screen is made for the task | ✓ | ✓ | ✓ |
| Judges any work, not only agent runs | ✓ | ✓ | ✗ |
| Runs on the reviewer's machine with no account | ✓ | ✓ | ✗ |
| Decisions go to a plain file or an API of your own | ✗ | ✓ | ✗ |
| A shared page cannot run programs on your computer | ✓ | ✓ | does not apply |

Other evaluation tools have review queues too. Each gives the reviewer a fixed form over an agent run, and the team chooses the fields.

| Tool | What the reviewer does | The team lays out its own screen |
|---|---|---|
| **Braintrust** | Scores a trace with options, a slider or text | ✗ none described |
| **Langfuse** | Adds scores and comments from a set the team defines | ✗ |
| **Arize AX** | Labels a trace with a category, a score or text | ✗ labels and instructions only |
| **Confident AI** | Fills a form of the team's own fields | fields ✓, layout not shown |
| **Tinkerdown** | Whatever the page asks: verdicts, edits, comments, a pick of two | ✓ the page is the screen |

A team can use Tinkerdown together with these tools. They keep the runs and the scores. A review surface covers a review that their form does not fit, and its decisions go back through their APIs, as [the stories](user-stories.md#stories-from-evaluation-tools) show.

### Evidence

Each source below was opened and checked on 2026-12-24, unless its note gives another date.

| Claim | Source | Note |
|---|---|---|
| Median review time up 441.5% among 22,000 developers | [Addy Osmani, Agentic Code Review](https://addyosmani.com/blog/agentic-code-review/), citing [Faros AI](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways) | Second-hand |
| AI changes carried about 1.7 times more issues, 470 pull requests | Same post, citing [CodeRabbit](https://www.businesswire.com/news/home/20251217666881/en/CodeRabbits-State-of-AI-vs-Human-Code-Generation-Report-Finds-That-AI-Written-Code-Produces-1.7x-More-Issues-Than-Human-Code) | Second-hand |
| Reviewers accepted 50% of false alerts put in on purpose | [ZenML summary of a Duolingo talk](https://www.zenml.io/llmops-database/designing-human-ai-interaction-for-critical-decision-making-in-high-stakes-testing) | Second-hand: the talk was not watched |
| Watch the age of the oldest item, and review candidates, not actions | [WorkOS, Curating queues beats approving actions](https://workos.com/blog/curating-queues-beats-approving-actions) | One team's practice |
| High-risk AI systems need interface tools for human oversight | [EU AI Act, Article 14](https://artificialintelligenceact.eu/article/14/), paragraph 1 | Applies from 2 December 2027 for Annex III systems |
| The person must stay aware of over-reliance on the output | Same article, paragraph 4(b) | |
| Annotation queues attach feedback to runs or threads, in LangSmith Cloud or self-hosted | [LangSmith docs](https://docs.langchain.com/langsmith/annotation-queues) | |
| Harbor's viewer shows a run's files and documents no review by a person | [Harbor, view job results](https://docs.harborframework.com/results/view-job-results) | Opened by a research agent on 2026-12-25, as are the eight rows below |
| A Harbor run's `result.json` has the score, the token counts, the cost and the start and finish times | [Harbor, trial result](https://github.com/harbor-framework/harbor/blob/main/src/harbor/models/trial/result.py) and [agent context](https://github.com/harbor-framework/harbor/blob/main/src/harbor/models/agent/context.py) | Read in the code, not seen in a real run |
| Inspect AI's own approver cannot offer a changed tool call. An approver that a team writes can return `modify` | [Inspect AI, approval](https://inspect.aisi.org.uk/approval.html) | A change covers the arguments only |
| The OpenAI Agents SDK stops for approval and resumes from saved state. A rejection carries a message, and an approval takes no changed arguments | [OpenAI Agents SDK, human in the loop](https://openai.github.io/openai-agents-python/human_in_the_loop/) | The page shows no review screen |
| LangGraph returns the person's value from `interrupt` on resume. Its tool review takes approve, edit or reject | [LangGraph, interrupts](https://docs.langchain.com/oss/python/langgraph/interrupts) and [human in the loop](https://docs.langchain.com/oss/python/langchain/human-in-the-loop) | |
| CrewAI takes the person's answer as a POST to its resume address | [CrewAI, human in the loop](https://docs.crewai.com/en/learn/human-in-the-loop) and [resume](https://docs.crewai.com/en/api-reference/resume) | The field names of its webhook were not found |
| Langfuse takes scores through its SDKs and API | [Langfuse, annotation queues](https://langfuse.com/docs/evaluation/evaluation-methods/annotation-queues) and [API description](https://cloud.langfuse.com/generated/api/openapi.yml) | |
| Phoenix takes a person's annotation as a POST | [Arize Phoenix, API description](https://github.com/Arize-ai/phoenix/blob/main/schemas/openapi.json) | Read in the API description only |
| A herdr plugin is a manifest and any command. It adds actions, event hooks, keys and terminal panes, and it has no web view | [herdr plugin docs](https://herdr.dev/docs/plugins/) | Opened by a research agent on 2026-12-25 |
| Harbor runs an agent on a task from a local folder. The task's tests write the score to `reward.json` | [Harbor docs](https://docs.harborframework.com/), opened on 2026-12-25 | Source of the task layout and the commands |
| AI judges agreed with experts 68% of the time in dietetics and 64% in mental health | [Szymanski and others, 2024](https://arxiv.org/abs/2410.20266) | Opened by a research agent on 2026-12-25, as are the nine rows below |
| Attorneys who picked the better of two answers tracked quality far better than rubric scores, 0.91 against 0.15, in about half the time | [Snorkel, JudgmentBench](https://snorkel.ai/blog/judgment-bench-comparing-rubric-and-preference-evaluation-for-quality-assessment-legal-ai/) | More than 50 attorneys. Supports F29 |
| Experts picked the best and the worst image correctly in 68.9% of tasks, and the strongest of 20 AI models in 26.5%. The experts also agreed more when they compared images than when they scored them | [Visual Aesthetic Benchmark, ICML 2026](https://icml.cc/virtual/2026/68543) | Abstract read on 2026-12-27, as for the four rows below. 400 tasks, images only. Supports F29 and F38 |
| Stories written with AI ideas were rated better, but were more alike | [Doshi and Hauser, 2024](https://doi.org/10.1126/sciadv.adn5290) | An experiment with short stories |
| An AI model can describe a person's preferences from their edits, and then needs fewer edits | [Gao and others, 2024](https://arxiv.org/abs/2404.15269) | Tested with a simulated user, not with people. Supports F37 |
| Models follow a smaller share of instructions as the number of instructions rises, from about 96% to as low as 20% between one and twenty | [Instruction stacking benchmark, 2026](https://arxiv.org/abs/2608.02639) | Three models. A reason to merge and remove rules in milestone 8 |
| A test on something just studied helps people remember it more than reading it again | [Rowland, 2014](https://doi.org/10.1037/a0037559) | A review of many studies, about learning and not about reviewing work. Supports F36 |
| With none wrong in 30 random rows, at least 90% of a batch is right at 95% confidence. With one wrong, at least 85% | The exact [binomial bound](https://en.wikipedia.org/wiki/Binomial_proportion_confidence_interval) | Worked out for this document. It is true for random rows only |
| A method exists that gives a valid number from rows picked on purpose plus an AI judge's scores | [GLIDE](https://arxiv.org/abs/2605.31278) | An open-source library. Not tried |
| Pull requests merged with no review rose 31.3% | [Faros AI](https://www.faros.ai/blog/ai-acceleration-whiplash-takeaways) | The vendor's own customer data |
| 70% of companies use AI judges to evaluate agents, more than use human review | [LangChain, State of Agent Engineering](https://langchain.com/state-of-agent-engineering) | 1,106 answers, late 2026. Counts against |
| Developers new to AI tools were 4% faster with them, and the range runs from 15% faster to 9% slower | [METR](https://metr.org/blog/2026-02-24-uplift-update/) | METR says the estimate is likely biased. Counts against |
| Braintrust reviewers score a trace with options, a slider or text | [Braintrust, human review](https://docs.braintrust.dev/guides/human-review) | The page describes no layout of the team's own |
| Arize AX reviewers label a trace with a category, a score or text. The team sets the labels and the instructions | [Arize AX, human annotations](https://arize.com/docs/ax/evaluate/human-annotations) | |
| Confident AI attaches a form of the team's own fields to a queue | [Confident AI](https://www.confident-ai.com/knowledge-base/compare/best-ai-quality-platforms-for-human-annotation) | The vendor's own comparison page |
| Trivy writes findings as JSON with a `Fingerprint`. It takes back a VEX file, or an ignore file with a reason | Trivy, [filtering](https://github.com/aquasecurity/trivy/blob/main/docs/guide/configuration/filtering.md) and [VEX](https://github.com/aquasecurity/trivy/blob/main/docs/guide/supply-chain/vex/file.md) | Opened by a research agent on 2026-12-26, as are the eleven rows below. Star counts are from GitHub on the same day |
| Grype takes back a VEX file, or an ignore rule with a reason | [Grype, filter results](https://oss.anchore.com/docs/guides/vulnerability/filter-results/) | |
| OpenVEX names four statuses and five justifications | [OpenVEX specification](https://github.com/openvex/spec/blob/main/OPENVEX-SPEC.md) | `not_affected` needs a justification or an impact statement |
| Gitleaks gives each finding a `Fingerprint`, and `.gitleaksignore` lists one per line | [Gitleaks README](https://github.com/gitleaks/gitleaks/blob/master/README.md) | The README calls the ignore file experimental |
| OSV-Scanner ignores a vulnerability by `id`, with a `reason` and an end date | [OSV-Scanner, configuration](https://github.com/google/osv-scanner/blob/main/docs/configuration.md) | The rule covers a whole folder |
| Semgrep ignores a finding by a comment in the code. Its `fingerprint` field needs a login | [Semgrep, ignoring code](https://semgrep.dev/docs/ignoring-files-folders-code) and [JSON and SARIF fields](https://semgrep.dev/docs/semgrep-appsec-platform/json-and-sarif) | |
| Checkov skips a check by a comment in the code, with a reason | [Checkov, suppressing policies](https://github.com/bridgecrewio/checkov/blob/main/docs/2.Basics/Suppressing%20and%20Skipping%20Policies.md) | |
| Nuclei and TruffleHog write one JSON line per finding, with no id for the finding | [Nuclei README](https://github.com/projectdiscovery/nuclei/blob/dev/README.md) and [TruffleHog README](https://github.com/trufflesecurity/trufflehog/blob/main/README.md) | |
| Prowler mutes findings from a YAML list | [Prowler, mutelist](https://github.com/prowler-cloud/prowler/blob/master/docs/user-guide/cli/tutorials/mutelist.mdx) | Prowler Cloud also mutes from its own screen |
| Anthropic's security review action writes a results file and takes no answer per finding | [claude-code-security-review](https://github.com/anthropics/claude-code-security-review) | |
| A SARIF result can carry a suppression with a status and a justification | [SARIF 2.1.0 schema](https://github.com/oasis-tcs/sarif-spec/blob/main/sarif-2.1/schema/sarif-schema-2.1.0.json) | Whether GitHub code scanning reads it was not found |
| Dependency-Track and GitHub code scanning take a decision with a reason through an API | [Dependency-Track, analysis states](https://github.com/DependencyTrack/dependency-track/blob/master/docs/_docs/triage/analysis-states.md) and [GitHub, code scanning API](https://docs.github.com/en/rest/code-scanning/code-scanning) | Both have their own triage screen, as DefectDojo does |
| 55.8% of 15 kinds of web shop parts written by four AI models had a deceptive design, and 30.6% had two or more. Interface interference, such as steering by colour, was the main kind | [Chen and others, Deception at Scale](https://arxiv.org/abs/2502.13499) | Abstract read on 2026-12-26. Web shops, not review pages. Prompts that stressed sales made it worse |
| People liked pages an AI wrote from scratch almost as much as pages by human experts. The test left out the time to write them, which can be a minute or more | [Google Research, Generative UI](https://research.google/blog/generative-ui-a-rich-custom-visual-interactive-user-experience-for-any-prompt/) | Read on 2026-12-26. Counts against |
| After about ten seconds of waiting, people want to do other tasks | [Nielsen Norman Group, response times](https://www.nngroup.com/articles/response-times-3-important-limits/) | Read on 2026-12-26. A rule of thumb from 1993. It does not support 60 seconds as a limit: a minute is already past it |
| Pull requests took about two days longer to merge after teams adopted agents | Chen and Stratton, a working paper, [as reported by CodeRabbit](https://coderabbit.ai/blog/ai-coding-agents-are-changing-the-economics-of-code-review) | Only the report was read, on 2026-12-26. CodeRabbit sells code review. It gives 1.99 days, on a baseline of 3.56 |
| Models do not reliably call a tool less often when it costs more | [Wu and others, To Call or Not to Call](https://arxiv.org/abs/2605.00737) | Abstract and figures read on 2026-12-26. Seven models and search tools, not review pages |
| Agents did not skip a review page that was said to be slow | [Our own test](milestones/skip-test/README.md) | 240 short runs on 2026-12-26, one task, two models. No run ended the job with no page |
| One review page cost $2.56 in tokens. A simpler page cost $1.55 | Our two timed builds, at [list prices](https://platform.claude.com/docs/en/about-claude/pricing) | Prices read on 2026-12-26. Two runs on Claude Fable 5.2: 26,200 and 12,900 tokens written. The same tokens at Claude Opus 5.6 prices cost $1.43 and $0.86. Includes reading the guide and the examples |
| Build times of 3.4 and 6.7 minutes, and the 1,600-character command | Two timed agent builds on 2026-12-24, in the onefile audit | Two runs only |
| Build times of 15 minutes with Tinkerdown and about 3.5 without | [Three timed builds](milestones/from-scratch-test/README.md) of one review on 2026-12-26 | One review. About 4.5 of the 15 minutes went to one test command |

#### Evidence against

Eight findings speak against the plan.

- **Teams turn to AI judges.** More companies now evaluate agents with an AI judge than with human review. A review surface is most useful where an expert and the AI judge disagree.
- **Agents may add less work than claimed.** METR's measured speed-up from AI tools is small, and its range includes none.
- **A quick page may not mean fewer skipped reviews.** Agents in our first test did not skip a page said to be slow, and models in another study kept calling costly tools.
- **Ready parts may not be cheaper.** In a controlled test, a compact format was shorter to write but not reliably faster, and one model got it wrong far more often.
- **A faster review may not be a better one.** In a small study, a better screen made people faster and more confident, but no more accurate.
- **Teams skip review.** Unreviewed merges rose by a third in one study. A team that skips review does not look for a better review screen.
- **People like pages written from scratch.** In Google's test, people liked pages an AI wrote from scratch almost as much as pages by human experts. Tinkerdown cannot win by looking better. It has to win on trust, a shared format and speed.
- **Most numbers come from software.** The review-time figures are from code review. No figure here measures review time in finance, support or operations.

### Open questions, assumptions and risks

| # | Item | Kind | Severity | Status |
|---|---|---|---|---|
| 1 | Does onefile become the gallery of review surfaces? | question | high | settled: it moves into the Tinkerdown repository as the gallery, and its 20 planned tools are dropped |
| 2 | Are `--record` and `--serve-decisions` the right flags? | question | high | settled: yes |
| 3 | Does issue [#282](https://github.com/livetemplate/tinkerdown/issues/282), comments on rendered Markdown, move to handcar? | question | medium | settled: no, it stays as part of F27 |
| 4 | A shared page can lie, for example with a reject button that says "Approve" | risk | high | open, in part. From milestone 3 a button shows the word that gets saved. Text and values from an agent can still be false |
| 5 | Generated review surfaces look alike, more so with one house style | risk | medium | open, milestone 4 |
| 6 | A page that declares decisions still passes the check for pages from a URL | assumption | high | read in the code on 2026-12-26: it passes, because unknown settings are ignored. Milestone 1 checks the block itself |
| 7 | A followed `.jsonl` file gives one row per line with its fields | assumption | high | tried on 2026-12-26: false for a review. 500 rows showed as 200, and some fields were lost. [Milestone 1](milestones/1-decide.md#what-is-wrong-today) fixes it |
| 8 | 60 seconds is reachable with a check command and a better guide | assumption | medium | not checked, two runs measured. The benchmark checks it from milestone 1 |
| 9 | Issues for F1 to F40 are not filed yet, except #359 for F4 and #282 for part of F27 | follow-up | low | waits for approval of this document |
| 10 | Is a typed name enough to countersign? | question | high | settled: yes, and a host tool passes the name when it knows the person |
| 11 | A site that shows a page inside its own can cover it with fake buttons, so a click lands on the wrong one | risk | high | open: Tinkerdown forbids this today. F16 allows it for one named address in milestone 7 |
| 12 | Are the decision line's field names right? | question | high | settled: yes |
| 13 | Which parts of the repository go? | question | high | settled: WASM sources and 21 unused examples |
| 14 | Docs site mode stays with no part in a review, so the README can drift back to several purposes | risk | medium | open: the README leads with review surfaces only |
| 15 | House style reaches a page served from a URL | assumption | medium | read in the code on 2026-12-26: it does not today. Milestone 3 adds it (F19) |
| 16 | Does Go template code stay in a page? | question | medium | settled: yes, for what building blocks cannot do |
| 17 | The benchmark does not measure whether a person judges better on the page | risk | high | open: needs a study with people. From milestone 6, test items show how many errors reviewers catch, but not whether a page written from scratch would do as well |
| 18 | Harbor reports the time and the tokens of each run | assumption | medium | read in Harbor's code on 2026-12-25: tokens, cost and start and finish times. Not seen in a real run |
| 19 | Which host tools come after handcar? | question | medium | open, milestone 7: Harbor is proposed first. Coding agents, agent frameworks, CI, chat and security scanners are listed, none checked |
| 20 | Does Tinkerdown ship the scripts that map a decision line to a tool's own format? | question | medium | open, milestone 7: proposed as a file beside each ready page, which the team runs |
| 21 | A sample's number is true only for rows picked at random. Rows picked on purpose need a weighted method | risk | medium | open: F12 states a number for the random rows only. GLIDE is a method to look at |
| 22 | How does an MCP source name its server? | question | medium | open, milestone 2: proposed as `mcp:SERVER/TOOL`, looked up in `.mcp.json` |
| 23 | onefile's git history is kept by merging it in | assumption | low | not checked, milestone 0 |
| 24 | How does a flag name the list inside a JSON document? | question | medium | open, milestone 2 (F32): proposed as `file:./trivy.json#Results.Vulnerabilities` |
| 25 | A scanner's row can contain a secret, and every field of a row reaches the browser | risk | high | open: the stories run the scan with its redact option. Tinkerdown does not redact |
| 26 | Does `literate-counter-include` stay, though no test uses it? | question | medium | settled: no, it goes with the other unused examples |
| 27 | Where do decisions go when nobody passes `--record`? | question | high | settled: in `decisions.jsonl`, and `serve` prints its path at the start |
| 28 | May `--record` send to an address on a private network? | question | high | settled: yes, because the person who starts `serve` types the address |
| 29 | How does a page name a building block? | question | high | settled: as an HTML element such as `<review-queue>` |
| 30 | May the decision line change in four ways? New fields `where`, `by_from`, `round` and `seed`. The old value beside the new one in `edits`. A list as `key` when a row has several key fields. A done line with counts and no `key`. | question | high | settled: yes, all four, in milestones 1, 2, 4, 5 and 6 |
| 31 | Tinkerdown moves to a new LiveTemplate core and client on `main` while the milestones wait on their own branch | risk | high | open: the branch takes in `main` after that move, and after each milestone. The click part of [milestone 1](milestones/1-decide.md#work-that-overlaps) starts after the move |
| 32 | Does a decision still count when the row's values change after it? | question | high | settled: no, so a yes never covers values nobody has seen |
| 33 | A page from building blocks costs no more time and tokens than one written from scratch | assumption | high | open, and false today. [Our first test](milestones/from-scratch-test/README.md) took 15 minutes with Tinkerdown and about 3.5 without. Milestone 3 has to close the gap |
| 34 | Is house style enforced? Today a page can bring its own CSS, and so can a shared page | question | high | settled: yes, from milestone 3. A page that takes decisions cannot have CSS, or verdict buttons outside the verdict bar |
| 35 | Two demos need buttons that differ by row, such as LangGraph's and CrewAI's answers. A page has one list of verdicts today | question | high | open, milestone 4: proposed as one list per value of a field |
| 36 | 60 seconds is fast enough for a person who is waiting | assumption | low | open: no study found sets that number, and attention fades after about ten seconds. Most pages are built with nobody waiting |
| 37 | A page that is quick to build makes agents skip fewer reviews | assumption | medium | open: a first test and one study of tool costs do not support it. The benchmark counts skipped reviews on whole jobs from milestone 1 |
| 38 | An agent can build a page in under 5,000 written tokens | assumption | medium | open: The page itself took about 3,500 in one build. The benchmark checks this from milestone 1, and counts what the agent reads too, which was over half the cost |
| 39 | Which of the [five changes](#what-makes-a-reviewer-more-accurate) that could make reviewers more accurate go in the plan? | question | high | settled: all five. F33 is in milestone 3, F35 in 4, and F34 and the change to F15 in 6 |
| 40 | A test item reaches the system that acts, which then acts on a made-up row | risk | high | open, milestone 6: the answers go to a file of their own. A test checks that none leaves it |
| 41 | Reviewers dislike picking before they see the advice, and teams turn it off | risk | medium | open, milestone 4: it is off by default, and meant for risky rows only |
| 42 | The product text and the README claim something the finished product does not do | risk | high | open: [the tracker](milestones/tracker.md#claims-to-check-before-the-merge) lists each claim with its check. A claim that fails is changed before the merge |
| 43 | One merge of all milestones is too large to review in one sitting | risk | medium | open: each milestone is reviewed on the branch when it is done |
| 44 | Who writes the closing quiz, and what does a wrong answer do? | question | high | settled: Tinkerdown writes it from the reviewer's own decisions. A wrong answer shows the item again. It is on by default |
| 45 | How does taste become something an agent can follow, and who decides for a team? | question | high | settled: as written rules that an agent proposes and one named person accepts, in milestone 8 |
| 46 | A closing quiz annoys reviewers, or they guess the answers | risk | medium | open, milestone 6: it has a few questions at most, and the first real reviews show whether people answer with care |
| 47 | A rule learned from old decisions repeats an old mistake | risk | high | open, milestone 8: a named person accepts each rule, and sees the decisions it came from |
| 48 | A reviewer's note tells an agent to do something harmful, and reaches it through a rule | risk | high | open, milestone 8: the agent reads notes as data. Only the text of an accepted rule reaches the guide |
| 49 | Agents follow each rule less as the list of rules grows | risk | high | open, milestone 8: rules can be merged and removed, and a correction that comes back is marked |
| 50 | Corrections turn into rules that agents follow, so work needs fewer corrections over time | assumption | high | open, milestone 2 tests it with one rule. If agents do not follow it, the slogan and the goal change before milestone 3 starts |
| 51 | What does the loop improve, and what does the insights page measure? | question | high | settled: standards and taste. The page measures the loop and the result of each item, and no company numbers |

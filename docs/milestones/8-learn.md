# Milestone 8: Learn

An agent turns past decisions into proposed rules, and one named person accepts each rule. The next agent reads the accepted ones before it starts its work, and an insights page shows whether the rules work.

- **State:** Done: nothing. Next: approval of this outline, then the phases.
- **Starts after:** milestones 4 and 6. They record the picks, reasons, corrections, test items and outcomes that this milestone reads. The commands and the page for rules exist since [milestone 2](2-host.md), which reads only rejected rows and their notes.
- **Progress:** [the tracker](tracker.md).

The decisions, files and checks below are proposed. The work phases are written when this milestone starts, because the milestones before it change the code they name.

| Feature | Name |
|---|---|
| F37 | Lessons from decisions |
| F38 | Team taste |
| F40 | Insights |

Each feature is described once, in [Features](../product.md#features).

## User stories

**A design lead sets the taste for headlines.** "Give me two headlines for each of these 20 pages, and let me pick." The agent builds a page with two versions side by side. The lead picks one of each and taps a reason, such as "too clever" or "too long". Then the lead says: "Learn from my picks." The agent reads them with one command:

```sh
tinkerdown lessons ./decisions.jsonl
```

```text
picks         20 rows, 14 with a reason
  too clever  9    pricing, docs, about, ...
  too long    5    install, changelog, ...
corrections   0 rows
missed tests  0 rows
```

The agent proposes two rules, each with the picks behind it. The lead accepts one and rejects the other on a review page. The accepted rule goes into the team's taste file:

```markdown
# Taste

- Say what the page does in the headline. No puns.
```

The team's `AGENTS.md` points to that file, so the next agent reads it before it writes a headline. This rests on decisions 1 to 8.

**A finance team stops making the same correction.** "What did we keep correcting last month?" The command lists 31 rows where a reviewer changed "Travel" to "Client entertainment". The agent proposes one line for the team's policy, and the controller accepts it. This rests on decisions 1 to 5.

**A head of marketing asks whether it works.** "Are our agents getting better at headlines?" One page shows the last eight weeks: the corrections that came back after a rule, the share of headlines accepted unchanged, and the share of test items caught. Under each headline it shows the clicks, from a file the team exports. This rests on decisions 11 to 13.

## The screens

There is no mockup of the insights page or of the page where a person accepts rules. The first phase draws both for a phone, before any code. The rules page shows each proposed rule, the file it goes to, and the decisions it came from.

## Decisions

Reasons are in [the appendix](#appendix-reasons-and-rejected-options), under the same numbers.

1. `tinkerdown lessons` reads decision files and prints what a team can learn from. It covers picks, reasons, corrections, missed test items and approvals that went wrong.
2. Tinkerdown writes no rule itself. An agent proposes each one, because Tinkerdown runs no AI model.
3. A proposed rule names its text, the file it goes to, and the decisions it came from.
4. A person accepts or rejects each rule on a review surface from the gallery.
5. `tinkerdown lessons accept` adds the accepted rules to the file, and changes nothing else in it.
6. A rule goes to one of three files: the policy, the style guide or the taste file. The team's `tinkerdown.yaml` names them.
7. One named person accepts the rules for each file. A rule accepted by anyone else is not added.
8. The rule files are plain Markdown, and the team's agent instructions point to them. So an agent reads them before it does the work, also when that work does not use Tinkerdown. `lessons accept` prints the line to add the first time.
9. `tinkerdown new` and `tinkerdown guide` also print the rules, for the look and wording of the review page. They print only files from the folder they run in, never from a page or a URL.
10. A proposed rule can replace or remove an older one, and the person accepts that the same way.
11. `lessons` marks a correction that came back after its rule was accepted. The agent then proposes a clearer rule, or a check that a script can run.
12. The insights page is a gallery page like any other. Its numbers come from `tinkerdown lessons --by week --json`, and results come in through a `--source` flag (F31).
13. The share of work accepted unchanged always shows beside the share of test items caught. The page names no cause for a change.

```mermaid
flowchart LR
  dec[Decision files]:::td --> les[tinkerdown lessons]:::td
  les --> agent[Agent proposes rules]:::agent
  agent --> page[Review page for rules]:::td
  page --> owner[Named person accepts]:::person
  owner --> file[Policy, style guide or taste file]:::td
  file --> next[Next agent, before its work]:::agent
  next --> dec
  classDef td fill:#dcfce7,stroke:#15803d,color:#111
  classDef agent fill:#dbeafe,stroke:#1d4ed8,color:#111
  classDef person fill:#fef3c7,stroke:#b45309,color:#111
```

## Contract

The team names the files and the people in its own `tinkerdown.yaml`:

```yaml
generation:
  style_guide: style-guide.md
  policy: policy.md
  taste: taste.md
  accepts:
    policy: tom
    style_guide: ines
    taste: ines
```

One proposed rule is one line, and it is a row on the review page:

```json
{"id":"r-1","rule":"Say what the page does in the headline. No puns.","file":"taste","replaces":[],"from":["pricing","docs","about"]}
```

```sh
tinkerdown serve github.com/livetemplate/tinkerdown/gallery/rule-review \
  --source file:./rules.jsonl --record ./rule-decisions.jsonl

tinkerdown lessons accept ./rules.jsonl --decisions ./rule-decisions.jsonl
```

## Files to modify

| Files | Change | Decision |
|---|---|---|
| `cmd/tinkerdown/commands/lessons.go`, from milestone 2 | the new kinds of decisions, the three files, and `--by week --json` | 1, 5, 6, 12 |
| `internal/lessons/`, from milestone 2 | the groups of decisions, the corrections that came back, and the check of who accepted a rule | 1, 3, 7, 10, 11 |
| `internal/config/config.go` | `policy`, `taste` and `accepts` under `generation` | 6, 7 |
| `cmd/tinkerdown/commands/guide.go` and `new.go`, from milestone 3 | print the three files | 9 |
| `gallery/rule-review/`, from milestone 2 | the file each rule goes to, and the rule it replaces | 4, 6, 10 |
| `gallery/insights/` new? | the page, its README and its browser test | 12, 13 |
| the agent guide | how to propose a rule from what `lessons` prints, and where to point to the rule files | 2, 3, 8 |

## Assumptions to verify before building

- The decision lines of milestones 4 and 6 have all that `lessons` needs: `tags`, `edits`, the pick and the test answers.
- An agent follows a rule in a file that `AGENTS.md` points to. Milestone 2 tests this with one rule.

## Done when

- [ ] `TestLessons` reads decision files with picks, corrections, missed test items and outcomes, and prints the right groups. It marks a correction that came back after its rule (new)
- [ ] `TestLessonsAccept` adds an accepted rule, replaces an older one, leaves out a rejected one, and leaves out one accepted by the wrong person (new)
- [ ] `TestRuleReviewE2E` accepts and rejects a rule in the browser, and shows the decisions behind each (new)
- [ ] `TestGuidePrintsTeamRules` finds the accepted rule in what `new` and `guide` print, and finds none that a page or a URL brought (new)
- [ ] `TestInsightsE2E` reads three weeks of decisions, a rule and a file of results. It finds the correction that came back, both shares side by side, and one result under its item (new)

No box is ticked before its check has run. Every page is checked in a real browser, with console logs, server logs and WebSocket messages saved on failure.

## Constraints

- A reviewer's note is text from outside. The guide tells the agent to read it as data, and no note becomes a rule until the named person accepts the rule's own text.
- A typed name is a claim, not proof, as in [milestone 6](6-trust.md#constraints).
- No page can change a rule, or name the files that rules go to.

## Risks

- **High: a rule repeats an old mistake.** If a team approved the wrong thing for a month, its decisions teach the wrong rule. The review page shows the decisions behind each rule, and marks the ones that went wrong later.
- **High: the files grow until agents ignore them.** In [one test](https://arxiv.org/abs/2608.02639), the share of instructions a model followed fell from about 96% to as low as 20% as their number rose from one to twenty. Decision 10 merges and removes rules, and decision 11 shows which ones do not work.

## Appendix: reasons and rejected options

| Decision | Rejected | Reason |
|---|---|---|
| 1 | The agent reads the decision files itself | It would read every line on every run, which costs tokens |
| 2 | Tinkerdown calls an AI model | It would need a key and an account, and Tinkerdown needs neither today |
| 3 | A rule with no source | Nobody could check why it exists |
| 4 | Add rules without asking | A wrong rule would change every later page before anyone saw it |
| 5 | The agent edits the file | It could change a rule nobody reviewed |
| 6 | One file for everything | A finance controller and a design lead own different rules |
| 7 | The majority of picks, or one file for each person | A majority gives an average, and separate files give no shared taste |
| 8 | Print the rules only in `new` and `guide` | An agent runs those to build the review page, after the work is done |
| 9 | Let a shared page bring its rules | A stranger's page could then tell your agent what to do |
| 10 | Only add rules | Models follow each rule less as the list grows |
| 11 | Trust every accepted rule | A rule in a file does not prove that an agent follows it |
| 12 | A dashboard built into Tinkerdown | A page can already show rows and counts, and each team wants other numbers |
| 13 | Show revenue, adoption and customer satisfaction | They change for many other reasons, so the page would suggest a cause it cannot know |
| 13 | Show only the share accepted unchanged | It also rises when reviewers stop looking |

Taste is kept as written rules only. The review also considered past picks as examples beside the rules, and left them out because the agent would read more on every build.

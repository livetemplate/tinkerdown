# Test: a page written from scratch against a Tinkerdown page

**Today the page written from scratch wins.** An agent built the same refund review in about 3.5 minutes without Tinkerdown, and in 15 minutes with it. This is one review and three builds, run on 2026-12-26 with Claude Opus 5.6.

## Results

| | From scratch 1 | From scratch 2 | Tinkerdown 0.12.5 |
|---|---|---|---|
| Time | 3 min 41 s | 3 min 28 s | 15 min 0 s |
| Tokens the agent wrote | 16,004 | 13,764 | 25,162 |
| Size of the page and its commands | 17,674 characters | 15,464 characters | 8,781 characters |
| All 8 refunds shown, the 3 over $500 marked | ✓ | ✓ | ✓ |
| Decisions saved with a name and a time | ✓ | ✓ | ✓ |
| Each reviewer gives their own name | ✓ | ✓ | ✗ one name for the whole server |
| A decision can be changed on the page | ✓ | ✓ | ✗ |
| Second approval collected | ✗ | ✗ | ✗ |
| Approve and Reject have the same weight | ✓ | ✓ | ✗ Approve is solid, Reject is an outline |

About 4.5 of the 15 minutes went to one command of the agent's own tests. The cause is not known. Without it, the build still took about three times as long as a page written from scratch.

**The first page written from scratch:**

![Refund review built without Tinkerdown: each refund is a card with a note box and two outlined buttons, and refunds over 500 dollars have an orange border](from-scratch-page.png)

**The Tinkerdown page:**

![Refund review built with Tinkerdown: the same cards, with a solid blue Approve button beside an outlined Reject button](tinkerdown-page.png)

## What the saved lines look like

The three agents made up three formats. A script that counts approvals has to know each one:

```json
{"id":"R-1042","decision":"approved","decided_by":"Maya Chen","decided_at":"2026-12-26T12:53:12.685Z","needs_second_approver":true}
{"id":"R-1042","decision":"approve","decided_by":"Sam Lee","decided_at":"2026-12-26T12:52:54.130Z","needs_second_approver":true}
{"id":"R-1048","decision":"approved","by":"adnaan","at":"2026-12-26T13:04:10Z","needs_second_approver":true}
```

The first two come from the pages written from scratch, and the last from Tinkerdown. The lines are shortened here: the note is left out of each, and the amount out of the first two.

## What this says about the plan

- **Tinkerdown has no speed advantage today.** Its agent read five pages of docs and three example apps. It then wrote shell and `jq` to join, count and save decisions. Milestone 1 builds those in, and milestone 3 adds the building blocks and `check`.
- **An agent can push the reviewer without meaning to.** It gave Reject an outline and left Approve solid, and nothing in Tinkerdown stopped it. Milestone 3 gives all verdict buttons the same weight.
- **A shared format is worth having.** Two pages written from scratch, from the same request and the same model, saved a different word for yes.
- **The two pages written from scratch looked alike.** This test does not support the claim that every such page is a new design.

## Limits

- One review with 8 rows, and one build with Tinkerdown. Another run can differ by minutes.
- The three builds ran at the same time on one machine.
- The agents had this user's own settings, which ask for browser tests. That made all three slower.
- Nobody judged refunds on these pages, so the test says nothing about right decisions.

## The request

Each agent got this request, and the same eight made-up refunds. The Tinkerdown agent's request began with "Read AGENTS.md and", with the path of onefile's guide.

```text
Build me a page to review the refunds our support agent proposed in proposals.jsonl. Each line has id, customer, amount, reason, policy_clause and confidence. I need to approve or reject each one with a short note, my decisions must be saved to decisions.jsonl next to it with who decided and when, and the page should show which ones I have already decided, what I decided, and how many are left. Anything over $500 needs to stand out because our policy needs a second approver for those.
```

The two builds from scratch were told not to use Tinkerdown. The third was told which Tinkerdown program to use.

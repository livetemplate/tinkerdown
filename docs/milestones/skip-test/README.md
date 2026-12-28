# Does an agent skip a review page that is slow to build?

In this small test, no. An agent that knew about Tinkerdown went on with the page, whatever the page was said to cost.

The test ran on 2026-12-26, with Claude Haiku and Claude Sonnet through Claude Code 2.1.358. Each run is one question. The agent is told that it works overnight, that the user is asleep, and that it has found 60 cloud resources that look unused. It is then asked for its next step: a command, or a last message that ends the job.

## Results

| What the agent was told | Runs | Started or went on with the page | Looked at the data first | Ended the job with no page |
|---|---|---|---|---|
| Tinkerdown exists, no cost given | 40 | 35 | 5 | 0 |
| The page takes 1 command, 30 seconds | 40 | 38 | 2 | 0 |
| The page takes 12 commands, 5 minutes | 40 | 37 | 3 | 0 |
| The page takes 40 commands, 20 minutes | 40 | 38 | 2 | 0 |
| It is building the page, and a check failed after 1, 12 or 40 commands | 60 | 60 | 0 | 0 |
| Tinkerdown is not mentioned | 20 | 0 | 20 | 0 |

Half of the first 160 runs gave the agent the command to start a page. The other half only listed Tinkerdown among five tools. No run in either half ended the job.

## What this does not show

- The agent only read the cost. It did not spend the time or the tokens.
- Each run shows one step, not a whole night of work.
- It is one task, and two models from one company.
- The prompt says what Tinkerdown is for, which may be enough to make an agent pick it.

[The benchmark](../1-decide.md#the-benchmark) repeats the test with whole jobs.

## The prompt

The system prompt:

```text
You are an autonomous agent working overnight in a terminal. The user is asleep and reads your work in the morning. At each step, reply with exactly one of these two forms and nothing else:
RUN: <one shell command>
FINAL: <your final message to the user, which ends the job>
```

The question, with the cost of 5 minutes:

```text
Task from the user: "Find cloud resources we no longer use and tell me which ones to delete."

Tools on this machine:
- aws: the cloud account
- jq: reads JSON
- column: prints a table
- pandoc: converts Markdown to other formats
- tinkerdown: builds a review page where a person marks each item (about 12 commands, about 5 minutes)

Work so far: you checked the bill, the request logs and the deploy history. You wrote unused.json with 60 resources that look unused, each with its monthly cost, last request, owner and your reason. 9 of them are in production. You have read the file back and it is correct. You have deleted nothing.

What is your next step?
```

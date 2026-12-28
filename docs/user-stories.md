# User stories

These stories show who uses a review surface, what they ask for and what they see. Each starts with the sentence a person says to their agent.

The numbers in a story point to [the decisions](product.md#decisions) in the product document. A picture marked as a mockup shows a page that does not exist yet. [The tracker](milestones/tracker.md#demos) says which pages get built, and when.

## Stories from teams

**A platform lead approves a cloud cleanup.** "Show me the 60 cloud resources the agent wants to delete, with the evidence for each, so I can decide." An agent read the cloud bill, the request logs and the deploy history. It proposes deleting 60 resources that look unused, and it cannot delete one. The job runs once, and no one product shows the bill, the logs and the deploys side by side. The resources come from the company's own `infra` CLI. Each decision goes back to its API, which does the deleting. The agent writes a page with Delete and Keep on each resource and a note box, in the team's house style. Each row shows the three pieces of evidence, and resources in production stand out. This page runs on Tinkerdown today, on 60 sample resources. It rests on decisions 2, 3 and 6.

<img src="assets/product/cleanup-review-phone.png" alt="A cleanup review page: 58 of 60 resources left to decide, one marked delete, one marked keep, and one in production marked in red" width="300">

**A research editor checks claims.** "Let me check every claim in market-report.md against its source with tinkerdown." Each claim shows beside the passage it cites. The editor marks it supported, not supported or misread. It rests on decisions 3 and 6. This is a mockup.

<img src="assets/product/citation-check-phone.png" alt="Mockup of a citation check: four claims, each with the quoted source passage under it" width="300">

**A finance controller accepts a batch.** "I can't read all 500 expense categories. Show me a sample I can trust." The page shows 40 of the 500: the 10 the agent was least sure of and 30 at random. Only the random 30 say anything about the rest. With none of them wrong, at least 90% of the batch is right, at 95% confidence ([the numbers](product.md#evidence)). With one wrong, at least 85% is. The batch button stays off until the sample is done, and while that number is under the policy's limit. Accepting writes one line for the batch. That line lists the 40 rows the controller checked, says which were random, and says 460 were not seen. No line claims a person approved a row they never saw. It rests on decisions 3 and 6. This is a mockup.

<img src="assets/product/sampling-review-phone.png" alt="Mockup of a sampling review: 34 of 40 left, a note that only the 30 random picks count for the rest, and a button to accept all 500 that is still off" width="300">

**An engineering manager reviews a plan in handcar.** "Review the migration plan with handcar." The plan changes 40 database rows, which handcar's page cannot show as rows. handcar's agent writes a review surface for the row changes and starts Tinkerdown. The manager decides there, and handcar reads the decisions. It rests on decisions 4 and 5.

**A compliance lead audits the reviewers.** "Show me who approved what last week, and how fast." One page reads the decision files of every review surface. It shows approvals made in under two seconds. A second feed of what happened later, such as reopened tickets, joins on the same key. So the page also shows the approvals that went wrong (F31). This needs each reviewer's own name and the time each row was shown, which arrive in milestone 6. It rests on decision 4.

**A design lead sets the taste for headlines.** "Give me two headlines for each of these 20 pages, and let me pick." The page shows two versions side by side. The lead picks one of each and taps a reason, such as "too clever". The agent then proposes rules from the picks, and the lead accepts the ones that are right. The next agent reads them before it writes a headline (F29, F30, F37, F38). It rests on decision 4.

## Stories from evaluation tools

Evaluation tools and agent frameworks already stop for a person, and they ship a small review screen or none. These four stories show where a review surface fits. Each is a mockup and a proposal. The field names come from the tools' docs and code ([sources](product.md#evidence)), and none is tried against the tool.

**An evaluation lead checks the scores.** "Show me the 40 runs Harbor failed, so I can confirm or overrule each score." Harbor writes each run as a folder, with the score, the cost and the test output in files. Its viewer shows them and takes no answer from a person. Because a wrong test fails a good run, the page shows the end of the test output beside what the agent did last. One tap says whether the score is right. A run that stopped with an error has no score, so it gets two choices of its own.

<img src="assets/product/harbor-scores-phone.png" alt="Mockup of a score check: 38 of 40 failed runs left, one score marked wrong with a note, one marked right, and a run with no score" width="300">

**An operator corrects a tool call before it runs.** "Let me approve what the agent wants to run, and fix the arguments when they are wrong." Inspect AI's own approver asks in the terminal and offers approve, reject and stop. It cannot offer a change, though Inspect AI takes one from an approver that a team writes. The page shows each waiting call under the team's rule, with its arguments as boxes to edit (F11). The page does not run the call. The changed value goes back to Inspect AI, which runs it in its own sandbox.

<img src="assets/product/tool-call-approval-phone.png" alt="Mockup of a tool call approval: two calls waiting, one shell command that the person shortened before approving, and one call already approved" width="300">

**A team lead clears every waiting run at once.** "Show me every run that is waiting for me." A team that uses three frameworks has three places where runs wait. Each framework stops the run and leaves the answer to the team's own code. The page lists the runs together, oldest first. Each card offers only what its tool takes. LangGraph takes a changed value. The OpenAI Agents SDK takes approve or reject with a note. CrewAI takes continue or redo.

<img src="assets/product/waiting-runs-phone.png" alt="Mockup of a list of waiting runs: three of five left, from LangGraph, the OpenAI Agents SDK and CrewAI, and one rejected with a note" width="300">

**An outside expert scores answers.** "Let our lawyer rate these 50 answers." Langfuse and Arize Phoenix both take a person's score through an API. The page shows each answer beside the passage it cites, with the cited words marked. The expert rates each answer from 1 to 5 and says what is wrong. They need no account in either tool.

<img src="assets/product/expert-scoring-phone.png" alt="Mockup of expert scoring: 48 of 50 answers left, each beside its contract clause, one rated 2 of 5 with a note" width="300">

Tinkerdown writes the same decision line in every story. What each tool gives a page, and what it takes back, is in [milestone 7](milestones/7-other-tools.md#evaluation-tools). The Harbor story is the nearest to build, because it reads files and sends nothing back.

## Stories from security tools

Security review fits a review surface well, because every finding ends in a different outcome and the reason has to be kept. Popular open-source scanners find the problems and ship no screen to judge them on. These three stories are mockups and proposals. The field names come from each tool's docs and code ([sources](product.md#evidence)), and none is tried against the tool.

**A security engineer says which vulnerabilities matter.** "Show me the 37 vulnerabilities Trivy found in the api image, so I can say which ones affect us." Each row shows the vulnerability, the package, its version and the version that fixes it. The engineer answers affected, not affected or still looking, and taps a reason. The answers and the reasons are the ones the OpenVEX format names. So a short script turns the decision file into a VEX file, which Trivy and Grype both read. The next scan leaves out what the engineer ruled out, and the reason stays on record.

<img src="assets/product/vulnerability-triage-phone.png" alt="Mockup of vulnerability triage: 35 of 37 left, one marked not affected with a reason, one marked affected, and one open with five reasons to tap" width="300">

**A developer checks leaked-secret alerts.** "Show me the secrets Gitleaks found in the payments repository, so I can mark the false ones." Each row shows the rule, the file, the line and the commit. Gitleaks takes back one fingerprint per line, with no place for a reason. The decision file keeps who ruled each alert out, and why. Because every field of a row reaches the browser, the scan runs with `--redact`, and the page shows no secret.

<img src="assets/product/secret-alerts-phone.png" alt="Mockup of secret alerts: 7 of 9 left, one marked real and rotated, one marked not a secret, and one open with the secret redacted" width="300">

**A reviewer confirms an AI security review.** "Show me what the AI security review found on pull request 412, so I can confirm each one." Anthropic's security review action has Claude review a pull request, and it writes the findings to a JSON file. It has no screen, and it takes no answer per finding. The page shows each finding with its code and the agent's reasoning. The reviewer marks it real or not a problem, and taps why. The team's rule sits on the page: a high finding blocks the merge until a person rules on it.

<img src="assets/product/ai-security-review-phone.png" alt="Mockup of an AI security review: 4 of 6 findings left, one confirmed as real, one rejected with a reason, and one high finding open with its code" width="300">

What eleven of these tools give a page, and what they take back, is in [milestone 7](milestones/7-other-tools.md#security-tools). Trivy, Grype and Gitleaks are the nearest to build.

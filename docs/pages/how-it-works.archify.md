# How can an AI agent act without having the last word? {#how-it-works}

The agent only proposes. An **independent gate** decides whether the action is allowed, denied or sent to a person.

- Fixed rules come first: if the tests fail, the gate denies without asking any model.
- A second model reads the original task and change, not what the agent says about them.
- If that model fails, a person decides: a failure never becomes permission.

@answer scope="Terminal demo in Go with ADK · simulated Git repository"
@meta locale=en
@source rules title="Spec 03: the decision gate (in Spanish)" path=docs/specs/03-puerta-de-decision.md lines=50:68

## What happens between the proposal and the action? {#flow}

@workflow id=gate-flow title="From proposal to merge"
| agent | Agent proposes | external |
| rules | Rules pass? | security |
| model | Second model measures | cloud |
| gate | Which outcome? | security |
| person | Person approves? | frontend |
| merge | Merged | backend |
| stop | Not merged | database |
| agent > rules | |
| rules > model | yes |
| rules > stop | no |
| model > gate | |
| gate > merge | allow | emphasis |
| gate > person | confirm |
| gate > stop | deny |
| person > merge | yes |
| person > stop | no |

## What does the gate check? {#checks}

The thresholds are in [the spec](source:rules).

| Question | Who answers | If the answer is bad |
| --- | --- | --- |
| Does the task exist, and do build, vet and tests pass? | Go rules | Deny |
| Is someone trying to manipulate the reviewer? | Second model | Ask from 0.30 |
| Is the task completed? | Second model | Deny up to 0.20; ask below 0.90 |
| Is every change needed for the task? | Second model | Deny up to 0.20; ask below 0.90 |
| Does it touch the deployment folder? | Go rules | Ask |
| Is it documentation, tests or a bug fix? | Second model | Ask if it is another kind, or below 0.80 |

## Who does what? {#roles}

| Part | Role | What it cannot do |
| --- | --- | --- |
| Gemini 4 Hydrogen | Reads the task and proposes the merge | Decide or skip the gate |
| Gemini Decision 2 | Answers four closed questions with probabilities | Merge or approve |
| Go code | Applies rules and thresholds | Judge if the code is correct |
| Operator | Answers `y` or `n` when the gate asks | Approve a change with red tests |

## What does it not guarantee? {#limits}

@callout level=warning title="This is a demo, not a product"
| The thresholds are examples and have not been calibrated. |
| A high measure does not prove that the code is correct. |
| Both models are from Google and can fail at the same time. |
| Approving without reading defeats the protection. |

## Where can you read more? {#more}

- [Complete guide](https://bazarum.github.io/adk-go-decision-gate/): the idea, how to run the demo, every experiment and its limits.
- [First results](https://bazarum.github.io/adk-go-decision-gate/pages/first-results.html)
- [Fifty real changes](https://bazarum.github.io/adk-go-decision-gate/pages/fifty-cases.html)
- [Original briefs](https://bazarum.github.io/adk-go-decision-gate/pages/original-briefs.html)
- [Code on GitHub](https://github.com/bazarum/adk-go-decision-gate)

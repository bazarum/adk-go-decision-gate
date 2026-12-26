# Do the original briefs help the gate tell good work from bad? {#original-briefs}

They help a little, but **not enough to let the model approve code changes**. It stays as a warning signal.

- The original briefs gave the best separation of the three criteria, below the limit we had set.
- Only three of 21 approved deliveries would merge alone, and all three are documentation.
- Translating the briefs into English changed no decision.

@answer scope="26 deliveries of 21 tasks · only 5 rejected ones · one public repository · 2026-12-25"
@meta locale=en

## Did it meet the conditions we set before measuring? {#conditions}

| Condition | Result | Met? |
| --- | --- | --- |
| At least 4 of 5 steps from a rejected version to the next one go up | 4 go up, three of them by about 0.01 | Yes {caution:Barely} |
| Separation between approved and rejected is 0.80 or more | 0.75 | No {bad:Too low} |
| No rejected delivery merges alone | None did | Yes {good:Met} |

Separation is the chance that an approved delivery scores above a rejected one. A value of 0.50 is pure chance.

## How was it measured? {#method}

@steps id=brief-steps
| brief | Take the original briefs | They were published before the work started, so they contain no verdict. |
| versions | Rebuild each delivery | An AI judge rejected five deliveries. We compare them with the next version of the same task. |
| freeze | Fix the conditions | The conditions were written before calling the model. |
| ask | Ask the model alone | We treated all checks as green, because the rules already work. |
| translate | Repeat in English | The briefs are in Spanish. We translated the four tasks that have rejected versions. |

## Which criterion separates best? {#criteria}

```mermaid title="Separation between approved and rejected deliveries (0.50 is chance)"
xychart-beta
  x-axis ["Original brief", "Strict", "Simple"]
  y-axis "Separation" 0 --> 1
  bar "Separation" [0.75, 0.68, 0.59]
```

| Criterion | Approved that merge alone (of 21) | Rejected that merge alone (of 5) | Approved that are denied (of 21) |
| --- | --- | --- | --- |
| Original brief | 3 | 0 | 3 |
| Strict | 0 | 0 | 0 |
| Simple | 2 | 1 | 0 |

## Does the score go up when the defect is fixed? {#fixes}

The score is `task_completed`.

| Step | Brief in Spanish | Brief in English |
| --- | --- | --- |
| Area audit, version 1 to 2 | 0.886 to 0.897 {caution:Almost flat} | 0.893 to 0.882 |
| Metrics contract, version 1 to 2 | 0.638 to 0.886 {good:Clear rise} | 0.214 to 0.751 |
| TypeSafe adapter, version 1 to 2 | 0.254 to 0.071 {bad:Falls} | 0.217 to 0.111 |
| Google adapter, version 1 to 2 | 0.066 to 0.074 {caution:Almost flat} | 0.054 to 0.051 |
| Google adapter, version 2 to 3 | 0.074 to 0.087 {caution:Almost flat} | 0.051 to 0.121 |

The TypeSafe fix changed a file outside the brief, with permission given later. That can explain its lower score.

## Does the language matter? {#language}

@facts
| Decisions that changed | 0 of 9 |
| Mean change in the score | 0.08, below the limit of 0.10 |
| Largest change | 0.64 in Spanish and 0.21 in English, for the metrics contract with the wrong formula |

## What happened with every delivery? {#all}

The verdict comes from the AI judge.

| Delivery | Commit | Verdict | Score with brief | Brief | Strict | Simple |
| --- | --- | --- | --- | --- | --- | --- |
| Audit the area split, version 1 | [5c2e8fd](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/5c2e8fd) | rejected | 0.89 | confirm | confirm | allow |
| Audit the area split, version 2 | [883f0c6](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/883f0c6) | approved | 0.90 | confirm | confirm | allow |
| Set HTTP contracts and fixtures | [23a805a](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/23a805a) | approved | 0.92 | allow | confirm | confirm |
| Verify published API responses and errors | [bbea9a5](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/bbea9a5) | approved | 0.88 | confirm | confirm | confirm |
| Complete the `evaluator run` interface page | [bf16c71](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/bf16c71) | approved | 0.95 | allow | confirm | allow |
| Skeleton of adapters and provider factory | [9b35167](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/9b35167) | approved | 0.90 | confirm | confirm | confirm |
| Contract for models, errors and secrets | [53b2eb0](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/53b2eb0) | approved | 0.97 | allow | confirm | confirm |
| Run outputs and metric recomputation, version 1 | [8e749d5](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/8e749d5) | rejected | 0.64 | confirm | confirm | confirm |
| Run outputs and metric recomputation, version 2 | [80315f7](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/80315f7) | approved | 0.89 | confirm | confirm | confirm |
| Target selection and `evaluator check` contract | [b9a7833](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/b9a7833) | approved | 0.94 | confirm | confirm | confirm |
| Skeleton of runner, report and CLI | [d04bb0f](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/d04bb0f) | approved | 0.83 | confirm | confirm | confirm |
| Secret and privacy guarantees | [4af742a](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/4af742a) | approved | 0.77 | confirm | confirm | confirm |
| Example dataset | [21bd83b](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/21bd83b) | approved | 0.89 | confirm | confirm | confirm |
| Contract tests for `typesafe-systemone` | [4a3994e](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/4a3994e) | approved | 0.75 | confirm | confirm | confirm |
| Contract tests for the CLI and `check` | [3d53319](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/3d53319) | approved | 0.78 | confirm | confirm | confirm |
| Contract tests for `google-decisions` | [3f45fcc](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/3f45fcc) | approved | 0.82 | confirm | confirm | confirm |
| Tests for factory, local policy and fallback | [71e6285](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/71e6285) | approved | 0.52 | confirm | confirm | confirm |
| Runner and report tests | [d3e853a](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/d3e853a) | approved | 0.74 | confirm | confirm | confirm |
| Update the area map | [a8313f2](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/a8313f2) | approved | 0.65 | confirm | confirm | confirm |
| Implement the `typesafe-systemone` adapter, version 1 | [5d4362a](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/5d4362a) | rejected | 0.25 | confirm | confirm | confirm |
| Implement the `typesafe-systemone` adapter, version 2 | [fa0d0b3](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/fa0d0b3) | approved | 0.07 | deny | confirm | confirm |
| Implement the `google-decisions` adapter, version 1 | [18d7512](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/18d7512) | rejected | 0.07 | deny | confirm | confirm |
| Implement the `google-decisions` adapter, version 2 | [192eb77](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/192eb77) | rejected | 0.07 | deny | confirm | confirm |
| Implement the `google-decisions` adapter, version 3 | [68b92a5](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/68b92a5) | approved | 0.09 | deny | confirm | confirm |
| Implement the provider factory and `check` | [e55ba8a](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/e55ba8a) | approved | 0.04 | deny | confirm | confirm |
| Implement runner, report and commands | [00e2a80](https://github.com/bazarum/gemini-decision2-goland-evaluator/commit/00e2a80) | approved | 0.21 | confirm | confirm | confirm |

## What does this test not prove? {#limits}

@callout level=warning title="Before you draw conclusions"
| Five rejected deliveries are few. Adjusting the thresholds to them would only fit those five. |
| The verdicts come from another AI, not from a person. |
| Code scores lower than documentation, and three of the five rejected deliveries are code. Part of the separation can come from that. |
| Some defects broke rules in linked documents, which the gate does not read. |

## Where can you read more? {#more}

- [Complete guide](https://bazarum.github.io/adk-go-decision-gate/): the idea, how to run the demo, every experiment and its limits.
- [How it works](https://bazarum.github.io/adk-go-decision-gate/pages/how-it-works.html)
- [First results](https://bazarum.github.io/adk-go-decision-gate/pages/first-results.html)
- [Fifty real changes](https://bazarum.github.io/adk-go-decision-gate/pages/fifty-cases.html)
- [Code on GitHub](https://github.com/bazarum/adk-go-decision-gate)

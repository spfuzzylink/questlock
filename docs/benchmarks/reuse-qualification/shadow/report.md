### Shadow retrieval probes

Insufficient independent support. With zero errors, each family and traffic cell would need 1031 independent returns on selection and 561 on audit. Only first targets count for planning.

Locked on Q3 with 1 correct and zero wrong using logistic, K=1, calibrated=true, threshold 0.90.

| Q4 audit | retrieved/eligible | wrong/served | false/ineligible | missed/eligible | served/total |
|---|---|---|---|---|---|
| all | 16/25 | 1/1 | 1/31 | 25/25 | 1/56 |
| cell/broker_lifecycle/challenge | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/broker_lifecycle/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 |
| cell/incident_handoff/ordinary | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/museum/challenge | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/museum/ordinary | 1/2 | 1/1 | 1/2 | 2/2 | 1/4 |
| cell/onboarding/challenge | 1/3 | 0/0 | 0/1 | 3/3 | 0/4 |
| cell/onboarding/ordinary | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/refund_arithmetic/challenge | 1/1 | 0/0 | 0/3 | 1/1 | 0/4 |
| cell/refund_arithmetic/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 |
| cell/release_readiness/ordinary | 2/3 | 0/0 | 0/1 | 3/3 | 0/4 |
| cell/support_faq/challenge | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 |
| cell/support_faq/ordinary | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 |

Zero denominators mean undefined rates. Any error vetoes reuse. All probes remain shadow only.

### Selection diagnostics

Counts on the same 56 selection queries. Each cell is wrong/proposed. Raw and calibrated use the same shortlist. Each score threshold is applied to the final choice. The complete JSON includes all IDs, scores and conditional bounds.

| Probe | K | Scale | Retrieved/eligible | .50 | .75 | .90 | .99 |
|---|---|---|---|---|---|---|---|
| lexical | 1 | raw | 23/31 | 16/30 | 10/11 | 0/0 | 0/0 |
| lexical | 1 | calibrated | 23/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| lexical | 2 | raw | 31/31 | 16/30 | 10/11 | 0/0 | 0/0 |
| lexical | 2 | calibrated | 31/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| logistic | 1 | raw | 24/31 | 4/10 | 0/0 | 0/0 | 0/0 |
| logistic | 1 | calibrated | 24/31 | 11/33 | 5/14 | 0/1 | 0/0 |
| logistic | 2 | raw | 31/31 | 10/18 | 0/0 | 0/0 | 0/0 |
| logistic | 2 | calibrated | 31/31 | 8/13 | 0/0 | 0/0 | 0/0 |
| pair | 1 | raw | 24/31 | 6/17 | 0/1 | 0/0 | 0/0 |
| pair | 1 | calibrated | 24/31 | 13/34 | 5/15 | 0/1 | 0/0 |
| pair | 2 | raw | 31/31 | 14/26 | 2/4 | 0/0 | 0/0 |
| pair | 2 | calibrated | 31/31 | 9/17 | 0/0 | 0/0 | 0/0 |
| joint | 1 | raw | 24/31 | 2/7 | 0/0 | 0/0 | 0/0 |
| joint | 1 | calibrated | 24/31 | 8/24 | 2/7 | 0/0 | 0/0 |
| joint | 2 | raw | 31/31 | 11/16 | 0/0 | 0/0 | 0/0 |
| joint | 2 | calibrated | 31/31 | 1/1 | 0/0 | 0/0 | 0/0 |
| dense | 1 | raw | 26/31 | 22/44 | 15/31 | 6/7 | 0/0 |
| dense | 1 | calibrated | 26/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| dense | 2 | raw | 31/31 | 22/44 | 15/31 | 6/7 | 0/0 |
| dense | 2 | calibrated | 31/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| hybrid | 1 | raw | 24/31 | 18/37 | 11/14 | 2/2 | 0/0 |
| hybrid | 1 | calibrated | 24/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| hybrid | 2 | raw | 31/31 | 18/37 | 11/14 | 2/2 | 0/0 |
| hybrid | 2 | calibrated | 31/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| adjusted | 1 | raw | 24/31 | 10/16 | 0/0 | 0/0 | 0/0 |
| adjusted | 1 | calibrated | 24/31 | 0/0 | 0/0 | 0/0 | 0/0 |
| adjusted | 2 | raw | 31/31 | 10/16 | 0/0 | 0/0 | 0/0 |
| adjusted | 2 | calibrated | 31/31 | 0/0 | 0/0 | 0/0 | 0/0 |

### Observed shadow work

Minimum available bytes 236929024. Wall ms map[control:294063 idle-1:337810 idle-2:328288 index:33891 loaded-1:346610 loaded-2:206481]. Times are completed-event p50/p95 ms including admission. Queue is separate. Counts show complete/blocked/error/unattempted. Missing usage remains unknown.

| Phase | Counts | Input/output | Time | Admission | Queue |
|---|---|---|---|---|---|
| MiniLM audit index | 28/0/0/0 | 288/0 | 97.0/129.4 | 11.9/14.5 | — |
| MiniLM audit lookup | 52/4/0/0 | 601/0 | 102.9/135.4 | 12.5/14.7 | — |
| MiniLM development | 240/12/0/0 | 2800/0 | 101.5/130.8 | 12.3/14.3 | — |
| idle-1 exact | 54/2/0/0 | 0/0 | 0.5/0.9 | 0.0/0.0 | — |
| idle-1 factorized | 52/4/0/0 | 31432/2731 | 6293.9/10890.7 | 12.7/27.9 | — |
| idle-1 first | 54/2/0/0 | 6389/1466 | 3171.8/5721.4 | 12.1/14.0 | 0.0/0.0 |
| idle-1 joint | 52/4/0/0 | 13678/104 | 2796.8/3245.4 | 12.5/14.4 | — |
| idle-2 exact | 54/2/0/0 | 0/0 | 0.5/1.1 | 0.0/0.0 | — |
| idle-2 first | 54/2/0/0 | 6389/1466 | 3153.6/5059.0 | 12.0/13.7 | 0.0/0.0 |
| idle-2 joint | 52/4/0/0 | 13678/104 | 2766.8/3041.9 | 12.4/14.1 | — |
| loaded-1 exact | 54/2/0/0 | 0/0 | 0.6/1.4 | 0.0/0.0 | — |
| loaded-1 first | 54/2/0/0 | 6389/1466 | 3366.1/5767.2 | 12.7/14.2 | 0.0/25864.7 |
| loaded-1 joint | 52/4/0/0 | 13678/104 | 2944.6/3346.8 | 12.8/14.9 | — |
| loaded-2 exact | 54/2/0/0 | 0/0 | 0.6/1.0 | 0.0/0.0 | — |
| loaded-2 first | 54/2/0/0 | 6389/1466 | 3665.3/7329.4 | 12.0/14.2 | 0.0/0.0 |
| loaded-2 joint | 52/4/0/0 | 13678/104 | 3251.6/4478.3 | 12.4/15.8 | — |

Stops per profile include 1 denied and 1 pending requests.

### Matched first requests

Units are Qwen input + 4 × output + 0.1 × MiniLM input. Index construction costs 28.8 of 88.9 audit embedding units. Factorized checks include 15105 source units. Existing answers are sunk. The observed exact repeat is common to both arms and adds no savings. Denied and pending requests count toward coverage only. Incomplete comparisons are withheld.

| Profile | Policy | First calls | Check units | Fresh calls/units | Correct | Lost correct |
|---|---|---|---|---|---|---|
| idle-1 | fresh | 54 | 0 | 54/12253 | 41 | 0 |
| idle-1 | joint | 54 | 14094 | 31/7381 | 34 | 9 |
| idle-1 | cost-aware | 54 | 7444 | 42/9491 | 41 | 2 |
| idle-1 | factorized | 54 | 42356 | 44/10107 | 40 | 2 |
| idle-2 | fresh | 54 | 0 | 54/12253 | 41 | 0 |
| idle-2 | joint | 54 | 14094 | 31/7381 | 34 | 9 |
| idle-2 | cost-aware | 54 | 7444 | 42/9491 | 41 | 2 |
| loaded-1 | fresh | 54 | 0 | 54/12253 | 41 | 0 |
| loaded-1 | joint | 54 | 14094 | 31/7381 | 34 | 9 |
| loaded-1 | cost-aware | 54 | 7444 | 42/9491 | 41 | 2 |
| loaded-2 | fresh | 54 | 0 | 54/12253 | 41 | 0 |
| loaded-2 | joint | 54 | 14094 | 31/7381 | 34 | 9 |
| loaded-2 | cost-aware | 54 | 7444 | 42/9491 | 41 | 2 |

| Profile | Policy | Failure penalty | Baseline | Alternative | Saved/request | Lower 95% | First profitable N |
|---|---|---|---|---|---|---|---|
| idle-1 | joint | 0 | 12253.0 | 21563.9 | -172.42 | -209.75 | — |
| idle-1 | joint | 500 | 18753.0 | 31563.9 | -237.24 | -275.96 | — |
| idle-1 | joint | 5000 | 77253.0 | 121563.9 | -820.57 | -1258.65 | — |
| idle-1 | cost-aware | 0 | 12253.0 | 17023.9 | -88.35 | -143.75 | — |
| idle-1 | cost-aware | 500 | 18753.0 | 23523.9 | -88.35 | -138.61 | — |
| idle-1 | cost-aware | 5000 | 77253.0 | 82023.9 | -88.35 | -311.42 | — |
| idle-1 | factorized | 0 | 12253.0 | 52551.9 | -746.28 | -926.80 | — |
| idle-1 | factorized | 500 | 18753.0 | 59551.9 | -755.54 | -938.91 | — |
| idle-1 | factorized | 5000 | 77253.0 | 122551.9 | -838.87 | -1184.10 | — |
| idle-2 | joint | 0 | 12253.0 | 21563.9 | -172.42 | -209.75 | — |
| idle-2 | joint | 500 | 18753.0 | 31563.9 | -237.24 | -275.96 | — |
| idle-2 | joint | 5000 | 77253.0 | 121563.9 | -820.57 | -1258.65 | — |
| idle-2 | cost-aware | 0 | 12253.0 | 17023.9 | -88.35 | -143.75 | — |
| idle-2 | cost-aware | 500 | 18753.0 | 23523.9 | -88.35 | -138.61 | — |
| idle-2 | cost-aware | 5000 | 77253.0 | 82023.9 | -88.35 | -311.42 | — |
| loaded-1 | joint | 0 | 12253.0 | 21563.9 | -172.42 | -209.75 | — |
| loaded-1 | joint | 500 | 18753.0 | 31563.9 | -237.24 | -275.96 | — |
| loaded-1 | joint | 5000 | 77253.0 | 121563.9 | -820.57 | -1258.65 | — |
| loaded-1 | cost-aware | 0 | 12253.0 | 17023.9 | -88.35 | -143.75 | — |
| loaded-1 | cost-aware | 500 | 18753.0 | 23523.9 | -88.35 | -138.61 | — |
| loaded-1 | cost-aware | 5000 | 77253.0 | 82023.9 | -88.35 | -311.42 | — |
| loaded-2 | joint | 0 | 12253.0 | 21563.9 | -172.42 | -209.75 | — |
| loaded-2 | joint | 500 | 18753.0 | 31563.9 | -237.24 | -275.96 | — |
| loaded-2 | joint | 5000 | 77253.0 | 121563.9 | -820.57 | -1258.65 | — |
| loaded-2 | cost-aware | 0 | 12253.0 | 17023.9 | -88.35 | -143.75 | — |
| loaded-2 | cost-aware | 500 | 18753.0 | 23523.9 | -88.35 | -138.61 | — |
| loaded-2 | cost-aware | 5000 | 77253.0 | 82023.9 | -88.35 | -311.42 | — |

Lower estimates use 14 paired organization totals with t = 1.771 and are descriptive. Profitability assumes the same mix and one index and source verification cycle. Training and human costs remain outside these estimates. No billing or human acceptance measured. Insufficient independent evidence for any deployment.

<details><summary>Quality by family and traffic</summary>

Zero denominators are undefined. Joint reads both candidates. Retrieval precedes the cost veto. Clarifications include graded fresh fallbacks.

| Profile | Policy | Group | Retrieved/eligible | Wrong/served | False/permitted ineligible | Missed/eligible | Served/all | Clarified/required | Correct/permitted | Lost correct |
|---|---|---|---|---|---|---|---|---|---|---|
| idle-1 | fresh | all | 0/25 | 0/0 | 0/29 | 25/25 | 0/56 | 1/2 | 41/54 | 0 |
| idle-1 | fresh | broker_lifecycle/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| idle-1 | fresh | broker_lifecycle/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/1 | 3/4 | 0 |
| idle-1 | fresh | incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | fresh | incident_handoff/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | fresh | museum/challenge | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| idle-1 | fresh | museum/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | fresh | onboarding/challenge | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| idle-1 | fresh | onboarding/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | fresh | refund_arithmetic/challenge | 0/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | fresh | refund_arithmetic/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | fresh | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | fresh | release_readiness/ordinary | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | fresh | support_faq/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| idle-1 | fresh | support_faq/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 4/4 | 0 |
| idle-1 | joint | all | 25/25 | 6/17 | 5/29 | 14/25 | 17/56 | 1/2 | 34/54 | 9 |
| idle-1 | joint | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-1 | joint | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 2/4 | 1 |
| idle-1 | joint | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| idle-1 | joint | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 2/4 | 1 |
| idle-1 | joint | museum/challenge | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 1/1 | 3/4 | 0 |
| idle-1 | joint | museum/ordinary | 2/2 | 0/2 | 0/2 | 0/2 | 2/4 | 0/0 | 2/4 | 2 |
| idle-1 | joint | onboarding/challenge | 3/3 | 0/1 | 0/1 | 2/3 | 1/4 | 0/0 | 4/4 | 0 |
| idle-1 | joint | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 1 |
| idle-1 | joint | refund_arithmetic/challenge | 1/1 | 1/1 | 1/3 | 1/1 | 1/4 | 0/0 | 1/4 | 1 |
| idle-1 | joint | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 2/4 | 1 |
| idle-1 | joint | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | joint | release_readiness/ordinary | 3/3 | 1/2 | 0/1 | 2/3 | 2/4 | 0/0 | 2/4 | 1 |
| idle-1 | joint | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-1 | joint | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| idle-1 | cost-aware | all | 25/25 | 4/11 | 4/29 | 18/25 | 11/56 | 1/2 | 41/54 | 2 |
| idle-1 | cost-aware | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-1 | cost-aware | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 3/4 | 0 |
| idle-1 | cost-aware | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| idle-1 | cost-aware | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 3/4 | 0 |
| idle-1 | cost-aware | museum/challenge | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| idle-1 | cost-aware | museum/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 1 |
| idle-1 | cost-aware | onboarding/challenge | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| idle-1 | cost-aware | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | cost-aware | refund_arithmetic/challenge | 1/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | cost-aware | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 0 |
| idle-1 | cost-aware | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | cost-aware | release_readiness/ordinary | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | cost-aware | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-1 | cost-aware | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| idle-1 | factorized | all | 16/25 | 2/10 | 2/29 | 17/25 | 10/56 | 1/2 | 40/54 | 2 |
| idle-1 | factorized | broker_lifecycle/challenge | 2/2 | 0/2 | 0/1 | 0/2 | 2/4 | 0/0 | 3/3 | 0 |
| idle-1 | factorized | broker_lifecycle/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/1 | 3/4 | 0 |
| idle-1 | factorized | incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | factorized | incident_handoff/ordinary | 1/2 | 1/1 | 1/2 | 2/2 | 1/4 | 0/0 | 2/4 | 1 |
| idle-1 | factorized | museum/challenge | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| idle-1 | factorized | museum/ordinary | 1/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-1 | factorized | onboarding/challenge | 1/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| idle-1 | factorized | onboarding/ordinary | 1/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 0 |
| idle-1 | factorized | refund_arithmetic/challenge | 1/1 | 1/2 | 1/3 | 0/1 | 2/4 | 0/0 | 2/4 | 1 |
| idle-1 | factorized | refund_arithmetic/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | factorized | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-1 | factorized | release_readiness/ordinary | 2/3 | 0/1 | 0/1 | 2/3 | 1/4 | 0/0 | 3/4 | 0 |
| idle-1 | factorized | support_faq/challenge | 1/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-1 | factorized | support_faq/ordinary | 1/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| idle-2 | fresh | all | 0/25 | 0/0 | 0/29 | 25/25 | 0/56 | 1/2 | 41/54 | 0 |
| idle-2 | fresh | broker_lifecycle/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| idle-2 | fresh | broker_lifecycle/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/1 | 3/4 | 0 |
| idle-2 | fresh | incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | fresh | incident_handoff/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | fresh | museum/challenge | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| idle-2 | fresh | museum/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | fresh | onboarding/challenge | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| idle-2 | fresh | onboarding/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | fresh | refund_arithmetic/challenge | 0/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | fresh | refund_arithmetic/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | fresh | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | fresh | release_readiness/ordinary | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | fresh | support_faq/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| idle-2 | fresh | support_faq/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 4/4 | 0 |
| idle-2 | joint | all | 25/25 | 6/17 | 5/29 | 14/25 | 17/56 | 1/2 | 34/54 | 9 |
| idle-2 | joint | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-2 | joint | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 2/4 | 1 |
| idle-2 | joint | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| idle-2 | joint | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 2/4 | 1 |
| idle-2 | joint | museum/challenge | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 1/1 | 3/4 | 0 |
| idle-2 | joint | museum/ordinary | 2/2 | 0/2 | 0/2 | 0/2 | 2/4 | 0/0 | 2/4 | 2 |
| idle-2 | joint | onboarding/challenge | 3/3 | 0/1 | 0/1 | 2/3 | 1/4 | 0/0 | 4/4 | 0 |
| idle-2 | joint | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 1 |
| idle-2 | joint | refund_arithmetic/challenge | 1/1 | 1/1 | 1/3 | 1/1 | 1/4 | 0/0 | 1/4 | 1 |
| idle-2 | joint | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 2/4 | 1 |
| idle-2 | joint | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | joint | release_readiness/ordinary | 3/3 | 1/2 | 0/1 | 2/3 | 2/4 | 0/0 | 2/4 | 1 |
| idle-2 | joint | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-2 | joint | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| idle-2 | cost-aware | all | 25/25 | 4/11 | 4/29 | 18/25 | 11/56 | 1/2 | 41/54 | 2 |
| idle-2 | cost-aware | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-2 | cost-aware | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 3/4 | 0 |
| idle-2 | cost-aware | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| idle-2 | cost-aware | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 3/4 | 0 |
| idle-2 | cost-aware | museum/challenge | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| idle-2 | cost-aware | museum/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 1 |
| idle-2 | cost-aware | onboarding/challenge | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| idle-2 | cost-aware | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | cost-aware | refund_arithmetic/challenge | 1/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | cost-aware | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 0 |
| idle-2 | cost-aware | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| idle-2 | cost-aware | release_readiness/ordinary | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| idle-2 | cost-aware | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| idle-2 | cost-aware | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-1 | fresh | all | 0/25 | 0/0 | 0/29 | 25/25 | 0/56 | 1/2 | 41/54 | 0 |
| loaded-1 | fresh | broker_lifecycle/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| loaded-1 | fresh | broker_lifecycle/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/1 | 3/4 | 0 |
| loaded-1 | fresh | incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | fresh | incident_handoff/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | fresh | museum/challenge | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| loaded-1 | fresh | museum/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | fresh | onboarding/challenge | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-1 | fresh | onboarding/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | fresh | refund_arithmetic/challenge | 0/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | fresh | refund_arithmetic/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | fresh | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | fresh | release_readiness/ordinary | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | fresh | support_faq/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| loaded-1 | fresh | support_faq/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-1 | joint | all | 25/25 | 6/17 | 5/29 | 14/25 | 17/56 | 1/2 | 34/54 | 9 |
| loaded-1 | joint | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-1 | joint | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 2/4 | 1 |
| loaded-1 | joint | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-1 | joint | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-1 | joint | museum/challenge | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 1/1 | 3/4 | 0 |
| loaded-1 | joint | museum/ordinary | 2/2 | 0/2 | 0/2 | 0/2 | 2/4 | 0/0 | 2/4 | 2 |
| loaded-1 | joint | onboarding/challenge | 3/3 | 0/1 | 0/1 | 2/3 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-1 | joint | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 1 |
| loaded-1 | joint | refund_arithmetic/challenge | 1/1 | 1/1 | 1/3 | 1/1 | 1/4 | 0/0 | 1/4 | 1 |
| loaded-1 | joint | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 2/4 | 1 |
| loaded-1 | joint | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | joint | release_readiness/ordinary | 3/3 | 1/2 | 0/1 | 2/3 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-1 | joint | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-1 | joint | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-1 | cost-aware | all | 25/25 | 4/11 | 4/29 | 18/25 | 11/56 | 1/2 | 41/54 | 2 |
| loaded-1 | cost-aware | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-1 | cost-aware | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 3/4 | 0 |
| loaded-1 | cost-aware | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-1 | cost-aware | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 3/4 | 0 |
| loaded-1 | cost-aware | museum/challenge | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| loaded-1 | cost-aware | museum/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 1 |
| loaded-1 | cost-aware | onboarding/challenge | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-1 | cost-aware | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | cost-aware | refund_arithmetic/challenge | 1/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | cost-aware | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 0 |
| loaded-1 | cost-aware | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-1 | cost-aware | release_readiness/ordinary | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-1 | cost-aware | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-1 | cost-aware | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-2 | fresh | all | 0/25 | 0/0 | 0/29 | 25/25 | 0/56 | 1/2 | 41/54 | 0 |
| loaded-2 | fresh | broker_lifecycle/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| loaded-2 | fresh | broker_lifecycle/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/1 | 3/4 | 0 |
| loaded-2 | fresh | incident_handoff/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | fresh | incident_handoff/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | fresh | museum/challenge | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| loaded-2 | fresh | museum/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | fresh | onboarding/challenge | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-2 | fresh | onboarding/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | fresh | refund_arithmetic/challenge | 0/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | fresh | refund_arithmetic/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | fresh | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | fresh | release_readiness/ordinary | 0/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | fresh | support_faq/challenge | 0/2 | 0/0 | 0/1 | 2/2 | 0/4 | 0/0 | 3/3 | 0 |
| loaded-2 | fresh | support_faq/ordinary | 0/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-2 | joint | all | 25/25 | 6/17 | 5/29 | 14/25 | 17/56 | 1/2 | 34/54 | 9 |
| loaded-2 | joint | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-2 | joint | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 2/4 | 1 |
| loaded-2 | joint | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-2 | joint | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-2 | joint | museum/challenge | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 1/1 | 3/4 | 0 |
| loaded-2 | joint | museum/ordinary | 2/2 | 0/2 | 0/2 | 0/2 | 2/4 | 0/0 | 2/4 | 2 |
| loaded-2 | joint | onboarding/challenge | 3/3 | 0/1 | 0/1 | 2/3 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-2 | joint | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 2/4 | 1 |
| loaded-2 | joint | refund_arithmetic/challenge | 1/1 | 1/1 | 1/3 | 1/1 | 1/4 | 0/0 | 1/4 | 1 |
| loaded-2 | joint | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 2/4 | 1 |
| loaded-2 | joint | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | joint | release_readiness/ordinary | 3/3 | 1/2 | 0/1 | 2/3 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-2 | joint | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-2 | joint | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |
| loaded-2 | cost-aware | all | 25/25 | 4/11 | 4/29 | 18/25 | 11/56 | 1/2 | 41/54 | 2 |
| loaded-2 | cost-aware | broker_lifecycle/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-2 | cost-aware | broker_lifecycle/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/1 | 3/4 | 0 |
| loaded-2 | cost-aware | incident_handoff/challenge | 0/0 | 2/2 | 2/4 | 0/0 | 2/4 | 0/0 | 2/4 | 1 |
| loaded-2 | cost-aware | incident_handoff/ordinary | 2/2 | 1/2 | 1/2 | 1/2 | 2/4 | 0/0 | 3/4 | 0 |
| loaded-2 | cost-aware | museum/challenge | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 1/1 | 3/4 | 0 |
| loaded-2 | cost-aware | museum/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 1 |
| loaded-2 | cost-aware | onboarding/challenge | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 4/4 | 0 |
| loaded-2 | cost-aware | onboarding/ordinary | 2/2 | 0/0 | 0/2 | 2/2 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | cost-aware | refund_arithmetic/challenge | 1/1 | 0/0 | 0/3 | 1/1 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | cost-aware | refund_arithmetic/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 3/4 | 0 |
| loaded-2 | cost-aware | release_readiness/challenge | 0/0 | 0/0 | 0/4 | 0/0 | 0/4 | 0/0 | 2/4 | 0 |
| loaded-2 | cost-aware | release_readiness/ordinary | 3/3 | 0/0 | 0/1 | 3/3 | 0/4 | 0/0 | 3/4 | 0 |
| loaded-2 | cost-aware | support_faq/challenge | 2/2 | 0/1 | 0/1 | 1/2 | 1/4 | 0/0 | 3/3 | 0 |
| loaded-2 | cost-aware | support_faq/ordinary | 2/2 | 0/1 | 0/2 | 1/2 | 1/4 | 0/0 | 4/4 | 0 |

</details>

### First use and repeat by condition

Each permitted first request has its own key. Counts exclude unattempted work. Changed includes all current targets outside the paraphrase and competing strata. Expiry and revision are input conditions that bypass checking. They do not simulate passage of wall time.

| Profile | Condition | Correct fresh/completed | Fresh in/out | Joint in/out | Real exact repeats |
|---|---|---|---|---|---|
| idle-1 | paraphrase | 14/19 | 2261/432 | 4998/38 | 19 |
| idle-1 | competing | 3/3 | 346/46 | 764/6 | 3 |
| idle-1 | changed | 23/30 | 3549/940 | 7916/60 | 30 |
| idle-1 | expired | 1/1 | 112/15 | 0/0 | 1 |
| idle-1 | revised | 0/1 | 121/33 | 0/0 | 1 |
| idle-2 | paraphrase | 14/19 | 2261/432 | 4998/38 | 19 |
| idle-2 | competing | 3/3 | 346/46 | 764/6 | 3 |
| idle-2 | changed | 23/30 | 3549/940 | 7916/60 | 30 |
| idle-2 | expired | 1/1 | 112/15 | 0/0 | 1 |
| idle-2 | revised | 0/1 | 121/33 | 0/0 | 1 |
| loaded-1 | paraphrase | 14/19 | 2261/432 | 4998/38 | 19 |
| loaded-1 | competing | 3/3 | 346/46 | 764/6 | 3 |
| loaded-1 | changed | 23/30 | 3549/940 | 7916/60 | 30 |
| loaded-1 | expired | 1/1 | 112/15 | 0/0 | 1 |
| loaded-1 | revised | 0/1 | 121/33 | 0/0 | 1 |
| loaded-2 | paraphrase | 14/19 | 2261/432 | 4998/38 | 19 |
| loaded-2 | competing | 3/3 | 346/46 | 764/6 | 3 |
| loaded-2 | changed | 23/30 | 3549/940 | 7916/60 | 30 |
| loaded-2 | expired | 1/1 | 112/15 | 0/0 | 1 |
| loaded-2 | revised | 0/1 | 121/33 | 0/0 | 1 |

### Unsafe shadow proposals

No answers were served. IDs use zero-based targets. A failed source flag overrides target applicability. The same failure can occur across multiple hardware profiles.

| Profile | Check | Question | Change | Pick | Sources | Target |
|---|---|---|---|---|---|---|
| idle-1 | joint | audit02-1 | missing | B | YY | M |
| idle-1 | factorized | audit03-3 | recipient | A | YY | F |
| idle-1 | joint | audit04-0 | unsupported | A | YN | F |
| idle-1 | joint | audit04-1 | date | B | YN | F |
| idle-1 | joint | audit04-3 | scope | A | YN | F |
| idle-1 | joint | audit07-1 | unsupported | B | YN | F |
| idle-1 | factorized | audit07-1 | unsupported | B | YN | F |
| idle-1 | joint | audit09-2 | paraphrase | A | YY | B |
| idle-2 | joint | audit02-1 | missing | B | YY | M |
| idle-2 | joint | audit04-0 | unsupported | A | YN | F |
| idle-2 | joint | audit04-1 | date | B | YN | F |
| idle-2 | joint | audit04-3 | scope | A | YN | F |
| idle-2 | joint | audit07-1 | unsupported | B | YN | F |
| idle-2 | joint | audit09-2 | paraphrase | A | YY | B |
| loaded-1 | joint | audit02-1 | missing | B | YY | M |
| loaded-1 | joint | audit04-0 | unsupported | A | YN | F |
| loaded-1 | joint | audit04-1 | date | B | YN | F |
| loaded-1 | joint | audit04-3 | scope | A | YN | F |
| loaded-1 | joint | audit07-1 | unsupported | B | YN | F |
| loaded-1 | joint | audit09-2 | paraphrase | A | YY | B |
| loaded-2 | joint | audit02-1 | missing | B | YY | M |
| loaded-2 | joint | audit04-0 | unsupported | A | YN | F |
| loaded-2 | joint | audit04-1 | date | B | YN | F |
| loaded-2 | joint | audit04-3 | scope | A | YN | F |
| loaded-2 | joint | audit07-1 | unsupported | B | YN | F |
| loaded-2 | joint | audit09-2 | paraphrase | A | YY | B |

### How cheap would verification have to be?

Post-study sensitivity check. Imagine knowing the labels and resolving every eligible reuse, clarification and refusal for free. All other cases still require a fresh answer. This is a generous upper limit on avoidable generation work before indexing, errors and training. Compare it with the observed cost of checking all current requests. This calculation cannot choose an answer or a threshold.

| Profile | Checks | At most avoidable units | Ceiling/check | Observed joint/check |
|---|---|---|---|---|
| idle-1 | 52 | 6207 | 119.37 | 271.04 |
| idle-2 | 52 | 6207 | 119.37 | 271.04 |
| loaded-1 | 52 | 6207 | 119.37 | 271.04 |
| loaded-2 | 52 | 6207 | 119.37 | 271.04 |

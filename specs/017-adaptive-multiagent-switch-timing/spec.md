# Spec: Concurrency-Aware Agent & Subagent Tracking and Adaptive Switch Timing

- **Status:** `completed`
- **Profile:** `fullstack`
- **Created:** `2026-11-30`

## Objective (What & Why)
- **What:** Track live counts of running root agents, spawned child subagents, and child tool processes separately in real time, and dynamically adapt both the proactive switch threshold headroom and the safe switch boundary window according to how many agents and subagents are concurrently active.
- **Why:** Running multiple parallel agents and subagents burns quota several times faster than a single session while simultaneously reducing the chance of a global full-idle pause, and interrupting an in-flight subagent is far costlier than switching between root agent steps; adapting switch timing to live agent/subagent counts prevents both premature subagent interruption and late `0%` quota exhaustion.
- **Target Users:** Operators running multiple concurrent autonomous agents, background schedules, and subagent workflows.

## Boundaries
- **Always do:** Count both root agents and child subagents toward active session protection while excluding child subagents from post-switch user prompt injection; prioritize waiting for active subagents and child tool commands to reach zero before recycling the assistant service whenever emergency quota reserve allows; surface live agent and subagent counts on the status API and dashboard.
- **Ask first:** Modifying stored account credentials or user configuration defaults on disk.
- **Never do:** Ignore running subagents during idle-gate evaluation when a parent conversation is waiting; commit personal email addresses or tokens.

## Acceptance Criteria (Given / When / Then)
- **AC-1:** Given a live session where root conversations and spawned child subagents (`rootConversationId != id`) are running, When the activity detector and gate evaluate system state, Then `ActiveAgentCount` (root agents), `ActiveSubagentCount` (child subagents), and `ActiveTurnCount` (`ActiveAgentCount + ActiveSubagentCount`) are tracked and exposed accurately—keeping the safety gate locked even when a parent conversation is idle while its child subagent is still running.
- **AC-2:** Given multiple concurrent root agents and/or subagents are active, When automatic switch trigger evaluation runs, Then effective threshold headroom scales up dynamically (`+1.5%` per extra concurrent agent above 1 and `+2.0%` per active subagent, capped at `+8%`) so high-burn multi-agent workloads begin seeking a safe switch window proactively before exhausting quota.
- **AC-3:** Given an automatic or manual switch prepares to recycle the assistant service while agents, subagents, or child commands are active, When adaptive boundary selection runs, Then single-agent turns get up to `30s` to finish naturally, sessions with active subagents (above `7%` reserve) extend waiting up to `45s` until `ActiveSubagentCount == 0` and `ActiveRanCount == 0`, and continuous multi-agent loops select the lowest-concurrency step boundary (`ActiveSubagentCount == 0` and `ActiveRanCount == 0`) before switching and waking all root agents.
- **AC-4:** Given a root conversation with background tasks or subagents receives a native server-restart wakeup notice right as post-switch continuation runs, When the first continuation call collides transiently after advancing the trajectory step count, Then the coordinator detects `stepCount > preSendSteps` before retrying and sends zero duplicate continuation prompts.

## Clarifications & Open Questions
- Resolved: Operator explicitly requested tracking active agent and subagent counts continuously to determine flexible, error-free switch timing.

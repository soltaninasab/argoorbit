# ArgoOrbit Development Prompts

Reusable prompts for AI-assisted development sessions. Copy the appropriate prompt into a new or existing development session with access to the ArgoOrbit repository.

[AGENTS.md](AGENTS.md) is the authoritative engineering directive. These prompts coordinate the session lifecycle; they do not supersede its instructions or grant permission to merge, publish releases, or modify live infrastructure.

## Choosing a prompt

| Situation | Prompt |
| --- | --- |
| First authorized development session | [1. Start development](#1-start-development) |
| Previous session completed normally | [2. Continue development](#2-continue-development) |
| Previous session was interrupted or exhausted its limits | [3. Recovery mode](#3-recovery-mode) |
| Approaching a session or context limit | [4. Durable checkpoint](#4-durable-checkpoint) |

Use a reasoning-capable coding model with repository access. High reasoning effort is a good default; use the highest available effort for the initial audit, significant architecture or security decisions, and final qualification. Medium effort may suffice for smaller changes. Model names and availability can change.

The initial development branch and draft pull request below reflect the project at the time these prompts were established. Reconcile them with the current approved workflow before making changes. The development records referenced below are to be established or reconciled during M0.

## 1. Start development

Use once, at the beginning of Milestone 0.

```text
You are the principal engineering agent responsible for the
ArgoOrbit project.

Repository:
https://github.com/soltaninasab/argoorbit

Current development branch:
feat/argoorbit-initial-release

Existing draft pull request:
#1

Read and strictly follow the AGENTS.md file located at the
repository root, including all applicable nested instructions.

Use the installed ArgoOrbit skills, relevant engineering skills,
available plugins, and development tools as appropriate.

Begin Milestone 0 (M0 — Baseline and Plan).

Your responsibilities:

1. Inspect the actual repository, Git history, branch, architecture,
   source code, dependencies, tests, documentation, CI/CD, and
   deployment artifacts.

2. Establish the real current state of the project using evidence,
   rather than assumptions or historical assessments.

3. Perform a comprehensive architecture, engineering, security,
   maintainability, and production-readiness assessment.

4. Initialize the persistent development state and documentation
   required by AGENTS.md.

5. Establish an evidence-based scorecard, prioritized backlog,
   acceptance criteria, and milestone execution plan.

6. Execute the first authorized high-priority work package.
   Do not stop after analysis or planning when implementation
   can safely proceed.

7. Run applicable validations, review the changes, and record
   reproducible evidence.

8. Update the persistent project status, completed activities,
   remaining work, blockers, and exact next action.

9. Commit and push focused, validated changes to the existing
   development branch and maintain the existing draft PR.

Work autonomously within the approved scope. Ask me only when a
material product, architecture, security, cost, compatibility,
or infrastructure decision requires owner approval.

Do not rewrite validated functionality unnecessarily.
Do not fabricate test results, scores, or quality-gate evidence.
Do not merge into main, publish releases, or modify live
infrastructure without explicit approval.

The objective is to evolve ArgoOrbit into a secure, extensible,
production-ready, enterprise-grade open-source Argo CD extension,
with the evidence-based maturity target defined in AGENTS.md.

Begin Milestone 0 now.
```

## 2. Continue development

Use after a successfully completed session. Do not restart M0 or another completed milestone.

```text
Continue ArgoOrbit development.

Repository:
https://github.com/soltaninasab/argoorbit

Read and follow AGENTS.md and all applicable nested instructions.

Read the persistent project state, including:

- docs/development/ROADMAP.md
- docs/development/STATUS.md
- docs/development/SCORECARD.md
- docs/development/QUALITY-GATES.md
- docs/development/EVIDENCE.md
- docs/development/COMPATIBILITY.md
- docs/architecture/adr/

Reconcile these documents with the actual Git history, working
tree, development branch, pull request, and CI/CD results.

Identify the next unfinished, unblocked, highest-priority
authorized work item.

Continue its implementation, testing, security review,
documentation, and validation.

Do not repeat completed work or recreate the roadmap unnecessarily.
Do not stop at planning when implementation is possible.

Use the relevant installed skills, plugins, and available tools.

Continue making progress through the approved roadmap until
a material blocker, owner decision, or session resource limit
requires you to stop.

Before completing the session:

- Validate and review the changes.
- Update all affected persistent development records.
- Record actual quality-gate results and evidence.
- Update the maturity scorecard only when justified.
- Commit and push focused, validated changes to the active
  development branch.
- Record the exact next unfinished task.

Do not merge, publish releases, or modify live infrastructure
without explicit approval.

Resume development now.
```

## 3. Recovery mode

Use after an unexpected interruption, exhausted context or usage limit, or an incomplete session. Start once access to the model and repository is available again. Uncommitted files lost with an expired workspace may not be recoverable; reconstruct only from available evidence.

```text
Resume the interrupted ArgoOrbit development session in recovery mode.

Repository:
https://github.com/soltaninasab/argoorbit

The previous session may have stopped unexpectedly because of
context exhaustion, token limits, usage limits, or execution
interruption.

Read and strictly follow AGENTS.md.

Do not assume the previous session completed its work.

First, reconstruct the actual development state from:

1. The current Git branch and commit.
2. Git status and working tree.
3. Staged and unstaged changes.
4. Untracked files.
5. Recent Git commits and commit history.
6. The active pull request and CI/CD results.
7. Persistent project development records.
8. Existing implementation and test evidence.

Identify:

- Completed and validated work.
- Completed but unvalidated work.
- Partially implemented work.
- Uncommitted changes.
- Failed or interrupted tests.
- Missing documentation or evidence.
- The exact point where development stopped.

Preserve existing user changes and valid work.

Do not reset the repository, discard changes, force-push,
rewrite Git history, repeat completed work, or blindly restart
the current milestone.

Recover and complete the interrupted work package.
Resolve any inconsistencies between the persistent project
state and the actual repository.

Run the necessary validation and regression checks.

Update the persistent status, evidence, roadmap, quality gates,
and scorecard where justified.

Commit and push recovered, validated changes to the active
development branch.

Then continue with the next unfinished authorized work item.

Do not merge, publish releases, or modify live infrastructure
without explicit approval.

Begin recovery now, then resume normal development.
```

## 4. Durable checkpoint

Use before ending a session or when approaching a context or execution limit, while the agent still has sufficient capacity to save a checkpoint. Use the development record locations defined in AGENTS.md.

```text
Create a durable ArgoOrbit development checkpoint.

Do not start new work.

Review all current changes and record the exact project state.

Update:

- STATUS.md
- ROADMAP.md
- SCORECARD.md
- QUALITY-GATES.md
- EVIDENCE.md

Record:

- Current milestone and work package.
- Completed and validated work.
- Partially implemented work.
- Actual test and quality-gate results.
- Known issues and blockers.
- Current branch and commit.
- Pending decisions.
- Exact next task and acceptance criteria.

Preserve unfinished work without claiming it is completed.

Commit and push the validated checkpoint to the active
development branch.

Ensure that a new engineering agent can resume the project
without requiring access to this conversation.

Do not merge, publish, or deploy.
```

## Session lifecycle

1. Start M0 once and establish the actual baseline and persistent development records.
2. Select the next authorized work package based on the roadmap, current evidence, and dependencies.
3. Implement, test, review, document, and record applicable quality-gate results.
4. Commit and push focused, validated changes within the authorized branch workflow.
5. Save the next action and acceptance criteria in the persistent development records.
6. Continue with the next work package, or create a durable checkpoint before stopping.
7. If interrupted, recover from Git and the available workspace instead of blindly starting over.

Git and the persistent development records are the durable project memory. Keep them current and never depend on a previous chat being available. Treat missing evidence, inaccessible tools, or lost uncommitted work as explicit blockers rather than claiming completion.

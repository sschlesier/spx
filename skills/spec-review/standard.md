# The spec standard

A spec is a ticket or a plan. It is good when an agent with no human to ask can implement
it from the spec plus the repo.

A spec states intent and outcomes: what must be true when the work is done, and why. How to
get there is the implementer's call. The spec must still answer every question an
implementer would otherwise have to ask the person, meaning anything that would change
behavior, data or scope. Choices about files, functions and approach are not those
questions; leave them to the implementer, who logs them. The test for any detail is
whether choosing it differently would change behavior, data or scope; if not, leave it
out. Name a file or function only when it is a real constraint, and never cite line
numbers, which go stale.

The specs live in the spx store. The repo's `AGENTS.md` (or `CLAUDE.md`) adds repo specifics: verification
commands, flags, areas, entry points.

## Parts

| Part                    | Holds                                                                                              | Required        |
| ----------------------- | -------------------------------------------------------------------------------------------------- | --------------- |
| **Title**               | Short imperative title                                                                             | yes             |
| **Outcome**             | One sentence: what is different when this is done, and for whom. Not a task list.                  | yes             |
| **Context**             | Why it matters, current behavior, links                                                            | when useful     |
| **Out of scope**        | What not to do, where there's a plausible way to overreach                                         | when real       |
| **Acceptance criteria** | A checklist of statements testable by observing behavior (`- [ ] …`)                               | yes             |
| **Verification**        | Exact commands that prove the criteria hold. Manual steps only as the exception in "Verification policy". | yes             |
| **Steps to reproduce**  | For bugs: steps, expected vs. actual                                                               | bugs            |
| **Design**              | Decisions that change behavior, data, scope or an interface others depend on, with their answers; constraints; flags. Not implementation approach. | when real       |
| **Steps**               | Ordered steps, only where the order matters (a migration) or the person supplied them              | optional        |
| **Boundaries**          | `Stop and ask if: …` / `Don't touch: …`, specific to this spec                                     | when real       |
| **Log**                 | Questions, assumptions, completion notes. Append-only.                                             | as work happens |

Write a part only when it has real content. Never leave an empty heading.

In the spec file a part is a line starting `## ` (`## Acceptance criteria`, `## Verification`, `## Log`), and a criterion is a top-level `- [ ] ` item under `## Acceptance criteria`. A label such as `Acceptance criteria:` or `**Acceptance criteria**` is not a section, and spx does not read it. `spx help --skill` shows a complete example spec.

## Checklist

| #   | Item                    | Good when                                                                                                                  |
| --- | ----------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| 1   | **Outcome**             | One sentence, what changes and for whom.                                                                                   |
| 2   | **Acceptance criteria** | Each is observable behavior. No "works well" or "is clean". No more criteria than the outcome needs; overlapping ones are merged. |
| 3   | **Verification**        | Automated and runnable: the repo's standard checks plus the tests that prove each criterion. Any manual step meets "Verification policy". |
| 4   | **Scope**               | Out of scope is written where overreach is plausible. Flagged changes are marked (see Flags).                              |
| 5   | **Size**                | Fits one PR and one agent session. If not, split it and link the parts as dependencies. An epic is never worked directly. |
| 6   | **Dependencies**        | Each exists and is expected to finish first, or the spec says what to stub. Missing test infrastructure is a dependency (see "Verification policy"). |
| 7   | **No open decisions**   | Every "should we X or Y?" is answered, with the answer written in Design. Every criterion and decision carries a source mark, and no `[default]` that changes behavior, data or scope is left unasked. |
| 8   | **Constraints**         | Performance, compatibility, security, "don't touch X", where they apply.                                                   |
| 9   | **Autonomy boundaries** | Anything specific to this spec the agent must stop and ask about. The default rule always applies; write only exceptions.  |
| 10  | **Test expectations**   | Says which behaviors and edge cases the tests must cover, and follows the repo's test conventions. Doesn't prescribe test code. |

When drafting, fill every item you can from the repo and sensible defaults. Write each
default as a decision in Design so it can be overruled; it must not look like an
assumption. Then ask only about the gaps, with a proposed answer for each.

### Verification policy

Verification is automated by default. The goal is that each piece of work leaves the repo
able to prove its own behavior, so the infrastructure to test it is part of the work.

- **Every criterion is proven by an automated check** (test, command output, script) that
  the implementer runs and the review re-runs. Don't add a manual step to cover a criterion
  a test could cover, or as a safety net on top of one.
- **Manual verification is allowed only** when an automated test is impossible or
  impractical because of a dependency that can't readily be mocked, faked or run locally
  (real hardware, a third-party service with no sandbox, a production-only system). Name
  that dependency in the step, say why it can't be mocked, and give the expected result.
  "Looks right" and "tried it by hand" are not reasons.
- **Missing test infrastructure is not a reason for a manual step.** If the repo lacks the
  harness, fixtures, mocks or CI wiring the criteria need, the spec says so. Either include
  building it in this spec's scope (as an acceptance criterion), or, when it is large or
  shared, split it into a prerequisite spec and list it in `depends-on`. Propose which in
  review; it is a scope decision, so ask.
- **Screenshots are valid evidence for visual criteria.** Prefer one captured by an
  automated script (browser or simulator driven by a test), so it re-runs. The person
  looking at it is for judging how it looks, not for proving that the behavior works, and
  it isn't a manual step needing an unmockable dependency. Don't use a screenshot where an
  assertion on state or output would prove the same thing.
- **Mock at the boundary.** Prefer fakes, recorded fixtures or local stand-ins for the
  dependency over skipping the test. A manual step is the last resort after that.

### Source marks

Every acceptance criterion and every Design decision ends with a mark saying where it came
from, so the person can see which parts they never said:

- `[you]`: the person stated it, or answered it in this review.
- `[repo]`: it follows from the repo as it is: existing behavior, conventions, docs.
- `[default]`: the agent chose it; neither the person nor the repo settles it.

A `[default]` that changes behavior, data or scope is a gap: ask about it, with the default
as the proposed answer. The person's answer makes it `[you]`. A `[default]` that changes
none of those stays as it is, listed for the person but not asked. Keep the mark at the end
of a criterion's text, after its last word, so criterion numbering is unaffected.

### Flags

Mark these in Design when they apply, and only those that apply:

- **data migration**: schema or stored-data changes
- **public API**: anything outside callers depend on
- **config change**: environment, deploy, infrastructure or secrets setup

A repo can add its own flags.

## Default blocking rule

While implementing, stop and ask only when a gap would change **public behavior, data, or
scope**. For anything else, record the assumption in the Log and continue. Boundaries can
tighten this rule for one spec.

## Questions by type

Prompts for drafting, not required parts. Ask only those that apply.

- **bug:** steps to reproduce; expected vs. actual; environment; is there a regression
  test to add?
- **feature:** who uses it and from where (the repo's entry points: UI, CLI, API, jobs);
  which interfaces users or callers see change (pages, endpoints, commands); empty, error
  and loading states.
- **task / chore:** what "done" means concretely; what must keep working unchanged.
- **major dependency upgrade:** Design must require reading the release notes for every
  major version crossed (5 → 8 means 6, 7 and 8) and checking each breaking change against
  how the repo uses the package before changing anything. An acceptance criterion requires
  the completion note to list each breaking change as "affects us" (with file refs) or
  "doesn't affect us" (with a reason).

## Approval

- Only a person approves, by an explicit yes in the conversation. Being asked to review or
  "approve X" starts the review; it isn't the yes. In plan mode, accepting the plan is the
  yes.
- Implement only approved specs. Asked to work on an unapproved one, review it first
  rather than refusing.
- Changing an approved spec's Outcome, acceptance criteria, Design or Boundaries removes
  approval. It needs another review.
- Sending a spec back records the open questions as a Log entry starting
  `Needs clarification:`.
- Epics are never approved; their children are.

## Cold read

A cold read checks whether a spec can be implemented by an agent that knows **only the
spec and the repo**. Run it, without asking, when the spec spans more than one area of the repo or carries a
flag, or when you judge a read would catch something. Otherwise, ask only if you can name
a specific reason it might help (for example, one criterion rests on an assumption about
code you didn't read), and state that reason in the question. If you have no such reason,
don't run it and don't ask.

Run it in a fresh `general-purpose` subagent so no conversation context leaks in. The
subagent must not edit anything. Fill in `<HOW_TO_READ_SPEC>` (the spec's absolute path in the store,
`<root>/<project>/<slug>.md`, root from the store guide) and `<REPO_PATH>`; change nothing else, so results stay comparable.

```
You are about to implement a spec with no human available to answer questions.
Before writing any code, check whether the spec is implementable as written.

Spec: <HOW_TO_READ_SPEC>
Repository: <REPO_PATH>   (read AGENTS.md or CLAUDE.md first, if present)

Read the spec and explore the code it touches. Do not edit any files.

Blocking rule: a gap is BLOCKING only if resolving it differently would change public
behavior, data, or scope. Everything else is an ASSUMPTION you would state and proceed
with, including every choice of file, function or approach: those belong to the
implementer and are never gaps. The spec's Boundaries section, if present, can make more
things blocking.

Report exactly in this format:

VERDICT: pass | blocked

PLAN: (shows the spec is implementable; the spec is not expected to contain it)
1. <step: what changes, and where>
...

BLOCKING:
- <question> — why it's blocking (behavior/data/scope), and what you would otherwise
  have to guess
(or "none")

ASSUMPTIONS:
- <assumption you would make and proceed with>
(or "none")

SPEC ISSUES:
- <acceptance criteria that can't be proven by an automated test or command output,
  manual verification steps that a mock or fake could replace, test infrastructure the
  criteria need that neither exists nor is in scope or a dependency, verification that
  can't be run, contradictions between the spec and the code that change behavior, data
  or scope. Do not report wording, naming or line-number inaccuracies an implementer would
  resolve by reading the code>
(or "none")

OVER-SPECIFIED: (advisory, at most 3, most constraining first)
- <detail the spec dictates, such as line numbers, wrapper types, stub steps, or file and
  function names that are not a constraint, where choosing differently would not change
  behavior, data or scope. Never list a decision that would change them, such as an enum,
  a mapping table or an expected/unexpected split>
(or "none")
```

Any BLOCKING entry means the spec needs another pass, whatever VERDICT says. Many
ASSUMPTIONS about behavior, data or scope is a warning sign even on a pass. SPEC ISSUES are worth fixing but don't block
on their own. OVER-SPECIFIED entries are advisory: trim them from the spec, don't ask the
person about them, and don't let them affect the verdict.

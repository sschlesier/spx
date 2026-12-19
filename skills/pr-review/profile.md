# The review profile

Pass 2 clears concerns only by quoting written context. The profile is that context for
the repo: what it's for, how it's used, what must always hold, and which risks are accepted.

It lives in a `## Review profile` section of the repo's `AGENTS.md`, or `CLAUDE.md` if there
is no `AGENTS.md`. Changing it changes what reviews clear, so every change needs the person's
yes, like a spec.

## Format

```markdown
## Review profile

Purpose:   <what the app is for, and who uses it>
Deploy:    <where it runs, who can reach it>
Load:      <request or job volume>
Data:      <what it reads and writes; what's sensitive>
Staleness: <how stale data may be, where it matters>

Invariants:
- <must always hold, stated so a test could check it>

Accepted risks:
- <the risk and its impact>. Accepted by <name>, <YYYY-MM-DD>.
  Valid while: <condition that keeps it acceptable>

Coverage: <command, if the default for the language doesn't work>
Mutation: <tool command, if the repo uses one>
```

Omit lines without content.

- **Invariants** are the rules that must hold for this repo, such as "no URL returns a file
  outside a served root". Pass 1 checks hunks against them, and targeted mutation aims at them.
- **Accepted risks** need a `Valid while:` condition. When a diff breaks it (for example, a
  flag that exposes the server to the network), pass 2 restores the risk.

## No profile yet

On a repo's first review, draft one from the README, the code and the spec, and show it to
the person. It goes into the repo only after their yes, as its own commit on the PR branch:
`Add review profile`.

## Growing it

When the person answers an open decision or accepts a risk that's about the repo rather than
this PR, offer to add it to the profile as an invariant or an accepted risk. The same
question shouldn't need them twice.

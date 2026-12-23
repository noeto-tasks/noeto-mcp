# Writing the plan

A plan is a list of steps, each one a contract narrow enough that carrying it out takes no judgement.

One fenced `yaml` block, one entry per step, in this shape:

```yaml
- id: 07
  files: [internal/odds/calculator.go]
  intent: "Přidat metodu ApplyMargin(m float64) podle vzoru ApplyBoost výše"
  contract: |
    - signatura: func (c *Calculator) ApplyMargin(m float64) error
    - validace m: 0 < m < 1, jinak ErrInvalidMargin
    - žádné nové závislosti
  verify: "go build ./... && go test ./internal/odds/..."
  forbidden: "neměň veřejné API jiných balíčků, negeneruj nové soubory"
  status: open   # open | done | blocked — the only field that is ever rewritten
```

- **`id`** — stable, and it stays with the step for the life of the card. It is what a comment, a commit message and the next pass all refer to, so renumbering a plan destroys the only handle anyone has on it. Insert `07a` rather than shifting `08` down.
- **`files`** — the whitelist, as repository-relative paths. Nothing outside it may be touched by this step. A step that cannot name its files is not a step yet: split it, or go and find out.
- **`intent`** — one sentence saying what the step is for. Point at an existing thing to copy where there is one — "podle vzoru `ApplyBoost` výše" carries more of the house style than three lines of description.
- **`contract`** — what has to be true when the step is done: signatures, error values, boundaries, dependencies not to add. This is the part that gets checked, so write what *can* be checked.
- **`verify`** — the command that decides it, runnable as written from the repository root. When nothing can decide a step, say so in `contract` rather than inventing a command that always passes.
- **`forbidden`** — the limits this step is likely to be tempted past: public APIs of other packages, new files, new dependencies, reformatting. Only what is genuinely at risk here; a list of everything is a list nobody reads.
- **`status`** — `open` on every step when the plan is written, and **the only field that is ever rewritten**. Step 5 sets it from what the run reported. Everything above it is what was agreed before any code existed and stays that way: a step that turns out to be wrong is a finding for the report comment, not an edited contract, and replanning means new ids rather than a quiet rewrite of the old ones.

**The prose fields are in the language of the card**, like everything else that lands on it. Paths and commands are neither.

**Where it goes.** Write it to `plan.md` **outside the repository** — the working directory from the Context in `SKILL.md` when the repositories sit beside you, a temporary path when the working directory *is* the repository — and say where you put it. A stray untracked file in a working tree is one `git add -A` away from being in somebody's commit. Then `attach_document(card, markdown, filename: "plan.md")`: the card holds the copy that lasts, and step 1 of the next run reads it back. Step 5 writes the same file and the same name once more, with the run's `status` on each step.

**A plan is not an approval gate either.** Show it, take a correction if one comes, and go.

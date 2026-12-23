# Step 4 — Route, design document, optional plan, then implementation

1. **Pick the repository.** The repository listing in the Context of `SKILL.md` is the candidate set: the git working trees beside you, or `(this directory itself)` when you are already standing in the repository — in which case there is nothing to pick and nothing to change directory to. Otherwise infer the target from the card and **confirm it before changing directory** — a card that reads like API work can turn out to be a frontend fix. If the card genuinely spans two repositories, that is **two implementation runs and two commits**, not one; say so and take them in order. Note the confirmed set in `card.repos`, and on the next run offer it as the default rather than inferring again.

2. **Settle how it gets built**, before writing anything down — the route is part of the design, not a delivery detail. Two of them, and the card decides which one is honest:

   - **Proof of concept** — the shortest path to something running. No tests, no review, thrown away if the answer is no. Right when the card asks whether something is possible at all, or when the user wants to see the idea working before committing to it.
   - **Full implementation** — planning, tests, review, code that stays. Right when the card is work that ships.

   **Ask which one**, with `AskUserQuestion` — it is two discrete options. Skip the question only when the card or step 2 already answered it: "zkusit, jestli to jde" is a proof of concept, acceptance criteria are an implementation. Say which one you read it as either way.

   Note the answer in `card.route`.

   **Ask in the same call whether to plan it in detail**, as a second question. A plan is written down and attached before any code is (item 4), and it earns its cost when the work is large enough for a workflow to drift, when the card names files that must not move, or when the run is likely to be picked up again later. It is usually not worth it for a proof of concept, whose whole point is the shortest path to an answer — offer it anyway, and say that.

3. **Write the design document** and `attach_document(card, markdown)` — leave `filename` at its default, `design.md`. One stable name per card, overwritten in place. Use a second filename only for a genuinely different document, not for a second version of this one.

   The contract for its content is what makes it worth writing: **it does not describe what the code does** — that is read from the code next time, and a description of code goes stale the first time anyone touches it. It records what the code cannot:

   - what was chosen, and what was rejected, and why,
   - what was assumed,
   - what is still open,
   - **which route it was built as** — a proof of concept and an implementation leave code that means different things, and a month later nothing else in the repository says which one this was.

   The document is a **carrier of context, not an approval gate**. Nobody waits on it; the next pass over the card reads it back.

4. **Write the plan, if the user asked for one.** Read `plan-format.md` beside this file first: it has the step format, where the file goes and which field may change later. Without a plan, skip it.

5. **Delegate to whatever this installation has, and do not assume a name.** Read the skills and commands available in this session and pick the one whose own description matches the route: something prototype-oriented for a proof of concept, something end-to-end — plan, implement, test, review — for a full implementation. **Never hardcode a workflow name here.**

   Hand the chosen workflow the reformulated requirement the user confirmed in step 2 — as it stands, not re-summarised — and the absolute path of the target repository. It then owns how the work is done, and you do not second-guess it. That run shares this skill's permissions, which is why `Write` and `Edit` are in the header; they are never for implementing anything yourself.

   **When there is a plan, hand over its path too, and say it is binding.** The plan says what each step has to be true of; the workflow still owns how it gets there. `files` and `forbidden` are limits rather than suggestions, and `verify` is what closes a step. A workflow that finds a step wrong should say so and stop on it — a plan overtaken by what the code actually turned out to look like is a finding for step 5, not something to argue with mid-run.

   **Point it at the first step that is not `done`.** A plan picked up from an earlier run is continued, not restarted — the steps already carried out are in the repository, and doing them again is at best noise in the diff. Ask the workflow to report which ids it finished and which one it stopped on, because that is what step 5 writes back.

   **When the route you need has no workflow here**, say what you looked for and what you found. If the other route's workflow is the only one available, offer it as a choice rather than substituting it: quietly running a prototype workflow for work that ships, or a full one for a throwaway experiment, is a decision the user did not make. **When nothing matches at all, stop and hand the requirement to the user** rather than implementing it yourself.

6. **Do not commit.** A repository without feature branches makes an automatic commit an unreviewed push straight to `main`. The commit is the user's, through whatever commit workflow they use.

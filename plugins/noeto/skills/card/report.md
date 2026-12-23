# Step 5 — Report back onto the card

**When there is a plan, update it first, whichever way the run went.** Set `status` on each step from what the run reported — `done` for the ones it carried out, `blocked` for the one it stopped on, `open` for everything it never reached — **change nothing else**, write the file back and `attach_document` it under the same name. Before the comment, so that the ids the comment names are the ones the plan already carries.

`done` means the run said so and its `verify` passed at the time; it is not a claim this step re-checks, because a `verify` re-run now answers for the state of the whole tree rather than for what one step did to it. What the tree is worth as a whole belongs in step 6.

**If the implementation did not finish** — the workflow gave up, the user stopped it, or it is half done — the card still gets a comment, but a different one: what works, what does not, what is blocking it. Then **do not move the card** and leave the assignee alone.

Otherwise, after the implementation is done and the user has committed:

1. **`comment_on_card`** with the result, in the fixed shape:

   ```
   🤖 **Claude Code** — done | proof of concept

   <1–3 sentences, in business terms: what changed for the person who asked>

   - repo: `some-repo`
   - commit: `a1b2c3d`
   - design: attachment `design.md`
   - plan: attachment `plan.md`

   **Open:** <what it does not do yet, and what that means for them, or "nothing">
   ```

   **The `plan:` line only when there is a plan**, and when some of it is unfinished, name the ids that are — `plan: attachment plan.md (07, 08 open)`. That is what the next run continues from.

   With the comment, set `card.commits` to what the comment names, and `card.plan.next` to the first id not `done` — or remove it with `"none"` when the whole plan is.

   **Business language, not a changelog.** Whoever asked for the work reads this, not whoever will maintain it: what they can now do that they could not before, or which problem is gone. No file, class or library names — the commit is the diff, the design document is the reasoning, and the lines above point at both.

   If no commit exists yet because the user has not committed, say so rather than inventing a sha.

   **A proof of concept never reports as done.** The team reads this comment as the state of the work, so a prototype reported like finished work is how a throwaway ends up depended on: say so on the first line, say what it showed, and put what it would still take to become real under **Open:**.

2. **`move_card`** one column to the right — the next column by `position` from `get_board`, whatever it is called. **Never hardcode a column name**: this has to work on `Todo → Review` as well as on `K udělání → Ověřit`, on any board and in any language.

   **Show the move and have the user confirm it before making it**, every run: "`In progress` → `Review`, ok?".

   **After a proof of concept, ask whether the card should advance at all** rather than only which column is next. Nothing was produced for anyone to review, and a card sitting in `Review` says otherwise. Often the honest answer is that it stays where it is and the comment carries the finding.

   **A card already in a column marked `final` does not move.** It is a flag on the column, not the last position: a board can end in two lanes. Say so and move on.

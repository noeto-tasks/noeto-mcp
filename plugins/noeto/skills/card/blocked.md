# Branch A — the card is blocked

1. `comment_on_card` with **only genuinely new questions**, and with whatever step 2 settled folded into the same comment. Check them against the thread first: a comment cannot be edited or deleted, so a duplicate question is permanent. Ask few, ask precisely, and say what you would do by default if nobody answers.
2. `update_card(assignee: …)` — the author of the last comment, **unless that author is you** (this workflow comments as the user running it, so the last comment is often its own). Check with `whoami` and fall through to whoever created the card. That is the pull signal: nothing in noeto will notify anyone, so the assignee is the only thing that says "your turn".
3. **Do not move the card.** A question is not progress.
4. Set `card.asked_at` to the `when` of the questions comment, as `get_card` shows it.
5. Go to step 6, then stop. Tell the user which card is now waiting on whom, and that re-running `/card <id>` after an answer picks it up again.

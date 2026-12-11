# How noeto-mcp behaves, and why

The README says what the server does. This is the reasoning behind the parts
that are not obvious from the outside.

## Tool annotations

Each tool carries the MCP spec's annotations and a display title, so a host can
tell the reads from the writes without being told, and skip the approval prompt
on the reads. None of the writes reaches past the one team the token belongs to.
The destructive ones — `attach_document` (the copy it supersedes),
`delete_attachment` and `move_to_trash` — say so, so a host can ask first.
That matters because the absent-field defaults say the opposite: a tool that
ships no annotations is assumed destructive and open-world.

## Names, not ids — except for the card

Boards, columns, labels and people may be given by name. The card being changed
may not: a wrong column is a visible mistake on the right card, while a wrong
card is a silent edit to work nobody was looking at. Ambiguous names are an
error listing the candidates, never a first-match guess.

## Documents on a card

A card records what was asked and a git history records what changed; neither
records *why this shape and not another one*, which is the expensive thing to
reconstruct a month later. `attach_document` and `read_document` keep that on
the card as one Markdown file, returned byte for byte, so the next pass builds
on the last one instead of starting over.

The **filename is the identity**: it tells two documents on one card apart and
is what a replace matches on. It is overwritten in place — no `design-v2.md`,
because after three rounds nobody can tell which one counts.

A replace is **upload, complete, then delete**, in that order. Attachments have
no `PATCH` and the card has no unique constraint on the filename, so a duplicate
is briefly visible — and this way round the card holds two documents for a
moment and never zero. A failed upload deletes the row it reserved.

It only deletes a copy under **the same name uploaded by the same account**. A
file somebody else uploaded is left alone, and so is one whose uploader the API
declined to name; anything left behind is named in the answer. What it cannot
tell apart is a `design.md` you uploaded yourself through the web UI. When a
card holds more than one file of the name, `read_document` says so and names
whose copy it returned — the newest wins, and that is not always yours.

Both ends are capped at 512 KB, refused rather than truncated: a silently
shortened source would be written back as the whole document on the next pass.

The format used to be HTML with the Markdown sealed into a
`<script type="text/markdown">` block, so a downloaded copy opened typeset. It
cost an encoding two repositories had to agree on forever and a rendered half
that could drift from its source. Markdown is legible unrendered, and the web
app renders it on the card anyway.

## Reading other files

**The declared content type decides nothing on its own.** The uploader filled it
in; the API never measured it. So it only routes the attempt and the bytes
overrule it: text has to decode as UTF-8 with no control characters, and an
image is re-sniffed and sent under the type its bytes actually are. SVG is
markup that can carry script, so its source comes back as text.

Anything else — a PDF, an archive, a file past the inline limit, or bytes that
fail either check — is saved to the download directory and answered with its
path and the reason, so the agent opens it with whatever reads that kind of file
instead of being handed base64 it throws away. The inline limits are checked
against the length the API signed into the upload, so the choice is made before
anything is fetched. `read_attachment` stays annotated read-only: its only write
is into this server's own download cache.

## Uploading files

`attach_file` takes an absolute path — the agent's working directory is not this
process's — and adds the file beside whatever the card holds; it never replaces
anything. The name goes through the same rules as a document's, minus the `.md`.
The type comes from the extension and is sniffed only when the extension names
nothing; the API records what the object store reports anyway. It can send any
file this process can read, so it is annotated as a write and its description
tells the model to attach only what the user asked for.

## Presigned URLs never leave the process

Every file tool fetches and uploads inside the server and answers with contents
or a local path. A presigned URL is a bearer credential a model must never be
handed.

## Downloads

The filename is the uploader's, so it is stripped of any directory part and of
control characters before it touches the disk. Saving the same file again
replaces the earlier copy.

## Server instructions and column rules

The rules every tool shares — who "me" is, names versus ids, `none` clears —
are sent once as the server's `instructions`, so a host hands them to the model
at connect time instead of the model inferring them from sixteen descriptions.
`get_board` reports each column's WIP limit, auto-assign and idle-card move,
because a model that cannot see them moves a card and is surprised by who it
landed on.

## Deleting goes through the trash

A deleted board, column, card or label is not gone: the API moves it, with
everything inside it, to the team's trash, where any member can restore it until
the team's retention (1–90 days, default 7) runs out. That is what makes
`move_to_trash` safe enough to offer at all: a wrong delete is one
`restore_from_trash` away. It is still annotated destructive, so a host asks
first, and the subject must be given by id like every other subject — except a
label, which no view shows by id, so a label may be named together with its
board. Emptying the trash early is left to owners and admins in the web app;
this server never deletes anything for good except files its own account
uploaded.

## Board setup is opt-in

Creating and configuring boards, columns and labels is a different job from
working on a board, and those five schemas would cost every conversation
context it will not use. They register only with `NOETO_BOARD_SETUP` set.
Column positions in the API are free numbers rather than indexes, so a position
given to `add_column` or `configure_column` is a 1-based place and the server
renumbers the board to match.

## Why `make smoke` exists

This repo is separate from `noeto-api`, so that repo's `make openapi-check`
cannot see this client. The unit tests run against a fake whose shapes are a
copy of the API's — and a fake agrees with itself forever. The smoke test is
what notices the API renaming a field before an agent gets an empty board.

# noeto-mcp

[![noeto-tasks/noeto-mcp MCP server](https://glama.ai/mcp/servers/noeto-tasks/noeto-mcp/badges/score.svg)](https://glama.ai/mcp/servers/noeto-tasks/noeto-mcp)

An MCP server that lets an AI agent work a [noeto](https://noeto.online/?ref=github) kanban
board: read it, create and update cards, move them, comment, keep a written
document on a card, delete into the team's trash and restore from it — and,
when switched on, set boards up.

![Claude Code files a bug card, moves a card to In Progress and comments a plan, while the noeto board updates beside it](docs/demo.gif)

## Quick start (Claude Code)

1. In noeto, **Settings → Access tokens → Create token**, and copy the secret.
2. Install the plugin. It bundles the server and the `/card` workflow:

   ```sh
   /plugin marketplace add noeto-tasks/noeto-mcp
   /plugin install noeto@noeto-mcp
   ```

3. Export the token and restart Claude Code:

   ```sh
   export NOETO_TOKEN=noeto_pat_…
   export NOETO_API_URL=https://api.noeto.online/api/v1
   ```

Then ask: *"What's on my board?"* More in the [plugin README](plugins/noeto/README.md).

## Other ways to run it

**Docker**, for any MCP host:

```sh
claude mcp add noeto -s user \
  -e NOETO_TOKEN=noeto_pat_… \
  -e NOETO_API_URL=https://api.noeto.online/api/v1 \
  -- docker run -i --rm -e NOETO_TOKEN -e NOETO_API_URL ghcr.io/noeto-tasks/noeto-mcp:v0.8.1
```

Or by hand in `~/.claude.json`, `.mcp.json` or Claude Desktop's config:

```json
{
  "mcpServers": {
    "noeto": {
      "command": "docker",
      "args": ["run", "-i", "--rm", "-e", "NOETO_TOKEN", "-e", "NOETO_API_URL",
               "ghcr.io/noeto-tasks/noeto-mcp:v0.8.1"],
      "env": {
        "NOETO_TOKEN": "noeto_pat_…",
        "NOETO_API_URL": "https://api.noeto.online/api/v1"
      }
    }
  }
}
```

**Native binary**, with Homebrew:

```sh
brew install noeto-tasks/tap/noeto-mcp
claude mcp add noeto -s user \
  -e NOETO_TOKEN=noeto_pat_… \
  -e NOETO_API_URL=https://api.noeto.online/api/v1 \
  -- "$(brew --prefix)/bin/noeto-mcp"
```

Or take an archive from [releases](https://github.com/noeto-tasks/noeto-mcp/releases)
(macOS, Linux, Windows). The binary is unsigned, so on macOS run
`xattr -d com.apple.quarantine noeto-mcp` first. Point the config at it by
absolute path.

**Good to know**

- One server serves one team — the token decides which. For two teams, add two
  entries with their own tokens (`noeto-work`, `noeto-personal`).
- Against a local noeto from Docker, use `http://host.docker.internal:8081/api/v1`
  (macOS, Windows) or `--network host` (Linux).
- It runs as a local process, so it works in Claude Code and Claude Desktop, not
  in claude.ai in the browser or the mobile apps.

## Tools

| tool | what it does | |
|---|---|---|
| `list_boards` | the team's boards, with card counts | reads |
| `get_board` | one board: columns in order and the cards in them | reads |
| `find_cards` | search every board by text, assignee, label, priority, column, due date, metadata | reads |
| `get_card` | one card in full, with comments, the files on it and its metadata | reads |
| `list_members` | who is on the team | reads |
| `whoami` | which member the token belongs to | reads |
| `create_card` | add a card to a column | writes |
| `update_card` | title, description, assignee, priority, due date, labels, metadata | writes |
| `move_card` | to another column, or reorder within one | writes |
| `comment_on_card` | post a comment | writes |
| `read_document` | the Markdown of a document on a card | reads |
| `attach_document` | write one, inline or from a `.md` file, replacing the previous copy of that name | replaces |
| `read_attachment` | any file on a card: text and images inline, the rest saved to disk | reads |
| `download_attachment` | save any file on a card to disk and return its path | saves locally |
| `attach_file` | upload a file of any type from this machine to a card | writes |
| `delete_attachment` | remove a file this token's account uploaded | deletes |
| `move_to_trash` | delete a card, column, board or label into the team's trash | deletes, restorable |
| `list_trash` | what was deleted, and when it is purged for good | reads |
| `restore_from_trash` | put a deleted object back where it was | writes |

With `NOETO_BOARD_SETUP=1` the server also offers the tools that shape a board.
They are off by default so everyday sessions do not carry their schemas:

| tool | what it does |
|---|---|
| `create_board` | a board with its columns in order and its labels |
| `update_board` | rename it or change its description |
| `add_column` | a new column, at the end or at a position |
| `configure_column` | name, position, initial/final, WIP limit, auto-assign, idle-card move |
| `add_label` | a new label with a colour |

- Boards, columns, labels and people can be named: `move_card(card, column: "Done")`.
  The card itself needs its id, so a typo can never edit the wrong card.
- `none` clears a field: `update_card(card, due: "none")`. An omitted argument
  leaves it alone.
- A card's metadata is where an agent keeps short facts for its next pass — a
  branch, a pull request, a finished step — as string keys and values.
  `update_card(card, metadata: {pr: "…", phase: "none"})` sets `pr`, removes
  `phase` and keeps every other key; `find_cards(metadata: {pr: ""})` finds the
  cards that have one. The whole team can see it, so it is no place for secrets.
- Documents and text files are shown inline up to 512 KB, images up to 1.5 MB.
  Bigger files and other types are saved to disk and answered with the path.
- Downloads land in `NOETO_DOWNLOAD_DIR` (default: `noeto-attachments` in the
  system temp directory). In Docker, mount that directory at the same path on
  both sides — the plugin's config already does.
- `attach_file`, and `attach_document` given a `path`, read the path on the machine the server runs on. In
  Docker that means only files under a mounted directory.

Deleting a card, column, board or label moves it to the team's trash, where it
stays restorable for the team's retention (7 days unless an owner changes it in
noeto). Nothing it deletes is gone for good except files its own account
uploaded, and it cannot empty the trash. The reasoning behind these and the
other choices is in [docs/internals.md](docs/internals.md).

## Development

```sh
make test         # hermetic, against a fake API
make smoke        # contract check against a running noeto (needs NOETO_TOKEN)
make lint
make docker       # build the image for this machine
make release-dry  # build release artifacts into dist/, publish nothing
```

Run `make smoke` after any API change.

**Releasing:** Actions → **Release** → Run workflow, with the version (`0.6.3`).
It tests, pins the version, pushes the image, tags, publishes the GitHub release
and Homebrew cask, and lists the version in the MCP Registry. It needs a
`HOMEBREW_TAP_TOKEN` secret that can write to `noeto-tasks/homebrew-tap`.
`make release-plugin RELEASE=x.y.z` does the same from a laptop, except the
registry: run the **Publish to MCP Registry** workflow afterwards.

package tools

// Instructions is what a host hands the model when it connects.
const Instructions = `Noeto is a kanban tracker. This server works one team's boards, as the member the access token belongs to.

- Start with whoami to learn who "me" is, and with list_boards or find_cards to locate the work. get_board shows one board's columns, their rules and its cards.
- Boards, columns, labels and people may be given by name or id. The card being acted on must always be given by its id, from get_board or find_cards.
- In update tools an omitted argument leaves a field unchanged; the word "none" clears it.
- A column marked final (done, canceled) holds finished work; find_cards leaves it out unless asked. A column marked initial is where new work lands.
- Keep a card's longer write-ups (designs, plans, reports) as a Markdown document with attach_document, and read them back with read_document, instead of long comments.
- Keep short facts for your own next pass on a card (a branch, a pull request, which step is done) in its metadata through update_card; get_card shows it and find_cards searches it.
- Write only what the user asked for: every write is visible to the whole team under the token owner's name.`

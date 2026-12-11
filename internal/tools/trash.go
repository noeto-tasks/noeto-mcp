package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"noeto-mcp/internal/noeto"
)

func (t *server) registerTrash(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:  "move_to_trash",
		Title: "Move to trash",
		Description: "Delete a card, column, board or label by moving it to the team's trash, " +
			"together with everything inside it (a column's cards; a board's columns, cards and " +
			"labels). It stays restorable with restore_from_trash until the team's retention " +
			"runs out. Delete only what the user asked to delete.",
		Annotations: discards(),
	}, t.moveToTrash)

	mcp.AddTool(s, &mcp.Tool{
		Name:  "list_trash",
		Title: "List trash",
		Description: "What the team has deleted and can still restore, newest first, with " +
			"when each entry is purged for good.",
		Annotations: readOnly(),
	}, t.listTrash)

	mcp.AddTool(s, &mcp.Tool{
		Name:  "restore_from_trash",
		Title: "Restore from trash",
		Description: "Put a deleted object back where it was, with everything deleted along " +
			"with it. A card whose column has been deleted since lands in the board's initial " +
			"column. Something whose board is in the trash too needs the board restored first.",
		Annotations: writes(true),
	}, t.restoreFromTrash)
}

// discards marks a delete that the trash can undo: destructive enough for a
// host to ask first, idempotent because a second call finds nothing left to move.
func discards() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		DestructiveHint: ptr(true),
		IdempotentHint:  true,
		OpenWorldHint:   ptr(false),
	}
}

type moveToTrashIn struct {
	Kind  string `json:"kind" jsonschema:"card, column, board or label"`
	ID    string `json:"id" jsonschema:"the id of what to delete; a label may be given by name together with board"`
	Board string `json:"board,omitempty" jsonschema:"the board a label named by name belongs to, by name or id"`
}

type trashEntryView struct {
	Entry     string `json:"entry"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Board     string `json:"board,omitempty"`
	Cards     int    `json:"cards,omitempty"`
	DeletedBy string `json:"deleted_by,omitempty"`
	DeletedAt string `json:"deleted_at"`
	PurgeAt   string `json:"purge_at"`
}

type trashView struct {
	RetentionDays int              `json:"retention_days"`
	Entries       []trashEntryView `json:"entries"`
}

func (t *server) moveToTrash(ctx context.Context, _ *mcp.CallToolRequest, in moveToTrashIn) (*mcp.CallToolResult, *trashEntryView, error) {
	kind := strings.ToLower(strings.TrimSpace(in.Kind))
	id := strings.TrimSpace(in.ID)

	switch kind {
	case noeto.KindCard, noeto.KindColumn, noeto.KindBoard:
		if err := requireID(kind, id); err != nil {
			return nil, nil, err
		}
	case noeto.KindLabel:
		resolved, err := t.labelID(ctx, in.Board, id)
		if err != nil {
			return nil, nil, err
		}
		id = resolved
	default:
		return nil, nil, &badInput{field: "kind", want: "card, column, board or label", got: in.Kind}
	}

	if err := t.api.MoveToTrash(ctx, kind, id); err != nil {
		return nil, nil, err
	}

	trash, err := t.api.ListTrash(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range trash.Entries {
		if e.ObjectID == id {
			view := newTrashEntryView(e)
			return nil, &view, nil
		}
	}
	return nil, &trashEntryView{Kind: kind, Name: id}, nil
}

func (t *server) labelID(ctx context.Context, board, label string) (string, error) {
	if isID(label) {
		return label, nil
	}
	if strings.TrimSpace(board) == "" {
		return "", &badInput{field: "board", want: "the board the label is on, when the label is given by name", got: board}
	}
	detail, _, err := t.board(ctx, board)
	if err != nil {
		return "", err
	}
	return match("label", label, labelIndex(detail.Labels))
}

type listTrashIn struct{}

func (t *server) listTrash(ctx context.Context, _ *mcp.CallToolRequest, _ listTrashIn) (*mcp.CallToolResult, *trashView, error) {
	trash, err := t.api.ListTrash(ctx)
	if err != nil {
		return nil, nil, err
	}
	out := trashView{RetentionDays: trash.RetentionDays, Entries: make([]trashEntryView, 0, len(trash.Entries))}
	for _, e := range trash.Entries {
		out.Entries = append(out.Entries, newTrashEntryView(e))
	}
	return nil, &out, nil
}

type restoreIn struct {
	Entry string `json:"entry" jsonschema:"the trash entry id, from list_trash or move_to_trash"`
}

type restoredView struct {
	Restored string `json:"restored"`
}

func (t *server) restoreFromTrash(ctx context.Context, _ *mcp.CallToolRequest, in restoreIn) (*mcp.CallToolResult, *restoredView, error) {
	if err := requireID("trash entry", in.Entry); err != nil {
		return nil, nil, err
	}
	trash, err := t.api.ListTrash(ctx)
	if err != nil {
		return nil, nil, err
	}
	what := in.Entry
	for _, e := range trash.Entries {
		if e.ID == in.Entry {
			what = fmt.Sprintf("%s %q", e.Kind, e.Name)
		}
	}
	if err := t.api.RestoreFromTrash(ctx, in.Entry); err != nil {
		return nil, nil, err
	}
	return nil, &restoredView{Restored: what}, nil
}

func newTrashEntryView(e noeto.TrashEntry) trashEntryView {
	v := trashEntryView{
		Entry:     e.ID,
		Kind:      e.Kind,
		Name:      e.Name,
		Cards:     e.Cards,
		DeletedBy: e.DeletedBy,
		DeletedAt: e.DeletedAt.Format(time.RFC3339),
		PurgeAt:   e.PurgeAt.Format(time.RFC3339),
	}
	if e.Kind != noeto.KindBoard {
		v.Board = e.BoardName
	}
	if e.Kind == noeto.KindCard {
		v.Cards = 0
	}
	return v
}

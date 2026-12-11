package tools

import (
	"context"
	"sort"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"noeto-mcp/internal/noeto"
)

// registerBoardSetup adds the tools that shape a board rather than work on it.
// Off unless NOETO_BOARD_SETUP is set, so ordinary sessions do not pay their schemas.
func (t *server) registerBoardSetup(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name:  "create_board",
		Title: "Create board",
		Description: "Create a board. Columns are its lanes in order: the first is where new " +
			"work lands, the last holds finished work; omit them for the team's defaults. " +
			"Labels are optional. Answers with the new board as get_board shows it.",
		Annotations: writes(false),
	}, t.createBoard)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "update_board",
		Title:       "Update board",
		Description: "Rename a board or change its description. Omitted fields are left alone.",
		Annotations: writes(true),
	}, t.updateBoard)

	mcp.AddTool(s, &mcp.Tool{
		Name:  "add_column",
		Title: "Add column",
		Description: "Add a column to a board, at the end or at a 1-based position. Use " +
			"configure_column for its rules.",
		Annotations: writes(false),
	}, t.addColumn)

	mcp.AddTool(s, &mcp.Tool{
		Name:  "configure_column",
		Title: "Configure column",
		Description: "Change a column: name, position, whether it is the initial or a final " +
			"lane, its WIP limit, who cards arriving in it are assigned to, and whether idle " +
			"cards move on by themselves. Omitted fields are left alone; \"none\" switches a " +
			"rule off.",
		Annotations: writes(true),
	}, t.configureColumn)

	mcp.AddTool(s, &mcp.Tool{
		Name:        "add_label",
		Title:       "Add label",
		Description: "Add a label to a board, so cards can carry it.",
		Annotations: writes(false),
	}, t.addLabel)
}

type labelIn struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty" jsonschema:"six-digit hex such as #4f46e5; grey when omitted"`
}

type createBoardIn struct {
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Columns     []string  `json:"columns,omitempty" jsonschema:"column names in board order"`
	Labels      []labelIn `json:"labels,omitempty"`
}

func (t *server) createBoard(ctx context.Context, _ *mcp.CallToolRequest, in createBoardIn) (*mcp.CallToolResult, *boardView, error) {
	created, err := t.api.CreateBoard(ctx, noeto.NewBoard{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		Columns:     in.Columns,
	})
	if err != nil {
		return nil, nil, err
	}
	for _, l := range in.Labels {
		if _, err := t.api.CreateLabel(ctx, created.ID, strings.TrimSpace(l.Name), strings.TrimSpace(l.Color)); err != nil {
			return nil, nil, err
		}
	}
	return t.boardResult(ctx, created.ID)
}

type updateBoardIn struct {
	Board       string  `json:"board" jsonschema:"the board, by name or id"`
	Name        string  `json:"name,omitempty"`
	Description *string `json:"description,omitempty" jsonschema:"an empty string clears it"`
}

func (t *server) updateBoard(ctx context.Context, _ *mcp.CallToolRequest, in updateBoardIn) (*mcp.CallToolResult, *boardView, error) {
	detail, _, err := t.board(ctx, in.Board)
	if err != nil {
		return nil, nil, err
	}
	patch := noeto.BoardPatch{Name: detail.Board.Name, Description: in.Description}
	if name := strings.TrimSpace(in.Name); name != "" {
		patch.Name = name
	}
	if _, err := t.api.PatchBoard(ctx, detail.Board.ID, patch); err != nil {
		return nil, nil, err
	}
	return t.boardResult(ctx, detail.Board.ID)
}

type addColumnIn struct {
	Board    string `json:"board" jsonschema:"the board, by name or id"`
	Name     string `json:"name"`
	Position int    `json:"position,omitempty" jsonschema:"1-based place among the board's columns; the end when omitted"`
}

func (t *server) addColumn(ctx context.Context, _ *mcp.CallToolRequest, in addColumnIn) (*mcp.CallToolResult, *boardView, error) {
	detail, _, err := t.board(ctx, in.Board)
	if err != nil {
		return nil, nil, err
	}
	column, err := t.api.CreateColumn(ctx, detail.Board.ID, strings.TrimSpace(in.Name))
	if err != nil {
		return nil, nil, err
	}
	if in.Position > 0 {
		if err := t.placeColumn(ctx, detail.Board.ID, column.ID, in.Position); err != nil {
			return nil, nil, err
		}
	}
	return t.boardResult(ctx, detail.Board.ID)
}

type configureColumnIn struct {
	Board       string `json:"board" jsonschema:"the board, by name or id"`
	Column      string `json:"column" jsonschema:"the column, by name or id"`
	Name        string `json:"name,omitempty" jsonschema:"a new name"`
	Position    int    `json:"position,omitempty" jsonschema:"1-based place among the board's columns"`
	Initial     *bool  `json:"initial,omitempty" jsonschema:"true makes this where new work lands, taking it from the column that was"`
	Final       *bool  `json:"final,omitempty" jsonschema:"whether a card here is finished work"`
	WipLimit    string `json:"wip_limit,omitempty" jsonschema:"how many cards the column should hold at most, or none"`
	AutoAssign  string `json:"auto_assign,omitempty" jsonschema:"who a card arriving here is assigned to: a team member, creator for whoever created the card, or none"`
	StaleAfter  string `json:"stale_after,omitempty" jsonschema:"how long a card may sit here untouched, such as 3d, 12h or 90m, or none to switch the rule off"`
	StaleTarget string `json:"stale_target,omitempty" jsonschema:"the column an idle card moves to, by name or id; required with stale_after"`
}

func (t *server) configureColumn(ctx context.Context, _ *mcp.CallToolRequest, in configureColumnIn) (*mcp.CallToolResult, *boardView, error) {
	detail, members, err := t.board(ctx, in.Board)
	if err != nil {
		return nil, nil, err
	}
	columns := columnIndex(detail.Columns)
	columnID, err := match("column", in.Column, columns)
	if err != nil {
		return nil, nil, err
	}

	patch := noeto.ColumnPatch{IsInitial: in.Initial, IsFinal: in.Final}
	if name := strings.TrimSpace(in.Name); name != "" {
		patch.Name = &name
	}
	if patch.WipLimit, err = parseWipLimit(in.WipLimit); err != nil {
		return nil, nil, err
	}
	if err := resolveAutoAssign(in.AutoAssign, members, &patch); err != nil {
		return nil, nil, err
	}
	if err := resolveStaleMove(in.StaleAfter, in.StaleTarget, columns, &patch); err != nil {
		return nil, nil, err
	}

	if patch != (noeto.ColumnPatch{}) {
		if err := t.api.PatchColumn(ctx, columnID, patch); err != nil {
			return nil, nil, err
		}
	}
	if in.Position > 0 {
		if err := t.placeColumn(ctx, detail.Board.ID, columnID, in.Position); err != nil {
			return nil, nil, err
		}
	}
	return t.boardResult(ctx, detail.Board.ID)
}

func parseWipLimit(raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return nil, nil
	case strings.EqualFold(raw, clear):
		return ptr(0), nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 {
		return nil, &badInput{field: "wip_limit", want: "a positive number or none", got: raw}
	}
	return &limit, nil
}

func resolveAutoAssign(raw string, members []noeto.Member, patch *noeto.ColumnPatch) error {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return nil
	case strings.EqualFold(raw, clear):
		patch.AutoAssignMode = ptr("none")
		return nil
	case strings.EqualFold(raw, autoAssignCreator):
		patch.AutoAssignMode = ptr(autoAssignCreator)
		return nil
	}
	userID, err := matchMember(raw, members)
	if err != nil {
		return err
	}
	patch.AutoAssignMode = ptr(autoAssignMember)
	patch.AutoAssignUserID = &userID
	return nil
}

func resolveStaleMove(after, target string, columns map[string]string, patch *noeto.ColumnPatch) error {
	after = strings.TrimSpace(after)
	switch {
	case after == "" && strings.TrimSpace(target) == "":
		return nil
	case strings.EqualFold(after, clear):
		patch.StaleAfterSeconds = ptr(0)
		return nil
	case after == "":
		return &badInput{field: "stale_after", want: "an idle period such as 3d when stale_target is given", got: after}
	}
	seconds, err := parseIdlePeriod(after)
	if err != nil {
		return err
	}
	targetID, err := match("column", target, columns)
	if err != nil {
		return err
	}
	patch.StaleAfterSeconds = &seconds
	patch.StaleTargetColumnID = &targetID
	return nil
}

func parseIdlePeriod(raw string) (int, error) {
	units := map[byte]int{'d': 86400, 'h': 3600, 'm': 60}
	bad := &badInput{field: "stale_after", want: "a number followed by d, h or m, such as 3d", got: raw}
	if len(raw) < 2 {
		return 0, bad
	}
	unit, ok := units[raw[len(raw)-1]]
	n, err := strconv.Atoi(raw[:len(raw)-1])
	if !ok || err != nil || n < 1 {
		return 0, bad
	}
	return n * unit, nil
}

// placeColumn moves a column to a 1-based place and renumbers the board, since
// the API orders by a free position number rather than by index.
func (t *server) placeColumn(ctx context.Context, boardID, columnID string, place int) error {
	detail, err := t.api.GetBoard(ctx, boardID)
	if err != nil {
		return err
	}
	ordered := append([]noeto.Column(nil), detail.Columns...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Position < ordered[j].Position })

	var moving noeto.Column
	rest := make([]noeto.Column, 0, len(ordered))
	for _, c := range ordered {
		if c.ID == columnID {
			moving = c
			continue
		}
		rest = append(rest, c)
	}
	place = min(max(place, 1), len(rest)+1)
	final := append(append(append([]noeto.Column(nil), rest[:place-1]...), moving), rest[place-1:]...)

	for i, c := range final {
		position := i + 1
		if c.Position == position {
			continue
		}
		if err := t.api.PatchColumn(ctx, c.ID, noeto.ColumnPatch{Position: &position}); err != nil {
			return err
		}
	}
	return nil
}

type addLabelIn struct {
	Board string `json:"board" jsonschema:"the board, by name or id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty" jsonschema:"six-digit hex such as #4f46e5; grey when omitted"`
}

func (t *server) addLabel(ctx context.Context, _ *mcp.CallToolRequest, in addLabelIn) (*mcp.CallToolResult, *boardView, error) {
	detail, _, err := t.board(ctx, in.Board)
	if err != nil {
		return nil, nil, err
	}
	if _, err := t.api.CreateLabel(ctx, detail.Board.ID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Color)); err != nil {
		return nil, nil, err
	}
	return t.boardResult(ctx, detail.Board.ID)
}

func (t *server) boardResult(ctx context.Context, boardID string) (*mcp.CallToolResult, *boardView, error) {
	detail, members, err := t.board(ctx, boardID)
	if err != nil {
		return nil, nil, err
	}
	view := newNames(detail.Labels, members).board(detail)
	return nil, &view, nil
}

package noeto

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// NewBoard is the body of POST /boards. Empty Columns takes the API's defaults.
type NewBoard struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Columns     []string `json:"columns,omitempty"`
}

// BoardPatch is the body of PATCH /boards/{id}; the API requires the name on every patch.
type BoardPatch struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
}

// ColumnPatch is the body of PATCH /columns/{id}. Zero clears WipLimit and
// StaleAfterSeconds, as the API defines.
type ColumnPatch struct {
	Name                *string `json:"name,omitempty"`
	Position            *int    `json:"position,omitempty"`
	IsInitial           *bool   `json:"is_initial,omitempty"`
	IsFinal             *bool   `json:"is_final,omitempty"`
	WipLimit            *int    `json:"wip_limit,omitempty"`
	AutoAssignMode      *string `json:"auto_assign_mode,omitempty"`
	AutoAssignUserID    *string `json:"auto_assign_user_id,omitempty"`
	StaleAfterSeconds   *int    `json:"stale_after_seconds,omitempty"`
	StaleTargetColumnID *string `json:"stale_target_column_id,omitempty"`
}

type TrashEntry struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	ObjectID  string    `json:"object_id"`
	Name      string    `json:"name"`
	BoardID   string    `json:"board_id"`
	BoardName string    `json:"board_name"`
	Cards     int       `json:"cards"`
	DeletedBy string    `json:"deleted_by"`
	DeletedAt time.Time `json:"deleted_at"`
	PurgeAt   time.Time `json:"purge_at"`
}

type Trash struct {
	RetentionDays int          `json:"retention_days"`
	Entries       []TrashEntry `json:"entries"`
}

// Trash kinds, as the API names them in a trash entry.
const (
	KindBoard  = "board"
	KindColumn = "column"
	KindCard   = "card"
	KindLabel  = "label"
)

var trashPaths = map[string]string{
	KindBoard:  "/boards/",
	KindColumn: "/columns/",
	KindCard:   "/cards/",
	KindLabel:  "/labels/",
}

func (c *Client) CreateBoard(ctx context.Context, in NewBoard) (*Board, error) {
	var out struct {
		Board Board `json:"board"`
	}
	if err := c.do(ctx, http.MethodPost, "/boards", in, &out); err != nil {
		return nil, err
	}
	return &out.Board, nil
}

func (c *Client) PatchBoard(ctx context.Context, boardID string, patch BoardPatch) (*Board, error) {
	var out struct {
		Board Board `json:"board"`
	}
	if err := c.do(ctx, http.MethodPatch, "/boards/"+url.PathEscape(boardID), patch, &out); err != nil {
		return nil, err
	}
	return &out.Board, nil
}

func (c *Client) CreateColumn(ctx context.Context, boardID, name string) (*Column, error) {
	var out struct {
		Column Column `json:"column"`
	}
	in := struct {
		Name string `json:"name"`
	}{Name: name}
	if err := c.do(ctx, http.MethodPost, "/boards/"+url.PathEscape(boardID)+"/columns", in, &out); err != nil {
		return nil, err
	}
	return &out.Column, nil
}

func (c *Client) PatchColumn(ctx context.Context, columnID string, patch ColumnPatch) error {
	return c.do(ctx, http.MethodPatch, "/columns/"+url.PathEscape(columnID), patch, nil)
}

func (c *Client) CreateLabel(ctx context.Context, boardID, name, color string) (*Label, error) {
	var out struct {
		Label Label `json:"label"`
	}
	in := struct {
		Name  string `json:"name"`
		Color string `json:"color,omitempty"`
	}{Name: name, Color: color}
	if err := c.do(ctx, http.MethodPost, "/boards/"+url.PathEscape(boardID)+"/labels", in, &out); err != nil {
		return nil, err
	}
	return &out.Label, nil
}

// MoveToTrash deletes a board, column, card or label the way the API does: into
// the team's trash, restorable until its retention runs out.
func (c *Client) MoveToTrash(ctx context.Context, kind, id string) error {
	return c.do(ctx, http.MethodDelete, trashPaths[kind]+url.PathEscape(id), nil, nil)
}

func (c *Client) ListTrash(ctx context.Context) (*Trash, error) {
	var out Trash
	if err := c.do(ctx, http.MethodGet, "/trash", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RestoreFromTrash(ctx context.Context, entryID string) error {
	return c.do(ctx, http.MethodPost, "/trash/"+url.PathEscape(entryID)+"/restore", nil, nil)
}

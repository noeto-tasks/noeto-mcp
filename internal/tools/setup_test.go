package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"noeto-mcp/internal/noeto"
)

const newColumnID = "c0000000-0000-4000-8000-000000000009"

// setupAPI is a board whose columns can be added to and patched, and a trash.
type setupAPI struct {
	mu        sync.Mutex
	columns   []map[string]any
	patches   map[string]map[string]any
	trashed   []string
	restored  []string
	newLabels []string
}

func newSetupServer(t *testing.T) (*server, *setupAPI) {
	t.Helper()
	api := &setupAPI{
		patches: map[string]map[string]any{},
		columns: []map[string]any{
			{"id": todoID, "board_id": boardID, "name": "Todo", "position": 1, "is_initial": true},
			{"id": doingID, "board_id": boardID, "name": "In Progress", "position": 2},
			{"id": doneID, "board_id": boardID, "name": "Done", "position": 3, "is_final": true},
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /boards", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"boards": []any{map[string]any{"id": boardID, "name": "Roadmap"}}})
	})
	mux.HandleFunc("GET /boards/{id}", func(w http.ResponseWriter, _ *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		writeJSON(w, map[string]any{
			"board":   map[string]any{"id": boardID, "name": "Roadmap"},
			"columns": api.columns,
			"labels":  []any{map[string]any{"id": bugID, "board_id": boardID, "name": "bug"}},
			"cards":   []any{},
		})
	})
	mux.HandleFunc("GET /members", serveMembers)
	mux.HandleFunc("POST /boards", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, map[string]any{"board": map[string]any{"id": boardID, "name": "Roadmap"}})
	})
	mux.HandleFunc("POST /boards/{id}/columns", func(w http.ResponseWriter, _ *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		column := map[string]any{"id": newColumnID, "board_id": boardID, "name": "Review", "position": 4}
		api.columns = append(api.columns, column)
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, map[string]any{"column": column})
	})
	mux.HandleFunc("POST /boards/{id}/labels", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		api.mu.Lock()
		api.newLabels = append(api.newLabels, body["name"])
		api.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, map[string]any{"label": map[string]any{"id": "l", "name": body["name"]}})
	})
	mux.HandleFunc("PATCH /columns/{id}", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		api.mu.Lock()
		defer api.mu.Unlock()
		id := r.PathValue("id")
		api.patches[id] = body
		for _, c := range api.columns {
			if c["id"] == id && body["position"] != nil {
				c["position"] = body["position"]
			}
		}
		writeJSON(w, map[string]any{"status": "ok"})
	})
	for _, kind := range []string{"cards", "columns", "boards", "labels"} {
		mux.HandleFunc("DELETE /"+kind+"/{id}", func(w http.ResponseWriter, r *http.Request) {
			api.mu.Lock()
			api.trashed = append(api.trashed, r.PathValue("id"))
			api.mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		})
	}
	mux.HandleFunc("GET /trash", func(w http.ResponseWriter, _ *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()
		entries := []any{}
		for _, id := range api.trashed {
			entries = append(entries, map[string]any{
				"id": trashEntryOf(id), "kind": "label", "object_id": id, "name": "bug",
				"board_id": boardID, "board_name": "Roadmap",
				"deleted_at": "2026-12-11T08:00:00Z", "purge_at": "2026-12-18T08:00:00Z",
			})
		}
		writeJSON(w, map[string]any{"retention_days": 7, "entries": entries})
	})
	mux.HandleFunc("POST /trash/{id}/restore", func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		api.restored = append(api.restored, r.PathValue("id"))
		api.mu.Unlock()
		writeJSON(w, map[string]any{"status": "ok"})
	})

	fake := httptest.NewServer(mux)
	t.Cleanup(fake.Close)
	return &server{api: noeto.New(fake.URL, "noeto_pat_test")}, api
}

func TestConfigureColumn_ResolvesRulesByName(t *testing.T) {
	s, api := newSetupServer(t)

	_, _, err := s.configureColumn(context.Background(), nil, configureColumnIn{
		Board: "Roadmap", Column: "in progress",
		WipLimit: "none", AutoAssign: "Anna", StaleAfter: "3d", StaleTarget: "Done",
	})
	if err != nil {
		t.Fatal(err)
	}

	got := api.patches[doingID]
	want := map[string]any{
		"wip_limit": 0.0, "auto_assign_mode": "member", "auto_assign_user_id": annaID,
		"stale_after_seconds": 259200.0, "stale_target_column_id": doneID,
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
}

func TestConfigureColumn_StaleTargetNeedsAnIdlePeriod(t *testing.T) {
	s, api := newSetupServer(t)

	_, _, err := s.configureColumn(context.Background(), nil, configureColumnIn{
		Board: "Roadmap", Column: "Todo", StaleTarget: "Done",
	})
	if err == nil || !strings.Contains(err.Error(), "stale_after") {
		t.Fatalf("err = %v, want one naming stale_after", err)
	}
	if len(api.patches) != 0 {
		t.Error("a half-configured rule reached the API")
	}
}

func TestAddColumn_AtAPositionRenumbersTheBoard(t *testing.T) {
	s, api := newSetupServer(t)

	_, view, err := s.addColumn(context.Background(), nil, addColumnIn{Board: "Roadmap", Name: "Review", Position: 2})
	if err != nil {
		t.Fatal(err)
	}

	names := make([]string, 0, len(view.Columns))
	for _, c := range view.Columns {
		names = append(names, c.Name)
	}
	if strings.Join(names, ",") != "Todo,Review,In Progress,Done" {
		t.Errorf("columns = %v", names)
	}
	if _, patched := api.patches[todoID]; patched {
		t.Error("a column already in place was patched")
	}
}

func TestCreateBoard_AddsItsLabels(t *testing.T) {
	s, api := newSetupServer(t)

	_, view, err := s.createBoard(context.Background(), nil, createBoardIn{
		Name: "Roadmap", Labels: []labelIn{{Name: "bug"}, {Name: "idea", Color: "#00ff00"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(api.newLabels, ",") != "bug,idea" {
		t.Errorf("labels created = %v", api.newLabels)
	}
	if view.Name != "Roadmap" {
		t.Errorf("answered with board %q", view.Name)
	}
}

func TestMoveToTrash_CardMustBeGivenByID(t *testing.T) {
	s, api := newSetupServer(t)

	_, _, err := s.moveToTrash(context.Background(), nil, moveToTrashIn{Kind: "card", ID: "Fix the login bug"})
	if err == nil {
		t.Fatal("a card given by title was trashed")
	}
	if len(api.trashed) != 0 {
		t.Error("the API was called")
	}
}

func TestMoveToTrash_LabelByNameAnswersWithItsEntry(t *testing.T) {
	s, api := newSetupServer(t)

	_, entry, err := s.moveToTrash(context.Background(), nil, moveToTrashIn{Kind: "label", ID: "bug", Board: "Roadmap"})
	if err != nil {
		t.Fatal(err)
	}
	if len(api.trashed) != 1 || api.trashed[0] != bugID {
		t.Fatalf("trashed %v, want the bug label", api.trashed)
	}
	if entry.Entry != trashEntryOf(bugID) || entry.PurgeAt == "" {
		t.Errorf("entry = %+v", entry)
	}

	_, restored, err := s.restoreFromTrash(context.Background(), nil, restoreIn{Entry: entry.Entry})
	if err != nil {
		t.Fatal(err)
	}
	if restored.Restored != `label "bug"` || len(api.restored) != 1 {
		t.Errorf("restored %q, API saw %v", restored.Restored, api.restored)
	}
}

func trashEntryOf(objectID string) string {
	return "e" + objectID[1:]
}

func TestRegister_BoardSetupOnlyWhenAskedFor(t *testing.T) {
	for _, setup := range []bool{false, true} {
		names := toolNames(t, setup)
		if has := slices.Contains(names, "create_board"); has != setup {
			t.Errorf("boardSetup=%v: create_board registered = %v", setup, has)
		}
		if !slices.Contains(names, "move_to_trash") {
			t.Errorf("boardSetup=%v: move_to_trash missing", setup)
		}
	}
}

func toolNames(t *testing.T, boardSetup bool) []string {
	t.Helper()
	ctx := context.Background()
	s := mcp.NewServer(&mcp.Implementation{Name: "noeto", Version: "test"}, nil)
	Register(s, noeto.New("http://127.0.0.1:0", "noeto_pat_test"), t.TempDir(), boardSetup)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := s.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "test"}, nil).Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	list, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(list.Tools))
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

package tools

import (
	"context"
	"encoding/json"
	"testing"
)

func TestFindCards_ByMetadataKeyAndValueText(t *testing.T) {
	s, _ := newServer(t)

	_, result, err := s.findCards(context.Background(), nil, findCardsIn{
		Metadata: map[string]string{"branch": "SAFARI", "phase": ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cards) != 1 || result.Cards[0].ID != cardID {
		t.Fatalf("got %v, want only the login card", result.Cards)
	}
	if result.Cards[0].Metadata["phase"] != "review" {
		t.Errorf("metadata = %v, want it shown on a metadata search", result.Cards[0].Metadata)
	}
}

func TestFindCards_MissingMetadataKeyMatchesNothing(t *testing.T) {
	s, _ := newServer(t)

	_, result, err := s.findCards(context.Background(), nil, findCardsIn{Metadata: map[string]string{"pr": ""}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cards) != 0 {
		t.Fatalf("got %v, want no card without a pr key", result.Cards)
	}
}

func TestFindCards_LeavesMetadataOutWithoutAMetadataFilter(t *testing.T) {
	s, _ := newServer(t)

	_, result, err := s.findCards(context.Background(), nil, findCardsIn{Text: "login"})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cards) != 1 || result.Cards[0].Metadata != nil {
		t.Fatalf("got %v, want the login card without its metadata", result.Cards)
	}
}

func TestUpdateCard_MetadataSetsValuesAndClearsWithNull(t *testing.T) {
	s, fake := newServer(t)

	_, _, err := s.updateCard(context.Background(), nil, updateCardIn{
		Card:     cardID,
		Metadata: map[string]string{"pr": "https://example.test/pr/7", "phase": "none"},
	})
	if err != nil {
		t.Fatal(err)
	}

	var sent map[string]*string
	if err := json.Unmarshal(fake.patched["metadata"], &sent); err != nil {
		t.Fatalf("metadata = %s: %v", fake.patched["metadata"], err)
	}
	if v := sent["pr"]; v == nil || *v != "https://example.test/pr/7" {
		t.Errorf("pr = %v, want the URL", v)
	}
	if v, present := sent["phase"]; !present || v != nil {
		t.Errorf("phase = %v (present %v), want null to remove it", v, present)
	}
}

func TestGetCard_IncludesItsMetadata(t *testing.T) {
	s, _ := newServer(t)

	_, card, err := s.getCard(context.Background(), nil, cardIn{Card: cardID})
	if err != nil {
		t.Fatal(err)
	}
	if card.Metadata["branch"] != "fix/safari-login" {
		t.Errorf("metadata = %v, want the branch", card.Metadata)
	}
	if card.Updated != "2026-08-02T10:30:00Z" {
		t.Errorf("updated = %q, want the card's updated_at", card.Updated)
	}
}

package utils

import (
	"testing"

	"github.com/Ciptaaaa/Project-Management.git/models"
	"github.com/google/uuid"
)

func newList(id uuid.UUID, title string) models.List {
	return models.List{PublicID: id, Title: title}
}

func listTitles(lists []models.List) []string {
	out := make([]string, 0, len(lists))
	for _, l := range lists {
		out = append(out, l.Title)
	}
	return out
}

func sameOrder(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSortListByPosition(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()

	tests := []struct {
		name  string
		lists []models.List
		order []uuid.UUID
		want  []string
	}{
		{
			name:  "empty order returns the lists untouched",
			lists: []models.List{newList(a, "A"), newList(b, "B")},
			order: nil,
			want:  []string{"A", "B"},
		},
		{
			name:  "order decides the result",
			lists: []models.List{newList(a, "A"), newList(b, "B"), newList(c, "C")},
			order: []uuid.UUID{c, a, b},
			want:  []string{"C", "A", "B"},
		},
		{
			name:  "an already matching order stays put",
			lists: []models.List{newList(a, "A"), newList(b, "B")},
			order: []uuid.UUID{a, b},
			want:  []string{"A", "B"},
		},
		{
			name:  "order ids without a matching list are skipped",
			lists: []models.List{newList(a, "A")},
			order: []uuid.UUID{uuid.New(), a, uuid.New()},
			want:  []string{"A"},
		},
		{
			name:  "no lists with a filled order stays empty",
			lists: []models.List{},
			order: []uuid.UUID{a, b},
			want:  []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := listTitles(SortListByPosition(tc.lists, tc.order))
			if !sameOrder(got, tc.want) {
				t.Errorf("order = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSortListByPosition_DropsListsMissingFromTheOrder(t *testing.T) {
	// Known gap: a list absent from the order disappears from the result, so a
	// list created while another client held a stale order vanishes from the UI.
	a, b, missing := uuid.New(), uuid.New(), uuid.New()

	lists := []models.List{
		newList(a, "A"),
		newList(missing, "NOT-IN-ORDER"),
		newList(b, "B"),
	}

	got := listTitles(SortListByPosition(lists, []uuid.UUID{a, b}))

	if sameOrder(got, []string{"A", "B", "NOT-IN-ORDER"}) {
		t.Fatal("unlisted lists are now appended, the defect was fixed — update this test")
	}
	if !sameOrder(got, []string{"A", "B"}) {
		t.Fatalf("order = %v, want [A B] to match the current behaviour", got)
	}
	if len(got) != len(lists)-1 {
		t.Errorf("got %d lists, want %d — exactly one is dropped", len(got), len(lists)-1)
	}
}

func TestSortListByPosition_LeavesCallerSliceAlone(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	original := []models.List{newList(a, "A"), newList(b, "B")}

	SortListByPosition(original, []uuid.UUID{b, a})

	if got := listTitles(original); !sameOrder(got, []string{"A", "B"}) {
		t.Errorf("caller slice became %v, want it left as [A B]", got)
	}
}

func TestSortListByPosition_DuplicateIDInOrder(t *testing.T) {
	a := uuid.New()
	lists := []models.List{newList(a, "A")}

	got := listTitles(SortListByPosition(lists, []uuid.UUID{a, a}))

	if len(got) != 2 {
		t.Errorf("got %d lists (%v), a repeated id currently duplicates the list", len(got), got)
	}
}

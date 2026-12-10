package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

var (
	ctx = context.Background()
	dad = Actor{Email: "dad@example.com", Name: "Mario Rossi"}
	me  = Actor{Email: "me@example.com", Name: "Albert"}
	t0  = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func names(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Name
	}
	return out
}

func equal(a, b []string) bool {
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

func TestAddItemRecordsWhoAndState(t *testing.T) {
	s := newStore(t)
	it, err := s.AddItem(ctx, "  latte   intero ", StatusLow, dad, t0)
	if err != nil {
		t.Fatal(err)
	}
	if it.Name != "latte intero" || it.Status != StatusLow || it.AddedByEmail != dad.Email || it.AddedByName != dad.Name {
		t.Fatalf("unexpected item %+v", it)
	}
}

func TestAddItemSameNameUpdatesInsteadOfDuplicating(t *testing.T) {
	s := newStore(t)
	first, _ := s.AddItem(ctx, "Latte", StatusLow, dad, t0)
	again, err := s.AddItem(ctx, "LATTE", StatusOut, me, t0.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != first.ID || again.Status != StatusOut {
		t.Fatalf("expected same item moved to out, got %+v", again)
	}
	needed, _ := s.ListNeeded(ctx)
	if len(needed) != 1 {
		t.Fatalf("expected 1 item, got %d", len(needed))
	}
}

func TestAddItemRejectsEmptyNameAndBoughtStatus(t *testing.T) {
	s := newStore(t)
	if _, err := s.AddItem(ctx, "   ", StatusOut, dad, t0); !errors.Is(err, ErrEmptyName) {
		t.Fatalf("want ErrEmptyName, got %v", err)
	}
	if _, err := s.AddItem(ctx, "Pane", StatusBought, dad, t0); !errors.Is(err, ErrBadStatus) {
		t.Fatalf("want ErrBadStatus, got %v", err)
	}
}

func TestCleanNameTruncatesByCharacters(t *testing.T) {
	long := ""
	for range MaxNameLength + 10 {
		long += "è"
	}
	if got := []rune(CleanName(long)); len(got) != MaxNameLength {
		t.Fatalf("want %d runes, got %d", MaxNameLength, len(got))
	}
}

func TestBuyingLogsAPurchase(t *testing.T) {
	s := newStore(t)
	it, _ := s.AddItem(ctx, "Pane", StatusOut, me, t0)
	if _, err := s.SetStatus(ctx, it.ID, StatusBought, dad, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	// Tapping "bought" twice must not log a second purchase.
	s.SetStatus(ctx, it.ID, StatusBought, dad, t0.Add(2*time.Hour))

	log, _ := s.ListPurchases(ctx)
	if len(log) != 1 || log[0].ItemName != "Pane" || log[0].BoughtByEmail != dad.Email {
		t.Fatalf("unexpected purchases %+v", log)
	}
	needed, _ := s.ListNeeded(ctx)
	bought, _ := s.ListRecentlyBought(ctx, t0.Add(3*time.Hour))
	if len(needed) != 0 || !equal(names(bought), []string{"Pane"}) {
		t.Fatalf("needed=%v bought=%v", names(needed), names(bought))
	}
}

func TestPuttingBoughtItemBackCreditsNewAdder(t *testing.T) {
	s := newStore(t)
	it, _ := s.AddItem(ctx, "Caffè", StatusOut, me, t0)
	s.SetStatus(ctx, it.ID, StatusBought, dad, t0.Add(time.Hour))
	back, err := s.SetStatus(ctx, it.ID, StatusLow, dad, t0.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if back.Status != StatusLow || back.AddedByName != dad.Name || !back.CreatedAt.Equal(t0.Add(48*time.Hour)) {
		t.Fatalf("unexpected %+v", back)
	}
}

func TestLowToOutKeepsOriginalAdder(t *testing.T) {
	s := newStore(t)
	it, _ := s.AddItem(ctx, "Olio", StatusLow, me, t0)
	out, _ := s.SetStatus(ctx, it.ID, StatusOut, dad, t0.Add(time.Hour))
	if out.AddedByName != me.Name || out.StatusChangedByName != dad.Name {
		t.Fatalf("unexpected %+v", out)
	}
}

func TestSetStatusErrors(t *testing.T) {
	s := newStore(t)
	if _, err := s.SetStatus(ctx, 999, StatusBought, dad, t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	it, _ := s.AddItem(ctx, "Sale", StatusLow, dad, t0)
	if _, err := s.SetStatus(ctx, it.ID, Status("gone"), dad, t0); !errors.Is(err, ErrBadStatus) {
		t.Fatalf("want ErrBadStatus, got %v", err)
	}
}

func TestListNeededPutsOutBeforeLow(t *testing.T) {
	s := newStore(t)
	s.AddItem(ctx, "Pasta", StatusOut, dad, t0)
	s.AddItem(ctx, "Sale", StatusLow, dad, t0.Add(time.Second))
	s.AddItem(ctx, "Uova", StatusOut, dad, t0.Add(2*time.Second))
	needed, _ := s.ListNeeded(ctx)
	if want := []string{"Uova", "Pasta", "Sale"}; !equal(names(needed), want) {
		t.Fatalf("want %v, got %v", want, names(needed))
	}
}

func TestBoughtItemsHideAfterAWeekButKeepHistory(t *testing.T) {
	s := newStore(t)
	it, _ := s.AddItem(ctx, "Riso", StatusOut, dad, t0)
	s.SetStatus(ctx, it.ID, StatusBought, dad, t0)
	bought, _ := s.ListRecentlyBought(ctx, t0.Add(RecentlyBought+time.Millisecond))
	log, _ := s.ListPurchases(ctx)
	if len(bought) != 0 || len(log) != 1 {
		t.Fatalf("bought=%v purchases=%d", names(bought), len(log))
	}
}

func TestDeletingKeepsPurchaseHistory(t *testing.T) {
	s := newStore(t)
	it, _ := s.AddItem(ctx, "Riso", StatusOut, dad, t0)
	s.SetStatus(ctx, it.ID, StatusBought, dad, t0)
	if err := s.DeleteItem(ctx, it.ID); err != nil {
		t.Fatal(err)
	}
	log, _ := s.ListPurchases(ctx)
	if len(log) != 1 || log[0].ItemID.Valid || log[0].ItemName != "Riso" {
		t.Fatalf("unexpected %+v", log)
	}
}

func TestReopenKeepsDataAndSkipsAppliedMigrations(t *testing.T) {
	path := t.TempDir() + "/hermes.db"
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.AddItem(ctx, "Latte", StatusOut, dad, t0)
	s.Close()
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	needed, _ := s.ListNeeded(ctx)
	if len(needed) != 1 {
		t.Fatalf("want 1 item after reopen, got %d", len(needed))
	}
}

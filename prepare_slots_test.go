package sqlite

import "testing"

// TestPrepareSlotOwnership checks that a connection keeps only its own pair
// of output slots, including after a failed prepare, and releases them on close.
func TestPrepareSlotOwnership(t *testing.T) {
	open := func() *conn {
		t.Helper()
		c, err := newConn(":memory:")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := c.Close(); err != nil {
				t.Error(err)
			}
		})
		return c
	}
	first, second := open(), open()
	if _, err := first.Exec("INVALID SQL", nil); err == nil {
		t.Fatal("accepted invalid statement")
	}
	slots := first.prepareSlots
	if slots == 0 {
		t.Fatal("failed prepare lost its output slots")
	}
	for _, c := range []*conn{first, second} {
		if _, err := c.Exec("CREATE TABLE t(n); INSERT INTO t VALUES(1)", nil); err != nil {
			t.Fatal(err)
		}
	}
	if first.prepareSlots != slots || second.prepareSlots == 0 || second.prepareSlots == slots {
		t.Fatal("expected separate, reusable output slots per connection")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if first.prepareSlots != 0 {
		t.Fatal("closed connection retained output slots")
	}
	if _, err := second.Exec("INSERT INTO t VALUES(2)", nil); err != nil {
		t.Fatal(err)
	}
}

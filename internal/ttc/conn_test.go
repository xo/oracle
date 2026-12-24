package ttc

import (
	"context"
	"database/sql/driver"
	"testing"
)

func TestValidatorInterface(t *testing.T) {
	// Test that Conn implements driver.Validator interface
	var conn any = &Conn{}
	if _, ok := conn.(driver.Validator); !ok {
		t.Error("Conn does not implement driver.Validator interface")
	}
}

func TestSessionResetterInterface(t *testing.T) {
	// Test that Conn implements driver.SessionResetter interface
	var conn any = &Conn{}
	if _, ok := conn.(driver.SessionResetter); !ok {
		t.Error("Conn does not implement driver.SessionResetter interface")
	}
}

func TestIsValidMethod(t *testing.T) {
	// Create a basic connection instance
	conn := &Conn{
		State: Closed,
		bad:   false,
	}

	// Test closed connection is invalid
	if conn.IsValid() {
		t.Error("Expected closed connection to be invalid")
	}

	// Test opened connection is valid
	conn.State = Opened
	if !conn.IsValid() {
		t.Error("Expected opened connection to be valid")
	}

	// Test bad connection is invalid even when opened
	conn.bad = true
	if conn.IsValid() {
		t.Error("Expected bad connection to be invalid")
	}

	// Test connection is valid when opened and not bad
	conn.bad = false
	conn.State = Opened
	if !conn.IsValid() {
		t.Error("Expected opened, non-bad connection to be valid")
	}
}

func TestResetSessionMethod(t *testing.T) {
	ctx := context.Background()

	// Test reset session on good connection
	conn := &Conn{
		State: Opened,
		bad:   false,
	}

	err := conn.ResetSession(ctx)
	if err != nil {
		t.Errorf("Expected no error on good connection, got: %v", err)
	}

	// Test reset session on bad connection returns ErrBadConn
	conn.bad = true
	err = conn.ResetSession(ctx)
	if err != driver.ErrBadConn {
		t.Errorf("Expected driver.ErrBadConn on bad connection, got: %v", err)
	}
}

// TestWrapResultsetArgs runs the query text that WrapRefCursor uses with
// arguments that are not the rows of a cursor, which panicked. It is the
// fault that sijms/go-ora#818 names.
func TestWrapResultsetArgs(t *testing.T) {
	want := &Rows{}
	for _, test := range []struct {
		name string
		args []driver.NamedValue
		ok   bool
	}{
		{"no argument", nil, false},
		{"NULL", []driver.NamedValue{{Value: nil}}, false},
		{"a string", []driver.NamedValue{{Value: "x"}}, false},
		{"two arguments", []driver.NamedValue{{Value: want}, {Value: want}}, false},
		{"rows", []driver.NamedValue{{Value: want}}, true},
	} {
		rows, err := new(Conn).QueryContext(t.Context(), wrapResultset, test.args)
		if (err == nil) != test.ok || test.ok && rows != driver.Rows(want) {
			t.Errorf("%s: got %v, %v", test.name, rows, err)
		}
	}
}

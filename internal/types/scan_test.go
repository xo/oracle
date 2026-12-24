package types

import (
	"bytes"
	"testing"
)

// TestScanCopiesBytes scans a []byte that its owner then changes. The driver
// owns the bytes that database/sql passes to Scan, so a Scanner must copy
// them. It is the fault that sijms/go-ora#821 names.
func TestScanCopiesBytes(t *testing.T) {
	var raw Raw
	var blob Blob
	for _, test := range []struct {
		name  string
		scan  func(any) error
		value func() []byte
	}{
		{"Raw", raw.Scan, func() []byte { return raw.bValue }},
		{"Blob", blob.Scan, func() []byte { return blob.bValue }},
	} {
		src := []byte("one")
		if err := test.scan(src); err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		copy(src, "two")
		if got := test.value(); !bytes.Equal(got, []byte("one")) {
			t.Errorf("%s: got %q, want %q", test.name, got, "one")
		}
		if err := test.scan([]byte{}); err != nil || test.value() == nil {
			t.Errorf("%s: an empty value is NULL, %v", test.name, err)
		}
		if err := test.scan(nil); err != nil || test.value() != nil {
			t.Errorf("%s: a NULL gives %q, %v", test.name, test.value(), err)
		}
	}
}

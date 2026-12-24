package types

import (
	"bytes"
	"fmt"
	"uuid"
)

type Raw struct {
	Basic
}

// Value returns the bytes of the RAW, or nil for a NULL. go-ora returned a
// nil []byte in an any, which is not nil, so a NULL scanned into a
// sql.Null[[]byte] as a valid value.
func (raw *Raw) Value() (any, error) {
	if raw.bValue == nil {
		return nil, nil
	}
	return raw.bValue, nil
}
func (raw *Raw) SetValue(input any) error {
	input, verr := ValueOf(input)
	if verr != nil {
		return verr
	}
	if input == nil {
		raw.bValue = nil
		return nil
	}
	switch data := input.(type) {
	case []byte:
		raw.bValue = data
	case *[]byte:
		raw.bValue = *data
	case string:
		raw.bValue = []byte(data)
	case *string:
		raw.bValue = []byte(*data)
	case uuid.UUID:
		raw.bValue = data[:]
	case *uuid.UUID:
		if data != nil {
			raw.bValue = data[:]
		}
	default:
		return fmt.Errorf("cannot set value of type %T into Blob", input)
	}
	return nil
}

// Scan sets the RAW to input. It copies a []byte, because the driver owns the
// bytes that database/sql passes to a Scanner.
func (raw *Raw) Scan(input any) error {
	if b, ok := input.([]byte); ok {
		input = bytes.Clone(b)
	}
	return raw.SetValue(input)
}

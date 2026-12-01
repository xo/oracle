package ttc

import (
	"testing"

	"github.com/xo/oracle/internal/charset"
	"github.com/xo/oracle/internal/tns"
	"github.com/xo/oracle/internal/types"
)

// TestLoadVectorColumn reads the describe of a VECTOR(3, FLOAT32) column as
// 23.26.4 sends it. The scale comes as a number with a length byte, 01 04, as
// for a NUMBER. The driver read it as one byte and read each later field from
// the wrong place, so a query of a VECTOR failed.
func TestLoadVectorColumn(t *testing.T) {
	session := tns.NewSessionWithInputBufferForDebug([]byte{
		0x7f,       // the type, VECTOR
		0x00,       // the flags
		0x02,       // the precision
		0x01, 0x04, // the scale
		0x02, 0x20, 0x08, // the size, 8200
		0x00,       // the count of the array
		0x00,       // the flags of the continuation
		0x00,       // the ID of the type
		0x00,       // the version
		0x00,       // the charset
		0x00,       // the charset form
		0x01, 0x03, // the count of characters
		0x01, 0x03, // the collation
		0x01,                            // NULL is allowed
		0x03,                            // the length of the name in v7
		0x01, 0x03, 0x03, 'F', '3', '2', // the name
		0x00,             // the schema
		0x00,             // the name of the type
		0x00,             // the position of the column
		0x02, 0x04, 0x00, // the flags of the UDS
		0x00,       // the schema of the domain
		0x00,       // the name of the domain
		0x00,       // the count of the annotations
		0x01, 0x03, // the dimensions
		0x02, // the format, FLOAT32
		0x00, // the flags of the vector
	})
	session.TTCVersion = 24
	session.StrConv = charset.New(873)
	var par ParameterInfo
	if err := par.load(&Conn{session: session}); err != nil {
		t.Fatal(err)
	}
	if par.DataType != types.VECTOR || par.Name != "F32" || par.MaxLen != 8200 || par.VectorDim != 3 || par.VectorFormat != 2 {
		t.Errorf("got type %d, name %q, size %d, dimensions %d, format %d, want VECTOR, F32, 8200, 3, 2",
			par.DataType, par.Name, par.MaxLen, par.VectorDim, par.VectorFormat)
	}
	if b, err := session.ReadByte(); err == nil {
		t.Errorf("the describe has a byte left, %#x", b)
	}
}

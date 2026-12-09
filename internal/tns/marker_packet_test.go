package tns

import (
	"bufio"
	"bytes"
	"errors"
	"net"
	"testing"
	"time"
)

// markerConn is a net.Conn that stands for a server. Read returns the packets
// of the server, and Write keeps the type of each marker that the session
// writes.
type markerConn struct {
	net.Conn
	in      *bytes.Reader
	written []byte
}

func (c *markerConn) Read(b []byte) (int, error) {
	return c.in.Read(b)
}

func (c *markerConn) Write(b []byte) (int, error) {
	if len(b) == 11 && PacketType(b[4]) == MARKER {
		c.written = append(c.written, b[10])
	}
	return len(b), nil
}

func (*markerConn) SetReadDeadline(time.Time) error  { return nil }
func (*markerConn) SetWriteDeadline(time.Time) error { return nil }

// testMarker returns a marker packet of the type t, as a server sends it
// before the handshake ends.
func testMarker(t uint8) []byte {
	return []byte{0, 0xB, 0, 0, byte(MARKER), 0, 0, 0, 1, 0, t}
}

// testData returns a data packet that holds payload.
func testData(payload ...byte) []byte {
	return append([]byte{0, byte(10 + len(payload)), 0, 0, byte(DATA), 0, 0, 0, 0, 0}, payload...)
}

// TestProcessMarker checks that the session answers the markers of the
// server, and then reads the data that follows them. For an error the server
// sends a break and echoes the reset of the client. For a break of the client
// it sends a reset. For a batch that a break stopped in the wait for a lock,
// 19c sends a reset again after the reset of the client, and waits for its
// answer. The driver did not answer it, and the call waited for ever,
// sijms/go-ora#793.
func TestProcessMarker(t *testing.T) {
	tests := []struct {
		name   string
		server [][]byte
		resets int
	}{
		{"an error", [][]byte{testMarker(markerTypeBreak), testMarker(markerTypeReset), testData(4)}, 1},
		{"a break", [][]byte{testMarker(markerTypeReset), testData(4)}, 1},
		{"a break of a batch", [][]byte{testMarker(markerTypeReset), testMarker(markerTypeReset), testData(4)}, 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			session := NewSessionWithInputBufferForDebug(nil)
			conn := &markerConn{in: bytes.NewReader(bytes.Join(test.server, nil))}
			session.conn = conn
			session.reader = bufio.NewReader(conn)
			if _, err := session.read(1); !errors.Is(err, ErrConnReset) {
				t.Fatalf("got %v, want ErrConnReset", err)
			}
			if b, err := session.ReadByte(); err != nil || b != 4 {
				t.Errorf("the data after the markers: got %d, %v, want 4", b, err)
			}
			if want := bytes.Repeat([]byte{markerTypeReset}, test.resets); !bytes.Equal(conn.written, want) {
				t.Errorf("the markers of the client: got %v, want %v", conn.written, want)
			}
			if conn.in.Len() != 0 {
				t.Errorf("%d bytes of the server are left", conn.in.Len())
			}
		})
	}
}

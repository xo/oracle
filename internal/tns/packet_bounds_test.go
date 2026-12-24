package tns

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xo/oracle/internal/config"
)

// These tests hold the faults that sijms/go-ora#820 names: a packet whose
// lengths are wrong made the driver panic, allocate 4 GiB or loop.

// scriptConn is a net.Conn whose reads return the steps in order, and then
// io.EOF. It discards what is written.
type scriptConn struct {
	net.Conn

	steps []readStep
}

// readStep is the result of one read.
type readStep struct {
	data []byte
	err  error
}

func (c *scriptConn) Read(b []byte) (int, error) {
	if len(c.steps) == 0 {
		return 0, io.EOF
	}
	step := c.steps[0]
	c.steps = c.steps[1:]
	return copy(b, step.data), step.err
}

func (c *scriptConn) Write(b []byte) (int, error)      { return len(b), nil }
func (c *scriptConn) Close() error                     { return nil }
func (c *scriptConn) SetDeadline(time.Time) error      { return nil }
func (c *scriptConn) SetReadDeadline(time.Time) error  { return nil }
func (c *scriptConn) SetWriteDeadline(time.Time) error { return nil }

// scriptSession returns a session that reads steps, after a handshake with
// the TNS version, or before one when version is 0.
func scriptSession(version uint16, steps ...readStep) *Session {
	session := NewSession(&config.ConnectionConfig{}, slog.New(slog.DiscardHandler))
	session.conn = &scriptConn{steps: steps}
	session.reader = bufio.NewReader(session.conn)
	session.Context.Version = version
	session.Context.handshakeComplete = version != 0
	return session
}

// testPacket returns a packet of typ with body, whose length is of 2 bytes.
func testPacket(typ PacketType, body ...byte) []byte {
	b := make([]byte, 8, 8+len(body))
	binary.BigEndian.PutUint16(b, uint16(8+len(body)))
	b[4] = byte(typ)
	return append(b, body...)
}

// TestPacketLength reads headers whose length is below the header itself or
// over the longest packet.
func TestPacketLength(t *testing.T) {
	for _, test := range []struct {
		name    string
		version uint16
		head    []byte
	}{
		{"0 in 2 bytes", 0, []byte{0, 0, 0, 0, 6, 0, 0, 0}},
		{"7 in 2 bytes", 0, []byte{0, 7, 0, 0, 6, 0, 0, 0}},
		{"7 in 4 bytes", 319, []byte{0, 0, 0, 7, 6, 0, 0, 0}},
		{"1 GiB in 4 bytes", 319, []byte{0x40, 0, 0, 0, 6, 0, 0, 0}},
	} {
		_, err := scriptSession(test.version, readStep{data: test.head}).readPacket()
		if err == nil || !strings.Contains(err.Error(), "invalid packet length") {
			t.Errorf("%s: got %v", test.name, err)
		}
	}
}

// TestInterruptedHeader reads a packet whose header a timeout cut in two. The
// next read took the header alone as the whole packet.
func TestInterruptedHeader(t *testing.T) {
	pck := testPacket(DATA, 0, 0, 'a', 'b', 'c')
	for _, cut := range []int{3, 8, 10} {
		session := scriptSession(0,
			readStep{data: pck[:cut], err: os.ErrDeadlineExceeded},
			readStep{data: pck[cut:]},
		)
		if _, err := session.readPacket(); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("cut at %d: got %v, want a timeout", cut, err)
		}
		if _, err := session.readPacket(); err != nil {
			t.Errorf("cut at %d: %v", cut, err)
			continue
		}
		if got := session.inBuffer.String(); got != "abc" {
			t.Errorf("cut at %d: got %q, want %q", cut, got, "abc")
		}
	}
}

// TestResendLimit reads from a server that asks for the last packets again
// without end.
func TestResendLimit(t *testing.T) {
	var steps []readStep
	for range 100 {
		steps = append(steps, readStep{data: testPacket(RESEND)})
	}
	_, err := scriptSession(0, steps...).readPacket()
	if err == nil || errors.Is(err, io.EOF) {
		t.Errorf("got %v, want the limit of resends", err)
	}
	session := scriptSession(0,
		readStep{data: testPacket(RESEND)},
		readStep{data: testPacket(MARKER, 1, 0, 1)},
	)
	if pck, err := session.readPacket(); err != nil || pck.getPacketType() != MARKER {
		t.Errorf("after one resend: got %v, %v", pck, err)
	}
}

// TestMalformedPackets reads packets whose inner lengths and offsets point
// outside of them.
func TestMalformedPackets(t *testing.T) {
	accept := func(edit func(b []byte)) []byte {
		b := make([]byte, 45)
		binary.BigEndian.PutUint16(b, 45)
		b[4] = byte(ACCEPT)
		binary.BigEndian.PutUint16(b[8:], 318)
		binary.BigEndian.PutUint16(b[20:], 45)
		binary.BigEndian.PutUint32(b[32:], 8192)
		binary.BigEndian.PutUint32(b[36:], 8192)
		edit(b)
		return b
	}
	tests := []struct {
		name string
		data []byte
		ok   bool
	}{
		{"accept", accept(func([]byte) {}), true},
		{"accept with its data after the end", accept(func(b []byte) { b[21] = 200 }), false},
		{"accept with an address that wraps", accept(func(b []byte) { copy(b[28:], []byte{0xFF, 0xFF, 0, 2}) }), true},
		{"accept with a data unit of 64", accept(func(b []byte) { binary.BigEndian.PutUint32(b[32:], 64) }), false},
		{"accept of 319 with no UUID", accept(func(b []byte) { b[9] = 319 - 256 }), true},
		{"accept of 318 in 32 bytes", accept(func(b []byte) { b[1], b[21] = 32, 32 })[:32], false},
		{"accept with half a session ID", func() []byte {
			b := make([]byte, 32)
			b[1], b[4], b[5], b[9], b[21] = 32, byte(ACCEPT), 1, 0, 32
			binary.BigEndian.PutUint16(b[8:], 314)
			binary.BigEndian.PutUint16(b[12:], 8192)
			binary.BigEndian.PutUint16(b[14:], 8192)
			return b
		}(), true},
		{"refuse", testPacket(REFUSE, 0, 0, 0, 1, 'x'), true},
		{"refuse with a length that wraps", testPacket(REFUSE, 0, 0, 0xFF, 0xFA), true},
		{"redirect", testPacket(REDIRECT, 0, 1, 'x'), true},
		{"redirect with its data after the end", testPacket(REDIRECT, 0, 200, 'x'), false},
		{"redirect with a length that wraps", testPacket(REDIRECT, 0xFF, 0xFA, 'x'), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := scriptSession(0, readStep{data: test.data}).readPacket()
			if (err == nil) != test.ok {
				t.Errorf("got %v, want ok %t", err, test.ok)
			}
		})
	}
}

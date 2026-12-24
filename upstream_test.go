package oracle_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo/oracle"
)

// These tests hold the faults of sijms/go-ora that this driver fixed, each
// named for its issue, against a live server.

// TestUntypedNullRow is sijms/go-ora#776: a query whose only columns are
// NULL returned no row and no error. It is also sijms/go-ora#816: a NUMBER of
// length 0, as TO_NUMBER(NULL) gives, put the columns after it out of step.
func TestUntypedNullRow(t *testing.T) {
	db := openLive(t)
	tests := []struct {
		query string
		want  [][]any
	}{
		{"SELECT NULL a FROM dual", [][]any{{nil}}},
		{"SELECT '' a FROM dual", [][]any{{nil}}},
		{"SELECT CASE WHEN 1=0 THEN 0 END a FROM dual", [][]any{{nil}}},
		{"SELECT CASE WHEN 1=0 THEN 0 END a, NULL b FROM dual CONNECT BY LEVEL <= 3", [][]any{{nil, nil}, {nil, nil}, {nil, nil}}},
		{"SELECT 'x' b, NULL a FROM dual", [][]any{{"x", nil}}},
		{"SELECT NULL a FROM dual WHERE 1=0", nil},
		{"SELECT TO_NUMBER(NULL) a FROM dual", [][]any{{nil}}},
		{"SELECT TO_NUMBER(NULL) a, 'x' b FROM dual", [][]any{{nil, "x"}}},
		{"SELECT 'x' b, TO_NUMBER(NULL) + 0 a FROM dual", [][]any{{"x", nil}}},
		{"SELECT TO_NUMBER(NULL) a, 'x' b FROM dual CONNECT BY LEVEL <= 3", [][]any{{nil, "x"}, {nil, "x"}, {nil, "x"}}},
	}
	for _, test := range tests {
		rows, err := db.QueryContext(t.Context(), test.query)
		if err != nil {
			t.Errorf("%s: %v", test.query, err)
			continue
		}
		cols, _ := rows.Columns()
		var got [][]any
		for rows.Next() {
			row := make([]any, len(cols))
			dest := make([]any, len(row))
			for i := range row {
				dest[i] = &row[i]
			}
			if err := rows.Scan(dest...); err != nil {
				t.Errorf("%s: %v", test.query, err)
			}
			got = append(got, row)
		}
		if err := rows.Err(); err != nil {
			t.Errorf("%s: %v", test.query, err)
		}
		_ = rows.Close()
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: got %v, want %v", test.query, got, test.want)
		}
	}
}

// TestReturningStringWithNoSize is sijms/go-ora#703: RETURNING into a string
// through sql.Out with no size broke the connection, and later cut the value.
func TestReturningStringWithNoSize(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	const table = "xo_oracle_returning"
	if _, err := db.ExecContext(ctx, "BEGIN EXECUTE IMMEDIATE 'DROP TABLE "+table+" PURGE'; EXCEPTION WHEN OTHERS THEN NULL; END;"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (id NUMBER(10), name VARCHAR2(50))"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP TABLE " + table + " PURGE") })
	var id int64
	var name string
	_, err := db.ExecContext(ctx, "INSERT INTO "+table+" (id, name) VALUES (:1, :2) RETURNING id, name INTO :3, :4",
		7, "TestTest", sql.Out{Dest: &id}, sql.Out{Dest: &name})
	if err != nil {
		t.Fatal(err)
	}
	if id != 7 || name != "TestTest" {
		t.Errorf("got %d and %q, want 7 and TestTest", id, name)
	}
}

type (
	namedString string
	namedInt    int64
)

// TestNamedTypes is sijms/go-ora#699: a named type such as type ID string
// gave unsupported go type.
func TestNamedTypes(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	var s string
	if err := db.QueryRowContext(ctx, "SELECT :1 FROM dual", namedString("abc")).Scan(&s); err != nil || s != "abc" {
		t.Errorf("named string: got %q, %v", s, err)
	}
	var n int64
	if err := db.QueryRowContext(ctx, "SELECT :1 FROM dual", namedInt(42)).Scan(&n); err != nil || n != 42 {
		t.Errorf("named int: got %d, %v", n, err)
	}
	var d time.Duration
	if err := db.QueryRowContext(ctx, "SELECT :1 FROM dual", 90*time.Second).Scan(&d); err != nil || d != 90*time.Second {
		t.Errorf("time.Duration, which the driver binds as an interval: got %v, %v", d, err)
	}
}

// TestUnopenedRefCursor is sijms/go-ora#671: a REF CURSOR that the procedure
// never opened broke the connection. It is an error, and the connection
// stays usable.
func TestUnopenedRefCursor(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	if _, err := db.ExecContext(ctx, `CREATE OR REPLACE PROCEDURE xo_oracle_cursor(c OUT SYS_REFCURSOR) AS BEGIN NULL; END;`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP PROCEDURE xo_oracle_cursor") })
	var cur oracle.RefCursor
	_, err := db.ExecContext(ctx, "BEGIN xo_oracle_cursor(:1); END;", sql.Out{Dest: &cur})
	if err == nil {
		t.Error("an unopened cursor gives no error")
	}
	usable(t, db)
}

// TestBatchLengths is sijms/go-ora#695: an empty array in a batch panicked,
// and arrays of different lengths were cut to the shortest.
func TestBatchLengths(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	const table = "xo_oracle_batch"
	if _, err := db.ExecContext(ctx, "BEGIN EXECUTE IMMEDIATE 'DROP TABLE "+table+" PURGE'; EXCEPTION WHEN OTHERS THEN NULL; END;"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (id NUMBER(10), name VARCHAR2(50))"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP TABLE " + table + " PURGE") })
	insert := "INSERT INTO " + table + " (id, name) VALUES (:1, :2)"
	if _, err := db.ExecContext(ctx, insert, []int64{}, []string{}); err == nil {
		t.Error("an empty batch gives no error")
	}
	if _, err := db.ExecContext(ctx, insert, []int64{1, 2, 3}, []string{"a", "b"}); err == nil {
		t.Error("arrays of 3 and 2 rows give no error")
	}
	if _, err := db.ExecContext(ctx, insert, []int64{1, 2}, []string{"a", "b", "c"}); err == nil {
		t.Error("arrays of 2 and 3 rows give no error")
	}
	res, err := db.ExecContext(ctx, insert, []int64{1, 2}, []string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := res.RowsAffected(); err != nil || n != 2 {
		t.Errorf("a batch of 2 rows affects %d, %v", n, err)
	}
	usable(t, db)
}

// TestBatchError is sijms/go-ora#698: a batch whose row broke a key waited
// until the network timed out on 11g, where it returns ORA-00001.
func TestBatchError(t *testing.T) {
	db := openLive(t)
	const table = "xo_oracle_batch_error"
	if _, err := db.ExecContext(t.Context(), "BEGIN EXECUTE IMMEDIATE 'DROP TABLE "+table+" PURGE'; EXCEPTION WHEN OTHERS THEN NULL; END;"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "CREATE TABLE "+table+" (id NUMBER(10) PRIMARY KEY, name VARCHAR2(20), val NUMBER(10))"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP TABLE " + table + " PURGE") })
	merge := `MERGE INTO ` + table + ` t
		USING (SELECT :id id, :name name, :val val FROM dual) s
		ON (s.id = t.id AND s.name = t.name)
		WHEN MATCHED THEN UPDATE SET t.val = s.val
		WHEN NOT MATCHED THEN INSERT (id, name, val) VALUES (s.id, s.name, s.val)`
	tests := []struct {
		name  string
		query string
		args  []any
	}{
		{"insert", "INSERT INTO " + table + " (id, name, val) VALUES (:1, :2, :3)", []any{[]int64{1, 1}, []string{"a", "b"}, []int64{1, 2}}},
		{"merge", merge, []any{sql.Named("id", []int64{2, 2}), sql.Named("name", []string{"a", "b"}), sql.Named("val", []int64{1, 2})}},
	}
	for _, test := range tests {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		_, err := db.ExecContext(ctx, test.query, test.args...)
		cancel()
		var serr *oracle.ServerError
		if !errors.As(err, &serr) || serr.ErrCode != 1 {
			t.Errorf("%s: got %v, want ORA-00001", test.name, err)
		}
	}
	usable(t, db)
}

// TestClobOutsideBMP is sijms/go-ora#769: on 19c a CLOB of over about 8K
// UTF-16 units with characters outside the BMP read back with U+FFFD in
// place of some of them.
func TestClobOutsideBMP(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	const table = "xo_oracle_clob_bmp"
	if _, err := db.ExecContext(ctx, "BEGIN EXECUTE IMMEDIATE 'DROP TABLE "+table+" PURGE'; EXCEPTION WHEN OTHERS THEN NULL; END;"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (v CLOB)"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec("DROP TABLE " + table + " PURGE") })
	// the server builds the value, so that only the read is tested
	_, err := db.ExecContext(ctx, `DECLARE c CLOB; BEGIN
		DBMS_LOB.CREATETEMPORARY(c, TRUE);
		FOR i IN 1..10000 LOOP DBMS_LOB.WRITEAPPEND(c, 3, UNISTR('\D55C\D83D\DE00')); END LOOP;
		DBMS_LOB.WRITEAPPEND(c, 1, UNISTR('\B05D'));
		INSERT INTO `+table+` VALUES (c); END;`)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if err := db.QueryRowContext(ctx, "SELECT v FROM "+table).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("한😀", 10000) + "끝"; got != want {
		t.Errorf("got %d bytes with %d U+FFFD, want %d bytes", len(got), strings.Count(got, "�"), len(want))
	}
}

// TestXMLType is sijms/go-ora#771: an XMLType came back NULL on Autonomous
// Database, whose flag word is 0x8014, and one of about 254 bytes or more
// hung. go-ora read no XMLType at all in v3.
func TestXMLType(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	createTable(t, db, "xo_oracle_xml", "id NUMBER, x XMLTYPE")
	tests := []struct {
		insert string
		want   string
	}{
		{"XMLTYPE('<a>1</a>')", "<a>1</a>"},
		{"XMLTYPE('<a>' || RPAD('x', 3000, 'x') || '</a>')", "<a>" + strings.Repeat("x", 3000) + "</a>"},
		{"XMLTYPE(TO_CLOB('<a>') || RPAD(TO_CLOB('y'), 32000, 'y') || TO_CLOB('</a>'))", "<a>" + strings.Repeat("y", 32000) + "</a>"},
		{"NULL", ""},
	}
	for i, test := range tests {
		if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_xml VALUES (:1, "+test.insert+")", i); err != nil {
			t.Fatalf("%s: %v", test.insert, err)
		}
	}
	for i, test := range tests {
		qctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		var got sql.NullString
		err := db.QueryRowContext(qctx, "SELECT x FROM xo_oracle_xml WHERE id = :1", i).Scan(&got)
		cancel()
		if err != nil {
			t.Errorf("%s: %v", test.insert, err)
			continue
		}
		// the server can indent or end the text with a newline
		if g := strings.TrimSpace(got.String); g != test.want {
			t.Errorf("%s: got %d bytes %.40q, want %d bytes", test.insert, len(g), g, len(test.want))
		}
	}
	usable(t, db)
}

// TestClobCharset is sijms/go-ora#733: text outside ASCII written through
// the LOB API read back garbled. Here it reads back whole, into a CLOB
// column and as a CLOB bound into a VARCHAR2.
func TestClobCharset(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	createTable(t, db, "xo_oracle_clob_charset", "id NUMBER, c CLOB, v VARCHAR2(4000 CHAR)")
	long := strings.Repeat("سلام دنیا ", 300)
	short := strings.Repeat("سلام ", 100)
	c1, err := oracle.CreateClob(ctx, db, long, false)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := oracle.CreateClob(ctx, db, short, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_clob_charset VALUES (1, :1, :2)", c1, c2); err != nil {
		t.Fatal(err)
	}
	var c, v string
	if err := db.QueryRowContext(ctx, "SELECT c, v FROM xo_oracle_clob_charset").Scan(&c, &v); err != nil {
		t.Fatal(err)
	}
	if c != long || v != short {
		t.Errorf("got %d and %d bytes, want %d and %d", len(c), len(v), len(long), len(short))
	}
}

// TestLobRows is sijms/go-ora#664: a fetch of rows with LOB values asked
// for about 1,500 rows, or 65,537 when a LOB came inline as a LONG, and held
// every value of them at once. Here the heap stays far below the size of the
// rows, in each LOB fetch mode.
func TestLobRows(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	createTable(t, db, "xo_oracle_lob_rows", "c CLOB")
	const size, rows = 256 * 4000, 100
	_, err := db.ExecContext(ctx, `DECLARE l CLOB;
		BEGIN
			INSERT INTO xo_oracle_lob_rows VALUES (EMPTY_CLOB()) RETURNING c INTO l;
			FOR i IN 1..256 LOOP DBMS_LOB.WRITEAPPEND(l, 4000, RPAD('y', 4000, 'y')); END LOOP;
		END;`)
	if err != nil {
		t.Fatal(err)
	}
	heap := func() uint64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for _, mode := range []oracle.LobFetch{oracle.LobFetchInline, oracle.LobFetchStream} {
		before := heap()
		r, err := db.QueryContext(ctx, `SELECT c FROM xo_oracle_lob_rows,
			(SELECT LEVEL FROM dual CONNECT BY LEVEL <= `+strconv.Itoa(rows)+`)`, oracle.WithLobFetch(mode))
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		n, most := 0, uint64(0)
		for r.Next() {
			var c string
			if err := r.Scan(&c); err != nil || len(c) != size {
				t.Fatalf("%s: row %d has %d bytes, %v", mode, n, len(c), err)
			}
			if n++; n%10 == 0 {
				most = max(most, heap())
			}
		}
		if err := r.Err(); err != nil || n != rows {
			t.Fatalf("%s: %d rows, %v", mode, n, err)
		}
		if grew := int64(most) - int64(before); grew > rows*size/4 {
			t.Errorf("%s: the heap grew by %d bytes for %d rows of %d", mode, grew, rows, size)
		}
	}
}

// TestNetworkEncryption is sijms/go-ora#729: with native network encryption
// required, the driver gave AES the IV of 20 bytes that a server before 12c
// sends, and panicked on 11g. Here the client requires encryption and
// checksums, and the session reports both.
func TestNetworkEncryption(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	cfg, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TLS != nil || cfg.SSLMode != "" && cfg.SSLMode != oracle.SSLDisable {
		t.Skip("the DSN uses TLS, which replaces native network encryption")
	}
	cfg.Encryption, cfg.Checksum = oracle.ServiceRequired, oracle.ServiceRequired
	c, err := oracle.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(c)
	defer db.Close()
	ctx := t.Context()
	rows, err := db.QueryContext(ctx, `SELECT network_service_banner FROM v$session_connect_info
		WHERE sid = SYS_CONTEXT('USERENV', 'SID')`)
	if err != nil {
		t.Fatal(err)
	}
	var banners []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		banners = append(banners, strings.ToLower(s))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(banners, "\n")
	for _, want := range []string{"encryption service adapter", "crypto-checksumming service adapter"} {
		if !strings.Contains(all, want) {
			t.Errorf("the session has no %s: %q", want, banners)
		}
	}
	// rows of many packets, each encrypted
	var n, size int
	err = db.QueryRowContext(ctx, `SELECT count(*), sum(length(v)) FROM
		(SELECT RPAD(:1, 4000, 'x') v FROM dual CONNECT BY LEVEL <= 100)`, "abc").Scan(&n, &size)
	if err != nil || n != 100 || size != 400_000 {
		t.Errorf("read %d rows of %d characters, %v", n, size, err)
	}
	rows, err = db.QueryContext(ctx, "SELECT RPAD('x', 4000, 'x') FROM dual CONNECT BY LEVEL <= 100")
	if err != nil {
		t.Fatal(err)
	}
	n = 0
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil || len(v) != 4000 {
			t.Fatalf("row %d: %d bytes, %v", n, len(v), err)
		}
		n++
	}
	if err := rows.Err(); err != nil || n != 100 {
		t.Errorf("read %d rows, %v", n, err)
	}
}

// TestLobReader is sijms/go-ora#681 and sijms/go-ora#559: a caller could
// read a LOB only whole. NewReader reads it in pieces, a CLOB as UTF-8 with
// pieces that split a surrogate pair, and a read after the rows close fails
// (D22).
func TestLobReader(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	// the LOBs are CACHE. A LOB of 11g is NOCACHE otherwise, and each of the
	// thousands of reads of pieces of 7 bytes went to a disk that took 140 ms
	// at times, which looked like a hang
	createTable(t, db, "xo_oracle_lob_reader", "c CLOB, b BLOB) LOB (c) STORE AS (CACHE) LOB (b) STORE AS (CACHE")
	text := strings.Repeat("a😀한", 5000)
	data := make([]byte, 300_000)
	for i := range data {
		data[i] = byte(i * 7)
	}
	clob, err := oracle.CreateClob(ctx, db, text, false)
	if err != nil {
		t.Fatal(err)
	}
	blob, err := oracle.CreateBlob(ctx, db, data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_lob_reader VALUES (:1, :2)", clob, blob); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []oracle.LobFetch{oracle.LobFetchStream, oracle.LobFetchInline} {
		rows, err := db.QueryContext(ctx, "SELECT c, b FROM xo_oracle_lob_reader", oracle.WithLobFetch(mode))
		if err != nil {
			t.Fatal(err)
		}
		if !rows.Next() {
			t.Fatalf("%s: no row, %v", mode, rows.Err())
		}
		var c oracle.Clob
		var b oracle.Blob
		if err := rows.Scan(&c, &b); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		// 7 bytes is 3 characters of UTF-16, so pieces split the pairs
		for _, size := range []int{7, 4096, oracle.DefaultPieceSize} {
			got, err := io.ReadAll(c.NewReaderSize(ctx, size))
			if err != nil || string(got) != text {
				t.Errorf("%s: CLOB in pieces of %d: %d bytes of %d, %v", mode, size, len(got), len(text), err)
			}
			got, err = io.ReadAll(b.NewReaderSize(ctx, size*10))
			if err != nil || !bytes.Equal(got, data) {
				t.Errorf("%s: BLOB in pieces of %d: %d bytes of %d, %v", mode, size*10, len(got), len(data), err)
			}
		}
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := c.NewReader(cancelled).Read(make([]byte, 10)); mode == oracle.LobFetchStream && !errors.Is(err, context.Canceled) {
			t.Errorf("%s: a cancelled read: %v", mode, err)
		}
		if err := rows.Close(); err != nil {
			t.Fatal(err)
		}
		_, err = b.NewReader(ctx).Read(make([]byte, 10))
		if mode == oracle.LobFetchStream && !errors.Is(err, oracle.ErrRowsClosed) {
			t.Errorf("%s: a read after Close: %v, want ErrRowsClosed", mode, err)
		}
		// a NULL scans as nil, where stream mode gave a NULL LOB to a
		// []byte as itself
		var nc sql.Null[string]
		var nb []byte
		err = db.QueryRowContext(ctx, "SELECT TO_CLOB(NULL), TO_BLOB(NULL) FROM dual", oracle.WithLobFetch(mode)).Scan(&nc, &nb)
		if err != nil || nc.Valid || nb != nil {
			t.Errorf("%s: NULL LOBs: got %v and %v, %v", mode, nc, nb, err)
		}
	}
	usable(t, db)
}

// TestLogonRunsNoQuery is sijms/go-ora#611: a logon ran a query of the NLS
// settings that nothing read, and a query of SYSTIMESTAMP that gave a DATE
// the zone of the server. It runs neither now.
func TestLogonRunsNoQuery(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	cfg, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	h := new(records)
	cfg.Logger = slog.New(h)
	c, err := oracle.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(c)
	defer db.Close()
	if err := db.PingContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.recs {
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "query" {
				t.Errorf("the logon ran %s", a.Value)
			}
			return true
		})
	}
}

// TestTNSAlias connects through an alias of tnsnames.ora, which
// sijms/go-ora#616 asks for and D20 decided.
func TestTNSAlias(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	cfg, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host == "" || cfg.Service == "" {
		t.Skip("ORACLE_DSN names no host and service")
	}
	protocol := "TCP"
	if cfg.SSLMode != "" && cfg.SSLMode != oracle.SSLDisable {
		protocol = "TCPS"
	}
	port := cfg.Port
	if port == 0 {
		port = oracle.DefaultPort
	}
	dir := t.TempDir()
	ora := fmt.Sprintf("# written by TestTNSAlias\nXO_TEST =\n  (DESCRIPTION =\n    (ADDRESS = (PROTOCOL = %s)(HOST = %s)(PORT = %d))\n    (CONNECT_DATA = (SERVICE_NAME = %s))\n  )\n", protocol, cfg.Host, port, cfg.Service)
	if err := os.WriteFile(filepath.Join(dir, "tnsnames.ora"), []byte(ora), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg.Host, cfg.Port, cfg.Service = "", 0, ""
	cfg.Alias, cfg.TNSAdmin = "xo_test", dir
	c, err := oracle.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(c)
	defer db.Close()
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT 1 FROM dual").Scan(&n); err != nil || n != 1 {
		t.Errorf("through the alias: got %d, %v", n, err)
	}
}

type xoNumbers struct {
	ID   int64     `udt:"ID"`
	Vals []float64 `udt:"VALS"`
}

// TestObjectCollection is sijms/go-ora#721: a VARRAY in an object went as
// its body alone, which the server read as a length that it never stopped
// allocating for, a NULL object read two bytes too many, and a NULL object
// in a batch was stored as the object of the row before. A VARRAY of any
// size, a NULL one, an empty one, and a NULL object each go and come back
// whole, one by one and in a batch.
func TestObjectCollection(t *testing.T) {
	db := openLive(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	drop := []string{"DROP TABLE xo_oracle_objects PURGE", "DROP TYPE xo_oracle_object FORCE", "DROP TYPE xo_oracle_numbers FORCE"}
	for _, s := range drop {
		_, _ = db.ExecContext(ctx, s)
	}
	for _, s := range []string{
		"CREATE TYPE xo_oracle_numbers AS VARRAY(2000) OF NUMBER",
		"CREATE TYPE xo_oracle_object AS OBJECT (id NUMBER, vals xo_oracle_numbers)",
		"CREATE TABLE xo_oracle_objects (k NUMBER, o xo_oracle_object) TABLESPACE USERS",
	} {
		if _, err := db.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	t.Cleanup(func() {
		for _, s := range drop {
			_, _ = db.Exec(s)
		}
	})
	if err := oracle.RegisterType(db, "NUMBER", "XO_ORACLE_NUMBERS", nil); err != nil {
		t.Fatal(err)
	}
	if err := oracle.RegisterType(db, "XO_ORACLE_OBJECT", "", xoNumbers{}); err != nil {
		t.Fatal(err)
	}
	big := make([]float64, 300)
	for i := range big {
		big[i] = float64(i) + 0.5
	}
	want := []*xoNumbers{
		{ID: 1, Vals: []float64{1, 2, 3}},
		{ID: 2, Vals: nil},
		nil,
		{ID: 4, Vals: []float64{}},
		{ID: 5, Vals: big},
	}
	for k, o := range want {
		if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_objects VALUES (:1, :2)", k, o); err != nil {
			t.Fatalf("row %d: %v", k, err)
		}
	}
	// the same rows again, as one batch, at k + 10
	keys := make([]int64, len(want))
	for k := range want {
		keys[k] = int64(k + 10)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_objects VALUES (:1, :2)", keys, want); err != nil {
		t.Fatalf("the batch: %v", err)
	}
	rows, err := db.QueryContext(ctx, "SELECT k, o FROM xo_oracle_objects ORDER BY k")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var k int
		var got any
		if err := rows.Scan(&k, &got); err != nil {
			t.Fatal(err)
		}
		n++
		k %= 10
		if want[k] == nil {
			if got != nil {
				t.Errorf("row %d: got %v, want NULL", k, got)
			}
			continue
		}
		if g, ok := got.(xoNumbers); !ok || g.ID != want[k].ID || !reflect.DeepEqual(g.Vals, want[k].Vals) {
			t.Errorf("row %d: got %#v, want %#v", k, got, *want[k])
		}
	}
	if err := rows.Err(); err != nil || n != 2*len(want) {
		t.Errorf("read %d rows, %v", n, err)
	}
}

// resetListener accepts each connection and resets it, as a gateway that
// accepts the dial to a port that nothing listens on does. It returns its
// port.
func resetListener(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			if tc, ok := c.(*net.TCPConn); ok {
				_ = tc.SetLinger(0)
			}
			_ = c.Close()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

// TestFailover is sijms/go-ora#619 and sijms/go-ora#707: a server whose dial
// succeeds and whose connection resets gave an error, where the next server
// was not tried. The next server takes the connection, named with server
// and in a descriptor of two addresses.
func TestFailover(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	live, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	if live.Host == "" || live.Service == "" || (live.SSLMode != "" && live.SSLMode != oracle.SSLDisable) {
		t.Skip("ORACLE_DSN names no host and service over plain TCP")
	}
	port := live.Port
	if port == 0 {
		port = oracle.DefaultPort
	}
	dead := resetListener(t)
	withServer := live
	withServer.Host, withServer.Port = "127.0.0.1", dead
	withServer.Servers = []string{net.JoinHostPort(live.Host, strconv.Itoa(port))}
	withDescriptor := live
	withDescriptor.Host, withDescriptor.Port, withDescriptor.Service = "", 0, ""
	withDescriptor.Descriptor = fmt.Sprintf("(DESCRIPTION=(FAILOVER=ON)(ADDRESS_LIST=(ADDRESS=(PROTOCOL=TCP)(HOST=127.0.0.1)(PORT=%d))(ADDRESS=(PROTOCOL=TCP)(HOST=%s)(PORT=%d)))(CONNECT_DATA=(SERVICE_NAME=%s)))", dead, live.Host, port, live.Service)
	for name, cfg := range map[string]oracle.Config{"server": withServer, "descriptor": withDescriptor} {
		c, err := oracle.NewConnector(cfg)
		if err != nil {
			t.Fatal(err)
		}
		db := sql.OpenDB(c)
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		var n int
		err = db.QueryRowContext(ctx, "SELECT 1 FROM dual").Scan(&n)
		cancel()
		db.Close()
		if err != nil || n != 1 {
			t.Errorf("%s: got %d, %v", name, n, err)
		}
	}
}

// TestClientInSession is sijms/go-ora#584: a caller names the terminal of
// the session, and the host and the user of the client reach v$session,
// where only the connect packet carried them.
func TestClientInSession(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	cfg, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Client = oracle.Client{Host: "go-host", User: "go-user", Terminal: "go-term"}
	c, err := oracle.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(c)
	defer db.Close()
	var machine, osuser, terminal string
	err = db.QueryRowContext(t.Context(), `SELECT machine, osuser, terminal FROM v$session
		WHERE sid = SYS_CONTEXT('USERENV', 'SID')`).Scan(&machine, &osuser, &terminal)
	if err != nil {
		t.Fatal(err)
	}
	if machine != "go-host" || osuser != "go-user" || terminal != "go-term" {
		t.Errorf("got the machine %q, the user %q and the terminal %q", machine, osuser, terminal)
	}
}

// TestBatchExecuteAgain is sijms/go-ora#787: a prepared batch of 65,536 rows
// failed with ORA-03106 when it ran again, because the count of its rows
// went in 2 bytes.
func TestBatchExecuteAgain(t *testing.T) {
	db := openLive(t)
	createTable(t, db, "xo_oracle_batch_again", "n NUMBER")
	ctx := t.Context()
	rows := make([]int64, 65536)
	for i := range rows {
		rows[i] = int64(i)
	}
	stmt, err := db.PrepareContext(ctx, "INSERT INTO xo_oracle_batch_again (n) VALUES (:1)")
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	for run := range 2 {
		if _, err := stmt.ExecContext(ctx, rows); err != nil {
			t.Fatalf("run %d: %v", run+1, err)
		}
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM xo_oracle_batch_again").Scan(&n); err != nil || n != 2*len(rows) {
		t.Errorf("got %d rows, %v, want %d", n, err, 2*len(rows))
	}
}

// TestNoDataFoundInPLSQL is sijms/go-ora#798: PL/SQL that raised ORA-01403
// returned no error, because ORA-01403 also ends the rows of a query.
func TestNoDataFoundInPLSQL(t *testing.T) {
	db := openLive(t)
	ctx := t.Context()
	for _, query := range []string{
		"BEGIN RAISE NO_DATA_FOUND; END;",
		"DECLARE n NUMBER; BEGIN SELECT 1 INTO n FROM dual WHERE 1 = 0; END;",
	} {
		_, err := db.ExecContext(ctx, query)
		var serr *oracle.ServerError
		if !errors.As(err, &serr) || serr.ErrCode != 1403 {
			t.Errorf("%s: got %v, want ORA-01403", query, err)
		}
	}
	var n int
	if err := db.QueryRowContext(ctx, "SELECT 1 FROM dual WHERE 1 = 0").Scan(&n); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("a query with no row: got %v, want sql.ErrNoRows", err)
	}
	createTable(t, db, "xo_oracle_no_data", "n NUMBER")
	if _, err := db.ExecContext(ctx, "UPDATE xo_oracle_no_data SET n = 1"); err != nil {
		t.Errorf("an update of no row: %v", err)
	}
	usable(t, db)
}

// TestFetchRowCount is sijms/go-ora#808: a fetch sent the count of its rows
// in 2 bytes. A query of a narrow row asks for 65,537 rows, which went as
// 256, so 1,000 rows took four fetches and not one.
func TestFetchRowCount(t *testing.T) {
	dsn := os.Getenv("ORACLE_DSN")
	if dsn == "" {
		t.Skip("ORACLE_DSN is empty")
	}
	cfg, err := oracle.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	h := new(records)
	cfg.Logger = slog.New(h)
	c, err := oracle.NewConnector(cfg)
	if err != nil {
		t.Fatal(err)
	}
	db := sql.OpenDB(c)
	t.Cleanup(func() { db.Close() })
	writes := func() int {
		h.mu.Lock()
		defer h.mu.Unlock()
		n := 0
		for _, r := range h.recs {
			if r.Message == "write packet" {
				n++
			}
		}
		return n
	}
	rows, err := db.QueryContext(t.Context(), "SELECT 1 FROM dual CONNECT BY LEVEL <= 1000")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	before, n := writes(), 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil || n != 1000 {
		t.Fatalf("got %d rows, %v", n, err)
	}
	// one fetch, and the close of the cursor
	if n := writes() - before; n > 2 {
		t.Errorf("1,000 rows took %d writes, want 2", n)
	}
}

// TestBreakBatchInLockWait is sijms/go-ora#793: a batch whose context ended
// while it waited for a lock never returned on 19c. The server sent a reset
// again after the reset of the client, and waited for its answer. A server
// that reads the break only after the wait, as 26ai does, runs the batch
// when the lock goes, 10 seconds on.
func TestBreakBatchInLockWait(t *testing.T) {
	db := openLive(t)
	db.SetMaxOpenConns(2)
	createTable(t, db, "xo_oracle_lock_wait", "id NUMBER PRIMARY KEY, v NUMBER")
	ctx := t.Context()
	if _, err := db.ExecContext(ctx, "INSERT INTO xo_oracle_lock_wait VALUES (1, 0)"); err != nil {
		t.Fatal(err)
	}
	holder, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Rollback()
	if _, err := holder.ExecContext(ctx, "UPDATE xo_oracle_lock_wait SET v = 1 WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	release := time.AfterFunc(10*time.Second, func() { _ = holder.Rollback() })
	defer release.Stop()
	bctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := db.ExecContext(bctx, "UPDATE xo_oracle_lock_wait SET v = :1 WHERE id = :2", []int64{2}, []int64{1})
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want no error or context.DeadlineExceeded", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the batch did not return 30 seconds after its context ended")
	}
	usable(t, db)
}

// TestUnregisteredObject is sijms/go-ora#810: a query of a column of an
// object or a VARRAY type that RegisterType did not register panicked.
func TestUnregisteredObject(t *testing.T) {
	db := openLive(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	drop := []string{"DROP TABLE xo_oracle_unreg PURGE", "DROP TYPE xo_oracle_unreg_addr FORCE", "DROP TYPE xo_oracle_unreg_tags FORCE"}
	for _, s := range drop {
		_, _ = db.ExecContext(ctx, s)
	}
	for _, s := range []string{
		"CREATE TYPE xo_oracle_unreg_addr AS OBJECT (street VARCHAR2(30), city VARCHAR2(30))",
		"CREATE TYPE xo_oracle_unreg_tags AS VARRAY(5) OF VARCHAR2(10)",
		"CREATE TABLE xo_oracle_unreg (id NUMBER, addr xo_oracle_unreg_addr, tags xo_oracle_unreg_tags) TABLESPACE USERS",
		"INSERT INTO xo_oracle_unreg VALUES (1, xo_oracle_unreg_addr('1 Main St', 'Springfield'), xo_oracle_unreg_tags('a', 'b'))",
	} {
		if _, err := db.ExecContext(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	t.Cleanup(func() {
		for _, s := range drop {
			_, _ = db.Exec(s)
		}
	})
	for _, col := range []string{"addr", "tags"} {
		var id int
		var v any
		err := db.QueryRowContext(ctx, "SELECT id, "+col+" FROM xo_oracle_unreg").Scan(&id, &v)
		if err == nil || !strings.Contains(err.Error(), "no parameter coder registered") {
			t.Errorf("%s: got %v, want the error of a type that is not registered", col, err)
		}
		usable(t, db)
	}
}

# Progress

This file records where the work stands, so that a session that ends can
resume. Update it when a piece of work starts or ends. Work that is known and
not done goes in [`BACKLOG.md`](BACKLOG.md), and a decision goes in
[`PLAN.md`](PLAN.md).

## Where the work stands

2026-10-31. The repository holds the `v3` code of `sijms/go-ora` at its root,
on the `main` branch, with the module path `github.com/xo/oracle` (`cb68b12`).
[`DESIGN.md`](DESIGN.md) holds the design of the rewrite, and D8 to D16 in
[`PLAN.md`](PLAN.md) record it (`d9fa927`).

Step 1 of the design is done (`7bc994c`). `go.mod` requires Go 1.27.1, `go
fix` ran over both modules, and every package vets and passes its unit tests
with no server.

Step 2 is done (`5e1e3a8`). `internal/tnstest` records the TNS packets of a
connection and plays them back over a `net.Pipe`. `exchange_test.go` holds
five scenarios, recorded under `testdata/exchanges/` against 11g, 18c, 19c,
21c, 23ai and 26ai. `TestExchanges` plays all 30 back with no server.

Step 3 is done (`eb5e173`). Every package that a caller does not use moved
under `internal/`, and the 30 exchanges passed after the move.

Step 4 is done (`c825f8d`). The package is `oracle`, with `ParseDSN`,
`Config`, `Driver`, `Connector` and the sentinel errors, and no package
variable.

Step 4b is done (`cbc4d30`). The TTC code is in `internal/ttc`, and the root
package exports 31 names.

Step 5 is done (`3982ceb`). `context.AfterFunc` breaks a call when its context
ends, and a transaction keeps no context, which fixed sijms/go-ora#767.

Step 6 is done (`c95385a`). A `NUMBER` is an `int64` or an `*apd.Decimal` by
its column type, the intervals decode right, and `DataSet` implements
`RowsColumnScanner`.

The maintainers asked on 2026-10-31 to use `sql.Null[T]` and drop the driver's
own nullable types. That is done and staged. `NullTimeStampTZ` is gone,
`TimeStampTZ` binds as `TIMESTAMP WITH TIME ZONE` for the first time, and the
per-type cases of the `sql.NullX` types are gone. On the way, an OUT string of
size 10 did not hold 'abc', which also made the logon NLS query fail on 11g.
That is fixed, which was sijms/go-ora#703. The tests pass on 11g and 26ai, and
`TestIssues`, now `integration`, on 26ai gives the same 42 passes and 3
failures.

The `sql.Null` work is done (`ff69666`). The cleanup of step 11 is done in
`d993e1c` and `2ca0f62`, and its last part is staged: no method starts with
`Get`, and each interface that stays has more than one implementation or
breaks an import cycle. The tests pass, and `integration` on 26ai gives the
same 42 passes and 3 failures.

Step 11 is done (`ba43353`), and step 7, JSON on `encoding/json/v2`, is done
(`83f010d`).

Step 8 is done and staged. The charsets are a compressed blob of 2.0 MB in
`internal/charset`, equal to the old tables byte for byte, and a program that
imports the driver is 12.5 MB, 9.2 MB stripped, where it was 22.6 MB and 19.3
MB. The integration tests on 26ai give the same 42 passes and 3 failures.

Step 8 is done (`073dd07`).

Step 9 is in progress. Its first part is done (`bf54b03`). It fixes
sijms/go-ora#776, #703 for NCHAR, #699 for every basic kind and #762, finds
that #671 does not break the connection here, and `upstream_test.go` holds
each against a live server. `TestIssue543`, now `TestLongIndexExpression`,
makes its own index.

The second part of step 9 is done (`399f398`). It fixes #698, a batch that
failed and hung on 11g, #695, #624 and #692, whose cookies are now per
`Connector`.

The third part of step 9 is done (`cda6693`). It fixes #769, sends the trace
to `Config.Logger` (D14), and sweeps the dead code and the documents.

The fourth part of step 9 is done (`9d4ea66`). `ColumnTypeDatabaseTypeName`
gives the names of the data dictionary, a `time.Time` with a fraction of a
second binds as a `TIMESTAMP`, and `Config.NTS` replaces `SetNTSAuth`.

The fifth part of step 9 is done (`91a5448`, pushed). It reads XMLType, which
fixes #771, binds long text safely on 11g, and records D8 to D21. CI found the
same fault of long text on 18c, and the sixth part covers every release before
19c.

The sixth part of step 9 is done (`a06284d`, pushed). It replaces a missing
character with '?' (#773), reads `DBMS_OUTPUT` (D19), and covers 18c.

The seventh part of step 9 is done (`42b556e`, pushed). It encodes
collections in objects (#721), reads `tnsnames.ora` (D20), and adds
`skip_nls` (#611).

The eighth part of step 9 is done (`c8a1f39`, pushed). A NULL object of a
batch is NULL (#721), and a failed handshake tries the next address (#619,
#707).

The ninth part of step 9 is done (`3ef13ad`, pushed). It builds the options
of one statement of dbimp D109.

The tenth part of step 9 is done (`284844c`, pushed). A fetch of rows with
LOB values holds the values of about 4 MiB (#664), and AES takes a zero IV
on a server before 12c (#729).

The eleventh part of step 9 is done (`63282cc`, pushed). `Clob`, `Blob` and
`BFile` have `NewReader(ctx)`, which reads a LOB in pieces of 1 MiB (#681 and
#559, D22). `ScanColumn` gives the locator to an `oracle.Clob` or an
`oracle.Blob`, and loads the value for any other destination. A read after the
rows close fails with `ErrRowsClosed`. With this, D21 is done.

The twelfth part of step 9 is done (`dfba5e0`, pushed). A refused logon on 23ai
and later gives ORA-01017, where the driver read the reply to the protocol
negotiation twice and gave "message code error". `Query` of a statement that is
not a query gives no rows, where `Next` failed with ORA-01002. A `DATE` is in
UTC (#672), and the zone of the database reads right when it is a region
(#655). The logon runs no query, so `skip_nls` is gone (#611), and the
exchanges of 11g, 18c, 21c, 23ai and 26ai are recorded again. The maintainers
decided that no test runs on 19c (D23), so its exchanges are deleted. #683 is
not a fault: a lower case user name logs on quoted.

The thirteenth part of step 9 is done (`c037ddd`, pushed). In a PL/SQL block a
string or a `[]byte` binds as a `VARCHAR2` or a `RAW` up to 32,767 bytes on
every release, and as a temporary LOB past that (D24), where the driver bound
a `LONG` over 4,000 bytes on 11g and 32,767 on the rest, and PL/SQL refused it
with ORA-01483. `UPSTREAM.md` records #635, #688, #680 and #697, which did not
reproduce.

The fourteenth part of step 9 is done (`2db0d89`, pushed). The integration
tests that step 1 deleted are written again on the new API, in
`collections_test.go`, `lobs_test.go`, `objects_test.go` and
`named_types_test.go`. `gorm_test.go` and `issue_363_test.go` test `gorm` and
`xorm`, and do not come back. The tests found five faults, which are fixed:

- An object with a CLOB or a BLOB attribute panicked on a read.
- An OUT collection of CLOBs or BLOBs gave the locators of its elements.
- A named type of a basic kind, `time.Time` or `[]byte` inside an object or a
  collection failed to bind, and `RegisterType` refused a named `[]byte`.
- A PL/SQL IN OUT string longer than 32,767 bytes failed. It binds as a
  CLOB now, under D24.
- With `lob_fetch=stream`, a NULL CLOB or BLOB scanned into a string or a
  `[]byte` failed, which the eleventh part brought in.

`Object` names a type at a bind (D25).

The fifteenth part of step 9 is done (`922cd35`, pushed). A CLOB or a BLOB
attribute of an object reads into a `string` or a `[]byte` field, in an OUT
value, a collection, a row and an object inside another, and an object with
one binds, where the server refused it with ORA-03101. A nil `*oracle.Clob` or
`*oracle.Blob` binds as NULL, where it panicked.

The sixteenth part of step 9 is done (`922cd35`, pushed). It finishes the open
issues of go-ora (D27) and starts the tests of python-oracledb (D28):

- A prepared query whose column changed type under it failed in 14 of 18
  cases. It reads the type that the cursor fetched, and parses again on
  ORA-00932 (`TestTypeChanges`).
- A RETURNING that ran again with other binds failed with ORA-03146, which
  was sijms/go-ora#697. An OUT of RETURNING too small for its value got a cut
  value, an UPDATE of no row failed, and `RETURNING(id)INTO` was not found
  (`TestRebind`, `TestReturning`).
- An address of a descriptor with a key other than HOST, PORT and PROTOCOL
  was dropped, and `tnsnames.ora` took no Easy Connect entry, kept the first
  of two entries, and read text that is no entry as an alias.
- A logon that the server closed returns an error that says so, which was
  sijms/go-ora#700. `Client.Terminal` names the terminal of the session
  (sijms/go-ora#584).
- `DRIVERS.md` compares the features of the Oracle drivers, and D26 records
  that two-phase commit and sessionless transactions are not built.

The seventeenth part of step 9 is done (`a59a07c`, pushed). It writes more of
the tests of python-oracledb (D28), and they found these faults, which are
fixed:

- A batch went on past a row that failed, and stored the rows after it,
  because the driver asked for the errors of a batch.
- A batch kept the type of a row for the next, so a decimal after an `int`
  went as text labeled NUMBER, and the server stored NULL. A mix of types
  that cannot share one is an error.
- A decimal bound as text, which the server read with the decimal point of
  the session. It binds as a NUMBER now.
- A NUMBER with an exponent in its text, such as `9.9E+125`, bound as another
  number. A value past the range of NUMBER, an infinity and a NaN bound with
  no error, and 1e-130 read as 0.
- An NCLOB of stream mode read in pieces skipped half of each piece.

The eighteenth part of step 9 is done (`efa15cf`, pushed). 19c is tested
again, and its exchanges are recorded again (D29), since dbmeta starts it in
30 seconds. Both suites pass on it. The object tests of python-oracledb found
these faults, which are fixed:

- An object with an attribute of `CHAR`, `NCHAR`, `INTEGER`, `REAL`,
  `BINARY_FLOAT`, `TIMESTAMP WITH TZ`, an interval or `BOOLEAN` did not
  register, and one of `TIMESTAMP WITH LOCAL TZ` neither.
- A `BINARY_FLOAT` attribute stored another number, and a `TIMESTAMP WITH
  LOCAL TIME ZONE` attribute failed with ORA-00910.
- A collection of a registered collection changed the coder of the inner
  one, so a bind of the inner collection hung.
- An `XMLType` attribute did not read, and an object that is an OUT sent the
  zero value of its destination.

The nineteenth part of step 9 is done (`efc65fa`). The ORA-00600 [kkxcmp0]
of a package did not come back in 60 runs on 18c and 19c, and each test now
compiles a package of its own name, where two pairs of tests replaced one
package. The tests of LONG, ROWID, procedures, NCLOB with RETURNING and
negative intervals of python-oracledb are written again, and found that a
logical UROWID read as text that the server refused, and a NULL ROWID read as
a ROWID of zeros. Both are fixed.

The twentieth part of step 9 is done (`f773a10`). The tests of the bounds of
dates, BOOLEAN columns and the field names of JSON of python-oracledb are
written again, and found three faults, which are fixed:

- A NULL bool bound with no type, which PL/SQL refused with ORA-06550.
- OSON of version 3, which holds a name past 255 bytes, read as corrupt, and
  the driver hashed, sorted and cut the names of what it wrote.
- A JSON column past 32 KiB came back cut, with no error, when the LOBs came
  inline.

The twenty-first part of step 9 is done (`6cbdf35`). The maintainers decided
the Go types of a VECTOR (D30), and the driver reads and writes `[]int8`,
`[]byte` of `BINARY` and `SparseVector`. The tests of VECTOR, JSON and NCHAR of
python-oracledb are written again, and found these faults, which are fixed:

- `INT8` read as unsigned, and a `BINARY` vector read wrong.
- A zero `BINARY_FLOAT` or `BINARY_DOUBLE` encoded as NaN, and a second read
  of one was wrong.
- A batch of JSON or VECTOR wrote every row with the locator of the last, so
  a longer row failed with ORA-51803, and a NULL last row hung the connection.
- A NULL VECTOR or JSON of stream mode did not scan.
- OSON read no date, timestamp, interval, RAW or VECTOR, read an interval as
  a NUMBER, and refused a document that is a scalar.
- Two objects with the same names in an array of OSON made the server fail
  with ORA-40596.
- An OUT JSON read as empty.

The maintainers decided that the type `NVarChar` binds as NVARCHAR2 (D31), and
the cases that bind PL/SQL arrays of NVARCHAR2 are written with it.

The twenty-second part of step 9 is done (`2ab0f95`). The test files of
python-oracledb outside `data_types` are sorted in the BACKLOG, and the first
of them, the names of binds of `cursor/test_2400_sql_parser.py`, is written
again. A new parser, `parseSQL`, follows that of python-oracledb, and fixed
these faults:

- A bind by name failed when the text held a colon in a q-string, the colon
  of a JSON constant, a quoted name or a name with a letter outside ASCII.
- A `CALL` with an OUT failed with ORA-03146, and the server then closed the
  connection.
- A `CALL` with a name that appears twice failed with ORA-01008, and with an
  OUT it read the OUT into the wrong bind.

The errors of `misc/test_1100_error.py` are written again too. A killed session
marked its connection bad, but the driver sent the next statement on it all the
same, and the server answered ORA-01012. The driver now returns
`driver.ErrBadConn` for a bad connection, and marks it bad on each code that
python-oracledb reads as a closed connection. The maintainers decided that a
unit that does not compile is an error (D32): the statement returns ORA-24344,
which `ErrCompilation` matches, where go-ora returned nothing. A warning of the
server goes to the `Logger`, where go-ora wrote it to `os.Stderr`.

The full suites pass on every release. ORA-00600 [kkxcmp0] came back once,
in `TestClientCharsetWithStringArray` on 19c, and did not come back in 15
runs of the test and two runs of the suite.

The twenty-third part of step 9 is done (`d6edb15`). The cases of
`cursor/test_2700_features_12_1.py` are written again: PL/SQL arrays of NUMBER,
DATE and VARCHAR2, IN, IN OUT and OUT, implicit results, and records and
index-by tables of a package. The maintainers decided that `RegisterType` takes
the types of a package as `PKG.TYPE`, and that a map binds and reads an
index-by table with its keys (D33). These faults are fixed:

- The bind of an object sent the version of its type as 0. A type of SQL
  takes it, and a type of a package failed with ORA-00600 [kocpnsh014].
- A `[]bool` bound to PL/SQL as a host array, and the server failed with an
  internal error, ORA-00600 on 18c. The driver now refuses it.

The twenty-fourth part of step 9 is done (`b1aa9c0`). The cases of
`cursor/test_1800_other.py` that test this driver are written again, and
found these faults, which are fixed:

- A prepared statement whose run failed sent its text again with no
  pointer, and its second run failed with ORA-03120.
- A prepared query with a LOB of the inline mode ran each time after the
  first as a fetch with no execute, and failed with ORA-01002 once a bind
  changed type.
- An argument matched a bind name in quotes in any case.

The twenty-fifth part of step 9 is done (`898b212`). The types of
`cursor/test_2000_var.py` go through a PL/SQL variable of each type, OUT and
IN OUT, with a NULL of each, and the PL/SQL `BOOLEAN` cases of
`test_2400_boolean.py`, which round twenty left out, are written. They found
these faults, which are fixed:

- A `bool` bound as a `NUMBER` in PL/SQL before 23ai, which a `BOOLEAN`
  refused with PLS-00382. A `BOOLEAN` IN and OUT in one block of 18c never
  answered, and a NULL `BOOLEAN` read as false or bound as a value.
- A `time.Time` OUT bound as a `DATE` and lost the fraction of a
  `TIMESTAMP`.
- A NULL `RAW`, `LONG RAW` or `BLOB` read as a valid empty `[]byte`.
- An OUT string of PL/SQL held 8,191 characters on AL32UTF8, where the size
  was 32,767.

The twenty-sixth part of step 9 is done (`441787d`), and it finishes the tests
of python-oracledb (D28). The maintainers asked for the rest in one part. The
cases of `connection/test_1000_basic.py`, `aq/`,
`ext/test_ext_2100_bfile_type.py` and `misc/test_1600_defaults.py` that test
this driver are written, and the other files test the API of Python or what
this driver does not do. They found these faults, which are fixed:

- A connection that closed with a transaction open committed it.
- `aq` had no test. A `*sql.Conn` did not make a queue. A dequeue of an
  empty queue returned ORA-25228, and of an array broke the connection. A
  buffered message never dequeued, and an array returned empty messages and
  gave every message the ID of one.
- A `BFILE` of a row never opened, `Exists` failed on a file that is not
  open, and `CreateBFile` wrote its names in AL16UTF16.

The batch errors and the count of each row of `test_2700_features_12_1.py`
waited for the maintainers, and item 4 below built them.

The maintainers asked, from the usql session, for the method
`AuthenticationRefused() bool` of usql W66. A `*ServerError` and an `Error`
have it, true for ORA-01017 and ORA-01005 and for `ErrAuthentication`.
ORA-28041 no longer matches `ErrAuthentication`, since the driver raises it for
logon data that it cannot read, and DESIGN no longer says that ORA-28000
matches, which the code never did. usql waits for a release of this module. At
its request, `Error` of a `*ServerError` returns the message of the server
alone, with no line of the position, which `ErrPos` still returns.
`TestSessionPars` of go-ora checked its error the wrong way round, and passed
only while `Error` added that line. It checks the message now. `TestLobReader`
hung on 11g, at `898b212` too.

The maintainers asked for items 1 to 7 of the BACKLOG in one chain, with a
commit for each and no push until they confirm. They chose the forms of D34 and
D35 and the tag v0.1.0 at the start.

1. `TestLobReader` did not hang. Each read of a NOCACHE LOB of 11g went to a
   disk that took 140 ms at times, and pieces of 7 bytes made thousands of
   them. The test stores its LOBs as CACHE. The search found two faults of
   the break, which are fixed: a close of the rows from another goroutine
   wrote in the middle of a LOB call, and the answer of a break that came
   after its call ended went to the next call.
2. `SELECT CAST(:1 AS JSON)` fails inside 21c for python-oracledb too, so it
   is a fault of 21c, which DESIGN records. The root package and
   `integration` pass on 21c.
3. `RegisterType` takes a record of `TABLE%ROWTYPE`, whose type OID comes
   from `DBMS_PICKLER` and whose attributes are the columns of the table.
4. `WithBatchErrors` and `WithRowCounts` give the batch errors and the count
   of each row of a batch of DML (D34). A batch that fails is a break, and
   its reply after the reset is now read as a statement, which keeps the
   counts.
5. A RETURNING of more than one row fills an OUT of a slice (D35).
6. The TTC code is reshaped. The root package holds `conn`, `stmt`, `rows`
   and `tx`, which implement the interfaces of `database/sql` and pass each
   call to `ttc.Conn`, `ttc.Stmt`, `ttc.Rows` and `ttc.Tx`, the names that
   replace `Connection`, `DataSet` and `Transaction` of go-ora. The Oracle
   type IDs are of the type `types.TypeID`. The keys of NTS stay in the
   BACKLOG, for when a caller needs them.
7. The maintainers chose v0.1.0 as the first tag (D36). A local tag was made,
   and the maintainers had it deleted before any push. It is made when they
   say, and `dburl` and `usql` are told then.

The triage was read again on 2026-11-02. sijms/go-ora#781 did not
reproduce, sijms/go-ora#779 and #780 are not needed, and the last fault of
sijms/go-ora#778 is fixed: a failed commit or rollback makes the connection
bad.

Step 9 is done, and D27 records the end of the upstream issues. The fixes
that have no test are in `BACKLOG.md`.

The maintainers asked on 2026-11-02 for a sweep of the documents and of what
the rewrite left behind. The documents now agree with the code and with each
other. The 24 files of go-ora that were named for an upstream issue are in
files by area, and each test names its issue in its doc comment. `module_test`,
a second module that nothing ran, failed on the mapping of a `NUMBER` that
go-ora had. Its tests check the new mapping now, in
`integration/number_test.go`, and the module is gone. The code that was
commented out, most of it copied from decompiled C#, is gone, and so is
`integration/clob.json`, which no test read.

The suites passed on `oracle-nne-26ai`, `oracle-adb-19c` and `oracle-adb-26ai`
in both LOB modes, and CI passed on `c3ce25b`. The maintainers then had v0.1.0
tagged on that commit and released on GitHub (D36). The `dburl` and `usql`
sessions were told, and usql can drop its `IsPasswordErr` hook.

The CI run after the tag failed on 26ai in `TestLobReadDeadline`. A break
that the server answered before the write of the break returned stayed
pending, so the next call waited 10 seconds and the connection went bad. The
session now marks the break pending before it sends it. The 18c job of the
same run failed in `dbrun`, before any test, with ORA-04021 while the
database started.

CI passed on every release with the fix (`9d845bb`), and the maintainers had it
tagged v0.1.1 and released on GitHub the same day. The `dburl` and `usql`
sessions were told to take v0.1.1.

dbmeta found that a CLOB with an IS JSON check failed in the inline LOB mode on
19c (`7fd780a`). The maintainers then decided D37, and a `uuid.UUID` binds as a
`RAW(16)` (`7a48c4c`). CI passed on both, and the maintainers had `7a48c4c`
tagged v0.2.0 and released on GitHub on 2026-11-04. The `dbmeta` and `usql`
sessions were told.

usql asked for the length of a `RAW`, so that it can show a `RAW(16)` as a
UUID. `ColumnTypeLength` now gives it, and the length of a LOB (`6e9d3a9`). The
maintainers then asked which interfaces of `database/sql` the driver lacks. It
lacked only the decimal methods `Decompose` and `Compose`, which it now takes
(`4354e03`). CI passed, and the suite passed on 26ai and 11g in every LOB mode.
The maintainers had `4354e03` tagged v0.3.0 and released on GitHub on
2026-11-04. The `usql` session was told.

usql added `\errverbose`, which finds the method `ErrVerbose` on an error with
`errors.As`. A `*ServerError` now has it, and writes the error as SQL*Plus does
(`5b5b1a3`). CI passed, and the suite passed on 26ai and 11g. The maintainers
had `5b5b1a3` tagged v0.4.0 and released on GitHub on 2026-11-08. The `usql`
session was told.

The maintainers then asked that `\errverbose` look the same on every database,
as psql writes it. `ErrVerbose` now writes the form of psql, with `LINE`, `^`,
`DETAIL`, `HINT` and `CONTEXT` (`04d615c`). CI passed, and the suite passed on
26ai and 11g. The maintainers had `04d615c` tagged v0.4.1 and released on
GitHub on 2026-11-08. The `usql` session was told.

The nightly CI failed on oracle-26ai from 2026-11-29, after dbmeta moved it
from 23.26.3 to 23.26.4. 23.26.4 sends the scale of a `VECTOR` column as a
number with a length byte, and the driver read it as one byte, so a query of a
`VECTOR` failed. The driver now reads it as it reads the scale of a `NUMBER`
(`454f8be`). CI passed, and the suite passed on 26ai and 23ai with each LOB
mode. The maintainers had `454f8be` tagged v0.4.2 and released on GitHub on
2026-12-02.

The maintainers then asked which faults that sijms/go-ora reported since
November apply here. Six did. A batch stopped in a lock wait now returns on 19c
(sijms/go-ora#793). PL/SQL that raises `NO_DATA_FOUND` returns ORA-01403
(sijms/go-ora#798). A batch of 65,536 rows runs again, and a fetch asks for the
rows it means (sijms/go-ora#787 and sijms/go-ora#808). A character outside the
BMP is one replacement (sijms/go-ora#786). A LONG bind in PL/SQL goes in its
place (`da03e35`). A lint of usql then found errors that the driver dropped,
and each is checked now (`fef31f6`). CI passed, and the suite passed on 26ai
with each LOB mode, 19c and 11g. The maintainers had `fef31f6` tagged v0.4.3
and released on GitHub on 2026-12-09.

The maintainers then deleted the two files of dead code that the lint of usql
found, `internal/types/urowid_test.go` and `internal/codec/oson/date_field.go`
(`23151cc`). CI passed. The maintainers had `23151cc` tagged v0.4.4 and
released on GitHub on 2026-12-09.

On 2026-12-14 the maintainers asked for a new read of the issues of
sijms/go-ora. sijms/go-ora#810 and sijms/go-ora#811 did not reproduce, and
`TestUnregisteredObject` holds #810. Upstream merged 21 pull requests on
2026-12-12, and `docs/UPSTREAM.md` now lists the faults that this driver fixed
and that upstream still has (`fcc95bd`). The maintainers then asked to clear
the backlog. `TestNegotiate` holds sijms/go-ora#757 and sijms/go-ora#765, and
`TestLongPassword` holds sijms/go-ora#774 (`7214ee5`). The backlog keeps
sijms/go-ora#692 and the keys of NTS. The dbimp session asked for a package
comment, a table of interfaces and a statement about transactions, for its
site, which `95c6ef6` adds as `docs/INTERFACES.md`. CI passed after one rerun
of 18c, whose setup failed with ORA-65048. The maintainers had `95c6ef6` tagged
v0.4.5 and released on GitHub on 2026-12-16.

On 2026-12-18 the maintainers asked that CI not fail when GitHub has no macOS
runner free, or when a database does not start. GitHub cancels a macOS job that
no runner takes, and `continue-on-error` does not apply to it, so the unit job
on macOS moved to `macos.yml` (`02f3803`). On a push, on the nightly run and on
a run by hand, a database that does not start now writes a warning and skips
its tests, and a pull request still fails (`9f2802e`, D38). The read of
sijms/go-ora of the same day found no new issue, and neither sijms/go-ora#814
nor sijms/go-ora#815 names a fault of this driver. The maintainers had
`9f2802e` tagged v0.4.6 and released on GitHub on 2026-12-18.

On 2026-12-25 the maintainers asked for the triage of sijms/go-ora#816 to
sijms/go-ora#822, and for documents that name no maintainer. Every document now
says "the maintainers". This code already had the fix for sijms/go-ora#816.
sijms/go-ora#818 to sijms/go-ora#821 name faults that it had, and each is fixed
here in its own code. A malformed TNS packet or wallet returns an error, where
it panicked or asked for 4 GiB. A timeout inside the header of a packet no
longer loses the packet. `Raw` and `Blob` copy the bytes that they scan. A
wallet password of 31 characters or more now opens an `ewallet.p12` that uses
PBE-SHA1-3DES. `docs/UPSTREAM.md` holds the verdict on each. The suite passed
on 26ai and 11g.

CI passed on `036ff30` on every release, and the maintainers had it tagged
v0.4.7 on 2026-12-25. `.github/workflows/release.yml` publishes the release of
each later tag (D39).

The macOS workflow failed on `036ff30`, because GitHub had no runner for it, so
v0.4.7 was tagged with no test on macOS. `macos.yml` now starts by hand only,
and the unit job on Linux vets and builds the code for macOS (D40).

The unit tests of v0.4.7 then passed on macOS 15.8.3 on x86_64, with the race
detector too. No test ran on Apple silicon, for which Linux vets and builds the
code. CI passed on `fcfe8d7`, which holds the same Go code. The maintainers had
it tagged v0.4.8 on 2026-12-25, and the Release workflow published it on
GitHub, in its first run. Its notes hold the fixes of v0.4.7, which has no
release of its own on GitHub.

# Upstream

This document records the open issues and pull requests of
[`sijms/go-ora`](https://github.com/sijms/go-ora) and what this project does
about each. Nothing from an upstream pull request comes in without the
maintainers' agreement (D5). A fix can be written here from the issue instead.

The list was read on 2026-10-31: 58 open issues and 12 open pull requests. It
was read again on 2026-11-02, for one new issue and three new pull requests,
which the sections below hold. Gemini 3.1 Pro gave a verdict on each item.
DeepSeek V4 Pro timed out three times and gave none. Each verdict below was
then checked against the code at `62f8a42`, and a check overrides the model
where the two differ. "Checked" means a person or an agent read the code. It
does not mean the fault was reproduced against a database.

The list was read again on 2026-12-09, for 14 new issues and 14 new pull
requests, from sijms/go-ora#782 to sijms/go-ora#809. No model gave a
verdict. Each issue was checked against the code at `8a4aaf3`, and each one
that names a fault of the `v3` code was tried through `dbrun` on 26ai and
19c, and on 11g where it can be.

The list was read again on 2026-12-14, for 2 new issues and 2 new pull
requests, from sijms/go-ora#810 to sijms/go-ora#813. On 2026-12-12 upstream
merged 21 pull requests into its `master` branch, at `04d1308`, and closed 13
issues. Upstream made no release after v3.0.1, of 2026-07-24, so no release of
go-ora holds those fixes.

The list was read again on 2026-12-18. Upstream has no new issue, and
sijms/go-ora#811 is still the last one. It has 2 new pull requests,
sijms/go-ora#814 and sijms/go-ora#815, and neither names a fault that this
code has. On 2026-12-17 upstream merged sijms/go-ora#734 into `master`, at
`832a8a6`, and made no release.

The list was read again on 2026-12-25, for 1 new issue and 6 new pull
requests, from sijms/go-ora#816 to sijms/go-ora#822. This code already had the
fix for the issue. Four of the pull requests name faults that this code had,
and each fault is fixed here in its own code, with a test that failed before
the fix.

## Fixed here and not upstream

This section is the ledger of the faults that this driver fixed and that
go-ora still has, as its `master` branch was on 2026-12-25. A fault that this
project found with no upstream issue is not in it. When upstream fixes one of
these in `v3`, move its issue to the last list.

These are open upstream, and `master` holds no fix for them:
sijms/go-ora#655, #672 with #568 and #687, #692, #695, #697, #698, #699,
#700 with #706, #702, #703, #762, #776 and #784. sijms/go-ora#796, open, does
#784.

These are closed upstream, but the pull request that closed each one changed
the `v2` code only, and the `v3` code of `master` still has the fault:

| Issue | What `master` shows in `v3` |
| --- | --- |
| sijms/go-ora#787 | `Stmt.write` writes the row count of an execute again in 2 bytes. sijms/go-ora#788 changed `v2/command.go` only |
| sijms/go-ora#808 | The fetch writes the cursor and the row count in 2 bytes. sijms/go-ora#809 changed `v2` only |
| sijms/go-ora#771 | sijms/go-ora#770 decodes XMLType by its flag bits in `v2` only |
| sijms/go-ora#816 | `BasicRead` still reads a value for a `NUMBER` of length 0. sijms/go-ora#817 changed `v2/parameter.go` only |

These have no issue. An open pull request names each one, and its fix for `v3`
is not in `master`: sijms/go-ora#818, #819, #820 and #821.

These are fixed both here and on `master`, in `v3`, but in no release:
sijms/go-ora#757, #765, #767, #769, #785, #786, #793 and #798.

## Already fixed in this code

These were open upstream when the list was read, but the `v3` code this
project starts from already holds the fix, or this project fixed it before
the issue came. The exchanges
of 11g and every logon test cover #759 and #764, and #686 names code that is
gone. `TestLongPassword` holds #774.

| Issue | Fault | What the code shows |
| --- | --- | --- |
| sijms/go-ora#759 | panic on connect to 11g, reading bytes 41 to 45 of a 32 byte ACCEPT packet | `internal/tns/accept_packet.go` reads them only when the packet is 45 bytes or longer. Checked |
| sijms/go-ora#774 | ORA-01017 for a password longer than 30 characters | `data_type_nego.go` sends 234 as the logon types byte, which holds `O9LOGON_LONG_PASSWORD`. The fault is in `v2` only. `TestLongPassword` logs on with 66 characters on 26ai. 19c and 11g take no password over 30 characters |
| sijms/go-ora#686 | `isEqualLoc` is always true | Step 9 deleted `isEqualLoc`, since a `DATE` no longer takes the zone of the server and nothing compares zones. Checked |
| sijms/go-ora#764 | v3.0.1 cannot log in, fixed by commit `1f57ed4` | `1f57ed4` is in this history. Checked |
| sijms/go-ora#784 | `ColumnTypeDatabaseTypeName` is always "" | Step 9 names each type. On 26ai an `INTERVAL YEAR TO MONTH` gives `INTERVAL YEAR TO MONTH`, and a `NUMBER` gives `NUMBER`. sijms/go-ora#796 does this upstream |
| sijms/go-ora#785 | An `INTERVAL` reads as a `time.Time` | An `INTERVAL YEAR TO MONTH` reads as `IntervalYM` and an `INTERVAL DAY TO SECOND` as a `time.Duration`, with the sign, on 26ai. sijms/go-ora#797 does this upstream |
| sijms/go-ora#789 | `NewStmt` runs a regular expression for `RETURNING ... INTO` on each statement | This driver finds `RETURNING` with its own scanner of words, in `parse.go`, and has no regular expression for it. Checked |
| sijms/go-ora#791 | A `NUMBER` from 1E-130 to below 1E-128 reads as 0 | `isZero` takes only the single byte 0x80 as zero. `TestEncodeDecimal` decodes `80 02` as 1E-130, and `TestNumberBounds` reads 1E-130 from the server |
| sijms/go-ora#810 | A query of an object or a VARRAY column that `RegisterType` did not register panics, in `v2.9.0` | This driver returns `no parameter coder registered for name` and the name of the type, and the connection stays usable. `TestUnregisteredObject` holds it, on 19c and 26ai in each LOB mode. The issue also asks for a value that names the type, so that a generic tool can read the rest of the row. This driver does not give one |
| sijms/go-ora#811 | A NULL `XMLTYPE` fails with `invalid size for GetInt64`, in `v2.9.0` | `TestXMLType` reads a NULL XMLType as NULL, on 19c and 26ai in each LOB mode |
| sijms/go-ora#816 | A `NUMBER` column of length 0, as `TO_NUMBER(NULL)` gives, puts the columns after it out of step, in `v2.9.0` and `v3` | The fix of sijms/go-ora#776 reads no bytes for it. `TestUntypedNullRow` holds the queries of the issue, on 11g and 26ai |

## Faults to fix

Ordered by priority. P0 loses data or crashes, P1 gives a wrong answer or
blocks a connection, P2 is a fault with a workaround.

| Issue | Priority | Fault | Fix | Status |
| --- | --- | --- | --- | --- |
| sijms/go-ora#767 | P0 | A cancelled transaction can commit. `Rollback` runs under the cancelled context, and `breakConn` is read without the lock | Roll back under `context.WithoutCancel`, and read `breakConn` under the lock | Fixed in step 5. `TestCancelledTransactionDoesNotCommit` fails before and passes after, on 11g, 21c and 26ai |
| sijms/go-ora#776 | P1 | `SELECT NULL a FROM dual` returns no row and no error. sijms/go-ora#755 is the same family in `v2` | Do not end the row loop on a row whose columns are all zero length | Fixed in step 9. A NULL of no type has a zero `MaxLen`, and `BasicRead` read it as a column that sends nothing. It reads the length now, and `Next` fetches when the execute brought no row. `TestUntypedNullRow` holds it, on 26ai |
| sijms/go-ora#769 | P1 | A CLOB over about 8K UTF-16 units with characters outside the BMP reads back as U+FFFD with `LOB FETCH=INLINE` | Fetch inline CLOB text as AL16UTF16. sijms/go-ora#768 does this | Fixed in step 9, as the issue says and without the pull request. An inline CLOB is defined in the national charset when that is AL16UTF16. It reproduced on 11g as well, with the same 4 U+FFFD, and 26ai read it right. `TestClobOutsideBMP` holds it, on 11g and 26ai. A write had the same fault on 11g, which no issue names: a string of over 4000 bytes bound into a CLOB stored U+FFFD for a character that a piece split. Before 19c such a string binds as a temporary CLOB, since 18c has the fault too, and `TestStrings` and `TestLongColumn` hold it |
| sijms/go-ora#765 | P1 | After a RAC SCAN redirect, TLS checks the certificate against the redirect address | Keep the host of the connect string as `ServerName`. sijms/go-ora#766 does this | Fixed in step 4. The configuration names the host of the DSN, and `negotiate` keeps it. `TestNegotiate` holds it, with the address of a redirect, since no release of `dbrun` redirects |
| sijms/go-ora#757 | P1 | `negotiate` writes `ServerName` into the caller's `*tls.Config` on every dial | Clone the configuration before writing to it. Fix with sijms/go-ora#765 | Fixed in step 4. `negotiate` clones the configuration. `TestNegotiate` holds it |
| sijms/go-ora#771 | P1 | XMLType is NULL on Autonomous Database, whose flag word is 0x8014, and a value over about 254 bytes hangs | Test the flag bits, not equality. sijms/go-ora#770 does this in `v2` | Fixed in step 9. The `v3` code read no XMLType column at all, and gave "no parameter coder registered for name XMLTYPE". `xmlParameter` reads the image of an XMLType and tests each bit of its flag word, as python-oracledb does, so the 0x8014 of Autonomous Database reads as text. 11g sends the locator of a CLOB, which is loaded after the fetch. `TestParseXMLImage` holds the images that the issue captured, and `TestXMLType` passes on 11g, 18c, 21c, 23ai, 26ai, `oracle-adb-19c` and `oracle-adb-26ai` |
| sijms/go-ora#692 | P1 | Two databases with different `NLS_CHARACTERSET` in one process garble text | Keep the charset per connection | Fixed in step 9. The converters were per connection already, and the fast login cookie, which names the charsets, was kept for the whole process under the UUID of the server and its service name, so two databases named XE could share one. Each `Connector` keeps its own cookies now. `TestCookiesPerRegistry` holds it. No test with two charsets, since every image of `dbrun` is AL32UTF8 |
| sijms/go-ora#702 | P1 | The context deadline is not kept in `PrepareContext` and `ExecContext` | Set a deadline on the network connection | Fixed in step 5, unless the reporter saw another cause. The deadline breaks a query and an exec in about one second, on 11g, 21c and 26ai |
| sijms/go-ora#703 | P1 | `INSERT ... RETURNING` into a string through `sql.Out` with no size breaks the connection | Give a default size, or return an error that does not break the connection | Fixed. An OUT string gets a buffer of its size in characters. `TestNullOutArguments` holds it, and the logon NLS query of 11g no longer fails. In step 9 an NCHAR OUT with no size gets the longest string, and its byte length counts the bytes of a character, so `RETURNING` no longer cuts the value. `TestReturningStringWithNoSize` holds it, on 26ai |
| sijms/go-ora#762 | P2 | `DataSet.Close` on a nil `*DataSet` panics | Return early on a nil receiver | Fixed in step 9. `TestNilRowsClose` holds it |
| sijms/go-ora#624 | P2 | Panic, slice bounds out of range in `Session.GetInt64` | Check the length before slicing | Fixed in the `v3` code, which rejects a size over 8. Step 9 adds `TestReadInt64Size`, and `ReadString` returns an error where it sliced past the end |
| sijms/go-ora#695 | P2 | Index out of range in a batch insert | Check that every parameter array has the batch length | Fixed in step 9. An empty array panicked at `Index(0)`, and a shorter array cut the batch short. Both are errors now. `TestBatchLengths` holds it, on 11g and 26ai |
| sijms/go-ora#699 | P2 | A named type such as `type S string` gives `unsupported go type` | Fall back to `reflect.Kind`. sijms/go-ora#747 does this | Fixed in step 9. `CheckNamedValue` returns `driver.ErrSkip` for a named type of a basic kind that the driver does not know, so `database/sql` converts it by its kind. `time.Duration` still binds as an interval. `TestNamedTypes` holds it, on 26ai, without sijms/go-ora#747 |
| sijms/go-ora#671 | P2 | `RefCursor.Query` on a cursor the procedure never opened breaks the connection | Return an error before the round trip | Not reproduced. The execute returns ORA-01001, and the connection stays usable. `TestUnopenedRefCursor` holds it, on 26ai |
| sijms/go-ora#698 | P2 | A `MERGE` that violates a key returns a timeout and not ORA-00001 | Needs a trace | Fixed in step 9. On 11g, which is before TTC 7, the driver read the errors of an array DML as three empty fields, so a batch that failed waited for bytes that never came. 26ai returned ORA-00001 already. `TestSummaryArrayDMLError` holds the 11g reply, and `TestBatchError` holds it on 11g and 26ai |
| sijms/go-ora#655 | P1 | A `TIMESTAMP WITH LOCAL TIME ZONE` is wrong when `DBTIMEZONE` is a region, and the zone `+00:00` is not `time.UTC` | Read the zone of the database right | Fixed in step 9. The negotiation of data types sends a region in the form of a `TIMESTAMP WITH TIME ZONE`, and the driver read it as an offset of 121 hours, so a value of a database in `Europe/London` read five days off. An offset of zero is `time.UTC` now. The issue also asks for the value in the zone of the session. The driver gives the same instant in the zone of the database, as DESIGN says, since it learns the zone of the session only by a query. `TestDBTimeZone` holds the images, and `TestLocalTimeZone` holds the values on 11g with `+00:00`, `-05:00` and `Europe/London` |
| sijms/go-ora#672 | P2 | A `DATE` reads in a fixed offset, so a date in winter gets the offset of summer | Read a `DATE` in UTC, as DESIGN says | Fixed in step 9. The driver gave a `DATE` and a `TIMESTAMP` the offset of `SYSTIMESTAMP`, which a query at each logon read. They are in UTC now, the wall clock of the value, and the query is gone. sijms/go-ora#687 asks for the zone of the server, which a fixed offset cannot give, and is the same fault. sijms/go-ora#568 compares a `DATE` with a bind, which works, since a bind sends its wall clock. `TestLocalTimeZone` holds all three |
| sijms/go-ora#697 | P1 | A statement run again fails with ORA-03146, invalid buffer length for a TTC field | Send the bind option of DML RETURNING every time | Fixed in step 9. A `RETURNING` statement that ran again with an argument changed from a value to NULL, or from NULL to a value, sent its binds again without the option that the server needs for the binds of RETURNING, and 18c and 26ai refused it with ORA-03146, and 11g closed the connection. python-oracledb sends that option for each execute of PL/SQL and of RETURNING. `TestRebind` in `integration` holds it, the case 1022 of python-oracledb, on 11g, 18c and 26ai |
| sijms/go-ora#729 | P2 | A server that requires native network encryption or checksums refuses the client with ORA-12269 | Implement the negotiation | Fixed in step 9 (D21). The refusal did not reproduce: on `oracle-nne-26ai`, whose server requires AES256 and SHA256, the driver negotiates both, with the client at any level. With `encryption=required` on 11g, the driver panicked: it gave AES the IV of 20 bytes that a server before the new version sends, which the 12.1 report in the issue also points at. AES takes an IV of zeros there, as in `v2`. `TestNetworkEncryption` requires both services from the client and finds both in `V$SESSION_CONNECT_INFO`, on 11g, 18c, 26ai and `oracle-nne-26ai` |
| sijms/go-ora#793 | P1 | A batch whose context ends while it waits for a lock never returns | Answer each reset of the server | Fixed after v0.4.2. It reproduced on 19c: the server answered the break with a reset, and sent a second reset after the reset of the client. The driver did not answer the second one, and both sides waited. For an error, the server sends a break and then echoes the reset of the client, and that echo needs no answer. `processMarker` tells the two apart by the first marker. `TestProcessMarker` holds the three orders of markers with no server, and `TestBreakBatchInLockWait` holds the batch, on 11g, 19c and 26ai. 26ai does not read an in-band break during the wait, so the batch runs when the lock goes |
| sijms/go-ora#798 | P1 | PL/SQL that raises `NO_DATA_FOUND` returns no error | Return ORA-01403 for a statement that is not a query | Fixed after v0.4.2. ORA-01403 ends the rows of a query, so the driver did not count it as an error for any statement. A statement that is not a `SELECT` returns it now. `TestNoDataFoundInPLSQL` holds `RAISE NO_DATA_FOUND` and a `SELECT INTO` of no row, on 11g, 19c and 26ai. The fix showed a fault that no issue names. The driver wrote the value of a LONG bind after the other values, which SQL needs and PL/SQL does not. So in PL/SQL the server read each bind after a LONG from the wrong place. `TestLongBatch` in `integration` hid it, because the `SELECT INTO` found no row and the error was dropped. PL/SQL takes each value in its order now, and `TestLongOutBindInPLSQL` holds it |
| sijms/go-ora#787 | P1 | A prepared batch of 65,536 rows fails with ORA-03106 when it runs again | Write the cursor, the row count and the flags of an execute in 4 bytes | Fixed after v0.4.2. The driver wrote each in 2 bytes, and a write cuts a number to its size, so 65,536 rows went as 256. python-oracledb writes each in 4 bytes. `TestBatchExecuteAgain` holds it, on 11g, 19c and 26ai |
| sijms/go-ora#808 | P2 | A fetch asks for fewer rows than the driver meant | Write the cursor and the row count of a fetch in 4 bytes | Fixed after v0.4.2. A query of a narrow row asks for 65,537 rows, which went as 256 in 2 bytes. 1,000 rows took four fetches and the close of the cursor, and take one fetch and the close now. `TestFetchRowCount` holds it, on 11g, 19c and 26ai |
| sijms/go-ora#786 | P2 | A character outside the BMP that a charset lacks becomes two replacements | Encode by code point, not by UTF-16 unit | Fixed after v0.4.2, in the text of the pull request and without its code. sijms/go-ora#773 already gave each charset its own replacement, as the pull request also does. `TestEncodeReplacement` holds an emoji in WE8ISO8859P1 and JA16EUC |

## Faults that need a reproduction first

The maintainers asked on 2026-11-01 to finish the open issues (D27). Step 9
tried each one that this section listed:

- sijms/go-ora#700 and sijms/go-ora#706 (EOF under load) reproduced. With 150
  connections on 26ai Free, over its limit of sessions, the server closed
  some connections in the middle of the logon, and the driver returned a bare
  EOF. Each other failure was ORA-12516 or ORA-00018. With 50 connections on
  26ai and 40 on 11g, inserts and calls that return a CLOB, 245,000 of them,
  all passed. The error now says that the server closed the connection during
  the logon, and wraps `io.EOF`. `TestConnectClosedDuringLogon` holds it.
- sijms/go-ora#724 and sijms/go-ora#673 (a malformed packet from the queries
  of an exporter) did not reproduce. Eleven queries of `v$session`,
  `v$sysstat`, `v$sysmetric`, `v$waitclassmetric`, `v$resource_limit`,
  `gv$sql` and others ran 20 times each through prepared statements on 11g,
  18c, 26ai and `oracle-adb-19c`. Both reports came with go-ora v2.9.0, before
  sijms/go-ora#776, a row of untyped NULLs, which step 9 fixed.
- sijms/go-ora#615 (wrong rows with `FETCH NEXT :n ROWS ONLY`) did not
  reproduce. A prepared query with three binds and a bound `FETCH NEXT` gave
  the right rows 300 times on 18c, 26ai and `oracle-adb-19c`.

Step 9 reproduced
sijms/go-ora#683, #687, #672, #655 and #568, which the table above and the
section below hold. It did not reproduce sijms/go-ora#704: in the root
container of 18c and 26ai, `SELECT * FROM CONTAINERS(DUAL)` returns a row for
the root and one for the PDB, as `system` and as `sys`.

sijms/go-ora#781, opened on 2026-11-01, did not reproduce. A SELECT of an
object that holds an object and two VARRAYs of NUMBER, registered as the
issue registers `MDSYS.SDO_GEOMETRY`, reads both rows on 11g and 26ai. The
`dbrun` image of 26ai has no Oracle Spatial, so the test used types of the
same shape. The issue fails in `v3` at the check of the state of the
connection, before a packet goes out, and this driver checks the
connection with `IsValid` and keeps its registry for each `Connector`.

Two issues of 2026-12 did not reproduce. sijms/go-ora#805 is a view column
that the server describes as a `NUMBER` with a length of 0, which v2.9.0
read as no row or as TTC code 17. Twelve views of that shape and six
expressions read right on 19c and 26ai. Step 9 fixed sijms/go-ora#776, which
reads a column of zero length the same way. sijms/go-ora#807 is a batch whose
string over 32,767 bytes comes before a shorter one. It read back right on 19c
and 26ai. sijms/go-ora#795 is an EOF at the logon to 19c, with a trace and no
other detail. Every logon test passes on 19c, and step 9 rewrote the
negotiation (D21).

Step 9 did not reproduce three more. sijms/go-ora#635: a descriptor with
spaces around each `=` connects. sijms/go-ora#688: a user of a PDB that logs
on to the root gets ORA-01017, and an unknown service gets ORA-12514, on 18c,
and neither gets ORA-12564. sijms/go-ora#680 is the cipher
`TLS_RSA_WITH_AES_256_CBC_SHA`, which Go leaves out of its default list since
Go 1.22, because it has no forward secrecy. A caller that needs it names it in
the `CipherSuites` of `Config.TLS`.

sijms/go-ora#697 reports a malformed packet, ORA-03146, for statements run
again, and for a BLOB over 50 KB in a `MERGE`. The packet reproduced, and the
table above holds it. The BLOB in a `MERGE` did not. A `[]byte` longer than
the longest `RAW` binds as a `LONG RAW`, and a string longer than the longest
`VARCHAR2` as a `LONG`, and the server refuses either in a `SELECT` of a
`MERGE` with ORA-01461, on 11g, 18c and 26ai. `CreateBlob` and `CreateClob`
bind a temporary LOB, which works there at any size, and D24 keeps it so. In
PL/SQL the same values failed with ORA-01483, which D24 fixed.

## Features

sijms/go-ora#777 (Transparent Application Continuity), sijms/go-ora#707 and
sijms/go-ora#619 (failover), sijms/go-ora#681, sijms/go-ora#559 and
sijms/go-ora#664 (streaming LOBs and rows), sijms/go-ora#666 (scrollable
cursors), sijms/go-ora#611 (skip the NLS query at connect), sijms/go-ora#584
(`v$session.terminal`), sijms/go-ora#560 (`/ as sysdba`), sijms/go-ora#530 (OCI
IAM tokens), sijms/go-ora#640 (pool settings), sijms/go-ora#618 (TimesTen) and
sijms/go-ora#403 (ASM). Step 9 built #611 as the key `skip_nls`, and then
deleted the query, and the key with it, so a logon runs no query.
`TestLogonRunsNoQuery` holds it. It made a handshake that fails after the dial
try the next address, as a gateway or a VPN that accepts the dial and resets
the connection needs (#619), which also serves the failover of a descriptor of
many addresses (#707), and `TestFailover` holds both. #530 asked for the logon
with an OCI IAM token, which the `v3` code had already as `auth=token` with
`token` and `token_key`, and which no `dbrun` release can test. Rows were read
one fetch at a time already, so a query of 400,000 plain rows held under 1 MiB
(#664). Rows with LOB values did not: a fetch counted a LOB as its locator, or
as 2 bytes when it came inline as a LONG, and so asked for up to 65,537 rows
and held every value at once. 300 rows of 1 MB CLOBs held 300 MB. A fetch with
LOB values inside it is sized by the size of the values now, and a LOB fetched
as a locator is loaded one row at a time, in `Next`. The same rows hold 5 MB
inline and 7 MB streamed, and `TestLobRows` holds it. `Clob`, `Blob` and
`BFile` have `NewReader(ctx)`, which reads one LOB in pieces of 1 MiB (#681 and
#559, D22). A read after the rows close fails with `ErrRowsClosed`, where
`Clob.Read` raced with the next user of the connection. `TestLobReader` holds
it, on 11g, 18c and 26ai. The maintainers decided to take #611, #530, #681,
#559, #664, #707 and #619 (D21).

D27 settles the rest. #584 is built: `Client.Terminal` names the terminal of
the session, and `Client.Host` and `Client.User` reach `v$session` as the
machine and the user, where only the connect packet carried them.
`TestClientInSession` holds it. #560 needs the bequeath protocol of a local
Oracle Client, which a driver over the network cannot speak. #640 asks for
settings that `database/sql` has, `SetMaxOpenConns`, `SetConnMaxLifetime`
and a context for the wait, except a minimum of open connections, which
`database/sql` has not. #618 is TimesTen, which speaks a protocol of its own.
#403 is a logon to ASM, which `privilege=sysasm` makes and which no `dbrun`
release can test. #666 (scrollable cursors) and #777 (Transparent Application
Continuity) are not built now, and `DRIVERS.md` holds what each other driver
offers for them.

sijms/go-ora#649 asks for smaller charset tables, which step 8 built.
sijms/go-ora#653 (VECTOR) and sijms/go-ora#365 (Advanced Queuing) are in the
`v3` code already, as `types.Vector` and the `aq` package.

## Not a fault in this code

sijms/go-ora#690 is about the `v2` `go.mod`. This module requires only
`github.com/cockroachdb/apd/v3` (D16).
sijms/go-ora#609 expects `rows.Err` to return `sql.ErrNoRows`, which
`database/sql` returns only from `Row.Scan`. sijms/go-ora#602 is Oracle 8i,
which is older than any release this project tests. sijms/go-ora#685 and
sijms/go-ora#682 are questions. sijms/go-ora#683 is a user with a lower case
name: the server reads a name in upper case unless it is quoted, as in SQL,
and the quoted name logs on. `TestLogonRefused` holds it, with a user named
`"go_logon"`.
sijms/go-ora#782 is about the upstream tests, which do not compile.
sijms/go-ora#802 and sijms/go-ora#803 are faults of the `v2` code.

## Pull requests

None is applied as it is. The maintainers decided to take sijms/go-ora#734,
#721, #770 and #773, each written again for this code (D18). The table gives
the verdict on each of the rest, and none comes in without the maintainers
(D5).

| Pull request | What it does | Verdict |
| --- | --- | --- |
| sijms/go-ora#768 | Fetches inline CLOB text as AL16UTF16, for sijms/go-ora#769 | Not applied. Step 9 fixed sijms/go-ora#769 the way the issue says, in its own code |
| sijms/go-ora#766 | Checks the certificate against the original host, for sijms/go-ora#765 | Not needed. Step 4 fixed sijms/go-ora#765 and sijms/go-ora#757 in its own code |
| sijms/go-ora#747 | Accepts named types through `reflect.Kind`, for sijms/go-ora#699 | Not needed. Step 9 fixed sijms/go-ora#699 through `driver.ErrSkip` |
| sijms/go-ora#734 | Stops `putString` writing UTF-16BE into an AL32UTF8 CLOB, for sijms/go-ora#733 | Not applied, though D18 took it. Upstream merged it into `master` on 2026-12-17. sijms/go-ora#733 does not reproduce: text outside ASCII written through the LOB API reads back whole on 11g, 26ai and `oracle-adb-19c`, because a locator of variable width wants UTF-16, which this code writes. The pull request writes AL32UTF8 there. `TestClobCharset` holds the case |
| sijms/go-ora#721 | Encodes a NULL or large VARRAY and a NULL object, as in `SDO_GEOMETRY` | Written again in step 9 (D18). In `v3` a VARRAY in an object went as its body alone, of any size, and the server read it as a length that it never stopped allocating for, so an insert hung and its session held its lock until the server restarted. Each collection in an object is an image of its own now, with its header and its length in the form of python-oracledb, a NULL one is 0xFF, a nil slice is NULL, and a NULL object reads no bytes it was not sent. A NULL object is the envelope with no image, where an image of 0xFD made a batch store the object of the row before. `TestObjectCollection` holds it on 11g, 26ai and `oracle-adb-26ai`, one by one and in a batch |
| sijms/go-ora#775 | Sends 234 as the logon types byte | Skip. `v2` only, and `v3` already sends 234 |
| sijms/go-ora#770 | Decodes XMLType by its flag bits | Written again in step 9 (D18), as `xmlParameter`, with its own tests |
| sijms/go-ora#773 | Writes a valid replacement for JA16EUC | Written again in step 9 (D18), for every charset: each of the 236 tables names U+FFFD as its replacement, and go-ora wrote its low byte, 0xFD, which is ý in WE8ISO8859P1. A character that a charset lacks is the '?' of that charset, 0x3F in JA16EUC as Oracle writes it, and 0x6F in EBCDIC. `TestEncodeReplacement` holds it |
| sijms/go-ora#760 and sijms/go-ora#761 | Rewrite the column metadata, 1,934 and 2,570 lines | Skip for now. Too large to take before the tests run. Step 9 gives the names of the column types without them |
| sijms/go-ora#616 | Reads `tnsnames.ora` with its own parser, 1,470 lines | Not applied. Step 9 reads `tnsnames.ora` with a parser of its own, through the keys `alias` and `tns_admin` (D20). `TestTNSAlias` connects through an alias |
| sijms/go-ora#743 | Changes the CI of three modules | Skip. The workflow here is new (D7) |
| sijms/go-ora#778 | Fixes four faults of a transaction, for sijms/go-ora#767 | Not applied. Step 5 fixed the race on the flag of the break, and a late break, the commit at `Close` and the last fault are fixed in the code of this driver: a `Commit` or a `Rollback` that fails makes the connection bad, so that the next statement does not commit what is open. `TestFailedCommit` holds that one |
| sijms/go-ora#779 and sijms/go-ora#780 | Add `NewConnectorWithConfig`, a configuration for each connector | Not needed. `NewConnector(cfg)` takes a `Config` for each connector, and `RegisterConnConfig` is gone |
| sijms/go-ora#788 | Writes the row count of an execute in 4 bytes, for sijms/go-ora#787 | Not applied. The fix is written here from the issue |
| sijms/go-ora#794 | Answers the second reset of the server, for sijms/go-ora#793 | Not applied. The fix is written here from the issue |
| sijms/go-ora#806 | Returns ORA-01403 from PL/SQL, for sijms/go-ora#798 | Not applied. The fix is written here from the issue |
| sijms/go-ora#809 | Writes the row count of a fetch in 4 bytes, for sijms/go-ora#808 | Not applied. The fix is written here from the issue |
| sijms/go-ora#786 | Writes the replacement of each charset, by code point | Not applied. sijms/go-ora#773 gave each charset its replacement, and the count by code point is written here |
| sijms/go-ora#790 | Drops the regular expression of `NewStmt`, for sijms/go-ora#789 | Not needed. This driver has no such regular expression |
| sijms/go-ora#792 and sijms/go-ora#799 | Read a `NUMBER` below 1E-128, for sijms/go-ora#791 | Not needed. The `v3` code reads it right |
| sijms/go-ora#796 and sijms/go-ora#797 | Name the column types and read an `INTERVAL`, for sijms/go-ora#784 and sijms/go-ora#785 | Not needed. Step 9 did both |
| sijms/go-ora#783 | Makes the upstream tests compile, for sijms/go-ora#782 | Skip. The tests here are its own |
| sijms/go-ora#800 | Drops a copy in `GetClr`, and bounds the readers that slice a value | Skip for now. It changes how each value is read, and needs a benchmark of this code first |
| sijms/go-ora#801 | Stops `Session.read` allocating in `v2`, for sijms/go-ora#803 | Skip. `v2` only |
| sijms/go-ora#804 | Adds `BFile.ReadBytesFromPosIntoContext`, which reads into the buffer of the caller | Skip for now. `NewReader` reads a BFILE in pieces already (D22) |
| sijms/go-ora#812 | Returns an error for an object type with no metadata, for sijms/go-ora#810 | Skip. `v2` only, and this driver returns an error already |
| sijms/go-ora#813 | Reads a buffered byte with no allocation, in `v2` | Skip. `v2` only. A benchmark of this code comes first, as for sijms/go-ora#800 |
| sijms/go-ora#814 | Keeps the name `CLOB` for an inline CLOB that sijms/go-ora#768 defines in the national charset, and checks for a nil `tcpNego` there | Not needed. The fix for sijms/go-ora#769 here also defines an inline CLOB in AL16UTF16, but `databaseTypeName` names the type when the column is described, before the define changes its charset form. The define reads `nStrConv`, which it checks for nil. `TestColumnType` reads a `CLOB` as `CLOB` with `LOB FETCH=INLINE`, the default, on every release in CI |
| sijms/go-ora#815 | Makes `go build ./...` pass in the root module of go-ora, and prints the server of a wallet error as `addr:port` | Not needed. The build fixes are for the modules and examples of go-ora. `internal/config/connect_config.go` already prints the address and port of the server |
| sijms/go-ora#817 | Reads no value for a `NUMBER` of length 0, for sijms/go-ora#816 | Not needed. `v2` only, and `BasicRead` does so already |
| sijms/go-ora#818 | Returns an error when the query text of `WrapRefCursor` runs with arguments that are not rows | Not applied. The fault, a panic, is fixed here in its own code. `TestWrapResultsetArgs` holds it |
| sijms/go-ora#819 | Bounds the lengths that a wallet names, its size and the rounds of its key derivation | Not applied. A wallet that is cut short or names a wrong length panicked, and it returns an error now. `TestTruncatedWallet`, `TestWalletCredentialsMalformed` and `TestDecryptMalformed` hold it. The limits on the size of the file and on the rounds are not taken, because the wallet is a file of the caller. A password of 31 characters or more did not open an `ewallet.p12` that uses PBE-SHA1-3DES. The pull request fixes 31 characters alone, and this code takes any length. `TestWalletPassword` holds it, with files that OpenSSL wrote |
| sijms/go-ora#820 | Bounds the lengths in a TNS packet and the number of resends, and unlocks each mutex with `defer` | Not applied. A wrong length made the driver panic or ask for 4 GiB, a data unit of 64 bytes or less made a write loop, and a timeout inside the header of a packet lost the packet. Each is fixed here in its own code, and so is the limit of 5 resends in a row. `internal/tns/packet_bounds_test.go` holds them. The change to `defer` fixes no fault |
| sijms/go-ora#821 | Copies the bytes that `Raw` and `Blob` scan | Not applied. `Scan` kept the bytes of the caller, and it copies them now. `TestScanCopiesBytes` holds it |
| sijms/go-ora#822 | Closes a test function, so that the tests of the `v2` converters compile | Skip. `v2` only |

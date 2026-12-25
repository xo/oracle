# Plan

`oracle` is the `xo` fork of the `v3` code of `sijms/go-ora`. This file holds
the plan, the decisions, and the open questions.

Each decision has a status. An amendment must be visible from both sides: if
D9 amends D4, then D4 says so too. A decision is never edited to change its
conclusion.

| Decision | Status |
| --- | --- |
| [D1](#d1-oracle-is-a-fork-of-the-v3-code-of-sijmsgo-ora) | Decided |
| [D2](#d2-main-holds-the-v3-code-at-the-root-with-no-old-tags) | Decided |
| [D3](#d3-oracle-is-set-up-for-coding-agents-as-every-xo-repository-is) | Decided |
| [D4](#d4-the-module-path-is-githubcomxooracle) | Decided, the package name settled by D8 |
| [D5](#d5-no-upstream-pull-request-is-merged-without-asking-the-maintainers) | Decided |
| [D6](#d6-oracle-is-tested-against-databases-started-by-dbrun) | Decided |
| [D7](#d7-ci-tests-three-operating-systems-and-every-oracle-release-dbmeta-knows) | Decided, amended by D17 and D38 |
| [D8](#d8-the-driver-follows-the-design-of-the-dbimp-drivers) | Decided |
| [D9](#d9-a-connector-holds-everything-that-belongs-to-one-database) | Decided |
| [D10](#d10-a-context-ends-a-round-trip-through-deadlines-and-contextafterfunc) | Decided |
| [D11](#d11-the-dsn-is-an-oracle-url-with-lower-case-keys) | Decided |
| [D12](#d12-the-protocol-code-moves-to-internal) | Decided |
| [D13](#d13-the-module-requires-go-1271) | Decided. Amends the `go 1.24` line of `go.mod` |
| [D14](#d14-the-driver-logs-only-to-a-logger-that-the-caller-passes) | Decided |
| [D15](#d15-unit-tests-play-back-recorded-tns-exchanges) | Decided |
| [D16](#d16-a-decimal-is-an-apddecimal) | Decided. Amends hard rule 2 of AGENTS.md |
| [D17](#d17-ci-leaves-out-19c) | Decided. Amends D7, amended by D23 |
| [D18](#d18-four-upstream-pull-requests-are-written-again-here) | Decided |
| [D19](#d19-the-driver-reads-dbms_output) | Decided |
| [D20](#d20-the-driver-reads-tnsnamesora-with-a-parser-of-its-own) | Decided |
| [D21](#d21-four-upstream-features-are-taken) | Decided |
| [D22](#d22-a-lob-is-read-in-pieces-until-its-rows-close) | Decided |
| [D23](#d23-no-test-runs-on-19c) | Decided. Amends D17, amended by D29 |
| [D24](#d24-a-long-value-binds-as-a-temporary-lob-in-plsql-only) | Decided |
| [D25](#d25-a-collection-of-a-basic-type-binds-through-a-named-type-or-object) | Decided |
| [D26](#d26-no-two-phase-commit-and-no-sessionless-transactions) | Decided |
| [D27](#d27-the-open-upstream-issues-are-finished) | Decided |
| [D28](#d28-the-tests-of-python-oracledb-are-written-again) | Decided |
| [D29](#d29-19c-is-tested-again) | Decided. Amends D23 |
| [D30](#d30-the-go-types-of-a-vector) | Decided |
| [D31](#d31-an-nvarchar-binds-as-nvarchar2) | Decided |
| [D32](#d32-a-unit-that-does-not-compile-is-an-error) | Decided |
| [D33](#d33-registertype-takes-the-types-of-a-package) | Decided |
| [D34](#d34-batch-errors-and-the-count-of-each-row-are-options) | Decided |
| [D35](#d35-a-returning-of-rows-fills-an-out-of-a-slice) | Decided |
| [D36](#d36-the-first-tag-is-v010) | Decided |
| [D37](#d37-a-uuid-binds-as-a-raw16-and-a-raw16-scans-as-bytes) | Decided |
| [D38](#d38-macos-and-a-server-that-does-not-start-do-not-fail-ci) | Decided. Amends D7, amended by D40 |
| [D39](#d39-a-workflow-publishes-the-release-of-a-tag) | Decided |
| [D40](#d40-the-macos-workflow-starts-by-hand) | Decided. Amends D38 |

## Purpose

`usql`, `dbtpl` and `dbmeta` reach Oracle through a pure Go driver. The
upstream driver has open faults and pull requests that the upstream project has
not taken. This project keeps a driver that `xo` can fix.

## D1. oracle is a fork of the v3 code of sijms/go-ora

Status: Decided.

The maintainers decided on 2026-10-31 to fork `sijms/go-ora`, because the
upstream project declined to make the fixes that `xo` needs. The fork starts
from the `v3` code at upstream commit `62f8a42`.

## D2. main holds the v3 code at the root, with no old tags

Status: Decided.

The `main` branch holds the contents of the old `v3` directory at the root. The
`v1` and `v2` code, the examples, the old workflows and the funding file are
deleted. The 186 upstream tags are not imported, because they name a code line
that this project does not carry. The history of the upstream commits stays in
the branch. Every file has mode 0644.

## D3. oracle is set up for coding agents as every xo repository is

Status: Decided.

The repository follows D110 of `dbmeta`: `AGENTS.md`, a one line `CLAUDE.md`,
`CONTRIBUTING.md`, `skills-lock.json`, the `simple-english` and `go-pedantry`
skills committed as copies, `.gitattributes`, `.gitignore`, and `docs/` with
`PLAN.md` and `BACKLOG.md`. A small library keeps its decisions in this file
(D111 of `dbmeta`). `TestSkillsAreCopies` and `TestClaudeImportsAgents` hold
the setup.

## D4. The module path is github.com/xo/oracle

Status: Decided.

The maintainers decided on 2026-10-31 that the project lives at
`https://github.com/xo/oracle`. The module path changed from
`github.com/sijms/go-ora/v3` to `github.com/xo/oracle`, and every import
followed. The package name did not change then. D8 settles it as `oracle`.

## D5. No upstream pull request is merged without asking the maintainers

Status: Decided.

The open pull requests of `sijms/go-ora` are triaged in `docs/UPSTREAM.md`.
Nothing from one is applied here until the maintainers say so. A fix can be
written here from the issue instead.

## D6. oracle is tested against databases started by dbrun

Status: Decided.

The maintainers decided on 2026-10-31 that this driver is tested against the
Oracle releases that `dbrun` starts. `dbrun` is the tool of `dbmeta`, and it is
the only thing that starts a database in the `xo` projects (D68 of `dbmeta`).
It names every release as `<product>-<release>`, shares the machine between
sessions, and prints the connection URL. This project builds no container list
of its own. When `dbrun` has no release that a fix needs, such as 11g or 18c,
the release is added to `dbmeta` and not here.

## D7. CI tests three operating systems and every Oracle release dbmeta knows

Status: Decided. Amended by D17 and D38.

The maintainers decided on 2026-10-31 to discard the upstream workflow and
write a new one. The unit job runs on `ubuntu-latest`, `macos-latest` and
`windows-latest`. The oracle job runs the integration tests against every
release that `dbrun list` names for Oracle, on every tier: 11g, 18c, 19c, 21c,
23ai and 26ai on the day of writing. The workflow reads the list from `dbrun`
and names no release itself. Oracle runs only in a Linux container, and only
the ubuntu runner has Docker for one, so macOS and Windows run the unit job and
not the oracle job. The 18c and 19c releases are verified in `dbmeta` and not
in its CI, because 19c is built from an installer that Oracle does not publish
as a free image (see `container/oracle.go` in `dbmeta`). Those two jobs can
fail until `dbmeta` makes them startable on a runner. D17 amends this: CI
leaves out 19c. D38 amends it too: macOS runs in a workflow of its own.

## D8. The driver follows the design of the dbimp drivers

Status: Decided. The maintainers accepted it on 2026-10-31, as built.

The maintainers asked on 2026-10-31 that the driver be redesigned in the way of
the `xo/dbimp` drivers, with the context flow and the idioms of Go 1.27.
[DESIGN.md](DESIGN.md) holds the design. It keeps the contract of dbimp D8, the
conventions of dbimp D6 and dbimp D25, and the file layout of `cassandra`. D9
to D16 hold its parts. The maintainers accepted the design and its parts on
2026-10-31, as built.

The maintainers decided on 2026-10-31 that the package is `oracle`, the name
that it registers with `database/sql` and the scheme of its DSN.

## D9. A Connector holds everything that belongs to one database

Status: Decided. The maintainers accepted it on 2026-10-31, as built.

The package variable `oracleDriver` and every function that takes a `*sql.DB`
go. The session parameters, the registered types, the TLS configuration and
the charsets belong to a `Connector` or to one connection. Two databases in one
process then share nothing, which fixes sijms/go-ora#692.

Step 4 deleted `oracleDriver`, `GetDefaultDriver`, `AddSessionParam`,
`DelSessionParam`, `AddParameterCoder`, `SetStringConverter`,
`RegisterConnConfig` and the root `ParseConfig`. Four pieces of state for the
whole process remained, and step 9 removed them, as `DESIGN.md` says under
Connector.

Step 4b kept `RegisterType` with its `*sql.DB`, and wrote no `WithType`. A
type is registered after the program creates it, through the same database,
and an option that acts at the first connection cannot wait for that.
`RegisterType` changes the registry of its own connector alone, so this
decision still holds. `DESIGN.md`, under Connector, says more.

## D10. A context ends a round trip through deadlines and context.AfterFunc

Status: Decided. The maintainers accepted it on 2026-10-31, as built.

`StartContext` and its goroutine for each call go. The deadline of the context
becomes the deadline of the connection, and `context.AfterFunc` sends the break.
A transaction keeps no context, so a rollback is never cancelled, which fixes
sijms/go-ora#767. The library never calls `context.Background()` or
`context.TODO()`.

Step 5 built it on 2026-10-31, with one change. The deadline of the context is
not the deadline of the connection, because a read that fails at a deadline
loses the connection, and a break keeps it. `DESIGN.md`, under Context, says
how. The tests of `context_test.go` pass on 11g, 21c and 26ai.

## D11. The DSN is an oracle URL with lower case keys

Status: Decided.

The maintainers decided on 2026-10-31 that this is a new package, done
differently, and keeps nothing of the DSN of `go-ora`. The DSN follows dbimp
D27 and dbimp D35. The scheme must be `oracle`, the port is 1521 when the URL
names none, and an unknown or repeated key is an error. Every key is lower case
with no space, and no old key name is accepted.

The path is `/service/dbname`. The maintainers confirmed the same day that
`dbname` is the instance name, which goes in the connect data as
`INSTANCE_NAME`, as in the old `dburl` form `/service_name/instance_name`. A
service name that holds a `/` is escaped by the code that builds the URL. The
maintainers did not find a key that overrides the path necessary, so there is
none.

The TLS settings follow `pgx` and the other `usql` drivers: `sslmode` with
`disable`, `require`, `verify-ca` and `verify-full`, and `sslrootcert`,
`sslcert`, `sslkey` and `sslservername`. dbimp has no one form to copy. Its
drivers use `tls=true` with `insecure` or `validateservercertificate`, because
each speaks HTTP, where TLS is one switch. The maintainers accepted these keys
and values on 2026-10-31. `DESIGN.md` names every key. This changes what
`dburl` sends, so `dburl` changes with it.

Step 4 built `ParseDSN`, `Config` and `Config.DSN` on 2026-10-31.

## D12. The protocol code moves to internal

Status: Decided. The maintainers accepted it on 2026-10-31, as built.

TNS, TTC, authentication, charsets and the type codecs move under `internal/`,
so that they can change with no new major version. The root package, `aq/`,
and the value types that a caller passes or scans stay public.

Step 3 of `DESIGN.md` moved the packages of `go-ora` on 2026-10-31, and
changed nothing else. The recorded exchanges passed before and after. Step 4b
moved the TTC code of the root package to `internal/ttc` the same day, and the
root package exported 31 names then, where `go-ora` exported 167.

## D13. The module requires Go 1.27.1

Status: Decided. Amends the `go 1.24` line of `go.mod`.

`go.mod` says `go 1.27.1`, as in dbimp D2, and the code uses the idioms that
`DESIGN.md` lists. The earlier size analysis asked for Go 1.26. Go 1.27.1 is
newer, and every other `xo` driver requires it. The maintainers asked for the
idioms of Go 1.27, and step 1 of `DESIGN.md` made the change on 2026-10-31.

## D14. The driver logs only to a logger that the caller passes

Status: Decided.

The `trace` package and the keys that name a trace file go. The maintainers
decided on 2026-10-31 that a caller that needs the packets sets
`Config.Logger`, a `*slog.Logger`. A nil logger, the default, logs nothing, so
the driver still holds no configuration of its own, by dbimp hard rule 2. No
password or key reaches the logger.

## D15. Unit tests play back recorded TNS exchanges

Status: Decided. The maintainers accepted it on 2026-10-31, as built.

A unit test needs no server. A fake server on a `net.Pipe` plays back packets
recorded from the releases that `dbrun` starts. An integration test reads
`ORACLE_DSN` and skips when it is empty.

## D16. A decimal is an apd.Decimal

Status: Decided. Amends hard rule 2 of `AGENTS.md`.

The maintainers decided on 2026-10-31 that a `NUMBER` that does not fit an
`int64` scans into `*any` as an `*apd.Decimal`, from
`github.com/cockroachdb/apd/v3`, as in dbimp D33. It is the one dependency of
the module. `NUMBER` holds 38 digits, and a `float64` loses them.

Step 6 built it on 2026-10-31. A `NUMBER` with a scale of 0 and a precision
from 1 to 18 is an `int64`, and any other is an `*apd.Decimal`.

## D17. CI leaves out 19c

Status: Decided. Amends D7. Amended by D23.

The maintainers decided on 2026-10-31 that the oracle job of CI leaves out 19c.
Its image is built by `dbrun build` from an installer that Oracle does not
publish, and its first start takes about 15 minutes. A change that touches the
protocol is tested on 19c through `dbrun` on a machine that has the image. The
workflow names no other release, and reads the rest from `dbrun list`. D23
drops the test on 19c.

## D18. Four upstream pull requests are written again here

Status: Decided.

The maintainers decided on 2026-10-31 to take sijms/go-ora#734, #721, #770 and
#773, as D5 asks. Each is written again for this code, with a test, and none is
merged as it is. sijms/go-ora#770 serves #771, which needs an Autonomous
Database to test, so its test is a unit test of the flag bits.

## D19. The driver reads DBMS_OUTPUT

Status: Decided.

The maintainers decided on 2026-10-31 that the driver reads the output of
`DBMS_OUTPUT`, as `go-ora` v2 did through `dbms.NewOutput`, with a helper and a
live test.

## D20. The driver reads tnsnames.ora with a parser of its own

Status: Decided.

The maintainers decided on 2026-10-31 that a DSN can name an alias of
`tnsnames.ora`, which the driver finds through `TNS_ADMIN`, as sijms/go-ora#616
asks. The parser is written here, small, and does not take the 1,470 lines of
that pull request.

## D21. Four upstream features are taken

Status: Decided.

The maintainers decided on 2026-10-31 to take these requests of `sijms/go-ora`:
an option to skip the NLS query at connect (#611), a logon with an OCI IAM
token (#530), streaming of LOBs and rows (#681, #559 and #664), and failover to
another address (#707 and #619). They also asked that the refusal of a server
that requires native network encryption (#729) be reproduced and fixed. The
other features stay open.

## D22. A LOB is read in pieces until its rows close

Status: Decided.

The maintainers decided on 2026-10-31 how a caller reads one LOB in pieces, for
sijms/go-ora#681 and sijms/go-ora#559 (D21). `Blob`, `Clob` and `BFile` have
`NewReader(ctx)`, which returns an `io.Reader`. Each read of the server watches
`ctx`. A CLOB reader returns UTF-8. A reader asks for pieces of 1 MiB, and
`NewReaderSize` sets another size.

A LOB of a row can be read until its rows close. A read after that fails
with an error. A LOB reads through the connection of its rows, and after
`rows.Close` `database/sql` can give that connection to another goroutine,
so a later read races with it. The `Clob.Read` of `go-ora` had that
race.

## D23. No test runs on 19c

Status: Decided. Amends D17. Amended by D29.

The maintainers decided on 2026-11-01 that no test runs on 19c, not even a
change to the protocol. The tests on 18c and 26ai cover what lies between, so
19c repeats them. No exchange is recorded on 19c. `oracle-adb-19c` is another
image, and the tests still run on it. D29 brings 19c back.

## D24. A long value binds as a temporary LOB in PL/SQL only

Status: Decided.

The maintainers decided on 2026-11-01 how a string or a `[]byte` longer than
the longest `VARCHAR2` or `RAW` binds. In SQL it stays a `LONG` or a `LONG
RAW`, so an `INSERT` or an `UPDATE` takes one round trip and a `LONG` column
still takes it on 11g. SQL refuses such a bind in an expression or in the
`SELECT` of a `MERGE`, and the caller binds `CreateClob` or `CreateBlob` there,
as JDBC and python-oracledb ask for an explicit LOB type. In a PL/SQL block a
value binds as a `VARCHAR2` or a `RAW` up to 32,767 bytes, and as a temporary
LOB past that, as python-oracledb does. A per-statement option that binds a
temporary LOB in SQL can come later, if a caller needs one.

Gemini 3.1 Pro said that 12c and later take the data of a LOB in a bind with
no locator, and that python-oracledb binds it so. The source of
python-oracledb shows a temporary LOB for each value instead, so the driver
does not build such a bind. DeepSeek V4 Pro gave no answer in time, and no
OpenAI model was at hand.

## D25. A collection of a basic type binds through a named type or Object

Status: Decided.

The maintainers decided on 2026-11-01 how a caller binds a collection of a
basic type, such as a `TABLE OF DATE`, which `RegisterType` registers with the
name of its element type. The main way is a named Go element type, such as
`type Name string`, which `RegisterType` maps to the collection. The root
package also exports `Object`, which names the type at the bind, as
`go_ora.Object` did, for a basic type with no named Go type. Registering a
`[]time.Time` or a `[][]byte` as the collection takes those types from every
bind of the connector, PL/SQL arrays among them, so the driver does not do it.

## D26. No two-phase commit and no sessionless transactions

Status: Decided.

The maintainers decided on 2026-11-01 not to build two-phase commit (XA) or the
sessionless transactions of 23ai. No caller of the driver needs them, a
`sql.Tx` belongs to one connection from its start to its end, and Go has no
transaction manager to use XA. `DRIVERS.md` compares the features of the other
Oracle drivers, so that a later decision can start there.

## D27. The open upstream issues are finished

Status: Decided.

The maintainers asked on 2026-11-01 to finish the open issues of
`sijms/go-ora`. Each fault that waited for a reproduction was tried on the
releases that `dbrun` starts, and `UPSTREAM.md` holds the result of each. Of
the features that waited for the maintainers, the terminal of the session
(sijms/go-ora#584) is built. The others are not built: `/ as sysdba` and
TimesTen cannot be built over the network, the settings of a pool belong to
`database/sql`, ASM needs only `privilege=sysasm`, and scrollable cursors and
Transparent Application Continuity wait for a caller. The maintainers can
reopen any of them.

## D28. The tests of python-oracledb are written again

Status: Decided.

The maintainers decided on 2026-11-01 that the tests of python-oracledb that
test what this driver does are written again here, in Go, as the tests of
go-ora were. Those are the cases of `tnsnames.ora` and descriptors, of
statements that run again, of DML RETURNING, of batches, of LOBs and of the
types. The tests of pools, data frames, hooks, SODA, two-phase commit and the
API of Python are left out. python-oracledb is under the UPL 1.0 and the Apache
License 2.0. Each test here is written again from the cases, and its comment
names the file and the number of the test that it follows.

## D29. 19c is tested again

Status: Decided. Amends D23.

The maintainers decided on 2026-11-01 that 19c is tested again, and its
exchanges are recorded again, since dbmeta v0.21.0 (its D248) starts
`oracle-19c` from a kept copy of its database in about 30 seconds, on an image
of 2.28 GB. The first start on a machine builds that copy, in about 14 minutes.
The suites run on 19c with the other releases of this machine. CI still leaves
19c out, as D17 says, because each run of CI starts on a new machine with no
copy, so each waits 14 minutes. The maintainers can change that, for instance
with a nightly job that keeps the copy in a cache.

## D30. The Go types of a VECTOR

Status: Decided.

The maintainers decided on 2026-11-01 that a VECTOR maps to the Go types of
python-oracledb:

- `INT8` is `[]int8`, `FLOAT32` is `[]float32` and `FLOAT64` is `[]float64`.
- `BINARY` is `[]byte`, with 8 dimensions in each byte. go-ora read `INT8` as
  `[]uint8`, so a negative element read wrong, and a `[]uint8` binds as
  `BINARY` now.
- A sparse vector is `oracle.SparseVector`, which holds the number of
  dimensions, the indices of the elements that are not zero, and their
  values. It binds as it is.
- A VECTOR column scans into a `*Vector`, a `*SparseVector`, or a pointer to
  the slice of its elements. A dense vector binds through `CreateVector`,
  because a slice binds as an array.

## D31. An NVarChar binds as NVARCHAR2

Status: Decided.

The maintainers decided on 2026-11-01 that the exported type `NVarChar`, a
named `string`, binds as `NVARCHAR2`, in the national character set of the
database, as go-ora v2 had it. A `string` still binds as `VARCHAR2`. A
`[]NVarChar` binds as a PL/SQL array of `NVARCHAR2`, `sql.Null[NVarChar]` as a
NULL one, and an OUT of an `NVarChar` or a `[]NVarChar` reads one.
python-oracledb does the same: a `str` binds as `DB_TYPE_VARCHAR`, and the
caller asks for `DB_TYPE_NVARCHAR` on the bind variable. `database/sql` has no
bind variable to ask on, so the type of the value asks.

## D32. A unit that does not compile is an error

Status: Decided.

The maintainers decided on 2026-11-01 that a statement that creates a PL/SQL
unit, a view or a type that does not compile returns an error. The server
creates the object, marks it invalid, and sets a flag of its summary.
python-oracledb reads the flag as the warning DPY-7000 of the cursor, and OCI
returns ORA-24344, "success with compilation error", as godror does.
`database/sql` has no place for a warning, so the statement returns a
`*ServerError` with ORA-24344, which the sentinel `ErrCompilation` matches.
go-ora read the flag and dropped it, so the caller did not know.

A warning that the server sends in a message of its own, as at logon for a
password that will expire, goes to the `Logger` of the `Config` at the level
Warn. An error there refuses the connection, so the driver returns none.
go-ora wrote it to `os.Stderr`.

## D33. RegisterType takes the types of a package

Status: Decided.

The maintainers decided on 2026-11-01 that `RegisterType` registers a record
and a collection that a PL/SQL package declares, by the name `PKG.TYPE`, and
that a `map[int32]T` binds and reads an index-by table with its keys. The
public API does not change.

- `RegisterType(db, "PKG.REC", "PKG.RECS", rec{})` registers a record and an
  index-by table of it. `RegisterType(db, "VARCHAR2", "PKG.STRINGS",
  name(""))` registers an index-by table of a basic type, as D25 does for a
  collection of SQL.
- The driver reads a type of a package from `ALL_PLSQL_TYPES`,
  `ALL_PLSQL_TYPE_ATTRS` and `ALL_PLSQL_COLL_TYPES`, which 12.1 added. A
  `BOOLEAN`, a `PLS_INTEGER` and a `BINARY_INTEGER` attribute are four bytes
  in the image, as python-oracledb writes them.
- The image of an index-by table holds the key of each element. A slice
  binds with the keys from 1, as PL/SQL reads a host array. A map binds with
  its own keys. On a read, a map keeps the keys, and a slice takes the
  elements in the order of their keys, so the holes between them close up.

python-oracledb binds these types as a `DbObject` of the type that
`Connection.gettype` returns. go-ora looked a type up in `ALL_TYPES` alone,
which holds no type of a package.

## D34. Batch errors and the count of each row are options

Status: Decided.

The maintainers decided on 2026-11-02 that a caller asks for the batch errors
and the count of each row of a batch of DML through options in the arguments of
the statement, as python-oracledb asks through `batcherrors` and
`arraydmlrowcounts`. The public API gains `WithBatchErrors`, `WithRowCounts`,
`BatchError` and `RowError`.

- `WithBatchErrors()` runs a batch past the rows that fail. The statement
  returns a `*BatchError`, which holds the index of each row that failed,
  from 0, and its `*ServerError`, in the order of the server. The other rows
  run. `errors.As` finds the error of each row.
- `WithRowCounts(&counts)` fills counts with the count of the rows that each
  row of the batch changed, or with one count for a statement that is not a
  batch. The server sends them from 12.1, so on 11g the option fails with
  `ErrNotSupported`.
- Either option on a statement that is not DML fails with `ErrNotSupported`,
  as python-oracledb refuses them for PL/SQL.

## D35. A RETURNING of rows fills an OUT of a slice

Status: Decided.

The maintainers decided on 2026-11-02 that a DML RETURNING that changes more
than one row returns its values into an OUT of a slice, one element for each
row, as python-oracledb returns a list for each OUT. `sql.Out{Dest: &ids}` with
ids a `[]int64` binds as an OUT of an `int64`, and takes the value of each row.
A RETURNING of no row gives an empty slice. A `[]byte` stays one `RAW`, and a
slice of a type that `RegisterType` registered stays one collection. An OUT of
one value still fails when more than one row returns, with an error that names
the slice.

## D36. The first tag is v0.1.0

Status: Decided.

The maintainers decided on 2026-11-02 that the first tag of
`github.com/xo/oracle` is v0.1.0. A v0 tag says that the API can still change,
which suits a driver under rewrite. The tags v3.0.0 and v3.0.1 are those of
`sijms/go-ora`, whose `go.mod` declares `github.com/sijms/go-ora`. A v3 tag
here needs the path `github.com/xo/oracle/v3`. The tag is made when the
maintainers say, and then `dburl` and `usql` are told.

The maintainers said so on 2026-11-02. v0.1.0 is the commit `c3ce25b`, and its
release is on GitHub. The `dburl` and `usql` sessions were told the same day.

## D37. A UUID binds as a RAW(16), and a RAW(16) scans as bytes

Status: Decided.

Oracle has no type for a UUID, and its convention is a `RAW(16)`, which
`SYS_GUID()` fills. The maintainers decided on 2026-11-04 that a `uuid.UUID` of
the standard library binds as a `RAW(16)`, and that a `RAW(16)` still scans
into `*any` as a `[]byte`:

- A `uuid.UUID`, a `*uuid.UUID` and a `sql.Null[uuid.UUID]` bind as a `RAW`,
  and a nil pointer and a NULL as a NULL `RAW`. A `[]uuid.UUID` is a batch
  of them. The driver took a `uuid.UUID`, a `[16]byte`, for a PL/SQL array,
  and the server refused it with ORA-01484.
- An OUT into a `uuid.UUID` or a `sql.Null[uuid.UUID]` takes its 16 bytes
  with no size.
- A `RAW(16)` scans into a `*uuid.UUID`, as it did before.
- A scan into `*any` gives a `[]byte` for every `RAW`, a `RAW(16)` too. A
  `RAW(16)` also holds hashes and keys that are no UUID, and a value of
  `SYS_GUID()` has none of the version bits of RFC 9562. A `uuid.UUID` in
  `*any` claims what the column does not hold, and changes what v0.1.x gives.

## D38. macOS and a server that does not start do not fail CI

Status: Decided. Amends D7. Amended by D40.

The maintainers decided on 2026-12-18 that macOS and a server that does not
start do not fail the Test workflow. GitHub often has no macOS runner free. It
then cancels the unit job on macOS before the job starts, with "The job was not
acquired by Runner of type hosted even after multiple attempts". That failed
the Test workflow on 2026-12-09, 2026-12-15 and 2026-12-16. A container that
fails its own setup failed it on 2026-12-11 (23ai) and on a push of 2026-12-15
(18c).

- The unit job on macOS moves to `.github/workflows/macos.yml`. A cancel or a
  failure there does not fail the Test workflow. `continue-on-error` does not
  apply to a job that never starts, so the job needs a workflow of its own.
  The job sets `continue-on-error`, so that a failure of its tests does not
  fail its own workflow. A cancel still shows on that workflow.
- The macOS workflow runs on a push, on a pull request and by hand, and not
  every night.
- On a push, on the nightly run and on a run by hand, a server that `dbrun
  start` cannot start does not fail its job. The job writes a warning, shows
  the server log and skips the tests. On a pull request, it still fails the
  job, so that a review does not miss tests that did not run. The maintainers
  extended this from the nightly run to a push on 2026-12-18.

## D39. A workflow publishes the release of a tag

Status: Decided.

The maintainers decided on 2026-12-25 that `.github/workflows/release.yml`
publishes the GitHub release when a version tag is pushed. The machines that
the work is done on then need no credential that can write to GitHub, other
than the key that pushes. The approval of the push is the approval of the
release.

- The title of the release is the tag, and the notes are the message of the
  tag. `CONTRIBUTING.md` says how to write it.
- A lightweight tag has no message, so the workflow fails on one.
- The workflow must be in the commit that the tag names. A run by hand
  publishes an older tag.

## D40. The macOS workflow starts by hand

Status: Decided. Amends D38.

The maintainers decided on 2026-12-25 that macOS cannot fail CI. D38 gave macOS
a workflow of its own, but a push and a pull request still started it. GitHub
had no runner for it on the push of `036ff30`, so the commit showed a failure
although the Test workflow passed.

- `.github/workflows/macos.yml` starts by hand only. It no longer sets
  `continue-on-error`, so a failure of its tests shows.
- The unit job on Linux vets and builds the code for macOS, on `amd64` and
  `arm64`.
- A CI run that passes does not say that the tests pass on macOS. Run them
  there before a release.

The maintainers decided on 2026-12-26 that the macOS workflow runs on
`macos-15-intel`, because GitHub is always short of arm64 macOS runners. No test
runs on Apple silicon any more. The unit job on Linux still vets and builds the
code for `arm64`.

## Open questions

None.

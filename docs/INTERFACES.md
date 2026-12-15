# Interfaces

This is every interface of `database/sql/driver` that the driver implements.
The assertions at the top of `conn.go`, `stmt.go`, `rows.go` and `tx.go` hold
the list for the types that `database/sql` calls.

| Type | Interfaces |
| --- | --- |
| `Driver` | `driver.Driver`, `driver.DriverContext` |
| `*Connector` | `driver.Connector`, `io.Closer` |
| `conn` | `driver.Conn`, `driver.ConnBeginTx`, `driver.ConnPrepareContext`, `driver.ExecerContext`, `driver.QueryerContext`, `driver.Pinger`, `driver.SessionResetter`, `driver.Validator`, `driver.NamedValueChecker` |
| `stmt` | `driver.Stmt`, `driver.StmtExecContext`, `driver.StmtQueryContext`, `driver.NamedValueChecker` |
| `rows` | `driver.Rows`, `driver.RowsColumnScanner`, `driver.RowsNextResultSet`, `driver.RowsColumnTypeDatabaseTypeName`, `driver.RowsColumnTypeLength`, `driver.RowsColumnTypeNullable`, `driver.RowsColumnTypePrecisionScale`, `driver.RowsColumnTypeScanType` |
| `tx` | `driver.Tx` |

A decimal of any package binds and scans through its methods `Decompose` and
`Compose`, which `database/sql` uses to pass a decimal between two packages.
An `*apd.Decimal` binds and scans as it is (D16).

`*ServerError` has `ErrVerbose`, which writes the error as psql does, and
`AuthenticationRefused`, which is true for ORA-01017. `usql` asks every error
for both.

## Transactions

`BeginTx` begins a transaction. `Begin`, which has no context, returns an
error that wraps `ErrNotSupported`. `database/sql` never calls it.

| Isolation level | Read only | What the driver does |
| --- | --- | --- |
| `LevelDefault`, `LevelReadCommitted` | no | Read committed, the default of Oracle. No statement is sent |
| `LevelDefault`, `LevelReadCommitted` | yes | `SET TRANSACTION READ ONLY` |
| `LevelSerializable` | no | `SET TRANSACTION ISOLATION LEVEL SERIALIZABLE` |
| `LevelSerializable` | yes | An error that wraps `ErrNotSupported`. Oracle has no read only serializable transaction |
| Any other level | either | An error that wraps `ErrNotSupported` |

Outside a transaction, the server commits each DML statement and each PL/SQL
block when it succeeds.

When the context of `BeginTx` ends, `database/sql` calls `Rollback`. The
rollback runs to the end and is never cancelled, so a cancelled transaction
cannot commit later (sijms/go-ora#767). A commit or a rollback that fails makes
the connection bad, and `database/sql` drops it. `Close` rolls back a
transaction that is still open, because the server commits an open
transaction when a session logs off.

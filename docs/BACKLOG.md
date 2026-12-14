# Backlog

This document lists work that is known and not done. Each item names the
decision or the fact that found it.

A decision is not a backlog item. It goes in [`PLAN.md`](PLAN.md). When an
item here is done, delete it, and record in `PLAN.md` anything that was
decided on the way (D3).

## Repository

### Add the keys of NTS when a caller needs them

`Config` has no keys for the OS user and password of NTS, the domain, the
list of authentication services or out of band breaks, which `go-ora` read.
Add each when a caller needs it.

### Test sijms/go-ora#692 with two charsets

D27 finished the open issues of `sijms/go-ora`, and
[`UPSTREAM.md`](UPSTREAM.md) holds the triage of each. The fix of
sijms/go-ora#692, two databases with different charsets in one process, has
no test with two charsets, because every release of `dbrun` is AL32UTF8.
`TestCookiesPerRegistry` holds the part of the fix that needs no server.

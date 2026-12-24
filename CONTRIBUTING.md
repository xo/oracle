# Contributing to oracle

Read [`AGENTS.md`](AGENTS.md) before you change anything. It holds the rules,
is written for a coding agent, and everything in it applies to a person.
`CLAUDE.md` holds one line that imports it, for Claude Code.

[`docs/PLAN.md`](docs/PLAN.md) holds every decision this project has made and
the open questions. Do not decide an open question on your own. Ask the
maintainers.

## Before you send a change

```bash
gofmt -l . && go vet ./... && go build ./... && go test ./...
```

`gofmt -l .` must print nothing. A test that needs a live Oracle database, in
`integration` or in the root package, reads `ORACLE_DSN` and skips when it is
empty.

## Testing against Oracle

Tests that need a database run against a release that `dbrun` starts. `dbrun`
lives in the `test` module of [`dbmeta`](https://github.com/xo/dbmeta), and
nothing else starts a database. Read the rules for a shared machine at the top
of its `docs/DBRUN.md` first. Set `DBMETA_OWNER_NAME` to a name of your own on
each command, and run `dbrun status` before you start a release, because
another person can use the same machine:

```bash
cd ../dbmeta/test
export DBMETA_OWNER_NAME=your-name
go run ./cmd/dbrun status
go run ./cmd/dbrun start oracle
go run ./cmd/dbrun dsn oracle
```

Give the URL that `dsn` prints to the tests as `ORACLE_DSN`:

```bash
ORACLE_DSN='oracle://...' go test -count=1 . ./integration
```

## Upstream issues and pull requests

This project fixes the open issues of `sijms/go-ora` where it can.
[`docs/UPSTREAM.md`](docs/UPSTREAM.md) records which issues and pull requests
are valid and what was done about each. Do not bring in an upstream pull
request without asking the maintainers.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. `skills-lock.json` names the source
of each skill. Codex and the other agents read `.agents/skills/<name>`, and
Claude Code reads `.claude/skills/<name>`.

To add or update a skill, run this in the repository root. The example updates
`simple-english`:

```bash
npx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes a symbolic link, and a Windows
checkout writes a link as a text file, so Claude Code loads no skill and says
nothing. `TestSkillsAreCopies` fails on a link and when the two folders differ.

`.claude/settings.local.json` holds the Claude Code permissions of one person.
The `.gitignore` ignores it.

## Releasing

A push of a version tag publishes a GitHub release (D39). Make and push a tag
only when the maintainers say so.

1. Make sure that CI passed on the commit.
2. Test on macOS, because CI does not (D40). Start the macOS workflow by hand
   on the Actions page of GitHub, or run `go test ./...` on a Mac.
3. Write the message of the tag to a file outside the repository. The first
   line is the version and a summary, as in `v0.4.6, CI no longer fails`. After
   an empty line, write the notes of the release in Markdown.
4. Make the tag with `git tag -a --cleanup=whitespace -F <file> <version>
   <commit>`. Without `--cleanup=whitespace`, git deletes each Markdown heading.
5. Push the tag with `git push origin <version>`.
6. Make sure that the Release workflow passed on GitHub.

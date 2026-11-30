# Advent of Code 2026

Solutions in Go. Each day is a self-contained `main` package in `dayNN/`.

## Setup

```sh
go install ./cmd/aoc        # puts `aoc` on your PATH (via $GOBIN / ~/go/bin)
```

### Session cookie

Fetching inputs and submitting answers need your adventofcode.com `session`
cookie. `aoc login` checks it with adventofcode.com and saves it to
`$XDG_STATE_HOME/aoc/session` (default `~/.local/state/aoc/session`, mode 600).

**On a desktop** with Brave, Chrome or Chromium, just run `aoc login`. It reads
the cookie straight from the browser's cookie store (decrypting it with the
"Safe Storage" key from your keyring via `secret-tool`; needs `sqlite3` too). If
you aren't logged in, it opens the login page and waits until you are.

**On a phone** (or anywhere without that browser), there's no way for a CLI to
finish AoC's login itself: GitHub/Google hand the login back to
adventofcode.com in whichever browser did it, and the cookie stays there. The
cookie lasts about a year, though, so log in once on a desktop and copy it over:

```sh
cat ~/.local/state/aoc/session   # on the desktop
aoc login --paste                # on the phone; paste at the hidden prompt
```

Or set `AOC_SESSION`, which takes priority over the saved file (handy for cloud
dev environments where your home directory doesn't persist). If `aoc fetch`
starts failing, the cookie has expired; run `aoc login` again.

AoC asks automated tools to identify themselves, so set `AOC_USER_AGENT` to
something with your contact info, e.g. a repo URL.

## Daily workflow

```sh
aoc new            # scaffold today's dayNN/ and download input.txt
$EDITOR dayNN/main.go dayNN/main_test.go
aoc test           # check against the example pasted into main_test.go
aoc run            # run both parts on the real input
aoc submit -p 1    # run part 1 and submit the answer
```

The day defaults to today's puzzle in December; pass a number to pick one:
`aoc run 3 -p 2`, `aoc test 3 -v`, `aoc new 7`. Everything works with plain Go too:

```sh
go run ./day03 -p 1 -i example.txt   # paths are relative to the day directory
go test ./day03
```

| Command | What it does |
| --- | --- |
| `aoc login [--paste]` | Get your session cookie from the browser (or a paste) and save it |
| `aoc new [day]` | Create `dayNN/` from the template and fetch the input |
| `aoc fetch [day]` | Download `dayNN/input.txt` if it's missing |
| `aoc run [day] [-p N] [-i file] [-q]` | Run a day |
| `aoc test [day\|all] [go test args]` | Run tests |
| `aoc submit [day] -p N [-y]` | Run part N and submit it (`-y` skips the prompt) |
| `aoc open [day]` | Open the puzzle in a browser |

## Writing a solution

```go
func part1(input string) any { ... }   // return nil until implemented
```

Input arrives with trailing newlines trimmed. In tests, paste the example into
the raw string and fill in the expected answers; a `nil` answer skips the test:

```go
aoctest.Check(t, part1, example, 142)
```

Helpers live in `internal/`:

- `parse` – `Lines`, `Blocks`, `Ints` (pulls every integer out of a string), `IntLines`, `Atoi`, `Digits`
- `grid` – `Point` with `Add`/`RotateCW`/`Manhattan`, `Dirs4`/`Dirs8`, and a byte `Grid` with `Parse`, `At`, `Find`, `Neighbors`, `All`
- `xmath` – `Abs`, `Sign`, `Mod` (always non-negative), `GCD`, `LCM`, `Sum`

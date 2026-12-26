# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the other apps is tested in its own repository,
`reMarkablePro-common`, with its own gate. Run every app's gate after changing
it.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over `cmd`, `internal`, `testkit` and `tests`: nothing may be
   listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor
   and naming every function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| `internal/domain` | 100% | reachable with no network, no device and no clock |
| `internal/application` | 100% | the same, through a hand-written store |
| `internal/infrastructure` | none | measured at 96% and 98%; the lines left are failures that borders built into the binary do not give |
| `internal/ui` | none | measured above 90%; the rest of the drawing is proved by the golden images, which another package holds |

## What each suite proves

`internal/domain`: which records are on the map of a year; who is at a place and
who was there over time, gaps included; the nearest year that changes what is in
view; finding by letters whatever the accents; zooming, dragging and the world's
edge; years with no year 0.

`internal/application`: every way the desk changes, its words and what it saves;
two maps moving as one; the number pad refusing a year the atlas does not hold;
a bookmark that cannot be saved is said to be.

`internal/infrastructure/borders` reads the borders built in. They hold what the
source held, the examples in REQUIREMENTS.md come out as written and no spot tried
is held by two states. A file cut short at any byte is refused.

`internal/infrastructure/sources` makes an atlas from small made-up sources:
groups and specks left out, year 0 put right, neighbours still sharing their
border. Over the real borders it counts the neighbours that share a colour.

`internal/ui/layout`: nothing overlaps on any screen in either layout, every key
answers in its middle, every marked year on the timeline can be tapped, no text
is under its size.

`internal/ui/plot`: fills and outlines cover the pixels they should; neighbours
meet with no gap.

`internal/ui/paint`: every label in the real fonts against its place, where a
name goes, the map's colours, every screen at its layout's size.

`internal/ui/app` runs the real loop on a fake screen that taps, drags, turns and
closes: every control, a finger that slides on a button, an article fetched,
kept, late, refused or given up, faults beside the loop and in drawing, the ways
a run ends. It counts the requests: none before an article is asked for.

`cmd/screenshot` compares 18 screens over the real borders with their golden
images.

`tests/structural` runs the shared guards over this tree. The guards' own tests
plant a violation for each.

## What the tests never do

They never reach the network, the tablet or the clock. They hold no copied
article: words are samples and pictures are generated.

`cmd/packborders` does reach the network. It is run by hand when the source
changes ([DEVELOPMENT.md](DEVELOPMENT.md)) and is not part of the gate. How the
colours and the text read on the panel is checked by hand on a real tablet.

## Golden images

A deliberate change to a screen is drawn again with `-update`, then each image
in `cmd/screenshot/testdata` is looked at before it is kept. The README shows
some of them:

```powershell
go test ./cmd/screenshot/ -update
```

## Timing the maps on the tablet

`tests/speed` times 24 maps from the desk to the frame handed to AppLoad, then
the loading of the borders. It holds no checks, so read the times against the 2
seconds of NFR-SPEED-001. Close every other app first:

```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'arm64'; $env:CGO_ENABLED = '0'; go test -c -o build/speed.test ./tests/speed; Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

```powershell
scp build/speed.test root@<tablet address>:/home/root/speed.test
```

```powershell
ssh root@<tablet address> "chmod +x /home/root/speed.test; /home/root/speed.test -test.run=NONE -test.bench=. -test.benchtime=2x; rm /home/root/speed.test"
```

## Running part of the suite

```powershell
go test ./internal/domain/
```

```powershell
go test -run TestAPlace ./internal/ui/app/
```

The run loop's tests also pass under the race detector, which needs a C
compiler:

```powershell
go test -race ./internal/ui/app/
```

See [ARCHITECTURE.md](ARCHITECTURE.md) for the layers and
[DEVELOPMENT.md](DEVELOPMENT.md) for building it.

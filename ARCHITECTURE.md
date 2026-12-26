# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are [LAYOUT-MOCKUP.svg](LAYOUT-MOCKUP.svg) and
[LAYOUT-PLACE-MOCKUP.svg](LAYOUT-PLACE-MOCKUP.svg) in landscape,
[PORTRAIT-MOCKUP.svg](PORTRAIT-MOCKUP.svg) and
[PORTRAIT-PLACE-MOCKUP.svg](PORTRAIT-PLACE-MOCKUP.svg) in portrait.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, `internal/ui/theme`; pure hues, black, white and greys only | the same guard; `internal/ui/theme/theme_test.go` |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | The borders are made only from the source files whose SHA-256 is written in `cmd/packborders` | `internal/infrastructure/sources/sources_test.go` (`TestABadSourceIsRefused`) |
| I-7 | Neighbours that share a border in the source share it on the map | `internal/infrastructure/borders/borders_test.go` (`TestTheBordersDoNotOverlap`), `sources_test.go` |
| I-8 | Nothing is fetched until the reader asks for an article | `internal/ui/app/reading_test.go` (`TestReadingAboutAState`) |
| I-9 | An article that comes once the reader has moved on never takes the screen | `reading_test.go` (`TestAnArticleComesLate`) |
| I-10 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | `reading_test.go` (`TestAFaultIsAScreen`) |
| I-11 | Every screen draws exactly as its golden image; no worded label is wider than its place | `cmd/screenshot/main_test.go`, `internal/ui/paint/paint_test.go` |

## 2. Layers

```
internal/domain             the rules: Year (no year 0) and the timeline; Source and
                            Atlas (states, records and their borders), who is at a
                            place, a place over time, the nearest change in view,
                            finding by letters; World, the part of it the map has
internal/application        what the app does: Desk (the years, the view, the card,
                            the bookmarks; saved at every change), Pad, the lists and
                            every word a page shows
internal/infrastructure/
  borders                   the borders built in and the one format they are written
                            and read in
  sources                   the published files made into those borders: the grid, the
                            groups left out, the colours
internal/ui/
  theme                     the greys of the map, beside the shared hues
  layout                    where everything sits in each layout; the type sizes
  paint                     the map, two maps, the card, the names, the lists, the
                            search, the number pad and the article
  app                       the run loop
  shot                      one of each screen in both layouts
cmd/inkepoch                the composition root
cmd/packborders             makes borders.bin from the published sources
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    the small made-up world the tests share
tests/structural            the shared guards over this tree
tests/speed                 the maps timed, run on the tablet
```

## 3. How it runs

### 3.1 From the source to the tablet

`cmd/packborders` checks each source file's SHA-256, then `sources.Make` puts
every corner on a grid of 0.02 degrees. Two states that share a line in the
source land on the same grid points, so they still share it: simplifying each
border by itself would leave gaps. A border used by more than one record is kept
once. Each state gets one of seven colours for all time; the state whose
neighbours already show the most colours is given its own next. The result, `borders.bin`, is 1.15 MB and is built
into the binary.

`borders.Load` reads it at the start and trusts nothing in it: every count is
capped before memory is set aside and every reference is checked.

### 3.2 A map

`Desk.Maps` answers what to draw: for each year showing, the records within the
view, the largest first, with the card if there is one. `paint` then draws land,
states, lakes and names in that order. A name goes on the widest stretch of its
state, in the full size, else the least; on one line, else on two. One that would
touch another name, a button or the edge is left off.

The shared `ui/plot` splits the filling into bands across the processor's cores, shared out by
`Together` of the shared `ui/canvas`. A fill is cut
to whole pixels, since the black outline over it hides the edge; only the
outline is smoothed.

### 3.3 The loop

One goroutine, `app.Run`, owns the desk and the screen. The map is at the bottom;
the number pad, the search, the lists and an article open over it. A drag on the
map moves it. A drag anywhere else is a tap where it lifted, so a finger that
slides on a button still presses it.

An article is fetched beside the loop, the tablet held awake until it ends.
Asking for another gives the first up.

### 3.4 What is kept

| File | Holds |
|---|---|
| `~/.config/inkepoch/state.json` | the last year and view, the bookmarks |
| `~/.cache/inkepoch/articles/` | one file an article, with an index |
| `~/.cache/inkepoch/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/article`, `application/reading`, `infrastructure/shelf`, `ui/reader` | fetching, keeping and showing a Wikipedia article |
| `domain/geography`, `infrastructure/rings`, `ui/plot` | the grid, the rings, who is at a place, the view; the borders' rings in their file and out of the sources; filling, outlining, names, the mark |
| `domain/letters`, `ui/keys` | finding by the first letters of a word; the keys on the glass |
| `infrastructure/packing`, `pinned` | the format the borders are kept in; checking each source's SHA-256 |
| `infrastructure/launch`, `statefile`, `awake`, `genicon` | the start, the state file, staying awake while fetching, the launcher icon |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps and drags |
| `ui/canvas`, `ui/theme` | drawing, the pure hues |
| `ui/screens` | the menu, About, Licence, messages, the controls along the foot, the paged story that an article is |
| `testkit`, `archtest` | golden images, the fake screen, the stand-in Wikipedia, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| Borders | Cliopatria, each record with its first and last year | Historical Basemaps | that one holds 54 separate years; its author has refused commercial use in writing |
| Where they live | built into the binary | a database, map packs | 1.15 MB loads in under half a second; there is nothing to install or go missing |
| Simplifying | one grid for every corner | thinning each border | thinning leaves gaps and overlaps between neighbours |
| Colours | one a state for all time | the best colours for each year | an empire keeps its colour as the years pass; 14 of 6,258 pairs of neighbours share one |
| Stepping | to the next year in which the map in view changes | year by year | most years change nothing on screen |
| Unrecorded land | grey, said in words | left blank, borders guessed | a gap in the source is not an empty land |
| Drawing | shapes filled a row at a time in bands | a general drawing library | the slowest map timed on the tablet took 1.26 seconds, against a limit of 2 |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.

# InkEpoch: Requirements

Appendix C names the test behind each requirement.

## 1. Introduction

### 1.1 Purpose

A historical atlas for the reMarkable Paper Pro. It shows who held which land in
any year from 3400 BCE to 2024 and lets the reader move through place and time
with equal ease, with no network needed for the maps.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

In scope for version 1: the map of any year, moving through years, zooming and
dragging, a card for the state tapped, its Wikipedia article, one place's
history, two years compared, finding a state by name and bookmarks, as an
application launched from AppLoad.

Won't this time (later versions), each needing a source checked as closely as
the borders were:

- Cities and settlements, trade routes, voyages, events, cultures and religions.
- A museum of old maps.
- Map packs, downloads of newer borders and a map of the day.
- Rivers, mountains and coastlines as they were in the past.

Out of scope (decided, not deferred):

- Borders guessed for a year or a place the source does not cover.
- Text written or summarised by AI.
- A web version, a remote settings page and logins.
- Choosing the layout by hand: it follows the way the tablet is held (FR-034).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| State | A political entity in the borders' source: an empire, kingdom, republic, city-state, colony or people |
| Record | One state's borders with the first and the last year they hold for |
| Year | A whole number as the source counts it: -31 is 31 BCE, 117 is 117 CE; there is no year 0 |
| Year of change | A year in which at least one record starts; also the year after one ends |
| View | The part of the world on the map: its middle and its scale |
| Unrecorded | Land no record covers in the year shown |
| Kept | Stored on the tablet, readable with no network |
| Card | The panel naming the state or place tapped |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Cliopatria, version 0.2.2:
  <https://github.com/Seshat-Global-History-Databank/cliopatria>, described in
  <https://doi.org/10.1038/s41597-025-04516-9>
- Natural Earth: <https://www.naturalearthdata.com>
- CurioVault: REQUIREMENTS.md, whose article reader this shares
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002
  (colours)
- LAYOUT-MOCKUP.svg and PORTRAIT-MOCKUP.svg, the world in each layout;
  LAYOUT-PLACE-MOCKUP.svg and PORTRAIT-PLACE-MOCKUP.svg, a state tapped

## 2. Overall description

### 2.1 Product perspective

A fourth AppLoad application beside InkBoard, Inkquirer and CurioVault, sharing
their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on
xovi, one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a
rotation code on connecting and on every turn.

The borders and the drawing, measured on 2026-12-22:

| What | What was measured |
|---|---|
| Cliopatria, contents | 13,246 records. Leaving out 1,742 that only group others leaves 11,504 records of 1,551 states; every group's members cover at least 90% of its area |
| Cliopatria, years | 3400 BCE to 2024 CE; 508 years in which a record starts, of which 23 fall before 1000 BCE |
| Cliopatria, articles | Every state has a Wikipedia page named; 30 states have more than one over their time |
| Cliopatria, overlaps | None at 3,292 covered spots tried over nine years |
| Cliopatria, gaps | Africa and the Americas are thin before 1500. Mexico is unrecorded from 1913 to 1919 and Benin City before 1885 |
| Cliopatria, faults | Five records start or end in a year 0. Its open issues list errors; version 0.2.2 corrects earlier ones |
| Size | 177 MB as published; 1.15 MB as built in, on a grid of 0.02 degrees with each shared border kept once |
| Loading on the tablet | 0.37 to 0.46 seconds for every record |
| Drawing on the tablet | 12 maps, three views in four years, in both layouts, over two runs: 0.20 to 1.26 seconds each |
| Seven colours | One colour per state for all time leaves 14 of 6,258 pairs of neighbours sharing one |

The source the original plan named, Historical Basemaps, was measured too and
turned down. It holds 54 separate years rather than spans; its author has
refused commercial use in writing, though its licence file says GPL-3.0.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "InkEpoch"; its folder is `/home/root/xovi/exthome/appload/inkepoch`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves
  there rather than being copied. CurioVault's Wikipedia reader moves there
  for FR-021.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100%
  coverage.
- C-7: The borders are built into the application. A command run by the
  maintainer makes them from a named version of the source, checked by its
  SHA-256.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | AppLoad reports where a finger first touches as well as where it lifts, which FR-009 needs. Its source says so | The user, on the tablet | The first build shown on the tablet |
| A-2 | Large areas of pure colour and the grey of unrecorded land read well on the panel | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

#### The map

**FR-001 The year's map** (Must)
InkEpoch shall draw, within the view, the borders of every record whose first
year is not after the year shown and whose last year is not before it.
Acceptance: in 117 CE the Roman Empire is drawn as its record for that year; a
record ending in 394 is on the map of 394 and not on that of 395.

**FR-002 Unrecorded land** (Must)
InkEpoch shall draw unrecorded land in grey and shall say on the page that
grey means nothing is recorded.
Acceptance: Mexico in 1914 is grey; the words are on the golden images.

**FR-003 Colours of states** (Must)
InkEpoch shall fill each state with one of the seven pure hues, the same one
in every year.
Acceptance: the Roman Empire has one colour in 1 CE and in 300; a test counts
the neighbours that share a colour and fails above the 14 measured.

**FR-004 Names** (Must)
InkEpoch shall write a state's name on it, the largest state first, where
the name fits its place without touching another name, a button or the card.
Acceptance: no two names overlap on any golden image; a state left without a
name gives it when tapped (FR-016).

**FR-005 Heading** (Must)
While one map is showing, InkEpoch shall show above it the app icon at the top
left, its name in the middle of the page with "Explore the world through the ages"
beneath it, the year shown as "117 CE" or "31 BCE" and how many states are within
the view.
Decision: the icon, the centred name and the tagline replace the heading drawn on
the mock-ups.
Acceptance: inspection of the golden images; a test measures that no two parts
of the heading touch.

**FR-006 Largest states** (Must)
While no card is showing in portrait, InkEpoch shall list beneath the map the
twelve largest states within the view, each with its colour; a tap on one
opens its card.
Acceptance: the list for 1279 starts with the Mongol Empire.

**FR-007 Zoom** (Must)
When the reader taps + or −, InkEpoch shall draw the map at twice or half its
scale about the place tapped last, else about the view's middle.
Acceptance: after Rome is tapped, + shows Rome at the view's middle.

**FR-008 Limits of zoom** (Must; the failure path of FR-007)
If the scale is already the whole world's or 32 times that, then InkEpoch
shall leave the map as it is and draw that button in grey.
Acceptance: on the whole world, − is grey and a tap on it changes nothing.

**FR-009 Drag** (Must)
When a finger or pen lifts at least 40 pixels from where it touched the map,
InkEpoch shall move the map by that distance, stopping at the world's edge.
Acceptance: a drag of 300 pixels to the left moves Rome 300 pixels to the left.

**FR-010 Whole world** (Must)
When the reader taps World, InkEpoch shall show the whole world in the year
shown.
Acceptance: from any view the result matches the golden image of that year.

**FR-011 Map credit** (Must)
InkEpoch shall say on the page where the borders come from, their licence, that
they are simplified, where the coasts come from and that they are today's.
Acceptance: inspection of the golden images.

#### Time

**FR-012 Earlier and later** (Must)
When the reader taps an arrow beside the year, InkEpoch shall show the
nearest year of change in that direction in which the map within the view
differs.
Acceptance: with the view on Italy, a change in China alone is passed over.

**FR-013 No further change** (Must; the failure path of FR-012)
If nothing within the view changes in that direction, then InkEpoch shall
stay on the year shown and draw that arrow in grey.
Acceptance: in 2024 the later arrow is grey.

**FR-014 Timeline** (Must)
When the reader taps the timeline, InkEpoch shall show the year at that
point, keeping the view. The timeline gives equal widths to the spans between
3400 BCE, 1000 BCE, 1 CE, 500, 1000, 1500, 1800 and 2024.
A tap within 14 pixels of one of those marks counts as on it.
Acceptance: a tap on the mark for 1500 shows 1500; no tap gives a year 0.

**FR-015 Go to a year** (Must)
When the reader taps Year, InkEpoch shall show a number pad with BCE and CE
and show the map of the year entered.
Acceptance: 3, 2, 3, BCE shows 323 BCE.

**FR-035 Year out of range** (Must; the failure path of FR-015)
If the year entered is 0, before 3400 BCE or after 2024 CE, then InkEpoch
shall stay on the number pad and say which years it holds.
Acceptance: 5000 BCE shows "The atlas runs from 3400 BCE to 2024 CE."

#### A place

**FR-016 Card of a state** (Must)
When the reader taps a state on the map, InkEpoch shall draw a mark at the
place, a heavy line around the state and a card with its colour, its name, the
first and last years it is recorded and two buttons: "Read about it" and "This
place over time".
Acceptance: Rome in 117 CE gives "Roman Empire, 31 BCE to 394 CE".

**FR-017 Card of unrecorded land** (Must)
If the place tapped is unrecorded land, then InkEpoch shall show a card
saying "Nothing recorded here", the year shown beneath it and "This place over
time".
Acceptance: Mexico City in 1914 gives that card.

**FR-018 Closing the card** (Must)
When the reader taps the card's cross or the sea, InkEpoch shall take the
card and the mark away.
Acceptance: the map is then as before the first tap.

**FR-019 Card kept through time** (Must)
When the year changes while a card is showing, InkEpoch shall show the card
for the same place in the new year.
Acceptance: Rome's card in 117 CE becomes the Papal States' in 1600.

**FR-020 This place over time** (Must)
When the reader taps "This place over time", InkEpoch shall list in order
every state recorded at the place with its years, joining records of one state
that follow on; each gap is listed as "nothing recorded". A tap on a line shows the
map of that line's first year with the place in the middle.
Acceptance: Rome's list holds the Roman Republic from 337 to 32 BCE, then the
Roman Empire from 31 BCE to 394 CE.

#### Reading

**FR-021 Read about a state** (Must)
When the reader taps "Read about it", InkEpoch shall show the Wikipedia
article the source names for that state in the year shown, in the reader
CurioVault uses, with its credits at the end.
Acceptance: the Roman Empire's opens at its first page; Back returns to the map
with the card showing.

**FR-022 Article kept** (Must)
When an article has been fetched, InkEpoch shall keep it with its pictures.
Acceptance: it opens again with the network off.

**FR-023 Article that cannot be fetched** (Must; the failure path of FR-021)
If an article is not kept and cannot be fetched, then InkEpoch shall say on
the card that Wi-Fi is needed to read it the first time.
Acceptance: with the network off, the card says so and the map stays.

**FR-036 Article Wikipedia does not give** (Must; the other failure path of
FR-021)
If Wikipedia answers that it is busy or has no such article, then InkEpoch
shall say which on the card.
Acceptance: a refusal says "Wikipedia is busy; try again later".

#### Comparing

**FR-024 Compare** (Must)
When the reader taps Compare and enters a second year, InkEpoch shall show
the maps of both years in the same view, the earlier first: side by side in
landscape, one above the other in portrait, each under its year.
Acceptance: golden images of 1 CE and 500 CE in both layouts; the two maps have
one scale and one middle.

**FR-025 Moving two maps** (Must)
While two maps are showing, InkEpoch shall apply each zoom, drag and tap to
both and change a map's year by the arrows beside that year.
Acceptance: + doubles both maps; the arrow of the second leaves the first's
year.

**FR-026 The same year twice** (Must; the failure path of FR-024)
If the second year is the year shown, then InkEpoch shall stay on the number
pad and say that it is the year already showing.
Acceptance: 117 CE entered from 117 CE shows the words.

#### Finding again

**FR-027 Find** (Must)
When the reader enters letters on the Find screen, InkEpoch shall list the
states with a word starting with them, whatever their accents, each with its
years.
Acceptance: "fran" lists the Kingdom of France; "dai" lists Đại Việt.

**FR-028 Nothing found** (Must; the failure path of FR-027)
If no state matches, then InkEpoch shall say so and keep the letters.
Acceptance: "zzz" shows "No state has a word starting with zzz."

**FR-029 Show a found state** (Must)
When the reader taps a state in the list, InkEpoch shall show the map of the
year in which it was largest, with the whole of it in view and its card showing.
Acceptance: the Mongol Empire opens with all of it on the map.

**FR-030 Bookmarks** (Must)
InkEpoch shall list the bookmarks, the latest first, each with its year and
the largest state in its view, offer "Keep this map" above them and a cross on
each that removes it; a tap on one shows that year and view.
Acceptance: a bookmark is there after a restart and shows the same map.

**FR-031 Bookmark not saved** (Must; the failure path of FR-030)
If a bookmark cannot be saved, then InkEpoch shall say so on the screen and
log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-032 Where the reader left off** (Must)
When InkEpoch starts, it shall show the year and view last shown, else the
whole world in 1279.
Acceptance: close on Italy in 1500, open on Italy in 1500.

**FR-033 Corner menu** (Must)
InkEpoch shall offer in the shared corner menu: About, Licence, Close
InkEpoch and Back. About credits Cliopatria and Natural Earth.
Acceptance: Close returns to the tablet's interface.

#### Turning

**FR-034 Layout follows the tablet** (Must)
When AppLoad reports a rotation, InkEpoch shall draw whatever is showing
again in the landscape layout for codes 1 and 2 and in the portrait layout for
codes 0 and 3, keeping the year, the view's middle and scale, the card and an
article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control
of the new layout.

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds for each of the 12 maps timed in 2.3; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | The map shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; an article's pictures keep their own | A test over the theme, as InkBoard's |
| NFR-COLOUR-002 | Text on a colour is black with a white edge; a sign on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: every border is a black line and every state gives its name when tapped | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | No text is smaller than 52 px except names on the map, the timeline's years, the tagline, the World button and credits, never below 30 px | A test over the size table |
| NFR-SHAPE-001 | Neighbours that share a border in the source share it on the map, with no gap or overlap made by the simplifying | A test over the packed borders |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for, at CurioVault's pace and limits | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request; review of every request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that the borders are right. They are one research project's account,
drawn for maps of the world or a continent. Where historians disagree the atlas
shows that account alone and About says so.

### 3.3 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.4 Data requirements

- **Borders:** the 11,504 records of single states. Records that group others are
  left out, since their members cover the same land. A record starting in a year
  0 starts in 1 CE; one ending there ends in 1 BCE.
- **Map shape:** longitude and latitude at a fixed ratio of 0.8 on the whole
  world, the ratio of the middle latitude when zoomed in. The Antarctic south of
  60° S is left off the whole world.
- **Coasts:** Natural Earth's land at 1:50 million beneath the states, its
  larger lakes over them.
- **State kept on the tablet:** the last year and view, bookmarks and articles.
  Kept articles stay until the reader deletes them, as DEVELOPMENT.md shows;
  there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Cliopatria's borders are CC BY 4.0: the atlas
credits it, gives the licence's address and says the borders are simplified (FR-011,
FR-033). Natural Earth is in the public domain. Wikipedia's words are CC BY-SA
4.0; pictures carry their own licences. NOTICE.md says what the GPL covers and names
Cliopatria's authors. Tests use sample states and text.

### 4.2 Localisation

English only. Names of states are written as the source has them.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a border or a name
that is wrong in the source. The atlas names its source on the map so that an
error can be reported there; a newer version of the source comes with a new
version of the app.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Historical Basemaps, 54 dated maps | Cliopatria, spans of years | Dates, licence and errors: see 2.3 |
| QML front end with a separate back end | One Go program on the shared module | The way the other three apps already work on this tablet |
| SQLite database and data packs | Borders built into the app | They are 1.15 MB and load in under half a second |
| Ivory paper, ochre, burgundy, sage and slate | White paper and pure colours | Muted shades read as grey on this panel (InkBoard NFR-COLOUR-002) |
| Eight modes | One atlas with reading, comparing and finding | See 1.3 |
| Nearest earlier map shown for a missing year | Not needed | Every record carries its years; a gap is shown as unrecorded |

## Appendix B: Open questions

None beyond the assumptions in 2.5.

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal`
unless they start with `cmd` or `tests`; the golden images are those of
`cmd/screenshot`: `TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `domain`: `TestTheMapOfAYear`; `infrastructure/borders`: `TestTheRequirementsExamples` |
| FR-002 | `ui/paint`: `TestTheMapsColours`; `infrastructure/borders`: `TestTheRequirementsExamples`; the golden images |
| FR-003 | `infrastructure/sources`: `TestTheColoursBuiltIn` |
| FR-004 | the shared `ui/plot`: `TestWhereANameGoes`, `TestNamesAreWritten`; the golden images |
| FR-005, FR-011 | `ui/paint`: `TestEveryWordFitsItsPlace`; the golden images |
| FR-006 | `ui/app`: `TestAPlace`; `infrastructure/borders`: `TestTheRequirementsExamples` |
| FR-007, FR-008, FR-010 | `domain`: `TestTheWholeWorld`; the shared `geography`: `TestZoom`; `application`: `TestMovingOverTheMap`; `ui/app`: `TestTheMapMoves` |
| FR-009 | the shared `geography`: `TestDrag`, `TestAViewIsHeldWithinItsExtent`; `ui/app`: `TestTheMapMoves`, `TestASlidingFingerTaps`; the shared `TestALiftIsPairedWithItsTouch` |
| FR-012, FR-013 | `domain`: `TestTheNearestChangeInView`; `application`: `TestMovingThroughTime`; `ui/app`: `TestGoingToAnotherYear` |
| FR-014 | `domain`: `TestTheTimeline`; `ui/layout`: `TestTheTimeline` |
| FR-015, FR-035 | `domain`: `TestAYearEntered`; `application`: `TestTheNumberPad`; `ui/app`: `TestGoingToAnotherYear` |
| FR-016 to FR-019 | `application`: `TestTheCard`; `ui/app`: `TestAPlace`; the golden images |
| FR-020 | `domain`: `TestAPlaceOverTime`; `application`: `TestThePlacesList`; `ui/app`: `TestAPlace` |
| FR-021, FR-022 | `application`: `TestAStatesArticle`; `ui/app`: `TestReadingAboutAState`; the shared `reading` and `library` tests |
| FR-023, FR-036 | `ui/app`: `TestAnArticleThatCannotBeHad` |
| FR-024 to FR-026 | `application`: `TestComparing`; `ui/app`: `TestComparing`; the golden images |
| FR-027 to FR-029 | `domain`: `TestFind`, `TestAStateAsAWhole`; the shared `geography`: `TestALandIsShownWhole`; `application`: `TestFindingAState`; `ui/app`: `TestFinding` |
| FR-030 to FR-032 | `application`: `TestBookmarks`, `TestTheDeskOpensAsItWasLeft`; `ui/app`: `TestBookmarks` |
| FR-033 | `ui/app`: `TestTheMenu`, `TestBookmarks` |
| FR-034 | `ui/app`: `TestTurning`, `TestReadingAboutAState` |
| NFR-SPEED-001 | `tests/speed`: `BenchmarkMaps`, run on the tablet: 0.20 to 1.26 seconds |
| NFR-START-001 | `tests/speed`: `BenchmarkLoad`, run on the tablet: up to 0.46 seconds before the first map is drawn |
| NFR-COLOUR-001, NFR-COLOUR-002 | `ui/theme`: `TestOnlyPureHuesAndGreys`; the shared `theme` tests |
| NFR-COLOUR-003 | the shared `TestTheRefreshModeMessages` |
| NFR-COLOUR-004 | review of the golden images |
| NFR-LEGIBLE-001 | `ui/layout`: `TestNoTextIsTooSmall` |
| NFR-SHAPE-001 | `infrastructure/borders`: `TestTheBordersDoNotOverlap`; `infrastructure/sources`: `TestTheSourcesBecomeAnAtlas` |
| NFR-NET-001 | `ui/app`: `TestReadingAboutAState`; the shared `pace` tests |
| NFR-AWAKE-001 | `ui/app`: `TestReadingAboutAState`, `TestAnArticleComesLate`; the shared `awake` tests |
| NFR-PRIV-001 | the root's `TestTheAppNamesItselfAndItsPage` |
| NFR-DATA-001, NFR-LOG-001 | the shared `atomic` and `runtime` tests |
| C-6 | `tests/structural`: `TestTheTreeKeepsEveryInvariant` |
| C-7 | `infrastructure/sources`: `TestABadSourceIsRefused`; `infrastructure/borders`: `TestTheBordersBuiltIn` |

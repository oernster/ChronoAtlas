# InkEpoch

![The world in 1279 in landscape: the Mongol Empire from China to Hungary, other states in pure colours, unrecorded land in grey, a timeline beneath](cmd/screenshot/testdata/inkepoch-world-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](cmd/screenshot/testdata/inkepoch-world-portrait.png).
A tap opens [a state's card](cmd/screenshot/testdata/inkepoch-place-landscape.png);
two years can be [compared](cmd/screenshot/testdata/inkepoch-compare-landscape.png).*

A historical atlas for the reMarkable Paper Pro. It shows who held which land in
any year from 3400 BCE to 2024 and moves through place and time with a tap. The
maps are built in, so they need no network.

> **Commercial licences available.** InkEpoch is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the borders and Wikipedia's
> articles keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
likes to wander through history on a map.

## Who it is not for

- An unmodified tablet.
- Anyone who needs the borders to be right. They are one research project's
  account, drawn for maps of the world or a continent. Historians disagree about
  many of them.
- Anyone looking for cities, battles, trade routes or old maps: it has none.

## What it does

- **Any year:** step to the next change in the part of the world on screen, tap
  the timeline or enter a year.
- **Any place:** zoom to 32 times the whole world, drag the map and tap a state
  for its name and years.
- **This place over time** lists everyone recorded as holding the place tapped.
- **Read about it** opens the state's Wikipedia article with its pictures. It
  needs Wi-Fi the first time; after that it is kept on the tablet.
- **Compare** shows two years together, in one view.
- **Find** lists states by the first letters of any word in their names.
- **Bookmarks** keep a map to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Land with nothing recorded is grey. That means the source says nothing about it,
not that nobody lived there: Africa and the Americas are thin before 1500.

It asks for no account and uses no AI. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Borders | [Cliopatria](https://github.com/Seshat-Global-History-Databank/cliopatria) 0.2.2: 11,504 records of 1,551 states |
| Coasts and lakes | [Natural Earth](https://www.naturalearthdata.com) 5.1.2, 1:50 million |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

Build it and copy it to the tablet over SSH; then start InkEpoch from
AppLoad. In outline:

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Prepare the tablet with
   [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md):
   developer mode, SSH, then xovi and AppLoad.
3. Clone this repository and run its build and deploy scripts. The shared module
   is fetched beside it automatically the first time.

With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkEpoch.git
```

```powershell
Set-Location InkEpoch
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkEpoch.git
cd InkEpoch
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad does not come back until xovi is set
up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Supporting the project

InkEpoch is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to InkEpoch" width="120"></a>

## Licence

© Oliver Ernster. InkEpoch's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence for my own code is also
available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The borders are Cliopatria's, by the Seshat project, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). They are simplified
here: every corner is put on a grid of 0.02 degrees and records that only group
others are left out. They are described in
<https://doi.org/10.1038/s41597-025-04516-9>. Natural Earth's coasts are in the
public domain.

The build also takes in `golang.org/x` libraries (BSD 3-Clause) and the DejaVu
fonts, whose
[licence](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt)
travels with them in reMarkablePro-common. Each keeps its own terms.

[NOTICE.md](NOTICE.md) says what each licence covers and names Cliopatria's authors.

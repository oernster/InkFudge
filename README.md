# InkFudge

The sweet science of confectionery, for the eInk reMarkable Paper Pro device

![The front page in landscape: the sweet of the day beside the twelve subjects](docs/inkfudge-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/inkfudge-front-portrait.png).*

It tells why a pan of sugar, milk and butter turns to smooth fudge, to crumbling tablet or to grit. It follows sugar from
the field to the pan, shows what heat, height and beating do to a syrup, sets fudge beside its relatives round the world and
lets old books give their own recipes. Everything but the full articles is built in, so that part needs no network.

> **Commercial licences available.** InkFudge is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
makes sweets, eats them or wonders how a syrup becomes one. A tin of condensed milk is as welcome as a copper pan.

![A log of temperatures in landscape: a curve through eleven readings, up to 114.5 degrees Celsius and down again, over three stages of boiled sugar](docs/inkfudge-mine-log-landscape.png)

*My batches, with entries made up for the picture.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants advice on health or on how much sugar to eat: the app gives none.
- Anyone who needs to know that a food is safe to keep or free of an allergen: the app never says so.
- Anyone who wants to choose what to buy or where to buy it.
- Anyone who wants to be told how a batch will turn out: its laboratory does arithmetic and foretells no texture.

## What it does

- **World:** 33 traditions on a map and in a list; the harvests of sugar cane and beet, country by country, from 1961 to 2024.
- **Sweets:** 72 of them in three classes: 28 fudges, 21 close kin and 23 others. Any two stand side by side.
- **Ingredients:** 59 in six groups, with what 100 g of many of them holds.
- **Sugar:** how much dissolves, how a syrup boils and what inverting does, from tables that measured it.
- **Crystals:** one fondant beaten at four temperatures, one fudge cooked to eight, how fast a crystal grows and what stops the
  grain.
- **Heat:** from pan to tray, the stages of boiled sugar as eight sources give them, boiling on a mountain, how pans carry
  heat.
- **Science:** 12 principles in six groups and 18 molecules.
- **Workshop:** 16 ways of making, 23 tools and 12 things that go wrong. Wherever sugar is boiled the page warns of burns in the words
  of a health service.
- **Recipes:** 159 as their sources print them: 28 of today, 118 from old books and 13 early witnesses that are shown as history.
- **History:** 96 dated moments, 30 people and 7 patents. 16 of the moments are of slavery and labour, told plainly. No recipe is called the first.
- **Laboratory:** a recipe made more or less, the make-up of a mix, the boiling point of a syrup, boiling on a mountain, yield,
  cutting a tray and temperature.
- **My batches:** a diary of your own. Write down what you made by hand or by keys: the pan, the heat, the room, a log of temperatures
  beside the stages of a book, how it set and what to do next time. Make a batch again with one thing changed and see what else differed.
  Keep your own recipes, what a batch cost and two or three side by side. A log can come from a CSV file. One button writes a copy of it
  all on the tablet; it can be brought in again.
- **Sweet of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source gives is
written "not known". A study's figures are those of its own pan, not of yours. A recipe in cups stays in cups: a volume is never
turned into a weight. InkFudge does not hold every sweet, recipe or tradition.

What you write in My batches is yours: InkFudge marks it so, does not check it and keeps it until you delete it. A copy of it
holds no page of Notes. One batch beside another proves little; the page says so.

It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; old cookery books; public bodies |
| Recipes | [Wikibooks](https://en.wikibooks.org); old books of [Project Gutenberg](https://www.gutenberg.org) and the [Internet Archive](https://archive.org) |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Sugar and syrup | Circular C440 of the National Bureau of Standards (1942); open papers |
| Boiling water, height | [IAPWS](https://iapws.org); the U.S. Standard Atmosphere, 1976 |
| Food tables | USDA FoodData Central, SR Legacy; McCance and Widdowson's Composition of Foods, 2021 |
| First aid for burns | the website of the National Health Service |
| Molecules | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org) and an open paper. [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkFudge/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkFudge and press Install.
4. Open AppLoad on the tablet and start InkFudge.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkFudge.git
Set-Location InkFudge
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkFudge.git
cd InkFudge
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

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
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkFudge takes about 42 MB. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkFudge is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkFudge" width="120"></a>

## Licence

© Oliver Ernster. InkFudge's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.

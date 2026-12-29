# InkFudge: Requirements

Written on 2026-12-28 from the user's plan of the same day. No page is built before its drawings are approved.

## 1. Introduction

### 1.1 Purpose

The sweet science of confectionery, for the reMarkable Paper Pro. It tells why a pan of sugar, milk and butter turns to smooth
fudge, to crumbling tablet or to grit. It follows sugar from the cane to the pan, shows what heat, height and beating do to a
syrup, sets fudge beside its relatives round the world and lets old books give their own recipes. A small laboratory lets the
reader work the figures. Each statement says who makes it. Everything but the full articles is built in, so that part needs no
network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Two phases. **Both are in scope.** Each phase ends in a release; work on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | World, Sweets, Ingredients, Sugar, Crystals, Heat, Science, Workshop, Recipes, History, Laboratory (recipe scaler, make-up of a mix, boiling point of a syrup, boiling by pressure and height, yield, cutting a tray, temperature), handwritten notes, a sweet of the day |
| 2 | 1.1.0 | My batches: the reader's own recipes and batches, a log of temperatures, comparing batches, one change at a time, what a batch cost; a copy of it all out and in |

Won't this time:

- Newer figures by download: newer figures come with a new version of the app.
- Readings straight from a thermometer: the reader writes them in; phase 2 also takes them from a CSV file.
- Volumes turned into masses: a source would have to give the density of each ingredient.
- A list of what was read lately: Bookmarks serve that.
- Links to InkBrew or InkCacao: neither of them has to be there.

Out of scope (decided, not deferred):

- What to buy, where to buy it, what it costs in a shop.
- Pages about makers of today; a maker enters through history alone.
- Advice on health or on how much sugar to eat; a tally of what the reader ate.
- How long a sweet keeps or that it is safe to eat, unless a food safety authority says it.
- Saying that anything is free of an allergen.
- Predicting a crystal's size, a set or a texture.
- Recipes made without sugar or without milk by swapping ingredients.
- Asking where the reader is: height and pressure are entered by hand.
- Text written or summarised by AI.
- Animation, sound, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the app, with a tile of its own on the front page |
| Label | What stands behind what is showing: Sources (words and figures of a named source), Measured (values a named study or table published), Worked out (the app's own arithmetic) or Schematic (a drawing that explains, not to scale) |
| Sweet | One entry of the catalogue, in one of three classes |
| Fudge | A sweet of sugar boiled with milk, cream or butter, cooled and beaten so that it sets in fine crystals; also those that set by chocolate or condensed milk, which say so |
| Related crystalline sweet | A sweet that sets in sugar crystals or by milk cooked thick, by another road, such as Scottish tablet, fondant or barfi |
| Other sweet | A sweet that is not crystalline or whose relation is one of ingredients alone, such as caramel or toffee |
| Syrup | Sugar dissolved in water, as boiled |
| Stage | A name cooks give a boiled syrup by how a drop of it behaves in cold water |
| Saturated | Holding all the sugar that dissolves at that temperature |
| Supersaturated | Holding more than that; counted in two ways, each chart says which |
| Seed | A crystal on which others grow |
| Boiling point rise | How far above water a syrup boils |
| Water activity | How free the water in a food is, from 0 to 1; it is not its water content |
| Harvest | Sugar cane or sugar beet grown in a country in a year, in tonnes, as FAO gives it |
| Flag | FAO's word for where one figure comes from: official, estimated, worked out by FAO, from another body or missing |
| Recipe | Amounts and steps as one source gives them |
| Measurement | One value a study or a table printed, with its unit and its conditions |
| Moment | One dated event, each with its sort |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- National Bureau of Standards, Circular C440, 1942: the properties of sugar solutions
- IAPWS, the pressure at which water boils; U.S. Standard Atmosphere, 1976
- FAO, FAOSTAT, crops and livestock products
- InkBrew: REQUIREMENTS.md, the nearest app in shape; its pages for World, History, studies, recipes and the laboratory move to
  the shared code for this app
- InkMatter: REQUIREMENTS.md (phases, boiling water)
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A tin of condensed milk in a microwave oven is as welcome as a copper pan.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in
RGB565, taps in surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within
seconds of the last touch and every program on it stands still until it wakes; the shared `awake` package holds it awake
while a program asks.

The sources, measured on a computer on 2026-12-28:

| Source | What it gives | Measured |
|---|---|---|
| Wikipedia, Wikibooks | Sweets, ingredients, tools, methods | 72 sweets (28 fudges, 4 that set by chocolate or condensed milk, 21 related crystalline sweets, 19 others), 59 ingredients, 23 tools and machines, 16 methods, 12 faults |
| Wikibooks, old cookery books | Recipes | 159 with their temperatures and times as printed: 28 of today, 118 of old books, 13 early witnesses that are shown as history |
| Wikipedia, old books, patents of the United States | History | 96 moments, 16 of them on slavery and labour; 30 people; 33 traditions by country; 7 patents |
| FAOSTAT | Harvests of cane and beet | 1961 to 2024; cane in 114 countries, beet in 72 |
| National Bureau of Standards, 1942 | Sugar that dissolves, boiling point rise, speed of growth of a crystal | 0 to 100 °C; up to 90% sugar, 19.27 °C above water; six temperatures |
| Open papers | Fondant beaten at four temperatures, one fudge cooked to eight, caramel, inversion, water activity | One of the papers, on fudge, is a preprint |
| Seven old cookery books, Wikipedia | Names and temperatures of the stages | 1884 to 1920, one with no year; "crack" runs from 252 to 315 °F |
| National food tables | What is in the ingredients | Counted when the data are made |

No measured curve of a fudge cooling and being beaten was found under a free licence, nor a crystal size for a fudge whose
recipe is known. Sources disagree on how much sugar a boiling syrup holds: the table of 1942 has 86.9% at 115.2 °C, a paper of
2026 takes it at 120 °C. The earliest recipe called fudge that was found is of 1891; it is not called the first.

The counts are those of what is built in; a test holds the app to them.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkFudge"; its folder is
  `/home/root/xovi/exthome/appload/inkfudge`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a
  piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the
  sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one
  another.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The pages InkBrew built for World, History, studies, recipes and the laboratory can move to the shared code without changing how InkBrew looks | InkBrew's golden images | Before the first page of InkFudge is built |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkFudge shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows eleven tiles; 1.1.0 shows twelve, My batches among them.

**FR-002 Label of a page** (Must, phase 1)
InkFudge shall show on every subject's page the word Sources, Measured, Worked out or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkFudge shall name on every subject's page the source of its figures, words and pictures with their licence; a photograph
also names its maker.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkFudge shall show the subject's sources, their versions and
licences, what they leave out and the day they were read.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkFudge shall write "not known" in its place.
Acceptance: a country with no figure for cane in the chosen year shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkFudge shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes
it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkFudge shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkFudge shall draw whatever is showing again in the landscape layout for codes 1 and 2
and in the portrait layout for codes 0 and 3, keeping the choices, the stage, the settings of an experiment and an
article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkFudge starts, it shall show the front page. When the reader taps a tile, InkFudge shall show the page that subject
opens on. Until it is closed, the choices made and the settings of each experiment stay as they were left.
Acceptance: set the height to 2000 m, go to the front page, open the experiment: it is still 2000.

**FR-010 Corner menu** (Must, phase 1)
InkFudge shall offer in the shared corner menu, which opens over the page showing: Back, About these figures, About,
Licence and Close InkFudge.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkFudge shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is
recorded.
Acceptance: a test compares every built-in sentence with its recorded source.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkFudge shall show the Wikipedia article of what is showing in the shared reader
(its credits at the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkFudge shall say on the page whether Wi-Fi is needed, Wikipedia is
busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkFudge shall list what matches: a word of a name starting with them,
another name it goes by or its name in its own language. Accents count for nothing.
Acceptance: "tablet" lists Scottish tablet; "penuche" and "panocha" list penuche; "candy thermometer" lists the sugar thermometer.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkFudge shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkFudge shall open the shared notebook for it; everything written
is listed from Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on a recipe is there after a restart; the list of sweets has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkFudge shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkFudge shall show everything in English but proper names. A sweet or a tradition may also show its name in its own language beside the English one.
Acceptance: everything listed has an English name; no picture's own words are in another language but a maker's name.

**FR-019 Sweet of the day** (Must, phase 1)
InkFudge shall show on the front page one sweet, ingredient, tool or tradition that has a photograph. It shall be the same one
all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same one on every start; none comes twice before each has come once.

**FR-020 No picture held** (Must, phase 1)
If no free photograph or drawing of a thing is held, then InkFudge shall lay the page out without a place for one.
Acceptance: a test finds no empty box on any page.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no recipe, mechanism, measurement or article, then InkFudge shall show no button for it.
Acceptance: a test finds something behind every button of every page.

### 3.2 Phase 1: World

**FR-022 The map of sweets** (Must)
World shall open on a map of the world with each country filled that has a tradition held, by the class of its sweets, told apart
by hue and by pattern, with the key on the page. A tap on a country opens it.
Acceptance: Scotland's tablet stands as a related crystalline sweet; India's barfi stands as close kin.

**FR-023 Told of is not invented** (Must)
InkFudge shall say on the map that a filled country has a tradition a source tells of, not that the sweet was invented there.
Acceptance: inspection of the golden images.

**FR-024 Where sugar grows** (Must)
InkFudge shall show a second map with the harvest of cane or of beet of a chosen year from 1961 to the last year held in five steps; it shall show
the same as a list with each figure's flag where it is not official.
Acceptance: Brazil stands first for cane in 2024 and India in 1961; Russia's beet of 2024 shows that FAO worked it out.

**FR-025 One country** (Must)
InkFudge shall show for a country its sweets with their class, its harvests of cane and beet through time as a chart and its moments, each
of which a tap opens.
Acceptance: Mexico leads to panochitas de leche of 1836.

**FR-026 Never added up twice** (Must)
InkFudge shall show China as the mainland alone and shall never add FAO's several rows for China.
Acceptance: the world's harvest equals FAO's own row.

### 3.3 Phase 1: Sweets

**FR-030 The catalogue** (Must)
Sweets shall show its entries in three groups by class, with a sentence that says what each class means; the reader may choose a texture or
a way of making.
Acceptance: each entry stands in one group; a sweet that sets by chocolate or condensed milk says so in its class.

**FR-031 One sweet** (Must)
InkFudge shall show for a sweet its photograph, its names, its words, class, texture, way of making, country and recipes; what no source
tells of reads "not known".
Acceptance: a sweet with no recipe shows no button for one.

**FR-032 Two side by side** (Must)
When the reader chooses two sweets, InkFudge shall show their class, ingredients, texture, way of making and heat side by side; what one of
them lacks reads "not known".
Acceptance: fudge beside Scottish tablet names the difference in crystals in a source's words.

**FR-033 Where sources differ** (Must)
Where two sources say different things, InkFudge shall show both, each with its source.
Acceptance: Scottish tablet shows that the books of 1791 and 1828 have no milk beside the sentence that names cream.

### 3.4 Phase 1: Ingredients

**FR-035 The ingredients** (Must)
Ingredients shall show its entries in six groups: sugars, syrups, milk and cream, butter and chocolate, nuts and fruit, flavours and salt.
Acceptance: each stands in one group.

**FR-036 One ingredient** (Must)
InkFudge shall show for an ingredient its photograph, its words, the sweets that use it and its water, sugars, fat and protein as one bar
with the name of its food table; the rest and what the table does not give are left white and said to be so.
Acceptance: golden syrup and honey show different sugars; an ingredient with no row in a table shows no bar.

### 3.5 Phase 1: Sugar

**FR-040 How much dissolves** (Must)
Sugar shall open on a chart of how much sugar dissolves against temperature, from 0 to 100 °C, with its unit in words: grams in 100 g of
water or the share of the syrup.
Acceptance: the points equal the table of 1942; the page names it.

**FR-041 The boiling syrup** (Must)
InkFudge shall chart how far above water a syrup boils against how much sugar it holds, as far as 90%; it shall say that milk, butter and glucose are
not in it.
Acceptance: nothing is drawn beyond 90% or 19.27 °C.

**FR-042 The stages** (Must)
InkFudge shall show the stages of boiled sugar as each of the old books and Wikipedia gives them, one row for each book on one scale of
temperature, in °C with the °F of the book.
Acceptance: "crack" is shown to run from 252 to 315 °F; no single table of stages is given as the right one.

**FR-043 One stage** (Must)
InkFudge shall show for a stage what a drop does in cold water in a source's words, every book's temperature and the sweets that are boiled to it.
Acceptance: soft ball leads to fudge.

### 3.6 Phase 1: Crystals

**FR-045 Many small or few large** (Must)
Crystals shall open on the crystals of one fondant beaten at four temperatures, drawn to one scale by their measured size, with what makes them small
or large in the words of a source.
Acceptance: a crystal of 34 µm is drawn twice as wide as one of 17 µm.

**FR-046 Beaten at four temperatures** (Must)
InkFudge shall show the four photographs of fondant under the microscope with the measured size of its crystals and the temperature at which each was
beaten; it shall write whether a size is a radius or a width.
Acceptance: the figures equal the paper's; the page calls them radii.

**FR-047 One fudge, eight temperatures** (Must)
InkFudge shall show one measured fudge as it was cooked to eight temperatures, one at a time, with what it did under the press: flows, gives way or
breaks; it shall say that the study is a preprint and that the shares of crystal are its authors' estimates.
Acceptance: at 108 °C it flows; from 118 °C it breaks.

**FR-048 How fast a crystal grows** (Must)
InkFudge shall chart the measured speed of growth at six temperatures and say for which syrup it was measured.
Acceptance: the points equal the source.

**FR-049 What stops the grain** (Must)
InkFudge shall tell what other sugars, fat, milk, stirring and a crystal on the wall of the pan do, each in the words of a source.
Acceptance: each of them that has no words is not there.

### 3.7 Phase 1: Heat

**FR-050 From pan to tray** (Must)
Heat shall open on a drawing marked Schematic of temperature against time for a cooked fudge: dissolving, boiling, the end point, cooling,
beating, setting; a tap on a part opens it.
Acceptance: the page says "drawn to explain; no measured curve was found".

**FR-051 Height and pressure** (Must)
InkFudge shall chart the temperature at which water boils against pressure and against height and say that the weather moves the pressure as well.
Acceptance: 99.97 °C at 101.325 kPa; the page names both formulas.

**FR-052 The pans** (Must)
InkFudge shall chart how well the metals of pans conduct heat, each with its alloy, its temperature and its source; a metal whose figure is not
cleared for use is left out.
Acceptance: copper stands above aluminium.

**FR-053 Reading a thermometer** (Must)
InkFudge shall tell how a thermometer is checked in boiling water in the words of a source and lead to the experiment for the reader's height.
Acceptance: the way leads there.

### 3.8 Phase 1: Science

**FR-055 The principles** (Must)
Science shall list the principles in six groups: sugars, crystals, heat, browning, milk and fat, water; each has one short line under its name.
Acceptance: each principle stands in one group; caramelising and Maillard browning stand apart.

**FR-056 One principle** (Must)
InkFudge shall show a principle's words, its formula where it has one with each letter explained and a drawing where one is made; it leads to the
experiment that shows it.
Acceptance: inversion leads to its measured values.

**FR-057 The molecules** (Must)
InkFudge shall draw the molecules of the sugars and flavours it holds from recorded positions of their atoms, with formula and molar mass.
Acceptance: sucrose has 12 carbon, 22 hydrogen and 11 oxygen atoms.

**FR-058 Free water is not water content** (Must)
InkFudge shall chart measured water activity against the water in a caramel and write that neither tells whether a food is safe.
Acceptance: inspection of the golden images.

### 3.9 Phase 1: Workshop

**FR-060 The workshop** (Must)
Workshop shall open on the ways of making, the tools and what goes wrong, side by side, each with a way to its whole list and one to hot sugar.
Acceptance: the numbers above them equal those a test counts in the data.

**FR-061 Hot sugar burns** (Must)
InkFudge shall show on the page of every recipe and way of making that boils sugar a warning that leads to the words of a health authority on burns
and their first aid, with the day that page was last looked over.
Acceptance: a test finds the warning on every such page.

**FR-062 A way of making** (Must)
InkFudge shall show for a way of making its words, its tools, its recipes and the science behind it; a way that sets by chocolate or by condensed
milk says that its texture does not come from sugar crystals alone.
Acceptance: inspection of the golden images.

**FR-063 When it goes wrong** (Must)
InkFudge shall show for a fault what its sources name as possible causes and what each advises for the next batch; it shall say "may be", never name one
cause as certain and never advise saving food that may have spoiled.
Acceptance: "grainy" leads to Crystals.

**FR-064 Stage by stage** (Should)
Where InkFudge holds a mechanism of a machine, it shall show it cut open and marked Schematic, its parts numbered and named, one stage at a time.
Acceptance: a test finds a name for every number and no part lying over another.

### 3.10 Phase 1: Recipes

**FR-065 The recipes** (Must)
Recipes shall list the recipes by sweet with source, year, the heat they are cooked to and the test they name; the reader may choose fudge, tablet,
others or old books.
Acceptance: every recipe of the data with no caution is in the list once.

**FR-066 One recipe** (Must)
InkFudge shall show a recipe's amounts and heat as printed, with °C worked out beside °F, its words and its source; it leads to the recipe scaler
with its amounts filled in.
Acceptance: a recipe in cups shows cups; the scaler offers it by batches, never by mass.

**FR-067 An old book is a witness** (Must)
InkFudge shall show with a recipe of an old book its book, year and page and say that it is shown as history, not as guidance for today's kitchen.
Acceptance: the fudge of 1891 names page 284 of its book.

**FR-068 Food that spoils** (Must; the failure path of FR-065)
If a recipe holds raw egg, then InkFudge shall show the words of a food safety authority on its page; if none is held for a danger, then InkFudge shall
leave the recipe out.
Acceptance: a test finds the words beside every such recipe.

### 3.11 Phase 1: History

**FR-070 Through time** (Must)
History shall open on the moments in order, each with its date as its source writes it, its sort and its place, below one line of time for each part of the
world; the reader may choose a part of the world or a sort. Marks with no room beside one another are drawn as one with their number.
Acceptance: "about" is written where the source writes it.

**FR-071 One moment** (Must)
InkFudge shall show a moment's date, place, sort, words and source; it leads to the sweet, the people and the country it is about. A contested claim says that
it is contested.
Acceptance: nine moments carry that word.

**FR-072 Who made it first?** (Must)
InkFudge shall show the early witnesses of fudge side by side, 1836, 1886, 1891, 1895 and 1896, each with its page or its source; it shall name none of them as
the first.
Acceptance: the page says that an earlier one may yet be found.

**FR-073 Tablet through time** (Must)
InkFudge shall show Scottish tablet in the books of 1791, 1828, 1903, 1904 and 1907 side by side with what is in each.
Acceptance: the two oldest have no milk; those of 1903 and 1904 have it.

**FR-074 What sugar cost** (Must)
InkFudge shall show moments of slavery, forced labour and land in the timeline and on a page of their own, in the words of their source.
Acceptance: all 16 are reached from that page.

**FR-075 The people** (Must)
InkFudge shall list the people in the order they lived and show for each a portrait where a sound one is held, dates, words and what they are joined to.
Acceptance: a person with no sound portrait has no empty place.

### 3.12 Phase 1: Laboratory

**FR-080 Every experiment** (Must)
InkFudge shall list the experiments and show on each its settings with their units, its result, a chart or a drawing, its formula, what it
takes for granted, its source and Start again; what it shows is labelled Worked out.
Acceptance: Start again gives the settings of the first start; 1.0.0 shows seven.

**FR-081 Limits of a setting** (Must; the failure path of FR-080)
If a step would take a setting past its limit, then InkFudge shall leave it at the limit and write the limit beside it.
Masses run from 0 to 10,000 g, a share of sugar from 0 to 90%, a height from 0 to 5000 m, a pressure from 50 to 110 kPa, a side of a
tray from 5 to 100 cm, rows and columns from 1 to 30, a temperature from -273.15 to 300 °C.
Acceptance: the mass a recipe makes never reaches 0.

**FR-082 Recipe scaler** (Must)
When the reader sets the mass a recipe makes and the mass wanted, InkFudge shall show every ingredient's new mass; it shall say that time does not grow with it
and that a deeper pan loses water more slowly.
Where a recipe is printed in cups and spoons, InkFudge shall offer it ½, 1½, 2 or 3 times over in the printed units and turn none of them
into a mass.
Acceptance: 450 g of sugar for 600 g becomes 1125 g for 1500 g. "2 cups" made 1½ times over reads "3 cups".

**FR-083 Make-up of a mix** (Must)
When the reader sets the masses of up to six ingredients, InkFudge shall show the share of water, sugars, fat and protein from the food table it names; an
ingredient with no figure adds to "not known", never to 0. It shall say that this is the mix before it is boiled.
Acceptance: the shares and "not known" add up to 100%.

**FR-084 Boiling point of a syrup** (Must)
When the reader sets the share of sugar, InkFudge shall show how far above water the syrup boils.
Acceptance: 400 g of sugar in 100 g of water gives 9.44 °C at 101.325 kPa.

**FR-085 Too much sugar** (Must; the failure path of FR-084)
If the share would pass 90%, then InkFudge shall leave it there and say that nothing was measured beyond it.
Acceptance: a test on both sides.

**FR-086 Boiling by pressure and height** (Must)
When the reader sets a height, a pressure or the temperature at which their own water boils, InkFudge shall show where water boils there and move a
recipe's end point: the syrup's rise above water shrinks with the pressure as equation 110 of NBS C440 gives it, so a plain subtraction is not
enough. It shall say that this is a guide for sugar and water; the page adds that the weather moves it too.
Acceptance: 2000 m gives 795.01 hPa; an end point of 114 °C moves to 106.7 °C.

**FR-087 Yield** (Must)
When the reader sets the mass before and after cooking, InkFudge shall show the share left and the mass lost; it shall say that some is lost on pan and spoon.
Acceptance: 1000 g and 780 g give 78% and 220 g.

**FR-088 More than went in** (Must; the failure path of FR-087)
If the mass after is more than the mass before, then InkFudge shall say so and give no share.
Acceptance: a test on both sides.

**FR-089 Cutting a tray** (Must)
When the reader sets the sides of a tray, its depth, the rows, the columns and the mass, InkFudge shall draw the cuts and show how many pieces there are, how large and
how heavy each is on average.
Acceptance: 20 cm by 20 cm in 8 by 8 and 800 g gives 64 pieces of 2.5 cm and 12.5 g.

**FR-090 Temperature** (Must)
When the reader sets a temperature, InkFudge shall show it in °C, K and °F.
Acceptance: 114 °C is 387.15 K and 237.2 °F; nothing goes below 0 K.

### 3.13 Phase 2: My batches

Each page is drawn in both layouts for the user's approval before it is built. FR-002 to FR-005, FR-011 to FR-021 hold for each.

**FR-091 My recipes** (Must, phase 2)
When the reader takes a copy of a recipe or starts one of their own, InkFudge shall keep it apart from those built in.
Acceptance: the built-in recipe is the same after its copy was changed.

**FR-092 A batch** (Must, phase 2)
When the reader writes down a batch, InkFudge shall keep it by hand first, by keys where wanted: the recipe as it was, pan, heat, room, height or pressure, mass
before and after, end point, warmth when beating began, how long it was beaten, grain, firmness, taste, stars if wanted, what to change next.
Acceptance: changing the recipe later leaves the batch as it was.

**FR-093 A log of temperatures** (Must, phase 2)
When the reader writes a time and a temperature, InkFudge shall chart them with the stages of a chosen book beside them; the reader may bring them in from a CSV file
that says its units.
Acceptance: the points equal those written.

**FR-094 Batches side by side** (Must, phase 2)
When the reader chooses two or three batches, InkFudge shall show them side by side with their logs on one chart; what one of them lacks reads "not written down". It
shall say that a few batches prove little.
Acceptance: a test with a batch that has only a name.

**FR-095 One change at a time** (Must, phase 2)
When the reader starts an experiment, InkFudge shall copy a batch and ask for the one thing that is changed; it shall list whatever else differs in the end.
Acceptance: a second difference is named.

**FR-096 What a batch cost** (Must, phase 2)
When the reader enters what an ingredient cost, InkFudge shall show the cost of the batch and of one piece; an unknown cost is named, never left out silently.
Acceptance: 0.5 kg at 2.00 a kg adds 1.00.

**FR-097 A copy out and in** (Must, phase 2)
When the reader asks for a copy, InkFudge shall write all entries as JSON and as CSV into one folder on the tablet and name it; when the reader brings a copy in, InkFudge
shall say what is new and what is already there before it adds anything.
Acceptance: a copy brought in twice adds nothing the second time.

**FR-098 A file that cannot be read** (Must, phase 2; the failure path of FR-093 and FR-097)
If a file is not whole or not of the form asked for, then InkFudge shall say so, name the place of the fault and change nothing.
Acceptance: a file cut short leaves the entries as they were.

**FR-099 Taking an entry away** (Must, phase 2)
When the reader asks to delete an entry, InkFudge shall ask first, naming it and what goes with it.
Acceptance: "No" leaves the file as it was.

**FR-100 An entry that cannot be saved** (Must, phase 2; the failure path of FR-091 to FR-096)
If an entry cannot be saved, then InkFudge shall say so and keep what was entered on the screen.
Acceptance: with the folder read-only, the words are shown.

### 3.14 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | A table of cases in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-GEOMETRY-001 | In every stage of a drawing no part lies over another by more than the width of a drawn line, unless the data names the pair | A test that steps each through its stages |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, lines in their dashes, parts carry numbers | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every sweet, recipe or tradition; that a study's figures are those of the reader's pan. Both are said in About these figures.

### 3.15 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.16 Data requirements

- **Countries:** traditions with their class; harvests of cane and beet by year, each with its flag.
- **Sweets, ingredients, tools, ways of making, faults, principles, people, moments:** a stable name, other names, words with their source
  and what each leads to.
- **Recipes:** amounts, heat and time as the source prints them, words, cautions; for an old book its year and its page.
- **Measurements:** the value as printed, its unit and conditions, whether it is measured, fitted or estimated.
- **Photographs:** each with its maker, its page and its licence.
- **State kept on the tablet:** bookmarks, notes, the settings of the experiments, the pens as last left and articles; from 1.1.0 the reader's own
  entries. They stay until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, recipes and articles, each from a recorded revision |
| National Bureau of Standards, Circular C440 | A work of the United States government with a worldwide right to reprint | Properties of sugar solutions |
| IAPWS; U.S. Standard Atmosphere, 1976 | May be published with IAPWS named; a work of the United States government | Boiling of water, pressure by height |
| Open papers | CC BY, paper by paper | Measurements and micrographs |
| FAOSTAT | CC BY 4.0 with terms of FAO's own, which the user agreed to (Q-1) | Harvests of cane and beet |
| National food tables | The terms of each, set out in NOTICE.md | What is in the ingredients |
| National Health Service | Open Government Licence v3.0 | First aid for burns |
| Old cookery books, patents of the United States | Out of copyright in the United States | Recipes, stages, drawings |
| PubChem | No restriction of its own | Positions of atoms |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

Left out until their terms are clear: the British "Fudge" with a tin of Swiss milk, the Gastronomica paper of 2023, figures of the National
Institute of Standards and Technology for stainless steel and an aluminium alloy.

InkFudge is not connected with any of them, nor with any maker of sweets; it uses no emblem of theirs.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Names in other languages keep their accents; those in
letters the type does not hold are written in Latin letters.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a burn from hot sugar: FR-061 answers it. The next is a formula taken for a promise: FR-041, FR-085 and FR-086 answer
that. The next is food that spoils: FR-068. The next is an allergen: the app never says that anything is free of one.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Caramel and copper accents | Pure colours on white | Muted shades read as grey on this panel |
| Ten sections with Discover and Reference | Eleven tiles on a front page with the sweet of the day; Find, Bookmarks and About these figures from every page | As the other apps |
| The journal in the first run of milestones | A release of its own, straight after | The encyclopaedia need not wait for it |
| Original summaries | Sentences of the sources, unchanged | No text written by AI |
| One table of sugar stages | Every book's own temperatures side by side | They disagree by as much as 63 °F |
| Fudge begins in America | The word took hold there; the method is in a Mexican book of 1836 | Both pages were read |
| A curve of cooling and beating | A drawing marked Schematic | No free measured curve was found |
| Pairings of flavours | Not offered | No free source of them was found |
| South African fudge, seaside fudge shops | Only what a source tells of | No free page was found |
| Volumes turned into masses | Not offered | It needs densities nobody gave |
| Pen notes where supported | Handwriting first | The pen is why people own this tablet |

## Appendix B: Open questions

| ID | Question | Who | By |
|---|---|---|---|
| Q-1 | FAO's own terms bar the use of its figures "for or in conjunction with the promotion of a commercial enterprise". The user agreed to them for InkBrew; do they hold for InkFudge as well? Answered: yes, the user approved the figures with the drawings on 28 December 2026. | The user | Answered |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `application`: `TestTheFrontPageAndFind`; `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-002 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-003 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens` |
| FR-004 | `application`: `TestTheFrontPageAndFind`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-005 | `application`: `TestEveryPageIsThere`, `TestNotKnownIsSaid`; `tests/fit`: `TestEveryPageFits` |
| FR-006 | `application/leaves`: `TestBookmarks` and the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-007 | `application/leaves`: `TestBookmarks`, in reMarkablePro-common |
| FR-008 | the `ui/atlas/loop` tests, in reMarkablePro-common; `tests/fit`: `TestEveryPageFits` in both layouts |
| FR-009 | `application`: `TestASettingStays` |
| FR-010 | `ui/atlas/loop`: `TestTheMenu`, in reMarkablePro-common |
| FR-011 | `cmd/packfudge`: `TestAGoodListPasses`, `TestEachPartFindsItsFault` |
| FR-012 | the `ui/atlas/loop` and `infrastructure/wikipedia` tests, in reMarkablePro-common |
| FR-013 | `ui/atlas/loop`: `TestArticlesThatDoNotCome`, in reMarkablePro-common |
| FR-014 | `application`: `TestTheFrontPageAndFind` |
| FR-015 | `tests/fit`: `TestEveryPageFits`; `ui/atlas/loop`: `TestFinding`, in reMarkablePro-common |
| FR-016 | `application`: `TestTheFrontPageAndFind`; `ui/atlas/loop`: `TestNotes`, in reMarkablePro-common |
| FR-017 | `ui/writing`: `TestInkThatCannotBeSaved`, in reMarkablePro-common |
| FR-018 | `application`: `TestEveryPageIsThere`; `cmd/packfudge`: `TestTheFontsHaveEveryLetter`; `tests/fit`: `TestEveryPageFits` |
| FR-019 | `application`: `TestTheSweetOfTheDay` |
| FR-020 | `application`: `TestEveryPageIsThere`; `tests/fit`: `TestEveryPageFits` |
| FR-021 | `application`: `TestEveryPageIsThere`, `TestThePagesThereAreNot`, `TestNoSuchPageOfMine` |
| FR-022 | `application`: `TestCountries` |
| FR-023 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-024 | `application`: `TestWhereSugarGrows` |
| FR-025 | `application`: `TestCountries` |
| FR-026 | `application`: `TestCountries` |
| FR-030 | `application`: `TestEachInOneGroup` |
| FR-031 | `application`: `TestTheRecipesAreReached` |
| FR-032 | `application`: `TestTwoSideBySide` |
| FR-033 | `application`: `TestWhereSourcesDiffer` |
| FR-035 | `application`: `TestEachInOneGroup` |
| FR-036 | `application`: `TestWhatIsInAnIngredient` |
| FR-040 | `application`: `TestMeasuredFigures` |
| FR-041 | `application`: `TestTheRiseEndsWhereItWasMeasured`; `domain/boiling`: `TestTheMostSugar` |
| FR-042 | `application`: `TestTheStages`; `domain/measured`: `TestBook` |
| FR-043 | `application`: `TestTheStages` |
| FR-045 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-046 | `application`: `TestMeasuredFigures` |
| FR-047 | `application`: `TestMeasuredFigures` |
| FR-048 | `application`: `TestMeasuredFigures` |
| FR-049 | `application`: `TestWaysAndWords` |
| FR-050 | `application`: `TestMeasuredFigures` |
| FR-051 | `application`: `TestMeasuredFigures`; `domain/boiling`: `TestTheFiguresOfTheRequirements` |
| FR-052 | `application`: `TestMeasuredFigures` |
| FR-053 | `application`: `TestTheStages` |
| FR-055 | `application`: `TestThePrinciples` |
| FR-056 | `application`: `TestWaysAndWords` |
| FR-057 | `application`: `TestSucrose` |
| FR-058 | `application`: `TestMeasuredFigures` |
| FR-060 | `application`: `TestTheDoorsOfTheWorkshop` |
| FR-061 | `application`: `TestTheWarnings` |
| FR-062 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-063 | `application`: `TestWaysAndWords` |
| FR-064 | not built in 1.0.0: no such drawings are held (Should) |
| FR-065 | `application`: `TestTheRecipesAreReached` |
| FR-066 | `application`: `TestARecipeIsAsPrinted` |
| FR-067 | `application`: `TestARecipeIsAsPrinted` |
| FR-068 | `application`: `TestTheWarnings` |
| FR-070 | `application`: `TestThePast` |
| FR-071 | `application`: `TestWaysAndWords`, `TestThePast` |
| FR-072 | `application`: `TestWaysAndWords` |
| FR-073 | `application`: `TestWaysAndWords` |
| FR-074 | `application`: `TestThePast` |
| FR-075 | `application`: `TestThePast` |
| FR-080 | `application`: `TestTheExperiments` |
| FR-081 | `application`: `TestEveryPageIsThere`, `TestTheExperiments` |
| FR-082 | `application`: `TestTheWorkedExamples` |
| FR-083 | `application`: `TestTheWorkedExamples`, `TestTheSharesMakeAWhole` |
| FR-084 | `application`: `TestTheWorkedExamples`; `domain/boiling`: `TestTheFiguresOfTheRequirements` |
| FR-085 | `application`: `TestTooMuchSugar`; `domain/boiling`: `TestTheMostSugar` |
| FR-086 | `application`: `TestTheWorkedExamples`, `TestHeightPressureAndWater`; `domain/boiling`: `TestTheFiguresOfTheRequirements` |
| FR-087 | `application`: `TestTheWorkedExamples`; `domain/yields`: `TestOf` |
| FR-088 | `application`: `TestMoreThanWentIn`; `domain/yields`: `TestOf` |
| FR-089 | `application`: `TestTheWorkedExamples`; `domain/trays`: `TestCut` |
| FR-090 | `application`: `TestTheWorkedExamples` |
| FR-091 | `application`: `TestARecipeOfOnesOwn`, `TestEveryRecipeHeldHereCanBeCopied`; `tests/fit`: `TestEveryPageOfMineFits`, `TestEveryCopyOfAHeldRecipeFits` |
| FR-092 | `application`: `TestABatchIsWrittenDown`, `TestATapKeepsWhatThePenWrote`, `TestABatchKeepsItsRecipe`, `TestTheListOfBatches`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-093 | `application`: `TestATemperatureIsWrittenDown`, `TestATemperatureIsPutRight`, `TestATemperatureInFahrenheit`, `TestTheStagesBesideALog`, `TestTheEndOfTheBoil`, `TestALongLog`, `TestALogFromAFile`; `infrastructure/logfiles`: `TestAFileIsRead`, `TestTheFilesThereAre`; `tests/fit`: `TestEveryPageOfMineFits`, `TestThePagesUnderWayFit` |
| FR-094 | `application`: `TestBatchesSideBySide`; `tests/fit`: `TestEveryPageOfMineFits` |
| FR-095 | `application`: `TestABatchIsMadeAgain`, `TestOneChangeAtATime`, `TestWhateverElseDiffersIsNamed`, `TestManyDifferences`, `TestAnIngredientIsChanged`, `TestIngredientsThatDiffer`, `TestSomethingElseIsChanged`; `tests/fit`: `TestEveryPageOfMineFits`, `TestThePagesUnderWayFit` |
| FR-096 | `application`: `TestWhatABatchCost` |
| FR-097 | `application`: `TestACopyOutAndIn`; `tests/fit`: `TestThePagesUnderWayFit` |
| FR-098 | `application`: `TestACopyCutShort`, `TestALogFromAFile`; `infrastructure/logfiles`: `TestAFaultIsNamedByItsLine`, `TestAFileThatCannotBeOpened`; `tests/fit`: `TestThePagesUnderWayFit` |
| FR-099 | `application`: `TestDeletingABatch`; `tests/fit`: `TestThePagesUnderWayFit` |
| FR-100 | `application`: `TestABatchThatCannotBeSaved`; `tests/fit`: `TestThePagesUnderWayFit` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packfudge` against the sources themselves |
| NFR-ACCURATE-002 | `domain/boiling`: `TestAgainstValuesWorkedOutApart`; the `domain/trays` and `domain/yields` tests |
| NFR-DIGITS-001 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| NFR-GEOMETRY-001 | not built, with FR-064 |
| NFR-COLOUR-001 | `application`: `TestEveryPageIsThere` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| NFR-LEGIBLE-001 | `tests/fit`: `TestEveryPageFits` |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage`; the `wikipedia` tests, in reMarkablePro-common |
| NFR-LOG-001 | the `runtime` tests, in reMarkablePro-common |

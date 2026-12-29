# What each licence covers

InkFudge's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkFudge.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `moments.json`, `people.json` and `makeup.json` hold whole sentences of Wikipedia's articles and `stages.json`
holds its table of the stages of boiled sugar, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Old cookery books and newspapers:** out of copyright in the United States. [SOURCES.md](SOURCES.md) names each.
- **Works of the government of the United States** (its Department of Agriculture, the Food and Drug Administration): not
  copyrighted there.
- **Open papers:** under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), paper by paper.
- **Patents of the United States:** numbers, titles, dates and names only; drawings of those old enough to be free.

The app names the source beside what it gave.

## Recipes

`recipes.json` holds recipes of Wikibooks (CC BY-SA 4.0) and of books out of copyright in the United States. Each names its
source. The amounts and the steps are as printed.

## First aid and food safety

`warnings.json` holds words of the NHS website on burns and scalds. Information from the NHS website is licensed under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). The words on raw egg are
those of the U.S. Food and Drug Administration, a work of the government of the United States.

## Harvests

`lands.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of sugar cane and sugar beet alone are kept, each with its flag. No figure is changed. FAO does not
  endorse InkFudge, its views or its use of the figures.

## Measured figures

`measured.json` and `stages.json` hold figures as they were printed: Circular C440 of the National Bureau of Standards (1942)
and NBSIR 84-3007, works of the government of the United States; open papers under CC BY 4.0, one of them a preprint; old
cookery books. The formulas of boiling water are those of IAPWS, the International Association for the Properties of Water and
Steam, which allows its releases to be published with its name. The pressure by height is that of the U.S. Standard Atmosphere, 1976.
[SOURCES.md](SOURCES.md) names each with its address.

## Food tables

`foods.json` holds rows of two tables. No value is changed.

- McCance and Widdowson's The Composition of Foods Integrated Dataset 2021 (CoFID), under the
  [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). Contains public sector
  information licensed under the Open Government Licence v3.0.
- U.S. Department of Agriculture, Agricultural Research Service, FoodData Central, SR Legacy:
  [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/).

## Molecules

The atoms of `molecules.json` stand where PubChem has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons, four from an open paper and the drawings of five patents, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page; one marked "cropped" there shows a part of the picture.

You may use each under its own licence alone, without the GPL.

InkFudge is not connected with any of these bodies, nor with any maker of sweets; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.

# SDE Patched

[![npm](https://img.shields.io/npm/v/%40eveshipfit%2Fsde.svg)](https://www.npmjs.com/package/@eveshipfit/sde)
[![PyPI](https://img.shields.io/pypi/v/eveshipfit-sde.svg)](https://pypi.org/project/eveshipfit-sde/)
[![CI](https://github.com/EVEShipFit/sde-patched/actions/workflows/testing.yml/badge.svg)](https://github.com/EVEShipFit/sde-patched/actions/workflows/testing.yml)

[![Discord](https://img.shields.io/badge/Discord-Join-5865F2?logo=discord&logoColor=white)](https://discord.gg/S5V5BkvNf7)

A patched [EVE Online SDE](https://developers.eveonline.com/static-data), as small data-files with everything EVEShipFit's [dogma-engine](https://github.com/EVEShipFit/dogma-engine) needs to calculate fit statistics.

The SDE describes what the EVE client needs, not what a fitting tool needs.
Align time, for example, is not an attribute; the client works it out.
Patches add the missing attributes and effects, so a dogma-engine can work them out instead.

Every attribute, with its description, unit and category, can be browsed on [sde.eveship.fit](https://sde.eveship.fit/).

## Using it

There are three files, Flatbuffers described in [specs/](https://github.com/EVEShipFit/sde-patched/tree/main/specs):
- `sde.dat` holds the types, dogma, groups, categories, buffs and mutaplasmids, with English names only.
It is all a dogma-engine needs.
- `names.dat` maps a name in any of the eight languages EVE supports back to a type ID.
Only an EFT-fit importer needs it, and only ever to search.
- `texts.dat` holds text only a user interface shows, like the tooltips of attributes and the bonuses of ships, in English.
A dogma-engine never needs it.

Every release is published on npm and PyPI, and attached to its [GitHub release](https://github.com/EVEShipFit/sde-patched/releases).
Versions are `<major>.<SDE build>.<n>`, so the version tells which SDE build the files were made from.

### npm

```sh
npm install @eveshipfit/sde
```

The files are in `dist/` of the package, and the schemas in `specs/`; for example `node_modules/@eveshipfit/sde/dist/sde.dat`.

### Python

```sh
pip install eveshipfit-sde
```

`sde_path()`, `names_path()`, `texts_path()` and `specs_path()` give where the files and the schemas are, and `build_number()` the SDE build they were made from.
For example, with EVEShipFit's dogma-engine ([`eveshipfit-dogma-engine`](https://pypi.org/project/eveshipfit-dogma-engine/)):

```python
import esf_dogma_engine as dogma
from eveshipfit_sde import sde_path

dogma.load_sde_from_file(sde_path())
```

## Development

You need Go 1.27 or later, and flatc.

```bash
go run ./cmd/sde-patched download        # fetch the latest SDE into sde/
go run ./cmd/sde-patched build           # write dist/sde.dat, dist/names.dat and dist/texts.dat
go run ./cmd/sde-patched compare old/    # tell whether dist/ differs from old/, ignoring the SDE build
go run ./cmd/sde-patched patches         # list all patches
go run ./cmd/sde-patched ids             # give an ID to anything added without one
go run ./cmd/sde-patched explain alignTime
go run ./cmd/sde-patched explain --type "Rifter"
go run ./cmd/sde-patched serve           # edit the patches in a browser
go run ./cmd/sde-patched site            # write the attribute website into site/
```

`build` downloads the SDE when there is none yet, and uses the one on disk otherwise.
Use `--build <number>` to pin a version, `--server singularity` to use the SDE of the test server, and `--major <number>` to stamp the major version of the release into `sde.dat`.

After `site`, `npx wrangler dev` serves the website locally as Cloudflare would.

### Editing patches

The patches live in [patches/](https://github.com/EVEShipFit/sde-patched/tree/main/patches), and are best edited via the web-editor (via `serve`).
It allows for full customization of all existing and new attributes.

This editor is fully vibe-coded, and it is very likely no human actually understands how it works.
It is also not meant as "production-ready" software, but much more as "an easier way to digest patches".

## Releasing

Every day at 12:00 UTC, a Cloudflare Worker starts the Release workflow, which builds `main` against the latest SDE.
When the result differs from the latest release, the SDE build number and release date aside, a new release is made.
A change to the patches is released this way too.

A release is published on npm and PyPI, updates [sde.eveship.fit](https://sde.eveship.fit/), and rebuilds [eveship.fit](https://eveship.fit/).

To preview the SDE of Singularity, run the Release workflow by hand with `server` set to `singularity`.
It is published on npm only, under the `singularity` tag, and deployed to [sisi.eveship.fit](https://sisi.eveship.fit/).

## License

All EVE Online data belongs to CCP, and is subject to [their license agreement](https://developers.eveonline.com/license-agreement).
Everything EVEShip.fit-specific is MIT.

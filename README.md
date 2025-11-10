# POGO-Scraper

Lightweight scraper that collects Pokémon data from db.pokemongohub.net and generates POGO search strings.

## What it does
- Scrapes the "best/raid-attackers" pages by tier and extracts:
  - Name (normalised, removes "Shadow"/"Mega" tokens)
  - DexID (parsed from the card link)
  - Types, Tier, Rank and form flags (Shadow, Mega, Primal, Galarian, Alolan)
- Writes the scraped list to `pokemons.json`.
- Builds several POGO search strings and writes them to `search_string.txt`:
  - Combined string for selected tiers
  - Shadow-only string (with `&shadow` in the common prefix)
  - Non-shadow string
  - One string per tier from `selectedTiers`
- Each output block in `search_string.txt` includes the total character length of the generated string.

## Files
- `scraper.go` — main scraper and entry point.
- `writeToJSON.go` — helper that writes data to JSON.
- `generateSearchString.go` — builds/segregates search strings from `pokemons.json`.
- `pokemons.json` — generated JSON list of Pokemon (output).
- `search_string.txt` — generated search strings (output).

## Requirements
- Go 1.18+ installed.
- Network access to `db.pokemongohub.net`.

## Build & run (Windows)
From the project folder:

- Quick run (scrape + generate strings):
  - PowerShell / CMD:
    - go run .
  - This runs the scraper which writes `pokemons.json` and then generates `search_string.txt`.

- Build executable:
  - go build -o POGO-Scraper.exe
  - .\POGO-Scraper.exe

## Options / Configuration
- Edit `generateSearchString.go` to change `selectedTiers` (default: `[]string{"S","A+","A"}`).
- `generateSearchString.go` supports flags (if used as a standalone main in your setup):
  - `-file` — input JSON file path (default `pokemons.json`)
  - `-include-shadow` — include `shadow` qualifier in clauses
  - `-include-mega` — include `mega` qualifier in clauses

Example of running just generator (if you add a `main` to call it or run accordingly):
- go run generateSearchString.go -file=pokemons.json -include-shadow=true

## Notes
- The scraper attempts to avoid extra requests by parsing the DexID from the card link (`/pokemon/<number>`). If a link format cannot be parsed a detail page request will be used as fallback.
- Names are truncated to 7 runes when generating search strings and edge-case phrases (e.g., "Dawn Wings", "Crowned Sword") are handled to derive a base name. This is the minimal number of characters needed to have all unique pokemon names (excluding Porygon, Porygon2 and Porygon-Z).
- Duplicate base names are removed so the same name does not appear multiple times in the final search strings.
- The common prefix used for search strings is `!sp6&pup` and the shadow-only block prepends `&shadow`. `sp6` and `pup` are in game tags where `sp6` is tag for pokemons used in raids while `pup` is used to filter out all 3* or above pokemons.

## License
Personal project. Re-use and modify as needed.

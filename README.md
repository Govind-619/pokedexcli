# **Pokedex CLI**

A small, interactive command-line Pokedex written in Go. Use the Pokedex CLI to
explore locations from the PokeAPI, attempt to catch Pokémon, and persist your
caught Pokémon locally in `pokedex.json`.

**Repository**: [pokedexcli](README.md)

## **Quick summary**
- Interactive REPL-style CLI
- Uses the public PokeAPI to fetch locations, encounters, and Pokémon details
- In-memory caching of API responses to reduce network requests
- Local persistence of caught Pokémon in `pokedex.json`

## **Requirements**
- Go toolchain: `go 1.25.1` (see `go.mod`)

Getting started
- Clone the repository and build or run it using the Go toolchain.

Install and run

```bash
git clone https://github.com/Govind-619/pokedexcli.git
cd pokedexcli
go build -o pokedexcli
./pokedexcli
```

Or run directly with `go run`:

```bash
go run .
```

Usage
- When the CLI starts you'll see the prompt `Pokedex >`. Enter commands to
  interact with the application. Commands are case-insensitive.

Commands
- `help` — show available commands and short descriptions
- `map` — fetch and list the next 20 location areas from the PokeAPI
- `mapb` — fetch the previous page of location areas
- `explore <location-area>` — list Pokémon found in the specified location area
- `catch <pokemon>` — attempt to catch the named Pokémon (calls PokeAPI)
- `inspect <pokemon>` — show details about a Pokémon you have caught
- `pokedex` — list all Pokémon you have caught (persisted in `pokedex.json`)
- `exit` — save and exit the CLI

Notes
- The app stores caught Pokémon in `pokedex.json` in the repository directory.
- An in-memory cache (`internal/pokecache`) reduces repeated network calls.

Examples
- List a page of location areas:

```
Pokedex > map
viridian-forest
mt-moon
... (other areas)
```

- Explore an area and see encountered Pokémon:

```
Pokedex > explore viridian-forest
Exploring viridian-forest...
Found Pokemon:
 - pikachu
 - caterpie
```

- Attempt to catch a Pokémon (successful catches are saved):

```
Pokedex > catch pikachu
Throwing a Pokeball at pikachu...
pikachu was caught!
```

Running tests

```bash
go test ./...
```

Code layout
- `main.go` — application entrypoint and CLI command implementations
- `repl.go` — simple input cleaning helper
- `internal/pokecache` — small in-memory cache used for API responses
- `pokedex.json` — local store for caught Pokémon (created/updated at runtime)

Contributing
- Contributions and bug reports are welcome. Open an issue or submit a pull
  request with clear steps to reproduce the issue or a description of the
  proposed change.

License
- This repository does not include a license file. Add a `LICENSE` if you
  intend to make this project open-source under a specific license.

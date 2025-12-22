# **Pokedex CLI (Battle & Evolution Edition)**

A battle-focused, interactive command-line Pokedex written in Go. While it retains the ability to explore the PokeAPI world and catch Pokémon, this edition focuses on progression: Pokémon grow stronger through battles, earn points, and evolve strategically through explicit commands.

**Repository:** [https://github.com/Govind-619/pokedexcli](https://github.com/Govind-619/pokedexcli)

## **Features**

* **Interactive REPL:** A responsive command-line interface.  
* **PokeAPI Integration:** Fetches locations, encounters, and Pokémon details dynamically.  
* **Smart Caching:** In-memory caching (internal/pokecache) to prevent API rate limiting and speed up responses.  
* **Persistence:** Caught Pokémon and their stats are saved locally in pokedex.json.  
* **Battle System:**  
  * Earn 20 Battle Points (BP) per battle.  
  * Support for battling with multiple Pokémon in a single command.  
* **Evolution Mechanics:**  
  * **No Auto-Evolution:** Progression is manual and strategic.  
  * **Threshold:** Pokémon require 100 BP to become eligible for evolution.  
  * **Branching Support:** Fully supports complex evolutions (e.g., Eevee into Vaporeon/Jolteon/etc).  
  * **Safety:** Prevents evolving beyond the final stage or choosing invalid paths.

## **Requirements**

* **Go:** Version 1.25.1 or higher (see go.mod).

## **Installation & Run**

1. **Clone the repository:**  
   git clone \[https://github.com/Govind-619/pokedexcli.git\](https://github.com/Govind-619/pokedexcli.git)  
   cd pokedexcli

2. **Build and run:**  
   go build \-o pokedexcli  
   ./pokedexcli

3. **Or run directly:**  
   go run .

## **Usage Guide**

When the CLI starts, you will see the Pokedex \> prompt.

### **1\. Exploration & Catching**

Before you can battle, you need to catch Pokémon.

* Use map to find locations.  
* Use explore \<area\> to see who lives there.  
* Use catch \<pokemon\> to try and catch them.

### **2\. Battling & Progression**

Once you have a team, the game loop changes to progression.

* **Battle:** battle \<pokemon1\> \<pokemon2\> ...  
  * *Example:* battle pikachu charmander  
  * Result: Each participant gains **20 Battle Points**.  
* **Check Stats:** power \<pokemon\>  
  * Checks if the Pokémon has enough points (100 BP) to evolve.  
  * Lists valid evolution paths.

### **3\. Evolution**

* **Evolve:** evolve \<current\_name\> \<target\_name\>  
  * *Example:* evolve eevee jolteon  
  * Requires 100 BP.

## **Command Reference**

| Command | Arguments | Description |
| :---- | :---- | :---- |
| **Core** |  |  |
| help |  | Show available commands and descriptions. |
| exit |  | Save data to pokedex.json and close the CLI. |
| **Exploration** |  |  |
| map |  | List the next 20 location areas. |
| mapb |  | List the previous 20 location areas. |
| explore | \<area\> | List Pokémon found in a specific area. |
| catch | \<pokemon\> | Attempt to catch a Pokémon (RNG based). |
| **Battle & Evo** |  |  |
| battle | \<pokemon...\> | Battle one or more Pokémon to gain 20 BP each. |
| power | \<pokemon\> | Check Battle Points and eligible evolutions. |
| evolve | \<pokemon\> \<target\> | Evolve a Pokémon (requires 100 BP). |
| **Data** |  |  |
| inspect | \<pokemon\> | View details (stats, types, height, weight). |
| pokedex |  | List all caught Pokémon in your inventory. |

## **Examples**

**1\. Exploring and Catching:**

Pokedex \> explore viridian-forest  
Found Pokemon:  
 \- pikachu  
 \- caterpie

Pokedex \> catch pikachu  
Throwing a Pokeball at pikachu...  
pikachu was caught\!

**2\. Battling to gain points:**

Pokedex \> battle pikachu  
pikachu gained 20 battle points\!

**3\. Checking Evolution Eligibility (Branching):**

Pokedex \> power eevee  
Eligible evolutions:  
\- vaporeon  
\- jolteon  
\- flareon  
\- umbreon  
...

**4\. Evolving:**

Pokedex \> evolve eevee vaporeon  
eevee evolved into vaporeon\!

## **Project Structure**

.  
├── main.go                \# Application entrypoint  
├── repl.go                \# REPL logic and input cleaning  
├── pokedex.go             \# Core Pokedex struct definitions  
├── structure.go           \# Data structures for API responses  
├── map.go                 \# Map command logic  
├── explore.go             \# Explore command logic  
├── catch.go               \# Catch mechanics and RNG  
├── evolve.go              \# Evolution logic and validation  
├── internal/  
│   └── pokecache/         \# Custom in-memory caching package  
├── pokedex.json           \# Persistent storage (created on runtime)  
└── go.mod                 \# Go module definitions

## **Implementation Notes**

* **Cache:** The application uses internal/pokecache with a default reap interval of 5 seconds to minimize network traffic.  
* **Persistence:** Data is saved to pokedex.json in the root directory. This file is loaded on startup and saved on exit.  
* **Evolution Logic:** The evolution system resolves chains dynamically from the PokeAPI. It validates that the user possesses the base Pokémon, has enough points, and that the requested target is a valid next step in the chain.

## **Running Tests**

To run the test suite for the project:

go test ./...

## **Future Enhancements**

* Battle difficulty scaling (opponent AI).  
* Type effectiveness calculations (Fire \> Grass).  
* Item-based evolutions (stones).  
* PvP simulations.

## **Author**

Govind S Kumar  
Backend-focused Go developer building structured systems.

## **License**

This repository does not currently include a license file.
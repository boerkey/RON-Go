# RON-Go (Rebirth of Nations)

A grand strategy game backend built in Go, set in a post-collapse European world where players manage nations, engage in diplomacy, warfare, and build their empires.

## Game Overview

Rebirth of Nations is a grand strategy game featuring:

- **10 Post-Collapse European Nations**: Manage one of several nations in a fractured Europe
- **Diplomatic System**: Declare war, make peace, form alliances, negotiate trade agreements, and more
- **Military Command**: Lead armies, plan strategies, and engage in tactical warfare
- **Economic Management**: Handle resources, infrastructure, and trade
- **Espionage**: Conduct covert operations and gather intelligence
- **Territory & Map System**: Navigate a detailed map with regions and calculate strategic distances
- **Player Stats**: Develop your leader's abilities in Military Command, Administration, Communication, Intrigue, and Production

## Features

- Real-time distance calculations between countries and regions
- Complex diplomatic action system with cooldowns and durations
- Spy network mechanics
- Resource management and production systems
- Governance and ideology systems
- Stability and condition bonuses

## Tech Stack

- **Language**: Go 1.23.4
- **Environment**: Uses `.env` files for configuration

## Project Structure

- `models/` - Database models (User, Bloc, Territory)
- `enums/` - Game constants and enumerations
- `constants/` - Game mechanics and timing constants
- `data/` - Country and region data
- `helpers/` - Utility functions for map calculations
- `controllers/` - API controllers
- `routes/` - API routes
- `tests/` - Test suite for map and distance calculations

## Development

```bash
# Run the application
go run main.go

# Run tests
go test ./tests -v
```

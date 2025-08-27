# Pokemon Game - Clean Architecture Implementation

A Pokemon-style game implemented in Go following Clean Architecture principles with web interface.

## Architecture

The project follows Clean Architecture with clear separation of concerns:

```
cmd/                          # Application entry points
internal/
├── domain/                   # Business logic (entities, domain services)
│   ├── entities/            # Core business entities
│   ├── repositories/        # Repository interfaces
│   └── services/            # Domain services
├── application/             # Application logic
│   ├── usecases/           # Use cases (application services)
│   └── dto/                # Data transfer objects
├── infrastructure/         # External concerns
│   ├── config/             # Configuration management
│   ├── logging/            # Logging infrastructure
│   ├── persistence/        # Repository implementations
│   └── web/               # Web server implementation
└── interfaces/             # Interface adapters
    ├── handlers/          # HTTP handlers
    └── presenters/        # Response formatters
scripts/                     # Build and deployment scripts
```

## Features

- **2D Top-down Exploration**: Navigate a 10x10 grid world
- **Wild Pokemon Encounters**: Battle Pokemon in grass areas
- **Turn-based Combat**: Strategic battles with type effectiveness
- **Pokemon Capture**: Weaken and capture wild Pokemon with Pokeballs
- **Inventory System**: Manage Pokeballs and Potions
- **Type Effectiveness**: Fire > Grass > Water > Fire triangle
- **Pokedex**: Track seen and caught Pokemon

## Running the Game

### Development
```bash
# Using Make
make run

# Or directly
go run cmd/main.go

# With hot reload (requires air)
make dev
```

### Production
```bash
# Build binary
make build
./bin/pokemon-game

# Using Docker
docker-compose up
```

Then open http://localhost:8080 in your browser

## Controls

- **Arrow Keys / WASD**: Move player around the map
- **SPACE / ENTER**: Trigger encounters in grass areas
- **1-2 Keys**: Use Pokemon attacks in battle
- **C Key**: Throw Pokeball to capture wild Pokemon
- **P Key**: Use Potion to heal your Pokemon
- **ESC / R**: Escape from battle
- **Mouse**: Click buttons as alternative to keyboard

## Architecture Benefits

### Clean Architecture Layers

1. **Entities** (`internal/domain/entities/`): Core business logic
   - Pokemon, Player, Battle, World, Pokedex
   - Pure business rules, no external dependencies

2. **Use Cases** (`internal/application/usecases/`): Application business rules
   - Game operations orchestration
   - Coordinates between entities and external systems

3. **Interface Adapters** (`internal/interfaces/handlers/`): Convert data
   - HTTP handlers that convert web requests to use case calls
   - DTOs for data transfer between layers

4. **Infrastructure** (`internal/infrastructure/web/`): External interfaces
   - Web server implementation
   - Framework-specific code isolated from business logic

### Dependency Rule

Dependencies point inward:
- Infrastructure depends on Interfaces
- Interfaces depend on Application
- Application depends on Domain
- Domain depends on nothing

### Benefits

- **Testability**: Each layer can be tested independently
- **Maintainability**: Clear separation of concerns
- **Flexibility**: Easy to change external frameworks
- **Scalability**: Easy to add new features following established patterns

## Pokemon Available

1. **Charmander** (Fire) - Starter Pokemon
2. **Squirtle** (Water) - Wild encounter
3. **Bulbasaur** (Grass) - Wild encounter
4. **Pikachu** (Electric) - Wild encounter
5. **Rattata** (Normal) - Wild encounter

## Technical Requirements

- **Go 1.21+**
- **Web browser**

## Future Enhancements

- Repository pattern for data persistence
- Command pattern for game actions
- Event sourcing for game state changes
- Microservices architecture for multiplayer
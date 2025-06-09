# Rebirth of Nations - Test Suite

This folder contains all tests for the Rebirth of Nations backend.

## Test Organization

- `map_test.go` - Tests for region-to-region distance calculations
- `map_country_test.go` - Tests for country-to-country distance calculations

## Running Tests

### Run All Tests

```bash
go test ./tests -v
```

### Run Specific Test Functions

```bash
# Country distance tests only
go test ./tests -run ".*Country.*" -v

# Region distance tests only
go test ./tests -run ".*Region.*" -v

# Center calculation tests
go test ./tests -run ".*Center.*" -v
```

### Run Benchmarks

```bash
# Run all benchmarks
go test ./tests -bench=. -v

# Run only country distance benchmarks
go test ./tests -bench=".*Country.*" -v
```

### Test Coverage

```bash
go test ./tests -cover
```

## Test Data

All tests use real data from the `../data/` folder:

- Countries: 10 post-collapse European nations
- Regions: 30 regions across those countries
- Coordinates: Actual Figma pixel coordinates

## Expected Results

**Country Distance Statistics:**

- 45 country pairs tested
- Shortest: ~65 km (neighboring countries)
- Longest: ~391 km (cross-continental)
- Average: ~197 km

**Region Distance Statistics:**

- 435 region pairs tested
- Shortest: ~12 km (adjacent regions)
- Longest: ~474 km (extreme distances)
- Average: ~201 km

## Performance Benchmarks

- Country distance calculation: ~3.6 ns/op
- Region distance calculation: ~0.23 ns/op
- Both are extremely fast for real-time gameplay

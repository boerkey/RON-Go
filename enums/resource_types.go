package enums

const (
	// Grade 0 - Misc
	ResourceUnknown = 0 // Fallback or undefined

	// Grade 1 - Basic Resources
	ResourceFood       = 1  // Population survival
	ResourceWood       = 2  // Basic construction
	ResourceMetal      = 3  // Raw building material
	ResourceCoal       = 4  // Basic energy source

	// Grade 2 - Industrial Resources
	ResourceSteel       = 5  // Reinforced structures, weapons
	ResourceOil         = 6  // Fuel for vehicles, machines
	ResourceCement      = 7  // Durable buildings
	ResourcePolymer     = 8  // Synthetic material
	ResourceElectronics = 9  // Needed for devices and automation
	ResourceEnergy      = 10 // General-purpose energy pool
	ResourceChemicals   = 11 // Used in labs, industry
	ResourceMedicine    = 12 // Affects population health/morale
	ResourceKnowledge   = 13 // Affects population knowledge

	// Grade 3 - Strategic Resources
	ResourceUranium       = 14 // Nuclear power, deterrence
	ResourceRareEarths    = 15 // Advanced tech components
	ResourceQuantumCores  = 16 // Late-game cybernetic/AI tech
	ResourceSyntheticFuel = 17 // High-efficiency fuel source
)

type Fuel struct {
	ResourceID int
	Efficiency float64
}

var Fuels = []Fuel{
	{ResourceID: ResourceOil, Efficiency: 0.8},
	{ResourceID: ResourceSyntheticFuel, Efficiency: 0.9},
	{ResourceID: ResourceUranium, Efficiency: 0.95},
}
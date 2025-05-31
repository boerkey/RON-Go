package enums

const (
	// Military Events
	EventVictory          = 1  // Military victory
	EventDefeat           = 2  // Military defeat
	EventBorderConflict   = 3  // Border tensions/skirmishes
	EventTerroristAttack  = 4  // Internal security threat
	EventPeaceTreaty      = 5  // Peace agreement signed
	EventCeasefire        = 6  // Temporary peace
	EventLiberation       = 7  // Land liberated from occupation
	EventWar              = 8  // Full-scale war declared

	// Economic Events
	EventEconomicBoom     = 10 // Economic prosperity period
	EventRecession        = 11 // Economic downturn
	EventTradeAgreement   = 12 // New trade deals
	EventFamine           = 13 // Food shortage crisis
	EventHighTaxes        = 14 // Excessive taxation implemented

	// Political Events
	EventDemocraticReform = 20 // Political liberalization
	EventConstitution     = 21 // New constitution adopted
	EventElection         = 22 // Democratic elections held
	EventMartialLaw       = 23 // Emergency powers declared
	EventCensorship       = 24 // Information control imposed
	EventCorruptionScandal = 25 // Government corruption exposed
	EventForeignInfluence = 26 // External political interference

	// Social Events
	EventFestival         = 30 // Cultural celebrations
	EventRefugeeCrisis    = 31 // Population displacement
)
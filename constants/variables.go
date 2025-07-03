package constants

const (
	SeaDistanceMultiplier = 1.2
)

// Diplomatic Action Timings (in real days)
// Average duration: 2 weeks, Max duration: 4 weeks
const (
	// War & Peace Timings
	TruceDuration = 21 // 3 weeks - peace period after war
	CallToArmsCooldown = 3 // 3 days - cooldown between calls to arms
	
	// Alliance & Economic Timings
	AllianceCooldown = 7 // 1 week - cooldown after breaking alliance
	TradeAgreementDuration = 14 // 2 weeks - trade agreement duration
	SubsidiesDuration = 7 // 1 week - subsidies duration
	SubsidiesCooldown = 2 // 2 days - cooldown between subsidies
	
	// Diplomatic Relations Timings
	ImproveRelationsCooldown = 1 // 1 day - cooldown between improve relations
	InsultCooldown = 2 // 2 days - cooldown between insults
	
	// Support Actions Timings
	GuaranteeIndependenceDuration = 28 // 4 weeks - guarantee duration (max)
	MilitaryAccessDuration = 14 // 2 weeks - military access duration
	
	// Special Actions Timings
	TributeDuration = 21 // 3 weeks - tribute duration
	TributeCooldown = 3 // 3 days - cooldown between tribute demands
	FabricateClaimTime = 14 // 2 weeks - time to fabricate a claim
	
	// Relation Mechanics
	RelationDecayRate = 1 // Natural decay every real day
	RelationImprovementCooldown = 1 // 1 day base cooldown
)

// Spy Network Timings (in real days)
const (
	// Spy Network Building
	SpyNetworkBuildTime = 7 // 1 week - time to establish spy network
	SpyNetworkDecayRate = 3 // Spy network strength decays every 3 days
	
	// Spy Action Cooldowns
	SpyActionCooldown = 3 // 3 days - cooldown between spy actions
	SpyActionEffectDuration = 7 // 1 week - duration of sabotage effects
)
package enums

// Core Diplomatic Actions (Simplified)
const (
	// War & Peace
	DiplomaticActionDeclareWar = 1
	DiplomaticActionMakePeace  = 2
	DiplomaticActionCallToArms = 3
	
	// Alliances
	DiplomaticActionAlliance      = 10
	DiplomaticActionBreakAlliance = 11
	
	// Economic
	DiplomaticActionTradeAgreement = 20
	DiplomaticActionSubsidies      = 21
	
	// Relations
	DiplomaticActionImproveRelations = 30
	DiplomaticActionInsult           = 31
	
	// Support
	DiplomaticActionGuaranteeIndependence = 40
	DiplomaticActionMilitaryAccess        = 41
	
	// Special
	DiplomaticActionDemandTribute = 50
	DiplomaticActionFabricateClaim = 51 // Fabricate claim on enemy territory
)

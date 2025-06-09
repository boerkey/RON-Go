package data

import "ron/models"

var Regions = []models.Region{
	// Country 1: Portuguese Republic
	{ // 1_1
		ID:                 1,
		Name:               "Northern Portugal",
		HistoricalName:     "Norte Region (Porto, Braga)",
		Left:               221.5,
		Top:                771.98,
		Width:              56.58,
		Height:             60.96,
		Size:               3, // ~30,000 km²
		CountryID:          1,
		NeighboringRegions: []uint16{2, 4}, // Borders with Central Portugal and Spanish Pyrenees
		AverageTemperature: 17.5, // +2.5°C from current ~15°C (Atlantic influence)
		HasSeaConnection:   true,  // Atlantic coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 1_2
		ID:                 2,
		Name:               "Central Portugal", 
		HistoricalName:     "Centro and Lisboa Regions",
		Left:               192.51,
		Top:                816.0,
		Width:              79.24,
		Height:             83.58,
		Size:               7, // ~70,000 km²
		CountryID:          1,
		NeighboringRegions: []uint16{1, 3, 4, 6}, // Central hub region
		AverageTemperature: 18.0, // +2.5°C from current ~15.5°C
		HasSeaConnection:   true,  // Atlantic coast
		ResourceIDs:        []int{7}, // Cement (limestone quarries)
	},
	{ // 1_3
		ID:                 3,
		Name:               "Southern Portugal",
		HistoricalName:     "Alentejo and Algarve", 
		Left:               211.09,
		Top:                850.5,
		Width:              61.02,
		Height:             57.04,
		Size:               3, // ~30,000 km²
		CountryID:          1,
		NeighboringRegions: []uint16{2, 7}, // Borders with Central Portugal and Spanish coast
		AverageTemperature: 20.0, // +2.5°C from current ~17.5°C (Mediterranean influence)
		HasSeaConnection:   true,  // Atlantic coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 2: Spanish Kingdom
	{ // 2_1
		ID:                 4,
		Name:               "Northern Spain",
		HistoricalName:     "Cantabria, Asturias, Galicia",
		Left:               227.36,
		Top:                761.0,
		Width:              135.61,
		Height:             92.99,
		Size:               13, // ~130,000 km²
		CountryID:          2,
		NeighboringRegions: []uint16{1, 2, 5, 6}, // Borders with Portuguese regions
		AverageTemperature: 16.0, // +2.5°C from current ~13.5°C (Atlantic climate)
		HasSeaConnection:   true,  // Atlantic coast
		ResourceIDs:        []int{4, 3}, // Coal (Asturian coalfields), Metal (iron ore)
	},
	{ // 2_2
		ID:                 5,
		Name:               "Central Spain",
		HistoricalName:     "Castile and León, Madrid",
		Left:               335.0,
		Top:                808.0,
		Width:              83.23,
		Height:             108.0,
		Size:               9, // ~90,000 km²
		CountryID:          2,
		NeighboringRegions: []uint16{4, 6}, // Central connecting region
		AverageTemperature: 18.5, // +3.0°C from current ~15.5°C (continental climate)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 2_3
		ID:                 6,
		Name:               "Eastern Spain",
		HistoricalName:     "Catalonia, Valencia, Aragon",
		Left:               254.82,
		Top:                827.78,
		Width:              92.32,
		Height:             82.64,
		Size:               8, // ~80,000 km²
		CountryID:          2,
		NeighboringRegions: []uint16{1, 2, 4, 5, 7}, // Central hub region
		AverageTemperature: 19.0, // +3.0°C from current ~16°C (Mediterranean climate)
		HasSeaConnection:   false, // Landlocked central region (2_3)
		ResourceIDs:        []int{7}, // Cement (limestone quarries)
	},
	{ // 2_4
		ID:                 7,
		Name:               "Southern Spain",
		HistoricalName:     "Andalusia, Murcia",
		Left:               234.96,
		Top:                885.12,
		Width:              104.08,
		Height:             50.01,
		Size:               5, // ~50,000 km²
		CountryID:          2,
		NeighboringRegions: []uint16{3, 6}, // Coastal region
		AverageTemperature: 21.0, // +3.0°C from current ~18°C (Mediterranean climate)
		HasSeaConnection:   true,  // Mediterranean coast
		ResourceIDs:        []int{3}, // Metal (copper, lead mining in Andalusia)
	},
	// Country 3: French Republic
	{ // 3_1
		ID:                 8,
		Name:               "Northern France",
		HistoricalName:     "Île-de-France, Champagne, Nord",
		Left:               320.83,
		Top:                657.27,
		Width:              137.42,
		Height:             85.61,
		Size:               12, // ~120,000 km²
		CountryID:          3,
		NeighboringRegions: []uint16{9, 11, 12}, // Borders with other French regions and Germany
		AverageTemperature: 13.5, // +2.5°C from current ~11°C (temperate oceanic)
		HasSeaConnection:   true,  // Channel coast
		ResourceIDs:        []int{4}, // Coal (Nord coalfields)
	},
	{ // 3_2
		ID:                 9,
		Name:               "Central France",
		HistoricalName:     "Centre-Val de Loire, Auvergne",
		Left:               347.61,
		Top:                719.72,
		Width:              109.06,
		Height:             86.28,
		Size:               9, // ~90,000 km²
		CountryID:          3,
		NeighboringRegions: []uint16{8, 10, 12}, // Central connecting region
		AverageTemperature: 14.0, // +2.5°C from current ~11.5°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{14}, // Uranium (French uranium mining in Limousin)
	},
	{ // 3_3
		ID:                 10,
		Name:               "Eastern France",
		HistoricalName:     "Burgundy, Franche-Comté, Alsace",
		Left:               353.8,
		Top:                756.5,
		Width:              101.19,
		Height:             73.77,
		Size:               7, // ~70,000 km²
		CountryID:          3,
		NeighboringRegions: []uint16{9, 13}, // Borders with Central France and Germany
		AverageTemperature: 13.0, // +2.5°C from current ~10.5°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{3, 7}, // Metal (iron ore in Lorraine), Cement (limestone)
	},
	// Country 4: German Federation  
	{ // 4_1
		ID:                 11,
		Name:               "Western Germany",
		HistoricalName:     "North Rhine-Westphalia, Rhineland",
		Left:               414.05,
		Top:                627.73,
		Width:              90.45,
		Height:             81.18,
		Size:               7, // ~70,000 km²
		CountryID:          4,
		NeighboringRegions: []uint16{8, 12, 15}, // Borders with France and UK regions
		AverageTemperature: 12.0, // +2.5°C from current ~9.5°C (temperate oceanic)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{4, 3}, // Coal (Ruhr valley), Metal (iron ore)
	},
	{ // 4_2
		ID:                 12,
		Name:               "Northern Germany",
		HistoricalName:     "Lower Saxony, Hamburg, Bremen",
		Left:               402.2,
		Top:                687.5,
		Width:              102.3,
		Height:             63.58,
		Size:               7, // ~70,000 km²
		CountryID:          4,
		NeighboringRegions: []uint16{9, 11, 13}, // Central German region
		AverageTemperature: 11.0, // +2.5°C from current ~8.5°C (temperate oceanic)
		HasSeaConnection:   false, // Landlocked central region (4_2)
		ResourceIDs:        []int{7}, // Cement (limestone deposits)
	},
	{ // 4_3
		ID:                 13,
		Name:               "Eastern Germany",
		HistoricalName:     "Brandenburg, Saxony, Berlin",
		Left:               433.0,
		Top:                720.0,
		Width:              104.0,
		Height:             67.0,
		Size:               7, // ~70,000 km²
		CountryID:          4,
		NeighboringRegions: []uint16{10, 12, 14}, // Borders with France and other regions
		AverageTemperature: 11.5, // +2.5°C from current ~9°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{4, 14}, // Coal (Lusatian coalfields), Uranium (historical East German uranium)
	},
	{ // 4_4
		ID:                 14,
		Name:               "Southern Germany",
		HistoricalName:     "Bavaria, Baden-Württemberg",
		Left:               422.83,
		Top:                763.49,
		Width:              96.17,
		Height:             53.56,
		Size:               5, // ~50,000 km²
		CountryID:          4,
		NeighboringRegions: []uint16{13}, // Southern German region
		AverageTemperature: 12.5, // +2.5°C from current ~10°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 5: British Isles Federation
	{ // 5_1
		ID:                 15,
		Name:               "Scotland",
		HistoricalName:     "Scotland and Northern England",
		Left:               316.64,
		Top:                595.96,
		Width:              64.92,
		Height:             49.77,
		Size:               3, // ~30,000 km²
		CountryID:          5,
		NeighboringRegions: []uint16{16, 8, 11}, // Borders with England and continental regions
		AverageTemperature: 10.5, // +2.5°C from current ~8°C (oceanic)
		HasSeaConnection:   true,  // Atlantic and North Sea coasts
		ResourceIDs:        []int{4, 6}, // Coal (Scottish coalfields), Oil (North Sea oil)
	},
	{ // 5_2
		ID:                 16,
		Name:               "England and Wales",
		HistoricalName:     "England and Wales",
		Left:               304.83,
		Top:                624.56,
		Width:              64.67,
		Height:             46.58,
		Size:               3, // ~30,000 km²
		CountryID:          5,
		NeighboringRegions: []uint16{15, 8}, // Borders with Scotland and continental regions
		AverageTemperature: 13.0, // +2.5°C from current ~10.5°C (oceanic)
		HasSeaConnection:   true,  // Channel and Atlantic coasts
		ResourceIDs:        []int{4}, // Coal (Welsh coalfields)
	},
	// Country 6: Danish-Swedish Union
	{ // 6_1
		ID:                 17,
		Name:               "Denmark",
		HistoricalName:     "Denmark and Zealand",
		Left:               380.93,
		Top:                548.0,
		Width:              77.58,
		Height:             87.83,
		Size:               7, // ~70,000 km²
		CountryID:          6,
		NeighboringRegions: []uint16{18, 19, 21}, // Borders with Sweden and Baltic regions
		AverageTemperature: 10.0, // +2.5°C from current ~7.5°C (oceanic)
		HasSeaConnection:   true,  // North Sea and Baltic coasts
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 6_2
		ID:                 18,
		Name:               "Southern Sweden",
		HistoricalName:     "Scania, Småland, Göteborg",
		Left:               442.0,
		Top:                569.86,
		Width:              56.55,
		Height:             74.93,
		Size:               4, // ~40,000 km²
		CountryID:          6,
		NeighboringRegions: []uint16{17, 20, 21}, // Borders with Denmark and other regions
		AverageTemperature: 9.5, // +2.5°C from current ~7°C (continental)
		HasSeaConnection:   true,  // Baltic Sea coast
		ResourceIDs:        []int{3}, // Metal (iron ore)
	},
	// Country 7: Nordic Federation
	{ // 7_1
		ID:                 19,
		Name:               "Southern Norway",
		HistoricalName:     "Oslo, Bergen, Southern Norway",
		Left:               405.97,
		Top:                443.19,
		Width:              54.03,
		Height:             89.56,
		Size:               5, // ~50,000 km²
		CountryID:          7,
		NeighboringRegions: []uint16{20, 17}, // Borders with Northern Norway
		AverageTemperature: 8.0, // +2.5°C from current ~5.5°C (oceanic)
		HasSeaConnection:   true,  // Atlantic and North Sea coasts
		ResourceIDs:        []int{6}, // Oil (North Sea oil fields)
	},
	{ // 7_2
		ID:                 20,
		Name:               "Northern Sweden",
		HistoricalName:     "Central Sweden, Norrland",
		Left:               431.44,
		Top:                502.85,
		Width:              42.63,
		Height:             78.19,
		Size:               3, // ~30,000 km²
		CountryID:          7,
		NeighboringRegions: []uint16{19, 18}, // Borders with Norwegian regions
		AverageTemperature: 6.0, // +2.5°C from current ~3.5°C (subarctic)
		HasSeaConnection:   true,  // Baltic Sea coast
		ResourceIDs:        []int{3, 15}, // Metal (iron ore), Rare Earths (Swedish rare earth deposits)
	},
	// Country 8: Polish-Baltic Commonwealth
	{ // 8_1
		ID:                 21,
		Name:               "Baltic Poland",
		HistoricalName:     "Baltic States and Northern Poland",
		Left:               492.36,
		Top:                549.47,
		Width:              65.64,
		Height:             77.3,
		Size:               5, // ~50,000 km²
		CountryID:          8,
		NeighboringRegions: []uint16{17, 18, 22, 24}, // Borders with Nordic and other Polish regions
		AverageTemperature: 10.0, // +2.5°C from current ~7.5°C (continental)
		HasSeaConnection:   true,  // Baltic Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 8_2
		ID:                 22,
		Name:               "Central Poland",
		HistoricalName:     "Masovia, Warsaw region",
		Left:               543.5,
		Top:                570.8,
		Width:              57.5,
		Height:             63.45,
		Size:               4, // ~40,000 km²
		CountryID:          8,
		NeighboringRegions: []uint16{21, 23, 25}, // Central Polish region
		AverageTemperature: 10.5, // +2.5°C from current ~8°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 8_3
		ID:                 23,
		Name:               "Southern Poland",
		HistoricalName:     "Silesia, Krakow region",
		Left:               559.53,
		Top:                608.5,
		Width:              50.47,
		Height:             42.0,
		Size:               2, // ~20,000 km²
		CountryID:          8,
		NeighboringRegions: []uint16{22, 24, 27}, // Southern Polish borderlands
		AverageTemperature: 10.5, // +2.5°C from current ~8°C (continental)
		HasSeaConnection:   false, // Inland region
		ResourceIDs:        []int{4, 3}, // Coal (Silesian coalfields), Metal (iron/zinc)
	},
	{ // 8_4
		ID:                 24,
		Name:               "Western Poland",
		HistoricalName:     "Pomerania, Greater Poland",
		Left:               475.4,
		Top:                611.78,
		Width:              98.6,
		Height:             69.37,
		Size:               7, // ~70,000 km²
		CountryID:          8,
		NeighboringRegions: []uint16{21, 23, 25}, // Western Polish region
		AverageTemperature: 11.0, // +2.5°C from current ~8.5°C (continental)
		HasSeaConnection:   false, // Landlocked central region (8_4)
		ResourceIDs:        []int{7}, // Cement (limestone deposits)
	},
	// Country 9: Carpathian League
	{ // 9_1
		ID:                 25,
		Name:               "Bohemian Crown",
		HistoricalName:     "Czech Republic",
		Left:               483.08,
		Top:                659.98,
		Width:              88.42,
		Height:             53.02,
		Size:               5, // ~50,000 km²
		CountryID:          9,
		NeighboringRegions: []uint16{22, 24, 26, 27}, // Borders with Polish and Slovak regions
		AverageTemperature: 11.5, // +2.5°C from current ~9°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{14, 4}, // Uranium (Joachimsthal/Jáchymov), Coal
	},
	{ // 9_2
		ID:                 26,
		Name:               "Danube Highlands",
		HistoricalName:     "Slovakia",
		Left:               496.75,
		Top:                691.56,
		Width:              75.87,
		Height:             35.7,
		Size:               3, // ~30,000 km²
		CountryID:          9,
		NeighboringRegions: []uint16{25, 27, 28}, // Borders with Czech and Hungarian regions
		AverageTemperature: 12.0, // +2.5°C from current ~9.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{3}, // Metal (iron ore, copper mining)
	},
	// Country 10: Pannonian Federation
	{ // 10_1
		ID:                 27,
		Name:               "Great Plains",
		HistoricalName:     "Central Hungary",
		Left:               549.75,
		Top:                645.55,
		Width:              68.58,
		Height:             62.95,
		Size:               4, // ~40,000 km²
		CountryID:          10,
		NeighboringRegions: []uint16{23, 25, 26, 28, 29}, // Central Hungarian plains
		AverageTemperature: 13.0, // +3.0°C from current ~10°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 10_2
		ID:                 28,
		Name:               "Transdanubian Hills",
		HistoricalName:     "Western Hungary",
		Left:               603.64,
		Top:                650.5,
		Width:              74.36,
		Height:             53.2,
		Size:               4, // ~40,000 km²
		CountryID:          10,
		NeighboringRegions: []uint16{26, 27, 29, 30}, // Western Hungarian region
		AverageTemperature: 13.5, // +3.0°C from current ~10.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{7}, // Cement (limestone deposits)
	},
	{ // 10_3
		ID:                 29,
		Name:               "Carpathian Foothills",
		HistoricalName:     "Eastern Hungary and Transylvania",
		Left:               565.96,
		Top:                692.06,
		Width:              72.54,
		Height:             57.94,
		Size:               4, // ~40,000 km²
		CountryID:          10,
		NeighboringRegions: []uint16{27, 28, 30}, // Eastern Hungarian highlands
		AverageTemperature: 12.5, // +3.0°C from current ~9.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{3}, // Metal (copper, lead mining in Transylvania)
	},
	{ // 10_4
		ID:                 30,
		Name:               "Southern Marches",
		HistoricalName:     "Southern Hungary and Balkans",
		Left:               521.9,
		Top:                720.92,
		Width:              58.6,
		Height:             29.09,
		Size:               2, // ~20,000 km²
		CountryID:          10,
		NeighboringRegions: []uint16{28, 29}, // Southern borderlands
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 11: Danubian Principalities
	{ // 11_1
		ID:                 31,
		Name:               "Moldavian Heights",
		HistoricalName:     "Moldova and Northern Romania",
		Left:               515.11,
		Top:                737.27,
		Width:              75.39,
		Height:             78.48,
		Size:               6, // ~60,000 km²
		CountryID:          11,
		NeighboringRegions: []uint16{32, 33, 30, 39}, // Borders with other Danubian and neighboring regions
		AverageTemperature: 13.5, // +3.0°C from current ~10.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 11_2
		ID:                 32,
		Name:               "Wallachian Valleys",
		HistoricalName:     "Central Romania",
		Left:               536.0,
		Top:                796.81,
		Width:              88.87,
		Height:             76.6,
		Size:               7, // ~70,000 km²
		CountryID:          11,
		NeighboringRegions: []uint16{31, 33, 41, 42}, // Central Romanian region
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{6}, // Oil (Romanian oil fields)
	},
	{ // 11_3
		ID:                 33,
		Name:               "Danube Delta",
		HistoricalName:     "Eastern Romania and Danube Delta",
		Left:               565.85,
		Top:                858.59,
		Width:              101.43,
		Height:             109.32,
		Size:               11, // ~110,000 km²
		CountryID:          11,
		NeighboringRegions: []uint16{31, 32, 43, 44}, // Borders with Bulgarian regions
		AverageTemperature: 14.5, // +3.0°C from current ~11.5°C (continental)
		HasSeaConnection:   true,  // Black Sea coast through Danube Delta
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 12: Kievan Rus Republic
	{ // 12_1
		ID:                 34,
		Name:               "Dnieper Highlands",
		HistoricalName:     "Central Ukraine",
		Left:               595.86,
		Top:                584.94,
		Width:              70.27,
		Height:             65.88,
		Size:               5, // ~50,000 km²
		CountryID:          12,
		NeighboringRegions: []uint16{35, 36, 37, 24}, // Borders with Pontic and Polish regions
		AverageTemperature: 11.5, // +3.0°C from current ~8.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 12_2
		ID:                 35,
		Name:               "Kiev Basin",
		HistoricalName:     "Northern Ukraine",
		Left:               595.12,
		Top:                558.36,
		Width:              126.93,
		Height:             53.14,
		Size:               7, // ~70,000 km²
		CountryID:          12,
		NeighboringRegions: []uint16{34, 36, 21, 22}, // Northern Ukrainian region
		AverageTemperature: 10.5, // +3.0°C from current ~7.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 13: Pontic Federation
	{ // 13_1
		ID:                 36,
		Name:               "Donbas Steppes",
		HistoricalName:     "Eastern Ukraine",
		Left:               654.96,
		Top:                567.53,
		Width:              81.18,
		Height:             65.73,
		Size:               5, // ~50,000 km²
		CountryID:          13,
		NeighboringRegions: []uint16{34, 35, 37, 38, 39}, // Eastern Ukrainian region
		AverageTemperature: 12.0, // +3.0°C from current ~9°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{4, 3}, // Coal (Donbas coalfields), Metal (iron ore)
	},
	{ // 13_2
		ID:                 37,
		Name:               "Azov Coastlands",
		HistoricalName:     "Southern Ukraine",
		Left:               612.89,
		Top:                615.74,
		Width:              96.86,
		Height:             66.26,
		Size:               6, // ~60,000 km²
		CountryID:          13,
		NeighboringRegions: []uint16{34, 36, 38, 39, 40}, // Southern Ukrainian coastlands
		AverageTemperature: 13.0, // +3.0°C from current ~10°C (continental)
		HasSeaConnection:   true,  // Sea of Azov coast
		ResourceIDs:        []int{3}, // Metal (iron ore deposits)
	},
	{ // 13_3
		ID:                 38,
		Name:               "Pontic Shores",
		HistoricalName:     "Black Sea Coast",
		Left:               680.88,
		Top:                615.5,
		Width:              62.19,
		Height:             67.94,
		Size:               4, // ~40,000 km²
		CountryID:          13,
		NeighboringRegions: []uint16{36, 37, 40, 46}, // Black Sea coastal region
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (temperate)
		HasSeaConnection:   true,  // Black Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 14: Crimean Khanate
	{ // 14_1
		ID:                 39,
		Name:               "Crimean Peninsula",
		HistoricalName:     "Crimea",
		Left:               623.25,
		Top:                691.51,
		Width:              86.75,
		Height:             69.45,
		Size:               6, // ~60,000 km²
		CountryID:          14,
		NeighboringRegions: []uint16{31, 36, 37, 40, 41}, // Crimean peninsula
		AverageTemperature: 15.0, // +3.0°C from current ~12°C (temperate)
		HasSeaConnection:   false, // Landlocked peninsula core (14_1)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 14_2
		ID:                 40,
		Name:               "Tauric Highlands",
		HistoricalName:     "Southern Ukraine and Crimea",
		Left:               662.5,
		Top:                655.5,
		Width:              114.8,
		Height:             78.5,
		Size:               9, // ~90,000 km²
		CountryID:          14,
		NeighboringRegions: []uint16{37, 38, 39, 41, 47}, // Southern Ukrainian highlands
		AverageTemperature: 14.5, // +3.0°C from current ~11.5°C (temperate)
		HasSeaConnection:   false, // Landlocked highland region (14_2)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 14_3
		ID:                 41,
		Name:               "Maeotian Marshes",
		HistoricalName:     "Eastern Crimea and Sea of Azov",
		Left:               732.37,
		Top:                611.03,
		Width:              84.5,
		Height:             75.0,
		Size:               8, // ~80,000 km²
		CountryID:          14,
		NeighboringRegions: []uint16{38, 39, 40, 47, 48}, // Eastern Crimean region
		AverageTemperature: 15.5, // +3.0°C from current ~12.5°C (temperate)
		HasSeaConnection:   false, // Landlocked marsh region (14_3)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 15: Wallachian Highlands
	{ // 15_1
		ID:                 42,
		Name:               "Lower Danube",
		HistoricalName:     "Southern Romania",
		Left:               591.14,
		Top:                735.8,
		Width:              76.35,
		Height:             70.67,
		Size:               5, // ~50,000 km²
		CountryID:          15,
		NeighboringRegions: []uint16{32, 39, 43, 44}, // Lower Danube region
		AverageTemperature: 14.5, // +3.0°C from current ~11.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 15_2
		ID:                 43,
		Name:               "Carpathian Slopes",
		HistoricalName:     "Transylvanian Alps",
		Left:               613.0,
		Top:                750.0,
		Width:              87.17,
		Height:             89.05,
		Size:               8, // ~80,000 km²
		CountryID:          15,
		NeighboringRegions: []uint16{32, 42, 44, 45}, // Carpathian mountain region
		AverageTemperature: 13.0, // +3.0°C from current ~10°C (mountain continental)
		HasSeaConnection:   false, // Landlocked mountain region
		ResourceIDs:        []int{3}, // Metal (Transylvanian copper and lead mining)
	},
	// Country 16: Bulgarian Empire
	{ // 16_1
		ID:                 44,
		Name:               "Thracian Plains",
		HistoricalName:     "Northern Bulgaria",
		Left:               640.3,
		Top:                742.85,
		Width:              86.77,
		Height:             54.1,
		Size:               5, // ~50,000 km²
		CountryID:          16,
		NeighboringRegions: []uint16{33, 42, 43, 45, 46}, // Northern Bulgarian plains
		AverageTemperature: 15.0, // +3.0°C from current ~12°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 16_2
		ID:                 45,
		Name:               "Rhodope Mountains",
		HistoricalName:     "Central Bulgaria",
		Left:               675.5,
		Top:                773.5,
		Width:              82.0,
		Height:             67.16,
		Size:               6, // ~60,000 km²
		CountryID:          16,
		NeighboringRegions: []uint16{33, 43, 44, 46, 48}, // Central Bulgarian mountains
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (mountain continental)
		HasSeaConnection:   false, // Landlocked mountain region
		ResourceIDs:        []int{3}, // Metal (Bulgarian copper and lead mining)
	},
	{ // 16_3
		ID:                 46,
		Name:               "Black Sea Littoral",
		HistoricalName:     "Eastern Bulgaria",
		Left:               684.0,
		Top:                824.5,
		Width:              64.64,
		Height:             62.84,
		Size:               4, // ~40,000 km²
		CountryID:          16,
		NeighboringRegions: []uint16{44, 45, 48, 49}, // Eastern Bulgarian coast
		AverageTemperature: 16.0, // +3.0°C from current ~13°C (temperate coastal)
		HasSeaConnection:   true,  // Black Sea coast
		ResourceIDs:        []int{}, // No major resources
	},
	// Country 17: Aegean Maritime League
	{ // 17_1
		ID:                 47,
		Name:               "Macedonian Highlands",
		HistoricalName:     "Northern Greece and Macedonia",
		Left:               700.98,
		Top:                698.45,
		Width:              93.65,
		Height:             90.55,
		Size:               8, // ~80,000 km²
		CountryID:          17,
		NeighboringRegions: []uint16{38, 40, 41, 48, 49}, // Northern Greek highlands
		AverageTemperature: 16.0, // +3.0°C from current ~13°C (Mediterranean mountain)
		HasSeaConnection:   false, // Landlocked highland region
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 17_2
		ID:                 48,
		Name:               "Aegean Islands",
		HistoricalName:     "Greek Islands and Eastern Mainland",
		Left:               740.0,
		Top:                716.22,
		Width:              99.08,
		Height:             77.05,
		Size:               8, // ~80,000 km²
		CountryID:          17,
		NeighboringRegions: []uint16{40, 41, 45, 46, 47, 49}, // Aegean islands and eastern Greece
		AverageTemperature: 18.5, // +3.0°C from current ~15.5°C (Mediterranean)
		HasSeaConnection:   true,  // Aegean Sea coast and islands
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 17_3
		ID:                 49,
		Name:               "Attic Peninsula",
		HistoricalName:     "Southern Greece and Athens",
		Left:               766.46,
		Top:                666.0,
		Width:              92.08,
		Height:             90.47,
		Size:               8, // ~80,000 km²
		CountryID:          17,
		NeighboringRegions: []uint16{46, 47, 48}, // Southern Greek peninsula
		AverageTemperature: 19.0, // +3.0°C from current ~16°C (Mediterranean)
		HasSeaConnection:   true,  // Mediterranean coast
		ResourceIDs:        []int{}, // No major resources
	},
	// Country 18: Aegean Maritime League (Greece)
	{ // 18_1
		ID:                 50,
		Name:               "Northern Greece",
		HistoricalName:     "Macedonia and Thessaly",
		Left:               732.96,
		Top:                784.16,
		Width:              71.54,
		Height:             58.89,
		Size:               4, // ~40,000 km²
		CountryID:          18,
		NeighboringRegions: []uint16{51, 52, 49}, // Northern Greek mainland
		AverageTemperature: 18.0, // +3.0°C from current ~15°C (Mediterranean)
		HasSeaConnection:   false, // Landlocked northern region (18_1)
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 18_2
		ID:                 51,
		Name:               "Central Greece",
		HistoricalName:     "Central Greece and Euboea",
		Left:               782.42,
		Top:                775.0,
		Width:              64.12,
		Height:             83.12,
		Size:               5, // ~50,000 km²
		CountryID:          18,
		NeighboringRegions: []uint16{50, 52, 53}, // Central Greek region
		AverageTemperature: 19.0, // +3.0°C from current ~16°C (Mediterranean)
		HasSeaConnection:   true,  // Aegean Sea coast
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 18_3
		ID:                 52,
		Name:               "Peloponnese",
		HistoricalName:     "Peloponnese Peninsula",
		Left:               723.92,
		Top:                810.5,
		Width:              76.83,
		Height:             77.5,
		Size:               6, // ~60,000 km²
		CountryID:          18,
		NeighboringRegions: []uint16{50, 51, 53, 54}, // Southern peninsula
		AverageTemperature: 19.5, // +3.0°C from current ~16.5°C (Mediterranean)
		HasSeaConnection:   true,  // Mediterranean coast
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 18_4
		ID:                 53,
		Name:               "Aegean Islands",
		HistoricalName:     "Greek Islands (Cyclades, Dodecanese)",
		Left:               700.87,
		Top:                857.0,
		Width:              76.21,
		Height:             65.04,
		Size:               5, // ~50,000 km²
		CountryID:          18,
		NeighboringRegions: []uint16{51, 52, 54}, // Island chains
		AverageTemperature: 20.0, // +3.0°C from current ~17°C (Mediterranean islands)
		HasSeaConnection:   true,  // Aegean Sea islands
		ResourceIDs:        []int{}, // No major resources
	},
	{ // 18_5
		ID:                 54,
		Name:               "Crete",
		HistoricalName:     "Crete and Southern Islands",
		Left:               719.92,
		Top:                920.37,
		Width:              38.7,
		Height:             35.51,
		Size:               1, // ~10,000 km²
		CountryID:          18,
		NeighboringRegions: []uint16{52, 53}, // Southern islands
		AverageTemperature: 20.5, // +3.0°C from current ~17.5°C (Mediterranean islands)
		HasSeaConnection:   true,  // Mediterranean Sea
		ResourceIDs:        []int{}, // No major resources
	},
	// Country 19: Muscovite Principality  
	{ // 19_1
		ID:                 55,
		Name:               "Moscow Basin",
		HistoricalName:     "Moscow region",
		Left:               570.42,
		Top:                386.0,
		Width:              59.72,
		Height:             68.0,
		Size:               4, // ~40,000 km²
		CountryID:          19,
		NeighboringRegions: []uint16{56, 57, 20}, // Central Russian heartland
		AverageTemperature: 7.0, // +3.0°C from current ~4°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 19_2
		ID:                 56,
		Name:               "Valdai Hills",
		HistoricalName:     "Northwestern Russia",
		Left:               566.5,
		Top:                414.5,
		Width:              81.55,
		Height:             85.44,
		Size:               7, // ~70,000 km²
		CountryID:          19,
		NeighboringRegions: []uint16{55, 57, 58, 59}, // Northwestern hills
		AverageTemperature: 6.5, // +3.0°C from current ~3.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 19_3
		ID:                 57,
		Name:               "Volga Bend",
		HistoricalName:     "Central Russia (Volga region)",
		Left:               559.86,
		Top:                464.5,
		Width:              62.2,
		Height:             85.5,
		Size:               5, // ~50,000 km²
		CountryID:          19,
		NeighboringRegions: []uint16{55, 56, 58, 66}, // Volga river region
		AverageTemperature: 7.5, // +3.0°C from current ~4.5°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{6}, // Oil (Volga-Urals oil fields)
	},
	{ // 19_4
		ID:                 58,
		Name:               "Oka Confluence",
		HistoricalName:     "Central Russia (Oka region)",
		Left:               516.46,
		Top:                504.02,
		Width:              88.03, // Combined with vectors
		Height:             57.22,
		Size:               5, // ~50,000 km²
		CountryID:          19,
		NeighboringRegions: []uint16{56, 57, 24}, // River confluence
		AverageTemperature: 7.0, // +3.0°C from current ~4°C (continental)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 20: Arctic Federation
	{ // 20_1
		ID:                 59,
		Name:               "White Sea Coast",
		HistoricalName:     "Northern Russia (White Sea)",
		Left:               493.0,
		Top:                348.8,
		Width:              92.1,
		Height:             78.7,
		Size:               7, // ~70,000 km²
		CountryID:          20,
		NeighboringRegions: []uint16{56, 60, 61}, // Arctic coastal region
		AverageTemperature: 3.0, // +3.0°C from current ~0°C (subarctic)
		HasSeaConnection:   true,  // White Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 20_2
		ID:                 60,
		Name:               "Karelian Forests",
		HistoricalName:     "Karelia region",
		Left:               493.9,
		Top:                408.4,
		Width:              86.6,
		Height:             75.1,
		Size:               6, // ~60,000 km²
		CountryID:          20,
		NeighboringRegions: []uint16{59, 55, 19}, // Forest region
		AverageTemperature: 4.0, // +3.0°C from current ~1°C (subarctic)
		HasSeaConnection:   false, // Landlocked forest region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 21: Siberian Republic
	{ // 21_1
		ID:                 61,
		Name:               "Yenisei Basin",
		HistoricalName:     "Central Siberia (Yenisei River)",
		Left:               602.86, // Main region coords
		Top:                210.89,
		Width:              89.05,
		Height:             106.11,
		Size:               9, // ~90,000 km²
		CountryID:          21,
		NeighboringRegions: []uint16{59, 62, 63, 64}, // Major Siberian river
		AverageTemperature: 1.0, // +3.0°C from current ~-2°C (subarctic)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{6}, // Oil (Siberian oil fields)
	},
	{ // 21_2
		ID:                 62,
		Name:               "Ob Lowlands",
		HistoricalName:     "Western Siberia (Ob River)",
		Left:               563.5,
		Top:                271.0,
		Width:              72.5,
		Height:             65.5,
		Size:               5, // ~50,000 km²
		CountryID:          21,
		NeighboringRegions: []uint16{61, 63, 64}, // Western Siberian plains
		AverageTemperature: 2.0, // +3.0°C from current ~-1°C (subarctic)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{6}, // Oil (Western Siberian oil fields)
	},
	{ // 21_3
		ID:                 63,
		Name:               "Central Siberian Plateau",
		HistoricalName:     "Central Siberian Highlands",
		Left:               550.55,
		Top:                303.82,
		Width:              119.45,
		Height:             107.48,
		Size:               13, // ~130,000 km²
		CountryID:          21,
		NeighboringRegions: []uint16{61, 62, 66, 67}, // Central Siberian highlands
		AverageTemperature: 0.5, // +3.0°C from current ~-2.5°C (subarctic)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{15}, // Rare Earths (Siberian rare earth deposits)
	},
	// Country 22: Ural Republic
	{ // 22_1
		ID:                 64,
		Name:               "Northern Urals",
		HistoricalName:     "Northern Ural Mountains",
		Left:               627.5,
		Top:                179.9,
		Width:              107.67,
		Height:             77.32,
		Size:               8, // ~80,000 km²
		CountryID:          22,
		NeighboringRegions: []uint16{61, 62, 65}, // Northern Ural mountains
		AverageTemperature: 1.5, // +3.0°C from current ~-1.5°C (mountain subarctic)
		HasSeaConnection:   false, // Landlocked mountain region
		ResourceIDs:        []int{14, 3}, // Uranium (Ural uranium deposits), Metal (iron ore)
	},
	{ // 22_2
		ID:                 65,
		Name:               "Southern Urals",
		HistoricalName:     "Southern Ural Mountains",
		Left:               648.45,
		Top:                235.92,
		Width:              97.69,
		Height:             70.19,
		Size:               7, // ~70,000 km²
		CountryID:          22,
		NeighboringRegions: []uint16{64, 66, 67}, // Southern Ural mountains
		AverageTemperature: 3.0, // +3.0°C from current ~0°C (mountain continental)
		HasSeaConnection:   false, // Landlocked mountain region
		ResourceIDs:        []int{3}, // Metal (iron ore, copper)
	},
	// Country 23: Finnish Republic
	{ // 23_1
		ID:                 66,
		Name:               "Southern Finland",
		HistoricalName:     "Southern Finland (Helsinki region)",
		Left:               695.0,
		Top:                276.0,
		Width:              70.03,
		Height:             68.5,
		Size:               5, // ~50,000 km²
		CountryID:          23,
		NeighboringRegions: []uint16{57, 63, 65, 67, 68}, // Southern Finnish region
		AverageTemperature: 7.5, // +3.0°C from current ~4.5°C (subarctic)
		HasSeaConnection:   true,  // Baltic Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 23_2
		ID:                 67,
		Name:               "Central Finland",
		HistoricalName:     "Central Finland (Tampere region)",
		Left:               667.0,
		Top:                321.99,
		Width:              70.89,
		Height:             76.68,
		Size:               5, // ~50,000 km²
		CountryID:          23,
		NeighboringRegions: []uint16{63, 65, 66, 68, 69}, // Central Finnish region
		AverageTemperature: 6.0, // +3.0°C from current ~3°C (subarctic)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 23_3
		ID:                 68,
		Name:               "Western Finland",
		HistoricalName:     "Western Finland (Turku region)",
		Left:               674.0,
		Top:                374.17,
		Width:              61.73,
		Height:             62.08,
		Size:               4, // ~40,000 km²
		CountryID:          23,
		NeighboringRegions: []uint16{66, 67, 69, 70}, // Western Finnish region
		AverageTemperature: 6.5, // +3.0°C from current ~3.5°C (subarctic)
		HasSeaConnection:   true,  // Baltic Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 23_4
		ID:                 69,
		Name:               "Northern Finland",
		HistoricalName:     "Northern Finland (Lapland)",
		Left:               715.9,
		Top:                328.9,
		Width:              61.78,
		Height:             97.1,
		Size:               6, // ~60,000 km²
		CountryID:          23,
		NeighboringRegions: []uint16{67, 68, 70, 71}, // Northern Finnish region
		AverageTemperature: 4.0, // +3.0°C from current ~1°C (subarctic)
		HasSeaConnection:   false, // Landlocked region
		ResourceIDs:        []int{15}, // Rare Earths (Lapland rare earth deposits)
	},
	// Country 24: Caucasian League
	{ // 24_1
		ID:                 70,
		Name:               "Greater Caucasus",
		Left:               702.86,
		Top:                436.72,
		Width:              67.19,
		Height:             113.43,
		Size:               8, // ~80,000 km²
		CountryID:          24,
		NeighboringRegions: []uint16{68, 69, 71, 72}, // Mountain peaks
		ResourceIDs:        []int{3}, // Metal (copper, lead mining)
	},
	{ // 24_2
		ID:                 71,
		Name:               "Lesser Caucasus",
		Left:               667.36,
		Top:                491.79,
		Width:              86.16,
		Height:             84.21,
		Size:               7, // ~70,000 km²
		CountryID:          24,
		NeighboringRegions: []uint16{69, 70, 72, 73}, // Southern mountains
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 25: Caspian Emirates
	{ // 25_1
		ID:                 72,
		Name:               "Caspian Lowlands",
		Left:               761.0,
		Top:                500.24,
		Width:              119.5,
		Height:             48.9,
		Size:               6, // ~60,000 km²
		CountryID:          25,
		NeighboringRegions: []uint16{70, 71, 73, 74, 75}, // Caspian coastal plains
		ResourceIDs:        []int{6}, // Oil (Caspian oil fields)
	},
	{ // 25_2
		ID:                 73,
		Name:               "Turkmen Highlands",
		Left:               725.48,
		Top:                522.5,
		Width:              77.16,
		Height:             104.5,
		Size:               8, // ~80,000 km²
		CountryID:          25,
		NeighboringRegions: []uint16{71, 72, 74, 75}, // Highland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 25_3
		ID:                 74,
		Name:               "Karakum Desert",
		Left:               793.27,
		Top:                525.97,
		Width:              128.23,
		Height:             84.85,
		Size:               11, // ~110,000 km²
		CountryID:          25,
		NeighboringRegions: []uint16{72, 73, 75, 76}, // Desert region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 25_4
		ID:                 75,
		Name:               "Kopet Dag",
		Left:               739.9,
		Top:                564.37,
		Width:              107.0,
		Height:             53.63,
		Size:               6, // ~60,000 km²
		CountryID:          25,
		NeighboringRegions: []uint16{72, 73, 74, 76, 79}, // Mountain range
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 26: Golden Horde Remnant
	{ // 26_1
		ID:                 76,
		Name:               "Syr Darya Valley",
		Left:               800.05,
		Top:                576.3,
		Width:              94.77,
		Height:             71.75,
		Size:               7, // ~70,000 km²
		CountryID:          26,
		NeighboringRegions: []uint16{74, 75, 77, 78, 79}, // River valley
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 26_2
		ID:                 77,
		Name:               "Kyzylkum Sands",
		Left:               873.28,
		Top:                583.5,
		Width:              64.22,
		Height:             58.75,
		Size:               4, // ~40,000 km²
		CountryID:          26,
		NeighboringRegions: []uint16{76, 78, 80}, // Desert sands
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 26_3
		ID:                 78,
		Name:               "Ferghana Basin",
		Left:               927.67,
		Top:                602.64,
		Width:              61.27,
		Height:             84.09,
		Size:               5, // ~50,000 km²
		CountryID:          26,
		NeighboringRegions: []uint16{76, 77, 80, 81}, // Fertile valley
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 27: Tatar Khanate
	{ // 27_1
		ID:                 79,
		Name:               "Aral Steppes",
		Left:               810.9,
		Top:                613.16,
		Width:              118.48,
		Height:             62.84,
		Size:               7, // ~70,000 km²
		CountryID:          27,
		NeighboringRegions: []uint16{75, 76, 80, 81}, // Steppe region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 27_2
		ID:                 80,
		Name:               "Kazakh Uplands",
		Left:               785.44,
		Top:                643.56,
		Width:              119.56,
		Height:             74.07,
		Size:               9, // ~90,000 km²
		CountryID:          27,
		NeighboringRegions: []uint16{77, 78, 79, 81}, // Upland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 27_3
		ID:                 81,
		Name:               "Tian Shan Foothills",
		Left:               893.31,
		Top:                636.0,
		Width:              61.96,
		Height:             114.87,
		Size:               7, // ~70,000 km²
		CountryID:          27,
		NeighboringRegions: []uint16{78, 79, 80}, // Mountain foothills
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 28: Yakut Federation
	{ // 28_1
		ID:                 82,
		Name:               "Lena River Basin",
		Left:               716.05,
		Top:                196.56,
		Width:              92.95,
		Height:             87.19,
		Size:               8, // ~80,000 km²
		CountryID:          28,
		NeighboringRegions: []uint16{83, 84, 64}, // Major Siberian river
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 28_2
		ID:                 83,
		Name:               "Verkhoyan Mountains",
		Left:               775.0,
		Top:                211.0,
		Width:              62.67,
		Height:             50.33,
		Size:               3, // ~30,000 km²
		CountryID:          28,
		NeighboringRegions: []uint16{82, 84, 85}, // Mountain range
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 28_3
		ID:                 84,
		Name:               "Central Yakutia",
		Left:               731.53,
		Top:                247.5,
		Width:              128.96,
		Height:             80.5,
		Size:               10, // ~100,000 km²
		CountryID:          28,
		NeighboringRegions: []uint16{82, 83, 85, 86}, // Central region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 28_4
		ID:                 85,
		Name:               "Aldan Highlands",
		Left:               758.56,
		Top:                316.0,
		Width:              84.0,
		Height:             103.0,
		Size:               9, // ~90,000 km²
		CountryID:          28,
		NeighboringRegions: []uint16{83, 84, 86, 87}, // Highland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 28_5
		ID:                 86,
		Name:               "Kolyma Delta",
		Left:               793.0,
		Top:                301.0,
		Width:              94.1,
		Height:             123.1,
		Size:               12, // ~120,000 km²
		CountryID:          28,
		NeighboringRegions: []uint16{84, 85, 87}, // Arctic delta
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 29: Mongol Successor State
	{ // 29_1
		ID:                 87,
		Name:               "Gobi Steppes",
		Left:               755.85,
		Top:                360.98,
		Width:              106.82,
		Height:             118.43,
		Size:               12, // ~120,000 km²
		CountryID:          29,
		NeighboringRegions: []uint16{85, 86, 88, 89}, // Desert steppes
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 29_2
		ID:                 88,
		Name:               "Altai Mountains",
		Left:               821.5,
		Top:                364.0,
		Width:              107.39,
		Height:             108.57,
		Size:               12, // ~120,000 km²
		CountryID:          29,
		NeighboringRegions: []uint16{87, 89, 90, 91}, // Mountain region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 29_3
		ID:                 89,
		Name:               "Khangai Range",
		Left:               752.3,
		Top:                433.27,
		Width:              125.7,
		Height:             105.23,
		Size:               13, // ~130,000 km²
		CountryID:          29,
		NeighboringRegions: []uint16{87, 88, 90}, // Mountain range
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 29_4
		ID:                 90,
		Name:               "Eastern Mongolia",
		Left:               856.86,
		Top:                427.3,
		Width:              114.59,
		Height:             131.26,
		Size:               15, // ~150,000 km²
		CountryID:          29,
		NeighboringRegions: []uint16{88, 89, 94, 95}, // Eastern steppes
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 30: Manchurian Republic
	{ // 30_1
		ID:                 91,
		Name:               "Greater Khingan",
		Left:               907.97,
		Top:                91.82,
		Width:              110.97,
		Height:             123.72,
		Size:               14, // ~140,000 km²
		CountryID:          30,
		NeighboringRegions: []uint16{92, 93, 61}, // Mountain range
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 30_2
		ID:                 92,
		Name:               "Songhua Plains",
		Left:               835.22,
		Top:                125.45,
		Width:              95.67, // Combined with vector
		Height:             142.55,
		Size:               14, // ~140,000 km²
		CountryID:          30,
		NeighboringRegions: []uint16{91, 93, 94}, // River plains
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 30_3
		ID:                 93,
		Name:               "Liaoning Peninsula",
		Left:               891.0,
		Top:                187.42,
		Width:              112.0,
		Height:             81.58,
		Size:               9, // ~90,000 km²
		CountryID:          30,
		NeighboringRegions: []uint16{91, 92, 94, 95}, // Peninsula region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 30_4
		ID:                 94,
		Name:               "Manchurian Basin",
		Left:               839.0,
		Top:                242.0,
		Width:              112.5,
		Height:             120.55,
		Size:               14, // ~140,000 km²
		CountryID:          30,
		NeighboringRegions: []uint16{90, 92, 93, 95}, // Central basin
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 31: Far Eastern Republic
	{ // 31_1
		ID:                 95,
		Name:               "Ussuri Valley",
		Left:               979.5,
		Top:                178.5,
		Width:              75.0,
		Height:             130.83,
		Size:               10, // ~100,000 km²
		CountryID:          31,
		NeighboringRegions: []uint16{90, 93, 94, 96, 97}, // River valley
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 31_2
		ID:                 96,
		Name:               "Primorye Coast",
		Left:               878.55,
		Top:                238.0,
		Width:              153.45,
		Height:             158.5,
		Size:               24, // ~240,000 km²
		CountryID:          31,
		NeighboringRegions: []uint16{95, 97, 98, 99}, // Coastal region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 31_3
		ID:                 97,
		Name:               "Sakhalin Island",
		Left:               989.0,
		Top:                231.5,
		Width:              106.5,
		Height:             137.57,
		Size:               15, // ~150,000 km²
		CountryID:          31,
		NeighboringRegions: []uint16{95, 96, 98}, // Island region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 31_4
		ID:                 98,
		Name:               "Amur Confluence",
		Left:               885.48,
		Top:                334.76,
		Width:              127.49,
		Height:             109.38,
		Size:               14, // ~140,000 km²
		CountryID:          31,
		NeighboringRegions: []uint16{96, 97, 99, 100}, // River confluence
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 31_5
		ID:                 99,
		Name:               "Khabarovsk Territory",
		Left:               919.73,
		Top:                362.5,
		Width:              133.69,
		Height:             122.5,
		Size:               16, // ~160,000 km²
		CountryID:          31,
		NeighboringRegions: []uint16{96, 98, 100, 103}, // Territory region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 32: Korean Federation
	{ // 32_1
		ID:                 100,
		Name:               "Pyongyang Plains",
		Left:               1016.92,
		Top:                322.62,
		Width:              146.58,
		Height:             102.88,
		Size:               15, // ~150,000 km²
		CountryID:          32,
		NeighboringRegions: []uint16{98, 99, 101, 102}, // Northern Korea
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 32_2
		ID:                 101,
		Name:               "Seoul Metropolitan",
		Left:               979.67,
		Top:                399.5,
		Width:              150.83,
		Height:             105.2,
		Size:               16, // ~160,000 km²
		CountryID:          32,
		NeighboringRegions: []uint16{100, 102, 107}, // Central Korea
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 32_3
		ID:                 102,
		Name:               "Busan Coastal",
		Left:               1098.0,
		Top:                389.31,
		Width:              113.64,
		Height:             80.88,
		Size:               9, // ~90,000 km²
		CountryID:          32,
		NeighboringRegions: []uint16{100, 101, 107}, // Southern Korea
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 33: Yangtze Republic
	{ // 33_1
		ID:                 103,
		Name:               "Three Gorges",
		Left:               910.67,
		Top:                451.92,
		Width:              126.83,
		Height:             84.46,
		Size:               11, // ~110,000 km²
		CountryID:          33,
		NeighboringRegions: []uint16{99, 104, 105, 106}, // River gorges
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 33_2
		ID:                 104,
		Name:               "Wuhan Basin",
		Left:               1005.0,
		Top:                466.42,
		Width:              87.5,
		Height:             129.58,
		Size:               11, // ~110,000 km²
		CountryID:          33,
		NeighboringRegions: []uint16{103, 105, 106, 107}, // River basin
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 33_3
		ID:                 105,
		Name:               "Yangtze Delta",
		Left:               879.46,
		Top:                515.3,
		Width:              140.09,
		Height:             124.17,
		Size:               17, // ~170,000 km²
		CountryID:          33,
		NeighboringRegions: []uint16{103, 104, 106, 107}, // River delta
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 33_4
		ID:                 106,
		Name:               "Dongting Lake",
		Left:               1010.59,
		Top:                507.0,
		Width:              77.41,
		Height:             131.16,
		Size:               10, // ~100,000 km²
		CountryID:          33,
		NeighboringRegions: []uint16{103, 104, 105, 107}, // Lake region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 34: Yellow River State
	{ // 34_1
		ID:                 107,
		Name:               "Yellow River Delta",
		Left:               1032.8,
		Top:                589.58,
		Width:              100.04,
		Height:             93.49,
		Size:               9, // ~90,000 km²
		CountryID:          34,
		NeighboringRegions: []uint16{101, 102, 104, 105, 106, 108}, // River delta
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 34_2
		ID:                 108,
		Name:               "Shandong Peninsula",
		Left:               952.3,
		Top:                585.43,
		Width:              93.2,
		Height:             144.07,
		Size:               13, // ~130,000 km²
		CountryID:          34,
		NeighboringRegions: []uint16{105, 107, 109, 110}, // Peninsula
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 34_3
		ID:                 109,
		Name:               "Henan Plains",
		Left:               980.5,
		Top:                653.0,
		Width:              105.5,
		Height:             87.0,
		Size:               9, // ~90,000 km²
		CountryID:          34,
		NeighboringRegions: []uint16{107, 108, 110, 111}, // Central plains
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 34_4
		ID:                 110,
		Name:               "Hebei Highlands",
		Left:               1056.0,
		Top:                670.0,
		Width:              107.83,
		Height:             64.75,
		Size:               7, // ~70,000 km²
		CountryID:          34,
		NeighboringRegions: []uint16{108, 109, 111}, // Highland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 35: Min Republic
	{ // 35_1
		ID:                 111,
		Name:               "Fujian Coast",
		Left:               1018.92,
		Top:                723.06,
		Width:              122.58,
		Height:             77.03,
		Size:               9, // ~90,000 km²
		CountryID:          35,
		NeighboringRegions: []uint16{109, 110, 112, 113}, // Coastal region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 35_2
		ID:                 112,
		Name:               "Taiwan Strait",
		Left:               1113.97,
		Top:                711.36,
		Width:              90.14,
		Height:             96.97,
		Size:               9, // ~90,000 km²
		CountryID:          35,
		NeighboringRegions: []uint16{111, 113, 114}, // Strait region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 36: Armenian Highland Republic  
	{ // 36_1
		ID:                 113,
		Name:               "Western Armenia",
		HistoricalName:     "Western Armenian Highlands",
		Left:               1113.47,
		Top:                765.51,
		Width:              72.3,
		Height:             92.49,
		Size:               7, // ~70,000 km²
		CountryID:          36,
		NeighboringRegions: []uint16{111, 112, 114, 115}, // Western Armenian region
		AverageTemperature: 12.0, // +3.0°C from current ~9°C (highland continental)
		HasSeaConnection:   false, // Landlocked highland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 36_2
		ID:                 114,
		Name:               "Eastern Armenia", 
		HistoricalName:     "Eastern Armenian Highlands",
		Left:               1151.5,
		Top:                777.8,
		Width:              79.78,
		Height:             95.9,
		Size:               8, // ~80,000 km²
		CountryID:          36,
		NeighboringRegions: []uint16{112, 113, 115}, // Eastern Armenian region
		AverageTemperature: 11.5, // +3.0°C from current ~8.5°C (highland continental)
		HasSeaConnection:   false, // Landlocked highland region
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 37: Eastern Turkish Republic
	{ // 37_1
		ID:                 115,
		Name:               "Eastern Anatolia",
		HistoricalName:     "Eastern Turkey (Erzurum region)",
		Left:               1050.47,
		Top:                767.16,
		Width:              69.94,
		Height:             64.73,
		Size:               5, // ~50,000 km²
		CountryID:          37,
		NeighboringRegions: []uint16{113, 114, 116, 117, 119}, // Eastern Anatolian region
		AverageTemperature: 13.0, // +3.0°C from current ~10°C (highland continental)
		HasSeaConnection:   true,  // Black Sea coast
		ResourceIDs:        []int{3}, // Metal (copper, iron ore)
	},
	{ // 37_2
		ID:                 116,
		Name:               "Pontus Region",
		HistoricalName:     "Northern Turkey (Black Sea coast)",
		Left:               1050.16,
		Top:                802.5,
		Width:              96.34,
		Height:             72.5,
		Size:               7, // ~70,000 km²
		CountryID:          37,
		NeighboringRegions: []uint16{115, 117, 118, 119}, // Black Sea coastal region
		AverageTemperature: 15.0, // +3.0°C from current ~12°C (temperate coastal)
		HasSeaConnection:   false, // Landlocked inland region (37_2)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 37_3
		ID:                 117,
		Name:               "Upper Euphrates",
		HistoricalName:     "Eastern Turkey (Euphrates region)",
		Left:               1009.0,
		Top:                785.5,
		Width:              73.0,
		Height:             77.5,
		Size:               6, // ~60,000 km²
		CountryID:          37,
		NeighboringRegions: []uint16{115, 116, 118, 119, 120}, // River valley region
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (continental)
		HasSeaConnection:   true,  // Access to Black Sea via rivers
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 37_4
		ID:                 118,
		Name:               "Armenian Plateau",
		HistoricalName:     "Turkish-Armenian border region",
		Left:               1012.44,
		Top:                834.0,
		Width:              78.56,
		Height:             77.8,
		Size:               6, // ~60,000 km²
		CountryID:          37,
		NeighboringRegions: []uint16{116, 117, 120, 121}, // Border plateau region
		AverageTemperature: 12.5, // +3.0°C from current ~9.5°C (highland continental)
		HasSeaConnection:   false, // Landlocked plateau region (37_4)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 38: Southern Turkish Republic
	{ // 38_1
		ID:                 119,
		Name:               "Western Anatolia",
		HistoricalName:     "Western Turkey (Aegean region)",
		Left:               944.3,
		Top:                795.8,
		Width:              85.18,
		Height:             63.9,
		Size:               5, // ~50,000 km²
		CountryID:          38,
		NeighboringRegions: []uint16{115, 116, 117, 120, 121, 123}, // Western Anatolian region
		AverageTemperature: 17.0, // +3.0°C from current ~14°C (Mediterranean climate)
		HasSeaConnection:   true,  // Aegean Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 38_2
		ID:                 120,
		Name:               "Lycian Coast",
		HistoricalName:     "Southern Turkey (Mediterranean coast)",
		Left:               915.59,
		Top:                800.0,
		Width:              57.91,
		Height:             84.0,
		Size:               5, // ~50,000 km²
		CountryID:          38,
		NeighboringRegions: []uint16{117, 118, 119, 121, 122}, // Mediterranean coastal region
		AverageTemperature: 19.0, // +3.0°C from current ~16°C (Mediterranean coast)
		HasSeaConnection:   true,  // Mediterranean Sea coast
		ResourceIDs:        []int{7}, // Cement (limestone quarries)
	},
	{ // 38_3
		ID:                 121,
		Name:               "Pamphylia",
		HistoricalName:     "South-central Turkey",
		Left:               926.5,
		Top:                874.0,
		Width:              67.0,
		Height:             66.07,
		Size:               4, // ~40,000 km²
		CountryID:          38,
		NeighboringRegions: []uint16{118, 119, 120, 122, 123}, // Central southern region
		AverageTemperature: 18.5, // +3.0°C from current ~15.5°C (Mediterranean)
		HasSeaConnection:   true,  // Access to Mediterranean coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 38_4
		ID:                 122,
		Name:               "Cilicia",
		HistoricalName:     "Eastern Mediterranean Turkey",
		Left:               965.0,
		Top:                843.95,
		Width:              75.37,
		Height:             89.21,
		Size:               7, // ~70,000 km²
		CountryID:          38,
		NeighboringRegions: []uint16{120, 121, 123}, // Eastern Mediterranean region
		AverageTemperature: 18.0, // +3.0°C from current ~15°C (Mediterranean)
		HasSeaConnection:   true,  // Mediterranean Sea coast
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 39: Western Turkish Republic
	{ // 39_1
		ID:                 123,
		Name:               "Bosphorus Region",
		HistoricalName:     "Northwestern Turkey (Istanbul region)",
		Left:               842.45,
		Top:                811.0,
		Width:              96.03,
		Height:             82.02,
		Size:               8, // ~80,000 km²
		CountryID:          39,
		NeighboringRegions: []uint16{119, 121, 122, 124, 125}, // Straits region
		AverageTemperature: 16.0, // +3.0°C from current ~13°C (temperate)
		HasSeaConnection:   true,  // Bosphorus and Black Sea
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 39_2
		ID:                 124,
		Name:               "Marmara Region",
		HistoricalName:     "Western Turkey (Sea of Marmara)",
		Left:               804.96,
		Top:                867.0,
		Width:              75.12,
		Height:             97.27,
		Size:               7, // ~70,000 km²
		CountryID:          39,
		NeighboringRegions: []uint16{123, 125, 126}, // Marmara Sea region
		AverageTemperature: 16.5, // +3.0°C from current ~13.5°C (temperate maritime)
		HasSeaConnection:   true,  // Sea of Marmara
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 39_3
		ID:                 125,
		Name:               "Central Anatolia",
		HistoricalName:     "Central Turkey (Ankara region)",
		Left:               871.0,
		Top:                853.28,
		Width:              68.0,
		Height:             69.1,
		Size:               5, // ~50,000 km²
		CountryID:          39,
		NeighboringRegions: []uint16{123, 124, 126}, // Central Anatolian plateau
		AverageTemperature: 14.0, // +3.0°C from current ~11°C (continental)
		HasSeaConnection:   false, // Landlocked central region (39_3)
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 39_4
		ID:                 126,
		Name:               "Gallipoli Peninsula",
		HistoricalName:     "European Turkey (Thrace)",
		Left:               850.97,
		Top:                912.59,
		Width:              112.16,
		Height:             43.55,
		Size:               5, // ~50,000 km²
		CountryID:          39,
		NeighboringRegions: []uint16{124, 125}, // European Turkish region
		AverageTemperature: 15.5, // +3.0°C from current ~12.5°C (temperate)
		HasSeaConnection:   true,  // Dardanelles and Aegean Sea
		ResourceIDs:        []int{}, // No major strategic resources
	},
	// Country 40: Corsican Maritime Republic
	{ // 40_1
		ID:                 127,
		Name:               "Northern Corsica",
		Left:               481.0,
		Top:                824.33,
		Width:              39.53,
		Height:             94.17,
		Size:               4, // ~40,000 km²
		CountryID:          40,
		NeighboringRegions: []uint16{128, 1, 4}, // Northern island
		ResourceIDs:        []int{}, // No major strategic resources
	},
	{ // 40_2
		ID:                 128,
		Name:               "Southern Corsica",
		Left:               465.94,
		Top:                885.62,
		Width:              48.61,
		Height:             71.16,
		Size:               3, // ~30,000 km²
		CountryID:          40,
		NeighboringRegions: []uint16{127, 1}, // Southern island
		ResourceIDs:        []int{}, // No major strategic resources
	},
} 
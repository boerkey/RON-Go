package data

import "ron/models"

var Countries = []models.Country{
	{
		ID:             1,
		Name:           "Portuguese Republic",
		HistoricalName: "Portugal",
		Left:           192.51, // Leftmost region boundary
		Top:            771.98, // Topmost region boundary
		Width:          86.73,  // 279.24 - 192.51 (rightmost - leftmost)
		Height:         135.56, // 907.54 - 771.98 (bottommost - topmost)
		Size:           13,     // Sum of regions: 3+7+3 = 13 (130,000 km²)
		Regions:        []uint16{1, 2, 3}, // Matching your Figma regions 1_1, 1_2, 1_3
	},
	{
		ID:             2,
		Name:           "Spanish Kingdom",
		HistoricalName: "Spain",
		Left:           227.36, // Leftmost region boundary
		Top:            761.0,  // Topmost region boundary
		Width:          190.87, // 418.23 - 227.36 (rightmost - leftmost)
		Height:         174.13, // 935.13 - 761.0 (bottommost - topmost)
		Size:           35,     // Sum of regions: 13+9+8+5 = 35 (350,000 km²)
		Regions:        []uint16{4, 5, 6, 7}, // Regions 2_1, 2_2, 2_3, 2_4
	},
	{
		ID:             3,
		Name:           "French Republic",
		HistoricalName: "France",
		Left:           320.83, // Leftmost region boundary
		Top:            657.27, // Topmost region boundary
		Width:          133.16, // 453.99 - 320.83 (rightmost - leftmost)
		Height:         172.0,  // 829.27 - 657.27 (bottommost - topmost)
		Size:           28,     // Sum of regions: 12+9+7 = 28 (280,000 km²)
		Regions:        []uint16{8, 9, 10}, // Regions 3_1, 3_2, 3_3
	},
	{
		ID:             4,
		Name:           "German Federation",
		HistoricalName: "Germany",
		Left:           402.2,  // Leftmost region boundary
		Top:            627.73, // Topmost region boundary
		Width:          134.8,  // 537.0 - 402.2 (rightmost - leftmost)
		Height:         189.32, // 817.05 - 627.73 (bottommost - topmost)
		Size:           26,     // Sum of regions: 7+7+7+5 = 26 (260,000 km²)
		Regions:        []uint16{11, 12, 13, 14}, // Regions 4_1, 4_2, 4_3, 4_4
	},
	{
		ID:             5,
		Name:           "British Isles Federation",
		HistoricalName: "United Kingdom",
		Left:           304.83, // Leftmost region boundary
		Top:            595.96, // Topmost region boundary
		Width:          76.73,  // 381.56 - 304.83 (rightmost - leftmost)
		Height:         74.18,  // 670.14 - 595.96 (bottommost - topmost)
		Size:           6,      // Sum of regions: 3+3 = 6 (60,000 km²)
		Regions:        []uint16{15, 16}, // Regions 5_1, 5_2
	},
	{
		ID:             6,
		Name:           "Danish-Swedish Union",
		HistoricalName: "Denmark and Southern Sweden",
		Left:           380.93, // Leftmost region boundary
		Top:            548.0,  // Topmost region boundary
		Width:          117.62, // 498.55 - 380.93 (rightmost - leftmost)
		Height:         96.79,  // 644.79 - 548.0 (bottommost - topmost)
		Size:           11,     // Sum of regions: 7+4 = 11 (110,000 km²)
		Regions:        []uint16{17, 18}, // Regions 6_1, 6_2
	},
	{
		ID:             7,
		Name:           "Nordic Federation",
		HistoricalName: "Norway and Northern Sweden",
		Left:           405.97, // Leftmost region boundary
		Top:            443.19, // Topmost region boundary
		Width:          68.07,  // 474.07 - 405.97 (rightmost - leftmost)
		Height:         137.85, // 581.04 - 443.19 (bottommost - topmost)
		Size:           8,      // Sum of regions: 5+3 = 8 (80,000 km²)
		Regions:        []uint16{19, 20}, // Regions 7_1, 7_2
	},
	{
		ID:             8,
		Name:           "Polish-Baltic Commonwealth",
		HistoricalName: "Poland and Baltic States",
		Left:           475.4,  // Leftmost region boundary
		Top:            549.47, // Topmost region boundary
		Width:          134.63, // 610.0 - 475.4 (rightmost - leftmost)
		Height:         131.68, // 681.15 - 549.47 (bottommost - topmost)
		Size:           18,     // Sum of regions: 5+4+2+7 = 18 (180,000 km²)
		Regions:        []uint16{21, 22, 23, 24}, // Regions 8_1, 8_2, 8_3, 8_4
	},
	{
		ID:             9,
		Name:           "Carpathian League",
		HistoricalName: "Czech Republic and Slovakia",
		Left:           483.08, // Leftmost region boundary
		Top:            659.98, // Topmost region boundary
		Width:          89.54,  // 572.62 - 483.08 (rightmost - leftmost)
		Height:         67.28,  // 727.26 - 659.98 (bottommost - topmost)
		Size:           8,      // Sum of regions: 5+3 = 8 (80,000 km²)
		Regions:        []uint16{25, 26}, // Regions 9_1, 9_2
	},
	{
		ID:             10,
		Name:           "Pannonian Federation",
		HistoricalName: "Hungary and surrounding regions",
		Left:           521.9,  // Leftmost region boundary
		Top:            645.55, // Topmost region boundary
		Width:          155.94, // 677.84 - 521.9 (rightmost - leftmost)
		Height:         104.46, // 750.01 - 645.55 (bottommost - topmost)
		Size:           14,     // Sum of regions: 4+4+4+2 = 14 (140,000 km²)
		Regions:        []uint16{27, 28, 29, 30}, // Regions 10_1, 10_2, 10_3, 10_4
	},
	{
		ID:             11,
		Name:           "Danubian Principalities",
		HistoricalName: "Romania and Moldova",
		Left:           515.11, // Leftmost region boundary
		Top:            737.27, // Topmost region boundary
		Width:          152.17, // 667.28 - 515.11 (rightmost - leftmost)
		Height:         230.64, // 967.91 - 737.27 (bottommost - topmost)
		Size:           24,     // Sum of regions: 6+7+11 = 24 (240,000 km²)
		Regions:        []uint16{31, 32, 33}, // Regions 11_1, 11_2, 11_3
	},
	{
		ID:             12,
		Name:           "Kievan Rus Republic",
		HistoricalName: "Ukraine (Northern regions)",
		Left:           595.12, // Leftmost region boundary
		Top:            558.36, // Topmost region boundary
		Width:          126.93, // 722.05 - 595.12 (rightmost - leftmost)
		Height:         92.46,  // 650.82 - 558.36 (bottommost - topmost)
		Size:           12,     // Sum of regions: 5+7 = 12 (120,000 km²)
		Regions:        []uint16{34, 35}, // Regions 12_1, 12_2
	},
	{
		ID:             13,
		Name:           "Pontic Federation",
		HistoricalName: "Ukraine (Eastern regions)",
		Left:           612.89, // Leftmost region boundary
		Top:            567.53, // Topmost region boundary
		Width:          130.18, // 743.07 - 612.89 (rightmost - leftmost)
		Height:         115.91, // 683.44 - 567.53 (bottommost - topmost)
		Size:           15,     // Sum of regions: 5+6+4 = 15 (150,000 km²)
		Regions:        []uint16{36, 37, 38}, // Regions 13_1, 13_2, 13_3
	},
	{
		ID:             14,
		Name:           "Crimean Khanate",
		HistoricalName: "Crimea and Southern Ukraine",
		Left:           623.25, // Leftmost region boundary
		Top:            611.03, // Updated top to include 14_3
		Width:          193.25, // 816.87 - 623.25 (rightmost - leftmost) 
		Height:         122.47, // 733.5 - 611.03 (bottommost - topmost)
		Size:           23,     // Sum of regions: 6+9+8 = 23 (230,000 km²)
		Regions:        []uint16{39, 40, 41}, // Regions 14_1, 14_2, 14_3
	},
	{
		ID:             15,
		Name:           "Wallachian Highlands",
		HistoricalName: "Southern Romania",
		Left:           591.14, // Leftmost region boundary
		Top:            735.8,  // Topmost region boundary
		Width:          109.03, // 700.17 - 591.14 (rightmost - leftmost)
		Height:         103.25, // 839.05 - 735.8 (bottommost - topmost)
		Size:           13,     // Sum of regions: 5+8 = 13 (130,000 km²)
		Regions:        []uint16{42, 43}, // Regions 15_1, 15_2
	},
	{
		ID:             16,
		Name:           "Bulgarian Empire",
		HistoricalName: "Bulgaria and parts of the Balkans",
		Left:           640.3,  // Leftmost region boundary
		Top:            742.85, // Topmost region boundary
		Width:          117.2,  // 757.5 - 640.3 (rightmost - leftmost)
		Height:         144.49, // 887.34 - 742.85 (bottommost - topmost)
		Size:           15,     // Sum of regions: 5+6+4 = 15 (150,000 km²)
		Regions:        []uint16{44, 45, 46}, // Regions 16_1, 16_2, 16_3
	},
	{
		ID:             17,
		Name:           "Aegean Maritime League",
		HistoricalName: "Greece and Aegean Islands",
		Left:           700.98, // Leftmost region boundary
		Top:            666.0,  // Topmost region boundary
		Width:          157.56, // 858.54 - 700.98 (rightmost - leftmost)
		Height:         127.27, // 793.27 - 666.0 (bottommost - topmost)
		Size:           24,     // Sum of regions: 8+8+8 = 24 (240,000 km²)
		Regions:        []uint16{47, 48, 49}, // Regions 17_1, 17_2, 17_3
	},
	{
		ID:             18,
		Name:           "Aegean Maritime League",
		HistoricalName: "Greece",
		Left:           700.87, // Leftmost region boundary
		Top:            775.0,  // Topmost region boundary
		Width:          145.67, // 846.54 - 700.87 (rightmost - leftmost)
		Height:         180.88, // 955.88 - 775.0 (bottommost - topmost)
		Size:           21,     // Sum of regions: 4+5+6+5+1 = 21 (210,000 km²) - Greek regions
		Regions:        []uint16{50, 51, 52, 53, 54}, // Regions 18_1, 18_2, 18_3, 18_4, 18_5
	},
	{
		ID:             19,
		Name:           "Muscovite Principality",
		Left:           516.46, // Leftmost region boundary
		Top:            386.0,  // Topmost region boundary
		Width:          113.68, // 630.14 - 516.46 (rightmost - leftmost)
		Height:         168.5,  // 554.5 - 386.0 (bottommost - topmost)
		Size:           28,     // Sum of regions: 4+7+6+5+4+2 = 28 (280,000 km²)
		Regions:        []uint16{55, 56, 57, 58}, // Regions 19_1, 19_2, 19_3, 19_4
	},
	{
		ID:             20,
		Name:           "Arctic Federation",
		Left:           493.0,  // Leftmost region boundary
		Top:            348.8,  // Topmost region boundary
		Width:          87.5,   // 580.5 - 493.0 (rightmost - leftmost)
		Height:         134.6,  // 483.4 - 348.8 (bottommost - topmost)
		Size:           15,     // Sum of regions: 7+8 = 15 (150,000 km²)
		Regions:        []uint16{59, 60}, // Regions 20_1, 20_2
	},
	{
		ID:             21,
		Name:           "Siberian Republic",
		Left:           550.55, // Leftmost region boundary (accounting for vectors)
		Top:            210.89, // Topmost region boundary
		Width:          141.36, // 691.91 - 550.55 (rightmost - leftmost)
		Height:         200.59, // 411.48 - 210.89 (bottommost - topmost)
		Size:           32,     // Sum of regions: 9+7+12 = 28 (280,000 km²) - estimated
		Regions:        []uint16{61, 62, 63}, // Regions 21_1, 21_2, 21_3
	},
	{
		ID:             22,
		Name:           "Ural Republic",
		Left:           627.5,  // Leftmost region boundary
		Top:            179.9,  // Topmost region boundary
		Width:          118.64, // 746.14 - 627.5 (rightmost - leftmost)
		Height:         126.21, // 306.11 - 179.9 (bottommost - topmost)
		Size:           15,     // Sum of regions: 8+7 = 15 (150,000 km²)
		Regions:        []uint16{64, 65}, // Regions 22_1, 22_2
	},
	{
		ID:             23,
		Name:           "Finnish Republic",
		HistoricalName: "Finland",
		Left:           667.0,  // Leftmost region boundary
		Top:            276.0,  // Topmost region boundary
		Width:          110.68, // 777.68 - 667.0 (rightmost - leftmost)
		Height:         160.25, // 436.25 - 276.0 (bottommost - topmost)
		Size:           26,     // Sum of regions: 5+6+4+6 = 21 (210,000 km²) - estimated
		Regions:        []uint16{66, 67, 68, 69}, // Regions 23_1, 23_2, 23_3, 23_4
	},
	{
		ID:             24,
		Name:           "Caucasian League",
		Left:           667.36, // Leftmost region boundary
		Top:            436.72, // Topmost region boundary
		Width:          102.69, // 770.05 - 667.36 (rightmost - leftmost)
		Height:         139.28, // 576.0 - 436.72 (bottommost - topmost)
		Size:           19,     // Sum of regions: 8+8 = 16 (160,000 km²) - estimated
		Regions:        []uint16{70, 71}, // Regions 24_1, 24_2
	},
	{
		ID:             25,
		Name:           "Caspian Emirates",
		Left:           725.48, // Leftmost region boundary
		Top:            500.24, // Topmost region boundary
		Width:          195.75, // 921.23 - 725.48 (rightmost - leftmost)
		Height:         126.76, // 627.0 - 500.24 (bottommost - topmost)
		Size:           37,     // Sum of regions: 8+8+13+8 = 37 (370,000 km²) - estimated
		Regions:        []uint16{72, 73, 74, 75}, // Regions 25_1, 25_2, 25_3, 25_4
	},
	{
		ID:             26,
		Name:           "Belarusian-Russian Federation",
		HistoricalName: "Belarus and Western Russia",
		Left:           800.05, // Leftmost region boundary
		Top:            576.3,  // Topmost region boundary
		Width:          188.89, // 988.94 - 800.05 (rightmost - leftmost)
		Height:         110.43, // 686.73 - 576.3 (bottommost - topmost)
		Size:           20,     // Sum of regions: 7+4+5 = 16 (160,000 km²) - estimated
		Regions:        []uint16{76, 77, 78}, // Regions 26_1, 26_2, 26_3
	},
	{
		ID:             27,
		Name:           "Ukrainian Republic",
		HistoricalName: "Ukraine",
		Left:           785.44, // Leftmost region boundary
		Top:            613.16, // Topmost region boundary
		Width:          169.87, // 955.31 - 785.44 (rightmost - leftmost)
		Height:         137.71, // 750.87 - 613.16 (bottommost - topmost)
		Size:           32,     // Sum of regions: 7+9+11 = 27 (270,000 km²) - estimated
		Regions:        []uint16{79, 80, 81}, // Regions 27_1, 27_2, 27_3
	},
	{
		ID:             28,
		Name:           "Russian Northern Republic",
		Left:           716.05, // Leftmost region boundary
		Top:            196.56, // Topmost region boundary
		Width:          171.05, // 887.1 - 716.05 (rightmost - leftmost)
		Height:         227.44, // 424.0 - 196.56 (bottommost - topmost)
		Size:           46,     // Sum of regions: 8+3+10+9+12 = 42 (420,000 km²) - estimated
		Regions:        []uint16{82, 83, 84, 85, 86}, // Regions 28_1, 28_2, 28_3, 28_4, 28_5
	},
	{
		ID:             29,
		Name:           "Eastern Russian Federation",
		Left:           752.3,  // Leftmost region boundary
		Top:            360.98, // Topmost region boundary
		Width:          219.25, // 971.55 - 752.3 (rightmost - leftmost)
		Height:         197.58, // 558.56 - 360.98 (bottommost - topmost)
		Size:           47,     // Sum of regions: 12+12+13+10 = 47 (470,000 km²) - estimated
		Regions:        []uint16{87, 88, 89, 90}, // Regions 29_1, 29_2, 29_3, 29_4
	},
	{
		ID:             30,
		Name:           "Northwestern Russian State",
		Left:           835.22, // Leftmost region boundary (accounting for vectors)
		Top:            91.82,  // Topmost region boundary
		Width:          182.72, // 1017.94 - 835.22 (rightmost - leftmost)
		Height:         270.73, // 362.55 - 91.82 (bottommost - topmost)
		Size:           42,     // Sum of regions: 11+14+8+9 = 42 (420,000 km²) - estimated
		Regions:        []uint16{91, 92, 93, 94}, // Regions 30_1, 30_2, 30_3, 30_4
	},
	{
		ID:             31,
		Name:           "Eastern European Federation",
		Left:           878.55, // Leftmost region boundary
		Top:            178.5,  // Topmost region boundary
		Width:          175.87, // 1054.42 - 878.55 (rightmost - leftmost)
		Height:         306.5,  // 485.0 - 178.5 (bottommost - topmost)
		Size:           73,     // Sum of regions: 10+24+13+11+15 = 73 (730,000 km²) - estimated
		Regions:        []uint16{95, 96, 97, 98, 99}, // Regions 31_1, 31_2, 31_3, 31_4, 31_5
	},
	{
		ID:             32,
		Name:           "Caucasian Federation",
		Left:           979.67, // Leftmost region boundary
		Top:            322.62, // Topmost region boundary
		Width:          232.47, // 1212.14 - 979.67 (rightmost - leftmost)
		Height:         182.08, // 504.7 - 322.62 (bottommost - topmost)
		Size:           39,     // Sum of regions: 15+15+9 = 39 (390,000 km²) - estimated
		Regions:        []uint16{100, 101, 102}, // Regions 32_1, 32_2, 32_3
	},
	{
		ID:             33,
		Name:           "Armenian Highland Republic",
		Left:           879.46, // Leftmost region boundary
		Top:            451.92, // Topmost region boundary
		Width:          208.64, // 1088.1 - 879.46 (rightmost - leftmost)
		Height:         186.24, // 638.16 - 451.92 (bottommost - topmost)
		Size:           38,     // Sum of regions: 8+13+12+5 = 38 (380,000 km²) - estimated
		Regions:        []uint16{103, 104, 105, 106}, // Regions 33_1, 33_2, 33_3, 33_4
	},
	{
		ID:             34,
		Name:           "Georgian Federation",
		Left:           952.3,  // Leftmost region boundary
		Top:            585.43, // Topmost region boundary
		Width:          180.53, // 1132.83 - 952.3 (rightmost - leftmost)
		Height:         148.57, // 734.0 - 585.43 (bottommost - topmost)
		Size:           33,     // Sum of regions: 9+13+9+8 = 39 (390,000 km²) - estimated
		Regions:        []uint16{107, 108, 109, 110}, // Regions 34_1, 34_2, 34_3, 34_4
	},
	{
		ID:             35,
		Name:           "Azerbaijani Republic",
		Left:           1018.92, // Leftmost region boundary
		Top:            711.36,  // Topmost region boundary
		Width:          185.19,  // 1204.11 - 1018.92 (rightmost - leftmost)
		Height:         88.73,   // 800.09 - 711.36 (bottommost - topmost)
		Size:           18,      // Sum of regions: 9+9 = 18 (180,000 km²) - estimated
		Regions:        []uint16{111, 112}, // Regions 35_1, 35_2
	},
	{
		ID:             36,
		Name:           "Armenian Highland Republic",
		HistoricalName: "Armenia",
		Left:           1113.47, // Leftmost region boundary
		Top:            765.51,  // Topmost region boundary
		Width:          117.81,  // 1231.28 - 1113.47 (rightmost - leftmost)
		Height:         108.19,  // 873.7 - 765.51 (bottommost - topmost)
		Size:           15,      // Sum of regions: 7+8 = 15 (150,000 km²) - Armenian regions
		Regions:        []uint16{113, 114}, // Regions 36_1, 36_2
	},
	{
		ID:             37,
		Name:           "Eastern Turkish Republic",
		HistoricalName: "Eastern Turkey",
		Left:           1009.0,  // Leftmost region boundary
		Top:            767.16,  // Topmost region boundary
		Width:          137.5,   // 1146.5 - 1009.0 (rightmost - leftmost)
		Height:         144.64,  // 911.8 - 767.16 (bottommost - topmost)
		Size:           28,      // Sum of regions: 6+7+7+8 = 28 (280,000 km²) - estimated
		Regions:        []uint16{115, 116, 117, 118}, // Regions 37_1, 37_2, 37_3, 37_4
	},
	{
		ID:             38,
		Name:           "Southern Turkish Republic",
		HistoricalName: "Southern Turkey",
		Left:           915.59, // Leftmost region boundary
		Top:            795.8,  // Topmost region boundary
		Width:          113.89, // 1029.48 - 915.59 (rightmost - leftmost)
		Height:         144.27, // 940.07 - 795.8 (bottommost - topmost)
		Size:           25,     // Sum of regions: 5+6+7+7 = 25 (250,000 km²) - estimated
		Regions:        []uint16{119, 120, 121, 122}, // Regions 38_1, 38_2, 38_3, 38_4
	},
	{
		ID:             39,
		Name:           "Western Turkish Republic",
		HistoricalName: "Western Turkey",
		Left:           804.96, // Leftmost region boundary
		Top:            811.0,  // Topmost region boundary
		Width:          158.2,  // 963.16 - 804.96 (rightmost - leftmost)
		Height:         145.14, // 956.14 - 811.0 (bottommost - topmost)
		Size:           31,     // Sum of regions: 8+7+7+9 = 31 (310,000 km²) - estimated
		Regions:        []uint16{123, 124, 125, 126}, // Regions 39_1, 39_2, 39_3, 39_4
	},
	{
		ID:             40,
		Name:           "Corsican Maritime Republic",
		Left:           465.94, // Leftmost region boundary
		Top:            824.33, // Topmost region boundary
		Width:          55.61,  // 521.55 - 465.94 (rightmost - leftmost)
		Height:         132.45, // 956.78 - 824.33 (bottommost - topmost)
		Size:           7,      // Sum of regions: 4+3 = 7 (70,000 km²) - estimated
		Regions:        []uint16{127, 128}, // Regions 40_1, 40_2
	},
}
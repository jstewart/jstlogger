package dxcc

import "slices"

// entityNames is the ADIF 3.1.8 DXCC_Entity_Code enumeration, from the
// enumerations_dxcc_entity_code export in ADIF's resources
// (https://adif.org.uk/318/), with each entity's name as ADIF lists it.
// Deleted entities are included, since older QSOs count for them. Code 0,
// "none", is left out: it means the station is in no DXCC entity.
var entityNames = map[int]string{
	1:   "CANADA",
	2:   "ABU AIL IS.", // deleted
	3:   "AFGHANISTAN",
	4:   "AGALEGA & ST. BRANDON IS.",
	5:   "ALAND IS.",
	6:   "ALASKA",
	7:   "ALBANIA",
	8:   "ALDABRA", // deleted
	9:   "AMERICAN SAMOA",
	10:  "AMSTERDAM & ST. PAUL IS.",
	11:  "ANDAMAN & NICOBAR IS.",
	12:  "ANGUILLA",
	13:  "ANTARCTICA",
	14:  "ARMENIA",
	15:  "ASIATIC RUSSIA",
	16:  "NEW ZEALAND SUBANTARCTIC ISLANDS",
	17:  "AVES I.",
	18:  "AZERBAIJAN",
	19:  "BAJO NUEVO", // deleted
	20:  "BAKER & HOWLAND IS.",
	21:  "BALEARIC IS.",
	22:  "PALAU",
	23:  "BLENHEIM REEF", // deleted
	24:  "BOUVET",
	25:  "BRITISH NORTH BORNEO", // deleted
	26:  "BRITISH SOMALILAND",   // deleted
	27:  "BELARUS",
	28:  "CANAL ZONE", // deleted
	29:  "CANARY IS.",
	30:  "CELEBE & MOLUCCA IS.", // deleted
	31:  "C. KIRIBATI (BRITISH PHOENIX IS.)",
	32:  "CEUTA & MELILLA",
	33:  "CHAGOS IS.",
	34:  "CHATHAM IS.",
	35:  "CHRISTMAS I.",
	36:  "CLIPPERTON I.",
	37:  "COCOS I.",
	38:  "COCOS (KEELING) IS.",
	39:  "COMOROS", // deleted
	40:  "CRETE",
	41:  "CROZET I.",
	42:  "DAMAO, DIU", // deleted
	43:  "DESECHEO I.",
	44:  "DESROCHES", // deleted
	45:  "DODECANESE",
	46:  "EAST MALAYSIA",
	47:  "EASTER I.",
	48:  "E. KIRIBATI (LINE IS.)",
	49:  "EQUATORIAL GUINEA",
	50:  "MEXICO",
	51:  "ERITREA",
	52:  "ESTONIA",
	53:  "ETHIOPIA",
	54:  "EUROPEAN RUSSIA",
	55:  "FARQUHAR", // deleted
	56:  "FERNANDO DE NORONHA",
	57:  "FRENCH EQUATORIAL AFRICA", // deleted
	58:  "FRENCH INDO-CHINA",        // deleted
	59:  "FRENCH WEST AFRICA",       // deleted
	60:  "BAHAMAS",
	61:  "FRANZ JOSEF LAND",
	62:  "BARBADOS",
	63:  "FRENCH GUIANA",
	64:  "BERMUDA",
	65:  "BRITISH VIRGIN IS.",
	66:  "BELIZE",
	67:  "FRENCH INDIA",                     // deleted
	68:  "KUWAIT/SAUDI ARABIA NEUTRAL ZONE", // deleted
	69:  "CAYMAN IS.",
	70:  "CUBA",
	71:  "GALAPAGOS IS.",
	72:  "DOMINICAN REPUBLIC",
	74:  "EL SALVADOR",
	75:  "GEORGIA",
	76:  "GUATEMALA",
	77:  "GRENADA",
	78:  "HAITI",
	79:  "GUADELOUPE",
	80:  "HONDURAS",
	81:  "GERMANY", // deleted
	82:  "JAMAICA",
	84:  "MARTINIQUE",
	85:  "BONAIRE, CURACAO", // deleted
	86:  "NICARAGUA",
	88:  "PANAMA",
	89:  "TURKS & CAICOS IS.",
	90:  "TRINIDAD & TOBAGO",
	91:  "ARUBA",
	93:  "GEYSER REEF", // deleted
	94:  "ANTIGUA & BARBUDA",
	95:  "DOMINICA",
	96:  "MONTSERRAT",
	97:  "ST. LUCIA",
	98:  "ST. VINCENT",
	99:  "GLORIOSO IS.",
	100: "ARGENTINA",
	101: "GOA",                  // deleted
	102: "GOLD COAST, TOGOLAND", // deleted
	103: "GUAM",
	104: "BOLIVIA",
	105: "GUANTANAMO BAY",
	106: "GUERNSEY",
	107: "GUINEA",
	108: "BRAZIL",
	109: "GUINEA-BISSAU",
	110: "HAWAII",
	111: "HEARD I.",
	112: "CHILE",
	113: "IFNI", // deleted
	114: "ISLE OF MAN",
	115: "ITALIAN SOMALILAND", // deleted
	116: "COLOMBIA",
	117: "ITU HQ",
	118: "JAN MAYEN",
	119: "JAVA", // deleted
	120: "ECUADOR",
	122: "JERSEY",
	123: "JOHNSTON I.",
	124: "JUAN DE NOVA, EUROPA",
	125: "JUAN FERNANDEZ IS.",
	126: "KALININGRAD",
	127: "KAMARAN IS.",             // deleted
	128: "KARELO-FINNISH REPUBLIC", // deleted
	129: "GUYANA",
	130: "KAZAKHSTAN",
	131: "KERGUELEN IS.",
	132: "PARAGUAY",
	133: "KERMADEC IS.",
	134: "KINGMAN REEF", // deleted
	135: "KYRGYZSTAN",
	136: "PERU",
	137: "REPUBLIC OF KOREA",
	138: "KURE I.",
	139: "KURIA MURIA I.", // deleted
	140: "SURINAME",
	141: "FALKLAND IS.",
	142: "LAKSHADWEEP IS.",
	143: "LAOS",
	144: "URUGUAY",
	145: "LATVIA",
	146: "LITHUANIA",
	147: "LORD HOWE I.",
	148: "VENEZUELA",
	149: "AZORES",
	150: "AUSTRALIA",
	151: "MALYJ VYSOTSKIJ I.", // deleted
	152: "MACAO",
	153: "MACQUARIE I.",
	154: "YEMEN ARAB REPUBLIC", // deleted
	155: "MALAYA",              // deleted
	157: "NAURU",
	158: "VANUATU",
	159: "MALDIVES",
	160: "TONGA",
	161: "MALPELO I.",
	162: "NEW CALEDONIA",
	163: "PAPUA NEW GUINEA",
	164: "MANCHURIA", // deleted
	165: "MAURITIUS",
	166: "MARIANA IS.",
	167: "MARKET REEF",
	168: "MARSHALL IS.",
	169: "MAYOTTE",
	170: "NEW ZEALAND",
	171: "MELLISH REEF",
	172: "PITCAIRN I.",
	173: "MICRONESIA",
	174: "MIDWAY I.",
	175: "FRENCH POLYNESIA",
	176: "FIJI",
	177: "MINAMI TORISHIMA",
	178: "MINERVA REEF", // deleted
	179: "MOLDOVA",
	180: "MOUNT ATHOS",
	181: "MOZAMBIQUE",
	182: "NAVASSA I.",
	183: "NETHERLANDS BORNEO",     // deleted
	184: "NETHERLANDS NEW GUINEA", // deleted
	185: "SOLOMON IS.",
	186: "NEWFOUNDLAND, LABRADOR", // deleted
	187: "NIGER",
	188: "NIUE",
	189: "NORFOLK I.",
	190: "SAMOA",
	191: "NORTH COOK IS.",
	192: "OGASAWARA",
	193: "OKINAWA (RYUKYU IS.)", // deleted
	194: "OKINO TORI-SHIMA",     // deleted
	195: "ANNOBON I.",
	196: "PALESTINE", // deleted
	197: "PALMYRA & JARVIS IS.",
	198: "PAPUA TERRITORY", // deleted
	199: "PETER 1 I.",
	200: "PORTUGUESE TIMOR", // deleted
	201: "PRINCE EDWARD & MARION IS.",
	202: "PUERTO RICO",
	203: "ANDORRA",
	204: "REVILLAGIGEDO",
	205: "ASCENSION I.",
	206: "AUSTRIA",
	207: "RODRIGUES I.",
	208: "RUANDA-URUNDI", // deleted
	209: "BELGIUM",
	210: "SAAR", // deleted
	211: "SABLE I.",
	212: "BULGARIA",
	213: "SAINT MARTIN",
	214: "CORSICA",
	215: "CYPRUS",
	216: "SAN ANDRES & PROVIDENCIA",
	217: "SAN FELIX & SAN AMBROSIO",
	218: "CZECHOSLOVAKIA", // deleted
	219: "SAO TOME & PRINCIPE",
	220: "SARAWAK", // deleted
	221: "DENMARK",
	222: "FAROE IS.",
	223: "ENGLAND",
	224: "FINLAND",
	225: "SARDINIA",
	226: "SAUDI ARABIA/IRAQ NEUTRAL ZONE", // deleted
	227: "FRANCE",
	228: "SERRANA BANK & RONCADOR CAY", // deleted
	229: "GERMAN DEMOCRATIC REPUBLIC",  // deleted
	230: "FEDERAL REPUBLIC OF GERMANY",
	231: "SIKKIM", // deleted
	232: "SOMALIA",
	233: "GIBRALTAR",
	234: "SOUTH COOK IS.",
	235: "SOUTH GEORGIA I.",
	236: "GREECE",
	237: "GREENLAND",
	238: "SOUTH ORKNEY IS.",
	239: "HUNGARY",
	240: "SOUTH SANDWICH IS.",
	241: "SOUTH SHETLAND IS.",
	242: "ICELAND",
	243: "PEOPLE'S DEMOCRATIC REP. OF YEMEN", // deleted
	244: "SOUTHERN SUDAN",                    // deleted
	245: "IRELAND",
	246: "SOVEREIGN MILITARY ORDER OF MALTA",
	247: "SPRATLY IS.",
	248: "ITALY",
	249: "ST. KITTS & NEVIS",
	250: "ST. HELENA",
	251: "LIECHTENSTEIN",
	252: "ST. PAUL I.",
	253: "ST. PETER & ST. PAUL ROCKS",
	254: "LUXEMBOURG",
	255: "ST. MAARTEN, SABA, ST. EUSTATIUS", // deleted
	256: "MADEIRA IS.",
	257: "MALTA",
	258: "SUMATRA", // deleted
	259: "SVALBARD",
	260: "MONACO",
	261: "SWAN IS.", // deleted
	262: "TAJIKISTAN",
	263: "NETHERLANDS",
	264: "TANGIER", // deleted
	265: "NORTHERN IRELAND",
	266: "NORWAY",
	267: "TERRITORY OF NEW GUINEA", // deleted
	268: "TIBET",                   // deleted
	269: "POLAND",
	270: "TOKELAU IS.",
	271: "TRIESTE", // deleted
	272: "PORTUGAL",
	273: "TRINDADE & MARTIM VAZ IS.",
	274: "TRISTAN DA CUNHA & GOUGH I.",
	275: "ROMANIA",
	276: "TROMELIN I.",
	277: "ST. PIERRE & MIQUELON",
	278: "SAN MARINO",
	279: "SCOTLAND",
	280: "TURKMENISTAN",
	281: "SPAIN",
	282: "TUVALU",
	283: "UK SOVEREIGN BASE AREAS ON CYPRUS",
	284: "SWEDEN",
	285: "VIRGIN IS.",
	286: "UGANDA",
	287: "SWITZERLAND",
	288: "UKRAINE",
	289: "UNITED NATIONS HQ",
	291: "UNITED STATES OF AMERICA",
	292: "UZBEKISTAN",
	293: "VIET NAM",
	294: "WALES",
	295: "VATICAN",
	296: "SERBIA",
	297: "WAKE I.",
	298: "WALLIS & FUTUNA IS.",
	299: "WEST MALAYSIA",
	301: "W. KIRIBATI (GILBERT IS. )",
	302: "WESTERN SAHARA",
	303: "WILLIS I.",
	304: "BAHRAIN",
	305: "BANGLADESH",
	306: "BHUTAN",
	307: "ZANZIBAR", // deleted
	308: "COSTA RICA",
	309: "MYANMAR",
	312: "CAMBODIA",
	315: "SRI LANKA",
	318: "CHINA",
	321: "HONG KONG",
	324: "INDIA",
	327: "INDONESIA",
	330: "IRAN",
	333: "IRAQ",
	336: "ISRAEL",
	339: "JAPAN",
	342: "JORDAN",
	344: "DEMOCRATIC PEOPLE'S REP. OF KOREA",
	345: "BRUNEI DARUSSALAM",
	348: "KUWAIT",
	354: "LEBANON",
	363: "MONGOLIA",
	369: "NEPAL",
	370: "OMAN",
	372: "PAKISTAN",
	375: "PHILIPPINES",
	376: "QATAR",
	378: "SAUDI ARABIA",
	379: "SEYCHELLES",
	381: "SINGAPORE",
	382: "DJIBOUTI",
	384: "SYRIA",
	386: "TAIWAN",
	387: "THAILAND",
	390: "TURKEY",
	391: "UNITED ARAB EMIRATES",
	400: "ALGERIA",
	401: "ANGOLA",
	402: "BOTSWANA",
	404: "BURUNDI",
	406: "CAMEROON",
	408: "CENTRAL AFRICA",
	409: "CAPE VERDE",
	410: "CHAD",
	411: "COMOROS",
	412: "REPUBLIC OF THE CONGO",
	414: "DEMOCRATIC REPUBLIC OF THE CONGO",
	416: "BENIN",
	420: "GABON",
	422: "THE GAMBIA",
	424: "GHANA",
	428: "COTE D'IVOIRE",
	430: "KENYA",
	432: "LESOTHO",
	434: "LIBERIA",
	436: "LIBYA",
	438: "MADAGASCAR",
	440: "MALAWI",
	442: "MALI",
	444: "MAURITANIA",
	446: "MOROCCO",
	450: "NIGERIA",
	452: "ZIMBABWE",
	453: "REUNION I.",
	454: "RWANDA",
	456: "SENEGAL",
	458: "SIERRA LEONE",
	460: "ROTUMA I.",
	462: "REPUBLIC OF SOUTH AFRICA",
	464: "NAMIBIA",
	466: "SUDAN",
	468: "KINGDOM OF ESWATINI",
	470: "TANZANIA",
	474: "TUNISIA",
	478: "EGYPT",
	480: "BURKINA FASO",
	482: "ZAMBIA",
	483: "TOGO",
	488: "WALVIS BAY", // deleted
	489: "CONWAY REEF",
	490: "BANABA I. (OCEAN I.)",
	492: "YEMEN",
	493: "PENGUIN IS.", // deleted
	497: "CROATIA",
	499: "SLOVENIA",
	501: "BOSNIA-HERZEGOVINA",
	502: "NORTH MACEDONIA (REPUBLIC OF)",
	503: "CZECH REPUBLIC",
	504: "SLOVAK REPUBLIC",
	505: "PRATAS I.",
	506: "SCARBOROUGH REEF",
	507: "TEMOTU PROVINCE",
	508: "AUSTRAL I.",
	509: "MARQUESAS IS.",
	510: "PALESTINE",
	511: "TIMOR-LESTE",
	512: "CHESTERFIELD IS.",
	513: "DUCIE I.",
	514: "MONTENEGRO",
	515: "SWAINS I.",
	516: "SAINT BARTHELEMY",
	517: "CURACAO",
	518: "SINT MAARTEN",
	519: "SABA & ST. EUSTATIUS",
	520: "BONAIRE",
	521: "SOUTH SUDAN (REPUBLIC OF)",
	522: "REPUBLIC OF KOSOVO",
}

// EntityName returns the name ADIF gives the DXCC entity with code, such
// as "UNITED STATES OF AMERICA" for 291: the form ADIF files and LoTW use
// for COUNTRY, which differs from cty.csv's names. Deleted entities have
// names too. It reports false for code 0, which means no entity, and for
// codes ADIF does not list.
func EntityName(code int) (string, bool) {
	name, ok := entityNames[code]
	return name, ok
}

// deleted holds the codes of the deleted entities in entityNames, the ones
// marked "deleted" above: ARRL's DXCC list no longer counts them, though
// QSOs made while they were current still count for them.
var deleted = map[int]bool{
	2: true, 8: true, 19: true, 23: true, 25: true, 26: true, 28: true,
	30: true, 39: true, 42: true, 44: true, 55: true, 57: true, 58: true,
	59: true, 67: true, 68: true, 81: true, 85: true, 93: true, 101: true,
	102: true, 113: true, 115: true, 119: true, 127: true, 128: true,
	134: true, 139: true, 151: true, 154: true, 155: true, 164: true,
	178: true, 183: true, 184: true, 186: true, 193: true, 194: true,
	196: true, 198: true, 200: true, 208: true, 210: true, 218: true,
	220: true, 226: true, 228: true, 229: true, 231: true, 243: true,
	244: true, 255: true, 258: true, 261: true, 264: true, 267: true,
	268: true, 271: true, 307: true, 488: true, 493: true,
}

// Deleted reports whether code is a deleted DXCC entity, one that no
// longer counts toward an award's current total. It reports false for
// current entities and for codes ADIF does not list.
func Deleted(code int) bool {
	return deleted[code]
}

// CurrentEntities returns the codes of the current DXCC entities, the ones
// ADIF lists that are not deleted, in ascending order.
func CurrentEntities() []int {
	codes := make([]int, 0, len(entityNames)-len(deleted))
	for code := range entityNames {
		if !deleted[code] {
			codes = append(codes, code)
		}
	}
	slices.Sort(codes)
	return codes
}

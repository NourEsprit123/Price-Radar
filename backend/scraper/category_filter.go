package scraper

import "strings"

// ProductMatchesCategory is the exported entry-point used by scrapers and
// cleanup tools. category is our canonical leaf slug (e.g. "smartphones").
func ProductMatchesCategory(name, category string) bool {
	return productMatchesCategory(name, category)
}

func productMatchesCategory(name, category string) bool {
	l := strings.ToLower(strings.TrimSpace(name))
	if l == "" {
		return false
	}

	switch category {
	case "smartphones":
		return isSmartphone(l)
	case "accessoires telephonie":
		return isPhoneAccessory(l)
	case "telephonie portables":
		return isFeaturePhone(l)
	case "telephones fixes":
		return strings.Contains(l, "téléphone fixe") || strings.Contains(l, "telephone fixe") ||
			strings.Contains(l, "fixe") && (strings.Contains(l, "téléphone") || strings.Contains(l, "telephone"))
	case "smartwatch":
		return isSmartwatch(l)
	case "informatique":
		return isLaptop(l)
	case "ordinateurs":
		return isDesktop(l)
	case "composants":
		return isPCComponent(l)
	case "stockage":
		return isStorage(l)
	case "reseaux":
		return isNetwork(l)
	case "peripheriques":
		return isPeripheral(l)
	case "aspirateurs":
		return strings.Contains(l, "aspir")
	case "machine a laver":
		return strings.Contains(l, "machine à laver") || strings.Contains(l, "machine a laver") ||
			strings.Contains(l, "lave-linge") || strings.Contains(l, "lave linge")
	case "seche linge":
		return strings.Contains(l, "sèche-linge") || strings.Contains(l, "seche-linge") ||
			strings.Contains(l, "sèche linge") || strings.Contains(l, "seche linge")
	case "lave vaisselle":
		return strings.Contains(l, "lave-vaisselle") || strings.Contains(l, "lave vaisselle")
	case "fours":
		return isOven(l)
	case "electromenager":
		return isAppliance(l)
	default:
		// Unmapped leaf (toiletries, bebe enfants, …): accept; rely on verified URLs.
		return true
	}
}

func hasAny(l string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

func hasPrefixAny(l string, prefixes ...string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

// looksLikeAccessory is true when the PRODUCT ITSELF is an accessory
// (case, cable, charger sold alone…), not a phone that merely bundles one.
func looksLikeAccessory(l string) bool {
	if hasPrefixAny(l,
		"coque", "housse", "étui", "etui", "film", "verre",
		"pack de deux film", "pack de film",
		"chargeur ", "câble ", "cable ", "cable usb", "câble usb",
		"power bank", "batterie externe", "batterie de secours",
		"sacoche", "écouteur", "ecouteur", "oreillettes", "casque bluetooth",
		"support voiture", "support téléphon", "support telephon",
	) {
		return true
	}
	// Explicit accessory phrasing even mid-title.
	if hasAny(l,
		"coque pour", "housse pour", "étui pour", "etui pour",
		"film de protection", "verre tremp", "verre temper",
		"pour smartphone", "pour téléphone", "pour telephone",
	) {
		// But keep real phones that say "pour …" in configs rarely — phones
		 // also get rejected by isSmartphone's accessory check below.
		if !hasPrefixAny(l, "smartphone", "iphone", "téléphone", "telephone") {
			return true
		}
	}
	return false
}

func isSmartphone(l string) bool {
	if looksLikeAccessory(l) {
		return false
	}
	if hasAny(l, "coque ", "film de protection", "verre tremp", "housse pour") {
		return false
	}
	return hasAny(l,
		"smartphone", "iphone",
		"galaxy a", "galaxy s", "galaxy z", "galaxy m", "galaxy note", "galaxy f",
		"redmi ", "poco ", "xiaomi 1", "xiaomi 2", "xiaomi 3", "xiaomi 4", "xiaomi 5",
		"xiaomi 6", "xiaomi 7", "xiaomi 8", "xiaomi 9", "xiaomi 10", "xiaomi 11",
		"xiaomi 12", "xiaomi 13", "xiaomi 14", "xiaomi 15",
		"oppo a", "oppo find", "oppo reno", "huawei p", "huawei nova", "huawei mate",
		"honor ", "realme ", "tecno ", "infinix ", "nokia ", "vivo ", "oneplus ",
		"nothing phone", "google pixel", "motorola ",
	)
}

func isPhoneAccessory(l string) bool {
	return looksLikeAccessory(l) || hasAny(l,
		"coque", "housse", "étui", "etui", "film de protection", "verre tremp",
		"power bank", "chargeur", "câble", "cable", "écouteur", "ecouteur",
	)
}

func isFeaturePhone(l string) bool {
	if looksLikeAccessory(l) || isSmartphone(l) {
		return false
	}
	return hasAny(l, "téléphone portable", "telephone portable", "feature phone", "téléphone ", "telephone ")
}

func isSmartwatch(l string) bool {
	if hasPrefixAny(l, "coque", "housse", "film", "chargeur", "cable", "câble", "station de charge") {
		return false
	}
	if hasAny(l, "pour montre", "pour smartwatch") && !hasPrefixAny(l, "montre", "smartwatch", "smart watch", "apple watch", "galaxy watch") {
		return false
	}
	return hasAny(l,
		"smartwatch", "smart watch", "montre connect", "apple watch",
		"galaxy watch", "watch gt", "watch fit", "redmi watch", "mi band",
		"mibro", "colmi", "huawei watch", "amazfit",
	)
}

func isLaptop(l string) bool {
	if hasAny(l,
		"sac à dos", "sac a dos", "sacoche", "housse", "chargeur adaptable",
		"chargeur pour", "batterie pour", "souris", "clavier", "refroidisseur",
		"support pour pc", "support pc portable",
	) {
		return false
	}
	return hasAny(l, "pc portable", "laptop", "notebook", "macbook", "ultrabook", "chromebook")
}

func isDesktop(l string) bool {
	if hasPrefixAny(l, "écran", "ecran", "moniteur") &&
		!hasAny(l, "pc de bureau", "all-in-one", "all in one", "tout-en-un") {
		return false
	}
	if hasAny(l, "sac à dos", "sac a dos", "sacoche", "souris", "clavier seul") {
		return false
	}
	return hasAny(l,
		"pc de bureau", "pc bureau", "ordinateur de bureau", "desktop",
		"all-in-one", "all in one", "tout-en-un", "tout en un", "imac",
		"mac mini", "mac pro", "unité centrale", "unite centrale",
		"setup gamer", "optiplex", "elitedesk", "prodesk", "thinkcentre",
		"expertcenter", "pc gamer",
	)
}

func isPCComponent(l string) bool {
	if isLaptop(l) || isDesktop(l) || isSmartphone(l) {
		return false
	}
	return hasAny(l,
		"processeur", "carte mère", "carte mere", "carte graphique", "gpu ",
		"barrette", "mémoire ram", "memoire ram", "ddr4", "ddr5",
		"alimentation", "boîtier pc", "boitier pc", "boîtier gamer", "boitier gamer",
		"ventilateur", "watercooling", "pâte thermique", "pate thermique",
	)
}

func isStorage(l string) bool {
	if isLaptop(l) || isDesktop(l) || isSmartphone(l) {
		return false
	}
	if hasAny(l,
		"carte mère", "carte mere", "processeur", "boîtier gamer", "boitier gamer",
		"sac à dos", "sac a dos", "smartphone", "pc portable", "pc de bureau",
		"station de travail", "precision ", "optiplex", "elitebook", "thinkpad",
		"latitude ", "vostro ", "macbook",
	) {
		return false
	}
	return hasAny(l,
		"disque ssd", "ssd interne", "ssd externe", "ssd 2.5", "ssd m.2", "ssd nvme",
		"disque dur", "hdd ", "hdd 3.5", "hdd 2.5",
		"clé usb", "cle usb", "flash usb", "usb flash",
		"carte mémoire", "carte memoire", "micro sd", "microsd", "sd xc", "sdhc",
		"nas ", "boîtier disque", "boitier disque",
	) || (hasAny(l, "ssd") && hasAny(l, "go", "tb", "to", "giga", "tera") &&
		!hasAny(l, "pc ", "portable", "smartphone", "bureau", "station", "gamer i", "core i", "ryzen"))
}

func isNetwork(l string) bool {
	return hasAny(l,
		"routeur", "router", "switch", "point d'accès", "point d'acces",
		"point d’accès", "wifi", "cpl", "onduleur", "modem", "répéteur",
		"repeteur", "access point", "mesh",
	)
}

func isPeripheral(l string) bool {
	return hasAny(l,
		"clavier", "souris", "webcam", "casque", "écran", "ecran", "moniteur",
		"imprimante", "scanner", "enceinte", "microphone", "haut-parleur",
		"haut parleur", "tapis de souris",
	)
}

func isOven(l string) bool {
	return hasAny(l,
		"four encastrable", "four électrique", "four electrique",
		"mini four", "micro-ondes", "micro ondes", "microonde", "micro-onde",
		"four ", " oven",
	) && !hasAny(l, "stylo", "téléphone", "telephone", "smartphone", "montre", "pile")
}

func isAppliance(l string) bool {
	return hasAny(l,
		"électroménager", "electromenager", "réfrigérateur", "refrigerateur",
		"congélateur", "congelateur", "cuisinière", "cuisiniere",
		"plaque de cuisson", "hotte", "climatiseur", "chauffage",
	)
}

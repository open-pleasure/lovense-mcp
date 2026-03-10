package device

// Capability describes a single controllable feature of a toy.
type Capability struct {
	Action string // "vibrate", "rotate", "oscillate", "pump", "finger", "suction", "depth", "position"
	Motor  int    // motor index (0 = default/only)
	Min    int
	Max    int
}

// CapabilitiesForIdentifier returns the capabilities for a device identifier string.
// The identifier comes from the DeviceType response (e.g. "Z" for Hush, "P" for Edge).
func CapabilitiesForIdentifier(id string) []Capability {
	id = normalizeIdentifier(id)
	if caps, ok := capabilityMap[id]; ok {
		return caps
	}
	// Default: single vibrate motor
	return []Capability{{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}
}

func normalizeIdentifier(id string) string {
	// Some identifiers have firmware suffixes like "EI-FW3", strip them
	for i, c := range id {
		if c == '-' {
			return id[:i]
		}
	}
	return id
}

// capabilityMap maps device identifier (uppercase) to capabilities.
// Built from LovenseToySupportConfig.csv and buttplug device config.
var capabilityMap = map[string][]Capability{
	// --- Multi-feature devices ---
	"B": { // Max
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "pump", Motor: 0, Min: 0, Max: 3},
	},
	"P": { // Edge — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"A": { // Nora
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "rotate", Motor: 0, Min: -20, Max: 20},
	},
	"C": { // Nora (alternate identifier)
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "rotate", Motor: 0, Min: -20, Max: 20},
	},
	"F": { // Sex Machine
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
	},
	"FS": { // Mini Sex Machine
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
	},
	"J": { // Dolce — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"OC": { // Osci 3 — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"EB": { // Hyphy — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"EI": { // Flexer — 2 vibrate + finger
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
		{Action: "finger", Motor: 0, Min: 0, Max: 20},
	},
	"N": { // Gemini — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"EA": { // Gravity
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
	},
	"EL": { // Ridge
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "rotate", Motor: 0, Min: -20, Max: 20},
	},
	"U": { // Lapis — 3 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 2, Min: 0, Max: 20},
	},
	"H": { // Solace
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
	},
	"BA": { // Solace Pro
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
		{Action: "position", Motor: 0, Min: 0, Max: 100},
	},
	"WD": { // Spinel
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "oscillate", Motor: 0, Min: 0, Max: 20},
	},
	"CB": { // Velvo
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "rotate", Motor: 0, Min: -20, Max: 20},
	},
	"QA": { // QA01 — 2 vibrate motors
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "vibrate", Motor: 1, Min: 0, Max: 20},
	},
	"Q": { // Tenera
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "suction", Motor: 0, Min: 0, Max: 20},
	},
	"QB": { // Fizz
		{Action: "vibrate", Motor: 0, Min: 0, Max: 20},
		{Action: "suction", Motor: 0, Min: 0, Max: 20},
	},

	// --- Single vibrate devices (explicit entries so they show up in the map) ---
	"L":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Ambi
	"S":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Lush
	"AN": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Lush Anal
	"Z":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Hush
	"W":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Domi
	"O":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Osci
	"V":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Mission
	"CA": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Mission 2
	"X":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Ferri
	"R":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Diamo
	"ED": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Gush
	"EZ": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Gush 2
	"T":  {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Calor
	"SD": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Vulse
	"EF": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // Exomoon
	"SU": {{Action: "vibrate", Motor: 0, Min: 0, Max: 20}}, // C20
}

// ModelNameForIdentifier returns a human-readable model name.
var modelNames = map[string]string{
	"L": "Ambi", "V": "Mission", "CA": "Mission 2", "SU": "C20",
	"T": "Calor", "R": "Diamo", "J": "Dolce", "W": "Domi",
	"P": "Edge", "EF": "Exomoon", "X": "Ferri", "EI": "Flexer",
	"N": "Gemini", "EA": "Gravity", "ED": "Gush", "BA": "Solace Pro",
	"Z": "Hush", "EB": "Hyphy", "U": "Lapis", "S": "Lush",
	"AN": "Lush Anal", "B": "Max", "A": "Nora", "C": "Nora",
	"O": "Osci", "OC": "Osci 3", "QA": "QA01", "EL": "Ridge",
	"H": "Solace", "Q": "Tenera", "SD": "Vulse", "F": "XMachine",
	"FS": "Mini XMachine", "EZ": "Gush 2", "WD": "Spinel",
	"CB": "Velvo", "QB": "Fizz",
}

func ModelNameForIdentifier(id string) string {
	id = normalizeIdentifier(id)
	if name, ok := modelNames[id]; ok {
		return name
	}
	return "Unknown"
}

// modelDescriptions provides a short LLM-friendly description of each toy.
var modelDescriptions = map[string]string{
	"Ambi":           "Small wedge-shaped clitoral vibrator with precise tip stimulation",
	"Mission":        "Compact wearable vibrator designed for couples play",
	"Mission 2":      "Updated wearable couples vibrator with app control",
	"C20":            "Wearable clitoral stimulator for hands-free use",
	"Calor":          "Warming vibrator with internal heating and adjustable depth vibration",
	"Diamo":          "Vibrating cock ring for couples, worn at the base",
	"Dolce":          "Dual-end vibrator for couples — one end insertable, other wearable",
	"Domi":           "Powerful mini wand massager with a flexible neck",
	"Edge":           "Adjustable dual-motor prostate massager with external arm",
	"Exomoon":        "Compact egg-shaped clitoral vibrator, discreet and travel-friendly",
	"Ferri":          "Magnetic panty vibrator that clips to underwear for wearable stimulation",
	"Flexer":         "Insertable vibrator with a flexible come-hither finger motion",
	"Gemini":         "Vibrating nipple clamps with adjustable tightness",
	"Gravity":        "Automatic thrusting vibrator with vibration and stroking modes",
	"Gush":           "Flexible vibrating glans masturbator that wraps around the tip",
	"Gush 2":         "Updated flexible vibrating glans masturbator with stronger motors",
	"Solace Pro":     "Automatic stroker with adjustable stroke length and speed",
	"Hush":           "Vibrating butt plug available in multiple sizes, smooth tapered shape",
	"Hyphy":          "Dual-end vibrator — high-frequency tip and rumbling end",
	"Lapis":          "Rotating rabbit vibrator with G-spot and clitoral stimulation",
	"Lush":           "Wearable egg vibrator designed for internal G-spot stimulation",
	"Lush Anal":      "Wearable egg vibrator shaped for comfortable anal wear",
	"Max":            "Male masturbator sleeve with vibration and air pump suction",
	"Nora":           "Rabbit vibrator with rotating head and vibrating clitoral arm",
	"Osci":           "Oscillating G-spot vibrator with unique side-to-side motion",
	"Osci 3":         "Third-gen oscillating vibrator with deeper oscillation range",
	"Ridge":          "Ribbed vibrating anal beads for graduated stimulation",
	"Solace":         "Automatic stroker with smooth thrusting motion",
	"Tenera":         "Clitoral suction stimulator using pulsed air waves",
	"Vulse":          "Egg vibrator with thrusting movement for internal stimulation",
	"XMachine":       "Sex machine with powerful thrusting and multiple attachments",
	"Mini XMachine":  "Compact sex machine with adjustable thrusting speed",
	"Spinel":         "Vibrating cock ring with perineum arm for dual stimulation",
	"Velvo":          "Vibrating stroker sleeve with internal texture",
	"Fizz":           "Compact vibrating prostate massager",
}

// DescriptionForModel returns a short description of the toy by model name.
func DescriptionForModel(model string) string {
	if desc, ok := modelDescriptions[model]; ok {
		return desc
	}
	return ""
}

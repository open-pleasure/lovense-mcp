package ble

import (
	"strings"

	"tinygo.org/x/bluetooth"
)

// Known Lovense service UUIDs from buttplug device config.
var LovenseServiceUUIDs = func() []bluetooth.UUID {
	strs := []string{
		"6e400001-b5a3-f393-e0a9-e50e24dcca9e",
		"50300001-0024-4bd4-bbd5-a6920e4c5653",
		"57300001-0023-4bd4-bbd5-a6920e4c5653",
		"5a300001-0024-4bd4-bbd5-a6920e4c5653",
		"50300001-0023-4bd4-bbd5-a6920e4c5653",
		"53300001-0023-4bd4-bbd5-a6920e4c5653",
		"5a300001-0023-4bd4-bbd5-a6920e4c5653",
		"4f300001-0023-4bd4-bbd5-a6920e4c5653",
		"42300001-0023-4bd4-bbd5-a6920e4c5653",
		"43300001-0023-4bd4-bbd5-a6920e4c5653",
		"4c300001-0023-4bd4-bbd5-a6920e4c5653",
		"4c410001-0023-4bd4-bbd5-a6920e4c5653",
		"56300001-0023-4bd4-bbd5-a6920e4c5653",
		"58300001-0023-4bd4-bbd5-a6920e4c5653",
		"52300001-0023-4bd4-bbd5-a6920e4c5653",
		"46300001-0023-4bd4-bbd5-a6920e4c5653",
		"50300011-0023-4bd4-bbd5-a6920e4c5653",
		"4a300001-0023-4bd4-bbd5-a6920e4c5653",
		"45440001-0023-4bd4-bbd5-a6920e4c5653",
		"45420001-0023-4bd4-bbd5-a6920e4c5653",
		"54300001-0023-4bd4-bbd5-a6920e4c5653",
		"45490001-0023-4bd4-bbd5-a6920e4c5653",
		"4e300001-0023-4bd4-bbd5-a6920e4c5653",
		"45410001-0023-4bd4-bbd5-a6920e4c5653",
		"51300001-0023-4bd4-bbd5-a6920e4c5653",
		"45460001-0023-4bd4-bbd5-a6920e4c5653",
		"454c0001-0023-4bd4-bbd5-a6920e4c5653",
		"55300001-0023-4bd4-bbd5-a6920e4c5653",
		"53440001-0023-4bd4-bbd5-a6920e4c5653",
		"48300001-0023-4bd4-bbd5-a6920e4c5653",
		"46530001-0023-4bd4-bbd5-a6920e4c5653",
		"42410001-0023-4bd4-bbd5-a6920e4c5653",
		"43410001-0023-4bd4-bbd5-a6920e4c5653",
		"4f430001-0023-4bd4-bbd5-a6920e4c5653",
		"455a0001-0023-4bd4-bbd5-a6920e4c5653",
		"57440001-0023-4bd4-bbd5-a6920e4c5653",
		"414e0001-0023-4bd4-bbd5-a6920e4c5653",
		"0000fff0-0000-1000-8000-00805f9b34fb",
	}
	uuids := make([]bluetooth.UUID, len(strs))
	for i, s := range strs {
		uuid, _ := bluetooth.ParseUUID(s)
		uuids[i] = uuid
	}
	return uuids
}()

// lovenseServiceSet for O(1) lookup.
var lovenseServiceSet = func() map[bluetooth.UUID]bool {
	m := make(map[bluetooth.UUID]bool, len(LovenseServiceUUIDs))
	for _, u := range LovenseServiceUUIDs {
		m[u] = true
	}
	return m
}()

// IsLovenseServiceUUID returns true if the UUID matches a known Lovense service.
func IsLovenseServiceUUID(u bluetooth.UUID) bool {
	return lovenseServiceSet[u]
}

// IsTXCharacteristic returns true if the UUID is a Lovense TX (write) characteristic.
func IsTXCharacteristic(uuidStr string) bool {
	if uuidStr == "0000fff2-0000-1000-8000-00805f9b34fb" ||
		uuidStr == "6e400002-b5a3-f393-e0a9-e50e24dcca9e" {
		return true
	}
	return strings.HasSuffix(uuidStr, "0002-0023-4bd4-bbd5-a6920e4c5653") ||
		strings.HasSuffix(uuidStr, "0002-0024-4bd4-bbd5-a6920e4c5653")
}

// IsRXCharacteristic returns true if the UUID is a Lovense RX (read/notify) characteristic.
func IsRXCharacteristic(uuidStr string) bool {
	if uuidStr == "0000fff1-0000-1000-8000-00805f9b34fb" ||
		uuidStr == "6e400003-b5a3-f393-e0a9-e50e24dcca9e" {
		return true
	}
	return strings.HasSuffix(uuidStr, "0003-0023-4bd4-bbd5-a6920e4c5653") ||
		strings.HasSuffix(uuidStr, "0003-0024-4bd4-bbd5-a6920e4c5653")
}

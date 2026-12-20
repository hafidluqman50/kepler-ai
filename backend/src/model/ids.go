package model

// ValidUUID reports whether s is a UUID in the canonical 8-4-4-4-12 hex form
// (any case). Character and chat ids are UUIDs; handlers check them before a
// query so a malformed id is a 400, not a database error.
func ValidUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
				return false
			}
		}
	}
	return true
}

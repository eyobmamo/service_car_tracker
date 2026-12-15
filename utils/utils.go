package utils

import "regexp"

func IsValidUUID(uuid string) bool {
	pattern := `(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`

	matched, _ := regexp.MatchString(pattern, uuid)
	return matched
}

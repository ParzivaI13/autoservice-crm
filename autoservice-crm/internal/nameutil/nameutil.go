package nameutil

import "strings"

// SplitFullName splits a "LastName FirstName MiddleName" string into three parts.
// Missing parts are empty strings.
func SplitFullName(name string) [3]string {
	fields := strings.Fields(name)
	var result [3]string
	if len(fields) > 0 {
		result[0] = fields[0]
	}
	if len(fields) > 1 {
		result[1] = fields[1]
	}
	if len(fields) > 2 {
		result[2] = strings.Join(fields[2:], " ")
	}
	return result
}

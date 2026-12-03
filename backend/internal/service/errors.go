package service

import "strings"

// isDuplicate reports whether err is a MySQL unique-key violation.
func isDuplicate(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Duplicate entry")
}

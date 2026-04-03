package utils

import (
	"finance-dashboard/internal/utils/constants"
	"regexp"
	"strings"
	"unicode"
)

var regexMetaChars = regexp.MustCompile(`[.*+?^${}()|[\]\\]`)

func EscapeRegex(s string) string {
	return regexMetaChars.ReplaceAllString(s, `\$0`)
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func ValidatePasswordStrength(password string) string {
	if len(password) < 8 {
		return "Password must be at least 8 characters"
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}
	if !hasUpper {
		return "Password must contain at least one uppercase letter"
	}
	if !hasLower {
		return "Password must contain at least one lowercase letter"
	}
	if !hasDigit {
		return "Password must contain at least one digit"
	}
	if !hasSpecial {
		return "Password must contain at least one special character"
	}
	return ""
}

func IsValidRole(r constants.Role) bool {
	switch r {
	case constants.RoleAdmin, constants.RoleAnalyst, constants.RoleViewer:
		return true
	}
	return false
}

func IsValidRecordType(rt constants.RecordType) bool {
	switch rt {
	case constants.RecordTypeIncome, constants.RecordTypeExpense:
		return true
	}
	return false
}

func IsValidRecordCategory(rc constants.RecordCategory) bool {
	_, exists := constants.ValidCategories[rc]
	return exists
}

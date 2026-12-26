package crm

import (
	"strings"
	"unicode/utf8"
)

type MatchResult struct {
	Matched   bool   `json:"matched"`
	MatchType string `json:"matchType,omitempty"`
}

func GetPhoneKey9(rawPhone string) string {
	var b strings.Builder
	for i := 0; i < len(rawPhone); i++ {
		if rawPhone[i] >= '0' && rawPhone[i] <= '9' {
			b.WriteByte(rawPhone[i])
		}
	}
	digits := b.String()
	if len(digits) >= 9 {
		return digits[len(digits)-9:]
	}
	return digits
}

func NormalizeFullName(rawName string) string {
	fields := strings.Fields(strings.ToLower(strings.TrimSpace(rawName)))
	return strings.Join(fields, " ")
}

func ExtractSurnameKey(rawName string) string {
	clean := NormalizeFullName(rawName)
	if clean == "" {
		return ""
	}
	parts := strings.SplitN(clean, " ", 2)
	return parts[0]
}

// MatchBuyerIdentity replicates the demo's smart CRM identity matching:
// 1) Last 9 phone digits, 2) Exact full name, or 3) Surname (>= 3 UTF-8 chars).
func MatchBuyerIdentity(phoneA, nameA, phoneB, nameB string) MatchResult {
	pA := GetPhoneKey9(phoneA)
	pB := GetPhoneKey9(phoneB)
	if len(pA) >= 9 && len(pB) >= 9 && pA == pB {
		return MatchResult{Matched: true, MatchType: "Збіг за телефоном"}
	}

	fullA := NormalizeFullName(nameA)
	fullB := NormalizeFullName(nameB)
	if fullA != "" && fullB != "" && fullA == fullB {
		return MatchResult{Matched: true, MatchType: "Збіг за ПІБ"}
	}

	surA := ExtractSurnameKey(nameA)
	surB := ExtractSurnameKey(nameB)
	if surA != "" && surB != "" && utf8.RuneCountInString(surA) >= 3 && surA == surB {
		return MatchResult{Matched: true, MatchType: "Збіг за прізвищем"}
	}

	return MatchResult{Matched: false}
}

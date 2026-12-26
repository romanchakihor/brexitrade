package crm

import "testing"

func TestMatchBuyerIdentity(t *testing.T) {
	// 1. Match by last 9 phone digits regardless of formatting
	res := MatchBuyerIdentity("+38 (067) 451-22-88", "Коваленко С.", "0674512288", "Інше ім'я")
	if !res.Matched || res.MatchType != "Збіг за телефоном" {
		t.Fatalf("expected phone match, got %+v", res)
	}

	// 2. Match by full name (case & whitespace insensitive)
	res = MatchBuyerIdentity("+380501111111", "  Мельник   Ірина Василівна ", "+380992222222", "мельник ірина василівна")
	if !res.Matched || res.MatchType != "Збіг за ПІБ" {
		t.Fatalf("expected full name match, got %+v", res)
	}

	// 3. Match by Cyrillic surname >= 3 runes
	res = MatchBuyerIdentity("+380501111111", "Коваленко Сергій Володимирович", "+380992222222", "Коваленко Олена")
	if !res.Matched || res.MatchType != "Збіг за прізвищем" {
		t.Fatalf("expected surname match, got %+v", res)
	}

	// 4. Short 2-rune Cyrillic surname must NOT false-positive match
	res = MatchBuyerIdentity("+380501111111", "Ян Петро", "+380992222222", "Ян Іван")
	if res.Matched {
		t.Fatalf("expected 2-rune surname not to match, got %+v", res)
	}
}

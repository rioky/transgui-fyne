package i18n

import "testing"

func TestLookupEnglish(t *testing.T) {
	if got := Lookup(LangEnglish, KeyStart); got != "Start" {
		t.Fatalf("en start = %q", got)
	}
	if got := Lookup(LangEnglish, KeyFilterAll); got != "All" {
		t.Fatalf("en filter.all = %q", got)
	}
	if got := Lookup(LangEnglish, KeyTabPeers); got != "Peers" {
		t.Fatalf("en tab.peers = %q", got)
	}
}

func TestLookupRussian(t *testing.T) {
	if got := Lookup(LangRussian, KeyStart); got != "Старт" {
		t.Fatalf("ru start = %q", got)
	}
	if got := Lookup(LangRussian, KeyFilterAll); got != "Все" {
		t.Fatalf("ru filter.all = %q", got)
	}
	if got := Lookup(LangRussian, KeyTabGeneral); got != "Общее" {
		t.Fatalf("ru tab.general = %q", got)
	}
	if got := Lookup(LangRussian, KeyConnectionSettings); got != "Настройки соединения…" {
		t.Fatalf("ru connection_settings = %q", got)
	}
}

func TestLookupFallback(t *testing.T) {
	// Unknown language falls back to English.
	if got := Lookup("fr", KeyStart); got != "Start" {
		t.Fatalf("fr fallback = %q, want Start", got)
	}
	// Unknown key returns the key itself.
	if got := Lookup(LangRussian, "no.such.key"); got != "no.such.key" {
		t.Fatalf("unknown key = %q", got)
	}
	if got := Lookup(LangEnglish, "no.such.key"); got != "no.such.key" {
		t.Fatalf("unknown key en = %q", got)
	}
}

func TestNormalize(t *testing.T) {
	if Normalize("ru-RU") != LangRussian {
		t.Fatal("ru-RU should normalize to ru")
	}
	if Normalize(" RU ") != LangRussian {
		t.Fatal(" RU should normalize to ru")
	}
	if Normalize("en-US") != LangEnglish {
		t.Fatal("en-US should normalize to en")
	}
	if Normalize("") != LangEnglish {
		t.Fatal("empty should normalize to en")
	}
	if Normalize("de") != LangEnglish {
		t.Fatal("unknown should normalize to en")
	}
	if !IsSupported("ru") || !IsSupported("en") {
		t.Fatal("en/ru should be supported")
	}
}

func TestSetLanguageAndT(t *testing.T) {
	defer SetLanguage(LangEnglish)
	SetLanguage(LangRussian)
	if Language() != LangRussian {
		t.Fatalf("Language = %q", Language())
	}
	if got := T(KeyStart); got != "Старт" {
		t.Fatalf("T(start) ru = %q", got)
	}
	SetLanguage("en-US")
	if got := T(KeyStart); got != "Start" {
		t.Fatalf("T(start) after en-US = %q", got)
	}
}

func TestStatusName(t *testing.T) {
	defer SetLanguage(LangEnglish)
	SetLanguage(LangEnglish)
	if got := StatusName(4); got != "downloading" {
		t.Fatalf("en status 4 = %q", got)
	}
	if got := StatusName(6); got != "seeding" {
		t.Fatalf("en status 6 = %q", got)
	}
	if got := StatusName(99); got != "unknown" {
		t.Fatalf("en status 99 = %q", got)
	}
	SetLanguage(LangRussian)
	if got := StatusName(4); got != "загрузка" {
		t.Fatalf("ru status 4 = %q", got)
	}
	if got := StatusName(0); got != "остановлен" {
		t.Fatalf("ru status 0 = %q", got)
	}
}

func TestFilterName(t *testing.T) {
	defer SetLanguage(LangEnglish)
	SetLanguage(LangEnglish)
	if got := FilterName(0); got != "All" {
		t.Fatalf("en filter 0 = %q", got)
	}
	if got := FilterName(2); got != "Downloading" {
		t.Fatalf("en filter 2 = %q", got)
	}
	SetLanguage(LangRussian)
	if got := FilterName(0); got != "Все" {
		t.Fatalf("ru filter 0 = %q", got)
	}
	if got := FilterName(5); got != "Ошибки" {
		t.Fatalf("ru filter 5 = %q", got)
	}
	// The three wait queues reuse the status names, not one bucket.
	if got := FilterName(7); got != "ожидание проверки" {
		t.Fatalf("ru filter 7 (check wait) = %q", got)
	}
	if got := FilterName(8); got != "ожидание загрузки" {
		t.Fatalf("ru filter 8 (download wait) = %q", got)
	}
	if got := FilterName(9); got != "ожидание раздачи" {
		t.Fatalf("ru filter 9 (seeding wait) = %q", got)
	}
	SetLanguage(LangEnglish)
	if got := FilterName(7); got != "check_wait" {
		t.Fatalf("en filter 7 (check wait) = %q", got)
	}
}

func TestAllKeysTranslatedInRussian(t *testing.T) {
	// Every key present in English should have a Russian entry; a missing
	// ru entry would silently fall back to English in the UI.
	for key, enVal := range translations[LangEnglish] {
		if enVal == "" {
			t.Fatalf("empty English value for %q", key)
		}
		if ruVal, ok := translations[LangRussian][key]; !ok || ruVal == "" {
			t.Fatalf("missing Russian translation for %q", key)
		}
	}
	if len(translations[LangRussian]) != len(translations[LangEnglish]) {
		t.Fatalf("ru has %d entries, en has %d", len(translations[LangRussian]), len(translations[LangEnglish]))
	}
}

package appui

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

func TestThemeKeepsLanguagePreference(t *testing.T) {
	for _, saved := range []string{"", "zh"} {
		a := buildFixtureAppForRender(t, "overview", 0)
		a.zh, a.savedLang = false, saved // OS or CLI language can differ from saved settings.
		tester := ui.NewTester(a.view, 900, 650)
		tester.Frame()
		if err := tester.Click("Warm"); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
		if got := loadUIPrefs(a.home); got.Lang != saved || got.Skin != skinPaperOrangeName {
			t.Fatalf("theme changed saved language %q: %+v", saved, got)
		}
	}
}

func TestCompactEvidenceSearch(t *testing.T) {
	a := buildFixtureAppForRender(t, "trials", 2)
	a.zh = false
	a.chosen = -1
	tester := ui.NewTester(a.view, 900, 650)
	tester.Frame()
	click := func(label string) {
		t.Helper()
		if err := tester.Click(label); err != nil {
			t.Fatal(err)
		}
		tester.Frame()
	}
	click("Filter rules")
	tester.Type("SAMPLE-CLI")
	tester.Frame()
	if !tester.HasText("1 / 3 rules") || a.chosen != 0 || a.list.Key(0) != "h2" {
		t.Fatal("search did not select the matching project rule")
	}
	click("Clear")
	click("Verdicts")
	click("Filter verdict projects")
	tester.Type("no-such-project")
	tester.Frame()
	if !tester.HasText(emptyVerdictsTextFor(false, false)) {
		t.Fatal("missing no-match message")
	}
	click("Clear")
	if !tester.HasText("2 / 2 rows") {
		t.Fatal("clearing search did not restore verdicts")
	}
}

func TestEnglishEvidenceLabels(t *testing.T) {
	for _, page := range []string{"overview", "signals", "trials", "verdicts"} {
		a := buildFixtureAppForRender(t, page, 0)
		a.zh = false
		// Rule content is user data, not a translatable label.
		a.snap.Rules, a.snap.Verdicts = nil, nil
		tester := ui.NewTester(a.view, 900, 650)
		tester.Frame()
		if !tester.HasText("ZH") {
			t.Fatal("missing visible language code")
		}
		for _, text := range tester.Texts() {
			// Texts also includes the required accessible name of the ZH switch.
			if text != "中文" && strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				t.Errorf("%s: untranslated %q", page, text)
			}
		}
	}
}

// The panel labels are user text and this window is Chinese-first, so every cut in
// it has to happen on rune boundaries. trimTo sliced bytes; `strings.Fields` had
// already normalised the string to valid UTF-8, which is why the damage looked like
// a font problem instead of a slicing bug.
func TestTrimToCutsOnRuneBoundaries(t *testing.T) {
	cases := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"ascii under the limit", "read the error first", 40, "read the error first"},
		{"ascii over the limit", "read the error first", 9, "read the …"},
		{"chinese over the limit", "先看日志，别猜了，再决定改哪里", 6, "先看日志，别…"},
		{"chinese exactly at the limit", "先看日志", 4, "先看日志"},
		{"whitespace collapses", "  a\n\tb  c ", 40, "a b c"},
		{"empty", "", 10, ""},
		{"zero limit", "abc", 0, "…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := trimTo(tc.in, tc.n)
			if got != tc.want {
				t.Fatalf("trimTo(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Fatalf("trimTo produced invalid UTF-8: %q", got)
			}
		})
	}
}

// A stat card that reads "1000.0k" is a number nobody writes by hand, and the
// reader spends a second deciding whether the panel is broken.
func TestCompactNumberPromotesInsteadOfPrintingOneThousandK(t *testing.T) {
	cases := map[int]string{
		0:       "0",
		999:     "999",
		1000:    "1.0k",
		1500:    "1.5k",
		999949:  "999.9k",
		999999:  "1.0M",
		1000000: "1.0M",
		1234567: "1.2M",
	}
	for in, want := range cases {
		if got := compactNumber(in); got != want {
			t.Fatalf("compactNumber(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestShortStampAndDayRenderDatesReadably(t *testing.T) {
	if got := shortStamp("2026-12-05T16:20:16Z"); got != "2026-12-05" {
		t.Fatalf("shortStamp = %q, want the date part", got)
	}
	if got := shortStamp(""); got != "—" {
		t.Fatalf("an absent stamp must render as a dash, got %q", got)
	}
	if got := shortStamp("short"); got != "short" {
		t.Fatalf("a non-date stamp must survive unchanged, got %q", got)
	}
	if got := shortDay("2026-12-05"); got != "12-05" {
		t.Fatalf("shortDay = %q, want month-day", got)
	}
	if got := shortDay("2026-1"); got != "2026-1" {
		t.Fatalf("a short day string must not be sliced, got %q", got)
	}
}

// actionLabel is the only place the trial vocabulary becomes words a human reads;
// an unmapped action must fall through to the raw value rather than vanish.
func TestActionLabelCoversTheTrialVocabulary(t *testing.T) {
	labels := map[string]string{
		"added":       "试用中",
		"adopted":     "已采用",
		"promoted":    "已晋升",
		"rolled_back": "已回滚",
		"distilled":   "已蒸馏",
		"rejected":    "已拒绝",
		"proposed":    "待审",
	}
	for action, want := range labels {
		if got := actionLabel(action); got != want {
			t.Fatalf("actionLabel(%q) = %q, want %q", action, got, want)
		}
	}
	if got := actionLabel("something_new"); got != "something_new" {
		t.Fatalf("an unmapped action must not disappear, got %q", got)
	}
}

// A rule text that only differs past the cut must still be distinguishable in the
// list, or the panel shows two identical rows for two different rules.
func TestTrimToKeepsTheDistinguishingTailVisible(t *testing.T) {
	base := strings.Repeat("核验 ", 40)
	first := base + "结论A"
	second := base + "结论B"
	if trimTo(first, 140) == trimTo(second, 140) {
		t.Fatal("cutting at a fixed width made two different rules look identical")
	}
}

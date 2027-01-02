package main

import (
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParsePlayerTag_FuzzyClosingBracket(t *testing.T) {
	const knownTag = "bszk"
	tests := []struct {
		input    string
		wantName string
	}{
		{"[bszk]Dopet23", "Dopet23"},
		{"[bszk]iMorocco", "iMorocco"},
		{"[bszk1TiC TaC", "TiC TaC"},
		{"[bszklAlexandros 19", "Alexandros 19"},
		{"[bszkinas68", "nas68"},
		{"[bszkiCHADOM", "CHADOM"},
		{"[bszkix DEUTSCHER", "x DEUTSCHER"},
		{"[bszk]Ludo 45", "Ludo 45"},
	}
	for _, tt := range tests {
		_, got := parsePlayerTag(tt.input, knownTag)
		if got != tt.wantName {
			t.Errorf("parsePlayerTag(%q) name = %q, want %q", tt.input, got, tt.wantName)
		}
	}
}

func TestNormalizeName_GermanDiacritics(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Müller", "muller"},
		{"Größe", "grosse"},
		{"Ärger", "arger"},
		{"Übung", "ubung"},
		{"straße", "strasse"},
		// Already-ASCII names should be unchanged (after lowering).
		{"Gargoland", "gargoland"},
		{"MTee689", "mtee689"},
	}
	for _, tt := range tests {
		got := normalizeName(tt.input)
		if got != tt.want {
			t.Errorf("normalizeName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestCalculateSimilarity_ShortContainmentGuard(t *testing.T) {
	tests := []struct {
		a, b      string
		wantBelow int // result must be strictly less than this
		wantAbove int // result must be >= this (use 0 to skip)
	}{
		// Short substring "kim" inside a long name should NOT get the 90 shortcut.
		{"kim", "kimberlyXyz", 90, 0},
		// "alpha" is exactly 5 chars — should still qualify for the 90 shortcut
		// because after normalization both are >= 5 and one contains the other.
		{"alpha", "alphaBetaGamma", 0, 90},
		// "alphabet" inside "alphabetagamma" — both >= 5.
		{"alphabet", "alphabetagamma", 0, 90},
		// Identical strings → 100.
		{"Gargoland", "gargoland", 0, 100},
	}
	for _, tt := range tests {
		got := calculateSimilarity(tt.a, tt.b)
		if tt.wantBelow > 0 && got >= tt.wantBelow {
			t.Errorf("calculateSimilarity(%q, %q) = %d, want < %d", tt.a, tt.b, got, tt.wantBelow)
		}
		if tt.wantAbove > 0 && got < tt.wantAbove {
			t.Errorf("calculateSimilarity(%q, %q) = %d, want >= %d", tt.a, tt.b, got, tt.wantAbove)
		}
	}
}

func TestVSDayPatterns_CoversGermanAndEnglish(t *testing.T) {
	patterns := vsDayPatterns()

	// Must have exactly 6 days (Monday-Saturday).
	if len(patterns) != 6 {
		t.Fatalf("vsDayPatterns() returned %d days, want 6", len(patterns))
	}

	expectedDays := []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}
	for i, want := range expectedDays {
		if patterns[i].Name != want {
			t.Errorf("vsDayPatterns()[%d].Name = %q, want %q", i, patterns[i].Name, want)
		}
	}

	// Every day must have at least one German pattern.
	germanTokens := map[string]string{
		"monday": "mo", "tuesday": "di", "wednesday": "mi",
		"thursday": "do", "friday": "fr", "saturday": "sa",
	}
	for _, dp := range patterns {
		token := germanTokens[dp.Name]
		found := false
		for _, p := range dp.Patterns {
			if p == token {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("vsDayPatterns() day %q missing German token %q", dp.Name, token)
		}
	}

	// No duplicate patterns across days.
	seen := map[string]string{}
	for _, dp := range patterns {
		for _, p := range dp.Patterns {
			if prev, ok := seen[p]; ok {
				t.Errorf("duplicate pattern %q in days %q and %q", p, prev, dp.Name)
			}
			seen[p] = dp.Name
		}
	}
}

func TestIsVSUILabel(t *testing.T) {
	positives := []string{
		"Rang", "Kommandant", "Punkte",
		"Daily Rank", "Tagesrang", "Tages-Rang",
		"Mo", "di.", "Fr",
		"commander", "RANKING", "Points",
		"Your Alliance", "Deine Allianz",
		"Wochenrang", "Nova Sapphire", "Reset Reapers",
	}
	for _, text := range positives {
		if !isVSUILabel(text) {
			t.Errorf("isVSUILabel(%q) = false, want true", text)
		}
	}

	negatives := []string{
		"Gargoland", "MTee689", "", "Precious Reaper",
		"WoodWould", "Ash7860", "Müller42",
	}
	for _, text := range negatives {
		if isVSUILabel(text) {
			t.Errorf("isVSUILabel(%q) = true, want false", text)
		}
	}
}

func TestParseVSPointsText_FiltersGermanDayRows(t *testing.T) {
	// Input text simulating OCR output with German day abbreviations
	// that should be filtered, and one real player row.
	input := "Mo\nDi\nMi\nGargoland 12,345,678\n"
	records := parseVSPointsText(input)

	// Only the player row should survive.
	if len(records) != 1 {
		t.Fatalf("parseVSPointsText returned %d records, want 1; records: %v", len(records), records)
	}
	if records[0].MemberName != "Gargoland" {
		t.Errorf("record name = %q, want %q", records[0].MemberName, "Gargoland")
	}
	if records[0].Points != 12345678 {
		t.Errorf("record points = %d, want %d", records[0].Points, 12345678)
	}
}

func TestParseVSPointsText_GermanDotSeparator(t *testing.T) {
	// German-locale numbers use dots as thousand separators (19.291.992).
	input := "Gargoland 19.291.992\n"
	records := parseVSPointsText(input)

	if len(records) != 1 {
		t.Fatalf("parseVSPointsText returned %d records, want 1; records: %v", len(records), records)
	}
	if records[0].Points != 19291992 {
		t.Errorf("record points = %d, want %d", records[0].Points, 19291992)
	}
}

func TestAbsInt64(t *testing.T) {
	tests := []struct{ in, want int64 }{
		{5, 5}, {-5, 5}, {0, 0}, {-1000000, 1000000},
	}
	for _, tt := range tests {
		if got := absInt64(tt.in); got != tt.want {
			t.Errorf("absInt64(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestCleanVSRowName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Leading single-letter artefact stripped.
		{"I Gargoland", "Gargoland"},
		{"l MTee689", "MTee689"},
		// Normal names unchanged.
		{"Gargoland", "Gargoland"},
		{"Mando 78", "Mando 78"},
		// Alliance tags removed (handled by cleanPlayerName inside cleanVSRowName).
		{"[RSRP]Gargoland", "Gargoland"},
		// Trailing punctuation stripped.
		{"WoodWould.", "WoodWould"},
	}
	for _, tt := range tests {
		got := cleanVSRowName(tt.input)
		if got != tt.want {
			t.Errorf("cleanVSRowName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestAdjustVSPointsByOrder_NoOp_WhenNoCandidates(t *testing.T) {
	pts, raw := adjustVSPointsByOrder(5000000, "5,000,000", nil, 6000000)
	if pts != 5000000 || raw != "5,000,000" {
		t.Errorf("expected unchanged; got pts=%d raw=%q", pts, raw)
	}
}

func TestAdjustVSPointsByOrder_RejectsTooHigh(t *testing.T) {
	// Previous = 6 M; selected = 7 M (invalid increase); candidate 5 M is valid.
	candidates := []vsPointsCandidate{
		{Value: 7000000, Raw: "7000000", Votes: 2, Score: 13},
		{Value: 5000000, Raw: "5000000", Votes: 1, Score: 7},
	}
	pts, _ := adjustVSPointsByOrder(7000000, "7000000", candidates, 6000000)
	if pts != 5000000 {
		t.Errorf("expected 5000000 (fits descending order), got %d", pts)
	}
}

func TestVsCandidateValues_Deduplication(t *testing.T) {
	candidates := []vsPointsCandidate{
		{Value: 100, Votes: 2},
		{Value: 200, Votes: 1},
		{Value: 100, Votes: 1}, // duplicate
	}
	got := vsCandidateValues(candidates)
	if len(got) != 2 {
		t.Errorf("expected 2 unique values, got %d: %v", len(got), got)
	}
	// Should be sorted descending.
	if got[0] != 200 || got[1] != 100 {
		t.Errorf("expected [200 100], got %v", got)
	}
}

func TestReconcileVSPointCandidates_GlobalAdjustment(t *testing.T) {
	// Row 0: 10 M, row 1: 9 M, row 2: erroneously 12 M but has 8 M candidate.
	rows := []vsRowOCRResult{
		{MemberName: "Alpha", Points: 10000000},
		{MemberName: "Beta", Points: 9000000},
		{
			MemberName: "Gamma",
			Points:     12000000,
			Candidates: []vsPointsCandidate{
				{Value: 12000000, Raw: "12000000", Votes: 1, Score: 7},
				{Value: 8000000, Raw: "8000000", Votes: 2, Score: 13},
			},
		},
	}
	result := reconcileVSPointCandidates(rows)
	// Gamma's 12M is higher than previous (9M) so the 8M candidate should win.
	if result[2].Points != 8000000 {
		t.Errorf("expected Gamma adjusted to 8000000, got %d", result[2].Points)
	}
}

func TestFinalizeVSOCRRecords_ConfidenceHigh(t *testing.T) {
	rows := []vsRowOCRResult{
		{MemberName: "Alpha", Points: 10000000, Notes: nil},
		{MemberName: "Beta", Points: 9000000, Notes: []string{"adjusted"}},
	}
	records := finalizeVSOCRRecords(rows)
	if records[0].Confidence != "high" {
		t.Errorf("Alpha confidence = %q, want high", records[0].Confidence)
	}
	if records[1].Confidence != "review" {
		t.Errorf("Beta confidence = %q, want review", records[1].Confidence)
	}
}

func TestMergeVSRecordsByName_NoSupplemental(t *testing.T) {
	primary := []VSOCRRecord{{MemberName: "Alpha", Points: 10000000}}
	result := mergeVSRecordsByName(primary, nil)
	if len(result) != 1 {
		t.Errorf("expected 1, got %d", len(result))
	}
}

func TestMergeVSRecordsByName_AddsNew(t *testing.T) {
	primary := []VSOCRRecord{{MemberName: "Alpha", Points: 10000000}}
	supplemental := []VSOCRRecord{
		{MemberName: "Beta", Points: 8000000},
		{MemberName: "Alpha", Points: 10000000}, // duplicate — should be skipped
	}
	result := mergeVSRecordsByName(primary, supplemental)
	if len(result) != 2 {
		t.Errorf("expected 2, got %d", len(result))
	}
	if result[1].MemberName != "Beta" {
		t.Errorf("expected Beta, got %q", result[1].MemberName)
	}
	if result[1].Confidence != "review" {
		t.Errorf("supplemental confidence = %q, want review", result[1].Confidence)
	}
}

// dayTabStrip builds a fake Mon-Sat day-tab row: the tab at index lit is
// painted white (as the selected tab is), the others medium gray.
func dayTabStrip(width, height, lit int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	gray := color.RGBA{R: 150, G: 150, B: 150, A: 255}
	for x := 0; x < width; x++ {
		c := gray
		if x/tabWidthOf(width) == lit {
			c = white
		}
		for y := 0; y < height; y++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// tabWidthOf mirrors the sampling width used by detectDayByColor.
func tabWidthOf(width int) int {
	return width / len(dayTabs())
}

func TestDetectDayByColor(t *testing.T) {
	tests := []struct {
		name   string
		width  int
		height int
		lit    int
		want   string
	}{
		{"left tab selected", 600, 120, 0, "monday"},
		{"middle tab selected", 600, 120, 2, "wednesday"},
		{"right tab selected", 600, 120, 5, "saturday"},
		{"no tab lit", 600, 120, -1, ""},
		// Only a handful of bright pixels: below the false-positive threshold.
		{"below threshold", 60, 6, 3, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := dayTabStrip(tt.width, tt.height, tt.lit)
			if got := detectDayByColor(img); got != tt.want {
				t.Errorf("detectDayByColor() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDayLightLog(t *testing.T) {
	tabs := dayTabs()
	for i := range tabs {
		tabs[i].light = i
	}
	want := "Mon=0, Tue=1, Wed=2, Thu=3, Fri=4, Sat=5"
	if got := dayLightLog(tabs); got != want {
		t.Errorf("dayLightLog() = %q, want %q", got, want)
	}
}

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
		{"kitten", "sitting", 3},
		{"Gargoland", "gargoland", 0},
	}
	for _, tt := range tests {
		if got := levenshteinDistance(tt.a, tt.b); got != tt.want {
			t.Errorf("levenshteinDistance(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestMin_ReturnsSmallest(t *testing.T) {
	if got := min(); got != 0 {
		t.Errorf("min() = %d, want 0", got)
	}
	if got := min(5, 2, 9); got != 2 {
		t.Errorf("min(5, 2, 9) = %d, want 2", got)
	}
}

func TestMax_ReturnsLarger(t *testing.T) {
	if got := max(3, 7); got != 7 {
		t.Errorf("max(3, 7) = %d, want 7", got)
	}
	if got := max(7, 3); got != 7 {
		t.Errorf("max(7, 3) = %d, want 7", got)
	}
}

func TestAreSimilar(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"Gargoland", "gargoland", false}, // same name ignoring case is not "similar"
		{"Dopet23", "Dopet24", true},      // one edit apart
		{"IRA", "IRAQ Army", true},        // abbreviation contained in the other
		{"Alpha", "Zebra", false},         // unrelated
		{"ab", "abc", true},               // short names still within 3 edits
	}
	for _, tt := range tests {
		if got := areSimilar(tt.a, tt.b); got != tt.want {
			t.Errorf("areSimilar(%q, %q) = %v, want %v", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestBestSimilarMember(t *testing.T) {
	roster := map[string]Member{
		"dopet23":   {ID: 1, Name: "Dopet23"},
		"mtee689":   {ID: 2, Name: "MTee689"},
		"gargoland": {ID: 3, Name: "Gargoland"},
	}

	if m, ok := bestSimilarMember("dopet2e", roster); !ok || m.ID != 1 {
		t.Errorf("bestSimilarMember(dopet2e) = (%v, %v), want member 1", m.ID, ok)
	}
	if m, ok := bestSimilarMember("mtee68", roster); !ok || m.ID != 2 {
		t.Errorf("bestSimilarMember(mtee68) = (%v, %v), want member 2", m.ID, ok)
	}
	if _, ok := bestSimilarMember("zzzzzz", roster); ok {
		t.Errorf("bestSimilarMember(zzzzzz) matched, want no match")
	}
}

func TestAbsInt64_Negative(t *testing.T) {
	if got := absInt64(-42); got != 42 {
		t.Errorf("absInt64(-42) = %d, want 42", got)
	}
	if got := absInt64(0); got != 0 {
		t.Errorf("absInt64(0) = %d, want 0", got)
	}
}

func TestLoginRateLimiter_BlocksAfterMaxFailures(t *testing.T) {
	rl := &loginRateLimiter{attempts: make(map[string][]time.Time)}
	const ip = "203.0.113.7"

	for i := 0; i < rateLimitMaxFail-1; i++ {
		rl.recordFailure(ip)
	}
	if rl.isRateLimited(ip) {
		t.Fatalf("rate limited after %d failures, want not limited", rateLimitMaxFail-1)
	}

	rl.recordFailure(ip)
	if !rl.isRateLimited(ip) {
		t.Errorf("not rate limited after %d failures, want limited", rateLimitMaxFail)
	}
	if rl.isRateLimited("198.51.100.1") {
		t.Errorf("unrelated IP is rate limited")
	}
}

func TestLoginRateLimiter_ExpiresOldFailures(t *testing.T) {
	rl := &loginRateLimiter{attempts: make(map[string][]time.Time)}
	const ip = "203.0.113.8"

	old := time.Now().Add(-rateLimitWindow - time.Minute)
	for i := 0; i < rateLimitMaxFail; i++ {
		rl.attempts[ip] = append(rl.attempts[ip], old)
	}
	if rl.isRateLimited(ip) {
		t.Errorf("failures outside the window still limit the IP")
	}
	if len(rl.attempts[ip]) != 0 {
		t.Errorf("expired failures were not pruned, %d left", len(rl.attempts[ip]))
	}
}

func TestRankBoostMultiplier(t *testing.T) {
	tests := []struct {
		days, maxWeeks int
		want           float64
	}{
		{0, 5, 1},
		{7, 5, 2},
		{14, 5, 4},
		{35, 5, 32},
		{70, 5, 32},
		{70, 0, 32}, // unset maxWeeks falls back to defaultRankBoostWeeks (5)
	}
	for _, tt := range tests {
		got := rankBoostMultiplier(tt.days, tt.maxWeeks)
		if got != tt.want {
			t.Errorf("rankBoostMultiplier(%d, %d) = %v, want %v", tt.days, tt.maxWeeks, got, tt.want)
		}
	}
}

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		want       string
	}{
		{"forwarded-for first hop", map[string]string{"X-Forwarded-For": "198.51.100.2, 10.0.0.1"}, "127.0.0.1:1234", "198.51.100.2"},
		{"real-ip", map[string]string{"X-Real-IP": "198.51.100.3"}, "127.0.0.1:1234", "198.51.100.3"},
		{"remote addr without port", nil, "198.51.100.4:5678", "198.51.100.4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			if got := getClientIP(req); got != tt.want {
				t.Errorf("getClientIP() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGenerateRandomPassword(t *testing.T) {
	const length = 24
	pw, err := generateRandomPassword(length)
	if err != nil {
		t.Fatalf("generateRandomPassword: %v", err)
	}
	if len(pw) != length {
		t.Errorf("len = %d, want %d", len(pw), length)
	}
	for _, c := range pw {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
			t.Errorf("password contains %q outside the alphanumeric charset", c)
		}
	}
}

func TestNullableHelpers(t *testing.T) {
	if got := nullableInt64(nil); got != nil {
		t.Errorf("nullableInt64(nil) = %v, want nil", got)
	}
	v64 := int64(9)
	if got := nullableInt64(&v64); got != int64(9) {
		t.Errorf("nullableInt64 = %v, want 9", got)
	}
	s := "x"
	if got := nullableString(&s); got != "x" {
		t.Errorf("nullableString = %v, want x", got)
	}
	if got := nullableString(nil); got != nil {
		t.Errorf("nullableString(nil) = %v, want nil", got)
	}
	i := 4
	if got := nullableIntPtr(&i); got != 4 {
		t.Errorf("nullableIntPtr = %v, want 4", got)
	}
	if got := nullableIntPtr(nil); got != nil {
		t.Errorf("nullableIntPtr(nil) = %v, want nil", got)
	}
	if got := nullableStringPtr(&s); got != "x" {
		t.Errorf("nullableStringPtr = %v, want x", got)
	}
	if got := nullableStringPtr(nil); got != nil {
		t.Errorf("nullableStringPtr(nil) = %v, want nil", got)
	}
}

func TestGetMondayOfWeek(t *testing.T) {
	tests := []struct {
		date time.Time
		want string
	}{
		{time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), "2026-12-28"},   // Saturday
		{time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), "2026-12-28"}, // Monday
		{time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC), "2026-12-28"},   // Sunday
	}
	for _, tt := range tests {
		got := getMondayOfWeek(tt.date).Format("2006-01-02")
		if got != tt.want {
			t.Errorf("getMondayOfWeek(%s) = %s, want %s", tt.date.Format("2006-01-02"), got, tt.want)
		}
	}
}

func TestCalculateMemberScore_Components(t *testing.T) {
	member := Member{ID: 1, Rank: "R3"}
	ctx := &RankingContext{
		Settings:          Settings{RecentConductorPenaltyDays: 0, FirstTimeConductorBoost: 0},
		RecommendationMap: map[int]int{1: 1},
		AwardScoreMap:     map[int]int{1: 3},
		ConductorStats:    map[int]ConductorStat{},
		ReferenceDate:     time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	// 1 recommendation = 10 points, plus 3 award points; R3 gets no rank boost.
	if got := calculateMemberScore(member, ctx); got != 13 {
		t.Errorf("calculateMemberScore = %d, want 13", got)
	}
}

func TestCalculateMemberScore_FirstTimeConductorBoost(t *testing.T) {
	member := Member{ID: 2, Rank: "R3"}
	ctx := &RankingContext{
		Settings:          Settings{FirstTimeConductorBoost: 7},
		RecommendationMap: map[int]int{2: 1},
		AwardScoreMap:     map[int]int{},
		ConductorStats:    map[int]ConductorStat{},
		ReferenceDate:     time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	// 10 points from the recommendation, then the first-time boost applies.
	if got := calculateMemberScore(member, ctx); got != 17 {
		t.Errorf("calculateMemberScore = %d, want 17", got)
	}
}

func TestCalculateMemberScore_RecentConductorPenalty(t *testing.T) {
	setupTestDB(t)
	member := Member{ID: 3, Rank: "R3"}
	lastDate := "2026-12-31"
	ctx := &RankingContext{
		Settings:          Settings{RecentConductorPenaltyDays: 5, AboveAverageConductorPenalty: 2},
		AvgConductorCount: 0,
		RecommendationMap: map[int]int{3: 1},
		AwardScoreMap:     map[int]int{},
		ConductorStats: map[int]ConductorStat{
			3: {Count: 1, LastDate: &lastDate},
		},
		ReferenceDate: time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	// 10 points, 1 day since conducting: penalty 5-1 = 4, above average (1 > 0): -2.
	if got := calculateMemberScore(member, ctx); got != 4 {
		t.Errorf("calculateMemberScore = %d, want 4", got)
	}
}

func TestInitSessionStore_GeneratesKeyWithoutEnv(t *testing.T) {
	t.Setenv("SESSION_KEY", "")
	t.Setenv("PRODUCTION", "")
	t.Setenv("HTTPS", "")
	initSessionStore()
	if store == nil {
		t.Fatal("initSessionStore left store nil")
	}
	if store.Options.Secure {
		t.Error("Secure cookie flag set outside production")
	}
	if !store.Options.HttpOnly {
		t.Error("HttpOnly cookie flag not set")
	}
}

func setupTestDB(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "test.db"))
	if err := initDB(); err != nil {
		t.Fatalf("initDB: %v", err)
	}
	t.Cleanup(func() { db.Close() })
}

func TestLoadSettings_ReadsSeededRow(t *testing.T) {
	setupTestDB(t)
	settings, err := loadSettings()
	if err != nil {
		t.Fatalf("loadSettings: %v", err)
	}
	if settings.ID == 0 {
		t.Errorf("loadSettings returned ID 0, want a seeded row")
	}
	if settings.ServerTimezone == "" {
		t.Errorf("ServerTimezone empty, want a default")
	}
}

func TestGetServerLocation_FallsBackToUTCOnInvalidZone(t *testing.T) {
	setupTestDB(t)
	if _, err := db.Exec("UPDATE settings SET server_timezone = ?", "Not/AZone"); err != nil {
		t.Fatalf("update timezone: %v", err)
	}
	if got := getServerLocation().String(); got != "UTC" {
		t.Errorf("getServerLocation() = %q, want UTC", got)
	}
}

func TestGetServerLocation_UsesConfiguredZone(t *testing.T) {
	setupTestDB(t)
	if _, err := db.Exec("UPDATE settings SET server_timezone = ?", "Europe/Berlin"); err != nil {
		t.Fatalf("update timezone: %v", err)
	}
	if got := getServerLocation().String(); got != "Europe/Berlin" {
		t.Errorf("getServerLocation() = %q, want Europe/Berlin", got)
	}
}

func TestParseDateAndFormatDateString_RoundTrip(t *testing.T) {
	setupTestDB(t)
	if _, err := db.Exec("UPDATE settings SET server_timezone = ?", "UTC"); err != nil {
		t.Fatalf("update timezone: %v", err)
	}
	d, err := parseDate("2027-01-02")
	if err != nil {
		t.Fatalf("parseDate: %v", err)
	}
	if got := formatDateString(d); got != "2027-01-02" {
		t.Errorf("formatDateString = %q, want 2027-01-02", got)
	}
	if _, err := parseDate("not-a-date"); err == nil {
		t.Errorf("parseDate(not-a-date) returned no error")
	}
}

func TestFormatTimeAcrossTimezones_InvalidBaseTimeReturnedAsIs(t *testing.T) {
	setupTestDB(t)
	got := formatTimeAcrossTimezones("15", time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), Settings{DisplayTimezones: `["Europe/London"]`})
	if got != "15" {
		t.Errorf("formatTimeAcrossTimezones(\"15\") = %q, want \"15\"", got)
	}
}

func TestFormatTimeAcrossTimezones_ListsServerAndDisplayZones(t *testing.T) {
	setupTestDB(t)
	if _, err := db.Exec("UPDATE settings SET server_timezone = ?", "UTC"); err != nil {
		t.Fatalf("update timezone: %v", err)
	}
	settings := Settings{DisplayTimezones: `["Europe/London","Not/AZone"]`}
	got := formatTimeAcrossTimezones("15:00", time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC), settings)
	want := "15:00 ST / 15:00 GMT"
	if got != want {
		t.Errorf("formatTimeAcrossTimezones = %q, want %q", got, want)
	}
}

func TestBuildRankingContext_LoadsSettings(t *testing.T) {
	setupTestDB(t)
	ref := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	ctx, err := buildRankingContext(ref)
	if err != nil {
		t.Fatalf("buildRankingContext: %v", err)
	}
	if !ctx.ReferenceDate.Equal(ref) {
		t.Errorf("ReferenceDate = %v, want %v", ctx.ReferenceDate, ref)
	}
	if ctx.Settings.ID == 0 {
		t.Errorf("Settings not loaded")
	}
}

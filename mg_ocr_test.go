package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"reflect"
	"testing"

	gosseract "github.com/otiai10/gosseract/v2"
)

func mgTestGray(w, h int, fill uint8) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = fill
	}
	return img
}

func mgTestFill(img *image.Gray, r mgRect, v uint8) {
	for y := r.y0; y < r.y1; y++ {
		for x := r.x0; x < r.x1; x++ {
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
}

func mgTestDecode(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	return img
}

func mgTestGrayAt(img image.Image, x, y int) uint8 {
	r, _, _, _ := img.At(x, y).RGBA()
	return uint8(r >> 8)
}

func TestMgFindDialogBounds_LightBoxOnDark(t *testing.T) {
	img := mgTestGray(200, 300, 0)
	mgTestFill(img, mgRect{50, 60, 150, 240}, 255)

	x0, y0, x1, y1 := mgFindDialogBounds(img, 200, 300)
	if x0 != 50 || y0 != 60 || x1 != 150 || y1 != 240 {
		t.Errorf("mgFindDialogBounds = (%d,%d,%d,%d), want (50,60,150,240)", x0, y0, x1, y1)
	}
}

func TestMgFindVerticalSegments_SingleColumnBand(t *testing.T) {
	img := mgTestGray(100, 20, 0)
	mgTestFill(img, mgRect{30, 0, 40, 20}, 200)

	got := mgFindVerticalSegments(img, mgRect{0, 0, 100, 20})
	want := []mgRect{{28, 0, 42, 20}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mgFindVerticalSegments = %v, want %v", got, want)
	}
}

func TestMgFindVerticalSegments_TooNarrow(t *testing.T) {
	img := mgTestGray(100, 20, 200)
	if got := mgFindVerticalSegments(img, mgRect{0, 0, 10, 20}); got != nil {
		t.Errorf("mgFindVerticalSegments on 10px rect = %v, want nil", got)
	}
}

func TestMgFindHorizontalSegments_SingleRowBand(t *testing.T) {
	img := mgTestGray(100, 100, 0)
	mgTestFill(img, mgRect{0, 30, 100, 40}, 200)

	got := mgFindHorizontalSegments(img, mgRect{0, 0, 100, 100})
	want := []mgRect{{0, 28, 100, 42}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mgFindHorizontalSegments = %v, want %v", got, want)
	}
}

func TestMgFindHorizontalSegments_TooShort(t *testing.T) {
	img := mgTestGray(100, 100, 200)
	if got := mgFindHorizontalSegments(img, mgRect{0, 0, 100, 10}); got != nil {
		t.Errorf("mgFindHorizontalSegments on 10px rect = %v, want nil", got)
	}
}

func TestMgCropAndBinarize_WhiteTest(t *testing.T) {
	img := mgTestGray(10, 10, 0)
	mgTestFill(img, mgRect{0, 0, 5, 10}, 255)

	data, err := mgCropAndBinarize(img, mgRect{0, 0, 10, 10}, 1)
	if err != nil {
		t.Fatalf("mgCropAndBinarize: %v", err)
	}
	out := mgTestDecode(t, data)
	if b := out.Bounds(); b.Dx() != 30 || b.Dy() != 30 {
		t.Fatalf("output size = %v, want 30x30", b)
	}
	if v := mgTestGrayAt(out, 1, 1); v != 0 {
		t.Errorf("white pixel binarised to %d, want 0", v)
	}
	if v := mgTestGrayAt(out, 20, 1); v != 255 {
		t.Errorf("dark pixel binarised to %d, want 255", v)
	}
}

func TestMgCropAndBinarize_InvertThreshold(t *testing.T) {
	img := mgTestGray(10, 10, 0)
	mgTestFill(img, mgRect{0, 0, 5, 10}, 255)

	data, err := mgCropAndBinarize(img, mgRect{0, 0, 10, 10}, 2)
	if err != nil {
		t.Fatalf("mgCropAndBinarize: %v", err)
	}
	out := mgTestDecode(t, data)
	if v := mgTestGrayAt(out, 1, 1); v != 0 {
		t.Errorf("bright text pixel = %d, want 0 (dark text on light)", v)
	}
	if v := mgTestGrayAt(out, 20, 1); v != 255 {
		t.Errorf("dark background pixel = %d, want 255", v)
	}
}

func TestMgCropAndBinarize_UsesSubRect(t *testing.T) {
	img := mgTestGray(20, 20, 0)
	mgTestFill(img, mgRect{10, 10, 20, 20}, 255)

	data, err := mgCropAndBinarize(img, mgRect{10, 10, 20, 20}, 1)
	if err != nil {
		t.Fatalf("mgCropAndBinarize: %v", err)
	}
	out := mgTestDecode(t, data)
	if b := out.Bounds(); b.Dx() != 30 || b.Dy() != 30 {
		t.Fatalf("output size = %v, want 30x30", b)
	}
	if v := mgTestGrayAt(out, 15, 15); v != 0 {
		t.Errorf("white sub-rect pixel = %d, want 0", v)
	}
}

func TestMgEncodeUpscaled_TriplesEachPixel(t *testing.T) {
	src := image.NewGray(image.Rect(0, 0, 2, 1))
	src.SetGray(0, 0, color.Gray{Y: 10})
	src.SetGray(1, 0, color.Gray{Y: 200})

	data, err := mgEncodeUpscaled(src, 2, 1)
	if err != nil {
		t.Fatalf("mgEncodeUpscaled: %v", err)
	}
	out := mgTestDecode(t, data)
	if b := out.Bounds(); b.Dx() != 6 || b.Dy() != 3 {
		t.Fatalf("output size = %v, want 6x3", b)
	}
	for dy := 0; dy < 3; dy++ {
		for dx := 0; dx < 6; dx++ {
			want := uint8(10)
			if dx >= 3 {
				want = 200
			}
			if v := mgTestGrayAt(out, dx, dy); v != want {
				t.Errorf("pixel (%d,%d) = %d, want %d", dx, dy, v, want)
			}
		}
	}
}

func TestMgReadRankDigits_NoInk(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, mgTestGray(40, 40, 255)); err != nil {
		t.Fatal(err)
	}
	if got := mgReadRankDigits(buf.Bytes()); got != "" {
		t.Errorf("mgReadRankDigits(blank) = %q, want empty", got)
	}
}

func TestMgReadRankDigits_BadData(t *testing.T) {
	if got := mgReadRankDigits([]byte("not an image")); got != "" {
		t.Errorf("mgReadRankDigits(garbage) = %q, want empty", got)
	}
}

func TestMgNormalizeName(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"empty", "", ""},
		{"clean tag", "[RSRP]Gargoland", "[RSRP]Gargoland"},
		{"missing opening bracket", "RSRP]Gargoland", "[RSRP]Gargoland"},
		{"space before closing bracket", "[RSRP ]Gargoland", "[RSRP]Gargoland"},
		{"space instead of closing bracket", "[RSRP Gargoland", "[RSRP]Gargoland"},
		{"pipe instead of closing bracket", "[RSRP|Gargoland", "[RSRP]Gargoland"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mgNormalizeName(tt.input); got != tt.want {
				t.Errorf("mgNormalizeName(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMgNormalizeDamage(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"decimal point", "Total Damage: 27.35G", "Total Damage: 27.35G"},
		{"colon for point", "Total Damage: 27:35G", "Total Damage: 27.35G"},
		{"dropped decimal", "Total Damage: 2735G", "Total Damage: 27.35G"},
		{"five digits with misread point", "Total Damage: 12430G", "Total Damage: 12.30G"},
		{"trailing 6 read for G", "Total Damage: 2735 6", "Total Damage: 27.35G"},
		{"implausibly long integer", "Total Damage: 1234567G", "Total Damage: 1234567G"},
		{"no damage", "garbage", "garbage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mgNormalizeDamage(tt.input); got != tt.want {
				t.Errorf("mgNormalizeDamage(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMgParseRawDamageInt(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"21'488'577'041", 21488577041},
		{"", 0},
		{"no digits", 0},
	}
	for _, tt := range tests {
		if got := mgParseRawDamageInt(tt.input); got != tt.want {
			t.Errorf("mgParseRawDamageInt(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestMgParseDamageInt(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"Total Damage: 27.35G", 27_350_000_000},
		{"Total Damage: 962M", 962_000_000},
		{"Total Damage: 1.5M", 1_500_000},
		{"Total Damage: 2G", 2_000_000_000},
		{"nothing here", 0},
	}
	for _, tt := range tests {
		if got := mgParseDamageInt(tt.input); got != tt.want {
			t.Errorf("mgParseDamageInt(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestMgFormatDamageStr(t *testing.T) {
	tests := []struct {
		input int64
		want  string
	}{
		{2_370_000_000, "2.37G"},
		{498_130_000, "498.13M"},
		{0, "0.00M"},
	}
	for _, tt := range tests {
		if got := mgFormatDamageStr(tt.input); got != tt.want {
			t.Errorf("mgFormatDamageStr(%d) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestMgParseDamageStr(t *testing.T) {
	if got := mgParseDamageStr("Total Damage: 27.35G"); got != "27.35G" {
		t.Errorf("mgParseDamageStr = %q, want %q", got, "27.35G")
	}
	if got := mgParseDamageStr("27.35G"); got != "27.35G" {
		t.Errorf("mgParseDamageStr without prefix = %q, want unchanged", got)
	}
}

func TestMgReconstructSequence_FillsFail(t *testing.T) {
	rows := []mgMemberRow{
		{rankStr: `OK "5"`},
		{rankStr: `OK "6"`},
		{rankStr: `FAIL ""`},
		{rankStr: `OK "8"`},
	}
	mgReconstructSequence(rows)
	if rows[2].rankStr != `CORR "7"` {
		t.Errorf("failed rank = %q, want %q", rows[2].rankStr, `CORR "7"`)
	}
	if rows[0].rankStr != `OK "5"` || rows[3].rankStr != `OK "8"` {
		t.Errorf("consistent ranks were changed: %q, %q", rows[0].rankStr, rows[3].rankStr)
	}
}

func TestMgReconstructSequence_FixesMisread(t *testing.T) {
	rows := []mgMemberRow{
		{rankStr: `OK "5"`},
		{rankStr: `OK "6"`},
		{rankStr: `OK "9"`},
		{rankStr: `OK "8"`},
	}
	mgReconstructSequence(rows)
	if want := `FIXD "7" (was "9")`; rows[2].rankStr != want {
		t.Errorf("misread rank = %q, want %q", rows[2].rankStr, want)
	}
}

func TestMgReconstructSequence_NoOKRanks(t *testing.T) {
	rows := []mgMemberRow{{rankStr: `FAIL ""`}, {rankStr: `FAIL ""`}}
	mgReconstructSequence(rows)
	if rows[0].rankStr != `FAIL ""` || rows[1].rankStr != `FAIL ""` {
		t.Errorf("ranks changed without any OK anchor: %v", rows)
	}
	mgReconstructSequence(nil)
}

func TestMgIsRowNonWhite(t *testing.T) {
	white := mgTestGray(100, 1, 255)
	if mgIsRowNonWhite(white, 0, 100) {
		t.Error("all-white row reported as non-white")
	}
	dark := mgTestGray(100, 1, 0)
	if !mgIsRowNonWhite(dark, 0, 100) {
		t.Error("all-black row reported as white")
	}
}

func TestMgFindColumnBounds(t *testing.T) {
	img := mgTestGray(100, 10, 255)
	mgTestFill(img, mgRect{20, 0, 60, 10}, 0)

	x0, x1 := mgFindColumnBounds(img, 0, 10, 100)
	if x0 != 20 || x1 != 60 {
		t.Errorf("mgFindColumnBounds = (%d,%d), want (20,60)", x0, x1)
	}
}

func TestMgFindColoredRegions(t *testing.T) {
	img := mgTestGray(100, 100, 255)
	mgTestFill(img, mgRect{20, 30, 60, 60}, 0)
	mgTestFill(img, mgRect{20, 80, 60, 90}, 0)

	got := mgFindColoredRegions(img, 100, 100)
	want := []mgRect{{20, 30, 60, 60}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("mgFindColoredRegions = %v, want %v (10-row band must be ignored)", got, want)
	}
}

func TestMgLuma(t *testing.T) {
	img := mgTestGray(2, 1, 255)
	img.SetGray(1, 0, color.Gray{Y: 0})
	if got := mgLuma(img, 0, 0); got != 255 {
		t.Errorf("mgLuma(white) = %d, want 255", got)
	}
	if got := mgLuma(img, 1, 0); got != 0 {
		t.Errorf("mgLuma(black) = %d, want 0", got)
	}
}

func TestMgEdgeLineRuns_FindsTextBand(t *testing.T) {
	img := mgTestGray(100, 60, 255)
	for y := 10; y < 30; y++ {
		for x := 0; x < 100; x += 2 {
			img.SetGray(x, y, color.Gray{Y: 0})
		}
	}

	runs := mgEdgeLineRuns(img, 100, 60, 0, 1, 0, 1, 20)
	if len(runs) != 1 {
		t.Fatalf("mgEdgeLineRuns = %v, want exactly one run", runs)
	}
	if runs[0][0] > 10 || runs[0][1] < 30 || runs[0][1]-runs[0][0] < 6 {
		t.Errorf("run = %v, want it to cover rows 10..29", runs[0])
	}
}

func TestMgEdgeLineRuns_TooSmallStrip(t *testing.T) {
	img := mgTestGray(100, 60, 0)
	if got := mgEdgeLineRuns(img, 100, 60, 0, 0.05, 0, 1, 20); got != nil {
		t.Errorf("mgEdgeLineRuns on narrow strip = %v, want nil", got)
	}
}

func TestMgExtractEventDate_DegenerateCrop(t *testing.T) {
	img := mgTestGray(100, 5, 255)
	if got := mgExtractEventDate(img, 100, 5); got != "" {
		t.Errorf("mgExtractEventDate on too-short image = %q, want empty", got)
	}
	if got := mgExtractEventDate(img, 0, 0); got != "" {
		t.Errorf("mgExtractEventDate on empty image = %q, want empty", got)
	}
}

func TestMgFixDamageOutliers_RepairsDroppedDecimal(t *testing.T) {
	members := []mgMemberOCR{
		{Rank: 10, DamageOK: true, DamageInt: 1_500_000_000},
		{Rank: 11, DamageOK: true, DamageInt: 1_200_000_000},
		{Rank: 12, DamageOK: true, DamageInt: 152_000_000_000},
	}
	mgFixDamageOutliers(members)
	if members[2].DamageInt != 1_520_000_000 {
		t.Errorf("repaired damage = %d, want 1520000000", members[2].DamageInt)
	}
	if members[2].DamageStr != "1.52G" || !members[2].DamageOK {
		t.Errorf("repaired member = %q ok=%v, want \"1.52G\" ok=true", members[2].DamageStr, members[2].DamageOK)
	}
	if members[0].DamageInt != 1_500_000_000 || members[1].DamageInt != 1_200_000_000 {
		t.Errorf("plausible damages changed: %d, %d", members[0].DamageInt, members[1].DamageInt)
	}
}

func TestMgFixDamageOutliers_SkipsInvalid(t *testing.T) {
	members := []mgMemberOCR{
		{Rank: 10, DamageOK: false, DamageInt: 152_000_000_000},
		{Rank: 11, DamageOK: true, DamageInt: 1_200_000_000},
	}
	mgFixDamageOutliers(members)
	if members[0].DamageInt != 152_000_000_000 {
		t.Errorf("unvalidated damage was changed to %d", members[0].DamageInt)
	}
}

func TestMgOcrSegment_BlankNeverMatches(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, mgTestGray(60, 20, 255)); err != nil {
		t.Fatal(err)
	}
	if _, ok := mgOcrSegment(buf.Bytes(), gosseract.PSM_SINGLE_LINE, "", mgRankRe, nil); ok {
		t.Error("mgOcrSegment on blank image matched mgRankRe")
	}
	if _, ok := mgOcrSegment([]byte("not a png"), gosseract.PSM_SINGLE_LINE, "", mgRankRe, nil); ok {
		t.Error("mgOcrSegment on invalid image matched")
	}
}

func TestMgProcessImage_DecodeError(t *testing.T) {
	if _, err := mgProcessImage([]byte("not an image")); err == nil {
		t.Error("mgProcessImage(garbage) returned no error")
	}
}

func TestMgProcessImage_BlankScreenshot(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, mgTestGray(400, 800, 255)); err != nil {
		t.Fatal(err)
	}
	res, err := mgProcessImage(buf.Bytes())
	if err != nil {
		t.Fatalf("mgProcessImage: %v", err)
	}
	if len(res.Members) != 0 {
		t.Errorf("blank screenshot produced %d members, want 0", len(res.Members))
	}
	if res.TopPlayerName != "" || res.TopPlayerDmgInt != 0 {
		t.Errorf("blank screenshot produced top player %q %d", res.TopPlayerName, res.TopPlayerDmgInt)
	}
}

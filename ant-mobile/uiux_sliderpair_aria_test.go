package antmobile

import (
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// spAriaCheckThumb checks one RoleSlider accessible node: its role, shared
// label, Range(lo,hi), Step, and that Now is the wanted displayed value (inside
// [lo,hi] whenever lo<=hi).
func spAriaCheckThumb(t *testing.T, a ui.AccessInfo, name string, lo, hi, step, wantNow float64) {
	t.Helper()
	if a.Role != ui.RoleSlider {
		t.Fatalf("role=%v want RoleSlider", a.Role)
	}
	if a.Name != name {
		t.Fatalf("label=%q want %q", a.Name, name)
	}
	if a.Min != lo || a.Max != hi {
		t.Fatalf("Range=%v..%v want %v..%v", a.Min, a.Max, lo, hi)
	}
	if a.Step != step {
		t.Fatalf("Step=%v want %v", a.Step, step)
	}
	if a.Now != wantNow {
		t.Fatalf("Now=%v want displayed value %v (info=%+v)", a.Now, wantNow, a)
	}
	if lo <= hi && (a.Now < lo || a.Now > hi) {
		t.Fatalf("Now=%v outside aria min/max %v..%v", a.Now, lo, hi)
	}
	if !a.Focusable || a.Disabled {
		t.Fatalf("thumb should stay Focusable and enabled: %+v", a)
	}
}

// spAriaCheckThumbX checks that a thumb is drawn at fraction frac of the
// SliderPair track. The accessible hit box is the 32x29 thumb rect clipped by
// the control/window, so its visible bounds are the intersection of
// [centre-16, centre+16] with [root.X, root.X+root.W] (e.g. at 0% the left
// side is clipped 2 DIP, at 100% the right side is clipped 2 DIP).
func spAriaCheckThumbX(t *testing.T, a ui.AccessInfo, root ui.Rect, frac float32, tag string) {
	t.Helper()
	centre := float64(pairPoint(root, frac).X)
	visLeft := math.Max(centre-16, float64(root.X))
	visRight := math.Min(centre+16, float64(root.X+root.W))
	if math.Abs(float64(a.Bounds.X)-visLeft) > 0.05 ||
		math.Abs(float64(a.Bounds.W)-(visRight-visLeft)) > 0.05 ||
		math.Abs(float64(a.Bounds.Y)-float64(root.Y)) > 0.05 ||
		math.Abs(float64(a.Bounds.H)-29) > 0.05 {
		t.Fatalf("%s: thumb visible bounds=%v want x=%.2f w=%.2f (centre %.2f, frac %.2f)",
			tag, a.Bounds, visLeft, visRight-visLeft, centre, frac)
	}
}

// spAriaPairCountSliders returns how many RoleSlider nodes exist, including
// any unnamed ones, so the pair cannot leak an extra accessible node.
func spAriaPairCountSliders(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSlider {
			n++
		}
	}
	return n
}

// Program Set may leave either signal out of [lo,hi] or crossed. The thumb
// geometry and popover show sliderClamp(own,lo,hi), so Now must be that same
// displayed value, while the user signals keep their raw values and no
// OnChange/OnAfterChange runs. Also covers both-out and each side separately.
func TestUIUXMobileSliderPairARIANowClampsOutOfRange(t *testing.T) {
	changes, after := 0, 0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("越界范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := pairRoot(t, tt, "越界范围", 29)

	cases := []struct {
		name              string
		rawLow, rawHigh   float64
		wantLow, wantHigh float64
		fracLow, fracHigh float32
	}{
		{name: "normal", rawLow: 20, rawHigh: 80, wantLow: 20, wantHigh: 80, fracLow: 0.2, fracHigh: 0.8},
		{name: "low-below-lo", rawLow: -30, rawHigh: 80, wantLow: 0, wantHigh: 80, fracLow: 0, fracHigh: 0.8},
		{name: "low-above-hi", rawLow: 120, rawHigh: 80, wantLow: 100, wantHigh: 80, fracLow: 1, fracHigh: 0.8},
		{name: "high-below-lo", rawLow: 20, rawHigh: -30, wantLow: 20, wantHigh: 0, fracLow: 0.2, fracHigh: 0},
		{name: "high-above-hi", rawLow: 20, rawHigh: 150, wantLow: 20, wantHigh: 100, fracLow: 0.2, fracHigh: 1},
		{name: "both-outside", rawLow: -30, rawHigh: 150, wantLow: 0, wantHigh: 100, fracLow: 0, fracHigh: 1},
		{name: "both-outside-reversed", rawLow: 150, rawHigh: -30, wantLow: 100, wantHigh: 0, fracLow: 1, fracHigh: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			low.Set(tc.rawLow)
			high.Set(tc.rawHigh)
			tt.Frame()
			tt.Frame()
			if low.Get() != tc.rawLow || high.Get() != tc.rawHigh {
				t.Fatalf("signals rewritten: low=%v high=%v want raw %v/%v", low.Get(), high.Get(), tc.rawLow, tc.rawHigh)
			}
			if changes != 0 || after != 0 {
				t.Fatalf("program Set must not call callbacks: changes=%d after=%d", changes, after)
			}
			info := sliderPairInfo(t, tt, "越界范围")
			wantNow := [2]float64{tc.wantLow, tc.wantHigh}
			fracs := [2]float32{tc.fracLow, tc.fracHigh}
			for k := range info {
				spAriaCheckThumb(t, info[k], "越界范围", 0, 100, 5, wantNow[k])
				spAriaCheckThumbX(t, info[k], root, fracs[k], tc.name)
			}
			if n := spAriaPairCountSliders(tt); n != 2 {
				t.Fatalf("exactly two RoleSlider nodes expected, got %d", n)
			}
		})
	}
}

// Crossed program values keep each thumb at its own clamped signal (low=90
// draws low at 90%, high=20 draws high at 20%), matching the Round 11 visual
// contract, so Now is 90/20 rather than swapped/sorted. The fill still spans
// the sorted displayed min..max interval. The raw signals are never swapped.
func TestUIUXMobileSliderPairARIANowCrossedOwnClampAndFill(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("交叉范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := pairRoot(t, tt, "交叉范围", 29)

	cases := []struct {
		name              string
		rawLow, rawHigh   float64
		wantLow, wantHigh float64
		fracLow, fracHigh float32
		fillLo, fillHi    float32
	}{
		{name: "crossed-in-range", rawLow: 90, rawHigh: 20, wantLow: 90, wantHigh: 20, fracLow: 0.9, fracHigh: 0.2, fillLo: 0.2, fillHi: 0.9},
		{name: "crossed-skewed", rawLow: 60, rawHigh: 40, wantLow: 60, wantHigh: 40, fracLow: 0.6, fracHigh: 0.4, fillLo: 0.4, fillHi: 0.6},
		{name: "crossed-low-above-hi", rawLow: 120, rawHigh: 20, wantLow: 100, wantHigh: 20, fracLow: 1, fracHigh: 0.2, fillLo: 0.2, fillHi: 1},
		{name: "crossed-high-below-lo", rawLow: 80, rawHigh: -30, wantLow: 80, wantHigh: 0, fracLow: 0.8, fracHigh: 0, fillLo: 0, fillHi: 0.8},
		{name: "crossed-both-outside", rawLow: 150, rawHigh: -30, wantLow: 100, wantHigh: 0, fracLow: 1, fracHigh: 0, fillLo: 0, fillHi: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			low.Set(tc.rawLow)
			high.Set(tc.rawHigh)
			tt.Frame()
			tt.Frame()
			if low.Get() != tc.rawLow || high.Get() != tc.rawHigh {
				t.Fatalf("crossed program Set must keep raw signals: low=%v high=%v want %v/%v",
					low.Get(), high.Get(), tc.rawLow, tc.rawHigh)
			}
			if changes != 0 || after != 0 {
				t.Fatalf("crossed program Set must not call callbacks: changes=%d after=%d", changes, after)
			}
			info := sliderPairInfo(t, tt, "交叉范围")
			wantNow := [2]float64{tc.wantLow, tc.wantHigh}
			fracs := [2]float32{tc.fracLow, tc.fracHigh}
			for k := range info {
				spAriaCheckThumb(t, info[k], "交叉范围", 0, 100, 5, wantNow[k])
				spAriaCheckThumbX(t, info[k], root, fracs[k], tc.name)
				if info[k].Now < 0 || info[k].Now > 100 {
					t.Fatalf("crossed Now=%v outside 0..100", info[k].Now)
				}
			}
			// Fill uses the sorted displayed min..max interval even though the
			// low node is drawn to the right of the high node.
			y := int(root.Y) + 14
			mid := int(pairPoint(root, (tc.fillLo+tc.fillHi)/2).X)
			if !exactPixel(tt.Image(), mid, y, light.Primary) {
				t.Fatalf("%s: fill midpoint at (%d,%d) should be Primary: %+v",
					tc.name, mid, y, tt.Image().RGBAAt(mid, y))
			}
			if tc.fillLo > 0.05 {
				left := int(pairPoint(root, 0.05).X)
				if exactPixel(tt.Image(), left, y, light.Primary) {
					t.Fatalf("%s: fill should start at displayed min %.2f, not cover 5%%: %+v",
						tc.name, tc.fillLo, tt.Image().RGBAAt(left, y))
				}
			}
		})
	}
}

// Normal, equal and boundary values keep their exact displayed Now; equal
// values place both thumbs at the same centre and a degenerate lo==hi range
// keeps its old non-panicking display (both thumbs at lo, no fill).
func TestUIUXMobileSliderPairARIANowNormalEqualBoundaryAndDegenerate(t *testing.T) {
	changes, after := 0, 0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("边界范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := pairRoot(t, tt, "边界范围", 29)

	cases := []struct {
		name              string
		rawLow, rawHigh   float64
		wantLow, wantHigh float64
		fracLow, fracHigh float32
	}{
		{name: "normal", rawLow: 20, rawHigh: 80, wantLow: 20, wantHigh: 80, fracLow: 0.2, fracHigh: 0.8},
		{name: "equal-middle", rawLow: 50, rawHigh: 50, wantLow: 50, wantHigh: 50, fracLow: 0.5, fracHigh: 0.5},
		{name: "equal-lo", rawLow: 0, rawHigh: 0, wantLow: 0, wantHigh: 0, fracLow: 0, fracHigh: 0},
		{name: "equal-hi", rawLow: 100, rawHigh: 100, wantLow: 100, wantHigh: 100, fracLow: 1, fracHigh: 1},
		{name: "low-at-lo-high-at-hi", rawLow: 0, rawHigh: 100, wantLow: 0, wantHigh: 100, fracLow: 0, fracHigh: 1},
		{name: "low-at-hi-high-at-lo-crossed-boundary", rawLow: 100, rawHigh: 0, wantLow: 100, wantHigh: 0, fracLow: 1, fracHigh: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			low.Set(tc.rawLow)
			high.Set(tc.rawHigh)
			tt.Frame()
			tt.Frame()
			if low.Get() != tc.rawLow || high.Get() != tc.rawHigh {
				t.Fatalf("raw signals changed: low=%v high=%v", low.Get(), high.Get())
			}
			if changes != 0 || after != 0 {
				t.Fatalf("program Set must not call callbacks: changes=%d after=%d", changes, after)
			}
			info := sliderPairInfo(t, tt, "边界范围")
			wantNow := [2]float64{tc.wantLow, tc.wantHigh}
			fracs := [2]float32{tc.fracLow, tc.fracHigh}
			for k := range info {
				spAriaCheckThumb(t, info[k], "边界范围", 0, 100, 5, wantNow[k])
				spAriaCheckThumbX(t, info[k], root, fracs[k], tc.name)
			}
			if tc.fracLow == tc.fracHigh {
				if info[0].Bounds != info[1].Bounds {
					t.Fatalf("equal values must place both thumbs at the same centre: %+v / %+v",
						info[0].Bounds, info[1].Bounds)
				}
			}
		})
	}

	// Degenerate lo==hi: both thumbs at the left end; Range min=max=lo; Now=lo
	// (the same fallback used by drawing); signals keep their raw program values.
	t.Run("degenerate-lo-eq-hi", func(t *testing.T) {
		dlow, dhigh := ui.NewSignal(3.0), ui.NewSignal(30.0)
		dtt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(dlow, dhigh, SliderRange(10, 10), SliderStep(5), SliderAriaLabel("退化范围"))
		}, 300, 60)
		defer dtt.Close()
		dtt.Frame()
		dtt.Frame()
		droot := pairRoot(t, dtt, "退化范围", 29)
		info := sliderPairInfo(t, dtt, "退化范围")
		for k := range info {
			spAriaCheckThumb(t, info[k], "退化范围", 10, 10, 5, 10)
			spAriaCheckThumbX(t, info[k], droot, 0, "degenerate")
		}
		if dlow.Get() != 3 || dhigh.Get() != 30 {
			t.Fatalf("degenerate range must keep raw signals: low=%v high=%v", dlow.Get(), dhigh.Get())
		}
	})

	// Reversed range is also treated as degenerate by sliderClamp: both thumbs
	// sit at lo (as before) and Now=lo; Min/Max stay exactly Range(lo,hi).
	t.Run("reversed-range-display-lo", func(t *testing.T) {
		lowRev, highRev := ui.NewSignal(20.0), ui.NewSignal(80.0)
		ttRev := ui.NewTester(func() {
			Apply(Light())
			SliderPair(lowRev, highRev, SliderRange(100, 0), SliderStep(5), SliderAriaLabel("反序范围"))
		}, 300, 60)
		defer ttRev.Close()
		ttRev.Frame()
		ttRev.Frame()
		rootRev := pairRoot(t, ttRev, "反序范围", 29)
		info := sliderPairInfo(t, ttRev, "反序范围")
		for k := range info {
			spAriaCheckThumb(t, info[k], "反序范围", 100, 0, 5, 100)
			spAriaCheckThumbX(t, info[k], rootRev, 0, "reversed")
		}
		if lowRev.Get() != 20 || highRev.Get() != 80 {
			t.Fatalf("reversed range must keep raw signals: low=%v high=%v", lowRev.Get(), highRev.Get())
		}
	})
}

// External program Set updates Now on the next frame, for either signal and
// for both together, without callbacks; Role/Range/Step/Label and Tab order
// (low then high) stay unchanged.
func TestUIUXMobileSliderPairARIANowRealtimeExternalSetAndTabOrder(t *testing.T) {
	changes, after := 0, 0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("实时范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := pairRoot(t, tt, "实时范围", 29)

	steps := []struct {
		name              string
		setLow, setHigh   bool
		lowV, highV       float64
		wantLow, wantHigh float64
	}{
		{name: "set-low", setLow: true, lowV: 30, highV: 80, wantLow: 30, wantHigh: 80},
		{name: "set-high", setLow: false, setHigh: true, lowV: 30, highV: 70, wantLow: 30, wantHigh: 70},
		{name: "set-low-out", setLow: true, lowV: 105, highV: 70, wantLow: 100, wantHigh: 70},
		{name: "set-high-out", setHigh: true, lowV: 105, highV: -5, wantLow: 100, wantHigh: 0},
		{name: "set-both-normal", setLow: true, setHigh: true, lowV: 40, highV: 60, wantLow: 40, wantHigh: 60},
		{name: "set-both-crossed", setLow: true, setHigh: true, lowV: 90, highV: 20, wantLow: 90, wantHigh: 20},
	}
	for _, st := range steps {
		t.Run(st.name, func(t *testing.T) {
			if st.setLow {
				low.Set(st.lowV)
			}
			if st.setHigh {
				high.Set(st.highV)
			}
			tt.Frame()
			info := sliderPairInfo(t, tt, "实时范围")
			wantNow := [2]float64{st.wantLow, st.wantHigh}
			for k := range info {
				spAriaCheckThumb(t, info[k], "实时范围", 0, 100, 5, wantNow[k])
				spAriaCheckThumbX(t, info[k], root, float32(wantNow[k]/100), st.name)
			}
			if low.Get() != st.lowV || high.Get() != st.highV {
				t.Fatalf("raw signals: low=%v high=%v want %v/%v", low.Get(), high.Get(), st.lowV, st.highV)
			}
			if changes != 0 || after != 0 {
				t.Fatalf("external Set must not call callbacks: changes=%d after=%d", changes, after)
			}
			first, ok := tt.AccessByRole(ui.RoleSlider, "实时范围")
			if !ok || first.Now != st.wantLow || first.Min != 0 || first.Max != 100 || first.Step != 5 {
				t.Fatalf("AccessByRole should return the low thumb with its displayed Now: ok=%v %+v", ok, first)
			}
			if n := spAriaPairCountSliders(tt); n != 2 {
				t.Fatalf("exactly two RoleSlider nodes expected, got %d", n)
			}
		})
	}

	// Tab order remains low then high after program Set; focus and range
	// metadata are unchanged.
	low.Set(25)
	high.Set(75)
	tt.Frame()
	if err := tt.Focus("实时范围"); err != nil {
		t.Fatalf("Focus(name) should focus the low thumb: %v", err)
	}
	if f0, f1 := pairFocused(t, tt, "实时范围"); !f0 || f1 {
		t.Fatalf("Focus(name) should reach low first: low=%v high=%v", f0, f1)
	}
	tt.Key(0, ui.KeyTab)
	if f0, f1 := pairFocused(t, tt, "实时范围"); f0 || !f1 {
		t.Fatalf("Tab should reach high second: low=%v high=%v", f0, f1)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if f0, f1 := pairFocused(t, tt, "实时范围"); !f0 || f1 {
		t.Fatalf("Shift+Tab should return to low: low=%v high=%v", f0, f1)
	}
	info := sliderPairInfo(t, tt, "实时范围")
	if info[0].Now != 25 || info[1].Now != 75 {
		t.Fatalf("Tab order check changed Now: %v/%v", info[0].Now, info[1].Now)
	}
}

// With marks, ticks and resident bubbles, an out-of-range program value draws
// exactly like its clamped in-range value (bubble text, thumb, fill, ticks and
// active marks all use the shared displayed value); ARIA Now matches too.
func TestUIUXMobileSliderPairARIANowMarksPopoverPixelParity(t *testing.T) {
	marks := map[float64]string{0: "0", 50: "50", 100: "100"}
	extra := []SliderOption{
		SliderMarks(marks), SliderTicks(true),
		SliderPopover(true), SliderResidentPopover(true),
	}
	mainTT, mainLow, mainHigh, _ := newPairHeadroom(t, 120, 80, 50, extra...)
	refTT, refLow, refHigh, _ := newPairHeadroom(t, 100, 80, 50, extra...)
	mainInfo := sliderPairInfo(t, mainTT, "气泡范围")
	refInfo := sliderPairInfo(t, refTT, "气泡范围")
	for k := range mainInfo {
		want := []float64{100, 80}[k]
		spAriaCheckThumb(t, mainInfo[k], "气泡范围", 0, 100, 5, want)
		if mainInfo[k].Now != refInfo[k].Now {
			t.Fatalf("out-of-range Now=%v should equal clamped reference Now=%v", mainInfo[k].Now, refInfo[k].Now)
		}
	}
	if mainLow.Get() != 120 || mainHigh.Get() != 80 {
		t.Fatalf("out-of-range raw signals must stay: low=%v high=%v", mainLow.Get(), mainHigh.Get())
	}
	if refLow.Get() != 100 || refHigh.Get() != 80 {
		t.Fatalf("reference raw signals changed: low=%v high=%v", refLow.Get(), refHigh.Get())
	}
	if !pixelsEqual(mainTT.Image(), refTT.Image()) {
		t.Fatalf("out-of-range low=120/high=80 should draw pixel-identically to clamped low=100/high=80 with marks/ticks/resident bubbles")
	}

	// Crossed program values: the resident bubbles/thumb positions follow each
	// own displayed value and Now=90/20; ARIA stays inside 0..100.
	mainLow.Set(90)
	mainHigh.Set(20)
	mainTT.Frame()
	mainTT.Frame()
	info := sliderPairInfo(t, mainTT, "气泡范围")
	for k, want := range []float64{90, 20} {
		spAriaCheckThumb(t, info[k], "气泡范围", 0, 100, 5, want)
	}
	if mainLow.Get() != 90 || mainHigh.Get() != 20 {
		t.Fatalf("crossed raw signals must stay: low=%v high=%v", mainLow.Get(), mainHigh.Get())
	}

	// Clamping the low program value while high is already at 100 draws like
	// the in-range pair; both signals keep their raw values.
	mainLow.Set(150)
	mainHigh.Set(100)
	mainTT.Frame()
	mainTT.Frame()
	refLow.Set(100)
	refHigh.Set(100)
	refTT.Frame()
	refTT.Frame()
	info = sliderPairInfo(t, mainTT, "气泡范围")
	for k := range info {
		spAriaCheckThumb(t, info[k], "气泡范围", 0, 100, 5, 100)
	}
	if !pixelsEqual(mainTT.Image(), refTT.Image()) {
		t.Fatalf("out-of-range low=150/high=100 should draw pixel-identically to low=100/high=100")
	}
	if mainLow.Get() != 150 || mainHigh.Get() != 100 {
		t.Fatalf("raw signals changed: low=%v high=%v", mainLow.Get(), mainHigh.Get())
	}
}

// Pointer and keyboard interaction still write the hard-clamped signals and
// Now follows the new displayed value; program Set never rewrites/calls, and
// keyboard writes only the focused thumb without OnAfterChange.
func TestUIUXMobileSliderPairARIANowAfterInteractionAndCallbacks(t *testing.T) {
	changes, after := 0, 0
	low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("交互范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := pairRoot(t, tt, "交互范围", 29)

	// Start with an out-of-range low value: Now=100, raw signal=120.
	low.Set(120)
	tt.Frame()
	tt.Frame()
	info := sliderPairInfo(t, tt, "交互范围")
	if info[0].Now != 100 || info[1].Now != 80 || low.Get() != 120 || high.Get() != 80 {
		t.Fatalf("initial out-of-range state: Now=%v/%v signals=%v/%v", info[0].Now, info[1].Now, low.Get(), high.Get())
	}
	if changes != 0 || after != 0 {
		t.Fatalf("program Set callbacks: changes=%d after=%d", changes, after)
	}

	// Press/drag the low thumb at 100%: it hard-clamps to high=80 and writes
	// low=80, firing OnChange once for the real change and OnAfterChange once on
	// release. Now updates to 80/80.
	tt.PressButton(pairPoint(root, 1.0), 0, 1)
	tt.FingerMove(pairPoint(root, 0.9))
	tt.FingerUp(pairPoint(root, 0.9))
	tt.Frame()
	tt.Frame()
	if low.Get() != 80 || high.Get() != 80 || changes != 1 || after != 1 {
		t.Fatalf("drag out-of-range low should hard-clamp to 80: low=%v high=%v changes=%d after=%d",
			low.Get(), high.Get(), changes, after)
	}
	info = sliderPairInfo(t, tt, "交互范围")
	for k := range info {
		spAriaCheckThumb(t, info[k], "交互范围", 0, 100, 5, 80)
		spAriaCheckThumbX(t, info[k], root, 0.8, "after-drag")
	}

	// Program Set back to 20/80: no callbacks; focus low and step Right -> low
	// becomes 25, high untouched, Now syncs; keyboard does not call OnAfter.
	low.Set(20)
	high.Set(80)
	tt.Frame()
	tt.Frame()
	info = sliderPairInfo(t, tt, "交互范围")
	if info[0].Now != 20 || info[1].Now != 80 || changes != 1 || after != 1 {
		t.Fatalf("program reset: Now=%v/%v changes=%d after=%d", info[0].Now, info[1].Now, changes, after)
	}
	if err := tt.Focus("交互范围"); err != nil {
		t.Fatalf("Focus should reach low thumb: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if low.Get() != 25 || high.Get() != 80 || changes != 2 || after != 1 {
		t.Fatalf("low Right: low=%v high=%v changes=%d after=%d", low.Get(), high.Get(), changes, after)
	}
	info = sliderPairInfo(t, tt, "交互范围")
	if info[0].Now != 25 || info[1].Now != 80 || !info[0].Focused || info[1].Focused {
		t.Fatalf("after low Right: Now=%v/%v focused=%v/%v", info[0].Now, info[1].Now, info[0].Focused, info[1].Focused)
	}

	// Tab to the high thumb; Left decreases high only and Now follows it.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if low.Get() != 25 || high.Get() != 75 || changes != 3 || after != 1 {
		t.Fatalf("high Left: low=%v high=%v changes=%d after=%d", low.Get(), high.Get(), changes, after)
	}
	info = sliderPairInfo(t, tt, "交互范围")
	if info[0].Now != 25 || info[1].Now != 75 || info[0].Focused || !info[1].Focused {
		t.Fatalf("after high Left: Now=%v/%v focused=%v/%v", info[0].Now, info[1].Now, info[0].Focused, info[1].Focused)
	}

	// Crossed program Set 90/20: Now=90/20 while raw stays 90/20; Right on the
	// focused low thumb clamps to high's displayed 20, ending equal (20/20) and
	// firing OnChange once; OnAfterChange is still only the one pointer gesture.
	low.Set(90)
	high.Set(20)
	tt.Frame()
	tt.Frame()
	info = sliderPairInfo(t, tt, "交互范围")
	if info[0].Now != 90 || info[1].Now != 20 || changes != 3 {
		t.Fatalf("crossed program Set: Now=%v/%v changes=%d", info[0].Now, info[1].Now, changes)
	}
	if err := tt.Focus("交互范围"); err != nil {
		t.Fatalf("Focus low after crossed Set: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if low.Get() != 20 || high.Get() != 20 || changes != 4 || after != 1 {
		t.Fatalf("crossed low Right should clamp to 20: low=%v high=%v changes=%d after=%d",
			low.Get(), high.Get(), changes, after)
	}
	info = sliderPairInfo(t, tt, "交互范围")
	for k := range info {
		spAriaCheckThumb(t, info[k], "交互范围", 0, 100, 5, 20)
	}
}

// RTL mirrors the physical axis only: Now and the value/callbacks semantics
// stay numeric, while the minimum sits at the right. Thumb Bounds, hit boxes,
// drawing, fill, ticks, marks and bubble anchors all use the same mirrored
// physical fraction.
func TestUIUXMobileSliderPairRTLGeometryAndInput(t *testing.T) {
	light := Light()

	t.Run("bounds-vs-click-and-drag", func(t *testing.T) {
		changes, after := 0, 0
		low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("RTL范围"),
				SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		root := pairRoot(t, tt, "RTL范围", 29)
		info := sliderPairInfo(t, tt, "RTL范围")
		for k, want := range []float64{20, 80} {
			spAriaCheckThumb(t, info[k], "RTL范围", 0, 100, 5, want)
		}
		// Tree/Tab order stays low then high; low=20 is at the physical right
		// (80% from the left), high=80 at the physical left (20%).
		spAriaCheckThumbX(t, info[0], root, 0.8, "rtl-low-at-right")
		spAriaCheckThumbX(t, info[1], root, 0.2, "rtl-high-at-left")
		y := int(root.Y) + 14
		for _, frac := range []float32{0.8, 0.2} {
			cx := int(pairPoint(root, frac).X) + 8
			if !exactPixel(tt.Image(), cx, y, light.TextLightSolid) {
				t.Fatalf("thumb white face should be painted at physical %.1f: (%d,%d)=%+v",
					frac, cx, y, tt.Image().RGBAAt(cx, y))
			}
		}
		// Right track end maps to lo and chooses the low thumb; low stays at
		// the right end and Now becomes 0, high stays 80 on the left.
		tt.ClickAt(pairPoint(root, 1.0))
		tt.Frame()
		tt.Frame()
		if low.Get() != 0 || high.Get() != 80 {
			t.Fatalf("RTL right-end click: low=%v high=%v want 0/80", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL范围")
		spAriaCheckThumb(t, info[0], "RTL范围", 0, 100, 5, 0)
		spAriaCheckThumb(t, info[1], "RTL范围", 0, 100, 5, 80)
		spAriaCheckThumbX(t, info[0], root, 1.0, "rtl-low-after-right-click")
		spAriaCheckThumbX(t, info[1], root, 0.2, "rtl-high-after-right-click")
		// Left track end maps to hi and chooses the high thumb; high moves to
		// the left end and Now becomes 100.
		tt.ClickAt(pairPoint(root, 0))
		tt.Frame()
		tt.Frame()
		if low.Get() != 0 || high.Get() != 100 {
			t.Fatalf("RTL left-end click: low=%v high=%v want 0/100", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL范围")
		spAriaCheckThumb(t, info[0], "RTL范围", 0, 100, 5, 0)
		spAriaCheckThumb(t, info[1], "RTL范围", 0, 100, 5, 100)
		spAriaCheckThumbX(t, info[0], root, 1.0, "rtl-low-after-left-click")
		spAriaCheckThumbX(t, info[1], root, 0.0, "rtl-high-after-left-click")
		if changes != 2 || after != 2 {
			t.Fatalf("two track clicks: changes=%d after=%d want 2/2", changes, after)
		}
		// Reset (program Set: no callback), press the low thumb at its
		// accessible bounds centre and drag physically left: the value rises and
		// the thumb moves left, proving bounds and hit box agree under RTL.
		low.Set(20)
		high.Set(80)
		tt.Frame()
		tt.Frame()
		if changes != 2 || after != 2 {
			t.Fatalf("program reset must not call back: changes=%d after=%d", changes, after)
		}
		tt.PressButton(pairPoint(root, 0.8), 0, 1)
		tt.FingerMove(pairPoint(root, 0.7))
		tt.Frame()
		if low.Get() != 30 || high.Get() != 80 {
			t.Fatalf("RTL drag low left from 20 at 80%% to 70%% should give 30: low=%v high=%v", low.Get(), high.Get())
		}
		tt.FingerUp(pairPoint(root, 0.7))
		tt.Frame()
		tt.Frame()
		info = sliderPairInfo(t, tt, "RTL范围")
		spAriaCheckThumb(t, info[0], "RTL范围", 0, 100, 5, 30)
		spAriaCheckThumb(t, info[1], "RTL范围", 0, 100, 5, 80)
		spAriaCheckThumbX(t, info[0], root, 0.7, "rtl-low-dragged-left")
		if changes != 3 || after != 3 {
			t.Fatalf("drag adds one change/after: changes=%d after=%d want 3/3", changes, after)
		}
	})

	t.Run("fill-ticks-and-marks-mirror", func(t *testing.T) {
		low, high := ui.NewSignal(20.0), ui.NewSignal(60.0)
		marks := map[float64]string{20: "20", 60: "60"}
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(low, high, SliderRange(0, 100), SliderStep(10), SliderTicks(true),
				SliderMarks(marks), SliderAriaLabel("RTL标注"))
		}, 300, 90)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		root := pairRoot(t, tt, "RTL标注", 50)
		info := sliderPairInfo(t, tt, "RTL标注")
		spAriaCheckThumb(t, info[0], "RTL标注", 0, 100, 10, 20)
		spAriaCheckThumb(t, info[1], "RTL标注", 0, 100, 10, 60)
		spAriaCheckThumbX(t, info[0], root, 0.8, "rtl-marks-low-at-right")
		spAriaCheckThumbX(t, info[1], root, 0.4, "rtl-marks-high-at-left")
		y := int(root.Y) + 14
		if !exactPixel(tt.Image(), int(pairPoint(root, 0.6).X), y, light.Primary) {
			t.Fatalf("RTL fill should cover physical 40%%..80%%: (%.0f,%d)=%+v",
				pairPoint(root, 0.6).X, y, tt.Image().RGBAAt(int(pairPoint(root, 0.6).X), y))
		}
		for _, frac := range []float32{0.1, 0.95} {
			if !exactPixel(tt.Image(), int(pairPoint(root, frac).X), y, light.FillContent) {
				t.Fatalf("RTL fill must not cover physical %.2f: %+v", frac,
					tt.Image().RGBAAt(int(pairPoint(root, frac).X), y))
			}
		}
		// Ticks come from marks keys: 20 at 80% and 60 at 40% (both active);
		// their LTR positions 20%/60% have no tick at all.
		tickColor := func(frac float32, c s.Color) int {
			cx := pairPoint(root, frac).X
			return countExact(tt.Image(), ui.Rect{X: cx - 4, Y: root.Y + 12, W: 8, H: 1}, c)
		}
		for _, frac := range []float32{0.8, 0.4} {
			if tickColor(frac, light.Primary) == 0 {
				t.Fatalf("RTL active tick should be at mark's mirrored physical %.2f", frac)
			}
		}
		for _, frac := range []float32{0.2, 0.6} {
			if tickColor(frac, light.Primary) != 0 || tickColor(frac, light.FillContent) != 0 {
				t.Fatalf("RTL should draw no tick at LTR physical %.2f", frac)
			}
		}
		// Mark labels mirror too: "20" near 80%, "60" near 40%; no label at
		// the old LTR positions 20%/60%.
		for _, tc := range []struct {
			frac    float32
			wantInk bool
		}{{0.8, true}, {0.4, true}, {0.2, false}, {0.6, false}} {
			ink := markBoxAt(tt.Image(), root, pairPoint(root, tc.frac).X, 18).n
			if tc.wantInk && ink == 0 {
				t.Fatalf("RTL mark label should be at physical %.2f", tc.frac)
			}
			if !tc.wantInk && ink != 0 {
				t.Fatalf("RTL mark label should not be at LTR physical %.2f (ink=%d)", tc.frac, ink)
			}
		}
	})

	t.Run("keyboard-and-home-end-mirror", func(t *testing.T) {
		changes, after := 0, 0
		low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("RTL键盘"),
				SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		root := pairRoot(t, tt, "RTL键盘", 29)
		if err := tt.Focus("RTL键盘"); err != nil {
			t.Fatalf("Focus should reach low thumb: %v", err)
		}
		// Physical Right decreases the value and moves the thumb right.
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		if low.Get() != 15 || high.Get() != 80 {
			t.Fatalf("RTL physical Right should decrease low to 15: low=%v high=%v", low.Get(), high.Get())
		}
		info := sliderPairInfo(t, tt, "RTL键盘")
		spAriaCheckThumb(t, info[0], "RTL键盘", 0, 100, 5, 15)
		spAriaCheckThumbX(t, info[0], root, 0.85, "rtl-right-moves-right")
		spAriaCheckThumbX(t, info[1], root, 0.2, "rtl-right-high-stays")
		// Physical Left increases it back and moves the thumb left.
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		if low.Get() != 20 || high.Get() != 80 {
			t.Fatalf("RTL physical Left should restore low to 20: low=%v high=%v", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL键盘")
		spAriaCheckThumbX(t, info[0], root, 0.8, "rtl-left-moves-left")
		// Home puts the low thumb at lo=0, the physical right end.
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if low.Get() != 0 || high.Get() != 80 {
			t.Fatalf("RTL Home on low should set lo=0: low=%v high=%v", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL键盘")
		spAriaCheckThumb(t, info[0], "RTL键盘", 0, 100, 5, 0)
		spAriaCheckThumbX(t, info[0], root, 1.0, "rtl-home-lo-at-right")
		// End puts low at its allowed upper bound (high=80), physical 20%.
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if low.Get() != 80 || high.Get() != 80 {
			t.Fatalf("RTL End on low should clamp to high=80: low=%v high=%v", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL键盘")
		for k := range info {
			spAriaCheckThumb(t, info[k], "RTL键盘", 0, 100, 5, 80)
			spAriaCheckThumbX(t, info[k], root, 0.2, "rtl-end-both-at-left-value")
		}

		// Reset, Tab to the high thumb: Home clamps to low=20 (physical right
		// 80%) and End reaches hi=100 (physical left 0%).
		low.Set(20)
		high.Set(80)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("RTL键盘"); err != nil {
			t.Fatalf("Focus low: %v", err)
		}
		tt.Key(0, ui.KeyTab)
		if f0, f1 := pairFocused(t, tt, "RTL键盘"); f0 || !f1 {
			t.Fatalf("Tab should reach high: low=%v high=%v", f0, f1)
		}
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if low.Get() != 20 || high.Get() != 20 {
			t.Fatalf("RTL Home on high should clamp to low=20: low=%v high=%v", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL键盘")
		for k := range info {
			spAriaCheckThumb(t, info[k], "RTL键盘", 0, 100, 5, 20)
			spAriaCheckThumbX(t, info[k], root, 0.8, "rtl-high-home-at-right-value")
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if low.Get() != 20 || high.Get() != 100 {
			t.Fatalf("RTL End on high should reach hi=100: low=%v high=%v", low.Get(), high.Get())
		}
		info = sliderPairInfo(t, tt, "RTL键盘")
		spAriaCheckThumb(t, info[0], "RTL键盘", 0, 100, 5, 20)
		spAriaCheckThumb(t, info[1], "RTL键盘", 0, 100, 5, 100)
		spAriaCheckThumbX(t, info[0], root, 0.8, "rtl-end-low-at-right-value")
		spAriaCheckThumbX(t, info[1], root, 0.0, "rtl-end-hi-at-left")
		if changes != 6 || after != 0 {
			t.Fatalf("RTL keyboard: changes=%d after=%d want 6/0", changes, after)
		}
	})

	t.Run("coincident-drag-direction-mirrors", func(t *testing.T) {
		changes, after := 0, 0
		low, high := ui.NewSignal(50.0), ui.NewSignal(50.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("RTL重合"),
				SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		root := pairRoot(t, tt, "RTL重合", 29)
		// Physical right in RTL lowers the value, so it drags the low thumb
		// (LTR's physical right drags the high thumb).
		tt.PressButton(pairPoint(root, 0.5), 0, 1)
		tt.FingerMove(pairPoint(root, 0.6))
		tt.Frame()
		if low.Get() != 40 || high.Get() != 50 {
			t.Fatalf("RTL coincident drag right should move low to 40: low=%v high=%v", low.Get(), high.Get())
		}
		tt.FingerUp(pairPoint(root, 0.6))
		tt.Frame()
		tt.Frame()
		info := sliderPairInfo(t, tt, "RTL重合")
		spAriaCheckThumb(t, info[0], "RTL重合", 0, 100, 5, 40)
		spAriaCheckThumb(t, info[1], "RTL重合", 0, 100, 5, 50)
		spAriaCheckThumbX(t, info[0], root, 0.6, "rtl-coincident-low")
		spAriaCheckThumbX(t, info[1], root, 0.5, "rtl-coincident-high-stays")
		// Reset and drag physical left: in RTL it raises the value and drags
		// the high thumb.
		low.Set(50)
		high.Set(50)
		tt.Frame()
		tt.Frame()
		tt.PressButton(pairPoint(root, 0.5), 0, 1)
		tt.FingerMove(pairPoint(root, 0.4))
		tt.Frame()
		if low.Get() != 50 || high.Get() != 60 {
			t.Fatalf("RTL coincident drag left should move high to 60: low=%v high=%v", low.Get(), high.Get())
		}
		tt.FingerUp(pairPoint(root, 0.4))
		tt.Frame()
		tt.Frame()
		info = sliderPairInfo(t, tt, "RTL重合")
		spAriaCheckThumb(t, info[0], "RTL重合", 0, 100, 5, 50)
		spAriaCheckThumb(t, info[1], "RTL重合", 0, 100, 5, 60)
		spAriaCheckThumbX(t, info[0], root, 0.5, "rtl-coincident-low-stays")
		spAriaCheckThumbX(t, info[1], root, 0.4, "rtl-coincident-high")
		if changes != 2 || after != 2 {
			t.Fatalf("RTL coincident drags: changes=%d after=%d want 2/2", changes, after)
		}
	})

	t.Run("bubble-anchor-mirrors", func(t *testing.T) {
		mainTT, _, _, root := newPairHeadroom(t, 20, 80, 29, SliderPopover(true))
		refTT, _, _, _ := newPairHeadroom(t, 20, 80, 29)
		for _, tt := range []*ui.Tester{mainTT, refTT} {
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()
		}
		p := pairPoint(root, 0.8)
		mainTT.PressButton(p, 0, 1)
		refTT.PressButton(p, 0, 1)
		mainTT.Frame()
		refTT.Frame()
		assertBubbleDiff(t, mainTT.Image(), refTT.Image(), root, "20", 0.8, "rtl-pair-bubble")
		mainTT.FingerUp(p)
		refTT.FingerUp(p)
	})
}

// Single Slider with marks used to expose Range(lo,hi,value) raw, so a program
// Set outside [lo,hi] left aria-valuenow out of range while the thumb was drawn
// at the end. Now follows the same clamp as the drawing/popover; in-range values
// and the old default pixels are unchanged.
func TestUIUXMobileSliderMarksARIANowClampedOutOfRangeAndDefaultHashes(t *testing.T) {
	// Old single Slider whole-image hashes (same four scenarios as
	// uiux_slider_range_test.go): the default marks path must stay byte-identical.
	t.Run("default-hashes", func(t *testing.T) {
		check := func(t *testing.T, want string, tt *ui.Tester) {
			t.Helper()
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			if got := shaSliderImage(tt); got != want {
				t.Fatalf("default whole-image hash=%s want=%s", got, want)
			}
		}
		t.Run("plain-ticks", func(t *testing.T) {
			sig := ui.NewSignal(10.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(0, 20), SliderStep(5), SliderTicks(true), SliderAriaLabel("A"))
			}, 300, 60)
			check(t, "9d70459f576893653babce4c44384a48430cb1ee7069dc053f3cd1524f3bb3ec", tt)
		})
		t.Run("marks", func(t *testing.T) {
			sig := ui.NewSignal(25.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(0, 100), SliderStep(10), SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("B"))
			}, 300, 90)
			check(t, "144adfd24ee6ca0da246fe6060ba660268834af8e22f8776be5e65a8ded0cbfc", tt)
		})
		t.Run("marks-ticks-fill", func(t *testing.T) {
			sig := ui.NewSignal(25.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(0, 100), SliderStep(10), SliderTicks(true), SliderFillColor(s.RGB(255, 0, 0)),
					SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("C"))
			}, 300, 90)
			check(t, "2266344b32c8c982514b3307aed5682d660c453dcb19f2aaffd7d6fbad0509c6", tt)
		})
		t.Run("marks-resident", func(t *testing.T) {
			sig := ui.NewSignal(10.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Box().Style(s.Height(100), s.Width(300), s.Background(Light().Background))
				Slider(sig, SliderRange(0, 20), SliderStep(5), SliderMarks(map[float64]string{0: "0", 10: "10", 20: "20"}),
					SliderPopover(true), SliderResidentPopover(true), SliderAriaLabel("D"))
			}, 300, 220)
			check(t, "4b08e9a20525897c0a5d46ee9698b6074f63dd7adbb99e94c429d507e62c8343", tt)
		})
	})

	t.Run("program-set-out-of-range", func(t *testing.T) {
		changes, after := 0, 0
		sig := ui.NewSignal(42.0)
		opts := []SliderOption{
			SliderRange(0, 100), SliderStep(10), SliderTicks(true),
			SliderMarks(map[float64]string{0: "0", 25: "25", 50: "50", 75: "75", 100: "100"}),
			SliderPopover(true), SliderResidentPopover(true),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }),
		}
		tt, r := newHeadroomSlider(t, sig, opts...)
		refSig := ui.NewSignal(42.0)
		refTT, _ := newHeadroomSlider(t, refSig, opts...)
		if r.W != 300 || r.H != 50 {
			t.Fatalf("marks slider rect should be 300x50: %+v", r)
		}

		cases := []struct {
			name      string
			raw, want float64
		}{
			{name: "in-range-unchanged", raw: 42, want: 42},
			{name: "below-lo", raw: -20, want: 0},
			{name: "above-hi", raw: 150, want: 100},
			{name: "boundary-lo", raw: 0, want: 0},
			{name: "boundary-hi", raw: 100, want: 100},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				sig.Set(tc.raw)
				refSig.Set(tc.want)
				tt.Frame()
				tt.Frame()
				refTT.Frame()
				refTT.Frame()
				if sig.Get() != tc.raw {
					t.Fatalf("program Set must not rewrite signal: got %v want raw %v", sig.Get(), tc.raw)
				}
				if changes != 0 || after != 0 {
					t.Fatalf("program Set must not call callbacks: changes=%d after=%d", changes, after)
				}
				info, ok := tt.AccessByRole(ui.RoleSlider, "气泡滑块")
				if !ok {
					t.Fatal("single marks slider should expose RoleSlider with its label")
				}
				spAriaCheckThumb(t, info, "气泡滑块", 0, 100, 10, tc.want)
				if info.Now < 0 || info.Now > 100 {
					t.Fatalf("Now=%v outside 0..100", info.Now)
				}
				if refInfo, ok := refTT.AccessByRole(ui.RoleSlider, "气泡滑块"); !ok || refInfo.Now != tc.want {
					t.Fatalf("clamped reference Now: ok=%v %+v", ok, refInfo)
				}
				// Thumb, fill, ticks, active marks and the resident bubble all
				// draw like the clamped in-range value.
				if !pixelsEqual(tt.Image(), refTT.Image()) {
					t.Fatalf("raw=%v should draw pixel-identically to clamped=%v (marks/ticks/resident bubble)", tc.raw, tc.want)
				}
			})
		}

		// Interaction after an out-of-range program value still hard-writes
		// in-range values and Now follows; program Set itself never called back.
		sig.Set(150)
		tt.Frame()
		tt.Frame()
		tt.PressButton(pairPoint(r, 0.8), 0, 1)
		tt.FingerMove(pairPoint(r, 0.9))
		tt.FingerUp(pairPoint(r, 0.9))
		tt.Frame()
		tt.Frame()
		if sig.Get() != 75 && sig.Get() != 100 {
			t.Fatalf("pointer on marks slider should snap within marks: got %v", sig.Get())
		}
		info, ok := tt.AccessByRole(ui.RoleSlider, "气泡滑块")
		if !ok || info.Now != sig.Get() || info.Now < 0 || info.Now > 100 {
			t.Fatalf("after interaction Now should equal written value: ok=%v info=%+v sig=%v", ok, info, sig.Get())
		}
		if changes == 0 {
			t.Fatal("pointer interaction should call OnChange at least once")
		}
	})

	// RTL mirrors only the physical geometry of the marks path: value and ARIA
	// semantics stay numeric while lo sits at the right; fill, ticks, marks,
	// thumb, bubble anchor and pointer/keyboard motion all use the mirror.
	t.Run("rtl-geometry-and-input", func(t *testing.T) {
		light := Light()
		sig := ui.NewSignal(20.0)
		marks := map[float64]string{0: "0", 20: "20", 60: "60", 100: "100"}
		mainTT, r := newHeadroomSlider(t, sig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(marks), SliderTicks(true), SliderPopover(true), SliderResidentPopover(true))
		refSig := ui.NewSignal(20.0)
		refTT, _ := newHeadroomSlider(t, refSig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(marks), SliderTicks(true))
		for _, tt := range []*ui.Tester{mainTT, refTT} {
			tt.SetDirection(ui.RightToLeft)
			tt.Frame()
			tt.Frame()
		}
		info, ok := mainTT.AccessByRole(ui.RoleSlider, "气泡滑块")
		if !ok {
			t.Fatal("RTL single marks slider should expose RoleSlider")
		}
		spAriaCheckThumb(t, info, "气泡滑块", 0, 100, 10, 20)
		// The resident bubble at value 20 is anchored at physical 80% (right).
		assertBubbleDiff(t, mainTT.Image(), refTT.Image(), r, "20", 0.8, "rtl-single-bubble")

		y := int(r.Y) + 14
		// Thumb white face at physical 80%; the old LTR 20% has no white circle.
		thumbPoint := int(pairPoint(r, 0.8).X) + 8
		if !exactPixel(refTT.Image(), thumbPoint, y, light.TextLightSolid) {
			t.Fatalf("RTL thumb should be painted at physical 80%%: (%d,%d)=%+v",
				thumbPoint, y, refTT.Image().RGBAAt(thumbPoint, y))
		}
		if exactPixel(refTT.Image(), int(pairPoint(r, 0.2).X)+8, y, light.TextLightSolid) {
			t.Fatalf("RTL thumb should not be painted at the old LTR 20%% position")
		}
		// Fill at value 20 spans physical 80%..100%.
		if !exactPixel(refTT.Image(), int(pairPoint(r, 0.95).X), y, light.Primary) {
			t.Fatalf("RTL fill should cover physical 95%%: %+v",
				refTT.Image().RGBAAt(int(pairPoint(r, 0.95).X), y))
		}
		for _, frac := range []float32{0.1, 0.5} {
			if !exactPixel(refTT.Image(), int(pairPoint(r, frac).X), y, light.FillContent) {
				t.Fatalf("RTL fill must not cover physical %.2f: %+v", frac,
					refTT.Image().RGBAAt(int(pairPoint(r, frac).X), y))
			}
		}
		// Ticks/marks keys mirror: 0->100% (active), 20->80% (active),
		// 60->40% (inactive), 100->0% (inactive). The LTR 20%/60% positions have
		// no ticks.
		tickColor := func(frac float32, c s.Color) int {
			cx := pairPoint(r, frac).X
			return countExact(refTT.Image(), ui.Rect{X: cx - 4, Y: r.Y + 12, W: 8, H: 1}, c)
		}
		if tickColor(1.0, light.Primary) == 0 || tickColor(0.8, light.Primary) == 0 {
			t.Fatal("RTL active mark ticks 0 and 20 should be at physical 100% and 80%")
		}
		if tickColor(0.4, light.FillContent) == 0 || tickColor(0.0, light.FillContent) == 0 {
			t.Fatal("RTL inactive mark ticks 60 and 100 should be at physical 40% and 0%")
		}
		if tickColor(0.0, light.Primary) != 0 || tickColor(0.2, light.Primary) != 0 ||
			tickColor(0.2, light.FillContent) != 0 || tickColor(0.6, light.FillContent) != 0 {
			t.Fatal("RTL must not paint ticks at the old LTR mark positions")
		}
		for _, tc := range []struct {
			frac    float32
			wantInk bool
		}{{0.8, true}, {0.4, true}, {0.2, false}, {0.6, false}} {
			ink := markBoxAt(refTT.Image(), r, pairPoint(r, tc.frac).X, 18).n
			if tc.wantInk && ink == 0 {
				t.Fatalf("RTL mark label should be at physical %.2f", tc.frac)
			}
			if !tc.wantInk && ink != 0 {
				t.Fatalf("RTL mark label should not be at LTR physical %.2f (ink=%d)", tc.frac, ink)
			}
		}

		// Right end click maps to lo=0 and moves the thumb to the right end;
		// left end click maps to hi=100 and moves it to the left end.
		mainTT.ClickAt(pairPoint(r, 1.0))
		mainTT.Frame()
		mainTT.Frame()
		if sig.Get() != 0 {
			t.Fatalf("RTL single right-end click should set lo=0: got %v", sig.Get())
		}
		info, ok = mainTT.AccessByRole(ui.RoleSlider, "气泡滑块")
		if !ok || info.Now != 0 {
			t.Fatalf("RTL single Now after right-end click: ok=%v info=%+v", ok, info)
		}
		if !exactPixel(mainTT.Image(), 278, y, light.TextLightSolid) {
			t.Fatal("RTL value 0 thumb should be painted at the right end")
		}
		if exactPixel(mainTT.Image(), 22, y, light.TextLightSolid) {
			t.Fatal("RTL value 0 thumb should not be at the left end")
		}
		mainTT.ClickAt(pairPoint(r, 0))
		mainTT.Frame()
		mainTT.Frame()
		if sig.Get() != 100 {
			t.Fatalf("RTL single left-end click should set hi=100: got %v", sig.Get())
		}
		info, ok = mainTT.AccessByRole(ui.RoleSlider, "气泡滑块")
		if !ok || info.Now != 100 {
			t.Fatalf("RTL single Now after left-end click: ok=%v info=%+v", ok, info)
		}
		if !exactPixel(mainTT.Image(), 22, y, light.TextLightSolid) {
			t.Fatal("RTL value 100 thumb should be painted at the left end")
		}
		if exactPixel(mainTT.Image(), 278, y, light.TextLightSolid) {
			t.Fatal("RTL value 100 thumb should not be at the right end")
		}

		// Keyboard RTL: physical Right decreases (100 -> 60) and moves the thumb
		// right to physical 40%; physical Left increases back (60 -> 100);
		// Home -> 0 (right), End -> 100 (left).
		if err := mainTT.Focus("气泡滑块"); err != nil {
			t.Fatalf("Focus single marks slider: %v", err)
		}
		mainTT.Key(0, ui.KeyRight)
		mainTT.Frame()
		if sig.Get() != 60 {
			t.Fatalf("RTL single physical Right should decrease to 60: got %v", sig.Get())
		}
		if info, ok = mainTT.AccessByRole(ui.RoleSlider, "气泡滑块"); !ok || info.Now != 60 {
			t.Fatalf("RTL single Now after Right: ok=%v info=%+v", ok, info)
		}
		if !exactPixel(mainTT.Image(), 114, y, light.TextLightSolid) {
			t.Fatal("RTL single value 60 thumb should be at physical 40%")
		}
		mainTT.Key(0, ui.KeyLeft)
		mainTT.Frame()
		if sig.Get() != 100 {
			t.Fatalf("RTL single physical Left should increase back to 100: got %v", sig.Get())
		}
		mainTT.Key(0, ui.KeyHome)
		mainTT.Frame()
		if sig.Get() != 0 {
			t.Fatalf("RTL single Home should set 0: got %v", sig.Get())
		}
		if !exactPixel(mainTT.Image(), 278, y, light.TextLightSolid) {
			t.Fatal("RTL single Home value 0 thumb should be at the right end")
		}
		mainTT.Key(0, ui.KeyEnd)
		mainTT.Frame()
		if sig.Get() != 100 {
			t.Fatalf("RTL single End should set 100: got %v", sig.Get())
		}
		if !exactPixel(mainTT.Image(), 22, y, light.TextLightSolid) {
			t.Fatal("RTL single End value 100 thumb should be at the left end")
		}
		if sig.Get() != 100 {
			t.Fatalf("RTL single keyboard final signal: got %v", sig.Get())
		}
	})
}

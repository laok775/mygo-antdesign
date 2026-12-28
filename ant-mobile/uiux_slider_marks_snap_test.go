package antmobile

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileSliderMarksSnapPointerAndCallbacks covers non-step-aligned
// marks: clicking 35% grabs nearest mark 25 (not step 10), dragging to the
// midpoint tie picks the larger mark 75 (upstream nearest uses strict <),
// OnChange fires only when the value actually changes, and OnAfterChange fires
// once per release even when the mark did not change. Fill and active mark
// colors follow the new value.
func TestUIUXMobileSliderMarksSnapPointerAndCallbacks(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	sig := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25", 75: "75"}),
			SliderAriaLabel("吸附滑块"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("吸附滑块")
	if !ok || r.H != 50 {
		t.Fatalf("marks 滑块应为 300×50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	trackY := r.Y + 5 + 8
	point := func(frac float32) ui.Point {
		return ui.Point{X: x0 + w*frac, Y: r.Y + 18}
	}
	markColor := func(frac float32, label string, want s.Color) {
		t.Helper()
		half := markLabelWidth(t, label, w)/2 + 4
		b := markBoxAt(tt.Image(), r, x0+w*frac, half)
		if b.n == 0 {
			t.Fatalf("value=%v: mark %q 未绘制", sig.Get(), label)
		}
		region := ui.Rect{X: float32(b.x0), Y: r.Y + 36, W: float32(b.x1 - b.x0 + 1), H: 14}
		if countExact(tt.Image(), region, want) == 0 {
			t.Fatalf("value=%v: mark %q 应为 %+v", sig.Get(), label, want)
		}
	}

	// Press at 35%: step 10 would give 30/40, nearest mark is 25.
	tt.PressButton(point(0.35), 0, 1)
	if sig.Get() != 25 || changes != 1 || after != 0 {
		t.Fatalf("按下 35%% 应吸附到 nearest mark 25、尚未释放: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerUp(point(0.35))
	if sig.Get() != 25 || changes != 1 || after != 1 {
		t.Fatalf("点击 35%% 释放后应恰一次 after: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.Frame()
	if !exactPixel(tt.Image(), int(x0+w*0.15), int(trackY+1), light.Primary) ||
		!exactPixel(tt.Image(), int(x0+w*0.50), int(trackY+1), light.FillContent) {
		t.Fatalf("值 25 的填充应到 25%% 为止（15%% Primary、50%% FillContent）: r=%+v x0=%v w=%v trackY=%v p15=%+v p50=%+v",
			r, x0, w, trackY, tt.Image().RGBAAt(int(x0+w*0.15), int(trackY+1)),
			tt.Image().RGBAAt(int(x0+w*0.5), int(trackY+1)))
	}
	markColor(0.25, "25", light.Primary)
	markColor(0.75, "75", light.Text)

	// Drag from 25 to 50%: equidistant 25/75, upstream nearest picks the
	// larger 75.
	tt.PressButton(point(0.35), 0, 1)
	if sig.Get() != 25 || changes != 1 || after != 1 {
		t.Fatalf("再次按下当前 mark 25 不应触发 OnChange: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerMove(point(0.50))
	if sig.Get() != 75 || changes != 2 || after != 1 {
		t.Fatalf("拖到 50%% 等距点应吸附到较大 mark 75: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.Frame()
	if !exactPixel(tt.Image(), int(x0+w*0.50), int(trackY+1), light.Primary) {
		t.Fatal("值 75 的填充应覆盖 50% 位置")
	}
	markColor(0.25, "25", light.Primary)
	markColor(0.75, "75", light.Primary)

	// Still inside 75: no extra OnChange.
	tt.FingerMove(point(0.60))
	if sig.Get() != 75 || changes != 2 || after != 1 {
		t.Fatalf("拖到 60%% 仍为 mark 75，不应重复回调 OnChange: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	// Release calls OnAfterChange exactly once.
	tt.FingerUp(point(0.60))
	if sig.Get() != 75 || changes != 2 || after != 2 {
		t.Fatalf("释放后应恰一次 OnAfterChange: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}

	// A second click at 35% goes back to 25.
	tt.PressButton(point(0.35), 0, 1)
	if sig.Get() != 25 || changes != 3 || after != 2 {
		t.Fatalf("再次按下 35%% 应回到 25: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerUp(point(0.35))
	if after != 3 {
		t.Fatalf("第三次释放 after=%d want=3", after)
	}
	// Pressing inside the current mark (35% -> 25) does not change the value
	// or fire OnChange, but releasing still fires OnAfterChange once.
	tt.PressButton(point(0.35), 0, 1)
	if sig.Get() != 25 || changes != 3 || after != 3 {
		t.Fatalf("按在当前 mark 不应触发 OnChange: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerUp(point(0.35))
	if after != 4 || changes != 3 {
		t.Fatalf("未改值的释放仍应恰一次 after 且不改 changes: after=%d changes=%d", after, changes)
	}
	// Touch drag also snaps between marks and fires OnAfterChange once on up.
	tt.FingerDown(point(0.90))
	if sig.Get() != 75 || changes != 4 || after != 4 {
		t.Fatalf("触摸按下 90%% 应吸附到 mark 75: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerMove(point(0.10))
	if sig.Get() != 25 || changes != 5 || after != 4 {
		t.Fatalf("触摸拖到 10%% 应吸附到 mark 25: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.FingerUp(point(0.10))
	if sig.Get() != 25 || changes != 5 || after != 5 {
		t.Fatalf("触摸释放应恰一次 after: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.Frame()
	markColor(0.25, "25", light.Primary)
	markColor(0.75, "75", light.Text)
	info, ok := tt.AccessByRole(ui.RoleSlider, "吸附滑块")
	if !ok || info.Now != 25 || info.Min != 0 || info.Max != 100 || info.Step != 10 || !info.Focusable {
		t.Fatalf("marks 交互后读屏语义应保留并跟随 Now: ok=%v info=%+v", ok, info)
	}
}

// TestUIUXMobileSliderMarksKeyboardAndProgramValue covers the local keyboard
// extension when marks are valid: arrows move between mark keys (after first
// snapping a non-mark current value to the nearest mark, ties to the larger),
// Home/End go to the first/last mark, Step is ignored for the written value,
// and program Set preserves non-mark values without firing callbacks.
func TestUIUXMobileSliderMarksKeyboardAndProgramValue(t *testing.T) {
	light := Light()
	sig := ui.NewSignal(42.0)
	var changed []float64
	after := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25", 75: "75"}),
			SliderAriaLabel("键盘吸附"),
			SliderOnChange(func() { changed = append(changed, sig.Peek()) }),
			SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("键盘吸附")
	if !ok || r.H != 50 {
		t.Fatalf("marks 滑块应为 300×50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	trackY := r.Y + 5 + 8

	// Program Set to 42 (not a mark) is preserved and does not fire callbacks.
	if sig.Get() != 42 || len(changed) != 0 || after != 0 {
		t.Fatalf("程序 Set 不应被吸附或回调: v=%v changed=%v after=%d", sig.Get(), changed, after)
	}
	info, ok := tt.AccessByRole(ui.RoleSlider, "键盘吸附")
	if !ok || info.Now != 42 || info.Step != 10 || info.Min != 0 || info.Max != 100 || !info.Focusable {
		t.Fatalf("程序 Set 非 mark 值后 Now/Step/Range 应保留: ok=%v info=%+v", ok, info)
	}
	if !exactPixel(tt.Image(), int(x0+w*0.42), int(trackY+1), light.Primary) ||
		!exactPixel(tt.Image(), int(x0+w*0.50), int(trackY+1), light.FillContent) {
		t.Fatal("程序 Set 42 应按 42% 绘制填充（不被吸附到 mark）")
	}
	if err := tt.Focus("键盘吸附"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}

	// 42 is nearest to 25: the first Right snaps to 25 (no extra step yet),
	// the next Right moves to the adjacent mark 75.
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 25 || len(changed) != 1 {
		t.Fatalf("非 mark 值 42 首次 Right 应先吸附到 nearest mark 25: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 75 || len(changed) != 2 {
		t.Fatalf("再次 Right 应移到相邻 mark 75: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 75 || len(changed) != 2 {
		t.Fatalf("末 mark 75 再 Right 应停住且不回调: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 25 || len(changed) != 3 {
		t.Fatalf("Left 应移到前一个 mark 25: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyUp)
	if sig.Get() != 75 || len(changed) != 4 {
		t.Fatalf("Up 应移到下一个 mark 75: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyDown)
	if sig.Get() != 25 || len(changed) != 5 {
		t.Fatalf("Down 应移到前一个 mark 25: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 25 || len(changed) != 5 {
		t.Fatalf("已到首个 mark 时 Home/Left 应停住且不回调: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyEnd)
	if sig.Get() != 75 || len(changed) != 6 {
		t.Fatalf("End 应到末个 mark 75: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 75 || len(changed) != 6 {
		t.Fatalf("End 后再 Right 应停住: v=%v changed=%v", sig.Get(), changed)
	}

	// Non-mark tie at 50: nearest is 75 (larger on tie); Left from 75 moves to 25.
	sig.Set(50)
	tt.Frame()
	if sig.Get() != 50 || len(changed) != 6 {
		t.Fatalf("程序 Set 50 应保留 50 且不回调: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 75 || len(changed) != 7 {
		t.Fatalf("等距 50 首次 Left 应吸附到较大 mark 75: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 25 || len(changed) != 8 {
		t.Fatalf("从 75 Left 应到 25: v=%v changed=%v", sig.Get(), changed)
	}

	// Home/End from a non-mark value go straight to the first/last mark.
	sig.Set(42)
	tt.Frame()
	if len(changed) != 8 {
		t.Fatalf("程序 Set 42 不应回调: changed=%v", changed)
	}
	tt.Key(0, ui.KeyHome)
	if sig.Get() != 25 || len(changed) != 9 {
		t.Fatalf("非 mark 42 的 Home 应到首个 mark 25: v=%v changed=%v", sig.Get(), changed)
	}
	sig.Set(42)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	if sig.Get() != 75 || len(changed) != 10 {
		t.Fatalf("非 mark 42 的 End 应到末个 mark 75: v=%v changed=%v", sig.Get(), changed)
	}
	sig.Set(42)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	if sig.Get() != 25 || len(changed) != 11 {
		t.Fatalf("非 mark 42 的 Up 应吸附到 nearest mark 25: v=%v changed=%v", sig.Get(), changed)
	}
	tt.Key(0, ui.KeyDown)
	if sig.Get() != 25 || len(changed) != 11 {
		t.Fatalf("首个 mark 25 的 Down 应停住: v=%v changed=%v", sig.Get(), changed)
	}

	wantChanges := []float64{25, 75, 25, 75, 25, 75, 75, 25, 25, 75, 25}
	if len(changed) != len(wantChanges) {
		t.Fatalf("OnChange 次数=%d want=%d（%v）", len(changed), len(wantChanges), changed)
	}
	for i, want := range wantChanges {
		if changed[i] != want {
			t.Fatalf("OnChange[%d]=%v want=%v（全部=%v）", i, changed[i], want, changed)
		}
	}
	for _, v := range changed {
		if v != 25 && v != 75 {
			t.Fatalf("marks 模式下写回值必须是合法 mark（25/75）而不是 step 倍数: %v", v)
		}
	}
	if after != 0 {
		t.Fatalf("键盘与程序 Set 不应触发 OnAfterChange: after=%d", after)
	}

	// Program Set again to a non-mark value stays there; UI/a11y show it raw.
	sig.Set(42)
	tt.Frame()
	if sig.Get() != 42 || len(changed) != 11 {
		t.Fatalf("程序 Set 42 应保持且不回调: v=%v changed=%d", sig.Get(), len(changed))
	}
	tt.Frame()
	info, ok = tt.AccessByRole(ui.RoleSlider, "键盘吸附")
	if !ok || info.Now != 42 || info.Step != 10 {
		t.Fatalf("程序 Set 非 mark 值后 a11y Now 应为 42、Step 10: ok=%v info=%+v", ok, info)
	}
	if !exactPixel(tt.Image(), int(x0+w*0.42), int(trackY+1), light.Primary) ||
		!exactPixel(tt.Image(), int(x0+w*0.50), int(trackY+1), light.FillContent) {
		t.Fatal("程序 Set 42 后填充应仍在 42%")
	}
}

// TestUIUXMobileSliderMarksSingleInvalidAndFallback covers a single valid mark
// (all pointer/keyboard positions resolve to it; no implicit endpoints),
// out-of-range keys being excluded from candidates, and all-invalid maps
// falling back to the old step/ticks behavior and 29px height.
func TestUIUXMobileSliderMarksSingleInvalidAndFallback(t *testing.T) {
	// --- one valid mark ---
	sig := ui.NewSignal(42.0)
	changes, after := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25"}),
			SliderAriaLabel("单标注"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("单标注")
	if !ok || r.H != 50 {
		t.Fatalf("单个有效 mark 仍应增高到 50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	// Click at 90% and 5% both resolve to the only mark 25. The first changes
	// the value; the second does not fire OnChange but still fires OnAfterChange.
	tt.ClickAt(ui.Point{X: x0 + w*0.9, Y: r.Y + 18})
	if sig.Get() != 25 || changes != 1 || after != 1 {
		t.Fatalf("单 mark 点击 90%% 应得到 25: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.ClickAt(ui.Point{X: x0 + w*0.05, Y: r.Y + 18})
	if sig.Get() != 25 || changes != 1 || after != 2 {
		t.Fatalf("单 mark 点击 5%% 仍为 25 且不重复 OnChange: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	if err := tt.Focus("单标注"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		tt.Key(0, key)
		if sig.Get() != 25 || changes != 1 || after != 2 {
			t.Fatalf("单 mark 下 %v 应停在 25 且不回调: v=%v changes=%d after=%d", key, sig.Get(), changes, after)
		}
	}
	info, ok := tt.AccessByRole(ui.RoleSlider, "单标注")
	if !ok || info.Now != 25 || info.Step != 10 || info.Min != 0 || info.Max != 100 {
		t.Fatalf("单 mark 的 Range/Step/Now 应保留: ok=%v info=%+v", ok, info)
	}

	// --- out-of-range keys excluded from candidates ---
	osig := ui.NewSignal(0.0)
	ott := ui.NewTester(func() {
		Apply(Light())
		Slider(osig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{
				-10: "neg", 25: "25", 150: "out", math.NaN(): "nan",
				math.Inf(1): "inf", math.Inf(-1): "-inf", 50: "",
			}),
			SliderAriaLabel("越界标注"))
	}, 300, 90)
	defer ott.Close()
	ott.Frame()
	ott.Frame()
	orr, _ := ott.Find("越界标注")
	if orr.H != 50 {
		t.Fatalf("含一个区间内有效 mark 时应高 50: %+v", orr)
	}
	ox0, ow := orr.X+14, orr.W-28
	ott.ClickAt(ui.Point{X: ox0 + ow*0.9, Y: orr.Y + 18})
	if osig.Get() != 25 {
		t.Fatalf("点击 90%% 只应吸附到区间内唯一的 mark 25（越界 150 不作为候选）: %v", osig.Get())
	}

	// --- all marks invalid: old step snapping, ticks and 29px height ---
	invalidMarks := map[float64]string{
		-1: "below", 25: "above", math.NaN(): "nan", math.Inf(1): "pos",
		math.Inf(-1): "neg", 10: "",
	}
	withTT, withSig := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5),
		SliderTicks(true), SliderAriaLabel("回退滑块"), SliderMarks(invalidMarks))
	plainTT, _ := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5),
		SliderTicks(true), SliderAriaLabel("回退滑块"))
	if !pixelsEqual(withTT.Image(), plainTT.Image()) {
		t.Fatal("全部无效 marks 应与未传 SliderMarks 的默认整图逐像素一致")
	}
	wr, _ := withTT.Find("回退滑块")
	if wr.H != 29 {
		t.Fatalf("0 个有效 marks 应保持旧高度 29: %+v", wr)
	}
	// Step 5 still snaps 35% (=7) to 5 when marks are all invalid.
	wx0, ww := wr.X+14, wr.W-28
	withTT.ClickAt(ui.Point{X: wx0 + ww*0.35, Y: wr.Y + 18})
	if withSig.Get() != 5 {
		t.Fatalf("无效 marks 应回退到旧 Step 5 吸附（35%%→5）: %v", withSig.Get())
	}
}

// TestUIUXMobileSliderMarksStepZeroAndTicksReplaceStep covers step=0 still
// snapping to marks, and marks+ticks drawing dots at mark keys with the fill
// color and active state updating when the value moves to another mark.
func TestUIUXMobileSliderMarksStepZeroAndTicksReplaceStep(t *testing.T) {
	light := Light()
	red := s.RGB(255, 0, 0)

	// step=0 (continuous when no marks) still snaps to marks.
	sig := ui.NewSignal(10.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(0),
			SliderMarks(map[float64]string{25: "25", 75: "75"}),
			SliderAriaLabel("连续吸附"))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("连续吸附")
	if !ok || r.H != 50 {
		t.Fatalf("step=0 + marks 应为高 50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	tt.PressButton(ui.Point{X: x0 + w*0.35, Y: r.Y + 18}, 0, 1)
	if sig.Get() != 25 {
		t.Fatalf("step=0 且有 marks 时指针仍应吸附到 nearest mark 25: %v", sig.Get())
	}
	tt.FingerUp(ui.Point{X: x0 + w*0.35, Y: r.Y + 18})
	if err := tt.Focus("连续吸附"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 75 {
		t.Fatalf("step=0 且有 marks 时 Right 应到下一个 mark 75: %v", sig.Get())
	}

	// marks + ticks + step 10: dots only at mark keys 25/75, not at step points.
	tsig := ui.NewSignal(25.0)
	tt2 := ui.NewTester(func() {
		Apply(Light())
		Slider(tsig, SliderRange(0, 100), SliderStep(10), SliderTicks(true),
			SliderMarks(map[float64]string{25: "25", 75: "75"}),
			SliderFillColor(red), SliderAriaLabel("刻度替换"))
	}, 300, 90)
	defer tt2.Close()
	tt2.Frame()
	tt2.Frame()
	r2, ok := tt2.Find("刻度替换")
	if !ok || r2.H != 50 {
		t.Fatalf("marks+ticks 应为高 50: r=%+v ok=%v", r2, ok)
	}
	x0, w = r2.X+14, r2.W-28
	trackY := r2.Y + 5 + 8
	tickHas := func(frac float32, c s.Color) bool {
		cx := x0 + w*frac
		return scanBox(tt2.Image(), ui.Rect{X: cx - 4, Y: trackY - 1, W: 8, H: 1},
			func(p color.RGBA) bool { return p == colorRGBA(c) }).n > 0
	}
	if !tickHas(0.25, red) || !tickHas(0.75, light.FillContent) {
		t.Fatal("值 25 时刻度点应画在 mark 25（激活 red）与 75（未激活 FillContent）")
	}
	if tickHas(0.25, light.FillContent) || tickHas(0.75, red) {
		t.Fatal("值 25 时刻度点激活色状态不符")
	}
	for _, frac := range []float32{0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1} {
		if tickHas(frac, red) || tickHas(frac, light.FillContent) {
			t.Fatalf("marks 有效时刻度点不应再按 step 画在 %.0f%%", frac*100)
		}
	}
	markAt := func(frac float32, label string, want s.Color) {
		t.Helper()
		half := markLabelWidth(t, label, w)/2 + 4
		b := markBoxAt(tt2.Image(), r2, x0+w*frac, half)
		if b.n == 0 {
			t.Fatalf("mark %q 未绘制", label)
		}
		region := ui.Rect{X: float32(b.x0), Y: r2.Y + 36, W: float32(b.x1 - b.x0 + 1), H: 14}
		if countExact(tt2.Image(), region, want) == 0 {
			t.Fatalf("mark %q 应为 %+v", label, want)
		}
	}
	markAt(0.25, "25", red)
	markAt(0.75, "75", light.Text)

	// Click 60% -> nearest mark 75: fill extends, active dots/marks update.
	tt2.ClickAt(ui.Point{X: x0 + w*0.6, Y: r2.Y + 18})
	if tsig.Get() != 75 {
		t.Fatalf("点击 60%% 应吸附到 75: %v", tsig.Get())
	}
	tt2.Frame()
	if !tickHas(0.25, red) || !tickHas(0.75, red) {
		t.Fatal("值 75 时 25/75 两个刻度点都应变为激活 red")
	}
	if !exactPixel(tt2.Image(), int(x0+w*0.5), int(trackY+1), red) {
		t.Fatal("值 75 后填充应覆盖 50% 位置并使用 SliderFillColor")
	}
	markAt(0.25, "25", red)
	markAt(0.75, "75", red)
}

// TestUIUXMobileSliderMarksDisabledAndProgramSet covers disabled marks: no
// pointer/keyboard interaction or callbacks, marks still drawn dimmed, while
// program Set keeps updating the value (non-mark values preserved).
func TestUIUXMobileSliderMarksDisabledAndProgramSet(t *testing.T) {
	light := Light()
	red := s.RGB(255, 0, 0)
	sig := ui.NewSignal(42.0)
	changes, after := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25", 75: "75"}),
			SliderFillColor(red), SliderDisabled(true), SliderAriaLabel("禁用吸附"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("禁用吸附")
	if !ok || r.H != 50 {
		t.Fatalf("禁用 marks 应保留 50 高: r=%+v ok=%v", r, ok)
	}
	info, ok := tt.AccessByRole(ui.RoleSlider, "禁用吸附")
	if !ok || !info.Disabled || info.Focusable || info.Now != 42 || info.Step != 10 {
		t.Fatalf("禁用 marks 读屏应为 Disabled/不可聚焦/Now42/Step10: ok=%v info=%+v", ok, info)
	}
	x0, w := r.X+14, r.W-28
	tt.PressButton(ui.Point{X: x0 + w*0.35, Y: r.Y + 18}, 0, 1)
	tt.FingerMove(ui.Point{X: x0 + w*0.8, Y: r.Y + 18})
	tt.FingerUp(ui.Point{X: x0 + w*0.8, Y: r.Y + 18})
	if sig.Get() != 42 || changes != 0 || after != 0 {
		t.Fatalf("禁用时指针不应改值/回调: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	// Marks are visible dimmed: non-white pixels, but no exact fill color/Text.
	row := ui.Rect{X: 0, Y: r.Y + 36, W: r.W, H: 14}
	if scanBox(tt.Image(), row, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("禁用 marks 应可见（按 0.4 淡化）")
	}
	if countExact(tt.Image(), row, red) != 0 || countExact(tt.Image(), row, light.Text) != 0 {
		t.Fatal("禁用 marks 不应残留未淡化的填充色或 Text")
	}
	// Program Set 75 is allowed while disabled, updates the active marks and
	// preserves no-snap (first 42, then 75 is a mark).
	sig.Set(75)
	tt.Frame()
	if sig.Get() != 75 || changes != 0 || after != 0 {
		t.Fatalf("禁用时程序 Set 75 应生效但不回调: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	if countExact(tt.Image(), row, red) != 0 || countExact(tt.Image(), row, light.Text) != 0 {
		t.Fatal("禁用 marks 在程序 Set 后仍应保持 0.4 淡化")
	}
	info, ok = tt.AccessByRole(ui.RoleSlider, "禁用吸附")
	if !ok || info.Now != 75 || !info.Disabled || info.Focusable {
		t.Fatalf("禁用程序 Set 后 Now 应跟随 75: ok=%v info=%+v", ok, info)
	}
}

// TestUIUXMobileSliderPopoverResidentConditions pins the upstream condition:
// a bubble node exists only when SliderPopover(true); Resident only keeps it
// visible. Popover-only does not show on keyboard/program Set but does on
// press/release; Resident-only (with Popover false or unset) never shows, also
// when disabled; Popover(true)+Resident(true) shows even when disabled.
func TestUIUXMobileSliderPopoverResidentConditions(t *testing.T) {
	sig, refSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	main, r := newHeadroomSlider(t, sig, SliderPopover(true))
	ref, _ := newHeadroomSlider(t, refSig)
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("SliderPopover(true)+Resident(false) 初始不应显示气泡")
	}
	if err := main.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	if err := ref.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦参考失败: %v", err)
	}
	// Keyboard and program Set do not show a non-resident bubble.
	main.Key(0, ui.KeyRight)
	ref.Key(0, ui.KeyRight)
	if sig.Get() != 26 || refSig.Get() != 26 {
		t.Fatalf("键盘应到 26: %v/%v", sig.Get(), refSig.Get())
	}
	main.Frame()
	ref.Frame()
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("Popover(true)+Resident(false) 键盘改值不应显示气泡")
	}
	sig.Set(50)
	refSig.Set(50)
	main.Frame()
	ref.Frame()
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("Popover(true)+Resident(false) 程序 Set 不应显示气泡")
	}
	// Pressing the track at 50% shows the (non-resident) bubble; release hides.
	p50 := ui.Point{X: r.X + 14 + (r.W-28)*0.5, Y: r.Y + 18}
	pressPair(main, ref, p50)
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "50", 0.5, "popover-only-press50")
	releasePair(main, ref, p50)
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("Popover(true)+Resident(false) 释放后应隐藏气泡")
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("popover 条件测试不应创建 timer")
	}

	// Disabled combinations: resident alone / popover(false)+resident(true) /
	// popover(true) only all stay identical to the plain disabled slider.
	dref, _ := newHeadroomSlider(t, ui.NewSignal(25.0), SliderDisabled(true))
	for _, tc := range []struct {
		name string
		opts []SliderOption
	}{
		{"disabled+resident-only", []SliderOption{SliderDisabled(true), SliderResidentPopover(true)}},
		{"disabled+popover-false+resident", []SliderOption{SliderDisabled(true), SliderPopover(false), SliderResidentPopover(true)}},
		{"disabled+popover-only", []SliderOption{SliderDisabled(true), SliderPopover(true)}},
		{"disabled+format+resident", []SliderOption{
			SliderDisabled(true), SliderResidentPopover(true),
			SliderPopoverFormat(func(float64) string { return "x" }),
		}},
	} {
		tt, rr := newHeadroomSlider(t, ui.NewSignal(25.0), tc.opts...)
		if !pixelsEqual(tt.Image(), dref.Image()) {
			t.Fatalf("%s: 不应显示气泡，整图应与禁用无 popover 一致", tc.name)
		}
		above := ui.Rect{X: 0, Y: 0, W: 300, H: rr.Y}
		if scanBox(tt.Image(), above, isDarkBubble).n != 0 {
			t.Fatalf("%s: 禁用时不应有深色气泡", tc.name)
		}
	}
	// Popover(true)+Resident(true)+disabled: resident bubble stays visible
	// (upstream visible=residentPopover||dragging, while dragging never starts
	// disabled), value unchanged.
	dsig := ui.NewSignal(25.0)
	dres, dr := newHeadroomSlider(t, dsig, SliderDisabled(true), SliderPopover(true), SliderResidentPopover(true))
	assertBubbleDiff(t, dres.Image(), dref.Image(), dr, "25", 0.25, "disabled-popover-resident")
	dp := ui.Point{X: dr.X + 14 + (dr.W-28)*0.9, Y: dr.Y + 18}
	dres.PressButton(dp, 0, 1)
	dres.FingerMove(ui.Point{X: dr.X + 14 + (dr.W-28)*0.1, Y: dp.Y})
	dres.FingerUp(ui.Point{X: dr.X + 14 + (dr.W-28)*0.1, Y: dp.Y})
	if dsig.Get() != 25 {
		t.Fatalf("禁用+popover+resident 拖动不应改值: %v", dsig.Get())
	}
	assertBubbleDiff(t, dres.Image(), dref.Image(), dr, "25", 0.25, "disabled-popover-resident-after-drag")
}

// Default (no marks, no popover) pixel identity is enforced byte-for-byte by
// TestUIUXMobileSliderMarksDefaultUnchanged against the legacy Slider drawing.
// Pre/post-change SHA-256 of the default whole images stayed:
//
//	plain (Light 300×60, 0–20 step 5, value 10):
//	  82a444fe74250a0b46ec712264cba21775211337bbd982a859077d0aa5bd3210
//	ticks (same + SliderTicks(true)):
//	  9d70459f576893653babce4c44384a48430cb1ee7069dc053f3cd1524f3bb3ec
//	default (Light 300×60, Range 0–100, Step 1, value 10):
//	  438558329db3be5fd43ec7eba3fb013b2857b02b7ab0133ef8b73e8a4bed72ae

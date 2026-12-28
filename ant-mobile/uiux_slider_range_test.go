package antmobile

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---------- SliderPair test helpers ----------

func shaSliderImage(tt *ui.Tester) string {
	sum := sha256.Sum256(tt.Image().Pix)
	return hex.EncodeToString(sum[:])
}

// newPairT builds a plain Light SliderPair at the window's top-left; the root
// rect is X=0, Y=0, W=w. The label defaults to "范围" (a later SliderAriaLabel
// in extra overrides it because options apply in order).
func newPairT(t *testing.T, lowV, highV float64, w, h float32, extra ...SliderOption) (*ui.Tester, *ui.Signal[float64], *ui.Signal[float64]) {
	t.Helper()
	low, high := ui.NewSignal(lowV), ui.NewSignal(highV)
	opts := append([]SliderOption{SliderAriaLabel("范围")}, extra...)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(low, high, opts...)
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt, low, high
}

// sliderPairInfo returns the two RoleSlider accessible nodes named name in
// tree order: low thumb first, high thumb second.
func sliderPairInfo(t *testing.T, tt *ui.Tester, name string) []ui.AccessInfo {
	t.Helper()
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSlider && a.Name == name {
			out = append(out, a)
		}
	}
	if len(out) != 2 {
		t.Fatalf("SliderPair 应有 2 个名为 %q 的 RoleSlider 节点，实际 %d 个（全部：%+v）", name, len(out), tt.AccessAll())
	}
	return out
}

// pairRoot returns the root rect at the window's X=0 for a pair whose height
// is h (29 without marks, 50 with marks); its Y comes from the thumbs'
// accessible bounds (their top equals the root's top).
func pairRoot(t *testing.T, tt *ui.Tester, name string, h float32) ui.Rect {
	t.Helper()
	info := sliderPairInfo(t, tt, name)
	return ui.Rect{X: 0, Y: info[0].Bounds.Y, W: 300, H: h}
}

func pairFocused(t *testing.T, tt *ui.Tester, name string) (bool, bool) {
	t.Helper()
	info := sliderPairInfo(t, tt, name)
	return info[0].Focused, info[1].Focused
}

// pairPoint is the window point at fraction f of the track's centre line.
func pairPoint(r ui.Rect, f float32) ui.Point {
	return ui.Point{X: r.X + 14 + (r.W-28)*f, Y: r.Y + 14.5}
}

// nearPairX reports whether a thumb's accessible centre x is at want.
func nearPairX(got float64, want float32) bool {
	return math.Abs(got-float64(want)) <= 0.05
}

func pairCountColor(tt *ui.Tester, c s.Color) int {
	img := tt.Image()
	return countExact(img, ui.Rect{X: 0, Y: 0, W: float32(img.Bounds().Dx()), H: float32(img.Bounds().Dy())}, c)
}

// diffPixelsOutside counts pixels that differ between a and b but lie outside
// every allowed rect (in window pixels; a pixel's centre is tested).
func diffPixelsOutside(a, b *image.RGBA, allowed ...ui.Rect) int {
	n := 0
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if a.RGBAAt(x, y) == b.RGBAAt(x, y) {
				continue
			}
			p := ui.Point{X: float32(x) + 0.5, Y: float32(y) + 0.5}
			in := false
			for _, r := range allowed {
				if r.Contains(p) {
					in = true
					break
				}
			}
			if !in {
				n++
			}
		}
	}
	return n
}

// lowestInkRow is the last row that has a non-white pixel.
func lowestInkRow(img *image.RGBA) int {
	for y := img.Bounds().Dy() - 1; y >= 0; y-- {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if !isWhite(img.RGBAAt(x, y)) {
				return y
			}
		}
	}
	return -1
}

// assertBubbleGlyphs checks one bubble at its documented geometry: dark fill in
// the body and, when it has text, bright glyph pixels inside it.
func assertBubbleGlyphs(t *testing.T, img *image.RGBA, g bubbleGeom, tag string) {
	t.Helper()
	body := ui.Rect{X: g.rect.X + 2, Y: g.rect.Y + 2, W: g.rect.W - 4, H: g.rect.H - 4}
	if scanBox(img, body, isDarkBubble).n == 0 {
		t.Fatalf("%s: 气泡应有深色底（期望 rect=%+v）", tag, g.rect)
	}
	if g.textW > 0 {
		inner := ui.Rect{X: g.rect.X + 6, Y: g.rect.Y + 6, W: g.rect.W - 12, H: g.rect.H - 12}
		bright := scanBox(img, inner, func(p color.RGBA) bool { return p.R > 200 && p.G > 200 && p.B > 200 }).n
		if bright == 0 {
			t.Fatalf("%s: 气泡内应有白色文字像素（期望 rect=%+v）", tag, g.rect)
		}
	}
}

// ---------- tests ----------

// The new entry points are additive: the old single Slider keeps its exact
// pre-change pixels for plain/ticks, marks, marks+ticks+fill and
// marks+resident-popover; empty/invalid SliderIcon falls back to those same
// images; SliderRange remains only a range option; nil signals and a negative
// step panic as documented.
func TestUIUXMobileSliderPairAPIFallbackAndSingleDefaultUnchanged(t *testing.T) {
	mustPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Fatalf("%s 应 panic", name)
			}
		}()
		fn()
	}
	t.Run("nil-low-panics", func(t *testing.T) {
		mustPanic("SliderPair(nil low)", func() {
			tt := ui.NewTester(func() { Apply(Light()); SliderPair(nil, ui.NewSignal(1.0)) }, 300, 40)
			tt.Close()
		})
	})
	t.Run("nil-high-panics", func(t *testing.T) {
		mustPanic("SliderPair(nil high)", func() {
			tt := ui.NewTester(func() { Apply(Light()); SliderPair(ui.NewSignal(1.0), nil) }, 300, 40)
			tt.Close()
		})
	})
	t.Run("negative-step-panics", func(t *testing.T) {
		mustPanic("SliderPair(SliderStep(-1))", func() {
			tt := ui.NewTester(func() {
				Apply(Light())
				SliderPair(ui.NewSignal(1.0), ui.NewSignal(2.0), SliderStep(-1))
			}, 300, 40)
			tt.Close()
		})
	})

	// --- old single Slider whole-image hashes, captured before this change ---
	t.Run("single-hashes", func(t *testing.T) {
		check := func(t *testing.T, want string, tt *ui.Tester) {
			t.Helper()
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			if got := shaSliderImage(tt); got != want {
				t.Fatalf("整图 hash=%s want=%s（旧单柄默认像素不应改变）", got, want)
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

	// --- empty / invalid SliderIcon falls back byte-identically ---
	t.Run("single-icon-fallback", func(t *testing.T) {
		mk := func(icon string, marks bool) *ui.Tester {
			sig := ui.NewSignal(25.0)
			opts := []SliderOption{SliderRange(0, 100), SliderStep(10), SliderAriaLabel("回退图标"), SliderIcon(icon)}
			if marks {
				opts = append(opts, SliderMarks(map[float64]string{25: "25", 75: "75"}))
			}
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, opts...)
			}, 300, 90)
			tt.Frame()
			tt.Frame()
			t.Cleanup(tt.Close)
			return tt
		}
		plainDef := mk("", false)
		plainEmpty := mk("", false)
		plainInvalid := mk("not svg", false)
		if !pixelsEqual(plainDef.Image(), plainEmpty.Image()) || !pixelsEqual(plainDef.Image(), plainInvalid.Image()) {
			t.Fatal("空/非法 SliderIcon 应与未传默认单柄整图逐像素一致")
		}
		marksDef := mk("", true)
		marksInvalid := mk("<svg", true)
		if !pixelsEqual(marksDef.Image(), marksInvalid.Image()) {
			t.Fatal("空/非法 SliderIcon 应与 marks 旧整图逐像素一致")
		}
		if r, ok := marksDef.Find("回退图标"); !ok || r.H != 50 {
			t.Fatalf("marks 高度应保持 50: r=%+v ok=%v", r, ok)
		}
	})

	t.Run("pair-icon-fallback", func(t *testing.T) {
		build := func(icon string) *ui.Tester {
			low, high := ui.NewSignal(20.0), ui.NewSignal(80.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"), SliderIcon(icon))
			}, 300, 60)
			tt.Frame()
			tt.Frame()
			t.Cleanup(tt.Close)
			return tt
		}
		def, empty, invalid := build(""), build(""), build("not svg")
		if !pixelsEqual(def.Image(), empty.Image()) || !pixelsEqual(def.Image(), invalid.Image()) {
			t.Fatal("空/非法 SliderIcon 应与 SliderPair 默认整图逐像素一致")
		}
	})

	t.Run("slider-range-is-range", func(t *testing.T) {
		lowSig, highSig := ui.NewSignal(-20.0), ui.NewSignal(30.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(lowSig, highSig, SliderRange(-50, 50), SliderStep(5), SliderAriaLabel("区间"))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		info := sliderPairInfo(t, tt, "区间")
		if info[0].Min != -50 || info[0].Max != 50 || info[1].Min != -50 || info[1].Max != 50 {
			t.Fatalf("SliderRange(-50,50) 应作用于两柄的读屏 Range: %+v", info)
		}
		if info[0].Now != -20 || info[1].Now != 30 {
			t.Fatalf("两柄 Now 应为各自信号：%v/%v", info[0].Now, info[1].Now)
		}
		r := ui.Rect{X: 0, Y: 0, W: 300, H: 29}
		if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(r, 0.3).X) {
			t.Fatalf("-20 应位于 [-50,50] 的 30%%处: %+v", info[0].Bounds)
		}
		if !nearPairX(float64(info[1].Bounds.X+16), pairPoint(r, 0.8).X) {
			t.Fatalf("30 应位于 [-50,50] 的 80%%处: %+v", info[1].Bounds)
		}
	})

	t.Run("default-heights", func(t *testing.T) {
		plain, _, _ := newPairT(t, 20, 80, 300, 60, SliderRange(0, 100), SliderStep(5))
		if got := lowestInkRow(plain.Image()); got < 0 || got >= 36 {
			t.Fatalf("无 marks 的 SliderPair 应在 29 高内（含阴影不超过 36 行），最低墨迹行=%d", got)
		}
		marked, _, _ := newPairT(t, 20, 80, 300, 100, SliderRange(0, 100), SliderStep(5),
			SliderMarks(map[float64]string{0: "0", 100: "100"}))
		if got := lowestInkRow(marked.Image()); got < 36 || got > 50 {
			t.Fatalf("有 marks 的 SliderPair 应在 36..50 绘制标注行: 最低墨迹行=%d", got)
		}
	})
}

// Both thumbs are independent accessible RoleSlider nodes with their own Now,
// Range, Step, Focusable state and the shared SliderAriaLabel; Tab order is low
// then high, and each keyboard-driven change only writes the focused thumb.
func TestUIUXMobileSliderPairInitialGeometryARIAAndTabOrder(t *testing.T) {
	light := Light()
	changes := 0
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	info := sliderPairInfo(t, tt, "范围")
	for k, a := range info {
		wantNow := []float64{20, 80}[k]
		if a.Now != wantNow || a.Min != 0 || a.Max != 100 || a.Step != 5 {
			t.Fatalf("thumb %d Range/Now/Step 错误: %+v", k, a)
		}
		if !a.Focusable || a.Disabled {
			t.Fatalf("thumb %d 应 Focusable 且未禁用: %+v", k, a)
		}
		if a.Name != "范围" {
			t.Fatalf("两柄应共用 SliderAriaLabel: %q", a.Name)
		}
	}
	root := pairRoot(t, tt, "范围", 29)
	for k, frac := range []float32{0.2, 0.8} {
		b := info[k].Bounds
		if b.W != 32 || b.H != 29 {
			t.Fatalf("thumb %d 命中盒应 32×29: %+v", k, b)
		}
		want := pairPoint(root, frac)
		if math.Abs(float64(b.X+16-want.X)) > 0.05 || math.Abs(float64(b.Y+14.5-want.Y)) > 0.05 {
			t.Fatalf("thumb %d 中心应 (%.1f,%.1f): %+v", k, want.X, want.Y, b)
		}
	}
	sliders := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleSlider {
			sliders++
		}
	}
	if sliders != 2 {
		t.Fatalf("读取树应恰好暴露两个 RoleSlider（根不重复）：%d", sliders)
	}

	// Program Set follows both Now and geometry, with no callback.
	lo.Set(30)
	hi.Set(70)
	tt.Frame()
	info = sliderPairInfo(t, tt, "范围")
	if info[0].Now != 30 || info[1].Now != 70 || changes != 0 {
		t.Fatalf("程序 Set 后 Now=%v/%v changes=%d", info[0].Now, info[1].Now, changes)
	}
	if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 0.3).X) ||
		!nearPairX(float64(info[1].Bounds.X+16), pairPoint(root, 0.7).X) {
		t.Fatalf("程序 Set 后 thumb 位置应更新: %+v", info)
	}

	// --- focus and Tab order ---
	if err := tt.Focus("范围"); err != nil {
		t.Fatalf("聚焦低柄失败: %v", err)
	}
	f0, f1 := pairFocused(t, tt, "范围")
	if !f0 || f1 {
		t.Fatalf("Focus(name) 应先到低柄: low=%v high=%v", f0, f1)
	}
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 35 || hi.Get() != 70 || changes != 1 {
		t.Fatalf("低柄 Right 应 +5 且不改高柄: lo=%v hi=%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyTab)
	f0, f1 = pairFocused(t, tt, "范围")
	if f0 || !f1 {
		t.Fatalf("Tab 应到高柄: low=%v high=%v", f0, f1)
	}
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 35 || hi.Get() != 75 || changes != 2 {
		t.Fatalf("高柄 Right 应只改高柄: lo=%v hi=%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	f0, f1 = pairFocused(t, tt, "范围")
	if !f0 || f1 {
		t.Fatalf("Shift+Tab 应回低柄: low=%v high=%v", f0, f1)
	}
	tt.Key(0, ui.KeyLeft)
	if lo.Get() != 30 || hi.Get() != 75 || changes != 3 {
		t.Fatalf("低柄 Left 应 -5: lo=%v hi=%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	if pairCountColor(tt, light.Primary) == 0 {
		t.Fatal("应绘制 Primary 填充/图标")
	}
	if r, ok := tt.Find("范围"); !ok || r.W != 32 || r.H != 29 {
		t.Fatalf("Find 应返回低柄命中盒 32×29: %+v ok=%v", r, ok)
	}

	// --- Step metadata: marks keep >0 step; step 0 writes no Step ---
	ttm, _, _ := newPairT(t, 20, 50, 300, 100, SliderRange(0, 100), SliderStep(10),
		SliderMarks(map[float64]string{25: "25", 75: "75"}))
	if gm := sliderPairInfo(t, ttm, "范围"); gm[0].Step != 10 || gm[1].Step != 10 {
		t.Fatalf("marks 存在时 >0 Step 仍应作为读屏元数据: %+v", gm)
	}
	ttz, _, _ := newPairT(t, 20, 50, 300, 60, SliderRange(0, 100), SliderStep(0))
	if gz := sliderPairInfo(t, ttz, "范围"); gz[0].Step != 0 || gz[1].Step != 0 {
		t.Fatalf("step=0 时不应写读屏 Step: %+v", gz)
	}
}

// Dragging each thumb writes only that signal and hard-clamps at the other
// thumb and at [lo,hi]; program Set never snaps or rewrites either signal, and
// out-of-range / crossed program values display clamped, sorted geometry with
// each thumb shown at its own clamped position.
func TestUIUXMobileSliderPairHardClampAndProgramSet(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 29}

	// Drag low 20% -> 40%: only low moves; OnChange once; OnAfter only on release.
	tt.PressButton(pairPoint(root, 0.20), 0, 1)
	if lo.Get() != 20 || hi.Get() != 80 || changes != 0 || after != 0 {
		t.Fatalf("按下 thumb 中心不应改值/回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.FingerMove(pairPoint(root, 0.40))
	if lo.Get() != 40 || hi.Get() != 80 || changes != 1 || after != 0 {
		t.Fatalf("拖低柄到 40 应只改低柄且尚未 after: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.FingerUp(pairPoint(root, 0.40))
	if after != 1 || changes != 1 {
		t.Fatalf("释放应恰一次 after: after=%d changes=%d", after, changes)
	}

	// Drag low beyond high: clamps at high (80); high is untouched.
	tt.PressButton(pairPoint(root, 0.40), 0, 1)
	tt.FingerMove(pairPoint(root, 0.90))
	if lo.Get() != 80 || hi.Get() != 80 || changes != 2 {
		t.Fatalf("低柄拖越高柄应夹在 80: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerMove(pairPoint(root, 1.0))
	if lo.Get() != 80 || hi.Get() != 80 || changes != 2 {
		t.Fatalf("继续拖低柄不应越过高柄/重复回调: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerUp(pairPoint(root, 1.0))
	if after != 2 {
		t.Fatalf("第二次释放 after=%d want=2", after)
	}

	// Drag high below low: clamps at low (40); low is untouched.
	lo.Set(40)
	hi.Set(80)
	tt.Frame()
	tt.PressButton(pairPoint(root, 0.80), 0, 1)
	tt.FingerMove(pairPoint(root, 0.20))
	if lo.Get() != 40 || hi.Get() != 40 || changes != 3 {
		t.Fatalf("高柄拖越低柄应夹在 40: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerUp(pairPoint(root, 0.20))
	if after != 3 {
		t.Fatalf("第三次释放 after=%d want=3", after)
	}

	// Drag low to the far left: clamps at lo (0).
	lo.Set(20)
	hi.Set(80)
	tt.Frame()
	tt.PressButton(pairPoint(root, 0.20), 0, 1)
	tt.FingerMove(pairPoint(root, 0.0))
	if lo.Get() != 0 || hi.Get() != 80 || changes != 4 {
		t.Fatalf("低柄拖到最左应夹到 lo=0: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerUp(pairPoint(root, 0.0))
	// Drag high to the far right: clamps at hi (100).
	lo.Set(20)
	hi.Set(80)
	tt.Frame()
	tt.PressButton(pairPoint(root, 0.80), 0, 1)
	tt.FingerMove(pairPoint(root, 1.0))
	if lo.Get() != 20 || hi.Get() != 100 || changes != 5 {
		t.Fatalf("高柄拖到最右应夹到 hi=100: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerUp(pairPoint(root, 1.0))
	if after != 5 {
		t.Fatalf("第五次释放 after=%d want=5", after)
	}

	// --- program Set out of range: no rewrite, no callbacks, display clamped ---
	lo.Set(120)
	hi.Set(80)
	tt.Frame()
	tt.Frame()
	if lo.Get() != 120 || hi.Get() != 80 || changes != 5 || after != 5 {
		t.Fatalf("程序 Set 越界不应改写/回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	info := sliderPairInfo(t, tt, "范围")
	if info[0].Now != 100 || info[1].Now != 80 {
		t.Fatalf("读屏 Now 应跟随各自夹取后的显示值: %+v", info)
	}
	if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 1.0).X) {
		t.Fatalf("越界低柄应显示在 100%%（夹到 hi）: %+v", info[0].Bounds)
	}
	if !nearPairX(float64(info[1].Bounds.X+16), pairPoint(root, 0.8).X) {
		t.Fatalf("高柄应显示在 80%%: %+v", info[1].Bounds)
	}
	if !exactPixel(tt.Image(), 259, 14, light.Primary) {
		t.Fatalf("区间填充应覆盖 80%%..100%%（90%% 处为 Primary）: p=%+v", tt.Image().RGBAAt(259, 14))
	}
	if !exactPixel(tt.Image(), 150, 14, light.FillContent) {
		t.Fatalf("50%% 处应在填充区间之外（FillContent）: p=%+v", tt.Image().RGBAAt(150, 14))
	}
	// Interacting with the out-of-range low thumb is safe: pressing it clamps
	// to its allowed boundary (high=80); dragging further stays at 80.
	tt.PressButton(pairPoint(root, 1.0), 0, 1)
	tt.FingerMove(pairPoint(root, 0.90))
	if lo.Get() != 80 || hi.Get() != 80 || changes != 6 {
		t.Fatalf("越界状态下按/拖低柄应安全夹到高柄值 80: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.FingerUp(pairPoint(root, 0.90))

	// --- program Set crossed: each thumb at its own clamped position, fill sorted ---
	lo.Set(60)
	hi.Set(40)
	tt.Frame()
	tt.Frame()
	if lo.Get() != 60 || hi.Get() != 40 || changes != 6 {
		t.Fatalf("交叉程序 Set 应保留原值且不回调: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	info = sliderPairInfo(t, tt, "范围")
	if info[0].Now != 60 || info[1].Now != 40 {
		t.Fatalf("交叉时 Now 仍读原值: %+v", info)
	}
	if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 0.6).X) ||
		!nearPairX(float64(info[1].Bounds.X+16), pairPoint(root, 0.4).X) {
		t.Fatalf("交叉时每柄各自显示在自己的钳制位置: %+v", info)
	}
	if !exactPixel(tt.Image(), 150, 14, light.Primary) ||
		!exactPixel(tt.Image(), 95, 14, light.FillContent) ||
		!exactPixel(tt.Image(), 205, 14, light.FillContent) {
		t.Fatalf("交叉时填充应取两柄显示值 min..max（40%%..60%%）: 50=%+v 30=%+v 70=%+v",
			tt.Image().RGBAAt(150, 14), tt.Image().RGBAAt(95, 14), tt.Image().RGBAAt(205, 14))
	}
	// Keyboard on the crossed low thumb is safe: Right clamps to the other
	// thumb's clamped display value (40), ending equal.
	if err := tt.Focus("范围"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 40 || hi.Get() != 40 || changes != 7 {
		t.Fatalf("交叉状态下低柄 Right 应夹到 40: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
}

// Track clicks pick the nearer thumb by the snapped target value, ties to the
// low thumb; pressing the track writes immediately, releasing fires
// OnAfterChange exactly once even when the value did not change; OnChange only
// fires for real value changes.
func TestUIUXMobileSliderPairTrackClickNearestTieAndCallbacks(t *testing.T) {
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 29}

	// --- no marks, step 5: nearest and tie ---
	changes, after := 0, 0
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.ClickAt(pairPoint(root, 0.30)) // target 30: nearer low (10 vs 50)
	if lo.Get() != 30 || hi.Get() != 80 || changes != 1 || after != 1 {
		t.Fatalf("轨道点击 30%% 应选低柄→30: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.ClickAt(pairPoint(root, 0.70)) // target 70: nearer high (40 vs 10)
	if lo.Get() != 30 || hi.Get() != 70 || changes != 2 || after != 2 {
		t.Fatalf("轨道点击 70%% 应选高柄→70: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	lo.Set(30)
	hi.Set(70)
	tt.Frame()
	tt.ClickAt(pairPoint(root, 0.50)) // target 50: tie (20/20) -> low
	if lo.Get() != 50 || hi.Get() != 70 || changes != 3 || after != 3 {
		t.Fatalf("轨道点击等距中点应选低柄→50: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}

	// --- step 25: clicking a track point whose snapped target equals the
	// chosen thumb's current value: no OnChange, but OnAfterChange once ---
	changes2, after2 := 0, 0
	lo2, hi2 := ui.NewSignal(25.0), ui.NewSignal(75.0)
	tt2 := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo2, hi2, SliderRange(0, 100), SliderStep(25), SliderAriaLabel("步长范围"),
			SliderOnChange(func() { changes2++ }), SliderOnAfterChange(func() { after2++ }))
	}, 300, 60)
	defer tt2.Close()
	tt2.Frame()
	tt2.Frame()
	// 36% snaps to 25 (outside low's 16-DIP hit box: 11% = 29.9 DIP away).
	tt2.ClickAt(pairPoint(root, 0.36))
	if lo2.Get() != 25 || hi2.Get() != 75 || changes2 != 0 || after2 != 1 {
		t.Fatalf("36%% 命中当前低柄值 25：不应 OnChange，after 应增一: %v/%v changes=%d after=%d", lo2.Get(), hi2.Get(), changes2, after2)
	}
	// 64% snaps to 75 (outside high's hit box).
	tt2.ClickAt(pairPoint(root, 0.64))
	if lo2.Get() != 25 || hi2.Get() != 75 || changes2 != 0 || after2 != 2 {
		t.Fatalf("64%% 命中当前高柄值 75：不应 OnChange，after 应增一: %v/%v changes=%d after=%d", lo2.Get(), hi2.Get(), changes2, after2)
	}

	// --- marks: target snapped to the nearest mark first (ties to larger) ---
	changes3, after3 := 0, 0
	lm, hm := ui.NewSignal(5.0), ui.NewSignal(90.0)
	tt3 := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lm, hm, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("标注范围"),
			SliderOnChange(func() { changes3++ }), SliderOnAfterChange(func() { after3++ }))
	}, 300, 90)
	defer tt3.Close()
	tt3.Frame()
	tt3.Frame()
	mroot := ui.Rect{X: 0, Y: 0, W: 300, H: 50}
	tt3.ClickAt(pairPoint(mroot, 0.34)) // mark 25; target 25 vs 5/90 -> low -> 25
	if lm.Get() != 25 || hm.Get() != 90 || changes3 != 1 || after3 != 1 {
		t.Fatalf("marks 轨道点击 34%% 应选低柄→25: %v/%v changes=%d after=%d", lm.Get(), hm.Get(), changes3, after3)
	}
	tt3.ClickAt(pairPoint(mroot, 0.66)) // mark 75; target 75 vs 25/90 -> high -> 75
	if lm.Get() != 25 || hm.Get() != 75 || changes3 != 2 || after3 != 2 {
		t.Fatalf("marks 轨道点击 66%% 应选高柄→75: %v/%v changes=%d after=%d", lm.Get(), hm.Get(), changes3, after3)
	}
	tt3.ClickAt(pairPoint(mroot, 0.35)) // mark 25 equals low: no change, after once
	if lm.Get() != 25 || hm.Get() != 75 || changes3 != 2 || after3 != 3 {
		t.Fatalf("marks 点击当前低值 25 不应 OnChange，after 应增一: %v/%v changes=%d after=%d", lm.Get(), hm.Get(), changes3, after3)
	}
	tt3.ClickAt(pairPoint(mroot, 0.50)) // tie -> larger mark 75 equals high: no change, after once
	if lm.Get() != 25 || hm.Get() != 75 || changes3 != 2 || after3 != 4 {
		t.Fatalf("marks 点击等距 50%% 应吸附 75 并选高柄（无变化）: %v/%v changes=%d after=%d", lm.Get(), hm.Get(), changes3, after3)
	}
}

// One pointer gesture fires OnAfterChange exactly once on release (even when
// nothing changed); PointerCancel fires none; OnChange fires once per real
// change and never for program Set; during callbacks both signals are current.
func TestUIUXMobileSliderPairOnChangeAndOnAfterLifecycle(t *testing.T) {
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	changes, after := 0, 0
	var afterSeen [][2]float64
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() { after++; afterSeen = append(afterSeen, [2]float64{lo.Peek(), hi.Peek()}) }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 29}

	// Press low thumb and release without moving: unchanged, one OnAfterChange.
	tt.PressButton(pairPoint(root, 0.20), 0, 1)
	tt.ReleaseButton(pairPoint(root, 0.20), 0)
	if lo.Get() != 20 || hi.Get() != 80 || changes != 0 || after != 1 {
		t.Fatalf("按下即释放：不应改值/OnChange，after 应恰一次: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}

	// One drag with several moves: each actual change once, after once at release.
	tt.PressButton(pairPoint(root, 0.20), 0, 1)
	tt.FingerMove(pairPoint(root, 0.25))
	tt.FingerMove(pairPoint(root, 0.30))
	tt.FingerMove(pairPoint(root, 0.305)) // still snaps to 30: no change
	if lo.Get() != 30 || hi.Get() != 80 || changes != 2 || after != 1 {
		t.Fatalf("一次拖动多次变化：OnChange 每次实际变化一次、释放前不 after: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.FingerUp(pairPoint(root, 0.305))
	if after != 2 || len(afterSeen) != 2 || afterSeen[1] != [2]float64{30, 80} {
		t.Fatalf("释放应一次 after 且看到最新信号: after=%d seen=%v", after, afterSeen)
	}

	// Program Set fires neither callback.
	lo.Set(40)
	hi.Set(60)
	tt.Frame()
	if changes != 2 || after != 2 {
		t.Fatalf("程序 Set 不应触发 OnChange/OnAfter: changes=%d after=%d", changes, after)
	}
	// A press/move/release that lands on the current value still fires after once.
	tt.PressButton(pairPoint(root, 0.40), 0, 1)
	tt.FingerMove(pairPoint(root, 0.40))
	tt.FingerUp(pairPoint(root, 0.40))
	if changes != 2 || after != 3 {
		t.Fatalf("按住未变值释放：after 应增一、OnChange 不变: changes=%d after=%d", changes, after)
	}

	// Touch high thumb: 60 -> 50 -> 60; each actual change once, after once at up.
	tt.FingerDown(pairPoint(root, 0.60))
	tt.FingerMove(pairPoint(root, 0.50))
	if hi.Get() != 50 || lo.Get() != 40 || changes != 3 || after != 3 {
		t.Fatalf("触摸拖高柄到 50 应只改高柄: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.FingerMove(pairPoint(root, 0.60))
	tt.FingerUp(pairPoint(root, 0.60))
	if lo.Get() != 40 || hi.Get() != 60 || changes != 4 || after != 4 {
		t.Fatalf("触摸拖回 60 松手应一次 after: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	if len(afterSeen) != 4 || afterSeen[3] != [2]float64{40, 60} {
		t.Fatalf("触摸释放 after 看到最新值错误: %v", afterSeen)
	}

	// Mouse PointerCancel: changes already made remain, but no after.
	tt.PressButton(pairPoint(root, 0.60), 0, 1) // high centre (60)
	if hi.Get() != 60 {
		t.Fatalf("按下高柄中心不应改值: %v", hi.Get())
	}
	tt.FingerMove(pairPoint(root, 0.50))
	if hi.Get() != 50 || changes != 5 || after != 4 {
		t.Fatalf("Cancel 前拖动应改值/OnChange: hi=%v changes=%d after=%d", hi.Get(), changes, after)
	}
	tt.CancelPress()
	if hi.Get() != 50 || changes != 5 || after != 4 {
		t.Fatalf("PointerCancel 不应额外改值/after: hi=%v changes=%d after=%d", hi.Get(), changes, after)
	}
	// The next gesture still works after a cancel.
	tt.PressButton(pairPoint(root, 0.50), 0, 1) // high centre (50)
	tt.FingerMove(pairPoint(root, 0.60))
	tt.FingerUp(pairPoint(root, 0.60))
	if lo.Get() != 40 || hi.Get() != 60 || changes != 6 || after != 5 {
		t.Fatalf("Cancel 后下一次手势应正常: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}

	// Touch cancel also fires no after. (MyGo's touch cancel re-dispatches a
	// pointer move at the window origin, so, as with single Slider, values may
	// move before the PointerCancel; OnAfterChange must still stay unchanged.)
	tt.FingerDown(pairPoint(root, 0.40))
	tt.FingerMove(pairPoint(root, 0.35))
	tt.FingerCancel()
	if after != 5 {
		t.Fatalf("FingerCancel 不应触发 after: after=%d", after)
	}
}

// newPairHeadroom puts a 300×100 blank box above a SliderPair labelled
// "气泡范围" so bubbles drawn above the control are inside the 300×220 window;
// root is the pair's rect (Y=100).
func newPairHeadroom(t *testing.T, lowV, highV float64, h float32, extra ...SliderOption) (*ui.Tester, *ui.Signal[float64], *ui.Signal[float64], ui.Rect) {
	t.Helper()
	low, high := ui.NewSignal(lowV), ui.NewSignal(highV)
	base := []SliderOption{SliderRange(0, 100), SliderStep(5), SliderAriaLabel("气泡范围")}
	base = append(base, extra...)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Box().Style(s.Height(100), s.Width(300), s.Background(Light().Background))
		SliderPair(low, high, base...)
	}, 300, 220)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt, low, high, ui.Rect{X: 0, Y: 100, W: 300, H: h}
}

// With valid marks both thumbs snap arrows to marks and Home/End to the first/
// last mark; PageUp/PageDown map the SliderBase large step onto directional
// mark candidates; clamp to the other thumb always wins (may produce a non-mark
// bound). Program Set is never snapped or rewritten. step=0 and step=100 large
// step alignment are covered.
func TestUIUXMobileSliderPairKeyboardMarksAndProgramSet(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	lo, hi := ui.NewSignal(42.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("标记范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 50}

	// Program set non-mark 42: raw preserved, no snap/callback, drawn at 42%.
	if lo.Get() != 42 || changes != 0 || after != 0 {
		t.Fatalf("程序 Set 不应被吸附/回调: %v changes=%d after=%d", lo.Get(), changes, after)
	}
	info := sliderPairInfo(t, tt, "标记范围")
	if info[0].Now != 42 || info[1].Now != 80 {
		t.Fatalf("程序 Set 后 Now 应为原值: %+v", info)
	}
	if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 0.42).X) {
		t.Fatalf("程序 Set 42 应按 42%% 绘制 thumb: %+v", info[0].Bounds)
	}
	if !exactPixel(tt.Image(), 163, 14, light.Primary) || !exactPixel(tt.Image(), 60, 14, light.FillContent) {
		t.Fatalf("程序 Set 42 应按 42%%..80%% 填充（55%% Primary、20%% FillContent）: %+v/%+v",
			tt.Image().RGBAAt(163, 14), tt.Image().RGBAAt(60, 14))
	}

	if err := tt.Focus("标记范围"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	// 42 is nearest mark 25: Right snaps to 25, next Right -> 75, then stays.
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 25 || changes != 1 {
		t.Fatalf("42 首次 Right 应吸附 nearest mark 25: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 75 || changes != 2 {
		t.Fatalf("25 Right 应到 75: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyPageUp)
	if lo.Get() != 75 || changes != 2 {
		t.Fatalf("末 mark 的 Right/PageUp 应停住且不回调: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if lo.Get() != 25 || changes != 3 {
		t.Fatalf("75 PageDown 应到 25: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if lo.Get() != 25 || changes != 3 {
		t.Fatalf("首 mark 的 PageDown 应停住: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if lo.Get() != 75 || changes != 4 {
		t.Fatalf("低柄 End 应到末 mark 75: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyHome)
	if lo.Get() != 25 || changes != 5 {
		t.Fatalf("低柄 Home 应回首 mark 25: %v changes=%d", lo.Get(), changes)
	}

	// Clamp to the other thumb wins: high=40, low=25 Right tries mark 75 but
	// lands on 40 (a non-mark).
	hi.Set(40)
	tt.Frame()
	ch := changes
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 40 || hi.Get() != 40 || changes != ch+1 {
		t.Fatalf("低柄 Right 越过高柄应夹到 40（非 mark）: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp)
	if lo.Get() != 40 || changes != ch+1 {
		t.Fatalf("夹在 40 时 PageUp 落 75 后仍应夹回 40（无变化）: %v changes=%d", lo.Get(), changes)
	}

	// --- Page keys with both thumbs and marks ---
	lo.Set(25)
	hi.Set(90)
	tt.Frame()
	if err := tt.Focus("标记范围"); err != nil {
		t.Fatalf("重新聚焦失败: %v", err)
	}
	ch = changes
	tt.Key(0, ui.KeyPageUp) // 25+10 -> first mark >=35 = 75
	if lo.Get() != 75 || changes != ch+1 {
		t.Fatalf("低柄 PageUp 应到 75: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp)
	if lo.Get() != 75 || changes != ch+1 {
		t.Fatalf("低柄 75 PageUp 应停住: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown) // 75-10=65 -> last mark <=65 = 25
	if lo.Get() != 25 || changes != ch+2 {
		t.Fatalf("低柄 PageDown 应到 25: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if lo.Get() != 25 || changes != ch+2 {
		t.Fatalf("低柄 25 PageDown 应停住: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyTab)
	if lowF, highF := pairFocused(t, tt, "标记范围"); lowF || !highF {
		t.Fatalf("Tab 应到高柄: low=%v high=%v", lowF, highF)
	}
	ch = changes
	tt.Key(0, ui.KeyPageDown) // 90-10=80 -> last mark <=80 = 75
	if hi.Get() != 75 || changes != ch+1 {
		t.Fatalf("高柄 PageDown 应到 75: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown) // 75-10=65 -> 25
	if hi.Get() != 25 || lo.Get() != 25 || changes != ch+2 {
		t.Fatalf("高柄 PageDown 应到 25（夹到低柄）: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if hi.Get() != 25 || changes != ch+2 {
		t.Fatalf("高柄 25 PageDown 应停住: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp) // 25+10=35 -> first mark >=35 = 75
	if hi.Get() != 75 || changes != ch+3 {
		t.Fatalf("高柄 PageUp 应到 75: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp)
	if hi.Get() != 75 || changes != ch+3 {
		t.Fatalf("高柄 75 PageUp 应停住: %v changes=%d", hi.Get(), changes)
	}
	// Home/End on high go to first/last mark (not lo/hi; marks are candidates).
	tt.Key(0, ui.KeyHome)
	if hi.Get() != 25 || changes != ch+4 {
		t.Fatalf("高柄 Home 应到首 mark 25（夹到低柄）: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if hi.Get() != 75 || changes != ch+5 {
		t.Fatalf("高柄 End 应到末 mark 75（不是 hi=100）: %v changes=%d", hi.Get(), changes)
	}
	if after != 0 {
		t.Fatalf("键盘不应触发 after: %d", after)
	}

	// --- step=0: Page large = range/10, still lands on marks ---
	lo0, hi0 := ui.NewSignal(10.0), ui.NewSignal(90.0)
	tt0 := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo0, hi0, SliderRange(0, 100), SliderStep(0),
			SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("连续标记"))
	}, 300, 90)
	defer tt0.Close()
	tt0.Frame()
	tt0.Frame()
	if err := tt0.Focus("连续标记"); err != nil {
		t.Fatal(err)
	}
	tt0.Key(0, ui.KeyPageUp) // 10+10=20 -> 25
	if lo0.Get() != 25 {
		t.Fatalf("step=0 marks PageUp 应到 25: %v", lo0.Get())
	}
	tt0.Key(0, ui.KeyPageUp) // 25+10=35 -> 75
	if lo0.Get() != 75 {
		t.Fatalf("step=0 marks 再次 PageUp 应到 75: %v", lo0.Get())
	}

	// --- step=100: large aligned=max(100, round(10/100)*100)=100 ---
	lo1, hi1 := ui.NewSignal(10.0), ui.NewSignal(90.0)
	tt1 := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo1, hi1, SliderRange(0, 100), SliderStep(100),
			SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderAriaLabel("大步标记"))
	}, 300, 90)
	defer tt1.Close()
	tt1.Frame()
	tt1.Frame()
	if err := tt1.Focus("大步标记"); err != nil {
		t.Fatal(err)
	}
	tt1.Key(0, ui.KeyPageUp) // 10+100=110 -> past last mark -> 75
	if lo1.Get() != 75 {
		t.Fatalf("step=100 时 PageUp 大步长应对齐 step（10+100→末 mark 75）: %v", lo1.Get())
	}

	// --- single mark: directions reach it / stay at it ---
	sm := ui.NewSignal(40.0)
	ttS := ui.NewTester(func() {
		Apply(Light())
		Slider(sm, SliderRange(0, 100), SliderStep(10),
			SliderMarks(map[float64]string{25: "25"}), SliderAriaLabel("单个标记"))
	}, 300, 90)
	defer ttS.Close()
	ttS.Frame()
	ttS.Frame()
	if err := ttS.Focus("单个标记"); err != nil {
		t.Fatal(err)
	}
	ttS.Key(0, ui.KeyPageDown) // 40 -> 25
	if sm.Get() != 25 {
		t.Fatalf("单 mark PageDown 应从 40 到 25: %v", sm.Get())
	}
	ttS.Key(0, ui.KeyPageUp)
	ttS.Key(0, ui.KeyPageDown)
	ttS.Key(0, ui.KeyPageUp)
	if sm.Get() != 25 {
		t.Fatalf("单 mark 在 25 时 Page 键应停住: %v", sm.Get())
	}
}

// The fill is only [low,high]; ticks and marks are active exactly inside that
// closed interval; SliderFillColor colors fill, active ticks/marks and both
// thumb icons; disabled dims fill/active ticks by 0.6 white and marks/icons by
// 0.4; program Set crossed values still draw a valid sorted interval.
func TestUIUXMobileSliderPairFillTicksMarksActiveIntervalAndDisabled(t *testing.T) {
	light := Light()
	w := float32(272)
	x0 := float32(14)
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 50}

	// --- marks+ticks: active interval [low,high] ---
	lo, hi := ui.NewSignal(10.0), ui.NewSignal(90.0)
	labels := map[float64]string{0: "0", 25: "25", 50: "50", 75: "75", 100: "100"}
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(10), SliderTicks(true),
			SliderMarks(labels), SliderAriaLabel("范围"))
	}, 300, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	markColor := func(tag string, tt *ui.Tester, v float64, want, other s.Color) {
		t.Helper()
		text := labels[v]
		tw := markLabelWidth(t, text, w)
		cx := x0 + w*float32(v/100)
		left := clampFinite(cx-tw/2, x0, x0+w-tw)
		box := markBoxAt(tt.Image(), root, left+tw/2, tw/2+3)
		if box.n == 0 {
			t.Fatalf("%s: mark %v (%q) 未绘制", tag, v, text)
		}
		region := ui.Rect{X: float32(box.x0), Y: root.Y + 36, W: float32(box.x1 - box.x0 + 1), H: 14}
		if want != (s.Color{}) && countExact(tt.Image(), region, want) == 0 {
			t.Fatalf("%s: mark %v 应为 %+v: primary=%d text=%d", tag, v, want,
				countExact(tt.Image(), region, light.Primary), countExact(tt.Image(), region, light.Text))
		}
		if other != (s.Color{}) && countExact(tt.Image(), region, other) != 0 {
			t.Fatalf("%s: mark %v 不应含 %+v: %d", tag, v, other, countExact(tt.Image(), region, other))
		}
	}
	tickHas := func(tt *ui.Tester, frac float32, c s.Color) bool {
		cx := x0 + w*frac
		return scanBox(tt.Image(), ui.Rect{X: cx - 4, Y: 12, W: 8, H: 1},
			func(p color.RGBA) bool { return p == colorRGBA(c) }).n > 0
	}

	// Fill spans 10..90. Thumbs at 10%/90% cover 5% and 95% of the track, so
	// sample the uncovered track ends (x=20 and x=282) as FillContent and 55%
	// as Primary.
	if !exactPixel(tt.Image(), 20, 14, light.FillContent) ||
		!exactPixel(tt.Image(), int(x0+w*0.55), 14, light.Primary) ||
		!exactPixel(tt.Image(), 282, 14, light.FillContent) {
		t.Fatalf("填充只应在 [10,90]: p2=%+v p55=%+v p97=%+v",
			tt.Image().RGBAAt(20, 14), tt.Image().RGBAAt(int(x0+w*0.55), 14), tt.Image().RGBAAt(282, 14))
	}
	for _, v := range []float64{25, 50, 75} {
		if !tickHas(tt, float32(v/100), light.Primary) {
			t.Fatalf("区间内的 tick %v 应为激活 Primary", v)
		}
		markColor("active10-90", tt, v, light.Primary, light.Text)
	}
	for _, v := range []float64{0, 100} {
		if !tickHas(tt, float32(v/100), light.FillContent) {
			t.Fatalf("区间外的 tick %v 应为 FillContent", v)
		}
		markColor("inactive10-90", tt, v, light.Text, light.Primary)
	}

	// Program Set 0..40: fill 0..40; active ticks 20/30; inactive 50; marks
	// 0/25 active and 50/75/100 inactive. (The ticks at 10%/40% and fill at 5%
	// lie under the moved thumbs' circles/shadows, so sample uncovered spots.)
	lo.Set(0)
	hi.Set(40)
	tt.Frame()
	if !exactPixel(tt.Image(), int(x0+w*0.15), 14, light.Primary) ||
		!exactPixel(tt.Image(), int(x0+w*0.50), 14, light.FillContent) ||
		!exactPixel(tt.Image(), 259, 14, light.FillContent) {
		t.Fatalf("Set 0..40 后填充应只在 [0,40]: p15=%+v p50=%+v p90=%+v",
			tt.Image().RGBAAt(int(x0+w*0.15), 14), tt.Image().RGBAAt(int(x0+w*0.50), 14), tt.Image().RGBAAt(259, 14))
	}
	// With valid marks, ticks live on the marks keys (0/25/50/75/100), not on
	// step positions: 25 is active inside [0,40], 50 is inactive.
	if !tickHas(tt, 0.25, light.Primary) {
		t.Fatalf("区间 0..40 内的 mark-key tick 25 应为 Primary")
	}
	if !tickHas(tt, 0.50, light.FillContent) {
		t.Fatalf("区间 0..40 外的 mark-key tick 50 应为 FillContent")
	}
	for _, v := range []float64{0, 25} {
		markColor("active0-40", tt, v, light.Primary, light.Text)
	}
	for _, v := range []float64{50, 75, 100} {
		markColor("inactive0-40", tt, v, light.Text, light.Primary)
	}

	// Program Set crossed 80/20: display interval is still 20..80 (sorted) and
	// marks 25/50/75 are active; no panic and signals keep their raw values.
	lo.Set(80)
	hi.Set(20)
	tt.Frame()
	if lo.Get() != 80 || hi.Get() != 20 {
		t.Fatalf("交叉程序 Set 不应改写信号: %v/%v", lo.Get(), hi.Get())
	}
	if !exactPixel(tt.Image(), 150, 14, light.Primary) ||
		!exactPixel(tt.Image(), 41, 14, light.FillContent) ||
		!exactPixel(tt.Image(), 259, 14, light.FillContent) {
		t.Fatalf("交叉时填充应按显示值排序的 20..80: p50=%+v p10=%+v p90=%+v",
			tt.Image().RGBAAt(150, 14), tt.Image().RGBAAt(41, 14), tt.Image().RGBAAt(259, 14))
	}
	for _, v := range []float64{25, 50, 75} {
		markColor("crossed-active", tt, v, light.Primary, light.Text)
	}
	for _, v := range []float64{0, 100} {
		markColor("crossed-inactive", tt, v, light.Text, light.Primary)
	}

	// --- SliderFillColor: red fill, red active marks/ticks, red icons ---
	red := s.RGB(255, 0, 0)
	loR, hiR := ui.NewSignal(25.0), ui.NewSignal(75.0)
	ttR := ui.NewTester(func() {
		Apply(Light())
		SliderPair(loR, hiR, SliderRange(0, 100), SliderStep(5), SliderFillColor(red),
			SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"}), SliderAriaLabel("填色范围"))
	}, 300, 100)
	defer ttR.Close()
	ttR.Frame()
	ttR.Frame()
	if !exactPixel(ttR.Image(), 150, 14, red) {
		t.Fatalf("SliderFillColor(red) 应填 25..75: p=%+v", ttR.Image().RGBAAt(150, 14))
	}
	if !exactPixel(ttR.Image(), 41, 14, light.FillContent) {
		t.Fatalf("区间外轨道应保持 FillContent: p=%+v", ttR.Image().RGBAAt(41, 14))
	}
	if n := pairCountColor(ttR, light.Primary); n != 0 {
		t.Fatalf("自定义填充色后不应残留精确 Primary: %d", n)
	}
	if n := countExact(ttR.Image(), ui.Rect{X: 68, Y: 0, W: 28, H: 29}, red); n == 0 {
		t.Fatal("低柄图标应为红色（SliderFillColor 作用于 thumb 图标）")
	}
	if n := countExact(ttR.Image(), ui.Rect{X: 204, Y: 0, W: 28, H: 29}, red); n == 0 {
		t.Fatal("高柄图标应为红色（SliderFillColor 作用于 thumb 图标）")
	}

	// --- disabled: fill/active ticks white-dimmed 0.6, marks/icons 0.4 ---
	eLo, eHi := ui.NewSignal(25.0), ui.NewSignal(75.0)
	enabled := ui.NewTester(func() {
		Apply(Light())
		SliderPair(eLo, eHi, SliderRange(0, 100), SliderStep(5), SliderTicks(true),
			SliderMarks(labels), SliderAriaLabel("范围"))
	}, 300, 100)
	defer enabled.Close()
	enabled.Frame()
	enabled.Frame()
	dLo, dHi := ui.NewSignal(25.0), ui.NewSignal(75.0)
	disabled := ui.NewTester(func() {
		Apply(Light())
		SliderPair(dLo, dHi, SliderRange(0, 100), SliderStep(5), SliderTicks(true),
			SliderMarks(labels), SliderDisabled(true), SliderAriaLabel("范围"))
	}, 300, 100)
	defer disabled.Close()
	disabled.Frame()
	disabled.Frame()
	if countExact(enabled.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: 100}, light.Primary) == 0 ||
		countExact(enabled.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: 100}, light.Text) == 0 {
		t.Fatal("启用的对照应同时有 Primary 与 Text 像素")
	}
	if n := countExact(disabled.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: 100}, light.Primary); n != 0 {
		t.Fatalf("禁用时不应有未淡化的 Primary: %d", n)
	}
	if n := countExact(disabled.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: 100}, light.Text); n != 0 {
		t.Fatalf("禁用时不应有未淡化的 Text: %d", n)
	}
	row := ui.Rect{X: 0, Y: 36, W: 300, H: 14}
	if scanBox(disabled.Image(), row, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("禁用 marks 仍应按 0.4 可见")
	}
	if scanBox(disabled.Image(), ui.Rect{X: 100, Y: 13, W: 100, H: 3}, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("禁用填充仍应可见（白色叠层淡化）")
	}
	if pixelsEqual(enabled.Image(), disabled.Image()) {
		t.Fatal("禁用态应与启用态不同")
	}
}

// Non-resident popover: only the thumb being pressed/dragged shows its own
// bubble (text, anchor, clamp); release/cancel hides both; track press also
// shows the selected thumb's bubble; format applies to the pressed thumb;
// program Set/keyboard don't show bubbles; no timers.
func TestUIUXMobileSliderPairPopoverPerThumb(t *testing.T) {
	changes, after := 0, 0
	main, mlo, mhi, root := newPairHeadroom(t, 25, 75, 29, SliderPopover(true),
		SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	ref, rlo, rhi, _ := newPairHeadroom(t, 25, 75, 29)
	above := ui.Rect{X: 0, Y: 0, W: 300, H: root.Y}
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("非 resident popover=true 未按下时不应显示气泡")
	}
	if scanBox(main.Image(), above, isDarkBubble).n != 0 {
		t.Fatal("未按下时控件上方不应有深色气泡")
	}

	// Press low thumb: only low's bubble "25" at 25%; no value change yet.
	p25 := pairPoint(root, 0.25)
	main.PressButton(p25, 0, 1)
	ref.PressButton(p25, 0, 1)
	if mlo.Get() != 25 || mhi.Get() != 75 || changes != 0 || after != 0 {
		t.Fatalf("按下低柄中心不应改值/回调: %v/%v changes=%d after=%d", mlo.Get(), mhi.Get(), changes, after)
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), root, "25", 0.25, "nonresident-press-low")

	// Drag low: bubble follows to 40, high untouched.
	movePair(main, ref, pairPoint(root, 0.40))
	if mlo.Get() != 40 || mhi.Get() != 75 || changes != 1 || after != 0 {
		t.Fatalf("拖低柄到 40 应改低柄且尚未 after: %v/%v changes=%d after=%d", mlo.Get(), mhi.Get(), changes, after)
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), root, "40", 0.40, "nonresident-drag-low")
	releasePair(main, ref, pairPoint(root, 0.40))
	if after != 1 || !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatalf("低柄释放后 after=%d，气泡应隐藏: %v/%v", after, mlo.Get(), mhi.Get())
	}
	if scanBox(main.Image(), above, isDarkBubble).n != 0 {
		t.Fatal("释放后上方不应残留气泡")
	}

	// Press high thumb: its bubble "75" at 75%; drag to 60.
	p75 := pairPoint(root, 0.75)
	main.PressButton(p75, 0, 1)
	ref.PressButton(p75, 0, 1)
	assertBubbleDiff(t, main.Image(), ref.Image(), root, "75", 0.75, "nonresident-press-high")
	movePair(main, ref, pairPoint(root, 0.60))
	if mhi.Get() != 60 || mlo.Get() != 40 || changes != 2 || after != 1 {
		t.Fatalf("拖高柄到 60 应改高柄: %v/%v changes=%d after=%d", mlo.Get(), mhi.Get(), changes, after)
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), root, "60", 0.60, "nonresident-drag-high")
	releasePair(main, ref, pairPoint(root, 0.60))
	if after != 2 || !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatalf("高柄释放后 after=%d 且气泡隐藏", after)
	}

	// Program Set 20/80, then press the track at 50%: tie (30/30) picks low ->
	// 50; the bubble is low's "50" at 50%.
	mlo.Set(20)
	mhi.Set(80)
	rlo.Set(20)
	rhi.Set(80)
	main.Frame()
	ref.Frame()
	p50 := pairPoint(root, 0.50)
	main.PressButton(p50, 0, 1)
	ref.PressButton(p50, 0, 1)
	if mlo.Get() != 50 || mhi.Get() != 80 || changes != 3 || after != 2 {
		t.Fatalf("轨道按下 50%% 等距应选低柄→50: %v/%v changes=%d after=%d", mlo.Get(), mhi.Get(), changes, after)
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), root, "50", 0.50, "nonresident-track-50")
	releasePair(main, ref, p50)
	if after != 3 || !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatalf("轨道点击释放 after=%d 且气泡隐藏", after)
	}

	// Clamp at 0 and 100: bubbles stay within the control.
	mlo.Set(0)
	mhi.Set(50)
	rlo.Set(0)
	rhi.Set(50)
	main.Frame()
	ref.Frame()
	main.PressButton(pairPoint(root, 0.0), 0, 1)
	ref.PressButton(pairPoint(root, 0.0), 0, 1)
	d0 := assertBubbleDiff(t, main.Image(), ref.Image(), root, "0", 0.0, "nonresident-clamp-0")
	if d0.x0 < int(root.X)-1 || d0.x0 > int(root.X)+2 {
		t.Fatalf("值 0 气泡应左贴控件：x0=%d", d0.x0)
	}
	releasePair(main, ref, pairPoint(root, 0.0))
	mlo.Set(50)
	mhi.Set(100)
	rlo.Set(50)
	rhi.Set(100)
	main.Frame()
	ref.Frame()
	main.PressButton(pairPoint(root, 1.0), 0, 1)
	ref.PressButton(pairPoint(root, 1.0), 0, 1)
	d100 := assertBubbleDiff(t, main.Image(), ref.Image(), root, "100", 1.0, "nonresident-clamp-100")
	if d100.x1 > int(root.X+root.W)-1 || d100.x1 < int(root.X+root.W)-3 {
		t.Fatalf("值 100 气泡应右贴控件不越界: x1=%d right=%.0f", d100.x1, root.X+root.W)
	}
	releasePair(main, ref, pairPoint(root, 1.0))
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("非 resident popover 不应创建 timer")
	}

	// --- custom format on the pressed thumb ---
	fmtFn := func(v float64) string { return fmt.Sprintf("%.1f pts", v) }
	mainF, mflo, mfhi, rootF := newPairHeadroom(t, 25, 75, 29, SliderPopover(true), SliderPopoverFormat(fmtFn))
	refF, rflo, rfhi, _ := newPairHeadroom(t, 25, 75, 29)
	_ = mflo
	_ = mfhi
	_ = rflo
	_ = rfhi
	mainF.PressButton(pairPoint(rootF, 0.25), 0, 1)
	refF.PressButton(pairPoint(rootF, 0.25), 0, 1)
	d := assertBubbleDiff(t, mainF.Image(), refF.Image(), rootF, "25.0 pts", 0.25, "nonresident-format-low")
	gDef := expectedBubble(t, rootF, "25", 0.25)
	if d.x1-d.x0 <= int(gDef.rect.W) {
		t.Fatalf("自定义格式气泡应比默认 '25' 更宽: got=%d default≈%.1f", d.x1-d.x0, gDef.rect.W)
	}
	movePair(mainF, refF, pairPoint(rootF, 0.60))
	if mflo.Get() != 60 || mfhi.Get() != 75 {
		t.Fatalf("格式化后拖低柄应到 60: %v/%v", mflo.Get(), mfhi.Get())
	}
	assertBubbleDiff(t, mainF.Image(), refF.Image(), rootF, "60.0 pts", 0.60, "nonresident-format-drag")
	movePair(mainF, refF, pairPoint(rootF, 0.60))
	mainF.FingerUp(pairPoint(rootF, 0.60))
	refF.FingerUp(pairPoint(rootF, 0.60))
	if mainF.Timers() != 0 || refF.Timers() != 0 {
		t.Fatal("自定义格式不应创建 timer")
	}
}

// Resident popover renders a bubble for BOTH thumbs (upstream renders a
// Popover per Thumb): each takes its own value, follows its own anchor and is
// clamped inside the control; coincident bubbles overlap (drawn twice, high on
// top); near bubbles overlap without dedup; disabled+resident still shows both;
// disabled non-resident shows none; format applies to both; height unchanged.
func TestUIUXMobileSliderPairResidentPopover(t *testing.T) {
	// --- far apart 25/75: both bubbles visible, diff spans both ---
	main, _, _, root := newPairHeadroom(t, 25, 75, 29, SliderPopover(true), SliderResidentPopover(true))
	ref, _, _, _ := newPairHeadroom(t, 25, 75, 29)
	gLow := expectedBubble(t, root, "25", 0.25)
	gHigh := expectedBubble(t, root, "75", 0.75)
	assertBubbleGlyphs(t, main.Image(), gLow, "resident-low")
	assertBubbleGlyphs(t, main.Image(), gHigh, "resident-high")
	d := diffBox(main.Image(), ref.Image())
	if d.n == 0 {
		t.Fatal("resident popover 应出现两个气泡差异")
	}
	if d.x0 < int(gLow.rect.X)-3 || d.x0 > int(gLow.rect.X)+3 {
		t.Fatalf("双常驻气泡左边应≈低柄气泡左边 %.1f: %d", gLow.rect.X, d.x0)
	}
	if d.x1 < int(gHigh.rect.X+gHigh.rect.W)-3 || d.x1 > int(gHigh.rect.X+gHigh.rect.W)+3 {
		t.Fatalf("双常驻气泡右边应≈高柄气泡右边 %.1f: %d", gHigh.rect.X+gHigh.rect.W, d.x1)
	}
	if d.y0 < int(gLow.rect.Y)-2 || d.y1 > int(root.Y)+1 {
		t.Fatalf("双常驻气泡应在控件上方: diff=[%d,%d]", d.y0, d.y1)
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("resident 气泡不应创建 timer")
	}

	// --- marks + resident keeps height 50 and draws both bubbles above ---
	marks := map[float64]string{0: "0", 25: "25", 50: "50", 75: "75", 100: "100"}
	mMain, _, _, mRoot := newPairHeadroom(t, 10, 90, 50, SliderPopover(true), SliderResidentPopover(true), SliderMarks(marks))
	mRef, _, _, _ := newPairHeadroom(t, 10, 90, 50, SliderMarks(marks))
	if mRoot.H != 50 {
		t.Fatalf("marks+resident 根高应保持 50: %+v", mRoot)
	}
	gL := expectedBubble(t, mRoot, "10", 0.10)
	gH := expectedBubble(t, mRoot, "90", 0.90)
	assertBubbleGlyphs(t, mMain.Image(), gL, "resident-marks-low")
	assertBubbleGlyphs(t, mMain.Image(), gH, "resident-marks-high")
	if scanBox(mMain.Image(), ui.Rect{X: 0, Y: mRoot.Y + 36, W: 300, H: 14}, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("marks+resident 仍应绘制标注行")
	}
	if mMain.Timers() != 0 {
		t.Fatal("marks+resident 不应创建 timer")
	}
	_ = mRef

	// --- coincident 50/50: the two identical bubbles overlap exactly ---
	cMain, _, _, cRoot := newPairHeadroom(t, 50, 50, 29, SliderPopover(true), SliderResidentPopover(true))
	cRef, _, _, _ := newPairHeadroom(t, 50, 50, 29)
	g := expectedBubble(t, cRoot, "50", 0.50)
	assertBubbleGlyphs(t, cMain.Image(), g, "resident-coincident")
	dc := diffBox(cMain.Image(), cRef.Image())
	if dc.x0 < int(g.rect.X)-3 || dc.x0 > int(g.rect.X)+3 ||
		dc.x1 < int(g.rect.X+g.rect.W)-3 || dc.x1 > int(g.rect.X+g.rect.W)+3 {
		t.Fatalf("重合双气泡应叠在同一几何上（左右不应超出）: diff=[%d,%d] want≈[%.1f,%.1f]",
			dc.x0, dc.x1, g.rect.X, g.rect.X+g.rect.W)
	}

	// --- near 45/55: bubbles overlap; both anchors' bodies are dark; diff spans
	// from the low bubble's left to the high bubble's right, not deduped ---
	nMain, _, _, nRoot := newPairHeadroom(t, 45, 55, 29, SliderPopover(true), SliderResidentPopover(true))
	nRef, _, _, _ := newPairHeadroom(t, 45, 55, 29)
	nL := expectedBubble(t, nRoot, "45", 0.45)
	nH := expectedBubble(t, nRoot, "55", 0.55)
	for tag, gg := range map[string]bubbleGeom{"near-low": nL, "near-high": nH} {
		body := ui.Rect{X: gg.rect.X + 2, Y: gg.rect.Y + 2, W: gg.rect.W - 4, H: gg.rect.H - 4}
		if scanBox(nMain.Image(), body, isDarkBubble).n == 0 {
			t.Fatalf("%s: 近邻气泡应有深色底 rect=%+v", tag, gg.rect)
		}
	}
	dn := diffBox(nMain.Image(), nRef.Image())
	if dn.x0 > int(nL.rect.X)+3 || dn.x1 < int(nH.rect.X+nH.rect.W)-3 {
		t.Fatalf("近邻双气泡应保留各自锚点（diff 覆盖低左到高右）: diff=[%d,%d] want=[%.1f,%.1f]",
			dn.x0, dn.x1, nL.rect.X, nH.rect.X+nH.rect.W)
	}

	// --- disabled + resident: both bubbles still show, pointer can't change ---
	dMain, dLo, dHi, dRoot := newPairHeadroom(t, 25, 75, 29, SliderDisabled(true), SliderPopover(true), SliderResidentPopover(true))
	dRef, _, _, _ := newPairHeadroom(t, 25, 75, 29, SliderDisabled(true))
	gDL := expectedBubble(t, dRoot, "25", 0.25)
	gDH := expectedBubble(t, dRoot, "75", 0.75)
	assertBubbleGlyphs(t, dMain.Image(), gDL, "disabled-resident-low")
	assertBubbleGlyphs(t, dMain.Image(), gDH, "disabled-resident-high")
	dMain.PressButton(pairPoint(dRoot, 0.25), 0, 1)
	dMain.FingerMove(pairPoint(dRoot, 0.70))
	dMain.FingerUp(pairPoint(dRoot, 0.70))
	if dLo.Get() != 25 || dHi.Get() != 75 {
		t.Fatalf("禁用+resident 拖动不应改值: %v/%v", dLo.Get(), dHi.Get())
	}
	assertBubbleGlyphs(t, dMain.Image(), gDL, "disabled-resident-low-after-drag")
	assertBubbleGlyphs(t, dMain.Image(), gDH, "disabled-resident-high-after-drag")
	_ = dRef

	// --- disabled without resident: no bubble at all ---
	dnMain, _, _, dnRoot := newPairHeadroom(t, 25, 75, 29, SliderDisabled(true), SliderPopover(true))
	dnRef, _, _, _ := newPairHeadroom(t, 25, 75, 29, SliderDisabled(true))
	if !pixelsEqual(dnMain.Image(), dnRef.Image()) {
		t.Fatal("禁用+非 resident popover 不应显示气泡，整图应与无 popover 禁用一致")
	}
	if scanBox(dnMain.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: dnRoot.Y}, isDarkBubble).n != 0 {
		t.Fatal("禁用+非 resident 不应出现深色气泡")
	}

	// --- format applies to both resident bubbles ---
	fmtFn := func(v float64) string { return fmt.Sprintf("%.1f pts", v) }
	fMain, _, _, fRoot := newPairHeadroom(t, 25, 75, 29, SliderPopover(true), SliderResidentPopover(true), SliderPopoverFormat(fmtFn))
	fRef, _, _, _ := newPairHeadroom(t, 25, 75, 29)
	fL := expectedBubble(t, fRoot, "25.0 pts", 0.25)
	fH := expectedBubble(t, fRoot, "75.0 pts", 0.75)
	assertBubbleGlyphs(t, fMain.Image(), fL, "resident-format-low")
	assertBubbleGlyphs(t, fMain.Image(), fH, "resident-format-high")
	df := diffBox(fMain.Image(), fRef.Image())
	if df.x0 > int(fL.rect.X)+3 || df.x1 < int(fH.rect.X+fH.rect.W)-3 {
		t.Fatalf("格式化后的两常驻气泡应各自更宽: diff=[%d,%d] want=[%.1f,%.1f]",
			df.x0, df.x1, fL.rect.X, fH.rect.X+fH.rect.W)
	}
	if fMain.Timers() != 0 {
		t.Fatal("resident+format 不应创建 timer")
	}
}

// When the two thumbs coincide (low==high) a press on their shared hit area is
// deferred: the first horizontal move direction picks the thumb (right -> high,
// left -> low), while a click without movement picks the top high thumb without
// changing values and still fires OnAfterChange once. Track clicks outside the
// thumbs tie to the low thumb (hard clamp can make a right-side track click a
// no-op). Near neighbours with overlapping hit boxes choose the nearer centre,
// ties to low.
func TestUIUXMobileSliderPairOverlapAndNearNeighbor(t *testing.T) {
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 29}

	t.Run("coincident-click-picks-top-high", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 50, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		info := sliderPairInfo(t, tt, "范围")
		if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 0.5).X) ||
			!nearPairX(float64(info[1].Bounds.X+16), pairPoint(root, 0.5).X) {
			t.Fatalf("重合两柄应在同一点: %+v", info)
		}
		p := pairPoint(root, 0.5)
		tt.PressButton(p, 0, 1)
		tt.Frame()
		if lo.Get() != 50 || hi.Get() != 50 || changes != 0 || after != 0 {
			t.Fatalf("按下重合区未移动：不应改值/回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
		if f0, f1 := pairFocused(t, tt, "范围"); f0 || !f1 {
			t.Fatalf("重合点击应取上层高柄并获得焦点: low=%v high=%v", f0, f1)
		}
		tt.ReleaseButton(p, 0)
		if lo.Get() != 50 || hi.Get() != 50 || changes != 0 || after != 1 {
			t.Fatalf("重合点击释放：after 应恰一次、值不变: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
	})

	t.Run("coincident-drag-right-moves-high", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 50, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		p := pairPoint(root, 0.5)
		tt.PressButton(p, 0, 1)
		tt.FingerMove(pairPoint(root, 0.7))
		if lo.Get() != 50 || hi.Get() != 70 || changes != 1 || after != 0 {
			t.Fatalf("重合区向右拖应解锁高柄: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
		if f0, f1 := pairFocused(t, tt, "范围"); f0 || !f1 {
			t.Fatalf("向右解锁应聚焦高柄: low=%v high=%v", f0, f1)
		}
		tt.FingerUp(pairPoint(root, 0.7))
		if after != 1 {
			t.Fatalf("释放 after=%d want=1", after)
		}
	})

	t.Run("coincident-drag-left-moves-low", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 50, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		p := pairPoint(root, 0.5)
		tt.PressButton(p, 0, 1)
		tt.FingerMove(pairPoint(root, 0.3))
		if lo.Get() != 30 || hi.Get() != 50 || changes != 1 || after != 0 {
			t.Fatalf("重合区向左拖应解锁低柄: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
		if f0, f1 := pairFocused(t, tt, "范围"); !f0 || f1 {
			t.Fatalf("向左解锁应聚焦低柄: low=%v high=%v", f0, f1)
		}
		tt.FingerUp(pairPoint(root, 0.3))
		if after != 1 {
			t.Fatalf("释放 after=%d want=1", after)
		}
	})

	t.Run("coincident-track-click-tie-left", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 50, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		tt.ClickAt(pairPoint(root, 0.3))
		if lo.Get() != 30 || hi.Get() != 50 || changes != 1 || after != 1 {
			t.Fatalf("重合时轨道点左侧：等距选低柄→30: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
	})

	t.Run("coincident-track-click-tie-right-noop", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 50, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		tt.ClickAt(pairPoint(root, 0.7))
		if lo.Get() != 50 || hi.Get() != 50 || changes != 0 || after != 1 {
			t.Fatalf("重合时轨道点右侧：等距选低柄但硬钳制使其不变、after 一次: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
		}
	})

	t.Run("near-neighbor-overlap-tie-low", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 40, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		// Centres at 40% (122.8) and 50% (150); press at the midpoint (45%,
		// 136.4) is inside both 32-wide hit boxes and equidistant -> low.
		pMid := pairPoint(root, 0.45)
		tt.PressButton(pMid, 0, 1)
		if lo.Get() != 45 || hi.Get() != 50 || changes != 1 {
			t.Fatalf("近邻命中盒重叠的正中点应选低柄→45: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
		}
		if f0, f1 := pairFocused(t, tt, "范围"); !f0 || f1 {
			t.Fatalf("中点按下应聚焦低柄: low=%v high=%v", f0, f1)
		}
		tt.FingerMove(pairPoint(root, 0.57)) // target 55, clamped to high=50
		if lo.Get() != 50 || hi.Get() != 50 || changes != 2 {
			t.Fatalf("低柄拖动应夹到高柄 50: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
		}
		tt.FingerUp(pairPoint(root, 0.57))
		if after != 1 {
			t.Fatalf("释放 after=%d want=1", after)
		}
	})

	t.Run("near-neighbor-high-only-hit", func(t *testing.T) {
		changes, after := 0, 0
		tt, lo, hi := newPairT(t, 40, 50, 300, 60, SliderRange(0, 100), SliderStep(5),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
		pHigh := pairPoint(root, 0.5) // x=150: only high's box (low centre 122.8)
		tt.PressButton(pHigh, 0, 1)
		if f0, f1 := pairFocused(t, tt, "范围"); f0 || !f1 {
			t.Fatalf("只命中高柄时应聚焦高柄: low=%v high=%v", f0, f1)
		}
		if lo.Get() != 40 || hi.Get() != 50 || changes != 0 {
			t.Fatalf("按下高柄中心不改值: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
		}
		tt.FingerMove(pairPoint(root, 0.7))
		if lo.Get() != 40 || hi.Get() != 70 || changes != 1 {
			t.Fatalf("拖动高柄应到 70、低柄保持 40: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
		}
		tt.FingerUp(pairPoint(root, 0.7))
		if after != 1 {
			t.Fatalf("释放 after=%d want=1", after)
		}
	})
}

// sliderTestSquareSVG is a 12×12 (inside a 16×16 viewBox) currentColor square:
// its pixels are easy to count exactly and clearly differ from the default bars.
const sliderTestSquareSVG = `<svg viewBox="0 0 16 16" xmlns="http://www.w3.org/2000/svg"><rect x="2" y="2" width="12" height="12" fill="currentColor" fill-rule="evenodd"/></svg>`

// SliderIcon(svg) replaces the default three bars in both Slider paths and both
// SliderPair thumbs: the SVG is painted at 16×16 centred inside the 28px white
// thumb with the fill color (0.4 alpha disabled), stays inside the thumb, uses
// SliderFillColor, and empty/invalid input falls back to the exact old default.
func TestUIUXMobileSliderPairIcon(t *testing.T) {
	light := Light()
	red := s.RGB(255, 0, 0)
	thumbAt := func(cx float32) ui.Rect {
		return ui.Rect{X: cx - 14, Y: 0, W: 28, H: 29}
	}

	t.Run("single-custom", func(t *testing.T) {
		mk := func(icon string) *ui.Tester {
			sig := ui.NewSignal(50.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("图标"), SliderIcon(icon))
			}, 300, 60)
			tt.Frame()
			tt.Frame()
			t.Cleanup(tt.Close)
			return tt
		}
		def, custom := mk(""), mk(sliderTestSquareSVG)
		d := diffBox(def.Image(), custom.Image())
		if d.n == 0 {
			t.Fatal("自定义 SliderIcon 应替换默认三竖条")
		}
		if n := diffPixelsOutside(def.Image(), custom.Image(), thumbAt(150)); n != 0 {
			t.Fatalf("自定义单柄图标差异应只在 thumb 内: outside=%d", n)
		}
		if countExact(custom.Image(), thumbAt(150), light.Primary) == 0 {
			t.Fatal("自定义图标应使用默认填充色 Primary 绘制")
		}
		if countExact(custom.Image(), thumbAt(150), light.Primary) <= countExact(def.Image(), thumbAt(150), light.Primary) {
			t.Fatal("自定义方块图标的实色像素应多于默认三竖条（证明图形确实替换）")
		}
	})

	t.Run("single-marks-custom", func(t *testing.T) {
		mk := func(icon string) *ui.Tester {
			sig := ui.NewSignal(25.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(0, 100), SliderStep(10), SliderMarks(map[float64]string{0: "0", 50: "50", 100: "100"}),
					SliderAriaLabel("图标标注"), SliderIcon(icon))
			}, 300, 90)
			tt.Frame()
			tt.Frame()
			t.Cleanup(tt.Close)
			return tt
		}
		def, custom, invalid := mk(""), mk(sliderTestSquareSVG), mk("not svg")
		if !pixelsEqual(def.Image(), invalid.Image()) {
			t.Fatal("marks 路径非法 SliderIcon 应回落旧整图")
		}
		if pixelsEqual(def.Image(), custom.Image()) {
			t.Fatal("marks 路径自定义 SliderIcon 应有可见差异")
		}
		if n := diffPixelsOutside(def.Image(), custom.Image(), thumbAt(82)); n != 0 {
			t.Fatalf("marks 路径图标差异应只在 25%% 处 thumb 内: outside=%d", n)
		}
		if countExact(custom.Image(), thumbAt(82), light.Primary) == 0 {
			t.Fatal("marks 路径自定义图标应为 Primary")
		}
		if r, ok := custom.Find("图标标注"); !ok || r.H != 50 {
			t.Fatalf("marks+icon 高度应保持 50: r=%+v ok=%v", r, ok)
		}
	})

	t.Run("single-fill-color-custom", func(t *testing.T) {
		sig := ui.NewSignal(50.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Slider(sig, SliderRange(0, 100), SliderStep(5), SliderFillColor(red), SliderAriaLabel("图标填色"),
				SliderIcon(sliderTestSquareSVG))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !exactPixel(tt.Image(), 150, 14, red) {
			t.Fatal("填充应为红色")
		}
		if countExact(tt.Image(), thumbAt(150), red) == 0 {
			t.Fatal("自定义图标应跟随 SliderFillColor(red)")
		}
		if n := pairCountColor(tt, light.Primary); n != 0 {
			t.Fatalf("自定义图标+填色后不应残留精确 Primary: %d", n)
		}
	})

	t.Run("pair-custom-both-and-disabled", func(t *testing.T) {
		mkPair := func(icon string, disabled bool) *ui.Tester {
			low, high := ui.NewSignal(25.0), ui.NewSignal(75.0)
			tt := ui.NewTester(func() {
				Apply(Light())
				SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
					SliderDisabled(disabled), SliderIcon(icon))
			}, 300, 60)
			tt.Frame()
			tt.Frame()
			t.Cleanup(tt.Close)
			return tt
		}
		def, custom := mkPair("", false), mkPair(sliderTestSquareSVG, false)
		lowRect, highRect := thumbAt(82), thumbAt(218)
		d := diffBox(def.Image(), custom.Image())
		if d.n == 0 {
			t.Fatal("SliderPair 自定义 SliderIcon 应替换两柄默认图标")
		}
		if n := diffPixelsOutside(def.Image(), custom.Image(), lowRect, highRect); n != 0 {
			t.Fatalf("SliderPair 图标差异应只在两 thumb 内: outside=%d", n)
		}
		if countExact(custom.Image(), lowRect, light.Primary) == 0 || countExact(custom.Image(), highRect, light.Primary) == 0 {
			t.Fatal("两柄都应绘制自定义 Primary 图标")
		}

		defD, customD := mkPair("", true), mkPair(sliderTestSquareSVG, true)
		if pixelsEqual(defD.Image(), customD.Image()) {
			t.Fatal("禁用自定义图标应不同于禁用默认图标")
		}
		if n := diffPixelsOutside(defD.Image(), customD.Image(), lowRect, highRect); n != 0 {
			t.Fatalf("禁用图标差异应只在两 thumb 内: outside=%d", n)
		}
		if n := countExact(customD.Image(), ui.Rect{X: 0, Y: 0, W: 300, H: 60}, light.Primary); n != 0 {
			t.Fatalf("禁用自定义图标不应有未淡化 Primary: %d", n)
		}
		if n := countExact(customD.Image(), lowRect, light.Primary); n != 0 {
			t.Fatalf("禁用自定义图标在低柄内也不应有未淡化 Primary: %d", n)
		}
	})

	t.Run("pair-fill-color-custom", func(t *testing.T) {
		low, high := ui.NewSignal(25.0), ui.NewSignal(75.0)
		tt := ui.NewTester(func() {
			Apply(Light())
			SliderPair(low, high, SliderRange(0, 100), SliderStep(5), SliderFillColor(red), SliderAriaLabel("范围"),
				SliderIcon(sliderTestSquareSVG))
		}, 300, 60)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !exactPixel(tt.Image(), 150, 14, red) {
			t.Fatal("Pair 填充应为红色")
		}
		if countExact(tt.Image(), thumbAt(82), red) == 0 || countExact(tt.Image(), thumbAt(218), red) == 0 {
			t.Fatal("Pair 两柄自定义图标应跟随 SliderFillColor(red)")
		}
		if n := pairCountColor(tt, light.Primary); n != 0 {
			t.Fatalf("Pair 自定义图标+填色后不应残留精确 Primary: %d", n)
		}
	})
}

// Disabled SliderPair: both RoleSlider nodes are Disabled and not Focusable, Tab
// and Focus do nothing, pointer/keyboard cannot change values or fire callbacks;
// program Set still updates Now, thumb geometry and the dimmed fill/marks; marks
// height stays 50.
func TestUIUXMobileSliderPairDisabledProgramSetAndA11y(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	lo, hi := ui.NewSignal(25.0), ui.NewSignal(75.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderTicks(true),
			SliderMarks(map[float64]string{0: "0", 25: "25", 50: "50", 75: "75", 100: "100"}),
			SliderDisabled(true), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 100)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	root := ui.Rect{X: 0, Y: 0, W: 300, H: 50}
	info := sliderPairInfo(t, tt, "范围")
	for k, a := range info {
		if !a.Disabled || a.Focusable {
			t.Fatalf("禁用 thumb %d 应为 Disabled 且不可聚焦: %+v", k, a)
		}
		if a.Now != []float64{25, 75}[k] {
			t.Fatalf("禁用初始 Now 错误: %+v", a)
		}
	}
	if err := tt.Focus("范围"); err == nil {
		t.Fatal("禁用 SliderPair 的 Focus 应失败（不可聚焦）")
	}
	tt.Key(0, ui.KeyTab)
	if f0, f1 := pairFocused(t, tt, "范围"); f0 || f1 {
		t.Fatalf("禁用时 Tab 不应聚焦任一柄: low=%v high=%v", f0, f1)
	}

	// Pointer cannot change values or fire callbacks (track click + drags).
	tt.PressButton(pairPoint(root, 0.25), 0, 1)
	tt.FingerMove(pairPoint(root, 0.60))
	tt.FingerUp(pairPoint(root, 0.60))
	tt.ClickAt(pairPoint(root, 0.50))
	if lo.Get() != 25 || hi.Get() != 75 || changes != 0 || after != 0 {
		t.Fatalf("禁用指针/拖动/点击不应改值或回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	if got := lowestInkRow(tt.Image()); got < 36 || got > 50 {
		t.Fatalf("禁用 marks 应仍保留 36..50 行: lowest=%d", got)
	}

	// Program Set still updates Now, geometry and drawing while disabled.
	lo.Set(60)
	hi.Set(90)
	tt.Frame()
	tt.Frame()
	if lo.Get() != 60 || hi.Get() != 90 || changes != 0 || after != 0 {
		t.Fatalf("禁用程序 Set 应生效但不回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	info = sliderPairInfo(t, tt, "范围")
	if info[0].Now != 60 || info[1].Now != 90 || !info[0].Disabled || !info[1].Disabled {
		t.Fatalf("禁用程序 Set 后 Now 应跟随: %+v", info)
	}
	if !nearPairX(float64(info[0].Bounds.X+16), pairPoint(root, 0.6).X) ||
		!nearPairX(float64(info[1].Bounds.X+16), pairPoint(root, 0.9).X) {
		t.Fatalf("禁用程序 Set 后 thumb 几何应更新: %+v", info)
	}
	if scanBox(tt.Image(), ui.Rect{X: 195, Y: 13, W: 40, H: 3}, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("禁用填充 60..90 仍应可见（淡化）")
	}
	whole := ui.Rect{X: 0, Y: 0, W: 300, H: 100}
	if n := countExact(tt.Image(), whole, light.Primary); n != 0 {
		t.Fatalf("禁用不应残留未淡化 Primary: %d", n)
	}
	if n := countExact(tt.Image(), whole, light.Text); n != 0 {
		t.Fatalf("禁用不应残留未淡化 Text: %d", n)
	}
	if scanBox(tt.Image(), ui.Rect{X: 0, Y: 36, W: 300, H: 14}, func(p color.RGBA) bool { return !isWhite(p) }).n == 0 {
		t.Fatal("禁用 marks 仍应按 0.4 可见")
	}
	// Pointer after program Set still cannot change anything.
	tt.PressButton(pairPoint(root, 0.60), 0, 1)
	tt.FingerMove(pairPoint(root, 0.70))
	tt.FingerUp(pairPoint(root, 0.70))
	if lo.Get() != 60 || hi.Get() != 90 || changes != 0 || after != 0 {
		t.Fatalf("禁用程序 Set 后拖动仍不应改值/回调: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
}

// Single Slider with valid marks supports PageUp/PageDown (Round 10 follow-up):
// the large step mirrors ui.SliderBase (range/10, aligned to step when step>0;
// step<=0 protected), mapped onto directional marks candidates; the keys are
// consumed even when no mark is reachable; modifiers are ignored; the old
// no-marks SliderBase path keeps its Page keys.
func TestUIUXMobileSliderMarksPageKeys(t *testing.T) {
	hasKey := func(keys []ui.Key, want ui.Key) bool {
		for _, k := range keys {
			if k == want {
				return true
			}
		}
		return false
	}
	// newWrapped wraps Slider in a non-focusable Box with an OnKey observer: an
	// unhandled key bubbles to it, a handled Page key does not.
	newWrapped := func(t *testing.T, label string, sig *ui.Signal[float64], opts ...SliderOption) (*ui.Tester, *[]ui.Key) {
		t.Helper()
		var got []ui.Key
		all := append([]SliderOption{SliderAriaLabel(label)}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			parent := ui.Box().OnKey(func(k ui.KeyEvent) bool {
				got = append(got, k.Key)
				return false
			})
			parent.Children(func() { Slider(sig, all...) })
		}, 300, 90)
		tt.Frame()
		tt.Frame()
		t.Cleanup(tt.Close)
		return tt, &got
	}

	// --- marks{25,75}, step 10 ---
	sig := ui.NewSignal(50.0)
	changes := 0
	tt, got := newWrapped(t, "分页标注", sig, SliderRange(0, 100), SliderStep(10),
		SliderMarks(map[float64]string{25: "25", 75: "75"}),
		SliderOnChange(func() { changes++ }))
	if err := tt.Focus("分页标注"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Key(0, ui.KeyPageUp) // 50+10=60 -> first mark >=60 = 75
	if sig.Get() != 75 || changes != 1 {
		t.Fatalf("50 PageUp 应到 75: %v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp) // at last mark: no candidate, still consumed
	if sig.Get() != 75 || changes != 1 {
		t.Fatalf("75 PageUp 应停住且不回调: %v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown) // 75-10=65 -> last mark <=65 = 25
	if sig.Get() != 25 || changes != 2 {
		t.Fatalf("75 PageDown 应到 25: %v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if sig.Get() != 25 || changes != 2 {
		t.Fatalf("25 PageDown 应停住: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(42)
	tt.Frame()
	tt.Key(0, ui.KeyPageUp) // 42+10=52 -> 75
	if sig.Get() != 75 || changes != 3 {
		t.Fatalf("42 PageUp 应到 75: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(42)
	tt.Frame()
	tt.Key(0, ui.KeyPageDown) // 42-10=32 -> 25
	if sig.Get() != 25 || changes != 4 {
		t.Fatalf("42 PageDown 应到 25: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(90)
	tt.Frame()
	tt.Key(0, ui.KeyPageDown) // 90-10=80 -> last mark <=80 = 75
	if sig.Get() != 75 || changes != 5 {
		t.Fatalf("90 PageDown 应到 75: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(10)
	tt.Frame()
	tt.Key(0, ui.KeyPageUp) // 10+10=20 -> 25
	if sig.Get() != 25 || changes != 6 {
		t.Fatalf("10 PageUp 应到 25: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(10)
	tt.Frame()
	tt.Key(0, ui.KeyPageDown) // no lower mark: stays and consumed
	if sig.Get() != 10 || changes != 6 {
		t.Fatalf("10 PageDown 无方向候选应停住: %v changes=%d", sig.Get(), changes)
	}
	sig.Set(90)
	tt.Frame()
	tt.Key(0, ui.KeyPageUp) // no upper mark: stays and consumed
	if sig.Get() != 90 || changes != 6 {
		t.Fatalf("90 PageUp 无方向候选应停住: %v changes=%d", sig.Get(), changes)
	}
	if len(*got) != 0 {
		t.Fatalf("marks 的 Page 键即使未改值也应被消费（不应冒泡到父 OnKey）: got=%v", *got)
	}

	// Shift+PageUp is not handled (modifier): it bubbles to the parent and
	// changes nothing.
	before, beforeChanges := sig.Get(), changes
	tt.Key(ui.Shift, ui.KeyPageUp)
	if sig.Get() != before || changes != beforeChanges {
		t.Fatalf("带修饰键的 PageUp 不应处理: %v changes=%d", sig.Get(), changes)
	}
	if !hasKey(*got, ui.KeyPageUp) {
		t.Fatalf("带修饰键的 PageUp 应冒泡到父 OnKey（未被 marks 处理器消费）: got=%v", *got)
	}

	// --- step=0: marks Page still uses large=range/10; defaults hold ---
	sig0 := ui.NewSignal(10.0)
	changes0 := 0
	tt0, got0 := newWrapped(t, "零步标注", sig0, SliderRange(0, 100), SliderStep(0),
		SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderOnChange(func() { changes0++ }))
	if err := tt0.Focus("零步标注"); err != nil {
		t.Fatal(err)
	}
	tt0.Key(0, ui.KeyPageUp)   // 10+10 -> 25
	tt0.Key(0, ui.KeyPageUp)   // 25+10=35 -> 75
	tt0.Key(0, ui.KeyPageDown) // 75-10=65 -> 25
	if sig0.Get() != 25 || changes0 != 3 || len(*got0) != 0 {
		t.Fatalf("step=0 marks Page 应 10→25→75→25 且消费按键: v=%v changes=%d got=%v", sig0.Get(), changes0, *got0)
	}

	// --- step=100: large aligned to step (max(100, round(10/100)*100)=100) ---
	sig1 := ui.NewSignal(10.0)
	changes1 := 0
	tt1, got1 := newWrapped(t, "大步标注", sig1, SliderRange(0, 100), SliderStep(100),
		SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderOnChange(func() { changes1++ }))
	if err := tt1.Focus("大步标注"); err != nil {
		t.Fatal(err)
	}
	tt1.Key(0, ui.KeyPageUp) // 10+100=110 -> past last mark -> 75
	if sig1.Get() != 75 || changes1 != 1 {
		t.Fatalf("step=100 PageUp 应从 10 到末 mark 75: %v changes=%d", sig1.Get(), changes1)
	}
	sig1.Set(75)
	tt1.Frame()
	tt1.Key(0, ui.KeyPageDown) // 75-100=-25 -> first mark 25
	if sig1.Get() != 25 || changes1 != 2 {
		t.Fatalf("step=100 PageDown 应从 75 到首 mark 25: %v changes=%d", sig1.Get(), changes1)
	}
	if len(*got1) != 0 {
		t.Fatalf("step=100 Page 键应被消费: got=%v", *got1)
	}

	// --- single mark ---
	sigS := ui.NewSignal(10.0)
	changesS := 0
	ttS, gotS := newWrapped(t, "单标注分页", sigS, SliderRange(0, 100), SliderStep(10),
		SliderMarks(map[float64]string{25: "25"}), SliderOnChange(func() { changesS++ }))
	if err := ttS.Focus("单标注分页"); err != nil {
		t.Fatal(err)
	}
	ttS.Key(0, ui.KeyPageUp) // 10 -> 25
	if sigS.Get() != 25 || changesS != 1 {
		t.Fatalf("单 mark PageUp 应从 10 到 25: %v changes=%d", sigS.Get(), changesS)
	}
	ttS.Key(0, ui.KeyPageUp)
	ttS.Key(0, ui.KeyPageDown)
	ttS.Key(0, ui.KeyPageUp)
	if sigS.Get() != 25 || changesS != 1 {
		t.Fatalf("单 mark 在 25 时 Page 键应停住: %v changes=%d", sigS.Get(), changesS)
	}
	sigS.Set(40)
	ttS.Frame()
	ttS.Key(0, ui.KeyPageDown) // 40-10=30 -> 25
	if sigS.Get() != 25 || changesS != 2 {
		t.Fatalf("单 mark 从 40 PageDown 应到 25: %v changes=%d", sigS.Get(), changesS)
	}
	if len(*gotS) != 0 {
		t.Fatalf("单 mark Page 键应被消费: got=%v", *gotS)
	}

	// --- old no-marks SliderBase path keeps its Page behavior ---
	sigO := ui.NewSignal(50.0)
	changesO := 0
	ttO, gotO := newWrapped(t, "旧路分页", sigO, SliderRange(0, 100), SliderStep(10),
		SliderOnChange(func() { changesO++ }))
	if err := ttO.Focus("旧路分页"); err != nil {
		t.Fatal(err)
	}
	ttO.Key(0, ui.KeyPageUp) // +10 -> 60
	if sigO.Get() != 60 || changesO != 1 {
		t.Fatalf("无 marks 旧路径 PageUp 应 +10 到 60: %v changes=%d", sigO.Get(), changesO)
	}
	ttO.Key(0, ui.KeyPageDown) // 60 -> 50
	if sigO.Get() != 50 || changesO != 2 {
		t.Fatalf("无 marks 旧路径 PageDown 应回 50: %v changes=%d", sigO.Get(), changesO)
	}
	sigO.Set(100)
	ttO.Frame()
	ttO.Key(0, ui.KeyPageUp) // clamped at 100, still consumed
	if sigO.Get() != 100 || changesO != 2 {
		t.Fatalf("旧路径在 hi 的 PageUp 应停住: %v changes=%d", sigO.Get(), changesO)
	}
	if len(*gotO) != 0 {
		t.Fatalf("无 marks 旧路径的 PageUp 应被 SliderBase 消费: got=%v", *gotO)
	}

	// --- disabled marks: not focusable, no value change ---
	sigD := ui.NewSignal(50.0)
	ttD, _ := newWrapped(t, "禁用分页", sigD, SliderRange(0, 100), SliderStep(10),
		SliderMarks(map[float64]string{25: "25", 75: "75"}), SliderDisabled(true))
	// MyGo's single Slider keeps its Focusable call and lets Disabled block
	// focus; Focus() may return nil but must not actually focus it.
	_ = ttD.Focus("禁用分页")
	if ttD.Focused("禁用分页") {
		t.Fatal("禁用 marks 滑块不应获得焦点")
	}
	if sigD.Get() != 50 {
		t.Fatalf("禁用 marks 不应改值: %v", sigD.Get())
	}
	if info, ok := ttD.AccessByRole(ui.RoleSlider, "禁用分页"); !ok || !info.Disabled || info.Focusable {
		t.Fatalf("禁用 marks 读屏应为 Disabled/不可聚焦: ok=%v info=%+v", ok, info)
	}
}

// Both thumbs are independently keyboard-operable: each uses its own allowed
// range (hard-clamped by the other thumb), arrows/Home/End/PageUp/PageDown move
// the focused thumb only, step snapping matches SliderBase, keyboard never
// fires OnAfterChange and modifiers are ignored.
func TestUIUXMobileSliderPairKeyboardBothThumbs(t *testing.T) {
	changes, after := 0, 0
	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		SliderPair(lo, hi, SliderRange(0, 100), SliderStep(5), SliderAriaLabel("范围"),
			SliderOnChange(func() { changes++ }), SliderOnAfterChange(func() { after++ }))
	}, 300, 60)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("范围"); err != nil {
		t.Fatalf("聚焦低柄失败: %v", err)
	}

	// low: arrows ±step, Up/Down aliases, Page ±large(10), Home lo, End high.
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if lo.Get() != 20 || hi.Get() != 80 || changes != 4 || after != 0 {
		t.Fatalf("低柄方向键应 +5/-5 后回 20: %v/%v changes=%d after=%d", lo.Get(), hi.Get(), changes, after)
	}
	tt.Key(0, ui.KeyPageUp)
	if lo.Get() != 30 || changes != 5 {
		t.Fatalf("低柄 PageUp 应 +10 到 30: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if lo.Get() != 20 || changes != 6 {
		t.Fatalf("低柄 PageDown 应回 20: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyHome)
	if lo.Get() != 0 || changes != 7 {
		t.Fatalf("低柄 Home 应到 lo=0: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if lo.Get() != 80 || hi.Get() != 80 || changes != 8 {
		t.Fatalf("低柄 End 应到高柄值 80（夹在高柄）: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyRight)
	if lo.Get() != 80 || changes != 8 {
		t.Fatalf("低柄到高柄后 Right 应停住且不回调: %v changes=%d", lo.Get(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	if lo.Get() != 75 || changes != 9 {
		t.Fatalf("低柄 Left 应回 75: %v changes=%d", lo.Get(), changes)
	}
	if after != 0 {
		t.Fatalf("键盘不应触发 OnAfterChange: %d", after)
	}

	// --- high thumb ---
	lo.Set(20)
	hi.Set(80)
	tt.Frame()
	if err := tt.Focus("范围"); err != nil {
		t.Fatalf("重新聚焦失败: %v", err)
	}
	tt.Key(0, ui.KeyTab)
	if lowF, highF := pairFocused(t, tt, "范围"); lowF || !highF {
		t.Fatalf("Tab 应到高柄: low=%v high=%v", lowF, highF)
	}
	ch := changes
	tt.Key(0, ui.KeyRight)
	if hi.Get() != 85 || lo.Get() != 20 || changes != ch+1 {
		t.Fatalf("高柄 Right 应到 85: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyLeft)
	if hi.Get() != 80 || changes != ch+4 {
		t.Fatalf("高柄方向键应回 80: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageUp)
	if hi.Get() != 90 || changes != ch+5 {
		t.Fatalf("高柄 PageUp 应到 90: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if hi.Get() != 80 || changes != ch+6 {
		t.Fatalf("高柄 PageDown 应回 80: %v changes=%d", hi.Get(), changes)
	}
	ch = changes
	tt.Key(0, ui.KeyHome)
	if hi.Get() != 20 || lo.Get() != 20 || changes != ch+1 {
		t.Fatalf("高柄 Home 应夹到低柄值 20: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	if hi.Get() != 100 || lo.Get() != 20 || changes != ch+2 {
		t.Fatalf("高柄 End 应到 hi=100: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyPageUp)
	if hi.Get() != 100 || changes != ch+2 {
		t.Fatalf("高柄在 hi 时 Right/PageUp 应停住: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyPageDown)
	if hi.Get() != 90 || changes != ch+3 {
		t.Fatalf("高柄 PageDown 应到 90: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyHome)
	if hi.Get() != 20 || changes != ch+5 {
		t.Fatalf("高柄 Left→85 再 Home→20 应两次变化: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	if hi.Get() != 20 || changes != ch+5 {
		t.Fatalf("高柄到低柄值后 Left 应停住: %v changes=%d", hi.Get(), changes)
	}
	tt.Key(0, ui.KeyUp)
	if hi.Get() != 25 || changes != ch+6 {
		t.Fatalf("高柄从 20 Up 应到 25: %v changes=%d", hi.Get(), changes)
	}

	// Shift+Right must not be handled: value and callbacks unchanged.
	ch = changes
	tt.Key(ui.Shift, ui.KeyRight)
	if hi.Get() != 25 || lo.Get() != 20 || changes != ch {
		t.Fatalf("带修饰键不应处理: %v/%v changes=%d", lo.Get(), hi.Get(), changes)
	}
	if after != 0 {
		t.Fatalf("整个键盘测试不应触发 after: %d", after)
	}

	// --- step 0: arrows move by range/100 = 1, Page by range/10 = 10 ---
	loZ, hiZ := ui.NewSignal(20.0), ui.NewSignal(80.0)
	ttZ := ui.NewTester(func() {
		Apply(Light())
		SliderPair(loZ, hiZ, SliderRange(0, 100), SliderStep(0), SliderAriaLabel("连续范围"))
	}, 300, 60)
	defer ttZ.Close()
	ttZ.Frame()
	ttZ.Frame()
	if err := ttZ.Focus("连续范围"); err != nil {
		t.Fatalf("聚焦 step0 低柄失败: %v", err)
	}
	ttZ.Key(0, ui.KeyRight)
	if loZ.Get() != 21 {
		t.Fatalf("step=0 时方向键步长应为区间/100=1: %v", loZ.Get())
	}
	ttZ.Key(0, ui.KeyPageUp)
	if loZ.Get() != 31 {
		t.Fatalf("step=0 时 PageUp 应 +10: %v", loZ.Get())
	}
	ttZ.Key(0, ui.KeyPageDown)
	ttZ.Key(0, ui.KeyLeft)
	if loZ.Get() != 20 {
		t.Fatalf("step=0 PageDown/Left 应回 20: %v", loZ.Get())
	}
	ttZ.Key(0, ui.KeyEnd)
	if loZ.Get() != 80 {
		t.Fatalf("step=0 End 应夹到高柄 80: %v", loZ.Get())
	}
}

package antmobile

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---------- helpers ----------

type rgbBox struct {
	x0, y0, x1, y1 int
	n              int
}

func scanBox(img *image.RGBA, area ui.Rect, pred func(color.RGBA) bool) rgbBox {
	b := rgbBox{x0: 1 << 30, y0: 1 << 30, x1: -1, y1: -1}
	x0, y0 := int(math.Floor(float64(area.X))), int(math.Floor(float64(area.Y)))
	x1, y1 := int(math.Ceil(float64(area.X+area.W))), int(math.Ceil(float64(area.Y+area.H)))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			if pred(img.RGBAAt(x, y)) {
				b.n++
				if x < b.x0 {
					b.x0 = x
				}
				if y < b.y0 {
					b.y0 = y
				}
				if x > b.x1 {
					b.x1 = x
				}
				if y > b.y1 {
					b.y1 = y
				}
			}
		}
	}
	return b
}

func diffBox(a, b *image.RGBA) rgbBox {
	out := rgbBox{x0: 1 << 30, y0: 1 << 30, x1: -1, y1: -1}
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				out.n++
				if x < out.x0 {
					out.x0 = x
				}
				if y < out.y0 {
					out.y0 = y
				}
				if x > out.x1 {
					out.x1 = x
				}
				if y > out.y1 {
					out.y1 = y
				}
			}
		}
	}
	return out
}

func pixelsEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	return bytes.Equal(a.Pix, b.Pix)
}

func colorRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: uint8(c.A)}
}

func exactPixel(img *image.RGBA, x, y int, c s.Color) bool {
	return img.RGBAAt(x, y) == colorRGBA(c)
}

func countExact(img *image.RGBA, area ui.Rect, c s.Color) int {
	return scanBox(img, area, func(p color.RGBA) bool { return p == colorRGBA(c) }).n
}

func isWhite(p color.RGBA) bool {
	return p.R == 255 && p.G == 255 && p.B == 255 && p.A == 255
}

// isDarkBubble matches the dark popover fill (rgba(0,0,0,.75) over a light
// background is (64,64,64)) and its antialiased edges, but not white text.
func isDarkBubble(p color.RGBA) bool {
	return p.A >= 250 && p.R < 200 && p.G < 200 && p.B < 200
}

// newLightSliderTester builds a plain Light slider at the window's top-left.
func newLightSliderTester(t *testing.T, w, h float32, value float64, opts ...SliderOption) (*ui.Tester, *ui.Signal[float64]) {
	t.Helper()
	sig := ui.NewSignal(value)
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, opts...)
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt, sig
}

// newHeadroomSlider puts a 100px blank box above the slider so a popover drawn
// above the control is inside the window; it returns the slider's rect (at
// y=100, height 29 unless marks add height).
func newHeadroomSlider(t *testing.T, sig *ui.Signal[float64], opts ...SliderOption) (*ui.Tester, ui.Rect) {
	t.Helper()
	light := Light()
	base := []SliderOption{SliderRange(0, 100), SliderStep(1), SliderAriaLabel("气泡滑块")}
	base = append(base, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Box().Style(s.Height(100), s.Width(300), s.Background(light.Background))
		Slider(sig, base...)
	}, 300, 220)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	r, ok := tt.Find("气泡滑块")
	if !ok {
		t.Fatal("找不到气泡滑块")
	}
	return tt, r
}

// expectedBubble mirrors the documented geometry: text at theme FontSize7
// inside 8/12 padding, min width 32, dark bubble 12px above the thumb top
// (thumb top = track centre - 14) with an 8px arrow below it.
type bubbleGeom struct {
	rect          ui.Rect
	textW, textH  float32
	anchorX, topY float32
}

func expectedBubble(t *testing.T, r ui.Rect, text string, frac float32) bubbleGeom {
	t.Helper()
	tok := Light()
	inner := r.W - 24
	if inner < 1 {
		inner = 1
	}
	line := ui.ShapeText(text, s.Of(s.FontSize(tok.FontSize7), s.MaxLines(1)), inner)
	tw, th := float32(0), tok.FontSize7
	if line != nil {
		tw = line.Width
		if line.Height > 0 {
			th = line.Height
		}
	}
	bw := tw + 24
	if bw < dip32 {
		bw = dip32
	}
	if bw > r.W {
		bw = r.W
	}
	bh := th + 16
	x0, w := r.X+14, r.W-28
	anchorX := x0 + w*clampFinite(frac, 0, 1)
	bx := clampFinite(anchorX-bw/2, r.X, r.X+r.W-bw)
	trackY := r.Y + 5 + 8
	thumbTop := trackY + 3.0/2 - 14
	by := thumbTop - 12 - bh
	return bubbleGeom{rect: ui.Rect{X: bx, Y: by, W: bw, H: bh}, textW: tw, textH: th, anchorX: anchorX, topY: by}
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func markLabelWidth(t *testing.T, text string, trackW float32) float32 {
	t.Helper()
	line := ui.ShapeText(text, s.Of(s.FontSize(Light().FontSize3), s.MaxLines(1)), trackW)
	if line == nil {
		return 0
	}
	return line.Width
}

// markBoxAt scans the mark text row (below the thumb and its shadow) around
// the expected clamped centre and returns non-white pixels.
func markBoxAt(img *image.RGBA, r ui.Rect, centre, halfWidth float32) rgbBox {
	area := ui.Rect{
		X: centre - halfWidth,
		Y: r.Y + 36,
		W: 2 * halfWidth,
		H: 14,
	}
	return scanBox(img, area, func(p color.RGBA) bool { return !isWhite(p) })
}

// legacySliderDraw is a copy of the Slider drawing before marks/popover were
// added (same styles, geometry and tokens). It lets the default-image test
// compare a full render byte for byte against the old implementation.
func legacySliderElement(value *ui.Signal[float64], lo, hi, step float64, ticks bool, fill s.Color) ui.Element {
	tok := Light()
	if fill == (s.Color{}) {
		fill = tok.Primary
	}
	type sliderTick struct {
		value float64
		pos   float32
	}
	var tickList []sliderTick
	if ticks && hi > lo && step > 0 {
		count := math.Floor((hi-lo)/step + 1e-9)
		if count >= 0 && count <= 1000 {
			for i := 0; i <= int(count); i++ {
				v := lo + float64(i)*step
				tickList = append(tickList, sliderTick{value: v, pos: float32((v - lo) / (hi - lo))})
			}
		}
	}
	el := ui.Box().Style(
		s.Height(dip29),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Padding(dip5, dip14),
	)
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		x0 := r.X + 14
		w := r.W - 28
		if w < 0 {
			w = 0
		}
		trackY := r.Y + 5 + 8
		const trackH = float32(3)
		f := float32(0)
		if hi > lo {
			f = float32(math.Max(0, math.Min(1, (value.Peek()-lo)/(hi-lo))))
		}
		p.Fill(ui.Rect{X: x0, Y: trackY, W: w, H: trackH}, tok.FillContent, 3)
		fillW := w * f
		if fillW > 0 {
			p.Fill(ui.Rect{X: x0, Y: trackY, W: fillW, H: trackH}, fill, 3)
		}
		for _, tk := range tickList {
			tcx := x0 + w*tk.pos
			tr := ui.Rect{X: tcx - 3.5, Y: trackY + trackH/2 - 3.5, W: 7, H: 7}
			tc := tok.FillContent
			if tk.value <= value.Peek() {
				tc = fill
			}
			p.Fill(tr, tc, 3.5)
		}
		cx := x0 + w*f
		cy := trackY + trackH/2
		thumb := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
		p.Shadow(thumb, 14, 0, 2, 5, 0, overlayBlack(0.12))
		p.Fill(thumb, tok.TextLightSolid, 14)
		ix, iy := cx-6, cy-6
		p.Fill(ui.Rect{X: ix + 5, Y: iy, W: 2, H: 12}, fill, 1)
		p.Fill(ui.Rect{X: ix, Y: iy + 2, W: 2, H: 8}, fill, 1)
		p.Fill(ui.Rect{X: ix + 10, Y: iy + 2, W: 2, H: 8}, fill, 1)
	})
	return el
}

// ---------- tests ----------

// Default image (no marks, no popover) must stay byte-identical to the old
// Slider drawing; explicit-off options and zero valid marks change nothing.
func TestUIUXMobileSliderMarksDefaultUnchanged(t *testing.T) {
	red := s.RGB(255, 0, 0)
	cases := []struct {
		name                string
		value, lo, hi, step float64
		ticks               bool
		fill                s.Color
	}{
		{"plain", 10, 0, 20, 5, false, s.Color{}},
		{"ticks", 10, 0, 20, 5, true, s.Color{}},
		{"decimal-fill", 7.5, 0, 10, 2.5, true, red},
		{"filled", 20, 0, 20, 5, true, red},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sig := ui.NewSignal(tc.value)
			tt := ui.NewTester(func() {
				Apply(Light())
				Slider(sig, SliderRange(tc.lo, tc.hi), SliderStep(tc.step), SliderAriaLabel("滑块"),
					SliderTicks(tc.ticks), SliderFillColor(tc.fill))
			}, 300, 60)
			defer tt.Close()
			legacy := ui.NewTester(func() {
				Apply(Light())
				legacySliderElement(sig, tc.lo, tc.hi, tc.step, tc.ticks, tc.fill)
			}, 300, 60)
			defer legacy.Close()
			tt.Frame()
			tt.Frame()
			legacy.Frame()
			legacy.Frame()
			if !pixelsEqual(tt.Image(), legacy.Image()) {
				t.Fatalf("默认/仅旧选项的 Slider 整图应与改动前逐像素一致")
			}
			r, ok := tt.Find("滑块")
			if !ok || r.H != 29 {
				t.Fatalf("无 marks 时应保持旧高度 29: r=%+v ok=%v", r, ok)
			}
		})
	}

	plain, _ := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("滑块"))
	off, _ := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("滑块"),
		SliderMarks(nil), SliderPopover(false), SliderResidentPopover(false), SliderPopoverFormat(nil))
	if !pixelsEqual(plain.Image(), off.Image()) {
		t.Fatal("显式关闭 marks/popover 应与未传默认整图逐像素一致")
	}
	empty, _ := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("滑块"),
		SliderMarks(map[float64]string{}))
	if !pixelsEqual(plain.Image(), empty.Image()) {
		t.Fatal("空 marks map 不应改变整图")
	}
	invalid, _ := newLightSliderTester(t, 300, 60, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("滑块"),
		SliderMarks(map[float64]string{-1: "below", 25: "above", math.NaN(): "nan", math.Inf(1): "pos", math.Inf(-1): "neg", 10: ""}))
	if !pixelsEqual(plain.Image(), invalid.Image()) {
		t.Fatal("区间外/NaN/±Inf/空文案的 marks 不应产生任何绘制")
	}
	if r, _ := invalid.Find("滑块"); r.H != 29 {
		t.Fatalf("0 个有效 marks 不应增高: r=%+v", r)
	}
}

// Marks sit on a proportional line below the track, are clamped inside the
// track, and use fill color for active marks and theme Text for inactive ones.
func TestUIUXMobileSliderMarksLayoutAndActiveColor(t *testing.T) {
	light := Light()
	labels := map[float64]string{0: "0", 25: "25", 50: "50", 75: "75", 100: "100"}
	tt, sig := newLightSliderTester(t, 300, 90, 50, SliderRange(0, 100), SliderStep(1), SliderAriaLabel("刻度标注"),
		SliderMarks(labels))
	r, ok := tt.Find("刻度标注")
	if !ok || r.H != 50 || r.W != 300 {
		t.Fatalf("含 marks 的控件应为 300×50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	// Old track/fill/thumb geometry is unchanged; marks only add below it.
	if !exactPixel(tt.Image(), 30, int(r.Y+14), light.Primary) {
		t.Fatalf("填充轨道应为 Primary: p=%+v", tt.Image().RGBAAt(30, int(r.Y+14)))
	}
	if !exactPixel(tt.Image(), 250, int(r.Y+14), light.FillContent) {
		t.Fatalf("未填充轨道应为 FillContent: p=%+v", tt.Image().RGBAAt(250, int(r.Y+14)))
	}
	row := ui.Rect{X: 0, Y: r.Y + 36, W: r.W, H: 14}
	if countExact(tt.Image(), row, light.Primary) == 0 || countExact(tt.Image(), row, light.Text) == 0 {
		t.Fatalf("mark 行应同时含激活 Primary 与非激活 Text 像素: primary=%d text=%d",
			countExact(tt.Image(), row, light.Primary), countExact(tt.Image(), row, light.Text))
	}
	checkMarks := func(tag string, active map[float64]bool) {
		t.Helper()
		img := tt.Image()
		for v, text := range labels {
			tw := markLabelWidth(t, text, w)
			frac := float32(v / 100)
			cx := x0 + w*frac
			left := clampFinite(cx-tw/2, x0, x0+w-tw)
			box := markBoxAt(img, r, left+tw/2, tw/2+3)
			if box.n == 0 {
				t.Fatalf("%s: mark %v 的文字未绘制", tag, v)
			}
			gotCenter := float32(box.x0+box.x1+1) / 2
			if d := gotCenter - (left + tw/2); d < -2.5 || d > 2.5 {
				t.Fatalf("%s: mark %v 中心偏移 %.2f（期望 %.2f，实际 %.2f）", tag, v, d, left+tw/2, gotCenter)
			}
			if box.x0 < int(x0) || box.x1 > int(x0+w)-1 {
				t.Fatalf("%s: mark %v 越出轨道范围: box=[%d,%d] track=[%.0f,%.0f]", tag, v, box.x0, box.x1, x0, x0+w-1)
			}
			if box.y0 < int(r.Y+34) || box.y1 >= int(r.Y+50) {
				t.Fatalf("%s: mark %v 垂直越出标注行/控件: y=[%d,%d]", tag, v, box.y0, box.y1)
			}
			region := ui.Rect{X: float32(box.x0), Y: r.Y + 36, W: float32(box.x1 - box.x0 + 1), H: 14}
			pn := countExact(img, region, light.Primary)
			tn := countExact(img, region, light.Text)
			if active[v] {
				if pn == 0 || tn != 0 {
					t.Fatalf("%s: 激活 mark %v 应为 Primary（primary=%d text=%d）", tag, v, pn, tn)
				}
			} else if tn == 0 || pn != 0 {
				t.Fatalf("%s: 非激活 mark %v 应为 Text（primary=%d text=%d）", tag, v, pn, tn)
			}
		}
	}
	checkMarks("value50", map[float64]bool{0: true, 25: true, 50: true, 75: false, 100: false})

	sig.Set(80)
	tt.Frame()
	if sig.Get() != 80 {
		t.Fatalf("marks 不应改值: %v", sig.Get())
	}
	if r2, _ := tt.Find("刻度标注"); r2.H != 50 {
		t.Fatalf("值变化后高度应保持 50: %+v", r2)
	}
	checkMarks("value80", map[float64]bool{0: true, 25: true, 50: true, 75: true, 100: false})
}

// Out-of-range/NaN/Inf marks are ignored; endpoint labels clamp inside the
// track; very long labels are single-line ellipsized instead of overflowing;
// invalid ranges draw no marks.
func TestUIUXMobileSliderMarksClampAndIgnore(t *testing.T) {
	// Endpoint labels that would overflow the track without clamping.
	tt, _ := newLightSliderTester(t, 300, 90, 50, SliderRange(0, 100), SliderStep(1), SliderAriaLabel("边界标注"),
		SliderMarks(map[float64]string{0: "LEFT-END-LABEL", 100: "RIGHT-END-LABEL"}))
	r, _ := tt.Find("边界标注")
	row := ui.Rect{X: 0, Y: r.Y + 36, W: r.W, H: 14}
	box := scanBox(tt.Image(), row, func(p color.RGBA) bool { return !isWhite(p) })
	if box.n == 0 {
		t.Fatal("端点标注应可见")
	}
	x0, w := r.X+14, r.W-28
	if box.x0 < int(x0) || box.x1 > int(x0+w) {
		t.Fatalf("端点标注应夹在轨道 [%.0f,%.0f] 内: [%d,%d]", x0, x0+w, box.x0, box.x1)
	}
	// The label at 0 starts at the track's left edge, the label at 100 ends at
	// its right edge (clamped, not centred past the control).
	if box.x0 > int(x0)+2 || box.x0 < int(x0) || box.x1 < int(x0+w)-1 || box.x1 > int(x0+w) {
		t.Fatalf("两端标注应分别贴紧轨道左右边: [%d,%d]", box.x0, box.x1)
	}

	// Extremely long labels (wider than the track) stay inside it and do not
	// grow the control or add lines.
	long := strings.Repeat("M", 80)
	longTT, _ := newLightSliderTester(t, 300, 90, 50, SliderRange(0, 100), SliderStep(1), SliderAriaLabel("超长标注"),
		SliderMarks(map[float64]string{0: long, 50: long, 100: long}))
	lr, _ := longTT.Find("超长标注")
	if lr.H != 50 {
		t.Fatalf("超长文案不应增高控件: H=%v", lr.H)
	}
	lb := scanBox(longTT.Image(), ui.Rect{X: 0, Y: lr.Y + 36, W: lr.W, H: 14}, func(p color.RGBA) bool { return !isWhite(p) })
	if lb.n == 0 || lb.x0 < int(x0) || lb.x1 > int(x0+w) {
		t.Fatalf("超长标注应单行省略并留在轨道内: box=%+v", lb)
	}
	if lb.x1-lb.x0 > int(w) {
		t.Fatalf("超长标注宽度不应超过轨道: %d > %v", lb.x1-lb.x0, w)
	}

	// Invalid keys/empty labels are ignored: image equals the clean map.
	clean, _ := newLightSliderTester(t, 300, 90, 50, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("过滤标注"),
		SliderMarks(map[float64]string{5: "5", 10: "10", 15: "15"}))
	dirty, _ := newLightSliderTester(t, 300, 90, 50, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("过滤标注"),
		SliderMarks(map[float64]string{
			-5: "below", 25: "above", math.NaN(): "nan", math.Inf(1): "pos", math.Inf(-1): "neg",
			5: "5", 10: "10", 15: "15", 12: "",
		}))
	if !pixelsEqual(clean.Image(), dirty.Image()) {
		t.Fatal("区间外/NaN/±Inf/空文案标注应与干净 map 整图一致")
	}
	if cr, _ := clean.Find("过滤标注"); cr.H != 50 {
		t.Fatalf("有效标注时应高 50: %+v", cr)
	}

	// Degenerate ranges: marks cannot be placed and must not change height/image.
	for _, rg := range [][2]float64{{10, 10}, {20, 10}} {
		sig := ui.NewSignal(10.0)
		with := ui.NewTester(func() {
			Apply(Light())
			Slider(sig, SliderRange(rg[0], rg[1]), SliderStep(1), SliderAriaLabel("无效区间"),
				SliderMarks(map[float64]string{10: "ten", 15: "fifteen"}))
		}, 300, 90)
		without := ui.NewTester(func() {
			Apply(Light())
			Slider(sig, SliderRange(rg[0], rg[1]), SliderStep(1), SliderAriaLabel("无效区间"))
		}, 300, 90)
		with.Frame()
		without.Frame()
		rr, _ := with.Find("无效区间")
		if rr.H != 29 || !pixelsEqual(with.Image(), without.Image()) {
			t.Fatalf("无效区间 %v 不应绘制 marks 或增高: H=%v", rg, rr.H)
		}
		with.Close()
		without.Close()
	}
}

// With valid marks, SliderTicks draws its dots at the mark keys instead of the
// step positions (upstream slider.js: pointList is the marks keys), and marks
// replace Step as the pointer/keyboard snapping candidates. The marks text row
// and callback rules (OnChange only on real changes, OnAfterChange once on
// release) stay unchanged.
func TestUIUXMobileSliderMarksTicksCoexistAndSnap(t *testing.T) {
	light := Light()
	changes, after := 0, 0
	sig := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		Apply(Light())
		Slider(sig, SliderRange(0, 20), SliderStep(5), SliderTicks(true),
			SliderMarks(map[float64]string{0: "0", 10: "10", 20: "20"}),
			SliderAriaLabel("刻度标注"),
			SliderOnChange(func() { changes++ }),
			SliderOnAfterChange(func() { after++ }))
	}, 300, 90)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("刻度标注")
	if !ok || r.H != 50 {
		t.Fatalf("marks+ticks 应为高 50: r=%+v ok=%v", r, ok)
	}
	x0, w := r.X+14, r.W-28
	trackY := r.Y + 5 + 8
	// Check the tick dot band above the track (y=trackY-1), where only dots
	// have fill: with marks 0/10/20 the three dots are at 0%, 50%, 100% of the
	// track; step positions 10%/90% (5, 15) must have no dot.
	tickHas := func(frac float32, c s.Color) bool {
		cx := x0 + w*frac
		return scanBox(tt.Image(), ui.Rect{X: cx - 4, Y: trackY - 1, W: 8, H: 1},
			func(p color.RGBA) bool { return p == colorRGBA(c) }).n > 0
	}
	for _, frac := range []float32{0.1, 0.3, 0.9} {
		if tickHas(frac, light.Primary) || tickHas(frac, light.FillContent) {
			t.Fatalf("marks 有效时刻度点不应再按 step 画在 %.0f%%", frac*100)
		}
	}
	if !tickHas(0, light.Primary) || !tickHas(0.5, light.FillContent) || !tickHas(1, light.FillContent) {
		t.Fatal("值 0 时 marks 键上的刻度点应为 0=激活、10/20=未激活")
	}
	// Marks are below: active 0 uses Primary, inactive 10/20 use Text.
	box0 := markBoxAt(tt.Image(), r, 14+markLabelWidth(t, "0", r.W-28)/2, 12)
	box20 := markBoxAt(tt.Image(), r, 286-markLabelWidth(t, "20", r.W-28)/2, 14)
	if box0.n == 0 || countExact(tt.Image(), ui.Rect{X: float32(box0.x0), Y: r.Y + 36, W: float32(box0.x1 - box0.x0 + 1), H: 14}, light.Primary) == 0 {
		t.Fatal("激活 mark 0 应为 Primary")
	}
	if box20.n == 0 || countExact(tt.Image(), ui.Rect{X: float32(box20.x0), Y: r.Y + 36, W: float32(box20.x1 - box20.x0 + 1), H: 14}, light.Text) == 0 {
		t.Fatal("非激活 mark 20 应为 Text")
	}

	// Click 35% of the track: 7 snaps to the nearest mark 10 (not step 5).
	tt.ClickAt(ui.Point{X: x0 + w*0.35, Y: r.Y + 18})
	if sig.Get() != 10 || after != 1 || changes != 1 {
		t.Fatalf("点击 35%% 应吸附到最近的 mark 10: v=%v after=%d changes=%d", sig.Get(), after, changes)
	}
	if !tickHas(0, light.Primary) || !tickHas(0.5, light.Primary) || !tickHas(1, light.FillContent) {
		t.Fatal("值 10 时 marks 键上的刻度点应为 0/10 激活、20 未激活")
	}
	// mark 10 becomes active, the 0 mark stays active, 20 stays inactive.
	if countExact(tt.Image(), ui.Rect{X: 144, Y: r.Y + 36, W: 12, H: 14}, light.Primary) == 0 {
		t.Fatal("值 10 时 mark 10 应变为 Primary")
	}
	if countExact(tt.Image(), ui.Rect{X: 144, Y: r.Y + 36, W: 12, H: 14}, light.Text) != 0 {
		t.Fatal("值 10 时 mark 10 不应仍为 Text")
	}
	// Clicking between 10 and 20 (45% = 9) stays at mark 10: OnChange does not
	// fire again, OnAfterChange fires once per release.
	tt.ClickAt(ui.Point{X: x0 + w*0.45, Y: r.Y + 18})
	if sig.Get() != 10 || changes != 1 || after != 2 {
		t.Fatalf("点击 45%% 应仍为 mark 10 且仅 after 增一: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}

	if err := tt.Focus("刻度标注"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 20 || changes != 2 || after != 2 {
		t.Fatalf("键盘 Right 应到下一个 mark 20 且不触发 after: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	tt.Frame()
	if !tickHas(0.5, light.Primary) || !tickHas(1, light.Primary) {
		t.Fatal("值 20 时 marks 键上的刻度点应全部激活")
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 20 || changes != 2 {
		t.Fatalf("在最后 mark 20 再 Right 应停住且不再回调: v=%v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 10 || changes != 3 {
		t.Fatalf("Left 应回到前一个 mark 10: v=%v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if sig.Get() != 0 || changes != 4 || countExact(tt.Image(), ui.Rect{X: 144, Y: r.Y + 36, W: 12, H: 14}, light.Primary) != 0 {
		t.Fatalf("Home 应到首个 mark 0 且 mark 10 非激活: v=%v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if sig.Get() != 20 || changes != 5 || after != 2 {
		t.Fatalf("End 应到末个 mark 20 且不触发 after: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}
	if countExact(tt.Image(), ui.Rect{X: 264, Y: r.Y + 36, W: 22, H: 14}, light.Primary) == 0 {
		t.Fatal("值 20 时 mark 20 应变为 Primary")
	}
	tt.Key(0, ui.KeyUp)
	if sig.Get() != 20 || changes != 5 {
		t.Fatalf("末 mark 再 Up 应停住: v=%v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyDown)
	if sig.Get() != 10 || changes != 6 {
		t.Fatalf("Down 应到前一个 mark 10: v=%v changes=%d", sig.Get(), changes)
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 0 || changes != 7 || after != 2 {
		t.Fatalf("Left 应到首个 mark 0 且键盘不改 after: v=%v changes=%d after=%d", sig.Get(), changes, after)
	}

	// Marks are still self-drawn text only: no text nodes are added, and the
	// slider exposes the same role/range/step/focusable metadata (only Now
	// follows the new value).
	info, ok := tt.AccessByRole(ui.RoleSlider, "刻度标注")
	if !ok || info.Now != 0 || info.Min != 0 || info.Max != 20 || info.Step != 5 || !info.Focusable {
		t.Fatalf("marks 不应改变 slider 无障碍语义: ok=%v info=%+v", ok, info)
	}
	for _, txt := range tt.Texts() {
		if txt == "10" || txt == "20" || txt == "0" {
			t.Fatalf("marks 不应作为文本节点暴露给读屏: %q", txt)
		}
	}
}

// A huge map is capped deterministically; disabled marks are dimmed by 0.4;
// dark theme uses the dark Text token; SliderFillColor recolor active marks.
func TestUIUXMobileSliderMarksExtremeMapDisabledDarkFill(t *testing.T) {
	// --- extreme map ---
	bigMap := make(map[float64]string, 5000)
	for i := 0; i < 5000; i++ {
		bigMap[float64(i)] = strconv.Itoa(i)
	}
	smallMap := make(map[float64]string, sliderMarksMax)
	for i := 0; i < sliderMarksMax; i++ {
		smallMap[float64(i)] = strconv.Itoa(i)
	}
	gotMarks := sliderMarksFor(bigMap, 0, 4999)
	if len(gotMarks) != sliderMarksMax || gotMarks[0].text != "0" || gotMarks[sliderMarksMax-1].text != "99" {
		t.Fatalf("极大 map 应按值升序保留前 %d 个: len=%d first=%q last=%q", sliderMarksMax, len(gotMarks), gotMarks[0].text, gotMarks[len(gotMarks)-1].text)
	}
	sigA, sigB := ui.NewSignal(50.0), ui.NewSignal(50.0)
	start := time.Now()
	bigTT := ui.NewTester(func() {
		Apply(Light())
		Slider(sigA, SliderRange(0, 4999), SliderStep(1), SliderAriaLabel("海量标注"), SliderMarks(bigMap))
	}, 300, 90)
	defer bigTT.Close()
	bigTT.Frame()
	bigTT.Frame()
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("5000 项 marks 限幅后绘制过慢: %v", d)
	}
	smallTT := ui.NewTester(func() {
		Apply(Light())
		Slider(sigB, SliderRange(0, 4999), SliderStep(1), SliderAriaLabel("海量标注"), SliderMarks(smallMap))
	}, 300, 90)
	defer smallTT.Close()
	smallTT.Frame()
	smallTT.Frame()
	if !pixelsEqual(bigTT.Image(), smallTT.Image()) {
		t.Fatal("5000 项 marks 应与仅前 100 项 map 的整图一致（限幅为升序前 100）")
	}
	if r, _ := bigTT.Find("海量标注"); r.H != 50 {
		t.Fatalf("marks 限幅后高度应为 50: %+v", r)
	}

	// --- disabled marks dim by 0.4 ---
	light := Light()
	labels := map[float64]string{0: "0", 10: "10", 20: "20"}
	enabled, _ := newLightSliderTester(t, 300, 90, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("禁用标注"),
		SliderMarks(labels))
	disabled, _ := newLightSliderTester(t, 300, 90, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("禁用标注"),
		SliderMarks(labels), SliderDisabled(true))
	dr, _ := disabled.Find("禁用标注")
	if dr.H != 50 {
		t.Fatalf("禁用 marks 仍应保留标注行高 50: %+v", dr)
	}
	row := ui.Rect{X: 0, Y: dr.Y + 36, W: dr.W, H: 14}
	nonWhite := scanBox(disabled.Image(), row, func(p color.RGBA) bool { return !isWhite(p) })
	if nonWhite.n == 0 {
		t.Fatal("禁用 marks 应以 0.4 透明度可见")
	}
	if n := countExact(disabled.Image(), row, light.Primary); n != 0 {
		t.Fatalf("禁用 marks 不应有未淡化的 Primary: %d", n)
	}
	if n := countExact(disabled.Image(), row, light.Text); n != 0 {
		t.Fatalf("禁用 marks 不应有未淡化的 Text: %d", n)
	}
	// Enabled image does have full active/Text pixels, so the absence above is
	// caused by the disabled alpha, not by missing glyphs.
	ro := ui.Rect{X: 0, Y: 36, W: 300, H: 14}
	if countExact(enabled.Image(), ro, light.Primary) == 0 || countExact(enabled.Image(), ro, light.Text) == 0 {
		t.Fatal("启用 marks 应含完整激活/非激活颜色（基线）")
	}

	// --- dark theme mark colors ---
	dark := Dark()
	dsig := ui.NewSignal(10.0)
	dtt := ui.NewTester(func() {
		Apply(Dark())
		Slider(dsig, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("暗色标注"), SliderMarks(labels))
	}, 300, 90)
	defer dtt.Close()
	dtt.Frame()
	dtt.Frame()
	drow := ui.Rect{X: 0, Y: 36, W: 300, H: 14}
	if countExact(dtt.Image(), drow, dark.Text) == 0 || countExact(dtt.Image(), drow, dark.Primary) == 0 {
		t.Fatalf("暗色 marks 应使用 Dark().Text / Dark().Primary: text=%d primary=%d",
			countExact(dtt.Image(), drow, dark.Text), countExact(dtt.Image(), drow, dark.Primary))
	}

	// --- SliderFillColor recolors active marks ---
	red := s.RGB(255, 0, 0)
	rtt, _ := newLightSliderTester(t, 300, 90, 10, SliderRange(0, 20), SliderStep(5), SliderAriaLabel("填色标注"),
		SliderMarks(labels), SliderFillColor(red))
	if countExact(rtt.Image(), drow, red) == 0 {
		t.Fatal("SliderFillColor(red) 应作用于激活 marks")
	}
	if n := countExact(rtt.Image(), drow, light.Primary); n != 0 {
		t.Fatalf("自定义填充色后 mark 行不应残留精确 Primary: %d", n)
	}
}

// assertBubbleDiff checks the changed area of a popover-on image against the
// reference image with the same value: its bubble body, dark fill, white text
// and arrow above the slider's top edge.
func assertBubbleDiff(t *testing.T, img, ref *image.RGBA, r ui.Rect, text string, frac float32, tag string) rgbBox {
	t.Helper()
	g := expectedBubble(t, r, text, frac)
	d := diffBox(img, ref)
	if d.n == 0 {
		t.Fatalf("%s: 应出现气泡差异", tag)
	}
	if d.x0 < int(g.rect.X)-2 || d.x0 > int(g.rect.X)+2 {
		t.Fatalf("%s: 气泡左边不符: diff.x0=%d want≈%.1f", tag, d.x0, g.rect.X)
	}
	if d.x1 < int(g.rect.X+g.rect.W)-3 || d.x1 > int(g.rect.X+g.rect.W)+2 {
		t.Fatalf("%s: 气泡右边不符: diff.x1=%d want≈%.1f", tag, d.x1, g.rect.X+g.rect.W)
	}
	if d.y0 < int(g.rect.Y)-2 || d.y0 > int(g.rect.Y)+2 {
		t.Fatalf("%s: 气泡上边不符: diff.y0=%d want≈%.1f", tag, d.y0, g.rect.Y)
	}
	bottom := int(g.rect.Y + g.rect.H)
	if d.y1 < bottom+3 || d.y1 > int(r.Y)+1 {
		t.Fatalf("%s: 气泡/箭头垂直范围不符（应在控件上方、箭头向下）: diff=[%d,%d] bubbleBottom=%d sliderTop=%.0f",
			tag, d.y0, d.y1, bottom, r.Y)
	}
	// Interior fill: rgba(0,0,0,.75) over white is (64,64,64); sample the left
	// padding below the top-left corner curve, away from the glyphs.
	sx, sy := int(g.rect.X+6), int(g.rect.Y+g.rect.H-8)
	p := img.RGBAAt(clampI(sx, 0, img.Bounds().Dx()-1), clampI(sy, 0, img.Bounds().Dy()-1))
	if p.A < 250 || p.R < 60 || p.R > 68 || p.R != p.G || p.G != p.B {
		t.Fatalf("%s: 气泡深色底应为 rgba(0,0,0,.75) 合成(≈64,64,64): p=%+v", tag, p)
	}
	if text != "" {
		// White glyphs in the central band (excludes the rounded corners).
		inner := ui.Rect{X: g.rect.X + 6, Y: g.rect.Y + 6, W: g.rect.W - 12, H: g.rect.H - 12}
		bright := scanBox(img, inner, func(c color.RGBA) bool { return c.R > 200 && c.G > 200 && c.B > 200 })
		if bright.n == 0 {
			t.Fatalf("%s: 气泡内应有白色文字像素", tag)
		}
	}
	return d
}

func pressPair(main, ref *ui.Tester, p ui.Point) {
	main.PressButton(p, 0, 1)
	ref.PressButton(p, 0, 1)
}

func movePair(main, ref *ui.Tester, p ui.Point) {
	main.FingerMove(p)
	ref.FingerMove(p)
	main.Frame()
	ref.Frame()
}

func releasePair(main, ref *ui.Tester, p ui.Point) {
	main.FingerUp(p)
	ref.FingerUp(p)
}

// Popover appears on primary press/drag (track press included), follows the
// thumb, hides on release/cancel, clamps at both ends, and does not change
// values, callbacks or the old interaction; no timers are scheduled.
func TestUIUXMobileSliderPopoverPointerLifecycleAndClamp(t *testing.T) {
	sig, refSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	changes, after := 0, 0
	main, r := newHeadroomSlider(t, sig, SliderPopover(true),
		SliderOnChange(func() { changes++ }),
		SliderOnAfterChange(func() { after++ }))
	ref, _ := newHeadroomSlider(t, refSig)
	x0, w := r.X+14, r.W-28
	above := ui.Rect{X: 0, Y: 0, W: 300, H: r.Y}
	thumb := func(frac float32) ui.Point {
		return ui.Point{X: x0 + w*frac, Y: r.Y + 18}
	}
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("未按下时 popover=true 不应显示气泡")
	}
	if scanBox(main.Image(), above, isDarkBubble).n != 0 {
		t.Fatal("未按下时控件上方不应有深色气泡")
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("未交互时不应有 timer")
	}

	// Press on the thumb: bubble shows with the current value.
	p25 := thumb(0.25)
	pressPair(main, ref, p25)
	if sig.Get() != 25 || refSig.Get() != 25 {
		t.Fatalf("按下 thumb 不应改值: sig=%v ref=%v", sig.Get(), refSig.Get())
	}
	first := assertBubbleDiff(t, main.Image(), ref.Image(), r, "25", 0.25, "press@25")
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("按下显示气泡不应创建 timer")
	}
	if after != 0 || changes != 0 {
		t.Fatalf("仅按下不应触发回调: after=%d changes=%d", after, changes)
	}

	// Drag while held: value and bubble follow to 80.
	p80 := thumb(0.8)
	movePair(main, ref, p80)
	if sig.Get() != 80 || refSig.Get() != 80 {
		t.Fatalf("拖动应到 80: sig=%v ref=%v", sig.Get(), refSig.Get())
	}
	moved := assertBubbleDiff(t, main.Image(), ref.Image(), r, "80", 0.8, "move@80")
	if moved.x0 <= first.x1 {
		t.Fatalf("气泡应随 thumb 移到右侧、旧位置无残留: old=[%d,%d] new=[%d,%d]", first.x0, first.x1, moved.x0, moved.x1)
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("拖动跟随不应创建 timer")
	}
	if changes == 0 {
		t.Fatal("拖动改值应触发 OnChange")
	}

	// Release hides the bubble and restores the exact no-popover image.
	releasePair(main, ref, p80)
	if sig.Get() != 80 || after != 1 {
		t.Fatalf("释放后值 80、OnAfterChange 恰一次: v=%v after=%d", sig.Get(), after)
	}
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("释放后应与无 popover 的同值整图逐像素一致（气泡完全隐藏）")
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("释放后不应有 timer")
	}
	main.Advance(time.Second)
	ref.Advance(time.Second)
	main.Frame()
	ref.Frame()
	if !pixelsEqual(main.Image(), ref.Image()) || main.Timers() != 0 {
		t.Fatal("释放后推进时间不应重新出现气泡或残留 timer")
	}

	// Mouse pointercancel hides the bubble and does not call OnAfterChange.
	pThumb80 := thumb(0.8)
	pressPair(main, ref, pThumb80)
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "80", 0.8, "press-before-cancel")
	main.CancelPress()
	ref.CancelPress()
	if sig.Get() != 80 || after != 1 {
		t.Fatalf("PointerCancel 不应改值或触发 after: v=%v after=%d", sig.Get(), after)
	}
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("PointerCancel 后气泡应隐藏并与无 popover 整图一致")
	}
	if main.Timers() != 0 {
		t.Fatal("PointerCancel 后不应有 timer")
	}

	// Pressing the track (away from the thumb) also shows the bubble for the
	// newly set value; releasing hides it.
	p30 := ui.Point{X: x0 + w*0.3, Y: r.Y + 18}
	pressPair(main, ref, p30)
	if sig.Get() != 30 || refSig.Get() != 30 {
		t.Fatalf("轨道按下应到 30: sig=%v ref=%v", sig.Get(), refSig.Get())
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "30", 0.3, "track-press@30")
	if after != 1 {
		t.Fatalf("轨道按下尚未释放不应触发 after: %d", after)
	}
	main.ReleaseButton(p30, 0)
	ref.ReleaseButton(p30, 0)
	if after != 2 || !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatalf("轨道点击释放后应回调一次并隐藏气泡: after=%d", after)
	}

	// Clamp at value 0: bubble left edge stays at control x=0.
	p0 := ui.Point{X: x0, Y: r.Y + 18}
	pressPair(main, ref, p0)
	if sig.Get() != 0 {
		t.Fatalf("按轨道最左应到 0: %v", sig.Get())
	}
	d0 := assertBubbleDiff(t, main.Image(), ref.Image(), r, "0", 0, "clamp@0")
	if d0.x0 < int(r.X) || d0.x0 > int(r.X)+2 {
		t.Fatalf("值 0 气泡应左贴控件边并完整可见: x0=%d", d0.x0)
	}
	main.ReleaseButton(p0, 0)
	ref.ReleaseButton(p0, 0)
	if after != 3 {
		t.Fatalf("点击 0 释放 after=%d want=3", after)
	}
	// Clamp at value 100: bubble right edge stays within the control width.
	p100 := ui.Point{X: x0 + w, Y: r.Y + 18}
	pressPair(main, ref, p100)
	if sig.Get() != 100 {
		t.Fatalf("按轨道最右应到 100: %v", sig.Get())
	}
	d100 := assertBubbleDiff(t, main.Image(), ref.Image(), r, "100", 1, "clamp@100")
	if d100.x1 > int(r.X+r.W)-1 || d100.x1 < int(r.X+r.W)-3 {
		t.Fatalf("值 100 气泡应右贴控件边且不越界: x1=%d controlRight=%.0f", d100.x1, r.X+r.W)
	}
	main.ReleaseButton(p100, 0)
	ref.ReleaseButton(p100, 0)
	if after != 4 || !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatalf("点击 100 释放 after=%d，气泡应隐藏", after)
	}

	// Touch press also shows the bubble; touch release hides it.
	pTouch := ui.Point{X: x0 + w*0.5, Y: r.Y + 18}
	beforeAfter := after
	main.FingerDown(pTouch)
	ref.FingerDown(pTouch)
	if sig.Get() != 50 {
		t.Fatalf("触摸按轨道中部应到 50: %v", sig.Get())
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "50", 0.5, "touch@50")
	main.FingerUp(pTouch)
	ref.FingerUp(pTouch)
	if sig.Get() != 50 || after != beforeAfter+1 {
		t.Fatalf("触摸释放后值 50、after 增一: v=%v after=%d/%d", sig.Get(), after, beforeAfter)
	}
	if !pixelsEqual(main.Image(), ref.Image()) {
		t.Fatal("触摸释放后气泡应隐藏")
	}
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("整个 popover 指针生命周期不应创建 timer")
	}
}

// Popover defaults to off (upstream default false): explicit false options
// match the default through press/drag/keyboard/program Set; disabled avoids
// the bubble and pointer interaction even with SliderPopover(true).
func TestUIUXMobileSliderPopoverOffByDefaultAndDisabled(t *testing.T) {
	sig, offSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	def, r := newHeadroomSlider(t, sig)
	off, _ := newHeadroomSlider(t, offSig, SliderPopover(false), SliderResidentPopover(false), SliderPopoverFormat(nil))
	above := ui.Rect{X: 0, Y: 0, W: 300, H: r.Y}
	x0, w := r.X+14, r.W-28
	checkEqual := func(tag string) {
		t.Helper()
		if !pixelsEqual(def.Image(), off.Image()) {
			t.Fatalf("%s: 默认与显式关闭应整图一致", tag)
		}
		if scanBox(def.Image(), above, isDarkBubble).n != 0 {
			t.Fatalf("%s: 默认 off 不应出现深色气泡", tag)
		}
		if def.Timers() != 0 || off.Timers() != 0 {
			t.Fatalf("%s: 不应有 timer", tag)
		}
	}
	checkEqual("initial")
	p := ui.Point{X: x0 + w*0.25, Y: r.Y + 18}
	def.PressButton(p, 0, 1)
	off.PressButton(p, 0, 1)
	checkEqual("press")
	def.FingerMove(ui.Point{X: x0 + w*0.6, Y: p.Y})
	off.FingerMove(ui.Point{X: x0 + w*0.6, Y: p.Y})
	def.Frame()
	off.Frame()
	if sig.Get() != 60 || offSig.Get() != 60 {
		t.Fatalf("默认/显式 off 拖动应同样到 60: %v/%v", sig.Get(), offSig.Get())
	}
	checkEqual("drag")
	def.FingerUp(ui.Point{X: x0 + w*0.6, Y: p.Y})
	off.FingerUp(ui.Point{X: x0 + w*0.6, Y: p.Y})
	checkEqual("release")
	if err := def.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	if err := off.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦参考失败: %v", err)
	}
	def.Key(0, ui.KeyRight)
	off.Key(0, ui.KeyRight)
	if sig.Get() != 61 || offSig.Get() != 61 {
		t.Fatalf("键盘应同样到 61: %v/%v", sig.Get(), offSig.Get())
	}
	checkEqual("keyboard")
	sig.Set(30)
	offSig.Set(30)
	def.Frame()
	off.Frame()
	checkEqual("program-set")

	// Disabled + SliderPopover(true): no bubble, no value/callback changes.
	dsig, drefSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	dchanges, dafter := 0, 0
	dmain, dr := newHeadroomSlider(t, dsig, SliderDisabled(true), SliderPopover(true),
		SliderOnChange(func() { dchanges++ }),
		SliderOnAfterChange(func() { dafter++ }))
	dref, _ := newHeadroomSlider(t, drefSig, SliderDisabled(true))
	dabove := ui.Rect{X: 0, Y: 0, W: 300, H: dr.Y}
	dx0, dw := dr.X+14, dr.W-28
	dp := ui.Point{X: dx0 + dw*0.25, Y: dr.Y + 18}
	dmain.PressButton(dp, 0, 1)
	dref.PressButton(dp, 0, 1)
	dmain.FingerMove(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	dref.FingerMove(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	dmain.Frame()
	dref.Frame()
	dmain.FingerUp(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	dref.FingerUp(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	if dsig.Get() != 25 || drefSig.Get() != 25 || dchanges != 0 || dafter != 0 {
		t.Fatalf("禁用 popover 拖动不应改值或回调: v=%v ref=%v changes=%d after=%d", dsig.Get(), drefSig.Get(), dchanges, dafter)
	}
	if !pixelsEqual(dmain.Image(), dref.Image()) {
		t.Fatal("禁用+popover=true 按下/拖动/释放应保持无气泡的旧禁用画面")
	}
	if scanBox(dmain.Image(), dabove, isDarkBubble).n != 0 {
		t.Fatal("禁用时不应显示气泡")
	}
	if dmain.Timers() != 0 || dref.Timers() != 0 {
		t.Fatal("禁用 popover 不应创建 timer")
	}
	// Program Set on a disabled slider changes the value visually but still
	// does not pop a bubble.
	dsig.Set(40)
	drefSig.Set(40)
	dmain.Frame()
	dref.Frame()
	if !pixelsEqual(dmain.Image(), dref.Image()) || scanBox(dmain.Image(), dabove, isDarkBubble).n != 0 {
		t.Fatal("禁用+popover=true 程序 Set 也不应显示气泡")
	}
}

// Resident popover only controls whether an enabled popover bubble stays
// visible: it does not create one by itself. Only SliderPopover(true) enables
// the bubble (upstream thumb.js renderPopoverContent), so resident alone or
// popover(false)+resident(true) produce no bubble. With both true, the bubble
// shows from the first frame, follows keyboard/program changes, clamps at both
// ends, works when disabled and together with marks, never changes layout
// height, and schedules no timers.
func TestUIUXMobileSliderResidentPopover(t *testing.T) {
	sig, refSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	main, r := newHeadroomSlider(t, sig, SliderPopover(true), SliderResidentPopover(true))
	ref, _ := newHeadroomSlider(t, refSig)
	if r.H != 29 {
		t.Fatalf("常驻气泡不应撑高控件: H=%v", r.H)
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "25", 0.25, "resident-initial")
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("常驻气泡不应创建 timer")
	}
	// Resident alone, popover(false)+resident(true), and a formatter with
	// resident(true) but no popover(true) all stay identical to the default
	// bubble-less image (no content node, so no bubble).
	for _, tc := range []struct {
		name string
		opts []SliderOption
	}{
		{"resident-alone", []SliderOption{SliderResidentPopover(true)}},
		{"resident-with-popover-false", []SliderOption{SliderPopover(false), SliderResidentPopover(true)}},
		{"resident-with-format-no-popover", []SliderOption{
			SliderResidentPopover(true),
			SliderPopoverFormat(func(float64) string { return "formatted" }),
		}},
		{"format-alone", []SliderOption{
			SliderPopoverFormat(func(float64) string { return "formatted" }),
		}},
	} {
		aloneSig := ui.NewSignal(25.0)
		alone, ar := newHeadroomSlider(t, aloneSig, tc.opts...)
		if !pixelsEqual(alone.Image(), ref.Image()) {
			t.Fatalf("%s: resident/format 不应单独启用气泡，应与默认整图一致", tc.name)
		}
		above := ui.Rect{X: 0, Y: 0, W: 300, H: ar.Y}
		if scanBox(alone.Image(), above, isDarkBubble).n != 0 {
			t.Fatalf("%s: 不应出现深色气泡", tc.name)
		}
		if alone.Timers() != 0 {
			t.Fatalf("%s: 不应创建 timer", tc.name)
		}
	}

	// Keyboard follow.
	if err := main.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	if err := ref.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦参考失败: %v", err)
	}
	main.Key(0, ui.KeyRight)
	ref.Key(0, ui.KeyRight)
	if sig.Get() != 26 || refSig.Get() != 26 {
		t.Fatalf("常驻+键盘应到 26: %v/%v", sig.Get(), refSig.Get())
	}
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "26", 0.26, "resident-keyboard")
	// Program Set follow.
	sig.Set(75)
	refSig.Set(75)
	main.Frame()
	ref.Frame()
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "75", 0.75, "resident-set75")
	// Boundary clamp.
	sig.Set(0)
	refSig.Set(0)
	main.Frame()
	ref.Frame()
	d0 := assertBubbleDiff(t, main.Image(), ref.Image(), r, "0", 0, "resident-set0")
	if d0.x0 != int(r.X) && d0.x0 != int(r.X)+1 {
		t.Fatalf("常驻气泡在 0 应左贴控件边: x0=%d", d0.x0)
	}
	sig.Set(100)
	refSig.Set(100)
	main.Frame()
	ref.Frame()
	d100 := assertBubbleDiff(t, main.Image(), ref.Image(), r, "100", 1, "resident-set100")
	if d100.x1 > int(r.X+r.W)-1 || d100.x1 < int(r.X+r.W)-2 {
		t.Fatalf("常驻气泡在 100 应右贴控件且不越界: x1=%d", d100.x1)
	}

	// Pointer still works and the resident bubble stays visible throughout.
	after := 0
	mainAfter, _ := newHeadroomSlider(t, ui.NewSignal(100.0), SliderPopover(true), SliderResidentPopover(true), SliderOnAfterChange(func() { after++ }))
	refAfter, _ := newHeadroomSlider(t, ui.NewSignal(100.0))
	x0, w := r.X+14, r.W-28
	pStart := ui.Point{X: x0 + w, Y: r.Y + 18}
	pEnd := ui.Point{X: x0 + w*0.5, Y: r.Y + 18}
	pressPair(mainAfter, refAfter, pStart)
	assertBubbleDiff(t, mainAfter.Image(), refAfter.Image(), r, "100", 1, "resident-press")
	movePair(mainAfter, refAfter, pEnd)
	assertBubbleDiff(t, mainAfter.Image(), refAfter.Image(), r, "50", 0.5, "resident-drag")
	releasePair(mainAfter, refAfter, pEnd)
	if after != 1 {
		t.Fatalf("常驻气泡下拖动释放仍应调用一次 after: %d", after)
	}
	assertBubbleDiff(t, mainAfter.Image(), refAfter.Image(), r, "50", 0.5, "resident-release")
	if mainAfter.Timers() != 0 || refAfter.Timers() != 0 {
		t.Fatal("常驻+拖动不应创建 timer")
	}
	main.Advance(2 * time.Second)
	ref.Advance(2 * time.Second)
	main.Frame()
	ref.Frame()
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "100", 1, "resident-after-advance")
	if main.Timers() != 0 || ref.Timers() != 0 {
		t.Fatal("常驻气泡推进时间后仍不应有 timer")
	}

	// Disabled + resident: bubble still shows (upstream visible = resident ||
	// dragging), pointer cannot change value.
	dsig, drefSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	dmain, dr := newHeadroomSlider(t, dsig, SliderDisabled(true), SliderPopover(true), SliderResidentPopover(true))
	dref, _ := newHeadroomSlider(t, drefSig, SliderDisabled(true))
	dx0, dw := dr.X+14, dr.W-28
	assertBubbleDiff(t, dmain.Image(), dref.Image(), dr, "25", 0.25, "resident-disabled")
	dp := ui.Point{X: dx0 + dw*0.25, Y: dr.Y + 18}
	dmain.PressButton(dp, 0, 1)
	dref.PressButton(dp, 0, 1)
	dmain.FingerMove(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	dmain.Frame()
	dmain.FingerUp(ui.Point{X: dx0 + dw*0.7, Y: dp.Y})
	if dsig.Get() != 25 {
		t.Fatalf("禁用+常驻拖动不应改值: %v", dsig.Get())
	}
	assertBubbleDiff(t, dmain.Image(), dref.Image(), dr, "25", 0.25, "resident-disabled-after-drag")
	if dmain.Timers() != 0 {
		t.Fatal("禁用+常驻不应创建 timer")
	}

	// Marks + resident: marks height 50 is kept and the bubble sits above the
	// whole control.
	msig, mrefSig := ui.NewSignal(10.0), ui.NewSignal(10.0)
	marks := map[float64]string{0: "0", 10: "10", 20: "20"}
	mmain, mr := newHeadroomSlider(t, msig, SliderRange(0, 20), SliderStep(5), SliderMarks(marks), SliderPopover(true), SliderResidentPopover(true))
	mref, _ := newHeadroomSlider(t, mrefSig, SliderRange(0, 20), SliderStep(5), SliderMarks(marks))
	if mr.H != 50 {
		t.Fatalf("marks+resident 高度应为 50: %+v", mr)
	}
	assertBubbleDiff(t, mmain.Image(), mref.Image(), mr, "10", 0.5, "resident-marks")
	if mmain.Timers() != 0 {
		t.Fatal("marks+resident 不应创建 timer")
	}
}

// Default popover text matches Stepper's integer/decimal formatting;
// SliderPopoverFormat overrides it (nil restores default), empty text still
// draws a min-width bubble, and very long text is ellipsized inside the control.
func TestUIUXMobileSliderPopoverFormat(t *testing.T) {
	for v, want := range map[float64]string{25: "25", 10.5: "10.5", 0.25: "0.25", 1: "1", -3: "-3"} {
		if got := formatStepper(v); got != want {
			t.Fatalf("默认数值格式 formatStepper(%v)=%q want %q", v, got, want)
		}
	}
	// Format returning the default text is pixel-identical to the default.
	sigDef, sigFmt, sigNil := ui.NewSignal(10.5), ui.NewSignal(10.5), ui.NewSignal(10.5)
	defTT, _ := newHeadroomSlider(t, sigDef, SliderRange(0, 20), SliderStep(0.5), SliderPopover(true), SliderResidentPopover(true))
	fmtTT, _ := newHeadroomSlider(t, sigFmt, SliderRange(0, 20), SliderStep(0.5), SliderPopover(true), SliderResidentPopover(true),
		SliderPopoverFormat(func(v float64) string { return formatStepper(v) }))
	nilTT, _ := newHeadroomSlider(t, sigNil, SliderRange(0, 20), SliderStep(0.5), SliderPopover(true), SliderResidentPopover(true), SliderPopoverFormat(nil))
	if !pixelsEqual(defTT.Image(), fmtTT.Image()) {
		t.Fatal("SliderPopoverFormat(formatStepper) 应与默认格式逐像素一致")
	}
	if !pixelsEqual(defTT.Image(), nilTT.Image()) {
		t.Fatal("SliderPopoverFormat(nil) 应恢复默认格式")
	}

	// Custom format changes the bubble text and width.
	sig, refSig := ui.NewSignal(25.0), ui.NewSignal(25.0)
	fmtFn := func(v float64) string { return fmt.Sprintf("%.1f pts", v) }
	main, r := newHeadroomSlider(t, sig, SliderPopover(true), SliderResidentPopover(true), SliderPopoverFormat(fmtFn))
	ref, _ := newHeadroomSlider(t, refSig)
	d := assertBubbleDiff(t, main.Image(), ref.Image(), r, "25.0 pts", 0.25, "format-custom")
	gDef := expectedBubble(t, r, "25", 0.25)
	if d.x1-d.x0 <= int(gDef.rect.W) {
		t.Fatalf("自定义格式 '25.0 pts' 的气泡应比默认 '25' 更宽: customW=%d defaultW≈%.1f", d.x1-d.x0, gDef.rect.W)
	}
	sig.Set(80)
	refSig.Set(80)
	main.Frame()
	ref.Frame()
	assertBubbleDiff(t, main.Image(), ref.Image(), r, "80.0 pts", 0.8, "format-custom-set80")

	// Empty formatted text still draws a minimum-width bubble (32px).
	esig := ui.NewSignal(25.0)
	empty, er := newHeadroomSlider(t, esig, SliderPopover(true), SliderResidentPopover(true), SliderPopoverFormat(func(float64) string { return "" }))
	eref, _ := newHeadroomSlider(t, ui.NewSignal(25.0))
	ge := expectedBubble(t, er, "", 0.25)
	de := assertBubbleDiff(t, empty.Image(), eref.Image(), er, "", 0.25, "format-empty")
	if ge.rect.W < dip32 {
		t.Fatal("空格式气泡宽度应取最小 32")
	}
	if de.x1-de.x0 < int(dip32)-2 {
		t.Fatalf("空格式气泡仍应至少有 32 宽: %d", de.x1-de.x0+1)
	}

	// Extremely long formatted text stays single-line and within the control.
	lsig := ui.NewSignal(25.0)
	longFmt, lr := newHeadroomSlider(t, lsig, SliderPopover(true), SliderResidentPopover(true),
		SliderPopoverFormat(func(float64) string { return strings.Repeat("W", 200) }))
	lref, _ := newHeadroomSlider(t, ui.NewSignal(25.0))
	ld := diffBox(longFmt.Image(), lref.Image())
	if ld.n == 0 {
		t.Fatal("超长格式仍应显示气泡")
	}
	if ld.x0 < int(lr.X) || ld.x1 > int(lr.X+lr.W)-1 {
		t.Fatalf("超长格式气泡应夹在控件内不越界: [%d,%d]", ld.x0, ld.x1)
	}
	if ld.x1-ld.x0 > int(lr.W)-1 {
		t.Fatalf("超长格式气泡不应宽于控件: %d > %v", ld.x1-ld.x0+1, lr.W)
	}
	if ld.y1-ld.y0 >= 60 {
		t.Fatalf("超长格式应单行省略而不是多行撑高: h=%d", ld.y1-ld.y0+1)
	}
	if longFmt.Timers() != 0 {
		t.Fatal("自定义格式不应创建 timer")
	}
}

// The bubble is pure drawing: it does not intercept clicks aimed at content
// behind it, does not alter pointer/keyboard/a11y semantics, and marks /
// popover text is not exposed as text or accessibility nodes.
func TestUIUXMobileSliderPopoverNonBlockingAndA11y(t *testing.T) {
	light := Light()
	sig := ui.NewSignal(25.0)
	marks := map[float64]string{0: "MARK-ZERO", 100: "MARK-HUNDRED"}
	refSig := ui.NewSignal(100.0)
	ref, _ := newHeadroomSlider(t, refSig, SliderRange(0, 100), SliderStep(1), SliderMarks(marks))
	clicks := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Box().Style(s.Height(100), s.Width(300), s.Background(light.Background)).OnClick(func() { clicks++ })
		Slider(sig, SliderRange(0, 100), SliderStep(1), SliderAriaLabel("气泡滑块"),
			SliderMarks(marks), SliderPopover(true), SliderResidentPopover(true))
	}, 300, 220)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	r, ok := tt.Find("气泡滑块")
	if !ok || r.H != 50 {
		t.Fatalf("marks+resident 控件应为 300×50: r=%+v ok=%v", r, ok)
	}
	g := expectedBubble(t, r, "25", 0.25)
	bubbleCenter := ui.Point{X: g.rect.X + g.rect.W/2, Y: g.rect.Y + g.rect.H/2}
	// Click on the bubble's center: it must reach the underlying Box, not the
	// slider and not be swallowed.
	tt.ClickAt(bubbleCenter)
	if clicks != 1 {
		t.Fatalf("点击气泡区域应命中原底层内容（气泡不拦截指针）: clicks=%d", clicks)
	}
	if sig.Get() != 25 {
		t.Fatalf("点击气泡不应改滑块值: %v", sig.Get())
	}
	// The slider still owns its track clicks, and the bubble follows. With
	// marks 0/100, pressing 70% snaps to the nearest mark 100 (not step 70).
	x0, w := r.X+14, r.W-28
	tt.ClickAt(ui.Point{X: x0 + w*0.7, Y: r.Y + 18})
	if sig.Get() != 100 || clicks != 1 {
		t.Fatalf("点击轨道 70%% 应吸附到 mark 100 且不触到底层 Box: sig=%v clicks=%d", sig.Get(), clicks)
	}
	assertBubbleDiff(t, tt.Image(), ref.Image(), r, "100", 1, "nonblocking-after-click")
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleSlider, "气泡滑块")
	if !ok || info.Now != 100 || info.Min != 0 || info.Max != 100 || info.Step != 1 || !info.Focusable {
		t.Fatalf("marks/popover 不应改变 slider 语义: ok=%v info=%+v", ok, info)
	}
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "MARK-") || txt == "25" || txt == "100" {
			t.Fatalf("marks/气泡文字不应作为文本节点暴露给读屏: %q", txt)
		}
	}
	if tt.Timers() != 0 {
		t.Fatal("常驻气泡不应创建 timer")
	}
	// Keyboard moves among mark keys with marks+resident, and the bubble
	// follows: at mark 100 Right stays, Left goes to the previous mark 0.
	if err := tt.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	if err := ref.Focus("气泡滑块"); err != nil {
		t.Fatalf("聚焦参考失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 100 {
		t.Fatalf("末 mark 100 再 Right 应停住: %v", sig.Get())
	}
	tt.Key(0, ui.KeyLeft)
	if sig.Get() != 0 {
		t.Fatalf("键盘 Left 应到前一个 mark 0: %v", sig.Get())
	}
	tt.Frame()
	refSig.Set(0)
	ref.Frame()
	assertBubbleDiff(t, tt.Image(), ref.Image(), r, "0", 0, "nonblocking-keyboard-left")
	tt.Key(0, ui.KeyRight)
	if sig.Get() != 100 {
		t.Fatalf("键盘 Right 应回到 mark 100: %v", sig.Get())
	}
	if tt.Timers() != 0 {
		t.Fatal("键盘改值不应创建 timer")
	}
}

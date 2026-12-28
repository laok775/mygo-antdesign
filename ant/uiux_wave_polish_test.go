package ant_test

import (
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// waveFrames advances a Tester by exactly n presentation frames. Tester.Frame
// advances the virtual clock by 16ms and paints once, which lets the wave
// tests address exact elapsed times instead of Advance's ~16ms overshoot.
func waveFrames(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
	}
}

// waveInkAlphaByte estimates the effective opacity byte of the wave ring at
// dist pixels left of box's vertical centre. wave.go draws the ring as
// color.Alpha(alpha) over the page background, so the composite is linear in
// alpha; a least-squares fit over the RGB channels recovers it without
// depending on a single quantized channel. The baseline is the settled hover
// (or current-state) picture before the click.
func waveInkAlphaByte(img, base *image.RGBA, box ui.Rect, dist int, c s.Color) float64 {
	y := int(box.Y + box.H/2)
	x := int(box.X) - dist
	px := img.RGBAAt(x, y)
	bg := base.RGBAAt(x, y)
	wave := [3]float64{float64(c.R), float64(c.G), float64(c.B)}
	got := [3]float64{float64(px.R), float64(px.G), float64(px.B)}
	was := [3]float64{float64(bg.R), float64(bg.G), float64(bg.B)}
	var num, den float64
	for i := range wave {
		d := was[i] - wave[i]
		if math.Abs(d) < 4 {
			continue
		}
		num += (was[i] - got[i]) * d
		den += d * d
	}
	if den == 0 {
		return 0
	}
	// color.Alpha stores alphaByte(c.A/255*alpha), and the ring uses c.A=255.
	return num / den * 255
}

// waveDeltaR is the red-channel change of img from base at dist pixels left
// of box's vertical centre. Red has the largest contrast between the blue
// wave color (#4096ff) and the white page, so it is a stable ink measure.
func waveDeltaR(img, base *image.RGBA, box ui.Rect, dist int) int {
	y := int(box.Y + box.H/2)
	x := int(box.X) - dist
	return int(img.RGBAAt(x, y).R) - int(base.RGBAAt(x, y).R)
}

// TestUIUXClickWaveQuickEasing 锁定 Checkbox/Radio 的 wave-quick 曲线：
// antd style.js:29-31 用 motionDurationSlow(300ms) + motionEaseInOut
// (cubic-bezier(0.645,0.045,0.355,1))。只测 96ms 有环 / 300ms 后无环会
// 把旧实现误用的 CSS ease-in-out (0.42,0,0.58,1) 放过去；这里在中间帧
// 同时量环外扩范围与透明度，既看曲线形状也直接排除旧曲线。
func TestUIUXClickWaveQuickEasing(t *testing.T) {
	agree := ui.NewSignal(false)
	var theme *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		theme = ui.Current().Theme()
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Checkbox(agree, "同意协议")
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "同意协议")
	if !ok {
		t.Fatal("未找到 Checkbox")
	}
	face := waveFaceInRow(info.Bounds, 16)
	center := ui.Point{X: info.Bounds.X + 8, Y: info.Bounds.Y + info.Bounds.H/2}
	tt.MoveTo(center)
	tt.Advance(300 * time.Millisecond)
	hoveredOff := uiuxCopy(tt.Image())

	tt.ClickAt(center)
	if !agree.Peek() {
		t.Fatal("点击后 Checkbox 未勾选")
	}
	// 指针仍在行内，Checkbox wave 取选中的 hover 状态色。
	waveColor := ant.HoverColor(theme, theme.Accent)
	t.Logf("wave color=%d,%d,%d", waveColor.R, waveColor.G, waveColor.B)

	for i := 1; i <= 15; i++ {
		tt.Frame()
		elapsed := i * 16
		switch elapsed {
		case 128, 160, 176, 192, 208, 240:
		default:
			continue
		}
		img := uiuxCopy(tt.Image())
		gotExtent := waveExtentLeft(img, hoveredOff, face)
		gotAlpha := waveInkAlphaByte(img, hoveredOff, face, 1, waveColor)

		tpos := float32(elapsed) / float32(waveQuickDurationMS)
		wantEase := internal.EaseAntdInOut(tpos)
		oldEase := internal.EaseInOutCSS(tpos)
		wantExtent := int(math.Round(float64(wavePolishSpread * wantEase)))
		wantAlpha := float64(waveColor.A) * (1 - float64(wantEase)) * wavePolishRestOpacity
		oldAlpha := float64(waveColor.A) * (1 - float64(oldEase)) * wavePolishRestOpacity
		t.Logf("quick %3dms: extent=%d (want %d), alphaByte=%.2f (antd %.2f, old CSS %.2f)",
			elapsed, gotExtent, wantExtent, gotAlpha, wantAlpha, oldAlpha)

		if d := gotExtent - wantExtent; d < -1 || d > 1 {
			t.Errorf("quick %dms 环外扩 = %dpx，want %dpx（EaseAntdInOut 理论 %.2fpx）", elapsed, gotExtent, wantExtent, wavePolishSpread*wantEase)
		}
		if d := gotAlpha - wantAlpha; d < -1.5 || d > 1.5 {
			t.Errorf("quick %dms 环透明度 = %.2f alphaByte，want %.2f（EaseAntdInOut）", elapsed, gotAlpha, wantAlpha)
		}
		if math.Abs(gotAlpha-wantAlpha) >= math.Abs(gotAlpha-oldAlpha) {
			t.Errorf("quick %dms 透明度 %.2f 更接近旧 CSS ease-in-out (%.2f) 而非 antd motionEaseInOut (%.2f)", elapsed, gotAlpha, oldAlpha, wantAlpha)
		}
	}
	tt.Close()
}

const (
	waveQuickDurationMS   = 300
	wavePolishSpread      = 6
	wavePolishRestOpacity = 0.2
)

// TestUIUXClickWaveStackButton 验证普通 400ms/2s 环可在同一控件上叠加：
// 用两个同步滴答的 Tester，一个点一次、一个在 128ms 后再点一次。第二击
// 当帧旧环仍在原位（不被重置），再一帧后外圈 d=3..6 仍是旧环、内圈
// d=1..2 因新环叠加而更浓；旧环到第一次点击的 2s 到期，新环把动画延续到
// 第二次点击的 2s，之后整图恢复且不再请求帧。
func TestUIUXClickWaveStackButton(t *testing.T) {
	singleHits, doubleHits := 0, 0
	newTester := func(hits *int) *ui.Tester {
		return ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ant.Button("主要", ant.Primary(), ant.OnClick(func() { *hits = *hits + 1 }))
			})
		}, 360, 120)
	}
	single := newTester(&singleHits)
	double := newTester(&doubleHits)
	single.Frame()
	single.Frame()
	double.Frame()
	double.Frame()
	info, ok := single.AccessByRole(ui.RoleButton, "主要")
	if !ok {
		t.Fatal("未找到主按钮")
	}
	info2, ok := double.AccessByRole(ui.RoleButton, "主要")
	if !ok {
		t.Fatal("未找到双环测试主按钮")
	}
	b := info.Bounds
	if info2.Bounds != b {
		t.Fatalf("两个 Tester 的按钮盒不一致: %+v vs %+v", b, info2.Bounds)
	}
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	single.MoveTo(center)
	double.MoveTo(center)
	single.Advance(300 * time.Millisecond)
	double.Advance(300 * time.Millisecond)
	baseSingle := uiuxCopy(single.Image())
	baseDouble := uiuxCopy(double.Image())
	if d := uiuxDiff(baseSingle, baseDouble); d != 0 {
		t.Fatalf("两个 Tester 的 hover 基线不一致: %d 像素", d)
	}

	single.ClickAt(center)
	double.ClickAt(center)
	waveFrames(single, 8)
	waveFrames(double, 8) // 第一次点击后 128ms
	if singleHits != 1 || doubleHits != 1 {
		t.Fatalf("首次点击回调 single=%d double=%d，want 1/1", singleHits, doubleHits)
	}
	preS := uiuxCopy(single.Image())
	preD := uiuxCopy(double.Image())
	extPre := waveExtentLeft(preS, baseSingle, b)
	t.Logf("first ring at 128ms: extent=%d (double=%d), pixels=%d", extPre, waveExtentLeft(preD, baseDouble, b), waveRingDiff(preS, baseSingle, b, 8))
	if extPre < 4 {
		t.Fatalf("第一击 128ms 外扩仅 %dpx（应 ~5px）", extPre)
	}

	// 第二击只在 double 上发生；single 补一帧保持两边时钟一致（144ms）。
	double.ClickAt(center)
	single.Frame()
	if doubleHits != 2 {
		t.Fatalf("第二次点击回调 = %d，want 2", doubleHits)
	}
	atT2S := uiuxCopy(single.Image())
	atT2D := uiuxCopy(double.Image())
	extT2S := waveExtentLeft(atT2S, baseSingle, b)
	extT2D := waveExtentLeft(atT2D, baseDouble, b)
	t.Logf("at second click (144ms): extent single=%d double=%d, image diff=%d", extT2S, extT2D, uiuxDiff(atT2S, atT2D))
	if extT2D < extT2S-1 || extT2D < 4 {
		t.Errorf("第二次点击当帧把旧环清空或重置: single=%dpx double=%dpx（应保留旧环 ~5px）", extT2S, extT2D)
	}

	waveFrames(single, 1)
	waveFrames(double, 1) // 第一次点击后 160ms；新环才 16ms
	s160 := uiuxCopy(single.Image())
	d160 := uiuxCopy(double.Image())
	extS160 := waveExtentLeft(s160, baseSingle, b)
	extD160 := waveExtentLeft(d160, baseDouble, b)
	t.Logf("at 160ms (new ring 16ms): extent single=%d double=%d", extS160, extD160)
	if extS160 < 5 {
		t.Fatalf("单次基准 160ms 外扩 = %dpx，want >=5", extS160)
	}
	if extD160 < extS160-1 || extD160 < 5 {
		t.Errorf("第二击后 16ms 双环外扩 = %dpx，want 保留旧环 ~%dpx", extD160, extS160)
	}
	for dist := 3; dist <= 6; dist++ {
		ds := waveDeltaR(s160, baseSingle, b, dist)
		dd := waveDeltaR(d160, baseDouble, b, dist)
		t.Logf("160ms outer band d=%d: single deltaR=%d double deltaR=%d", dist, ds, dd)
		if d := dd - ds; d < -2 || d > 2 {
			t.Errorf("第二击后旧环外圈 d=%d 被改变: single=%d double=%d", dist, ds, dd)
		}
	}
	for dist := 1; dist <= 2; dist++ {
		ds := waveDeltaR(s160, baseSingle, b, dist)
		dd := waveDeltaR(d160, baseDouble, b, dist)
		t.Logf("160ms inner band d=%d: single deltaR=%d double deltaR=%d", dist, ds, dd)
		if dd > ds-8 {
			t.Errorf("第二击后内圈 d=%d 没有新环叠加: single=%d double=%d（双环应更浓）", dist, ds, dd)
		}
	}

	// 到第一次点击的 2s：第一环须已卸载，第二环仍存活并请求帧。
	waveFrames(single, 115)
	waveFrames(double, 115) // 160 + 115*16 = 2000ms after first click
	t.Logf("at first click +2000ms: single frames=%v double frames=%v", single.FrameRequested(), double.FrameRequested())
	if single.FrameRequested() {
		t.Error("单次点击环 2s 到期后仍在请求帧")
	}
	if !double.FrameRequested() {
		t.Error("第一环 2s 到期时第二环仍应存活并请求帧（其到期点在第二次点击 +2s）")
	}
	if n := waveRingDiff(double.Image(), baseDouble, b, 8); n != 0 {
		t.Errorf("第一环 2s 到期后双环图仍有 %d 个环像素（第二环此时应已淡到 0 alphaByte）", n)
	}

	waveFrames(single, 9)
	waveFrames(double, 9) // 第一次点击后 2144ms = 第二次点击后 2000ms
	if single.FrameRequested() || double.FrameRequested() {
		t.Errorf("两环都到期后仍请求帧: single=%v double=%v", single.FrameRequested(), double.FrameRequested())
	}
	if d := uiuxDiff(double.Image(), baseDouble); d != 0 {
		t.Errorf("两环都到期后整图未恢复 hover 稳定态: %d 像素差", d)
	}
	waveFrames(single, 5)
	waveFrames(double, 5)
	if single.FrameRequested() || double.FrameRequested() {
		t.Error("全部 Wave 结束后继续请求帧")
	}
	if d := uiuxDiff(uiuxCopy(double.Image()), baseDouble); d != 0 {
		t.Errorf("Wave 结束后画面继续变化 %d 像素", d)
	}
	single.Close()
	double.Close()
}

// TestUIUXClickWaveStackRadioQuick 验证 Radio 本体 quick 环在同一控件上
// 连点叠加：已选 Radio 重复点击不改变状态，第二击不能重置第一环；第二击
// 后旧环继续外扩到 224ms，双环同时可见；第一环 300ms 到期时第二环仍在播；
// 第二环 300ms 到期后整图恢复 hover 稳定态且不再请求帧。
func TestUIUXClickWaveStackRadioQuick(t *testing.T) {
	val := ui.NewSignal("a")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.RadioGroup(func() {
				ant.Radio(val, "a", "甲")
				ant.Radio(val, "b", "乙")
			})
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok {
		t.Fatal("未找到已选 Radio")
	}
	face := waveFaceInRow(a.Bounds, 16)
	center := ui.Point{X: a.Bounds.X + 8, Y: a.Bounds.Y + a.Bounds.H/2}
	tt.MoveTo(center)
	tt.Advance(300 * time.Millisecond)
	base := uiuxCopy(tt.Image())

	tt.ClickAt(center)
	if val.Peek() != "a" {
		t.Fatal("重新点击已选 Radio 不应改变值")
	}
	waveFrames(tt, 8) // 第一击 +128ms
	pre := uiuxCopy(tt.Image())
	extPre := waveExtentLeft(pre, base, face)
	t.Logf("radio first ring at 128ms: extent=%d diff=%d", extPre, waveRingDiff(pre, base, face, 8))
	if extPre < 1 {
		t.Fatal("Radio 第一次点击 128ms 没有 Wave")
	}

	tt.ClickAt(center) // 第二击：第一击 +144ms
	atClick := uiuxCopy(tt.Image())
	extClick := waveExtentLeft(atClick, base, face)
	t.Logf("radio at second click (first ring 144ms): extent=%d", extClick)
	if extClick < 3 {
		t.Errorf("第二次点击当帧旧环被重置: extent=%dpx，want 保留旧环 ~3px", extClick)
	}
	tt.Frame() // 第一击 +160ms / 第二击 +16ms
	at160 := uiuxCopy(tt.Image())
	ext160 := waveExtentLeft(at160, base, face)
	t.Logf("radio at 160ms (new ring 16ms): extent=%d diff=%d", ext160, waveRingDiff(at160, base, face, 8))
	if ext160 < 3 {
		t.Errorf("第二击后旧环没有继续: extent=%dpx，want >=3px（旧实现此处为 0）", ext160)
	}

	waveFrames(tt, 4) // 第一击 +224ms / 第二击 +80ms，双环都应可见
	at224 := uiuxCopy(tt.Image())
	ext224 := waveExtentLeft(at224, base, face)
	t.Logf("radio at 224ms (new ring 80ms): extent=%d diff=%d", ext224, waveRingDiff(at224, base, face, 8))
	if ext224 < 5 {
		t.Errorf("第一击 224ms 旧环没有保留外扩: extent=%dpx，want >=5px（旧实现第二击后仅新环 ~1px）", ext224)
	}
	if n := waveRingDiff(at224, base, face, 8); n == 0 {
		t.Error("224ms 双环同时期没有环像素")
	}

	waveFrames(tt, 5) // 第一击 +304ms（第一环到期） / 第二击 +160ms
	at304 := uiuxCopy(tt.Image())
	ext304 := waveExtentLeft(at304, base, face)
	t.Logf("radio at 304ms (first ring expired, second ring 160ms): extent=%d frames=%v", ext304, tt.FrameRequested())
	if !tt.FrameRequested() {
		t.Error("第一环 300ms 到期时第二环应仍存活并请求帧")
	}
	if ext304 < 3 {
		t.Errorf("第一环到期后第二环应继续外扩: extent=%dpx，want >=3px", ext304)
	}

	waveFrames(tt, 9) // 第一击 +448ms = 第二击 +304ms（第二环到期）
	done := uiuxCopy(tt.Image())
	if tt.FrameRequested() {
		t.Error("两环都到期后仍请求帧")
	}
	if n := waveRingDiff(done, base, face, 8); n != 0 {
		t.Errorf("两环都到期后仍留下 %d 个环像素", n)
	}
	if d := uiuxDiff(done, base); d != 0 {
		t.Errorf("两环都到期后整图未恢复 hover 稳定态: %d 像素差", d)
	}
	waveFrames(tt, 5)
	if tt.FrameRequested() {
		t.Error("Wave 结束后继续请求帧")
	}
	if d := uiuxDiff(uiuxCopy(tt.Image()), done); d != 0 {
		t.Errorf("Wave 结束后画面继续变化 %d 像素", d)
	}
	tt.Close()
}

// TestUIUXClickWaveStackTripleQuick 验证三次有效点击（间隔 96ms）留下三环：
// 第三击后第一环仍在（最外圈），第二环也在扩展；旧单环模型只会留下
// 第三击刚从 0 开始的一小圈。最后三环按其各自点击时间依次到期并恢复整图。
func TestUIUXClickWaveStackTripleQuick(t *testing.T) {
	val := ui.NewSignal("a")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.RadioGroup(func() {
				ant.Radio(val, "a", "甲")
				ant.Radio(val, "b", "乙")
			})
		})
	}, 360, 120)
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(ui.RoleRadio, "甲")
	if !ok {
		t.Fatal("未找到已选 Radio")
	}
	face := waveFaceInRow(a.Bounds, 16)
	center := ui.Point{X: a.Bounds.X + 8, Y: a.Bounds.Y + a.Bounds.H/2}
	tt.MoveTo(center)
	tt.Advance(300 * time.Millisecond)
	base := uiuxCopy(tt.Image())

	tt.ClickAt(center) // 第 1 击 +0
	waveFrames(tt, 6)  // +96ms
	tt.ClickAt(center) // 第 2 击 +112ms
	waveFrames(tt, 6)  // +208ms（环1=208ms, 环2=96ms）
	tt.ClickAt(center) // 第 3 击 +224ms（环1=224ms, 环2=112ms, 环3=0ms）
	atThird := uiuxCopy(tt.Image())
	extThird := waveExtentLeft(atThird, base, face)
	t.Logf("triple click at third click frame: extent=%d", extThird)
	if extThird < 5 {
		t.Errorf("第三击当帧应保留第一/第二环: extent=%dpx，want >=5px（旧实现为 0）", extThird)
	}
	tt.Frame() // +240ms（环1=240ms, 环2=128ms, 环3=16ms）
	at240 := uiuxCopy(tt.Image())
	ext240 := waveExtentLeft(at240, base, face)
	t.Logf("triple click at 240ms (rings 240/128/16ms): extent=%d diff=%d", ext240, waveRingDiff(at240, base, face, 8))
	if ext240 < 5 {
		t.Errorf("三次连点后环外扩 = %dpx，want >=5px（旧实现只剩第三击 ~0px）", ext240)
	}
	// 环3 在 +524ms 到期；帧格上 +528ms 是首个 >=300ms 的帧（环2 在 +416ms 到期）。
	waveFrames(tt, 18) // +528ms
	if tt.FrameRequested() {
		t.Error("三环都到期后仍请求帧")
	}
	done := uiuxCopy(tt.Image())
	if n := waveRingDiff(done, base, face, 8); n != 0 {
		t.Errorf("三环都到期后仍留下 %d 个环像素", n)
	}
	if d := uiuxDiff(done, base); d != 0 {
		t.Errorf("三环都到期后整图未恢复: %d 像素差", d)
	}
	waveFrames(tt, 4)
	if tt.FrameRequested() {
		t.Error("Wave 结束后继续请求帧")
	}
	if d := uiuxDiff(uiuxCopy(tt.Image()), done); d != 0 {
		t.Errorf("Wave 结束后画面继续变化 %d 像素", d)
	}
	tt.Close()
}

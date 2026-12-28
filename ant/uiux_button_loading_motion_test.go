package ant_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 本文件是 Round 257 动效审计 §2 的回归：ButtonLoadingSignal 让 loading 可在
// 运行时切换，并按 antd 6.7.2 Button 的 DefaultLoadingIcon / button/style 做
// 300ms 图标 width/opacity/scale/margin 过渡与 200ms 按钮 opacity 过渡。
// 采样统一用 tt.Advance(16ms)（它自带一帧 Frame）：信号在 T 时刻写入后，
// 第一次 Advance(16ms) 得到的画面对应 T+32ms，之后每次 Advance(d) 再前进 d+16ms。

// btnLoadingSample 记录某一帧里按钮的几何与像素指标。
type btnLoadingSample struct {
	img    *image.RGBA
	bounds ui.Rect
	label  ui.Rect
	// bg 是按钮左侧内边距里的纯底色采样点（Primary 实底上无文字/图标）。
	bg color.RGBA
	// ink 是标签左侧（加载槽区域）相对底色的墨量总和（R 通道正差）。
	ink int
}

func btnLoadingGeo(tt *ui.Tester, role, text string) (ui.Rect, ui.Rect, bool) {
	info, ok := tt.AccessByRole(ui.RoleButton, role)
	if !ok {
		return ui.Rect{}, ui.Rect{}, false
	}
	lr, ok := tt.Find(text)
	if !ok {
		return info.Bounds, ui.Rect{}, false
	}
	return info.Bounds, lr, true
}

func btnLoadingInk(img *image.RGBA, b, lr ui.Rect, bg color.RGBA) int {
	x0, x1 := int(b.X)+2, int(lr.X)-1
	y0, y1 := int(b.Y)+4, int(b.Y+b.H)-4
	sum := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			d := int(img.RGBAAt(x, y).R) - int(bg.R)
			if d > 0 {
				sum += d
			}
		}
	}
	return sum
}

func btnLoadingGrab(t *testing.T, tt *ui.Tester, role, text string) btnLoadingSample {
	t.Helper()
	b, lr, ok := btnLoadingGeo(tt, role, text)
	if !ok {
		t.Fatalf("找不到按钮 %q 或标签 %q", role, text)
	}
	img := uiuxCopy(tt.Image())
	bg := img.RGBAAt(int(b.X)+5, int(b.Y+b.H/2))
	return btnLoadingSample{img: img, bounds: b, label: lr, bg: bg, ink: btnLoadingInk(img, b, lr, bg)}
}

func btnLoadingRectDiff(a, b *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y) - 6; y < int(r.Y+r.H)+6; y++ {
		for x := int(r.X) - 6; x < int(r.X+r.W)+6; x++ {
			pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if absInt(int(pa.R)-int(pb.R)) > 1 || absInt(int(pa.G)-int(pb.G)) > 1 || absInt(int(pa.B)-int(pb.B)) > 1 {
				n++
			}
		}
	}
	return n
}

func btnLoadingAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// TestUIUXButtonLoadingSignalMotion 验证动态 loading 的展开与收起逐帧过渡：
// 宽高与布局稳定不重叠、图标/间距/透明度有中间态、200ms 按钮 opacity 中间值、
// 展开约 300ms 到位且最终与 Loading(true) 静态语义一致、收起后无残留且停帧。
func TestUIUXButtonLoadingSignalMotion(t *testing.T) {
	loading := ui.NewSignal(false)
	var theme *ui.Theme
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		theme = ui.Untrack(c.Theme)
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3))).Children(func() {
			ant.Button("提交任务", ant.Primary(), ant.ButtonLoadingSignal(loading),
				ant.AriaLabel("动态加载"), ant.OnClick(func() {}))
		})
	}
	tt := ui.NewTester(view, 480, 160)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	base := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	if tt.FrameRequested() {
		t.Fatal("动态 loading 初始 false 时不应请求动画帧")
	}
	if base.bounds.H != 32 {
		t.Fatalf("初始按钮高 = %v, want 32", base.bounds.H)
	}
	if base.ink != 0 {
		t.Fatalf("初始（非 loading）标签左侧槽区域应有 0 墨量，得到 %d", base.ink)
	}
	t.Logf("base bounds=%+v label=%+v bg=%+v", base.bounds, base.label, base.bg)

	loading.Set(true)
	// 信号写入于 T；第一次 Advance(16ms) 的画面是 T+32ms。
	tt.Advance(16 * time.Millisecond) // T+32ms
	s32 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	if !tt.FrameRequested() {
		t.Fatal("loading 开启后应请求帧（图标过渡/旋转）")
	}

	tt.Advance(48 * time.Millisecond) // T+96ms
	s96 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	if !tt.FrameRequested() {
		t.Fatal("loading 展开 96ms 时应仍在 300ms 过渡中")
	}

	tt.Advance(80 * time.Millisecond) // T+192ms
	s192 := btnLoadingGrab(t, tt, "动态加载", "提交任务")

	tt.Advance(96 * time.Millisecond) // T+304ms
	s304 := btnLoadingGrab(t, tt, "动态加载", "提交任务")

	tt.Advance(400 * time.Millisecond) // 旋转循环继续；布局/opacity 已停稳
	loaded := btnLoadingGrab(t, tt, "动态加载", "提交任务")

	const iconGap = 8.0
	font := internal.ControlFont(theme, ant.Middle)
	full := float64(font) + iconGap // 14 + 8 = 22

	// 高度始终 32，标签不越出按钮、也不与左侧加载槽重叠（label.X 就是槽右缘）。
	for name, sm := range map[string]btnLoadingSample{
		"base": base, "32ms": s32, "96ms": s96, "192ms": s192, "304ms": s304, "loaded": loaded,
	} {
		if sm.bounds.H != 32 {
			t.Errorf("%s: 按钮高 = %v, want 32（布局高度不应在过渡中抖动）", name, sm.bounds.H)
		}
		if sm.label.X < sm.bounds.X || sm.label.X+sm.label.W > sm.bounds.X+sm.bounds.W+0.5 {
			t.Errorf("%s: 标签 %+v 越出按钮 %+v（布局重叠/裁切）", name, sm.label, sm.bounds)
		}
		if btnLoadingAbs(float64(sm.bounds.Y-base.bounds.Y)) > 0.01 {
			t.Errorf("%s: 按钮 Y 从 %v 变为 %v", name, base.bounds.Y, sm.bounds.Y)
		}
	}

	// 宽度/标签位移单调增长，且中间帧既不是起点也不是终点（旧硬切会在首帧即到位）。
	shifts := []float64{
		float64(s32.label.X - base.label.X),
		float64(s96.label.X - base.label.X),
		float64(s192.label.X - base.label.X),
	}
	baseW := float64(base.bounds.W)
	widths := []float64{float64(s32.bounds.W), float64(s96.bounds.W), float64(s192.bounds.W)}
	t.Logf("label shift mid: 32ms=%.2f 96ms=%.2f 192ms=%.2f full=%.2f",
		shifts[0], shifts[1], shifts[2], full)
	t.Logf("button width mid: base=%.2f 32ms=%.2f 96ms=%.2f 192ms=%.2f final=%.2f",
		base.bounds.W, widths[0], widths[1], widths[2], loaded.bounds.W)
	for i := 0; i < 2; i++ {
		if !(shifts[i] > 0.2 && shifts[i] < shifts[i+1] && shifts[i+1] < full-0.2) {
			t.Errorf("标签位移中间态应单调且未到头：%.2f → %.2f（full %.2f）",
				shifts[i], shifts[i+1], full)
		}
		if !(widths[i] < widths[i+1] && widths[i+1] < baseW+full-0.2) {
			t.Errorf("按钮宽度中间态应单调且未到头：base=%.2f, widths=%.2f → %.2f（full %.2f）",
				baseW, widths[i], widths[i+1], baseW+full)
		}
	}
	// 中间进度对齐 antd motionEaseInOut(300ms)：T+96ms 时 p=ease(0.32)。
	p96 := float64(s96.label.X-base.label.X) / full
	t.Logf("T+96ms icon progress=%.3f want easeAntdInOut(0.32)=%.3f", p96, internal.EaseAntdInOut(0.32))
	if btnLoadingAbs(p96-float64(internal.EaseAntdInOut(0.32))) > 0.06 {
		t.Errorf("T+96ms 图标展开进度=%.3f，want motionEaseInOut(0.32)=%.3f（300ms）",
			p96, internal.EaseAntdInOut(0.32))
	}
	loadedW := float64(loaded.bounds.W)
	if loadedW < baseW+full-0.5 || loadedW > baseW+full+0.5 {
		t.Errorf("展开到位按钮宽 = %.2f, want base %.2f + %.0f = %.2f",
			loadedW, baseW, full, baseW+full)
	}
	if btnLoadingAbs(float64(loaded.label.X-base.label.X)-full) > 0.5 {
		t.Errorf("展开到位标签 X 位移 = %.2f, want %.2f", loaded.label.X-base.label.X, full)
	}

	// 加载图标像素：T+192ms（p≈0.82）墨量应明显处于 0 与终态之间；不是硬切。
	// 更早的中间帧（如 96ms，p≈0.15）图标被缩到约 2px 且 alpha 很低，在这套
	// 抗锯齿渲染里未见可计数墨点，由同帧标签位移/按钮宽度与 opacity 中间值证明
	// 不是硬切。
	t.Logf("icon ink: base=%d 32ms=%d 96ms=%d 192ms=%d 304ms=%d loaded=%d",
		base.ink, s32.ink, s96.ink, s192.ink, s304.ink, loaded.ink)
	if s32.ink > s96.ink || s96.ink > s192.ink || s192.ink > s304.ink {
		t.Errorf("加载图标墨量不应倒退：32ms=%d 96ms=%d 192ms=%d 304ms=%d",
			s32.ink, s96.ink, s192.ink, s304.ink)
	}
	if s192.ink < loaded.ink/20 || s192.ink > loaded.ink*90/100 {
		t.Errorf("T+192ms 加载图标墨量=%d 应是最终 %d 的明显中间值（非硬切/不可见）", s192.ink, loaded.ink)
	}

	// 按钮整体 opacity：0.65 目标走 200ms motionEaseInOut。用纯底色 R 通道
	// 在 base / mid / loaded 间求过渡进度（白色页面背景上混合）。
	op := func(sm btnLoadingSample) float64 {
		return float64(sm.bg.R-base.bg.R) / float64(loaded.bg.R-base.bg.R)
	}
	op32, op96, op192 := op(s32), op(s96), op(s192)
	t.Logf("opacity bg R: base=%d 32ms=%d 96ms=%d 192ms=%d loaded=%d; progress 32=%.3f 96=%.3f 192=%.3f",
		base.bg.R, s32.bg.R, s96.bg.R, s192.bg.R, loaded.bg.R, op32, op96, op192)
	if !(op32 > 0.01 && op32 < op96 && op96 < op192 && op192 < 0.99) {
		t.Errorf("按钮 opacity 应有中间渐变且递增：32ms=%.3f 96ms=%.3f 192ms=%.3f", op32, op96, op192)
	}
	if btnLoadingAbs(op96-float64(internal.EaseAntdInOut(96.0/200.0))) > 0.07 {
		t.Errorf("T+96ms 按钮 opacity 进度=%.3f, want motionEaseInOut(0.48)=%.3f（200ms）",
			op96, internal.EaseAntdInOut(0.48))
	}
	// loaded 的底色应是 0.65 不透明度（antd opacityLoading）的中间蓝，而非 50% 置灰。
	if loaded.bg.R < 90 || loaded.bg.R > 120 || loaded.bg.G < 150 || loaded.bg.G > 190 {
		t.Errorf("loading 终态底色=%v（期望 0.65 不透明度叠加白底，R≈103 G≈167）", loaded.bg)
	}
	// 终态与 304ms 布局一致（300ms 图标时长后到位；旋转像素除外）。
	if btnLoadingAbs(float64(s304.label.X-loaded.label.X)) > 0.01 || btnLoadingAbs(float64(s304.bounds.W-loaded.bounds.W)) > 0.01 {
		t.Errorf("T+304ms 图标过渡应已到位：304ms labelX=%.2f W=%.2f, loaded labelX=%.2f W=%.2f",
			s304.label.X, s304.bounds.W, loaded.label.X, loaded.bounds.W)
	}

	// 收起：T0 起 32 / 96 / 192 / 368ms 采样（收起时旋转停止，只剩余 300ms
	// 图标与 200ms opacity 过渡）。
	loading.Set(false)
	tt.Advance(16 * time.Millisecond) // T0+32
	e32 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	tt.Advance(48 * time.Millisecond) // T0+96
	e96 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	tt.Advance(80 * time.Millisecond) // T0+192
	e192 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	tt.Advance(160 * time.Millisecond) // T0+368
	e368 := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	if tt.FrameRequested() {
		t.Fatal("收起 368ms 后（300ms 图标 + 200ms opacity）不应再请求帧")
	}

	// 收起方向上标签位移（相对基线的 p*full）单调减小，且未在首帧直接消失。
	eShifts := []float64{
		float64(e32.label.X - base.label.X),
		float64(e96.label.X - base.label.X),
		float64(e192.label.X - base.label.X),
	}
	t.Logf("exit label shift (from base): 32ms=%.2f 96ms=%.2f 192ms=%.2f (full %.2f)",
		eShifts[0], eShifts[1], eShifts[2], full)
	for i := 0; i < 2; i++ {
		if !(eShifts[i] < full-0.2 && eShifts[i] > eShifts[i+1] && eShifts[i+1] > 0.2) {
			t.Errorf("收起时标签位移中间态应单调且未到头：%.2f → %.2f（full %.2f）",
				eShifts[i], eShifts[i+1], full)
		}
	}
	t.Logf("exit icon ink: 32ms=%d 96ms=%d 192ms=%d 368ms=%d", e32.ink, e96.ink, e192.ink, e368.ink)
	if e32.ink <= e96.ink || e96.ink <= e192.ink || e96.ink <= loaded.ink/20 || e96.ink >= loaded.ink*95/100 || e368.ink != 0 {
		t.Errorf("收起时加载图标墨量应递减并归零：32ms=%d 96ms=%d 192ms=%d 368ms=%d",
			e32.ink, e96.ink, e192.ink, e368.ink)
	}
	// 收起 opacity 中间值（与展开相反）。
	eop96 := float64(e96.bg.R-base.bg.R) / float64(loaded.bg.R-base.bg.R)
	t.Logf("exit opacity bg: 32ms=%d 96ms=%d 192ms=%d 368ms=%d; progress96=%.3f",
		e32.bg.R, e96.bg.R, e192.bg.R, e368.bg.R, eop96)
	if e32.bg.R <= e96.bg.R || e96.bg.R <= e192.bg.R || e96.bg.R >= loaded.bg.R || e96.bg.R <= base.bg.R || e192.bg.R > base.bg.R+3 {
		t.Errorf("收起时按钮 opacity 应有中间值：96ms R=%d, 192ms R=%d（base %d, loaded %d）",
			e96.bg.R, e192.bg.R, base.bg.R, loaded.bg.R)
	}
	if btnLoadingAbs(eop96-(1-float64(internal.EaseAntdInOut(96.0/200.0)))) > 0.07 {
		t.Errorf("收起 T+96ms opacity 剩余进度=%.3f, want 1-motionEaseInOut(0.48)=%.3f",
			eop96, 1-float64(internal.EaseAntdInOut(0.48)))
	}

	// 368ms 后回到基线：无残留 8px 间距、无图标墨量、几何/画面与初始一致。
	if e368.ink != 0 {
		t.Errorf("收起完成仍有 %d 图标墨量", e368.ink)
	}
	if btnLoadingAbs(float64(e368.label.X-base.label.X)) > 0.01 || btnLoadingAbs(float64(e368.bounds.W-base.bounds.W)) > 0.01 {
		t.Errorf("收起后标签/宽度未回原位：labelX=%.2f (base %.2f) W=%.2f (base %.2f)",
			e368.label.X, base.label.X, e368.bounds.W, base.bounds.W)
	}
	if n := btnLoadingRectDiff(base.img, e368.img, base.bounds); n != 0 {
		t.Errorf("收起后按钮区域仍有 %d 个像素与初始不同（残留 margin/icon/opacity）", n)
	}
	// 再打开一次，确认 Watch/旋转可重入且仍能展开到位。
	loading.Set(true)
	tt.Advance(400 * time.Millisecond)
	again := btnLoadingGrab(t, tt, "动态加载", "提交任务")
	if btnLoadingAbs(float64(again.bounds.W)-baseW-full) > 0.5 || again.ink == 0 {
		t.Errorf("第二次开启 loading 未到位：W=%.2f (want %.2f), ink=%d",
			again.bounds.W, baseW+full, again.ink)
	}
	if !tt.FrameRequested() {
		t.Error("loading 持续期间旋转应继续请求帧")
	}
}

// TestUIUXButtonLoadingSignalStaticParityAndReduceMotion：新 Option 初始 true
// 应与旧 Loading(true) 静态外观逐像素一致；ReduceMotion 下信号切换立即到位、
// 不旋转、不请求帧；静态 Loading(true) 的老路径仍保持 1s 旋转与 RM 静态图标。
func TestUIUXButtonLoadingSignalStaticParityAndReduceMotion(t *testing.T) {
	var theme *ui.Theme
	view := func(staticLoading bool, sig *ui.Signal[bool]) func() {
		return func() {
			ant.Apply(ant.Light())
			c := ui.Current()
			theme = ui.Untrack(c.Theme)
			ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3))).Children(func() {
				if staticLoading {
					ant.Button("提交任务", ant.Primary(), ant.Loading(true), ant.AriaLabel("提交任务按钮"))
				} else {
					ant.Button("提交任务", ant.Primary(), ant.ButtonLoadingSignal(sig), ant.AriaLabel("提交任务按钮"))
				}
			})
		}
	}

	// 静态旧路径：普通动效下 Loading(true) 仍是 1s 旋转循环。
	tOld := ui.NewTester(view(true, nil), 420, 140)
	defer tOld.Close()
	tOld.SetLocale("zh-Hans")
	tOld.Frame()
	if !tOld.FrameRequested() {
		t.Fatal("旧 Loading(true) 应继续请求旋转帧")
	}

	// ReduceMotion：静态 Loading(true) 与动态初始 true 均无帧请求，且图像一致。
	tStatic := ui.NewTester(view(true, nil), 420, 140)
	defer tStatic.Close()
	tStatic.SetLocale("zh-Hans")
	tStatic.SetReduceMotion(true)
	tStatic.Frame()
	tStatic.Frame()
	if tStatic.FrameRequested() || tStatic.Animating() {
		t.Fatal("ReduceMotion 下静态 Loading(true) 不应请求帧")
	}
	staticImg := uiuxCopy(tStatic.Image())
	staticB, staticL, ok := btnLoadingGeo(tStatic, "提交任务按钮", "提交任务")
	if !ok {
		t.Fatal("找不到静态 loading 按钮")
	}
	t.Logf("RM static bounds=%+v label=%+v", staticB, staticL)

	sig := ui.NewSignal(true)
	tDyn := ui.NewTester(view(false, sig), 420, 140)
	defer tDyn.Close()
	tDyn.SetLocale("zh-Hans")
	tDyn.SetReduceMotion(true)
	tDyn.Frame()
	tDyn.Frame()
	if tDyn.FrameRequested() || tDyn.Animating() {
		t.Fatal("ReduceMotion 下动态初始 true 不应请求帧/旋转")
	}
	dynImg := uiuxCopy(tDyn.Image())
	dynB, dynL, ok := btnLoadingGeo(tDyn, "提交任务按钮", "提交任务")
	if !ok {
		t.Fatal("找不到动态 loading 按钮")
	}
	t.Logf("RM dynamic bounds=%+v label=%+v diff=%d", dynB, dynL, uiuxDiff(staticImg, dynImg))
	if n := uiuxDiff(staticImg, dynImg); n != 0 {
		t.Errorf("ReduceMotion 下 ButtonLoadingSignal(初始 true) 与 Loading(true) 应有 %d 个像素不同，want 0", n)
	}
	if btnLoadingAbs(float64(dynB.W-staticB.W)) > 0.01 || btnLoadingAbs(float64(dynL.X-staticL.X)) > 0.01 {
		t.Errorf("RM 动态初始 true 几何与静态不一致：bounds %+v vs %+v, label %+v vs %+v",
			dynB, staticB, dynL, staticL)
	}

	// RM 下关闭：立即回到普通按钮（无图标、无残留间距），且不请求帧。
	sig.Set(false)
	tDyn.Advance(16 * time.Millisecond)
	if tDyn.FrameRequested() || tDyn.Animating() {
		t.Fatal("ReduceMotion 下动态 loading 关闭不应请求帧")
	}
	offB, offL, ok := btnLoadingGeo(tDyn, "提交任务按钮", "提交任务")
	if !ok {
		t.Fatal("关闭后找不到按钮")
	}
	if offB.W >= dynB.W-1 {
		t.Errorf("RM 关闭 loading 后按钮应立刻收回（W=%.2f, loading 时 %.2f）", offB.W, dynB.W)
	}
	baseW2 := float64(staticB.W) - (float64(internal.ControlFont(theme, ant.Middle)) + 8)
	if btnLoadingAbs(float64(offB.W)-baseW2) > 0.6 {
		t.Errorf("RM 关闭后宽度 = %.2f，应比 loading 时少 font+gap=22", offB.W)
	}
	offImg := uiuxCopy(tDyn.Image())
	bg := offImg.RGBAAt(int(offB.X)+5, int(offB.Y+offB.H/2))
	if bg.R < 15 || bg.R > 40 {
		t.Errorf("RM 关闭后按钮底色 R=%d，应恢复全不透明主色（不再 0.65）", bg.R)
	}
	if _, ok := tDyn.AccessByRole(ui.RoleButton, "提交任务按钮"); !ok {
		t.Error("关闭后按钮不可访问")
	}
	_ = offL

	// RM 再开启：立即满宽（无 300ms 过渡），图像回到静态 Loading(true) 一致。
	sig.Set(true)
	tDyn.Advance(16 * time.Millisecond)
	if tDyn.FrameRequested() || tDyn.Animating() {
		t.Fatal("ReduceMotion 下再次开启 loading 不应请求帧")
	}
	reB, reL, _ := btnLoadingGeo(tDyn, "提交任务按钮", "提交任务")
	reImg := uiuxCopy(tDyn.Image())
	t.Logf("RM reopen bounds=%+v label=%+v diff-vs-static=%d", reB, reL, uiuxDiff(staticImg, reImg))
	if btnLoadingAbs(float64(reB.W-dynB.W)) > 0.01 || btnLoadingAbs(float64(reL.X-dynL.X)) > 0.01 {
		t.Errorf("RM 再次开启应立即到位：bounds %+v (want %+v), label %+v (want %+v)",
			reB, dynB, reL, dynL)
	}
	if n := uiuxDiff(staticImg, reImg); n != 0 {
		t.Errorf("RM 再次开启后的画面与静态 Loading(true) 有 %d 个像素不同，want 0", n)
	}
}

// TestUIUXButtonLoadingSignalBlocksClickAndKeepsFocus：动态 loading 的点击
// 守卫按当前信号实时读取（不能闭包住初始值）；loading 期间仍可 Tab 聚焦、
// 不置为 Disabled；信号转回 false 后 OnClick 恢复，再次开启又立即拦截。
func TestUIUXButtonLoadingSignalBlocksClickAndKeepsFocus(t *testing.T) {
	loading := ui.NewSignal(false)
	clicks := 0
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3))).Children(func() {
			ant.Button("执行任务", ant.AriaLabel("任务按钮"),
				ant.ButtonLoadingSignal(loading), ant.OnClick(func() { clicks++ }))
		})
	}
	tt := ui.NewTester(view, 480, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused("任务按钮") {
		t.Fatal("Tab 未把焦点移到动态 loading 按钮")
	}

	loading.Set(true)
	tt.Advance(400 * time.Millisecond) // 过渡到位，旋转继续
	if !tt.Focused("任务按钮") {
		t.Error("loading 期间按钮应仍保持可聚焦（不是 Disabled）")
	}
	if err := tt.Click("任务按钮"); err != nil {
		t.Fatalf("点击 loading 按钮失败：%v", err)
	}
	if clicks != 0 {
		t.Fatalf("loading 期间 OnClick 被触发 %d 次，want 0", clicks)
	}

	loading.Set(false)
	tt.Advance(400 * time.Millisecond) // 300ms 图标 + 200ms opacity 均结束
	if err := tt.Click("任务按钮"); err != nil {
		t.Fatalf("点击恢复后的按钮失败：%v", err)
	}
	if clicks != 1 {
		t.Fatalf("loading 关闭后 OnClick 触发 %d 次，want 1（守卫仍读旧值？）", clicks)
	}

	// 第二次开启：守卫再次按当前信号生效；关闭后恢复；停稳后不再请求帧。
	loading.Set(true)
	tt.Advance(400 * time.Millisecond)
	if err := tt.Click("任务按钮"); err != nil {
		t.Fatalf("点击第二次 loading 按钮失败：%v", err)
	}
	if clicks != 1 {
		t.Fatalf("第二次 loading 期间 OnClick 仍应被拦截：clicks=%d，want 1", clicks)
	}
	loading.Set(false)
	tt.Advance(2200 * time.Millisecond) // 覆盖首次成功点击的 2s Wave 淡出
	if tt.FrameRequested() {
		t.Error("第二次收起、Wave 淡出并停稳后不应再请求帧")
	}
	if err := tt.Click("任务按钮"); err != nil {
		t.Fatalf("点击第二次恢复后的按钮失败：%v", err)
	}
	if clicks != 2 {
		t.Fatalf("第二次恢复后 OnClick 累计=%d，want 2", clicks)
	}
}

// TestUIUXButtonLoadingSignalExistingIconAndEndPlacement：antd DefaultLoadingIcon
// 的 existIcon 分支（已有 ButtonIcon）不展开图标宽度，只随根 opacity 过渡并
// 直接切换自定义图标 / LoadingOutlined；IconPlacementEnd 时镜像让位：标签
// 位置不动、按钮向右展开 font+gap。
func TestUIUXButtonLoadingSignalExistingIconAndEndPlacement(t *testing.T) {
	loading := ui.NewSignal(false)
	var theme *ui.Theme
	view := func() {
		ant.Apply(ant.Light())
		c := ui.Current()
		theme = ui.Untrack(c.Theme)
		ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3))).Children(func() {
			ant.Button("确认提交", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonLoadingSignal(loading),
				ant.AriaLabel("带图标按钮"))
			ant.Button("确认取消", ant.Primary(), ant.ButtonIconPlacement(ant.IconPlacementEnd),
				ant.ButtonLoadingSignal(loading), ant.AriaLabel("尾图标按钮"))
		})
	}
	tt := ui.NewTester(view, 480, 180)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	iconB, iconL, ok := btnLoadingGeo(tt, "带图标按钮", "确认提交")
	if !ok {
		t.Fatal("找不到带图标按钮")
	}
	endB, endL, ok := btnLoadingGeo(tt, "尾图标按钮", "确认取消")
	if !ok {
		t.Fatal("找不到尾图标按钮")
	}
	loading.Set(true)
	tt.Advance(400 * time.Millisecond)
	iconB1, iconL1, _ := btnLoadingGeo(tt, "带图标按钮", "确认提交")
	endB1, endL1, _ := btnLoadingGeo(tt, "尾图标按钮", "确认取消")
	if btnLoadingAbs(float64(iconB1.W-iconB.W)) > 0.01 || btnLoadingAbs(float64(iconL1.X-iconL.X)) > 0.01 {
		t.Errorf("existIcon 分支不应展开宽度：bounds %+v → %+v, label %+v → %+v",
			iconB, iconB1, iconL, iconL1)
	}
	full := float64(internal.ControlFont(theme, ant.Middle)) + 8
	if btnLoadingAbs(float64(endB1.W-endB.W)-full) > 0.6 {
		t.Errorf("IconPlacementEnd 展开后宽度增加 %.2f, want font+gap=%.0f（%v → %v）",
			float64(endB1.W-endB.W), full, endB, endB1)
	}
	if btnLoadingAbs(float64(endL1.X-endL.X)) > 0.01 {
		t.Errorf("IconPlacementEnd 的标签不应移动：%+v → %+v", endL, endL1)
	}
	// 已到位：两根按钮的底色都应到 0.65 不透明度（R≈104）。
	img := uiuxCopy(tt.Image())
	for name, b := range map[string]ui.Rect{"带图标按钮": iconB1, "尾图标按钮": endB1} {
		bg := img.RGBAAt(int(b.X)+5, int(b.Y+b.H/2))
		if bg.R < 90 || bg.R > 120 {
			t.Errorf("%s loading 终态底色 R=%d，应为 0.65 不透明度中间蓝（≈104）", name, bg.R)
		}
	}

	loading.Set(false)
	tt.Advance(400 * time.Millisecond)
	if tt.FrameRequested() {
		t.Error("收起停稳后不应再请求帧（existIcon/尾图标路径）")
	}
	iconB2, iconL2, _ := btnLoadingGeo(tt, "带图标按钮", "确认提交")
	endB2, endL2, _ := btnLoadingGeo(tt, "尾图标按钮", "确认取消")
	if btnLoadingAbs(float64(iconB2.W-iconB.W)) > 0.01 || btnLoadingAbs(float64(iconL2.X-iconL.X)) > 0.01 {
		t.Errorf("existIcon 收起后应回原位：bounds %+v vs %+v, label %+v vs %+v", iconB2, iconB, iconL2, iconL)
	}
	if btnLoadingAbs(float64(endB2.W-endB.W)) > 0.01 || btnLoadingAbs(float64(endL2.X-endL.X)) > 0.01 {
		t.Errorf("尾图标收起后应回原位：bounds %+v vs %+v, label %+v vs %+v", endB2, endB, endL2, endL)
	}
}

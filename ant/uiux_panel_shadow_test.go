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

// R257 §3：antd 6.7.2 boxShadowSecondary 是三层（alias.js:119-128），
// Select/Dropdown/Popover 面板无 border。本次修复用 internal.PanelShadows
// 统一三层阴影，FloatButton 复用。以下用例全部走真实 ui.Tester 渲染像素，
// 不只检查配置字段。

func psRGB(img *image.RGBA, x, y int) (int, int, int) {
	c := img.RGBAAt(x, y)
	return int(c.R), int(c.G), int(c.B)
}

func psWhite(r, g, b int) bool { return r >= 254 && g >= 254 && b >= 254 }

// psAssertPanelEdgeNoBorder 检查面板四条平边的第 1px 是面板白底，而不是
// 旧的 1px 灰色 t.Border（#d9d9d9）。取样点刻意避开圆角与气泡箭头。
func psAssertPanelEdgeNoBorder(t *testing.T, tt *ui.Tester, r ui.Rect, label string) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("没有渲染帧")
	}
	topX := int(r.X + r.W*3/4)
	midX := int(r.X + r.W/2)
	midY := int(r.Y + r.H/2)
	type probe struct {
		name string
		x, y int
	}
	probes := []probe{
		{"顶边", topX, int(r.Y)},
		{"底边", midX, int(r.Y+r.H) - 1},
		{"左边", int(r.X), midY},
		{"右边", int(r.X+r.W) - 1, midY},
	}
	for _, p := range probes {
		rr, gg, bb := psRGB(img, p.x, p.y)
		if !psWhite(rr, gg, bb) {
			t.Errorf("%s %s内缘第1px (x=%d,y=%d) = (%d,%d,%d)，应是无边框的面板白底；旧实现此处为 #d9d9d9 硬灰线", label, p.name, p.x, p.y, rr, gg, bb)
		}
	}
}

// psAssertPanelInteriorWhite 检查面板内部背景仍为 colorBgElevated 的亮色白。
func psAssertPanelInteriorWhite(t *testing.T, tt *ui.Tester, r ui.Rect, label string) {
	t.Helper()
	img := tt.Image()
	x := int(r.X+r.W) - 5 // 右侧内边距空白区，避开文字/选项内容
	for _, y := range []int{int(r.Y) + 5, int(r.Y + r.H/2), int(r.Y+r.H) - 5} {
		rr, gg, bb := psRGB(img, x, y)
		if !psWhite(rr, gg, bb) {
			t.Errorf("%s 面板内部 (x=%d,y=%d) = (%d,%d,%d)，背景应仍为亮色 colorBgElevated 白", label, x, y, rr, gg, bb)
		}
	}
}

// psAssertShadowReach 检查 boxShadowSecondary 第三层（0 9px 28px 8px）确实
// 延伸得比旧单层（0 6px 16px，约 20px 回白）更远：
//   - 底边向下 22..28px 的中心像素仍应是非白阴影；
//   - 阴影最后可见行至少到 bottom+28；
//   - bottom+64 已回到纯白（阴影不应无限蔓延）。
func psAssertShadowReach(t *testing.T, tt *ui.Tester, x, bottom int, label string) {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("没有渲染帧")
	}
	for _, off := range []int{22, 24, 26, 28} {
		rr, gg, bb := psRGB(img, x, bottom+off)
		if psWhite(rr, gg, bb) {
			t.Errorf("%s 底边下 %dpx 中心已回白 rgb=(%d,%d,%d)；旧单层阴影在此已消失，应仍可见 boxShadowSecondary 第三层", label, off, rr, gg, bb)
		}
	}
	last := bottom - 1
	for y := bottom; y < img.Bounds().Dy(); y++ {
		seen := false
		for xx := x - 16; xx <= x+16; xx++ {
			rr, gg, bb := psRGB(img, xx, y)
			if rr < 255 || gg < 255 || bb < 255 {
				seen = true
				break
			}
		}
		if seen {
			last = y
		}
	}
	if last-bottom < 28 {
		t.Errorf("%s 阴影最后可见行 = bottom+%d（bottom=%d），应至少延伸 28px（三层阴影；旧单层约 20px 就回白）", label, last-bottom, bottom)
	}
	if rr, gg, bb := psRGB(img, x, bottom+64); rr != 255 || gg != 255 || bb != 255 {
		t.Errorf("%s 底边下 64px 仍非纯白 rgb=(%d,%d,%d)，阴影延伸异常", label, rr, gg, bb)
	}
}

// TestUIUXPanelShadowsThreeLayers 直接核对共享 helper 返回 antd 6.7.2
// boxShadowSecondary 的三层参数与颜色：亮色/HighContrast 用黑 alpha
// .08/.12/.05；暗色保留 MyGo 方角阴影取舍，三层 alpha 均为 0。
func TestUIUXPanelShadowsThreeLayers(t *testing.T) {
	capture := func(t *testing.T, apply func()) *ui.Theme {
		t.Helper()
		var theme *ui.Theme
		tt := ui.NewTester(func() {
			apply()
			theme = ui.Current().Theme()
		}, 20, 20)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if theme == nil {
			t.Fatal("未取得当前主题")
		}
		return theme
	}
	cases := []struct {
		name  string
		apply func()
		dark  bool
	}{
		{"Light", func() { ant.Apply(ant.Light()) }, false},
		{"HighContrast", func() { ant.Apply(ant.HighContrast()) }, false},
		{"Dark", func() { ant.Apply(ant.Dark()) }, true},
	}
	want := []struct {
		x, y, blur, spread float32
		alpha              float32
	}{
		{0, 6, 16, 0, 0.08},
		{0, 3, 6, -4, 0.12},
		{0, 9, 28, 8, 0.05},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			theme := capture(t, tc.apply)
			if got := internal.IsDark(theme); got != tc.dark {
				t.Fatalf("IsDark(%s)=%v，want %v", tc.name, got, tc.dark)
			}
			shadows := internal.PanelShadows(theme)
			if len(shadows) != 3 {
				t.Fatalf("PanelShadows(%s) 返回 %d 层，want 3 层 antd boxShadowSecondary（旧实现只有 1 层）", tc.name, len(shadows))
			}
			for i, w := range want {
				sh := shadows[i]
				if sh.X != w.x || sh.Y != w.y || sh.Blur != w.blur || sh.Spread != w.spread {
					t.Errorf("PanelShadows(%s)[%d] = x%.0f y%.0f blur%.0f spread%.0f，want x%.0f y%.0f blur%.0f spread%.0f",
						tc.name, i, sh.X, sh.Y, sh.Blur, sh.Spread, w.x, w.y, w.blur, w.spread)
				}
				if tc.dark {
					if sh.Color.A != 0 {
						t.Errorf("PanelShadows(%s)[%d] alpha=%d，暗色应保留全透明方角阴影取舍", tc.name, i, sh.Color.A)
					}
					continue
				}
				if sh.Color.R != 0 || sh.Color.G != 0 || sh.Color.B != 0 {
					t.Errorf("PanelShadows(%s)[%d] 基色=(%d,%d,%d)，antd colorShadow 亮色应为纯黑",
						tc.name, i, sh.Color.R, sh.Color.G, sh.Color.B)
				}
				if got := float32(sh.Color.A) / 255; math.Abs(float64(got-w.alpha)) > 0.006 {
					t.Errorf("PanelShadows(%s)[%d] alpha=%.3f（A=%d），want %.2f", tc.name, i, got, sh.Color.A, w.alpha)
				}
			}
		})
	}
}

// TestUIUXPanelShadowSecondarySelectLight 回归 R257 §3：Select 下拉面板
// （PopupPanelSlide）亮色无 1px 灰边框、仍保持原尺寸/内容位置/白底，且底边
// 下方 22..28px 仍有非白阴影（旧单层已回白）。真实 480×360 画布。
func TestUIUXPanelShadowSecondarySelectLight(t *testing.T) {
	city := ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Select(city, []string{"北京", "上海", "广州"})
		})
	}, 480, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	trigger, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到 Select 触发器")
	}
	tt.ClickAt(trigger.Bounds.Center())
	uiuxSelSettle(tt)
	var panel ui.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList {
			panel, found = a, true
			break
		}
	}
	if !found {
		t.Fatal("打开 Select 后未找到下拉列表（RoleList）")
	}
	r := panel.Bounds
	// 几何不变：x 与触发器左对齐、宽一致、顶边 = 触发器底 + 4 间距；
	// 3 项 × 32 + 上下 padding 4×2 + 1px 透明占位边框 × 2 = 106。
	if math.Abs(float64(r.X-trigger.Bounds.X)) > 0.01 ||
		math.Abs(float64(r.W-trigger.Bounds.W)) > 0.01 ||
		math.Abs(float64(r.Y-(trigger.Bounds.Y+trigger.Bounds.H+4))) > 0.01 ||
		math.Abs(float64(r.H-106)) > 0.01 {
		t.Errorf("Select 面板几何变化：popup=%+v trigger=%+v，want x=%.0f y=%.0f w=%.0f h=106",
			r, trigger.Bounds, trigger.Bounds.X, trigger.Bounds.Y+trigger.Bounds.H+4, trigger.Bounds.W)
	}
	// 选项内容位置不变：首项应仍在面板内 5px（4px padding + 1px 占位边框）处。
	first, ok := tt.Find("北京")
	if !ok {
		t.Fatal("找不到首项「北京」")
	}
	if math.Abs(float64(first.X-(r.X+5))) > 0.01 || math.Abs(float64(first.Y-(r.Y+5))) > 0.01 ||
		math.Abs(float64(first.W-(r.W-10))) > 0.01 || math.Abs(float64(first.H-32)) > 0.01 {
		t.Errorf("Select 首项几何变化：%+v，want x=%.0f y=%.0f w=%.0f h=32", first, r.X+5, r.Y+5, r.W-10)
	}

	psAssertPanelInteriorWhite(t, tt, r, "Select 面板")
	psAssertPanelEdgeNoBorder(t, tt, r, "Select 面板")
	psAssertShadowReach(t, tt, int(r.X+r.W/2), int(r.Y+r.H), "Select 面板")
}

// TestUIUXPanelShadowSecondaryPopoverLight 覆盖 PopupPanel（非 slide）路径：
// Popover 亮色气泡去边框、白底不变，底部三层阴影延伸。箭头 1px 描边已移除
// （见 uiux_popover_panel_arrows_test.go / uiux_popover_arrow_clean_test.go）；
// 本断言仍取样避开箭头，只验证面板与阴影。
func TestUIUXPanelShadowSecondaryPopoverLight(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
			ant.Popover(func() {
				ant.Button("显示气泡", ant.OnClick(func() { open.Set(true) }))
			}, open, func() { ant.Paragraph("气泡正文内容") }, ant.PopoverTitle("气泡标题"))
		})
	}, 480, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示气泡"); err != nil {
		t.Fatalf("打开 Popover 失败：%v", err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	var panel ui.AccessInfo
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RolePopup {
			panel, found = a, true
			break
		}
	}
	if !found || panel.Bounds.W <= 0 || panel.Bounds.H <= 0 {
		t.Fatal("打开 Popover 后未找到可见的 RolePopup 面板")
	}
	r := panel.Bounds
	psAssertPanelInteriorWhite(t, tt, r, "Popover 气泡")
	psAssertPanelEdgeNoBorder(t, tt, r, "Popover 气泡")
	psAssertShadowReach(t, tt, int(r.X+r.W/2), int(r.Y+r.H), "Popover 气泡")
}

// TestUIUXFloatButtonShadowSecondary 回归 R257 §3：FloatButton 复用
// boxShadowSecondary 三层，底部阴影比旧单层延伸更远；按钮 40×40 几何
// 与位置保持不变。default 与 primary 共用同一阴影路径，一并覆盖。
func TestUIUXFloatButtonShadowSecondary(t *testing.T) {
	cases := []struct {
		name string
		opts []ant.FloatButtonOption
	}{
		{"default", []ant.FloatButtonOption{ant.FloatInline()}},
		{"primary", []ant.FloatButtonOption{ant.FloatInline(), ant.FloatPrimary()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Width(s.Fill), s.Padding(24)).Children(func() {
					ant.FloatButton(tc.opts...)
				})
			}, 240, 180)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			var btn ui.AccessInfo
			found := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && (!found || a.Bounds.W > btn.Bounds.W) {
					btn, found = a, true
				}
			}
			if !found {
				t.Fatal("未找到 FloatButton 按钮")
			}
			b := btn.Bounds
			if math.Abs(float64(b.W-40)) > 0.01 || math.Abs(float64(b.H-40)) > 0.01 ||
				math.Abs(float64(b.X-24)) > 0.01 || math.Abs(float64(b.Y-24)) > 0.01 {
				t.Errorf("FloatButton 几何变化：%+v，want x=24 y=24 w=40 h=40", b)
			}
			psAssertShadowReach(t, tt, int(b.X+b.W/2), int(b.Y+b.H), "FloatButton")
		})
	}
}

// TestUIUXPanelShadowDarkKeepsBorder 固定暗色取舍：PanelShadows 全透明以
// 规避 MyGo 方角阴影露角，面板继续保留 1px t.Border 描边补偿，尺寸不变，
// 底边外不再画任何阴影。亮色才切换为无硬灰线 + 三层阴影。
func TestUIUXPanelShadowDarkKeepsBorder(t *testing.T) {
	city := ui.NewSignal("")
	var theme *ui.Theme
	tt := ui.NewTester(func() {
		ant.Apply(ant.Dark())
		theme = ui.Current().Theme()
		ui.Column().Style(s.Width(s.Fill), s.Padding(16)).Children(func() {
			ant.Select(city, []string{"北京", "上海", "广州"})
		})
	}, 480, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	trigger, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, "")
	if !ok {
		t.Fatal("未找到暗色 Select 触发器")
	}
	tt.ClickAt(trigger.Bounds.Center())
	uiuxSelSettle(tt)
	var r ui.Rect
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList {
			r, found = a.Bounds, true
			break
		}
	}
	if !found {
		t.Fatal("未找到暗色 Select 下拉列表")
	}
	if math.Abs(float64(r.H-106)) > 0.01 {
		t.Errorf("暗色面板高 = %.2f，want 106（保留 1px 实色边框，尺寸与亮色一致）", r.H)
	}
	img := tt.Image()
	cx := int(r.X + r.W/2)
	wantBorder := theme.Border
	top := func(x, y int) (uint8, uint8, uint8) {
		c := img.RGBAAt(x, y)
		return c.R, c.G, c.B
	}
	tr, tg, tb := top(cx, int(r.Y))
	br, bg, bb := top(cx, int(r.Y+r.H)-1)
	if math.Abs(float64(int(tr)-int(wantBorder.R))) > 2 || math.Abs(float64(int(tg)-int(wantBorder.G))) > 2 || math.Abs(float64(int(tb)-int(wantBorder.B))) > 2 {
		t.Errorf("暗色面板顶边第1px=(%d,%d,%d)，应保留 1px t.Border 描边 (%d,%d,%d)", tr, tg, tb, wantBorder.R, wantBorder.G, wantBorder.B)
	}
	if math.Abs(float64(int(br)-int(wantBorder.R))) > 2 || math.Abs(float64(int(bg)-int(wantBorder.G))) > 2 || math.Abs(float64(int(bb)-int(wantBorder.B))) > 2 {
		t.Errorf("暗色面板底边第1px=(%d,%d,%d)，应保留 1px t.Border 描边 (%d,%d,%d)", br, bg, bb, wantBorder.R, wantBorder.G, wantBorder.B)
	}
	page := img.RGBAAt(2, 2)
	for _, off := range []int{0, 1, 4, 12, 24} {
		rr, gg, bb2 := psRGB(img, cx, int(r.Y+r.H)+off)
		if rr != int(page.R) || gg != int(page.G) || bb2 != int(page.B) {
			t.Errorf("暗色面板底边下 %dpx=(%d,%d,%d)，应为页面底色 (%d,%d,%d)（暗色阴影全透明，不应出现方角阴影）", off, rr, gg, bb2, page.R, page.G, page.B)
		}
	}
}

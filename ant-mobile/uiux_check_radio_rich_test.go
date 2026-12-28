package antmobile

import (
	"bytes"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxCRNewTester 在 Light 主题、390 宽下构建并稳定渲染视图。
func uiuxCRNewTester(t *testing.T, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, h)
	for i := 0; i < 4; i++ {
		tt.Frame()
	}
	t.Cleanup(tt.Close)
	return tt
}

func uiuxCRAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// uiuxCRSameImage 要求两张渲染结果逐像素一致；否则报告首个差异像素。
func uiuxCRSameImage(t *testing.T, got, want *ui.Tester, what string) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

// uiuxCRHasColor 在 rect 内找近似目标色的像素（容差容忍字形抗锯齿）。
func uiuxCRHasColor(tt *ui.Tester, r ui.Rect, c s.Color, tol int) bool {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if uiuxCRAbs(int(p.R)-int(c.R)) <= tol &&
				uiuxCRAbs(int(p.G)-int(c.G)) <= tol &&
				uiuxCRAbs(int(p.B)-int(c.B)) <= tol {
				return true
			}
		}
	}
	return false
}

// uiuxCRLumaMin 返回 rect 内像素 (R+G+B)/3 的最小值；用于比较禁用 40%
// 淡化前后文字/徽标的明暗变化。
func uiuxCRLumaMin(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	lo := 256
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			lum := (int(p.R) + int(p.G) + int(p.B)) / 3
			if lum < lo {
				lo = lum
			}
		}
	}
	return lo
}

// uiuxCRRichLabel 构建 Icon + 继承槽内文字色/字号/行高的 Text + Badge 的富标签。
func uiuxCRRichLabel(text, badge string) func() ui.Element {
	return func() ui.Element {
		return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
			Icon(IconStarFill, IconSizeDIP(16))
			ui.Text(text)
			if badge != "" {
				Badge(badge)
			}
		})
	}
}

// uiuxCRCheckRowRect 断言文字节点位于图标/前间距之后、明显在窄宽内；返回文字
// 节点矩形供后续颜色与换行检查。
func uiuxCRCheckRowRect(t *testing.T, tt *ui.Tester, row ui.Rect, visible, what string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(visible)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("%s: 找不到可见文字 %q: ok=%v rect=%+v", what, visible, ok, r)
	}
	wantX := row.X + checkboxSize + dip8
	if r.X < wantX-0.5 {
		t.Fatalf("%s: 文字 %q 应位于图标与 8px 前间距之后: x=%.2f want>=%.2f", what, visible, r.X, wantX)
	}
	if r.X+r.W > 390.5 {
		t.Fatalf("%s: 文字 %q 超出 390 视窗: right=%.2f", what, visible, r.X+r.W)
	}
	if r.Y < row.Y-0.5 || r.Y+r.H > row.Y+row.H+0.5 {
		t.Fatalf("%s: 文字 %q 被行裁剪: text=%+v row=%+v", what, visible, r, row)
	}
	return r
}

// TestUIUXMobileCheckboxRichLabel：Checkbox 富标签（Icon+Text+Badge）可见并占据
// 标签槽；label 字符串保持可访问名/选中状态；标签文字与 Badge 均可点击切换；
// Space/Enter 键盘切换；方向键不误触；标签继承普通文字色（选中也不变主色），
// 单行高度与原字符串标签一致。
func TestUIUXMobileCheckboxRichLabel(t *testing.T) {
	tok := Light()
	base := uiuxCRNewTester(t, 100, func() {
		Checkbox(ui.NewSignal(false), "会员专享权益")
	})
	baseRow, ok := base.AccessByRole(ui.RoleCheckBox, "会员专享权益")
	if !ok {
		t.Fatal("基准 Checkbox 缺少 RoleCheckBox")
	}

	checked := ui.NewSignal(false)
	changes, clicks := 0, 0
	tt := uiuxCRNewTester(t, 180, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Checkbox(checked, "会员专享权益",
				CheckboxLabelContent(uiuxCRRichLabel("会员专享", "3")),
				CheckboxOnChange(func() { changes++ }),
				CheckboxOnClick(func() { clicks++ }))
		})
	})
	row, ok := tt.AccessByRole(ui.RoleCheckBox, "会员专享权益")
	if !ok {
		t.Fatalf("富标签 Checkbox 应保留 RoleCheckBox 与 label 名: AccessAll=%+v", tt.AccessAll())
	}
	if row.Name != "会员专享权益" {
		t.Fatalf("读屏名应为 label 字符串，不是富内容文字: got=%q", row.Name)
	}
	if row.Checked || !row.Focusable || row.Disabled {
		t.Fatalf("初始富标签 Checkbox 状态异常: %+v", row)
	}
	if math.Abs(float64(row.Bounds.H-baseRow.Bounds.H)) > 0.1 {
		t.Fatalf("单行富标签不应改变行高: rich=%.2f old=%.2f", row.Bounds.H, baseRow.Bounds.H)
	}

	textRect := uiuxCRCheckRowRect(t, tt, row.Bounds, "会员专享", "Checkbox 富标签文字")
	badgeRect, ok := tt.Find("3")
	if !ok || badgeRect.W <= 0 || badgeRect.H <= 0 {
		t.Fatalf("Checkbox 富标签 Badge 不可见: ok=%v rect=%+v", ok, badgeRect)
	}
	if badgeRect.X < textRect.X+textRect.W-0.5 {
		t.Fatalf("Badge 应在文字右侧: text=%+v badge=%+v", textRect, badgeRect)
	}
	if badgeRect.X+badgeRect.W > row.Bounds.X+row.Bounds.W+0.5 {
		t.Fatalf("Badge 应位于行内: badge=%+v row=%+v", badgeRect, row.Bounds)
	}
	iconRect := ui.Rect{
		X: row.Bounds.X + checkboxSize + dip8,
		Y: row.Bounds.Y,
		W: textRect.X - (row.Bounds.X + checkboxSize + dip8),
		H: row.Bounds.H,
	}
	if iconRect.W < 15.5 || !uiuxCRHasColor(tt, iconRect, tok.Text, 40) {
		t.Fatalf("富标签图标应可见且继承普通文字色: iconRect=%+v", iconRect)
	}
	if !uiuxCRHasColor(tt, row.Bounds, tok.Highlight, 10) {
		t.Fatal("Checkbox 富标签中应可见主题 Highlight 色 Badge")
	}
	if !uiuxCRHasColor(tt, textRect, tok.Text, 40) || uiuxCRHasColor(tt, textRect, tok.Primary, 20) {
		t.Fatalf("非选中 Checkbox 富标签文字应继承普通文字色 %v: rect=%+v", tok.Text, textRect)
	}

	if err := tt.Click("会员专享"); err != nil {
		t.Fatalf("点击富标签文字失败: %v", err)
	}
	tt.Frame()
	if !checked.Get() || changes != 1 || clicks != 1 {
		t.Fatalf("点富标签文字应切换: checked=%v changes=%d clicks=%d, want true/1/1", checked.Get(), changes, clicks)
	}
	row, ok = tt.AccessByRole(ui.RoleCheckBox, "会员专享权益")
	if !ok || !row.Checked || row.Name != "会员专享权益" {
		t.Fatalf("切换后 RoleCheckBox 名/Checked 异常: ok=%v row=%+v", ok, row)
	}
	textRect = uiuxCRCheckRowRect(t, tt, row.Bounds, "会员专享", "选中后 Checkbox 富标签文字")
	if !uiuxCRHasColor(tt, textRect, tok.Text, 40) || uiuxCRHasColor(tt, textRect, tok.Primary, 20) {
		t.Fatalf("选中 Checkbox 不应把富标签文字变为主色: rect=%+v", textRect)
	}

	if err := tt.Click("3"); err != nil {
		t.Fatalf("点击 Badge 失败: %v", err)
	}
	tt.Frame()
	if checked.Get() || changes != 2 || clicks != 2 {
		t.Fatalf("点 Badge 也应切换整项: checked=%v changes=%d clicks=%d, want false/2/2", checked.Get(), changes, clicks)
	}

	if err := tt.Focus("会员专享权益"); err != nil {
		t.Fatalf("聚焦富标签 Checkbox 失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !checked.Get() || changes != 3 || clicks != 3 {
		t.Fatalf("Space 应切换富标签 Checkbox: checked=%v changes=%d clicks=%d", checked.Get(), changes, clicks)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if checked.Get() || changes != 4 || clicks != 4 {
		t.Fatalf("Enter 应切换富标签 Checkbox: checked=%v changes=%d clicks=%d", checked.Get(), changes, clicks)
	}
	// 既有 Checkbox 没有方向键导航：方向键不得误触切换/回调。
	beforeChecked, beforeChanges, beforeClicks := checked.Get(), changes, clicks
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		tt.Key(0, k)
		tt.Frame()
	}
	if checked.Get() != beforeChecked || changes != beforeChanges || clicks != beforeClicks {
		t.Fatalf("方向键不应误触 Checkbox: checked=%v changes=%d clicks=%d", checked.Get(), changes, clicks)
	}
}

// TestUIUXMobileRadioRichLabel：Radio 富标签（Icon+Text+Badge）可见；点击富标签
// 文字/Badge 与 Space 选中；已选项的 OnClick 仍触发而 OnChange 不重复；选中态
// 不改标签文字色（仍是普通文字色）且行高与旧字符串一致；方向键不误触。
func TestUIUXMobileRadioRichLabel(t *testing.T) {
	tok := Light()
	base := uiuxCRNewTester(t, 100, func() {
		Radio(ui.NewSignal(0), 0, "标准配送")
	})
	baseRow, ok := base.AccessByRole(ui.RoleRadio, "标准配送")
	if !ok {
		t.Fatal("基准 Radio 缺少 RoleRadio")
	}

	sel := ui.NewSignal(0)
	changes, clicks := 0, 0
	tt := uiuxCRNewTester(t, 180, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Radio(sel, 0, "标准配送选项",
				RadioLabelContent(uiuxCRRichLabel("标准配送", "含")),
				RadioOnChange(func() { changes++ }),
				RadioOnClick(func() { clicks++ }))
			Radio(sel, 1, "配送方式选项",
				RadioLabelContent(uiuxCRRichLabel("闪电送", "新")),
				RadioOnChange(func() { changes++ }),
				RadioOnClick(func() { clicks++ }))
		})
	})
	row0, ok := tt.AccessByRole(ui.RoleRadio, "标准配送选项")
	if !ok || !row0.Checked || !row0.Focusable {
		t.Fatalf("初始标准配送应为 checked/focusable RoleRadio: ok=%v row=%+v", ok, row0)
	}
	if math.Abs(float64(row0.Bounds.H-baseRow.Bounds.H)) > 0.1 {
		t.Fatalf("单行富标签不应改变 Radio 行高: rich=%.2f old=%.2f", row0.Bounds.H, baseRow.Bounds.H)
	}
	row1, ok := tt.AccessByRole(ui.RoleRadio, "配送方式选项")
	if !ok || row1.Checked {
		t.Fatalf("初始配送方式应为未选中 RoleRadio: ok=%v row=%+v", ok, row1)
	}

	text0 := uiuxCRCheckRowRect(t, tt, row0.Bounds, "标准配送", "选中 Radio 富标签文字")
	if !uiuxCRHasColor(tt, text0, tok.Text, 40) || uiuxCRHasColor(tt, text0, tok.Primary, 20) {
		t.Fatalf("选中 Radio 富标签文字仍应继承普通文字色（不改主色）: rect=%+v", text0)
	}
	text1 := uiuxCRCheckRowRect(t, tt, row1.Bounds, "闪电送", "未选中 Radio 富标签文字")
	if !uiuxCRHasColor(tt, text1, tok.Text, 40) {
		t.Fatalf("未选中 Radio 富标签文字应为普通文字色: rect=%+v", text1)
	}
	badge1, ok := tt.Find("新")
	if !ok || badge1.W <= 0 || badge1.X < text1.X+text1.W-0.5 || badge1.X+badge1.W > row1.Bounds.X+row1.Bounds.W+0.5 {
		t.Fatalf("Radio 富标签 Badge 应可见且在行内右侧: ok=%v badge=%+v text=%+v row=%+v", ok, badge1, text1, row1.Bounds)
	}
	if !uiuxCRHasColor(tt, row1.Bounds, tok.Highlight, 10) {
		t.Fatal("Radio 富标签中应可见主题 Highlight 色 Badge")
	}
	iconRect := ui.Rect{
		X: row1.Bounds.X + checkboxSize + dip8,
		Y: row1.Bounds.Y,
		W: text1.X - (row1.Bounds.X + checkboxSize + dip8),
		H: row1.Bounds.H,
	}
	if iconRect.W < 15.5 || !uiuxCRHasColor(tt, iconRect, tok.Text, 40) {
		t.Fatalf("Radio 富标签图标应可见且继承普通文字色: iconRect=%+v", iconRect)
	}

	if err := tt.Click("闪电送"); err != nil {
		t.Fatalf("点击未选中 Radio 的富标签文字失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 1 || changes != 1 || clicks != 1 {
		t.Fatalf("点富标签文字应选中: sel=%d changes=%d clicks=%d, want 1/1/1", sel.Get(), changes, clicks)
	}
	row0, _ = tt.AccessByRole(ui.RoleRadio, "标准配送选项")
	row1, _ = tt.AccessByRole(ui.RoleRadio, "配送方式选项")
	if row0.Checked || !row1.Checked || row1.Name != "配送方式选项" {
		t.Fatalf("切换后 RoleRadio 名/Checked 异常: 甲=%+v 乙=%+v", row0, row1)
	}
	text1 = uiuxCRCheckRowRect(t, tt, row1.Bounds, "闪电送", "选中后 Radio 富标签文字")
	if !uiuxCRHasColor(tt, text1, tok.Text, 40) || uiuxCRHasColor(tt, text1, tok.Primary, 20) {
		t.Fatalf("选中 Radio 富标签文字仍应为普通文字色: rect=%+v", text1)
	}

	// 已选中项：点击 Badge 仍触发 OnClick（既有语义），但 OnChange 不重复。
	if err := tt.Click("新"); err != nil {
		t.Fatalf("点击已选 Radio 的 Badge 失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 1 || changes != 1 || clicks != 2 {
		t.Fatalf("点已选 Radio Badge: sel=%d changes=%d clicks=%d, want 1/1/2", sel.Get(), changes, clicks)
	}

	if err := tt.Focus("标准配送选项"); err != nil {
		t.Fatalf("聚焦 Radio 富标签行失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if sel.Get() != 0 || changes != 2 || clicks != 3 {
		t.Fatalf("Space 应选中标准配送: sel=%d changes=%d clicks=%d, want 0/2/3", sel.Get(), changes, clicks)
	}
	// 既有 Radio(Group) 无方向键导航：方向键不得改变选中或触发回调。
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		tt.Key(0, k)
		tt.Frame()
	}
	if sel.Get() != 0 || changes != 2 || clicks != 3 {
		t.Fatalf("方向键不应误触 Radio: sel=%d changes=%d clicks=%d", sel.Get(), changes, clicks)
	}
}

// TestUIUXMobileCheckboxRadioRichFallback：未传 Option、显式 nil、builder 返回
// 零值 Element 都回退旧 ui.Text(label) 路径并与旧路径整图逐像素一致；非 nil
// builder 优先于 label 字符串显示富节点，label 字符串仍只作为可访问名。
func TestUIUXMobileCheckboxRadioRichFallback(t *testing.T) {
	t.Run("CheckboxFallbackPixel", func(t *testing.T) {
		newTT := func(opts ...CheckboxOption) *ui.Tester {
			sig := ui.NewSignal(false)
			return uiuxCRNewTester(t, 120, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
					Checkbox(sig, "回退标签", opts...)
				})
			})
		}
		base := newTT()
		nilOpt := newTT(CheckboxLabelContent(nil))
		zero := newTT(CheckboxLabelContent(func() ui.Element { return ui.Element{} }))
		uiuxCRSameImage(t, nilOpt, base, "CheckboxLabelContent(nil) 应与未传整图一致")
		uiuxCRSameImage(t, zero, base, "CheckboxLabelContent 返回零值 Element 应与旧文本路径逐像素一致")
		for name, tt := range map[string]*ui.Tester{"base": base, "nil": nilOpt, "zero": zero} {
			if !tt.HasText("回退标签") {
				t.Fatalf("%s: 回退路径应显示旧文本: texts=%v", name, tt.Texts())
			}
			info, ok := tt.AccessByRole(ui.RoleCheckBox, "回退标签")
			if !ok || info.Checked || !info.Focusable {
				t.Fatalf("%s: 回退路径 RoleCheckBox 异常: ok=%v info=%+v", name, ok, info)
			}
		}
	})
	t.Run("RadioFallbackPixel", func(t *testing.T) {
		newTT := func(opts ...RadioOption) *ui.Tester {
			return uiuxCRNewTester(t, 120, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
					Radio(ui.NewSignal(0), 0, "回退标签", opts...)
				})
			})
		}
		base := newTT()
		nilOpt := newTT(RadioLabelContent(nil))
		zero := newTT(RadioLabelContent(func() ui.Element { return ui.Element{} }))
		uiuxCRSameImage(t, nilOpt, base, "RadioLabelContent(nil) 应与未传整图一致")
		uiuxCRSameImage(t, zero, base, "RadioLabelContent 返回零值 Element 应与旧文本路径逐像素一致")
		for name, tt := range map[string]*ui.Tester{"base": base, "nil": nilOpt, "zero": zero} {
			if !tt.HasText("回退标签") {
				t.Fatalf("%s: 回退路径应显示旧文本: texts=%v", name, tt.Texts())
			}
			info, ok := tt.AccessByRole(ui.RoleRadio, "回退标签")
			if !ok || !info.Checked || !info.Focusable {
				t.Fatalf("%s: 回退路径 RoleRadio 异常: ok=%v info=%+v", name, ok, info)
			}
		}
	})
	t.Run("RichPreferredOverLabel", func(t *testing.T) {
		newTT := func(checkName, radioName string) *ui.Tester {
			return uiuxCRNewTester(t, 140, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
					Checkbox(ui.NewSignal(false), checkName, CheckboxLabelContent(uiuxCRRichLabel("富节点文字", "5")))
					Radio(ui.NewSignal(0), 1, radioName, RadioLabelContent(uiuxCRRichLabel("单选富节点文字", "6")))
				})
			})
		}
		tt := newTT("字符串名", "单选字符串名")
		other := newTT("另一个复选名", "另一个单选名")
		// 可访问名不参与绘制：只替换 label 字符串时整图应完全一致，证明旧
		// 字符串不会与富节点一起被重复画到可见标签区。
		uiuxCRSameImage(t, other, tt, "label 字符串只作可访问名，不应改变富标签可见图像")
		if !tt.HasText("富节点文字") || !tt.HasText("5") {
			t.Fatalf("Checkbox 应显示富节点文字与 Badge: texts=%v", tt.Texts())
		}
		if !tt.HasText("单选富节点文字") || !tt.HasText("6") {
			t.Fatalf("Radio 应显示富节点文字与 Badge: texts=%v", tt.Texts())
		}
		if info, ok := tt.AccessByRole(ui.RoleCheckBox, "字符串名"); !ok || info.Name != "字符串名" {
			t.Fatalf("Checkbox label 字符串应仍为可访问名: ok=%v info=%+v", ok, info)
		}
		if info, ok := tt.AccessByRole(ui.RoleRadio, "单选字符串名"); !ok || info.Name != "单选字符串名" {
			t.Fatalf("Radio label 字符串应仍为可访问名: ok=%v info=%+v", ok, info)
		}
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, "富节点文字 5"); ok {
			t.Fatal("Checkbox 可访问名不应被富节点文字/Badge 替代")
		}
		if _, ok := tt.AccessByRole(ui.RoleRadio, "单选富节点文字 6"); ok {
			t.Fatal("Radio 可访问名不应被富节点文字/Badge 替代")
		}
	})
}

// TestUIUXMobileCheckboxRadioRichAccessibility：空 label + 富内容由子文本命名；
// 只有图标时可用 AriaLabel；AriaLabel 优先于位置 label；半选 Mixed 语义保持；
// 所有富标签项均有非空读屏名且仍为 RoleCheckBox / RoleRadio。
func TestUIUXMobileCheckboxRadioRichAccessibility(t *testing.T) {
	tt := uiuxCRNewTester(t, 300, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Checkbox(ui.NewSignal(false), "", CheckboxLabelContent(uiuxCRRichLabel("仅富标签文字", "2")))
			Checkbox(ui.NewSignal(false), "",
				CheckboxLabelContent(func() ui.Element { return Icon(IconStarFill, IconSizeDIP(16)) }),
				CheckboxAriaLabel("图标选项"))
			Checkbox(ui.NewSignal(false), "位置标签",
				CheckboxLabelContent(uiuxCRRichLabel("可见文字", "1")),
				CheckboxAriaLabel("朗读覆盖"))
			Checkbox(ui.NewSignal(false), "半选富项",
				CheckboxLabelContent(uiuxCRRichLabel("半选文字", "4")),
				CheckboxIndeterminate(true))
			Radio(ui.NewSignal(0), 1, "", RadioLabelContent(uiuxCRRichLabel("仅富单选文字", "2")))
		})
	})
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "仅富标签文字 2"); !ok || info.Name != "仅富标签文字 2" || !info.Focusable {
		t.Fatalf("空 label + 富文本应按子文本命名并可聚焦: ok=%v info=%+v AccessAll=%+v", ok, info, tt.AccessAll())
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "图标选项"); !ok || info.Name != "图标选项" || !info.Focusable {
		t.Fatalf("图标富内容应使用 AriaLabel 命名: ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "朗读覆盖"); !ok || info.Name != "朗读覆盖" {
		t.Fatalf("AriaLabel 应覆盖位置 label: ok=%v info=%+v", ok, info)
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "位置标签"); ok {
		t.Fatal("AriaLabel 覆盖后不应再以位置 label 命名")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "可见文字 1"); ok {
		t.Fatal("显式 AriaLabel 时不应以富内容文本作为 RoleCheckBox 名")
	}
	if info, ok := tt.AccessByRole(ui.RoleCheckBox, "半选富项"); !ok || !info.Mixed || info.Checked {
		// 半选是独立于 checked 的读屏状态；这里 checked 信号为 false。
		t.Fatalf("半选富标签应保留 Mixed 语义与 label 名: ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleRadio, "仅富单选文字 2"); !ok || info.Name != "仅富单选文字 2" || !info.Focusable {
		t.Fatalf("空 label + 富文本的 Radio 应按子文本命名: ok=%v info=%+v", ok, info)
	}
	for _, a := range tt.AccessAll() {
		if (a.Role == ui.RoleCheckBox || a.Role == ui.RoleRadio) && strings.TrimSpace(a.Name) == "" {
			t.Fatalf("富标签控件不应缺少可访问名: %+v", a)
		}
	}
}

// TestUIUXMobileCheckboxRadioRichDisabled：禁用富标签项保持 40% 淡化（与旧文字
// 一致、非 DimDisabled 半透明）、Disabled/Checked 语义；点击富标签文字/Badge/
// 整行与键盘均被拦截，不可聚焦/Tab 不可达；启用项仍正常。
func TestUIUXMobileCheckboxRadioRichDisabled(t *testing.T) {
	enabledCheck := ui.NewSignal(false)
	disabledCheck := ui.NewSignal(true)
	enabledRadio := ui.NewSignal(0)
	disabledRadio := ui.NewSignal(1)
	enChanges, enClicks, disChanges, disClicks := 0, 0, 0, 0
	tt := uiuxCRNewTester(t, 240, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Checkbox(enabledCheck, "启用复选项",
				CheckboxLabelContent(uiuxCRRichLabel("启用复选文字", "7")),
				CheckboxOnChange(func() { enChanges++ }),
				CheckboxOnClick(func() { enClicks++ }))
			Checkbox(disabledCheck, "禁用复选项", CheckboxDisabled(true),
				CheckboxLabelContent(uiuxCRRichLabel("禁用复选文字", "8")),
				CheckboxOnChange(func() { disChanges++ }),
				CheckboxOnClick(func() { disClicks++ }))
			Radio(enabledRadio, 0, "启用单选项",
				RadioLabelContent(uiuxCRRichLabel("启用单选文字", "7")),
				RadioOnChange(func() { enChanges++ }),
				RadioOnClick(func() { enClicks++ }))
			Radio(disabledRadio, 1, "禁用单选项", RadioDisabled(true),
				RadioLabelContent(uiuxCRRichLabel("禁用单选文字", "8")),
				RadioOnChange(func() { disChanges++ }),
				RadioOnClick(func() { disClicks++ }))
		})
	})

	enCheck, ok := tt.AccessByRole(ui.RoleCheckBox, "启用复选项")
	if !ok || enCheck.Checked || enCheck.Disabled || !enCheck.Focusable {
		t.Fatalf("启用富标签 Checkbox 状态异常: ok=%v info=%+v", ok, enCheck)
	}
	disCheck, ok := tt.AccessByRole(ui.RoleCheckBox, "禁用复选项")
	if !ok || !disCheck.Disabled || disCheck.Focusable || !disCheck.Checked {
		t.Fatalf("禁用富标签 Checkbox 应保留 Disabled/Checked 且不可聚焦: ok=%v info=%+v", ok, disCheck)
	}
	disRadio, ok := tt.AccessByRole(ui.RoleRadio, "禁用单选项")
	if !ok || !disRadio.Disabled || disRadio.Focusable || !disRadio.Checked {
		t.Fatalf("禁用富标签 Radio 应保留 Disabled/Checked 且不可聚焦: ok=%v info=%+v", ok, disRadio)
	}

	enText, ok := tt.Find("启用复选文字")
	if !ok {
		t.Fatal("找不到启用富标签文字")
	}
	disText, ok := tt.Find("禁用复选文字")
	if !ok {
		t.Fatal("找不到禁用富标签文字")
	}
	if enLo, disLo := uiuxCRLumaMin(tt, enText), uiuxCRLumaMin(tt, disText); disLo <= enLo+40 {
		t.Fatalf("禁用富标签文字应明显淡化（40%%）: enabledLo=%d disabledLo=%d", enLo, disLo)
	}
	if enBadge, ok := tt.Find("7"); !ok {
		t.Fatal("找不到启用 Badge")
	} else if disBadge, ok := tt.Find("8"); !ok {
		t.Fatal("找不到禁用 Badge")
	} else if enB, disB := uiuxCRLumaMin(tt, enBadge), uiuxCRLumaMin(tt, disBadge); disB <= enB+15 {
		t.Fatalf("禁用富标签 Badge 也应随槽 40%% 淡化: enabledLo=%d disabledLo=%d", enB, disB)
	}

	// 点击禁用项的文字与 Badge：不切换、不回调。
	if err := tt.Click("禁用复选文字"); err != nil {
		t.Fatalf("点击禁用文字失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("8"); err != nil {
		t.Fatalf("点击禁用 Badge 失败: %v", err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: disCheck.Bounds.X + disCheck.Bounds.W - 6, Y: disCheck.Bounds.Y + disCheck.Bounds.H/2})
	tt.Frame()
	if err := tt.Click("禁用单选文字"); err != nil {
		t.Fatalf("点击禁用 Radio 文字失败: %v", err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: disRadio.Bounds.X + 11, Y: disRadio.Bounds.Y + disRadio.Bounds.H/2})
	tt.Frame()
	if !disabledCheck.Get() || disabledRadio.Get() != 1 || disChanges != 0 || disClicks != 0 {
		t.Fatalf("禁用富标签项点击应全部拦截: check=%v radio=%d changes=%d clicks=%d", disabledCheck.Get(), disabledRadio.Get(), disChanges, disClicks)
	}

	// 禁用项不可获得焦点，Tab 也不能落入。
	_ = tt.Focus("禁用复选项")
	_ = tt.Focus("禁用单选项")
	tt.Frame()
	if tt.Focused("禁用复选项") || tt.Focused("禁用单选项") {
		t.Fatal("禁用富标签项不应获得焦点")
	}
	if err := tt.Focus("启用复选项"); err != nil {
		t.Fatalf("聚焦启用项失败: %v", err)
	}
	for i := 0; i < 6; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("禁用复选项") || tt.Focused("禁用单选项") {
			t.Fatalf("Tab 第 %d 次落入禁用富标签项", i+1)
		}
	}

	// 启用项仍可点击/键盘操作。
	if err := tt.Click("启用复选文字"); err != nil {
		t.Fatalf("点击启用 Checkbox 文字失败: %v", err)
	}
	tt.Frame()
	if !enabledCheck.Get() || enChanges != 1 || enClicks != 1 {
		t.Fatalf("启用富标签 Checkbox 应可点击: checked=%v changes=%d clicks=%d", enabledCheck.Get(), enChanges, enClicks)
	}
	if err := tt.Click("启用单选文字"); err != nil {
		t.Fatalf("点击启用 Radio 文字失败: %v", err)
	}
	tt.Frame()
	if enabledRadio.Get() != 0 {
		// 启用单选项初始已选中 value 0；点击已选项仍只回调 OnClick。
		t.Fatalf("点击已选启用 Radio 不应改变值: %d", enabledRadio.Get())
	}
	if enChanges != 1 || enClicks != 2 {
		t.Fatalf("点击已选启用 Radio: changes=%d clicks=%d, want 1/2", enChanges, enClicks)
	}
}

// TestUIUXMobileCheckboxRadioRichWrap：长富标签在 390 窄宽下折行且行高自然增长，
// 文字/徽标不超出视窗与行边界，后续内容顺移不被覆盖；旧单行富标签高度不变。
func TestUIUXMobileCheckboxRadioRichWrap(t *testing.T) {
	long := "这是一段很长很长的富标签说明文字，用来验证在窄屏宽度下能够自然换行、行高增长而不是被裁切或撑破容器，继续写下去确保至少有几十个汉字总长度超过可用宽度很多很多很多很多很多很多很多很多很多很多很多很多。"
	checkWrap := func(t *testing.T, name, label string, buildRow func() ui.Element) {
		t.Helper()
		tt := uiuxCRNewTester(t, 620, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				ui.Text("短行")
				buildRow()
				ui.Text("页脚标记")
			})
		})
		row, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if _, isRadio := tt.AccessByRole(ui.RoleRadio, label); isRadio {
			row, ok = tt.AccessByRole(ui.RoleRadio, label)
		}
		if !ok {
			t.Fatalf("%s: 找不到长富标签行 %q: AccessAll=%+v", name, label, tt.AccessAll())
		}
		if row.Bounds.W > 366.5 || row.Bounds.X+row.Bounds.W > 390.5 {
			t.Fatalf("%s: 长富标签行应限制在可用宽度内: bounds=%+v", name, row.Bounds)
		}
		if row.Bounds.H < 51 {
			t.Fatalf("%s: 长富标签行高应随多行自然增长: bounds=%+v", name, row.Bounds)
		}
		textRect := uiuxCRCheckRowRect(t, tt, row.Bounds, long, name)
		if textRect.W > 337 || textRect.H < 51 {
			t.Fatalf("%s: 长文字应折为多行且不被裁切: text=%+v row=%+v", name, textRect, row.Bounds)
		}
		if !tt.HasText(long) {
			t.Fatalf("%s: 长富标签文字未完整渲染: texts=%v", name, tt.Texts())
		}
		footer, ok := tt.Find("页脚标记")
		if !ok || footer.W <= 0 || footer.Y < row.Bounds.Y+row.Bounds.H-0.5 {
			t.Fatalf("%s: 页脚应排在长富标签行之后: ok=%v footer=%+v row=%+v", name, ok, footer, row.Bounds)
		}
		if footer.Y+footer.H > 620.5 {
			t.Fatalf("%s: 页脚随长行下移后不应被视窗裁切: footer=%+v", name, footer)
		}
	}
	checkWrap(t, "Checkbox 长文本", "长文本复选项", func() ui.Element {
		return Checkbox(ui.NewSignal(false), "长文本复选项",
			CheckboxLabelContent(func() ui.Element { return ui.Text(long) }))
	})
	checkWrap(t, "Radio 长文本", "长文本单选项", func() ui.Element {
		return Radio(ui.NewSignal(0), 0, "长文本单选项",
			RadioLabelContent(func() ui.Element { return ui.Text(long) }))
	})

	checkWrappedRow := func(t *testing.T, name, label string, buildRow func() ui.Element) {
		t.Helper()
		tt := uiuxCRNewTester(t, 720, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				buildRow()
				ui.Text("页脚标记")
			})
		})
		row, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			row, ok = tt.AccessByRole(ui.RoleRadio, label)
		}
		if !ok {
			t.Fatalf("%s: 找不到多节点长富标签行 %q", name, label)
		}
		if row.Bounds.W > 366.5 || row.Bounds.H < 51 {
			t.Fatalf("%s: 多节点长富标签应限制宽度并自然增高: bounds=%+v", name, row.Bounds)
		}
		textRect := uiuxCRCheckRowRect(t, tt, row.Bounds, long, name)
		if textRect.H < 51 {
			t.Fatalf("%s: 多节点 Row 中长文字应折行: text=%+v", name, textRect)
		}
		badge, ok := tt.Find("9")
		if !ok || badge.W <= 0 || badge.H <= 0 {
			t.Fatalf("%s: 折行后 Badge 仍应可见: ok=%v badge=%+v", name, ok, badge)
		}
		if badge.X < row.Bounds.X-0.5 || badge.Y < row.Bounds.Y-0.5 ||
			badge.X+badge.W > row.Bounds.X+row.Bounds.W+0.5 || badge.Y+badge.H > row.Bounds.Y+row.Bounds.H+0.5 {
			t.Fatalf("%s: 折行后 Badge 应在行内不被裁切: badge=%+v row=%+v", name, badge, row.Bounds)
		}
		footer, ok := tt.Find("页脚标记")
		if !ok || footer.Y < row.Bounds.Y+row.Bounds.H-0.5 {
			t.Fatalf("%s: 页脚应排在折行富标签之后: ok=%v footer=%+v row=%+v", name, ok, footer, row.Bounds)
		}
	}
	wrappedNode := func() ui.Element {
		return ui.Row().Style(s.Wrap(true), s.Gap(dip4), s.Align(s.Center)).Children(func() {
			Icon(IconStarFill, IconSizeDIP(16))
			ui.Text(long)
			Badge("9")
		})
	}
	checkWrappedRow(t, "Checkbox 多节点折行", "多节点长复选项", func() ui.Element {
		return Checkbox(ui.NewSignal(false), "多节点长复选项", CheckboxLabelContent(wrappedNode))
	})
	checkWrappedRow(t, "Radio 多节点折行", "多节点长单选项", func() ui.Element {
		return Radio(ui.NewSignal(0), 0, "多节点长单选项", RadioLabelContent(wrappedNode))
	})

	// block 富标签行仍撑满父宽，标签槽占满剩余宽度；点标签文字或右侧空白都切换到整行。
	blockChecked := ui.NewSignal(false)
	blockTT := uiuxCRNewTester(t, 160, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
			Checkbox(blockChecked, "块级复选项", CheckboxBlock(true),
				CheckboxLabelContent(uiuxCRRichLabel("块级富标签", "1")))
		})
	})
	blockRow, ok := blockTT.AccessByRole(ui.RoleCheckBox, "块级复选项")
	if !ok || math.Abs(float64(blockRow.Bounds.X-12)) > 0.5 || math.Abs(float64(blockRow.Bounds.W-366)) > 0.5 {
		t.Fatalf("CheckboxBlock(true) 富标签行应撑满父宽 366: ok=%v row=%+v", ok, blockRow)
	}
	blockText := uiuxCRCheckRowRect(t, blockTT, blockRow.Bounds, "块级富标签", "块级 Checkbox 富标签文字")
	if blockText.X+blockText.W > blockRow.Bounds.X+blockRow.Bounds.W {
		t.Fatalf("块级富标签文字应位于行内: text=%+v row=%+v", blockText, blockRow.Bounds)
	}
	if err := blockTT.Click("块级富标签"); err != nil {
		t.Fatalf("点击块级富标签文字失败: %v", err)
	}
	blockTT.Frame()
	if !blockChecked.Get() {
		t.Fatal("点击块级 Checkbox 富标签文字应切换")
	}
	blockTT.ClickAt(ui.Point{X: blockRow.Bounds.X + blockRow.Bounds.W - 6, Y: blockRow.Bounds.Y + blockRow.Bounds.H/2})
	blockTT.Frame()
	if blockChecked.Get() {
		t.Fatal("点击块级行右侧空白也应切换 Checkbox")
	}
}

// TestUIUXMobileCheckboxRadioRichWithGroup：未传富标签 Option 的 CheckboxGroup /
// RadioGroup（items 仍 []string）保持原布局/角色/点击/Space 切换行为不变。
func TestUIUXMobileCheckboxRadioRichWithGroup(t *testing.T) {
	t.Run("CheckboxGroup", func(t *testing.T) {
		selected := ui.NewSet(0)
		changes := 0
		tt := uiuxCRNewTester(t, 180, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				CheckboxGroup(selected, []string{"组甲", "组乙", "组丙"},
					CheckboxGroupOnChange(func(int) { changes++ }))
			})
		})
		for i, label := range []string{"组甲", "组乙", "组丙"} {
			info, ok := tt.AccessByRole(ui.RoleCheckBox, label)
			if !ok || info.Checked != (i == 0) {
				t.Fatalf("组内 %q RoleCheckBox 缺失/Checked 异常: ok=%v info=%+v", label, ok, info)
			}
		}
		if err := tt.Click("组乙"); err != nil {
			t.Fatalf("点组内乙失败: %v", err)
		}
		tt.Frame()
		if !selected.Has(1) || changes != 1 {
			t.Fatalf("CheckboxGroup 点击乙后异常: set=%v changes=%d", selected.Keys(), changes)
		}
		if err := tt.Focus("组甲"); err != nil {
			t.Fatalf("聚焦组甲失败: %v", err)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if selected.Has(0) || changes != 2 {
			t.Fatalf("CheckboxGroup Space 应取消组甲: set=%v changes=%d", selected.Keys(), changes)
		}
	})
	t.Run("RadioGroup", func(t *testing.T) {
		sel := ui.NewSignal(0)
		changes := 0
		tt := uiuxCRNewTester(t, 200, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				RadioGroup(sel, []string{"组甲", "组乙", "组丙"},
					RadioOnChange(func() { changes++ }))
			})
		})
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
			t.Fatal("RadioGroup 应保留 RoleRadioGroup")
		}
		if info, ok := tt.AccessByRole(ui.RoleRadio, "组甲"); !ok || !info.Checked {
			t.Fatalf("组甲应为已选 RoleRadio: ok=%v info=%+v", ok, info)
		}
		if err := tt.Click("组乙"); err != nil {
			t.Fatalf("点组内乙失败: %v", err)
		}
		tt.Frame()
		if sel.Get() != 1 || changes != 1 {
			t.Fatalf("RadioGroup 点乙后异常: sel=%d changes=%d", sel.Get(), changes)
		}
		if info, _ := tt.AccessByRole(ui.RoleRadio, "组乙"); !info.Checked {
			t.Fatal("RadioGroup 点击后乙应为 checked")
		}
		if err := tt.Focus("组甲"); err != nil {
			t.Fatalf("聚焦组甲失败: %v", err)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if sel.Get() != 0 || changes != 2 {
			t.Fatalf("RadioGroup Space 应选中组甲: sel=%d changes=%d", sel.Get(), changes)
		}
	})
}

// TestUIUXMobileCheckboxRadioRichNestedControls：富标签内按钮可独立点击且不会
// 冒泡误切外层 Checkbox/Radio；点击外层富文字仍切换；禁用行的嵌套按钮随行
// 禁用拦截。边界：保持 RoleCheckBox/RoleRadio 时 MyGo 按 ARIA 把子树视为
// presentational，嵌套按钮不会单独进入读屏树（断言当前边界，升级 MyGo 后复核）。
func TestUIUXMobileCheckboxRadioRichNestedControls(t *testing.T) {
	buttonCheck := ui.NewSignal(false)
	checkChanges, checkClicks, btnClicks := 0, 0, 0
	radioSel := ui.NewSignal(0)
	radioChanges, radioClicks, configClicks := 0, 0, 0
	disabledNestedCheck := ui.NewSignal(false)
	disabledButtonClicks := 0

	tt := uiuxCRNewTester(t, 260, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
			Checkbox(buttonCheck, "含按钮复选项",
				CheckboxLabelContent(func() ui.Element {
					return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
						ui.Text("含按钮复选")
						Button("详情", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
					})
				}),
				CheckboxOnChange(func() { checkChanges++ }),
				CheckboxOnClick(func() { checkClicks++ }))
			Radio(radioSel, 1, "含按钮单选项",
				RadioLabelContent(func() ui.Element {
					return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
						ui.Text("含按钮单选")
						Button("配置", ButtonSize(SizeSmall), ButtonOnClick(func() { configClicks++ }))
					})
				}),
				RadioOnChange(func() { radioChanges++ }),
				RadioOnClick(func() { radioClicks++ }))
			Checkbox(disabledNestedCheck, "禁用嵌套复选项", CheckboxDisabled(true),
				CheckboxLabelContent(func() ui.Element {
					return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
						ui.Text("禁用嵌套复选")
						Button("禁用操作", ButtonSize(SizeSmall), ButtonOnClick(func() { disabledButtonClicks++ }))
					})
				}))
		})
	})

	checkRow, ok := tt.AccessByRole(ui.RoleCheckBox, "含按钮复选项")
	if !ok || checkRow.Checked {
		t.Fatalf("含按钮 Checkbox 应保留 RoleCheckBox/状态: ok=%v info=%+v", ok, checkRow)
	}
	radioRow, ok := tt.AccessByRole(ui.RoleRadio, "含按钮单选项")
	if !ok || radioRow.Checked {
		t.Fatalf("含按钮 Radio 应保留 RoleRadio/状态: ok=%v info=%+v", ok, radioRow)
	}
	disabledRow, ok := tt.AccessByRole(ui.RoleCheckBox, "禁用嵌套复选项")
	if !ok || !disabledRow.Disabled || disabledRow.Focusable {
		t.Fatalf("禁用嵌套 Checkbox 应 Disabled/不可聚焦: ok=%v info=%+v", ok, disabledRow)
	}
	for _, text := range []string{"详情", "配置", "禁用操作"} {
		if r, ok := tt.Find(text); !ok || r.W <= 0 || r.H <= 0 {
			t.Fatalf("富标签内按钮文字 %q 应可见: ok=%v rect=%+v", text, ok, r)
		}
	}
	// 当前 MyGo 的 ARIA presentational 边界：RoleCheckBox/RoleRadio 子树内的
	// Button 不单独出现在读屏树中；外层控件仍以 label 名完整朗读。
	for _, name := range []string{"详情", "配置", "禁用操作"} {
		if info, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Fatalf("读屏边界变化：嵌套按钮 %q 现在被暴露为 RoleButton (%+v)，需复核 godoc/测试", name, info)
		}
	}

	if err := tt.Click("详情"); err != nil {
		t.Fatalf("点击富标签内 Button 失败: %v", err)
	}
	tt.Frame()
	if btnClicks != 1 || buttonCheck.Get() || checkChanges != 0 || checkClicks != 0 {
		t.Fatalf("点嵌套 Button 只应触发 Button 自身: btn=%d checked=%v changes=%d clicks=%d", btnClicks, buttonCheck.Get(), checkChanges, checkClicks)
	}
	if err := tt.Click("配置"); err != nil {
		t.Fatalf("点击 Radio 富标签内 Button 失败: %v", err)
	}
	tt.Frame()
	if configClicks != 1 || radioSel.Get() != 0 || radioChanges != 0 || radioClicks != 0 {
		t.Fatalf("点 Radio 嵌套 Button 只应触发 Button 自身: btn=%d sel=%d changes=%d clicks=%d", configClicks, radioSel.Get(), radioChanges, radioClicks)
	}
	if err := tt.Click("禁用操作"); err != nil {
		t.Fatalf("点击禁用行嵌套 Button 失败: %v", err)
	}
	tt.Frame()
	if disabledButtonClicks != 0 || disabledNestedCheck.Get() {
		t.Fatalf("禁用行的嵌套 Button 应随行禁用: btn=%d checked=%v", disabledButtonClicks, disabledNestedCheck.Get())
	}

	// 点外层富文字仍切换，不触发嵌套按钮。
	if err := tt.Click("含按钮复选"); err != nil {
		t.Fatalf("点外层富标签文字失败: %v", err)
	}
	tt.Frame()
	if !buttonCheck.Get() || checkChanges != 1 || checkClicks != 1 || btnClicks != 1 {
		t.Fatalf("点外层富标签文字应切换 Checkbox: checked=%v changes=%d clicks=%d btn=%d", buttonCheck.Get(), checkChanges, checkClicks, btnClicks)
	}
	if err := tt.Click("含按钮单选"); err != nil {
		t.Fatalf("点外层 Radio 富标签文字失败: %v", err)
	}
	tt.Frame()
	if radioSel.Get() != 1 || radioChanges != 1 || radioClicks != 1 || configClicks != 1 {
		t.Fatalf("点外层 Radio 富标签文字应选中: sel=%d changes=%d clicks=%d btn=%d", radioSel.Get(), radioChanges, radioClicks, configClicks)
	}
	if err := tt.Focus("含按钮复选项"); err != nil {
		t.Fatalf("聚焦含按钮富标签 Checkbox 失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if buttonCheck.Get() || checkChanges != 2 || checkClicks != 2 {
		t.Fatalf("Space 应仍切换外层 Checkbox: checked=%v changes=%d clicks=%d", buttonCheck.Get(), checkChanges, checkClicks)
	}
}

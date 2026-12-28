package ant_test

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- 本文件的测试 helper（不依赖其它 uiux 测试文件，避免被并行 WIP 影响）----

// selectDisabledSettle 推进到浮层 / 颜色过渡停帧（最多 40 帧 ≈ 640ms）。
func selectDisabledSettle(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatalf("%s：过渡超过预期仍未停帧", what)
	}
	tt.Frame()
}

func selectDisabledOpen(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 打开下拉失败: %v", label, err)
	}
	selectDisabledSettle(t, tt, "打开下拉 "+label)
}

func selectDisabledNamed(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Name == name && (a.Role == ui.RoleListItem || a.Role == ui.RolePopUpButton || a.Role == ui.RoleComboBox || a.Role == ui.RoleTextField) {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// selectDisabledOptions 返回当前所有 RoleListItem（下拉选项 / 搜索候选），按读屏顺序。
func selectDisabledOptions(tt *ui.Tester) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem {
			out = append(out, a)
		}
	}
	return out
}

func selectDisabledOptionRows(tt *ui.Tester, name string) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range selectDisabledOptions(tt) {
		if a.Name == name {
			out = append(out, a)
		}
	}
	return out
}

func selectDisabledOption(tt *ui.Tester, name string) (ui.AccessInfo, bool) {
	rows := selectDisabledOptionRows(tt, name)
	if len(rows) == 0 {
		return ui.AccessInfo{}, false
	}
	return rows[0], true
}

// selectDisabledFocused 返回当前带具体焦点的 RoleListItem（SelectBase 系列：单选 /
// 分组 / 泛型 / 多选）；SelectSearch 的高亮在 Access 里体现为 Selected，见 chosen。
func selectDisabledFocused(tt *ui.Tester) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem && a.Focused {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// selectDisabledChosen 返回 SelectSearch（ComboboxBase，Checked = 高亮）当前高亮的候选。
func selectDisabledChosen(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleListItem && a.Selected {
			return a.Name
		}
	}
	return ""
}

func selectDisabledFocusedName(tt *ui.Tester) string {
	if a, ok := selectDisabledFocused(tt); ok {
		return a.Name
	}
	return ""
}

func selectDisabledPx(tt *ui.Tester, x, y int) uint32 {
	c := tt.Image().RGBAAt(x, y)
	return uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
}

// selectDisabledBg 采样选项右侧纯背景（从右往左 inset 像素、行中心）。
func selectDisabledBg(tt *ui.Tester, a ui.AccessInfo, inset int) uint32 {
	return selectDisabledPx(tt, int(a.Bounds.X+a.Bounds.W)-inset, int(a.Bounds.Y+a.Bounds.H/2))
}

// selectDisabledMinRGBSum 返回选项左侧文字区域最暗像素的 RGB 和：启用正文约 80–95，
// 禁用文字（colorTextDisabled = 25% 黑）约 552–573。
func selectDisabledMinRGBSum(tt *ui.Tester, a ui.AccessInfo) int {
	r := ui.Rect{X: a.Bounds.X + 6, Y: a.Bounds.Y, W: a.Bounds.W - 44, H: a.Bounds.H}
	best := 765
	img := tt.Image()
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			if sum := int(c.R) + int(c.G) + int(c.B); sum < best {
				best = sum
			}
		}
	}
	return best
}

// selectDisabledHasBlue 报告选项最右侧 34px（多选勾选图标区）是否有明显主色像素
// （B-R > 100；#1677ff 约 233）。禁用选中项的勾选为灰色，应为 false。
func selectDisabledHasBlue(tt *ui.Tester, a ui.AccessInfo) bool {
	img := tt.Image()
	for y := int(a.Bounds.Y); y < int(a.Bounds.Y+a.Bounds.H); y++ {
		for x := int(a.Bounds.X+a.Bounds.W) - 34; x < int(a.Bounds.X+a.Bounds.W); x++ {
			c := img.RGBAAt(x, y)
			if int(c.B)-int(c.R) > 100 {
				return true
			}
		}
	}
	return false
}

func selectDisabledOptionCenter(a ui.AccessInfo) ui.Point {
	return ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
}

func assertSelectDisabledText(t *testing.T, tt *ui.Tester, a ui.AccessInfo, wantDisabled bool) {
	t.Helper()
	got := selectDisabledMinRGBSum(tt, a)
	if wantDisabled && got < 450 {
		t.Errorf("%s 禁用文字 minRGBSum=%d，应约为禁用色 552–573（≥450）", a.Name, got)
	}
	if !wantDisabled && got > 250 {
		t.Errorf("%s 启用文字 minRGBSum=%d，应约为正文色 80–100（≤250）", a.Name, got)
	}
}

// selectDisabledShots 返回同一视图在关闭态与打开下拉后的整图像素（用于默认零变化对比）。
func selectDisabledShots(t *testing.T, view func(), w, h float32, openLabel string) (closed, open []byte) {
	t.Helper()
	tt := ui.NewTester(view, w, h)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	closed = append([]byte(nil), tt.Image().Pix...)
	if openLabel == "" {
		return closed, nil
	}
	if err := tt.Click(openLabel); err != nil {
		t.Fatalf("打开 %q 失败: %v", openLabel, err)
	}
	selectDisabledSettle(t, tt, "截图")
	open = append([]byte(nil), tt.Image().Pix...)
	return closed, open
}

// ---- 1. Select 单选：禁用视觉、原位布局、hover、点击、可选项正常、清除 ----

func TestUIUXSelectItemDisabledPointerAndVisual(t *testing.T) {
	city := ui.NewSignal("北京")
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.Select(city, []string{"北京", "上海", "广州", "深圳", "杭州"},
				ant.SelectDisabledOptions([]string{"上海", "深圳", "上海", "不存在"}),
				ant.AllowClear(),
				ant.OnChange(func() { fired++ }))
		})
	}, 360, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	selectDisabledOpen(t, tt, "北京")

	opts := selectDisabledOptions(tt)
	names := make([]string, 0, len(opts))
	for _, o := range opts {
		names = append(names, o.Name)
	}
	if !slices.Equal(names, []string{"北京", "上海", "广州", "深圳", "杭州"}) {
		t.Fatalf("下拉后选项顺序 = %v，禁用项应保留原位（不删除、不改序）", names)
	}
	wantDisabled := map[string]bool{"北京": false, "上海": true, "广州": false, "深圳": true, "杭州": false}
	for i, o := range opts {
		if o.Disabled != wantDisabled[o.Name] {
			t.Errorf("%s Disabled=%v，want %v（SelectDisabledOptions 整串精确匹配；列表内重复/不存在标签应无害）", o.Name, o.Disabled, wantDisabled[o.Name])
		}
		if o.Focusable == o.Disabled {
			t.Errorf("%s Focusable=%v 与 Disabled=%v 不一致（禁用项不可聚焦）", o.Name, o.Focusable, o.Disabled)
		}
		if o.Bounds.H != 32 {
			t.Errorf("%s 行高=%.0f，want 32（禁用不改变高度）", o.Name, o.Bounds.H)
		}
		if o.Bounds.W != opts[0].Bounds.W {
			t.Errorf("%s 宽=%.0f，want %.0f（禁用不改变布局宽度）", o.Name, o.Bounds.W, opts[0].Bounds.W)
		}
		if i > 0 && o.Bounds.Y <= opts[i-1].Bounds.Y {
			t.Errorf("选项 %s Y=%.0f 未排在 %s Y=%.0f 之后", o.Name, o.Bounds.Y, opts[i-1].Name, opts[i-1].Bounds.Y)
		}
		assertSelectDisabledText(t, tt, o, o.Disabled)
	}
	// 初始选中北京且聚焦：selected + active 底 = controlItemBgActiveHover（#bae0ff）。
	if got := selectDisabledBg(tt, opts[0], 12); got != 0xbae0ff {
		t.Errorf("选中启用项底色=%06x，want #bae0ff", got)
	}
	if got := selectDisabledBg(tt, opts[1], 12); got != 0xffffff {
		t.Errorf("未选中禁用项底色=%06x，want 白（option-disabled 无 selected 底）", got)
	}
	if got := selectDisabledBg(tt, opts[2], 12); got != 0xffffff {
		t.Errorf("未选中启用项底色=%06x，want 白", got)
	}
	if got := selectDisabledFocusedName(tt); got != "北京" {
		t.Fatalf("打开后焦点=%q，want 北京", got)
	}

	// hover 禁用项：背景、文字、焦点都不变，也不启动过渡帧。
	sh := opts[1]
	spot := ui.Point{X: sh.Bounds.X + sh.Bounds.W - 12, Y: sh.Bounds.Y + sh.Bounds.H/2}
	textBefore := selectDisabledMinRGBSum(tt, sh)
	pxBefore := selectDisabledPx(tt, int(spot.X), int(spot.Y))
	tt.MoveTo(spot)
	tt.Frame()
	if got := selectDisabledPx(tt, int(spot.X), int(spot.Y)); got != pxBefore {
		t.Errorf("hover 禁用项后底色 %06x → %06x，应不变", pxBefore, got)
	}
	if got := selectDisabledMinRGBSum(tt, sh); got != textBefore {
		t.Errorf("hover 禁用项后文字 minSum %d → %d，应不变", textBefore, got)
	}
	if tt.FrameRequested() {
		t.Error("hover 禁用项不应启动颜色过渡 / 请求帧")
	}
	if got := selectDisabledFocusedName(tt); got != "北京" {
		t.Errorf("hover 禁用项后焦点=%q，应保持 北京（鼠标移入禁用项不成为 active）", got)
	}

	// hover 启用项成为 active（#f5f5f5）；再移入禁用项，焦点应留在启用项而不是禁用项。
	tt.MoveTo(ui.Point{X: opts[2].Bounds.X + opts[2].Bounds.W - 12, Y: opts[2].Bounds.Y + opts[2].Bounds.H/2})
	tt.Frame()
	selectDisabledSettle(t, tt, "hover 启用项")
	if got := selectDisabledFocusedName(tt); got != "广州" {
		t.Errorf("hover 启用广州后焦点=%q，want 广州", got)
	}
	if got := selectDisabledBg(tt, opts[2], 12); got != 0xf5f5f5 {
		t.Errorf("hover 启用项底色=%06x，want optionActiveBg #f5f5f5", got)
	}
	tt.MoveTo(spot)
	tt.Frame()
	selectDisabledSettle(t, tt, "从启用项移回禁用项")
	if got := selectDisabledFocusedName(tt); got != "广州" {
		t.Errorf("移入禁用项后焦点=%q，应仍为 广州（不成为 active）", got)
	}
	if got := selectDisabledBg(tt, opts[2], 12); got != 0xf5f5f5 {
		t.Errorf("移入禁用项后原 active 广州底色=%06x，应仍 #f5f5f5", got)
	}
	if got := selectDisabledBg(tt, sh, 12); got != 0xffffff {
		t.Errorf("hover 期间禁用项底色=%06x，应仍白", got)
	}

	// 点击禁用项：不改值、不回调、不关闭下拉、不移动 active。
	tt.ClickAt(selectDisabledOptionCenter(sh))
	selectDisabledSettle(t, tt, "点击禁用项")
	if got := city.Get(); got != "北京" {
		t.Errorf("点击禁用项后 selected=%q，want 北京", got)
	}
	if fired != 0 {
		t.Errorf("点击禁用项后 OnChange 次数=%d，want 0", fired)
	}
	if !tt.HasText("杭州") {
		t.Error("点击禁用项不应关闭下拉")
	}
	if got := selectDisabledFocusedName(tt); got != "广州" {
		t.Errorf("点击禁用项后焦点=%q，应仍为 广州", got)
	}
	assertSelectDisabledText(t, tt, sh, true)

	// 其余可选项仍正常：点击广州 → 选中并关闭下拉，OnChange 触发一次。
	gz := opts[2]
	tt.ClickAt(selectDisabledOptionCenter(gz))
	selectDisabledSettle(t, tt, "点击启用项")
	if got := city.Get(); got != "广州" {
		t.Errorf("点击启用广州后 selected=%q，want 广州", got)
	}
	if fired != 1 {
		t.Errorf("点击启用广州后 OnChange=%d，want 1", fired)
	}
	if tt.HasText("杭州") {
		t.Error("选择启用项后下拉应关闭")
	}
	if a, ok := selectDisabledNamed(tt, "广州"); !ok || a.Role != ui.RolePopUpButton || a.Disabled {
		t.Errorf("选中广州后触发器应可访问且未禁用：%+v ok=%v", a, ok)
	}

	// AllowClear 仍可清除（值与回调只一次）。
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("点击清除失败: %v", err)
	}
	selectDisabledSettle(t, tt, "清除")
	if got := city.Get(); got != "" {
		t.Errorf("清除后 selected=%q，want 空", got)
	}
	if fired != 2 {
		t.Errorf("清除后 OnChange=%d，want 2", fired)
	}
	if !tt.HasText("请选择") {
		t.Error("清除后触发器应回到占位文案")
	}
	// 重新打开，禁用的上海仍留在原位。
	selectDisabledOpen(t, tt, "请选择")
	if o, ok := selectDisabledOption(tt, "上海"); !ok || !o.Disabled {
		t.Errorf("重新打开后上海应为禁用项：%+v ok=%v", o, ok)
	}
}

// ---- 2. Select 单选：键盘 / Home / End / type-ahead 跳过禁用项；全禁用 ----

func TestUIUXSelectItemDisabledKeyboard(t *testing.T) {
	sel := ui.NewSignal("Alpha")
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.Select(sel, []string{"Alpha", "Beta", "Gamma", "Delta", "Echo"},
				ant.SelectDisabledOptions([]string{"Beta", "Delta"}),
				ant.OnChange(func() { fired++ }))
		})
	}, 360, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	selectDisabledOpen(t, tt, "Alpha")
	focus := func(what string) string {
		t.Helper()
		return selectDisabledFocusedName(tt)
	}
	if got := focus("初始"); got != "Alpha" {
		t.Fatalf("初始焦点=%q，want Alpha", got)
	}
	steps := []struct {
		key  ui.Key
		want string
		why  string
	}{
		{ui.KeyDown, "Gamma", "下键跳过禁用的 Beta"},
		{ui.KeyDown, "Echo", "下键跳过禁用的 Delta"},
		{ui.KeyDown, "Echo", "到底不循环"},
		{ui.KeyUp, "Gamma", "上键跳过禁用的 Delta"},
		{ui.KeyUp, "Alpha", "上键跳过禁用的 Beta"},
		{ui.KeyEnd, "Echo", "End 到最后一个可选项"},
		{ui.KeyHome, "Alpha", "Home 到第一个可选项"},
	}
	for _, st := range steps {
		tt.Key(0, st.key)
		tt.Frame()
		if got := focus(st.why); got != st.want {
			t.Errorf("%s：焦点=%q，want %s", st.why, got, st.want)
		}
	}
	// type-ahead：'B' 与 'D' 只命中禁用项 → 焦点不动；'G' 命中可用的 Gamma。
	typeKey := func(k ui.Key, what string) {
		t.Helper()
		tt.Advance(1100 * time.Millisecond)
		tt.Frame()
		tt.Key(0, k)
		tt.Frame()
	}
	typeKey(ui.KeyB, "type-ahead B")
	if got := focus("B"); got != "Alpha" {
		t.Errorf("type-ahead 'B' 命中的 Beta 已禁用，焦点应保持 Alpha，got %q", got)
	}
	if sel.Get() != "Alpha" || fired != 0 {
		t.Errorf("type-ahead 跳过禁用项时不应改值：sel=%q fired=%d", sel.Get(), fired)
	}
	typeKey(ui.KeyG, "type-ahead G")
	if got := focus("G"); got != "Gamma" {
		t.Errorf("type-ahead 'G' 焦点=%q，want Gamma", got)
	}
	typeKey(ui.KeyD, "type-ahead D")
	if got := focus("D"); got != "Gamma" {
		t.Errorf("type-ahead 'D' 只命中禁用的 Delta，焦点应保持 Gamma，got %q", got)
	}
	// Enter 选中当前可选项 Gamma。
	tt.Key(0, ui.KeyEnter)
	selectDisabledSettle(t, tt, "Enter 选择 Gamma")
	if sel.Get() != "Gamma" || fired != 1 {
		t.Errorf("Enter 后 sel=%q fired=%d，want Gamma/1", sel.Get(), fired)
	}
	if tt.HasText("Echo") {
		t.Error("Enter 选择后下拉应关闭")
	}
	// 空格也能选中（重新打开 → 下键到 Echo → 空格）。
	selectDisabledOpen(t, tt, "Gamma")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := focus("重新打开后下键"); got != "Echo" {
		t.Fatalf("重新打开后下键焦点=%q，want Echo（跳过禁用的 Delta）", got)
	}
	tt.Key(0, ui.KeySpace)
	selectDisabledSettle(t, tt, "空格选择 Echo")
	if sel.Get() != "Echo" || fired != 2 {
		t.Errorf("Space 后 sel=%q fired=%d，want Echo/2", sel.Get(), fired)
	}

	// 首尾禁用：Home / End 分别落到首个 / 最后一个可选项。
	t.Run("home end skip boundary disabled", func(t *testing.T) {
		sel2 := ui.NewSignal("Beta")
		tt2 := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
				ant.Select(sel2, []string{"Zulu", "Alpha", "Beta", "Gamma"},
					ant.SelectDisabledOptions([]string{"Alpha", "Gamma"}))
			})
		}, 360, 300)
		defer tt2.Close()
		tt2.SetLocale("zh-Hans")
		tt2.Frame()
		tt2.Frame()
		selectDisabledOpen(t, tt2, "Beta")
		tt2.Key(0, ui.KeyEnd)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Beta" {
			t.Errorf("End 应落到最后可用的 Beta（跳过禁用 Gamma），got %q", got)
		}
		tt2.Key(0, ui.KeyHome)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Zulu" {
			t.Errorf("Home 应落到首个可用的 Zulu（跳过禁用 Alpha），got %q", got)
		}
		tt2.Key(0, ui.KeySpace)
		selectDisabledSettle(t, tt2, "Space 选择 Zulu")
		if sel2.Get() != "Zulu" {
			t.Errorf("Space 后 sel=%q，want Zulu", sel2.Get())
		}
	})
}

func TestUIUXSelectItemDisabledAll(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.Select(sel, []string{"Alpha", "Beta", "Gamma"},
				ant.SelectDisabledOptions([]string{"Alpha", "Beta", "Gamma"}),
				ant.OnChange(func() { fired++ }))
		})
	}, 360, 260)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	selectDisabledOpen(t, tt, "请选择")

	// 全部禁用仍全部可被读屏浏览、可打开，触发器本身不变禁用。
	opts := selectDisabledOptions(tt)
	if len(opts) != 3 {
		t.Fatalf("全禁用时选项数=%d，want 3（仍保留在下拉中）", len(opts))
	}
	for _, o := range opts {
		if !o.Disabled || o.Focused || o.Selected {
			t.Errorf("%s 全禁用时 Disabled=%v Focused=%v Selected=%v，want true/false/false", o.Name, o.Disabled, o.Focused, o.Selected)
		}
		assertSelectDisabledText(t, tt, o, true)
	}
	if _, ok := selectDisabledFocused(tt); ok {
		t.Error("全部禁用时打开下拉不应把焦点放到任何 option")
	}
	tr, ok := selectDisabledNamed(tt, "请选择")
	if !ok || tr.Disabled {
		t.Errorf("全禁用选项时触发器应仍可访问且未禁用：%+v ok=%v", tr, ok)
	}

	// 点击禁用项：不崩、不改值、不关闭。
	tt.ClickAt(selectDisabledOptionCenter(opts[1]))
	selectDisabledSettle(t, tt, "全禁用点击")
	if sel.Get() != "" || fired != 0 || !tt.HasText("Gamma") {
		t.Errorf("全禁用点击后 sel=%q fired=%d open=%v，want \"\"/0/true", sel.Get(), fired, tt.HasText("Gamma"))
	}
	// 方向键 / Home / End / Enter / Space / type-ahead：信号不变、不崩、下拉保持。
	tt.Advance(1100 * time.Millisecond)
	tt.Frame()
	for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeySpace, ui.KeyB, ui.KeyG} {
		tt.Key(0, k)
		tt.Frame()
		if sel.Get() != "" || fired != 0 {
			t.Errorf("全禁用按 %v 后 sel=%q fired=%d，want \"\"/0", k, sel.Get(), fired)
		}
		if _, ok := selectDisabledFocused(tt); ok {
			t.Errorf("全禁用按 %v 后仍不应聚焦任何 option", k)
		}
		if !tt.HasText("Gamma") {
			t.Errorf("全禁用按 %v 后不应关闭下拉", k)
		}
	}
	// Escape 仍能正常关闭。
	tt.Key(0, ui.KeyEscape)
	selectDisabledSettle(t, tt, "全禁用 Escape")
	if tt.HasText("Gamma") {
		t.Error("全禁用时 Escape 应关闭下拉")
	}
	if sel.Get() != "" || fired != 0 {
		t.Errorf("全禁用 Escape 后 sel=%q fired=%d，want \"\"/0", sel.Get(), fired)
	}
}

// ---- 3. 当前选中值对应禁用项：触发器仍显示 Label、程序写值、清除 ----

func TestUIUXSelectItemDisabledSelectedValue(t *testing.T) {
	city := ui.NewSignal("上海")
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
			ant.Select(city, []string{"北京", "上海", "广州"},
				ant.SelectDisabledOptions([]string{"上海"}),
				ant.AllowClear(),
				ant.OnChange(func() { fired++ }))
		})
	}, 360, 280)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("上海") {
		t.Fatal("初始选中禁用项时触发器仍应显示其 Label 上海")
	}
	if a, ok := selectDisabledNamed(tt, "上海"); !ok || a.Role != ui.RolePopUpButton || a.Disabled {
		t.Errorf("初始选中禁用项时触发器应可访问且未禁用：%+v ok=%v", a, ok)
	}
	selectDisabledOpen(t, tt, "上海")
	sh, ok := selectDisabledOption(tt, "上海")
	if !ok || !sh.Disabled {
		t.Fatalf("上海应为禁用项：%+v ok=%v", sh, ok)
	}
	if sh.Selected || sh.Focused {
		t.Errorf("禁用选中项不该被标成 selected/focused：Selected=%v Focused=%v", sh.Selected, sh.Focused)
	}
	if got := selectDisabledBg(tt, sh, 12); got != 0xf5f5f5 {
		t.Errorf("禁用且选中项底色=%06x，want 禁用容器底 #f5f5f5（不是 selected #e6f4ff）", got)
	}
	assertSelectDisabledText(t, tt, sh, true)
	if got := selectDisabledFocusedName(tt); got != "北京" {
		t.Errorf("打开时焦点应落到首个可用项 北京（跳过禁用的选中项），got %q", got)
	}
	// 点击禁用项无效。
	tt.ClickAt(selectDisabledOptionCenter(sh))
	selectDisabledSettle(t, tt, "点击当前选中的禁用项")
	if city.Get() != "上海" || fired != 0 {
		t.Errorf("点击禁用项后 selected=%q fired=%d，want 上海/0", city.Get(), fired)
	}
	// 改选可用项正常。
	tt.ClickAt(selectDisabledOptionCenter(func() ui.AccessInfo {
		a, _ := selectDisabledOption(tt, "广州")
		return a
	}()))
	selectDisabledSettle(t, tt, "改选广州")
	if city.Get() != "广州" || fired != 1 {
		t.Errorf("改选广州后 selected=%q fired=%d，want 广州/1", city.Get(), fired)
	}
	// 程序写 selected 到禁用项：仍显示 Label，不触发 OnChange。
	city.Set("上海")
	tt.Frame()
	tt.Frame()
	selectDisabledSettle(t, tt, "程序写禁用值")
	if !tt.HasText("上海") || fired != 1 {
		t.Errorf("程序写禁用值后触发器应显示上海且不改 OnChange：has=%v fired=%d", tt.HasText("上海"), fired)
	}
	// 重新打开：禁用项是当前值，但仍不显示 selected 高亮、焦点给首个可用项。
	selectDisabledOpen(t, tt, "上海")
	sh, _ = selectDisabledOption(tt, "上海")
	if got := selectDisabledBg(tt, sh, 12); got != 0xf5f5f5 {
		t.Errorf("程序写禁用值后打开，禁用选中项底色=%06x，want #f5f5f5", got)
	}
	if sh.Selected || sh.Focused {
		t.Errorf("程序写禁用值后禁用项仍不应 selected/focused：Selected=%v Focused=%v", sh.Selected, sh.Focused)
	}
	if got := selectDisabledFocusedName(tt); got != "北京" {
		t.Errorf("程序写禁用值后打开焦点=%q，want 北京", got)
	}
	// AllowClear 仍可清除禁用值，且只触发一次 OnChange。
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("清除禁用值失败: %v", err)
	}
	selectDisabledSettle(t, tt, "清除禁用值")
	if city.Get() != "" || fired != 2 {
		t.Errorf("清除禁用值后 selected=%q fired=%d，want \"\"/2", city.Get(), fired)
	}
	if tr, ok := selectDisabledNamed(tt, "请选择"); !ok || tr.Role != ui.RolePopUpButton || tr.Disabled {
		t.Errorf("清除后触发器应显示占位且未禁用：%+v ok=%v", tr, ok)
	}
	if sh, ok := selectDisabledOption(tt, "上海"); ok && sh.Selected {
		t.Error("清除后下拉里的上海不应再被标成 selected")
	}
}

// ---- 4. SelectGrouped：组级 Disabled / 全局 SelectDisabledOptions / 键盘 ----

func TestUIUXSelectItemDisabledGrouped(t *testing.T) {
	t.Run("group scoped duplicate label", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectGrouped(sel, []ant.SelectGroup{
					{Label: "华东", Options: []string{"上海", "杭州"}, Disabled: []string{"上海", "不存在"}},
					{Label: "华北", Options: []string{"北京", "上海"}},
				}, ant.OnChange(func() { fired++ }))
			})
		}, 440, 360)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		selectDisabledOpen(t, tt, "请选择")
		if !tt.HasText("华东") || !tt.HasText("华北") {
			t.Errorf("分组标题应保留：texts=%v", tt.Texts())
		}
		rows := selectDisabledOptionRows(tt, "上海")
		if len(rows) != 2 {
			t.Fatalf("两个分组都含上海，应有两行；got %d", len(rows))
		}
		if !rows[0].Disabled {
			t.Error("华东组的上海应由 SelectGroup.Disabled 禁用")
		}
		if rows[1].Disabled {
			t.Error("华北组的上海不应被华东组 Disabled 影响（组级列表只作用于本组）")
		}
		for _, name := range []string{"杭州", "北京"} {
			o, ok := selectDisabledOption(tt, name)
			if !ok || o.Disabled {
				t.Errorf("%s 不应被禁用：%+v ok=%v", name, o, ok)
			}
		}
		// 点击华东组禁用上海 → 不改值、不关下拉。
		tt.ClickAt(selectDisabledOptionCenter(rows[0]))
		selectDisabledSettle(t, tt, "点击禁用上海")
		if sel.Get() != "" || fired != 0 || !tt.HasText("杭州") {
			t.Errorf("点击禁用上海后 sel=%q fired=%d open=%v，want \"\"/0/true", sel.Get(), fired, tt.HasText("杭州"))
		}
		// 方向键：杭州 → 北京 → 上海（华北那个可用）；焦点必须落在第二行上海。
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "杭州" {
			t.Errorf("下键 1 焦点=%q，want 杭州（跳过华东禁用上海）", got)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "北京" {
			t.Errorf("下键 2 焦点=%q，want 北京", got)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		fo, ok := selectDisabledFocused(tt)
		if !ok || fo.Name != "上海" {
			t.Fatalf("下键 3 焦点=%+v ok=%v，want 上海（华北可用的那一项）", fo, ok)
		}
		if fo.Bounds.Y != rows[1].Bounds.Y {
			t.Errorf("焦点上海 Y=%.0f，应落在华北组的第二行 Y=%.0f，而不是华东禁用行", fo.Bounds.Y, rows[1].Bounds.Y)
		}
		tt.Key(0, ui.KeyEnter)
		selectDisabledSettle(t, tt, "Enter 选择华北上海")
		if sel.Get() != "上海" || fired != 1 {
			t.Errorf("Enter 后 sel=%q fired=%d，want 上海/1", sel.Get(), fired)
		}
	})

	t.Run("global option and keyboard type-ahead", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectGrouped(sel, []ant.SelectGroup{
					{Label: "East", Options: []string{"Shanghai", "Hangzhou"}, Disabled: []string{"Shanghai"}},
					{Label: "North", Options: []string{"Beijing", "Nanjing"}},
					{Label: "South", Options: []string{"Shenzhen", "Guangzhou"}},
				}, ant.SelectDisabledOptions([]string{"Shenzhen"}), ant.OnChange(func() { fired++ }))
			})
		}, 440, 440)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		selectDisabledOpen(t, tt, "请选择")
		want := map[string]bool{"Shanghai": true, "Hangzhou": false, "Beijing": false, "Nanjing": false, "Shenzhen": true, "Guangzhou": false}
		rows := selectDisabledOptions(tt)
		if len(rows) != 6 {
			t.Fatalf("分组选项数=%d，want 6", len(rows))
		}
		for _, o := range rows {
			if o.Disabled != want[o.Name] {
				t.Errorf("%s Disabled=%v，want %v（组级上海 + 全局深圳）", o.Name, o.Disabled, want[o.Name])
			}
		}
		// 点击禁用 Shanghai 无效。
		sh := selectDisabledOptionRows(tt, "Shanghai")[0]
		tt.ClickAt(selectDisabledOptionCenter(sh))
		selectDisabledSettle(t, tt, "点击禁用 Shanghai")
		if sel.Get() != "" || fired != 0 || !tt.HasText("Hangzhou") {
			t.Errorf("点击禁用 Shanghai 后 sel=%q fired=%d open=%v", sel.Get(), fired, tt.HasText("Hangzhou"))
		}
		// Down 依次跳过禁用项：Hangzhou → Beijing → Nanjing → Guangzhou；再按停留 Guangzhou。
		for i, w := range []string{"Hangzhou", "Beijing", "Nanjing", "Guangzhou", "Guangzhou"} {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if got := selectDisabledFocusedName(tt); got != w {
				t.Errorf("下键 %d 焦点=%q，want %s", i+1, got, w)
			}
		}
		// Home 跳过开头禁用的 Shanghai → Hangzhou；End 跳过结尾禁用的 Shenzhen → Guangzhou。
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "Hangzhou" {
			t.Errorf("Home 后焦点=%q，want Hangzhou", got)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "Guangzhou" {
			t.Errorf("End 后焦点=%q，want Guangzhou", got)
		}
		// type-ahead 'S' 只命中两个禁用项 → 焦点不动；'H' → Hangzhou。
		tt.Advance(1100 * time.Millisecond)
		tt.Frame()
		tt.Key(0, ui.KeyS)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "Guangzhou" {
			t.Errorf("type-ahead 'S' 只命中禁用项，焦点应保持 Guangzhou，got %q", got)
		}
		tt.Advance(1100 * time.Millisecond)
		tt.Frame()
		tt.Key(0, ui.KeyH)
		tt.Frame()
		if got := selectDisabledFocusedName(tt); got != "Hangzhou" {
			t.Errorf("type-ahead 'H' 焦点=%q，want Hangzhou", got)
		}
		tt.Key(0, ui.KeyEnter)
		selectDisabledSettle(t, tt, "Enter 选择 Hangzhou")
		if sel.Get() != "Hangzhou" || fired != 1 {
			t.Errorf("Enter 后 sel=%q fired=%d，want Hangzhou/1", sel.Get(), fired)
		}
	})

	t.Run("all groups disabled", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectGrouped(sel, []ant.SelectGroup{
					{Label: "A组", Options: []string{"甲", "乙"}, Disabled: []string{"甲", "乙"}},
					{Label: "B组", Options: []string{"丙"}, Disabled: []string{"丙"}},
				}, ant.OnChange(func() { fired++ }))
			})
		}, 440, 340)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		selectDisabledOpen(t, tt, "请选择")
		for _, o := range selectDisabledOptions(tt) {
			if !o.Disabled {
				t.Errorf("%s 应禁用", o.Name)
			}
		}
		for _, k := range []ui.Key{ui.KeyDown, ui.KeyEnd, ui.KeyHome, ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, k)
			tt.Frame()
			if sel.Get() != "" || fired != 0 {
				t.Errorf("全禁用分组按 %v 后 sel=%q fired=%d", k, sel.Get(), fired)
			}
		}
		tt.Key(0, ui.KeyEscape)
		selectDisabledSettle(t, tt, "分组全禁用 Escape")
		if tt.HasText("丙") {
			t.Error("分组全禁用时 Escape 应关闭下拉")
		}
	})
}

// ---- 5. SelectOf：SelectItem.Disabled / 程序写值 / 清除 / 标签选项 ----

func TestUIUXSelectItemDisabledSelectOf(t *testing.T) {
	type env struct{ name string }
	sel := ui.NewSignal(env{"prod"})
	fired := 0
	items := []ant.SelectItem[env]{
		{Label: "测试", Value: env{"test"}},
		{Label: "生产", Value: env{"prod"}, Disabled: true},
		{Label: "预发", Value: env{"staging"}},
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
			ant.SelectOf(sel, items, ant.AllowClear(), ant.OnChange(func() { fired++ }))
		})
	}, 440, 280)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	// 初始值对应禁用项：触发器仍显示 Label，且未禁用。
	if !tt.HasText("生产") {
		t.Fatal("SelectOf 初始值对应禁用项时应仍显示 生产")
	}
	if a, ok := selectDisabledNamed(tt, "生产"); !ok || a.Role != ui.RolePopUpButton || a.Disabled {
		t.Errorf("SelectOf 触发器应可访问且未禁用：%+v ok=%v", a, ok)
	}
	selectDisabledOpen(t, tt, "生产")
	prod, ok := selectDisabledOption(tt, "生产")
	if !ok || !prod.Disabled {
		t.Fatalf("生产应为禁用项：%+v ok=%v", prod, ok)
	}
	if prod.Selected || prod.Focused {
		t.Errorf("禁用选中值不应标 selected/focused：Selected=%v Focused=%v", prod.Selected, prod.Focused)
	}
	if got := selectDisabledBg(tt, prod, 12); got != 0xf5f5f5 {
		t.Errorf("禁用选中值底色=%06x，want #f5f5f5", got)
	}
	assertSelectDisabledText(t, tt, prod, true)
	if got := selectDisabledFocusedName(tt); got != "测试" {
		t.Errorf("打开时焦点=%q，want 测试（跳过禁用的当前值）", got)
	}
	// 点击禁用项不改值；点击可用项正常。
	tt.ClickAt(selectDisabledOptionCenter(prod))
	selectDisabledSettle(t, tt, "点击禁用生产")
	if sel.Peek() != (env{"prod"}) || fired != 0 {
		t.Errorf("点击禁用生产后 sel=%+v fired=%d，want prod/0", sel.Peek(), fired)
	}
	testRow, _ := selectDisabledOption(tt, "测试")
	tt.ClickAt(selectDisabledOptionCenter(testRow))
	selectDisabledSettle(t, tt, "点击测试")
	if sel.Peek() != (env{"test"}) || fired != 1 {
		t.Errorf("点击测试后 sel=%+v fired=%d，want test/1", sel.Peek(), fired)
	}
	if !tt.HasText("测试") || tt.HasText("生产") {
		t.Errorf("选中测试后触发器应显示测试：texts=%v", tt.Texts())
	}
	// 程序写 selected 到禁用值：触发器显示其 Label，不触发 OnChange；打开后不显示 selected 高亮。
	sel.Set(env{"prod"})
	tt.Frame()
	tt.Frame()
	selectDisabledSettle(t, tt, "程序写 prod")
	if !tt.HasText("生产") || fired != 1 {
		t.Errorf("程序写 prod 后应显示生产、OnChange 不变：has=%v fired=%d", tt.HasText("生产"), fired)
	}
	selectDisabledOpen(t, tt, "生产")
	prod, _ = selectDisabledOption(tt, "生产")
	if prod.Selected || prod.Focused {
		t.Errorf("程序写禁用值后禁用项不应 selected/focused：%v/%v", prod.Selected, prod.Focused)
	}
	if got := selectDisabledBg(tt, prod, 12); got != 0xf5f5f5 {
		t.Errorf("程序写禁用值后禁用项底色=%06x，want #f5f5f5", got)
	}
	if got := selectDisabledFocusedName(tt); got != "测试" {
		t.Errorf("程序写禁用值后打开焦点=%q，want 测试", got)
	}
	// AllowClear 清除：泛型值归零、触发器回占位、只触发一次 OnChange。
	if err := tt.Click(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("SelectOf 点击清除失败: %v", err)
	}
	selectDisabledSettle(t, tt, "SelectOf 清除")
	if sel.Peek() != (env{}) || fired != 2 {
		t.Errorf("SelectOf 清除后 sel=%+v fired=%d，want 零值/2", sel.Peek(), fired)
	}
	if tr, ok := selectDisabledNamed(tt, "请选择"); !ok || tr.Role != ui.RolePopUpButton || tr.Disabled {
		t.Errorf("SelectOf 清除后触发器应显示占位且未禁用：%+v ok=%v", tr, ok)
	}
	if p, ok := selectDisabledOption(tt, "生产"); ok && p.Selected {
		t.Error("SelectOf 清除后下拉里的生产不应再被标成 selected")
	}
	// 清除后仍可程序写禁用值，再由用户改选可用项。
	sel.Set(env{"prod"})
	tt.Frame()
	tt.Frame()
	if fired != 2 || !tt.HasText("生产") {
		t.Errorf("清除后程序写 prod 应显示生产且不改 OnChange：fired=%d has=%v", fired, tt.HasText("生产"))
	}
	selectDisabledOpen(t, tt, "生产")
	staging, _ := selectDisabledOption(tt, "预发")
	tt.ClickAt(selectDisabledOptionCenter(staging))
	selectDisabledSettle(t, tt, "改选预发")
	if sel.Peek() != (env{"staging"}) || fired != 3 {
		t.Errorf("改选预发后 sel=%+v fired=%d，want staging/3", sel.Peek(), fired)
	}

	// SelectDisabledOptions 也能作用于 SelectOf（按 Label）；SelectItem.Disabled 与之取并集。
	t.Run("label option applies to SelectOf", func(t *testing.T) {
		sel2 := ui.NewSignal(env{"test"})
		fired2 := 0
		tt2 := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectOf(sel2, []ant.SelectItem[env]{
					{Label: "测试", Value: env{"test"}},
					{Label: "生产", Value: env{"prod"}},
					{Label: "预发", Value: env{"staging"}},
				}, ant.SelectDisabledOptions([]string{"生产"}), ant.OnChange(func() { fired2++ }))
			})
		}, 440, 240)
		defer tt2.Close()
		tt2.SetLocale("zh-Hans")
		tt2.Frame()
		tt2.Frame()
		selectDisabledOpen(t, tt2, "测试")
		prod2, ok := selectDisabledOption(tt2, "生产")
		if !ok || !prod2.Disabled {
			t.Fatalf("SelectOf + SelectDisabledOptions 的 生产 应禁用：%+v ok=%v", prod2, ok)
		}
		tt2.ClickAt(selectDisabledOptionCenter(prod2))
		selectDisabledSettle(t, tt2, "SelectOf 点击禁用生产")
		if sel2.Peek() != (env{"test"}) || fired2 != 0 {
			t.Errorf("点击禁用生产后 sel=%+v fired=%d，want test/0", sel2.Peek(), fired2)
		}
		stg, _ := selectDisabledOption(tt2, "预发")
		tt2.ClickAt(selectDisabledOptionCenter(stg))
		selectDisabledSettle(t, tt2, "SelectOf 点击预发")
		if sel2.Peek() != (env{"staging"}) || fired2 != 1 {
			t.Errorf("点击预发后 sel=%+v fired=%d，want staging/1", sel2.Peek(), fired2)
		}
	})
}

// ---- 6. SelectMulti：显式禁用 + MaxCount 上限叠加、已选取消、清除、键盘 ----

func TestUIUXSelectItemDisabledMulti(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"Alpha", "Beta"}, slices.Equal)
	fired := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
			ant.SelectMulti(tags, []string{"Alpha", "Beta", "Gamma", "Delta"},
				ant.SelectDisabledOptions([]string{"Beta"}),
				ant.SelectMultiMaxCount(2),
				ant.AllowClear(),
				ant.OnChange(func() { fired++ }))
		})
	}, 440, 300)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	loc := ant.CurrentLocale()
	alphaRemove := fmt.Sprintf(loc.RemoveTagFormat, "Alpha")
	betaRemove := fmt.Sprintf(loc.RemoveTagFormat, "Beta")
	gammaRemove := fmt.Sprintf(loc.RemoveTagFormat, "Gamma")
	// 显式禁用已选项的标签不显示移除按钮；普通已选项仍可移除。
	if _, ok := tt.Find(alphaRemove); !ok {
		t.Errorf("可用的已选项 Alpha 应有移除按钮 %q", alphaRemove)
	}
	if _, ok := tt.Find(betaRemove); ok {
		t.Errorf("显式禁用的已选项 Beta 不应显示移除按钮 %q（antd closable=!itemDisabled）", betaRemove)
	}
	selectDisabledOpen(t, tt, "多选下拉")
	opt := func(name string) ui.AccessInfo {
		t.Helper()
		a, ok := selectDisabledOption(tt, name)
		if !ok {
			t.Fatalf("找不到选项 %q", name)
		}
		return a
	}
	// 初始：Alpha 已选且 active（焦点）；Beta 显式禁用且已选；Gamma/Delta 上限禁用的未选项。
	a, b, g, d := opt("Alpha"), opt("Beta"), opt("Gamma"), opt("Delta")
	if a.Disabled || !a.Selected || !a.Focused {
		t.Errorf("Alpha 初始应 enabled/selected/focused：disabled=%v selected=%v focused=%v", a.Disabled, a.Selected, a.Focused)
	}
	if !b.Disabled || !b.Selected || b.Focused {
		t.Errorf("Beta 初始应 disabled/selected/not focused：%v/%v/%v", b.Disabled, b.Selected, b.Focused)
	}
	if !g.Disabled || g.Selected || !d.Disabled || d.Selected {
		t.Errorf("上限=2 且已选 2 项时未选的 Gamma/Delta 应禁用：G=%+v D=%+v", g, d)
	}
	if got := selectDisabledBg(tt, a, 50); got != 0xbae0ff {
		t.Errorf("Alpha（已选+active）底色=%06x，want #bae0ff", got)
	}
	if got := selectDisabledBg(tt, b, 50); got != 0xf5f5f5 {
		t.Errorf("Beta（显式禁用+已选）底色=%06x，want #f5f5f5", got)
	}
	if got := selectDisabledBg(tt, g, 50); got != 0xffffff {
		t.Errorf("Gamma（上限禁用未选）底色=%06x，want 白", got)
	}
	assertSelectDisabledText(t, tt, a, false)
	assertSelectDisabledText(t, tt, b, true)
	assertSelectDisabledText(t, tt, g, true)
	if !selectDisabledHasBlue(tt, a) {
		t.Error("可用的已选项 Alpha 应显示主色勾选图标")
	}
	if selectDisabledHasBlue(tt, b) {
		t.Error("禁用且已选的 Beta 勾选应为禁用色（灰色），不应有主色像素")
	}

	// 点击显式禁用 Beta（已选）不能取消；点击上限禁用的 Gamma 不能新增。
	tt.ClickAt(selectDisabledOptionCenter(b))
	selectDisabledSettle(t, tt, "点击禁用已选 Beta")
	if !slices.Equal(tags.Peek(), []string{"Alpha", "Beta"}) || fired != 0 {
		t.Errorf("点击禁用 Beta 后 tags=%v fired=%d，want [Alpha Beta]/0", tags.Peek(), fired)
	}
	tt.ClickAt(selectDisabledOptionCenter(g))
	selectDisabledSettle(t, tt, "点击上限禁用 Gamma")
	if !slices.Equal(tags.Peek(), []string{"Alpha", "Beta"}) || fired != 0 {
		t.Errorf("达到上限点击 Gamma 后 tags=%v fired=%d，want [Alpha Beta]/0", tags.Peek(), fired)
	}
	if !tt.HasText("Delta") {
		t.Error("多选点击禁用项 / 上限项后下拉应保持打开")
	}

	// 已选中的可用 Alpha 即使在上限时仍可取消（点选项）：Beta 保留，上限解除 → Gamma/Delta 可用。
	tt.ClickAt(selectDisabledOptionCenter(a))
	selectDisabledSettle(t, tt, "取消已选 Alpha")
	if !slices.Equal(tags.Peek(), []string{"Beta"}) || fired != 1 {
		t.Errorf("取消 Alpha 后 tags=%v fired=%d，want [Beta]/1", tags.Peek(), fired)
	}
	if got := opt("Gamma"); got.Disabled {
		t.Error("已选 1 < 上限 2 时 Gamma 应重新可用")
	}
	if got := opt("Delta"); got.Disabled {
		t.Error("已选 1 < 上限 2 时 Delta 应重新可用")
	}
	if got := opt("Beta"); !got.Disabled || !got.Selected {
		t.Errorf("Beta 仍应显式禁用且已选：%+v", got)
	}
	if _, ok := tt.Find(alphaRemove); ok {
		t.Errorf("Alpha 取消后不应再有移除按钮 %q", alphaRemove)
	}

	// 选择 Gamma（达到上限）→ Beta/Gamma 已选，Alpha/Delta 未选均上限禁用；显式 Beta 仍禁用。
	tt.ClickAt(selectDisabledOptionCenter(opt("Gamma")))
	selectDisabledSettle(t, tt, "选择 Gamma")
	if !slices.Equal(tags.Peek(), []string{"Beta", "Gamma"}) || fired != 2 {
		t.Errorf("选择 Gamma 后 tags=%v fired=%d，want [Beta Gamma]/2", tags.Peek(), fired)
	}
	if got := opt("Alpha"); !got.Disabled {
		t.Error("再次达到上限后未选的 Alpha 应上限禁用")
	}
	if got := opt("Delta"); !got.Disabled {
		t.Error("再次达到上限后未选的 Delta 应上限禁用")
	}
	if got := opt("Gamma"); got.Disabled || !got.Selected {
		t.Errorf("Gamma 已选且未显式禁用，应 enabled+selected：%+v", got)
	}
	if got := opt("Beta"); !got.Disabled || !got.Selected {
		t.Errorf("Beta 仍显式禁用+已选：%+v", got)
	}

	// 上限时仍可通过标签 × 移除已选的普通项 Gamma（显式禁用的 Beta 无 ×）。
	rect, ok := tt.Find(gammaRemove)
	if !ok {
		t.Fatalf("上限时已选普通项 Gamma 仍应有移除按钮 %q", gammaRemove)
	}
	tt.ClickAt(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	selectDisabledSettle(t, tt, "移除 Gamma 标签")
	if !slices.Equal(tags.Peek(), []string{"Beta"}) || fired != 3 {
		t.Errorf("移除 Gamma 后 tags=%v fired=%d，want [Beta]/3", tags.Peek(), fired)
	}
	if got := opt("Delta"); got.Disabled {
		t.Error("移除 Gamma 后低于上限，Delta 应可用")
	}

	// AllowClear 清空剩余显式禁用已选项 Beta：值空、回调一次；之后 Beta 仍不可选。
	if err := tt.Click(loc.ClearSelect); err != nil {
		t.Fatalf("SelectMulti 点击清除失败: %v", err)
	}
	selectDisabledSettle(t, tt, "SelectMulti 清除")
	if tags.Peek() != nil && len(tags.Peek()) != 0 {
		t.Errorf("清除后 tags=%v，want 空", tags.Peek())
	}
	if fired != 4 {
		t.Errorf("清除后 OnChange=%d，want 4", fired)
	}
	if !tt.HasText("请选择") {
		t.Error("清除后应显示占位")
	}
	if got := opt("Beta"); !got.Disabled || got.Selected {
		t.Errorf("清除后 Beta 仍禁用且未选：%+v", got)
	}
	tt.ClickAt(selectDisabledOptionCenter(opt("Beta")))
	selectDisabledSettle(t, tt, "清除后点击禁用 Beta")
	if len(tags.Peek()) != 0 || fired != 4 {
		t.Errorf("清除后点击禁用 Beta 不应选中：tags=%v fired=%d", tags.Peek(), fired)
	}

	t.Run("keyboard type-ahead and all disabled", func(t *testing.T) {
		tags2 := ui.NewSignalFunc([]string(nil), slices.Equal)
		fired2 := 0
		tt2 := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectMulti(tags2, []string{"Alpha", "Beta", "Gamma", "Delta", "Echo"},
					ant.SelectDisabledOptions([]string{"Beta", "Delta"}),
					ant.OnChange(func() { fired2++ }))
			})
		}, 440, 340)
		defer tt2.Close()
		tt2.SetLocale("zh-Hans")
		tt2.Frame()
		tt2.Frame()
		selectDisabledOpen(t, tt2, "多选下拉")
		for i, w := range []string{"Alpha", "Gamma", "Echo", "Echo"} {
			tt2.Key(0, ui.KeyDown)
			tt2.Frame()
			if got := selectDisabledFocusedName(tt2); got != w {
				t.Errorf("多选下键 %d 焦点=%q，want %s", i+1, got, w)
			}
		}
		tt2.Key(0, ui.KeyUp)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Gamma" {
			t.Errorf("多选上键焦点=%q，want Gamma", got)
		}
		tt2.Key(0, ui.KeyHome)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Alpha" {
			t.Errorf("多选 Home 焦点=%q，want Alpha", got)
		}
		tt2.Key(0, ui.KeyEnd)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Echo" {
			t.Errorf("多选 End 焦点=%q，want Echo", got)
		}
		tt2.Advance(1100 * time.Millisecond)
		tt2.Frame()
		tt2.Key(0, ui.KeyB)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Echo" {
			t.Errorf("多选 type-ahead 'B' 只命中禁用 Beta，焦点应保持 Echo，got %q", got)
		}
		tt2.Advance(1100 * time.Millisecond)
		tt2.Frame()
		tt2.Key(0, ui.KeyG)
		tt2.Frame()
		if got := selectDisabledFocusedName(tt2); got != "Gamma" {
			t.Errorf("多选 type-ahead 'G' 焦点=%q，want Gamma", got)
		}
		// 空格切换 Gamma 选中；Enter 再切换回未选。
		tt2.Key(0, ui.KeySpace)
		tt2.Frame()
		if !slices.Equal(tags2.Peek(), []string{"Gamma"}) || fired2 != 1 {
			t.Errorf("多选空格后 tags=%v fired=%d，want [Gamma]/1", tags2.Peek(), fired2)
		}
		tt2.Key(0, ui.KeyEnter)
		tt2.Frame()
		if len(tags2.Peek()) != 0 || fired2 != 2 {
			t.Errorf("多选 Enter 取消后 tags=%v fired=%d，want []/2", tags2.Peek(), fired2)
		}
		tt2.Key(0, ui.KeyEscape)
		selectDisabledSettle(t, tt2, "多选 Escape")
		if tt2.HasText("Echo") {
			t.Error("多选 Escape 应关闭下拉")
		}

		// 全禁用：点击 / 键控不崩、不切换、可 Escape 关闭。
		tags3 := ui.NewSignalFunc([]string(nil), slices.Equal)
		fired3 := 0
		tt3 := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectMulti(tags3, []string{"Alpha", "Beta"},
					ant.SelectDisabledOptions([]string{"Alpha", "Beta"}),
					ant.OnChange(func() { fired3++ }))
			})
		}, 440, 260)
		defer tt3.Close()
		tt3.SetLocale("zh-Hans")
		tt3.Frame()
		tt3.Frame()
		selectDisabledOpen(t, tt3, "多选下拉")
		for _, o := range selectDisabledOptions(tt3) {
			if !o.Disabled {
				t.Errorf("多选全禁用时 %s 应禁用", o.Name)
			}
		}
		al, _ := selectDisabledOption(tt3, "Alpha")
		tt3.ClickAt(selectDisabledOptionCenter(al))
		tt3.Frame()
		if len(tags3.Peek()) != 0 || fired3 != 0 || !tt3.HasText("Beta") {
			t.Errorf("多选全禁用点击后 tags=%v fired=%d open=%v", tags3.Peek(), fired3, tt3.HasText("Beta"))
		}
		for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyHome, ui.KeyEnd, ui.KeyEnter, ui.KeySpace, ui.KeyA} {
			tt3.Key(0, k)
			tt3.Frame()
			if len(tags3.Peek()) != 0 || fired3 != 0 || !tt3.HasText("Beta") {
				t.Errorf("多选全禁用按 %v 后 tags=%v fired=%d open=%v", k, tags3.Peek(), fired3, tt3.HasText("Beta"))
			}
		}
		tt3.Key(0, ui.KeyEscape)
		selectDisabledSettle(t, tt3, "多选全禁用 Escape")
		if tt3.HasText("Beta") {
			t.Error("多选全禁用 Escape 应关闭")
		}
	})
}

// ---- 7. SelectSearch：过滤 / 高亮 / 点击 / 键盘 / 当前禁用值 / 清除 / 全禁用 ----

func TestUIUXSelectItemDisabledSearch(t *testing.T) {
	loc := ant.CurrentLocale()
	searchLabel := loc.SelectSearchLabel

	t.Run("filter highlight click and keyboard", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectSearch(sel, []string{"Alpha", "Beta", "Gamma", "Delta", "Echo"},
					ant.SelectDisabledOptions([]string{"Beta", "Delta"}),
					ant.AllowClear(),
					ant.OnChange(func() { fired++ }))
			})
		}, 440, 360)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		selectDisabledOpen(t, tt, searchLabel)
		want := map[string]bool{"Alpha": false, "Beta": true, "Gamma": false, "Delta": true, "Echo": false}
		for _, o := range selectDisabledOptions(tt) {
			if o.Disabled != want[o.Name] {
				t.Errorf("搜索候选 %s Disabled=%v，want %v", o.Name, o.Disabled, want[o.Name])
			}
			assertSelectDisabledText(t, tt, o, o.Disabled)
		}
		beta, _ := selectDisabledOption(tt, "Beta")
		if got := selectDisabledBg(tt, beta, 12); got != 0xffffff {
			t.Errorf("未选禁用候选 Beta 底色=%06x，want 白", got)
		}
		if selectDisabledChosen(tt) != "" {
			t.Errorf("刚打开时应无高亮候选，got %q", selectDisabledChosen(tt))
		}
		// hover 禁用候选：底、文字、高亮都不变。
		spot := ui.Point{X: beta.Bounds.X + beta.Bounds.W - 12, Y: beta.Bounds.Y + beta.Bounds.H/2}
		bgBefore := selectDisabledPx(tt, int(spot.X), int(spot.Y))
		textBefore := selectDisabledMinRGBSum(tt, beta)
		tt.MoveTo(spot)
		tt.Frame()
		if got := selectDisabledPx(tt, int(spot.X), int(spot.Y)); got != bgBefore {
			t.Errorf("hover 禁用候选后底色 %06x → %06x，应不变", bgBefore, got)
		}
		if got := selectDisabledMinRGBSum(tt, beta); got != textBefore {
			t.Errorf("hover 禁用候选后文字 minSum %d → %d，应不变", textBefore, got)
		}
		if tt.FrameRequested() {
			t.Error("hover 禁用候选不应请求过渡帧")
		}
		if selectDisabledChosen(tt) != "" {
			t.Errorf("hover 禁用候选不应高亮，got %q", selectDisabledChosen(tt))
		}
		// 点击禁用候选无效、不关闭。
		tt.ClickAt(selectDisabledOptionCenter(beta))
		selectDisabledSettle(t, tt, "点击禁用候选")
		if sel.Get() != "" || fired != 0 || !tt.HasText("Echo") {
			t.Errorf("点击禁用候选后 sel=%q fired=%d open=%v，want \"\"/0/true", sel.Get(), fired, tt.HasText("Echo"))
		}
		// 方向键跳过禁用候选：Alpha → Gamma → Echo；再下不变。
		for i, w := range []string{"Alpha", "Gamma", "Echo", "Echo"} {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if got := selectDisabledChosen(tt); got != w {
				t.Errorf("搜索下键 %d 高亮=%q，want %s（跳过禁用的 Beta/Delta）", i+1, got, w)
			}
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if got := selectDisabledChosen(tt); got != "Gamma" {
			t.Errorf("搜索上键高亮=%q，want Gamma", got)
		}
		// Home / End：MyGo 的 ComboboxBase 无列表导航（留作输入框光标键），
		// 不能改变值 / 高亮 / 触发 OnChange，也不崩溃。
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		if sel.Get() != "" || fired != 0 {
			t.Errorf("搜索 Home 后 sel=%q fired=%d，应不变", sel.Get(), fired)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if sel.Get() != "" || fired != 0 {
			t.Errorf("搜索 End 后 sel=%q fired=%d，应不变", sel.Get(), fired)
		}
		// 过滤到仅禁用候选 Beta：不高亮、Down 不动、Enter 不选。
		tt.Type("B")
		tt.Frame()
		if !tt.HasText("Beta") || tt.HasText("Alpha") || tt.HasText("Gamma") {
			t.Errorf("键入 B 后应只剩 Beta：texts=%v", tt.Texts())
		}
		if got := selectDisabledChosen(tt); got != "" {
			t.Errorf("过滤到仅禁用候选时不应高亮，got %q", got)
		}
		betaFiltered, ok := selectDisabledOption(tt, "Beta")
		if !ok || !betaFiltered.Disabled {
			t.Errorf("过滤后的 Beta 仍应存在且禁用：%+v ok=%v", betaFiltered, ok)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := selectDisabledChosen(tt); got != "" {
			t.Errorf("仅禁用候选时 Down 不应高亮，got %q", got)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if sel.Get() != "" || fired != 0 || !tt.HasText("Beta") {
			t.Errorf("仅禁用候选时 Enter 后 sel=%q fired=%d open=%v，want \"\"/0/true", sel.Get(), fired, tt.HasText("Beta"))
		}
		// 清空过滤词后重新出现全部候选（禁用标记不变），键入 G 只剩可用的 Gamma 并自动高亮，Enter 选中。
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if !tt.HasText("Alpha") || !tt.HasText("Echo") {
			t.Errorf("退格清空过滤词后应恢复全部候选：texts=%v", tt.Texts())
		}
		tt.Type("G")
		tt.Frame()
		if got := selectDisabledChosen(tt); got != "Gamma" {
			t.Errorf("键入 G 过滤后高亮=%q，want Gamma", got)
		}
		if sel.Get() != "" || fired != 0 {
			t.Errorf("过滤阶段不应改值：sel=%q fired=%d", sel.Get(), fired)
		}
		tt.Key(0, ui.KeyEnter)
		selectDisabledSettle(t, tt, "搜索 Enter 选择 Gamma")
		if sel.Get() != "Gamma" || fired != 1 {
			t.Errorf("搜索 Enter 后 sel=%q fired=%d，want Gamma/1", sel.Get(), fired)
		}
		if a, ok := selectDisabledNamed(tt, searchLabel); !ok || a.Disabled || a.Value != "Gamma" {
			t.Errorf("选中 Gamma 后输入框可访问值应为 Gamma 且未禁用：%+v ok=%v", a, ok)
		}
	})

	t.Run("selected disabled value clear and programmatic set", func(t *testing.T) {
		sel := ui.NewSignal("Beta")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectSearch(sel, []string{"Alpha", "Beta", "Gamma"},
					ant.SelectDisabledOptions([]string{"Beta"}),
					ant.AllowClear(),
					ant.OnChange(func() { fired++ }))
			})
		}, 440, 300)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		// 初始选中禁用 Beta：输入框显示 Beta（Value），仍可访问且未禁用。
		if a, ok := selectDisabledNamed(tt, searchLabel); !ok || a.Disabled || a.Value != "Beta" {
			t.Fatalf("选中禁用值时输入框应显示 Beta 且未禁用：%+v ok=%v", a, ok)
		}
		selectDisabledOpen(t, tt, searchLabel)
		// query 初始化为 Beta → 只显示禁用候选 Beta，无高亮。
		rows := selectDisabledOptions(tt)
		if len(rows) != 1 || rows[0].Name != "Beta" || !rows[0].Disabled {
			t.Fatalf("选中 Beta 打开后应只剩禁用候选 Beta：%+v", rows)
		}
		if rows[0].Selected || rows[0].Focused {
			t.Errorf("当前禁用值不应显示 selected/focused：%v/%v", rows[0].Selected, rows[0].Focused)
		}
		if got := selectDisabledBg(tt, rows[0], 12); got != 0xf5f5f5 {
			t.Errorf("禁用当前值候选底色=%06x，want #f5f5f5", got)
		}
		tt.ClickAt(selectDisabledOptionCenter(rows[0]))
		selectDisabledSettle(t, tt, "搜索点击禁用当前值")
		if sel.Get() != "Beta" || fired != 0 {
			t.Errorf("点击禁用当前值后 sel=%q fired=%d，want Beta/0", sel.Get(), fired)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if sel.Get() != "Beta" || fired != 0 {
			t.Errorf("仅禁用候选时 Down/Enter 后 sel=%q fired=%d，want Beta/0", sel.Get(), fired)
		}
		// 程序写禁用值仍是当前值：输入框显示 Beta、不触发 OnChange（初始已是 Beta，
		// 先切到启用 Alpha 再写回 Beta，验证写入确实改变了显示与选择）。
		sel.Set("Alpha")
		tt.Frame()
		tt.Frame()
		selectDisabledSettle(t, tt, "程序写 Alpha")
		if a, _ := selectDisabledNamed(tt, searchLabel); a.Value != "Alpha" {
			t.Errorf("程序写 Alpha 后输入框 Value=%q，want Alpha", a.Value)
		}
		if fired != 0 {
			t.Errorf("程序写值不应触发 OnChange，fired=%d", fired)
		}
		sel.Set("Beta")
		tt.Frame()
		tt.Frame()
		selectDisabledSettle(t, tt, "程序写回 Beta")
		if a, ok := selectDisabledNamed(tt, searchLabel); !ok || a.Disabled || a.Value != "Beta" {
			t.Errorf("程序写回禁用值后输入框应显示 Beta 且未禁用：%+v ok=%v", a, ok)
		}
		if fired != 0 {
			t.Errorf("程序写回禁用值不应触发 OnChange，fired=%d", fired)
		}
		// AllowClear 仍可清除；清后重新点输入框聚焦，键入 G → 高亮 Gamma → Enter 选中。
		if err := tt.Click(loc.Clear); err != nil {
			t.Fatalf("SelectSearch 点击清除失败: %v", err)
		}
		selectDisabledSettle(t, tt, "搜索清除")
		if sel.Get() != "" || fired != 1 {
			t.Errorf("搜索清除后 sel=%q fired=%d，want \"\"/1", sel.Get(), fired)
		}
		if a, _ := selectDisabledNamed(tt, searchLabel); a.Value != "" {
			t.Errorf("搜索清除后输入框 Value=%q，want 空", a.Value)
		}
		if err := tt.Click(searchLabel); err != nil {
			t.Fatalf("清除后重新点击搜索框失败: %v", err)
		}
		selectDisabledSettle(t, tt, "重新聚焦搜索框")
		tt.Type("G")
		tt.Frame()
		if got := selectDisabledChosen(tt); got != "Gamma" {
			t.Errorf("清除后键入 G 高亮=%q，want Gamma", got)
		}
		tt.Key(0, ui.KeyEnter)
		selectDisabledSettle(t, tt, "搜索选择 Gamma")
		if sel.Get() != "Gamma" || fired != 2 {
			t.Errorf("最终选择 Gamma 后 sel=%q fired=%d，want Gamma/2", sel.Get(), fired)
		}
	})

	t.Run("all disabled", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectSearch(sel, []string{"Alpha", "Beta", "Gamma"},
					ant.SelectDisabledOptions([]string{"Alpha", "Beta", "Gamma"}),
					ant.OnChange(func() { fired++ }))
			})
		}, 440, 320)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		selectDisabledOpen(t, tt, searchLabel)
		opts := selectDisabledOptions(tt)
		if len(opts) != 3 {
			t.Fatalf("搜索全禁用时候选数=%d，want 3", len(opts))
		}
		for _, o := range opts {
			if !o.Disabled {
				t.Errorf("搜索全禁用时 %s 应禁用", o.Name)
			}
		}
		// 点击禁用候选、方向键 / Enter / Space 均不改值；可继续过滤到禁用候选。
		tt.ClickAt(selectDisabledOptionCenter(opts[0]))
		selectDisabledSettle(t, tt, "搜索全禁用点击")
		for _, k := range []ui.Key{ui.KeyDown, ui.KeyUp, ui.KeyEnd, ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, k)
			tt.Frame()
			if sel.Get() != "" || fired != 0 {
				t.Errorf("搜索全禁用按 %v 后 sel=%q fired=%d，want \"\"/0", k, sel.Get(), fired)
			}
			if !tt.HasText("Gamma") {
				t.Errorf("搜索全禁用按 %v 后不应关闭下拉", k)
			}
		}
		tt.Type("Al")
		tt.Frame()
		if !tt.HasText("Alpha") || tt.HasText("Gamma") {
			t.Errorf("搜索全禁用键入 Al 后应只剩 Alpha：texts=%v", tt.Texts())
		}
		if got := selectDisabledChosen(tt); got != "" {
			t.Errorf("搜索全禁用过滤后不应高亮，got %q", got)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if sel.Get() != "" || fired != 0 {
			t.Errorf("搜索全禁用过滤后 Down/Enter sel=%q fired=%d", sel.Get(), fired)
		}
		tt.Key(0, ui.KeyEscape)
		selectDisabledSettle(t, tt, "搜索全禁用 Escape")
		if tt.HasText("Alpha") {
			t.Error("搜索全禁用时 Escape 应关闭下拉")
		}
		if sel.Get() != "" || fired != 0 {
			t.Errorf("搜索全禁用 Escape 后 sel=%q fired=%d", sel.Get(), fired)
		}
	})
}

// ---- 8. 整控件 Disabled(true) 保持旧行为、优先于逐项禁用 ----

func TestUIUXSelectItemDisabledWholeControl(t *testing.T) {
	t.Run("Select", func(t *testing.T) {
		mk := func(options ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					ant.Select(ui.NewSignal("北京"), []string{"北京", "上海", "广州"},
						append([]ant.ControlOption{ant.Disabled(true), ant.OnChange(func() {})}, options...)...)
				})
			}
		}
		plainClosed, _ := selectDisabledShots(t, mk(), 360, 200, "")
		itemClosed, _ := selectDisabledShots(t, mk(ant.SelectDisabledOptions([]string{"上海"})), 360, 200, "")
		if !bytes.Equal(plainClosed, itemClosed) {
			t.Error("整控件 Disabled(true) 时是否传 SelectDisabledOptions 应逐像素一致（逐项禁用不改变禁用整控件的画面）")
		}
		// 整控件禁用时点击触发器不打开下拉、不改值、不回调。
		city := ui.NewSignal("北京")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.Select(city, []string{"北京", "上海", "广州"}, ant.Disabled(true),
					ant.SelectDisabledOptions([]string{"上海"}), ant.OnChange(func() { fired++ }))
			})
		}, 360, 220)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		tr, ok := selectDisabledNamed(tt, "北京")
		if !ok || tr.Role != ui.RolePopUpButton || !tr.Disabled {
			t.Fatalf("整控件禁用时触发器应可访问且 Disabled=true：%+v ok=%v", tr, ok)
		}
		tt.ClickAt(ui.Point{X: tr.Bounds.X + tr.Bounds.W/2, Y: tr.Bounds.Y + tr.Bounds.H/2})
		selectDisabledSettle(t, tt, "点击禁用整控件")
		if tt.HasText("上海") || city.Get() != "北京" || fired != 0 {
			t.Errorf("整控件禁用时点击应无效：open=%v sel=%q fired=%d", tt.HasText("上海"), city.Get(), fired)
		}
	})

	t.Run("SelectMulti", func(t *testing.T) {
		mk := func(options ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				// 已选里包含一个同时被 SelectDisabledOptions 命中的标签：整控件禁用时
				// 旧观感（标签 × 照常显示）必须优先，不因逐项禁用而消失。
				tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					ant.SelectMulti(tags, []string{"北京", "上海", "广州"},
						append([]ant.ControlOption{ant.Disabled(true), ant.AllowClear(), ant.OnChange(func() {})}, options...)...)
				})
			}
		}
		plain, _ := selectDisabledShots(t, mk(), 360, 200, "")
		item, _ := selectDisabledShots(t, mk(ant.SelectDisabledOptions([]string{"上海"})), 360, 200, "")
		if !bytes.Equal(plain, item) {
			t.Error("SelectMulti 整控件 Disabled(true) 时是否传 SelectDisabledOptions 应逐像素一致")
		}
		tags := ui.NewSignalFunc([]string{"北京", "上海"}, slices.Equal)
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.SelectMulti(tags, []string{"北京", "上海", "广州"}, ant.Disabled(true),
					ant.SelectDisabledOptions([]string{"上海"}), ant.OnChange(func() { fired++ }))
			})
		}, 360, 220)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		removed := fmt.Sprintf(ant.CurrentLocale().RemoveTagFormat, "上海")
		if _, ok := tt.Find(removed); !ok {
			t.Errorf("整控件 Disabled(true) 时标签移除按钮 %q 应保持旧观感（逐项禁用不隐藏它）", removed)
		}
		tr, ok := selectDisabledNamed(tt, "多选下拉")
		if !ok || tr.Role != ui.RolePopUpButton || !tr.Disabled {
			t.Fatalf("多选整控件禁用时触发器应 Disabled：%+v ok=%v", tr, ok)
		}
		tt.ClickAt(ui.Point{X: tr.Bounds.X + tr.Bounds.W/2, Y: tr.Bounds.Y + tr.Bounds.H/2})
		selectDisabledSettle(t, tt, "点击禁用多选")
		if tt.HasText("广州") || len(tags.Peek()) != 2 || fired != 0 {
			t.Errorf("多选整控件禁用时点击应无效：open=%v tags=%v fired=%d", tt.HasText("广州"), tags.Peek(), fired)
		}
	})
}

// ---- 9. 默认不传 / nil / 空 / Disabled=false：整图逐像素一致 ----

func TestUIUXSelectItemDisabledDefaultImagesUnchanged(t *testing.T) {
	t.Run("Select", func(t *testing.T) {
		view := func(extra ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					ant.Select(ui.NewSignal("北京"), []string{"北京", "上海", "广州"},
						append([]ant.ControlOption{ant.AllowClear()}, extra...)...)
				})
			}
		}
		plainClosed, plainOpen := selectDisabledShots(t, view(), 360, 300, "北京")
		nilClosed, nilOpen := selectDisabledShots(t, view(ant.SelectDisabledOptions(nil)), 360, 300, "北京")
		emptyClosed, emptyOpen := selectDisabledShots(t, view(ant.SelectDisabledOptions([]string{})), 360, 300, "北京")
		if !bytes.Equal(plainClosed, nilClosed) || !bytes.Equal(plainOpen, nilOpen) {
			t.Error("Select 传 SelectDisabledOptions(nil) 后整图应逐像素不变（关闭/打开）")
		}
		if !bytes.Equal(plainClosed, emptyClosed) || !bytes.Equal(plainOpen, emptyOpen) {
			t.Error("Select 传 SelectDisabledOptions([]string{}) 后整图应逐像素不变（关闭/打开）")
		}
	})
	t.Run("SelectGrouped", func(t *testing.T) {
		view := func(extra ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(320)).Children(func() {
					ant.SelectGrouped(ui.NewSignal("北京"), []ant.SelectGroup{
						{Label: "华东", Options: []string{"上海", "杭州"}},
						{Label: "华北", Options: []string{"北京", "天津"}},
					}, append([]ant.ControlOption{ant.AllowClear()}, extra...)...)
				})
			}
		}
		plainClosed, plainOpen := selectDisabledShots(t, view(), 380, 340, "北京")
		nilClosed, nilOpen := selectDisabledShots(t, view(ant.SelectDisabledOptions(nil)), 380, 340, "北京")
		if !bytes.Equal(plainClosed, nilClosed) || !bytes.Equal(plainOpen, nilOpen) {
			t.Error("SelectGrouped 传 SelectDisabledOptions(nil) 后整图应逐像素不变")
		}
		// 显式写 Disabled: nil 的 SelectGroup 与不写字段应一致。
		viewNilGroup := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(320)).Children(func() {
				ant.SelectGrouped(ui.NewSignal("北京"), []ant.SelectGroup{
					{Label: "华东", Options: []string{"上海", "杭州"}, Disabled: nil},
					{Label: "华北", Options: []string{"北京", "天津"}, Disabled: nil},
				}, ant.AllowClear())
			})
		}
		gClosed, gOpen := selectDisabledShots(t, viewNilGroup, 380, 340, "北京")
		if !bytes.Equal(plainClosed, gClosed) || !bytes.Equal(plainOpen, gOpen) {
			t.Error("SelectGroup.Disabled=nil 与旧 SelectGroup 字面量应逐像素一致")
		}
	})
	t.Run("SelectOf", func(t *testing.T) {
		type env struct{ name string }
		view := func(disabledExplicit bool, extra ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					items := []ant.SelectItem[env]{
						{Label: "测试", Value: env{"test"}},
						{Label: "生产", Value: env{"prod"}},
						{Label: "预发", Value: env{"staging"}},
					}
					if disabledExplicit {
						for i := range items {
							items[i].Disabled = false
						}
					}
					ant.SelectOf(ui.NewSignal(env{"prod"}), items,
						append([]ant.ControlOption{ant.AllowClear()}, extra...)...)
				})
			}
		}
		plainClosed, plainOpen := selectDisabledShots(t, view(false), 380, 300, "生产")
		explicitClosed, explicitOpen := selectDisabledShots(t, view(true, ant.SelectDisabledOptions(nil)), 380, 300, "生产")
		if !bytes.Equal(plainClosed, explicitClosed) || !bytes.Equal(plainOpen, explicitOpen) {
			t.Error("SelectOf 全 Disabled=false + SelectDisabledOptions(nil) 后整图应逐像素不变")
		}
	})
	t.Run("SelectMulti", func(t *testing.T) {
		view := func(extra ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				tags := ui.NewSignalFunc([]string{"北京"}, slices.Equal)
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					ant.SelectMulti(tags, []string{"北京", "上海", "广州"},
						append([]ant.ControlOption{ant.AllowClear(), ant.SelectMultiMaxCount(2)}, extra...)...)
				})
			}
		}
		plainClosed, plainOpen := selectDisabledShots(t, view(), 400, 300, "多选下拉")
		nilClosed, nilOpen := selectDisabledShots(t, view(ant.SelectDisabledOptions(nil)), 400, 300, "多选下拉")
		if !bytes.Equal(plainClosed, nilClosed) || !bytes.Equal(plainOpen, nilOpen) {
			t.Error("SelectMulti 传 SelectDisabledOptions(nil) 后整图应逐像素不变（上限禁用旧视觉保持）")
		}
	})
	t.Run("SelectSearch", func(t *testing.T) {
		view := func(extra ...ant.ControlOption) func() {
			return func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
					ant.SelectSearch(ui.NewSignal("北京"), []string{"北京", "上海", "广州"},
						append([]ant.ControlOption{ant.AllowClear()}, extra...)...)
				})
			}
		}
		plainClosed, plainOpen := selectDisabledShots(t, view(), 400, 300, ant.CurrentLocale().SelectSearchLabel)
		nilClosed, nilOpen := selectDisabledShots(t, view(ant.SelectDisabledOptions(nil)), 400, 300, ant.CurrentLocale().SelectSearchLabel)
		if !bytes.Equal(plainClosed, nilClosed) || !bytes.Equal(plainOpen, nilOpen) {
			t.Error("SelectSearch 传 SelectDisabledOptions(nil) 后整图应逐像素不变")
		}
	})
}

// ---- 10. 选项作用域 / 组合语义：其它控件不读；重复传 Option 与空列表 ----

func TestUIUXSelectItemDisabledOptionScopeAndComposition(t *testing.T) {
	t.Run("not read by Combobox", func(t *testing.T) {
		q := ui.NewSignal("")
		fired := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(300)).Children(func() {
				ant.Combobox(q, []string{"Alpha", "Beta"},
					ant.AriaLabel("组合框"),
					ant.SelectDisabledOptions([]string{"Beta"}),
					ant.OnChange(func() { fired++ }))
			})
		}, 400, 280)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		if err := tt.Click("组合框"); err != nil {
			// 退回按画布点输入框（与现有 Combobox 测试一致）。
			tt.ClickAt(ui.Point{X: 60, Y: 40})
		}
		selectDisabledSettle(t, tt, "打开 Combobox")
		beta, ok := selectDisabledOption(tt, "Beta")
		if !ok {
			t.Fatalf("Combobox 候选 Beta 未找到（texts=%v）", tt.Texts())
		}
		if beta.Disabled {
			t.Error("SelectDisabledOptions 只应由 Select 系列读取，不应禁用 Combobox 候选")
		}
		tt.ClickAt(selectDisabledOptionCenter(beta))
		selectDisabledSettle(t, tt, "Combobox 选择 Beta")
		if q.Get() != "Beta" || fired != 1 {
			t.Errorf("Combobox 选择 Beta 后 q=%q fired=%d，want Beta/1", q.Get(), fired)
		}
	})

	t.Run("repeated option last non-empty wins and empty is no-op", func(t *testing.T) {
		build := func(opts ...ant.ControlOption) (*ui.Signal[string], func(), *ui.Tester) {
			sel := ui.NewSignal("")
			view := func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(240)).Children(func() {
					ant.Select(sel, []string{"A", "B", "C"}, opts...)
				})
			}
			tt := ui.NewTester(view, 360, 280)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			return sel, view, tt
		}
		// 最后一次非空列表为准：先禁用 A，再传 nil、再禁用 B → 只有 B 禁用。
		_, _, tt1 := build(ant.SelectDisabledOptions([]string{"A"}), ant.SelectDisabledOptions(nil), ant.SelectDisabledOptions([]string{"B"}))
		defer tt1.Close()
		selectDisabledOpen(t, tt1, "请选择")
		if a, _ := selectDisabledOption(tt1, "A"); a.Disabled {
			t.Error("后一次 SelectDisabledOptions([B]) 应覆盖前一次 [A]（最后一次非空为准）")
		}
		if b, _ := selectDisabledOption(tt1, "B"); !b.Disabled {
			t.Error("最后一次非空 SelectDisabledOptions([B]) 应生效")
		}
		// 空 / nil 不改变已有配置：禁用 A 后再传空列表 / nil → A 仍禁用。
		_, _, tt2 := build(ant.SelectDisabledOptions([]string{"A"}), ant.SelectDisabledOptions([]string{}), ant.SelectDisabledOptions(nil))
		defer tt2.Close()
		selectDisabledOpen(t, tt2, "请选择")
		if a, _ := selectDisabledOption(tt2, "A"); !a.Disabled {
			t.Error("SelectDisabledOptions(nil/空) 不应改变已设置的禁用标签")
		}
	})
}

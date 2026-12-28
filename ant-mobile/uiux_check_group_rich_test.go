package antmobile

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxCGRRich 构造单行 Icon + Text + Badge 富标签（空 badge 不画）。
func uiuxCGRRich(text, badge string) ui.Element {
	return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
		Icon(IconStarFill, IconSizeDIP(16))
		ui.Text(text)
		if badge != "" {
			Badge(badge)
		}
	})
}

// uiuxCGRRichWrap 构造可折行的多节点富标签（Icon + 长 Text + Badge）。
func uiuxCGRRichWrap(text, badge string) ui.Element {
	return ui.Row().Style(s.Wrap(true), s.Gap(dip4), s.Align(s.Center)).Children(func() {
		Icon(IconStarFill, IconSizeDIP(16))
		ui.Text(text)
		if badge != "" {
			Badge(badge)
		}
	})
}

// uiuxCGRCheckRichRow 断言富标签文字位于图标/前间距之后、在行与视窗内不被
// 裁剪，Badge 在文字右侧且位于行内；返回文字节点矩形。
func uiuxCGRCheckRichRow(t *testing.T, tt *ui.Tester, row ui.Rect, visible, badge, what string) ui.Rect {
	t.Helper()
	tr := uiuxCRCheckRowRect(t, tt, row, visible, what)
	if tr.X+tr.W > row.X+row.W+0.5 {
		t.Fatalf("%s: 富标签文字应在行内: text=%+v row=%+v", what, tr, row)
	}
	if badge == "" {
		return tr
	}
	br, ok := tt.Find(badge)
	if !ok || br.W <= 0 || br.H <= 0 {
		t.Fatalf("%s: 富标签 Badge %q 不可见: ok=%v rect=%+v", what, badge, ok, br)
	}
	if br.X < tr.X+tr.W-0.5 {
		t.Fatalf("%s: Badge 应在文字右侧: text=%+v badge=%+v", what, tr, br)
	}
	if br.X < row.X-0.5 || br.Y < row.Y-0.5 ||
		br.X+br.W > row.X+row.W+0.5 || br.Y+br.H > row.Y+row.H+0.5 {
		t.Fatalf("%s: Badge 应在行内不被裁剪: badge=%+v row=%+v", what, br, row)
	}
	return tr
}

// uiuxCGRCheckRichIcon 断言富标签内 Icon 可见并继承标签槽的普通文字色。
func uiuxCGRCheckRichIcon(t *testing.T, tt *ui.Tester, tok *MobileToken, row, tr ui.Rect, what string) {
	t.Helper()
	icon := ui.Rect{
		X: row.X + checkboxSize + dip8,
		Y: row.Y,
		W: tr.X - (row.X + checkboxSize + dip8),
		H: row.H,
	}
	if icon.W < 15.5 || !uiuxCRHasColor(tt, icon, tok.Text, 40) {
		t.Fatalf("%s: 富标签图标应可见且继承普通文字色: iconRect=%+v", what, icon)
	}
}

// TestUIUXMobileCheckboxGroupRichLabels：CheckboxGroup 逐项不同富标签
// （Icon+Text+Badge）可见并占据各自标签槽；items 字符串仍是 RoleCheckBox 的
// 可访问名与状态名；文字/Badge 点击逐项切换并各自触发一次 OnChange；选中态
// 不改富标签文字色；Space/Enter 切换、方向键不误触、Tab 按项顺序移动；
// 纵向组行高/间距/顺序与原有组布局一致，富标签不溢出 390 窄宽。
func TestUIUXMobileCheckboxGroupRichLabels(t *testing.T) {
	tok := Light()
	items := []string{"会员权益", "积分兑换", "专属客服"}
	visible := []string{"会员专享", "积分活动", "专属顾问"}
	badges := []string{"3", "5", "7"}
	type seenArg struct {
		idx   int
		label string
	}
	var seen []seenArg
	selected := ui.NewSet(0)
	var changes []int
	tt := uiuxCRNewTester(t, 220, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
			CheckboxGroup(selected, items,
				CheckboxGroupVertical(true),
				CheckboxGroupAriaLabel("权益多选组"),
				CheckboxGroupLabelContent(func(idx int, label string) ui.Element {
					seen = append(seen, seenArg{idx, label})
					return uiuxCGRRich(visible[idx], badges[idx])
				}),
				CheckboxGroupOnChange(func(i int) { changes = append(changes, i) }),
			)
		})
	})
	if len(seen) != len(items) {
		t.Fatalf("逐项 builder 应对每个 item 各调用一次: calls=%d %+v", len(seen), seen)
	}
	for i := range items {
		if seen[i] != (seenArg{i, items[i]}) {
			t.Fatalf("第 %d 次 builder 参数应为 (%d,%q): got=%+v", i, i, items[i], seen[i])
		}
	}
	if g, ok := tt.AccessByRole(ui.RoleGroup, "权益多选组"); !ok || g.Name != "权益多选组" {
		t.Fatalf("CheckboxGroup 应保留 CheckboxGroupAriaLabel 的 RoleGroup 名: ok=%v info=%+v AccessAll=%+v", ok, g, tt.AccessAll())
	}
	var prevBottom float32 = -1
	for i, label := range items {
		row, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("AccessNamed(%q) 应找到 RoleCheckBox（items 字符串仍是可访问名）: AccessAll=%+v", label, tt.AccessAll())
		}
		if row.Role != ui.RoleCheckBox || row.Name != label {
			t.Fatalf("组项 %q 角色/名异常: %+v", label, row)
		}
		if row.Checked != (i == 0) || row.Disabled || !row.Focusable {
			t.Fatalf("组项 %q 初始状态异常: %+v", label, row)
		}
		if row.Bounds.X < 11.5 || row.Bounds.X+row.Bounds.W > 390.5 || row.Bounds.W > 366.5 {
			t.Fatalf("组项 %q 应位于 390 宽视窗内: bounds=%+v", label, row.Bounds)
		}
		if math.Abs(float64(row.Bounds.H-25)) > 0.6 {
			t.Fatalf("单行富标签组项 %q 行高应保持 25: H=%.2f", label, row.Bounds.H)
		}
		if i > 0 {
			gap := row.Bounds.Y - prevBottom
			if math.Abs(float64(gap-8)) > 0.6 {
				t.Fatalf("纵向 CheckboxGroup 行间距应约 8: 第 %d 行 gap=%.2f", i, gap)
			}
		}
		prevBottom = row.Bounds.Y + row.Bounds.H
		tr := uiuxCGRCheckRichRow(t, tt, row.Bounds, visible[i], badges[i], "CheckboxGroup 富标签 "+label)
		uiuxCGRCheckRichIcon(t, tt, tok, row.Bounds, tr, "CheckboxGroup 富标签 "+label)
		if !uiuxCRHasColor(tt, row.Bounds, tok.Highlight, 10) {
			t.Fatalf("CheckboxGroup 富标签 %q 应可见主题 Highlight 色 Badge", label)
		}
		if !uiuxCRHasColor(tt, tr, tok.Text, 40) || uiuxCRHasColor(tt, tr, tok.Primary, 20) {
			t.Fatalf("CheckboxGroup 非选中富标签文字应继承普通文字色 %v: rect=%+v", tok.Text, tr)
		}
		if _, ok := tt.AccessNamed(visible[i]); ok {
			t.Fatalf("富标签可见文字 %q 不应替代 items 字符串作为可访问名", visible[i])
		}
	}

	// 点富标签文字：仅该项切换、OnChange 恰好一次并带正确索引；多选保留他项。
	if err := tt.Click(visible[1]); err != nil {
		t.Fatalf("点击 CheckboxGroup 富标签文字失败: %v", err)
	}
	tt.Frame()
	if !selected.Has(1) || !selected.Has(0) || !slices.Equal(changes, []int{1}) {
		t.Fatalf("点富标签文字应切换索引 1 并触发一次 OnChange: set=%v changes=%v", selected.Keys(), changes)
	}
	row1, _ := tt.AccessNamed(items[1])
	if !row1.Checked {
		t.Fatalf("点击后索引 1 应为 Checked: %+v", row1)
	}
	tr1 := uiuxCGRCheckRichRow(t, tt, row1.Bounds, visible[1], badges[1], "选中后的 CheckboxGroup 富标签")
	if !uiuxCRHasColor(tt, tr1, tok.Text, 40) || uiuxCRHasColor(tt, tr1, tok.Primary, 20) {
		t.Fatalf("CheckboxGroup 选中项不应把富标签文字变为主色: rect=%+v", tr1)
	}

	// 点第二项的 Badge 也应切换整项。
	if err := tt.Click(badges[2]); err != nil {
		t.Fatalf("点击 CheckboxGroup 富标签 Badge 失败: %v", err)
	}
	tt.Frame()
	if !selected.Has(2) || !slices.Equal(changes, []int{1, 2}) {
		t.Fatalf("点 Badge 应切换索引 2 并再触发一次 OnChange: set=%v changes=%v", selected.Keys(), changes)
	}

	// 点已选第一项的文字取消勾选。
	if err := tt.Click(visible[0]); err != nil {
		t.Fatalf("点击已选 CheckboxGroup 富标签文字失败: %v", err)
	}
	tt.Frame()
	if selected.Has(0) || !slices.Equal(changes, []int{1, 2, 0}) {
		t.Fatalf("点已选富标签应取消索引 0: set=%v changes=%v", selected.Keys(), changes)
	}
	if row0, _ := tt.AccessNamed(items[0]); row0.Checked {
		t.Fatalf("取消后索引 0 应 Checked=false: %+v", row0)
	}

	// 键盘：Space/Enter 切换当前聚焦项并各触发一次 OnChange；焦点保持。
	if err := tt.Focus(items[0]); err != nil {
		t.Fatalf("聚焦 CheckboxGroup 富标签项失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !selected.Has(0) || !slices.Equal(changes, []int{1, 2, 0, 0}) || !tt.Focused(items[0]) {
		t.Fatalf("Space 应切换索引 0 并保持焦点: set=%v changes=%v focused=%v", selected.Keys(), changes, tt.Focused(items[0]))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if selected.Has(0) || !slices.Equal(changes, []int{1, 2, 0, 0, 0}) {
		t.Fatalf("Enter 应取消索引 0 并触发一次 OnChange: set=%v changes=%v", selected.Keys(), changes)
	}

	// 既有 CheckboxGroup 无方向键导航：方向键不得误触切换/回调。
	beforeChanges := append([]int(nil), changes...)
	beforeSize := len(selected.Keys())
	beforeHas := []bool{selected.Has(0), selected.Has(1), selected.Has(2)}
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		tt.Key(0, k)
		tt.Frame()
	}
	if !slices.Equal(changes, beforeChanges) || len(selected.Keys()) != beforeSize ||
		selected.Has(0) != beforeHas[0] || selected.Has(1) != beforeHas[1] || selected.Has(2) != beforeHas[2] {
		t.Fatalf("方向键不应误触 CheckboxGroup: set=%v changes=%v", selected.Keys(), changes)
	}

	// Tab 按项顺序移动焦点（不因富标签变化）。
	if err := tt.Focus(items[0]); err != nil {
		t.Fatalf("再次聚焦 CheckboxGroup 首项失败: %v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(items[1]) || tt.Focused(items[0]) {
		t.Fatalf("Tab 应移到第二项: focused=%v/%v/%v", tt.Focused(items[0]), tt.Focused(items[1]), tt.Focused(items[2]))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(items[2]) || tt.Focused(items[1]) {
		t.Fatalf("再次 Tab 应移到第三项: focused=%v/%v/%v", tt.Focused(items[0]), tt.Focused(items[1]), tt.Focused(items[2]))
	}
	if len(seen) != len(items) {
		t.Fatalf("交互后逐项 builder 不应被重复调用: calls=%d %+v", len(seen), seen)
	}
}

// TestUIUXMobileRadioGroupRichLabels：RadioGroup 逐项不同富标签（Icon+Text+
// Badge）可见；items 字符串仍是 RoleRadio 可访问名；RoleRadioGroup 保留；
// 点击文字/Badge 选中且 OnChange 一次；已选项点击仅触发 OnClick；Space/
// 方向键/Tab 行为与旧组一致；纵向行高/间距正常且不溢出 390 窄宽。
func TestUIUXMobileRadioGroupRichLabels(t *testing.T) {
	tok := Light()
	items := []string{"标准配送", "闪电配送", "预约自提"}
	visible := []string{"标准送达", "闪电送达", "预约取件"}
	badges := []string{"1", "2", "3"}
	type seenArg struct {
		idx   int
		label string
	}
	var seen []seenArg
	sel := ui.NewSignal(0)
	changes, clicks := 0, 0
	tt := uiuxCRNewTester(t, 220, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
			RadioGroup(sel, items,
				RadioGroupLabelContent(func(idx int, label string) ui.Element {
					seen = append(seen, seenArg{idx, label})
					return uiuxCGRRich(visible[idx], badges[idx])
				}),
				RadioOnChange(func() { changes++ }),
				RadioOnClick(func() { clicks++ }),
			)
		})
	})
	if len(seen) != len(items) {
		t.Fatalf("逐项 builder 应对每个 item 各调用一次: calls=%d %+v", len(seen), seen)
	}
	for i := range items {
		if seen[i] != (seenArg{i, items[i]}) {
			t.Fatalf("第 %d 次 builder 参数应为 (%d,%q): got=%+v", i, i, items[i], seen[i])
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
		t.Fatalf("RadioGroup 应保留 RoleRadioGroup: AccessAll=%+v", tt.AccessAll())
	}
	var prevBottom float32 = -1
	for i, label := range items {
		row, ok := tt.AccessNamed(label)
		if !ok {
			t.Fatalf("AccessNamed(%q) 应找到 RoleRadio（items 字符串仍是可访问名）: AccessAll=%+v", label, tt.AccessAll())
		}
		if row.Role != ui.RoleRadio || row.Name != label {
			t.Fatalf("组项 %q 角色/名异常: %+v", label, row)
		}
		if row.Checked != (i == 0) || row.Disabled || !row.Focusable {
			t.Fatalf("组项 %q 初始状态异常: %+v", label, row)
		}
		if row.Bounds.X < 11.5 || row.Bounds.X+row.Bounds.W > 390.5 || row.Bounds.W > 366.5 {
			t.Fatalf("组项 %q 应位于 390 宽视窗内: bounds=%+v", label, row.Bounds)
		}
		if math.Abs(float64(row.Bounds.H-25)) > 0.6 {
			t.Fatalf("单行富标签组项 %q 行高应保持 25: H=%.2f", label, row.Bounds.H)
		}
		if i > 0 {
			gap := row.Bounds.Y - prevBottom
			if math.Abs(float64(gap-8)) > 0.6 {
				t.Fatalf("纵向 RadioGroup 行间距应约 8: 第 %d 行 gap=%.2f", i, gap)
			}
		}
		prevBottom = row.Bounds.Y + row.Bounds.H
		tr := uiuxCGRCheckRichRow(t, tt, row.Bounds, visible[i], badges[i], "RadioGroup 富标签 "+label)
		uiuxCGRCheckRichIcon(t, tt, tok, row.Bounds, tr, "RadioGroup 富标签 "+label)
		if !uiuxCRHasColor(tt, row.Bounds, tok.Highlight, 10) {
			t.Fatalf("RadioGroup 富标签 %q 应可见主题 Highlight 色 Badge", label)
		}
		if !uiuxCRHasColor(tt, tr, tok.Text, 40) || uiuxCRHasColor(tt, tr, tok.Primary, 20) {
			t.Fatalf("RadioGroup 富标签文字应继承普通文字色 %v（选中不改主色）: rect=%+v", tok.Text, tr)
		}
		if _, ok := tt.AccessNamed(visible[i]); ok {
			t.Fatalf("富标签可见文字 %q 不应替代 items 字符串作为可访问名", visible[i])
		}
	}

	// 点未选第二项富标签文字：选中并各回调一次。
	if err := tt.Click(visible[1]); err != nil {
		t.Fatalf("点击 RadioGroup 富标签文字失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 1 || changes != 1 || clicks != 1 {
		t.Fatalf("点富标签文字应选中索引 1: sel=%d changes=%d clicks=%d", sel.Get(), changes, clicks)
	}
	row0, _ := tt.AccessNamed(items[0])
	row1, _ := tt.AccessNamed(items[1])
	if row0.Checked || !row1.Checked {
		t.Fatalf("点击后选中状态应互斥更新: 甲=%+v 乙=%+v", row0, row1)
	}
	tr1 := uiuxCGRCheckRichRow(t, tt, row1.Bounds, visible[1], badges[1], "选中后的 RadioGroup 富标签")
	if !uiuxCRHasColor(tt, tr1, tok.Text, 40) || uiuxCRHasColor(tt, tr1, tok.Primary, 20) {
		t.Fatalf("选中 RadioGroup 富标签文字仍应为普通文字色: rect=%+v", tr1)
	}

	// 点第三项 Badge 也选中整项。
	if err := tt.Click(badges[2]); err != nil {
		t.Fatalf("点击 RadioGroup 富标签 Badge 失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 2 || changes != 2 || clicks != 2 {
		t.Fatalf("点 Badge 应选中索引 2: sel=%d changes=%d clicks=%d", sel.Get(), changes, clicks)
	}

	// 已选项点击：OnClick 仍触发，OnChange 不重复。
	if err := tt.Click(visible[2]); err != nil {
		t.Fatalf("点击已选 RadioGroup 富标签文字失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 2 || changes != 2 || clicks != 3 {
		t.Fatalf("点已选富标签: sel=%d changes=%d clicks=%d, want 2/2/3", sel.Get(), changes, clicks)
	}

	// 键盘：Space 选中未选项；已选项 Enter 仅触发 OnClick，不重复 OnChange。
	if err := tt.Focus(items[0]); err != nil {
		t.Fatalf("聚焦 RadioGroup 富标签项失败: %v", err)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if sel.Get() != 0 || changes != 3 || clicks != 4 || !tt.Focused(items[0]) {
		t.Fatalf("Space 应选中索引 0 并保持焦点: sel=%d changes=%d clicks=%d focused=%v", sel.Get(), changes, clicks, tt.Focused(items[0]))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sel.Get() != 0 || changes != 3 || clicks != 5 {
		t.Fatalf("已选项 Enter 应只触发 OnClick: sel=%d changes=%d clicks=%d, want 0/3/5", sel.Get(), changes, clicks)
	}

	// 既有 RadioGroup 无方向键导航：方向键不得改变选中或回调。
	beforeSel, beforeChanges, beforeClicks := sel.Get(), changes, clicks
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown} {
		tt.Key(0, k)
		tt.Frame()
	}
	if sel.Get() != beforeSel || changes != beforeChanges || clicks != beforeClicks {
		t.Fatalf("方向键不应误触 RadioGroup: sel=%d changes=%d clicks=%d", sel.Get(), changes, clicks)
	}

	// Tab 按项顺序移动焦点。
	if err := tt.Focus(items[0]); err != nil {
		t.Fatalf("再次聚焦 RadioGroup 首项失败: %v", err)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(items[1]) || tt.Focused(items[0]) {
		t.Fatalf("Tab 应移到第二项: focused=%v/%v/%v", tt.Focused(items[0]), tt.Focused(items[1]), tt.Focused(items[2]))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(items[2]) || tt.Focused(items[1]) {
		t.Fatalf("再次 Tab 应移到第三项: focused=%v/%v/%v", tt.Focused(items[0]), tt.Focused(items[1]), tt.Focused(items[2]))
	}
	if len(seen) != len(items) {
		t.Fatalf("交互后逐项 builder 不应被重复调用: calls=%d %+v", len(seen), seen)
	}
}

// TestUIUXMobileCheckboxGroupRichDisabled：逐项禁用与 disabledAll 的富标签组
// 沿用 40% 淡化、Disabled/不可聚焦、点击/键盘拦截；选中状态、启用项交互与
// OnChange 次数不变；Tab 跳过禁用项。
func TestUIUXMobileCheckboxGroupRichDisabled(t *testing.T) {
	items := []string{"启用选项一", "禁用选项二", "启用选项三"}
	visible := []string{"启用说明一", "禁用说明二", "启用说明三"}
	badges := []string{"1", "2", "3"}
	build := func(t *testing.T, opts ...CheckboxGroupOption) (*ui.Tester, *ui.Set[int], *[]int) {
		t.Helper()
		sel := ui.NewSet(0)
		changes := new([]int)
		all := append([]CheckboxGroupOption{
			CheckboxGroupVertical(true),
			CheckboxGroupLabelContent(func(idx int, label string) ui.Element {
				return uiuxCGRRich(visible[idx], badges[idx])
			}),
			CheckboxGroupOnChange(func(i int) { *changes = append(*changes, i) }),
		}, opts...)
		tt := uiuxCRNewTester(t, 200, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				CheckboxGroup(sel, items, all...)
			})
		})
		return tt, sel, changes
	}

	t.Run("PerItemDisabled", func(t *testing.T) {
		plain, _, _ := build(t)
		mixed, sel, changes := build(t, CheckboxGroupDisabled([]bool{false, true, false}))
		dis, ok := mixed.AccessNamed(items[1])
		if !ok || dis.Role != ui.RoleCheckBox || !dis.Disabled || dis.Focusable || dis.Checked {
			t.Fatalf("逐项禁用富标签项应保留 RoleCheckBox/Checked 且 Disabled/不可聚焦: ok=%v info=%+v", ok, dis)
		}
		en0, ok := mixed.AccessNamed(items[0])
		if !ok || en0.Disabled || !en0.Focusable || !en0.Checked {
			t.Fatalf("启用项 0 状态异常: ok=%v info=%+v", ok, en0)
		}
		en2, ok := mixed.AccessNamed(items[2])
		if !ok || en2.Disabled || !en2.Focusable || en2.Checked {
			t.Fatalf("启用项 2 状态异常: ok=%v info=%+v", ok, en2)
		}
		plainText, ok1 := plain.Find(visible[1])
		mixedText, ok2 := mixed.Find(visible[1])
		if !ok1 || !ok2 {
			t.Fatalf("找不到禁用项说明文字: plain=%v mixed=%v", ok1, ok2)
		}
		if pLo, mLo := uiuxCRLumaMin(plain, plainText), uiuxCRLumaMin(mixed, mixedText); mLo <= pLo+40 {
			t.Fatalf("禁用项富标签文字应明显淡化（40%%）: enabledLo=%d disabledLo=%d", pLo, mLo)
		}
		plainBadge, ok1 := plain.Find(badges[1])
		mixedBadge, ok2 := mixed.Find(badges[1])
		if !ok1 || !ok2 {
			t.Fatalf("找不到禁用项 Badge: plain=%v mixed=%v", ok1, ok2)
		}
		if pLo, mLo := uiuxCRLumaMin(plain, plainBadge), uiuxCRLumaMin(mixed, mixedBadge); mLo <= pLo+15 {
			t.Fatalf("禁用项富标签 Badge 也应随槽 40%% 淡化: enabledLo=%d disabledLo=%d", pLo, mLo)
		}

		// 点击禁用项文字、Badge 与整行都不切换/回调。
		if err := mixed.Click(visible[1]); err != nil {
			t.Fatalf("点击禁用项富标签文字失败: %v", err)
		}
		mixed.Frame()
		if err := mixed.Click(badges[1]); err != nil {
			t.Fatalf("点击禁用项 Badge 失败: %v", err)
		}
		mixed.Frame()
		mixed.ClickAt(dis.Bounds.Center())
		mixed.Frame()
		if sel.Has(1) || !sel.Has(0) || len(*changes) != 0 {
			t.Fatalf("禁用富标签项应拦截所有点击: set=%v changes=%v", sel.Keys(), *changes)
		}
		if info, _ := mixed.AccessNamed(items[1]); info.Checked {
			t.Fatalf("禁用项点击后不应 Checked: %+v", info)
		}

		// 启用项仍正常点击切换；富标签不影响逐项 OnChange 索引。
		if err := mixed.Click(visible[2]); err != nil {
			t.Fatalf("点击启用项 2 富标签失败: %v", err)
		}
		mixed.Frame()
		if !sel.Has(2) || !sel.Has(0) || !slices.Equal(*changes, []int{2}) {
			t.Fatalf("启用项 2 富标签应可切换: set=%v changes=%v", sel.Keys(), *changes)
		}
		if err := mixed.Click(visible[0]); err != nil {
			t.Fatalf("点击启用项 0 富标签失败: %v", err)
		}
		mixed.Frame()
		if sel.Has(0) || !slices.Equal(*changes, []int{2, 0}) {
			t.Fatalf("启用项 0 富标签应可取消: set=%v changes=%v", sel.Keys(), *changes)
		}

		// Tab 跳过禁用项：从启用项 0 直接到启用项 2。
		if err := mixed.Focus(items[0]); err != nil {
			t.Fatalf("聚焦启用项 0 失败: %v", err)
		}
		mixed.Key(0, ui.KeyTab)
		mixed.Frame()
		if !mixed.Focused(items[2]) || mixed.Focused(items[1]) {
			t.Fatalf("Tab 应跳过禁用项到启用项 2: focused=%v/%v/%v", mixed.Focused(items[0]), mixed.Focused(items[1]), mixed.Focused(items[2]))
		}
		mixed.Key(0, ui.KeySpace)
		mixed.Frame()
		if sel.Has(2) || !slices.Equal(*changes, []int{2, 0, 2}) {
			t.Fatalf("Space 应切换启用项 2: set=%v changes=%v", sel.Keys(), *changes)
		}
		_ = mixed.Focus(items[1])
		mixed.Frame()
		if mixed.Focused(items[1]) {
			t.Fatal("禁用富标签项不应获得焦点")
		}
	})

	t.Run("DisabledAll", func(t *testing.T) {
		plain, _, _ := build(t)
		all, sel, changes := build(t, CheckboxGroupDisabled([]bool{false, false, false}), CheckboxGroupDisabledAll(true))
		for i, label := range items {
			info, ok := all.AccessNamed(label)
			if !ok || info.Role != ui.RoleCheckBox || !info.Disabled || info.Focusable || info.Checked != (i == 0) {
				t.Fatalf("disabledAll 富标签项 %q 状态异常: ok=%v info=%+v", label, ok, info)
			}
		}
		for i := range items {
			plainText, ok1 := plain.Find(visible[i])
			allText, ok2 := all.Find(visible[i])
			if !ok1 || !ok2 {
				t.Fatalf("找不到 disabledAll 项 %d 说明文字: plain=%v all=%v", i, ok1, ok2)
			}
			if pLo, mLo := uiuxCRLumaMin(plain, plainText), uiuxCRLumaMin(all, allText); mLo <= pLo+40 {
				t.Fatalf("disabledAll 富标签文字 %d 应明显淡化: enabledLo=%d disabledLo=%d", i, pLo, mLo)
			}
		}
		plainBadge, ok1 := plain.Find(badges[0])
		allBadge, ok2 := all.Find(badges[0])
		if !ok1 || !ok2 {
			t.Fatalf("找不到 disabledAll Badge: plain=%v all=%v", ok1, ok2)
		}
		if pLo, mLo := uiuxCRLumaMin(plain, plainBadge), uiuxCRLumaMin(all, allBadge); mLo <= pLo+15 {
			t.Fatalf("disabledAll 富标签 Badge 也应随槽 40%% 淡化: enabledLo=%d disabledLo=%d", pLo, mLo)
		}

		for _, text := range visible {
			if err := all.Click(text); err != nil {
				t.Fatalf("点击 disabledAll 富标签文字 %q 失败: %v", text, err)
			}
			all.Frame()
		}
		for _, badge := range badges {
			if err := all.Click(badge); err != nil {
				t.Fatalf("点击 disabledAll Badge %q 失败: %v", badge, err)
			}
			all.Frame()
		}
		for _, label := range items {
			info, _ := all.AccessNamed(label)
			all.ClickAt(info.Bounds.Center())
			all.Frame()
		}
		if !sel.Has(0) || sel.Has(1) || sel.Has(2) || len(*changes) != 0 {
			t.Fatalf("disabledAll 富标签全部点击应被拦截: set=%v changes=%v", sel.Keys(), *changes)
		}
		for _, label := range items {
			_ = all.Focus(label)
			all.Frame()
			if all.Focused(label) {
				t.Fatalf("disabledAll 富标签项 %q 不应获得焦点", label)
			}
		}
		for n := 0; n < 4; n++ {
			all.Key(0, ui.KeyTab)
			all.Frame()
			for _, label := range items {
				if all.Focused(label) {
					t.Fatalf("Tab 第 %d 次落入 disabledAll 富标签项 %q", n+1, label)
				}
			}
		}
	})
}

// TestUIUXMobileRadioGroupRichDisabled：RadioDisabled(true) 下的富标签组保留
// 40% 淡化、Disabled/不可聚焦与选中状态；点击文字/Badge/整行、聚焦与 Tab
// 全部被拦截，OnChange/OnClick 不触发；与启用基线对比确认真实淡化。
func TestUIUXMobileRadioGroupRichDisabled(t *testing.T) {
	items := []string{"可选一", "可选二", "可选三"}
	visible := []string{"单选说明一", "单选说明二", "单选说明三"}
	badges := []string{"1", "2", "3"}
	build := func(t *testing.T, opts ...RadioOption) (*ui.Tester, *ui.Signal[int], *int, *int) {
		t.Helper()
		sel := ui.NewSignal(0)
		changes, clicks := new(int), new(int)
		all := append([]RadioOption{
			RadioGroupLabelContent(func(idx int, label string) ui.Element {
				return uiuxCGRRich(visible[idx], badges[idx])
			}),
			RadioOnChange(func() { *changes++ }),
			RadioOnClick(func() { *clicks++ }),
		}, opts...)
		tt := uiuxCRNewTester(t, 200, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				RadioGroup(sel, items, all...)
			})
		})
		return tt, sel, changes, clicks
	}
	plain, _, _, _ := build(t)
	dis, sel, changes, clicks := build(t, RadioDisabled(true))
	for i, label := range items {
		info, ok := dis.AccessNamed(label)
		if !ok || info.Role != ui.RoleRadio || !info.Disabled || info.Focusable || info.Checked != (i == 0) {
			t.Fatalf("禁用 RadioGroup 富标签项 %q 状态异常: ok=%v info=%+v", label, ok, info)
		}
	}
	plainText, ok1 := plain.Find(visible[0])
	disText, ok2 := dis.Find(visible[0])
	if !ok1 || !ok2 {
		t.Fatalf("找不到 RadioGroup 禁用项说明文字: plain=%v dis=%v", ok1, ok2)
	}
	if pLo, dLo := uiuxCRLumaMin(plain, plainText), uiuxCRLumaMin(dis, disText); dLo <= pLo+40 {
		t.Fatalf("RadioDisabled 富标签文字应明显淡化（40%%）: enabledLo=%d disabledLo=%d", pLo, dLo)
	}
	plainBadge, ok1 := plain.Find(badges[0])
	disBadge, ok2 := dis.Find(badges[0])
	if !ok1 || !ok2 {
		t.Fatalf("找不到 RadioGroup 禁用项 Badge: plain=%v dis=%v", ok1, ok2)
	}
	if pLo, dLo := uiuxCRLumaMin(plain, plainBadge), uiuxCRLumaMin(dis, disBadge); dLo <= pLo+15 {
		t.Fatalf("RadioDisabled 富标签 Badge 也应随槽 40%% 淡化: enabledLo=%d disabledLo=%d", pLo, dLo)
	}

	if err := dis.Click(visible[1]); err != nil {
		t.Fatalf("点击禁用 RadioGroup 富标签文字失败: %v", err)
	}
	dis.Frame()
	if err := dis.Click(badges[2]); err != nil {
		t.Fatalf("点击禁用 RadioGroup Badge 失败: %v", err)
	}
	dis.Frame()
	row2, _ := dis.AccessNamed(items[2])
	dis.ClickAt(row2.Bounds.Center())
	dis.Frame()
	if sel.Get() != 0 || *changes != 0 || *clicks != 0 {
		t.Fatalf("禁用 RadioGroup 富标签点击应全部拦截: sel=%d changes=%d clicks=%d", sel.Get(), *changes, *clicks)
	}
	for i, label := range items {
		_ = dis.Focus(label)
		dis.Frame()
		if dis.Focused(label) {
			t.Fatalf("禁用 RadioGroup 富标签项 %q 不应获得焦点", label)
		}
		if info, _ := dis.AccessNamed(label); info.Checked != (i == 0) {
			t.Fatalf("禁用后项 %q Checked 状态不应改变: %+v", label, info)
		}
	}
	for n := 0; n < 4; n++ {
		dis.Key(0, ui.KeyTab)
		dis.Frame()
		for _, label := range items {
			if dis.Focused(label) {
				t.Fatalf("Tab 第 %d 次落入禁用 RadioGroup 富标签项 %q", n+1, label)
			}
		}
	}
}

// TestUIUXMobileGroupRichFallbackPixel：未传 Option、显式 nil、builder 返回零值
// Element 的 CheckboxGroup / RadioGroup 都回退旧 ui.Text(items[i]) 路径，与
// 旧路径整图逐像素一致、每项几何（Bounds）一致，items 字符串仍显示并可访问；
// 横向/纵向两种组形态都覆盖。RadioGroup 的 nil 组选项不覆盖既有共享
// RadioLabelContent；非 nil 逐项 builder 优先于共享闭包（返回零值时回退旧文本）。
func TestUIUXMobileGroupRichFallbackPixel(t *testing.T) {
	items := []string{"组项甲", "组项乙", "组项丙"}

	t.Run("CheckboxGroup", func(t *testing.T) {
		for _, vertical := range []bool{false, true} {
			name := "Horizontal"
			if vertical {
				name = "Vertical"
			}
			newTT := func(opts ...CheckboxGroupOption) *ui.Tester {
				sel := ui.NewSet(0)
				all := []CheckboxGroupOption{
					CheckboxGroupVertical(vertical),
					CheckboxGroupAriaLabel("回退复选组"),
				}
				all = append(all, opts...)
				return uiuxCRNewTester(t, 180, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
						CheckboxGroup(sel, items, all...)
					})
				})
			}
			base := newTT()
			nilOpt := newTT(CheckboxGroupLabelContent(nil))
			zeroCalls := 0
			zero := newTT(CheckboxGroupLabelContent(func(int, string) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
			if zeroCalls != len(items) {
				t.Fatalf("%s: 零值 builder 每项应各调用一次: calls=%d", name, zeroCalls)
			}
			uiuxCRSameImage(t, nilOpt, base, name+" CheckboxGroupLabelContent(nil) 应与未传整图一致")
			uiuxCRSameImage(t, zero, base, name+" 零值 builder 应与旧文本路径逐像素一致")
			for _, tt := range []*ui.Tester{base, nilOpt, zero} {
				if g, ok := tt.AccessByRole(ui.RoleGroup, "回退复选组"); !ok || g.Name != "回退复选组" {
					t.Fatalf("%s: 回退路径应保留 RoleGroup 名: ok=%v info=%+v", name, ok, g)
				}
				for i, label := range items {
					info, ok := tt.AccessNamed(label)
					if !ok || info.Role != ui.RoleCheckBox || info.Name != label || info.Checked != (i == 0) || !info.Focusable {
						t.Fatalf("%s: 回退路径 RoleCheckBox %q 异常: ok=%v info=%+v", name, label, ok, info)
					}
					if !tt.HasText(label) {
						t.Fatalf("%s: 回退路径应显示旧文本 %q: texts=%v", name, label, tt.Texts())
					}
				}
			}
			for _, label := range items {
				bi, _ := base.AccessNamed(label)
				ni, _ := nilOpt.AccessNamed(label)
				zi, _ := zero.AccessNamed(label)
				if bi.Bounds != ni.Bounds || bi.Bounds != zi.Bounds {
					t.Fatalf("%s: 回退路径 %q 几何应一致: base=%+v nil=%+v zero=%+v", name, label, bi.Bounds, ni.Bounds, zi.Bounds)
				}
				if br, ok := base.Find(label); !ok {
					t.Fatalf("%s: 找不到旧文本 %q", name, label)
				} else if nr, _ := nilOpt.Find(label); nr != br {
					t.Fatalf("%s: nil 回退旧文本 %q 几何应一致: base=%+v nil=%+v", name, label, br, nr)
				} else if zr, _ := zero.Find(label); zr != br {
					t.Fatalf("%s: 零值回退旧文本 %q 几何应一致: base=%+v zero=%+v", name, label, br, zr)
				}
			}
		}
	})

	t.Run("RadioGroup", func(t *testing.T) {
		for _, horizontal := range []bool{false, true} {
			name := "Vertical"
			if horizontal {
				name = "Horizontal"
			}
			newTT := func(opts ...RadioOption) *ui.Tester {
				sel := ui.NewSignal(0)
				all := append([]RadioOption{}, opts...)
				return uiuxCRNewTester(t, 160, func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
						if horizontal {
							RadioGroupHorizontal(sel, items, all...)
						} else {
							RadioGroup(sel, items, all...)
						}
					})
				})
			}
			base := newTT()
			nilOpt := newTT(RadioGroupLabelContent(nil))
			zeroCalls := 0
			zero := newTT(RadioGroupLabelContent(func(int, string) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
			if zeroCalls != len(items) {
				t.Fatalf("%s: 零值 builder 每项应各调用一次: calls=%d", name, zeroCalls)
			}
			uiuxCRSameImage(t, nilOpt, base, name+" RadioGroupLabelContent(nil) 应与未传整图一致")
			uiuxCRSameImage(t, zero, base, name+" 零值 builder 应与旧文本路径逐像素一致")
			for _, tt := range []*ui.Tester{base, nilOpt, zero} {
				if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
					t.Fatalf("%s: 回退路径应保留 RoleRadioGroup", name)
				}
				for i, label := range items {
					info, ok := tt.AccessNamed(label)
					if !ok || info.Role != ui.RoleRadio || info.Name != label || info.Checked != (i == 0) || !info.Focusable {
						t.Fatalf("%s: 回退路径 RoleRadio %q 异常: ok=%v info=%+v", name, label, ok, info)
					}
					if !tt.HasText(label) {
						t.Fatalf("%s: 回退路径应显示旧文本 %q: texts=%v", name, label, tt.Texts())
					}
				}
			}
			for _, label := range items {
				bi, _ := base.AccessNamed(label)
				ni, _ := nilOpt.AccessNamed(label)
				zi, _ := zero.AccessNamed(label)
				if bi.Bounds != ni.Bounds || bi.Bounds != zi.Bounds {
					t.Fatalf("%s: 回退路径 %q 几何应一致: base=%+v nil=%+v zero=%+v", name, label, bi.Bounds, ni.Bounds, zi.Bounds)
				}
			}

			// nil 组选项不应覆盖既有共享 RadioLabelContent；非 nil 逐项 builder
			// 优先于共享闭包，且其零值返回回退旧文本。
			shared := uiuxCRRichLabel("共享富标签", "8")
			sharedTT := newTT(RadioLabelContent(shared))
			sharedNilGroup := newTT(RadioLabelContent(shared), RadioGroupLabelContent(nil))
			uiuxCRSameImage(t, sharedNilGroup, sharedTT, name+" RadioGroupLabelContent(nil) 应保留共享 RadioLabelContent")
			sharedZeroGroup := newTT(RadioLabelContent(shared), RadioGroupLabelContent(func(int, string) ui.Element {
				return ui.Element{}
			}))
			uiuxCRSameImage(t, sharedZeroGroup, base, name+" 非 nil 逐项 builder 返回零值应回退旧文本而非共享闭包")
			groupOnly := newTT(RadioGroupLabelContent(func(idx int, label string) ui.Element {
				return uiuxCRRichLabel("逐项富标签", "9")()
			}))
			both := newTT(
				RadioLabelContent(shared),
				RadioGroupLabelContent(func(idx int, label string) ui.Element {
					return uiuxCRRichLabel("逐项富标签", "9")()
				}),
			)
			uiuxCRSameImage(t, both, groupOnly, name+" 非 nil RadioGroupLabelContent 应覆盖共享 RadioLabelContent")
		}
	})

	t.Run("SingleRadioIgnoresGroupOption", func(t *testing.T) {
		newTT := func(opts ...RadioOption) *ui.Tester {
			sel := ui.NewSignal(0)
			return uiuxCRNewTester(t, 120, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
					Radio(sel, 0, "单选项", opts...)
				})
			})
		}
		base := newTT()
		ignored := newTT(RadioGroupLabelContent(func(idx int, label string) ui.Element {
			return uiuxCGRRich("组选项富标签", "4")
		}))
		uiuxCRSameImage(t, ignored, base, "RadioGroupLabelContent 传给单个 Radio 应被忽略（请用 RadioLabelContent）")
		if ignored.HasText("组选项富标签") || !ignored.HasText("单选项") {
			t.Fatalf("单个 Radio 应仍显示旧文本且不渲染组富标签: texts=%v", ignored.Texts())
		}
		if info, ok := ignored.AccessNamed("单选项"); !ok || info.Role != ui.RoleRadio || !info.Checked {
			t.Fatalf("单个 Radio 状态应不受组选项影响: ok=%v info=%+v", ok, info)
		}
	})
}

// TestUIUXMobileGroupRichAccessibilityAndNested：组内富标签中嵌套 Button 仍
// 仅响应自身、不冒泡切换组项/不触发组 OnChange/OnClick；组根 RoleGroup /
// RoleRadioGroup 与各项 items 可访问名保持不变。MyGo 当前按 ARIA 将
// RoleCheckBox / RoleRadio 子树视为 presentational，嵌套 Button 不会单独
// 进入读屏树——断言这一既有边界；禁用组（disabledAll / RadioDisabled）下
// 嵌套 Button 也随行禁用拦截。
func TestUIUXMobileGroupRichAccessibilityAndNested(t *testing.T) {
	t.Run("CheckboxGroup", func(t *testing.T) {
		items := []string{"会员权益", "积分兑换"}
		visible := []string{"会员专享", "积分活动"}
		btnClicks, changes := 0, 0
		selected := ui.NewSet(0)
		tt := uiuxCRNewTester(t, 180, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				CheckboxGroup(selected, items,
					CheckboxGroupAriaLabel("权益多选组"),
					CheckboxGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 1 {
							return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
								ui.Text(visible[idx])
								Button("详情", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
							})
						}
						return uiuxCGRRich(visible[idx], "")
					}),
					CheckboxGroupOnChange(func(int) { changes++ }),
				)
			})
		})
		if _, ok := tt.AccessByRole(ui.RoleGroup, "权益多选组"); !ok {
			t.Fatalf("CheckboxGroup 应保留带名 RoleGroup: AccessAll=%+v", tt.AccessAll())
		}
		for i, label := range items {
			info, ok := tt.AccessNamed(label)
			if !ok || info.Role != ui.RoleCheckBox || info.Name != label || info.Checked != (i == 0) {
				t.Fatalf("含嵌套 Button 的组项 %q 应保留 items 可访问名/角色/状态: ok=%v info=%+v", label, ok, info)
			}
		}
		if _, ok := tt.AccessNamed(visible[0]); ok {
			t.Fatalf("富标签可见文字 %q 不应替代 items 可访问名", visible[0])
		}
		if br, ok := tt.Find("详情"); !ok || br.W <= 0 || br.H <= 0 {
			t.Fatalf("富标签内嵌套 Button 文字应可见: ok=%v rect=%+v", ok, br)
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "详情"); ok {
			t.Fatalf("读屏边界变化：RoleCheckBox 子树内嵌套 Button 现在暴露为 RoleButton (%+v)，需复核 godoc/测试", info)
		}

		if err := tt.Click("详情"); err != nil {
			t.Fatalf("点击 CheckboxGroup 富标签内 Button 失败: %v", err)
		}
		tt.Frame()
		if btnClicks != 1 || selected.Has(1) || changes != 0 {
			t.Fatalf("点组内嵌套 Button 只应触发 Button 自身: btn=%d set=%v changes=%d", btnClicks, selected.Keys(), changes)
		}
		if err := tt.Click(visible[1]); err != nil {
			t.Fatalf("点击含 Button 组项的富标签文字失败: %v", err)
		}
		tt.Frame()
		if !selected.Has(1) || changes != 1 || btnClicks != 1 {
			t.Fatalf("点外层富标签文字应切换组项: set=%v changes=%d btn=%d", selected.Keys(), changes, btnClicks)
		}
		if info, _ := tt.AccessNamed(items[1]); !info.Checked {
			t.Fatalf("切换后组项应 Checked: %+v", info)
		}
	})

	t.Run("RadioGroup", func(t *testing.T) {
		items := []string{"标准配送", "闪电配送"}
		visible := []string{"标准送达", "闪电送达"}
		btnClicks, changes, clicks := 0, 0, 0
		sel := ui.NewSignal(0)
		tt := uiuxCRNewTester(t, 180, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				RadioGroup(sel, items,
					RadioGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 1 {
							return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
								ui.Text(visible[idx])
								Button("配置", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
							})
						}
						return uiuxCGRRich(visible[idx], "")
					}),
					RadioOnChange(func() { changes++ }),
					RadioOnClick(func() { clicks++ }),
				)
			})
		})
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
			t.Fatalf("RadioGroup 应保留 RoleRadioGroup: AccessAll=%+v", tt.AccessAll())
		}
		for i, label := range items {
			info, ok := tt.AccessNamed(label)
			if !ok || info.Role != ui.RoleRadio || info.Name != label || info.Checked != (i == 0) {
				t.Fatalf("含嵌套 Button 的组项 %q 应保留 items 可访问名/角色/状态: ok=%v info=%+v", label, ok, info)
			}
		}
		if _, ok := tt.AccessNamed(visible[0]); ok {
			t.Fatalf("富标签可见文字 %q 不应替代 items 可访问名", visible[0])
		}
		if br, ok := tt.Find("配置"); !ok || br.W <= 0 || br.H <= 0 {
			t.Fatalf("RadioGroup 富标签内嵌套 Button 文字应可见: ok=%v rect=%+v", ok, br)
		}
		if info, ok := tt.AccessByRole(ui.RoleButton, "配置"); ok {
			t.Fatalf("读屏边界变化：RoleRadio 子树内嵌套 Button 现在暴露为 RoleButton (%+v)，需复核 godoc/测试", info)
		}

		if err := tt.Click("配置"); err != nil {
			t.Fatalf("点击 RadioGroup 富标签内 Button 失败: %v", err)
		}
		tt.Frame()
		if btnClicks != 1 || sel.Get() != 0 || changes != 0 || clicks != 0 {
			t.Fatalf("点组内嵌套 Button 只应触发 Button 自身: btn=%d sel=%d changes=%d clicks=%d", btnClicks, sel.Get(), changes, clicks)
		}
		if err := tt.Click(visible[1]); err != nil {
			t.Fatalf("点击含 Button 组项的富标签文字失败: %v", err)
		}
		tt.Frame()
		if sel.Get() != 1 || changes != 1 || clicks != 1 || btnClicks != 1 {
			t.Fatalf("点外层富标签文字应选中组项: sel=%d changes=%d clicks=%d btn=%d", sel.Get(), changes, clicks, btnClicks)
		}
	})

	t.Run("DisabledGroupBlocksNestedButtons", func(t *testing.T) {
		checkSel := ui.NewSet[int]()
		radioSel := ui.NewSignal(0)
		btnCheck, btnRadio, changes, clicks := 0, 0, 0, 0
		tt := uiuxCRNewTester(t, 220, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				CheckboxGroup(checkSel, []string{"禁用复选组"}, CheckboxGroupDisabledAll(true),
					CheckboxGroupLabelContent(func(int, string) ui.Element {
						return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
							ui.Text("禁用复选说明")
							Button("禁用详情", ButtonSize(SizeSmall), ButtonOnClick(func() { btnCheck++ }))
						})
					}))
				RadioGroup(radioSel, []string{"禁用单选组"}, RadioDisabled(true),
					RadioGroupLabelContent(func(int, string) ui.Element {
						return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
							ui.Text("禁用单选说明")
							Button("禁用配置", ButtonSize(SizeSmall), ButtonOnClick(func() { btnRadio++ }))
						})
					}),
					RadioOnChange(func() { changes++ }),
					RadioOnClick(func() { clicks++ }),
				)
			})
		})
		if info, ok := tt.AccessNamed("禁用复选组"); !ok || info.Role != ui.RoleCheckBox || !info.Disabled || info.Focusable {
			t.Fatalf("disabledAll 嵌套组项状态异常: ok=%v info=%+v", ok, info)
		}
		if info, ok := tt.AccessNamed("禁用单选组"); !ok || info.Role != ui.RoleRadio || !info.Disabled || info.Focusable {
			t.Fatalf("RadioDisabled 嵌套组项状态异常: ok=%v info=%+v", ok, info)
		}
		for _, text := range []string{"禁用详情", "禁用配置"} {
			if br, ok := tt.Find(text); !ok || br.W <= 0 || br.H <= 0 {
				t.Fatalf("禁用富标签内嵌套 Button %q 文字应仍可见: ok=%v rect=%+v", text, ok, br)
			}
		}
		if err := tt.Click("禁用详情"); err != nil {
			t.Fatalf("点击禁用组内 Button 失败: %v", err)
		}
		tt.Frame()
		if err := tt.Click("禁用配置"); err != nil {
			t.Fatalf("点击禁用组内 Button 失败: %v", err)
		}
		tt.Frame()
		if btnCheck != 0 || btnRadio != 0 || len(checkSel.Keys()) != 0 || radioSel.Get() != 0 || changes != 0 || clicks != 0 {
			t.Fatalf("禁用组的嵌套 Button 应随行拦截: btnCheck=%d btnRadio=%d set=%v sel=%d changes=%d clicks=%d",
				btnCheck, btnRadio, checkSel.Keys(), radioSel.Get(), changes, clicks)
		}
	})
}

// TestUIUXMobileGroupRichWrap：390 窄宽下长富标签在 CheckboxGroup（横/纵）、
// RadioGroup（纵）与 RadioGroupHorizontal 中自然折行、不溢出/不裁切，后续短
// 项与页脚顺排不重叠；纵横组行间距/行高合理，item 几何与原有组布局一致。
// RadioBlock(true) 与逐项富标签组合仍撑满父宽并可整行点击。
func TestUIUXMobileGroupRichWrap(t *testing.T) {
	long := "这是一段很长很长的富标签说明文字，用来验证在窄屏宽度下能够自然换行、行高增长而不是被裁切或撑破容器，继续写下去确保至少有几十个汉字总长度超过可用宽度很多很多很多很多很多很多很多很多很多很多很多很多。"

	checkNoOverflow := func(t *testing.T, name string, rows []ui.AccessInfo, footer ui.Rect) {
		t.Helper()
		var bottom float32
		for i, row := range rows {
			if row.Bounds.W <= 0 || row.Bounds.H <= 0 {
				t.Fatalf("%s: 行 %d 应有可见 bounds: %+v", name, i, row.Bounds)
			}
			if row.Bounds.X < 11.5 || row.Bounds.X+row.Bounds.W > 378.5 || row.Bounds.W > 366.5 {
				t.Fatalf("%s: 行 %d 应限制在 390 视窗的 366 内容宽内: bounds=%+v", name, i, row.Bounds)
			}
			if row.Bounds.Y+bottom > 0 && i > 0 {
				// 每行都应在上一行结束之后，或被上一行完全避开（横排并列）。
				prev := rows[i-1].Bounds
				overlapX := row.Bounds.X < prev.X+prev.W-0.5 && prev.X < row.Bounds.X+row.Bounds.W-0.5
				overlapY := row.Bounds.Y < prev.Y+prev.H-0.5 && prev.Y < row.Bounds.Y+row.Bounds.H-0.5
				if overlapX && overlapY {
					t.Fatalf("%s: 行 %d 与上一行重叠: prev=%+v cur=%+v", name, i, prev, row.Bounds)
				}
			}
			if row.Bounds.Y+row.Bounds.H > footer.Y+0.5 {
				t.Fatalf("%s: 行 %d 应在页脚之前: row=%+v footer=%+v", name, i, row.Bounds, footer)
			}
			if row.Bounds.Y+row.Bounds.H > bottom {
				bottom = row.Bounds.Y + row.Bounds.H
			}
		}
	}

	checkLongBadge := func(t *testing.T, tt *ui.Tester, row ui.Rect, badge, what string) ui.Rect {
		t.Helper()
		tr := uiuxCRCheckRowRect(t, tt, row, long, what)
		if tr.X+tr.W > row.X+row.W+0.5 {
			t.Fatalf("%s: 长富标签文字应在行内: text=%+v row=%+v", what, tr, row)
		}
		if tr.W > 337 || tr.H < 51 {
			t.Fatalf("%s: 长富标签应折为多行且不被裁切: text=%+v row=%+v", what, tr, row)
		}
		if !tt.HasText(long) {
			t.Fatalf("%s: 长富标签文字未完整渲染", what)
		}
		// 折行后 Badge 允许换到文字下方（而不是必须在同一行右侧），但必须
		// 仍在标签槽与行 bounds 内、位于文字之后且不被裁切。
		br, ok := tt.Find(badge)
		if !ok || br.W <= 0 || br.H <= 0 {
			t.Fatalf("%s: 折行后 Badge %q 不可见: ok=%v rect=%+v", what, badge, ok, br)
		}
		if br.X < row.X-0.5 || br.Y < row.Y-0.5 ||
			br.X+br.W > row.X+row.W+0.5 || br.Y+br.H > row.Y+row.H+0.5 {
			t.Fatalf("%s: 折行后 Badge 应在行内不被裁剪: badge=%+v row=%+v", what, br, row)
		}
		if br.X < row.X+checkboxSize+dip8-0.5 {
			t.Fatalf("%s: 折行后 Badge 应在标签槽内（图标与前间距之后）: badge=%+v row=%+v", what, br, row)
		}
		if br.X < tr.X+tr.W-0.5 && br.Y < tr.Y+tr.H-0.5 {
			t.Fatalf("%s: 折行后 Badge 应位于长文字之后（右侧或下一行）: text=%+v badge=%+v", what, tr, br)
		}
		return tr
	}

	t.Run("CheckboxGroupHorizontal", func(t *testing.T) {
		items := []string{"长复选说明", "短复选说明"}
		shortVisible := "短复选"
		sel := ui.NewSet[int]()
		tt := uiuxCRNewTester(t, 1000, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				CheckboxGroup(sel, items,
					CheckboxGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 0 {
							return uiuxCGRRichWrap(long, "9")
						}
						return uiuxCGRRich(shortVisible, "8")
					}))
				ui.Text("页脚标记")
			})
		})
		rowLong, ok := tt.AccessByRole(ui.RoleCheckBox, items[0])
		if !ok {
			t.Fatalf("找不到长复选行: AccessAll=%+v", tt.AccessAll())
		}
		rowShort, ok := tt.AccessByRole(ui.RoleCheckBox, items[1])
		if !ok {
			t.Fatalf("找不到短复选行: AccessAll=%+v", tt.AccessAll())
		}
		if rowLong.Bounds.H < 51 {
			t.Fatalf("横向组内长复选行应随折行增高: bounds=%+v", rowLong.Bounds)
		}
		checkLongBadge(t, tt, rowLong.Bounds, "9", "CheckboxGroupHorizontal 长文本")
		uiuxCGRCheckRichRow(t, tt, rowShort.Bounds, shortVisible, "8", "CheckboxGroupHorizontal 短文本")
		footer, ok := tt.Find("页脚标记")
		if !ok {
			t.Fatal("找不到页脚标记")
		}
		checkNoOverflow(t, "CheckboxGroupHorizontal", []ui.AccessInfo{rowLong, rowShort}, footer)
		if rowShort.Bounds.Y < rowLong.Bounds.Y+rowLong.Bounds.H-0.5 {
			t.Fatalf("横向组长行占满后短行应换到下一行: long=%+v short=%+v", rowLong.Bounds, rowShort.Bounds)
		}
		if err := tt.Click(shortVisible); err != nil {
			t.Fatalf("点击横向组长行之后的短富标签失败: %v", err)
		}
		tt.Frame()
		if !sel.Has(1) {
			t.Fatal("点击横向组长行之后的短富标签应切换")
		}
	})

	t.Run("CheckboxGroupVertical", func(t *testing.T) {
		items := []string{"长复选说明", "短复选说明"}
		shortVisible := "短复选"
		tt := uiuxCRNewTester(t, 1000, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				CheckboxGroup(ui.NewSet[int](), items,
					CheckboxGroupVertical(true),
					CheckboxGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 0 {
							return uiuxCGRRichWrap(long, "9")
						}
						return uiuxCGRRich(shortVisible, "8")
					}))
				ui.Text("页脚标记")
			})
		})
		rowLong, ok := tt.AccessByRole(ui.RoleCheckBox, items[0])
		if !ok {
			t.Fatalf("找不到长复选行: AccessAll=%+v", tt.AccessAll())
		}
		rowShort, ok := tt.AccessByRole(ui.RoleCheckBox, items[1])
		if !ok {
			t.Fatalf("找不到短复选行: AccessAll=%+v", tt.AccessAll())
		}
		if rowLong.Bounds.H < 51 || math.Abs(float64(rowShort.Bounds.H-25)) > 0.6 {
			t.Fatalf("纵向组长行应增高、短行保持 25: long=%+v short=%+v", rowLong.Bounds, rowShort.Bounds)
		}
		if gap := rowShort.Bounds.Y - (rowLong.Bounds.Y + rowLong.Bounds.H); math.Abs(float64(gap-8)) > 0.6 {
			t.Fatalf("纵向组行间距应约 8: gap=%.2f long=%+v short=%+v", gap, rowLong.Bounds, rowShort.Bounds)
		}
		checkLongBadge(t, tt, rowLong.Bounds, "9", "CheckboxGroupVertical 长文本")
		uiuxCGRCheckRichRow(t, tt, rowShort.Bounds, shortVisible, "8", "CheckboxGroupVertical 短文本")
		footer, ok := tt.Find("页脚标记")
		if !ok {
			t.Fatal("找不到页脚标记")
		}
		checkNoOverflow(t, "CheckboxGroupVertical", []ui.AccessInfo{rowLong, rowShort}, footer)
		if rowShort.Bounds.Y+rowShort.Bounds.H > footer.Y+0.5 {
			t.Fatalf("短行应在页脚之前: short=%+v footer=%+v", rowShort.Bounds, footer)
		}
	})

	t.Run("RadioGroupVertical", func(t *testing.T) {
		items := []string{"长单选说明", "短单选说明"}
		shortVisible := "短单选"
		sel := ui.NewSignal(0)
		tt := uiuxCRNewTester(t, 1000, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				RadioGroup(sel, items,
					RadioGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 0 {
							return uiuxCGRRichWrap(long, "9")
						}
						return uiuxCGRRich(shortVisible, "8")
					}))
				ui.Text("页脚标记")
			})
		})
		rowLong, ok := tt.AccessByRole(ui.RoleRadio, items[0])
		if !ok {
			t.Fatalf("找不到长单选行: AccessAll=%+v", tt.AccessAll())
		}
		rowShort, ok := tt.AccessByRole(ui.RoleRadio, items[1])
		if !ok {
			t.Fatalf("找不到短单选行: AccessAll=%+v", tt.AccessAll())
		}
		if rowLong.Bounds.H < 51 || math.Abs(float64(rowShort.Bounds.H-25)) > 0.6 {
			t.Fatalf("纵向单选组长行应增高、短行保持 25: long=%+v short=%+v", rowLong.Bounds, rowShort.Bounds)
		}
		if gap := rowShort.Bounds.Y - (rowLong.Bounds.Y + rowLong.Bounds.H); math.Abs(float64(gap-8)) > 0.6 {
			t.Fatalf("纵向单选组行间距应约 8: gap=%.2f", gap)
		}
		checkLongBadge(t, tt, rowLong.Bounds, "9", "RadioGroupVertical 长文本")
		uiuxCGRCheckRichRow(t, tt, rowShort.Bounds, shortVisible, "8", "RadioGroupVertical 短文本")
		footer, ok := tt.Find("页脚标记")
		if !ok {
			t.Fatal("找不到页脚标记")
		}
		checkNoOverflow(t, "RadioGroupVertical", []ui.AccessInfo{rowLong, rowShort}, footer)
		if err := tt.Click(shortVisible); err != nil {
			t.Fatalf("点击纵向单选组短富标签失败: %v", err)
		}
		tt.Frame()
		if sel.Get() != 1 {
			t.Fatalf("点击纵向单选组短富标签应选中: sel=%d", sel.Get())
		}
	})

	t.Run("RadioGroupHorizontal", func(t *testing.T) {
		items := []string{"长单选说明", "短单选说明"}
		shortVisible := "短单选"
		sel := ui.NewSignal(0)
		tt := uiuxCRNewTester(t, 1000, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12), s.Gap(dip8)).Children(func() {
				RadioGroupHorizontal(sel, items,
					RadioGroupLabelContent(func(idx int, label string) ui.Element {
						if idx == 0 {
							return uiuxCGRRichWrap(long, "9")
						}
						return uiuxCGRRich(shortVisible, "8")
					}))
				ui.Text("页脚标记")
			})
		})
		rowLong, ok := tt.AccessByRole(ui.RoleRadio, items[0])
		if !ok {
			t.Fatalf("找不到横向长单选行: AccessAll=%+v", tt.AccessAll())
		}
		rowShort, ok := tt.AccessByRole(ui.RoleRadio, items[1])
		if !ok {
			t.Fatalf("找不到横向短单选行: AccessAll=%+v", tt.AccessAll())
		}
		if rowLong.Bounds.H < 51 {
			t.Fatalf("横向单选组长富标签应折行增高: bounds=%+v", rowLong.Bounds)
		}
		checkLongBadge(t, tt, rowLong.Bounds, "9", "RadioGroupHorizontal 长文本")
		uiuxCGRCheckRichRow(t, tt, rowShort.Bounds, shortVisible, "8", "RadioGroupHorizontal 短文本")
		footer, ok := tt.Find("页脚标记")
		if !ok {
			t.Fatal("找不到页脚标记")
		}
		checkNoOverflow(t, "RadioGroupHorizontal", []ui.AccessInfo{rowLong, rowShort}, footer)
		if err := tt.Click(shortVisible); err != nil {
			t.Fatalf("点击横向单选组短富标签失败: %v", err)
		}
		tt.Frame()
		if sel.Get() != 1 {
			t.Fatalf("点击横向单选组短富标签应选中: sel=%d", sel.Get())
		}
	})

	t.Run("RadioBlockWithRichLabel", func(t *testing.T) {
		items := []string{"块级单选甲", "块级单选乙"}
		visible := []string{"块级说明甲", "块级说明乙"}
		badges := []string{"4", "5"}
		sel := ui.NewSignal(0)
		tt := uiuxCRNewTester(t, 160, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(dip12)).Children(func() {
				RadioGroup(sel, items, RadioBlock(true),
					RadioGroupLabelContent(func(idx int, label string) ui.Element {
						return uiuxCGRRich(visible[idx], badges[idx])
					}))
			})
		})
		for i, label := range items {
			row, ok := tt.AccessByRole(ui.RoleRadio, label)
			if !ok {
				t.Fatalf("找不到块级富标签单选行 %q", label)
			}
			if math.Abs(float64(row.Bounds.X-12)) > 0.6 || math.Abs(float64(row.Bounds.W-366)) > 0.6 {
				t.Fatalf("RadioBlock(true) 富标签组项 %q 应撑满内容宽 366: bounds=%+v", label, row.Bounds)
			}
			uiuxCGRCheckRichRow(t, tt, row.Bounds, visible[i], badges[i], "RadioBlock 富标签 "+label)
		}
		if err := tt.Click(visible[1]); err != nil {
			t.Fatalf("点击块级富标签项文字失败: %v", err)
		}
		tt.Frame()
		if sel.Get() != 1 {
			t.Fatalf("点击块级富标签应选中: sel=%d", sel.Get())
		}
	})
}

package ant_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 改前（HEAD 44ab2627）整图 SHA-256：默认 FilterSingle=false 的筛选表（含
// 受控多值）必须逐字节不变；默认 6 组无筛选 hash 由既有
// TestTableFixedZeroRegression 锁定。两场景均为窗 620×360、无边框、行选择
// 初始 {1}、部门列（第 2 列）Filters 研发/产品/测试 + OnFilter。
const (
	tfsOldMultiIdleHash   = "d0790b0547f56ac8af69dd6b746dc4ee0fb882100f3f3d4dd6dd08e86ff4047e"
	tfsOldMultiActiveHash = "96ae8923cb2e9e80c2b813c6db98c7bf7a8b0a11a38f9acdb72aeba93d325bfa"
)

func tfsOldCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 120},
		{Title: "部门", ID: "dept", Width: 120, Sortable: true, Filters: []ant.TableFilterItem{
			{Label: "研发", Value: "研发"},
			{Label: "产品", Value: "产品"},
			{Label: "测试", Value: "测试"},
		}, OnFilter: func(value string, row []string) bool { return row[1] == value }},
		{Title: "状态", Width: 100},
	}
}

func tfsOldRows() [][]string {
	return [][]string{
		{"张三", "研发", "启用"},
		{"李四", "产品", "停用"},
		{"王五", "研发", "启用"},
		{"赵六", "测试", "停用"},
		{"孙七", "产品", "启用"},
		{"周八", "测试", "启用"},
	}
}

func tfsRoleCount(tt *ui.Tester, role ui.AccessRole) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			n++
		}
	}
	return n
}

func tfsCheckedRadioCount(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleRadio && a.Checked {
			n++
		}
	}
	return n
}

// tfsOpenByFocus 经漏斗焦点 + Enter 打开面板（用于键盘/焦点断言）。
func tfsOpenByFocus(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Focus(label); err != nil {
		t.Fatalf("漏斗 %q 应可聚焦: %v", label, err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
}

// tfsClosePopup 按 Esc 关闭筛选浮层并稳定一帧。
func tfsClosePopup(tt *ui.Tester) {
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
}

// tfsClickReset 点击面板重置（只清草稿）；面板应保持打开。
func tfClickReset(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(tfResetLabel()); err != nil {
		t.Fatalf("点击重置失败: %v", err)
	}
	tt.Frame()
}

// tfsOrder 检查 want 中文本在 tt.Texts() 的首次出现顺序是否递增（忽略其他文本）。
func tfsOrder(tt *ui.Tester, want ...string) bool {
	texts := tt.Texts()
	last := -1
	for _, w := range want {
		at := slices.Index(texts, w)
		if at < 0 || at <= last {
			return false
		}
		last = at
	}
	return true
}

// tfsPanelIs 断言指定角色的筛选项 checked 状态；未列出的选项必须未选。
func tfsRadioStates(t *testing.T, tt *ui.Tester, want map[string]bool) {
	t.Helper()
	for _, it := range []string{"研发", "产品", "测试"} {
		checked := false
		if v, ok := want[it]; ok {
			checked = v
		}
		a := tfMustAccess(t, tt, ui.RoleRadio, it)
		if a.Checked != checked {
			t.Errorf("面板项 %q Checked=%v，want %v", it, a.Checked, checked)
		}
	}
}

// TestTableFilterSingleOldMultiRegression：默认 FilterSingle=false 时旧多选
// 面板/行为/整图完全不变（idle + 受控多值 active 两场景旧 hash），面板仍
// RoleCheckBox + toggle 可多选并按其 Filters 声明顺序回调多值。
func TestTableFilterSingleOldMultiRegression(t *testing.T) {
	// idle：无已应用筛选。
	tt := tfNewTester(func() {
		ant.Table(tfsOldCols(), tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
	}, 620, 360)
	defer tt.Close()
	if got := tfxHash(tt); got != tfsOldMultiIdleHash {
		t.Errorf("旧多选筛选 idle 整图 hash 变了:\n got=%s\nwant=%s", got, tfsOldMultiIdleHash)
	}

	// active：受控 FilteredValues 返回多值 ["产品","研发"]，旧路径按多值 OR、
	// 不裁剪不排序（触发漏斗激活、行区为产品/研发）。
	cols := tfsOldCols()
	cols[1].FilteredValues = func() []string { return []string{"产品", "研发"} }
	tt2 := tfNewTester(func() {
		ant.Table(cols, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
	}, 620, 360)
	defer tt2.Close()
	if got := tfxHash(tt2); got != tfsOldMultiActiveHash {
		t.Errorf("旧多选筛选 active 整图 hash 变了:\n got=%s\nwant=%s", got, tfsOldMultiActiveHash)
	}
	if !tt2.HasExactText("张三") || !tt2.HasExactText("李四") || !tt2.HasExactText("王五") || !tt2.HasExactText("孙七") || tt2.HasExactText("赵六") || tt2.HasExactText("周八") {
		t.Errorf("旧多值受控筛选应保留多值 OR（研发/产品命中）: %v", tt2.Texts())
	}

	// 旧多选面板行为：RoleCheckBox、toggle 多值、回调为 Filters 顺序多值。
	var events []string
	cols3 := tfsOldCols()
	cols3[1].FilteredValues = nil
	cols3[1].OnFilter = nil // 默认：单元格精确比较（部门为第 2 列）
	cols3[1].OnFilterChange = func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }
	tt3 := tfNewTester(func() { ant.Table(cols3, tfsOldRows()) }, 560, 340)
	defer tt3.Close()
	tfOpenFilter(t, tt3, tfFilterLabel("部门"))
	if tfsRoleCount(tt3, ui.RoleRadio) != 0 || tfsRoleCount(tt3, ui.RoleRadioGroup) != 0 {
		t.Errorf("默认多选面板不应出现 RoleRadio/RadioGroup")
	}
	cb := tfMustAccess(t, tt3, ui.RoleCheckBox, "研发")
	if cb.Checked || !cb.Focusable {
		t.Errorf("默认多选首项应为可聚焦未选中 RoleCheckBox: %+v", cb)
	}
	// 先点产品再点研发：多选累加且提交按 Filters 声明顺序（研发,产品）。
	tfClick(t, tt3, "产品")
	tt3.Frame()
	tfClick(t, tt3, "研发")
	tt3.Frame()
	if !tfMustAccess(t, tt3, ui.RoleCheckBox, "产品").Checked || !tfMustAccess(t, tt3, ui.RoleCheckBox, "研发").Checked {
		t.Errorf("默认多选点击应为累加（研发+产品）")
	}
	tfClickConfirm(t, tt3)
	if !slices.Equal(events, []string{"dept|研发,产品"}) {
		t.Errorf("默认多选回调=%v，want [dept|研发,产品]", events)
	}
	tfHasRow(t, tt3, []string{"张三", "王五", "李四", "孙七"}, true)
	tfHasRow(t, tt3, []string{"赵六", "周八"}, false)
}

// TestTableFilterSinglePanelRolesAndClicks：FilterSingle=true 面板选项为
// RoleRadio + 命名 RoleRadioGroup（名称=筛选漏斗朗读名，本身不可聚焦/不占
// Tab）；点击未选项只选它、点击已选项不反选（Radio 语义）；无 RoleCheckBox。
func TestTableFilterSinglePanelRolesAndClicks(t *testing.T) {
	cols := tfsOldCols()
	cols[1].FilterSingle = true
	tt := tfNewTester(func() { ant.Table(cols, tfsOldRows()) }, 620, 360)
	defer tt.Close()
	label := tfFilterLabel("部门")
	tfOpenFilter(t, tt, label)
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Fatal("单选筛选面板未打开")
	}
	group := tfMustAccess(t, tt, ui.RoleRadioGroup, label)
	if group.Focusable || group.Focused {
		t.Errorf("RoleRadioGroup 容器不应可聚焦/抢 Tab 停靠: %+v", group)
	}
	if group.Bounds.W <= 0 || group.Bounds.H <= 0 {
		t.Errorf("RoleRadioGroup 应有可见几何: %+v", group.Bounds)
	}
	// 面板 Label 仍为通用“筛选”，列表 RadioGroup 名称是带列名的漏斗名。
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Errorf("面板 Label 应保持原筛选举报标题 %q", tfPopupTitle())
	}
	if n := tfsRoleCount(tt, ui.RoleCheckBox); n != 0 {
		t.Errorf("单选面板不应出现 RoleCheckBox: %d", n)
	}
	for _, name := range []string{"研发", "产品", "测试"} {
		a := tfMustAccess(t, tt, ui.RoleRadio, name)
		if a.Checked || !a.Focusable {
			t.Errorf("单选面板项 %q 应为可聚焦未选中 RoleRadio: %+v", name, a)
		}
	}
	if tfFocusedName(tt) != "研发" {
		t.Errorf("打开单选面板后首项应自动获焦: %q", tfFocusedName(tt))
	}
	if !tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
		t.Error("空草稿时重置按钮应禁用")
	}
	if tfMustAccess(t, tt, ui.RoleButton, tfConfirmLabel()).Disabled {
		t.Error("确定按钮应可用")
	}

	// 点击未选“研发” → 只选研发。
	tfClick(t, tt, "研发")
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"研发": true})
	// 点击已选“研发” → 保持不变（不反选）。
	tfClick(t, tt, "研发")
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"研发": true})
	// 点击未选“产品” → 替换为产品（研发取消）。
	tfClick(t, tt, "产品")
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"产品": true})
	// 选“产品”后点“测试” → 替换为测试。
	tfClick(t, tt, "测试")
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"测试": true})
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Error("点击单选项不应关闭面板")
	}
	// 面板内焦点仍在最后点击的选项（Radio 行保持可聚焦）。
	if tfFocusedName(tt) != "测试" {
		t.Errorf("点击单选“测试”后焦点应保持在该项: %q", tfFocusedName(tt))
	}
}

// TestTableFilterSingleKeyboardNavigation：单选面板键盘：Space/Enter 选未选项
// 且已选项保持不变（不反选）；↑↓/Home/End 沿用；Tab 从选项到重置/确定（不另
// 经过 RadioGroup），Enter 在确定上提交关闭并回焦漏斗；重开草稿来自已应用值。
func TestTableFilterSingleKeyboardNavigation(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			FilterSingle:   true,
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "姓名", Width: 120},
	}
	rows := [][]string{{"研发", "甲"}, {"产品", "乙"}, {"测试", "丙"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 340)
	defer tt.Close()
	label := tfFilterLabel("部门")
	tfsOpenByFocus(t, tt, label)
	if f := tfFocusedName(tt); f != "研发" {
		t.Fatalf("Enter 打开后焦点应在首项研发: %q", f)
	}
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
		t.Fatal("单选面板缺少命名 RadioGroup")
	}
	// Space 选中研发；Enter 再按已选不反选。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleRadio, "研发").Checked {
		t.Error("Space 应选中未选的研发")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"研发": true})
	// Down 到产品，Enter 替换为产品；再 Enter 不反选。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "产品" {
		t.Errorf("↓ 后焦点应在产品: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"产品": true})
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"产品": true})
	// Up 到研发（未选）；End 到最后测试；Home 回首项研发。
	tt.Key(0, ui.KeyUp)
	if f := tfFocusedName(tt); f != "研发" {
		t.Errorf("↑ 后焦点应在研发: %q", f)
	}
	tt.Key(0, ui.KeyEnd)
	if f := tfFocusedName(tt); f != "测试" {
		t.Errorf("End 后焦点应在测试: %q", f)
	}
	tt.Key(0, ui.KeyHome)
	if f := tfFocusedName(tt); f != "研发" {
		t.Errorf("Home 后焦点应在研发: %q", f)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	// Tab 顺序：产品 → 测试 → 重置 → 确定（RadioGroup 不额外占 Tab）。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试" {
		t.Fatalf("Tab 后焦点应在测试（不额外经过 RadioGroup）: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("Tab 后焦点应在重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("Tab 后焦点应在确定: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("Enter 激活确定后面板应关闭")
	}
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Errorf("键盘确认回调=%v，want [dept|产品]", events)
	}
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙"}, false)
	if !tt.Focused(label) {
		t.Error("键盘确认关闭后焦点应回漏斗")
	}
	// 漏斗上 Space 重开：草稿来自已应用 [产品]，首项仍自动聚焦（沿用旧面板），
	// 产品为选中；Esc 关闭回焦不变更结果。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Fatal("Space 在漏斗上应重开单选筛选面板")
	}
	tfsRadioStates(t, tt, map[string]bool{"产品": true})
	if f := tfFocusedName(tt); f != "研发" {
		t.Errorf("重开后面板首项应自动获焦: %q", f)
	}
	tfsClosePopup(tt)
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok || !tt.Focused(label) {
		t.Error("Esc 应关闭单选面板并回焦漏斗")
	}
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Errorf("Esc 不应回调: %v", events)
	}
}

// TestTableFilterSingleDraftResetCancel：草稿只在确定时提交；Reset 清空草稿
// 且不直接回调/清已应用；Esc 与外部点击丢弃草稿；清空后再确定才提交 []；
// 回调为空切片非 nil，漏斗激活态/行结果随真值变化；重开不残留草稿。
func TestTableFilterSingleDraftResetCancel(t *testing.T) {
	t.Run("resetAndConfirm", func(t *testing.T) {
		var events []string
		emptyNonNil := false
		cols := tfsOldCols()
		cols[1].FilterSingle = true
		cols[1].FilteredValues = nil
		cols[1].OnFilter = nil
		cols[1].OnFilterChange = func(id string, vals []string) {
			if len(vals) == 0 {
				emptyNonNil = vals != nil
			}
			events = append(events, id+"|"+strings.Join(vals, ","))
		}
		tt := tfNewTester(func() { ant.Table(cols, tfsOldRows()) }, 620, 360)
		defer tt.Close()
		label := tfFilterLabel("部门")

		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|研发"}) {
			t.Fatalf("首次确认回调=%v，want [dept|研发]", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七", "赵六", "周八"}, false)
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got == 0 {
			t.Error("单选筛选应用后漏斗应主色激活")
		}

		// 打开：研发选中；改选产品但 Reset：清空草稿、面板不关、不回调、行不变。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		tfClick(t, tt, "产品")
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tfClickReset(t, tt)
		tfsRadioStates(t, tt, map[string]bool{})
		if !tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
			t.Error("Reset 清空草稿后重置按钮应禁用")
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("Reset 不应关闭面板")
		}
		if !slices.Equal(events, []string{"dept|研发"}) {
			t.Errorf("Reset 不应直接回调: %v", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七", "赵六", "周八"}, false)
		// Reset 后确定：提交空值（非 nil），清已应用并恢复全部行/漏斗非激活。
		tfClickConfirm(t, tt)
		if len(events) != 2 || events[1] != "dept|" || !emptyNonNil {
			t.Errorf("Reset 后确认回调=%v emptyNonNil=%v，want dept| 且空切片非 nil", events, emptyNonNil)
		}
		tfHasRow(t, tt, []string{"张三", "李四", "王五", "赵六", "孙七", "周八"}, true)
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got != 0 {
			t.Errorf("清空单选筛选后漏斗应不再主色激活: blue=%d", got)
		}
		// 清空后再点已选? 无已选；重开草稿全空，确定不再回调。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{})
		tfClickConfirm(t, tt)
		if len(events) != 2 {
			t.Errorf("空草稿无变化确定不应回调: %v", events)
		}
	})

	t.Run("escAndOutsideDiscard", func(t *testing.T) {
		var events []string
		cols := tfsOldCols()
		cols[1].FilterSingle = true
		cols[1].FilteredValues = nil
		cols[1].OnFilter = nil
		cols[1].OnFilterChange = func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		}
		tt := tfNewTester(func() { ant.Table(cols, tfsOldRows()) }, 620, 360)
		defer tt.Close()
		label := tfFilterLabel("部门")
		// 先应用研发。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|研发"}) {
			t.Fatalf("准备：回调=%v", events)
		}
		// Esc 丢弃草稿：选测试后 Esc → 不回调、行仍研发、焦点回漏斗；重开研发选中。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "测试")
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{"测试": true})
		tfsClosePopup(tt)
		if !slices.Equal(events, []string{"dept|研发"}) {
			t.Errorf("Esc 不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"赵六", "周八"}, false)
		if !tt.Focused(label) {
			t.Error("Esc 关闭后焦点应回漏斗")
		}
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})

		// 外部点击丢弃草稿：点空白前草稿为产品；关闭后重开仍研发、非产品。
		tfClick(t, tt, "产品")
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("点击外部后单选面板应关闭")
		}
		if !tt.Focused(label) {
			t.Error("点击外部关闭后焦点应回漏斗")
		}
		if !slices.Equal(events, []string{"dept|研发"}) {
			t.Errorf("外部点击不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七"}, false)
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		// 无变化确定不回调；面板关闭回焦。
		tfClickConfirm(t, tt)
		if len(events) != 1 {
			t.Errorf("无变化确定不应回调: %v", events)
		}
		if !tt.Focused(label) {
			t.Error("确定关闭后焦点应回漏斗")
		}
	})
}

// TestTableFilterSingleCommitAndTwoSingleAND：
// - 单选 0/1 值实际过滤（列内单值精确命中），OnFilterChange 顺序/次数正确；
// - 两列都为单选时列间 AND，清除其中一列恢复另一列结果。
func TestTableFilterSingleCommitAndTwoSingleAND(t *testing.T) {
	t.Run("singleValueCommit", func(t *testing.T) {
		var events [][]string
		cols := tfsOldCols()
		cols[1].FilterSingle = true
		cols[1].FilteredValues = nil
		cols[1].OnFilter = nil
		cols[1].OnFilterChange = func(id string, vals []string) {
			copied := append([]string(nil), vals...)
			if len(vals) > 0 {
				vals[0] = "MUTATED" // 回调副本不得污染已应用值
			}
			events = append(events, copied)
		}
		tt := tfNewTester(func() { ant.Table(cols, tfsOldRows()) }, 620, 360)
		defer tt.Close()
		label := tfFilterLabel("部门")

		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "产品")
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tfClickConfirm(t, tt)
		if len(events) != 1 || !slices.Equal(events[0], []string{"产品"}) {
			t.Fatalf("确认单选产品回调异常: %v", events)
		}
		tfHasRow(t, tt, []string{"李四", "孙七"}, true)
		tfHasRow(t, tt, []string{"张三", "王五", "赵六", "周八"}, false)
		// 重开：产品选中（已应用未被回调改写污染）；点已选产品再确定不回调。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tfClick(t, tt, "产品")
		tt.Frame()
		tfClickConfirm(t, tt)
		if len(events) != 1 {
			t.Errorf("重开点已选项后确定不应回调: %v", events)
		}
		// 改选研发（单选替换）→ 只留研发行，回调一次单值。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		if len(events) != 2 || !slices.Equal(events[1], []string{"研发"}) {
			t.Errorf("改选研发回调异常: %v", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七"}, false)
	})

	t.Run("twoSingleColumnsAND", func(t *testing.T) {
		rows := [][]string{
			{"张三", "研发", "启用"},
			{"王五", "研发", "停用"},
			{"李四", "产品", "启用"},
			{"孙七", "产品", "停用"},
			{"赵六", "测试", "启用"},
		}
		var events []string
		cols := []ant.TableColumn{
			{Title: "姓名", Width: 100},
			{Title: "部门", ID: "dept", Filters: []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
				FilterSingle: true, OnFilter: func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
			{Title: "状态", ID: "st", Filters: []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}},
				FilterSingle: true, OnFilter: func(v string, row []string) bool { return row[2] == v },
				OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 620, 360)
		defer tt.Close()

		// 部门=研发。
		tfOpenFilter(t, tt, tfFilterLabel("部门"))
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七", "赵六"}, false)
		// 状态=启用 → 列间 AND 只剩张三。
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		if g := tfMustAccess(t, tt, ui.RoleRadioGroup, tfFilterLabel("状态")); g.Name == "" {
			t.Error("状态单选 RadioGroup 应有名称")
		}
		tfClick(t, tt, "启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三"}, true)
		tfHasRow(t, tt, []string{"王五", "李四", "孙七", "赵六"}, false)
		if !slices.Equal(events, []string{"dept|研发", "st|启用"}) {
			t.Fatalf("两单选列回调顺序=%v，want [dept|研发 st|启用]", events)
		}
		// 清除状态筛选（Reset + 确定）→ 剩部门=研发的张三/王五。
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		tfsRadioStatesForStatus(t, tt, map[string]bool{"启用": true})
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|研发", "st|启用", "st|"}) {
			t.Errorf("清除状态回调=%v", events)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七", "赵六"}, false)
		// 清除部门 → 全部恢复。
		tfOpenFilter(t, tt, tfFilterLabel("部门"))
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三", "王五", "李四", "孙七", "赵六"}, true)
		if !slices.Equal(events, []string{"dept|研发", "st|启用", "st|", "dept|"}) {
			t.Errorf("清全部回调顺序=%v", events)
		}
	})
}

func tfsRadioStatesForStatus(t *testing.T, tt *ui.Tester, want map[string]bool) {
	t.Helper()
	for _, it := range []string{"启用", "停用"} {
		checked := false
		if v, ok := want[it]; ok {
			checked = v
		}
		if a := tfMustAccess(t, tt, ui.RoleRadio, it); a.Checked != checked {
			t.Errorf("状态项 %q Checked=%v，want %v", it, a.Checked, checked)
		}
	}
}

// TestTableFilterSingleControlledNormalization：受控 FilteredValues 多值统一
// 规范化取 Filters 声明顺序首个（过滤/面板/提交一致）；无声明命中保留输入
// 顺序首个未匹配值（长度仍≤1）；外部信号变化响应式同步行区与已打开面板；
// 受控但无 OnFilterChange 时确定被忽略（旧规则）。重复受控值去重后取首个。
func TestTableFilterSingleControlledNormalization(t *testing.T) {
	rows := [][]string{{"研发", "张三"}, {"产品", "李四"}, {"研发", "王五"}, {"测试", "赵六"}}
	newScene := func(t *testing.T, fv *ui.Signal[[]string], calls *[][]string, empty string) ([]ant.TableColumn, *ui.Tester) {
		t.Helper()
		cols := []ant.TableColumn{{
			Title: "部门", ID: "dept", Width: 120,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			FilterSingle:   true,
			FilteredValues: func() []string { return fv.Get() },
		}, {Title: "姓名", Width: 140}}
		if calls != nil {
			cols[0].OnFilterChange = func(id string, vals []string) {
				cp := append([]string(nil), vals...)
				if len(vals) > 0 {
					vals[0] = "MUTATED"
				}
				*calls = append(*calls, cp)
				fv.Set(cp)
			}
		}
		opts := []ant.TableOption{}
		if empty != "" {
			opts = append(opts, ant.TableEmpty(empty))
		}
		tt := tfNewTester(func() { ant.Table(cols, append([][]string(nil), rows...), opts...) }, 560, 340)
		return cols, tt
	}

	t.Run("multiTakeDeclaredFirst", func(t *testing.T) {
		fv := ui.NewSignalFunc([]string{"产品", "研发", "未知"}, slices.Equal)
		var calls [][]string
		_, tt := newScene(t, fv, &calls, "")
		defer tt.Close()
		label := tfFilterLabel("部门")
		// Filters 声明顺序 研发→产品→测试；输入 ["产品","研发","未知"] → 取首个
		// 声明命中 研发（不是输入顺序首个 产品），过滤只按研发命中。
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "赵六"}, false)
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got == 0 {
			t.Error("受控多值规范化后非空，漏斗应激活")
		}
		if len(calls) != 0 {
			t.Errorf("受控初值不应触发 OnFilterChange: %v", calls)
		}
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		// 不改选直接确定：规范值未变，不回调。
		tfClickConfirm(t, tt)
		if len(calls) != 0 {
			t.Errorf("规范值未变时确定不应回调: %v", calls)
		}
		// 改选产品 → 回调单值 [产品]；应用更新 fv 后只显示产品行。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "产品")
		tt.Frame()
		tfClickConfirm(t, tt)
		if len(calls) != 1 || !slices.Equal(calls[0], []string{"产品"}) || !slices.Equal(fv.Peek(), []string{"产品"}) {
			t.Fatalf("选产品回调/受控更新异常: calls=%v fv=%v", calls, fv.Peek())
		}
		tfHasRow(t, tt, []string{"李四"}, true)
		tfHasRow(t, tt, []string{"张三", "王五", "赵六"}, false)
		// 外部 Set 多值 ["未知", "测试", "研发"]：声明命中顺序研发先于测试 → 研发。
		fv.Set([]string{"未知", "测试", "研发"})
		tt.Frame()
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "赵六"}, false)
		if len(calls) != 1 {
			t.Errorf("外部 Set 不应触发 OnFilterChange: %v", calls)
		}
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		tfsClosePopup(tt)
	})

	t.Run("unmatchedOnlyAndDuplicates", func(t *testing.T) {
		fv := ui.NewSignalFunc([]string{"未知B", "未知A", "未知B"}, slices.Equal)
		var calls [][]string
		_, tt := newScene(t, fv, &calls, "没有数据")
		defer tt.Close()
		label := tfFilterLabel("部门")
		// 全部未命中：沿用末尾保留策略取输入顺序首个未匹配值 "未知B"（长度 1），
		// 过滤精确比较无行命中 → 空态；漏斗仍激活（len>0）。
		if !tt.HasExactText("没有数据") || tt.HasExactText("张三") {
			t.Errorf("无匹配受控值应只显示空态: %v", tt.Texts())
		}
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got == 0 {
			t.Error("未匹配受控值仍非空，漏斗应激活")
		}
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{})
		// 草稿非空（未匹配值）→ 重置可用；未改选确定不应回调（规范值未变）。
		if tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
			t.Error("受控未匹配值仍在草稿中，重置应可用")
		}
		tfClickConfirm(t, tt)
		if len(calls) != 0 {
			t.Errorf("未匹配规范值未变，确定不应回调: %v", calls)
		}
		// 改选研发 → 回调 ["研发"]，更新受控值后恢复研发行。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		if len(calls) != 1 || !slices.Equal(calls[0], []string{"研发"}) {
			t.Fatalf("无匹配后改选研发回调异常: %v", calls)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		// 受控重复值去重取首个：["产品","产品"] → ["产品"]，面板只产品选中。
		fv.Set([]string{"产品", "产品"})
		tt.Frame()
		tfHasRow(t, tt, []string{"李四"}, true)
		tfHasRow(t, tt, []string{"张三", "王五", "赵六"}, false)
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tfsClosePopup(tt)
		// 外部清空：全部恢复、漏斗失活、面板重开无选中。
		fv.Set([]string{})
		tt.Frame()
		tfHasRow(t, tt, []string{"张三", "李四", "王五", "赵六"}, true)
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got != 0 {
			t.Errorf("清空受控值后漏斗应失活: blue=%d", got)
		}
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{})
		tfsClosePopup(tt)
	})

	t.Run("reactiveSyncWithOpenPanel", func(t *testing.T) {
		fv := ui.NewSignalFunc([]string{"研发"}, slices.Equal)
		var calls [][]string
		_, tt := newScene(t, fv, &calls, "")
		defer tt.Close()
		label := tfFilterLabel("部门")
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		// 面板打开期间外部设为多值 ["测试","产品"] → 规范为声明首个 产品；
		// 草稿同步为产品选中，行区同步为产品命中，不回调。
		fv.Set([]string{"测试", "产品"})
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{"产品": true})
		tfHasRow(t, tt, []string{"李四"}, true)
		tfHasRow(t, tt, []string{"张三", "王五", "赵六"}, false)
		if len(calls) != 0 {
			t.Errorf("面板打开期间外部 Set 不应回调: %v", calls)
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("外部 Set 不应关闭面板")
		}
		// 外部设空：草稿清空、全部行恢复、面板保持打开。
		fv.Set([]string{})
		tt.Frame()
		tfsRadioStates(t, tt, map[string]bool{})
		tfHasRow(t, tt, []string{"张三", "李四", "王五", "赵六"}, true)
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("外部清空不应关闭面板")
		}
		tfsClosePopup(tt)
	})

	t.Run("controlledWithoutCallbackIgnored", func(t *testing.T) {
		fv := ui.NewSignalFunc([]string{"研发"}, slices.Equal)
		cols := []ant.TableColumn{{
			Title: "部门", ID: "dept", Width: 120,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			FilterSingle:   true,
			FilteredValues: func() []string { return fv.Get() },
			// OnFilterChange 故意 nil：受控但无回调时确定无法应用（旧规则）。
		}, {Title: "姓名", Width: 140}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 340)
		defer tt.Close()
		label := tfFilterLabel("部门")
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		tfClick(t, tt, "产品")
		tt.Frame()
		tfClickConfirm(t, tt)
		// 受控无回调：应用被忽略；受控值不变、行仍研发。重开应回到研发选中。
		if !slices.Equal(fv.Peek(), []string{"研发"}) {
			t.Errorf("受控无回调时不应改写 FilteredValues: %v", fv.Peek())
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		tfHasRow(t, tt, []string{"李四", "赵六"}, false)
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		tfsClosePopup(tt)
	})
}

// TestTableFilterSingleEmptyFiltersAndDuplicates：
//   - FilterSingle=true 但 Filters 为空：完全忽略（无漏斗、无 RadioGroup、与
//     FilterSingle=false 整图一致），其他筛选列不受影响；
//   - Filters 存在重复 Value：面板两项都随同一值选中，点击任一/已选中不反选，
//     OnFilterChange 只提交去重后的单值。
func TestTableFilterSingleEmptyFiltersAndDuplicates(t *testing.T) {
	t.Run("emptyFiltersIgnored", func(t *testing.T) {
		rows := [][]string{{"甲", "A"}, {"乙", "B"}, {"丙", "A"}}
		colsFalse := []ant.TableColumn{{Title: "名称", Width: 100}, {Title: "部门", Width: 120}, {Title: "标记", Width: 100}}
		colsTrue := []ant.TableColumn{{Title: "名称", Width: 100}, {Title: "部门", Width: 120, FilterSingle: true}, {Title: "标记", Width: 100}}
		base := tfNewTester(func() { ant.Table(colsFalse, rows) }, 560, 320)
		defer base.Close()
		got := tfNewTester(func() { ant.Table(colsTrue, rows) }, 560, 320)
		defer got.Close()
		if tfxHash(base) != tfxHash(got) {
			t.Errorf("FilterSingle=true 且 Filters 为空应被忽略：整图应与 FilterSingle=false 一致")
		}
		if _, ok := got.AccessByRole(ui.RoleButton, tfFilterLabel("部门")); ok {
			t.Error("Filters 为空时不应出现筛选漏斗")
		}
		if tfsRoleCount(got, ui.RoleRadioGroup) != 0 || tfsRoleCount(got, ui.RoleRadio) != 0 {
			t.Error("Filters 为空时不应有 Radio 节点")
		}
		// 另一列有 Filters 时，空 Filters 的 FilterSingle 列仍无漏斗也不产生空面板。
		rows2 := [][]string{{"甲", "A", "启用"}, {"乙", "B", "停用"}, {"丙", "A", "启用"}}
		cols := []ant.TableColumn{
			{Title: "名称", Width: 100},
			{Title: "部门", Width: 120, FilterSingle: true},
			{Title: "状态", Width: 100, FilterSingle: true, Filters: []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}}},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows2) }, 560, 320)
		defer tt.Close()
		if _, ok := tt.AccessByRole(ui.RoleButton, tfFilterLabel("部门")); ok {
			t.Error("空 Filters 列即使 FilterSingle=true 也不应有漏斗")
		}
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, tfFilterLabel("状态")); !ok {
			t.Error("状态列应正常打开 RadioGroup 单选面板")
		}
		tfClick(t, tt, "启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"甲", "丙"}, true)
		tfHasRow(t, tt, []string{"乙"}, false)
	})

	t.Run("duplicateValues", func(t *testing.T) {
		rows := [][]string{{"研发", "甲"}, {"产品", "乙"}}
		var calls [][]string
		cols := []ant.TableColumn{{
			Title: "部门", ID: "dept", Width: 120,
			Filters: []ant.TableFilterItem{
				{Label: "研发A", Value: "研发"},
				{Label: "产品", Value: "产品"},
				{Label: "研发B", Value: "研发"},
			},
			FilterSingle: true,
			OnFilterChange: func(id string, vals []string) {
				calls = append(calls, append([]string(nil), vals...))
			},
		}, {Title: "姓名", Width: 100}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 320)
		defer tt.Close()
		label := tfFilterLabel("部门")
		tfOpenFilter(t, tt, label)
		// R17-03：单选面板按 Value 去重，保留声明顺序首个条目（研发A），
		// 后续同值条目（研发B）与 Label 不再建节点；与多选旧行为不同。
		if n := tfsRoleCount(tt, ui.RoleRadio); n != 2 {
			t.Fatalf("单选面板重复 Value 去重后应恰有 2 个 RoleRadio（研发A/产品）: %d", n)
		}
		if _, ok := tt.AccessByRole(ui.RoleRadio, "研发B"); ok {
			t.Error("后续同值条目（研发B）应被折叠，不应出现 RoleRadio")
		}
		if n := tfsRoleCount(tt, ui.RoleCheckBox); n != 0 {
			t.Errorf("单选面板不应出现 RoleCheckBox: %d", n)
		}
		if n := tfsCheckedRadioCount(tt); n != 0 {
			t.Errorf("初始不应有已选 RoleRadio: %d", n)
		}
		for _, name := range []string{"研发A", "产品"} {
			if a := tfMustAccess(t, tt, ui.RoleRadio, name); a.Checked {
				t.Errorf("初始选项 %q 应未选", name)
			}
		}
		// 点研发A（首条 Label）：只它一个 Checked，同组唯一选中。
		tfClick(t, tt, "研发A")
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("选中研发A后应仅研发A一个 Checked: checked=%d", tfsCheckedRadioCount(tt))
		}
		// 再点已选研发A不反选，仍唯一 checked。
		tfClick(t, tt, "研发A")
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("点击已选研发A不应反选: checked=%d", tfsCheckedRadioCount(tt))
		}
		// 点产品 → 单选替换：研发A 取消、产品唯一 checked。
		tfClick(t, tt, "产品")
		tt.Frame()
		if tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("改选产品应替换研发A且唯一 checked: checked=%d", tfsCheckedRadioCount(tt))
		}
		tfClick(t, tt, "产品")
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked || tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("点击已选产品不应反选: checked=%d", tfsCheckedRadioCount(tt))
		}
		// 再改回研发A → 产品取消、研发A唯一 checked。
		tfClick(t, tt, "研发A")
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("改回研发A应替换产品且唯一 checked: checked=%d", tfsCheckedRadioCount(tt))
		}
		tfClickConfirm(t, tt)
		if len(calls) != 1 || !slices.Equal(calls[0], []string{"研发"}) {
			t.Fatalf("重复值提交应去重为单值 [研发]: %v", calls)
		}
		tfHasRow(t, tt, []string{"甲"}, true)
		tfHasRow(t, tt, []string{"乙"}, false)
		// 重开：仅去重保留的研发A 选中（唯一 checked），无变化确定不回调。
		tfOpenFilter(t, tt, label)
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("重开后应仅研发A选中: checked=%d", tfsCheckedRadioCount(tt))
		}
		tfClickConfirm(t, tt)
		if len(calls) != 1 {
			t.Errorf("无变化确定不应回调: %v", calls)
		}
		// 去重后的行下标/键盘映射：↓ 到产品后 Space 选中并确定 → 回调产品；
		// 重开 ↑ 回研发A 后 Enter 选中并确定 → 回调研发（index 仍指向去重项）。
		tfOpenFilter(t, tt, label)
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if f := tfFocusedName(tt); f != "产品" {
			t.Fatalf("去重面板 ↓ 后焦点应在产品: %q", f)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("去重面板 Space 应仅选中产品: checked=%d", tfsCheckedRadioCount(tt))
		}
		tfClickConfirm(t, tt)
		if len(calls) != 2 || !slices.Equal(calls[1], []string{"产品"}) {
			t.Fatalf("去重面板键盘选产品回调=%v", calls)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲"}, false)
		tfOpenFilter(t, tt, label)
		if !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked || tfsCheckedRadioCount(tt) != 1 {
			t.Error("重开去重面板应仅产品选中")
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if f := tfFocusedName(tt); f != "产品" {
			t.Fatalf("去重面板重开 ↓ 后焦点应在产品: %q", f)
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if f := tfFocusedName(tt); f != "研发A" {
			t.Fatalf("去重面板 ↑ 后焦点应在研发A: %q", f)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked ||
			tfsCheckedRadioCount(tt) != 1 {
			t.Errorf("去重面板 Enter 应仅选中研发A: checked=%d", tfsCheckedRadioCount(tt))
		}
		tfClickConfirm(t, tt)
		if len(calls) != 3 || !slices.Equal(calls[2], []string{"研发"}) {
			t.Fatalf("去重面板键盘改回研发A回调=%v", calls)
		}
		tfHasRow(t, tt, []string{"甲"}, true)
		tfHasRow(t, tt, []string{"乙"}, false)
	})

	t.Run("multiDuplicateValuesUnchanged", func(t *testing.T) {
		rows := [][]string{{"研发", "甲"}, {"产品", "乙"}}
		var calls [][]string
		cols := []ant.TableColumn{{
			Title: "部门", ID: "dept", Width: 120,
			Filters: []ant.TableFilterItem{
				{Label: "研发A", Value: "研发"},
				{Label: "产品", Value: "产品"},
				{Label: "研发B", Value: "研发"},
			},
			// FilterSingle 保持零值 false：默认多选重复条目逐条显示/按值 toggle，
			// 与改前一致（仅单选面板去重）。
			OnFilterChange: func(id string, vals []string) {
				calls = append(calls, append([]string(nil), vals...))
			},
		}, {Title: "姓名", Width: 100}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 320)
		defer tt.Close()
		label := tfFilterLabel("部门")
		tfOpenFilter(t, tt, label)
		if tfsRoleCount(tt, ui.RoleRadio) != 0 || tfsRoleCount(tt, ui.RoleCheckBox) != 3 {
			t.Fatalf("多选面板重复 Value 应保持 3 个 RoleCheckBox、无 RoleRadio: radio=%d cb=%d",
				tfsRoleCount(tt, ui.RoleRadio), tfsRoleCount(tt, ui.RoleCheckBox))
		}
		for _, name := range []string{"研发A", "产品", "研发B"} {
			if a := tfMustAccess(t, tt, ui.RoleCheckBox, name); a.Checked {
				t.Errorf("多选初始选项 %q 应未选", name)
			}
		}
		// 旧多选按值判定：点研发B → 研发A/研发B 两个复选项都选中（旧行为不变）。
		tfClick(t, tt, "研发B")
		tt.Frame()
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发A").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "研发B").Checked ||
			tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
			t.Error("多选点研发B应使两个同值复选项都显示选中（旧行为）")
		}
		// 再点产品 → 三项都选中；确定后按 Filters 顺序提交 [研发, 产品]。
		tfClick(t, tt, "产品")
		tt.Frame()
		for _, name := range []string{"研发A", "产品", "研发B"} {
			if !tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("多选点产品后 %q 应选中", name)
			}
		}
		tfClickConfirm(t, tt)
		if len(calls) != 1 || !slices.Equal(calls[0], []string{"研发", "产品"}) {
			t.Fatalf("多选重复值提交=%v，want [[研发 产品]]", calls)
		}
		tfHasRow(t, tt, []string{"甲", "乙"}, true)
		// 重开三项按值全选中；点研发A 取消值“研发”（研发A/研发B 同时取消），
		// 产品仍选中；确定提交 [产品]，只保留产品行。
		tfOpenFilter(t, tt, label)
		for _, name := range []string{"研发A", "产品", "研发B"} {
			if !tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("多选重开后 %q 应选中", name)
			}
		}
		tfClick(t, tt, "研发A")
		tt.Frame()
		if tfMustAccess(t, tt, ui.RoleCheckBox, "研发A").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "研发B").Checked ||
			!tfMustAccess(t, tt, ui.RoleCheckBox, "产品").Checked {
			t.Error("多选点研发A应同时取消研发A/研发B，产品保持选中（旧行为）")
		}
		tfClickConfirm(t, tt)
		if len(calls) != 2 || !slices.Equal(calls[1], []string{"产品"}) {
			t.Fatalf("多选重复值改选后提交=%v，want [[研发 产品] [产品]]", calls)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲"}, false)
	})
}

// TestTableFilterSingleMixedColumns：同一表混合单选列与多选列：单选面板
// RoleRadio/RadioGroup，多选面板仍 RoleCheckBox；各自独立提交（单选 len≤1、
// 多选可多值并按 Filters 顺序），列间 AND 正确，事件顺序按确认先后。
func TestTableFilterSingleMixedColumns(t *testing.T) {
	rows := [][]string{
		{"甲", "研发", "P0", "启用"},
		{"乙", "研发", "P1", "启用"},
		{"丙", "研发", "P0", "停用"},
		{"丁", "产品", "P0", "启用"},
		{"戊", "产品", "P1", "停用"},
		{"己", "测试", "P2", "启用"},
	}
	var events []string
	cols := []ant.TableColumn{
		{Title: "姓名", Width: 80},
		{Title: "部门", ID: "dept", Width: 110, FilterSingle: true,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilter:       func(v string, row []string) bool { return row[1] == v },
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "级别", ID: "level", Width: 100,
			Filters:        []ant.TableFilterItem{{Label: "P0", Value: "P0"}, {Label: "P1", Value: "P1"}, {Label: "P2", Value: "P2"}},
			OnFilter:       func(v string, row []string) bool { return row[2] == v },
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "状态", ID: "st", Width: 100, FilterSingle: true,
			Filters:        []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}},
			OnFilter:       func(v string, row []string) bool { return row[3] == v },
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
	}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 620, 380)
	defer tt.Close()

	// 部门（单选）面板：RoleRadioGroup + RoleRadio；无 RoleCheckBox。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, tfFilterLabel("部门")); !ok {
		t.Error("单选部门列应有命名 RoleRadioGroup")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "研发"); ok {
		t.Error("单选部门列的选项不应是 RoleCheckBox")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "研发"); !ok {
		t.Error("单选部门列选项应为 RoleRadio")
	}
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfHasRow(t, tt, []string{"丁", "戊", "己"}, false)

	// 级别（多选）面板：RoleCheckBox，无 RadioGroup；可选 P0+P1 两值。
	tfOpenFilter(t, tt, tfFilterLabel("级别"))
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, tfFilterLabel("级别")); ok {
		t.Error("多选级别列不应有 RoleRadioGroup")
	}
	cb0 := tfMustAccess(t, tt, ui.RoleCheckBox, "P0")
	if cb0.Checked {
		t.Error("级别面板初始 P0 应未选")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "P0"); ok {
		t.Error("多选级别列选项不应是 RoleRadio")
	}
	// 先点 P1 再点 P0：多选累加，提交按 Filters 声明顺序 [P0,P1]。
	tfClick(t, tt, "P1")
	tt.Frame()
	tfClick(t, tt, "P0")
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "P0").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "P1").Checked {
		t.Error("多选级别列应累加 P0、P1")
	}
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfHasRow(t, tt, []string{"丁", "戊", "己"}, false)

	// 状态（单选）=启用 → 与部门=研发、级别=P0/P1 之间 AND → 只剩甲、乙。
	tfOpenFilter(t, tt, tfFilterLabel("状态"))
	tfClick(t, tt, "启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	tfHasRow(t, tt, []string{"丙", "丁", "戊", "己"}, false)
	if !slices.Equal(events, []string{"dept|研发", "level|P0,P1", "st|启用"}) {
		t.Fatalf("混合列回调事件/顺序=%v", events)
	}

	// 级别改选只 P1（toggle 掉 P0）：部门=研发 ∧ 级别=P1 ∧ 状态=启用 → 只剩乙。
	tfOpenFilter(t, tt, tfFilterLabel("级别"))
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "P0").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "P1").Checked {
		t.Error("重开级别面板应保留 P0、P1 选中")
	}
	tfClick(t, tt, "P0")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙", "丁", "戊", "己"}, false)
	if !slices.Equal(events, []string{"dept|研发", "level|P0,P1", "st|启用", "level|P1"}) {
		t.Errorf("级别改选后事件=%v", events)
	}

	// 清空单选状态（Reset + 确定）：部门=研发 ∧ 级别=P1 → 只剩乙（甲/P0 被排除，
	// 丙/P0 被排除）；再清空部门 → 级别=P1 的乙/戊。
	tfOpenFilter(t, tt, tfFilterLabel("状态"))
	tfClickReset(t, tt)
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙", "丁", "戊", "己"}, false)
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfClickReset(t, tt)
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"乙", "戊"}, true)
	tfHasRow(t, tt, []string{"甲", "丙", "丁", "己"}, false)
	if !slices.Equal(events, []string{"dept|研发", "level|P0,P1", "st|启用", "level|P1", "st|", "dept|"}) {
		t.Errorf("混合列最终事件顺序=%v", events)
	}
	// 单选列回调值均 ≤1、多选级别最后仍为单值 P1（之前可为多值）。
	for _, ev := range events {
		parts := strings.SplitN(ev, "|", 2)
		if parts[0] == "dept" || parts[0] == "st" {
			if len(strings.Split(parts[1], ",")) > 1 {
				t.Errorf("单选列回调多值: %q", ev)
			}
		}
	}
}

// TestTableFilterSinglePagingSortEmpty：单选筛选与分页/排序/空态组合：
// 确认后页码归 1 且分页总数按命中行；排序在筛选后执行且排序态保持；无命中
// 显示空态、清空恢复全部与漏斗失活。
func TestTableFilterSinglePagingSortEmpty(t *testing.T) {
	t.Run("pagination", func(t *testing.T) {
		rows := [][]string{{"张三", "研发"}, {"王五", "研发"}, {"李四", "产品"}, {"孙七", "产品"}, {"赵六", "测试"}, {"周八", "测试"}}
		page := ui.NewSignal(1)
		var pageEvents, filterEvents []string
		cols := []ant.TableColumn{
			{Title: "姓名", Width: 100},
			{Title: "部门", ID: "dept", Width: 120, FilterSingle: true,
				Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
				OnFilter:       func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(id string, vals []string) { filterEvents = append(filterEvents, id+"|"+strings.Join(vals, ",")) }},
		}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page),
				ant.TableOnPageChange(func(p int) { pageEvents = append(pageEvents, fmt.Sprint(p)) }))
		}, 560, 360)
		defer tt.Close()
		label := tfFilterLabel("部门")
		// 先翻第 3 页（测试行），再筛选研发 → 当前页归 1、仅 1 页。
		if err := tt.Click("3"); err != nil {
			t.Fatalf("翻到第 3 页失败: %v", err)
		}
		tt.Frame()
		if page.Peek() != 3 {
			t.Fatalf("准备：page=%d，want 3", page.Peek())
		}
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"3"}) {
			t.Errorf("单选筛选确认应归页 1 且不触发 TableOnPageChange: page=%d events=%v", page.Peek(), pageEvents)
		}
		if !slices.Equal(filterEvents, []string{"dept|研发"}) {
			t.Errorf("筛选回调=%v", filterEvents)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "2"); ok {
			t.Error("命中 2 行/pageSize2 后不应再有第 2 页")
		}
		// 清空筛选：恢复全部 6 行 → 3 页，当前页仍 1，无额外 pageEvents。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"研发": true})
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !slices.Equal(filterEvents, []string{"dept|研发", "dept|"}) {
			t.Errorf("清空回调=%v", filterEvents)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "3"); !ok {
			t.Error("清空单选筛选后应恢复 3 页分页")
		}
		if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"3"}) {
			t.Errorf("清空后页码/翻页事件异常: page=%d events=%v", page.Peek(), pageEvents)
		}
	})

	t.Run("sort", func(t *testing.T) {
		rows := [][]string{
			{"张三", "研发", "90"},
			{"王五", "研发", "70"},
			{"周九", "研发", "80"},
			{"李四", "产品", "95"},
			{"孙七", "产品", "60"},
		}
		cols := []ant.TableColumn{
			{Title: "姓名", Width: 100},
			{Title: "部门", ID: "dept", Width: 110, FilterSingle: true,
				Filters:  []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}},
				OnFilter: func(v string, row []string) bool { return row[1] == v }},
			{Title: "分数", Width: 80, Sortable: true},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 340)
		defer tt.Close()
		label := tfFilterLabel("部门")
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "研发")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三", "王五", "周九"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七"}, false)
		// 点分数一次升序、两次降序：筛选后只对研发行排序，筛选保持。
		tfClick(t, tt, "分数")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortAscending {
			t.Fatalf("第一次点分数应升序: %v", got)
		}
		tfClick(t, tt, "分数")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortDescending {
			t.Fatalf("第二次点分数应降序: %v", got)
		}
		if !tfsOrder(tt, "张三", "周九", "王五") {
			t.Errorf("筛选+分数降序应 张三(90)→周九(80)→王五(70): %v", tt.Texts())
		}
		if !tt.HasExactText("张三") || tt.HasExactText("李四") || tt.HasExactText("孙七") {
			t.Errorf("排序不应破坏单选筛选: %v", tt.Texts())
		}
		// 换选产品：排序态仍保留（降序），产品行仅李四/孙七。
		tfOpenFilter(t, tt, label)
		if !tfMustAccess(t, tt, ui.RoleRadio, "研发").Checked || tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked {
			t.Error("重开单选面板应保持研发选中、产品未选")
		}
		tfClick(t, tt, "产品")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"李四", "孙七"}, true)
		tfHasRow(t, tt, []string{"张三", "王五", "周九"}, false)
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortDescending {
			t.Errorf("换筛选后排序态应保持降序: %v", got)
		}
	})

	t.Run("emptyState", func(t *testing.T) {
		rows := [][]string{{"张三", "研发"}, {"王五", "研发"}, {"李四", "产品"}}
		var events []string
		cols := []ant.TableColumn{
			{Title: "姓名", Width: 100},
			{Title: "部门", ID: "dept", Width: 120, FilterSingle: true,
				Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
				OnFilter:       func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows, ant.TableEmpty("没有数据")) }, 560, 340)
		defer tt.Close()
		label := tfFilterLabel("部门")
		// 选“测试”（Filters 有声明但无行命中）→ 空态，漏斗仍激活。
		tfOpenFilter(t, tt, label)
		tfClick(t, tt, "测试")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !tt.HasExactText("没有数据") || tt.HasExactText("张三") || tt.HasExactText("李四") {
			t.Errorf("单选无命中应显示空态且无行: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|测试"}) {
			t.Errorf("空结果筛选回调=%v", events)
		}
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got == 0 {
			t.Error("无命中但筛选值非空，漏斗应激活")
		}
		// 重开：测试选中；Reset + 确定 → 清空恢复全部行/空态消失/漏斗失活。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"测试": true})
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !tt.HasExactText("张三") || !tt.HasExactText("王五") || !tt.HasExactText("李四") || tt.HasExactText("没有数据") {
			t.Errorf("清空筛选应恢复全部行并移除空态: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|测试", "dept|"}) {
			t.Errorf("清空回调=%v", events)
		}
		if got := tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, label).Bounds); got != 0 {
			t.Errorf("清空筛选后漏斗应失活: blue=%d", got)
		}
	})
}

// TestTableFilterSingleVirtualScrollX：R16 新的虚拟+仅 ScrollX 横滚路径上
// 单选筛选仍正常：横滚到 MaxX 后经表头焦点 reveal 打开漏斗（RoleRadioGroup/
// RoleRadio），应用单值后行区重建、只保留命中行、横向偏移归零且表头/正文
// 重新对齐；List 仍只构建可见行并保持虚拟限高。列场景内容宽 900、MaxX=350。
func TestTableFilterSingleVirtualScrollX(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "部门", ID: "dept", Width: 120, Sortable: true, FilterSingle: true,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilter:       func(v string, row []string) bool { return row[1] == v },
			OnFilterChange: func(string, []string) {}},
		{Title: "状态", Width: 100},
		{Title: "区域", Width: 140},
		{Title: "地址", Width: 140},
		{Title: "备注", Width: 130},
	}
	rows := make([][]string, 60)
	for i := range rows {
		dept := "测试"
		switch i % 3 {
		case 0:
			dept = "研发"
		case 1:
			dept = "产品"
		}
		rows[i] = []string{fmt.Sprintf("成员%03d", i+1), dept, "启用", fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1), fmt.Sprintf("备注%03d", i+1)}
	}
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
	}, 600, 420)
	defer tt.Close()
	label := tfFilterLabel("部门")
	// 横滚 MaxX=900-550=350：部门列（含漏斗）应移到视口左侧之外。
	tt.Scroll(ui.Point{X: 300, Y: 180}, 2000, 0)
	tt.Frame()
	tt.Frame()
	if fb := tfMustAccess(t, tt, ui.RoleButton, label); fb.Bounds.X > 24 {
		t.Fatalf("准备：MaxX 后部门漏斗应在视口外，实际 %+v", fb.Bounds)
	}
	// 直接 Focus 漏斗：R16 表头焦点代理 reveal 应把部门列（连同漏斗）滚回视口。
	if err := tt.Focus(label); err != nil {
		t.Fatalf("横滚后漏斗应可聚焦: %v", err)
	}
	tt.Frame()
	tt.Frame()
	fb := tfMustAccess(t, tt, ui.RoleButton, label)
	if fb.Bounds.W <= 0 || fb.Bounds.X < 24 || fb.Bounds.X+fb.Bounds.W > 576 {
		t.Errorf("横滚后聚焦漏斗应经表头焦点 reveal 落回视口: %+v", fb.Bounds)
	}
	if !tt.Focused(label) {
		t.Errorf("焦点应仍在部门漏斗: %q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Fatal("横滚+焦点打开的单选面板未出现")
	}
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
		t.Error("虚拟横滚路径的单选面板应有命名 RoleRadioGroup")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "测试"); ok {
		t.Error("虚拟横滚单选选项不应是 RoleCheckBox")
	}
	tfClick(t, tt, "测试")
	tt.Frame()
	tfClickConfirm(t, tt)
	// 20 个测试行；行区重建后横向偏移归零，首行应为成员002/003?（i=2 → 成员003）。
	tfHasRow(t, tt, []string{"成员003", "成员006"}, true)
	tfHasRow(t, tt, []string{"成员001", "成员002", "成员004"}, false)
	if tt.HasExactText("成员060") {
		t.Errorf("筛选后虚拟列表仍应只建少量行: %v", tt.Texts())
	}
	if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 200, 1.5) || !tfxNear(lb.W, 550, 1.5) {
		t.Errorf("虚拟单选筛选后主体应仍为 W550 H200: %+v", lb)
	}
	// 行区重建后表头回起点：名称文本 X 应与正文成员003 的 X 对齐。
	if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "成员003").X; !tfxNear(nx, 41, 1.5) || !tfxNear(nx, rx, 1.5) {
		t.Errorf("筛选重建后虚拟表头/正文应回起点对齐: 名称=%v 成员003=%v", nx, rx)
	}
	if n := tvsxRoleCount(tt, ui.RoleRadio); n != 0 {
		t.Errorf("面板关闭后不应残留 RoleRadio: %d", n)
	}
}

// TestTableFilterSingleRTL：
//   - 非虚拟固定列（RTL 构建期）+ 单选列：RoleRadio/RoleGroup、点击应用、命中行
//     正确且固定列位置不漂移；
//   - 虚拟+仅 ScrollX 的 RTL 构建期：横滚到逻辑终点后 Focus 漏斗经代理 reveal
//     回视口，打开面板应用单值，行重建后仍为 RTL 且对齐/限高正常。
func TestTableFilterSingleRTL(t *testing.T) {
	t.Run("fixedRTL", func(t *testing.T) {
		rows := tfsOldRows()
		var events []string
		cols := []ant.TableColumn{
			{Title: "名称", Width: 100, Fixed: ant.TableFixedLeft},
			{Title: "部门", ID: "dept", Width: 140, FilterSingle: true,
				Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
				OnFilter:       func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
			{Title: "状态", Width: 100, Fixed: ant.TableFixedRight},
		}
		tt := rtlNewTester(func() { ant.Table(cols, rows) }, 600, 360)
		defer tt.Close()
		label := tfFilterLabel("部门")
		name0 := tfxRect(t, tt, "名称")
		tfOpenFilter(t, tt, label)
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
			t.Error("RTL 固定列单选面板应有命名 RoleRadioGroup")
		}
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, "研发"); ok {
			t.Error("RTL 单选选项不应是 RoleCheckBox")
		}
		tfClick(t, tt, "测试")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|测试"}) {
			t.Errorf("RTL 固定列单选回调=%v", events)
		}
		tfHasRow(t, tt, []string{"赵六", "周八"}, true)
		tfHasRow(t, tt, []string{"张三", "李四", "王五", "孙七"}, false)
		if got := tfxRect(t, tt, "名称"); !tfxNear(got.X, name0.X, 0.75) || !tfxNear(got.X+got.W, name0.X+name0.W, 0.75) {
			t.Errorf("RTL 固定列表头不应因筛选应用移动: %+v → %+v", name0, got)
		}
		// 重开：测试选中；Esc 关闭回焦。
		tfOpenFilter(t, tt, label)
		tfsRadioStates(t, tt, map[string]bool{"测试": true})
		tfsClosePopup(tt)
		if !tt.Focused(label) {
			t.Error("RTL 单选 Esc 关闭后焦点应回漏斗")
		}
	})

	t.Run("virtualScrollXRTL", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "部门", ID: "dept", Width: 120, Sortable: true, FilterSingle: true,
				Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
				OnFilter:       func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(string, []string) {}},
			{Title: "状态", Width: 100},
			{Title: "区域", Width: 140},
			{Title: "地址", Width: 140},
			{Title: "备注", Width: 130},
		}
		rows := make([][]string, 40)
		for i := range rows {
			dept := "测试"
			switch i % 3 {
			case 0:
				dept = "研发"
			case 1:
				dept = "产品"
			}
			rows[i] = []string{fmt.Sprintf("成员%03d", i+1), dept, "启用", fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1), fmt.Sprintf("备注%03d", i+1)}
		}
		tt := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()
		label := tfFilterLabel("部门")
		// RTL 向逻辑终点滚（负 dx）到 MaxX=350：部门列移出视口。
		tt.Scroll(ui.Point{X: 300, Y: 180}, -2000, 0)
		tt.Frame()
		tt.Frame()
		if fb := tfMustAccess(t, tt, ui.RoleButton, label); fb.Bounds.X < 500 {
			t.Fatalf("准备：RTL MaxX 后部门漏斗应移出视口右侧，实际 %+v", fb.Bounds)
		}
		if err := tt.Focus(label); err != nil {
			t.Fatalf("RTL 横滚后漏斗应可聚焦: %v", err)
		}
		tt.Frame()
		tt.Frame()
		fb := tfMustAccess(t, tt, ui.RoleButton, label)
		if fb.Bounds.W <= 0 || fb.Bounds.X < 24 || fb.Bounds.X+fb.Bounds.W > 576 {
			t.Errorf("RTL 横滚后聚焦漏斗应经 reveal 落回视口: %+v", fb.Bounds)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Fatal("RTL 虚拟横滚面板未打开")
		}
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
			t.Error("RTL 虚拟横滚面板应有命名 RoleRadioGroup")
		}
		tfClick(t, tt, "测试")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"成员003", "成员006"}, true)
		tfHasRow(t, tt, []string{"成员001", "成员002", "成员004"}, false)
		// 重建后 RTL 表头/正文右缘对齐（名称与行成员003 文本右缘，选择/边距无）。
		nh, nr := tfxRect(t, tt, "名称"), tfxRect(t, tt, "成员003")
		if !tfxNear(nh.X+nh.W, nr.X+nr.W, 1.5) {
			t.Errorf("RTL 虚拟筛选重建后名称/成员003 右缘应回起点对齐: %+v / %+v", nh, nr)
		}
		if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 200, 1.5) {
			t.Errorf("RTL 虚拟筛选后主体应仍限高 200: %+v", lb)
		}
	})
}

// TestTableFilterSingleCompactSize：TableSize(ant.Small) 紧凑档下单选面板
// 仍为 RoleRadio/RadioGroup、点击已选不反选、确定提交单值并过滤；面板行高
// 随主题收缩但不影响键盘/无障碍语义。
func TestTableFilterSingleCompactSize(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 100, FilterSingle: true,
			Filters:        []ant.TableFilterItem{{Label: "研发", Value: "研发"}, {Label: "产品", Value: "产品"}, {Label: "测试", Value: "测试"}},
			OnFilter:       func(v string, row []string) bool { return row[0] == v },
			OnFilterChange: func(id string, vals []string) { events = append(events, id+"|"+strings.Join(vals, ",")) }},
		{Title: "姓名", Width: 120},
	}
	rows := [][]string{{"研发", "甲"}, {"研发", "乙"}, {"产品", "丙"}, {"测试", "丁"}}
	tt := tfNewTester(func() { ant.Table(cols, rows, ant.TableSize(ant.Small)) }, 560, 320)
	defer tt.Close()
	label := tfFilterLabel("部门")
	tfOpenFilter(t, tt, label)
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
		t.Error("紧凑档单选面板应有命名 RoleRadioGroup")
	}
	first, second := tfMustAccess(t, tt, ui.RoleRadio, "研发"), tfMustAccess(t, tt, ui.RoleRadio, "产品")
	if !first.Focused || first.Checked || second.Checked {
		t.Errorf("紧凑档单选初始焦点/选中异常: 研发=%+v 产品=%+v", first, second)
	}
	if first.Bounds.H <= 0 || second.Bounds.Y <= first.Bounds.Y {
		t.Errorf("紧凑档单选行应有可见几何且纵向排列: first=%+v second=%+v", first.Bounds, second.Bounds)
	}
	tfClick(t, tt, "研发")
	tt.Frame()
	tfClick(t, tt, "研发")
	tt.Frame()
	tfsRadioStates(t, tt, map[string]bool{"研发": true})
	tfClick(t, tt, "产品")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Fatalf("紧凑档回调=%v，want [dept|产品]", events)
	}
	tfHasRow(t, tt, []string{"丙"}, true)
	tfHasRow(t, tt, []string{"甲", "乙", "丁"}, false)
	tfOpenFilter(t, tt, label)
	tfsRadioStates(t, tt, map[string]bool{"产品": true})
	tfsClosePopup(tt)
}

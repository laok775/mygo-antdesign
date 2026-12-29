package ant_test

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func tftFilters() []ant.TableFilterItem {
	return []ant.TableFilterItem{
		{Label: "研发中心", Value: "rd", Children: []ant.TableFilterItem{
			{Label: "前端组", Value: "fe"},
			{Label: "后端组", Value: "be"},
		}},
		{Label: "产品部", Value: "pm", Children: []ant.TableFilterItem{
			{Label: "设计", Value: "design"},
		}},
	}
}

func tftRows() [][]string {
	return [][]string{{"rd", "甲"}, {"fe", "乙"}, {"be", "丙"}, {"pm", "丁"}, {"design", "戊"}}
}

func tftCol(events *[]string) ant.TableColumn {
	return ant.TableColumn{
		Title: "部门", ID: "dept", Width: 160, FilterMode: ant.TableFilterModeTree, Filters: tftFilters(),
		OnFilter: func(v string, row []string) bool { return row[0] == v },
		OnFilterChange: func(id string, vals []string) {
			if events != nil {
				*events = append(*events, id+"|"+strings.Join(vals, ","))
			}
		},
	}
}

func tftCols(events *[]string) []ant.TableColumn {
	return []ant.TableColumn{tftCol(events), {Title: "姓名", Width: 100}}
}

func tftOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
}

func tftSelectAllLabel() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.SelectAll })
}

func tftAll(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	return tfMustAccess(t, tt, ui.RoleCheckBox, tftSelectAllLabel())
}

func tftAssertAll(t *testing.T, tt *ui.Tester, checked, mixed bool, what string) {
	t.Helper()
	a := tftAll(t, tt)
	if a.Checked != checked || a.Mixed != mixed {
		t.Errorf("%s: 全选行 Checked=%v Mixed=%v，want Checked=%v Mixed=%v", what, a.Checked, a.Mixed, checked, mixed)
	}
}

func tftClickAll(t *testing.T, tt *ui.Tester) {
	t.Helper()
	a := tftAll(t, tt)
	tt.ClickAt(a.Bounds.Center())
	tt.Frame()
	tt.Frame()
}

func tftRowCenterClick(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	row := tcbRow(t, tt, name)
	tt.ClickAt(row.Center())
	tt.Frame()
	tt.Frame()
}

func tftClickSwitcher(t *testing.T, tt *ui.Tester, name string, depth int) {
	t.Helper()
	row := tcbRow(t, tt, name)
	tcbClickAt(tt, ui.Point{X: row.X + float32(depth)*24 + 12, Y: row.Y + row.H/2})
}

func tftTreeFocused(tt *ui.Tester) bool {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTree && a.Focused {
			return true
		}
	}
	return false
}

func tftVisibleTreeItems(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem {
			out = append(out, a.Name)
		}
	}
	return out
}

func tftSelectedTreeItems(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem && a.Selected {
			out = append(out, a.Name)
		}
	}
	return out
}

func tftRowFocused(tt *ui.Tester, name string) bool {
	a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, name)
	return ok && a.Focused
}

// tftAssertBaseFaces 断言基础树 5 个节点静止态三态像素（tcb 测试同一套标准
// 亮色 token；树节点复选框受 RoleTreeItem presentational 边界不在 AccessAll，
// 以真实命中区像素几何验证）。want 取 "off"/"half"/"on"。
func tftAssertBaseFaces(t *testing.T, tt *ui.Tester, want map[string]string, what string) {
	t.Helper()
	tcbRest(tt)
	depth := map[string]int{"研发中心": 0, "前端组": 1, "后端组": 1, "产品部": 0, "设计": 1}
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部", "设计"} {
		rect := tcbCheckRect(tcbRow(t, tt, name), depth[name])
		tcbAssertFace(t, tt, rect, want[name])
	}
}

func tftCountPixels(img *image.RGBA, r ui.Rect, want uint32) int {
	b := img.Bounds()
	x0, x1 := int(math.Floor(float64(r.X))), int(math.Ceil(float64(r.X+r.W)))
	y0, y1 := int(math.Floor(float64(r.Y))), int(math.Ceil(float64(r.Y+r.H)))
	x0, y0 = max(x0, b.Min.X), max(y0, b.Min.Y)
	x1, y1 = min(x1, b.Max.X), min(y1, b.Max.Y)
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			rr, gg, bb, _ := img.At(x, y).RGBA()
			if uint32(rr>>8)<<16|uint32(gg>>8)<<8|uint32(bb>>8) == want {
				n++
			}
		}
	}
	return n
}

// TestTableFilterTreeFallbackOldPaths：受限激活与旧路径逐字节回退：
//   - mode 零值/未知 + Children：与旧多选旧 hash 一致（idle/active 两场景），
//     面板仍是旧扁平面板（无树/全选节点，Children 完全忽略）；
//   - FilterSingle=true 即使 mode=tree：旧单选 Radio 面板，Children 忽略；
//   - FilterSearch=true 即使 mode=tree：旧搜索扁平面板，Children 忽略；
//   - 对比去掉 Children 的等价场景整图 hash 相同、旧行为回退正确。
func TestTableFilterTreeFallbackOldPaths(t *testing.T) {
	withChildren := func(cols []ant.TableColumn) []ant.TableColumn {
		for i := range cols[1].Filters {
			cols[1].Filters[i].Children = []ant.TableFilterItem{
				{Label: "子项-" + cols[1].Filters[i].Label, Value: "child-" + cols[1].Filters[i].Value},
			}
		}
		return cols
	}
	t.Run("menuZeroAndUnknownModeKeepOldHashAndFlatPanel", func(t *testing.T) {
		// 旧多选 idle hash：Children 挂在 Filters 上但 mode 零值。
		cols := withChildren(tfsOldCols())
		tt := tfNewTester(func() {
			ant.Table(cols, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
		}, 620, 360)
		defer tt.Close()
		if got := tfxHash(tt); got != tfsOldMultiIdleHash {
			t.Errorf("mode 零值 + Children 应逐字节回退旧多选 idle hash:\n got=%s\nwant=%s", got, tfsOldMultiIdleHash)
		}
		// 未知/非法 mode 归一菜单：同一旧 hash。
		colsUnknown := withChildren(tfsOldCols())
		colsUnknown[1].FilterMode = ant.TableFilterModeKind("weird")
		ttU := tfNewTester(func() {
			ant.Table(colsUnknown, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
		}, 620, 360)
		defer ttU.Close()
		if got := tfxHash(ttU); got != tfsOldMultiIdleHash {
			t.Errorf("未知 FilterMode 应归一菜单并保持旧 hash:\n got=%s\nwant=%s", got, tfsOldMultiIdleHash)
		}
		// 显式 TableFilterModeMenu + Children 同样等同旧 hash。
		colsMenu := withChildren(tfsOldCols())
		colsMenu[1].FilterMode = ant.TableFilterModeMenu
		ttM := tfNewTester(func() {
			ant.Table(colsMenu, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
		}, 620, 360)
		defer ttM.Close()
		if tfxHash(ttM) != tfsOldMultiIdleHash {
			t.Error("显式 TableFilterModeMenu + Children 应等同旧多选 idle hash")
		}
		// 旧多选受控 active hash（多值 OR）。
		colsA := withChildren(tfsOldCols())
		colsA[1].FilteredValues = func() []string { return []string{"产品", "研发"} }
		ttA := tfNewTester(func() {
			ant.Table(colsA, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
		}, 620, 360)
		defer ttA.Close()
		if got := tfxHash(ttA); got != tfsOldMultiActiveHash {
			t.Errorf("mode 零值 + Children 应保持旧多选 active hash:\n got=%s\nwant=%s", got, tfsOldMultiActiveHash)
		}

		// 未知 mode 打开面板：旧扁平列表只有顶层项，Children 标签不出现，无
		// RoleTree/RoleTreeItem；点击顶层项仍只切顶层 Value，提交不展开子树。
		var events []string
		c := tftCol(&events)
		c.FilterMode = ant.TableFilterModeKind("bogus")
		ttP := tfNewTester(func() { ant.Table([]ant.TableColumn{c, {Title: "姓名", Width: 100}}, tftRows()) }, 600, 420)
		defer ttP.Close()
		tftOpen(t, ttP)
		if tfsRoleCount(ttP, ui.RoleTree) != 0 || tfsRoleCount(ttP, ui.RoleTreeItem) != 0 {
			t.Errorf("未知 mode 不应出现 RoleTree/RoleTreeItem: tree=%d item=%d", tfsRoleCount(ttP, ui.RoleTree), tfsRoleCount(ttP, ui.RoleTreeItem))
		}
		if _, ok := ttP.AccessByRole(ui.RoleCheckBox, "前端组"); ok {
			t.Error("未知 mode 不应出现 Children 子项")
		}
		tfsSearchRequireOptions(t, ttP, "研发中心", "产品部")
		tfClick(t, ttP, "研发中心")
		ttP.Frame()
		tfClickConfirm(t, ttP)
		if !slices.Equal(events, []string{"dept|rd"}) {
			t.Errorf("未知 mode 回退扁平提交应只含顶层值 [rd]: %v", events)
		}
	})

	t.Run("singleFallbackIgnoresChildren", func(t *testing.T) {
		var events []string
		c := tftCol(&events)
		c.FilterSingle = true
		c.Filters = tftFilters()
		tt := tfNewTester(func() { ant.Table([]ant.TableColumn{c, {Title: "姓名", Width: 100}}, tftRows()) }, 600, 420)
		defer tt.Close()
		tftOpen(t, tt)
		if tfsRoleCount(tt, ui.RoleTree) != 0 || tfsRoleCount(tt, ui.RoleRadio) != 2 {
			t.Fatalf("FilterSingle+tree mode 应走旧单选 Radio 面板（2 个顶层项）: tree=%d radio=%d", tfsRoleCount(tt, ui.RoleTree), tfsRoleCount(tt, ui.RoleRadio))
		}
		if _, ok := tt.AccessByRole(ui.RoleRadio, "前端组"); ok {
			t.Error("FilterSingle 回退时不应出现 Children 子项 Radio")
		}
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, tftSelectAllLabel()); ok {
			t.Error("FilterSingle 回退时不应出现树全选行")
		}
		tfClick(t, tt, "研发中心")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd"}) {
			t.Errorf("FilterSingle+tree mode 应只提交顶层单值 [rd]: %v", events)
		}
	})

	t.Run("searchFallbackIgnoresChildren", func(t *testing.T) {
		var events []string
		c := tftCol(&events)
		c.FilterSearch = true
		tt := tfNewTester(func() { ant.Table([]ant.TableColumn{c, {Title: "姓名", Width: 100}}, tftRows()) }, 600, 420)
		defer tt.Close()
		tftOpen(t, tt)
		if _, ok := tt.AccessByRole(ui.RoleTextField, tfsSearchLabel("部门")); !ok {
			t.Fatal("FilterSearch+tree mode 应走旧搜索扁平面板")
		}
		if tfsRoleCount(tt, ui.RoleTree) != 0 || tfsRoleCount(tt, ui.RoleTreeItem) != 0 {
			t.Error("FilterSearch 回退时不应出现树节点")
		}
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, "前端组"); ok {
			t.Error("FilterSearch 回退时不应出现 Children 子项")
		}
		tfsSearchRequireOptions(t, tt, "研发中心", "产品部")
		tfsSearchType(tt, "前端")
		if !tt.HasExactText(tfsSearchNoMatches()) || tfsSearchOptions(tt) != nil {
			t.Error("FilterSearch 回退时查询子项 Label 应无匹配（Children 完全忽略）")
		}
		tfsSearchClear(t, tt, 2)
		tfClick(t, tt, "研发中心")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd"}) {
			t.Errorf("FilterSearch+tree mode 应只提交顶层值 [rd]: %v", events)
		}
	})
}

// TestTableFilterTreePanelStructureAndAccessibility：启用树形多选后的面板结构/
// 可访问状态/初始焦点：打开即聚焦可达的三态“全选”RoleCheckBox；树采用
// RoleTree + RoleTreeItem，默认全展开；树内节点复选框按 TreeCheckable 既有
// 无障碍边界不进 AccessAll（RoleTreeItem presentational），只暴露 Tree/
// TreeItem 的 Selected/Expanded/焦点；全选行与树/底部按钮几何有序。
func TestTableFilterTreePanelStructureAndAccessibility(t *testing.T) {
	tt := tfNewTester(func() { ant.Table(tftCols(nil), tftRows()) }, 600, 480)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	if popup.Bounds.W <= 0 || popup.Bounds.X < 0 || popup.Bounds.Y < 0 || popup.Bounds.X+popup.Bounds.W > 600 || popup.Bounds.Y+popup.Bounds.H > 480 {
		t.Errorf("树筛选面板应有窗口内可见几何: %+v", popup.Bounds)
	}
	all := tftAll(t, tt)
	if !all.Focused || !all.Focusable || all.Checked || all.Mixed {
		t.Errorf("打开树面板初始应聚焦未选/未半选的可聚焦全选 RoleCheckBox: %+v", all)
	}
	if tfFocusedName(tt) != tftSelectAllLabel() {
		t.Errorf("初始焦点应在全选行: %q", tfFocusedName(tt))
	}
	if n := tfsRoleCount(tt, ui.RoleCheckBox); n != 1 {
		t.Errorf("当前平台可达 RoleCheckBox 应仅全选行 1 个（树内复选框 presentational）: %d", n)
	}
	if n := tfsRoleCount(tt, ui.RoleTree); n != 1 {
		t.Fatalf("应有一个 RoleTree: %d", n)
	}
	tree, _ := tt.AccessByRole(ui.RoleTree, "")
	if tree.Bounds.W <= 0 || tree.Bounds.H <= 0 {
		t.Errorf("RoleTree 应有可见几何: %+v", tree.Bounds)
	}
	items := map[string]ui.AccessInfo{}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem {
			items[a.Name] = a
		}
	}
	if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "前端组", "后端组", "产品部", "设计"}) {
		t.Errorf("默认全展开的可见 TreeItem=%v", got)
	}
	if a := items["研发中心"]; !a.Expanded || a.Bounds.W <= 0 {
		t.Errorf("研发中心应为已展开分支: %+v", a)
	}
	if a := items["前端组"]; a.Expanded {
		t.Errorf("前端组为叶不应 Expanded: %+v", a)
	}
	if a := items["设计"]; a.Expanded || a.Bounds.W <= 0 {
		t.Errorf("设计叶应有几何且非展开分支: %+v", a)
	}
	// 明确登记既有 MyGo 可访问性边界：树内节点 RoleCheckBox 不进入平台可达树。
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "前端组"); ok {
		t.Error("预期树内复选框不进入 AccessAll（MyGo RoleTreeItem presentational 边界）")
	}
	// 几何顺序：全选行 → 树（首行）→ 底部按钮；全选在树上方、树在底部按钮上方。
	firstRow := tcbRow(t, tt, "研发中心")
	if all.Bounds.Y+all.Bounds.H > firstRow.Y {
		t.Errorf("全选行应在树上方: all=%+v 首行=%+v", all.Bounds, firstRow)
	}
	confirm := tfMustAccess(t, tt, ui.RoleButton, tfConfirmLabel())
	if firstRow.Y+firstRow.H > confirm.Bounds.Y {
		t.Errorf("树应在底部按钮上方: 首行=%+v 确定=%+v", firstRow, confirm.Bounds)
	}
	if all.Bounds.X < popup.Bounds.X || all.Bounds.X+all.Bounds.W > popup.Bounds.X+popup.Bounds.W ||
		firstRow.X < popup.Bounds.X || firstRow.X+firstRow.W > popup.Bounds.X+popup.Bounds.W {
		t.Errorf("全选行/树行应在面板内: popup=%+v all=%+v row=%+v", popup.Bounds, all.Bounds, firstRow)
	}
}

// TestTableFilterTreeAllSelectTriState：全选行三态与点击：
//   - 未选点击 → 全选所有可选值（含可选父自身+后代），Checked=true、节点全选；
//   - 再点 → 全不选，节点全未选、草稿清空；
//   - 部分选中 → Mixed=true、Checked=false，点击 Mixed 全选；确定提交完整树值集。
func TestTableFilterTreeAllSelectTriState(t *testing.T) {
	t.Run("selectAllThenClear", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, false, "初始")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "初始")
		tftClickAll(t, tt)
		tftAssertAll(t, tt, true, false, "点击全选后")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "on", "设计": "on"}, "全选")
		if len(events) != 0 {
			t.Fatalf("全选草稿未确定前不应回调: %v", events)
		}
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be,pm,design"}) {
			t.Fatalf("全选确定应一次回调完整树值集（先序，含可选父）: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, tfFilterLabel("部门")).Bounds) == 0 {
			t.Error("已应用树筛选后漏斗应激活")
		}
		// 重开：草稿来自已应用完整集 → 全选为 Checked，节点全选；再点全选清空，
		// 节点全未选、全选未选；确定提交空数组一次清除筛选。
		tftOpen(t, tt)
		tftAssertAll(t, tt, true, false, "重开全选")
		tftClickAll(t, tt)
		tftAssertAll(t, tt, false, false, "重开再点全选")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "清空")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be,pm,design", "dept|"}) {
			t.Fatalf("再点全选后确定应提交空值清除筛选: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, tfFilterLabel("部门")).Bounds) != 0 {
			t.Error("清除树筛选后漏斗应失活")
		}
	})

	t.Run("partialShowsMixed", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "前端组")
		tftAssertAll(t, tt, false, true, "只选前端组")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "half", "前端组": "on", "后端组": "off", "产品部": "off", "设计": "off"}, "只选前端组")
		// 点击 Mixed 全选 → Checked；再点 → 清空；全程未确定不回调。
		tftClickAll(t, tt)
		tftAssertAll(t, tt, true, false, "Mixed 点全选后")
		tftClickAll(t, tt)
		tftAssertAll(t, tt, false, false, "全选再点后")
		if len(events) != 0 {
			t.Fatalf("未确定前不应回调: %v", events)
		}
		if !tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
			t.Error("草稿清空后重置按钮应禁用")
		}
		tfClickConfirm(t, tt)
		if len(events) != 0 {
			t.Errorf("空草稿无变化确定不应回调: %v", events)
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("确定后树面板应关闭")
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	})
}

// TestTableFilterTreePropagationAndHalfSelection：父子三态传导：
//   - 叶选→父半选；点半选父→全选整棵子树（可选父自身 Value 进入完整值集）；
//   - 唯一子被选→父自动全选；已全选父点击→清整棵子树；
//   - 确定只提交完整 checked 集（不含半选父）；过滤/行结果与回调一致。
func TestTableFilterTreePropagationAndHalfSelection(t *testing.T) {
	t.Run("leavesPromoteParentsAndHalfClickBecomesFull", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "前端组")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "half", "前端组": "on", "后端组": "off", "产品部": "off", "设计": "off"}, "选前端组")
		// 点半选父研发中心 → 全选整棵子树：父自身 Value=rd + 原已选 fe + 未选
		// be 一起进入完整集；产品子树仍未选，所以全选行是 Mixed 而非 Checked。
		tftRowCenterClick(t, tt, "研发中心")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "点半选父全选")
		tftAssertAll(t, tt, false, true, "研发整支选中但产品未选")
		// 产品部只有唯一可勾选子设计：点设计 → 子全选自动回推父全选（pm+design）。
		// 全树可选值齐全 → 全选 Checked，父自身 Value 自动进入完整集。
		tftRowCenterClick(t, tt, "设计")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "on", "设计": "on"}, "唯一子回推父全选")
		tftAssertAll(t, tt, true, false, "唯一子回推后全选")
		// 点已全选产品部 → 清整支（pm+design）；研发子树保持全选 → Mixed。
		tftRowCenterClick(t, tt, "产品部")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "取消产品整支")
		tftAssertAll(t, tt, false, true, "取消产品整支后 Mixed")
		// 再点未选产品部 → 选父带设计；全树齐全 → Checked。
		tftRowCenterClick(t, tt, "产品部")
		tftAssertAll(t, tt, true, false, "再选产品整支")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be,pm,design"}) {
			t.Fatalf("完整树值集回调=%v", events)
		}
	})

	t.Run("parentToggleClearsDescendants", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "研发中心")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "选父带后代")
		tftAssertAll(t, tt, false, true, "选父整支")
		// 已全选父再点 → 清整棵子树（含自身）。
		tftRowCenterClick(t, tt, "研发中心")
		tftAssertAll(t, tt, false, false, "取消父")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "取消父")
		// 产品部只有唯一子设计：选设计 → 子全选自动回推父全选（pm+design）；
		// 研发仍空 → Mixed。点已全选产品部 → 清整支；再点未选产品部 → 重选整支。
		tftRowCenterClick(t, tt, "设计")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "on", "设计": "on"}, "唯一子回推父全选")
		tftRowCenterClick(t, tt, "产品部")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "取消产品整支")
		tftAssertAll(t, tt, false, false, "取消产品整支后空")
		tftRowCenterClick(t, tt, "产品部")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "on", "设计": "on"}, "再选产品全选")
		tftAssertAll(t, tt, false, true, "仅产品子树")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|pm,design"}) {
			t.Fatalf("产品子树回调=%v，want [pm design]", events)
		}
		tfHasRow(t, tt, []string{"丁", "戊"}, true)
		tfHasRow(t, tt, []string{"甲", "乙", "丙"}, false)
		// 重开：草稿=已应用 pm/design；点已全选父产品部 → 清整支，确定提交空值。
		tftOpen(t, tt)
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "on", "设计": "on"}, "重开产品")
		tftRowCenterClick(t, tt, "产品部")
		tftAssertAll(t, tt, false, false, "重开取消父")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|pm,design", "dept|"}) {
			t.Fatalf("取消父后确定应提交空值: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	})
}

// TestTableFilterTreeDuplicatesPureGroupsAndEmptyLabels：树值域边界：空 Value
// 纯分组自身不入选但后代可选；重复 Value 保留先序首次（后续重复节点自身值/
// 可勾选性忽略，子节点仍有效）；空 Label 回退 Value；纯空分组/重复叶折叠；
// 全选与提交只含域内值且无重复、先序。
func TestTableFilterTreeDuplicatesPureGroupsAndEmptyLabels(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 180, FilterMode: ant.TableFilterModeTree,
			Filters: []ant.TableFilterItem{
				{Label: "A", Value: "dup", Children: []ant.TableFilterItem{{Label: "A1", Value: "a1"}}},
				{Label: "B", Value: "dup", Children: []ant.TableFilterItem{{Label: "B1", Value: "b1"}}},
				{Label: "C", Value: "dup"},
				{Label: "D", Children: []ant.TableFilterItem{{Label: "D1", Value: "d1"}}},
				{Label: "E", Children: []ant.TableFilterItem{{Label: "E0"}}},
				{Label: "", Value: "valOnly"},
			},
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			},
		},
		{Title: "姓名", Width: 100},
	}
	rows := [][]string{{"dup", "甲"}, {"a1", "乙"}, {"b1", "丙"}, {"d1", "丁"}, {"valOnly", "戊"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 600, 480)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	// A/A1/B/B1/D/D1/valOnly 可见；重复叶 C、空分组 E/E0 被折叠不显示。
	if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"A", "A1", "B", "B1", "D", "D1", "valOnly"}) {
		t.Fatalf("重复/纯分组/空 Label 树可见节点=%v", got)
	}
	// B 的自身 Value=dup 是重复（首次在 A），B 作为不可选分组只带 B1；点 B
	// 整行只勾选 b1，不出现 dup。
	tftRowCenterClick(t, tt, "B")
	tftAssertAll(t, tt, false, true, "只选 B")
	// 通过全选状态/后续提交验证：再点 A → dup+a1；D1 → d1；valOnly 行点击 →
	// valOnly；此时域内 5 值全部选中，全选 Checked。
	tftRowCenterClick(t, tt, "A")
	tftRowCenterClick(t, tt, "D1")
	tftRowCenterClick(t, tt, "valOnly")
	tftAssertAll(t, tt, true, false, "值域全选")
	tfClickConfirm(t, tt)
	want := "dept|dup,a1,b1,d1,valOnly"
	if !slices.Equal(events, []string{want}) {
		t.Fatalf("重复/纯分组完整提交=%v，want [%s]", events, want)
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	// 重开：草稿来自已应用完整域，全选为 Checked；节点 A/B/D 为父全选（B 是
	// 不可选重复父但子 B1 全选 → 视觉全选；其自身 dup 不入值但已在 A 下）。
	tftOpen(t, tt)
	tftAssertAll(t, tt, true, false, "重开完整域")
	// 取消 A：只清 A 自身+后代 a1；B/B1 的 b1 仍在（重复父不共享值），dup 仍
	// 通过 A 之外无其他可选节点 → dup 自身应为未选；但 A 是首次 dup 节点，取消
	// A 清掉 dup 和 a1。全选变半选。
	tftRowCenterClick(t, tt, "A")
	tftAssertAll(t, tt, false, true, "取消 A 后")
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{want, "dept|b1,d1,valOnly"}) {
		t.Fatalf("取消 A 后提交=%v，want b1,d1,valOnly（dup/a1 清，B1 保）", events)
	}
}

// TestTableFilterTreeControlledNormalizationAndUnknownTail：受控 FilteredValues：
// 父键展开为自身+全部可勾选后代、完全选中父自动入完整集、去重、未知值保留
// 尾部且不显示勾选；外部 Set 响应式同步草稿/三态/行区（不回调）；全选保留未知
// 尾值；确认一次回调完整集；外部清空/重置/确定清除。
func TestTableFilterTreeControlledNormalizationAndUnknownTail(t *testing.T) {
	var events []string
	fv := ui.NewSignalFunc([]string{"rd", "未知X", "rd"}, slices.Equal)
	col := tftCol(&events)
	col.FilteredValues = func() []string { return fv.Get() }
	col.OnFilterChange = func(id string, vals []string) {
		events = append(events, id+"|"+strings.Join(vals, ","))
		fv.Set(vals)
	}
	cols := []ant.TableColumn{col, {Title: "姓名", Width: 100}}
	tt := tfNewTester(func() { ant.Table(cols, tftRows(), ant.TableEmpty("没有数据")) }, 600, 480)
	defer tt.Close()
	// 受控进入归一：rd→rd+fe+be；未知X 保留尾值；默认 OnFilter 仅命中 rd/fe/be。
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfHasRow(t, tt, []string{"丁", "戊"}, false)
	tftOpen(t, tt)
	tftAssertAll(t, tt, false, true, "受控父键初始")
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "受控父键初始")
	if len(events) != 0 {
		t.Fatalf("受控初值/打开不应回调: %v", events)
	}
	// 规范值未变，确定不回调、不关闭以外的数据变化。
	tfClickConfirm(t, tt)
	if len(events) != 0 {
		t.Errorf("父键展开值未变时确定不应回调: %v", events)
	}
	// 外部设 pm + 未知Y：pm 展开 pm+design；未知Y 尾值不勾选；行区按新受控值。
	fv.Set([]string{"pm", "未知Y"})
	tt.Frame()
	tt.Frame()
	tftOpen(t, tt)
	tftAssertAll(t, tt, false, true, "外部设 pm+未知Y")
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "on", "设计": "on"}, "外部设 pm+未知Y")
	if len(events) != 0 {
		t.Fatalf("外部 Set 不应触发回调: %v", events)
	}
	// 外部仅未知尾值：无勾选、全选未选；行无命中 → 表格空态；仍供过滤。
	fv.Set([]string{"未知A", "未知B"})
	tt.Frame()
	tt.Frame()
	if !tt.HasExactText("没有数据") || tt.HasExactText("甲") {
		t.Errorf("仅未知尾值应无命中显示空态: %v", tt.Texts())
	}
	// 面板已在前一步确定后关闭；此处不再 toggle，保持打开态断言外部同步。
	tftAssertAll(t, tt, false, false, "仅未知尾值")
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "仅未知尾值")
	// 点全选：选中全部可选树值，未知尾值保留在尾部且不勾选；全选 Checked；
	// 确定回调一次完整集 [先序已知..., 未知A, 未知B]，fv 更新，默认行全命中。
	tftClickAll(t, tt)
	tftAssertAll(t, tt, true, false, "未知尾值下全选")
	tfClickConfirm(t, tt)
	want := "dept|rd,fe,be,pm,design,未知A,未知B"
	if !slices.Equal(events, []string{want}) {
		t.Fatalf("未知尾值+全选确定回调=%v，want [%s]", events, want)
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	// 重开：草稿为 fv 完整已知+未知；全选 Checked（未知不计入三态）；Reset 清
	// 草稿（含未知尾值）、全选未选，确定提交空清除。
	tftOpen(t, tt)
	tftAssertAll(t, tt, true, false, "重开完整+未知")
	tfClickReset(t, tt)
	tftAssertAll(t, tt, false, false, "Reset 后")
	if sf := tfFocusedName(tt); sf != tftSelectAllLabel() {
		t.Errorf("Reset 后焦点应回全选行: %q", sf)
	}
	if len(events) != 1 {
		t.Fatalf("Reset 不应回调: %v", events)
	}
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{want, "dept|"}) {
		t.Fatalf("Reset 后确定应提交空数组: %v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
}

// TestTableFilterTreeDraftLifecycle：Reset 只清草稿不关闭/不回调/回焦全选行；
// 确定才应用并回调一次；Esc/外部点击丢弃草稿不回调、回焦漏斗；重开草稿来自
// 已应用值且树回到默认全展开。
func TestTableFilterTreeDraftLifecycle(t *testing.T) {
	t.Run("resetAndConfirm", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "前端组")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|fe"}) {
			t.Fatalf("准备：events=%v", events)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲", "丙", "丁", "戊"}, false)
		// 重开：fe 选中、研发中心半选、全选 Mixed；改选（取消 fe、选设计）后 Reset。
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, true, "重开 fe")
		tftRowCenterClick(t, tt, "前端组")
		tftRowCenterClick(t, tt, "设计")
		tftAssertAll(t, tt, false, true, "改选后")
		tfClickReset(t, tt)
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
			t.Error("Reset 不应关闭树筛选面板")
		}
		tftAssertAll(t, tt, false, false, "Reset 后")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "off", "前端组": "off", "后端组": "off", "产品部": "off", "设计": "off"}, "Reset 后")
		if f := tfFocusedName(tt); f != tftSelectAllLabel() {
			t.Errorf("Reset 后焦点应回全选行: %q", f)
		}
		if !slices.Equal(events, []string{"dept|fe"}) {
			t.Errorf("Reset 不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲", "丙", "丁", "戊"}, false)
		// 确定空草稿 → 提交空数组清除筛选，全部行恢复、漏斗失活。
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|fe", "dept|"}) {
			t.Fatalf("Reset 后确定应提交空数组: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, tfFilterLabel("部门")).Bounds) != 0 {
			t.Error("清除树筛选后漏斗应失活")
		}
	})

	t.Run("escAndOutsideDiscard", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		// 打开，选全选（草稿全选），Esc 关闭：丢弃草稿、不回调、回焦漏斗。
		tftOpen(t, tt)
		tftClickAll(t, tt)
		tftAssertAll(t, tt, true, false, "Esc 前全选")
		tfsClosePopup(tt)
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("Esc 应关闭树面板")
		}
		if !tt.Focused(funnel) {
			t.Errorf("Esc 后焦点应回漏斗: %q", tfFocusedName(tt))
		}
		if len(events) != 0 {
			t.Errorf("Esc 不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		// 重开：草稿来自已应用空 → 全选未选；折叠研发中心后点外部空白关闭 →
		// 丢弃草稿、不回调、回焦漏斗；重开查询/草稿仍空，树重新默认全展开。
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, false, "Esc 后重开")
		if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "前端组", "后端组", "产品部", "设计"}) {
			t.Errorf("重开应默认全展开: %v", got)
		}
		tftRowCenterClick(t, tt, "研发中心")
		tftClickSwitcher(t, tt, "研发中心", 0)
		if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "产品部", "设计"}) {
			t.Fatalf("折叠研发中心后应隐藏前端/后端: %v", got)
		}
		tftClickAll(t, tt)
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("点击外部应关闭树面板")
		}
		if !tt.Focused(funnel) {
			t.Errorf("外部点击关闭后焦点应回漏斗: %q", tfFocusedName(tt))
		}
		if len(events) != 0 {
			t.Errorf("外部点击不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, false, "外部关闭后重开")
		if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "前端组", "后端组", "产品部", "设计"}) {
			t.Errorf("外部关闭后重开应默认全展开: %v", got)
		}
	})
}

// TestTableFilterTreeKeyboardNavigationAndFocus：键盘/焦点契约：
// 初始焦点全选行；Tab 全选→树→重置→确定；全选行 Space/Enter/↓；树内 ↑↓/
// Home/End 只移可见行、Space/Enter 切换勾选、←/→ 只展收；折叠不落隐藏行；
// Esc 关闭回焦漏斗；树内子复选框不新增 Tab 停靠。
func TestTableFilterTreeKeyboardNavigationAndFocus(t *testing.T) {
	var events []string
	tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 480)
	defer tt.Close()
	funnel := tfFilterLabel("部门")
	tftOpen(t, tt)
	if f := tfFocusedName(tt); f != tftSelectAllLabel() {
		t.Fatalf("初始焦点应在全选行: %q", f)
	}
	// Tab 顺序：全选 → 树（单焦点站，RoleTree）→ 重置（草稿空时跳过）→ 确定。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tftTreeFocused(tt) {
		t.Fatalf("Tab 后焦点应在树（RoleTree）: focused=%q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("草稿空时从树 Tab 应跳过禁用重置到确定: %q", f)
	}
	// Shift+Tab 回树，再用 ↓ 在可见节点移动：研发→前端→后端→产品→设计。
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tftTreeFocused(tt) {
		t.Fatalf("Shift+Tab 应回树: %q", tfFocusedName(tt))
	}
	for _, want := range []string{"研发中心", "前端组", "后端组", "产品部", "设计"} {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{want}) {
			t.Fatalf("↓ 后选中行=%v，want [%s]", got, want)
		}
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"设计"}) {
		t.Errorf("End 应到末可见行设计: %v", got)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"研发中心"}) {
		t.Errorf("Home 应回首可见行研发中心: %v", got)
	}
	// Space 切换当前 active（研发中心）：勾父→整子树；不改展开/选中。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tftAssertAll(t, tt, false, true, "Space 研发中心")
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "Space 研发")
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"研发中心"}) {
		t.Errorf("Space 不应改变 active 选中行: %v", got)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tftAssertAll(t, tt, false, false, "Space 再按清研发")
	// ↓ 到前端组，Enter 切换勾选（整行语义，不展开、不关闭）；再 Space 取消。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "half", "前端组": "on", "后端组": "off", "产品部": "off", "设计": "off"}, "Enter 前端")
	tftAssertAll(t, tt, false, true, "Enter 前端")
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Error("Enter 在树行上应切换勾选而非关闭面板")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tftAssertAll(t, tt, false, false, "Space 取消前端")
	if len(events) != 0 {
		t.Fatalf("未确定前键盘勾选不应回调: %v", events)
	}
	// ←/→ 只展收：回研发中心（Home）后 Left 折叠；子行消失、焦点仍在可见父
	// 研发中心且其选中保持；Right 再展开。勾选状态跨折叠保持。
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "产品部", "设计"}) {
		t.Fatalf("Left 折叠研发中心后可见=%v", got)
	}
	if !tftRowFocused(tt, "研发中心") || !tftRowSelected(t, tt, "研发中心") {
		t.Errorf("折叠后焦点/选中应在可见父研发中心: focus=%q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if got := tftVisibleTreeItems(tt); len(got) != 5 {
		t.Fatalf("Right 应重新展开研发中心: %v", got)
	}
	// 焦点在子行时用指针折叠其父：隐藏行不得保持焦点，焦点回可见树容器，随后
	// ↓ 可在可见节点继续。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"前端组"}) {
		t.Fatalf("准备：↓ 应选中前端组: %v", got)
	}
	tftClickSwitcher(t, tt, "研发中心", 0)
	if got := tftVisibleTreeItems(tt); !slices.Equal(got, []string{"研发中心", "产品部", "设计"}) {
		t.Fatalf("指针折叠研发中心后可见=%v", got)
	}
	if tftRowFocused(tt, "前端组") {
		t.Error("折叠后隐藏的前端组不应仍处于 Focused")
	}
	if !tftTreeFocused(tt) && !tftRowFocused(tt, "研发中心") {
		t.Errorf("折叠隐藏焦点行后应回树容器/可见父，focused=%q", tfFocusedName(tt))
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"研发中心"}) {
		t.Errorf("折叠后 ↓ 应从可见首行继续: %v", got)
	}
	// Space 全选研发后 Tab：树（单停靠）→ 重置（现启用）→ 确定；Enter 确定提交
	// 完整树值集一次并回焦漏斗。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("草稿非空时从树 Tab 应在重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("Tab 应在确定: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
		t.Fatalf("键盘确定回调=%v", events)
	}
	if !tt.Focused(funnel) {
		t.Errorf("键盘确定后焦点应回漏斗: %q", tfFocusedName(tt))
	}
	// 重开：全选行进入焦点；全选行 Space 切换全部（不清空? 现 applied=rd,fe,be
	// 仅有部分，非全选 → Space 选中全部 5 值）；再按 Space 清空全部；Enter 在
	// 全选行同样切换；Down 从全选行进树。
	tftOpen(t, tt)
	if f := tfFocusedName(tt); f != tftSelectAllLabel() {
		t.Fatalf("重开焦点应在全选行: %q", f)
	}
	tftAssertAll(t, tt, false, true, "重开 rd 子树")
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tftAssertAll(t, tt, true, false, "全选行 Space 全选")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tftAssertAll(t, tt, false, false, "全选行 Enter 全不选")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"研发中心"}) {
		t.Errorf("全选行 ↓ 进树后应可选首行: %v", got)
	}
	// Esc 从树关闭并回焦漏斗。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok || !tt.Focused(funnel) {
		t.Error("Esc 应关闭树面板并回焦漏斗")
	}
}

func tftRowSelected(t *testing.T, tt *ui.Tester, name string) bool {
	t.Helper()
	a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, name)
	return ok && a.Selected
}

// TestTableFilterTreeFilteringANDAndCallbacks：树列与扁平列混合：树列内多个
// 选中 Value（父+后代）按 OR 传给 OnFilter（每个值都调用），列间 AND 正确；
// 每次确定 OnFilterChange 只回调一次、实参为完整树值集；非树列仍是旧扁平面板。
func TestTableFilterTreeFilteringANDAndCallbacks(t *testing.T) {
	var events []string
	deptSeen := map[string]bool{}
	dept := ant.TableColumn{
		Title: "部门", ID: "dept", Width: 140, FilterMode: ant.TableFilterModeTree, Filters: tftFilters(),
		OnFilter: func(v string, row []string) bool { deptSeen[v] = true; return row[1] == v },
		OnFilterChange: func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		},
	}
	st := ant.TableColumn{
		Title: "状态", ID: "st", Width: 100,
		Filters:  []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}},
		OnFilter: func(v string, row []string) bool { return row[2] == v },
		OnFilterChange: func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		},
	}
	cols := []ant.TableColumn{{Title: "姓名", Width: 80}, dept, st}
	rows := [][]string{{"甲", "rd", "启用"}, {"乙", "fe", "启用"}, {"丙", "be", "停用"}, {"丁", "pm", "启用"}, {"戊", "design", "停用"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 640, 440)
	defer tt.Close()

	// 树列：选父研发中心 → 完整值 rd,fe,be 与三行 OR；默认按 row[1] 命中。
	tftOpen(t, tt)
	tftRowCenterClick(t, tt, "研发中心")
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
		t.Fatalf("树列确定应一次回调完整树值集: %v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfHasRow(t, tt, []string{"丁", "戊"}, false)
	for _, v := range []string{"rd", "fe", "be"} {
		if !deptSeen[v] {
			t.Errorf("OnFilter 应收到树完整集中的 %q", v)
		}
	}
	if deptSeen["pm"] || deptSeen["design"] {
		t.Errorf("未选中的 pm/design 不应传给 OnFilter: %v", deptSeen)
	}
	// 状态列（无 mode）仍旧扁平面板：无树/全选；选启用 → 与树列 AND 只剩甲/乙。
	tfOpenFilter(t, tt, tfFilterLabel("状态"))
	if tfsRoleCount(tt, ui.RoleTree) != 0 || tfsRoleCount(tt, ui.RoleTreeItem) != 0 {
		t.Error("状态扁平列不应出现树节点")
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, tftSelectAllLabel()); ok {
		t.Error("状态扁平列不应出现树全选行")
	}
	tfClick(t, tt, "启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|rd,fe,be", "st|启用"}) {
		t.Fatalf("两列事件顺序/次数=%v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	tfHasRow(t, tt, []string{"丙", "丁", "戊"}, false)
}

// TestTableFilterTreePagingSortResetAndEmpty：树形筛选与分页/排序/表格空态：
// 确定后当前页归 1 且不触发 OnPageChange、排序态保持、分页按命中总数；无命中
// 显示 TableEmpty、漏斗保持激活；清空恢复全部。
func TestTableFilterTreePagingSortResetAndEmpty(t *testing.T) {
	t.Run("pagingSortReset", func(t *testing.T) {
		page := ui.NewSignal(1)
		var pageEvents, events []string
		dept := ant.TableColumn{
			Title: "部门", ID: "dept", Width: 140, FilterMode: ant.TableFilterModeTree, Filters: tftFilters(),
			OnFilter: func(v string, row []string) bool { return row[0] == v },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			},
		}
		cols := []ant.TableColumn{dept, {Title: "姓名", Width: 80}, {Title: "分数", Width: 80, Sortable: true}}
		rows := [][]string{{"rd", "甲", "90"}, {"fe", "乙", "70"}, {"be", "丙", "80"}, {"pm", "丁", "95"}, {"design", "戊", "60"}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page),
				ant.TableOnPageChange(func(p int) { pageEvents = append(pageEvents, fmt.Sprint(p)) }))
		}, 640, 440)
		defer tt.Close()
		if err := tt.Click("3"); err != nil {
			t.Fatalf("翻到第 3 页失败: %v", err)
		}
		tt.Frame()
		if page.Peek() != 3 {
			t.Fatalf("准备：page=%d want 3", page.Peek())
		}
		tfClick(t, tt, "分数")
		tt.Frame()
		tfClick(t, tt, "分数")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortDescending {
			t.Fatalf("准备：分数应降序: %v", got)
		}
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "研发中心")
		tfClickConfirm(t, tt)
		if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"3"}) {
			t.Errorf("树筛选确定后应归页 1 且不触发 OnPageChange: page=%d events=%v", page.Peek(), pageEvents)
		}
		if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
			t.Errorf("回调=%v", events)
		}
		// 命中 rd/fe/be 三行，排序降序为 甲90→丙80→乙70；pageSize=2 时第 1 页
		// 只显示前两行 甲/丙，乙在第 2 页。
		tfHasRow(t, tt, []string{"甲", "丙"}, true)
		tfHasRow(t, tt, []string{"乙", "丁", "戊"}, false)
		tfHasRow(t, tt, []string{"丁", "戊"}, false)
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortDescending {
			t.Errorf("筛选后排序态应保持降序: %v", got)
		}
		if !tfsOrder(tt, "甲", "丙") {
			t.Errorf("首两行应为 甲90→丙80: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "2"); !ok {
			t.Error("命中 3 行/pageSize2 后应有第 2 页")
		}
	})

	t.Run("emptyState", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() {
			ant.Table(tftCols(&events), [][]string{{"rd", "甲"}, {"fe", "乙"}}, ant.TableEmpty("没有数据"))
		}, 600, 440)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		tftOpen(t, tt)
		// 选产品部（pm+design）但 rows 中无这两值 → 空态；漏斗仍激活。
		tftRowCenterClick(t, tt, "产品部")
		tfClickConfirm(t, tt)
		if !tt.HasExactText("没有数据") || tt.HasExactText("甲") || tt.HasExactText("乙") {
			t.Errorf("树筛选无命中应显示表格空态且无行: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|pm,design"}) {
			t.Errorf("空态筛选回调=%v", events)
		}
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, funnel).Bounds) == 0 {
			t.Error("无命中但树筛选值非空，漏斗应保持激活")
		}
		// 清空：重开草稿来自已应用（产品子树 → 全选 Mixed），Reset+确定提交空数组
		// 恢复全部行/漏斗失活。
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, true, "空态重开产品子树")
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("没有数据") {
			t.Errorf("清空树筛选后应恢复全部行: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|pm,design", "dept|"}) {
			t.Errorf("清空回调=%v", events)
		}
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, funnel).Bounds) != 0 {
			t.Error("清空树筛选后漏斗应失活")
		}
	})
}

// TestTableFilterTreeCustomAndDefaultOnFilter：OnFilter 对每个完整树值调用：
// 自定义 OnFilter 可处理父/Group Value 映射到行（如父值匹配整组行）；默认
// OnFilter 精确比较单元格与每个选中 Value，不自动推断父值。确认回调仍一次。
func TestTableFilterTreeCustomAndDefaultOnFilter(t *testing.T) {
	t.Run("customParentMapping", func(t *testing.T) {
		labels := map[string]string{"rd": "研发中心", "fe": "前端组", "be": "后端组", "pm": "产品部", "design": "设计"}
		var events []string
		seen := map[string]int{}
		cols := []ant.TableColumn{
			{Title: "部门", ID: "dept", Width: 160, FilterMode: ant.TableFilterModeTree, Filters: tftFilters(),
				OnFilter: func(v string, row []string) bool { seen[v]++; return row[1] == labels[v] },
				OnFilterChange: func(id string, vals []string) {
					events = append(events, id+"|"+strings.Join(vals, ","))
				}},
			{Title: "姓名", Width: 100},
		}
		rows := [][]string{{"甲", "研发中心"}, {"乙", "前端组"}, {"丙", "后端组"}, {"丁", "产品部"}, {"戊", "设计"}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 600, 440)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "研发中心")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
			t.Fatalf("回调=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
		tfHasRow(t, tt, []string{"丁", "戊"}, false)
		for _, v := range []string{"rd", "fe", "be"} {
			if seen[v] == 0 {
				t.Errorf("自定义 OnFilter 未收到树完整集 Value %q", v)
			}
		}
		if seen["pm"] != 0 || seen["design"] != 0 {
			t.Errorf("未选 Value 被传入 OnFilter: %v", seen)
		}
	})

	t.Run("defaultExactValues", func(t *testing.T) {
		var events []string
		c := tftCol(&events)
		c.OnFilter = nil // 默认：row[0] 精确等于每个选中 Value
		tt := tfNewTester(func() { ant.Table([]ant.TableColumn{c, {Title: "姓名", Width: 100}}, tftRows()) }, 600, 440)
		defer tt.Close()
		tftOpen(t, tt)
		tftRowCenterClick(t, tt, "研发中心")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
			t.Fatalf("回调=%v", events)
		}
		// 三个选中值 rd/fe/be 分别精确命中三行；未选 pm/design 行排除。
		tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
		tfHasRow(t, tt, []string{"丁", "戊"}, false)
	})
}

func tftLongFilters() []ant.TableFilterItem {
	chain := ant.TableFilterItem{Label: "层4", Value: "d4"}
	for i := 3; i >= 0; i-- {
		chain = ant.TableFilterItem{Label: fmt.Sprintf("层%d", i), Value: fmt.Sprintf("d%d", i), Children: []ant.TableFilterItem{chain}}
	}
	leaves := make([]ant.TableFilterItem, 0, 16)
	for i := 1; i <= 16; i++ {
		leaves = append(leaves, ant.TableFilterItem{Label: fmt.Sprintf("项%02d", i), Value: fmt.Sprintf("p%02d", i)})
	}
	return []ant.TableFilterItem{chain, {Label: "批量", Value: "batch", Children: leaves}}
}

// TestTableFilterTreeLongDeepScrollAndNarrow：长树/深层缩进在 320 窄窗内：
// 面板不越窗、树区限高内部滚动（末项初始在滚动区外，滚轮后可见可点）；深层
// 节点缩进递增且可展开/选择；点击末项后提交其单值。
func TestTableFilterTreeLongDeepScrollAndNarrow(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, FilterMode: ant.TableFilterModeTree, Filters: tftLongFilters(),
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
		{Title: "姓名", Width: 100},
	}
	rows := [][]string{{"d0", "甲"}, {"p16", "乙"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			ant.Table(cols, rows)
		})
	}, 320, 460)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()
	funnel := tfOpenFilter(t, tt, tfFilterLabel("部门"))
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	tfWithin(t, popup.Bounds, 320, 460, "窄窗树筛选面板")
	// 树面板需要至少 224 宽容纳层级缩进；320 窄窗下右缘对齐漏斗会被钳到窗口
	// 左边距，但面板仍完整覆盖漏斗且不越窗（PopoverBase 既有钳位）。
	if popup.Bounds.X > funnel.Bounds.X || popup.Bounds.X+popup.Bounds.W < funnel.Bounds.X+funnel.Bounds.W {
		t.Errorf("窄窗树面板应覆盖漏斗: popup=%+v funnel=%+v", popup.Bounds, funnel.Bounds)
	}
	if f := tfFocusedName(tt); f != tftSelectAllLabel() {
		t.Errorf("窄窗打开初始焦点应在全选行: %q", f)
	}
	// 深层缩进：RoleTreeItem 行 bounds 同 X，缩进体现在行内复选框/标题位置。
	// 用层0..层4 的复选框几何（行内 depth*24 + 28）验证每层缩进递增，并在真实
	// 缩进位置断言静止态 face 像素；所有 22 个可选节点默认展开。
	if len(tftVisibleTreeItems(tt)) != 22 {
		t.Errorf("默认全展开应可见 22 个树项: %d", len(tftVisibleTreeItems(tt)))
	}
	rect0 := tcbCheckRect(tcbRow(t, tt, "层0"), 0)
	rect4 := tcbCheckRect(tcbRow(t, tt, "层4"), 4)
	if got := rect4.X - rect0.X; got != 4*24 {
		t.Errorf("深层缩进：层4 复选框相对层0 应右移 %d，实际 %.1f（层0=%+v 层4=%+v）", 4*24, got, rect0, rect4)
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, rect0, "off")
	tcbAssertFace(t, tt, rect4, "off")
	// 长树内部滚动：末项项16 初始在滚动视口外（被裁成 0 几何或越出 popup）；
	// 在树区滚轮后变为可见并可点击。
	lastBefore := tcbRow(t, tt, "项16")
	if lastBefore.W > 0 && lastBefore.H > 0 && lastBefore.Y+lastBefore.H <= popup.Bounds.Y+popup.Bounds.H-30 {
		t.Fatalf("项16 初始应在内部滚动区外（未滚动不应可见）: %+v popup=%+v", lastBefore, popup.Bounds)
	}
	tt.Scroll(ui.Point{X: popup.Bounds.X + popup.Bounds.W/2, Y: popup.Bounds.Y + 100}, 0, 400)
	tt.Frame()
	tt.Frame()
	last := tcbRow(t, tt, "项16")
	if last.W <= 0 || last.H <= 0 || last.Y < popup.Bounds.Y || last.Y+last.H > popup.Bounds.Y+popup.Bounds.H {
		t.Fatalf("滚动后项16 应在可见滚动区内: %+v popup=%+v", last, popup.Bounds)
	}
	tftRowCenterClick(t, tt, "项16")
	tftAssertAll(t, tt, false, true, "只选项16")
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|p16"}) {
		t.Fatalf("窄窗长树选择项16确定回调=%v", events)
	}
}

// tftLongNarrowTester 构造 320×460 窄窗下的 22 节点长树（5 层深链 + 16 叶）
// 表，供键盘自动 reveal 回归复用。
func tftLongNarrowTester(t *testing.T, events *[]string) *ui.Tester {
	t.Helper()
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, FilterMode: ant.TableFilterModeTree, Filters: tftLongFilters(),
			OnFilterChange: func(id string, vals []string) {
				if events != nil {
					*events = append(*events, id+"|"+strings.Join(vals, ","))
				}
			}},
		{Title: "姓名", Width: 100},
	}
	rows := [][]string{{"d0", "甲"}, {"p16", "乙"}}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(style.Width(style.Fill), style.Padding(16)).Children(func() {
			ant.Table(cols, rows)
		})
	}, 320, 460)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

func tftRectIntersect(a, b ui.Rect) ui.Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// tftTreeViewport 返回实际树视口：优先 RoleScroll（树区 ScrollView）的 bounds，
// 并与 popup 求交，确保断言的是弹层内可见区域而非整页。
func tftTreeViewport(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	tree := tfMustAccess(t, tt, ui.RoleTree, "")
	view := tree.Bounds
	if scroll, ok := tt.AccessByRole(ui.RoleScroll, ""); ok && scroll.Bounds.W > 0 && scroll.Bounds.H > 0 {
		view = scroll.Bounds
	}
	got := tftRectIntersect(view, popup.Bounds)
	if got.W <= 0 || got.H <= 0 {
		t.Fatalf("树视口无可见几何: tree=%+v popup=%+v", tree.Bounds, popup.Bounds)
	}
	return got
}

// tftRowVisibleInTree 断言活动行的真实 Access bounds 非零，且完整落在树区/弹层
// 可见交点内；返回实际行矩形（供焦点环/复选框像素断言复用）。
func tftRowVisibleInTree(t *testing.T, tt *ui.Tester, name, what string) ui.Rect {
	t.Helper()
	row := tcbRow(t, tt, name)
	view := tftTreeViewport(t, tt)
	if row.W <= 0 || row.H <= 0 {
		t.Errorf("%s: 行 %q 应有非零可见几何，实际 %+v（树视口=%+v）", what, name, row, view)
		return row
	}
	if row.X < view.X-0.5 || row.Y < view.Y-0.5 ||
		row.X+row.W > view.X+view.W+0.5 || row.Y+row.H > view.Y+view.H+0.5 {
		t.Errorf("%s: 行 %q 未完整落在树视口/popup 内: row=%+v view=%+v", what, name, row, view)
	}
	return row
}

// tftAssertLongActive 断言当前活动/选中行唯一且为 want，并且为树视口内可见的
// 非零几何行；返回该行矩形。
func tftAssertLongActive(t *testing.T, tt *ui.Tester, want, what string) ui.Rect {
	t.Helper()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{want}) {
		t.Fatalf("%s: 活动/选中行=%v，want [%s]", what, got, want)
	}
	return tftRowVisibleInTree(t, tt, want, what)
}

// tftAssertActiveRing 断言活动行周围有 Tree 键盘焦点环像素（亮色 ring token）；
// 行位于视口底部时只统计图像内可见的环像素。
func tftAssertActiveRing(t *testing.T, tt *ui.Tester, row ui.Rect, what string) {
	t.Helper()
	region := ui.Rect{X: row.X, Y: row.Y - 6, W: row.W, H: row.H + 12}
	if n := tftCountPixels(tt.Image(), region, 0x91caff); n == 0 {
		t.Errorf("%s: 活动行 %+v 周围未找到焦点环像素（region=%+v）", what, row, region)
	}
}

// TestTableFilterTreeLongTreeKeyboardReveal 回归 R21-02：22 节点限高滚动长树，
// Tab 进树后键盘移动活动行必须自动滚入树视口/popup；End/Home/连续 ↓↑/折叠后
// 均可看到活动行（非零几何且在视口内）并保留焦点环；Space/Enter 勾选末项并
// 确定过滤正确；滚轮仍可独立滚动且不改变选中。
func TestTableFilterTreeLongTreeKeyboardReveal(t *testing.T) {
	t.Run("endSpaceEnterAndConfirm", func(t *testing.T) {
		var events []string
		tt := tftLongNarrowTester(t, &events)
		defer tt.Close()
		tftOpen(t, tt)
		view := tftTreeViewport(t, tt)
		before := tcbRow(t, tt, "项16")
		if before.W > 0 && before.H > 0 && before.Y >= view.Y-0.5 && before.Y+before.H <= view.Y+view.H+0.5 {
			t.Fatalf("准备：项16 初始应在滚动区外，实际 %+v view=%+v", before, view)
		}
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tftTreeFocused(tt) {
			t.Fatalf("Tab 后应聚焦树: %q", tfFocusedName(tt))
		}
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		tt.Frame()
		tt.Advance(220 * time.Millisecond)
		tt.Frame()
		row := tftAssertLongActive(t, tt, "项16", "End 后")
		if !tftRowFocused(tt, "项16") && !tftTreeFocused(tt) {
			t.Errorf("End 后活动行/树应持有焦点: rowFocused=%v treeFocused=%v",
				tftRowFocused(tt, "项16"), tftTreeFocused(tt))
		}
		tftAssertActiveRing(t, tt, row, "End 后")
		t.Logf("End 后活动行 项16=%+v 树视口=%+v", row, view)
		// Space 勾选末项：真实可见复选框在缩进深度 1 的位置变为 on。
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		tt.Frame()
		tftAssertAll(t, tt, false, true, "Space 勾选项16")
		box := tcbCheckRect(row, 1)
		tcbRest(tt)
		tcbAssertFace(t, tt, box, "on")
		// Enter 取消，Space 再勾选；活动行保持可见且仍是 项16。
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Frame()
		tftAssertAll(t, tt, false, false, "Enter 取消项16")
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		tt.Frame()
		tftAssertAll(t, tt, false, true, "Space 再勾选项16")
		row2 := tftAssertLongActive(t, tt, "项16", "勾选后")
		if row2.Y < view.Y-0.5 || row2.Y+row2.H > view.Y+view.H+0.5 {
			t.Errorf("勾选后活动行应仍可见: row=%+v view=%+v", row2, view)
		}
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|p16"}) {
			t.Fatalf("键盘勾选项16 确定回调=%v，want [dept|p16]", events)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲"}, false)
	})

	t.Run("continuousDownUpHomeWheelAndCollapse", func(t *testing.T) {
		var events []string
		tt := tftLongNarrowTester(t, &events)
		defer tt.Close()
		tftOpen(t, tt)
		view := tftTreeViewport(t, tt)
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		tt.Frame()
		top := tftAssertLongActive(t, tt, "层0", "Home 首行")
		if top.Y-view.Y > 1.5 {
			t.Errorf("Home 应把首行滚到树视口顶部: row=%+v view=%+v", top, view)
		}
		names := []string{"层0", "层1", "层2", "层3", "层4", "批量"}
		for i := 1; i <= 16; i++ {
			names = append(names, fmt.Sprintf("项%02d", i))
		}
		if len(names) != 22 {
			t.Fatalf("测试数据长树应为 22 节点: %d", len(names))
		}
		// 连续 21 次 ↓：每次活动行都必须非零几何且完整滚入视口；最后到 项16。
		for i := 1; i < len(names); i++ {
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			tt.Frame()
			tftAssertLongActive(t, tt, names[i], "连续↓到 "+names[i])
		}
		bottom := tftRowVisibleInTree(t, tt, "项16", "连续↓末项")
		tftAssertActiveRing(t, tt, bottom, "连续↓末项")
		t.Logf("连续21次↓后 项16=%+v 树视口=%+v", bottom, view)
		// ↑ 逐步回退：到视口上缘外时自动向上滚。
		for i := len(names) - 2; i >= len(names)-11; i-- {
			tt.Key(0, ui.KeyUp)
			tt.Frame()
			tt.Frame()
			tftAssertLongActive(t, tt, names[i], "连续↑到 "+names[i])
		}
		// Home 回滚到首行顶部。
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		tt.Frame()
		top = tftAssertLongActive(t, tt, "层0", "↑ 后 Home")
		if top.Y-view.Y > 1.5 {
			t.Errorf("Home 应把首行滚回树视口顶部: row=%+v view=%+v", top, view)
		}
		// 滚轮独立工作：向下能到末项，向上能回首行；不改变当前选中行。
		point := ui.Point{X: view.X + view.W/2, Y: view.Y + min(view.H/2, 40)}
		tt.Scroll(point, 0, 400)
		tt.Frame()
		tt.Frame()
		tftRowVisibleInTree(t, tt, "项16", "滚轮向下末项")
		if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"层0"}) {
			t.Errorf("滚轮不应改变选中行: %v", got)
		}
		tt.Scroll(point, 0, -400)
		tt.Frame()
		tt.Frame()
		first := tftRowVisibleInTree(t, tt, "层0", "滚轮向上首行")
		if first.Y-view.Y > 1.5 {
			t.Errorf("滚轮向上应回到首行顶部: row=%+v view=%+v", first, view)
		}
		// 折叠层0后活动行/焦点仍可见；↓ 进入新的可见后继（批量）。
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		tt.Frame()
		if got := tftVisibleTreeItems(tt); len(got) != 18 {
			t.Fatalf("Left 折叠层0 后可见节点应 18 个: %v", got)
		}
		tftAssertLongActive(t, tt, "层0", "Left 折叠层0")
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Frame()
		tftAssertLongActive(t, tt, "批量", "折叠后↓")
		// 再 Home 回首可见行，Right 展开后 ↓ 进入层1，均可见。
		tt.Key(0, ui.KeyHome)
		tt.Frame()
		tt.Frame()
		tftAssertLongActive(t, tt, "层0", "折叠后 Home")
		tt.Key(0, ui.KeyRight)
		tt.Frame()
		tt.Frame()
		if got := tftVisibleTreeItems(tt); len(got) != 22 {
			t.Fatalf("Right 重新展开层0 后可见节点应 22 个: %v", got)
		}
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Frame()
		tftAssertLongActive(t, tt, "层1", "Right 后↓")
		if len(events) != 0 {
			t.Errorf("未确定前键盘/滚轮操作不应回调: %v", events)
		}
	})
}

// TestTableFilterTreeRTLBuildAndRuntime：构建期 RTL 与运行时 SetDirection：
// 面板/全选/树在 RTL 下仍可操作（全选、点行、提交完整集），运行时切换方向后
// 打开/操作树筛选不丢节点、回调与行结果正确。
func TestTableFilterTreeRTLBuildAndRuntime(t *testing.T) {
	t.Run("buildRTL", func(t *testing.T) {
		var events []string
		tt := rtlNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 440)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		tftOpen(t, tt)
		popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
		if popup.Bounds.W <= 0 || popup.Bounds.X < 0 || popup.Bounds.X+popup.Bounds.W > 600 || popup.Bounds.Y+popup.Bounds.H > 440 {
			t.Errorf("RTL 树面板应有窗内几何: %+v", popup.Bounds)
		}
		if f := tfFocusedName(tt); f != tftSelectAllLabel() {
			t.Errorf("RTL 初始焦点应在全选行: %q", f)
		}
		if len(tftVisibleTreeItems(tt)) != 5 {
			t.Fatalf("RTL 默认展开树项=%v", tftVisibleTreeItems(tt))
		}
		tftRowCenterClick(t, tt, "前端组")
		tftAssertAll(t, tt, false, true, "RTL 选前端组")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|fe"}) {
			t.Fatalf("RTL 回调=%v", events)
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲", "丙", "丁", "戊"}, false)
		tftOpen(t, tt)
		tftAssertAll(t, tt, false, true, "RTL 重开")
		tfsClosePopup(tt)
		if !tt.Focused(funnel) {
			t.Error("RTL Esc 后焦点应回漏斗")
		}
	})

	t.Run("runtimeDirectionSwitch", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows()) }, 600, 440)
		defer tt.Close()
		tftOpen(t, tt)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
			t.Fatal("运行时切 RTL 后树仍应可访问")
		}
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, tftSelectAllLabel()); !ok {
			t.Fatal("运行时切 RTL 后全选行仍应可访问")
		}
		tftRowCenterClick(t, tt, "研发中心")
		tftAssertAll(t, tt, false, true, "运行时 RTL 选研发")
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
			t.Fatalf("RTL→LTR 运行时切换后提交=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
		tfHasRow(t, tt, []string{"丁", "戊"}, false)
	})
}

// TestTableFilterTreeDarkCompactAndDynamicRebuild：暗色主题、紧凑档 TableSize
// (Small) 下树面板可打开/全选/选择/确定；整表置于 ui.Dynamic 中在旧菜单与树
// （并切到局部暗色主题）间整重建：关闭后重建、重开草稿来自已应用、无残留
// 旧节点/焦点；未启用时零额外全选/树节点由回退测试锁定。
func TestTableFilterTreeDarkCompactAndDynamicRebuild(t *testing.T) {
	t.Run("darkTheme", func(t *testing.T) {
		var events []string
		tt := ui.NewTester(func() {
			ant.Apply(ant.Dark())
			ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
				ant.Table(tftCols(&events), tftRows())
			})
		}, 600, 480)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		tftOpen(t, tt)
		if f := tfFocusedName(tt); f != tftSelectAllLabel() {
			t.Errorf("暗色初始焦点应在全选行: %q", f)
		}
		if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
			t.Error("暗色下应有 RoleTree")
		}
		tftRowCenterClick(t, tt, "研发中心")
		tftAssertAll(t, tt, false, true, "暗色选研发")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be"}) {
			t.Fatalf("暗色回调=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	})

	t.Run("compactSize", func(t *testing.T) {
		var events []string
		tt := tfNewTester(func() { ant.Table(tftCols(&events), tftRows(), ant.TableSize(ant.Small)) }, 600, 440)
		defer tt.Close()
		tftOpen(t, tt)
		popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
		if popup.Bounds.W <= 0 || popup.Bounds.H <= 0 || popup.Bounds.X+popup.Bounds.W > 600 || popup.Bounds.Y+popup.Bounds.H > 440 {
			t.Errorf("紧凑档树面板几何异常: %+v", popup.Bounds)
		}
		if f := tfFocusedName(tt); f != tftSelectAllLabel() {
			t.Errorf("紧凑档初始焦点应在全选行: %q", f)
		}
		tftClickAll(t, tt)
		tftAssertAll(t, tt, true, false, "紧凑档全选")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd,fe,be,pm,design"}) {
			t.Fatalf("紧凑档回调=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	})

	t.Run("dynamicRebuildAndTheme", func(t *testing.T) {
		var events []string
		phase := ui.NewSignal(0)
		// 整重建会重建 Table 实例；筛选值用外部受控 fv 持有，跨重建/跨主题
		// 保留已应用值，并验证受控父键在树重建后仍归一为完整子树。
		fv := ui.NewSignalFunc([]string(nil), slices.Equal)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
				ui.Dynamic(func() {
					m := phase.Get()
					cols := tftCols(&events)
					if m == 0 {
						cols[0].FilterMode = ant.TableFilterModeMenu
					}
					cols[0].FilteredValues = func() []string { return fv.Get() }
					cols[0].OnFilterChange = func(id string, vals []string) {
						events = append(events, id+"|"+strings.Join(vals, ","))
						fv.Set(vals)
					}
					if m == 2 {
						ant.Sub(ant.Dark()).Children(func() { ant.Table(cols, tftRows()) })
						return
					}
					ant.Table(cols, tftRows())
				})
			})
		}, 600, 480)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		defer tt.Close()
		// phase 0：Menu + Children 完全忽略（旧扁平面板）。
		tftOpen(t, tt)
		if tfsRoleCount(tt, ui.RoleTree) != 0 {
			t.Fatal("Dynamic phase 0 菜单模式不应有树")
		}
		tfsSearchRequireOptions(t, tt, "研发中心", "产品部")
		tfClick(t, tt, "研发中心")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd"}) {
			t.Fatalf("Dynamic phase 0 旧菜单回调=%v", events)
		}
		// 整重建切换到树模式 phase 1：受控已应用 [rd] 归一为 rd+fe+be，草稿
		// 研发中心全选、产品未选。
		phase.Set(1)
		tt.Frame()
		tt.Frame()
		tftOpen(t, tt)
		if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
			t.Fatal("Dynamic phase 1 重建后应出现树")
		}
		tftAssertAll(t, tt, false, true, "动态重建后草稿来自已应用 rd 子树")
		tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "off", "设计": "off"}, "动态重建")
		tftClickAll(t, tt)
		tftAssertAll(t, tt, true, false, "动态重建全选")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd", "dept|rd,fe,be,pm,design"}) {
			t.Fatalf("动态重建后树全选回调=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
		// 整重建切换到局部暗色主题 phase 2（仍树模式）：受控完整集跨重建保留，
		// 重开草稿完整集，全选 Checked；Reset+确定提交空清除。
		phase.Set(2)
		tt.Frame()
		tt.Frame()
		tftOpen(t, tt)
		if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
			t.Fatal("Dynamic 暗色整重建后应仍可打开树")
		}
		tftAssertAll(t, tt, true, false, "暗色重建重开全选")
		tfClickReset(t, tt)
		tftAssertAll(t, tt, false, false, "暗色重建 Reset")
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|rd", "dept|rd,fe,be,pm,design", "dept|"}) {
			t.Fatalf("暗色重建后清空回调=%v", events)
		}
		tfHasRow(t, tt, []string{"甲", "乙", "丙", "丁", "戊"}, true)
	})
}

// TestTableFilterTreeVisualHoverSelectedFocusRing：树面板内既有 TreeCheckable
// 视觉状态（未选 hover 描边→主色、全选 hover 填充→AccentHover、全选行三态
// 绘制）与焦点环/行选中胶囊在面板内保持：键盘 Tab 入树后焦点环只围 active
// 行；↓ 选中行出现选中胶囊底；移出 hover 恢复。
func TestTableFilterTreeVisualHoverSelectedFocusRing(t *testing.T) {
	tt := tfNewTester(func() { ant.Table(tftCols(nil), tftRows()) }, 600, 480)
	defer tt.Close()
	tftOpen(t, tt)
	tcbRest(tt)
	all := tftAll(t, tt)
	allFace := ui.Rect{X: all.Bounds.X + 12, Y: all.Bounds.Y + 8, W: 16, H: 16}
	tcbAssertFace(t, tt, allFace, "off")
	beRect := tcbCheckRect(tcbRow(t, tt, "后端组"), 1)
	// 未选节点方块 hover：描边变 colorPrimary；移出回 colorBorder。
	tt.MoveTo(beRect.Center())
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tcbReplay(tt)
	if got := tcbFacePx(tt, beRect, 0, 7); got != tcbAccent {
		t.Errorf("树节点未选方块 hover 描边=%06x，want colorPrimary %06x", got, tcbAccent)
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, beRect, "off")
	// 未聚焦树时无 active 行焦点环；Tab 入树后焦点环出现在 active 行周围。
	row := tcbRow(t, tt, "研发中心")
	ringRegion := ui.Rect{X: row.X, Y: row.Y - 6, W: row.W, H: row.H + 12}
	const (
		ring       = uint32(0x91caff)
		selectedBg = uint32(0xe6f4ff)
	)
	if n := tftCountPixels(tt.Image(), ringRegion, ring); n != 0 {
		t.Errorf("树未聚焦时不应有树行焦点环（found %d px）", n)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tftTreeFocused(tt) {
		t.Fatalf("Tab 后应聚焦树")
	}
	if n := tftCountPixels(tt.Image(), ringRegion, ring); n == 0 {
		t.Error("Tab 入树后 active 行周围应出现焦点环像素")
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Advance(300 * time.Millisecond) // 等选中胶囊底色过渡到 SelectionBg
	tt.Frame()
	if got := tftSelectedTreeItems(tt); !slices.Equal(got, []string{"研发中心"}) {
		t.Fatalf("↓ 后应选中研发中心: %v", got)
	}
	if n := tftCountPixels(tt.Image(), ringRegion, selectedBg); n == 0 {
		t.Error("↓ 选中行标题胶囊应出现 SelectionBg 选中底")
	}
	// 点全选 → 全选行三态绘制为 on；已全选节点方块 hover 填充 accentHover，移出
	// 恢复主色实底。全选后所有节点 on。
	tftClickAll(t, tt)
	tcbRest(tt)
	tcbAssertFace(t, tt, allFace, "on")
	tftAssertBaseFaces(t, tt, map[string]string{"研发中心": "on", "前端组": "on", "后端组": "on", "产品部": "on", "设计": "on"}, "全选视觉")
	rdRect := tcbCheckRect(tcbRow(t, tt, "研发中心"), 0)
	tt.MoveTo(rdRect.Center())
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tcbReplay(tt)
	if got := tcbFacePx(tt, rdRect, 1, 7); got != tcbAccentHover {
		t.Errorf("树节点全选方块 hover 填充=%06x，want accentHover %06x", got, tcbAccentHover)
	}
	tcbRest(tt)
	tcbAssertFace(t, tt, rdRect, "on")
}

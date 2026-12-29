package ant_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// tfsSearchText / tfsSearchNoMatches 复用现有通用 Locale 字段（不新增 Locale）。
func tfsSearchText() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.Search })
}

func tfsSearchNoMatches() string {
	return tfLocaleVal(func(l ant.Locale) string { return l.NoMatches })
}

// tfsSearchLabel 是启用搜索列的输入框读屏名：Locale.Search + 空格 + 列标题。
func tfsSearchLabel(col string) string { return tfsSearchText() + " " + col }

func tfsSearchStdCols(single bool) []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, FilterSingle: single, FilterSearch: true,
			Filters: []ant.TableFilterItem{
				{Label: "研发 Research", Value: "研发"},
				{Label: "产品 Product", Value: "产品"},
				{Label: "测试 QA", Value: "测试"},
			},
			OnFilter: func(v string, row []string) bool { return row[0] == v }},
		{Title: "姓名", Width: 120},
	}
}

func tfsSearchStdRows() [][]string {
	return [][]string{{"研发", "甲"}, {"产品", "乙"}, {"测试", "丙"}}
}

// tfsSearchType 在已聚焦的搜索框输入并稳定两帧（动态可见列表重建完成）。
func tfsSearchType(tt *ui.Tester, s string) {
	tt.Type(s)
	tt.Frame()
	tt.Frame()
}

// tfsSearchClear 从已聚焦的搜索框末尾逐字退格 n 次并稳定两帧。
func tfsSearchClear(t *testing.T, tt *ui.Tester, n int) {
	t.Helper()
	for range n {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	tt.Frame()
}

// tfsSearchOptions 返回当前无障碍树中筛选项（CheckBox 或 Radio）的名字。
func tfsSearchOptions(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleCheckBox || a.Role == ui.RoleRadio {
			out = append(out, a.Name)
		}
	}
	return out
}

func tfsSearchRequireOptions(t *testing.T, tt *ui.Tester, want ...string) {
	t.Helper()
	got := tfsSearchOptions(tt)
	if len(got) != len(want) || !slices.Equal(got, want) {
		t.Errorf("可见筛选项=%v，want %v", got, want)
	}
}

// tfsSearchOnlyOption 断言当前只出现一个指定筛选项（其余隐藏）。
func tfsSearchOnlyOption(t *testing.T, tt *ui.Tester, role ui.AccessRole, want string) {
	t.Helper()
	tfsSearchRequireOptions(t, tt, want)
	a := tfMustAccess(t, tt, role, want)
	if a.Bounds.W <= 0 || a.Bounds.H <= 0 {
		t.Errorf("可见选项 %q 应具备几何: %+v", want, a.Bounds)
	}
}

// TestTableFilterSearchDefaultOffOldPathUnchanged：FilterSearch=false（零值或
// 显式 false，即使传了 FilterSearchFn）保持旧多选筛选整图 hash、节点与行为
// 不变；不新增搜索框、不调用 FilterSearchFn。旧 FilterSingle/旧虚拟路径由
// 既有测试继续锁定。
func TestTableFilterSearchDefaultOffOldPathUnchanged(t *testing.T) {
	tt := tfNewTester(func() {
		ant.Table(tfsOldCols(), tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
	}, 620, 360)
	defer tt.Close()
	if got := tfxHash(tt); got != tfsOldMultiIdleHash {
		t.Errorf("FilterSearch 零值旧多选筛选 hash 变了:\n got=%s\nwant=%s", got, tfsOldMultiIdleHash)
	}

	calls := 0
	cols := tfsOldCols()
	cols[1].FilterSearch = false
	cols[1].FilterSearchFn = func(string, ant.TableFilterItem) bool { calls++; return true }
	tt2 := tfNewTester(func() {
		ant.Table(cols, tfsOldRows(), ant.TableSelection(ui.NewSet[int](1)))
	}, 620, 360)
	defer tt2.Close()
	if got := tfxHash(tt2); got != tfsOldMultiIdleHash {
		t.Errorf("显式 FilterSearch=false + FilterSearchFn 非 nil 应与零值完全一致:\n got=%s\nwant=%s", got, tfsOldMultiIdleHash)
	}
	tfOpenFilter(t, tt2, tfFilterLabel("部门"))
	if tfsRoleCount(tt2, ui.RoleTextField) != 0 {
		t.Error("FilterSearch=false 时面板不应有搜索输入框")
	}
	if tfFocusedName(tt2) != "研发" {
		t.Errorf("FilterSearch=false 打开后焦点应仍为首项研发: %q", tfFocusedName(tt2))
	}
	if calls != 0 {
		t.Errorf("FilterSearch=false 时不应调用 FilterSearchFn: %d", calls)
	}
	// 旧多选行为不变：点击研发并确定 → 只留研发行、回调 [研发]。
	tfClick(t, tt2, "研发")
	tt2.Frame()
	tfClickConfirm(t, tt2)
	tfHasRow(t, tt2, []string{"张三", "王五"}, true)
	tfHasRow(t, tt2, []string{"李四", "孙七", "赵六", "周八"}, false)
}

// TestTableFilterSearchEmptyFiltersIgnored：FilterSearch=true 但 Filters 为空时
// 完全忽略（无搜索框、无漏斗、整图与不设置一致、不调用 FilterSearchFn）；同表
// 另一有筛选列无搜索时打开仍是旧面板（无搜索框）。
func TestTableFilterSearchEmptyFiltersIgnored(t *testing.T) {
	rows := [][]string{{"甲", "A"}, {"乙", "B"}}
	colsFalse := []ant.TableColumn{{Title: "名称", Width: 100}, {Title: "部门", Width: 120}}
	colsTrue := []ant.TableColumn{{Title: "名称", Width: 100}, {Title: "部门", Width: 120, FilterSearch: true, FilterSearchFn: func(string, ant.TableFilterItem) bool { return true }}}
	base := tfNewTester(func() { ant.Table(colsFalse, rows) }, 560, 320)
	defer base.Close()
	got := tfNewTester(func() { ant.Table(colsTrue, rows) }, 560, 320)
	defer got.Close()
	if tfxHash(base) != tfxHash(got) {
		t.Error("FilterSearch=true 且 Filters 为空应完全忽略（整图与 false 一致）")
	}
	if tfsRoleCount(got, ui.RoleTextField) != 0 || tfsRoleCount(got, ui.RoleRadioGroup) != 0 {
		t.Error("Filters 为空时不应产生搜索框/单选组")
	}
	if _, ok := got.AccessByRole(ui.RoleButton, tfFilterLabel("部门")); ok {
		t.Error("Filters 为空时不应有筛选漏斗")
	}

	fnCalls := 0
	cols := []ant.TableColumn{
		{Title: "名称", Width: 100},
		{Title: "部门", Width: 120, FilterSearch: true, FilterSearchFn: func(string, ant.TableFilterItem) bool { fnCalls++; return true }},
		{Title: "状态", Width: 100, Filters: []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}}},
	}
	rows2 := [][]string{{"甲", "A", "启用"}, {"乙", "B", "停用"}}
	tt := tfNewTester(func() { ant.Table(cols, rows2) }, 560, 320)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("状态"))
	if tfsRoleCount(tt, ui.RoleTextField) != 0 {
		t.Error("同表有筛选但 FilterSearch=false 的列不应出现搜索框")
	}
	if tfFocusedName(tt) != "启用" {
		t.Errorf("无搜索面板初始焦点仍应是首项: %q", tfFocusedName(tt))
	}
	tfClick(t, tt, "启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲"}, true)
	tfHasRow(t, tt, []string{"乙"}, false)
	if fnCalls != 0 {
		t.Errorf("Filters 为空的列不应调用 FilterSearchFn: %d", fnCalls)
	}
}

// TestTableFilterSearchInputGeometryPlaceholderAndFocus：搜索框位于面板顶部、
// 带搜索图标、占位 Locale.Search、读屏名“搜索 列名”、可聚焦且打开即获焦；
// 选项在搜索框下方；面板仍以“筛选”命名，漏斗 expanded。
func TestTableFilterSearchInputGeometryPlaceholderAndFocus(t *testing.T) {
	tt := tfNewTester(func() { ant.Table(tfsSearchStdCols(false), tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	funnel := tfFilterLabel("部门")
	tfOpenFilter(t, tt, funnel)
	if a := tfMustAccess(t, tt, ui.RoleButton, funnel); !a.Expanded {
		t.Error("打开搜索筛选面板后漏斗应 expanded")
	}
	popup := tfMustAccess(t, tt, ui.RolePopup, tfPopupTitle())
	if popup.Bounds.W <= 0 || popup.Bounds.H <= 0 || popup.Bounds.X < 0 || popup.Bounds.Y < 0 ||
		popup.Bounds.X+popup.Bounds.W > 600 || popup.Bounds.Y+popup.Bounds.H > 400 {
		t.Errorf("搜索筛选面板应有可见且在窗口内的几何: %+v", popup.Bounds)
	}
	sf := tfMustAccess(t, tt, ui.RoleTextField, tfsSearchLabel("部门"))
	if sf.Placeholder != tfsSearchText() {
		t.Errorf("搜索框占位=%q，want Locale.Search=%q", sf.Placeholder, tfsSearchText())
	}
	if sf.Value != "" || !sf.Focused || !sf.Focusable {
		t.Errorf("搜索框应可聚焦、打开即获焦且值为空: %+v", sf)
	}
	if sf.Bounds.W <= 0 || sf.Bounds.H <= 0 {
		t.Errorf("搜索框应有可见几何: %+v", sf.Bounds)
	}
	if sf.Bounds.X < popup.Bounds.X || sf.Bounds.X+sf.Bounds.W > popup.Bounds.X+popup.Bounds.W ||
		sf.Bounds.Y < popup.Bounds.Y || sf.Bounds.Y+sf.Bounds.H > popup.Bounds.Y+popup.Bounds.H {
		t.Errorf("搜索框应在面板内: 搜索=%+v 面板=%+v", sf.Bounds, popup.Bounds)
	}
	first := tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research")
	if first.Bounds.Y < sf.Bounds.Y+sf.Bounds.H {
		t.Errorf("筛选项应在搜索框下方: 搜索=%+v 首项=%+v", sf.Bounds, first.Bounds)
	}
	if tfFocusedName(tt) != tfsSearchLabel("部门") {
		t.Errorf("打开带搜索面板后焦点应在搜索框: %q", tfFocusedName(tt))
	}
	// 搜索图标是输入框前缀：扫描搜索文本区左侧的前缀区域，应有非背景的深/灰像素。
	if _, _, cnt := tfDarkSpan(tt.Image(), ui.Rect{X: sf.Bounds.X - 28, Y: sf.Bounds.Y, W: 24, H: sf.Bounds.H}, 240); cnt == 0 {
		t.Errorf("搜索框前缀应有搜索图标像素（扫描区域 X=%v..%v）", sf.Bounds.X-28, sf.Bounds.X-4)
	}

	// 列标题为空：读屏名回退为纯 Locale.Search，占位仍 Locale.Search。
	tt2 := tfNewTester(func() {
		cols := []ant.TableColumn{{Title: "", ID: "untitled", Width: 120, FilterSearch: true,
			Filters: []ant.TableFilterItem{{Label: "甲", Value: "甲"}, {Label: "乙", Value: "乙"}}}, {Title: "姓名", Width: 100}}
		ant.Table(cols, [][]string{{"甲", "A"}, {"乙", "B"}})
	}, 600, 360)
	defer tt2.Close()
	tfOpenFilter(t, tt2, tfLocaleVal(func(l ant.Locale) string { return l.TableFilterButton }))
	sf2 := tfMustAccess(t, tt2, ui.RoleTextField, tfsSearchText())
	if sf2.Placeholder != tfsSearchText() || !sf2.Focused || sf2.Value != "" {
		t.Errorf("无列标题时搜索框应以 Locale.Search 命名/占位并获焦: %+v", sf2)
	}
}

// TestTableFilterSearchDefaultMatching：默认匹配对 Label（空回退 Value）做
// 忽略大小写子串；查询去首尾空白；中文子串可用；非空 Label 时 Value 不参与
// 匹配；搜索期间表格行/过滤/回调均不变，空查询恢复全部选项。
func TestTableFilterSearchDefaultMatching(t *testing.T) {
	var filterCalls int
	cols := []ant.TableColumn{
		{Title: "标签", ID: "tag", Width: 160, FilterSearch: true,
			Filters: []ant.TableFilterItem{
				{Label: "研发 Research", Value: "rd"},
				{Label: "产品 Product", Value: "pd"},
				{Label: "测试 QA", Value: "qa"},
				{Label: "", Value: "Ops Team"},
				{Label: "Backend", Value: "be"},
			},
			OnFilterChange: func(string, []string) { filterCalls++ },
		},
		{Title: "姓名", Width: 120},
	}
	rows := [][]string{{"x", "甲"}, {"y", "乙"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 600, 420)
	defer tt.Close()
	searchName := tfsSearchLabel("标签")
	tfOpenFilter(t, tt, tfFilterLabel("标签"))
	all := []string{"研发 Research", "产品 Product", "测试 QA", "Ops Team", "Backend"}
	tfsSearchRequireOptions(t, tt, all...)
	tfHasRow(t, tt, []string{"x", "y", "甲", "乙"}, true)
	if filterCalls != 0 {
		t.Fatalf("打开面板不应回调: %d", filterCalls)
	}

	// 默认 API 769 不区分大小写，并去除查询首尾空白。
	matchCases := []struct {
		typed string
		want  string
	}{
		{"research", "研发 Research"},
		{"RESEARCH", "研发 Research"},
		{"  research  ", "研发 Research"},
		{"研", "研发 Research"},
		{"ops", "Ops Team"},
		{"BACK", "Backend"},
		{"产品", "产品 Product"},
	}
	for _, c := range matchCases {
		tfsSearchType(tt, c.typed)
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, c.want)
		sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
		if sf.Value != c.typed {
			t.Errorf("输入 %q 后搜索框 Value=%q 应保留原始文本", c.typed, sf.Value)
		}
		if !sf.Focused {
			t.Errorf("输入 %q 时焦点应留在搜索框", c.typed)
		}
		// 输入搜索只过滤可见项：表格行、已应用过滤与回调都不变。
		tfHasRow(t, tt, []string{"x", "y", "甲", "乙"}, true)
		if filterCalls != 0 {
			t.Errorf("输入 %q 不应触发 OnFilterChange: %d", c.typed, filterCalls)
		}
		tfsSearchClear(t, tt, len([]rune(c.typed)))
		tfsSearchRequireOptions(t, tt, all...)
	}
	// 非空 Label 时默认只看 Label，不回退/附加 Value。
	tfsSearchType(tt, "rd")
	tfsSearchRequireOptions(t, tt)
	if !tt.HasExactText(tfsSearchNoMatches()) {
		t.Errorf("查询 rd（Value 而非 Label）默认应无匹配并显示 %q", tfsSearchNoMatches())
	}
	tfsSearchClear(t, tt, 2)
	tfsSearchRequireOptions(t, tt, all...)
	if tt.HasExactText(tfsSearchNoMatches()) {
		t.Errorf("清空查询后不应保留无匹配空态")
	}
	if filterCalls != 0 {
		t.Errorf("整个默认匹配流程搜索都不应触发 OnFilterChange: %d", filterCalls)
	}
}

// TestTableFilterSearchNoMatchAndClearQuery：无匹配只显示 Locale.NoMatches、
// 选项节点消失但表格不受影响；搜索框保持焦点，↓ 不移动，Tab 跳过选项到可用
// 底部按钮；退格清查询恢复全部选项与焦点。
func TestTableFilterSearchNoMatchAndClearQuery(t *testing.T) {
	var filterCalls int
	cols := tfsSearchStdCols(false)
	cols[0].OnFilterChange = func(string, []string) { filterCalls++ }
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	searchName := tfsSearchLabel("部门")
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfsSearchType(tt, "zzz")
	if !tt.HasExactText(tfsSearchNoMatches()) {
		t.Errorf("无匹配应显示 Locale.NoMatches=%q: %v", tfsSearchNoMatches(), tt.Texts())
	}
	if n := tfsSearchOptions(tt); len(n) != 0 {
		t.Errorf("无匹配时不应保留任何选项节点: %v", n)
	}
	// 表格自身行仍不变（搜索未提交、不影响过滤）。
	tfHasRow(t, tt, []string{"研发", "产品", "测试", "甲", "乙", "丙"}, true)
	if filterCalls != 0 {
		t.Errorf("无匹配输入不应触发回调: %d", filterCalls)
	}
	if f := tfFocusedName(tt); f != searchName {
		t.Fatalf("无匹配时焦点应在搜索框: %q", f)
	}
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "zzz" {
		t.Errorf("无匹配时查询 Value 应保留 zzz: %q", sf.Value)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("无可见选项时搜索框 ↓ 应留在搜索框: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Errorf("无匹配且重置禁用时 Tab 应直达确定: %q", f)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("无匹配时 Shift+Tab 应回搜索框: %q", f)
	}
	// 退格清空查询：空态消失、全部选项恢复、焦点仍在搜索框。
	tfsSearchClear(t, tt, 3)
	if tt.HasExactText(tfsSearchNoMatches()) {
		t.Errorf("清空查询后应移除无匹配空态")
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("清空查询后焦点应仍在搜索框: %q", f)
	}
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || sf.Placeholder != tfsSearchText() {
		t.Errorf("清空查询后搜索框应回到空值/占位状态: %+v", sf)
	}
	// 无匹配时 Tab 到确定再 Tab 回搜索框（层内焦点顺序不丢）。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Errorf("清空查询后 ↓ 应到首个可见选项: %q", f)
	}
	tfsClosePopup(tt)
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok || !tt.Focused(tfFilterLabel("部门")) {
		t.Error("Esc 应关闭搜索筛选面板并回焦漏斗")
	}
	if filterCalls != 0 {
		t.Errorf("无匹配/Esc 流程不应触发 OnFilterChange: %d", filterCalls)
	}
}

type tfsSearchCall struct {
	input string
	label string
	value string
}

// TestTableFilterSearchCustomFn：FilterSearchFn 优先于默认匹配；input 为去
// 首尾空白的查询，空查询/纯空白查询不调用且全部显示；fn 可匹配默认不匹配的
// 字段；查询变化驱动可见项、清空查询不追加调用；FilterSearch=false 时即使
// 传了 fn 也完全不读取/不调用。
func TestTableFilterSearchCustomFn(t *testing.T) {
	var calls []tfsSearchCall
	cols := []ant.TableColumn{
		{Title: "候选", ID: "cand", Width: 160, FilterSearch: true,
			Filters: []ant.TableFilterItem{
				{Label: "研发", Value: "rd"},
				{Label: "产品", Value: "pd"},
				{Label: "测试", Value: "qa"},
			},
			FilterSearchFn: func(input string, item ant.TableFilterItem) bool {
				calls = append(calls, tfsSearchCall{input: input, label: item.Label, value: item.Value})
				return strings.HasPrefix(strings.ToLower(item.Value), strings.ToLower(input))
			},
		},
		{Title: "姓名", Width: 120},
	}
	rows := [][]string{{"A", "甲"}, {"B", "乙"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 600, 400)
	defer tt.Close()
	tfOpenFilter(t, tt, tfFilterLabel("候选"))
	if len(calls) != 0 {
		t.Fatalf("空查询打开时不应调用 FilterSearchFn: %v", calls)
	}
	tfsSearchRequireOptions(t, tt, "研发", "产品", "测试")

	// 自定义 fn 按 Value 匹配（Label“研发”不含 r），且 input 被去首尾空白
	//（保留查询原始大小写，由应用自行大小写处理）。
	tfsSearchType(tt, "  RD  ")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "研发")
	if len(calls) == 0 {
		t.Fatal("非空查询应调用 FilterSearchFn")
	}
	seen := map[string]bool{}
	for _, c := range calls {
		if c.input != "RD" {
			t.Errorf("FilterSearchFn input 应为去空白查询 %q，实际 %q", "RD", c.input)
		}
		seen[c.value] = true
	}
	for _, v := range []string{"rd", "pd", "qa"} {
		if !seen[v] {
			t.Errorf("FilterSearchFn 应对全部候选项求值，缺少 Value=%q 的调用: %v", v, calls)
		}
	}
	tfsSearchClear(t, tt, len([]rune("  RD  ")))
	tfsSearchRequireOptions(t, tt, "研发", "产品", "测试")
	afterClear := len(calls)

	// 纯空白查询 trim 后为空：不调用 fn、全部显示。
	tfsSearchType(tt, "   ")
	tfsSearchRequireOptions(t, tt, "研发", "产品", "测试")
	if len(calls) != afterClear {
		t.Errorf("纯空白查询不应调用 FilterSearchFn: before=%d after=%d", afterClear, len(calls))
	}
	tfsSearchClear(t, tt, 3)
	tfsSearchRequireOptions(t, tt, "研发", "产品", "测试")
	afterClear = len(calls)

	// 自定义 fn 全 false → 无匹配；清空回空查询不调用 fn。
	tfsSearchType(tt, "x")
	tfsSearchRequireOptions(t, tt)
	if !tt.HasExactText(tfsSearchNoMatches()) {
		t.Error("自定义 fn 全返回 false 应显示 Locale.NoMatches")
	}
	if len(calls) == afterClear {
		t.Fatal("非空查询 x 应调用 FilterSearchFn")
	}
	for _, c := range calls[afterClear:] {
		if c.input != "x" {
			t.Errorf("FilterSearchFn 收到 input=%q，want x", c.input)
		}
	}
	afterX := len(calls)
	tfsSearchClear(t, tt, 1)
	tfsSearchRequireOptions(t, tt, "研发", "产品", "测试")
	if len(calls) != afterX {
		t.Errorf("清空到空查询不应调用 FilterSearchFn: before=%d after=%d", afterX, len(calls))
	}
	tfsClosePopup(tt)

	// FilterSearch=false：不建搜索框、不调用 fn、仍为旧多选面板。
	calls = nil
	colsOff := append([]ant.TableColumn(nil), cols...)
	colsOff[0].FilterSearch = false
	tt2 := tfNewTester(func() { ant.Table(colsOff, rows) }, 600, 400)
	defer tt2.Close()
	tfOpenFilter(t, tt2, tfFilterLabel("候选"))
	if tfsRoleCount(tt2, ui.RoleTextField) != 0 {
		t.Error("FilterSearch=false 不应有搜索框")
	}
	if tfFocusedName(tt2) != "研发" {
		t.Errorf("FilterSearch=false 首项焦点异常: %q", tfFocusedName(tt2))
	}
	if len(calls) != 0 {
		t.Errorf("FilterSearch=false 时不应调用 FilterSearchFn: %v", calls)
	}
}

// TestTableFilterSearchDraftPreservedAndCommit：搜索隐藏已勾选项但草稿保留；
// 可继续勾选可见项；确定提交全部已选（按 Filters 顺序），搜索本身不改过滤、
// 不回调；重开查询为空、全部选项恢复并显示已应用勾选。
func TestTableFilterSearchDraftPreservedAndCommit(t *testing.T) {
	var events []string
	cols := tfsSearchStdCols(false)
	cols[0].OnFilterChange = func(id string, vals []string) {
		events = append(events, id+"|"+strings.Join(vals, ","))
	}
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	searchName := tfsSearchLabel("部门")
	tfOpenFilter(t, tt, tfFilterLabel("部门"))

	// 选研发（draft=[研发]），再搜索产品：研发隐藏但保留在 draft。
	tfClick(t, tt, "研发 Research")
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Fatal("点击研发应选中")
	}
	if err := tt.Focus(searchName); err != nil {
		t.Fatalf("点击选项后重新聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	if !tt.Focused(searchName) {
		t.Errorf("输入后焦点应在搜索框: %q", tfFocusedName(tt))
	}
	// 搜索不改变表格行/回调，即使已勾选研发。
	tfHasRow(t, tt, []string{"研发", "产品", "测试", "甲", "乙", "丙"}, true)
	if len(events) != 0 {
		t.Fatalf("输入/勾选未确定前不应回调: %v", events)
	}
	// 清空查询：全部选项恢复，隐藏的已选研发重新显示为勾选、产品仍未选。
	tfsSearchClear(t, tt, len([]rune("产品")))
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("清空查询应恢复全部选项并保留隐藏的已选研发（产品未选）")
	}
	if len(events) != 0 {
		t.Errorf("清空查询不应回调: %v", events)
	}
	// 再次搜索产品，隐藏研发并点选可见产品。
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	// 再勾选可见产品 → draft=[研发,产品]；确定提交两者（按 Filters 顺序）。
	tfClick(t, tt, "产品 Product")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|研发,产品"}) {
		t.Fatalf("确定应提交隐藏已选研发+可见已选产品: %v", events)
	}
	tfHasRow(t, tt, []string{"研发", "产品", "甲", "乙"}, true)
	tfHasRow(t, tt, []string{"测试", "丙"}, false)

	// 重开：查询清空、全部选项恢复、已应用的研发/产品均选中；表格仍两行。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
	if sf.Value != "" || sf.Placeholder != tfsSearchText() {
		t.Errorf("重开搜索框应为空值/占位: %+v", sf)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked ||
		tfMustAccess(t, tt, ui.RoleCheckBox, "测试 QA").Checked {
		t.Error("重开应保留已应用研发/产品勾选、测试未选")
	}
	// 已应用研发，重开搜索测试：表格在输入/搜索期间仍是已应用的研发+产品行。
	tfsSearchType(tt, "测试")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
	tfHasRow(t, tt, []string{"研发", "产品", "甲", "乙"}, true)
	tfHasRow(t, tt, []string{"测试", "丙"}, false)
	if len(events) != 1 {
		t.Errorf("输入测试不应回调: %v", events)
	}
	// 隐藏已选（研发、产品）仍保留：不点新选项直接确定 → 草稿不变不回调。
	tfClickConfirm(t, tt)
	if len(events) != 1 {
		t.Errorf("无变化确定不应回调（隐藏已选项仍在草稿）: %v", events)
	}
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("隐藏已选项在重开后应仍勾选")
	}
}

// TestTableFilterSearchSingleComboAndDuplicates：FilterSingle + FilterSearch +
// R17-03 重复 Value 去重组合：滚动/搜索只显示去重后的首条；搜索隐藏已选单选
// 草稿仍保留、点可见项替换；确定/回调/过滤仍为去重单值；重新打开恢复全部
// 去重选项与已选。
func TestTableFilterSearchSingleComboAndDuplicates(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, FilterSingle: true, FilterSearch: true,
			Filters: []ant.TableFilterItem{
				{Label: "研发A", Value: "研发"},
				{Label: "产品", Value: "产品"},
				{Label: "研发B", Value: "研发"},
			},
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
		{Title: "姓名", Width: 100},
	}
	rows := [][]string{{"研发", "甲"}, {"产品", "乙"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 560, 360)
	defer tt.Close()
	searchName := tfsSearchLabel("部门")
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	// 去重后仅两枚 RoleRadio：研发A/产品；无 RoleCheckBox。
	if n := tfsRoleCount(tt, ui.RoleRadio); n != 2 || tfsRoleCount(tt, ui.RoleCheckBox) != 0 {
		t.Fatalf("单选搜索面板应先去重为 2 个 RoleRadio: radio=%d cb=%d", tfsRoleCount(tt, ui.RoleRadio), tfsRoleCount(tt, ui.RoleCheckBox))
	}
	if _, ok := tt.AccessByRole(ui.RoleRadio, "研发B"); ok {
		t.Error("去重后的研发B不应出现")
	}
	// 搜索被折叠的 Label 研发B：无匹配；清空恢复 2 个 Radio。
	tfsSearchType(tt, "研发B")
	if !tt.HasExactText(tfsSearchNoMatches()) || tfsRoleCount(tt, ui.RoleRadio) != 0 {
		t.Error("搜索已折叠的重复条目 Label 应无匹配")
	}
	tfsSearchClear(t, tt, len([]rune("研发B")))
	if tfsRoleCount(tt, ui.RoleRadio) != 2 {
		t.Errorf("清空后应恢复 2 个去重 RoleRadio: %d", tfsRoleCount(tt, ui.RoleRadio))
	}
	// 搜索研发：只见研发A；选它后搜索产品（研发A隐藏，draft 仍研发）。
	tfsSearchType(tt, "研")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "研发A")
	tfClick(t, tt, "研发A")
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfsCheckedRadioCount(tt) != 1 {
		t.Error("点击研发A应唯一选中")
	}
	if err := tt.Focus(searchName); err != nil {
		t.Fatalf("点击单选项后重新聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	tfsSearchClear(t, tt, 1)
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "产品")
	if tfFocusedName(tt) != searchName && tfFocusedName(tt) != "产品" {
		t.Errorf("搜索后焦点异常: %q", tfFocusedName(tt))
	}
	// 点击可见产品 → 替换草稿为产品；确定回调 [产品]，仅产品行。
	tfClick(t, tt, "产品")
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked || tfsCheckedRadioCount(tt) != 1 {
		t.Error("单选改选产品应仅产品 checked")
	}
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Fatalf("单选搜索改选产品回调=%v", events)
	}
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲"}, false)
	// 重开：查询空、全部去重选项恢复、产品选中。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	tfsSearchRequireOptions(t, tt, "研发A", "产品")
	if !tfMustAccess(t, tt, ui.RoleRadio, "产品").Checked || tfsCheckedRadioCount(tt) != 1 {
		t.Error("重开应仅产品选中")
	}
	// 选研发A后搜索产品隐藏它；不点直接确定 → 隐藏的研发A仍提交，只留研发行。
	tfClick(t, tt, "研发A")
	tt.Frame()
	if err := tt.Focus(searchName); err != nil {
		t.Fatalf("单选再次聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "产品")
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|产品", "dept|研发"}) {
		t.Fatalf("搜索隐藏已选研发A后确定应仍提交研发: %v", events)
	}
	tfHasRow(t, tt, []string{"甲"}, true)
	tfHasRow(t, tt, []string{"乙"}, false)
	// 重开：查询空、研发A 唯一选中；研发B 仍不存在。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	if !tfMustAccess(t, tt, ui.RoleRadio, "研发A").Checked || tfsCheckedRadioCount(tt) != 1 {
		t.Error("重开单选应仅研发A选中")
	}
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
		t.Errorf("重开查询应为空: %q", sf.Value)
	}
}

// TestTableFilterSearchKeyboardNavigation：搜索框与可见选项的键盘契约：
// 打开聚焦搜索框；查询过滤后 ↓/↑ 从搜索框进首/末可见项并在首/末项回搜索框；
// 隐藏项不进入焦点；Home/End 在可见项内移首/末项；Space/Enter 选择仍工作；
// Tab 顺序为搜索框 → 可见选项 → 重置（草稿非空时）→ 确定，Enter 确定回焦漏斗
// 且 OnFilterChange 只提交一次；带查询 Tab 到确定提交仍按完整草稿。
func TestTableFilterSearchKeyboardNavigation(t *testing.T) {
	var events []string
	cols := tfsSearchStdCols(false)
	cols[0].OnFilterChange = func(id string, vals []string) {
		events = append(events, id+"|"+strings.Join(vals, ","))
	}
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	tfOpenFilter(t, tt, funnel)

	// 查询 "a" 命中 Research 与 "QA"（产品 Product 隐藏）；测试 ↓↑ 与 Home/End
	// 只在可见项之间移动、隐藏项不可聚焦。
	tfsSearchType(tt, "a")
	tfsSearchRequireOptions(t, tt, "研发 Research", "测试 QA")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Fatalf("搜索框 ↓ 应到首个可见项研发: %q", f)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试 QA" {
		t.Fatalf("可见项 ↓ 应跳过隐藏产品到测试: %q", f)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != searchName {
		t.Fatalf("末可见项 ↓ 应回搜索框: %q", f)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试 QA" {
		t.Fatalf("搜索框 ↑ 应到末可见项测试: %q", f)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Fatalf("可见项 ↑ 应到首可见项研发: %q", f)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if f := tfFocusedName(tt); f != searchName {
		t.Fatalf("首可见项 ↑ 应回搜索框: %q", f)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试 QA" {
		t.Errorf("可见项 End 应到末可见项测试: %q", f)
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Errorf("可见项 Home 应到首可见项研发: %q", f)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Errorf("可见项 ↑ 应回研发: %q", f)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if f := tfFocusedName(tt); f != searchName {
		t.Fatalf("首项 ↑ 应回搜索框: %q", f)
	}
	// 退回原查询：全部选项恢复，焦点仍在搜索框。
	tfsSearchClear(t, tt, 1)
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if f := tfFocusedName(tt); f != searchName {
		t.Fatalf("清空查询后焦点应仍在搜索框: %q", f)
	}

	// 空查询下从搜索框 ↓ 到研发，Space 勾选（多选）；Tab 依次经过其余选项 →
	// 重置（现因草稿非空启用）→ 确定；Enter 激活确定提交。
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "研发 Research" {
		t.Fatalf("空查询 ↓ 应到首项研发: %q", f)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("Space 应勾选研发")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != "产品 Product" {
		t.Fatalf("Tab 1 应在产品: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试 QA" {
		t.Fatalf("Tab 2 应在测试: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("Tab 3 应在重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("Tab 4 应在确定: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("Enter 激活确定后搜索面板应关闭")
	}
	if !slices.Equal(events, []string{"dept|研发"}) {
		t.Fatalf("键盘确定应只回调一次 [dept|研发]: %v", events)
	}
	tfHasRow(t, tt, []string{"甲"}, true)
	tfHasRow(t, tt, []string{"乙", "丙"}, false)
	if !tt.Focused(funnel) {
		t.Error("键盘确定后焦点应回漏斗")
	}

	// 重开：查询空、首项焦点由搜索框接管、已应用研发勾选。
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || !sf.Focused {
		t.Errorf("重开搜索框应为空并获焦: %+v", sf)
	}
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("重开应保留研发勾选")
	}
	// 搜索产品 → 仅产品可见；↓ 到产品，Enter 勾选（草稿现有研发+产品）；
	// Tab（产品→重置）→ Tab（确定）→ Enter 提交 [研发,产品]。
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "产品 Product" {
		t.Fatalf("查询产品后 ↓ 应到产品: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("Enter 应勾选可见产品")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("筛选后 Tab 1 应跳过隐藏选项到重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("筛选后 Tab 2 应在确定: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !slices.Equal(events, []string{"dept|研发", "dept|研发,产品"}) {
		t.Fatalf("带查询键盘提交应保留隐藏已选研发: %v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	tfHasRow(t, tt, []string{"丙"}, false)
	if !tt.Focused(funnel) {
		t.Error("第二次键盘确定后焦点应回漏斗")
	}
}

// TestTableFilterSearchResetClearsQueryAndDraft：Reset 同时清空查询与草稿、
// 面板保持打开并回焦搜索框、不回调、表格仍为已应用行；之后确定才提交空值
// 清除筛选。键盘路径（Tab 到重置按 Enter）同样清查询/草稿并保持焦点稳定。
func TestTableFilterSearchResetClearsQueryAndDraft(t *testing.T) {
	var events []string
	cols := tfsSearchStdCols(false)
	cols[0].OnFilterChange = func(id string, vals []string) {
		events = append(events, id+"|"+strings.Join(vals, ","))
	}
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")

	// 先应用研发。
	tfOpenFilter(t, tt, funnel)
	tfClick(t, tt, "研发 Research")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|研发"}) {
		t.Fatalf("准备：events=%v", events)
	}
	// 重开：查询产品，draft 先有已应用研发，再点可见产品 → draft=[研发,产品]；
	// Reset → 查询空、全部选项恢复且未选、重置禁用、焦点搜索框、不回调、行不变。
	tfOpenFilter(t, tt, funnel)
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	tfClick(t, tt, "产品 Product")
	tt.Frame()
	tfClickReset(t, tt)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Error("Reset 不应关闭搜索面板")
	}
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || sf.Placeholder != tfsSearchText() {
		t.Errorf("Reset 应清空查询并显示占位: %+v", sf)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
		if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
			t.Errorf("Reset 后选项 %q 应未选（草稿已清）", name)
		}
	}
	if !tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
		t.Error("Reset 后重置按钮应禁用")
	}
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("Reset 后焦点应交给搜索框: %q", f)
	}
	if !slices.Equal(events, []string{"dept|研发"}) {
		t.Errorf("Reset 本身不应回调: %v", events)
	}
	tfHasRow(t, tt, []string{"甲"}, true)
	tfHasRow(t, tt, []string{"乙", "丙"}, false)
	// 确认空草稿 → 提交空值清筛选，全部行恢复，漏斗失活。
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|研发", "dept|"}) {
		t.Errorf("Reset 后确定应提交空值清除筛选: %v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, funnel).Bounds) != 0 {
		t.Error("清除筛选后漏斗应失活")
	}

	// 键盘 Reset：重开，点测试（draft=[测试]），再聚焦搜索框输入产品隐藏测试；
	// Tab 从搜索框 → 唯一可见产品 → 重置（启用）→ Enter；查询与草稿均清空、
	// 焦点回搜索框、不回调；Esc 关闭不提交。
	tfOpenFilter(t, tt, funnel)
	tfClick(t, tt, "测试 QA")
	tt.Frame()
	if err := tt.Focus(searchName); err != nil {
		t.Fatalf("聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	tfsSearchType(tt, "产品")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != "产品 Product" {
		t.Fatalf("键盘 Reset 准备：Tab 1 应在产品: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("键盘 Reset 准备：Tab 2 应在重置: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
		t.Errorf("键盘 Reset 应清空查询: %q", sf.Value)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
		if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
			t.Errorf("键盘 Reset 后 %q 应未选", name)
		}
	}
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("键盘 Reset 后焦点应回搜索框: %q", f)
	}
	if !slices.Equal(events, []string{"dept|研发", "dept|"}) {
		t.Errorf("键盘 Reset 不应回调: %v", events)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok || !tt.Focused(funnel) {
		t.Error("键盘 Reset 后 Esc 应关闭面板并回焦漏斗")
	}
	if !slices.Equal(events, []string{"dept|研发", "dept|"}) {
		t.Errorf("Esc 不应回调: %v", events)
	}
	tfOpenFilter(t, tt, funnel)
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
		if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
			t.Errorf("重开时 %q 应未选（Reset 后未提交草稿已丢弃）", name)
		}
	}
	// 无匹配 + 草稿非空：Tab 跳过不存在的选项直达启用的重置，再 Tab 到确定；
	// Shift+Tab 回重置后 Enter：清空查询与草稿、焦点回搜索框、面板不关、不回调。
	tfClick(t, tt, "研发 Research")
	tt.Frame()
	if err := tt.Focus(searchName); err != nil {
		t.Fatalf("无匹配 Reset 场景聚焦搜索框失败: %v", err)
	}
	tt.Frame()
	tfsSearchType(tt, "zzz")
	if !tt.HasExactText(tfsSearchNoMatches()) || tfMustAccess(t, tt, ui.RoleButton, tfResetLabel()).Disabled {
		t.Fatal("无匹配但草稿非空时应显示 NoMatches 且重置保持启用")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("无匹配但重置启用时 Tab 应直达重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("无匹配 Tab 2 应到确定: %q", f)
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("Shift+Tab 应回重置: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
		t.Errorf("无匹配 Enter 重置应清空查询: %q", sf.Value)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
		if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
			t.Errorf("无匹配 Enter 重置后 %q 应未选", name)
		}
	}
	if f := tfFocusedName(tt); f != searchName {
		t.Errorf("无匹配 Enter 重置后焦点应回搜索框: %q", f)
	}
	if !slices.Equal(events, []string{"dept|研发", "dept|"}) {
		t.Errorf("无匹配 Enter 重置不应回调: %v", events)
	}
}

// TestTableFilterSearchCloseResetsQuery：确定、Esc、点击外部三种关闭后重开，
// 查询都重置为空、全部选项恢复、草稿来自已应用值；Esc/外部丢弃草稿不回调，
// 确定才提交（隐藏了已选也可）。
func TestTableFilterSearchCloseResetsQuery(t *testing.T) {
	t.Run("okAndReopen", func(t *testing.T) {
		var events []string
		cols := tfsSearchStdCols(false)
		cols[0].OnFilterChange = func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		}
		tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
		defer tt.Close()
		funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "产品")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
		tfClick(t, tt, "产品 Product")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !slices.Equal(events, []string{"dept|产品"}) {
			t.Fatalf("确定回调=%v", events)
		}
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("确定后搜索面板应关闭")
		}
		tfHasRow(t, tt, []string{"乙"}, true)
		tfHasRow(t, tt, []string{"甲", "丙"}, false)
		// 重开：查询空/占位、全部选项、产品选中。
		tfOpenFilter(t, tt, funnel)
		sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
		if sf.Value != "" || sf.Placeholder != tfsSearchText() || !sf.Focused {
			t.Errorf("确定关闭后重开查询应为空/占位并获焦: %+v", sf)
		}
		tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
			t.Error("重开时草稿应来自已应用值 [产品]")
		}
	})

	t.Run("escAndOutsideReset", func(t *testing.T) {
		var events []string
		cols := tfsSearchStdCols(false)
		cols[0].OnFilterChange = func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		}
		tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
		defer tt.Close()
		funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")

		// Esc：查询测试并点击测试草稿，Esc 关闭应丢弃草稿、不回调、回焦漏斗。
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "测试")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
		tfClick(t, tt, "测试 QA")
		tt.Frame()
		tfsClosePopup(tt)
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("Esc 应关闭搜索面板")
		}
		if !tt.Focused(funnel) {
			t.Errorf("Esc 关闭后焦点应回漏斗: %q", tfFocusedName(tt))
		}
		if len(events) != 0 {
			t.Fatalf("Esc 不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"研发", "产品", "测试", "甲", "乙", "丙"}, true)
		tfOpenFilter(t, tt, funnel)
		if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
			t.Errorf("Esc 关闭后重开查询应为空: %q", sf.Value)
		}
		tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
		for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
			if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("Esc 丢弃草稿后重开 %q 应未选", name)
			}
		}

		// 外部点击：查询产品并点击产品草稿，点面板外空白关闭 → 丢弃草稿、不回调、
		// 回焦漏斗；重开查询空、全部选项、未选。
		tfsSearchType(tt, "产品")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
		tfClick(t, tt, "产品 Product")
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
			t.Error("点击外部应关闭搜索面板")
		}
		if !tt.Focused(funnel) {
			t.Errorf("点击外部关闭后焦点应回漏斗: %q", tfFocusedName(tt))
		}
		if len(events) != 0 {
			t.Fatalf("点击外部不应回调: %v", events)
		}
		tfHasRow(t, tt, []string{"研发", "产品", "测试", "甲", "乙", "丙"}, true)
		tfOpenFilter(t, tt, funnel)
		if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
			t.Errorf("外部点击关闭后重开查询应为空: %q", sf.Value)
		}
		tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
		for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
			if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
				t.Errorf("外部点击丢弃草稿后重开 %q 应未选", name)
			}
		}
	})
}

// TestTableFilterSearchControlledReactive：受控 FilteredValues + 搜索：外部
// 改值同步草稿/勾选但不改查询；被查询隐藏的已选仍同步；多值规范化后搜索
// 隐藏部分选项仍显示其余已选；外部清空与确认空草稿均不误触发回调/不改行。
func TestTableFilterSearchControlledReactive(t *testing.T) {
	var events []string
	fv := ui.NewSignalFunc([]string{"研发"}, slices.Equal)
	cols := []ant.TableColumn{
		{Title: "部门", ID: "dept", Width: 140, FilterSearch: true,
			Filters: []ant.TableFilterItem{
				{Label: "研发 Research", Value: "研发"},
				{Label: "产品 Product", Value: "产品"},
				{Label: "测试 QA", Value: "测试"},
			},
			FilteredValues: func() []string { return fv.Get() },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
				fv.Set(vals)
			}},
		{Title: "姓名", Width: 100},
	}
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows()) }, 600, 400)
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	tfHasRow(t, tt, []string{"甲"}, true)
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || !sf.Focused {
		t.Fatalf("受控初值打开搜索框异常: %+v", sf)
	}
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("受控初值 [研发] 应勾选研发")
	}
	// 查询测试隐藏已选研发；外部设产品 → 草稿同步产品（当前隐藏），查询不变，
	// 行变产品（乙），可见测试仍未选；不触发回调。
	tfsSearchType(tt, "测试")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
	if tfMustAccess(t, tt, ui.RoleCheckBox, "测试 QA").Checked {
		t.Error("外部/查询不应误选测试")
	}
	fv.Set([]string{"产品"})
	tt.Frame()
	tt.Frame()
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "测试" {
		t.Errorf("外部 Set 不应修改查询: %q", sf.Value)
	}
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
	if tfMustAccess(t, tt, ui.RoleCheckBox, "测试 QA").Checked {
		t.Error("外部设产品时可见测试应未选（产品被查询隐藏）")
	}
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙"}, false)
	if len(events) != 0 {
		t.Fatalf("外部 Set/搜索不应触发回调: %v", events)
	}
	// 清空查询：全部选项恢复，产品选中、研发未选；焦点仍在搜索框。
	tfsSearchClear(t, tt, 2)
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked || tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("清空查询后应仅显示已同步的产品选中")
	}
	// 外部设多值 [研发,产品]：两项都勾选；查询仍空；行甲乙。
	fv.Set([]string{"研发", "产品"})
	tt.Frame()
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("受控多值应同步两项勾选")
	}
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	tfHasRow(t, tt, []string{"丙"}, false)
	if len(events) != 0 {
		t.Errorf("外部多值 Set 不应回调: %v", events)
	}
	// 查询“产”隐藏研发；可见产品仍选中；确定无变化 → 不回调；关面板。
	tfsSearchType(tt, "产")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("搜索隐藏研发后可见产品仍应选中")
	}
	tfClickConfirm(t, tt)
	if len(events) != 0 {
		t.Errorf("规范值未变时确定不应回调: %v", events)
	}
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	// 重开：查询空、两项已选；查询研发隐藏产品；外部清空 → 草稿清空但不改
	// 查询；清空查询后全部未选；确定空草稿不回调（prev 已为空），行恢复全部。
	tfOpenFilter(t, tt, funnel)
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked || !tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product").Checked {
		t.Error("重开受控多值应保持两项勾选")
	}
	tfsSearchType(tt, "研")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "研发 Research")
	if !tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("查询研后研发应仍选中")
	}
	fv.Set([]string{})
	tt.Frame()
	tt.Frame()
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "研" {
		t.Errorf("外部清空不应修改查询: %q", sf.Value)
	}
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "研发 Research")
	if tfMustAccess(t, tt, ui.RoleCheckBox, "研发 Research").Checked {
		t.Error("外部清空应同步取消隐藏的研发勾选")
	}
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfsSearchClear(t, tt, 1)
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	for _, name := range []string{"研发 Research", "产品 Product", "测试 QA"} {
		if tfMustAccess(t, tt, ui.RoleCheckBox, name).Checked {
			t.Errorf("外部清空并清查询后 %q 应未选", name)
		}
	}
	tfClickConfirm(t, tt)
	if len(events) != 0 {
		t.Errorf("外部已清空后确定空草稿不应回调: %v", events)
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("确定后搜索面板应关闭")
	}
}

// TestTableFilterSearchMixedColumns：同一表混合搜索单选列与无搜索多选列：
// 各自面板独立（搜索列有输入框/Radio，无搜索列保持旧 Checkbox 面板）、各自
// 提交，列间 AND 与事件顺序正确。
func TestTableFilterSearchMixedColumns(t *testing.T) {
	rows := [][]string{
		{"甲", "研发", "启用"},
		{"乙", "研发", "停用"},
		{"丙", "产品", "启用"},
		{"丁", "测试", "启用"},
	}
	var events []string
	cols := []ant.TableColumn{
		{Title: "姓名", Width: 80},
		{Title: "部门", ID: "dept", Width: 140, FilterSingle: true, FilterSearch: true,
			Filters:  []ant.TableFilterItem{{Label: "研发 Research", Value: "研发"}, {Label: "产品 Product", Value: "产品"}, {Label: "测试 QA", Value: "测试"}},
			OnFilter: func(v string, row []string) bool { return row[1] == v },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
		{Title: "状态", ID: "st", Width: 100,
			Filters:  []ant.TableFilterItem{{Label: "启用", Value: "启用"}, {Label: "停用", Value: "停用"}},
			OnFilter: func(v string, row []string) bool { return row[2] == v },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
	}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 640, 380)
	defer tt.Close()
	// 部门（搜索单选）：输入框存在、Radio 2 个（研发/产品命中“研”外? 搜索“研”
	// 只匹配研发 Research；产品面板无 RoleCheckBox）。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	if _, ok := tt.AccessByRole(ui.RoleTextField, tfsSearchLabel("部门")); !ok {
		t.Error("部门搜索列应有搜索框")
	}
	tfsSearchType(tt, "研")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "研发 Research")
	tfClick(t, tt, "研发 Research")
	tt.Frame()
	if tfsCheckedRadioCount(tt) != 1 {
		t.Error("部门选研发应唯一选中")
	}
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲", "乙"}, true)
	tfHasRow(t, tt, []string{"丙", "丁"}, false)

	// 状态（无搜索多选）：面板无 RoleTextField、仍 2 个 RoleCheckBox；可多选。
	tfOpenFilter(t, tt, tfFilterLabel("状态"))
	if tfsRoleCount(tt, ui.RoleTextField) != 0 {
		t.Error("FilterSearch=false 的状态列不应出现搜索框")
	}
	if tfsRoleCount(tt, ui.RoleCheckBox) != 2 || tfsRoleCount(tt, ui.RoleRadio) != 0 {
		t.Errorf("状态列应仍为 2 个 RoleCheckBox: cb=%d radio=%d", tfsRoleCount(tt, ui.RoleCheckBox), tfsRoleCount(tt, ui.RoleRadio))
	}
	if tfFocusedName(tt) != "启用" {
		t.Errorf("状态列打开首项焦点异常: %q", tfFocusedName(tt))
	}
	tfClick(t, tt, "启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"甲"}, true)
	tfHasRow(t, tt, []string{"乙", "丙", "丁"}, false)
	if !slices.Equal(events, []string{"dept|研发", "st|启用"}) {
		t.Fatalf("混合搜索/普通列事件顺序=%v", events)
	}
	// 重开部门：搜索空、查询重置、研发选中；状态面板依然无搜索。
	tfOpenFilter(t, tt, tfFilterLabel("部门"))
	if sf := tfMustAccess(t, tt, ui.RoleTextField, tfsSearchLabel("部门")); sf.Value != "" {
		t.Errorf("部门重开查询应为空: %q", sf.Value)
	}
	if !tfMustAccess(t, tt, ui.RoleRadio, "研发 Research").Checked {
		t.Error("部门重开应保留研发选中")
	}
	tfsClosePopup(tt)
}

// TestTableFilterSearchPagingSortEmpty：搜索筛选与分页/排序/表格空态组合：
// 搜索+确定提交后页码归 1、分页总数按命中行、排序列与筛选保持；无命中显示
// TableEmpty 空态、漏斗仍激活，清空恢复全部。
func TestTableFilterSearchPagingSortEmpty(t *testing.T) {
	t.Run("pagination", func(t *testing.T) {
		rows := [][]string{{"张三", "研发"}, {"王五", "研发"}, {"李四", "产品"}, {"孙七", "产品"}, {"赵六", "测试"}, {"周八", "测试"}}
		page := ui.NewSignal(1)
		var pageEvents, filterEvents []string
		cols := []ant.TableColumn{
			{Title: "姓名", Width: 100},
			{Title: "部门", ID: "dept", Width: 140, FilterSearch: true,
				Filters:  []ant.TableFilterItem{{Label: "研发 Research", Value: "研发"}, {Label: "产品 Product", Value: "产品"}, {Label: "测试 QA", Value: "测试"}},
				OnFilter: func(v string, row []string) bool { return row[1] == v },
				OnFilterChange: func(id string, vals []string) {
					filterEvents = append(filterEvents, id+"|"+strings.Join(vals, ","))
				}},
		}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2), ant.TableCurrent(page),
				ant.TableOnPageChange(func(p int) { pageEvents = append(pageEvents, fmt.Sprint(p)) }))
		}, 600, 400)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		if err := tt.Click("3"); err != nil {
			t.Fatalf("翻到第 3 页失败: %v", err)
		}
		tt.Frame()
		if page.Peek() != 3 {
			t.Fatalf("准备：page=%d want 3", page.Peek())
		}
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "研发")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "研发 Research")
		tfClick(t, tt, "研发 Research")
		tt.Frame()
		tfClickConfirm(t, tt)
		if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"3"}) {
			t.Errorf("搜索筛选确定应归页 1 且不触发 OnPageChange: page=%d pageEvents=%v", page.Peek(), pageEvents)
		}
		if !slices.Equal(filterEvents, []string{"dept|研发"}) {
			t.Errorf("筛选回调=%v", filterEvents)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "2"); ok {
			t.Error("命中 2 行/pageSize2 后不应再有第 2 页")
		}
		// 重开查询空，清空筛选后恢复 3 页；当前页仍 1、无额外翻页事件。
		tfOpenFilter(t, tt, funnel)
		if sf := tfMustAccess(t, tt, ui.RoleTextField, tfsSearchLabel("部门")); sf.Value != "" {
			t.Errorf("重开查询应为空: %q", sf.Value)
		}
		tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !slices.Equal(filterEvents, []string{"dept|研发", "dept|"}) {
			t.Errorf("清空回调=%v", filterEvents)
		}
		tfHasRow(t, tt, []string{"张三", "王五"}, true)
		if _, ok := tt.AccessByRole(ui.RoleButton, "3"); !ok {
			t.Error("清空搜索筛选后应恢复 3 页分页")
		}
		if page.Peek() != 1 || !slices.Equal(pageEvents, []string{"3"}) {
			t.Errorf("清空后 page=%d pageEvents=%v", page.Peek(), pageEvents)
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
			{Title: "部门", ID: "dept", Width: 140, FilterSearch: true,
				Filters:  []ant.TableFilterItem{{Label: "研发 Research", Value: "研发"}, {Label: "产品 Product", Value: "产品"}},
				OnFilter: func(v string, row []string) bool { return row[1] == v }},
			{Title: "分数", Width: 80, Sortable: true},
		}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 600, 400)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "研发")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "研发 Research")
		tfClick(t, tt, "研发 Research")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三", "王五", "周九"}, true)
		tfHasRow(t, tt, []string{"李四", "孙七"}, false)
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
			t.Errorf("搜索筛选+分数降序应为 张三→周九→王五: %v", tt.Texts())
		}
		// 重开搜索产品并改选（单选/多选均替换? 此列多选：勾选产品需再取消研发才
		// 是“换”；直接勾选产品 → 草稿 [研发,产品]），排序态应保持降序。
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "产品")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "产品 Product")
		tfClick(t, tt, "产品 Product")
		tt.Frame()
		tfClickConfirm(t, tt)
		tfHasRow(t, tt, []string{"张三", "王五", "周九", "李四", "孙七"}, true)
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "分数").Sort; got != ui.SortDescending {
			t.Errorf("搜索/增选产品后排序态应仍为降序: %v", got)
		}
	})

	t.Run("emptyState", func(t *testing.T) {
		var events []string
		cols := tfsSearchStdCols(false)
		cols[0].OnFilterChange = func(id string, vals []string) {
			events = append(events, id+"|"+strings.Join(vals, ","))
		}
		rows := [][]string{{"研发", "甲"}, {"产品", "乙"}}
		tt := tfNewTester(func() { ant.Table(cols, rows, ant.TableEmpty("没有数据")) }, 600, 400)
		defer tt.Close()
		funnel := tfFilterLabel("部门")
		// 测试 QA 有筛选项但 rows 无测试项；搜索“测试”并选它 → 表格空态、漏斗激活。
		tfOpenFilter(t, tt, funnel)
		tfsSearchType(tt, "测试")
		tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
		tfClick(t, tt, "测试 QA")
		tt.Frame()
		tfClickConfirm(t, tt)
		if !tt.HasExactText("没有数据") || tt.HasExactText("甲") || tt.HasExactText("乙") {
			t.Errorf("搜索筛选无命中应显示表格空态且无行: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|测试"}) {
			t.Errorf("空态筛选回调=%v", events)
		}
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, funnel).Bounds) == 0 {
			t.Error("无命中但筛选值非空，漏斗应保持激活")
		}
		// 重开查询空、全部选项恢复、测试选中；Reset + 确定 → 全部行恢复、漏斗失活。
		tfOpenFilter(t, tt, funnel)
		if sf := tfMustAccess(t, tt, ui.RoleTextField, tfsSearchLabel("部门")); sf.Value != "" {
			t.Errorf("空态重开查询应为空: %q", sf.Value)
		}
		tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
		if !tfMustAccess(t, tt, ui.RoleCheckBox, "测试 QA").Checked {
			t.Error("重开时测试应选中")
		}
		tfClickReset(t, tt)
		tfClickConfirm(t, tt)
		if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("没有数据") {
			t.Errorf("清空搜索筛选后应恢复全部行并移除空态: %v", tt.Texts())
		}
		if !slices.Equal(events, []string{"dept|测试", "dept|"}) {
			t.Errorf("清空回调=%v", events)
		}
		if tfBluePixels(tt.Image(), tfMustAccess(t, tt, ui.RoleButton, funnel).Bounds) != 0 {
			t.Error("清空筛选后漏斗应失活")
		}
	})
}

// TestTableFilterSearchVirtualScrollX：R16 虚拟+仅 ScrollX 横滚路径上搜索筛选：
// 横滚 MaxX 后经表头焦点 reveal 打开面板（搜索框自动获焦），输入→↓→Space→
// Tab→确定提交单值；重建后仅命中行、限高保持、表头/正文回起点对齐。
func TestTableFilterSearchVirtualScrollX(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "部门", ID: "dept", Width: 120, Sortable: true, FilterSingle: true, FilterSearch: true,
			Filters:  []ant.TableFilterItem{{Label: "研发 Research", Value: "研发"}, {Label: "产品 Product", Value: "产品"}, {Label: "测试 QA", Value: "测试"}},
			OnFilter: func(v string, row []string) bool { return row[1] == v },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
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
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	tvsxScroll(tt, 2000, 0)
	if fb := tfMustAccess(t, tt, ui.RoleButton, funnel); fb.Bounds.X > 24 {
		t.Fatalf("准备：MaxX 后部门漏斗应在视口外: %+v", fb.Bounds)
	}
	if err := tt.Focus(funnel); err != nil {
		t.Fatalf("横滚后漏斗应可聚焦: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if fb := tfMustAccess(t, tt, ui.RoleButton, funnel); fb.Bounds.W <= 0 || fb.Bounds.X < 24 || fb.Bounds.X+fb.Bounds.W > 576 {
		t.Errorf("横滚后聚焦漏斗应经表头 reveal 落回视口: %+v", fb.Bounds)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); !sf.Focused || sf.Value != "" || sf.Placeholder != tfsSearchText() {
		t.Fatalf("虚拟横滚搜索面板应打开且搜索框获焦: %+v", sf)
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, tfsSearchLabel("部门")); !ok {
		t.Fatal("虚拟横滚面板缺少搜索框")
	}
	tfsSearchType(tt, "测试")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "测试 QA")
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if f := tfFocusedName(tt); f != "测试 QA" {
		t.Fatalf("虚拟搜索面板 ↓ 应到测试 QA: %q", f)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tfMustAccess(t, tt, ui.RoleRadio, "测试 QA").Checked || tfsCheckedRadioCount(tt) != 1 {
		t.Error("虚拟搜索面板 Space 应唯一选中测试 QA")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfResetLabel() {
		t.Fatalf("仅一个可见选项时 Tab 1 应到重置: %q", f)
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if f := tfFocusedName(tt); f != tfConfirmLabel() {
		t.Fatalf("Tab 2 应到确定: %q", f)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); ok {
		t.Error("虚拟搜索确定后应关闭面板")
	}
	if !slices.Equal(events, []string{"dept|测试"}) {
		t.Fatalf("虚拟搜索单值回调=%v", events)
	}
	tfHasRow(t, tt, []string{"成员003", "成员006"}, true)
	tfHasRow(t, tt, []string{"成员001", "成员002", "成员004"}, false)
	if tt.HasExactText("成员060") {
		t.Errorf("筛选后虚拟列表仍只应构建少量行")
	}
	if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 200, 1.5) || !tfxNear(lb.W, 550, 1.5) {
		t.Errorf("虚拟搜索筛选后主体应仍 W550 H200: %+v", lb)
	}
	if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "成员003").X; !tfxNear(nx, 41, 1.5) || !tfxNear(nx, rx, 1.5) {
		t.Errorf("筛选重建后虚拟表头/正文应回起点对齐: 名称=%v 成员003=%v", nx, rx)
	}
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" {
		t.Errorf("虚拟搜索重开查询应为空: %q", sf.Value)
	}
}

// TestTableFilterSearchRTL：构建期 RTL + 固定左右列 + 搜索单选筛选：搜索面板
// 可打开/输入/点选/确定、回调单值、行结果正确且固定列表头不漂移；重开查询清空。
func TestTableFilterSearchRTL(t *testing.T) {
	var events []string
	cols := []ant.TableColumn{
		{Title: "名称", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "部门", ID: "dept", Width: 140, FilterSingle: true, FilterSearch: true,
			Filters:  []ant.TableFilterItem{{Label: "研发 Research", Value: "研发"}, {Label: "产品 Product", Value: "产品"}, {Label: "测试 QA", Value: "测试"}},
			OnFilter: func(v string, row []string) bool { return row[1] == v },
			OnFilterChange: func(id string, vals []string) {
				events = append(events, id+"|"+strings.Join(vals, ","))
			}},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedRight},
	}
	tt := rtlNewTester(func() { ant.Table(cols, tfsOldRows()) }, 600, 380)
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	name0 := tfxRect(t, tt, "名称")
	tfOpenFilter(t, tt, funnel)
	sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
	if !sf.Focused || sf.Placeholder != tfsSearchText() || sf.Value != "" {
		t.Fatalf("RTL 搜索面板搜索框异常: %+v", sf)
	}
	tfsSearchType(tt, "测试")
	tfsSearchOnlyOption(t, tt, ui.RoleRadio, "测试 QA")
	tfClick(t, tt, "测试 QA")
	tt.Frame()
	if tfsCheckedRadioCount(tt) != 1 {
		t.Error("RTL 搜索单选应唯一选中")
	}
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|测试"}) {
		t.Fatalf("RTL 搜索单选回调=%v", events)
	}
	tfHasRow(t, tt, []string{"赵六", "周八"}, true)
	tfHasRow(t, tt, []string{"张三", "李四", "王五", "孙七"}, false)
	if got := tfxRect(t, tt, "名称"); !tfxNear(got.X, name0.X, 0.75) || !tfxNear(got.X+got.W, name0.X+name0.W, 0.75) {
		t.Errorf("RTL 固定列表头不应因搜索筛选移动: %+v → %+v", name0, got)
	}
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || !sf.Focused {
		t.Errorf("RTL 重开查询应为空并获焦: %+v", sf)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	tfsClosePopup(tt)
	if !tt.Focused(funnel) {
		t.Error("RTL 搜索 Esc 后焦点应回漏斗")
	}
}

// TestTableFilterSearchCompactSize：紧凑档 TableSize(ant.Small) 下搜索面板仍
// 有搜索框/占位/焦点/输入/可见项过滤与确定；提交后过滤正确，重开查询清空。
func TestTableFilterSearchCompactSize(t *testing.T) {
	var events []string
	cols := tfsSearchStdCols(false)
	cols[0].OnFilterChange = func(id string, vals []string) {
		events = append(events, id+"|"+strings.Join(vals, ","))
	}
	tt := tfNewTester(func() { ant.Table(cols, tfsSearchStdRows(), ant.TableSize(ant.Small)) }, 560, 360)
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	tfOpenFilter(t, tt, funnel)
	sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
	if !sf.Focused || sf.Placeholder != tfsSearchText() || sf.Value != "" || sf.Bounds.W <= 0 || sf.Bounds.H <= 0 {
		t.Fatalf("紧凑档搜索框异常: %+v", sf)
	}
	tfsSearchType(tt, "产品")
	only := tfMustAccess(t, tt, ui.RoleCheckBox, "产品 Product")
	if only.Bounds.W <= 0 || only.Bounds.H <= 0 {
		t.Errorf("紧凑档搜索可见项应有几何: %+v", only.Bounds)
	}
	tfClick(t, tt, "产品 Product")
	tt.Frame()
	tfClickConfirm(t, tt)
	if !slices.Equal(events, []string{"dept|产品"}) {
		t.Fatalf("紧凑档搜索筛选回调=%v", events)
	}
	tfHasRow(t, tt, []string{"乙"}, true)
	tfHasRow(t, tt, []string{"甲", "丙"}, false)
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || !sf.Focused {
		t.Errorf("紧凑档重开搜索框应为空并获焦: %+v", sf)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
	tfsClosePopup(tt)
	if !tt.Focused(funnel) {
		t.Error("紧凑档搜索 Esc 后焦点应回漏斗")
	}
}

// TestTableFilterSearchDarkTheme：暗色主题下搜索框（占位/图标/焦点）、可见项
// 过滤、确定过滤与重开查询重置均正常；搜索不提前改行/回调。
func TestTableFilterSearchDarkTheme(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Dark())
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			ant.Table(tfsSearchStdCols(false), tfsSearchStdRows())
		})
	}, 600, 400)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	defer tt.Close()
	funnel, searchName := tfFilterLabel("部门"), tfsSearchLabel("部门")
	tfOpenFilter(t, tt, funnel)
	sf := tfMustAccess(t, tt, ui.RoleTextField, searchName)
	if !sf.Focused || sf.Placeholder != tfsSearchText() || sf.Value != "" {
		t.Fatalf("暗色主题搜索框异常: %+v", sf)
	}
	tfsSearchType(tt, "测试")
	tfsSearchOnlyOption(t, tt, ui.RoleCheckBox, "测试 QA")
	tfHasRow(t, tt, []string{"甲", "乙", "丙"}, true)
	tfClick(t, tt, "测试 QA")
	tt.Frame()
	tfClickConfirm(t, tt)
	tfHasRow(t, tt, []string{"丙"}, true)
	tfHasRow(t, tt, []string{"甲", "乙"}, false)
	tfOpenFilter(t, tt, funnel)
	if sf := tfMustAccess(t, tt, ui.RoleTextField, searchName); sf.Value != "" || !sf.Focused {
		t.Errorf("暗色主题重开搜索框应为空并获焦: %+v", sf)
	}
	tfsSearchRequireOptions(t, tt, "研发 Research", "产品 Product", "测试 QA")
}

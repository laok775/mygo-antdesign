package ant_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- ShowSearch 测试辅助 -----------------------------------------------

// tssTester 构建 ShowSearch 版旧单值 TreeSelect（440×420、24 边距、380 宽、
// Light、默认 Placeholder「选择部门」；opts 可覆盖）。
func tssTester(t *testing.T, sel *ui.Signal[string], nodes []ant.TreeNode, opts ...ant.ControlOption) *ui.Tester {
	t.Helper()
	all := append([]ant.ControlOption{
		ant.TreeSelectShowSearch(),
		ant.Placeholder("选择部门"),
	}, opts...)
	return tscOldTester(t, sel, nodes, all...)
}

func tssCombo(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	a, ok := uiuxSelAccessItem(tt, ui.RoleComboBox, "")
	if !ok {
		t.Fatalf("未找到 ShowSearch RoleComboBox：Access=%+v", tt.AccessAll())
	}
	return a
}

// tssInputValue 返回输入框的当前文本（无障碍 RoleComboBox.Value；TextInput
// 的文本不是普通 Text 节点，HasText/Texts 不包含它）。
func tssInputValue(t *testing.T, tt *ui.Tester) string {
	t.Helper()
	return tssCombo(t, tt).Value
}

func tssOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	a := tssCombo(t, tt)
	tcbClickAt(tt, a.Bounds.Center())
	uiuxSelSettle(tt)
	if !tssPopupOpen(tt) {
		t.Fatal("点击搜索触发器后未打开 RolePopup")
	}
}

func tssPopupOpen(tt *ui.Tester) bool {
	_, ok := uiuxSelAccessItem(tt, ui.RolePopup, "")
	return ok
}

func tssClearVisible(tt *ui.Tester) bool {
	_, ok := tt.Find(ant.DefaultLocale().ClearSelect)
	return ok
}

func tssClickClear(t *testing.T, tt *ui.Tester) bool {
	t.Helper()
	r, ok := tt.Find(ant.DefaultLocale().ClearSelect)
	if !ok {
		return false
	}
	tcbClickAt(tt, r.Center())
	return true
}

// tssBackspace 逐个删除 text 中的 rune（测试清空查询用）。
func tssBackspace(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	for range []rune(text) {
		tt.Key(0, ui.KeyBackspace)
	}
	tcbReplay(tt)
}

// tssTreeFocused 报告键盘焦点是否在树（RoleTree 或 RoleTreeItem）上。
func tssTreeFocused(tt *ui.Tester) bool {
	for _, a := range tt.AccessAll() {
		if a.Focused && (a.Role == ui.RoleTree || a.Role == ui.RoleTreeItem) {
			return true
		}
	}
	return false
}

// ---- 1. 默认未开 ShowSearch 与 Checked 忽略：hash / 行为不变 ----------------

// TestUIUXTreeSelectSearchDefaultUnchanged 锁定默认像素/行为：未传 ShowSearch 时
// 旧 TreeSelect 整图 hash 仍为空 76367f88af74a6f2 / 选中 fe 648149a23b015df4；
// 只传搜索相关选项不开开关也逐字节不变；TreeSelectChecked 传入搜索选项仍保持
// 原默认 hash（不支持搜索并忽略这些选项）。
func TestUIUXTreeSelectSearchDefaultUnchanged(t *testing.T) {
	oldRender := func(opts ...ant.ControlOption) *ui.Tester {
		return tscOldTester(t, ui.NewSignal(""), tcbNodes(), opts...)
	}
	t.Run("old-empty", func(t *testing.T) {
		tt := oldRender()
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x76367f88af74a6f2 {
			t.Errorf("旧单值空选择 hash=%016x，want 76367f88af74a6f2", got)
		}
	})
	t.Run("old-selected", func(t *testing.T) {
		tt := tscOldTester(t, ui.NewSignal("fe"), tcbNodes())
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x648149a23b015df4 {
			t.Errorf("旧单值选中 fe hash=%016x，want 648149a23b015df4", got)
		}
	})
	t.Run("search-options-without-show", func(t *testing.T) {
		for _, opts := range [][]ant.ControlOption{
			{ant.TreeSelectTreeNodeFilterProp("key")},
			{ant.TreeSelectFilterTreeNode(func(string, ant.TreeNode) bool { return true })},
			{ant.TreeSelectFilterTreeNode(nil), ant.TreeSelectTreeNodeFilterProp("key")},
		} {
			tt := oldRender(opts...)
			got := tcbImageHash(tt.Image())
			tt.Close()
			if got != 0x76367f88af74a6f2 {
				t.Errorf("仅传搜索选项（未开 ShowSearch）hash=%016x，want 76367f88af74a6f2", got)
			}
		}
	})
	t.Run("checked-ignores-search-options", func(t *testing.T) {
		defH, defOpen := tscSceneHashes(t, []string{"fe"})
		sH, sOpen := tscSceneHashes(t, []string{"fe"},
			ant.TreeSelectShowSearch(),
			ant.TreeSelectTreeNodeFilterProp("key"),
			ant.TreeSelectFilterTreeNode(func(string, ant.TreeNode) bool { return true }),
		)
		if sH != defH || sOpen != defOpen {
			t.Errorf("TreeSelectChecked 搜索选项未忽略：closed %016x/%016x open %016x/%016x", sH, defH, sOpen, defOpen)
		}
		set := ui.NewSet("fe")
		tt := tscTester(t, set, tcbNodes(), ant.TreeSelectShowSearch())
		defer tt.Close()
		if _, ok := uiuxSelAccessItem(tt, ui.RoleComboBox, ""); ok {
			t.Error("TreeSelectChecked 不应出现 ShowSearch RoleComboBox")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, ""); !ok || a.Role != ui.RolePopUpButton {
			t.Error("TreeSelectChecked 触发器角色应保持 RolePopUpButton")
		}
	})
}

// ---- 2. ShowSearch 触发器：Role/名字/焦点/打开/尺寸/Invalid/Warning ---------

// TestUIUXTreeSelectSearchTrigger 验证搜索触发器：可编辑 RoleComboBox（不再是
// RolePopUpButton；默认读屏名 Locale.SelectSearchLabel、AriaLabel 覆盖、Placeholder
// 沿用），点击聚焦并打开浮层、Expanded 跟随；Size 三档高度；Invalid/Warning 描边。
func TestUIUXTreeSelectSearchTrigger(t *testing.T) {
	t.Run("role-label-placeholder-focus-expanded", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := tssTester(t, sel, tcbNodes())
		defer tt.Close()
		combo := tssCombo(t, tt)
		if combo.Name != ant.DefaultLocale().SelectSearchLabel {
			t.Errorf("默认读屏名=%q，want %q", combo.Name, ant.DefaultLocale().SelectSearchLabel)
		}
		if combo.Placeholder != "选择部门" {
			t.Errorf("Placeholder=%q，want 选择部门", combo.Placeholder)
		}
		if combo.Expanded {
			t.Error("初始 Expanded 应为 false")
		}
		if _, ok := uiuxSelAccessItem(tt, ui.RolePopUpButton, ""); ok {
			t.Error("ShowSearch 触发器不应仍是 RolePopUpButton")
		}
		if combo.Bounds.H < 30 {
			t.Errorf("Middle 输入框高=%.1f，want 约 32", combo.Bounds.H)
		}
		tssOpen(t, tt)
		combo = tssCombo(t, tt)
		if !combo.Focused {
			t.Error("点击后输入框未获得焦点")
		}
		if !combo.Expanded {
			t.Error("打开浮层后 Expanded 应为 true")
		}
		if n := tcbRoleCount(tt.AccessAll(), ui.RoleTree); n != 1 {
			t.Errorf("打开后 RoleTree 数量=%d，want 1", n)
		}
		// 空选中全树：rd 折叠 → 仅 rd/pm 可见；全树浏览不按显示文本过滤。
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "产品部") {
			t.Error("空选中打开后应显示完整根节点")
		}
		if sel.Peek() != "" {
			t.Errorf("打开搜索浮层改了 selected=%q", sel.Peek())
		}
	})

	t.Run("selected-displays-label-when-closed", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := tssTester(t, sel, tcbNodes())
		defer tt.Close()
		if got := tssInputValue(t, tt); got != "前端组" {
			t.Errorf("关闭态输入 Value=%q，应显示当前选中 Label 前端组", got)
		}
		combo := tssCombo(t, tt)
		if combo.Expanded {
			t.Error("关闭态 Expanded 应为 false")
		}
	})

	t.Run("aria-label", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := tssTester(t, sel, tcbNodes(), ant.AriaLabel("部门"))
		defer tt.Close()
		if got := tssCombo(t, tt).Name; got != "部门" {
			t.Errorf("AriaLabel 读屏名=%q，want 部门", got)
		}
	})

	t.Run("size-heights", func(t *testing.T) {
		heights := map[string]float32{}
		for name, opt := range map[string]ant.ControlOption{
			"Small": ant.Size(ant.Small),
			"Large": ant.Size(ant.Large),
		} {
			tt := tssTester(t, ui.NewSignal(""), tcbNodes(), opt)
			heights[name] = tssCombo(t, tt).Bounds.H
			tt.Close()
		}
		if !(heights["Small"] < 32 && heights["Large"] > 32) {
			t.Errorf("ShowSearch 触发器高度未随 Size 变化：%v（want Small<32<Large）", heights)
		}
	})

	t.Run("invalid-warning-border", func(t *testing.T) {
		probe := func(opts ...ant.ControlOption) (red, gold bool) {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(20)).Children(func() {
					ant.TreeSelect(ui.NewSignal(""), tcbNodes(),
						append([]ant.ControlOption{ant.TreeSelectShowSearch()}, opts...)...)
				})
			}, 640, 80)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			img := tt.Image()
			for dx := 0; dx < 5; dx++ {
				for dy := 14; dy < 20; dy++ {
					c := img.RGBAAt(20+dx, 20+dy)
					if reddish(c) {
						red = true
					}
					if goldish(c) {
						gold = true
					}
				}
			}
			tt.Close()
			return red, gold
		}
		if red, _ := probe(); red {
			t.Error("默认 ShowSearch 描边不应是错误红")
		}
		if red, _ := probe(ant.Invalid(true)); !red {
			t.Error("ShowSearch + Invalid(true) 应显示错误红描边")
		}
		if _, gold := probe(ant.Warning()); !gold {
			t.Error("ShowSearch + Warning() 应显示警告黄描边")
		}
	})
}

// ---- 3. 有值初始 / 打开浏览：显示真值、不按标签过滤、选中路径展开高亮 ---------

// TestUIUXTreeSelectSearchInitialBrowse 验证有值初始关闭态显示选中 Label；打开
// 浏览时仍显示真值但**不**以该文本过滤（整棵当前展开树显示，选中路径 rd 自动
// 展开、fe 高亮）；再次点击触发器关闭；不回调、不改值。
func TestUIUXTreeSelectSearchInitialBrowse(t *testing.T) {
	sel := ui.NewSignal("fe")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Fatal("初始关闭态未显示选中 Label 前端组")
	}
	tssOpen(t, tt)
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("打开浏览态输入 Value=%q，仍应显示当前真值 前端组", got)
	}
	// 整棵树（选中路径 rd 自动展开）：rd/fe/be/pm 都可访问，未被“前端组”过滤。
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("打开浏览态应显示完整树（%s 缺失）", name)
		}
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Errorf("打开后当前选中 fe 应高亮：Selected=%v ok=%v", a.Selected, ok)
	}
	if sel.Peek() != "fe" || fired != 0 {
		t.Errorf("打开浏览改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
	// 再次点击触发器（输入框）关闭。
	combo := tssCombo(t, tt)
	tcbClickAt(tt, combo.Bounds.Center())
	uiuxSelSettle(tt)
	if tssPopupOpen(tt) {
		t.Error("再次点击搜索触发器后浮层未关闭")
	}
	if tssInputValue(t, tt) != "前端组" || sel.Peek() != "fe" || fired != 0 {
		t.Errorf("关闭后输入/值/回调不一致：sel=%q fired=%d", sel.Peek(), fired)
	}
}

// ---- 4. 默认 Label 过滤：中文子串、大小写不敏感、父命中带子树、子命中带祖先 --

// TestUIUXTreeSelectSearchFilterByLabel 验证默认 label 过滤：父 Label 命中（研发）
// 连带完整子树 fe/be 并自动展开 rd；子 Label 命中（前端）只保留祖先 rd + 子 fe；
// 清空查询还原完整树；全程不写 selected、不 OnChange。英文 Label 大小写不敏感。
func TestUIUXTreeSelectSearchFilterByLabel(t *testing.T) {
	t.Run("chinese-parent-and-child", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("研发")
		tcbReplay(tt)
		if got := tssInputValue(t, tt); got != "研发" {
			t.Errorf("输入框 Value=%q，应显示查询文本 研发", got)
		}
		for _, name := range []string{"研发中心", "前端组", "后端组"} {
			if !tscHasRow(tt, name) {
				t.Errorf("父命中“研发”应带完整子树：缺少 %s", name)
			}
		}
		if tscHasRow(tt, "产品部") {
			t.Error("父命中时不应显示不相关节点 产品部")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || !a.Selected {
			t.Errorf("首命中父节点应高亮：Selected=%v ok=%v", a.Selected, ok)
		}
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("过滤写了 selected/回调：sel=%q fired=%d", sel.Peek(), fired)
		}

		// 清空查询（退格）→ 全树还原（rd 搜索临时展开收起）。
		tssBackspace(t, tt, "研发")
		if got := tssInputValue(t, tt); got != "" {
			t.Errorf("退格清空后输入框 Value=%q，want 空", got)
		}
		if tscHasRow(tt, "前端组") {
			t.Error("清空查询后搜索临时展开应收起（空选中且原 rd 折叠）")
		}
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "产品部") {
			t.Error("清空查询后未还原完整根树")
		}

		// 子命中：只保留祖先 rd + 子 fe，be/pm 隐藏；首命中 fe 高亮。
		tt.Type("前端")
		tcbReplay(tt)
		if tscHasRow(tt, "后端组") || tscHasRow(tt, "产品部") {
			t.Error("子命中“前端”不应显示未命中的 be/pm")
		}
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "前端组") {
			t.Error("子命中应保留祖先 rd 与命中子 fe")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
			t.Errorf("首命中子节点 fe 应高亮：Selected=%v ok=%v", a.Selected, ok)
		}
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("子命中过滤改了值：sel=%q fired=%d", sel.Peek(), fired)
		}
	})

	t.Run("case-insensitive-label", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "Alpha", Key: "a", Children: []ant.TreeNode{
				{Label: "Beta", Key: "b"},
			}},
			{Label: "Gamma", Key: "g"},
		}
		sel := ui.NewSignal("")
		tt := tssTester(t, sel, nodes)
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("aLpHa")
		tcbReplay(tt)
		if !tscHasRow(tt, "Alpha") || tscHasRow(tt, "Gamma") {
			t.Error("Label 过滤应大小写不敏感并只留命中父+子树")
		}
	})
}

// ---- 5. key 过滤 / 非法 prop 回落 label / 空 Label 回退 key -----------------

// TestUIUXTreeSelectSearchFilterByKey 验证 TreeSelectTreeNodeFilterProp("key")
// 按有效 Key 大小写不敏感子串匹配；非法 prop 回落 label（所以按 key 查询无命中）；
// Label 空回退 Key 参与默认 label 匹配。
func TestUIUXTreeSelectSearchFilterByKey(t *testing.T) {
	t.Run("key-case-insensitive", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(),
			ant.TreeSelectTreeNodeFilterProp("key"), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("FE")
		tcbReplay(tt)
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "前端组") {
			t.Error("key 过滤 FE 应保留祖先 rd 与 fe")
		}
		if tscHasRow(tt, "后端组") || tscHasRow(tt, "产品部") {
			t.Error("key 过滤 FE 不应显示 be/pm")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
			t.Errorf("key 命中 fe 应高亮：Selected=%v ok=%v", a.Selected, ok)
		}
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("key 过滤写了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
		tssBackspace(t, tt, "FE")
		tt.Type("RD")
		tcbReplay(tt)
		for _, name := range []string{"研发中心", "前端组", "后端组"} {
			if !tscHasRow(tt, name) {
				t.Errorf("key 命中父 RD 应带完整子树：缺少 %s", name)
			}
		}
		if tscHasRow(tt, "产品部") {
			t.Error("key 命中父 RD 不应显示 pm")
		}
	})

	t.Run("invalid-prop-falls-back-label", func(t *testing.T) {
		tt := tssTester(t, ui.NewSignal(""), tcbNodes(), ant.TreeSelectTreeNodeFilterProp("value"))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("FE")
		tcbReplay(tt)
		if !tt.HasText(ant.DefaultLocale().NoMatches) {
			t.Error("非法 prop 应回落 label：按 key 的 FE 无命中，显示 NoMatches")
		}
		if tscHasRow(tt, "研发中心") {
			t.Error("非法 prop 回落 label 后不应命中 key 节点")
		}
	})

	t.Run("empty-label-falls-back-key", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "", Key: "empty"},
			{Label: "Beta", Key: "beta"},
		}
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, nodes, ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("EMPTY")
		tcbReplay(tt)
		if n := tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem); n != 1 {
			t.Fatalf("空 Label 回退 Key 后应只留 1 行，实际 %d：%+v", n, tt.AccessAll())
		}
		if tscHasRow(tt, "Beta") {
			t.Error("空 Label 回退 Key 过滤不应显示 Beta")
		}
		tt.Key(0, ui.KeyEnter)
		tcbReplay(tt)
		if sel.Peek() != "empty" || fired != 1 {
			t.Errorf("空 Label 回退 Key 命中后 Enter：sel=%q fired=%d，want empty/1", sel.Peek(), fired)
		}
		if got := tssInputValue(t, tt); got != "empty" {
			t.Errorf("空 Label 节点提交后输入 Value=%q，应回退显示有效 Key empty", got)
		}
	})
}

// ---- 6. 自定义过滤函数：优先于 prop、去空白输入、父命中带子树、nil 忽略 ------

// TestUIUXTreeSelectSearchFilterCustom 验证 TreeSelectFilterTreeNode：函数优先于
// TreeSelectTreeNodeFilterProp；input 为去首尾空白的查询；父命中带全子树；nil 忽略
// 回落到 prop；查询不改值不回调。
func TestUIUXTreeSelectSearchFilterCustom(t *testing.T) {
	nodes := []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be"},
		}},
		{Label: "运营中心", Key: "ops", Children: []ant.TreeNode{
			{Label: "运营一组", Key: "op1"},
			{Label: "运营二组", Key: "op2"},
		}},
		{Label: "产品部", Key: "pm"},
	}
	t.Run("function-wins-over-key-prop", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		inputs := map[string]bool{}
		fn := func(input string, node ant.TreeNode) bool {
			inputs[input] = true
			return input == "go" && (node.Key == "be" || node.Key == "op1")
		}
		tt := tssTester(t, sel, nodes,
			ant.TreeSelectTreeNodeFilterProp("key"),
			ant.TreeSelectFilterTreeNode(fn),
			ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type(" go ")
		tcbReplay(tt)
		if !inputs["go"] {
			t.Errorf("自定义 fn 未收到去空白的输入 go：inputs=%v", inputs)
		}
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "后端组") ||
			!tscHasRow(tt, "运营中心") || !tscHasRow(tt, "运营一组") {
			t.Error("自定义函数命中 be/op1 应保留祖先 rd/ops 与自身")
		}
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "运营二组") || tscHasRow(tt, "产品部") {
			t.Error("自定义函数未命中的 fe/op2/pm 不应显示（函数优先于 key prop）")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "后端组"); !ok || !a.Selected {
			t.Errorf("自定义函数首命中 be 应高亮：Selected=%v ok=%v", a.Selected, ok)
		}
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("自定义过滤改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
	})

	t.Run("parent-match-keeps-whole-subtree", func(t *testing.T) {
		sel := ui.NewSignal("")
		fn := func(input string, node ant.TreeNode) bool { return input == "ops" && node.Key == "ops" }
		tt := tssTester(t, sel, nodes, ant.TreeSelectFilterTreeNode(fn))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("ops")
		tcbReplay(tt)
		for _, name := range []string{"运营中心", "运营一组", "运营二组"} {
			if !tscHasRow(tt, name) {
				t.Errorf("父命中 ops 应带全部子树：缺少 %s", name)
			}
		}
		if tscHasRow(tt, "研发中心") || tscHasRow(tt, "产品部") {
			t.Error("父命中 ops 不应显示 rd/pm")
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "运营中心"); !ok || !a.Selected {
			t.Errorf("父命中 ops 应高亮：Selected=%v ok=%v", a.Selected, ok)
		}
		tt.Key(0, ui.KeyEnter)
		tcbReplay(tt)
		if sel.Peek() != "ops" {
			t.Errorf("父命中 ops Enter 后 selected=%q，want ops", sel.Peek())
		}
	})

	t.Run("nil-falls-back-prop", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := tssTester(t, sel, tcbNodes(),
			ant.TreeSelectTreeNodeFilterProp("key"),
			ant.TreeSelectFilterTreeNode(nil))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("be")
		tcbReplay(tt)
		if !tscHasRow(tt, "后端组") || tscHasRow(tt, "前端组") || tscHasRow(tt, "产品部") {
			t.Error("nil 自定义函数应回落 key prop：只留 rd/be")
		}
	})
}

// ---- 7. 无命中空态：NoMatches、Enter 不提交、退格恢复全树 --------------------

// TestUIUXTreeSelectSearchEmptyState 验证过滤无命中时浮层保持打开并显示可读
// Locale.NoMatches（非静默空白）；无高亮时 Enter 不提交/不关闭/不写任意文本；
// 退格清空查询恢复全树与选中高亮；Esc 仍可关闭并恢复真值。
func TestUIUXTreeSelectSearchEmptyState(t *testing.T) {
	sel := ui.NewSignal("fe")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	tt.Type("zzz")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "zzz" {
		t.Errorf("无命中查询输入 Value=%q，want zzz", got)
	}
	if !tssPopupOpen(tt) {
		t.Error("无命中时浮层不应关闭")
	}
	if !tt.HasText(ant.DefaultLocale().NoMatches) {
		t.Error("无命中时应显示 Locale.NoMatches 空态")
	}
	if tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem) != 0 {
		t.Error("无命中时不应有可见 TreeItem")
	}
	if _, ok := uiuxSelAccessItem(tt, ui.RoleTree, ""); ok {
		t.Error("无命中时不应显示 RoleTree（由空态替代）")
	}
	tt.Key(0, ui.KeyEnter)
	tcbReplay(tt)
	if sel.Peek() != "fe" || fired != 0 || !tssPopupOpen(tt) {
		t.Errorf("无命中 Enter 不应提交/关闭/回调：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
	}
	if tt.HasText(ant.DefaultLocale().NoMatches) == false {
		t.Error("无命中 Enter 后应仍停留在空态")
	}

	// 退格清空查询 → 全树恢复、选中路径 rd 展开、fe 高亮、空态消失。
	tssBackspace(t, tt, "zzz")
	if tt.HasText(ant.DefaultLocale().NoMatches) {
		t.Error("清空查询后应移除 NoMatches 空态")
	}
	if tssInputValue(t, tt) != "" {
		t.Error("清空查询后输入框应为空")
	}
	if !tscHasRow(tt, "前端组") {
		t.Error("清空查询后应恢复树")
	}
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("清空查询后全树缺少 %s", name)
		}
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Errorf("清空查询后当前选中 fe 应高亮：Selected=%v ok=%v", a.Selected, ok)
	}

	// 重新输入无命中再 Esc：关闭并恢复显示真值。
	tt.Type("zzz")
	tcbReplay(tt)
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)
	if tssPopupOpen(tt) {
		t.Error("Esc 未关闭无命中浮层")
	}
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("Esc 关闭后输入 Value=%q，未恢复显示当前真值 前端组", got)
	}
	if sel.Peek() != "fe" || fired != 0 {
		t.Errorf("无命中 Esc 改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
}

// ---- 8. 输入焦点下 ↑↓/Home/End 导航过滤视图、Enter 提交当前高亮 -------------

// TestUIUXTreeSelectSearchKeyboardNavigation 验证输入框聚焦时 ↑↓/Home/End 在
// 过滤视图上移动高亮（不环绕），不触发 OnChange；Enter 提交当前高亮并关闭。
// 查询“组”命中 fe/be → 过滤视图 [rd(祖先), fe, be]，首命中 fe 高亮。
func TestUIUXTreeSelectSearchKeyboardNavigation(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	tt.Type("组")
	tcbReplay(tt)
	if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") || tscHasRow(tt, "产品部") {
		t.Fatalf("查询“组”过滤视图不对：rows=%v", tt.Texts())
	}
	selectedName := func() string {
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTreeItem && a.Selected {
				return a.Name
			}
		}
		return ""
	}
	if got := selectedName(); got != "前端组" {
		t.Errorf("输入后首命中高亮=%q，want 前端组", got)
	}

	// ↓：fe → be；再 ↓ 保持在 be（不环绕）；↑ 回 fe；再 ↑ 到祖先 rd。
	for i, want := range []string{"后端组", "后端组", "前端组", "研发中心"} {
		key := ui.KeyDown
		if i >= 2 {
			key = ui.KeyUp
		}
		tt.Key(0, key)
		tcbReplay(tt)
		if got := selectedName(); got != want {
			t.Errorf("导航步骤 %d（%v）高亮=%q，want %s", i+1, key, got, want)
		}
		if fired != 0 || sel.Peek() != "" {
			t.Errorf("导航改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
	}
	// Home → 首可见 rd；End → 末可见 be；再 Enter 提交 be。
	tt.Key(0, ui.KeyHome)
	tcbReplay(tt)
	if got := selectedName(); got != "研发中心" {
		t.Errorf("Home 后高亮=%q，want 研发中心", got)
	}
	tt.Key(0, ui.KeyEnd)
	tcbReplay(tt)
	if got := selectedName(); got != "后端组" {
		t.Errorf("End 后高亮=%q，want 后端组", got)
	}
	if sel.Peek() != "" || fired != 0 {
		t.Errorf("Home/End 改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "be" || fired != 1 {
		t.Errorf("Enter 提交高亮后 sel=%q fired=%d，want be/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("Enter 提交后浮层未关闭")
	}
	if got := tssInputValue(t, tt); got != "后端组" {
		t.Errorf("提交后输入 Value=%q，未恢复显示选中 Label 后端组", got)
	}
}

// ---- 9. Enter 提交语义：当前高亮命中；已选只关闭不回调；无高亮不提交 --------

// TestUIUXTreeSelectSearchEnterCommit 验证 Enter 只提交当前高亮命中：父命中 rd
// 可提交；重新打开后 Enter 提交已选行只关闭且不重复 OnChange；关闭态 Enter 打开
// 浏览（不直接提交）；无命中 Enter 不提交不关闭；已选/未选行为一致。
func TestUIUXTreeSelectSearchEnterCommit(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	tt.Type("研发")
	tcbReplay(tt)
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "rd" || fired != 1 {
		t.Fatalf("Enter 提交父命中后 sel=%q fired=%d，want rd/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("Enter 提交后浮层未关闭")
	}
	if got := tssInputValue(t, tt); got != "研发中心" {
		t.Errorf("提交后输入 Value=%q，未恢复显示研发中心", got)
	}

	// 重开浏览（当前值 rd 高亮），直接 Enter：提交同一个已选行只关闭，不重复回调。
	tssOpen(t, tt)
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "rd" || fired != 1 {
		t.Errorf("已选行 Enter 后 sel=%q fired=%d，want rd/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("已选行 Enter 后浮层应关闭")
	}

	// 关闭态 Enter 只打开浏览，不提交；再 Enter 提交当前高亮（仍是 rd）不回调。
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if !tssPopupOpen(tt) {
		t.Error("关闭态 Enter 应打开浮层浏览")
	}
	if fired != 1 || sel.Peek() != "rd" {
		t.Errorf("关闭态 Enter 不应提交或回调：sel=%q fired=%d", sel.Peek(), fired)
	}
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)

	// 无命中 Enter：不提交、不关闭、不回调，输入文本保留。
	tssOpen(t, tt)
	tt.Type("zzz")
	tcbReplay(tt)
	tt.Key(0, ui.KeyEnter)
	tcbReplay(tt)
	if sel.Peek() != "rd" || fired != 1 || !tssPopupOpen(tt) {
		t.Errorf("无命中 Enter 后 sel=%q fired=%d open=%v，want rd/1/true", sel.Peek(), fired, tssPopupOpen(tt))
	}
	if got := tssInputValue(t, tt); got != "zzz" {
		t.Errorf("无命中 Enter 后输入 Value=%q，查询文本应保留 zzz", got)
	}
}

// ---- 10. 鼠标点击行提交：包括点击首命中/当前高亮/已选行；不重复回调 --------

// TestUIUXTreeSelectSearchMouseClickCommit 验证点击行提交并关闭：过滤后点击
// 已自动高亮的首命中行（fe）仍提交；点击未高亮的 be 行提交；浏览态点击已选
// 高亮行只关闭且不重复 OnChange；switcher 仍只展开不提交。
func TestUIUXTreeSelectSearchMouseClickCommit(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	tt.Type("组")
	tcbReplay(tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Fatalf("查询“组”首命中 fe 未高亮：Selected=%v ok=%v", a.Selected, ok)
	}
	// 点击已自动高亮的 fe 行：必须提交并关闭（指针 hover 已撤销 Tree 选中镜像，
	// 所以点击改变 List 选择 → 提交）；恰一次 OnChange。
	tcbClickAt(tt, tcbRow(t, tt, "前端组").Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || fired != 1 {
		t.Fatalf("点击已高亮首命中 fe 后 sel=%q fired=%d，want fe/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("点击行提交后浮层未关闭")
	}

	// 重开 + 再次过滤“组”，点击非高亮的 be 行。
	tssOpen(t, tt)
	tt.Type("组")
	tcbReplay(tt)
	tcbClickAt(tt, tcbRow(t, tt, "后端组").Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "be" || fired != 2 {
		t.Errorf("点击 be 行后 sel=%q fired=%d，want be/2", sel.Peek(), fired)
	}

	// 打开浏览：当前已选 be 高亮；点击 be 已选行应只关闭、不再回调。
	tssOpen(t, tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "后端组"); !ok || !a.Selected {
		t.Fatalf("重开浏览应展开选中路径并高亮 be：Selected=%v ok=%v", a.Selected, ok)
	}
	tcbClickAt(tt, tcbRow(t, tt, "后端组").Center())
	uiuxSelSettle(tt)
	if tssPopupOpen(tt) {
		t.Error("点击已选行后浮层未关闭")
	}
	if sel.Peek() != "be" || fired != 2 {
		t.Errorf("点击已选行后 sel=%q fired=%d，want be/2（不重复 OnChange）", sel.Peek(), fired)
	}

	// switcher 只展开/折叠、不提交不关闭：打开浏览时选中路径 rd 已展开，点
	// rd switcher 先折叠、再点展开；不提交、不关闭、不回调。
	tssOpen(t, tt)
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("搜索浮层点已展开 rd 的 switcher 应折叠它")
	}
	if sel.Peek() != "be" || fired != 2 || !tssPopupOpen(tt) {
		t.Errorf("switcher 折叠点错：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
	}
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("搜索浮层再次点 switcher 未展开 rd")
	}
	if sel.Peek() != "be" || fired != 2 || !tssPopupOpen(tt) {
		t.Errorf("switcher 点错：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
	}
}

// ---- 11. 关闭路径：Esc / 外部点击 / 再次点触发器，恢复真值不改值 -----------

// TestUIUXTreeSelectSearchClosePaths 验证有查询时 Esc、外部点击、再次点触发器
// 都关闭浮层、恢复显示当前选中 Label（不保留查询或任意输入）、不改 selected、
// 不回调；随后重开显示全树与当前选中路径。
func TestUIUXTreeSelectSearchClosePaths(t *testing.T) {
	sel := ui.NewSignal("fe")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()

	assertRestored := func(reason string) {
		t.Helper()
		if tssPopupOpen(tt) {
			t.Errorf("%s 后浮层未关闭", reason)
		}
		if got := tssInputValue(t, tt); got != "前端组" {
			t.Errorf("%s 后输入 Value=%q，未恢复显示真值 前端组", reason, got)
		}
		if sel.Peek() != "fe" || fired != 0 {
			t.Errorf("%s 改了值/回调：sel=%q fired=%d", reason, sel.Peek(), fired)
		}
	}

	// Esc
	tssOpen(t, tt)
	tt.Type("产品")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "产品" {
		t.Fatalf("输入查询 Value=%q，产品 未生效", got)
	}
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)
	assertRestored("Esc")

	// Esc 关闭后输入仍聚焦：直接键入应替换恢复显示的真值并重新进入过滤，不应把
	// 新字符追加在“前端组”之后导致无命中。
	tt.Type("产品")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "产品" {
		t.Errorf("Esc 后直接键入输入 Value=%q，want 产品（替换真值而不是追加）", got)
	}
	if !tssPopupOpen(tt) || !tscHasRow(tt, "产品部") || tscHasRow(tt, "研发中心") {
		t.Errorf("Esc 后直接键入应重新打开并只显示命中产品部：open=%v", tssPopupOpen(tt))
	}
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)
	assertRestored("Esc 后直接键入再 Esc")

	// 再次点击触发器（此时输入显示 前端组；点击打开不替换文本）
	tssOpen(t, tt)
	tt.Type("产品")
	tcbReplay(tt)
	combo := tssCombo(t, tt)
	tcbClickAt(tt, combo.Bounds.Center())
	uiuxSelSettle(tt)
	assertRestored("再次点触发器")

	// 外部点击
	tssOpen(t, tt)
	tt.Type("产品")
	tcbReplay(tt)
	tcbClickAt(tt, ui.Point{X: 430, Y: 410})
	uiuxSelSettle(tt)
	assertRestored("外部点击")

	// 重开：全树恢复，rd 展开，fe 高亮；输入显示真值。
	tssOpen(t, tt)
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("关闭后重开全树缺少 %s", name)
		}
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Errorf("关闭后重开当前选中 fe 未高亮：Selected=%v ok=%v", a.Selected, ok)
	}
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("关闭后重开输入 Value=%q，未显示真值 前端组", got)
	}
}

// ---- 12. 清空 query 还原全树且保留用户展开；重开不保留旧查询 ----------------

// TestUIUXTreeSelectSearchClearQueryKeepsUserExpanded 验证用户原本展开的 rd 在
// 搜索其他分支（pm）后清空 query 仍保持展开；清空 query 只改过滤/高亮，不改值、
// 不回调；关闭重开不保留旧查询，回到完整树。
func TestUIUXTreeSelectSearchClearQueryKeepsUserExpanded(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	// 用户手动展开 rd。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("用户点 switcher 未展开 rd")
	}
	// 点 switcher 后焦点在树；点击输入框只是把焦点还给输入并保持浮层打开，
	// 不关闭（输入已聚焦时再次点击才关闭）。随后搜索“产品”。
	tcbClickAt(tt, tssCombo(t, tt).Bounds.Center())
	tcbReplay(tt)
	if !tssPopupOpen(tt) {
		t.Fatal("从树点击输入框不应关闭浮层")
	}
	tt.Type("产品")
	tcbReplay(tt)
	if !tscHasRow(tt, "产品部") || tscHasRow(tt, "研发中心") {
		t.Fatalf("搜索“产品”过滤视图不对：%+v", tt.AccessAll())
	}
	// 退格清空 query → 完整树恢复，用户展开的 rd 仍展开（fe 仍可见）。
	tssBackspace(t, tt, "产品")
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("清空 query 后全树缺少 %s（用户展开 rd 应保持）", name)
		}
	}
	if sel.Peek() != "" || fired != 0 {
		t.Errorf("清空 query 改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
	// 再输入查询，关闭后重开：不保留旧查询文本，回到全树。
	tt.Type("研")
	tcbReplay(tt)
	tt.Key(0, ui.KeyEscape)
	uiuxSelSettle(tt)
	tssOpen(t, tt)
	if got := tssInputValue(t, tt); got != "" {
		t.Errorf("关闭重开后输入 Value=%q，不应保留旧查询文本 研", got)
	}
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("重开后完整树缺少 %s", name)
		}
	}
	if fired != 0 || sel.Peek() != "" {
		t.Errorf("查询/关闭/重开改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
}

// ---- 13. AllowClear：清值 + 清 query；仅查询无值不显示；恰一次 OnChange ------

// TestUIUXTreeSelectSearchAllowClear 验证 AllowClear：关闭态清值后输入清空/按钮
// 隐藏/OnChange 一次；仅输入查询但未选值时清除按钮不显示；打开且有值有查询时
// 点击清值同时清 query（关闭则重开显示全树无旧查询），OnChange 一次；不把查询
// 写回 selected。
func TestUIUXTreeSelectSearchAllowClear(t *testing.T) {
	t.Run("closed-clears-value", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.AllowClear(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		if !tssClearVisible(tt) {
			t.Fatal("有值时应显示清除按钮（ClearSelect）")
		}
		if !tssClickClear(t, tt) {
			t.Fatal("未命中清除按钮")
		}
		uiuxSelSettle(tt)
		if sel.Peek() != "" || fired != 1 {
			t.Errorf("关闭态清除后 sel=%q fired=%d，want 空/1", sel.Peek(), fired)
		}
		if got := tssInputValue(t, tt); got != "" {
			t.Errorf("清除后输入 Value=%q，仍显示旧值 前端组", got)
		}
		if tssClearVisible(tt) {
			t.Error("清值后清除按钮应隐藏")
		}
		if tssPopupOpen(tt) {
			t.Error("关闭态清除不应打开浮层")
		}
	})

	t.Run("query-only-no-clear-button", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := tssTester(t, sel, tcbNodes(), ant.AllowClear())
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("研发")
		tcbReplay(tt)
		if tssClearVisible(tt) {
			t.Error("仅输入查询（未选值）时不应显示 AllowClear 清除按钮")
		}
		if sel.Peek() != "" {
			t.Errorf("仅查询改写了 selected=%q", sel.Peek())
		}
	})

	t.Run("open-with-query-clears-both", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.AllowClear(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("研发")
		tcbReplay(tt)
		if !tssClearVisible(tt) {
			t.Fatal("有值且有查询时应仍显示清除按钮")
		}
		if !tssClickClear(t, tt) {
			t.Fatal("未命中清除按钮")
		}
		uiuxSelSettle(tt)
		if sel.Peek() != "" || fired != 1 {
			t.Errorf("有查询时清除后 sel=%q fired=%d，want 空/1", sel.Peek(), fired)
		}
		if got := tssInputValue(t, tt); got != "" {
			t.Errorf("清除值后输入 Value=%q，仍保留旧查询 研发（应同时清 query）", got)
		}
		if tssClearVisible(tt) {
			t.Error("清值后清除按钮应隐藏")
		}
		// 若浮层仍开着，应已是完整树；若已关闭，重开应显示完整树且无旧查询。
		if tssPopupOpen(tt) {
			if !tscHasRow(tt, "产品部") || !tscHasRow(tt, "研发中心") {
				t.Error("清除后仍打开的浮层未恢复完整树")
			}
		} else {
			tssOpen(t, tt)
			if !tscHasRow(tt, "产品部") || !tscHasRow(tt, "研发中心") || tssInputValue(t, tt) != "" {
				t.Error("清除后重开浮层未恢复完整树/旧查询残留")
			}
		}
		if sel.Peek() != "" || fired != 1 {
			t.Errorf("清除后的重开改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
	})
}

// ---- 14. Disabled：禁用输入、不可搜索/开合/清除，程序 Set 仍更新显示 ---------

// TestUIUXTreeSelectSearchDisabled 验证 ShowSearch + Disabled(true)：RoleComboBox
// Disabled、有值显示但不可打开/过滤/清除；程序 Set 更新显示、不回调；点击/键入
// 不进入搜索。
func TestUIUXTreeSelectSearchDisabled(t *testing.T) {
	sel := ui.NewSignal("fe")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.Disabled(true), ant.AllowClear(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	combo := tssCombo(t, tt)
	if !combo.Disabled {
		t.Error("Disabled(true) 时 RoleComboBox 未上报 Disabled")
	}
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("Disabled 时输入 Value=%q，应显示已有选中 Label 前端组", got)
	}
	if tssClearVisible(tt) {
		t.Error("Disabled 时 AllowClear 按钮不应显示")
	}
	tcbClickAt(tt, combo.Bounds.Center())
	uiuxSelSettle(tt)
	if tssPopupOpen(tt) {
		t.Error("Disabled 时点击触发器不应打开浮层")
	}
	tt.Type("研发")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "前端组" || tssPopupOpen(tt) {
		t.Errorf("Disabled 时输入 Value=%q open=%v：不应能键入查询/进入搜索", got, tssPopupOpen(tt))
	}
	if sel.Peek() != "fe" || fired != 0 {
		t.Errorf("Disabled 搜索改值/回调：sel=%q fired=%d", sel.Peek(), fired)
	}
	// 程序 Set 仍更新显示（不清空、不回调）。
	sel.Set("pm")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "产品部" {
		t.Errorf("Disabled 下程序 selected.Set 后输入 Value=%q，未更新显示 产品部", got)
	}
	if sel.Peek() != "pm" || fired != 0 {
		t.Errorf("Disabled 程序 Set 后 sel=%q fired=%d", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("Disabled 程序 Set 不应打开浮层")
	}
}

// ---- 15. 程序 selected.Set：关闭/浏览/活动查询时显示、过滤、高亮一致 ---------

// TestUIUXTreeSelectSearchProgrammaticSet 验证程序写 selected：关闭态直接更新
// 输入显示不回调；打开浏览态同步真值、自动展开新选中路径并高亮；活动查询中
// 程序写值以新真值复位显示/过滤（清除旧查询）并恢复完整树；全程不回调。
func TestUIUXTreeSelectSearchProgrammaticSet(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()

	// 关闭态
	sel.Set("fe")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "前端组" || tssPopupOpen(tt) || fired != 0 {
		t.Errorf("关闭态程序 Set 后输入 Value=%q / 开合/回调不一致：fired=%d", got, fired)
	}
	sel.Set("pm")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "产品部" || fired != 0 {
		t.Errorf("关闭态程序 Set pm 后输入 Value=%q，显示未更新", got)
	}

	// 打开浏览态：程序 Set fe → 显示 前端组、展开 rd、fe 高亮、整树仍显示。
	tssOpen(t, tt)
	sel.Set("fe")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("浏览态程序 Set fe 后输入 Value=%q，未显示 前端组", got)
	}
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "产品部") {
		t.Error("浏览态程序 Set 后应显示完整树与新选中路径")
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Errorf("浏览态程序 Set fe 后未高亮 fe：Selected=%v ok=%v", a.Selected, ok)
	}
	if fired != 0 {
		t.Errorf("浏览态程序 Set 触发 OnChange=%d", fired)
	}

	// 活动查询中：输入“研发”过滤 rd 子树；程序 Set pm → 复位显示 产品部、清查询、
	// 恢复完整树、高亮 pm，不回调。
	tt.Type("研发")
	tcbReplay(tt)
	if !tscHasRow(tt, "研发中心") || tscHasRow(tt, "产品部") {
		t.Fatal("查询“研发”过滤未生效")
	}
	sel.Set("pm")
	tcbReplay(tt)
	if got := tssInputValue(t, tt); got != "产品部" {
		t.Errorf("活动查询中程序 Set pm 后输入 Value=%q，want 产品部且无旧查询", got)
	}
	if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "产品部") {
		t.Error("活动查询中程序 Set 后应恢复完整树")
	}
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "产品部"); !ok || !a.Selected {
		t.Errorf("活动查询中程序 Set pm 后未高亮 pm：Selected=%v ok=%v", a.Selected, ok)
	}
	if sel.Peek() != "pm" || fired != 0 {
		t.Errorf("活动查询程序 Set 后 sel=%q fired=%d，want pm/0", sel.Peek(), fired)
	}
}

// ---- 16. RTL：清除按钮/后缀逻辑端镜像，搜索与提交照常 ---------------------

// TestUIUXTreeSelectSearchRTL 验证 ShowSearch 在 RightToLeft 下逻辑镜像：清除
// 按钮位于起点侧（LTR 在右，RTL 在左）；打开/过滤/键盘 Enter 提交照常。
func TestUIUXTreeSelectSearchRTL(t *testing.T) {
	ltr := tssTester(t, ui.NewSignal("fe"), tcbNodes(), ant.AllowClear())
	ltrClear, ok := ltr.Find(ant.DefaultLocale().ClearSelect)
	if !ok {
		ltr.Close()
		t.Fatal("LTR 未找到清除按钮")
	}
	ltrCombo := tssCombo(t, ltr)
	ltrRel := ltrClear.Center().X - ltrCombo.Bounds.X
	ltr.Close()

	sel := ui.NewSignal("fe")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.AllowClear(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tt.SetDirection(ui.RightToLeft)
	tcbReplay(tt)
	combo := tssCombo(t, tt)
	clearR, ok := tt.Find(ant.DefaultLocale().ClearSelect)
	if !ok {
		t.Fatal("RTL 未找到清除按钮")
	}
	rtlRel := clearR.Center().X - combo.Bounds.X
	if !(rtlRel < 20 && ltrRel > 100) {
		t.Errorf("清除按钮未镜像：LTR 相对 x=%.1f（应靠右），RTL 相对 x=%.1f（应靠左）", ltrRel, rtlRel)
	}
	// RTL 下仍能打开、过滤、Enter 提交。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tcbReplay(tt)
	tssOpen(t, tt)
	tt.Type("组")
	tcbReplay(tt)
	if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Error("RTL 下过滤视图不对")
	}
	tt.Key(0, ui.KeyEnd)
	tcbReplay(tt)
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "be" || fired != 1 {
		t.Errorf("RTL 搜索 Enter 提交后 sel=%q fired=%d，want be/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("RTL Enter 提交后浮层未关闭")
	}
}

// ---- 17. 长列表 / 无命中：面板内滚动、行不越界、空态与恢复 -------------------

// TestUIUXTreeSelectSearchLongListScroll 复刻 SEL-01 到搜索模式：长列表在 Popup
// 内裁剪并可滚动到后项；过滤无命中显示空态且不越界；清空查询恢复全量仍可滚动。
func TestUIUXTreeSelectSearchLongListScroll(t *testing.T) {
	var many []ant.TreeNode
	for i := 0; i < 14; i++ {
		many = append(many, ant.TreeNode{Label: fmt.Sprintf("D%02d", i+1), Key: fmt.Sprintf("d%d", i)})
	}
	sel := ui.NewSignal("")
	tt := tssTester(t, sel, many)
	defer tt.Close()
	tssOpen(t, tt)
	popup, ok := uiuxSelAccessItem(tt, ui.RolePopup, "")
	if !ok {
		t.Fatal("搜索打开后未找到 RolePopup")
	}
	visible := func() map[string]ui.AccessInfo {
		out := map[string]ui.AccessInfo{}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTreeItem && a.Bounds.W > 0 && a.Bounds.H > 0 {
				out[a.Name] = a
			}
		}
		return out
	}
	vis := visible()
	if len(vis) == 0 {
		t.Fatal("长列表打开后没有可见 TreeItem")
	}
	for name, a := range vis {
		r := a.Bounds
		if r.X < popup.Bounds.X-1 || r.Y < popup.Bounds.Y-1 ||
			r.X+r.W > popup.Bounds.X+popup.Bounds.W+1 || r.Y+r.H > popup.Bounds.Y+popup.Bounds.H+1 {
			t.Errorf("TreeItem %q bounds=%+v 越出 Popup bounds=%+v", name, r, popup.Bounds)
		}
	}
	first := vis["D01"]
	tt.Scroll(ui.Point{X: popup.Bounds.X + popup.Bounds.W/2, Y: popup.Bounds.Y + popup.Bounds.H/2}, 0, 160)
	tcbReplay(tt)
	after := visible()
	if a, ok := after["D01"]; ok && a.Bounds.H > 0 && a.Bounds.Y == first.Bounds.Y {
		t.Errorf("滚动后 D01 仍在原位 y=%.0f：搜索浮层不能滚动", a.Bounds.Y)
	}
	later := false
	for _, name := range []string{"D07", "D08", "D09", "D10", "D11"} {
		if a, ok := after[name]; ok && a.Bounds.H > 0 {
			later = true
			break
		}
	}
	if !later {
		t.Error("滚动后仍看不到 D07+：长列表不可达")
	}

	// 过滤无命中：空态显示在 Popup 内，不越界；清空 query 恢复全量。
	tssCombo(t, tt) // input exists
	tt.Type("zzz")
	tcbReplay(tt)
	if !tt.HasText(ant.DefaultLocale().NoMatches) {
		t.Error("长列表过滤无命中未显示 NoMatches")
	}
	tssBackspace(t, tt, "zzz")
	if !tscHasRow(tt, "D01") && !tt.HasText("D01") {
		t.Error("清空查询后未恢复长列表（D01 不可见）")
	}
	if tt.HasText(ant.DefaultLocale().NoMatches) {
		t.Error("清空查询后 NoMatches 应消失")
	}
}

// ---- 18. ShowSearch 与外观透传组合：Line/BlockNode/DefaultExpandAll/SwitcherIcon --

// TestUIUXTreeSelectSearchAppearancePassThrough 验证 Round14 外观透传在搜索模式
// 同样生效：默认全展开、自定义展开图标、树线与整块标题下，过滤/折叠/点击提交
// 照常；清空查询不破坏 DefaultExpandAll 的用户展开集。
func TestUIUXTreeSelectSearchAppearancePassThrough(t *testing.T) {
	icon := func(expanded bool) ui.Element {
		if expanded {
			return ui.Text("-")
		}
		return ui.Text("+")
	}
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(),
		ant.TreeSelectTreeLine(),
		ant.TreeSelectTreeBlockNode(),
		ant.TreeSelectTreeDefaultExpandAll(),
		ant.TreeSelectTreeSwitcherIcon(icon),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") || !tt.HasText("-") {
		t.Fatal("ShowSearch + 外观组合未默认全展开或未显示自定义展开图标")
	}
	// 过滤/清空 query：用户/默认展开不丢。
	tt.Type("组")
	tcbReplay(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Error("外观组合下过滤“组”应保留 fe/be")
	}
	tssBackspace(t, tt, "组")
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Errorf("外观组合清空查询后缺少 %s（DefaultExpandAll 展开应保持）", name)
		}
	}
	// 点击行（BlockNode 整行）提交并关闭。
	tcbClickAt(tt, tcbRow(t, tt, "前端组").Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || fired != 1 || tssPopupOpen(tt) {
		t.Errorf("外观组合点击 fe 后 sel=%q fired=%d open=%v，want fe/1/false", sel.Peek(), fired, tssPopupOpen(tt))
	}
}

// ---- 19. Tab 进树沿用 Tree 键盘：方向移动不提交、Enter 经 OnActivate 提交 -----

// TestUIUXTreeSelectSearchTreeFocusKeyboard 验证输入焦点时 Tab 可进入浮层树，
// 树内 ↓ 只移动高亮（不提交/不回调），Enter 经 Tree OnActivate 提交并关闭；
// 搜索过滤视图下的树键盘与旧 TreeSelect 一致，不被输入 OnTextKey 吞掉。
func TestUIUXTreeSelectSearchTreeFocusKeyboard(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	tt.Type("组")
	tcbReplay(tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); !ok || !a.Selected {
		t.Fatalf("查询“组”首命中 fe 未高亮：Selected=%v ok=%v", a.Selected, ok)
	}
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	if !tssTreeFocused(tt) {
		t.Fatalf("Tab 后焦点未进入树：Access=%+v", tt.AccessAll())
	}
	// 树内 ↓：fe → be（只移动高亮，不提交、不回调）。
	tt.Key(0, ui.KeyDown)
	tcbReplay(tt)
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "后端组"); !ok || !a.Selected {
		t.Errorf("树内 ↓ 后高亮 be：Selected=%v ok=%v", a.Selected, ok)
	}
	if sel.Peek() != "" || fired != 0 {
		t.Errorf("树内 ↓ 不应提交：sel=%q fired=%d", sel.Peek(), fired)
	}
	// Enter：OnActivate 提交当前行 be 并关闭。
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "be" || fired != 1 || tssPopupOpen(tt) {
		t.Errorf("树内 Enter 后 sel=%q fired=%d open=%v，want be/1/false", sel.Peek(), fired, tssPopupOpen(tt))
	}
	if got := tssInputValue(t, tt); got != "后端组" {
		t.Errorf("树内 Enter 提交后输入 Value=%q，未恢复显示后端组", got)
	}
}

// ---- 20. 搜索中手工折叠：可见键、高亮重定位、隐藏项不可提交；展开归属 ----

// tssSelectedName 返回当前无障碍树中 Selected 的 TreeItem 名字，没有高亮时为空。
func tssSelectedName(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem && a.Selected {
			return a.Name
		}
	}
	return ""
}

// tssClickSwitcher 点击指定可见树行的 switcher（行左侧 12px 命中区），并等动画
// 稳定；只切换展开，不选中/提交。
func tssClickSwitcher(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	row := tcbRow(t, tt, name)
	tcbClickAt(tt, ui.Point{X: row.X + 12, Y: row.Y + row.H/2})
	uiuxSelSettle(tt)
}

// tssFocusInputKeepingOpen 从树内点回输入框：首次点击只归还焦点并保持浮层打开
// （输入已聚焦后再点才关闭），供随后继续键入/用输入框键盘导航。
func tssFocusInputKeepingOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tcbClickAt(tt, tssCombo(t, tt).Bounds.Center())
	uiuxSelSettle(tt)
	if !tssPopupOpen(tt) {
		t.Fatal("从树点回输入框后浮层不应关闭")
	}
}

// TestUIUXTreeSelectSearchCollapseVisibility 覆盖 R15-01：活动查询下用户手工
// 折叠自动展开的分支后，导航候选与 Enter 提交只认“过滤结果 + 当前展开”的可见
// 行；被折叠隐藏的高亮立即重定位（已选且可见优先，否则清空），Enter 不会提交
// 隐藏项，方向键只在当前可见行移动，再次展开/鼠标点击/清空查询均正常。
func TestUIUXTreeSelectSearchCollapseVisibility(t *testing.T) {
	t.Run("collapse-then-enter-noop", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		if got := tssSelectedName(tt); got != "前端组" {
			t.Fatalf("查询“组”后首命中高亮=%q，want 前端组", got)
		}
		// 折叠自动展开的 rd：fe/be 均不可见，当前高亮 fe 被隐藏 → 无高亮。
		tssClickSwitcher(t, tt, "研发中心")
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") || !tscHasRow(tt, "研发中心") {
			t.Fatalf("折叠 rd 后可见行应只剩研发中心：%+v", tt.AccessAll())
		}
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("折叠隐藏高亮 fe 后应清空高亮，仍有 Selected=%q", got)
		}
		if sel.Peek() != "" || fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("折叠分支不应提交/关闭：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		// 点回输入框（只归还焦点、不关闭）后直接 Enter：无可见高亮，不提交、不关闭、
		// 不触发 OnChange，也不得提交隐藏的 fe/be。
		tssFocusInputKeepingOpen(t, tt)
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("点回输入框后不应重新高亮隐藏行，Selected=%q", got)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("折叠后 Enter 提交了隐藏节点：sel=%q fired=%d", sel.Peek(), fired)
		}
		if !tssPopupOpen(tt) {
			t.Error("折叠后无可见高亮时 Enter 不应关闭浮层")
		}
		if got := tssInputValue(t, tt); got != "组" {
			t.Errorf("折叠后 Enter 不应把输入写回/清空：Value=%q，want 组", got)
		}
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
			t.Error("折叠后 Enter 不应重新展开被折叠分支")
		}
	})

	t.Run("collapse-nav-visible-and-reexpand", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		tssClickSwitcher(t, tt, "研发中心")
		tssFocusInputKeepingOpen(t, tt)
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("折叠隐藏 fe 后高亮应为空，got %q", got)
		}
		// 仅剩 rd 可见：↓ 从空高亮落到首个可见行 rd；再按 ↓/Home/End/↑ 都只能
		// 停在 rd，绝不出现隐藏的 fe/be 被 Selected。
		for i, key := range []ui.Key{ui.KeyDown, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyUp} {
			tt.Key(0, key)
			tcbReplay(tt)
			if got := tssSelectedName(tt); got != "研发中心" {
				t.Errorf("折叠后导航步骤 %d（%v）高亮=%q，want 当前唯一可见行 研发中心", i+1, key, got)
			}
			if sel.Peek() != "" || fired != 0 {
				t.Errorf("折叠后导航改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
			}
		}
		// 手工再次展开 rd：fe/be 重新可见且浮层保持打开，不提交不回调。
		tssClickSwitcher(t, tt, "研发中心")
		if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
			t.Fatal("再次点 switcher 未重新展开 rd")
		}
		if sel.Peek() != "" || fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("再次展开不应提交/关闭：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		tssFocusInputKeepingOpen(t, tt)
		// 展开后导航恢复且只落在可见行：Home→rd、↓→fe、End→be、Home→rd、↑→rd。
		for i, step := range []struct {
			key  ui.Key
			want string
		}{
			{ui.KeyHome, "研发中心"},
			{ui.KeyDown, "前端组"},
			{ui.KeyEnd, "后端组"},
			{ui.KeyHome, "研发中心"},
			{ui.KeyUp, "研发中心"},
		} {
			tt.Key(0, step.key)
			tcbReplay(tt)
			if got := tssSelectedName(tt); got != step.want {
				t.Errorf("再次展开后导航步骤 %d（%v）高亮=%q，want %s", i+1, step.key, got, step.want)
			}
			if sel.Peek() != "" || fired != 0 {
				t.Errorf("再次展开后导航改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
			}
		}
		// 再次展开后 ↓ 到可见 fe，Enter 正常提交可见行。
		tt.Key(0, ui.KeyDown)
		tcbReplay(tt)
		if got := tssSelectedName(tt); got != "前端组" {
			t.Fatalf("再次展开后 ↓ 高亮=%q，want 前端组", got)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "fe" || fired != 1 || tssPopupOpen(tt) {
			t.Errorf("再次展开后 Enter 提交可见 fe：sel=%q fired=%d open=%v，want fe/1/false", sel.Peek(), fired, tssPopupOpen(tt))
		}
	})

	t.Run("three-level-collapse-root-no-grandchild", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "根A", Key: "a", Children: []ant.TreeNode{
				{Label: "子B", Key: "b", Children: []ant.TreeNode{
					{Label: "孙C", Key: "c"},
					{Label: "孙D", Key: "d"},
				}},
			}},
		}
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, nodes, ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("孙")
		tcbReplay(tt)
		for _, name := range []string{"根A", "子B", "孙C", "孙D"} {
			if !tscHasRow(tt, name) {
				t.Fatalf("查询“孙”初始应自动展开显示 %s", name)
			}
		}
		if got := tssSelectedName(tt); got != "孙C" {
			t.Fatalf("查询“孙”首命中高亮=%q，want 孙C", got)
		}
		// 折叠根 a：子/孙层全部隐藏，高亮孙C 被隐藏 → 清空。
		tssClickSwitcher(t, tt, "根A")
		for _, name := range []string{"子B", "孙C", "孙D"} {
			if tscHasRow(tt, name) {
				t.Fatalf("折叠根A 后不应再可见 %s", name)
			}
		}
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("折叠根后隐藏的孙C 仍高亮：%q", got)
		}
		tssFocusInputKeepingOpen(t, tt)
		// Enter：无可见高亮，不提交孙层、不关闭、不回调。
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "" || fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("三层树折叠根后 Enter 提交了隐藏孙层：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		// 方向键只认当前唯一可见行根A（不落到隐藏的孙C/孙D）。
		for i, key := range []ui.Key{ui.KeyDown, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyUp} {
			tt.Key(0, key)
			tcbReplay(tt)
			if got := tssSelectedName(tt); got != "根A" {
				t.Errorf("三层折叠后导航步骤 %d（%v）高亮=%q，want 根A", i+1, key, got)
			}
			if sel.Peek() != "" || fired != 0 {
				t.Errorf("三层折叠后导航改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
			}
		}
		// 再 Enter 只能提交当前可见的根A，绝不提交隐藏孙层 c/d。
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "a" || fired != 1 || tssPopupOpen(tt) {
			t.Errorf("三层树折叠根后 Enter 应只提交可见根A：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		if got := tssInputValue(t, tt); got != "根A" {
			t.Errorf("提交根A 后输入 Value=%q，want 根A", got)
		}
	})

	t.Run("mouse-click-visible-after-collapse", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		tssClickSwitcher(t, tt, "研发中心")
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("折叠隐藏 fe 后高亮应为空，got %q", got)
		}
		// 鼠标点击折叠后仍可见的研发中心行：正常提交并关闭浮层。
		tcbClickAt(tt, tcbRow(t, tt, "研发中心").Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "rd" || fired != 1 {
			t.Errorf("鼠标点击折叠后可见行 rd：sel=%q fired=%d，want rd/1", sel.Peek(), fired)
		}
		if tssPopupOpen(tt) {
			t.Error("鼠标点击折叠后可见行提交后浮层未关闭")
		}
		if got := tssInputValue(t, tt); got != "研发中心" {
			t.Errorf("鼠标提交 rd 后输入 Value=%q，want 研发中心", got)
		}
	})

	t.Run("selected-visible-fallback", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品组", Key: "pm"},
		}
		sel := ui.NewSignal("pm")
		fired := 0
		tt := tssTester(t, sel, nodes, ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		// 查询“组”保留 rd 子树与产品组本身，首命中高亮 fe；已选 pm 仍可见。
		if got := tssSelectedName(tt); got != "前端组" {
			t.Fatalf("查询“组”后首命中高亮=%q，want 前端组", got)
		}
		// 折叠 rd 使 fe/be 隐藏。此时指针在浮层内（刚点 switcher）：按 R16-01
		// 修复约定不立即重设已选行高亮，保持空高亮，让点击任意行都能改变 List
		// 选择并提交/关闭；待点回输入框离开浮层后再回退到已选且仍可见的 pm。
		tssClickSwitcher(t, tt, "研发中心")
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") || !tscHasRow(tt, "产品组") {
			t.Fatalf("折叠 rd 后可见行应只剩研发中心/产品组：%+v", tt.AccessAll())
		}
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("指针仍在浮层内时不应重设已选行高亮（避免点击已选行失效），got %q", got)
		}
		if sel.Peek() != "pm" || fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("折叠重定位不应改值/回调/关闭：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		// 点回输入框（离开浮层）后：高亮回退到已选且仍可见的 pm；Enter 只关闭、
		// 不重复 OnChange。
		tssFocusInputKeepingOpen(t, tt)
		if got := tssSelectedName(tt); got != "产品组" {
			t.Fatalf("离开浮层后高亮应回退到已选且可见的产品组，got %q", got)
		}
		if sel.Peek() != "pm" || fired != 0 {
			t.Errorf("已选可见项回退改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || fired != 0 || tssPopupOpen(tt) {
			t.Errorf("已选可见项回退后 Enter：sel=%q fired=%d open=%v，want pm/0/false", sel.Peek(), fired, tssPopupOpen(tt))
		}
	})

	t.Run("manual-reexpand-kept-after-clear-query", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
			t.Fatal("查询“组”初始应自动展开 rd 显示子行")
		}
		// 搜索自动展开 rd → 用户手工折叠 → 用户再次手工展开：归属让渡给用户。
		tssClickSwitcher(t, tt, "研发中心")
		if tscHasRow(tt, "前端组") {
			t.Fatal("第一次点 switcher 应折叠自动展开的 rd")
		}
		tssClickSwitcher(t, tt, "研发中心")
		if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
			t.Fatal("第二次点 switcher 应手工重新展开 rd")
		}
		// 点回输入框并退格清空 query：完整树恢复，且用户手工再展开的 rd 保持展开。
		tssFocusInputKeepingOpen(t, tt)
		tssBackspace(t, tt, "组")
		if got := tssInputValue(t, tt); got != "" {
			t.Errorf("退格清空 query 后输入 Value=%q，want 空", got)
		}
		for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
			if !tscHasRow(tt, name) {
				t.Errorf("清空 query 后全树缺少 %s（手工再展开的 rd 不应被当自动展开收起）", name)
			}
		}
		if sel.Peek() != "" || fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("清空 query 不应改值/回调/关闭：sel=%q fired=%d open=%v", sel.Peek(), fired, tssPopupOpen(tt))
		}
		// 关闭后重开：手工再展开的 rd 跨关闭保留（不再属于 searchAuto）。
		tt.Key(0, ui.KeyEscape)
		uiuxSelSettle(tt)
		tssOpen(t, tt)
		for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
			if !tscHasRow(tt, name) {
				t.Errorf("关闭重开后完整树缺少 %s（手工再展开的 rd 应保留）", name)
			}
		}
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("清空/关闭/重开改了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
	})
}

// ---- 21. R16-01：折叠隐藏高亮后，指针在浮层内重定位与点击已选行/超时/取消 --

// TestUIUXTreeSelectSearchCollapseSelectedClick 覆盖 R16-01：指针在浮层内时
// 100ms 定时器不把 treeSel 重设成已选可见项（保持空高亮，使点击任何行都改变
// List 选择并提交/关闭）；离开浮层后才可回退重定位；重定位后重新移入并点已选
// 行、Enter、重定位期间 Esc/关闭/程序 Set 均符合契约且不残留定时器误覆盖。
func TestUIUXTreeSelectSearchCollapseSelectedClick(t *testing.T) {
	nodes := func() []ant.TreeNode {
		return []ant.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "后端组", Key: "be"},
			}},
			{Label: "产品组", Key: "pm"},
		}
	}
	setup := func(t *testing.T) (*ui.Signal[string], *int, *ui.Tester) {
		t.Helper()
		sel := ui.NewSignal("pm")
		fired := new(int)
		tt := tssTester(t, sel, nodes(), ant.OnChange(func() { *fired = *fired + 1 }))
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		if got := tssSelectedName(tt); got != "前端组" {
			t.Fatalf("查询“组”后首命中高亮=%q，want 前端组", got)
		}
		return sel, fired, tt
	}
	// collapse 用不带 settle 的真实指针点击 switcher：指针进入浮层并折叠 rd，
	// 不推进 100ms 定时窗口（供“重定位前”用例保留短时序）。
	collapse := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		rd := tcbRow(t, tt, "研发中心")
		tt.ClickAt(ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
			t.Fatalf("折叠 rd 后前端组/后端组仍可见：%+v", tt.AccessAll())
		}
		if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "产品组") {
			t.Fatalf("折叠 rd 后研发中心/产品组应可见：%+v", tt.AccessAll())
		}
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("指针在浮层内折叠隐藏 fe 后应保持空高亮，got %q", got)
		}
	}
	// focusInputKeepingPointer 在指针一直留在浮层内（点过 switcher 后焦点在树）
	// 时用 Shift+Tab 把焦点移回输入框，不移动指针：随后按 Enter 走输入框
	// OnTextKey 的 KeyEnter 分支，覆盖 R17-01 的“指针在浮层内按 Enter”。
	focusInputKeepingPointer := func(t *testing.T, tt *ui.Tester) {
		t.Helper()
		tt.Key(ui.Shift, ui.KeyTab)
		if c := tssCombo(t, tt); !c.Focused {
			t.Fatalf("Shift+Tab 后输入框未聚焦：combo.Focused=%v", c.Focused)
		}
	}

	t.Run("before-timer-click-selected", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		// 越过 Tree 既有 switcherPick 的 80ms 还原窗口（否则任何紧跟 switcher
		// 的普通行点击都会被 Tree 当作箭头点击还原），但仍在 100ms 重定位窗口
		// 之前；指针一直留在浮层内，应保持空高亮，随后直接点已选且可见的产品组：
		// List 内部选择由空变为 pm → treeSel watcher commit 提交并关闭；值本来
		// 就是 pm，OnChange 不应重复触发。
		tt.Advance(70 * time.Millisecond)
		tt.Frame()
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("重定位前窗口内指针在浮层时不应有高亮，got %q", got)
		}
		row := tcbRow(t, tt, "产品组")
		tt.ClickAt(row.Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("重定位前点已选行：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("重定位前点已选行后浮层未关闭")
		}
		if got := tssInputValue(t, tt); got != "产品组" {
			t.Errorf("重定位前点已选行关闭后输入 Value=%q，want 产品组", got)
		}
	})

	t.Run("after-timer-window-click-selected", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		// 指针一直没离开浮层：等超过 100ms 也不应重设已选行高亮（否则点击该
		// 已高亮行不改变 List 选择→不提交、不关闭）。
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("指针在浮层内超过 100ms 后不应重设已选高亮，got %q", got)
		}
		if sel.Peek() != "pm" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("定时窗口内不应改值/关闭：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
		tcbClickAt(tt, tcbRow(t, tt, "产品组").Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("超过 100ms 后点已选行：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("超过 100ms 后点已选行未关闭浮层")
		}
	})

	t.Run("relocate-after-leave-reenter-click", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		// 移出浮层到输入框（不点击）：离开后 100ms 才回退到已选可见 pm。
		combo := tssCombo(t, tt)
		tt.MoveTo(combo.Bounds.Center())
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "产品组" {
			t.Fatalf("离开浮层后应回退高亮到已选可见产品组，got %q", got)
		}
		if sel.Peek() != "pm" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("离开后重定位不应改值/关闭：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
		// 重定位后重新移入浮层：进入时的 hover 清空高亮；再点已选行必须提交关闭。
		row := tcbRow(t, tt, "产品组")
		tt.MoveTo(row.Center())
		tt.Frame()
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("重定位后重新移入浮层应先撤销高亮以便点击提交，got %q", got)
		}
		tcbClickAt(tt, row.Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("重定位后移入并点已选行：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("重定位后移入并点已选行未关闭浮层")
		}
	})

	t.Run("relocate-then-enter", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		combo := tssCombo(t, tt)
		tt.MoveTo(combo.Bounds.Center())
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "产品组" {
			t.Fatalf("离开浮层后应回退高亮到已选可见产品组，got %q", got)
		}
		// 点回输入框（保持浮层打开）再 Enter：提交当前可见高亮（已选 pm）只
		// 关闭、不重复 OnChange。
		tssFocusInputKeepingOpen(t, tt)
		if got := tssSelectedName(tt); got != "产品组" {
			t.Fatalf("点回输入框后高亮=%q，want 产品组", got)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 || tssPopupOpen(tt) {
			t.Errorf("重定位后 Enter：sel=%q fired=%d open=%v，want pm/0/false", sel.Peek(), *fired, tssPopupOpen(tt))
		}
	})

	t.Run("pending-timer-escape-no-stale", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		// 点回输入框：离开浮层安排 100ms 重定位；输入框聚焦且浮层保持打开。
		combo := tssCombo(t, tt)
		tt.ClickAt(combo.Bounds.Center())
		if !tssPopupOpen(tt) {
			t.Fatal("折叠后点回输入框应保持浮层打开")
		}
		// 100ms 未到先 Esc 关闭：打开状态 watcher 必须取消待执行重定位。
		tt.Key(0, ui.KeyEscape)
		uiuxSelSettle(tt)
		if tssPopupOpen(tt) {
			t.Error("Esc 未关闭浮层")
		}
		// 再等过原 100ms 窗口：旧定时器不得在关闭后/重开后误设高亮或改值。
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("Esc 后旧定时器改了值/回调：sel=%q fired=%d", sel.Peek(), *fired)
		}
		tssOpen(t, tt)
		if got := tssSelectedName(tt); got != "产品组" {
			t.Errorf("Esc 关闭重开后高亮=%q，应回到已选产品组（旧定时器不残留）", got)
		}
		if sel.Peek() != "pm" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("Esc 后重开状态异常：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
	})

	t.Run("pending-timer-program-set-no-stale", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		combo := tssCombo(t, tt)
		tt.MoveTo(combo.Bounds.Center()) // 离开浮层：安排 100ms 重定位
		tt.Frame()
		// 100ms 前程序写 selected=rd：selected watcher 取消旧定时器，按新真值
		// 复位显示/过滤/高亮；稍后旧定时器不得把高亮覆盖回旧的 pm。
		sel.Set("rd")
		tcbReplay(tt)
		uiuxSelSettle(tt)
		if sel.Peek() != "rd" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("程序 Set 后状态异常：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
		if got := tssSelectedName(tt); got != "研发中心" {
			t.Errorf("程序 Set rd 后高亮=%q，want 研发中心", got)
		}
		if got := tssInputValue(t, tt); got != "研发中心" {
			t.Errorf("程序 Set rd 后输入 Value=%q，want 研发中心（旧查询应复位）", got)
		}
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "研发中心" {
			t.Errorf("超过原 100ms 窗口后高亮被旧定时器覆盖为 %q，want 研发中心", got)
		}
		if sel.Peek() != "rd" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("超过原 100ms 窗口后状态异常：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
	})

	t.Run("pointer-inside-enter-before-timer", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt) // 指针在浮层内、高亮清空、relocatePending 挂起
		focusInputKeepingPointer(t, tt)
		if !tssPopupOpen(tt) || tssSelectedName(tt) != "" {
			t.Fatalf("Enter 前状态异常：open=%v selected=%q", tssPopupOpen(tt), tssSelectedName(tt))
		}
		// 指针仍在浮层内、无可见高亮、100ms 未到：已选 pm 仍可见，Enter 提交
		// 该已选值并关闭；值本来就 pm，不重复 OnChange。
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("指针在浮层内 Enter（timer 前）：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("指针在浮层内 Enter（timer 前）未关闭浮层")
		}
		if got := tssInputValue(t, tt); got != "产品组" {
			t.Errorf("Enter 关闭后输入 Value=%q，want 产品组", got)
		}
	})

	t.Run("pointer-inside-enter-after-100ms", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		// 指针始终留在浮层内：超过 100ms 仍保持空高亮、无定时器重设 treeSel。
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("指针在浮层内超过 100ms 不应重设已选高亮，got %q", got)
		}
		focusInputKeepingPointer(t, tt)
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("指针在浮层内 Enter（timer 后）：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("指针在浮层内 Enter（timer 后）未关闭浮层")
		}
	})

	t.Run("pointer-enter-then-leave-enter", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		focusInputKeepingPointer(t, tt)
		combo := tssCombo(t, tt)
		// 离开浮层：100ms 后回退到已选可见 pm（不依赖 Enter 回退）。
		tt.MoveTo(combo.Bounds.Center())
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := tssSelectedName(tt); got != "产品组" {
			t.Fatalf("离开浮层后高亮=%q，want 已选可见产品组", got)
		}
		// 重新移入浮层：hover 清空高亮以保点击提交；焦点仍在输入框。此时 Enter
		// 仍应提交已选且可见的 pm 并关闭（不因高亮为空失效）。
		row := tcbRow(t, tt, "产品组")
		tt.MoveTo(row.Center())
		tt.Frame()
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("重新移入浮层应清空高亮，got %q", got)
		}
		if c := tssCombo(t, tt); !c.Focused {
			t.Fatalf("移动指针不应改变输入框焦点：Focused=%v", c.Focused)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("移出再移入浮层后 Enter：sel=%q fired=%d，want pm/0", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("移出再移入浮层后 Enter 未关闭浮层")
		}
	})

	t.Run("pointer-inside-switch-then-escape", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		focusInputKeepingPointer(t, tt)
		// 指针仍在浮层内按 Esc：关闭、不改值、不回调；open watcher 取消 pending
		// 状态，之后超过原 100ms 窗口也不得残留重定位/重开误高亮。
		tt.Key(0, ui.KeyEscape)
		uiuxSelSettle(tt)
		if tssPopupOpen(tt) {
			t.Error("指针在浮层内按 Esc 未关闭浮层")
		}
		if sel.Peek() != "pm" || *fired != 0 {
			t.Errorf("Esc 改了值/回调：sel=%q fired=%d", sel.Peek(), *fired)
		}
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		tssOpen(t, tt)
		if got := tssSelectedName(tt); got != "产品组" {
			t.Errorf("Esc 后重开高亮=%q，want 已选可见产品组（无残留）", got)
		}
		if sel.Peek() != "pm" || *fired != 0 || !tssPopupOpen(tt) {
			t.Errorf("Esc 后重开状态异常：sel=%q fired=%d open=%v", sel.Peek(), *fired, tssPopupOpen(tt))
		}
	})

	t.Run("pointer-inside-enter-hidden-selected-noop", func(t *testing.T) {
		// 已选 pm 在当前查询“组”中不可见（产品部不命中“组”）：折叠 rd 后即使
		// 有可见根 rd 也不得提交隐藏已选/祖先/首行；无可见高亮 Enter 保持 no-op。
		sel := ui.NewSignal("pm")
		fired := 0
		tt := tssTester(t, sel, tcbNodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		if tscHasRow(tt, "产品部") {
			t.Fatal("查询“组”不应显示已选 pm（产品部）")
		}
		rd := tcbRow(t, tt, "研发中心")
		tt.ClickAt(ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
		if tscHasRow(tt, "前端组") || !tscHasRow(tt, "研发中心") {
			t.Fatalf("折叠 rd 后可见行异常：%+v", tt.AccessAll())
		}
		if got := tssSelectedName(tt); got != "" {
			t.Fatalf("折叠后应无可见高亮，got %q", got)
		}
		focusInputKeepingPointer(t, tt)
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "pm" || fired != 0 {
			t.Errorf("已选不可见时 Enter 改值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
		if !tssPopupOpen(tt) {
			t.Error("已选不可见且无高亮时 Enter 不应关闭浮层")
		}
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("已选不可见时 Enter 不应提交根/祖先或设置高亮，got %q", got)
		}
		if got := tssInputValue(t, tt); got != "组" {
			t.Errorf("已选不可见时 Enter 不应写回输入，Value=%q want 组", got)
		}
	})

	t.Run("pointer-inside-highlight-visible-enter", func(t *testing.T) {
		sel, fired, tt := setup(t)
		defer tt.Close()
		collapse(t, tt)
		focusInputKeepingPointer(t, tt)
		// 指针仍在浮层内，但用 ↓ 显式高亮了当前唯一可见根 rd（Selected 可见）：
		// Enter 仍按原逻辑提交该高亮可见键 rd，而不是已选回退 pm。
		// 先越过 Tree 既有 switcherPick 的 80ms 还原窗口（否则刚点完 switcher
		// 的键盘高亮也会被 Tree 当作箭头点击还原）；指针在浮层内无重定位定时器。
		tt.Advance(70 * time.Millisecond)
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tcbReplay(tt)
		if got := tssSelectedName(tt); got != "研发中心" {
			t.Fatalf("折叠后 ↓ 高亮=%q，want 当前可见根 研发中心", got)
		}
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "rd" || *fired != 1 {
			t.Errorf("有可见高亮时 Enter：sel=%q fired=%d，want rd/1（按高亮提交，不走已选回退）", sel.Peek(), *fired)
		}
		if tssPopupOpen(tt) {
			t.Error("有可见高亮时 Enter 提交后浮层未关闭")
		}
	})

	t.Run("pointer-inside-enter-no-selection-noop", func(t *testing.T) {
		sel := ui.NewSignal("")
		fired := 0
		tt := tssTester(t, sel, nodes(), ant.OnChange(func() { fired++ }))
		defer tt.Close()
		tssOpen(t, tt)
		tt.Type("组")
		tcbReplay(tt)
		// 未选任何值：查询“组”高亮首命中 fe，折叠 rd 使高亮隐藏。
		collapse(t, tt)
		focusInputKeepingPointer(t, tt)
		if sel.Peek() != "" || fired != 0 || tssSelectedName(tt) != "" {
			t.Fatalf("无选中前置状态异常：sel=%q fired=%d selected=%q", sel.Peek(), fired, tssSelectedName(tt))
		}
		// 无可见高亮、无 selected：Enter 不得提交可见首行 rd/祖先，不关闭/不回调。
		tt.Key(0, ui.KeyEnter)
		uiuxSelSettle(tt)
		if sel.Peek() != "" || fired != 0 {
			t.Errorf("无选中无高亮 Enter 提交了值/回调：sel=%q fired=%d", sel.Peek(), fired)
		}
		if !tssPopupOpen(tt) {
			t.Error("无选中无高亮 Enter 不应关闭浮层")
		}
		if got := tssSelectedName(tt); got != "" {
			t.Errorf("无选中无高亮 Enter 不应选首行/祖先，got %q", got)
		}
	})
}

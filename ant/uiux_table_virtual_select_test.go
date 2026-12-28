package ant_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 改前（HEAD 382a6391）整图 SHA-256：虚拟无多选与普通非虚拟多选两条旧路径
// 的像素必须逐字节不变；默认 6 组普通表 hash 由既有 TestTableFixedZeroRegression
// 继续锁定。
const (
	tvsVirtualNoMultiHash  = "1b7a9eb55b94eaaced20d2627cfcb94978399fa11153753f5e7ef05062753685"
	tvsNonVirtualMultiHash = "98f7ab924368b8e12118cf09bd25c2fc6eef0330858ffee7f718a3dd2aa33030"
)

const tvsLongText = "这是一段非常长的文本，用于验证虚拟多选表格中的省略列仍然只绘制单行并在尾部显示省略号。"

func tvsCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "数量", Width: 100},
	}
}

func tvsRows(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("%d", i+1)}
	}
	return rows
}

// tvsScroll 在表格主体中部滚一格（dy 为正向下、负向上），并跑两帧让
// ui.List 可见行重建/布局稳定。
func tvsScroll(tt *ui.Tester, dy float32) {
	tt.Scroll(ui.Point{X: 300, Y: 200}, 0, dy)
	tt.Frame()
	tt.Frame()
}

// tvsScrollUntil 反复滚到指定行文本出现；虚拟列表行复用时只保留视口附近
// 少量节点，单次大 dy 可能跨多屏，故按需循环。
func tvsScrollUntil(t *testing.T, tt *ui.Tester, want string, dy float32, max int) {
	t.Helper()
	for i := 0; i < max; i++ {
		if tt.HasExactText(want) {
			return
		}
		tvsScroll(tt, dy)
	}
	if !tt.HasExactText(want) {
		t.Fatalf("滚动 %d 次（dy=%v）后仍未看到 %q；texts=%v", max, dy, want, tt.Texts())
	}
}

func tvsSetIs(sel *ui.Set[int], want ...int) bool {
	if sel.Len() != len(want) {
		return false
	}
	for _, v := range want {
		if !sel.Has(v) {
			return false
		}
	}
	return true
}

func tvsKeyIs(sel *ui.Set[string], want ...string) bool {
	if sel.Len() != len(want) {
		return false
	}
	for _, v := range want {
		if !sel.Has(v) {
			return false
		}
	}
	return true
}

// tvsRowLabelCount 只数以「行」开头的正文行标签（不含表头、全选等）。
func tvsRowLabelCount(tt *ui.Tester) int {
	n := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "行") {
			n++
		}
	}
	return n
}

func tvsRoleCount(tt *ui.Tester, role ui.AccessRole) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			n++
		}
	}
	return n
}

func tvsListBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList {
			return a.Bounds
		}
	}
	t.Fatalf("未找到表格主体的 RoleList；access=%+v", tt.AccessAll())
	return ui.Rect{}
}

// tvsClickButton 按按钮无障碍名点击（避免与单元格里同名的数字/文本冲突）。
func tvsClickButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("未找到按钮 %q；access=%+v", label, tt.AccessAll())
	}
	tt.ClickAt(a.Bounds.Center())
	tt.Frame()
}

// TestTableVirtualSelectBoundedVisibleRows：120 行 + TableVirtualHeightDIP(240)
// + TableSelection 只约束主体高度（RoleList 高≈240）且只构建可见/缓冲行；
// 首屏、中段、末尾、回顶都只保留少量节点，远小于 120 行。
func TestTableVirtualSelectBoundedVisibleRows(t *testing.T) {
	cols := tvsCols()
	rows := tvsRows(120)
	sel := ui.NewSet[int]()
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(240))
	}, 600, 420)
	defer tt.Close()

	initialRowCount := tvsRowLabelCount(tt)
	if initialRowCount < 5 || initialRowCount > 12 {
		t.Errorf("初始仅应构建少量可见/缓冲行: 行标签数=%d texts=%v", initialRowCount, tt.Texts())
	}
	for _, want := range []string{"行001", "行002", "行003", "行004", "行005"} {
		if !tt.HasExactText(want) {
			t.Errorf("首屏应可见 %q；texts=%v", want, tt.Texts())
		}
	}
	for _, absent := range []string{"行020", "行060", "行120"} {
		if tt.HasExactText(absent) {
			t.Errorf("首屏不应构建远端行 %q；texts=%v", absent, tt.Texts())
		}
	}
	if n := len(tt.AccessAll()); n >= 80 {
		t.Errorf("首屏无障碍节点应远小于 120 行规模: %d (%v)", n, tt.Texts())
	}
	if n := tvsRoleCount(tt, ui.RoleCheckBox); n < 3 || n > 12 {
		t.Errorf("首屏行 checkbox 节点应仅个位数: %d", n)
	}
	lb := tvsListBounds(t, tt)
	if !tfxNear(lb.H, 240, 1.5) {
		t.Errorf("虚拟主体应有界高度 240: list bounds=%+v", lb)
	}
	if lb.W < 500 || lb.W > 560 {
		t.Errorf("虚拟主体宽应贴近表格内容宽: %+v", lb)
	}
	r4 := tfxRect(t, tt, "行004")
	if r4.Y < lb.Y || r4.Y+r4.H > lb.Y+lb.H {
		t.Errorf("完整可见行应在限高列表内: 行004=%+v list=%+v", r4, lb)
	}

	// 中段：一次大滚轮落到 37..46 附近，远端起点/终点行不构建，节点数仍受控。
	tvsScrollUntil(t, tt, "行040", 2000, 8)
	if tt.HasExactText("行001") || tt.HasExactText("行120") {
		t.Errorf("中段不应保留首/尾行: texts=%v", tt.Texts())
	}
	if n := tvsRowLabelCount(tt); n > 16 {
		t.Errorf("中段构建行标签过多(%d)，未虚拟化: %v", n, tt.Texts())
	}
	if n := len(tt.AccessAll()); n >= 80 {
		t.Errorf("中段无障碍节点过多: %d", n)
	}
	if got := tvsListBounds(t, tt); !tfxNear(got.H, 240, 1.5) || !tfxNear(got.Y, lb.Y, 1.5) {
		t.Errorf("滚动中虚拟主体高度/位置应稳定: %+v → %+v", lb, got)
	}

	// 末尾：120 行只有滚到后才出现，且选中/复选框节点仍只有少量。
	tvsScrollUntil(t, tt, "行120", 2000, 12)
	if tt.HasExactText("行001") {
		t.Errorf("滚到底部后不应仍构建行001: texts=%v", tt.Texts())
	}
	if n := tvsRowLabelCount(tt); n > 16 {
		t.Errorf("底部构建行标签过多(%d): %v", n, tt.Texts())
	}
	if n := len(tt.AccessAll()); n >= 80 {
		t.Errorf("底部无障碍节点过多: %d", n)
	}
	cb120 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 120 行")
	if cb120.Checked || cb120.Bounds.H <= 0 || cb120.Bounds.Y+cb120.Bounds.H > 420 {
		t.Errorf("末尾行 checkbox 应在视口内且未选中: %+v", cb120)
	}
	if got := tvsListBounds(t, tt); !tfxNear(got.H, 240, 1.5) {
		t.Errorf("滚到底部后主体仍应限高 240: %+v", got)
	}
	if sel.Len() != 0 {
		t.Errorf("仅滚动不应改变选择集: %v", sel.Keys())
	}

	// 回顶：重新只保留首屏少量节点，选中集仍为空。
	tvsScrollUntil(t, tt, "行001", -2000, 20)
	if tt.HasExactText("行120") {
		t.Errorf("回顶后不应保留行120: texts=%v", tt.Texts())
	}
	if n := tvsRowLabelCount(tt); n > 16 {
		t.Errorf("回顶构建行标签过多(%d): %v", n, tt.Texts())
	}
	if !tvsSetIs(sel) {
		t.Errorf("回顶后选择集应为空: %v", sel.Keys())
	}
}

// TestTableVirtualSelectRowAndCheckboxClicks：虚拟行点击（普通单击替换、
// Shift/Cmd 切换）与行首 checkbox（只切本行、不冒泡成整行替换）；滚到末尾
// 后原行下标/行号仍对应，滚出可见区的选中仍在 Set 中。
func TestTableVirtualSelectRowAndCheckboxClicks(t *testing.T) {
	t.Run("rowPlainShiftCmd", func(t *testing.T) {
		cols := tvsCols()
		rows := tvsRows(120)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()
		defer tt.HoldModifiers(0)

		row3 := tfxRect(t, tt, "行003")
		tt.ClickAt(row3.Center())
		tt.Frame()
		if !tvsSetIs(sel, 2) {
			t.Fatalf("普通点击行003应替换为 {2}: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 1/120 行时表头应 Mixed 非 Checked: %+v", a)
		}
		if !tt.Checked("选择第 3 行") || tt.Checked("选择第 2 行") {
			t.Errorf("行 checkbox 选中态应与 Set 一致")
		}

		tt.HoldModifiers(ui.Shift)
		row5 := tfxRect(t, tt, "行005")
		tt.ClickAt(row5.Center())
		tt.Frame()
		tt.HoldModifiers(0)
		if !tvsSetIs(sel, 2, 4) {
			t.Fatalf("Shift+点击行005应切换并累加为 {2,4}: %v", sel.Keys())
		}

		tt.HoldModifiers(ui.Cmd)
		row2 := tfxRect(t, tt, "行002")
		tt.ClickAt(row2.Center())
		tt.Frame()
		if !tvsSetIs(sel, 1, 2, 4) {
			t.Fatalf("Cmd+点击行002应累加为 {1,2,4}: %v", sel.Keys())
		}
		tt.ClickAt(row3.Center())
		tt.Frame()
		tt.HoldModifiers(0)
		if !tvsSetIs(sel, 1, 4) {
			t.Fatalf("Cmd+再点行003应取消 2，剩 {1,4}: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 2/120 行时表头应 Mixed 非 Checked: %+v", a)
		}
	})

	t.Run("checkboxAndBottomRow", func(t *testing.T) {
		cols := tvsCols()
		rows := tvsRows(120)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()

		// 点 checkbox 只切本行（不是整行替换）：先选行003再点行002 checkbox。
		tfClick(t, tt, "行003")
		tt.Frame()
		if !tvsSetIs(sel, 2) {
			t.Fatalf("准备：点击行003应选中 idx2: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsSetIs(sel, 1, 2) {
			t.Fatalf("点行002 checkbox 应只切 idx1 并保留 idx2: %v", sel.Keys())
		}
		// 再点同一 checkbox 取消本行，其他选中保留。
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsSetIs(sel, 2) {
			t.Fatalf("再点行002 checkbox 应只取消 idx1: %v", sel.Keys())
		}

		tvsScrollUntil(t, tt, "行120", 2000, 12)
		if sel.Len() != 1 || !sel.Has(2) {
			t.Errorf("滚出可见区后 idx2 应仍在 Set 中: %v", sel.Keys())
		}
		if tt.Checked("选择第 120 行") {
			t.Errorf("新滚入的行120不应误显示选中")
		}
		row120 := tfxRect(t, tt, "行120")
		tt.ClickAt(row120.Center())
		tt.Frame()
		if !tvsSetIs(sel, 119) {
			t.Fatalf("滚到底后普通点击行120应替换为 idx119: %v", sel.Keys())
		}
		if !tt.Checked("选择第 120 行") {
			t.Errorf("点击行120后其 checkbox 应显示选中")
		}
		tfClick(t, tt, "选择第 120 行")
		tt.Frame()
		if !tvsSetIs(sel) {
			t.Fatalf("点行120 checkbox 应只取消 idx119: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 119 行")
		tt.Frame()
		if !tvsSetIs(sel, 118) {
			t.Fatalf("点行119 checkbox 应切到 idx118: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)
		if !tvsSetIs(sel, 118) {
			t.Errorf("回顶后低位行选中应保留在 Set: %v", sel.Keys())
		}
	})

	t.Run("selectedHoverBackgrounds", func(t *testing.T) {
		cols := tvsCols()
		rows := tvsRows(120)
		sel := ui.NewSet[int](2) // 行003 预选中
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()
		away := func() {
			tt.MoveTo(ui.Point{X: 3, Y: 3})
			tfxSettle(tt)
		}
		away()
		r2 := tfxRect(t, tt, "行002")
		r3 := tfxRect(t, tt, "行003")
		// 采样格内内边距（文字左侧 8px、行垂直中心）避开字形与边界。
		ux, uy := r2.X-8, r2.Y+r2.H/2
		sx, sy := r3.X-8, r3.Y+r3.H/2
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "虚拟多选选中行底")
		tfxMustPixel(t, tt, ux, uy, th.Surface, "虚拟多选未选中行底")

		tt.MoveTo(r2.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, ux, uy, internal.FillAlter(th), "虚拟多选未选中行 hover 底")
		away()
		tfxMustPixel(t, tt, ux, uy, th.Surface, "未选中行 hover 离开恢复")

		tt.MoveTo(r3.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, sx, sy, ant.BgHoverColor(th, th.Accent), "虚拟多选选中行 hover 底")
		away()
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "选中行 hover 离开恢复选中底")
		if !tvsSetIs(sel, 2) {
			t.Errorf("hover 不应改变选择集: %v", sel.Keys())
		}
	})
}

// TestTableVirtualSelectHeaderAll：表头全选/取消/半选基于完整 rows（不是仅
// 可见行）；过滤后只作用于过滤命中集，过滤掉的行不被动写，半选态正确。
func TestTableVirtualSelectHeaderAll(t *testing.T) {
	t.Run("allAcrossScroll", func(t *testing.T) {
		cols := tvsCols()
		rows := tvsRows(120)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()

		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 120 {
			t.Fatalf("首屏点全选应选完整 120 行（含未构建行）: len=%d", sel.Len())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("全选后表头应 Checked 非 Mixed: %+v", a)
		}
		if !tt.Checked("选择第 1 行") {
			t.Errorf("首屏行001 checkbox 应选中")
		}
		tvsScrollUntil(t, tt, "行120", 2000, 12)
		if !tt.Checked("选择第 120 行") {
			t.Errorf("滚到底后行120 checkbox 应选中")
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("滚到底后表头仍应 Checked: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 || tt.Checked("选择第 120 行") {
			t.Errorf("再点全选应清空完整选择集: len=%d checked120=%v", sel.Len(), tt.Checked("选择第 120 行"))
		}
		tfClick(t, tt, "选择第 120 行")
		tt.Frame()
		if !tvsSetIs(sel, 119) {
			t.Fatalf("末尾行 checkbox 应选 idx119: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("仅选 1/120 行时表头应 Mixed: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 120 {
			t.Errorf("Mixed 状态点全选应补全 120 行: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("Checked 状态再点全选应清空: len=%d", sel.Len())
		}
	})

	t.Run("filteredAllAndMixed", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "状态", Width: 100, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}},
				OnFilter: func(value string, row []string) bool { return row[1] == value }},
			{Title: "数量", Width: 100},
		}
		rows := make([][]string, 60)
		for i := range rows {
			status := "停用"
			if i%2 == 0 {
				status = "启用"
			}
			rows[i] = []string{fmt.Sprintf("行%03d", i+1), status, fmt.Sprintf("%d", i+1)}
		}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200))
		}, 620, 420)
		defer tt.Close()

		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		tfClick(t, tt, "仅启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("行001") || !tt.HasExactText("行003") ||
			tt.HasExactText("行002") || tt.HasExactText("行004") {
			t.Fatalf("筛选启用后只应保留奇数行文本（原偶数下标行）: %v", tt.Texts())
		}
		if n := tvsRowLabelCount(tt); n > 16 {
			t.Errorf("过滤后虚拟列表仍应只建少量可见行: %d", n)
		}

		// 部分过滤下全选：只选 30 个命中行（原下标 0,2,4,...58）；过滤掉的不动。
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("筛选后未选时表头应为空: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 30 {
			t.Fatalf("过滤后全选应只选 30 个命中行: len=%d", sel.Len())
		}
		for i := 0; i < 60; i++ {
			if want := i%2 == 0; sel.Has(i) != want {
				t.Errorf("过滤后全选选择集异常: idx%d has=%v want=%v", i, sel.Has(i), want)
			}
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("过滤命中集全选后表头应 Checked: %+v", a)
		}
		tvsScrollUntil(t, tt, "行059", 2000, 12)
		if !tt.Checked("选择第 59 行") {
			t.Errorf("过滤命中集末尾行059（idx58）应选中")
		}
		if tt.HasExactText("行060") {
			t.Errorf("停用的行060不应出现在过滤结果且不应被全选: texts=%v", tt.Texts())
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)

		// 取消一个命中行 → 半选；再点全选补全命中集；再点清空全部选择。
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if sel.Len() != 29 {
			t.Fatalf("取消命中行001应剩 29: len=%d", sel.Len())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 29/30 命中行时表头应 Mixed: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 30 {
			t.Errorf("Mixed 时点全选应补全 30 命中行: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("Checked 时点全选应清空: len=%d", sel.Len())
		}
		// 只选一个命中行后点全选，仍只选命中集。
		tfClick(t, tt, "行001")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("点过滤后的行001应只选原 idx0: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 1/30 命中行时表头应 Mixed: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 30 {
			t.Errorf("选 1 命中行后点全选应补全 30: len=%d", sel.Len())
		}
		for i := 0; i < 60; i++ {
			if want := i%2 == 0; sel.Has(i) != want {
				t.Errorf("过滤全选结果混入未命中行: idx%d has=%v want=%v", i, sel.Has(i), want)
			}
		}
	})
}

// TestTableVirtualSelectSortAndPaging：排序（升/降/取消）与分页后，虚拟行只
// 构建当前视图的少量行，选择集仍按原始行下标保存；表头全选/半选基于完整 rows。
func TestTableVirtualSelectSortAndPaging(t *testing.T) {
	t.Run("sortKeepsSelection", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 180}, {Title: "数量", Width: 100, Sortable: true}}
		rows := tvsRows(60)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200))
		}, 600, 420)
		defer tt.Close()

		tfClick(t, tt, "数量")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "数量").Sort; got != ui.SortAscending {
			t.Fatalf("第一次点数量应升序: sort=%v", got)
		}
		tfClick(t, tt, "数量")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "数量").Sort; got != ui.SortDescending {
			t.Fatalf("第二次点数量应降序: sort=%v", got)
		}
		if !tt.HasExactText("行060") || tt.HasExactText("行001") {
			t.Fatalf("数量降序后首屏应显示行060: %v", tt.Texts())
		}
		if n := tvsRowLabelCount(tt); n > 16 {
			t.Errorf("排序后虚拟列表仍只建少量可见行: %d", n)
		}
		tfClick(t, tt, "行060")
		tt.Frame()
		if !tvsSetIs(sel, 59) {
			t.Fatalf("降序后点击行060应选原 idx59: %v", sel.Keys())
		}
		if !tt.Checked("选择第 60 行") {
			t.Errorf("降序首屏行060 checkbox 应选中")
		}
		tvsScrollUntil(t, tt, "行001", 2000, 12)
		if !tvsSetIs(sel, 59) {
			t.Errorf("滚到降序末尾后选择集应仍为原 idx59: %v", sel.Keys())
		}
		tfClick(t, tt, "行001")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("降序末尾点击行001应替换原 idx0: %v", sel.Keys())
		}
		// 第三次点数量取消排序，原始顺序恢复；选中仍按原 idx0。
		tfClick(t, tt, "数量")
		tt.Frame()
		if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "数量").Sort; got != ui.SortNone {
			t.Fatalf("第三次点数量应取消排序: sort=%v", got)
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)
		if !tt.HasExactText("行001") || !tt.Checked("选择第 1 行") {
			t.Errorf("取消排序回顶后行001应可见且仍选中: texts=%v", tt.Texts())
		}
		if !tvsSetIs(sel, 0) {
			t.Errorf("取消排序后选择集应保持 idx0: %v", sel.Keys())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 60 {
			t.Errorf("排序场景全选应覆盖完整 60 行: len=%d", sel.Len())
		}
	})

	t.Run("paging", func(t *testing.T) {
		cols := tvsCols()
		rows := tvsRows(50)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TablePageSize(10), ant.TableVirtualHeightDIP(180))
		}, 600, 420)
		defer tt.Close()

		if !tt.HasExactText("行001") || tt.HasExactText("行011") {
			t.Fatalf("第 1 页应只显示前 10 行数据: %v", tt.Texts())
		}
		if n := tvsRowLabelCount(tt); n > 12 {
			t.Errorf("分页+虚拟首屏应只建少量行: %d", n)
		}
		if lb := tvsListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) {
			t.Errorf("分页+虚拟主体应限高 180: %+v", lb)
		}
		tfClick(t, tt, "行001")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("第 1 页点行001应选 idx0: %v", sel.Keys())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 50 {
			t.Fatalf("分页下无过滤时表头全选应基于完整 50 行: len=%d", sel.Len())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("全选后表头应 Checked: %+v", a)
		}

		tvsClickButton(t, tt, "2")
		if !tt.HasExactText("行011") || tt.HasExactText("行001") {
			t.Fatalf("翻到第 2 页应显示行011起: %v", tt.Texts())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("第 2 页表头应仍 Checked（全 50 行已选）: %+v", a)
		}
		if !tt.Checked("选择第 11 行") {
			t.Errorf("第 2 页行011（idx10）应显示选中")
		}
		tfClick(t, tt, "选择第 11 行")
		tt.Frame()
		if sel.Len() != 49 || sel.Has(10) {
			t.Errorf("取消第 2 页行011应剩 49 且 idx10 不在 Set: len=%d has10=%v", sel.Len(), sel.Has(10))
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("取消一行后第 2 页表头应 Mixed: %+v", a)
		}
		tfClick(t, tt, "行012")
		tt.Frame()
		if !tvsSetIs(sel, 11) {
			t.Fatalf("第 2 页普通点击行012应替换为原 idx11: %v", sel.Keys())
		}
		if !tt.Checked("选择第 12 行") {
			t.Errorf("第 2 页行012 checkbox 应选中")
		}

		tvsClickButton(t, tt, "1")
		if !tt.HasExactText("行001") || tt.HasExactText("行011") {
			t.Fatalf("翻回第 1 页应显示行001起: %v", tt.Texts())
		}
		if !tvsSetIs(sel, 11) {
			t.Errorf("跨页后选择集应仍按原 idx11 保存: %v", sel.Keys())
		}
		if tt.Checked("选择第 11 行") {
			t.Errorf("第 1 页不应显示未构建的行011选中")
		}
		tfClick(t, tt, "行002")
		tt.Frame()
		tt.HoldModifiers(ui.Cmd)
		tfClick(t, tt, "行003")
		tt.Frame()
		tt.HoldModifiers(0)
		if !tvsSetIs(sel, 1, 2) {
			t.Fatalf("第 1 页 Shift/Cmd 之外的普通+Cmd 点击应为 {1,2}: %v", sel.Keys())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 50 {
			t.Errorf("第 1 页 Mixed 点全选应补全 50 行: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("再点全选应清空: len=%d", sel.Len())
		}
	})
}

// TestTableVirtualSelectOfKeyStable：TableSelectionOf 的 Key 与 TableOf 原始
// Key 绑定；外部 Set 预选跨滚动保留；数据 prepend/重建导致行下标漂移时选中
// 仍按 Key 命中，滚动后的行 Key 与 checkbox 标签不错位。
func TestTableVirtualSelectOfKeyStable(t *testing.T) {
	cols := tvsCols()
	makeRows := func() []ant.TableRow[string] {
		rows := make([]ant.TableRow[string], 80)
		for i := range rows {
			rows[i] = ant.TableRow[string]{
				Key:   fmt.Sprintf("k-%03d", i+1),
				Cells: []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("%d", i+1)},
				Value: fmt.Sprintf("v-%03d", i+1),
			}
		}
		return rows
	}
	rows := makeRows()

	t.Run("preselectedAcrossScroll", func(t *testing.T) {
		sel := ui.NewSet("k-002")
		tt := tfNewTester(func() {
			ant.TableOf(cols, rows, ant.TableSelectionOf(sel), ant.TableVirtualHeightDIP(200))
		}, 600, 420)
		defer tt.Close()

		if !tvsKeyIs(sel, "k-002") {
			t.Fatalf("初始外部 Set 应保持 k-002: %v", sel.Keys())
		}
		if !tt.Checked("选择第 2 行") || tt.Checked("选择第 1 行") {
			t.Errorf("初始预选 k-002 应对应行002且行001未选")
		}
		if n := tvsRowLabelCount(tt); n > 12 {
			t.Errorf("TableOf 虚拟首屏应只建少量行: %d", n)
		}
		if lb := tvsListBounds(t, tt); !tfxNear(lb.H, 200, 1.5) {
			t.Errorf("TableOf 虚拟主体应限高 200: %+v", lb)
		}
		tvsScrollUntil(t, tt, "行080", 2000, 12)
		if !tvsKeyIs(sel, "k-002") {
			t.Errorf("滚到末尾后外部预选 k-002 应仍在 Set: %v", sel.Keys())
		}
		if tt.Checked("选择第 80 行") {
			t.Errorf("末尾行080不应显示选中")
		}
		tfClick(t, tt, "行080")
		tt.Frame()
		if !tvsKeyIs(sel, "k-080") {
			t.Fatalf("滚到底点击行080应替换选择为 Key k-080: %v", sel.Keys())
		}
		if !tt.Checked("选择第 80 行") {
			t.Errorf("选中 k-080 后行080 checkbox 应选中")
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)
		if !tvsKeyIs(sel, "k-080") {
			t.Errorf("回顶后离线 key k-080 应保留在 Set: %v", sel.Keys())
		}
		if tt.Checked("选择第 2 行") || tt.Checked("选择第 1 行") {
			t.Errorf("回顶后行001/002不应误显示选中")
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tvsKeyIs(sel, "k-080", "k-001") {
			t.Fatalf("回顶点行001 checkbox 应按 key 累加 k-001: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "行080", 2000, 12)
		if !tt.Checked("选择第 80 行") {
			t.Errorf("滚到底后 k-080 仍选中，行080 checkbox 应选中（即使期间选过 k-001）")
		}
		tfClick(t, tt, "行080")
		tt.Frame()
		if !tvsKeyIs(sel, "k-080") {
			t.Fatalf("普通点击行080应替换为仅 k-080: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "行001", -2000, 20)
		if tt.Checked("选择第 1 行") {
			t.Errorf("普通点击替换应清除离线 k-001")
		}
	})

	t.Run("rebuildPrepend", func(t *testing.T) {
		sel := ui.NewSet("k-002")
		rows2 := append([]ant.TableRow[string]{{Key: "k-000", Cells: []string{"新增", "0"}, Value: "new"}}, rows...)
		tt := tfNewTester(func() {
			ant.TableOf(cols, rows2, ant.TableSelectionOf(sel), ant.TableVirtualHeightDIP(200))
		}, 600, 420)
		defer tt.Close()

		// 前面插入一行后，原 k-002 的原始下标从 1 漂到 2；选中仍跟 Key。
		if !tt.HasExactText("新增") || !tt.HasExactText("行002") {
			t.Fatalf("重建数据后首屏应含新增与行002: %v", tt.Texts())
		}
		if !tt.Checked("选择第 3 行") || tt.Checked("选择第 1 行") || tt.Checked("选择第 2 行") {
			t.Errorf("prepend 一行后 k-002 应映射行003（新下标2），其他行不选中")
		}
		if !tvsKeyIs(sel, "k-002") {
			t.Fatalf("重建后外部 Set 应保持 k-002: %v", sel.Keys())
		}
		tfClick(t, tt, "行001")
		tt.Frame()
		if !tvsKeyIs(sel, "k-001") {
			t.Fatalf("点击行001应按 key 替换为 k-001: %v", sel.Keys())
		}
		if !tt.Checked("选择第 2 行") || tt.Checked("选择第 3 行") {
			t.Errorf("选择 k-001 后行001（新下标1，标签第2行）应选中，k-002 应取消")
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tvsKeyIs(sel, "k-001", "k-000") {
			t.Fatalf("点新增行 checkbox 应按 key 累加 k-000: %v", sel.Keys())
		}
		if !tt.Checked("选择第 1 行") || !tt.Checked("选择第 2 行") {
			t.Errorf("新增与行001 checkbox 都应显示选中")
		}
	})
}

// TestTableVirtualSelectRTL：虚拟多选（无固定列）在构建期 RTL 与运行时
// SetDirection 下 checkbox 贴逻辑起点（物理右）、行点击/Cmd 正常、滚动后
// 选择保持，切回 LTR 后几何恢复、选择不丢。
func TestTableVirtualSelectRTL(t *testing.T) {
	cols := tvsCols()
	rows := tvsRows(40)

	t.Run("buildRTL", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180))
		}, 600, 360)
		defer tt.Close()

		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		all := tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if cb1.Bounds.X < 500 || !tfxNear(cb1.Bounds.X+cb1.Bounds.W, 575, 2) {
			t.Errorf("构建期 RTL 行 checkbox 应贴右（右缘≈575）: %+v", cb1.Bounds)
		}
		if all.Bounds.X < 500 || !tfxNear(all.Bounds.X+all.Bounds.W, 575, 2) {
			t.Errorf("构建期 RTL 表头全选应贴右: %+v", all.Bounds)
		}
		if n := tvsRowLabelCount(tt); n > 12 {
			t.Errorf("RTL 虚拟首屏应只建少量行: %d", n)
		}
		if lb := tvsListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) {
			t.Errorf("RTL 虚拟主体应限高 180: %+v", lb)
		}
		tfClick(t, tt, "行003")
		tt.Frame()
		if !tvsSetIs(sel, 2) {
			t.Fatalf("RTL 点击行003应选中 idx2: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("RTL 选 1/40 行表头应 Mixed: %+v", a)
		}
		tvsScrollUntil(t, tt, "行040", 2000, 10)
		if !tt.HasExactText("行040") || tt.Checked("选择第 40 行") {
			t.Errorf("RTL 滚动到底应显示行040且未误选: %v", tt.Texts())
		}
		if !tvsSetIs(sel, 2) {
			t.Errorf("RTL 滚到底后 idx2 应保留: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 40 行")
		tt.Frame()
		if !tvsSetIs(sel, 2, 39) {
			t.Fatalf("RTL 点行040 checkbox 应累加 idx39: %v", sel.Keys())
		}
		cb40 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 40 行")
		if cb40.Bounds.X < 500 || !tfxNear(cb40.Bounds.X+cb40.Bounds.W, 575, 2) {
			t.Errorf("RTL 滚动后行 checkbox 仍应贴右: %+v", cb40.Bounds)
		}
		tvsScrollUntil(t, tt, "行001", -2000, 15)
		if !tt.Checked("选择第 3 行") {
			t.Errorf("RTL 回顶后行003应仍显示选中")
		}
		if !tvsSetIs(sel, 2, 39) {
			t.Errorf("RTL 回顶后选择集应保留 {2,39}: %v", sel.Keys())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 40 {
			t.Errorf("RTL 全选应覆盖完整 40 行: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("RTL 再点全选应清空: len=%d", sel.Len())
		}
	})

	t.Run("runtimeSwitch", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180))
		}, 600, 360)
		defer tt.Close()

		cbL0 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if cbL0.Bounds.X > 100 || !tfxNear(cbL0.Bounds.X+cbL0.Bounds.W, 57, 2) {
			t.Errorf("初始 LTR 行 checkbox 应贴左（右缘≈57）: %+v", cbL0.Bounds)
		}
		tfClick(t, tt, "行003")
		tt.Frame()
		if !tvsSetIs(sel, 2) {
			t.Fatalf("LTR 点击行003应选 idx2: %v", sel.Keys())
		}
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tvsSetIs(sel, 2) || !tt.Checked("选择第 3 行") {
			t.Errorf("运行时切 RTL 后选中 idx2/行003 checkbox 应保持: sel=%v checked=%v", sel.Keys(), tt.Checked("选择第 3 行"))
		}
		cbR := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if cbR.Bounds.X < 500 || !tfxNear(cbR.Bounds.X+cbR.Bounds.W, 575, 2) {
			t.Errorf("运行时切 RTL 后 checkbox 应贴右: %+v", cbR.Bounds)
		}
		tfClick(t, tt, "行002")
		tt.Frame()
		if !tvsSetIs(sel, 1) {
			t.Fatalf("切 RTL 后普通点击行002应替换为 idx1: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "行040", 2000, 10)
		tfClick(t, tt, "行040")
		tt.Frame()
		if !tvsSetIs(sel, 39) {
			t.Fatalf("RTL 滚到底点击行040应选 idx39: %v", sel.Keys())
		}
		cb40R := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 40 行")
		if cb40R.Bounds.X < 500 || !tfxNear(cb40R.Bounds.X+cb40R.Bounds.W, 575, 2) || !tt.Checked("选择第 40 行") {
			t.Errorf("RTL 末尾行 checkbox 应贴右且选中: %+v checked=%v", cb40R.Bounds, tt.Checked("选择第 40 行"))
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tvsSetIs(sel, 39) || !tt.Checked("选择第 40 行") {
			t.Errorf("切回 LTR 后末尾选中应保持: sel=%v", sel.Keys())
		}
		cb40L := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 40 行")
		if cb40L.Bounds.X > 100 || !tfxNear(cb40L.Bounds.X+cb40L.Bounds.W, 57, 2) {
			t.Errorf("切回 LTR 后 checkbox 应贴左: %+v", cb40L.Bounds)
		}
		tvsScrollUntil(t, tt, "行001", -2000, 15)
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tvsSetIs(sel, 0, 39) {
			t.Fatalf("切回 LTR 后勾选行001应累加 idx0 并保留离线 idx39: %v", sel.Keys())
		}
	})
}

// TestTableVirtualSelectEmptyState：空 rows 与筛选无命中时虚拟多选不 panic，
// 空态居中、表头仍呈现，无行 checkbox；筛选空态下选择集不被误改。
func TestTableVirtualSelectEmptyState(t *testing.T) {
	t.Run("noRows", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(tvsCols(), nil, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableEmpty("没有数据"))
		}, 600, 400)
		defer tt.Close()
		for _, want := range []string{"全选", "名称", "数量", "没有数据"} {
			if !tt.HasExactText(want) {
				t.Errorf("空 rows 虚拟多选应包含 %q: texts=%v", want, tt.Texts())
			}
		}
		r := tfxRect(t, tt, "没有数据")
		if !tfxNear(r.X+r.W/2, 300, 2) {
			t.Errorf("空态应水平居中于视口: %+v", r)
		}
		if r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("空态应在窗口内: %+v", r)
		}
		if n := tvsRoleCount(tt, ui.RoleCheckBox); n != 1 {
			t.Errorf("空 rows 时只应有表头全选 checkbox（无行 checkbox）: %d", n)
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("空 rows 时全选应为未选非半选: %+v", a)
		}
		if sel.Len() != 0 {
			t.Errorf("空 rows 不应选中任何行: %v", sel.Keys())
		}
	})

	t.Run("filteredEmpty", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "状态", Width: 100, Filters: []ant.TableFilterItem{{Label: "仅停用", Value: "停用"}},
				OnFilter: func(value string, row []string) bool { return row[1] == value }},
		}
		rows := make([][]string, 20)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("行%03d", i+1), "启用"}
		}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableEmpty("没有数据"))
		}, 600, 400)
		defer tt.Close()
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		tfClick(t, tt, "仅停用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("没有数据") {
			t.Fatalf("筛选无命中应显示空态: texts=%v", tt.Texts())
		}
		if tvsRowLabelCount(tt) != 0 {
			t.Errorf("筛选空态不应残留行文本: %v", tt.Texts())
		}
		r := tfxRect(t, tt, "没有数据")
		if !tfxNear(r.X+r.W/2, 300, 2) || r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("筛选空态应居中且在窗口内: %+v", r)
		}
		if n := tvsRoleCount(tt, ui.RoleCheckBox); n != 1 {
			t.Errorf("筛选空态只应有表头全选 checkbox: %d", n)
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("筛选空态全选应为未选非半选: %+v", a)
		}
		if sel.Len() != 0 {
			t.Errorf("筛选空态不应改变空选择集: %v", sel.Keys())
		}
	})
}

// TestTableVirtualSelectTableRenderAndEllipsis：虚拟多选 + TableRender 时
// 行内自绘按钮的点击不触发行选择替换/切换（只走按钮自身），点击行文本仍按
// 整行选择；默认文本列的 Ellipsis 在虚拟多选下仍单行省略。
func TestTableVirtualSelectTableRenderAndEllipsis(t *testing.T) {
	t.Run("rowButtonDoesNotSelect", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 180}, {Title: "操作", Width: 120}}
		rows := make([][]string, 30)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("操作%02d", i+1)}
		}
		sel := ui.NewSet[int]()
		clicks := 0
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(220),
				ant.TableRender(func(row, col int) ui.Element {
					if col == 1 {
						return ant.Button(fmt.Sprintf("操作%02d", row+1), ant.Size(ant.Small),
							ant.OnClick(func() { clicks++ }))
					}
					return ui.Text(rows[row][col])
				}))
		}, 600, 420)
		defer tt.Close()

		if !tt.HasExactText("操作01") || tt.HasExactText("操作30") {
			t.Fatalf("虚拟首屏应只构建前几行 TableRender: %v", tt.Texts())
		}
		if n := tvsRowLabelCount(tt); n > 12 {
			t.Errorf("TableRender 虚拟首屏应只建少量行: %d", n)
		}
		tfClick(t, tt, "操作01")
		tt.Frame()
		if clicks != 1 {
			t.Fatalf("点击行内自绘按钮应触发按钮回调: clicks=%d", clicks)
		}
		if sel.Len() != 0 {
			t.Fatalf("点击行内自绘按钮不应触发行选择: %v", sel.Keys())
		}
		tfClick(t, tt, "行001")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("点击行文本仍应整行替换选择 idx0: %v", sel.Keys())
		}
		tfClick(t, tt, "操作02")
		tt.Frame()
		if clicks != 2 || !tvsSetIs(sel, 0) {
			t.Errorf("选中后点按钮应只触发回调、不改选择: clicks=%d sel=%v", clicks, sel.Keys())
		}
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsSetIs(sel, 0, 1) {
			t.Fatalf("行 checkbox 与按钮应互不干扰: %v", sel.Keys())
		}
		tfClick(t, tt, "操作02")
		tt.Frame()
		if clicks != 3 || !tvsSetIs(sel, 0, 1) {
			t.Errorf("再点按钮不应改选择: clicks=%d sel=%v", clicks, sel.Keys())
		}
		tvsScrollUntil(t, tt, "行030", 2000, 12)
		tfClick(t, tt, "行030")
		tt.Frame()
		if !tvsSetIs(sel, 29) || clicks != 3 {
			t.Errorf("滚到底点击行030应替换 idx29 且不触发按钮: sel=%v clicks=%d", sel.Keys(), clicks)
		}
		if !tt.HasExactText("操作30") {
			t.Errorf("滚到底应构建行030的自绘按钮: %v", tt.Texts())
		}
	})

	t.Run("ellipsisDefaultText", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "长文本", Width: 140, Ellipsis: true},
			{Title: "数量", Width: 100},
		}
		rows := make([][]string, 30)
		for i := range rows {
			rows[i] = []string{tvsLongText, fmt.Sprintf("%d", i+1)}
		}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180))
		}, 600, 360)
		defer tt.Close()

		long, ok := tt.Find(tvsLongText)
		if !ok {
			t.Fatalf("虚拟省略列未找到长文本: %v", tt.Texts())
		}
		if want := float32(140 - 32); tfAbs(long.W-want) > 1.5 {
			t.Errorf("虚拟省略文本盒宽应=列宽-内边距（≈108）: %.2f", long.W)
		}
		if long.H > 24 {
			t.Errorf("虚拟省略列应为单行省略: H=%.2f", long.H)
		}
		if n := tvsRowLabelCount(tt); n != 0 {
			t.Errorf("该场景正文行标签不是行NNN: %d", n)
		}
		if n := len(tt.AccessAll()); n >= 70 {
			t.Errorf("虚拟省略多选节点应远小于 30 行: %d", n)
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("虚拟省略列点行001 checkbox 应选 idx0: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "30", 2000, 12)
		tfClick(t, tt, "选择第 30 行")
		tt.Frame()
		if !tvsSetIs(sel, 0, 29) {
			t.Fatalf("滚到底勾选行030 checkbox 应累加 idx29: %v", sel.Keys())
		}
		tvsScrollUntil(t, tt, "选择第 1 行", -2000, 20)
		if !tt.Checked("选择第 1 行") || !tvsSetIs(sel, 0, 29) {
			t.Errorf("回顶后行001应选中且离线 idx29 保留在 Set: sel=%v checked1=%v", sel.Keys(), tt.Checked("选择第 1 行"))
		}
	})
}

func tvsTreeRows() [][]string {
	return [][]string{{"根A", "1"}, {"子A1", "2"}, {"子A2", "3"}, {"根B", "4"}, {"子B1", "5"}}
}

func tvsTreeKids(i int) []int {
	switch i {
	case 0:
		return []int{1, 2}
	case 3:
		return []int{4}
	}
	return nil
}

// TestTableVirtualSelectExpand：TableExpandable + TableVirtualHeightDIP 的
// 既有虚拟行构建现状锁（无多选与新增虚拟多选）；展开/收起、行点击、checkbox、
// 全选与选择集保持均正常。
func TestTableVirtualSelectExpand(t *testing.T) {
	cols := []ant.TableColumn{{Title: "名称", Width: 140}, {Title: "数量", Width: 100}}
	rows := tvsTreeRows()
	kids := tvsTreeKids

	t.Run("noSelection", func(t *testing.T) {
		expanded := ui.NewSet(0)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableExpandable(kids, expanded), ant.TableVirtualHeightDIP(160))
		}, 520, 340)
		defer tt.Close()

		for _, want := range []string{"名称", "数量", "根A", "子A1", "子A2", "根B"} {
			if !tt.HasExactText(want) {
				t.Errorf("虚拟树形展开初始应包含 %q: %v", want, tt.Texts())
			}
		}
		if tt.HasExactText("子B1") {
			t.Errorf("根B 未展开不应显示子B1: %v", tt.Texts())
		}
		if n := tvsRowLabelCount(tt); n != 0 {
			t.Errorf("树形场景行标签不是行NNN: %d", n)
		}
		tg := tfeToggleAt(t, tt, tfeCollapseLabel(), "根A")
		tt.ClickAt(tg.Center())
		tt.Frame()
		tt.Frame()
		if expanded.Len() != 0 || tt.HasExactText("子A1") || tt.HasExactText("子A2") {
			t.Errorf("点根A箭头收起应隐藏子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		tgExp := tfeToggleAt(t, tt, tfeExpandLabel(), "根A")
		tt.ClickAt(tgExp.Center())
		tt.Frame()
		tt.Frame()
		if !expanded.Has(0) || !tt.HasExactText("子A1") || !tt.HasExactText("子A2") {
			t.Errorf("再点根A箭头应重新展开子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		if lb := tvsListBounds(t, tt); lb.H > 160+1.5 {
			t.Errorf("虚拟树形主体仍应限高 160: %+v", lb)
		}
	})

	t.Run("withSelection", func(t *testing.T) {
		expanded := ui.NewSet(0)
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableExpandable(kids, expanded), ant.TableVirtualHeightDIP(160))
		}, 520, 340)
		defer tt.Close()

		if !tt.HasExactText("全选") || !tt.HasExactText("收起行") || !tt.HasExactText("子A1") || !tt.HasExactText("子A2") {
			t.Fatalf("虚拟树形多选初始应显示表头全选、展开箭头与子行: %v", tt.Texts())
		}
		tfClick(t, tt, "根A")
		tt.Frame()
		if !tvsSetIs(sel, 0) {
			t.Fatalf("虚拟树形点父行根A应选 idx0: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsSetIs(sel, 0, 1) {
			t.Fatalf("虚拟树形点子行A1 checkbox 应累加 idx1: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 2/5 树形行时表头应 Mixed: %+v", a)
		}
		tg := tfeToggleAt(t, tt, tfeCollapseLabel(), "根A")
		tt.ClickAt(tg.Center())
		tt.Frame()
		tt.Frame()
		if expanded.Len() != 0 || tt.HasExactText("子A1") || tt.HasExactText("子A2") {
			t.Errorf("虚拟树形收起根A应隐藏子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		if !tvsSetIs(sel, 0, 1) {
			t.Errorf("收起后选择集（含隐藏子行 idx1）应保留: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("收起后表头仍应按完整 rows 显示 Mixed: %+v", a)
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 5 {
			t.Errorf("虚拟树形无过滤全选应覆盖完整 5 行（含隐藏子行）: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("虚拟树形再点全选应清空: len=%d", sel.Len())
		}
		tgExp := tfeToggleAt(t, tt, tfeExpandLabel(), "根A")
		tt.ClickAt(tgExp.Center())
		tt.Frame()
		tt.Frame()
		if !expanded.Has(0) || !tt.HasExactText("子A1") {
			t.Fatalf("再展开根A后应重新显示子A1: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		tfClick(t, tt, "根A")
		tt.Frame()
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsSetIs(sel, 0, 1) || !tt.Checked("选择第 2 行") {
			t.Errorf("收起态勾选子行A1 checkbox 与根A行应可选中: sel=%v", sel.Keys())
		}
	})
}

// TestTableVirtualSelectAccessibilityAndFocus：虚拟多选行 checkbox 具 checkbox
// 角色、独立朗读名与 Tab 停靠（非 button）；Tab 顺序从全选→可排序表头→各行
// checkbox，Space 切换本行；Tab 到靠后行时虚拟列表自动滚入并显示，不回退/
// 错位；选中状态在自动滚动后保持。
func TestTableVirtualSelectAccessibilityAndFocus(t *testing.T) {
	cols := []ant.TableColumn{{Title: "名称", Width: 180}, {Title: "数量", Width: 100, Sortable: true}}
	rows := tvsRows(40)
	sel := ui.NewSet[int]()
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180))
	}, 600, 360)
	defer tt.Close()

	cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
	if !tt.HasExactText("行001") || cb1.Checked || cb1.Bounds.H <= 0 {
		t.Errorf("行001 checkbox 应为可访问、未选中且有几何: %+v", cb1)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "选择第 1 行"); ok {
		t.Errorf("行 checkbox 不应暴露为 button")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "行001"); ok {
		t.Errorf("虚拟多选普通行不应暴露为 button（避免吞并 checkbox）")
	}
	if n := tvsRoleCount(tt, ui.RoleCheckBox); n < 2 || n > 12 {
		t.Errorf("虚拟首屏 checkbox 节点数应少量: %d", n)
	}

	var seq []string
	for i := 0; i < 12; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		f := tfFocusedName(tt)
		seq = append(seq, f)
		switch f {
		case "选择第 1 行":
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !tvsSetIs(sel, 0) || !tt.Checked("选择第 1 行") {
				t.Errorf("Tab 到行001 checkbox 后 Space 应选中 idx0: sel=%v checked=%v", sel.Keys(), tt.Checked("选择第 1 行"))
			}
		case "选择第 2 行":
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if !tvsSetIs(sel, 0, 1) || !tt.Checked("选择第 2 行") {
				t.Errorf("Tab 到行002 checkbox 后 Space 应累加 idx1: sel=%v", sel.Keys())
			}
		}
	}
	want := []string{"全选", "数量"}
	for i := 1; i <= 10; i++ {
		want = append(want, fmt.Sprintf("选择第 %d 行", i))
	}
	if strings.Join(seq, ",") != strings.Join(want, ",") {
		t.Fatalf("虚拟多选 Tab 顺序不符:\ngot =%v\nwant=%v", seq, want)
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("选中 2/40 行时表头应 Mixed: %+v", a)
	}
	var fb ui.Rect
	foundFocus := false
	for _, a := range tt.AccessAll() {
		if a.Focused {
			fb, foundFocus = a.Bounds, true
		}
	}
	if !foundFocus || fb.H <= 0 || fb.Y < 0 || fb.Y+fb.H > 360 {
		t.Errorf("Tab 到行010 checkbox 时应自动滚入视口并具可见几何: %+v found=%v texts=%v", fb, foundFocus, tt.Texts())
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if !tvsSetIs(sel, 0, 1, 9) {
		t.Fatalf("Tab 到行010 后 Space 应选中 idx9 并保留前两行: %v", sel.Keys())
	}
	tvsScrollUntil(t, tt, "行001", -2000, 15)
	if !tt.Checked("选择第 1 行") || !tt.Checked("选择第 2 行") || !tvsSetIs(sel, 0, 1, 9) {
		t.Errorf("自动滚动后回顶，行001/002 应仍选中且选中集不变: sel=%v checked1=%v checked2=%v",
			sel.Keys(), tt.Checked("选择第 1 行"), tt.Checked("选择第 2 行"))
	}
}

// TestTableVirtualSelectZeroRegression：
//   - 旧 virtual 无多选场景整图 hash 不变；
//   - 旧非虚拟多选场景整图 hash 不变；
//   - virtualH>0 + Fixed/ScrollX + 多选仍回退（忽略固定/横滚，虚拟路径且整图
//     与剥离 Fixed/ScrollX 的虚拟多选一致，无横向滚动）。
func TestTableVirtualSelectZeroRegression(t *testing.T) {
	t.Run("virtualNoMultiHashUnchanged", func(t *testing.T) {
		cols := tvsCols()
		tt := tfNewTester(func() {
			ant.Table(cols, tvsRows(120), ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()
		if got := tfxHash(tt); got != tvsVirtualNoMultiHash {
			t.Errorf("旧虚拟无多选整图 hash 变了:\n got=%s\nwant=%s", got, tvsVirtualNoMultiHash)
		}
	})

	t.Run("nonVirtualMultiHashUnchanged", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 140}, {Title: "数量", Sortable: true}}
		rows := [][]string{{"甲", "10"}, {"乙", "20"}, {"丙", "30"}, {"丁", "40"}, {"戊", "50"}}
		sel := ui.NewSet[int](1, 3)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel))
		}, 520, 320)
		defer tt.Close()
		if got := tfxHash(tt); got != tvsNonVirtualMultiHash {
			t.Errorf("旧非虚拟多选整图 hash 变了:\n got=%s\nwant=%s", got, tvsNonVirtualMultiHash)
		}
	})

	t.Run("virtualWithFixedAndMultiFallsBack", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft}, {Title: "数量", Width: 100}}
		rows := tvsRows(60)
		selA, selB := ui.NewSet[int](), ui.NewSet[int]()
		withFixed := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(selA), ant.TableVirtualHeightDIP(120), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(tfxStripFixed(cols), rows, ant.TableSelection(selB), ant.TableVirtualHeightDIP(120))
		}, 600, 420)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("virtualH>0 + Fixed/ScrollX + Selection 应回退忽略固定（整图与剥离 Fixed/ScrollX 一致）")
		}
		if n := tvsRowLabelCount(withFixed); n > 12 {
			t.Errorf("回退后仍应走虚拟多选只建少量行: %d", n)
		}
		if lb := tvsListBounds(t, withFixed); !tfxNear(lb.H, 120, 1.5) {
			t.Errorf("回退后主体仍应限高 120: %+v", lb)
		}
		x0 := tfxRect(t, withFixed, "行001").X
		withFixed.Scroll(ui.Point{X: 300, Y: 150}, 2000, 0)
		withFixed.Frame()
		withFixed.Frame()
		if x := tfxRect(t, withFixed, "行001").X; !tfxNear(x, x0, 0.75) {
			t.Errorf("virtualH>0 回退路径不应有横向滚动: X %v→%v", x0, x)
		}
		tfClick(t, withFixed, "行001")
		withFixed.Frame()
		if !tvsSetIs(selA, 0) {
			t.Errorf("回退后虚拟多选点击行001应选 idx0: %v", selA.Keys())
		}
		if selB.Len() != 0 {
			t.Errorf("独立对照 tester 的选择集不应被写: %v", selB.Keys())
		}
	})
}

// TestTableVirtualSelectCompactSize：紧凑档 TableSize(ant.Small) 下虚拟多选
// 行距变化但行复选框/整行点击命中仍对齐、滚动后选择仍按原始下标保存。
func TestTableVirtualSelectCompactSize(t *testing.T) {
	cols := tvsCols()
	rows := tvsRows(60)
	sel := ui.NewSet[int]()
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows, ant.TableSize(ant.Small), ant.TableSelection(sel), ant.TableVirtualHeightDIP(180))
	}, 600, 420)
	defer tt.Close()

	if lb := tvsListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) {
		t.Errorf("紧凑档虚拟主体应限高 180: %+v", lb)
	}
	if n := tvsRowLabelCount(tt); n < 3 || n > 16 {
		t.Errorf("紧凑档首屏构建行数异常: %d", n)
	}
	r1, r2 := tfxRect(t, tt, "行001"), tfxRect(t, tt, "行002")
	if pitch := r2.Y - r1.Y; pitch <= 24 || pitch >= 48 {
		t.Errorf("紧凑档行距应明显小于标准档（约 40）: %.2f", pitch)
	}
	cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
	if !tfxNear(cb1.Bounds.H, internal.ControlHeight(th, ant.Small), 1.5) {
		t.Errorf("紧凑档行 checkbox 高应随尺寸: got=%v want=%v", cb1.Bounds.H, internal.ControlHeight(th, ant.Small))
	}
	tt.ClickAt(r2.Center())
	tt.Frame()
	if !tvsSetIs(sel, 1) {
		t.Fatalf("紧凑档点行002应选 idx1: %v", sel.Keys())
	}
	tfClick(t, tt, "选择第 3 行")
	tt.Frame()
	if !tvsSetIs(sel, 1, 2) {
		t.Fatalf("紧凑档点行003 checkbox 应累加 idx2: %v", sel.Keys())
	}
	tvsScrollUntil(t, tt, "行060", 2000, 12)
	if !tvsSetIs(sel, 1, 2) {
		t.Errorf("紧凑档滚到底后低位选择应保留: %v", sel.Keys())
	}
	if tt.Checked("选择第 60 行") {
		t.Errorf("滚入的末尾行不应误显示选中")
	}
	tfClick(t, tt, "选择第 60 行")
	tt.Frame()
	if !tvsSetIs(sel, 1, 2, 59) {
		t.Fatalf("紧凑档末尾行 checkbox 应切到 idx59: %v", sel.Keys())
	}
	if n := len(tt.AccessAll()); n >= 100 {
		t.Errorf("紧凑档虚拟列表节点仍应少量: %d", n)
	}
	tvsScrollUntil(t, tt, "行001", -2000, 20)
	if !tt.Checked("选择第 2 行") || !tt.Checked("选择第 3 行") || !tvsSetIs(sel, 1, 2, 59) {
		t.Errorf("紧凑档回顶后行002/003应仍选中且离线 idx59 保留: sel=%v", sel.Keys())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("紧凑档选 3/60 行时表头应 Mixed: %+v", a)
	}
}

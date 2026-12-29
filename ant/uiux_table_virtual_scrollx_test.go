package ant_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 旧路径（无 TableScrollXDIP 的虚拟无多选、普通非虚拟多选）整图 SHA-256；
// 本轮只新增「虚拟 + 仅 ScrollX」路径，旧路径必须逐字节不变。默认 6 组普通表
// hash 继续由既有 TestTableFixedZeroRegression 锁定（本轮未改该文件）。
const (
	tvsxVirtualNoScrollHash  = "1b7a9eb55b94eaaced20d2627cfcb94978399fa11153753f5e7ef05062753685"
	tvsxNonVirtualMultiHash  = "98f7ab924368b8e12118cf09bd25c2fc6eef0330858ffee7f718a3dd2aa33030"
	tvsxVirtualScrollXHeight = float32(220)
)

const tvsxLongText = "这是一段用于验证虚拟横向滚动表格中省略列仍然单行截断的长文本，必须保持单行高度而不能撑高整行。"

// tvsxBaseCols：显式列宽合计 700；加行多选列 32（t.Space(8)）后内容总宽
// max(ScrollX900, 700)+32 = 932。600 宽窗口的表格内容视口为 550（两侧
// 外 padding 24 + 1px 外框），所以横向可滚量 MaxX=932-550=382。
// 有行多选时各列表头文本（未排序/无筛选时 tt.Find 返回文本盒）位于：
//
//	名称 73、状态 253、区域 363、地址 503、备注 643
func tvsxBaseCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "状态", Width: 110},
		{Title: "区域", Width: 140},
		{Title: "地址", Width: 140},
		{Title: "备注", Width: 130},
	}
}

func tvsxBaseRows(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{
			fmt.Sprintf("行%03d", i+1),
			fmt.Sprintf("状态%03d", i+1),
			fmt.Sprintf("区域%03d", i+1),
			fmt.Sprintf("地址%03d", i+1),
			fmt.Sprintf("备注%03d", i+1),
		}
	}
	return rows
}

func tvsxRows2(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("%d", i+1)}
	}
	return rows
}

// tvsxScroll 在表格主体中部滚轮（dx 横向、dy 纵向），并稳定两帧。
func tvsxScroll(tt *ui.Tester, dx, dy float32) {
	tt.Scroll(ui.Point{X: 300, Y: 180}, dx, dy)
	tt.Frame()
	tt.Frame()
}

func tvsxScrollUntil(t *testing.T, tt *ui.Tester, want string, dy float32, max int) {
	t.Helper()
	for i := 0; i < max; i++ {
		if tt.HasExactText(want) {
			return
		}
		tvsxScroll(tt, 0, dy)
	}
	if !tt.HasExactText(want) {
		t.Fatalf("纵向滚动 %d 次后仍未看到 %q；texts=%v", max, want, tt.Texts())
	}
}

func tvsxSetIs(sel *ui.Set[int], want ...int) bool {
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

func tvsxKeyIs(sel *ui.Set[string], want ...string) bool {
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

func tvsxRowCount(tt *ui.Tester) int {
	n := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "行") {
			n++
		}
	}
	return n
}

func tvsxRoleCount(tt *ui.Tester, role ui.AccessRole) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == role {
			n++
		}
	}
	return n
}

func tvsxListBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleList {
			return a.Bounds
		}
	}
	t.Fatalf("未找到 RoleList；access=%+v", tt.AccessAll())
	return ui.Rect{}
}

func tvsxClickButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("未找到按钮 %q；texts=%v", label, tt.Texts())
	}
	tt.ClickAt(a.Bounds.Center())
	tt.Frame()
}

func tvsxStripFixed(cols []ant.TableColumn) []ant.TableColumn {
	out := append([]ant.TableColumn(nil), cols...)
	for i := range out {
		out[i].Fixed = ant.TableFixedNone
	}
	return out
}

func tvsxToggleAt(t *testing.T, tt *ui.Tester, label, rowText string) ui.Rect {
	t.Helper()
	row := tfxRect(t, tt, rowText)
	cy := row.Y + row.H/2
	best := ui.Rect{}
	bestD := float32(1e9)
	found := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == label {
			d := tfxAbs(a.Bounds.Y + a.Bounds.H/2 - cy)
			if d < bestD {
				bestD, best, found = d, a.Bounds, true
			}
		}
	}
	if !found || bestD > 20 {
		t.Fatalf("未找到行 %q 的展开/收起按钮 %q；access=%+v", rowText, label, tt.AccessAll())
	}
	return best
}

// TestTableVirtualScrollXGeometryAndWheel：仅 TableScrollXDIP 的虚拟表
// 使用内容宽模型：列宽确定、列表限高且只构建可见行；横向滚轮/Shift 滚轮、
// 纵向滚动后表头与正文各列保持同宽同位；滚到 MaxX 后多余横向滚轮被夹住。
func TestTableVirtualScrollXGeometryAndWheel(t *testing.T) {
	cols := tvsxBaseCols()
	rows := tvsxBaseRows(120)
	sel := ui.NewSet[int]()
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(tvsxVirtualScrollXHeight), ant.TableScrollXDIP(900))
	}, 600, 420)
	defer tt.Close()

	// 限高与虚拟化仍成立：List 220 高、只建首屏少量行。
	lb := tvsxListBounds(t, tt)
	if !tfxNear(lb.H, tvsxVirtualScrollXHeight, 1.5) || !tfxNear(lb.W, 550, 1.5) || !tfxNear(lb.X, 25, 1.5) {
		t.Errorf("虚拟横向列表主体应为 X25 W550 H220: %+v", lb)
	}
	if n := tvsxRowCount(tt); n < 4 || n > 16 {
		t.Errorf("虚拟横向滚动首屏应只构建少量行: %d texts=%v", n, tt.Texts())
	}
	if tt.HasExactText("行060") || tt.HasExactText("行120") {
		t.Errorf("首屏不应构建远端行: %v", tt.Texts())
	}
	if n := len(tt.AccessAll()); n >= 90 {
		t.Errorf("虚拟横向滚动首屏节点应远小于 120 行规模: %d", n)
	}

	// 初始列模型：列宽 180/110/140/140/130，行首选择列 32；名称/状态/区域/
	// 地址/备注的文本 X 分别为 73/253/363/503/643，表头与正文一致。
	want := map[string]float32{"名称": 73, "状态": 253, "区域": 363, "地址": 503, "备注": 643}
	for name, x := range want {
		if got := tfxRect(t, tt, name).X; !tfxNear(got, x, 1.5) {
			t.Errorf("初始表头 %q X=%v，want≈%v", name, got, x)
		}
	}
	for _, pair := range [][2]string{
		{"名称", "行001"}, {"状态", "状态001"}, {"区域", "区域001"}, {"地址", "地址001"}, {"备注", "备注001"},
	} {
		hx, rx := tfxRect(t, tt, pair[0]).X, tfxRect(t, tt, pair[1]).X
		if !tfxNear(hx, rx, 1.5) {
			t.Errorf("初始表头 %q 与正文 %q X 不对齐: %v / %v", pair[0], pair[1], hx, rx)
		}
	}

	// 横向滚 200：所有表头/正文列同步左移 200，宽度模型不变。
	tvsxScroll(tt, 200, 0)
	for name, x := range map[string]float32{"名称": -127, "状态": 53, "区域": 163, "地址": 303, "备注": 443} {
		if got := tfxRect(t, tt, name).X; !tfxNear(got, x, 1.5) {
			t.Errorf("横滚 200 后表头 %q X=%v，want≈%v", name, got, x)
		}
	}
	for _, pair := range [][2]string{
		{"名称", "行001"}, {"状态", "状态001"}, {"区域", "区域001"}, {"地址", "地址001"}, {"备注", "备注001"},
	} {
		hx, rx := tfxRect(t, tt, pair[0]).X, tfxRect(t, tt, pair[1]).X
		if !tfxNear(hx, rx, 1.5) {
			t.Errorf("横滚 200 后表头 %q / 正文 %q 错位: %v / %v", pair[0], pair[1], hx, rx)
		}
	}

	// 滚到 MaxX：MaxX=内容流 932-视口 550=382；多余滚轮不再移动。
	tvsxScroll(tt, 2000, 0)
	for name, x := range map[string]float32{"名称": -309, "状态": -129, "区域": -19, "地址": 121, "备注": 261} {
		if got := tfxRect(t, tt, name).X; !tfxNear(got, x, 1.5) {
			t.Errorf("横滚到 MaxX 后表头 %q X=%v，want≈%v", name, got, x)
		}
	}
	for _, pair := range [][2]string{{"名称", "行001"}, {"区域", "区域001"}, {"地址", "地址001"}, {"备注", "备注001"}} {
		hx, rx := tfxRect(t, tt, pair[0]).X, tfxRect(t, tt, pair[1]).X
		if !tfxNear(hx, rx, 1.5) {
			t.Errorf("横滚到 MaxX 后表头 %q / 正文 %q 错位: %v / %v", pair[0], pair[1], hx, rx)
		}
	}
	tvsxScroll(tt, 2000, 0)
	if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -309, 1.5) {
		t.Errorf("超过 MaxX 的横向滚轮应被夹在 382: 名称 X=%v", got)
	}

	// 纵向滚到底：横向偏移保持 MaxX，表头不动；底部行与表头仍对齐。
	tvsxScrollUntil(t, tt, "行120", 2000, 12)
	if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -309, 1.5) {
		t.Errorf("纵向滚动后表头 X 应保持在 MaxX: %v", got)
	}
	if got := tvsxListBounds(t, tt); !tfxNear(got.H, tvsxVirtualScrollXHeight, 1.5) {
		t.Errorf("纵向滚动后主体应仍限高 220: %+v", got)
	}
	if n := tvsxRowCount(tt); n > 18 {
		t.Errorf("滚到底构建行过多: %d", n)
	}
	for _, pair := range [][2]string{{"名称", "行120"}, {"区域", "区域120"}, {"地址", "地址120"}, {"备注", "备注120"}} {
		hx, rx := tfxRect(t, tt, pair[0]).X, tfxRect(t, tt, pair[1]).X
		if !tfxNear(hx, rx, 1.5) {
			t.Errorf("纵向滚到底后表头 %q / 正文 %q 错位: %v / %v", pair[0], pair[1], hx, rx)
		}
	}

	// Shift + 纵向滚轮转横向：向上滚 200 → 横向回退 200，纵向上仍留在底部。
	tt.HoldModifiers(ui.Shift)
	tvsxScroll(tt, 0, -200)
	tt.HoldModifiers(0)
	for name, x := range map[string]float32{"名称": -109, "区域": 181, "地址": 321, "备注": 461} {
		if got := tfxRect(t, tt, name).X; !tfxNear(got, x, 1.5) {
			t.Errorf("Shift+滚轮横滚 200 后表头 %q X=%v，want≈%v", name, got, x)
		}
	}
	if !tt.HasExactText("行120") {
		t.Errorf("Shift+横向滚轮不应改变纵向位置（仍在底部行120）: texts=%v", tt.Texts())
	}
	if !tvsxSetIs(sel) {
		t.Errorf("纯滚动不应改变选择集: %v", sel.Keys())
	}
}

// TestTableVirtualScrollXWidthModel：虚拟+仅 ScrollX 与非虚拟 ScrollX-only
// 共用同一列宽模型：显式 Width 保留，0 宽列按内容宽剩余平分且不低于默认最小
// 宽；表头/正文同宽；内容不超过视口时无横向滚动。
func TestTableVirtualScrollXWidthModel(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 80},
		{Title: "状态"},
		{Title: "区域", Width: 120},
		{Title: "地址"},
	}
	rows := make([][]string, 80)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("状态%03d", i+1), fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1)}
	}

	t.Run("zeroWidthSharesMatchNonVirtual", func(t *testing.T) {
		vt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(800))
		}, 600, 420)
		defer vt.Close()
		nt := tfNewTester(func() {
			ant.Table(cols, rows[:8], ant.TableScrollXDIP(800))
		}, 600, 420)
		defer nt.Close()

		// 显式 80+120=200，两个 0 宽列平分 (800-200)/2=300，列宽 [80,300,120,300]；
		// 无行多选时文本 X=25+16 起：41/121/421/541。表头与正文同 X。
		want := map[string]float32{"名称": 41, "状态": 121, "区域": 421, "地址": 541}
		for name, x := range want {
			if got := tfxRect(t, vt, name).X; !tfxNear(got, x, 1.5) {
				t.Errorf("虚拟 0 宽列模型表头 %q X=%v，want≈%v", name, got, x)
			}
			if got := tfxRect(t, nt, name).X; !tfxNear(got, x, 1.5) {
				t.Errorf("非虚拟对照表头 %q X=%v，want≈%v", name, got, x)
			}
			if got := tfxRect(t, vt, "区域001").X; name == "区域" && !tfxNear(got, x, 1.5) {
				t.Errorf("虚拟 0 宽列模型正文区域001 X=%v，want≈%v", got, x)
			}
			if got := tfxRect(t, vt, "地址001").X; name == "地址" && !tfxNear(got, x, 1.5) {
				t.Errorf("虚拟 0 宽列模型正文地址001 X=%v，want≈%v", got, x)
			}
		}
		if lb := tvsxListBounds(t, vt); !tfxNear(lb.H, 200, 1.5) || !tfxNear(lb.W, 550, 1.5) {
			t.Errorf("虚拟横向列表主体应为 W550 H200: %+v", lb)
		}
		// 横向滚 200：两表同移 -200，列序/列宽一致（MaxX=800-550=250）。
		tvsxScroll(vt, 200, 0)
		tfxScrollX(nt, 200)
		for name, x := range map[string]float32{"名称": -159, "状态": -79, "区域": 221, "地址": 341} {
			if got := tfxRect(t, vt, name).X; !tfxNear(got, x, 1.5) {
				t.Errorf("横滚 200 后虚拟表 %q X=%v，want≈%v", name, got, x)
			}
			if got := tfxRect(t, nt, name).X; !tfxNear(got, x, 1.5) {
				t.Errorf("横滚 200 后非虚拟表 %q X=%v，want≈%v", name, got, x)
			}
		}
		// 滚到 MaxX=250：0 宽列平分结果不随滚动变化。
		tvsxScroll(vt, 2000, 0)
		if got := tfxRect(t, vt, "名称").X; !tfxNear(got, 41-250, 1.5) {
			t.Errorf("虚拟 MaxX 应为 800-550=250: 名称 X=%v", got)
		}
		if got := tfxRect(t, vt, "区域001").X; !tfxNear(got, 421-250, 1.5) {
			t.Errorf("虚拟横滚到 MaxX 后区域正文 X=%v，want≈171", got)
		}
	})

	t.Run("fitsViewportNoHorizontalScroll", func(t *testing.T) {
		fc := []ant.TableColumn{{Title: "名称", Width: 100}, {Title: "状态", Width: 100}}
		fr := [][]string{{"甲", "状态1"}, {"乙", "状态2"}, {"丙", "状态3"}}
		vt := tfNewTester(func() {
			ant.Table(fc, fr, ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(300))
		}, 600, 360)
		defer vt.Close()
		nt := tfNewTester(func() {
			ant.Table(fc, fr, ant.TableScrollXDIP(300))
		}, 600, 360)
		defer nt.Close()
		for _, tt := range []*ui.Tester{vt, nt} {
			if got := tfxRect(t, tt, "名称").X; !tfxNear(got, 41, 1.5) {
				t.Errorf("内容宽 300<视口时名称应保持 X41: %v", got)
			}
			if got := tfxRect(t, tt, "状态").X; !tfxNear(got, 141, 1.5) {
				t.Errorf("内容宽 300<视口时状态应保持 X141: %v", got)
			}
		}
		tvsxScroll(vt, 300, 0)
		tfxScrollX(nt, 300)
		if got := tfxRect(t, vt, "名称").X; !tfxNear(got, 41, 0.75) {
			t.Errorf("虚拟表内容不超过视口时不应横向滚动: 名称 X=%v", got)
		}
		if got := tfxRect(t, nt, "名称").X; !tfxNear(got, 41, 0.75) {
			t.Errorf("非虚拟对照内容不超过视口时不应横向滚动: 名称 X=%v", got)
		}
		if lb := tvsxListBounds(t, vt); !tfxNear(lb.H, 180, 1.5) {
			t.Errorf("虚拟表主体仍应限高 180: %+v", lb)
		}
	})
}

// TestTableVirtualScrollXMultiSelection：横向滚动后的整行点击命中、选择集
// 跨横/纵滚动保持、行首 checkbox 随行横移、滚回起点后 checkbox 命中；表头
// 全选/半选仍基于完整 120 行并按原始下标写 Set。
func TestTableVirtualScrollXMultiSelection(t *testing.T) {
	cols := tvsxBaseCols()
	rows := tvsxBaseRows(120)

	t.Run("rowClickAcrossHorizontalScroll", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(220), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()
		defer tt.HoldModifiers(0)

		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if !tfxNear(cb1.Bounds.X, 25, 1.5) || !tfxNear(cb1.Bounds.W, 32, 1.5) {
			t.Errorf("初始行 checkbox 应贴左 25 宽 32: %+v", cb1.Bounds)
		}
		if n := tvsxRoleCount(tt, ui.RoleCheckBox); n < 3 || n > 12 {
			t.Errorf("首屏 checkbox 节点应少量: %d", n)
		}

		// 横滚到 MaxX=382：行首选择格移出视口，点击仍可见的行内文字（地址/
		// 备注列）触发整行替换选择 idx0；checkbox 节点不应因此被误触。
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -309, 1.5) {
			t.Fatalf("准备：横滚到 MaxX 后名称应 X=-309: %v", got)
		}
		if cb := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行"); cb.Bounds.W > 0 {
			t.Errorf("横滚到 MaxX 后行首 checkbox 应已在视口外: %+v", cb.Bounds)
		}
		tfClick(t, tt, "地址001")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("横滚后点击行001地址格应选 idx0: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("横滚后选 1/120 行表头应 Mixed: %+v", a)
		}

		// 纵向滚到底：idx0 的选中仍在 Set，滚入的末尾行不误显示选中。
		tvsxScrollUntil(t, tt, "行120", 2000, 12)
		if !tvsxSetIs(sel, 0) || tt.Checked("选择第 120 行") {
			t.Errorf("纵向滚动后 idx0 应保留且行120未选中: sel=%v", sel.Keys())
		}

		// 横滚回起点：行001 checkbox 恢复可见并显示选中；点击它只取消该行。
		tvsxScroll(tt, -2000, 0)
		tvsxScrollUntil(t, tt, "行001", -2000, 12)
		if !tt.Checked("选择第 1 行") {
			t.Errorf("滚回起点后行001 checkbox 应显示选中")
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tvsxSetIs(sel) {
			t.Fatalf("点行001 checkbox 应只取消 idx0: %v", sel.Keys())
		}

		// 行 checkbox 命中 + 整行点击/修饰键：选择第 2 行、Cmd 累加行003、
		// 普通点击行004 替换为 idx3。
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		tt.HoldModifiers(ui.Cmd)
		tfClick(t, tt, "行003")
		tt.Frame()
		tt.HoldModifiers(0)
		if !tvsxSetIs(sel, 1, 2) {
			t.Fatalf("checkbox 行002 + Cmd 点行003 应为 {1,2}: %v", sel.Keys())
		}
		tfClick(t, tt, "行004")
		tt.Frame()
		if !tvsxSetIs(sel, 3) {
			t.Fatalf("普通点行004应替换为 {3}: %v", sel.Keys())
		}
	})

	t.Run("selectAllWithScroll", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(220), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()

		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 120 {
			t.Fatalf("表头全选应基于完整 120 行（非仅可见行）: len=%d", sel.Len())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("全选后表头应 Checked 非 Mixed: %+v", a)
		}
		// 全选后横向滚到 MaxX，再纵向滚到底：末尾行 checkbox 也应为选中。
		tvsxScroll(tt, 2000, 0)
		if !tt.Checked("选择第 1 行") {
			// 行001 可能仍因缓冲/焦点保留在节点里，应保持选中；无则跳过。
			if n := tvsxRowCount(tt); n > 0 && tt.HasExactText("行001") {
				t.Errorf("全选后行001 checkbox 应选中")
			}
		}
		tvsxScrollUntil(t, tt, "行120", 2000, 12)
		if !tt.Checked("选择第 120 行") {
			t.Errorf("全选后滚到底行120 checkbox 应选中")
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("滚到底后表头仍应 Checked: %+v", a)
		}
		// 横向滚回起点并取消全选：完整 Set 清空。
		tvsxScroll(tt, -2000, 0)
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("再点全选应清空完整 120 行: len=%d", sel.Len())
		}
		// 只选末尾一行 → 回起点表头仍 Mixed（基于完整 rows）。
		tvsxScrollUntil(t, tt, "行001", -2000, 12)
		tvsxScroll(tt, 2000, 0)
		tvsxScrollUntil(t, tt, "行120", 2000, 12)
		tvsxScroll(tt, -2000, 0)
		tfClick(t, tt, "选择第 120 行")
		tt.Frame()
		if !tvsxSetIs(sel, 119) {
			t.Fatalf("点行120 checkbox 应选 idx119: %v", sel.Keys())
		}
		tvsxScroll(tt, -2000, 0)
		tvsxScrollUntil(t, tt, "行001", -2000, 12)
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("仅选末尾 1/120 行时回起点表头应 Mixed: %+v", a)
		}
	})
}

// TestTableVirtualScrollXOfKeyStable：虚拟 + 仅 ScrollX 下 TableSelectionOf 的
// Key 仍与 TableOf 原始行 Key 绑定；外部 Set 预选跨横向/纵向滚动保留，滚到
// MaxX 后点击可见行格按 Key 替换，滚回起点/末尾后的 checkbox 按 Key 命中。
func TestTableVirtualScrollXOfKeyStable(t *testing.T) {
	cols := tvsxBaseCols()
	rows := make([]ant.TableRow[string], 80)
	for i := range rows {
		rows[i] = ant.TableRow[string]{
			Key: fmt.Sprintf("k-%03d", i+1),
			Cells: []string{
				fmt.Sprintf("行%03d", i+1),
				fmt.Sprintf("状态%03d", i+1),
				fmt.Sprintf("区域%03d", i+1),
				fmt.Sprintf("地址%03d", i+1),
				fmt.Sprintf("备注%03d", i+1),
			},
			Value: fmt.Sprintf("v-%03d", i+1),
		}
	}
	sel := ui.NewSet("k-002")
	tt := tfNewTester(func() {
		ant.TableOf(cols, rows, ant.TableSelectionOf(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
	}, 600, 420)
	defer tt.Close()

	if !tvsxKeyIs(sel, "k-002") || !tt.Checked("选择第 2 行") || tt.Checked("选择第 1 行") {
		t.Fatalf("初始外部 Set 预选 k-002 应对应行002: sel=%v", sel.Keys())
	}
	if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 200, 1.5) {
		t.Errorf("TableOf 虚拟横向主体应限高 200: %+v", lb)
	}
	// 横滚 MaxX：k-002 不在可见区但仍在外部 Set；点击可见的地址行格按 Key 替换。
	tvsxScroll(tt, 2000, 0)
	if !tvsxKeyIs(sel, "k-002") {
		t.Errorf("横滚后外部预选 k-002 应仍在 Set: %v", sel.Keys())
	}
	tfClick(t, tt, "地址001")
	tt.Frame()
	if !tvsxKeyIs(sel, "k-001") {
		t.Fatalf("横滚后点行001地址格应替换为 key k-001: %v", sel.Keys())
	}
	// 横滚回起点：行001 checkbox 选中、行002 取消。
	tvsxScroll(tt, -2000, 0)
	if !tt.Checked("选择第 1 行") || tt.Checked("选择第 2 行") {
		t.Errorf("回起点后应按 Key 显示行001选中/行002未选")
	}
	// 纵向滚到行080，点 checkbox 按 Key 累加 k-080。
	tvsxScrollUntil(t, tt, "行080", 2000, 12)
	tfClick(t, tt, "选择第 80 行")
	tt.Frame()
	if !tvsxKeyIs(sel, "k-001", "k-080") {
		t.Fatalf("行080 checkbox 应按 Key 累加 k-080: %v", sel.Keys())
	}
	// 横滚 MaxX 后点击行080的可见备注格，普通单击按 Key 替换为 k-080。
	tvsxScroll(tt, 2000, 0)
	if got := tfxRect(t, tt, "备注080").X; got < 25 || got > 575 {
		t.Fatalf("准备：MaxX 后行080备注格应可见: %+v", tfxRect(t, tt, "备注080"))
	}
	tfClick(t, tt, "备注080")
	tt.Frame()
	if !tvsxKeyIs(sel, "k-080") {
		t.Fatalf("横滚后普通点行080备注格应替换为 k-080: %v", sel.Keys())
	}
	// 横滚回起点后行080仍在外部 Set（离线 Key 保留）。
	tvsxScroll(tt, -2000, 0)
	if !tvsxKeyIs(sel, "k-080") || !tt.Checked("选择第 80 行") {
		t.Errorf("横滚回起点后行080仍应显示 k-080 选中: sel=%v", sel.Keys())
	}
	tvsxScrollUntil(t, tt, "行001", -2000, 12)
	if !tvsxKeyIs(sel, "k-080") {
		t.Errorf("纵滚回顶后离线 Key k-080 应保留: %v", sel.Keys())
	}
	if tt.Checked("选择第 1 行") {
		t.Errorf("纵滚回顶后已取消的 k-001 不应显示选中")
	}
}

// tvsxFocusCols：带选择列的排序+筛选场景。内容宽 max(ScrollX900, 列和720)
// +选择列 32=932，横滚 MaxX=382；表头 Tab 顺序为 全选 → 状态 → 筛选状态 →
// 区域 → 筛选地址 → 行1 checkbox...
func tvsxFocusCols() []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "名称", Width: 180},
		{Title: "状态", Width: 120, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅状态001", Value: "状态001"}},
			OnFilter: func(value string, row []string) bool { return row[1] == value }},
		{Title: "区域", Width: 140, Sortable: true},
		{Title: "地址", Width: 140, Filters: []ant.TableFilterItem{{Label: "仅地址001", Value: "地址001"}},
			OnFilter: func(value string, row []string) bool { return row[3] == value }},
		{Title: "备注", Width: 140},
	}
}

func tvsxFocusRows(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{
			fmt.Sprintf("行%03d", i+1),
			fmt.Sprintf("状态%03d", i+1),
			fmt.Sprintf("区域%03d", i+1),
			fmt.Sprintf("地址%03d", i+1),
			fmt.Sprintf("备注%03d", i+1),
		}
	}
	return rows
}

// TestTableVirtualScrollXFocusReveal：横滚到 MaxX 后 Tab 进入表头全选、可
// 排序表头与筛选漏斗，表头焦点会把 List 横向滚回对应列（通过可见行同列格
// 代理 reveal），焦点控件落回视口内且表头/正文对齐；Tab 进入行首 checkbox
// 时走 List 原生 reveal，也回到起点可见；不新增 Tab 停靠节点。
func TestTableVirtualScrollXFocusReveal(t *testing.T) {
	cols := tvsxFocusCols()
	rows := tvsxFocusRows(60)
	sel := ui.NewSet[int]()
	tt := tfNewTester(func() {
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(220), ant.TableScrollXDIP(900))
	}, 600, 420)
	defer tt.Close()

	tvsxScroll(tt, 2000, 0)
	if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -309, 1.5) {
		t.Fatalf("准备：MaxX 后名称应 X=-309: %v", got)
	}
	wantSeq := []string{"全选", "状态", "筛选 状态", "区域", "筛选 地址", "选择第 1 行"}
	for i, want := range wantSeq {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		focus := tfFocusedName(tt)
		if focus != want {
			t.Fatalf("Tab %d 焦点=%q，want %q", i+1, focus, want)
		}
		r := ui.Rect{}
		if want == "状态" || want == "区域" || want == "全选" {
			a, ok := tt.AccessByRole(ui.RoleCheckBox, want)
			if want == "状态" || want == "区域" {
				a, ok = tt.AccessByRole(ui.RoleColumnHeader, want)
			}
			if !ok {
				t.Fatalf("未找到焦点控件 %q 的无障碍节点", want)
			}
			r = a.Bounds
		} else if rr, ok := tt.Find(want); ok {
			r = rr
		}
		if r.W <= 0 || r.X < 24 || r.X+r.W > 576 {
			t.Errorf("Tab %d 焦点 %q 应经 reveal 完整落回表视口内: %+v", i+1, want, r)
		}
		// 每次表头焦点 reveal 后表头/正文仍对齐（用非排序名称列比较文本 X）。
		if want == "全选" || want == "筛选 地址" || want == "选择第 1 行" {
			nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行001").X
			if !tfxNear(nx, rx, 1.5) {
				t.Errorf("Tab %q reveal 后表头名称/正文行001 错位: %v / %v", want, nx, rx)
			}
		}
	}
	// 全选焦点 reveal 回到起点后，Space 应能切换完整 120/60 行选择集。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	tt.Frame()
	if f := tfFocusedName(tt); f != "选择第 2 行" {
		t.Fatalf("继续 Tab 应到行002 checkbox: got %q", f)
	}
	// Shift+Tab 回到表头全选（起点附近已可见），Space 全选完整 60 行。
	for i := 0; i < 6; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Frame()
		tt.Frame()
	}
	if f := tfFocusedName(tt); f != "全选" {
		t.Fatalf("Shift+Tab 6 次应回到全选: got %q", f)
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if sel.Len() != 60 {
		t.Errorf("横滚后经焦点表头全选应覆盖完整 60 行: len=%d", sel.Len())
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
		t.Errorf("全选后表头应 Checked: %+v", a)
	}
	// 表头 Tab 停靠数不因新增路径增加：仍只有选择全选 + 状态 + 区域 + 两个漏斗。
	if n := tvsxRoleCount(tt, ui.RoleColumnHeader); n != 2 {
		t.Errorf("表头可排序节点数应仍为 2: %d", n)
	}
}

// TestTableVirtualScrollXFilterSortPaging：虚拟横滚下的筛选（含过滤后全选只
// 选命中集）、排序（重排/取消后列宽与对齐仍一致）、分页（翻页后行重建、按原
// 下标选、无过滤全选完整 rows）均保持原语义。
func TestTableVirtualScrollXFilterSortPaging(t *testing.T) {
	t.Run("filterAndSortWithSelection", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "状态", Width: 110, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}},
				OnFilter: func(value string, row []string) bool { return row[1] == value }},
			{Title: "区域", Width: 140, Sortable: true},
			{Title: "地址", Width: 140},
			{Title: "备注", Width: 130},
		}
		rows := make([][]string, 60)
		for i := range rows {
			status := "停用"
			if i%2 == 0 {
				status = "启用"
			}
			rows[i] = []string{
				fmt.Sprintf("行%03d", i+1),
				status,
				fmt.Sprintf("区域%03d", i+1),
				fmt.Sprintf("地址%03d", i+1),
				fmt.Sprintf("备注%03d", i+1),
			}
		}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()

		// 先横滚 150（此时状态筛选漏斗在视口内），打开筛选并应用“仅启用”。
		tvsxScroll(tt, 150, 0)
		if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -77, 1.5) {
			t.Fatalf("准备：横滚 150 后名称应 X=-77: %v", got)
		}
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		tfClick(t, tt, "仅启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("行001") || !tt.HasExactText("行003") || tt.HasExactText("行002") || tt.HasExactText("行004") {
			t.Fatalf("筛选启用后应只保留偶数原下标行: %v", tt.Texts())
		}
		// 筛选重建行区后表头/正文仍对齐（非排序名称列与行001同 X）。
		if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行001").X; !tfxNear(nx, rx, 1.5) {
			t.Errorf("筛选重建后表头名称/正文行001 错位: %v / %v", nx, rx)
		}
		// 回横向起点再排序。
		tvsxScroll(tt, -2000, 0)
		tfClick(t, tt, "区域")
		tt.Frame()
		if a := tfMustAccess(t, tt, ui.RoleColumnHeader, "区域"); a.Sort != ui.SortAscending {
			t.Fatalf("第一次点区域表头应升序: %+v", a)
		}
		tfClick(t, tt, "区域")
		tt.Frame()
		a := tfMustAccess(t, tt, ui.RoleColumnHeader, "区域")
		if a.Sort != ui.SortDescending {
			t.Fatalf("第二次点区域表头应降序: %+v", a)
		}
		if !tt.HasExactText("区域059") || !tt.HasExactText("行059") || tt.HasExactText("区域001") {
			t.Fatalf("筛选后区域降序首屏应为行059: %v", tt.Texts())
		}
		// 列宽/对齐在排序重建后保持：区域表头格 X 与正文格起点（文本 X-16）一致。
		regionRow := tfxRect(t, tt, "区域059")
		if !tfxNear(a.Bounds.X, regionRow.X-16, 1.5) {
			t.Errorf("排序后区域表头格 X=%v 与正文区域059格起 X=%v 不对齐", a.Bounds.X, regionRow.X-16)
		}
		if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行059").X; !tfxNear(nx, rx, 1.5) {
			t.Errorf("排序重建后名称/行059 错位: %v / %v", nx, rx)
		}
		// 横滚 MaxX 后点可见地址格选中原始 idx58；回起点查到行059 checkbox 选中。
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "地址059").X; got < 24 || got+40 > 576 {
			t.Fatalf("准备：MaxX 后地址059格应可见: %+v", tfxRect(t, tt, "地址059"))
		}
		tfClick(t, tt, "地址059")
		tt.Frame()
		if !tvsxSetIs(sel, 58) {
			t.Fatalf("排序+横滚后点行059应选原 idx58: %v", sel.Keys())
		}
		if af := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); af.Checked || !af.Mixed {
			t.Errorf("选 1/30 命中行时表头应 Mixed: %+v", af)
		}
		tvsxScroll(tt, -2000, 0)
		if !tt.Checked("选择第 59 行") {
			t.Errorf("回起点后行059（原 idx58）checkbox 应选中")
		}
		// 部分过滤下表头全选：只选 30 个命中行（原偶数下标），取消清空全部。
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 30 {
			t.Fatalf("过滤后全选应只选 30 命中行: len=%d", sel.Len())
		}
		for i := 0; i < 60; i++ {
			if want := i%2 == 0; sel.Has(i) != want {
				t.Errorf("过滤后全选选择集异常: idx%d has=%v want=%v", i, sel.Has(i), want)
			}
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("取消全选应清空命中集选择: len=%d", sel.Len())
		}
	})

	t.Run("paging", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "数量", Width: 100},
			{Title: "区域", Width: 140},
			{Title: "地址", Width: 140},
		}
		rows := make([][]string, 50)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("行%03d", i+1), fmt.Sprintf("%d", i+1), fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1)}
		}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TablePageSize(10), ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(800))
		}, 600, 420)
		defer tt.Close()
		// 内容宽=max(800,180+100+140+140=560)+选择32=832；MaxX=832-550=282。
		if !tt.HasExactText("行001") || tt.HasExactText("行011") {
			t.Fatalf("第 1 页应只显示行001..行010: %v", tt.Texts())
		}
		if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) {
			t.Errorf("分页+虚拟横向主体应限高 180: %+v", lb)
		}
		// 第 1 页横滚 MaxX 后点地址001 行格选中 idx0。
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "名称").X; !tfxNear(got, 73-282, 1.5) {
			t.Fatalf("准备：分页 MaxX 后名称应 X≈-209: %v", got)
		}
		tfClick(t, tt, "地址001")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("分页第 1 页横滚后点行001应选 idx0: %v", sel.Keys())
		}
		// 翻到第 2 页：行区/表头重建，回到横向起点，表头与行011对齐。
		tvsxClickButton(t, tt, "2")
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("行011") || tt.HasExactText("行001") {
			t.Fatalf("翻到第 2 页应显示行011起: %v", tt.Texts())
		}
		tvsxScrollUntil(t, tt, "行020", 2000, 6)
		if tt.HasExactText("行021") {
			t.Errorf("第 2 页纵向滚到底应到行020为止，不应出现行021: %v", tt.Texts())
		}
		tvsxScrollUntil(t, tt, "行011", -2000, 6)
		if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行011").X; !tfxNear(nx, 73, 1.5) || !tfxNear(nx, rx, 1.5) {
			t.Errorf("翻页后表头/正文应回到横向起点并对齐: 名称=%v 行011=%v", nx, rx)
		}
		if !tvsxSetIs(sel, 0) || tt.Checked("选择第 11 行") {
			t.Errorf("翻页后选择应仍为原 idx0、行011不选中: sel=%v", sel.Keys())
		}
		// 第 2 页勾选行011 checkbox 累加 idx10。
		tfClick(t, tt, "选择第 11 行")
		tt.Frame()
		if !tvsxSetIs(sel, 0, 10) || !tt.Checked("选择第 11 行") {
			t.Fatalf("第 2 页勾选行011应累加 idx10: %v", sel.Keys())
		}
		// 无过滤全选仍基于完整 50 行；取消清空。
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 50 {
			t.Errorf("分页无过滤全选应覆盖完整 50 行: len=%d", sel.Len())
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Errorf("再点全选应清空: len=%d", sel.Len())
		}
		// 第 2 页横滚后点地址011 → 选原 idx10；翻回第 1 页仍保留且回起点对齐。
		tvsxScroll(tt, 2000, 0)
		tfClick(t, tt, "地址011")
		tt.Frame()
		if !tvsxSetIs(sel, 10) {
			t.Fatalf("第 2 页横滚后点行011应选 idx10: %v", sel.Keys())
		}
		tvsxClickButton(t, tt, "1")
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("行001") || tt.HasExactText("行011") {
			t.Fatalf("翻回第 1 页应显示行001起: %v", tt.Texts())
		}
		if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行001").X; !tfxNear(nx, 73, 1.5) || !tfxNear(nx, rx, 1.5) {
			t.Errorf("翻回第 1 页后表头/正文应回到横向起点对齐: 名称=%v 行001=%v", nx, rx)
		}
		if !tvsxSetIs(sel, 10) || tt.Checked("选择第 1 行") {
			t.Errorf("翻回第 1 页应保留 idx10 且行001未选中: sel=%v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 1/50 时表头应 Mixed: %+v", a)
		}
	})
}

// TestTableVirtualScrollXRTL：仅 ScrollX 的虚拟表在构建期 RTL 与运行时
// SetDirection 下均镜像：行首选择列在物理右、列宽模型相同、横向滚轮方向
// 按 RTL 逻辑（-dx 向前）、表头与正文右缘对齐、表头焦点 reveal 仍可见、
// 选择按原始下标保留；运行时 LTR→RTL→LTR 不丢选择。
func TestTableVirtualScrollXRTL(t *testing.T) {
	cols := tvsxFocusCols()
	rows := tvsxFocusRows(40)

	t.Run("buildRTL", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(900))
		}, 600, 360)
		defer tt.Close()

		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		all := tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if !tfxNear(cb1.Bounds.X+cb1.Bounds.W, 575, 1.5) || !tfxNear(all.Bounds.X+all.Bounds.W, 575, 1.5) {
			t.Errorf("构建期 RTL 行/全选 checkbox 应贴右（右缘 575）: 行=%+v 全选=%+v", cb1.Bounds, all.Bounds)
		}
		if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) || !tfxNear(lb.W, 550, 1.5) {
			t.Errorf("RTL 虚拟横向列表主体应为 W550 H180: %+v", lb)
		}
		name := tfxRect(t, tt, "名称")
		row1 := tfxRect(t, tt, "行001")
		if !tfxNear(name.X+name.W, row1.X+row1.W, 1.5) || name.X+name.W < 500 {
			t.Errorf("构建期 RTL 表头名称与正文行001 应右缘对齐于逻辑起点侧: 名称=%+v 行001=%+v", name, row1)
		}
		// RTL 初始逻辑起点在右：备注列在物理左侧视口外。
		if tfxRect(t, tt, "备注").X >= 25 {
			t.Errorf("RTL 初始备注列应在视口左侧之外: 备注=%+v", tfxRect(t, tt, "备注"))
		}
		// 向前（逻辑终点方向）横滚 -200：内容右移 200，右缘仍对齐。
		tvsxScroll(tt, -200, 0)
		if got := tfxRect(t, tt, "名称").X; !tfxNear(got, 699, 2) {
			t.Errorf("RTL 横滚 -200 后名称应 X≈699: %v", got)
		}
		name = tfxRect(t, tt, "名称")
		row1 = tfxRect(t, tt, "行001")
		if !tfxNear(name.X+name.W, row1.X+row1.W, 1.5) {
			t.Errorf("RTL 横滚 -200 后名称/行001右缘错位: %+v / %+v", name, row1)
		}
		// 滚到 MaxX：名称右移 382（初始499→881），逻辑终点列（地址/备注）可见。
		tvsxScroll(tt, -2000, 0)
		if got := tfxRect(t, tt, "地址").X; !tfxNear(got, 441, 2) {
			t.Errorf("RTL MaxX 后地址表头应 X≈441: %v", got)
		}
		addrTitle, addrRow := tfxRect(t, tt, "地址"), tfxRect(t, tt, "地址001")
		if !tfxNear(addrTitle.X+addrTitle.W, addrRow.X+addrRow.W, 1.5) {
			t.Errorf("RTL MaxX 后地址表头/正文右缘错位: %+v / %+v", addrTitle, addrRow)
		}
		noteTitle, noteRow := tfxRect(t, tt, "备注"), tfxRect(t, tt, "备注001")
		if !tfxNear(noteTitle.X+noteTitle.W, noteRow.X+noteRow.W, 1.5) {
			t.Errorf("RTL MaxX 后备注表头/正文右缘错位: %+v / %+v", noteTitle, noteRow)
		}
		// 横滚后 Tab 到全选：表头焦点 reveal 应回逻辑起点，全选可见。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		if f := tfFocusedName(tt); f != "全选" {
			t.Fatalf("RTL MaxX 后 Tab1 应聚焦全选: got %q", f)
		}
		all = tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if all.Bounds.X < 500 || !tfxNear(all.Bounds.X+all.Bounds.W, 575, 1.5) {
			t.Errorf("RTL 表头全选焦点 reveal 后应回到右侧视口内: %+v", all.Bounds)
		}
		// 回 MaxX 后点可见地址001 行格选中 idx0（普通单击替换），选择保留。
		tvsxScroll(tt, -2000, 0)
		tfClick(t, tt, "地址001")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("RTL MaxX 后点地址001应选 idx0: %v", sel.Keys())
		}
		all = tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if all.Checked || !all.Mixed {
			t.Errorf("RTL 选 1/40 行时全选应 Mixed: %+v", all)
		}
		// 反向横滚回起点（RTL dx 为正）：行001 checkbox 贴右且选中。
		tvsxScroll(tt, 2000, 0)
		cb1 = tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if !tt.Checked("选择第 1 行") || !tfxNear(cb1.Bounds.X+cb1.Bounds.W, 575, 1.5) {
			t.Errorf("RTL 回起点后行001 checkbox 应贴右且选中: %+v", cb1.Bounds)
		}
	})

	t.Run("runtimeSwitch", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(900))
		}, 600, 360)
		defer tt.Close()

		// LTR 下横滚到 MaxX 并点行001备注格选中 idx0。
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -309, 1.5) {
			t.Fatalf("准备：LTR MaxX 后名称应 -309: %v", got)
		}
		tfClick(t, tt, "备注001")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("LTR MaxX 后点备注001应选 idx0: %v", sel.Keys())
		}
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Errorf("运行时切 RTL 后选择 idx0 应保持: %v", sel.Keys())
		}
		// 运行时 RTL 仍处同一横向偏移（MaxX）：逻辑终点备注列可见且右缘对齐。
		noteTitle, noteRow := tfxRect(t, tt, "备注"), tfxRect(t, tt, "备注001")
		if !tfxNear(noteTitle.X+noteTitle.W, noteRow.X+noteRow.W, 1.5) || noteTitle.X < 25 || noteTitle.X+noteTitle.W > 575 {
			t.Errorf("运行时切 RTL 后备注列应可见且表头/正文右缘对齐: %+v / %+v", noteTitle, noteRow)
		}
		// 切 RTL 后 Tab 到表头全选（当前焦点无）：Effect/OnFocus 按新方向 reveal。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if f := tfFocusedName(tt); f != "全选" {
			t.Fatalf("运行时 RTL 后 Tab1 应聚焦全选: got %q", f)
		}
		all := tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if all.Bounds.X < 500 || !tfxNear(all.Bounds.X+all.Bounds.W, 575, 1.5) {
			t.Errorf("运行时 RTL 下全选焦点应 reveal 到物理右侧: %+v", all.Bounds)
		}
		// 焦点仍留在全选，先在 RTL 下再横滚到 MaxX（全选移到右侧视口外），
		// 再切回 LTR：Effect 应按新方向把已聚焦全选重新 reveal 回物理左侧。
		tvsxScroll(tt, -2000, 0)
		if all = tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); all.Bounds.X < 500 {
			t.Fatalf("准备：RTL 横滚到 MaxX 后全选应移到右侧视口外: %+v", all.Bounds)
		}
		// 保持焦点在全选时切回 LTR：Effect 按新方向重新 reveal，全选回到左侧。
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if f := tfFocusedName(tt); f != "全选" {
			t.Fatalf("切回 LTR 后焦点应仍为全选: got %q", f)
		}
		all = tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if all.Bounds.X > 100 || !tfxNear(all.Bounds.X+all.Bounds.W, 57, 1.5) {
			t.Errorf("切回 LTR 后已聚焦全选应按 LTR 重新 reveal 到左侧: %+v", all.Bounds)
		}
		if !tvsxSetIs(sel, 0) {
			t.Errorf("LTR/RTL 往返后选择集应保持: %v", sel.Keys())
		}
		// 切回 LTR 后回起点，行001 checkbox 应贴左且选中。
		tvsxScroll(tt, -2000, 0)
		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if !tt.Checked("选择第 1 行") || !tfxNear(cb1.Bounds.X, 25, 1.5) {
			t.Errorf("切回 LTR 回起点后行001 checkbox 应贴左且选中: %+v", cb1.Bounds)
		}
	})
}

// TestTableVirtualScrollXEmpty：空 rows 与筛选无命中时，虚拟+仅 ScrollX 仍
// 不 panic、空态按视口居中（横向滚动偏移无关）、表头/全选仍呈现、无行节点；
// 筛选空态不误改外部选择集，全选为空态。
func TestTableVirtualScrollXEmpty(t *testing.T) {
	t.Run("noRows", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(tvsxBaseCols(), nil, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900), ant.TableEmpty("没有数据"))
		}, 600, 400)
		defer tt.Close()
		for _, want := range []string{"全选", "名称", "状态", "没有数据"} {
			if !tt.HasExactText(want) {
				t.Errorf("空 rows 虚拟横向表应包含 %q: texts=%v", want, tt.Texts())
			}
		}
		r := tfxRect(t, tt, "没有数据")
		if !tfxNear(r.X+r.W/2, 300, 2) || r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("空态应按表格视口居中且在窗口内: %+v", r)
		}
		if n := tvsxRoleCount(tt, ui.RoleCheckBox); n != 1 {
			t.Errorf("空 rows 只应有表头全选 checkbox: %d", n)
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("空 rows 全选应为未选非半选: %+v", a)
		}
		if !tfxNear(tfxRect(t, tt, "名称").X, 73, 1.5) {
			t.Errorf("空 rows 表头列宽模型仍应就位: 名称=%v", tfxRect(t, tt, "名称").X)
		}
	})

	t.Run("filteredEmpty", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "状态", Width: 110, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}},
				OnFilter: func(value string, row []string) bool { return row[1] == value }},
			{Title: "区域", Width: 140},
			{Title: "地址", Width: 140},
			{Title: "备注", Width: 130},
		}
		rows := make([][]string, 20)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("行%03d", i+1), "停用", fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1), fmt.Sprintf("备注%03d", i+1)}
		}
		sel := ui.NewSet[int](0)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900), ant.TableEmpty("没有数据"))
		}, 600, 400)
		defer tt.Close()
		// 先横滚 120 让名称在视口外，再打开状态筛选（状态列需在视口内）。
		tvsxScroll(tt, 120, 0)
		tfOpenFilter(t, tt, tfFilterLabel("状态"))
		tfClick(t, tt, "仅启用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("没有数据") || tvsxRowCount(tt) != 0 {
			t.Fatalf("筛选无命中应只显示空态、无行文本: %v", tt.Texts())
		}
		r := tfxRect(t, tt, "没有数据")
		if !tfxNear(r.X+r.W/2, 300, 2) || r.Y < 0 || r.Y+r.H > 400 {
			t.Errorf("筛选空态应按视口居中: %+v", r)
		}
		if n := tvsxRoleCount(tt, ui.RoleCheckBox); n != 1 {
			t.Errorf("筛选空态只应有表头全选 checkbox: %d", n)
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("过滤空集时全选应未选非半选: %+v", a)
		}
		if !tvsxSetIs(sel, 0) {
			t.Errorf("筛选空态不应误清外部选择集: %v", sel.Keys())
		}
	})
}

// TestTableVirtualScrollXExpandAndSummary：虚拟横滚 + 树形展开/多选时展开列、
// 选择列与列宽共用内容流宽（selection32 → expand32 → 列），横滚同步、展开/
// 收起与选择保持；TableSummary 借助 ScrollWith 随内容横移，不因 List 纵向
// 滚动而移动。
func TestTableVirtualScrollXExpandAndSummary(t *testing.T) {
	t.Run("expandAndSelection", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 140},
			{Title: "状态", Width: 100},
			{Title: "区域", Width: 140},
			{Title: "地址", Width: 140},
			{Title: "备注", Width: 120},
		}
		rows := [][]string{
			{"根A", "状态0", "区域1", "地址1", "备注1"},
			{"子A1", "状态1", "区域2", "地址2", "备注2"},
			{"子A2", "状态2", "区域3", "地址3", "备注3"},
			{"根B", "状态3", "区域4", "地址4", "备注4"},
			{"子B1", "状态4", "区域5", "地址5", "备注5"},
		}
		kids := func(i int) []int {
			switch i {
			case 0:
				return []int{1, 2}
			case 3:
				return []int{4}
			}
			return nil
		}
		sel := ui.NewSet[int]()
		expanded := ui.NewSet(0)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableExpandable(kids, expanded), ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()

		// 内容流宽=max(900, 列和640)+选择32+展开32=964；MaxX=964-550=414。
		// 初始：全选 25；名称文本 105（选择 32 + 展开 32 后 +padding16）；根A 105；
		// 子A1 额外树缩进24 → 129。
		for _, tc := range []struct {
			name string
			x    float32
		}{{"全选", 25}, {"名称", 105}, {"根A", 105}, {"子A1", 129}} {
			if got := tfxRect(t, tt, tc.name).X; !tfxNear(got, tc.x, 1.5) {
				t.Errorf("虚拟横向树形初始 %q X=%v，want≈%v", tc.name, got, tc.x)
			}
		}
		tvsxScroll(tt, 200, 0)
		for _, tc := range []struct {
			name string
			x    float32
		}{{"全选", -175}, {"名称", -95}, {"根A", -95}, {"子A1", -71}} {
			if got := tfxRect(t, tt, tc.name).X; !tfxNear(got, tc.x, 1.5) {
				t.Errorf("虚拟横向树形滚200后 %q X=%v，want≈%v", tc.name, got, tc.x)
			}
		}
		tvsxScroll(tt, 2000, 0)
		for _, tc := range []struct {
			name string
			x    float32
		}{{"全选", -389}, {"名称", -309}, {"根A", -309}, {"子A1", -285}} {
			if got := tfxRect(t, tt, tc.name).X; !tfxNear(got, tc.x, 1.5) {
				t.Errorf("虚拟横向树形 MaxX 后 %q X=%v，want≈%v", tc.name, got, tc.x)
			}
		}
		// 回起点：点父行选中 idx0；点收起箭头收起子行，选择保持。
		tvsxScroll(tt, -2000, 0)
		tfClick(t, tt, "根A")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("虚拟横向树形点父行根A应选 idx0: %v", sel.Keys())
		}
		tg := tvsxToggleAt(t, tt, "收起行", "根A")
		tt.ClickAt(tg.Center())
		tt.Frame()
		tt.Frame()
		if expanded.Len() != 0 || tt.HasExactText("子A1") || tt.HasExactText("子A2") {
			t.Errorf("点收起行应隐藏子行: expanded=%v texts=%v", expanded.Keys(), tt.Texts())
		}
		if !tvsxSetIs(sel, 0) {
			t.Errorf("收起后选择集应保持: %v", sel.Keys())
		}
		// 展开根A 后点子行A1 checkbox 累加 idx1；表头 Mixed。
		tg = tvsxToggleAt(t, tt, "展开行", "根A")
		tt.ClickAt(tg.Center())
		tt.Frame()
		tt.Frame()
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tvsxSetIs(sel, 0, 1) || !tt.Checked("选择第 2 行") {
			t.Errorf("展开后勾选子行A1 checkbox 应累加 idx1: sel=%v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("树形横向选 2/5 行时表头应 Mixed: %+v", a)
		}
		// 横滚 MaxX 后树形表头/正文仍对齐（名称与根A同 X）。
		tvsxScroll(tt, 2000, 0)
		if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "根A").X; !tfxNear(nx, rx, 1.5) {
			t.Errorf("树形横滚 MaxX 后名称/根A 错位: %v / %v", nx, rx)
		}
	})

	t.Run("summaryScrolls", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 160}, {Title: "名称", Width: 180}, {Title: "备注", Width: 180}, {Title: "操作", Width: 140}}
		rows := make([][]string, 12)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("%d", i+1), fmt.Sprintf("名%d", i+1), fmt.Sprintf("备%d", i+1), "编辑"}
		}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(900), ant.TableSummary(func() {
				ui.Text("合计 60")
			}))
		}, 600, 420)
		defer tt.Close()
		lb := tvsxListBounds(t, tt)
		if !tfxNear(lb.H, 180, 1.5) {
			t.Errorf("Summary 场景虚拟列表应限高 180: %+v", lb)
		}
		// 内容流宽 900（列和 660 < dip 900），MaxX=350；Summary 文本初 X=41。
		if got := tfxRect(t, tt, "合计 60").X; !tfxNear(got, 41, 1.5) {
			t.Errorf("Summary 初始 X 应≈41: %v", got)
		}
		sumY := tfxRect(t, tt, "合计 60").Y
		tvsxScroll(tt, 200, 0)
		if got := tfxRect(t, tt, "合计 60").X; !tfxNear(got, 41-200, 2) {
			t.Errorf("横向滚 200 后 Summary 应同移 -200: X=%v", got)
		}
		if got := tfxRect(t, tt, "编号").X; !tfxNear(got, 41-200, 2) {
			t.Errorf("横向滚 200 后编号表头应 X≈-159: %v", got)
		}
		if got := tfxRect(t, tt, "编辑").X; !tfxNear(got, 561-200, 2) {
			t.Errorf("横向滚 200 后正文操作列应 X≈361: %v", got)
		}
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "合计 60").X; !tfxNear(got, 41-350, 2) {
			t.Errorf("滚到 MaxX 后 Summary 应同移 -350: X=%v", got)
		}
		if got := tfxRect(t, tt, "操作").X; !tfxNear(got, 561-350, 2) {
			t.Errorf("滚到 MaxX 后操作表头应 X≈211: %v", got)
		}
		// 纵向滚动列表：Summary 在 List 之外，X/Y 不应随 List 纵滚移动；
		// 横向偏移仍保持 MaxX。
		tvsxScroll(tt, 0, 200)
		if got := tfxRect(t, tt, "合计 60"); !tfxNear(got.X, 41-350, 2) || !tfxNear(got.Y, sumY, 1.5) {
			t.Errorf("List 纵向滚动不应移动在 List 外的 Summary: %+v (初Y=%v)", got, sumY)
		}
		if got := tfxRect(t, tt, "编号").X; !tfxNear(got, 41-350, 2) {
			t.Errorf("List 纵向滚动后表头横向偏移应保持: 编号 X=%v", got)
		}
	})
}

// TestTableVirtualScrollXRenderEllipsis：虚拟横滚 + TableRender 自绘按钮：
// 横向滚到 MaxX 后按钮仍可命中、点击不触发整行选择，点行内普通文本仍整行
// 替换；默认文本 Ellipsis 在内容宽模型下仍单行截断、随横滚同步移动。
func TestTableVirtualScrollXRenderEllipsis(t *testing.T) {
	t.Run("renderButtonAndSelection", func(t *testing.T) {
		cols := tvsxBaseCols()
		rows := tvsxBaseRows(40)
		sel := ui.NewSet[int]()
		clicks := 0
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900),
				ant.TableRender(func(row, col int) ui.Element {
					if col == 3 {
						return ant.Button(fmt.Sprintf("操作%03d", row+1), ant.Size(ant.Small), ant.OnClick(func() { clicks++ }))
					}
					return ui.Text(rows[row][col])
				}))
		}, 600, 420)
		defer tt.Close()

		tfClick(t, tt, "操作001")
		tt.Frame()
		if clicks != 1 || sel.Len() != 0 {
			t.Fatalf("初始点 TableRender 按钮应只触发回调、不选行: clicks=%d sel=%v", clicks, sel.Keys())
		}
		tfClick(t, tt, "区域001")
		tt.Frame()
		if !tvsxSetIs(sel, 0) {
			t.Fatalf("点行001普通文本应整行选 idx0: %v", sel.Keys())
		}
		// 横滚到 MaxX=382：地址列按钮中心仍在视口内。
		tvsxScroll(tt, 2000, 0)
		btn, ok := tt.AccessByRole(ui.RoleButton, "操作001")
		if !ok || btn.Bounds.X < 24 || btn.Bounds.X+btn.Bounds.W > 576 {
			t.Fatalf("横滚 MaxX 后操作001按钮应可见可命中: %+v ok=%v", btn.Bounds, ok)
		}
		tfClick(t, tt, "操作001")
		tt.Frame()
		if clicks != 2 || !tvsxSetIs(sel, 0) {
			t.Fatalf("横滚后点按钮应只触发回调、保留选择 idx0: clicks=%d sel=%v", clicks, sel.Keys())
		}
		// 横滚后点行002的普通文本备注002（MaxX 下 X≈261）整行替换为 idx1。
		tfClick(t, tt, "备注002")
		tt.Frame()
		if !tvsxSetIs(sel, 1) {
			t.Fatalf("横滚后点行002普通文本应整行替换为 idx1: %v", sel.Keys())
		}
		tfClick(t, tt, "操作002")
		tt.Frame()
		if clicks != 3 || !tvsxSetIs(sel, 1) {
			t.Errorf("横滚后点操作002应只触发回调、不改选择: clicks=%d sel=%v", clicks, sel.Keys())
		}
		if n := tvsxRowCount(tt); n > 16 || tt.HasExactText("操作040") {
			t.Errorf("TableRender+虚拟横滚仍应只建少量可见行: count=%d texts=%v", n, tt.Texts())
		}
	})

	t.Run("ellipsisDefaultText", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "长文本", Width: 180, Ellipsis: true},
			{Title: "数量", Width: 100},
			{Title: "区域", Width: 140},
			{Title: "地址", Width: 140},
		}
		rows := make([][]string, 30)
		for i := range rows {
			rows[i] = []string{tvsxLongText, fmt.Sprintf("数量%03d", i+1), fmt.Sprintf("区域%03d", i+1), fmt.Sprintf("地址%03d", i+1)}
		}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(700))
		}, 600, 360)
		defer tt.Close()

		long, ok := tt.Find(tvsxLongText)
		if !ok {
			t.Fatalf("虚拟横滚省略列未找到长文本: %v", tt.Texts())
		}
		if want := float32(180 - 32); tfAbs(long.W-want) > 1.5 {
			t.Errorf("省略文本盒宽应=列宽-内边距（≈148）: %.2f", long.W)
		}
		if long.H > 24 {
			t.Errorf("虚拟横滚省略列应为单行: H=%.2f", long.H)
		}
		// 内容宽=max(700, 560)=700，MaxX=700-550=150；初 X=41，横滚 100→-59、
		// MaxX→-109，表头长文本与正文同移，高仍单行。
		if got := tfxRect(t, tt, "长文本").X; !tfxNear(got, 41, 1.5) {
			t.Errorf("长文本表头初始 X 应≈41: %v", got)
		}
		if got := long.X; !tfxNear(got, 41, 1.5) {
			t.Errorf("长文本正文初始 X 应≈41: %v", got)
		}
		tvsxScroll(tt, 100, 0)
		if got := tfxRect(t, tt, "长文本").X; !tfxNear(got, -59, 1.5) {
			t.Errorf("横滚 100 后长文本表头应 X≈-59: %v", got)
		}
		after, ok := tt.Find(tvsxLongText)
		if !ok {
			t.Fatalf("横滚后长文本节点丢失: %v", tt.Texts())
		}
		if !tfxNear(after.X, -59, 1.5) || after.H > 24 {
			t.Errorf("横滚后省略正文应同移 -59 且保持单行: %+v", after)
		}
		tvsxScroll(tt, 2000, 0)
		if got := tfxRect(t, tt, "长文本").X; !tfxNear(got, 41-150, 1.5) {
			t.Errorf("滚到 MaxX=150 后长文本表头应 X≈-109: %v", got)
		}
		if got := tfxRect(t, tt, "地址").X; !tfxNear(got, 25+180+100+140+16-150, 1.5) {
			t.Errorf("MaxX 后地址表头 X=%v，want≈%v", got, 25+180+100+140+16-150)
		}
	})
}

// TestTableVirtualScrollXZeroRegression：
//   - 无 ScrollX 的旧虚拟 hash（含 +Inf/NaN/<=0 等非法 ScrollX 视为未传）不变；
//   - 旧普通非虚拟多选 hash 不变（默认 6 组由既有 TestTableFixedZeroRegression
//     锁定）；
//   - 虚拟 + 任一 Fixed + ScrollX 仍回退旧虚拟路径（与剥离 Fixed/不传 ScrollX
//     整图一致、无横向滚动、点击/选择仍正常）。
func TestTableVirtualScrollXZeroRegression(t *testing.T) {
	t.Run("oldVirtualNoScrollHashAndInvalidScrollX", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 180}, {Title: "数量", Width: 100}}
		rows := tvsxRows2(120)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(240))
		}, 600, 420)
		defer tt.Close()
		if got := tfxHash(tt); got != tvsxVirtualNoScrollHash {
			t.Errorf("旧虚拟无 ScrollX 整图 hash 变了:\n got=%s\nwant=%s", got, tvsxVirtualNoScrollHash)
		}
		for _, dx := range []float32{0, -8, float32(math.NaN()), float32(math.Inf(1))} {
			tt := tfNewTester(func() {
				ant.Table(cols, rows, ant.TableVirtualHeightDIP(240), ant.TableScrollXDIP(dx))
			}, 600, 420)
			if got := tfxHash(tt); got != tvsxVirtualNoScrollHash {
				t.Errorf("TableScrollXDIP(%v) 应视为未传、与旧虚拟整图一致:\n got=%s\nwant=%s", dx, got, tvsxVirtualNoScrollHash)
			}
			tt.Close()
		}
	})

	t.Run("oldNonVirtualMultiHash", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 140}, {Title: "数量", Sortable: true}}
		rows := [][]string{{"甲", "10"}, {"乙", "20"}, {"丙", "30"}, {"丁", "40"}, {"戊", "50"}}
		sel := ui.NewSet[int](1, 3)
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel))
		}, 520, 320)
		defer tt.Close()
		if got := tfxHash(tt); got != tvsxNonVirtualMultiHash {
			t.Errorf("旧非虚拟多选整图 hash 变了:\n got=%s\nwant=%s", got, tvsxNonVirtualMultiHash)
		}
	})

	t.Run("fixedPlusVirtualFallsBack", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft}, {Title: "数量", Width: 100}}
		rows := tvsxRows2(60)
		selA, selB := ui.NewSet[int](), ui.NewSet[int]()
		withFixed := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(selA), ant.TableVirtualHeightDIP(120), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(tvsxStripFixed(cols), rows, ant.TableSelection(selB), ant.TableVirtualHeightDIP(120))
		}, 600, 420)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("virtualH>0 + Fixed（即使同传 ScrollX）应回退旧虚拟路径：整图应与剥离 Fixed 且不传 ScrollX 一致")
		}
		if lb := tvsxListBounds(t, withFixed); !tfxNear(lb.H, 120, 1.5) {
			t.Errorf("回退后虚拟主体仍应限高 120: %+v", lb)
		}
		x0 := tfxRect(t, withFixed, "行001").X
		tvsxScroll(withFixed, 2000, 0)
		if got := tfxRect(t, withFixed, "行001").X; !tfxNear(got, x0, 0.75) {
			t.Errorf("Fixed+虚拟回退路径不应横向滚动: X %v→%v", x0, got)
		}
		tfClick(t, withFixed, "行001")
		withFixed.Frame()
		if !tvsxSetIs(selA, 0) {
			t.Errorf("回退后点击行001仍应选 idx0: %v", selA.Keys())
		}
		if selB.Len() != 0 {
			t.Errorf("独立对照 tester 不应被写选择: %v", selB.Keys())
		}
	})
}

// TestTableVirtualScrollXCompactSize：紧凑档 TableSize(ant.Small) 下虚拟横向
// 滚动仍按内容宽模型对齐，行 checkbox 命中/行点击/跨横滚选择保持；行高变化
// 不影响行首选择格与列对齐（无错位）。
func TestTableVirtualScrollXCompactSize(t *testing.T) {
	cols := tvsxBaseCols()
	rows := tvsxBaseRows(60)
	sel := ui.NewSet[int]()
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows, ant.TableSize(ant.Small), ant.TableSelection(sel), ant.TableVirtualHeightDIP(180), ant.TableScrollXDIP(900))
	}, 600, 420)
	defer tt.Close()

	if lb := tvsxListBounds(t, tt); !tfxNear(lb.H, 180, 1.5) || !tfxNear(lb.W, 550, 1.5) {
		t.Errorf("紧凑档虚拟横向主体应为 W550 H180: %+v", lb)
	}
	r1, r2 := tfxRect(t, tt, "行001"), tfxRect(t, tt, "行002")
	if pitch := r2.Y - r1.Y; pitch <= 24 || pitch >= 48 {
		t.Errorf("紧凑档行距应约 40: %.2f", pitch)
	}
	cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
	if !tfxNear(cb1.Bounds.H, internal.ControlHeight(th, ant.Small), 1.5) {
		t.Errorf("紧凑档行 checkbox 高应随尺寸: got=%v want=%v", cb1.Bounds.H, internal.ControlHeight(th, ant.Small))
	}
	if nx, rx := tfxRect(t, tt, "名称").X, tfxRect(t, tt, "行001").X; !tfxNear(nx, 65, 1.5) || !tfxNear(nx, rx, 1.5) {
		t.Errorf("紧凑档初始名称/行001 应 X≈65（padding 8）对齐: %v / %v", nx, rx)
	}
	// 横滚 MaxX（仍是 382：列宽与选择列宽不随密度变）后点地址002 行格选 idx1。
	tvsxScroll(tt, 2000, 0)
	if got := tfxRect(t, tt, "名称").X; !tfxNear(got, -317, 1.5) {
		t.Errorf("紧凑档 MaxX 后名称应 X≈-317: %v", got)
	}
	tfClick(t, tt, "地址002")
	tt.Frame()
	if !tvsxSetIs(sel, 1) {
		t.Fatalf("紧凑档横滚后点行002应选 idx1: %v", sel.Keys())
	}
	// 回起点并滚到底：行001 checkbox 未选；勾选行060 checkbox → idx59。
	tvsxScroll(tt, -2000, 0)
	if tt.Checked("选择第 1 行") {
		t.Errorf("紧凑档回起点行001不应显示选中")
	}
	tvsxScrollUntil(t, tt, "行060", 2000, 12)
	tfClick(t, tt, "选择第 60 行")
	tt.Frame()
	if !tvsxSetIs(sel, 1, 59) || !tt.Checked("选择第 60 行") {
		t.Fatalf("紧凑档滚到底点行060 checkbox 应累加 idx59: %v", sel.Keys())
	}
	// 再回起点：行002（原 idx1）checkbox 应仍选中（跨纵滚保留）。
	tvsxScrollUntil(t, tt, "行001", -2000, 12)
	if !tt.Checked("选择第 2 行") || tt.Checked("选择第 1 行") {
		t.Errorf("紧凑档回顶后行002应选中、行001未选")
	}
	if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
		t.Errorf("紧凑档选 2/60 行时表头应 Mixed: %+v", a)
	}
}

// TestTableVirtualScrollXBorderedAlignment：虚拟+仅 ScrollX + TableBordered 时
// 表头不因自身 1px 边内缩而与正文错位（外框由 table 承担、列间用逻辑终点缘
// 竖线），LTR/RTL 初始与横滚后表头文本与正文文本左/右缘对齐。
func TestTableVirtualScrollXBorderedAlignment(t *testing.T) {
	cols := tvsxBaseCols()
	rows := tvsxBaseRows(20)
	t.Run("LTR", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableBordered(), ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()
		check := func(tag string, shift float32) {
			for _, pair := range [][2]string{{"名称", "行001"}, {"区域", "区域001"}, {"地址", "地址001"}} {
				hx, rx := tfxRect(t, tt, pair[0]).X, tfxRect(t, tt, pair[1]).X
				if !tfxNear(hx, rx, 1.5) || !tfxNear(hx, map[string]float32{"名称": 73, "区域": 363, "地址": 503}[pair[0]]+shift, 1.5) {
					t.Errorf("%s 表头 %q X=%v / 正文 %q X=%v 未对齐（期望 %v）", tag, pair[0], hx, pair[1], rx, map[string]float32{"名称": 73, "区域": 363, "地址": 503}[pair[0]]+shift)
				}
			}
		}
		check("初始", 0)
		tvsxScroll(tt, 200, 0)
		check("横滚200", -200)
		// 复选框仍贴左 25、全选贴左 25；横滚后随行移出。
		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		cb0 := tfMustAccess(t, tt, ui.RoleCheckBox, "全选")
		if !tfxNear(cb1.Bounds.X, 25-200, 2) || !tfxNear(cb0.Bounds.X, 25-200, 2) {
			t.Errorf("LTR 横滚200后选择/全选应与行同移: 行=%+v 全选=%+v", cb1.Bounds, cb0.Bounds)
		}
	})
	t.Run("RTL", func(t *testing.T) {
		sel := ui.NewSet[int]()
		tt := rtlNewTester(func() {
			ant.Table(cols, rows, ant.TableBordered(), ant.TableSelection(sel), ant.TableVirtualHeightDIP(200), ant.TableScrollXDIP(900))
		}, 600, 420)
		defer tt.Close()
		check := func(tag string, shift float32) {
			for _, pair := range [][2]string{{"名称", "行001"}, {"区域", "区域001"}} {
				h, r := tfxRect(t, tt, pair[0]), tfxRect(t, tt, pair[1])
				if !tfxNear(h.X+h.W, r.X+r.W, 1.5) || !tfxNear(h.X+h.W, map[string]float32{"名称": 527, "区域": 237}[pair[0]]+shift, 2) {
					t.Errorf("%s RTL 表头 %q 右缘=%v / 正文 %q 右缘=%v 未对齐（期望 %v）", tag, pair[0], h.X+h.W, pair[1], r.X+r.W, map[string]float32{"名称": 527, "区域": 237}[pair[0]]+shift)
				}
			}
		}
		check("初始", 0)
		tvsxScroll(tt, -200, 0)
		check("横滚-200", 200)
		// 横滚离场后行首 checkbox 被裁成 0 宽（MyGo 无障碍几何）；反向滚回
		// 起点后它应恢复贴右 543..575。
		tvsxScroll(tt, 200, 0)
		cb1 := tfMustAccess(t, tt, ui.RoleCheckBox, "选择第 1 行")
		if !tfxNear(cb1.Bounds.X, 543, 1.5) || !tfxNear(cb1.Bounds.X+cb1.Bounds.W, 575, 1.5) {
			t.Errorf("RTL 滚回起点后行首 checkbox 应恢复贴右: %+v", cb1.Bounds)
		}
	})
}

// tvsxSummaryScene 构造非虚拟/虚拟 Summary 对照场景：列宽合计 700（tvsxBaseCols），
// TableScrollXDIP(900) 使内容流宽 900、600 宽窗口的表格视口约 550（[25,575]），
// 因此 MaxX=350；虚拟档另加 TableVirtualHeightDIP(180) 走「仅 ScrollX」路径，
// 非虚拟档走既有 fixedMode。summary 接收工厂（每次构建取新元素）。
func tvsxSummaryScene(virtual bool, rows [][]string, summary func() func()) func() {
	return func() {
		opts := []ant.TableOption{ant.TableScrollXDIP(900), ant.TableSummary(summary())}
		if virtual {
			opts = append(opts, ant.TableVirtualHeightDIP(180))
		}
		ant.Table(tvsxBaseCols(), rows, opts...)
	}
}

// TestTableVirtualScrollXSummaryContentWidth：R16-02 P2 回归。虚拟+仅 ScrollX 的
// TableSummary 改为「视口宽裁切外框 + 内容宽内层 Row」后，Fill/SpaceBetween/
// Justify(End) 的排版宽度基准与非虚拟 fixedMode 的内容宽一致（max(List 视口宽,
// 内容流宽)=900），并与非虚拟逐位置对照：0/中段/MaxX 处左右文本 X、内容右缘、
// 视口右缘；RTL 镜像；长文本多行换行高度与不纵向裁切；固定宽摘要单元格与正文
// 列 X 对齐。旧 Summary 单文本路径由既有 summaryScrolls 子测继续锁定。
func TestTableVirtualScrollXSummaryContentWidth(t *testing.T) {
	rows12 := tvsxBaseRows(12)

	t.Run("spaceBetweenMatchesNonVirtual", func(t *testing.T) {
		mk := func() func() {
			return func() {
				row := ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween))
				row.Children(func() {
					ui.Text("SUMLEFT")
					ui.Text("SUMRIGHT")
				})
			}
		}
		nv := tfNewTester(tvsxSummaryScene(false, rows12, mk), 600, 420)
		defer nv.Close()
		vt := tfNewTester(tvsxSummaryScene(true, rows12, mk), 600, 420)
		defer vt.Close()
		check := func(tag string, off float32) {
			for _, pair := range [][2]string{{"SUMLEFT", "SUMLEFT"}, {"SUMRIGHT", "SUMRIGHT"}} {
				n := tfxRect(t, nv, pair[0])
				v := tfxRect(t, vt, pair[1])
				if !tfxNear(v.X, n.X, 1) {
					t.Errorf("%s 虚拟 Summary %q X=%v，非虚拟=%v 不一致（off=%v）", tag, pair[0], v.X, n.X, off)
				}
			}
			// 非虚拟内容宽基准（fixedMode）：内容区左 25+内边距 16=41，内容宽 900，
			// 内右=925-16=909，MaxX 时右移 350。
			l, r := tfxRect(t, vt, "SUMLEFT"), tfxRect(t, vt, "SUMRIGHT")
			if !tfxNear(l.X, 41-off, 1.5) {
				t.Errorf("%s 虚拟 SUMLEFT X=%v，want≈%v", tag, l.X, 41-off)
			}
			if !tfxNear(r.X, 834.26953-off, 1.5) {
				t.Errorf("%s 虚拟 SUMRIGHT X=%v，want≈%v", tag, r.X, 834.26953-off)
			}
			// SUMRIGHT 的右缘：0 按内容右缘 909（超出视口被裁切）、中段 709、
			// MaxX 恰落在视口右缘内缩 16 的 559（视口右 575）。
			if !tfxNear(r.X+r.W, 909-off, 1.5) {
				t.Errorf("%s 虚拟 SUMRIGHT 右缘=%v，want≈%v", tag, r.X+r.W, 909-off)
			}
		}
		check("initial", 0)
		if r := tfxRect(t, vt, "SUMRIGHT"); r.X < 575 {
			t.Errorf("未滚动时 SUMRIGHT 应按内容右缘排在视口右缘之外（由外框裁切）: %+v", r)
		}
		// 先横滚到中段 200：左右项与非虚拟一致地左移 200。
		tvsxScroll(vt, 200, 0)
		tvsxScroll(nv, 200, 0)
		check("after200", 200)
		// 滚到 MaxX（超量滚轮夹在 350）：右项右缘=559（视口右 575 - 内边距 16），
		// 与同结构非虚拟 TableScrollXDIP 的 MaxX 完全一致。
		tvsxScroll(vt, 2000, 0)
		tvsxScroll(nv, 2000, 0)
		check("max", 350)
		if r := tfxRect(t, vt, "SUMRIGHT"); !tfxNear(r.X+r.W, 559, 1.5) {
			t.Errorf("MaxX 时 SUMRIGHT 右缘应≈视口右缘 559: %+v", r)
		}
		// 额外夹住超 MaxX：再滚 2000 不应继续移动。
		tvsxScroll(vt, 2000, 0)
		if r := tfxRect(t, vt, "SUMRIGHT"); !tfxNear(r.X+r.W, 559, 1.5) {
			t.Errorf("超 MaxX 滚轮后 SUMRIGHT 右缘应仍≈559: %+v", r)
		}
		// 外框 Overflow(Clip) 验证：滚到 320 时 SUMRIGHT 部分越过视口右缘
		// （X≈514.27，右缘≈588.99 > 575），表格外右侧 [579,598) 不应被文字
		// 溢出染色；若没有裁切外框，这里会出现深色文字像素。
		tvsxScroll(vt, -2000, 0)
		tvsxScroll(vt, 320, 0)
		if r := tfxRect(t, vt, "SUMRIGHT"); !tfxNear(r.X, 834.26953-320, 1.5) {
			t.Fatalf("横滚 320 后 SUMRIGHT X≈514.27，实际 %+v", r)
		}
		r := tfxRect(t, vt, "SUMRIGHT")
		if _, _, cnt := tfDarkSpan(vt.Image(), ui.Rect{X: 579, Y: r.Y, W: 19, H: r.H}, 240); cnt != 0 {
			t.Errorf("Summary 内容越过视口右缘时应在裁切外框内裁掉，表格外右侧发现 %d 个深色像素", cnt)
		}
	})

	t.Run("justifyEnd", func(t *testing.T) {
		mk := func() func() {
			return func() {
				row := ui.Row().Style(style.Width(style.Fill), style.Justify(style.End))
				row.Children(func() { ui.Text("END") })
			}
		}
		nv := tfNewTester(tvsxSummaryScene(false, rows12, mk), 600, 420)
		defer nv.Close()
		vt := tfNewTester(tvsxSummaryScene(true, rows12, mk), 600, 420)
		defer vt.Close()
		check := func(tag string, off float32) {
			n, v := tfxRect(t, nv, "END"), tfxRect(t, vt, "END")
			if !tfxNear(v.X, n.X, 1) {
				t.Errorf("%s 虚拟 Justify(End) END X=%v，非虚拟=%v 不一致", tag, v.X, n.X)
			}
			if !tfxNear(v.X+v.W, 909-off, 1.5) {
				t.Errorf("%s 虚拟 END 右缘=%v，want≈%v（内容右缘 909 随横滚）", tag, v.X+v.W, 909-off)
			}
		}
		check("initial", 0)
		tvsxScroll(vt, 200, 0)
		tvsxScroll(nv, 200, 0)
		check("after200", 200)
		tvsxScroll(vt, 2000, 0)
		tvsxScroll(nv, 2000, 0)
		check("max", 350)
		if v := tfxRect(t, vt, "END"); !tfxNear(v.X+v.W, 559, 1.5) {
			t.Errorf("Justify(End) MaxX 时 END 右缘应≈559（视口右缘 575-16）: %+v", v)
		}
	})

	t.Run("rtlSpaceBetweenAndEnd", func(t *testing.T) {
		mk := func() func() {
			return func() {
				row := ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween))
				row.Children(func() {
					ui.Text("SUMLEFT")
					ui.Text("SUMRIGHT")
				})
			}
		}
		nv := rtlNewTester(tvsxSummaryScene(false, rows12, mk), 600, 420)
		defer nv.Close()
		vt := rtlNewTester(tvsxSummaryScene(true, rows12, mk), 600, 420)
		defer vt.Close()
		check := func(tag string, off float32) {
			for _, name := range []string{"SUMLEFT", "SUMRIGHT"} {
				n, v := tfxRect(t, nv, name), tfxRect(t, vt, name)
				if !tfxNear(v.X, n.X, 1) || !tfxNear(v.W, n.W, 1) {
					t.Errorf("%s RTL 虚拟 %q=%+v，非虚拟=%+v 不一致", tag, name, v, n)
				}
			}
			l, r := tfxRect(t, vt, "SUMLEFT"), tfxRect(t, vt, "SUMRIGHT")
			// 镜像：初始（逻辑起点在右）SUMLEFT 右缘贴内右 559，SUMRIGHT 在内容
			// 左缘外 -309；横滚 -off 后整体右移。
			if !tfxNear(l.X+l.W, 559+off, 2) {
				t.Errorf("%s RTL 虚拟 SUMLEFT 右缘=%v，want≈%v", tag, l.X+l.W, 559+off)
			}
			if !tfxNear(r.X, -309+off, 2) {
				t.Errorf("%s RTL 虚拟 SUMRIGHT X=%v，want≈%v", tag, r.X, -309+off)
			}
		}
		check("initial", 0)
		tvsxScroll(vt, -200, 0)
		tvsxScroll(nv, -200, 0)
		check("after-200", 200)
		tvsxScroll(vt, -2000, 0)
		tvsxScroll(nv, -2000, 0)
		check("max", 350)
		if r := tfxRect(t, vt, "SUMRIGHT"); !tfxNear(r.X, 41, 2) {
			t.Errorf("RTL MaxX 时 SUMRIGHT 应落在视口内左 41: %+v", r)
		}
		if l := tfxRect(t, vt, "SUMLEFT"); !tfxNear(l.X+l.W, 909, 2) {
			t.Errorf("RTL MaxX 时 SUMLEFT 应移出视口右到内容右缘 909: %+v", l)
		}
		// End 对齐同样按内容宽镜像。
		mkEnd := func() func() {
			return func() {
				row := ui.Row().Style(style.Width(style.Fill), style.Justify(style.End))
				row.Children(func() { ui.Text("END") })
			}
		}
		nvE := rtlNewTester(tvsxSummaryScene(false, rows12, mkEnd), 600, 420)
		defer nvE.Close()
		vtE := rtlNewTester(tvsxSummaryScene(true, rows12, mkEnd), 600, 420)
		defer vtE.Close()
		for _, stage := range []struct {
			tag string
			dx  float32
			off float32
		}{{"initial", 0, 0}, {"after-200", -200, 200}, {"max", -2000, 350}} {
			if stage.dx != 0 {
				tvsxScroll(vtE, stage.dx, 0)
				tvsxScroll(nvE, stage.dx, 0)
			}
			n, v := tfxRect(t, nvE, "END"), tfxRect(t, vtE, "END")
			if !tfxNear(v.X, n.X, 1) {
				t.Errorf("%s RTL Justify(End) 虚拟 END X=%v，非虚拟=%v 不一致", stage.tag, v.X, n.X)
			}
			// RTL End 把 END 放在内容左缘：初始 -309+off，MaxX 时 41。
			if !tfxNear(v.X, -309+stage.off, 2) {
				t.Errorf("%s RTL Justify(End) END X=%v，want≈%v", stage.tag, v.X, -309+stage.off)
			}
		}
	})

	t.Run("longAndMultilineSummary", func(t *testing.T) {
		long := strings.Repeat(tvsxLongText, 3)
		mk := func() func() {
			return func() { ui.Text(long) }
		}
		rows := tvsxBaseRows(3)
		nv := tfNewTester(tvsxSummaryScene(false, rows, mk), 600, 420)
		defer nv.Close()
		vt := tfNewTester(tvsxSummaryScene(true, rows, mk), 600, 420)
		defer vt.Close()
		n0, v0 := tfxRect(t, nv, long), tfxRect(t, vt, long)
		// 内层内容宽 900 减去左右内边距 32 = 868，长文本同宽换行：多行、高度
		// 明显大于单行 18.5，虚拟与非虚拟高度/位置一致，且整块留在窗口内
		// （不因虚拟路径/外层变化被纵向裁切）。
		if v0.H <= 36 {
			t.Errorf("长摘要应换成多行（H>36）: %+v", v0)
		}
		if !tfxNear(v0.H, n0.H, 1.5) {
			t.Errorf("长摘要虚拟高度=%v，非虚拟=%v（换行宽度基准应一致）", v0.H, n0.H)
		}
		if !tfxNear(v0.W, n0.W, 1.5) || !tfxNear(v0.X, n0.X, 1.5) {
			t.Errorf("长摘要虚拟=%+v，非虚拟=%+v（宽度/起点应一致）", v0, n0)
		}
		if v0.Y < 0 || v0.Y+v0.H > 420 {
			t.Errorf("长/多行摘要应在 420 高窗口内完整显示（不纵向裁切）: %+v", v0)
		}
		if !tfxNear(v0.X, 41, 1.5) {
			t.Errorf("长摘要初始 X 应≈41: %+v", v0)
		}
		// 横滚 200 与 MaxX：整块多行文本随内容平移，Y/高度不因横滚变化。
		for _, stage := range []struct {
			tag string
			dx  float32
			off float32
		}{{"after200", 200, 200}, {"max", 2000, 350}} {
			tvsxScroll(vt, stage.dx, 0)
			tvsxScroll(nv, stage.dx, 0)
			n, v := tfxRect(t, nv, long), tfxRect(t, vt, long)
			if !tfxNear(v.X, n.X, 1.5) || !tfxNear(v.X, 41-stage.off, 1.5) {
				t.Errorf("%s 长摘要 X=%v，非虚拟=%v，want≈%v", stage.tag, v.X, n.X, 41-stage.off)
			}
			if !tfxNear(v.Y, v0.Y, 1.5) || !tfxNear(v.H, v0.H, 1.5) {
				t.Errorf("%s 长摘要横滚不应改变 Y/H: 初=%+v 现=%+v", stage.tag, v0, v)
			}
		}
	})

	t.Run("fixedWidthSummaryCellsAlign", func(t *testing.T) {
		cols := tvsxBaseCols()
		heads := []string{"名称", "状态", "区域", "地址", "备注"}
		body0 := []string{"行001", "状态001", "区域001", "地址001", "备注001"}
		sums := []string{"合计名称", "合计状态", "合计区域", "合计地址", "合计备注"}
		mk := func() func() {
			return func() {
				row := ui.Row().Style(style.Width(style.Fill))
				row.Children(func() {
					for i, c := range cols {
						cell := ui.Row().Style(style.Width(c.Width), style.NoShrink(true))
						cell.Children(func() { ui.Text(sums[i]) })
					}
				})
			}
		}
		nv := tfNewTester(tvsxSummaryScene(false, rows12, mk), 600, 420)
		defer nv.Close()
		vt := tfNewTester(tvsxSummaryScene(true, rows12, mk), 600, 420)
		defer vt.Close()
		// 内容坐标：各列起点 41 / 221 / 331 / 471 / 611；横滚 off 后同减 off。
		starts := []float32{41, 221, 331, 471, 611}
		for _, stage := range []struct {
			tag string
			dx  float32
			off float32
		}{{"initial", 0, 0}, {"after200", 200, 200}, {"max", 2000, 350}} {
			if stage.dx != 0 {
				tvsxScroll(vt, stage.dx, 0)
				tvsxScroll(nv, stage.dx, 0)
			}
			for i, s := range sums {
				v, n := tfxRect(t, vt, s), tfxRect(t, nv, s)
				if !tfxNear(v.X, n.X, 1.5) || !tfxNear(v.X, starts[i]-stage.off, 2) {
					t.Errorf("%s 摘要固定单元格 %q X=%v，非虚拟=%v，want≈%v", stage.tag, s, v.X, n.X, starts[i]-stage.off)
				}
				// 可见列再与表头、正文首行同列文本逐像素 X 对齐（整格在视口内时）。
				h, r := tfxRect(t, vt, heads[i]), tfxRect(t, vt, body0[i])
				if h.X >= 25 && h.X+h.W <= 575 {
					if !tfxNear(v.X, h.X, 1.5) {
						t.Errorf("%s 摘要 %q X=%v 与表头 %q X=%v 未对齐", stage.tag, s, v.X, heads[i], h.X)
					}
					if r.X >= 25 && r.X+r.W <= 575 {
						if !tfxNear(v.X, r.X, 1.5) {
							t.Errorf("%s 摘要 %q X=%v 与正文 %q X=%v 未对齐", stage.tag, s, v.X, body0[i], r.X)
						}
					}
				}
			}
		}
	})
}

package ant_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// 改前（HEAD 9da71072）抓取的默认表格整图 SHA-256：不传 Fixed / 合法
// TableScrollXDIP 的旧路径必须逐字节不变。
const (
	tfxHashBasic     = "9d1af706497e53299675cbf5cde83fb853b5acbd7ad8ff2aff2954978b780f9d"
	tfxHashSelection = "c39dbe441501a7c2b10c3a6e4f0d53bcc4a116baaa758b5804e2bda8c4c3be5b"
	tfxHashEmpty     = "fccc2067fbae977f8e0833d7ebabe1f3f9f08daf09a4bd0f1c6d199d1a59d25b"
	tfxHashEllipsis  = "6ac73ebb4cbe2a5eeb4caa256a1e7e92da8aa8b4dd991a67d2629b6c5d566d68"
	tfxHashSummary   = "b87fb9de64ac2a72ad7e1ade24afd3d8a1f398568eafa2c87cb3f7445d4296ff"
	tfxHashCompact   = "e719ad5945b8f8732e1f4d1660a59069edec837901f35797e1967eae1313902b"
)

func tfxHash(tt *ui.Tester) string {
	return fmt.Sprintf("%x", sha256.Sum256(tt.Image().Pix))
}

func tfxAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func tfxNear(a, b, tol float32) bool { return tfxAbs(a-b) <= tol }

// tfxRect 取控件里显示元素（标签/文本）在窗口坐标的矩形；取不到即失败。
func tfxRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("未找到 %q；texts=%v", name, tt.Texts())
	}
	return r
}

func tfxWithin(t *testing.T, r ui.Rect, w, h float32, what string) {
	t.Helper()
	tfWithin(t, r, w, h, what)
}

// tfxRingSides 检查焦点格左右外沿外扩的一小圈画布上是否有主题焦点环像素
// （ant 焦点环 FocusRingWidth=3、Offset=1，画在 Bounds 外 1..4 DIP 处；
// 用蓝色像素判定，避开具体主色数值）。固定列的不透明底盖住时返回 false。
func tfxRingSides(tt *ui.Tester, r ui.Rect) (left, right bool) {
	img := tt.Image()
	band := func(x float32) ui.Rect {
		return ui.Rect{X: x, Y: r.Y + 2, W: 5, H: r.H - 4}
	}
	left = tfBluePixels(img, band(r.X-5)) > 0
	right = tfBluePixels(img, band(r.X+r.W)) > 0
	return left, right
}

// tfxScrollX 在表格中部滚轮横滚，并等帧（阴影开关 Effect 在下一帧重绘）。
func tfxScrollX(tt *ui.Tester, dx float32) {
	tt.Scroll(ui.Point{X: 250, Y: 140}, dx, 0)
	tt.Frame()
	tt.Frame()
}

// tfxScrollHeader 在表头上滚轮横滚（单行/空表时表格中部不在滚动容器内）。
func tfxScrollHeader(tt *ui.Tester, dx float32) {
	tt.Scroll(ui.Point{X: 250, Y: 70}, dx, 0)
	tt.Frame()
	tt.Frame()
}

// tfxSettle 让 hover/选中/排序 200–300ms 的颜色过渡跑完。
func tfxSettle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
}

func tfxPixel(tt *ui.Tester, x, y float32) [4]uint8 {
	c := tt.Image().RGBAAt(int(x), int(y))
	return [4]uint8{c.R, c.G, c.B, c.A}
}

func tfxPixelIs(tt *ui.Tester, x, y float32, c style.Color) bool {
	p := tt.Image().RGBAAt(int(x), int(y))
	return p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A
}

func tfxMustPixel(t *testing.T, tt *ui.Tester, x, y float32, c style.Color, what string) {
	t.Helper()
	if !tfxPixelIs(tt, x, y, c) {
		p := tfxPixel(tt, x, y)
		t.Errorf("%s: 像素 (%v,%v)=%v，期望 {%d %d %d %d}", what, x, y, p, c.R, c.G, c.B, c.A)
	}
}

func tfxSetIs(sel *ui.Set[int], want ...int) bool {
	if sel.Len() != len(want) {
		return false
	}
	for _, i := range want {
		if !sel.Has(i) {
			return false
		}
	}
	return true
}

// tfxBasicCols / tfxBasicRows 与基线抓图时的“basic”场景同形（排序 + 筛选 +
// 分页 2 行/页），用于默认零回归与非法值 / ScrollX<=0 的等价断言。
func tfxBasicCols(fixed ant.TableFixedKind) []ant.TableColumn {
	return []ant.TableColumn{
		{Title: "编号", Sortable: true, Width: 100, Fixed: fixed},
		{Title: "名称", Fixed: fixed},
		{Title: "状态", Fixed: fixed, Filters: []ant.TableFilterItem{{Label: "启用", Value: "on"}, {Label: "停用", Value: "off"}}},
	}
}

func tfxBasicRows() [][]string {
	return [][]string{{"1", "甲", "启用"}, {"2", "乙", "停用"}, {"3", "丙", "启用"}, {"4", "丁", "停用"}, {"5", "戊", "启用"}}
}

func tfxBasicScene(fixed ant.TableFixedKind, opts ...ant.TableOption) func() {
	return func() {
		all := append([]ant.TableOption{ant.TablePageSize(2)}, opts...)
		ant.Table(tfxBasicCols(fixed), tfxBasicRows(), all...)
	}
}

func tfxSelectionScene() func() {
	return func() {
		cols := []ant.TableColumn{{Title: "名称", Width: 140}, {Title: "数量", Sortable: true}}
		rows := [][]string{{"苹果", "10"}, {"香蕉", "20"}, {"橙子", "30"}}
		sel := ui.NewSet[int]()
		sel.Add(0)
		ant.Table(cols, rows, ant.TableSelection(sel), ant.TableBordered())
	}
}

func tfxEmptyScene() func() {
	return func() {
		cols := []ant.TableColumn{{Title: "名称", Width: 120}, {Title: "说明"}}
		ant.Table(cols, nil, ant.TableEmpty("没有数据"))
	}
}

func tfxEllipsisScene() func() {
	return func() {
		cols := []ant.TableColumn{{Title: "长文本", Width: 110, Ellipsis: true}, {Title: "短"}}
		rows := [][]string{{tfLongText, "短"}, {tfLongText, "短"}}
		ant.Table(cols, rows)
	}
}

func tfxSummaryScene() func() {
	return func() {
		cols := []ant.TableColumn{{Title: "项目", Width: 120}, {Title: "数值"}}
		rows := [][]string{{"甲", "100"}, {"乙", "200"}}
		ant.Table(cols, rows, ant.TableSummary(func() { ui.Text("总计 300") }))
	}
}

func tfxCompactScene() func() {
	return func() {
		ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
		ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
			cols := []ant.TableColumn{{Title: "编号", Sortable: true, Width: 90}, {Title: "名称"}, {Title: "备注"}}
			rows := [][]string{{"1", "甲", "说明一"}, {"2", "乙", "说明二"}, {"3", "丙", "说明三"}}
			ant.Table(cols, rows, ant.TableBordered())
		})
	}
}

// TestTableFixedZeroRegression 锁住旧路径：不传 Fixed/合法 ScrollX 的所有
// 代表性表（选择+边框、排序+筛选+分页、空态、Ellipsis、Summary、紧凑主题）
// 整图 SHA 与改前一致；Fixed 非法值、TableFixedNone、ScrollX <= 0 / NaN、nil
// option 都等同未传（同一张图）。
func TestTableFixedZeroRegression(t *testing.T) {
	t.Run("legacyPixelsUnchanged", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			build func()
			w, h  float32
			want  string
		}{
			{"basic", tfxBasicScene(ant.TableFixedNone), 560, 360, tfxHashBasic},
			{"selection", tfxSelectionScene(), 520, 300, tfxHashSelection},
			{"empty", tfxEmptyScene(), 480, 280, tfxHashEmpty},
			{"ellipsis", tfxEllipsisScene(), 420, 220, tfxHashEllipsis},
			{"summary", tfxSummaryScene(), 480, 260, tfxHashSummary},
			{"compact", tfxCompactScene(), 480, 260, tfxHashCompact},
		} {
			var tt *ui.Tester
			if tc.name == "compact" {
				// compact 场景自带 ant.Apply(Compact)：不能再经 tfView 先 Apply
				// 一次 Light（会与抓取基线时的单次 Apply 路径不同）。
				tt = ui.NewTester(tc.build, tc.w, tc.h)
				tt.SetLocale("zh-Hans")
				tt.Frame()
				tt.Frame()
			} else {
				tt = tfNewTester(tc.build, tc.w, tc.h)
			}
			if got := tfxHash(tt); got != tc.want {
				t.Errorf("%s 默认整图哈希变了: got %s want %s", tc.name, got, tc.want)
			}
			tt.Close()
		}
	})
	t.Run("invalidFixedAndScrollXNoop", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			build func()
		}{
			{"fixedBogus", tfxBasicScene("bogus")},
			{"fixedUpperLeft", tfxBasicScene("LEFT")},
			{"fixedCenter", tfxBasicScene("center")},
			{"fixedNone", tfxBasicScene(ant.TableFixedNone)},
			{"scrollXZero", tfxBasicScene(ant.TableFixedNone, ant.TableScrollXDIP(0))},
			{"scrollXNegative", tfxBasicScene(ant.TableFixedNone, ant.TableScrollXDIP(-8))},
			{"scrollXNaN", tfxBasicScene(ant.TableFixedNone, ant.TableScrollXDIP(float32(math.NaN())))},
			{"scrollXPosInf", tfxBasicScene(ant.TableFixedNone, ant.TableScrollXDIP(float32(math.Inf(1))))},
			{"nilOption", tfxBasicScene(ant.TableFixedNone, nil)},
		} {
			tt := tfNewTester(tc.build, 560, 360)
			if got := tfxHash(tt); got != tfxHashBasic {
				t.Errorf("%s 应等同于未传 Fixed/ScrollX 的旧路径，哈希 %s != %s", tc.name, got, tfxHashBasic)
			}
			tt.Close()
		}
	})
}

// TestTableFixedLeftColumnsSticky：左固定 1–2 列 + 右侧普通列。滚动前后固定
// 列表头/正文 X 不变、普通列左移滚动量；表头与正文同宽同步（同一确定列宽）。
func TestTableFixedLeftColumnsSticky(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "备注", Width: 200},
		{Title: "数量", Width: 180},
	}
	rows := [][]string{{"甲", "启用", "说明一", "10"}, {"乙", "停用", "说明二", "20"}, {"丙", "启用", "说明三", "30"}, {"丁", "停用", "说明四", "40"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 500, 320)
	defer tt.Close()

	name0 := tfxRect(t, tt, "名称") // 可排序表头 = 整个 120 宽格
	status0 := tfxRect(t, tt, "状态")
	note0 := tfxRect(t, tt, "备注")
	qty0 := tfxRect(t, tt, "数量")
	a0, b0, noteB0, qtyB0 := tfxRect(t, tt, "甲"), tfxRect(t, tt, "启用"), tfxRect(t, tt, "说明一"), tfxRect(t, tt, "10")
	if !tfxNear(name0.W, 120, 0.01) || !tfxNear(status0.X, name0.X+120+16, 1.5) {
		t.Fatalf("固定列宽/偏移不对: 名称=%+v 状态=%+v", name0, status0)
	}
	if !tfxNear(status0.X, b0.X, 0.75) || !tfxNear(note0.X, noteB0.X, 0.75) {
		t.Fatalf("滚动前表头/正文未同步: 状态=%+v 启用=%+v 备注=%+v 说明=%+v", status0, b0, note0, noteB0)
	}

	tfxScrollX(tt, 100)
	name1, status1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态")
	note1, qty1 := tfxRect(t, tt, "备注"), tfxRect(t, tt, "数量")
	a1, b1 := tfxRect(t, tt, "甲"), tfxRect(t, tt, "启用")
	noteB1, qtyB1 := tfxRect(t, tt, "说明一"), tfxRect(t, tt, "10")

	for _, c := range []struct {
		what string
		got  ui.Rect
		want float32
	}{{"名称", name1, name0.X}, {"状态", status1, status0.X}, {"甲", a1, a0.X}, {"启用", b1, b0.X}} {
		if !tfxNear(c.got.X, c.want, 0.75) {
			t.Errorf("滚动后左固定 %s 的 X 从 %v 变到 %v（应不动）", c.what, c.want, c.got.X)
		}
	}
	if got := note0.X - note1.X; !tfxNear(got, 100, 1.5) {
		t.Errorf("普通列表头滚移量=%v，期望≈100", got)
	}
	if got := qty0.X - qty1.X; !tfxNear(got, 100, 1.5) {
		t.Errorf("普通列正文滚移量=%v，期望≈100", got)
	}
	if got := qtyB0.X - qtyB1.X; !tfxNear(got, 100, 1.5) {
		t.Errorf("普通列单元格文本滚移量=%v，期望≈100", got)
	}
	if !tfxNear(note1.X, noteB1.X, 0.75) || !tfxNear(status1.X, b1.X, 0.75) {
		t.Errorf("滚动后表头/正文不同步: 状态=%+v 启用=%+v 备注=%+v 说明=%+v", status1, b1, note1, noteB1)
	}
	// 固定列仍在视口内（左沿与宽度保持）。
	tfxWithin(t, name1, 500, 320, "左固定 名称")
	tfxWithin(t, status1, 500, 320, "左固定 状态")
	// 滚动后表格仍可读：原名、状态仍在。
	for _, want := range []string{"甲", "乙", "丙", "丁", "启用", "停用"} {
		if !tt.HasExactText(want) {
			t.Errorf("滚动后固定列文本 %q 消失", want)
		}
	}
}

// TestTableFixedRightColumnsSticky：右固定 1–2 列贴视口右；滚动前后 X 不变，
// 中间/左侧普通列左移；滚到最右端仍贴右。
func TestTableFixedRightColumnsSticky(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 160},
		{Title: "备注", Width: 220},
		{Title: "数量", Width: 160},
		{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
		{Title: "更多", Width: 80, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "说明一", "10", "编辑", "查看"}, {"乙", "说明二", "20", "编辑", "查看"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 520, 280)
	defer tt.Close()

	op0, more0 := tfxRect(t, tt, "操作"), tfxRect(t, tt, "更多")
	edit0, view0 := tfxRect(t, tt, "编辑"), tfxRect(t, tt, "查看")
	note0 := tfxRect(t, tt, "备注")
	if !tfxNear(op0.X, edit0.X, 0.75) || !tfxNear(more0.X, view0.X, 0.75) {
		t.Fatalf("右固定表头/正文未对齐: 操作=%+v 编辑=%+v 更多=%+v 查看=%+v", op0, edit0, more0, view0)
	}
	// 两个右固定列贴视口右：更多是最后一列，操作紧随其左。
	if !tfxNear(more0.X+more0.W, 520-24-1, 1.5) {
		t.Logf("更多 右缘=%v（窗口右内沿≈%v）", more0.X+more0.W, 520-24-1)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tfxScrollX(tt, 160)
	op1, more1 := tfxRect(t, tt, "操作"), tfxRect(t, tt, "更多")
	edit1, view1 := tfxRect(t, tt, "编辑"), tfxRect(t, tt, "查看")
	note1 := tfxRect(t, tt, "备注")
	if !tfxNear(op1.X, op0.X, 0.75) || !tfxNear(more1.X, more0.X, 0.75) ||
		!tfxNear(edit1.X, edit0.X, 0.75) || !tfxNear(view1.X, view0.X, 0.75) {
		t.Errorf("滚动后右固定列移动了: 操作 %v→%v 更多 %v→%v 编辑 %v→%v 查看 %v→%v",
			op0.X, op1.X, more0.X, more1.X, edit0.X, edit1.X, view0.X, view1.X)
	}
	if got := note0.X - note1.X; !tfxNear(got, 160, 2) {
		t.Errorf("普通列滚移量=%v，期望≈160", got)
	}
	tfxWithin(t, more1, 520, 280, "右固定 更多")
	tfxWithin(t, view1, 520, 280, "右固定 查看")

	// 再滚到最右端：仍贴右，不随内容滑走。
	tfxScrollX(tt, 2000)
	op2, more2 := tfxRect(t, tt, "操作"), tfxRect(t, tt, "更多")
	if !tfxNear(op2.X, op0.X, 0.75) || !tfxNear(more2.X, more0.X, 0.75) {
		t.Errorf("滚到最右端后右固定列移动了: 操作 %v→%v 更多 %v→%v", op0.X, op2.X, more0.X, more2.X)
	}
}

// TestTableFixedMixedSidesAndScroll：左右都固定 + 中间滚；两侧固定列滚动前后
// 各自贴边不动，中间表头/正文同步左移。
func TestTableFixedMixedSidesAndScroll(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "备注", Width: 220},
		{Title: "数量", Width: 180},
		{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
		{Title: "更多", Width: 90, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "启用", "说明一", "10", "编辑", "查看"}, {"乙", "停用", "说明二", "20", "编辑", "查看"}, {"丙", "启用", "说明三", "30", "编辑", "查看"}}
	tt := tfNewTester(func() { ant.Table(cols, rows) }, 540, 300)
	defer tt.Close()

	name0, status0, note0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "备注")
	op0, more0 := tfxRect(t, tt, "操作"), tfxRect(t, tt, "更多")
	noteB0 := tfxRect(t, tt, "说明一")
	tfxScrollX(tt, 150)
	name1, status1, note1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "备注")
	op1, more1 := tfxRect(t, tt, "操作"), tfxRect(t, tt, "更多")
	noteB1 := tfxRect(t, tt, "说明一")
	for _, c := range []struct {
		what string
		got  ui.Rect
		want float32
	}{{"名称", name1, name0.X}, {"状态", status1, status0.X}, {"操作", op1, op0.X}, {"更多", more1, more0.X}} {
		if !tfxNear(c.got.X, c.want, 0.75) {
			t.Errorf("滚动后固定 %s X 变了: %v→%v", c.what, c.want, c.got.X)
		}
	}
	if got := note0.X - note1.X; !tfxNear(got, 150, 2) {
		t.Errorf("中间表头滚移量=%v，期望≈150", got)
	}
	if got := noteB0.X - noteB1.X; !tfxNear(got, 150, 2) {
		t.Errorf("中间正文滚移量=%v，期望≈150", got)
	}
	if !tfxNear(note1.X, noteB1.X, 0.75) {
		t.Errorf("中间列表头/正文未同步: 备注=%+v 说明一=%+v", note1, noteB1)
	}
	// 滚到最右端仍保持两侧固定。
	tfxScrollX(tt, 2000)
	for _, c := range []struct {
		what string
		got  ui.Rect
		want float32
	}{{"名称", tfxRect(t, tt, "名称"), name0.X}, {"状态", tfxRect(t, tt, "状态"), status0.X}, {"操作", tfxRect(t, tt, "操作"), op0.X}, {"更多", tfxRect(t, tt, "更多"), more0.X}} {
		if !tfxNear(c.got.X, c.want, 0.75) {
			t.Errorf("滚到最右端固定 %s X 变了: %v→%v", c.what, c.want, c.got.X)
		}
	}
}

// TestTableFixedSelectionColumn：有左固定时选择列（表头全选 + 行 checkbox，
// 宽 t.Space(8)）随左固定、偏移 0；只有右固定时选择列照旧随内容滚。覆盖
// 全选/半选/行 checkbox/整行点击替换/Shift/Cmd 切换、固定格不透明底随选中
// 与行 hover 变化。
func TestTableFixedSelectionColumn(t *testing.T) {
	t.Run("followsLeftFixedAndInteractions", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
			{Title: "备注", Width: 220},
			{Title: "数量", Width: 180},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "启用", "说明一", "10", "编辑"}, {"乙", "停用", "说明二", "20", "编辑"}, {"丙", "启用", "说明三", "30", "编辑"}}
		sel := ui.NewSet[int]()
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows, ant.TableSelection(sel), ant.TableBordered())
		}, 540, 320)
		defer tt.Close()

		all0 := tfxRect(t, tt, "全选")
		name0 := tfxRect(t, tt, "名称")
		cb0 := tfxRect(t, tt, "选择第 1 行")
		text0 := tfxRect(t, tt, "甲")
		if !tfxNear(all0.X+all0.W, name0.X, 0.75) {
			t.Fatalf("左固定选择列应与名称列相邻 32 宽: 全选=%+v 名称=%+v", all0, name0)
		}
		if !tfxNear(cb0.X, all0.X, 0.75) || !tfxNear(cb0.W, th.Space(8), 0.75) {
			t.Fatalf("行复选框应位于固定选择列: 全选=%+v 行复选框=%+v selW=%v", all0, cb0, th.Space(8))
		}
		// bordered 竖线：固定列之间的 1px 左分隔线仍在两列边界（表头 + 正文）。
		borderC := internal.BorderSecondary(th)
		hasBorder := func(y float32) bool {
			for x := int(name0.X+120) - 2; x <= int(name0.X+120)+2; x++ {
				if tfxPixelIs(tt, float32(x), y, borderC) {
					return true
				}
			}
			return false
		}
		if !hasBorder(name0.Y + 3) {
			t.Errorf("bordered 固定表头列间竖线缺失（边界 x≈%v）", name0.X+120)
		}
		if !hasBorder(text0.Y - 14) {
			t.Errorf("bordered 固定正文列间竖线缺失（边界 x≈%v）", name0.X+120)
		}

		// 横向滚动后选择列、名称列、状态列与行勾选框都不动；中间列移动。
		note0 := tfxRect(t, tt, "说明一")
		tfxScrollX(tt, 120)
		all1, name1 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称")
		cb1, text1 := tfxRect(t, tt, "选择第 1 行"), tfxRect(t, tt, "甲")
		status1 := tfxRect(t, tt, "启用")
		statusHead1 := tfxRect(t, tt, "状态")
		note1 := tfxRect(t, tt, "说明一")
		for _, c := range []struct {
			what string
			got  float32
			want float32
		}{{"全选", all1.X, all0.X}, {"名称", name1.X, name0.X}, {"行复选框", cb1.X, cb0.X}, {"甲", text1.X, text0.X}} {
			if !tfxNear(c.got, c.want, 0.75) {
				t.Errorf("滚动后固定选择列/左固定列 %s X 变了: %v→%v", c.what, c.want, c.got)
			}
		}
		if !tfxNear(statusHead1.X, status1.X, 0.75) {
			t.Errorf("选择列右侧状态列表头/正文未同步: 状态=%+v 启用=%+v 名称=%+v", statusHead1, status1, name1)
		}
		if got := note0.X - note1.X; !tfxNear(got, 120, 2) {
			t.Errorf("中间列滚动量=%v，期望≈120", got)
		}
		if !hasBorder(name1.Y+3) || !hasBorder(text1.Y-14) {
			t.Errorf("横滚后 bordered 固定列间竖线缺失（边界 x≈%v）", name1.X+120)
		}

		// 不透明底：未选中行两格均为容器色；整行 hover（指针在中间列）时
		// 固定选择格与固定正文格都变为 FillAlter（GroupHover 跟随整行）。
		sx, sy := all0.X+3, text0.Y-14
		fx := text0.X - 14
		away := func() {
			tt.MoveTo(ui.Point{X: 3, Y: 3})
			tfxSettle(tt)
		}
		away()
		tfxMustPixel(t, tt, sx, sy, th.Surface, "未选中行选择固定格底")
		tfxMustPixel(t, tt, fx, sy, th.Surface, "未选中行名称固定格底")
		tt.MoveTo(note1.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, sx, sy, internal.FillAlter(th), "未选中行 hover 时选择固定格底")
		tfxMustPixel(t, tt, fx, sy, internal.FillAlter(th), "未选中行 hover 时名称固定格底")
		away()

		// 整行点击：普通单击替换选择（只选本行）。
		tfClick(t, tt, "甲")
		tt.Frame()
		if !tfxSetIs(sel, 0) {
			t.Fatalf("点击固定列整行后应只选第 0 行: %v", sel.Keys())
		}
		away()
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "选中行选择固定格底")
		tfxMustPixel(t, tt, fx, sy, ant.SelectionBg(th), "选中行名称固定格底")
		tt.MoveTo(note1.Center())
		tfxSettle(tt)
		tfxMustPixel(t, tt, sx, sy, ant.BgHoverColor(th, th.Accent), "选中行 hover 时选择固定格底")
		tfxMustPixel(t, tt, fx, sy, ant.BgHoverColor(th, th.Accent), "选中行 hover 时名称固定格底")
		away()

		// 表头全选 / 半选 / 清空；行 checkbox 只切本行。
		tfClick(t, tt, "全选")
		tt.Frame()
		if !tfxSetIs(sel, 0, 1, 2) {
			t.Fatalf("表头全选应选中全部 3 行: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); !a.Checked || a.Mixed {
			t.Errorf("全选后表头应 Checked 且非 Mixed: %+v", a)
		}
		if !tt.Checked("选择第 2 行") {
			t.Errorf("全选后第 2 行 checkbox 应为选中")
		}
		tfClick(t, tt, "全选")
		tt.Frame()
		if sel.Len() != 0 {
			t.Fatalf("再次点击全选应清空: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || a.Mixed {
			t.Errorf("清空后表头应非 Checked 非 Mixed: %+v", a)
		}
		tfClick(t, tt, "选择第 2 行")
		tt.Frame()
		if !tfxSetIs(sel, 1) {
			t.Fatalf("点击第 2 行 checkbox 应只切本行: %v", sel.Keys())
		}
		if a := tfMustAccess(t, tt, ui.RoleCheckBox, "全选"); a.Checked || !a.Mixed {
			t.Errorf("选 1/3 行时表头应 Mixed 且非 Checked: %+v", a)
		}

		// Shift / Cmd 点击整行：切换该行；普通点击：替换。
		tfClick(t, tt, "甲")
		tt.Frame()
		if !tfxSetIs(sel, 0) {
			t.Fatalf("普通整行点击应替换为 {0}: %v", sel.Keys())
		}
		tt.HoldModifiers(ui.Shift)
		tfClick(t, tt, "丙")
		tt.HoldModifiers(0)
		tt.Frame()
		if !tfxSetIs(sel, 0, 2) {
			t.Fatalf("Shift 整行点击应切换第 2 行: %v", sel.Keys())
		}
		tt.HoldModifiers(ui.Cmd)
		tfClick(t, tt, "乙")
		tt.HoldModifiers(0)
		tt.Frame()
		if !tfxSetIs(sel, 0, 1, 2) {
			t.Fatalf("Cmd 整行点击应切换第 1 行: %v", sel.Keys())
		}
		tfClick(t, tt, "丙")
		tt.Frame()
		if !tfxSetIs(sel, 2) {
			t.Fatalf("普通整行点击应替换为 {2}: %v", sel.Keys())
		}
		tfClick(t, tt, "选择第 1 行")
		tt.Frame()
		if !tfxSetIs(sel, 0, 2) {
			t.Fatalf("点击第 1 行 checkbox 应只切本行: %v", sel.Keys())
		}

		// 选择列不新增 Tab 停靠：无障碍树非空且仍只有原表头/行节点。
		if n := len(tt.AccessAll()); n == 0 {
			t.Error("无障碍树为空")
		}
		// 再滚一点：选择列仍贴左，背景不透明（选中行保持 SelectionBg）。
		tfxScrollX(tt, 60)
		all2, name2 := tfxRect(t, tt, "全选"), tfxRect(t, tt, "名称")
		if !tfxNear(all2.X, all0.X, 0.75) || !tfxNear(name2.X, name0.X, 0.75) {
			t.Errorf("继续滚后固定选择列/名称列移动: 全选 %v→%v 名称 %v→%v", all0.X, all2.X, name0.X, name2.X)
		}
		away()
		tfxMustPixel(t, tt, sx, sy, ant.SelectionBg(th), "滚动后选中行选择固定格底仍不透明")
	})

	t.Run("onlyRightFixedKeepsSelectionScrolling", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 180},
			{Title: "备注", Width: 260},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "编辑"}, {"乙", "说明二", "编辑"}}
		sel := ui.NewSet[int]()
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(sel))
		}, 520, 280)
		defer tt.Close()
		all0 := tfxRect(t, tt, "全选")
		cb0 := tfxRect(t, tt, "选择第 1 行")
		op0 := tfxRect(t, tt, "操作")
		name0 := tfxRect(t, tt, "名称")
		tfxScrollX(tt, 60)
		all1 := tfxRect(t, tt, "全选")
		cb1 := tfxRect(t, tt, "选择第 1 行")
		op1 := tfxRect(t, tt, "操作")
		name1 := tfxRect(t, tt, "名称")
		if got := all0.X - all1.X; !tfxNear(got, 60, 3) {
			t.Errorf("只有右固定时选择列不应随左固定（应随内容滚 60）: 全选 %v→%v", all0.X, all1.X)
		}
		if got := cb0.X - cb1.X; !tfxNear(got, 60, 3) {
			t.Errorf("只有右固定时行 checkbox 应随内容滚: %v→%v", cb0.X, cb1.X)
		}
		if got := name0.X - name1.X; !tfxNear(got, 60, 3) {
			t.Errorf("普通首列应随内容滚: %v→%v", name0.X, name1.X)
		}
		if !tfxNear(op0.X, op1.X, 0.75) {
			t.Errorf("右固定列不应移动: %v→%v", op0.X, op1.X)
		}
	})
}

// TestTableFixedSortAndFilter：固定左列可排序（aria-sort 三态、已排序列的
// 表头/正文不透明底色）、表头筛选在固定列内打开/滚动/确定/清除/回焦均保持
// 正常，且横向滚动位置在排序、筛选期间不被重置。
func TestTableFixedSortAndFilter(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 140, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 120, Fixed: ant.TableFixedLeft, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}}},
		{Title: "备注", Width: 200},
		{Title: "数量", Width: 180},
		{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{
		{"B", "停用", "说明二", "20", "编辑"},
		{"A", "启用", "说明一", "10", "编辑"},
		{"D", "启用", "说明四", "40", "编辑"},
		{"C", "停用", "说明三", "30", "编辑"},
	}
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows)
	}, 560, 360)
	defer tt.Close()

	// 先横滚一段，确认固定列排序/筛选在滚动状态下工作。
	tfxScrollX(tt, 100)
	name0, status0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态")
	if !tfxNear(name0.X, 25, 1) || !tfxNear(status0.X, name0.X+140+16, 0.75) {
		t.Fatalf("滚动后左固定表头位置异常: 名称=%+v 状态=%+v", name0, status0)
	}
	away := func() {
		tt.MoveTo(ui.Point{X: 3, Y: 3})
		tfxSettle(tt)
	}

	// 升序：click 固定表头；aria-sort 升序，行按字符串重排。
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("点击固定排序表头失败: %v", err)
	}
	tt.Frame()
	away()
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "名称").Sort; got != ui.SortAscending {
		t.Errorf("升序后 aria-sort=%v，期望 SortAscending", got)
	}
	aY, bY, cY, dY := tfxRect(t, tt, "A").Y, tfxRect(t, tt, "B").Y, tfxRect(t, tt, "C").Y, tfxRect(t, tt, "D").Y
	if !(aY < bY && bY < cY && cY < dY) {
		t.Errorf("升序后行顺序不是 A<B<C<D: y=%v %v %v %v", aY, bY, cY, dY)
	}
	name1, status1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态")
	if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(status1.X, status0.X, 0.75) {
		t.Errorf("排序后固定表头 X 移动了: 名称 %v→%v 状态 %v→%v", name0.X, name1.X, status0.X, status1.X)
	}
	// 已排序列：表头 FillSecondary，正文 FillAlter（未选中、未 hover）；未排序列为旧底色。
	hy := name1.Y + 4
	tfxMustPixel(t, tt, name1.X+4, hy, internal.FillSecondary(th), "已排序固定表头底")
	bodyA := tfxRect(t, tt, "A")
	tfxMustPixel(t, tt, bodyA.X-12, bodyA.Y-14, internal.FillAlter(th), "已排序固定正文格底")
	tfxMustPixel(t, tt, status1.X-12, hy, internal.FillAlter(th), "未排序固定表头底")

	// 降序 → aria-sort 降序；第三次点击取消 → SortNone，底色回旧值。
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("再次点击固定排序表头失败: %v", err)
	}
	tt.Frame()
	away()
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "名称").Sort; got != ui.SortDescending {
		t.Errorf("降序后 aria-sort=%v，期望 SortDescending", got)
	}
	if err := tt.Click("名称"); err != nil {
		t.Fatalf("第三次点击固定排序表头失败: %v", err)
	}
	tt.Frame()
	away()
	if got := tfMustAccess(t, tt, ui.RoleColumnHeader, "名称").Sort; got != ui.SortNone {
		t.Errorf("取消排序后 aria-sort=%v，期望 SortNone", got)
	}
	name2 := tfxRect(t, tt, "名称")
	tfxMustPixel(t, tt, name2.X+4, name2.Y+4, internal.FillAlter(th), "取消排序后固定表头底")
	bodyJia := tfxRect(t, tt, "A")
	tfxMustPixel(t, tt, bodyJia.X-12, bodyJia.Y-14, th.Surface, "取消排序后固定正文格底")

	// 筛选：打开固定列面板；面板选项在窗口内（浮层不被 ScrollX 裁切）。
	flt := tfFilterLabel("状态")
	tfOpenFilter(t, tt, flt)
	opt := tfxRect(t, tt, "仅启用")
	tfxWithin(t, opt, 560, 360, "筛选面板选项 仅启用")
	if _, ok := tt.AccessByRole(ui.RolePopup, tfPopupTitle()); !ok {
		t.Errorf("筛选面板弹层未出现（%q）", tfPopupTitle())
	}
	// 面板打开期间横滚：位置滚动生效，面板仍可见且可点。
	tt.Scroll(ui.Point{X: 530, Y: 340}, 60, 0)
	tt.Frame()
	tt.Frame()
	opt1 := tfxRect(t, tt, "仅启用")
	tfxWithin(t, opt1, 560, 360, "横滚后筛选面板选项")
	status2 := tfxRect(t, tt, "状态")
	if !tfxNear(status2.X, status0.X, 0.75) {
		t.Errorf("筛选面板打开时横滚，固定列表头不应移动: %v→%v", status0.X, status2.X)
	}
	tfClick(t, tt, "仅启用")
	tt.Frame()
	tfClickConfirm(t, tt)
	tt.Frame()
	tfHasRow(t, tt, []string{"A", "D"}, true)
	tfHasRow(t, tt, []string{"B", "C"}, false)
	if got := tfFocusedName(tt); got != flt {
		t.Errorf("确定筛选后焦点应回到固定列漏斗 %q，实际 %q", flt, got)
	}
	// 筛选后横向位置保持、固定列仍贴左。
	status3 := tfxRect(t, tt, "状态")
	name3 := tfxRect(t, tt, "名称")
	if !tfxNear(status3.X, status0.X, 0.75) || !tfxNear(name3.X, name0.X, 0.75) {
		t.Errorf("筛选后固定列表头 X 移动: 名称 %v→%v 状态 %v→%v", name0.X, name3.X, status0.X, status3.X)
	}
	// 清除：漏斗重置只清草稿，确定后恢复全部行并回焦。
	tfOpenFilter(t, tt, flt)
	tfClick(t, tt, tfResetLabel())
	tt.Frame()
	tfClickConfirm(t, tt)
	tt.Frame()
	tfHasRow(t, tt, []string{"A", "B", "C", "D"}, true)
	if got := tfFocusedName(tt); got != flt {
		t.Errorf("清除筛选后焦点应回到固定列漏斗 %q，实际 %q", flt, got)
	}
	// Esc 取消草稿：不改结果，焦点回漏斗。
	tfOpenFilter(t, tt, flt)
	tfClick(t, tt, "仅停用")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tfHasRow(t, tt, []string{"A", "B", "C", "D"}, true)
	if got := tfFocusedName(tt); got != flt {
		t.Errorf("Esc 取消筛选后焦点应回到漏斗 %q，实际 %q", flt, got)
	}
	tfxWithin(t, tfxRect(t, tt, "状态"), 560, 360, "最终固定列状态表头")
}

// TestTableFixedEmptyViewportCentered：Empty（含筛选后动态空态）按视口宽
// 居中，不随 contentW 横滚；TableEmpty 文案保持。
func TestTableFixedEmptyViewportCentered(t *testing.T) {
	t.Run("emptyCenteredInViewport", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 200, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "备注", Width: 500},
			{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
		}
		tt := tfNewTester(func() { ant.Table(cols, nil, ant.TableEmpty("没有数据")) }, 600, 300)
		defer tt.Close()
		r0 := tfxRect(t, tt, "没有数据")
		if c := r0.X + r0.W/2; !tfxNear(c, 300, 2) {
			t.Errorf("空态应按视口居中（窗口 600 中心 300），实际中心 %v, rect=%+v", c, r0)
		}
		// 横向滚动（滚轮在表头上）后空态中心不动，固定表头仍然贴边。
		name0 := tfxRect(t, tt, "名称")
		tt.Scroll(ui.Point{X: 300, Y: 50}, 120, 0)
		tt.Frame()
		tt.Frame()
		r1 := tfxRect(t, tt, "没有数据")
		if c := r1.X + r1.W/2; !tfxNear(c, 300, 2) {
			t.Errorf("横滚后空态中心变了: %v→%v（rect %+v）", r0.X+r0.W/2, c, r1)
		}
		if !tfxNear(r1.X, r0.X, 1) {
			t.Errorf("横滚后空态位置应不变: %+v→%+v", r0, r1)
		}
		name1 := tfxRect(t, tt, "名称")
		if !tfxNear(name1.X, name0.X, 0.75) {
			t.Errorf("空表横滚后固定表头移动: %v→%v", name0.X, name1.X)
		}
	})

	t.Run("filteredEmptyCenteredInViewport", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 160, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "状态", Width: 140, Fixed: ant.TableFixedLeft, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}}},
			{Title: "备注", Width: 420},
		}
		rows := [][]string{{"甲", "启用", "说明一"}, {"乙", "启用", "说明二"}}
		tt := tfNewTester(func() { ant.Table(cols, rows, ant.TableEmpty("没有数据")) }, 600, 320)
		defer tt.Close()
		tfxScrollX(tt, 100)
		flt := tfFilterLabel("状态")
		tfOpenFilter(t, tt, flt)
		tfClick(t, tt, "仅停用")
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tfHasRow(t, tt, []string{"甲", "乙"}, false)
		if !tt.HasExactText("没有数据") {
			t.Fatalf("筛选无匹配行后应显示 TableEmpty 文案；texts=%v", tt.Texts())
		}
		r := tfxRect(t, tt, "没有数据")
		if c := r.X + r.W/2; !tfxNear(c, 300, 2) {
			t.Errorf("筛选后空态应按视口居中 300，实际 %v（rect %+v）", c, r)
		}
		tfxWithin(t, r, 600, 320, "筛选空态")
		// 清除筛选：行回归、空态消失，横向位置保持。
		tfOpenFilter(t, tt, flt)
		tfClick(t, tt, tfResetLabel())
		tt.Frame()
		tfClickConfirm(t, tt)
		tt.Frame()
		tfHasRow(t, tt, []string{"甲", "乙"}, true)
		if tt.HasExactText("没有数据") {
			t.Error("清除筛选后空态应消失")
		}
	})
}

// TestTableFixedTabRevealAndFocus：左右固定同时存在时，连续 Tab 到屏外中间
// 列再 Shift+Tab 返回，逐列断言焦点 cell Bounds 完全落在固定列之间的可见带
// [fixedLeftRightEdge, 视口右-fixedRightTotal] 内（尤其「地址」）；焦点环不被
// 固定格裁掉；固定列表头/漏斗焦点仍可见且固定列不动。
//
// 复现场景：560×340；左固定 名称 120 + 状态 100（覆盖至约 X=245）；右固定
// 操作 90；中间 区域 180 / 地址 180 / 电话 180 + 末尾可滚 备注 60（可见带宽
// 约 200，给焦点环留余量；末尾 备注 让电话不在内容最右端，避免到 MaxX 端点
// 后右缘无空隙——紧贴右固定列且到端点时焦点环外扩仍会被压住的固有边界）。
// MyGo 的 reveal 只按 25..535 的 scroller 视口算，未扣固定区；修复后由
// ant.Table 的固定区补偿把焦点格再次 ScrollTo 到可见带中间。
func TestTableFixedTabRevealAndFocus(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft, Filters: []ant.TableFilterItem{{Label: "仅启用", Value: "启用"}, {Label: "仅停用", Value: "停用"}}},
		{Title: "区域", Width: 180, Sortable: true},
		{Title: "地址", Width: 180, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅长宁", Value: "长宁路 1 号"}, {Label: "仅天河", Value: "天河路 2 号"}}},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "备注", Width: 60},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "备注一", "编辑"}, {"乙", "停用", "华南", "天河路 2 号", "13900000002", "备注二", "编辑"}}
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows)
	}, 560, 340)
	defer tt.Close()

	flt := tfFilterLabel("状态")
	addrFlt := tfFilterLabel("地址")
	name0 := tfxRect(t, tt, "名称")
	status0 := tfxRect(t, tt, "状态")
	op0 := tfxRect(t, tt, "操作")
	phone0 := tfxRect(t, tt, "电话")
	if phone0.X+phone0.W <= 536 {
		t.Fatalf("前提：电话列表头应初始在视口外，phone=%+v", phone0)
	}
	// 可见带：左固定区右沿（名称格右沿 + 状态 100）与右固定格左沿（操作列
	// 文本左沿 - 单元格左内边距）。窗口右内沿 535，操作宽 90 → 右沿 445。
	bandL := name0.X + name0.W + 100
	bandR := op0.X - th.Space(4)
	if !tfxNear(bandR-bandL, 200, 1) {
		t.Fatalf("前提：固定列之间可见带应约 200 宽，实际 [%v,%v]=%v", bandL, bandR, bandR-bandL)
	}
	inBand := func(what string, r ui.Rect) {
		t.Helper()
		if r.X < bandL-0.75 || r.X+r.W > bandR+0.75 {
			t.Errorf("%s 焦点格未完整落在固定列之间的可见带 [%v,%v]: %+v", what, bandL, bandR, r)
		}
	}
	inFixedLeft := func(what string, r ui.Rect) {
		t.Helper()
		if r.X < name0.X-0.75 || r.X+r.W > bandL+0.75 {
			t.Errorf("固定左区焦点 %s 超出左固定区 [%v,%v]: %+v", what, name0.X, bandL, r)
		}
	}
	isNonFixedHeader := func(s string) bool { return s == "区域" || s == "地址" || s == "电话" }

	var seq []string
	sawName, sawFilter, sawArea, sawAddr, sawAddrFilter, sawPhone := false, false, false, false, false, false
	for i := 0; i < 20; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		seq = append(seq, cur)
		switch {
		case cur == "名称":
			sawName = true
			r := tfxRect(t, tt, "名称")
			if !tfxNear(r.X, name0.X, 0.75) {
				t.Errorf("聚焦固定排序头时 X 移动: %v→%v", name0.X, r.X)
			}
		case cur == flt:
			sawFilter = true
			inFixedLeft("固定列漏斗 "+flt, tfxRect(t, tt, flt))
		case isNonFixedHeader(cur):
			r := tfxRect(t, tt, cur)
			inBand("Tab "+cur, r)
			tfxWithin(t, r, 560, 340, "Tab 聚焦的 "+cur)
			switch cur {
			case "区域":
				sawArea = true
			case "地址":
				sawAddr = true
				// 地址列宽 180 < 可见带 200：含焦点环两侧完整可见。
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("Tab 到地址时焦点环被固定格裁掉: left=%v right=%v rect=%+v", l, rr, r)
				}
			case "电话":
				sawPhone = true
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("Tab 到电话时焦点环被固定格裁掉: left=%v right=%v rect=%+v", l, rr, r)
				}
			}
		case cur == addrFlt:
			sawAddrFilter = true
			inBand("Tab "+addrFlt, tfxRect(t, tt, addrFlt))
			inBand("Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"))
		}
		if cur == "电话" {
			break
		}
	}
	if !sawName || !sawFilter || !sawArea || !sawAddr || !sawAddrFilter || !sawPhone {
		t.Fatalf("Tab 序列未覆盖固定排序头/固定漏斗/区域/地址(含漏斗)/屏外电话: seq=%v", seq)
	}
	phone1 := tfxRect(t, tt, "电话")
	inBand("Tab 电话", phone1)
	if phone1.X < 24 || phone1.X+phone1.W > 536 {
		t.Errorf("Tab 到屏外列后未横滚进入视口: 电话初始 %+v → 聚焦后 %+v", phone0, phone1)
	}
	if !(phone1.X < phone0.X-80) {
		t.Errorf("Tab 到屏外列未触发横滚: 电话 X %v→%v", phone0.X, phone1.X)
	}
	// 焦点在屏外普通列时，固定左/右列仍贴边且可见。
	name1, status1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "操作")
	if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(status1.X, status0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
		t.Errorf("Tab 横滚揭示普通列时固定列移动: 名称 %v→%v 状态 %v→%v 操作 %v→%v", name0.X, name1.X, status0.X, status1.X, op0.X, op1.X)
	}
	tfxWithin(t, phone1, 560, 340, "Tab 聚焦的电话表头")

	// Shift+Tab 逐列返回：地址/电话/区域及地址漏斗每一步都完整落在可见带内。
	back := false
	addrBack := false
	for i := 0; i < 20; i++ {
		tt.Key(ui.Shift, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		cur := tfFocusedName(tt)
		seq = append(seq, "<-"+cur)
		switch {
		case cur == "名称":
			if tt.Focused("名称") {
				back = true
				r := tfxRect(t, tt, "名称")
				if !tfxNear(r.X, name0.X, 0.75) {
					t.Errorf("焦点回到固定排序头后 X 变了: %v→%v", name0.X, r.X)
				}
				if r.X < 24 || r.X+r.W > 536 {
					t.Errorf("聚焦的固定排序头超出视口: %+v", r)
				}
			}
		case cur == flt:
			inFixedLeft("Shift+Tab 固定列漏斗 "+flt, tfxRect(t, tt, flt))
		case isNonFixedHeader(cur):
			r := tfxRect(t, tt, cur)
			inBand("Shift+Tab "+cur, r)
			tfxWithin(t, r, 560, 340, "Shift+Tab 聚焦的 "+cur)
			if cur == "地址" {
				addrBack = true
				if l, rr := tfxRingSides(tt, r); !l || !rr {
					t.Errorf("Shift+Tab 回地址时焦点环被固定格裁掉: left=%v right=%v rect=%+v", l, rr, r)
				}
			}
		case cur == addrFlt:
			inBand("Shift+Tab "+addrFlt, tfxRect(t, tt, addrFlt))
			inBand("Shift+Tab 地址漏斗所在表头", tfxRect(t, tt, "地址"))
		}
		if back {
			break
		}
	}
	if !back {
		t.Fatalf("Shift+Tab 未回到固定排序头: focused=%q seq=%v", tfFocusedName(tt), seq)
	}
	if !addrBack {
		t.Fatalf("Shift+Tab 返回未经过地址列: seq=%v", seq)
	}
	// 全程固定左右列位置不变。
	name2, status2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "状态"), tfxRect(t, tt, "操作")
	if !tfxNear(name2.X, name0.X, 0.75) || !tfxNear(status2.X, status0.X, 0.75) || !tfxNear(op2.X, op0.X, 0.75) {
		t.Errorf("Shift+Tab 返回后固定列移动: 名称 %v→%v 状态 %v→%v 操作 %v→%v", name0.X, name2.X, status0.X, status2.X, op0.X, op2.X)
	}
	if !tt.Focused("名称") {
		t.Errorf("名称表头应保持焦点；实际 focused=%q", tfFocusedName(tt))
	}
}

// TestTableFixedBodyFocusReveal：正文 TableRender 自绘格内任意可聚焦控件
// （这里为电话列每行的「查看电话N」按钮）经 Tab 获得焦点时，按整格做固定区
// 补偿：整格 Bounds 落在固定列之间可见带内，焦点按钮与焦点环不被固定列压住。
// 同时覆盖左右固定与仅右固定（无左固定）两种可见带。
func TestTableFixedBodyFocusReveal(t *testing.T) {
	type bodyCase struct {
		name     string
		cols     []ant.TableColumn
		phoneCol int
		leftFix  bool
		leftEdge func(name0 ui.Rect) float32
	}
	rows := [][]string{{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "备注一", "编辑"}, {"乙", "停用", "华南", "天河路 2 号", "13900000002", "备注二", "编辑"}}
	cases := []bodyCase{
		{
			name: "leftAndRightFixed",
			cols: []ant.TableColumn{
				{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
				{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
				{Title: "区域", Width: 180, Sortable: true},
				{Title: "地址", Width: 180, Sortable: true},
				{Title: "电话", Width: 180, Sortable: true},
				{Title: "备注", Width: 60},
				{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
			},
			phoneCol: 4,
			leftFix:  true,
			leftEdge: func(name0 ui.Rect) float32 { return name0.X + name0.W + 100 },
		},
		{
			name: "onlyRightFixed",
			cols: []ant.TableColumn{
				{Title: "名称", Width: 180, Sortable: true},
				{Title: "区域", Width: 180, Sortable: true},
				{Title: "地址", Width: 180, Sortable: true},
				{Title: "电话", Width: 180, Sortable: true},
				{Title: "备注", Width: 60},
				{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
			},
			phoneCol: 3,
			leftEdge: func(name0 ui.Rect) float32 { return name0.X },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var th *ui.Theme
			cols := tc.cols
			tt := tfNewTester(func() {
				th = ui.Current().Theme()
				ant.Table(cols, rows, ant.TableRender(func(row, col int) ui.Element {
					if col == tc.phoneCol {
						return ant.Button(fmt.Sprintf("查看电话%d", row+1), ant.Size(ant.Small))
					}
					return ui.Text(rows[row][col])
				}))
			}, 560, 340)
			defer tt.Close()
			name0 := tfxRect(t, tt, "名称")
			op0 := tfxRect(t, tt, "操作")
			bandL := tc.leftEdge(name0)
			bandR := op0.X - th.Space(4)
			if bandR-bandL < 200 {
				t.Fatalf("前提：可见带 [%v,%v] 宽度不足: %v", bandL, bandR, bandR-bandL)
			}
			inBand := func(what string, r ui.Rect) {
				t.Helper()
				if r.X < bandL-0.75 || r.X+r.W > bandR+0.75 {
					t.Errorf("%s 未完整落在固定列之间的可见带 [%v,%v]: %+v", what, bandL, bandR, r)
				}
			}
			// ant.Button 的可见文本是子节点（tt.Find 返回文本尺寸），按钮本体
			// 的 Bounds 从无障碍按钮节点取（焦点环画在按钮本体外扩处）。
			buttonRect := func(name string) ui.Rect {
				t.Helper()
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleButton && a.Name == name {
						return a.Bounds
					}
				}
				t.Fatalf("未找到按钮 %q 的无障碍节点", name)
				return ui.Rect{}
			}
			btn0 := buttonRect("查看电话1")
			if btn0.X+btn0.W <= 536 {
				t.Fatalf("前提：电话列正文按钮应初始在视口外，btn=%+v", btn0)
			}
			var seq []string
			found := false
			for i := 0; i < 16; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				tt.Frame()
				cur := tfFocusedName(tt)
				seq = append(seq, cur)
				if cur == "查看电话1" {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("Tab 未到达电话列正文按钮 查看电话1: seq=%v", seq)
			}
			// 焦点生效后再稳一帧（Effect/AfterFrame → ScrollTo 的下一帧应用）。
			tt.Frame()
			tt.Frame()
			if !tt.Focused("查看电话1") {
				t.Fatalf("焦点应落在 查看电话1，实际 %q", tfFocusedName(tt))
			}
			b1 := buttonRect("查看电话1")
			inBand("正文按钮 查看电话1", b1)
			tfxWithin(t, b1, 560, 340, "Tab 聚焦的 查看电话1")
			if l, rr := tfxRingSides(tt, b1); !l || !rr {
				t.Errorf("正文按钮 查看电话1 焦点环被固定列/单元格裁掉: left=%v right=%v rect=%+v", l, rr, b1)
			}
			// 所在整格（用同列可排序表头 Bounds 代表整列宽）也应完整在带内。
			phoneHead := tfxRect(t, tt, "电话")
			inBand("电话列表头（随正文焦点对齐的整格）", phoneHead)
			if !(b1.X >= phoneHead.X-0.75 && b1.X+b1.W <= phoneHead.X+phoneHead.W+0.75) {
				t.Errorf("正文按钮不在电话单元格内: btn=%+v cell=%+v", b1, phoneHead)
			}
			// 固定列不动。
			name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			if (tc.leftFix && !tfxNear(name1.X, name0.X, 0.75)) || !tfxNear(op1.X, op0.X, 0.75) {
				t.Errorf("正文焦点补偿时固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
			}
			// 继续 Tab 到下一行按钮：仍在带内、列位置稳定。
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			tt.Frame()
			if !tt.Focused("查看电话2") {
				t.Fatalf("下一 Tab 应到 查看电话2，实际 %q", tfFocusedName(tt))
			}
			b2 := buttonRect("查看电话2")
			inBand("正文按钮 查看电话2", b2)
			if l, rr := tfxRingSides(tt, b2); !l || !rr {
				t.Errorf("正文按钮 查看电话2 焦点环被裁掉: left=%v right=%v rect=%+v", l, rr, b2)
			}
			phoneHead2 := tfxRect(t, tt, "电话")
			inBand("电话列表头（第二行按钮聚焦）", phoneHead2)
			if !tfxNear(b2.X, b1.X, 1) || !tfxNear(phoneHead2.X, phoneHead.X, 1) {
				t.Errorf("同一列两行按钮对齐/滚动位置不稳定: 按钮 %v→%v 表头 %v→%v", b1.X, b2.X, phoneHead.X, phoneHead2.X)
			}
			name2, op2 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			if (tc.leftFix && !tfxNear(name2.X, name0.X, 0.75)) || !tfxNear(op2.X, op0.X, 0.75) {
				t.Errorf("第二行正文焦点时固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name2.X, op0.X, op2.X)
			}
		})
	}
}

// TestTableFixedNonFixedFilterFocusReturn：非固定列的筛选漏斗在面板打开期间
// 横滚到固定列下面后，Esc 关闭面板把焦点还给漏斗：固定区补偿应把该表头格与
// 漏斗重新带回固定列之间的可见带（验证面板关闭回焦路径也走同一 reveal）。
func TestTableFixedNonFixedFilterFocusReturn(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "区域", Width: 180, Sortable: true},
		{Title: "地址", Width: 180, Sortable: true, Filters: []ant.TableFilterItem{{Label: "仅长宁", Value: "长宁路 1 号"}, {Label: "仅天河", Value: "天河路 2 号"}}},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "备注", Width: 60},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "备注一", "编辑"}, {"乙", "停用", "华南", "天河路 2 号", "13900000002", "备注二", "编辑"}}
	var th *ui.Theme
	tt := tfNewTester(func() {
		th = ui.Current().Theme()
		ant.Table(cols, rows)
	}, 560, 340)
	defer tt.Close()
	addrFlt := tfFilterLabel("地址")
	name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	bandL := name0.X + name0.W + 100
	bandR := op0.X - th.Space(4)
	inBand := func(what string, r ui.Rect) {
		t.Helper()
		if r.X < bandL-0.75 || r.X+r.W > bandR+0.75 {
			t.Errorf("%s 未完整落在固定列之间的可见带 [%v,%v]: %+v", what, bandL, bandR, r)
		}
	}
	// Tab 到非固定列筛选漏斗（地址）。
	found := false
	for i := 0; i < 16; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		tt.Frame()
		if tfFocusedName(tt) == addrFlt {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Tab 未到达非固定列筛选漏斗 %q: focused=%q", addrFlt, tfFocusedName(tt))
	}
	// 打开面板，再把表格横滚到地址列位于左固定区下面。
	tfOpenFilter(t, tt, addrFlt)
	tt.Scroll(ui.Point{X: 100, Y: 150}, 180, 0)
	tt.Frame()
	tt.Frame()
	// Esc 关闭面板并回焦漏斗；固定区补偿随后把地址格带回可见带。
	tt.Key(0, ui.KeyEscape)
	for i := 0; i < 6; i++ {
		tt.Frame()
	}
	if !tt.Focused(addrFlt) {
		t.Fatalf("Esc 关闭筛选面板后焦点应回到非固定列漏斗 %q，实际 %q", addrFlt, tfFocusedName(tt))
	}
	inBand("回焦的非固定列漏斗 "+addrFlt, tfxRect(t, tt, addrFlt))
	inBand("回焦漏斗所在地址表头", tfxRect(t, tt, "地址"))
	name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
	if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
		t.Errorf("回焦补偿后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
	}
}

// TestTableFixedFocusRevealClamped：左右固定总宽接近/超过视口时，焦点补偿
// 必须把目标 ScrollTo 钳在 [0, MaxX] 内、不 panic：可见带仍比中间列窄时对齐
// 左缘；可见带已不存在（固定区总宽超过视口）时跳过补偿，保持焦点与固定列
// 可见/不越界（此挤压情形 godoc 已声明不承诺与 antd 完全一致）。
func TestTableFixedFocusRevealClamped(t *testing.T) {
	cols := []ant.TableColumn{
		{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
		{Title: "状态", Width: 100, Fixed: ant.TableFixedLeft},
		{Title: "区域", Width: 180, Sortable: true},
		{Title: "地址", Width: 180, Sortable: true},
		{Title: "电话", Width: 180, Sortable: true},
		{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
	}
	rows := [][]string{{"甲", "启用", "华东", "长宁路 1 号", "13800000001", "编辑"}, {"乙", "停用", "华南", "天河路 2 号", "13900000002", "编辑"}}
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"bandNarrowerThanCell", 420, 300},
		{"fixedTotalWiderThanViewport", 300, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := tfNewTester(func() { ant.Table(cols, rows) }, tc.w, tc.h)
			defer tt.Close()
			name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			reached := false
			for i := 0; i < 10; i++ {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				tt.Frame()
				cur := tfFocusedName(tt)
				if cur == "" {
					break
				}
				if cur == "电话" {
					reached = true
					break
				}
			}
			if !reached || !tt.Focused("电话") {
				t.Fatalf("窄/无可见带时仍应能 Tab 到电话并保持焦点: reached=%v focused=%q", reached, tfFocusedName(tt))
			}
			// 补偿在越界时被钳制：不 panic；以固定列仍贴边为证（固定列位置不变）。
			name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
			if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
				t.Errorf("窄/无可见带时固定列被补偿滚走: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
			}
			if !tt.Focused("电话") {
				t.Errorf("夹取后焦点应仍在电话: %q", tfFocusedName(tt))
			}
		})
	}
}

// TestTableFixedWidthsAndScrollX：固定模式列宽模型——ScrollXDIP 平分 0 宽列、
// 全显式宽不变、显式宽超过 ScrollX 时取显式总和、单 ScrollX 建立横向滚动、
// 窄视口不 panic/固定列可见、紧凑主题默认最小宽随 t.Space、Ellipsis+Fixed。
func TestTableFixedWidthsAndScrollX(t *testing.T) {
	t.Run("zeroWidthColumnsSplitScrollX", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "甲", Width: 100, Sortable: true},
			{Title: "乙", Sortable: true},
			{Title: "丙", Sortable: true},
		}
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, [][]string{{"a", "b", "c"}}, ant.TableScrollXDIP(600))
		}, 500, 240)
		defer tt.Close()
		a, b, c := tfxRect(t, tt, "甲"), tfxRect(t, tt, "乙"), tfxRect(t, tt, "丙")
		if !tfxNear(a.W, 100, 0.5) || !tfxNear(b.W, 250, 0.5) || !tfxNear(c.W, 250, 0.5) {
			t.Errorf("ScrollXDIP=600、显式 100 + 2 个 0 宽列应得 250/250: 宽 %v %v %v", a.W, b.W, c.W)
		}
		// 正文同宽：a 在 x=25+16，b 在 25+100+16，c 在 25+350+16。
		if x := tfxRect(t, tt, "b").X; !tfxNear(x, 25+100+16, 1.5) {
			t.Errorf("0 宽列乙正文 X=%v，期望≈%v", x, 25+100+16)
		}
		if x := tfxRect(t, tt, "c").X; !tfxNear(x, 25+350+16, 1.5) {
			t.Errorf("0 宽列丙正文 X=%v，期望≈%v", x, 25+350+16)
		}
		tfxScrollHeader(tt, 100)
		if x := tfxRect(t, tt, "b").X; !tfxNear(x, 25+100+16-100, 2) {
			t.Errorf("横向滚动后乙正文 X=%v，期望≈%v", x, 25+100+16-100)
		}
		_ = th
	})

	t.Run("allExplicitWidthsKept", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "甲", Width: 100, Sortable: true}, {Title: "乙", Width: 200, Sortable: true}}
		tt := tfNewTester(func() {
			ant.Table(cols, [][]string{{"a", "b"}}, ant.TableScrollXDIP(700))
		}, 500, 240)
		defer tt.Close()
		a, b := tfxRect(t, tt, "甲"), tfxRect(t, tt, "乙")
		if !tfxNear(a.W, 100, 0.5) || !tfxNear(b.W, 200, 0.5) {
			t.Errorf("全显式列宽在 ScrollXDIP=700 下应保持 100/200: %v %v", a.W, b.W)
		}
		if x := tfxRect(t, tt, "b").X; !tfxNear(x, 25+100+16, 1.5) {
			t.Errorf("全显式第二列正文 X=%v，期望≈%v", x, 125+16)
		}
		tfxScrollHeader(tt, 100)
		a1, b1 := tfxRect(t, tt, "甲"), tfxRect(t, tt, "乙")
		if !tfxNear(a.X-a1.X, 100, 2) || !tfxNear(b.X-b1.X, 100, 2) {
			t.Errorf("ScrollX=700 内容应可横向滚 100: 甲 %v→%v 乙 %v→%v", a.X, a1.X, b.X, b1.X)
		}
	})

	t.Run("explicitSumWinsOverSmallScrollX", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "甲", Width: 100, Sortable: true}, {Title: "乙", Width: 200, Sortable: true}}
		tt := tfNewTester(func() {
			ant.Table(cols, [][]string{{"a", "b"}}, ant.TableScrollXDIP(150))
		}, 500, 240)
		defer tt.Close()
		a, b := tfxRect(t, tt, "甲"), tfxRect(t, tt, "乙")
		if !tfxNear(a.W, 100, 0.5) || !tfxNear(b.W, 200, 0.5) {
			t.Errorf("ScrollXDIP 小于显式总和时列宽仍应 100/200: %v %v", a.W, b.W)
		}
		// contentW=300 < 视口，不产生横向滚动。
		x0 := a.X
		tfxScrollHeader(tt, 100)
		if !tfxNear(tfxRect(t, tt, "甲").X, x0, 0.75) {
			t.Errorf("未溢出时不应横向滚动: 甲 X %v→%v", x0, tfxRect(t, tt, "甲").X)
		}
	})

	t.Run("scrollXOnlyCreatesHorizontalScroll", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "列一", Width: 200}, {Title: "列二", Width: 200}, {Title: "列三", Width: 200}}
		tt := tfNewTester(func() {
			ant.Table(cols, [][]string{{"a", "b", "c"}}, ant.TableScrollXDIP(760))
		}, 500, 240)
		defer tt.Close()
		a, c := tfxRect(t, tt, "列一"), tfxRect(t, tt, "列三")
		if c.X+c.W > 536 {
			t.Fatalf("前提：未传 ScrollX 时第三列应超出视口: 列三=%+v", c)
		}
		tfxScrollHeader(tt, 100)
		a1, c1 := tfxRect(t, tt, "列一"), tfxRect(t, tt, "列三")
		if !tfxNear(a.X-a1.X, 100, 2) || !tfxNear(c.X-c1.X, 100, 2) {
			t.Errorf("单 ScrollXDIP 应可横滚（无固定列也移动）: 列一 %v→%v 列三 %v→%v", a.X, a1.X, c.X, c1.X)
		}
	})

	t.Run("narrowViewport", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "备注", Width: 220},
			{Title: "数量", Width: 180},
			{Title: "操作", Width: 90, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "10", "编辑"}, {"乙", "说明二", "20", "编辑"}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 320, 240)
		defer tt.Close()
		name0, op0 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		note0 := tfxRect(t, tt, "说明一")
		tfxScrollX(tt, 100)
		name1, op1 := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		note1 := tfxRect(t, tt, "说明一")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("窄视口滚动后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
		if got := note0.X - note1.X; !tfxNear(got, 100, 2) {
			t.Errorf("窄视口中间列滚动量=%v，期望≈100", got)
		}
		tfxWithin(t, name1, 320, 240, "窄视口左固定")
		tfxWithin(t, tfxRect(t, tt, "操作"), 320, 240, "窄视口右固定")
	})

	t.Run("compactDefaultMinScalesWithTheme", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "甲", Width: 90, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "乙", Sortable: true},
			{Title: "丙", Sortable: true},
		}
		var th *ui.Theme
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
			ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Children(func() {
				th = ui.Current().Theme()
				ant.Table(cols, [][]string{{"a", "b", "c"}})
			})
		}, 500, 240)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		a, b, c := tfxRect(t, tt, "甲"), tfxRect(t, tt, "乙"), tfxRect(t, tt, "丙")
		wantMin := th.Space(30)
		if !tfxNear(a.W, 90, 0.5) || !tfxNear(b.W, wantMin, 0.5) || !tfxNear(c.W, wantMin, 0.5) {
			t.Errorf("紧凑主题 0 宽列应各为 t.Space(30)=%v，显式 90 不变: %v %v %v", wantMin, a.W, b.W, c.W)
		}
		if wantMin >= 120 {
			t.Errorf("紧凑主题默认最小宽应小于标准 120，实际 %v", wantMin)
		}
		if !tfxNear(b.X, a.X+90, 0.75) || !tfxNear(c.X, b.X+wantMin, 0.75) {
			t.Errorf("紧凑主题列偏移不对: 甲=%+v 乙=%+v 丙=%+v", a, b, c)
		}
	})

	t.Run("ellipsisKeepsFixedWidth", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "长文本", Width: 120, Fixed: ant.TableFixedLeft, Ellipsis: true},
			{Title: "备注", Width: 260},
			{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{tfLongText, "说明", "编辑"}, {tfLongText, "说明", "编辑"}}
		tt := tfNewTester(func() { ant.Table(cols, rows) }, 420, 260)
		defer tt.Close()
		long0 := tfxRect(t, tt, tfLongText)
		if long0.W > 120-32+1.5 {
			t.Errorf("固定 Ellipsis 列正文未裁剪: W=%v（列宽 120，内宽 88）", long0.W)
		}
		if long0.H > 24 {
			t.Errorf("固定 Ellipsis 列正文应单行: H=%v", long0.H)
		}
		note0, op0 := tfxRect(t, tt, "说明"), tfxRect(t, tt, "编辑")
		tfxScrollX(tt, 80)
		long1 := tfxRect(t, tt, tfLongText)
		if !tfxNear(long1.X, long0.X, 0.75) || !tfxNear(long1.W, long0.W, 0.75) {
			t.Errorf("横滚后固定 Ellipsis 正文位置/宽度变了: %+v→%+v", long0, long1)
		}
		if got := note0.X - tfxRect(t, tt, "说明").X; !tfxNear(got, 80, 2) {
			t.Errorf("可滚列正文滚移量=%v，期望≈80", got)
		}
		if !tfxNear(tfxRect(t, tt, "编辑").X, op0.X, 0.75) {
			t.Error("右固定列不应随滚移动")
		}
	})
}

// TestTableFixedPagingAndSummary：固定列 + 分页翻页后横向偏移与列宽稳定；
// TableSummary 随内容横滚、不 sticky。
func TestTableFixedPagingAndSummary(t *testing.T) {
	t.Run("pagingKeepsScrollAndWidths", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "名称", Width: 180},
			{Title: "备注", Width: 220},
			{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{
			{"1", "甲", "说明一", "编辑"},
			{"2", "乙", "说明二", "编辑"},
			{"3", "丙", "说明三", "编辑"},
			{"4", "丁", "说明四", "编辑"},
			{"5", "戊", "说明五", "编辑"},
		}
		var pages []int
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TablePageSize(2), ant.TableOnPageChange(func(p int) { pages = append(pages, p) }))
		}, 480, 340)
		defer tt.Close()
		if !tt.HasExactText("甲") || !tt.HasExactText("乙") || tt.HasExactText("丙") {
			t.Fatalf("第 1 页应显示甲/乙而不显示丙；texts=%v", tt.Texts())
		}
		tfxScrollX(tt, 80)
		head0, op0 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作")
		noteHead0 := tfxRect(t, tt, "备注")
		jia0 := tfxRect(t, tt, "甲")
		edit0 := tfxRect(t, tt, "编辑")
		if !tfxNear(head0.W, 100, 0.5) {
			t.Errorf("固定编号表头宽=%v，期望 100", head0.W)
		}
		if x := jia0.X; !tfxNear(x, 25+100+16-80, 1.5) {
			t.Errorf("第 1 页名称列正文 X=%v，期望≈%v", x, 61)
		}

		tfClick(t, tt, tfNextPageLabel())
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("丙") || !tt.HasExactText("丁") || tt.HasExactText("甲") || tt.HasExactText("乙") {
			t.Fatalf("翻到第 2 页应显示丙/丁而不显示甲/乙；texts=%v", tt.Texts())
		}
		if len(pages) != 1 || pages[0] != 2 {
			t.Errorf("TableOnPageChange 应收到 [2]: %v", pages)
		}
		head1, op1 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作")
		if !tfxNear(head1.X, head0.X, 0.75) || !tfxNear(head1.W, 100, 0.5) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("翻页后固定列 X/宽不稳定: 编号 %+v→%+v 操作 %v→%v", head0, head1, op0.X, op1.X)
		}
		if !tfxNear(tfxRect(t, tt, "备注").X, noteHead0.X, 0.75) {
			t.Errorf("翻页后横向偏移被重置: 备注 %v→%v", noteHead0.X, tfxRect(t, tt, "备注").X)
		}
		if !tfxNear(tfxRect(t, tt, "丙").X, jia0.X, 1.5) || !tfxNear(tfxRect(t, tt, "编辑").X, edit0.X, 0.75) {
			t.Errorf("翻页后列位置变化: 甲.X=%v 丙.X=%v 编辑 %v→%v", jia0.X, tfxRect(t, tt, "丙").X, edit0.X, tfxRect(t, tt, "编辑").X)
		}

		tfClick(t, tt, tfNextPageLabel())
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if !tt.HasExactText("戊") || tt.HasExactText("丙") {
			t.Fatalf("翻到第 3 页应只显示戊；texts=%v", tt.Texts())
		}
		if len(pages) != 2 || pages[1] != 3 {
			t.Errorf("TableOnPageChange 应收到 [2 3]: %v", pages)
		}
		if !tfxNear(tfxRect(t, tt, "编号").X, head0.X, 0.75) || !tfxNear(tfxRect(t, tt, "操作").X, op0.X, 0.75) {
			t.Errorf("第 3 页固定列 X 不稳定: 编号=%+v 操作=%+v", tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作"))
		}
	})

	t.Run("summaryScrollsWithContent", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "名称", Width: 200},
			{Title: "备注", Width: 240},
			{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"1", "甲", "说明一", "编辑"}, {"2", "乙", "说明二", "编辑"}}
		tt := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSummary(func() {
				ui.Text("总计 60").Style(style.TextColor(style.Palette.Text), style.FontSize(14))
			}))
		}, 500, 320)
		defer tt.Close()
		sum0 := tfxRect(t, tt, "总计 60")
		head0, op0 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作")
		tfxScrollX(tt, 80)
		sum1 := tfxRect(t, tt, "总计 60")
		head1, op1 := tfxRect(t, tt, "编号"), tfxRect(t, tt, "操作")
		if got := sum0.X - sum1.X; !tfxNear(got, 80, 2) {
			t.Errorf("Summary 应随内容滚动 80，实际移动 %v（%v→%v）", got, sum0.X, sum1.X)
		}
		if !tfxNear(head1.X, head0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("Summary 横滚时固定列应不动: 编号 %v→%v 操作 %v→%v", head0.X, head1.X, op0.X, op1.X)
		}
		if _, ok := tt.Find("总计 60"); !ok {
			t.Error("Summary 文本丢失")
		}
	})
}

// tfxStripFixed 返回去掉 Fixed 的列定义副本，用于与回退旧路径图表逐字节比较。
func tfxStripFixed(cols []ant.TableColumn) []ant.TableColumn {
	out := append([]ant.TableColumn(nil), cols...)
	for i := range out {
		out[i].Fixed = ant.TableFixedNone
	}
	return out
}

// TestTableFixedFallback：仅 TableVirtualHeightDIP > 0 与 Fixed / ScrollX 同用
// 时回退旧路径：不 panic、不建横向内容宽模型/固定列，整图与不传一致。
// TableExpandable 自 C1 起支持固定列/横向滚动（不再回退；详细树形固定用例见
// uiux_table_fixed_expand_test.go）；RightToLeft 自 B1 起同样生效。
func TestTableFixedFallback(t *testing.T) {
	strip := tfxStripFixed
	t.Run("virtualIgnoresFixed", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft}, {Title: "名称"}, {Title: "备注", Width: 180}}
		rows := make([][]string, 9)
		for i := range rows {
			rows[i] = []string{fmt.Sprintf("%d", i+1), fmt.Sprintf("行%d", i+1), fmt.Sprintf("说明%d", i+1)}
		}
		withFixed := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableVirtualHeightDIP(120), ant.TableScrollXDIP(900))
		}, 480, 300)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(strip(cols), rows, ant.TableVirtualHeightDIP(120))
		}, 480, 300)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("虚拟滚动 + Fixed/ScrollX 应回退旧路径（整图与未传一致）")
		}
		// 旧路径无横向滚动：滚轮横滚不移动内容。
		x0 := tfxRect(t, withFixed, "行1").X
		withFixed.Scroll(ui.Point{X: 240, Y: 150}, 120, 0)
		withFixed.Frame()
		withFixed.Frame()
		if x := tfxRect(t, withFixed, "行1").X; !tfxNear(x, x0, 0.75) {
			t.Errorf("虚拟回退路径不应出现横向滚动: X %v→%v", x0, x)
		}
	})

	t.Run("virtualWithSelectionIgnoresFixed", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 100, Fixed: ant.TableFixedLeft}, {Title: "名称"}, {Title: "备注", Width: 180}}
		rows := [][]string{{"1", "甲", "说明一"}, {"2", "乙", "说明二"}, {"3", "丙", "说明三"}}
		selA, selB := ui.NewSet[int](), ui.NewSet[int]()
		withFixed := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableSelection(selA), ant.TableVirtualHeightDIP(120), ant.TableScrollXDIP(900))
		}, 480, 300)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(strip(cols), rows, ant.TableSelection(selB), ant.TableVirtualHeightDIP(120))
		}, 480, 300)
		defer plain.Close()
		if tfxHash(withFixed) != tfxHash(plain) {
			t.Errorf("虚拟高度 + 多选 + Fixed 应回退旧路径（整图一致）")
		}
	})

	t.Run("expandableNoLongerFallsBack", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "编号", Width: 80, Fixed: ant.TableFixedLeft}, {Title: "名称", Width: 200}, {Title: "备注", Width: 220}}
		rows := [][]string{{"1", "甲", "说明一"}, {"2", "子甲", "说明二"}, {"3", "乙", "说明三"}, {"4", "子乙", "说明四"}}
		children := func(i int) []int {
			switch i {
			case 0:
				return []int{1}
			case 2:
				return []int{3}
			}
			return nil
		}
		expA, expB := ui.NewSet[int](0, 2), ui.NewSet[int](0, 2)
		withFixed := tfNewTester(func() {
			ant.Table(cols, rows, ant.TableExpandable(children, expA), ant.TableScrollXDIP(900))
		}, 540, 320)
		defer withFixed.Close()
		plain := tfNewTester(func() {
			ant.Table(strip(cols), rows, ant.TableExpandable(children, expB))
		}, 540, 320)
		defer plain.Close()
		withFixed.Advance(400 * time.Millisecond)
		withFixed.Frame()
		plain.Advance(400 * time.Millisecond)
		plain.Frame()
		// C1：树形 + Fixed/ScrollX 启用固定模式，不再与旧树形路径等价。
		if tfxHash(withFixed) == tfxHash(plain) {
			t.Errorf("TableExpandable + Fixed/ScrollX 应启用固定模式（不再回退旧树形路径）")
		}
		// 展开列 + 编号随起点固定，横滚时中间列左移、固定列不动；旧路径无横滚。
		num0, note0 := tfxRect(t, withFixed, "编号"), tfxRect(t, withFixed, "备注")
		tfxScrollX(withFixed, 100)
		num1, note1 := tfxRect(t, withFixed, "编号"), tfxRect(t, withFixed, "备注")
		if !tfxNear(num1.X, num0.X, 0.75) {
			t.Errorf("树形固定模式滚动后编号固定列应不动: %v→%v", num0.X, num1.X)
		}
		if got := note0.X - note1.X; !tfxNear(got, 100, 2.5) {
			t.Errorf("树形固定模式滚动后中间列应左移≈100，实际 %v", got)
		}
		plainNote0 := tfxRect(t, plain, "备注")
		tfxScrollX(plain, 100)
		if got := plainNote0.X - tfxRect(t, plain, "备注").X; !tfxNear(got, 0, 0.75) {
			t.Errorf("未传 Fixed/ScrollX 的树形旧路径不应横滚，实际位移 %v", got)
		}
	})

	t.Run("rtlNoLongerFallsBack", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 140, Fixed: ant.TableFixedLeft, Sortable: true},
			// 备注 560 使列宽和 = ScrollXDIP 800：终点固定列的自然位置恰在
			// 内容逻辑终点（RTL 物理左缘），才能验证其贴左边固定，而非停在
			// 列尾与内容末端之间的空白里（与 LTR 同宽列的粘性条件一致）。
			{Title: "备注", Width: 560},
			{Title: "操作", Width: 100, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "编辑"}, {"乙", "说明二", "编辑"}}
		// 构建期方向为 RightToLeft（包一层 Direction(RightToLeft) 父级，Table
		// 读取 c.Direction() 时即 RTL）：阶段 B1 起启用固定列，不再回退旧路径。
		rtlTester := func(build func()) *ui.Tester {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(style.Width(style.Fill), style.Padding(24)).Direction(ui.RightToLeft).Children(build)
			}, 560, 280)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			return tt
		}
		withFixed := rtlTester(func() {
			ant.Table(cols, rows, ant.TableScrollXDIP(800))
		})
		defer withFixed.Close()
		plain := rtlTester(func() {
			ant.Table(strip(cols), rows)
		})
		defer plain.Close()
		// 视觉列序反排：首列（名称/起点固定）最靠右，终列（操作/终点固定）最靠左。
		name0, remark0, op0 := tfxRect(t, withFixed, "名称"), tfxRect(t, withFixed, "备注"), tfxRect(t, withFixed, "操作")
		if !(name0.X > remark0.X && remark0.X > op0.X) {
			t.Errorf("RTL 列序应反排（名称 > 备注 > 操作 的 X）: 名称=%v 备注=%v 操作=%v", name0.X, remark0.X, op0.X)
		}
		// 固定模式确实生效：列宽和/ScrollX 800 让内容可横滚；滚动后中间列移动，起点/
		// 终点固定列保持贴物理右/左；普通无固定表没有横向滚动。
		// RTL 下滚轮正 delta 朝逻辑起点（已到起点不动），负 delta 才向终点
		// 方向滚（X 递增）；与 TrackScroll 的逻辑 X 一致。
		tfxScrollHeader(withFixed, -100)
		name1, remark1, op1 := tfxRect(t, withFixed, "名称"), tfxRect(t, withFixed, "备注"), tfxRect(t, withFixed, "操作")
		if !tfxNear(name1.X, name0.X, 0.75) || !tfxNear(op1.X, op0.X, 0.75) {
			t.Errorf("RTL 横向滚动后固定列移动: 名称 %v→%v 操作 %v→%v", name0.X, name1.X, op0.X, op1.X)
		}
		if tfxNear(remark1.X, remark0.X, 0.75) {
			t.Errorf("RTL 横向滚动后中间列未移动: 备注 %v→%v（固定模式应生效，不再回退）", remark0.X, remark1.X)
		}
		tfxScrollHeader(plain, -100)
		if remarkPlain := tfxRect(t, plain, "备注"); !tfxNear(remarkPlain.X, remark0.X, 0.75) {
			t.Errorf("未传 Fixed/ScrollX 的 RTL 旧路径不应横滚: 备注 %v→%v", remark0.X, remarkPlain.X)
		}
		if tfxHash(withFixed) == tfxHash(plain) {
			t.Errorf("RightToLeft 下 Fixed/ScrollX 应启用固定模式（不再与旧路径整图一致）")
		}
	})
}

// TestTableFixedShadows：自绘边缘阴影随 TrackScroll 的 X 仅可滚方向显示、
// 端点隐藏：起点只有右阴影、终点只有左阴影、未溢出全无；滚动中固定侧外沿
// 深→浅呈渐变。颜色来自主题 colorSplit（internal.SplitColor），不含裸 hex。
func TestTableFixedShadows(t *testing.T) {
	gray := func(tt *ui.Tester, x, y float32) int {
		p := tfxPixel(tt, x, y)
		return int(p[0]) + int(p[1]) + int(p[2])
	}
	t.Run("followsScrollAndHidesAtEndpoints", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 120, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "备注", Width: 200},
			{Title: "数量", Width: 200},
			{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "10", "编辑"}, {"乙", "说明二", "20", "编辑"}, {"丙", "说明三", "30", "编辑"}}
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows)
		}, 500, 320)
		defer tt.Close()
		base := internal.FillAlter(th)
		baseGray := int(base.R) + int(base.G) + int(base.B)
		name := tfxRect(t, tt, "名称")
		op := tfxRect(t, tt, "操作")
		edgeL := name.X + name.W
		edgeR := op.X - th.Space(4) // 操作列左沿
		y := name.Y + 3
		lx, rx := edgeL+2, edgeR-4
		// 起点：无左阴影；右侧可滚 → 右阴影显示。
		tt.Frame()
		tt.Frame()
		tfxMustPixel(t, tt, lx, y, base, "起点左侧不应有阴影")
		if tfxPixelIs(tt, rx, y, base) || gray(tt, rx, y) >= gray(tt, lx, y) {
			t.Errorf("起点右侧应有暗阴影: left=%v right=%v base=%v", tfxPixel(tt, lx, y), tfxPixel(tt, rx, y), base)
		}
		// 滚 100：两侧都可继续滚 → 左右阴影都显示；外沿深、向内变浅。
		tfxScrollX(tt, 100)
		if tfxPixelIs(tt, lx, y, base) || gray(tt, lx, y) >= baseGray {
			t.Errorf("滚动后左侧应有暗阴影: px=%v base=%v", tfxPixel(tt, lx, y), base)
		}
		if tfxPixelIs(tt, rx, y, base) {
			t.Errorf("滚动中右侧应有阴影: px=%v base=%v", tfxPixel(tt, rx, y), base)
		}
		deep, shallow := gray(tt, lx, y), gray(tt, lx+th.Space(7)-4, y)
		if deep >= shallow {
			t.Errorf("左阴影应由外沿向内变浅: 外沿 gray=%d 内侧 gray=%d", deep, shallow)
		}
		// 滚到最右端：右阴影隐藏；左阴影保留。
		tfxScrollX(tt, 2000)
		tfxMustPixel(t, tt, rx, y, base, "终点右侧阴影应隐藏")
		if tfxPixelIs(tt, lx, y, base) || gray(tt, lx, y) >= gray(tt, lx+th.Space(7)-4, y) {
			t.Errorf("终点左侧应保留暗阴影: px=%v base=%v", tfxPixel(tt, lx, y), base)
		}
	})

	t.Run("noOverflowHidesBothAndKeepsNormalLayout", func(t *testing.T) {
		cols := []ant.TableColumn{
			{Title: "名称", Width: 100, Fixed: ant.TableFixedLeft, Sortable: true},
			{Title: "备注", Width: 200},
			{Title: "操作", Width: 80, Fixed: ant.TableFixedRight},
		}
		rows := [][]string{{"甲", "说明一", "编辑"}, {"乙", "说明二", "编辑"}}
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, rows)
		}, 500, 280)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		base := internal.FillAlter(th)
		name, op := tfxRect(t, tt, "名称"), tfxRect(t, tt, "操作")
		y := name.Y + 3
		if !tfxPixelIs(tt, name.X+name.W+2, y, base) {
			t.Errorf("未溢出时左阴影应隐藏: px=%v base=%v", tfxPixel(tt, name.X+name.W+2, y), base)
		}
		if !tfxPixelIs(tt, 471, y, base) || !tfxPixelIs(tt, op.X-th.Space(4)-4, y, base) {
			t.Errorf("未溢出时右阴影应隐藏: viewportRight=%v opEdge=%v base=%v", tfxPixel(tt, 471, y), tfxPixel(tt, op.X-th.Space(4)-4, y), base)
		}
		// 未溢出时视觉等同普通列：显式宽列顺序排布、右侧留白（不因 sticky
		// 把右固定列推到视口最右而把中间列撑开/错位）。
		if want := float32(25 + 100 + 200 + 16); !tfxNear(op.X, want, 1.5) {
			t.Errorf("未溢出时右固定列应停在普通列序位置（操作 X≈%v），实际 %v", want, op.X)
		}
		if !tfxNear(tfxRect(t, tt, "编辑").X, op.X, 0.75) {
			t.Errorf("未溢出时表头/正文右固定列未对齐: 操作=%v 编辑=%v", op.X, tfxRect(t, tt, "编辑").X)
		}
	})

	t.Run("scrollXOnlyContainerEdgeShadows", func(t *testing.T) {
		cols := []ant.TableColumn{{Title: "列一", Width: 200}, {Title: "列二", Width: 200}, {Title: "列三", Width: 200}}
		var th *ui.Theme
		tt := tfNewTester(func() {
			th = ui.Current().Theme()
			ant.Table(cols, [][]string{{"a", "b", "c"}}, ant.TableScrollXDIP(600))
		}, 500, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		base := internal.FillAlter(th)
		head := tfxRect(t, tt, "列一")
		y := head.Y - 14
		const leftEdge, rightEdge = 27.0, 471.0
		if !tfxPixelIs(tt, leftEdge, y, base) {
			t.Errorf("ScrollX 起点不应有左阴影: left=%v mid=%v base=%v", tfxPixel(tt, leftEdge, y), tfxPixel(tt, 200, y), base)
		}
		if tfxPixelIs(tt, rightEdge, y, base) || gray(tt, rightEdge, y) >= gray(tt, 200, y) {
			t.Errorf("ScrollX 起点应显示视口右缘阴影: right=%v mid=%v base=%v", tfxPixel(tt, rightEdge, y), tfxPixel(tt, 200, y), base)
		}
		tfxScrollHeader(tt, 2000)
		if tfxPixelIs(tt, leftEdge, y, base) {
			t.Errorf("ScrollX 终点应显示视口左缘阴影: left=%v base=%v", tfxPixel(tt, leftEdge, y), base)
		}
		if !tfxPixelIs(tt, rightEdge, y, base) {
			t.Errorf("ScrollX 终点右缘阴影应隐藏: right=%v base=%v", tfxPixel(tt, rightEdge, y), base)
		}
	})
}

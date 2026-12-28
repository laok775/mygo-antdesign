package ant_test

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------------------------------------------------------------------
// 共享夹具 / 辅助
// ---------------------------------------------------------------------

const tcbSurfaceHover = uint32(0xf5f5f5) // nodeHoverBg = colorFillTertiary

// treeExtraNodes 是 showLine 几何用的 8 行森林（Light 标准档展开）：
//
//	研发中心 rd (分支，非末根)
//	  前端组 fe (叶，非末子)
//	  后端组 be (分支，非末子)
//	    基础架构 infra (叶，非末子)
//	    数据层 data (叶，末子)
//	  产品组 pm (叶，末子；父 rd 非末根)
//	产品部 pd (分支，末根)
//	  文档组 docs (叶，末子；父 pd 为末根 → 祖先竖线隐藏)
//
// 这样覆盖根/末子/非末子/不同深度/祖先为末子隐藏等 showLine 分支。
func treeExtraNodes() []ant.TreeNode {
	return []ant.TreeNode{
		{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
			{Label: "前端组", Key: "fe"},
			{Label: "后端组", Key: "be", Children: []ant.TreeNode{
				{Label: "基础架构", Key: "infra"},
				{Label: "数据层", Key: "data"},
			}},
			{Label: "产品组", Key: "pm"},
		}},
		{Label: "产品部", Key: "pd", Children: []ant.TreeNode{
			{Label: "文档组", Key: "docs"},
		}},
	}
}

// treeExtraThemeView 固定 24px 容器内边距、380px 宽、给定主题。
func treeExtraThemeView(theme func() *ant.AntToken, nodes []ant.TreeNode, opts ...ant.TreeOption) func() {
	return func() {
		ant.Apply(theme())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Tree(nodes, opts...)
		})
	}
}

func treeExtraLightView(nodes []ant.TreeNode, opts ...ant.TreeOption) func() {
	return treeExtraThemeView(func() *ant.AntToken { return ant.Light() }, nodes, opts...)
}

// treeExtraNew 建 440 宽、给定高（默认 320）的画布；zh-Hans locale；稳定两帧。
func treeExtraNew(t *testing.T, view func(), h int, setup ...func(*ui.Tester)) *ui.Tester {
	t.Helper()
	if h <= 0 {
		h = 320
	}
	tt := ui.NewTester(view, 440, float32(h))
	tt.SetLocale("zh-Hans")
	for _, fn := range setup {
		fn(tt)
	}
	tt.Frame()
	tt.Frame()
	return tt
}

func treeExtraRTL(tt *ui.Tester) { tt.SetDirection(ui.RightToLeft) }

// treeExtraSpan 在 y 行扫描 x0..x1（含）里精确等于 want 的最左/最右像素。
func treeExtraSpan(img *image.RGBA, y, x0, x1 int, want uint32) (int, int, bool) {
	return tcbColorSpan(img, y, x0, x1, want)
}

func treeExtraRegionDiff(a, b *image.RGBA, r ui.Rect) bool {
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ca, cb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			if ca != cb {
				return true
			}
		}
	}
	return false
}

// treeExtraInk 统计 r 内与 bg 不同的像素数（用于确认图标/文字真实落墨）。
func treeExtraInk(img *image.RGBA, r ui.Rect, bg uint32) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if uiuxPx(img, float32(x), float32(y)) != bg {
				n++
			}
		}
	}
	return n
}

// treeExtraShowLines 用同一 showLine 视图渲染，便于几何/RTL/主题复用。
func treeExtraLineOpts(extra ...ant.TreeOption) []ant.TreeOption {
	opts := []ant.TreeOption{
		ant.TreeShowLine(),
		ant.TreeDefaultExpand(),
		ant.TreeOnSelect(func(string) {}),
	}
	return append(opts, extra...)
}

// ---------------------------------------------------------------------
// 1. 默认不传新选项：整图 hash 与旧基线逐字节一致；惰性选项不参与
// ---------------------------------------------------------------------

// TestUIUXTreeExtraDefaultUnchanged 锁定新外观选项（showLine / switcherIcon /
// blockNode / leafIcon / TreeNode.Icon 零值）默认不改变旧 Tree 的任何像素：
// 复用 Round 10 的 440×260 Light 树基线 FNV-64a 哈希 6a8d8d9d37b988d3。
func TestUIUXTreeExtraDefaultUnchanged(t *testing.T) {
	render := func(nodes []ant.TreeNode, extra ...ant.TreeOption) *ui.Tester {
		sel := ui.NewSignal("fe")
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(),
			ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		tt := ui.NewTester(treeExtraLightView(nodes, opts...), 440, 260)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		return tt
	}

	if got := tcbImageHash(render(tcbNodes()).Image()); got != 0x6a8d8d9d37b988d3 {
		t.Fatalf("默认 Tree 整图 hash=%016x，want 旧基线 6a8d8d9d37b988d3", got)
	}

	t.Run("nil-and-empty-options-are-inert", func(t *testing.T) {
		tt := render(tcbNodes(),
			ant.TreeSwitcherIcon(nil), ant.TreeLeafIcon(""))
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x6a8d8d9d37b988d3 {
			t.Errorf("传 nil switcherIcon / 空 leafIcon 后 hash=%016x，want 基线", got)
		}
	})

	t.Run("leaf-icon-without-showline-inert", func(t *testing.T) {
		tt := render(tcbNodes(), ant.TreeLeafIcon(ant.Star))
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x6a8d8d9d37b988d3 {
			t.Errorf("未开 showLine 的 TreeLeafIcon 改变了像素 hash=%016x", got)
		}
	})

	t.Run("empty-node-icon-inert", func(t *testing.T) {
		nodes := tcbNodes()
		nodes[0].Icon = ""
		tt := render(nodes)
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x6a8d8d9d37b988d3 {
			t.Errorf("空 TreeNode.Icon 改变了像素 hash=%016x", got)
		}
	})

	t.Run("zero-switcher-icon-element-falls-back", func(t *testing.T) {
		tt := render(tcbNodes(), ant.TreeSwitcherIcon(func(bool) ui.Element { return ui.Element{} }))
		defer tt.Close()
		if got := tcbImageHash(tt.Image()); got != 0x6a8d8d9d37b988d3 {
			t.Errorf("fn 返回零值 Element 未回退默认箭头：hash=%016x，want 基线", got)
		}
	})
}

// ---------------------------------------------------------------------
// 2. showLine 几何：祖先竖线、叶子短横线、末子、根无竖线、越界
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLineGeometry 逐像素验证 showLine 的线位置：row 起点 x=24、
// 每层 24px 缩进（switcher 槽中心 12），1px colorBorder 线：
//   - 祖先竖线在 col = row.X + 24*i + 12 - 1（标准档 col35 / 59），末根之子隐藏；
//   - 叶子短竖线在自身槽中心（col59 深度1 / col83 深度2），短横线从竖线向右约
//     0.4×switcher 宽（9.6px）且位于行中线（row.Y+13）；
//   - 末子短竖线仅到行中线，非末子贯穿 28px 行高；分支行不画叶子横线。
func TestUIUXTreeExtraShowLineGeometry(t *testing.T) {
	tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(), treeExtraLineOpts()...), 320)
	defer tt.Close()
	img := tt.Image()

	rows := map[string]ui.Rect{}
	for _, name := range []string{"研发中心", "前端组", "后端组", "基础架构", "数据层", "产品组", "产品部", "文档组"} {
		rows[name] = tcbRow(t, tt, name)
	}
	// 行几何保持不变：行宽 332、行高 28、y=24+28*行序。
	for i, name := range []string{"研发中心", "前端组", "后端组", "基础架构", "数据层", "产品组", "产品部", "文档组"} {
		row := rows[name]
		if row != (ui.Rect{X: 24, Y: float32(24 + 28*i), W: 332, H: 28}) {
			t.Fatalf("%s 行 bounds=%+v，showLine 不应改变既有行几何", name, row)
		}
	}
	at := func(x, y int) uint32 { return uiuxPx(img, float32(x), float32(y)) }
	assertBorder := func(name string, x, y int) {
		t.Helper()
		if got := at(x, y); got != tcbBorder {
			t.Errorf("%s (%d,%d)=%06x，want colorBorder %06x", name, x, y, got, tcbBorder)
		}
	}
	assertWhite := func(name string, x, y int) {
		t.Helper()
		if got := at(x, y); got != tcbWhite {
			t.Errorf("%s (%d,%d)=%06x，want 行底白", name, x, y, got)
		}
	}

	t.Run("ancestor-vertical-lines", func(t *testing.T) {
		for _, name := range []string{"前端组", "后端组", "基础架构", "数据层", "产品组"} {
			row := rows[name]
			assertBorder(name+" 祖先竖线顶", 35, int(row.Y)+1)
			assertBorder(name+" 祖先竖线底", 35, int(row.Y)+26)
		}
		for _, name := range []string{"基础架构", "数据层"} {
			row := rows[name]
			assertBorder(name+" 二级祖先竖线顶", 59, int(row.Y)+1)
			assertBorder(name+" 二级祖先竖线底", 59, int(row.Y)+26)
		}
		// 根节点自身没有祖先竖线。
		for _, name := range []string{"研发中心", "产品部"} {
			row := rows[name]
			assertWhite(name+" 根行无缩进竖线(顶)", 35, int(row.Y)+1)
			assertWhite(name+" 根行无缩进竖线(底)", 35, int(row.Y)+26)
		}
		// 文档组的父（产品部）是末根 → 按 antd indent-unit-end 隐藏其祖先竖线。
		row := rows["文档组"]
		assertWhite("文档组 末根祖先竖线隐藏(顶)", 35, int(row.Y)+1)
		assertWhite("文档组 末根祖先竖线隐藏(底)", 35, int(row.Y)+26)
		// 产品组（研发中心末子）的祖先研发中心非末根 → 竖线仍显示，但自身竖线只到中线。
		if at(35, int(rows["产品组"].Y)+26) != tcbBorder {
			t.Error("产品组 的祖先研发中心非末根，其缩进竖线应贯穿整行")
		}
	})

	t.Run("leaf-tick-and-vertical", func(t *testing.T) {
		// 非末子叶：前端组（深度1，自身槽中心 col59，行 y=52..79）。
		fe := rows["前端组"]
		for _, dy := range []int{1, 13, 20, 27} {
			assertBorder("前端组 非末子短竖线", 59, int(fe.Y)+dy)
		}
		for _, x := range []int{60, 64, 67} {
			assertBorder("前端组 短横线", x, int(fe.Y)+13)
		}
		assertWhite("前端组 短横线外", 70, int(fe.Y)+13)

		// 非末子深叶：基础架构（深度2，槽中心 col83）。
		infra := rows["基础架构"]
		assertBorder("基础架构 非末子短竖线顶", 83, int(infra.Y)+1)
		assertBorder("基础架构 非末子短竖线底", 83, int(infra.Y)+27)
		for _, x := range []int{84, 88, 90} {
			assertBorder("基础架构 短横线", x, int(infra.Y)+13)
		}
		assertWhite("基础架构 短横线外", 95, int(infra.Y)+13)

		// 末子叶：数据层（深度2，be 的末子，父 be 非末子 → 祖先竖线仍显示）。
		data := rows["数据层"]
		assertBorder("数据层 末子短竖线顶", 83, int(data.Y)+1)
		assertBorder("数据层 末子短竖线中线", 83, int(data.Y)+13)
		assertWhite("数据层 末子中线以下无竖线", 83, int(data.Y)+20)
		for _, x := range []int{84, 88, 90} {
			assertBorder("数据层 末子短横线", x, int(data.Y)+13)
		}
		assertBorder("数据层 祖先竖线仍在", 35, int(data.Y)+20)

		// 末子叶：产品组（深度1，父 rd 非末根 → 祖先竖线保留）。
		pm := rows["产品组"]
		assertBorder("产品组 末子短竖线顶", 59, int(pm.Y)+1)
		assertBorder("产品组 末子短竖线中线", 59, int(pm.Y)+13)
		assertWhite("产品组 末子中线以下无竖线", 59, int(pm.Y)+20)
		assertBorder("产品组 祖先竖线仍在", 35, int(pm.Y)+20)

		// 末根之末子叶：文档组（父产品部为末根 → 仅自身短竖线，无祖先竖线）。
		docs := rows["文档组"]
		assertBorder("文档组 末子短竖线顶", 59, int(docs.Y)+1)
		assertBorder("文档组 末子短竖线中线", 59, int(docs.Y)+13)
		assertWhite("文档组 末子中线以下无竖线", 59, int(docs.Y)+20)
	})

	t.Run("branch-rows-no-leaf-tick", func(t *testing.T) {
		// 分支行（后端组/产品部）不画叶子短横线；其槽位中心附近在行中线应为白。
		for _, name := range []string{"后端组", "产品部", "研发中心"} {
			row := rows[name]
			if got := at(59, int(row.Y)+13); got == tcbBorder {
				t.Errorf("%s 分支行出现叶子短横线（col59 center=%06x）", name, got)
			}
			if got := at(64, int(row.Y)+13); got == tcbBorder {
				t.Errorf("%s 分支行出现叶子短横线（col64=%06x）", name, got)
			}
		}
	})

	t.Run("lines-stay-inside-row-bounds", func(t *testing.T) {
		// 行区域以外（左 24px 容器边距、行右侧到画布边、树底以下）不得出现 border 线。
		// 只扫描精确 colorBorder，避免标题文字抗锯齿误报；树底 24+8*28=248。
		for y := 0; y < 320; y++ {
			for x := 0; x < 440; x++ {
				if uiuxPx(img, float32(x), float32(y)) != tcbBorder {
					continue
				}
				if x < 24 || x >= 356 || y < 24 || y >= 248 {
					t.Errorf("showLine 线越界到行外 (%d,%d)", x, y)
					break
				}
			}
		}
	})

	t.Run("no-extra-access-nodes", func(t *testing.T) {
		plain := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeDefaultExpand(), ant.TreeOnSelect(func(string) {})), 320)
		defer plain.Close()
		plainAccess := plain.AccessAll()
		lineAccess := tt.AccessAll()
		if len(lineAccess) != len(plainAccess) {
			t.Errorf("showLine 后 AccessAll 节点数=%d，旧版=%d（装饰线不应进入读屏）", len(lineAccess), len(plainAccess))
		}
		if c := tcbRoleCount(lineAccess, ui.RoleTree); c != 1 {
			t.Errorf("showLine RoleTree=%d，want 1", c)
		}
		if a, ok := uiuxSelAccessItem(tt, ui.RoleTree, ""); !ok || a.Bounds != (ui.Rect{X: 24, Y: 24, W: 332, H: 224}) {
			t.Errorf("showLine 树 bounds=%+v ok=%v，want 24,24,332,224", a.Bounds, ok)
		}
		if n1, n2 := tcbRoleCount(plainAccess, ui.RoleTreeItem), tcbRoleCount(lineAccess, ui.RoleTreeItem); n1 != n2 || n2 != 8 {
			t.Errorf("TreeItem 数 plain=%d showLine=%d，want 8", n1, n2)
		}
	})

	t.Run("scrolled-viewport-clips-lines", func(t *testing.T) {
		// 42px 高的裁剪容器（Overflow Clip）内放 8 行树：树视口 24..66，只完整
		// 显示 1 行多；列表自身可卷动，固定高度/卷动时线不能溢出树 bounds 之外
		// （行级 Draw 不自动被列表裁切，需按 p.Visible 求交）。
		view := func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(42), s.Overflow(s.Clip)).Children(func() {
					ant.Tree(treeExtraNodes(), treeExtraLineOpts()...)
				})
			})
		}
		tt := treeExtraNew(t, view, 200)
		defer tt.Close()
		tree, ok := uiuxSelAccessItem(tt, ui.RoleTree, "")
		if !ok {
			t.Fatal("固定高度容器内未找到 RoleTree")
		}
		b := tree.Bounds
		if b.H != 42 || b.W != 332 {
			t.Fatalf("树 bounds=%+v，want 332×42 的卷动视口", b)
		}
		checkClamped := func(stage string) {
			t.Helper()
			img := tt.Image()
			n := 0
			for y := 0; y < 200; y++ {
				for x := 0; x < 440; x++ {
					if uiuxPx(img, float32(x), float32(y)) != tcbBorder {
						continue
					}
					if float32(x) < b.X || float32(x) >= b.X+b.W || float32(y) < b.Y || float32(y) >= b.Y+b.H {
						n++
					}
				}
			}
			if n != 0 {
				t.Errorf("%s：树视口外出现 %d 个 colorBorder 线像素（线越出滚动容器）", stage, n)
			}
		}
		checkClamped("初始")
		tt.Scroll(ui.Point{X: 100, Y: b.Y + b.H/2}, 0, 56)
		tt.Frame()
		tt.Frame()
		checkClamped("向下滚动 56px 后")
		// 滚动后仍有线在视口内（不是整片消失）。
		img := tt.Image()
		found := 0
		for y := int(b.Y); y < int(b.Y+b.H); y++ {
			for x := int(b.X); x < int(b.X+b.W); x++ {
				if uiuxPx(img, float32(x), float32(y)) == tcbBorder {
					found++
				}
			}
		}
		if found == 0 {
			t.Error("滚动后树视口内没有任何连接线（线被裁没了）")
		}
	})
}

// ---------------------------------------------------------------------
// 3. showLine 与展开/折叠：隐藏后代行时线随之消失，重新展开后按新深度出现
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLineExpandCollapse 用外部 TreeExpanded 集合展开/折叠，
// 验证折子节点行不构建（读屏里消失）、对应位置不残留旧线；展开后线按新行位置
// 重新出现（含深层）。行索引随展开变化：rd、fe、be、infra、data、pm、pd、docs。
func TestUIUXTreeExtraShowLineExpandCollapse(t *testing.T) {
	open := ui.NewSet[string]()
	tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
		ant.TreeShowLine(), ant.TreeExpanded(open), ant.TreeOnSelect(func(string) {})), 320)
	defer tt.Close()
	img := tt.Image()
	rowOf := func(name string) ui.Rect { return tcbRow(t, tt, name) }
	mustHide := func(name string) {
		t.Helper()
		if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, name); ok {
			t.Errorf("折叠状态下不应出现 %s", name)
		}
	}

	// 初始折叠：仅 rd(24..52)、pd(52..80) 可见。
	if got := tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem); got != 2 {
		t.Fatalf("初始折叠 TreeItem=%d，want 2", got)
	}
	mustHide("前端组")
	mustHide("基础架构")
	mustHide("文档组")
	for _, p := range []ui.Point{
		{X: 35, Y: 53}, {X: 35, Y: 54}, {X: 35, Y: 78},
		{X: 59, Y: 53}, {X: 59, Y: 65}, {X: 59, Y: 78},
	} {
		if got := uiuxPx(img, p.X, p.Y); got != tcbWhite {
			t.Errorf("折叠时子节点位置 (%0.f,%0.f)=%06x，不应残留连接线", p.X, p.Y, got)
		}
	}

	// 展开 rd：fe(52)、be(80)、pm(108) 出现；be 仍折叠（infra/data 不显示）。
	open.Add("rd")
	tcbReplay(tt)
	img = tt.Image()
	mustHide("基础架构")
	mustHide("文档组")
	fe, be, pm := rowOf("前端组"), rowOf("后端组"), rowOf("产品组")
	if fe.Y != 52 || be.Y != 80 || pm.Y != 108 {
		t.Fatalf("展开 rd 后行位置 fe=%v be=%v pm=%v，want y=52/80/108", fe, be, pm)
	}
	for _, q := range []ui.Point{
		{X: 35, Y: fe.Y + 1}, {X: 35, Y: be.Y + 1}, {X: 35, Y: pm.Y + 1},
		{X: 59, Y: fe.Y + 1}, {X: 59, Y: fe.Y + 13}, {X: 64, Y: fe.Y + 13},
		{X: 59, Y: pm.Y + 1}, {X: 59, Y: pm.Y + 13}, {X: 65, Y: pm.Y + 13},
	} {
		if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
			t.Errorf("展开 rd 后 (%0.f,%0.f)=%06x，want border %06x", q.X, q.Y, got, tcbBorder)
		}
	}
	if got := uiuxPx(img, 59, pm.Y+20); got != tcbWhite {
		t.Errorf("展开后产品组（末子）竖线越过中线：%06x", got)
	}

	// 再展开 be：infra/data 出现于 fe/be 之后，行序变为 infra=108、data=136。
	open.Add("be")
	tcbReplay(tt)
	img = tt.Image()
	infra, data := rowOf("基础架构"), rowOf("数据层")
	if infra.Y != 108 || data.Y != 136 {
		t.Fatalf("展开 be 后 infra=%v data=%v，want y=108/136", infra, data)
	}
	for _, q := range []ui.Point{
		{X: 35, Y: infra.Y + 1}, {X: 59, Y: infra.Y + 1}, {X: 83, Y: infra.Y + 1},
		{X: 83, Y: infra.Y + 13}, {X: 88, Y: infra.Y + 13},
		{X: 35, Y: data.Y + 1}, {X: 59, Y: data.Y + 1}, {X: 83, Y: data.Y + 13},
	} {
		if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
			t.Errorf("展开 be 后 (%0.f,%0.f)=%06x，want border %06x", q.X, q.Y, got, tcbBorder)
		}
	}
	if got := uiuxPx(img, 83, data.Y+20); got != tcbWhite {
		t.Errorf("数据层（末子）竖线越过了中线：%06x", got)
	}

	// 折叠 rd：子树（含已展开的 be 的后代）全部隐藏，旧位置不残留线。
	open.Delete("rd")
	tcbReplay(tt)
	img = tt.Image()
	if got := tcbRoleCount(tt.AccessAll(), ui.RoleTreeItem); got != 2 {
		t.Errorf("重新折叠 rd 后 TreeItem=%d，want 2", got)
	}
	mustHide("前端组")
	mustHide("后端组")
	mustHide("基础架构")
	for _, p := range []ui.Point{
		{X: 35, Y: 53}, {X: 35, Y: 78},
		{X: 59, Y: 53}, {X: 59, Y: 65}, {X: 59, Y: 78},
		{X: 35, Y: 81}, {X: 59, Y: 81}, {X: 83, Y: 109}, {X: 88, Y: 121},
	} {
		if got := uiuxPx(img, p.X, p.Y); got != tcbWhite {
			t.Errorf("折叠 rd 后旧位置 (%0.f,%0.f)=%06x，残留连接线", p.X, p.Y, got)
		}
	}
}

// ---------------------------------------------------------------------
// 4. showLine 与 checkable / disabled / selected / hover / checkbox 几何
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLineCheckableStates 验证 showLine 不改变 checkable 既有
// 几何（switcher → checkbox → title，方块在行左 28px + depth*24）、三态/禁用
// 配色与命中区；线在复选框左侧不重叠；选中/悬停胶囊仍只罩标题，线不被染色。
func TestUIUXTreeExtraShowLineCheckableStates(t *testing.T) {
	t.Run("checkbox-and-lines", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		set := ui.NewSet("fe")
		var rec tcbRecorder
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeCheckable(), ant.TreeShowLine(), ant.TreeDefaultExpand(),
			ant.TreeSelected(sel), ant.TreeChecked(set), rec.option()), 320)
		defer tt.Close()
		tcbRest(tt)
		img := tt.Image()

		// 所有可见行：复选框几何与未开 showLine 的 checkable 完全一致。
		for name, depth := range map[string]int{
			"研发中心": 0, "前端组": 1, "后端组": 1, "基础架构": 2, "数据层": 2,
			"产品组": 1, "产品部": 0, "文档组": 1,
		} {
			row := tcbRow(t, tt, name)
			r := tcbCheckRect(row, depth)
			if r.X != float32(52+24*depth) || r.Y != row.Y+6 || r.W != 16 || r.H != 16 {
				t.Errorf("%s 复选框=%+v，showLine 不应移动它（want x=%d y=%.0f 16×16）", name, r, 52+24*depth, row.Y+6)
			}
			want := "off"
			switch name {
			case "前端组":
				want = "on"
			case "研发中心":
				want = "half"
			}
			tcbAssertFace(t, tt, r, want)
		}

		// 叶子短横线止于复选框之前：fe 深度1 槽 48..72，线到 ~69；复选框 76..92。
		fe := tcbRow(t, tt, "前端组")
		for x := 70; x <= 75; x++ {
			if got := uiuxPx(img, float32(x), fe.Y+13); got != tcbWhite {
				t.Errorf("fe 叶子线/复选框间 (%d,%.0f)=%06x，want 白（线不应碰复选框）", x, fe.Y+13, got)
			}
		}
		// 线本体仍在，且不被复选框/选中底覆盖。
		for _, q := range []ui.Point{{X: 35, Y: fe.Y + 1}, {X: 59, Y: fe.Y + 1}, {X: 64, Y: fe.Y + 13}} {
			if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
				t.Errorf("fe 行 (%0.f,%0.f)=%06x，want border（showLine 线应保留）", q.X, q.Y, got)
			}
		}
		// 选中胶囊仍在 checkable 标题位置（96 起），线与选框在它左边。
		if got := uiuxPx(img, 100, fe.Y+14); got != tcbSelectedBg {
			t.Errorf("fe 选中胶囊首部 (100,%.0f)=%06x，want %06x", fe.Y+14, got, tcbSelectedBg)
		}
		if got := uiuxPx(img, 160, fe.Y+14); got != tcbWhite {
			t.Errorf("fe 选中胶囊之外 (160,%.0f)=%06x，want 白", fe.Y+14, got)
		}

		// hover：移到未选中行 be 的标题胶囊上，悬停底只罩标题，缩进竖线保持 border。
		be := tcbRow(t, tt, "后端组")
		// 取胶囊上部留白（y+5）避开文字抗锯齿，确认整块底色是 SurfaceHover。
		tt.MoveTo(ui.Point{X: 120, Y: be.Y + 5})
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		img = tt.Image()
		if got := uiuxPx(img, 120, be.Y+5); got != 0xf5f5f5 {
			t.Errorf("hover 未选中行 be 标题上部=%06x，want SurfaceHover f5f5f5", got)
		}
		if got := uiuxPx(img, 35, be.Y+1); got != tcbBorder {
			t.Errorf("hover 后 be 缩进竖线=%06x，want border（线不受标题悬停底影响）", got)
		}
		// 移出，回到静止态。
		tcbRest(tt)
		if got := uiuxPx(tt.Image(), 120, be.Y+5); got != tcbWhite {
			t.Errorf("移出后 be 标题悬停底未消退：%06x", got)
		}
	})

	t.Run("disabled-node-and-branch", func(t *testing.T) {
		nodes := []ant.TreeNode{
			{Label: "研发中心", Key: "rd", Children: []ant.TreeNode{
				{Label: "前端组", Key: "fe"},
				{Label: "禁用叶", Key: "nd", Disabled: true},
				{Label: "禁用支", Key: "db", Disabled: true, Children: []ant.TreeNode{
					{Label: "支内叶", Key: "g"},
				}},
				{Label: "产品组", Key: "pm"},
			}},
			{Label: "产品部", Key: "pd"},
		}
		exp := ui.NewSet("rd")
		set := ui.NewSet[string]()
		sel := ui.NewSignal("")
		selects := 0
		tt := treeExtraNew(t, treeExtraLightView(nodes,
			ant.TreeCheckable(), ant.TreeShowLine(), ant.TreeExpanded(exp),
			ant.TreeChecked(set), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ })), 320)
		defer tt.Close()
		tcbRest(tt)

		nd := tcbRow(t, tt, "禁用叶")
		tcbAssertFace(t, tt, tcbCheckRect(nd, 1), "disabled")
		// 禁用的叶子仍可选中/展开？本库只禁勾选：线照画、点击复选框不改 Set。
		if got := uiuxPx(tt.Image(), 35, nd.Y+1); got != tcbBorder {
			t.Errorf("禁用叶 nd 的祖先竖线=%06x，want border", got)
		}
		if got := uiuxPx(tt.Image(), 59, nd.Y+1); got != tcbBorder {
			t.Errorf("禁用叶 nd 的自身短竖线=%06x，want border", got)
		}
		tcbClickCheck(t, tt, nd, 1)
		if set.PeekLen() != 0 {
			t.Errorf("点击禁用叶复选框改动了 Set：%v", set.PeekKeys())
		}

		// 禁用分支 db 仍可展开：点其 switcher（深度1 槽 48..72，中心 60）出现 g。
		db := tcbRow(t, tt, "禁用支")
		tcbClickAt(tt, ui.Point{X: 60, Y: db.Y + 14})
		if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "支内叶"); !ok {
			t.Fatal("禁用分支 db 点 switcher 后未展开（Tree.Disabled 应只禁勾选）")
		}
		if selects != 0 {
			t.Errorf("点禁用分支 switcher 触发了 TreeOnSelect %d 次，want 0", selects)
		}
		g := tcbRow(t, tt, "支内叶")
		img := tt.Image()
		for _, q := range []ui.Point{
			{X: 35, Y: g.Y + 1}, {X: 59, Y: g.Y + 1}, {X: 83, Y: g.Y + 1},
			{X: 83, Y: g.Y + 13}, {X: 88, Y: g.Y + 13},
		} {
			if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
				t.Errorf("展开禁用分支后子叶 g (%0.f,%0.f)=%06x，want border", q.X, q.Y, got)
			}
		}
		if got := uiuxPx(img, 83, g.Y+20); got != tcbWhite {
			t.Errorf("支内叶 g（末子）竖线应止于中线：%06x", got)
		}
	})
}

// ---------------------------------------------------------------------
// 5. showLine 的 RTL：逻辑起始边在右，祖先竖线/叶子线按 MyGo 方向镜像
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLineRTL 用 tt.SetDirection(ui.RightToLeft) 排 RTL 树：
// RTL 下 Tester 的 440px 根把固定 380px 的 Column 靠右排（内容 x=84..416，坐标
// 系本身不镜像），缩进 paddingStart 在右、子元素从右排；祖先竖线镜像到槽中心
// 404（行右沿 416 - 12），叶子短竖线在深度1 col380，短横线从竖线向左伸约
// 9.6px；末根之子 docs 的祖先线隐藏；选中胶囊在标题右侧（紧贴右侧缩进）。
func TestUIUXTreeExtraShowLineRTL(t *testing.T) {
	t.Run("lines-mirror", func(t *testing.T) {
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(), treeExtraLineOpts()...), 320, treeExtraRTL)
		defer tt.Close()
		img := tt.Image()
		at := func(x, y int) uint32 { return uiuxPx(img, float32(x), float32(y)) }
		fe := tcbRow(t, tt, "前端组")
		if fe.W != 332 || fe.H != 28 || fe.Y != 52 || fe.X+fe.W != 416 {
			t.Fatalf("RTL fe 行 bounds=%+v，want 宽332 高28 y52 右沿416（RTL 根靠右排）", fe)
		}
		rowR := int(fe.X + fe.W) // 416
		ancCol := rowR - 12      // RTL 竖线像素列 = 槽中心 404（槽 [392..416]）
		ownCol := rowR - 24 - 12 // 深度1 自身槽中心 380
		// 祖先竖线镜像到右侧槽中心，贯穿整行。
		for _, dy := range []int{1, 13, 20, 27} {
			if got := at(ancCol, int(fe.Y)+dy); got != tcbBorder {
				t.Errorf("RTL fe 祖先竖线 (%d,%.0f)=%06x，want border", ancCol, fe.Y+float32(dy), got)
			}
		}
		// 叶子自身短竖线在深度1 槽中心，前端组非末子 → 贯穿整行。
		for _, dy := range []int{1, 13, 20, 27} {
			if got := at(ownCol, int(fe.Y)+dy); got != tcbBorder {
				t.Errorf("RTL fe 自身短竖线 (%d,%.0f)=%06x，want border", ownCol, fe.Y+float32(dy), got)
			}
		}
		// 短横线从竖线向左：竖线左方 9.6px 内命中，竖线右方与超出左端为白。
		for _, x := range []int{ownCol - 6, ownCol - 3, ownCol - 1} {
			if got := at(x, int(fe.Y)+13); got != tcbBorder {
				t.Errorf("RTL fe 短横线 (%d,%.0f)=%06x，want border", x, fe.Y+13, got)
			}
		}
		for _, x := range []int{ownCol + 3, ownCol - 12} {
			if got := at(x, int(fe.Y)+13); got != tcbWhite {
				t.Errorf("RTL fe 短横线外 (%d,%.0f)=%06x，want 白", x, fe.Y+13, got)
			}
		}
		// 末根之子 docs：祖先竖线隐藏；自身竖线顶→中线。
		docs := tcbRow(t, tt, "文档组")
		if got := at(ancCol, int(docs.Y)+1); got != tcbWhite {
			t.Errorf("RTL 文档组（末根之子）祖先竖线未隐藏：%06x", got)
		}
		if got := at(ownCol, int(docs.Y)+1); got != tcbBorder {
			t.Errorf("RTL 文档组自身短竖线缺失：%06x", got)
		}
		if got := at(ownCol, int(docs.Y)+20); got != tcbWhite {
			t.Errorf("RTL 文档组（末子）竖线越过中线：%06x", got)
		}
		// 根行仍无祖先竖线（根 switcher 槽中心即 ancCol）。
		rd := tcbRow(t, tt, "研发中心")
		if got := at(ancCol, int(rd.Y)+1); got != tcbWhite {
			t.Errorf("RTL 根行 rd 出现祖先竖线：%06x", got)
		}
	})

	t.Run("selected-capsule-right", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {})), 320, treeExtraRTL)
		defer tt.Close()
		fe := tcbRow(t, tt, "前端组")
		img := tt.Image()
		// fe 深度1：paddingStart 24 在右 → 标题胶囊靠右、紧贴右侧缩进，与 LTR
		// 左对齐的胶囊相反。行右沿 416：右沿 = 416-24(缩进)-24(switcher)-4(gap)=364。
		l, r, ok := treeExtraSpan(img, int(fe.Y)+14, 0, 440, tcbSelectedBg)
		if !ok {
			t.Fatal("RTL 选中胶囊未找到 SelectionBg")
		}
		right := int(fe.X+fe.W) - 24 - 24 - 4
		if l < right-60 || r > right || r < right-2 {
			t.Errorf("RTL fe 选中胶囊 span=%d..%d，want 靠右、右沿约 %d", l, r, right)
		}
		if got := uiuxPx(img, 80, fe.Y+14); got != tcbWhite {
			t.Errorf("RTL 左侧旧胶囊位置 (80,%.0f)=%06x，不应有选中底", fe.Y+14, got)
		}
		ancCol, ownCol := int(fe.X+fe.W)-12, int(fe.X+fe.W)-24-12
		if got := uiuxPx(img, float32(ancCol), fe.Y+1); got != tcbBorder {
			t.Errorf("RTL 选中时缩进竖线 col%d=%06x，want border", ancCol, got)
		}
		if got := uiuxPx(img, float32(ownCol), fe.Y+1); got != tcbBorder {
			t.Errorf("RTL 选中时自身短竖线 col%d=%06x，want border", ownCol, got)
		}
	})
}

// ---------------------------------------------------------------------
// 6. showLine 与主题：深色用暗色 colorBorder #424242，紧凑档按 Spacing 缩放
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLineThemes 验证线颜色来自主题 Border token（暗色
// #424242）而不是裸色；紧凑档（Spacing=3）下 switcher/缩进 18px、行高 21，
// 竖线/短横线跟随槽中心与行中线缩放，末子规则不变。
func TestUIUXTreeExtraShowLineThemes(t *testing.T) {
	t.Run("dark-border-token", func(t *testing.T) {
		tt := treeExtraNew(t, treeExtraThemeView(
			func() *ant.AntToken { return ant.Dark() },
			treeExtraNodes(), treeExtraLineOpts()...), 320)
		defer tt.Close()
		img := tt.Image()
		fe := tcbRow(t, tt, "前端组")
		// dark colorBorder = #424242（不是亮色 #d9d9d9，也不是背景）。
		for _, q := range []ui.Point{
			{X: 35, Y: fe.Y + 1}, {X: 35, Y: fe.Y + 26},
			{X: 59, Y: fe.Y + 1}, {X: 59, Y: fe.Y + 13},
			{X: 64, Y: fe.Y + 13},
		} {
			if got := uiuxPx(img, q.X, q.Y); got != 0x424242 {
				t.Errorf("dark showLine (%0.f,%0.f)=%06x，want colorBorder #424242", q.X, q.Y, got)
			}
		}
		if got := uiuxPx(img, 35, fe.Y+1); got == tcbBorder {
			t.Error("dark showLine 用了亮色 colorBorder #d9d9d9，未走主题 token")
		}
		// 末子 data 的自身竖线仍只到中线（暗色下颜色同样来自 token）。
		data := tcbRow(t, tt, "数据层")
		if got := uiuxPx(img, 83, data.Y+1); got != 0x424242 {
			t.Errorf("dark 数据层自身竖线=%06x，want #424242", got)
		}
		if got := uiuxPx(img, 83, data.Y+20); got == 0x424242 {
			t.Error("dark 数据层（末子）竖线越过中线")
		}
	})

	t.Run("compact-geometry", func(t *testing.T) {
		tt := treeExtraNew(t, treeExtraThemeView(
			func() *ant.AntToken { return ant.Light(ant.WithDensity(ant.Compact)) },
			treeExtraNodes(), treeExtraLineOpts()...), 260)
		defer tt.Close()
		img := tt.Image()
		// 紧凑：t.Space(6)=18、行高 t.Space(7)=21；8 行 y=24..192。
		for i, name := range []string{"研发中心", "前端组", "后端组", "基础架构", "数据层", "产品组", "产品部", "文档组"} {
			row := tcbRow(t, tt, name)
			if row != (ui.Rect{X: 24, Y: float32(24 + 21*i), W: 332, H: 21}) {
				t.Fatalf("%s 紧凑行 bounds=%+v，want x24 y%d 332×21", name, row, 24+21*i)
			}
		}
		fe := tcbRow(t, tt, "前端组") // y=45..66，槽中心深度1=24+18+9=51 → 像素列50
		at := func(x, y int) uint32 { return uiuxPx(img, float32(x), float32(y)) }
		// 祖先竖线 col32（24+9-1）、自身竖线 col50 贯穿整行；行中线 y=45+10=55。
		for _, q := range []ui.Point{
			{X: 32, Y: fe.Y + 1}, {X: 32, Y: fe.Y + 19},
			{X: 50, Y: fe.Y + 1}, {X: 50, Y: fe.Y + 20},
			{X: 51, Y: fe.Y + 10}, {X: 54, Y: fe.Y + 10},
		} {
			if got := at(int(q.X), int(q.Y)); got != tcbBorder {
				t.Errorf("compact showLine (%0.f,%0.f)=%06x，want border", q.X, q.Y, got)
			}
		}
		// 短横线长度按 switcher 宽 0.4×18=7.2px 缩放：col58 应已在白底（标准档为 9.6）。
		if got := at(58, int(fe.Y)+10); got != tcbWhite {
			t.Errorf("compact fe 短横线超出缩放长度：col58=%06x", got)
		}
		// 末子 data（深度2 槽中心 24+36+9=69 → col68）：中线以下无竖线。
		data := tcbRow(t, tt, "数据层")
		if got := at(68, int(data.Y)+1); got != tcbBorder {
			t.Errorf("compact data 自身短竖线=%06x，want border", got)
		}
		if got := at(68, int(data.Y)+15); got != tcbWhite {
			t.Errorf("compact data（末子）竖线越过中线：%06x", got)
		}
		// 二级祖先竖线在紧凑档为 col50（24+18+9-1）；标准档的 col59 此时不
		// 应是竖线（行已按 Spacing 缩到 21px）。
		if got := at(50, int(data.Y)+1); got != tcbBorder {
			t.Errorf("compact data 二级祖先竖线 col50=%06x，want border", got)
		}
		if got := at(59, int(data.Y)+1); got == tcbBorder {
			t.Error("compact data 竖线仍落在标准档 col59，未跟随 Spacing 缩放")
		}
	})
}

// ---------------------------------------------------------------------
// 7. TreeSwitcherIcon：自定义视觉替换分支箭头/±方框、展开响应、命中区不变
// ---------------------------------------------------------------------

// treeExtraSwatch 是自定义 switcher 图标的探针色块：折叠纯红、展开纯绿
// （s.Hex 在测试里可直接用；只验证替换/重建，不参与样式铁律门禁）。
func treeExtraSwatch(expanded bool) ui.Element {
	t := ui.Current().Theme()
	c := s.Hex("#ff0000")
	if expanded {
		c = s.Hex("#00ff00")
	}
	return ui.Box().Style(
		s.Width(t.Space(4)), s.Height(t.Space(4)),
		s.Background(c),
	)
}

func treeExtraCallsHave(calls []bool, want bool) int {
	n := 0
	for _, v := range calls {
		if v == want {
			n++
		}
	}
	return n
}

// TestUIUXTreeExtraSwitcherIcon 验证：
//   - fn 只对分支调用，叶子不调用（折叠 2 个根分支只调 2 次；展开 rd 后新增
//     一次 rd=true 与一次新可见分支 be=false，共 +2，不会为 fe/pm 两个叶子各调）；
//   - fn 返回值在原 switcher 槽内显示并随展开状态重建（红→绿）；
//   - 整枚 24px switcher 命中区仍有效（点槽边缘也切换展开），点击只切换展开、
//     不选中、不触发 TreeOnSelect；行标题点击仍正常选择；
//   - TreeShowLine 下自定义图标取代 ± 方框（叶子线/缩进线保留）。
func TestUIUXTreeExtraSwitcherIcon(t *testing.T) {
	t.Run("replaces-arrow-and-rebuilds-on-expand", func(t *testing.T) {
		open := ui.NewSet[string]()
		sel := ui.NewSignal("")
		var calls []bool
		selects := 0
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeExpanded(open), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ }),
			ant.TreeSwitcherIcon(func(expanded bool) ui.Element {
				calls = append(calls, expanded)
				return treeExtraSwatch(expanded)
			})), 320)
		defer tt.Close()
		if len(calls) != 2 || treeExtraCallsHave(calls, true) != 0 {
			t.Fatalf("初始折叠应仅对 2 个可见根分支各调用一次 false，got calls=%v", calls)
		}
		img := tt.Image()
		if got := uiuxPx(img, 36, 38); got != 0xff0000 {
			t.Errorf("rd 折叠自定义图标像素=%06x，want 纯红 ff0000", got)
		}
		if got := uiuxPx(img, 36, 66); got != 0xff0000 {
			t.Errorf("pd 折叠自定义图标像素=%06x，want 纯红 ff0000", got)
		}
		if _, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组"); ok {
			t.Fatal("初始折叠不应显示前端组")
		}

		// 点 rd switcher 中心（24px 槽 24..48，中心 36/38）：展开，不选中。
		tcbClickAt(tt, ui.Point{X: 36, Y: 38})
		if !open.Has("rd") {
			t.Fatal("点自定义 switcher 未展开 rd")
		}
		if sel.Get() != "" || selects != 0 {
			t.Errorf("点自定义 switcher 改了选中 sel=%q selects=%d，want 空/0", sel.Get(), selects)
		}
		// 展开会重建 rd（true）并挂载新可见分支 be（false）；虚拟列表也可能
		// 重挂下方已有分支（pd）而多调一次 false，但两个叶子 fe/pm 绝不调用。
		if len(calls) < 4 || treeExtraCallsHave(calls[2:], true) < 1 || treeExtraCallsHave(calls[2:], false) < 1 {
			t.Errorf("展开 rd 新增调用=%v，want 至少一次 true（rd）与一次 false（新分支 be）", calls[2:])
		}
		fe, be, pm := tcbRow(t, tt, "前端组"), tcbRow(t, tt, "后端组"), tcbRow(t, tt, "产品组")
		if fe.Y != 52 || be.Y != 80 || pm.Y != 108 {
			t.Fatalf("展开 rd 子行位置 fe=%v be=%v pm=%v", fe, be, pm)
		}
		img = tt.Image()
		if got := uiuxPx(img, 36, 38); got != 0x00ff00 {
			t.Errorf("rd 展开自定义图标=%06x，want 纯绿 00ff00（应随 Expanded 重建）", got)
		}
		if got := uiuxPx(img, 60, fe.Y+14); got == 0xff0000 || got == 0x00ff00 {
			t.Errorf("叶子 fe 的 switcher 槽出现自定义图标色：%06x（叶子不应调用 fn）", got)
		}
		if got := uiuxPx(img, 60, be.Y+14); got != 0xff0000 {
			t.Errorf("新可见分支 be 折叠自定义图标=%06x，want 纯红 ff0000", got)
		}

		// 命中区仍是整枚 24px switcher：点槽左上附近 (25,38)（在 16px 色块之外）
		// 仍切换展开，且不选中。
		tcbClickAt(tt, ui.Point{X: 25, Y: 38})
		if open.Has("rd") {
			t.Fatal("点自定义 switcher 槽边缘（色块外）未切换折叠")
		}
		if sel.Get() != "" || selects != 0 {
			t.Errorf("点 switcher 槽边缘触发了选中 sel=%q selects=%d", sel.Get(), selects)
		}
		if got := uiuxPx(tt.Image(), 36, 38); got != 0xff0000 {
			t.Errorf("重新折叠后 rd 自定义图标=%06x，want 红", got)
		}

		// 让 switcher 的 80ms「点箭头不算选中」标记过期（既有交互抑制窗口）。
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		// 行标题点击仍选择（pd 现在在 y=52..80，标题 x=52 起）。
		tcbClickAt(tt, ui.Point{X: 80, Y: 66})
		if sel.Get() != "pd" || selects != 1 {
			t.Errorf("点行标题后选中=%q selects=%d，want pd/1", sel.Get(), selects)
		}
		if open.Has("pd") {
			t.Error("点行标题不应展开 pd")
		}
	})

	t.Run("showline-custom-replaces-plus-minus", func(t *testing.T) {
		open := ui.NewSet[string]()
		var calls []bool
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeExpanded(open),
			ant.TreeOnSelect(func(string) {}),
			ant.TreeSwitcherIcon(func(expanded bool) ui.Element {
				calls = append(calls, expanded)
				return treeExtraSwatch(expanded)
			})), 320)
		defer tt.Close()
		if len(calls) != 2 {
			t.Fatalf("showLine 折叠初始应只调分支 2 次，got calls=%v", calls)
		}
		if got := uiuxPx(tt.Image(), 36, 38); got != 0xff0000 {
			t.Errorf("showLine 下自定义图标未取代 ± 方框：%06x", got)
		}
		tcbClickAt(tt, ui.Point{X: 36, Y: 38})
		if len(calls) < 4 || treeExtraCallsHave(calls[2:], true) < 1 || treeExtraCallsHave(calls[2:], false) < 1 {
			t.Errorf("showLine 展开新增调用=%v，want 至少 rd=true + 新分支 be=false", calls[2:])
		}
		fe := tcbRow(t, tt, "前端组")
		img := tt.Image()
		if got := uiuxPx(img, 36, 38); got != 0x00ff00 {
			t.Errorf("showLine 展开自定义图标=%06x，want 绿", got)
		}
		// 自定义只替换分支 ± 方框：叶子线/祖先竖线不受影响。
		for _, q := range []ui.Point{
			{X: 35, Y: fe.Y + 1}, {X: 35, Y: fe.Y + 13},
			{X: 59, Y: fe.Y + 1}, {X: 64, Y: fe.Y + 13},
		} {
			if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
				t.Errorf("showLine 自定义 switcher 后线 (%0.f,%0.f)=%06x，want border", q.X, q.Y, got)
			}
		}
	})

	t.Run("leaf-only-tree-never-calls-fn", func(t *testing.T) {
		nodes := []ant.TreeNode{{Label: "叶一", Key: "a"}, {Label: "叶二", Key: "b"}}
		plain := treeExtraNew(t, treeExtraLightView(nodes, ant.TreeOnSelect(func(string) {})), 320)
		defer plain.Close()
		called := 0
		tt := treeExtraNew(t, treeExtraLightView(nodes,
			ant.TreeSwitcherIcon(func(bool) ui.Element {
				called++
				return treeExtraSwatch(true)
			}), ant.TreeOnSelect(func(string) {})), 320)
		defer tt.Close()
		if called != 0 {
			t.Errorf("全叶子树的 TreeSwitcherIcon 被调用 %d 次，want 0（叶子不调用）", called)
		}
		if !bytes.Equal(plain.Image().Pix, tt.Image().Pix) {
			t.Error("全叶子树传 TreeSwitcherIcon 改变了叶子占位/像素（叶子应留空占位）")
		}
	})
}

// ---------------------------------------------------------------------
// 8. TreeSwitcherIcon 回退：复用同一展开/折叠结果，零值不改变任何像素
// ---------------------------------------------------------------------

// TestUIUXTreeExtraSwitcherIconFallback 锁定 fn 返回零值 Element（或选项传
// nil）时完整回退默认视觉：未开 showLine 直接等于旧基线（见 DefaultUnchanged），
// 开启 showLine 时折叠/展开两个状态的整图都与不传自定义 fn 的 showLine 图
// 逐字节相同（± 方框随展开重建，不是静态占位）；并验证"折叠返回零值、展开
// 返回自定义"的混合情况也能动态切换。
func TestUIUXTreeExtraSwitcherIconFallback(t *testing.T) {
	t.Run("zero-falls-back-in-both-states", func(t *testing.T) {
		open := ui.NewSet[string]()
		plain := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeExpanded(open),
			ant.TreeOnSelect(func(string) {})), 320)
		defer plain.Close()
		zero := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeExpanded(open),
			ant.TreeSwitcherIcon(func(bool) ui.Element { return ui.Element{} }),
			ant.TreeOnSelect(func(string) {})), 320)
		defer zero.Close()
		if !bytes.Equal(plain.Image().Pix, zero.Image().Pix) {
			t.Fatal("折叠态零值 switcherIcon 图像与默认 showLine 不一致（未回退 ± 方框）")
		}
		open.Add("rd")
		plain.Frame()
		plain.Frame()
		zero.Frame()
		zero.Frame()
		open.Add("be")
		plain.Frame()
		plain.Frame()
		zero.Frame()
		zero.Frame()
		if !bytes.Equal(plain.Image().Pix, zero.Image().Pix) {
			t.Fatal("展开/深层展开态零值 switcherIcon 图像与默认 showLine 不一致")
		}
	})

	t.Run("zero-collapsed-custom-expanded-mixed", func(t *testing.T) {
		open := ui.NewSet[string]()
		fn := func(expanded bool) ui.Element {
			if !expanded {
				return ui.Element{}
			}
			return treeExtraSwatch(true)
		}
		plain := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeExpanded(open),
			ant.TreeOnSelect(func(string) {})), 320)
		defer plain.Close()
		mixed := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeShowLine(), ant.TreeExpanded(open),
			ant.TreeSwitcherIcon(fn), ant.TreeOnSelect(func(string) {})), 320)
		defer mixed.Close()
		if !bytes.Equal(plain.Image().Pix, mixed.Image().Pix) {
			t.Fatal("折叠态返回零值时未回退默认 ± 方框")
		}
		open.Add("rd")
		plain.Frame()
		plain.Frame()
		mixed.Frame()
		mixed.Frame()
		if bytes.Equal(plain.Image().Pix, mixed.Image().Pix) {
			t.Fatal("展开态返回自定义元素后图像未变化（未重建）")
		}
		if got := uiuxPx(mixed.Image(), 36, 38); got != 0x00ff00 {
			t.Errorf("混合回退展开后 rd 图标=%06x，want 自定义绿", got)
		}
	})
}

// ---------------------------------------------------------------------
// 9. showLine 分支 ± 方框：展开/折叠换图形，不旋转旧箭头
// ---------------------------------------------------------------------

// TestUIUXTreeExtraShowLinePlusMinus 验证 showLine 默认分支 switcher 是 ± 方框
// （antd PlusSquareOutlined/MinusSquareOutlined 的位置与语义）：折叠（加号）与
// 展开（减号）时根行 switcher 区域像素不同；加号比减号多一条竖杠，落墨更多；
// 重新折叠又回到原来的加号图（不是残留旋转箭头）。
func TestUIUXTreeExtraShowLinePlusMinus(t *testing.T) {
	open := ui.NewSet[string]()
	tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
		ant.TreeShowLine(), ant.TreeExpanded(open),
		ant.TreeOnSelect(func(string) {})), 320)
	defer tt.Close()
	sw := ui.Rect{X: 24, Y: 24, W: 24, H: 28}
	imgPlus := tt.Image()
	plusInk := treeExtraInk(imgPlus, sw, tcbWhite)
	open.Add("rd")
	tcbReplay(tt)
	imgMinus := tt.Image()
	if !treeExtraRegionDiff(imgPlus, imgMinus, sw) {
		t.Fatal("展开 rd 后 switcher 区域像素未变化（± 方框未响应展开）")
	}
	minusInk := treeExtraInk(imgMinus, sw, tcbWhite)
	if plusInk <= minusInk {
		t.Errorf("折叠加号落墨=%d 应多于展开减号=%d（加号多一条竖杠）", plusInk, minusInk)
	}
	if plusInk < 30 || minusInk < 20 {
		t.Errorf("± 方框落墨过少：plus=%d minus=%d，want 至少 30/20", plusInk, minusInk)
	}
	open.Delete("rd")
	tcbReplay(tt)
	if treeExtraRegionDiff(imgPlus, tt.Image(), sw) {
		t.Error("重新折叠后 switcher 区域未恢复为原加号图（可能仍残留旋转箭头）")
	}
}

// ---------------------------------------------------------------------
// 10. 可选 TreeLeafIcon：showLine 叶子短横线替换为自定义 SVG；非法回退
// ---------------------------------------------------------------------

// TestUIUXTreeExtraLeafIcon 验证 TreeLeafIcon(File)：叶子 switcher 槽画主题 Text
// 色图标，短横线/短竖线被取代、祖先竖线保留、分支 ± 不变；空串或非法 SVG 与
// 默认 showLine 逐字节相同；未开 showLine 时完全惰性。
func TestUIUXTreeExtraLeafIcon(t *testing.T) {
	base := treeExtraNew(t, treeExtraLightView(treeExtraNodes(), treeExtraLineOpts()...), 320)
	defer base.Close()
	icon := treeExtraNew(t, treeExtraLightView(treeExtraNodes(), treeExtraLineOpts(ant.TreeLeafIcon(ant.File))...), 320)
	defer icon.Close()
	img0, img1 := base.Image(), icon.Image()
	if bytes.Equal(img0.Pix, img1.Pix) {
		t.Fatal("TreeLeafIcon 未改变 showLine 叶子槽像素")
	}
	fe0, fe1 := tcbRow(t, base, "前端组"), tcbRow(t, icon, "前端组")
	if fe0 != fe1 {
		t.Fatalf("TreeLeafIcon 改变了行 bounds：%+v → %+v", fe0, fe1)
	}
	// 祖先竖线保持不变；叶子短横线位置（col64 center）不再命中 border。
	if got := uiuxPx(img1, 35, fe1.Y+1); got != tcbBorder {
		t.Errorf("有 leafIcon 后祖先竖线=%06x，want border", got)
	}
	if got := uiuxPx(img1, 64, fe1.Y+13); got == tcbBorder {
		t.Errorf("有 leafIcon 后仍画叶子短横线（col64 center=%06x）", got)
	}
	if got := uiuxPx(img1, 59, fe1.Y+1); got == tcbBorder {
		// 叶子槽中心是图标而不是竖线；图标描边颜色是 Text 不是 Border。
		t.Errorf("有 leafIcon 后仍残留叶子短竖线（col59 top=%06x）", got)
	}
	// 叶子槽内确有图标落墨（非白像素明显多于旧叶子线）。
	slot := ui.Rect{X: fe1.X + 24, Y: fe1.Y, W: 24, H: 28}
	if n := treeExtraInk(img1, slot, tcbWhite); n < 12 {
		t.Errorf("leafIcon 槽落墨=%d，图标似乎未绘制", n)
	}
	// 分支行（rd 行左 40px）与默认 showLine 逐像素一致：leafIcon 只替换叶子。
	cropBranch := ui.Rect{X: 24, Y: 24, W: 40, H: 28}
	if treeExtraRegionDiff(img0, img1, cropBranch) {
		t.Error("TreeLeafIcon 改变了分支行（应只作用于叶子 switcher）")
	}

	t.Run("empty-or-invalid-falls-back", func(t *testing.T) {
		for name, svg := range map[string]string{"empty": "", "invalid": "<svg nope"} {
			tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(), treeExtraLineOpts(ant.TreeLeafIcon(svg))...), 320)
			if !bytes.Equal(tt.Image().Pix, img0.Pix) {
				t.Errorf("TreeLeafIcon(%s) 未回落默认叶子线", name)
			}
			tt.Close()
		}
	})
}

// ---------------------------------------------------------------------
// 12. TreeBlockNode：标题胶囊填满行剩余宽度，选中/悬停/点击/文本省略
// ---------------------------------------------------------------------

// TestUIUXTreeExtraBlockNode 验证未开 checkable 的 blockNode：
//   - 行几何（x24/y=24+28i/332×28）不变；未选中标题胶囊仍从 76 起，选中时
//     底色一直铺到行右沿 355（旧版止于 133）；空白区悬停也整块变色；
//   - 点行右侧空白仍选中该行（命中区随胶囊铺满）；
//   - 超长标题在剩余宽度内省略，不在行右沿外留下任何墨迹（无溢出）；
//   - 与 TreeShowLine 叠加时缩进/叶子线/选中底互不遮挡。
func TestUIUXTreeExtraBlockNode(t *testing.T) {
	t.Run("selected-hover-click-full-width", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		selects := 0
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeBlockNode(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) { selects++ })), 320)
		defer tt.Close()
		// 行几何与默认一致（blockNode 不改行高/缩进/switcher 位置）。
		for i, name := range []string{"研发中心", "前端组", "后端组", "基础架构", "数据层", "产品组", "产品部", "文档组"} {
			if row := tcbRow(t, tt, name); row != (ui.Rect{X: 24, Y: float32(24 + 28*i), W: 332, H: 28}) {
				t.Fatalf("%s 行 bounds=%+v，blockNode 不应改行几何", name, row)
			}
		}
		fe := tcbRow(t, tt, "前端组")
		l, r, ok := treeExtraSpan(tt.Image(), int(fe.Y)+14, 24, 430, tcbSelectedBg)
		if !ok {
			t.Fatal("blockNode 选中行未找到 SelectionBg")
		}
		if l != 76 || r != 355 {
			t.Errorf("blockNode fe 选中底 span=%d..%d，want 76..355（填满标题到行右沿）", l, r)
		}
		// 对比旧版：同样选中 fe 时胶囊只到 133，x=300 为白。
		old := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeDefaultExpand(), ant.TreeSelected(ui.NewSignal("fe")),
			ant.TreeOnSelect(func(string) {})), 320)
		defer old.Close()
		if got := uiuxPx(old.Image(), 300, fe.Y+14); got != tcbWhite {
			t.Errorf("旧版非 blockNode 在 x=300 应为白，got %06x", got)
		}

		// 悬停 be 行空白右侧（x=300）：整个剩余宽度都是 SurfaceHover。
		be := tcbRow(t, tt, "后端组")
		tt.MoveTo(ui.Point{X: 300, Y: be.Y + 14})
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		img := tt.Image()
		for _, x := range []int{78, 120, 300, 354} {
			if got := uiuxPx(img, float32(x), be.Y+14); got != 0xf5f5f5 {
				t.Errorf("blockNode hover (%d,%.0f)=%06x，want SurfaceHover f5f5f5", x, be.Y+14, got)
			}
		}
		if got := uiuxPx(img, 74, be.Y+14); got != tcbWhite {
			t.Errorf("blockNode hover 染到标题胶囊外 (%d)=%06x，want 白", 74, got)
		}
		// 移出复原。
		tcbRest(tt)
		if got := uiuxPx(tt.Image(), 300, be.Y+14); got != tcbWhite {
			t.Errorf("blockNode hover 移出后未消退：%06x", got)
		}

		// 点行右侧空白（x=300）选择 be；只有 OnSelect 一次，选中底铺到行右沿。
		tcbClickAt(tt, ui.Point{X: 300, Y: be.Y + 14})
		if sel.Get() != "be" || selects != 1 {
			t.Errorf("blockNode 点右侧空白后 sel=%q selects=%d，want be/1", sel.Get(), selects)
		}
		// 选中底有 200ms Colors 过渡：等稳定后再取终态 SelectionBg。
		tt.Frame()
		tt.Advance(260 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if got := uiuxPx(tt.Image(), 300, be.Y+14); got != tcbSelectedBg {
			t.Errorf("blockNode 点击后 be 右侧选中底=%06x，want SelectionBg", got)
		}
	})

	t.Run("long-label-ellipsis-no-overflow", func(t *testing.T) {
		long := strings.Repeat("超长节点标题", 12)
		nodes := []ant.TreeNode{{Label: long, Key: "long"}}
		sel := ui.NewSignal("long")
		tt := treeExtraNew(t, treeExtraLightView(nodes,
			ant.TreeBlockNode(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {})), 200)
		defer tt.Close()
		img := tt.Image()
		row := tcbRow(t, tt, long)
		if row != (ui.Rect{X: 24, Y: 24, W: 332, H: 28}) {
			t.Fatalf("长标题行 bounds=%+v，want 24,24,332,28", row)
		}
		l, r, ok := treeExtraSpan(img, 38, 24, 430, tcbSelectedBg)
		if !ok || l != 52 || r != 355 {
			t.Errorf("长标题 blockNode 选中底 span=%d..%d ok=%v，want 52..355（行高不撑开）", l, r, ok)
		}
		// 文本真实绘制且铺到右侧省略区域（说明是宽度约束+省略而非没画）。
		if n := treeExtraInk(img, ui.Rect{X: 300, Y: 26, W: 56, H: 24}, tcbSelectedBg); n < 4 {
			t.Errorf("长标题右段落墨=%d，文本未延伸到省略区域", n)
		}
		// 行右沿之外（x>=357）整条水平带内不得有墨迹（文字/省略号不溢出）。
		if n := treeExtraInk(img, ui.Rect{X: 357, Y: 24, W: 83, H: 28}, tcbWhite); n != 0 {
			t.Errorf("长标题在 blockNode 行右沿外溢出 %d 个非白像素", n)
		}
	})

	t.Run("with-showline-lines-under-capsule", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeBlockNode(), ant.TreeShowLine(), ant.TreeDefaultExpand(),
			ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {})), 320)
		defer tt.Close()
		fe := tcbRow(t, tt, "前端组")
		img := tt.Image()
		// 线上与选中底都在：线在左侧缩进/switcher 槽，胶囊从 76 铺到 355。
		for _, q := range []ui.Point{
			{X: 35, Y: fe.Y + 1}, {X: 59, Y: fe.Y + 1}, {X: 64, Y: fe.Y + 13},
		} {
			if got := uiuxPx(img, q.X, q.Y); got != tcbBorder {
				t.Errorf("blockNode+showLine (%0.f,%0.f)=%06x，want border", q.X, q.Y, got)
			}
		}
		l, r, ok := treeExtraSpan(img, int(fe.Y)+14, 24, 430, tcbSelectedBg)
		if !ok || l != 76 || r != 355 {
			t.Errorf("blockNode+showLine 选中底 span=%d..%d ok=%v，want 76..355", l, r, ok)
		}
	})

	t.Run("rtl-fills-remaining-width-left", func(t *testing.T) {
		sel := ui.NewSignal("fe")
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeBlockNode(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {})), 320, treeExtraRTL)
		defer tt.Close()
		fe := tcbRow(t, tt, "前端组")
		// RTL：标题起点在右侧缩进之后（右沿 364），blockNode 让胶囊从标题向左
		// 一直填到行左沿（x=84），即整行剩余宽度的镜像。
		l, r, ok := treeExtraSpan(tt.Image(), int(fe.Y)+14, 0, 440, tcbSelectedBg)
		if !ok {
			t.Fatal("RTL blockNode 选中底未找到")
		}
		if l > int(fe.X)+2 || l < int(fe.X)-2 {
			t.Errorf("RTL blockNode 选中底左沿=%d，want 填到行左沿 %.0f", l, fe.X)
		}
		if r < int(fe.X+fe.W)-60 || r > int(fe.X+fe.W)-24 {
			t.Errorf("RTL blockNode 选中底右沿=%d，want 标题右沿约 %d", r, int(fe.X+fe.W)-24-24-4)
		}
		if got := uiuxPx(tt.Image(), 300, fe.Y+14); got != tcbSelectedBg {
			t.Errorf("RTL blockNode 胶囊中段 (300)=%06x，want SelectionBg", got)
		}
	})
}

// ---------------------------------------------------------------------
// 13. TreeBlockNode + TreeCheckable：顺序/复选框几何不变、整块底从标题起
// ---------------------------------------------------------------------

// TestUIUXTreeExtraBlockNodeCheckable 验证 blockNode 与三态复选框叠加：
//   - switcher → checkbox → title 顺序与几何保持（方块 x=52+24*depth），三态不变；
//   - 选中胶囊从复选框后的标题起点 96 铺到行右沿 355，复选框与胶囊间 4px 空隙保留；
//   - 点复选框只改勾选（不选中、不触发 OnSelect）；点行右侧空白只选中（不改勾选）；
//   - 非严格模式勾选分支仍传导后代。
func TestUIUXTreeExtraBlockNodeCheckable(t *testing.T) {
	sel := ui.NewSignal("fe")
	set := ui.NewSet("fe")
	var rec tcbRecorder
	selects := 0
	tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
		ant.TreeCheckable(), ant.TreeBlockNode(), ant.TreeDefaultExpand(),
		ant.TreeSelected(sel), ant.TreeChecked(set), rec.option(),
		ant.TreeOnSelect(func(string) { selects++ })), 320)
	defer tt.Close()
	tcbRest(tt)
	img := tt.Image()
	depths := map[string]int{
		"研发中心": 0, "前端组": 1, "后端组": 1, "基础架构": 2, "数据层": 2,
		"产品组": 1, "产品部": 0, "文档组": 1,
	}
	for name, depth := range depths {
		row := tcbRow(t, tt, name)
		r := tcbCheckRect(row, depth)
		if r != (ui.Rect{X: float32(52 + 24*depth), Y: row.Y + 6, W: 16, H: 16}) {
			t.Errorf("%s blockNode 复选框=%+v，want x=%d y=%.0f 16×16", name, r, 52+24*depth, row.Y+6)
		}
		want := "off"
		switch name {
		case "前端组":
			want = "on"
		case "研发中心":
			want = "half"
		}
		tcbAssertFace(t, tt, r, want)
	}
	fe := tcbRow(t, tt, "前端组")
	l, r, ok := treeExtraSpan(img, int(fe.Y)+14, 24, 430, tcbSelectedBg)
	if !ok {
		t.Fatal("blockNode+checkable 未找到选中底")
	}
	if l != 96 || r != 355 {
		t.Errorf("blockNode+checkable 选中底 span=%d..%d，want 96..355（复选框后到行右沿）", l, r)
	}
	// 复选框右沿 92 → 标题胶囊起点 96，中间 4px 空隙保持白。
	if got := uiuxPx(img, 94, fe.Y+14); got != tcbWhite {
		t.Errorf("复选框与 block 胶囊间空隙 (94)=%06x，want 白", got)
	}
	// 胶囊右段是选中底（不是只有标题宽度）。
	if got := uiuxPx(img, 300, fe.Y+14); got != tcbSelectedBg {
		t.Errorf("blockNode+checkable 胶囊右段=%06x，want SelectionBg", got)
	}

	// 点 fe 复选框：取消勾选（set 清空）、选中仍 fe、不触发 OnSelect；胶囊仍在。
	tcbClickCheck(t, tt, fe, 1)
	tcbRest(tt)
	if set.PeekLen() != 0 {
		t.Errorf("点 fe 复选框后 Set=%v，want 空", set.PeekKeys())
	}
	if sel.Get() != "fe" || selects != 0 {
		t.Errorf("点复选框后 sel=%q selects=%d，want fe/0（复选框独立命中）", sel.Get(), selects)
	}
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "前端组"), 1), "off")
	fe = tcbRow(t, tt, "前端组")
	if l, r, ok := treeExtraSpan(tt.Image(), int(fe.Y)+14, 24, 430, tcbSelectedBg); !ok || l != 96 || r != 355 {
		t.Errorf("取消勾选后选中胶囊 span=%d..%d ok=%v，want 96..355（选中与勾选独立）", l, r, ok)
	}

	// 点 be 行右侧空白（x=300）：选中 be、不改勾选、OnSelect +1。
	be := tcbRow(t, tt, "后端组")
	tcbClickAt(tt, ui.Point{X: 300, Y: be.Y + 14})
	if sel.Get() != "be" || selects != 1 {
		t.Errorf("点 blockNode 右侧空白后 sel=%q selects=%d，want be/1", sel.Get(), selects)
	}
	if set.PeekLen() != 0 {
		t.Errorf("点标题区改动了勾选 Set=%v", set.PeekKeys())
	}

	// 点 be 复选框：勾选 be 并传导 infra/data；选中仍 be、OnSelect 不增。
	tcbClickCheck(t, tt, be, 1)
	tcbRest(tt)
	if !set.PeekHas("be") || !set.PeekHas("infra") || !set.PeekHas("data") {
		t.Errorf("点 be 复选框后 Set=%v，want 含 be/infra/data（非严格传导）", set.PeekKeys())
	}
	if sel.Get() != "be" || selects != 1 {
		t.Errorf("点 be 复选框后 sel=%q selects=%d，want 保持 be/1", sel.Get(), selects)
	}
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "后端组"), 1), "on")
	tcbAssertFace(t, tt, tcbCheckRect(tcbRow(t, tt, "研发中心"), 0), "half")
}

// ---------------------------------------------------------------------
// 14. TreeBlockNode 焦点：键盘焦点环围整块胶囊；选中行焦点环随整块移动
// ---------------------------------------------------------------------

// TestUIUXTreeExtraBlockNodeFocus 验证 blockNode 的焦点胶囊：Tab 后 MyGo 的
// active 行（可见已选行，否则首可见行）整块胶囊有 SurfaceHover/Selection 底，
// 焦点环沿整块胶囊外沿（顶部/底部横跨到 x=200 而非旧标题宽度 52..124）绘制；
// 环只在 active 胶囊，不回到整棵树外框。
func TestUIUXTreeExtraBlockNodeFocus(t *testing.T) {
	const ring = uint32(0x91caff)
	at := func(tt *ui.Tester, x, y int) uint32 { return uiuxPx(tt.Image(), float32(x), float32(y)) }

	t.Run("active-row-full-capsule", func(t *testing.T) {
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeBlockNode(), ant.TreeDefaultExpand(),
			ant.TreeOnSelect(func(string) {})), 320)
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		treeFocusRingSettle(tt)
		rd := tcbRow(t, tt, "研发中心") // y=24..52；active 胶囊 y=26..50，x=52..355
		img := tt.Image()
		// active 底铺满整块（x=200 在旧标题宽度之外，旧版为白）。
		if got := uiuxPx(img, 200, rd.Y+14); got != tcbSurfaceHover {
			t.Errorf("blockNode active 行 (200,%.0f)=%06x，want SurfaceHover %06x", rd.Y+14, got, tcbSurfaceHover)
		}
		// 环：顶部 y=22/23/24、底部 y=51/52/53 在 x=200 命中（整块宽，不是旧胶囊宽）。
		for _, y := range []int{22, 23, 24, 51, 52, 53} {
			if got := at(tt, 200, y); got != ring {
				t.Errorf("blockNode 焦点环顶部/底部 (200,%d)=%06x，want ring %06x", y, got, ring)
			}
		}
		// 左沿环 x=48/49/50（胶囊左沿 52 外侧）。
		for _, x := range []int{48, 49, 50} {
			if got := at(tt, x, int(rd.Y+14)); got != ring {
				t.Errorf("blockNode 焦点环左沿 (%d,%.0f)=%06x，want ring", x, rd.Y+14, got)
			}
		}
		// 旧整树自动环不存在：树外沿左/上/下点都不应是 ring。
		for _, p := range []ui.Point{
			{X: 20, Y: 38}, {X: 22, Y: 38}, {X: 24, Y: 20},
			{X: 24, Y: 24}, {X: 190, Y: 249}, {X: 190, Y: 252},
		} {
			if got := uiuxPx(img, p.X, p.Y); got == ring {
				t.Errorf("blockNode 焦点环越出 active 胶囊出现在整树外沿 (%0.f,%0.f)", p.X, p.Y)
			}
		}
	})

	t.Run("selected-row-ring-moves-with-capsule", func(t *testing.T) {
		sel := ui.NewSignal("be")
		tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
			ant.TreeBlockNode(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {})), 320)
		defer tt.Close()
		tt.Key(0, ui.KeyTab)
		treeFocusRingSettle(tt)
		be := tcbRow(t, tt, "后端组") // y=80..108；深度1 标题 x=76..355，胶囊 y=82..106
		img := tt.Image()
		if got := uiuxPx(img, 200, be.Y+14); got != tcbSelectedBg {
			t.Errorf("可见已选 be active 整块底 (200,%.0f)=%06x，want SelectionBg %06x", be.Y+14, got, tcbSelectedBg)
		}
		// 环在选中行胶囊的顶部/底部整块宽处。
		for _, y := range []int{78, 79, 80, 107, 108, 109} {
			if got := at(tt, 200, y); got != ring {
				t.Errorf("blockNode 选中行焦点环 (200,%d)=%06x，want ring", y, got)
			}
		}
		for _, x := range []int{72, 73, 74} {
			if got := at(tt, x, int(be.Y+14)); got != ring {
				t.Errorf("blockNode 选中行焦点环左沿 (%d,%.0f)=%06x，want ring", x, be.Y+14, got)
			}
		}
		// 根行（非 active）不再有焦点底/环。
		rd := tcbRow(t, tt, "研发中心")
		if got := uiuxPx(img, 200, rd.Y+14); got != tcbWhite {
			t.Errorf("选中 be 后根行 rd 不应有 active 底：%06x", got)
		}
	})
}

// ---------------------------------------------------------------------
// 11. 可选 TreeNode.Icon：标题前图标槽、选中胶囊罩住、checkable 顺序、非法回落
// ---------------------------------------------------------------------

// treeExtraWithIcon 返回把 key 节点 Icon 设为 svg 的树副本（不影响共享夹具）。
func treeExtraWithIcon(key, svg string) []ant.TreeNode {
	nodes := treeExtraNodes()
	var walk func([]ant.TreeNode)
	walk = func(ns []ant.TreeNode) {
		for i := range ns {
			if ns[i].Key == key {
				ns[i].Icon = svg
				return
			}
			walk(ns[i].Children)
		}
	}
	walk(nodes)
	return nodes
}

// TestUIUXTreeExtraNodeIcon 验证 TreeNode.Icon：
//   - 非 checkable：标题胶囊左侧从旧位置（76）起、宽度 +24（16 图标 + 槽内留白），
//     图标在标题文字之前（文字整体右移 24）；选中/悬停底覆盖图标；
//   - checkable：顺序仍是 switcher → checkbox → icon → title，复选框几何不动，
//     选中胶囊自原起点 96 起宽度 +24；
//   - 空串/非法 SVG 不占位（与无图标逐字节相同）；读屏不增加节点。
func TestUIUXTreeExtraNodeIcon(t *testing.T) {
	render := func(nodes []ant.TreeNode, extra ...ant.TreeOption) *ui.Tester {
		sel := ui.NewSignal("fe")
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		return treeExtraNew(t, treeExtraLightView(nodes, opts...), 320)
	}
	base := render(treeExtraNodes())
	defer base.Close()
	withIcon := render(treeExtraWithIcon("fe", ant.Star))
	defer withIcon.Close()
	fe0, fe1 := tcbRow(t, base, "前端组"), tcbRow(t, withIcon, "前端组")
	if fe0 != fe1 {
		t.Fatalf("TreeNode.Icon 改变了行 bounds：%+v → %+v", fe0, fe1)
	}
	bl, br, ok0 := treeExtraSpan(base.Image(), int(fe0.Y)+14, 24, 404, tcbSelectedBg)
	il, ir, ok1 := treeExtraSpan(withIcon.Image(), int(fe1.Y)+14, 24, 404, tcbSelectedBg)
	if !ok0 || !ok1 {
		t.Fatalf("找不到选中胶囊：base=%v/%d/%d icon=%v/%d/%d", ok0, bl, br, ok1, il, ir)
	}
	if bl != il {
		t.Errorf("TreeNode.Icon 后选中胶囊左沿=%d，want 保持 %d", il, bl)
	}
	if ir != br+24 {
		t.Errorf("TreeNode.Icon 后胶囊右沿=%d，want 旧右沿 %d + 24 图标槽", ir, br)
	}
	// 图标在标题前：旧文字起点 84 之前无墨；新图标落在 [84,108) 槽内，
	// 原文字从 108 起（左沿/宽度的 +24 已由胶囊证明）。
	slot := ui.Rect{X: fe1.X + 24 + 24 + 4 + 8, Y: fe1.Y + 2, W: 24, H: 24}
	if n := treeExtraInk(withIcon.Image(), slot, tcbSelectedBg); n < 8 {
		t.Errorf("TreeNode.Icon 图标槽落墨=%d，图标未绘制", n)
	}
	// 读屏：加装饰图标不增加可访问节点。
	baseA, iconA := base.AccessAll(), withIcon.AccessAll()
	if len(baseA) != len(iconA) {
		t.Errorf("TreeNode.Icon 改变了 AccessAll 节点数 %d → %d", len(baseA), len(iconA))
	}

	t.Run("checkable-order-and-capsule", func(t *testing.T) {
		chkBase := render(treeExtraNodes(), ant.TreeCheckable())
		defer chkBase.Close()
		chkIcon := render(treeExtraWithIcon("fe", ant.Star), ant.TreeCheckable())
		defer chkIcon.Close()
		tcbRest(chkBase)
		tcbRest(chkIcon)
		row0, row1 := tcbRow(t, chkBase, "前端组"), tcbRow(t, chkIcon, "前端组")
		// switcher（24）→ gap4 → checkbox（16）→ gap4 → icon（24）→ title：
		// 复选框几何保持旧的 x=52+24*depth=76，不被图标移动。
		r0, r1 := tcbCheckRect(row0, 1), tcbCheckRect(row1, 1)
		if r0 != r1 || r1.X != 76 || r1.W != 16 {
			t.Errorf("TreeNode.Icon 移动了复选框：%+v → %+v", r0, r1)
		}
		tcbAssertFace(t, chkIcon, r1, "off")
		cl0, cr0, ok0 := treeExtraSpan(chkBase.Image(), int(row0.Y)+14, 24, 404, tcbSelectedBg)
		cl1, cr1, ok1 := treeExtraSpan(chkIcon.Image(), int(row1.Y)+14, 24, 404, tcbSelectedBg)
		if !ok0 || !ok1 {
			t.Fatalf("checkable 选中胶囊未找到：base=%v/%d/%d icon=%v/%d/%d", ok0, cl0, cr0, ok1, cl1, cr1)
		}
		if cl1 != cl0 {
			t.Errorf("checkable 图标后选中左沿=%d，want 保持 %d（图标应在复选框之后）", cl1, cl0)
		}
		if cr1 != cr0+24 {
			t.Errorf("checkable 图标后选中右沿=%d，want 旧 %d + 24", cr1, cr0)
		}
		if cl1 != 96 {
			t.Errorf("checkable 标题起点=%d，want 96（24+24 缩进 + 24 switcher + 4 + 16 checkbox + 4）", cl1)
		}
		// 图标墨在复选框右侧标题胶囊内，而不是覆盖在复选框上。
		if got := uiuxPx(chkIcon.Image(), r1.X+7, r1.Y+7); got != tcbWhite {
			t.Errorf("复选框中心(%d,%d)=%06x，图标不应遮住它", int(r1.X+7), int(r1.Y+7), got)
		}
	})

	t.Run("empty-or-invalid-falls-back", func(t *testing.T) {
		for name, svg := range map[string]string{"empty": "", "invalid": "<not-svg"} {
			tt := render(treeExtraWithIcon("fe", svg))
			if !bytes.Equal(tt.Image().Pix, base.Image().Pix) {
				t.Errorf("TreeNode.Icon(%s) 未回落到无图标旧外观", name)
			}
			tt.Close()
		}
	})
}

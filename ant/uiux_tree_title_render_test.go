package ant_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---- TreeTitleRender / TreeSelectTreeTitleRender 测试辅助 ----------------

// ttrThemeText 构造使用当前主题正文色、单行的自定义标题文字元素。
func ttrThemeText(prefix string) func(ant.TreeNode) ui.Element {
	return func(n ant.TreeNode) ui.Element {
		t := ui.Current().Theme()
		return ui.Text(prefix+n.Label).Style(
			s.TextColor(t.Text), s.SingleLine(true),
		)
	}
}

// ttrDangerText 构造使用当前主题危险色的自定义标题文字（纯视觉彩色标题）。
func ttrDangerText(prefix string) func(ant.TreeNode) ui.Element {
	return func(n ant.TreeNode) ui.Element {
		t := ui.Current().Theme()
		return ui.Text(prefix+n.Label).Style(
			s.TextColor(t.Danger), s.SingleLine(true),
		)
	}
}

// ttrTag 构造 antd Tag 形态的自定义标题（纯视觉，无自身命中块）。
func ttrTag(prefix string) func(ant.TreeNode) ui.Element {
	return func(n ant.TreeNode) ui.Element {
		return ant.Tag(prefix+n.Label, ant.TagPrimary())
	}
}

func ttrFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("未找到自定义标题文本 %q；Texts=%v", text, tt.Texts())
	}
	return r
}

func ttrClick(t *testing.T, tt *ui.Tester, text string) {
	t.Helper()
	tcbClickAt(tt, ttrFind(t, tt, text).Center())
}

func ttrTreeItemNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTreeItem {
			out = append(out, a.Name)
		}
	}
	return out
}

func ttrHash(t *testing.T, tt *ui.Tester) uint64 {
	t.Helper()
	return tcbImageHash(tt.Image())
}

// ---- 1. 默认/ nil / 零值回退：旧 Tree hash 与像素不变 ----------------------

// TestUIUXTreeTitleRenderDefaultUnchanged 锁定默认未传 TreeTitleRender：
// 旧 Tree（选中 fe + 默认展开）整图仍为 6a8d8d9d37b988d3；TreeTitleRender(nil)
// 与返回零值 Element 均回落旧 ui.Text(n.Label)；checkable 下 nil 也与默认
// 逐像素一致。
func TestUIUXTreeTitleRenderDefaultUnchanged(t *testing.T) {
	render := func(nodes []ant.TreeNode, extra ...ant.TreeOption) *ui.Tester {
		sel := ui.NewSignal("fe")
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		return treeExtraNew(t, treeExtraLightView(nodes, opts...), 260)
	}
	const oldHash = uint64(0x6a8d8d9d37b988d3)

	t.Run("old-hash", func(t *testing.T) {
		tt := render(tcbNodes())
		defer tt.Close()
		if got := ttrHash(t, tt); got != oldHash {
			t.Errorf("默认 Tree 整图 hash=%016x，want 旧基线 %016x", got, oldHash)
		}
	})

	t.Run("nil-option-and-nil-fn", func(t *testing.T) {
		tt := render(tcbNodes(), ant.TreeTitleRender(nil), nil)
		defer tt.Close()
		if got := ttrHash(t, tt); got != oldHash {
			t.Errorf("TreeTitleRender(nil) 后 hash=%016x，want 旧基线 %016x", got, oldHash)
		}
	})

	t.Run("zero-element-falls-back", func(t *testing.T) {
		calls := 0
		tt := render(tcbNodes(), ant.TreeTitleRender(func(ant.TreeNode) ui.Element {
			calls++
			return ui.Element{}
		}))
		defer tt.Close()
		if calls == 0 {
			t.Error("TreeTitleRender 回调未被调用")
		}
		if got := ttrHash(t, tt); got != oldHash {
			t.Errorf("返回零值 Element 未回退旧文字：hash=%016x，want 旧基线 %016x", got, oldHash)
		}
	})

	t.Run("checkable-nil-same-as-default", func(t *testing.T) {
		base := render(tcbNodes(), ant.TreeCheckable())
		defer base.Close()
		nilOpt := render(tcbNodes(), ant.TreeCheckable(), ant.TreeTitleRender(nil))
		defer nilOpt.Close()
		if got, want := ttrHash(t, nilOpt), ttrHash(t, base); got != want {
			t.Errorf("TreeCheckable 下 TreeTitleRender(nil) hash=%016x，want 默认 %016x", got, want)
		}
	})
}

// ---- 2. 自定义纯视觉标题：文字/Tag/彩色标题真实显示 ------------------------

// TestUIUXTreeTitleRenderVisualReplace 验证 TreeTitleRender 返回的 Element
// 替换旧标题文字并真实落墨：主题正文色 Text、antd Tag、主题危险色彩色 Text
// 均可在树行内找到且位于行 bounds；可见行的 fn 均被调用（不缓存）。
func TestUIUXTreeTitleRenderVisualReplace(t *testing.T) {
	render := func(sel *ui.Signal[string], fn func(ant.TreeNode) ui.Element) *ui.Tester {
		return treeExtraNew(t, treeExtraLightView(tcbNodes(),
			ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}),
			ant.TreeTitleRender(fn)), 260)
	}

	t.Run("theme-text-and-call-per-visible-row", func(t *testing.T) {
		sel := ui.NewSignal("")
		calls := map[string]int{}
		tt := render(sel, func(n ant.TreeNode) ui.Element {
			calls[n.Key]++
			return ttrThemeText("自定义:")(n)
		})
		defer tt.Close()
		for _, n := range tcbNodes() {
			key := n.Key
			if calls[key] < 1 {
				t.Errorf("可见节点 %s 的 TreeTitleRender 未调用：calls=%v", key, calls)
			}
			label := "自定义:" + n.Label
			if _, ok := tt.Find(label); !ok {
				t.Errorf("自定义标题 %q 未显示", label)
			}
		}
		// 旧文字节点不再作为标题存在时，图像必与默认不同（确有替换）。
		def := treeExtraNew(t, treeExtraLightView(tcbNodes(),
			ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {})), 260)
		defer def.Close()
		if ttrHash(t, tt) == ttrHash(t, def) {
			t.Error("TreeTitleRender 未改变旧标题像素")
		}
	})

	t.Run("tag", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := render(sel, ttrTag("标签:"))
		defer tt.Close()
		r := ttrFind(t, tt, "标签:前端组")
		row := tcbRow(t, tt, "前端组")
		if r.X < row.X || r.X+r.W > row.X+row.W || r.Y < row.Y || r.Y+r.H > row.Y+row.H {
			t.Errorf("Tag 标题 bounds=%+v 未落在前端组行 %+v 内", r, row)
		}
		if _, ok := tt.Find("标签:产品部"); !ok {
			t.Error("Tag 自定义标题未覆盖其他可见行")
		}
		// Tag 是纯视觉节点：点击 Tag 落回 Tree 行完成选择。
		tcbClickAt(tt, r.Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "fe" {
			t.Errorf("点纯视觉 Tag 自定义标题后 selected=%q，want fe", sel.Peek())
		}
	})

	t.Run("colored-text", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := render(sel, ttrDangerText("彩字:"))
		defer tt.Close()
		r := ttrFind(t, tt, "彩字:前端组")
		row := tcbRow(t, tt, "前端组")
		bg := uiuxPx(tt.Image(), row.X+row.W-40, row.Y+14)
		if ink := treeExtraInk(tt.Image(), r, bg); ink < 4 {
			t.Errorf("彩色标题 %+v 内落墨=%d，未绘制", r, ink)
		}
		// 彩色 Text 同样是纯视觉节点：点击落回行选中。
		r2 := ttrFind(t, tt, "彩字:后端组")
		tcbClickAt(tt, r2.Center())
		uiuxSelSettle(tt)
		if sel.Peek() != "be" {
			t.Errorf("点彩色自定义标题后 selected=%q，want be", sel.Peek())
		}
	})

	t.Run("option-is-lazy", func(t *testing.T) {
		calls := 0
		opt := ant.TreeTitleRender(func(n ant.TreeNode) ui.Element {
			calls++
			return ttrThemeText("懒:")(n)
		})
		if calls != 0 {
			t.Fatalf("TreeTitleRender option 期间调用了 fn %d 次（应在行构建时调用）", calls)
		}
		tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
			ant.TreeDefaultExpand(), ant.TreeSelected(ui.NewSignal("")),
			ant.TreeOnSelect(func(string) {}), opt), 260)
		defer tt.Close()
		if calls == 0 {
			t.Error("构建树行后 TreeTitleRender 回调仍未调用")
		}
		ttrFind(t, tt, "懒:前端组")
	})
}

// ---- 3. TreeNode.Icon 保留在自定义标题前，选中胶囊包住二者 ---------------

// TestUIUXTreeTitleRenderKeepsIconBeforeTitle 验证 TreeNode.Icon/treeNodeIcon
// 不被 titleRender 替换：图标槽仍有墨，自定义标题 bounds 位于图标槽之后；
// 选中胶囊同时罩住图标与自定义标题（左沿不变、右沿随自定义内容增长）。
func TestUIUXTreeTitleRenderKeepsIconBeforeTitle(t *testing.T) {
	nodes := tcbNodes()
	nodes[0].Children[0].Icon = ant.Star // fe
	sel := ui.NewSignal("fe")
	render := func(extra ...ant.TreeOption) *ui.Tester {
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		return treeExtraNew(t, treeExtraLightView(nodes, opts...), 260)
	}
	base := render()
	defer base.Close()
	custom := render(ant.TreeTitleRender(ttrThemeText("图标标题:")))
	defer custom.Close()
	fe0, fe1 := tcbRow(t, base, "前端组"), tcbRow(t, custom, "前端组")
	if fe0 != fe1 {
		t.Fatalf("TreeTitleRender 改变了行 bounds：%+v → %+v", fe0, fe1)
	}
	slot := ui.Rect{X: fe1.X + 24 + 24 + 4 + 8, Y: fe1.Y + 2, W: 24, H: 24}
	if n := treeExtraInk(custom.Image(), slot, tcbSelectedBg); n < 8 {
		t.Errorf("TreeNode.Icon 在 titleRender 下未绘制：图标槽落墨=%d", n)
	}
	b := ttrFind(t, custom, "图标标题:前端组")
	if b.X < slot.X+slot.W {
		t.Errorf("自定义标题 X=%.1f 未在图标槽之后（slot right=%.1f）", b.X, slot.X+slot.W)
	}
	l0, r0, ok0 := treeExtraSpan(base.Image(), int(fe0.Y)+14, 24, 430, tcbSelectedBg)
	l1, r1, ok1 := treeExtraSpan(custom.Image(), int(fe1.Y)+14, 24, 430, tcbSelectedBg)
	if !ok0 || !ok1 {
		t.Fatalf("选中胶囊未找到：base=%v/%d/%d custom=%v/%d/%d", ok0, l0, r0, ok1, l1, r1)
	}
	if l1 != l0 {
		t.Errorf("自定义标题后选中胶囊左沿=%d，want 保持图标前旧左沿 %d", l1, l0)
	}
	if r1 < int(b.X+b.W) || l1 > int(b.X) {
		t.Errorf("选中胶囊 [%d,%d] 未包住自定义标题 [%.0f,%.0f]", l1, r1, b.X, b.X+b.W)
	}
}

// ---- 3b. showLine 连线/缩进/叶子线在自定义标题下保持不变 ------------------

// TestUIUXTreeTitleRenderKeepsShowLine 验证 TreeShowLine 与 TreeTitleRender
// 同用时仍画既有连线：深度 1 的 fe 行祖先竖线（col35）、自身竖线（col59）与
// 叶子短横线（col64）仍是主题 Border；自定义标题真实显示在标题列。
func TestUIUXTreeTitleRenderKeepsShowLine(t *testing.T) {
	tt := treeExtraNew(t, treeExtraLightView(treeExtraNodes(),
		ant.TreeShowLine(), ant.TreeDefaultExpand(),
		ant.TreeSelected(ui.NewSignal("")), ant.TreeOnSelect(func(string) {}),
		ant.TreeTitleRender(ttrThemeText("连线:"))), 320)
	defer tt.Close()
	fe := tcbRow(t, tt, "前端组")
	for _, q := range []ui.Point{
		{X: 35, Y: fe.Y + 1},
		{X: 59, Y: fe.Y + 13},
		{X: 64, Y: fe.Y + 13},
	} {
		if got := uiuxPx(tt.Image(), q.X, q.Y); got != tcbBorder {
			t.Errorf("showLine + 自定义标题 (%0.f,%0.f)=%06x，want colorBorder %06x", q.X, q.Y, got, tcbBorder)
		}
	}
	b := ttrFind(t, tt, "连线:前端组")
	if b.X < 68 {
		t.Errorf("自定义标题 X=%.1f 与 showLine 缩进/叶子槽重叠", b.X)
	}
	if _, ok := tt.Find("连线:文档组"); !ok {
		t.Error("showLine 下深层自定义标题未显示")
	}
}

// ---- 4. 悬停/选中胶囊包住自定义标题 ---------------------------------------

// TestUIUXTreeTitleRenderCapsuleHover 验证自定义标题仍处在既有标题胶囊内：
// 已选行整块胶囊底（SelectionBg）包住自定义文本；悬停未选行时悬停底
// （SurfaceHover）铺在自定义标题胶囊上，移出后消退。
func TestUIUXTreeTitleRenderCapsuleHover(t *testing.T) {
	sel := ui.NewSignal("be")
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}),
		ant.TreeTitleRender(ttrThemeText("胶囊:"))), 260)
	defer tt.Close()

	be := tcbRow(t, tt, "后端组")
	bSel := ttrFind(t, tt, "胶囊:后端组")
	l, r, ok := treeExtraSpan(tt.Image(), int(be.Y)+14, 24, 430, tcbSelectedBg)
	if !ok {
		t.Fatal("自定义标题选中行未找到 SelectionBg 胶囊")
	}
	if bSel.X < float32(l) || bSel.X+bSel.W > float32(r) {
		t.Errorf("选中胶囊 [%d,%d] 未包住自定义标题 [%.0f,%.0f]", l, r, bSel.X, bSel.X+bSel.W)
	}

	fe := tcbRow(t, tt, "前端组")
	bHover := ttrFind(t, tt, "胶囊:前端组")
	hoverAt := ui.Point{X: bHover.X - 4, Y: fe.Y + 5}
	tt.MoveTo(hoverAt)
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if got := uiuxPx(tt.Image(), hoverAt.X, hoverAt.Y); got != tcbSurfaceHover {
		t.Errorf("悬停自定义标题胶囊 (%0.f,%0.f)=%06x，want SurfaceHover %06x", hoverAt.X, hoverAt.Y, got, tcbSurfaceHover)
	}
	tcbRest(tt)
	if got := uiuxPx(tt.Image(), hoverAt.X, hoverAt.Y); got == tcbSurfaceHover {
		t.Errorf("移出后自定义标题胶囊仍是 SurfaceHover")
	}
}

// ---- 5. blockNode：自定义标题胶囊铺满剩余宽度 ------------------------------

// TestUIUXTreeTitleRenderBlockNode 验证 TreeBlockNode 下自定义标题胶囊仍填满
// 行剩余宽度：已选行右侧空白是 SelectionBg，悬停未选行右侧空白是 SurfaceHover，
// 自定义标题同时可见。
func TestUIUXTreeTitleRenderBlockNode(t *testing.T) {
	sel := ui.NewSignal("fe")
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}),
		ant.TreeBlockNode(), ant.TreeTitleRender(ttrTag("块:"))), 260)
	defer tt.Close()
	fe := tcbRow(t, tt, "前端组")
	ttrFind(t, tt, "块:前端组")
	if got := uiuxPx(tt.Image(), 300, fe.Y+14); got != tcbSelectedBg {
		t.Errorf("blockNode 已选行右侧 (300,%.0f)=%06x，want SelectionBg %06x", fe.Y+14, got, tcbSelectedBg)
	}
	be := tcbRow(t, tt, "后端组")
	tt.MoveTo(ui.Point{X: 300, Y: be.Y + 14})
	tt.Frame()
	tt.Advance(260 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if got := uiuxPx(tt.Image(), 300, be.Y+14); got != tcbSurfaceHover {
		t.Errorf("blockNode 自定义标题悬停行右侧=%06x，want SurfaceHover %06x", got, tcbSurfaceHover)
	}
	ttrFind(t, tt, "块:后端组")
}

// ---- 6. RTL：自定义标题逻辑端镜像且点击仍选中 -----------------------------

// TestUIUXTreeTitleRenderRTL 验证 RTL 下自定义标题随逻辑起点移到右侧、行
// bounds 仍由 RowLabel 定位，点击自定义标题仍选中该行并触发 TreeOnSelect。
func TestUIUXTreeTitleRenderRTL(t *testing.T) {
	selLTR, selRTL := ui.NewSignal(""), ui.NewSignal("")
	ltr := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeDefaultExpand(), ant.TreeSelected(selLTR), ant.TreeOnSelect(func(string) {}),
		ant.TreeTitleRender(ttrThemeText("右到左:"))), 260)
	defer ltr.Close()
	feL := tcbRow(t, ltr, "前端组")
	bL := ttrFind(t, ltr, "右到左:前端组")
	if bL.X >= feL.X+feL.W/2 {
		t.Errorf("LTR 自定义标题 X=%.1f 应在行左半（行 %+v）", bL.X, feL)
	}

	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeDefaultExpand(), ant.TreeSelected(selRTL), ant.TreeOnSelect(func(string) {}),
		ant.TreeTitleRender(ttrThemeText("右到左:"))), 260, treeExtraRTL)
	defer tt.Close()
	feR := tcbRow(t, tt, "前端组")
	bR := ttrFind(t, tt, "右到左:前端组")
	if bR.X <= feR.X+feR.W/2 {
		t.Errorf("RTL 自定义标题 X=%.1f 应在行右半（行 %+v）", bR.X, feR)
	}
	if bR.X+bR.W > feR.X+feR.W+1 {
		t.Errorf("RTL 自定义标题超出行的逻辑起点：title=%+v row=%+v", bR, feR)
	}
	tcbClickAt(tt, bR.Center())
	tcbReplay(tt)
	if selRTL.Peek() != "fe" {
		t.Errorf("RTL 点击自定义标题后 selected=%q，want fe", selRTL.Peek())
	}
}

// ---- 7. 紧凑/暗色主题：自定义标题仍按行布局/真实落墨 -----------------------

// TestUIUXTreeTitleRenderThemes 验证紧凑档行高/布局与暗色主题下自定义标题
// 照常渲染、可点击；颜色取自 fn 返回元素自身的主题正文色。
func TestUIUXTreeTitleRenderThemes(t *testing.T) {
	t.Run("compact", func(t *testing.T) {
		sel := ui.NewSignal("")
		tt := treeExtraNew(t, treeExtraThemeView(
			func() *ant.AntToken { return ant.Light(ant.WithDensity(ant.Compact)) },
			tcbNodes(), ant.TreeDefaultExpand(), ant.TreeSelected(sel),
			ant.TreeOnSelect(func(string) {}), ant.TreeTitleRender(ttrThemeText("紧凑:"))), 220)
		defer tt.Close()
		fe := tcbRow(t, tt, "前端组")
		if fe.H != 21 {
			t.Errorf("紧凑档自定义标题行高=%.0f，want 21", fe.H)
		}
		b := ttrFind(t, tt, "紧凑:前端组")
		if b.X < fe.X || b.X+b.W > fe.X+fe.W {
			t.Errorf("紧凑档自定义标题 bounds=%+v 超出行 %+v", b, fe)
		}
		tcbClickAt(tt, b.Center())
		tcbReplay(tt)
		if sel.Peek() != "fe" {
			t.Errorf("紧凑档点击自定义标题 selected=%q，want fe", sel.Peek())
		}
	})

	t.Run("dark", func(t *testing.T) {
		tt := treeExtraNew(t, treeExtraThemeView(
			func() *ant.AntToken { return ant.Dark() },
			tcbNodes(), ant.TreeDefaultExpand(), ant.TreeTitleRender(ttrThemeText("暗色:"))), 260)
		defer tt.Close()
		fe := tcbRow(t, tt, "前端组")
		b := ttrFind(t, tt, "暗色:前端组")
		bg := uiuxPx(tt.Image(), 330, fe.Y+14)
		if bg == tcbWhite {
			t.Errorf("暗色主题背景仍为白色 #ffffff")
		}
		if ink := treeExtraInk(tt.Image(), b, bg); ink < 4 {
			t.Errorf("暗色下自定义标题 %+v 落墨=%d，颜色未随主题可用", b, ink)
		}
	})
}

// ---- 8. 点击自定义视觉选中；switcher 仍独立展开 ---------------------------

// TestUIUXTreeTitleRenderClickSelectsAndSwitcherExpands 验证纯视觉自定义标题
// 点击落回 Tree 行完成选择（不展开分支），switcher 仍独立切换展开且不改选中；
// 子行自定义标题点击也正常选中。
func TestUIUXTreeTitleRenderClickSelectsAndSwitcherExpands(t *testing.T) {
	sel := ui.NewSignal("")
	picked := ui.NewSignal("")
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeSelected(sel), ant.TreeOnSelect(func(k string) { picked.Set(k) }),
		ant.TreeTitleRender(ttrThemeText("点击:"))), 260)
	defer tt.Close()
	if tscHasRow(tt, "前端组") {
		t.Fatal("初始 rd 折叠时不应显示前端组")
	}
	// 点分支自定义标题：选中 rd，但不展开分支。
	ttrClick(t, tt, "点击:研发中心")
	uiuxSelSettle(tt)
	if sel.Peek() != "rd" || picked.Peek() != "rd" {
		t.Errorf("点自定义分支标题后 sel=%q picked=%q，want rd/rd", sel.Peek(), picked.Peek())
	}
	if tscHasRow(tt, "前端组") {
		t.Error("点分支自定义标题不应展开分支（展开归 switcher）")
	}
	// 点 switcher：展开 rd，选中仍 rd。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("点 switcher 未展开 rd")
	}
	if sel.Peek() != "rd" || picked.Peek() != "rd" {
		t.Errorf("点 switcher 改选中：sel=%q picked=%q，want rd/rd", sel.Peek(), picked.Peek())
	}
	// 点子行自定义标题：选中 fe。
	ttrClick(t, tt, "点击:前端组")
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || picked.Peek() != "fe" {
		t.Errorf("点自定义子标题后 sel=%q picked=%q，want fe/fe", sel.Peek(), picked.Peek())
	}
}

// ---- 9. 键盘与展开：自定义标题不改变树键盘/焦点模型 -----------------------

// TestUIUXTreeTitleRenderKeyboardNavigation 验证自定义标题下 Tab/→/←/↑↓
// 仍按 RowLabel/n.Label 驱动选中、展开与收起：Right 展开 rd、Right 进 fe、
// Down 到 be、Left 回 rd、Left 折叠；TreeOnSelect 同步。
func TestUIUXTreeTitleRenderKeyboardNavigation(t *testing.T) {
	sel := ui.NewSignal("rd")
	picked := ui.NewSignal("")
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeSelected(sel), ant.TreeOnSelect(func(k string) { picked.Set(k) }),
		ant.TreeTitleRender(ttrThemeText("键盘:"))), 260)
	defer tt.Close()
	if a, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "研发中心"); !ok || !a.Selected {
		t.Fatalf("初始 TreeItem 研发中心 Selected=%v ok=%v", a.Selected, ok)
	}
	tt.Key(0, ui.KeyTab)
	tcbReplay(tt)
	tt.Key(0, ui.KeyRight)
	tcbReplay(tt)
	if !tscHasRow(tt, "前端组") {
		t.Fatal("树聚焦 Right 未展开所选 rd")
	}
	tt.Key(0, ui.KeyRight)
	tcbReplay(tt)
	if sel.Peek() != "fe" || picked.Peek() != "fe" {
		t.Errorf("Right 进入子节点后 sel=%q picked=%q，want fe/fe", sel.Peek(), picked.Peek())
	}
	tt.Key(0, ui.KeyDown)
	tcbReplay(tt)
	if sel.Peek() != "be" || picked.Peek() != "be" {
		t.Errorf("Down 后 sel=%q picked=%q，want be/be", sel.Peek(), picked.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tcbReplay(tt)
	if sel.Peek() != "rd" {
		t.Errorf("Left 回父级后 selected=%q，want rd", sel.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	tcbReplay(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("对已选 rd 再次 Left 未折叠")
	}
	if _, ok := tt.Find("键盘:研发中心"); !ok {
		t.Error("折叠后根行自定义标题消失")
	}
}

// ---- 10. 读屏边界：RoleTreeItem/RowLabel 仍 Label，无自定义名/额外节点 -----

// TestUIUXTreeTitleRenderAriaBoundary 验证自定义标题文字不成为读屏名：与默认
// 树相比 AccessAll 节点数一致，RoleTreeItem 名称仍为各 n.Label；不存在名含
// 自定义标题的可访问节点（MyGo presentational 既有边界）。
func TestUIUXTreeTitleRenderAriaBoundary(t *testing.T) {
	sel := ui.NewSignal("")
	render := func(extra ...ant.TreeOption) *ui.Tester {
		opts := []ant.TreeOption{
			ant.TreeDefaultExpand(), ant.TreeSelected(sel), ant.TreeOnSelect(func(string) {}),
		}
		opts = append(opts, extra...)
		return treeExtraNew(t, treeExtraLightView(tcbNodes(), opts...), 260)
	}
	base := render()
	defer base.Close()
	custom := render(ant.TreeTitleRender(ttrThemeText("不应读屏:")))
	defer custom.Close()
	baseAll, customAll := base.AccessAll(), custom.AccessAll()
	if len(baseAll) != len(customAll) {
		t.Errorf("TreeTitleRender 改变 AccessAll 节点数：%d → %d", len(baseAll), len(customAll))
	}
	wantNames := []string{"研发中心", "前端组", "后端组", "产品部"}
	if got := ttrTreeItemNames(custom); strings.Join(got, "|") != strings.Join(wantNames, "|") {
		t.Errorf("自定义标题后 RoleTreeItem 名称=%v，want 仍为 Label %v", got, wantNames)
	}
	for _, a := range customAll {
		if strings.Contains(a.Name, "不应读屏") {
			t.Errorf("自定义标题文字进入了可访问名：%+v", a)
		}
	}
	if _, ok := uiuxSelAccessItem(custom, ui.RoleTreeItem, "前端组"); !ok {
		t.Error("自定义标题后按 Label 找不到 RoleTreeItem 前端组（RowLabel 失效）")
	}
}

// ---- 11. 交互块边界：Button 截获自身命中，不误触发行选择 -------------------

// TestUIUXTreeTitleRenderInteractiveButton 验证自定义标题里 Button 按 MyGo
// 最内层命中语义先吃点击：点 Button 只触发按钮 OnClick，不选中行、不触发
// TreeOnSelect；点同一标题的纯视觉文字仍落回行选中。
func TestUIUXTreeTitleRenderInteractiveButton(t *testing.T) {
	sel := ui.NewSignal("")
	picked := ui.NewSignal("")
	var buttonKeys []string
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeDefaultExpand(), ant.TreeSelected(sel),
		ant.TreeOnSelect(func(k string) { picked.Set(k) }),
		ant.TreeTitleRender(func(n ant.TreeNode) ui.Element {
			t := ui.Current().Theme()
			return ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
				ui.Text("访客:"+n.Label).Style(s.TextColor(t.Text), s.SingleLine(true))
				ant.Button("打开:"+n.Key, ant.ButtonText(), ant.OnClick(func() {
					buttonKeys = append(buttonKeys, n.Key)
				}))
			})
		})), 280)
	defer tt.Close()

	if err := tt.Click("打开:fe"); err != nil {
		t.Fatalf("未找到自定义标题内按钮：%v", err)
	}
	tcbReplay(tt)
	if len(buttonKeys) != 1 || buttonKeys[0] != "fe" {
		t.Errorf("点标题内 Button 的 OnClick 记录=%v，want [fe]", buttonKeys)
	}
	if sel.Peek() != "" || picked.Peek() != "" {
		t.Errorf("点标题内 Button 不应触发行选择：sel=%q picked=%q", sel.Peek(), picked.Peek())
	}
	// 同标题内的纯视觉文字没有命中块：点击落回行选中 be。
	ttrClick(t, tt, "访客:后端组")
	uiuxSelSettle(tt)
	if sel.Peek() != "be" || picked.Peek() != "be" {
		t.Errorf("点标题内纯视觉文字后 sel=%q picked=%q，want be/be", sel.Peek(), picked.Peek())
	}
	if len(buttonKeys) != 1 {
		t.Errorf("点纯视觉文字不应触发按钮：buttonKeys=%v", buttonKeys)
	}
}

// ---- 12. 调用时机：行构建/重建时调用；Dynamic/主题重建再次调用 ------------

// TestUIUXTreeTitleRenderRebuildCalls 验证 fn 不缓存节点身份：初始可见行各调
// 一次以上；Dynamic 版本信号触发重建、以及主题信号切到 Dark 的重建都会再次
// 调用全部可见行，并重新按当前主题构建的自定义标题真实显示。
func TestUIUXTreeTitleRenderRebuildCalls(t *testing.T) {
	rev := ui.NewSignal(0)
	theme := ui.NewSignal(ant.Light())
	calls := map[string]int{}
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ui.Dynamic(func() {
				_ = rev.Get()
				ant.Apply(theme.Get())
				ant.Tree(tcbNodes(), ant.TreeDefaultExpand(),
					ant.TreeTitleRender(func(n ant.TreeNode) ui.Element {
						calls[n.Key]++
						t := ui.Current().Theme()
						return ui.Text("重建:"+n.Label).Style(
							s.TextColor(t.Text), s.SingleLine(true),
						)
					}))
			})
		})
	}, 440, 280)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	total := func() int {
		n := 0
		for _, v := range calls {
			n += v
		}
		return n
	}
	checkVisibleCalled := func(stage string, min int) {
		t.Helper()
		for _, k := range []string{"rd", "fe", "be", "pm"} {
			if calls[k] < min {
				t.Errorf("%s：节点 %s 调用次数=%d，want ≥%d（calls=%v）", stage, k, calls[k], min, calls)
			}
		}
	}
	checkVisibleCalled("初始构建", 1)
	if _, ok := tt.Find("重建:前端组"); !ok {
		t.Fatal("初始自定义标题未显示")
	}

	beforeDynamic := total()
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	if total() <= beforeDynamic {
		t.Errorf("Dynamic 重建后 TreeTitleRender 未再次调用：总次数 %d → %d", beforeDynamic, total())
	}
	checkVisibleCalled("Dynamic 重建", 2)
	if _, ok := tt.Find("重建:前端组"); !ok {
		t.Fatal("Dynamic 重建后自定义标题未显示")
	}

	beforeTheme := total()
	theme.Set(ant.Dark())
	tt.Frame()
	tt.Frame()
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if total() <= beforeTheme {
		t.Errorf("主题重建后 TreeTitleRender 未再次调用：总次数 %d → %d", beforeTheme, total())
	}
	checkVisibleCalled("主题重建 Dark", 3)
	b := ttrFind(t, tt, "重建:前端组")
	fe := tcbRow(t, tt, "前端组")
	bg := uiuxPx(tt.Image(), 330, fe.Y+14)
	if bg == tcbWhite {
		t.Error("主题信号切 Dark 重建后背景仍为白，主题重建未生效")
	}
	if ink := treeExtraInk(tt.Image(), b, bg); ink < 4 {
		t.Errorf("Dark 重建后的自定义标题 %+v 落墨=%d，未按新主题重建", b, ink)
	}
}

// ---- 13. TreeCheckable：自定义标题与 checkbox/switcher 独立命中 ------------

// TestUIUXTreeTitleRenderCheckable 验证 TreeCheckable 下自定义标题：checkbox
// 点击只切勾选、不改选择；点自定义标题只选中、不改勾选；switcher 仍只展开/
// 折叠、不改勾选/选择，且三者命中区互相独立。
func TestUIUXTreeTitleRenderCheckable(t *testing.T) {
	set := ui.NewSet[string]()
	sel := ui.NewSignal("")
	picked := ui.NewSignal("")
	tt := treeExtraNew(t, treeExtraLightView(tcbNodes(),
		ant.TreeCheckable(), ant.TreeChecked(set), ant.TreeDefaultExpand(),
		ant.TreeSelected(sel), ant.TreeOnSelect(func(k string) { picked.Set(k) }),
		ant.TreeOnCheck(func(_, _ []string) {}),
		ant.TreeTitleRender(ttrThemeText("复选:"))), 280)
	defer tt.Close()
	fe := tcbRow(t, tt, "前端组")
	tcbClickAt(tt, tcbCheckRect(fe, 1).Center())
	tcbReplay(tt)
	if !set.PeekHas("fe") || set.PeekLen() != 1 {
		t.Fatalf("点自定义标题行的 checkbox 后 Set=%v，want {fe}", set.PeekKeys())
	}
	if sel.Peek() != "" || picked.Peek() != "" {
		t.Errorf("点 checkbox 不应改行选择：sel=%q picked=%q", sel.Peek(), picked.Peek())
	}
	ttrFind(t, tt, "复选:前端组")

	// 点自定义标题文字：只选中 fe，不改 Set。
	b := ttrFind(t, tt, "复选:前端组")
	tcbClickAt(tt, b.Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || picked.Peek() != "fe" {
		t.Errorf("点自定义标题后 sel=%q picked=%q，want fe/fe", sel.Peek(), picked.Peek())
	}
	if !set.PeekHas("fe") || set.PeekLen() != 1 {
		t.Errorf("点自定义标题改了勾选 Set=%v，want 仍 {fe}", set.PeekKeys())
	}

	// 点 switcher：展开/折叠 rd，不改 Set 与选中。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") {
		t.Error("点 switcher 应折叠 rd")
	}
	if !set.PeekHas("fe") || set.PeekLen() != 1 || sel.Peek() != "fe" {
		t.Errorf("switcher 改动勾选/选择：set=%v sel=%q", set.PeekKeys(), sel.Peek())
	}
}

// ---- 14. TreeSelect 旧单值透传：触发器摘要/关闭 hash 仍用 Label ------------

// TestUIUXTreeSelectTreeTitleRenderSingle 验证旧单值 TreeSelect 的
// TreeSelectTreeTitleRender：关闭态（空选择/选中 fe）hash 仍为旧基线
// 76367f88af74a6f2 / 648149a23b015df4（触发器摘要不变）；打开后树行显示自定
// 义标题，点自定义标题选中并收起；摘要/输入仍是节点 Label 而非自定义文字。
func TestUIUXTreeSelectTreeTitleRenderSingle(t *testing.T) {
	custom := ttrThemeText("自定:")
	empty := tscOldTester(t, ui.NewSignal(""), tcbNodes(),
		ant.TreeSelectTreeTitleRender(custom))
	if got := ttrHash(t, empty); got != 0x76367f88af74a6f2 {
		t.Errorf("旧单值空选择 + 自定义标题关闭态 hash=%016x，want 76367f88af74a6f2", got)
	}
	empty.Close()
	selFe := ui.NewSignal("fe")
	closed := tscOldTester(t, selFe, tcbNodes(),
		ant.TreeSelectTreeTitleRender(custom))
	if got := ttrHash(t, closed); got != 0x648149a23b015df4 {
		t.Errorf("旧单值选中 fe + 自定义标题关闭态 hash=%016x，want 648149a23b015df4", got)
	}
	closed.Close()

	sel := ui.NewSignal("")
	fired := 0
	tt := tscOldTester(t, sel, tcbNodes(),
		ant.TreeSelectTreeTitleRender(custom), ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	if got := tscTriggerName(t, tt); got != "选择部门" {
		t.Errorf("打开后触发器仍应显示 Placeholder 摘要：%q", got)
	}
	ttrFind(t, tt, "自定:研发中心")
	ttrFind(t, tt, "自定:产品部")
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Fatal("旧单值 TreeSelect 浮层点 switcher 未展开 rd")
	}
	b := ttrFind(t, tt, "自定:前端组")
	tcbClickAt(tt, b.Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || fired != 1 {
		t.Errorf("点击自定义标题后 sel=%q fired=%d，want fe/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("旧单值 click 自定义标题提交后浮层未关闭")
	}
	if got := tscTriggerName(t, tt); got != "前端组" {
		t.Errorf("提交后触发器/读屏摘要=%q，want Label 前端组（不是自定义标题）", got)
	}
	if _, ok := tt.Find("自定:前端组"); ok {
		t.Error("关闭后触发器区域不应残留自定义标题文本")
	}
}

// ---- 15. TreeSelectChecked 透传：摘要/策略/勾选/展开仍按既有语义 ----------

// TestUIUXTreeSelectTreeTitleRenderChecked 验证 TreeSelectChecked 透传：关闭
// 摘要仍 Label；打开后所有行显示自定义标题；点自定义标题按 Checked 行语义
// 切换勾选并更新 Label 摘要（不是自定义标题）；再点分支取消整支、switcher
// 展开折叠不影响 Set；默认策略/复选/键盘前高亮不变。
func TestUIUXTreeSelectTreeTitleRenderChecked(t *testing.T) {
	set := ui.NewSet("fe")
	fired := 0
	tt := tscTester(t, set, tcbNodes(),
		ant.TreeSelectTreeTitleRender(ttrThemeText("勾选:")),
		ant.TreeSelectTreeDefaultExpandAll(),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscAssertSummary(t, tt, "前端组")
	tscOpen(t, tt)
	if got := tscTriggerName(t, tt); got != "前端组" {
		t.Errorf("打开后 Checked 触发器摘要=%q，want Label 前端组（不是自定义标题）", got)
	}
	for _, n := range tcbNodes() {
		ttrFind(t, tt, "勾选:"+n.Label)
	}

	// 点自定义标题 be：按 Checked 行语义勾选 be（fe 已选 → 整支 rd 全选），
	// 浮层保持打开，摘要只显示 Label。
	b := ttrFind(t, tt, "勾选:后端组")
	tcbClickAt(tt, b.Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "rd", "fe", "be")
	if fired != 1 {
		t.Errorf("点自定义标题 be 后 OnChange=%d，want 1", fired)
	}
	if !tssPopupOpen(tt) {
		t.Error("Checked 点自定义标题后浮层不应关闭")
	}
	tscAssertSummary(t, tt, "前端组, 后端组")
	if strings.Contains(tscTriggerName(t, tt), "勾选:") {
		t.Errorf("Checked 摘要读取了自定义标题：%q", tscTriggerName(t, tt))
	}

	// 再点已全选分支的自定义标题 rd：取消整支（Set 空），摘要回退占位，仍打开。
	b2 := ttrFind(t, tt, "勾选:研发中心")
	tcbClickAt(tt, b2.Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set)
	if fired != 2 {
		t.Errorf("点自定义分支标题取消整支后 OnChange=%d，want 2", fired)
	}
	if !tssPopupOpen(tt) {
		t.Error("Checked 取消勾选后浮层不应关闭")
	}
	tscAssertSummary(t, tt, "选择部门")

	// switcher 折叠/展开 rd：只切展开，不改 Set、不关闭、不回调。
	rd := tcbRow(t, tt, "研发中心")
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if tscHasRow(tt, "前端组") || tscHasRow(tt, "后端组") {
		t.Error("Checked 浮层点 switcher 应折叠 rd")
	}
	if set.PeekLen() != 0 || fired != 2 || !tssPopupOpen(tt) {
		t.Errorf("switcher 改动 Set/关闭/回调：set=%v fired=%d open=%v", set.PeekKeys(), fired, tssPopupOpen(tt))
	}
	tcbClickAt(tt, ui.Point{X: rd.X + 12, Y: rd.Y + rd.H/2})
	uiuxSelSettle(tt)
	if !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") {
		t.Error("Checked 再次点 switcher 未展开 rd")
	}
	ttrFind(t, tt, "勾选:前端组")

	// 点自定义标题行内的 checkbox：仍只切勾选（此处勾上 fe）、不改行选择/
	// 摘要来源，浮层保持打开，摘要仍是 Label 前端组。
	fe := tcbRow(t, tt, "前端组")
	tcbClickAt(tt, tcbCheckRect(fe, 1).Center())
	uiuxSelSettle(tt)
	tcbSetEqual(t, set, "fe")
	if fired != 3 {
		t.Errorf("Checked 点 checkbox 后 OnChange=%d，want 3", fired)
	}
	if !tssPopupOpen(tt) {
		t.Error("Checked 点 checkbox 后浮层不应关闭")
	}
	tscAssertSummary(t, tt, "前端组")
}

// ---- 16. nil 忽略、旧策略摘要仍 Label、其他控件忽略 ------------------------

// TestUIUXTreeSelectTreeTitleRenderNilAndIgnored 验证 TreeSelectTreeTitleRender
// (nil) 忽略/旧 hash 不变（旧单值与 Checked 两入口）；nil 在非 nil 之后不覆盖
// 既有回调；其他控件传本选项保持像素/行为不变；Checked SHOW_PARENT 摘要仍 Label。
func TestUIUXTreeSelectTreeTitleRenderNilAndIgnored(t *testing.T) {
	t.Run("old-single-nil-hashes", func(t *testing.T) {
		empty := tscOldTester(t, ui.NewSignal(""), tcbNodes(),
			ant.TreeSelectTreeTitleRender(nil))
		if got := ttrHash(t, empty); got != 0x76367f88af74a6f2 {
			t.Errorf("nil 选项空选择 hash=%016x，want 76367f88af74a6f2", got)
		}
		empty.Close()
		sel := tscOldTester(t, ui.NewSignal("fe"), tcbNodes(),
			ant.TreeSelectTreeTitleRender(nil))
		if got := ttrHash(t, sel); got != 0x648149a23b015df4 {
			t.Errorf("nil 选项选中 fe hash=%016x，want 648149a23b015df4", got)
		}
		sel.Close()
	})

	t.Run("checked-nil-same-as-default", func(t *testing.T) {
		defH, defOpen := tscSceneHashes(t, []string{"fe"})
		nilH, nilOpen := tscSceneHashes(t, []string{"fe"}, ant.TreeSelectTreeTitleRender(nil))
		if nilH != defH || nilOpen != defOpen {
			t.Errorf("Checked nil 选项未忽略：closed %016x/%016x open %016x/%016x", nilH, defH, nilOpen, defOpen)
		}
	})

	t.Run("nil-after-non-nil-keeps-callback", func(t *testing.T) {
		tt := tscOldTester(t, ui.NewSignal(""), tcbNodes(),
			ant.TreeSelectTreeTitleRender(ttrThemeText("保留:")),
			ant.TreeSelectTreeTitleRender(nil))
		defer tt.Close()
		tscOpen(t, tt)
		ttrFind(t, tt, "保留:研发中心")
		ttrFind(t, tt, "保留:产品部")
	})

	t.Run("other-controls-ignore-option", func(t *testing.T) {
		render := func(extra ...ant.ControlOption) uint64 {
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(320)).Children(func() {
					opts := append([]ant.ControlOption{ant.ButtonText()}, extra...)
					ant.Button("无关控件", opts...)
				})
			}, 380, 120)
			tt.SetLocale("zh-Hans")
			tt.Frame()
			tt.Frame()
			defer tt.Close()
			return ttrHash(t, tt)
		}
		base := render()
		withOpt := render(ant.TreeSelectTreeTitleRender(ttrThemeText("不该用:")))
		if withOpt != base {
			t.Errorf("TreeSelectTreeTitleRender 影响非 TreeSelect 控件 hash：%016x vs %016x", withOpt, base)
		}
	})

	t.Run("checked-show-parent-summary-label", func(t *testing.T) {
		set := ui.NewSet("rd")
		tt := tscTester(t, set, tcbNodes(),
			ant.TreeSelectTreeTitleRender(ttrThemeText("策略:")),
			ant.TreeSelectShowCheckedStrategy(ant.TreeSelectShowParent))
		defer tt.Close()
		tscAssertSummary(t, tt, "研发中心")
	})
}

// ---- 17. ShowSearch 分支透传：过滤仍按 Label，不用自定义标题文本 ----------

// TestUIUXTreeSelectTreeTitleRenderShowSearch 验证 ShowSearch 内部 Tree 也透传
// TreeSelectTreeTitleRender：树行显示自定义标题；搜索过滤仍按 n.Label——
// 输入“组”命中并按 Label 过滤；输入自定义标题里的“自定”无命中（NoMatches）；
// 提交后输入框恢复显示 Label，不是自定义文字。
func TestUIUXTreeSelectTreeTitleRenderShowSearch(t *testing.T) {
	sel := ui.NewSignal("")
	fired := 0
	tt := tssTester(t, sel, tcbNodes(),
		ant.TreeSelectTreeTitleRender(ttrThemeText("自定:")),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tssOpen(t, tt)
	ttrFind(t, tt, "自定:研发中心")
	ttrFind(t, tt, "自定:产品部")

	// 自定义标题文本不是过滤数据源：输入“自定”应无命中。
	tt.Type("自定")
	tcbReplay(tt)
	if !tt.HasText(ant.DefaultLocale().NoMatches) {
		t.Errorf("输入自定义标题文字“自定”未显示 NoMatches；Texts=%v", tt.Texts())
	}
	if tscHasRow(tt, "研发中心") {
		t.Error("过滤不应按自定义标题文本命中树行")
	}
	tssBackspace(t, tt, "自定")
	if got := tssInputValue(t, tt); got != "" {
		t.Fatalf("退格清空后输入 Value=%q，want 空", got)
	}
	if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "产品部") {
		t.Fatal("清空查询后未恢复完整根行")
	}

	// 输入 Label 文本“组”：按 Label 命中并过滤，自定义标题随行重建显示。
	tt.Type("组")
	tcbReplay(tt)
	if !tscHasRow(tt, "研发中心") || !tscHasRow(tt, "前端组") || !tscHasRow(tt, "后端组") || tscHasRow(tt, "产品部") {
		t.Fatalf("按 Label 搜索“组”过滤视图异常：%+v", tt.AccessAll())
	}
	ttrFind(t, tt, "自定:前端组")
	ttrFind(t, tt, "自定:后端组")
	tt.Key(0, ui.KeyEnter)
	uiuxSelSettle(tt)
	if sel.Peek() != "fe" || fired != 1 {
		t.Errorf("ShowSearch Enter 提交后 sel=%q fired=%d，want fe/1", sel.Peek(), fired)
	}
	if got := tssInputValue(t, tt); got != "前端组" {
		t.Errorf("提交后输入值=%q，want Label 前端组（不是自定义标题）", got)
	}
}

// ---- 18. 旧单值外观透传选项与 TitleRender 组合：Line/Block/Expand/Switcher --

// TestUIUXTreeSelectTreeTitleRenderAppearanceOptions 验证
// TreeSelectTreeTitleRender 与既有 Tree 外观透传同时使用：DefaultExpandAll 展开
// 全部行、TreeLine 与 BlockNode 仍生效、SwitcherIcon 仍调用、自定义标题可见；
// 点自定义标题仍提交并关闭，摘要仍 Label。
func TestUIUXTreeSelectTreeTitleRenderAppearanceOptions(t *testing.T) {
	sel := ui.NewSignal("fe")
	fired := 0
	switcherCalls := 0
	tt := tscOldTester(t, sel, tcbNodes(),
		ant.TreeSelectTreeTitleRender(ttrThemeText("外观:")),
		ant.TreeSelectTreeLine(), ant.TreeSelectTreeBlockNode(),
		ant.TreeSelectTreeDefaultExpandAll(),
		ant.TreeSelectTreeSwitcherIcon(func(expanded bool) ui.Element {
			switcherCalls++
			return ui.Text("·")
		}),
		ant.OnChange(func() { fired++ }))
	defer tt.Close()
	tscOpen(t, tt)
	for _, name := range []string{"研发中心", "前端组", "后端组", "产品部"} {
		if !tscHasRow(tt, name) {
			t.Fatalf("TreeSelectTreeDefaultExpandAll 未展开显示 %s", name)
		}
		ttrFind(t, tt, "外观:"+name)
	}
	if switcherCalls == 0 {
		t.Error("TreeSelectTreeSwitcherIcon 未调用")
	}
	// BlockNode + selected fe：标题胶囊从标题起点铺到行右缘（SelectionBg）。
	feA, ok := uiuxSelAccessItem(tt, ui.RoleTreeItem, "前端组")
	if !ok {
		t.Fatal("未找到前端组 TreeItem")
	}
	if got := uiuxPx(tt.Image(), feA.Bounds.X+feA.Bounds.W-24, feA.Bounds.Y+14); got != tcbSelectedBg {
		t.Errorf("BlockNode 自定义标题已选行右缘=%06x，want SelectionBg %06x（行=%+v）", got, tcbSelectedBg, feA.Bounds)
	}
	b := ttrFind(t, tt, "外观:产品部")
	tcbClickAt(tt, b.Center())
	uiuxSelSettle(tt)
	if sel.Peek() != "pm" || fired != 1 {
		t.Errorf("点自定义标题后 sel=%q fired=%d，want pm/1", sel.Peek(), fired)
	}
	if tssPopupOpen(tt) {
		t.Error("提交后浮层未关闭")
	}
	if got := tscTriggerName(t, tt); got != "产品部" {
		t.Errorf("提交后触发器摘要=%q，want Label 产品部", got)
	}
}

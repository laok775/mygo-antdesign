package antmobile

import (
	"bytes"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxNewJumboLifecycleTester 构建带页脚标记的 JumboTabs，页内状态用
// uiuxTabsStateContent（首次访问时创建计数信号，重建归零）。
func uiuxNewJumboLifecycleTester(cur *ui.Signal[int], labels []string, built []int,
	force, destroy []bool) *ui.Tester {
	items := make([]JumboTab, len(labels))
	for i, label := range labels {
		items[i] = JumboTab{Title: label, Description: "说明"}
	}
	content := uiuxTabsStateContent(labels, built)
	return ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			opts := []JumboTabsOption{JumboTabsContent(content)}
			if force != nil {
				opts = append(opts, JumboTabsForceRender(force))
			}
			if destroy != nil {
				opts = append(opts, JumboTabsDestroyOnClose(destroy))
			}
			JumboTabs(cur, items, opts...)
			ui.Text("页脚标记")
		})
	}, 390, 520)
}

// TestUIUXMobileJumboTabsContentPersists 对齐 antd-mobile jumbo-tabs.js +
// utils/should-render.js 的默认语义：JumboTabsContent 首次访问构建一次，
// 切走后默认保活（页内计数保留、builder 不重复调用）；隐藏页不占布局、
// 不可点击/聚焦、不进入读屏树与 Tab 焦点链，切走时页内焦点离开；点击与
// 方向键在常驻面板下仍保持。
func TestUIUXMobileJumboTabsContentPersists(t *testing.T) {
	labels := []string{"甲页", "乙页", "丙页"}
	cur := ui.NewSignal(0)
	built := make([]int, len(labels))
	tt := uiuxNewJumboLifecycleTester(cur, labels, built, nil, nil)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if !slices.Equal(built, []int{1, 0, 0}) {
		t.Fatalf("首次构建应只调用当前页 builder: built=%v", built)
	}
	if !tt.HasText("甲页状态 0") {
		t.Fatalf("初始页内容缺失：%v", tt.Texts())
	}
	if tt.HasText("乙页状态 0") {
		t.Fatal("未访问的乙页不应显示")
	}
	if _, ok := tt.Find("乙页加一"); ok {
		t.Fatal("未访问的乙页节点不应可见/可查找")
	}
	if _, ok := tt.AccessNamed("乙页状态 0"); ok {
		t.Fatal("未访问的乙页不应进入读屏树")
	}
	if err := tt.Focus("乙页加一"); err == nil {
		t.Fatal("未访问的乙页控件不应可获得焦点")
	}
	if got := uiuxTabsPanelCount(tt); got != 1 {
		t.Fatalf("读屏树应只暴露当前一个 tabpanel: got=%d", got)
	}
	footerA, ok := tt.Find("页脚标记")
	if !ok {
		t.Fatal("找不到页脚标记")
	}

	// 甲页计数累加并持焦。
	if err := tt.Click("甲页加一"); err != nil {
		t.Fatalf("点击甲页加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("甲页状态 1") {
		t.Fatalf("甲页计数未更新：%v", tt.Texts())
	}
	if err := tt.Focus("甲页加一"); err != nil {
		t.Fatalf("甲页按钮不可聚焦: %v", err)
	}
	if !tt.Focused("甲页加一") {
		t.Fatal("甲页按钮应持有焦点")
	}

	// 切到乙页：甲页保活隐藏，焦点离开。
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("点击乙页页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if cur.Get() != 1 || built[1] != 1 {
		t.Fatalf("切到乙页应选中 1 且只构建一次: cur=%d built=%v", cur.Get(), built)
	}
	if !tt.HasText("乙页状态 0") {
		t.Fatalf("乙页首次访问内容缺失：%v", tt.Texts())
	}
	if tt.HasText("甲页状态 1") || tt.HasText("甲页加一") {
		t.Fatal("非当前甲页内容不可见")
	}
	if tt.Focused("甲页加一") {
		t.Fatal("切走后甲页按钮不应仍持有焦点")
	}
	if err := tt.Click("甲页加一"); err == nil {
		t.Fatal("隐藏的甲页按钮不应被点击命中")
	}
	if err := tt.Focus("甲页加一"); err == nil {
		t.Fatal("隐藏的甲页按钮不应可获得焦点")
	}
	if _, ok := tt.AccessNamed("甲页状态 1"); ok {
		t.Fatal("隐藏的甲页内容不应进入读屏树")
	}
	if _, ok := tt.AccessNamed("甲页加一"); ok {
		t.Fatal("隐藏的甲页按钮不应进入读屏树")
	}
	if got := uiuxTabsPanelCount(tt); got != 1 {
		t.Fatalf("读屏树应只暴露当前一个 tabpanel: got=%d", got)
	}
	footerB, ok := tt.Find("页脚标记")
	if !ok {
		t.Fatal("乙页激活后找不到页脚标记")
	}
	if footerB.Y <= footerA.Y+1 {
		t.Fatalf("当前页高度应随乙页更多内容下移：甲页 footerY=%.2f 乙页 footerY=%.2f", footerA.Y, footerB.Y)
	}

	// 乙页计数累加。
	if err := tt.Click("乙页加一"); err != nil {
		t.Fatalf("点击乙页加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("乙页状态 1") {
		t.Fatalf("乙页计数未更新：%v", tt.Texts())
	}

	// 切回甲页：不重建，计数保持 1；隐藏乙页不再占布局。
	if err := tt.Click("甲页"); err != nil {
		t.Fatalf("切回甲页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if cur.Get() != 0 {
		t.Fatalf("切回甲页后 cur=%d", cur.Get())
	}
	if built[0] != 1 || built[1] != 1 {
		t.Fatalf("切回已访问页不应重新调用 builder: built=%v", built)
	}
	if !tt.HasText("甲页状态 1") || tt.HasText("甲页状态 0") {
		t.Fatalf("切回甲页应保留局部状态 1：%v", tt.Texts())
	}
	if tt.HasText("乙页状态 1") {
		t.Fatal("切回甲页后乙页应隐藏")
	}
	footerA2, ok := tt.Find("页脚标记")
	if !ok {
		t.Fatal("切回甲页后找不到页脚标记")
	}
	if math.Abs(float64(footerA2.Y-footerA.Y)) > 0.5 {
		t.Fatalf("隐藏的乙页不应占布局：甲页首次 footerY=%.2f 切回后 footerY=%.2f", footerA.Y, footerA2.Y)
	}

	// Tab 键不能进入隐藏页；甲页按钮仍可聚焦。
	for k := 0; k < 8; k++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("乙页加一") {
			t.Fatal("隐藏乙页控件不应通过 Tab 获得焦点")
		}
	}
	if err := tt.Focus("甲页加一"); err != nil {
		t.Fatalf("切回后甲页按钮应仍可聚焦: %v", err)
	}
	if !tt.Focused("甲页加一") {
		t.Fatal("切回后甲页按钮应能重新获得焦点")
	}

	// 左右方向键切换并保留状态。
	if err := tt.Focus("甲页"); err != nil {
		t.Fatalf("聚焦甲页页签失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	tt.Frame()
	if cur.Get() != 1 || built[1] != 1 || !tt.HasText("乙页状态 1") {
		t.Fatalf("右方向键应切到已保活的乙页并保留状态 1: cur=%d built=%v texts=%v", cur.Get(), built, tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	tt.Frame()
	if cur.Get() != 0 || !tt.HasText("甲页状态 1") {
		t.Fatalf("左方向键应切回甲页并保留状态 1: cur=%d texts=%v", cur.Get(), tt.Texts())
	}

	// 外部改选中信号也按首次访问懒构建丙页。
	cur.Set(2)
	tt.Frame()
	tt.Frame()
	if built[2] != 1 || !tt.HasText("丙页状态 0") || tt.HasText("甲页状态 1") {
		t.Fatalf("外部切到丙页应首次构建并只显示丙页: built=%v texts=%v", built, tt.Texts())
	}
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("从丙页点击乙页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if built[1] != 1 || !tt.HasText("乙页状态 1") {
		t.Fatalf("点击切回乙页应保留状态且不重建: built=%v texts=%v", built, tt.Texts())
	}
	if !slices.Equal(built, []int{1, 1, 1}) {
		t.Fatalf("三页各访问一次后 builder 应各调用一次: built=%v", built)
	}
}

// TestUIUXMobileJumboTabsForceRender：对齐 JumboTabProps.forceRender。指定页
// 首帧即构建并保活，但非当前页仍隐藏（不占布局/不可聚焦/不可点击/不进读屏
// 树）；forceRender 与 destroyOnClose 同为 true 时以 ForceRender 为准。
func TestUIUXMobileJumboTabsForceRender(t *testing.T) {
	labels := []string{"甲页", "乙页", "丙页"}
	cur := ui.NewSignal(0)
	built := make([]int, len(labels))
	force := []bool{false, true, false}
	tt := uiuxNewJumboLifecycleTester(cur, labels, built, force, nil)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if !slices.Equal(built, []int{1, 1, 0}) {
		t.Fatalf("forceRender 应预构建乙页、不构建未访问的丙页: built=%v", built)
	}
	if !tt.HasText("甲页状态 0") {
		t.Fatalf("甲页当前内容缺失：%v", tt.Texts())
	}
	if tt.HasText("乙页状态 0") || tt.HasText("乙页加一") {
		t.Fatal("forceRender 预构建的非当前乙页仍应隐藏")
	}
	if _, ok := tt.AccessNamed("乙页状态 0"); ok {
		t.Fatal("forceRender 预构建的非当前乙页不应进入读屏树")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "乙页加一"); ok {
		t.Fatal("预构建的非当前乙页按钮不应进入读屏树")
	}
	if err := tt.Focus("乙页加一"); err == nil {
		t.Fatal("预构建的非当前乙页控件不应可获得焦点")
	}
	if err := tt.Click("乙页加一"); err == nil {
		t.Fatal("预构建的非当前乙页控件不应可点击")
	}
	if got := uiuxTabsPanelCount(tt); got != 1 {
		t.Fatalf("读屏树应只暴露当前一个 tabpanel: got=%d", got)
	}

	// 对照组：不传 forceRender 时相同内容首帧只构建甲页，页脚位置不变。
	ctrlCur := ui.NewSignal(0)
	ctrlBuilt := make([]int, len(labels))
	ctrl := uiuxNewJumboLifecycleTester(ctrlCur, labels, ctrlBuilt, nil, nil)
	defer ctrl.Close()
	ctrl.Frame()
	ctrl.Frame()
	if !slices.Equal(ctrlBuilt, []int{1, 0, 0}) {
		t.Fatalf("对照组应保持默认懒构建: built=%v", ctrlBuilt)
	}
	ctrlFooter, ok1 := ctrl.Find("页脚标记")
	forceFooter, ok2 := tt.Find("页脚标记")
	if !ok1 || !ok2 {
		t.Fatalf("找不到页脚标记: ctrl=%v force=%v", ok1, ok2)
	}
	if math.Abs(float64(forceFooter.Y-ctrlFooter.Y)) > 0.5 {
		t.Fatalf("预构建的隐藏乙页不应占布局：无force footerY=%.2f 有force footerY=%.2f", ctrlFooter.Y, forceFooter.Y)
	}

	// 切到乙页：不重建，显示预构建内容并累加状态；切走再切回仍保活。
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("点击乙页页签失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if cur.Get() != 1 || built[1] != 1 || !tt.HasText("乙页状态 0") {
		t.Fatalf("切到预构建乙页不应重建: cur=%d built=%v texts=%v", cur.Get(), built, tt.Texts())
	}
	if err := tt.Click("乙页加一"); err != nil {
		t.Fatalf("点击乙页加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("乙页状态 1") {
		t.Fatalf("乙页计数未更新：%v", tt.Texts())
	}
	if err := tt.Click("甲页"); err != nil {
		t.Fatalf("切回甲页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("乙页状态 1") {
		t.Fatal("forceRender 页非当前时仍应隐藏")
	}
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("再次切到乙页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if built[1] != 1 || !tt.HasText("乙页状态 1") {
		t.Fatalf("forceRender 页切回应保活: built=%v texts=%v", built, tt.Texts())
	}

	// forceRender 优先于 destroyOnClose（上游 ShouldRender 先判 forceRender）。
	cur2 := ui.NewSignal(0)
	built2 := make([]int, len(labels))
	both := uiuxNewJumboLifecycleTester(cur2, labels, built2,
		[]bool{false, true, false}, []bool{false, true, false})
	defer both.Close()
	both.Frame()
	both.Frame()
	if !slices.Equal(built2, []int{1, 1, 0}) {
		t.Fatalf("forceRender+destroyOnClose 首帧应只预构建乙页: built=%v", built2)
	}
	if err := both.Click("乙页"); err != nil {
		t.Fatalf("点击乙页失败: %v", err)
	}
	both.Frame()
	both.Frame()
	if err := both.Click("乙页加一"); err != nil {
		t.Fatalf("点击乙页加一失败: %v", err)
	}
	both.Frame()
	if err := both.Click("甲页"); err != nil {
		t.Fatalf("切回甲页失败: %v", err)
	}
	both.Frame()
	both.Frame()
	if err := both.Click("乙页"); err != nil {
		t.Fatalf("再次切到乙页失败: %v", err)
	}
	both.Frame()
	both.Frame()
	if built2[1] != 1 || !both.HasText("乙页状态 1") {
		t.Fatalf("forceRender 应优先于 destroyOnClose 保活: built=%v texts=%v", built2, both.Texts())
	}
}

// TestUIUXMobileJumboTabsDestroyOnClose：对齐 JumboTabProps.destroyOnClose。
// 为 true 的页切走后销毁面板，再切回调用 builder 重建（页内计数归零）；
// 为 false 的页仍默认保活。
func TestUIUXMobileJumboTabsDestroyOnClose(t *testing.T) {
	labels := []string{"甲页", "乙页"}
	cur := ui.NewSignal(0)
	built := make([]int, len(labels))
	destroy := []bool{true, false}
	tt := uiuxNewJumboLifecycleTester(cur, labels, built, nil, destroy)
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	if !slices.Equal(built, []int{1, 0}) {
		t.Fatalf("初始只应构建甲页: built=%v", built)
	}
	if !tt.HasText("甲页状态 0") {
		t.Fatalf("甲页初始内容缺失：%v", tt.Texts())
	}
	if err := tt.Click("甲页加一"); err != nil {
		t.Fatalf("点击甲页加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("甲页状态 1") {
		t.Fatalf("甲页计数未更新：%v", tt.Texts())
	}

	// 切到乙页：甲页销毁，乙页首次构建。
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("点击乙页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if cur.Get() != 1 || built[1] != 1 || built[0] != 1 {
		t.Fatalf("切到乙页时甲页应销毁、乙页应构建一次: cur=%d built=%v", cur.Get(), built)
	}
	if tt.HasText("甲页状态 1") || tt.HasText("甲页加一") {
		t.Fatal("destroyOnClose 后甲页内容不应保留/可见")
	}
	if _, ok := tt.Find("甲页加一"); ok {
		t.Fatal("destroyOnClose 后甲页节点应已销毁")
	}
	if _, ok := tt.AccessNamed("甲页状态 1"); ok {
		t.Fatal("destroyOnClose 后甲页不应进入读屏树")
	}

	// 乙页保活并累加。
	if err := tt.Click("乙页加一"); err != nil {
		t.Fatalf("点击乙页加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("乙页状态 1") {
		t.Fatalf("乙页计数未更新：%v", tt.Texts())
	}
	if err := tt.Click("甲页"); err != nil {
		t.Fatalf("切回甲页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if built[0] != 2 {
		t.Fatalf("切回 destroyOnClose 的甲页应重新构建一次: built=%v", built)
	}
	if !tt.HasText("甲页状态 0") || tt.HasText("甲页状态 1") {
		t.Fatalf("重建后的甲页应回到初始状态 0：%v", tt.Texts())
	}
	if tt.HasText("乙页状态 1") {
		t.Fatal("乙页非当前时应隐藏")
	}
	if err := tt.Click("乙页"); err != nil {
		t.Fatalf("再切到乙页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if built[1] != 1 || !tt.HasText("乙页状态 1") {
		t.Fatalf("destroyOnClose=false 的乙页应保持保活且不重建: built=%v texts=%v", built, tt.Texts())
	}
	// 再次离开/回到甲页：每次重建。
	if err := tt.Click("甲页"); err != nil {
		t.Fatalf("再次切回甲页失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if built[0] != 3 || !tt.HasText("甲页状态 0") || tt.HasText("甲页状态 1") {
		t.Fatalf("再次切回甲页应再次重建并从 0 开始: built=%v texts=%v", built, tt.Texts())
	}
	if built[1] != 1 {
		t.Fatalf("乙页 builder 不应被多余调用: built=%v", built)
	}
}

// uiuxRichFixture 描述三个富标题页签组件的一组公共输入。
type uiuxRichFixture struct {
	name     string
	items    []string
	shown    []string
	minExtra float32 // 页签宽 - 自定义文本宽：至少含侧内边距 + 图标 + 间距 + 徽标
	build    func(cur *ui.Signal[int], disabled []bool, title func(int) ui.Element, withTitle bool) ui.Element
}

func uiuxRichFixtures() []uiuxRichFixture {
	items := []string{"推荐", "订单", "我的"}
	shown := []string{"精选", "待办事项", "个人"}
	jumboItems := []JumboTab{
		{Title: items[0], Description: "每月自动续费"},
		{Title: items[1], Description: "每季自动续费"},
		{Title: items[2], Description: "每年自动续费"},
	}
	return []uiuxRichFixture{
		{
			name: "Tabs", items: items, shown: shown, minExtra: 54,
			build: func(cur *ui.Signal[int], disabled []bool, title func(int) ui.Element, withTitle bool) ui.Element {
				opts := []TabsOption{}
				if disabled != nil {
					opts = append(opts, TabsDisabled(disabled))
				}
				if withTitle {
					opts = append(opts, TabsTitleContent(title))
				}
				return Tabs(cur, items, opts...)
			},
		},
		{
			name: "CapsuleTabs", items: items, shown: shown, minExtra: 70,
			build: func(cur *ui.Signal[int], disabled []bool, title func(int) ui.Element, withTitle bool) ui.Element {
				opts := []CapsuleTabsOption{}
				if disabled != nil {
					opts = append(opts, CapsuleTabsDisabled(disabled))
				}
				if withTitle {
					opts = append(opts, CapsuleTabsTitleContent(title))
				}
				return CapsuleTabs(cur, items, opts...)
			},
		},
		{
			name: "JumboTabs", items: items, shown: shown, minExtra: 38,
			build: func(cur *ui.Signal[int], disabled []bool, title func(int) ui.Element, withTitle bool) ui.Element {
				opts := []JumboTabsOption{}
				if disabled != nil {
					opts = append(opts, JumboTabsDisabled(disabled))
				}
				if withTitle {
					opts = append(opts, JumboTabsTitleContent(title))
				}
				return JumboTabs(cur, jumboItems, opts...)
			},
		},
	}
}

// uiuxRichTitleNode 为每个页签构建 Icon + 继承色的自定义文本 + Badge 的标题。
func uiuxRichTitleNode(shown []string) func(int) ui.Element {
	badges := []string{"3", "", "12"}
	return func(i int) ui.Element {
		text := ""
		if i >= 0 && i < len(shown) {
			text = shown[i]
		}
		badge := ""
		if i >= 0 && i < len(badges) {
			badge = badges[i]
		}
		return ui.Row().Style(s.Gap(dip4), s.Align(s.Center)).Children(func() {
			Icon(IconStarFill, IconSizeDIP(16))
			if text != "" {
				ui.Text(text)
			}
			Badge(badge)
		})
	}
}

func uiuxRichAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// uiuxRichHasColor 在 rect 内找近似目标色的像素（容差容忍字形抗锯齿）。
func uiuxRichHasColor(tt *ui.Tester, r ui.Rect, c s.Color, tol int) bool {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if uiuxRichAbs(int(p.R)-int(c.R)) <= tol &&
				uiuxRichAbs(int(p.G)-int(c.G)) <= tol &&
				uiuxRichAbs(int(p.B)-int(c.B)) <= tol {
				return true
			}
		}
	}
	return false
}

// uiuxRichLumaRange 返回 rect 内像素 (R+G+B)/3 的最小/最大值，用来测
// 文字继承色与禁用 0.5 透明造成的明暗变化（不依赖字形精确命中某色）。
func uiuxRichLumaRange(tt *ui.Tester, r ui.Rect) (lo, hi int) {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	lo, hi = 256, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			lum := (int(p.R) + int(p.G) + int(p.B)) / 3
			if lum < lo {
				lo = lum
			}
			if lum > hi {
				hi = lum
			}
		}
	}
	return lo, hi
}

// uiuxRichCountBright 统计 rect 内三个通道都 >= threshold 的浅色像素数，
// 用来确认选中胶囊上的自定义文字确实继承为白字（背景主色不满足）。
func uiuxRichCountBright(tt *ui.Tester, r ui.Rect, threshold uint8) int {
	img := tt.Image()
	b := img.Bounds()
	x0 := int(math.Floor(float64(r.X)))
	x1 := int(math.Ceil(float64(r.X + r.W)))
	y0 := int(math.Floor(float64(r.Y)))
	y1 := int(math.Ceil(float64(r.Y + r.H)))
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R >= threshold && p.G >= threshold && p.B >= threshold {
				n++
			}
		}
	}
	return n
}

// uiuxRichCheckSelected 检查选中页签的自定义文本继承了选中色：Tabs /
// JumboTabs 为 Primary，CapsuleTabs 为白字（选中主色胶囊上的浅色字）。
func uiuxRichCheckSelected(t *testing.T, tt *ui.Tester, name string, r ui.Rect, light *MobileToken) {
	t.Helper()
	if name == "CapsuleTabs" {
		_, hi := uiuxRichLumaRange(tt, r)
		if n := uiuxRichCountBright(tt, r, 220); hi < 220 || n < 8 {
			t.Fatalf("CapsuleTabs 选中自定义文字应继承白字（主色底上）：hi=%d bright=%d bounds=%+v", hi, n, r)
		}
		return
	}
	if !uiuxRichHasColor(tt, r, light.Primary, 30) {
		t.Fatalf("%s 选中自定义文字应继承 Primary: bounds=%+v", name, r)
	}
	if uiuxRichHasColor(tt, r, light.Text, 16) {
		t.Fatalf("%s 选中自定义文字不应仍为普通文字色: bounds=%+v", name, r)
	}
}

// uiuxRichCheckIdle 检查非选中页签的自定义文本保持普通文字色。
func uiuxRichCheckIdle(t *testing.T, tt *ui.Tester, name string, r ui.Rect, light *MobileToken) {
	t.Helper()
	lo, hi := uiuxRichLumaRange(tt, r)
	if name == "CapsuleTabs" {
		if lo > 110 || hi < 220 {
			t.Fatalf("CapsuleTabs 非选中自定义文字应为正文色/浅底：luma=%d..%d bounds=%+v", lo, hi, r)
		}
		return
	}
	if !uiuxRichHasColor(tt, r, light.Text, 24) {
		t.Fatalf("%s 非选中自定义文字应继承正文色: bounds=%+v", name, r)
	}
	if uiuxRichHasColor(tt, r, light.Primary, 24) {
		t.Fatalf("%s 非选中自定义文字不应含主色: bounds=%+v", name, r)
	}
}

// TestUIUXMobileTabsRichTitle 验证 Tabs / CapsuleTabs / JumboTabs 的
// TitleContent：Icon+文字+Badge 真实布局并占据尺寸；items / JumboTab.Title
// 仍是 RoleTab Label 与读屏名；选中/非选中时自定义文字继承对应文字色（选中
// 主色/胶囊白字），禁用项整体 0.5 透明且不可切换；点击可见自定义文字、左右
// 方向键跨过禁用项仍能切换。JumboTabs 的 Description 仍保留在标题下方。
func TestUIUXMobileTabsRichTitle(t *testing.T) {
	light := Light()
	for _, f := range uiuxRichFixtures() {
		t.Run(f.name, func(t *testing.T) {
			cur := ui.NewSignal(0)
			disabled := []bool{false, false, true}
			tt := ui.NewTester(func() {
				Apply(Light())
				f.build(cur, disabled, uiuxRichTitleNode(f.shown), true)
			}, 390, 200)
			defer tt.Close()
			for i := 0; i < 6; i++ {
				tt.Frame()
			}

			// 读屏 Label 仍是原字符串，不是自定义可见文字。
			for i, label := range f.items {
				info, ok := tt.AccessByRole(ui.RoleTab, label)
				if !ok {
					t.Fatalf("找不到 RoleTab %q", label)
				}
				if info.Name != label {
					t.Fatalf("RoleTab Label 应为原字符串 %q，got %q", label, info.Name)
				}
				if info.Selected != (i == 0) {
					t.Fatalf("tab[%d] Selected=%v，want %v", i, info.Selected, i == 0)
				}
				if info.Disabled != (i == 2) {
					t.Fatalf("tab[%d] Disabled=%v，want %v", i, info.Disabled, i == 2)
				}
				if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
					t.Fatalf("tab[%d] bounds 无效: %+v", i, info.Bounds)
				}
			}
			if _, ok := tt.AccessByRole(ui.RoleTab, f.shown[0]); ok {
				t.Fatalf("可见自定义文字 %q 不应成为 RoleTab 的名字", f.shown[0])
			}

			textBounds := make([]ui.Rect, len(f.shown))
			for i, text := range f.shown {
				r, ok := tt.Find(text)
				if !ok || r.W <= 0 || r.H <= 0 {
					t.Fatalf("找不到自定义文字 %q 的 bounds: ok=%v r=%+v", text, ok, r)
				}
				textBounds[i] = r
			}
			// 每个页签宽度都应容下图标 + 间距 + 文本 + 徽标 + 侧内边距。
			for i, label := range f.items {
				info, _ := tt.AccessByRole(ui.RoleTab, label)
				if extra := info.Bounds.W - textBounds[i].W; extra < f.minExtra {
					t.Fatalf("%s tab[%d] 未为 Icon/Badge/间距留出足够宽度: tabW=%.2f textW=%.2f extra=%.2f want>=%.2f",
						f.name, i, info.Bounds.W, textBounds[i].W, extra, f.minExtra)
				}
			}
			// 非禁用项都画出了主题 Highlight 色 Badge。
			for _, i := range []int{0, 1} {
				info, _ := tt.AccessByRole(ui.RoleTab, f.items[i])
				if !uiuxRichHasColor(tt, info.Bounds, light.Highlight, 10) {
					t.Fatalf("%s tab[%d] 找不到主题 Highlight 色 Badge: bounds=%+v", f.name, i, info.Bounds)
				}
			}

			// 初始：idx0 选中，idx1 非选中；自定义文本颜色随选中态变化。
			uiuxRichCheckSelected(t, tt, f.name, textBounds[0], light)
			uiuxRichCheckIdle(t, tt, f.name, textBounds[1], light)

			// 禁用项整体 0.5 透明：正文文字明显变浅。
			idleLo, _ := uiuxRichLumaRange(tt, textBounds[1])
			disabledLo, _ := uiuxRichLumaRange(tt, textBounds[2])
			if disabledLo <= idleLo+40 {
				t.Fatalf("%s 禁用自定义标题应整体 0.5 透明变浅: idleLo=%d disabledLo=%d", f.name, idleLo, disabledLo)
			}

			if f.name == "JumboTabs" {
				for _, desc := range []string{"每月自动续费", "每季自动续费", "每年自动续费"} {
					if _, ok := tt.Find(desc); !ok {
						t.Fatalf("JumboTabs Description %q 应保留在标题下方", desc)
					}
				}
			}

			// 点击第二个页签的可见自定义文字：切换选中，RoleTab Label 不变，
			// 选中色移到 idx1，idx0 回到普通文字色。
			if err := tt.Click(f.shown[1]); err != nil {
				t.Fatalf("点击自定义标题 %q 失败: %v", f.shown[1], err)
			}
			for i := 0; i < 6; i++ {
				tt.Frame()
			}
			if cur.Get() != 1 {
				t.Fatalf("点击自定义标题后 cur=%d，want 1", cur.Get())
			}
			info0, ok0 := tt.AccessByRole(ui.RoleTab, f.items[0])
			info1, ok1 := tt.AccessByRole(ui.RoleTab, f.items[1])
			if !ok0 || !ok1 || info0.Selected || !info1.Selected {
				t.Fatalf("点击后选中语义应移到 idx1: ok0=%v info0=%+v ok1=%v info1=%+v", ok0, info0, ok1, info1)
			}
			if info1.Name != f.items[1] {
				t.Fatalf("点击后 RoleTab Label 应仍为 %q，got %q", f.items[1], info1.Name)
			}
			r0, ok := tt.Find(f.shown[0])
			if !ok {
				t.Fatalf("切换后找不到自定义文字 %q", f.shown[0])
			}
			r1, ok := tt.Find(f.shown[1])
			if !ok {
				t.Fatalf("切换后找不到自定义文字 %q", f.shown[1])
			}
			uiuxRichCheckIdle(t, tt, f.name, r0, light)
			uiuxRichCheckSelected(t, tt, f.name, r1, light)

			// 点击禁用页签的自定义文字不应切换。
			_ = tt.Click(f.shown[2])
			tt.Frame()
			if cur.Get() != 1 {
				t.Fatalf("点击禁用页签自定义标题不应改选中: cur=%d", cur.Get())
			}

			// 方向键仍从焦点页签切换并跳过禁用项：1 Right -> 0（跳过2），
			// 0 Left -> 1（跳过2）。
			if err := tt.Focus(f.items[1]); err != nil {
				t.Fatalf("聚焦第二个页签失败: %v", err)
			}
			tt.Frame()
			tt.Key(0, ui.KeyRight)
			for i := 0; i < 4; i++ {
				tt.Frame()
			}
			if cur.Get() != 0 {
				t.Fatalf("右方向键应跳过禁用项循环到 idx0: cur=%d", cur.Get())
			}
			if info, ok := tt.AccessByRole(ui.RoleTab, f.items[0]); !ok || !info.Selected {
				t.Fatalf("右方向键后 idx0 应为 selected: ok=%v info=%+v", ok, info)
			}
			tt.Key(0, ui.KeyLeft)
			for i := 0; i < 4; i++ {
				tt.Frame()
			}
			if cur.Get() != 1 {
				t.Fatalf("左方向键应跳过禁用项回到 idx1: cur=%d", cur.Get())
			}
			if info, ok := tt.AccessByRole(ui.RoleTab, f.items[1]); !ok || !info.Selected {
				t.Fatalf("左方向键后 idx1 应为 selected: ok=%v info=%+v", ok, info)
			}
		})
	}
}

// TestUIUXMobileTabsRichTitleStretchAndInk 验证自定义标题参与 Tabs 的尺寸
// 测量：stretch 等分剩余空间后铺满视口、页签首尾相接；auto 墨条宽度跟随
// 自定义标题槽的实际宽度（而非旧文字或页签整宽），并在拉伸后的页签内居中，
// 切换到更长自定义标题时墨条位置/宽度随测量更新且不崩。
func TestUIUXMobileTabsRichTitleStretchAndInk(t *testing.T) {
	items := []string{"首页", "订单详情", "我的"}
	shown := []string{"精选", "待办事项", "个人"}
	title := uiuxRichTitleNode(shown)
	newTT := func(opts ...TabsOption) (*ui.Tester, *ui.Signal[int]) {
		cur := ui.NewSignal(0)
		all := []TabsOption{TabsTitleContent(title)}
		all = append(all, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(cur, items, all...)
		}, 390, 140)
		for i := 0; i < 6; i++ {
			tt.Frame()
		}
		return tt, cur
	}
	compact, _ := newTT(TabsStretch(false))
	defer compact.Close()
	stretched, cur := newTT()
	defer stretched.Close()
	boundsFor := func(tt *ui.Tester, label string) ui.Rect {
		info, ok := tt.AccessByRole(ui.RoleTab, label)
		if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("找不到页签 %q 的 bounds: ok=%v info=%+v", label, ok, info)
		}
		return info.Bounds
	}
	var cBounds, sBounds [3]ui.Rect
	var compactTotal, stretchedTotal float32
	for i, label := range items {
		cBounds[i] = boundsFor(compact, label)
		sBounds[i] = boundsFor(stretched, label)
		compactTotal += cBounds[i].W
		stretchedTotal += sBounds[i].W
	}
	if compactTotal > 390-30 {
		t.Fatalf("自定义标题紧凑布局应留出可等分的剩余空间: total=%.2f", compactTotal)
	}
	if math.Abs(float64(stretchedTotal-390)) > 1 {
		t.Fatalf("自定义标题默认拉伸应铺满390px视口: total=%.2f bounds=%+v", stretchedTotal, sBounds)
	}
	extra := (390 - compactTotal) / float32(len(items))
	if extra < 10 {
		t.Fatalf("本样例应有明显剩余空间: compactTotal=%.2f extra=%.2f", compactTotal, extra)
	}
	for i := range items {
		if got, want := sBounds[i].W-cBounds[i].W, extra; math.Abs(float64(got-want)) > 0.25 {
			t.Fatalf("自定义标题页签[%d]应等分剩余空间: got+%.2f want+%.2f compact=%.2f stretch=%.2f",
				i, got, want, cBounds[i].W, sBounds[i].W)
		}
		if i > 0 {
			prevRight := sBounds[i-1].X + sBounds[i-1].W
			if math.Abs(float64(sBounds[i].X-prevRight)) > 0.25 {
				t.Fatalf("自定义标题拉伸页签应首尾相接: tab[%d] X=%.2f prevRight=%.2f", i, sBounds[i].X, prevRight)
			}
		}
	}

	// auto 墨条宽度跟随自定义标题槽实际宽：紧凑页签宽 - 左右 24 内边距。
	checkInk := func(headerBottom int, selected int) {
		t.Helper()
		minX, maxX, w := uiuxMobileTabsInk(stretched, headerBottom)
		if w == 0 {
			t.Fatalf("选中 tab[%d] 找不到主色墨条", selected)
		}
		wantGeom := cBounds[selected].W - 2*dip12
		if math.Abs(float64(float32(w)-(wantGeom-2))) > 1.5 {
			t.Fatalf("自定义标题 auto 墨条实心宽应跟随标题槽: got=%d want≈%.1f (compactTabW=%.2f)",
				w, wantGeom-2, cBounds[selected].W)
		}
		center := float32(minX+maxX+1) / 2
		tabCenter := sBounds[selected].X + sBounds[selected].W/2
		if math.Abs(float64(center-tabCenter)) > 2 {
			t.Fatalf("自定义标题 auto 墨条应在拉伸页签内居中: inkCenter=%.2f tabCenter=%.2f", center, tabCenter)
		}
	}
	headerBottom := int(sBounds[0].Y + sBounds[0].H)
	checkInk(headerBottom, 0)
	initialInk := func() int { _, _, w := uiuxMobileTabsInk(stretched, headerBottom); return w }()

	// 切到更长的自定义标题页签：墨条应收敛到新宽度与位置。
	if err := stretched.Click(shown[1]); err != nil {
		t.Fatalf("点击自定义标题 %q 失败: %v", shown[1], err)
	}
	if cur.Get() != 1 {
		t.Fatalf("点击后 cur=%d，want 1", cur.Get())
	}
	stretched.Frame()
	for i := 0; i < 120 && stretched.Animating(); i++ {
		stretched.Advance(16 * time.Millisecond)
		stretched.Frame()
	}
	if stretched.Animating() {
		t.Fatal("自定义标题墨条动画未停稳")
	}
	checkInk(headerBottom, 1)
	finalInk := func() int { _, _, w := uiuxMobileTabsInk(stretched, headerBottom); return w }()
	if finalInk <= initialInk {
		t.Fatalf("切换到更长自定义标题后墨条应随测量变宽: initial=%d final=%d", initialInk, finalInk)
	}
}

// TestUIUXMobileTabsRichTitleFallback 验证未传 TitleContent、传 nil Option、
// 或 builder 返回零值 Element 时都回退原 items / JumboTab.Title 文本渲染；
// 旧路径与显式 nil 应逐像素一致，既有文本尺寸/墨条路径不变。
func TestUIUXMobileTabsRichTitleFallback(t *testing.T) {
	for _, f := range uiuxRichFixtures() {
		t.Run(f.name, func(t *testing.T) {
			newTT := func(title func(int) ui.Element, withTitle bool) *ui.Tester {
				cur := ui.NewSignal(0)
				return ui.NewTester(func() {
					Apply(Light())
					f.build(cur, nil, title, withTitle)
				}, 390, 160)
			}
			base := newTT(nil, false)
			defer base.Close()
			nilOpt := newTT(nil, true)
			defer nilOpt.Close()
			zero := newTT(func(int) ui.Element { return ui.Element{} }, true)
			defer zero.Close()
			for i := 0; i < 6; i++ {
				base.Frame()
				nilOpt.Frame()
				zero.Frame()
			}
			if !bytes.Equal(base.Image().Pix, nilOpt.Image().Pix) {
				t.Fatal("显式 TitleContent(nil) 应与未传选项逐像素一致（回退旧文本）")
			}
			if !bytes.Equal(base.Image().Pix, zero.Image().Pix) {
				t.Fatal("TitleContent 返回零值 Element 应与旧文本路径逐像素一致")
			}
			for i, label := range f.items {
				info, ok := base.AccessByRole(ui.RoleTab, label)
				if !ok || info.Name != label {
					t.Fatalf("旧文本路径 RoleTab %q 缺失/改名: ok=%v info=%+v", label, ok, info)
				}
				if !zero.HasText(label) {
					t.Fatalf("零值 builder 应回退显示原文本 %q: texts=%v", label, zero.Texts())
				}
				if _, ok := zero.AccessByRole(ui.RoleTab, label); !ok {
					t.Fatalf("零值 builder 回退后 RoleTab %q 缺失", label)
				}
				if _, ok := zero.Find(f.shown[i]); ok {
					t.Fatalf("零值 builder 不应渲染自定义节点 %q", f.shown[i])
				}
			}
		})
	}
}

package antmobile

import (
	"math"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxTabsPersistVariant 让 Tabs 与 CapsuleTabs 共用同一组面板生命周期回归。
type uiuxTabsPersistVariant struct {
	name  string
	build func(cur *ui.Signal[int], labels []string, content func(int), force, destroy []bool)
}

var uiuxTabsPersistVariants = []uiuxTabsPersistVariant{
	{"Tabs", func(cur *ui.Signal[int], labels []string, content func(int), force, destroy []bool) {
		opts := []TabsOption{TabsContent(content)}
		if force != nil {
			opts = append(opts, TabsForceRender(force))
		}
		if destroy != nil {
			opts = append(opts, TabsDestroyOnClose(destroy))
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Tabs(cur, labels, opts...)
			ui.Text("页脚标记")
		})
	}},
	{"CapsuleTabs", func(cur *ui.Signal[int], labels []string, content func(int), force, destroy []bool) {
		opts := []CapsuleTabsOption{CapsuleTabsContent(content)}
		if force != nil {
			opts = append(opts, CapsuleTabsForceRender(force))
		}
		if destroy != nil {
			opts = append(opts, CapsuleTabsDestroyOnClose(destroy))
		}
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			CapsuleTabs(cur, labels, opts...)
			ui.Text("页脚标记")
		})
	}},
}

// uiuxTabsStateContent 在每页 builder 内部创建计数信号：builder 若被重建，
// 计数会回到 0，因此能直接暴露「切回旧页时状态丢失」。i>0 的页带额外行，
// 便于验证当前页高度随选中页变化、隐藏页不占布局。
func uiuxTabsStateContent(labels []string, built []int) func(int) {
	return func(i int) {
		built[i]++
		name := labels[i]
		count := ui.NewSignal(0)
		ui.Column().Children(func() {
			ui.Textf("%s状态 %d", name, count)
			ui.ButtonBase().Children(func() {
				ui.Text(name + "加一")
			}).OnClick(func() {
				count.Set(count.Get() + 1)
			})
			for k := 0; k < i*2; k++ {
				ui.Text(name + "附加行")
			}
		})
	}
}

func uiuxTabsPanelCount(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTabPanel {
			n++
		}
	}
	return n
}

// TestUIUXMobileTabsContentPersists 对齐 antd-mobile tabs.js +
// utils/should-render.js 的默认语义：页内容首次访问构建一次，切走后默认
// 保留挂载（局部计数信号仍是旧值，切回不重建）；未访问页不提前构建；非当前
// 页不占布局、不绘制、不可点/不可聚焦/不进读屏树，且切走时焦点离开页内控件；
// 当前页高度按该页内容计算；点击与左右方向键切换在常驻面板下仍正常。
func TestUIUXMobileTabsContentPersists(t *testing.T) {
	for _, v := range uiuxTabsPersistVariants {
		t.Run(v.name, func(t *testing.T) {
			labels := []string{"甲页", "乙页", "丙页"}
			cur := ui.NewSignal(0)
			built := make([]int, len(labels))
			tt := ui.NewTester(func() {
				Apply(Light())
				v.build(cur, labels, uiuxTabsStateContent(labels, built), nil, nil)
			}, 390, 520)
			defer tt.Close()
			tt.Frame()
			tt.Frame()

			// 默认懒构建：只有初始页调用 builder。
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

			// 甲页计数值累加到 1，并让页内按钮持焦。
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

			// 切到乙页：甲页保留但隐藏，焦点离开甲页控件。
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

			// 乙页同样累加到 1。
			if err := tt.Click("乙页加一"); err != nil {
				t.Fatalf("点击乙页加一失败: %v", err)
			}
			tt.Frame()
			if !tt.HasText("乙页状态 1") {
				t.Fatalf("乙页计数未更新：%v", tt.Texts())
			}

			// 切回甲页：不重建，计数保持 1；乙页隐藏且不再占布局。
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
				t.Fatalf("已访问但隐藏的乙页不应占布局：甲页首次 footerY=%.2f 切回后 footerY=%.2f", footerA.Y, footerA2.Y)
			}
			t.Logf("%s: built=%v panelNodes=%d 甲页footerY=%.2f 乙页footerY=%.2f 切回甲页footerY=%.2f",
				v.name, built, uiuxTabsPanelCount(tt), footerA.Y, footerB.Y, footerA2.Y)

			// 隐藏页内容不会通过 Tab 键进入焦点；焦点回到甲页按钮仍能工作。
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

			// 左右方向键切换仍正常（跳过未访问项照常构建）。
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

			// 外部改选中信号（非点击/键盘）也按首次访问懒构建丙页。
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
		})
	}
}

// TestUIUXMobileTabsForceRender：对齐 TabProps.forceRender。指定页首帧即
// 构建并保活，但非当前页仍隐藏、不占布局/不可聚焦/不进读屏树；切到该页不
// 重复构建、状态保留。forceRender 与 destroyOnClose 同为 true 时按上游
// ShouldRender 先判 forceRender，因此仍保留。
func TestUIUXMobileTabsForceRender(t *testing.T) {
	for _, v := range uiuxTabsPersistVariants {
		t.Run(v.name, func(t *testing.T) {
			labels := []string{"甲页", "乙页", "丙页"}
			cur := ui.NewSignal(0)
			built := make([]int, len(labels))
			force := []bool{false, true, false}
			tt := ui.NewTester(func() {
				Apply(Light())
				v.build(cur, labels, uiuxTabsStateContent(labels, built), force, nil)
			}, 390, 520)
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

			// 对照：相同内容不传 forceRender 的首帧。预构建的隐藏乙页不得改变布局。
			ctrlCur := ui.NewSignal(0)
			ctrlBuilt := make([]int, len(labels))
			ctrl := ui.NewTester(func() {
				Apply(Light())
				v.build(ctrlCur, labels, uiuxTabsStateContent(labels, ctrlBuilt), nil, nil)
			}, 390, 520)
			defer ctrl.Close()
			ctrl.Frame()
			ctrl.Frame()
			ctrlFooter, ok1 := ctrl.Find("页脚标记")
			forceFooter, ok2 := tt.Find("页脚标记")
			if !ok1 || !ok2 {
				t.Fatalf("找不到页脚标记: ctrl=%v force=%v", ok1, ok2)
			}
			if math.Abs(float64(forceFooter.Y-ctrlFooter.Y)) > 0.5 {
				t.Fatalf("预构建的隐藏乙页不应占布局：无force footerY=%.2f 有force footerY=%.2f", ctrlFooter.Y, forceFooter.Y)
			}
			if !slices.Equal(ctrlBuilt, []int{1, 0, 0}) {
				t.Fatalf("对照组应保持默认懒构建: built=%v", ctrlBuilt)
			}

			// 切到乙页：不重建，显示已构建内容并累加状态。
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

			// 切走再切回：forceRender 页保持状态且只构建过一次。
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
			both := ui.NewTester(func() {
				Apply(Light())
				v.build(cur2, labels, uiuxTabsStateContent(labels, built2),
					[]bool{false, true, false}, []bool{false, true, false})
			}, 390, 520)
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
		})
	}
}

// TestUIUXMobileTabsDestroyOnClose：对齐 TabProps.destroyOnClose。为 true 的
// 页切走后销毁面板，再切回调用 builder 重建（页内计数重置为 0）；为 false
// 的页仍默认保活。Tabs/CapsuleTabs 均验证。
func TestUIUXMobileTabsDestroyOnClose(t *testing.T) {
	for _, v := range uiuxTabsPersistVariants {
		t.Run(v.name, func(t *testing.T) {
			labels := []string{"甲页", "乙页"}
			cur := ui.NewSignal(0)
			built := make([]int, len(labels))
			destroy := []bool{true, false}
			tt := ui.NewTester(func() {
				Apply(Light())
				v.build(cur, labels, uiuxTabsStateContent(labels, built), nil, destroy)
			}, 390, 420)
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

			// 切到乙页：甲页 destroyOnClose=true 被销毁，乙页首次构建。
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

			// 乙页 destroyOnClose=false，累加后验证跨页保活。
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
			// 再次离开甲页/回到甲页：每次重建。
			tt.Frame()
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
		})
	}
}

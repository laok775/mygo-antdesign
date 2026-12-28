package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件守护 antd-mobile v5.43.0 Popup 的内容生命周期（utils/should-render.js、
// popup.js、popup-base-props.js）：默认 destroyOnClose=false 时首次显示后内容
// 节点保活（关闭只隐藏：不占布局/不绘制/不可聚焦点击/不读屏），再次打开沿用
// 同一节点并重播入场；PopupDestroyOnClose(true) 退场完成后卸载、重开重建；
// PopupForceRender(true) 首帧构建隐藏内容并在首次打开复用；二者同时为 true
// 时按上游先判 forceRender，内容保留。模态/焦点归还层与遮罩/弹层弹簧仍按每
// 次打开管理：关闭后背景可达、焦点回到触发元素，afterShow/afterClose 每轮准确。

// uiuxKeepaliveShell 建一个 390×480 的窗口：顶部「打开弹层」触发按钮、可点
// 的背景按钮、build 返回的弹层与页脚标记。返回前走两帧并设中文 Locale。
func uiuxKeepaliveShell(open *ui.Signal[bool], build func(), bgClicks *int) *ui.Tester {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Hex("#ffffff")),
		).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			Button("背景按钮", ButtonOnClick(func() {
				if bgClicks != nil {
					(*bgClicks)++
				}
			}))
			build()
			ui.Text("页脚标记")
		})
	}, 390, 480)
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	return tt
}

// uiuxKeepaliveRectNear 比较两个矩形在容差内一致（隐藏内容不应改变布局）。
func uiuxKeepaliveRectNear(a, b ui.Rect, tol float32) bool {
	return math.Abs(float64(a.X-b.X)) <= float64(tol) &&
		math.Abs(float64(a.Y-b.Y)) <= float64(tol) &&
		math.Abs(float64(a.W-b.W)) <= float64(tol) &&
		math.Abs(float64(a.H-b.H)) <= float64(tol)
}

// uiuxKeepaliveFocusedNames 返回当前持有辅助技术焦点的可见名字（可能为空）。
func uiuxKeepaliveFocusedNames(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Focused {
			out = append(out, a.Name)
		}
	}
	return out
}

// TestUIUXMobilePopupKeepAliveDefault 对齐上游默认 destroyOnClose=false：
//   - 首次打开前不构建内容；首次打开构建一次，关闭退场停稳后内容隐藏；
//   - 隐藏后不占布局、不绘制、不可点击/聚焦、不进读屏树，背景恢复可达且焦点
//     回到触发按钮；
//   - 重开复用同一内容节点：builder 不再调用，局部计数、Input 文本与
//     ScrollView 滚动位置保留；重开重播入场弹簧，afterShow/afterClose 每轮准确；
//   - 关闭静止后无残留 timer/请求帧。
func TestUIUXMobilePopupKeepAliveDefault(t *testing.T) {
	open := ui.NewSignal(false)
	var (
		built         int
		count         *ui.Signal[int]
		field         *ui.Signal[string]
		scroll        *ui.ScrollState
		shows, closes int
		bgClicks      int
	)
	content := func() {
		built++
		count = ui.NewSignal(0)
		field = ui.NewSignal("")
		scroll = ui.NewScrollState()
		ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
			ui.Textf("计数 %d", count)
			Button("计数加一", ButtonOnClick(func() { count.Set(count.Get() + 1) }))
			Input(field, InputAriaLabel("弹层输入"))
			ui.Textf("输入值 %s", field)
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(s.Fill), s.Height(100)).Children(func() {
				ui.Column().Children(func() {
					for i := 0; i < 12; i++ {
						ui.Textf("滚动行 %d", i).Style(s.Height(24))
					}
				})
			})
			Button("保活按钮", ButtonOnClick(func() {}))
		})
	}
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, content,
			PopupPositionOf(PopupBottom),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, &bgClicks)
	defer tt.Close()

	footer0, ok := tt.Find("页脚标记")
	if !ok {
		t.Fatal("找不到页脚标记")
	}
	if built != 0 {
		t.Fatalf("首次打开前不应构建内容: built=%d", built)
	}
	if tt.HasText("计数 0") || tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("初始关闭不应显示/动画: has=%v anim=%v timers=%d frame=%v",
			tt.HasText("计数 0"), tt.Animating(), tt.Timers(), tt.FrameRequested())
	}
	uiuxLifecycleIdle(t, tt, "默认 keepalive 初始关闭")

	// 首次打开：内容构建一次并播入场弹簧。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开弹层失败: %v", err)
	}
	if built != 1 || !tt.Animating() {
		t.Fatalf("首次打开应构建一次并播入场: built=%d anim=%v", built, tt.Animating())
	}
	if shows != 0 {
		t.Fatalf("入场首帧不应调用 afterShow: %d", shows)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if shows != 1 || closes != 0 {
		t.Fatalf("首次入场停稳 afterShow 应恰一次: shows=%d closes=%d", shows, closes)
	}
	if !tt.HasText("计数 0") {
		t.Fatalf("首次打开内容缺失: %v", tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "默认 keepalive 首次打开停稳")

	// 局部状态：计数 1、Input 文本、滚动位置。
	if err := tt.Click("计数加一"); err != nil {
		t.Fatalf("点击计数加一失败: %v", err)
	}
	tt.Frame()
	if !tt.HasText("计数 1") {
		t.Fatalf("局部计数未更新: %v", tt.Texts())
	}
	if err := tt.Focus("弹层输入"); err != nil {
		t.Fatalf("聚焦弹层输入失败: %v", err)
	}
	tt.Type("保活文本")
	tt.Frame()
	if !tt.HasText("输入值 保活文本") {
		t.Fatalf("Input 文本未写入: %v", tt.Texts())
	}
	row, ok := tt.Find("滚动行 2")
	if !ok {
		t.Fatalf("找不到滚动区文本: %v", tt.Texts())
	}
	for i := 0; i < 6 && scroll.Y() == 0; i++ {
		tt.Scroll(row.Center(), 0, 100)
		tt.Frame()
	}
	if scroll.Y() <= 0 {
		t.Fatalf("滚动区未滚动: Y=%v", scroll.Y())
	}
	scrollY := scroll.Y()

	// 关闭：退场弹簧运行；停稳后内容隐藏、背景恢复、焦点回到触发按钮。
	open.Set(false)
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("退场首帧不应 afterClose 且应仍在动画: closes=%d anim=%v", closes, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || shows != 1 {
		t.Fatalf("退场停稳 afterClose 应恰一次: closes=%d shows=%d", closes, shows)
	}
	if tt.HasText("计数 1") || tt.HasText("输入值 保活文本") || tt.HasText("滚动行 0") || tt.HasText("保活按钮") {
		t.Fatalf("隐藏后内容不应可见/被查找: texts=%v", tt.Texts())
	}
	if _, ok := tt.Find("保活按钮"); ok {
		t.Fatal("隐藏后内容不应可查找")
	}
	if _, ok := tt.AccessNamed("计数 1"); ok {
		t.Fatal("隐藏后内容不应进入读屏树")
	}
	if _, ok := tt.AccessNamed("保活按钮"); ok {
		t.Fatal("隐藏后按钮不应进入读屏树")
	}
	if err := tt.Click("保活按钮"); err == nil {
		t.Fatal("隐藏后内容不应可点击")
	}
	if err := tt.Focus("弹层输入"); err == nil {
		t.Fatal("隐藏后输入框不应可聚焦")
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("关闭停稳后焦点应归还触发按钮: %v", uiuxKeepaliveFocusedNames(tt))
	}
	if built != 1 {
		t.Fatalf("默认关闭不应销毁/重建内容: built=%d", built)
	}
	// 关闭停稳、afterClose 之后应完全静止：输入框失焦后 MyGo 的 caret 闪烁
	// 只会再跑完当前这一拍（最多 blinkInterval）便停止，不会持续重排；推进
	// 超过一拍后应无任何 timer、无请求帧。
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	uiuxLifecycleIdle(t, tt, "默认 keepalive 关闭停稳")
	footer1, ok := tt.Find("页脚标记")
	if !ok || !uiuxKeepaliveRectNear(footer0, footer1, 0.5) {
		t.Fatalf("隐藏内容不应占布局: footer0=%+v footer1=%+v ok=%v", footer0, footer1, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "背景按钮"); !ok {
		t.Fatal("关闭后背景按钮应恢复可达")
	}
	if err := tt.Click("背景按钮"); err != nil {
		t.Fatalf("关闭后背景按钮应可点击: %v", err)
	}
	if bgClicks != 1 {
		t.Fatalf("关闭后背景按钮点击未生效: %d", bgClicks)
	}
	// Tab 只在背景可达控件间循环，不能进入隐藏内容。
	if err := tt.Focus("打开弹层"); err != nil {
		t.Fatalf("聚焦触发按钮失败: %v", err)
	}
	for i := 0; i < 6; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		for _, name := range uiuxKeepaliveFocusedNames(tt) {
			if name != "打开弹层" && name != "背景按钮" {
				t.Fatalf("Tab #%d 进入隐藏内容/意外焦点: %q", i+1, name)
			}
		}
	}

	// 重开：同一内容节点复用，不重建；局部状态/输入/滚动保留；重播入场。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("重开弹层失败: %v", err)
	}
	if built != 1 {
		t.Fatalf("重开不应重新构建内容: built=%d", built)
	}
	if !tt.Animating() || shows != 1 {
		t.Fatalf("重开应重播入场且尚未 afterShow: anim=%v shows=%d", tt.Animating(), shows)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if shows != 2 || closes != 1 {
		t.Fatalf("重开入场停稳 afterShow 应再调一次: shows=%d closes=%d", shows, closes)
	}
	if !tt.HasText("计数 1") || !tt.HasText("输入值 保活文本") {
		t.Fatalf("重开应保留局部计数/Input 文本: %v", tt.Texts())
	}
	if math.Abs(float64(scroll.Y()-scrollY)) > 0.5 {
		t.Fatalf("重开应保留滚动位置: before=%v after=%v", scrollY, scroll.Y())
	}
	// 释放闭包变量引用，避免误报未使用。
	if count == nil || field == nil || scroll == nil {
		t.Fatal("状态信号未创建")
	}
	uiuxLifecycleIdle(t, tt, "默认 keepalive 重开停稳")

	// 再次关闭：afterClose 每轮一次，仍可重开。
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 2 || shows != 2 {
		t.Fatalf("第二次关闭 afterClose 应再调一次: closes=%d shows=%d", closes, shows)
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("第二次关闭焦点应归还触发按钮: %v", uiuxKeepaliveFocusedNames(tt))
	}
	uiuxLifecycleIdle(t, tt, "默认 keepalive 第二次关闭")
}

// TestUIUXMobilePopupKeepAliveCenter 覆盖 CenterPopup 共用同一保活状态机：
// 居中卡片关闭后内容隐藏、计数保留、重开不重建且重播入场、焦点归还。
func TestUIUXMobilePopupKeepAliveCenter(t *testing.T) {
	open := ui.NewSignal(false)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		CenterPopup(open, func() {
			built++
			n := ui.NewSignal(0)
			ui.Column().Style(s.AlignSelf(s.Stretch)).Children(func() {
				ui.Textf("居中计数 %d", n)
				Button("居中加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
			})
		},
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开居中弹层失败: %v", err)
	}
	uiuxLifecycleSettle(t, tt)
	if built != 1 || shows != 1 || !tt.HasText("居中计数 0") {
		t.Fatalf("首次打开 CenterPopup: built=%d shows=%d texts=%v", built, shows, tt.Texts())
	}
	if err := tt.Click("居中加一"); err != nil {
		t.Fatalf("点击居中加一失败: %v", err)
	}
	tt.Frame()
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || tt.HasText("居中计数 1") {
		t.Fatalf("CenterPopup 关闭后应隐藏且 afterClose=1: closes=%d has=%v", closes, tt.HasText("居中计数 1"))
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("CenterPopup 关闭后焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("重开 CenterPopup 失败: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("重开 CenterPopup 应重播入场弹簧")
	}
	uiuxLifecycleSettle(t, tt)
	if shows != 2 || built != 1 || !tt.HasText("居中计数 1") {
		t.Fatalf("重开应保活且 afterShow 再次调用: built=%d shows=%d texts=%v", built, shows, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "CenterPopup 保活重开后")
}

// TestUIUXMobilePopupKeepAliveInitialOpen 覆盖初始 open=true 的保活路径：
// 首帧直接显示终态（不播入场、不调 afterShow），关闭后内容隐藏并保留；
// 关闭后的 false→true 重开复用同一节点、保留局部状态并重播入场。
func TestUIUXMobilePopupKeepAliveInitialOpen(t *testing.T) {
	open := ui.NewSignal(true)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, func() {
			built++
			n := ui.NewSignal(0)
			ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Textf("初始计数 %d", n)
				Button("初始加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
			})
		},
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if built != 1 || shows != 0 || tt.Animating() {
		t.Fatalf("初始 open=true 应直接显示且不调 afterShow: built=%d shows=%d anim=%v", built, shows, tt.Animating())
	}
	if !tt.HasText("初始计数 0") {
		t.Fatalf("初始 open=true 应显示内容: %v", tt.Texts())
	}
	if err := tt.Click("初始加一"); err != nil {
		t.Fatalf("点击初始加一失败: %v", err)
	}
	tt.Frame()
	open.Set(false)
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("初始 open=true 关闭应走退场 ghost: closes=%d anim=%v", closes, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || shows != 0 || built != 1 || tt.HasText("初始计数 1") {
		t.Fatalf("初始 open=true 关闭停稳: closes=%d shows=%d built=%d has=%v",
			closes, shows, built, tt.HasText("初始计数 1"))
	}
	uiuxLifecycleIdle(t, tt, "初始 open=true 关闭停稳")

	open.Set(true)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("初始 open=true 关闭后重开应重播入场弹簧")
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if shows != 1 || built != 1 || !tt.HasText("初始计数 1") {
		t.Fatalf("重开应保活并 afterShow 一次: shows=%d built=%d texts=%v", shows, built, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "初始 open=true 重开后")
}

// TestUIUXMobilePopupDestroyOnClose 对齐 destroyOnClose=true：关闭退场完成
// 后内容销毁，重开重新构建（局部计数与 Input 文本重置）；退场过程中内容仍在；
// forceRender=false 时首次打开前不构建。afterShow/afterClose 每轮准确。
func TestUIUXMobilePopupDestroyOnClose(t *testing.T) {
	open := ui.NewSignal(false)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, func() {
			built++
			n := ui.NewSignal(0)
			field := ui.NewSignal("")
			ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Textf("销毁计数 %d", n)
				Button("销毁加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
				Input(field, InputAriaLabel("销毁输入"))
				ui.Textf("销毁输入值 %s", field)
			})
		},
			PopupDestroyOnClose(true),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if built != 0 || tt.HasText("销毁计数 0") {
		t.Fatalf("destroyOnClose 首次打开前不应构建: built=%d", built)
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开失败: %v", err)
	}
	uiuxLifecycleSettle(t, tt)
	if built != 1 || shows != 1 || !tt.HasText("销毁计数 0") {
		t.Fatalf("首次打开应构建并显示: built=%d shows=%d", built, shows)
	}
	if err := tt.Click("销毁加一"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("销毁输入"); err != nil {
		t.Fatalf("聚焦销毁输入失败: %v", err)
	}
	tt.Type("旧文本")
	tt.Frame()
	if !tt.HasText("销毁计数 1") || !tt.HasText("销毁输入值 旧文本") {
		t.Fatalf("状态未写入: %v", tt.Texts())
	}

	// 关闭：退场首帧/中间内容仍挂载（ghost），停稳后销毁。
	open.Set(false)
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("destroyOnClose 退场首帧: closes=%d anim=%v", closes, tt.Animating())
	}
	if built != 1 {
		t.Fatalf("退场尚未结束不应销毁内容: built=%d", built)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 {
		t.Fatalf("退场停稳 afterClose 应恰一次: %d", closes)
	}
	if tt.HasText("销毁计数 1") || tt.HasText("销毁输入值 旧文本") {
		t.Fatalf("退场停稳后内容应销毁/隐藏: %v", tt.Texts())
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("destroyOnClose 关闭后焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	uiuxLifecycleIdle(t, tt, "destroyOnClose 关闭后")

	// 重开：重新构建一次，状态重置。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("重开失败: %v", err)
	}
	uiuxLifecycleSettle(t, tt)
	if built != 2 || shows != 2 {
		t.Fatalf("destroyOnClose 重开应重建并 afterShow: built=%d shows=%d", built, shows)
	}
	if !tt.HasText("销毁计数 0") || tt.HasText("销毁计数 1") || tt.HasText("销毁输入值 旧文本") {
		t.Fatalf("destroyOnClose 重开后状态应重置: built=%d texts=%v", built, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "destroyOnClose 重开后")
}

// TestUIUXMobilePopupForceRender 对齐 forceRender=true：首帧即构建隐藏内容
// （不占布局/不绘制/不可点击聚焦/不读屏），布局与无 Popup 的对照一致；首次
// 打开复用（不再构建）并播入场；关闭后保持隐藏不销毁；重开保留状态仍不重建。
func TestUIUXMobilePopupForceRender(t *testing.T) {
	open := ui.NewSignal(false)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, func() {
			built++
			n := ui.NewSignal(0)
			ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Textf("预建计数 %d", n)
				Button("预建加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
				Button("预建按钮", ButtonOnClick(func() {}))
			})
		},
			PopupForceRender(true),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	// 对照：无 Popup 的同一布局。
	base := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开弹层", ButtonOnClick(func() {}))
			Button("背景按钮", ButtonOnClick(func() {}))
			ui.Text("页脚标记")
		})
	}, 390, 480)
	defer base.Close()
	base.Frame()
	base.Frame()

	if built != 1 {
		t.Fatalf("forceRender 首帧应构建一次隐藏内容: built=%d", built)
	}
	if tt.HasText("预建计数 0") || tt.HasText("预建按钮") {
		t.Fatalf("forceRender 隐藏内容不应显示/可查: %v", tt.Texts())
	}
	if _, ok := tt.Find("预建按钮"); ok {
		t.Fatal("forceRender 隐藏内容不应可查找")
	}
	if _, ok := tt.AccessNamed("预建计数 0"); ok {
		t.Fatal("forceRender 隐藏内容不应进入读屏树")
	}
	if _, ok := tt.AccessNamed("预建按钮"); ok {
		t.Fatal("forceRender 隐藏按钮不应进入读屏树")
	}
	if err := tt.Focus("预建按钮"); err == nil {
		t.Fatal("forceRender 隐藏按钮不应可聚焦")
	}
	if err := tt.Click("预建按钮"); err == nil {
		t.Fatal("forceRender 隐藏按钮不应可点击")
	}
	if tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("forceRender 初始隐藏不应有动画/残留: anim=%v timers=%d frame=%v",
			tt.Animating(), tt.Timers(), tt.FrameRequested())
	}
	// 隐藏预建内容不改变根布局：与无 Popup 对照的按钮/页脚矩形一致。
	for _, name := range []string{"打开弹层", "背景按钮", "页脚标记"} {
		a, okA := tt.Find(name)
		b, okB := base.Find(name)
		if !okA || !okB || !uiuxKeepaliveRectNear(a, b, 0.5) {
			t.Fatalf("forceRender 隐藏内容不应占布局 %q: got=%+v base=%+v ok=%v/%v", name, a, b, okA, okB)
		}
	}
	uiuxLifecycleIdle(t, tt, "forceRender 初始隐藏")

	// 首次打开：复用预建内容，不重建；播入场；afterShow 停稳一次。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开 forceRender 弹层失败: %v", err)
	}
	if built != 1 || !tt.Animating() {
		t.Fatalf("forceRender 首次打开应复用隐藏内容并播入场: built=%d anim=%v", built, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if built != 1 || shows != 1 || !tt.HasText("预建计数 0") {
		t.Fatalf("forceRender 首次打开后: built=%d shows=%d texts=%v", built, shows, tt.Texts())
	}
	if err := tt.Click("预建加一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("预建计数 1") {
		t.Fatalf("forceRender 计数未更新: %v", tt.Texts())
	}
	// 关闭：保持隐藏不销毁；afterClose 一次。
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || tt.HasText("预建计数 1") {
		t.Fatalf("forceRender 关闭后应隐藏且 afterClose=1: closes=%d has=%v", closes, tt.HasText("预建计数 1"))
	}
	if built != 1 {
		t.Fatalf("forceRender 关闭不应销毁内容: built=%d", built)
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("forceRender 关闭后焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	// 重开：仍复用，状态保留，afterShow 再调一次。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("重开 forceRender 失败: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("forceRender 重开应重播入场弹簧")
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if built != 1 || shows != 2 || !tt.HasText("预建计数 1") {
		t.Fatalf("forceRender 重开应保留状态且不重建: built=%d shows=%d texts=%v", built, shows, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "forceRender 重开后")
}

// TestUIUXMobilePopupForceRenderOverridesDestroy 对齐上游 ShouldRender：forceRender
// 优先于 destroyOnClose。二者同为 true 时，首帧预建隐藏内容；关闭退场完成后
// 仍保留（不销毁），重开复用不重建且状态保留。
func TestUIUXMobilePopupForceRenderOverridesDestroy(t *testing.T) {
	open := ui.NewSignal(false)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, func() {
			built++
			n := ui.NewSignal(0)
			ui.Column().Children(func() {
				ui.Textf("覆盖计数 %d", n)
				Button("覆盖加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
			})
		},
			PopupForceRender(true),
			PopupDestroyOnClose(true),
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if built != 1 || tt.HasText("覆盖计数 0") {
		t.Fatalf("forceRender+destroyOnClose 首帧应预建隐藏内容: built=%d", built)
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	uiuxLifecycleSettle(t, tt)
	if built != 1 || shows != 1 {
		t.Fatalf("首次打开应复用: built=%d shows=%d", built, shows)
	}
	if err := tt.Click("覆盖加一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || built != 1 || tt.HasText("覆盖计数 1") {
		t.Fatalf("forceRender 应优先于 destroyOnClose 保留内容: closes=%d built=%d has=%v",
			closes, built, tt.HasText("覆盖计数 1"))
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("关闭后焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if built != 1 || shows != 2 || !tt.HasText("覆盖计数 1") {
		t.Fatalf("重开应复用并保留状态: built=%d shows=%d texts=%v", built, shows, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "forceRender+destroyOnClose 重开后")
}

// TestUIUXMobilePopupKeepAliveReopenDuringExit 守护退场途中重开与保活的组合：
// 内容不重建、局部状态保留，旧 afterClose 取消，重开停稳后 afterShow 再次调用，
// 最终关闭 afterClose 只调用一次，焦点仍归还触发按钮。
func TestUIUXMobilePopupKeepAliveReopenDuringExit(t *testing.T) {
	open := ui.NewSignal(false)
	built, shows, closes := 0, 0, 0
	tt := uiuxKeepaliveShell(open, func() {
		Popup(open, func() {
			built++
			n := ui.NewSignal(0)
			ui.Column().Style(s.Width(s.Fill), s.AlignSelf(s.Stretch)).Children(func() {
				ui.Textf("途中计数 %d", n)
				Button("途中加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
			})
		},
			PopupAfterShow(func() { shows++ }),
			PopupAfterClose(func() { closes++ }),
		)
	}, nil)
	defer tt.Close()

	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	uiuxLifecycleSettle(t, tt)
	if shows != 1 || built != 1 {
		t.Fatalf("首轮打开: shows=%d built=%d", shows, built)
	}
	if err := tt.Click("途中加一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	open.Set(false)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("退场 50ms 应仍在动画且不调 afterClose: closes=%d anim=%v", closes, tt.Animating())
	}
	if !tt.HasText("途中计数 1") {
		t.Fatal("退场中内容应保持（保活），不应丢失")
	}
	// 退场尚未结束即重开。
	open.Set(true)
	tt.Frame()
	tt.Frame()
	if closes != 0 || shows != 1 {
		t.Fatalf("退场中重开首两帧不应有新生命周期回调: shows=%d closes=%d", shows, closes)
	}
	uiuxLifecycleSettle(t, tt)
	if closes != 0 {
		t.Fatalf("退场中重开应取消旧 afterClose: closes=%d", closes)
	}
	if shows != 2 || built != 1 || !tt.HasText("途中计数 1") {
		t.Fatalf("退场中重开停稳: shows=%d built=%d texts=%v", shows, built, tt.Texts())
	}
	uiuxLifecycleIdle(t, tt, "保活退场中重开后")
	// 最终关闭：afterClose 只调这次，焦点归还。
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || shows != 2 {
		t.Fatalf("最终关闭: closes=%d shows=%d", closes, shows)
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("最终关闭焦点应归还触发按钮: %v", uiuxKeepaliveFocusedNames(tt))
	}
	if built != 1 {
		t.Fatalf("全过程不应重建内容: built=%d", built)
	}
	uiuxLifecycleIdle(t, tt, "保活退场重开最终关闭")
}

// TestUIUXMobileDialogKeepAlive 覆盖 Dialog 继承 Popup 默认保活：DialogBody 内
// 计数/Input 在关闭→重开后保留、builder 不重跑；关闭后 Dialog 角色/内容隐藏且
// 不进读屏树，焦点归还触发按钮、背景可达；afterShow/afterClose 每轮准确
// （取消按钮与 Esc 两条关闭路径）；命令式 Dialog 的即时回收仍由既有用例守护。
func TestUIUXMobileDialogKeepAlive(t *testing.T) {
	open := ui.NewSignal(false)
	var (
		built             int
		shows, closes     int
		cancels, onCloses int
		bgClicks          int
	)
	tt := uiuxKeepaliveShell(open, func() {
		Dialog(open, "对话框标题", DialogContent("对话框正文"),
			DialogBody(func(body ui.Element) {
				built++
				n := ui.NewSignal(0)
				field := ui.NewSignal("")
				body.Children(func() {
					ui.Textf("对话框计数 %d", n)
					Button("对话框加一", ButtonOnClick(func() { n.Set(n.Get() + 1) }))
					Input(field, InputAriaLabel("对话框输入"))
					ui.Textf("对话框输入值 %s", field)
				})
			}),
			DialogOnCancel(func() { cancels++ }),
			DialogOnClose(func() { onCloses++ }),
			DialogAfterShow(func() { shows++ }),
			DialogAfterClose(func() { closes++ }),
		)
	}, &bgClicks)
	defer tt.Close()

	if built != 0 || tt.HasText("对话框计数 0") {
		t.Fatalf("Dialog 首次打开前不应构建: built=%d", built)
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开 Dialog 失败: %v", err)
	}
	if shows != 0 || !tt.Animating() {
		t.Fatalf("Dialog 打开首帧: shows=%d anim=%v", shows, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if shows != 1 || built != 1 || !tt.HasText("对话框计数 0") {
		t.Fatalf("Dialog 入场停稳: shows=%d built=%d", shows, built)
	}
	if err := tt.Click("对话框加一"); err != nil {
		t.Fatalf("点击对话框加一失败: %v", err)
	}
	if err := tt.Focus("对话框输入"); err != nil {
		t.Fatalf("聚焦对话框输入失败: %v", err)
	}
	tt.Type("对话文本")
	tt.Frame()
	if !tt.HasText("对话框计数 1") || !tt.HasText("对话框输入值 对话文本") {
		t.Fatalf("Dialog 局部状态未写入: %v", tt.Texts())
	}

	// 取消按钮关闭：退场停稳后内容隐藏、读屏不含 Dialog、焦点归还、背景可达。
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if open.Get() || cancels != 1 || onCloses != 1 || closes != 0 {
		t.Fatalf("取消关闭时机: open=%v cancels=%d onClose=%d afterClose=%d", open.Get(), cancels, onCloses, closes)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 || shows != 1 {
		t.Fatalf("Dialog 退场停稳 afterClose=1: closes=%d shows=%d", closes, shows)
	}
	if tt.HasText("对话框计数 1") || tt.HasText("对话框正文") || tt.HasText("对话框输入值 对话文本") {
		t.Fatalf("Dialog 关闭后内容不应可见/可查找: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "对话框标题"); ok {
		t.Fatal("Dialog 关闭后不应进入读屏树")
	}
	if _, ok := tt.AccessNamed("对话框输入值 对话文本"); ok {
		t.Fatal("Dialog 关闭后输入文本不应进入读屏树")
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("Dialog 关闭后焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	// 失焦 Input 的 caret 闪烁只再跑完当前一拍便停止，之后无 timer/帧。
	tt.Advance(600 * time.Millisecond)
	tt.Frame()
	uiuxLifecycleIdle(t, tt, "Dialog 保活关闭后")
	if err := tt.Click("背景按钮"); err != nil {
		t.Fatalf("Dialog 关闭后背景应可点击: %v", err)
	}
	if bgClicks != 1 {
		t.Fatalf("Dialog 关闭后背景点击未生效: %d", bgClicks)
	}
	if built != 1 {
		t.Fatalf("Dialog 默认保活不应销毁内容: built=%d", built)
	}

	// 重开：同一内容保留，不重建；重播入场；Esc 关闭这一轮再触发 afterClose。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("重开 Dialog 失败: %v", err)
	}
	if built != 1 || !tt.Animating() {
		t.Fatalf("Dialog 重开应复用并重播入场: built=%d anim=%v", built, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if shows != 2 || closes != 1 || built != 1 {
		t.Fatalf("Dialog 重开停稳: shows=%d closes=%d built=%d", shows, closes, built)
	}
	if !tt.HasText("对话框计数 1") || !tt.HasText("对话框输入值 对话文本") {
		t.Fatalf("Dialog 重开应保留计数/Input 文本: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if open.Get() || cancels != 2 || onCloses != 2 {
		t.Fatalf("Dialog Esc 应立即关闭: open=%v cancels=%d onClose=%d", open.Get(), cancels, onCloses)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 2 || shows != 2 {
		t.Fatalf("Dialog Esc 退场停稳 afterClose 应再调一次: closes=%d shows=%d", closes, shows)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "对话框标题"); ok || tt.HasText("对话框正文") {
		t.Fatalf("Dialog 第二次关闭后仍可见/可读: %v", tt.Texts())
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("Dialog 第二次关闭焦点应归还: %v", uiuxKeepaliveFocusedNames(tt))
	}
	uiuxLifecycleIdle(t, tt, "Dialog 保活第二次关闭后")
}

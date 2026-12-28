package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Round257 §2：Popup 家族遮罩打开时要像 antd-mobile 的 useInnerVisible +
// maskSpring 一样从 opacity 0 淡入，关闭仍由 Exit 淡出。旧实现只有 Exit，
// 打开第一帧遮罩就是终态 345；这些测试对"首帧明显高于终态、中间帧介于两者、
// 稳定=终态"逐帧断言，旧实现必失败。
//
// 注意：Enter(Opacity 0) 的挂载帧遮罩 opacity 为 0（shade=765=底色），按
// MyGo 语义该帧整体不可命中；推进 1 帧后（shade≈753）遮罩已可点击。测试里
// 所有"入场中/打开后点击遮罩"的断言都先等一帧，不要求产品退回无入场动画。

func uiuxPopupWhite(tt *ui.Tester) {
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
}

// uiuxPopupFirstBrightY 与 uiuxMobilePopupFirstBrightY 语义相同，但整列只
// Render 一次截图（Tester.Image 每次都会重渲染整帧，逐像素调用代价高）。
func uiuxPopupFirstBrightY(tt *ui.Tester, x int) int {
	img := tt.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		p := img.RGBAAt(x, y)
		if p.R >= 245 && p.G >= 245 && p.B >= 245 {
			return y
		}
	}
	return b.Max.Y
}

func uiuxPopupSettle(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for waited := 0; waited < 1600 && tt.Animating(); waited += 16 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Popup 弹簧动画 1600ms 内未停稳")
	}
}

// TestUIUXMobilePopupMaskFadeIn 覆盖底部 Popup：遮罩淡入逐帧、body 滑入、
// 停稳后点遮罩关闭、关闭遮罩淡出/body 滑出/回底色与焦点归还。
func TestUIUXMobilePopupMaskFadeIn(t *testing.T) {
	const (
		white = 765 // 3×255 纯白底
		final = 345 // 0.55 黑叠白：3×115
	)
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true),
				PopupOnClose(func() { closed++ }))
		})
	}, 390, 300)
	defer tt.Close()
	uiuxPopupWhite(tt)
	if got := uiuxMobilePopupShade(tt, 195, 30); got != white {
		t.Fatalf("初始底色 shade=%d, want %d", got, white)
	}

	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开 Bottom Popup 失败: %v", err)
	}
	if !open.Get() || !tt.Animating() {
		t.Fatalf("打开后应处于入场动画: open=%v anim=%v", open.Get(), tt.Animating())
	}
	// Click 的帧里层已挂载、Enter 已生效但 opacity 仍为 0：此时遮罩应是底色
	// 而不是终态（旧实现此处直接 345）。
	mountShade := uiuxMobilePopupShade(tt, 195, 30)
	if mountShade < 600 {
		t.Fatalf("打开挂载帧遮罩应仍在起点（明显高于终态 %d）: shade=%d", final, mountShade)
	}
	// 再推进一帧：body 已开始滑入，遮罩 opacity 已大于 0 且仍远高于终态。
	tt.Frame()
	firstShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade < 600 {
		t.Fatalf("打开首帧遮罩应明显高于终态 %d（旧实现首帧即 345）: shade=%d", final, firstShade)
	}
	if !tt.Animating() {
		t.Fatal("打开首帧应仍在入场动画（body 滑入 + 遮罩淡入）")
	}
	first, ok := tt.Find("弹层内容")
	if !ok {
		t.Fatal("打开首帧找不到 Popup body")
	}

	// 50ms 中间帧：遮罩在首帧与终态之间；body 已向上滑入。
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	midShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade <= midShade || midShade <= final {
		t.Fatalf("入场遮罩应逐帧由亮变暗: first=%d mid=%d final=%d", firstShade, midShade, final)
	}
	if !tt.Animating() {
		t.Fatal("入场 50ms 应仍在动画")
	}
	mid, ok := tt.Find("弹层内容")
	if !ok {
		t.Fatal("入场 50ms 找不到 Popup body")
	}
	if first.Y <= mid.Y+5 {
		t.Fatalf("Bottom Popup body 入场应向上滑: first=%+v mid=%+v", first, mid)
	}

	// 停稳：遮罩恰为终态，body 继续上收并贴底。
	uiuxPopupSettle(t, tt)
	tt.Frame()
	settledShade := uiuxMobilePopupShade(tt, 195, 30)
	if settledShade != final {
		t.Fatalf("停稳遮罩 shade=%d, want %d", settledShade, final)
	}
	settled, ok := tt.Find("弹层内容")
	if !ok {
		t.Fatal("停稳后找不到 Popup body")
	}
	if mid.Y <= settled.Y {
		t.Fatalf("Bottom Popup body 终态应继续向上收束: mid=%+v settled=%+v", mid, settled)
	}
	settledTop := uiuxPopupFirstBrightY(tt, 5)
	t.Logf("Popup mask enter: mount=%d first=%d mid=%d settled=%d; bodyY first=%.1f mid=%.1f settled=%.1f settledTop=%d",
		mountShade, firstShade, midShade, settledShade, first.Y, mid.Y, settled.Y, settledTop)

	// 停稳后点击遮罩：仍能关闭并触发 OnClose 一次，退场遮罩淡出、body 滑出。
	tt.ClickAt(ui.Point{X: 195, Y: 30})
	if open.Get() || closed != 1 {
		t.Fatalf("停稳后点遮罩应关闭一次: open=%v closed=%d", open.Get(), closed)
	}
	if !tt.Animating() {
		t.Fatal("点遮罩关闭后应启动退场动画")
	}
	close0Shade := uiuxMobilePopupShade(tt, 195, 30)
	if close0Shade <= final || close0Shade >= white {
		t.Fatalf("退场首帧遮罩应从终态开始淡出: close0=%d final=%d base=%d", close0Shade, final, white)
	}
	// 退场中的 ghost 对 Find 不可见（flagExiting），用白底 body 的亮边位置量滑动。
	close0Y := uiuxPopupFirstBrightY(tt, 5)
	if close0Y < settledTop || close0Y >= 300 {
		t.Fatalf("退场首帧应保留 body ghost: settledTop=%d close0Y=%d", settledTop, close0Y)
	}
	close0Pixels := append([]byte(nil), tt.Image().Pix...)

	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("退场 50ms 应仍在动画")
	}
	if bytes.Equal(close0Pixels, tt.Image().Pix) {
		t.Fatal("退场 50ms 无任何像素变化")
	}
	close50Shade := uiuxMobilePopupShade(tt, 195, 30)
	if close50Shade <= close0Shade || close50Shade >= white {
		t.Fatalf("退场遮罩应逐步淡出（shade 向底色回升）: close0=%d close50=%d base=%d", close0Shade, close50Shade, white)
	}
	close50Y := uiuxPopupFirstBrightY(tt, 5)
	if close50Y <= close0Y {
		t.Fatalf("Bottom Popup body 退场应向下滑: settledTop=%d close0Y=%d close50Y=%d", settledTop, close0Y, close50Y)
	}
	if close50Y <= settledTop || close50Y >= 300 {
		t.Fatalf("退场 50ms body 应在滑出途中: settledTop=%d close50Y=%d", settledTop, close50Y)
	}
	t.Logf("Popup mask exit: close0=%d close50=%d final=%d; bodyY close0=%d close50=%d",
		close0Shade, close50Shade, white, close0Y, close50Y)

	uiuxPopupSettle(t, tt)
	tt.Frame() // cleanup 的 alive=false 重绘关层后再查 ghost/焦点。
	if got := uiuxMobilePopupShade(tt, 195, 30); got != white {
		t.Fatalf("退场结束应回到底色: shade=%d base=%d", got, white)
	}
	if tt.HasText("弹层内容") {
		t.Fatal("退场结束后 body ghost 未卸载")
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("退场结束焦点未回触发按钮: %v", focusedNames(tt))
	}
}

// TestUIUXMobilePopupMaskClickDuringEnter：Enter 后挂载帧不可命中，但推进
// 一帧后遮罩已有可见透明度并可点击关闭（Round170 的回归点，不允许再靠去掉
// Enter 规避；确需多一拍的测试按此等一帧）。
func TestUIUXMobilePopupMaskClickDuringEnter(t *testing.T) {
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true),
				PopupOnClose(func() { closed++ }))
		})
	}, 390, 300)
	defer tt.Close()
	uiuxPopupWhite(tt)
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开 Bottom Popup 失败: %v", err)
	}
	tt.Frame() // 等一帧：遮罩从 opacity 0 起跑后已可命中。
	if got := uiuxMobilePopupShade(tt, 195, 30); got < 600 {
		t.Fatalf("入场一帧遮罩应仍明显高于终态: shade=%d", got)
	}
	tt.ClickAt(ui.Point{X: 195, Y: 30})
	if open.Get() || closed != 1 {
		t.Fatalf("入场中（推进一帧后）点遮罩应关闭一次: open=%v closed=%d", open.Get(), closed)
	}
	uiuxPopupSettle(t, tt)
	tt.Frame()
	if tt.HasText("弹层内容") {
		t.Fatal("入场中点遮罩关闭后 ghost 未卸载")
	}
}

// TestUIUXMobileCenterPopupMaskFadeIn 覆盖 CenterPopup 同一 Popup.Mask 入口：
// 遮罩淡入/淡出、卡片缩放入场、停稳后点遮罩关闭与焦点归还。
func TestUIUXMobileCenterPopupMaskFadeIn(t *testing.T) {
	const (
		white = 765
		final = 345
	)
	open := ui.NewSignal(false)
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			CenterPopup(open, func() {
				ui.Box().Style(s.Width(160), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
			}, PopupCloseOnMaskClick(true), PopupOnClose(func() { closed++ }))
		})
	}, 390, 300)
	defer tt.Close()
	uiuxPopupWhite(tt)

	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("打开 CenterPopup 失败: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("CenterPopup 打开后应启动 spring 动画")
	}
	if got := uiuxMobilePopupShade(tt, 195, 30); got < 600 {
		t.Fatalf("CenterPopup 挂载帧遮罩应在起点: shade=%d", got)
	}
	tt.Frame()
	firstShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade < 600 {
		t.Fatalf("CenterPopup 首帧遮罩应明显高于终态 %d: shade=%d", final, firstShade)
	}
	first, ok := tt.Find("弹层内容")
	if !ok {
		t.Fatal("CenterPopup 首帧找不到内容")
	}

	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("CenterPopup 入场 50ms 应仍在动画")
	}
	midShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade <= midShade || midShade <= final {
		t.Fatalf("CenterPopup 遮罩应逐帧淡入: first=%d mid=%d final=%d", firstShade, midShade, final)
	}
	mid, ok := tt.Find("弹层内容")
	if !ok {
		t.Fatal("CenterPopup 入场 50ms 找不到内容")
	}
	if first.W >= mid.W || mid.W > 160 {
		t.Fatalf("CenterPopup 卡片应放大入场: firstW=%.2f midW=%.2f", first.W, mid.W)
	}

	uiuxPopupSettle(t, tt)
	tt.Frame()
	if got := uiuxMobilePopupShade(tt, 195, 30); got != final {
		t.Fatalf("CenterPopup 停稳遮罩 shade=%d, want %d", got, final)
	}
	settled, ok := tt.Find("弹层内容")
	if !ok || settled.W != 160 || settled.H != 80 {
		t.Fatalf("CenterPopup 终态应为 160×80: %+v ok=%v", settled, ok)
	}

	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if open.Get() || closed != 1 {
		t.Fatalf("CenterPopup 停稳后点遮罩应关闭一次: open=%v closed=%d", open.Get(), closed)
	}
	if !tt.Animating() {
		t.Fatal("CenterPopup 点遮罩关闭后应启动退场动画")
	}
	close0Shade := uiuxMobilePopupShade(tt, 195, 30)
	if close0Shade <= final || close0Shade >= white {
		t.Fatalf("CenterPopup 退场首帧遮罩应从终态开始淡出: close0=%d", close0Shade)
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("CenterPopup 退场 50ms 应仍在动画")
	}
	close50Shade := uiuxMobilePopupShade(tt, 195, 30)
	if close50Shade <= close0Shade || close50Shade >= white {
		t.Fatalf("CenterPopup 退场遮罩应逐步淡出: close0=%d close50=%d base=%d", close0Shade, close50Shade, white)
	}
	t.Logf("CenterPopup mask: first=%d mid=%d settled=%d; close0=%d close50=%d",
		firstShade, midShade, final, close0Shade, close50Shade)
	uiuxPopupSettle(t, tt)
	tt.Frame()
	if got := uiuxMobilePopupShade(tt, 195, 30); got != white {
		t.Fatalf("CenterPopup 退场后背景残留: shade=%d base=%d", got, white)
	}
	if tt.HasText("弹层内容") {
		t.Fatal("CenterPopup 退场结束后 ghost 未卸载")
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("CenterPopup 关闭后焦点未回触发按钮: %v", focusedNames(tt))
	}
}

// TestUIUXMobileDialogMaskFadeIn 覆盖 Dialog 经 Popup 的同一遮罩入口：
// closeOnMaskClick 打开时遮罩淡入，停稳后点遮罩触发 OnCancel/OnClose 并淡出。
func TestUIUXMobileDialogMaskFadeIn(t *testing.T) {
	const (
		white = 765
		final = 345
	)
	open := ui.NewSignal(false)
	cancels, closes := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开对话框", ButtonOnClick(func() { open.Set(true) }))
			Dialog(open, "标题", DialogContent("正文"), DialogCloseOnMaskClick(true),
				DialogOnCancel(func() { cancels++ }), DialogOnClose(func() { closes++ }))
		})
	}, 390, 300)
	defer tt.Close()
	uiuxPopupWhite(tt)

	if err := tt.Click("打开对话框"); err != nil {
		t.Fatalf("打开 Dialog 失败: %v", err)
	}
	if !tt.Animating() {
		t.Fatal("Dialog 打开后应启动 spring 动画")
	}
	if got := uiuxMobilePopupShade(tt, 195, 30); got < 600 {
		t.Fatalf("Dialog 挂载帧遮罩应在起点: shade=%d", got)
	}
	tt.Frame()
	firstShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade < 600 {
		t.Fatalf("Dialog 首帧遮罩应明显高于终态 %d: shade=%d", final, firstShade)
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	midShade := uiuxMobilePopupShade(tt, 195, 30)
	if firstShade <= midShade || midShade <= final {
		t.Fatalf("Dialog 遮罩应逐帧淡入: first=%d mid=%d final=%d", firstShade, midShade, final)
	}
	uiuxPopupSettle(t, tt)
	tt.Frame()
	if got := uiuxMobilePopupShade(tt, 195, 30); got != final {
		t.Fatalf("Dialog 停稳遮罩 shade=%d, want %d", got, final)
	}

	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if open.Get() || cancels != 1 || closes != 1 {
		t.Fatalf("Dialog 点遮罩应关闭并回调: open=%v cancels=%d closes=%d", open.Get(), cancels, closes)
	}
	if !tt.Animating() {
		t.Fatal("Dialog 点遮罩关闭后应启动退场动画")
	}
	close0Shade := uiuxMobilePopupShade(tt, 195, 30)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	close50Shade := uiuxMobilePopupShade(tt, 195, 30)
	if close50Shade <= close0Shade || close50Shade >= white {
		t.Fatalf("Dialog 遮罩退场应逐步淡出: close0=%d close50=%d base=%d", close0Shade, close50Shade, white)
	}
	t.Logf("Dialog mask: first=%d mid=%d settled=%d; close0=%d close50=%d",
		firstShade, midShade, final, close0Shade, close50Shade)
	uiuxPopupSettle(t, tt)
	tt.Frame()
	if got := uiuxMobilePopupShade(tt, 195, 30); got != white {
		t.Fatalf("Dialog 退场后背景残留: shade=%d base=%d", got, white)
	}
}

// TestUIUXMobilePopupInitialOpenNoEnter 固定既有语义：open 初始 true 时
// Enter 不播（MyGo 只对已布局后新增的节点启动入场），首帧遮罩即终态 345、
// 无动画，且可立即点击遮罩关闭——现有 open=true 的回归测试依赖此语义。
func TestUIUXMobilePopupInitialOpenNoEnter(t *testing.T) {
	const (
		white = 765
		final = 345
	)
	open := ui.NewSignal(true)
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Popup(open, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true),
				PopupOnClose(func() { closed++ }))
		})
	}, 390, 300)
	defer tt.Close()
	uiuxPopupWhite(tt)
	if got := uiuxMobilePopupShade(tt, 195, 30); got != final {
		t.Fatalf("open 初始 true 不应播入场淡入，首帧遮罩应为终态 %d: got=%d", final, got)
	}
	if tt.Animating() {
		t.Fatal("open 初始 true 不应有入场动画")
	}
	// 既有语义：初始 true 首帧即可点遮罩关闭（不经过 opacity 0）。
	tt.ClickAt(ui.Point{X: 195, Y: 30})
	if open.Get() || closed != 1 {
		t.Fatalf("初始 true 首帧点遮罩应直接关闭一次: open=%v closed=%d", open.Get(), closed)
	}
	uiuxPopupSettle(t, tt)
	tt.Frame()
	if got := uiuxMobilePopupShade(tt, 195, 30); got != white {
		t.Fatalf("初始 true 关闭后应回到底色: shade=%d base=%d", got, white)
	}
	if tt.HasText("弹层内容") {
		t.Fatal("初始 true 关闭后 ghost 未卸载")
	}
}

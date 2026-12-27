package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func uiuxMobilePopupPixels(tt *ui.Tester) []byte {
	return append([]byte(nil), tt.Image().Pix...)
}

func uiuxMobilePopupShade(tt *ui.Tester, x, y int) int {
	p := tt.Image().RGBAAt(x, y)
	return int(p.R) + int(p.G) + int(p.B)
}

// uiuxMobilePopupFirstBrightY 沿 x 列从顶部找背景/遮罩之上第一个近白像素。
// Bottom Popup 的 body 是满宽白底，用来量它的 top 随 spring 移动。
func uiuxMobilePopupFirstBrightY(tt *ui.Tester, x int) int {
	b := tt.Image().Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		p := tt.Image().RGBAAt(x, y)
		if p.R >= 245 && p.G >= 245 && p.B >= 245 {
			return y
		}
	}
	return b.Max.Y
}

// TestUIUXMobilePopupSpringMotion 守护 antd-mobile Popup/CenterPopup 的
// react-spring 动效不再被 ui.Show 的一帧分支销毁吞掉：Bottom 从下向上
// 滑入并滑出，Center 从 0.8/opacity0 放大淡入；退场有真实 ghost。
func TestUIUXMobilePopupSpringMotion(t *testing.T) {
	t.Run("bottom-slide-enter-exit", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#204060"))).Children(func() {
				Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
				Popup(open, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
					Button("关闭弹层", ButtonOnClick(func() { open.Set(false) }))
				}, PopupPositionOf(PopupBottom))
			})
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		baseMask := uiuxMobilePopupShade(tt, 195, 30)
		baseBottom := tt.Image().RGBAAt(195, 285)
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开 Bottom Popup 失败: %v", err)
		}
		tt.Frame()
		if !tt.Animating() || !tt.FrameRequested() {
			t.Fatal("Bottom Popup 打开后未启动 spring 动效")
		}
		first, ok := tt.Find("弹层内容")
		if !ok {
			t.Fatal("Bottom Popup 首帧找不到内容")
		}
		firstY := uiuxMobilePopupFirstBrightY(tt, 5)
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		mid, ok := tt.Find("弹层内容")
		if !ok {
			t.Fatal("Bottom Popup 50ms 找不到内容")
		}
		midY := uiuxMobilePopupFirstBrightY(tt, 5)
		if !tt.Animating() {
			t.Fatal("Bottom Popup 入场 50ms 已停，未走 spring")
		}
		if !(first.Y > mid.Y+20 || firstY > midY+20) {
			t.Fatalf("Bottom Popup 入场应向上滑：firstRect=%+v firstY=%d midRect=%+v midY=%d", first, firstY, mid, midY)
		}
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
			tt.Advance(30 * time.Millisecond)
			tt.Frame()
		}
		if tt.Animating() {
			t.Fatal("Bottom Popup 入场 spring 未停稳")
		}
		settled, ok := tt.Find("弹层内容")
		if !ok {
			t.Fatal("Bottom Popup 停稳后内容丢失")
		}
		settledY := uiuxMobilePopupFirstBrightY(tt, 5)
		if settled.Y >= mid.Y || settledY >= midY {
			t.Fatalf("Bottom Popup 终态应继续向上收束：mid=%+v/%d settled=%+v/%d", mid, midY, settled, settledY)
		}
		if settledY >= 190 {
			t.Fatalf("Bottom Popup 终态白底top=%d，应贴底部约180", settledY)
		}
		// 打开后焦点已在模态层内；Tab 进入第一个可操作按钮。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused("关闭弹层") {
			t.Fatalf("Bottom Popup Tab 后焦点应在关闭弹层: %v", focusedNames(tt))
		}
		if uiuxMobilePopupShade(tt, 195, 30) >= baseMask {
			t.Fatalf("Bottom Popup 打开时遮罩未压暗背景: %d base=%d", uiuxMobilePopupShade(tt, 195, 30), baseMask)
		}

		if err := tt.Click("关闭弹层"); err != nil {
			t.Fatalf("关闭 Bottom Popup 失败: %v", err)
		}
		tt.Frame()
		if open.Get() {
			t.Fatal("Bottom Popup close信号未false")
		}
		if !tt.Animating() || !tt.FrameRequested() {
			t.Fatal("Bottom Popup 关闭后未启动退场 spring")
		}
		close0 := uiuxMobilePopupPixels(tt)
		close0Shade := uiuxMobilePopupShade(tt, 195, 30)
		if close0Shade >= baseMask {
			t.Fatalf("退场首帧应仍有遮罩: shade=%d base=%d", close0Shade, baseMask)
		}
		close0Y := uiuxMobilePopupFirstBrightY(tt, 5)
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("Bottom Popup 退场50ms已停")
		}
		close50 := uiuxMobilePopupPixels(tt)
		if bytes.Equal(close0, close50) {
			t.Fatal("Bottom Popup 退场50ms无任何像素变化")
		}
		close50Shade := uiuxMobilePopupShade(tt, 195, 30)
		if close0Shade >= close50Shade || close50Shade >= baseMask {
			t.Fatalf("遮罩应在退场中逐步淡出: close0=%d close50=%d base=%d", close0Shade, close50Shade, baseMask)
		}
		close50Y := uiuxMobilePopupFirstBrightY(tt, 5)
		t.Logf("Bottom exit brightY settled=%d close0=%d close50=%d", settledY, close0Y, close50Y)
		if close0Y-settledY >= close50Y-close0Y || close0Y > close50Y {
			t.Fatalf("退场首帧位移应小于随后50ms：settled=%d close0=%d close50=%d", settledY, close0Y, close50Y)
		}
		if close50Y <= settledY {
			t.Fatalf("Bottom Popup 退场应向下滑动：settledY=%d close50Y=%d", settledY, close50Y)
		}
		for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
			tt.Advance(30 * time.Millisecond)
			tt.Frame()
		}
		if tt.Animating() {
			t.Fatal("Bottom Popup 退场 spring 未停稳")
		}
		tt.Frame() // cleanup 的 alive=false 重绘关层后再查 ghost/焦点。
		if tt.HasText("弹层内容") {
			t.Fatal("Bottom Popup 退场停稳后 ghost 文案未卸载")
		}
		if got := tt.Image().RGBAAt(195, 285); got != baseBottom {
			t.Fatalf("Bottom Popup 退场停稳后底部仍残留 body: %v base=%v", got, baseBottom)
		}
		if got := uiuxMobilePopupShade(tt, 195, 30); got != baseMask {
			t.Fatalf("Bottom Popup 退场后背景有残留: shade=%d base=%d", got, baseMask)
		}
		if !tt.Focused("打开弹层") {
			t.Fatalf("Bottom Popup 退场结束焦点未回触发按钮: %v", focusedNames(tt))
		}
	})

	t.Run("center-scale-opacity-clamped", func(t *testing.T) {
		open := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#204060"))).Children(func() {
				Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
				CenterPopup(open, func() {
					ui.Box().Style(s.Width(160), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
					Button("关闭弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			})
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		baseMask := uiuxMobilePopupShade(tt, 195, 30)
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatalf("打开 CenterPopup 失败: %v", err)
		}
		tt.Frame()
		if !tt.Animating() || !tt.FrameRequested() {
			t.Fatal("CenterPopup 打开后未启动 spring 动效")
		}
		first, ok := tt.Find("弹层内容")
		if !ok {
			t.Fatal("CenterPopup 首帧找不到内容")
		}
		// 160×80 白盒位于透明居中 card 内；整个 card 从 scale0.8 放大。
		if !(first.W < 140 && first.H < 70) {
			t.Fatalf("CenterPopup 首帧应处于scale0.8附近: %+v", first)
		}
		firstPx := uiuxMobilePopupShade(tt, 150, 105)
		widths := []float32{first.W}
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		mid, ok := tt.Find("弹层内容")
		if !ok || !tt.Animating() {
			t.Fatal("CenterPopup 入场50ms应仍在过渡且内容可见")
		}
		if !(first.W < mid.W && mid.W < 160) {
			t.Fatalf("CenterPopup 应逐步放大: firstW=%.3f midW=%.3f final=160", first.W, mid.W)
		}
		midPx := uiuxMobilePopupShade(tt, 150, 105)
		widths = append(widths, mid.W)
		for waited := 0; waited < 1600 && tt.Animating(); waited += 16 {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			if r, ok := tt.Find("弹层内容"); ok && tt.Animating() {
				widths = append(widths, r.W)
			}
		}
		if tt.Animating() {
			t.Fatal("CenterPopup 入场 spring 未停稳")
		}
		settled, ok := tt.Find("弹层内容")
		if !ok || settled.W != 160 || settled.H != 80 {
			t.Fatalf("CenterPopup 终态应为160×80: %+v ok=%v", settled, ok)
		}
		peak := float32(0)
		for i, w := range widths {
			if w > peak {
				peak = w
			}
			if i > 0 && w < widths[i-1]-0.01 {
				t.Fatalf("CenterPopup 放大过程不应回落：widths=%v", widths)
			}
		}
		if peak > settled.W+0.01 {
			t.Fatalf("CenterPopup 不应越过终态回弹（react-spring clamp:true）：峰值%.3f > %.3f", peak, settled.W)
		}
		settledPx := uiuxMobilePopupShade(tt, 150, 105)
		if firstPx >= midPx || midPx >= settledPx {
			t.Fatalf("CenterPopup 入场opacity应由暗到亮: first=%d mid=%d settled=%d", firstPx, midPx, settledPx)
		}

		if err := tt.Click("关闭弹层"); err != nil {
			t.Fatalf("关闭 CenterPopup 失败: %v", err)
		}
		tt.Frame()
		if open.Get() || !tt.Animating() || !tt.FrameRequested() {
			t.Fatalf("CenterPopup 关闭应保持动画 ghost: open=%v anim=%v frame=%v", open.Get(), tt.Animating(), tt.FrameRequested())
		}
		close0 := uiuxMobilePopupPixels(tt)
		close0Shade := uiuxMobilePopupShade(tt, 195, 30)
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("CenterPopup 退场50ms已停")
		}
		close50 := uiuxMobilePopupPixels(tt)
		if bytes.Equal(close0, close50) {
			t.Fatal("CenterPopup 退场50ms无像素变化")
		}
		close50Shade := uiuxMobilePopupShade(tt, 195, 30)
		if close0Shade >= close50Shade || close50Shade >= baseMask {
			t.Fatalf("CenterPopup 遮罩退场应渐淡: close0=%d close50=%d base=%d", close0Shade, close50Shade, baseMask)
		}
		for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
			tt.Advance(30 * time.Millisecond)
			tt.Frame()
		}
		if tt.Animating() {
			t.Fatal("CenterPopup 退场 spring 未停稳")
		}
		tt.Frame()
		if tt.HasText("弹层内容") {
			t.Fatal("CenterPopup 退场停稳后ghost未卸载")
		}
		if got := uiuxMobilePopupShade(tt, 195, 30); got != baseMask {
			t.Fatalf("CenterPopup 退场后背景残留: %d base=%d", got, baseMask)
		}
		if !tt.Focused("打开弹层") {
			t.Fatalf("CenterPopup 关闭后焦点未回触发按钮: %v", focusedNames(tt))
		}
	})
}

// TestUIUXMobilePopupReopenDuringExit 守护两段生命周期的边界：退场 ghost
// 尚未结束时重新打开不能丢失内容或留下死层；再次关闭最终能彻底卸载并
// 归还焦点。它覆盖 rows/alive/shown 计数状态机的基本复用。
func TestUIUXMobilePopupReopenDuringExit(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#204060"))).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("弹层内容")
				Button("关闭弹层", ButtonOnClick(func() { open.Set(false) }))
			})
		})
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
	}
	if err := tt.Click("关闭弹层"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if !tt.Animating() {
		t.Fatal("退场50ms应仍在进行")
	}
	tt.Key(0, ui.KeyTab)
	open.Set(true)
	tt.Frame()
	tt.Frame()
	for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
	}
	if !tt.HasText("弹层内容") || tt.Animating() {
		t.Fatal("退场中重开后内容未恢复并停稳")
	}
	if err := tt.Click("关闭弹层"); err != nil {
		t.Fatalf("重开后再次关闭失败: %v", err)
	}
	tt.Frame()
	for waited := 0; waited < 1600 && tt.Animating(); waited += 30 {
		tt.Advance(30 * time.Millisecond)
		tt.Frame()
	}
	if tt.HasText("弹层内容") {
		t.Fatal("重开后再次关闭ghost未卸载")
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("重开后最终关闭焦点未归还: %v", focusedNames(tt))
	}
}

// TestUIUXMobileModalDialogRootAutofocus 验证 Popup 两拍创建内容后，
// Modal 的 RoleDialog根仍在首次布局帧取得焦点（不因动画首帧opacity0失效）。
func TestUIUXMobileModalDialogRootAutofocus(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Apply(Light())
		Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
		Modal(open, "标题", ModalContent("正文"))
	}, 390, 500)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.Focused("标题") {
		t.Fatalf("Modal 对话框根未取得焦点: %v", focusedNames(tt))
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Get() {
		t.Fatal("Esc未关闭Modal")
	}
	for waited := 0; waited < 1600 && tt.Animating(); waited += 16 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if !tt.Focused("打开弹层") {
		t.Fatalf("Modal关闭后焦点未归还: %v", focusedNames(tt))
	}
}

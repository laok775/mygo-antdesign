package antmobile

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件守护 Popup / CenterPopup（以及透传的 Dialog）的 afterShow / afterClose
// 生命周期（antd-mobile v5.43.0 popup.js / center-popup.js 的 useSpring onRest，
// dialog.js 把 afterShow/afterClose 透传给 CenterPopup）：
//   - afterShow：open false→true 后入场真正停稳才调一次；首帧/动画中间不调。
//   - afterClose：退场 ghost/弹簧结束、rows 清理/alive=false 之后才调一次；
//     与用户关闭回调 OnClose/OnCancel 的时机不同。
//   - 初始 open=true 不播入场动画（上游初始 visible=true 的无位移 spring 也不
//     触发 onRest）故不调 afterShow；初始 open=false 两个回调都不调。
//   - 快速开合：未显示的 open→close 不调 afterShow/afterClose；退场途中重开
//     取消旧 afterClose，重开停稳后 afterShow 再次调用；卸载后不迟到调用。
// 动效停稳由 Popup 的 Transitioning 精确跟踪弹层体/居中卡片 + 遮罩的真实停稳帧；
// afterClose 由退场行回收 + alive=false 后的 c.After(0) 投递，均须保持静止后
// 无残留 timer / 请求帧。

func uiuxLifecyclePanel(label string) func() {
	return func() {
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(80),
			s.Background(s.Hex("#ffffff")),
		).Label(label)
	}
}

// uiuxLifecycleShell 建一个 390×300、Light 的窗口，含「打开弹层」按钮（把
// open 置 true）与 build 返回的弹层。返回前先走两帧并设中文 Locale，和既有
// popup 用例一致。
func uiuxLifecycleShell(open *ui.Signal[bool], build func()) *ui.Tester {
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Hex("#ffffff")),
		).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			build()
		})
	}, 390, 300)
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	return tt
}

// uiuxLifecycleSettle 推进到入场或退场动效停稳，返回消耗的毫秒数。
func uiuxLifecycleSettle(t *testing.T, tt *ui.Tester) int {
	t.Helper()
	elapsed := 0
	for ; elapsed < 1600 && tt.Animating(); elapsed += 16 {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.Animating() {
		t.Fatal("Popup 生命周期动效 1600ms 内未停稳")
	}
	return elapsed
}

// uiuxLifecycleIdle 断言窗口已静止：没有动画、没有 timer、没有再请求帧。
func uiuxLifecycleIdle(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	if tt.Animating() {
		t.Fatalf("%s: 仍有动画在跑", what)
	}
	if n := tt.Timers(); n != 0 {
		t.Fatalf("%s: 静止时仍残留 timer=%d", what, n)
	}
	if tt.FrameRequested() {
		t.Fatalf("%s: 静止时仍请求帧", what)
	}
}

// TestUIUXMobilePopupLifecycleBottom 覆盖底部 Popup 一次完整打开→关闭：
// 入场前/中不调 afterShow，停稳后恰一次（且回调时 Animating 已为 false、open
// 仍为 true）；退场首帧/中不调 afterClose，ghost 结束、alive=false 后恰一次
// （且回调时 Animating 已为 false、open 已为 false），随后静止无 timer/帧。
func TestUIUXMobilePopupLifecycleBottom(t *testing.T) {
	open := ui.NewSignal(false)
	var (
		tt                      *ui.Tester
		shows, closes           int
		showAnimating           bool
		closeAnimating          bool
		showOpen, closeOpen     bool
		showTimers, closeTimers int
		showFrameRequested      bool
		openAt, closeAt         time.Time
		showAt, closeCalledAt   time.Time
	)
	firstClock := true
	tt = uiuxLifecycleShell(open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if firstClock {
				firstClock = false
				return
			}
			if on {
				openAt = ui.Current().Now()
			} else {
				closeAt = ui.Current().Now()
			}
		})
		Popup(open, uiuxLifecyclePanel("生命周期内容"),
			PopupPositionOf(PopupBottom),
			PopupAfterShow(func() {
				shows++
				showAt = ui.Current().Now()
				showAnimating = tt.Animating()
				showOpen = open.Get()
				showTimers = tt.Timers()
				showFrameRequested = tt.FrameRequested()
			}),
			PopupAfterClose(func() {
				closes++
				closeCalledAt = ui.Current().Now()
				closeAnimating = tt.Animating()
				closeOpen = open.Get()
				closeTimers = tt.Timers()
			}),
		)
	})
	defer tt.Close()

	if shows != 0 || closes != 0 {
		t.Fatalf("初始 open=false 不应回调: shows=%d closes=%d", shows, closes)
	}
	uiuxLifecycleIdle(t, tt, "初始 open=false")

	// false→true：首帧、第二帧、50ms 中间帧都不应调用 afterShow。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("点击打开失败: %v", err)
	}
	if !open.Get() || shows != 0 || !tt.Animating() {
		t.Fatalf("打开后首帧: open=%v shows=%d anim=%v", open.Get(), shows, tt.Animating())
	}
	tt.Frame()
	if shows != 0 || !tt.Animating() {
		t.Fatalf("打开第二帧: shows=%d anim=%v", shows, tt.Animating())
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if shows != 0 || !tt.Animating() {
		t.Fatalf("打开 50ms 中间帧: shows=%d anim=%v", shows, tt.Animating())
	}
	if _, ok := tt.Find("生命周期内容"); !ok {
		t.Fatal("入场中应能看到内容")
	}

	enterMs := uiuxLifecycleSettle(t, tt)
	if shows != 1 {
		t.Fatalf("入场停稳后 afterShow 应恰一次: shows=%d", shows)
	}
	if showAnimating {
		t.Fatal("afterShow 应在 Animating=false 的停稳帧后调用，不应仍在动画中")
	}
	if !showOpen {
		t.Fatal("afterShow 回调时应仍 open=true")
	}
	if showTimers != 0 || showFrameRequested {
		t.Fatalf("afterShow 时不应残留 timer/帧: timers=%d frame=%v", showTimers, showFrameRequested)
	}
	t.Logf("Bottom enter settle: loopSteps=%dms, open→afterShow=%v, afterShow Animating=%v",
		enterMs, showAt.Sub(openAt), showAnimating)
	uiuxLifecycleIdle(t, tt, "Bottom 入场停稳后")

	// 外部 Set(false)：退场首帧/50ms 中间帧不调 afterClose；ghost 结束、alive=false
	// 之后下一处理拍恰一次。
	open.Set(false)
	tt.Frame()
	if closes != 0 {
		t.Fatal("退场首帧不应调用 afterClose")
	}
	if !tt.Animating() {
		t.Fatal("关闭后应启动退场 ghost 动画")
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if closes != 0 {
		t.Fatalf("退场 50ms 中间帧不应调用 afterClose: closes=%d", closes)
	}
	if !tt.Animating() {
		t.Fatal("退场 50ms 应仍在动画")
	}
	if shade := uiuxMobilePopupShade(tt, 195, 30); shade >= 760 {
		t.Fatalf("退场 50ms 遮罩 ghost 应仍在淡出: shade=%d", shade)
	}
	exitMs := uiuxLifecycleSettle(t, tt)
	tt.Frame() // 跑完 alive=false 后的下一处理拍（afterClose 的 After(0)）。
	if closes != 1 {
		t.Fatalf("退场停稳后 afterClose 应恰一次: closes=%d", closes)
	}
	if closeAnimating {
		t.Fatal("afterClose 回调时 Animating 应已为 false")
	}
	if closeOpen {
		t.Fatal("afterClose 回调时 open 应为 false")
	}
	if closeTimers != 0 {
		t.Fatalf("afterClose 回调内不应再有残留 timer: %d", closeTimers)
	}
	if tt.HasText("生命周期内容") {
		t.Fatal("afterClose 后 ghost/内容应已卸载")
	}
	t.Logf("Bottom exit settle: loopSteps=%dms, open=false→afterClose=%v (ghost settle + After(0))",
		exitMs, closeCalledAt.Sub(closeAt))
	tt.Frame()
	uiuxLifecycleIdle(t, tt, "Bottom 关闭停稳后")

	// 再次打开→关闭：每次真实生命周期都各调用一次。
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatalf("第二次打开失败: %v", err)
	}
	uiuxLifecycleSettle(t, tt)
	if shows != 2 {
		t.Fatalf("关闭后重开 afterShow 应再次调用: shows=%d", shows)
	}
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 2 {
		t.Fatalf("第二次关闭 afterClose 应再次调用: closes=%d", closes)
	}
	if shows != 2 {
		t.Fatalf("close 不应触发 afterShow: shows=%d", shows)
	}
	uiuxLifecycleIdle(t, tt, "Bottom 第二次关闭后")
}

// TestUIUXMobilePopupLifecycleInitialOpen 固定初始值语义：
//   - 初始 open=true 直接显示、无入场动画（既有语义），不调用 afterShow（与上游
//     popup.js 初始 visible=true 的无位移 spring 不触发 onRest 一致）；但关闭后
//     再打开是一次真正的 false→true，停稳后调用 afterShow。
//   - 初始 open=false 不调用 afterShow/afterClose，静止无残留。
func TestUIUXMobilePopupLifecycleInitialOpen(t *testing.T) {
	t.Run("initial-true", func(t *testing.T) {
		open := ui.NewSignal(true)
		var shows, closes int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("初始打开内容"),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()
		if shows != 0 || closes != 0 {
			t.Fatalf("初始 open=true 不应调用生命周期回调: shows=%d closes=%d", shows, closes)
		}
		if tt.Animating() {
			t.Fatal("初始 open=true 不应有入场动画（既有 no-Enter 语义）")
		}
		if !tt.HasText("初始打开内容") {
			t.Fatal("初始 open=true 应直接显示内容")
		}
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if shows != 0 {
			t.Fatalf("初始 open=true 推进帧后仍不应调用 afterShow: %d", shows)
		}
		uiuxLifecycleIdle(t, tt, "初始 open=true")

		open.Set(false)
		tt.Frame()
		if closes != 0 || !tt.Animating() {
			t.Fatalf("初始 open=true 关闭应走退场 ghost 且先不调 afterClose: closes=%d anim=%v", closes, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 {
			t.Fatalf("初始 open=true 关闭后 afterClose 应恰一次: %d", closes)
		}
		uiuxLifecycleIdle(t, tt, "初始 open=true 关闭后")

		// 现在 false→true：这是一次真正的打开，停稳后 afterShow 一次。
		open.Set(true)
		tt.Frame()
		if shows != 0 {
			t.Fatalf("重开首帧不应调用 afterShow: %d", shows)
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 {
			t.Fatalf("重开后停稳 afterShow 应恰一次: %d", shows)
		}
		uiuxLifecycleIdle(t, tt, "初始 open=true 重开后")
	})

	t.Run("initial-false", func(t *testing.T) {
		open := ui.NewSignal(false)
		var shows, closes int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("初始关闭内容"),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()
		uiuxLifecycleIdle(t, tt, "初始 open=false")
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if shows != 0 || closes != 0 || tt.Animating() {
			t.Fatalf("初始 open=false 不应回调/动画: shows=%d closes=%d anim=%v", shows, closes, tt.Animating())
		}
		uiuxLifecycleIdle(t, tt, "初始 open=false 推进后")
	})
}

// TestUIUXMobilePopupLifecycleRapidToggle 覆盖快速开合：
//   - 从未真正显示（open true→false 在内容行建出前）不调 afterShow，也不调 afterClose；
//   - 已显示但入场未停稳就关：afterShow 取消，afterClose 在退场停稳后调用一次；
//   - 退场 50ms 后重开：旧 afterClose 取消，重开停稳 afterShow 再调一次，最终关闭
//     只调一次 afterClose。
func TestUIUXMobilePopupLifecycleRapidToggle(t *testing.T) {
	t.Run("open-close-before-shown", func(t *testing.T) {
		open := ui.NewSignal(false)
		var shows, closes int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("未显示内容"),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()

		open.Set(true)
		open.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if shows != 0 || closes != 0 {
			t.Fatalf("never shown 不应调用生命周期回调: shows=%d closes=%d", shows, closes)
		}
		if tt.Animating() || tt.HasText("未显示内容") {
			t.Fatalf("never shown 不应留下动画/内容: anim=%v has=%v", tt.Animating(), tt.HasText("未显示内容"))
		}
		uiuxLifecycleIdle(t, tt, "never shown 之后")

		// 恢复：真正的 open→settle 仍调用一次 afterShow，关闭仍调用一次 afterClose。
		open.Set(true)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		if shows != 1 {
			t.Fatalf("恢复打开后 afterShow 应恰一次: %d", shows)
		}
		open.Set(false)
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 {
			t.Fatalf("恢复关闭后 afterClose 应恰一次: %d", closes)
		}
		uiuxLifecycleIdle(t, tt, "never shown 恢复后")
	})

	t.Run("close-during-enter", func(t *testing.T) {
		open := ui.NewSignal(false)
		var shows, closes int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("入场中关闭内容"),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()

		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		if !tt.Animating() || shows != 0 {
			t.Fatalf("入场 50ms 应仍在动画且 afterShow 未调用: anim=%v shows=%d", tt.Animating(), shows)
		}
		open.Set(false)
		tt.Frame()
		if shows != 0 || closes != 0 {
			t.Fatalf("入场中关闭应先不调任何生命周期: shows=%d closes=%d", shows, closes)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if shows != 0 {
			t.Fatalf("入场未停稳即关闭，afterShow 应被取消: %d", shows)
		}
		if closes != 1 {
			t.Fatalf("退场停稳后 afterClose 应恰一次: %d", closes)
		}
		uiuxLifecycleIdle(t, tt, "入场中关闭后")
	})

	t.Run("reopen-50ms-after-close", func(t *testing.T) {
		open := ui.NewSignal(false)
		var shows, closes int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("退场中重开内容"),
				PopupAfterShow(func() { shows++ }),
				PopupAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()

		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 {
			t.Fatalf("首轮打开 afterShow 应恰一次: %d", shows)
		}
		open.Set(false)
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		if closes != 0 || !tt.Animating() {
			t.Fatalf("退场 50ms 时不应调 afterClose 且仍在动画: closes=%d anim=%v", closes, tt.Animating())
		}
		// 退场 ghost 尚未结束，重新打开：旧 afterClose 必须取消，停稳后 afterShow 再次调用。
		open.Set(true)
		tt.Frame()
		tt.Frame()
		if closes != 0 || shows != 1 {
			t.Fatalf("重开首两帧不应有新生命周期回调: shows=%d closes=%d", shows, closes)
		}
		uiuxLifecycleSettle(t, tt)
		if closes != 0 {
			t.Fatalf("退场中重开应取消旧 afterClose: closes=%d", closes)
		}
		if shows != 2 {
			t.Fatalf("退场中重开停稳后 afterShow 应再调一次: shows=%d", shows)
		}
		uiuxLifecycleIdle(t, tt, "退场中重开后")

		// 再正常关闭：afterClose 只调这次。
		open.Set(false)
		tt.Frame()
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 || shows != 2 {
			t.Fatalf("重开后再关闭: closes=%d shows=%d, want 1/2", closes, shows)
		}
		uiuxLifecycleIdle(t, tt, "重开后再关闭")
	})
}

// TestUIUXMobilePopupLifecycleClosePaths 确认各关闭路径都归一到 open=false 并
// 在退场停稳后触发 afterClose，同时与 OnClose（交互关闭动作发生时立即触发）
// 保持区分：外部 Set(false) 不触发 OnClose；遮罩、关闭图标、Dialog Esc 触发
// OnClose 但不触发 afterClose 直到退场结束。
func TestUIUXMobilePopupLifecycleClosePaths(t *testing.T) {
	t.Run("external-set-false", func(t *testing.T) {
		open := ui.NewSignal(false)
		var closes, onCloses int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("外部关闭内容"),
				PopupAfterClose(func() { closes++ }),
				PopupOnClose(func() { onCloses++ }),
			)
		})
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		open.Set(false)
		tt.Frame()
		if closes != 0 || onCloses != 0 {
			t.Fatalf("外部 Set(false) 退场首帧: afterClose=%d onClose=%d", closes, onCloses)
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 || onCloses != 0 {
			t.Fatalf("外部 Set(false) 应只调 afterClose 一次且不调 OnClose: after=%d on=%d", closes, onCloses)
		}
		uiuxLifecycleIdle(t, tt, "外部 Set(false)")
	})

	t.Run("mask-click", func(t *testing.T) {
		open := ui.NewSignal(false)
		var closes, onCloses int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("遮罩关闭内容"),
				PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true),
				PopupAfterClose(func() { closes++ }),
				PopupOnClose(func() { onCloses++ }),
			)
		})
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		if closes != 0 {
			t.Fatal("遮罩点击前不应有 afterClose")
		}
		tt.ClickAt(ui.Point{X: 195, Y: 30})
		if open.Get() || onCloses != 1 {
			t.Fatalf("遮罩点击应立即关闭并触发 OnClose 一次: open=%v onClose=%d", open.Get(), onCloses)
		}
		tt.Frame()
		if closes != 0 || !tt.Animating() {
			t.Fatalf("遮罩关闭退场首帧: afterClose=%d anim=%v", closes, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 || onCloses != 1 {
			t.Fatalf("遮罩关闭退场结束: afterClose=%d onClose=%d", closes, onCloses)
		}
		uiuxLifecycleIdle(t, tt, "遮罩关闭")
	})

	t.Run("close-icon", func(t *testing.T) {
		open := ui.NewSignal(false)
		var closes, onCloses int
		tt := uiuxLifecycleShell(open, func() {
			Popup(open, uiuxLifecyclePanel("图标关闭内容"),
				PopupShowCloseIcon(true),
				PopupAfterClose(func() { closes++ }),
				PopupOnClose(func() { onCloses++ }),
			)
		})
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		if err := tt.Click(loc().Close); err != nil {
			t.Fatalf("点击关闭图标失败: %v", err)
		}
		if open.Get() || onCloses != 1 {
			t.Fatalf("关闭图标点击应立即关闭并 OnClose 一次: open=%v onClose=%d", open.Get(), onCloses)
		}
		tt.Frame()
		if closes != 0 || !tt.Animating() {
			t.Fatalf("关闭图标退场首帧: afterClose=%d anim=%v", closes, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 {
			t.Fatalf("关闭图标退场结束 afterClose=%d, want 1", closes)
		}
		uiuxLifecycleIdle(t, tt, "关闭图标")
	})

	t.Run("dialog-escape", func(t *testing.T) {
		open := ui.NewSignal(false)
		var shows, closes, onCloses, cancels int
		tt := uiuxLifecycleShell(open, func() {
			Dialog(open, "对话框标题", DialogContent("对话正文"),
				DialogOnCancel(func() { cancels++ }),
				DialogOnClose(func() { onCloses++ }),
				DialogAfterShow(func() { shows++ }),
				DialogAfterClose(func() { closes++ }),
			)
		})
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if shows != 0 {
			t.Fatal("Dialog 入场首帧不应调用 afterShow")
		}
		uiuxLifecycleSettle(t, tt)
		if shows != 1 {
			t.Fatalf("Dialog 入场停稳 afterShow 应恰一次: %d", shows)
		}
		tt.Key(0, ui.KeyEscape)
		if open.Get() || onCloses != 1 || cancels != 1 {
			t.Fatalf("Esc 应立即关闭 Dialog 并触发 Cancel/OnClose: open=%v on=%d cancel=%d", open.Get(), onCloses, cancels)
		}
		tt.Frame()
		if closes != 0 || !tt.Animating() {
			t.Fatalf("Dialog Esc 退场首帧: afterClose=%d anim=%v", closes, tt.Animating())
		}
		uiuxLifecycleSettle(t, tt)
		tt.Frame()
		if closes != 1 {
			t.Fatalf("Dialog Esc 退场结束 afterClose=%d, want 1", closes)
		}
		uiuxLifecycleIdle(t, tt, "Dialog Esc")
	})
}

// TestUIUXMobilePopupLifecycleReentrant 覆盖回调内再次改 open（重入）：afterShow
// 中关闭应进入退场并在停稳后 afterClose；afterClose 中重开应重新入场并再次
// afterShow。pending 状态在回调前清掉，重入既不重复也不丢失回调。
func TestUIUXMobilePopupLifecycleReentrant(t *testing.T) {
	open := ui.NewSignal(false)
	var shows, closes int
	tt := uiuxLifecycleShell(open, func() {
		Popup(open, uiuxLifecyclePanel("重入内容"),
			PopupAfterShow(func() {
				shows++
				if shows == 1 {
					open.Set(false)
				}
			}),
			PopupAfterClose(func() {
				closes++
				if closes == 1 {
					open.Set(true)
				}
			}),
		)
	})
	defer tt.Close()
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	for waited := 0; waited < 4000 && (shows != 2 || closes != 1 || tt.Animating() || tt.Timers() != 0); waited += 16 {
		tt.Advance(16 * time.Millisecond)
	}
	tt.Frame()
	if shows != 2 || closes != 1 {
		t.Fatalf("回调内重入应完成两次打开/一次关闭: shows=%d closes=%d open=%v anim=%v timers=%d",
			shows, closes, open.Get(), tt.Animating(), tt.Timers())
	}
	if !open.Get() {
		t.Fatal("afterClose 中重开后最终应保持 open=true")
	}
	uiuxLifecycleIdle(t, tt, "回调重入后")
}

// TestUIUXMobilePopupLifecycleCenter 覆盖 CenterPopup 共用 Popup 状态机：
// 停稳需要等居中卡片（centerSpring 钳位曲线）与遮罩（maskSpring）都结束；
// 入场/退场首帧与中间帧不回调，停稳/ghost 结束后各恰一次。
func TestUIUXMobilePopupLifecycleCenter(t *testing.T) {
	open := ui.NewSignal(false)
	var (
		tt                            *ui.Tester
		shows, closes                 int
		showAnimating, closeAnimating bool
	)
	var openAt, closeAt, showAt, closeCalledAt time.Time
	firstClock := true
	tt = uiuxLifecycleShell(open, func() {
		ui.Watch(open.Get, func(on, _ bool) {
			if firstClock {
				firstClock = false
				return
			}
			if on {
				openAt = ui.Current().Now()
			} else {
				closeAt = ui.Current().Now()
			}
		})
		CenterPopup(open, func() {
			ui.Box().Style(s.Width(160), s.Height(80), s.Background(s.Hex("#ffffff"))).Label("居中内容")
		},
			PopupCloseOnMaskClick(true),
			PopupAfterShow(func() {
				shows++
				showAt = ui.Current().Now()
				showAnimating = tt.Animating()
			}),
			PopupAfterClose(func() {
				closes++
				closeCalledAt = ui.Current().Now()
				closeAnimating = tt.Animating()
			}),
		)
	})
	defer tt.Close()

	if shows != 0 || closes != 0 {
		t.Fatalf("CenterPopup 初始不应回调: %d/%d", shows, closes)
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	if shows != 0 || !tt.Animating() {
		t.Fatalf("CenterPopup 首帧: shows=%d anim=%v", shows, tt.Animating())
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if shows != 0 || !tt.Animating() {
		t.Fatalf("CenterPopup 入场 50ms: shows=%d anim=%v", shows, tt.Animating())
	}
	enterMs := uiuxLifecycleSettle(t, tt)
	if shows != 1 {
		t.Fatalf("CenterPopup 入场停稳 afterShow 应恰一次: %d", shows)
	}
	if showAnimating {
		t.Fatal("CenterPopup afterShow 应在 Animating=false 后调用")
	}
	t.Logf("CenterPopup enter settle: loopSteps=%dms, open→afterShow=%v, Animating=%v",
		enterMs, showAt.Sub(openAt), showAnimating)
	uiuxLifecycleIdle(t, tt, "CenterPopup 入场后")

	tt.ClickAt(ui.Point{X: 10, Y: 10})
	if open.Get() {
		t.Fatal("CenterPopup 点遮罩应关闭")
	}
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("CenterPopup 退场首帧: closes=%d anim=%v", closes, tt.Animating())
	}
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("CenterPopup 退场 50ms: closes=%d anim=%v", closes, tt.Animating())
	}
	exitMs := uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 {
		t.Fatalf("CenterPopup 退场停稳 afterClose 应恰一次: %d", closes)
	}
	if closeAnimating {
		t.Fatal("CenterPopup afterClose 应在 Animating=false 后调用")
	}
	t.Logf("CenterPopup exit settle: loopSteps=%dms, open=false→afterClose=%v, Animating=%v",
		exitMs, closeCalledAt.Sub(closeAt), closeAnimating)
	uiuxLifecycleIdle(t, tt, "CenterPopup 退场后")

	// 重开再关，每次真实生命周期各一次。
	open.Set(true)
	tt.Frame()
	uiuxLifecycleSettle(t, tt)
	if shows != 2 {
		t.Fatalf("CenterPopup 重开 afterShow 应再次调用: %d", shows)
	}
	open.Set(false)
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 2 {
		t.Fatalf("CenterPopup 再关 afterClose 应再次调用: %d", closes)
	}
	uiuxLifecycleIdle(t, tt, "CenterPopup 重开后关闭")
}

// TestUIUXMobilePopupLifecycleNoMask 覆盖 PopupShowMask(false)：没有遮罩动效时，
// afterShow 只等弹层体/居中卡片的真实停稳帧，不会因为缺少遮罩而挂起；关闭后
// afterClose 仍按 ghost/行回收结束投递一次。底部与居中入口都走同一实现。
func TestUIUXMobilePopupLifecycleNoMask(t *testing.T) {
	for _, tc := range []struct {
		name   string
		center bool
	}{{"bottom", false}, {"center", true}} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var shows, closes int
			tt := uiuxLifecycleShell(open, func() {
				content := func() {
					ui.Box().Style(
						s.Width(160), s.Height(80), s.Background(s.Hex("#ffffff")),
					).Label("无遮罩内容")
				}
				opts := []PopupOption{
					PopupShowMask(false),
					PopupAfterShow(func() { shows++ }),
					PopupAfterClose(func() { closes++ }),
				}
				if tc.center {
					CenterPopup(open, content, opts...)
				} else {
					Popup(open, content, opts...)
				}
			})
			defer tt.Close()
			if err := tt.Click("打开弹层"); err != nil {
				t.Fatal(err)
			}
			if shows != 0 || !tt.Animating() {
				t.Fatalf("无遮罩打开首帧: shows=%d anim=%v", shows, tt.Animating())
			}
			uiuxLifecycleSettle(t, tt)
			if shows != 1 {
				t.Fatalf("无遮罩入场停稳 afterShow 应恰一次: %d", shows)
			}
			uiuxLifecycleIdle(t, tt, "无遮罩入场后")
			open.Set(false)
			tt.Frame()
			if closes != 0 || !tt.Animating() {
				t.Fatalf("无遮罩退场首帧: closes=%d anim=%v", closes, tt.Animating())
			}
			uiuxLifecycleSettle(t, tt)
			tt.Frame()
			if closes != 1 {
				t.Fatalf("无遮罩退场停稳 afterClose 应恰一次: %d", closes)
			}
			uiuxLifecycleIdle(t, tt, "无遮罩退场后")
		})
	}
}

// TestUIUXMobilePopupLifecycleSwipeClose 覆盖 closeOnSwipe 轻扫关闭路径：手势
// 关闭立即触发 PopupOnClose，之后走与其它路径相同的退场 ghost，停稳后
// afterClose 恰一次。使用既有的 swipePopupText 手势助手（该用例沿用既有轻扫
// 测试的 390×500 窗口与 240 高滑出体）。
func TestUIUXMobilePopupLifecycleSwipeClose(t *testing.T) {
	open := ui.NewSignal(false)
	var onCloses, afterCloses int
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff")),
		).Children(func() {
			Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(240),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() { ui.Text("滑动手势内容") })
			}, PopupPositionOf(PopupBottom), PopupCloseOnSwipe(true),
				PopupOnClose(func() { onCloses++ }),
				PopupAfterClose(func() { afterCloses++ }),
			)
		})
	}, 390, 500)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	uiuxLifecycleSettle(t, tt)
	if afterCloses != 0 {
		t.Fatal("轻扫前不应有 afterClose")
	}
	swipePopupText(t, tt, 0, 100, 80*time.Millisecond)
	if open.Get() || onCloses != 1 {
		t.Fatalf("向下轻扫应立即关闭并触发 OnClose 一次: open=%v onClose=%d", open.Get(), onCloses)
	}
	if afterCloses != 0 || !tt.Animating() {
		t.Fatalf("轻扫关闭退场首帧: afterClose=%d anim=%v", afterCloses, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if afterCloses != 1 {
		t.Fatalf("轻扫关闭退场停稳 afterClose 应恰一次: %d", afterCloses)
	}
	uiuxLifecycleIdle(t, tt, "轻扫关闭后")
}

// TestUIUXMobileDialogLifecycle 覆盖 Dialog 透传 DialogAfterShow/DialogAfterClose：
// 打开停稳 afterShow 一次；用户关闭先触发 OnCancel/OnClose，退场 ghost 结束再
// afterClose 一次；再次打开/外部 Set(false) 生命周期可重复。内部宿主回收钩子与
// 公开回调互不覆盖（另见 HostLifecycleHooks）。
func TestUIUXMobileDialogLifecycle(t *testing.T) {
	open := ui.NewSignal(false)
	var shows, closes, onCloses, cancels, confirms int
	tt := uiuxLifecycleShell(open, func() {
		Dialog(open, "对话框标题", DialogContent("对话正文"),
			DialogOnConfirm(func() { confirms++ }),
			DialogOnCancel(func() { cancels++ }),
			DialogOnClose(func() { onCloses++ }),
			DialogAfterShow(func() { shows++ }),
			DialogAfterClose(func() { closes++ }),
		)
	})
	defer tt.Close()

	if shows != 0 || closes != 0 {
		t.Fatalf("Dialog 初始 open=false 不应回调: shows=%d closes=%d", shows, closes)
	}
	if err := tt.Click("打开弹层"); err != nil {
		t.Fatal(err)
	}
	if shows != 0 || !tt.Animating() {
		t.Fatalf("Dialog 打开首帧: shows=%d anim=%v", shows, tt.Animating())
	}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if shows != 0 || !tt.Animating() {
		t.Fatalf("Dialog 入场 50ms: shows=%d anim=%v", shows, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	if shows != 1 {
		t.Fatalf("Dialog 入场停稳 afterShow 应恰一次: %d", shows)
	}
	uiuxLifecycleIdle(t, tt, "Dialog 入场后")

	// 取消按钮：先触发 OnCancel/OnClose，退场尚未结束时不调 afterClose。
	if err := tt.Click(loc().Cancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	if open.Get() || cancels != 1 || onCloses != 1 || confirms != 0 {
		t.Fatalf("取消应立即关闭并触发 Cancel/OnClose: open=%v cancel=%d close=%d confirm=%d", open.Get(), cancels, onCloses, confirms)
	}
	tt.Frame()
	if closes != 0 || !tt.Animating() {
		t.Fatalf("Dialog 取消退场首帧: afterClose=%d anim=%v", closes, tt.Animating())
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 1 {
		t.Fatalf("Dialog 取消退场结束 afterClose 应恰一次: %d", closes)
	}
	uiuxLifecycleIdle(t, tt, "Dialog 取消后")

	// 外部 open.Set(false) 也要触发 afterClose（且不触发 OnClose/OnCancel）。
	open.Set(true)
	tt.Frame()
	uiuxLifecycleSettle(t, tt)
	if shows != 2 {
		t.Fatalf("Dialog 重开 afterShow 应再次调用: %d", shows)
	}
	open.Set(false)
	tt.Frame()
	if closes != 1 || onCloses != 1 {
		t.Fatalf("Dialog 外部 Set(false) 退场首帧: afterClose=%d onClose=%d", closes, onCloses)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 2 || onCloses != 1 || cancels != 1 || shows != 2 {
		t.Fatalf("Dialog 外部 Set(false) 结束: shows=%d closes=%d onClose=%d cancel=%d", shows, closes, onCloses, cancels)
	}
	uiuxLifecycleIdle(t, tt, "Dialog 外部关闭后")

	// DialogClear 属于程序化关闭：open 置 false，退场结束后 afterClose 一次。
	open.Set(true)
	tt.Frame()
	uiuxLifecycleSettle(t, tt)
	if shows != 3 {
		t.Fatalf("Dialog 再开 afterShow: %d", shows)
	}
	DialogClear()
	tt.Frame()
	if open.Get() || closes != 2 {
		t.Fatalf("DialogClear 应立即 open=false 且先不调 afterClose: open=%v closes=%d", open.Get(), closes)
	}
	uiuxLifecycleSettle(t, tt)
	tt.Frame()
	if closes != 3 {
		t.Fatalf("DialogClear 退场结束 afterClose 应恰一次: %d", closes)
	}
	uiuxLifecycleIdle(t, tt, "DialogClear 后")
}

// TestUIUXMobileDialogHostLifecycleHooks 验证命令式 DialogAlert 的原有窗口宿主
// 回收链不被新增的公开 afterClose 覆盖：确认后内容立即随请求行回收（既有测试
// 语义），内部 dialogAfterClose 回收钩子仍同步执行；公开 DialogAfterClose 在
// 关闭回调后由下一处理拍投递一次。初始 open=true 不调用 DialogAfterShow。
func TestUIUXMobileDialogHostLifecycleHooks(t *testing.T) {
	var (
		shows, afterCloses, onCloses, confirms int
		trace                                  []string
	)
	tt := ui.NewTester(func() {
		Apply(Light())
		Button("弹一条", ButtonOnClick(func() {
			DialogAlert("提示", "命令式正文",
				DialogOnConfirm(func() {
					confirms++
					trace = append(trace, "confirm")
				}),
				DialogOnClose(func() {
					onCloses++
					trace = append(trace, "close")
				}),
				DialogAfterShow(func() {
					shows++
					trace = append(trace, "show")
				}),
				DialogAfterClose(func() {
					afterCloses++
					trace = append(trace, "afterClose")
				}),
			)
		}))
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")

	if err := tt.Click("弹一条"); err != nil {
		t.Fatalf("点击弹一条失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("命令式正文"); !ok {
		t.Fatalf("DialogAlert 未显示: %v", tt.Texts())
	}
	if shows != 0 {
		t.Fatalf("DialogAlert 初始 open=true 不应调用 DialogAfterShow: %d", shows)
	}
	if err := tt.Click(loc().Ok); err != nil {
		t.Fatalf("点击确定失败: %v", err)
	}
	// Click 自身带一帧：内部回收行 + 公开 afterClose 的 After(0) 在下一处理拍投递。
	tt.Frame()
	tt.Frame()
	if confirms != 1 || onCloses != 1 || afterCloses != 1 {
		t.Fatalf("DialogAlert 回调计数不符: confirm=%d close=%d afterClose=%d trace=%v", confirms, onCloses, afterCloses, trace)
	}
	if shows != 0 {
		t.Fatalf("DialogAlert 关闭不应触发 DialogAfterShow: %d", shows)
	}
	// 宿主请求行被立即回收（既有语义）：两帧后内容已消失。
	if tt.HasText("命令式正文") {
		t.Fatalf("DialogAlert 确认后内容未随宿主行回收: %v", tt.Texts())
	}
	wantTrace := []string{"confirm", "close", "afterClose"}
	if len(trace) != len(wantTrace) {
		t.Fatalf("DialogAlert 回调顺序应为 %v，实际 %v", wantTrace, trace)
	}
	for i := range wantTrace {
		if trace[i] != wantTrace[i] {
			t.Fatalf("DialogAlert 回调顺序应为 %v，实际 %v", wantTrace, trace)
		}
	}
	tt.Frame()
	uiuxLifecycleIdle(t, tt, "DialogAlert 回收后")
}

// TestUIUXMobilePopupLifecycleUnmount 覆盖组件卸载/cleanup：
//   - 打开着被卸载：不迟到调用 afterClose，静止无 timer/帧；
//   - 入场中卸载：不迟到调用 afterShow/afterClose；
//   - 退场中卸载：pending afterClose 取消，ghost 被销毁后不迟到调用。
func TestUIUXMobilePopupLifecycleUnmount(t *testing.T) {
	mk := func() (*ui.Tester, *ui.Signal[bool], *ui.Signal[bool], *int, *int) {
		open := ui.NewSignal(false)
		mounted := ui.NewSignal(true)
		shows, closes := 0, 0
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Background(s.Hex("#ffffff")),
			).Children(func() {
				Button("打开弹层", ButtonOnClick(func() { open.Set(true) }))
				ui.Show(mounted, func() {
					Popup(open, uiuxLifecyclePanel("卸载测试内容"),
						PopupAfterShow(func() { shows++ }),
						PopupAfterClose(func() { closes++ }),
					)
				})
			})
		}, 390, 300)
		tt.Frame()
		tt.Frame()
		tt.SetLocale("zh-Hans")
		return tt, open, mounted, &shows, &closes
	}

	t.Run("unmount-while-open", func(t *testing.T) {
		tt, _, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		if *shows != 1 {
			t.Fatalf("打开停稳 afterShow 应一次: %d", *shows)
		}
		mounted.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		if *closes != 0 {
			t.Fatalf("打开着被卸载不应迟到调用 afterClose: %d", *closes)
		}
		if *shows != 1 {
			t.Fatalf("卸载不应再次调用 afterShow: %d", *shows)
		}
		if tt.HasText("卸载测试内容") {
			t.Fatal("卸载后内容应消失")
		}
		uiuxLifecycleIdle(t, tt, "打开着卸载后")
	})

	t.Run("unmount-during-enter", func(t *testing.T) {
		tt, _, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !tt.Animating() {
			t.Fatal("入场应仍在进行")
		}
		mounted.Set(false)
		tt.Frame()
		tt.Frame()
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if *shows != 0 || *closes != 0 {
			t.Fatalf("入场中卸载不应迟到回调: shows=%d closes=%d", *shows, *closes)
		}
		if tt.Animating() {
			t.Fatal("卸载后不应仍有动画")
		}
		uiuxLifecycleIdle(t, tt, "入场中卸载后")
	})

	t.Run("unmount-during-exit", func(t *testing.T) {
		tt, open, mounted, shows, closes := mk()
		defer tt.Close()
		if err := tt.Click("打开弹层"); err != nil {
			t.Fatal(err)
		}
		uiuxLifecycleSettle(t, tt)
		if *shows != 1 {
			t.Fatalf("打开停稳 afterShow 应一次: %d", *shows)
		}
		open.Set(false)
		tt.Frame()
		if *closes != 0 || !tt.Animating() {
			t.Fatalf("退场首帧: closes=%d anim=%v", *closes, tt.Animating())
		}
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
		mounted.Set(false)
		tt.Frame()
		tt.Frame()
		// 继续推进足够长时间 + 多跑几帧：pending afterClose 必须已被卸载 cleanup 取消。
		tt.Advance(1200 * time.Millisecond)
		tt.Frame()
		tt.Frame()
		if *closes != 0 {
			t.Fatalf("退场中卸载后不应迟到调用 afterClose: %d", *closes)
		}
		if *shows != 1 {
			t.Fatalf("卸载不应触发 afterShow: %d", *shows)
		}
		if tt.Animating() {
			t.Fatal("卸载后不应仍有动画")
		}
		uiuxLifecycleIdle(t, tt, "退场中卸载后")
	})
}

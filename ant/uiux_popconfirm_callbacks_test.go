package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxPopconfirmCallbackLog 记录 Popconfirm 回调顺序与次数。
type uiuxPopconfirmCallbackLog struct {
	events              []string
	opens, closes       int
	confirmed, canceled int
}

func (l *uiuxPopconfirmCallbackLog) add(event string) {
	l.events = append(l.events, event)
}

func (l *uiuxPopconfirmCallbackLog) expect(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(l.events, want) {
		t.Fatalf("回调事件序列=%v, want %v", l.events, want)
	}
}

// uiuxPopconfirmCallbacksTT 构建 Light 480×300 的 Popconfirm 回调测试界面；
// 默认挂上 OnConfirm/OnCancel/OnOpenChange 记录器，extra 可覆盖默认选项。
func uiuxPopconfirmCallbacksTT(t *testing.T, hover bool,
	extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
	t.Helper()
	log := &uiuxPopconfirmCallbackLog{}
	opts := []ant.PopconfirmOption{
		ant.PopconfirmOnConfirm(func() {
			log.confirmed++
			log.add("confirm")
		}),
		ant.PopconfirmOnCancel(func() {
			log.canceled++
			log.add("cancel")
		}),
		ant.PopconfirmOnOpenChange(func(open bool) {
			if open {
				log.opens++
				log.add("open")
			} else {
				log.closes++
				log.add("close")
			}
		}),
		ant.PopconfirmTitle(uiuxPopconfirmTitle),
		ant.PopconfirmOkText(uiuxPopconfirmOK),
		ant.PopconfirmCancelText(uiuxPopconfirmCancel),
	}
	if hover {
		opts = append(opts, ant.PopconfirmHover())
	}
	opts = append(opts, extra...)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor)
			}, opts...)
			ant.Button("其他位置")
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, log
}

// TestUIUXPopconfirmCallbacksDefaultNil：不传回调或显式传 nil 时，点击/确认/取消/
// Esc/外部点击/Enter-Space 的既有行为与关闭结果不变，也不 panic。
func TestUIUXPopconfirmCallbacksDefaultNil(t *testing.T) {
	t.Run("oldBehaviorWithoutCallbacks", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, false)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("初始不应显示 Popconfirm")
		}

		// 点击打开 → 取消：只关闭，不触发 onConfirm。
		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击触发器应打开 Popconfirm")
		}
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 0 || cnt.inline != 1 {
			t.Fatalf("取消后 shown=%v confirmed=%d inline=%d, want false/0/1",
				uiuxPopconfirmShown(tt), cnt.confirmed, cnt.inline)
		}

		// 点击打开 → 确认：onConfirm 恰一次并关闭。
		tt.ClickAt(anchor)
		tt.Frame()
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 1 {
			t.Fatalf("确认后 shown=%v confirmed=%d, want false/1",
				uiuxPopconfirmShown(tt), cnt.confirmed)
		}

		// Esc 立即关闭。
		tt.ClickAt(anchor)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭默认 Popconfirm")
		}

		// 外部点击立即关闭。
		tt.ClickAt(anchor)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("外部点击应关闭默认 Popconfirm")
		}

		// Enter / Space 保留键盘切换开合。
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
				t.Fatalf("聚焦触发器失败: %v", err)
			}
			tt.Frame()
			tt.Key(0, key)
			tt.Frame()
			if !uiuxPopconfirmShown(tt) {
				t.Fatalf("按 %v 后应打开 Popconfirm", key)
			}
			tt.Key(0, key)
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Fatalf("再次按 %v 后应关闭 Popconfirm", key)
			}
		}
		if cnt.confirmed != 1 {
			t.Fatalf("关闭路径不应再触发 onConfirm，got %d", cnt.confirmed)
		}
	})

	t.Run("explicitNilCallbacks", func(t *testing.T) {
		tt, _ := uiuxPopconfirmHoverTT(t, false,
			ant.PopconfirmOnConfirm(nil),
			ant.PopconfirmOnCancel(nil),
			ant.PopconfirmOnOpenChange(nil),
		)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时点击仍应打开")
		}
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("nil 回调时点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时点击取消仍应关闭")
		}
		tt.ClickAt(anchor)
		tt.Frame()
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("nil 回调时点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时点击确认仍应关闭")
		}
		tt.ClickAt(anchor)
		tt.Frame()
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时 Esc 仍应关闭")
		}
		tt.ClickAt(anchor)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时外部点击仍应关闭")
		}
	})

	t.Run("explicitNilHoverCallbacks", func(t *testing.T) {
		tt, _ := uiuxPopconfirmHoverTT(t, true,
			ant.PopconfirmOnConfirm(nil),
			ant.PopconfirmOnCancel(nil),
			ant.PopconfirmOnOpenChange(nil),
		)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时悬停 150ms 仍应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(150 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("nil 回调时悬停离开仍应自动关闭")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("nil 回调 hover 关闭后不应残留定时器，Timers=%d", got)
		}
	})
}

// TestUIUXPopconfirmCallbacksOpenChangePaths：OnOpenChange 初始不调用；同一状态重复
// 置位不重复调用；点击、指针释放、Enter/Space 与 OnTriggerClick 各路径打开/关闭均
// 只在布尔状态真正变化时回调一次。
func TestUIUXPopconfirmCallbacksOpenChangePaths(t *testing.T) {
	t.Run("initialAndClosedInputs", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, false)
		defer tt.Close()
		log.expect(t)
		if log.opens != 0 || log.closes != 0 {
			t.Fatalf("初始化不应触发 OnOpenChange：opens=%d closes=%d", log.opens, log.closes)
		}
		// 关闭态下的 Esc / 外部点击不得重复回调 false。
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		log.expect(t)
		if log.opens != 0 || log.closes != 0 {
			t.Fatalf("关闭态输入不应触发 OnOpenChange：opens=%d closes=%d", log.opens, log.closes)
		}
	})

	t.Run("clickToggleAndClosePaths", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, false)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		outside := ui.Point{X: 8, Y: 8}

		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击触发器应打开")
		}
		log.expect(t, "open")

		// 再次点击触发器（本地 toggle）关闭：close 只一次。
		tt.ClickAt(anchor)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("再次点击触发器应关闭")
		}
		log.expect(t, "open", "close")

		// 关闭态再按 Esc / 点击外部：不再重复 close。
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.ClickAt(outside)
		tt.Frame()
		log.expect(t, "open", "close")

		// 打开 → 点击外部：close 一次。
		tt.ClickAt(anchor)
		tt.Frame()
		log.expect(t, "open", "close", "open")
		tt.ClickAt(outside)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("点击外部应关闭")
		}
		log.expect(t, "open", "close", "open", "close")

		// 打开 → Esc：close 一次；空按 Esc 不重复。
		tt.ClickAt(anchor)
		tt.Frame()
		log.expect(t, "open", "close", "open", "close", "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭")
		}
		log.expect(t, "open", "close", "open", "close", "open", "close")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		log.expect(t, "open", "close", "open", "close", "open", "close")

		if log.opens != 3 || log.closes != 3 {
			t.Fatalf("OnOpenChange 次数 opens=%d closes=%d, want 3/3", log.opens, log.closes)
		}
		if log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("开合路径不应触发确认/取消：confirmed=%d canceled=%d", log.confirmed, log.canceled)
		}
	})

	t.Run("pointerPressRelease", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, false)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		// 仅按下不打开，也不触发 OnOpenChange。
		tt.PressButton(anchor, 0, 1)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("仅按下指针不应打开 Popconfirm")
		}
		log.expect(t)
		// 指针在触发器内释放才打开，正好一次 true。
		tt.ReleaseButton(anchor, 0)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("在触发器内释放指针应打开")
		}
		log.expect(t, "open")

		// 按下后移到外部释放不算点击：仍打开，不触发 close。
		tt.PressButton(anchor, 0, 1)
		tt.Frame()
		tt.ReleaseButton(ui.Point{X: 8, Y: 8}, 0)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("在触发器外释放不应关闭已打开的 Popconfirm")
		}
		log.expect(t, "open")

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭")
		}
		log.expect(t, "open", "close")
		if log.opens != 1 || log.closes != 1 {
			t.Fatalf("指针释放路径 opens=%d closes=%d, want 1/1", log.opens, log.closes)
		}
	})

	t.Run("keyboardEnterSpace", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, false)
		defer tt.Close()
		var want []string
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
				t.Fatalf("聚焦触发器失败: %v", err)
			}
			tt.Frame()
			tt.Key(0, key)
			tt.Frame()
			if !uiuxPopconfirmShown(tt) {
				t.Fatalf("按 %v 应打开 Popconfirm", key)
			}
			want = append(want, "open")
			log.expect(t, want...)
			tt.Key(0, key)
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Fatalf("再次按 %v 应关闭 Popconfirm", key)
			}
			want = append(want, "close")
			log.expect(t, want...)
		}
		if log.opens != 2 || log.closes != 2 {
			t.Fatalf("键盘开合 opens=%d closes=%d, want 2/2", log.opens, log.closes)
		}
		if log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("键盘开合不应触发确认/取消：confirmed=%d canceled=%d", log.confirmed, log.canceled)
		}
	})

	t.Run("onTriggerClickPath", func(t *testing.T) {
		triggered := 0
		tt, log := uiuxPopconfirmCallbacksTT(t, false,
			ant.PopconfirmOnTriggerClick(func() { triggered++ }))
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式点击应打开")
		}
		log.expect(t, "open")
		if triggered != 1 {
			t.Fatalf("OnTriggerClick 点击回调=%d, want 1", triggered)
		}

		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式 Enter 应切换关闭")
		}
		log.expect(t, "open", "close")
		if triggered != 2 {
			t.Fatalf("Enter 后 OnTriggerClick 回调=%d, want 2", triggered)
		}

		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("再次 Enter 应打开")
		}
		log.expect(t, "open", "close", "open")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("第三次 Enter 应关闭")
		}
		log.expect(t, "open", "close", "open", "close")
		if triggered != 4 {
			t.Fatalf("OnTriggerClick 回调=%d, want 4", triggered)
		}
		if log.opens != 2 || log.closes != 2 {
			t.Fatalf("OnTriggerClick 路径 opens=%d closes=%d, want 2/2", log.opens, log.closes)
		}
	})
}

// TestUIUXPopconfirmCallbacksCancelConfirmOrder：取消/确认/关闭各路径的事件顺序与
// 次数；OnCancel 仅取消按钮触发一次且不触发 OnConfirm；确认先 OnConfirm 再关闭；
// 取消按钮对齐上游 settingOpen(false) → onCancelProp：先 OnOpenChange(false) 再
// OnCancel；关闭后统一只触发一次 OnOpenChange(false)。
func TestUIUXPopconfirmCallbacksCancelConfirmOrder(t *testing.T) {
	tt, log := uiuxPopconfirmCallbacksTT(t, false)
	defer tt.Close()
	anchor := uiuxPopconfirmAnchorCenter(t, tt)
	outside := ui.Point{X: 8, Y: 8}

	log.expect(t)

	// 点击打开 → 取消：close → cancel（先 OnOpenChange(false) 再 OnCancel），
	// 且不触发 confirm。
	tt.ClickAt(anchor)
	tt.Frame()
	log.expect(t, "open")
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("取消后应关闭")
	}
	log.expect(t, "open", "close", "cancel")
	if log.confirmed != 0 || log.canceled != 1 {
		t.Fatalf("取消后 confirmed=%d canceled=%d, want 0/1", log.confirmed, log.canceled)
	}

	// 点击打开 → 确认：confirm → close，OnCancel 不增加。
	tt.ClickAt(anchor)
	tt.Frame()
	log.expect(t, "open", "close", "cancel", "open")
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("确认后应关闭")
	}
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 1 {
		t.Fatalf("确认后 confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
	}

	// Esc 关闭：无 confirm/cancel 回调，OnOpenChange(false) 一次。
	tt.ClickAt(anchor)
	tt.Frame()
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Esc 应关闭")
	}
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open", "close")

	// 点击外部关闭：无 confirm/cancel 回调，OnOpenChange(false) 一次。
	tt.ClickAt(anchor)
	tt.Frame()
	log.expect(t, "open", "close", "cancel", "open", "confirm", "close", "open", "close", "open")
	tt.ClickAt(outside)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("点击外部应关闭")
	}
	log.expect(t,
		"open", "close", "cancel",
		"open", "confirm", "close",
		"open", "close",
		"open", "close",
	)

	tt.Advance(250 * time.Millisecond)
	log.expect(t,
		"open", "close", "cancel",
		"open", "confirm", "close",
		"open", "close",
		"open", "close",
	)
	if log.confirmed != 1 || log.canceled != 1 {
		t.Fatalf("最终回调 confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
	}
	if log.opens != 4 || log.closes != 4 {
		t.Fatalf("最终 OnOpenChange opens=%d closes=%d, want 4/4", log.opens, log.closes)
	}
	if uiuxPopconfirmShown(tt) {
		t.Fatal("稳定后不应幽灵重开")
	}
}

// TestUIUXPopconfirmCallbacksHover：PopconfirmHover 的悬停打开/离开自动关闭、面板内
// 保持、快速进出/重入、确认/取消/Esc/外部点击/键盘/OnTriggerClick 路径上，每次真实
// 状态变化只触发一次 OnOpenChange，且不残留定时器、不出现幽灵回调。
func TestUIUXPopconfirmCallbacksHover(t *testing.T) {
	t.Run("hoverOpenPanelStayAndLeave", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		if uiuxPopconfirmShown(tt) || log.opens != 0 || log.closes != 0 {
			t.Fatalf("初始不应打开或回调：shown=%v opens=%d closes=%d",
				uiuxPopconfirmShown(tt), log.opens, log.closes)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("初始定时器=%d, want 0", got)
		}

		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		if uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 0ms 不应打开")
		}
		log.expect(t)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停进入应有 1 个 enter timer，Timers=%d", got)
		}
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		log.expect(t, "open")
		if log.opens != 1 || log.closes != 0 || tt.Timers() != 0 {
			t.Fatalf("悬停打开后 opens=%d closes=%d Timers=%d, want 1/0/0",
				log.opens, log.closes, tt.Timers())
		}

		// 锚点 → 面板：保持打开，不产生额外开合回调。
		body, ok := tt.Find(uiuxPopconfirmMessage)
		if !ok {
			t.Fatal("找不到 Popconfirm 正文")
		}
		tt.MoveTo(body.Center())
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) || tt.Timers() != 0 {
			t.Fatalf("进入面板后应保持打开且无定时器：shown=%v Timers=%d",
				uiuxPopconfirmShown(tt), tt.Timers())
		}
		log.expect(t, "open")

		// 离开锚点与面板：先保持，约 100ms 后自动关闭并只回调一次 close。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("离开后应立即保持，等待 mouseLeaveDelay=100ms")
		}
		if got := tt.Timers(); got != 1 {
			t.Fatalf("悬停离开应有 1 个 pending close timer，Timers=%d", got)
		}
		log.expect(t, "open")
		tt.Advance(150 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("离开 150ms 后应自动关闭")
		}
		log.expect(t, "open", "close")
		if log.opens != 1 || log.closes != 1 || tt.Timers() != 0 {
			t.Fatalf("悬停关闭后 opens=%d closes=%d Timers=%d, want 1/1/0",
				log.opens, log.closes, tt.Timers())
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close")
		if log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("悬停开合不应触发确认/取消：confirmed=%d canceled=%d",
				log.confirmed, log.canceled)
		}
	})

	t.Run("quickHoverReenterNoGhost", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		outside := ui.Point{X: 8, Y: 8}

		// 进入延迟内离开：撤销 pending enter，回调为空、无幽灵打开。
		tt.MoveTo(anchor)
		if got := tt.Timers(); got != 1 {
			t.Fatalf("进入后应有 1 个 enter timer，Timers=%d", got)
		}
		tt.MoveTo(outside)
		if got := tt.Timers(); got != 0 {
			t.Fatalf("进入延迟内离开应取消 enter timer，Timers=%d", got)
		}
		tt.Advance(200 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("进入延迟内离开不应幽灵打开")
		}
		log.expect(t)

		// 快速进/出/重入后停留：只打开一次。
		tt.MoveTo(anchor)
		tt.MoveTo(outside)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("重入后停留 150ms 应打开")
		}
		log.expect(t, "open")
		if log.opens != 1 || log.closes != 0 || tt.Timers() != 0 {
			t.Fatalf("快速重入后 opens=%d closes=%d Timers=%d, want 1/0/0",
				log.opens, log.closes, tt.Timers())
		}

		// 离开进入 close 延迟，期内回到锚点：取消关闭，仍打开且不重复 open。
		tt.MoveTo(outside)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		tt.MoveTo(anchor)
		tt.Advance(200 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) || tt.Timers() != 0 {
			t.Fatalf("close 延迟内回到锚点应取消关闭：shown=%v Timers=%d",
				uiuxPopconfirmShown(tt), tt.Timers())
		}
		log.expect(t, "open")
		if log.opens != 1 || log.closes != 0 {
			t.Fatalf("取消关闭不应重复回调 opens=%d closes=%d, want 1/0",
				log.opens, log.closes)
		}

		// 真正离开自动关闭，随后再次悬停打开：各一次 close/open。
		tt.MoveTo(outside)
		tt.Advance(150 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("离开 150ms 后应关闭")
		}
		log.expect(t, "open", "close")
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("再次悬停 150ms 应打开")
		}
		log.expect(t, "open", "close", "open")
		if log.opens != 2 || log.closes != 1 {
			t.Fatalf("再次悬停后 opens=%d closes=%d, want 2/1", log.opens, log.closes)
		}

		// 打开状态下离开、又于 leave 期回到锚点：无重复 open；Esc 只 close 一次。
		tt.MoveTo(outside)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("离开后应有 1 个 pending close timer，Timers=%d", got)
		}
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) || tt.Timers() != 0 {
			t.Fatalf("leave 期回到锚点应保持打开：shown=%v Timers=%d",
				uiuxPopconfirmShown(tt), tt.Timers())
		}
		log.expect(t, "open", "close", "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭悬停打开的 Popconfirm")
		}
		log.expect(t, "open", "close", "open", "close")
		if log.opens != 2 || log.closes != 2 || tt.Timers() != 0 {
			t.Fatalf("Esc 后 opens=%d closes=%d Timers=%d, want 2/2/0",
				log.opens, log.closes, tt.Timers())
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close", "open", "close")
	})

	t.Run("hoverConfirmOnce", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open")
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("悬停打开后点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("确认后应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 || log.opens != 1 || log.closes != 1 {
			t.Fatalf("hover 确认后 confirmed=%d canceled=%d opens=%d closes=%d, want 1/0/1/1",
				log.confirmed, log.canceled, log.opens, log.closes)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("确认关闭后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "confirm", "close")
	})

	t.Run("hoverCancelOnce", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open")
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("悬停打开后点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("取消后应关闭")
		}
		log.expect(t, "open", "close", "cancel")
		if log.confirmed != 0 || log.canceled != 1 || log.opens != 1 || log.closes != 1 {
			t.Fatalf("hover 取消后 confirmed=%d canceled=%d opens=%d closes=%d, want 0/1/1/1",
				log.confirmed, log.canceled, log.opens, log.closes)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("取消关闭后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close", "cancel")
	})

	t.Run("hoverEscapeAndOutside", func(t *testing.T) {
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		outside := ui.Point{X: 8, Y: 8}

		// Esc 立即关闭，只回调一次 close；之后不幽灵重开。
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应立即关闭 hover Popconfirm")
		}
		log.expect(t, "open", "close")
		if got := tt.Timers(); got != 0 {
			t.Fatalf("Esc 后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close")

		// 移出后出现 pending close timer，此时点击外部立即关闭并取消计时器；
		// 之后到点也不再重复 close。
		tt.MoveTo(outside)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open", "close", "open")
		tt.MoveTo(outside)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("移出后应有 1 个 pending close timer，Timers=%d", got)
		}
		log.expect(t, "open", "close", "open")
		tt.ClickAt(outside)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("外部点击应立即关闭 hover Popconfirm")
		}
		log.expect(t, "open", "close", "open", "close")
		if got := tt.Timers(); got != 0 {
			t.Fatalf("外部点击立即关闭后应取消 pending close timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close", "open", "close")
		if log.opens != 2 || log.closes != 2 {
			t.Fatalf("Esc/外部点击后 opens=%d closes=%d, want 2/2", log.opens, log.closes)
		}
	})

	t.Run("hoverClickToggleAndKeyboard", func(t *testing.T) {
		// 悬停打开后点击锚点收起；移出重入悬停再次打开；再按 Enter 关闭。
		tt, log := uiuxPopconfirmCallbacksTT(t, true)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		outside := ui.Point{X: 8, Y: 8}

		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open")
		tt.ClickAt(anchor)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("hover 打开后点击锚点应按本地 toggle 收起")
		}
		log.expect(t, "open", "close")
		if got := tt.Timers(); got != 0 {
			t.Fatalf("点击收起后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		log.expect(t, "open", "close")
		if uiuxPopconfirmShown(tt) {
			t.Fatal("点击收起后不应自动重开")
		}

		tt.MoveTo(outside)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("移出后重新悬停 150ms 应再次打开")
		}
		log.expect(t, "open", "close", "open")
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭再次悬停打开的 Popconfirm")
		}
		log.expect(t, "open", "close", "open", "close")

		// 键盘 Enter 打开（非 hoverOwned）：指针经过/离开不触发回调，再次 Enter 关闭。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下 Enter 仍应打开")
		}
		log.expect(t, "open", "close", "open", "close", "open")
		if got := tt.Timers(); got != 0 {
			t.Fatalf("键盘打开后不应有悬停定时器，Timers=%d", got)
		}
		tt.MoveTo(anchor)
		tt.Advance(200 * time.Millisecond)
		tt.MoveTo(outside)
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("键盘打开的 Popconfirm 不应被 hover 经过/离开误关")
		}
		log.expect(t, "open", "close", "open", "close", "open")
		if got := tt.Timers(); got != 0 {
			t.Fatalf("键盘打开后 hover 经过不应残留定时器，Timers=%d", got)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭键盘打开的 Popconfirm")
		}
		log.expect(t, "open", "close", "open", "close", "open", "close")
		if log.opens != 3 || log.closes != 3 {
			t.Fatalf("hover 点击/键盘路径 opens=%d closes=%d, want 3/3",
				log.opens, log.closes)
		}
	})

	t.Run("hoverOnTriggerClick", func(t *testing.T) {
		triggered := 0
		tt, log := uiuxPopconfirmCallbacksTT(t, true,
			ant.PopconfirmOnTriggerClick(func() { triggered++ }))
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		outside := ui.Point{X: 8, Y: 8}

		// 悬停打开不走 OnTriggerClick；离开自动关闭。
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		log.expect(t, "open")
		if triggered != 0 {
			t.Fatalf("悬停打开不应调用 OnTriggerClick，got %d", triggered)
		}
		tt.MoveTo(outside)
		tt.Advance(150 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("悬停离开应自动关闭")
		}
		log.expect(t, "open", "close")

		// 点击锚点走统一 OnClick 打开；非 hoverOwned，移出不自动关。
		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下 OnTriggerClick 点击仍应打开")
		}
		log.expect(t, "open", "close", "open")
		if triggered != 1 {
			t.Fatalf("OnTriggerClick 点击回调=%d, want 1", triggered)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("点击打开后不应残留 enter timer，Timers=%d", got)
		}
		tt.MoveTo(outside)
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 打开的不应被 hover 离开误关")
		}
		log.expect(t, "open", "close", "open")

		// Enter 走同一 OnClick 切换关闭，Esc 不回调 OnTriggerClick。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式下 Enter 应切换关闭")
		}
		log.expect(t, "open", "close", "open", "close")
		if triggered != 2 {
			t.Fatalf("Enter 后 OnTriggerClick 回调=%d, want 2", triggered)
		}
		if log.opens != 2 || log.closes != 2 {
			t.Fatalf("hover+OnTriggerClick opens=%d closes=%d, want 2/2",
				log.opens, log.closes)
		}
	})
}

// TestUIUXPopconfirmCallbacksReentrantSignalWrite：OnOpenChange 回调内写应用信号、
// 联动文本更新时不重入/递归，也不重复回调；每次真实状态变化仍只一次。
func TestUIUXPopconfirmCallbacksReentrantSignalWrite(t *testing.T) {
	writes := ui.NewSignal(0)
	var events []string
	confirmed, canceled := 0, 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor)
			},
				ant.PopconfirmTitle(uiuxPopconfirmTitle),
				ant.PopconfirmOkText(uiuxPopconfirmOK),
				ant.PopconfirmCancelText(uiuxPopconfirmCancel),
				ant.PopconfirmOnConfirm(func() { confirmed++ }),
				ant.PopconfirmOnCancel(func() { canceled++ }),
				ant.PopconfirmOnOpenChange(func(open bool) {
					if open {
						events = append(events, "open")
					} else {
						events = append(events, "close")
					}
					writes.Set(writes.Peek() + 1)
				}),
			)
			ui.Textf("callback-writes=%d", writes)
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if writes.Peek() != 0 || len(events) != 0 {
		t.Fatalf("初始不应有回调写入：writes=%d events=%v", writes.Peek(), events)
	}
	if !tt.HasText("callback-writes=0") {
		t.Fatal("初始联动文本应为 callback-writes=0")
	}

	anchor := uiuxPopconfirmAnchorCenter(t, tt)
	tt.ClickAt(anchor)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("点击应打开")
	}
	if !slices.Equal(events, []string{"open"}) || writes.Peek() != 1 {
		t.Fatalf("打开回调 events=%v writes=%d, want [open]/1", events, writes.Peek())
	}
	if !tt.HasText("callback-writes=1") {
		t.Fatal("OnOpenChange 内 Set 应用信号后联动文本应更新为 callback-writes=1")
	}
	tt.Advance(200 * time.Millisecond)
	if !slices.Equal(events, []string{"open"}) || writes.Peek() != 1 {
		t.Fatalf("回调写入后不应递归重复：events=%v writes=%d", events, writes.Peek())
	}

	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("取消后应关闭")
	}
	if !slices.Equal(events, []string{"open", "close"}) || writes.Peek() != 2 {
		t.Fatalf("关闭回调 events=%v writes=%d, want [open close]/2", events, writes.Peek())
	}
	if !tt.HasText("callback-writes=2") {
		t.Fatal("关闭回调内 Set 应用信号后联动文本应更新为 callback-writes=2")
	}
	if confirmed != 0 || canceled != 1 {
		t.Fatalf("取消后 confirmed=%d canceled=%d, want 0/1", confirmed, canceled)
	}
	tt.Advance(300 * time.Millisecond)
	if !slices.Equal(events, []string{"open", "close"}) || writes.Peek() != 2 {
		t.Fatalf("稳定后不应再回调或写入：events=%v writes=%d", events, writes.Peek())
	}
}

// TestUIUXPopconfirmCallbacksUnmountCleanup：OnOpenChange(false) 回调里重建/卸载
// 组件不递归不 panic；hover 的 pending enter/close 定时器在卸载或关闭时仍被清理，
// 且不会产生幽灵开合回调。
func TestUIUXPopconfirmCallbacksUnmountCleanup(t *testing.T) {
	t.Run("closeCallbackUnmounts", func(t *testing.T) {
		visible := ui.NewSignal(true)
		var events []string
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ui.Show(visible, func() {
					ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
						return ant.Button(uiuxPopconfirmAnchor)
					},
						ant.PopconfirmTitle(uiuxPopconfirmTitle),
						ant.PopconfirmOkText(uiuxPopconfirmOK),
						ant.PopconfirmCancelText(uiuxPopconfirmCancel),
						ant.PopconfirmOnOpenChange(func(open bool) {
							if open {
								events = append(events, "open")
								return
							}
							events = append(events, "close")
							// 应用在关闭回调里收起承载 Popconfirm 的容器（重建/卸载）。
							visible.Set(false)
						}),
					)
				})
				ant.Button("其他位置")
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if !tt.HasText(uiuxPopconfirmAnchor) {
			t.Fatal("初始应渲染 Popconfirm 触发器")
		}
		anchor := uiuxPopconfirmAnchorCenter(t, tt)

		tt.ClickAt(anchor)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击应打开")
		}
		if !slices.Equal(events, []string{"open"}) {
			t.Fatalf("打开事件=%v, want [open]", events)
		}

		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("关闭回调卸载容器后 Popconfirm 应消失")
		}
		if visible.Peek() {
			t.Fatal("关闭回调应把 visible 信号置为 false")
		}
		if !slices.Equal(events, []string{"open", "close"}) {
			t.Fatalf("关闭回调事件=%v, want [open close]", events)
		}
		tt.Advance(300 * time.Millisecond)
		if !slices.Equal(events, []string{"open", "close"}) {
			t.Fatalf("卸载后不应幽灵回调：%v", events)
		}
	})

	t.Run("hoverPendingTimersCleanedWithCallbacks", func(t *testing.T) {
		show := ui.NewSignal(true)
		var events []string
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ui.Show(show, func() {
					ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
						return ant.Button(uiuxPopconfirmAnchor)
					},
						ant.PopconfirmHover(),
						ant.PopconfirmTitle(uiuxPopconfirmTitle),
						ant.PopconfirmOkText(uiuxPopconfirmOK),
						ant.PopconfirmCancelText(uiuxPopconfirmCancel),
						ant.PopconfirmOnConfirm(func() {}),
						ant.PopconfirmOnOpenChange(func(open bool) {
							if open {
								events = append(events, "open")
							} else {
								events = append(events, "close")
							}
						}),
					)
				})
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		anchorInfo, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
		if !ok {
			t.Fatal("未找到 Popconfirm 锚点")
		}

		// 进入延迟尚未到期时卸载：取消 enter timer，不触发 open。
		tt.MoveTo(anchorInfo.Bounds.Center())
		if got := tt.Timers(); got != 1 {
			t.Fatalf("卸载前应有 1 个 pending enter timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("卸载应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || len(events) != 0 {
			t.Fatalf("卸载后不应幽灵打开或回调：shown=%v events=%v",
				uiuxPopconfirmShown(tt), events)
		}

		// 指针移到外部后重新挂载：初始关闭，悬停仍打开并回调一次 open。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		show.Set(true)
		tt.Frame()
		tt.Frame()
		anchorInfo, ok = tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
		if !ok {
			t.Fatal("重新挂载后未找到 Popconfirm 锚点")
		}
		if uiuxPopconfirmShown(tt) || len(events) != 0 {
			t.Fatalf("重新挂载应为关闭初态且无回调：shown=%v events=%v",
				uiuxPopconfirmShown(tt), events)
		}
		tt.MoveTo(anchorInfo.Bounds.Center())
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("重新挂载后悬停 150ms 应打开")
		}
		if !slices.Equal(events, []string{"open"}) {
			t.Fatalf("重新挂载悬停打开事件=%v, want [open]", events)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("悬停打开后不应残留 timer，Timers=%d", got)
		}

		// 离开产生 pending close timer 后卸载：取消 close timer，不产生幽灵 close。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("卸载前应有 1 个 pending close timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("卸载应取消 pending close timer，Timers=%d", got)
		}
		if !slices.Equal(events, []string{"open"}) {
			t.Fatalf("卸载后不应幽灵回调 close：%v", events)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || !slices.Equal(events, []string{"open"}) {
			t.Fatalf("卸载稳定后应无幽灵状态：shown=%v events=%v",
				uiuxPopconfirmShown(tt), events)
		}
	})
}

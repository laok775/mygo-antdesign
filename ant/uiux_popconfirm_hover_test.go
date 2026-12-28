package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

const (
	uiuxPopconfirmMessage = "删除后不可恢复"
	uiuxPopconfirmAnchor  = "删除记录"
	uiuxPopconfirmTitle   = "删除记录？"
	uiuxPopconfirmOK      = "确认删除"
	uiuxPopconfirmCancel  = "取消操作"
)

type uiuxPopconfirmHoverCounters struct {
	confirmed int
	inline    int
	triggered int
}

func uiuxPopconfirmHoverTT(t *testing.T, hover bool, opts ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmHoverCounters) {
	t.Helper()
	cnt := &uiuxPopconfirmHoverCounters{}
	base := []ant.PopconfirmOption{
		ant.PopconfirmOnConfirm(func() { cnt.confirmed++ }),
		ant.PopconfirmTitle(uiuxPopconfirmTitle),
		ant.PopconfirmOkText(uiuxPopconfirmOK),
		ant.PopconfirmCancelText(uiuxPopconfirmCancel),
	}
	if hover {
		base = append(base, ant.PopconfirmHover())
	}
	base = append(base, opts...)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { cnt.inline++ }))
			}, base...)
			ant.Button("其他位置")
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, cnt
}

func uiuxPopconfirmShown(tt *ui.Tester) bool {
	return tt.HasText(uiuxPopconfirmMessage)
}

func uiuxPopconfirmAnchorCenter(t *testing.T, tt *ui.Tester) ui.Point {
	t.Helper()
	anchor, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
	if !ok {
		t.Fatalf("未找到 Popconfirm 锚点 %q", uiuxPopconfirmAnchor)
	}
	return anchor.Bounds.Center()
}

// uiuxPopconfirmWaitOpen 从当前时刻起按帧观测首次显示，返回循环计数的帧量化时间
// （与 uiux_popover_hover_test.go 的测法一致：MoveTo 自身已推进一帧）。
func uiuxPopconfirmWaitOpen(t *testing.T, tt *ui.Tester) time.Duration {
	t.Helper()
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			appeared := time.Duration(i) * 16 * time.Millisecond
			t.Logf("popconfirm hover first appears after loop %v", appeared)
			return appeared
		}
	}
	return 0
}

func uiuxPopconfirmWaitGone(t *testing.T, tt *ui.Tester) time.Duration {
	t.Helper()
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			gone := time.Duration(i) * 16 * time.Millisecond
			t.Logf("popconfirm hover first disappears after loop %v", gone)
			return gone
		}
	}
	return 0
}

// TestUIUXPopconfirmDefaultHoverDoesNotTrigger：不传 PopconfirmHover 时保持默认
// antd click 语义：悬停 300ms 不打开、不建定时器；点击打开后移出不自动关闭，
// 点击外部立即关闭。旧 click/pointer release 路径与触发器自身 OnClick 均保留。
func TestUIUXPopconfirmDefaultHoverDoesNotTrigger(t *testing.T) {
	tt, cnt := uiuxPopconfirmHoverTT(t, false)
	defer tt.Close()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("初始不应显示 Popconfirm")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("初始定时器=%d, want 0", got)
	}
	tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
	if uiuxPopconfirmShown(tt) {
		t.Fatal("未传 PopconfirmHover 时 0ms 不应打开")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("默认路径悬停不应设定时器，got %d", got)
	}
	tt.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("未传 PopconfirmHover 时悬停 300ms 不应打开（antd Popconfirm 默认 click）")
	}
	if cnt.confirmed != 0 || cnt.inline != 0 {
		t.Fatalf("悬停不应触发回调：confirmed=%d inline=%d", cnt.confirmed, cnt.inline)
	}

	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("默认 click 应打开 Popconfirm")
	}
	if cnt.inline != 1 {
		t.Fatalf("默认路径应保留触发器自身 OnClick，inline=%d want 1", cnt.inline)
	}
	// 默认 click 打开后移出不关（只在 hover action 下才进入 leave 分支）。
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Advance(300 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("默认 click 打开的 Popconfirm 不应因指针离开自动关闭")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("默认 click 路径不应有定时器，got %d", got)
	}
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("点击外部应关闭默认 Popconfirm")
	}
}

// TestUIUXPopconfirmDefaultClickAndKeyboard：默认无 Option 时既有 click/取消/
// 确认/Esc/外部点击/Enter-Space 行为与回调次数完全不变。
func TestUIUXPopconfirmDefaultClickAndKeyboard(t *testing.T) {
	tt, cnt := uiuxPopconfirmHoverTT(t, false)
	defer tt.Close()

	// 点击打开 → 取消：只关，不触发 onConfirm。
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("点击触发器失败: %v", err)
	}
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("默认 click 应打开 Popconfirm")
	}
	if err := tt.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("点击取消失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("点击取消应关闭 Popconfirm")
	}
	if cnt.confirmed != 0 || cnt.inline != 1 {
		t.Fatalf("取消后 confirmed=%d inline=%d, want 0/1", cnt.confirmed, cnt.inline)
	}

	// 点击打开 → 确认：onConfirm 恰好一次并关闭。
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("点击确认失败: %v", err)
	}
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("点击确认应关闭 Popconfirm")
	}
	if cnt.confirmed != 1 {
		t.Fatalf("onConfirm 触发 %d 次, want 1", cnt.confirmed)
	}
	tt.Advance(250 * time.Millisecond)
	if uiuxPopconfirmShown(tt) || cnt.confirmed != 1 {
		t.Fatalf("确认关闭后不应幽灵重开或重复回调：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), cnt.confirmed)
	}

	// Esc 立即关闭。
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Esc 应立即关闭默认 Popconfirm")
	}

	// 外部点击关闭。
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("再次点击触发器失败: %v", err)
	}
	tt.Frame()
	tt.ClickAt(ui.Point{X: 8, Y: 8})
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("点击外部应立即关闭默认 Popconfirm")
	}

	// 键盘 Enter / Space 切换开合。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, key)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatalf("按 %v 后 Popconfirm 应打开", key)
		}
		tt.Key(0, key)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatalf("再次按 %v 后 Popconfirm 应关闭", key)
		}
	}
	if cnt.confirmed != 1 {
		t.Fatalf("默认键盘开合不应触发 onConfirm，got %d", cnt.confirmed)
	}
}

// TestUIUXPopconfirmHoverLifecycle：PopconfirmHover 对齐 antd trigger="hover"
// 的 100ms 进入/离开（popconfirm/index.js:48-50；rc-trigger index.js:388-423）：
// 0ms 不开、约 100ms 打开；锚点→面板保持；离开锚点+面板约 100ms 关闭；
// 进入延迟内离开不幽灵打开；leave 期内回到锚点或面板取消关闭；Esc 立即关。
func TestUIUXPopconfirmHoverLifecycle(t *testing.T) {
	tt, cnt := uiuxPopconfirmHoverTT(t, true)
	defer tt.Close()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("初始不应显示 Popconfirm")
	}
	anchor := uiuxPopconfirmAnchorCenter(t, tt)
	tt.MoveTo(anchor)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("PopconfirmHover 不应 0ms 立即打开（mouseEnterDelay=100ms）")
	}
	appeared := uiuxPopconfirmWaitOpen(t, tt)
	if appeared < 64*time.Millisecond || appeared > 160*time.Millisecond {
		t.Fatalf("Popconfirm 悬停首次出现=%v，want 约 100ms（64–160ms 帧量化）", appeared)
	}
	if cnt.inline != 0 || cnt.triggered != 0 || cnt.confirmed != 0 {
		t.Fatalf("悬停打开不应触发点击/确认回调：inline=%d triggered=%d confirmed=%d", cnt.inline, cnt.triggered, cnt.confirmed)
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("悬停打开后 enter 定时器已触发，不应残留，Timers=%d", got)
	}
	tt.Advance(300 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("悬停稳定后 Popconfirm 应保持显示")
	}

	// 锚点 → 面板：移入面板保持打开，不启动 close。
	body, ok := tt.Find(uiuxPopconfirmMessage)
	if !ok {
		t.Fatal("找不到 Popconfirm 正文位置")
	}
	tt.MoveTo(body.Center())
	tt.Advance(300 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("指针进入面板后 Popconfirm 应保持打开")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("在面板内保持时不应有定时器，Timers=%d", got)
	}

	// 面板 → 外部：立即保持，约 100ms 后关闭。
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("离开 Popconfirm 后应立即保持，等待 mouseLeaveDelay=100ms")
	}
	gone := uiuxPopconfirmWaitGone(t, tt)
	if gone < 64*time.Millisecond || gone > 176*time.Millisecond {
		t.Fatalf("Popconfirm 悬停离开首次消失=%v，want 约 100ms（64–176ms 帧量化）", gone)
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("悬停关闭后不应残留定时器，Timers=%d", got)
	}
	if cnt.confirmed != 0 {
		t.Fatalf("悬停离开不应触发 onConfirm，got %d", cnt.confirmed)
	}

	// 进入延迟期间离开：撤销待打开，不出现幽灵气泡。
	tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
	tt.Frame()
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("进入延迟内（<100ms）不应打开")
	}
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("进入 100ms 前离开不应打开幽灵气泡")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("离开后 pending enter 应取消，Timers=%d", got)
	}

	// 再次悬停打开；离开后在 leave 期内回到锚点：取消关闭。
	tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
	tt.Advance(150 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("再次悬停 150ms 应打开")
	}
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Frame()
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("leave 延迟内应仍显示")
	}
	if got := tt.Timers(); got != 1 {
		t.Fatalf("leave 延迟内应有 1 个 pending close timer，Timers=%d", got)
	}
	tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
	tt.Advance(250 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("leave 期内回到锚点应取消关闭")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("回到锚点后 close timer 应取消，Timers=%d", got)
	}

	// 离开后在 leave 期内移到面板：同样取消关闭。
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Frame()
	tt.Frame()
	body, ok = tt.Find(uiuxPopconfirmMessage)
	if !ok {
		t.Fatal("找不到 Popconfirm 正文位置")
	}
	tt.MoveTo(body.Center())
	tt.Advance(250 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("leave 期内回到面板应取消关闭")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("回到面板后 close timer 应取消，Timers=%d", got)
	}

	// 悬停打开后 Esc 仍立即关闭，且不幽灵重开。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Esc 应立即关闭悬停打开的 Popconfirm")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("Esc 关闭后不应残留定时器，Timers=%d", got)
	}
	tt.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("Esc 关闭后不应幽灵重开")
	}
}

// TestUIUXPopconfirmHoverActionsAndOwnership：hover 模式下确认/取消/Esc/外部
// 点击/Esc 立即关；确认只回调一次；本地保留的 click/键盘/OnTriggerClick 路径
// 仍能开合，且这些非 hover 打开不被 hover 离开误关。
func TestUIUXPopconfirmHoverActionsAndOwnership(t *testing.T) {
	t.Run("confirmOnce", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		if err := tt.Click(uiuxPopconfirmOK); err != nil {
			t.Fatalf("点击确认失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("确认后面板应关闭")
		}
		if cnt.confirmed != 1 {
			t.Fatalf("onConfirm 触发 %d 次, want 1", cnt.confirmed)
		}
		if cnt.inline != 0 {
			t.Fatalf("hover 打开后点击面板确认按钮不应触发触发器 OnClick，got %d", cnt.inline)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("确认关闭后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 1 {
			t.Fatalf("确认关闭后不应幽灵重开或重复回调：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), cnt.confirmed)
		}
	})

	t.Run("cancelOnce", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		if err := tt.Click(uiuxPopconfirmCancel); err != nil {
			t.Fatalf("点击取消失败: %v", err)
		}
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("取消后面板应关闭")
		}
		if cnt.confirmed != 0 {
			t.Fatalf("取消不应触发 onConfirm，got %d", cnt.confirmed)
		}
		if cnt.inline != 0 {
			t.Fatalf("hover 打开后点击取消按钮不应触发触发器 OnClick，got %d", cnt.inline)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("取消关闭后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 0 {
			t.Fatalf("取消关闭后不应幽灵重开或触发确认：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), cnt.confirmed)
		}
	})

	t.Run("escapeImmediate", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应立即关闭 hover Popconfirm")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("Esc 后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 0 {
			t.Fatalf("Esc 后不应幽灵重开或回调：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), cnt.confirmed)
		}
	})

	t.Run("outsideClickImmediate", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("移动外部后应有 pending close timer，Timers=%d", got)
		}
		tt.ClickAt(ui.Point{X: 8, Y: 8})
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("点击外部应立即关闭 hover Popconfirm（不再等 100ms）")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("外部点击立即关闭后应取消 pending close timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || cnt.confirmed != 0 {
			t.Fatalf("外部点击后不应幽灵重开或回调：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), cnt.confirmed)
		}
	})

	t.Run("hoverOpenThenClickTogglesClosed", func(t *testing.T) {
		// 本地保留 click toggle：hover 已打开时点击锚点会收起；再移出后重新
		// 悬停可再次打开（无幽灵 timer）。
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("悬停 150ms 应打开")
		}
		tt.ClickAt(anchor)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("hover 打开后点击锚点应按本地 toggle 收起")
		}
		if cnt.inline != 1 || cnt.triggered != 0 {
			t.Fatalf("点击锚点应触发自身 OnClick 一次：inline=%d triggered=%d", cnt.inline, cnt.triggered)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("点击收起后不应残留定时器，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("点击收起后停留在锚点上不应自动重开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(120 * time.Millisecond)
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("移出后重新悬停 150ms 应再次打开")
		}
	})

	t.Run("clickOpenNotAutoClosedByHover", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("点击触发器失败: %v", err)
		}
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下点击锚点仍应打开")
		}
		if cnt.inline != 1 {
			t.Fatalf("点击锚点应执行触发器 OnClick 一次，got %d", cnt.inline)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("点击打开应取消悬停 enter timer，Timers=%d", got)
		}
		// 从锚点移出并经过外部/锚点：均不得把点击打开的气泡自动关掉。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击打开的 Popconfirm 不应被 hover 离开误关")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("点击打开时移出不应启动 close timer，Timers=%d", got)
		}
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(200 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("点击打开的 Popconfirm 悬停经过后仍应显示")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 经过不应把点击打开的 Popconfirm 记为 hoverOwned")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭点击打开的 Popconfirm")
		}
	})

	t.Run("keyboardOpenNotAutoClosedByHover", func(t *testing.T) {
		tt, cnt := uiuxPopconfirmHoverTT(t, true)
		defer tt.Close()
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下键盘 Enter 仍应打开 Popconfirm")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("键盘打开不应有悬停定时器，Timers=%d", got)
		}
		// hover 经过（锚点→外部）不得误关键盘打开的气泡。
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(200 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("键盘打开的 Popconfirm 在指针悬停锚点时应保持显示")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("键盘打开的 Popconfirm 不应被 hover 离开误关")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("键盘打开后 hover 经过不应残留定时器，Timers=%d", got)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("再次 Enter 应关闭键盘打开的 Popconfirm")
		}
		// Space 同样保留可开合，且打开后不被 hover 误关。
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下键盘 Space 仍应打开 Popconfirm")
		}
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Advance(150 * time.Millisecond)
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("Space 打开的 Popconfirm 不应被 hover 离开误关")
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("再次 Space 应关闭 Popconfirm")
		}
		if cnt.confirmed != 0 {
			t.Fatalf("键盘开合不应触发 onConfirm，got %d", cnt.confirmed)
		}
	})

	t.Run("onTriggerClickPath", func(t *testing.T) {
		triggered := 0
		tt, cnt := uiuxPopconfirmHoverTT(t, true, ant.PopconfirmOnTriggerClick(func() { triggered++ }))
		defer tt.Close()
		anchor := uiuxPopconfirmAnchorCenter(t, tt)
		// 悬停打开不走 OnTriggerClick；离开自动关闭后点击路径仍可用。
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式下悬停 150ms 应打开")
		}
		if triggered != 0 {
			t.Fatalf("悬停打开不应调用 PopconfirmOnTriggerClick，got %d", triggered)
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(150 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Fatal("悬停离开应自动关闭")
		}
		// 点击锚点仍走统一 OnClick：打开且附带回调一次，不被 hover 误关。
		if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("点击触发器失败: %v", err)
		}
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("hover 模式下 OnTriggerClick 点击仍应打开")
		}
		if triggered != 1 {
			t.Fatalf("PopconfirmOnTriggerClick 触发 %d 次, want 1", triggered)
		}
		if cnt.inline != 0 {
			t.Fatalf("OnTriggerClick 模式应替换触发器自带 OnClick，inline=%d", cnt.inline)
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("OnTriggerClick 打开后不应残留 enter timer，Timers=%d", got)
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 打开的不应被 hover 离开误关")
		}
		// 键盘 Enter 走同一 OnClick 路径切换关闭。
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("聚焦触发器失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式下 Enter 应切换关闭")
		}
		if triggered != 2 {
			t.Fatalf("Enter 后 PopconfirmOnTriggerClick 触发 %d 次, want 2", triggered)
		}
		// 再次 Enter 打开（键盘/聚焦路径），悬停经过后不被误关。
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 模式下 Enter 应打开")
		}
		tt.MoveTo(anchor)
		tt.Advance(150 * time.Millisecond)
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("OnTriggerClick 键盘打开的不应被 hover 离开误关")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Esc 应关闭 OnTriggerClick 打开的 Popconfirm")
		}
		if triggered != 3 {
			t.Fatalf("Esc 不应回调 PopconfirmOnTriggerClick，got %d, want 3（此前 click+Enter+Enter）", triggered)
		}
	})
}

// TestUIUXPopconfirmHoverTimersAndCleanup：定时器不叠不泄；打开取消 pending
// enter，关闭后无残留 timer；组件卸载（ui.Show false）时 pending enter/close
// 均被 OnCleanup 取消，重新挂载后为干净的关闭初态且悬停仍可打开。
func TestUIUXPopconfirmHoverTimersAndCleanup(t *testing.T) {
	tt, _ := uiuxPopconfirmHoverTT(t, true)
	if got := tt.Timers(); got != 0 {
		t.Fatalf("初始定时器=%d, want 0", got)
	}
	anchor := uiuxPopconfirmAnchorCenter(t, tt)
	tt.MoveTo(anchor)
	if got := tt.Timers(); got != 1 {
		t.Fatalf("悬停进入后应有 1 个 pending enter timer，Timers=%d", got)
	}
	if d, ok := tt.NextTimer(); !ok || d <= 0 || d > 100*time.Millisecond {
		t.Fatalf("enter timer 应在 (0,100ms] 到期，got d=%v ok=%v", d, ok)
	}
	// 仍在锚点内移动不应重复叠加 enter timer。
	tt.Frame()
	tt.Frame()
	if got := tt.Timers(); got != 1 {
		t.Fatalf("停留锚点内不应叠 enter timer，Timers=%d", got)
	}
	tt.Advance(150 * time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("悬停 150ms 应打开")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("打开后不应残留 timer，Timers=%d", got)
	}
	if _, ok := tt.NextTimer(); ok {
		t.Fatal("打开后 NextTimer 不应有定时器")
	}

	// 离开：1 个 pending close，到点自动关闭后清零。
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	if got := tt.Timers(); got != 1 {
		t.Fatalf("悬停离开后应有 1 个 pending close timer，Timers=%d", got)
	}
	if d, ok := tt.NextTimer(); !ok || d <= 0 || d > 100*time.Millisecond {
		t.Fatalf("close timer 应在 (0,100ms] 到期，got d=%v ok=%v", d, ok)
	}
	tt.Advance(150 * time.Millisecond)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("离开 150ms 后应关闭")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("自动关闭后不应残留 timer，Timers=%d", got)
	}

	// 反复进入延迟内离开：每次取消，不叠不泄。
	for i := 0; i < 3; i++ {
		tt.MoveTo(uiuxPopconfirmAnchorCenter(t, tt))
		tt.Frame()
		if got := tt.Timers(); got != 1 {
			t.Fatalf("第 %d 次进入应有 1 个 enter timer，Timers=%d", i, got)
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		if got := tt.Timers(); got != 0 {
			t.Fatalf("第 %d 次进入延迟内离开后 enter timer 应取消，Timers=%d", i, got)
		}
	}
	tt.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(tt) {
		t.Fatal("反复取消的进入不应幽灵打开")
	}

	// 进入延迟内点击锚点打开：打开事件取消 pending enter timer，不叠 timer。
	anchor = uiuxPopconfirmAnchorCenter(t, tt)
	tt.MoveTo(anchor)
	if got := tt.Timers(); got != 1 {
		t.Fatalf("点击前应有 1 个 pending enter timer，Timers=%d", got)
	}
	tt.ClickAt(anchor)
	tt.Frame()
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("进入延迟内点击锚点应打开 Popconfirm")
	}
	if got := tt.Timers(); got != 0 {
		t.Fatalf("打开应取消 pending enter timer，Timers=%d", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) || tt.Timers() != 0 {
		t.Fatalf("Esc 后应关闭且无 timer：shown=%v Timers=%d", uiuxPopconfirmShown(tt), tt.Timers())
	}
	tt.Close()

	t.Run("unmountCancelsPendingTimers", func(t *testing.T) {
		show := ui.NewSignal(true)
		confirmed := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24)).Children(func() {
				ui.Show(show, func() {
					ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
						return ant.Button(uiuxPopconfirmAnchor)
					}, ant.PopconfirmHover(), ant.PopconfirmOnConfirm(func() { confirmed++ }))
				})
			})
		}, 480, 300)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		anchor, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
		if !ok {
			t.Fatal("未找到 Popconfirm 锚点")
		}
		// 进入延迟尚未到期时卸载：OnCleanup 取消 enter timer。
		tt.MoveTo(anchor.Bounds.Center())
		if got := tt.Timers(); got != 1 {
			t.Fatalf("卸载前应有 1 个 pending enter timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("组件卸载应取消 pending enter timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) || confirmed != 0 {
			t.Fatalf("卸载后不应幽灵打开或回调：shown=%v confirmed=%d", uiuxPopconfirmShown(tt), confirmed)
		}

		// 重新挂载：初始关闭，悬停仍打开。
		show.Set(true)
		tt.Frame()
		tt.Frame()
		anchor, ok = tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
		if !ok {
			t.Fatal("重新挂载后未找到 Popconfirm 锚点")
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("重新挂载应为关闭初态")
		}
		tt.MoveTo(anchor.Bounds.Center())
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("重新挂载后悬停 150ms 应能打开")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("重新挂载后打开不应残留 timer，Timers=%d", got)
		}

		// 离开后 close timer 待触发时卸载：OnCleanup 取消 close timer。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		if got := tt.Timers(); got != 1 {
			t.Fatalf("卸载前应有 1 个 pending close timer，Timers=%d", got)
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("组件卸载应取消 pending close timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if confirmed != 0 {
			t.Fatalf("卸载不应触发 onConfirm，got %d", confirmed)
		}

		// 再次挂载并悬停打开后卸载（open 仍 true）：无 timer，重新挂载为关闭态。
		show.Set(true)
		tt.Frame()
		tt.Frame()
		anchor, ok = tt.AccessByRole(ui.RoleButton, uiuxPopconfirmAnchor)
		if !ok {
			t.Fatal("再次挂载后未找到 Popconfirm 锚点")
		}
		tt.MoveTo(anchor.Bounds.Center())
		tt.Advance(150 * time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("再次挂载后悬停应能打开")
		}
		show.Set(false)
		tt.Frame()
		tt.Frame()
		if got := tt.Timers(); got != 0 {
			t.Fatalf("打开态卸载不应残留 timer，Timers=%d", got)
		}
		// 指针移到外部后再挂载，避免静止指针落回锚点立刻开启新的悬停进入计时。
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		show.Set(true)
		tt.Frame()
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("打开态卸载后重新挂载应为关闭初态")
		}
		if got := tt.Timers(); got != 0 {
			t.Fatalf("重新挂载后不应残留 timer，Timers=%d", got)
		}
	})
}

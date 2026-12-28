package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uiuxPopoverHoverTT(t *testing.T, hover bool) (*ui.Tester, *ui.Signal[bool]) {
	t.Helper()
	open := ui.NewSignal(false)
	opts := []ant.PopoverOption{ant.PopoverTitle("气泡标题")}
	if hover {
		opts = append(opts, ant.PopoverHover())
	}
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popover(func() {
				ant.Button("气泡锚点")
			}, open, func() {
				ant.Paragraph("气泡正文")
			}, opts...)
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, open
}

// TestUIUXPopoverHoverLifecycle：PopoverHover() 对齐 antd 6.7.2 Popover 默认
// 悬停生命周期（popover/index.js:46-52,82-88；tooltip/index.js:76-77）：
// 进入 100ms 后打开、离开 100ms 后关闭；锚点↔面板间移入取消关闭；进入延迟
// 中离开撤销打开；Esc/外部点击仍按 PopoverBase 关闭。默认无 Option 的 Popover
// 保持纯受控（悬停 300ms 不打开）。
func TestUIUXPopoverHoverLifecycle(t *testing.T) {
	tt, open := uiuxPopoverHoverTT(t, true)
	defer tt.Close()
	anchor, ok := tt.AccessByRole(ui.RoleButton, "气泡锚点")
	if !ok {
		t.Fatal("未找到 Popover 锚点")
	}
	if tt.HasText("气泡正文") {
		t.Fatal("悬停前不应显示 Popover")
	}
	tt.MoveTo(anchor.Bounds.Center())
	if tt.HasText("气泡正文") {
		t.Fatal("PopoverHover 不应 0ms 立即打开（antd mouseEnterDelay=100ms）")
	}
	appeared := time.Duration(0)
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if tt.HasText("气泡正文") {
			appeared = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	t.Logf("popover hover first appears after loop %v", appeared)
	if appeared < 64*time.Millisecond || appeared > 160*time.Millisecond {
		t.Fatalf("Popover 悬停首次出现=%v，want 约 100ms（64–160ms 帧量化）", appeared)
	}
	if !open.Peek() {
		t.Fatal("悬停打开后 open 信号应为 true")
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("气泡正文") || !tt.HasText("气泡标题") {
		t.Fatal("悬停稳定后标题/正文应保持显示")
	}

	// 锚点 → 面板：指针移入面板保持打开，不启动/不完成关闭。
	body, ok := tt.Find("气泡正文")
	if !ok {
		t.Fatal("找不到气泡正文位置")
	}
	tt.MoveTo(body.Center())
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("气泡正文") || !open.Peek() {
		t.Fatal("指针进入面板后 Popover 应保持打开")
	}

	// 面板 → 外部：立即保持，至少约 100ms 后关闭。
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	if !tt.HasText("气泡正文") {
		t.Fatal("离开 Popover 后应立即保持，等待 antd mouseLeaveDelay=100ms")
	}
	gone := time.Duration(0)
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if !tt.HasText("气泡正文") {
			gone = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	t.Logf("popover hover first disappears after loop %v", gone)
	if gone < 64*time.Millisecond || gone > 176*time.Millisecond {
		t.Fatalf("Popover 悬停离开首次消失=%v，want 约 100ms（64–176ms 帧量化）", gone)
	}
	if open.Peek() {
		t.Fatal("悬停关闭后 open 信号应为 false")
	}

	// 进入延迟期间离开：撤销待打开，不出现幽灵气泡。
	tt.MoveTo(anchor.Bounds.Center())
	tt.Frame()
	tt.Frame()
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("气泡正文") || open.Peek() {
		t.Fatal("进入 100ms 前离开不应打开幽灵气泡")
	}

	// 再次悬停打开后 Esc 仍立即关闭。
	tt.MoveTo(anchor.Bounds.Center())
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("气泡正文") {
		t.Fatal("再次悬停 200ms 应打开")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("气泡正文") || open.Peek() {
		t.Fatal("Esc 应立即关闭悬停打开的 Popover")
	}
}

// TestUIUXPopoverHoverPreservesControlledOpen：悬停打开后外部 Set(false)、
// 以及外部 Set(true) 后移出指针都不应被悬停逻辑反向改写；默认无 Option
// 的 Popover 对悬停完全无响应（保持兼容）。
func TestUIUXPopoverHoverPreservesControlledOpen(t *testing.T) {
	t.Run("externalOpenNotAutoClosed", func(t *testing.T) {
		tt, open := uiuxPopoverHoverTT(t, true)
		defer tt.Close()
		open.Set(true)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("气泡正文") {
			t.Fatal("外部 open.Set(true) 后应显示")
		}
		anchor, _ := tt.AccessByRole(ui.RoleButton, "气泡锚点")
		tt.MoveTo(anchor.Bounds.Center())
		tt.Advance(150 * time.Millisecond)
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("气泡正文") || !open.Peek() {
			t.Fatal("外部打开的 Popover 不应因指针离开被悬停逻辑自动关闭")
		}
		open.Set(false)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if tt.HasText("气泡正文") {
			t.Fatal("外部 Set(false) 应关闭")
		}
	})
	t.Run("hoverOpenedExternalClose", func(t *testing.T) {
		tt, open := uiuxPopoverHoverTT(t, true)
		defer tt.Close()
		anchor, _ := tt.AccessByRole(ui.RoleButton, "气泡锚点")
		tt.MoveTo(anchor.Bounds.Center())
		tt.Advance(200 * time.Millisecond)
		if !tt.HasText("气泡正文") {
			t.Fatal("悬停应打开气泡")
		}
		open.Set(false)
		tt.Frame()
		tt.Advance(200 * time.Millisecond)
		if tt.HasText("气泡正文") || open.Peek() {
			t.Fatal("悬停打开后外部 Set(false) 应能关闭且不被 hover 重开")
		}
	})
	t.Run("defaultControlledUnaffected", func(t *testing.T) {
		tt, open := uiuxPopoverHoverTT(t, false)
		defer tt.Close()
		anchor, _ := tt.AccessByRole(ui.RoleButton, "气泡锚点")
		tt.MoveTo(anchor.Bounds.Center())
		tt.Advance(400 * time.Millisecond)
		if tt.HasText("气泡正文") || open.Peek() {
			t.Fatal("默认 Popover（未传 PopoverHover）应保持纯受控，不因悬停打开")
		}
		open.Set(true)
		tt.Frame()
		tt.Advance(300 * time.Millisecond)
		if !tt.HasText("气泡正文") {
			t.Fatal("默认 Popover 外部 open.Set(true) 应正常显示")
		}
	})
}

package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uiuxR257DropdownTT(opts ...ant.DropdownOption) *ui.Tester {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(380)).Children(func() {
			ant.Dropdown("更多操作", []ant.MenuItem{{Label: "编辑"}, {Label: "删除"}}, opts...)
		})
	}, 440, 360)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

func uiuxR257DropdownButton(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	btn, ok := tt.AccessByRole(ui.RoleButton, "更多操作")
	if !ok {
		t.Fatal("未找到 Dropdown 触发器")
	}
	return btn
}

// TestUIUXDropdownHoverDelays 对齐 antd 6.7.2 dropdown.js:40-41：
// mouseEnterDelay=0.15s（进入锚点等待 150ms 才开）、mouseLeaveDelay=0.1s
// （离开锚点与面板后保持 100ms 再关）。旧实现是 0ms 立即开 + 150ms 才关，
// 两个默认值都与规范相反；本测逐帧锁定首次出现/消失窗口，旧实现必失败。
func TestUIUXDropdownHoverDelays(t *testing.T) {
	tt := uiuxR257DropdownTT()
	defer tt.Close()
	btn := uiuxR257DropdownButton(t, tt)

	tt.MoveTo(btn.Bounds.Center())
	if tt.HasText("编辑") {
		t.Fatal("悬停进入后不应 0ms 立即打开 Dropdown（antd mouseEnterDelay=150ms）")
	}
	var appeared time.Duration
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if tt.HasText("编辑") {
			appeared = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	t.Logf("dropdown first appears at +%v after MoveTo", appeared)
	if appeared < 144*time.Millisecond || appeared > 224*time.Millisecond {
		t.Fatalf("Dropdown 首次出现=%v，want 约 150ms 延迟（144–224ms，含16ms帧量化）；0ms 会立即出现", appeared)
	}
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("编辑") || !tt.HasText("删除") {
		t.Fatal("悬停稳定后菜单应保持打开")
	}

	tt.MoveTo(ui.Point{X: 8, Y: 8})
	if !tt.HasText("编辑") {
		t.Fatal("离开锚点后应立即保持显示，等待 antd mouseLeaveDelay=100ms")
	}
	var gone time.Duration
	for i := 1; i <= 20; i++ {
		tt.Frame()
		if !tt.HasText("编辑") {
			gone = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	t.Logf("dropdown first disappears at +%v after MoveTo(outside)", gone)
	if gone < 64*time.Millisecond || gone > 176*time.Millisecond {
		t.Fatalf("Dropdown 首次消失=%v，want 约 100ms 延迟（64–176ms，含16ms帧量化）；旧150ms 默认会偏晚", gone)
	}
}

// TestUIUXDropdownHoverNoGhostOpen：进入延迟期间指针离开则撤销待打开，不能
// 在之后闪出幽灵菜单。
func TestUIUXDropdownHoverNoGhostOpen(t *testing.T) {
	tt := uiuxR257DropdownTT()
	defer tt.Close()
	btn := uiuxR257DropdownButton(t, tt)
	tt.MoveTo(btn.Bounds.Center())
	tt.Frame()
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	for i := 0; i < 24; i++ {
		tt.Frame()
		if tt.HasText("编辑") {
			t.Fatal("悬停未满 150ms 即离开，不应出现幽灵 Dropdown 菜单")
		}
	}
}

// TestUIUXDropdownHoverPanelBridge：打开后 100ms 离开保持窗口内把指针移入
// 面板应取消关闭并保持打开；从面板移出再按 100ms 关闭。对应 rc-trigger
// hoverToHide 的离开延迟与 onPopupMouseEnter 取消关闭。
func TestUIUXDropdownHoverPanelBridge(t *testing.T) {
	tt := uiuxR257DropdownTT()
	defer tt.Close()
	btn := uiuxR257DropdownButton(t, tt)
	tt.MoveTo(btn.Bounds.Center())
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("编辑") {
		t.Fatal("悬停后菜单应打开")
	}
	edit, ok := tt.AccessByRole(ui.RoleMenuItem, "编辑")
	if !ok {
		t.Fatal("未找到菜单项「编辑」")
	}
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Frame()
	tt.Frame() // 在 100ms 离开延迟窗口内
	tt.MoveTo(edit.Bounds.Center())
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("编辑") {
		t.Fatal("离开窗口内进入面板应取消关闭，保持菜单打开")
	}
	tt.MoveTo(ui.Point{X: 8, Y: 8})
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("编辑") {
		t.Fatal("从面板离开超过 100ms 后应关闭 Dropdown")
	}
}

// TestUIUXDropdownHoverCustomDelay：DropdownDelay 仍只配置离开延迟（默认已
// 改为 100ms）；显式 300ms 时过早消失会失败，显式 0 时应很快关闭；点击触发
// 模式不受悬停 150ms 进入延迟影响。
func TestUIUXDropdownHoverCustomDelay(t *testing.T) {
	t.Run("explicitDelay", func(t *testing.T) {
		tt := uiuxR257DropdownTT(ant.DropdownDelay(300 * time.Millisecond))
		defer tt.Close()
		btn := uiuxR257DropdownButton(t, tt)
		tt.MoveTo(btn.Bounds.Center())
		tt.Advance(700 * time.Millisecond)
		if !tt.HasText("编辑") {
			t.Fatal("悬停后自定义延迟菜单应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(200 * time.Millisecond)
		if !tt.HasText("编辑") {
			t.Fatal("DropdownDelay(300ms) 在离开 200ms 时不应已关闭")
		}
		tt.Advance(250 * time.Millisecond)
		if tt.HasText("编辑") {
			t.Fatal("DropdownDelay(300ms) 离开足够久后应关闭")
		}
	})
	t.Run("zeroDelay", func(t *testing.T) {
		tt := uiuxR257DropdownTT(ant.DropdownDelay(0))
		defer tt.Close()
		btn := uiuxR257DropdownButton(t, tt)
		tt.MoveTo(btn.Bounds.Center())
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText("编辑") {
			t.Fatal("悬停后菜单应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})
		tt.Advance(64 * time.Millisecond)
		if tt.HasText("编辑") {
			t.Fatal("DropdownDelay(0) 离开后应关闭")
		}
	})
	t.Run("clickNoEnterDelay", func(t *testing.T) {
		tt := uiuxR257DropdownTT(ant.DropdownTrigger(ant.TriggerClick))
		defer tt.Close()
		btn := uiuxR257DropdownButton(t, tt)
		tt.ClickAt(btn.Bounds.Center())
		tt.Frame()
		if !tt.HasText("编辑") {
			t.Fatal("点击触发模式应立即打开，不受悬停 150ms 进入延迟影响")
		}
	})
}

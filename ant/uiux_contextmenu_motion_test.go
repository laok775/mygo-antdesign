package ant_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxContextMenuTT 构造右键菜单示例；返回 Tester 与右键目标文字。
func uiuxContextMenuTT(t *testing.T) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.ContextMenu(func() {
				ant.Paragraph("右键这一行")
			}, []ant.ContextMenuItem{
				{Label: "重命名"},
				{Label: "删除", Danger: true},
			})
		})
	}, 480, 320)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt
}

// TestUIUXContextMenuMotion：antd Dropdown(trigger="contextMenu") 复用
// dropdown 菜单的 slide-up 200ms（enter EaseOutQuint/exit EaseInQuint，
// scaleY .8→1）与条目 hover 200ms CSS ease 颜色过渡。旧实现面板无 Animate
// （右键首帧已静止）、条目 hover 底色也硬切；本测锁定：
//   - RightClick 后 Animating=true 且菜单项高/位置仍处于纵向展开中，随后
//     约 1-4 帧内稳定到 32px；旧实现立即 stable 必失败；
//   - 菜单项 hover 后 Animating=true，底色从白(#fff)经中间值到 #f5f5f5，
//     ≥192ms 仍过渡、208ms 后停止；旧实现立即到终态且 Animating=false。
func TestUIUXContextMenuMotion(t *testing.T) {
	tt := uiuxContextMenuTT(t)
	defer tt.Close()

	if err := tt.RightClick("右键这一行"); err != nil {
		t.Fatalf("右键打开 ContextMenu 失败: %v", err)
	}
	item, ok := tt.AccessByRole(ui.RoleMenuItem, "重命名")
	if !ok {
		t.Fatal("右键菜单未出现「重命名」项")
	}
	firstH := item.Bounds.H
	if !tt.Animating() {
		t.Fatal("右键菜单打开后未开始 slide 入场动画（旧实现首帧即静止）")
	}
	if firstH >= 31.9 {
		t.Fatalf("右键菜单刚打开时菜单项高=%.4f，未处于 scaleY<1 的展开中（终态 32）", firstH)
	}
	// 方向：item 顶部略向下收拢/高度略小，随后稳定到 32。
	var prevH = firstH
	stableAt := time.Duration(-1)
	for i := 1; i <= 12; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		cur, _ := tt.AccessByRole(ui.RoleMenuItem, "重命名")
		if cur.Bounds.H+0.01 < prevH {
			t.Fatalf("ContextMenu 展开过程高度回缩: %.4f→%.4f", prevH, cur.Bounds.H)
		}
		prevH = cur.Bounds.H
		if !tt.Animating() {
			stableAt = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	t.Logf("context menu enter: firstH=%.4f stable after %v", firstH, stableAt)
	if stableAt < 32*time.Millisecond || stableAt > 128*time.Millisecond {
		t.Fatalf("ContextMenu 入场在 +%v 稳定，want 至少有一帧中间态且在 32–128ms 内结束（RightClick 已含首帧）", stableAt)
	}
	final, _ := tt.AccessByRole(ui.RoleMenuItem, "重命名")
	if diff := final.Bounds.H - 32; diff > 0.05 || diff < -0.05 {
		t.Fatalf("ContextMenu 稳定后菜单项高=%.4f，want 32", final.Bounds.H)
	}
	if tt.Animating() {
		t.Fatal("ContextMenu 入场 12 帧后仍在动画")
	}

	// 条目 hover 200ms 颜色过渡：白底 → #f5f5f5（FillTertiary），中间 96ms
	// 按 CSS ease 约为 246/247，完成后为 245。先把指针停到空白处并等任何
	// 残留 hover 动画结束，确保从干净的白色基底开始计时。
	tt.MoveTo(ui.Point{X: 5, Y: 5})
	tt.Advance(300 * time.Millisecond)
	img0 := uiuxCopy(tt.Image())
	pt := ui.Point{X: final.Bounds.X + 8, Y: final.Bounds.Center().Y}
	base := img0.RGBAAt(int(pt.X), int(pt.Y))
	tt.MoveTo(final.Bounds.Center())
	if !tt.Animating() {
		t.Fatal("ContextMenu 条目 hover 未开始颜色过渡（旧实现硬切）")
	}
	first := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	tt.Advance(96 * time.Millisecond)
	mid := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	if !tt.Animating() {
		t.Error("ContextMenu 条目 hover 96ms 时应仍在 200ms 过渡中")
	}
	stopAt := time.Duration(-1)
	for i := 1; i <= 12; i++ {
		tt.Advance(16 * time.Millisecond)
		if !tt.Animating() {
			stopAt = time.Duration(i) * 16 * time.Millisecond
			break
		}
	}
	if stopAt < 16*time.Millisecond || stopAt > 80*time.Millisecond {
		t.Fatalf("ContextMenu 条目 hover 过渡在 96ms 采样点后再 +%v 结束，want 继续跨过 96ms 并在 200ms 配置时长内停止", stopAt)
	}
	fin := tt.Image().RGBAAt(int(pt.X), int(pt.Y))
	t.Logf("context menu item bg: base=%v first=%v 96ms=%v final=%v stopAt=%v", base, first, mid, fin, stopAt)
	if base.R != 255 || fin.R != 245 || fin.G != 245 || fin.B != 245 {
		t.Fatalf("ContextMenu 条目 hover 终态底色=%v，want #f5f5f5(245,245,245)", fin)
	}
	if first.R == fin.R {
		t.Error("ContextMenu 条目 hover 按下首帧已到终态（应有过渡起步）")
	}
	if mid.R <= fin.R || mid.R >= base.R {
		t.Errorf("ContextMenu 条目 hover 96ms 中间色 R=%d，应在终态 %d 与基底 %d 之间", mid.R, fin.R, base.R)
	}
	if uiuxDiff(tt.Image(), img0) == 0 {
		t.Error("ContextMenu hover 后画面与打开时完全相同")
	}
}

// TestUIUXContextMenuMotionExit：关闭菜单时应有退场中间帧；先等打开稳定，
// Esc 关闭（ContextMenuBase 支持 Esc），首帧仍保留 ghost 且画面改变，最终卸载。
// 若首帧即消失，则证明 Exit 未接入。
func TestUIUXContextMenuMotionExit(t *testing.T) {
	tt := uiuxContextMenuTT(t)
	defer tt.Close()
	if err := tt.RightClick("右键这一行"); err != nil {
		t.Fatalf("右键打开 ContextMenu 失败: %v", err)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("重命名") || tt.Animating() {
		t.Fatal("ContextMenu 打开后应稳定显示且不请求动画")
	}
	openImg := uiuxCopy(tt.Image())
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("重命名") {
		t.Fatal("Esc 应按既有行为关闭菜单 live 节点")
	}
	if !tt.Animating() {
		t.Fatal("ContextMenu 关闭时未启动退场动画（旧实现直接卸载）")
	}
	ghost := uiuxCopy(tt.Image())
	if uiuxDiff(ghost, openImg) == 0 {
		t.Error("Esc 后首帧画面未变化（未开始淡出/收拢）")
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	if uiuxDiff(mid, ghost) == 0 || uiuxDiff(mid, openImg) == 0 {
		t.Error("ContextMenu 退场 80ms 应有中间帧（既不同于首帧也不同于打开态）")
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if tt.Animating() {
		t.Error("ContextMenu 退场 380ms 后仍在动画")
	}
	final := tt.Image()
	// 阴影/边缘必须消失（与打开前空白画面一致）。比较前先关掉可能的焦点环：
	// Esc 不产生键盘焦点环，右键目标也不是可聚焦控件；直接比较打开前快照。
	before := uiuxContextMenuTT(t)
	defer before.Close()
	if uiuxDiff(final, before.Image()) != 0 {
		t.Error("ContextMenu 退场结束后的画面未恢复到打开前")
	}
}

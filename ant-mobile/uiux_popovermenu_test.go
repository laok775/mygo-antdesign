package antmobile

import (
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func uiuxPopoverMenuRGB(tt *ui.Tester, x, y int) [3]int {
	p := tt.Image().RGBAAt(x, y)
	return [3]int{int(p.R), int(p.G), int(p.B)}
}

func uiuxPopoverMenuNear(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.05
}

// TestUIUXMobilePopoverMenu：antd-mobile 5.43.0 popover-menu.js 的 Action 列表
// （text/icon/disabled/key/onClick、全局 onAction 先触发再隐藏、项自身 onClick
// 随后）及 popover-menu.css / popover-menu.patch.css：
//   - 菜单气泡 padding0、list min-width120、列表 overflow hidden；
//   - item padding-left20；icon 20px/padding-right8；文字 padding 14/20/14/0、
//     每项 top 1px 分隔线；disabled 子项整体 opacity .4 且不响应；
//   - 可用项 :active 背景 = border-color（light #eee=238；dark patch #333=51），
//     无过渡，hover 不变；菜单暗底 patch rgba(0,0,0,.9) 在黑底覆盖后为(3,3,3)；
//   - maxCount 时列表高 n×48；超出才 overflow-y:scroll + padding-right2。
//
// 本地旧实现没有 PopoverMenu 公共入口；本轮新增并复用 Popover 的方向/箭头/
// 点击外部/Esc 关闭。逐项位置与像素探针见 .audit/r174-popovermenu-probe2.log
// 和 PNG 目检（探针已删）。
func TestUIUXMobilePopoverMenu(t *testing.T) {
	t.Run("light-interaction-and-press", func(t *testing.T) {
		var events []string
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
				btn := Button("更多", ButtonOnClick(func() { open.Set(!open.Peek()) }))
				PopoverMenu(btn, open, []PopoverMenuItem{
					{Text: "编辑", Icon: IconEditSOutline, Key: "edit", OnClick: func() { events = append(events, "click:edit") }},
					{Text: "删除", Key: "delete", Disabled: true, OnClick: func() { events = append(events, "click:delete") }},
					{Text: "分享", Key: "share", OnClick: func() { events = append(events, "click:share") }},
				},
					PopoverMenuOnAction(func(item PopoverMenuItem) { events = append(events, "action:"+item.Key) }),
					PopoverOnClose(func() { events = append(events, "close") }),
				)
			})
		}, 390, 320)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		anchor, ok := tt.AccessByRole(ui.RoleButton, "更多")
		if !ok {
			t.Fatal("找不到菜单锚点")
		}
		edit, ok := tt.AccessByRole(ui.RoleButton, "编辑")
		if !ok {
			t.Fatal("找不到编辑菜单项")
		}
		del, ok := tt.AccessByRole(ui.RoleButton, "删除")
		if !ok {
			t.Fatal("找不到删除菜单项")
		}
		share, ok := tt.AccessByRole(ui.RoleButton, "分享")
		if !ok {
			t.Fatal("找不到分享菜单项")
		}
		// bottom 沿锚点居中：anchor x24..84 center54，面板宽120理想x=-6，
		// 被MyGo默认EdgeMargin4夹到x4（antd floating-ui shift padding4同向）。
		if edit.Bounds.W != 120 || del.Bounds.W != 120 || share.Bounds.W != 120 ||
			edit.Bounds.X != 4 || del.Bounds.X != 4 || share.Bounds.X != 4 {
			t.Fatalf("默认bottom应居中被窗口夹到x4、min-width120：anchor=%+v edit=%+v del=%+v share=%+v", anchor.Bounds, edit.Bounds, del.Bounds, share.Bounds)
		}
		if !uiuxPopoverMenuNear(edit.Bounds.Y, anchor.Bounds.Y+anchor.Bounds.H+12) {
			t.Fatalf("菜单应位于锚点下12：anchor=%+v edit=%+v", anchor.Bounds, edit.Bounds)
		}
		if !uiuxPopoverMenuNear(del.Bounds.Y, edit.Bounds.Y+edit.Bounds.H) ||
			!uiuxPopoverMenuNear(share.Bounds.Y, del.Bounds.Y+del.Bounds.H) {
			t.Fatalf("菜单项应无额外间距、整行相接：edit=%+v del=%+v share=%+v", edit.Bounds, del.Bounds, share.Bounds)
		}
		if edit.Disabled || !del.Disabled || share.Disabled {
			t.Fatalf("只有删除项应 Disabled：edit=%v del=%v share=%v", edit.Disabled, del.Disabled, share.Disabled)
		}

		// 编辑行前20..40px是图标区（文字从icon box+8之后开始）；必须真有图标墨迹。
		iconInk := 0
		for y := int(edit.Bounds.Y) + 8; y < int(edit.Bounds.Y+edit.Bounds.H)-8; y++ {
			for x := int(edit.Bounds.X) + 20; x < int(edit.Bounds.X)+40; x++ {
				p := uiuxPopoverMenuRGB(tt, x, y)
				if p[0] < 120 && p[1] < 120 && p[2] < 120 {
					iconInk++
				}
			}
		}
		if iconInk < 8 {
			t.Fatalf("编辑项左侧图标区深墨像素=%d，want>=8", iconInk)
		}

		// 分享项顶部分隔线：文字盒从x+20到右缘，x+8左padding应仍白。
		seamY := int(share.Bounds.Y + 0.5)
		normal := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+110, int(share.Bounds.Y+share.Bounds.H/2))
		if normal != [3]int{255, 255, 255} {
			t.Fatalf("浅色菜单项空白背景=%v，want [255 255 255]", normal)
		}
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+100, seamY); got != [3]int{238, 238, 238} {
			t.Fatalf("分享项顶部文字区分隔线=%v，want [238 238 238]（#eee）", got)
		}
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+8, seamY); got != [3]int{255, 255, 255} {
			t.Fatalf("分享项左侧padding不应画分隔线：%v，want白", got)
		}

		// :active::after：按下非末项编辑时，整个行底向下1px补border色的线，
		// 把下一项顶线左侧原本白色的20px padding也连起来；不占布局/松开即撤回。
		editBottomY := int(del.Bounds.Y + 0.5)
		if got := uiuxPopoverMenuRGB(tt, int(edit.Bounds.X)+4, editBottomY); got != [3]int{255, 255, 255} {
			t.Fatalf("未按下时下一项顶线左侧padding应白：%v", got)
		}
		tt.PressButton(edit.Bounds.Center(), 0, 1)
		tt.Frame()
		for _, off := range []int{0, 4, 19, 20, 60, 100, 119} {
			if got := uiuxPopoverMenuRGB(tt, int(edit.Bounds.X)+off, editBottomY); got != [3]int{238, 238, 238} {
				t.Fatalf("按下编辑后整行底补线x=+%d=%v，want [238 238 238]", off, got)
			}
		}
		tt.CancelPress()
		tt.Frame()
		for _, off := range []int{4, 19} {
			if got := uiuxPopoverMenuRGB(tt, int(edit.Bounds.X)+off, editBottomY); got != [3]int{255, 255, 255} {
				t.Fatalf("取消按下后编辑底补线x=+%d应消失，got %v", off, got)
			}
		}
		if !open.Get() || len(events) != 0 {
			t.Fatalf("按下并取消编辑不应关闭/触发回调：open=%v events=%v", open.Get(), events)
		}

		// 禁用项：禁用态可访问，点击不应触发任何事件或关闭。
		tt.ClickAt(del.Bounds.Center())
		tt.Frame()
		if !open.Get() || len(events) != 0 {
			t.Fatalf("点击禁用项不应关闭或触发回调：open=%v events=%v", open.Get(), events)
		}

		// hover不变（CSS没有hover背景）；按压整行背景应为#eee，无过渡。
		tt.MoveTo(share.Bounds.Center())
		tt.Frame()
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+110, int(share.Bounds.Y+share.Bounds.H/2)); got != [3]int{255, 255, 255} {
			t.Fatalf("菜单项hover背景应保持白，got %v", got)
		}
		tt.PressButton(share.Bounds.Center(), 0, 1)
		tt.Frame()
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+110, int(share.Bounds.Y+share.Bounds.H/2)); got != [3]int{238, 238, 238} {
			t.Fatalf("分享项按压背景=%v，want [238 238 238]（border色#eee）", got)
		}
		// 最后一项的 ::after 虽向下超1px，但列表Overflow Clip将其裁掉：
		// 末项底外一像素不应出现整宽#eee线（只有正常阴影/圆角抗锯齿）。
		belowLast := int(share.Bounds.Y+share.Bounds.H+0.5) + 1
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+8, belowLast); got == [3]int{238, 238, 238} {
			t.Fatalf("末项底补线应被列表Clip裁掉，y=%d却出现纯#eee", belowLast)
		}
		tt.ReleaseButton(share.Bounds.Center(), 0)
		tt.Frame()
		tt.Frame()
		if open.Get() {
			t.Fatal("选择可用项后菜单应关闭")
		}
		want := []string{"action:share", "close", "click:share"}
		if !reflect.DeepEqual(events, want) {
			t.Fatalf("菜单回调顺序=%v，want %v（OnAction→关闭OnClose→项OnClick）", events, want)
		}
		if tt.HasText("编辑") || tt.HasText("删除") || tt.HasText("分享") {
			t.Fatalf("菜单关闭后菜单项仍留在界面：%v", tt.Texts())
		}
	})

	t.Run("dark-menu-colors", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			Apply(Dark())
			ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
				btn := Button("更多")
				PopoverMenu(btn, open, []PopoverMenuItem{
					{Text: "编辑", Icon: IconEditSOutline},
					{Text: "分享"},
				}, PopoverDark(true))
			})
		}, 390, 240)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		share, ok := tt.AccessByRole(ui.RoleButton, "分享")
		if !ok {
			t.Fatal("找不到深色分享菜单项")
		}
		normal := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+110, int(share.Bounds.Y+share.Bounds.H/2))
		if normal != [3]int{3, 3, 3} {
			t.Fatalf("深色菜单项背景=%v，want [3 3 3]（patch rgba(0,0,0,.9)叠暗底）", normal)
		}
		seamY := int(share.Bounds.Y + 0.5)
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+100, seamY); got != [3]int{51, 51, 51} {
			t.Fatalf("深色菜单分隔线=%v，want [51 51 51]（patch #333）", got)
		}
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+8, seamY); got != [3]int{3, 3, 3} {
			t.Fatalf("深色左侧padding不应画分隔线：%v，want[3 3 3]", got)
		}
		tt.PressButton(share.Bounds.Center(), 0, 1)
		tt.Frame()
		if got := uiuxPopoverMenuRGB(tt, int(share.Bounds.X)+110, int(share.Bounds.Y+share.Bounds.H/2)); got != [3]int{51, 51, 51} {
			t.Fatalf("深色按压背景=%v，want [51 51 51]（patch #333）", got)
		}
		tt.ReleaseButton(share.Bounds.Center(), 0)
		tt.Frame()
	})

	t.Run("max-count-scroll", func(t *testing.T) {
		open := ui.NewSignal(true)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(24), s.Gap(12)).Children(func() {
				btn := Button("更多")
				PopoverMenu(btn, open, []PopoverMenuItem{
					{Text: "第一项"},
					{Text: "第二项"},
					{Text: "第三项"},
				}, PopoverMenuMaxCount(2))
			})
		}, 390, 300)
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		first, ok := tt.AccessByRole(ui.RoleButton, "第一项")
		if !ok {
			t.Fatal("找不到第一项")
		}
		second, _ := tt.AccessByRole(ui.RoleButton, "第二项")
		third, _ := tt.AccessByRole(ui.RoleButton, "第三项")
		if first.Bounds.W != 118 || second.Bounds.W != 118 {
			t.Fatalf("maxCount 滚动条预留2px后可见行宽应118：first=%+v second=%+v", first.Bounds, second.Bounds)
		}
		bottom := first.Bounds.Y + 96
		if !uiuxPopoverMenuNear(second.Bounds.Y+second.Bounds.H, bottom) {
			t.Fatalf("maxCount2列表高应96：first=%+v second=%+v bottom=%.3f", first.Bounds, second.Bounds, bottom)
		}
		if third.Bounds.W != 0 || third.Bounds.H != 0 {
			t.Fatalf("maxCount2第三项初始应被滚动裁剪为0可见 bounds=%+v", third.Bounds)
		}
		// antd popover-menu.css:4px圆角#ddd拇指，只悬停时由MyGo绘制。
		x0 := int(first.Bounds.X+first.Bounds.W) - 2 // 118宽行x4..122，滚动条覆盖x120..123
		pureDDD := func(x int) int {
			n := 0
			for y := int(first.Bounds.Y); y < int(second.Bounds.Y+second.Bounds.H); y++ {
				p := tt.Image().RGBAAt(x, y)
				if p.R == 221 && p.G == 221 && p.B == 221 {
					n++
				}
			}
			return n
		}
		for x := x0 - 2; x <= x0+5; x++ {
			if n := pureDDD(x); n != 0 {
				t.Fatalf("空闲时不应显示滚动条：x=%d #ddd像素=%d", x, n)
			}
		}
		tt.MoveTo(ui.Point{X: first.Bounds.X + 40, Y: first.Bounds.Y + 20})
		tt.Frame()
		tt.Frame()
		counts := []int{pureDDD(x0), pureDDD(x0 + 1), pureDDD(x0 + 2), pureDDD(x0 + 3)}
		for i, n := range counts {
			if n < 45 {
				t.Fatalf("hover菜单后4px滚动条第%d列#ddd像素=%d，want>=45（整条拇指）", i, n)
			}
		}
		for x := x0 - 2; x <= x0+5; x++ {
			if x < x0 || x > x0+3 {
				if n := pureDDD(x); n != 0 {
					t.Fatalf("滚动条应恰4px宽：x=%d越界#ddd像素=%d", x, n)
				}
			}
		}
		// 4px圆角两端令外侧两列纯色长度短于内侧（探针为59,61,61,59）。
		if counts[0] >= counts[1] || counts[3] >= counts[2] || counts[0] != counts[3] || counts[1] != counts[2] {
			t.Fatalf("4px圆角拇指两端应使外列纯#ddd短于内列且对称：%v", counts)
		}
		firstNow, _ := tt.AccessByRole(ui.RoleButton, "第一项")
		if firstNow.Bounds.W != 118 || firstNow.Bounds.H != first.Bounds.H {
			t.Fatalf("滚动条不应改变菜单布局：before=%+v after=%+v", first.Bounds, firstNow.Bounds)
		}
		tt.Scroll(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + 48}, 0, 120)
		tt.Frame()
		tt.Frame()
		third, ok = tt.AccessByRole(ui.RoleButton, "第三项")
		if !ok || third.Bounds.W <= 0 || third.Bounds.H <= 0 || third.Bounds.Y+third.Bounds.H > bottom+1 {
			t.Fatalf("maxCount列表纵向滚动后第三项应进入可见区：ok=%v bounds=%+v bottom=%.3f", ok, third.Bounds, bottom)
		}
	})
}

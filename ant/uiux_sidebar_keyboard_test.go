package ant_test

import (
	"bytes"
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 本轮为桌面 Sidebar 补上菜单式 roving tabindex（每个 Sidebar 实例只保留一个
// Tab 停靠点），并沿用 MyGo FocusGroup(ui.Vertical) 的方向键/Home/End：
//   - 初始 active 优先 selected 的可见条目，否则首个可见可聚焦项（含可折叠
//     分区标题；普通分组标题不可聚焦），都不可见时整组无 Tab 目标；
//   - 聚焦/点击/悬停把 active 移到该条目；TabStop 只影响 Tab，不改变
//     RoleMenuItem / Label / Selected / Expanded 或静态视觉；
//   - 方向键/Home/End 只移焦点不改 selected、不触发 OnClick；首尾按 rc-menu
//     惯例循环；带修饰键的方向键一律不劫持；
//   - 可折叠标题 ←/→ 只开合分区（不改 selected、不移焦点、不触发 OnClick）；
//     rc-menu 1.6.2 的 inline 模式原本只处理 ↑/↓ 与 Home/End，←/→ 为本地按
//     WAI-ARIA 菜单惯例做的加法式补充；
//   - 程序 Set selected 只更新下一次 Tab 入口，不调用 Focus。

// skView 在侧栏前后各放一个按钮，便于验证 Tab 进入/离开侧栏只停一次。
func skView(sel *ui.Signal[string], fn func(), opts ...ant.SidebarOption) func() {
	return func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ant.Sidebar(sel, fn, opts...)
				ui.Button("后")
			})
		})
	}
}

func skFrames(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
	}
}

func skTabEntry(tt *ui.Tester, want string) bool {
	if err := tt.Focus("前"); err != nil {
		return false
	}
	tt.Key(0, ui.KeyTab)
	return tt.Focused(want)
}

func skItemCenter(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleMenuItem, name)
	if !ok {
		t.Fatalf("未找到 RoleMenuItem %q（access=%v）", name, sbcAccessLabels(tt))
	}
	return info.Bounds.Center()
}

func skWaitGone(tt *ui.Tester, name string, frames int) bool {
	for i := 0; i < frames; i++ {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, name); !ok {
			return true
		}
		tt.Frame()
	}
	_, ok := tt.AccessByRole(ui.RoleMenuItem, name)
	return !ok
}

func skWaitNamed(tt *ui.Tester, name string, frames int) bool {
	for i := 0; i < frames; i++ {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, name); ok {
			return true
		}
		tt.Frame()
	}
	_, ok := tt.AccessByRole(ui.RoleMenuItem, name)
	return ok
}

func skWaitTooltip(tt *ui.Tester, name string, frames int) bool {
	for i := 0; i < frames; i++ {
		if _, ok := tt.AccessByRole(ui.RoleTooltip, name); ok {
			return true
		}
		tt.Frame()
	}
	_, ok := tt.AccessByRole(ui.RoleTooltip, name)
	return ok
}

func skAnyFocused(tt *ui.Tester) bool {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return true
		}
	}
	return false
}

func skCrop(img *image.RGBA, r ui.Rect) []byte {
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	if x0 < 0 {
		x0 = 0
	}
	if y0 < 0 {
		y0 = 0
	}
	if x1 > img.Bounds().Dx() {
		x1 = img.Bounds().Dx()
	}
	if y1 > img.Bounds().Dy() {
		y1 = img.Bounds().Dy()
	}
	var out []byte
	for y := y0; y < y1; y++ {
		out = append(out, img.Pix[y*img.Stride+x0*4:y*img.Stride+x1*4]...)
	}
	return out
}

// TestUIUXSidebarKeyboardInitialTabStop：初始 active=selected 对应可见项；
// 整组只占一个 Tab 停靠点；Tab 离开后再 Tab/Shift+Tab 只回到 roving 项；
// 非 active 条目不因 TabStop(false) 失去 RoleMenuItem / Label / Focusable。
func TestUIUXSidebarKeyboardInitialTabStop(t *testing.T) {
	sel := ui.NewSignal("sent")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱")
		ant.SidebarItem("sent", "已发送")
		ant.SidebarItem("draft", "草稿箱")
	}), 420, 300)
	defer tt.Close()
	skFrames(tt, 2)

	infos := map[string]ui.AccessInfo{}
	for _, name := range []string{"收件箱", "已发送", "草稿箱"} {
		info, ok := tt.AccessByRole(ui.RoleMenuItem, name)
		if !ok {
			t.Fatalf("非 active 条目 %q 应从无障碍树可读", name)
		}
		infos[name] = info
		if info.Role != ui.RoleMenuItem || info.Name != name || !info.Focusable {
			t.Errorf("%q 应保留 RoleMenuItem/Label/Focusable：%+v", name, info)
		}
	}
	if infos["收件箱"].Selected || !infos["已发送"].Selected || infos["草稿箱"].Selected {
		t.Errorf("初始 Selected 语义应仅「已发送」：%v/%v/%v",
			infos["收件箱"].Selected, infos["已发送"].Selected, infos["草稿箱"].Selected)
	}
	if root, ok := tt.AccessByRole(ui.RoleMenu, ""); !ok {
		t.Error("根 RoleMenu 应保留")
	} else if !root.Vertical {
		t.Error("根 RoleMenu 应声明纵向方向（aria-orientation=vertical）")
	}

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatalf("首个 Tab 应到侧栏前按钮，当前 focus 不在「前」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Fatal("Tab 进入侧栏应一次落在初始 active（selected 的「已发送」），跳过「收件箱」")
	}
	if sel.Peek() != "sent" {
		t.Errorf("Tab 进入不应改 selected=%q", sel.Peek())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("侧栏整组只应占一个 Tab 停靠点，下一次 Tab 应离开到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Fatal("Shift+Tab 从「后」应回到侧栏 active「已发送」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("Shift+Tab 应离开侧栏到「前」")
	}

	// 方向键改 active 后，Tab 离开与 Shift+Tab 返回都回到新 roving 项。
	if err := tt.Focus("已发送"); err != nil {
		t.Fatalf("聚焦「已发送」失败：%v", err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("草稿箱") {
		t.Fatal("Down 后焦点应在「草稿箱」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("从侧栏内 Tab 应离开到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("草稿箱") {
		t.Fatal("Shift+Tab 应回到最后聚焦的「草稿箱」")
	}
}

// TestUIUXSidebarKeyboardArrowCycleAndHomeEnd：↑/↓ 可见条目间移动并循环，
// Home/End 到首尾；方向键不改 selected、不触发点击。
func TestUIUXSidebarKeyboardArrowCycleAndHomeEnd(t *testing.T) {
	sel := ui.NewSignal("inbox")
	writes := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Watch(sel.Get, func(v, prev string) {
			if v != prev {
				writes++
			}
		})
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ant.Sidebar(sel, func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarItem("sent", "已发送")
					ant.SidebarItem("draft", "草稿箱")
				})
				ui.Button("后")
			})
		})
	}, 420, 300)
	defer tt.Close()
	skFrames(tt, 2)
	baseWrites := writes

	if err := tt.Focus("已发送"); err != nil {
		t.Fatalf("聚焦「已发送」失败：%v", err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("草稿箱") {
		t.Error("Down 应从「已发送」移到「草稿箱」")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("收件箱") {
		t.Error("Down 在末项应循环到首项「收件箱」")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("草稿箱") {
		t.Error("Up 在首项应循环到末项「草稿箱」")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("收件箱") {
		t.Error("Home 应到首项「收件箱」")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("草稿箱") {
		t.Error("End 应到末项「草稿箱」")
	}
	// 普通条目上的左右键无效：不移动焦点、不改 selected、不触发点击。
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("草稿箱") {
		t.Error("普通条目 Left 不应移动焦点")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("草稿箱") {
		t.Error("普通条目 Right 不应移动焦点")
	}
	if sel.Peek() != "inbox" || writes != baseWrites {
		t.Errorf("方向键/Home/End 不应改 selected：value=%q writes=%d (base %d)", sel.Peek(), writes, baseWrites)
	}
}

// TestUIUXSidebarKeyboardSectionVisibilityAndSelected：可折叠标题参与顺序，
// 收起子项不参与；选中项不可见时初始 active 取首个可见可聚焦项（含标题），
// selected 再次可见（用户未另行聚焦）时下一次 Tab 入口回到选中项且不抢焦点。
func TestUIUXSidebarKeyboardSectionVisibilityAndSelected(t *testing.T) {
	open := ui.NewSignal(true)
	sel := ui.NewSignal("sec-b")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("top", "首页")
		ant.SidebarSection("设置", func() {
			ant.SidebarItem("sec-a", "常规")
			ant.SidebarItem("sec-b", "安全")
		}, ant.SidebarSectionOpen(open))
		ant.SidebarItem("tail", "帮助")
	}), 420, 380)
	defer tt.Close()
	skFrames(tt, 2)

	// 初始 selected=安全 可见，Tab 进入一次落在它。
	if !skTabEntry(tt, "安全") {
		t.Fatal("初始 active 应为 selected 对应的可见条目「安全」")
	}

	// 展开时顺序：首页 → 设置（标题）→ 常规 → 安全 → 帮助；循环。
	if err := tt.Focus("首页"); err != nil {
		t.Fatalf("聚焦「首页」失败：%v", err)
	}
	wantDown := []string{"设置", "常规", "安全", "帮助", "首页"}
	for _, want := range wantDown {
		tt.Key(0, ui.KeyDown)
		if !tt.Focused(want) {
			t.Fatalf("展开态 Down 应到 %q，当前焦点不在；access=%v", want, sbcAccessLabels(tt))
		}
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("帮助") {
		t.Error("End 应到最后一个可见可聚焦项「帮助」")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("首页") {
		t.Error("Home 应到第一个可见可聚焦项「首页」")
	}

	// 让 active 停在收起后即不可见的「安全」，再把焦点移到侧栏外折叠分区。
	if err := tt.Focus("安全"); err != nil {
		t.Fatalf("聚焦「安全」失败：%v", err)
	}
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	open.Set(false)
	if !skWaitGone(tt, "安全", 30) {
		t.Fatal("收起分区后子项「安全」应退出无障碍/可导航项")
	}
	if !skTabEntry(tt, "首页") {
		t.Fatal("active 被隐藏后 selected 不可见，Tab 入口应回退到首个可见可聚焦项「首页」")
	}
	// 收起态顺序跳过子项：首页 → 设置 → 帮助 → 首页。
	if err := tt.Focus("首页"); err != nil {
		t.Fatalf("聚焦「首页」失败：%v", err)
	}
	for _, want := range []string{"设置", "帮助", "首页"} {
		tt.Key(0, ui.KeyDown)
		if !tt.Focused(want) {
			t.Fatalf("收起态 Down 应到 %q（跳过子项），当前焦点不在；access=%v", want, sbcAccessLabels(tt))
		}
	}

	// 焦点移出侧栏；把选中项设为同处收起区的「常规」再设回「安全」：两次都
	// 不可见，active 仍是回退首项「首页」，并保留待定偏好。随后程序展开：
	// selected「安全」重新可见，Tab 入口回到它但不抢焦点。
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	sel.Set("sec-a")
	sel.Set("sec-b")
	open.Set(true)
	if !skWaitNamed(tt, "安全", 5) {
		t.Fatal("展开分区后子项「安全」应重新可读")
	}
	skFrames(tt, 2)
	if !tt.Focused("前") {
		t.Fatal("程序展开只改可见性/停靠点，不应抢走「前」的焦点")
	}
	if !skTabEntry(tt, "安全") {
		t.Fatal("selected 重新可见且用户未另行聚焦时，下一次 Tab 入口应为「安全」")
	}
}

// TestUIUXSidebarKeyboardCollapsibleLeftRight：可折叠标题 ←/→ 只开合分区，
// 不移焦点、不改 selected、不调用 OnClick（不会额外触发）；再次按同方向无效。
func TestUIUXSidebarKeyboardCollapsibleLeftRight(t *testing.T) {
	open := ui.NewSignal(false)
	sel := ui.NewSignal("inbox")
	openWrites, selWrites := 0, 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Watch(open.Get, func(v, prev bool) {
			if v != prev {
				openWrites++
			}
		})
		ui.Watch(sel.Get, func(v, prev string) {
			if v != prev {
				selWrites++
			}
		})
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ant.Sidebar(sel, func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarSection("设置", func() {
						ant.SidebarItem("general", "常规")
						ant.SidebarItem("security", "安全")
					}, ant.SidebarSectionOpen(open))
					ant.SidebarItem("tail", "帮助")
				})
				ui.Button("后")
			})
		})
	}, 420, 380)
	defer tt.Close()
	skFrames(tt, 2)
	baseOpenWrites, baseSelWrites := openWrites, selWrites

	if err := tt.Focus("设置"); err != nil {
		t.Fatalf("聚焦分区标题「设置」失败：%v", err)
	}
	tt.Key(0, ui.KeyRight)
	if !open.Peek() || openWrites-baseOpenWrites != 1 {
		t.Fatalf("Right 在收起标题上应只展开一次：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}
	if !tt.Focused("设置") {
		t.Error("Right 展开分区不应移动焦点（仍留在标题）")
	}
	if sel.Peek() != "inbox" || selWrites-baseSelWrites != 0 {
		t.Errorf("Right 展开不应改 selected：value=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}
	tt.Key(0, ui.KeyRight)
	if !open.Peek() || openWrites-baseOpenWrites != 1 {
		t.Errorf("已展开标题再按 Right 应无效：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}

	if !skWaitNamed(tt, "常规", 10) {
		t.Fatal("Right 展开后子项「常规」应可读")
	}
	tt.Key(0, ui.KeyLeft)
	if open.Peek() || openWrites-baseOpenWrites != 2 {
		t.Fatalf("Left 在展开标题上应只收起一次：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}
	if !tt.Focused("设置") {
		t.Error("Left 收起分区不应移动焦点（仍留在标题）")
	}
	if sel.Peek() != "inbox" || selWrites-baseSelWrites != 0 {
		t.Errorf("Left 收起不应改 selected：value=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}
	tt.Key(0, ui.KeyLeft)
	if open.Peek() || openWrites-baseOpenWrites != 2 {
		t.Errorf("已收起标题再按 Left 应无效：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}

	// 普通条目的左右键无效，也不触发点击。
	if err := tt.Focus("收件箱"); err != nil {
		t.Fatalf("聚焦「收件箱」失败：%v", err)
	}
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("收件箱") {
		t.Error("普通条目 Right/Left 不应移动焦点")
	}
	if sel.Peek() != "inbox" || selWrites-baseSelWrites != 0 || open.Peek() || openWrites-baseOpenWrites != 2 {
		t.Errorf("普通条目 Right/Left 不应改 selected/open：sel=%q selWrites=%d open=%v openWrites=%d",
			sel.Peek(), selWrites-baseSelWrites, open.Peek(), openWrites-baseOpenWrites)
	}
}

// TestUIUXSidebarKeyboardModifiersNotHijacked：带 Ctrl/Alt/Shift/Super 的
// 方向键、Enter/Space 不移动焦点、不改选中/开合，交还窗口快捷键。
func TestUIUXSidebarKeyboardModifiersNotHijacked(t *testing.T) {
	open := ui.NewSignal(false)
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱")
		ant.SidebarItem("sent", "已发送")
		ant.SidebarSection("设置", func() {
			ant.SidebarItem("general", "常规")
		}, ant.SidebarSectionOpen(open))
	}), 420, 320)
	defer tt.Close()
	skFrames(tt, 2)

	if err := tt.Focus("收件箱"); err != nil {
		t.Fatalf("聚焦「收件箱」失败：%v", err)
	}
	for _, mod := range []ui.Modifiers{ui.Ctrl, ui.Alt, ui.Shift, ui.Super} {
		tt.Key(mod, ui.KeyDown)
		if !tt.Focused("收件箱") {
			t.Errorf("修饰键 %v + Down 不应移动焦点", mod)
		}
		tt.Key(mod, ui.KeyEnd)
		if !tt.Focused("收件箱") {
			t.Errorf("修饰键 %v + End 不应移动焦点", mod)
		}
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeySpace)
	if sel.Peek() != "inbox" || !tt.Focused("收件箱") {
		t.Errorf("修饰键 Enter/Space 不应激活条目：sel=%q focus=%v", sel.Peek(), tt.Focused("收件箱"))
	}

	if err := tt.Focus("设置"); err != nil {
		t.Fatalf("聚焦「设置」失败：%v", err)
	}
	tt.Key(ui.Ctrl, ui.KeyRight)
	tt.Key(ui.Alt, ui.KeyLeft)
	tt.Key(ui.Shift, ui.KeyDown)
	if open.Peek() {
		t.Error("带修饰键的 Left/Right 不应展开可折叠分区")
	}
	if !tt.Focused("设置") {
		t.Error("带修饰键的 Up/Down 不应移动焦点")
	}
	if sel.Peek() != "inbox" {
		t.Errorf("修饰键操作不应改 selected：%q", sel.Peek())
	}
}

// TestUIUXSidebarKeyboardEnterSpaceActivateOnce：Enter/Space 仍走 ButtonBase/
// 点击路径，每次按键只让 Sidebar 写一次 selected；标题的 Enter/Space 只切换
// 一次展开状态，不重复触发。
func TestUIUXSidebarKeyboardEnterSpaceActivateOnce(t *testing.T) {
	sel := ui.NewSignal("inbox")
	open := ui.NewSignal(false)
	selWrites, openWrites := 0, 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Watch(sel.Get, func(v, prev string) {
			if v != prev {
				selWrites++
			}
		})
		ui.Watch(open.Get, func(v, prev bool) {
			if v != prev {
				openWrites++
			}
		})
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ant.Sidebar(sel, func() {
					ant.SidebarItem("inbox", "收件箱")
					ant.SidebarItem("sent", "已发送")
					ant.SidebarItem("draft", "草稿箱")
					ant.SidebarSection("设置", func() {
						ant.SidebarItem("general", "常规")
					}, ant.SidebarSectionOpen(open))
				})
				ui.Button("后")
			})
		})
	}, 420, 380)
	defer tt.Close()
	skFrames(tt, 2)
	baseSelWrites, baseOpenWrites := selWrites, openWrites

	if err := tt.Focus("已发送"); err != nil {
		t.Fatalf("聚焦「已发送」失败：%v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "sent" || selWrites-baseSelWrites != 1 {
		t.Errorf("Enter 应只选中一次「已发送」：sel=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}
	if !tt.Focused("已发送") {
		t.Error("Enter 激活后焦点应留在条目上")
	}
	if err := tt.Focus("草稿箱"); err != nil {
		t.Fatalf("聚焦「草稿箱」失败：%v", err)
	}
	tt.Key(0, ui.KeySpace)
	if sel.Peek() != "draft" || selWrites-baseSelWrites != 2 {
		t.Errorf("Space 应只选中一次「草稿箱」：sel=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}
	tt.Key(0, ui.KeySpace)
	if sel.Peek() != "draft" || selWrites-baseSelWrites != 2 {
		t.Errorf("再次 Space 已选中项不应重复写 selected：sel=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}

	if err := tt.Focus("设置"); err != nil {
		t.Fatalf("聚焦「设置」失败：%v", err)
	}
	tt.Key(0, ui.KeyEnter)
	if !open.Peek() || openWrites-baseOpenWrites != 1 {
		t.Errorf("标题 Enter 应只展开一次：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}
	if !tt.Focused("设置") {
		t.Error("标题 Enter 展开后焦点应留在标题")
	}
	tt.Key(0, ui.KeySpace)
	if open.Peek() || openWrites-baseOpenWrites != 2 {
		t.Errorf("标题 Space 应只收起一次：open=%v writes=%d", open.Peek(), openWrites-baseOpenWrites)
	}
	if sel.Peek() != "draft" || selWrites-baseSelWrites != 2 {
		t.Errorf("标题 Enter/Space 不应改 selected：sel=%q writes=%d", sel.Peek(), selWrites-baseSelWrites)
	}
}

// TestUIUXSidebarKeyboardClickAndHoverActive：鼠标点击既聚焦/选中又更新 active；
// 鼠标悬停只更新 active/停靠点，不改 selected、不抢焦点。
func TestUIUXSidebarKeyboardClickAndHoverActive(t *testing.T) {
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱")
		ant.SidebarItem("sent", "已发送")
		ant.SidebarItem("draft", "草稿箱")
	}), 420, 300)
	defer tt.Close()
	skFrames(tt, 2)

	if err := tt.Click("已发送"); err != nil {
		t.Fatalf("点击「已发送」失败：%v", err)
	}
	skFrames(tt, 2)
	if sel.Peek() != "sent" {
		t.Fatalf("点击后 selected=%q，want sent", sel.Peek())
	}
	if !tt.Focused("已发送") {
		t.Error("点击条目后它应取得键盘焦点")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("点击「已发送」后 Tab 应离开侧栏到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Error("Shift+Tab 应回到点击后成为 active 的「已发送」")
	}

	// 悬停「草稿箱」：不抢焦点、不改 selected，但下一次 Tab 入口更新为它。
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	tt.MoveTo(skItemCenter(t, tt, "草稿箱"))
	skFrames(tt, 2)
	if sel.Peek() != "sent" {
		t.Errorf("悬停不应改 selected：%q", sel.Peek())
	}
	if !tt.Focused("前") {
		t.Error("悬停不应抢走「前」的焦点")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("草稿箱") {
		t.Fatal("悬停「草稿箱」后下一次 Tab 入口应更新为「草稿箱」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("从悬停 active 的侧栏 Tab 应离开到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("草稿箱") {
		t.Error("Shift+Tab 应回到悬停后成为 active 的「草稿箱」")
	}
}

// TestUIUXSidebarKeyboardProgrammaticSelectedNoFocusSteal：程序 Set selected
// 不调用 Focus；未聚焦或焦点在侧栏内，下一次 Tab 入口都更新到选中项（无则
// 首个可见项）；焦内现有元素保持不动。
func TestUIUXSidebarKeyboardProgrammaticSelectedNoFocusSteal(t *testing.T) {
	sel := ui.NewSignal("inbox")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱")
		ant.SidebarItem("sent", "已发送")
		ant.SidebarItem("draft", "草稿箱")
	}), 420, 300)
	defer tt.Close()
	skFrames(tt, 2)

	sel.Set("draft")
	skFrames(tt, 2)
	if skAnyFocused(tt) {
		t.Error("程序 Set selected 不应强制把焦点移到菜单或任何元素")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("首个 Tab 应先到「前」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("草稿箱") {
		t.Fatal("程序 Set selected=draft 后 Tab 入口应落在「草稿箱」")
	}

	// 焦点在侧栏内另一个条目时程序改 selected：不抢焦点，但 Tab 入口更新。
	sel.Set("sent")
	skFrames(tt, 2)
	if !tt.Focused("草稿箱") {
		t.Fatal("焦点在「草稿箱」时程序 Set selected 不应抢走焦点")
	}
	if err := tt.Focus("收件箱"); err != nil {
		t.Fatalf("聚焦「收件箱」失败：%v", err)
	}
	sel.Set("draft")
	skFrames(tt, 2)
	if !tt.Focused("收件箱") {
		t.Fatal("焦点在「收件箱」时程序 Set selected=draft 不应抢走焦点")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("从侧栏内 Tab 应离开到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("草稿箱") {
		t.Fatal("程序 Set selected 后，Shift+Tab 应进入新的选中项「草稿箱」")
	}

	// selected 不存在：退回首个可见可聚焦项，仍不抢焦点。
	sel.Set("missing")
	if !tt.Focused("草稿箱") {
		t.Fatal("selected 设为不存在项不应移动当前焦点")
	}
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("收件箱") {
		t.Fatal("selected 不存在时 Tab 入口应回退到首个可见可聚焦项「收件箱」")
	}
}

// TestUIUXSidebarKeyboardMultipleSidebarsIndependent：同一窗口两个 Sidebar
// 各自维护 active/唯一 TabStop；方向键/程序选择只影响所在侧栏。
func TestUIUXSidebarKeyboardMultipleSidebarsIndependent(t *testing.T) {
	selA := ui.NewSignal("a2")
	selB := ui.NewSignal("b2")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ant.Sidebar(selA, func() {
					ant.SidebarItem("a1", "A1")
					ant.SidebarItem("a2", "A2")
				})
				ant.Sidebar(selB, func() {
					ant.SidebarItem("b1", "B1")
					ant.SidebarItem("b2", "B2")
				})
				ui.Button("后")
			})
		})
	}, 640, 300)
	defer tt.Close()
	skFrames(tt, 2)

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("首个 Tab 应到「前」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("A2") {
		t.Fatal("第一个 Sidebar 的 Tab 入口应为各自 selected A2")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("B2") {
		t.Fatal("第二个 Sidebar 的 Tab 入口应为各自 selected B2")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("两个 Sidebar 各只占一个 Tab 停靠点，下一次 Tab 应到「后」")
	}

	// A 内移动不改 B 的停靠点。
	if err := tt.Focus("A1"); err != nil {
		t.Fatalf("聚焦 A1 失败：%v", err)
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("A2") {
		t.Error("A 内 Down 应从 A1 循环到 A2")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("B2") {
		t.Error("从 A 离开 Tab 应进入 B 自己的 active B2")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("B1") {
		t.Error("B 内 Up 应从 B2 循环到 B1")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("A2") {
		t.Error("Shift+Tab 从 B 回到 A 的 active A2")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("前") {
		t.Error("Shift+Tab 应从 A 离开到「前」")
	}
	if selA.Peek() != "a2" || selB.Peek() != "b2" {
		t.Errorf("跨侧栏方向键/Tab 不应改任一 selected：A=%q B=%q", selA.Peek(), selB.Peek())
	}
}

// TestUIUXSidebarKeyboardSubAndDelayedRebuild：ant.Sub 内条目与 ui.Show 延迟
// 重建的条目登记回同一 Sidebar，展开后参与正确的 DOM 顺序导航；重复显隐
// 重建不残留无效条目。
func TestUIUXSidebarKeyboardSubAndDelayedRebuild(t *testing.T) {
	show := ui.NewSignal(false)
	sel := ui.NewSignal("sub-b")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("top", "顶层")
		ant.Sub(ant.Light()).Children(func() {
			ant.SidebarItem("sub-a", "子主题一")
			ui.Show(show.Get, func() {
				ant.SidebarItem("sub-b", "子主题二")
			})
		})
		ant.SidebarItem("tail", "末尾")
	}), 420, 340)
	defer tt.Close()
	skFrames(tt, 2)

	// selected=子主题二 尚不可见 → 初始 active 为首个可见项「顶层」。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("首个 Tab 应到「前」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("顶层") {
		t.Fatal("selected 暂不可见时 Tab 入口应为首个可见项「顶层」")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("子主题一") {
		t.Error("Down 应进入 ant.Sub 内的「子主题一」")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("末尾") {
		t.Error("未显示的延迟条目不应参与导航，Down 应直接到「末尾」")
	}

	show.Set(true)
	if !skWaitNamed(tt, "子主题二", 5) {
		t.Fatal("延迟重建的「子主题二」应出现")
	}
	skFrames(tt, 2)
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("子主题二") {
		t.Error("延迟条目出现后，Up 从「末尾」应到 DOM 顺序中的「子主题二」")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("子主题一") {
		t.Error("Up 应从「子主题二」到「子主题一」")
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("末尾") {
		t.Error("Down 应从「子主题二」到「末尾」")
	}

	// 收起再重建：旧节点被移除，新节点不会留下重复菜单项；顺序仍正确。
	show.Set(false)
	skFrames(tt, 2)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "子主题二"); ok {
		t.Fatal("收起延迟条目后「子主题二」应不可读")
	}
	if err := tt.Focus("顶层"); err != nil {
		t.Fatalf("聚焦「顶层」失败：%v", err)
	}
	show.Set(true)
	if !skWaitNamed(tt, "子主题二", 8) {
		t.Fatal("再次显示后「子主题二」应重新出现")
	}
	skFrames(tt, 2)
	if err := tt.Focus("顶层"); err != nil {
		t.Fatalf("重建后聚焦「顶层」失败：%v", err)
	}
	for _, want := range []string{"子主题一", "子主题二", "末尾"} {
		tt.Key(0, ui.KeyDown)
		if !tt.Focused(want) {
			t.Fatalf("重建后 Down 应到 %q，当前焦点不在；access=%v", want, sbcAccessLabels(tt))
		}
	}
	if n := len(sbcAccessLabels(tt)); n != 5 {
		t.Errorf("重建后 RoleMenu+4 个条目应各唯一（菜单 + 顶层/子主题一/子主题二/末尾），got %d：%v", n, sbcAccessLabels(tt))
	}
}

// TestUIUXSidebarKeyboardInlineCollapsed：折叠图标栏（含隐藏的可折叠标题与
// 强制显示的子项）仍只有 selected 一个 Tab 停靠点；方向键/Home/End 在原
// 可见条目间移动，键盘焦点 Tooltip 随焦点更新；Enter 仍只选一次。
func TestUIUXSidebarKeyboardInlineCollapsed(t *testing.T) {
	sel := ui.NewSignal("sent")
	collapsed := ui.NewSignal(true)
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
		ant.SidebarSection("邮件", func() {
			ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
			ant.SidebarItem("draft", "草稿箱", ant.SidebarIcon(ant.Mail))
		}, ant.SidebarSectionCollapsible())
		ant.SidebarItem("plain", "纯文字")
	}, ant.SidebarInlineCollapsed(collapsed)), 420, 320)
	defer tt.Close()
	skFrames(tt, 2)
	sbcWaitIdle(t, tt, 20)

	if w := sbcMenuRect(t, tt).W; w < 79 || w > 81 {
		t.Fatalf("初始折叠宽应约 80，实测 %.2f", w)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "邮件"); ok {
		t.Error("折叠态可折叠分区标题「邮件」应隐藏、不作为焦点项")
	}

	tt.Key(0, ui.KeyTab)
	if !tt.Focused("前") {
		t.Fatal("首个 Tab 应到「前」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Fatal("折叠态 Tab 入口应落在 selected 的「已发送」")
	}
	if !skWaitTooltip(tt, "已发送", 4) {
		t.Fatal("折叠态键盘聚焦「已发送」应显示标签 Tooltip")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); !ok {
		t.Fatal("折叠态键盘焦点 Tooltip 应包含完整标签「已发送」")
	}
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("草稿箱") {
		t.Fatal("折叠态 Down 应从「已发送」到「草稿箱」")
	}
	if !skWaitTooltip(tt, "草稿箱", 4) {
		t.Fatal("焦点移到「草稿箱」后 Tooltip 应更新")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); ok {
		t.Error("焦点离开「已发送」后旧 Tooltip 不应残留")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("纯文字") {
		t.Error("折叠态 Down 应跳过隐藏标题到「纯文字」")
	}
	if !skWaitTooltip(tt, "纯文字", 4) {
		t.Fatal("无图标条目折叠态键盘聚焦应显示完整标签 Tooltip")
	}
	if w := sbcMenuRect(t, tt).W; w < 79 || w > 81 {
		t.Errorf("方向键移动不应破坏折叠宽度：%.2f", w)
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("草稿箱") {
		t.Error("Up 应从「纯文字」到「草稿箱」")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("已发送") {
		t.Error("Up 应从「草稿箱」到「已发送」")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("收件箱") {
		t.Error("Up 应跳过隐藏标题到「收件箱」")
	}
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("纯文字") {
		t.Error("Up 在首个可见条目应循环到末项「纯文字」")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("纯文字") {
		t.Error("End 应到末项「纯文字」")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("收件箱") {
		t.Error("Home 应到首项「收件箱」")
	}
	if sel.Peek() != "sent" {
		t.Errorf("折叠态方向键/Home/End 不应改 selected：%q", sel.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if sel.Peek() != "inbox" {
		t.Errorf("折叠态 Enter 应只选中聚焦的「收件箱」，got %q", sel.Peek())
	}

	// Tab 离开后再 Shift+Tab 回到最后聚焦的 roving 项，仍只有一个停靠点。
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("折叠态从侧栏内 Tab 应离开到「后」")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !tt.Focused("收件箱") {
		t.Fatal("折叠态 Shift+Tab 应回到 active「收件箱」")
	}
}

// TestUIUXSidebarKeyboardUnmountRemountAndEmpty：整栏卸载/重建后按新的
// selected 重新初始化、无旧状态泄漏；没有任何可聚焦菜单项时侧栏不占 Tab。
func TestUIUXSidebarKeyboardUnmountRemountAndEmpty(t *testing.T) {
	show := ui.NewSignal(true)
	sel := ui.NewSignal("sent")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ui.Button("前")
			ui.Row().Style(s.Height(240)).Children(func() {
				ui.Show(show.Get, func() {
					ant.Sidebar(sel, func() {
						ant.SidebarItem("inbox", "收件箱")
						ant.SidebarItem("sent", "已发送")
						ant.SidebarItem("draft", "草稿箱")
					})
				})
				ui.Button("后")
			})
		})
	}, 420, 300)
	defer tt.Close()
	skFrames(tt, 2)

	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Fatal("初始 Tab 入口应为 selected「已发送」")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("草稿箱") {
		t.Error("Down 后焦点应在「草稿箱」")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("后") {
		t.Fatal("Tab 应离开到「后」")
	}

	show.Set(false)
	skFrames(tt, 3)
	if _, ok := tt.AccessByRole(ui.RoleMenu, ""); ok {
		t.Fatal("卸载后不应残留 RoleMenu")
	}
	for _, name := range []string{"收件箱", "已发送", "草稿箱"} {
		if _, ok := tt.AccessByRole(ui.RoleMenuItem, name); ok {
			t.Errorf("卸载后不应残留条目 %q", name)
		}
	}
	if tt.Focused("草稿箱") || tt.Focused("已发送") {
		t.Error("卸载后旧条目不应仍有焦点")
	}

	show.Set(true)
	if !skWaitNamed(tt, "草稿箱", 5) {
		t.Fatal("重建后条目应重新出现")
	}
	skFrames(tt, 2)
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("重建后聚焦「前」失败：%v", err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("已发送") {
		t.Fatal("重建后 Tab 入口应重新按 selected 初始化为「已发送」，不沿用旧 active「草稿箱」")
	}
	// 在焦内卸载：焦点应离开消失的条目，无 panic/残留焦点。
	show.Set(false)
	skFrames(tt, 3)
	if skAnyFocused(tt) {
		// 「前」或「后」仍可持有焦点是允许的，但不得是已卸载菜单项。
		for _, name := range []string{"收件箱", "已发送", "草稿箱"} {
			if tt.Focused(name) {
				t.Errorf("焦内卸载后仍聚焦已移除条目 %q", name)
			}
		}
	}

	// 无可聚焦菜单项（空 Sidebar + 不可折叠普通分组标题）：整组不占 Tab。
	empty := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(8), s.Gap(8)).Children(func() {
			ant.Sidebar(sel, func() {
				ant.SidebarSection("空分组", func() {})
			})
			ui.Button("后")
		})
	}, 320, 220)
	defer empty.Close()
	skFrames(empty, 2)
	if _, ok := empty.AccessByRole(ui.RoleMenuItem, "空分组"); ok {
		t.Error("不可折叠普通分组标题不应成为可聚焦菜单项")
	}
	empty.Key(0, ui.KeyTab)
	if !empty.Focused("后") {
		t.Fatal("侧栏没有可聚焦菜单项时，Tab 应直接跳过整个 RoleMenu 到「后」")
	}
}

// TestUIUXSidebarKeyboardDefaultPixelsUnchanged：初始 active/TabStop 不绘制
// 焦点环；键盘聚焦后离开侧栏，侧栏区域必须逐字节回到初始未聚焦画面。
// （不依赖任何 golden PNG；旧 HEAD 的整图基线另由实现报告给出 SHA256 对照。）
func TestUIUXSidebarKeyboardDefaultPixelsUnchanged(t *testing.T) {
	sel := ui.NewSignal("sent")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("inbox", "收件箱")
		ant.SidebarItem("sent", "已发送")
		ant.SidebarItem("draft", "草稿箱")
	}), 420, 300)
	defer tt.Close()
	skFrames(tt, 3)

	root, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatal("未找到 Sidebar 根")
	}
	base := uiuxCopy(tt.Image())
	basePix := skCrop(base, root.Bounds)

	if err := tt.Focus("已发送"); err != nil {
		t.Fatalf("聚焦「已发送」失败：%v", err)
	}
	skFrames(tt, 2)
	// 键盘聚焦应显示焦点环，证明探针有效：侧栏区域与初始未聚焦图不同。
	focusedPix := skCrop(uiuxCopy(tt.Image()), root.Bounds)
	if bytes.Equal(focusedPix, basePix) {
		t.Fatal("键盘聚焦「已发送」后侧栏区域应与未聚焦画面不同（焦点环未绘制或探针失效）")
	}
	if err := tt.Focus("前"); err != nil {
		t.Fatalf("聚焦「前」失败：%v", err)
	}
	skFrames(tt, 3)
	afterPix := skCrop(uiuxCopy(tt.Image()), root.Bounds)
	if !bytes.Equal(afterPix, basePix) {
		t.Error("焦点离开侧栏后，侧栏区域应逐字节回到初始未聚焦画面（roving TabStop 不应绘制焦点环）")
	}
}

// TestUIUXSidebarKeyboardRebuildFocusedItem：焦点所在条目被 ui.Show 动态
// 重建移除时，卸载清理旧登记、焦点离开、不残留旧停靠点；重新显示后（用户
// 未聚焦）selected 对应新条目重新成为唯一 Tab 入口，不遗留已移除条目的状态。
func TestUIUXSidebarKeyboardRebuildFocusedItem(t *testing.T) {
	show := ui.NewSignal(true)
	sel := ui.NewSignal("b")
	tt := ui.NewTester(skView(sel, func() {
		ant.SidebarItem("a", "甲")
		ui.Show(show.Get, func() { ant.SidebarItem("b", "乙") })
		ant.SidebarItem("c", "丙")
	}), 420, 300)
	defer tt.Close()
	skFrames(tt, 2)
	if err := tt.Focus("乙"); err != nil {
		t.Fatal(err)
	}
	show.Set(false)
	skFrames(tt, 3)
	for _, name := range []string{"甲", "乙", "丙", "前", "后"} {
		if tt.Focused(name) {
			t.Errorf("重建移除焦点条目「乙」后不应再聚焦 %q", name)
		}
	}
	if skAnyFocused(tt) {
		t.Error("重建移除焦点条目后不应残留焦点")
	}
	show.Set(true)
	skFrames(tt, 4)
	if skAnyFocused(tt) {
		t.Error("重新显示选中条目不应抢焦点")
	}
	if err := tt.Focus("前"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("乙") {
		t.Fatal("重新显示后，selected 对应的新「乙」应为唯一 Tab 入口")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("丙") {
		t.Error("重建后 Down 应从「乙」到「丙」，不遗留旧条目的导航状态")
	}
}

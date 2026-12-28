package ant_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// collapseSettle 推进帧直到窗口静止（无新的帧请求），最多 n 帧。
func collapseSettle(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
		if !tt.FrameRequested() {
			return
		}
	}
}

// collapsePixel 取窗口图像中某一点的像素（DIP 与像素 1:1 的测试缩放）。
func collapsePixel(tt *ui.Tester, x, y int) color.RGBA {
	img := tt.Image()
	if img == nil {
		return color.RGBA{}
	}
	return img.RGBAAt(x, y)
}

// collapseLum 是 sRGB 像素的亮度近似。
func collapseLum(c color.RGBA) int {
	return (int(c.R)*299 + int(c.G)*587 + int(c.B)*114) / 1000
}

// collapseDarkest 返回矩形内最暗像素的亮度；全白/空矩形返回 255。
func collapseDarkest(tt *ui.Tester, r ui.Rect) int {
	img := tt.Image()
	if img == nil {
		return 255
	}
	b := img.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W), int(r.Y+r.H)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	best := 255
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if l := collapseLum(img.RGBAAt(x, y)); l < best {
				best = l
			}
		}
	}
	return best
}

func collapseCenter(r ui.Rect) ui.Point {
	return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

// TestCollapsePanelExtraContentIsolation：ExtraContent 任意节点（文字、Badge、
// Switch、Button）显示在头部右侧；点击文字/Badge、Button、Switch 都只触发自身，
// 不展开/收起，也不触发 CollapseOnChange；头部按钮的可访问名仍只是 Header。
func TestCollapsePanelExtraContentIsolation(t *testing.T) {
	var (
		extraClicks int
		changes     [][]string
	)
	extraOn := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{{
				Key:    "base",
				Header: "基础设置",
				Content: func() {
					ui.Text("基础正文")
				},
				ExtraContent: func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("额外文字")
						ant.Badge(5, func() { ui.Text("额外徽标") })
						ant.SwitchWithLabel(extraOn, "额外开关")
						ant.Button("额外按钮", ant.OnClick(func() { extraClicks++ }))
					})
				},
			}}, ant.CollapseOnChange(func(open []string) { changes = append(changes, append([]string(nil), open...)) }))
		})
	}, 720, 360)
	tt.Frame()
	tt.Frame()

	// 头部按钮的可访问名只含 Header，不把 extra 文字并进去。
	head, ok := tt.AccessByRole(ui.RoleButton, "基础设置")
	if !ok {
		for _, a := range tt.AccessAll() {
			t.Logf("access: role=%v name=%q disabled=%v expanded=%v", a.Role, a.Name, a.Disabled, a.Expanded)
		}
		t.Fatal("未找到名为「基础设置」的头部按钮（extra 可能污染了可访问名）")
	}
	if head.Expanded {
		t.Error("初始应收起")
	}
	// extra 里的交互控件各自在可访问树中，且不是头部按钮的一部分。
	if _, ok := tt.AccessByRole(ui.RoleSwitch, "额外开关"); !ok {
		t.Error("ExtraContent 的 Switch 未出现在可访问树")
	}
	_, ok = tt.AccessByRole(ui.RoleButton, "额外按钮")
	if !ok {
		t.Error("ExtraContent 的 Button 未出现在可访问树")
	}
	for _, text := range []string{"额外文字", "额外徽标"} {
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("ExtraContent 的 %q 未显示", text)
		}
		if r.X <= head.Bounds.X+head.Bounds.W/2 {
			t.Errorf("ExtraContent %q 应位于头部右侧: x=%.1f", text, r.X)
		}
		if collapseDarkest(tt, r) >= 220 {
			t.Errorf("ExtraContent %q 区域没有画出文字", text)
		}
	}
	if !tt.HasText("5") {
		t.Error("Badge 计数 5 未显示")
	}
	titleRect, _ := tt.Find("基础设置")
	if textRect, ok := tt.Find("额外文字"); ok && textRect.X <= titleRect.X+titleRect.W {
		t.Errorf("额外文字应在标题之后: title=%+v extraText=%+v", titleRect, textRect)
	}

	// 1) 点击 extra 文字（无交互区）：不展开、不触发 OnChange。
	extraText, _ := tt.Find("额外文字")
	tt.ClickAt(collapseCenter(extraText))
	tt.Frame()
	tt.Frame()
	if a, _ := tt.AccessByRole(ui.RoleButton, "基础设置"); a.Expanded {
		t.Error("点击 ExtraContent 文字后不应展开")
	}
	if len(changes) != 0 {
		t.Errorf("点击 ExtraContent 文字触发了 OnChange: %v", changes)
	}

	// 2) 点击 extra Button：只触发它自身。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if err := tt.Click("额外按钮"); err != nil {
		t.Fatalf("点击额外按钮失败: %v", err)
	}
	tt.Frame()
	if extraClicks != 1 {
		t.Errorf("额外按钮点击次数=%d，want 1", extraClicks)
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "基础设置"); a.Expanded {
		t.Error("点击 extra Button 不应展开头部")
	}
	if len(changes) != 0 {
		t.Errorf("点击 extra Button 触发了 OnChange: %v", changes)
	}

	// 3) 点击 extra Switch：只切换开关自身。
	if err := tt.Click("额外开关"); err != nil {
		t.Fatalf("点击额外开关失败: %v", err)
	}
	tt.Frame()
	if !tt.Checked("额外开关") {
		t.Error("点击后额外开关应变为选中")
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "基础设置"); a.Expanded {
		t.Error("点击 extra Switch 不应展开头部")
	}
	if len(changes) != 0 {
		t.Errorf("点击 extra Switch 触发了 OnChange: %v", changes)
	}

	// 4) 点击头部标题正常展开；再次点击 Button / Switch 不收起。
	if err := tt.Click("基础设置"); err != nil {
		t.Fatalf("点击头部失败: %v", err)
	}
	collapseSettle(tt, 80)
	if a, _ := tt.AccessByRole(ui.RoleButton, "基础设置"); !a.Expanded {
		t.Error("点击头部后应展开")
	}
	if len(changes) != 1 || len(changes[0]) != 1 || changes[0][0] != "base" {
		t.Errorf("展开后 OnChange=%v，want [[base]]", changes)
	}
	if err := tt.Click("额外按钮"); err != nil {
		t.Fatalf("展开后点击额外按钮失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("额外开关"); err != nil {
		t.Fatalf("展开后点击额外开关失败: %v", err)
	}
	tt.Frame()
	if extraClicks != 2 || tt.Checked("额外开关") {
		t.Errorf("展开后 extra 控件应只作用于自身: clicks=%d checked=%v", extraClicks, tt.Checked("额外开关"))
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "基础设置"); !a.Expanded {
		t.Error("点击 extra Button/Switch 不应收起已展开项")
	}
	if len(changes) != 1 {
		t.Errorf("点击 extra 控件不应触发 OnChange，changes=%v", changes)
	}
	if !tt.HasText("基础正文") {
		t.Error("展开后正文未显示")
	}
	// extra Button 仍在可访问树中（不是头部按钮的 presentational child）。
	if _, ok := tt.AccessByRole(ui.RoleButton, "额外按钮"); !ok {
		t.Error("展开后 extra Button 丢失")
	}
	tt.Close()
}

// TestCollapsePanelHideArrow：HideArrow=true 隐藏箭头（对应 showArrow=false），
// 标题左移 arrowWidth+gap；头部仍保留 button/aria-expanded，并可点击与 Enter 切换。
func TestCollapsePanelHideArrow(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "show", Header: "显示箭头项", Content: func() { ui.Text("显示箭头正文") }},
				{Key: "hide", Header: "隐藏箭头项", HideArrow: true, Content: func() { ui.Text("隐藏箭头正文") }},
			})
		})
	}, 480, 260)
	tt.Frame()
	tt.Frame()

	showA, ok := tt.AccessByRole(ui.RoleButton, "显示箭头项")
	if !ok {
		t.Fatal("未找到显示箭头项的头部按钮")
	}
	hideA, ok := tt.AccessByRole(ui.RoleButton, "隐藏箭头项")
	if !ok {
		t.Fatal("未找到隐藏箭头项的头部按钮")
	}
	if showA.Expanded || hideA.Expanded {
		t.Error("两项初始应保持收起")
	}
	showRect, _ := tt.Find("显示箭头项")
	hideRect, _ := tt.Find("隐藏箭头项")
	// 标准密度：padding-left 16 + arrow 12 + gap 8；隐藏后文字左移约 20。
	if diff := showRect.X - hideRect.X; diff < 18 || diff > 22 {
		t.Errorf("隐藏箭头后标题应左移约 20 DIP: showX=%.1f hideX=%.1f diff=%.1f", showRect.X, hideRect.X, diff)
	}
	// 箭头像素：默认项标题左侧有墨迹；隐藏项标题左侧只有底色。
	showStrip := ui.Rect{X: showA.Bounds.X + 2, Y: showA.Bounds.Y + 4, W: showRect.X - showA.Bounds.X - 6, H: showA.Bounds.H - 8}
	hideStrip := ui.Rect{X: hideA.Bounds.X + 2, Y: hideA.Bounds.Y + 4, W: hideRect.X - hideA.Bounds.X - 6, H: hideA.Bounds.H - 8}
	if n := display2DarkPixels(tt, showStrip); n == 0 {
		t.Errorf("默认项箭头区域没有墨迹: strip=%+v", showStrip)
	}
	if n := display2DarkPixels(tt, hideStrip); n != 0 {
		t.Errorf("HideArrow=true 时标题左侧仍画了箭头: dark=%d strip=%+v", n, hideStrip)
	}
	// 隐藏箭头后仍可点击展开，并保留 aria-expanded。
	if err := tt.Click("隐藏箭头项"); err != nil {
		t.Fatalf("点击隐藏箭头项失败: %v", err)
	}
	collapseSettle(tt, 80)
	if a, _ := tt.AccessByRole(ui.RoleButton, "隐藏箭头项"); !a.Expanded {
		t.Error("HideArrow 项点击后 aria-expanded 应为 true")
	}
	if !tt.HasText("隐藏箭头正文") {
		t.Error("HideArrow 项点击后正文未显示")
	}
	// 键盘 Enter / Space 仍切换。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		before, _ := tt.AccessByRole(ui.RoleButton, "隐藏箭头项")
		if err := tt.Focus("隐藏箭头项"); err != nil {
			t.Fatalf("HideArrow 项无法聚焦: %v", err)
		}
		tt.Key(0, key)
		collapseSettle(tt, 80)
		after, ok := tt.AccessByRole(ui.RoleButton, "隐藏箭头项")
		if !ok {
			t.Fatal("键盘切换后头部按钮丢失")
		}
		if after.Expanded == before.Expanded {
			t.Errorf("HideArrow 项 %v 未切换展开态: %v", key, after.Expanded)
		}
	}
	tt.Close()
}

// TestCollapsePanelDisabled：Disabled=true（antd collapsible=disabled）拦截点击与
// Enter/Space，不进入焦点/读屏的可用头部，读屏仍能读到 disabled 与展开态；
// 视觉淡化、鼠标 not-allowed；已展开内容照常可交互；启用项与 OnChange 正常。
func TestCollapsePanelDisabled(t *testing.T) {
	var (
		changes     [][]string
		innerClicks int
	)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "dis-open", Header: "禁用展开项", Disabled: true, Content: func() {
					ant.Button("禁用项内按钮", ant.OnClick(func() { innerClicks++ }))
				}},
				{Key: "dis-closed", Header: "禁用收起项", Disabled: true, Content: func() { ui.Text("禁用收起正文") }},
				{Key: "ok", Header: "正常项", Content: func() { ui.Text("正常正文") }},
			}, ant.CollapseDefaultOpen([]string{"dis-open"}), ant.CollapseOnChange(func(open []string) {
				changes = append(changes, append([]string(nil), open...))
			}))
		})
	}, 600, 420)
	tt.Frame()
	tt.Frame()

	openA, ok := tt.AccessByRole(ui.RoleButton, "禁用展开项")
	if !ok {
		t.Fatal("未找到禁用展开项头部")
	}
	if !openA.Disabled {
		t.Error("读屏应把禁用项头部报告为 disabled")
	}
	if openA.Focusable {
		t.Error("禁用项头部不应可聚焦")
	}
	if !openA.Expanded {
		t.Error("默认展开的禁用项仍应报告 aria-expanded=true")
	}
	closedA, ok := tt.AccessByRole(ui.RoleButton, "禁用收起项")
	if !ok {
		t.Fatal("未找到禁用收起项头部")
	}
	if !closedA.Disabled || closedA.Focusable || closedA.Expanded {
		t.Errorf("禁用收起项可访问状态异常: disabled=%v focusable=%v expanded=%v", closedA.Disabled, closedA.Focusable, closedA.Expanded)
	}
	if !tt.HasText("禁用项内按钮") {
		t.Error("禁用项的初始展开内容应显示")
	}

	// 鼠标点击禁用头部：不切换，不触发 OnChange。
	tt.ClickAt(collapseCenter(openA.Bounds))
	tt.Frame()
	tt.ClickAt(collapseCenter(closedA.Bounds))
	tt.Frame()
	if len(changes) != 0 {
		t.Errorf("点击禁用头部触发了 OnChange: %v", changes)
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "禁用展开项"); !a.Expanded {
		t.Error("点击不应收起禁用展开项")
	}
	if a, _ := tt.AccessByRole(ui.RoleButton, "禁用收起项"); a.Expanded {
		t.Error("点击不应展开禁用收起项")
	}
	if tt.HasText("禁用收起正文") {
		t.Error("禁用收起项被点击后内容不应出现")
	}

	// Enter / Space 同样不切换（禁用头部不可聚焦，按键不会命中它）。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		_ = tt.Focus("禁用展开项")
		if tt.Focused("禁用展开项") {
			t.Errorf("禁用项头部不应获得焦点")
		}
		tt.Key(0, key)
		tt.Frame()
		if a, _ := tt.AccessByRole(ui.RoleButton, "禁用展开项"); !a.Expanded {
			t.Errorf("禁用展开项在 %v 后不应收起", key)
		}
	}
	if len(changes) != 0 {
		t.Errorf("禁用项键盘尝试触发了 OnChange: %v", changes)
	}

	// 已展开的面板内容仍可交互（coupled disabled 不等于禁用内容）。
	if err := tt.Click("禁用项内按钮"); err != nil {
		t.Fatalf("禁用项内按钮点击失败: %v", err)
	}
	tt.Frame()
	if innerClicks != 1 {
		t.Errorf("禁用面板内按钮点击次数=%d，want 1", innerClicks)
	}
	if len(changes) != 0 {
		t.Errorf("禁用面板内交互不应触发 Collapse OnChange: %v", changes)
	}

	// 视觉：禁用头部文字/箭头淡化（最暗像素明显浅于启用项）。
	okA, _ := tt.AccessByRole(ui.RoleButton, "正常项")
	docOpen, _ := tt.Find("禁用展开项")
	docOK, _ := tt.Find("正常项")
	disRegion := ui.Rect{X: openA.Bounds.X + 2, Y: openA.Bounds.Y + 4, W: docOpen.X - openA.Bounds.X - 6, H: openA.Bounds.H - 8}
	enRegion := ui.Rect{X: okA.Bounds.X + 2, Y: okA.Bounds.Y + 4, W: docOK.X - okA.Bounds.X - 6, H: okA.Bounds.H - 8}
	if d, e := collapseDarkest(tt, disRegion), collapseDarkest(tt, enRegion); d < e+25 {
		t.Errorf("禁用箭头没有淡化: disabled darkest=%d enabled darkest=%d", d, e)
	}
	tt.MoveTo(collapseCenter(openA.Bounds))
	tt.Frame()
	if cur := tt.Cursor(); cur != s.CursorNotAllowed {
		t.Errorf("禁用头部悬停光标=%v，want CursorNotAllowed", cur)
	}

	// 启用项仍正常：点击展开并触发 OnChange（顺序按 items，禁令项保持展开）。
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	if err := tt.Click("正常项"); err != nil {
		t.Fatalf("点击正常项失败: %v", err)
	}
	collapseSettle(tt, 80)
	if a, _ := tt.AccessByRole(ui.RoleButton, "正常项"); !a.Expanded {
		t.Error("正常项点击后应展开")
	}
	if !tt.HasText("正常正文") {
		t.Error("正常项展开后正文未显示")
	}
	if len(changes) != 1 || len(changes[0]) != 2 || changes[0][0] != "dis-open" || changes[0][1] != "ok" {
		t.Errorf("启用项 OnChange=%v，want [[dis-open ok]]", changes)
	}
	tt.Close()
}

// TestCollapsePanelExpandIconPlacement：Start/End 的箭头顺序与几何；End 时箭头
// 位于标题、ExtraContent 之后的最右位置；两种模式下头部仍可点击、extra 仍隔离。
func TestCollapsePanelExpandIconPlacement(t *testing.T) {
	type geom struct {
		header     ui.AccessInfo
		title, ext ui.Rect
		leftInk    int
		rightInk   int
	}
	run := func(t *testing.T, p ant.CollapseIconPlacementKind) geom {
		t.Helper()
		extraClicks := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
				ant.Collapse([]ant.CollapseItem{{
					Key:    "p",
					Header: "箭头位置项",
					Content: func() {
						ui.Text("位置正文")
					},
					ExtraContent: func() {
						ant.Button("额外动作", ant.OnClick(func() { extraClicks++ }))
					},
				}}, ant.CollapseExpandIconPlacement(p))
			})
		}, 640, 300)
		tt.Frame()
		tt.Frame()
		h, ok := tt.AccessByRole(ui.RoleButton, "箭头位置项")
		if !ok {
			t.Fatal("未找到头部按钮")
		}
		title, ok := tt.Find("箭头位置项")
		if !ok {
			t.Fatal("未找到标题文字")
		}
		ext, ok := tt.Find("额外动作")
		if !ok {
			t.Fatal("未找到 extra 按钮")
		}
		// 箭头在标题左侧（Start）或 extra 之后、最右（End）。头部 Row 占满
		// Collapse 的内框（窗口 640 - 页内边距 24*2 - 1px 外框 = 615 右缘）。
		rowRight := float32(640 - 24 - 1)
		leftStrip := ui.Rect{X: h.Bounds.X + 2, Y: h.Bounds.Y + 4, W: title.X - h.Bounds.X - 6, H: h.Bounds.H - 8}
		rightStrip := ui.Rect{X: ext.X + ext.W + 2, Y: h.Bounds.Y + 4, W: rowRight - (ext.X + ext.W) - 4, H: h.Bounds.H - 8}
		g := geom{header: h, title: title, ext: ext,
			leftInk:  display2DarkPixels(tt, leftStrip),
			rightInk: display2DarkPixels(tt, rightStrip),
		}
		// 点击 extra 只触发自身，不改变展开；点击标题可正常展开。
		if err := tt.Click("额外动作"); err != nil {
			t.Fatalf("点击 extra 按钮失败: %v", err)
		}
		tt.Frame()
		if extraClicks != 1 {
			t.Errorf("extra 按钮点击次数=%d，want 1", extraClicks)
		}
		if a, _ := tt.AccessByRole(ui.RoleButton, "箭头位置项"); a.Expanded {
			t.Error("点击 extra 不应展开")
		}
		if err := tt.Click("箭头位置项"); err != nil {
			t.Fatalf("点击标题失败: %v", err)
		}
		collapseSettle(tt, 80)
		if a, _ := tt.AccessByRole(ui.RoleButton, "箭头位置项"); !a.Expanded {
			t.Error("点击标题后应展开")
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "额外动作"); !ok {
			t.Error("extra 按钮应可作为独立按钮访问")
		}
		if p == ant.CollapseExpandIconEnd {
			// 末端箭头是独立命中区：点击它也应切换（收起）该项。
			a, _ := tt.AccessByRole(ui.RoleButton, "箭头位置项")
			tt.ClickAt(ui.Point{X: rowRight - 22, Y: a.Bounds.Y + a.Bounds.H/2})
			collapseSettle(tt, 80)
			if again, _ := tt.AccessByRole(ui.RoleButton, "箭头位置项"); again.Expanded {
				t.Error("点击 End 箭头应收起该项")
			}
		}
		tt.Close()
		return g
	}
	start := run(t, ant.CollapseExpandIconStart)
	end := run(t, ant.CollapseExpandIconEnd)
	// End 的箭头在右侧，不带左侧箭头的 20 DIP（12+8），标题从内边距起点开始。
	if d := start.title.X - end.title.X; d < 18 || d > 22 {
		t.Errorf("End 标题应比 Start 左移约 20 DIP: start=%.1f end=%.1f diff=%.1f", start.title.X, end.title.X, d)
	}
	if start.title.X >= start.ext.X {
		t.Errorf("标题应在 extra 之前: title=%+v extra=%+v", start.title, start.ext)
	}
	if start.leftInk == 0 {
		t.Errorf("Start 应在标题左侧画箭头: leftInk=0 strip=%+v", start)
	}
	if start.rightInk != 0 {
		t.Errorf("Start 的 extra 之后不应再画箭头: rightInk=%d", start.rightInk)
	}
	if end.leftInk != 0 {
		t.Errorf("End 的标题左侧不应画箭头: leftInk=%d", end.leftInk)
	}
	if end.rightInk == 0 {
		t.Errorf("End 应在 extra 之后的最右位置画箭头: rightInk=0")
	}
	// End 箭头右缘距头部右缘约 16 DIP（headerPadding 右内边距）：extra 到
	// 头部右缘之间必须容纳 8px 间距 + 12px 箭头 + 16px 内边距。
	rowRight := float32(640 - 24 - 1)
	if extRight := end.ext.X + end.ext.W; rowRight-extRight < 36 {
		t.Errorf("End 头部额外内容与箭头空间不足: rowRight=%.1f extraRight=%.1f", rowRight, extRight)
	}
	// 头部可访问名不被 extra 污染（run 内已确认 extra 按钮独立可访问）。
}

// TestCollapsePanelBorderedVariants：对照 antd 6.7.2 bordered / borderless / ghost
// 的实际样式：bordered 有外框+项间分隔线+Surface 内容底；borderless 无外框、保留
// 项间分隔线、底色 colorFillAlter、内容透明（非幽灵透明）；ghost 整块透明且无
// 分隔线。三者头部几何一致。
func TestCollapsePanelBorderedVariants(t *testing.T) {
	type shot struct {
		img    *image.RGBA
		header ui.AccessInfo
		title  ui.Rect
		body   ui.Rect
	}
	run := func(t *testing.T, opts ...ant.CollapseOption) shot {
		t.Helper()
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ff0000"))).Children(func() {
				all := append([]ant.CollapseOption{ant.CollapseDefaultOpen([]string{"一"})}, opts...)
				ant.Collapse([]ant.CollapseItem{
					{Key: "一", Header: "一", Content: func() {
						ui.Box().Style(s.Width(120), s.Height(28)).Label("collapse-body-block")
					}},
					{Key: "二", Header: "二", Content: func() { ui.Text("二正文") }},
				}, all...)
			})
		}, 480, 300)
		tt.Frame()
		collapseSettle(tt, 40)
		h, ok := tt.AccessByRole(ui.RoleButton, "一")
		if !ok {
			t.Fatal("未找到第一项头部")
		}
		title, ok := tt.Find("一")
		if !ok {
			t.Fatal("未找到第一项标题")
		}
		body, ok := tt.Find("collapse-body-block")
		if !ok {
			t.Fatal("未找到内容块")
		}
		img := uiuxCopy(tt.Image())
		tt.Close()
		if img == nil {
			t.Fatal("窗口图像为空")
		}
		return shot{img: img, header: h, title: title, body: body}
	}
	bordered := run(t, ant.CollapseBordered(true))
	borderless := run(t, ant.CollapseBordered(false))
	ghost := run(t, ant.CollapseGhost())
	ghostBorderless := run(t, ant.CollapseBordered(false), ant.CollapseGhost())

	for name, s := range map[string]shot{"borderless": borderless, "ghost": ghost, "ghost+borderless": ghostBorderless} {
		// bordered 根的 1px 外框把内容整体向右下各推 1px；去框后内容从根边缘
		// 开始，二者只应差这 1px 边框，头部高度按内框一致。
		if d := bordered.title.X - s.title.X; d < 0.9 || d > 1.1 {
			t.Errorf("%s 标题 X 应只比 bordered 少 1px 外框: border=%.1f %s=%.1f", name, bordered.title.X, name, s.title.X)
		}
		if d := bordered.title.Y - s.title.Y; d < 0.9 || d > 1.1 {
			t.Errorf("%s 标题 Y 应只比 bordered 少 1px 外框: border=%.1f %s=%.1f", name, bordered.title.Y, name, s.title.Y)
		}
		if d := s.header.Bounds.W - bordered.header.Bounds.W; d < 1.5 || d > 2.5 {
			t.Errorf("%s 头部按钮宽应只多 2px 内框: bordered=%.1f %s=%.1f", name, bordered.header.Bounds.W, name, s.header.Bounds.W)
		}
		if name != "borderless" && ghost.header.Bounds != s.header.Bounds {
			t.Errorf("%s 头部边界应与 ghost 一致: %+v vs ghost=%+v", name, s.header.Bounds, ghost.header.Bounds)
		}
	}
	// ghost 覆盖 borderless：与单独 ghost 完全一致。
	if !uiuxSameRGBA(ghost.img, ghostBorderless.img) {
		t.Error("CollapseGhost 与 CollapseBordered(false)+Ghost 画面应一致（ghost 优先）")
	}

	hostX, hostY := 24, 24
	// 取 bordered 顶边（x=hostX+12 避开圆角）的边框色，作为扫描目标。
	borderCol := bordered.img.RGBAAt(hostX+12, hostY)
	if l := collapseLum(borderCol); l > 230 {
		t.Fatalf("bordered 顶边不是边框色: %+v lum=%d", borderCol, l)
	}
	countCol := func(img *image.RGBA) int {
		n := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			if img.RGBAAt(hostX+12, y) == borderCol {
				n++
			}
		}
		return n
	}
	// 两根 1px 横线可能落在亚像素或密度换算上；这里接受 1~2 行/条边，但
	// bordered > borderless > ghost 的层级必须成立。
	nb, nbl, ng := countCol(bordered.img), countCol(borderless.img), countCol(ghost.img)
	t.Logf("border-color rows at x=%d: bordered=%d borderless=%d ghost=%d color=%+v", hostX+12, nb, nbl, ng, borderCol)
	if nb <= nbl {
		t.Errorf("bordered 的横线应多于 borderless: bordered=%d borderless=%d", nb, nbl)
	}
	if nbl <= ng {
		t.Errorf("borderless 应保留项间分隔线而 ghost 无: borderless=%d ghost=%d", nbl, ng)
	}
	if ng != 0 {
		t.Errorf("ghost 不应画边框/分隔线: rows=%d", ng)
	}
	// 外框顶部像素：bordered 是边框色；borderless 无外框（是根底色）；ghost 透出红底。
	if px := bordered.img.RGBAAt(hostX+12, hostY); px != borderCol {
		t.Errorf("bordered 顶边像素=%+v，want 边框色 %+v", px, borderCol)
	}
	if px := borderless.img.RGBAAt(hostX+12, hostY); px == borderCol {
		t.Error("borderless 不应有外框顶部描边")
	}
	if px := ghost.img.RGBAAt(hostX+12, hostY); px != (color.RGBA{R: 255, G: 0, B: 0, A: 255}) {
		t.Errorf("ghost 顶边应透出页面红底，got %+v", px)
	}
	// 内容区底色：bordered=Surface，borderless=colorFillAlter（与头部底色一致，非透明），
	// ghost=红底（透明）。
	bodySampleX := int(bordered.body.X) - 8
	bodySampleY := int(bordered.body.Y + bordered.body.H/2)
	hdrSampleX, hdrSampleY := hostX+6, hostY+12
	bh := bordered.img.RGBAAt(hdrSampleX, hdrSampleY)
	bb := bordered.img.RGBAAt(bodySampleX, bodySampleY)
	blh := borderless.img.RGBAAt(hdrSampleX, hdrSampleY)
	blb := borderless.img.RGBAAt(bodySampleX, bodySampleY)
	gh := ghost.img.RGBAAt(hdrSampleX, hdrSampleY)
	gb := ghost.img.RGBAAt(bodySampleX, bodySampleY)
	t.Logf("header bg: bordered=%+v borderless=%+v ghost=%+v; body: bordered=%+v borderless=%+v ghost=%+v", bh, blh, gh, bb, blb, gb)
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	if blh == red || blb == red {
		t.Errorf("borderless 根/内容底色不应透明: header=%+v body=%+v", blh, blb)
	}
	if blb != blh {
		t.Errorf("borderless 内容区应透明露出根底色 colorFillAlter: body=%+v header=%+v", blb, blh)
	}
	if gh != red || gb != red {
		t.Errorf("ghost 头/内容区应透明露出红底: header=%+v body=%+v", gh, gb)
	}
	if bb == blb {
		t.Errorf("bordered 内容区 Surface 应与 borderless 透明底不同: both=%+v", bb)
	}
	if bh == bb {
		t.Errorf("bordered 头部底色与内容底色应不同: both=%+v", bh)
	}
	// borderless 内容顶内边距按上游为 4px（paddingXXS）：body block 的 Y 比
	// bordered 更靠上。其他头部位置保持一致。
	if borderless.body.Y >= bordered.body.Y {
		t.Errorf("borderless 内容上内边距应更小（上游 4px）: bordered bodyY=%.1f borderless=%.1f", bordered.body.Y, borderless.body.Y)
	}
}

// TestCollapsePanelKeepAliveDefault：默认 destroyOnHidden=false（对齐 antd）：
// 首次展开时构建内容；收起后节点保留但隐藏（无布局、不可聚焦、不读屏）；重开
// 保留局部状态；未展开项不预建；收起/重开仍有 200ms 高度 motion。
func TestCollapsePanelKeepAliveDefault(t *testing.T) {
	var keepBuilds, neverBuilds int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "keep", Header: "保活项", Content: func() {
					keepBuilds++
					local := ui.NewSignal(false)
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Switch(local, "保活开关")
						ui.Text("保活正文")
					})
				}},
				{Key: "never", Header: "未展开项", Content: func() {
					neverBuilds++
					ui.Text("未展开正文")
				}},
			})
		})
	}, 520, 360)
	tt.Frame()
	tt.Frame()
	if keepBuilds != 0 || neverBuilds != 0 {
		t.Errorf("首次未展开不应预建内容: keep=%d never=%d", keepBuilds, neverBuilds)
	}
	if tt.HasText("保活正文") || tt.HasText("未展开正文") {
		t.Error("初始折叠时不应显示内容")
	}
	neverBefore, _ := tt.Find("未展开项")

	// 首次展开：内容构建并显示。
	if err := tt.Click("保活项"); err != nil {
		t.Fatalf("点击保活项失败: %v", err)
	}
	tt.Frame()
	if keepBuilds != 1 {
		t.Errorf("首次展开后构建次数=%d，want 1", keepBuilds)
	}
	collapseSettle(tt, 80)
	if !tt.HasText("保活正文") || !tt.HasText("保活开关") {
		t.Error("展开后内容未显示")
	}
	expandedY, _ := tt.Find("未展开项")
	if expandedY.Y <= neverBefore.Y+10 {
		t.Errorf("展开后下一项应下移: before=%.1f after=%.1f", neverBefore.Y, expandedY.Y)
	}
	if err := tt.Click("保活开关"); err != nil {
		t.Fatalf("点击保活开关失败: %v", err)
	}
	tt.Frame()
	if !tt.Checked("保活开关") {
		t.Error("保活开关点击后应选中")
	}

	// 收起：80ms 时高度仍在收缩（中间帧），200ms 停稳后隐藏。
	if err := tt.Click("保活项"); err != nil {
		t.Fatalf("再次点击保活项失败: %v", err)
	}
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	midY, _ := tt.Find("未展开项")
	if !(midY.Y > neverBefore.Y+0.5 && midY.Y < expandedY.Y-0.5) {
		t.Errorf("收起没有中间高度帧: initial=%.1f mid=%.1f expanded=%.1f", neverBefore.Y, midY.Y, expandedY.Y)
	}
	collapseSettle(tt, 80)
	if keepBuilds != 1 {
		t.Errorf("收起不应重建或卸载内容: keepBuilds=%d", keepBuilds)
	}
	if tt.HasText("保活正文") || tt.HasText("保活开关") {
		t.Error("收起停稳后内容应隐藏（不读屏/不参与 Texts）")
	}
	if _, ok := tt.Find("保活正文"); ok {
		t.Error("收起停稳后内容不应参与布局（Find 不应找到）")
	}
	if _, ok := tt.AccessNamed("保活开关"); ok {
		t.Error("收起停稳后内容控件不应出现在可访问树")
	}
	if err := tt.Focus("保活开关"); err == nil && tt.Focused("保活开关") {
		t.Error("收起停稳后内容控件不应可聚焦")
	}
	if y, _ := tt.Find("未展开项"); y.Y > neverBefore.Y+1 {
		t.Errorf("收起后内容不应占布局: nextY=%.1f want %.1f", y.Y, neverBefore.Y)
	}
	if tt.FrameRequested() {
		t.Error("收起停稳后仍持续请求帧")
	}

	// 重开：保留节点与开关状态，并仍从 0 高度动画展开。
	if err := tt.Click("保活项"); err != nil {
		t.Fatalf("重开保活项失败: %v", err)
	}
	tt.Frame()
	if keepBuilds != 1 {
		t.Errorf("重开应复用已构建内容: keepBuilds=%d，want 1", keepBuilds)
	}
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	reopenMid, ok := tt.Find("未展开项")
	if !ok {
		t.Fatal("重开中间帧找不到下一项")
	}
	if !(reopenMid.Y > neverBefore.Y+0.5 && reopenMid.Y < expandedY.Y-0.5) {
		t.Errorf("重开没有中间高度帧（疑似硬切）: initial=%.1f mid=%.1f expanded=%.1f", neverBefore.Y, reopenMid.Y, expandedY.Y)
	}
	collapseSettle(tt, 80)
	if !tt.HasText("保活正文") {
		t.Error("重开后正文未显示")
	}
	if !tt.Checked("保活开关") {
		t.Error("重开后内容里的局部开关状态丢失（节点应保活）")
	}
	if keepBuilds != 1 {
		t.Errorf("重开后仍应只构建一次: keepBuilds=%d", keepBuilds)
	}

	// 从未展开过的项仍不预建；自己首次展开时才构建。
	if neverBuilds != 0 {
		t.Errorf("未展开项被预建: neverBuilds=%d", neverBuilds)
	}
	if err := tt.Click("未展开项"); err != nil {
		t.Fatalf("点击未展开项失败: %v", err)
	}
	collapseSettle(tt, 80)
	if neverBuilds != 1 {
		t.Errorf("未展开项首次展开后构建次数=%d，want 1", neverBuilds)
	}
	if !tt.HasText("未展开正文") {
		t.Error("未展开项展开后正文未显示")
	}
	tt.Close()
}

// TestCollapsePanelDestroyOnHidden：CollapseDestroyOnHidden(true) 对齐 antd：
// 收起退场动画结束后卸载内容；重开重建，内容局部状态回到初值；首次仍未展开
// 不预建。同时验证默认 destroyOnHidden=false 不重建（对照组）。
func TestCollapsePanelDestroyOnHidden(t *testing.T) {
	for _, destroy := range []bool{false, true} {
		t.Run(fmt.Sprintf("destroy=%v", destroy), func(t *testing.T) {
			var builds int
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
					opts := []ant.CollapseOption{}
					if destroy {
						opts = append(opts, ant.CollapseDestroyOnHidden(true))
					}
					ant.Collapse([]ant.CollapseItem{
						{Key: "x", Header: "销毁项", Content: func() {
							builds++
							local := ui.NewSignal(false)
							ui.Column().Style(s.Gap(8)).Children(func() {
								ui.Switch(local, "销毁开关")
								ui.Text("销毁正文")
							})
						}},
						{Key: "y", Header: "其它项", Content: func() { ui.Text("其它正文") }},
					}, opts...)
				})
			}, 520, 360)
			tt.Frame()
			tt.Frame()
			if builds != 0 {
				t.Fatalf("初始未展开不应预建: builds=%d", builds)
			}
			// 首次展开并打开内部开关。
			if err := tt.Click("销毁项"); err != nil {
				t.Fatal(err)
			}
			collapseSettle(tt, 80)
			if builds != 1 {
				t.Fatalf("首次展开后 builds=%d，want 1", builds)
			}
			if err := tt.Click("销毁开关"); err != nil {
				t.Fatalf("点击销毁开关失败: %v", err)
			}
			tt.Frame()
			if !tt.Checked("销毁开关") {
				t.Fatal("销毁开关未选中")
			}
			// 收起：退场 200ms。80ms 时仍有高度中间帧；停稳后内容消失或隐藏。
			if err := tt.Click("销毁项"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			tt.Frame()
			collapseSettle(tt, 100)
			if tt.HasText("销毁正文") || tt.HasText("销毁开关") {
				t.Error("停稳后内容不应显示")
			}
			if _, ok := tt.AccessNamed("销毁开关"); ok {
				t.Error("停稳后内容控件不应在可访问树")
			}
			if builds != 1 {
				t.Fatalf("收起阶段不应重建: builds=%d", builds)
			}
			// 重开：destroy=true 时重建（builds=2）且开关复位；false 时 builds=1 且开关保留。
			if err := tt.Click("销毁项"); err != nil {
				t.Fatal(err)
			}
			collapseSettle(tt, 80)
			wantBuilds := 1
			wantChecked := true
			if destroy {
				wantBuilds = 2
				wantChecked = false
			}
			if builds != wantBuilds {
				t.Errorf("重开后 builds=%d，want %d (destroy=%v)", builds, wantBuilds, destroy)
			}
			if tt.Checked("销毁开关") != wantChecked {
				t.Errorf("重开后开关 checked=%v，want %v (destroy=%v)", tt.Checked("销毁开关"), wantChecked, destroy)
			}
			if !tt.HasText("销毁正文") {
				t.Error("重开后正文未显示")
			}
			tt.Close()
		})
	}
}

// TestCollapsePanelDefaultOpenBuildsOnce：CollapseDefaultOpen 的项首帧即构建并
// 显示内容（保留旧行为）；后续收起/重开按 destroyOnHidden 默认保活。
func TestCollapsePanelDefaultOpenBuildsOnce(t *testing.T) {
	var builds int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{{Key: "d", Header: "默认展开项", Content: func() {
				builds++
				ui.Text("默认展开正文")
			}}}, ant.CollapseDefaultOpen([]string{"d"}))
		})
	}, 480, 240)
	tt.Frame()
	tt.Frame()
	if builds != 1 {
		t.Errorf("默认展开项首帧构建次数=%d，want 1", builds)
	}
	if !tt.HasText("默认展开正文") {
		t.Error("默认展开项内容首帧应显示")
	}
	tt.Close()
}

// TestCollapsePanelEndArrowMotion：End 放置时箭头同样 300ms 旋转（220ms 时区域
// 与初始/最终帧不同），内容高度 200ms 已到位。
func TestCollapsePanelEndArrowMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{{Key: "e", Header: "末端箭头项", Content: func() { ui.Text("末端正文") }}},
				ant.CollapseExpandIconPlacement(ant.CollapseExpandIconEnd))
		})
	}, 520, 300)
	tt.Frame()
	tt.Frame()
	h, ok := tt.AccessByRole(ui.RoleButton, "末端箭头项")
	if !ok {
		t.Fatal("未找到头部按钮")
	}
	// 箭头在最右：头部 Row 满内框（窗口 520 - 页内边距 24*2 - 1px 外框 = 495
	// 右缘），箭头右缘距头部右缘 16px。取右端窄条（避开标题文字）。
	r := h.Bounds
	rowRight := 520 - 24 - 1
	arrowRect := image.Rect(rowRight-30, int(r.Y)+6, rowRight-4, int(r.Y+r.H)-6)
	initial := uiuxCopy(tt.Image())
	if err := tt.Click("末端箭头项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	mid := uiuxCopy(tt.Image())
	if n := motionDiffRect(initial, mid, arrowRect); n == 0 {
		t.Error("End 箭头在展开 220ms 时仍应与初始不同（300ms 旋转进行中）")
	}
	collapseSettle(tt, 80)
	final := uiuxCopy(tt.Image())
	if n := motionDiffRect(initial, final, arrowRect); n == 0 {
		t.Error("End 箭头展开完成后应与初始不同（旋转 90°）")
	}
	if n := motionDiffRect(mid, final, arrowRect); n == 0 {
		t.Error("End 箭头 220ms 时已与最终帧相同（缺少 300ms 旋转过渡）")
	}
	tt.Close()
}

// TestCollapsePanelHeaderHover：头部悬停底色仍随整个头部（含 padding、标题、
// extra）变色并在移出后恢复；替换原先 ButtonBase 的 Hover 为 GroupHover 后不能丢。
func TestCollapsePanelHeaderHover(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{{Key: "h", Header: "悬停项", Content: func() { ui.Text("悬停正文") }}})
		})
	}, 480, 220)
	tt.Frame()
	tt.Frame()
	h, ok := tt.AccessByRole(ui.RoleButton, "悬停项")
	if !ok {
		t.Fatal("未找到头部按钮")
	}
	// 根边框内、头部左内边距中段的底色（避开箭头/文字）。
	px, py := 24+1+6, 24+1+12
	before := collapsePixel(tt, px, py)
	tt.MoveTo(collapseCenter(h.Bounds))
	tt.Frame()
	tt.Advance(360 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	after := collapsePixel(tt, px, py)
	if after == before {
		t.Errorf("悬停时头部底色未变: before=%+v after=%+v", before, after)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	tt.Advance(360 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if restored := collapsePixel(tt, px, py); restored != before {
		t.Errorf("移出后头部底色未恢复: before=%+v restored=%+v", before, restored)
	}
	tt.Close()
}

// TestCollapsePanelKeepAliveReducedMotion：减少动态效果时内容仍然展开可见，
// 收起后同样隐藏（不依赖 200ms 动画结束的回调才能隐藏）。
func TestCollapsePanelKeepAliveReducedMotion(t *testing.T) {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "rm", Header: "减速项", Content: func() {
					ui.Text("减速正文")
				}},
				{Key: "next", Header: "下一项", Content: func() { ui.Text("下一项正文") }},
			})
		})
	}, 520, 300)
	tt.SetReduceMotion(true)
	tt.Frame()
	tt.Frame()
	base, _ := tt.Find("下一项")
	if err := tt.Click("减速项"); err != nil {
		t.Fatal(err)
	}
	collapseSettle(tt, 30)
	if !tt.HasText("减速正文") {
		t.Fatal("ReduceMotion 下首次展开后正文不可见")
	}
	if y, _ := tt.Find("下一项"); y.Y <= base.Y+10 {
		t.Errorf("ReduceMotion 展开后下一项应下移: base=%.1f now=%.1f", base.Y, y.Y)
	}
	if err := tt.Click("减速项"); err != nil {
		t.Fatal(err)
	}
	collapseSettle(tt, 30)
	if tt.HasText("减速正文") {
		t.Error("ReduceMotion 收起后正文仍显示/参与 Texts（隐藏逻辑依赖了动画回调）")
	}
	if _, ok := tt.Find("减速正文"); ok {
		t.Error("ReduceMotion 收起后内容仍占布局")
	}
	if _, ok := tt.AccessNamed("减速正文"); ok {
		t.Error("ReduceMotion 收起后内容仍可读屏")
	}
	if y, _ := tt.Find("下一项"); y.Y > base.Y+1 {
		t.Errorf("ReduceMotion 收起后内容仍占布局: nextY=%.1f want %.1f", y.Y, base.Y)
	}
	if tt.FrameRequested() {
		t.Error("ReduceMotion 收起停稳后仍请求帧")
	}
	tt.Close()
}

// TestCollapsePanelControlledKeepAlive：受控 activeKeys 程序开/关同样走默认
// 保活（隐藏不卸载、局部状态保留），OnChange 报告程序变化；也验证受控初始为空
// 时不预建内容。
func TestCollapsePanelControlledKeepAlive(t *testing.T) {
	keys := ui.NewSignalFunc([]string(nil), nil)
	var (
		builds  int
		changes [][]string
	)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Collapse([]ant.CollapseItem{
				{Key: "a", Header: "受控项 A", Content: func() {
					builds++
					local := ui.NewSignal(false)
					ui.Column().Style(s.Gap(8)).Children(func() {
						ui.Switch(local, "受控开关")
						ui.Text("受控正文")
					})
				}},
				{Key: "b", Header: "受控项 B", Content: func() { ui.Text("受控 B 正文") }},
			}, ant.CollapseActiveKeys(keys), ant.CollapseOnChange(func(open []string) {
				changes = append(changes, append([]string(nil), open...))
			}))
		})
	}, 560, 320)
	tt.Frame()
	tt.Frame()
	if builds != 0 || tt.HasText("受控正文") {
		t.Fatalf("受控初始 activeKeys 为空时不应预建/显示内容: builds=%d", builds)
	}

	keys.Set([]string{"a"})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("程序展开后构建次数=%d，want 1", builds)
	}
	if !tt.HasText("受控正文") {
		t.Error("程序展开后正文未显示")
	}
	if len(changes) != 1 || len(changes[0]) != 1 || changes[0][0] != "a" {
		t.Errorf("程序展开 OnChange=%v，want [[a]]", changes)
	}
	if err := tt.Click("受控开关"); err != nil {
		t.Fatalf("点击受控开关失败: %v", err)
	}
	tt.Frame()
	if !tt.Checked("受控开关") {
		t.Error("受控开关未选中")
	}

	keys.Set([]string{})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("程序收起不应卸载保活内容: builds=%d", builds)
	}
	if tt.HasText("受控正文") || tt.HasText("受控开关") {
		t.Error("程序收起后内容未隐藏")
	}
	if _, ok := tt.AccessNamed("受控开关"); ok {
		t.Error("程序收起后内容控件仍可读屏")
	}
	if len(changes) != 2 || len(changes[1]) != 0 {
		t.Errorf("程序收起 OnChange=%v，want 第二次为空", changes)
	}

	keys.Set([]string{"a"})
	collapseSettle(tt, 80)
	if builds != 1 {
		t.Errorf("程序重开应复用内容: builds=%d", builds)
	}
	if !tt.HasText("受控正文") || !tt.Checked("受控开关") {
		t.Error("程序重开后正文或局部开关状态丢失")
	}
	if len(changes) != 3 || len(changes[2]) != 1 || changes[2][0] != "a" {
		t.Errorf("程序重开 OnChange=%v，want [[a]]", changes)
	}
	tt.Close()
}

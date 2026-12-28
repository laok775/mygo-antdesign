package ant_test

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 本轮对齐 antd 6.7.2 Menu inlineCollapsed / Layout.Sider collapsed：
//   - 折叠宽度默认 20 units（标准密度 80px）、展开默认 48 units（192px）；
//   - 条目行高保持 40px；折叠时 paddingInline = calc(50% - 16px/2 - 4px)，
//     即图标中心对齐栏中心；选中/悬停胶囊宽度随栏宽自适应（无溢出）；
//   - 标签视觉隐藏、不占宽（无障碍名称仍由 RoleMenuItem 的 Label 提供）；
//     无图标条目显示标签首字（antd inline-collapsed-noicon）；
//   - 分区标题在折叠态隐藏，子项取消缩进；可折叠分区强制展示子项但保留 open；
//   - 折叠态悬停/聚焦显示右侧 Tooltip；展开态不显示；
//   - 展开↔折叠用一条 ui.Animated（300ms motionEaseInOut）同步根宽、条目
//     padding/gap/图标尺寸；ReduceMotion 时一步到位。
//
// 以下数值在 Light 标准档、320px 宽固定画布实测；几何断言保留 1–2px 的抗锯齿 /
// 边框取整容差。未配置 SidebarInlineCollapsed 的旧默认路径不建任何折叠状态。

const (
	sbcExpandedWidth  = 192.0
	sbcCollapsedWidth = 80.0
	sbcItemHeight     = 40.0
)

func sbcMenuRect(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleMenu, "")
	if !ok {
		t.Fatal("未找到 Sidebar 的 RoleMenu 根")
	}
	return info.Bounds
}

func sbcItemInfo(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleMenuItem, name)
	if !ok {
		t.Fatalf("未找到 RoleMenuItem %q（access=%v）", name, sbcAccessLabels(tt))
	}
	return info
}

func sbcItemRect(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	return sbcItemInfo(t, tt, name).Bounds
}

func sbcAccessLabels(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleMenu || a.Role == ui.RoleMenuItem {
			out = append(out, a.Name)
		}
	}
	return out
}

func sbcHasRoleName(tt *ui.Tester, role ui.AccessRole, name string) bool {
	_, ok := tt.AccessByRole(role, name)
	return ok
}

func sbcTextCount(tt *ui.Tester, text string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == text {
			n++
		}
	}
	return n
}

func sbcFrames(tt *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tt.Frame()
	}
}

func sbcWaitIdle(t *testing.T, tt *ui.Tester, frames int) {
	t.Helper()
	for i := 0; i < frames && tt.Animating(); i++ {
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatalf("侧栏折叠动画 %d 帧内未停稳（FrameRequested=%v Timers=%d）", frames, tt.FrameRequested(), tt.Timers())
	}
}

// sbcWhite 判断是否画布/antd 容器底色（Light BgContainer 纯白）。
func sbcWhite(c color.RGBA) bool {
	return c.R >= 252 && c.G >= 252 && c.B >= 252
}

// sbcFirstRun 返回 y 行上第一个连续非白（选中/悬停胶囊或边框）像素段，[start,end)。
func sbcFirstRun(img *image.RGBA, y, limit int) (start, end int, ok bool) {
	if y < 0 || y >= img.Bounds().Dy() {
		return 0, 0, false
	}
	if limit > img.Bounds().Dx() {
		limit = img.Bounds().Dx()
	}
	in := false
	for x := 0; x < limit; x++ {
		on := !sbcWhite(img.RGBAAt(x, y))
		if on && !in {
			in, start = true, x
		}
		if in && !on {
			return start, x, true
		}
	}
	if in {
		return start, limit, true
	}
	return 0, 0, false
}

func sbcNonWhiteFromX(img *image.RGBA, fromX int) int {
	n := 0
	if fromX < 0 {
		fromX = 0
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := fromX; x < img.Bounds().Dx(); x++ {
			if !sbcWhite(img.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

// sbcDarkBounds 返回矩形内深色（正文/图标）像素的外接框。
func sbcDarkBounds(img *image.RGBA, r ui.Rect) (minX, maxX, minY, maxY int, ok bool) {
	minX, minY, maxX, maxY = 1<<30, 1<<30, -1, -1
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			if y < 0 || y >= img.Bounds().Dy() || x < 0 || x >= img.Bounds().Dx() {
				continue
			}
			c := img.RGBAAt(x, y)
			if c.R < 170 && c.G < 170 && c.B < 170 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				ok = true
			}
		}
	}
	return
}

// sbcAccentBounds 返回矩形内主色（选中图标）像素的外接框。
func sbcAccentBounds(img *image.RGBA, r ui.Rect) (minX, maxX, minY, maxY int, ok bool) {
	minX, minY, maxX, maxY = 1<<30, 1<<30, -1, -1
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			if y < 0 || y >= img.Bounds().Dy() || x < 0 || x >= img.Bounds().Dx() {
				continue
			}
			if navAccentNear(img, x, y) {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				ok = true
			}
		}
	}
	return
}

func sbcCenterX(minX, maxX int) float64 {
	return (float64(minX) + float64(maxX) + 1) / 2
}

// sbcInkAfterIcon 统计条目内图标右侧（x = item.X+52 起，到右缘内 3px）与胶囊
// 底色不同的像素数：折叠态标签隐藏后应为 0；展开态应能看到标签墨迹。
func sbcInkAfterIcon(img *image.RGBA, item ui.Rect) int {
	yMid := int(item.Y + item.H/2)
	bg := img.RGBAAt(int(item.X)+3, yMid)
	n := 0
	for y := int(item.Y) + 8; y < int(item.Y+item.H)-8; y++ {
		for x := int(item.X) + 52; x < int(item.X+item.W)-3; x++ {
			if img.RGBAAt(x, y) != bg {
				n++
			}
		}
	}
	return n
}

// sbcBasicView 是几何/动画/交互测试共用的 Light 标准档侧栏：
// 「邮件」分组（两个带图标条目）+ 末尾无图标条目「纯文字」。
func sbcBasicView(sel *ui.Signal[string], collapsed *ui.Signal[bool]) func() {
	return func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("邮件", func() {
				ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
				ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
			})
			ant.SidebarItem("plain", "纯文字")
		}, ant.SidebarInlineCollapsed(collapsed))
	}
}

// TestUIUXSidebarInlineCollapsedDefaultParity：未传 Option、显式 nil、显式
// false 三种默认展开形态整图逐像素一致；显式 false 下展开态悬停不弹 Tooltip
// （旧行为零变化，Tooltip 仅折叠态显示）。
func TestUIUXSidebarInlineCollapsedDefaultParity(t *testing.T) {
	build := func(mode string) func() {
		return func() {
			ant.Apply(ant.Light())
			sel := ui.NewSignal("sent")
			opts := []ant.SidebarOption{}
			switch mode {
			case "nil":
				opts = append(opts, ant.SidebarInlineCollapsed(nil))
			case "false":
				opts = append(opts, ant.SidebarInlineCollapsed(ui.NewSignal(false)))
			}
			ant.Sidebar(sel, func() {
				ant.SidebarSection("邮件", func() {
					ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
					ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
				})
				ant.SidebarItem("plain", "纯文字")
			}, opts...)
		}
	}
	shots := map[string]*image.RGBA{}
	hoverShots := map[string]*image.RGBA{}
	for _, mode := range []string{"unpassed", "nil", "false"} {
		tt := ui.NewTester(build(mode), 320, 260)
		sbcFrames(tt, 2)
		shots[mode] = uiuxCopy(tt.Image())
		if mode != "nil" {
			// 展开态悬停：TooltipBase 文本为空，不出现 Tooltip 层、不复制标签；
			// 显式 false 与未传 Option 的悬停终态整图也应一致。
			if err := tt.Hover("已发送"); err != nil {
				t.Fatalf("展开态悬停 SidebarItem 失败: %v", err)
			}
			for i := 0; i < 30 && tt.Animating(); i++ {
				tt.Frame()
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); ok {
				t.Error("展开态不应显示折叠标签 Tooltip")
			}
			if got := sbcTextCount(tt, "已发送"); got != 1 {
				t.Errorf("展开态悬停后文本树中「已发送」应只出现 1 次（标签），got %d: %v", got, tt.Texts())
			}
			hoverShots[mode] = uiuxCopy(tt.Image())
		}
		tt.Close()
	}
	if d := uiuxDiff(shots["unpassed"], shots["nil"]); d != 0 {
		t.Errorf("未传 Option 与显式 nil 整图应逐像素一致，差异像素=%d", d)
	}
	if d := uiuxDiff(shots["unpassed"], shots["false"]); d != 0 {
		t.Errorf("未传 Option 与显式 false 整图应逐像素一致，差异像素=%d", d)
	}
	if !bytes.Equal(shots["unpassed"].Pix, shots["nil"].Pix) || !bytes.Equal(shots["unpassed"].Pix, shots["false"].Pix) {
		t.Error("默认展开三种形态的像素字节应完全相等")
	}
	if d := uiuxDiff(hoverShots["unpassed"], hoverShots["false"]); d != 0 {
		t.Errorf("显式 false 与未传 Option 的展开态悬停终态应逐像素一致，差异像素=%d", d)
	}
}

// TestUIUXSidebarInlineCollapsedGeometryAndInteraction：折叠态几何（栏宽/行高/
// 图标居中/选中与悬停胶囊/无图标首字/标签不可见）、无障碍 Label 与选中语义、
// 点击图标选中且被选信号只写一次。
func TestUIUXSidebarInlineCollapsedGeometryAndInteraction(t *testing.T) {
	sel := ui.NewSignal("sent")
	collapsed := ui.NewSignal(false)
	writes := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Watch(sel.Get, func(v, prev string) {
			if v != prev {
				writes++
			}
		})
		ant.Sidebar(sel, func() {
			ant.SidebarSection("邮件", func() {
				ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
				ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
			})
			ant.SidebarItem("plain", "纯文字")
		}, ant.SidebarInlineCollapsed(collapsed))
	}, 320, 260)
	defer tt.Close()
	sbcFrames(tt, 2)

	rootExp := sbcMenuRect(t, tt)
	if math.Abs(float64(rootExp.W)-sbcExpandedWidth) > 0.05 || rootExp.H != 260 {
		t.Fatalf("展开态根几何=%+v，want W=%.1f H=260", rootExp, sbcExpandedWidth)
	}
	itemExp := sbcItemRect(t, tt, "已发送")
	if math.Abs(float64(itemExp.H)-sbcItemHeight) > 0.05 {
		t.Fatalf("展开态条目高=%.2f，want 40", itemExp.H)
	}
	imgExp := uiuxCopy(tt.Image())
	if got := sbcInkAfterIcon(imgExp, itemExp); got == 0 {
		t.Fatal("展开态选中条目在图标右侧应有标签墨迹（测试探针失效）")
	}
	// 展开态选中图标在左侧（只扫图标区，避开右侧同为主色的选中标签文字）。
	expAccMin, expAccMax, _, _, expAccOK := sbcAccentBounds(imgExp, ui.Rect{
		X: itemExp.X, Y: itemExp.Y, W: 50, H: itemExp.H,
	})
	if !expAccOK {
		t.Fatal("展开态未扫到选中图标主色像素")
	}
	expIconCenter := sbcCenterX(expAccMin, expAccMax)
	baseWrites := writes

	collapsed.Set(true)
	if !tt.Animating() {
		t.Fatal("折叠信号 true 应启动宽度/几何过渡")
	}
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)

	root := sbcMenuRect(t, tt)
	if math.Abs(float64(root.W)-sbcCollapsedWidth) > 0.05 {
		t.Fatalf("折叠态根宽=%.2f，want %.1f", root.W, sbcCollapsedWidth)
	}
	if root.H != 260 || root.X != 0 || root.Y != 0 {
		t.Errorf("折叠态根几何应保持 X=0 Y=0 H=260：%+v", root)
	}
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("折叠停稳后不应有残留动画/帧/timer：anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}

	inbox := sbcItemInfo(t, tt, "收件箱")
	sent := sbcItemInfo(t, tt, "已发送")
	plain := sbcItemInfo(t, tt, "纯文字")
	for _, it := range []struct {
		name string
		info ui.AccessInfo
	}{
		{"收件箱", inbox}, {"已发送", sent}, {"纯文字", plain},
	} {
		b := it.info.Bounds
		if math.Abs(float64(b.X)-4) > 0.05 {
			t.Errorf("%s 折叠态 X=%.2f，want 4（左外边距主题单位）", it.name, b.X)
		}
		if math.Abs(float64(b.H)-sbcItemHeight) > 0.05 {
			t.Errorf("%s 折叠态行高=%.2f，want 40", it.name, b.H)
		}
		if b.X+b.W > root.W-2 {
			t.Errorf("%s 折叠态右缘 %.2f 超出根容器（W=%.1f）", it.name, b.X+b.W, root.W)
		}
		if math.Abs(float64(b.W)-(float64(root.W)-9)) > 1.5 {
			t.Errorf("%s 折叠态条目宽=%.2f，want ≈根宽−9=%.2f", it.name, b.W, root.W-9)
		}
	}
	if math.Abs(float64(inbox.Bounds.Y+inbox.Bounds.H/2)-24) > 0.1 {
		t.Errorf("第一个条目中心 Y=%.2f，want 24（4+40/2）", inbox.Bounds.Y+inbox.Bounds.H/2)
	}
	if math.Abs(float64(sent.Bounds.Y-inbox.Bounds.Y)-sbcItemHeight) > 0.1 ||
		math.Abs(float64(plain.Bounds.Y-sent.Bounds.Y)-sbcItemHeight) > 0.1 {
		t.Errorf("折叠态行节奏应保持 40px：inbox.Y=%.2f sent.Y=%.2f plain.Y=%.2f",
			inbox.Bounds.Y, sent.Bounds.Y, plain.Bounds.Y)
	}
	if !sent.Selected || inbox.Selected || plain.Selected {
		t.Errorf("折叠态选中态错误：inbox=%v sent=%v plain=%v（want true 仅 sent）", inbox.Selected, sent.Selected, plain.Selected)
	}
	if sent.Name != "已发送" || sent.Role != ui.RoleMenuItem || !sent.Focusable {
		t.Errorf("折叠态选中条目应保留 RoleMenuItem + 无障碍名称/可聚焦：%+v", sent)
	}
	if inbox.Name != "收件箱" || (inbox.Description != "" && inbox.Description != "收件箱") {
		// TooltipBase 在折叠态把标签作为 Description；不要求实现细节，仅标签名必须可读。
		t.Errorf("折叠态条目名称/描述异常：name=%q desc=%q", inbox.Name, inbox.Description)
	}

	img := uiuxCopy(tt.Image())
	if got := sbcInkAfterIcon(img, sent.Bounds); got != 0 {
		t.Errorf("折叠态选中条目图标右侧仍有 %d 个标签墨迹像素（文字标签应视觉隐藏）", got)
	}
	if got := sbcInkAfterIcon(img, inbox.Bounds); got != 0 {
		t.Errorf("折叠态未选中条目图标右侧仍有 %d 个标签墨迹像素", got)
	}
	// 选中胶囊实际绘制宽度：中心行从 x=4 开始的非白像素段。
	rowSent := int(sent.Bounds.Y + sent.Bounds.H/2)
	ps, pe, ok := sbcFirstRun(img, rowSent, int(root.W)+6)
	if !ok {
		t.Fatal("折叠态选中条目中心行未扫到选中胶囊")
	}
	if ps < 3 || ps > 5 {
		t.Errorf("折叠态选中胶囊左缘=%d，want ≈4", ps)
	}
	if pe-1 > int(root.W)-2 || pe >= int(root.W)+2 {
		t.Errorf("折叠态选中胶囊右缘=%d 溢出根容器（W=%.1f）", pe-1, root.W)
	}
	if w := float64(pe - ps); math.Abs(w-(float64(root.W)-9)) > 2.5 {
		t.Errorf("折叠态选中胶囊像素宽=%.0f，want ≈%.1f（根宽−9）", w, root.W-9)
	}
	// 展开态同一行（选中在 sent 行）的胶囊像素宽应比折叠态宽约 112px。
	rowExpSent := int(itemExp.Y + itemExp.H/2)
	es, ee, eok := sbcFirstRun(imgExp, rowExpSent, int(rootExp.W)+6)
	if !eok {
		t.Fatal("展开态选中条目中心行未扫到选中胶囊")
	}
	if d := float64(ee - es); math.Abs(d-(float64(rootExp.W)-9)) > 2.5 {
		t.Errorf("展开态选中胶囊像素宽=%.0f，want ≈%.1f", d, rootExp.W-9)
	}
	if (pe-ps) >= (ee-es) || (ee-es)-(pe-ps) < 80 {
		t.Errorf("选中胶囊应随栏宽收窄：展开=%dpx 折叠=%dpx", ee-es, pe-ps)
	}
	if n := sbcNonWhiteFromX(img, int(root.W)+2); n != 0 {
		t.Errorf("折叠态根容器右侧出现 %d 个非背景像素（应被裁切/无溢出）", n)
	}

	// 选中图标居中（主色像素外接框中心应为 40）；展开态图标在左侧。
	accMin, accMax, _, _, accOK := sbcAccentBounds(img, sent.Bounds)
	if !accOK {
		t.Fatal("折叠态未扫到选中图标主色像素")
	}
	iconCenter := sbcCenterX(accMin, accMax)
	if math.Abs(iconCenter-sbcCollapsedWidth/2) > 1.2 {
		t.Errorf("折叠态选中图标中心 x=%.2f，want 40.00±1.2", iconCenter)
	}
	if math.Abs(iconCenter-sbcCollapsedWidth/2) > 1.2 {
		t.Errorf("折叠态图标应对齐栏中心 40：实测 %.2f", iconCenter)
	}
	if math.Abs(expIconCenter-float64(rootExp.W)/2) < 20 {
		t.Errorf("展开态图标不应位于栏中心（展开图标 x=%.2f，栏中心=%.1f）", expIconCenter, rootExp.W/2)
	}
	if w := accMax - accMin + 1; w < 13 || w > 20 {
		t.Errorf("折叠态图标可见宽=%dpx，want 约 14–18px（collapsedIconSize 16）", w)
	}
	// 未选中图标（深色）同样居中。
	homeMin, homeMax, _, _, homeOK := sbcDarkBounds(img, inbox.Bounds)
	if !homeOK {
		t.Fatal("折叠态未扫到未选中图标像素")
	}
	if c := sbcCenterX(homeMin, homeMax); math.Abs(c-sbcCollapsedWidth/2) > 1.2 {
		t.Errorf("折叠态未选中图标中心 x=%.2f，want 40.00±1.2", c)
	}
	// 无图标条目：显示标签首字（单个字形）居中，宽度远小于完整标签。
	plainMin, plainMax, _, _, plainOK := sbcDarkBounds(img, plain.Bounds)
	if !plainOK {
		t.Fatal("折叠态无图标条目应显示首字占位（未扫到墨迹）")
	}
	if c := sbcCenterX(plainMin, plainMax); math.Abs(c-sbcCollapsedWidth/2) > 1.5 {
		t.Errorf("无图标条目首字中心 x=%.2f，want 40.00±1.5", c)
	}
	if w := plainMax - plainMin + 1; w > 22 {
		t.Errorf("无图标条目折叠态只应显示首字（宽<=22px），实测宽=%dpx（可能画了整段标签）", w)
	}
	if got := sbcInkAfterIcon(img, plain.Bounds); got != 0 {
		t.Errorf("无图标条目首字右侧仍有 %d 个墨迹像素（完整标签不应绘制）", got)
	}

	// 点击图标中心（不是文字）正确选中；被选信号只写一次；再次点击同项不再写。
	click := ui.Point{X: inbox.Bounds.X + inbox.Bounds.W/2, Y: inbox.Bounds.Y + inbox.Bounds.H/2}
	tt.ClickAt(click)
	tt.Frame()
	if sel.Peek() != "inbox" {
		t.Fatalf("折叠态点击图标中心后 selected=%q，want inbox", sel.Peek())
	}
	if writes-baseWrites != 1 {
		t.Errorf("点击未选中条目应写 selected 信号恰 1 次，实测 %d", writes-baseWrites)
	}
	tt.ClickAt(click)
	tt.Frame()
	if writes-baseWrites != 1 {
		t.Errorf("再次点击已选中条目不应重复写信号，累计写入 %d 次", writes-baseWrites)
	}
	inInfo, _ := tt.AccessByRole(ui.RoleMenuItem, "收件箱")
	sentInfo, _ := tt.AccessByRole(ui.RoleMenuItem, "已发送")
	if !inInfo.Selected || sentInfo.Selected {
		t.Errorf("点击后选中态应切到收件箱：inbox=%v sent=%v", inInfo.Selected, sentInfo.Selected)
	}

	// 悬停未选中条目：悬停胶囊宽度适配 80px 栏，不越过右缘；移出后恢复。
	tt.MoveTo(sentInfo.Bounds.Center())
	sbcFrames(tt, 1)
	for i := 0; i < 30 && tt.Animating(); i++ {
		tt.Frame()
	}
	imgHover := uiuxCopy(tt.Image())
	hs, he, hok := sbcFirstRun(imgHover, rowSent, int(root.W)+6)
	if !hok {
		t.Fatal("折叠态悬停未选中条目应出现悬停底色胶囊")
	}
	if he-1 > int(root.W)-2 {
		t.Errorf("悬停胶囊右缘=%d 溢出根容器 W=%.1f", he-1, root.W)
	}
	if w := float64(he - hs); math.Abs(w-(float64(root.W)-9)) > 3 {
		t.Errorf("悬停胶囊像素宽=%.0f，want ≈%.1f", w, root.W-9)
	}
	// 悬停时 Tooltip 会出现在根右侧（由 Tooltip 测试单独校验）；这里只校验胶囊
	// 自身不越过根容器（上面的 he-1 断言）。
	tt.MoveTo(ui.Point{X: 300, Y: 230})
	for i := 0; i < 30 && tt.Animating(); i++ {
		tt.Frame()
	}
	tt.Frame()
	imgLeave := uiuxCopy(tt.Image())
	if ls, le, lok := sbcFirstRun(imgLeave, rowSent, int(root.W)+6); lok && le-ls > 25 {
		t.Errorf("移出后悬停胶囊应消失（只应剩约15px 图标墨迹），实测仍有 [%d,%d) 宽=%d", ls, le, le-ls)
	}
}

// TestUIUXSidebarInlineCollapsedToggleAnimation：展开↔折叠中间帧宽度单调、
// 有 S 形缓动、中间帧无标签溢出（根 Clip）、选中态不丢、停稳无残留帧/timer，
// 折回展开后整图逐像素还原。
func TestUIUXSidebarInlineCollapsedToggleAnimation(t *testing.T) {
	sel := ui.NewSignal("sent")
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(sbcBasicView(sel, collapsed), 320, 260)
	defer tt.Close()
	sbcFrames(tt, 2)
	initial := uiuxCopy(tt.Image())
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcExpandedWidth) > 0.05 {
		t.Fatalf("初始展开宽=%.2f，want 192", w)
	}

	collapsed.Set(true)
	if !tt.Animating() {
		t.Fatal("折叠信号 true 后应处于动画中")
	}
	widths := []float64{float64(sbcMenuRect(t, tt).W)}
	overflowFrames := 0
	for i := 0; i < 32 && tt.Animating(); i++ {
		tt.Frame()
		root := sbcMenuRect(t, tt)
		widths = append(widths, float64(root.W))
		info, ok := tt.AccessByRole(ui.RoleMenuItem, "已发送")
		if !ok || !info.Selected {
			t.Fatalf("折叠中间帧丢失选中项：ok=%v selected=%v frame=%d", ok, info.Selected, i)
		}
		if sel.Peek() != "sent" {
			t.Fatalf("折叠中间帧被改写 selected=%q", sel.Peek())
		}
		if n := sbcNonWhiteFromX(tt.Image(), int(math.Ceil(float64(root.W)))+2); n != 0 {
			overflowFrames++
		}
	}
	if tt.Animating() {
		t.Fatal("折叠动画超过 32 帧未停稳")
	}
	if overflowFrames != 0 {
		t.Errorf("折叠动画有 %d 个中间帧在根容器右侧出现内容溢出", overflowFrames)
	}
	checkWidths(t, widths, sbcExpandedWidth, sbcCollapsedWidth, "折叠")
	if math.Abs(widths[len(widths)-1]-sbcCollapsedWidth) > 0.05 {
		t.Errorf("折叠终态宽=%.2f，want 80", widths[len(widths)-1])
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("折叠停稳后仍有请求帧/timer：req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	foldWidths := append([]float64(nil), widths...)
	settled := uiuxCopy(tt.Image())
	sbcFrames(tt, 3)
	if tt.Animating() || !bytes.Equal(settled.Pix, tt.Image().Pix) {
		t.Error("折叠停稳后 3 帧仍变化（有残留帧/动画）")
	}

	// 展开回原态：宽度单调增、中间帧无溢出、最终整图与初始完全一致。
	collapsed.Set(false)
	if !tt.Animating() {
		t.Fatal("折叠信号 false 后应处于展开动画中")
	}
	widths = []float64{float64(sbcMenuRect(t, tt).W)}
	overflowFrames = 0
	for i := 0; i < 32 && tt.Animating(); i++ {
		tt.Frame()
		root := sbcMenuRect(t, tt)
		widths = append(widths, float64(root.W))
		if n := sbcNonWhiteFromX(tt.Image(), int(math.Ceil(float64(root.W)))+2); n != 0 {
			overflowFrames++
		}
	}
	if tt.Animating() {
		t.Fatal("展开动画超过 32 帧未停稳")
	}
	if overflowFrames != 0 {
		t.Errorf("展开动画有 %d 个中间帧在根容器右侧出现标签溢出（根 Clip 失效）", overflowFrames)
	}
	checkWidths(t, widths, sbcCollapsedWidth, sbcExpandedWidth, "展开")
	if d := uiuxDiff(initial, uiuxCopy(tt.Image())); d != 0 {
		t.Errorf("折叠再展开停稳后整图应逐像素还原初始态，差异像素=%d", d)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("展开停稳后仍有请求帧/timer：req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	expandWidths := append([]float64(nil), widths...)

	// 中途反向：折叠几帧后立刻展开，宽度从当前位置回升、最终还原初始整图，
	// 且中途选中项不丢（不要求重新从 80 起播）。
	collapsed.Set(true)
	sbcFrames(tt, 6)
	midW := float64(sbcMenuRect(t, tt).W)
	if midW <= sbcCollapsedWidth+2 || midW >= sbcExpandedWidth-2 {
		t.Fatalf("中途反向探针未命中过渡中段：width=%.2f", midW)
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItem, "已发送"); !ok || !info.Selected {
		t.Error("中途反向之前选中项丢失")
	}
	collapsed.Set(false)
	widths = []float64{float64(sbcMenuRect(t, tt).W)}
	for i := 0; i < 32 && tt.Animating(); i++ {
		tt.Frame()
		widths = append(widths, float64(sbcMenuRect(t, tt).W))
	}
	if tt.Animating() {
		t.Fatal("中途反向展开超过 32 帧未停稳")
	}
	checkWidths(t, widths, midW, sbcExpandedWidth, "中途反向")
	if d := uiuxDiff(initial, uiuxCopy(tt.Image())); d != 0 {
		t.Errorf("中途反向停稳后整图应还原初始态，差异像素=%d", d)
	}
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("中途反向停稳后仍有请求帧/timer：req=%v timers=%d", tt.FrameRequested(), tt.Timers())
	}
	t.Logf("折叠宽度序列(px)=%v；反向探针 midWidth=%.2f", foldWidths, midW)
	t.Logf("展开宽度序列(px)=%v", expandWidths)
}

// checkWidths 断言动画宽度从 from 单调到 to、有多个中间帧，且呈 S 形
// （首步位移小于峰值步位移，非线性缓动）。
func checkWidths(t *testing.T, ws []float64, from, to float64, tag string) {
	t.Helper()
	if len(ws) < 8 {
		t.Fatalf("%s动画中间帧过少：%v", tag, ws)
	}
	dir := 1.0
	if to < from {
		dir = -1
	}
	mid, first, peak := 0, 0.0, 0.0
	for i := 1; i < len(ws); i++ {
		d := (ws[i] - ws[i-1]) * dir
		if d < -0.05 {
			t.Errorf("%s宽度不单调：%.2f→%.2f ws=%v", tag, ws[i-1], ws[i], ws)
		}
		if d > 0.05 {
			if first == 0 {
				first = d
			}
			if d > peak {
				peak = d
			}
		}
		if ws[i] > from+1 && ws[i] < to-1 || ws[i] < from-1 && ws[i] > to+1 {
			mid++
		}
	}
	if mid < 5 {
		t.Errorf("%s动画应有多帧中间宽度，实测中间帧=%d ws=%v", tag, mid, ws)
	}
	if first == 0 || peak <= 2*first {
		t.Errorf("%s动画应为 S 形缓动（首步 %.2f 应远小于峰值 %.2f）ws=%v", tag, first, peak, ws)
	}
	if math.Abs(ws[0]-from) > 0.05 {
		t.Errorf("%s动画起始宽=%.2f，want %.1f", tag, ws[0], from)
	}
	if math.Abs(ws[len(ws)-1]-to) > 0.05 {
		t.Errorf("%s动画结束宽=%.2f，want %.1f", tag, ws[len(ws)-1], to)
	}
}

// TestUIUXSidebarInlineCollapsedCustomWidth：SidebarCollapsedWidth 自定义折叠
// 宽度随密度单位缩放、图标仍居中；<=0/NaN/Inf 回退默认 20 units；SidebarWidth
// 旧语义仍只控展开宽。
func TestUIUXSidebarInlineCollapsedCustomWidth(t *testing.T) {
	inf := float32(math.Inf(1))
	cases := []struct {
		name        string
		width       float32 // <=0 表示不传 SidebarWidth
		collapsed   float32
		expandedPx  float64
		collapsedPx float64
	}{
		{"default", 0, 0, 192, 80},
		{"collapsed-16", 0, 16, 192, 64},
		{"collapsed-24", 0, 24, 192, 96},
		{"width36-collapsed16", 36, 16, 144, 64},
		{"zero-fallback", 0, 0, 192, 80},
		{"negative-fallback", 0, -4, 192, 80},
		{"nan-fallback", 0, float32(math.NaN()), 192, 80},
		{"inf-fallback", 0, inf, 192, 80},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal("inbox")
			collapsed := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				opts := []ant.SidebarOption{ant.SidebarInlineCollapsed(collapsed)}
				if tc.width > 0 {
					opts = append(opts, ant.SidebarWidth(tc.width))
				}
				if tc.name != "default" {
					opts = append(opts, ant.SidebarCollapsedWidth(tc.collapsed))
				}
				ant.Sidebar(sel, func() {
					ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
					ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
				}, opts...)
			}, 360, 220)
			defer tt.Close()
			tt.SetReduceMotion(true)
			sbcFrames(tt, 2)
			if w := float64(sbcMenuRect(t, tt).W); math.Abs(w-tc.expandedPx) > 0.05 {
				t.Fatalf("展开宽=%.2f，want %.0f", w, tc.expandedPx)
			}
			collapsed.Set(true)
			tt.Frame()
			root := sbcMenuRect(t, tt)
			if math.Abs(float64(root.W)-tc.collapsedPx) > 0.05 {
				t.Fatalf("折叠宽=%.2f，want %.0f", root.W, tc.collapsedPx)
			}
			if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
				t.Errorf("ReduceMotion 自定义折叠应一步到位：anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
			}
			item := sbcItemRect(t, tt, "收件箱")
			if item.X+item.W > root.W-2 {
				t.Errorf("折叠条目右缘 %.2f 溢出根 %.1f", item.X+item.W, root.W)
			}
			if math.Abs(float64(item.W)-(float64(root.W)-9)) > 1.5 {
				t.Errorf("折叠条目宽=%.2f，want ≈根宽−9=%.2f", item.W, root.W-9)
			}
			img := uiuxCopy(tt.Image())
			minX, maxX, _, _, ok := sbcAccentBounds(img, item)
			if !ok {
				t.Fatal("未扫到选中图标主色像素")
			}
			if c := sbcCenterX(minX, maxX); math.Abs(c-tc.collapsedPx/2) > 1.2 {
				t.Errorf("图标中心 x=%.2f，want %.2f（栏中心）", c, tc.collapsedPx/2)
			}
			if got := sbcNonWhiteFromX(img, int(root.W)+2); got != 0 {
				t.Errorf("折叠自定义宽右侧出现 %d 个非背景像素", got)
			}
		})
	}
}

// TestUIUXSidebarInlineCollapsedSectionsAndNestedState：折叠态分区标题隐藏、
// 子项取消缩进并居中；可折叠分区在折叠态强制显示子项但保留 open 信号，
// 嵌套展开状态在折叠↔展开往返后仍保留；非受控 SidebarSectionCollapsible
// 同样保持状态。
func TestUIUXSidebarInlineCollapsedSectionsAndNestedState(t *testing.T) {
	sel := ui.NewSignal("")
	collapsed := ui.NewSignal(false)
	outer := ui.NewSignal(false)
	inner := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarSection("分组", func() {
				ant.SidebarItem("g", "分组项", ant.SidebarIcon(ant.Home))
			})
			ant.SidebarSection("外层", func() {
				ant.SidebarItem("outer", "外层项", ant.SidebarIcon(ant.Mail))
				ant.SidebarSection("内层", func() {
					ant.SidebarItem("deep", "深层条目", ant.SidebarIcon(ant.Setting))
				}, ant.SidebarSectionOpen(inner))
			}, ant.SidebarSectionOpen(outer))
			ant.SidebarItem("tail", "尾部条目", ant.SidebarIcon(ant.Home))
		}, ant.SidebarInlineCollapsed(collapsed))
	}, 320, 280)
	defer tt.Close()
	sbcFrames(tt, 2)
	if !sbcHasRoleName(tt, ui.RoleMenuItem, "外层") {
		t.Fatal("展开态可折叠分区标题「外层」应可访问")
	}
	if sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目") {
		t.Fatal("展开态默认收起的内层子项不应可见")
	}

	collapsed.Set(true)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	if outer.Peek() || inner.Peek() {
		t.Errorf("折叠不应改写分区 open 信号：outer=%v inner=%v", outer.Peek(), inner.Peek())
	}
	for _, head := range []string{"外层", "内层"} {
		if sbcHasRoleName(tt, ui.RoleMenuItem, head) {
			t.Errorf("折叠态分区标题 %q 不应留在可访问菜单项中", head)
		}
	}
	for _, title := range []string{"分组", "外层", "内层"} {
		if sbcTextCount(tt, title) != 0 {
			t.Errorf("折叠态分区标题 %q 文字应隐藏，Texts=%v", title, tt.Texts())
		}
	}
	// 所有子项（含原本收起的嵌套分区）都被强制扁平显示且居中。
	wantY := []float64{4, 44, 84, 124}
	for i, name := range []string{"分组项", "外层项", "深层条目", "尾部条目"} {
		info := sbcItemInfo(t, tt, name)
		if math.Abs(float64(info.Bounds.Y)-wantY[i]) > 0.2 {
			t.Errorf("折叠扁平条目 %q Y=%.2f，want %.0f（分区标题隐藏/无缩进空行）", name, info.Bounds.Y, wantY[i])
		}
		if math.Abs(float64(info.Bounds.W)-sbcCollapsedWidth+9) > 1.5 {
			t.Errorf("折叠条目 %q 宽=%.2f，want ≈71", name, info.Bounds.W)
		}
		img := uiuxCopy(tt.Image())
		// 每条的图标都在栏中心（用深色像素外接框；本 fixture 无选中项）。
		if minX, maxX, _, _, ok := sbcDarkBounds(img, info.Bounds); !ok {
			t.Errorf("折叠条目 %q 未扫到图标像素", name)
		} else if c := sbcCenterX(minX, maxX); math.Abs(c-40) > 1.2 {
			t.Errorf("折叠条目 %q 图标中心=%.2f，want 40", name, c)
		}
	}
	if root := sbcMenuRect(t, tt); math.Abs(float64(root.W)-sbcCollapsedWidth) > 0.05 {
		t.Errorf("折叠根宽=%.2f，want 80", root.W)
	}

	// 折叠态程序化把外层 open 置 true：不展开标题、不额外改几何；保留信号。
	outer.Set(true)
	sbcWaitIdle(t, tt, 30)
	tt.Frame()
	if !outer.Peek() {
		t.Fatal("外部写 open 信号应保留 true")
	}
	if !sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目") {
		t.Error("折叠态即使 open=true 仍应显示全部子项")
	}
	for _, head := range []string{"外层", "内层"} {
		if sbcHasRoleName(tt, ui.RoleMenuItem, head) {
			t.Errorf("折叠态分区标题 %q 不应显示", head)
		}
	}

	// 回到展开态：外层 open=true 保留；内层 open=false，故深层条目隐藏。
	collapsed.Set(false)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	if !sbcHasRoleName(tt, ui.RoleMenuItem, "外层") {
		t.Error("重新展开后可折叠分区标题「外层」应恢复")
	}
	if !sbcHasRoleName(tt, ui.RoleMenuItem, "外层项") {
		t.Error("外层 open=true 的子项应可见")
	}
	if sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目") {
		t.Error("内层 open=false，展开回原态后深层条目应隐藏（状态保留）")
	}
	// 再次折叠：深层条目又可见（强制展开），继续不改写 inner。
	collapsed.Set(true)
	sbcWaitIdle(t, tt, 30)
	tt.Frame()
	if !sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目") || inner.Peek() {
		t.Errorf("二次折叠应重新显示深层条目且 inner 仍 false：visible=%v inner=%v",
			sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目"), inner.Peek())
	}
	collapsed.Set(false)
	sbcWaitIdle(t, tt, 30)
	tt.Frame()
	if sbcHasRoleName(tt, ui.RoleMenuItem, "深层条目") {
		t.Error("二次展开后深层条目应仍按 inner=false 隐藏")
	}

	// 非受控 SidebarSectionCollapsible：展开态开合状态在折叠往返后保留。
	sel2 := ui.NewSignal("")
	collapsed2 := ui.NewSignal(false)
	tt2 := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel2, func() {
			ant.SidebarSection("高级", func() {
				ant.SidebarItem("draft", "草稿", ant.SidebarIcon(ant.Setting))
			}, ant.SidebarSectionCollapsible())
		}, ant.SidebarInlineCollapsed(collapsed2))
	}, 320, 200)
	defer tt2.Close()
	sbcFrames(tt2, 2)
	if sbcHasRoleName(tt2, ui.RoleMenuItem, "草稿") {
		t.Fatal("非受控可折叠分区应初始收起")
	}
	if err := tt2.Click("高级"); err != nil {
		t.Fatalf("展开高级分区失败: %v", err)
	}
	sbcWaitIdle(t, tt2, 24)
	if !sbcHasRoleName(tt2, ui.RoleMenuItem, "草稿") {
		t.Fatal("点开非受控分区后草稿应可见")
	}
	// 把指针移出侧栏并等悬停颜色过渡停稳，隔离折叠动画本身。
	tt2.MoveTo(ui.Point{X: 300, Y: 180})
	sbcWaitIdle(t, tt2, 30)
	collapsed2.Set(true)
	sbcWaitIdle(t, tt2, 30)
	tt2.Frame()
	if !sbcHasRoleName(tt2, ui.RoleMenuItem, "草稿") || sbcHasRoleName(tt2, ui.RoleMenuItem, "高级") {
		t.Error("折叠态非受控分区应隐藏标题、显示子项")
	}
	collapsed2.Set(false)
	sbcWaitIdle(t, tt2, 30)
	tt2.Frame()
	if !sbcHasRoleName(tt2, ui.RoleMenuItem, "高级") || !sbcHasRoleName(tt2, ui.RoleMenuItem, "草稿") {
		t.Error("折叠往返后非受控分区的展开状态应保留（草稿仍可见）")
	}
}

// TestUIUXSidebarInlineCollapsedSubContext：折叠状态沿 ant.Sub 局部主题作用域
// 继承；子主题内条目同样居中、可选；展开回去旧布局/标签恢复。
func TestUIUXSidebarInlineCollapsedSubContext(t *testing.T) {
	sel := ui.NewSignal("")
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.Sidebar(sel, func() {
			ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
			ant.Sub(ant.Light(ant.WithRadius(3))).Children(func() {
				ant.SidebarSection("子主题分区", func() {
					ant.SidebarItem("sub", "子主题条目", ant.SidebarIcon(ant.Mail))
				})
			})
		}, ant.SidebarInlineCollapsed(collapsed))
	}, 320, 220)
	defer tt.Close()
	sbcFrames(tt, 2)
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcExpandedWidth) > 0.05 {
		t.Fatalf("展开宽=%.2f，want 192", w)
	}
	collapsed.Set(true)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	root := sbcMenuRect(t, tt)
	if math.Abs(float64(root.W)-sbcCollapsedWidth) > 0.05 {
		t.Fatalf("折叠宽=%.2f，want 80", root.W)
	}
	if sbcHasRoleName(tt, ui.RoleMenuItem, "子主题分区") {
		t.Error("ant.Sub 内分区标题在折叠态也应隐藏")
	}
	sub := sbcItemInfo(t, tt, "子主题条目")
	if sub.Bounds.X+sub.Bounds.W > root.W-2 {
		t.Errorf("ant.Sub 内条目溢出根容器：%+v root=%.1f", sub.Bounds, root.W)
	}
	if math.Abs(float64(sub.Bounds.Y)-44) > 0.2 {
		t.Errorf("ant.Sub 内条目折叠态应无分区缩进/标题行，Y=%.2f want 44", sub.Bounds.Y)
	}
	img := uiuxCopy(tt.Image())
	if minX, maxX, _, _, ok := sbcDarkBounds(img, sub.Bounds); !ok {
		t.Fatal("ant.Sub 内条目未扫到图标像素")
	} else if c := sbcCenterX(minX, maxX); math.Abs(c-40) > 1.2 {
		t.Errorf("ant.Sub 内条目图标中心=%.2f，want 40", c)
	}
	if got := sbcInkAfterIcon(img, sub.Bounds); got != 0 {
		t.Errorf("ant.Sub 内条目折叠态标签右侧仍有 %d 个墨迹像素", got)
	}
	point := ui.Point{X: sub.Bounds.X + sub.Bounds.W/2, Y: sub.Bounds.Y + sub.Bounds.H/2}
	tt.ClickAt(point)
	tt.Frame()
	if sel.Peek() != "sub" {
		t.Fatalf("点 ant.Sub 内折叠图标后 selected=%q，want sub", sel.Peek())
	}
	// 展开回去：局部主题内标签/缩进恢复，选中保持。
	collapsed.Set(false)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	subExp := sbcItemInfo(t, tt, "子主题条目")
	if !subExp.Selected {
		t.Error("展开回去后 ant.Sub 内选中条目应保持 Selected")
	}
	if subExp.Bounds.W <= sub.Bounds.W+80 {
		t.Errorf("展开后 ant.Sub 内条目应恢复宽条目：折叠=%.1f 展开=%.1f", sub.Bounds.W, subExp.Bounds.W)
	}
	if got := sbcInkAfterIcon(uiuxCopy(tt.Image()), subExp.Bounds); got == 0 {
		t.Error("展开后 ant.Sub 内条目标签应重新绘制")
	}
}

// TestUIUXSidebarInlineCollapsedTooltip：折叠态悬停约 100ms 后在条目右侧显示
// 标签 Tooltip，内容/位置正确；展开态不显示；折叠↔展开或移出后无残留层。
func TestUIUXSidebarInlineCollapsedTooltip(t *testing.T) {
	sel := ui.NewSignal("sent")
	collapsed := ui.NewSignal(true)
	tt := ui.NewTester(sbcBasicView(sel, collapsed), 360, 260)
	defer tt.Close()
	sbcFrames(tt, 2)
	sbcWaitIdle(t, tt, 10)

	item := sbcItemRect(t, tt, "已发送")
	tt.MoveTo(item.Center())
	seenAt := 0
	for frame := 1; frame <= 14; frame++ {
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); ok {
			seenAt = frame
			break
		}
	}
	if seenAt == 0 {
		t.Fatalf("折叠态悬停 14 帧内未显示标签 Tooltip；texts=%v", tt.Texts())
	}
	if seenAt < 3 || seenAt > 10 {
		t.Errorf("Tooltip 首次出现帧=%d，want 100ms 延迟附近（3–10 帧）", seenAt)
	}
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "已发送")
	if !ok {
		t.Fatal("未找到 Tooltip 角色节点")
	}
	if tip.Bounds.X < item.X+item.W {
		t.Errorf("Tooltip 应在条目右侧：tip.X=%.2f item.right=%.2f", tip.Bounds.X, item.X+item.W)
	}
	if tip.Bounds.X-tip.Bounds.W > item.X+item.W+80 {
		t.Errorf("Tooltip 未贴近条目右侧：tip=%+v item=%+v", tip.Bounds, item)
	}
	if math.Abs(float64(tip.Bounds.Y+tip.Bounds.H/2-(item.Y+item.H/2))) > 2 {
		t.Errorf("Tooltip 应垂直居中于条目：tip=%+v item=%+v", tip.Bounds, item)
	}
	if sbcTextCount(tt, "已发送") < 2 {
		t.Errorf("折叠态悬停后 Tooltip 文本应出现在 Texts 中：%v", tt.Texts())
	}
	// 折叠→展开：即使指针仍停在条目上，展开停稳后 Tooltip 也须消失。
	collapsed.Set(false)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); ok {
		t.Error("展开后 Tooltip 层应消失（不得残留标签浮层）")
	}
	if got := sbcTextCount(tt, "已发送"); got != 1 {
		t.Errorf("展开后文本树应只剩标签名 1 次，got %d: %v", got, tt.Texts())
	}
	// 移出后停稳无 timer / 动画。
	tt.MoveTo(ui.Point{X: 330, Y: 240})
	for i := 0; i < 30 && tt.Animating(); i++ {
		tt.Frame()
	}
	tt.Frame()
	if tt.Animating() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Errorf("移出后不应残留动画/timer：anim=%v timers=%d req=%v", tt.Animating(), tt.Timers(), tt.FrameRequested())
	}
	// 展开态主动悬停也不应显示 Tooltip。
	truth := sbcItemRect(t, tt, "已发送")
	tt.MoveTo(truth.Center())
	sbcFrames(tt, 12)
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "已发送"); ok {
		t.Error("展开态悬停不应显示折叠 Tooltip")
	}
	// 等展开态悬停颜色过渡结束、指针离开后再折叠，避免悬停颜色动画叠加。
	tt.MoveTo(ui.Point{X: 330, Y: 240})
	sbcWaitIdle(t, tt, 30)
	// 再折叠并悬停无图标条目：提示完整标签而不是首字。
	collapsed.Set(true)
	sbcWaitIdle(t, tt, 30)
	sbcFrames(tt, 2)
	plain := sbcItemRect(t, tt, "纯文字")
	tt.MoveTo(plain.Center())
	found := false
	for i := 0; i < 14; i++ {
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleTooltip, "纯文字"); ok {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("无图标条目折叠悬停应显示完整标签 Tooltip；texts=%v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 330, Y: 240})
	for i := 0; i < 30 && tt.Animating(); i++ {
		tt.Frame()
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "纯文字"); ok {
		t.Error("移出后无图标条目的 Tooltip 应消失")
	}
}

// TestUIUXSidebarInlineCollapsedTooltipKeyboardFocus：折叠态键盘 Tab 进入
// Sidebar 后，焦点条目的标签 Tooltip 立即出现（TooltipBase 键盘聚焦语义），
// 方向键换焦点时更新，Esc 关闭；不改变选中项。
func TestUIUXSidebarInlineCollapsedTooltipKeyboardFocus(t *testing.T) {
	sel := ui.NewSignal("sent")
	collapsed := ui.NewSignal(true)
	tt := ui.NewTester(sbcBasicView(sel, collapsed), 360, 260)
	defer tt.Close()
	sbcFrames(tt, 2)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	// Round 9 起 Sidebar 使用菜单式 roving focus：Tab 入口落在当前选中项
	// 「已发送」（而不是固定落在首项），方向键再移动焦点/Tooltip。
	if !tt.Focused("已发送") {
		t.Fatalf("Tab 首停点应为当前选中项「已发送」，实际焦点不在该项")
	}
	item := sbcItemRect(t, tt, "已发送")
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "已发送")
	if !ok {
		t.Fatalf("折叠态键盘聚焦应显示标签 Tooltip；texts=%v", tt.Texts())
	}
	if tip.Bounds.X < item.X+item.W {
		t.Errorf("键盘 Tooltip 应在条目右侧：tip.X=%.2f item.right=%.2f", tip.Bounds.X, item.X+item.W)
	}
	if math.Abs(float64(tip.Bounds.Y+tip.Bounds.H/2-(item.Y+item.H/2))) > 2 {
		t.Errorf("键盘 Tooltip 未垂直居中于条目：tip=%+v item=%+v", tip.Bounds, item)
	}
	if sel.Peek() != "sent" {
		t.Errorf("仅键盘聚焦不应改变 selected=%q", sel.Peek())
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("纯文字") {
		t.Fatal("Down 后焦点应在「纯文字」")
	}
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "纯文字"); !ok {
		t.Error("焦点移到「纯文字」后 Tooltip 内容应更新为纯文字")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, "纯文字"); ok {
		t.Error("Esc 后键盘 Tooltip 应关闭")
	}
}

// TestUIUXSidebarInlineCollapsedReduceMotion：ReduceMotion 时折叠/展开一步
// 到位，无中间宽度、无残留帧/timer。
func TestUIUXSidebarInlineCollapsedReduceMotion(t *testing.T) {
	sel := ui.NewSignal("inbox")
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(sbcBasicView(sel, collapsed), 320, 240)
	defer tt.Close()
	tt.SetReduceMotion(true)
	sbcFrames(tt, 2)
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcExpandedWidth) > 0.05 {
		t.Fatalf("ReduceMotion 初始展开宽=%.2f，want 192", w)
	}
	collapsed.Set(true)
	if tt.Animating() {
		t.Fatal("ReduceMotion 折叠不应启动动画")
	}
	tt.Frame()
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcCollapsedWidth) > 0.05 {
		t.Fatalf("ReduceMotion 折叠下一帧宽度=%.2f，want 80（不应有中间宽度）", w)
	}
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("ReduceMotion 折叠后不应残留动画/帧/timer：anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	stable := uiuxCopy(tt.Image())
	sbcFrames(tt, 3)
	if tt.Animating() || !bytes.Equal(stable.Pix, tt.Image().Pix) {
		t.Error("ReduceMotion 折叠停稳后仍有帧变化")
	}
	collapsed.Set(false)
	if tt.Animating() {
		t.Fatal("ReduceMotion 展开不应启动动画")
	}
	tt.Frame()
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcExpandedWidth) > 0.05 {
		t.Fatalf("ReduceMotion 展开下一帧宽度=%.2f，want 192（不应有中间宽度）", w)
	}
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("ReduceMotion 展开后不应残留动画/帧/timer：anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
}

// TestUIUXSidebarInlineCollapsedKeyboard：折叠态仍可用键盘/焦点/无障碍名称
// 导航、选择（RoleMenu + FocusGroup + 方向键/Home/Enter），选中不丢。
func TestUIUXSidebarInlineCollapsedKeyboard(t *testing.T) {
	sel := ui.NewSignal("inbox")
	collapsed := ui.NewSignal(true)
	tt := ui.NewTester(sbcBasicView(sel, collapsed), 320, 260)
	defer tt.Close()
	sbcFrames(tt, 2)
	tt.Frame()
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcCollapsedWidth) > 0.05 {
		t.Fatalf("初始 collapsed=true 应在首屏即为 80 宽，实测 %.2f", w)
	}
	if tt.Animating() {
		t.Error("初始 collapsed=true 不应播放入场折叠动画")
	}
	if err := tt.Focus("收件箱"); err != nil {
		t.Fatalf("折叠态聚焦「收件箱」失败: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if !tt.Focused("已发送") {
		t.Error("折叠态 Down 后焦点应在「已发送」")
	}
	if sel.Peek() != "inbox" {
		t.Errorf("移动焦点不应改变 selected，got %q", sel.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if sel.Peek() != "sent" {
		t.Errorf("折叠态 Enter 应选中聚焦项「已发送」，got %q", sel.Peek())
	}
	if info, ok := tt.AccessByRole(ui.RoleMenuItem, "已发送"); !ok || !info.Selected {
		t.Errorf("折叠态 Enter 后「已发送」应 AccessSelected：ok=%v info=%+v", ok, info)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused("纯文字") {
		t.Error("折叠态 End 后焦点应在最后一个条目「纯文字」")
	}
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if !tt.Focused("收件箱") {
		t.Error("折叠态 Home 后焦点应回到「收件箱」")
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if !tt.Focused("纯文字") {
		t.Error("折叠态 Up 在首项应循环到「纯文字」")
	}
}

// TestUIUXSidebarInlineCollapsedUnmountNoLeak：折叠动画进行中卸载/重建不泄漏
// timer 或帧，重建后按信号当前值直接呈现折叠态；悬停提示的等待 timer 在卸载
// 时清理。
func TestUIUXSidebarInlineCollapsedUnmountNoLeak(t *testing.T) {
	show := ui.NewSignal(true)
	sel := ui.NewSignal("")
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Show(show.Get, func() {
			ant.Sidebar(sel, func() {
				ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
				ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
			}, ant.SidebarInlineCollapsed(collapsed))
		})
	}, 320, 240)
	defer tt.Close()
	sbcFrames(tt, 2)
	collapsed.Set(true)
	sbcFrames(tt, 3)
	if !tt.Animating() {
		t.Fatal("卸载前应仍在折叠动画中（测试探针未命中）")
	}
	show.Set(false)
	tt.Frame()
	tt.Frame()
	if sbcHasRoleName(tt, ui.RoleMenu, "") {
		t.Fatal("卸载后不应仍有 Sidebar 根")
	}
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Errorf("折叠动画中卸载应清理动画/帧/timer：anim=%v req=%v timers=%d", tt.Animating(), tt.FrameRequested(), tt.Timers())
	}
	// 重建：collapsed 仍为 true → 首屏直接 80 宽，不播动画。
	show.Set(true)
	tt.Frame()
	tt.Frame()
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-sbcCollapsedWidth) > 0.05 {
		t.Fatalf("重建后按当前 collapsed=true 应直接宽 80，实测 %.2f", w)
	}
	if tt.Animating() {
		t.Error("重建后的初始折叠态不应有动画")
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "收件箱"); !ok {
		t.Error("重建后折叠条目应存在")
	}
	// 悬停触发 Tooltip 等待 timer；在出现前卸载，timer 必须清理。
	item := sbcItemRect(t, tt, "已发送")
	tt.MoveTo(item.Center())
	tt.Frame()
	if tt.Timers() == 0 {
		t.Fatal("悬停后应存在 Tooltip 延迟 timer（测试探针未命中）")
	}
	show.Set(false)
	tt.Frame()
	tt.Frame()
	if tt.Timers() != 0 || tt.Animating() || tt.FrameRequested() {
		t.Errorf("卸载应清理 Tooltip 等待 timer/帧：timers=%d anim=%v req=%v", tt.Timers(), tt.Animating(), tt.FrameRequested())
	}
}

// TestUIUXSidebarInlineCollapsedCompactDensity：紧凑密度下折叠宽/图标中心按
// 主题单位缩放（20 units=60px，图标 fontSizeLG 15px 居中），不写死 80px。
func TestUIUXSidebarInlineCollapsedCompactDensity(t *testing.T) {
	sel := ui.NewSignal("inbox")
	collapsed := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light(ant.WithDensity(ant.Compact)))
		ant.Sidebar(sel, func() {
			ant.SidebarItem("inbox", "收件箱", ant.SidebarIcon(ant.Home))
			ant.SidebarItem("sent", "已发送", ant.SidebarIcon(ant.Mail))
		}, ant.SidebarInlineCollapsed(collapsed))
	}, 300, 200)
	defer tt.Close()
	sbcFrames(tt, 2)
	root := sbcMenuRect(t, tt)
	// 紧凑 Spacing=3：默认折叠 20 units = 60px；展开 48 units = 144px。
	if math.Abs(float64(root.W)-60) > 0.05 {
		t.Fatalf("紧凑档折叠宽=%.2f，want 60（20 units × Spacing 3）", root.W)
	}
	item := sbcItemRect(t, tt, "收件箱")
	if item.X+item.W > root.W-2 {
		t.Errorf("紧凑折叠条目溢出：%+v root=%.1f", item, root.W)
	}
	img := uiuxCopy(tt.Image())
	if minX, maxX, _, _, ok := sbcAccentBounds(img, item); !ok {
		t.Fatal("紧凑档未扫到选中图标像素")
	} else if c := sbcCenterX(minX, maxX); math.Abs(c-30) > 1.2 {
		t.Errorf("紧凑档图标中心=%.2f，want 30（60/2）", c)
	}
	collapsed.Set(false)
	sbcWaitIdle(t, tt, 30)
	tt.Frame()
	if w := sbcMenuRect(t, tt).W; math.Abs(float64(w)-144) > 0.05 {
		t.Errorf("紧凑档展开宽=%.2f，want 144（48 units × Spacing 3）", w)
	}
}

package ant_test

import (
	"bytes"
	"image"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uiuxPopconfirmPropsTT 构建 480×300 的 Light/Dark Popconfirm props 测试界面：
// 默认挂上 OnConfirm/OnCancel/OnOpenChange 记录器；extra 追加在基础选项之后，
// 可覆盖同名选项。trigger 为 nil 时使用默认的「删除记录」按钮。
func uiuxPopconfirmPropsTT(t *testing.T, token *ant.AntToken,
	trigger func() ui.Element, extra ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
	t.Helper()
	if token == nil {
		token = ant.Light()
	}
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
	opts = append(opts, extra...)
	tt := ui.NewTester(func() {
		ant.Apply(token)
		ui.Column().Style(s.Padding(24)).Children(func() {
			ant.Popconfirm(uiuxPopconfirmMessage, func() ui.Element {
				if trigger != nil {
					return trigger()
				}
				return ant.Button(uiuxPopconfirmAnchor)
			}, opts...)
		})
	}, 480, 300)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return tt, log
}

// uiuxPopconfirmPropsOpen 点击锚点并推进到浮层稳定显示。
func uiuxPopconfirmPropsOpen(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("点击 Popconfirm 锚点失败: %v", err)
	}
	fbuxSettle(tt, 400*time.Millisecond)
	if !uiuxPopconfirmShown(tt) {
		t.Fatal("点击锚点后 Popconfirm 应显示")
	}
}

func uiuxPopconfirmPropsCopy(tt *ui.Tester) []byte {
	return append([]byte(nil), tt.Image().Pix...)
}

func uiuxPopconfirmPropsImage(tt *ui.Tester) *image.RGBA {
	src := tt.Image()
	dst := image.NewRGBA(src.Rect)
	copy(dst.Pix, src.Pix)
	return dst
}

func uiuxPopconfirmPropsButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("未找到按钮 %q", name)
	}
	return info
}

// uiuxPopconfirmPropsButtonCount 统计当前无障碍树里可见的按钮数（触发按钮 +
// 浮层内按钮）。
func uiuxPopconfirmPropsButtonCount(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Bounds.W > 0 && a.Bounds.H > 0 {
			n++
		}
	}
	return n
}

func uiuxPopconfirmPropsRectNear(a, b ui.Rect, tol float32) bool {
	return fbuxAbs(a.X-b.X) <= tol && fbuxAbs(a.Y-b.Y) <= tol &&
		fbuxAbs(a.W-b.W) <= tol && fbuxAbs(a.H-b.H) <= tol
}

// uiuxPopconfirmGlyphInk 是标题左侧图标槽里匹配主题警告色的像素统计。
type uiuxPopconfirmGlyphInk struct {
	count          int
	x0, y0, x1, y1 int
}

func (g uiuxPopconfirmGlyphInk) width() int {
	if g.count == 0 {
		return 0
	}
	return g.x1 - g.x0 + 1
}

func (g uiuxPopconfirmGlyphInk) height() int {
	if g.count == 0 {
		return 0
	}
	return g.y1 - g.y0 + 1
}

// uiuxPopconfirmPropsGlyphInk 在标题左侧的图标槽区域（标题左缘前 24px 到 2px）
// 扫描接近 want 的像素；隐藏图标时该区域应无警告色。
func uiuxPopconfirmPropsGlyphInk(tt *ui.Tester, title ui.Rect, want s.Color) uiuxPopconfirmGlyphInk {
	img := tt.Image()
	g := uiuxPopconfirmGlyphInk{x0: 1 << 30, y0: 1 << 30, x1: -1, y1: -1}
	xStart := int(title.X) - 24
	if xStart < 0 {
		xStart = 0
	}
	xEnd := int(title.X) - 2
	yStart := int(title.Y) - 6
	if yStart < 0 {
		yStart = 0
	}
	yEnd := int(title.Y+title.H) + 6
	for y := yStart; y < yEnd; y++ {
		for x := xStart; x < xEnd; x++ {
			c := img.RGBAAt(x, y)
			if !fbuxNearRGB(c.R, c.G, c.B, want, 40) {
				continue
			}
			g.count++
			if x < g.x0 {
				g.x0 = x
			}
			if y < g.y0 {
				g.y0 = y
			}
			if x > g.x1 {
				g.x1 = x
			}
			if y > g.y1 {
				g.y1 = y
			}
		}
	}
	return g
}

func uiuxPopconfirmPropsColorCount(img *image.RGBA, r ui.Rect, want s.Color, tol int) int {
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			if fbuxNearRGB(c.R, c.G, c.B, want, tol) {
				n++
			}
		}
	}
	return n
}

// uiuxPopconfirmPropsRegionDiff 返回两个截图中 r 区域内每个像素的 RGB 通道差
// 之和的平均值：用于确认禁用置灰确实改变了触发器画面。
func uiuxPopconfirmPropsRegionDiff(a, b *image.RGBA, r ui.Rect) float64 {
	sum, n := 0, 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			ca, cb := a.RGBAAt(x, y), b.RGBAAt(x, y)
			d := func(x, y uint8) int {
				if x > y {
					return int(x) - int(y)
				}
				return int(y) - int(x)
			}
			sum += d(ca.R, cb.R) + d(ca.G, cb.G) + d(ca.B, cb.B)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return float64(sum) / float64(n)
}

// TestUIUXPopconfirmPropsDefaultBaseline：不传任何新 Option 的默认画面/几何/回调
// 与改动前一致；显式传 ShowCancel(true)/ShowIcon(true)/Disabled(false)/
// OkType(VariantSolid)/Icon("")/nil 与完全不传逐字节一致，默认仍是 warning
// 图标 + 取消/确认双按钮 + 默认主色确认按钮，回调顺序保持
// open → confirm → close / open → close → cancel。
func TestUIUXPopconfirmPropsDefaultBaseline(t *testing.T) {
	base, log := uiuxPopconfirmPropsTT(t, nil, nil)
	defer base.Close()
	uiuxPopconfirmPropsOpen(t, base)
	baseImg := uiuxPopconfirmPropsCopy(base)
	baseTitle, _ := base.Find(uiuxPopconfirmTitle)
	baseMsg, _ := base.Find(uiuxPopconfirmMessage)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseCancel := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmCancel)

	if baseTitle.X < 55 {
		t.Errorf("默认标题 x=%.1f，应有 14px warning 图标 + 8px 间距（≥55）", baseTitle.X)
	}
	if fbuxAbs(baseTitle.X-baseMsg.X) > 0.5 {
		t.Errorf("默认标题/正文应左对齐：title.x=%.1f msg.x=%.1f", baseTitle.X, baseMsg.X)
	}
	if ink := uiuxPopconfirmPropsGlyphInk(base, baseTitle, ant.Light().Warning); ink.count == 0 {
		t.Error("默认 Popconfirm 标题左侧应绘制 warning 图标")
	}
	if got := uiuxPopconfirmPropsButtonCount(base); got != 3 {
		t.Errorf("默认 Popconfirm 应有触发 + 取消 + 确认 3 个按钮，got %d", got)
	}
	if baseOK.Disabled || baseCancel.Disabled {
		t.Error("默认确认/取消按钮不应是 disabled")
	}
	if !baseOK.Focusable || !baseCancel.Focusable {
		t.Error("默认确认/取消按钮应可聚焦")
	}
	if !slices.Equal(log.events, []string{"open"}) {
		t.Fatalf("打开后回调=%v, want [open]", log.events)
	}

	// 默认回调顺序：确认先 onConfirm 再关闭；取消先关闭再 onCancel。
	if err := base.Click(uiuxPopconfirmOK); err != nil {
		t.Fatalf("点击默认确认失败: %v", err)
	}
	base.Frame()
	if uiuxPopconfirmShown(base) {
		t.Error("默认确认后应关闭")
	}
	log.expect(t, "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 0 {
		t.Errorf("默认确认 confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
	}
	if err := base.Click(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("再次点击锚点失败: %v", err)
	}
	fbuxSettle(base, 400*time.Millisecond)
	if !uiuxPopconfirmShown(base) {
		t.Fatal("再次点击锚点应打开")
	}
	if err := base.Click(uiuxPopconfirmCancel); err != nil {
		t.Fatalf("点击默认取消失败: %v", err)
	}
	base.Frame()
	log.expect(t, "open", "confirm", "close", "open", "close", "cancel")
	if log.confirmed != 1 || log.canceled != 1 {
		t.Errorf("默认取消 confirmed=%d canceled=%d, want 1/1", log.confirmed, log.canceled)
	}

	t.Run("explicitDefaultsEqualNoOptions", func(t *testing.T) {
		tt, _ := uiuxPopconfirmPropsTT(t, nil, nil,
			nil,
			ant.PopconfirmShowCancel(true),
			ant.PopconfirmShowIcon(true),
			ant.PopconfirmDisabled(false),
			ant.PopconfirmOkType(ant.VariantSolid),
			ant.PopconfirmIcon(""),
		)
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		if got := uiuxPopconfirmPropsCopy(tt); !bytes.Equal(got, baseImg) {
			t.Error("显式默认值 + nil 选项应与不传任何新选项逐字节一致")
		}
		title, _ := tt.Find(uiuxPopconfirmTitle)
		if !uiuxPopconfirmPropsRectNear(title, baseTitle, 0.01) {
			t.Errorf("显式默认值标题几何=%+v，默认=%+v", title, baseTitle)
		}
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		if ok.Bounds != baseOK.Bounds {
			t.Errorf("显式默认值确认按钮 bounds=%+v，默认=%+v", ok.Bounds, baseOK.Bounds)
		}
		if got := uiuxPopconfirmPropsButtonCount(tt); got != 3 {
			t.Errorf("显式默认值按钮数=%d, want 3", got)
		}
	})
}

// TestUIUXPopconfirmPropsShowCancel：ShowCancel(false) 不渲染取消按钮，按钮数
// 从 3 变 2；确认按钮右缘/尺寸/标题几何不变，指针与键盘激活仍确认一次并按
// confirm → close 顺序回调；OnCancel 不触发。
func TestUIUXPopconfirmPropsShowCancel(t *testing.T) {
	base, _ := uiuxPopconfirmPropsTT(t, nil, nil)
	uiuxPopconfirmPropsOpen(t, base)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseOKText, _ := base.Find(uiuxPopconfirmOK)
	baseTitle, _ := base.Find(uiuxPopconfirmTitle)
	baseMsg, _ := base.Find(uiuxPopconfirmMessage)
	baseImg := uiuxPopconfirmPropsCopy(base)
	base.Close()

	tt, log := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmShowCancel(false))
	defer tt.Close()
	uiuxPopconfirmPropsOpen(t, tt)
	if uiuxPopconfirmShown(tt) != true || !tt.HasText(uiuxPopconfirmMessage) {
		t.Fatal("ShowCancel(false) 打开后正文应仍显示")
	}
	if tt.HasText(uiuxPopconfirmCancel) {
		t.Error("ShowCancel(false) 不应渲染取消按钮文字")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, uiuxPopconfirmCancel); ok {
		t.Error("ShowCancel(false) 不应存在取消按钮的 button 角色/朗读名")
	}
	if got := uiuxPopconfirmPropsButtonCount(tt); got != 2 {
		t.Errorf("ShowCancel(false) 按钮数=%d, want 2（触发 + 确认）", got)
	}
	ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
	if ok.Bounds != baseOK.Bounds {
		t.Errorf("ShowCancel(false) 确认按钮 bounds=%+v，默认=%+v（右缘/尺寸应不变）", ok.Bounds, baseOK.Bounds)
	}
	if ok.Role != ui.RoleButton || ok.Name != uiuxPopconfirmOK || !ok.Focusable || ok.Disabled {
		t.Errorf("ShowCancel(false) 确认按钮语义异常: %+v", ok)
	}
	okText, _ := tt.Find(uiuxPopconfirmOK)
	if !uiuxPopconfirmPropsRectNear(okText, baseOKText, 0.5) {
		t.Errorf("ShowCancel(false) 确认文字几何=%+v，默认=%+v", okText, baseOKText)
	}
	title, _ := tt.Find(uiuxPopconfirmTitle)
	msg, _ := tt.Find(uiuxPopconfirmMessage)
	if !uiuxPopconfirmPropsRectNear(title, baseTitle, 0.5) ||
		!uiuxPopconfirmPropsRectNear(msg, baseMsg, 0.5) {
		t.Errorf("ShowCancel(false) 不应改变消息几何：title=%+v default=%+v msg=%+v default=%+v",
			title, baseTitle, msg, baseMsg)
	}
	if bytes.Equal(uiuxPopconfirmPropsCopy(tt), baseImg) {
		t.Error("ShowCancel(false) 画面应与默认（有取消按钮）不同")
	}
	if !slices.Equal(log.events, []string{"open"}) {
		t.Fatalf("ShowCancel(false) 打开回调=%v, want [open]", log.events)
	}

	// 指针点击确认按钮的命中中心：确认一次并关闭。
	tt.ClickAt(ok.Bounds.Center())
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("ShowCancel(false) 点击确认后应关闭")
	}
	log.expect(t, "open", "confirm", "close")
	if log.confirmed != 1 || log.canceled != 0 || log.opens != 1 || log.closes != 1 {
		t.Fatalf("ShowCancel(false) 点击确认后计数 confirmed=%d canceled=%d opens=%d closes=%d",
			log.confirmed, log.canceled, log.opens, log.closes)
	}

	// 键盘 Enter / Space 仍可聚焦并激活确认按钮各一次。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		uiuxPopconfirmPropsOpen(t, tt)
		if err := tt.Focus(uiuxPopconfirmOK); err != nil {
			t.Fatalf("ShowCancel(false) 聚焦确认按钮失败: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmOK) {
			t.Fatalf("ShowCancel(false) 确认按钮应可聚焦（%v 前）", key)
		}
		tt.Key(0, key)
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatalf("ShowCancel(false) 按 %v 后应确认并关闭", key)
		}
	}
	if log.confirmed != 3 || log.canceled != 0 {
		t.Errorf("ShowCancel(false) 指针+Enter+Space 后 confirmed=%d canceled=%d, want 3/0",
			log.confirmed, log.canceled)
	}
	want := []string{
		"open", "confirm", "close",
		"open", "confirm", "close",
		"open", "confirm", "close",
	}
	log.expect(t, want...)

	// Esc 仍只关闭，不触发确认/取消。
	uiuxPopconfirmPropsOpen(t, tt)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if uiuxPopconfirmShown(tt) {
		t.Fatal("ShowCancel(false) 按 Esc 应关闭")
	}
	want = append(want, "open", "close")
	log.expect(t, want...)
	if log.confirmed != 3 || log.canceled != 0 {
		t.Errorf("ShowCancel(false) 关闭路径不应触发确认/取消：confirmed=%d canceled=%d",
			log.confirmed, log.canceled)
	}
}

// TestUIUXPopconfirmPropsIcon：ShowIcon(false) 隐藏整个图标槽并回收 14px 槽 +
// 8px 间距（标题/正文左移 22px、按钮不动）；自定义 SVG 用原 14px 槽、主题
// warning 色绘制且不改变标题几何；空串/无效 SVG 回落默认；ShowIcon(false)
// 与 PopconfirmIcon 同用时图标忽略、不出现「?」占位；Dark 下自定义图标取
// Dark().Warning。
func TestUIUXPopconfirmPropsIcon(t *testing.T) {
	base, _ := uiuxPopconfirmPropsTT(t, nil, nil)
	uiuxPopconfirmPropsOpen(t, base)
	baseImg := uiuxPopconfirmPropsCopy(base)
	baseTitle, _ := base.Find(uiuxPopconfirmTitle)
	baseMsg, _ := base.Find(uiuxPopconfirmMessage)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseCancel := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmCancel)
	baseInk := uiuxPopconfirmPropsGlyphInk(base, baseTitle, ant.Light().Warning)
	if baseInk.count == 0 || baseInk.width() > 15 || baseInk.height() > 15 {
		t.Fatalf("默认 warning 图标墨迹异常: %+v", baseInk)
	}
	base.Close()

	t.Run("hideIconReclaimsSlot", func(t *testing.T) {
		tt, _ := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmShowIcon(false))
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		title, _ := tt.Find(uiuxPopconfirmTitle)
		msg, _ := tt.Find(uiuxPopconfirmMessage)
		shift := baseTitle.X - title.X
		if fbuxAbs(shift-22) > 0.5 {
			t.Errorf("ShowIcon(false) 标题应左移 14px 图标 + 8px 间距 = 22px，实际 %.2f（title %.2f→%.2f）",
				shift, baseTitle.X, title.X)
		}
		if fbuxAbs(title.X-msg.X) > 0.5 {
			t.Errorf("ShowIcon(false) 标题/正文仍应左对齐：title.x=%.1f msg.x=%.1f", title.X, msg.X)
		}
		if fbuxAbs(title.Y-baseTitle.Y) > 0.5 || fbuxAbs(msg.Y-baseMsg.Y) > 0.5 {
			t.Errorf("ShowIcon(false) 不应改变标题/正文纵向位置：title %.1f→%.1f msg %.1f→%.1f",
				baseTitle.Y, title.Y, baseMsg.Y, msg.Y)
		}
		if ink := uiuxPopconfirmPropsGlyphInk(tt, title, ant.Light().Warning); ink.count != 0 {
			t.Errorf("ShowIcon(false) 原图标槽不应残留 warning 像素：%+v", ink)
		}
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		cancel := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmCancel)
		if ok.Bounds != baseOK.Bounds || cancel.Bounds != baseCancel.Bounds {
			t.Errorf("ShowIcon(false) 不应改变按钮位置：ok %+v→%+v cancel %+v→%+v",
				baseOK.Bounds, ok.Bounds, baseCancel.Bounds, cancel.Bounds)
		}
		if tt.HasText("?") {
			t.Error("ShowIcon(false) 不应出现无效 SVG 的「?」占位")
		}
		img := uiuxPopconfirmPropsCopy(tt)
		if bytes.Equal(img, baseImg) {
			t.Error("ShowIcon(false) 画面应与默认（有图标）不同")
		}
		if got := uiuxPopconfirmPropsButtonCount(tt); got != 3 {
			t.Errorf("ShowIcon(false) 按钮数=%d, want 3", got)
		}
	})

	t.Run("customIconKeepsSlotAndWarningStyle", func(t *testing.T) {
		tt, _ := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmIcon(ant.QuestionCircle))
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		title, _ := tt.Find(uiuxPopconfirmTitle)
		msg, _ := tt.Find(uiuxPopconfirmMessage)
		if !uiuxPopconfirmPropsRectNear(title, baseTitle, 0.5) ||
			!uiuxPopconfirmPropsRectNear(msg, baseMsg, 0.5) {
			t.Errorf("PopconfirmIcon 自定义图标应保留 14px 槽与标题几何：title=%+v default=%+v msg=%+v default=%+v",
				title, baseTitle, msg, baseMsg)
		}
		ink := uiuxPopconfirmPropsGlyphInk(tt, title, ant.Light().Warning)
		if ink.count == 0 {
			t.Error("PopconfirmIcon(QuestionCircle) 应以主题 Warning 色绘制")
		}
		if ink.width() > baseInk.width()+1 || ink.height() > baseInk.height()+1 {
			t.Errorf("自定义图标应落在 14px 槽内：ink=%+v default=%+v", ink, baseInk)
		}
		if ink.count > 0 && (ink.x0 < baseInk.x0 || ink.x1 > baseInk.x1 ||
			ink.y0 < baseInk.y0 || ink.y1 > baseInk.y1) {
			t.Errorf("自定义图标墨迹应位于默认图标槽内：custom=%+v default=%+v", ink, baseInk)
		}
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		if ok.Bounds != baseOK.Bounds {
			t.Errorf("PopconfirmIcon 不应改变确认按钮位置：%+v vs %+v", ok.Bounds, baseOK.Bounds)
		}
		if bytes.Equal(uiuxPopconfirmPropsCopy(tt), baseImg) {
			t.Error("PopconfirmIcon(QuestionCircle) 应与默认实心警告图标视觉不同")
		}
	})

	t.Run("emptyInvalidFallbackToDefault", func(t *testing.T) {
		for _, svg := range []string{"", "not an svg", "<svg><broken"} {
			tt, _ := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmIcon(svg))
			uiuxPopconfirmPropsOpen(t, tt)
			got := uiuxPopconfirmPropsCopy(tt)
			if !bytes.Equal(got, baseImg) {
				t.Errorf("PopconfirmIcon(%q) 应回落默认 warning 图标并与默认逐字节一致", svg)
			}
			if tt.HasText("?") {
				t.Errorf("PopconfirmIcon(%q) 不应出现「?」占位", svg)
			}
			tt.Close()
		}
	})

	t.Run("hiddenIconIgnoresCustom", func(t *testing.T) {
		hidden, _ := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmShowIcon(false))
		uiuxPopconfirmPropsOpen(t, hidden)
		hiddenImg := uiuxPopconfirmPropsCopy(hidden)
		hidden.Close()

		tt, _ := uiuxPopconfirmPropsTT(t, nil, nil,
			ant.PopconfirmShowIcon(false), ant.PopconfirmIcon(ant.QuestionCircle))
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		title, _ := tt.Find(uiuxPopconfirmTitle)
		if ink := uiuxPopconfirmPropsGlyphInk(tt, title, ant.Light().Warning); ink.count != 0 {
			t.Errorf("ShowIcon(false) + 自定义图标仍应隐藏图标：%+v", ink)
		}
		if got := uiuxPopconfirmPropsCopy(tt); !bytes.Equal(got, hiddenImg) {
			t.Error("ShowIcon(false) + PopconfirmIcon 应与单独 ShowIcon(false) 逐字节一致")
		}
	})

	t.Run("darkUsesDarkWarning", func(t *testing.T) {
		tt, _ := uiuxPopconfirmPropsTT(t, ant.Dark(), nil, ant.PopconfirmIcon(ant.QuestionCircle))
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		title, _ := tt.Find(uiuxPopconfirmTitle)
		if ink := uiuxPopconfirmPropsGlyphInk(tt, title, ant.Dark().Warning); ink.count == 0 {
			t.Error("Dark 主题下 PopconfirmIcon 应使用 Dark().Warning 色")
		}
	})
}

// TestUIUXPopconfirmPropsDisabled：PopconfirmDisabled(true) 只拦截确认气泡
// 开合，不把触发器变成 MyGo 禁用：触发器无 Disabled/置灰、初始整图与启用态
// 逐字节一致、仍可聚焦；自带 OnClick 在指针点击/按下释放/Enter/Space 下照常
// 各执行一次；点击/键盘/OnTriggerClick/hover 300ms 均不打开、不触发 Popconfirm
// 回调、无 timer。OnTriggerClick 的本地扩展回调禁用时仍执行但不切换开合。
func TestUIUXPopconfirmPropsDisabled(t *testing.T) {
	// 启用对照：同一触发器（自带 OnClick）默认仍可打开并触发自身 OnClick。
	enabled, enabledLog := uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
		return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() {}))
	})
	enabledImg := uiuxPopconfirmPropsCopy(enabled)
	enabledShot := uiuxPopconfirmPropsImage(enabled)
	enabledInfo := uiuxPopconfirmPropsButton(t, enabled, uiuxPopconfirmAnchor)
	if enabledInfo.Disabled || !enabledInfo.Focusable {
		t.Fatalf("默认触发器应非 Disabled 且可聚焦: %+v", enabledInfo)
	}
	uiuxPopconfirmPropsOpen(t, enabled)
	enabledLog.expect(t, "open")
	enabled.Close()

	inline := 0
	disabled, log := uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
		return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { inline++ }))
	},
		ant.PopconfirmDisabled(true),
		ant.PopconfirmHover(),
	)
	defer disabled.Close()
	info := uiuxPopconfirmPropsButton(t, disabled, uiuxPopconfirmAnchor)
	if info.Disabled {
		t.Errorf("PopconfirmDisabled(true) 不应把触发器读屏为 Disabled: %+v", info)
	}
	if !info.Focusable {
		t.Errorf("PopconfirmDisabled(true) 触发器应仍可聚焦: %+v", info)
	}
	center := info.Bounds.Center()

	// 禁用初始画面：不置灰，与启用态整图逐字节一致；触发器 bounds 不变。
	if got := uiuxPopconfirmPropsCopy(disabled); !bytes.Equal(got, enabledImg) {
		t.Error("PopconfirmDisabled(true) 触发器应与启用态整图逐字节一致（不置灰）")
	}
	if diff := uiuxPopconfirmPropsRegionDiff(disabled.Image(), enabledShot, info.Bounds); diff != 0 {
		t.Errorf("禁用触发器区域平均通道差=%.2f，want 0（无置灰）", diff)
	}
	if info.Bounds != enabledInfo.Bounds {
		t.Errorf("禁用不应改变触发器 bounds：%+v vs %+v", info.Bounds, enabledInfo.Bounds)
	}

	// 悬停：不建 timer、不打开、不回调 OnOpenChange。
	disabled.MoveTo(center)
	if got := disabled.Timers(); got != 0 {
		t.Errorf("Disabled + Hover 悬停进入不应建 timer，Timers=%d", got)
	}
	disabled.Advance(300 * time.Millisecond)
	if uiuxPopconfirmShown(disabled) {
		t.Error("Disabled 时悬停 300ms 不应打开")
	}
	if got := disabled.Timers(); got != 0 {
		t.Errorf("Disabled 悬停后不应残留 timer，Timers=%d", got)
	}
	disabled.MoveTo(ui.Point{X: 8, Y: 8})

	// 指针点击：触发器自身 OnClick 执行一次；气泡不打开。
	wantInline := 0
	disabled.ClickAt(center)
	disabled.Frame()
	wantInline++
	if inline != wantInline {
		t.Errorf("Disabled 时指针点击后触发器 OnClick=%d，want %d", inline, wantInline)
	}
	if uiuxPopconfirmShown(disabled) {
		t.Error("Disabled 时点击锚点不应打开 Popconfirm")
	}
	// 指针按下/释放照常触发自身 OnClick 一次。
	disabled.PressButton(center, 0, 1)
	disabled.Frame()
	disabled.ReleaseButton(center, 0)
	disabled.Frame()
	wantInline++
	if inline != wantInline {
		t.Errorf("Disabled 时指针按下/释放后触发器 OnClick=%d，want %d", inline, wantInline)
	}
	if uiuxPopconfirmShown(disabled) {
		t.Error("Disabled 时指针按下/释放不应打开 Popconfirm")
	}

	// 可聚焦；Enter/Space 各执行自身 OnClick 一次，气泡不打开。
	if err := disabled.Focus(uiuxPopconfirmAnchor); err != nil {
		t.Fatalf("Disabled 触发器应可聚焦: %v", err)
	}
	disabled.Frame()
	if !disabled.Focused(uiuxPopconfirmAnchor) {
		t.Error("Disabled 触发器应取得焦点")
	}
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		disabled.Key(0, key)
		disabled.Frame()
		wantInline++
		if inline != wantInline {
			t.Errorf("Disabled 时按 %v 后触发器 OnClick=%d，want %d", key, inline, wantInline)
		}
		if uiuxPopconfirmShown(disabled) {
			t.Errorf("Disabled 时按 %v 不应打开", key)
		}
	}
	// 按名称点击同样只执行触发器 OnClick，不打开气泡。
	if err := disabled.Click(uiuxPopconfirmAnchor); err == nil {
		disabled.Frame()
		wantInline++
		if inline != wantInline {
			t.Errorf("Disabled 时 Click(name) 后触发器 OnClick=%d，want %d", inline, wantInline)
		}
	}
	if uiuxPopconfirmShown(disabled) {
		t.Error("Disabled 时 Click(name) 不应打开 Popconfirm")
	}

	// 关闭态下按 Esc、点外部：不异常也不产生幽灵回调。
	disabled.Key(0, ui.KeyEscape)
	disabled.Frame()
	disabled.ClickAt(ui.Point{X: 8, Y: 8})
	disabled.Frame()

	if uiuxPopconfirmShown(disabled) {
		t.Fatal("Disabled 下任何路径都不应显示 Popconfirm")
	}
	log.expect(t)
	if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
		t.Fatalf("Disabled 下不应触发 Popconfirm 回调：opens=%d closes=%d confirmed=%d canceled=%d",
			log.opens, log.closes, log.confirmed, log.canceled)
	}
	if got := disabled.Timers(); got != 0 {
		t.Errorf("Disabled 下不应残留 timer，Timers=%d", got)
	}

	t.Run("onTriggerClickPath", func(t *testing.T) {
		triggered, replacedInline := 0, 0
		tt, log := uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
			return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() { replacedInline++ }))
		},
			ant.PopconfirmDisabled(true),
			ant.PopconfirmHover(),
			ant.PopconfirmOnTriggerClick(func() { triggered++ }),
		)
		defer tt.Close()
		info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmAnchor)
		if info.Disabled || !info.Focusable {
			t.Errorf("Disabled+OnTriggerClick 触发器应非禁用且可聚焦: %+v", info)
		}
		center := info.Bounds.Center()

		tt.MoveTo(center)
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled+OnTriggerClick+Hover 悬停不应建 timer，Timers=%d", got)
		}
		tt.Advance(300 * time.Millisecond)
		if uiuxPopconfirmShown(tt) {
			t.Error("Disabled+OnTriggerClick 悬停不应打开")
		}
		tt.MoveTo(ui.Point{X: 8, Y: 8})

		// 点击、指针按下/释放、Enter/Space 都不得打开；OnTriggerClick 的
		// 本地扩展回调仍各执行一次（替换 trigger 自带 OnClick 的约定不变）。
		tt.ClickAt(center)
		tt.Frame()
		tt.PressButton(center, 0, 1)
		tt.Frame()
		tt.ReleaseButton(center, 0)
		tt.Frame()
		if err := tt.Focus(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("Disabled+OnTriggerClick 触发器应可聚焦: %v", err)
		}
		tt.Frame()
		if !tt.Focused(uiuxPopconfirmAnchor) {
			t.Error("Disabled+OnTriggerClick 触发器应取得焦点")
		}
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.Key(0, key)
			tt.Frame()
		}
		// 重复键过滤规则不因禁用而改变：按住 Enter/Space 的自动重复不再
		// 调用 OnTriggerClick 回调，也不会打开气泡。
		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			tt.KeyRepeat(0, key)
			tt.Frame()
		}
		if uiuxPopconfirmShown(tt) {
			t.Fatal("Disabled+OnTriggerClick 下任何路径都不应打开")
		}
		log.expect(t)
		if log.opens != 0 || log.closes != 0 || log.confirmed != 0 || log.canceled != 0 {
			t.Fatalf("Disabled+OnTriggerClick 不应回调开合/确认/取消: %+v", log)
		}
		if triggered != 4 || replacedInline != 0 {
			t.Errorf("Disabled+OnTriggerClick 回调=%d、被替换的触发器 OnClick=%d，want 4/0",
				triggered, replacedInline)
		}
		if got := tt.Timers(); got != 0 {
			t.Errorf("Disabled+OnTriggerClick 后不应残留 timer，Timers=%d", got)
		}
	})
}

// TestUIUXPopconfirmPropsOkType：PopconfirmOkType 复用 ButtonVariantKind 映射
// 上游 okType（VariantSolid/零值→primary、VariantOutlined→default、
// VariantDashed→dashed、VariantText→text、VariantLink→link、VariantFilled/
// 未知值→primary）。各类型角色/尺寸/点击确认一次/回调顺序不变；默认主色与
// 显式 primary 逐字节一致；Danger 默认仍红，Danger+primary 两序一致，Danger+
// 其它类型按该类型红色绘制（red outlined / red text）且两序一致。
func TestUIUXPopconfirmPropsOkType(t *testing.T) {
	base, _ := uiuxPopconfirmPropsTT(t, nil, nil)
	uiuxPopconfirmPropsOpen(t, base)
	baseImg := uiuxPopconfirmPropsCopy(base)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	baseRGB := base.Image().RGBAAt(int(baseOK.Bounds.X+4), int(baseOK.Bounds.Y+baseOK.Bounds.H/2))
	base.Close()
	if got := baseOK.Bounds; got.W <= 0 || got.H <= 0 {
		t.Fatalf("默认确认按钮 bounds 异常: %+v", got)
	}

	t.Run("defaultsAndFallbacksEqualPrimary", func(t *testing.T) {
		if !fbuxNearRGB(baseRGB.R, baseRGB.G, baseRGB.B, ant.Light().Primary, 12) {
			t.Errorf("默认确认按钮应为 Primary 主色实底，采样=(%d,%d,%d)", baseRGB.R, baseRGB.G, baseRGB.B)
		}
		for _, tc := range []struct {
			name string
			opts []ant.PopconfirmOption
		}{
			{"solid", []ant.PopconfirmOption{ant.PopconfirmOkType(ant.VariantSolid)}},
			{"zero", []ant.PopconfirmOption{ant.PopconfirmOkType("")}},
			{"filledFallback", []ant.PopconfirmOption{ant.PopconfirmOkType(ant.VariantFilled)}},
			{"unknownFallback", []ant.PopconfirmOption{ant.PopconfirmOkType(ant.ButtonVariantKind("bogus"))}},
		} {
			tt, _ := uiuxPopconfirmPropsTT(t, nil, nil, tc.opts...)
			uiuxPopconfirmPropsOpen(t, tt)
			got := uiuxPopconfirmPropsCopy(tt)
			if !bytes.Equal(got, baseImg) {
				t.Errorf("PopconfirmOkType(%s) 应与默认 primary 逐字节一致", tc.name)
			}
			if info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK); info.Bounds != baseOK.Bounds {
				t.Errorf("PopconfirmOkType(%s) 确认按钮 bounds=%+v 默认=%+v", tc.name, info.Bounds, baseOK.Bounds)
			}
			tt.Close()
		}
	})

	images := map[string][]byte{"primary": baseImg}
	for _, tc := range []struct {
		name string
		kind ant.ButtonVariantKind
	}{
		{"outlined", ant.VariantOutlined},
		{"dashed", ant.VariantDashed},
		{"text", ant.VariantText},
		{"link", ant.VariantLink},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, log := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmOkType(tc.kind))
			defer tt.Close()
			uiuxPopconfirmPropsOpen(t, tt)
			img := tt.Image()
			images[tc.name] = uiuxPopconfirmPropsCopy(tt)
			info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
			b := info.Bounds
			if b.W <= 0 || b.H <= 0 || info.Role != ui.RoleButton || info.Name != uiuxPopconfirmOK {
				t.Fatalf("PopconfirmOkType(%s) 确认按钮语义异常: %+v", tc.name, info)
			}
			if !info.Focusable || info.Disabled {
				t.Errorf("PopconfirmOkType(%s) 确认按钮应可聚焦且非禁用: %+v", tc.name, info)
			}
			interior := img.RGBAAt(int(b.X+4), int(b.Y+b.H/2))
			if !fbuxNearRGB(interior.R, interior.G, interior.B, ant.Light().BgContainer, 6) {
				t.Errorf("PopconfirmOkType(%s) 按钮内部应为容器/透明底，采样=(%d,%d,%d)",
					tc.name, interior.R, interior.G, interior.B)
			}
			topBorder := img.RGBAAt(int(b.X+b.W/2), int(b.Y)+1)
			bordered := !fbuxNearRGB(topBorder.R, topBorder.G, topBorder.B, ant.Light().BgContainer, 6)
			switch tc.name {
			case "outlined", "dashed":
				if !bordered {
					t.Errorf("PopconfirmOkType(%s) 应有顶边描边，采样=(%d,%d,%d)",
						tc.name, topBorder.R, topBorder.G, topBorder.B)
				}
			case "text", "link":
				if bordered {
					t.Errorf("PopconfirmOkType(%s) 不应有描边，顶边采样=(%d,%d,%d)",
						tc.name, topBorder.R, topBorder.G, topBorder.B)
				}
			}
			textRect, _ := tt.Find(uiuxPopconfirmOK)
			if tc.name == "link" {
				if n := uiuxPopconfirmPropsColorCount(img, textRect, ant.Light().Primary, 35); n == 0 {
					t.Error("PopconfirmOkType(VariantLink) 文字应为 Primary 链接色")
				}
			} else {
				if n := uiuxPopconfirmPropsColorCount(img, textRect, ant.Light().Primary, 35); n != 0 {
					t.Errorf("PopconfirmOkType(%s) 文字不应是 Primary 色，匹配像素=%d", tc.name, n)
				}
			}
			if !slices.Equal(log.events, []string{"open"}) {
				t.Fatalf("PopconfirmOkType(%s) 打开回调=%v, want [open]", tc.name, log.events)
			}
			tt.ClickAt(b.Center())
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Errorf("PopconfirmOkType(%s) 点击确认后应关闭", tc.name)
			}
			log.expect(t, "open", "confirm", "close")
			if log.confirmed != 1 || log.canceled != 0 {
				t.Errorf("PopconfirmOkType(%s) 点击后 confirmed=%d canceled=%d, want 1/0",
					tc.name, log.confirmed, log.canceled)
			}
		})
	}

	for _, pair := range [][2]string{
		{"primary", "outlined"}, {"primary", "dashed"}, {"primary", "text"}, {"primary", "link"},
		{"outlined", "dashed"}, {"outlined", "text"}, {"outlined", "link"},
		{"dashed", "text"}, {"dashed", "link"}, {"text", "link"},
	} {
		if bytes.Equal(images[pair[0]], images[pair[1]]) {
			t.Errorf("PopconfirmOkType(%s) 与 (%s) 画面不应相同", pair[0], pair[1])
		}
	}

	t.Run("dangerStaysRedPrimaryAndOrderIndependent", func(t *testing.T) {
		danger, dangerLog := uiuxPopconfirmPropsTT(t, nil, nil, ant.PopconfirmDanger())
		defer danger.Close()
		uiuxPopconfirmPropsOpen(t, danger)
		img := danger.Image()
		dInfo := uiuxPopconfirmPropsButton(t, danger, uiuxPopconfirmOK)
		db := dInfo.Bounds
		interior := img.RGBAAt(int(db.X+4), int(db.Y+db.H/2))
		if !fbuxNearRGB(interior.R, interior.G, interior.B, ant.Light().Error, 12) {
			t.Errorf("PopconfirmDanger 确认按钮仍应为红色实底，采样=(%d,%d,%d)", interior.R, interior.G, interior.B)
		}
		// 显式 primary + Danger 两种顺序均与既有 Danger 逐字节一致。
		for _, opts := range [][]ant.PopconfirmOption{
			{ant.PopconfirmDanger(), ant.PopconfirmOkType(ant.VariantSolid)},
			{ant.PopconfirmOkType(ant.VariantSolid), ant.PopconfirmDanger()},
		} {
			tt, _ := uiuxPopconfirmPropsTT(t, nil, nil, opts...)
			uiuxPopconfirmPropsOpen(t, tt)
			if got := uiuxPopconfirmPropsCopy(tt); !bytes.Equal(got, uiuxPopconfirmPropsCopy(danger)) {
				t.Error("Danger + primary 的两种选项顺序应与既有 Danger 逐字节一致")
			}
			tt.Close()
		}
		// 默认 Danger 点击仍只确认一次并按既有顺序关闭。
		danger.ClickAt(db.Center())
		danger.Frame()
		dangerLog.expect(t, "open", "confirm", "close")
		if dangerLog.confirmed != 1 {
			t.Errorf("Danger 点击确认次数=%d, want 1", dangerLog.confirmed)
		}
	})

	t.Run("dangerWithOtherTypesUsesDangerColor", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			kind ant.ButtonVariantKind
		}{
			{"outlined", ant.VariantOutlined},
			{"dashed", ant.VariantDashed},
			{"text", ant.VariantText},
			{"link", ant.VariantLink},
		} {
			tt, log := uiuxPopconfirmPropsTT(t, nil, nil,
				ant.PopconfirmDanger(), ant.PopconfirmOkType(tc.kind))
			uiuxPopconfirmPropsOpen(t, tt)
			img := tt.Image()
			info := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
			b := info.Bounds
			textRect, _ := tt.Find(uiuxPopconfirmOK)
			if tc.kind == ant.VariantOutlined || tc.kind == ant.VariantDashed {
				interior := img.RGBAAt(int(b.X+4), int(b.Y+b.H/2))
				if !fbuxNearRGB(interior.R, interior.G, interior.B, ant.Light().BgContainer, 6) {
					t.Errorf("Danger+%s 应为非实底描边按钮，内部采样=(%d,%d,%d)",
						tc.name, interior.R, interior.G, interior.B)
				}
			}
			if n := uiuxPopconfirmPropsColorCount(img, textRect, ant.Light().Error, 35); n == 0 &&
				uiuxPopconfirmPropsColorCount(img, b, ant.Light().Error, 12) <= 20 {
				t.Errorf("Danger+%s 应以危险红绘制文字/描边（textError=%d boundsError=%d）",
					tc.name, n, uiuxPopconfirmPropsColorCount(img, b, ant.Light().Error, 12))
			}
			// 选项顺序无关：先 Danger 后 OkType 与反向设置的画面逐字节一致。
			rev, _ := uiuxPopconfirmPropsTT(t, nil, nil,
				ant.PopconfirmOkType(tc.kind), ant.PopconfirmDanger())
			uiuxPopconfirmPropsOpen(t, rev)
			if !bytes.Equal(uiuxPopconfirmPropsCopy(rev), uiuxPopconfirmPropsCopy(tt)) {
				t.Errorf("Danger + %s 的选项顺序应无关", tc.name)
			}
			rev.Close()
			before := len(log.events)
			tt.ClickAt(b.Center())
			tt.Frame()
			if uiuxPopconfirmShown(tt) {
				t.Errorf("Danger+%s 点击确认后应关闭", tc.name)
			}
			if got := log.events[before:]; !slices.Equal(got, []string{"confirm", "close"}) {
				t.Errorf("Danger+%s 点击回调顺序=%v, want [confirm close]", tc.name, got)
			}
			if log.confirmed != 1 {
				t.Errorf("Danger+%s 点击后 confirmed=%d, want 1", tc.name, log.confirmed)
			}
			tt.Close()
		}
	})
}

// TestUIUXPopconfirmPropsCombinations：无取消 + 无图标组合仍右对齐确认按钮、
// 标题回收 22px 图标槽、无溢出且可确认一次；多选设置顺序无关；无取消 + 无图标 +
// Disabled 组合可构建、不 panic、不打开；320×260 窄宽下所有文字/按钮留在窗内。
func TestUIUXPopconfirmPropsCombinations(t *testing.T) {
	base, _ := uiuxPopconfirmPropsTT(t, nil, nil)
	uiuxPopconfirmPropsOpen(t, base)
	baseTitle, _ := base.Find(uiuxPopconfirmTitle)
	baseOK := uiuxPopconfirmPropsButton(t, base, uiuxPopconfirmOK)
	base.Close()

	t.Run("noCancelNoIcon", func(t *testing.T) {
		tt, log := uiuxPopconfirmPropsTT(t, nil, nil,
			ant.PopconfirmShowCancel(false), ant.PopconfirmShowIcon(false))
		defer tt.Close()
		uiuxPopconfirmPropsOpen(t, tt)
		title, _ := tt.Find(uiuxPopconfirmTitle)
		msg, _ := tt.Find(uiuxPopconfirmMessage)
		if shift := baseTitle.X - title.X; fbuxAbs(shift-22) > 0.5 {
			t.Errorf("无取消+无图标标题应左移 22px，实际 %.2f", shift)
		}
		if tt.HasText(uiuxPopconfirmCancel) {
			t.Error("无取消+无图标不应渲染取消按钮")
		}
		if ink := uiuxPopconfirmPropsGlyphInk(tt, title, ant.Light().Warning); ink.count != 0 {
			t.Errorf("无取消+无图标不应残留 warning 图标: %+v", ink)
		}
		ok := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		if ok.Bounds != baseOK.Bounds {
			t.Errorf("无取消+无图标确认按钮 bounds=%+v，默认=%+v", ok.Bounds, baseOK.Bounds)
		}
		for _, r := range []ui.Rect{title, msg, ok.Bounds} {
			if r.X < 0 || r.Y < 0 || r.X+r.W > 480 || r.Y+r.H > 300 {
				t.Errorf("无取消+无图标布局越出 480×300 窗口: %+v", r)
			}
		}
		tt.ClickAt(ok.Bounds.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) {
			t.Fatal("无取消+无图标点击确认后应关闭")
		}
		log.expect(t, "open", "confirm", "close")
		if log.confirmed != 1 || log.canceled != 0 {
			t.Errorf("无取消+无图标 confirmed=%d canceled=%d, want 1/0", log.confirmed, log.canceled)
		}
	})

	t.Run("optionOrderIndependent", func(t *testing.T) {
		aOpts := []ant.PopconfirmOption{
			ant.PopconfirmShowCancel(false),
			ant.PopconfirmShowIcon(false),
			ant.PopconfirmIcon(ant.QuestionCircle),
			ant.PopconfirmOkType(ant.VariantDashed),
			ant.PopconfirmDanger(),
		}
		bOpts := make([]ant.PopconfirmOption, len(aOpts))
		for i := range aOpts {
			bOpts[len(aOpts)-1-i] = aOpts[i]
		}
		a, aLog := uiuxPopconfirmPropsTT(t, nil, nil, aOpts...)
		defer a.Close()
		uiuxPopconfirmPropsOpen(t, a)
		b, bLog := uiuxPopconfirmPropsTT(t, nil, nil, bOpts...)
		defer b.Close()
		uiuxPopconfirmPropsOpen(t, b)
		if !bytes.Equal(uiuxPopconfirmPropsCopy(a), uiuxPopconfirmPropsCopy(b)) {
			t.Error("ShowCancel/ShowIcon/Icon/OkType/Danger 反向设置顺序后画面应逐字节一致")
		}
		aTitle, _ := a.Find(uiuxPopconfirmTitle)
		bTitle, _ := b.Find(uiuxPopconfirmTitle)
		if !uiuxPopconfirmPropsRectNear(aTitle, bTitle, 0.01) {
			t.Errorf("选项顺序无关：标题几何 %+v vs %+v", aTitle, bTitle)
		}
		for _, pair := range []struct {
			tt  *ui.Tester
			log *uiuxPopconfirmCallbackLog
		}{{a, aLog}, {b, bLog}} {
			ok := uiuxPopconfirmPropsButton(t, pair.tt, uiuxPopconfirmOK)
			pair.tt.ClickAt(ok.Bounds.Center())
			pair.tt.Frame()
			if uiuxPopconfirmShown(pair.tt) {
				t.Error("反向选项顺序的确认按钮点击后应关闭")
			}
			pair.log.expect(t, "open", "confirm", "close")
			if pair.log.confirmed != 1 {
				t.Errorf("反向选项顺序的确认次数=%d, want 1", pair.log.confirmed)
			}
		}
	})

	t.Run("disabledCombinationNoPanic", func(t *testing.T) {
		mk := func(opts ...ant.PopconfirmOption) (*ui.Tester, *uiuxPopconfirmCallbackLog) {
			return uiuxPopconfirmPropsTT(t, nil, func() ui.Element {
				return ant.Button(uiuxPopconfirmAnchor, ant.OnClick(func() {}))
			}, opts...)
		}
		a, aLog := mk(ant.PopconfirmDisabled(true), ant.PopconfirmShowCancel(false), ant.PopconfirmShowIcon(false))
		defer a.Close()
		b, bLog := mk(ant.PopconfirmShowIcon(false), ant.PopconfirmShowCancel(false), ant.PopconfirmDisabled(true))
		defer b.Close()
		if !bytes.Equal(uiuxPopconfirmPropsCopy(a), uiuxPopconfirmPropsCopy(b)) {
			t.Error("Disabled+无取消+无图标 反向顺序关闭态画面应一致")
		}
		for _, pair := range []struct {
			tt  *ui.Tester
			log *uiuxPopconfirmCallbackLog
		}{{a, aLog}, {b, bLog}} {
			info := uiuxPopconfirmPropsButton(t, pair.tt, uiuxPopconfirmAnchor)
			pair.tt.ClickAt(info.Bounds.Center())
			pair.tt.Frame()
			pair.tt.Key(0, ui.KeyEnter)
			pair.tt.Frame()
			if uiuxPopconfirmShown(pair.tt) {
				t.Error("Disabled+无取消+无图标 仍可点击/Enter 打开")
			}
			pair.log.expect(t)
			if pair.log.opens != 0 || pair.log.confirmed != 0 || pair.log.canceled != 0 {
				t.Errorf("Disabled 组合不应回调：%+v", pair.log)
			}
		}
	})

	t.Run("narrowWindowNoOverflow", func(t *testing.T) {
		confirmed := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(12)).Children(func() {
				ant.Popconfirm("删除后不可恢复", func() ui.Element {
					return ant.Button(uiuxPopconfirmAnchor)
				},
					ant.PopconfirmTitle(uiuxPopconfirmTitle),
					ant.PopconfirmOkText(uiuxPopconfirmOK),
					ant.PopconfirmCancelText(uiuxPopconfirmCancel),
					ant.PopconfirmShowCancel(false),
					ant.PopconfirmShowIcon(false),
					ant.PopconfirmOkType(ant.VariantText),
					ant.PopconfirmOnConfirm(func() { confirmed++ }),
				)
			})
		}, 320, 260)
		tt.SetLocale("zh-Hans")
		defer tt.Close()
		tt.Frame()
		tt.Frame()
		if err := tt.Click(uiuxPopconfirmAnchor); err != nil {
			t.Fatalf("窄宽点击锚点失败: %v", err)
		}
		fbuxSettle(tt, 400*time.Millisecond)
		if !uiuxPopconfirmShown(tt) {
			t.Fatal("窄宽下点击应打开 Popconfirm")
		}
		for _, name := range []string{uiuxPopconfirmTitle, uiuxPopconfirmMessage, uiuxPopconfirmOK} {
			r, ok := tt.Find(name)
			if !ok {
				t.Fatalf("窄宽下找不到 %q", name)
			}
			if r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > 320 || r.Y+r.H > 260 {
				t.Errorf("窄宽下 %q 布局越出 320×260 窗口: %+v", name, r)
			}
		}
		if tt.HasText(uiuxPopconfirmCancel) {
			t.Error("窄宽组合不应渲染取消按钮")
		}
		okInfo := uiuxPopconfirmPropsButton(t, tt, uiuxPopconfirmOK)
		b := okInfo.Bounds
		if b.W <= 0 || b.H <= 0 || b.X < 0 || b.Y < 0 || b.X+b.W > 320 || b.Y+b.H > 260 {
			t.Errorf("窄宽下确认按钮越出窗口: %+v", b)
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && (a.Bounds.X < 0 || a.Bounds.Y < 0 ||
				a.Bounds.X+a.Bounds.W > 320 || a.Bounds.Y+a.Bounds.H > 260) {
				t.Errorf("窄宽下按钮越出窗口: %q %+v", a.Name, a.Bounds)
			}
		}
		tt.ClickAt(b.Center())
		tt.Frame()
		if uiuxPopconfirmShown(tt) || confirmed != 1 {
			t.Fatalf("窄宽下确认后 shown=%v confirmed=%d, want false/1",
				uiuxPopconfirmShown(tt), confirmed)
		}
	})
}

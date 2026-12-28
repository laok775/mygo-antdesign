package antmobile

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Round 257 移动端视觉抽查（.audit/r257/audit-mobile-visual.md）的三项回归：
// Dialog 长正文 70vh 限高 + 正文滚动、Checkbox checked+indeterminate 混合态
// 外框保持 Light、Toast 长内容 70% 限高 + 滚动。均用 Tester 几何/像素断言。

const round257LongCopy = "这是一段较长的协议说明文字，用于验证对话框在内容超过可视区域时的表现。"

func round257Copy(img *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(img.Bounds())
	copy(dst.Pix, img.Pix)
	return dst
}

// round257SettleToast 推进 Toast 的 spring 入场直到稳定。
func round257SettleToast(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	for waited := 0; waited < 1500 && tt.Animating(); waited += 50 {
		tt.Advance(50 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("Toast 入场 spring 1.5s 内未稳定")
	}
}

func round257Near(got, want, tol float32) bool {
	d := got - want
	return d >= -tol && d <= tol
}

func round257Abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// round257RoleText 取 Toast 内层文字的可访问节点：Toast 根（RoleStatus）的
// Label 也等于标题，tt.Find 会先命中整张卡片，所以这里按 RoleText 找真正
// 的文本块（其 Bounds 会按滚动区裁剪，是可见文字区域的几何）。
func round257RoleText(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleText && a.Name == name {
			return a
		}
	}
	t.Fatalf("找不到文字 RoleText %q: %v", name, tt.Texts())
	return ui.AccessInfo{}
}

// round257BrightPixelsY 返回卡片内白色文字像素的最小/最大 y。
func round257BrightPixelsY(img *image.RGBA, x0, x1, y0, y1 int) (minY, maxY int) {
	minY, maxY = -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R > 170 && p.G > 170 && p.B > 170 {
				if minY < 0 {
					minY = y
				}
				maxY = y
				break
			}
		}
	}
	return minY, maxY
}

// round257DarkPixels 沿 x 列从窗口顶部/底部找第一/最后一个与底色不同的像素，
// 用于给深色 Toast 卡片的像素上下边界（圆角不影响中心列）。
func round257DarkPixels(img *image.RGBA, x int, bg color.RGBA) (top, bottom int) {
	top, bottom = -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		if img.RGBAAt(x, y) != bg {
			if top < 0 {
				top = y
			}
			bottom = y
		}
	}
	return top, bottom
}

func TestUIUXMobileRound257DialogLongContentBounds(t *testing.T) {
	long := strings.Repeat(round257LongCopy, 20)
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"390x500", 390, 500},
		{"390x844", 390, 844},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			confirmed := 0
			tt := ui.NewTester(func() {
				Apply(Light())
				Dialog(open, "用户协议",
					DialogContent(long),
					DialogOkText("同意"),
					DialogCancelText("拒绝"),
					DialogOnConfirm(func() { confirmed++ }),
				)
			}, tc.w, tc.h)
			tt.SetLocale("zh-Hans")
			defer tt.Close()
			tt.Frame()
			tt.Frame()

			body, ok := tt.AccessByRole(ui.RoleDialog, "用户协议")
			if !ok {
				t.Fatalf("长正文 Dialog 找不到 RoleDialog 根（读屏名应为标题）: %v", tt.Texts())
			}
			b := body.Bounds
			maxH := tc.h * 0.7
			t.Logf("Dialog %s body: X=%.2f Y=%.2f W=%.2f H=%.2f (70vh=%.2f)",
				tc.name, b.X, b.Y, b.W, b.H, maxH)
			if b.H > maxH+0.75 {
				t.Errorf("Dialog body 高度 %.2f 超过 70vh=%.2f", b.H, maxH)
			}
			if b.Y < -0.01 || b.Y+b.H > tc.h+0.01 {
				t.Errorf("Dialog body 越出窗口: Y=%.2f bottom=%.2f window=%.2f", b.Y, b.Y+b.H, tc.h)
			}
			// 底部两个按钮文字必须完整在窗口内，而非被窗口底边裁掉。
			for _, label := range []string{"拒绝", "同意"} {
				r, ok := tt.Find(label)
				if !ok {
					t.Fatalf("长正文 Dialog 缺少按钮 %q", label)
				}
				t.Logf("Dialog %s button %q: X=%.2f Y=%.2f W=%.2f H=%.2f", tc.name, label, r.X, r.Y, r.W, r.H)
				if r.W <= 0 || r.H <= 0 {
					t.Errorf("按钮 %q 无可见尺寸: %+v", label, r)
				}
				if r.Y < 0 || r.Y+r.H > tc.h {
					t.Errorf("按钮 %q 越出窗口: Y=%.2f bottom=%.2f window=%.2f", label, r.Y, r.Y+r.H, tc.h)
				}
				if r.Y+r.H > b.Y+b.H+0.01 {
					t.Errorf("按钮 %q 落在 body 底边之外: bottom=%.2f bodyBottom=%.2f", label, r.Y+r.H, b.Y+b.H)
				}
			}

			r0, ok := tt.Find(long)
			if !ok {
				t.Fatal("长正文文本应可定位")
			}
			t.Logf("Dialog %s text before scroll: Y=%.2f H=%.2f bottom=%.2f bodyBottom=%.2f",
				tc.name, r0.Y, r0.H, r0.Y+r0.H, b.Y+b.H)
			if r0.Y+r0.H <= b.Y+b.H {
				t.Fatalf("测试场景不成立：长正文未超出对话框可视区: text bottom=%.2f body bottom=%.2f", r0.Y+r0.H, b.Y+b.H)
			}
			before := round257Copy(tt.Image())

			// 在正文区正向滚动（dy>0 向下）直到文本位置不再变化。
			point := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			prevY := r0.Y
			var r ui.Rect
			for i := 0; i < 100; i++ {
				tt.Scroll(point, 0, 100)
				tt.Frame()
				r, ok = tt.Find(long)
				if !ok {
					t.Fatalf("滚动第 %d 步后长正文文本消失", i)
				}
				if r.Y == prevY {
					break
				}
				prevY = r.Y
			}
			t.Logf("Dialog %s text after scroll: Y=%.2f H=%.2f bottom=%.2f bodyBottom=%.2f",
				tc.name, r.Y, r.H, r.Y+r.H, b.Y+b.H)
			if r.Y >= r0.Y {
				t.Errorf("正向滚动后正文未上移：before Y=%.2f after Y=%.2f", r0.Y, r.Y)
			}
			if r.Y+r.H > b.Y+b.H+0.75 {
				t.Errorf("滚到底后正文末行仍超出对话框：text bottom=%.2f body bottom=%.2f", r.Y+r.H, b.Y+b.H)
			}
			if r.Y+r.H <= b.Y {
				t.Errorf("滚到底后正文完全不可见：text bottom=%.2f body top=%.2f", r.Y+r.H, b.Y)
			}
			okRect, _ := tt.Find("同意")
			if r.Y+r.H > okRect.Y+0.75 {
				t.Errorf("滚到底后正文末行与按钮重叠/被按钮遮住：text bottom=%.2f okText top=%.2f", r.Y+r.H, okRect.Y)
			}
			if bytes.Equal(before.Pix, tt.Image().Pix) {
				t.Error("滚动长正文后画面没有任何变化")
			}
			// 滚动后按钮仍固定可点，点击关闭并触发确认回调。
			if err := tt.Click("同意"); err != nil {
				t.Fatalf("滚动后底部「同意」按钮应仍可点击: %v", err)
			}
			tt.Frame()
			if confirmed != 1 || open.Get() {
				t.Errorf("点击同意后 confirmed=%d open=%v, want 1/false", confirmed, open.Get())
			}
		})
	}
}

func round257CheckboxBorder(img *image.RGBA, r ui.Rect) (border, inner color.RGBA) {
	// 22px 圆形图标：左中点是 1px 外圈；中心是半选主色实心圆。
	cy := int(r.Y + r.H/2)
	cx := int(r.X)
	bestSum := 1 << 30
	for y := cy - 1; y <= cy+1; y++ {
		for x := cx - 1; x <= cx+3; x++ {
			p := img.RGBAAt(x, y)
			sum := int(p.R) + int(p.G) + int(p.B)
			if sum < bestSum {
				bestSum = sum
				border = p
			}
		}
	}
	center := img.RGBAAt(cx+11, cy)
	return border, center
}

func TestUIUXMobileRound257DialogTallImageBounds(t *testing.T) {
	open := ui.NewSignal(true)
	confirmed := 0
	const marker = "图底标记"
	tt := ui.NewTester(func() {
		Apply(Light())
		Dialog(open, "图片协议",
			DialogContent("正文说明"),
			DialogImage(func() ui.Element {
				col := ui.Column().Style(
					s.Width(s.Fill), s.Height(600),
					s.Background(s.RGB(220, 40, 40)),
				).Role(ui.RoleImage).Label("长图")
				col.Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(560), s.Background(s.RGB(220, 40, 40)))
					ui.Text(marker).Style(s.TextColor(s.RGB(255, 255, 255)), s.FontSize(16))
				})
				return col
			}),
			DialogOkText("同意"),
			DialogCancelText("拒绝"),
			DialogOnConfirm(func() { confirmed++ }),
		)
	}, 390, 500)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	body, ok := tt.AccessByRole(ui.RoleDialog, "图片协议")
	if !ok {
		t.Fatalf("竖长图 Dialog 找不到 RoleDialog 根: %v", tt.Texts())
	}
	b := body.Bounds
	t.Logf("tall image dialog body: %+v (70vh=350)", b)
	if b.H > 350.75 {
		t.Errorf("竖长图 Dialog body 高度 %.2f 超过 70vh=350", b.H)
	}
	if b.Y < 0 || b.Y+b.H > 500.01 {
		t.Errorf("竖长图 Dialog body 越出窗口: %+v", b)
	}
	imgInfo, ok := tt.AccessByRole(ui.RoleImage, "长图")
	if !ok {
		t.Fatalf("竖长图 Dialog 找不到图片 RoleImage: %v", tt.Texts())
	}
	img := imgInfo.Bounds
	t.Logf("tall image visible bounds: %+v (40vh=200)", img)
	if img.H > 200.75 {
		t.Errorf("DialogImage 图片可视高度 %.2f 超过 40vh=200", img.H)
	}
	if img.H < 100 {
		t.Errorf("DialogImage 图片被压得过小: H=%.2f", img.H)
	}
	for _, label := range []string{"拒绝", "同意"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("竖长图 Dialog 缺少按钮 %q", label)
		}
		if r.W <= 0 || r.H <= 0 || r.Y < 0 || r.Y+r.H > 500 {
			t.Errorf("竖长图下按钮 %q 不可见/越出窗口: %+v", label, r)
		}
	}
	// 图片容器自身可滚动：图底标记初始在 40vh 可视区外，滚动后应完整进入图片区。
	m0, ok := tt.Find(marker)
	if !ok {
		t.Fatal("竖长图内标记不可定位")
	}
	t.Logf("tall image marker before scroll: Y=%.2f H=%.2f bottom=%.2f imageBottom=%.2f",
		m0.Y, m0.H, m0.Y+m0.H, img.Y+img.H)
	if m0.Y+m0.H <= img.Y+img.H {
		t.Fatalf("测试场景不成立：长图标记未超出 40vh 可视区: marker=%+v image=%+v", m0, img)
	}
	before := round257Copy(tt.Image())
	point := ui.Point{X: img.X + img.W/2, Y: img.Y + img.H/2}
	prevY := m0.Y
	var mr ui.Rect
	for i := 0; i < 60; i++ {
		tt.Scroll(point, 0, 100)
		tt.Frame()
		mr, ok = tt.Find(marker)
		if !ok {
			t.Fatalf("图片滚动第 %d 步后标记消失", i)
		}
		if mr.Y == prevY {
			break
		}
		prevY = mr.Y
	}
	t.Logf("tall image marker after scroll: Y=%.2f H=%.2f bottom=%.2f image=%.2f..%.2f",
		mr.Y, mr.H, mr.Y+mr.H, img.Y, img.Y+img.H)
	if mr.Y >= m0.Y {
		t.Errorf("滚动图片容器后标记未上移: before=%.2f after=%.2f", m0.Y, mr.Y)
	}
	if mr.Y < img.Y-0.01 || mr.Y+mr.H > img.Y+img.H+0.75 {
		t.Errorf("滚到底后图底标记仍未完整进入 40vh 图片区: marker=%+v image=%+v", mr, img)
	}
	if bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Error("滚动长图后画面没有任何变化")
	}
	// 图片滚动不应挤走底部按钮；按钮仍可点并关闭。
	if err := tt.Click("同意"); err != nil {
		t.Fatalf("竖长图滚动后「同意」按钮仍应可点: %v", err)
	}
	tt.Frame()
	if confirmed != 1 || open.Get() {
		t.Errorf("点击同意后 confirmed=%d open=%v, want 1/false", confirmed, open.Get())
	}
}

func TestUIUXMobileRound257CheckboxMixedBorder(t *testing.T) {
	tok := Light()
	tt := ui.NewTester(func() {
		Apply(tok)
		ui.Column().Style(s.Width(s.Fill), s.Padding(dip16), s.Gap(dip12)).Children(func() {
			Checkbox(ui.NewSignal(true), "同时选中半选", CheckboxIndeterminate(true))
			Checkbox(ui.NewSignal(false), "仅半选", CheckboxIndeterminate(true))
			Checkbox(ui.NewSignal(true), "仅选中")
			Checkbox(ui.NewSignal(false), "未选中")
		})
	}, 390, 220)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	tt.Frame()

	rectOf := func(label string) ui.Rect {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			t.Fatalf("找不到 Checkbox %q: %v", label, tt.Texts())
		}
		return info.Bounds
	}

	mixedRect := rectOf("同时选中半选")
	indOnlyRect := rectOf("仅半选")
	mixedBorder, mixedCenter := round257CheckboxBorder(tt.Image(), mixedRect)
	indBorder, indCenter := round257CheckboxBorder(tt.Image(), indOnlyRect)
	checkedRect := rectOf("仅选中")
	checkedBorder, _ := round257CheckboxBorder(tt.Image(), checkedRect)
	uncheckedRect := rectOf("未选中")
	uncheckedBorder, _ := round257CheckboxBorder(tt.Image(), uncheckedRect)
	t.Logf("mixed rect=%+v border=%v center=%v", mixedRect, mixedBorder, mixedCenter)
	t.Logf("ind-only rect=%+v border=%v center=%v", indOnlyRect, indBorder, indCenter)
	t.Logf("checked border=%v; unchecked border=%v", checkedBorder, uncheckedBorder)
	t.Logf("tokens: Light=%v Primary=%v Background=%v", tok.Light, tok.Primary, tok.Background)

	primaryBlue := func(p color.RGBA) bool { return int(p.B)-int(p.R) > 60 }
	// 旧实现：checked+indeterminate 时 ind 分支取 Primary 边框，左边框蓝。
	if primaryBlue(mixedBorder) {
		t.Errorf("checked+indeterminate 外框仍为主色: %v (want Light %v)", mixedBorder, tok.Light)
	}
	if mixedBorder != indBorder {
		t.Errorf("checked+indeterminate 外框像素 %v 应与 indeterminate-only 一致 %v", mixedBorder, indBorder)
	}
	// 边框像素受 1px 圆角抗锯齿影响会与 Light 相差 1（实测 205 vs 204）：
	// 允许 ±1 的通道误差，且必须与 indeterminate-only 完全相同。
	light := tok.Light
	if round257Abs(float32(int(mixedBorder.R)-int(light.R))) > 1 ||
		round257Abs(float32(int(mixedBorder.G)-int(light.G))) > 1 ||
		round257Abs(float32(int(mixedBorder.B)-int(light.B))) > 1 {
		t.Errorf("checked+indeterminate 外框应为 Light %v，实际 %v", tok.Light, mixedBorder)
	}
	// 半选内部实心圆仍为主色，背景仍为 Background。
	if !primaryBlue(mixedCenter) {
		t.Errorf("checked+indeterminate 内部半选圆应仍为主色: %v", mixedCenter)
	}
	if mixedCenter != indCenter {
		t.Errorf("混合态内部半选圆 %v 应与 indeterminate-only 一致 %v", mixedCenter, indCenter)
	}
	// 既有路径不回归：checked-only 主色底、indeterminate-only Light 外框。
	if !primaryBlue(checkedBorder) {
		t.Errorf("checked-only 外框应仍为 Primary: %v", checkedBorder)
	}
	if primaryBlue(indBorder) {
		t.Errorf("indeterminate-only 外框应仍为 Light: %v", indBorder)
	}
	// 禁用混合态保持 Light 外框 + FillContent 底（不因本次修复变化）。
	if mixedBorder.R < 150 {
		t.Errorf("混合态外框亮度异常: %v", mixedBorder)
	}
}

func TestUIUXMobileRound257ToastLongContentBounds(t *testing.T) {
	long := strings.Repeat(round257LongCopy, 20)
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"390x500", 390, 500},
		{"390x844", 390, 844},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				Apply(Light())
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.Padding(dip12)).Children(func() {
					Button("显示长提示", ButtonOnClick(func() {
						Toast(long, ToastDuration(0))
					}))
				})
			}, tc.w, tc.h)
			tt.SetLocale("zh-Hans")
			defer tt.Close()
			tt.Frame()
			tt.Frame()
			baseline := round257Copy(tt.Image())
			if err := tt.Click("显示长提示"); err != nil {
				t.Fatalf("点击显示长提示失败: %v", err)
			}
			round257SettleToast(t, tt)

			info, ok := tt.AccessByRole(ui.RoleStatus, long)
			if !ok {
				t.Fatalf("长文案 Toast 找不到 RoleStatus 根: %v", tt.Texts())
			}
			card := info.Bounds
			maxH := tc.h * 0.7
			t.Logf("Toast %s card: X=%.2f Y=%.2f W=%.2f H=%.2f (70%%=%.2f)",
				tc.name, card.X, card.Y, card.W, card.H, maxH)
			if card.H > maxH+0.75 {
				t.Errorf("Toast 卡片高度 %.2f 超过窗口 70%%=%.2f", card.H, maxH)
			}
			if card.Y < 0 || card.Y+card.H > tc.h {
				t.Errorf("Toast 卡片越出窗口: Y=%.2f bottom=%.2f window=%.2f", card.Y, card.Y+card.H, tc.h)
			}
			if !round257Near(card.Center().X, tc.w/2, 1.0) {
				t.Errorf("Toast 卡片水平未居中: centerX=%.2f want %.2f", card.Center().X, tc.w/2)
			}
			// 像素几何：沿中心列从窗口上下找深色卡片的真实像素上下界（含圆角后的
			// 卡片顶部/底部在中心列是直边，不受圆角影响）。
			img := tt.Image()
			bg := baseline.RGBAAt(int(tc.w/2), 2)
			top, bottom := round257DarkPixels(img, int(tc.w/2), bg)
			t.Logf("Toast %s card pixels: top=%d bottom=%d (h=%d)", tc.name, top, bottom, int(tc.h))
			if top < 0 {
				t.Fatal("未检测到深色 Toast 卡片像素")
			}
			if top <= 0 || bottom >= int(tc.h)-1 {
				t.Errorf("Toast 卡片像素贴到/越出窗口上下边: top=%d bottom=%d windowH=%d", top, bottom, int(tc.h))
			}
			if bottom-top+1 > int(maxH)+1 {
				t.Errorf("Toast 卡片像素高度 %d 超过 70%%=%.0f", bottom-top+1, maxH)
			}
			if !round257Near(float32(top), card.Y, 1.5) || !round257Near(float32(bottom), card.Y+card.H-1, 1.5) {
				t.Errorf("Toast 像素上下界 (%d..%d) 与几何 bounds (%.2f..%.2f) 不符", top, bottom, card.Y, card.Y+card.H)
			}

			// 长文案完全存在（全文可从文本树读到），初始可见文本被卡片滚动区裁剪。
			if !tt.HasExactText(long) {
				t.Fatal("Toast 全文文案丢失")
			}
			text0 := round257RoleText(t, tt, long).Bounds
			t.Logf("Toast %s visible text before scroll: Y=%.2f H=%.2f bottom=%.2f card=%.2f..%.2f",
				tc.name, text0.Y, text0.H, text0.Y+text0.H, card.Y, card.Y+card.H)
			if text0.H <= 0 {
				t.Fatal("长文案 Toast 文字不可见")
			}
			if text0.Y+text0.H > card.Y+card.H+0.01 || text0.Y < card.Y-0.01 {
				t.Errorf("滚动前可见文字不应越出卡片: text=%+v card=%+v", text0, card)
			}
			// 初始可见文字顶在卡片上内边距（顶行未滚动），且还没滚动过。
			if !round257Near(text0.Y, card.Y+12, 2.0) {
				t.Errorf("滚动前文字应从卡片上内边距开始: textY=%.2f cardY+12=%.2f", text0.Y, card.Y+12)
			}
			// 像素：滚动前白色文字墨迹应延伸到卡片下缘附近（内容被裁，未露底部内边距）。
			imgBefore := tt.Image()
			_, inkBottom0 := round257BrightPixelsY(imgBefore, int(card.X+14), int(card.X+card.W-14), int(card.Y+2), int(card.Y+card.H-1))
			t.Logf("Toast %s white ink bottom before scroll=%d cardBottom=%.2f", tc.name, inkBottom0, card.Y+card.H)
			if inkBottom0 < int(card.Y+card.H)-8 {
				t.Errorf("滚动前长文案墨迹未延伸到卡片底部（未体现被裁场景）: inkBottom=%d cardBottom=%.2f", inkBottom0, card.Y+card.H)
			}
			before := round257Copy(tt.Image())
			point := ui.Point{X: card.Center().X, Y: card.Center().Y}
			lastPix := round257Copy(tt.Image())
			text1 := text0
			for i := 0; i < 80; i++ {
				tt.Scroll(point, 0, 100)
				tt.Frame()
				text1 = round257RoleText(t, tt, long).Bounds
				now := tt.Image()
				if bytes.Equal(lastPix.Pix, now.Pix) {
					break
				}
				lastPix = round257Copy(now)
			}
			t.Logf("Toast %s visible text after scroll: Y=%.2f H=%.2f bottom=%.2f card=%.2f..%.2f",
				tc.name, text1.Y, text1.H, text1.Y+text1.H, card.Y, card.Y+card.H)
			if text1.Y >= text0.Y {
				t.Errorf("正向滚动后 Toast 文字未上移：beforeY=%.2f afterY=%.2f", text0.Y, text1.Y)
			}
			if text1.Y+text1.H > card.Y+card.H+0.01 {
				t.Errorf("滚到底后 Toast 文字仍越出卡片: textBottom=%.2f cardBottom=%.2f", text1.Y+text1.H, card.Y+card.H)
			}
			if text1.Y+text1.H <= card.Y {
				t.Errorf("滚到底后 Toast 文字完全不可见: textBottom=%.2f cardTop=%.2f", text1.Y+text1.H, card.Y)
			}
			// 滚到底后末行墨迹应离开卡片底边（留出底部内边距），证明可见的是正文最后一行而非仍被裁。
			imgAfter := tt.Image()
			_, inkBottom1 := round257BrightPixelsY(imgAfter, int(card.X+14), int(card.X+card.W-14), int(card.Y+2), int(card.Y+card.H-1))
			t.Logf("Toast %s white ink bottom after scroll=%d cardBottom=%.2f visibleTextBottom=%.2f",
				tc.name, inkBottom1, card.Y+card.H, text1.Y+text1.H)
			if inkBottom1 >= int(card.Y+card.H)-2 {
				t.Errorf("滚到底后末行墨迹仍顶到卡片底边（未到达正文底部）: inkBottom=%d cardBottom=%.2f", inkBottom1, card.Y+card.H)
			}
			if inkBottom1 <= int(card.Y+card.H)-50 {
				t.Errorf("滚到底后末行墨迹离卡片底部过远: inkBottom=%d cardBottom=%.2f", inkBottom1, card.Y+card.H)
			}
			if bytes.Equal(before.Pix, imgAfter.Pix) {
				t.Error("滚动长 Toast 后画面没有任何变化")
			}
			// 滚动期间卡片位置/高度不应变化（仍居中、仍限高）。
			info2, ok := tt.AccessByRole(ui.RoleStatus, long)
			if !ok {
				t.Fatal("滚动后 Toast RoleStatus 丢失")
			}
			card2 := info2.Bounds
			if !round257Near(card2.Y, card.Y, 0.75) || !round257Near(card2.H, card.H, 0.75) {
				t.Errorf("滚动后 Toast 卡片几何变化: before=%+v after=%+v", card, card2)
			}
		})
	}
}

func TestUIUXMobileRound257ToastShortStaysCentered(t *testing.T) {
	tt := ui.NewTester(func() {
		Apply(Light())
		Button("显示短提示", ButtonOnClick(func() {
			Toast("短提示", ToastDuration(0))
		}))
	}, 390, 500)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	baseline := round257Copy(tt.Image())
	if err := tt.Click("显示短提示"); err != nil {
		t.Fatalf("点击显示短提示失败: %v", err)
	}
	round257SettleToast(t, tt)
	info, ok := tt.AccessByRole(ui.RoleStatus, "短提示")
	if !ok {
		t.Fatalf("短提示 Toast 找不到 RoleStatus 根: %v", tt.Texts())
	}
	card := info.Bounds
	t.Logf("short toast card: X=%.2f Y=%.2f W=%.2f H=%.2f", card.X, card.Y, card.W, card.H)
	if !round257Near(card.Center().Y, 250, 1.5) {
		t.Errorf("短 Toast 默认应垂直居中(centerY≈250)，实际 %.2f", card.Center().Y)
	}
	if !round257Near(card.Center().X, 195, 1.5) {
		t.Errorf("短 Toast 应水平居中(centerX≈195)，实际 %.2f", card.Center().X)
	}
	r, ok := tt.Find("短提示")
	if !ok {
		t.Fatal("短 Toast 文案不可定位")
	}
	if !round257Near(r.Center().Y, 250, 1.5) || !round257Near(r.Center().X, 195, 1.5) {
		t.Errorf("短 Toast 文案中心应≈(195,250)，实际 (%.2f,%.2f)", r.Center().X, r.Center().Y)
	}
	// 像素几何：单行短文案仍为小卡片，且上下留白对称（未受 MaxHeight/滚动影响）。
	bg := baseline.RGBAAt(195, 2)
	top, bottom := round257DarkPixels(tt.Image(), 195, bg)
	t.Logf("short toast pixels: top=%d bottom=%d", top, bottom)
	if top < 0 {
		t.Fatal("未检测到短 Toast 卡片像素")
	}
	if !round257Near(float32(top), card.Y, 1.5) || !round257Near(float32(bottom), card.Y+card.H-1, 1.5) {
		t.Errorf("短 Toast 像素上下界 (%d..%d) 与几何 bounds (%.2f..%.2f) 不符", top, bottom, card.Y, card.Y+card.H)
	}
	if card.H > 60 || card.H < 40 {
		t.Errorf("短 Toast 单行卡片高度异常: %.2f（预期约 46.5）", card.H)
	}
}

func TestUIUXMobileRound257ToastMultilineLeftAligned(t *testing.T) {
	const text = "第一行比较长比较长比较长比较，第二行短。"
	tt := ui.NewTester(func() {
		Apply(Light())
		Button("显示多行提示", ButtonOnClick(func() {
			Toast(text, ToastDuration(0))
		}))
	}, 390, 300)
	tt.SetLocale("zh-Hans")
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示多行提示"); err != nil {
		t.Fatalf("点击显示多行提示失败: %v", err)
	}
	round257SettleToast(t, tt)
	info, ok := tt.AccessByRole(ui.RoleStatus, text)
	if !ok {
		t.Fatalf("多行 Toast 找不到 RoleStatus 根: %v", tt.Texts())
	}
	card := info.Bounds
	r := round257RoleText(t, tt, text).Bounds
	t.Logf("multiline toast card=%+v text=%+v", card, r)
	// 多行文本至少两行；逐行扫白色文字最左像素，左边界应一致（块居中、行内左对齐）。
	if r.H < 40 {
		t.Fatalf("多行 Toast 文案高度 %.2f 不足两行（预期 >40）", r.H)
	}
	img := tt.Image()
	minX := func(y0, y1 int) int {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := y0; y < y1; y++ {
				p := img.RGBAAt(x, y)
				if p.R > 170 && p.G > 170 && p.B > 170 {
					return x
				}
			}
		}
		return -1
	}
	y0, y1 := int(r.Y), int(r.Y+r.H)
	l1 := minX(y0, y0+(y1-y0)/2)
	l2 := minX(y0+(y1-y0)/2, y1)
	t.Logf("multiline text ink left edges: line1=%d line2=%d (text x=%.2f..%.2f y=%d..%d)",
		l1, l2, r.X, r.X+r.W, y0, y1)
	if l1 < 0 || l2 < 0 {
		t.Fatalf("未在多行 Toast 中找到白色文字像素: line1=%d line2=%d", l1, l2)
	}
	if diff := l1 - l2; diff > 2 || diff < -2 {
		t.Errorf("多行 Toast 行首未左对齐: line1 minX=%d line2 minX=%d", l1, l2)
	}
	// 卡片本身仍居中。
	if !round257Near(card.Center().X, 195, 1.5) {
		t.Errorf("多行 Toast 卡片应水平居中，实际 centerX=%.2f", card.Center().X)
	}
}

// TestUIUXMobileRound257ToastShortDoesNotStealWheel：短 Toast 卡片即使居中
// 覆盖在滚动页上，也不能吞掉页面滚轮（否则 habit-mobile 排序后滚回顶部时，
// 「已上移主题」轻提示会截获滚轮，导致「新建主题」留在视口之外）。只有实测
// 内容超过 70% 限高时卡片才成为滚动容器并接管输入；短提示保持 IgnoreInput
// 穿透，同时仍可被读屏与像素找到。
func TestUIUXMobileRound257ToastShortDoesNotStealWheel(t *testing.T) {
	state := ui.NewScrollState()
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.ScrollView().TrackScroll(state).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
				Button("显示提示", ButtonOnClick(func() {
					Toast("已上移主题", ToastDuration(0))
				}))
				ui.Box().Style(s.Height(1200))
			})
		})
	}, 390, 500)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("显示提示"); err != nil {
		t.Fatalf("点击显示提示失败: %v", err)
	}
	round257SettleToast(t, tt)
	if !tt.HasText("已上移主题") {
		t.Fatal("短 Toast 应显示")
	}
	before := state.Y()
	tt.Scroll(ui.Point{X: 195, Y: 250}, 0, 120) // 指针位于居中 Toast 上
	tt.Frame()
	if state.Y() <= before {
		t.Fatalf("短 Toast 覆盖滚动页时吞掉了滚轮：scrollY %v→%v；应穿透到页面", before, state.Y())
	}
	if !tt.HasText("已上移主题") {
		t.Fatal("滚轮穿透后 Toast 仍应显示且可读")
	}
}

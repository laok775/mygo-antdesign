package antmobile

import (
	"bytes"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Round 257 移动端动效审查 §4（.audit/r257/audit-mobile-motion.md）回归：
// VirtualInput 长值不横向滚动、光标画到框外，空值聚焦无光标。这里用
// 390×140 Light 下的像素 + 几何断言（200 宽输入框，28 位长值）锁定：
//   - 长值按整串宽度横排、由横向 ScrollView 裁切并滚到末尾，光标在 root
//     内（旧实现光标 x=295–296 在 root 右缘 216 之外，42 个像素全出框）；
//   - 空值聚焦在占位开头画约 2px 主色光标（旧实现 0 个主色像素），占位仍在；
//   - 短值/不溢出长值光标紧贴文本末尾；失焦无光标；闪烁相位从聚焦时刻起算；
//   - 清除按钮/OnClick/aria Value/ReduceMotion 仍正常，且不改 root 布局。

const (
	uiuxVirtualLongValue   = "1234567890123456789012345678"
	uiuxVirtualPlaceholder = "长值占位"
)

type uiuxVirtualPixelStat struct {
	total, inside, outsideLeft, outsideRight int
	minX, maxX, minY, maxY                   int
}

// uiuxVirtualScanPrimary 精确匹配主题主色像素，按 root 边缘分桶（x 按像素
// 左缘判断，与 root 的半开区间 [X, X+W) 一致），并记录外接像素范围。
func uiuxVirtualScanPrimary(img *image.RGBA, root ui.Rect, c s.Color) uiuxVirtualPixelStat {
	st := uiuxVirtualPixelStat{minX: -1, minY: -1}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			p := img.RGBAAt(x, y)
			if p.R != c.R || p.G != c.G || p.B != c.B || p.A != c.A {
				continue
			}
			st.total++
			switch fx := float32(x); {
			case fx < root.X:
				st.outsideLeft++
			case fx >= root.X+root.W:
				st.outsideRight++
			default:
				st.inside++
			}
			if st.minX < 0 || x < st.minX {
				st.minX = x
			}
			if x > st.maxX {
				st.maxX = x
			}
			if st.minY < 0 || y < st.minY {
				st.minY = y
			}
			if y > st.maxY {
				st.maxY = y
			}
		}
	}
	return st
}

// uiuxVirtualCountColor 统计矩形内精确等于 c 的像素数。
func uiuxVirtualCountColor(img *image.RGBA, r ui.Rect, c s.Color) int {
	n := 0
	x0, x1 := max(0, int(r.X)), min(img.Bounds().Dx(), int(r.X+r.W))
	y0, y1 := max(0, int(r.Y)), min(img.Bounds().Dy(), int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R == c.R && p.G == c.G && p.B == c.B && p.A == c.A {
				n++
			}
		}
	}
	return n
}

// uiuxVirtualCountDark 统计矩形内的深色字形像素（抗锯齿边缘也算）。
func uiuxVirtualCountDark(img *image.RGBA, r ui.Rect) int {
	n := 0
	x0, x1 := max(0, int(r.X)), min(img.Bounds().Dx(), int(r.X+r.W))
	y0, y1 := max(0, int(r.Y)), min(img.Bounds().Dy(), int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R < 160 && p.G < 160 && p.B < 160 {
				n++
			}
		}
	}
	return n
}

func uiuxVirtualNear(got, want, tol float32) bool {
	d := got - want
	return d >= -tol && d <= tol
}

func uiuxVirtualRectEq(a, b ui.Rect, tol float32) bool {
	return uiuxVirtualNear(a.X, b.X, tol) && uiuxVirtualNear(a.Y, b.Y, tol) &&
		uiuxVirtualNear(a.W, b.W, tol) && uiuxVirtualNear(a.H, b.H, tol)
}

func uiuxVirtualRoot(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("找不到名为 %q 的 RoleTextField：AccessAll=%+v", name, tt.AccessAll())
	}
	return info.Bounds
}

// uiuxVirtualInputTester 在 390×140 窗口里以 16px 外边距、最宽 fieldW（0
// 表示铺满可用宽度）放置 Light 主题的 VirtualInput，返回已跑首帧的 Tester。
func uiuxVirtualInputTester(t *testing.T, windowW, windowH, fieldW float32, val string, opts ...VirtualInputOption) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	sig := ui.NewSignal(val)
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			if fieldW > 0 {
				ui.Box().Style(s.Width(fieldW)).Children(func() {
					VirtualInput(sig, opts...)
				})
			} else {
				VirtualInput(sig, opts...)
			}
		})
	}, windowW, windowH)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt, sig
}

// 长值（28 位）：200 宽框内整串横排、滚到末尾；主色光标 2px 完整落在 root
// 内（右缘 12px 内），root 外左右均无主色像素；旧实现光标在 root 外必失败。
func TestUIUXVirtualInputLongValueScrollsCaretInsideRoot(t *testing.T) {
	clicks := 0
	tt, val := uiuxVirtualInputTester(t, 390, 140, 200, uiuxVirtualLongValue,
		VirtualInputPlaceholder(uiuxVirtualPlaceholder),
		VirtualInputOnClick(func() { clicks++ }))
	root := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder)
	if !uiuxVirtualNear(root.W, 200, 0.5) || !uiuxVirtualNear(root.H, 25.5, 0.5) {
		t.Fatalf("VirtualInput root 布局应保持 200×25.5，got %+v", root)
	}
	if root.X < 0 || root.X+root.W > 390 {
		t.Fatalf("root 应在窗口内: %+v", root)
	}
	tok := Light()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total != 0 {
		t.Fatalf("未聚焦不应有光标主色像素: %+v", st)
	}

	// 点击输入框右侧空白（命中 root 的 OnClick/Focus）聚焦。
	tt.ClickAt(ui.Point{X: root.X + root.W - 10, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("聚焦点击应触发 OnClick 一次，got %d", clicks)
	}
	if !tt.Focused(uiuxVirtualPlaceholder) {
		t.Fatalf("ClickAt root 后应聚焦 VirtualInput")
	}
	if after := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder); !uiuxVirtualRectEq(after, root, 0.01) {
		t.Errorf("聚焦后 root 布局不应变化: before=%+v after=%+v", root, after)
	}

	st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 {
		t.Fatalf("长值聚焦后应有主色光标像素在 root 内: %+v (root=%+v)", st, root)
	}
	if st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("Primary 光标像素不应画到 root 外: left=%d right=%d x=[%d,%d] rootX=[%.2f,%.2f]",
			st.outsideLeft, st.outsideRight, st.minX, st.maxX, root.X, root.X+root.W)
	}
	if float32(st.minX) < root.X || float32(st.maxX)+1 > root.X+root.W+0.01 {
		t.Fatalf("光标像素应完全落在 root.X..root.X+W: x=[%d,%d] root=[%.2f,%.2f]",
			st.minX, st.maxX, root.X, root.X+root.W)
	}
	if float32(st.maxX)+1 < root.X+root.W-12 {
		t.Fatalf("光标应在滚动后的 root 右缘 12px 内（值末尾可见）: caretRight=%.1f rootRight=%.2f",
			float32(st.maxX)+1, root.X+root.W)
	}
	if w := float32(st.maxX - st.minX + 1); w < 1.5 || w > 2.5 {
		t.Errorf("光标宽应约 2px，got %.1f（x=[%d,%d]）", w, st.minX, st.maxX)
	}
	wantH := tok.FontSize9 * 1.3 * 0.95
	if h := float32(st.maxY - st.minY + 1); h < wantH-3 || h > wantH+1 {
		t.Errorf("光标高应约 1.3em*95%%=%.2f，got %.1f（y=[%d,%d]）", wantH, h, st.minY, st.maxY)
	}
	if float32(st.minY) < root.Y || float32(st.maxY)+1 > root.Y+root.H+0.01 {
		t.Errorf("光标 y 应在 root 内: y=[%d,%d] rootY=[%.2f,%.2f]", st.minY, st.maxY, root.Y, root.Y+root.H)
	}

	// 文本几何：整串按全长横排（不是省略号裁切），已横向滚到末尾并在 root 内裁切。
	tr, ok := tt.Find(uiuxVirtualLongValue)
	if !ok {
		t.Fatalf("应能按文本找到完整长值: %v", tt.Texts())
	}
	if tr.W <= root.W+1 {
		t.Fatalf("长值文本应按整串宽度横排而非缩到框宽（否则会被省略号裁切）: textW=%.2f rootW=%.2f", tr.W, root.W)
	}
	if tr.X >= root.X {
		t.Fatalf("长值应已向左滚动，左缘被 root/滚动区裁切: textX=%.2f rootX=%.2f", tr.X, root.X)
	}
	if rightEdge := tr.X + tr.W; rightEdge > root.X+root.W+0.01 || rightEdge < root.X+root.W-12 {
		t.Fatalf("长值末尾应滚到 root 右缘附近: textRight=%.2f rootRight=%.2f", rightEdge, root.X+root.W)
	}
	// 末端确实画出了深色字形（不只是光标）：右缘 40px 内存在文字像素。
	end := ui.Rect{X: root.X + root.W - 40, Y: root.Y, W: 40, H: root.H}
	if n := uiuxVirtualCountDark(tt.Image(), end); n == 0 {
		t.Errorf("滚动到末尾后 root 右缘 40px 内应有长值末端的深色字形像素")
	}
	if val.Get() != uiuxVirtualLongValue {
		t.Errorf("value 不应被裁切/改写: got %q", val.Get())
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, uiuxVirtualPlaceholder)
	if !ok || info.Value != uiuxVirtualLongValue {
		t.Errorf("aria Value 应保持完整长值: ok=%v info=%+v", ok, info)
	}
	if !tt.HasText(uiuxVirtualLongValue) {
		t.Errorf("Texts 应仍含完整长值: %v", tt.Texts())
	}
}

// 空值聚焦：占位仍在、占位开头有约 2px 主色光标；失焦无光标；重新聚焦后
// 外部 Set 的值光标紧跟文本末尾且不出框。
func TestUIUXVirtualInputEmptyFocusCaretAndBlur(t *testing.T) {
	val := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Padding(16)).Children(func() {
			ui.Box().Style(s.Width(200)).Children(func() {
				VirtualInput(val, VirtualInputPlaceholder(uiuxVirtualPlaceholder))
			})
			Button("其他按钮")
		})
	}, 390, 140)
	defer tt.Close()
	tt.Frame()

	root := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder)
	tok := Light()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total != 0 {
		t.Fatalf("空值未聚焦不应有光标主色像素: %+v", st)
	}
	if n := uiuxVirtualCountColor(tt.Image(), root, tok.Light); n == 0 {
		t.Fatalf("空值未聚焦应显示浅色占位（精确 Light 像素=0）")
	}

	tt.ClickAt(ui.Point{X: root.X + 40, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	if !tt.Focused(uiuxVirtualPlaceholder) {
		t.Fatalf("空值点击后应聚焦")
	}
	st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("空值聚焦应在 root 内画出主色光标: %+v (root=%+v)", st, root)
	}
	if float32(st.minX) < root.X-0.01 || float32(st.minX) > root.X+2 {
		t.Errorf("空值聚焦光标应在占位开头（root 左缘）: x=[%d,%d] rootX=%.2f", st.minX, st.maxX, root.X)
	}
	if w := float32(st.maxX - st.minX + 1); w < 1.5 || w > 2.5 {
		t.Errorf("空值聚焦光标宽应约 2px，got %.1f", w)
	}
	wantH := tok.FontSize9 * 1.3 * 0.95
	if h := float32(st.maxY - st.minY + 1); h < wantH-3 || h > wantH+1 {
		t.Errorf("空值聚焦光标高应约 %.2f，got %.1f", wantH, h)
	}
	if n := uiuxVirtualCountColor(tt.Image(), root, tok.Light); n < 20 {
		t.Errorf("聚焦光标不应盖掉占位：Light 占位像素=%d，want ≥20", n)
	}
	if !tt.HasText(uiuxVirtualPlaceholder) {
		t.Errorf("空值聚焦后占位仍应显示: Texts=%v", tt.Texts())
	}

	// 失焦到同级按钮：无主色光标，占位仍在。
	if err := tt.Focus("其他按钮"); err != nil {
		t.Fatalf("聚焦其他按钮失败: %v", err)
	}
	tt.Frame()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total != 0 {
		t.Errorf("失焦后不应有主色光标像素: %+v", st)
	}
	if n := uiuxVirtualCountColor(tt.Image(), root, tok.Light); n < 20 {
		t.Errorf("失焦后占位仍应可见：Light 占位像素=%d", n)
	}

	// 未聚焦时外部改值：照常显示文本但无光标。
	val.Set("1234")
	tt.Frame()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total != 0 {
		t.Errorf("未聚焦时外部改值不应画光标: %+v", st)
	}
	if !tt.HasText("1234") {
		t.Errorf("外部 Set 后应显示文本 1234: %v", tt.Texts())
	}

	// 重新聚焦：光标在 “1234” 文本末尾，且仍在 root 内。
	tt.ClickAt(ui.Point{X: root.X + 20, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	st = uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("重新聚焦后光标应在 root 内: %+v", st)
	}
	tr, ok := tt.Find("1234")
	if !ok {
		t.Fatalf("应能找到文本 1234: %v", tt.Texts())
	}
	if gap := float32(st.minX) - (tr.X + tr.W); gap < -0.5 || gap > 2.5 {
		t.Errorf("光标应紧贴 1234 末尾: gap=%.2f textRight=%.2f caretX=%d", gap, tr.X+tr.W, st.minX)
	}
}

// 闪烁相位从聚焦时刻起算：先把窗口时钟推进 900ms（绝对相位 ~0.9，旧实现
// 此时聚焦首帧隐身），聚焦首帧必须可见；~0.7s 进入淡出/熄灭段，1s 周期
// 结束附近重新亮起。
func TestUIUXVirtualInputCaretBlinkPhaseStartsAtFocus(t *testing.T) {
	tt, _ := uiuxVirtualInputTester(t, 390, 140, 200, uiuxVirtualLongValue,
		VirtualInputPlaceholder(uiuxVirtualPlaceholder))
	root := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder)
	tok := Light()
	tt.Advance(900 * time.Millisecond) // 绝对时钟相位 ≈ 0.9

	tt.ClickAt(ui.Point{X: root.X + root.W - 10, Y: root.Y + root.H/2})
	tt.Frame()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("聚焦首帧光标应可见且在 root 内（相位应从聚焦时刻起算）: %+v", st)
	}
	if !tt.Focused(uiuxVirtualPlaceholder) {
		t.Fatalf("应已聚焦")
	}

	tt.Advance(700 * time.Millisecond)
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total != 0 {
		t.Errorf("聚焦 ~0.7s 应落入 60%%–100%% 的淡出/熄灭段（精确主色像素=0），got %+v", st)
	} else if st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Errorf("闪烁过程中 Primary 像素不应出 root: %+v", st)
	}

	tt.Advance(350 * time.Millisecond)
	st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Errorf("1s 周期结束后光标应重新亮起且在 root 内: %+v", st)
	}
}

// ReduceMotion：光标静止常亮（不闪烁），推进 1.2s 整图像素不变。
func TestUIUXVirtualInputCaretReduceMotionStatic(t *testing.T) {
	tt, _ := uiuxVirtualInputTester(t, 390, 140, 200, uiuxVirtualLongValue,
		VirtualInputPlaceholder(uiuxVirtualPlaceholder))
	tt.SetReduceMotion(true)
	root := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder)
	tok := Light()
	tt.ClickAt(ui.Point{X: root.X + root.W - 10, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("ReduceMotion 聚焦后应有静止光标且在 root 内: %+v", st)
	}
	first := tt.Image()
	tt.Advance(1200 * time.Millisecond)
	if got := tt.Image(); !bytes.Equal(first.Pix, got.Pix) {
		t.Errorf("ReduceMotion 下光标应静止常亮，1.2s 后整图像素应不变")
	}
	if st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary); st.total == 0 || st.inside == 0 {
		t.Errorf("ReduceMotion 下 1.2s 后光标仍应可见: %+v", st)
	}
}

// Clearable 长值：清除按钮在滚动区外、root 内；光标在滚动区右缘且不压到
// 清除按钮；点击清除后值空、焦点仍在 root、光标回到占位开头、OnClick 不
// 被误触发；自定义 AriaLabel 的 textfield Value 同步为空。
func TestUIUXVirtualInputClearableLongValue(t *testing.T) {
	clicks := 0
	tt, val := uiuxVirtualInputTester(t, 390, 140, 200, uiuxVirtualLongValue,
		VirtualInputPlaceholder(uiuxVirtualPlaceholder),
		VirtualInputAriaLabel("验证码"),
		VirtualInputClearable(true),
		VirtualInputOnClick(func() { clicks++ }))
	root := uiuxVirtualRoot(t, tt, "验证码")
	info, ok := tt.AccessByRole(ui.RoleTextField, "验证码")
	if !ok || info.Value != uiuxVirtualLongValue {
		t.Fatalf("自定义 AriaLabel 应暴露 RoleTextField 且 Value 为长值: ok=%v info=%+v", ok, info)
	}
	tok := Light()
	tt.ClickAt(ui.Point{X: root.X + root.W - 10, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("点击输入框应触发 OnClick 一次，got %d", clicks)
	}

	clearInfo, ok := tt.AccessByRole(ui.RoleButton, loc().Clear)
	if !ok || clearInfo.Bounds.W <= 0 {
		t.Fatalf("聚焦非空应显示清除按钮: ok=%v info=%+v", ok, clearInfo)
	}
	if clearInfo.Bounds.X < root.X || clearInfo.Bounds.X+clearInfo.Bounds.W > root.X+root.W+0.01 {
		t.Errorf("清除按钮应在 root 内: clear=%+v root=%+v", clearInfo.Bounds, root)
	}
	st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("Clearable 长值聚焦光标应在 root 内: %+v", st)
	}
	if float32(st.maxX)+1 > clearInfo.Bounds.X+0.01 {
		t.Errorf("光标不应压到清除按钮: caretRight=%.1f clearX=%.2f", float32(st.maxX)+1, clearInfo.Bounds.X)
	}
	if float32(st.maxX)+1 < clearInfo.Bounds.X-12 {
		t.Errorf("光标应在滚动区右缘（清除按钮左侧 12px 内）: caretRight=%.1f clearX=%.2f",
			float32(st.maxX)+1, clearInfo.Bounds.X)
	}
	if tr, ok := tt.Find(uiuxVirtualLongValue); !ok || tr.X+tr.W > clearInfo.Bounds.X+0.01 {
		t.Errorf("长值末尾不应滚到清除按钮区域: ok=%v text=%+v clearX=%.2f", ok, tr, clearInfo.Bounds.X)
	}

	if err := tt.Click(loc().Clear); err != nil {
		t.Fatalf("点击清除按钮失败: %v", err)
	}
	tt.Frame()
	if val.Get() != "" {
		t.Errorf("点击清除后值应为空，got %q", val.Get())
	}
	if clicks != 1 {
		t.Errorf("点击清除不应触发整框 OnClick，got clicks=%d", clicks)
	}
	if !tt.Focused("验证码") {
		t.Errorf("清除后焦点应留在 VirtualInput")
	}
	st = uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("清空后光标应回到 root 内占位开头: %+v", st)
	}
	if float32(st.minX) < root.X-0.01 || float32(st.minX) > root.X+2 {
		t.Errorf("清空后光标应在占位开头: x=[%d,%d] rootX=%.2f", st.minX, st.maxX, root.X)
	}
	if !tt.HasText(uiuxVirtualPlaceholder) {
		t.Errorf("清空后应重新显示占位: %v", tt.Texts())
	}
	info, ok = tt.AccessByRole(ui.RoleTextField, "验证码")
	if !ok || info.Value != "" {
		t.Errorf("清除后 textfield 可访问 Value 应为空: ok=%v info=%+v", ok, info)
	}
}

// 短值 / 390 宽不溢出的普通值：光标紧贴文本末尾（gap ≤2px）、不滚动不裁切。
func TestUIUXVirtualInputShortAndFittingValuesKeepCaretAtTextEnd(t *testing.T) {
	tok := Light()

	t.Run("short-300", func(t *testing.T) {
		tt, _ := uiuxVirtualInputTester(t, 390, 140, 300, "1234", VirtualInputPlaceholder("请输入"))
		root := uiuxVirtualRoot(t, tt, "请输入")
		tt.ClickAt(ui.Point{X: root.X + 20, Y: root.Y + root.H/2})
		tt.Frame()
		tt.Frame()
		st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
		if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
			t.Fatalf("短值聚焦光标应在 root 内: %+v", st)
		}
		tr, ok := tt.Find("1234")
		if !ok {
			t.Fatalf("应能找到文本 1234: %v", tt.Texts())
		}
		if gap := float32(st.minX) - (tr.X + tr.W); gap < -0.5 || gap > 2.5 {
			t.Errorf("短值光标应紧贴文本末尾: gap=%.2f textRight=%.2f caretX=%d", gap, tr.X+tr.W, st.minX)
		}
		if tr.X < root.X-0.01 {
			t.Errorf("短值不应横向滚动: textX=%.2f rootX=%.2f", tr.X, root.X)
		}
	})

	t.Run("fit-358-no-scroll", func(t *testing.T) {
		// 390 窗口、16px 边距 → root 铺满 358 宽；28 位（约 279 宽）整串可容纳，
		// 不应滚动/裁切，光标仍贴近文本末尾。
		tt, _ := uiuxVirtualInputTester(t, 390, 140, 0, uiuxVirtualLongValue, VirtualInputPlaceholder("长值占位"))
		root := uiuxVirtualRoot(t, tt, "长值占位")
		if root.W < 300 {
			t.Fatalf("未指定宽度时应铺满可用宽度（约 358）: root=%+v", root)
		}
		tt.ClickAt(ui.Point{X: root.X + 50, Y: root.Y + root.H/2})
		tt.Frame()
		tt.Frame()
		st := uiuxVirtualScanPrimary(tt.Image(), root, tok.Primary)
		if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
			t.Fatalf("不溢出长值聚焦光标应在 root 内: %+v", st)
		}
		tr, ok := tt.Find(uiuxVirtualLongValue)
		if !ok {
			t.Fatalf("应能找到完整长值: %v", tt.Texts())
		}
		if tr.X < root.X-0.5 || tr.X > root.X+1 {
			t.Errorf("能容纳的长值不应横向滚动（文本左缘应在 root 左缘）: textX=%.2f rootX=%.2f", tr.X, root.X)
		}
		if tr.X+tr.W > root.X+root.W+0.01 {
			t.Errorf("能容纳的长值不应被右缘裁切: textRight=%.2f rootRight=%.2f", tr.X+tr.W, root.X+root.W)
		}
		if gap := float32(st.minX) - (tr.X + tr.W); gap < -0.5 || gap > 2.5 {
			t.Errorf("普通值光标应紧贴文本末尾: gap=%.2f textRight=%.2f caretX=%d", gap, tr.X+tr.W, st.minX)
		}
	})
}

// 光标颜色取自主题 Primary，而不是写死的默认蓝。
func TestUIUXVirtualInputCaretUsesThemePrimary(t *testing.T) {
	custom := s.RGB(255, 0, 0)
	val := ui.NewSignal("")
	tt := ui.NewTester(func() {
		Apply(Light(WithPrimary(custom)))
		ui.Column().Style(s.Padding(16)).Children(func() {
			ui.Box().Style(s.Width(200)).Children(func() {
				VirtualInput(val, VirtualInputPlaceholder(uiuxVirtualPlaceholder))
			})
		})
	}, 390, 140)
	defer tt.Close()
	tt.Frame()
	root := uiuxVirtualRoot(t, tt, uiuxVirtualPlaceholder)
	tt.ClickAt(ui.Point{X: root.X + 40, Y: root.Y + root.H/2})
	tt.Frame()
	tt.Frame()
	st := uiuxVirtualScanPrimary(tt.Image(), root, custom)
	if st.total == 0 || st.inside == 0 || st.outsideLeft != 0 || st.outsideRight != 0 {
		t.Fatalf("空值聚焦光标应使用主题 Primary（自定义红）且在 root 内: %+v", st)
	}
	if blue := uiuxVirtualScanPrimary(tt.Image(), root, Light().Primary); blue.total != 0 {
		t.Errorf("自定义主题主色后不应残留写死的默认蓝光标像素: %+v", blue)
	}
}

package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func uiuxImageViewerPixels(tt *ui.Tester) []byte {
	return append([]byte(nil), tt.Image().Pix...)
}

func uiuxImageViewerShade(tt *ui.Tester, x, y int) int {
	p := tt.Image().RGBAAt(x, y)
	return int(p.R) + int(p.G) + int(p.B)
}

func uiuxImageViewerAbsInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// uiuxImageViewerInk 报告 r 区域里是否仍有与遮罩下纯背景不同的像素。
// 退出 ghost 的文本节点不再出现在 Tester.Texts / HasText（它们只列 live
// 节点），但整层淡出时文字仍逐帧绘制；用像素对比确认文字还在 ghost 里。
func uiuxImageViewerInk(tt *ui.Tester, r ui.Rect, bgX, bgY int) int {
	bg := tt.Image().RGBAAt(bgX, bgY)
	img := tt.Image()
	bound := img.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < bound.Min.X {
		x0 = bound.Min.X
	}
	if y0 < bound.Min.Y {
		y0 = bound.Min.Y
	}
	if x1 > bound.Max.X {
		x1 = bound.Max.X
	}
	if y1 > bound.Max.Y {
		y1 = bound.Max.Y
	}
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if uiuxImageViewerAbsInt(int(p.R)-int(bg.R)) > 2 ||
				uiuxImageViewerAbsInt(int(p.G)-int(bg.G)) > 2 ||
				uiuxImageViewerAbsInt(int(p.B)-int(bg.B)) > 2 {
				n++
			}
		}
	}
	return n
}

func uiuxImageViewerSettle(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for waited := 0; waited < 5000 && tt.Animating(); waited += 16 {
		tt.Advance(16 * time.Millisecond)
	}
	if tt.Animating() {
		t.Fatal("ImageViewer 动效在 5s 虚拟时间内未停稳")
	}
}

// TestUIUXMobileImageViewerMotion 守护 antd-mobile ImageViewer 的整层
// Mask spring 入退场不再被 ui.Show 一帧分支和层根 leaveLayer 吞掉：
// 打开时 75% 遮罩 + 图片 / 页码 / 关闭按钮一起从透明淡入，关闭时整块
// 留在 ghost 里淡出到 onRest 才卸载，之后焦点回到打开按钮。
func TestUIUXMobileImageViewerMotion(t *testing.T) {
	open := ui.NewSignal(false)
	page := ui.NewSignal(0)
	closed := 0
	var indexes []int
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开图片", ButtonOnClick(func() { open.Set(true) }))
			ImageViewer(open, page, 3, func(i int) {
				ui.Textf("图片 %d", i+1)
			}, ImageViewerOnClose(func() { closed++ }),
				ImageViewerOnIndexChange(func(index int) { indexes = append(indexes, index) }))
		})
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	const sampleX, sampleY = 380, 285
	base := uiuxImageViewerShade(tt, sampleX, sampleY)
	if base != 765 {
		t.Fatalf("测试底色应为白（765），got %d", base)
	}

	if err := tt.Click("打开图片"); err != nil {
		t.Fatalf("打开 ImageViewer 失败: %v", err)
	}
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatalf("ImageViewer 打开后未启动入场 spring：Animating=%v FrameRequested=%v", tt.Animating(), tt.FrameRequested())
	}
	if !tt.HasText("1/3") {
		t.Fatalf("打开后应显示页码 1/3：%q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleStatus, "1/3"); !ok {
		t.Fatalf("打开后页码应以 RoleStatus 暴露：%+v", tt.AccessAll())
	}
	if !tt.Focused(loc().Close) {
		t.Fatalf("打开查看层后焦点应进入层内（关闭按钮）：%+v", tt.AccessAll())
	}
	for _, a := range tt.AccessAll() {
		if a.Name == "打开图片" {
			t.Fatalf("模态 ImageViewer 打开时背景按钮仍暴露给读屏：%+v", tt.AccessAll())
		}
	}

	first := uiuxImageViewerShade(tt, sampleX, sampleY)
	if first < 700 {
		t.Fatalf("入场首帧遮罩应仍接近透明（shade ≥ 700），got %d base=%d", first, base)
	}
	shades := []int{first}
	prev := first
	sawMid := false
	for i := 0; i < 400 && tt.Animating(); i++ {
		tt.Advance(16 * time.Millisecond)
		shade := uiuxImageViewerShade(tt, sampleX, sampleY)
		if shade > prev {
			t.Fatalf("打开入场遮罩应逐帧单调变暗：prev=%d now=%d shades=%v", prev, shade, shades)
		}
		prev = shade
		shades = append(shades, shade)
		if shade < base-60 && shade > 192+60 {
			sawMid = true
		}
	}
	if len(shades) < 3 || !sawMid {
		t.Fatalf("打开入场缺少中间帧：shades=%v", shades)
	}
	if tt.Animating() {
		t.Fatal("打开入场 spring 未停稳")
	}
	final := prev
	if uiuxImageViewerAbsInt(final-192) > 2 {
		t.Fatalf("打开终态遮罩应为 75%% 黑叠白≈192，got %d shades=%v", final, shades)
	}
	pageRect, ok := tt.Find("1/3")
	if !ok {
		t.Fatalf("停稳后找不到页码 1/3：%q", tt.Texts())
	}
	t.Logf("IMAGE open shades: first=%d mid=%v final=%d frames=%d", first, shades[len(shades)/2], final, len(shades))

	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("点击关闭按钮失败: %v", err)
	}
	tt.Frame()
	if open.Get() || closed != 1 {
		t.Fatalf("关闭按钮应置 open=false 并只触发一次 OnClose：open=%v closed=%d", open.Get(), closed)
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatalf("ImageViewer 关闭后未启动退场 spring：Animating=%v FrameRequested=%v", tt.Animating(), tt.FrameRequested())
	}
	ghost0Ink := uiuxImageViewerInk(tt, pageRect, sampleX, sampleY)
	if ghost0Ink == 0 {
		t.Fatalf("退场首帧页码文本应仍画在 ghost 里：%q", tt.Texts())
	}
	close0 := uiuxImageViewerShade(tt, sampleX, sampleY)
	if close0 >= base || close0 <= final {
		t.Fatalf("退场首帧遮罩应已开始变亮且未消失：close0=%d final=%d base=%d", close0, final, base)
	}
	close0Px := uiuxImageViewerPixels(tt)
	tt.Advance(50 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("Closing ImageViewer：退场 50ms 已停")
	}
	ghost50Ink := uiuxImageViewerInk(tt, pageRect, sampleX, sampleY)
	if ghost50Ink == 0 {
		t.Fatalf("退场 50ms 页码文本应仍在 ghost 像素里：%q", tt.Texts())
	}
	close50 := uiuxImageViewerShade(tt, sampleX, sampleY)
	if close50 <= close0 || close50 >= base {
		t.Fatalf("退场遮罩应逐步变亮：close0=%d close50=%d base=%d", close0, close50, base)
	}
	if bytes.Equal(close0Px, uiuxImageViewerPixels(tt)) {
		t.Fatal("退场 50ms 与首帧像素完全相同，未见淡出")
	}
	tt.Advance(50 * time.Millisecond)
	if !tt.Animating() {
		t.Fatal("退场 100ms 已停")
	}
	close100 := uiuxImageViewerShade(tt, sampleX, sampleY)
	if close100 <= close50 || close100 >= base-5 {
		t.Fatalf("退场约 100ms 应仍有中间遮罩：close0=%d close50=%d close100=%d base=%d", close0, close50, close100, base)
	}
	ghost100Ink := uiuxImageViewerInk(tt, pageRect, sampleX, sampleY)
	if ghost100Ink == 0 {
		t.Fatalf("退场约 100ms 页码文本应仍在 ghost 像素里：%q", tt.Texts())
	}
	t.Logf("IMAGE close: close0=%d close50=%d close100=%d ghostInk=%d/%d/%d", close0, close50, close100, ghost0Ink, ghost50Ink, ghost100Ink)

	// 退场 ghost 仍保留层与 Esc 快捷键：重复 Esc 不应再次触发 OnClose。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if closed != 1 {
		t.Fatalf("退场 ghost 中重复 Esc 不应再次触发 OnClose：closed=%d", closed)
	}
	prev = uiuxImageViewerShade(tt, sampleX, sampleY)
	for i := 0; i < 400 && tt.Animating(); i++ {
		tt.Advance(16 * time.Millisecond)
		shade := uiuxImageViewerShade(tt, sampleX, sampleY)
		if shade < prev {
			t.Fatalf("退场遮罩应逐帧单调变亮：prev=%d now=%d", prev, shade)
		}
		prev = shade
	}
	if tt.Animating() {
		t.Fatal("退场 spring 未停稳")
	}
	// OnCleanup 在 Exit rest 后把 alive 置 false；下一帧才真正关层并归还焦点。
	tt.Frame()
	if tt.HasText("1/3") || tt.HasText("图片 1") {
		t.Fatalf("退场停稳并关层后 ghost 文本未卸载：%q", tt.Texts())
	}
	if got := uiuxImageViewerShade(tt, sampleX, sampleY); got != base {
		t.Fatalf("退场停稳后遮罩仍有残留：shade=%d base=%d", got, base)
	}
	if !tt.Focused("打开图片") {
		t.Fatalf("关闭后焦点应归还打开按钮：%+v", tt.AccessAll())
	}
	if closed != 1 {
		t.Fatalf("OnClose 应只触发一次，got %d", closed)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "打开图片"); !ok {
		t.Fatalf("关层后背景按钮应重新出现在读屏树：%+v", tt.AccessAll())
	}
	if len(indexes) != 0 {
		t.Fatalf("未翻页时 OnIndexChange 不应回调：%v", indexes)
	}
}

// TestUIUXMobileImageViewerReopenDuringExit 守护两拍生命周期在退场 ghost
// 尚未结束时重新打开：不能丢失内容或留下死层，再次关闭最终能彻底卸载、
// 无残留且焦点回到触发按钮。
func TestUIUXMobileImageViewerReopenDuringExit(t *testing.T) {
	open := ui.NewSignal(false)
	page := ui.NewSignal(0)
	closed := 0
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#ffffff"))).Children(func() {
			Button("打开图片", ButtonOnClick(func() { open.Set(true) }))
			ImageViewer(open, page, 3, func(i int) {
				ui.Textf("图片 %d", i+1)
			}, ImageViewerOnClose(func() { closed++ }))
		})
	}, 390, 300)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	tt.SetLocale("zh-Hans")
	const sampleX, sampleY = 380, 285
	base := uiuxImageViewerShade(tt, sampleX, sampleY)

	if err := tt.Click("打开图片"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	uiuxImageViewerSettle(t, tt)
	if !tt.HasText("1/3") {
		t.Fatalf("首次打开停稳后缺少页码：%q", tt.Texts())
	}
	pageRect, ok := tt.Find("1/3")
	if !ok {
		t.Fatalf("首次打开停稳后找不到页码 1/3：%q", tt.Texts())
	}

	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if open.Get() || closed != 1 || !tt.Animating() {
		t.Fatalf("Esc 应关闭并启动退场：open=%v closed=%d anim=%v", open.Get(), closed, tt.Animating())
	}
	tt.Advance(50 * time.Millisecond)
	if !tt.Animating() || uiuxImageViewerInk(tt, pageRect, sampleX, sampleY) == 0 {
		t.Fatalf("退场 50ms 应仍在播且保留 ghost 文本像素：anim=%v ink=%d texts=%q",
			tt.Animating(), uiuxImageViewerInk(tt, pageRect, sampleX, sampleY), tt.Texts())
	}

	open.Set(true)
	tt.Frame()
	tt.Frame()
	if !open.Get() {
		t.Fatal("退场中重开应保持 open=true")
	}
	uiuxImageViewerSettle(t, tt)
	if !tt.HasText("1/3") || uiuxImageViewerAbsInt(uiuxImageViewerShade(tt, sampleX, sampleY)-192) > 2 {
		t.Fatalf("退场中重开后应恢复完整查看层并停稳：texts=%q shade=%d", tt.Texts(), uiuxImageViewerShade(tt, sampleX, sampleY))
	}
	if closed != 1 {
		t.Fatalf("重开不应额外触发 OnClose：closed=%d", closed)
	}
	if !tt.Focused(loc().Close) {
		t.Fatalf("重开停稳后焦点应在关闭按钮：%+v", tt.AccessAll())
	}

	if err := tt.Click(loc().Close); err != nil {
		t.Fatalf("重开后再次关闭失败: %v", err)
	}
	tt.Frame()
	uiuxImageViewerSettle(t, tt)
	tt.Frame()
	if tt.HasText("1/3") || tt.HasText("图片 1") {
		t.Fatalf("重开后再次关闭 ghost 未卸载：%q", tt.Texts())
	}
	if closed != 2 {
		t.Fatalf("两次关闭应各触发一次 OnClose：closed=%d", closed)
	}
	if got := uiuxImageViewerShade(tt, sampleX, sampleY); got != base {
		t.Fatalf("再次关闭后遮罩有残留：shade=%d base=%d", got, base)
	}
	if !tt.Focused("打开图片") {
		t.Fatalf("重开后最终关闭焦点未归还打开按钮：%+v", tt.AccessAll())
	}
}

package antmobile

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type uiuxBubbleRGB struct{ r, g, b int }

func (c uiuxBubbleRGB) hex() uint32 { return uint32(c.r)<<16 | uint32(c.g)<<8 | uint32(c.b) }

func uiuxBubblePixel(tt *ui.Tester, b ui.Rect) uiuxBubbleRGB {
	p := tt.Image().RGBAAt(int(b.X)+8, int(b.Y+b.H/2))
	return uiuxBubbleRGB{int(p.R), int(p.G), int(p.B)}
}

func uiuxBubbleBlend(fg, bg uiuxBubbleRGB, alpha float32) uiuxBubbleRGB {
	mix := func(f, b int) int {
		return int(math.Round(float64(float32(f)*alpha + float32(b)*(1-alpha))))
	}
	return uiuxBubbleRGB{mix(fg.r, bg.r), mix(fg.g, bg.g), mix(fg.b, bg.b)}
}

// TestUIUXMobileFloatingBubbleDragOpacity：antd-mobile floating-bubble.css:41
// `.adm-floating-bubble-button { transition: opacity ease .15s }`，JS useDrag
// 在 active 时把 opacity 目标设0.8、非active回1（floating-bubble.js:35-39,81-84）。
// 本地 float.go:298 用150ms easeCSS Animated，pointer 越过 filterTaps阈值3px
// 才 opacity.Set(.8)，松手/取消 Set(1)；旧测试只验click/offset/magnetic，未验
// 透明度与补间。本回归在浅色白底采样气泡左内侧纯主色(避开图标)，验证按下与
// <3px不启动、拖动首帧不硬切、中间帧确有过渡、停稳精确叠白到80%、松手回1。
func TestUIUXMobileFloatingBubbleDragOpacity(t *testing.T) {
	clicked, movedCalls := 0, 0
	var bubble ui.Element
	tt := ui.NewTester(func() {
		Apply(Light())
		bubble = FloatingBubble(
			FloatingBubbleOnClick(func() { clicked++ }),
			FloatingBubbleOnOffsetChange(func(x, y float32) { movedCalls++ }),
		)
	}, 220, 140)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	b := bubble.Bounds()
	if b.W != 48 || b.H != 48 {
		t.Fatalf("FloatingBubble 应48×48，got %+v", b)
	}
	bg := uiuxBubblePixel(tt, ui.Rect{X: b.X + 100, Y: b.Y}) // 窗口内、气泡外白底
	rest := uiuxBubbleRGB{22, 119, 255}                      // Light Primary
	if got := uiuxBubblePixel(tt, b); got != rest {
		t.Fatalf("初始气泡主色=%06x，want %06x（采样区应纯底色）", got.hex(), rest.hex())
	}
	if bg != (uiuxBubbleRGB{255, 255, 255}) {
		t.Fatalf("浅色页面背景=%06x，want ffffff", bg.hex())
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("FloatingBubble 初始静止不应请求帧")
	}
	dimmed := uiuxBubbleBlend(rest, bg, 0.8)
	center := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.FingerDown(center)
	tt.Frame()
	if got := uiuxBubblePixel(tt, bubble.Bounds()); got != rest {
		t.Fatalf("按下未拖动不应立即变浅，got %06x", got.hex())
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("按下未拖动不应启动 opacity 动画")
	}

	// filterTaps：dx/dy都<3时不进入active，不移动、不变浅、不回调。
	small := ui.Point{X: center.X + 2, Y: center.Y + 2}
	tt.FingerMove(small)
	tt.Frame()
	if got := uiuxBubblePixel(tt, bubble.Bounds()); got != rest {
		t.Fatalf("移动2px在3px阈值内不应变浅，got %06x", got.hex())
	}
	if mv := bubble.Bounds(); mv != b {
		t.Fatalf("阈值内气泡不应移动：before=%+v after=%+v", b, mv)
	}
	if movedCalls != 0 || clicked != 0 || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("阈值内不应回调/启动动画/点击：movedCalls=%d clicked=%d anim=%v frame=%v", movedCalls, clicked, tt.Animating(), tt.FrameRequested())
	}

	// 同一手势继续移到+6px：越过3px拖动阈值，opacity 0.8开始150ms CSS ease。
	tt.FingerMove(ui.Point{X: center.X, Y: center.Y + 6})
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("开始拖动（opacity 1→.8）应启动150ms过渡并请求帧")
	}
	if movedCalls != 1 {
		t.Fatalf("开始拖动应回调onOffsetChange一次，got %d", movedCalls)
	}
	bNow := bubble.Bounds()
	first := uiuxBubblePixel(tt, bNow)
	if first == rest || first == dimmed {
		t.Fatalf("拖动首帧 opacity 已到终态/未开始：%06x（rest %06x dimmed %06x）", first.hex(), rest.hex(), dimmed.hex())
	}
	samples := []uiuxBubbleRGB{first}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, uiuxBubblePixel(tt, bubble.Bounds()))
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("拖动 opacity 过渡超过30帧仍未停稳")
	}
	final := samples[len(samples)-1]
	if final != dimmed {
		t.Fatalf("拖动停稳气泡=%06x，want %06x（Primary×.8叠白）", final.hex(), dimmed.hex())
	}
	hasMid, sawNotDim := false, false
	for _, got := range samples {
		if got != rest && got != dimmed {
			hasMid = true
		}
		if got != dimmed {
			sawNotDim = true
		}
	}
	if !hasMid || !sawNotDim {
		t.Fatalf("拖动应经过非终态中间帧：%v", samples)
	}
	// 拖动中主色变更应符合白底合成：G从119向146过渡，不应整块变透明/变黑。
	if final.g <= rest.g || final.g >= bg.g {
		t.Fatalf("拖动终态绿色通道=%d，应位于主色%d与白底%d之间", final.g, rest.g, bg.g)
	}

	// 松手：opacity .8→1的150ms回程，中途有中间色，最后完全恢复原主色。
	tt.FingerUp(ui.Point{X: center.X, Y: center.Y + 6})
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("松手 opacity .8→1应启动150ms回程")
	}
	backFirst := uiuxBubblePixel(tt, bubble.Bounds())
	if backFirst == rest || backFirst == dimmed {
		t.Fatalf("松手首帧应处于回程中间，got %06x", backFirst.hex())
	}
	back := []uiuxBubbleRGB{backFirst}
	for i := 0; i < 30 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		back = append(back, uiuxBubblePixel(tt, bubble.Bounds()))
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("松手 opacity 回程超过30帧仍未停稳")
	}
	if got := back[len(back)-1]; got != rest {
		t.Fatalf("松手停稳气泡=%06x，want 主色%06x", got.hex(), rest.hex())
	}
	backHasMid := false
	for _, got := range back {
		if got != rest && got != dimmed {
			backHasMid = true
		}
	}
	if !backHasMid {
		t.Fatalf("松手回程应经过中间色：%v", back)
	}
	if clicked != 0 {
		t.Fatalf("拖动松手应被filterTaps抑制点击，clicked=%d", clicked)
	}
	if got := uiuxBubblePixel(tt, bubble.Bounds()); got != rest {
		t.Fatalf("回程结束后气泡主色未恢复：%06x", got.hex())
	}
}

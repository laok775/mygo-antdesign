package antmobile

import (
	"bytes"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSwiperIndicatorColorOptions(t *testing.T) {
	newTT := func(page *ui.Signal[int], opts ...SwiperOption) *ui.Tester {
		all := append([]SwiperOption{SwiperHeightDIP(120), SwiperLoop(true)}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Swiper(page, 3, func(i int) {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Hex("#204060")))
			}, all...)
		}, 390, 120)
		tt.Frame()
		return tt
	}
	near := func(v, want float32) bool { return math.Abs(float64(v-want)) <= 0.01 }
	isWhite := func(px color.RGBA) bool {
		return px.R == 255 && px.G == 255 && px.B == 255 && px.A == 255
	}
	isRed := func(px color.RGBA) bool { return px.R == 255 && px.G == 0 && px.B == 0 }

	basePage := ui.NewSignal(0)
	def := newTT(basePage)
	defer def.Close()
	same := newTT(ui.NewSignal(0), SwiperIndicatorColor(s.Color{}), SwiperIndicatorWhite(false))
	defer same.Close()
	if !bytes.Equal(def.Image().Pix, same.Image().Pix) {
		t.Fatal("SwiperIndicatorColor(零色)+SwiperIndicatorWhite(false) 应与默认整图一致")
	}
	dinfo, ok := def.AccessByRole(ui.RoleStatus, "第 1 / 3 页")
	if !ok || !near(dinfo.Bounds.W, 25) || !near(dinfo.Bounds.H, 3) {
		t.Fatalf("Swiper 默认指示器应为 25×3 RoleStatus: ok=%v bounds=%+v", ok, dinfo.Bounds)
	}
	base := def.Image().RGBAAt(10, 10)
	if base.R != 32 || base.G != 64 || base.B != 96 {
		t.Fatalf("测试页面底色应为 #204060: %v", base)
	}
	dx, dy := int(dinfo.Bounds.X+6), int(dinfo.Bounds.Y+1)
	defActive := def.Image().RGBAAt(dx, dy)
	if isWhite(defActive) || isRed(defActive) {
		t.Fatalf("默认指示器激活点应为主题主色而非白/红: %v", defActive)
	}

	whitePage := ui.NewSignal(0)
	white := newTT(whitePage, SwiperIndicatorWhite(true))
	defer white.Close()
	winfo, ok := white.AccessByRole(ui.RoleStatus, "第 1 / 3 页")
	if !ok || !near(winfo.Bounds.W, 25) || !near(winfo.Bounds.H, 3) {
		t.Fatalf("White 指示器应保留 25×3: ok=%v bounds=%+v", ok, winfo.Bounds)
	}
	wx, wy := int(winfo.Bounds.X), int(winfo.Bounds.Y)
	if !isWhite(white.Image().RGBAAt(wx+6, wy+1)) {
		t.Fatalf("White 激活点应为纯白: %v", white.Image().RGBAAt(wx+6, wy+1))
	}
	wi := white.Image().RGBAAt(wx+17, wy+1)
	if wi.R <= base.R || wi.G <= base.G || wi.B <= base.B || isWhite(wi) {
		t.Fatalf("White 非激活点应为深底上的 α0.5 白: base=%v inactive=%v", base, wi)
	}
	whitePage.Set(1)
	white.Frame()
	if _, ok := white.AccessByRole(ui.RoleStatus, "第 2 / 3 页"); !ok {
		t.Fatal("翻到第 2 页后应保留 RoleStatus 页码名")
	}
	if !isWhite(white.Image().RGBAAt(wx+17, wy+1)) {
		t.Fatalf("第 2 页激活白点应移到第二圆点 x+17: %v", white.Image().RGBAAt(wx+17, wy+1))
	}
	if isWhite(white.Image().RGBAAt(wx+6, wy+1)) {
		t.Fatal("第 2 页时原第一圆点应变回半透明白")
	}

	red := newTT(ui.NewSignal(0), SwiperIndicatorColor(s.Hex("#ff0000")))
	defer red.Close()
	rinfo, ok := red.AccessByRole(ui.RoleStatus, "第 1 / 3 页")
	if !ok || !near(rinfo.Bounds.W, 25) || !near(rinfo.Bounds.H, 3) {
		t.Fatalf("自定义色指示器应保留 25×3: ok=%v bounds=%+v", ok, rinfo.Bounds)
	}
	rx, ry := int(rinfo.Bounds.X), int(rinfo.Bounds.Y)
	if got := red.Image().RGBAAt(rx+6, ry+1); !isRed(got) {
		t.Fatalf("自定义红激活点应为 #ff0000: %v", got)
	}
	ri := red.Image().RGBAAt(rx+17, ry+1)
	if ri.R <= ri.G || ri.R <= ri.B {
		t.Fatalf("自定义红非激活点应为红 α0.5: %v", ri)
	}

	override := newTT(ui.NewSignal(0), SwiperIndicatorWhite(true), SwiperIndicatorColor(s.Hex("#ff0000")))
	defer override.Close()
	oinfo, ok := override.AccessByRole(ui.RoleStatus, "第 1 / 3 页")
	if !ok {
		t.Fatal("红+White 组合应保留指示器 RoleStatus")
	}
	if got := override.Image().RGBAAt(int(oinfo.Bounds.X+6), int(oinfo.Bounds.Y+1)); !isRed(got) {
		t.Fatalf("非零 SwiperIndicatorColor 应覆盖 White 预设: %v", got)
	}
}

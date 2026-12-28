package antmobile

import (
	"bytes"
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobilePageIndicatorVerticalWhite(t *testing.T) {
	newTT := func(page *ui.Signal[int], opts ...PageIndicatorOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Box().Style(s.Width(80), s.Height(80), s.Background(s.Hex("#204060"))).Children(func() {
				PageIndicator(page, 5, opts...)
			})
		}, 100, 100)
		tt.Frame()
		return tt
	}
	isWhite := func(px color.RGBA) bool {
		return px.R == 255 && px.G == 255 && px.B == 255 && px.A == 255
	}
	near := func(v, want float32) bool { return math.Abs(float64(v-want)) <= 0.01 }

	pageA := ui.NewSignal(0)
	def := newTT(pageA)
	defer def.Close()
	falseTT := newTT(ui.NewSignal(0), PageIndicatorVertical(false), PageIndicatorWhite(false))
	defer falseTT.Close()
	vert := newTT(ui.NewSignal(0), PageIndicatorVertical(true))
	defer vert.Close()
	white := newTT(ui.NewSignal(0), PageIndicatorWhite(true))
	defer white.Close()
	both := newTT(ui.NewSignal(0), PageIndicatorVertical(true), PageIndicatorWhite(true))
	defer both.Close()
	if !bytes.Equal(def.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("PageIndicatorVertical(false)+PageIndicatorWhite(false) 应与默认整图一致")
	}
	if bytes.Equal(def.Image().Pix, vert.Image().Pix) || bytes.Equal(def.Image().Pix, white.Image().Pix) {
		t.Fatal("vertical 或 white 应与默认颜色/方向画面不同")
	}
	defInfo, ok := def.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	if !ok || !near(defInfo.Bounds.W, 37) || !near(defInfo.Bounds.H, 3) {
		t.Fatalf("默认应为横向 37×3: ok=%v bounds=%+v", ok, defInfo.Bounds)
	}
	vertInfo, ok := vert.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	if !ok || !near(vertInfo.Bounds.W, 3) || !near(vertInfo.Bounds.H, 37) {
		t.Fatalf("纵向应为 3×37: ok=%v bounds=%+v", ok, vertInfo.Bounds)
	}
	base := def.Image().RGBAAt(79, 79)
	if isWhite(base) {
		t.Fatal("测试底色不应为白")
	}
	whiteInfo, ok := white.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	if !ok {
		t.Fatal("white 模式应保留 RoleStatus/第1页名")
	}
	wb := whiteInfo.Bounds
	whiteActive := white.Image().RGBAAt(int(wb.X)+6, int(wb.Y)+1)
	whiteInactive := white.Image().RGBAAt(int(wb.X)+18, int(wb.Y)+1)
	if !isWhite(whiteActive) {
		t.Fatalf("white 激活点应为纯白: %v", whiteActive)
	}
	if whiteInactive.R <= base.R || whiteInactive.G <= base.G || whiteInactive.B <= base.B || isWhite(whiteInactive) {
		t.Fatalf("white 非激活点应为底上 α0.5 白（比底亮且非纯白）: base=%v inactive=%v", base, whiteInactive)
	}
	bothInfo, ok := both.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	if !ok || !near(bothInfo.Bounds.W, 3) || !near(bothInfo.Bounds.H, 37) {
		t.Fatalf("白+纵向应为 3×37: ok=%v bounds=%+v", ok, bothInfo.Bounds)
	}
	bb := bothInfo.Bounds
	bothActive := both.Image().RGBAAt(int(bb.X)+1, int(bb.Y)+6)
	bothInactive := both.Image().RGBAAt(int(bb.X)+1, int(bb.Y)+18)
	if !isWhite(bothActive) || bothInactive.R <= base.R || bothInactive.G <= base.G ||
		bothInactive.B <= base.B || isWhite(bothInactive) {
		t.Fatalf("白+纵向上/下点颜色不符: active=%v inactive=%v", bothActive, bothInactive)
	}

	// PageIndicatorColor 自定义色优先于 White。
	redPage := ui.NewSignal(0)
	redTT := newTT(redPage, PageIndicatorWhite(true), PageIndicatorColor(s.Hex("#ff0000")))
	defer redTT.Close()
	rb, _ := redTT.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	redActive := redTT.Image().RGBAAt(int(rb.Bounds.X)+6, int(rb.Bounds.Y)+1)
	redInactive := redTT.Image().RGBAAt(int(rb.Bounds.X)+18, int(rb.Bounds.Y)+1)
	if redActive.R != 255 || redActive.G != 0 || redActive.B != 0 {
		t.Fatalf("自定义红色应覆盖 White 的激活色: %v", redActive)
	}
	if redInactive.R <= redInactive.G || redInactive.R <= redInactive.B {
		t.Fatalf("自定义红非激活点应为红 α0.5: %v", redInactive)
	}

	// 纵向时 DIP 的 current 作用于高度、total 作用于宽。
	dipPage := ui.NewSignal(0)
	dipTT := newTT(dipPage, PageIndicatorVertical(true), PageIndicatorDIP(4, 16))
	defer dipTT.Close()
	db, ok := dipTT.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	if !ok || !near(db.Bounds.W, 4) || !near(db.Bounds.H, 44) {
		t.Fatalf("vertical+DIP(4,16) 应为 4×44: ok=%v bounds=%+v", ok, db.Bounds)
	}

	// 动态页码切换激活段位置且保留 RoleStatus 名称；白点位置随页码变化。
	pageDyn := ui.NewSignal(0)
	dyn := newTT(pageDyn, PageIndicatorVertical(true), PageIndicatorWhite(true))
	defer dyn.Close()
	b0, _ := dyn.AccessByRole(ui.RoleStatus, "第 1 / 5 页")
	dynB := b0.Bounds
	pageDyn.Set(2)
	dyn.Frame()
	info2, ok := dyn.AccessByRole(ui.RoleStatus, "第 3 / 5 页")
	if !ok || !near(info2.Bounds.W, 3) || !near(info2.Bounds.H, 37) {
		t.Fatalf("page2 标签/尺寸不符: ok=%v bounds=%+v", ok, info2.Bounds)
	}
	if isWhite(dyn.Image().RGBAAt(int(dynB.X)+1, int(dynB.Y)+6)) {
		t.Fatal("page2 时顶部原激活点应变回半透明白")
	}
	if !isWhite(dyn.Image().RGBAAt(int(dynB.X)+1, int(dynB.Y)+18)) {
		t.Fatal("page2 时激活白点应位于第三段中心 y=18")
	}
	pageDyn.Set(4)
	dyn.Frame()
	if info4, ok := dyn.AccessByRole(ui.RoleStatus, "第 5 / 5 页"); !ok || !near(info4.Bounds.H, 37) {
		t.Fatalf("page4 标签/尺寸不符: ok=%v info=%+v", ok, info4)
	}
	if !isWhite(dyn.Image().RGBAAt(int(dynB.X)+1, int(dynB.Y)+30)) {
		t.Fatal("page4 时激活白点应位于第五段中心 y=30")
	}
}

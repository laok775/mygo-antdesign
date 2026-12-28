package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSpaceWrap(t *testing.T) {
	spaceBoxes := func(opts ...SpaceOption) ui.Element {
		outer := ui.Box().Style(s.Width(190), s.AlignSelf(s.Start))
		outer.Children(func() {
			all := append([]SpaceOption{SpaceBlock(true), SpaceGap(2)}, opts...)
			Space(func() {
				for _, name := range []string{"项甲", "项乙", "项丙"} {
					ui.Box().Style(s.Width(80), s.Height(24), s.Background(s.Palette.Accent)).Children(func() {
						ui.Text(name)
					})
				}
			}, all...)
		})
		return outer
	}
	def := ui.NewTester(func() { Apply(Light()); spaceBoxes() }, 300, 180)
	explicitFalse := ui.NewTester(func() { Apply(Light()); spaceBoxes(SpaceWrap(false)) }, 300, 180)
	wrapped := ui.NewTester(func() { Apply(Light()); spaceBoxes(SpaceWrap(true)) }, 300, 180)
	defer def.Close()
	defer explicitFalse.Close()
	defer wrapped.Close()
	def.Frame()
	explicitFalse.Frame()
	wrapped.Frame()
	if !bytes.Equal(def.Image().Pix, explicitFalse.Image().Pix) {
		t.Fatal("SpaceWrap(false) 应与未传整图完全一致")
	}
	if bytes.Equal(def.Image().Pix, wrapped.Image().Pix) {
		t.Fatal("SpaceWrap(true) 在有界宽度 190 下应改变折行布局")
	}
	a, aok := def.Find("项甲")
	b, bok := def.Find("项乙")
	c, cok := def.Find("项丙")
	if !aok || !bok || !cok {
		t.Fatal("默认 Space 应显示项甲/项乙/项丙")
	}
	if math.Abs(float64(a.Y-b.Y)) > 0.01 || math.Abs(float64(a.Y-c.Y)) > 0.01 {
		t.Fatalf("默认三块应同一行: 甲=%+v 乙=%+v 丙=%+v", a, b, c)
	}
	wa, wok := wrapped.Find("项甲")
	wb, wbok := wrapped.Find("项乙")
	wc, wcok := wrapped.Find("项丙")
	if !wok || !wbok || !wcok {
		t.Fatal("换行 Space 应显示项甲/项乙/项丙")
	}
	if math.Abs(float64(wa.Y-wb.Y)) > 0.01 {
		t.Fatalf("甲/乙应留在第一行: 甲=%+v 乙=%+v", wa, wb)
	}
	if math.Abs(float64(wc.Y-wa.Y-32)) > 0.01 {
		t.Fatalf("丙应在第二行且行距=24高+8gap: 甲=%+v 丙=%+v", wa, wc)
	}
	if math.Abs(float64(wc.X-wa.X)) > 0.01 {
		t.Fatalf("第二行应从行首对齐（丙X=甲X）: 甲=%+v 丙=%+v", wa, wc)
	}
	if math.Abs(float64(wb.X-wa.X-88)) > 0.01 {
		t.Fatalf("首行列间距应为80宽+8gap: 甲=%+v 乙=%+v", wa, wb)
	}

	vertical := func(wrap bool) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Box().Style(s.Width(190), s.Height(180), s.AlignSelf(s.Start)).Children(func() {
				Space(func() {
					ui.Text("纵一")
					ui.Text("纵二")
					ui.Text("纵三")
				}, SpaceVertical(true), SpaceGap(1.5), SpaceWrap(wrap))
			})
		}, 300, 220)
		return tt
	}
	vdef := vertical(false)
	vwrap := vertical(true)
	defer vdef.Close()
	defer vwrap.Close()
	vdef.Frame()
	vwrap.Frame()
	if !bytes.Equal(vdef.Image().Pix, vwrap.Image().Pix) {
		t.Fatal("纵向 Space 的 SpaceWrap(true) 应与默认整图一致（上游 wrap 只作用横向）")
	}
}

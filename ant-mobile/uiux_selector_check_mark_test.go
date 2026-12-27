package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSelectorShowCheckMark(t *testing.T) {
	build := func(opts ...SelectorOption) (*ui.Tester, *ui.Signal[int]) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Selector(selected, []string{"选项甲", "选项乙"}, opts...)
		}, 300, 120)
		tt.Frame()
		return tt, selected
	}
	defaultTT, defaultSel := build()
	defer defaultTT.Close()
	shownTT, shownSel := build(SelectorShowCheckMark(true))
	defer shownTT.Close()
	hiddenTT, hiddenSel := build(SelectorShowCheckMark(false))
	defer hiddenTT.Close()
	if defaultSel.Get() != 0 || shownSel.Get() != 0 || hiddenSel.Get() != 0 {
		t.Fatal("三个 Selector 初始都应选中第一项")
	}
	if !bytes.Equal(defaultTT.Image().Pix, shownTT.Image().Pix) {
		t.Fatal("SelectorShowCheckMark(true) 应与默认逐像素一致")
	}
	tok := Light()
	primaryCount := func(tt *ui.Tester, bounds ui.Rect) int {
		img := tt.Image()
		right, bottom := int(bounds.X+bounds.W), int(bounds.Y+bounds.H)
		n := 0
		// 选中项右下角三角范围；避开左侧可能重叠的文字主色。
		for y := bottom - 16; y < bottom; y++ {
			for x := right - 15; x < right; x++ {
				px := img.RGBAAt(x, y)
				if px.R == tok.Primary.R && px.G == tok.Primary.G && px.B == tok.Primary.B {
					n++
				}
			}
		}
		return n
	}
	firstInfo, ok := defaultTT.AccessByRole(ui.RoleListItem, "选项甲")
	if !ok || !firstInfo.Selected || firstInfo.Bounds.W <= 0 || firstInfo.Bounds.H <= 0 {
		t.Fatalf("默认选中项缺少可访问 selected 或 bounds: ok=%v info=%+v", ok, firstInfo)
	}
	shownInfo, ok := shownTT.AccessByRole(ui.RoleListItem, "选项甲")
	if !ok || !shownInfo.Selected {
		t.Fatal("显式 showCheckMark=true 应保持第一项选中")
	}
	hiddenInfo, ok := hiddenTT.AccessByRole(ui.RoleListItem, "选项甲")
	if !ok || !hiddenInfo.Selected || !hiddenInfo.Focusable {
		t.Fatalf("隐藏勾选不应移除 Selected/Focusable: ok=%v info=%+v", ok, hiddenInfo)
	}
	defaultPixels := primaryCount(defaultTT, firstInfo.Bounds)
	shownPixels := primaryCount(shownTT, shownInfo.Bounds)
	hiddenPixels := primaryCount(hiddenTT, hiddenInfo.Bounds)
	if defaultPixels < 20 || shownPixels < 20 {
		t.Fatalf("默认/true 的右下角应有主色勾选三角: default=%d true=%d", defaultPixels, shownPixels)
	}
	if hiddenPixels != 0 {
		t.Fatalf("showCheckMark=false 不应再绘右下角主色勾选三角: primaryPixels=%d", hiddenPixels)
	}
	// 勾选消失但选中项 Wathet 底仍在（取左上内部，远离文字与三角）。
	for _, tc := range []struct {
		name string
		tt   *ui.Tester
		r    ui.Rect
	}{
		{"default", defaultTT, firstInfo.Bounds},
		{"true", shownTT, shownInfo.Bounds},
		{"false", hiddenTT, hiddenInfo.Bounds},
	} {
		px := tc.tt.Image().RGBAAt(int(tc.r.X+tc.r.W/2), int(tc.r.Y)+3)
		if px.R != tok.Wathet.R || px.G != tok.Wathet.G || px.B != tok.Wathet.B {
			t.Errorf("%s 选中项 Wathet 底不应因隐藏勾选改变: got=%v want=%v", tc.name, px, tok.Wathet)
		}
	}
	if !hiddenTT.HasText("选项甲") || !hiddenTT.HasText("选项乙") {
		t.Fatal("隐藏勾选不应影响选项文案")
	}
	if err := hiddenTT.Click("选项乙"); err != nil {
		t.Fatalf("隐藏勾选后点击选项乙失败: %v", err)
	}
	hiddenTT.Frame()
	if hiddenSel.Get() != 1 {
		t.Fatalf("隐藏勾选后点击应仍选中选项乙: got=%d", hiddenSel.Get())
	}
	jia, _ := hiddenTT.AccessByRole(ui.RoleListItem, "选项甲")
	yi, ok := hiddenTT.AccessByRole(ui.RoleListItem, "选项乙")
	if !ok || !yi.Selected || jia.Selected {
		t.Fatalf("点击后 Selected 应从甲迁移到乙: 甲=%v 乙=%+v", jia.Selected, yi)
	}
	if got := primaryCount(hiddenTT, yi.Bounds); got != 0 {
		t.Fatalf("新选中项选项乙也不应出现勾选三角: primaryPixels=%d", got)
	}
}

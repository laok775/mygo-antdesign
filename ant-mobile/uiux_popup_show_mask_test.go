package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobilePopupShowMask(t *testing.T) {
	newTT := func(opts ...PopupOption) (*ui.Tester, *ui.Signal[bool], *int) {
		t.Helper()
		open := ui.NewSignal(true)
		closed := new(int)
		all := append([]PopupOption{PopupOnClose(func() { (*closed)++ }), PopupCloseOnMaskClick(true)}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Popup(open, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("弹层内容")
				})
			}, all...)
		}, 390, 240)
		tt.Frame()
		tt.Frame()
		return tt, open, closed
	}
	defTT, defOpen, defClosed := newTT()
	defer defTT.Close()
	trueTT, trueOpen, trueClosed := newTT(PopupShowMask(true))
	defer trueTT.Close()
	falseTT, falseOpen, falseClosed := newTT(PopupShowMask(false))
	defer falseTT.Close()
	di, ti, fi := defTT.Image(), trueTT.Image(), falseTT.Image()

	// 默认 mask=true 与显式 true 整图一致；false 整图不同但正文矩形不变。
	if !bytes.Equal(di.Pix, ti.Pix) {
		t.Fatal("PopupShowMask(true) 应与未传（默认 true）整图一致")
	}
	if bytes.Equal(di.Pix, fi.Pix) {
		t.Fatal("PopupShowMask(false) 应与默认有差异")
	}
	dr, ok := defTT.Find("弹层内容")
	if !ok {
		t.Fatal("默认 Popup 应显示正文")
	}
	tr, ok := trueTT.Find("弹层内容")
	if !ok || tr != dr {
		t.Fatalf("PopupShowMask(true) 正文矩形应不变: got=%+v want=%+v", tr, dr)
	}
	fr, ok := falseTT.Find("弹层内容")
	if !ok || fr != dr {
		t.Fatalf("PopupShowMask(false) 正文矩形应不变: got=%+v want=%+v", fr, dr)
	}

	// 390×240、正文80高贴底（y=160..239）：差异只能是正文上方遮罩区
	// 390×160=62400 像素，不能改正文/底边/文本位置。
	n, minX, minY, maxX, maxY := 0, 999, 999, -1, -1
	for y := 0; y < di.Bounds().Dy(); y++ {
		for x := 0; x < di.Bounds().Dx(); x++ {
			if di.RGBAAt(x, y) != fi.RGBAAt(x, y) {
				n++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if n != 62400 || minX != 0 || maxX != 389 || minY != 0 || maxY != 159 {
		t.Fatalf("默认/false 差异应恰为上方390×160遮罩区: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	dp, fp := di.RGBAAt(10, 10), fi.RGBAAt(10, 10)
	if dp.R != 115 || dp.G != 115 || dp.B != 115 || dp.A != 255 {
		t.Fatalf("默认遮罩(10,10)应为55%%黑叠白(115,115,115): %+v", dp)
	}
	if fp.R != 255 || fp.G != 255 || fp.B != 255 || fp.A != 255 {
		t.Fatalf("PopupShowMask(false) 遮罩区应露出白底: %+v", fp)
	}
	for _, pt := range [][2]int{{10, 160}, {195, 160}, {195, 200}, {389, 239}} {
		if di.RGBAAt(pt[0], pt[1]) != fi.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("正文区域(%d,%d)不应改变: def=%+v false=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), fi.RGBAAt(pt[0], pt[1]))
		}
	}

	// closeOnMask=true 时：默认/显式 true 点(20,20)遮罩关闭并 OnClose 一次；
	// false 同位置不关闭也不触发 OnClose。
	defTT.ClickAt(ui.Point{X: 20, Y: 20})
	defTT.Frame()
	if defOpen.Get() || *defClosed != 1 {
		t.Fatalf("默认点遮罩应关闭一次: open=%v closed=%d", defOpen.Get(), *defClosed)
	}
	trueTT.ClickAt(ui.Point{X: 20, Y: 20})
	trueTT.Frame()
	if trueOpen.Get() || *trueClosed != 1 {
		t.Fatalf("PopupShowMask(true) 点遮罩应关闭一次: open=%v closed=%d", trueOpen.Get(), *trueClosed)
	}
	falseTT.ClickAt(ui.Point{X: 20, Y: 20})
	falseTT.Frame()
	if !falseOpen.Get() || *falseClosed != 0 {
		t.Fatalf("PopupShowMask(false) 点原遮罩区不应关闭: open=%v closed=%d", falseOpen.Get(), *falseClosed)
	}

	// false 下保留关闭图标：可读屏定位并点击关闭（OnClose 一次）。
	iconTT, iconOpen, iconClosed := newTT(PopupShowMask(false), PopupShowCloseIcon(true))
	defer iconTT.Close()
	if _, ok := iconTT.AccessByRole(ui.RoleButton, loc().Close); !ok {
		t.Fatal("PopupShowMask(false) 应保留关闭图标按钮")
	}
	if err := iconTT.Click(loc().Close); err != nil {
		t.Fatalf("PopupShowMask(false) 下关闭图标应可点: %v", err)
	}
	iconTT.Frame()
	if iconOpen.Get() || *iconClosed != 1 {
		t.Fatalf("PopupShowMask(false) 下点关闭图标应关闭: open=%v closed=%d", iconOpen.Get(), *iconClosed)
	}

	// false 下正文仍可交互：内容按钮点击一次，弹层不关闭。
	contentClicks := 0
	btnOpen := ui.NewSignal(true)
	btnTT := ui.NewTester(func() {
		Apply(Light())
		Popup(btnOpen, func() {
			ui.ButtonBase().Style(s.Width(s.Fill), s.Height(80)).Label("弹层按钮").
				Children(func() { ui.Text("弹层按钮") }).OnClick(func() { contentClicks++ })
		}, PopupShowMask(false))
	}, 390, 240)
	defer btnTT.Close()
	btnTT.Frame()
	btnTT.Frame()
	if err := btnTT.Click("弹层按钮"); err != nil {
		t.Fatalf("PopupShowMask(false) 下正文按钮应可点: %v", err)
	}
	btnTT.Frame()
	if contentClicks != 1 || !btnOpen.Get() {
		t.Fatalf("PopupShowMask(false) 下内容按钮应触发一次且弹层仍开: clicks=%d open=%v", contentClicks, btnOpen.Get())
	}

	// CenterPopup 共用 Popup 的 Mask 路径：false 同样不画遮罩，也不响应遮罩点击。
	centerOpen := ui.NewSignal(true)
	centerClosed := 0
	centerTT := ui.NewTester(func() {
		Apply(Light())
		CenterPopup(centerOpen, func() { ui.Text("居中弹层内容") },
			PopupShowMask(false), PopupCloseOnMaskClick(true), PopupOnClose(func() { centerClosed++ }))
	}, 390, 240)
	defer centerTT.Close()
	centerTT.Frame()
	centerTT.Frame()
	if _, ok := centerTT.Find("居中弹层内容"); !ok {
		t.Fatal("CenterPopup PopupShowMask(false) 应仍显示内容")
	}
	cimg := centerTT.Image()
	if cp := cimg.RGBAAt(10, 10); cp.R != 255 || cp.G != 255 || cp.B != 255 || cp.A != 255 {
		t.Fatalf("CenterPopup PopupShowMask(false) 左上应露白底，实际 %+v", cp)
	}
	centerTT.ClickAt(ui.Point{X: 20, Y: 20})
	centerTT.Frame()
	if !centerOpen.Get() || centerClosed != 0 {
		t.Fatalf("CenterPopup PopupShowMask(false) 点原遮罩区不应关闭: open=%v closed=%d", centerOpen.Get(), centerClosed)
	}
}

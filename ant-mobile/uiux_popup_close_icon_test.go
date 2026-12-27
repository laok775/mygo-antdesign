package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobilePopupCloseIcon(t *testing.T) {
	newTT := func(center bool, opts ...PopupOption) (*ui.Tester, *ui.Signal[bool], *int) {
		t.Helper()
		open := ui.NewSignal(true)
		closed := new(int)
		all := append([]PopupOption{PopupShowCloseIcon(true), PopupOnClose(func() { (*closed)++ })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			content := func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(80), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("弹层内容")
				})
			}
			if center {
				CenterPopup(open, content, all...)
			} else {
				Popup(open, content, all...)
			}
		}, 390, 240)
		tt.Frame()
		tt.Frame()
		return tt, open, closed
	}
	diff := func(a, b *ui.Tester) (n, minX, minY, maxX, maxY int) {
		t.Helper()
		ai, bi := a.Image(), b.Image()
		minX, minY, maxX, maxY = 999, 999, -1, -1
		for y := 0; y < ai.Bounds().Dy(); y++ {
			for x := 0; x < ai.Bounds().Dx(); x++ {
				if ai.RGBAAt(x, y) != bi.RGBAAt(x, y) {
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
		return
	}

	defTT, _, _ := newTT(false)
	defer defTT.Close()
	emptyTT, _, _ := newTT(false, PopupCloseIcon(""))
	defer emptyTT.Close()
	invalidTT, _, _ := newTT(false, PopupCloseIcon("not svg"))
	defer invalidTT.Close()
	customTT, customOpen, customClosed := newTT(false, PopupCloseIcon(IconHeartFill))
	defer customTT.Close()
	di, ci := defTT.Image(), customTT.Image()

	// 默认、显式空串、无效 SVG 全部回落默认 CloseOutline 且整图一致。
	if !bytes.Equal(di.Pix, emptyTT.Image().Pix) {
		t.Fatal("PopupCloseIcon(\"\") 应回落默认图标并与未传整图一致")
	}
	if !bytes.Equal(di.Pix, invalidTT.Image().Pix) {
		t.Fatal("PopupCloseIcon(无效SVG) 应回落默认图标整图")
	}
	if bytes.Equal(di.Pix, ci.Pix) {
		t.Fatal("PopupCloseIcon(IconHeartFill) 应替换默认关闭图标")
	}

	// 底部弹层：关闭按钮仍为右8/上8的26×26命中区；自定义只换内层18DIP图标。
	closeRect := ui.Rect{X: 356, Y: 168, W: 26, H: 26}
	dr, ok := defTT.Find(loc().Close)
	if !ok || dr != closeRect {
		t.Fatalf("默认关闭按钮矩形应不变: got=%+v want=%+v", dr, closeRect)
	}
	cr, ok := customTT.Find(loc().Close)
	if !ok || cr != closeRect {
		t.Fatalf("自定义关闭图标应保留原命中区: got=%+v want=%+v", cr, closeRect)
	}
	n, minX, minY, maxX, maxY := diff(defTT, customTT)
	// 26×26 命中区(356..381,168..193)扣4px padding后内容区(360..377,172..189)；
	// HeartFill 的可见差异193像素在 bbox(361,173)-(376,188)，不碰按钮底/位置。
	if n != 193 || minX != 361 || maxX != 376 || minY != 173 || maxY != 188 {
		t.Fatalf("HeartFill 差异应仅在关闭图标内部: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	if cp := ci.RGBAAt(370, 184); cp.R != 153 || cp.G != 153 || cp.B != 153 || cp.A != 255 {
		t.Fatalf("自定义 HeartFill 中心(370,184)应为 Weak(153,153,153): %+v", cp)
	}
	if dp := di.RGBAAt(370, 184); dp.R != 255 || dp.G != 255 || dp.B != 255 || dp.A != 255 {
		t.Fatalf("默认 CloseOutline 中心(370,184)应为空心透白: %+v", dp)
	}
	for _, pt := range [][2]int{{356, 168}, {360, 172}, {381, 193}, {389, 193}, {370, 239}} {
		if di.RGBAAt(pt[0], pt[1]) != ci.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("关闭图标区外/按钮底(%d,%d)不应改变: def=%+v custom=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), ci.RGBAAt(pt[0], pt[1]))
		}
	}
	if _, ok := customTT.AccessByRole(ui.RoleButton, loc().Close); !ok {
		t.Fatal("自定义关闭图标应保留关闭按钮角色与朗读名")
	}
	if err := customTT.Click(loc().Close); err != nil {
		t.Fatalf("自定义关闭图标应可点: %v", err)
	}
	customTT.Frame()
	if customOpen.Get() || *customClosed != 1 {
		t.Fatalf("自定义关闭图标点击应关闭并触发一次 OnClose: open=%v closed=%d", customOpen.Get(), *customClosed)
	}

	// 仅 PopupShowCloseIcon(false)/未传时不渲染关闭图标：自定义 Option 不能自行显示或改变画面。
	hiddenDef := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() { ui.Text("弹层内容") })
	}, 390, 240)
	defer hiddenDef.Close()
	hiddenDef.Frame()
	hiddenDef.Frame()
	hiddenCustom := ui.NewTester(func() {
		Apply(Light())
		Popup(ui.NewSignal(true), func() { ui.Text("弹层内容") }, PopupCloseIcon(IconHeartFill))
	}, 390, 240)
	defer hiddenCustom.Close()
	hiddenCustom.Frame()
	hiddenCustom.Frame()
	if !bytes.Equal(hiddenDef.Image().Pix, hiddenCustom.Image().Pix) {
		t.Fatal("未显示关闭图标时 PopupCloseIcon 不应改变画面")
	}
	if _, ok := hiddenDef.AccessByRole(ui.RoleButton, loc().Close); ok {
		t.Fatal("默认未开启关闭图标时不应有关闭按钮")
	}
	if _, ok := hiddenCustom.AccessByRole(ui.RoleButton, loc().Close); ok {
		t.Fatal("仅设 PopupCloseIcon 不应自动显示关闭按钮")
	}

	// CenterPopup 共用 popupCloseIcon：同一自定义图标生效、命中区与关闭回调保持。
	centerDef, _, _ := newTT(true)
	defer centerDef.Close()
	centerCustom, centerOpen, centerClosed := newTT(true, PopupCloseIcon(IconHeartFill))
	defer centerCustom.Close()
	centerRect := ui.Rect{X: 301, Y: 88, W: 26, H: 26}
	for name, tt := range map[string]*ui.Tester{"default": centerDef, "custom": centerCustom} {
		r, ok := tt.Find(loc().Close)
		if !ok || r != centerRect {
			t.Fatalf("CenterPopup %s 关闭按钮矩形应不变: got=%+v want=%+v", name, r, centerRect)
		}
	}
	cn, cminX, cminY, cmaxX, cmaxY := diff(centerDef, centerCustom)
	if cn != 193 || cminX != 306 || cmaxX != 321 || cminY != 93 || cmaxY != 108 {
		t.Fatalf("CenterPopup HeartFill 差异应仅在关闭图标内部: n=%d bbox=(%d,%d)-(%d,%d)", cn, cminX, cminY, cmaxX, cmaxY)
	}
	if err := centerCustom.Click(loc().Close); err != nil {
		t.Fatalf("CenterPopup 自定义关闭图标应可点: %v", err)
	}
	centerCustom.Frame()
	if centerOpen.Get() || *centerClosed != 1 {
		t.Fatalf("CenterPopup 自定义关闭图标点击应关闭并 OnClose 一次: open=%v closed=%d", centerOpen.Get(), *centerClosed)
	}
}

package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageUploaderDeletable(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#0000ff"/><rect width="80" height="20" fill="#ff0000"/></svg>`
	newTT := func(opts ...ImageUploaderOption) (*ui.Tester, *ui.Signal[[]ImageUploadItem], *int) {
		items := ui.NewSignalFunc([]ImageUploadItem{{ID: "a", URL: svg}}, nil)
		removed := new(int)
		all := append([]ImageUploaderOption{ImageUploaderOnRemove(func(ImageUploadItem) { (*removed)++ })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			ImageUploader(items, all...)
		}, 100, 100)
		tt.Frame()
		tt.Frame()
		return tt, items, removed
	}
	defTT, _, defRemoved := newTT()
	defer defTT.Close()
	explicitTT, _, _ := newTT(ImageUploaderDeletable(true))
	defer explicitTT.Close()
	if !bytes.Equal(defTT.Image().Pix, explicitTT.Image().Pix) {
		t.Fatal("ImageUploaderDeletable(true) 应与未传默认整图逐字节一致")
	}
	offTT, offItems, offRemoved := newTT(ImageUploaderDeletable(false))
	defer offTT.Close()
	if bytes.Equal(defTT.Image().Pix, offTT.Image().Pix) {
		t.Fatal("ImageUploaderDeletable(false) 应隐藏右上角移除角标")
	}
	di, oi := defTT.Image(), offTT.Image()
	n, minX, minY, maxX, maxY := 0, 999, 999, -1, -1
	for y := 0; y < di.Bounds().Dy(); y++ {
		for x := 0; x < di.Bounds().Dx(); x++ {
			if di.RGBAAt(x, y) != oi.RGBAAt(x, y) {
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
	if n == 0 {
		t.Fatal("隐藏移除角标应有差异像素")
	}
	// 80×80 缩略图右上角移除角标为14×14：x66..79、y0..13。
	if minX < 66 || maxX > 79 || minY < 0 || maxY > 13 {
		t.Fatalf("Deletable(false) 差异应仅限右上14×14角标区: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	dp := defTT.Image().RGBAAt(68, 2)
	op := offTT.Image().RGBAAt(68, 2)
	if dp.R >= 200 || dp.G != 0 || dp.B != 0 {
		t.Fatalf("默认(68,2)应为黑70%%角标压暗红图: %+v", dp)
	}
	if op.R != 255 || op.G != 0 || op.B != 0 {
		t.Fatalf("Deletable(false) 的(68,2)应恢复为纯红图: %+v", op)
	}
	for _, pt := range [][2]int{{40, 5}, {50, 50}, {90, 90}} {
		if di.RGBAAt(pt[0], pt[1]) != oi.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("角标区之外 (%d,%d) 不应改变: default=%+v false=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), oi.RGBAAt(pt[0], pt[1]))
		}
	}

	if _, ok := defTT.AccessByRole(ui.RoleButton, loc().ImageUploaderDelete); !ok {
		t.Fatal("默认应暴露移除图片按钮")
	}
	if _, ok := offTT.AccessByRole(ui.RoleButton, loc().ImageUploaderDelete); ok {
		t.Fatal("Deletable(false) 不应暴露移除图片按钮")
	}
	if _, ok := offTT.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); !ok {
		t.Fatal("Deletable(false) 的添加图片按钮应保持")
	}
	if err := defTT.Click(loc().ImageUploaderDelete); err != nil {
		t.Fatalf("默认移除角标应可点击: %v", err)
	}
	defTT.Frame()
	if *defRemoved != 1 {
		t.Fatalf("默认移除点击应触发一次 OnRemove: got=%d", *defRemoved)
	}
	if err := offTT.Click(loc().ImageUploaderDelete); err == nil {
		t.Fatal("Deletable(false) 下不应能找到可点击的移除按钮")
	}
	offTT.Frame()
	if *offRemoved != 0 || len(offItems.Get()) != 1 {
		t.Fatalf("Deletable(false) 下移除回调不应触发且 item 应保留: removed=%d items=%d", *offRemoved, len(offItems.Get()))
	}
}

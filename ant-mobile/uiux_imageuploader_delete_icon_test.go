package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageUploaderDeleteIcon(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#0000ff"/><rect width="80" height="20" fill="#ff0000"/></svg>`
	newTT := func(opts ...ImageUploaderOption) (*ui.Tester, *int) {
		items := ui.NewSignalFunc([]ImageUploadItem{{ID: "a", URL: svg}}, nil)
		removed := new(int)
		all := append([]ImageUploaderOption{ImageUploaderOnRemove(func(ImageUploadItem) { (*removed)++ })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			ImageUploader(items, all...)
		}, 100, 100)
		tt.Frame()
		tt.Frame()
		return tt, removed
	}
	defTT, _ := newTT()
	defer defTT.Close()
	emptyTT, _ := newTT(ImageUploaderDeleteIcon(""))
	defer emptyTT.Close()
	if !bytes.Equal(defTT.Image().Pix, emptyTT.Image().Pix) {
		t.Fatal("ImageUploaderDeleteIcon(\"\") 应回落默认 IconCloseOutline 并与未传整图一致")
	}
	invalidTT, _ := newTT(ImageUploaderDeleteIcon("not svg"))
	defer invalidTT.Close()
	if !bytes.Equal(defTT.Image().Pix, invalidTT.Image().Pix) {
		t.Fatal("ImageUploaderDeleteIcon(无效SVG) 应回落默认图标整图")
	}
	customTT, removed := newTT(ImageUploaderDeleteIcon(IconHeartFill))
	defer customTT.Close()
	if bytes.Equal(defTT.Image().Pix, customTT.Image().Pix) {
		t.Fatal("ImageUploaderDeleteIcon(IconHeartFill) 应替换默认移除图标")
	}
	di, ci := defTT.Image(), customTT.Image()
	n, minX, minY, maxX, maxY := 0, 999, 999, -1, -1
	for y := 0; y < di.Bounds().Dy(); y++ {
		for x := 0; x < di.Bounds().Dx(); x++ {
			if di.RGBAAt(x, y) != ci.RGBAAt(x, y) {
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
		t.Fatal("自定义移除图标应有差异像素")
	}
	// 14×14 角标内图标为8×8：x69..76、y3..10。
	if minX < 69 || maxX > 76 || minY < 3 || maxY > 10 {
		t.Fatalf("自定义移除图标差异应仅限8×8图标区: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	cp := ci.RGBAAt(73, 6)
	dp := di.RGBAAt(73, 6)
	if cp.R != 255 || cp.G != 255 || cp.B != 255 || cp.A != 255 {
		t.Fatalf("自定义图标(73,6)应为 LightSolid 白: %+v", cp)
	}
	if dp.R == 255 && dp.G == 255 && dp.B == 255 {
		t.Fatalf("默认图标(73,6)不应为纯白（是描边抗锯齿色）: %+v", dp)
	}
	for _, pt := range [][2]int{{68, 2}, {74, 2}, {70, 10}, {78, 12}, {40, 5}, {40, 50}} {
		if di.RGBAAt(pt[0], pt[1]) != ci.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("图标区之外（角标底/缩略图）(%d,%d) 不应改变: def=%+v custom=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), ci.RGBAAt(pt[0], pt[1]))
		}
	}
	if _, ok := customTT.AccessByRole(ui.RoleButton, loc().ImageUploaderDelete); !ok {
		t.Fatal("自定义移除图标应保留移除图片按钮与无障碍名")
	}
	if err := customTT.Click(loc().ImageUploaderDelete); err != nil {
		t.Fatalf("自定义移除图标仍应可点击: %v", err)
	}
	customTT.Frame()
	if *removed != 1 {
		t.Fatalf("自定义移除图标点击应仍触发一次 OnRemove: got=%d", *removed)
	}
}

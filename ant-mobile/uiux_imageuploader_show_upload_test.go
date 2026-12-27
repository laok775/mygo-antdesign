package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileImageUploaderShowUpload(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#0000ff"/><rect width="80" height="20" fill="#ff0000"/></svg>`
	makeItems := func(n int) []ImageUploadItem {
		out := make([]ImageUploadItem, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, ImageUploadItem{ID: string(rune('a' + i)), URL: svg})
		}
		return out
	}
	newTT := func(n int, width float32, opts ...ImageUploaderOption) (*ui.Tester, *int) {
		items := ui.NewSignalFunc(makeItems(n), nil)
		sourceCalls := new(int)
		all := append([]ImageUploaderOption{ImageUploaderSource(func(pick func(string)) { (*sourceCalls)++ })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			ImageUploader(items, all...)
		}, width, 100)
		tt.Frame()
		tt.Frame()
		return tt, sourceCalls
	}
	isWhite := func(tt *ui.Tester, x, y int) bool {
		p := tt.Image().RGBAAt(x, y)
		return p.R == 255 && p.G == 255 && p.B == 255 && p.A == 255
	}

	// 空列表：默认/显式 true 显示添加格；false 不显示也不暴露 Add 按钮。
	emptyDef, defSource := newTT(0, 100)
	defer emptyDef.Close()
	emptyTrue, _ := newTT(0, 100, ImageUploaderShowUpload(true))
	defer emptyTrue.Close()
	if !bytes.Equal(emptyDef.Image().Pix, emptyTrue.Image().Pix) {
		t.Fatal("ImageUploaderShowUpload(true) 应与未传默认整图逐字节一致")
	}
	emptyOff, offSource := newTT(0, 100, ImageUploaderShowUpload(false))
	defer emptyOff.Close()
	if bytes.Equal(emptyDef.Image().Pix, emptyOff.Image().Pix) {
		t.Fatal("ImageUploaderShowUpload(false) 应隐藏空列表的添加格")
	}
	dp := emptyDef.Image().RGBAAt(40, 40)
	if dp.R == 255 && dp.G == 255 && dp.B == 255 {
		t.Fatalf("默认添加格中心不应为白: %+v", dp)
	}
	if !isWhite(emptyOff, 40, 40) {
		t.Fatalf("ShowUpload(false) 的空列表添加格区应为空/白: %+v", emptyOff.Image().RGBAAt(40, 40))
	}
	if _, ok := emptyDef.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); !ok {
		t.Fatal("默认应暴露添加图片按钮")
	}
	if _, ok := emptyOff.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); ok {
		t.Fatal("ShowUpload(false) 不应暴露添加图片按钮")
	}
	if err := emptyDef.Click(loc().ImageUploaderAdd); err != nil {
		t.Fatalf("默认添加按钮仍应可点击: %v", err)
	}
	if *defSource != 1 {
		t.Fatalf("默认添加按钮点击应仍调用 Source 一次: got=%d", *defSource)
	}
	if err := emptyOff.Click(loc().ImageUploaderAdd); err == nil {
		t.Fatal("ShowUpload(false) 下不应能找到添加按钮")
	}
	if *offSource != 0 {
		t.Fatalf("ShowUpload(false) 点击不存在的添加按钮不应调用 Source: got=%d", *offSource)
	}

	// 一个 Item（220宽）：false 只移除第二格添加格。80×80格+12 gap → 第二格 x92..171, y0..79。
	oneDef, _ := newTT(1, 220)
	defer oneDef.Close()
	oneOff, _ := newTT(1, 220, ImageUploaderShowUpload(false))
	defer oneOff.Close()
	if bytes.Equal(oneDef.Image().Pix, oneOff.Image().Pix) {
		t.Fatal("ShowUpload(false) 有已选图时应隐藏添加格")
	}
	di, oi := oneDef.Image(), oneOff.Image()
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
		t.Fatal("隐藏添加格应有差异像素")
	}
	if minX < 92 || maxX > 171 || minY < 0 || maxY > 79 {
		t.Fatalf("ShowUpload(false) 差异应仅限第二格添加格 x92..171/y0..79: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	if p := oneDef.Image().RGBAAt(136, 40); p.R == 255 && p.G == 255 && p.B == 255 {
		t.Fatalf("默认添加格中心(136,40)不应为白: %+v", p)
	}
	if !isWhite(oneOff, 136, 40) {
		t.Fatalf("ShowUpload(false) 添加格中心(136,40)应为空/白: %+v", oneOff.Image().RGBAAt(136, 40))
	}
	for _, pt := range [][2]int{{40, 5}, {40, 40}, {40, 50}, {90, 40}, {80, 40}, {200, 40}} {
		if di.RGBAAt(pt[0], pt[1]) != oi.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("ShowUpload(false) 不应改首图/间隙/空白区 (%d,%d): def=%+v off=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), oi.RGBAAt(pt[0], pt[1]))
		}
	}
	if _, ok := oneDef.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); !ok {
		t.Fatal("有已选图时默认仍应暴露添加按钮")
	}
	if _, ok := oneOff.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); ok {
		t.Fatal("ShowUpload(false) 有已选图时不应暴露添加按钮")
	}
	if _, ok := oneOff.AccessByRole(ui.RoleButton, loc().ImageUploaderDelete); !ok {
		t.Fatal("ShowUpload(false) 不应影响已选图的移除角标")
	}

	// 已满 maxCount：默认本来就不显示添加格，因此 false 与默认整图一致。
	fullDef, _ := newTT(3, 300, ImageUploaderMaxCount(3))
	defer fullDef.Close()
	fullOff, _ := newTT(3, 300, ImageUploaderMaxCount(3), ImageUploaderShowUpload(false))
	defer fullOff.Close()
	if !bytes.Equal(fullDef.Image().Pix, fullOff.Image().Pix) {
		t.Fatal("满 maxCount 时 ShowUpload(false) 应与默认整图一致")
	}
	if _, ok := fullDef.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); ok {
		t.Fatal("满 maxCount 的默认不应有添加按钮")
	}
	if _, ok := fullOff.AccessByRole(ui.RoleButton, loc().ImageUploaderAdd); ok {
		t.Fatal("满 maxCount 的 ShowUpload(false) 不应有添加按钮")
	}
}

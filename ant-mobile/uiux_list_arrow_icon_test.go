package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileListArrowIcon(t *testing.T) {
	mk := func(arrow bool, icon string, click bool) (*ui.Tester, *int) {
		t.Helper()
		clicks := new(int)
		item := ListItem{Title: "订单详情", Extra: "查看", Arrow: arrow, ArrowIcon: icon}
		if click {
			item.OnClick = func() { (*clicks)++ }
		}
		tt := ui.NewTester(func() {
			Apply(Light())
			List([]ListItem{item})
		}, 360, 120)
		tt.Frame()
		tt.Frame()
		return tt, clicks
	}
	defTT, _ := mk(true, "", true)
	defer defTT.Close()
	emptyTT, _ := mk(true, "", true)
	defer emptyTT.Close()
	invalidTT, _ := mk(true, "not svg", true)
	defer invalidTT.Close()
	customTT, customClicks := mk(true, IconHeartFill, true)
	defer customTT.Close()
	di, ci := defTT.Image(), customTT.Image()

	// 未传 ArrowIcon 与空串、无效 SVG 都应渲染默认 RightOutline（整图一致）。
	if !bytes.Equal(di.Pix, emptyTT.Image().Pix) {
		t.Fatal("ArrowIcon 为空串时应沿用默认右箭头整图")
	}
	if !bytes.Equal(di.Pix, invalidTT.Image().Pix) {
		t.Fatal("ListItem.ArrowIcon(无效SVG) 应回落默认 RightOutline 整图")
	}
	if bytes.Equal(di.Pix, ci.Pix) {
		t.Fatal("ListItem.ArrowIcon(IconHeartFill) 应替换默认右箭头")
	}

	// 360宽、右内边距12、箭头槽 PaddingStart4+19DIP图标：HeartFill 可见差异200px
	// 在 bbox(330,17)-(346,33)，只位于既有箭头的19DIP槽（329..348）内。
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
	if n != 200 || minX != 330 || maxX != 346 || minY != 17 || maxY != 33 {
		t.Fatalf("HeartFill 差异应仅在右侧箭头槽内: n=%d bbox=(%d,%d)-(%d,%d)", n, minX, minY, maxX, maxY)
	}
	if cp := ci.RGBAAt(338, 25); cp.R != 204 || cp.G != 204 || cp.B != 204 || cp.A != 255 {
		t.Fatalf("自定义 HeartFill 中心(338,25)应为 Light(204,204,204): %+v", cp)
	}
	if dp := di.RGBAAt(338, 25); dp.R != 255 || dp.G != 255 || dp.B != 255 || dp.A != 255 {
		t.Fatalf("默认 RightOutline 中心(338,25)应为空心透白: %+v", dp)
	}
	for _, pt := range [][2]int{{350, 20}, {330, 50}, {10, 5}, {10, 20}} {
		if di.RGBAAt(pt[0], pt[1]) != ci.RGBAAt(pt[0], pt[1]) {
			t.Fatalf("箭头槽外(%d,%d)不应改变: def=%+v custom=%+v", pt[0], pt[1], di.RGBAAt(pt[0], pt[1]), ci.RGBAAt(pt[0], pt[1]))
		}
	}
	if _, ok := customTT.AccessByRole(ui.RoleButton, "订单详情"); !ok {
		t.Fatal("自定义箭头的可点击行应保留 RoleButton 与标题朗读名")
	}
	if err := customTT.Click("订单详情"); err != nil {
		t.Fatalf("自定义箭头的可点击行仍应可点: %v", err)
	}
	customTT.Frame()
	if *customClicks != 1 {
		t.Fatalf("自定义箭头行点击应仍触发一次 OnClick: clicks=%d", *customClicks)
	}

	// 非空 ArrowIcon 本身应显示箭头（上游 arrowIcon 也决定 showArrow）；
	// 但 Arrow=false/OnClick=nil 时不能因此把整行变成可点击 button。
	bareTT, _ := mk(false, "", false)
	defer bareTT.Close()
	onlyIconTT, _ := mk(false, IconHeartFill, false)
	defer onlyIconTT.Close()
	if bytes.Equal(bareTT.Image().Pix, onlyIconTT.Image().Pix) {
		t.Fatal("仅设非空 ListItem.ArrowIcon 应显示右侧箭头")
	}
	if _, ok := onlyIconTT.Find("订单详情"); !ok {
		t.Fatal("仅设 ArrowIcon 的行仍应正常显示标题")
	}
	if _, ok := bareTT.AccessByRole(ui.RoleButton, "订单详情"); ok {
		t.Fatal("未设 ArrowIcon/Arrow/OnClick 的纯展示行不应成为 RoleButton")
	}
	if _, ok := onlyIconTT.AccessByRole(ui.RoleButton, "订单详情"); ok {
		t.Fatal("仅设 ArrowIcon 不应让行自动成为可点击 RoleButton")
	}
}

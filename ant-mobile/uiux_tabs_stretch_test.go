package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileTabsStretch 对齐 antd-mobile tabs.js defaultProps stretch:true
// 与 .adm-tabs-tab-wrapper-stretch { flex:auto }：页签在内容宽基础上等分剩余
// viewport 宽度，auto/full/fixed 墨条随拉伸后的页签居中/铺满；false保留紧凑宽
// 度可在溢出时横滑；窗口 Resize 后重新分配。
func TestUIUXMobileTabsStretch(t *testing.T) {
	items := []string{"首页", "订单详情", "我的"}
	build := func(opts ...TabsOption) *ui.Tester {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Tabs(selected, items, opts...)
		}, 390, 140)
		for i := 0; i < 6; i++ {
			tt.Frame()
		}
		return tt
	}
	compact := build(TabsStretch(false))
	defer compact.Close()
	stretched := build()
	defer stretched.Close()
	explicit := build(TabsStretch(true))
	defer explicit.Close()
	if !bytes.Equal(stretched.Image().Pix, explicit.Image().Pix) {
		t.Fatal("不传 TabsStretch 应与显式 TabsStretch(true) 逐像素一致")
	}
	if bytes.Equal(compact.Image().Pix, stretched.Image().Pix) {
		t.Fatal("stretch:false 紧凑布局应与默认拉伸布局不同")
	}
	boundsFor := func(tt *ui.Tester, label string) ui.Rect {
		info, ok := tt.AccessByRole(ui.RoleTab, label)
		if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("找不到页签 %q 的 bounds: ok=%v info=%+v", label, ok, info)
		}
		return info.Bounds
	}
	var cBounds, sBounds [3]ui.Rect
	var compactTotal, stretchedTotal float32
	for i, label := range items {
		cBounds[i] = boundsFor(compact, label)
		sBounds[i] = boundsFor(stretched, label)
		compactTotal += cBounds[i].W
		stretchedTotal += sBounds[i].W
	}
	if compactTotal > 390-100 {
		t.Fatalf("紧凑布局不应占满视口: total=%.3f", compactTotal)
	}
	if math.Abs(float64(stretchedTotal-390)) > 1 {
		t.Fatalf("默认拉伸应铺满390px视口: total=%.3f bounds=%+v", stretchedTotal, sBounds)
	}
	extra := (390 - compactTotal) / float32(len(items))
	if extra < 50 {
		t.Fatalf("本样例应有明显剩余空间: compactTotal=%.3f extra=%.3f", compactTotal, extra)
	}
	for i := range items {
		if got, want := sBounds[i].W-cBounds[i].W, extra; math.Abs(float64(got-want)) > 0.25 {
			t.Fatalf("页签[%d]应在基准宽上等分剩余空间: got+%.3f want+%.3f (compact=%.3f stretch=%.3f)", i, got, want, cBounds[i].W, sBounds[i].W)
		}
		if i > 0 {
			prevRight := sBounds[i-1].X + sBounds[i-1].W
			if math.Abs(float64(sBounds[i].X-prevRight)) > 0.25 {
				t.Fatalf("拉伸页签应首尾相接: tab[%d] X=%.3f prevRight=%.3f", i, sBounds[i].X, prevRight)
			}
		}
	}
	// auto：墨条仍是文字宽（紧凑页签宽-左右24），在拉伸页签内居中。
	textGeomW := cBounds[0].W - 2*dip12
	firstBottom := int(sBounds[0].Y + sBounds[0].H)
	minX, maxX, w := uiuxMobileTabsInk(stretched, firstBottom)
	if w == 0 {
		t.Fatal("默认拉伸 auto 找不到主色墨条")
	}
	if math.Abs(float64(float32(w)-(textGeomW-2))) > 1 {
		t.Fatalf("auto 墨条实心宽应跟随文字: got=%d want≈%.1f", w, textGeomW-2)
	}
	inkCenter := float32(minX+maxX+1) / 2
	tabCenter := sBounds[0].X + sBounds[0].W/2
	if math.Abs(float64(inkCenter-tabCenter)) > 2 {
		t.Fatalf("auto 墨条应在拉伸后的页签内居中: inkCenter=%.2f tabCenter=%.2f", inkCenter, tabCenter)
	}
	// full：覆盖整个拉伸页签；fixed：固定30px几何宽并居中。
	full := build(TabsActiveLineMode(TabsActiveLineFull))
	defer full.Close()
	fullBounds := boundsFor(full, "首页")
	fMin, fMax, fw := uiuxMobileTabsInk(full, int(fullBounds.Y+fullBounds.H))
	if math.Abs(float64(fullBounds.W-sBounds[0].W)) > 0.5 {
		t.Fatalf("full 不应改变拉伸页签宽: full=%.3f stretch=%.3f", fullBounds.W, sBounds[0].W)
	}
	if fw == 0 || math.Abs(float64(float32(fw)-(fullBounds.W-2))) > 1 || math.Abs(float64(float32(fMin)-fullBounds.X)) > 2 || math.Abs(float64(float32(fMax)-(fullBounds.X+fullBounds.W-1))) > 2 {
		t.Fatalf("full 墨条应铺满拉伸后的整页签: ink=%d..%d w=%d bounds=%.2f..%.2f", fMin, fMax, fw, fullBounds.X, fullBounds.X+fullBounds.W)
	}
	fixed := build(TabsStretch(true), TabsActiveLineMode(TabsActiveLineFixed))
	defer fixed.Close()
	fixedBounds := boundsFor(fixed, "首页")
	xMin, xMax, xw := uiuxMobileTabsInk(fixed, int(fixedBounds.Y+fixedBounds.H))
	if math.Abs(float64(float32(xw)-(dip30-2))) > 1 {
		t.Fatalf("拉伸后 fixed 墨条实心宽仍约28px: got=%d", xw)
	}
	if center := float32(xMin+xMax+1) / 2; math.Abs(float64(center-(fixedBounds.X+fixedBounds.W/2))) > 2 {
		t.Fatalf("拉伸后 fixed 墨条仍应在页签中心: inkCenter=%.2f tabCenter=%.2f", center, fixedBounds.X+fixedBounds.W/2)
	}
	// 窄窗会无剩余空间：回到紧凑宽（可横滑）；再放大恢复拉伸。
	stretched.Resize(200, 140)
	for i := 0; i < 4; i++ {
		stretched.Frame()
	}
	narrow := boundsFor(stretched, "首页")
	if math.Abs(float64(narrow.W-cBounds[0].W)) > 1 {
		t.Fatalf("Resize 200 后第1页签应回到紧凑宽: got=%.3f want=%.3f", narrow.W, cBounds[0].W)
	}
	stretched.Resize(390, 140)
	for i := 0; i < 4; i++ {
		stretched.Frame()
	}
	wide := boundsFor(stretched, "首页")
	if math.Abs(float64(wide.W-sBounds[0].W)) > 1 {
		t.Fatalf("Resize 回390后第1页签应恢复拉伸宽: got=%.3f want=%.3f", wide.W, sBounds[0].W)
	}
}

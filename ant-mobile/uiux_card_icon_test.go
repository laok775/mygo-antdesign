package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCardIcon(t *testing.T) {
	newCard := func(opts ...CardOption) *ui.Tester {
		tt := ui.NewTester(func() {
			Apply(Light())
			Card(func() { ui.Text("卡片正文") }, opts...)
		}, 360, 220)
		tt.Frame()
		tt.Frame()
		return tt
	}
	titleOpts := []CardOption{CardTitle("订单卡片"), CardSubtitle("副标题说明"), CardExtra("查看")}
	plain := newCard(titleOpts...)
	defer plain.Close()
	explicitEmpty := newCard(append(append([]CardOption{}, titleOpts...), CardIcon(""))...)
	defer explicitEmpty.Close()
	if !bytes.Equal(plain.Image().Pix, explicitEmpty.Image().Pix) {
		t.Fatal("CardIcon(\"\") 应与不传逐像素一致")
	}
	clicks := 0
	withIcon := newCard(append(append([]CardOption{}, titleOpts...),
		CardIcon(IconHeartOutline))...)
	defer withIcon.Close()
	if bytes.Equal(plain.Image().Pix, withIcon.Image().Pix) {
		t.Fatal("CardIcon(IconHeartOutline) 应绘制不同的标题行")
	}
	plainTitle, ok := plain.Find("订单卡片")
	if !ok {
		t.Fatal("默认卡片应能定位订单卡片标题")
	}
	iconTitle, ok := withIcon.Find("订单卡片")
	if !ok {
		t.Fatal("带 CardIcon 的卡片应仍能定位标题")
	}
	if math.Abs(float64(iconTitle.X-plainTitle.X-26)) > 0.75 {
		t.Fatalf("18px图标+8px gap 应把标题右移26px: plain=%+v with=%+v", plainTitle, iconTitle)
	}
	if math.Abs(float64(iconTitle.Y-plainTitle.Y)) > 0.05 ||
		math.Abs(float64(iconTitle.W-plainTitle.W+26)) > 0.75 ||
		math.Abs(float64(iconTitle.H-plainTitle.H)) > 0.05 {
		t.Fatalf("图标18px不应改变标题Y/H，列宽应同步缩26px: plain=%+v with=%+v", plainTitle, iconTitle)
	}
	plainSub, _ := plain.Find("副标题说明")
	iconSub, _ := withIcon.Find("副标题说明")
	if math.Abs(float64(iconSub.X-plainSub.X-26)) > 0.75 ||
		math.Abs(float64(iconSub.Y-plainSub.Y)) > 0.05 {
		t.Fatalf("副标题应与标题同列并整体右移26px/Y不变: plain=%+v with=%+v", plainSub, iconSub)
	}
	plainExtra, _ := plain.Find("查看")
	iconExtra, _ := withIcon.Find("查看")
	if math.Abs(float64(iconExtra.X-plainExtra.X)) > 0.05 ||
		math.Abs(float64(iconExtra.Y-plainExtra.Y)) > 0.05 ||
		math.Abs(float64(iconExtra.W-plainExtra.W)) > 0.05 ||
		math.Abs(float64(iconExtra.H-plainExtra.H)) > 0.05 {
		t.Fatalf("CardIcon 不应移动右侧 extra: plain=%+v with=%+v", plainExtra, iconExtra)
	}
	plainBody, _ := plain.Find("卡片正文")
	iconBody, _ := withIcon.Find("卡片正文")
	if math.Abs(float64(iconBody.X-plainBody.X)) > 0.05 ||
		math.Abs(float64(iconBody.Y-plainBody.Y)) > 0.05 {
		t.Fatalf("CardIcon 不应改变正文位置: plain=%+v with=%+v", plainBody, iconBody)
	}
	clickable := newCard(append(append([]CardOption{}, titleOpts...),
		CardIcon(IconHeartOutline), CardOnClick(func() { clicks++ }))...)
	defer clickable.Close()
	if err := clickable.Click("订单卡片"); err != nil {
		t.Fatalf("带 CardIcon 的标题应可点击: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("点击标题应仍触发一次整卡 OnClick: clicks=%d", clicks)
	}

	// 仅 extra 的 header：左侧原本空白，图标槽所在 y 带内新增像素必须只在18px槽。
	extraOnly := newCard(CardExtra("查看"))
	defer extraOnly.Close()
	extraIcon := newCard(CardExtra("查看"), CardIcon(IconHeartOutline))
	defer extraIcon.Close()
	if bytes.Equal(extraOnly.Image().Pix, extraIcon.Image().Pix) {
		t.Fatal("仅 extra 的标题行也应因 CardIcon 绘制图标")
	}
	extraRect, ok := extraOnly.Find("查看")
	if !ok {
		t.Fatal("仅 extra 的默认卡片应能定位查看")
	}
	a, b := extraOnly.Image(), extraIcon.Image()
	bounds := a.Bounds()
	leftMax := int(math.Floor(float64(extraRect.X))) - 8
	topMax := int(math.Floor(float64(extraRect.Y))) + 20
	changed := 0
	minX, minY, maxX, maxY := bounds.Max.X, bounds.Max.Y, bounds.Min.X, bounds.Min.Y
	for y := bounds.Min.Y; y < topMax; y++ {
		for x := bounds.Min.X; x < leftMax; x++ {
			if a.RGBAAt(x, y) == b.RGBAAt(x, y) {
				continue
			}
			changed++
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
	}
	if changed == 0 {
		t.Fatal("extra 左侧应检测到 CardIcon 新增像素")
	}
	if maxX-minX+1 > 19 || maxY-minY+1 > 19 {
		t.Fatalf("新增 icon 像素范围应在18px槽内: x=[%d,%d] y=[%d,%d]", minX, maxX, minY, maxY)
	}
	if maxX >= int(math.Floor(float64(extraRect.X))) {
		t.Fatalf("CardIcon 像素不应越过 extra 位置: maxX=%d extraX=%v", maxX, extraRect.X)
	}

	// 上游 header 只在 title/extra 存在时渲染；本地同样仅 CardIcon 不创建标题行。
	bodyOnly := newCard()
	defer bodyOnly.Close()
	iconWithoutHeader := newCard(CardIcon(IconHeartOutline))
	defer iconWithoutHeader.Close()
	if !bytes.Equal(bodyOnly.Image().Pix, iconWithoutHeader.Image().Pix) {
		t.Fatal("仅有 CardIcon、无标题行内容时不应创建 header 或绘制图标")
	}
}

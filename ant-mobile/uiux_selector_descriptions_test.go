package antmobile

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestUIUXMobileSelectorDescriptions 对齐 antd-mobile Selector：option.description
// 位于标签下方（FontSizeMain/Weak）、卡片高随副文案自然增至55.2（无描述37）；
// 空串/越界不显示；选中状态、点击换项、勾选三角与多选均不受影响。
func TestUIUXMobileSelectorDescriptions(t *testing.T) {
	items := []string{"小杯", "中杯", "大杯"}
	descs := []string{"约 240ml", "约 360ml", "约 480ml"}
	build := func(opts ...SelectorOption) (*ui.Tester, *ui.Signal[int]) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			Selector(selected, items, opts...)
		}, 390, 120)
		tt.Frame()
		tt.Frame()
		return tt, selected
	}
	plain, _ := build(SelectorColumns(3))
	defer plain.Close()
	described, selected := build(SelectorColumns(3), SelectorDescriptions(descs))
	defer described.Close()
	if selected.Get() != 0 {
		t.Fatal("带描述的 Selector 初始应选中第一项")
	}
	plainFirst, ok := plain.AccessByRole(ui.RoleListItem, "小杯")
	if !ok || plainFirst.Bounds.H <= 0 {
		t.Fatalf("无描述项缺少 RoleListItem bounds: ok=%v info=%+v", ok, plainFirst)
	}
	if math.Abs(float64(plainFirst.Bounds.H-dip37)) > 0.05 {
		t.Fatalf("无描述 Selector 项应保持37px高: got=%.3f", plainFirst.Bounds.H)
	}
	for _, label := range items {
		if !described.HasText(label) {
			t.Fatalf("带描述项缺少标签 %q: %q", label, described.Texts())
		}
	}
	var prevX float32
	var firstItemCenter float32
	for i, tc := range []struct {
		name string
		desc string
	}{
		{"小杯 约 240ml", descs[0]},
		{"中杯 约 360ml", descs[1]},
		{"大杯 约 480ml", descs[2]},
	} {
		info, ok := described.AccessByRole(ui.RoleListItem, tc.name)
		if !ok || info.Bounds.H <= 0 {
			t.Fatalf("带描述项 %q 缺少 RoleListItem/bounds: ok=%v info=%+v", tc.name, ok, info)
		}
		if info.Selected != (i == 0) {
			t.Errorf("%q selected=%v want=%v", tc.name, info.Selected, i == 0)
		}
		if math.Abs(float64(info.Bounds.H-55.2)) > 0.15 {
			t.Errorf("%q 卡片高应约55.2px: got=%.3f", tc.name, info.Bounds.H)
		}
		if i > 0 && (info.Bounds.X <= prevX || math.Abs(float64(info.Bounds.W-124.666664)) > 0.15) {
			t.Errorf("%q 三列网格应等宽并依次向右: X=%.3f prevX=%.3f W=%.3f", tc.name, info.Bounds.X, prevX, info.Bounds.W)
		}
		if i == 0 {
			firstItemCenter = info.Bounds.X + info.Bounds.W/2
		}
		prevX = info.Bounds.X
		if !described.HasText(tc.desc) {
			t.Errorf("缺少副文案 %q: %q", tc.desc, described.Texts())
		}
	}
	// 首项标签/描述的垂直位置与水平居中。
	labelRect, ok := described.Find("小杯")
	if !ok {
		t.Fatal("找不到小杯标签 Rect")
	}
	descRect, ok := described.Find(descs[0])
	if !ok {
		t.Fatal("找不到约 240ml 描述 Rect")
	}
	if math.Abs(float64(descRect.Y-(labelRect.Y+labelRect.H))) > 0.1 || descRect.Y <= labelRect.Y {
		t.Fatalf("描述应紧接标签下方: label=%+v desc=%+v", labelRect, descRect)
	}
	labelCenter := labelRect.X + labelRect.W/2
	descCenter := descRect.X + descRect.W/2
	if math.Abs(float64(labelCenter-descCenter)) > 0.1 || math.Abs(float64(descCenter-firstItemCenter)) > 0.1 {
		t.Fatalf("标签与描述应水平居中于首项: labelCenter=%.3f descCenter=%.3f itemCenter=%.3f", labelCenter, descCenter, firstItemCenter)
	}
	// 点击第二项：选中迁移到带描述的“中杯”，首项取消。
	if err := described.Click("中杯"); err != nil {
		t.Fatalf("点击中杯失败: %v", err)
	}
	described.Frame()
	if selected.Get() != 1 {
		t.Fatalf("点击中杯后 selected=%d want1", selected.Get())
	}
	first, _ := described.AccessByRole(ui.RoleListItem, "小杯 约 240ml")
	second, ok := described.AccessByRole(ui.RoleListItem, "中杯 约 360ml")
	if !ok || !second.Selected || first.Selected {
		t.Fatalf("点击后 Selected 应迁移: first=%v second=%+v ok=%v", first.Selected, second, ok)
	}
	// 空串/越界不显示；只有中杯有描述时其余项仍为37px。
	mixed, _ := build(SelectorColumns(3), SelectorDescriptions([]string{"", "仅中杯有说明", "", "越界副文案"}))
	defer mixed.Close()
	if mixed.HasText("越界副文案") {
		t.Fatal("超出 items 长度的描述不应显示")
	}
	if !mixed.HasText("仅中杯有说明") {
		t.Fatal("空串应跳过而保留非空描述")
	}
	for name, wantH := range map[string]float32{
		"小杯":        dip37,
		"中杯 仅中杯有说明": 55.2,
		"大杯":        dip37,
	} {
		info, ok := mixed.AccessByRole(ui.RoleListItem, name)
		if !ok || info.Bounds.H <= 0 {
			t.Fatalf("混合描述项 %q 缺少 bounds: ok=%v info=%+v", name, ok, info)
		}
		if math.Abs(float64(info.Bounds.H-wantH)) > 0.15 {
			t.Errorf("混合描述项 %q 高=%.3f want≈%.3f", name, info.Bounds.H, wantH)
		}
	}
	// SelectorMulti 共用同一行构造，描述与多选切换仍生效。
	set := ui.NewSet[int]()
	multi := ui.NewTester(func() {
		Apply(Light())
		SelectorMulti(set, items, SelectorColumns(2), SelectorDescriptions(descs))
	}, 390, 160)
	defer multi.Close()
	multi.Frame()
	multi.Frame()
	if !multi.HasText(descs[1]) || !multi.HasText(items[1]) {
		t.Fatalf("SelectorMulti 应显示标签和副文案: %q", multi.Texts())
	}
	if info, ok := multi.AccessByRole(ui.RoleListItem, "中杯 约 360ml"); !ok || info.Bounds.H < 55 {
		t.Fatalf("SelectorMulti 带描述项高应约55.2: ok=%v info=%+v", ok, info)
	}
	if err := multi.Click("中杯"); err != nil {
		t.Fatalf("SelectorMulti 点击中杯失败: %v", err)
	}
	multi.Frame()
	if !set.Has(1) {
		t.Fatalf("SelectorMulti 带描述项点击后未选中1: keys=%v", set.Keys())
	}
	if info, ok := multi.AccessByRole(ui.RoleListItem, "中杯 约 360ml"); !ok || !info.Selected {
		t.Fatalf("SelectorMulti 带描述项选中语义未更新: ok=%v info=%+v", ok, info)
	}
}

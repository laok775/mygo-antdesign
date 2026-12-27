package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileRadioBlock(t *testing.T) {
	const width = 300.0
	build := func(selected int, opts ...RadioOption) (*ui.Tester, *ui.Signal[int], *int) {
		sel := ui.NewSignal(selected)
		changes := new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				all := append([]RadioOption{}, opts...)
				all = append(all, RadioOnChange(func() { *changes++ }))
				Radio(sel, 0, "选项甲", all...)
				Radio(sel, 1, "选项乙")
			})
		}, 300, 100)
		tt.Frame()
		tt.Frame()
		return tt, sel, changes
	}
	plain, _, _ := build(0)
	defer plain.Close()
	explicitFalse, _, _ := build(0, RadioBlock(false))
	defer explicitFalse.Close()
	if !bytes.Equal(plain.Image().Pix, explicitFalse.Image().Pix) {
		t.Fatal("RadioBlock(false) 应与默认不传逐像素一致")
	}
	plainRow, ok := plain.AccessByRole(ui.RoleRadio, "选项甲")
	if !ok || plainRow.Bounds.W <= 0 {
		t.Fatalf("默认 Radio 应有可定位的行 bounds: ok=%v info=%+v", ok, plainRow)
	}
	if plainRow.Bounds.W >= width-20 {
		t.Fatalf("默认 Radio 应保持内容宽而非撑满: W=%v", plainRow.Bounds.W)
	}
	block, sel, changes := build(1, RadioBlock(true))
	defer block.Close()
	blockRow, ok := block.AccessByRole(ui.RoleRadio, "选项甲")
	if !ok {
		t.Fatal("RadioBlock(true) 应保留 Radio 角色与标签")
	}
	if math.Abs(float64(blockRow.Bounds.X)) > 1 || math.Abs(float64(blockRow.Bounds.W-width)) > 1 {
		t.Fatalf("RadioBlock(true) 行应撑满父宽 300: X=%v W=%v", blockRow.Bounds.X, blockRow.Bounds.W)
	}
	if math.Abs(float64(blockRow.Bounds.H-plainRow.Bounds.H)) > 0.05 {
		t.Fatalf("RadioBlock 不应改变行高: block=%v plain=%v", blockRow.Bounds.H, plainRow.Bounds.H)
	}
	plainSecond, _ := plain.AccessByRole(ui.RoleRadio, "选项乙")
	blockSecond, _ := block.AccessByRole(ui.RoleRadio, "选项乙")
	if math.Abs(float64(blockSecond.Bounds.X-plainSecond.Bounds.X)) > 0.05 ||
		math.Abs(float64(blockSecond.Bounds.W-plainSecond.Bounds.W)) > 0.05 ||
		math.Abs(float64(blockSecond.Bounds.Y-plainSecond.Bounds.Y)) > 0.05 {
		t.Fatalf("仅首行传 block 时第二行不应被撑宽/移位: plain=%+v block=%+v", plainSecond.Bounds, blockSecond.Bounds)
	}
	// 点击块级行最右侧（文字与图标之外）也应命中整行。
	block.ClickAt(ui.Point{X: blockRow.Bounds.X + blockRow.Bounds.W - 6, Y: blockRow.Bounds.Y + blockRow.Bounds.H/2})
	block.Frame()
	if sel.Get() != 0 || *changes != 1 {
		t.Fatalf("点击块级行右侧空白应选中该行: sel=%d changes=%d", sel.Get(), *changes)
	}
	checked, _ := block.AccessByRole(ui.RoleRadio, "选项甲")
	second, _ := block.AccessByRole(ui.RoleRadio, "选项乙")
	if !checked.Checked || second.Checked {
		t.Fatalf("点击后应只有甲 Checked: 甲=%+v 乙=%+v", checked, second)
	}

	buildGroup := func(blockOpts bool) (*ui.Tester, *ui.Signal[int], *int) {
		sel := ui.NewSignal(0)
		changes := new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				opts := []RadioOption{RadioOnChange(func() { *changes++ })}
				if blockOpts {
					opts = append(opts, RadioBlock(true))
				}
				RadioGroup(sel, []string{"甲", "乙", "丙"}, opts...)
			})
		}, 300, 120)
		tt.Frame()
		tt.Frame()
		return tt, sel, changes
	}
	groupDefault, _, _ := buildGroup(false)
	defer groupDefault.Close()
	for _, label := range []string{"甲", "乙", "丙"} {
		info, ok := groupDefault.AccessByRole(ui.RoleRadio, label)
		if !ok || info.Bounds.W >= width-20 {
			t.Fatalf("RadioGroup 默认未传 block 时应保持窄行 %q: ok=%v bounds=%+v", label, ok, info.Bounds)
		}
	}
	groupBlock, gsel, gchanges := buildGroup(true)
	defer groupBlock.Close()
	gFirst, _ := groupBlock.AccessByRole(ui.RoleRadio, "甲")
	gSecond, _ := groupBlock.AccessByRole(ui.RoleRadio, "乙")
	gThird, _ := groupBlock.AccessByRole(ui.RoleRadio, "丙")
	for label, bounds := range map[string]ui.Rect{"甲": gFirst.Bounds, "乙": gSecond.Bounds, "丙": gThird.Bounds} {
		if math.Abs(float64(bounds.X)) > 1 || math.Abs(float64(bounds.W-width)) > 1 {
			t.Fatalf("纵向 RadioGroup 传 RadioBlock(true) 后 %q 应撑满父宽 300: bounds=%+v", label, bounds)
		}
	}
	groupBlock.ClickAt(ui.Point{X: gSecond.Bounds.X + gSecond.Bounds.W - 6, Y: gSecond.Bounds.Y + gSecond.Bounds.H/2})
	groupBlock.Frame()
	if gsel.Get() != 1 || *gchanges != 1 {
		t.Fatalf("点击块级组内乙行右侧应选中乙: sel=%d changes=%d", gsel.Get(), *gchanges)
	}
	gChecked, _ := groupBlock.AccessByRole(ui.RoleRadio, "乙")
	if !gChecked.Checked {
		t.Fatal("点击后组内乙的 Access checked 应为 true")
	}
}

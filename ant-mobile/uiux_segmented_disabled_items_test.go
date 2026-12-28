package antmobile

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileSegmentedDisabledItems(t *testing.T) {
	mk := func(selected *ui.Signal[int], items []string, opts ...SegmentedOption) (*ui.Tester, *[]int) {
		t.Helper()
		changes := []int{}
		all := append([]SegmentedOption{SegmentedAriaLabel("周期"),
			SegmentedOnChange(func(i int) { changes = append(changes, i) })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Segmented(selected, items, all...)
		}, 390, 140)
		tt.Frame()
		tt.Frame()
		return tt, &changes
	}

	items := []string{"日", "周", "月", "年"}
	// 短列表：索引1禁用，2/3未给出按 false；索引0可选。
	sel := ui.NewSignal(0)
	tt, changes := mk(sel, items, SegmentedDisabledItems([]bool{false, true}))
	defer tt.Close()
	if info, ok := tt.AccessByRole(ui.RoleTab, "日"); !ok || info.Disabled || !info.Selected {
		t.Fatalf("日应为可用且选中: ok=%v info=%+v", ok, info)
	}
	if info, ok := tt.AccessByRole(ui.RoleTab, "周"); !ok || !info.Disabled {
		t.Fatalf("周应暴露 Disabled: ok=%v info=%+v", ok, info)
	}
	for _, name := range []string{"月", "年"} {
		if info, ok := tt.AccessByRole(ui.RoleTab, name); !ok || info.Disabled {
			t.Fatalf("%s（短列表未给出）应可用: ok=%v info=%+v", name, ok, info)
		}
	}

	_ = tt.Click("周")
	tt.Frame()
	if sel.Get() != 0 || len(*changes) != 0 {
		t.Fatalf("点击禁用周不应改选中/OnChange: sel=%d changes=%v", sel.Get(), *changes)
	}
	if err := tt.Click("月"); err != nil {
		t.Fatalf("点击可用月失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 2 || !slices.Equal(*changes, []int{2}) {
		t.Fatalf("点击月应选中2/OnChange[2]: sel=%d changes=%v", sel.Get(), *changes)
	}
	if err := tt.Click("日"); err != nil {
		t.Fatalf("点击可用日失败: %v", err)
	}
	tt.Frame()
	if sel.Get() != 0 || !slices.Equal(*changes, []int{2, 0}) {
		t.Fatalf("点击日应选中0/OnChange [2,0]: sel=%d changes=%v", sel.Get(), *changes)
	}
	if err := tt.Focus("日"); err != nil {
		t.Fatalf("Focus日失败: %v", err)
	}
	tt.Key(0, ui.KeyRight)
	if sel.Get() != 2 || !slices.Equal(*changes, []int{2, 0, 2}) {
		t.Fatalf("右方向应跳过禁用周选月2: sel=%d changes=%v", sel.Get(), *changes)
	}
	tt.Key(0, ui.KeyLeft)
	if sel.Get() != 0 || !slices.Equal(*changes, []int{2, 0, 2, 0}) {
		t.Fatalf("左方向应从月跳过周回日0: sel=%d changes=%v", sel.Get(), *changes)
	}
	tt.Key(0, ui.KeyEnd)
	if sel.Get() != 3 || !slices.Equal(*changes, []int{2, 0, 2, 0, 3}) {
		t.Fatalf("End应到末项年3: sel=%d changes=%v", sel.Get(), *changes)
	}
	tt.Key(0, ui.KeyRight)
	if sel.Get() != 0 || !slices.Equal(*changes, []int{2, 0, 2, 0, 3, 0}) {
		t.Fatalf("年在末尾右方向应循环回日0: sel=%d changes=%v", sel.Get(), *changes)
	}

	// Home/End 跳过首尾禁用项：禁用 {甲,丁}，首末可用为乙(1)/丙(2)。
	edgeSel := ui.NewSignal(1)
	edge, edgeChanges := mk(edgeSel, []string{"甲", "乙", "丙", "丁"},
		SegmentedDisabledItems([]bool{true, false, false, true}))
	defer edge.Close()
	if err := edge.Focus("乙"); err != nil {
		t.Fatalf("Focus乙失败: %v", err)
	}
	edge.Key(0, ui.KeyEnd)
	if edgeSel.Get() != 2 || !slices.Equal(*edgeChanges, []int{2}) {
		t.Fatalf("End应跳过末尾禁用丁到丙2: sel=%d changes=%v", edgeSel.Get(), *edgeChanges)
	}
	edge.Key(0, ui.KeyHome)
	if edgeSel.Get() != 1 || !slices.Equal(*edgeChanges, []int{2, 1}) {
		t.Fatalf("Home应跳过开头禁用甲到乙1: sel=%d changes=%v", edgeSel.Get(), *edgeChanges)
	}
	edge.Key(0, ui.KeyLeft)
	if edgeSel.Get() != 2 || !slices.Equal(*edgeChanges, []int{2, 1, 2}) {
		t.Fatalf("乙左方向循环跳过禁用甲/丁应到丙2: sel=%d changes=%v", edgeSel.Get(), *edgeChanges)
	}
	edge.Key(0, ui.KeyRight)
	if edgeSel.Get() != 1 || !slices.Equal(*edgeChanges, []int{2, 1, 2, 1}) {
		t.Fatalf("丙右方向循环跳过禁用丁/甲应回乙1: sel=%d changes=%v", edgeSel.Get(), *edgeChanges)
	}

	// 全局禁用与逐项全禁的整图应一致；nil 与未传一致。
	base, _ := mk(ui.NewSignal(0), items)
	defer base.Close()
	noop, _ := mk(ui.NewSignal(0), items, SegmentedDisabledItems(nil))
	defer noop.Close()
	if !bytes.Equal(base.Image().Pix, noop.Image().Pix) {
		t.Fatal("SegmentedDisabledItems(nil) 应与未传整图一致")
	}
	global, _ := mk(ui.NewSignal(0), items, SegmentedDisabled(true))
	defer global.Close()
	allDisabled, _ := mk(ui.NewSignal(0), items, SegmentedDisabledItems([]bool{true, true, true, true}))
	defer allDisabled.Close()
	if !bytes.Equal(global.Image().Pix, allDisabled.Image().Pix) {
		t.Fatal("逐项全禁用应与 SegmentedDisabled(true) 整图一致")
	}
}

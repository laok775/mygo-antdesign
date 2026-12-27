package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCheckboxGroupDisabledAll(t *testing.T) {
	items := []string{"选项甲", "选项乙", "选项丙"}
	build := func(initial int, opts ...CheckboxGroupOption) (*ui.Tester, *ui.Set[int], *int) {
		selected := ui.NewSet(initial)
		changes := new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			all := append([]CheckboxGroupOption{}, opts...)
			all = append(all, CheckboxGroupOnChange(func(int) { *changes++ }))
			CheckboxGroup(selected, items, all...)
		}, 420, 120)
		tt.Frame()
		tt.Frame()
		return tt, selected, changes
	}
	clickCenter := func(tt *ui.Tester, label string) {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
			t.Fatalf("找不到复选框 %q 的 bounds: ok=%v info=%+v", label, ok, info)
		}
		tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
		tt.Frame()
	}
	// 不传与显式 false：整图一致，且所有项可点击。
	plain, plainSel, plainChanges := build(0)
	defer plain.Close()
	explicitFalse, _, _ := build(0, CheckboxGroupDisabledAll(false))
	defer explicitFalse.Close()
	if !bytes.Equal(plain.Image().Pix, explicitFalse.Image().Pix) {
		t.Fatal("CheckboxGroupDisabledAll(false) 应与默认未传逐像素一致")
	}
	for _, label := range items {
		info, ok := plain.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			t.Fatalf("找不到复选框 %q", label)
		}
		if info.Disabled {
			t.Errorf("默认组不应禁用 %q: info=%+v", label, info)
		}
	}
	clickCenter(plain, "选项乙")
	if !plainSel.Has(1) || *plainChanges != 1 {
		t.Fatalf("默认组点击乙应选中并回调: set=%v changes=%d", plainSel.Keys(), *plainChanges)
	}
	// 整组 true：连逐项切片全 false 也全部禁用，已选 Checked 保留但点击不变。
	all, allSel, allChanges := build(0, CheckboxGroupDisabledAll(true),
		CheckboxGroupDisabled([]bool{false, false, false}))
	defer all.Close()
	for i, label := range items {
		info, ok := all.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			t.Fatalf("整组禁用后找不到复选框 %q", label)
		}
		if !info.Disabled {
			t.Errorf("CheckboxGroupDisabledAll(true) 应禁用 %q: info=%+v", label, info)
		}
		if info.Checked != (i == 0) {
			t.Errorf("整组禁用不应改变已选值 %q: Checked=%v want=%v", label, info.Checked, i == 0)
		}
	}
	clickCenter(all, "选项乙")
	clickCenter(all, "选项甲")
	if allSel.Has(1) || !allSel.Has(0) || *allChanges != 0 {
		t.Fatalf("整组禁用后点击不应切换/回调: set=%v changes=%d", allSel.Keys(), *allChanges)
	}
	// 逐项切片保留：false 时仅切片为 true 的项禁用，其余可切换。
	mixed, mixedSel, mixedChanges := build(0, CheckboxGroupDisabledAll(false),
		CheckboxGroupDisabled([]bool{false, true, false}))
	defer mixed.Close()
	for i, label := range items {
		info, ok := mixed.AccessByRole(ui.RoleCheckBox, label)
		if !ok {
			t.Fatalf("混合禁用找不到复选框 %q", label)
		}
		if info.Disabled != (i == 1) {
			t.Errorf("混合禁用 %q: Disabled=%v want=%v", label, info.Disabled, i == 1)
		}
	}
	clickCenter(mixed, "选项乙")
	if mixedSel.Has(1) || *mixedChanges != 0 {
		t.Fatalf("逐项禁用项乙点击不应切换/回调: set=%v changes=%d", mixedSel.Keys(), *mixedChanges)
	}
	clickCenter(mixed, "选项甲")
	clickCenter(mixed, "选项丙")
	if mixedSel.Has(0) || !mixedSel.Has(2) || *mixedChanges != 2 {
		t.Fatalf("混合禁用组其余项仍应可切换: set=%v changes=%d want {2}/2", mixedSel.Keys(), *mixedChanges)
	}
}

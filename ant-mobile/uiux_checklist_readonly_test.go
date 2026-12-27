package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCheckListReadOnly(t *testing.T) {
	def := ui.NewTester(func() {
		Apply(Light())
		CheckList(ui.NewSet(0), []string{"甲", "乙"})
	}, 390, 200)
	defer def.Close()
	falseTT := ui.NewTester(func() {
		Apply(Light())
		CheckList(ui.NewSet(0), []string{"甲", "乙"}, CheckListReadOnly(false))
	}, 390, 200)
	defer falseTT.Close()
	sel := ui.NewSet(0)
	changed := 0
	ro := ui.NewTester(func() {
		Apply(Light())
		CheckList(sel, []string{"甲", "乙"}, CheckListReadOnly(true), CheckListOnChange(func(int) { changed++ }))
	}, 390, 200)
	defer ro.Close()
	def.Frame()
	falseTT.Frame()
	ro.Frame()
	if !bytes.Equal(def.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("CheckListReadOnly(false) 应与未传整图一致")
	}
	if !bytes.Equal(def.Image().Pix, ro.Image().Pix) {
		t.Fatal("CheckListReadOnly(true) 静态外观应与普通 CheckList 一致（不淡化不换色，Check 保留）")
	}
	info, ok := ro.AccessByRole(ui.RoleCheckBox, "甲")
	if !ok || !info.Checked || !info.ReadOnly || info.Focusable {
		t.Fatalf("只读已选甲应 Checked/ReadOnly 且不可聚焦: ok=%v info=%+v", ok, info)
	}
	info, ok = ro.AccessByRole(ui.RoleCheckBox, "乙")
	if !ok || info.Checked || !info.ReadOnly || info.Focusable {
		t.Fatalf("只读未选乙应未选中/ReadOnly/不可聚焦: ok=%v info=%+v", ok, info)
	}
	if err := ro.Click("乙"); err != nil {
		t.Fatalf("只读行应可被指针命中但不切换: %v", err)
	}
	ro.Frame()
	if err := ro.Click("甲"); err != nil {
		t.Fatalf("只读已选行应可被指针命中但不取消: %v", err)
	}
	ro.Frame()
	if !sel.Has(0) || sel.Has(1) || sel.Len() != 1 || changed != 0 {
		t.Fatalf("只读点击不得改集合/触发 OnChange: sel=%v changed=%d", sel.Keys(), changed)
	}
	if err := ro.Focus("甲"); err == nil {
		t.Fatal("只读行不应进入 Tab 聚焦（上游 clickable=false div）")
	}
	ro.Key(0, ui.KeySpace)
	ro.Key(0, ui.KeyEnter)
	ro.Frame()
	if !sel.Has(0) || sel.Has(1) || sel.Len() != 1 || changed != 0 {
		t.Fatalf("只读键盘不得改集合/触发 OnChange: sel=%v changed=%d", sel.Keys(), changed)
	}
}

func TestUIUXMobileCheckListReadOnlyModesAndDisabled(t *testing.T) {
	for _, tc := range []struct {
		name     string
		multiple bool
	}{
		{"single", false},
		{"multiple", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSet(0)
			changed := 0
			tt := ui.NewTester(func() {
				Apply(Light())
				CheckList(sel, []string{"甲", "乙"}, CheckListMultiple(tc.multiple),
					CheckListReadOnly(true), CheckListOnChange(func(int) { changed++ }))
			}, 390, 200)
			defer tt.Close()
			tt.Frame()
			if err := tt.Click("乙"); err != nil {
				t.Fatalf("只读点击乙: %v", err)
			}
			tt.Frame()
			if err := tt.Click("甲"); err != nil {
				t.Fatalf("只读点击甲: %v", err)
			}
			tt.Frame()
			if !sel.Has(0) || sel.Has(1) || sel.Len() != 1 || changed != 0 {
				t.Fatalf("只读 %s 点击不得改集合: sel=%v changed=%d", tc.name, sel.Keys(), changed)
			}
		})
	}

	// false（显式）保持可聚焦、键盘与指针切换。
	sel := ui.NewSet[int]()
	changed := 0
	normal := ui.NewTester(func() {
		Apply(Light())
		CheckList(sel, []string{"甲", "乙"}, CheckListReadOnly(false), CheckListOnChange(func(int) { changed++ }))
	}, 390, 200)
	defer normal.Close()
	normal.Frame()
	if info, ok := normal.AccessByRole(ui.RoleCheckBox, "甲"); !ok || info.ReadOnly || !info.Focusable {
		t.Fatalf("CheckListReadOnly(false) 应可聚焦且非只读: ok=%v info=%+v", ok, info)
	}
	if err := normal.Focus("甲"); err != nil {
		t.Fatalf("false 应可聚焦甲: %v", err)
	}
	normal.Key(0, ui.KeyEnter)
	normal.Frame()
	if !sel.Has(0) || changed != 1 {
		t.Fatalf("false 按 Enter 应选中甲并回调: sel=%v changed=%d", sel.Keys(), changed)
	}
	if err := normal.Click("乙"); err != nil {
		t.Fatal(err)
	}
	normal.Frame()
	if !sel.Has(1) || sel.Has(0) || changed != 2 {
		t.Fatalf("false 点击乙应单选切换: sel=%v changed=%d", sel.Keys(), changed)
	}

	// 只读与逐项 disabled 可叠加，disabled 状态仍独立保留。
	mixed := ui.NewTester(func() {
		Apply(Light())
		CheckList(ui.NewSet[int](), []string{"甲", "禁乙"}, CheckListReadOnly(true),
			CheckListDisabled([]bool{false, true}))
	}, 390, 200)
	defer mixed.Close()
	mixed.Frame()
	info, ok := mixed.AccessByRole(ui.RoleCheckBox, "禁乙")
	if !ok || !info.Disabled || !info.ReadOnly || info.Focusable {
		t.Fatalf("只读+禁用行应同时 Disabled/ReadOnly/不可聚焦: ok=%v info=%+v", ok, info)
	}
}

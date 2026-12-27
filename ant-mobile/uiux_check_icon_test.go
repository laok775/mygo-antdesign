package antmobile

import (
	"bytes"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileRadioIcon(t *testing.T) {
	newRadioTester := func(initial int, opts ...RadioOption) (*ui.Tester, *ui.Signal[int], *int) {
		sel := ui.NewSignal(initial)
		changes := new(int)
		all := append([]RadioOption{}, opts...)
		all = append(all, RadioOnChange(func() { *changes++ }))
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				Radio(sel, 0, "选项甲", all...)
				Radio(sel, 1, "选项乙")
			})
		}, 320, 80)
		tt.Frame()
		tt.Frame()
		return tt, sel, changes
	}
	plain, _, _ := newRadioTester(1)
	defer plain.Close()
	nilIcon, _, _ := newRadioTester(1, RadioIcon(nil))
	defer nilIcon.Close()
	if !bytes.Equal(plain.Image().Pix, nilIcon.Image().Pix) {
		t.Fatal("RadioIcon(nil) 应回落默认图标并与不传逐像素一致")
	}
	var last bool
	calls := 0
	custom, sel, changes := newRadioTester(1, RadioIcon(func(checked bool) ui.Element {
		last = checked
		calls++
		if checked {
			return Icon(IconCheckCircleFill)
		}
		return Icon(IconCloseOutline)
	}))
	defer custom.Close()
	if bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
		t.Fatal("RadioIcon 非 nil builder 应绘制与默认不同的图标")
	}
	if calls == 0 || last {
		t.Fatalf("初始 sel=1 时甲未选，builder 应收到 checked=false: calls=%d last=%v", calls, last)
	}
	info, ok := custom.AccessByRole(ui.RoleRadio, "选项甲")
	if !ok || info.Checked {
		t.Fatalf("自定义图标不应改变甲的 Access checked=false: ok=%v info=%+v", ok, info)
	}
	beforeCalls := calls
	custom.ClickAt(info.Bounds.Center())
	custom.Frame()
	custom.Frame()
	if sel.Get() != 0 || *changes != 1 {
		t.Fatalf("点击自定义图标行应正常选中甲并回调一次: sel=%d changes=%d", sel.Get(), *changes)
	}
	if !last || calls <= beforeCalls {
		t.Fatalf("选中后 builder 应随 checked 更新为 true: last=%v calls=%d before=%d", last, calls, beforeCalls)
	}
	info, _ = custom.AccessByRole(ui.RoleRadio, "选项甲")
	if !info.Checked {
		t.Fatal("点击后甲的 Access checked 应为 true")
	}

	// RadioGroup 把同一 Option 传给每项，builder 也应按各自 checked 更新。
	var groupTrue, groupFalse bool
	groupSel := ui.NewSignal(0)
	group := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			RadioGroup(groupSel, []string{"甲", "乙"}, RadioIcon(func(checked bool) ui.Element {
				if checked {
					groupTrue = true
					return Icon(IconCheckCircleFill)
				}
				groupFalse = true
				return Icon(IconCloseOutline)
			}))
		})
	}, 320, 100)
	group.Frame()
	group.Frame()
	defer group.Close()
	if !groupTrue || !groupFalse {
		t.Fatalf("RadioGroup 初始应同时给已选/未选项调用 builder: true=%v false=%v", groupTrue, groupFalse)
	}
	second, ok := group.AccessByRole(ui.RoleRadio, "乙")
	if !ok {
		t.Fatal("自定义图标 RadioGroup 应保留 Radio 角色")
	}
	groupTrue = false
	group.ClickAt(second.Bounds.Center())
	group.Frame()
	group.Frame()
	if groupSel.Get() != 1 || !groupTrue {
		t.Fatalf("组内点击乙后应选中乙且 builder 至少收到一次 checked=true: sel=%d sawTrue=%v", groupSel.Get(), groupTrue)
	}
	second, _ = group.AccessByRole(ui.RoleRadio, "乙")
	if !second.Checked {
		t.Fatal("组内点击乙后 Access checked 应为 true")
	}
}

func TestUIUXMobileCheckboxIcon(t *testing.T) {
	type args struct {
		checked bool
		ind     bool
	}
	newCheckboxTester := func(initial bool, opts ...CheckboxOption) (*ui.Tester, *ui.Signal[bool], *int) {
		value := ui.NewSignal(initial)
		changes := new(int)
		all := append([]CheckboxOption{}, opts...)
		all = append(all, CheckboxOnChange(func() { *changes++ }))
		tt := ui.NewTester(func() {
			Apply(Light())
			Checkbox(value, "选项甲", all...)
		}, 320, 80)
		tt.Frame()
		tt.Frame()
		return tt, value, changes
	}
	plain, _, _ := newCheckboxTester(false)
	defer plain.Close()
	nilIcon, _, _ := newCheckboxTester(false, CheckboxIcon(nil))
	defer nilIcon.Close()
	if !bytes.Equal(plain.Image().Pix, nilIcon.Image().Pix) {
		t.Fatal("CheckboxIcon(nil) 应回落默认图标并与不传逐像素一致")
	}
	var calls int
	var got args
	custom, value, changes := newCheckboxTester(false, CheckboxIcon(func(checked, indeterminate bool) ui.Element {
		calls++
		got = args{checked: checked, ind: indeterminate}
		if checked {
			return Icon(IconCheckCircleFill)
		}
		return Icon(IconCloseOutline)
	}))
	defer custom.Close()
	if bytes.Equal(plain.Image().Pix, custom.Image().Pix) {
		t.Fatal("CheckboxIcon 非 nil builder 应绘制与默认不同的图标")
	}
	if calls == 0 || got.checked || got.ind {
		t.Fatalf("初始 checked=false/indeterminate=false 参数不符: calls=%d got=%+v", calls, got)
	}
	info, ok := custom.AccessByRole(ui.RoleCheckBox, "选项甲")
	if !ok || info.Checked || info.Mixed {
		t.Fatalf("自定义图标不应改变默认 Checked/Mixed: ok=%v info=%+v", ok, info)
	}
	beforeCalls := calls
	custom.ClickAt(info.Bounds.Center())
	custom.Frame()
	custom.Frame()
	if !value.Get() || *changes != 1 {
		t.Fatalf("点击自定义图标复选框应切换并回调一次: value=%v changes=%d", value.Get(), *changes)
	}
	if got.checked != true || got.ind || calls <= beforeCalls {
		t.Fatalf("勾选后 builder 应收到 checked=true/indeterminate=false: calls=%d got=%+v", calls, got)
	}
	info, _ = custom.AccessByRole(ui.RoleCheckBox, "选项甲")
	if !info.Checked {
		t.Fatal("勾选后 Access checked 应为 true")
	}

	var indGot args
	var indCalls int
	indValue := ui.NewSignal(false)
	indeterminate := ui.NewTester(func() {
		Apply(Light())
		Checkbox(indValue, "半选甲", CheckboxIndeterminate(true),
			CheckboxIcon(func(checked, ind bool) ui.Element {
				indCalls++
				indGot = args{checked: checked, ind: ind}
				if ind {
					return Icon(IconCheckCircleFill)
				}
				return Icon(IconCloseOutline)
			}))
	}, 320, 80)
	indeterminate.Frame()
	indeterminate.Frame()
	defer indeterminate.Close()
	if indCalls == 0 || indGot.checked || !indGot.ind {
		t.Fatalf("indeterminate 应传给自定义 builder 且未被 checked 覆盖: calls=%d got=%+v", indCalls, indGot)
	}
	info, ok = indeterminate.AccessByRole(ui.RoleCheckBox, "半选甲")
	if !ok || !info.Mixed || info.Checked {
		t.Fatalf("自定义图标 + indeterminate 应保留 Access Mixed=true/Checked=false: ok=%v info=%+v", ok, info)
	}
	beforeInd := indCalls
	indeterminate.ClickAt(info.Bounds.Center())
	indeterminate.Frame()
	indeterminate.Frame()
	if !indValue.Get() || indGot.checked != true || !indGot.ind || indCalls <= beforeInd {
		t.Fatalf("半选态自定义图标仍应随点击更新 checked=true 并保留 ind=true: value=%v calls=%d got=%+v", indValue.Get(), indCalls, indGot)
	}
}

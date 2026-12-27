package antmobile

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileCheckboxOnClick(t *testing.T) {
	def := ui.NewTester(func() {
		Apply(Light())
		Checkbox(ui.NewSignal(false), "复选项")
	}, 240, 120)
	defer def.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Checkbox(ui.NewSignal(false), "复选项", CheckboxOnClick(nil))
	}, 240, 120)
	defer nilTT.Close()
	def.Frame()
	nilTT.Frame()
	if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("CheckboxOnClick(nil) 应与未传整图一致")
	}

	checked := ui.NewSignal(false)
	clicks, changes := 0, 0
	var trace []string
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Checkbox(checked, "复选项", CheckboxOnClick(func() {
				clicks++
				trace = append(trace, fmt.Sprintf("click:%v", checked.Get()))
			}), CheckboxOnChange(func() {
				changes++
				trace = append(trace, fmt.Sprintf("change:%v", checked.Get()))
			}))
			Checkbox(ui.NewSignal(false), "禁复选", CheckboxDisabled(true), CheckboxOnClick(func() { clicks += 100 }), CheckboxOnChange(func() { changes += 100 }))
		})
	}, 240, 150)
	defer tt.Close()
	tt.Frame()
	step := func(label, wantTrace string, wantChecked bool, wantClicks, wantChanges int) {
		t.Helper()
		if got := strings.Join(trace, ","); got != wantTrace {
			t.Fatalf("%s: trace=%q want %q", label, got, wantTrace)
		}
		if checked.Get() != wantChecked || clicks != wantClicks || changes != wantChanges {
			t.Fatalf("%s: checked=%v clicks=%d changes=%d, want %v/%d/%d", label, checked.Get(), clicks, changes, wantChecked, wantClicks, wantChanges)
		}
		trace = nil
	}
	if err := tt.Click("复选项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("checkbox click1", "click:false,change:true", true, 1, 1)
	if err := tt.Click("复选项"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("checkbox click2", "click:true,change:false", false, 2, 2)
	if err := tt.Focus("复选项"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	step("checkbox Enter", "click:false,change:true", true, 3, 3)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	step("checkbox Space", "click:true,change:false", false, 4, 4)
	if err := tt.Click("禁复选"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("checkbox disabled click", "", false, 4, 4)
}

func TestUIUXMobileRadioOnClick(t *testing.T) {
	def := ui.NewTester(func() {
		Apply(Light())
		Radio(ui.NewSignal(0), 0, "甲")
	}, 240, 120)
	defer def.Close()
	nilTT := ui.NewTester(func() {
		Apply(Light())
		Radio(ui.NewSignal(0), 0, "甲", RadioOnClick(nil))
	}, 240, 120)
	defer nilTT.Close()
	def.Frame()
	nilTT.Frame()
	if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) {
		t.Fatal("RadioOnClick(nil) 应与未传整图一致")
	}

	sel := ui.NewSignal(0)
	clicks, changes := 0, 0
	var trace []string
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.Column().Children(func() {
			Radio(sel, 0, "甲", RadioOnClick(func() {
				clicks++
				trace = append(trace, fmt.Sprintf("click:%d", sel.Get()))
			}), RadioOnChange(func() {
				changes++
				trace = append(trace, fmt.Sprintf("change:%d", sel.Get()))
			}))
			Radio(sel, 1, "乙", RadioOnClick(func() {
				clicks++
				trace = append(trace, fmt.Sprintf("click:%d", sel.Get()))
			}), RadioOnChange(func() {
				changes++
				trace = append(trace, fmt.Sprintf("change:%d", sel.Get()))
			}))
			Radio(ui.NewSignal(0), 0, "禁单", RadioDisabled(true), RadioOnClick(func() { clicks += 100 }), RadioOnChange(func() { changes += 100 }))
		})
	}, 240, 180)
	defer tt.Close()
	tt.Frame()
	step := func(label, wantTrace string, wantSel int, wantClicks, wantChanges int) {
		t.Helper()
		if got := strings.Join(trace, ","); got != wantTrace {
			t.Fatalf("%s: trace=%q want %q", label, got, wantTrace)
		}
		if sel.Get() != wantSel || clicks != wantClicks || changes != wantChanges {
			t.Fatalf("%s: sel=%d clicks=%d changes=%d, want %d/%d/%d", label, sel.Get(), clicks, changes, wantSel, wantClicks, wantChanges)
		}
		trace = nil
	}
	if err := tt.Click("甲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("radio click already selected", "click:0", 0, 1, 0)
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("radio click another", "click:0,change:1", 1, 2, 1)
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("radio repeat selected", "click:1", 1, 3, 1)
	if err := tt.Focus("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	step("radio Enter", "click:1", 1, 4, 1)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	step("radio Space", "click:1", 1, 5, 1)
	if err := tt.Click("禁单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	step("radio disabled click", "", 1, 5, 1)
}

func TestUIUXMobileRadioGroupOnClick(t *testing.T) {
	sel := ui.NewSignal(0)
	clicks, changes := 0, 0
	tt := ui.NewTester(func() {
		Apply(Light())
		RadioGroup(sel, []string{"甲", "乙"}, RadioOnClick(func() { clicks++ }), RadioOnChange(func() { changes++ }))
	}, 240, 150)
	defer tt.Close()
	tt.Frame()
	if err := tt.Click("甲"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if clicks != 1 || changes != 0 || sel.Get() != 0 {
		t.Fatalf("RadioGroup 点已选甲: clicks=%d changes=%d sel=%d, want 1/0/0", clicks, changes, sel.Get())
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if clicks != 2 || changes != 1 || sel.Get() != 1 {
		t.Fatalf("RadioGroup 点乙: clicks=%d changes=%d sel=%d, want 2/1/1", clicks, changes, sel.Get())
	}
	if err := tt.Click("乙"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if clicks != 3 || changes != 1 || sel.Get() != 1 {
		t.Fatalf("RadioGroup 重复点乙: clicks=%d changes=%d sel=%d, want 3/1/1", clicks, changes, sel.Get())
	}
}

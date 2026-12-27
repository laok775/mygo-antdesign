package antmobile

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileStepperInputReadOnly(t *testing.T) {
	mk := func(opts ...StepperOption) (*ui.Tester, *ui.Signal[float64], *int) {
		t.Helper()
		v := ui.NewSignal(3.0)
		changes := new(int)
		all := append([]StepperOption{StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数量"),
			StepperOnChange(func() { (*changes)++ })}, opts...)
		tt := ui.NewTester(func() {
			Apply(Light())
			Stepper(v, all...)
		}, 320, 120)
		tt.Frame()
		tt.Frame()
		return tt, v, changes
	}
	fieldValue := func(tt *ui.Tester) string {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleTextField, "数量")
		if !ok {
			t.Fatal("找不到带朗读名的 Stepper 输入框")
		}
		return info.Value
	}

	defTT, _, _ := mk()
	defer defTT.Close()
	falseTT, _, _ := mk(StepperInputReadOnly(false))
	defer falseTT.Close()
	readTT, value, changes := mk(StepperInputReadOnly(true))
	defer readTT.Close()

	// readOnly 不改变静态视觉；默认、显式 false、true 三者整图一致。
	if !bytes.Equal(defTT.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("StepperInputReadOnly(false) 应与未传整图一致")
	}
	if !bytes.Equal(defTT.Image().Pix, readTT.Image().Pix) {
		t.Fatal("StepperInputReadOnly(true) 应只改变编辑语义、静态整图不变")
	}
	if info, ok := defTT.AccessByRole(ui.RoleTextField, "数量"); !ok || info.ReadOnly {
		t.Fatalf("默认 Stepper 输入框应为可编辑且 ReadOnly=false: ok=%v info=%+v", ok, info)
	}
	info, ok := readTT.AccessByRole(ui.RoleTextField, "数量")
	if !ok || !info.ReadOnly || !info.Focusable || info.Disabled || info.Value != "3" {
		t.Fatalf("StepperInputReadOnly(true) 输入框应为 ReadOnly/Focusable/非Disabled/值3: ok=%v info=%+v", ok, info)
	}

	if err := readTT.Focus("数量"); err != nil {
		t.Fatalf("只读 Stepper 输入框应仍可聚焦: %v", err)
	}
	readTT.Frame()
	// 本地既有键盘步进（非上游扩展）在只读下必须停止，不能绕过只读改值。
	for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		readTT.Key(0, key)
		readTT.Frame()
		if value.Get() != 3 || *changes != 0 || fieldValue(readTT) != "3" {
			t.Fatalf("只读时按 %v 不应步进/跳边界: value=%v changes=%d text=%q", key, value.Get(), *changes, fieldValue(readTT))
		}
	}
	// 真正的 TextInputElement ReadOnly：键入不能改变文本或提交值。
	readTT.Type("9")
	readTT.Frame()
	if value.Get() != 3 || *changes != 0 || fieldValue(readTT) != "3" {
		t.Fatalf("只读时 Type 不应改值/文本/触发 OnChange: value=%v changes=%d text=%q", value.Get(), *changes, fieldValue(readTT))
	}
	if now, _ := readTT.AccessByRole(ui.RoleTextField, "数量"); !now.ReadOnly || now.Value != "3" {
		t.Fatalf("只读输入尝试后仍应 ReadOnly=true 且值为3: %+v", now)
	}

	// +/− 按钮仍工作，并触发 OnChange、同步展示文本。
	if err := readTT.Click("增加"); err != nil {
		t.Fatalf("只读时点击增加按钮应可点: %v", err)
	}
	readTT.Frame()
	if value.Get() != 4 || *changes != 1 || fieldValue(readTT) != "4" {
		t.Fatalf("只读时增加按钮应 3→4 并触发一次 OnChange: value=%v changes=%d text=%q", value.Get(), *changes, fieldValue(readTT))
	}
	if err := readTT.Click("减少"); err != nil {
		t.Fatalf("只读时点击减少按钮应可点: %v", err)
	}
	readTT.Frame()
	if value.Get() != 3 || *changes != 2 || fieldValue(readTT) != "3" {
		t.Fatalf("只读时减少按钮应 4→3 并再触发 OnChange: value=%v changes=%d text=%q", value.Get(), *changes, fieldValue(readTT))
	}

	// 既有范围边界/disabled 语义保持：到上限后增加按钮 Disabled、点击不改值。
	value.Set(10)
	readTT.Frame()
	plus, plusOK := readTT.AccessByRole(ui.RoleButton, "增加")
	minus, minusOK := readTT.AccessByRole(ui.RoleButton, "减少")
	if !plusOK || !plus.Disabled || !minusOK || minus.Disabled {
		t.Fatalf("上限10时只读 Stepper 按钮 disabled 应仍为 增加=true/减少=false: plus=%+v minus=%+v", plus, minus)
	}
	_ = readTT.Click("增加")
	readTT.Frame()
	if value.Get() != 10 || *changes != 2 {
		t.Fatalf("上限处只读 Stepper 增加不应改值/触发 OnChange: value=%v changes=%d", value.Get(), *changes)
	}

	// 与 StepperDisabled(true) 组合：同时暴露只读 + 禁用，不可聚焦。
	both := ui.NewTester(func() {
		Apply(Light())
		Stepper(ui.NewSignal(3.0), StepperRange(0, 10), StepperStep(1), StepperInputReadOnly(true),
			StepperDisabled(true), StepperAriaLabel("数量"))
	}, 320, 120)
	defer both.Close()
	both.Frame()
	both.Frame()
	bi, ok := both.AccessByRole(ui.RoleTextField, "数量")
	if !ok || !bi.ReadOnly || !bi.Disabled || bi.Focusable {
		t.Fatalf("readOnly+disabled 应同时 ReadOnly/Disabled 且不可聚焦: ok=%v info=%+v", ok, bi)
	}
}

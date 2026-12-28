package antmobile

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileStepperFocusCallbacks(t *testing.T) {
	v := ui.NewSignal(1.2)
	changes, formats, foci, blurs := 0, 0, 0, 0
	focusAtFormats, blurAtFormats := -1, -1
	tt := ui.NewTester(func() {
		Apply(Light())
		Stepper(v, StepperRange(0, 10), StepperStep(0.01), StepperAriaLabel("数量"),
			StepperFormatter(func(x float64) string {
				formats++
				return fmt.Sprintf("%.2f", x)
			}),
			StepperOnFocus(func() {
				foci++
				focusAtFormats = formats
			}),
			StepperOnBlur(func() {
				blurs++
				blurAtFormats = formats
			}),
			StepperOnChange(func() { changes++ }),
		)
	}, 320, 120)
	defer tt.Close()
	tt.Frame()
	tt.Frame()
	fieldValue := func() string {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleTextField, "数量")
		if !ok {
			t.Fatal("找不到 Stepper 输入框")
		}
		return info.Value
	}
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

	if fieldValue() != "1.20" || formats == 0 || foci != 0 || blurs != 0 || v.Get() != 1.2 || changes != 0 {
		t.Fatalf("初建不应触发焦点回调/改值: text=%q formats=%d foci=%d blurs=%d v=%v changes=%d", fieldValue(), formats, foci, blurs, v.Get(), changes)
	}

	beforeFocus := formats
	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Frame()
	if foci != 1 || blurs != 0 || !tt.Focused("数量") || fieldValue() != "1.2" ||
		formats != beforeFocus || focusAtFormats != beforeFocus || v.Get() != 1.2 || changes != 0 {
		t.Fatalf("首次聚焦应仅 OnFocus 一次、显示原始 1.2、不调用 formatter/OnChange: text=%q formats=%d(focusAt=%d, before=%d) foci=%d blurs=%d v=%v changes=%d focused=%v",
			fieldValue(), formats, focusAtFormats, beforeFocus, foci, blurs, v.Get(), changes, tt.Focused("数量"))
	}

	beforeBlur := formats
	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("已聚焦时再次 Focus 失败: %v", err)
	}
	tt.Frame()
	if foci != 1 || blurs != 0 || !tt.Focused("数量") || fieldValue() != "1.2" {
		t.Fatalf("已聚焦时再次 Focus 不应重复 OnFocus/改文本/失焦: foci=%d blurs=%d focused=%v text=%q", foci, blurs, tt.Focused("数量"), fieldValue())
	}
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	if blurs != 1 || foci != 1 || tt.Focused("数量") || fieldValue() != "1.20" ||
		formats <= beforeBlur || blurAtFormats != formats || v.Get() != 1.2 || changes != 0 {
		t.Fatalf("失焦应先 display 回 1.20 再 OnBlur 一次，不改值/OnChange: text=%q formats=%d(blurAt=%d, before=%d) foci=%d blurs=%d v=%v changes=%d focused=%v",
			fieldValue(), formats, blurAtFormats, beforeBlur, foci, blurs, v.Get(), changes, tt.Focused("数量"))
	}

	// 已失焦后再点外部/切到其它地方，不应重复 OnBlur。
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	if blurs != 1 || foci != 1 {
		t.Fatalf("已失焦时再点外部不应重复 OnBlur: foci=%d blurs=%d", foci, blurs)
	}

	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("再次聚焦失败: %v", err)
	}
	tt.Frame()
	if foci != 2 || blurs != 1 || !tt.Focused("数量") || fieldValue() != "1.2" {
		t.Fatalf("重新聚焦应 OnFocus 到 2/OnBlur 仍 1/文本 1.2: foci=%d blurs=%d text=%q focused=%v", foci, blurs, fieldValue(), tt.Focused("数量"))
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("2.5")
	tt.Frame()
	if !near(v.Get(), 2.5) || changes != 1 || foci != 2 || blurs != 1 || fieldValue() != "2.5" {
		t.Fatalf("聚焦中键入 2.5 应 1.2→2.5/OnChange1/不改焦点计数且保留键入文本: v=%v changes=%d foci=%d blurs=%d text=%q", v.Get(), changes, foci, blurs, fieldValue())
	}
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	if blurs != 2 || foci != 2 || fieldValue() != "2.50" || !near(v.Get(), 2.5) || changes != 1 {
		t.Fatalf("失焦应 OnBlur 到 2、显示 2.50、不改 2.5/changes1: foci=%d blurs=%d text=%q v=%v changes=%d", foci, blurs, fieldValue(), v.Get(), changes)
	}

	// 非聚焦程序 Set 仅格式化显示，不触发焦点回调或 OnChange。
	v.Set(3.0)
	tt.Frame()
	if foci != 2 || blurs != 2 || fieldValue() != "3.00" || v.Get() != 3.0 || changes != 1 {
		t.Fatalf("程序 Set 3 应显示 3.00 而不触发焦点回调/OnChange: foci=%d blurs=%d text=%q v=%v changes=%d", foci, blurs, fieldValue(), v.Get(), changes)
	}

	nilTT := ui.NewTester(func() {
		Apply(Light())
		Stepper(ui.NewSignal(1.2), StepperRange(0, 10), StepperStep(0.01), StepperAriaLabel("数量"),
			StepperOnFocus(nil), StepperOnBlur(nil))
	}, 320, 120)
	defer nilTT.Close()
	nilTT.Frame()
	nilTT.Frame()
	if err := nilTT.Focus("数量"); err != nil {
		t.Fatalf("nil 回调不应影响聚焦: %v", err)
	}
	nilTT.Frame()
	if !nilTT.Focused("数量") {
		t.Fatal("nil 回调时仍应真实聚焦")
	}
	nilTT.ClickAt(ui.Point{X: 300, Y: 100})
	nilTT.Frame()
	if nilTT.Focused("数量") {
		t.Fatal("nil 回调时仍应真实失焦")
	}
}

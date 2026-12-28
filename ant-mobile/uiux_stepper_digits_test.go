package antmobile

import (
	"bytes"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileStepperDigits(t *testing.T) {
	mk := func(initial float64, opts ...StepperOption) (*ui.Tester, *ui.Signal[float64], *int) {
		t.Helper()
		v := ui.NewSignal(initial)
		changes := new(int)
		all := append([]StepperOption{
			StepperRange(0, 10), StepperStep(0.01), StepperAriaLabel("数量"),
			StepperOnChange(func() { (*changes)++ }),
		}, opts...)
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
			t.Fatal("找不到 Stepper 输入框")
		}
		return info.Value
	}
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

	def, _, _ := mk(1.2)
	defer def.Close()
	neg, _, _ := mk(1.2, StepperDigits(-1))
	defer neg.Close()
	if !bytes.Equal(def.Image().Pix, neg.Image().Pix) {
		t.Fatal("StepperDigits(-1) 应与未传整图一致")
	}
	if got := fieldValue(def); got != "1.2" {
		t.Fatalf("默认整数格式应保持 1.2, got %q", got)
	}
	if got := fieldValue(neg); got != "1.2" {
		t.Fatalf("StepperDigits(-1) 应保持旧格式 1.2, got %q", got)
	}

	tt, v, changes := mk(1.2, StepperDigits(2))
	defer tt.Close()
	if got := fieldValue(tt); got != "1.20" {
		t.Fatalf("digits=2 初值应显示 1.20, got %q", got)
	}
	if v.Get() != 1.2 {
		t.Fatalf("构造期 digits 只影响显示，不应改信号初值: %v", v.Get())
	}
	if err := tt.Click("增加"); err != nil {
		t.Fatalf("点击增加失败: %v", err)
	}
	tt.Frame()
	if !near(v.Get(), 1.21) || *changes != 1 || fieldValue(tt) != "1.21" {
		t.Fatalf("增加后应 1.21/显示1.21/OnChange1: v=%v changes=%d text=%q", v.Get(), *changes, fieldValue(tt))
	}
	if err := tt.Click("减少"); err != nil {
		t.Fatalf("点击减少失败: %v", err)
	}
	tt.Frame()
	if !near(v.Get(), 1.2) || *changes != 2 || fieldValue(tt) != "1.20" {
		t.Fatalf("减少后应 1.2/显示1.20/OnChange2: v=%v changes=%d text=%q", v.Get(), *changes, fieldValue(tt))
	}

	// 聚焦时显示原始数值，输入 3.456 后按步长归一化并取整到两位，失焦格式化。
	if err := tt.Focus("数量"); err != nil {
		t.Fatalf("聚焦失败: %v", err)
	}
	tt.Frame()
	if got := fieldValue(tt); got != "1.2" {
		t.Fatalf("digits=2 聚焦时应显示原始数值 1.2, got %q", got)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("3.456")
	tt.Frame()
	if !near(v.Get(), 3.46) || *changes != 3 || fieldValue(tt) != "3.456" {
		t.Fatalf("输入 3.456 应提交 3.46、聚焦中保留文本 3.456、OnChange3: v=%v changes=%d text=%q", v.Get(), *changes, fieldValue(tt))
	}
	tt.ClickAt(ui.Point{X: 300, Y: 100})
	tt.Frame()
	if !near(v.Get(), 3.46) || *changes != 3 || fieldValue(tt) != "3.46" {
		t.Fatalf("失焦应格式化 3.46 且不改值/不重复 OnChange: v=%v changes=%d text=%q", v.Get(), *changes, fieldValue(tt))
	}

	// 非聚焦程序赋值只格式化显示（不反写信号、不触发 OnChange）。
	v.Set(2.346)
	tt.Frame()
	if v.Get() != 2.346 || *changes != 3 || fieldValue(tt) != "2.35" {
		t.Fatalf("程序 Set 2.346 应显示 2.35 而信号仍 2.346/不改 changes: v=%v changes=%d text=%q", v.Get(), *changes, fieldValue(tt))
	}

	zero, zv, zeroCh := mk(2.6, StepperDigits(0))
	defer zero.Close()
	if got := fieldValue(zero); got != "3" {
		t.Fatalf("digits=0 应四舍五入显示 3, got %q", got)
	}
	if err := zero.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	zero.Frame()
	if got := fieldValue(zero); got != "2.6" {
		t.Fatalf("digits=0 聚焦应显示原始值 2.6, got %q", got)
	}
	zero.Key(ui.Ctrl, ui.KeyA)
	zero.Type("2.7")
	zero.Frame()
	if !near(zv.Get(), 3) || *zeroCh != 1 || fieldValue(zero) != "2.7" {
		t.Fatalf("digits=0 提交 2.7 应取整为 3、聚焦保留 2.7、OnChange1: v=%v changes=%d text=%q", zv.Get(), *zeroCh, fieldValue(zero))
	}
	zero.ClickAt(ui.Point{X: 300, Y: 100})
	zero.Frame()
	if !near(zv.Get(), 3) || *zeroCh != 1 || fieldValue(zero) != "3" {
		t.Fatalf("digits=0 失焦应显示 3 且不重复 OnChange: v=%v changes=%d text=%q", zv.Get(), *zeroCh, fieldValue(zero))
	}
}

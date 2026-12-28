package antmobile

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIUXMobileStepperFormatterParser(t *testing.T) {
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
	nils, _, _ := mk(1.2, StepperFormatter(nil), StepperParser(nil))
	defer nils.Close()
	if !bytes.Equal(def.Image().Pix, nils.Image().Pix) || fieldValue(nils) != "1.2" {
		t.Fatal("StepperFormatter(nil)+StepperParser(nil) 应与默认整图/文本一致")
	}

	// formatter 决定非聚焦显示，聚焦显示原始数值，失焦/按钮步进后回到 formatter。
	fy, fv, fch := mk(1.2, StepperFormatter(func(v float64) string {
		return fmt.Sprintf("￥%.2f", v)
	}))
	defer fy.Close()
	if got := fieldValue(fy); got != "￥1.20" {
		t.Fatalf("formatter 初值显示应为 ￥1.20, got %q", got)
	}
	if err := fy.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	fy.Frame()
	if got := fieldValue(fy); got != "1.2" {
		t.Fatalf("formatter 聚焦应显示原始数值 1.2, got %q", got)
	}
	fy.ClickAt(ui.Point{X: 300, Y: 100})
	fy.Frame()
	if !near(fv.Get(), 1.2) || *fch != 0 || fieldValue(fy) != "￥1.20" {
		t.Fatalf("formatter 失焦应回显 ￥1.20 且不改值/changes: v=%v changes=%d text=%q", fv.Get(), *fch, fieldValue(fy))
	}
	if err := fy.Click("增加"); err != nil {
		t.Fatal(err)
	}
	fy.Frame()
	if !near(fv.Get(), 1.21) || *fch != 1 || fieldValue(fy) != "￥1.21" {
		t.Fatalf("formatter 下增加应 1.21/￥1.21/changes1: v=%v changes=%d text=%q", fv.Get(), *fch, fieldValue(fy))
	}

	// formatter 优先于 digits 的显示；digits 仍对提交值取整。
	both, bv, bch := mk(1.2, StepperDigits(2), StepperFormatter(func(v float64) string {
		return fmt.Sprintf("%.1f", v)
	}))
	defer both.Close()
	if got := fieldValue(both); got != "1.2" {
		t.Fatalf("formatter 应优先 digits 显示（1.2 而非 1.20）, got %q", got)
	}
	if err := both.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	both.Frame()
	if got := fieldValue(both); got != "1.2" {
		t.Fatalf("formatter+digits 聚焦应原始值 1.2, got %q", got)
	}
	both.Key(ui.Ctrl, ui.KeyA)
	both.Type("3.456")
	both.Frame()
	if !near(bv.Get(), 3.46) || *bch != 1 || fieldValue(both) != "3.456" {
		t.Fatalf("formatter+digits 输入 3.456 应 digits 取整为 3.46/聚焦保留 3.456/changes1: v=%v changes=%d text=%q", bv.Get(), *bch, fieldValue(both))
	}
	both.ClickAt(ui.Point{X: 300, Y: 100})
	both.Frame()
	if fieldValue(both) != "3.5" || *bch != 1 {
		t.Fatalf("formatter 失焦应显示 3.5 且不重复 OnChange, got %q changes=%d", fieldValue(both), *bch)
	}

	// parser 替代默认解析：接受 v= 前缀文本，聚焦保留键入原文，失焦按 digits 格式化。
	pp, pv, pch := mk(1.2, StepperDigits(2), StepperParser(func(text string) float64 {
		f, err := strconv.ParseFloat(strings.TrimPrefix(text, "v="), 64)
		if err != nil {
			return math.NaN()
		}
		return f
	}))
	defer pp.Close()
	if got := fieldValue(pp); got != "1.20" {
		t.Fatalf("parser 不改变 digits 初值显示 1.20, got %q", got)
	}
	if err := pp.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	pp.Frame()
	if got := fieldValue(pp); got != "1.2" {
		t.Fatalf("parser 聚焦应原始值 1.2, got %q", got)
	}
	pp.Key(ui.Ctrl, ui.KeyA)
	pp.Type("v=7.346")
	pp.Frame()
	if !near(pv.Get(), 7.35) || *pch != 1 || fieldValue(pp) != "v=7.346" {
		t.Fatalf("parser 应把 v=7.346 经 step/digits 归一为 7.35、聚焦保留原文、changes1: v=%v changes=%d text=%q", pv.Get(), *pch, fieldValue(pp))
	}
	pp.ClickAt(ui.Point{X: 300, Y: 100})
	pp.Frame()
	if !near(pv.Get(), 7.35) || *pch != 1 || fieldValue(pp) != "7.35" {
		t.Fatalf("parser 失焦应显示 digits 格式 7.35 且不改值/changes: v=%v changes=%d text=%q", pv.Get(), *pch, fieldValue(pp))
	}
	if err := pp.Focus("数量"); err != nil {
		t.Fatal(err)
	}
	pp.Frame()
	pp.Key(ui.Ctrl, ui.KeyA)
	pp.Type("bad")
	pp.Frame()
	if !near(pv.Get(), 7.35) || *pch != 1 || fieldValue(pp) != "bad" {
		t.Fatalf("parser 返回 NaN 应不提交且保留键入文本 bad: v=%v changes=%d text=%q", pv.Get(), *pch, fieldValue(pp))
	}
	pp.ClickAt(ui.Point{X: 300, Y: 100})
	pp.Frame()
	if !near(pv.Get(), 7.35) || *pch != 1 || fieldValue(pp) != "7.35" {
		t.Fatalf("parser 无效文本失焦应回显 7.35 且不改值/changes: v=%v changes=%d text=%q", pv.Get(), *pch, fieldValue(pp))
	}
}

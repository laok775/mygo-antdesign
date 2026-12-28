package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxTextAreaFieldHeight 量取多行输入区本体高度（不含字数统计行）。
func uiuxTextAreaFieldHeight(t *testing.T, tt *ui.Tester, want float32) float32 {
	t.Helper()
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleTextField, "描述")
	if !ok {
		t.Fatalf("找不到带占位名「描述」的多行输入区")
	}
	if math.Abs(float64(info.Bounds.H-want)) > 0.3 {
		t.Fatalf("多行输入区高度=%.2f，want %.2f（info=%+v）", info.Bounds.H, want, info.Bounds)
	}
	return info.Bounds.H
}

// TestUIUXMobileTextAreaRowsFixed：antd-mobile TextArea 默认 rows=2、rows 是
// 固定高度（超出滚动），而不是最小高度。旧实现 field.Lines(rows, 0) 被 MyGo
// 当成“至少 3 段”的无界高度，rows=2/3/4 全为 3 行（76.5px）。修复后用
// Lines(rows, rows)：默认与显式 2 行=2×25.5=51，3 行=76.5，4 行=102；
// 超出内容不撑高，n<=0 回落默认 2 行。
func TestUIUXMobileTextAreaRowsFixed(t *testing.T) {
	cases := []struct {
		name    string
		initial string
		opts    []TextAreaOption
		want    float32
	}{
		{"default", "", nil, 51},
		{"explicit2", "", []TextAreaOption{TextAreaRows(2)}, 51},
		{"rows3", "", []TextAreaOption{TextAreaRows(3)}, 76.5},
		{"rows4", "", []TextAreaOption{TextAreaRows(4)}, 102},
		{"rows0fallback", "", []TextAreaOption{TextAreaRows(0)}, 51},
		{"rows2overflow", "一\n二\n三\n四\n五", []TextAreaOption{TextAreaRows(2)}, 51},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := ui.NewSignal(tc.initial)
			tt := ui.NewTester(func() {
				Apply(Light())
				opts := append([]TextAreaOption{TextAreaPlaceholder("描述")}, tc.opts...)
				TextArea(q, opts...)
			}, 300, 240)
			defer tt.Close()
			uiuxTextAreaFieldHeight(t, tt, tc.want)
			if tc.name == "rows4" {
				if err := tt.Focus("描述"); err != nil {
					t.Fatalf("聚焦多行输入区失败: %v", err)
				}
				tt.Type("附加")
				tt.Frame()
				uiuxTextAreaFieldHeight(t, tt, 102)
			}
		})
	}
}

// TestUIUXMobileTextAreaAutoSize：TextAreaAutoSize 对齐 antd-mobile autoSize
// 的行数区间——初始内容不足 minRows 时保持 minRows 高；内容增高逐帧长高；
// 超过 maxRows 后截在上限并内部滚动；maxRows<=0 时不限；minRows<=0 回落
// TextAreaRows；maxRows<minRows 按 minRows；固定 TextAreaRows 仍优先（未启用
// AutoSize 时不受内容影响）。
func TestUIUXMobileTextAreaAutoSize(t *testing.T) {
	row := float32(25.5)
	t.Run("growsToCap", func(t *testing.T) {
		q := ui.NewSignal("一")
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(q, TextAreaPlaceholder("描述"), TextAreaAutoSize(2, 4))
		}, 300, 300)
		defer tt.Close()
		uiuxTextAreaFieldHeight(t, tt, 2*row)
		q.Set("一\n二\n三")
		tt.Frame()
		uiuxTextAreaFieldHeight(t, tt, 3*row)
		q.Set("一\n二\n三\n四\n五")
		tt.Frame()
		uiuxTextAreaFieldHeight(t, tt, 4*row)
		q.Set("一")
		tt.Frame()
		uiuxTextAreaFieldHeight(t, tt, 2*row)
	})
	t.Run("unbounded", func(t *testing.T) {
		q := ui.NewSignal("一\n二\n三\n四\n五")
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(q, TextAreaPlaceholder("描述"), TextAreaAutoSize(2, 0))
		}, 300, 300)
		defer tt.Close()
		uiuxTextAreaFieldHeight(t, tt, 5*row)
	})
	t.Run("minFallbackAndInverted", func(t *testing.T) {
		q := ui.NewSignal("一")
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(q, TextAreaPlaceholder("描述"), TextAreaRows(3), TextAreaAutoSize(0, 4))
		}, 300, 300)
		defer tt.Close()
		uiuxTextAreaFieldHeight(t, tt, 3*row)

		q2 := ui.NewSignal("一")
		tt2 := ui.NewTester(func() {
			Apply(Light())
			TextArea(q2, TextAreaPlaceholder("描述"), TextAreaAutoSize(3, 2))
		}, 300, 300)
		defer tt2.Close()
		uiuxTextAreaFieldHeight(t, tt2, 3*row)
	})
	t.Run("fixedRowsIgnoredByContent", func(t *testing.T) {
		q := ui.NewSignal("一\n二\n三\n四\n五")
		tt := ui.NewTester(func() {
			Apply(Light())
			TextArea(q, TextAreaPlaceholder("描述"), TextAreaRows(2))
		}, 300, 300)
		defer tt.Close()
		uiuxTextAreaFieldHeight(t, tt, 2*row)
	})
}

// TestUIUXMobileTextAreaReadOnly：只读态静态外观与普通一致（不淡化、不改色，
// 仍可聚焦/选择/复制），但键入不改变信号、不触发 OnChange；Disable 仍独立
// 生效；ReadOnly(false) 与未传整图一致。
func TestUIUXMobileTextAreaReadOnly(t *testing.T) {
	mk := func(initial string, opts ...TextAreaOption) (*ui.Tester, *ui.Signal[string]) {
		q := ui.NewSignal(initial)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Gap(8)).Children(func() {
				TextArea(q, append([]TextAreaOption{TextAreaPlaceholder("描述")}, opts...)...)
				Button("外部区域", ButtonOnClick(func() {}))
			})
		}, 300, 180)
		tt.Frame()
		return tt, q
	}
	plain, _ := mk("abc")
	defer plain.Close()
	explicitFalse, _ := mk("abc", TextAreaReadOnly(false))
	defer explicitFalse.Close()
	if !bytes.Equal(plain.Image().Pix, explicitFalse.Image().Pix) {
		t.Fatal("TextAreaReadOnly(false) 应与未传整图一致")
	}
	ro, q := mk("abc", TextAreaReadOnly(true))
	defer ro.Close()
	if !bytes.Equal(plain.Image().Pix, ro.Image().Pix) {
		t.Fatal("TextAreaReadOnly(true) 只应改变交互语义，静态图应与普通一致（不淡化不换色）")
	}
	info, ok := ro.AccessByRole(ui.RoleTextField, "描述")
	if !ok || !info.ReadOnly || !info.Focusable || info.Disabled || info.Value != "abc" {
		t.Fatalf("只读多行输入应为 ReadOnly/Focusable/非Disabled/Value=abc: ok=%v info=%+v", ok, info)
	}
	plainInfo, ok := plain.AccessByRole(ui.RoleTextField, "描述")
	if !ok || plainInfo.ReadOnly || !plainInfo.Focusable || plainInfo.Disabled {
		t.Fatalf("普通多行输入不应 ReadOnly/Disabled 且可聚焦: ok=%v info=%+v", ok, plainInfo)
	}
	changes := 0
	ro2, q2 := mk("abc", TextAreaReadOnly(true), TextAreaOnChange(func() { changes++ }))
	defer ro2.Close()
	if err := ro2.Focus("描述"); err != nil {
		t.Fatalf("只读输入应可聚焦: %v", err)
	}
	ro2.Type("x")
	ro2.Frame()
	if q2.Get() != "abc" || changes != 0 {
		t.Fatalf("只读态键入不应改值/触发 OnChange: q=%q changes=%d", q2.Get(), changes)
	}
	if !ro2.Focused("描述") {
		t.Fatal("只读输入应保持可聚焦")
	}
	// 程序 Set 仍反映到只读输入（受控值语义不变）。
	q2.Set("reset")
	ro2.Frame()
	if info2, _ := ro2.AccessByRole(ui.RoleTextField, "描述"); info2.Value != "reset" {
		t.Fatalf("只读输入应继续显示受控信号值: value=%q", info2.Value)
	}
	dis, _ := mk("abc", TextAreaReadOnly(true), TextAreaDisabled(true))
	defer dis.Close()
	di, ok := dis.AccessByRole(ui.RoleTextField, "描述")
	if !ok || !di.Disabled || !di.ReadOnly || di.Focusable {
		t.Fatalf("ReadOnly+Disabled 应同时 Disabled/ReadOnly 且不可聚焦: ok=%v info=%+v", ok, di)
	}
	_ = q
}

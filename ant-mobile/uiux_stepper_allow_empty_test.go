package antmobile

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// stepperEmptyEnv 是一个启用 StepperAllowEmpty 的 Stepper 测试夹具：value 为
// 保留数值信号，empty 为逻辑空态信号，changes/focuses/blurs 统计对应回调。
type stepperEmptyEnv struct {
	tt      *ui.Tester
	value   *ui.Signal[float64]
	empty   *ui.Signal[bool]
	changes *int
	focuses *int
	blurs   *int
}

func newStepperEmptyEnv(t *testing.T, initial float64, initialEmpty bool, opts ...StepperOption) *stepperEmptyEnv {
	t.Helper()
	v := ui.NewSignal(initial)
	e := ui.NewSignal(initialEmpty)
	changes, focuses, blurs := new(int), new(int), new(int)
	all := []StepperOption{
		StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数量"),
		StepperAllowEmpty(e),
		StepperOnChange(func() { (*changes)++ }),
		StepperOnFocus(func() { (*focuses)++ }),
		StepperOnBlur(func() { (*blurs)++ }),
	}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		Stepper(v, all...)
	}, 320, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return &stepperEmptyEnv{tt: tt, value: v, empty: e, changes: changes, focuses: focuses, blurs: blurs}
}

// newStepperPlain 是不启用 StepperAllowEmpty 的旧 Stepper 夹具。
func newStepperPlain(t *testing.T, initial float64, opts ...StepperOption) (*ui.Tester, *ui.Signal[float64], *int) {
	t.Helper()
	v := ui.NewSignal(initial)
	changes := new(int)
	all := []StepperOption{
		StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数量"),
		StepperOnChange(func() { (*changes)++ }),
	}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		Stepper(v, all...)
	}, 320, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt, v, changes
}

func stepperFieldValue(t *testing.T, tt *ui.Tester, label string) string {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("找不到 Stepper 输入框（RoleTextField/%q）", label)
	}
	return info.Value
}

func (h *stepperEmptyEnv) field(t *testing.T) ui.AccessInfo {
	t.Helper()
	info, ok := h.tt.AccessByRole(ui.RoleTextField, "数量")
	if !ok {
		t.Fatal("找不到 Stepper 输入框（RoleTextField/数量）")
	}
	return info
}

func (h *stepperEmptyEnv) text(t *testing.T) string {
	t.Helper()
	return h.field(t).Value
}

func (h *stepperEmptyEnv) button(t *testing.T, name string) ui.AccessInfo {
	t.Helper()
	info, ok := h.tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("找不到 Stepper 按钮 %q", name)
	}
	return info
}

func (h *stepperEmptyEnv) focus(t *testing.T) {
	t.Helper()
	if err := h.tt.Focus("数量"); err != nil {
		t.Fatalf("聚焦 Stepper 输入框失败: %v", err)
	}
	h.tt.Frame()
}

func (h *stepperEmptyEnv) blur(t *testing.T) {
	t.Helper()
	h.tt.ClickAt(ui.Point{X: 300, Y: 100})
	h.tt.Frame()
}

func (h *stepperEmptyEnv) typeText(t *testing.T, s string) {
	t.Helper()
	h.tt.Type(s)
	h.tt.Frame()
}

func (h *stepperEmptyEnv) replaceText(t *testing.T, s string) {
	t.Helper()
	h.tt.Key(ui.Ctrl, ui.KeyA)
	h.tt.Type(s)
	h.tt.Frame()
}

func (h *stepperEmptyEnv) clearText(t *testing.T) {
	t.Helper()
	h.tt.Key(ui.Ctrl, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace)
	h.tt.Frame()
}

func (h *stepperEmptyEnv) click(t *testing.T, name string) {
	t.Helper()
	if err := h.tt.Click(name); err != nil {
		t.Fatalf("点击 Stepper 按钮 %q 失败: %v", name, err)
	}
	h.tt.Frame()
}

func stepperNear(got, want float64) bool { return math.Abs(got-want) < 1e-9 }

// TestUIUXMobileStepperAllowEmptyDefaultUnchanged 锁定加法式：未传新选项、显式
// nil option、StepperAllowEmpty(nil) / nil 信号均保持旧整图/文本/行为；开启
// 但 empty=false 的非空初态也与旧整图一致。
func TestUIUXMobileStepperAllowEmptyDefaultUnchanged(t *testing.T) {
	t.Run("unset_nil_option_and_nil_signal_keep_pixels", func(t *testing.T) {
		defTT, _, _ := newStepperPlain(t, 3)
		explicitNilTT, _, _ := newStepperPlain(t, 3, nil)
		var nilEmpty *ui.Signal[bool]
		nilOptTT, _, _ := newStepperPlain(t, 3, StepperAllowEmpty(nil))
		nilSigTT, _, _ := newStepperPlain(t, 3, StepperAllowEmpty(nilEmpty))
		enabledTT := newStepperEmptyEnv(t, 3, false)

		defPix := defTT.Image().Pix
		for name, other := range map[string]*ui.Tester{
			"explicit nil option":       explicitNilTT,
			"StepperAllowEmpty(nil)":    nilOptTT,
			"StepperAllowEmpty(nilSig)": nilSigTT,
			"allowEmpty empty=false":    enabledTT.tt,
		} {
			if got := other.Image().Pix; len(got) != len(defPix) {
				t.Fatalf("%s: 整图尺寸不同 len=%d want=%d", name, len(got), len(defPix))
			} else {
				equal := true
				for i := range defPix {
					if got[i] != defPix[i] {
						equal = false
						break
					}
				}
				if !equal {
					t.Fatalf("%s: 整图与默认 Stepper 不一致", name)
				}
			}
			if h := stepperFieldValue(t, other, "数量"); h != "3" {
				t.Fatalf("%s: 文本应为 3, got %q", name, h)
			}
		}
		if got := enabledTT.text(t); got != "3" || enabledTT.empty.Peek() || *enabledTT.changes != 0 {
			t.Fatalf("allowEmpty 开启但 empty=false 的非空初态应保持旧显示/空态 false/无回调: text=%q empty=%v changes=%d", got, enabledTT.empty.Peek(), *enabledTT.changes)
		}
	})

	t.Run("default_clear_and_invalid_still_old_behavior", func(t *testing.T) {
		tt, v, changes := newStepperPlain(t, 3)
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("聚焦失败: %v", err)
		}
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
		if got := stepperFieldValue(t, tt, "数量"); got != "" || v.Get() != 3 || *changes != 0 {
			t.Fatalf("未启用 allowEmpty 清空输入应只显示空串、不提交不改信号不回调: text=%q v=%v changes=%d", got, v.Get(), *changes)
		}
		tt.ClickAt(ui.Point{X: 300, Y: 100})
		tt.Frame()
		if got := stepperFieldValue(t, tt, "数量"); got != "3" || v.Get() != 3 || *changes != 0 {
			t.Fatalf("未启用 allowEmpty 失焦应恢复旧值 3 且不回调: text=%q v=%v changes=%d", got, v.Get(), *changes)
		}
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("再次聚焦失败: %v", err)
		}
		tt.Frame()
		tt.Key(ui.Ctrl, ui.KeyA)
		tt.Type("bad")
		tt.Frame()
		if got := stepperFieldValue(t, tt, "数量"); got != "bad" || v.Get() != 3 || *changes != 0 {
			t.Fatalf("未启用 allowEmpty 非法文本应只显示键入原文、不提交不改信号不回调: text=%q v=%v changes=%d", got, v.Get(), *changes)
		}
		tt.ClickAt(ui.Point{X: 300, Y: 100})
		tt.Frame()
		if got := stepperFieldValue(t, tt, "数量"); got != "3" || v.Get() != 3 || *changes != 0 {
			t.Fatalf("未启用 allowEmpty 非法文本失焦应恢复旧值 3: text=%q v=%v changes=%d", got, v.Get(), *changes)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyInitialEmpty 覆盖初始 empty=true：显示空串（优先
// 于 digits/formatter）、读屏空值、按钮可点、聚焦/失焦仍空且不回调/不写值。
func TestUIUXMobileStepperAllowEmptyInitialEmpty(t *testing.T) {
	formats := 0
	h := newStepperEmptyEnv(t, 5, true, StepperDigits(2), StepperFormatter(func(v float64) string {
		formats++
		return fmt.Sprintf("￥%.2f", v)
	}))
	if !h.empty.Peek() || h.value.Peek() != 5 || *h.changes != 0 {
		t.Fatalf("初始 empty=true 应保持 empty/value/无回调: empty=%v v=%v changes=%d", h.empty.Peek(), h.value.Peek(), *h.changes)
	}
	info := h.field(t)
	if info.Role != ui.RoleTextField || info.Name != "数量" || info.Value != "" ||
		!info.Focusable || info.Disabled || info.ReadOnly {
		t.Fatalf("空态读屏应为 RoleTextField/数量/Value=\"\"/可聚焦/非禁用/非只读: %+v", info)
	}
	if formats != 0 {
		t.Fatalf("空态显示应优先于 formatter，构造期不应调用 formatter: formats=%d", formats)
	}
	for _, name := range []string{"增加", "减少"} {
		if b := h.button(t, name); b.Disabled || b.Role != ui.RoleButton {
			t.Fatalf("空态按钮 %q 不应 disabled: %+v", name, b)
		}
	}

	h.focus(t)
	if h.text(t) != "" || formats != 0 || *h.focuses != 1 || *h.changes != 0 || h.value.Peek() != 5 {
		t.Fatalf("空态聚焦应仍显示空串/不调用 formatter/OnFocus 一次/不改值: text=%q formats=%d foci=%d changes=%d v=%v",
			h.text(t), formats, *h.focuses, *h.changes, h.value.Peek())
	}
	if now := h.field(t); now.Value != "" || !now.Focused {
		t.Fatalf("空态聚焦后读屏应为空值且标记聚焦: %+v", now)
	}
	h.blur(t)
	if h.text(t) != "" || formats != 0 || *h.blurs != 1 || *h.changes != 0 || h.value.Peek() != 5 {
		t.Fatalf("空态失焦应保持空串/value 5/不回调/OnBlur 一次: text=%q formats=%d blurs=%d changes=%d v=%v",
			h.text(t), formats, *h.blurs, *h.changes, h.value.Peek())
	}
	h.focus(t)
	if h.text(t) != "" || formats != 0 || *h.focuses != 2 || *h.changes != 0 {
		t.Fatalf("重聚焦空态应仍显示空串（不显示保留值 5）且不调用 formatter: text=%q formats=%d foci=%d changes=%d",
			h.text(t), formats, *h.focuses, *h.changes)
	}
}

// TestUIUXMobileStepperAllowEmptyUserClear 覆盖用户清空输入→empty=true/保留 value/
// OnChange 一次、失焦与重聚焦仍空、重复清空不重复回调、再键入有效值转非空。
func TestUIUXMobileStepperAllowEmptyUserClear(t *testing.T) {
	h := newStepperEmptyEnv(t, 3, false)
	h.focus(t)
	h.clearText(t)
	if !h.empty.Peek() || h.value.Peek() != 3 || *h.changes != 1 || h.text(t) != "" {
		t.Fatalf("清空输入应 empty=true/value=3/OnChange=1/显示空: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.blur(t)
	if !h.empty.Peek() || h.value.Peek() != 3 || *h.changes != 1 || h.text(t) != "" {
		t.Fatalf("失焦仍空应保持 empty/value/空串且不重复回调: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.focus(t)
	if h.text(t) != "" || !h.empty.Peek() || *h.changes != 1 || *h.focuses != 2 || *h.blurs != 1 {
		t.Fatalf("重聚焦仍空应显示空串、OnFocus 2/OnBlur 1、无新 OnChange: text=%q empty=%v changes=%d foci=%d blurs=%d",
			h.text(t), h.empty.Peek(), *h.changes, *h.focuses, *h.blurs)
	}
	h.clearText(t)
	if *h.changes != 1 || !h.empty.Peek() {
		t.Fatalf("已空时再次清空不应重复 OnChange: changes=%d empty=%v", *h.changes, h.empty.Peek())
	}
	h.typeText(t, "7")
	if h.empty.Peek() || h.value.Peek() != 7 || *h.changes != 2 || h.text(t) != "7" {
		t.Fatalf("空态键入 7 应提交 7/清 empty/OnChange=2/保留键入原文: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.blur(t)
	if h.text(t) != "7" || h.value.Peek() != 7 || *h.changes != 2 {
		t.Fatalf("失焦应显示 7 且不重复回调: text=%q v=%v changes=%d", h.text(t), h.value.Peek(), *h.changes)
	}
}

// TestUIUXMobileStepperAllowEmptyNonEmptyInput 覆盖非空态输入沿用 digits/formatter/
// parser 与归一化；聚焦显示键入原文，失焦格式化。
func TestUIUXMobileStepperAllowEmptyNonEmptyInput(t *testing.T) {
	t.Run("digits", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 1.2, false, StepperStep(0.01), StepperDigits(2))
		if h.text(t) != "1.20" || h.empty.Peek() || *h.changes != 0 {
			t.Fatalf("digits=2 初值应显示 1.20/非空/无回调: text=%q empty=%v changes=%d", h.text(t), h.empty.Peek(), *h.changes)
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("digits 聚焦应显示原始值 1.2, got %q", h.text(t))
		}
		h.replaceText(t, "3.456")
		if !stepperNear(h.value.Peek(), 3.46) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "3.456" {
			t.Fatalf("输入 3.456 应归一为 3.46/非空/OnChange=1/聚焦保留原文: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "3.46" || *h.changes != 1 {
			t.Fatalf("digits 失焦应显示 3.46 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("formatter", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 1.2, false, StepperStep(0.5), StepperFormatter(func(v float64) string {
			return fmt.Sprintf("￥%.2f", v)
		}))
		if h.text(t) != "￥1.20" || h.empty.Peek() {
			t.Fatalf("formatter 初值应显示 ￥1.20/非空: text=%q empty=%v", h.text(t), h.empty.Peek())
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("formatter 聚焦应显示原始值 1.2, got %q", h.text(t))
		}
		h.replaceText(t, "2.5")
		if !stepperNear(h.value.Peek(), 2.5) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "2.5" {
			t.Fatalf("formatter 下键入 2.5 应提交 2.5/非空/OnChange=1/保留原文: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "￥2.50" || *h.changes != 1 {
			t.Fatalf("formatter 失焦应显示 ￥2.50 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("parser_valid", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 1.2, false, StepperStep(0.01), StepperDigits(2),
			StepperParser(func(text string) float64 {
				f, err := strconv.ParseFloat(strings.TrimPrefix(text, "v="), 64)
				if err != nil {
					return math.NaN()
				}
				return f
			}))
		if h.text(t) != "1.20" {
			t.Fatalf("parser 不改变 digits 初值显示，应 1.20, got %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("parser 聚焦应显示原始值 1.2, got %q", h.text(t))
		}
		h.replaceText(t, "v=7.346")
		if !stepperNear(h.value.Peek(), 7.35) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "v=7.346" {
			t.Fatalf("parser 应把 v=7.346 归一为 7.35/非空/OnChange=1/保留原文: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "7.35" || *h.changes != 1 {
			t.Fatalf("parser 失焦应显示 digits 格式 7.35 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyInvalidText 覆盖 allowEmpty 开启时非法文本
// （默认 ParseFloat 失败、parser 返回 NaN/Inf）按空态处理：置 empty、保留 value、
// 仅在尚未空时 OnChange 一次；聚焦保留键入原文，失焦显示空。
func TestUIUXMobileStepperAllowEmptyInvalidText(t *testing.T) {
	t.Run("default_parse_failure_from_non_empty", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2, false)
		h.focus(t)
		h.replaceText(t, "bad")
		if !h.empty.Peek() || h.value.Peek() != 2 || *h.changes != 1 || h.text(t) != "bad" {
			t.Fatalf("非法文本应置空/保留 2/OnChange=1/聚焦保留 bad: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if !h.empty.Peek() || h.value.Peek() != 2 || *h.changes != 1 || h.text(t) != "" {
			t.Fatalf("非法文本失焦应显示空串并保持 empty/2/不重复回调: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.focus(t)
		if h.text(t) != "" {
			t.Fatalf("空态重聚焦应显示空串, got %q", h.text(t))
		}
	})

	t.Run("invalid_while_already_empty_does_not_repeat", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2, true)
		h.focus(t)
		if h.text(t) != "" {
			t.Fatalf("初始空态聚焦应显示空串, got %q", h.text(t))
		}
		h.typeText(t, "bad")
		if !h.empty.Peek() || h.value.Peek() != 2 || *h.changes != 0 || h.text(t) != "bad" {
			t.Fatalf("空态输入非法文本不应重复回调且保留原文: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "" || *h.changes != 0 || !h.empty.Peek() || h.value.Peek() != 2 {
			t.Fatalf("空态非法文本失焦应回空串/不回调: text=%q changes=%d empty=%v v=%v",
				h.text(t), *h.changes, h.empty.Peek(), h.value.Peek())
		}
		h.focus(t)
		h.typeText(t, "4")
		if h.empty.Peek() || h.value.Peek() != 4 || *h.changes != 1 || h.text(t) != "4" {
			t.Fatalf("空态改键入有效 4 应清空态并 OnChange=1: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("parser_nan_from_non_empty", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2, false, StepperParser(func(string) float64 { return math.NaN() }))
		h.focus(t)
		h.replaceText(t, "oops")
		if !h.empty.Peek() || h.value.Peek() != 2 || *h.changes != 1 || h.text(t) != "oops" {
			t.Fatalf("parser NaN 应按空态处理: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "" || *h.changes != 1 {
			t.Fatalf("parser NaN 失焦应显示空串且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("parser_inf_from_non_empty", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2, false, StepperParser(func(string) float64 { return math.Inf(1) }))
		h.focus(t)
		h.replaceText(t, "oops")
		if !h.empty.Peek() || h.value.Peek() != 2 || *h.changes != 1 || h.text(t) != "oops" {
			t.Fatalf("parser +Inf 应按空态处理: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "" || *h.changes != 1 {
			t.Fatalf("parser +Inf 失焦应显示空串且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyPlusMinus 覆盖空态 +/-：以 0 为底数再走范围/
// step/digits 归一；结果等于保留旧值也清空并 OnChange 一次；min/max/step=0/小数。
func TestUIUXMobileStepperAllowEmptyPlusMinus(t *testing.T) {
	t.Run("minus_at_min_equals_retained", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 0, true)
		if b := h.button(t, "减少"); b.Disabled {
			t.Fatalf("空态时保留值在 min 不应让减少按钮 disabled: %+v", b)
		}
		h.click(t, "减少")
		if !stepperNear(h.value.Peek(), 0) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "0" {
			t.Fatalf("空态减少 0-1 应钳制为 0（等于保留值）且仍清空+OnChange 1: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		if b := h.button(t, "减少"); !b.Disabled {
			t.Fatalf("转非空并到 min=0 后减少按钮应恢复正常的边界 disabled: %+v", b)
		}
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("值 0 未到上界 10，增加按钮应可用: %+v", b)
		}
	})

	t.Run("plus_from_empty_base_zero_not_retained", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 5, true)
		h.click(t, "增加")
		if !stepperNear(h.value.Peek(), 1) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "1" {
			t.Fatalf("空态增加应按 0+1=1（不是保留值 5+1）: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("plus_at_max_retained_is_not_disabled", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 10, true)
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("空态时保留值在 max 不应让增加按钮 disabled: %+v", b)
		}
		h.click(t, "增加")
		if !stepperNear(h.value.Peek(), 1) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "1" {
			t.Fatalf("空态增加应按 0+1=1（不是从保留值 10 起跳）: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("min_above_zero_clamps", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 7, true, StepperRange(5, 10))
		h.click(t, "减少")
		if !stepperNear(h.value.Peek(), 5) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "5" {
			t.Fatalf("min=5 时空态减少 0-1 应钳制到 5: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h2 := newStepperEmptyEnv(t, 7, true, StepperRange(5, 10))
		h2.click(t, "增加")
		if !stepperNear(h2.value.Peek(), 5) || h2.empty.Peek() || *h2.changes != 1 || h2.text(t) != "5" {
			t.Fatalf("min=5 时空态增加 0+1 亦应钳制到 5: v=%v empty=%v changes=%d text=%q",
				h2.value.Peek(), h2.empty.Peek(), *h2.changes, h2.text(t))
		}
	})

	t.Run("has_max_clamps", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 0.2, true, StepperRange(0, 0.5))
		h.click(t, "增加")
		if !stepperNear(h.value.Peek(), 0.5) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "0.5" {
			t.Fatalf("max=0.5 时空态增加 0+1 应钳制到 0.5: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("step_zero", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 5, true, StepperStep(0))
		h.click(t, "增加")
		if !stepperNear(h.value.Peek(), 0) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "0" {
			t.Fatalf("step=0 空态增加 0+0=0 应清空并回调一次: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h2 := newStepperEmptyEnv(t, 7, true, StepperRange(3, 10), StepperStep(0))
		h2.click(t, "增加")
		if !stepperNear(h2.value.Peek(), 3) || h2.empty.Peek() || *h2.changes != 1 || h2.text(t) != "3" {
			t.Fatalf("step=0/min=3 空态增加应钳制到 3: v=%v empty=%v changes=%d text=%q",
				h2.value.Peek(), h2.empty.Peek(), *h2.changes, h2.text(t))
		}
	})

	t.Run("step_decimal_and_digits", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 5, true, StepperStep(0.1), StepperDigits(2))
		h.click(t, "增加")
		if !stepperNear(h.value.Peek(), 0.1) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "0.10" {
			t.Fatalf("step=0.1/digits=2 空态增加应得 0.1 显示 0.10: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
		h2 := newStepperEmptyEnv(t, 0.3, true, StepperStep(0.25), StepperDigits(2))
		h2.click(t, "减少")
		if !stepperNear(h2.value.Peek(), 0) || h2.empty.Peek() || *h2.changes != 1 || h2.text(t) != "0.00" {
			t.Fatalf("step=0.25/digits=2 空态减少 0-0.25 应钳制为 0 显示 0.00: v=%v empty=%v changes=%d text=%q",
				h2.value.Peek(), h2.empty.Peek(), *h2.changes, h2.text(t))
		}
	})
}

// TestUIUXMobileStepperAllowEmptyEmptyButtonsNotDisabled 锁定空态边界：保留值在
// min/max 时对应按钮也不报 disabled；转成数值后才恢复普通边界禁用。
func TestUIUXMobileStepperAllowEmptyEmptyButtonsNotDisabled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		retain float64
	}{
		{name: "retained_at_min", retain: 0},
		{name: "retained_at_max", retain: 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newStepperEmptyEnv(t, tc.retain, true)
			for _, name := range []string{"增加", "减少"} {
				b := h.button(t, name)
				if b.Disabled || b.Role != ui.RoleButton || b.Name != name {
					t.Fatalf("空态（保留值 %v）按钮 %q 应为可点 RoleButton: %+v", tc.retain, name, b)
				}
			}
			if info := h.field(t); info.Disabled {
				t.Fatalf("空态输入框不应 disabled: %+v", info)
			}
		})
	}

	t.Run("boundary_applies_only_after_number", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 0, true)
		h.click(t, "增加") // 0+1=1
		if h.empty.Peek() || !stepperNear(h.value.Peek(), 1) {
			t.Fatalf("空态增加应得到 1: v=%v empty=%v", h.value.Peek(), h.empty.Peek())
		}
		if b := h.button(t, "减少"); b.Disabled {
			t.Fatalf("值 1 > min 0 时减少按钮应可用: %+v", b)
		}
		h.click(t, "减少") // 1→0
		if !stepperNear(h.value.Peek(), 0) || *h.changes != 2 {
			t.Fatalf("1 减少到 0 应改值并再回调一次: v=%v changes=%d", h.value.Peek(), *h.changes)
		}
		if b := h.button(t, "减少"); !b.Disabled {
			t.Fatalf("非空并到 min=0 后减少按钮应 disabled: %+v", b)
		}
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("值 0 未到 max=10，增加按钮应可用: %+v", b)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyKeyboard 覆盖空态 Up/Down/Home/End：按底数 0 或
// 边界归一，不出现从保留值起跳/NaN；结果等于保留值仍清空并回调；修饰键拦截。
func TestUIUXMobileStepperAllowEmptyKeyboard(t *testing.T) {
	t.Run("up_from_empty_base_zero", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 7, true)
		h.focus(t)
		h.tt.Key(0, ui.KeyUp)
		h.tt.Frame()
		if !stepperNear(h.value.Peek(), 1) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "1" {
			t.Fatalf("空态 Up 应按 0+1=1（不是旧值 7+1）: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("down_from_empty_clamps_to_min", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 7, true)
		h.focus(t)
		h.tt.Key(0, ui.KeyDown)
		h.tt.Frame()
		if !stepperNear(h.value.Peek(), 0) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "0" {
			t.Fatalf("空态 Down 应按 0-1 钳制到 0（不是旧值 7-1）: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("home_goes_min_and_equal_retained_still_changes", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2, true, StepperRange(2, 10))
		h.focus(t)
		h.tt.Key(0, ui.KeyHome)
		h.tt.Frame()
		if !stepperNear(h.value.Peek(), 2) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "2" {
			t.Fatalf("空态 Home 应到 min=2；等于保留值 2 也应清空并 OnChange 一次: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("end_goes_max", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 7, true, StepperRange(2, 10))
		h.focus(t)
		h.tt.Key(0, ui.KeyEnd)
		h.tt.Frame()
		if !stepperNear(h.value.Peek(), 10) || h.empty.Peek() || *h.changes != 1 || h.text(t) != "10" {
			t.Fatalf("空态 End 应到 max=10: v=%v empty=%v changes=%d text=%q",
				h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("end_without_max_noop", func(t *testing.T) {
		v := ui.NewSignal(7.0)
		e := ui.NewSignal(true)
		ch := new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			Stepper(v, StepperAriaLabel("数量"), StepperAllowEmpty(e),
				StepperOnChange(func() { (*ch)++ }))
		}, 320, 120)
		t.Cleanup(tt.Close)
		tt.Frame()
		tt.Frame()
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("聚焦失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if !e.Peek() || v.Get() != 7 || *ch != 0 || stepperFieldValue(t, tt, "数量") != "" {
			t.Fatalf("无 max 时空态 End 应无动作（旧行为）: v=%v empty=%v changes=%d text=%q",
				v.Get(), e.Peek(), *ch, stepperFieldValue(t, tt, "数量"))
		}
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if e.Peek() || v.Get() != 1 || *ch != 1 || stepperFieldValue(t, tt, "数量") != "1" {
			t.Fatalf("无 max 时空态 Up 仍应按 0+1=1: v=%v empty=%v changes=%d text=%q",
				v.Get(), e.Peek(), *ch, stepperFieldValue(t, tt, "数量"))
		}
	})

	t.Run("modifiers_blocked_in_empty", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 7, true)
		h.focus(t)
		for _, tc := range []struct {
			mods ui.Modifiers
			key  ui.Key
		}{
			{ui.Shift, ui.KeyUp},
			{ui.Ctrl, ui.KeyDown},
			{ui.Alt, ui.KeyHome},
			{ui.Shift, ui.KeyEnd},
		} {
			h.tt.Key(tc.mods, tc.key)
			h.tt.Frame()
			if !h.empty.Peek() || h.value.Peek() != 7 || *h.changes != 0 || h.text(t) != "" {
				t.Fatalf("空态修饰键 %v+%v 不应步进/清空: v=%v empty=%v changes=%d text=%q",
					tc.mods, tc.key, h.value.Peek(), h.empty.Peek(), *h.changes, h.text(t))
			}
		}
	})
}

// TestUIUXMobileStepperAllowEmptyExternalEmpty 覆盖程序/外部 empty.Set：true 显示
// 空串、false 显示当前 value 的格式化文本，均不触发 OnChange；聚焦/失焦与重入。
func TestUIUXMobileStepperAllowEmptyExternalEmpty(t *testing.T) {
	t.Run("digits", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 1.2, false, StepperDigits(2))
		h.empty.Set(true)
		h.tt.Frame()
		if !h.empty.Peek() || h.value.Peek() != 1.2 || *h.changes != 0 || h.text(t) != "" || h.field(t).Value != "" {
			t.Fatalf("程序 empty.Set(true) 应显示空串/保留 value/不回调: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.empty.Set(true)
		h.tt.Frame()
		if *h.changes != 0 || h.text(t) != "" {
			t.Fatalf("重复 empty.Set(true) 不应产生回调/显示变化: changes=%d text=%q", *h.changes, h.text(t))
		}
		h.empty.Set(false)
		h.tt.Frame()
		if h.empty.Peek() || h.value.Peek() != 1.2 || *h.changes != 0 || h.text(t) != "1.20" {
			t.Fatalf("程序 empty.Set(false) 应显示当前 value 的格式化文本 1.20/不回调: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		// 聚焦时程序 Set(true) 仍显示空串（空优先），Set(false) 显示格式化文本。
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("非空聚焦应显示原始值 1.2, got %q", h.text(t))
		}
		h.empty.Set(true)
		h.tt.Frame()
		if h.text(t) != "" || !h.field(t).Focused {
			t.Fatalf("聚焦时 empty.Set(true) 也应显示空串: text=%q focused=%v", h.text(t), h.field(t).Focused)
		}
		h.empty.Set(false)
		h.tt.Frame()
		if h.text(t) != "1.20" {
			t.Fatalf("聚焦时 empty.Set(false) 应显示 value 的格式化文本 1.20, got %q", h.text(t))
		}
		if *h.changes != 0 {
			t.Fatalf("程序 empty 写入全程不应触发 OnChange: changes=%d", *h.changes)
		}
	})

	t.Run("formatter", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2.5, false, StepperFormatter(func(v float64) string {
			return fmt.Sprintf("￥%.2f", v)
		}))
		h.empty.Set(true)
		h.tt.Frame()
		if h.text(t) != "" || *h.changes != 0 {
			t.Fatalf("formatter 下程序置空应显示空串/不回调: text=%q changes=%d", h.text(t), *h.changes)
		}
		h.empty.Set(false)
		h.tt.Frame()
		if h.text(t) != "￥2.50" || *h.changes != 0 {
			t.Fatalf("formatter 下程序设非空应显示 ￥2.50/不回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyExternalValue 覆盖外部 value.Set(v)：不同值自动
// 清 empty=false（不回调、显示格式化）；Set 回与保留值相同的数因 Signal 等值不
// 唤醒而无法清空，需显式 empty.Set(false)。
func TestUIUXMobileStepperAllowEmptyExternalValue(t *testing.T) {
	h := newStepperEmptyEnv(t, 5, false, StepperDigits(2))

	h.value.Set(6.5)
	h.tt.Frame()
	if h.empty.Peek() || h.value.Peek() != 6.5 || *h.changes != 0 || h.text(t) != "6.50" {
		t.Fatalf("非空时外部 value.Set(6.5) 应更新显示且不回调: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}

	h.empty.Set(true)
	h.tt.Frame()
	if h.text(t) != "" {
		t.Fatalf("置空后应显示空串, got %q", h.text(t))
	}
	h.value.Set(7.3)
	h.tt.Frame()
	if h.empty.Peek() || h.value.Peek() != 7.3 || *h.changes != 0 || h.text(t) != "7.30" {
		t.Fatalf("空态外部 value.Set(7.3) 到不同值应自动清 empty=false/显示 7.30/不回调: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}

	// 外部把 value 设回与保留值相同的数：Signal 等值不唤醒 → empty 仍为 true。
	h.empty.Set(true)
	h.tt.Frame()
	if h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("准备同值边界时置空失败: empty=%v text=%q", h.empty.Peek(), h.text(t))
	}
	h.value.Set(7.3)
	h.tt.Frame()
	if !h.empty.Peek() || h.value.Peek() != 7.3 || *h.changes != 0 || h.text(t) != "" {
		t.Fatalf("外部 value.Set 与保留值相同不应唤醒/清空: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.empty.Set(false)
	h.tt.Frame()
	if h.empty.Peek() || *h.changes != 0 || h.text(t) != "7.30" {
		t.Fatalf("显式 empty.Set(false) 应恢复显示 7.30 且不回调: empty=%v changes=%d text=%q",
			h.empty.Peek(), *h.changes, h.text(t))
	}
}

// TestUIUXMobileStepperAllowEmptyDisabled 覆盖 disabled 全禁：空态也不可点按钮/
// 不可聚焦/键盘不进，value/empty/OnChange 不变。
func TestUIUXMobileStepperAllowEmptyDisabled(t *testing.T) {
	h := newStepperEmptyEnv(t, 5, true, StepperDisabled(true))
	info := h.field(t)
	if !info.Disabled || info.Focusable || info.Value != "" || info.Role != ui.RoleTextField {
		t.Fatalf("空态+disabled 读屏应 Disabled/不可聚焦/空值: %+v", info)
	}
	for _, name := range []string{"增加", "减少"} {
		if b := h.button(t, name); !b.Disabled {
			t.Fatalf("disabled 时空态按钮 %q 应 disabled: %+v", name, b)
		}
	}
	_ = h.tt.Click("增加")
	_ = h.tt.Click("减少")
	h.tt.Frame()
	_ = h.tt.Focus("数量")
	h.tt.Frame()
	h.tt.Key(0, ui.KeyUp)
	h.tt.Frame()
	if !h.empty.Peek() || h.value.Peek() != 5 || *h.changes != 0 || h.text(t) != "" || h.field(t).Focused {
		t.Fatalf("disabled 空态点击/键盘/聚焦均不应改值或回调: empty=%v v=%v changes=%d text=%q focused=%v",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t), h.field(t).Focused)
	}
}

// TestUIUXMobileStepperAllowEmptyInputReadOnly 覆盖 inputReadOnly 只锁输入文本并
// 沿用键盘拦截，但不阻止 +/- 从空态起步；只读语义保持。
func TestUIUXMobileStepperAllowEmptyInputReadOnly(t *testing.T) {
	h := newStepperEmptyEnv(t, 5, true, StepperInputReadOnly(true))
	info := h.field(t)
	if !info.ReadOnly || !info.Focusable || info.Disabled || info.Value != "" {
		t.Fatalf("空态+只读应 ReadOnly/可聚焦/非禁用/空值: %+v", info)
	}
	for _, name := range []string{"增加", "减少"} {
		if b := h.button(t, name); b.Disabled {
			t.Fatalf("只读时空态按钮 %q 仍应可点: %+v", name, b)
		}
	}
	h.focus(t)
	h.typeText(t, "9")
	if h.text(t) != "" || !h.empty.Peek() || h.value.Peek() != 5 || *h.changes != 0 {
		t.Fatalf("只读时键入不应改文本/值/空态/回调: text=%q empty=%v v=%v changes=%d",
			h.text(t), h.empty.Peek(), h.value.Peek(), *h.changes)
	}
	for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
		h.tt.Key(0, key)
		h.tt.Frame()
		if h.text(t) != "" || !h.empty.Peek() || h.value.Peek() != 5 || *h.changes != 0 {
			t.Fatalf("只读时按键 %v 不应步进/清空: text=%q empty=%v v=%v changes=%d",
				key, h.text(t), h.empty.Peek(), h.value.Peek(), *h.changes)
		}
	}
	h.click(t, "增加")
	if h.empty.Peek() || !stepperNear(h.value.Peek(), 1) || *h.changes != 1 || h.text(t) != "1" || !h.field(t).ReadOnly {
		t.Fatalf("只读空态点增加应从 0+1=1 并清空/OnChange=1: empty=%v v=%v changes=%d text=%q readOnly=%v",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t), h.field(t).ReadOnly)
	}
	h.click(t, "减少")
	if h.empty.Peek() || !stepperNear(h.value.Peek(), 0) || *h.changes != 2 || h.text(t) != "0" {
		t.Fatalf("只读下减少 1→0 仍应可用并再回调: empty=%v v=%v changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	if b := h.button(t, "减少"); !b.Disabled {
		t.Fatalf("转到非空并到 min=0 后减少按钮应恢复边界 disabled: %+v", b)
	}
}

// TestUIUXMobileStepperAllowEmptyFocusBlurCallbacks 覆盖旧 OnFocus/OnBlur 回调照旧；
// 空态聚焦/失焦仍空；程序写入不触发焦点回调或 OnChange。
func TestUIUXMobileStepperAllowEmptyFocusBlurCallbacks(t *testing.T) {
	h := newStepperEmptyEnv(t, 2, false)
	if *h.focuses != 0 || *h.blurs != 0 || *h.changes != 0 {
		t.Fatalf("初建不应触发任何回调: foci=%d blurs=%d changes=%d", *h.focuses, *h.blurs, *h.changes)
	}
	h.focus(t)
	if *h.focuses != 1 || *h.blurs != 0 || *h.changes != 0 || h.text(t) != "2" {
		t.Fatalf("首次聚焦应 OnFocus=1/无其余回调/文本 2: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
	h.clearText(t)
	if *h.focuses != 1 || *h.blurs != 0 || *h.changes != 1 || h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("聚焦清空应仅 OnChange=1、文本空、empty: foci=%d blurs=%d changes=%d text=%q empty=%v",
			*h.focuses, *h.blurs, *h.changes, h.text(t), h.empty.Peek())
	}
	h.blur(t)
	if *h.blurs != 1 || *h.focuses != 1 || *h.changes != 1 || h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("空态失焦应 OnBlur=1/无新 OnChange/文本空: foci=%d blurs=%d changes=%d text=%q empty=%v",
			*h.focuses, *h.blurs, *h.changes, h.text(t), h.empty.Peek())
	}
	h.focus(t)
	if *h.focuses != 2 || *h.blurs != 1 || *h.changes != 1 || h.text(t) != "" {
		t.Fatalf("空态重聚焦应 OnFocus=2/无新 OnChange/文本空: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
	h.blur(t)
	if *h.blurs != 2 || *h.focuses != 2 || *h.changes != 1 {
		t.Fatalf("再次失焦应 OnBlur=2/无新回调: foci=%d blurs=%d changes=%d", *h.focuses, *h.blurs, *h.changes)
	}
	h.empty.Set(false)
	h.tt.Frame()
	h.value.Set(4)
	h.tt.Frame()
	if *h.focuses != 2 || *h.blurs != 2 || *h.changes != 1 || h.text(t) != "4" {
		t.Fatalf("程序 empty/value 写入不应触发焦点回调或 OnChange: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
}

// TestUIUXMobileStepperAllowEmptyOnChangePrecise 精确计数：清空/无效/重复空态不
// 重复；空→数值（含结果等于保留值）恰一次；非空同归一值不回调；非空数值变化一次。
func TestUIUXMobileStepperAllowEmptyOnChangePrecise(t *testing.T) {
	h := newStepperEmptyEnv(t, 2, false)
	h.focus(t)

	h.clearText(t) // 非空→空：1
	h.clearText(t) // 已空：仍 1
	if *h.changes != 1 || !h.empty.Peek() {
		t.Fatalf("首次清空应 OnChange=1，再次清空不重复: changes=%d empty=%v", *h.changes, h.empty.Peek())
	}
	h.typeText(t, "bad") // 已空时非法文本：不重复
	if *h.changes != 1 || !h.empty.Peek() || h.text(t) != "bad" {
		t.Fatalf("已空时非法文本不应重复回调且保留原文: changes=%d empty=%v text=%q", *h.changes, h.empty.Peek(), h.text(t))
	}
	h.clearText(t) // 仍空：不重复
	if *h.changes != 1 || !h.empty.Peek() {
		t.Fatalf("仍空时再清空不应重复回调: changes=%d empty=%v", *h.changes, h.empty.Peek())
	}

	h.typeText(t, "4") // 空→4：2
	if *h.changes != 2 || h.empty.Peek() || h.value.Peek() != 4 || h.text(t) != "4" {
		t.Fatalf("空→4 应 OnChange=2/非空/值 4: changes=%d empty=%v v=%v text=%q",
			*h.changes, h.empty.Peek(), h.value.Peek(), h.text(t))
	}
	h.replaceText(t, "4.0") // 非空归一后仍 4：不回调
	if *h.changes != 2 || h.value.Peek() != 4 || h.empty.Peek() || h.text(t) != "4.0" {
		t.Fatalf("非空同归一值 4 不应回调: changes=%d empty=%v v=%v text=%q",
			*h.changes, h.empty.Peek(), h.value.Peek(), h.text(t))
	}
	h.replaceText(t, "5") // 非空 4→5：3
	if *h.changes != 3 || h.value.Peek() != 5 || h.text(t) != "5" {
		t.Fatalf("非空 4→5 应 OnChange=3: changes=%d v=%v text=%q", *h.changes, h.value.Peek(), h.text(t))
	}
	h.replaceText(t, "5.0") // 非空同归一值 5：不回调
	if *h.changes != 3 || h.value.Peek() != 5 {
		t.Fatalf("非空同归一值 5 不应回调: changes=%d v=%v", *h.changes, h.value.Peek())
	}
	h.clearText(t) // 非空→空：4
	if *h.changes != 4 || !h.empty.Peek() || h.value.Peek() != 5 || h.text(t) != "" {
		t.Fatalf("清空 5 应 OnChange=4/保留 5/空串: changes=%d empty=%v v=%v text=%q",
			*h.changes, h.empty.Peek(), h.value.Peek(), h.text(t))
	}
	h.typeText(t, "5") // 空→5，结果等于保留值：5
	if *h.changes != 5 || h.empty.Peek() || h.value.Peek() != 5 || h.text(t) != "5" {
		t.Fatalf("空→5（等于保留值 5）仍应 OnChange=5 并清空: changes=%d empty=%v v=%v text=%q",
			*h.changes, h.empty.Peek(), h.value.Peek(), h.text(t))
	}
}

// TestUIUXMobileStepperAllowEmptyDisplayPriority 覆盖空态优先于 digits/formatter
// 的显示；外部 empty.Set(false) 恢复格式化显示；空态聚焦不调用 formatter。
func TestUIUXMobileStepperAllowEmptyDisplayPriority(t *testing.T) {
	t.Run("digits", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 2.34, false, StepperStep(0.01), StepperDigits(2))
		if h.text(t) != "2.34" {
			t.Fatalf("digits 初值应显示 2.34, got %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "2.34" {
			t.Fatalf("digits 聚焦应显示原始值 2.34, got %q", h.text(t))
		}
		h.clearText(t)
		if h.text(t) != "" || !h.empty.Peek() {
			t.Fatalf("清空后 digits 也应显示空串: text=%q empty=%v", h.text(t), h.empty.Peek())
		}
		h.blur(t)
		if h.text(t) != "" {
			t.Fatalf("失焦空态应显示空串而非 2.34, got %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "" {
			t.Fatalf("重聚焦空态应显示空串而非 2.34, got %q", h.text(t))
		}
		h.typeText(t, "3.456")
		if h.text(t) != "3.456" || !stepperNear(h.value.Peek(), 3.46) || h.empty.Peek() {
			t.Fatalf("空态键入 3.456 应保留原文/归一 3.46/非空: text=%q v=%v empty=%v",
				h.text(t), h.value.Peek(), h.empty.Peek())
		}
		h.blur(t)
		if h.text(t) != "3.46" {
			t.Fatalf("失焦应显示 digits 3.46, got %q", h.text(t))
		}
		h.empty.Set(true)
		h.tt.Frame()
		if h.text(t) != "" {
			t.Fatalf("非聚焦程序置空应显示空串优先于 digits, got %q", h.text(t))
		}
		h.empty.Set(false)
		h.tt.Frame()
		if h.text(t) != "3.46" {
			t.Fatalf("程序设非空应恢复 digits 显示 3.46, got %q", h.text(t))
		}
	})

	t.Run("formatter", func(t *testing.T) {
		formats := 0
		h := newStepperEmptyEnv(t, 2.34, false, StepperDigits(2), StepperFormatter(func(v float64) string {
			formats++
			return fmt.Sprintf("￥%.2f", v)
		}))
		if h.text(t) != "￥2.34" || formats == 0 {
			t.Fatalf("formatter 初值应显示 ￥2.34 且被调用: text=%q formats=%d", h.text(t), formats)
		}
		h.focus(t)
		if h.text(t) != "2.34" {
			t.Fatalf("formatter 聚焦应显示原始值 2.34, got %q", h.text(t))
		}
		h.blur(t)
		if h.text(t) != "￥2.34" {
			t.Fatalf("formatter 失焦应显示 ￥2.34, got %q", h.text(t))
		}
		before := formats
		h.empty.Set(true)
		h.tt.Frame()
		if h.text(t) != "" || formats != before {
			t.Fatalf("空态程序置空应显示空串且不调用 formatter: text=%q formats=%d before=%d", h.text(t), formats, before)
		}
		h.focus(t)
		if h.text(t) != "" || formats != before {
			t.Fatalf("空态聚焦应显示空串且不调用 formatter: text=%q formats=%d before=%d", h.text(t), formats, before)
		}
		h.blur(t)
		if h.text(t) != "" || formats != before {
			t.Fatalf("空态失焦应显示空串且不调用 formatter: text=%q formats=%d before=%d", h.text(t), formats, before)
		}
		h.empty.Set(false)
		h.tt.Frame()
		if formats <= before || h.text(t) != "￥2.34" || *h.changes != 0 {
			t.Fatalf("程序设非空应重新调用 formatter 显示 ￥2.34 且不回调: text=%q formats=%d before=%d changes=%d",
				h.text(t), formats, before, *h.changes)
		}
	})
}

// TestUIUXMobileStepperAllowEmptyParserFromEmpty 覆盖从空态用 parser 解析：有效
// 文本提交并清 empty、原文保留；非法文本置空并回调一次、失焦显示空。
func TestUIUXMobileStepperAllowEmptyParserFromEmpty(t *testing.T) {
	calls := 0
	h := newStepperEmptyEnv(t, 1.2, true, StepperStep(0.01), StepperDigits(2),
		StepperParser(func(text string) float64 {
			calls++
			f, err := strconv.ParseFloat(strings.TrimPrefix(text, "v="), 64)
			if err != nil {
				return math.NaN()
			}
			return f
		}))
	if h.text(t) != "" || calls != 0 || h.value.Peek() != 1.2 || *h.changes != 0 {
		t.Fatalf("初始空态不应显示旧值/调用 parser/回调: text=%q calls=%d v=%v changes=%d",
			h.text(t), calls, h.value.Peek(), *h.changes)
	}
	h.focus(t)
	if h.text(t) != "" || calls != 0 {
		t.Fatalf("聚焦空态应显示空串且不调用 parser: text=%q calls=%d", h.text(t), calls)
	}
	h.typeText(t, "v=7.346")
	if calls != 1 || h.text(t) != "v=7.346" || !stepperNear(h.value.Peek(), 7.35) || h.empty.Peek() || *h.changes != 1 {
		t.Fatalf("空态键入 v=7.346 应经 parser 归一为 7.35/清空/OnChange=1/保留原文: calls=%d text=%q v=%v empty=%v changes=%d",
			calls, h.text(t), h.value.Peek(), h.empty.Peek(), *h.changes)
	}
	h.blur(t)
	if h.text(t) != "7.35" || *h.changes != 1 {
		t.Fatalf("失焦应显示 digits 7.35 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
	}
	h.focus(t)
	h.replaceText(t, "v=bad")
	if calls != 2 || !h.empty.Peek() || h.value.Peek() != 7.35 || *h.changes != 2 || h.text(t) != "v=bad" {
		t.Fatalf("parser 非法文本应置空/保留 7.35/OnChange=2/保留原文: calls=%d empty=%v v=%v changes=%d text=%q",
			calls, h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.blur(t)
	if h.text(t) != "" || *h.changes != 2 {
		t.Fatalf("非法 parser 失焦应显示空串且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
	}
	h.focus(t)
	h.typeText(t, "v=3.2")
	if calls != 3 || h.empty.Peek() || !stepperNear(h.value.Peek(), 3.2) || *h.changes != 3 || h.text(t) != "v=3.2" {
		t.Fatalf("重新键入 v=3.2 应提交 3.2/清空/OnChange=3/保留原文: calls=%d empty=%v v=%v changes=%d text=%q",
			calls, h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.blur(t)
	if h.text(t) != "3.20" {
		t.Fatalf("失焦应显示 3.20, got %q", h.text(t))
	}
}

// TestUIUXMobileStepperAllowEmptyA11y 覆盖无障碍结构：保留 RoleTextField + Label，
// 空态读屏 Value 为空、不泄旧值；按钮为可读名的 RoleButton 且空态不报 disabled。
func TestUIUXMobileStepperAllowEmptyA11y(t *testing.T) {
	h := newStepperEmptyEnv(t, 5, true)
	all := h.tt.AccessAll()
	textFields, plus, minus := 0, 0, 0
	for _, a := range all {
		if a.Name == "数量" && a.Role != ui.RoleTextField {
			t.Fatalf("名称 数量 不应挂到其它角色: %+v", a)
		}
		switch a.Role {
		case ui.RoleTextField:
			if a.Name == "数量" {
				textFields++
				if a.Value != "" {
					t.Fatalf("空态读屏 Value 应为空串: %+v", a)
				}
			}
		case ui.RoleButton:
			switch a.Name {
			case "增加":
				plus++
				if a.Disabled {
					t.Fatalf("空态增加按钮不应报 disabled: %+v", a)
				}
			case "减少":
				minus++
				if a.Disabled {
					t.Fatalf("空态减少按钮不应报 disabled: %+v", a)
				}
			}
		}
	}
	if textFields != 1 || plus != 1 || minus != 1 {
		t.Fatalf("应恰有一个 RoleTextField/数量 与两个按钮 增加/减少: textFields=%d plus=%d minus=%d", textFields, plus, minus)
	}
	h.focus(t)
	h.typeText(t, "6")
	if info := h.field(t); info.Value != "6" || info.Name != "数量" || info.Role != ui.RoleTextField {
		t.Fatalf("空态键入 6 后读屏应读到新值 6 且保留角色/名称: %+v", info)
	}
	h.blur(t)
	if info := h.field(t); info.Value != "6" || info.Name != "数量" {
		t.Fatalf("失焦后读屏应仍可读 6 与名称: %+v", info)
	}
}

// TestUIUXMobileStepperAllowEmptyZeroIsNotEmpty 覆盖 0 是有效数值：非空 value=0
// 显示 "0"；空态键入 "0" 即使等于保留值也应清空并 OnChange 一次。
func TestUIUXMobileStepperAllowEmptyZeroIsNotEmpty(t *testing.T) {
	t.Run("empty_false_zero_displays_zero", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 0, false)
		if h.empty.Peek() || h.text(t) != "0" || h.value.Peek() != 0 || *h.changes != 0 {
			t.Fatalf("empty=false/value=0 应为非空显示 0: empty=%v text=%q v=%v changes=%d",
				h.empty.Peek(), h.text(t), h.value.Peek(), *h.changes)
		}
	})
	t.Run("typing_zero_from_empty_changes_once", func(t *testing.T) {
		h := newStepperEmptyEnv(t, 0, true)
		if h.text(t) != "" || !h.empty.Peek() {
			t.Fatalf("空态保留 0 应显示空串: empty=%v text=%q", h.empty.Peek(), h.text(t))
		}
		h.focus(t)
		h.typeText(t, "0")
		if h.empty.Peek() || h.value.Peek() != 0 || *h.changes != 1 || h.text(t) != "0" {
			t.Fatalf("空态键入 0（等于保留值）应清空/OnChange=1/显示 0: empty=%v v=%v changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "0" || *h.changes != 1 {
			t.Fatalf("失焦应显示 0 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
	})
}

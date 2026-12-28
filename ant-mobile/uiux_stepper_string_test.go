package antmobile

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// ---------- StepperString 测试夹具 ----------

type stepperStrEnv struct {
	tt      *ui.Tester
	value   *ui.Signal[string]
	empty   *ui.Signal[bool]
	changes *int
	focuses *int
	blurs   *int
	label   string
}

func newStepperStrEnv(t *testing.T, initial string, initialEmpty bool, opts ...StepperStringOption) *stepperStrEnv {
	t.Helper()
	v := ui.NewSignal(initial)
	e := ui.NewSignal(initialEmpty)
	changes, focuses, blurs := new(int), new(int), new(int)
	all := []StepperStringOption{
		StepperStringAriaLabel("数量"),
		StepperStringAllowEmpty(e),
		StepperStringOnChange(func() { (*changes)++ }),
		StepperStringOnFocus(func() { (*focuses)++ }),
		StepperStringOnBlur(func() { (*blurs)++ }),
	}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		StepperString(v, all...)
	}, 320, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return &stepperStrEnv{tt: tt, value: v, empty: e, changes: changes, focuses: focuses, blurs: blurs, label: "数量"}
}

func newStepperStrPlain(t *testing.T, initial string, opts ...StepperStringOption) (*ui.Tester, *ui.Signal[string], *int) {
	t.Helper()
	v := ui.NewSignal(initial)
	changes := new(int)
	all := []StepperStringOption{
		StepperStringAriaLabel("数量"),
		StepperStringOnChange(func() { (*changes)++ }),
	}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		StepperString(v, all...)
	}, 320, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt, v, changes
}

// newStepperStrNoEmptyEnv 是不启用 AllowEmpty 的带焦点回调计数夹具（用于验证
// 未启用空态时非法输入不置空、失焦恢复旧显示的旧行为）。
func newStepperStrNoEmptyEnv(t *testing.T, initial string, opts ...StepperStringOption) *stepperStrEnv {
	t.Helper()
	v := ui.NewSignal(initial)
	changes, focuses, blurs := new(int), new(int), new(int)
	all := []StepperStringOption{
		StepperStringAriaLabel("数量"),
		StepperStringOnChange(func() { (*changes)++ }),
		StepperStringOnFocus(func() { (*focuses)++ }),
		StepperStringOnBlur(func() { (*blurs)++ }),
	}
	all = append(all, opts...)
	tt := ui.NewTester(func() {
		Apply(Light())
		StepperString(v, all...)
	}, 320, 120)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return &stepperStrEnv{tt: tt, value: v, changes: changes, focuses: focuses, blurs: blurs, label: "数量"}
}

func stepperStrField(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("找不到 StepperString 输入框（RoleTextField/%q）", label)
	}
	return info
}

func stepperStrFieldValue(t *testing.T, tt *ui.Tester, label string) string {
	t.Helper()
	return stepperStrField(t, tt, label).Value
}

func (h *stepperStrEnv) field(t *testing.T) ui.AccessInfo {
	t.Helper()
	return stepperStrField(t, h.tt, h.label)
}

func (h *stepperStrEnv) text(t *testing.T) string {
	t.Helper()
	return h.field(t).Value
}

func (h *stepperStrEnv) button(t *testing.T, name string) ui.AccessInfo {
	t.Helper()
	info, ok := h.tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("找不到 StepperString 按钮 %q", name)
	}
	return info
}

func (h *stepperStrEnv) focus(t *testing.T) {
	t.Helper()
	if err := h.tt.Focus(h.label); err != nil {
		t.Fatalf("聚焦 StepperString 输入框失败: %v", err)
	}
	h.tt.Frame()
}

func (h *stepperStrEnv) blur(t *testing.T) {
	t.Helper()
	h.tt.ClickAt(ui.Point{X: 300, Y: 100})
	h.tt.Frame()
}

func (h *stepperStrEnv) typeText(t *testing.T, text string) {
	t.Helper()
	h.tt.Type(text)
	h.tt.Frame()
}

func (h *stepperStrEnv) replaceText(t *testing.T, text string) {
	t.Helper()
	h.tt.Key(ui.Ctrl, ui.KeyA)
	h.tt.Type(text)
	h.tt.Frame()
}

func (h *stepperStrEnv) clearText(t *testing.T) {
	t.Helper()
	h.tt.Key(ui.Ctrl, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace)
	h.tt.Frame()
}

func (h *stepperStrEnv) click(t *testing.T, name string) {
	t.Helper()
	if err := h.tt.Click(name); err != nil {
		t.Fatalf("点击 StepperString 按钮 %q 失败: %v", name, err)
	}
	h.tt.Frame()
}

func stepperStrImageHash(tt *ui.Tester) string {
	sum := sha256.Sum256(tt.Image().Pix)
	return hex.EncodeToString(sum[:])
}

func stepperStrNear32(got, want float32) bool {
	d := got - want
	if d < 0 {
		d = -d
	}
	return d < 0.01
}

func stepperStrSameImage(t *testing.T, a, b *ui.Tester, what string) {
	t.Helper()
	ha, hb := stepperStrImageHash(a), stepperStrImageHash(b)
	if ha != hb {
		t.Fatalf("%s：整图 hash 不一致 got=%s want=%s", what, ha, hb)
	}
}

// ---------- 纯十进制 helper 单测 ----------

func TestStepperStringDecimalParseFormat(t *testing.T) {
	cases := []struct{ in, want string }{
		{"0", "0"},
		{"-0", "0"},
		{"-0.000", "0"},
		{"000", "0"},
		{"0012", "12"},
		{"0001.2500", "1.25"},
		{"12.", "12"},
		{"12.0", "12"},
		{".5", "0.5"},
		{"-.5", "-0.5"},
		{"-12.", "-12"},
		{" 1.20 ", "1.2"},
		{"-000.500", "-0.5"},
		{"99999999999999999999", "99999999999999999999"},
		{"0.0000000000000000000100", "0.00000000000000000001"},
	}
	for _, tc := range cases {
		d, ok := parseStepperDec(tc.in)
		if !ok {
			t.Errorf("parseStepperDec(%q) 应合法", tc.in)
			continue
		}
		if got := d.String(); got != tc.want {
			t.Errorf("parseStepperDec(%q).String()=%q want %q", tc.in, got, tc.want)
		}
	}
	invalid := []string{
		"", " ", "-", "+", "+1", ".", "-.", "1..2", "1.2.3",
		"1e3", "1E3", "1e-3", "1,000", "1_000", "1 2", "12a", "a12",
		"１２", "NaN", "Inf", "Infinity", "-Infinity", "0x10",
	}
	for _, in := range invalid {
		if d, ok := parseStepperDec(in); ok {
			t.Errorf("parseStepperDec(%q) 应非法，却得到 %q", in, d.String())
		}
	}
}

func TestStepperStringDecimalArithmetic(t *testing.T) {
	dec := func(text string) stepperDec {
		t.Helper()
		d, ok := parseStepperDec(text)
		if !ok {
			t.Fatalf("测试夹具十进制非法: %q", text)
		}
		return d
	}
	add := []struct{ a, b, want string }{
		{"0.1", "0.2", "0.3"},
		{"0.3", "-0.1", "0.2"},
		{"99999999999999999999", "1", "100000000000000000000"},
		{"100000000000000000000", "-1", "99999999999999999999"},
		{"0.00000000000000000001", "0.00000000000000000002", "0.00000000000000000003"},
		{"1.234567890123456789012345678901", "0.000000000000000000000000000009", "1.23456789012345678901234567891"},
		{"-1.25", "0.25", "-1"},
		{"-0.3", "-0.7", "-1"},
		{"0", "-0.000001", "-0.000001"},
	}
	for _, tc := range add {
		if got := stepperDecAdd(dec(tc.a), dec(tc.b)).String(); got != tc.want {
			t.Errorf("%s + %s = %q want %q", tc.a, tc.b, got, tc.want)
		}
		if got := stepperDecSub(dec(tc.want), dec(tc.b)).String(); got != tc.a {
			t.Errorf("%s - %s 往返应得 %s, got %q", tc.want, tc.b, tc.a, got)
		}
	}
	if got := stepperDecCmp(dec("1.20"), dec("1.2")); got != 0 {
		t.Errorf("1.20 与 1.2 应比较相等, got %d", got)
	}
	if got := stepperDecCmp(dec("-1"), dec("0.5")); got >= 0 {
		t.Errorf("-1 应小于 0.5, got %d", got)
	}
	if got := stepperDecCmp(dec("99999999999999999999"), dec("99999999999999999998")); got <= 0 {
		t.Errorf("大整数比较错误: %d", got)
	}
}

func TestStepperStringDecimalRoundFixed(t *testing.T) {
	dec := func(text string) stepperDec {
		t.Helper()
		d, ok := parseStepperDec(text)
		if !ok {
			t.Fatalf("测试夹具十进制非法: %q", text)
		}
		return d
	}
	cases := []struct {
		in     string
		digits int
		want   string // fixed 显示
		stored string // round 后的规范值
	}{
		{"1.2", 2, "1.20", "1.2"},
		{"1", 2, "1.00", "1"},
		{"1.005", 2, "1.01", "1.01"},
		{"1.0049", 2, "1.00", "1"},
		{"-1.005", 2, "-1.01", "-1.01"},
		{"-0.005", 2, "-0.01", "-0.01"},
		{"-0.004", 2, "0.00", "0"},
		{"2.5", 0, "3", "3"},
		{"-2.5", 0, "-3", "-3"},
		{"2.4", 0, "2", "2"},
		{"9.99", 1, "10.0", "10"},
		{"0.999", 2, "1.00", "1"},
		{"12345678901234567890.555", 2, "12345678901234567890.56", "12345678901234567890.56"},
		{"1.2", -1, "1.2", "1.2"},
	}
	for _, tc := range cases {
		d := dec(tc.in)
		if got := stepperDecRound(d, tc.digits).String(); got != tc.stored {
			t.Errorf("round(%s,%d) stored=%q want %q", tc.in, tc.digits, got, tc.stored)
		}
		if got := stepperDecFixed(d, tc.digits); got != tc.want {
			t.Errorf("fixed(%s,%d)=%q want %q", tc.in, tc.digits, got, tc.want)
		}
	}
}

func TestStepperStringOptionsDefaultsAndFallbacks(t *testing.T) {
	defaultCfg := func() stepperStringConfig {
		return stepperStringConfig{step: stepperDecFromInt64(1), digits: -1}
	}
	c := defaultCfg()
	if c.step.String() != "1" || c.digits != -1 || c.hasMin || c.hasMax ||
		c.formatter != nil || c.parser != nil || c.empty != nil || c.disabled || c.inputReadOnly {
		t.Fatalf("默认配置不符: %+v", c)
	}
	// Step：小数/前导零可用；空、0、负数、非法回退默认 1。
	for _, tc := range []struct{ in, want string }{
		{"0.1", "0.1"}, {"2.50", "2.5"}, {"0002", "2"}, {".5", "0.5"},
		{"", "1"}, {"0", "1"}, {"-1", "1"}, {"-0.5", "1"}, {"abc", "1"}, {"1e3", "1"}, {"+1", "1"},
	} {
		cfg := defaultCfg()
		StepperStringStep(tc.in)(&cfg)
		if got := cfg.step.String(); got != tc.want {
			t.Errorf("StepperStringStep(%q) step=%q want %q", tc.in, got, tc.want)
		}
	}
	// Digits：n<0 归一为 -1；>=0 原样。
	for _, tc := range []struct{ in, want int }{{-5, -1}, {-1, -1}, {0, 0}, {2, 2}} {
		cfg := defaultCfg()
		StepperStringDigits(tc.in)(&cfg)
		if cfg.digits != tc.want {
			t.Errorf("StepperStringDigits(%d)=%d want %d", tc.in, cfg.digits, tc.want)
		}
	}
	// Range：空串/非法端忽略；min>max 两端都忽略；枚举组合。
	rangeCases := []struct {
		lo, hi         string
		hasMin, hasMax bool
		min, max       string
	}{
		{"", "", false, false, "", ""},
		{"1", "", true, false, "1", ""},
		{"", "10", false, true, "", "10"},
		{"5", "10", true, true, "5", "10"},
		{"5.0", "5", true, true, "5", "5"},
		{"10", "0", false, false, "", ""},
		{"abc", "10", false, true, "", "10"},
		{"1", "xyz", true, false, "1", ""},
		{"abc", "xyz", false, false, "", ""},
		{"-2.5", "3.5", true, true, "-2.5", "3.5"},
		{"  .5 ", " 2.50 ", true, true, "0.5", "2.5"},
	}
	for _, tc := range rangeCases {
		cfg := defaultCfg()
		StepperStringRange(tc.lo, tc.hi)(&cfg)
		if cfg.hasMin != tc.hasMin || cfg.hasMax != tc.hasMax {
			t.Errorf("Range(%q,%q) flags=%v/%v want %v/%v", tc.lo, tc.hi, cfg.hasMin, cfg.hasMax, tc.hasMin, tc.hasMax)
			continue
		}
		if tc.hasMin && cfg.min.String() != tc.min {
			t.Errorf("Range(%q,%q) min=%q want %q", tc.lo, tc.hi, cfg.min.String(), tc.min)
		}
		if tc.hasMax && cfg.max.String() != tc.max {
			t.Errorf("Range(%q,%q) max=%q want %q", tc.lo, tc.hi, cfg.max.String(), tc.max)
		}
	}
	cfg := defaultCfg()
	StepperStringRange("1", "5")(&cfg)
	StepperStringRange("", "")(&cfg)
	if cfg.hasMin || cfg.hasMax {
		t.Fatalf("后调 Range(\"\",\"\") 应重置为不限: %+v", cfg)
	}
}

// ---------- UI 测试 ----------

// TestUIUXMobileStepperStringDefaultRender 覆盖默认值/默认 step/不限范围、固定
// 100×28 三态布局、与数值 Stepper 等值外观逐像素一致、nil option/回调忽略与
// nil value signal panic 契约。
func TestUIUXMobileStepperStringDefaultRender(t *testing.T) {
	t.Run("defaults_layout_and_numeric_parity", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "1.25")
		if v.Get() != "1.25" || *changes != 0 {
			t.Fatalf("默认构造不应改值/回调: v=%q changes=%d", v.Get(), *changes)
		}
		info := stepperStrField(t, tt, "数量")
		if info.Role != ui.RoleTextField || info.Name != "数量" || info.Value != "1.25" ||
			!info.Focusable || info.Disabled || info.ReadOnly || info.Placeholder != "" {
			t.Fatalf("默认读屏/状态不符: %+v", info)
		}
		minus := stepperStrButton(t, tt, "减少")
		plus := stepperStrButton(t, tt, "增加")
		if minus.Disabled || plus.Disabled {
			t.Fatalf("默认两端不限时加减按钮都应可用: minus=%+v plus=%+v", minus, plus)
		}
		for _, b := range []ui.AccessInfo{minus, plus} {
			if b.Role != ui.RoleButton || !stepperStrNear32(b.Bounds.W, stepperHeight) ||
				!stepperStrNear32(b.Bounds.H, stepperHeight) {
				t.Fatalf("按钮应为 28×28 RoleButton: %+v", b)
			}
		}
		if !stepperStrNear32(info.Bounds.H, stepperHeight) {
			t.Fatalf("输入框高度应为 28: %+v", info.Bounds)
		}
		if !(minus.Bounds.X < info.Bounds.X && info.Bounds.X < plus.Bounds.X) ||
			!stepperStrNear32(plus.Bounds.X+plus.Bounds.W, 100) {
			t.Fatalf("LTR 布局应 minus/field/plus 排列且总宽 100: minus=%+v field=%+v plus=%+v",
				minus.Bounds, info.Bounds, plus.Bounds)
		}
		// 与数值 Stepper 同值默认外观逐像素一致（共享固定 UI 基准），输入框几何
		//（TextInput 自带的内边距使可见 box 略窄于 44）也应一致。
		numTT, _, _ := newOldNumericStepper(t, 1.25)
		numInfo := stepperStrField(t, numTT, "数量")
		if info.Bounds != numInfo.Bounds {
			t.Fatalf("StepperString 输入框几何 %+v 应与数值 Stepper %+v 一致", info.Bounds, numInfo.Bounds)
		}
		if got := stepperStrImageHash(tt); got != stepperStrImageHash(numTT) {
			t.Fatalf("StepperString(1.25) 默认整图 hash=%s 应与数值 Stepper hash=%s 一致",
				got, stepperStrImageHash(numTT))
		}
	})

	t.Run("nil_option_and_nil_nested_options_ignored", func(t *testing.T) {
		base, _, _ := newStepperStrPlain(t, "1.25")
		nils, _, _ := newStepperStrPlain(t, "1.25", nil,
			StepperStringFormatter(nil), nil, StepperStringParser(nil),
			StepperStringOnFocus(nil), StepperStringOnBlur(nil), StepperStringOnChange(nil),
			StepperStringDisabled(false), StepperStringInputReadOnly(false),
			StepperStringRange("", ""), StepperStringStep("1"), StepperStringDigits(-1),
			StepperStringAllowEmpty(nil))
		stepperStrSameImage(t, base, nils, "nil option/Formatter(nil)/Parser(nil)")
		if got := stepperStrFieldValue(t, nils, "数量"); got != "1.25" {
			t.Fatalf("nil option 后文本应为 1.25, got %q", got)
		}
	})

	t.Run("nil_value_signal_panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("StepperString(nil) 应 panic")
			}
		}()
		ui.NewTester(func() {
			StepperString(nil)
		}, 200, 60).Frame()
	})
}

func stepperStrButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("找不到 StepperString 按钮 %q", name)
	}
	return info
}

func newOldNumericStepper(t *testing.T, initial float64, opts ...StepperOption) (*ui.Tester, *ui.Signal[float64], *int) {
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

// TestUIUXMobileStepperStringEmptyStringInitial 覆盖空字符串初值：显示空串、不改
// 信号、聚焦/失焦仍空串、非法原文绕过 digits/formatter、键入有效值后转正常，以及
// 空串初值按底数 0 步进并钳制。
func TestUIUXMobileStepperStringEmptyStringInitial(t *testing.T) {
	t.Run("plain_empty_value_shows_empty_and_types", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "")
		if got := stepperStrFieldValue(t, tt, "数量"); got != "" {
			t.Fatalf("初始空串应显示空串, got %q", got)
		}
		if v.Get() != "" || *changes != 0 {
			t.Fatalf("初始空串不应改信号/回调: v=%q changes=%d", v.Get(), *changes)
		}
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("聚焦失败: %v", err)
		}
		tt.Frame()
		if got := stepperStrFieldValue(t, tt, "数量"); got != "" {
			t.Fatalf("初始空串聚焦应显示空串, got %q", got)
		}
		tt.ClickAt(ui.Point{X: 300, Y: 100})
		tt.Frame()
		if got := stepperStrFieldValue(t, tt, "数量"); got != "" {
			t.Fatalf("初始空串失焦应仍为空串, got %q", got)
		}
		if err := tt.Focus("数量"); err != nil {
			t.Fatalf("再次聚焦失败: %v", err)
		}
		tt.Frame()
		tt.Type("2.50")
		tt.Frame()
		if v.Get() != "2.5" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "2.50" {
			t.Fatalf("空串初值键入 2.50 应提交规范化 2.5/OnChange=1/保留原文: v=%q changes=%d text=%q",
				v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
		tt.ClickAt(ui.Point{X: 300, Y: 100})
		tt.Frame()
		if got := stepperStrFieldValue(t, tt, "数量"); got != "2.5" {
			t.Fatalf("失焦应显示规范值 2.5, got %q", got)
		}
	})

	t.Run("digits_and_formatter_bypass_for_invalid_raw", func(t *testing.T) {
		formats := 0
		tt, _, _ := newStepperStrPlain(t, "", StepperStringDigits(2), StepperStringFormatter(func(string) string {
			formats++
			return "bad-format"
		}))
		if got := stepperStrFieldValue(t, tt, "数量"); got != "" || formats != 0 {
			t.Fatalf("非法空串初值应原样显示空串且不调 formatter/digits: text=%q formats=%d", got, formats)
		}
		if err := tt.Focus("数量"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if got := stepperStrFieldValue(t, tt, "数量"); got != "" {
			t.Fatalf("空串初值聚焦应原样空串, got %q", got)
		}
		tt.Type("1.2")
		tt.Frame()
		tt.ClickAt(ui.Point{X: 300, Y: 100})
		tt.Frame()
		if got := stepperStrFieldValue(t, tt, "数量"); got != "bad-format" || formats == 0 {
			t.Fatalf("键入有效值后失焦应走 formatter: text=%q formats=%d", got, formats)
		}
	})

	t.Run("empty_initial_buttons_step_from_zero_and_clamp", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "", StepperStringRange("3", "10"), StepperStringStep("2"))
		if b := stepperStrButton(t, tt, "减少"); !b.Disabled {
			t.Fatalf("空串按底数 0 且 min=3，减少按钮应 disabled: %+v", b)
		}
		if b := stepperStrButton(t, tt, "增加"); b.Disabled {
			t.Fatalf("空串底数 0 小于 max=10，增加按钮应可用: %+v", b)
		}
		if err := tt.Click("增加"); err != nil {
			t.Fatalf("点击增加失败: %v", err)
		}
		tt.Frame()
		if v.Get() != "3" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "3" {
			t.Fatalf("空串增加 0+2 应钳制到 min=3 并 OnChange=1: v=%q changes=%d text=%q",
				v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
	})
}

// TestUIUXMobileStepperStringExactAddSub 覆盖精确加减（0.1+0.2、0.3-0.1、超大整数、
// 长小数、负数）、键入不按 step 吸附，以及 Step 选项的小数与非法/0/负回退。
func TestUIUXMobileStepperStringExactAddSub(t *testing.T) {
	clickSeq := func(t *testing.T, tt *ui.Tester, names ...string) {
		t.Helper()
		for _, name := range names {
			if err := tt.Click(name); err != nil {
				t.Fatalf("点击 %q 失败: %v", name, err)
			}
			tt.Frame()
		}
	}
	t.Run("0.1_plus_0.2", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "0.1", StepperStringStep("0.2"))
		clickSeq(t, tt, "增加")
		if v.Get() != "0.3" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "0.3" {
			t.Fatalf("0.1+0.2 应精确得 0.3/OnChange=1: v=%q changes=%d text=%q",
				v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
		clickSeq(t, tt, "减少")
		if v.Get() != "0.1" || *changes != 2 || stepperStrFieldValue(t, tt, "数量") != "0.1" {
			t.Fatalf("0.3-0.2 应精确回 0.1/OnChange=2: v=%q changes=%d text=%q",
				v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
	})

	t.Run("0.3_minus_0.1", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "0.3", StepperStringStep("0.1"))
		clickSeq(t, tt, "减少")
		if v.Get() != "0.2" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "0.2" {
			t.Fatalf("0.3-0.1 应精确得 0.2/OnChange=1: v=%q changes=%d text=%q",
				v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
	})

	t.Run("large_integers", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "99999999999999999999", StepperStringStep("1"))
		clickSeq(t, tt, "增加")
		if v.Get() != "100000000000000000000" || *changes != 1 ||
			stepperStrFieldValue(t, tt, "数量") != "100000000000000000000" {
			t.Fatalf("超大整数 +1 应精确: v=%q changes=%d text=%q", v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
		clickSeq(t, tt, "减少")
		if v.Get() != "99999999999999999999" || *changes != 2 {
			t.Fatalf("超大整数 -1 应精确回原值: v=%q changes=%d", v.Get(), *changes)
		}
	})

	t.Run("long_fractions_and_negative", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "0.00000000000000000001", StepperStringStep("0.00000000000000000002"))
		clickSeq(t, tt, "增加")
		if v.Get() != "0.00000000000000000003" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "0.00000000000000000003" {
			t.Fatalf("超长小数加法应精确: v=%q changes=%d text=%q", v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
		neg, nv, nch := newStepperStrPlain(t, "-1.25", StepperStringStep("0.25"))
		clickSeq(t, neg, "增加", "减少", "减少")
		if nv.Get() != "-1.5" || *nch != 3 || stepperStrFieldValue(t, neg, "数量") != "-1.5" {
			t.Fatalf("负数精确步进应 -1.25→-1→-1.25→-1.5: v=%q changes=%d text=%q",
				nv.Get(), *nch, stepperStrFieldValue(t, neg, "数量"))
		}
	})

	t.Run("typed_input_not_snapped_to_step", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.2", false, StepperStringStep("0.1"), StepperStringRange("0", "10"))
		h.focus(t)
		h.replaceText(t, "1.25")
		if h.value.Peek() != "1.25" || *h.changes != 1 || h.text(t) != "1.25" {
			t.Fatalf("键入 1.25 不应按 step=0.1 吸附: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("step_option_ui_decimal_and_fallbacks", func(t *testing.T) {
		tt, v, changes := newStepperStrPlain(t, "1", StepperStringStep("0.25"))
		clickSeq(t, tt, "增加")
		if v.Get() != "1.25" || *changes != 1 || stepperStrFieldValue(t, tt, "数量") != "1.25" {
			t.Fatalf("step=0.25 应 1→1.25: v=%q changes=%d text=%q", v.Get(), *changes, stepperStrFieldValue(t, tt, "数量"))
		}
		// 后调覆盖前调。
		last, lv, _ := newStepperStrPlain(t, "1", StepperStringStep("2"), StepperStringStep("0.5"))
		clickSeq(t, last, "增加")
		if lv.Get() != "1.5" {
			t.Fatalf("后调 Step 应覆盖前调: v=%q", lv.Get())
		}
		// 空串/0/负数/非法回退默认 1。
		for _, step := range []string{"", "0", "-1", "-0.5", "abc", "1e3", "+1"} {
			b, bv, bch := newStepperStrPlain(t, "5", StepperStringStep(step))
			clickSeq(t, b, "增加")
			if bv.Get() != "6" || *bch != 1 || stepperStrFieldValue(t, b, "数量") != "6" {
				t.Fatalf("非法 step %q 应回退默认 1（5+1=6）: v=%q changes=%d text=%q",
					step, bv.Get(), *bch, stepperStrFieldValue(t, b, "数量"))
			}
		}
	})
}

// TestUIUXMobileStepperStringRangeClampAndButtons 覆盖范围钳制、端点按钮禁用、
// 单端范围、相等端点、min>max/非法端忽略、外部越界不钳制直到用户动作。
func TestUIUXMobileStepperStringRangeClampAndButtons(t *testing.T) {
	t.Run("typed_input_clamps_both_ends", func(t *testing.T) {
		h := newStepperStrEnv(t, "3", false, StepperStringRange("0", "10"))
		h.focus(t)
		h.replaceText(t, "20")
		if h.value.Peek() != "10" || *h.changes != 1 || h.text(t) != "20" {
			t.Fatalf("键入 20 应钳制到 max=10 且聚焦保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "10" || *h.changes != 1 {
			t.Fatalf("失焦应显示钳制后的 10 且不重复回调: text=%q changes=%d", h.text(t), *h.changes)
		}
		h.focus(t)
		h.replaceText(t, "-3")
		if h.value.Peek() != "0" || *h.changes != 2 || h.text(t) != "-3" {
			t.Fatalf("键入 -3 应钳制到 min=0 且聚焦保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "0" || *h.changes != 2 {
			t.Fatalf("失焦应显示钳制后的 0: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("buttons_at_bounds_and_disabled_click_noop", func(t *testing.T) {
		h := newStepperStrEnv(t, "0", false, StepperStringRange("0", "10"))
		if b := h.button(t, "减少"); !b.Disabled {
			t.Fatalf("值 0 在 min=0 时减少按钮应 disabled: %+v", b)
		}
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("值 0 小于 max=10，增加按钮应可用: %+v", b)
		}
		_ = h.tt.Click("减少")
		h.tt.Frame()
		if h.value.Peek() != "0" || *h.changes != 0 {
			t.Fatalf("点击 disable 的减少按钮不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		h.click(t, "增加")
		if h.value.Peek() != "1" || *h.changes != 1 || h.text(t) != "1" {
			t.Fatalf("min 处增加应 0→1: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
		}
		h.value.Set("10")
		h.tt.Frame()
		if h.text(t) != "10" {
			t.Fatalf("外部 Set 10 应显示 10, got %q", h.text(t))
		}
		if b := h.button(t, "增加"); !b.Disabled {
			t.Fatalf("值 10 在 max=10 时增加按钮应 disabled: %+v", b)
		}
		_ = h.tt.Click("增加")
		h.tt.Frame()
		if h.value.Peek() != "10" || *h.changes != 1 {
			t.Fatalf("上限处点击增加不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		h.click(t, "减少")
		if h.value.Peek() != "9" || *h.changes != 2 || h.text(t) != "9" {
			t.Fatalf("上限处减少应 10→9: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("single_sided_ranges", func(t *testing.T) {
		minOnly := newStepperStrEnv(t, "4", false, StepperStringRange("5", ""))
		if b := minOnly.button(t, "减少"); !b.Disabled {
			t.Fatalf("值 4<=min5 时减少按钮应 disabled: %+v", b)
		}
		minOnly.click(t, "增加")
		if minOnly.value.Peek() != "5" || *minOnly.changes != 1 || minOnly.text(t) != "5" {
			t.Fatalf("minOnly 4+1 应钳制到 5 并回调: v=%q changes=%d text=%q",
				minOnly.value.Peek(), *minOnly.changes, minOnly.text(t))
		}
		maxOnly := newStepperStrEnv(t, "10", false, StepperStringRange("", "10"))
		if b := maxOnly.button(t, "增加"); !b.Disabled {
			t.Fatalf("maxOnly 值 10 在 max10 时增加按钮应 disabled: %+v", b)
		}
		if b := maxOnly.button(t, "减少"); b.Disabled {
			t.Fatalf("maxOnly 值 10 时减少按钮应可用: %+v", b)
		}
		maxOnly.click(t, "减少")
		if maxOnly.value.Peek() != "9" || *maxOnly.changes != 1 {
			t.Fatalf("maxOnly 10-1 应得 9: v=%q changes=%d", maxOnly.value.Peek(), *maxOnly.changes)
		}
	})

	t.Run("equal_bounds_disable_both", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringRange("5", "5"))
		for _, name := range []string{"增加", "减少"} {
			b := h.button(t, name)
			if !b.Disabled {
				t.Fatalf("min=max=5 时按钮 %q 应 disabled: %+v", name, b)
			}
			_ = h.tt.Click(name)
			h.tt.Frame()
		}
		if h.value.Peek() != "5" || *h.changes != 0 {
			t.Fatalf("相等端点禁用点击不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
	})

	t.Run("min_greater_than_max_ignored", func(t *testing.T) {
		h := newStepperStrEnv(t, "7", false, StepperStringRange("10", "0"))
		for _, name := range []string{"增加", "减少"} {
			if b := h.button(t, name); b.Disabled {
				t.Fatalf("min>max 区间应整段忽略，按钮 %q 应可用: %+v", name, b)
			}
		}
		h.focus(t)
		h.replaceText(t, "15")
		if h.value.Peek() != "15" || *h.changes != 1 {
			t.Fatalf("min>max 忽略后键入 15 不应被钳制: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		h.blur(t)
		h.click(t, "增加")
		if h.value.Peek() != "16" || *h.changes != 2 {
			t.Fatalf("min>max 忽略后 15+1 应得 16: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
	})

	t.Run("invalid_bound_only_other_side_applies", func(t *testing.T) {
		h := newStepperStrEnv(t, "10", false, StepperStringRange("abc", "10"))
		if b := h.button(t, "增加"); !b.Disabled {
			t.Fatalf("非法 min 应忽略但 max=10 生效: %+v", b)
		}
		if b := h.button(t, "减少"); b.Disabled {
			t.Fatalf("非法 min 忽略后减少按钮应可用: %+v", b)
		}
	})
}

// TestUIUXMobileStepperStringDigitsDisplay 覆盖 digits=-1/0/2 的舍入、补零显示、
// 聚焦原文、进位、负数/大数，以及 formatter 优先于 digits 的显示层级（后者见
// Formatter 测试）。
func TestUIUXMobileStepperStringDigitsDisplay(t *testing.T) {
	t.Run("unset_and_negative_no_rounding", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.005", false)
		if h.text(t) != "1.005" {
			t.Fatalf("默认 digits=-1 应保留 1.005, got %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "1.005" {
			t.Fatalf("默认聚焦应显示 1.005, got %q", h.text(t))
		}
		h.replaceText(t, "2.500")
		h.blur(t)
		if h.value.Peek() != "2.5" || h.text(t) != "2.5" || *h.changes != 1 {
			t.Fatalf("键入 2.500 应写规范值 2.5/显示 2.5/OnChange=1: v=%q text=%q changes=%d",
				h.value.Peek(), h.text(t), *h.changes)
		}
		neg := newStepperStrEnv(t, "1.005", false, StepperStringDigits(-5))
		if neg.text(t) != "1.005" || neg.value.Peek() != "1.005" {
			t.Fatalf("StepperStringDigits(-5) 应等同 -1 不取整: text=%q v=%q", neg.text(t), neg.value.Peek())
		}
	})

	t.Run("digits_two_round_pad_and_carry", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.2", false, StepperStringDigits(2))
		if h.text(t) != "1.20" || h.value.Peek() != "1.2" {
			t.Fatalf("digits=2 初值应显示 1.20 且信号保留 1.2: text=%q v=%q", h.text(t), h.value.Peek())
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("digits=2 聚焦应显示规范原文 1.2, got %q", h.text(t))
		}
		h.replaceText(t, "1.005")
		if h.value.Peek() != "1.01" || *h.changes != 1 || h.text(t) != "1.005" {
			t.Fatalf("键入 1.005 digits=2 应 half-up 写 1.01/聚焦保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "1.01" || *h.changes != 1 {
			t.Fatalf("失焦应显示 1.01: text=%q changes=%d", h.text(t), *h.changes)
		}
		h.focus(t)
		h.replaceText(t, "1.004")
		if h.value.Peek() != "1" || *h.changes != 2 || h.text(t) != "1.004" {
			t.Fatalf("键入 1.004 digits=2 应舍入到规范值 1: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "1.00" || *h.changes != 2 {
			t.Fatalf("规范值 1 以 digits=2 应补零显示 1.00: text=%q changes=%d", h.text(t), *h.changes)
		}

		carry := newStepperStrEnv(t, "9.99", false, StepperStringDigits(1))
		if carry.text(t) != "10.0" || carry.value.Peek() != "9.99" {
			t.Fatalf("digits=1 初始 9.99 应显示 10.0 且不改信号: text=%q v=%q", carry.text(t), carry.value.Peek())
		}
		carry.focus(t)
		if carry.text(t) != "9.99" {
			t.Fatalf("digits=1 聚焦应显示原文 9.99, got %q", carry.text(t))
		}
		carry.replaceText(t, "9.990")
		if carry.value.Peek() != "10" || *carry.changes != 1 || carry.text(t) != "9.990" {
			t.Fatalf("键入 9.990 digits=1 应进位写规范值 10/保留原文: v=%q changes=%d text=%q",
				carry.value.Peek(), *carry.changes, carry.text(t))
		}
		carry.blur(t)
		if carry.text(t) != "10.0" {
			t.Fatalf("进位后 digits=1 应显示 10.0, got %q", carry.text(t))
		}
	})

	t.Run("digits_zero_half_away_from_zero", func(t *testing.T) {
		h := newStepperStrEnv(t, "2.5", false, StepperStringDigits(0))
		if h.text(t) != "3" || h.value.Peek() != "2.5" {
			t.Fatalf("digits=0 初始 2.5 应显示 3 且不改信号: text=%q v=%q", h.text(t), h.value.Peek())
		}
		h.focus(t)
		if h.text(t) != "2.5" {
			t.Fatalf("digits=0 聚焦应显示原文 2.5, got %q", h.text(t))
		}
		h.replaceText(t, "-2.5")
		if h.value.Peek() != "-3" || *h.changes != 1 || h.text(t) != "-2.5" {
			t.Fatalf("键入 -2.5 digits=0 应 half-up 远离零写 -3: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "-3" {
			t.Fatalf("失焦应显示 -3, got %q", h.text(t))
		}
	})

	t.Run("digits_with_big_integer_display", func(t *testing.T) {
		h := newStepperStrEnv(t, "12345678901234567890.555", false, StepperStringDigits(2))
		if h.text(t) != "12345678901234567890.56" {
			t.Fatalf("大数 digits=2 显示应精确四舍五入, got %q", h.text(t))
		}
	})
}

// TestUIUXMobileStepperStringFormatter 覆盖 formatter 仅失焦显示、接收规范串、
// 优先级高于 digits、返回空串不置逻辑空态、nil 恢复默认。
func TestUIUXMobileStepperStringFormatter(t *testing.T) {
	t.Run("formatter_receives_canonical_only_when_unfocused", func(t *testing.T) {
		formats := 0
		var args []string
		h := newStepperStrEnv(t, "1.20", false, StepperStringFormatter(func(text string) string {
			formats++
			args = append(args, text)
			return "￥" + text + "元"
		}))
		if h.text(t) != "￥1.2元" {
			t.Fatalf("formatter 初始应显示 ￥1.2元, got %q", h.text(t))
		}
		if formats == 0 {
			t.Fatal("formatter 初始应被调用")
		}
		for _, a := range args {
			if a != "1.2" {
				t.Fatalf("formatter 应收到规范化串 1.2, 实际参数 %q", a)
			}
		}
		before := formats
		h.focus(t)
		if h.text(t) != "1.2" || formats != before {
			t.Fatalf("聚焦应显示规范原文 1.2 且不调用 formatter: text=%q formats=%d before=%d",
				h.text(t), formats, before)
		}
		h.blur(t)
		if h.text(t) != "￥1.2元" || formats != before+1 || args[len(args)-1] != "1.2" {
			t.Fatalf("失焦应重新调用 formatter 显示 ￥1.2元: text=%q formats=%d before=%d last=%q",
				h.text(t), formats, before, args[len(args)-1])
		}
		h.focus(t)
		h.replaceText(t, "2.50")
		if h.text(t) != "2.50" || formats != before+1 || h.value.Peek() != "2.5" || *h.changes != 1 {
			t.Fatalf("聚焦键入 2.50 应保留原文/不调 formatter/写 2.5: text=%q formats=%d v=%q changes=%d",
				h.text(t), formats, h.value.Peek(), *h.changes)
		}
		h.blur(t)
		if h.text(t) != "￥2.5元" || formats != before+2 || args[len(args)-1] != "2.5" {
			t.Fatalf("失焦 formatter 应收到 2.5 并显示 ￥2.5元: text=%q formats=%d last=%q",
				h.text(t), formats, args[len(args)-1])
		}
	})

	t.Run("formatter_precedence_over_digits", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.2", false, StepperStringDigits(2), StepperStringFormatter(func(text string) string {
			return "格式化:" + text
		}))
		if h.text(t) != "格式化:1.2" {
			t.Fatalf("formatter 应优先于 digits 显示（收到 1.2）: %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("聚焦应显示原文 1.2, got %q", h.text(t))
		}
		h.replaceText(t, "1.005")
		if h.value.Peek() != "1.01" || *h.changes != 1 {
			t.Fatalf("formatter 下 digits 仍应作用于写值 1.01: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		h.blur(t)
		if h.text(t) != "格式化:1.01" {
			t.Fatalf("失焦 formatter 应收到 digits 舍入后的 1.01: %q", h.text(t))
		}
	})

	t.Run("formatter_empty_return_not_logical_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.2", false, StepperStringFormatter(func(string) string { return "" }))
		if h.text(t) != "" || h.empty.Peek() {
			t.Fatalf("formatter 返回空串只显示为空、不置逻辑空态: text=%q empty=%v", h.text(t), h.empty.Peek())
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("聚焦应显示原文 1.2, got %q", h.text(t))
		}
		h.blur(t)
		if h.text(t) != "" || h.empty.Peek() {
			t.Fatalf("失焦 formatter 空串仍不置空态: text=%q empty=%v", h.text(t), h.empty.Peek())
		}
		h.click(t, "增加")
		if h.value.Peek() != "2.2" || *h.changes != 1 || h.empty.Peek() || h.text(t) != "" {
			t.Fatalf("formatter 空显示下增加应正常改 2.2 且不置空态: v=%q changes=%d empty=%v text=%q",
				h.value.Peek(), *h.changes, h.empty.Peek(), h.text(t))
		}
	})

	t.Run("nil_formatter_restores_default", func(t *testing.T) {
		base, _, _ := newStepperStrPlain(t, "1.25")
		nilTT, _, _ := newStepperStrPlain(t, "1.25", StepperStringFormatter(nil))
		stepperStrSameImage(t, base, nilTT, "StepperStringFormatter(nil)")
	})
}

// TestUIUXMobileStepperStringParser 覆盖 parser 仅用于聚焦键入：接收 trim 后非空
// 原文、规范化结果、有效性/无效返回、不被外部写入或按钮/失焦调用、nil 恢复默认。
func TestUIUXMobileStepperStringParser(t *testing.T) {
	t.Run("parser_valid_trim_canonical_and_user_input_only", func(t *testing.T) {
		calls := 0
		var got []string
		h := newStepperStrEnv(t, "1.20", false, StepperStringDigits(2), StepperStringParser(func(text string) string {
			calls++
			got = append(got, text)
			return strings.TrimPrefix(text, "v=")
		}))
		if calls != 0 || h.text(t) != "1.20" {
			t.Fatalf("构造/初始不应调用 parser: calls=%d text=%q", calls, h.text(t))
		}
		h.focus(t)
		if calls != 0 || h.text(t) != "1.2" {
			t.Fatalf("聚焦不应调用 parser 且显示规范原文 1.2: calls=%d text=%q", calls, h.text(t))
		}
		h.replaceText(t, "  v=7.346  ")
		if calls != 1 || len(got) != 1 || got[0] != "v=7.346" {
			t.Fatalf("parser 应只收到 trim 后原文 v=7.346 一次: calls=%d got=%q", calls, got)
		}
		if h.value.Peek() != "7.35" || *h.changes != 1 || h.text(t) != "  v=7.346  " {
			t.Fatalf("parser 有效结果 v=7.346 应按 digits=2 归一 7.35/OnChange=1/保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "7.35" || *h.changes != 1 || calls != 1 {
			t.Fatalf("失焦应显示 7.35 且不再调用 parser: text=%q changes=%d calls=%d", h.text(t), *h.changes, calls)
		}
		h.click(t, "增加")
		if h.value.Peek() != "8.35" || *h.changes != 2 || calls != 1 || h.text(t) != "8.35" {
			t.Fatalf("按钮 +1 不应调用 parser: v=%q changes=%d calls=%d text=%q", h.value.Peek(), *h.changes, calls, h.text(t))
		}
		h.focus(t)
		h.replaceText(t, "v=0009.50")
		if calls != 2 || got[1] != "v=0009.50" || h.value.Peek() != "9.5" || *h.changes != 3 {
			t.Fatalf("parser 返回前导零 0009.50 应规范为 9.5: calls=%d got=%q v=%q changes=%d",
				calls, got, h.value.Peek(), *h.changes)
		}
		h.blur(t)
		if h.text(t) != "9.50" {
			t.Fatalf("失焦 digits=2 应显示 9.50, got %q", h.text(t))
		}
		// 外部 value 不走 parser：直接原样显示非法原文，不增加 calls。
		h.value.Set("v=10")
		h.tt.Frame()
		if calls != 2 || h.text(t) != "v=10" || *h.changes != 3 {
			t.Fatalf("外部 value.Set 不应走 parser: calls=%d text=%q changes=%d", calls, h.text(t), *h.changes)
		}
	})

	t.Run("parser_invalid_result_ignored_without_allow_empty", func(t *testing.T) {
		h := newStepperStrNoEmptyEnv(t, "2", StepperStringParser(func(text string) string {
			if text == "sci" {
				return "1e3"
			}
			if text == "empty" {
				return ""
			}
			return text
		}))
		h.focus(t)
		h.replaceText(t, "sci")
		if h.value.Peek() != "2" || *h.changes != 0 || h.text(t) != "sci" {
			t.Fatalf("parser 返回科学计数法应视为无效且不提交: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "2" || *h.changes != 0 {
			t.Fatalf("无效 parser 失焦应恢复旧显示 2: text=%q changes=%d", h.text(t), *h.changes)
		}
		h.focus(t)
		h.replaceText(t, "empty")
		if h.value.Peek() != "2" || *h.changes != 0 || h.text(t) != "empty" {
			t.Fatalf("parser 返回空串应视为无效且不提交: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "2" || *h.changes != 0 {
			t.Fatalf("parser 空串失焦应恢复旧显示 2: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("parser_result_clamped_to_range", func(t *testing.T) {
		h := newStepperStrEnv(t, "1", false, StepperStringRange("0", "10"), StepperStringParser(func(text string) string {
			switch text {
			case "over":
				return "20.5"
			case "under":
				return "-3"
			}
			return text
		}))
		h.focus(t)
		h.replaceText(t, "over")
		if h.value.Peek() != "10" || *h.changes != 1 || h.text(t) != "over" {
			t.Fatalf("parser 返回 20.5 应钳制到 max=10 且保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "10" || *h.changes != 1 {
			t.Fatalf("parser 越界失焦应显示 10: text=%q changes=%d", h.text(t), *h.changes)
		}
		h.focus(t)
		h.replaceText(t, "under")
		if h.value.Peek() != "0" || *h.changes != 2 || h.text(t) != "under" {
			t.Fatalf("parser 返回 -3 应钳制到 min=0 且保留原文: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "0" || *h.changes != 2 {
			t.Fatalf("parser 下越界失焦应显示 0: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("nil_parser_restores_default", func(t *testing.T) {
		base, _, _ := newStepperStrPlain(t, "1.25")
		nilTT, _, _ := newStepperStrPlain(t, "1.25", StepperStringParser(nil))
		stepperStrSameImage(t, base, nilTT, "StepperStringParser(nil)")
	})
}

// TestUIUXMobileStepperStringInvalidInputRestoresOnBlur 未启用 AllowEmpty 时非法
// 输入（含空串、科学计数法、'+'、单独符号/点、千分位）不提交、聚焦保留原文、失焦
// 恢复旧格式化显示且不触发 OnChange。
func TestUIUXMobileStepperStringInvalidInputRestoresOnBlur(t *testing.T) {
	h := newStepperStrNoEmptyEnv(t, "2.5", StepperStringDigits(2))
	if h.text(t) != "2.50" {
		t.Fatalf("初始 digits=2 应显示 2.50, got %q", h.text(t))
	}
	invalid := []string{"abc", "1e3", "+1", ".", "-", "1,000", "12.3.4", "1 2"}
	for _, raw := range invalid {
		h.focus(t)
		h.replaceText(t, raw)
		if h.value.Peek() != "2.5" || *h.changes != 0 || h.text(t) != raw {
			t.Fatalf("非法输入 %q 应不提交且保留原文: v=%q changes=%d text=%q",
				raw, h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "2.50" || h.value.Peek() != "2.5" || *h.changes != 0 {
			t.Fatalf("非法输入 %q 失焦应恢复 2.50 且不回调: text=%q v=%q changes=%d",
				raw, h.text(t), h.value.Peek(), *h.changes)
		}
	}
	h.focus(t)
	h.clearText(t)
	if h.value.Peek() != "2.5" || *h.changes != 0 || h.text(t) != "" {
		t.Fatalf("未启用 AllowEmpty 清空应只显示空串、不提交: v=%q changes=%d text=%q",
			h.value.Peek(), *h.changes, h.text(t))
	}
	h.blur(t)
	if h.text(t) != "2.50" || *h.changes != 0 {
		t.Fatalf("未启用 AllowEmpty 清空失焦应恢复 2.50: text=%q changes=%d", h.text(t), *h.changes)
	}
}

// TestUIUXMobileStepperStringAllowEmptyBasics 覆盖 AllowEmpty 初态：初始 empty=true
// 显示空串（优先于 digits/formatter）、保留 value、读屏空值、聚焦/失焦/重聚焦仍空
// 且不回调；用户清空/非法输入置空一次、失焦仍空、重复不回调、再键入有效值清除。
func TestUIUXMobileStepperStringAllowEmptyBasics(t *testing.T) {
	t.Run("initial_empty_priority_over_digits_formatter", func(t *testing.T) {
		formats := 0
		h := newStepperStrEnv(t, "2.50", true, StepperStringDigits(2), StepperStringFormatter(func(text string) string {
			formats++
			return "￥" + text
		}))
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 0 {
			t.Fatalf("初始 empty=true 应保留 value/无回调: empty=%v v=%q changes=%d",
				h.empty.Peek(), h.value.Peek(), *h.changes)
		}
		if formats != 0 {
			t.Fatalf("空态应优先于 formatter，构造期不应调用 formatter: formats=%d", formats)
		}
		info := h.field(t)
		if info.Role != ui.RoleTextField || info.Name != "数量" || info.Value != "" ||
			!info.Focusable || info.Disabled || info.ReadOnly {
			t.Fatalf("空态读屏应为 RoleTextField/数量/空值/可聚焦/非禁用/非只读: %+v", info)
		}
		for _, name := range []string{"增加", "减少"} {
			if b := h.button(t, name); b.Disabled {
				t.Fatalf("空态按钮 %q 不应 disabled: %+v", name, b)
			}
		}
		h.focus(t)
		if h.text(t) != "" || formats != 0 || *h.focuses != 1 || *h.changes != 0 || h.value.Peek() != "2.50" {
			t.Fatalf("空态聚焦应仍空串/不调 formatter/OnFocus1/不改值: text=%q formats=%d foci=%d changes=%d v=%q",
				h.text(t), formats, *h.focuses, *h.changes, h.value.Peek())
		}
		h.blur(t)
		if h.text(t) != "" || formats != 0 || *h.blurs != 1 || *h.changes != 0 || h.value.Peek() != "2.50" {
			t.Fatalf("空态失焦应保持空串/保留值/不回调: text=%q formats=%d blurs=%d changes=%d v=%q",
				h.text(t), formats, *h.blurs, *h.changes, h.value.Peek())
		}
		h.focus(t)
		if h.text(t) != "" || formats != 0 || *h.focuses != 2 || *h.changes != 0 {
			t.Fatalf("重聚焦空态仍应为空串且不调 formatter: text=%q formats=%d foci=%d changes=%d",
				h.text(t), formats, *h.focuses, *h.changes)
		}
	})

	t.Run("clear_then_type", func(t *testing.T) {
		h := newStepperStrEnv(t, "2.50", false, StepperStringDigits(2))
		if h.text(t) != "2.50" {
			t.Fatalf("初始应显示 2.50, got %q", h.text(t))
		}
		h.focus(t)
		if h.text(t) != "2.5" {
			t.Fatalf("聚焦应显示规范原文 2.5, got %q", h.text(t))
		}
		h.clearText(t)
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 1 || h.text(t) != "" {
			t.Fatalf("清空输入应 empty=true/保留 2.50/OnChange=1/显示空: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 1 || h.text(t) != "" {
			t.Fatalf("失焦仍空应保持 empty/保留值/空串/不重复回调: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.focus(t)
		if h.text(t) != "" || !h.empty.Peek() || *h.changes != 1 || *h.focuses != 2 || *h.blurs != 1 {
			t.Fatalf("重聚焦仍空应显示空串/无新 OnChange: text=%q empty=%v changes=%d foci=%d blurs=%d",
				h.text(t), h.empty.Peek(), *h.changes, *h.focuses, *h.blurs)
		}
		h.clearText(t)
		if *h.changes != 1 || !h.empty.Peek() {
			t.Fatalf("已空时再次清空不应重复 OnChange: changes=%d empty=%v", *h.changes, h.empty.Peek())
		}
		h.typeText(t, "3")
		if h.empty.Peek() || h.value.Peek() != "3" || *h.changes != 2 || h.text(t) != "3" {
			t.Fatalf("空态键入 3 应提交 3/清空态/OnChange=2/保留原文: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "3.00" || h.value.Peek() != "3" || *h.changes != 2 {
			t.Fatalf("失焦 digits=2 应显示 3.00 且不重复回调: text=%q v=%q changes=%d",
				h.text(t), h.value.Peek(), *h.changes)
		}
	})

	t.Run("invalid_text_becomes_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "2.50", false, StepperStringDigits(2))
		h.focus(t)
		h.replaceText(t, "bad")
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 1 || h.text(t) != "bad" {
			t.Fatalf("非法文本应置空/保留 2.50/OnChange=1/保留原文: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 1 || h.text(t) != "" {
			t.Fatalf("非法文本失焦应显示空串并保持 empty/2.50/不重复: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.focus(t)
		if h.text(t) != "" {
			t.Fatalf("空态重聚焦应显示空串, got %q", h.text(t))
		}
		h.typeText(t, "bad")
		if !h.empty.Peek() || h.value.Peek() != "2.50" || *h.changes != 1 || h.text(t) != "bad" {
			t.Fatalf("空态再次输入非法文本不应重复回调: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.clearText(t)
		if !h.empty.Peek() || *h.changes != 1 {
			t.Fatalf("空态清空不应重复回调: empty=%v changes=%d", h.empty.Peek(), *h.changes)
		}
		h.typeText(t, "4.0")
		if h.empty.Peek() || h.value.Peek() != "4" || *h.changes != 2 || h.text(t) != "4.0" {
			t.Fatalf("空态键入 4.0 应写规范值 4/清空态/OnChange=2/保留原文: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "4.00" || *h.changes != 2 {
			t.Fatalf("失焦应显示 4.00: text=%q changes=%d", h.text(t), *h.changes)
		}
	})

	t.Run("parser_invalid_becomes_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "2", false, StepperStringParser(func(text string) string {
			if text == "x" {
				return "1e3"
			}
			return text
		}))
		h.focus(t)
		h.replaceText(t, "x")
		if !h.empty.Peek() || h.value.Peek() != "2" || *h.changes != 1 || h.text(t) != "x" {
			t.Fatalf("parser 非法返回应置空/保留 2/OnChange=1/保留原文: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.blur(t)
		if h.text(t) != "" || !h.empty.Peek() || *h.changes != 1 {
			t.Fatalf("parser 非法返回失焦应显示空串且不重复回调: text=%q empty=%v changes=%d",
				h.text(t), h.empty.Peek(), *h.changes)
		}
		h.focus(t)
		h.typeText(t, "4")
		if h.empty.Peek() || h.value.Peek() != "4" || *h.changes != 2 || h.text(t) != "4" {
			t.Fatalf("空态键入有效 4 应清空态并 OnChange=2: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
	})
}

// TestUIUXMobileStepperStringAllowEmptyActions 覆盖空态 +/- 与键盘：以 0 为底数、
// 范围/digits 归一、结果等于保留值仍清空并 OnChange 一次、边界按钮不禁用。
func TestUIUXMobileStepperStringAllowEmptyActions(t *testing.T) {
	t.Run("minus_at_min_equals_retained", func(t *testing.T) {
		h := newStepperStrEnv(t, "0", true, StepperStringRange("0", "10"))
		if b := h.button(t, "减少"); b.Disabled {
			t.Fatalf("空态时保留值在 min 不应让减少按钮 disabled: %+v", b)
		}
		h.click(t, "减少")
		if h.empty.Peek() || h.value.Peek() != "0" || *h.changes != 1 || h.text(t) != "0" {
			t.Fatalf("空态减少 0-1 应钳制为 0（等于保留值）且清空+OnChange=1: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		if b := h.button(t, "减少"); !b.Disabled {
			t.Fatalf("转非空并到 min=0 后减少按钮应 disabled: %+v", b)
		}
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("值 0 未到 max=10，增加按钮应可用: %+v", b)
		}
	})

	t.Run("plus_at_max_retained_not_disabled", func(t *testing.T) {
		h := newStepperStrEnv(t, "10", true, StepperStringRange("0", "10"))
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("空态时保留值在 max 不应让增加按钮 disabled: %+v", b)
		}
		h.click(t, "增加")
		if h.empty.Peek() || h.value.Peek() != "1" || *h.changes != 1 || h.text(t) != "1" {
			t.Fatalf("空态增加应按 0+1=1（不是保留值 10+1）: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("decimal_step_from_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "5.5", true, StepperStringStep("0.25"), StepperStringRange("0", "10"))
		h.click(t, "增加")
		if h.empty.Peek() || h.value.Peek() != "0.25" || *h.changes != 1 || h.text(t) != "0.25" {
			t.Fatalf("空态 plus 应按 0+0.25=0.25（不是保留值 5.5+0.25）: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h2 := newStepperStrEnv(t, "5", true, StepperStringStep("0.1"), StepperStringDigits(2))
		h2.click(t, "增加")
		if h2.empty.Peek() || h2.value.Peek() != "0.1" || *h2.changes != 1 || h2.text(t) != "0.10" {
			t.Fatalf("空态 step=0.1 digits=2 应得 0.1 显示 0.10: empty=%v v=%q changes=%d text=%q",
				h2.empty.Peek(), h2.value.Peek(), *h2.changes, h2.text(t))
		}
	})

	t.Run("min_above_zero_and_max_clamp", func(t *testing.T) {
		h := newStepperStrEnv(t, "7", true, StepperStringRange("5", "10"))
		h.click(t, "减少")
		if h.empty.Peek() || h.value.Peek() != "5" || *h.changes != 1 || h.text(t) != "5" {
			t.Fatalf("min=5 时空态减少 0-1 应钳制到 5: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h2 := newStepperStrEnv(t, "0.2", true, StepperStringRange("0", "0.5"), StepperStringStep("1"))
		h2.click(t, "增加")
		if h2.empty.Peek() || h2.value.Peek() != "0.5" || *h2.changes != 1 || h2.text(t) != "0.5" {
			t.Fatalf("max=0.5 时空态增加 0+1 应钳制到 0.5: empty=%v v=%q changes=%d text=%q",
				h2.empty.Peek(), h2.value.Peek(), *h2.changes, h2.text(t))
		}
	})

	t.Run("keyboard_from_empty_bases_zero_and_bounds", func(t *testing.T) {
		up := newStepperStrEnv(t, "7", true, StepperStringRange("0", "10"), StepperStringStep("0.5"))
		up.focus(t)
		up.tt.Key(0, ui.KeyUp)
		up.tt.Frame()
		if up.empty.Peek() || up.value.Peek() != "0.5" || *up.changes != 1 || up.text(t) != "0.5" {
			t.Fatalf("空态 Up 应按 0+0.5=0.5（不是 7+0.5）: empty=%v v=%q changes=%d text=%q",
				up.empty.Peek(), up.value.Peek(), *up.changes, up.text(t))
		}
		down := newStepperStrEnv(t, "7", true, StepperStringRange("0", "10"), StepperStringStep("0.5"))
		down.focus(t)
		down.tt.Key(0, ui.KeyDown)
		down.tt.Frame()
		if down.empty.Peek() || down.value.Peek() != "0" || *down.changes != 1 || down.text(t) != "0" {
			t.Fatalf("空态 Down 应按 0-0.5 钳制到 0（不是 7-0.5）: empty=%v v=%q changes=%d text=%q",
				down.empty.Peek(), down.value.Peek(), *down.changes, down.text(t))
		}
		home := newStepperStrEnv(t, "2", true, StepperStringRange("2", "10"))
		home.focus(t)
		home.tt.Key(0, ui.KeyHome)
		home.tt.Frame()
		if home.empty.Peek() || home.value.Peek() != "2" || *home.changes != 1 || home.text(t) != "2" {
			t.Fatalf("空态 Home 应到 min=2；等于保留值也清空并 OnChange=1: empty=%v v=%q changes=%d text=%q",
				home.empty.Peek(), home.value.Peek(), *home.changes, home.text(t))
		}
		end := newStepperStrEnv(t, "7", true, StepperStringRange("2", "10"))
		end.focus(t)
		end.tt.Key(0, ui.KeyEnd)
		end.tt.Frame()
		if end.empty.Peek() || end.value.Peek() != "10" || *end.changes != 1 || end.text(t) != "10" {
			t.Fatalf("空态 End 应到 max=10: empty=%v v=%q changes=%d text=%q",
				end.empty.Peek(), end.value.Peek(), *end.changes, end.text(t))
		}
		mods := newStepperStrEnv(t, "7", true, StepperStringRange("0", "10"), StepperStringStep("0.5"))
		mods.focus(t)
		for _, tc := range []struct {
			mods ui.Modifiers
			key  ui.Key
		}{
			{ui.Shift, ui.KeyUp}, {ui.Ctrl, ui.KeyDown}, {ui.Alt, ui.KeyHome}, {ui.Shift, ui.KeyEnd},
		} {
			mods.tt.Key(tc.mods, tc.key)
			mods.tt.Frame()
			if !mods.empty.Peek() || mods.value.Peek() != "7" || *mods.changes != 0 || mods.text(t) != "" {
				t.Fatalf("空态修饰键 %v+%v 不应步进/清空: empty=%v v=%q changes=%d text=%q",
					tc.mods, tc.key, mods.empty.Peek(), mods.value.Peek(), *mods.changes, mods.text(t))
			}
		}
	})
}

// TestUIUXMobileStepperStringAllowEmptyExternal 覆盖程序/外部 empty.Set 与
// value.Set：显示空串/格式化文本、不触发 OnChange；外部不同原始串自动清 empty，
// 完全相同串因 Signal 等值不唤醒无法清空，需显式 empty.Set(false)。
func TestUIUXMobileStepperStringAllowEmptyExternal(t *testing.T) {
	h := newStepperStrEnv(t, "1.2", false, StepperStringDigits(2))
	if h.text(t) != "1.20" {
		t.Fatalf("初始 digits=2 应显示 1.20, got %q", h.text(t))
	}
	h.empty.Set(true)
	h.tt.Frame()
	if !h.empty.Peek() || h.value.Peek() != "1.2" || *h.changes != 0 || h.text(t) != "" || h.field(t).Value != "" {
		t.Fatalf("程序 empty.Set(true) 应显示空串/保留 value/不回调: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.empty.Set(true)
	h.tt.Frame()
	if *h.changes != 0 || h.text(t) != "" {
		t.Fatalf("重复 empty.Set(true) 不应有副作用: changes=%d text=%q", *h.changes, h.text(t))
	}
	h.empty.Set(false)
	h.tt.Frame()
	if h.empty.Peek() || h.value.Peek() != "1.2" || *h.changes != 0 || h.text(t) != "1.20" {
		t.Fatalf("程序 empty.Set(false) 应显示当前 value 的格式化文本 1.20/不回调: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	// 聚焦时程序 Set(true) 仍空串；Set(false) 显示格式化文本。
	h.focus(t)
	if h.text(t) != "1.2" {
		t.Fatalf("非空聚焦应显示规范原文 1.2, got %q", h.text(t))
	}
	h.empty.Set(true)
	h.tt.Frame()
	if h.text(t) != "" || !h.field(t).Focused {
		t.Fatalf("聚焦时 empty.Set(true) 也应显示空串: text=%q focused=%v", h.text(t), h.field(t).Focused)
	}
	h.empty.Set(false)
	h.tt.Frame()
	if h.text(t) != "1.20" || *h.changes != 0 {
		t.Fatalf("聚焦时 empty.Set(false) 应显示格式化文本 1.20: text=%q changes=%d", h.text(t), *h.changes)
	}
	h.blur(t)

	// 外部 value.Set 到不同的原始串（即使解析值相等 1.2→1.20）自动清 empty。
	h.empty.Set(true)
	h.tt.Frame()
	h.value.Set("1.20")
	h.tt.Frame()
	if h.empty.Peek() || h.value.Peek() != "1.20" || *h.changes != 0 || h.text(t) != "1.20" {
		t.Fatalf("外部 value.Set(\"1.20\")（原始串不同）应自动清 empty/显示 1.20/不回调: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.empty.Set(true)
	h.tt.Frame()
	h.value.Set("7.3")
	h.tt.Frame()
	if h.empty.Peek() || h.value.Peek() != "7.3" || *h.changes != 0 || h.text(t) != "7.30" {
		t.Fatalf("空态外部 value.Set(\"7.3\") 到不同值应自动清 empty/显示 7.30/不回调: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	// 外部设回与当前完全相同的原始串：Signal 等值不唤醒 → empty 仍 true。
	h.empty.Set(true)
	h.tt.Frame()
	if h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("准备同值边界时置空失败: empty=%v text=%q", h.empty.Peek(), h.text(t))
	}
	h.value.Set("7.3")
	h.tt.Frame()
	if !h.empty.Peek() || h.value.Peek() != "7.3" || *h.changes != 0 || h.text(t) != "" {
		t.Fatalf("外部 value.Set 与当前原始串相同不应唤醒/清空: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.empty.Set(false)
	h.tt.Frame()
	if h.empty.Peek() || *h.changes != 0 || h.text(t) != "7.30" {
		t.Fatalf("显式 empty.Set(false) 应恢复显示 7.30 且不回调: empty=%v changes=%d text=%q",
			h.empty.Peek(), *h.changes, h.text(t))
	}
}

// TestUIUXMobileStepperStringOnChangePrecise 精确计数：仅解析值实际变化或空↔数值
// 才触发；同解析值不同表示不回调；无效/重复空态不重复；程序写入不回调。
func TestUIUXMobileStepperStringOnChangePrecise(t *testing.T) {
	h := newStepperStrEnv(t, "1.20", false, StepperStringStep("0.1"), StepperStringRange("0", "2.1"))
	h.focus(t)
	if h.text(t) != "1.2" || *h.changes != 0 {
		t.Fatalf("聚焦应显示规范原文 1.2 且无回调: text=%q changes=%d", h.text(t), *h.changes)
	}
	h.replaceText(t, "1.2") // 解析值相等（1.20→1.2）：不回调、不回写。
	if h.value.Peek() != "1.20" || *h.changes != 0 || h.text(t) != "1.2" {
		t.Fatalf("同解析值 1.2 不应回调/改信号: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
	}
	h.replaceText(t, "1.30") // 1.2→1.3：1
	if h.value.Peek() != "1.3" || *h.changes != 1 || h.text(t) != "1.30" {
		t.Fatalf("1.2→1.3 应写规范值 1.3/OnChange=1: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
	}
	h.replaceText(t, "1.3") // 解析值仍 1.3：不回调。
	if h.value.Peek() != "1.3" || *h.changes != 1 {
		t.Fatalf("同解析值 1.3 不应回调: v=%q changes=%d", h.value.Peek(), *h.changes)
	}
	h.replaceText(t, "1.25") // 1.3→1.25；键入不按 step 吸附：2
	if h.value.Peek() != "1.25" || *h.changes != 2 || h.text(t) != "1.25" {
		t.Fatalf("1.3→1.25 应写 1.25/不吸附 step/OnChange=2: v=%q changes=%d text=%q",
			h.value.Peek(), *h.changes, h.text(t))
	}
	h.clearText(t) // 1.25→空：3
	if !h.empty.Peek() || h.value.Peek() != "1.25" || *h.changes != 3 || h.text(t) != "" {
		t.Fatalf("清空应 empty/保留 1.25/OnChange=3: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.clearText(t)
	if *h.changes != 3 || !h.empty.Peek() {
		t.Fatalf("已空再次清空不回调: changes=%d empty=%v", *h.changes, h.empty.Peek())
	}
	h.typeText(t, "bad")
	if *h.changes != 3 || !h.empty.Peek() || h.text(t) != "bad" {
		t.Fatalf("已空时非法文本不回调且保留原文: changes=%d empty=%v text=%q", *h.changes, h.empty.Peek(), h.text(t))
	}
	h.clearText(t)
	if *h.changes != 3 || !h.empty.Peek() {
		t.Fatalf("仍空时再清空不回调: changes=%d empty=%v", *h.changes, h.empty.Peek())
	}
	h.typeText(t, "1.25") // 空→1.25（等于保留值）：4
	if h.empty.Peek() || h.value.Peek() != "1.25" || *h.changes != 4 || h.text(t) != "1.25" {
		t.Fatalf("空→1.25（等于保留值）应清空并 OnChange=4: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.clearText(t) // →空：5
	if *h.changes != 5 || h.value.Peek() != "1.25" {
		t.Fatalf("清空应 OnChange=5/保留 1.25: changes=%d v=%q", *h.changes, h.value.Peek())
	}
	h.typeText(t, "1.250") // 空→1.25（规范相等）：6
	if h.empty.Peek() || h.value.Peek() != "1.25" || *h.changes != 6 || h.text(t) != "1.250" {
		t.Fatalf("空→1.250 规范相等仍应 OnChange=6 并保留原文: empty=%v v=%q changes=%d text=%q",
			h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
	}
	h.replaceText(t, "2") // 非空 1.25→2：7
	if h.value.Peek() != "2" || *h.changes != 7 || h.text(t) != "2" {
		t.Fatalf("非空 1.25→2 应 OnChange=7: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
	}
	h.click(t, "增加") // 2 + 0.1 = 2.1：8
	if h.value.Peek() != "2.1" || *h.changes != 8 || h.text(t) != "2.1" {
		t.Fatalf("2+0.1 应到 max 2.1/OnChange=8: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
	}
	if b := h.button(t, "增加"); !b.Disabled {
		t.Fatalf("到 max=2.1 后增加按钮应 disabled: %+v", b)
	}
	_ = h.tt.Click("增加")
	h.tt.Frame()
	if h.value.Peek() != "2.1" || *h.changes != 8 {
		t.Fatalf("上限处点击增加不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
	}
	h.focus(t)
	h.tt.Key(0, ui.KeyUp)
	h.tt.Frame()
	if h.value.Peek() != "2.1" || *h.changes != 8 {
		t.Fatalf("上限处 Up 不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
	}
	h.blur(t)
	before := *h.changes
	h.empty.Set(true)
	h.tt.Frame()
	h.empty.Set(false)
	h.tt.Frame()
	h.value.Set("2.05")
	h.tt.Frame()
	if *h.changes != before || h.value.Peek() != "2.05" || h.text(t) != "2.05" {
		t.Fatalf("程序 empty/value 写入不应触发 OnChange: changes=%d before=%d v=%q text=%q",
			*h.changes, before, h.value.Peek(), h.text(t))
	}
}

// TestUIUXMobileStepperStringExternalWriteNormalization 覆盖外部 value.Set 的显示
// 规范化（不改写信号、不回调）、digits/前导零/空白、越界暂不钳制直到用户动作、
// 非法外部原文原样显示且绕过 digits/formatter、动作后按 0 底数转有效值。
func TestUIUXMobileStepperStringExternalWriteNormalization(t *testing.T) {
	t.Run("canonical_display_does_not_rewrite_signal", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringDigits(2))
		if h.text(t) != "5.00" {
			t.Fatalf("初始 digits=2 应显示 5.00, got %q", h.text(t))
		}
		h.value.Set("001.20")
		h.tt.Frame()
		if h.text(t) != "1.20" || h.value.Peek() != "001.20" || *h.changes != 0 || h.empty.Peek() {
			t.Fatalf("外部 Set 001.20 应规范显示 1.20 但不改写信号: text=%q v=%q changes=%d empty=%v",
				h.text(t), h.value.Peek(), *h.changes, h.empty.Peek())
		}
		h.focus(t)
		if h.text(t) != "1.2" {
			t.Fatalf("聚焦外部 001.20 应显示规范原文 1.2, got %q", h.text(t))
		}
		h.blur(t)
		if h.text(t) != "1.20" || h.value.Peek() != "001.20" {
			t.Fatalf("失焦应回 1.20 且信号仍为原始串: text=%q v=%q", h.text(t), h.value.Peek())
		}
		h.value.Set(" 7.50 ")
		h.tt.Frame()
		if h.text(t) != "7.50" || h.value.Peek() != " 7.50 " || *h.changes != 0 {
			t.Fatalf("外部带空白 7.50 应规范显示 7.50 且信号保留原文: text=%q v=%q changes=%d",
				h.text(t), h.value.Peek(), *h.changes)
		}
		h.focus(t)
		if h.text(t) != "7.5" {
			t.Fatalf("聚焦应显示规范原文 7.5, got %q", h.text(t))
		}
	})

	t.Run("out_of_range_external_shown_until_action_then_clamps", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringRange("0", "10"), StepperStringDigits(2))
		h.value.Set("15")
		h.tt.Frame()
		if h.text(t) != "15.00" || h.value.Peek() != "15" || *h.changes != 0 {
			t.Fatalf("外部越界 15 应原样显示 15.00 且不改写/不回调: text=%q v=%q changes=%d",
				h.text(t), h.value.Peek(), *h.changes)
		}
		if b := h.button(t, "增加"); !b.Disabled {
			t.Fatalf("外部值 15>=max10 时增加按钮应 disabled: %+v", b)
		}
		if b := h.button(t, "减少"); b.Disabled {
			t.Fatalf("外部值 15 时减少按钮应可用: %+v", b)
		}
		h.click(t, "减少")
		if h.value.Peek() != "10" || *h.changes != 1 || h.text(t) != "10.00" {
			t.Fatalf("外部越界 15 减少 1 应钳制到 max=10/OnChange=1: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("invalid_external_raw_shown_as_is_bypasses_digits_formatter", func(t *testing.T) {
		formats := 0
		h := newStepperStrEnv(t, "5", false, StepperStringDigits(2), StepperStringRange("0", "10"),
			StepperStringFormatter(func(text string) string {
				formats++
				return "[" + text + "]"
			}))
		before := formats
		h.value.Set("abc")
		h.tt.Frame()
		if h.text(t) != "abc" || h.value.Peek() != "abc" || *h.changes != 0 || formats != before {
			t.Fatalf("外部非法原文应原样显示且绕过 digits/formatter: text=%q v=%q changes=%d formats=%d before=%d",
				h.text(t), h.value.Peek(), *h.changes, formats, before)
		}
		h.focus(t)
		if h.text(t) != "abc" || formats != before {
			t.Fatalf("非法原文聚焦应原样显示且不调 formatter: text=%q formats=%d before=%d",
				h.text(t), formats, before)
		}
		h.blur(t)
		if h.text(t) != "abc" || formats != before {
			t.Fatalf("非法原文失焦应原样显示且不调 formatter: text=%q formats=%d before=%d",
				h.text(t), formats, before)
		}
		if b := h.button(t, "减少"); !b.Disabled {
			t.Fatalf("非法值按底数 0 且 min=0，减少按钮应 disabled: %+v", b)
		}
		if b := h.button(t, "增加"); b.Disabled {
			t.Fatalf("非法值按底数 0 小于 max=10，增加按钮应可用: %+v", b)
		}
		h.click(t, "增加")
		if h.value.Peek() != "1" || *h.changes != 1 || h.text(t) != "[1]" {
			t.Fatalf("非法外部值按底数 0 增加应写规范值 1 并走 formatter 显示 [1]: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
	})
}

// TestUIUXMobileStepperStringDisabled 覆盖 disabled 整组全禁（非空与空态）：输入框
// 不可聚焦/禁用、按钮禁用、点击/键盘无效、无回调、空态保留。
func TestUIUXMobileStepperStringDisabled(t *testing.T) {
	t.Run("disabled_non_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringDisabled(true), StepperStringRange("0", "10"))
		info := h.field(t)
		if !info.Disabled || info.Focusable || info.ReadOnly || info.Value != "5" {
			t.Fatalf("disabled 输入框应 Disabled/不可聚焦/非只读/值 5: %+v", info)
		}
		for _, name := range []string{"增加", "减少"} {
			if b := h.button(t, name); !b.Disabled {
				t.Fatalf("disabled 时按钮 %q 应 disabled: %+v", name, b)
			}
		}
		_ = h.tt.Click("增加")
		_ = h.tt.Click("减少")
		h.tt.Frame()
		_ = h.tt.Focus(h.label)
		h.tt.Frame()
		h.tt.Key(0, ui.KeyUp)
		h.tt.Frame()
		if h.value.Peek() != "5" || *h.changes != 0 || h.text(t) != "5" || h.empty.Peek() || h.tt.Focused(h.label) {
			t.Fatalf("disabled 非空点击/聚焦/键盘应无副作用: v=%q changes=%d text=%q empty=%v focused=%v",
				h.value.Peek(), *h.changes, h.text(t), h.empty.Peek(), h.tt.Focused(h.label))
		}
	})

	t.Run("disabled_empty_stays_empty", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", true, StepperStringDisabled(true), StepperStringRange("0", "10"), StepperStringStep("0.5"))
		info := h.field(t)
		if !info.Disabled || info.Focusable || info.Value != "" {
			t.Fatalf("disabled 空态输入框应 Disabled/不可聚焦/空值: %+v", info)
		}
		for _, name := range []string{"增加", "减少"} {
			if b := h.button(t, name); !b.Disabled {
				t.Fatalf("disabled 空态按钮 %q 应 disabled: %+v", name, b)
			}
		}
		_ = h.tt.Click("增加")
		_ = h.tt.Click("减少")
		h.tt.Frame()
		_ = h.tt.Focus(h.label)
		h.tt.Frame()
		h.tt.Key(0, ui.KeyUp)
		h.tt.Frame()
		if !h.empty.Peek() || h.value.Peek() != "5" || *h.changes != 0 || h.text(t) != "" || h.field(t).Focused {
			t.Fatalf("disabled 空态点击/聚焦/键盘应保持空态/保留值/无回调: empty=%v v=%q changes=%d text=%q focused=%v",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t), h.field(t).Focused)
		}
	})
}

// TestUIUXMobileStepperStringInputReadOnly 覆盖只读：只锁键入并停用既有键盘步进，
// 保留 +/-、范围、OnChange、焦点、只读语义；空态下 +/- 仍可从 0 起步。
func TestUIUXMobileStepperStringInputReadOnly(t *testing.T) {
	t.Run("readonly_non_empty_buttons_still_work", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringInputReadOnly(true), StepperStringRange("0", "10"), StepperStringStep("0.5"))
		info := h.field(t)
		if !info.ReadOnly || !info.Focusable || info.Disabled || info.Value != "5" {
			t.Fatalf("只读输入框应 ReadOnly/可聚焦/非禁用/值 5: %+v", info)
		}
		h.focus(t)
		h.typeText(t, "9")
		if h.value.Peek() != "5" || h.text(t) != "5" || *h.changes != 0 {
			t.Fatalf("只读时键入不应改文本/值/回调: v=%q text=%q changes=%d",
				h.value.Peek(), h.text(t), *h.changes)
		}
		for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
			h.tt.Key(0, key)
			h.tt.Frame()
			if h.value.Peek() != "5" || *h.changes != 0 || h.text(t) != "5" {
				t.Fatalf("只读时按键 %v 不应步进/跳边界: v=%q changes=%d text=%q",
					key, h.value.Peek(), *h.changes, h.text(t))
			}
		}
		h.click(t, "增加")
		if h.value.Peek() != "5.5" || *h.changes != 1 || h.text(t) != "5.5" || !h.field(t).ReadOnly {
			t.Fatalf("只读时增加应 5→5.5/OnChange=1/保持只读: v=%q changes=%d text=%q readOnly=%v",
				h.value.Peek(), *h.changes, h.text(t), h.field(t).ReadOnly)
		}
		h.click(t, "减少")
		if h.value.Peek() != "5" || *h.changes != 2 || h.text(t) != "5" {
			t.Fatalf("只读时减少应 5.5→5/OnChange=2: v=%q changes=%d text=%q",
				h.value.Peek(), *h.changes, h.text(t))
		}
	})

	t.Run("readonly_empty_buttons_start_from_zero", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", true, StepperStringInputReadOnly(true), StepperStringRange("0", "10"), StepperStringStep("0.5"))
		info := h.field(t)
		if !info.ReadOnly || !info.Focusable || info.Disabled || info.Value != "" {
			t.Fatalf("只读空态输入框应 ReadOnly/可聚焦/非禁用/空值: %+v", info)
		}
		for _, name := range []string{"增加", "减少"} {
			if b := h.button(t, name); b.Disabled {
				t.Fatalf("只读空态按钮 %q 仍应可点: %+v", name, b)
			}
		}
		h.focus(t)
		h.typeText(t, "9")
		h.tt.Key(0, ui.KeyUp)
		h.tt.Frame()
		if !h.empty.Peek() || h.value.Peek() != "5" || *h.changes != 0 || h.text(t) != "" {
			t.Fatalf("只读空态键入/Up 应被阻止: empty=%v v=%q changes=%d text=%q",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t))
		}
		h.click(t, "增加")
		if h.empty.Peek() || h.value.Peek() != "0.5" || *h.changes != 1 || h.text(t) != "0.5" || !h.field(t).ReadOnly {
			t.Fatalf("只读空态点增加应从 0+0.5=0.5 并清空/OnChange=1: empty=%v v=%q changes=%d text=%q readOnly=%v",
				h.empty.Peek(), h.value.Peek(), *h.changes, h.text(t), h.field(t).ReadOnly)
		}
	})
}

// TestUIUXMobileStepperStringKeyboard 覆盖非空 Up/Down/Home/End 精确步进、边界
// 不减值、无范围时 Home/End 无效、Enter 无副作用、修饰键不劫持与 inputReadOnly
// （后者见只读测试）。
func TestUIUXMobileStepperStringKeyboard(t *testing.T) {
	t.Run("up_down_home_end_and_bounds", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.5", false, StepperStringRange("0", "10"), StepperStringStep("0.5"))
		h.focus(t)
		key := func(k ui.Key) {
			t.Helper()
			h.tt.Key(0, k)
			h.tt.Frame()
		}
		key(ui.KeyUp)
		if h.value.Peek() != "2" || *h.changes != 1 || h.text(t) != "2" {
			t.Fatalf("Up 应 1.5→2: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
		}
		key(ui.KeyUp)
		if h.value.Peek() != "2.5" || *h.changes != 2 {
			t.Fatalf("再 Up 应 2→2.5: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		key(ui.KeyDown)
		if h.value.Peek() != "2" || *h.changes != 3 {
			t.Fatalf("Down 应 2.5→2: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		key(ui.KeyHome)
		if h.value.Peek() != "0" || *h.changes != 4 || h.text(t) != "0" {
			t.Fatalf("Home 应到 min=0: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
		}
		key(ui.KeyDown) // 已在 min，钳制不变，不回调。
		if h.value.Peek() != "0" || *h.changes != 4 {
			t.Fatalf("min 处 Down 不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		key(ui.KeyEnd)
		if h.value.Peek() != "10" || *h.changes != 5 || h.text(t) != "10" {
			t.Fatalf("End 应到 max=10: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
		}
		key(ui.KeyUp) // 已在 max，钳制不变，不回调。
		if h.value.Peek() != "10" || *h.changes != 5 {
			t.Fatalf("max 处 Up 不应改值/回调: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
	})

	t.Run("modifiers_blocked", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.5", false, StepperStringRange("0", "10"), StepperStringStep("0.5"))
		h.focus(t)
		for _, tc := range []struct {
			mods ui.Modifiers
			key  ui.Key
		}{
			{ui.Shift, ui.KeyUp}, {ui.Ctrl, ui.KeyDown}, {ui.Alt, ui.KeyHome}, {ui.Shift, ui.KeyEnd},
		} {
			h.tt.Key(tc.mods, tc.key)
			h.tt.Frame()
			if h.value.Peek() != "1.5" || *h.changes != 0 || h.text(t) != "1.5" {
				t.Fatalf("修饰键 %v+%v 不应步进: v=%q changes=%d text=%q",
					tc.mods, tc.key, h.value.Peek(), *h.changes, h.text(t))
			}
		}
	})

	t.Run("home_end_without_bounds_noop_but_up_down_work", func(t *testing.T) {
		h := newStepperStrEnv(t, "5", false, StepperStringStep("0.5"))
		h.focus(t)
		for _, k := range []ui.Key{ui.KeyHome, ui.KeyEnd} {
			h.tt.Key(0, k)
			h.tt.Frame()
			if h.value.Peek() != "5" || *h.changes != 0 || h.text(t) != "5" {
				t.Fatalf("未设范围时 %v 应无动作: v=%q changes=%d text=%q",
					k, h.value.Peek(), *h.changes, h.text(t))
			}
		}
		h.tt.Key(0, ui.KeyUp)
		h.tt.Frame()
		if h.value.Peek() != "5.5" || *h.changes != 1 {
			t.Fatalf("无范围 Up 应 5→5.5: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
		h.tt.Key(0, ui.KeyDown)
		h.tt.Frame()
		if h.value.Peek() != "5" || *h.changes != 2 {
			t.Fatalf("无范围 Down 应 5.5→5: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
	})

	t.Run("enter_noop_keeps_focus", func(t *testing.T) {
		h := newStepperStrEnv(t, "1.5", false)
		h.focus(t)
		h.tt.Key(0, ui.KeyEnter)
		h.tt.Frame()
		if h.value.Peek() != "1.5" || *h.changes != 0 || !h.tt.Focused("数量") || h.text(t) != "1.5" {
			t.Fatalf("Enter 应无副作用/保持焦点: v=%q changes=%d focused=%v text=%q",
				h.value.Peek(), *h.changes, h.tt.Focused("数量"), h.text(t))
		}
		h.tt.Type("2")
		h.tt.Frame()
		if h.value.Peek() != "1.52" || *h.changes != 1 {
			t.Fatalf("Enter 后应仍可继续输入: v=%q changes=%d", h.value.Peek(), *h.changes)
		}
	})
}

// TestUIUXMobileStepperStringFocusBlurCallbacks 覆盖旧 OnFocus/OnBlur 照旧、聚焦
// 原文/失焦格式化、空态聚焦/失焦、程序写入不触发焦点回调或 OnChange。
func TestUIUXMobileStepperStringFocusBlurCallbacks(t *testing.T) {
	h := newStepperStrEnv(t, "1.20", false, StepperStringDigits(2))
	if *h.focuses != 0 || *h.blurs != 0 || *h.changes != 0 {
		t.Fatalf("初建不应触发回调: foci=%d blurs=%d changes=%d", *h.focuses, *h.blurs, *h.changes)
	}
	h.focus(t)
	if *h.focuses != 1 || *h.blurs != 0 || *h.changes != 0 || h.text(t) != "1.2" {
		t.Fatalf("首次聚焦应 OnFocus=1/显示原文 1.2/无其余回调: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
	h.blur(t)
	if *h.blurs != 1 || *h.focuses != 1 || *h.changes != 0 || h.text(t) != "1.20" {
		t.Fatalf("失焦应 OnBlur=1/显示 1.20/无 OnChange: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
	h.focus(t)
	if *h.focuses != 2 || *h.blurs != 1 || h.text(t) != "1.2" {
		t.Fatalf("再次聚焦应 OnFocus=2/显示原文 1.2: foci=%d blurs=%d text=%q",
			*h.focuses, *h.blurs, h.text(t))
	}
	h.clearText(t)
	if *h.changes != 1 || *h.focuses != 2 || *h.blurs != 1 || h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("聚焦清空应仅 OnChange=1、显示空、empty: foci=%d blurs=%d changes=%d text=%q empty=%v",
			*h.focuses, *h.blurs, *h.changes, h.text(t), h.empty.Peek())
	}
	h.blur(t)
	if *h.blurs != 2 || *h.changes != 1 || h.text(t) != "" || !h.empty.Peek() {
		t.Fatalf("空态失焦应 OnBlur=2/无新 OnChange/空串: blurs=%d changes=%d text=%q empty=%v",
			*h.blurs, *h.changes, h.text(t), h.empty.Peek())
	}
	h.focus(t)
	if *h.focuses != 3 || *h.changes != 1 || h.text(t) != "" {
		t.Fatalf("空态重聚焦应 OnFocus=3/空串/无新 OnChange: foci=%d changes=%d text=%q",
			*h.focuses, *h.changes, h.text(t))
	}
	h.blur(t)
	if *h.blurs != 3 || *h.focuses != 3 || *h.changes != 1 {
		t.Fatalf("再次失焦应 OnBlur=3: foci=%d blurs=%d changes=%d", *h.focuses, *h.blurs, *h.changes)
	}
	// 程序写入不触发焦点回调或 OnChange。
	h.empty.Set(false)
	h.tt.Frame()
	h.value.Set("3.4")
	h.tt.Frame()
	if *h.focuses != 3 || *h.blurs != 3 || *h.changes != 1 || h.text(t) != "3.40" || h.empty.Peek() {
		t.Fatalf("程序 empty/value 写入不应触发焦点回调或 OnChange: foci=%d blurs=%d changes=%d text=%q empty=%v",
			*h.focuses, *h.blurs, *h.changes, h.text(t), h.empty.Peek())
	}
	h.empty.Set(true)
	h.tt.Frame()
	h.empty.Set(false)
	h.tt.Frame()
	if *h.focuses != 3 || *h.blurs != 3 || *h.changes != 1 || h.text(t) != "3.40" {
		t.Fatalf("程序 empty true/false 不应触发焦点回调: foci=%d blurs=%d changes=%d text=%q",
			*h.focuses, *h.blurs, *h.changes, h.text(t))
	}
}

// TestUIUXMobileStepperStringA11y 覆盖无障碍结构：保留 RoleTextField + Label，
// 空态读屏 Value 为空、不泄旧值；按钮为可读名 RoleButton 且空态不报 disabled；
// 聚焦/失焦与输入后读屏值；不引入新角色/名称冲突。
func TestUIUXMobileStepperStringA11y(t *testing.T) {
	h := newStepperStrEnv(t, "5.5", true, StepperStringRange("0", "10"))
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
		t.Fatalf("应恰有一个 RoleTextField/数量 与两个按钮 增加/减少: textFields=%d plus=%d minus=%d",
			textFields, plus, minus)
	}
	info := h.field(t)
	if info.Role != ui.RoleTextField || info.Name != "数量" || !info.Focusable ||
		info.Disabled || info.ReadOnly || info.Value != "" {
		t.Fatalf("空态输入框读屏/状态不符: %+v", info)
	}
	h.focus(t)
	if now := h.field(t); now.Value != "" || !now.Focused {
		t.Fatalf("空态聚焦后应空值且 Focused: %+v", now)
	}
	h.typeText(t, "6.5")
	if now := h.field(t); now.Value != "6.5" || now.Name != "数量" || now.Role != ui.RoleTextField {
		t.Fatalf("空态键入 6.5 后读屏应读到新值且保留角色/名称: %+v", now)
	}
	h.blur(t)
	if now := h.field(t); now.Value != "6.5" || now.Name != "数量" || now.Focused {
		t.Fatalf("失焦后读屏应仍可读 6.5 与名称且不再 Focused: %+v", now)
	}
}

// TestUIUXMobileStepperStringRTL 覆盖 RTL 物理镜像（minus/field/plus 次序反转但宽度
// 不变）与方向切换后标签点击/键盘/值语义不变，切回 LTR 恢复。
func TestUIUXMobileStepperStringRTL(t *testing.T) {
	h := newStepperStrEnv(t, "1.5", false, StepperStringRange("0", "10"), StepperStringStep("0.5"))
	ltrMinus, ltrPlus, ltrField := h.button(t, "减少").Bounds, h.button(t, "增加").Bounds, h.field(t).Bounds
	if !(ltrMinus.X < ltrField.X && ltrField.X < ltrPlus.X) {
		t.Fatalf("LTR 顺序应 minus < field < plus: minus=%+v field=%+v plus=%+v", ltrMinus, ltrField, ltrPlus)
	}
	h.tt.SetDirection(ui.RightToLeft)
	h.tt.Frame()
	h.tt.Frame()
	rtlMinus, rtlPlus, rtlField := h.button(t, "减少").Bounds, h.button(t, "增加").Bounds, h.field(t).Bounds
	if !(rtlMinus.X > rtlField.X && rtlField.X > rtlPlus.X) {
		t.Fatalf("RTL 顺序应镜像为 minus > field > plus: minus=%+v field=%+v plus=%+v",
			rtlMinus, rtlField, rtlPlus)
	}
	if rtlMinus.W != ltrMinus.W || rtlField.W != ltrField.W || rtlPlus.W != ltrPlus.W ||
		rtlMinus.H != ltrMinus.H || rtlField.H != ltrField.H || rtlPlus.H != ltrPlus.H {
		t.Fatalf("RTL 不应改尺寸: LTR %v/%v/%v RTL %v/%v/%v",
			ltrMinus.W, ltrField.W, ltrPlus.W, rtlMinus.W, rtlField.W, rtlPlus.W)
	}
	h.click(t, "增加")
	if h.value.Peek() != "2" || *h.changes != 1 || h.text(t) != "2" {
		t.Fatalf("RTL 下标签点击增加应 1.5→2: v=%q changes=%d text=%q",
			h.value.Peek(), *h.changes, h.text(t))
	}
	h.focus(t)
	h.tt.Key(0, ui.KeyUp)
	h.tt.Frame()
	if h.value.Peek() != "2.5" || *h.changes != 2 || h.text(t) != "2.5" {
		t.Fatalf("RTL 下 Up 应 2→2.5: v=%q changes=%d text=%q", h.value.Peek(), *h.changes, h.text(t))
	}
	h.tt.SetDirection(ui.LeftToRight)
	h.tt.Frame()
	h.tt.Frame()
	backMinus, backPlus, backField := h.button(t, "减少").Bounds, h.button(t, "增加").Bounds, h.field(t).Bounds
	if !(backMinus.X < backField.X && backField.X < backPlus.X) {
		t.Fatalf("切回 LTR 后顺序应恢复: minus=%+v field=%+v plus=%+v", backMinus, backField, backPlus)
	}
}

// TestUIUXMobileStepperStringBesideNumericAndOldPixels 覆盖新旧 Stepper 紧邻共存
// （读屏名/焦点/键盘/信号/回调隔离）与旧数值 Stepper 默认整图 hash 稳定（默认 /
// 显式 nil option / StepperAllowEmpty(nil) / 独立重建四方 hash 相同）。
func TestUIUXMobileStepperStringBesideNumericAndOldPixels(t *testing.T) {
	t.Run("coexists_with_numeric_stepper", func(t *testing.T) {
		numV := ui.NewSignal(1.0)
		strV := ui.NewSignal("2.0")
		numChanges, strChanges := new(int), new(int)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Children(func() {
				Stepper(numV, StepperRange(0, 10), StepperStep(1), StepperAriaLabel("数值数量"),
					StepperOnChange(func() { (*numChanges)++ }))
				StepperString(strV, StepperStringStep("0.5"), StepperStringAriaLabel("文本数量"),
					StepperStringOnChange(func() { (*strChanges)++ }))
			})
		}, 320, 160)
		t.Cleanup(tt.Close)
		tt.Frame()
		tt.Frame()
		numField, ok := tt.AccessByRole(ui.RoleTextField, "数值数量")
		if !ok || numField.Value != "1" {
			t.Fatalf("数值 Stepper 应可访问且显示 1: ok=%v info=%+v", ok, numField)
		}
		strField, ok := tt.AccessByRole(ui.RoleTextField, "文本数量")
		if !ok || strField.Value != "2" {
			t.Fatalf("StepperString 应可访问且显示规范 2: ok=%v info=%+v", ok, strField)
		}
		if !(numField.Bounds.Y < strField.Bounds.Y) {
			t.Fatalf("Column 中数值 Stepper 应在文本 Stepper 上方: num=%+v str=%+v", numField.Bounds, strField.Bounds)
		}
		if err := tt.Focus("数值数量"); err != nil {
			t.Fatalf("聚焦数值 Stepper 失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if numV.Get() != 2 || *numChanges != 1 || strV.Get() != "2.0" || *strChanges != 0 {
			t.Fatalf("数值 Up 应只影响数值 Stepper: numV=%v numCh=%d strV=%q strCh=%d",
				numV.Get(), *numChanges, strV.Get(), *strChanges)
		}
		if err := tt.Focus("文本数量"); err != nil {
			t.Fatalf("聚焦文本 Stepper 失败: %v", err)
		}
		tt.Frame()
		tt.Key(0, ui.KeyUp)
		tt.Frame()
		if strV.Get() != "2.5" || *strChanges != 1 || numV.Get() != 2 || *numChanges != 1 {
			t.Fatalf("文本 Up 应只影响文本 Stepper: strV=%q strCh=%d numV=%v numCh=%d",
				strV.Get(), *strChanges, numV.Get(), *numChanges)
		}
		if got := stepperStrFieldValue(t, tt, "文本数量"); got != "2.5" {
			t.Fatalf("文本 Stepper 显示应为 2.5, got %q", got)
		}
		if got := stepperStrFieldValue(t, tt, "数值数量"); got != "2" {
			t.Fatalf("数值 Stepper 显示应仍为 2, got %q", got)
		}
	})

	t.Run("old_numeric_stepper_default_hash_unchanged", func(t *testing.T) {
		defTT, _, _ := newOldNumericStepper(t, 1.25)
		explicitNilTT, _, _ := newOldNumericStepper(t, 1.25, nil)
		allowEmptyNilTT, _, _ := newOldNumericStepper(t, 1.25, StepperAllowEmpty(nil))
		againTT, _, _ := newOldNumericStepper(t, 1.25)
		base := stepperStrImageHash(defTT)
		for name, other := range map[string]*ui.Tester{
			"explicit nil option":    explicitNilTT,
			"StepperAllowEmpty(nil)": allowEmptyNilTT,
			"independent rebuild":    againTT,
		} {
			if got := stepperStrImageHash(other); got != base {
				t.Fatalf("旧数值 Stepper 默认整图 hash 不应变化（%s）: got=%s want=%s", name, got, base)
			}
			if got := stepperStrFieldValue(t, other, "数量"); got != "1.25" {
				t.Fatalf("旧数值 Stepper 默认文本应仍为 1.25（%s）: got %q", name, got)
			}
		}
		// 旧 Stepper 默认整图与等价 StepperString 也一致（固定 UI 基准未漂移）。
		strTT, _, _ := newStepperStrPlain(t, "1.25")
		if got := stepperStrImageHash(strTT); got != base {
			t.Fatalf("StepperString(1.25) 应与旧 Stepper 默认 hash 一致: got=%s want=%s", got, base)
		}
	})
}

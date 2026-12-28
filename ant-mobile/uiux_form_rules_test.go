package antmobile

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Form Rules 第一阶段（同步字符串规则 + 提交拦截 + 错误展示）的 UI/UX 测试。
// 统一在 Light、390 宽下渲染。

func newFormRulesTester(t *testing.T, height float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, 390, height)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

func formRulesClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v", label, err)
	}
	tt.Frame()
}

func formRulesField(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("读屏树找不到输入框 %q: %+v", label, tt.AccessAll())
	}
	return info
}

func formRulesCheckField(t *testing.T, tt *ui.Tester, label string, invalid bool, description string) {
	t.Helper()
	info := formRulesField(t, tt, label)
	if info.Invalid != invalid || info.Description != description {
		t.Fatalf("字段 %q 读屏态: Invalid=%v Description=%q, want Invalid=%v Description=%q",
			label, info.Invalid, info.Description, invalid, description)
	}
}

// formRulesCountText 统计精确文案在可见文本中出现的次数（用于确认不重复累积）。
func formRulesCountText(tt *ui.Tester, text string) int {
	n := 0
	for _, got := range tt.Texts() {
		if got == text {
			n++
		}
	}
	return n
}

func formRulesNear(t *testing.T, got, want, eps float32, what string) {
	t.Helper()
	if float32(math.Abs(float64(got-want))) > eps {
		t.Fatalf("%s: got=%.3f want=%.3f (±%.2f)", what, got, want, eps)
	}
}

func formRulesSameImage(t *testing.T, got, want *ui.Tester, what string) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

// TestFormRulesValidateAllFieldsAndSubmitGate：提交时按 items 顺序校验所有含
// Rules 的项（不短路），每项取第一条失败规则文案，错误同时显示在各自 Child
// 下方并写入子控件 Invalid/Description；失败仅调用 FormOnFinishFailed（及
// FormOnValidateFailed）一次、不调用 FormOnSubmit；重复失败不重复累积；用户
// 改正后错误保留到下一次提交（submit-only）；成功提交清规则错误并调用一次
// FormOnSubmit。
func TestFormRulesValidateAllFieldsAndSubmitGate(t *testing.T) {
	name, phone, code := ui.NewSignal(""), ui.NewSignal("138"), ui.NewSignal("000000")
	submits, failed := 0, 0
	var validateCalls [][]string
	view := func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Help: "请输入真实姓名",
				Rules: []FormRule{{Required: true}}, Value: name.Get,
				Child: func() { Input(name, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "手机号", Help: "用于接收通知",
				Rules: []FormRule{{Pattern: `^1\d{10}$`, Message: "手机号格式不正确"}}, Value: phone.Get,
				Child: func() { Input(phone, InputPlaceholder("手机号输入")) },
			},
			{
				Label: "验证码", Help: "请输入六位验证码",
				Rules: []FormRule{{
					Message: "兜底文案",
					Validator: func(v string) string {
						if v != "123456" {
							return "验证码错误"
						}
						return ""
					},
				}},
				Value: code.Get,
				Child: func() { Input(code, InputPlaceholder("验证码输入")) },
			},
		},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errors []string) {
				validateCalls = append(validateCalls, append([]string(nil), errors...))
			}))
	}
	tt := newFormRulesTester(t, 480, view)

	// 提交前：无规则错误，显示帮助文案，子控件有效。
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if tt.HasText(msg) {
			t.Fatalf("提交前不应显示规则错误 %q", msg)
		}
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入真实姓名")
	formRulesCheckField(t, tt, "手机号", false, "用于接收通知")
	formRulesCheckField(t, tt, "验证码", false, "请输入六位验证码")

	// 第一次失败提交：三项全部校验，错误各自显示，回调各一次，OnSubmit 0。
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 0 {
		t.Fatalf("首次失败提交 failed=%d submits=%d, want 1/0", failed, submits)
	}
	if len(validateCalls) != 1 || !slices.Equal(validateCalls[0], []string{"必填", "手机号格式不正确", "验证码错误"}) {
		t.Fatalf("FormOnValidateFailed 明细=%v, want 按 items 顺序的三条错误各一次", validateCalls)
	}
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if n := formRulesCountText(tt, msg); n != 1 {
			t.Fatalf("错误文案 %q 应显示一次，实际 %d 次", msg, n)
		}
	}
	for _, help := range []string{"请输入真实姓名", "用于接收通知", "请输入六位验证码"} {
		if tt.HasText(help) {
			t.Fatalf("错误态不应同时显示帮助文案 %q", help)
		}
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
	formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
	formRulesCheckField(t, tt, "验证码", true, "验证码错误")
	// 错误文案位于 Child 下方且与 Child 左对齐。
	nameInfo := formRulesField(t, tt, "姓名")
	errR, ok := tt.Find("必填")
	if !ok {
		t.Fatal("找不到规则错误文案 必填")
	}
	if errR.Y < nameInfo.Bounds.Y+nameInfo.Bounds.H {
		t.Fatalf("规则错误应在 Child 下方: error=%+v input=%+v", errR, nameInfo.Bounds)
	}
	formRulesNear(t, errR.X, nameInfo.Bounds.X, 0.5, "规则错误与 Child 左对齐")
	// 错误文案可被读屏树定位。
	if _, ok := tt.AccessNamed("手机号格式不正确"); !ok {
		t.Fatal("规则错误文案应出现在读屏树")
	}

	// 仍失败时重复提交：回调再次触发、错误不重复累积、明细仍只有三条。
	formRulesClick(t, tt, "提交")
	if failed != 2 || submits != 0 {
		t.Fatalf("重复失败提交 failed=%d submits=%d, want 2/0", failed, submits)
	}
	if len(validateCalls) != 2 || !slices.Equal(validateCalls[1], []string{"必填", "手机号格式不正确", "验证码错误"}) {
		t.Fatalf("重复失败的明细=%v, want 第二组同样的三条", validateCalls)
	}
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if n := formRulesCountText(tt, msg); n != 1 {
			t.Fatalf("重复提交后错误文案 %q 出现 %d 次, want 1（不累积）", msg, n)
		}
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
	formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
	formRulesCheckField(t, tt, "验证码", true, "验证码错误")

	// 用户改正：姓名用键盘输入，其余改写信号；不提交时旧错误继续保留。
	if err := tt.Focus("姓名输入"); err != nil {
		t.Fatalf("聚焦姓名输入失败: %v", err)
	}
	tt.Type("张三")
	if name.Get() != "张三" {
		t.Fatalf("键入后姓名=%q, want 张三", name.Get())
	}
	phone.Set("13800138000")
	code.Set("123456")
	tt.Frame()
	if failed != 2 || submits != 0 {
		t.Fatalf("只改值未提交不应触发回调: failed=%d submits=%d", failed, submits)
	}
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if n := formRulesCountText(tt, msg); n != 1 {
			t.Fatalf("改正值但未提交时 %q 应保留一次，实际 %d 次", msg, n)
		}
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
	formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
	formRulesCheckField(t, tt, "验证码", true, "验证码错误")

	// 再次提交：全部通过，清规则错误、恢复帮助与有效态，OnSubmit 恰好一次。
	formRulesClick(t, tt, "提交")
	if failed != 2 || submits != 1 {
		t.Fatalf("修正后提交 failed=%d submits=%d, want 2/1", failed, submits)
	}
	if len(validateCalls) != 2 {
		t.Fatalf("成功提交不应调用 FormOnValidateFailed，调用次数=%d want 2", len(validateCalls))
	}
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if tt.HasText(msg) {
			t.Fatalf("成功提交后残留规则错误 %q", msg)
		}
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入真实姓名")
	formRulesCheckField(t, tt, "手机号", false, "用于接收通知")
	formRulesCheckField(t, tt, "验证码", false, "请输入六位验证码")
}

// TestFormRulesRequiredWhitespaceNotTrimmed：端到端确认 Required 只把空串 ""
// 判为空——纯空格不 trim、视为非空而通过；清空后再次提交又失败。
func TestFormRulesRequiredWhitespaceNotTrimmed(t *testing.T) {
	val := ui.NewSignal("")
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 180, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Help: "请输入姓名", Rules: []FormRule{{Required: true}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("姓名输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	// 空串失败。
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 0 || !tt.HasText("必填") {
		t.Fatalf("空串提交 failed=%d submits=%d 必填=%v, want 1/0/true", failed, submits, tt.HasText("必填"))
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
	// 纯空格：非空，提交通过并清错。
	val.Set("   ")
	tt.Frame()
	if !tt.HasText("必填") {
		t.Fatal("只改值未提交时旧必填错误应保留")
	}
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 1 {
		t.Fatalf("纯空格提交 failed=%d submits=%d, want 1/1（不 trim）", failed, submits)
	}
	if tt.HasText("必填") {
		t.Fatal("纯空格通过后应清空必填错误")
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	// 再清空：再次失败。
	val.Set("")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	if failed != 2 || submits != 1 || !tt.HasText("必填") {
		t.Fatalf("清空后再提交 failed=%d submits=%d 必填=%v, want 2/1/true", failed, submits, tt.HasText("必填"))
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
}

// TestFormRulesErrorStyleMatchesStaticInvalid：规则错误复用现有 Danger 文案的
// 位置与颜色——水平 / 垂直布局下，与等价的静态 Invalid + InvalidText 整图
// 逐像素一致；错误位于 Child 下方。规则失败不影响子控件 Invalid/Description。
func TestFormRulesErrorStyleMatchesStaticInvalid(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			val := ui.NewSignal("")
			footer := func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}
			rulesTT := newFormRulesTester(t, 240, func() {
				Form([]FormItemConfig{{
					Label: "手机号", Help: "请输入手机号",
					Rules: []FormRule{{Required: true}}, Value: val.Get,
					Child: func() { Input(val, InputPlaceholder("手机号输入")) },
				}},
					FormVertical(vertical),
					FormFooter(footer),
					FormOnSubmit(func() {}))
			})
			if rulesTT.HasText("必填") {
				t.Fatal("提交前不应显示规则错误")
			}
			formRulesClick(t, rulesTT, "提交")
			formRulesCheckField(t, rulesTT, "手机号", true, "必填")

			staticTT := newFormRulesTester(t, 240, func() {
				Form([]FormItemConfig{{
					Label: "手机号", Invalid: true, InvalidText: "必填", Help: "请输入手机号",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("手机号输入")) },
				}},
					FormVertical(vertical),
					FormFooter(footer),
					FormOnSubmit(func() {}))
			})
			// 同样点击提交按钮，使两边的按钮焦点态一致后再比较整图。
			formRulesClick(t, staticTT, "提交")
			formRulesSameImage(t, rulesTT, staticTT, "规则错误应与静态 InvalidText 的 Danger 文案逐像素一致")

			info := formRulesField(t, rulesTT, "手机号")
			errR, ok := rulesTT.Find("必填")
			if !ok {
				t.Fatal("找不到规则错误文案 必填")
			}
			if errR.Y < info.Bounds.Y+info.Bounds.H {
				t.Fatalf("规则错误应在 Child 下方: error=%+v input=%+v", errR, info.Bounds)
			}
			formRulesNear(t, errR.X, info.Bounds.X, 0.5, "规则错误与 Child 左对齐")
		})
	}
}

// TestFormRulesRuneLengthBoundaries：MinLen / MaxLen 按 rune 计（中文、emoji
// 各算 1；不能用 UTF-8 字节数）；未设 Required 的空值跳过长度检查；长度错误
// 使用默认本地化文案，失败修正后清错。
func TestFormRulesRuneLengthBoundaries(t *testing.T) {
	val := ui.NewSignal("")
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 220, func() {
		Form([]FormItemConfig{{
			Label: "昵称", Rules: []FormRule{{MinLen: 2, MaxLen: 4}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("昵称输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	submit := func() { formRulesClick(t, tt, "提交") }

	// 可选空值：跳过 MinLen/MaxLen → 通过。
	submit()
	if submits != 1 || failed != 0 || tt.HasText("至少") || tt.HasText("最多") {
		t.Fatalf("空值应跳过可选长度规则: submits=%d failed=%d", submits, failed)
	}

	// 1 个中文字符（3 字节）：MinLen=2 必须失败，证明按 rune 而非字节计。
	val.Set("你")
	tt.Frame()
	submit()
	if submits != 1 || failed != 1 {
		t.Fatalf("单字符提交 submits=%d failed=%d, want 1/1", submits, failed)
	}
	if n := formRulesCountText(tt, "至少 2 个字符"); n != 1 {
		t.Fatalf("MinLen 默认文案出现 %d 次, want 1", n)
	}
	formRulesCheckField(t, tt, "昵称", true, "至少 2 个字符")

	// 2 个中文字符（6 字节）：MinLen 边界通过，并清错。
	val.Set("你好")
	tt.Frame()
	submit()
	if submits != 2 || failed != 1 {
		t.Fatalf("两个中文字符 submits=%d failed=%d, want 2/1", submits, failed)
	}
	if tt.HasText("至少") || tt.HasText("最多") {
		t.Fatal("通过后应清空长度错误")
	}
	formRulesCheckField(t, tt, "昵称", false, "")

	// 3、4 个 rune 均通过；4 个 rune 为 12 字节，证明 MaxLen 不是字节上限。
	for _, v := range []string{"你好吗", "你好吗呀"} {
		val.Set(v)
		tt.Frame()
		submit()
	}
	if submits != 4 || failed != 1 {
		t.Fatalf("3/4 个 rune 应通过: submits=%d failed=%d, want 4/1", submits, failed)
	}

	// 5 个 rune：MaxLen=4 失败。
	val.Set("你好吗呀！")
	tt.Frame()
	submit()
	if submits != 4 || failed != 2 {
		t.Fatalf("5 个 rune submits=%d failed=%d, want 4/2", submits, failed)
	}
	if n := formRulesCountText(tt, "最多 4 个字符"); n != 1 {
		t.Fatalf("MaxLen 默认文案出现 %d 次, want 1", n)
	}
	formRulesCheckField(t, tt, "昵称", true, "最多 4 个字符")

	// 两个 emoji 各算 1 rune（共 8 字节）：通过并清错。
	val.Set("😀😀")
	tt.Frame()
	submit()
	if submits != 5 || failed != 2 {
		t.Fatalf("emoji 两个 rune submits=%d failed=%d, want 5/2", submits, failed)
	}
	if tt.HasText("最多") {
		t.Fatal("通过后应清空 MaxLen 错误")
	}
	formRulesCheckField(t, tt, "昵称", false, "")
}

// TestFormRuleBuiltinSemantics：直接覆盖单条规则的顺序与边界（internal helper
// 的精确断言；UI 路径由上方 / 下方各测试覆盖）。
func TestFormRuleBuiltinSemantics(t *testing.T) {
	def := DefaultLocale()
	min2 := fmt.Sprintf(def.FormMinLenFormat, 2)
	max2 := fmt.Sprintf(def.FormMaxLenFormat, 2)
	cases := []struct {
		name  string
		rule  FormRule
		value string
		want  string
	}{
		{"required-empty-default", FormRule{Required: true}, "", def.FormRequired},
		{"required-space-is-nonempty", FormRule{Required: true}, "   ", ""},
		{"required-custom-message", FormRule{Required: true, Message: "请填写"}, "", "请填写"},
		{"required-before-minlen", FormRule{Required: true, MinLen: 2}, "", def.FormRequired},
		{"required-before-invalid-pattern", FormRule{Required: true, Pattern: "["}, "", def.FormRequired},
		{"optional-empty-skips-minlen", FormRule{MinLen: 2}, "", ""},
		{"minlen-one-rune-below", FormRule{MinLen: 2}, "中", min2},
		{"minlen-two-runes", FormRule{MinLen: 2}, "中文", ""},
		{"maxlen-boundary", FormRule{MaxLen: 2}, "中文", ""},
		{"maxlen-one-over", FormRule{MaxLen: 2}, "中文a", max2},
		{"maxlen-zero-and-negative-unset", FormRule{MinLen: 0, MaxLen: -3}, "中", ""},
		{"emoji-runes-not-bytes", FormRule{MinLen: 4, MaxLen: 4}, "😀😀😀😀", ""},
		{"zero-rule-passes", FormRule{}, "abc", ""},
		{"pattern-match", FormRule{Pattern: `^\d{3}$`}, "123", ""},
		{"pattern-mismatch-default", FormRule{Pattern: `^\d{3}$`}, "12a", def.FormPattern},
		{"pattern-mismatch-custom", FormRule{Pattern: `^\d{3}$`, Message: "请填三位数字"}, "12a", "请填三位数字"},
		{"pattern-valid-empty-optional", FormRule{Pattern: `^\d{3}$`}, "", ""},
		{"pattern-invalid-compile", FormRule{Pattern: "["}, "abc", def.FormPattern},
		{"pattern-invalid-compile-empty-optional", FormRule{Pattern: "["}, "", def.FormPattern},
		{"pattern-invalid-compile-custom", FormRule{Pattern: "[", Message: "规则配置错误"}, "abc", "规则配置错误"},
		{"minlen-before-pattern-mismatch", FormRule{MinLen: 5, Pattern: `^\d+$`}, "abc", fmt.Sprintf(def.FormMinLenFormat, 5)},
		{"pattern-before-validator", FormRule{Pattern: `^\d+$`, Validator: func(string) string { return "验证器错误" }}, "abc", def.FormPattern},
		{"validator-message-wins-over-rule-message", FormRule{
			Message: "兜底文案",
			Validator: func(string) string {
				return "验证码错误"
			},
		}, "000000", "验证码错误"},
		{"validator-gets-raw-untrimmed-value", FormRule{Validator: func(v string) string {
			if v != " a " {
				return "收到未 trim 值"
			}
			return ""
		}}, " a ", ""},
		{"validator-called-on-optional-empty", FormRule{Validator: func(v string) string {
			if v == "" {
				return "空值自定义错"
			}
			return ""
		}}, "", "空值自定义错"},
		{"validator-pass", FormRule{Validator: func(string) string { return "" }}, "x", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := formRuleError(tc.rule, tc.value); got != tc.want {
				t.Fatalf("formRuleError(%+v, %q)=%q, want %q", tc.rule, tc.value, got, tc.want)
			}
		})
	}
	// 多项规则：按切片顺序取第一条失败，不把多条错误叠加进同一个字段。
	rules := []FormRule{{MinLen: 5, Message: "第一条"}, {Pattern: "^x$", Message: "第二条"}}
	if got := formRulesError(rules, "y"); got != "第一条" {
		t.Fatalf("formRulesError 多规则=%q, want 第一条", got)
	}
}

// TestFormRulesInvalidPatternDoesNotPanic：非法 regexp 编译失败按校验失败显示
// 错误（不 panic），即使未设 Required 且值为空也会暴露配置错误；错误阻止提交。
func TestFormRulesInvalidPatternDoesNotPanic(t *testing.T) {
	val := ui.NewSignal("abc")
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 200, func() {
		Form([]FormItemConfig{{
			Label: "编码", Rules: []FormRule{{Pattern: "[", Message: "正则配置错误"}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("编码输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 0 {
		t.Fatalf("非法 Pattern 提交 failed=%d submits=%d, want 1/0", failed, submits)
	}
	if n := formRulesCountText(tt, "正则配置错误"); n != 1 {
		t.Fatalf("非法 Pattern 错误文案出现 %d 次, want 1", n)
	}
	formRulesCheckField(t, tt, "编码", true, "正则配置错误")

	val.Set("")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	if failed != 2 || submits != 0 {
		t.Fatalf("空值 + 非法 Pattern 仍应失败: failed=%d submits=%d, want 2/0", failed, submits)
	}
	if n := formRulesCountText(tt, "正则配置错误"); n != 1 {
		t.Fatalf("空值 + 非法 Pattern 错误文案出现 %d 次, want 1", n)
	}
	formRulesCheckField(t, tt, "编码", true, "正则配置错误")
}

// TestFormRulesLocaleFallbackAndOverride：自定义 Locale 缺省（空串）时新校验
// 默认文案回退 DefaultLocale；显式填写时使用自定义文案；FormRule.Message
// 仍最优先。
func TestFormRulesLocaleFallbackAndOverride(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	def := DefaultLocale()

	SetLocale(&Locale{})
	if got := formRuleError(FormRule{Required: true}, ""); got != def.FormRequired {
		t.Fatalf("空 Locale 的必填回退=%q, want %q", got, def.FormRequired)
	}
	if got := formRuleError(FormRule{Pattern: `^\d+$`}, "abc"); got != def.FormPattern {
		t.Fatalf("空 Locale 的格式回退=%q, want %q", got, def.FormPattern)
	}
	if got, want := formRuleError(FormRule{MinLen: 2}, "a"), fmt.Sprintf(def.FormMinLenFormat, 2); got != want {
		t.Fatalf("空 Locale 的 MinLen 回退=%q, want %q", got, want)
	}
	if got, want := formRuleError(FormRule{MaxLen: 1}, "ab"), fmt.Sprintf(def.FormMaxLenFormat, 1); got != want {
		t.Fatalf("空 Locale 的 MaxLen 回退=%q, want %q", got, want)
	}

	l := DefaultLocale()
	l.FormRequired = "Required"
	l.FormPattern = "Bad format"
	l.FormMinLenFormat = "min %d"
	l.FormMaxLenFormat = "max %d"
	SetLocale(l)
	if got := formRuleError(FormRule{Required: true}, ""); got != "Required" {
		t.Fatalf("自定义必填=%q, want Required", got)
	}
	if got := formRuleError(FormRule{Pattern: `^\d+$`}, "abc"); got != "Bad format" {
		t.Fatalf("自定义格式=%q, want Bad format", got)
	}
	if got := formRuleError(FormRule{MinLen: 2}, "a"); got != "min 2" {
		t.Fatalf("自定义 MinLen=%q, want min 2", got)
	}
	if got := formRuleError(FormRule{MaxLen: 1}, "ab"); got != "max 1" {
		t.Fatalf("自定义 MaxLen=%q, want max 1", got)
	}
	if got := formRuleError(FormRule{Required: true, Message: "显式文案"}, ""); got != "显式文案" {
		t.Fatalf("Message 应覆盖自定义 Locale: %q", got)
	}
}

// TestFormRulesExternalInvalidPriorityAndDynamicSignal：外部 InvalidSignal 与
// 规则错误共存——外部 invalid 为真时优先显示/朗读 InvalidText；信号切回 false
// 后无需重新提交即露出已存的规则错误；规则错误保留到下次提交；外部信号不被
// 提交/成功清错改写；仅 Rules 失败拦截 OnSubmit，外部 invalid 不拦截（B 约定）。
func TestFormRulesExternalInvalidPriorityAndDynamicSignal(t *testing.T) {
	val := ui.NewSignal("ok")
	ext := ui.NewSignal(false)
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 220, func() {
		Form([]FormItemConfig{{
			Label: "用户名", InvalidSignal: ext, InvalidText: "服务端判定已占用", Help: "请输入用户名",
			Rules: []FormRule{{Required: true, Message: "规则必填"}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("用户名输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})

	// 初始：无外部错误、无规则错误，显示 Help。
	formRulesCheckField(t, tt, "用户名", false, "请输入用户名")

	// 规则通过且外部信号 false：正常提交。
	formRulesClick(t, tt, "提交")
	if submits != 1 || failed != 0 {
		t.Fatalf("首次有效提交 submits=%d failed=%d, want 1/0", submits, failed)
	}

	// 外部 InvalidSignal=true 而规则通过：外部 invalid 只影响显示，不拦截提交。
	ext.Set(true)
	tt.Frame()
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")
	if n := formRulesCountText(tt, "服务端判定已占用"); n != 1 {
		t.Fatalf("外部错误文案出现 %d 次, want 1", n)
	}
	formRulesClick(t, tt, "提交")
	if submits != 2 || failed != 0 {
		t.Fatalf("外部 invalid 不应拦截有效规则提交: submits=%d failed=%d, want 2/0", submits, failed)
	}
	if !ext.Get() {
		t.Fatal("提交不应改写外部 InvalidSignal")
	}
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")

	// 规则失败 + 外部 invalid 仍为真：提交被规则拦截，但显示仍是外部文案优先。
	val.Set("")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	if submits != 2 || failed != 1 {
		t.Fatalf("规则失败提交 submits=%d failed=%d, want 2/1", submits, failed)
	}
	if !ext.Get() {
		t.Fatal("规则失败不应改写外部 InvalidSignal")
	}
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")
	if n := formRulesCountText(tt, "服务端判定已占用"); n != 1 {
		t.Fatalf("外部优先级下外部文案出现 %d 次, want 1", n)
	}
	if tt.HasText("规则必填") {
		t.Fatal("外部 invalid 为真时不应显示规则错误文案")
	}

	// 外部信号切回 false（不重新提交）：立刻显示已存的规则错误。
	ext.Set(false)
	tt.Frame()
	formRulesCheckField(t, tt, "用户名", true, "规则必填")
	if n := formRulesCountText(tt, "规则必填"); n != 1 {
		t.Fatalf("切回外部 false 后规则错误出现 %d 次, want 1", n)
	}
	if tt.HasText("服务端判定已占用") {
		t.Fatal("外部 invalid 关闭后应隐藏外部文案")
	}

	// 外部信号再切回 true：外部文案再次优先，规则错误仍保留在后备状态。
	ext.Set(true)
	tt.Frame()
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")
	if tt.HasText("规则必填") {
		t.Fatal("外部 invalid 重新打开后规则错误应让位")
	}

	// 值改好、外部信号 false：未提交前规则错误仍保留（submit-only）。
	val.Set("张三")
	ext.Set(false)
	tt.Frame()
	formRulesCheckField(t, tt, "用户名", true, "规则必填")

	// 再次提交通过：清规则错误、恢复 Help 与有效态；外部信号仍为 false 未被改写。
	formRulesClick(t, tt, "提交")
	if submits != 3 || failed != 1 {
		t.Fatalf("修正后提交 submits=%d failed=%d, want 3/1", submits, failed)
	}
	if ext.Get() {
		t.Fatal("成功提交不应改写外部 InvalidSignal")
	}
	if tt.HasText("规则必填") {
		t.Fatal("成功提交后规则错误应清空")
	}
	formRulesCheckField(t, tt, "用户名", false, "请输入用户名")
}

// TestFormRulesStaticInvalidCoexistsButDoesNotBlock：静态 Invalid=true 与规则
// 错误共存，外部文案始终优先；规则通过时静态 Invalid 不拦截 OnSubmit；规则
// 失败时 OnFinishFailed 仍触发且静态 Invalid 不被清除。
func TestFormRulesStaticInvalidCoexistsButDoesNotBlock(t *testing.T) {
	val := ui.NewSignal("ok")
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 220, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Invalid: true, InvalidText: "静态外部错误", Help: "请输入姓名",
			Rules: []FormRule{{Required: true, Message: "规则必填"}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("姓名输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	// 静态外部错误提交前即显示，并进入子控件 Invalid/Description。
	formRulesCheckField(t, tt, "姓名", true, "静态外部错误")
	if n := formRulesCountText(tt, "静态外部错误"); n != 1 {
		t.Fatalf("静态外部文案出现 %d 次, want 1", n)
	}

	// 规则通过：静态外部 invalid 不拦提交，成功提交也不清除它。
	formRulesClick(t, tt, "提交")
	if submits != 1 || failed != 0 {
		t.Fatalf("静态 invalid + 规则通过 submits=%d failed=%d, want 1/0", submits, failed)
	}
	formRulesCheckField(t, tt, "姓名", true, "静态外部错误")
	if n := formRulesCountText(tt, "静态外部错误"); n != 1 {
		t.Fatalf("成功提交后静态外部文案应保留一次，实际 %d 次", n)
	}

	// 规则失败 + 静态 invalid：触发失败回调，显示仍为外部文案；规则通过值不改变。
	val.Set("")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	if submits != 1 || failed != 1 {
		t.Fatalf("静态 invalid + 规则失败 submits=%d failed=%d, want 1/1", submits, failed)
	}
	formRulesCheckField(t, tt, "姓名", true, "静态外部错误")
	if tt.HasText("规则必填") {
		t.Fatal("静态 invalid 优先时不应显示规则错误")
	}
	if n := formRulesCountText(tt, "静态外部错误"); n != 1 {
		t.Fatalf("规则失败后静态外部文案应保持一次，实际 %d 次", n)
	}
}

// TestFormRulesSubmitPaths：旧式 FormFooter 自动绑定按钮（点击 + 键盘 Enter）
// 与 FormFooterSubmit 显式 submit 两条路径都先校验 Rules，失败不提交、通过才
// 调用 FormOnSubmit；旧式 footer 只有失败回调、没有 OnSubmit 时也应能触发校验。
func TestFormRulesSubmitPaths(t *testing.T) {
	t.Run("LegacyFooterAutoBind", func(t *testing.T) {
		val := ui.NewSignal("")
		submits, failed := 0, 0
		tt := newFormRulesTester(t, 200, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "请输入姓名", Rules: []FormRule{{Required: true}}, Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
		})
		formRulesClick(t, tt, "提交")
		if failed != 1 || submits != 0 {
			t.Fatalf("旧式自动绑定点击失败提交 failed=%d submits=%d, want 1/0", failed, submits)
		}
		if !tt.HasText("必填") {
			t.Fatal("旧式自动绑定提交应显示规则错误")
		}
		// 键盘 Enter 激活同一自动绑定按钮也先走校验。
		if err := tt.Focus("提交"); err != nil {
			t.Fatalf("聚焦提交按钮失败: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if failed != 2 || submits != 0 {
			t.Fatalf("旧式键盘 Enter 失败提交 failed=%d submits=%d, want 2/0", failed, submits)
		}
		val.Set("张三")
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if failed != 2 || submits != 1 {
			t.Fatalf("旧式键盘 Enter 修正提交 failed=%d submits=%d, want 2/1", failed, submits)
		}
		if tt.HasText("必填") {
			t.Fatal("旧式提交成功后规则错误应清空")
		}
		formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	})

	t.Run("FooterSubmitExplicit", func(t *testing.T) {
		val := ui.NewSignal("")
		submits, failed := 0, 0
		tt := newFormRulesTester(t, 200, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "请输入姓名", Rules: []FormRule{{Required: true}}, Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormFooterSubmit(func(submit func()) {
					Button("重置", ButtonFill(FillOutline), ButtonOnClick(func() {
						val.Set("")
					}))
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock(), ButtonOnClick(submit))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
		})
		formRulesClick(t, tt, "提交")
		if failed != 1 || submits != 0 {
			t.Fatalf("显式 submit 失败 failed=%d submits=%d, want 1/0", failed, submits)
		}
		if !tt.HasText("必填") {
			t.Fatal("显式 submit 应显示规则错误")
		}
		// 显式 submit 的按钮键盘 Enter 同样先校验。
		if err := tt.Focus("提交"); err != nil {
			t.Fatalf("聚焦提交按钮失败: %v", err)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if failed != 2 || submits != 0 {
			t.Fatalf("显式 submit 键盘失败 failed=%d submits=%d, want 2/0", failed, submits)
		}
		val.Set("李四")
		tt.Frame()
		formRulesClick(t, tt, "提交")
		if failed != 2 || submits != 1 {
			t.Fatalf("显式 submit 修正提交 failed=%d submits=%d, want 2/1", failed, submits)
		}
		if tt.HasText("必填") {
			t.Fatal("显式 submit 成功后规则错误应清空")
		}
		formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	})

	t.Run("LegacyFooterFailedCallbackOnly", func(t *testing.T) {
		val := ui.NewSignal("")
		failed := 0
		tt := newFormRulesTester(t, 180, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Rules: []FormRule{{Required: true}}, Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}),
				FormOnFinishFailed(func() { failed++ }))
		})
		formRulesClick(t, tt, "提交")
		if failed != 1 {
			t.Fatalf("仅设置 FormOnFinishFailed 时旧式按钮应触发校验，failed=%d want 1", failed)
		}
		if !tt.HasText("必填") {
			t.Fatal("仅失败回调时也应显示规则错误")
		}
		val.Set("王五")
		tt.Frame()
		formRulesClick(t, tt, "提交")
		if failed != 1 || tt.HasText("必填") {
			t.Fatalf("修正提交后 failed=%d（want 1）且应清空错误", failed)
		}
	})
}

// TestFormRulesValueReadsMultipleSignals：一次提交动态读取 Value（每次提交重新
// 调用，可组合多个信号）；多字段测试见 TestFormRulesValidateAllFieldsAndSubmitGate。
func TestFormRulesValueReadsMultipleSignals(t *testing.T) {
	first, second := ui.NewSignal("张"), ui.NewSignal("")
	submits, failed := 0, 0
	tt := newFormRulesTester(t, 200, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Help: "输入完整姓名",
			Rules: []FormRule{{MinLen: 2}},
			Value: func() string { return first.Get() + second.Get() },
			Child: func() { Input(first, InputPlaceholder("姓名输入")) },
		}},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	// “张” 1 rune：失败。
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 0 {
		t.Fatalf("单个信号值提交 failed=%d submits=%d, want 1/0", failed, submits)
	}
	if n := formRulesCountText(tt, "至少 2 个字符"); n != 1 {
		t.Fatalf("组合值错误出现 %d 次, want 1", n)
	}
	// 第二个信号补 “小明” → 组合 “张小明” 3 rune：通过并清错。
	second.Set("小明")
	tt.Frame()
	if tt.HasText("至少 2 个字符") == false {
		t.Fatal("仅改第二信号未提交前，旧规则错误应保留")
	}
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 1 {
		t.Fatalf("第二信号补齐后提交 failed=%d submits=%d, want 1/1", failed, submits)
	}
	if tt.HasText("至少 2 个字符") {
		t.Fatal("组合值通过后应清空错误")
	}
	formRulesCheckField(t, tt, "姓名", false, "输入完整姓名")
	// 反过来只改第一信号为 “李四”（2 rune），第二信号清空：再次通过，证明每次
	// 提交都重新读取两个信号，而不是缓存首次值。
	first.Set("李四")
	second.Set("")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	if failed != 1 || submits != 2 {
		t.Fatalf("改为第一信号两 rune 后提交 failed=%d submits=%d, want 1/2", failed, submits)
	}
}

// TestFormRulesNilValueAndEmptyRules：未设 Value 的含 Rules 项按空串处理——
// Required 失败、可选内置规则跳过、Validator 收到 ""；Rules 为空/nil 的项
// 完全走旧路径（不读 Value、不参与校验、不触发失败回调）。
func TestFormRulesNilValueAndEmptyRules(t *testing.T) {
	t.Run("NilValueTreatedAsEmptyString", func(t *testing.T) {
		submits, failed := 0, 0
		var validateCalls [][]string
		tt := newFormRulesTester(t, 300, func() {
			Form([]FormItemConfig{
				{
					Label: "无取值必填", Help: "未设 Value",
					Rules: []FormRule{{Required: true, Message: "无取值必填失败"}},
					Child: func() { Input(ui.NewSignal("ignored"), InputPlaceholder("必填无取值输入")) },
				},
				{
					Label: "无取值可选", Help: "可选内置规则跳过空串",
					Rules: []FormRule{{MinLen: 3}, {Pattern: `^\d+$`}},
					Child: func() { Input(ui.NewSignal("ignored"), InputPlaceholder("可选无取值输入")) },
				},
				{
					Label: "无取值校验器", Help: "Validator 仍收到空串",
					Rules: []FormRule{{Validator: func(v string) string {
						if v == "" {
							return "校验器收到空串"
						}
						return ""
					}}},
					Child: func() { Input(ui.NewSignal("ignored"), InputPlaceholder("校验器无取值输入")) },
				},
			},
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) {
					validateCalls = append(validateCalls, append([]string(nil), errors...))
				}))
		})
		formRulesClick(t, tt, "提交")
		if failed != 1 || submits != 0 {
			t.Fatalf("未设 Value 提交 failed=%d submits=%d, want 1/0", failed, submits)
		}
		if len(validateCalls) != 1 || !slices.Equal(validateCalls[0], []string{"无取值必填失败", "校验器收到空串"}) {
			t.Fatalf("未设 Value 的失败明细=%v, want 两项按 items 顺序", validateCalls)
		}
		formRulesCheckField(t, tt, "无取值必填", true, "无取值必填失败")
		formRulesCheckField(t, tt, "无取值可选", false, "可选内置规则跳过空串")
		formRulesCheckField(t, tt, "无取值校验器", true, "校验器收到空串")
		if tt.HasText("至少 3 个字符") || tt.HasText("格式不正确") {
			t.Fatal("未设 Value 的可选内置规则应跳过空串，不显示长度/格式错误")
		}
	})

	t.Run("EmptyRulesStayLegacy", func(t *testing.T) {
		val := ui.NewSignal("bad")
		submits, failed, validated := 0, 0, 0
		tt := newFormRulesTester(t, 220, func() {
			Form([]FormItemConfig{
				{Label: "空切片", Rules: []FormRule{}, Value: val.Get, Child: func() {
					Input(ui.NewSignal("v"), InputPlaceholder("空切片输入"))
				}},
				{Label: "nil 切片", Rules: nil, Value: val.Get, Child: func() {
					Input(ui.NewSignal("v"), InputPlaceholder("nil 切片输入"))
				}},
			},
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
		})
		formRulesClick(t, tt, "提交")
		if submits != 1 || failed != 0 || validated != 0 {
			t.Fatalf("空 Rules 旧路径 submits=%d failed=%d validated=%d, want 1/0/0", submits, failed, validated)
		}
		if tt.HasText("必填") || tt.HasText("格式不正确") {
			t.Fatal("空 Rules 不应显示规则错误")
		}
		formRulesCheckField(t, tt, "空切片", false, "")
		formRulesCheckField(t, tt, "nil 切片", false, "")
	})
}

// TestFormRulesNoRulesKeepsLegacyPixels：无 Rules 但有 Value（及空的 Rules 切片）
// 的表单与改动前实现镜像（formExtrasLegacyForm）逐像素一致（初始、外部
// InvalidSignal 切换后、提交后）；提交仍直接调用 FormOnSubmit，不调用
// FormOnFinishFailed / FormOnValidateFailed，外部 invalid 不拦截。
func TestFormRulesNoRulesKeepsLegacyPixels(t *testing.T) {
	type counts struct {
		submits, failed, validated int
	}
	invalid := ui.NewSignal(false)
	items := []FormItemConfig{
		{
			Label: "姓名", Help: "请输入真实姓名", Value: func() string { return "被忽略" },
			Child: func() { Input(ui.NewSignal("张三"), InputPlaceholder("姓名输入")) },
		},
		{
			Label: "手机号", InvalidSignal: invalid, InvalidText: "手机号格式不正确", Help: "请输入手机号",
			Rules: []FormRule{}, Value: func() string { return "" },
			Child: func() { Input(ui.NewSignal("138"), InputPlaceholder("手机号输入")) },
		},
	}
	build := func(legacy bool) (*ui.Tester, *counts) {
		c := &counts{}
		opts := []FormOption{
			FormHeader("注册"),
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { c.submits++ }),
			FormOnFinishFailed(func() { c.failed++ }),
			FormOnValidateFailed(func([]string) { c.validated++ }),
		}
		tt := newFormRulesTester(t, 360, func() {
			if legacy {
				formExtrasLegacyForm(items, opts...)
				return
			}
			Form(items, opts...)
		})
		return tt, c
	}
	got, gotCounts := build(false)
	want, wantCounts := build(true)
	formRulesSameImage(t, got, want, "无 Rules 初始整图应与旧实现一致")
	invalid.Set(true)
	got.Frame()
	want.Frame()
	formRulesSameImage(t, got, want, "无 Rules + InvalidSignal 切换后整图应与旧实现一致")

	// 提交：两边都按旧语义直接提交；新路径不调用失败回调，外部 invalid 不拦截。
	formRulesClick(t, got, "提交")
	formRulesClick(t, want, "提交")
	if gotCounts.submits != 1 || gotCounts.failed != 0 || gotCounts.validated != 0 {
		t.Fatalf("无 Rules 新路径 submits=%d failed=%d validated=%d, want 1/0/0",
			gotCounts.submits, gotCounts.failed, gotCounts.validated)
	}
	if wantCounts.submits != 1 {
		t.Fatalf("旧实现镜像 submits=%d, want 1", wantCounts.submits)
	}
	formRulesSameImage(t, got, want, "无 Rules 提交后整图应与旧实现一致")
	if !invalid.Get() {
		t.Fatal("无 Rules 提交不应改写外部 InvalidSignal")
	}
}

package antmobile

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// FormItemConfig.Dependencies / DependValidate 的同步跨字段校验测试。
// 语义约定（见 form.go godoc）：
//   - 字段键仍是 Label；Dependencies 每个 key 匹配 items 中首个同 Label 项，
//     缺失 Label / 命中项 Value nil → ""；deps 是本次调用的独立新 map，包含
//     全部依赖 key（重复 key 只读取一次）；
//   - 先评估 Rules（首条失败即唯一文案，失败时不再读依赖、不调用
//     DependValidate），通过后才调 DependValidate；非空返回即失败；
//   - DependValidate 非 nil 即参与规则校验（无 Rules 也走 hasRules/错误信号/
//     FormFooter/FormInstance 全路径），nil 时完全旧行为；
//   - 只在提交/显式校验同步触发，不实时，依赖值变化不自动重校验；无依赖
//     旧项 Value 调用次数不变，有依赖项在 Rules 通过后按 items 顺序读取每个
//     唯一依赖 label 的首项当前 Value()（自身依赖会再读一次自身）；
//   - 每次用户回调前后检查绑定 still，失效/重绑即中止；Res/提交/ValidateFields/
//     ValidateField/ResetFields 的序号与错误快照模型不变。

// TestFormDependenciesPassFailAndEmptyMap：无 Rules 的 DependValidate 项也
// 参与校验：依赖值一致通过、不一致失败并写回错误槽/UI/Invalid/Description；
// deps 每次是独立非 nil map；DependValidate 收到本项当前 value。无依赖的空
// Dependencies 传入非 nil 空 map；不依赖的项保持旧 Value 调用次数。
func TestFormDependenciesPassFailAndEmptyMap(t *testing.T) {
	pw, confirm := ui.NewSignal("secret"), ui.NewSignal("secret")
	pwCalls, confirmCalls, depCalls := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 280, func() {
		Form([]FormItemConfig{
			{
				Label: "密码", Help: "请输入密码",
				Value: func() string { pwCalls++; return pw.Get() },
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认密码", Help: "请再次输入密码",
				Value:        func() string { confirmCalls++; return confirm.Get() },
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					if deps == nil {
						return "deps 不应为 nil"
					}
					if value != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				},
				Child: func() { Input(confirm, InputPlaceholder("确认密码输入")) },
			},
		}, FormController(inst))
	})
	// 初始：未校验不调用任何 Value；错误快照长度恒为 items 数。
	if pwCalls != 0 || confirmCalls != 0 || depCalls != 0 {
		t.Fatalf("初始不应调用 Value/DependValidate: pw=%d confirm=%d dep=%d", pwCalls, confirmCalls, depCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("初始错误快照=%v, want [\"\" \"\"]", errs)
	}
	formRulesCheckField(t, tt, "密码", false, "请输入密码")
	formRulesCheckField(t, tt, "确认密码", false, "请再次输入密码")

	// 通过：确认项自身 Value + 依赖当前值各读取一次；无 Rules 的依赖项自身
	// 不被评估但被依赖读取。
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("一致时 ValidateFields()=%v, want nil", got)
	}
	tt.Frame()
	if pwCalls != 1 || confirmCalls != 1 || depCalls != 1 {
		t.Fatalf("通过评估调用次数 pw=%d confirm=%d dep=%d, want 1/1/1", pwCalls, confirmCalls, depCalls)
	}
	formRulesCheckField(t, tt, "密码", false, "请输入密码")
	formRulesCheckField(t, tt, "确认密码", false, "请再次输入密码")

	// 失败：DependValidate 文案成为唯一错误并驱动 UI/Invalid/Description。
	confirm.Set("other")
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"两次密码不一致"}) {
		t.Fatalf("不一致时 ValidateFields()=%v, want [两次密码不一致]", got)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("两次密码不一致") || formRulesCountText(tt, "两次密码不一致") != 1 {
		t.Fatalf("依赖错误应只显示一次: texts=%q", tt.Texts())
	}
	formRulesCheckField(t, tt, "密码", false, "请输入密码")
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("GetFieldError(0)=%q, want 空", got)
	}
	if got := inst.GetFieldError(1); got != "两次密码不一致" {
		t.Fatalf("GetFieldError(1)=%q, want 两次密码不一致", got)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "两次密码不一致"}) {
		t.Fatalf("失败后错误快照=%v, want [\"\" 两次密码不一致]", errs)
	}
	if pwCalls != 2 || confirmCalls != 2 || depCalls != 2 {
		t.Fatalf("失败评估调用次数 pw=%d confirm=%d dep=%d, want 2/2/2", pwCalls, confirmCalls, depCalls)
	}

	// 修正依赖后再次显式校验：清空错误，恢复 Help。
	confirm.Set("secret")
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", got)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("两次密码不一致") {
		t.Fatal("通过后依赖错误应清除")
	}
	formRulesCheckField(t, tt, "确认密码", false, "请再次输入密码")
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("修正后错误快照=%v, want 全空", errs)
	}
	if pwCalls != 3 || confirmCalls != 3 || depCalls != 3 {
		t.Fatalf("三次评估调用次数 pw=%d confirm=%d dep=%d, want 3/3/3", pwCalls, confirmCalls, depCalls)
	}

	t.Run("empty-dependencies-pass-non-nil-map", func(t *testing.T) {
		inst := NewFormInstance()
		var gotValue string
		var gotLen int
		var nonNil bool
		tt := newFormRulesTester(t, 180, func() {
			Form([]FormItemConfig{{
				Label: "无依赖", Help: "无依赖帮助",
				Value: func() string { return "only" },
				DependValidate: func(value string, deps map[string]string) string {
					gotValue, gotLen, nonNil = value, len(deps), deps != nil
					if value != "only" {
						return "自身值错误"
					}
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("无依赖输入")) },
			}}, FormController(inst))
		})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("空 Dependencies 应通过，got %v（value=%q len=%d nonNil=%v）", got, gotValue, gotLen, nonNil)
		}
		if gotValue != "only" || gotLen != 0 || !nonNil {
			t.Fatalf("空 Dependencies 应传非 nil 空 map 和当前 value: value=%q depsLen=%d nonNil=%v", gotValue, gotLen, nonNil)
		}
		formRulesCheckField(t, tt, "无依赖", false, "无依赖帮助")
	})
}

// TestFormDependenciesRulesPriority：Rules 失败时以 Rules 首条文案为唯一错误，
// 不读取依赖 Value、不调用 DependValidate；Rules 通过后才调 DependValidate，
// 并收到与 Rules 相同的本次自身 value；DependValidate 失败覆盖规则通过态；
// 后续通过清错。依赖项在 Rules 失败阶段的 Value 调用次数为零。
func TestFormDependenciesRulesPriority(t *testing.T) {
	pw := ui.NewSignal("pw")
	confirm := ui.NewSignal("")
	var ownCalls, pwCalls, depCalls int
	var seenValue, seenDepsPw string
	depFail := true
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{
			{
				Label: "密码", Help: "密码帮助",
				Value: func() string { pwCalls++; return pw.Get() },
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认", Help: "确认帮助",
				Value:        func() string { ownCalls++; return confirm.Get() },
				Rules:        []FormRule{{Required: true, Message: "确认必填"}},
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					seenValue, seenDepsPw = value, deps["密码"]
					if depFail {
						return "确认依赖失败"
					}
					return ""
				},
				Child: func() { Input(confirm, InputPlaceholder("确认输入")) },
			},
		}, FormController(inst))
	})

	// confirm 为空：Required 先失败；不读依赖、不调 DependValidate。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"确认必填"}) {
		t.Fatalf("Rules 失败时 ValidateFields()=%v, want [确认必填]", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认", true, "确认必填")
	if ownCalls != 1 || depCalls != 0 || pwCalls != 0 {
		t.Fatalf("Rules 失败阶段调用次数 own=%d dep=%d pw=%d, want 1/0/0", ownCalls, depCalls, pwCalls)
	}
	if !tt.HasText("确认必填") || tt.HasText("确认依赖失败") {
		t.Fatalf("Rules 失败时不应显示/调用 DependValidate 文案: texts=%q", tt.Texts())
	}

	// confirm 非空：Rules 通过，读取依赖并调用 DependValidate；value 与 Rules
	// 使用的是同一次自身读取（ownCalls 仍只 +1）。
	confirm.Set("pw")
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"确认依赖失败"}) {
		t.Fatalf("Rules 通过后 DependValidate 失败应返回其文案: %v", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认", true, "确认依赖失败")
	if ownCalls != 2 || depCalls != 1 || pwCalls != 1 {
		t.Fatalf("Rules 通过后调用次数 own=%d dep=%d pw=%d, want 2/1/1", ownCalls, depCalls, pwCalls)
	}
	if seenValue != "pw" || seenDepsPw != "pw" {
		t.Fatalf("DependValidate 应收到本次 value 与 deps: value=%q deps[密码]=%q", seenValue, seenDepsPw)
	}

	// DependValidate 通过：清错并恢复 Help。
	depFail = false
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("DependValidate 通过时 ValidateFields()=%v, want nil", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认", false, "确认帮助")
	if ownCalls != 3 || depCalls != 2 || pwCalls != 2 {
		t.Fatalf("通过时调用次数 own=%d dep=%d pw=%d, want 3/2/2", ownCalls, depCalls, pwCalls)
	}
}

// TestFormDependenciesMissingEmptyNilAndMapIsolation：缺失 Label、Value nil、
// 空串依赖都在 deps 中有对应 key 且值为 ""；已有依赖读取当前值；deps 是本次
// 独立 map（DependValidate 改写不会污染后续项/后续调用），重复 key 只读取一次。
func TestFormDependenciesMissingEmptyNilAndMapIsolation(t *testing.T) {
	pw := ui.NewSignal("abc")
	var pwCalls, emptyCalls, depCalls, otherCalls int
	var confirmLen int
	var missingOK, nilOK, emptyOK, pwOK bool
	var otherLen int
	var otherPw string
	var otherHasExtra, otherOK bool
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "空值项", Help: "空值项帮助",
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("空值输入")) },
			},
			{
				Label: "空串项", Help: "空串项帮助",
				Value: func() string { emptyCalls++; return "" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("空串输入")) },
			},
			{
				Label: "密码", Help: "密码帮助",
				Value: func() string { pwCalls++; return pw.Get() },
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认", Help: "确认帮助",
				Dependencies: []string{"不存在", "空值项", "空串项", "密码", "密码"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					confirmLen = len(deps)
					v1, ok1 := deps["不存在"]
					v2, ok2 := deps["空值项"]
					v3, ok3 := deps["空串项"]
					v4, ok4 := deps["密码"]
					missingOK = ok1 && v1 == ""
					nilOK = ok2 && v2 == ""
					emptyOK = ok3 && v3 == ""
					pwOK = ok4 && v4 == "abc"
					// 改写本次 map：不得影响其它项。
					deps["密码"] = "污染"
					deps["额外"] = "污染"
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("确认输入")) },
			},
			{
				Label: "另一依赖", Help: "另一依赖帮助",
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					otherCalls++
					otherLen = len(deps)
					v, ok := deps["密码"]
					otherPw = v
					_, otherHasExtra = deps["额外"]
					otherOK = ok && v == "abc" && otherLen == 1 && !otherHasExtra
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("另一依赖输入")) },
			},
		}, FormController(inst))
	})
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("缺失/空/nil 依赖应按下标 key 传空串并通过: got=%v", got)
	}
	if depCalls != 1 || otherCalls != 1 {
		t.Fatalf("DependValidate 调用次数 dep=%d other=%d, want 1/1", depCalls, otherCalls)
	}
	if confirmLen != 4 || !missingOK || !nilOK || !emptyOK || !pwOK {
		t.Fatalf("确认项 deps 异常: len=%d missingOK=%v nilOK=%v emptyOK=%v pwOK=%v", confirmLen, missingOK, nilOK, emptyOK, pwOK)
	}
	if otherLen != 1 || otherPw != "abc" || !otherOK || otherHasExtra {
		t.Fatalf("后续项应收到独立 deps map: len=%d pw=%q ok=%v extra=%v", otherLen, otherPw, otherOK, otherHasExtra)
	}
	if pwCalls != 2 {
		t.Fatalf("密码被两个项依赖应各读一次，pwCalls=%d want 2", pwCalls)
	}
	if emptyCalls != 1 {
		t.Fatalf("空串项应被依赖读取一次，emptyCalls=%d want 1", emptyCalls)
	}
	// 无 Rules/DependValidate 的依赖项自身不被评估；其 UI 保持 Help。
	formRulesCheckField(t, tt, "空值项", false, "空值项帮助")
	formRulesCheckField(t, tt, "空串项", false, "空串项帮助")
	formRulesCheckField(t, tt, "密码", false, "密码帮助")
	formRulesCheckField(t, tt, "确认", false, "确认帮助")
	formRulesCheckField(t, tt, "另一依赖", false, "另一依赖帮助")
}

// TestFormDependenciesDuplicateLabelFirstMatch：Dependencies 的 key 命中 items
// 中首个同 Label 项（重复 Label 时只读首项 Value；首项 Value nil 时仍取首项
// 的空值，不落到后一项）；ValidateFields 与 ValidateField 单字段路径一致。
func TestFormDependenciesDuplicateLabelFirstMatch(t *testing.T) {
	t.Run("first-nonempty-wins", func(t *testing.T) {
		var firstCalls, secondCalls, depCalls int
		var seen string
		inst := NewFormInstance()
		tt := newFormRulesTester(t, 280, func() {
			Form([]FormItemConfig{
				{
					Label: "代码", Value: func() string { firstCalls++; return "first" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("代码输入一")) },
				},
				{
					Label: "代码", Value: func() string { secondCalls++; return "second" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("代码输入二")) },
				},
				{
					Label: "确认", Dependencies: []string{"代码"},
					DependValidate: func(value string, deps map[string]string) string {
						depCalls++
						seen = deps["代码"]
						if seen != "first" {
							return "重复 Label 应取首项"
						}
						return ""
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("确认输入")) },
				},
			}, FormController(inst))
		})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("重复 Label 首项应被采用: got=%v seen=%q", got, seen)
		}
		if firstCalls != 1 || secondCalls != 0 || depCalls != 1 || seen != "first" {
			t.Fatalf("ValidateFields 调用异常: first=%d second=%d dep=%d seen=%q", firstCalls, secondCalls, depCalls, seen)
		}
		if got := inst.ValidateField(2); got != "" {
			t.Fatalf("ValidateField(2)=%q, want 空", got)
		}
		if firstCalls != 2 || secondCalls != 0 || depCalls != 2 || seen != "first" {
			t.Fatalf("ValidateField 调用异常: first=%d second=%d dep=%d seen=%q", firstCalls, secondCalls, depCalls, seen)
		}
		formRulesCheckField(t, tt, "确认", false, "")
	})

	t.Run("first-nil-still-wins", func(t *testing.T) {
		var secondCalls, depCalls int
		var seen string
		var seenOK bool
		inst := NewFormInstance()
		tt := newFormRulesTester(t, 240, func() {
			Form([]FormItemConfig{
				{Label: "重复", Child: func() { Input(ui.NewSignal(""), InputPlaceholder("重复输入一")) }},
				{
					Label: "重复", Value: func() string { secondCalls++; return "later" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("重复输入二")) },
				},
				{
					Label: "依赖重复", Dependencies: []string{"重复"},
					DependValidate: func(value string, deps map[string]string) string {
						depCalls++
						seen, seenOK = deps["重复"]
						if seen != "" {
							return "首项 Value nil 时依赖应为空串"
						}
						return ""
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("依赖重复输入")) },
				},
			}, FormController(inst))
		})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("首项 Value nil 时依赖应为空串: got=%v seen=%q seenOK=%v", got, seen, seenOK)
		}
		if secondCalls != 0 || depCalls != 1 || seen != "" || !seenOK {
			t.Fatalf("首项 nil 不应读第二项: second=%d dep=%d seen=%q seenOK=%v", secondCalls, depCalls, seen, seenOK)
		}
		if got := inst.ValidateField(2); got != "" {
			t.Fatalf("ValidateField(2)=%q, want 空", got)
		}
		if secondCalls != 0 || depCalls != 2 || seen != "" {
			t.Fatalf("ValidateField 首项 nil 不应读第二项: second=%d dep=%d seen=%q", secondCalls, depCalls, seen)
		}
		formRulesCheckField(t, tt, "依赖重复", false, "")
	})
}

// TestFormDependenciesSelfReference：Dependencies 含自身 Label 不递归校验，
// 只读值；唯一 Label 的自身依赖规则通过时自身 Value 被读两次（本项一次 +
// 依赖扫描一次），deps[自身] 与 value 一致。重复 Label 时所有依赖（含自身
// 同名依赖）统一取 items 首个匹配项：第二项依赖自身 Label 时 value=第二项、
// deps[Label]=首项值，不重读第二项；Rules 失败时 DependValidate 不调用且依赖不读。
func TestFormDependenciesSelfReference(t *testing.T) {
	t.Run("pass-reads-own-value-twice", func(t *testing.T) {
		sig := ui.NewSignal("self")
		var valueCalls, depCalls int
		var seenValue, seenDep string
		inst := NewFormInstance()
		tt := newFormRulesTester(t, 200, func() {
			Form([]FormItemConfig{{
				Label: "自身", Help: "自身帮助",
				Value:        func() string { valueCalls++; return sig.Get() },
				Dependencies: []string{"自身"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					seenValue, seenDep = value, deps["自身"]
					if value != deps["自身"] || value == "" {
						return "自身依赖值错误"
					}
					return ""
				},
				Child: func() { Input(sig, InputPlaceholder("自身输入")) },
			}}, FormController(inst))
		})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("自身依赖应通过: got=%v value=%q dep=%q", got, seenValue, seenDep)
		}
		if valueCalls != 2 || depCalls != 1 || seenValue != "self" || seenDep != "self" {
			t.Fatalf("自身依赖调用异常: valueCalls=%d dep=%d value=%q dep=%q", valueCalls, depCalls, seenValue, seenDep)
		}
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("ValidateField(0)=%q, want 空", got)
		}
		if valueCalls != 4 || depCalls != 2 {
			t.Fatalf("ValidateField 后调用次数 value=%d dep=%d, want 4/2", valueCalls, depCalls)
		}
		sig.Set("changed")
		tt.Frame()
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("改变值后自身依赖仍应通过: got=%v value=%q dep=%q", got, seenValue, seenDep)
		}
		if valueCalls != 6 || depCalls != 3 || seenValue != "changed" || seenDep != "changed" {
			t.Fatalf("改变值后自身依赖调用异常: valueCalls=%d dep=%d value=%q dep=%q", valueCalls, depCalls, seenValue, seenDep)
		}
		formRulesCheckField(t, tt, "自身", false, "自身帮助")
	})

	t.Run("rules-fail-skips-dependency-read", func(t *testing.T) {
		sig := ui.NewSignal("")
		var valueCalls, depCalls int
		inst := NewFormInstance()
		tt := newFormRulesTester(t, 200, func() {
			Form([]FormItemConfig{{
				Label: "自身", Help: "自身帮助",
				Value:        func() string { valueCalls++; return sig.Get() },
				Rules:        []FormRule{{Required: true, Message: "自身必填"}},
				Dependencies: []string{"自身"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					if deps["自身"] != value {
						return "自身依赖值错误"
					}
					return ""
				},
				Child: func() { Input(sig, InputPlaceholder("自身输入")) },
			}}, FormController(inst))
		})
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"自身必填"}) {
			t.Fatalf("Rules 失败应优先: got=%v", got)
		}
		if valueCalls != 1 || depCalls != 0 {
			t.Fatalf("Rules 失败时不应读依赖: valueCalls=%d depCalls=%d, want 1/0", valueCalls, depCalls)
		}
		tt.Frame()
		formRulesCheckField(t, tt, "自身", true, "自身必填")
		sig.Set("x")
		tt.Frame()
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("Rules 通过且依赖一致: got=%v", got)
		}
		if valueCalls != 3 || depCalls != 1 {
			t.Fatalf("Rules 通过后自身读两次: valueCalls=%d depCalls=%d, want 3/1", valueCalls, depCalls)
		}
		formRulesCheckField(t, tt, "自身", false, "自身帮助")
	})

	t.Run("DuplicateLabelSelfDependency", func(t *testing.T) {
		var firstCalls, secondCalls, firstDepCalls, depCalls int
		var seenValue, seenDep string
		var seenKey bool
		inst := NewFormInstance()
		tt := newFormRulesTester(t, 260, func() {
			Form([]FormItemConfig{
				{
					Label: "A", Help: "A 帮助",
					Value: func() string { firstCalls++; return "first" },
					DependValidate: func(value string, deps map[string]string) string {
						firstDepCalls++
						return ""
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("A 输入一")) },
				},
				{
					Label: "A", Help: "A 帮助",
					Value:        func() string { secondCalls++; return "second" },
					Dependencies: []string{"A"},
					DependValidate: func(value string, deps map[string]string) string {
						depCalls++
						seenValue = value
						seenDep, seenKey = deps["A"]
						if value != "second" || seenValue != "second" || seenDep != "first" || !seenKey {
							return "重复 Label 自身依赖应取首项"
						}
						return ""
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("A 输入二")) },
				},
			}, FormController(inst))
		})

		// 只校验第二项：自身 value 为 second，依赖扫描统一取首个 Label 匹配项
		// A（first）；不调用首项 DependValidate、不重读第二项（不递归）。
		if got := inst.ValidateField(1); got != "" {
			t.Fatalf("ValidateField(1)=%q, want 空（value=%q deps[A]=%q）", got, seenValue, seenDep)
		}
		if seenValue != "second" || seenDep != "first" || !seenKey {
			t.Fatalf("重复 Label 第二项自身依赖应取首项: value=%q deps[A]=%q keyOK=%v", seenValue, seenDep, seenKey)
		}
		if firstCalls != 1 || secondCalls != 1 || firstDepCalls != 0 || depCalls != 1 {
			t.Fatalf("ValidateField(1) 读取次数异常: first=%d second=%d firstDep=%d dep=%d, want 1/1/0/1",
				firstCalls, secondCalls, firstDepCalls, depCalls)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
			t.Fatalf("ValidateField(1) 后快照=%v, want 全空", errs)
		}

		// 全表单校验：首项与第二项各自评估一次；第二项的依赖扫描仍只读首项
		// Value()，不递归调用首项 DependValidate；首项 DependValidate 只由首项
		// 自己的评估调用一次。
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("ValidateFields()=%v, want nil（value=%q deps[A]=%q）", got, seenValue, seenDep)
		}
		if seenValue != "second" || seenDep != "first" || !seenKey {
			t.Fatalf("全表单校验后自身依赖仍应取首项: value=%q deps[A]=%q keyOK=%v", seenValue, seenDep, seenKey)
		}
		if firstCalls != 3 || secondCalls != 2 || firstDepCalls != 1 || depCalls != 2 {
			t.Fatalf("ValidateFields 读取次数异常: first=%d second=%d firstDep=%d dep=%d, want 3/2/1/2",
				firstCalls, secondCalls, firstDepCalls, depCalls)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
			t.Fatalf("ValidateFields 后快照=%v, want 全空", errs)
		}
		tt.Frame()
		formRulesCheckField(t, tt, "A", false, "A 帮助")
	})
}

// TestFormDependenciesNilDependValidateLegacy：Dependencies 非空但
// DependValidate==nil 时整项仍是旧无规则项：不分配错误信号、不调任何 Value、
// FormFooter 直接 OnSubmit、ValidateFields/ValidateField 为空操作；默认整图
// 与未传 Dependencies 完全一致。
func TestFormDependenciesNilDependValidateLegacy(t *testing.T) {
	pw, confirm := ui.NewSignal("a"), ui.NewSignal("b")
	var pwCalls, confirmCalls int
	inst := NewFormInstance()
	submits, failed, validated := 0, 0, 0
	var msgs []string
	makeItems := func(withDeps bool) []FormItemConfig {
		item1 := FormItemConfig{
			Label: "确认", Help: "确认帮助",
			Value: func() string { confirmCalls++; return confirm.Get() },
			Child: func() { Input(confirm, InputPlaceholder("确认输入")) },
		}
		if withDeps {
			item1.Dependencies = []string{"密码"}
		}
		return []FormItemConfig{
			{
				Label: "密码", Help: "密码帮助",
				Value: func() string { pwCalls++; return pw.Get() },
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			item1,
		}
	}
	base := newFormRulesTester(t, 240, func() {
		Form(makeItems(false), FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }))
	})
	tt := newFormRulesTester(t, 240, func() {
		Form(makeItems(true),
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errs []string) { validated++; msgs = append([]string(nil), errs...) }))
	})
	formRulesSameImage(t, tt, base, "Dependencies 非空但 DependValidate=nil 应与未传整图一致")

	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("初始错误快照=%v, want [\"\" \"\"]", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("无参与校验项时 ValidateFields()=%v, want nil", got)
	}
	if got := inst.ValidateField(1); got != "" {
		t.Fatalf("无参与校验项时 ValidateField(1)=%q, want 空", got)
	}
	formRulesClick(t, tt, "提交")
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 0 || validated != 0 || len(msgs) != 0 {
		t.Fatalf("旧式提交应直接成功且不调失败回调: submits=%d failed=%d validated=%d msgs=%v",
			submits, failed, validated, msgs)
	}
	if pwCalls != 0 || confirmCalls != 0 {
		t.Fatalf("Dependencies 且 DependValidate=nil 不应调用任何 Value: pw=%d confirm=%d", pwCalls, confirmCalls)
	}
	if tt.HasText("确认帮助") == false {
		t.Fatal("旧路径 Help 应保持显示")
	}
	// 控制器 Submit 也按旧路径直接成功，不额外读 Value。
	inst.Submit()
	if submits != 2 || failed != 0 || validated != 0 || pwCalls != 0 || confirmCalls != 0 {
		t.Fatalf("旧路径 FormInstance.Submit 异常: submits=%d failed=%d validated=%d pw=%d confirm=%d",
			submits, failed, validated, pwCalls, confirmCalls)
	}
}

// TestFormDependenciesValueCallCounts：精确锁定 Value 调用顺序/次数——无
// DependValidate 的旧项按旧次数；有 Dependencies 的项在 Rules 通过后按 items
// 顺序读取依赖（不是 Dependencies 顺序）；无 Rules/DependValidate 的项自身不
// 读取；Dependencies 有值但 DependValidate=nil 的项零额外读取。输出读取顺序
// 为 [本项自身, 依赖按 items 顺序...]。
func TestFormDependenciesValueCallCounts(t *testing.T) {
	a, b, c := ui.NewSignal("a"), ui.NewSignal("b"), ui.NewSignal("c")
	var aCalls, bCalls, cCalls, eCalls, depCalls int
	var readOrder []string
	var seenA, seenB string
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: func() string { aCalls++; readOrder = append(readOrder, "甲"); return a.Get() },
				Child: func() { Input(a, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Value: func() string { bCalls++; readOrder = append(readOrder, "乙"); return b.Get() },
				Child: func() { Input(b, InputPlaceholder("乙输入")) },
			},
			{
				Label: "丙", Help: "丙帮助",
				Value:        func() string { cCalls++; readOrder = append(readOrder, "丙"); return c.Get() },
				Dependencies: []string{"乙", "甲"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					seenA, seenB = deps["甲"], deps["乙"]
					return ""
				},
				Child: func() { Input(c, InputPlaceholder("丙输入")) },
			},
			{
				Label: "丁", Help: "丁帮助",
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丁输入")) },
			},
			{
				Label: "戊", Help: "戊帮助",
				Value:        func() string { eCalls++; return "e" },
				Dependencies: []string{"甲"},
				Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("戊输入")) },
			},
		}, FormController(inst))
	})
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("计数用例应通过: got=%v", got)
	}
	// 甲（本项）→ 丙（本项）→ 依赖按 items 顺序 甲,乙；乙/丁/戊自身不评估。
	wantOrder := []string{"甲", "丙", "甲", "乙"}
	if !slices.Equal(readOrder, wantOrder) {
		t.Fatalf("Value 读取顺序=%v, want %v", readOrder, wantOrder)
	}
	if aCalls != 2 || bCalls != 1 || cCalls != 1 || eCalls != 0 || depCalls != 1 {
		t.Fatalf("Value 调用次数 a=%d b=%d c=%d e=%d dep=%d, want 2/1/1/0/1",
			aCalls, bCalls, cCalls, eCalls, depCalls)
	}
	if seenA != "a" || seenB != "b" {
		t.Fatalf("deps 值错误: 甲=%q 乙=%q", seenA, seenB)
	}
	formRulesCheckField(t, tt, "甲", false, "甲帮助")
	formRulesCheckField(t, tt, "丙", false, "丙帮助")

	t.Run("legacy-no-dependencies-counts", func(t *testing.T) {
		inst := NewFormInstance()
		aSig := ui.NewSignal("a")
		var ruleCalls, plainCalls int
		tt := newFormRulesTester(t, 200, func() {
			Form([]FormItemConfig{
				{
					Label: "规则项", Help: "规则项帮助",
					Rules: []FormRule{{Required: true, Message: "规则项必填"}},
					Value: func() string { ruleCalls++; return aSig.Get() },
					Child: func() { Input(aSig, InputPlaceholder("规则项输入")) },
				},
				{
					Label: "无规则项", Help: "无规则项帮助",
					Value: func() string { plainCalls++; return "x" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("无规则项输入")) },
				},
			}, FormController(inst))
		})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("旧无依赖表单 ValidateFields=%v, want nil", got)
		}
		if ruleCalls != 1 || plainCalls != 0 {
			t.Fatalf("旧无依赖 Value 调用次数 rule=%d plain=%d, want 1/0", ruleCalls, plainCalls)
		}
		formRulesCheckField(t, tt, "规则项", false, "规则项帮助")
		formRulesCheckField(t, tt, "无规则项", false, "无规则项帮助")
	})
}

// TestFormDependenciesNoShortCircuitAndSnapshot：前面的项 Rules 失败不短路
// 其余项的 DependValidate/Rules 评估；失败文案按 items 顺序全部返回并写入
// 错误快照/各字段 UI；修正部分项后只清对应错误，全部通过后快照清空恢复 Help。
func TestFormDependenciesNoShortCircuitAndSnapshot(t *testing.T) {
	a, csig := ui.NewSignal(""), ui.NewSignal("")
	var bCalls, dCalls, dDepCalls int
	var dSeenA string
	bFail := true
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: a.Get,
				Child: func() { Input(a, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Value:        func() string { bCalls++; return "乙值" },
				Dependencies: []string{"甲"},
				DependValidate: func(value string, deps map[string]string) string {
					if bFail {
						return "乙依赖失败"
					}
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			},
			{
				Label: "丙", Help: "丙帮助",
				Rules: []FormRule{{Required: true, Message: "丙必填"}},
				Value: csig.Get,
				Child: func() { Input(csig, InputPlaceholder("丙输入")) },
			},
			{
				Label: "丁", Help: "丁帮助",
				Value:        func() string { dCalls++; return "丁值" },
				Dependencies: []string{"甲"},
				DependValidate: func(value string, deps map[string]string) string {
					dDepCalls++
					dSeenA = deps["甲"]
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丁输入")) },
			},
		}, FormController(inst))
	})
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"甲必填", "乙依赖失败", "丙必填"}) {
		t.Fatalf("ValidateFields=%v, want [甲必填 乙依赖失败 丙必填]", got)
	}
	tt.Frame()
	tt.Frame()
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲必填", "乙依赖失败", "丙必填", ""}) {
		t.Fatalf("错误快照=%v, want [甲必填 乙依赖失败 丙必填 \"\"]", errs)
	}
	for i, want := range []string{"甲必填", "乙依赖失败", "丙必填"} {
		if got := inst.GetFieldError(i); got != want {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, got, want)
		}
	}
	if got := inst.GetFieldError(3); got != "" {
		t.Fatalf("GetFieldError(3)=%q, want 空", got)
	}
	for label, text := range map[string]string{"甲": "甲必填", "乙": "乙依赖失败", "丙": "丙必填"} {
		if formRulesCountText(tt, text) != 1 {
			t.Fatalf("错误 %q 应只显示一次: texts=%q", text, tt.Texts())
		}
		formRulesCheckField(t, tt, label, true, text)
	}
	formRulesCheckField(t, tt, "丁", false, "丁帮助")
	if bCalls != 1 || dCalls != 1 || dDepCalls != 1 || dSeenA != "" {
		t.Fatalf("不短路评估调用异常: b=%d d=%d dDep=%d seenA=%q", bCalls, dCalls, dDepCalls, dSeenA)
	}

	// 只修正甲/丙：乙的依赖仍失败；其余两项清错恢复 Help，丁的依赖收到新值。
	a.Set("a")
	csig.Set("c")
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙依赖失败"}) {
		t.Fatalf("部分修正后 ValidateFields=%v, want [乙依赖失败]", got)
	}
	tt.Frame()
	tt.Frame()
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "乙依赖失败", "", ""}) {
		t.Fatalf("部分修正后快照=%v", errs)
	}
	formRulesCheckField(t, tt, "甲", false, "甲帮助")
	formRulesCheckField(t, tt, "乙", true, "乙依赖失败")
	formRulesCheckField(t, tt, "丙", false, "丙帮助")
	formRulesCheckField(t, tt, "丁", false, "丁帮助")
	if dSeenA != "a" {
		t.Fatalf("部分修正后丁应读到新依赖甲=%q, want a", dSeenA)
	}

	// 乙依赖通过：全部清错。
	bFail = false
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("全部通过时 ValidateFields=%v, want nil", got)
	}
	tt.Frame()
	tt.Frame()
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "", "", ""}) {
		t.Fatalf("全部通过后快照=%v, want 全空", errs)
	}
	if tt.HasText("甲必填") || tt.HasText("乙依赖失败") || tt.HasText("丙必填") {
		t.Fatalf("全部通过后错误文案应清除: texts=%q", tt.Texts())
	}
	for label, help := range map[string]string{"甲": "甲帮助", "乙": "乙帮助", "丙": "丙帮助", "丁": "丁帮助"} {
		formRulesCheckField(t, tt, label, false, help)
	}
}

// TestFormDependenciesValidateFieldSingle：ValidateField(index) 只评估该项并
// 读取其 Dependencies 当前值（不评估依赖项自身/其它项），只写该项错误快照；
// DependValidate-only 项也支持单字段校验；无校验项直接返回 "" 且不读 Value。
func TestFormDependenciesValidateFieldSingle(t *testing.T) {
	a := ui.NewSignal("")
	var aCalls, bCalls, depCalls, cOwnCalls, cDepCalls, dCalls int
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 340, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: func() string { aCalls++; return a.Get() },
				Child: func() { Input(a, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Value:        func() string { bCalls++; return "乙值" },
				Dependencies: []string{"甲"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					if deps["甲"] != "ok" {
						return "甲尚未就绪"
					}
					return ""
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			},
			{
				Label: "丙", Help: "丙帮助",
				Value:        func() string { cOwnCalls++; return "丙值" },
				Dependencies: []string{"甲"},
				DependValidate: func(value string, deps map[string]string) string {
					cDepCalls++
					return "丙依赖失败"
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丙输入")) },
			},
			{
				Label: "丁", Help: "丁帮助",
				Value: func() string { dCalls++; return "丁值" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丁输入")) },
			},
		}, FormController(inst))
	})

	// 只校验乙：自身 Value 1 次 + 依赖甲 1 次；不评估甲 Rules/丙/丁。
	if got := inst.ValidateField(1); got != "甲尚未就绪" {
		t.Fatalf("ValidateField(1)=%q, want 甲尚未就绪", got)
	}
	if aCalls != 1 || bCalls != 1 || depCalls != 1 || cOwnCalls != 0 || cDepCalls != 0 || dCalls != 0 {
		t.Fatalf("ValidateField(1) 调用异常: a=%d b=%d dep=%d cOwn=%d cDep=%d d=%d",
			aCalls, bCalls, depCalls, cOwnCalls, cDepCalls, dCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "甲尚未就绪", "", ""}) {
		t.Fatalf("ValidateField(1) 快照=%v", errs)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "甲", false, "甲帮助")
	formRulesCheckField(t, tt, "乙", true, "甲尚未就绪")
	formRulesCheckField(t, tt, "丙", false, "丙帮助")
	formRulesCheckField(t, tt, "丁", false, "丁帮助")

	// 依赖修正后只校验乙：清乙错误，不读丙/丁。
	a.Set("ok")
	tt.Frame()
	if got := inst.ValidateField(1); got != "" {
		t.Fatalf("依赖就绪后 ValidateField(1)=%q, want 空", got)
	}
	if aCalls != 2 || bCalls != 2 || depCalls != 2 || cOwnCalls != 0 || cDepCalls != 0 || dCalls != 0 {
		t.Fatalf("修正后 ValidateField(1) 调用异常: a=%d b=%d dep=%d cOwn=%d cDep=%d d=%d",
			aCalls, bCalls, depCalls, cOwnCalls, cDepCalls, dCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "", "", ""}) {
		t.Fatalf("ValidateField(1) 通过后快照=%v", errs)
	}
	formRulesCheckField(t, tt, "乙", false, "乙帮助")

	// ValidateField(0) Rules 失败只写甲；不读乙/丙/丁。
	a.Set("")
	tt.Frame()
	if got := inst.ValidateField(0); got != "甲必填" {
		t.Fatalf("ValidateField(0)=%q, want 甲必填", got)
	}
	if aCalls != 3 || bCalls != 2 || cOwnCalls != 0 || cDepCalls != 0 || dCalls != 0 {
		t.Fatalf("ValidateField(0) 调用异常: a=%d b=%d cOwn=%d cDep=%d d=%d", aCalls, bCalls, cOwnCalls, cDepCalls, dCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲必填", "", "", ""}) {
		t.Fatalf("ValidateField(0) 快照=%v", errs)
	}
	formRulesCheckField(t, tt, "甲", true, "甲必填")
	formRulesCheckField(t, tt, "乙", false, "乙帮助")

	// DependValidate-only 项也能单字段校验，并读当前依赖（甲现有值 ""）。
	if got := inst.ValidateField(2); got != "丙依赖失败" {
		t.Fatalf("ValidateField(2)=%q, want 丙依赖失败", got)
	}
	if aCalls != 4 || cOwnCalls != 1 || cDepCalls != 1 || bCalls != 2 || dCalls != 0 {
		t.Fatalf("ValidateField(2) 调用异常: a=%d b=%d cOwn=%d cDep=%d d=%d", aCalls, bCalls, cOwnCalls, cDepCalls, dCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲必填", "", "丙依赖失败", ""}) {
		t.Fatalf("ValidateField(2) 快照=%v", errs)
	}
	formRulesCheckField(t, tt, "甲", true, "甲必填")
	formRulesCheckField(t, tt, "乙", false, "乙帮助")
	formRulesCheckField(t, tt, "丙", true, "丙依赖失败")
	formRulesCheckField(t, tt, "丁", false, "丁帮助")

	// 无校验项：ValidateField(3) 返回 ""，不调用其 Value，不改快照。
	if got := inst.ValidateField(3); got != "" {
		t.Fatalf("ValidateField(3)=%q, want 空", got)
	}
	if dCalls != 0 {
		t.Fatalf("无校验项 ValidateField 不应调用 Value: dCalls=%d", dCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲必填", "", "丙依赖失败", ""}) {
		t.Fatalf("ValidateField(3) 后快照=%v 应保持不变", errs)
	}
}

// TestFormDependenciesResetAndNoAutoRevalidate：依赖值变化不会自动重校验；
// ResetFields 只清规则错误、不改信号、不调用 DependValidate/Value；Reset 后
// 下一次显式校验仍读取依赖当前值并重新判定。
func TestFormDependenciesResetAndNoAutoRevalidate(t *testing.T) {
	pw, confirm := ui.NewSignal("a"), ui.NewSignal("b")
	var pwCalls, confirmCalls, depCalls int
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{
			{
				Label: "密码", Help: "密码帮助",
				Value: func() string { pwCalls++; return pw.Get() },
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认密码", Help: "确认密码帮助",
				Value:        func() string { confirmCalls++; return confirm.Get() },
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					depCalls++
					if value != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				},
				Child: func() { Input(confirm, InputPlaceholder("确认密码输入")) },
			},
		}, FormController(inst))
	})

	// 初始不一致 -> 显式校验失败。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"两次密码不一致"}) {
		t.Fatalf("初始 ValidateFields=%v", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if pwCalls != 1 || confirmCalls != 1 || depCalls != 1 {
		t.Fatalf("首次校验调用次数 pw=%d confirm=%d dep=%d, want 1/1/1", pwCalls, confirmCalls, depCalls)
	}

	// 依赖变化但未显式校验：保留旧错误/Invalid，不自动重校验、不读 Value。
	pw.Set("b")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("两次密码不一致") {
		t.Fatal("依赖值变化不应自动清除错误（需显式校验）")
	}
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "两次密码不一致"}) {
		t.Fatalf("依赖变化后快照应保留旧错误: %v", errs)
	}
	if pwCalls != 1 || confirmCalls != 1 || depCalls != 1 {
		t.Fatalf("依赖变化不应自动调用 Value/DependValidate: pw=%d confirm=%d dep=%d", pwCalls, confirmCalls, depCalls)
	}

	// 显式校验读取新依赖值 -> 通过。
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("依赖更新后 ValidateFields=%v, want nil", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")
	if pwCalls != 2 || confirmCalls != 2 || depCalls != 2 {
		t.Fatalf("第二次校验调用次数 pw=%d confirm=%d dep=%d, want 2/2/2", pwCalls, confirmCalls, depCalls)
	}

	// 依赖再次变化为不匹配但未校验：不自动失败；快照保持清空。
	pw.Set("c")
	tt.Frame()
	tt.Frame()
	if tt.HasText("两次密码不一致") {
		t.Fatal("依赖变化不应自动产生新错误")
	}
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("依赖变化后快照应保持清空: %v", errs)
	}
	if pwCalls != 2 || confirmCalls != 2 || depCalls != 2 {
		t.Fatalf("依赖变化不应自动重校验: pw=%d confirm=%d dep=%d", pwCalls, confirmCalls, depCalls)
	}

	// 显式校验再次失败。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"两次密码不一致"}) {
		t.Fatalf("第三次 ValidateFields=%v", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if pwCalls != 3 || confirmCalls != 3 || depCalls != 3 {
		t.Fatalf("第三次校验调用次数 pw=%d confirm=%d dep=%d, want 3/3/3", pwCalls, confirmCalls, depCalls)
	}

	// ResetFields 只清错误：不改信号、不调用 Value/DependValidate。
	inst.ResetFields()
	tt.Frame()
	tt.Frame()
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("ResetFields 后快照=%v, want 全空", errs)
	}
	if tt.HasText("两次密码不一致") {
		t.Fatal("ResetFields 后依赖错误应从 UI 清除")
	}
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")
	if pw.Get() != "c" || confirm.Get() != "b" {
		t.Fatalf("ResetFields 不应改应用信号: pw=%q confirm=%q", pw.Get(), confirm.Get())
	}
	if pwCalls != 3 || confirmCalls != 3 || depCalls != 3 {
		t.Fatalf("ResetFields 不应调用 Value/DependValidate: pw=%d confirm=%d dep=%d", pwCalls, confirmCalls, depCalls)
	}

	// Reset 之后重新显式校验：仍读取当前依赖（c vs b）并再次失败。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"两次密码不一致"}) {
		t.Fatalf("Reset 后 ValidateFields=%v", got)
	}
	tt.Frame()
	tt.Frame()
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if pwCalls != 4 || confirmCalls != 4 || depCalls != 4 {
		t.Fatalf("Reset 后校验调用次数 pw=%d confirm=%d dep=%d, want 4/4/4", pwCalls, confirmCalls, depCalls)
	}
}

// TestFormDependenciesFormFooterAutoSubmit：仅 DependValidate（Rules 为空）的项
// 也必须触发旧式 FormFooter 的自动提交校验；失败依次调用 OnValidateFailed/
// OnFinishFailed 且不调用 OnSubmit；修正后成功调用 OnSubmit 并清错。
func TestFormDependenciesFormFooterAutoSubmit(t *testing.T) {
	pw, confirm := ui.NewSignal("a"), ui.NewSignal("b")
	submits, failed, validated := 0, 0, 0
	var msgs []string
	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{
			{
				Label: "密码", Help: "密码帮助",
				Value: pw.Get,
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认密码", Help: "确认密码帮助",
				Value:        confirm.Get,
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					if value != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				},
				Child: func() { Input(confirm, InputPlaceholder("确认密码输入")) },
			},
		},
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errs []string) { validated++; msgs = append([]string(nil), errs...) }),
		)
	})
	formRulesClick(t, tt, "提交")
	tt.Frame()
	tt.Frame()
	if submits != 0 || failed != 1 || validated != 1 || !slices.Equal(msgs, []string{"两次密码不一致"}) {
		t.Fatalf("footer 失败回调异常: submits=%d failed=%d validated=%d msgs=%v", submits, failed, validated, msgs)
	}
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if !tt.HasText("两次密码不一致") || formRulesCountText(tt, "两次密码不一致") != 1 {
		t.Fatalf("footer 失败应显示依赖错误一次: texts=%q", tt.Texts())
	}
	// 修正后 footer 提交成功：OnSubmit 一次，错误清除，失败回调不重复。
	pw.Set("b")
	tt.Frame()
	formRulesClick(t, tt, "提交")
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 1 || validated != 1 {
		t.Fatalf("footer 成功回调异常: submits=%d failed=%d validated=%d", submits, failed, validated)
	}
	if tt.HasText("两次密码不一致") {
		t.Fatal("footer 成功提交后依赖错误应清除")
	}
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")
}

// TestFormDependenciesFormInstanceSubmit：FormController 下 FormInstance.Submit
// 走同一 DependValidate 失败/成功路径与错误快照；显式 ValidateFields 不调
// 提交/失败回调；GetFieldsError 返回独立副本。
func TestFormDependenciesFormInstanceSubmit(t *testing.T) {
	pw, confirm := ui.NewSignal("a"), ui.NewSignal("b")
	inst := NewFormInstance()
	submits, failed, validated := 0, 0, 0
	var msgs []string
	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{
			{
				Label: "密码", Help: "密码帮助",
				Value: pw.Get,
				Child: func() { Input(pw, InputPlaceholder("密码输入")) },
			},
			{
				Label: "确认密码", Help: "确认密码帮助",
				Value:        confirm.Get,
				Dependencies: []string{"密码"},
				DependValidate: func(value string, deps map[string]string) string {
					if value != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				},
				Child: func() { Input(confirm, InputPlaceholder("确认密码输入")) },
			},
		},
			FormController(inst),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errs []string) { validated++; msgs = append([]string(nil), errs...) }),
		)
	})

	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 0 || failed != 1 || validated != 1 || !slices.Equal(msgs, []string{"两次密码不一致"}) {
		t.Fatalf("FormInstance.Submit 失败回调异常: submits=%d failed=%d validated=%d msgs=%v",
			submits, failed, validated, msgs)
	}
	formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "两次密码不一致"}) {
		t.Fatalf("Submit 失败后快照=%v", errs)
	}
	// GetFieldsError 返回独立副本：改写不改变控制器快照。
	errs := inst.GetFieldsError()
	if len(errs) > 1 {
		errs[1] = "被外部改写"
	}
	if got := inst.GetFieldError(1); got != "两次密码不一致" {
		t.Fatalf("改写 GetFieldsError 副本后内部快照被污染: %q", got)
	}
	// 显式校验通过不调提交/失败回调。
	pw.Set("b")
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields=%v", got)
	}
	tt.Frame()
	tt.Frame()
	if submits != 0 || failed != 1 || validated != 1 {
		t.Fatalf("显式校验不应调提交回调: submits=%d failed=%d validated=%d", submits, failed, validated)
	}
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")

	// Submit 成功：OnSubmit 一次，快照清空。
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 1 || validated != 1 {
		t.Fatalf("Submit 成功回调异常: submits=%d failed=%d validated=%d", submits, failed, validated)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("Submit 成功后快照=%v, want 全空", errs)
	}
	formRulesCheckField(t, tt, "确认密码", false, "确认密码帮助")
}

// TestFormDependenciesBindingReplaced：依赖评估期间（依赖 Value 回调或
// DependValidate 回调）ui.Dynamic 重建 Form 并重绑控制器时，旧绑定立即失效：
// 不写旧错误、不再调剩余回调、不调用旧提交失败回调；新绑定干净并可正常校验/
// 提交。使用 formReviewCall 带超时防自死锁。
func TestFormDependenciesBindingReplaced(t *testing.T) {
	t.Run("during-dependency-value", func(t *testing.T) {
		inst := NewFormInstance()
		stage := ui.NewSignal(0)
		var oldOwnCalls, oldDepCalls, oldSecondDepCalls, oldDependCalls int
		var oldSubmits, oldFailed, oldValidated int
		var newValueCalls, newSubmits int
		tt := newFormRulesTester(t, 320, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					Form([]FormItemConfig{
						{
							Label: "旧校验", Help: "旧校验帮助",
							Value:        func() string { oldOwnCalls++; return "旧值" },
							Dependencies: []string{"旧依赖源", "未读依赖源"},
							DependValidate: func(value string, deps map[string]string) string {
								oldDependCalls++
								return "旧依赖失败"
							},
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧校验输入")) },
						},
						{
							Label: "旧依赖源",
							Value: func() string {
								oldDepCalls++
								if stage.Get() == 0 {
									stage.Set(1)
								}
								return "源值"
							},
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧依赖输入")) },
						},
						{
							Label: "未读依赖源",
							Value: func() string { oldSecondDepCalls++; return "不应读" },
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("未读依赖输入")) },
						},
					},
						FormController(inst),
						FormFooter(func() { Button("提交旧", ButtonColor(ColorPrimary), ButtonBlock()) }),
						FormOnSubmit(func() { oldSubmits++ }),
						FormOnFinishFailed(func() { oldFailed++ }),
						FormOnValidateFailed(func([]string) { oldValidated++ }))
					return
				}
				Form([]FormItemConfig{{
					Label: "新校验", Help: "新校验帮助",
					Rules: []FormRule{{Required: true, Message: "新校验必填"}},
					Value: func() string { newValueCalls++; return "新值" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("新校验输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交新", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { newSubmits++ }))
			})
		})
		got := formReviewStrings(t, formReviewCall(t, "依赖 Value 内重建并重绑 Form", func() any {
			return inst.ValidateFields()
		}), "依赖 Value 内重绑后 ValidateFields")
		if got != nil {
			t.Fatalf("旧绑定失效后 ValidateFields 应返回 nil, got %v", got)
		}
		if oldOwnCalls != 1 || oldDepCalls != 1 || oldSecondDepCalls != 0 || oldDependCalls != 0 {
			t.Fatalf("旧绑定调用次数 own=%d dep=%d secondDep=%d depend=%d, want 1/1/0/0（失效后不再读剩余依赖/不调 DependValidate）",
				oldOwnCalls, oldDepCalls, oldSecondDepCalls, oldDependCalls)
		}
		if oldSubmits != 0 || oldFailed != 0 || oldValidated != 0 {
			t.Fatalf("旧绑定失效后不应调用其回调: submits=%d failed=%d validated=%d",
				oldSubmits, oldFailed, oldValidated)
		}
		if newValueCalls != 0 {
			t.Fatalf("旧评估中止后不应评估新绑定: newValueCalls=%d", newValueCalls)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
			t.Fatalf("重绑后 GetFieldsError()=%v, want [空串]", errs)
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("新绑定应可正常校验: got=%v", got)
		}
		if newValueCalls != 1 {
			t.Fatalf("新绑定 ValidateFields 后 newValueCalls=%d, want 1", newValueCalls)
		}
		inst.Submit()
		if newSubmits != 1 || oldSubmits != 0 {
			t.Fatalf("新绑定 Submit 回调异常: new=%d old=%d", newSubmits, oldSubmits)
		}
		tt.Frame()
		if tt.HasText("旧校验") || tt.HasText("旧依赖失败") {
			t.Fatal("旧 Form 重建后不应残留标签/错误")
		}
		formRulesCheckField(t, tt, "新校验", false, "新校验帮助")
	})

	t.Run("during-dependvalidate-submit", func(t *testing.T) {
		inst := NewFormInstance()
		stage := ui.NewSignal(0)
		var oldOwnCalls, oldDependCalls, oldDepCalls int
		var oldSubmits, oldFailed, oldValidated int
		var newSubmits int
		tt := newFormRulesTester(t, 320, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					Form([]FormItemConfig{
						{
							Label: "旧校验", Help: "旧校验帮助",
							Value:        func() string { oldOwnCalls++; return "旧值" },
							Dependencies: []string{"旧依赖源"},
							DependValidate: func(value string, deps map[string]string) string {
								oldDependCalls++
								if stage.Get() == 0 {
									stage.Set(1)
								}
								return "旧依赖失败"
							},
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧校验输入")) },
						},
						{
							Label: "旧依赖源",
							Value: func() string { oldDepCalls++; return "源值" },
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧依赖输入")) },
						},
					},
						FormController(inst),
						FormFooter(func() { Button("提交旧", ButtonColor(ColorPrimary), ButtonBlock()) }),
						FormOnSubmit(func() { oldSubmits++ }),
						FormOnFinishFailed(func() { oldFailed++ }),
						FormOnValidateFailed(func([]string) { oldValidated++ }))
					return
				}
				Form([]FormItemConfig{{
					Label: "新校验", Help: "新校验帮助",
					Value: func() string { return "新值" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("新校验输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交新", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { newSubmits++ }))
			})
		})
		formReviewCall(t, "DependValidate 内重建并重绑 Form 后 Submit", func() any {
			inst.Submit()
			return nil
		})
		if oldOwnCalls != 1 || oldDepCalls != 1 || oldDependCalls != 1 {
			t.Fatalf("旧绑定调用次数 own=%d dep=%d depend=%d, want 1/1/1", oldOwnCalls, oldDepCalls, oldDependCalls)
		}
		if oldSubmits != 0 || oldFailed != 0 || oldValidated != 0 {
			t.Fatalf("旧绑定失效后 Submit 不应调用其回调: submits=%d failed=%d validated=%d",
				oldSubmits, oldFailed, oldValidated)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
			t.Fatalf("重绑后 GetFieldsError()=%v, want [空串]", errs)
		}
		// 新绑定无规则：旧式/控制器 Submit 直接成功。
		inst.Submit()
		if newSubmits != 1 || oldSubmits != 0 {
			t.Fatalf("新绑定 Submit 异常: new=%d old=%d", newSubmits, oldSubmits)
		}
		tt.Frame()
		formRulesCheckField(t, tt, "新校验", false, "新校验帮助")
	})
}

// TestFormDependenciesReentrantDependValidate：DependValidate 内同步重入
// FormInstance 各方法不自死锁；重入操作的内部序号更大，按既有 FormInstance
// 模型决定最终快照（内层校验/清空胜出），外层 ValidateFields 仍返回自己的
// 评估结果 ["依赖失败"]；Submit 重入仍各触发一次失败回调不调 OnSubmit。
func TestFormDependenciesReentrantDependValidate(t *testing.T) {
	methods := []string{"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields", "ResetFields", "Submit"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := NewFormInstance()
			input := ui.NewSignal("")
			var dependCalls, submits, failed, validated int
			var reentered bool
			var innerText string
			tt := newFormRulesTester(t, 260, func() {
				Form([]FormItemConfig{{
					Label: "依赖重入", Help: "依赖重入帮助",
					Value: func() string { return "值" },
					DependValidate: func(value string, deps map[string]string) string {
						dependCalls++
						if !reentered {
							reentered = true
							switch method {
							case "GetFieldError":
								innerText = inst.GetFieldError(0)
							case "GetFieldsError":
								if errs := inst.GetFieldsError(); len(errs) == 1 {
									innerText = errs[0]
								} else {
									innerText = "len!=1"
								}
							case "ValidateField":
								innerText = inst.ValidateField(0)
							case "ValidateFields":
								if got := inst.ValidateFields(); slices.Equal(got, []string{"依赖失败"}) {
									innerText = "依赖失败"
								} else {
									innerText = "unexpected"
								}
							case "ResetFields":
								inst.ResetFields()
							case "Submit":
								inst.Submit()
							}
						}
						return "依赖失败"
					},
					Child: func() { Input(input, InputPlaceholder("依赖重入输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }),
					FormOnValidateFailed(func([]string) { validated++ }))
			})

			got := formReviewStrings(t, formReviewCall(t, "DependValidate 内重入 "+method, func() any {
				return inst.ValidateFields()
			}), "DependValidate 内重入后 ValidateFields")
			if !slices.Equal(got, []string{"依赖失败"}) {
				t.Fatalf("DependValidate 内重入 %s 后 ValidateFields()=%v, want [依赖失败]", method, got)
			}

			wantFinal := []string{"依赖失败"}
			wantCalls := 1
			switch method {
			case "ValidateField", "ValidateFields", "Submit":
				wantCalls = 2
			case "ResetFields":
				wantFinal = []string{""}
			}
			if errs := inst.GetFieldsError(); !slices.Equal(errs, wantFinal) {
				t.Fatalf("DependValidate 内重入 %s 后最终 GetFieldsError()=%v, want %v", method, errs, wantFinal)
			}
			if dependCalls != wantCalls {
				t.Fatalf("DependValidate 内重入 %s 后调用次数=%d, want %d", method, dependCalls, wantCalls)
			}
			switch method {
			case "GetFieldError", "GetFieldsError":
				if innerText != "" {
					t.Fatalf("DependValidate 内重入 %s 读到 %q, want 空串（外层尚未提交）", method, innerText)
				}
			case "ValidateField":
				if innerText != "依赖失败" {
					t.Fatalf("DependValidate 内重入 ValidateField(0)=%q, want 依赖失败", innerText)
				}
			case "ValidateFields":
				if innerText != "依赖失败" {
					t.Fatalf("DependValidate 内重入 ValidateFields()=%q, want 依赖失败", innerText)
				}
			case "Submit":
				if submits != 0 || failed != 1 || validated != 1 {
					t.Fatalf("DependValidate 内重入 Submit: submits=%d failed=%d validated=%d, want 0/1/1",
						submits, failed, validated)
				}
			}

			tt.Frame()
			if wantErr := wantFinal[0]; wantErr != "" {
				if !tt.HasText(wantErr) {
					t.Fatalf("DependValidate 内重入 %s 后界面应显示 %q", method, wantErr)
				}
				formRulesCheckField(t, tt, "依赖重入", true, wantErr)
			} else {
				if tt.HasText("依赖失败") {
					t.Fatalf("DependValidate 内重入 %s 后 ResetFields 应清空界面错误", method)
				}
				formRulesCheckField(t, tt, "依赖重入", false, "依赖重入帮助")
			}
		})
	}
}

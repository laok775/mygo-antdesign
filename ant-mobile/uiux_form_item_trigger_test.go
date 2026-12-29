package antmobile

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 移动 Form 逐项 ValidateTrigger 覆盖（Round 18 T3）的 UI/UX 测试。约定（与
// form.go 的 FormValidateTriggerKind / FormItemConfig.ValidateTrigger /
// FormValidateTriggerOnBlur godoc 一致）：
//   - Form 级默认：formConfig.validateTriggerOnBlur；逐项合并
//     formItemBlurMode(formBlur, kind)：Inherit（零值/未知值）继承 formBlur；
//     Blur 恒 true；OnSubmit 恒 false。只有 blurMode && ruleErrs[i]!=nil 的行挂
//     OnFocusLeave；其余保持旧 submit-only 路径（失焦不读 Value/不置错/不清错）。
//   - 常量命名：包级已有函数 FormValidateTriggerOnBlur()，同包不能声明同名常量，
//     故 onBlur 枚举值叫 FormValidateTriggerBlur（用法
//     FormItemConfig{ValidateTrigger: FormValidateTriggerBlur}）；
//     Inherit 零值、OnSubmit 为本地 submit-only 语义（非上游 onChange/onBlur 动词）。
//   - 挂载后的失焦语义、弹层防护/边界、错误快照、提交/显式校验/Reset/序号、
//     重复 Label 按 index、外部 Invalid 优先级、Dynamic/主题/Show 重建旧迟到回调、
//     并发锁外回调等完全沿用 FormValidateTriggerOnBlur 的 R17 契约。
//   - 默认/Inherit/未知值保持旧像素与旧 hash；只读本次 Form 构建；不写全局。

// TestFormItemValidateTriggerDefaultPixelAndLegacy：不传 ValidateTrigger（零值
// Inherit）、显式 Inherit、nil option 的整图与 sha256 必须与旧镜像
// formExtrasLegacyForm 一致（水平/垂直）；默认表单（无 Form 级开关）失焦不校验、
// 不读 Value、不置错/不写快照，提交仍走旧立即校验路径。
func TestFormItemValidateTriggerDefaultPixelAndLegacy(t *testing.T) {
	legacyItems := func(trigger *FormValidateTriggerKind) []FormItemConfig {
		items := []FormItemConfig{
			{Label: "姓名", Required: true, Help: "请输入真实姓名", Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
			}},
			{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Help: "请输入手机号", Child: func() {
				Input(ui.NewSignal("138"), InputPlaceholder("请输入手机号"))
			}},
			{Label: "备注", Help: "选填备注", Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("请输入备注"))
			}},
		}
		if trigger != nil {
			for i := range items {
				items[i].ValidateTrigger = *trigger
			}
		}
		return items
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy-whole-image-hash/vertical=%v", vertical), func(t *testing.T) {
			base := newFormBlurTester(t, 390, 380, func() { Form(legacyItems(nil), FormVertical(vertical)) })
			withInherit := newFormBlurTester(t, 390, 380, func() {
				Form(legacyItems(func() *FormValidateTriggerKind {
					k := FormValidateTriggerInherit
					return &k
				}()), nil, FormVertical(vertical))
			})
			legacy := newFormBlurTester(t, 390, 380, func() { formExtrasLegacyForm(legacyItems(nil), FormVertical(vertical)) })
			formFeedbackSameImage(t, base, legacy, "零值/未传 ValidateTrigger 必须与旧实现逐像素一致")
			baseHash := sha256.Sum256(base.Image().Pix)
			legacyHash := sha256.Sum256(legacy.Image().Pix)
			if baseHash != legacyHash {
				t.Fatalf("默认整图 sha256=%x, 旧镜像=%x，应一致", baseHash, legacyHash)
			}
			if got := sha256.Sum256(withInherit.Image().Pix); got != legacyHash {
				t.Fatalf("显式 Inherit + nil option 整图 hash=%x, 旧镜像=%x，应一致", got, legacyHash)
			}
		})
	}

	t.Run("default-no-blur-validation-and-old-submit", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls, validatorCalls, submits, failed := 0, 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "默认帮助",
				Rules: []FormRule{{Validator: func(string) string {
					validatorCalls++
					return "默认失焦错误"
				}}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "姓名", false, "默认帮助")
		formBlurExpectErrors(t, inst, []string{""})

		formBlurClickInput(t, tt, "姓名")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if valueCalls != 0 || validatorCalls != 0 {
			t.Fatalf("零值 ValidateTrigger + Form 默认不应失焦校验: value=%d validator=%d", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "默认失焦错误", 0)
		formRulesCheckField(t, tt, "姓名", false, "默认帮助")
		formBlurExpectErrors(t, inst, []string{""})

		// 提交仍走旧立即校验路径。
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || valueCalls != 1 || validatorCalls != 1 {
			t.Fatalf("默认提交应旧立即校验: failed=%d submits=%d value=%d validator=%d, want 1/0/1/1",
				failed, submits, valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "默认失焦错误", 1)
		formRulesCheckField(t, tt, "姓名", true, "默认失焦错误")
		formBlurExpectErrors(t, inst, []string{"默认失焦错误"})
	})
}

// TestFormItemValidateTriggerMatrix：Form 默认/onBlur × 单项 Inherit/Blur/OnSubmit
// 的 6 组继承矩阵表驱动。字段 A 使用 tcase 指定的逐项值，字段 B 为 Inherit；
// 逐项合并后各字段是否失焦校验严格如期望；提交仍立即校验所有参与项并显示全部
// 错误（失焦不校验的项也在提交时校验）。
func TestFormItemValidateTriggerMatrix(t *testing.T) {
	cases := []struct {
		name     string
		formBlur bool
		item     FormValidateTriggerKind
		aBlur    bool
		bBlur    bool
	}{
		{"form-default/item-inherit", false, FormValidateTriggerInherit, false, false},
		{"form-default/item-blur", false, FormValidateTriggerBlur, true, false},
		{"form-default/item-onsubmit", false, FormValidateTriggerOnSubmit, false, false},
		{"form-onblur/item-inherit", true, FormValidateTriggerInherit, true, true},
		{"form-onblur/item-blur", true, FormValidateTriggerBlur, true, true},
		{"form-onblur/item-onsubmit", true, FormValidateTriggerOnSubmit, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, b := ui.NewSignal(""), ui.NewSignal("")
			aCalls, bCalls := 0, 0
			submits, failed := 0, 0
			inst := NewFormInstance()
			tt := newFormBlurTester(t, 390, 440, func() {
				opts := []FormOption{
					FormController(inst),
					FormFooterSubmit(func(submit func()) {
						Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					}),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }),
				}
				if tc.formBlur {
					opts = append(opts, FormValidateTriggerOnBlur())
				}
				Form([]FormItemConfig{
					{
						Label: "甲字段", Help: "甲帮助",
						Rules:           []FormRule{{Required: true, Message: "甲必填"}},
						Value:           func() string { aCalls++; return a.Get() },
						Child:           func() { Input(a, InputPlaceholder("甲输入")) },
						ValidateTrigger: tc.item,
					},
					{
						Label: "乙字段", Help: "乙帮助",
						Rules:           []FormRule{{Required: true, Message: "乙必填"}},
						Value:           func() string { bCalls++; return b.Get() },
						Child:           func() { Input(b, InputPlaceholder("乙输入")) },
						ValidateTrigger: FormValidateTriggerInherit,
					},
				}, opts...)
				formBlurBlank()
			})
			formBlurExpectErrors(t, inst, []string{"", ""})
			if aCalls != 0 || bCalls != 0 {
				t.Fatalf("初始不应读 Value: a=%d b=%d", aCalls, bCalls)
			}
			aMsg := ""
			if tc.aBlur {
				aMsg = "甲必填"
			}
			bMsg := ""
			if tc.bBlur {
				bMsg = "乙必填"
			}

			// 甲失焦：按合并后的 A blur 期望。
			formBlurClickInput(t, tt, "甲字段")
			formBlurLeave(t, tt)
			wantA := 0
			if tc.aBlur {
				wantA = 1
			}
			if aCalls != wantA || bCalls != 0 {
				t.Fatalf("甲失焦 calls a=%d b=%d, want %d/0", aCalls, bCalls, wantA)
			}
			formBlurExpectCount(t, tt, "甲必填", wantA)
			formBlurExpectCount(t, tt, "乙必填", 0)
			formBlurExpectErrors(t, inst, []string{aMsg, ""})
			if tc.aBlur {
				formRulesCheckField(t, tt, "甲字段", true, "甲必填")
			} else {
				formRulesCheckField(t, tt, "甲字段", false, "甲帮助")
			}

			// 乙失焦：Inherit，期望跟随 Form 级。
			formBlurClickInput(t, tt, "乙字段")
			formBlurLeave(t, tt)
			wantB := 0
			if tc.bBlur {
				wantB = 1
			}
			if aCalls != wantA || bCalls != wantB {
				t.Fatalf("乙失焦 calls a=%d b=%d, want %d/%d", aCalls, bCalls, wantA, wantB)
			}
			formBlurExpectCount(t, tt, "甲必填", wantA)
			formBlurExpectCount(t, tt, "乙必填", wantB)
			formBlurExpectErrors(t, inst, []string{aMsg, bMsg})
			if tc.bBlur {
				formRulesCheckField(t, tt, "乙字段", true, "乙必填")
			} else {
				formRulesCheckField(t, tt, "乙字段", false, "乙帮助")
			}

			// 提交：无论任何 trigger 都立即校验两个参与项。
			formBlurClick(t, tt, "提交")
			if failed != 1 || submits != 0 {
				t.Fatalf("提交失败回调 failed=%d submits=%d, want 1/0", failed, submits)
			}
			if aCalls != wantA+1 || bCalls != wantB+1 {
				t.Fatalf("提交 calls a=%d b=%d, want %d/%d", aCalls, bCalls, wantA+1, wantB+1)
			}
			formBlurExpectCount(t, tt, "甲必填", 1)
			formBlurExpectCount(t, tt, "乙必填", 1)
			formRulesCheckField(t, tt, "甲字段", true, "甲必填")
			formRulesCheckField(t, tt, "乙字段", true, "乙必填")
			formBlurExpectErrors(t, inst, []string{"甲必填", "乙必填"})
		})
	}
}

// TestFormItemValidateTriggerUnknownKindFallsBackToInherit：未知/负数 kind 归一
// 为 Inherit，按 Form 级默认处理（Form 默认→仅提交；Form onBlur→失焦校验），
// 不 panic、不清错。
func TestFormItemValidateTriggerUnknownKindFallsBackToInherit(t *testing.T) {
	cases := []struct {
		name     string
		formBlur bool
		kind     FormValidateTriggerKind
		wantBlur bool
	}{
		{"form-default/unknown-99", false, FormValidateTriggerKind(99), false},
		{"form-default/unknown-negative", false, FormValidateTriggerKind(-3), false},
		{"form-onblur/unknown-99", true, FormValidateTriggerKind(99), true},
		{"form-onblur/unknown-negative", true, FormValidateTriggerKind(-3), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			val := ui.NewSignal("")
			valueCalls := 0
			inst := NewFormInstance()
			tt := newFormBlurTester(t, 390, 360, func() {
				opts := []FormOption{FormController(inst)}
				if tc.formBlur {
					opts = append(opts, FormValidateTriggerOnBlur())
				}
				Form([]FormItemConfig{{
					Label: "未知字段", Help: "未知帮助",
					Rules:           []FormRule{{Required: true, Message: "未知必填"}},
					Value:           func() string { valueCalls++; return val.Get() },
					Child:           func() { Input(val, InputPlaceholder("未知输入")) },
					ValidateTrigger: tc.kind,
				}}, opts...)
				formBlurBlank()
			})
			formRulesCheckField(t, tt, "未知字段", false, "未知帮助")
			formBlurClickInput(t, tt, "未知字段")
			formBlurLeave(t, tt)
			if tc.wantBlur {
				if valueCalls != 1 {
					t.Fatalf("未知 kind 应继承 Form onBlur: valueCalls=%d, want 1", valueCalls)
				}
				formBlurExpectCount(t, tt, "未知必填", 1)
				formRulesCheckField(t, tt, "未知字段", true, "未知必填")
				formBlurExpectErrors(t, inst, []string{"未知必填"})
			} else {
				if valueCalls != 0 {
					t.Fatalf("未知 kind 应继承 Form 默认 submit-only: valueCalls=%d, want 0", valueCalls)
				}
				formBlurExpectCount(t, tt, "未知必填", 0)
				formRulesCheckField(t, tt, "未知字段", false, "未知帮助")
				formBlurExpectErrors(t, inst, []string{""})
			}
			// 提交/显式校验仍立即生效（与 Inherit 相同的提交路径）。
			if got := inst.ValidateField(0); got != "未知必填" {
				t.Fatalf("未知 kind 显式 ValidateField(0)=%q, want 未知必填", got)
			}
			formBlurFrames(tt)
			formBlurExpectCount(t, tt, "未知必填", 1)
			formBlurExpectErrors(t, inst, []string{"未知必填"})
		})
	}
}

// TestFormItemValidateTriggerOnBlurValueLifecycle：Form 默认（无 Form 级开关）+
// 单项 Blur：初始/聚焦/键入/改值不校验；失焦按当前值评估并显示错误；聚焦改值
// 旧错保留；再次失焦更新/清除；每次失焦恰好读一次 Value/调 Validator。
func TestFormItemValidateTriggerOnBlurValueLifecycle(t *testing.T) {
	val := ui.NewSignal("")
	valueCalls, validatorCalls := 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{{
			Label: "失焦字段", Help: "失焦帮助",
			Rules: []FormRule{
				{Required: true, Message: "失焦必填"},
				{Validator: func(v string) string {
					validatorCalls++
					if len(v) < 2 {
						return "至少两个字符"
					}
					return ""
				}},
			},
			Value:           func() string { valueCalls++; return val.Get() },
			Child:           func() { Input(val, InputPlaceholder("失焦输入")) },
			ValidateTrigger: FormValidateTriggerBlur,
		}}, FormController(inst))
		formBlurBlank()
	})
	formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
	formBlurExpectErrors(t, inst, []string{""})
	if valueCalls != 0 || validatorCalls != 0 {
		t.Fatalf("初始不应校验: value=%d validator=%d", valueCalls, validatorCalls)
	}

	formBlurClickInput(t, tt, "失焦字段")
	tt.Type("a")
	formBlurFrames(tt)
	if val.Get() != "a" || valueCalls != 0 || validatorCalls != 0 {
		t.Fatalf("聚焦键入不应校验: val=%q value=%d validator=%d", val.Get(), valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "失焦必填", 0)
	formBlurExpectCount(t, tt, "至少两个字符", 0)
	formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")

	formBlurLeave(t, tt)
	if valueCalls != 1 || validatorCalls != 1 {
		t.Fatalf("首次失焦 calls value=%d validator=%d, want 1/1", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 1)
	formRulesCheckField(t, tt, "失焦字段", true, "至少两个字符")
	formBlurExpectErrors(t, inst, []string{"至少两个字符"})

	formBlurClickInput(t, tt, "失焦字段")
	tt.Type("b")
	formBlurFrames(tt)
	if val.Get() != "ab" || valueCalls != 1 || validatorCalls != 1 {
		t.Fatalf("聚焦改值不应重算: val=%q value=%d validator=%d, want ab/1/1", val.Get(), valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 1)
	formRulesCheckField(t, tt, "失焦字段", true, "至少两个字符")
	formBlurExpectErrors(t, inst, []string{"至少两个字符"})

	formBlurLeave(t, tt)
	if valueCalls != 2 || validatorCalls != 2 {
		t.Fatalf("再次失焦 calls value=%d validator=%d, want 2/2", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 0)
	formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
	formBlurExpectErrors(t, inst, []string{""})

	// 已显示错误后直接写信号改值：不清错/不重算；再次失焦通过才清错。
	val.Set("")
	formBlurFrames(tt)
	formBlurClickInput(t, tt, "失焦字段")
	formBlurLeave(t, tt)
	// Required 失败在 Validator 之前短路：第 3 次失焦只读 Value，不再调 Validator。
	if valueCalls != 3 || validatorCalls != 2 {
		t.Fatalf("清空后失焦 calls value=%d validator=%d, want 3/2", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "失焦必填", 1)
	formRulesCheckField(t, tt, "失焦字段", true, "失焦必填")
	val.Set("ab")
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "失焦必填", 1)
	if valueCalls != 3 || validatorCalls != 2 {
		t.Fatalf("信号改值不应重算: value=%d validator=%d, want 3/2", valueCalls, validatorCalls)
	}
	formBlurClickInput(t, tt, "失焦字段")
	formBlurLeave(t, tt)
	if valueCalls != 4 || validatorCalls != 3 {
		t.Fatalf("改值后失焦 calls value=%d validator=%d, want 4/3", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "失焦必填", 0)
	formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
	formBlurExpectErrors(t, inst, []string{""})
}

// TestFormItemValidateTriggerOnSubmitOnlyAndReverse：Form 默认 + 单项 OnSubmit
// 不挂失焦：多次聚焦/键入/失焦不读 Value、不置错也不清显式校验已显示的错误；
// 仅提交/显式校验生效。Form onBlur + 单项 OnSubmit 反向覆盖：该字段失焦不校验、
// 不挂 OnFocusLeave，但显式校验/提交/Reset 仍立即生效；同 Form 的 Inherit 字段
// 仍按 Form 级 onBlur 失焦校验。
func TestFormItemValidateTriggerOnSubmitOnlyAndReverse(t *testing.T) {
	t.Run("form-default-onsubmit-item", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls, submits, failed, validated := 0, 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{{
				Label: "仅提交字段", Help: "仅提交帮助",
				Rules:           []FormRule{{Required: true, Message: "仅提交必填"}},
				Value:           func() string { valueCalls++; return val.Get() },
				Child:           func() { Input(val, InputPlaceholder("仅提交输入")) },
				ValidateTrigger: FormValidateTriggerOnSubmit,
			}},
				FormController(inst),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					Button("重置", ButtonOnClick(func() { inst.ResetFields() }))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")

		// 多次聚焦/键入/失焦：全部不校验。
		formBlurClickInput(t, tt, "仅提交字段")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		formBlurClickInput(t, tt, "仅提交字段")
		formBlurLeave(t, tt)
		if val.Get() != "x" || valueCalls != 0 || submits != 0 || failed != 0 || validated != 0 {
			t.Fatalf("OnSubmit 项失焦不应校验/读值: val=%q value=%d submits=%d failed=%d validated=%d",
				val.Get(), valueCalls, submits, failed, validated)
		}
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})

		// 提交失败：立即校验并显示错误、调用失败回调。
		val.Set("")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if failed != 1 || validated != 1 || submits != 0 || valueCalls != 1 {
			t.Fatalf("失败提交 failed=%d validated=%d submits=%d value=%d, want 1/1/0/1",
				failed, validated, submits, valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formRulesCheckField(t, tt, "仅提交字段", true, "仅提交必填")
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})

		// 显式失败后聚焦键入合法值：错误保留；失焦也不会清错（无失焦回调）。
		formBlurClickInput(t, tt, "仅提交字段")
		tt.Type("ok")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		if valueCalls != 1 {
			t.Fatalf("键入不应读 Value: valueCalls=%d, want 1", valueCalls)
		}
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("OnSubmit 项失焦不应读 Value: valueCalls=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formRulesCheckField(t, tt, "仅提交字段", true, "仅提交必填")
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})

		// 再提交：通过清错并调用 OnSubmit 一次。
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || validated != 1 || valueCalls != 2 {
			t.Fatalf("成功提交 submits=%d failed=%d validated=%d value=%d, want 1/1/1/2",
				submits, failed, validated, valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})

		// ResetFields 清错后提交再显示；重置不读 Value。
		val.Set("")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if failed != 2 || valueCalls != 3 {
			t.Fatalf("重置前失败提交 failed=%d value=%d, want 2/3", failed, valueCalls)
		}
		formBlurClick(t, tt, "重置")
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 3 {
			t.Fatalf("ResetFields 不应读 Value: valueCalls=%d, want 3", valueCalls)
		}
	})

	t.Run("form-onblur-onsubmit-item-reverse", func(t *testing.T) {
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		submits, failed := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 440, func() {
			Form([]FormItemConfig{
				{
					Label: "反向字段", Help: "反向帮助",
					Rules:           []FormRule{{Required: true, Message: "反向必填"}},
					Value:           func() string { aCalls++; return a.Get() },
					Child:           func() { Input(a, InputPlaceholder("反向输入")) },
					ValidateTrigger: FormValidateTriggerOnSubmit,
				},
				{
					Label: "继承字段", Help: "继承帮助",
					Rules:           []FormRule{{Required: true, Message: "继承必填"}},
					Value:           func() string { bCalls++; return b.Get() },
					Child:           func() { Input(b, InputPlaceholder("继承输入")) },
					ValidateTrigger: FormValidateTriggerInherit,
				},
			},
				FormController(inst),
				FormValidateTriggerOnBlur(),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					Button("重置", ButtonOnClick(func() { inst.ResetFields() }))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
			formBlurBlank()
		})

		// 反向字段 A：失焦不校验（即使 Form 开 onBlur），不读 Value、不置错。
		formBlurClickInput(t, tt, "反向字段")
		formBlurLeave(t, tt)
		if aCalls != 0 || bCalls != 0 {
			t.Fatalf("OnSubmit 反向项失焦 calls a=%d b=%d, want 0/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 0)
		formRulesCheckField(t, tt, "反向字段", false, "反向帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 继承字段 B：按 Form 级 onBlur 正常失焦校验。
		formBlurClickInput(t, tt, "继承字段")
		formBlurLeave(t, tt)
		if aCalls != 0 || bCalls != 1 {
			t.Fatalf("继承项失焦 calls a=%d b=%d, want 0/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 0)
		formBlurExpectCount(t, tt, "继承必填", 1)
		formRulesCheckField(t, tt, "反向字段", false, "反向帮助")
		formRulesCheckField(t, tt, "继承字段", true, "继承必填")
		formBlurExpectErrors(t, inst, []string{"", "继承必填"})

		// 显式 ValidateField(0)：反向字段仍立即校验并写错；失焦不校验/不清错。
		if got := inst.ValidateField(0); got != "反向必填" {
			t.Fatalf("ValidateField(0)=%q, want 反向必填", got)
		}
		formBlurFrames(tt)
		if aCalls != 1 || bCalls != 1 {
			t.Fatalf("ValidateField(0) calls a=%d b=%d, want 1/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 1)
		formBlurExpectCount(t, tt, "继承必填", 1)
		formBlurExpectErrors(t, inst, []string{"反向必填", "继承必填"})

		formBlurClickInput(t, tt, "反向字段")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if aCalls != 1 || bCalls != 1 {
			t.Fatalf("显式置错后反向项失焦不应重算/清错: a=%d b=%d, want 1/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 1)
		formBlurExpectErrors(t, inst, []string{"反向必填", "继承必填"})

		// 再显式校验 A（此时值合法）→ 清 A 错误、B 错误保留。
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("合法值 ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		if aCalls != 2 || bCalls != 1 {
			t.Fatalf("再次 ValidateField(0) calls a=%d b=%d, want 2/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 0)
		formBlurExpectCount(t, tt, "继承必填", 1)
		formRulesCheckField(t, tt, "反向字段", false, "反向帮助")
		formBlurExpectErrors(t, inst, []string{"", "继承必填"})

		// 提交仍立即校验两个参与项；失败回调一次。
		a.Set("")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 {
			t.Fatalf("失败提交 failed=%d submits=%d, want 1/0", failed, submits)
		}
		if aCalls != 3 || bCalls != 2 {
			t.Fatalf("失败提交 calls a=%d b=%d, want 3/2", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 1)
		formBlurExpectCount(t, tt, "继承必填", 1)
		formBlurExpectErrors(t, inst, []string{"反向必填", "继承必填"})

		// 两值合法后成功提交：清错、OnSubmit 一次。
		a.Set("ok")
		b.Set("ok")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || aCalls != 4 || bCalls != 3 {
			t.Fatalf("成功提交 submits=%d failed=%d a=%d b=%d, want 1/1/4/3", submits, failed, aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "反向必填", 0)
		formBlurExpectCount(t, tt, "继承必填", 0)
		formRulesCheckField(t, tt, "反向字段", false, "反向帮助")
		formRulesCheckField(t, tt, "继承字段", false, "继承帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
	})
}

// TestFormItemValidateTriggerSubmitExplicitResetCallbacks：单项 Blur 字段的
// ValidateField/ValidateFields/提交/失败回调/ResetFields 仍立即生效并按既有
// 序号覆盖失焦结果；单项 OnSubmit 字段的显式校验/提交/ResetFields 同样立即
// 生效，失焦不校验也不清显式已显示的错误。
func TestFormItemValidateTriggerSubmitExplicitResetCallbacks(t *testing.T) {
	t.Run("blur-item-explicit-reset-and-submit", func(t *testing.T) {
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		submits, failed := 0, 0
		var validatedCalls [][]string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 440, func() {
			Form([]FormItemConfig{
				{
					Label: "失焦字段", Help: "失焦帮助",
					Rules:           []FormRule{{Required: true, Message: "失焦必填"}},
					Value:           func() string { aCalls++; return a.Get() },
					Child:           func() { Input(a, InputPlaceholder("失焦输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				},
				{
					Label: "旧字段", Help: "旧帮助",
					Rules:           []FormRule{{Required: true, Message: "旧必填"}},
					Value:           func() string { bCalls++; return b.Get() },
					Child:           func() { Input(b, InputPlaceholder("旧输入")) },
					ValidateTrigger: FormValidateTriggerInherit,
				},
			},
				FormController(inst),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					Button("重置", ButtonOnClick(func() { inst.ResetFields() }))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) {
					validatedCalls = append(validatedCalls, append([]string(nil), errors...))
				}))
			formBlurBlank()
		})
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 失焦：只校验 Blur 项。
		formBlurClickInput(t, tt, "失焦字段")
		formBlurLeave(t, tt)
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("失焦字段失焦 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 1)
		formBlurExpectCount(t, tt, "旧必填", 0)
		formBlurExpectErrors(t, inst, []string{"失焦必填", ""})
		if failed != 0 || submits != 0 || len(validatedCalls) != 0 {
			t.Fatalf("失焦不应调用提交/失败回调: failed=%d submits=%d validated=%v", failed, submits, validatedCalls)
		}

		// 改值不清旧错；ValidateField(0) 立即校验并覆盖清错，不动旧字段。
		a.Set("ok")
		formBlurFrames(tt)
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		if aCalls != 2 || bCalls != 0 {
			t.Fatalf("ValidateField(0) calls a=%d b=%d, want 2/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 0)
		formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 清空后 ValidateFields：立即校验全部参与项（含 Inherit 默认项）并写错。
		a.Set("")
		formBlurFrames(tt)
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"失焦必填", "旧必填"}) {
			t.Fatalf("ValidateFields()=%v, want [失焦必填 旧必填]", got)
		}
		formBlurFrames(tt)
		if aCalls != 3 || bCalls != 1 {
			t.Fatalf("ValidateFields calls a=%d b=%d, want 3/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 1)
		formBlurExpectCount(t, tt, "旧必填", 1)
		formRulesCheckField(t, tt, "失焦字段", true, "失焦必填")
		formRulesCheckField(t, tt, "旧字段", true, "旧必填")
		formBlurExpectErrors(t, inst, []string{"失焦必填", "旧必填"})
		if failed != 0 || submits != 0 || len(validatedCalls) != 0 {
			t.Fatalf("显式校验不应调用提交/失败回调: failed=%d submits=%d validated=%v", failed, submits, validatedCalls)
		}

		// ResetFields 清空全部错误快照/显示，不读 Value、不调用回调。
		formBlurClick(t, tt, "重置")
		formBlurExpectCount(t, tt, "失焦必填", 0)
		formBlurExpectCount(t, tt, "旧必填", 0)
		formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
		formRulesCheckField(t, tt, "旧字段", false, "旧帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
		if aCalls != 3 || bCalls != 1 {
			t.Fatalf("ResetFields 不应读 Value: a=%d b=%d, want 3/1", aCalls, bCalls)
		}

		// 重置后仅 Blur 项再次失焦重新显示；旧字段仍不因失焦校验。
		formBlurClickInput(t, tt, "失焦字段")
		formBlurLeave(t, tt)
		if aCalls != 4 || bCalls != 1 {
			t.Fatalf("重置后再失焦 calls a=%d b=%d, want 4/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 1)
		formBlurExpectCount(t, tt, "旧必填", 0)
		formBlurExpectErrors(t, inst, []string{"失焦必填", ""})

		// 提交失败：立即校验全部、OnValidateFailed 一次（明细两项）、OnFinishFailed 一次。
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || len(validatedCalls) != 1 {
			t.Fatalf("失败提交 failed=%d submits=%d validated=%v, want 1/0/1组", failed, submits, validatedCalls)
		}
		if !slices.Equal(validatedCalls[0], []string{"失焦必填", "旧必填"}) {
			t.Fatalf("失败明细=%v, want [失焦必填 旧必填]", validatedCalls[0])
		}
		if aCalls != 5 || bCalls != 2 {
			t.Fatalf("失败提交 calls a=%d b=%d, want 5/2", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 1)
		formBlurExpectCount(t, tt, "旧必填", 1)
		formBlurExpectErrors(t, inst, []string{"失焦必填", "旧必填"})

		// 两值合法后成功提交：清错、OnSubmit 一次。
		a.Set("ok")
		b.Set("ok")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || aCalls != 6 || bCalls != 3 {
			t.Fatalf("成功提交 submits=%d failed=%d a=%d b=%d, want 1/1/6/3", submits, failed, aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "失焦必填", 0)
		formBlurExpectCount(t, tt, "旧必填", 0)
		formRulesCheckField(t, tt, "失焦字段", false, "失焦帮助")
		formRulesCheckField(t, tt, "旧字段", false, "旧帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
	})

	t.Run("onsubmit-item-explicit-validatefield-and-reset", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls, submits, failed, validated := 0, 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{{
				Label: "仅提交字段", Help: "仅提交帮助",
				Rules:           []FormRule{{Required: true, Message: "仅提交必填"}},
				Value:           func() string { valueCalls++; return val.Get() },
				Child:           func() { Input(val, InputPlaceholder("仅提交输入")) },
				ValidateTrigger: FormValidateTriggerOnSubmit,
			}},
				FormController(inst),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					Button("重置", ButtonOnClick(func() { inst.ResetFields() }))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")

		// 失焦不校验。
		formBlurClickInput(t, tt, "仅提交字段")
		formBlurLeave(t, tt)
		if valueCalls != 0 {
			t.Fatalf("失焦不应读 Value: valueCalls=%d, want 0", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// ValidateField 立即校验并写错；失焦不校验/不清错。
		if got := inst.ValidateField(0); got != "仅提交必填" {
			t.Fatalf("ValidateField(0)=%q, want 仅提交必填", got)
		}
		formBlurFrames(tt)
		if valueCalls != 1 {
			t.Fatalf("ValidateField(0) Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formRulesCheckField(t, tt, "仅提交字段", true, "仅提交必填")
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})
		formBlurClickInput(t, tt, "仅提交字段")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("显式置错后失焦不应重算: valueCalls=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})

		// 合法值 ValidateField 清错；再清空后 ValidateFields 重新校验。
		val.Set("ok")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "仅提交必填", 1) // 改值不清错
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("合法值 ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		if valueCalls != 2 {
			t.Fatalf("合法值 ValidateField(0) Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})

		val.Set("")
		formBlurFrames(tt)
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"仅提交必填"}) {
			t.Fatalf("ValidateFields()=%v, want [仅提交必填]", got)
		}
		formBlurFrames(tt)
		if valueCalls != 3 {
			t.Fatalf("ValidateFields Value=%d, want 3", valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})

		// ResetFields 清错；下一次提交立即重新校验；失败回调一次。
		formBlurClick(t, tt, "重置")
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 3 {
			t.Fatalf("ResetFields 不应读 Value: valueCalls=%d, want 3", valueCalls)
		}
		formBlurClick(t, tt, "提交")
		if failed != 1 || validated != 1 || submits != 0 || valueCalls != 4 {
			t.Fatalf("重置后提交 failed=%d validated=%d submits=%d value=%d, want 1/1/0/4",
				failed, validated, submits, valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 1)
		formBlurExpectErrors(t, inst, []string{"仅提交必填"})

		// 合法值提交成功清错并调用 OnSubmit 一次。
		val.Set("ok")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || validated != 1 || valueCalls != 5 {
			t.Fatalf("成功提交 submits=%d failed=%d validated=%d value=%d, want 1/1/1/5",
				submits, failed, validated, valueCalls)
		}
		formBlurExpectCount(t, tt, "仅提交必填", 0)
		formRulesCheckField(t, tt, "仅提交字段", false, "仅提交帮助")
		formBlurExpectErrors(t, inst, []string{""})
	})
}

// TestFormItemValidateTriggerDependenciesAndValueCounts：逐项 Blur 失焦评估复用
// Rules 优先→DependValidate：Rules 失败不读依赖/不调 DependValidate；Rules 通过后
// 按 items 顺序读依赖首项当前 Value() 并调 DependValidate；依赖值/本项值变化都
// 不自动重算；自身依赖本项 Value 读两次；逐项 OnSubmit/Inherit 默认项不因失焦读值。
func TestFormItemValidateTriggerDependenciesAndValueCounts(t *testing.T) {
	t.Run("rules-priority-and-current-deps", func(t *testing.T) {
		pwd, confirm := ui.NewSignal("abc"), ui.NewSignal("")
		pwdCalls, confirmCalls, validatorCalls, dependCalls := 0, 0, 0, 0
		var lastDeps map[string]string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{
				{
					Label: "密码", Help: "密码帮助",
					Value:           func() string { pwdCalls++; return pwd.Get() },
					Child:           func() { Input(pwd, InputPlaceholder("密码输入")) },
					ValidateTrigger: FormValidateTriggerOnSubmit, // 不因自己的失焦校验
				},
				{
					Label: "确认密码", Help: "请再次输入密码",
					Rules: []FormRule{
						{Required: true, Message: "确认必填"},
						{Validator: func(v string) string {
							validatorCalls++
							if v == "x" {
								return "规则校验失败"
							}
							return ""
						}},
					},
					Value:        func() string { confirmCalls++; return confirm.Get() },
					Dependencies: []string{"密码"},
					DependValidate: func(value string, deps map[string]string) string {
						dependCalls++
						lastDeps = map[string]string{}
						for k, v := range deps {
							lastDeps[k] = v
						}
						if deps["密码"] != "abc" {
							return "依赖错误"
						}
						return ""
					},
					Child:           func() { Input(confirm, InputPlaceholder("确认输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				},
			}, FormController(inst))
			formBlurBlank()
		})

		// Required 失败：只读本项 Value 一次；不调 Validator/DependValidate、不读密码。
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 1 || validatorCalls != 0 || pwdCalls != 0 || dependCalls != 0 {
			t.Fatalf("Required 失败路径 calls confirm=%d validator=%d pwd=%d depend=%d, want 1/0/0/0",
				confirmCalls, validatorCalls, pwdCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "确认必填", 1)
		formBlurExpectErrors(t, inst, []string{"", "确认必填"})

		// 密码字段自身失焦（OnSubmit 反向）：不校验、不读值；确认旧错保留。
		formBlurClickInput(t, tt, "密码")
		formBlurLeave(t, tt)
		if pwdCalls != 0 || confirmCalls != 1 || validatorCalls != 0 || dependCalls != 0 {
			t.Fatalf("密码 OnSubmit 项失焦不应校验: pwd=%d confirm=%d validator=%d depend=%d",
				pwdCalls, confirmCalls, validatorCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "确认必填", 1)
		formBlurExpectErrors(t, inst, []string{"", "确认必填"})

		// 值 "x"：Required 过、Validator 失败 → 仍不读密码/不调 DependValidate。
		confirm.Set("x")
		formBlurFrames(tt)
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 2 || validatorCalls != 1 || pwdCalls != 0 || dependCalls != 0 {
			t.Fatalf("Validator 失败路径 calls confirm=%d validator=%d pwd=%d depend=%d, want 2/1/0/0",
				confirmCalls, validatorCalls, pwdCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "确认必填", 0)
		formBlurExpectCount(t, tt, "规则校验失败", 1)
		formBlurExpectErrors(t, inst, []string{"", "规则校验失败"})

		// 值 "y"：Rules 全部通过 → 读密码一次 → DependValidate 通过清错。
		confirm.Set("y")
		formBlurFrames(tt)
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 3 || validatorCalls != 2 || pwdCalls != 1 || dependCalls != 1 {
			t.Fatalf("Rules 通过后 calls confirm=%d validator=%d pwd=%d depend=%d, want 3/2/1/1",
				confirmCalls, validatorCalls, pwdCalls, dependCalls)
		}
		if lastDeps["密码"] != "abc" {
			t.Fatalf("deps=%v, want 密码=abc", lastDeps)
		}
		formBlurExpectCount(t, tt, "规则校验失败", 0)
		formRulesCheckField(t, tt, "确认密码", false, "请再次输入密码")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 依赖改值不自动重算；再次失焦读新依赖 → DependValidate 失败。
		pwd.Set("bad")
		formBlurFrames(tt)
		if pwdCalls != 1 || dependCalls != 1 || confirmCalls != 3 {
			t.Fatalf("依赖改值不应自动校验: pwd=%d depend=%d confirm=%d, want 1/1/3", pwdCalls, dependCalls, confirmCalls)
		}
		formBlurExpectCount(t, tt, "依赖错误", 0)
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 4 || validatorCalls != 3 || pwdCalls != 2 || dependCalls != 2 {
			t.Fatalf("依赖变化后失焦 calls confirm=%d validator=%d pwd=%d depend=%d, want 4/3/2/2",
				confirmCalls, validatorCalls, pwdCalls, dependCalls)
		}
		if lastDeps["密码"] != "bad" {
			t.Fatalf("deps=%v, want 密码=bad", lastDeps)
		}
		formBlurExpectCount(t, tt, "依赖错误", 1)
		formRulesCheckField(t, tt, "确认密码", true, "依赖错误")
		formBlurExpectErrors(t, inst, []string{"", "依赖错误"})
	})

	t.Run("self-dependency-reads-own-twice", func(t *testing.T) {
		self := ui.NewSignal("自身值")
		selfCalls, dependCalls := 0, 0
		lastDep := ""
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "自身依赖", Help: "自身帮助",
				Value:        func() string { selfCalls++; return self.Get() },
				Dependencies: []string{"自身依赖"},
				DependValidate: func(value string, deps map[string]string) string {
					dependCalls++
					lastDep = deps["自身依赖"]
					if value == "坏" {
						return "自身失败"
					}
					return ""
				},
				Child:           func() { Input(self, InputPlaceholder("自身输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			}}, FormController(inst))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "自身依赖")
		formBlurLeave(t, tt)
		if selfCalls != 2 || dependCalls != 1 {
			t.Fatalf("自身依赖首次失焦 selfCalls=%d dependCalls=%d, want 2/1", selfCalls, dependCalls)
		}
		if lastDep != "自身值" {
			t.Fatalf("自身依赖 deps=%q, want 自身值", lastDep)
		}
		formBlurExpectErrors(t, inst, []string{""})

		self.Set("坏")
		formBlurFrames(tt)
		if dependCalls != 1 {
			t.Fatalf("自身值变化不应自动重算: dependCalls=%d, want 1", dependCalls)
		}
		formBlurClickInput(t, tt, "自身依赖")
		formBlurLeave(t, tt)
		if selfCalls != 4 || dependCalls != 2 {
			t.Fatalf("自身依赖再次失焦 selfCalls=%d dependCalls=%d, want 4/2", selfCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "自身失败", 1)
		formRulesCheckField(t, tt, "自身依赖", true, "自身失败")
		formBlurExpectErrors(t, inst, []string{"自身失败"})
	})
}

// TestFormItemValidateTriggerDuplicateLabelByIndex：重复 Label 各按 items 下标
// 存储与评估；混合逐项 trigger（idx0 Blur / idx1 OnSubmit / idx2 Blur）互不串台；
// Form onBlur 下 idx0 OnSubmit 反向项与 idx1 Inherit/Blur 项仍按 index 独立。
func TestFormItemValidateTriggerDuplicateLabelByIndex(t *testing.T) {
	t.Run("form-default-mixed-triggers", func(t *testing.T) {
		v0, v1, other := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		v0Calls, v1Calls, otherCalls := 0, 0, 0
		rule0Calls, rule1Calls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 460, func() {
			Form([]FormItemConfig{
				{
					Label: "重复字段", Help: "重复帮助",
					Rules: []FormRule{{Validator: func(v string) string {
						rule0Calls++
						if v == "" {
							return "第一项错误"
						}
						return ""
					}}},
					Value:           func() string { v0Calls++; return v0.Get() },
					Child:           func() { Input(v0, InputPlaceholder("输入一")) },
					ValidateTrigger: FormValidateTriggerBlur,
				},
				{
					Label: "重复字段", Help: "重复帮助",
					Rules: []FormRule{{Validator: func(v string) string {
						rule1Calls++
						if v == "" {
							return "第二项错误"
						}
						return ""
					}}},
					Value:           func() string { v1Calls++; return v1.Get() },
					Child:           func() { Input(v1, InputPlaceholder("输入二")) },
					ValidateTrigger: FormValidateTriggerOnSubmit,
				},
				{
					Label: "其他字段", Help: "其他帮助",
					Rules:           []FormRule{{Required: true, Message: "其他必填"}},
					Value:           func() string { otherCalls++; return other.Get() },
					Child:           func() { Input(other, InputPlaceholder("其他输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				},
			}, FormController(inst))
			formBlurBlank()
		})
		fields := formBlurFieldsNamed(tt, "重复字段")
		if len(fields) != 2 {
			t.Fatalf("应有两个同名读屏输入框，实际 %d", len(fields))
		}
		formBlurExpectErrors(t, inst, []string{"", "", ""})

		// 输入一 → 输入二：idx0(Blur) 失焦校验写 idx0；idx1(OnSubmit) 不失焦校验。
		formBlurClick(t, tt, "输入一")
		formBlurClick(t, tt, "输入二")
		if v0Calls != 1 || rule0Calls != 1 || v1Calls != 0 || rule1Calls != 0 {
			t.Fatalf("输入一失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 1/1/0/0",
				v0Calls, rule0Calls, v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 1)
		formBlurExpectCount(t, tt, "第二项错误", 0)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "", ""})
		fields = formBlurFieldsNamed(tt, "重复字段")
		if !fields[0].Invalid || fields[0].Description != "第一项错误" ||
			fields[1].Invalid || fields[1].Description != "重复帮助" {
			t.Fatalf("重复字段读屏态=%+v，want 仅第一项 Invalid/第一项错误", fields)
		}

		// 输入二 → 空白：idx1 OnSubmit 离开仍不校验；idx0 错误保留。
		formBlurLeave(t, tt)
		if v0Calls != 1 || rule0Calls != 1 || v1Calls != 0 || rule1Calls != 0 {
			t.Fatalf("输入二(OnSubmit)失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 1/1/0/0",
				v0Calls, rule0Calls, v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 1)
		formBlurExpectCount(t, tt, "第二项错误", 0)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "", ""})

		// 其他字段(Blur) 失焦：只写 idx2，不影响重复项。
		formBlurClick(t, tt, "其他输入")
		formBlurLeave(t, tt)
		if otherCalls != 1 || v0Calls != 1 || v1Calls != 0 {
			t.Fatalf("其他字段失焦 calls other=%d v0=%d v1=%d, want 1/1/0", otherCalls, v0Calls, v1Calls)
		}
		formBlurExpectCount(t, tt, "其他必填", 1)
		formBlurExpectCount(t, tt, "第一项错误", 1)
		formBlurExpectCount(t, tt, "第二项错误", 0)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "", "其他必填"})

		// 显式 ValidateField(1)：OnSubmit 的 idx1 立即校验并写自己的错误，不串台。
		if got := inst.ValidateField(1); got != "第二项错误" {
			t.Fatalf("ValidateField(1)=%q, want 第二项错误", got)
		}
		formBlurFrames(tt)
		if v0Calls != 1 || rule0Calls != 1 || v1Calls != 1 || rule1Calls != 1 {
			t.Fatalf("ValidateField(1) calls v0=%d rule0=%d v1=%d rule1=%d, want 1/1/1/1",
				v0Calls, rule0Calls, v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 1)
		formBlurExpectCount(t, tt, "第二项错误", 1)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误", "其他必填"})
		fields = formBlurFieldsNamed(tt, "重复字段")
		if !fields[0].Invalid || fields[0].Description != "第一项错误" ||
			!fields[1].Invalid || fields[1].Description != "第二项错误" {
			t.Fatalf("显式校验后重复字段读屏态=%+v，want 各按 index 错误", fields)
		}

		// 改 idx1 值不清旧错；失焦（OnSubmit 无回调）仍不重算/不清错。
		formBlurClick(t, tt, "输入二")
		tt.Type("乙")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if v1.Get() != "乙" || v1Calls != 1 || rule1Calls != 1 {
			t.Fatalf("输入二改值/失焦不应重算: val=%q v1=%d rule1=%d, want 乙/1/1", v1.Get(), v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第二项错误", 1)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误", "其他必填"})
	})

	t.Run("form-onblur-reverse-and-inherit-duplicates", func(t *testing.T) {
		v0, v1 := ui.NewSignal(""), ui.NewSignal("")
		v0Calls, v1Calls := 0, 0
		rule0Calls, rule1Calls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{
				{
					Label: "重复字段", Help: "重复帮助",
					Rules: []FormRule{{Validator: func(v string) string {
						rule0Calls++
						if v == "" {
							return "第一项错误"
						}
						return ""
					}}},
					Value:           func() string { v0Calls++; return v0.Get() },
					Child:           func() { Input(v0, InputPlaceholder("输入一")) },
					ValidateTrigger: FormValidateTriggerOnSubmit,
				},
				{
					Label: "重复字段", Help: "重复帮助",
					Rules: []FormRule{{Validator: func(v string) string {
						rule1Calls++
						if v == "" {
							return "第二项错误"
						}
						return ""
					}}},
					Value:           func() string { v1Calls++; return v1.Get() },
					Child:           func() { Input(v1, InputPlaceholder("输入二")) },
					ValidateTrigger: FormValidateTriggerInherit,
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		formBlurExpectErrors(t, inst, []string{"", ""})

		// idx0 OnSubmit 反向：失焦不校验；idx1 Inherit：失焦校验只写 idx1。
		formBlurClick(t, tt, "输入一")
		formBlurLeave(t, tt)
		if v0Calls != 0 || rule0Calls != 0 || v1Calls != 0 || rule1Calls != 0 {
			t.Fatalf("idx0 OnSubmit 失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 0/0/0/0",
				v0Calls, rule0Calls, v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 0)
		formBlurExpectCount(t, tt, "第二项错误", 0)
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 使用 placeholder 点击聚焦 idx1（唯一 placeholder），避免重名读屏歧义。
		formBlurClick(t, tt, "输入二")
		formBlurLeave(t, tt)
		if v0Calls != 0 || rule0Calls != 0 || v1Calls != 1 || rule1Calls != 1 {
			t.Fatalf("idx1 Inherit 失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 0/0/1/1",
				v0Calls, rule0Calls, v1Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 0)
		formBlurExpectCount(t, tt, "第二项错误", 1)
		formBlurExpectErrors(t, inst, []string{"", "第二项错误"})
		fields := formBlurFieldsNamed(tt, "重复字段")
		if fields[0].Invalid || fields[0].Description != "重复帮助" ||
			!fields[1].Invalid || fields[1].Description != "第二项错误" {
			t.Fatalf("重复字段读屏态=%+v，want 第一项正常/第二项 Invalid 第二项错误", fields)
		}

		// 显式 ValidateField(0) 写 idx0；失焦 idx0（OnSubmit）不校验、不清错；idx1 保留。
		if got := inst.ValidateField(0); got != "第一项错误" {
			t.Fatalf("ValidateField(0)=%q, want 第一项错误", got)
		}
		formBlurFrames(tt)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误"})
		formRulesCheckField(t, tt, "重复字段", true, "第一项错误") // 首个同名读屏框应显示 idx0 错误
		formBlurClick(t, tt, "输入一")
		tt.Type("甲")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if v0.Get() != "甲" || v0Calls != 1 || rule0Calls != 1 || rule1Calls != 1 {
			t.Fatalf("idx0 显式置错后失焦不应重算: val=%q v0=%d rule0=%d rule1=%d, want 甲/1/1/1",
				v0.Get(), v0Calls, rule0Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 1)
		formBlurExpectCount(t, tt, "第二项错误", 1)
		formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误"})

		// 再显式校验 idx0（值合法）清 idx0；失焦仍不清，idx1 错误保留。
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("合法值 ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		if v0Calls != 2 || rule0Calls != 2 || rule1Calls != 1 {
			t.Fatalf("再次 ValidateField(0) calls v0=%d rule0=%d rule1=%d, want 2/2/1", v0Calls, rule0Calls, rule1Calls)
		}
		formBlurExpectCount(t, tt, "第一项错误", 0)
		formBlurExpectCount(t, tt, "第二项错误", 1)
		formBlurExpectErrors(t, inst, []string{"", "第二项错误"})
	})
}

// TestFormItemValidateTriggerExternalInvalidPriority：逐项 Blur 项的静态
// Invalid/InvalidText 与 InvalidSignal 动态外部错误仍优先于规则错误显示；
// 失焦只写规则错误快照/信号、不改外部状态；外部解除后规则错误恢复；Help 仅在
// 无任何错误时显示；初始外部错误不触发 Value/规则评估。
func TestFormItemValidateTriggerExternalInvalidPriority(t *testing.T) {
	ext := ui.NewSignal(false)
	valA, valB := ui.NewSignal(""), ui.NewSignal("")
	callsA, callsB := 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 420, func() {
		Form([]FormItemConfig{
			{
				Label: "静态外部", Invalid: true, InvalidText: "静态错误", Help: "静态帮助",
				Rules:           []FormRule{{Required: true, Message: "规则错误A"}},
				Value:           func() string { callsA++; return valA.Get() },
				Child:           func() { Input(valA, InputPlaceholder("静态输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			},
			{
				Label:         "动态外部",
				InvalidSignal: ext, InvalidText: "外部错误B", Help: "动态帮助",
				Rules: []FormRule{{Validator: func(v string) string {
					if v == "ok" {
						return ""
					}
					return "规则错误B"
				}}},
				Value:           func() string { callsB++; return valB.Get() },
				Child:           func() { Input(valB, InputPlaceholder("动态输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			},
		}, FormController(inst))
		formBlurBlank()
	})

	// 初始：静态外部错误显示但无规则评估/Value；动态外部显示帮助。
	formRulesCheckField(t, tt, "静态外部", true, "静态错误")
	formRulesCheckField(t, tt, "动态外部", false, "动态帮助")
	formBlurExpectCount(t, tt, "静态错误", 1)
	formBlurExpectCount(t, tt, "规则错误A", 0)
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formBlurExpectErrors(t, inst, []string{"", ""})
	if callsA != 0 || callsB != 0 {
		t.Fatalf("初始不应校验: callsA=%d callsB=%d", callsA, callsB)
	}

	// 静态外部项失焦：规则错误写入快照但界面/读屏仍静态错误优先。
	formBlurClickInput(t, tt, "静态外部")
	formBlurLeave(t, tt)
	if callsA != 1 {
		t.Fatalf("静态外部失焦 Value=%d, want 1", callsA)
	}
	formBlurExpectCount(t, tt, "静态错误", 1)
	formBlurExpectCount(t, tt, "规则错误A", 0)
	formRulesCheckField(t, tt, "静态外部", true, "静态错误")
	formBlurExpectErrors(t, inst, []string{"规则错误A", ""})

	// 动态外部项失焦：规则错误 B 显示；外部 InvalidSignal=true 时外部优先。
	formBlurClickInput(t, tt, "动态外部")
	formBlurLeave(t, tt)
	if callsB != 1 {
		t.Fatalf("动态外部失焦 Value=%d, want 1", callsB)
	}
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formRulesCheckField(t, tt, "动态外部", true, "规则错误B")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "规则错误B"})

	ext.Set(true)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "外部错误B", 1)
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formRulesCheckField(t, tt, "动态外部", true, "外部错误B")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "规则错误B"})
	if callsB != 1 {
		t.Fatalf("切换外部 InvalidSignal 不应重算: callsB=%d, want 1", callsB)
	}
	ext.Set(false)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formBlurExpectCount(t, tt, "外部错误B", 0)
	formRulesCheckField(t, tt, "动态外部", true, "规则错误B")

	// 改值不清错；再次失焦通过清错并恢复 Help。
	valB.Set("ok")
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formBlurClickInput(t, tt, "动态外部")
	formBlurLeave(t, tt)
	if callsB != 2 {
		t.Fatalf("动态外部再次失焦 Value=%d, want 2", callsB)
	}
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formRulesCheckField(t, tt, "动态外部", false, "动态帮助")
	formBlurExpectErrors(t, inst, []string{"规则错误A", ""})
}

// TestFormItemValidateTriggerPopupRegression：逐项 Blur 在 Form 默认下同样启用
// R17 弹层防护：打开字段 Picker Popup 不早触发失焦校验/不读 Value，取消关闭
// 焦点归还触发按钮后再真实移出才校验。Form 位于 Popup 内时：逐项 Blur 字段
// A→B(Input) 切换仍真实失焦校验 A；OnSubmit 字段 B 失焦不校验，但在弹层内点
// 提交按钮仍立即校验全部。
func TestFormItemValidateTriggerPopupRegression(t *testing.T) {
	t.Run("itemblr-picker-popup-no-early-validation", func(t *testing.T) {
		open := ui.NewSignal(false)
		cityIndex := ui.NewSignal(0)
		chosen := ui.NewSignal(false)
		valueCalls := 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 500, func() {
			Form([]FormItemConfig{{
				Label: "城市", Help: "城市帮助",
				Rules: []FormRule{{Required: true, Message: "请选择城市"}},
				Value: func() string {
					valueCalls++
					if chosen.Get() {
						return "上海"
					}
					return ""
				},
				Child:           func() { Button("选择城市", ButtonOnClick(func() { open.Set(true) })) },
				ValidateTrigger: FormValidateTriggerBlur,
			}}, FormController(inst))
			Popup(open, func() {
				Picker(cityIndex, []string{"北京", "上海", "广州"},
					PickerTitle("城市选择"), PickerOnClose(func() { open.Set(false) }))
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurExpectCount(t, tt, "城市帮助", 1)
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		formBlurClick(t, tt, "选择城市")
		formBlurWait(tt)
		if !open.Get() || valueCalls != 0 {
			t.Fatalf("打开 Picker 弹层不应失焦校验: open=%v valueCalls=%d, want true/0", open.Get(), valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		formBlurClick(t, tt, "取消")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("取消后 Picker Popup 应关闭")
		}
		if !tt.Focused("选择城市") {
			t.Fatal("取消关闭后焦点应归还触发按钮")
		}
		if valueCalls != 0 {
			t.Fatalf("取消关闭不应校验: valueCalls=%d, want 0", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("关闭后移出字段 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 1)
		formBlurExpectErrors(t, inst, []string{"请选择城市"})
		if tt.HasText("城市帮助") {
			t.Fatal("规则错误显示时城市帮助应让位")
		}
	})

	t.Run("form-in-popup-item-blur-and-onsubmit", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		submits, failed := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 560, func() {
			Button("打开表单弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				Form([]FormItemConfig{
					{
						Label: "弹层字段A", Help: "弹层帮助A",
						Rules:           []FormRule{{Required: true, Message: "弹层A必填"}},
						Value:           func() string { aCalls++; return a.Get() },
						Child:           func() { Input(a, InputPlaceholder("弹层A输入")) },
						ValidateTrigger: FormValidateTriggerBlur,
					},
					{
						Label: "弹层字段B", Help: "弹层帮助B",
						Rules:           []FormRule{{Required: true, Message: "弹层B必填"}},
						Value:           func() string { bCalls++; return b.Get() },
						Child:           func() { Input(b, InputPlaceholder("弹层B输入")) },
						ValidateTrigger: FormValidateTriggerOnSubmit,
					},
				}, FormController(inst),
					FormFooterSubmit(func(submit func()) {
						Button("提交按钮", ButtonColor(ColorPrimary), ButtonOnClick(submit))
					}),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }))
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClick(t, tt, "打开表单弹层")
		formBlurWait(tt)
		if !open.Get() || !formRulesField(t, tt, "弹层字段A").Focused {
			t.Fatalf("打开 Form-in-Popup 后应聚焦字段 A: open=%v", open.Get())
		}
		if aCalls != 0 || bCalls != 0 {
			t.Fatalf("打开弹层不应校验: a=%d b=%d, want 0/0", aCalls, bCalls)
		}
		formBlurExpectErrors(t, inst, []string{"", ""})

		// A(Blur) → B(OnSubmit) 同 Form 行切换：A 真实失焦校验；B OnSubmit 不校验。
		formBlurClickInput(t, tt, "弹层字段B")
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("弹层内 A→B 切换 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurExpectCount(t, tt, "弹层B必填", 0)
		formRulesCheckField(t, tt, "弹层字段A", true, "弹层A必填")
		formRulesCheckField(t, tt, "弹层字段B", false, "弹层帮助B")
		formBlurExpectErrors(t, inst, []string{"弹层A必填", ""})

		// B→A 切换：B(OnSubmit) 失焦不校验；A 旧错保留。
		formBlurClickInput(t, tt, "弹层字段A")
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("弹层内 B→A 切换 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurExpectCount(t, tt, "弹层B必填", 0)
		formBlurExpectErrors(t, inst, []string{"弹层A必填", ""})

		// 弹层内提交：立即校验全部（含 OnSubmit 的 B），失败回调一次。
		formBlurClick(t, tt, "提交按钮")
		if failed != 1 || submits != 0 || aCalls != 2 || bCalls != 1 {
			t.Fatalf("弹层内提交 failed=%d submits=%d a=%d b=%d, want 1/0/2/1", failed, submits, aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurExpectCount(t, tt, "弹层B必填", 1)
		formBlurExpectErrors(t, inst, []string{"弹层A必填", "弹层B必填"})
	})
}

// TestFormItemValidateTriggerDisabledNoRulesAndNilValue：Disabled 字段与无规则
// （Rules 空且 DependValidate nil，即使 Value 非 nil）项在任何 trigger 下都不
// 挂失焦回调、不因失焦读 Value；仍保留旧无规则提交路径。Rules 非空但 Value nil
// 的项仍属参与校验（ruleErrs 非 nil；value 按 "" 处理），Blur 模式下失焦仍评估。
func TestFormItemValidateTriggerDisabledNoRulesAndNilValue(t *testing.T) {
	t.Run("no-rules-item-never-attaches", func(t *testing.T) {
		noRule := ui.NewSignal("")
		noRuleCalls, submits := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{{
				Label: "无规则", Help: "无规则帮助",
				Value:           func() string { noRuleCalls++; return noRule.Get() },
				Child:           func() { Input(noRule, InputPlaceholder("无规则输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			}},
				FormController(inst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "无规则", false, "无规则帮助")
		formBlurClickInput(t, tt, "无规则")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if noRuleCalls != 0 {
			t.Fatalf("无规则项即使显式 Blur 也不应因失焦读 Value: noRuleCalls=%d, want 0", noRuleCalls)
		}
		formRulesCheckField(t, tt, "无规则", false, "无规则帮助")
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("无规则项 ValidateFields()=%v, want nil", got)
		}
		formBlurClick(t, tt, "提交")
		if submits != 1 || noRuleCalls != 0 {
			t.Fatalf("无规则旧提交路径异常: submits=%d noRuleCalls=%d, want 1/0", submits, noRuleCalls)
		}
	})

	t.Run("disabled-item-blur-no-validation", func(t *testing.T) {
		disabled := ui.NewSignal("")
		disabledCalls := 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "禁用字段", Help: "禁用帮助",
				Rules:           []FormRule{{Required: true, Message: "禁用必填"}},
				Value:           func() string { disabledCalls++; return disabled.Get() },
				Child:           func() { Input(disabled, InputPlaceholder("禁用输入"), InputDisabled(true)) },
				ValidateTrigger: FormValidateTriggerBlur,
			}}, FormController(inst))
			formBlurBlank()
		})
		info, ok := tt.AccessByRole(ui.RoleTextField, "禁用字段")
		if !ok {
			t.Fatal("读屏树应能定位禁用字段")
		}
		if info.Focusable {
			t.Fatalf("禁用字段不应 Focusable: %+v", info)
		}
		tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if disabledCalls != 0 {
			t.Fatalf("禁用字段不应因失焦读 Value: disabledCalls=%d, want 0", disabledCalls)
		}
		formBlurExpectCount(t, tt, "禁用必填", 0)
		formRulesCheckField(t, tt, "禁用字段", false, "禁用帮助")
		formBlurExpectErrors(t, inst, []string{""})
		// 显式校验仍可校验禁用字段（Disabled 只阻止聚焦/失焦，不跳过规则）。
		if got := inst.ValidateField(0); got != "禁用必填" {
			t.Fatalf("禁用字段 ValidateField(0)=%q, want 禁用必填", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "禁用必填", 1)
		formBlurExpectErrors(t, inst, []string{"禁用必填"})
	})

	t.Run("rules-with-nil-value-participates", func(t *testing.T) {
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "无值字段", Help: "无值帮助",
				Rules:           []FormRule{{Required: true, Message: "无值必填"}},
				Child:           func() { Input(ui.NewSignal(""), InputPlaceholder("无值输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			}}, FormController(inst))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "无值字段", false, "无值帮助")
		formBlurClickInput(t, tt, "无值字段")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "无值必填", 1)
		formRulesCheckField(t, tt, "无值字段", true, "无值必填")
		formBlurExpectErrors(t, inst, []string{"无值必填"})
	})
}

// TestFormItemValidateTriggerRebuildAndStale：逐项 Blur（Form 默认）在 ui.Dynamic
// 重建、主题切换重建、ui.Show 卸载再显示后均创建新 ruleErrs/绑定、错误归零、
// 旧绑定关闭；迟到的旧行失焦回调不读旧 Value、不写新构建/界面；新构建可正常
// 逐项失焦校验。
func TestFormItemValidateTriggerRebuildAndStale(t *testing.T) {
	t.Run("dynamic-rebuild-resets-and-stale", func(t *testing.T) {
		stage := ui.NewSignal(0)
		inst := NewFormInstance()
		val0, val1 := ui.NewSignal(""), ui.NewSignal("")
		oldCalls, newCalls := 0, 0
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					Form([]FormItemConfig{{
						Label: "动态字段", Help: "帮助一",
						Rules:           []FormRule{{Required: true, Message: "动态必填"}},
						Value:           func() string { oldCalls++; return val0.Get() },
						Child:           func() { Input(val0, InputPlaceholder("动态输入")) },
						ValidateTrigger: FormValidateTriggerBlur,
					}}, FormController(inst))
					return
				}
				Form([]FormItemConfig{{
					Label: "动态字段", Help: "帮助二",
					Rules:           []FormRule{{Required: true, Message: "动态必填"}},
					Value:           func() string { newCalls++; return val1.Get() },
					Child:           func() { Input(val1, InputPlaceholder("动态输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				}}, FormController(inst))
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		if oldBinding == nil {
			t.Fatal("初始构建应绑定控制器")
		}
		formRulesCheckField(t, tt, "动态字段", false, "帮助一")
		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("首次失焦 calls old=%d new=%d, want 1/0", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formBlurExpectErrors(t, inst, []string{"动态必填"})

		stage.Set(1)
		formBlurFrames(tt)
		if !oldBinding.closed.Load() {
			t.Fatal("Dynamic 重建后旧绑定应已关闭")
		}
		formBlurExpectCount(t, tt, "动态必填", 0)
		formRulesCheckField(t, tt, "动态字段", false, "帮助二")
		formBlurExpectErrors(t, inst, []string{""})
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("重建本身不应校验: old=%d new=%d, want 1/0", oldCalls, newCalls)
		}
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("旧迟到回调不应执行: old=%d new=%d, want 1/0", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 0)
		formBlurExpectErrors(t, inst, []string{""})

		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 1 || newCalls != 1 {
			t.Fatalf("新构建失焦 calls old=%d new=%d, want 1/1", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formRulesCheckField(t, tt, "动态字段", true, "动态必填")
		formBlurExpectErrors(t, inst, []string{"动态必填"})

		stage.Set(0)
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "动态必填", 0)
		formRulesCheckField(t, tt, "动态字段", false, "帮助一")
		formBlurExpectErrors(t, inst, []string{""})
		if oldCalls != 1 || newCalls != 1 {
			t.Fatalf("再次重建不应校验: old=%d new=%d, want 1/1", oldCalls, newCalls)
		}
		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 2 || newCalls != 1 {
			t.Fatalf("重建回旧分支失焦 calls old=%d new=%d, want 2/1", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formBlurExpectErrors(t, inst, []string{"动态必填"})
	})

	t.Run("theme-rebuild-resets-and-stale", func(t *testing.T) {
		rev := ui.NewSignal(0)
		inst := NewFormInstance()
		val := ui.NewSignal("")
		valueCalls := 0
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.DynamicOn(rev.Get, func(v int) {
				if v == 0 {
					Apply(Light())
				} else {
					Apply(Dark())
				}
				Form([]FormItemConfig{{
					Label: "主题字段", Help: "主题帮助",
					Rules:           []FormRule{{Required: true, Message: "主题必填"}},
					Value:           func() string { valueCalls++; return val.Get() },
					Child:           func() { Input(val, InputPlaceholder("主题输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				}}, FormController(inst))
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		formBlurClickInput(t, tt, "主题字段")
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("亮色失焦 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 1)
		formBlurExpectErrors(t, inst, []string{"主题必填"})

		rev.Set(1)
		formBlurFrames(tt)
		tt.Frame()
		if !oldBinding.closed.Load() {
			t.Fatal("主题重建后旧绑定应已关闭")
		}
		formBlurExpectCount(t, tt, "主题必填", 0)
		formRulesCheckField(t, tt, "主题字段", false, "主题帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 1 {
			t.Fatalf("主题重建不应校验: valueCalls=%d, want 1", valueCalls)
		}
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		if valueCalls != 1 {
			t.Fatalf("旧迟到回调不应读 Value: valueCalls=%d, want 1", valueCalls)
		}
		formBlurClickInput(t, tt, "主题字段")
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("暗色失焦 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 1)
		formBlurExpectErrors(t, inst, []string{"主题必填"})

		rev.Set(0)
		formBlurFrames(tt)
		tt.Frame()
		formBlurExpectCount(t, tt, "主题必填", 0)
		formRulesCheckField(t, tt, "主题字段", false, "主题帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 2 {
			t.Fatalf("切回亮色不应校验: valueCalls=%d, want 2", valueCalls)
		}
		formBlurClickInput(t, tt, "主题字段")
		formBlurLeave(t, tt)
		if valueCalls != 3 {
			t.Fatalf("切回亮色后失焦 Value=%d, want 3", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 1)
		formBlurExpectErrors(t, inst, []string{"主题必填"})
	})

	t.Run("show-hide-unmount-stale", func(t *testing.T) {
		open := ui.NewSignal(true)
		inst := NewFormInstance()
		val := ui.NewSignal("")
		valueCalls := 0
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.Show(open.Get, func() {
				Form([]FormItemConfig{{
					Label: "显隐字段", Help: "显隐帮助",
					Rules:           []FormRule{{Required: true, Message: "显隐必填"}},
					Value:           func() string { valueCalls++; return val.Get() },
					Child:           func() { Input(val, InputPlaceholder("显隐输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				}}, FormController(inst))
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		if oldBinding == nil {
			t.Fatal("显示时应有绑定")
		}
		formBlurClickInput(t, tt, "显隐字段")
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("显示时失焦 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "显隐必填", 1)
		formBlurExpectErrors(t, inst, []string{"显隐必填"})

		open.Set(false)
		if !oldBinding.closed.Load() {
			t.Fatal("ui.Show(false) 后旧绑定应已关闭")
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("隐藏后应已解绑: GetFieldsError()=%v, want nil", errs)
		}
		formBlurFrames(tt)
		if tt.HasText("显隐必填") || tt.HasText("显隐字段") {
			t.Fatalf("隐藏后旧 Form 不应残留: texts=%q", tt.Texts())
		}
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("卸载后旧回调/点击不应再读 Value: valueCalls=%d, want 1", valueCalls)
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("卸载后旧回调不应重新绑定: %v", errs)
		}

		open.Set(true)
		formBlurFrames(tt)
		formRulesCheckField(t, tt, "显隐字段", false, "显隐帮助")
		formBlurExpectCount(t, tt, "显隐必填", 0)
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 1 {
			t.Fatalf("重新显示不应校验: valueCalls=%d, want 1", valueCalls)
		}
		formBlurClickInput(t, tt, "显隐字段")
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("重新显示后失焦 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "显隐必填", 1)
		formRulesCheckField(t, tt, "显隐字段", true, "显隐必填")
		formBlurExpectErrors(t, inst, []string{"显隐必填"})
	})
}

// TestFormItemValidateTriggerRequiredMarkCoexist：逐项 Blur 与 FormRequiredMarkStyle
// 共存：TextRequired 文字标记在失焦校验前后保持显示与位置，不被规则错误/Invalid
// 影响，不进入读屏名；字段读屏名仍为 Label。
func TestFormItemValidateTriggerRequiredMarkCoexist(t *testing.T) {
	val := ui.NewSignal("")
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Required: true, Help: "姓名帮助",
			Rules:           []FormRule{{Required: true, Message: "姓名必填"}},
			Value:           func() string { return val.Get() },
			Child:           func() { Input(val, InputPlaceholder("姓名输入")) },
			ValidateTrigger: FormValidateTriggerBlur,
		}}, FormController(inst),
			FormRequiredMarkStyle(FormRequiredMarkTextRequired))
		formBlurBlank()
	})
	mark0 := formFeedbackMustFind(t, tt, "(必填)")
	if formRulesCountText(tt, "(必填)") != 1 {
		t.Fatalf("TextRequired 应显示一次 (必填): texts=%q", tt.Texts())
	}
	formRulesCheckField(t, tt, "姓名", false, "姓名帮助")
	formBlurExpectErrors(t, inst, []string{""})
	formBlurClickInput(t, tt, "姓名")
	formBlurLeave(t, tt)
	formBlurExpectCount(t, tt, "姓名必填", 1)
	formRulesCheckField(t, tt, "姓名", true, "姓名必填")
	formBlurExpectErrors(t, inst, []string{"姓名必填"})
	if formRulesCountText(tt, "(必填)") != 1 {
		t.Fatalf("失焦规则错误后必填标记仍应显示一次: texts=%q", tt.Texts())
	}
	mark1 := formFeedbackMustFind(t, tt, "(必填)")
	formFeedbackNear(t, mark1.X, mark0.X, 1, "文字标记 X 不因规则错误移动")
	formFeedbackNear(t, mark1.Y, mark0.Y, 1, "文字标记 Y 不因规则错误移动")
	if tt.HasText("姓名帮助") {
		t.Fatal("规则错误显示时 Help 应让位，但必填标记保留")
	}
	for _, ai := range tt.AccessAll() {
		if ai.Name == "(必填)" || ai.Name == "姓名 (必填)" {
			t.Fatalf("文字标记不应进入读屏名: %+v", ai)
		}
	}
	if field := formRulesField(t, tt, "姓名"); field.Name != "姓名" {
		t.Fatalf("字段读屏名不应被标记污染: %+v", field)
	}
}

// TestFormItemValidateTriggerReentrantSequence：逐项 Blur 评估的 Validator 内同步
// 重入 ValidateField / ValidateFields / ResetFields 不死锁；嵌套/后续操作序号
// 更大，较早外层失焦结果不写快照/界面；下一次失焦仍正常。
func TestFormItemValidateTriggerReentrantSequence(t *testing.T) {
	for _, method := range []string{"ValidateField", "ValidateFields", "ResetFields"} {
		t.Run(method, func(t *testing.T) {
			inst := NewFormInstance()
			input := ui.NewSignal("")
			valueCalls, validatorCalls := 0, 0
			reentered := false
			tt := newFormBlurTester(t, 390, 360, func() {
				Form([]FormItemConfig{{
					Label: "重入失焦", Help: "重入帮助",
					Rules: []FormRule{{Validator: func(string) string {
						validatorCalls++
						if !reentered {
							reentered = true
							switch method {
							case "ValidateField":
								inst.ValidateField(0)
							case "ValidateFields":
								inst.ValidateFields()
							case "ResetFields":
								inst.ResetFields()
							}
						}
						if validatorCalls == 1 {
							return "外层失焦错误"
						}
						return ""
					}}},
					Value:           func() string { valueCalls++; return input.Get() },
					Child:           func() { Input(input, InputPlaceholder("重入输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				}}, FormController(inst))
				formBlurBlank()
			})
			formBlurClickInput(t, tt, "重入失焦")
			formBlurLeave(t, tt)
			formBlurFrames(tt)
			wantValue, wantValidator := 2, 2
			if method == "ResetFields" {
				wantValue, wantValidator = 1, 1
			}
			if valueCalls != wantValue || validatorCalls != wantValidator {
				t.Fatalf("重入 %s 后 calls value=%d validator=%d, want %d/%d",
					method, valueCalls, validatorCalls, wantValue, wantValidator)
			}
			formBlurExpectCount(t, tt, "外层失焦错误", 0)
			formRulesCheckField(t, tt, "重入失焦", false, "重入帮助")
			formBlurExpectErrors(t, inst, []string{""})

			formBlurClickInput(t, tt, "重入失焦")
			formBlurLeave(t, tt)
			formBlurFrames(tt)
			if valueCalls != wantValue+1 || validatorCalls != wantValidator+1 {
				t.Fatalf("再次失焦 calls value=%d validator=%d, want %d/%d",
					valueCalls, validatorCalls, wantValue+1, wantValidator+1)
			}
			formBlurExpectCount(t, tt, "外层失焦错误", 0)
			formRulesCheckField(t, tt, "重入失焦", false, "重入帮助")
			formBlurExpectErrors(t, inst, []string{""})
		})
	}
}

// TestFormItemValidateTriggerMultiFormIsolation：逐项覆盖只在本次 Form 构建生效，
// 不写全局。同窗两个 Form：Form1 默认（甲 Blur 校验、甲继承不校验）；Form2 开
// Form 级 onBlur（乙反向 OnSubmit 不校验、乙继承按 Form2 onBlur 校验）。四个
// 字段的失焦结果/Value 次数/快照互不串台、互不污染。
func TestFormItemValidateTriggerMultiFormIsolation(t *testing.T) {
	aBlurVal, aInheritVal := ui.NewSignal(""), ui.NewSignal("")
	bRevVal, bInheritVal := ui.NewSignal(""), ui.NewSignal("")
	aBlurCalls, aInheritCalls, bRevCalls, bInheritCalls := 0, 0, 0, 0
	inst1, inst2 := NewFormInstance(), NewFormInstance()
	tt := newFormBlurTester(t, 390, 560, func() {
		Form([]FormItemConfig{
			{
				Label: "隔离甲失焦", Help: "隔离甲帮助",
				Rules:           []FormRule{{Required: true, Message: "隔离甲必填"}},
				Value:           func() string { aBlurCalls++; return aBlurVal.Get() },
				Child:           func() { Input(aBlurVal, InputPlaceholder("隔离甲失焦输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			},
			{
				Label: "隔离甲继承", Help: "隔离甲继承帮助",
				Rules:           []FormRule{{Required: true, Message: "隔离甲继承必填"}},
				Value:           func() string { aInheritCalls++; return aInheritVal.Get() },
				Child:           func() { Input(aInheritVal, InputPlaceholder("隔离甲继承输入")) },
				ValidateTrigger: FormValidateTriggerInherit,
			},
		}, FormController(inst1))
		Form([]FormItemConfig{
			{
				Label: "隔离乙反向", Help: "隔离乙反向帮助",
				Rules:           []FormRule{{Required: true, Message: "隔离乙反向必填"}},
				Value:           func() string { bRevCalls++; return bRevVal.Get() },
				Child:           func() { Input(bRevVal, InputPlaceholder("隔离乙反向输入")) },
				ValidateTrigger: FormValidateTriggerOnSubmit,
			},
			{
				Label: "隔离乙继承", Help: "隔离乙继承帮助",
				Rules:           []FormRule{{Required: true, Message: "隔离乙继承必填"}},
				Value:           func() string { bInheritCalls++; return bInheritVal.Get() },
				Child:           func() { Input(bInheritVal, InputPlaceholder("隔离乙继承输入")) },
				ValidateTrigger: FormValidateTriggerInherit,
			},
		}, FormController(inst2), FormValidateTriggerOnBlur())
		formBlurBlank()
	})
	formBlurExpectErrors(t, inst1, []string{"", ""})
	formBlurExpectErrors(t, inst2, []string{"", ""})

	// Form1 甲显式 Blur：校验；其余不受影响。
	formBlurClickInput(t, tt, "隔离甲失焦")
	formBlurLeave(t, tt)
	if aBlurCalls != 1 || aInheritCalls != 0 || bRevCalls != 0 || bInheritCalls != 0 {
		t.Fatalf("隔离甲失焦 calls %d/%d/%d/%d, want 1/0/0/0", aBlurCalls, aInheritCalls, bRevCalls, bInheritCalls)
	}
	formBlurExpectCount(t, tt, "隔离甲必填", 1)
	formBlurExpectErrors(t, inst1, []string{"隔离甲必填", ""})
	formBlurExpectErrors(t, inst2, []string{"", ""})

	// Form1 甲继承：Form1 默认无 onBlur，不校验。
	formBlurClickInput(t, tt, "隔离甲继承")
	formBlurLeave(t, tt)
	if aBlurCalls != 1 || aInheritCalls != 0 || bRevCalls != 0 || bInheritCalls != 0 {
		t.Fatalf("隔离甲继承失焦 calls %d/%d/%d/%d, want 1/0/0/0", aBlurCalls, aInheritCalls, bRevCalls, bInheritCalls)
	}
	formBlurExpectCount(t, tt, "隔离甲继承必填", 0)
	formRulesCheckField(t, tt, "隔离甲继承", false, "隔离甲继承帮助")
	formBlurExpectErrors(t, inst1, []string{"隔离甲必填", ""})

	// Form2 乙反向 OnSubmit：即使 Form2 开 onBlur 也不校验。
	formBlurClickInput(t, tt, "隔离乙反向")
	formBlurLeave(t, tt)
	if aBlurCalls != 1 || aInheritCalls != 0 || bRevCalls != 0 || bInheritCalls != 0 {
		t.Fatalf("隔离乙反向失焦 calls %d/%d/%d/%d, want 1/0/0/0", aBlurCalls, aInheritCalls, bRevCalls, bInheritCalls)
	}
	formBlurExpectCount(t, tt, "隔离乙反向必填", 0)
	formRulesCheckField(t, tt, "隔离乙反向", false, "隔离乙反向帮助")
	formBlurExpectErrors(t, inst2, []string{"", ""})

	// Form2 乙继承：Form2 级 onBlur 生效 → 校验；不污染 Form1。
	formBlurClickInput(t, tt, "隔离乙继承")
	formBlurLeave(t, tt)
	if aBlurCalls != 1 || aInheritCalls != 0 || bRevCalls != 0 || bInheritCalls != 1 {
		t.Fatalf("隔离乙继承失焦 calls %d/%d/%d/%d, want 1/0/1/1", aBlurCalls, aInheritCalls, bRevCalls, bInheritCalls)
	}
	formBlurExpectCount(t, tt, "隔离乙继承必填", 1)
	formBlurExpectErrors(t, inst2, []string{"", "隔离乙继承必填"})
	formBlurExpectErrors(t, inst1, []string{"隔离甲必填", ""})
	formRulesCheckField(t, tt, "隔离甲失焦", true, "隔离甲必填")
	formRulesCheckField(t, tt, "隔离甲继承", false, "隔离甲继承帮助")
	formRulesCheckField(t, tt, "隔离乙反向", false, "隔离乙反向帮助")
	formRulesCheckField(t, tt, "隔离乙继承", true, "隔离乙继承必填")
}

// TestFormItemValidateTriggerConcurrentRace：逐项 Blur 字段的失焦评估进行中并发
// 调用控制器（ValidateFields/ValidateField/ResetFields/Submit/Get*）不死锁、不
// panic、回调不丢；同 Form 的 OnSubmit 字段不被该失焦评估触碰；最终快照与界面
// 一致；-race 下由本测试与既有 FormInstance 并发测试共同验证。
func TestFormItemValidateTriggerConcurrentRace(t *testing.T) {
	inst := NewFormInstance()
	var aCalls, bCalls, validatorCalls, submitCalls, validated, failed, submits atomic.Int64
	var started, timedOut, blurTouchedB atomic.Bool
	const goroutines, rounds = 4, 20
	tt := newFormBlurTester(t, 390, 460, func() {
		Form([]FormItemConfig{
			{
				Label: "并发失焦字段", Help: "并发帮助",
				Rules: []FormRule{
					{Required: true, Message: "并发失焦必填"},
					{Validator: func(string) string { validatorCalls.Add(1); return "" }},
				},
				Value: func() string {
					aCalls.Add(1)
					if started.CompareAndSwap(false, true) {
						// 失焦评估（仅本项 Blur）已进入 Value；记录是否已误触达
						// 同 Form 的 OnSubmit 字段，再并发操作控制器。
						if bCalls.Load() != 0 {
							blurTouchedB.Store(true)
						}
						var wg sync.WaitGroup
						for g := 0; g < goroutines; g++ {
							wg.Add(1)
							go func() {
								defer wg.Done()
								for i := 0; i < rounds; i++ {
									switch i % 5 {
									case 0:
										if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发失焦必填", "并发提交必填"}) {
											t.Errorf("并发 ValidateFields()=%v, want [并发失焦必填 并发提交必填]", got)
										}
									case 1:
										inst.ResetFields()
									case 2:
										if got := inst.ValidateField(0); got != "并发失焦必填" {
											t.Errorf("并发 ValidateField(0)=%q, want 并发失焦必填", got)
										}
									case 3:
										submitCalls.Add(1)
										inst.Submit()
									default:
										_ = inst.GetFieldsError()
										_ = inst.GetFieldError(0)
										_ = inst.GetFieldError(1)
									}
								}
							}()
						}
						done := make(chan struct{})
						go func() { wg.Wait(); close(done) }()
						select {
						case <-done:
						case <-time.After(10 * time.Second):
							timedOut.Store(true)
						}
					}
					return ""
				},
				Child:           func() { Input(ui.NewSignal(""), InputPlaceholder("并发失焦输入")) },
				ValidateTrigger: FormValidateTriggerBlur,
			},
			{
				Label: "并发提交字段", Help: "并发提交帮助",
				Rules:           []FormRule{{Required: true, Message: "并发提交必填"}},
				Value:           func() string { bCalls.Add(1); return "" },
				Child:           func() { Input(ui.NewSignal(""), InputPlaceholder("并发提交输入")) },
				ValidateTrigger: FormValidateTriggerOnSubmit,
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits.Add(1) }),
			FormOnFinishFailed(func() { failed.Add(1) }),
			FormOnValidateFailed(func([]string) { validated.Add(1) }))
		formBlurBlank()
	})
	formBlurClickInput(t, tt, "并发失焦字段")
	formBlurLeave(t, tt)
	if timedOut.Load() {
		t.Fatal("并发控制器调用未在超时内完成（可能死锁）")
	}
	if blurTouchedB.Load() {
		t.Fatal("逐项 Blur 失焦评估不应触碰同 Form 的 OnSubmit 字段 Value")
	}
	if aCalls.Load() == 0 {
		t.Fatal("逐项 Blur 失焦校验未读取本项 Value")
	}
	if validatorCalls.Load() != 0 {
		t.Fatalf("Required 失败时不应调用 Validator: validatorCalls=%d, want 0", validatorCalls.Load())
	}
	wantSubmits := int64(goroutines * (rounds / 5))
	if got := submitCalls.Load(); got != wantSubmits {
		t.Fatalf("并发 Submit 次数=%d, want %d", got, wantSubmits)
	}
	if validated.Load() != wantSubmits || failed.Load() != wantSubmits {
		t.Fatalf("并发失败回调 validated=%d failed=%d, want 各 %d", validated.Load(), failed.Load(), wantSubmits)
	}
	if submits.Load() != 0 {
		t.Fatalf("失败提交不应调用 OnSubmit: submits=%d", submits.Load())
	}
	if bCalls.Load() == 0 {
		t.Fatal("并发控制器的 ValidateFields/Submit 应已校验 OnSubmit 字段 B")
	}

	tt.Frame()
	errs := inst.GetFieldsError()
	if len(errs) != 2 {
		t.Fatalf("并发结束后 GetFieldsError()=%v, want 长度 2", errs)
	}
	if errs[0] != "" && errs[0] != "并发失焦必填" {
		t.Fatalf("并发结束后 A 快照=%q, want 空串或 并发失焦必填", errs[0])
	}
	if errs[1] != "" && errs[1] != "并发提交必填" {
		t.Fatalf("并发结束后 B 快照=%q, want 空串或 并发提交必填", errs[1])
	}
	shownA := tt.HasText("并发失焦必填")
	shownB := tt.HasText("并发提交必填")
	if shownA != (errs[0] != "") || shownB != (errs[1] != "") {
		t.Fatalf("并发结束后快照与界面不一致: errs=%v shownA=%v shownB=%v", errs, shownA, shownB)
	}

	// 并发结束后控制器与逐项失焦仍可正常使用。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发失焦必填", "并发提交必填"}) {
		t.Fatalf("并发结束后 ValidateFields()=%v, want [两错误]", got)
	}
	tt.Frame()
	formBlurExpectCount(t, tt, "并发失焦必填", 1)
	formBlurExpectCount(t, tt, "并发提交必填", 1)
	formRulesCheckField(t, tt, "并发失焦字段", true, "并发失焦必填")
	formRulesCheckField(t, tt, "并发提交字段", true, "并发提交必填")
	formBlurExpectErrors(t, inst, []string{"并发失焦必填", "并发提交必填"})

	inst.ResetFields()
	tt.Frame()
	formBlurExpectCount(t, tt, "并发失焦必填", 0)
	formBlurExpectCount(t, tt, "并发提交必填", 0)
	formRulesCheckField(t, tt, "并发失焦字段", false, "并发帮助")
	formRulesCheckField(t, tt, "并发提交字段", false, "并发提交帮助")
	formBlurExpectErrors(t, inst, []string{"", ""})

	// 仅失焦 Blur 字段 A：只写 A 错误/快照，OnSubmit 的 B 不读 Value、不置错。
	bBefore := bCalls.Load()
	formBlurClickInput(t, tt, "并发失焦字段")
	formBlurLeave(t, tt)
	if bCalls.Load() != bBefore {
		t.Fatalf("逐项 Blur 失焦不应读 OnSubmit 字段 B 的 Value: before=%d after=%d", bBefore, bCalls.Load())
	}
	formBlurExpectCount(t, tt, "并发失焦必填", 1)
	formBlurExpectCount(t, tt, "并发提交必填", 0)
	formRulesCheckField(t, tt, "并发失焦字段", true, "并发失焦必填")
	formRulesCheckField(t, tt, "并发提交字段", false, "并发提交帮助")
	formBlurExpectErrors(t, inst, []string{"并发失焦必填", ""})
}

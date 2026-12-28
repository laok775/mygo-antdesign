package antmobile

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// FormInstance Round 8 复审修复回归：用户 Value/Validator/提交回调重入控制器
// 不自死锁、旧评估不覆盖较新 Reset、绑定在重入/并发期间被替换或 Form 卸载后
// 自动解绑。所有可能自锁的控制器调用都放到 goroutine 里带超时执行，避免旧
// 实现的互斥锁 bug 卡住整个测试包；回调里不断言，断言全部回到测试主协程。

const formReviewTimeout = 3 * time.Second

type formReviewResult struct {
	value any
	panic any
}

// formReviewCall 在独立 goroutine 中执行 fn 并等待结果；超时即判为可重入
// 死锁，panic 也会转成当前子测试的失败而不是炸掉测试进程。
func formReviewCall(t *testing.T, what string, fn func() any) any {
	t.Helper()
	done := make(chan formReviewResult, 1)
	go func() {
		var res formReviewResult
		defer func() {
			res.panic = recover()
			done <- res
		}()
		res.value = fn()
	}()
	timer := time.NewTimer(formReviewTimeout)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.panic != nil {
			t.Fatalf("BUG: %s panicked: %v", what, r.panic)
		}
		return r.value
	case <-timer.C:
		t.Fatalf("BUG: %s did not return within %v（重入自死锁）", what, formReviewTimeout)
		return nil
	}
}

// formReviewStrings 取出 formReviewCall 返回的 []string（typed nil 也接受）。
func formReviewStrings(t *testing.T, got any, what string) []string {
	t.Helper()
	out, ok := got.([]string)
	if !ok {
		t.Fatalf("%s 返回 %T, want []string", what, got)
	}
	return out
}

// TestFormInstanceReviewValueReentry：FormItem.Value 内同步重入控制器各方法
// 必须返回，不 panic/不死锁。重入校验方法的内部操作序号更大，因此其错误提交
// 胜出；重入 ResetFields 的较新清空胜出（外层 ValidateFields 仍返回自己的
// 评估结果）；重入 Submit 仍各自触发一次失败回调且不调 OnSubmit。
func TestFormInstanceReviewValueReentry(t *testing.T) {
	methods := []string{"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields", "ResetFields", "Submit"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := NewFormInstance()
			input := ui.NewSignal("")
			var valueCalls, submits, failed, validated int
			var reentered bool
			var innerText string

			tt := newFormRulesTester(t, 260, func() {
				Form([]FormItemConfig{{
					Label: "值重入", Help: "值重入帮助",
					Rules: []FormRule{{Required: true, Message: "重入必填"}},
					Value: func() string {
						valueCalls++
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
								if got := inst.ValidateFields(); slices.Equal(got, []string{"重入必填"}) {
									innerText = "重入必填"
								} else {
									innerText = "unexpected"
								}
							case "ResetFields":
								inst.ResetFields()
							case "Submit":
								inst.Submit()
							}
						}
						return ""
					},
					Child: func() { Input(input, InputPlaceholder("值重入输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }),
					FormOnValidateFailed(func([]string) { validated++ }))
			})

			got := formReviewStrings(t, formReviewCall(t, "Value 内重入 "+method, func() any {
				return inst.ValidateFields()
			}), "Value 内重入后 ValidateFields")
			if !slices.Equal(got, []string{"重入必填"}) {
				t.Fatalf("Value 内重入 %s 后 ValidateFields()=%v, want [重入必填]（返回本次评估结果）", method, got)
			}

			wantFinal := []string{"重入必填"}
			wantValueCalls := 1
			switch method {
			case "ValidateField", "ValidateFields", "Submit":
				wantValueCalls = 2
			case "ResetFields":
				wantFinal = []string{""}
			}
			if errs := inst.GetFieldsError(); !slices.Equal(errs, wantFinal) {
				t.Fatalf("Value 内重入 %s 后最终 GetFieldsError()=%v, want %v", method, errs, wantFinal)
			}
			if valueCalls != wantValueCalls {
				t.Fatalf("Value 内重入 %s 后 Value 调用次数=%d, want %d", method, valueCalls, wantValueCalls)
			}
			switch method {
			case "GetFieldError", "GetFieldsError":
				if innerText != "" {
					t.Fatalf("Value 内重入 %s 读到 %q, want 空串（外层次尚未提交）", method, innerText)
				}
			case "ValidateField":
				if innerText != "重入必填" {
					t.Fatalf("Value 内重入 ValidateField(0)=%q, want 重入必填", innerText)
				}
			case "ValidateFields":
				if innerText != "重入必填" {
					t.Fatalf("Value 内重入 ValidateFields()=%q, want 重入必填", innerText)
				}
			case "Submit":
				if submits != 0 || failed != 1 || validated != 1 {
					t.Fatalf("Value 内重入 Submit: submits=%d failed=%d validated=%d, want 0/1/1", submits, failed, validated)
				}
			}

			tt.Frame()
			if wantErr := wantFinal[0]; wantErr != "" {
				if !tt.HasText(wantErr) {
					t.Fatalf("Value 内重入 %s 后界面应显示 %q", method, wantErr)
				}
				formRulesCheckField(t, tt, "值重入", true, wantErr)
			} else {
				if tt.HasText("重入必填") {
					t.Fatalf("Value 内重入 %s 后不应显示规则错误（ResetFields 序号更新）", method)
				}
				formRulesCheckField(t, tt, "值重入", false, "值重入帮助")
			}
		})
	}
}

// TestFormInstanceReviewValidatorReentry：FormRule.Validator 内同步重入控制器
// 各方法必须返回，不 panic/不死锁；较新的重入评估/清空按操作序号胜出，外层
// ValidateFields 仍返回本次评估的失败列表且不调用提交/失败回调。
func TestFormInstanceReviewValidatorReentry(t *testing.T) {
	methods := []string{"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields", "ResetFields", "Submit"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := NewFormInstance()
			input := ui.NewSignal("")
			var validatorCalls, submits, failed, validated int
			var reentered bool
			var innerText string

			tt := newFormRulesTester(t, 260, func() {
				Form([]FormItemConfig{{
					Label: "校验重入", Help: "校验重入帮助",
					Rules: []FormRule{{Validator: func(string) string {
						validatorCalls++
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
								if got := inst.ValidateFields(); slices.Equal(got, []string{"校验失败"}) {
									innerText = "校验失败"
								} else {
									innerText = "unexpected"
								}
							case "ResetFields":
								inst.ResetFields()
							case "Submit":
								inst.Submit()
							}
						}
						return "校验失败"
					}}},
					Value: func() string { return "值" },
					Child: func() { Input(input, InputPlaceholder("校验重入输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }),
					FormOnValidateFailed(func([]string) { validated++ }))
			})

			got := formReviewStrings(t, formReviewCall(t, "Validator 内重入 "+method, func() any {
				return inst.ValidateFields()
			}), "Validator 内重入后 ValidateFields")
			if !slices.Equal(got, []string{"校验失败"}) {
				t.Fatalf("Validator 内重入 %s 后 ValidateFields()=%v, want [校验失败]（本次评估结果）", method, got)
			}

			wantFinal := []string{"校验失败"}
			wantValidatorCalls := 1
			switch method {
			case "ValidateField", "ValidateFields", "Submit":
				wantValidatorCalls = 2
			case "ResetFields":
				wantFinal = []string{""}
			}
			if errs := inst.GetFieldsError(); !slices.Equal(errs, wantFinal) {
				t.Fatalf("Validator 内重入 %s 后最终 GetFieldsError()=%v, want %v", method, errs, wantFinal)
			}
			if validatorCalls != wantValidatorCalls {
				t.Fatalf("Validator 内重入 %s 后 Validator 调用次数=%d, want %d", method, validatorCalls, wantValidatorCalls)
			}
			switch method {
			case "GetFieldError", "GetFieldsError":
				if innerText != "" {
					t.Fatalf("Validator 内重入 %s 读到 %q, want 空串（外层尚未提交）", method, innerText)
				}
			case "ValidateField":
				if innerText != "校验失败" {
					t.Fatalf("Validator 内重入 ValidateField(0)=%q, want 校验失败", innerText)
				}
			case "ValidateFields":
				if innerText != "校验失败" {
					t.Fatalf("Validator 内重入 ValidateFields()=%q, want 校验失败", innerText)
				}
			case "Submit":
				if submits != 0 || failed != 1 || validated != 1 {
					t.Fatalf("Validator 内重入 Submit: submits=%d failed=%d validated=%d, want 0/1/1", submits, failed, validated)
				}
			}

			tt.Frame()
			if wantErr := wantFinal[0]; wantErr != "" {
				if !tt.HasText(wantErr) {
					t.Fatalf("Validator 内重入 %s 后界面应显示 %q", method, wantErr)
				}
				formRulesCheckField(t, tt, "校验重入", true, wantErr)
			} else {
				if tt.HasText("校验失败") {
					t.Fatalf("ResetFields 在 Validator 内重入后最终应清空错误与界面文案")
				}
				formRulesCheckField(t, tt, "校验重入", false, "校验重入帮助")
			}
		})
	}
}

// TestFormInstanceReviewValidateFieldReentrantIndependent：ValidateField(0) 的
// Validator 内重入 ValidateField(1) 时，两次操作序号按项独立：内层只写第 1
// 项、外层只写第 0 项，两者都保留，互不覆盖；其它项也不被外层触碰。
func TestFormInstanceReviewValidateFieldReentrantIndependent(t *testing.T) {
	inst := NewFormInstance()
	aInput, bInput := ui.NewSignal(""), ui.NewSignal("")
	var triggered bool
	var inner string
	tt := newFormRulesTester(t, 300, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Validator: func(string) string {
					if !triggered {
						triggered = true
						inner = inst.ValidateField(1)
					}
					return "甲错误"
				}}},
				Value: func() string { return "a" },
				Child: func() { Input(aInput, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Rules: []FormRule{{Required: true, Message: "乙必填"}},
				Value: func() string { return "" },
				Child: func() { Input(bInput, InputPlaceholder("乙输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() {}),
			FormOnFinishFailed(func() {}))
	})
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("校验前 GetFieldsError()=%v, want 两个空串", errs)
	}

	got, ok := formReviewCall(t, "ValidateField 内重入 ValidateField(1)", func() any {
		return inst.ValidateField(0)
	}).(string)
	if !ok {
		t.Fatal("ValidateField(0) 返回值不是 string")
	}
	if got != "甲错误" {
		t.Fatalf("ValidateField(0)=%q, want 甲错误", got)
	}
	if inner != "乙必填" {
		t.Fatalf("Validator 内重入 ValidateField(1)=%q, want 乙必填", inner)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲错误", "乙必填"}) {
		t.Fatalf("重入单向校验后 GetFieldsError()=%v, want [甲错误 乙必填]（按项序号互不覆盖）", errs)
	}
	tt.Frame()
	if !tt.HasText("甲错误") || !tt.HasText("乙必填") {
		t.Fatal("重入单向校验后界面应同时显示两项错误")
	}
	formRulesCheckField(t, tt, "甲", true, "甲错误")
	formRulesCheckField(t, tt, "乙", true, "乙必填")
}

// TestFormInstanceReviewOnSubmitReentry：OnSubmit 内重入读取、单字段校验、全
// 量校验、ResetFields 与嵌套 Submit 均不阻塞；嵌套 Submit 是普通递归，测试用
// 回调自身的重入守卫限定为两层：外层与嵌套各调用一次 OnSubmit，不调用失败回调。
func TestFormInstanceReviewOnSubmitReentry(t *testing.T) {
	inst := NewFormInstance()
	input := ui.NewSignal("")
	var submits, failed, validated, valueCalls int
	var reentered bool
	var innerErr, innerField string
	var innerFields []string

	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{{
			Label: "成功", Help: "成功帮助",
			Rules: []FormRule{{Required: true, Message: "成功必填"}},
			Value: func() string {
				valueCalls++
				return "ok"
			},
			Child: func() { Input(input, InputPlaceholder("成功输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() {
				submits++
				if reentered {
					return
				}
				reentered = true
				innerErr = inst.GetFieldError(0)
				_ = inst.GetFieldsError()
				innerField = inst.ValidateField(0)
				innerFields = inst.ValidateFields()
				inst.ResetFields()
				inst.Submit()
			}),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})

	formReviewCall(t, "OnSubmit 内重入控制器", func() any {
		inst.Submit()
		return nil
	})
	if submits != 2 {
		t.Fatalf("OnSubmit 内重入 Submit 后 submits=%d, want 2（外层 + 嵌套）", submits)
	}
	if failed != 0 || validated != 0 {
		t.Fatalf("成功路径 OnSubmit 重入不应触发失败回调: failed=%d validated=%d", failed, validated)
	}
	if innerErr != "" || innerField != "" || innerFields != nil {
		t.Fatalf("OnSubmit 重入校验应全部通过: innerErr=%q innerField=%q innerFields=%v", innerErr, innerField, innerFields)
	}
	if valueCalls != 4 {
		t.Fatalf("OnSubmit 重入后 Value 调用次数=%d, want 4（外层 Submit + ValidateField + ValidateFields + 嵌套 Submit）", valueCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
		t.Fatalf("OnSubmit 重入后 GetFieldsError()=%v, want [空串]", errs)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "成功", false, "成功帮助")
	if tt.HasText("成功必填") {
		t.Fatal("OnSubmit 重入后不应显示规则错误")
	}
}

// TestFormInstanceReviewFailureCallbacksReentry：OnValidateFailed 与
// OnFinishFailed 各自重入 ResetFields（清空）再 ValidateFields（重新失败）：
// 不卡死、各自一次、顺序仍是 ValidateFailed 先于 FinishFailed；较新的重入校验
// 按序号覆盖较新的 Reset，最终错误快照/界面为重入 ValidateFields 的结果。
func TestFormInstanceReviewFailureCallbacksReentry(t *testing.T) {
	for _, which := range []string{"OnValidateFailed", "OnFinishFailed"} {
		t.Run(which, func(t *testing.T) {
			inst := NewFormInstance()
			input := ui.NewSignal("")
			var validated, failed int
			var reentered bool
			var order []string
			var innerResetCleared bool
			var innerValidate []string

			tt := newFormRulesTester(t, 260, func() {
				Form([]FormItemConfig{{
					Label: "失败重入", Help: "失败重入帮助",
					Rules: []FormRule{{Required: true, Message: "失败重入必填"}},
					Value: func() string { return "" },
					Child: func() { Input(input, InputPlaceholder("失败重入输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() {}),
					FormOnFinishFailed(func() {
						failed++
						order = append(order, "finish")
						if which == "OnFinishFailed" && !reentered {
							reentered = true
							inst.ResetFields()
							innerResetCleared = slices.Equal(inst.GetFieldsError(), []string{""})
							innerValidate = inst.ValidateFields()
						}
					}),
					FormOnValidateFailed(func([]string) {
						validated++
						order = append(order, "validate")
						if which == "OnValidateFailed" && !reentered {
							reentered = true
							inst.ResetFields()
							innerResetCleared = slices.Equal(inst.GetFieldsError(), []string{""})
							innerValidate = inst.ValidateFields()
						}
					}))
			})

			formReviewCall(t, which+" 内重入 ResetFields/ValidateFields", func() any {
				inst.Submit()
				return nil
			})
			if !slices.Equal(order, []string{"validate", "finish"}) {
				t.Fatalf("%s 重入后回调顺序=%v, want [validate finish]", which, order)
			}
			if validated != 1 || failed != 1 {
				t.Fatalf("%s 重入后 OnValidateFailed=%d OnFinishFailed=%d, want 1/1", which, validated, failed)
			}
			if !innerResetCleared {
				t.Fatalf("%s 内 ResetFields 后 GetFieldsError 应立即清空", which)
			}
			if !slices.Equal(innerValidate, []string{"失败重入必填"}) {
				t.Fatalf("%s 内重入 ValidateFields()=%v, want [失败重入必填]", which, innerValidate)
			}
			if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"失败重入必填"}) {
				t.Fatalf("%s 重入后最终 GetFieldsError()=%v, want [失败重入必填]", which, errs)
			}
			tt.Frame()
			if !tt.HasText("失败重入必填") {
				t.Fatalf("%s 重入后界面应显示重入 ValidateFields 写入的错误", which)
			}
			formRulesCheckField(t, tt, "失败重入", true, "失败重入必填")
		})
	}
}

// TestFormInstanceReviewNestedSubmitBounded：Submit 在成功/失败回调中再次
// 调用 Submit 属于普通嵌套（无内部防抖或深度限制），由用户回调的计数守卫
// 终止；两次嵌套各自完整执行并保持每次 Submit 的失败回调各一次与顺序。
func TestFormInstanceReviewNestedSubmitBounded(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		inst := NewFormInstance()
		input := ui.NewSignal("")
		var submits, failed, validated int
		tt := newFormRulesTester(t, 240, func() {
			Form([]FormItemConfig{{
				Label: "嵌套成功", Help: "嵌套成功帮助",
				Rules: []FormRule{{Required: true, Message: "嵌套成功必填"}},
				Value: func() string { return "ok" },
				Child: func() { Input(input, InputPlaceholder("嵌套成功输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() {
					submits++
					if submits < 3 {
						inst.Submit()
					}
				}),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
		})
		formReviewCall(t, "成功路径嵌套 Submit", func() any {
			inst.Submit()
			return nil
		})
		if submits != 3 || failed != 0 || validated != 0 {
			t.Fatalf("嵌套成功 Submit: submits=%d failed=%d validated=%d, want 3/0/0", submits, failed, validated)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
			t.Fatalf("嵌套成功 Submit 后 GetFieldsError()=%v, want [空串]", errs)
		}
		tt.Frame()
		formRulesCheckField(t, tt, "嵌套成功", false, "嵌套成功帮助")
	})

	t.Run("Failure", func(t *testing.T) {
		inst := NewFormInstance()
		input := ui.NewSignal("")
		var submits, failed, validated int
		tt := newFormRulesTester(t, 240, func() {
			Form([]FormItemConfig{{
				Label: "嵌套失败", Help: "嵌套失败帮助",
				Rules: []FormRule{{Required: true, Message: "嵌套失败必填"}},
				Value: func() string { return "" },
				Child: func() { Input(input, InputPlaceholder("嵌套失败输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() {
					failed++
					if failed < 3 {
						inst.Submit()
					}
				}),
				FormOnValidateFailed(func([]string) { validated++ }))
		})
		formReviewCall(t, "失败路径嵌套 Submit", func() any {
			inst.Submit()
			return nil
		})
		if submits != 0 || failed != 3 || validated != 3 {
			t.Fatalf("嵌套失败 Submit: submits=%d failed=%d validated=%d, want 0/3/3", submits, failed, validated)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"嵌套失败必填"}) {
			t.Fatalf("嵌套失败 Submit 后 GetFieldsError()=%v, want [嵌套失败必填]", errs)
		}
		tt.Frame()
		if !tt.HasText("嵌套失败必填") {
			t.Fatal("嵌套失败 Submit 后界面应显示规则错误")
		}
	})
}

// TestFormInstanceReviewBindingReplacedDuringValue：Value 回调内通过信号触发
// ui.Dynamic 重建，旧 Form 的 OnCleanup 先按绑定身份解绑并关闭旧绑定，再把
// 新 Form 绑到同一实例。外层评估发现旧绑定失效后中止：不写旧错误、不调旧
// Value/回调、ValidateFields 返回 nil，新绑定从干净快照开始并可正常使用。
func TestFormInstanceReviewBindingReplacedDuringValue(t *testing.T) {
	inst := NewFormInstance()
	stage := ui.NewSignal(0)
	var oldValueCalls, oldSubmits, oldFailed, oldValidated int
	var newValueCalls, newSubmits, newFailed, newValidated int

	tt := newFormRulesTester(t, 320, func() {
		ui.Dynamic(func() {
			if stage.Get() == 0 {
				Form([]FormItemConfig{{
					Label: "旧表单", Help: "旧帮助",
					Rules: []FormRule{{Required: true, Message: "旧必填"}},
					Value: func() string {
						oldValueCalls++
						if stage.Get() == 0 {
							stage.Set(1)
						}
						return ""
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交旧", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { oldSubmits++ }),
					FormOnFinishFailed(func() { oldFailed++ }),
					FormOnValidateFailed(func([]string) { oldValidated++ }))
				return
			}
			Form([]FormItemConfig{{
				Label: "新表单", Help: "新帮助",
				Rules: []FormRule{{Required: true, Message: "新必填"}},
				Value: func() string {
					newValueCalls++
					return "新值"
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("新输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交新", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { newSubmits++ }),
				FormOnFinishFailed(func() { newFailed++ }),
				FormOnValidateFailed(func([]string) { newValidated++ }))
		})
	})

	got, ok := formReviewCall(t, "Value 内重建并重绑 Form", func() any {
		return inst.ValidateFields()
	}).([]string)
	if !ok {
		t.Fatal("Value 内重绑后 ValidateFields 返回值不是 []string")
	}
	if got != nil {
		t.Fatalf("Value 内绑定被替换后旧评估应中止并返回 nil, got %v", got)
	}
	if oldValueCalls != 1 {
		t.Fatalf("旧绑定 Value 调用次数=%d, want 1（发现失效后不再继续）", oldValueCalls)
	}
	if oldSubmits != 0 || oldFailed != 0 || oldValidated != 0 {
		t.Fatalf("旧绑定失效后不应调用其回调: submits=%d failed=%d validated=%d", oldSubmits, oldFailed, oldValidated)
	}
	if newValueCalls != 0 {
		t.Fatalf("旧评估中止后不应评估新绑定: newValueCalls=%d", newValueCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
		t.Fatalf("重绑后 GetFieldsError()=%v, want [空串]（新绑定干净快照）", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("新绑定 Value 已修正，ValidateFields()=%v, want nil", got)
	}
	if newValueCalls != 1 {
		t.Fatalf("新绑定 ValidateFields 后 newValueCalls=%d, want 1", newValueCalls)
	}
	inst.Submit()
	if newSubmits != 1 || oldSubmits != 0 || newFailed != 0 || newValidated != 0 {
		t.Fatalf("新绑定 Submit: newSubmits=%d oldSubmits=%d newFailed=%d newValidated=%d, want 1/0/0/0",
			newSubmits, oldSubmits, newFailed, newValidated)
	}
	tt.Frame()
	if tt.HasText("旧表单") || tt.HasText("旧必填") {
		t.Fatal("旧 Form 重建后不应残留标签或错误")
	}
	formRulesField(t, tt, "新表单")
	formRulesCheckField(t, tt, "新表单", false, "新帮助")
}

// TestFormInstanceReviewBindingReplacedDuringValidatorSubmit：Validator 内
// 重建绑定并让旧 Form 卸载时，外层 Submit 中止：不写旧错误、不调用旧
// OnValidateFailed/OnFinishFailed/OnSubmit；新绑定接管并可正常提交。
func TestFormInstanceReviewBindingReplacedDuringValidatorSubmit(t *testing.T) {
	inst := NewFormInstance()
	stage := ui.NewSignal(0)
	var oldValueCalls, oldValidatorCalls, oldSubmits, oldFailed, oldValidated int
	var newSubmits, newFailed, newValidated int

	tt := newFormRulesTester(t, 320, func() {
		ui.Dynamic(func() {
			if stage.Get() == 0 {
				Form([]FormItemConfig{{
					Label: "旧校验", Help: "旧校验帮助",
					Rules: []FormRule{{Validator: func(string) string {
						oldValidatorCalls++
						if stage.Get() == 0 {
							stage.Set(1)
						}
						return "旧校验失败"
					}}},
					Value: func() string { oldValueCalls++; return "" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧校验输入")) },
				}},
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
				Value: func() string { return "新值" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("新校验输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交新", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { newSubmits++ }),
				FormOnFinishFailed(func() { newFailed++ }),
				FormOnValidateFailed(func([]string) { newValidated++ }))
		})
	})

	formReviewCall(t, "Validator 内重建并重绑 Form", func() any {
		inst.Submit()
		return nil
	})
	if oldValueCalls != 1 || oldValidatorCalls != 1 {
		t.Fatalf("旧绑定评估次数 value=%d validator=%d, want 1/1", oldValueCalls, oldValidatorCalls)
	}
	if oldSubmits != 0 || oldFailed != 0 || oldValidated != 0 {
		t.Fatalf("旧绑定失效后 Submit 不应调用其回调: submits=%d failed=%d validated=%d",
			oldSubmits, oldFailed, oldValidated)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
		t.Fatalf("重绑后 GetFieldsError()=%v, want [空串]", errs)
	}
	inst.Submit()
	if newSubmits != 1 || oldSubmits != 0 || newFailed != 0 || newValidated != 0 {
		t.Fatalf("新绑定 Submit: newSubmits=%d oldSubmits=%d newFailed=%d newValidated=%d, want 1/0/0/0",
			newSubmits, oldSubmits, newFailed, newValidated)
	}
	tt.Frame()
	if tt.HasText("旧校验失败") {
		t.Fatal("旧校验失败不应写入/显示在新 Form 上")
	}
	formRulesField(t, tt, "新校验")
	formRulesCheckField(t, tt, "新校验", false, "新校验帮助")
}

// TestFormInstanceReviewSignalSubscriberReentry：发布规则错误信号时触发的
// reactive 订阅者（ui.Dynamic）同步重入 ValidateFields，不得自死锁；嵌套写入
// 的快照立即生效，其信号由外层发布循环补齐到最新，最终快照/界面一致。
func TestFormInstanceReviewSignalSubscriberReentry(t *testing.T) {
	inst := NewFormInstance()
	input := ui.NewSignal("")
	var valueCalls int
	var reentered bool
	var innerReturn []string

	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{{
			Label: "订阅重入", Help: "订阅重入帮助",
			Rules: []FormRule{{Required: true, Message: "订阅重入必填"}},
			Value: func() string {
				valueCalls++
				return ""
			},
			Child: func() { Input(input, InputPlaceholder("订阅重入输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() {}),
			FormOnFinishFailed(func() {}))
		// 读规则错误信号的 reactive 订阅者：信号被发布时，Dynamic 同步重建并
		// 在同一调用栈里重入控制器（带一次性守卫，避免依赖无限递归）。
		ui.Dynamic(func() {
			b := inst.currentBinding()
			if b == nil || len(b.ruleErrs) == 0 || b.ruleErrs[0] == nil {
				return
			}
			if b.ruleErrs[0].Get() != "订阅重入必填" || reentered {
				return
			}
			reentered = true
			innerReturn = inst.ValidateFields()
			ui.Text("订阅重入已触发")
		})
	})

	got := formReviewStrings(t, formReviewCall(t, "reactive 订阅者内重入 ValidateFields", func() any {
		return inst.ValidateFields()
	}), "订阅者重入后 ValidateFields")
	if !slices.Equal(got, []string{"订阅重入必填"}) {
		t.Fatalf("订阅者重入后外层 ValidateFields()=%v, want [订阅重入必填]", got)
	}
	if !reentered {
		t.Fatal("规则错误信号发布后 reactive 订阅者应已同步触发并重入")
	}
	if !slices.Equal(innerReturn, []string{"订阅重入必填"}) {
		t.Fatalf("订阅者内重入 ValidateFields()=%v, want [订阅重入必填]", innerReturn)
	}
	if valueCalls != 2 {
		t.Fatalf("订阅者重入后 Value 调用次数=%d, want 2（外层 + 订阅者内层）", valueCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"订阅重入必填"}) {
		t.Fatalf("订阅者重入后最终 GetFieldsError()=%v, want [订阅重入必填]", errs)
	}
	tt.Frame()
	if !tt.HasText("订阅重入必填") || !tt.HasText("订阅重入已触发") {
		t.Fatal("订阅者重入后界面应显示规则错误与订阅者重建内容")
	}
	formRulesCheckField(t, tt, "订阅重入", true, "订阅重入必填")
}

// TestFormInstanceReviewShowHideUnbindsAndRebinds：ui.Show 隐藏 Form 时分支
// owner 清理会同步触发 OnCleanup 解绑。解绑后所有控制器方法安全空操作，不
// 调用旧 Value/提交/失败回调，旧错误快照与界面文案清空；重新显示重新构建并
// 绑定新 Form，控制器恢复可用。
func TestFormInstanceReviewShowHideUnbindsAndRebinds(t *testing.T) {
	inst := NewFormInstance()
	show := ui.NewSignal(true)
	input := ui.NewSignal("")
	var valueCalls, submits, failed, validated int

	tt := newFormRulesTester(t, 300, func() {
		ui.Show(show.Get, func() {
			Form([]FormItemConfig{{
				Label: "卸载", Help: "卸载帮助",
				Rules: []FormRule{{Required: true, Message: "卸载必填"}},
				Value: func() string {
					valueCalls++
					return ""
				},
				Child: func() { Input(input, InputPlaceholder("卸载输入")) },
			}},
				FormController(inst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
		})
	})
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"卸载必填"}) {
		t.Fatalf("显示时 ValidateFields()=%v, want [卸载必填]", got)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "卸载", true, "卸载必填")
	valueBefore := valueCalls

	// ui.Show 在信号 Set 的 watch apply 里同步 Dispose 旧分支 owner，OnCleanup
	// 在 Set 返回前把控制器解绑（无需等下一帧）。
	show.Set(false)
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("ui.Show(false) 返回后应已按绑定解绑: GetFieldsError()=%v, want nil", errs)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("卸载必填") {
		t.Fatal("隐藏后旧规则错误文案不应残留")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "卸载"); ok {
		t.Fatal("隐藏后不应再找到旧输入框")
	}
	if got := formReviewStrings(t, formReviewCall(t, "隐藏后 ValidateFields", func() any {
		return inst.ValidateFields()
	}), "隐藏后 ValidateFields"); got != nil {
		t.Fatalf("隐藏后 ValidateFields()=%v, want nil", got)
	}
	if got, ok := formReviewCall(t, "隐藏后 ValidateField", func() any {
		return inst.ValidateField(0)
	}).(string); !ok || got != "" {
		t.Fatalf("隐藏后 ValidateField(0)=(%q,%v), want 空串", got, ok)
	}
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("隐藏后 GetFieldError(0)=%q, want 空串", got)
	}
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("隐藏后 GetFieldsError()=%v, want nil", errs)
	}
	formReviewCall(t, "隐藏后 Submit", func() any {
		inst.Submit()
		return nil
	})
	formReviewCall(t, "隐藏后 ResetFields", func() any {
		inst.ResetFields()
		return nil
	})
	if valueCalls != valueBefore {
		t.Fatalf("隐藏后控制器方法不应调用旧 Value: valueCalls=%d, want %d", valueCalls, valueBefore)
	}
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("隐藏后控制器方法不应调用旧回调: submits=%d failed=%d validated=%d", submits, failed, validated)
	}

	// 重新显示：重建新 Form 并重新绑定同一实例。
	show.Set(true)
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"卸载必填"}) {
		t.Fatalf("重新显示后 ValidateFields()=%v, want [卸载必填]", got)
	}
	if valueCalls != valueBefore+1 {
		t.Fatalf("重新显示后 Value 调用次数=%d, want %d", valueCalls, valueBefore+1)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "卸载", true, "卸载必填")
	inst.Submit()
	tt.Frame()
	if submits != 0 || failed != 1 || validated != 1 {
		t.Fatalf("重新显示后 Submit: submits=%d failed=%d validated=%d, want 0/1/1", submits, failed, validated)
	}

	// 再次隐藏仍可解绑。
	show.Set(false)
	tt.Frame()
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("再次隐藏后 GetFieldsError()=%v, want nil", errs)
	}
}

// TestFormInstanceReviewWindowCloseUnbinds：窗口销毁（Tester.Close 释放根作用域
// 及其 Cleanup）同样按绑定身份解绑；关闭后控制器方法全部空操作且不调旧回调。
func TestFormInstanceReviewWindowCloseUnbinds(t *testing.T) {
	inst := NewFormInstance()
	input := ui.NewSignal("")
	var valueCalls, submits, failed, validated int
	tt := ui.NewTester(func() {
		Apply(Light())
		Form([]FormItemConfig{{
			Label: "窗口", Help: "窗口帮助",
			Rules: []FormRule{{Required: true, Message: "窗口必填"}},
			Value: func() string {
				valueCalls++
				return ""
			},
			Child: func() { Input(input, InputPlaceholder("窗口输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	}, 390, 280)
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"窗口必填"}) {
		t.Fatalf("关闭前 ValidateFields()=%v, want [窗口必填]", got)
	}
	valueBefore := valueCalls
	tt.Close()
	closed = true

	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("窗口关闭后 GetFieldsError()=%v, want nil", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("窗口关闭后 ValidateFields()=%v, want nil", got)
	}
	if got := inst.ValidateField(0); got != "" {
		t.Fatalf("窗口关闭后 ValidateField(0)=%q, want 空串", got)
	}
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("窗口关闭后 GetFieldError(0)=%q, want 空串", got)
	}
	inst.Submit()
	inst.ResetFields()
	if valueCalls != valueBefore {
		t.Fatalf("窗口关闭后不应再调用旧 Value: valueCalls=%d, want %d", valueCalls, valueBefore)
	}
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("窗口关闭后不应调用旧回调: submits=%d failed=%d validated=%d", submits, failed, validated)
	}
}

// TestFormInstanceReviewDualFormsCleanupIdentity：同一实例按「后构建者生效」
// 绑定甲、乙两个 Form。
//   - 旧 Form（甲）清理只关自己的绑定，不能清掉仍存活的乙绑定；乙仍是控制器
//     目标，其 footer 与控制器提交仍工作。
//   - 当前目标乙卸载后控制器变为未绑定（不回退到仍存活的甲）；甲的 footer
//     仍按自己的 items 独立校验并触发自己的失败回调。
func TestFormInstanceReviewDualFormsCleanupIdentity(t *testing.T) {
	build := func(t *testing.T) (*ui.Tester, *FormInstance, *ui.Signal[bool], *ui.Signal[bool], *[4]int) {
		t.Helper()
		inst := NewFormInstance()
		showA, showB := ui.NewSignal(true), ui.NewSignal(true)
		counts := &[4]int{} // aSubmits, aFailed, bSubmits, bFailed
		tt := newFormRulesTester(t, 420, func() {
			ui.Show(showA.Get, func() {
				Form([]FormItemConfig{{
					Label: "甲", Help: "甲帮助",
					Rules: []FormRule{{Required: true, Message: "甲必填"}},
					Value: func() string { return "" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交甲", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { counts[0]++ }),
					FormOnFinishFailed(func() { counts[1]++ }))
			})
			ui.Show(showB.Get, func() {
				Form([]FormItemConfig{{
					Label: "乙", Help: "乙帮助",
					Rules: []FormRule{{Required: true, Message: "乙必填"}},
					Value: func() string { return "" },
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
				}},
					FormController(inst),
					FormFooter(func() { Button("提交乙", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { counts[2]++ }),
					FormOnFinishFailed(func() { counts[3]++ }))
			})
		})
		return tt, inst, showA, showB, counts
	}

	t.Run("OldFormCleanupKeepsNewBinding", func(t *testing.T) {
		tt, inst, showA, _, counts := build(t)
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
			t.Fatalf("后构建的乙应为当前目标: ValidateFields()=%v, want [乙必填]", got)
		}
		tt.Frame()
		if !tt.HasText("乙必填") || tt.HasText("甲必填") {
			t.Fatal("控制器校验应只写乙的规则错误")
		}
		// 甲自己的 footer 仍按自己的 items 校验（不依赖控制器）。
		formRulesClick(t, tt, "提交甲")
		if counts[1] != 1 || counts[0] != 0 || counts[3] != 0 || counts[2] != 0 {
			t.Fatalf("甲自身提交计数=%v, want [0 1 0 0]", *counts)
		}
		if !tt.HasText("甲必填") || !tt.HasText("乙必填") {
			t.Fatal("甲自身提交应显示甲必填且保留乙必填")
		}

		// 隐藏较旧构建的甲：甲清理不得清掉乙的绑定或乙的快照。
		showA.Set(false)
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"乙必填"}) {
			t.Fatalf("旧 Form 清理误清了新绑定: GetFieldsError()=%v, want [乙必填]", errs)
		}
		tt.Frame()
		if tt.HasText("甲必填") || !tt.HasText("乙必填") {
			t.Fatal("隐藏甲后应只保留乙的错误显示")
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
			t.Fatalf("旧 Form 清理后控制器仍应指向乙: ValidateFields()=%v", got)
		}
		formRulesClick(t, tt, "提交乙")
		if counts[3] != 1 || counts[1] != 1 || counts[2] != 0 || counts[0] != 0 {
			t.Fatalf("乙自身提交计数=%v, want [0 1 0 1]", *counts)
		}
		inst.Submit()
		tt.Frame()
		if counts[3] != 2 || counts[1] != 1 || counts[2] != 0 {
			t.Fatalf("乙控制器 Submit 计数=%v, want [0 1 0 2]", *counts)
		}
		if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"乙必填"}) {
			t.Fatalf("乙控制器 Submit 后 GetFieldsError()=%v, want [乙必填]", errs)
		}
	})

	t.Run("CurrentFormCleanupUnbindsWithoutFallback", func(t *testing.T) {
		tt, inst, _, showB, counts := build(t)
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
			t.Fatalf("初始 ValidateFields()=%v, want [乙必填]", got)
		}
		tt.Frame()
		if !tt.HasText("乙必填") || tt.HasText("甲必填") {
			t.Fatal("初始控制器应只写乙的规则错误")
		}

		// 隐藏当前目标乙：控制器解绑且不回退到仍存活的甲。
		showB.Set(false)
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("当前 Form 卸载后 GetFieldsError()=%v, want nil", errs)
		}
		tt.Frame()
		if tt.HasText("乙必填") {
			t.Fatal("隐藏乙后不应残留乙错误")
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("乙卸载后 ValidateFields()=%v, want nil（不回退甲）", got)
		}
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("乙卸载后 ValidateField(0)=%q, want 空串", got)
		}
		if got := inst.GetFieldError(0); got != "" {
			t.Fatalf("乙卸载后 GetFieldError(0)=%q, want 空串", got)
		}
		inst.Submit()
		inst.ResetFields()
		if *counts != [4]int{} {
			t.Fatalf("乙卸载后控制器空操作不应触发任何回调: %v", *counts)
		}

		// 仍存活的甲自己的 footer 继续工作；但不写控制器的快照。
		formRulesClick(t, tt, "提交甲")
		if counts[1] != 1 || counts[0] != 0 || counts[3] != 0 || counts[2] != 0 {
			t.Fatalf("甲自身提交计数=%v, want [0 1 0 0]", *counts)
		}
		if !tt.HasText("甲必填") {
			t.Fatal("乙卸载后甲自身提交仍应显示自己的错误")
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("甲自身提交不应改变已解绑的控制器: GetFieldsError()=%v, want nil", errs)
		}
	})
}

// TestFormInstanceReviewConcurrentSignalConsistency：并发 ValidateFields /
// ValidateField / ResetFields / Submit / Get* 不 panic、不丢 Submit 失败回调；
// 全部完成后错误快照必与规则错误信号/界面一致（串行发布到最新快照），随后
// 控制器仍可正常校验。
func TestFormInstanceReviewConcurrentSignalConsistency(t *testing.T) {
	inst := NewFormInstance()
	var submits, failed, validated atomic.Int64
	tt := newFormRulesTester(t, 220, func() {
		Form([]FormItemConfig{{
			Label: "并发重入", Help: "并发重入帮助",
			Rules: []FormRule{{Required: true, Message: "并发重入必填"}},
			Value: func() string { return "" },
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("并发重入输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits.Add(1) }),
			FormOnFinishFailed(func() { failed.Add(1) }),
			FormOnValidateFailed(func([]string) { validated.Add(1) }))
	})
	const goroutines, rounds = 6, 30
	var wg sync.WaitGroup
	var submitCalls atomic.Int64
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				switch i % 4 {
				case 0:
					if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发重入必填"}) {
						t.Errorf("并发 ValidateFields()=%v, want [并发重入必填]", got)
					}
				case 1:
					inst.ResetFields()
				case 2:
					if got := inst.ValidateField(0); got != "并发重入必填" {
						t.Errorf("并发 ValidateField(0)=%q, want 并发重入必填", got)
					}
				default:
					submitCalls.Add(1)
					inst.Submit()
				}
				if errs := inst.GetFieldsError(); len(errs) != 1 {
					t.Errorf("并发 GetFieldsError() 长度=%d, want 1", len(errs))
				}
				if got := inst.GetFieldError(0); got != "" && got != "并发重入必填" {
					t.Errorf("并发 GetFieldError(0)=%q, want 空串或 并发重入必填", got)
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("BUG: 并发控制器调用未在超时内完成（可能死锁）")
	}

	if submitCalls.Load() == 0 {
		t.Fatal("并发测试未执行 Submit")
	}
	if got, want := validated.Load(), submitCalls.Load(); got != want {
		t.Fatalf("并发 Submit 后 OnValidateFailed=%d, want %d（每次 Submit 一次）", got, want)
	}
	if got, want := failed.Load(), submitCalls.Load(); got != want {
		t.Fatalf("并发 Submit 后 OnFinishFailed=%d, want %d（每次 Submit 一次）", got, want)
	}
	if submits.Load() != 0 {
		t.Fatalf("并发失败 Submit 不应调用 OnSubmit: submits=%d", submits.Load())
	}
	errs := inst.GetFieldsError()
	if len(errs) != 1 || (errs[0] != "" && errs[0] != "并发重入必填") {
		t.Fatalf("并发结束后 GetFieldsError()=%v, want 一项空串或 并发重入必填", errs)
	}
	tt.Frame()
	shown := tt.HasText("并发重入必填")
	if shown != (errs[0] != "") {
		t.Fatalf("并发结束后规则错误快照与信号/界面不一致: snapshot=%q uiShown=%v", errs[0], shown)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发重入必填"}) {
		t.Fatalf("并发结束后 ValidateFields()=%v, want [并发重入必填]", got)
	}
	tt.Frame()
	if !tt.HasText("并发重入必填") {
		t.Fatal("并发结束后界面应显示并发重入必填")
	}
	formRulesCheckField(t, tt, "并发重入", true, "并发重入必填")
}

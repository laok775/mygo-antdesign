package antmobile

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Form 校验第二阶段：可编程实例控制器 FormInstance / FormController 的
// UI/UX 测试。统一在 Light、390 宽下渲染；沿用 uiux_form_rules_test.go 的
// 无障碍/文案/整图断言辅助函数。

// TestFormInstanceInvalidValuesAndUnboundSafety：nil / 零值 / New 实例在未绑定
// 时的所有方法安全（返回空值或无操作，不 panic），且 FormController(nil) 解除
// 绑定后表单自身按钮仍走规则校验。
func TestFormInstanceInvalidValuesAndUnboundSafety(t *testing.T) {
	zero := &FormInstance{}
	inst := NewFormInstance()
	for _, in := range []*FormInstance{zero, inst, nil} {
		if got := in.ValidateFields(); got != nil {
			t.Fatalf("未绑定 ValidateFields()=%v, want nil", got)
		}
		if got := in.ValidateField(0); got != "" {
			t.Fatalf("未绑定 ValidateField(0)=%q, want 空串", got)
		}
		if got := in.GetFieldError(0); got != "" {
			t.Fatalf("未绑定 GetFieldError(0)=%q, want 空串", got)
		}
		if got := in.GetFieldsError(); got != nil {
			t.Fatalf("未绑定 GetFieldsError()=%v, want nil", got)
		}
		in.Submit()      // 未绑定或 nil：安全空操作
		in.ResetFields() // 未绑定或 nil：安全空操作
	}
	if opt := FormController(nil); opt == nil {
		t.Fatal("FormController(nil) 应返回可应用的选项")
	}

	// FormController(inst) 后接 FormController(nil)：最后一个选项为准、解除
	// 绑定；控制器调用不生效，但表单自身的提交按钮仍按 Rules 校验。
	val := ui.NewSignal("")
	submits, failed, validated := 0, 0, 0
	tt := newFormRulesTester(t, 260, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Help: "请输入姓名",
			Rules: []FormRule{{Required: true, Message: "姓名必填"}}, Value: val.Get,
			Child: func() { Input(val, InputPlaceholder("姓名输入")) },
		}},
			FormController(inst), FormController(nil),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	inst.Submit()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("FormController(nil) 后 ValidateFields()=%v, want nil", got)
	}
	inst.ResetFields()
	tt.Frame()
	if submits != 0 || failed != 0 || validated != 0 || tt.HasText("姓名必填") {
		t.Fatalf("未绑定控制器不应触发校验/回调: submits=%d failed=%d validated=%d 文案=%v",
			submits, failed, validated, tt.HasText("姓名必填"))
	}
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("FormController(nil) 后 GetFieldsError()=%v, want nil", errs)
	}
	// 表单自身提交按钮不受解除控制器影响：仍校验失败并显示错误。
	formRulesClick(t, tt, "提交")
	if submits != 0 || failed != 1 || validated != 1 {
		t.Fatalf("表单自身按钮提交 submits=%d failed=%d validated=%d, want 0/1/1",
			submits, failed, validated)
	}
	if !tt.HasText("姓名必填") {
		t.Fatal("表单自身按钮提交应显示规则错误")
	}
}

// TestFormInstanceNoRulesLegacySubmitAndPixels：无 Rules 的旧表单绑定零值实例
// 后与改动前镜像逐像素一致；控制器 Submit 直接调用 FormOnSubmit、不校验、
// 不调失败回调、不调用 Value；GetFieldsError 为每项空串。
func TestFormInstanceNoRulesLegacySubmitAndPixels(t *testing.T) {
	type counts struct {
		submits, failed, validated, valueCalls int
	}
	value := ui.NewSignal("ignored")
	build := func(withController bool) (*ui.Tester, *counts, *FormInstance) {
		c := &counts{}
		inst := &FormInstance{} // 零值可直接绑定使用
		items := []FormItemConfig{{
			Label: "姓名", Help: "请输入姓名",
			Value: func() string { c.valueCalls++; return value.Get() },
			Child: func() { Input(ui.NewSignal("张三"), InputPlaceholder("姓名输入")) },
		}}
		opts := []FormOption{
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { c.submits++ }),
			FormOnFinishFailed(func() { c.failed++ }),
			FormOnValidateFailed(func([]string) { c.validated++ }),
		}
		tt := newFormRulesTester(t, 240, func() {
			if withController {
				withInst := append(append([]FormOption{}, opts...), FormController(inst))
				Form(items, withInst...)
				return
			}
			formExtrasLegacyForm(items, opts...)
		})
		return tt, c, inst
	}
	got, gc, inst := build(true)
	want, wc, _ := build(false)
	formRulesSameImage(t, got, want, "无 Rules + 控制器初始整图应与旧实现一致")

	inst.Submit()
	got.Frame()
	want.Frame()
	if gc.submits != 1 || gc.failed != 0 || gc.validated != 0 || gc.valueCalls != 0 {
		t.Fatalf("无 Rules 控制器 Submit: submits=%d failed=%d validated=%d valueCalls=%d, want 1/0/0/0",
			gc.submits, gc.failed, gc.validated, gc.valueCalls)
	}
	if gotErrs := inst.ValidateFields(); gotErrs != nil {
		t.Fatalf("无 Rules ValidateFields()=%v, want nil", gotErrs)
	}
	if got := inst.ValidateField(0); got != "" {
		t.Fatalf("无 Rules ValidateField(0)=%q, want 空串", got)
	}
	if errs := inst.GetFieldsError(); len(errs) != 1 || errs[0] != "" {
		t.Fatalf("无 Rules GetFieldsError()=%v, want 一个空串（长度=items 数）", errs)
	}
	for _, index := range []int{-1, 0, 1} {
		if got := inst.GetFieldError(index); got != "" {
			t.Fatalf("无 Rules GetFieldError(%d)=%q, want 空串", index, got)
		}
	}
	formRulesSameImage(t, got, want, "无 Rules 控制器 Submit 后整图应与旧实现一致")

	// 表单自身按钮点击同样只调用 OnSubmit 一次，不调用失败回调、不调用 Value。
	formRulesClick(t, got, "提交")
	formRulesClick(t, want, "提交")
	if gc.submits != 2 || gc.failed != 0 || gc.validated != 0 || gc.valueCalls != 0 {
		t.Fatalf("无 Rules 点击提交: submits=%d failed=%d validated=%d valueCalls=%d, want 2/0/0/0",
			gc.submits, gc.failed, gc.validated, gc.valueCalls)
	}
	if wc.submits != 1 || wc.failed != 0 || wc.validated != 0 {
		t.Fatalf("旧实现镜像 submits=%d failed=%d validated=%d, want 1/0/0",
			wc.submits, wc.failed, wc.validated)
	}
	formRulesSameImage(t, got, want, "无 Rules 提交按钮点击后整图应与旧实现一致")
}

// TestFormInstanceValidateFieldsReportsAllFailuresAndUpdatesUI：ValidateFields
// 校验全部含 Rules 项（不短路、不调用 Value of no-Rules 项），返回失败项首条
// 文案；写回规则错误快照与信号并刷新错误文案、子控件 Invalid / Description；
// 不调用提交/失败回调；重复校验不累积。
func TestFormInstanceValidateFieldsReportsAllFailuresAndUpdatesUI(t *testing.T) {
	name, phone, code := ui.NewSignal(""), ui.NewSignal("12"), ui.NewSignal("000000")
	submits, failed, validated, valueCalls := 0, 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 560, func() {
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
				Rules: []FormRule{{Validator: func(v string) string {
					if v != "123456" {
						return "验证码错误"
					}
					return ""
				}}},
				Value: code.Get,
				Child: func() { Input(code, InputPlaceholder("验证码输入")) },
			},
			{
				Label: "备注", Help: "备注帮助",
				Value: func() string { valueCalls++; return "" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("备注输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	// 校验前：规则错误快照全为空串，界面无规则错误、显示 Help、子控件有效。
	if errs := inst.GetFieldsError(); len(errs) != 4 || !slices.Equal(errs, []string{"", "", "", ""}) {
		t.Fatalf("校验前 GetFieldsError()=%v, want 四个空串", errs)
	}
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("校验前 GetFieldError(0)=%q, want 空串", got)
	}
	for _, msg := range []string{"必填", "手机号格式不正确", "验证码错误"} {
		if tt.HasText(msg) {
			t.Fatalf("校验前不应显示规则错误 %q", msg)
		}
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入真实姓名")
	formRulesCheckField(t, tt, "手机号", false, "用于接收通知")
	formRulesCheckField(t, tt, "验证码", false, "请输入六位验证码")
	formRulesCheckField(t, tt, "备注", false, "备注帮助")

	got := inst.ValidateFields()
	want := []string{"必填", "手机号格式不正确", "验证码错误"}
	if !slices.Equal(got, want) {
		t.Fatalf("ValidateFields()=%v, want %v（仅失败项首条文案，按 items 顺序）", got, want)
	}
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("ValidateFields 不应调用提交/失败回调: submits=%d failed=%d validated=%d",
			submits, failed, validated)
	}
	if valueCalls != 0 {
		t.Fatalf("无 Rules 项不应调用 Value: valueCalls=%d", valueCalls)
	}
	// 错误快照立即可读（无需等待帧）：只失败项有文案，其余为空串。
	wantErrs := []string{"必填", "手机号格式不正确", "验证码错误", ""}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, wantErrs) {
		t.Fatalf("校验后 GetFieldsError()=%v, want %v", errs, wantErrs)
	}
	for i, wantErr := range wantErrs {
		if gotErr := inst.GetFieldError(i); gotErr != wantErr {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, gotErr, wantErr)
		}
	}

	tt.Frame()
	for _, msg := range want {
		if n := formRulesCountText(tt, msg); n != 1 {
			t.Fatalf("错误文案 %q 应显示一次，实际 %d 次", msg, n)
		}
	}
	for _, help := range []string{"请输入真实姓名", "用于接收通知", "请输入六位验证码"} {
		if tt.HasText(help) {
			t.Fatalf("错误态不应同时显示帮助文案 %q", help)
		}
	}
	// 无 Rules 的备注项不参与校验：仍显示 Help、子控件有效。
	if !tt.HasText("备注帮助") {
		t.Fatal("无 Rules 项不应因其它字段校验失败而隐藏 Help")
	}
	formRulesCheckField(t, tt, "姓名", true, "必填")
	formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
	formRulesCheckField(t, tt, "验证码", true, "验证码错误")
	formRulesCheckField(t, tt, "备注", false, "备注帮助")

	// 重复显式校验仍失败：不累积文案、不触发回调，快照不变。
	if got = inst.ValidateFields(); !slices.Equal(got, want) {
		t.Fatalf("重复 ValidateFields()=%v, want %v", got, want)
	}
	tt.Frame()
	for _, msg := range want {
		if n := formRulesCountText(tt, msg); n != 1 {
			t.Fatalf("重复校验后错误文案 %q 出现 %d 次, want 1（不累积）", msg, n)
		}
	}
	if submits != 0 || failed != 0 || validated != 0 || valueCalls != 0 {
		t.Fatalf("重复 ValidateFields 仍不应触发回调或调用无 Rules 项 Value: submits=%d failed=%d validated=%d valueCalls=%d",
			submits, failed, validated, valueCalls)
	}
}

// TestFormInstanceValidateFieldsPassClearsErrors：全部通过时 ValidateFields
// 返回 nil、清空规则错误快照与 UI 错误显示、恢复 Help 与子控件有效态；改值
// 本身不清旧错，只有再次成功校验/提交/ResetFields 才清。
func TestFormInstanceValidateFieldsPassClearsErrors(t *testing.T) {
	name := ui.NewSignal("")
	submits, failed, validated := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 280, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Help: "请输入姓名",
			Rules: []FormRule{{Required: true, Message: "姓名必填"}}, Value: name.Get,
			Child: func() { Input(name, InputPlaceholder("姓名输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"姓名必填"}) {
		t.Fatalf("首次 ValidateFields()=%v, want [姓名必填]", got)
	}
	tt.Frame()
	if !tt.HasText("姓名必填") {
		t.Fatal("首次校验失败应显示 姓名必填")
	}
	formRulesCheckField(t, tt, "姓名", true, "姓名必填")

	// 只改值不校验：旧错误与快照保留。
	name.Set("张三")
	tt.Frame()
	if got := inst.GetFieldError(0); got != "姓名必填" {
		t.Fatalf("改值未校验时 GetFieldError(0)=%q, want 旧错误 姓名必填", got)
	}
	if !tt.HasText("姓名必填") {
		t.Fatal("改值未校验时旧错误应保留")
	}
	formRulesCheckField(t, tt, "姓名", true, "姓名必填")

	// 再次显式校验：全部通过，返回 nil 并清错。
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", got)
	}
	if errs := inst.GetFieldsError(); len(errs) != 1 || errs[0] != "" {
		t.Fatalf("通过后 GetFieldsError()=%v, want 一个空串", errs)
	}
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("通过后 GetFieldError(0)=%q, want 空串", got)
	}
	tt.Frame()
	if tt.HasText("姓名必填") || !tt.HasText("请输入姓名") {
		t.Fatalf("通过后应清除错误文案并恢复 Help: 姓名必填=%v 请输入姓名=%v",
			tt.HasText("姓名必填"), tt.HasText("请输入姓名"))
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("ValidateFields 通过也不应调用提交/失败回调: submits=%d failed=%d validated=%d",
			submits, failed, validated)
	}
}

// TestFormInstanceSubmitCallbackOrderAndOnce：控制器 Submit 走与按钮相同的
// 完整提交路径：每次失败先 FormOnValidateFailed 再次 FormOnFinishFailed 各
// 一次、不调 FormOnSubmit；修正后成功只调用 FormOnSubmit 一次并清错；重复
// 提交每次各自恰好触发一轮回调。
func TestFormInstanceSubmitCallbackOrderAndOnce(t *testing.T) {
	first, second := ui.NewSignal(""), ui.NewSignal("")
	var order []string
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}}, Value: first.Get,
				Child: func() { Input(first, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Rules: []FormRule{{Required: true, Message: "乙必填"}}, Value: second.Get,
				Child: func() { Input(second, InputPlaceholder("乙输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { order = append(order, "submit") }),
			FormOnValidateFailed(func(errors []string) {
				order = append(order, "validate:"+strings.Join(errors, ","))
			}),
			FormOnFinishFailed(func() { order = append(order, "finishFailed") }))
	})
	failRound := []string{"validate:甲必填,乙必填", "finishFailed"}
	inst.Submit()
	tt.Frame()
	if !slices.Equal(order, failRound) {
		t.Fatalf("首次失败 Submit 回调顺序=%v, want %v", order, failRound)
	}
	if !tt.HasText("甲必填") || !tt.HasText("乙必填") {
		t.Fatal("失败 Submit 应写回并显示两条规则错误")
	}
	formRulesCheckField(t, tt, "甲", true, "甲必填")
	formRulesCheckField(t, tt, "乙", true, "乙必填")

	// 重复失败：每次 Submit 各自再触发一组失败回调（顺序不变、仍不调 OnSubmit）。
	inst.Submit()
	tt.Frame()
	wantTwice := append(append([]string{}, failRound...), failRound...)
	if !slices.Equal(order, wantTwice) {
		t.Fatalf("重复失败 Submit 回调顺序=%v, want %v", order, wantTwice)
	}

	// 修正后成功：仅追加一次 submit，清空规则错误、恢复 Help，失败回调不再触发。
	first.Set("甲值")
	second.Set("乙值")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	wantSuccess := append(append([]string{}, wantTwice...), "submit")
	if !slices.Equal(order, wantSuccess) {
		t.Fatalf("成功 Submit 回调顺序=%v, want %v", order, wantSuccess)
	}
	if tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatal("成功 Submit 后应清空规则错误")
	}
	formRulesCheckField(t, tt, "甲", false, "甲帮助")
	formRulesCheckField(t, tt, "乙", false, "乙帮助")
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("成功 Submit 后 GetFieldsError()=%v, want 两个空串", errs)
	}

	// 通过后再次 Submit：每次调用 FormOnSubmit 恰好一次（不缓存结果）。
	inst.Submit()
	if !slices.Equal(order, append(append([]string{}, wantSuccess...), "submit")) {
		t.Fatalf("再次成功 Submit 后回调顺序=%v, want 追加一次 submit", order)
	}
}

// TestFormInstanceFieldErrorGetters：GetFieldError / GetFieldsError 的下标、
// 越界、未校验、无 Rules 项、nil Value 含 Rules 项与成功清空，以及返回副本
// 的独立性；与 ValidateFields 仅返回失败项的区别。
func TestFormInstanceFieldErrorGetters(t *testing.T) {
	name, phone, code := ui.NewSignal(""), ui.NewSignal("13800138000"), ui.NewSignal("abc")
	noteValueCalls := 0
	inst := NewFormInstance()
	newFormRulesTester(t, 560, func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true}}, Value: name.Get,
				Child: func() { Input(name, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "手机号", Help: "手机号帮助",
				Rules: []FormRule{{Pattern: `^1\d{10}$`, Message: "手机号格式不正确"}}, Value: phone.Get,
				Child: func() { Input(phone, InputPlaceholder("手机号输入")) },
			},
			{
				Label: "备注", Help: "备注帮助",
				Value: func() string { noteValueCalls++; return "" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("备注输入")) },
			},
			{
				Label: "编码", Help: "编码帮助",
				Rules: []FormRule{{Pattern: `^[A-Z]+$`, Message: "编码需大写"}}, Value: code.Get,
				Child: func() { Input(code, InputPlaceholder("编码输入")) },
			},
			{
				Label: "空规则", Help: "空规则帮助",
				Rules: []FormRule{{}}, // 含 Rules 但零值规则：Value nil 按空串通过
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("空规则输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() {}),
			FormOnFinishFailed(func() {}))
	})
	// 未校验前：已绑定，GetFieldsError 长度 = items 数且全为空串；越界安全。
	if errs := inst.GetFieldsError(); len(errs) != 5 || !slices.Equal(errs, []string{"", "", "", "", ""}) {
		t.Fatalf("未校验 GetFieldsError()=%v, want 五个空串", errs)
	}
	for _, index := range []int{-1, 0, 1, 2, 3, 4, 5, 99} {
		if got := inst.GetFieldError(index); got != "" {
			t.Fatalf("未校验 GetFieldError(%d)=%q, want 空串", index, got)
		}
	}

	// ValidateFields 只返回失败项文案；GetFieldsError 返回全部项（含通过/无 Rules 项的空串）。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"必填", "编码需大写"}) {
		t.Fatalf("ValidateFields()=%v, want [必填 编码需大写]", got)
	}
	wantErrs := []string{"必填", "", "", "编码需大写", ""}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, wantErrs) {
		t.Fatalf("校验后 GetFieldsError()=%v, want %v", errs, wantErrs)
	}
	for i, wantErr := range wantErrs {
		if got := inst.GetFieldError(i); got != wantErr {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, got, wantErr)
		}
	}
	for _, index := range []int{-1, 5, 99} {
		if got := inst.GetFieldError(index); got != "" {
			t.Fatalf("越界 GetFieldError(%d)=%q, want 空串", index, got)
		}
	}
	if noteValueCalls != 0 {
		t.Fatalf("无 Rules 项不应调用 Value: noteValueCalls=%d", noteValueCalls)
	}

	// 返回的是独立副本：改写它不改变控制器内部状态。
	snapshot := inst.GetFieldsError()
	snapshot[0] = "外部改写"
	snapshot[3] = ""
	if got := inst.GetFieldError(0); got != "必填" {
		t.Fatalf("改写 GetFieldsError 返回值后 GetFieldError(0)=%q, want 必填", got)
	}
	if got := inst.GetFieldError(3); got != "编码需大写" {
		t.Fatalf("改写 GetFieldsError 返回值后 GetFieldError(3)=%q, want 编码需大写", got)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, wantErrs) {
		t.Fatalf("改写副本后 GetFieldsError()=%v, want %v", errs, wantErrs)
	}

	// 修正后成功校验：快照全部清空，GetFieldError 全部为空串。
	name.Set("张三")
	code.Set("ABC")
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", got)
	}
	if errs := inst.GetFieldsError(); len(errs) != 5 || !slices.Equal(errs, []string{"", "", "", "", ""}) {
		t.Fatalf("成功后 GetFieldsError()=%v, want 五个空串", errs)
	}
	for i := 0; i < 5; i++ {
		if got := inst.GetFieldError(i); got != "" {
			t.Fatalf("成功后 GetFieldError(%d)=%q, want 空串", i, got)
		}
	}
	if noteValueCalls != 0 {
		t.Fatalf("成功校验也不应调用无 Rules 项 Value: noteValueCalls=%d", noteValueCalls)
	}
}

// TestFormInstanceSkipsItemsWithoutRules：含 Rules 表单中的无 Rules 项不被
// ValidateFields / ValidateField 校验、不调用 Value、GetFieldError 永远为空；
// 它的 Help 与有效态不受其它项规则错误影响；全部含 Rules 项通过后 Submit
// 提交，无 Rules 项仍不参与。
func TestFormInstanceSkipsItemsWithoutRules(t *testing.T) {
	ruleVal := ui.NewSignal("")
	noRuleCalls := 0
	submits, failed, validated := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "规则项", Help: "规则帮助",
				Rules: []FormRule{{Required: true, Message: "规则项必填"}}, Value: ruleVal.Get,
				Child: func() { Input(ruleVal, InputPlaceholder("规则项输入")) },
			},
			{
				Label: "无规则项", Help: "无规则帮助",
				Value: func() string { noRuleCalls++; return "" },
				Child: func() { Input(ui.NewSignal("保持"), InputPlaceholder("无规则项输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	if got := inst.ValidateField(1); got != "" {
		t.Fatalf("无 Rules 项 ValidateField(1)=%q, want 空串", got)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"规则项必填"}) {
		t.Fatalf("ValidateFields()=%v, want [规则项必填]", got)
	}
	if noRuleCalls != 0 {
		t.Fatalf("无 Rules 项不应调用 Value: noRuleCalls=%d", noRuleCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"规则项必填", ""}) {
		t.Fatalf("GetFieldsError()=%v, want [规则项必填 空串]", errs)
	}
	if got := inst.GetFieldError(1); got != "" {
		t.Fatalf("无 Rules 项 GetFieldError(1)=%q, want 空串", got)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "规则项", true, "规则项必填")
	formRulesCheckField(t, tt, "无规则项", false, "无规则帮助")
	if !tt.HasText("无规则帮助") {
		t.Fatal("其它项规则失败时无 Rules 项仍应显示 Help")
	}

	// 修正规则项后 Submit：全部含 Rules 项通过，无 Rules 项仍不调用 Value。
	ruleVal.Set("ok")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	if submits != 1 || failed != 0 || validated != 0 || noRuleCalls != 0 {
		t.Fatalf("修正后 Submit: submits=%d failed=%d validated=%d noRuleCalls=%d, want 1/0/0/0",
			submits, failed, validated, noRuleCalls)
	}
	formRulesCheckField(t, tt, "规则项", false, "规则帮助")
	formRulesCheckField(t, tt, "无规则项", false, "无规则帮助")
}

// TestFormInstanceValidateFieldSingle：本地扩展 ValidateField 只校验并写回
// 指定项，不触碰其它项的规则错误、不调用任何提交/失败回调；无 Rules 项、
// 越界下标安全返回空串且不调用 Value。
func TestFormInstanceValidateFieldSingle(t *testing.T) {
	first, second := ui.NewSignal(""), ui.NewSignal("")
	noRuleValueCalls := 0
	submits, failed, validated := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 400, func() {
		Form([]FormItemConfig{
			{
				Label: "甲", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}}, Value: first.Get,
				Child: func() { Input(first, InputPlaceholder("甲输入")) },
			},
			{
				Label: "乙", Help: "乙帮助",
				Rules: []FormRule{{Required: true, Message: "乙必填"}}, Value: second.Get,
				Child: func() { Input(second, InputPlaceholder("乙输入")) },
			},
			{
				Label: "丙", Help: "丙帮助",
				Value: func() string { noRuleValueCalls++; return "" },
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丙输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})

	// 只校验第 0 项：仅它失败、写错与显示错误；第 1 项保持空与 Help。
	if got := inst.ValidateField(0); got != "甲必填" {
		t.Fatalf("ValidateField(0)=%q, want 甲必填", got)
	}
	if got := inst.GetFieldError(1); got != "" {
		t.Fatalf("ValidateField(0) 不应写第 1 项: GetFieldError(1)=%q", got)
	}
	tt.Frame()
	if !tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatalf("ValidateField(0) 界面应只显示甲必填: 甲=%v 乙=%v",
			tt.HasText("甲必填"), tt.HasText("乙必填"))
	}
	formRulesCheckField(t, tt, "甲", true, "甲必填")
	formRulesCheckField(t, tt, "乙", false, "乙帮助")

	// 再校验第 1 项：两项均有存储错误与显示；随后仅第 0 项通过只清第 0 项。
	if got := inst.ValidateField(1); got != "乙必填" {
		t.Fatalf("ValidateField(1)=%q, want 乙必填", got)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"甲必填", "乙必填", ""}) {
		t.Fatalf("两次单字段校验后 GetFieldsError()=%v, want [甲必填 乙必填 空串]", errs)
	}
	tt.Frame()
	if !tt.HasText("乙必填") {
		t.Fatal("ValidateField(1) 应显示 乙必填")
	}
	first.Set("甲值")
	tt.Frame()
	if got := inst.ValidateField(0); got != "" {
		t.Fatalf("修正后 ValidateField(0)=%q, want 空串", got)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "乙必填", ""}) {
		t.Fatalf("ValidateField(0) 通过后 GetFieldsError()=%v, want [空串 乙必填 空串]", errs)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "甲", false, "甲帮助")
	formRulesCheckField(t, tt, "乙", true, "乙必填")

	// 无 Rules 项与越界下标：返回空串，不调用 Value，不改变任何状态。
	for _, index := range []int{2, -1, 3, 99} {
		if got := inst.ValidateField(index); got != "" {
			t.Fatalf("ValidateField(%d)=%q, want 空串", index, got)
		}
	}
	if noRuleValueCalls != 0 {
		t.Fatalf("ValidateField 不应调用无 Rules 项 Value: noRuleValueCalls=%d", noRuleValueCalls)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "乙必填", ""}) {
		t.Fatalf("无 Rules/越界 ValidateField 不应改变状态: %v", errs)
	}
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("ValidateField 不应调用提交/失败回调: submits=%d failed=%d validated=%d",
			submits, failed, validated)
	}

	// 全部校验仍按 items 顺序只看仍未通过的第 1 项。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("随后 ValidateFields()=%v, want [乙必填]", got)
	}
}

// TestFormInstanceResetFieldsKeepsValuesAndExternalInvalid：ResetFields 清空全部
// 规则错误与规则错误的 UI 显示，但不重置应用信号值、不改写/清除外部动态
// InvalidSignal 或静态 Invalid、不调用提交/失败回调；外部错误仍按既有优先级
// 显示；之后 Submit 重新计算。
func TestFormInstanceResetFieldsKeepsValuesAndExternalInvalid(t *testing.T) {
	name, user, nick := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	ext := ui.NewSignal(true)
	submits, failed, validated := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 500, func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Help: "请输入姓名",
				Rules: []FormRule{{Required: true, Message: "姓名必填"}}, Value: name.Get,
				Child: func() { Input(name, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "用户名", Help: "请输入用户名",
				InvalidSignal: ext, InvalidText: "服务端判定已占用",
				Rules: []FormRule{{Required: true, Message: "规则必填"}}, Value: user.Get,
				Child: func() { Input(user, InputPlaceholder("用户名输入")) },
			},
			{
				Label: "昵称", Help: "请输入昵称",
				Invalid: true, InvalidText: "静态外部错误",
				Rules: []FormRule{{Required: true, Message: "昵称必填"}}, Value: nick.Get,
				Child: func() { Input(nick, InputPlaceholder("昵称输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	// 提交前：外部动态/静态错误已显示（既有优先级），规则错误快照为空。
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "", ""}) {
		t.Fatalf("提交前 GetFieldsError()=%v, want 三个空串", errs)
	}
	if !tt.HasText("服务端判定已占用") || !tt.HasText("静态外部错误") {
		t.Fatal("提交前应显示外部动态/静态错误文案")
	}

	inst.Submit()
	tt.Frame()
	if submits != 0 || failed != 1 || validated != 1 {
		t.Fatalf("首次失败 Submit: submits=%d failed=%d validated=%d, want 0/1/1",
			submits, failed, validated)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"姓名必填", "规则必填", "昵称必填"}) {
		t.Fatalf("失败 Submit 后 GetFieldsError()=%v, want 三条规则错误", errs)
	}
	if !tt.HasText("姓名必填") || tt.HasText("规则必填") || tt.HasText("昵称必填") {
		t.Fatalf("失败 Submit 显示优先级错误: 姓名=%v 规则=%v 昵称=%v",
			tt.HasText("姓名必填"), tt.HasText("规则必填"), tt.HasText("昵称必填"))
	}
	formRulesCheckField(t, tt, "姓名", true, "姓名必填")
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")
	formRulesCheckField(t, tt, "昵称", true, "静态外部错误")

	// 改姓名值但不校验：旧规则错误保留；ResetFields 清规则错误但保留值/外部状态。
	name.Set("张三")
	tt.Frame()
	if !tt.HasText("姓名必填") {
		t.Fatal("只改值未校验时旧规则错误应保留")
	}
	inst.ResetFields()
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "", ""}) {
		t.Fatalf("ResetFields 后 GetFieldsError()=%v, want 三个空串", errs)
	}
	for i := 0; i < 3; i++ {
		if got := inst.GetFieldError(i); got != "" {
			t.Fatalf("ResetFields 后 GetFieldError(%d)=%q, want 空串", i, got)
		}
	}
	if name.Get() != "张三" {
		t.Fatalf("ResetFields 不应重置应用信号值: name=%q, want 张三", name.Get())
	}
	if user.Get() != "" || nick.Get() != "" {
		t.Fatalf("ResetFields 不应改动其它应用信号值: user=%q nick=%q", user.Get(), nick.Get())
	}
	if !ext.Get() {
		t.Fatal("ResetFields 不应改写外部 InvalidSignal")
	}
	if submits != 0 || failed != 1 || validated != 1 {
		t.Fatalf("ResetFields 不应调用提交/失败回调: submits=%d failed=%d validated=%d",
			submits, failed, validated)
	}
	tt.Frame()
	if tt.HasText("姓名必填") {
		t.Fatal("ResetFields 后应清除姓名规则错误文案")
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	// 外部错误（动态信号为真 / 静态 Invalid）不被 ResetFields 清除或改写。
	if !tt.HasText("服务端判定已占用") {
		t.Fatal("ResetFields 后外部动态错误仍应显示")
	}
	formRulesCheckField(t, tt, "用户名", true, "服务端判定已占用")
	if !tt.HasText("静态外部错误") {
		t.Fatal("ResetFields 后静态 Invalid 仍应显示")
	}
	formRulesCheckField(t, tt, "昵称", true, "静态外部错误")

	// 关闭外部动态错误：用户名的规则错误确实已被清，恢复 Help 与有效态。
	ext.Set(false)
	tt.Frame()
	if tt.HasText("服务端判定已占用") || tt.HasText("规则必填") {
		t.Fatal("关闭外部动态错误后不应残留规则错误，也不应再显示外部文案")
	}
	formRulesCheckField(t, tt, "用户名", false, "请输入用户名")

	// 再次 Submit：重新校验（姓名通过、另两项空值失败），不还原已清掉的旧错。
	inst.Submit()
	tt.Frame()
	if submits != 0 || failed != 2 || validated != 2 {
		t.Fatalf("Reset 后再次 Submit: submits=%d failed=%d validated=%d, want 0/2/2",
			submits, failed, validated)
	}
	if ext.Get() {
		t.Fatal("Submit 不应改写外部 InvalidSignal")
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", "规则必填", "昵称必填"}) {
		t.Fatalf("Reset 后重新校验 GetFieldsError()=%v, want [空串 规则必填 昵称必填]", errs)
	}
	if tt.HasText("姓名必填") {
		t.Fatal("姓名已通过，不应重新出现旧错误")
	}
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	if !tt.HasText("规则必填") {
		t.Fatal("外部动态错误关闭时应显示重新校验得到的 规则必填")
	}
	formRulesCheckField(t, tt, "用户名", true, "规则必填")
	formRulesCheckField(t, tt, "昵称", true, "静态外部错误")
}

// TestFormInstanceExternalInvalidPriority：外部静态 Invalid 与动态 InvalidSignal
// 优先级在控制器校验路径中保持——ValidateFields 写入的规则错误保存在快照与
// 信号中，但界面/朗读优先显示外部文案；动态信号关闭后立刻露出已存规则错误；
// 规则通过时只清规则错误，不改写外部状态（静态 Invalid 仍显示外部文案）。
func TestFormInstanceExternalInvalidPriority(t *testing.T) {
	dynVal, staticVal := ui.NewSignal(""), ui.NewSignal("")
	ext := ui.NewSignal(true)
	submits, failed, validated := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 420, func() {
		Form([]FormItemConfig{
			{
				Label: "动态", Help: "动态帮助",
				InvalidSignal: ext, InvalidText: "服务端判定已占用",
				Rules: []FormRule{{Required: true, Message: "动态规则必填"}}, Value: dynVal.Get,
				Child: func() { Input(dynVal, InputPlaceholder("动态输入")) },
			},
			{
				Label: "静态", Help: "静态帮助",
				Invalid: true, InvalidText: "静态外部错误",
				Rules: []FormRule{{Required: true, Message: "静态规则必填"}}, Value: staticVal.Get,
				Child: func() { Input(staticVal, InputPlaceholder("静态输入")) },
			},
		},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func([]string) { validated++ }))
	})
	// 初始：外部错误优先显示，尚未校验、无规则错误。
	if !tt.HasText("服务端判定已占用") || !tt.HasText("静态外部错误") {
		t.Fatal("初始应显示外部动态/静态错误文案")
	}
	if tt.HasText("动态规则必填") || tt.HasText("静态规则必填") {
		t.Fatal("未校验前不应显示规则错误")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"动态规则必填", "静态规则必填"}) {
		t.Fatalf("ValidateFields()=%v, want [动态规则必填 静态规则必填]", got)
	}
	wantErrs := []string{"动态规则必填", "静态规则必填"}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, wantErrs) {
		t.Fatalf("GetFieldsError()=%v, want 规则错误 %v（外部 Invalid 不计入）", errs, wantErrs)
	}
	tt.Frame()
	// 外部 invalid 为真：界面/无障碍优先外部文案；规则文案不显示。
	for _, extMsg := range []string{"服务端判定已占用", "静态外部错误"} {
		if n := formRulesCountText(tt, extMsg); n != 1 {
			t.Fatalf("外部文案 %q 应显示一次，实际 %d 次", extMsg, n)
		}
	}
	if tt.HasText("动态规则必填") || tt.HasText("静态规则必填") {
		t.Fatal("外部 invalid 为真时不应显示规则错误文案")
	}
	formRulesCheckField(t, tt, "动态", true, "服务端判定已占用")
	formRulesCheckField(t, tt, "静态", true, "静态外部错误")

	// 动态外部信号关闭（不重新校验）：立刻露出已存的规则错误；静态仍优先。
	ext.Set(false)
	tt.Frame()
	if n := formRulesCountText(tt, "动态规则必填"); n != 1 {
		t.Fatalf("外部动态关闭后规则错误应显示一次，实际 %d 次", n)
	}
	formRulesCheckField(t, tt, "动态", true, "动态规则必填")
	if !tt.HasText("静态外部错误") || tt.HasText("静态规则必填") {
		t.Fatal("静态 Invalid 仍应优先显示静态外部错误")
	}
	if got := inst.GetFieldError(0); got != "动态规则必填" {
		t.Fatalf("外部动态关闭后 GetFieldError(0)=%q, want 动态规则必填", got)
	}

	// 值改好并显式校验通过：只清规则错误，不改写外部状态；静态 Invalid 仍显示外部文案。
	dynVal.Set("ok")
	staticVal.Set("ok")
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", got)
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"", ""}) {
		t.Fatalf("通过后 GetFieldsError()=%v, want 两个空串", errs)
	}
	tt.Frame()
	if tt.HasText("动态规则必填") || tt.HasText("静态规则必填") {
		t.Fatal("规则通过后应立即清除规则错误文案")
	}
	formRulesCheckField(t, tt, "动态", false, "动态帮助")
	if !tt.HasText("静态外部错误") {
		t.Fatal("规则通过不应清除静态外部错误显示")
	}
	formRulesCheckField(t, tt, "静态", true, "静态外部错误")
	if ext.Get() {
		t.Fatal("ValidateFields 不应改写外部 InvalidSignal")
	}
	if submits != 0 || failed != 0 || validated != 0 {
		t.Fatalf("ValidateFields 不应调用提交/失败回调: submits=%d failed=%d validated=%d",
			submits, failed, validated)
	}
}

// TestFormInstanceRebindLastBuiltWinsAndOldFormStillWorks：同一实例绑定到两个
// Form 时后构建者（乙）生效；旧表单（甲）仍正常渲染，其自身按钮仍独立校验/
// 刷新错误；控制器 ResetFields/Submit 只作用于当前目标，不影响旧表单自己
// 的提交路径。
func TestFormInstanceRebindLastBuiltWinsAndOldFormStillWorks(t *testing.T) {
	aVal, bVal := ui.NewSignal(""), ui.NewSignal("")
	inst := NewFormInstance()
	var aSubmits, aFailed, bSubmits, bFailed int
	tt := newFormRulesTester(t, 560, func() {
		Form([]FormItemConfig{{
			Label: "甲", Help: "甲帮助",
			Rules: []FormRule{{Required: true, Message: "甲必填"}}, Value: aVal.Get,
			Child: func() { Input(aVal, InputPlaceholder("甲输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交A", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { aSubmits++ }),
			FormOnFinishFailed(func() { aFailed++ }))
		Form([]FormItemConfig{{
			Label: "乙", Help: "乙帮助",
			Rules: []FormRule{{Required: true, Message: "乙必填"}}, Value: bVal.Get,
			Child: func() { Input(bVal, InputPlaceholder("乙输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交B", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { bSubmits++ }),
			FormOnFinishFailed(func() { bFailed++ }))
	})
	// 控制器指向最后构建的乙：GetFieldsError 长度为其 items 数。
	if errs := inst.GetFieldsError(); len(errs) != 1 {
		t.Fatalf("重绑后 GetFieldsError 长度=%d, want 1（后构建的乙）", len(errs))
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("重绑后 ValidateFields()=%v, want [乙必填]", got)
	}
	tt.Frame()
	if !tt.HasText("乙必填") || tt.HasText("甲必填") {
		t.Fatalf("控制器校验应只写乙的规则错误: 乙=%v 甲=%v",
			tt.HasText("乙必填"), tt.HasText("甲必填"))
	}
	if got := inst.GetFieldError(0); got != "乙必填" {
		t.Fatalf("重绑后 GetFieldError(0)=%q, want 乙必填", got)
	}

	// 旧表单甲自己的提交按钮仍独立校验、显示自己的错误并调用自己的失败回调。
	formRulesClick(t, tt, "提交A")
	if aFailed != 1 || aSubmits != 0 || bFailed != 0 || bSubmits != 0 {
		t.Fatalf("甲自身提交: aSubmits=%d aFailed=%d bSubmits=%d bFailed=%d, want 0/1/0/0",
			aSubmits, aFailed, bSubmits, bFailed)
	}
	if !tt.HasText("甲必填") || !tt.HasText("乙必填") {
		t.Fatal("甲自身提交应显示甲必填，且乙的既有错误保留")
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{"乙必填"}) {
		t.Fatalf("甲自身提交不应改变控制器的乙快照: %v", errs)
	}
	// 乙自己的 footer 按钮也仍可校验失败，并向乙自己的失败回调计数一次。
	formRulesClick(t, tt, "提交B")
	if aFailed != 1 || aSubmits != 0 || bFailed != 1 || bSubmits != 0 {
		t.Fatalf("乙自身提交: aSubmits=%d aFailed=%d bSubmits=%d bFailed=%d, want 0/1/0/1",
			aSubmits, aFailed, bSubmits, bFailed)
	}

	// 控制器 ResetFields 只清当前目标乙；甲的规则错误与界面显示保留。
	inst.ResetFields()
	tt.Frame()
	if !tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatalf("控制器 ResetFields 应只清乙: 甲=%v 乙=%v",
			tt.HasText("甲必填"), tt.HasText("乙必填"))
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
		t.Fatalf("控制器 ResetFields 后 GetFieldsError()=%v, want [空串]", errs)
	}

	// 甲修正后用自己的按钮提交通过并清错；乙仍由控制器驱动。
	aVal.Set("甲值")
	tt.Frame()
	formRulesClick(t, tt, "提交A")
	if aSubmits != 1 || aFailed != 1 || tt.HasText("甲必填") {
		t.Fatalf("甲修正后自身提交: aSubmits=%d aFailed=%d 甲必填=%v, want 1/1/false",
			aSubmits, aFailed, tt.HasText("甲必填"))
	}
	if !tt.HasText("甲帮助") {
		t.Fatal("甲自身提交通过后应恢复帮助文案")
	}
	if !tt.HasText("乙帮助") || tt.HasText("乙必填") {
		t.Fatal("甲自身提交不应刷新或改变乙的显示")
	}

	// 乙修正后控制器 Submit 成功：只影响乙自己的回调/显示。
	bVal.Set("乙值")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	if bSubmits != 1 || bFailed != 1 || aSubmits != 1 || aFailed != 1 {
		t.Fatalf("乙控制器 Submit: aSubmits=%d aFailed=%d bSubmits=%d bFailed=%d, want 1/1/1/1",
			aSubmits, aFailed, bSubmits, bFailed)
	}
	if !tt.HasText("甲帮助") || !tt.HasText("乙帮助") {
		t.Fatal("甲乙都通过后应各自显示帮助文案")
	}
	if errs := inst.GetFieldsError(); !slices.Equal(errs, []string{""}) {
		t.Fatalf("乙成功后 GetFieldsError()=%v, want [空串]", errs)
	}
}

// TestFormInstanceControllerOptionsLastWins：同一 Form 多次传 FormController
// 时最后一个选项生效；后传 nil 解除绑定但不影响表单自身按钮的规则校验，
// 前一个实例不会收到任何回调或错误写入。
func TestFormInstanceControllerOptionsLastWins(t *testing.T) {
	t.Run("LastInstanceWins", func(t *testing.T) {
		val := ui.NewSignal("")
		firstInst, secondInst := NewFormInstance(), NewFormInstance()
		tt := newFormRulesTester(t, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "请输入姓名",
				Rules: []FormRule{{Required: true, Message: "姓名必填"}}, Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormController(firstInst), FormController(secondInst),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() {}), FormOnFinishFailed(func() {}))
		})
		if got := secondInst.ValidateFields(); !slices.Equal(got, []string{"姓名必填"}) {
			t.Fatalf("后传实例 ValidateFields()=%v, want [姓名必填]", got)
		}
		tt.Frame()
		if !tt.HasText("姓名必填") {
			t.Fatal("后传实例应驱动界面显示规则错误")
		}
		if errs := firstInst.GetFieldsError(); errs != nil {
			t.Fatalf("前一个实例不应被绑定: GetFieldsError()=%v, want nil", errs)
		}
		firstInst.Submit()
		firstInst.ResetFields()
		if got := firstInst.ValidateFields(); got != nil {
			t.Fatalf("前一个实例 ValidateFields()=%v, want nil", got)
		}
		if got := firstInst.GetFieldError(0); got != "" {
			t.Fatalf("前一个实例 GetFieldError(0)=%q, want 空串", got)
		}
		if errs := secondInst.GetFieldsError(); !slices.Equal(errs, []string{"姓名必填"}) {
			t.Fatalf("前一个实例的操作不应影响后传实例: %v", errs)
		}
	})

	t.Run("NilUnbindsButFormStillValidates", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		submits, failed, validated := 0, 0, 0
		tt := newFormRulesTester(t, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "请输入姓名",
				Rules: []FormRule{{Required: true, Message: "姓名必填"}}, Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst), FormController(nil),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
		})
		inst.Submit()
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("解除绑定后 ValidateFields()=%v, want nil", got)
		}
		inst.ResetFields()
		tt.Frame()
		if submits != 0 || failed != 0 || validated != 0 || tt.HasText("姓名必填") {
			t.Fatalf("解除绑定后控制器调用不应生效: submits=%d failed=%d validated=%d 文案=%v",
				submits, failed, validated, tt.HasText("姓名必填"))
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("解除绑定后 GetFieldsError()=%v, want nil", errs)
		}
		// FormController(nil) 只解除控制器绑定，不关闭表单自身的规则校验。
		formRulesClick(t, tt, "提交")
		if submits != 0 || failed != 1 || validated != 1 {
			t.Fatalf("表单自身按钮提交: submits=%d failed=%d validated=%d, want 0/1/1",
				submits, failed, validated)
		}
		if !tt.HasText("姓名必填") {
			t.Fatal("解除控制器后表单自身按钮仍应显示规则错误")
		}
	})
}

// TestFormInstanceValueReadsMultipleSignalsFresh：每次 ValidateFields / Submit
// 都重新调用 Value 闭包读取多个信号的最新组合值，不缓存结果；仅 Signals 改变
// 而未校验时旧错保留；从通过改回失败也能被下次校验/提交发现。
func TestFormInstanceValueReadsMultipleSignalsFresh(t *testing.T) {
	first, second := ui.NewSignal("张"), ui.NewSignal("")
	valueCalls := 0
	submits, failed := 0, 0
	inst := NewFormInstance()
	tt := newFormRulesTester(t, 240, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Help: "输入完整姓名",
			Rules: []FormRule{{MinLen: 2}},
			Value: func() string { valueCalls++; return first.Get() + second.Get() },
			Child: func() { Input(first, InputPlaceholder("姓名输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	min2 := fmt.Sprintf(DefaultLocale().FormMinLenFormat, 2)

	// “张” 1 rune：失败；Value 在本次校验被调用一次。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{min2}) {
		t.Fatalf("单信号值 ValidateFields()=%v, want [%s]", got, min2)
	}
	if valueCalls != 1 {
		t.Fatalf("首次 ValidateFields 后 valueCalls=%d, want 1", valueCalls)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "姓名", true, min2)

	// 第二个信号补 “小明” → “张小明” 3 rune：重新读取组合值后通过。
	second.Set("小明")
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("第二信号补齐后 ValidateFields()=%v, want nil", got)
	}
	if valueCalls != 2 {
		t.Fatalf("第二次 ValidateFields 后 valueCalls=%d, want 2", valueCalls)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "姓名", false, "输入完整姓名")

	// 只改第一信号为单字、第二信号清空：不能缓存上次通过结果，必须再次失败。
	first.Set("李")
	second.Set("")
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{min2}) {
		t.Fatalf("改回单字后 ValidateFields()=%v, want [%s]", got, min2)
	}
	if valueCalls != 3 {
		t.Fatalf("第三次 ValidateFields 后 valueCalls=%d, want 3", valueCalls)
	}
	tt.Frame()
	formRulesCheckField(t, tt, "姓名", true, min2)

	// 第一信号补成两字：通过；随后 Submit 同样重新读取组合值（第 5 次调用）。
	first.Set("李四")
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("第一信号两字后 ValidateFields()=%v, want nil", got)
	}
	if valueCalls != 4 {
		t.Fatalf("第四次 ValidateFields 后 valueCalls=%d, want 4", valueCalls)
	}
	inst.Submit()
	tt.Frame()
	if submits != 1 || failed != 0 || valueCalls != 5 {
		t.Fatalf("通过后 Submit: submits=%d failed=%d valueCalls=%d, want 1/0/5",
			submits, failed, valueCalls)
	}
	formRulesCheckField(t, tt, "姓名", false, "输入完整姓名")
}

// TestFormInstanceConcurrentAccess：控制器内部绑定/错误快照的互斥保护——多个
// 协程并发 ValidateFields / ValidateField / ResetFields / Submit 与读取不 panic、
// 不丢回调；并发结束后控制器与界面仍正常。Value 不读信号，避免测试自身跨协程
// 读 MyGo 信号（MyGo 信号归属窗口线程）。
func TestFormInstanceConcurrentAccess(t *testing.T) {
	inst := NewFormInstance()
	var submits, failed, validated atomic.Int64
	tt := newFormRulesTester(t, 220, func() {
		Form([]FormItemConfig{{
			Label: "并发", Help: "并发帮助",
			Rules: []FormRule{{Required: true, Message: "并发必填"}},
			Value: func() string { return "" },
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("并发输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits.Add(1) }),
			FormOnFinishFailed(func() { failed.Add(1) }),
			FormOnValidateFailed(func([]string) { validated.Add(1) }))
	})
	const goroutines, rounds = 6, 20
	var wg sync.WaitGroup
	var submitCalls atomic.Int64
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发必填"}) {
					t.Errorf("并发 ValidateFields()=%v, want [并发必填]", got)
				}
				if errs := inst.GetFieldsError(); len(errs) != 1 {
					t.Errorf("并发 GetFieldsError() 长度=%d, want 1", len(errs))
				}
				if got := inst.GetFieldError(-1); got != "" {
					t.Errorf("并发 GetFieldError(-1)=%q, want 空串", got)
				}
				switch i % 3 {
				case 0:
					inst.ResetFields()
				case 1:
					if got := inst.ValidateField(0); got != "并发必填" {
						t.Errorf("并发 ValidateField(0)=%q, want 并发必填", got)
					}
				default:
					submitCalls.Add(1)
					inst.Submit()
				}
			}
		}()
	}
	wg.Wait()
	// 每次 Submit 恰好触发一组失败回调：OnValidateFailed 与 OnFinishFailed 各一次，
	// 不调用 OnSubmit。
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

	// 并发结束后控制器仍可用：重新校验并刷新界面与无障碍状态。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发必填"}) {
		t.Fatalf("并发结束后 ValidateFields()=%v, want [并发必填]", got)
	}
	tt.Frame()
	if !tt.HasText("并发必填") {
		t.Fatal("并发结束后界面应显示并发必填")
	}
	formRulesCheckField(t, tt, "并发", true, "并发必填")
}

package ant_test

import (
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (use fbt* from uiux_form_blur_trigger_test.go) ----------

// 默认无逐项触发选项：继承 Form 级（Form 默认 onChange / Form onBlur）。
func TestFormItemTriggerInheritance(t *testing.T) {
	t.Run("FormDefaultInheritsOnChange", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("x")
		tt := fiMount(t, 300, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		sig.Set("")
		fiSettle(tt)
		if !tt.HasText("字段必填") {
			t.Fatal("Form 默认时未传触发选项的 FormItem 应继承 onChange 实时校验")
		}
		if got := inst.GetFieldError("字段"); got != "" {
			t.Fatalf("纯 onChange 实时校验不应写控制器快照: %q", got)
		}
	})

	t.Run("FormOnBlurInheritsOnBlur", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("x")
		tt := fiMount(t, 300, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		sig.Set("")
		fiSettle(tt)
		if tt.HasText("字段必填") {
			t.Fatal("Form onBlur 时未传触发选项的 FormItem 应继承 onBlur（值变化不即时校验）")
		}
		fbtClickField(t, tt, "字段")
		fbtClickBlank(tt, 300)
		fiSettle(tt)
		if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
			t.Fatalf("继承 onBlur 的字段失焦应校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
		}
	})
}

// Form 默认 + 本项 FormItemValidateTriggerOnBlur：空值失焦报错、聚焦改值不即时增/清错、
// 再失焦重算、ResetFields 后回到未触碰/静音、下次失焦再显示。
func TestFormItemTriggerFormDefaultItemOnBlur(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 340, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("失焦前不应有错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	// 聚焦不校验。
	fbtClickField(t, tt, "字段")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("仅聚焦不应校验")
	}
	// 空值失焦：报错并写共享快照。
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("字段必填") || fxTextCount(tt, "字段必填") != 1 {
		t.Fatalf("空值失焦应显示一次必填错误: count=%d", fxTextCount(tt, "字段必填"))
	}
	if fa := fxField(t, tt, "字段"); !fa.Invalid {
		t.Fatal("失焦校验失败后字段应 Invalid")
	}
	if got := inst.GetFieldError("字段"); got != "字段必填" {
		t.Fatalf("失焦后 GetFieldError=%q", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": ""}) {
		t.Fatalf("GetFieldsValue()=%v", got)
	}

	// 再次聚焦：旧错保持；聚焦中输入合法值：不即时清错/改快照。
	fbtClickField(t, tt, "字段")
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("失焦错误在聚焦后不应立即清除")
	}
	tt.Type("x")
	fiSettle(tt)
	if sig.Peek() != "x" {
		t.Fatalf("输入后 sig=%q, want x", sig.Peek())
	}
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("聚焦中改合法值不应清错/快照: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	// 再失焦：按当前合法值重算清除。
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("合法值再失焦应清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 聚焦中清空成非法值：不即时显示；失焦才显示。
	fbtReplaceField(t, tt, "字段", "")
	fiSettle(tt)
	if sig.Peek() != "" {
		t.Fatalf("清空后 sig=%q", sig.Peek())
	}
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("聚焦中改非法值不应即时校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("改非法值后失焦应显示错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// ResetFields：清错/静音/显示回未触碰，不改应用值；之后聚焦改值/失焦合法不再报错。
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("ResetFields 后应清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	if sig.Peek() != "" {
		t.Fatalf("ResetFields 不应改应用值: sig=%q", sig.Peek())
	}
	fbtReplaceField(t, tt, "字段", "abc")
	fiSettle(tt)
	if tt.HasText("字段必填") {
		t.Fatal("Reset 后聚焦中改合法值不应立即报错")
	}
	fbtClickBlank(tt, 340)
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("Reset 后合法值失焦不应报错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
}

// Form onBlur + 本项 FormItemValidateTriggerOnChange：实时校验/清错，不挂 OnFocusLeave
// 写失焦快照；与继承 onBlur 的字段混合在同一 Form 时各走各的路径。
func TestFormItemTriggerFormOnBlurItemOnChange(t *testing.T) {
	inst := ant.NewFormInstance()
	liveSig := ui.NewSignal("x")
	blurSig := ui.NewSignal("y")
	tt := fiMount(t, 400, func() {
		ant.FormItem("实时", func() {
			ant.TextInput(liveSig, ant.Placeholder("实时输入"))
		}, ant.FormItemValueBinding(liveSig.Get, liveSig.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "bad" }, Message: "实时错误",
			}),
			ant.FormItemValidateTriggerOnChange())
		ant.FormItem("失焦", func() {
			ant.TextInput(blurSig, ant.Placeholder("失焦输入"))
		}, ant.FormItemValueBinding(blurSig.Get, blurSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("实时错误") || tt.HasText("失焦必填") {
		t.Fatal("初始不应有空字段错误")
	}

	// 实时项：值变化即时显示 onChange 错误（即使 Form 是 onBlur），不写快照。
	liveSig.Set("bad")
	fiSettle(tt)
	if !tt.HasText("实时错误") {
		t.Fatal("onBlur Form 里显式 onChange 项应即时显示错误")
	}
	if got := inst.GetFieldError("实时"); got != "" {
		t.Fatalf("纯 onChange 实时校验不应写快照: %q", got)
	}
	// 继承 onBlur 的字段：值变化不即时显示。
	blurSig.Set("")
	fiSettle(tt)
	if tt.HasText("失焦必填") {
		t.Fatal("继承 Form onBlur 的字段值变化不应即时显示错误")
	}

	// 实时项聚焦改合法值：即时清错。
	fbtReplaceField(t, tt, "实时", "x")
	fiSettle(tt)
	if tt.HasText("实时错误") {
		t.Fatal("onChange 项改为合法值应立即清错")
	}

	// 证明实时项没有挂 OnFocusLeave：先用显式校验写入快照（值 later 改合法），
	// 再失焦；若误挂失焦校验，失焦会重算并清掉旧快照；不应挂，所以旧快照保留。
	liveSig.Set("bad")
	fiSettle(tt)
	if got := inst.ValidateField("实时"); got != "实时错误" {
		t.Fatalf("ValidateField(实时)=%q, want 实时错误", got)
	}
	fbtReplaceField(t, tt, "实时", "x")
	fiSettle(tt)
	if tt.HasText("实时错误") {
		t.Fatal("onChange 项改为合法值后实时错误应消失")
	}
	if got := inst.GetFieldError("实时"); got != "实时错误" {
		t.Fatalf("显式快照在实时清错后应保留: %q", got)
	}
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if got := inst.GetFieldError("实时"); got != "实时错误" {
		t.Fatalf("onChange 项不应挂 OnFocusLeave 在失焦时写/刷新快照: GetFieldError=%q", got)
	}
	if tt.HasText("实时错误") {
		t.Fatal("onChange 项失焦不应重新显示旧快照错误")
	}
	if got := inst.ValidateField("实时"); got != "" || inst.GetFieldError("实时") != "" {
		t.Fatalf("再次显式校验通过应清快照: (%q,%q)", got, inst.GetFieldError("实时"))
	}

	// 继承 onBlur 的字段：失焦才校验并写快照；Reset 后可再失焦。
	fbtClickField(t, tt, "失焦")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("失焦必填") || inst.GetFieldError("失焦") != "失焦必填" {
		t.Fatalf("继承 onBlur 的字段失焦应校验: shown=%v err=%q", tt.HasText("失焦必填"), inst.GetFieldError("失焦"))
	}
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("失焦必填") || inst.GetFieldError("失焦") != "" {
		t.Fatalf("ResetFields 后应清错: shown=%v err=%q", tt.HasText("失焦必填"), inst.GetFieldError("失焦"))
	}
}

// 同一 FormItem 同时传 FormItemValidateTriggerOnBlur / OnChange：后调用者生效（两个
// 方向 × Form 默认/Form onBlur 共 4 组），省略时继承 Form 级。
func TestFormItemTriggerLastOptionWins(t *testing.T) {
	cases := []struct {
		name     string
		formBlur bool
		first    ant.FormItemOption
		second   ant.FormItemOption
		wantBlur bool
	}{
		{"FormDefault_BlurThenChange_WinsChange", false, ant.FormItemValidateTriggerOnBlur(), ant.FormItemValidateTriggerOnChange(), false},
		{"FormDefault_ChangeThenBlur_WinsBlur", false, ant.FormItemValidateTriggerOnChange(), ant.FormItemValidateTriggerOnBlur(), true},
		{"FormOnBlur_ChangeThenBlur_WinsBlur", true, ant.FormItemValidateTriggerOnChange(), ant.FormItemValidateTriggerOnBlur(), true},
		{"FormOnBlur_BlurThenChange_WinsChange", true, ant.FormItemValidateTriggerOnBlur(), ant.FormItemValidateTriggerOnChange(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			sig := ui.NewSignal("x")
			formOpts := []ant.FormOption{ant.FormController(inst)}
			if tc.formBlur {
				formOpts = append(formOpts, ant.FormValidateTriggerOnBlur())
			}
			tt := fiMount(t, 300, func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
					tc.first, tc.second)
			}, formOpts...)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			sig.Set("")
			fiSettle(tt)
			if tc.wantBlur {
				if tt.HasText("字段必填") {
					t.Fatal("后调用 OnChange 生效时值变化不应即时显示错误（应走 onBlur）")
				}
				if got := inst.GetFieldError("字段"); got != "" {
					t.Fatalf("失焦前不应有快照: %q", got)
				}
				fbtClickField(t, tt, "字段")
				fbtClickBlank(tt, 300)
				fiSettle(tt)
				if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
					t.Fatalf("后调用 OnBlur 生效时应失焦校验: shown=%v err=%q",
						tt.HasText("字段必填"), inst.GetFieldError("字段"))
				}
			} else {
				if !tt.HasText("字段必填") {
					t.Fatal("后调用 OnChange 生效时值变化应即时显示错误")
				}
				if got := inst.GetFieldError("字段"); got != "" {
					t.Fatalf("onChange 项值变化不应写快照: %q", got)
				}
				// 不应误挂 OnFocusLeave：聚焦再失焦不写失焦快照。
				fbtClickField(t, tt, "字段")
				fbtClickBlank(tt, 300)
				fiSettle(tt)
				if got := inst.GetFieldError("字段"); got != "" {
					t.Fatalf("onChange 项失焦不应写快照（误挂 OnFocusLeave）: %q", got)
				}
			}
		})
	}
}

// 本项 onBlur（Form 默认）：显式 ValidateField/ValidateFields/Submit 立即求值并写
// 快照/回调；显式失败不被聚焦中值变化清除；显式成功清旧失焦错误；SetFieldValue
// 不自动清快照；ResetFields 后仍按本项 onBlur 工作。
func TestFormItemTriggerExplicitValidateSubmitReset(t *testing.T) {
	inst := ant.NewFormInstance()
	aSig, bSig := ui.NewSignal(""), ui.NewSignal("")
	var finish, finishFailed, validateFailed int
	var failedArgs []string
	tt := fiMount(t, 420, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(aSig, ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(aSig.Get, aSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "甲必填"}),
			ant.FormItemValidateTriggerOnBlur())
		ant.FormItem("乙", func() {
			ant.TextInput(bSig, ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(bSig.Get, bSig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "乙必填"}),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func(errs []string) {
			validateFailed++
			failedArgs = append([]string(nil), errs...)
		}))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 聚焦甲后显式 ValidateField：立即显示（即便 Form 默认 onChange、本项 onBlur）。
	fbtClickField(t, tt, "甲")
	if got := inst.ValidateField("甲"); got != "甲必填" {
		t.Fatalf("ValidateField(甲)=%q", got)
	}
	fiSettle(tt)
	if !tt.HasText("甲必填") || tt.HasText("乙必填") {
		t.Fatalf("ValidateField 只应显示甲: 甲=%v 乙=%v", tt.HasText("甲必填"), tt.HasText("乙必填"))
	}
	if inst.GetFieldError("甲") != "甲必填" {
		t.Fatalf("GetFieldError(甲)=%q", inst.GetFieldError("甲"))
	}

	// 显式失败后聚焦改合法值：错误/快照保持，直到显式校验通过。
	fbtReplaceField(t, tt, "甲", "a")
	fiSettle(tt)
	if !tt.HasText("甲必填") || inst.GetFieldError("甲") != "甲必填" {
		t.Fatalf("显式失败不被聚焦值变化清除: shown=%v err=%q", tt.HasText("甲必填"), inst.GetFieldError("甲"))
	}
	if got := inst.ValidateField("甲"); got != "" {
		t.Fatalf("修正后 ValidateField(甲)=%q, want 空串", got)
	}
	fiSettle(tt)
	if tt.HasText("甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("显式通过应清错: shown=%v err=%q", tt.HasText("甲必填"), inst.GetFieldError("甲"))
	}

	// ValidateFields：立即显示乙错误；不触发提交回调。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("ValidateFields()=%v, want [乙必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") || inst.GetFieldError("乙") != "乙必填" {
		t.Fatalf("ValidateFields 后乙应显示: shown=%v err=%q", tt.HasText("乙必填"), inst.GetFieldError("乙"))
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("ValidateFields 不应触发回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// Submit 失败：回调/明细；SetFieldValue 不清快照；成功 Submit 才清。
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("失败 Submit 回调=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if !slices.Equal(failedArgs, []string{"乙必填"}) {
		t.Fatalf("OnValidateFailed 明细=%v", failedArgs)
	}
	inst.SetFieldValue("乙", "b")
	if inst.GetFieldError("乙") != "乙必填" {
		t.Fatalf("SetFieldValue 不应清显式快照: %q", inst.GetFieldError("乙"))
	}
	inst.Submit()
	if finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 回调=%d/%d/%d, want 1/1/1", finish, finishFailed, validateFailed)
	}
	if inst.GetFieldError("乙") != "" {
		t.Fatalf("成功 Submit 后 GetFieldError(乙)=%q", inst.GetFieldError("乙"))
	}

	// 失焦错误 → 显式成功覆盖：SetFieldValue 写非法值不自动显示；失焦显示；改合法值
	// 不自动清；显式 ValidateField 成功清掉旧失焦错误。
	inst.SetFieldValue("乙", "")
	fiSettle(tt)
	if tt.HasText("乙必填") {
		t.Fatal("SetFieldValue 后未失焦不应显示必填错误")
	}
	fbtClickField(t, tt, "乙")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("乙必填") || inst.GetFieldError("乙") != "乙必填" {
		t.Fatalf("失焦应报错: shown=%v err=%q", tt.HasText("乙必填"), inst.GetFieldError("乙"))
	}
	inst.SetFieldValue("乙", "b2")
	fiSettle(tt)
	if !tt.HasText("乙必填") {
		t.Fatal("旧失焦错误应保持到显式校验/再失焦")
	}
	if got := inst.ValidateField("乙"); got != "" {
		t.Fatalf("ValidateField(乙)=%q", got)
	}
	fiSettle(tt)
	if tt.HasText("乙必填") || inst.GetFieldError("乙") != "" {
		t.Fatalf("显式成功应清旧失焦错误: shown=%v err=%q", tt.HasText("乙必填"), inst.GetFieldError("乙"))
	}

	// ResetFields（本项 onBlur）后：值不改、错误清除；聚焦改合法值不显示、失焦通过。
	inst.SetFieldValue("甲", "")
	fbtClickField(t, tt, "甲")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("甲必填") {
		t.Fatal("Reset 前甲失焦应显示错误")
	}
	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("甲必填") || inst.GetFieldError("甲") != "" || aSig.Peek() != "" {
		t.Fatalf("ResetFields 后应清错且不改值: shown=%v err=%q sig=%q",
			tt.HasText("甲必填"), inst.GetFieldError("甲"), aSig.Peek())
	}
	fbtReplaceField(t, tt, "甲", "ok")
	fiSettle(tt)
	if tt.HasText("甲必填") {
		t.Fatal("Reset 后聚焦中改合法值不应立即报错")
	}
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if tt.HasText("甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("Reset 后合法值失焦不应报错: shown=%v err=%q", tt.HasText("甲必填"), inst.GetFieldError("甲"))
	}
}

// 本项 onBlur（Form 默认）下 SetFieldValue(s) 只写不触发/不清错；GetFieldValue(s)
// 只读；写响应式信号也不即时校验；显式校验才显示。
func TestFormItemTriggerSetFieldValueAndGetValue(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	tt := fiMount(t, 320, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// SetFieldsValue 写非法空值：不显示错误/不写快照；GetFieldValue(s) 读到。
	if got := inst.SetFieldsValue(map[string]string{"字段": ""}); !slices.Equal(got, []string{"字段"}) {
		t.Fatalf("SetFieldsValue()=%v", got)
	}
	fiSettle(tt)
	if sig.Peek() != "" || inst.GetFieldValue("字段") != "" {
		t.Fatalf("写入后 sig=%q GetFieldValue=%q", sig.Peek(), inst.GetFieldValue("字段"))
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": ""}) {
		t.Fatalf("GetFieldsValue()=%v", got)
	}
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("SetFieldsValue 不应触发校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 失焦才报错。
	fbtClickField(t, tt, "字段")
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("失焦应报错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// SetFieldValue 写合法值：不自动清错/快照；GetFieldValue(s) 读到新值。
	if !inst.SetFieldValue("字段", "ok") {
		t.Fatal("SetFieldValue(字段, ok) 应返回 true")
	}
	fiSettle(tt)
	if inst.GetFieldValue("字段") != "ok" || !maps.Equal(inst.GetFieldsValue(), map[string]string{"字段": "ok"}) {
		t.Fatalf("GetFieldValue(s)=%q/%v, want ok", inst.GetFieldValue("字段"), inst.GetFieldsValue())
	}
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("SetFieldValue 不应清旧错误: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 聚焦状态下 SetFieldValue 改非法/合法：都不即时校验/清错；失焦才重算清除。
	fbtClickField(t, tt, "字段")
	inst.SetFieldValue("字段", "")
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("聚焦中 SetFieldValue 不应改状态: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	inst.SetFieldValue("字段", "ok")
	fiSettle(tt)
	if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("聚焦中写合法值不应立即清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	fbtClickBlank(tt, 320)
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("失焦重算后应清错: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}

	// 再写非法值：不自动显示；显式 ValidateField 才显示。
	inst.SetFieldValue("字段", "")
	fiSettle(tt)
	if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("SetFieldValue 单独立即校验: shown=%v err=%q", tt.HasText("字段必填"), inst.GetFieldError("字段"))
	}
	if got := inst.ValidateField("字段"); got != "字段必填" {
		t.Fatalf("ValidateField=%q", got)
	}
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("显式 ValidateField 后应显示错误")
	}
}

// 本项 onBlur（Form 默认）+ 静态 FormItemErrorText 最高、Reset 不清静态错误、
// 静态不拦截规则已通过的 Submit。
func TestFormItemTriggerStaticErrorText(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	var finish, finishFailed int
	tt := fiMount(t, 420, func() {
		ant.FormItem("静态", func() {
			ant.TextInput(sig, ant.Placeholder("静态输入"))
		}, ant.FormItemErrorText("静态错误"), ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}),
			ant.FormItemValidateTriggerOnBlur())
		ant.FormItem("纯静态", func() {}, ant.FormItemErrorText("纯静态错误"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !tt.HasText("静态错误") || !tt.HasText("纯静态错误") {
		t.Fatal("初始应显示静态错误")
	}
	if inst.GetFieldError("静态") != "" || inst.GetFieldError("纯静态") != "" {
		t.Fatalf("静态错误不应计入规则快照: %q / %q", inst.GetFieldError("静态"), inst.GetFieldError("纯静态"))
	}

	// 失焦：规则写快照，但界面只显示静态错误一次。
	fbtClickField(t, tt, "静态")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if !tt.HasText("静态错误") || fxTextCount(tt, "静态错误") != 1 || tt.HasText("规则必填") {
		t.Fatalf("静态错误应最高: staticCount=%d ruleShown=%v", fxTextCount(tt, "静态错误"), tt.HasText("规则必填"))
	}
	if inst.GetFieldError("静态") != "规则必填" {
		t.Fatalf("失焦后规则快照=%q", inst.GetFieldError("静态"))
	}

	// ResetFields：清快照，静态错误与 Invalid 保留。
	inst.ResetFields()
	fiSettle(tt)
	if !tt.HasText("静态错误") || inst.GetFieldError("静态") != "" || !fxField(t, tt, "静态").Invalid {
		t.Fatalf("Reset 后静态错误应保留、快照清空: shown=%v err=%q invalid=%v",
			tt.HasText("静态错误"), inst.GetFieldError("静态"), fxField(t, tt, "静态").Invalid)
	}

	// 再失焦：规则快照重新写入，静态仍最高。
	fbtClickField(t, tt, "静态")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if inst.GetFieldError("静态") != "规则必填" || tt.HasText("规则必填") {
		t.Fatalf("再次失焦: err=%q ruleShown=%v", inst.GetFieldError("静态"), tt.HasText("规则必填"))
	}
	// 改合法值 + 失焦：规则快照清空，静态错误仍在；Submit 成功（静态不拦截）。
	fbtReplaceField(t, tt, "静态", "ok")
	fbtClickBlank(tt, 420)
	fiSettle(tt)
	if inst.GetFieldError("静态") != "" || !tt.HasText("静态错误") {
		t.Fatalf("合法值失焦后: err=%q shown=%v", inst.GetFieldError("静态"), tt.HasText("静态错误"))
	}
	inst.Submit()
	if finish != 1 || finishFailed != 0 {
		t.Fatalf("静态错误不应拦截 Submit: finish=%d failed=%d", finish, finishFailed)
	}
}

// 本项 onBlur + Depends：只在失焦/显式校验时读取依赖当前值；依赖字段变化不自动
// 重算本字段；失焦读最新依赖；显式校验可清旧错。
func TestFormItemTriggerDepends(t *testing.T) {
	inst := ant.NewFormInstance()
	pass := ui.NewSignal("secret")
	confirm := ui.NewSignal("secret")
	tt := fiMount(t, 400, func() {
		ant.FormItem("密码", func() {
			ant.TextInput(pass, ant.Placeholder("密码输入"))
		}, ant.FormItemValueBinding(pass.Get, pass.Set))
		ant.FormItem("确认密码", func() {
			ant.TextInput(confirm, ant.Placeholder("确认密码输入"))
		}, ant.FormItemValueBinding(confirm.Get, confirm.Set),
			ant.FormItemDepends(map[string]func() string{"密码": pass.Get},
				func(cur string, deps map[string]string) string {
					if cur != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				}),
			ant.FormItemValidateTriggerOnBlur())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 初始一致：失焦无错。
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("一致时失焦不应报错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}

	// 依赖变化不自动重算本字段。
	inst.SetFieldValue("密码", "changed")
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("依赖变化不应自动重算 onBlur 项: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}
	// 失焦读最新依赖 → 报错。
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "两次密码不一致" {
		t.Fatalf("失焦应读依赖当前值: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}
	// 依赖改回一致：旧错保留；显式校验才清。
	inst.SetFieldValue("密码", "secret")
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "两次密码不一致" {
		t.Fatalf("依赖改回一致不应自动清错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}
	if got := inst.ValidateField("确认密码"); got != "" {
		t.Fatalf("依赖一致时 ValidateField=%q", got)
	}
	fiSettle(tt)
	if tt.HasText("两次密码不一致") || inst.GetFieldError("确认密码") != "" {
		t.Fatalf("显式校验通过应清错: shown=%v err=%q", tt.HasText("两次密码不一致"), inst.GetFieldError("确认密码"))
	}
	// 再变依赖：不自动出错；失焦出错；ValidateFields 清。
	inst.SetFieldValue("密码", "changed")
	fiSettle(tt)
	if tt.HasText("两次密码不一致") {
		t.Fatal("依赖变化不应自动显示错误")
	}
	fbtClickField(t, tt, "确认密码")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") {
		t.Fatal("依赖不一致时失焦应显示错误")
	}
	inst.SetFieldValue("密码", "secret")
	fiSettle(tt)
	if !tt.HasText("两次密码不一致") {
		t.Fatal("旧失焦依赖错误应保持到显式校验")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("依赖恢复后 ValidateFields()=%v", got)
	}
	fiSettle(tt)
	if tt.HasText("两次密码不一致") {
		t.Fatal("ValidateFields 成功后应清除旧依赖错误")
	}
}

// 重复 label 混合 trigger：失焦/显式校验按 label 当前活动（最后注册）的规则/
// 求值器；较早被遮蔽的 onBlur 失焦不用自己的规则覆盖共享快照；共享快照只由
// 最后活动注册显示；被遮蔽的 onChange 项保留自己的实时校验显示。
func TestFormItemTriggerDuplicateLabelMixed(t *testing.T) {
	t.Run("EarlierOnBlurShadowedByActiveOnBlur", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 440, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ant.FormItem("其它", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("其它输入"))
			}, ant.FormItemValidateTriggerOnChange())
		}, ant.FormController(inst)) // Form 默认
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		// 失焦较早被遮蔽的 onBlur 注册：按 label 校验活动（最后注册）规则 → 第二条规则。
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
			t.Fatalf("失焦较早注册应按活动规则显示一次第二条规则: count=%d", fxTextCount(tt, "第二条规则"))
		}
		if tt.HasText("第一条规则") {
			t.Fatal("较早被遮蔽注册的失焦不应用自己的规则覆盖共享快照")
		}
		if inst.GetFieldError("重名") != "第二条规则" {
			t.Fatalf("GetFieldError(重名)=%q, want 第二条规则", inst.GetFieldError("重名"))
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("共享错误只应显示在最后活动注册: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}

		// Reset 共享清除。
		inst.ResetFields()
		fiSettle(tt)
		if tt.HasText("第二条规则") || inst.GetFieldError("重名") != "" {
			t.Fatalf("ResetFields 后共享错误应清除: shown=%v err=%q", tt.HasText("第二条规则"), inst.GetFieldError("重名"))
		}

		// 失焦最后注册的字段：同样按活动规则显示。
		fields = fbtFields(t, tt, "重名")
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 || tt.HasText("第一条规则") {
			t.Fatalf("最后注册字段失焦结果不对: count2=%d has1=%v", fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
		// 显式 ValidateField/ValidateFields 仍按活动注册规则；第一条规则从不出现。
		inst.ResetFields()
		fiSettle(tt)
		if got := inst.ValidateField("重名"); got != "第二条规则" {
			t.Fatalf("ValidateField(重名)=%q, want 第二条规则", got)
		}
		fiSettle(tt)
		if !tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("显式校验后应显示第二条规则且无第一条: count2=%d has1=%v", fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"第二条规则"}) {
			t.Fatalf("ValidateFields()=%v, want [第二条规则]", got)
		}
	})

	t.Run("EarlierOnBlurShadowedByActiveOnChange", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 400, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}))
		}, ant.FormController(inst)) // Form 默认：后注册项继承 onChange
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		// 失焦较早的 onBlur 注册 → 仍校验 label 当前活动（最后注册的 onChange 项）
		// 规则；错误显示在最后活动 FormItem 上，第一条规则从不出现。
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 400)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
			t.Fatalf("较早 onBlur 注册失焦应按活动注册规则校验: count2=%d", fxTextCount(tt, "第二条规则"))
		}
		if tt.HasText("第一条规则") {
			t.Fatal("较早被遮蔽 onBlur 注册不应使用自己的规则")
		}
		if inst.GetFieldError("重名") != "第二条规则" {
			t.Fatalf("GetFieldError(重名)=%q, want 第二条规则", inst.GetFieldError("重名"))
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("共享错误只应显示在最后活动注册: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}
	})

	t.Run("ActiveOnBlurWithShadowedOnChangeLive", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 420, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{
					Check: func(s string) bool { return s != "x" }, Message: "第一条规则",
				}),
				ant.FormItemValidateTriggerOnChange())
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		// 失焦最后活动（继承 onBlur）→ 第二条规则显示在最后活动上。
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 420)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("活动 onBlur 项失焦结果不对: has2=%v has1=%v", tt.HasText("第二条规则"), tt.HasText("第一条规则"))
		}
		if inst.GetFieldError("重名") != "第二条规则" {
			t.Fatalf("GetFieldError(重名)=%q", inst.GetFieldError("重名"))
		}

		// 被遮蔽的 onChange 项输入 "x"：它自己的实时校验显示第一条规则（旧默认
		// 契约），但共享快照仍是活动 onBlur 的第二条规则；最后活动项仍显示第二条。
		fbtReplaceField(t, tt, "重名", "x")
		fiSettle(tt)
		if !tt.HasText("第一条规则") || fxTextCount(tt, "第一条规则") != 1 {
			t.Fatalf("被遮蔽 onChange 项应保留自己的实时显示: count1=%d", fxTextCount(tt, "第一条规则"))
		}
		if !tt.HasText("第二条规则") || inst.GetFieldError("重名") != "第二条规则" {
			t.Fatalf("共享快照仍应为活动 onBlur 项的第二条规则: shown=%v err=%q",
				tt.HasText("第二条规则"), inst.GetFieldError("重名"))
		}
	})
}

// R15-03：无 FormController + onBlur + 重复 label。无控制器也维护按构建顺序
// 的 label 活动注册栈：失焦只由活动注册求值/写共享 blurErr，只有活动注册显示
// 共享错误；隐藏/清理活动注册回退并清陈旧错误；Dynamic 重建保留最近验证结果；
// 混合 trigger 下后注册的 onChange 项成为活动注册时，失焦经共享 touched 让
// 它自己的实时校验显示同一结果，较早 onBlur 注册不显示。
func TestFormItemTriggerDuplicateLabelNoController(t *testing.T) {
	t.Run("FormOnBlurEarlierBlurUsesActiveRule", func(t *testing.T) {
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 440, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}))
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}))
		}, ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		// 失焦较早注册：只由最后活动的第二项规则求值/显示。
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
			t.Fatalf("无控制器失焦较早注册应按活动规则显示一次第二条规则: count=%d", fxTextCount(tt, "第二条规则"))
		}
		if tt.HasText("第一条规则") {
			t.Fatal("无控制器：较早被遮蔽注册不得显示/写入自己的规则错误")
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("共享错误只应显示在最后活动项: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}
		// 失焦最后活动项：仍只显示第二条规则。
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 || tt.HasText("第一条规则") {
			t.Fatalf("最后活动项失焦结果不对: count2=%d has1=%v", fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
	})

	t.Run("FormDefaultItemOnBlurEarlierBlurUsesActiveRule", func(t *testing.T) {
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 440, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}),
				ant.FormItemValidateTriggerOnBlur())
		}) // Form 默认 onChange，本项 onBlur；无控制器
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 || tt.HasText("第一条规则") {
			t.Fatalf("Form 默认 + 本项 onBlur 无控制器失焦较早注册结果不对: count2=%d has1=%v",
				fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("共享错误只应显示在最后活动项: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}
	})

	t.Run("HideActiveFallsBackAndClearsStale", func(t *testing.T) {
		show := ui.NewSignal(true)
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 480, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ui.Show(show.Get, func() {
				ant.FormItem("重名", func() {
					ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
				}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}),
					ant.FormItemValidateTriggerOnBlur())
			})
		}) // 无控制器
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("初始重复 label 字段数=%d", len(fields))
		}
		// 第二项（活动）可见时：失焦第一项 → 只显示第二条规则。
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 480)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("隐藏前活动项应为第二项: has2=%v has1=%v", tt.HasText("第二条规则"), tt.HasText("第一条规则"))
		}

		// 隐藏最后活动项：回退到第一项为活动，旧共享错误（第二条规则）被清掉，
		// 不应显示到回退项上；回退项下一次失焦才用自己的第一条规则求值。
		show.Set(false)
		tt.Frame()
		fiSettle(tt)
		if tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("隐藏活动项后应回退并清掉旧共享错误: has2=%v has1=%v", tt.HasText("第二条规则"), tt.HasText("第一条规则"))
		}
		only := fbtFields(t, tt, "重名")
		if len(only) != 1 {
			t.Fatalf("隐藏后字段数=%d, want 1", len(only))
		}
		tt.ClickAt(ui.Point{X: only[0].Bounds.X + only[0].Bounds.W/2, Y: only[0].Bounds.Y + only[0].Bounds.H/2})
		fbtClickBlank(tt, 480)
		fiSettle(tt)
		if !tt.HasText("第一条规则") || fxTextCount(tt, "第一条规则") != 1 || tt.HasText("第二条规则") {
			t.Fatalf("回退后的第一项失焦应使用自己的第一条规则: count1=%d has2=%v",
				fxTextCount(tt, "第一条规则"), tt.HasText("第二条规则"))
		}

		// 重新显示第二项：新注册成为活动项，回退项写入的第一条规则被清掉，不应
		// 串台到新活动项；它失焦后才显示第二条规则。
		show.Set(true)
		tt.Frame()
		fiSettle(tt)
		if tt.HasText("第一条规则") || tt.HasText("第二条规则") {
			t.Fatalf("重新显示新活动项不应显示回退项的旧规则错误: has1=%v has2=%v", tt.HasText("第一条规则"), tt.HasText("第二条规则"))
		}
		fields = fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重新显示后字段数=%d, want 2", len(fields))
		}
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 480)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 || tt.HasText("第一条规则") {
			t.Fatalf("重新显示的第二项失焦应显示第二条规则: count2=%d has1=%v",
				fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
	})

	t.Run("MixedActiveOnChangeUsesSharedTouched", func(t *testing.T) {
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("bad")
		tt := fiMount(t, 440, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
				ant.FormItemValidateTriggerOnBlur())
			ant.FormItem("重名", func() {
				ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
				ant.FormItemRules(ant.FormRule{
					Check: func(s string) bool { return s != "bad" }, Message: "第二条规则",
				})) // 后注册项继承 Form 默认 onChange
		}) // 无控制器
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("重复 label 字段数=%d", len(fields))
		}
		// 失焦较早的 onBlur 项：活动注册是后注册的 onChange 项 → 用其规则求值；
		// 共享 touched 置真让 onChange 项按实时路径显示同一结果，活动项才显示。
		tt.ClickAt(ui.Point{X: fields[0].Bounds.X + fields[0].Bounds.W/2, Y: fields[0].Bounds.Y + fields[0].Bounds.H/2})
		fbtClickBlank(tt, 440)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
			t.Fatalf("无控制器混合重复项失焦活动 onChange 项应显示其规则结果: count2=%d", fxTextCount(tt, "第二条规则"))
		}
		if tt.HasText("第一条规则") {
			t.Fatal("较早被遮蔽 onBlur 项不应显示自己的规则")
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("错误只应显示在最后活动 onChange 项: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}
		// onChange 活动项值变合法 → 自己的实时校验立即清错；较早项仍无显示。
		sigB.Set("ok")
		fiSettle(tt)
		if tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("活动 onChange 项改合法值应立即清错: has2=%v has1=%v", tt.HasText("第二条规则"), tt.HasText("第一条规则"))
		}
	})

	t.Run("DynamicRebuildActiveKeepsSnapshot", func(t *testing.T) {
		stage := ui.NewSignal(0)
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 460, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(sigA, ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}))
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					ant.FormItem("重名", func() {
						ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
					}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}))
					return
				}
				ant.FormItem("重名", func() {
					ant.TextInput(sigB, ant.Placeholder("第二个重名输入"))
				}, ant.FormItemValueBinding(sigB.Get, sigB.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "第二条规则"}))
			})
		}, ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fields := fbtFields(t, tt, "重名")
		if len(fields) != 2 {
			t.Fatalf("初始字段数=%d", len(fields))
		}
		// 失焦活动第二项 → 第二条规则。
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 460)
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 {
			t.Fatalf("动态重建前第二项失焦结果不对: count2=%d", fxTextCount(tt, "第二条规则"))
		}
		// 动态重建第二项：新注册先成为活动项，旧清理不移除新注册，共享快照保留且
		// 只显示在新活动项上，第一条规则仍不出现。
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		if !tt.HasText("第二条规则") || fxTextCount(tt, "第二条规则") != 1 || tt.HasText("第一条规则") {
			t.Fatalf("动态重建活动项应保留共享快照: count2=%d has1=%v",
				fxTextCount(tt, "第二条规则"), tt.HasText("第一条规则"))
		}
		fields = fbtFields(t, tt, "重名")
		if fields[0].Invalid || !fields[1].Invalid {
			t.Fatalf("重建后错误只应显示在活动项: first.Invalid=%v second.Invalid=%v",
				fields[0].Invalid, fields[1].Invalid)
		}
		// 活动新项改合法值（onBlur 不即时清）→ 失焦重算清掉；较早项仍无显示。
		sigB.Set("ok")
		fiSettle(tt)
		if !tt.HasText("第二条规则") {
			t.Fatal("动态重建后聚焦/值变化不应立即清掉旧失焦错误")
		}
		tt.ClickAt(ui.Point{X: fields[1].Bounds.X + fields[1].Bounds.W/2, Y: fields[1].Bounds.Y + fields[1].Bounds.H/2})
		fbtClickBlank(tt, 460)
		fiSettle(tt)
		if tt.HasText("第二条规则") || tt.HasText("第一条规则") {
			t.Fatalf("重建后的活动项合法值失焦应清错: has2=%v has1=%v", tt.HasText("第二条规则"), tt.HasText("第一条规则"))
		}
	})
}

// 无 FormController 两路：Form 默认 + 本项 onBlur 走 Form 级 blurErr 信号；
// Form onBlur + 本项 onChange 反向覆盖回实时路径、不分配/使用 blurErr。
func TestFormItemTriggerWithoutController(t *testing.T) {
	t.Run("FormDefaultItemOnBlurUsesBlurErr", func(t *testing.T) {
		sig := ui.NewSignal("")
		tt := fiMount(t, 320, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}),
				ant.FormItemValidateTriggerOnBlur())
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if tt.HasText("失焦必填") {
			t.Fatal("未触碰不应显示错误")
		}
		// 聚焦中输入合法值：不即时校验。
		fbtClickField(t, tt, "字段")
		tt.Type("x")
		fiSettle(tt)
		if sig.Peek() != "x" || tt.HasText("失焦必填") {
			t.Fatalf("聚焦输入不应校验: sig=%q shown=%v", sig.Peek(), tt.HasText("失焦必填"))
		}
		// 清空后失焦：无控制器走 Form 级失焦错误信号显示。
		fbtReplaceField(t, tt, "字段", "")
		fiSettle(tt)
		if tt.HasText("失焦必填") {
			t.Fatal("聚焦中改非法值不应即时显示")
		}
		fbtClickBlank(tt, 320)
		fiSettle(tt)
		if !tt.HasText("失焦必填") || fxTextCount(tt, "失焦必填") != 1 {
			t.Fatalf("无控制器本项 onBlur 失焦应显示错误: count=%d", fxTextCount(tt, "失焦必填"))
		}
		if fa := fxField(t, tt, "字段"); !fa.Invalid {
			t.Fatal("失焦失败后字段应 Invalid")
		}
		// 聚焦改合法值：旧错保留；再失焦清除。
		fbtReplaceField(t, tt, "字段", "ok")
		fiSettle(tt)
		if !tt.HasText("失焦必填") {
			t.Fatal("聚焦改合法值不应立即清错")
		}
		fbtClickBlank(tt, 320)
		fiSettle(tt)
		if tt.HasText("失焦必填") || fxField(t, tt, "字段").Invalid {
			t.Fatalf("再失焦合法值应清错: shown=%v invalid=%v", tt.HasText("失焦必填"), fxField(t, tt, "字段").Invalid)
		}
	})

	t.Run("FormOnBlurItemOnChangeUsesRealtime", func(t *testing.T) {
		sig := ui.NewSignal("x")
		tt := fiMount(t, 320, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}),
				ant.FormItemValidateTriggerOnChange())
		}, ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if tt.HasText("实时必填") {
			t.Fatal("初始不应显示错误")
		}
		// 反向覆盖回 onChange：无控制器也即时显示/清错。
		sig.Set("")
		fiSettle(tt)
		if !tt.HasText("实时必填") {
			t.Fatal("onBlur Form 里无控制器的显式 onChange 项应即时显示错误")
		}
		fbtReplaceField(t, tt, "字段", "x")
		fiSettle(tt)
		if tt.HasText("实时必填") {
			t.Fatal("onChange 项改合法值应即时清错")
		}
	})
}

// 本项 onBlur + Dynamic/整 Form 重建：重建 FormItem 保留共享失焦快照；重建选项
// 改变 trigger 时按新局部模式运行；整个 Form 重建状态归零。
func TestFormItemTriggerDynamicRebuild(t *testing.T) {
	t.Run("DynamicFormItemKeepsResult", func(t *testing.T) {
		inst := ant.NewFormInstance()
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("")
		tt := fiMount(t, 380, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					ant.FormItem("动态", func() {
						ant.TextInput(sig, ant.Placeholder("动态输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
						ant.FormItemValidateTriggerOnBlur())
					return
				}
				ant.FormItem("动态", func() {
					ant.TextInput(sig, ant.Placeholder("动态输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
					ant.FormItemValidateTriggerOnBlur())
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fbtClickField(t, tt, "动态")
		fbtClickBlank(tt, 380)
		fiSettle(tt)
		if !tt.HasText("动态必填") || inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("失焦错误未建立: shown=%v err=%q", tt.HasText("动态必填"), inst.GetFieldError("动态"))
		}
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		if !tt.HasText("动态必填") || fxTextCount(tt, "动态必填") != 1 {
			t.Fatalf("Dynamic 重建后应保留一次失焦错误: count=%d", fxTextCount(tt, "动态必填"))
		}
		if inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("Dynamic 重建后 GetFieldError=%q", inst.GetFieldError("动态"))
		}
		fbtReplaceField(t, tt, "动态", "ok")
		fiSettle(tt)
		if !tt.HasText("动态必填") {
			t.Fatal("重建后聚焦改合法值不应立即清错")
		}
		fbtClickBlank(tt, 380)
		fiSettle(tt)
		if tt.HasText("动态必填") || inst.GetFieldError("动态") != "" {
			t.Fatalf("重建后失焦应清除: shown=%v err=%q", tt.HasText("动态必填"), inst.GetFieldError("动态"))
		}
	})

	t.Run("DynamicTriggerOptionChangeRecomputes", func(t *testing.T) {
		inst := ant.NewFormInstance()
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("")
		tt := fiMount(t, 380, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					ant.FormItem("动态", func() {
						ant.TextInput(sig, ant.Placeholder("动态输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
						ant.FormItemValidateTriggerOnBlur())
					return
				}
				ant.FormItem("动态", func() {
					ant.TextInput(sig, ant.Placeholder("动态输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
					ant.FormItemValidateTriggerOnChange())
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		// stage0：本项 onBlur → 失焦产生错误快照。
		fbtClickField(t, tt, "动态")
		fbtClickBlank(tt, 380)
		fiSettle(tt)
		if !tt.HasText("动态必填") || inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("stage0 失焦错误未建立: shown=%v err=%q", tt.HasText("动态必填"), inst.GetFieldError("动态"))
		}

		// stage1：重建为 onChange 项 → 聚焦改合法值立即清错（无需失焦），旧快照保留
		// 到显式校验（证明重建按新 Options 重新计算局部 trigger）。
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		if !tt.HasText("动态必填") {
			t.Fatal("重建为 onChange 后（未触碰改值前）已触碰的共享状态应仍显示错误")
		}
		fbtReplaceField(t, tt, "动态", "ok")
		fiSettle(tt)
		if tt.HasText("动态必填") {
			t.Fatal("重建为 onChange 项后改合法值应立即清错（不再等失焦）")
		}
		if inst.GetFieldError("动态") != "动态必填" {
			t.Fatalf("实时清错后显式快照应保留到校验: %q", inst.GetFieldError("动态"))
		}
		if got := inst.ValidateField("动态"); got != "" || inst.GetFieldError("动态") != "" {
			t.Fatalf("重建后显式校验应清快照: (%q,%q)", got, inst.GetFieldError("动态"))
		}
	})

	t.Run("WholeFormRebuildResetsState", func(t *testing.T) {
		inst := ant.NewFormInstance()
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ui.Dynamic(func() {
					if stage.Get() == 0 {
						ant.Form(func() {
							ant.FormItem("重建", func() {
								ant.TextInput(sig, ant.Placeholder("重建输入"))
							}, ant.FormItemValueBinding(sig.Get, sig.Set),
								ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}),
								ant.FormItemValidateTriggerOnBlur())
						}, ant.FormController(inst))
						return
					}
					ant.Form(func() {
						ant.FormItem("重建", func() {
							ant.TextInput(sig, ant.Placeholder("重建输入"))
						}, ant.FormItemValueBinding(sig.Get, sig.Set),
							ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}),
							ant.FormItemValidateTriggerOnBlur())
					}, ant.FormController(inst))
				})
			})
		}, 660, 340)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		fbtClickField(t, tt, "重建")
		fbtClickBlank(tt, 340)
		fiSettle(tt)
		if !tt.HasText("重建必填") || inst.GetFieldError("重建") != "重建必填" {
			t.Fatalf("Form 重建前失焦错误未建立: shown=%v err=%q", tt.HasText("重建必填"), inst.GetFieldError("重建"))
		}
		stage.Set(1)
		tt.Frame()
		fiSettle(tt)
		if tt.HasText("重建必填") {
			t.Fatal("整个 Form 重建后不应残留旧失焦错误")
		}
		if got := inst.GetFieldsError(); !maps.Equal(got, map[string]string{"重建": ""}) {
			t.Fatalf("Form 重建后 GetFieldsError()=%v", got)
		}
		fbtClickField(t, tt, "重建")
		fbtClickBlank(tt, 340)
		fiSettle(tt)
		if !tt.HasText("重建必填") || inst.GetFieldError("重建") != "重建必填" {
			t.Fatalf("重建后的 Form 失焦应工作: shown=%v err=%q", tt.HasText("重建必填"), inst.GetFieldError("重建"))
		}
	})
}

// Form 默认 + 本项 onBlur 的 Select 浮层：打开/选选项期间不触发；关闭回到字段
// 后再移走才校验；重新打开/选择合法值时旧错保持，移走后清除。
func TestFormItemTriggerSelectOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("城市", func() {
			ant.Select(sel, []string{"北京", "上海"}, ant.Placeholder("请选择城市"), ant.AriaLabel("城市下拉"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "上海" }, Message: "不能选择上海",
			}),
			ant.FormItemValidateTriggerOnBlur())
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if tt.HasText("不能选择上海") {
		t.Fatal("打开 Select 浮层不应触发本项失焦校验")
	}
	fbtClickAccess(t, tt, ui.RoleListItem, "上海")
	if tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "" {
		t.Fatalf("在浮层内选择期间不应触发失焦校验: shown=%v err=%q",
			tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}
	if sel.Peek() != "上海" {
		t.Fatalf("选择后 sel=%q", sel.Peek())
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "不能选择上海" {
		t.Fatalf("移走焦点后应校验: shown=%v err=%q", tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}

	// 重新打开/改选合法值：旧错保持；移走才清除。
	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if !tt.HasText("不能选择上海") {
		t.Fatal("重新打开浮层不应清除旧错")
	}
	fbtClickAccess(t, tt, ui.RoleListItem, "北京")
	if !tt.HasText("不能选择上海") {
		t.Fatal("选择合法值但未移走时旧错应保留")
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if tt.HasText("不能选择上海") || inst.GetFieldError("城市") != "" {
		t.Fatalf("合法值移走后应清除错误: shown=%v err=%q",
			tt.HasText("不能选择上海"), inst.GetFieldError("城市"))
	}
}

// Form 默认 + 本项 onBlur 的 TreeSelect 浮层：同 Select，树内操作不误触发。
func TestFormItemTriggerTreeSelectOverlay(t *testing.T) {
	inst := ant.NewFormInstance()
	sel := ui.NewSignal("")
	note := ui.NewSignal("")
	tt := fiMount(t, 420, func() {
		ant.FormItem("部门", func() {
			ant.TreeSelect(sel, []ant.TreeNode{{Key: "a", Label: "甲"}, {Key: "b", Label: "乙"}},
				ant.Placeholder("请选择部门"), ant.AriaLabel("部门下拉"))
		}, ant.FormItemValueBinding(sel.Get, sel.Set),
			ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s != "b" }, Message: "不能选择乙",
			}),
			ant.FormItemValidateTriggerOnBlur())
		ant.FormItem("备注", func() {
			ant.TextInput(note, ant.Placeholder("备注输入"))
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	if tt.HasText("不能选择乙") {
		t.Fatal("打开 TreeSelect 浮层不应触发失焦校验")
	}
	fbtClickAccess(t, tt, ui.RoleTreeItem, "乙")
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatalf("树内选择期间不应触发失焦校验: shown=%v err=%q", tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if !tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "不能选择乙" {
		t.Fatalf("移走焦点后应校验: shown=%v err=%q", tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
	fbtClickFirstRole(t, tt, ui.RolePopUpButton)
	fbtClickAccess(t, tt, ui.RoleTreeItem, "甲")
	if !tt.HasText("不能选择乙") {
		t.Fatal("选择合法树节点但未移走时旧错应保留")
	}
	fbtClickField(t, tt, "备注")
	fiSettle(tt)
	if tt.HasText("不能选择乙") || inst.GetFieldError("部门") != "" {
		t.Fatalf("合法树节点移走后应清除错误: shown=%v err=%q",
			tt.HasText("不能选择乙"), inst.GetFieldError("部门"))
	}
}

// 本项 onBlur 在各布局与自定义内容下的触发点都挂在控件根 runEl：纵向/水平/行内
// 均正常；自定义内容内部焦点移动不触发，离开 runEl 才触发。
func TestFormItemTriggerLayoutsAndCustomContent(t *testing.T) {
	layout := func(t *testing.T, l ant.FormLayoutKind, height float32) {
		t.Helper()
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := fiMount(t, height, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
				ant.FormItemValidateTriggerOnBlur())
		}, ant.FormController(inst), ant.FormLayout(l))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if tt.HasText("字段必填") {
			t.Fatal("初始不应显示错误")
		}
		fbtClickField(t, tt, "字段")
		fiSettle(tt)
		if tt.HasText("字段必填") {
			t.Fatal("仅聚焦不应校验")
		}
		fbtClickBlank(tt, height)
		fiSettle(tt)
		if !tt.HasText("字段必填") || inst.GetFieldError("字段") != "字段必填" {
			t.Fatalf("布局 %q 空值失焦应报错: shown=%v err=%q", l, tt.HasText("字段必填"), inst.GetFieldError("字段"))
		}
		fbtReplaceField(t, tt, "字段", "ok")
		fiSettle(tt)
		if !tt.HasText("字段必填") {
			t.Fatalf("布局 %q 聚焦改合法值不应立即清错", l)
		}
		fbtClickBlank(tt, height)
		fiSettle(tt)
		if tt.HasText("字段必填") || inst.GetFieldError("字段") != "" {
			t.Fatalf("布局 %q 再次失焦应清除: shown=%v err=%q", l, tt.HasText("字段必填"), inst.GetFieldError("字段"))
		}
	}

	t.Run("Vertical", func(t *testing.T) { layout(t, ant.FormLayoutVertical, 360) })
	t.Run("Horizontal", func(t *testing.T) { layout(t, ant.FormLayoutHorizontal, 360) })
	t.Run("Inline", func(t *testing.T) { layout(t, ant.FormLayoutInline, 360) })

	t.Run("CustomContentRunElBoundary", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := fiMount(t, 400, func() {
			ant.FormItem("自定义", func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ant.TextInput(sigA, ant.Placeholder("内部一"))
					ant.TextInput(sigB, ant.Placeholder("内部二"))
				})
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "自定义必填"}),
				ant.FormItemValidateTriggerOnBlur())
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		findPh := func(ph string) ui.AccessInfo {
			t.Helper()
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTextField && a.Placeholder == ph && a.Bounds.W > 0 && a.Bounds.H > 0 {
					return a
				}
			}
			t.Fatalf("未找到占位符 %q 的文本框", ph)
			return ui.AccessInfo{}
		}
		first, second := findPh("内部一"), findPh("内部二")
		// 先聚焦内部一，再把焦点移到同一 runEl 内的内部二：不算离开字段，不校验。
		tt.ClickAt(ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2})
		tt.Frame()
		tt.ClickAt(ui.Point{X: second.Bounds.X + second.Bounds.W/2, Y: second.Bounds.Y + second.Bounds.H/2})
		fiSettle(tt)
		if tt.HasText("自定义必填") || inst.GetFieldError("自定义") != "" {
			t.Fatalf("runEl 内部焦点移动不应触发失焦校验: shown=%v err=%q",
				tt.HasText("自定义必填"), inst.GetFieldError("自定义"))
		}
		// 离开 runEl（空白处）才触发。
		fbtClickBlank(tt, 400)
		fiSettle(tt)
		if !tt.HasText("自定义必填") || inst.GetFieldError("自定义") != "自定义必填" {
			t.Fatalf("离开自定义内容 runEl 应触发失焦校验: shown=%v err=%q",
				tt.HasText("自定义必填"), inst.GetFieldError("自定义"))
		}
	})
}

// 混合局部 trigger 的并发 SetFieldValue(s)/ValidateFields/ValidateField/ResetFields/
// GetFieldValue(s)/GetFieldError(s)：无死锁、无 panic、-race 干净；结束后主线程
// 的 onBlur 失焦校验与 onChange 项不误挂失焦的行为确定。
func TestFormItemTriggerConcurrentAccess(t *testing.T) {
	inst := ant.NewFormInstance()
	var mu sync.Mutex
	a, b := "x", "y"
	read := func(p *string) string {
		mu.Lock()
		defer mu.Unlock()
		return *p
	}
	write := func(p *string, v string) {
		mu.Lock()
		*p = v
		mu.Unlock()
	}
	var getA, getB, setA, setB, expA, expB atomic.Int64
	tt := fiMount(t, 400, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(func() string {
			getA.Add(1)
			return read(&a)
		}, func(v string) {
			setA.Add(1)
			write(&a, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发甲必填"}),
			ant.FormItemValidateTriggerOnBlur())
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(func() string {
			getB.Add(1)
			return read(&b)
		}, func(v string) {
			setB.Add(1)
			write(&b, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发乙必填"}),
			ant.FormItemValidateTriggerOnChange())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	const goroutines, rounds = 6, 30
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < rounds; i++ {
				switch (g + i) % 6 {
				case 0:
					if v := inst.GetFieldValue("甲"); v != "" && v != "x" {
						t.Errorf("并发 GetFieldValue(甲)=%q", v)
					}
				case 1:
					got := inst.GetFieldsValue()
					if len(got) != 2 {
						t.Errorf("并发 GetFieldsValue()=%v, want 2 字段", got)
					}
					if v := got["甲"]; v != "" && v != "x" {
						t.Errorf("并发 GetFieldsValue 甲=%q", v)
					}
					if v := got["乙"]; v != "" && v != "y" {
						t.Errorf("并发 GetFieldsValue 乙=%q", v)
					}
				case 2:
					if !inst.SetFieldValue("甲", "") {
						t.Errorf("并发 SetFieldValue(甲) 应返回 true")
					}
					expA.Add(1)
				case 3:
					if got := inst.SetFieldsValue(map[string]string{"甲": "x", "乙": ""}); !slices.Equal(got, []string{"甲", "乙"}) {
						t.Errorf("并发 SetFieldsValue()=%v, want [甲 乙]", got)
					}
					expA.Add(1)
					expB.Add(1)
				case 4:
					for _, msg := range inst.ValidateFields() {
						if msg != "并发甲必填" && msg != "并发乙必填" {
							t.Errorf("并发 ValidateFields 返回意外文案 %q", msg)
						}
					}
				default:
					inst.ResetFields()
				}
				if got := inst.GetFieldError("甲"); got != "" && got != "并发甲必填" {
					t.Errorf("并发 GetFieldError(甲)=%q", got)
				}
			}
		}(g)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("BUG: 并发混合 trigger 控制器调用未在超时内完成（可能死锁）")
	}
	if got, want := setA.Load(), expA.Load(); got != want {
		t.Fatalf("甲 setter 调用次数=%d, want %d", got, want)
	}
	if got, want := setB.Load(), expB.Load(); got != want {
		t.Fatalf("乙 setter 调用次数=%d, want %d", got, want)
	}
	if getA.Load() == 0 || getB.Load() == 0 {
		t.Fatalf("并发 Get* 未调用 getter: getA=%d getB=%d", getA.Load(), getB.Load())
	}

	// 并发结束后主线程：先显式清稿。
	if !inst.SetFieldValue("甲", "ok") || !inst.SetFieldValue("乙", "ok") {
		t.Fatal("SetFieldValue 应返回 true")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("两字段合法后 ValidateFields()=%v", got)
	}

	// 甲（本项 onBlur）：SetFieldValue 写空不显示；失焦才显示并写快照；改合法 + 再失焦清。
	if !inst.SetFieldValue("甲", "") {
		t.Fatal("SetFieldValue(甲, 空) 失败")
	}
	fiSettle(tt)
	if tt.HasText("并发甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("onBlur 项 SetFieldValue 不应触发校验: shown=%v err=%q", tt.HasText("并发甲必填"), inst.GetFieldError("甲"))
	}
	fbtClickField(t, tt, "甲")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if !tt.HasText("并发甲必填") || inst.GetFieldError("甲") != "并发甲必填" {
		t.Fatalf("甲失焦应报错: shown=%v err=%q", tt.HasText("并发甲必填"), inst.GetFieldError("甲"))
	}
	if !inst.SetFieldValue("甲", "ok") {
		t.Fatal("SetFieldValue(甲, ok) 失败")
	}
	fbtClickField(t, tt, "甲")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if tt.HasText("并发甲必填") || inst.GetFieldError("甲") != "" {
		t.Fatalf("甲失焦重算应清错: shown=%v err=%q", tt.HasText("并发甲必填"), inst.GetFieldError("甲"))
	}

	// 乙（本项 onChange）：显式校验写快照；改合法值 + 失焦都不应刷新快照（无
	// OnFocusLeave）；显式 ValidateField 才清。
	if !inst.SetFieldValue("乙", "") {
		t.Fatal("SetFieldValue(乙, 空) 失败")
	}
	if got := inst.ValidateField("乙"); got != "并发乙必填" {
		t.Fatalf("ValidateField(乙)=%q", got)
	}
	fiSettle(tt)
	if !tt.HasText("并发乙必填") || inst.GetFieldError("乙") != "并发乙必填" {
		t.Fatalf("显式校验后乙应显示/入快照: shown=%v err=%q", tt.HasText("并发乙必填"), inst.GetFieldError("乙"))
	}
	if !inst.SetFieldValue("乙", "ok") {
		t.Fatal("SetFieldValue(乙, ok) 失败")
	}
	fbtClickField(t, tt, "乙")
	fbtClickBlank(tt, 400)
	fiSettle(tt)
	if got := inst.GetFieldError("乙"); got != "并发乙必填" {
		t.Fatalf("onChange 项失焦不应刷新快照: GetFieldError(乙)=%q", got)
	}
	if got := inst.ValidateField("乙"); got != "" || inst.GetFieldError("乙") != "" {
		t.Fatalf("乙显式校验通过应清快照: (%q,%q)", got, inst.GetFieldError("乙"))
	}
}

// 默认像素 / 旧行为零回归：默认 Form、Form onBlur、Form 默认+item onBlur、
// Form onBlur+item onChange 四种写法初始整图逐像素一致；item onChange 与旧默认
// 一样即时校验/清错；item onBlur 与 Form onBlur 一样失焦才校验；最终所有错误/恢复
// 画面与旧路径逐像素一致。
func TestFormItemTriggerPixelsAndOldOnBlurRegression(t *testing.T) {
	build := func(formBlur bool, itemOpts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		inst := ant.NewFormInstance()
		formOpts := []ant.FormOption{ant.FormController(inst)}
		if formBlur {
			formOpts = append(formOpts, ant.FormValidateTriggerOnBlur())
		}
		opts := []ant.FormItemOption{
			ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("字段帮助"),
		}
		opts = append(opts, itemOpts...)
		tt := fiMount(t, 300, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, opts...)
		}, formOpts...)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}

	plainTT, plainSig := build(false)
	defer plainTT.Close()
	formBlurTT, formBlurSig := build(true)
	defer formBlurTT.Close()
	itemBlurTT, itemBlurSig := build(false, ant.FormItemValidateTriggerOnBlur())
	defer itemBlurTT.Close()
	itemChangeTT, itemChangeSig := build(true, ant.FormItemValidateTriggerOnChange())
	defer itemChangeTT.Close()

	// 初始：任何开关/覆盖都不改变像素。
	for name, tt := range map[string]*ui.Tester{
		"FormOnBlur": formBlurTT, "ItemOnBlur": itemBlurTT, "FormOnBlur+ItemOnChange": itemChangeTT,
	} {
		if !fiSamePixels(plainTT.Image(), tt.Image()) {
			t.Fatalf("初始画面 %s 与旧默认 Form 不一致", name)
		}
	}

	// 值变非法：默认 & item onChange 即时显示错误；Form onBlur & item onBlur 不显示。
	plainSig.Set("")
	itemChangeSig.Set("")
	formBlurSig.Set("")
	itemBlurSig.Set("")
	fiSettle(plainTT)
	fiSettle(itemChangeTT)
	fiSettle(formBlurTT)
	fiSettle(itemBlurTT)
	if !plainTT.HasText("字段必填") {
		t.Fatal("默认 Form 应即时显示错误")
	}
	if !itemChangeTT.HasText("字段必填") {
		t.Fatal("Form onBlur + item onChange 应即时显示错误")
	}
	if formBlurTT.HasText("字段必填") || itemBlurTT.HasText("字段必填") {
		t.Fatal("Form onBlur / item onBlur 不应在值变化时即时显示错误")
	}
	if !fiSamePixels(plainTT.Image(), itemChangeTT.Image()) {
		t.Fatal("item onChange 与旧默认即时错误画面应逐像素一致")
	}

	// 两个失焦路径失焦后显示错误；四种写法都显示错误时画面逐像素一致。
	fbtClickField(t, itemBlurTT, "字段")
	fbtClickBlank(itemBlurTT, 300)
	fbtClickField(t, formBlurTT, "字段")
	fbtClickBlank(formBlurTT, 300)
	fiSettle(itemBlurTT)
	fiSettle(formBlurTT)
	if !itemBlurTT.HasText("字段必填") || !formBlurTT.HasText("字段必填") {
		t.Fatal("失焦路径应在失焦后显示错误")
	}
	for name, tt := range map[string]*ui.Tester{
		"FormOnBlur": formBlurTT, "ItemOnBlur": itemBlurTT, "FormOnBlur+ItemOnChange": itemChangeTT,
	} {
		if !fiSamePixels(plainTT.Image(), tt.Image()) {
			t.Fatalf("都显示必填错误时 %s 与旧默认 Form 画面不一致", name)
		}
	}

	// 改合法值：默认 & item onChange 即时清错；失焦路径保留旧错（与 Form onBlur
	// 旧行为一致），失焦后清除；清除后四种画面再次逐像素一致。
	plainSig.Set("x")
	itemChangeSig.Set("x")
	formBlurSig.Set("x")
	itemBlurSig.Set("x")
	fiSettle(plainTT)
	fiSettle(itemChangeTT)
	if plainTT.HasText("字段必填") || itemChangeTT.HasText("字段必填") {
		t.Fatal("默认 / item onChange 改合法值应立即清错")
	}
	if !fiSamePixels(plainTT.Image(), itemChangeTT.Image()) {
		t.Fatal("item onChange 清错后画面应与旧默认一致")
	}
	fiSettle(formBlurTT)
	fiSettle(itemBlurTT)
	if !formBlurTT.HasText("字段必填") || !itemBlurTT.HasText("字段必填") {
		t.Fatal("失焦路径旧错应保留到再次失焦")
	}
	fbtClickField(t, itemBlurTT, "字段")
	fbtClickBlank(itemBlurTT, 300)
	fbtClickField(t, formBlurTT, "字段")
	fbtClickBlank(formBlurTT, 300)
	fiSettle(itemBlurTT)
	fiSettle(formBlurTT)
	if itemBlurTT.HasText("字段必填") || formBlurTT.HasText("字段必填") {
		t.Fatal("再次失焦应清错")
	}
	for name, tt := range map[string]*ui.Tester{
		"FormOnBlur": formBlurTT, "ItemOnBlur": itemBlurTT, "FormOnBlur+ItemOnChange": itemChangeTT,
	} {
		if !fiSamePixels(plainTT.Image(), tt.Image()) {
			t.Fatalf("都清除错误后 %s 与旧默认 Form 画面不一致", name)
		}
	}
}

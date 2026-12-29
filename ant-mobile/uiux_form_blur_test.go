package antmobile

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 移动 Form 级失焦校验 FormValidateTriggerOnBlur 的 UI/UX 测试。约定（与
// form.go 的 FormValidateTriggerOnBlur godoc 一致）：
//   - 默认不传：不挂 OnFocusLeave、不新增信号/绑定，提交/错误/像素与旧实现
//     逐字节一致（整图 + sha256 与旧镜像 formExtrasLegacyForm 比对）。
//   - 传参后：初始不校验；聚焦/键入/改值不即时置错、不清已显示错误；仅字段
//     行根真实失焦（焦点未进入打开的浮层）时按当前 Value() 评估本项并写回
//     ruleErrs[index] 与错误快照；Rules 优先，失败不读依赖、不调
//     DependValidate；Dependencies 按 items 顺序只读首项。
//   - 提交/FormInstance.ValidateFields/ValidateField 仍立即校验并按操作序号
//     覆盖失焦结果；ResetFields 清错后下一次失焦/显式校验再显示；失焦不调用
//     提交/失败回调；重复 Label 各按 items 下标互不串台；整 Form 重建（Dynamic/
//     主题/Show 重建）归零且旧绑定关闭，旧迟到回调不写新构建。
//   - 弹层探针：移动 Popup 走 MyGo ui.Overlay+Modal（非 anchor 挂接），打开时
//     MyGo 会把进入弹层的焦点移动报告为行根 OnFocusLeave；实现用
//     ui.Context.FocusInOverlay() 在该回调里把「焦点落入打开的浮层」视为尚未离开
//     字段（不校验、不读 Value），弹层关闭焦点归还触发元素后再真实移出才校验。
//     Inline Selector 选项间焦点移动不触发 OnFocusLeave。

func newFormBlurTester(t *testing.T, w, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		// 统一用纵向 Column 排列 Form 与 Form 下方的“空白区域”，保证点击空白
		// 能可靠移出字段焦点（与真实页面中表单下留白一致）。
		ui.Column().Children(build)
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

func formBlurFrames(tt *ui.Tester) {
	tt.Frame()
	tt.Frame()
}

// formBlurWait 推进弹层入场/退场动画并刷新，确保焦点归还与可见态稳定。
func formBlurWait(tt *ui.Tester) {
	for i := 0; i < 10; i++ {
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
	}
}

func formBlurClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("点击 %q 失败: %v（texts=%q）", label, err, tt.Texts())
	}
	formBlurFrames(tt)
}

// formBlurClickInput 点击指定 Form 字段（读屏树中的输入框）中心以聚焦，值/
// 占位符是否可见均可；同时验证点击输入框即真实聚焦。
func formBlurClickInput(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info := formRulesField(t, tt, label)
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	formBlurFrames(tt)
}

// formBlurLeave 点击 Form 下方的非可聚焦空白区，产生真实失焦。
func formBlurLeave(t *testing.T, tt *ui.Tester) {
	formBlurClick(t, tt, "空白区域")
}

func formBlurExpectCount(t *testing.T, tt *ui.Tester, text string, want int) {
	t.Helper()
	if got := formRulesCountText(tt, text); got != want {
		t.Fatalf("文本 %q 显示 %d 次, want %d（texts=%q）", text, got, want, tt.Texts())
	}
}

func formBlurExpectErrors(t *testing.T, inst *FormInstance, want []string) {
	t.Helper()
	if got := inst.GetFieldsError(); !slices.Equal(got, want) {
		t.Fatalf("GetFieldsError()=%v, want %v", got, want)
	}
	for i, msg := range want {
		if got := inst.GetFieldError(i); got != msg {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, got, msg)
		}
	}
}

func formBlurFieldsNamed(tt *ui.Tester, name string) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, ai := range tt.AccessAll() {
		if ai.Role == ui.RoleTextField && ai.Name == name {
			out = append(out, ai)
		}
	}
	return out
}

func formBlurBlank() {
	ui.Box().Style(s.Width(120), s.Height(36)).Label("空白区域")
}

// TestFormValidateTriggerOnBlurDefaultUnchanged：默认不传（以及 nil option）
// 保持旧行为：整图与 sha256 与旧镜像一致；默认失焦不校验、不读 Value、不置错、
// 不写快照，提交仍走旧立即校验路径；同窗另一个启用本选项的 Form 不污染它。
func TestFormValidateTriggerOnBlurDefaultUnchanged(t *testing.T) {
	legacyItems := func() []FormItemConfig {
		return []FormItemConfig{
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
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy-whole-image-hash/vertical=%v", vertical), func(t *testing.T) {
			base := newFormBlurTester(t, 390, 380, func() { Form(legacyItems(), FormVertical(vertical)) })
			withNil := newFormBlurTester(t, 390, 380, func() { Form(legacyItems(), nil, FormVertical(vertical)) })
			legacy := newFormBlurTester(t, 390, 380, func() { formExtrasLegacyForm(legacyItems(), FormVertical(vertical)) })
			formFeedbackSameImage(t, base, legacy, "默认未传 FormValidateTriggerOnBlur 必须与旧实现逐像素一致")
			baseHash := sha256.Sum256(base.Image().Pix)
			legacyHash := sha256.Sum256(legacy.Image().Pix)
			if baseHash != legacyHash {
				t.Fatalf("默认整图 sha256=%x, 旧镜像=%x，应一致", baseHash, legacyHash)
			}
			if nilHash := sha256.Sum256(withNil.Image().Pix); nilHash != baseHash {
				t.Fatalf("nil FormOption 应跳过且整图 hash=%x, want %x", nilHash, baseHash)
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
			t.Fatalf("默认模式失焦不应校验: valueCalls=%d validatorCalls=%d", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "默认失焦错误", 0)
		formRulesCheckField(t, tt, "姓名", false, "默认帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if submits != 0 || failed != 0 {
			t.Fatalf("默认失焦不应调用提交/失败回调: submits=%d failed=%d", submits, failed)
		}

		// 提交仍是旧立即校验路径。
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || valueCalls != 1 || validatorCalls != 1 {
			t.Fatalf("默认提交应旧立即校验: failed=%d submits=%d valueCalls=%d validatorCalls=%d, want 1/0/1/1",
				failed, submits, valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "默认失焦错误", 1)
		formRulesCheckField(t, tt, "姓名", true, "默认失焦错误")
		formBlurExpectErrors(t, inst, []string{"默认失焦错误"})
	})

	t.Run("only-this-form-enabled", func(t *testing.T) {
		enabledVal, plainVal := ui.NewSignal(""), ui.NewSignal("")
		enabledCalls, plainCalls := 0, 0
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "失焦表单", Help: "失焦帮助",
				Rules: []FormRule{{Required: true, Message: "失焦必填"}},
				Value: func() string { enabledCalls++; return enabledVal.Get() },
				Child: func() { Input(enabledVal, InputPlaceholder("失焦输入")) },
			}}, FormValidateTriggerOnBlur())
			Form([]FormItemConfig{{
				Label: "旧表单", Help: "旧帮助",
				Rules: []FormRule{{Required: true, Message: "旧必填"}},
				Value: func() string { plainCalls++; return plainVal.Get() },
				Child: func() { Input(plainVal, InputPlaceholder("旧输入")) },
			}})
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "失焦表单")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "失焦必填", 1)
		if enabledCalls != 1 {
			t.Fatalf("启用项失焦 Value 调用=%d, want 1", enabledCalls)
		}
		formRulesCheckField(t, tt, "失焦表单", true, "失焦必填")

		formBlurClickInput(t, tt, "旧表单")
		formBlurLeave(t, tt)
		if plainCalls != 0 || enabledCalls != 1 {
			t.Fatalf("选项不应影响其它 Form: plainCalls=%d enabledCalls=%d, want 0/1", plainCalls, enabledCalls)
		}
		formBlurExpectCount(t, tt, "旧必填", 0)
		formRulesCheckField(t, tt, "旧表单", false, "旧帮助")
		formBlurExpectCount(t, tt, "失焦必填", 1)
		formRulesCheckField(t, tt, "失焦表单", true, "失焦必填")
	})
}

// TestFormValidateTriggerOnBlurInitialFocusValueChange：初始不校验/不显示规则
// 错误；聚焦与键入只改应用值（不读 Value、不调 Validator、不置错）；失焦后按
// 当前值评估显示错误；聚焦后改成合法值不清旧错/不即时更新；再次失焦才清错；
// 无规则项（无 ruleErrs）不挂失焦校验、不读 Value。
func TestFormValidateTriggerOnBlurInitialFocusValueChange(t *testing.T) {
	name, noRule := ui.NewSignal(""), ui.NewSignal("")
	valueCalls, validatorCalls, noRuleCalls := 0, 0, 0
	submits, failed := 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 480, func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Help: "请输入姓名",
				Rules: []FormRule{
					{Required: true, Message: "姓名必填"},
					{Validator: func(v string) string {
						validatorCalls++
						if len(v) < 2 {
							return "至少两个字符"
						}
						return ""
					}},
				},
				Value: func() string { valueCalls++; return name.Get() },
				Child: func() { Input(name, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "无规则", Help: "无规则帮助",
				Value: func() string { noRuleCalls++; return noRule.Get() },
				Child: func() { Input(noRule, InputPlaceholder("无规则输入")) },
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

	// 初始：帮助显示，无规则错误、无 Invalid、无校验/Value 调用。
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	formRulesCheckField(t, tt, "无规则", false, "无规则帮助")
	formBlurExpectCount(t, tt, "姓名必填", 0)
	formBlurExpectCount(t, tt, "至少两个字符", 0)
	formBlurExpectErrors(t, inst, []string{"", ""})
	if valueCalls != 0 || validatorCalls != 0 || noRuleCalls != 0 {
		t.Fatalf("初始构建不应校验: value=%d validator=%d noRule=%d", valueCalls, validatorCalls, noRuleCalls)
	}

	// 聚焦 + 键入 "a"：只更新值，不校验/不置错。
	formBlurClickInput(t, tt, "姓名")
	tt.Type("a")
	formBlurFrames(tt)
	if name.Get() != "a" {
		t.Fatalf("键入后姓名=%q, want a", name.Get())
	}
	if valueCalls != 0 || validatorCalls != 0 {
		t.Fatalf("聚焦/键入不应校验: valueCalls=%d validatorCalls=%d", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "姓名必填", 0)
	formBlurExpectCount(t, tt, "至少两个字符", 0)
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")

	// 失焦：Value 一次、Validator 一次（Required 过，Validator 失败）。
	formBlurLeave(t, tt)
	if valueCalls != 1 || validatorCalls != 1 {
		t.Fatalf("失焦校验次数 value=%d validator=%d, want 1/1", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 1)
	formRulesCheckField(t, tt, "姓名", true, "至少两个字符")
	if tt.HasText("请输入姓名") {
		t.Fatal("规则错误显示时 Help 应让位")
	}
	formBlurExpectErrors(t, inst, []string{"至少两个字符", ""})
	if submits != 0 || failed != 0 {
		t.Fatalf("失焦验证不应调用提交/失败回调: submits=%d failed=%d", submits, failed)
	}

	// 聚焦后改成合法值 "ab"：旧错误保留，不即时重算/清除。
	formBlurClickInput(t, tt, "姓名")
	tt.Type("b")
	formBlurFrames(tt)
	if name.Get() != "ab" {
		t.Fatalf("键入后姓名=%q, want ab", name.Get())
	}
	if valueCalls != 1 || validatorCalls != 1 {
		t.Fatalf("聚焦改值不应重算: valueCalls=%d validatorCalls=%d, want 1/1", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 1)
	formRulesCheckField(t, tt, "姓名", true, "至少两个字符")
	formBlurExpectErrors(t, inst, []string{"至少两个字符", ""})

	// 再次失焦：重新评估通过，错误清除、Help 恢复。
	formBlurLeave(t, tt)
	if valueCalls != 2 || validatorCalls != 2 {
		t.Fatalf("再次失焦次数 value=%d validator=%d, want 2/2", valueCalls, validatorCalls)
	}
	formBlurExpectCount(t, tt, "至少两个字符", 0)
	formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
	formBlurExpectErrors(t, inst, []string{"", ""})

	// 无规则项（无 ruleErrs）不挂失焦校验：聚焦/失焦都不读 Value、不置错。
	formBlurClickInput(t, tt, "无规则")
	formBlurLeave(t, tt)
	if noRuleCalls != 0 {
		t.Fatalf("无规则项不应因失焦读取 Value: noRuleCalls=%d", noRuleCalls)
	}
	formRulesCheckField(t, tt, "无规则", false, "无规则帮助")
}

// TestFormValidateTriggerOnBlurReblurUpdateAndClear：失焦初次失败（Required）
// → 聚焦改值旧错保留 → 再次失焦按新值更新为另一条规则错误（Pattern）→ 聚焦
// 改值旧错保留 → 再次失焦通过清错；每次失焦只读 Value 一次，聚焦/改值不读。
func TestFormValidateTriggerOnBlurReblurUpdateAndClear(t *testing.T) {
	val := ui.NewSignal("")
	valueCalls := 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 340, func() {
		Form([]FormItemConfig{{
			Label: "小写字段", Help: "小写帮助",
			Rules: []FormRule{
				{Required: true, Message: "必填项"},
				{Pattern: `^[a-z]+$`, Message: "只能小写字母"},
			},
			Value: func() string { valueCalls++; return val.Get() },
			Child: func() { Input(val, InputPlaceholder("小写输入")) },
		}}, FormController(inst), FormValidateTriggerOnBlur())
		formBlurBlank()
	})
	formRulesCheckField(t, tt, "小写字段", false, "小写帮助")

	formBlurClickInput(t, tt, "小写字段")
	formBlurLeave(t, tt)
	if valueCalls != 1 {
		t.Fatalf("首次失焦 Value 调用=%d, want 1", valueCalls)
	}
	formBlurExpectCount(t, tt, "必填项", 1)
	formRulesCheckField(t, tt, "小写字段", true, "必填项")
	formBlurExpectErrors(t, inst, []string{"必填项"})

	// 聚焦键入大写：旧错 "必填项" 保留，不即时重算/清错。
	formBlurClickInput(t, tt, "小写字段")
	tt.Type("AB")
	formBlurFrames(tt)
	if val.Get() != "AB" {
		t.Fatalf("键入后值=%q, want AB", val.Get())
	}
	if valueCalls != 1 {
		t.Fatalf("聚焦/键入不应读 Value: calls=%d", valueCalls)
	}
	formBlurExpectCount(t, tt, "必填项", 1)
	formBlurExpectCount(t, tt, "只能小写字母", 0)
	formBlurExpectErrors(t, inst, []string{"必填项"})

	// 再次失焦：Required 过、Pattern 失败 → 错误更新。
	formBlurLeave(t, tt)
	if valueCalls != 2 {
		t.Fatalf("第二次失焦 Value 调用=%d, want 2", valueCalls)
	}
	formBlurExpectCount(t, tt, "必填项", 0)
	formBlurExpectCount(t, tt, "只能小写字母", 1)
	formRulesCheckField(t, tt, "小写字段", true, "只能小写字母")
	formBlurExpectErrors(t, inst, []string{"只能小写字母"})

	// 把值改成合法小写（不聚焦/不校验）：旧错仍保留；再次失焦通过清错。
	val.Set("ab")
	formBlurFrames(tt)
	if valueCalls != 2 {
		t.Fatalf("信号写值不应读 Value: calls=%d", valueCalls)
	}
	formBlurExpectCount(t, tt, "只能小写字母", 1)
	formRulesCheckField(t, tt, "小写字段", true, "只能小写字母")
	formBlurClickInput(t, tt, "小写字段")
	formBlurLeave(t, tt)
	if valueCalls != 3 {
		t.Fatalf("第三次失焦 Value 调用=%d, want 3", valueCalls)
	}
	formBlurExpectCount(t, tt, "只能小写字母", 0)
	formRulesCheckField(t, tt, "小写字段", false, "小写帮助")
	formBlurExpectErrors(t, inst, []string{""})

	// 合法状态下再次失焦：每次失焦恰好一次 Value，保持通过。
	formBlurClickInput(t, tt, "小写字段")
	formBlurLeave(t, tt)
	if valueCalls != 4 {
		t.Fatalf("第四次失焦 Value 调用=%d, want 4", valueCalls)
	}
	formRulesCheckField(t, tt, "小写字段", false, "小写帮助")
	formBlurExpectErrors(t, inst, []string{""})
}

// TestFormValidateTriggerOnBlurStaticExternalPriority：静态 Invalid/InvalidText
// 与 InvalidSignal 的动态外部错误仍优先于规则错误显示；失焦只写规则错误信号/
// 快照，界面与读屏仍按旧优先级；外部错误解除后规则错误恢复显示；帮助只在无
// 任何错误时显示；初始外部错误不触发 Value/规则评估。
func TestFormValidateTriggerOnBlurStaticExternalPriority(t *testing.T) {
	ext := ui.NewSignal(false)
	valA, valB, valC := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	callsA, callsB, callsC := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{
			{
				Label: "静态外部", Invalid: true, InvalidText: "静态错误A", Help: "帮助A",
				Rules: []FormRule{{Required: true, Message: "规则错误A"}},
				Value: func() string { callsA++; return valA.Get() },
				Child: func() { Input(valA, InputPlaceholder("静态输入")) },
			},
			{
				Label:         "动态外部",
				InvalidSignal: ext, InvalidText: "外部错误B", Help: "帮助B",
				Rules: []FormRule{{Validator: func(v string) string {
					if v == "ok" {
						return ""
					}
					return "规则错误B"
				}}},
				Value: func() string { callsB++; return valB.Get() },
				Child: func() { Input(valB, InputPlaceholder("动态输入")) },
			},
			{
				Label: "仅帮助", Help: "帮助C",
				Rules: []FormRule{{Required: true, Message: "规则错误C"}},
				Value: func() string { callsC++; return valC.Get() },
				Child: func() { Input(valC, InputPlaceholder("仅帮助输入")) },
			},
		}, FormController(inst), FormValidateTriggerOnBlur())
		formBlurBlank()
	})

	// 初始：A 只有静态外部错误、Value 0；B/C 显示帮助、无规则错误。
	formRulesCheckField(t, tt, "静态外部", true, "静态错误A")
	formRulesCheckField(t, tt, "动态外部", false, "帮助B")
	formRulesCheckField(t, tt, "仅帮助", false, "帮助C")
	formBlurExpectCount(t, tt, "静态错误A", 1)
	formBlurExpectCount(t, tt, "规则错误A", 0)
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formBlurExpectCount(t, tt, "规则错误C", 0)
	formBlurExpectErrors(t, inst, []string{"", "", ""})
	if callsA != 0 || callsB != 0 || callsC != 0 {
		t.Fatalf("初始不应校验: callsA=%d callsB=%d callsC=%d", callsA, callsB, callsC)
	}

	// A 失焦：规则错误写入快照/信号，但界面/读屏仍显示静态外部错误 A。
	formBlurClickInput(t, tt, "静态外部")
	formBlurLeave(t, tt)
	if callsA != 1 {
		t.Fatalf("A 失焦 Value 调用=%d, want 1", callsA)
	}
	formBlurExpectCount(t, tt, "静态错误A", 1)
	formBlurExpectCount(t, tt, "规则错误A", 0)
	formRulesCheckField(t, tt, "静态外部", true, "静态错误A")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "", ""})

	// B 失焦：无外部错误 → 规则错误 B 显示；打开外部 InvalidSignal 优先。
	formBlurClickInput(t, tt, "动态外部")
	formBlurLeave(t, tt)
	if callsB != 1 {
		t.Fatalf("B 失焦 Value 调用=%d, want 1", callsB)
	}
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formRulesCheckField(t, tt, "动态外部", true, "规则错误B")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "规则错误B", ""})

	ext.Set(true)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "外部错误B", 1)
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formRulesCheckField(t, tt, "动态外部", true, "外部错误B")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "规则错误B", ""})
	if callsB != 1 {
		t.Fatalf("切换外部 InvalidSignal 不应重算规则: callsB=%d, want 1", callsB)
	}

	ext.Set(false)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formBlurExpectCount(t, tt, "外部错误B", 0)
	formRulesCheckField(t, tt, "动态外部", true, "规则错误B")

	// 改成合法值不清旧错；再次失焦通过 → Help 恢复、快照清空。
	valB.Set("ok")
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "规则错误B", 1)
	formBlurClickInput(t, tt, "动态外部")
	formBlurLeave(t, tt)
	if callsB != 2 {
		t.Fatalf("B 再次失焦 Value 调用=%d, want 2", callsB)
	}
	formBlurExpectCount(t, tt, "规则错误B", 0)
	formRulesCheckField(t, tt, "动态外部", false, "帮助B")
	formBlurExpectErrors(t, inst, []string{"规则错误A", "", ""})

	// C 失焦：规则错误出现并让位 Help。
	formBlurClickInput(t, tt, "仅帮助")
	formBlurLeave(t, tt)
	if callsC != 1 {
		t.Fatalf("C 失焦 Value 调用=%d, want 1", callsC)
	}
	formBlurExpectCount(t, tt, "规则错误C", 1)
	formRulesCheckField(t, tt, "仅帮助", true, "规则错误C")
	if tt.HasText("帮助C") {
		t.Fatal("C 规则错误显示时 Help 应让位")
	}
	formBlurExpectErrors(t, inst, []string{"规则错误A", "", "规则错误C"})
}

// TestFormValidateTriggerOnBlurDependenciesAndValueCounts：失焦评估复用
// formItemValidationErrorStop：先读本项 Value 一次 → Rules → Rules 失败时不读
// 依赖/不调 DependValidate；Rules 通过后按 items 顺序读依赖首项一次并调
// DependValidate；依赖变化不自动重算；自身依赖读本项两次；重复 Label 取首项。
func TestFormValidateTriggerOnBlurDependenciesAndValueCounts(t *testing.T) {
	t.Run("dependent-field-reads-current-deps", func(t *testing.T) {
		pwd, confirm := ui.NewSignal("abc"), ui.NewSignal("")
		confirmCalls, pwdCalls, dependCalls := 0, 0, 0
		var lastDeps map[string]string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{
				{
					Label: "密码", Help: "密码帮助",
					Rules: []FormRule{{Required: true, Message: "密码必填"}},
					Value: func() string { pwdCalls++; return pwd.Get() },
					Child: func() { Input(pwd, InputPlaceholder("密码输入")) },
				},
				{
					Label: "确认密码", Help: "请再次输入密码",
					Value:        func() string { confirmCalls++; return confirm.Get() },
					Dependencies: []string{"密码"},
					DependValidate: func(value string, deps map[string]string) string {
						dependCalls++
						lastDeps = map[string]string{}
						for k, v := range deps {
							lastDeps[k] = v
						}
						if value != deps["密码"] {
							return "两次密码不一致"
						}
						return ""
					},
					Child: func() { Input(confirm, InputPlaceholder("确认输入")) },
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})

		// 初次失焦：确认密码空、依赖密码 "abc" → 不一致。
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 1 || pwdCalls != 1 || dependCalls != 1 {
			t.Fatalf("首次失焦调用 confirm=%d pwd=%d depend=%d, want 1/1/1", confirmCalls, pwdCalls, dependCalls)
		}
		if len(lastDeps) != 1 || lastDeps["密码"] != "abc" {
			t.Fatalf("DependValidate deps=%v, want {密码:abc}", lastDeps)
		}
		formBlurExpectCount(t, tt, "两次密码不一致", 1)
		formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")
		formBlurExpectErrors(t, inst, []string{"", "两次密码不一致"})

		// 依赖值变化：不自动重算/不清错，也不读依赖或本项 Value。
		pwd.Set("xyz")
		formBlurFrames(tt)
		if confirmCalls != 1 || pwdCalls != 1 || dependCalls != 1 {
			t.Fatalf("依赖变化不应自动重算: confirm=%d pwd=%d depend=%d, want 1/1/1", confirmCalls, pwdCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "两次密码不一致", 1)
		formRulesCheckField(t, tt, "确认密码", true, "两次密码不一致")

		// 聚焦并键入新值：错误保留、不即时重算。
		formBlurClickInput(t, tt, "确认密码")
		tt.Type("xyz")
		formBlurFrames(tt)
		if confirm.Get() != "xyz" {
			t.Fatalf("键入后确认密码=%q, want xyz", confirm.Get())
		}
		if confirmCalls != 1 || pwdCalls != 1 || dependCalls != 1 {
			t.Fatalf("聚焦键入不应重算: confirm=%d pwd=%d depend=%d, want 1/1/1", confirmCalls, pwdCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "两次密码不一致", 1)

		// 再次失焦：读当前确认值 + 当前依赖密码 → 通过清错。
		formBlurLeave(t, tt)
		if confirmCalls != 2 || pwdCalls != 2 || dependCalls != 2 {
			t.Fatalf("再次失焦调用 confirm=%d pwd=%d depend=%d, want 2/2/2", confirmCalls, pwdCalls, dependCalls)
		}
		if lastDeps["密码"] != "xyz" {
			t.Fatalf("再次失焦 deps=%v, want 密码=xyz", lastDeps)
		}
		formBlurExpectCount(t, tt, "两次密码不一致", 0)
		formRulesCheckField(t, tt, "确认密码", false, "请再次输入密码")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 依赖再改回不一致：不自动置错；失焦才重新失败。
		pwd.Set("new")
		formBlurFrames(tt)
		if dependCalls != 2 {
			t.Fatalf("依赖再次变化不应自动校验: dependCalls=%d, want 2", dependCalls)
		}
		formBlurExpectErrors(t, inst, []string{"", ""})
		formBlurClickInput(t, tt, "确认密码")
		formBlurLeave(t, tt)
		if confirmCalls != 3 || pwdCalls != 3 || dependCalls != 3 {
			t.Fatalf("第三次失焦调用 confirm=%d pwd=%d depend=%d, want 3/3/3", confirmCalls, pwdCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "两次密码不一致", 1)
		formBlurExpectErrors(t, inst, []string{"", "两次密码不一致"})
	})

	t.Run("rules-fail-skips-dependency", func(t *testing.T) {
		source := ui.NewSignal("源一")
		ruleVal := ui.NewSignal("")
		sourceCalls, ownCalls, validatorCalls, dependCalls := 0, 0, 0, 0
		var lastDeps map[string]string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{
				{
					Label: "来源", Help: "来源帮助",
					Value: func() string { sourceCalls++; return source.Get() },
					Child: func() { Input(source, InputPlaceholder("来源输入")) },
				},
				{
					Label: "带规则依赖", Help: "带规则帮助",
					Rules: []FormRule{
						{Required: true, Message: "带规则必填"},
						{Validator: func(v string) string {
							validatorCalls++
							if v == "x" {
								return "规则校验失败"
							}
							return ""
						}},
					},
					Value:        func() string { ownCalls++; return ruleVal.Get() },
					Dependencies: []string{"来源"},
					DependValidate: func(value string, deps map[string]string) string {
						dependCalls++
						lastDeps = map[string]string{}
						for k, v := range deps {
							lastDeps[k] = v
						}
						if deps["来源"] != "源一" {
							return "来源不对"
						}
						return ""
					},
					Child: func() { Input(ruleVal, InputPlaceholder("带规则输入")) },
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})

		// 空值：Required 失败 → 不调用 Validator、不读来源、不调 DependValidate。
		formBlurClickInput(t, tt, "带规则依赖")
		formBlurLeave(t, tt)
		if ownCalls != 1 || validatorCalls != 0 || sourceCalls != 0 || dependCalls != 0 {
			t.Fatalf("Required 失败路径 calls own=%d validator=%d source=%d depend=%d, want 1/0/0/0",
				ownCalls, validatorCalls, sourceCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "带规则必填", 1)
		formRulesCheckField(t, tt, "带规则依赖", true, "带规则必填")
		formBlurExpectErrors(t, inst, []string{"", "带规则必填"})

		// 值 "x"：Required 过、Validator 失败 → 不读来源、不调 DependValidate。
		ruleVal.Set("x")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "带规则必填", 1) // 改值不清旧错
		formBlurClickInput(t, tt, "带规则依赖")
		formBlurLeave(t, tt)
		if ownCalls != 2 || validatorCalls != 1 || sourceCalls != 0 || dependCalls != 0 {
			t.Fatalf("Validator 失败路径 calls own=%d validator=%d source=%d depend=%d, want 2/1/0/0",
				ownCalls, validatorCalls, sourceCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "带规则必填", 0)
		formBlurExpectCount(t, tt, "规则校验失败", 1)
		formBlurExpectErrors(t, inst, []string{"", "规则校验失败"})

		// 值 "ok"：Rules 全部通过 → 读来源一次 → DependValidate 通过清错。
		ruleVal.Set("ok")
		formBlurFrames(tt)
		formBlurClickInput(t, tt, "带规则依赖")
		formBlurLeave(t, tt)
		if ownCalls != 3 || validatorCalls != 2 || sourceCalls != 1 || dependCalls != 1 {
			t.Fatalf("Rules 通过后 calls own=%d validator=%d source=%d depend=%d, want 3/2/1/1",
				ownCalls, validatorCalls, sourceCalls, dependCalls)
		}
		if lastDeps["来源"] != "源一" {
			t.Fatalf("DependValidate deps=%v, want 来源=源一", lastDeps)
		}
		formBlurExpectCount(t, tt, "规则校验失败", 0)
		formRulesCheckField(t, tt, "带规则依赖", false, "带规则帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 依赖改值不自动重算；再次失焦读新依赖 → DependValidate 失败。
		source.Set("源二")
		formBlurFrames(tt)
		if sourceCalls != 1 || dependCalls != 1 {
			t.Fatalf("依赖值变化不应自动校验: source=%d depend=%d, want 1/1", sourceCalls, dependCalls)
		}
		formBlurClickInput(t, tt, "带规则依赖")
		formBlurLeave(t, tt)
		if ownCalls != 4 || validatorCalls != 3 || sourceCalls != 2 || dependCalls != 2 {
			t.Fatalf("依赖变化后失焦 calls own=%d validator=%d source=%d depend=%d, want 4/3/2/2",
				ownCalls, validatorCalls, sourceCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "来源不对", 1)
		formRulesCheckField(t, tt, "带规则依赖", true, "来源不对")
		formBlurExpectErrors(t, inst, []string{"", "来源不对"})
	})

	t.Run("duplicate-label-first-match", func(t *testing.T) {
		first, second, target := ui.NewSignal("首项"), ui.NewSignal("次项"), ui.NewSignal("确认值")
		firstCalls, secondCalls, targetCalls, dependCalls := 0, 0, 0, 0
		lastDep := ""
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 420, func() {
			Form([]FormItemConfig{
				{
					Label: "重复源", Help: "源一帮助",
					Value: func() string { firstCalls++; return first.Get() },
					Child: func() { Input(first, InputPlaceholder("重复源一输入")) },
				},
				{
					Label: "重复源", Help: "源二帮助",
					Value: func() string { secondCalls++; return second.Get() },
					Child: func() { Input(second, InputPlaceholder("重复源二输入")) },
				},
				{
					Label: "重复依赖", Help: "重复依赖帮助",
					Value:        func() string { targetCalls++; return target.Get() },
					Dependencies: []string{"重复源"},
					DependValidate: func(value string, deps map[string]string) string {
						dependCalls++
						lastDep = deps["重复源"]
						return "源=" + deps["重复源"]
					},
					Child: func() { Input(target, InputPlaceholder("重复依赖输入")) },
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "重复依赖")
		formBlurLeave(t, tt)
		if targetCalls != 1 || firstCalls != 1 || secondCalls != 0 || dependCalls != 1 {
			t.Fatalf("首项依赖读取 target=%d first=%d second=%d depend=%d, want 1/1/0/1",
				targetCalls, firstCalls, secondCalls, dependCalls)
		}
		if lastDep != "首项" {
			t.Fatalf("deps[重复源]=%q, want 首项（items 顺序首个匹配项）", lastDep)
		}
		formBlurExpectCount(t, tt, "源=首项", 1)
		formRulesCheckField(t, tt, "重复依赖", true, "源=首项")
		formBlurExpectErrors(t, inst, []string{"", "", "源=首项"})

		// 首项改值、次项改值：均不自动重算；再次失焦仍只读首项新值。
		first.Set("新首项")
		second.Set("新次项")
		formBlurFrames(tt)
		if dependCalls != 1 || firstCalls != 1 || secondCalls != 0 {
			t.Fatalf("依赖源变化不应自动校验: depend=%d first=%d second=%d", dependCalls, firstCalls, secondCalls)
		}
		formBlurClickInput(t, tt, "重复依赖")
		formBlurLeave(t, tt)
		if targetCalls != 2 || firstCalls != 2 || secondCalls != 0 || dependCalls != 2 {
			t.Fatalf("再次失焦 target=%d first=%d second=%d depend=%d, want 2/2/0/2",
				targetCalls, firstCalls, secondCalls, dependCalls)
		}
		formBlurExpectCount(t, tt, "源=新首项", 1)
		formBlurExpectCount(t, tt, "源=首项", 0)
		formBlurExpectErrors(t, inst, []string{"", "", "源=新首项"})
	})

	t.Run("self-dependency-reads-own-twice", func(t *testing.T) {
		self := ui.NewSignal("自身值")
		selfCalls, dependCalls := 0, 0
		lastDep := ""
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 320, func() {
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
				Child: func() { Input(self, InputPlaceholder("自身输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur())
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
			t.Fatalf("自身值变化不应自动重算: dependCalls=%d", dependCalls)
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

// TestFormValidateTriggerOnBlurExplicitValidateAndSubmitOverride：失焦只评估
// 本项；FormInstance.ValidateField 立即校验单项并覆盖该项失焦结果（不动其它项），
// ValidateFields 立即校验全部并按序号覆盖失焦结果；FormFooterSubmit/旧
// FormFooter 的提交仍立即校验全部、失败/成功回调次数与明细不回归，失焦本身
// 不调用任何提交/失败回调。
func TestFormValidateTriggerOnBlurExplicitValidateAndSubmitOverride(t *testing.T) {
	t.Run("validate-field-and-fields", func(t *testing.T) {
		name, phone := ui.NewSignal(""), ui.NewSignal("123")
		nameCalls, phoneCalls := 0, 0
		submits, failed := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 460, func() {
			Form([]FormItemConfig{
				{
					Label: "姓名", Help: "请输入姓名",
					Rules: []FormRule{{Required: true, Message: "姓名必填"}},
					Value: func() string { nameCalls++; return name.Get() },
					Child: func() { Input(name, InputPlaceholder("姓名输入")) },
				},
				{
					Label: "手机号", Help: "请输入手机号",
					Rules: []FormRule{{Pattern: `^1\d{10}$`, Message: "手机号格式不正确"}},
					Value: func() string { phoneCalls++; return phone.Get() },
					Child: func() { Input(phone, InputPlaceholder("手机号输入")) },
				},
			},
				FormController(inst),
				FormValidateTriggerOnBlur(),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
			formBlurBlank()
		})
		formBlurExpectErrors(t, inst, []string{"", ""})
		if nameCalls != 0 || phoneCalls != 0 {
			t.Fatalf("初始不应读 Value: name=%d phone=%d", nameCalls, phoneCalls)
		}

		// 失焦只校验姓名：只读姓名 Value，手机未读、未报错。
		formBlurClickInput(t, tt, "姓名")
		formBlurLeave(t, tt)
		if nameCalls != 1 || phoneCalls != 0 {
			t.Fatalf("姓名失焦 calls name=%d phone=%d, want 1/0", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "姓名必填", 1)
		formBlurExpectCount(t, tt, "手机号格式不正确", 0)
		formBlurExpectErrors(t, inst, []string{"姓名必填", ""})
		formRulesCheckField(t, tt, "姓名", true, "姓名必填")
		formRulesCheckField(t, tt, "手机号", false, "请输入手机号")

		// 改值不清错；ValidateField(0) 立即校验并通过 → 覆盖失焦结果、不影响手机。
		name.Set("张三")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "姓名必填", 1)
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		if nameCalls != 2 || phoneCalls != 0 {
			t.Fatalf("ValidateField(0) calls name=%d phone=%d, want 2/0", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "姓名必填", 0)
		formRulesCheckField(t, tt, "姓名", false, "请输入姓名")
		formBlurExpectErrors(t, inst, []string{"", ""})
		if submits != 0 || failed != 0 {
			t.Fatalf("显式校验不应调用提交/失败回调: submits=%d failed=%d", submits, failed)
		}

		// 手机失焦：Pattern 失败；姓名仍保持通过/不重算。
		formBlurClickInput(t, tt, "手机号")
		formBlurLeave(t, tt)
		if nameCalls != 2 || phoneCalls != 1 {
			t.Fatalf("手机失焦 calls name=%d phone=%d, want 2/1", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "手机号格式不正确", 1)
		formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
		formBlurExpectErrors(t, inst, []string{"", "手机号格式不正确"})

		// 改成合法手机号：错误保留；ValidateFields 立即校验全部并通过并清错。
		phone.Set("13800138000")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "手机号格式不正确", 1)
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("ValidateFields()=%v, want nil", got)
		}
		formBlurFrames(tt)
		if nameCalls != 3 || phoneCalls != 2 {
			t.Fatalf("ValidateFields calls name=%d phone=%d, want 3/2", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "手机号格式不正确", 0)
		formRulesCheckField(t, tt, "手机号", false, "请输入手机号")
		formBlurExpectErrors(t, inst, []string{"", ""})
		if submits != 0 || failed != 0 {
			t.Fatalf("ValidateFields 不应调用提交/失败回调: submits=%d failed=%d", submits, failed)
		}

		// 改回非法值：ValidateField(1) 立即校验单项并写错，不动姓名。
		phone.Set("123")
		formBlurFrames(tt)
		if got := inst.ValidateField(1); got != "手机号格式不正确" {
			t.Fatalf("ValidateField(1)=%q, want 手机号格式不正确", got)
		}
		formBlurFrames(tt)
		if nameCalls != 3 || phoneCalls != 3 {
			t.Fatalf("ValidateField(1) calls name=%d phone=%d, want 3/3", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "手机号格式不正确", 1)
		formRulesCheckField(t, tt, "手机号", true, "手机号格式不正确")
		formBlurExpectErrors(t, inst, []string{"", "手机号格式不正确"})

		// ValidateFields 立即返回全部失败项（仅手机），并按序号覆盖失焦结果。
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"手机号格式不正确"}) {
			t.Fatalf("ValidateFields()=%v, want [手机号格式不正确]", got)
		}
		formBlurFrames(tt)
		if nameCalls != 4 || phoneCalls != 4 {
			t.Fatalf("再次 ValidateFields calls name=%d phone=%d, want 4/4", nameCalls, phoneCalls)
		}
		formBlurExpectCount(t, tt, "手机号格式不正确", 1)
		formBlurExpectErrors(t, inst, []string{"", "手机号格式不正确"})
		if submits != 0 || failed != 0 {
			t.Fatalf("显式校验不应调用提交/失败回调: submits=%d failed=%d", submits, failed)
		}
	})

	t.Run("submit-footer-submit-callbacks", func(t *testing.T) {
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		submits, failed := 0, 0
		var validatedCalls [][]string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 460, func() {
			Form([]FormItemConfig{
				{
					Label: "A字段", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("A输入")) },
				},
				{
					Label: "B字段", Help: "B帮助",
					Rules: []FormRule{{Required: true, Message: "B必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() { Input(b, InputPlaceholder("B输入")) },
				},
			},
				FormController(inst),
				FormValidateTriggerOnBlur(),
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

		// 先 A 失焦：仅 A 写错，不触发任何提交/失败回调。
		formBlurClickInput(t, tt, "A字段")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectCount(t, tt, "B必填", 0)
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
		if aCalls != 1 || bCalls != 0 || submits != 0 || failed != 0 || len(validatedCalls) != 0 {
			t.Fatalf("失焦后状态 a=%d b=%d submits=%d failed=%d validated=%v",
				aCalls, bCalls, submits, failed, validatedCalls)
		}

		// 点击提交：立即校验全部（不短路），失败回调各一次，明细按 items 顺序。
		formBlurClick(t, tt, "提交")
		if submits != 0 || failed != 1 || len(validatedCalls) != 1 {
			t.Fatalf("首次失败提交 submits=%d failed=%d validated=%v, want 0/1/1组", submits, failed, validatedCalls)
		}
		if !slices.Equal(validatedCalls[0], []string{"A必填", "B必填"}) {
			t.Fatalf("首次失败明细=%v, want [A必填 B必填]", validatedCalls[0])
		}
		if aCalls != 2 || bCalls != 1 {
			t.Fatalf("首次失败提交 calls a=%d b=%d, want 2/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectCount(t, tt, "B必填", 1)
		formRulesCheckField(t, tt, "A字段", true, "A必填")
		formRulesCheckField(t, tt, "B字段", true, "B必填")
		formBlurExpectErrors(t, inst, []string{"A必填", "B必填"})

		// 只改 A：旧错保留；再次提交 A 过、B 失败 → A 清错、失败明细只含 B。
		a.Set("已填A")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurClick(t, tt, "提交")
		if submits != 0 || failed != 2 || len(validatedCalls) != 2 {
			t.Fatalf("第二次失败提交 submits=%d failed=%d validated=%v, want 0/2/2组", submits, failed, validatedCalls)
		}
		if !slices.Equal(validatedCalls[1], []string{"B必填"}) {
			t.Fatalf("第二次失败明细=%v, want [B必填]", validatedCalls[1])
		}
		if aCalls != 3 || bCalls != 2 {
			t.Fatalf("第二次失败提交 calls a=%d b=%d, want 3/2", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 0)
		formBlurExpectCount(t, tt, "B必填", 1)
		formRulesCheckField(t, tt, "A字段", false, "A帮助")
		formRulesCheckField(t, tt, "B字段", true, "B必填")
		formBlurExpectErrors(t, inst, []string{"", "B必填"})

		// 再改 B：成功提交清错并调用 OnSubmit 一次；失败回调不重复。
		b.Set("已填B")
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "B必填", 1)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 2 || len(validatedCalls) != 2 {
			t.Fatalf("成功提交 submits=%d failed=%d validated=%d组, want 1/2/2组", submits, failed, len(validatedCalls))
		}
		if aCalls != 4 || bCalls != 3 {
			t.Fatalf("成功提交 calls a=%d b=%d, want 4/3", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "B必填", 0)
		formRulesCheckField(t, tt, "A字段", false, "A帮助")
		formRulesCheckField(t, tt, "B字段", false, "B帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
	})

	t.Run("legacy-footer-auto-submit", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls, submits, failed, validated := 0, 0, 0, 0
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "旧页脚字段", Help: "旧页脚帮助",
				Rules: []FormRule{{Required: true, Message: "旧页脚必填"}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Input(val, InputPlaceholder("旧页脚输入")) },
			}},
				FormValidateTriggerOnBlur(),
				FormFooter(func() {
					Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "旧页脚字段")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "旧页脚必填", 1)
		if valueCalls != 1 || submits != 0 || failed != 0 || validated != 0 {
			t.Fatalf("失焦后 calls=%d submits=%d failed=%d validated=%d, want 1/0/0/0",
				valueCalls, submits, failed, validated)
		}
		formBlurClick(t, tt, "提交")
		if submits != 0 || failed != 1 || validated != 1 || valueCalls != 2 {
			t.Fatalf("旧式 footer 失败提交 submits=%d failed=%d validated=%d calls=%d, want 0/1/1/2",
				submits, failed, validated, valueCalls)
		}
		formBlurExpectCount(t, tt, "旧页脚必填", 1)
		val.Set("已填")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || validated != 1 || valueCalls != 3 {
			t.Fatalf("旧式 footer 成功提交 submits=%d failed=%d validated=%d calls=%d, want 1/1/1/3",
				submits, failed, validated, valueCalls)
		}
		formBlurExpectCount(t, tt, "旧页脚必填", 0)
		formRulesCheckField(t, tt, "旧页脚字段", false, "旧页脚帮助")
	})
}

// TestFormValidateTriggerOnBlurResetFields：失焦错误经 ResetFields 清空后帮助
// 恢复；之后值变化仍不显示错误，下一次失焦或显式校验/提交才重新显示；重置
// 本身不读 Value、不调用提交回调。
func TestFormValidateTriggerOnBlurResetFields(t *testing.T) {
	val := ui.NewSignal("")
	valueCalls, submits, failed := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{{
			Label: "重置字段", Help: "重置帮助",
			Rules: []FormRule{{Required: true, Message: "重置必填"}},
			Value: func() string { valueCalls++; return val.Get() },
			Child: func() { Input(val, InputPlaceholder("重置输入")) },
		}},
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

	// 1. 失焦失败 → 显示规则错误。
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	formBlurExpectCount(t, tt, "重置必填", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置必填")
	formBlurExpectErrors(t, inst, []string{"重置必填"})
	if valueCalls != 1 {
		t.Fatalf("首次失焦 Value=%d, want 1", valueCalls)
	}

	// 2. 重置：错误清除、帮助恢复、快照清空；不读 Value、不调用回调。
	formBlurClick(t, tt, "重置")
	formBlurExpectCount(t, tt, "重置必填", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	formBlurExpectErrors(t, inst, []string{""})
	if valueCalls != 1 || submits != 0 || failed != 0 {
		t.Fatalf("ResetFields 后 calls=%d submits=%d failed=%d, want 1/0/0", valueCalls, submits, failed)
	}

	// 3. 重置后聚焦键入合法值：不显示错误；下一次失焦通过、仍不显示错误。
	formBlurClickInput(t, tt, "重置字段")
	tt.Type("x")
	formBlurFrames(tt)
	if val.Get() != "x" {
		t.Fatalf("键入后值=%q, want x", val.Get())
	}
	formBlurExpectCount(t, tt, "重置必填", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	if valueCalls != 1 {
		t.Fatalf("重置后键入不应读 Value: calls=%d", valueCalls)
	}
	formBlurLeave(t, tt)
	if valueCalls != 2 {
		t.Fatalf("重置后失焦 Value=%d, want 2", valueCalls)
	}
	formBlurExpectCount(t, tt, "重置必填", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	formBlurExpectErrors(t, inst, []string{""})

	// 4. 值清空后再次失焦 → 错误重新显示；重置清空。
	val.Set("")
	formBlurFrames(tt)
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	if valueCalls != 3 {
		t.Fatalf("再次失焦 Value=%d, want 3", valueCalls)
	}
	formBlurExpectCount(t, tt, "重置必填", 1)
	formBlurExpectErrors(t, inst, []string{"重置必填"})
	formBlurClick(t, tt, "重置")
	formBlurExpectCount(t, tt, "重置必填", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	formBlurExpectErrors(t, inst, []string{""})
	if valueCalls != 3 {
		t.Fatalf("重置不应读 Value: calls=%d", valueCalls)
	}

	// 5. 重置后下一次显式校验/提交立即重新显示（无需失焦）。
	formBlurClick(t, tt, "提交")
	if failed != 1 || submits != 0 || valueCalls != 4 {
		t.Fatalf("提交失败 failed=%d submits=%d calls=%d, want 1/0/4", failed, submits, valueCalls)
	}
	formBlurExpectCount(t, tt, "重置必填", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置必填")
	formBlurExpectErrors(t, inst, []string{"重置必填"})

	formBlurClick(t, tt, "重置")
	formBlurExpectCount(t, tt, "重置必填", 0)
	formBlurExpectErrors(t, inst, []string{""})
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"重置必填"}) {
		t.Fatalf("重置后 ValidateFields()=%v, want [重置必填]", got)
	}
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "重置必填", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置必填")
	formBlurExpectErrors(t, inst, []string{"重置必填"})
	if valueCalls != 5 || failed != 1 || submits != 0 {
		t.Fatalf("显式校验 calls=%d failed=%d submits=%d, want 5/1/0", valueCalls, failed, submits)
	}

	// 6. 再次重置后，下一次失焦重新显示；随后改值不清错，再失焦通过清错。
	formBlurClick(t, tt, "重置")
	formBlurExpectErrors(t, inst, []string{""})
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	if valueCalls != 6 {
		t.Fatalf("重置后再失焦 calls=%d, want 6", valueCalls)
	}
	formBlurExpectCount(t, tt, "重置必填", 1)
	formBlurExpectErrors(t, inst, []string{"重置必填"})
	val.Set("ok")
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "重置必填", 1)
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	if valueCalls != 7 {
		t.Fatalf("合法值再失焦 calls=%d, want 7", valueCalls)
	}
	formBlurExpectCount(t, tt, "重置必填", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	formBlurExpectErrors(t, inst, []string{""})
	if submits != 0 || failed != 1 {
		t.Fatalf("失焦/重置不应调用提交回调: submits=%d failed=%d", submits, failed)
	}
}

// TestFormValidateTriggerOnBlurPopupOverlayNoEarlyValidation：弹层探针契约。
// 打开 Popup（Picker 或带可聚焦输入的自定义内容）时 MyGo 会把进入 Modal 浮层的
// 焦点移动报告为行根 OnFocusLeave，但回调时 ui.Context.FocusInOverlay() 为 true，
// 本实现视为尚未离开字段：不校验/不读 Value/不置错；弹层内改值也不校验；取消/
// 关闭后焦点归还触发元素，之后真实移出字段才校验当前值。
func TestFormValidateTriggerOnBlurPopupOverlayNoEarlyValidation(t *testing.T) {
	t.Run("picker-popup-cancel-and-mask-close", func(t *testing.T) {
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
				Child: func() { Button("选择城市", ButtonOnClick(func() { open.Set(true) })) },
			}}, FormValidateTriggerOnBlur(), FormController(inst))
			Popup(open, func() {
				Picker(cityIndex, []string{"北京", "上海", "广州"},
					PickerTitle("城市选择"), PickerOnClose(func() { open.Set(false) }))
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurExpectCount(t, tt, "城市帮助", 1)
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 打开 Picker 弹层：过早 OnFocusLeave 被 FocusInOverlay 拦截，不校验。
		formBlurClick(t, tt, "选择城市")
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("点击触发器后 Picker Popup 应打开")
		}
		if valueCalls != 0 {
			t.Fatalf("打开弹层不应失焦校验: valueCalls=%d", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 取消：弹层关闭、焦点归还触发按钮；仍未校验。
		formBlurClick(t, tt, "取消")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("取消后 Picker Popup 应关闭")
		}
		if !tt.Focused("选择城市") {
			t.Fatal("取消关闭后退场结束应把焦点归还触发按钮")
		}
		if valueCalls != 0 {
			t.Fatalf("取消不应触发失焦校验: valueCalls=%d", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 关闭后真正移出字段：才按当前值校验并显示必填错误。
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("关闭后移出字段 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 1)
		formBlurExpectErrors(t, inst, []string{"请选择城市"})
		if tt.HasText("城市帮助") {
			t.Fatal("规则错误显示时城市帮助应让位")
		}

		// 已有错误时再次打开：仍不额外校验/不改快照；遮罩关闭归还焦点。
		formBlurClick(t, tt, "选择城市")
		formBlurWait(tt)
		if !open.Get() || valueCalls != 1 {
			t.Fatalf("再次打开弹层: open=%v valueCalls=%d, want true/1", open.Get(), valueCalls)
		}
		tt.ClickAt(ui.Point{X: 195, Y: 20})
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("点击遮罩后 Picker Popup 应关闭")
		}
		if !tt.Focused("选择城市") {
			t.Fatal("遮罩关闭后焦点应归还触发按钮")
		}
		if valueCalls != 1 {
			t.Fatalf("遮罩关闭不应校验: valueCalls=%d", valueCalls)
		}
		formBlurExpectErrors(t, inst, []string{"请选择城市"})

		// 值变化（模拟弹层内已选）不清旧错；再移出字段才校验并通过清错。
		chosen.Set(true)
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "请选择城市", 1)
		formBlurExpectErrors(t, inst, []string{"请选择城市"})
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("第二次真实失焦 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "请选择城市", 0)
		formBlurExpectCount(t, tt, "城市帮助", 1)
		formBlurExpectErrors(t, inst, []string{""})
	})

	t.Run("custom-popup-focusable-input", func(t *testing.T) {
		open := ui.NewSignal(false)
		val := ui.NewSignal("")
		valueCalls, validatorCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 500, func() {
			Form([]FormItemConfig{{
				Label: "弹层字段", Help: "弹层帮助",
				Rules: []FormRule{{Validator: func(v string) string {
					validatorCalls++
					if v == "" {
						return "弹层规则错误"
					}
					return ""
				}}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Button("打开弹层", ButtonOnClick(func() { open.Set(true) })) },
			}}, FormValidateTriggerOnBlur(), FormController(inst))
			Popup(open, func() {
				ui.Column().Children(func() {
					Input(val, InputPlaceholder("弹层输入"))
					Button("关闭弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurExpectCount(t, tt, "弹层帮助", 1)
		formBlurExpectErrors(t, inst, []string{""})

		// 打开弹层：焦点自动进入弹层输入，不校验。
		formBlurClick(t, tt, "打开弹层")
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("点击触发器后自定义 Popup 应打开")
		}
		if valueCalls != 0 || validatorCalls != 0 {
			t.Fatalf("打开弹层不应校验: value=%d validator=%d", valueCalls, validatorCalls)
		}
		formBlurExpectErrors(t, inst, []string{""})

		// 在弹层输入框键入：只改应用值，不校验/不置错。
		formBlurClick(t, tt, "弹层输入")
		tt.Type("abc")
		formBlurFrames(tt)
		if val.Get() != "abc" {
			t.Fatalf("弹层输入后值=%q, want abc", val.Get())
		}
		if valueCalls != 0 || validatorCalls != 0 {
			t.Fatalf("弹层内键入不应校验: value=%d validator=%d", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "弹层规则错误", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 关闭弹层：焦点归还触发按钮；关闭本身不校验。
		formBlurClick(t, tt, "关闭弹层")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("点击关闭后自定义 Popup 应关闭")
		}
		if !tt.Focused("打开弹层") {
			t.Fatal("弹层关闭后焦点应归还触发按钮")
		}
		if valueCalls != 0 || validatorCalls != 0 {
			t.Fatalf("关闭弹层不应校验: value=%d validator=%d", valueCalls, validatorCalls)
		}
		formBlurExpectErrors(t, inst, []string{""})

		// 此后真实移出字段：按当前弹层内改后的值 "abc" 校验通过。
		formBlurLeave(t, tt)
		if valueCalls != 1 || validatorCalls != 1 {
			t.Fatalf("关闭后移出字段 value=%d validator=%d, want 1/1", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "弹层规则错误", 0)
		formBlurExpectErrors(t, inst, []string{""})
		formBlurExpectCount(t, tt, "弹层帮助", 1)

		// 清空值后重开：打开/关闭都不校验；关闭后再移出才显示错误。
		val.Set("")
		formBlurFrames(tt)
		formBlurClick(t, tt, "打开弹层")
		formBlurWait(tt)
		if valueCalls != 1 || validatorCalls != 1 {
			t.Fatalf("再次打开不应校验: value=%d validator=%d, want 1/1", valueCalls, validatorCalls)
		}
		formBlurExpectErrors(t, inst, []string{""})
		formBlurClick(t, tt, "关闭弹层")
		formBlurWait(tt)
		if valueCalls != 1 || validatorCalls != 1 {
			t.Fatalf("再次关闭不应校验: value=%d validator=%d, want 1/1", valueCalls, validatorCalls)
		}
		formBlurExpectErrors(t, inst, []string{""})
		formBlurLeave(t, tt)
		if valueCalls != 2 || validatorCalls != 2 {
			t.Fatalf("再次移出字段 value=%d validator=%d, want 2/2", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "弹层规则错误", 1)
		formBlurExpectErrors(t, inst, []string{"弹层规则错误"})

		// 错误显示中在弹层内改为合法值：不清旧错/不重算；关闭后移出才清错。
		formBlurClick(t, tt, "打开弹层")
		formBlurWait(tt)
		formBlurExpectCount(t, tt, "弹层规则错误", 1)
		formBlurClick(t, tt, "弹层输入")
		tt.Type("x")
		formBlurFrames(tt)
		if val.Get() != "x" {
			t.Fatalf("弹层内改值=%q, want x", val.Get())
		}
		formBlurExpectCount(t, tt, "弹层规则错误", 1)
		formBlurExpectErrors(t, inst, []string{"弹层规则错误"})
		if valueCalls != 2 || validatorCalls != 2 {
			t.Fatalf("弹层内改值不应校验: value=%d validator=%d, want 2/2", valueCalls, validatorCalls)
		}
		formBlurClick(t, tt, "关闭弹层")
		formBlurWait(tt)
		formBlurExpectCount(t, tt, "弹层规则错误", 1)
		formBlurExpectErrors(t, inst, []string{"弹层规则错误"})
		formBlurLeave(t, tt)
		if valueCalls != 3 || validatorCalls != 3 {
			t.Fatalf("关闭后移出 value=%d validator=%d, want 3/3", valueCalls, validatorCalls)
		}
		formBlurExpectCount(t, tt, "弹层规则错误", 0)
		formBlurExpectErrors(t, inst, []string{""})
		formBlurExpectCount(t, tt, "弹层帮助", 1)
	})

	t.Run("form-inside-popup-sibling-fields", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 540, func() {
			Button("打开表单弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				Form([]FormItemConfig{
					{
						Label: "弹层字段A", Help: "弹层帮助A",
						Rules: []FormRule{{Required: true, Message: "弹层A必填"}},
						Value: func() string { aCalls++; return a.Get() },
						Child: func() { Input(a, InputPlaceholder("弹层A输入")) },
					},
					{
						Label: "弹层字段B", Help: "弹层帮助B",
						Rules: []FormRule{{Required: true, Message: "弹层B必填"}},
						Value: func() string { bCalls++; return b.Get() },
						Child: func() { Input(b, InputPlaceholder("弹层B输入")) },
					},
				}, FormController(inst), FormValidateTriggerOnBlur())
				Button("关闭表单弹层", ButtonOnClick(func() { open.Set(false) }))
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		// 打开弹层：初始聚焦进入第一个字段，不校验/不显示规则错误。
		formBlurClick(t, tt, "打开表单弹层")
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("点击后含 Form 的 Popup 应打开")
		}
		if aCalls != 0 || bCalls != 0 {
			t.Fatalf("打开弹层不应校验: a=%d b=%d, want 0/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 0)
		formBlurExpectCount(t, tt, "弹层B必填", 0)
		formBlurExpectErrors(t, inst, []string{"", ""})
		if !formRulesField(t, tt, "弹层字段A").Focused {
			t.Fatal("打开弹层后焦点应自动进入第一个字段 A")
		}
		// Form 在弹层内：FocusInOverlay 恒真，但焦点从 A 移到同 Form 的字段 B
		// 时仍在另一字段行根内 → A 是真实失焦并校验；B 尚未失焦不校验。
		formBlurClickInput(t, tt, "弹层字段B")
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("弹层内切换字段 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurExpectCount(t, tt, "弹层B必填", 0)
		formRulesCheckField(t, tt, "弹层字段A", true, "弹层A必填")
		formRulesCheckField(t, tt, "弹层字段B", false, "弹层帮助B")
		formBlurExpectErrors(t, inst, []string{"弹层A必填", ""})

		// 从 B 切回 A：B 失焦校验；A 旧错保留（尚未再次失焦）。
		formBlurClickInput(t, tt, "弹层字段A")
		if aCalls != 1 || bCalls != 1 {
			t.Fatalf("弹层内切回字段 calls a=%d b=%d, want 1/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurExpectCount(t, tt, "弹层B必填", 1)
		formRulesCheckField(t, tt, "弹层字段B", true, "弹层B必填")
		formBlurExpectErrors(t, inst, []string{"弹层A必填", "弹层B必填"})

		// 在字段 A 键入合法值：不清旧错/不重算；再切到 B 时 A 重新失焦通过清错，
		// B 旧错保留。
		tt.Type("甲")
		formBlurFrames(tt)
		if a.Get() != "甲" {
			t.Fatalf("键入后字段 A=%q, want 甲", a.Get())
		}
		if aCalls != 1 {
			t.Fatalf("键入不应重算 A: aCalls=%d, want 1", aCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 1)
		formBlurClickInput(t, tt, "弹层字段B")
		if aCalls != 2 || bCalls != 1 {
			t.Fatalf("字段 A 清错失焦 calls a=%d b=%d, want 2/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "弹层A必填", 0)
		formBlurExpectCount(t, tt, "弹层B必填", 1)
		formRulesCheckField(t, tt, "弹层字段A", false, "弹层帮助A")
		formBlurExpectErrors(t, inst, []string{"", "弹层B必填"})

		// 关闭弹层：焦点归还打开按钮，不额外校验；保活 Popup 未卸载 Form，
		// 已保存的 B 错误快照保留（整 Form 重建才归零，另见 Dynamic/主题/显隐测试）。
		formBlurClick(t, tt, "关闭表单弹层")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("关闭后含 Form 的 Popup 应关闭")
		}
		if aCalls != 2 || bCalls != 1 {
			t.Fatalf("关闭弹层不应额外校验: a=%d b=%d, want 2/1", aCalls, bCalls)
		}
		if !tt.Focused("打开表单弹层") {
			t.Fatal("关闭含 Form 的弹层后焦点应归还打开按钮")
		}
		formBlurExpectErrors(t, inst, []string{"", "弹层B必填"})
	})
}

// TestFormValidateTriggerOnBlurInlineSelectorFocusMoves：行内 Selector（非弹层）
// 的可聚焦选项行在字段行根内；点击/方向键在选项间移动焦点不触发失焦校验；
// 选项值变化不清旧错；Tab 移出字段才校验当前值，错误清除后再移动不误报。
func TestFormValidateTriggerOnBlurInlineSelectorFocusMoves(t *testing.T) {
	sel := ui.NewSignal(-1)
	items := []string{"甲味", "乙味", "丙味"}
	valueCalls := 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 440, func() {
		Form([]FormItemConfig{{
			Label: "口味", Help: "口味帮助",
			Rules: []FormRule{{Required: true, Message: "口味必填"}},
			Value: func() string {
				valueCalls++
				if sel.Get() < 0 {
					return ""
				}
				return items[sel.Get()]
			},
			Child: func() { Selector(sel, items) },
		}}, FormController(inst), FormValidateTriggerOnBlur())
		Button("外部按钮", ButtonOnClick(func() {}))
		formBlurBlank()
	})
	formBlurExpectCount(t, tt, "口味帮助", 1)
	formBlurExpectErrors(t, inst, []string{""})

	// 聚焦首个选项（未选择）：不校验。
	if err := tt.Focus("甲味"); err != nil {
		t.Fatalf("聚焦甲味失败: %v", err)
	}
	formBlurFrames(tt)
	if sel.Get() != -1 || valueCalls != 0 {
		t.Fatalf("仅聚焦选项不应选择/校验: sel=%d valueCalls=%d", sel.Get(), valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 0)

	// Tab 在行内选项间移动（甲→乙→丙）：不触发失焦校验。
	tt.Key(0, ui.KeyTab)
	formBlurFrames(tt)
	if !tt.Focused("乙味") || valueCalls != 0 {
		t.Fatalf("Tab 应移到乙味且不校验: focused乙=%v valueCalls=%d", tt.Focused("乙味"), valueCalls)
	}
	tt.Key(0, ui.KeyTab)
	formBlurFrames(tt)
	if !tt.Focused("丙味") || valueCalls != 0 {
		t.Fatalf("Tab 应移到丙味且不校验: focused丙=%v valueCalls=%d", tt.Focused("丙味"), valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 0)
	formBlurExpectErrors(t, inst, []string{""})

	// 再 Tab 到行外按钮：真实失焦，当前值空 → 必填错误。
	tt.Key(0, ui.KeyTab)
	formBlurFrames(tt)
	if !tt.Focused("外部按钮") {
		t.Fatal("Tab 应移到行外外部按钮")
	}
	if valueCalls != 1 {
		t.Fatalf("Tab 移出字段应校验一次: valueCalls=%d, want 1", valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 1)
	formBlurExpectErrors(t, inst, []string{"口味必填"})
	if tt.HasText("口味帮助") {
		t.Fatal("规则错误显示时口味帮助应让位")
	}

	// 点击选项设值：只改值不清旧错；移出字段才重新评估通过。
	formBlurClick(t, tt, "甲味")
	if sel.Get() != 0 {
		t.Fatalf("点击甲味后 sel=%d, want 0", sel.Get())
	}
	if valueCalls != 1 {
		t.Fatalf("点击选项不应校验: valueCalls=%d, want 1", valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 1)
	formBlurExpectErrors(t, inst, []string{"口味必填"})
	formBlurClick(t, tt, "外部按钮")
	if valueCalls != 2 {
		t.Fatalf("选项改值后移出字段 Value=%d, want 2", valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 0)
	formBlurExpectCount(t, tt, "口味帮助", 1)
	formBlurExpectErrors(t, inst, []string{""})

	// 再次在选项间点击切换（乙→丙）：仍在字段行内，不校验；移出后才校验。
	formBlurClick(t, tt, "乙味")
	if sel.Get() != 1 {
		t.Fatalf("点击乙味后 sel=%d, want 1", sel.Get())
	}
	formBlurClick(t, tt, "丙味")
	if sel.Get() != 2 {
		t.Fatalf("点击丙味后 sel=%d, want 2", sel.Get())
	}
	if valueCalls != 2 {
		t.Fatalf("行内选项切换不应校验: valueCalls=%d, want 2", valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 0)
	formBlurExpectErrors(t, inst, []string{""})
	formBlurClick(t, tt, "外部按钮")
	if valueCalls != 3 {
		t.Fatalf("行内切换后移出字段 Value=%d, want 3", valueCalls)
	}
	formBlurExpectCount(t, tt, "口味必填", 0)
	formBlurExpectErrors(t, inst, []string{""})
}

// TestFormValidateTriggerOnBlurFocusVariants：点击其它字段/按钮/空白/Tab/窗口
// 失焦均触发行根失焦校验；同一行内 ExtraContent 按钮等可聚焦子项移动不触发；
// 无规则项与 Disabled 字段不产生失焦校验；失焦不触发提交回调。
func TestFormValidateTriggerOnBlurFocusVariants(t *testing.T) {
	t.Run("click-other-field", func(t *testing.T) {
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{
				{
					Label: "甲字段", Help: "甲帮助",
					Rules: []FormRule{{Required: true, Message: "甲必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("甲输入")) },
				},
				{
					Label: "乙字段", Help: "乙帮助",
					Rules: []FormRule{{Required: true, Message: "乙必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() { Input(b, InputPlaceholder("乙输入")) },
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "甲字段")
		formBlurClickInput(t, tt, "乙字段")
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("点击另一字段 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formBlurExpectCount(t, tt, "乙必填", 0)
		formRulesCheckField(t, tt, "甲字段", true, "甲必填")
		formRulesCheckField(t, tt, "乙字段", false, "乙帮助")
		formBlurExpectErrors(t, inst, []string{"甲必填", ""})
		formBlurLeave(t, tt)
		if aCalls != 1 || bCalls != 1 {
			t.Fatalf("乙失焦后 calls a=%d b=%d, want 1/1", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formBlurExpectCount(t, tt, "乙必填", 1)
		formBlurExpectErrors(t, inst, []string{"甲必填", "乙必填"})
	})

	t.Run("click-button-and-blank", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls, submits, failed := 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "甲字段", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Input(val, InputPlaceholder("甲输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur(),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
			Button("外部按钮", ButtonOnClick(func() {}))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "甲字段")
		formBlurClick(t, tt, "外部按钮")
		if valueCalls != 1 || !tt.Focused("外部按钮") {
			t.Fatalf("点击外部按钮应失焦校验: value=%d focusedBtn=%v", valueCalls, tt.Focused("外部按钮"))
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formRulesCheckField(t, tt, "甲字段", true, "甲必填")
		formBlurExpectErrors(t, inst, []string{"甲必填"})
		// 再聚焦后点空白：再次校验，错误仍只显示一次。
		formBlurClickInput(t, tt, "甲字段")
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("点空白失焦 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formBlurExpectErrors(t, inst, []string{"甲必填"})
		if submits != 0 || failed != 0 {
			t.Fatalf("失焦/点普通按钮不应调用提交回调: submits=%d failed=%d", submits, failed)
		}
	})

	t.Run("tab-out", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls := 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "甲字段", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Input(val, InputPlaceholder("甲输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur())
			Button("外部按钮", ButtonOnClick(func() {}))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "甲字段")
		tt.Key(0, ui.KeyTab)
		formBlurFrames(tt)
		if !tt.Focused("外部按钮") {
			t.Fatal("Tab 应把焦点移到外部按钮")
		}
		if valueCalls != 1 {
			t.Fatalf("Tab 移出字段 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formRulesCheckField(t, tt, "甲字段", true, "甲必填")
		formBlurExpectErrors(t, inst, []string{"甲必填"})
	})

	t.Run("window-blur", func(t *testing.T) {
		val := ui.NewSignal("")
		valueCalls := 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "甲字段", Help: "甲帮助",
				Rules: []FormRule{{Required: true, Message: "甲必填"}},
				Value: func() string { valueCalls++; return val.Get() },
				Child: func() { Input(val, InputPlaceholder("甲输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "甲字段")
		if valueCalls != 0 {
			t.Fatalf("聚焦不应校验: valueCalls=%d", valueCalls)
		}
		tt.SetFocused(false)
		formBlurFrames(tt)
		if valueCalls != 1 {
			t.Fatalf("窗口失焦 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formRulesCheckField(t, tt, "甲字段", true, "甲必填")
		formBlurExpectErrors(t, inst, []string{"甲必填"})
		// 窗口收回焦点不触发额外校验；再点空白才再次失焦。
		tt.SetFocused(true)
		formBlurFrames(tt)
		if valueCalls != 1 {
			t.Fatalf("窗口收回焦点不应重复校验: valueCalls=%d", valueCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("窗口恢复后点空白 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "甲必填", 1)
	})

	t.Run("same-row-extra-no-leave", func(t *testing.T) {
		note := ui.NewSignal("")
		valueCalls := 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{{
				Label: "备注", Help: "备注帮助",
				Rules: []FormRule{{Required: true, Message: "备注必填"}},
				Value: func() string { valueCalls++; return note.Get() },
				Child: func() {
					TextArea(note, TextAreaPlaceholder("备注输入"), TextAreaRows(2))
				},
				ExtraContent: func() {
					Button("同行按钮", ButtonOnClick(func() {}))
				},
			}}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		formBlurClick(t, tt, "备注输入")
		// 焦点从 TextArea 移到同一行 ExtraContent 的按钮：仍在行根内，不触发。
		formBlurClick(t, tt, "同行按钮")
		if valueCalls != 0 {
			t.Fatalf("同行内移动不应触发失焦校验: valueCalls=%d", valueCalls)
		}
		formBlurExpectCount(t, tt, "备注必填", 0)
		formRulesCheckField(t, tt, "备注", false, "备注帮助")
		formBlurExpectErrors(t, inst, []string{""})
		// 移出整行才校验。
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("移出整行 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "备注必填", 1)
		formRulesCheckField(t, tt, "备注", true, "备注必填")
		formBlurExpectErrors(t, inst, []string{"备注必填"})
	})

	t.Run("no-rules-and-disabled-not-validated", func(t *testing.T) {
		noRule, disabled := ui.NewSignal(""), ui.NewSignal("")
		noRuleCalls, disabledCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 380, func() {
			Form([]FormItemConfig{
				{
					Label: "无规则", Help: "无规则帮助",
					Value: func() string { noRuleCalls++; return noRule.Get() },
					Child: func() { Input(noRule, InputPlaceholder("无规则输入")) },
				},
				{
					Label: "禁用字段", Help: "禁用帮助",
					Rules: []FormRule{{Required: true, Message: "禁用必填"}},
					Value: func() string { disabledCalls++; return disabled.Get() },
					Child: func() { Input(disabled, InputPlaceholder("禁用输入"), InputDisabled(true)) },
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		// 无规则项：聚焦/失焦不读 Value、不置错（ruleErrs 为 nil 未挂失焦处理）。
		formBlurClickInput(t, tt, "无规则")
		formBlurLeave(t, tt)
		if noRuleCalls != 0 || disabledCalls != 0 {
			t.Fatalf("无规则失焦 calls noRule=%d disabled=%d, want 0/0", noRuleCalls, disabledCalls)
		}
		formRulesCheckField(t, tt, "无规则", false, "无规则帮助")
		formRulesCheckField(t, tt, "禁用字段", false, "禁用帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 禁用字段无法获得焦点：点击其后点空白不产生失焦校验。
		info, ok := tt.AccessByRole(ui.RoleTextField, "禁用字段")
		if !ok {
			t.Fatal("读屏树应仍能定位禁用字段")
		}
		if info.Focusable {
			t.Fatalf("禁用字段不应 Focusable: %+v", info)
		}
		tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if disabledCalls != 0 {
			t.Fatalf("禁用字段不应因失焦读取 Value: disabledCalls=%d", disabledCalls)
		}
		formBlurExpectCount(t, tt, "禁用必填", 0)
		formRulesCheckField(t, tt, "禁用字段", false, "禁用帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
	})
}

// TestFormValidateTriggerOnBlurDuplicateLabelByIndex：重复 Label 的规则错误
// 与快照严格按 items 下标存储；各重复项失焦只评估/显示自己的 index，不串台、
// 不按 Label 合并；改一项值不清它的旧错，再次失焦只清它，另一项错误保留。
func TestFormValidateTriggerOnBlurDuplicateLabelByIndex(t *testing.T) {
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
				Value: func() string { v0Calls++; return v0.Get() },
				Child: func() { Input(v0, InputPlaceholder("输入一")) },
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
				Value: func() string { v1Calls++; return v1.Get() },
				Child: func() { Input(v1, InputPlaceholder("输入二")) },
			},
			{
				Label: "其他字段", Help: "其他帮助",
				Rules: []FormRule{{Required: true, Message: "其他必填"}},
				Value: func() string { otherCalls++; return other.Get() },
				Child: func() { Input(other, InputPlaceholder("其他输入")) },
			},
		}, FormController(inst), FormValidateTriggerOnBlur())
		formBlurBlank()
	})
	fields := formBlurFieldsNamed(tt, "重复字段")
	if len(fields) != 2 {
		t.Fatalf("应有两个同名读屏输入框，实际 %d: %+v", len(fields), tt.AccessAll())
	}
	formBlurExpectErrors(t, inst, []string{"", "", ""})
	if v0Calls != 0 || v1Calls != 0 || otherCalls != 0 {
		t.Fatalf("初始不应读 Value: v0=%d v1=%d other=%d", v0Calls, v1Calls, otherCalls)
	}

	// 点击第二个输入：第一个失焦 → 只评估 idx0，写 idx0 错误/快照。
	formBlurClick(t, tt, "输入一")
	formBlurClick(t, tt, "输入二")
	if v0Calls != 1 || rule0Calls != 1 || v1Calls != 0 || rule1Calls != 0 {
		t.Fatalf("第一项失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 1/1/0/0",
			v0Calls, rule0Calls, v1Calls, rule1Calls)
	}
	formBlurExpectCount(t, tt, "第一项错误", 1)
	formBlurExpectCount(t, tt, "第二项错误", 0)
	formBlurExpectErrors(t, inst, []string{"第一项错误", "", ""})
	fields = formBlurFieldsNamed(tt, "重复字段")
	if len(fields) != 2 || !fields[0].Invalid || fields[0].Description != "第一项错误" ||
		fields[1].Invalid || fields[1].Description != "重复帮助" {
		t.Fatalf("第一项失焦后两同名字段读屏态=%+v, want [Invalid 第一项错误] / [正常 重复帮助]", fields)
	}

	// 点击空白：第二项失焦 → 只评估 idx1，写 idx1 错误；idx0 错误与计数保留。
	formBlurLeave(t, tt)
	if v0Calls != 1 || rule0Calls != 1 || v1Calls != 1 || rule1Calls != 1 {
		t.Fatalf("第二项失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 1/1/1/1",
			v0Calls, rule0Calls, v1Calls, rule1Calls)
	}
	formBlurExpectCount(t, tt, "第一项错误", 1)
	formBlurExpectCount(t, tt, "第二项错误", 1)
	formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误", ""})
	fields = formBlurFieldsNamed(tt, "重复字段")
	if len(fields) != 2 || !fields[0].Invalid || fields[0].Description != "第一项错误" ||
		!fields[1].Invalid || fields[1].Description != "第二项错误" {
		t.Fatalf("第二项失焦后两同名字段读屏态=%+v, want 各自 Invalid/Description", fields)
	}

	// 把第一项改成合法值：旧错保留、不重算；再失焦只清第一项，第二项错误保留。
	formBlurClick(t, tt, "输入一")
	tt.Type("甲")
	formBlurFrames(tt)
	if v0.Get() != "甲" {
		t.Fatalf("键入后第一项值=%q, want 甲", v0.Get())
	}
	if v0Calls != 1 || rule0Calls != 1 {
		t.Fatalf("聚焦改值不应重算第一项: v0=%d rule0=%d, want 1/1", v0Calls, rule0Calls)
	}
	formBlurExpectCount(t, tt, "第一项错误", 1)
	formBlurExpectCount(t, tt, "第二项错误", 1)
	formBlurExpectErrors(t, inst, []string{"第一项错误", "第二项错误", ""})
	formBlurLeave(t, tt)
	if v0Calls != 2 || rule0Calls != 2 || v1Calls != 1 || rule1Calls != 1 {
		t.Fatalf("第一项再次失焦 calls v0=%d rule0=%d v1=%d rule1=%d, want 2/2/1/1",
			v0Calls, rule0Calls, v1Calls, rule1Calls)
	}
	formBlurExpectCount(t, tt, "第一项错误", 0)
	formBlurExpectCount(t, tt, "第二项错误", 1)
	formBlurExpectErrors(t, inst, []string{"", "第二项错误", ""})
	fields = formBlurFieldsNamed(tt, "重复字段")
	if len(fields) != 2 || fields[0].Invalid || fields[0].Description != "重复帮助" ||
		!fields[1].Invalid || fields[1].Description != "第二项错误" {
		t.Fatalf("第一项清错后两同名字段读屏态=%+v, want [正常 重复帮助] / [Invalid 第二项错误]", fields)
	}

	// 第三项（不同 Label）失焦：只写 idx2，不影响两个重复项。
	formBlurClick(t, tt, "其他输入")
	formBlurLeave(t, tt)
	if otherCalls != 1 || v0Calls != 2 || v1Calls != 1 {
		t.Fatalf("其他字段失焦 calls other=%d v0=%d v1=%d, want 1/2/1", otherCalls, v0Calls, v1Calls)
	}
	formBlurExpectCount(t, tt, "其他必填", 1)
	formBlurExpectCount(t, tt, "第一项错误", 0)
	formBlurExpectCount(t, tt, "第二项错误", 1)
	formRulesCheckField(t, tt, "其他字段", true, "其他必填")
	formBlurExpectErrors(t, inst, []string{"", "第二项错误", "其他必填"})
}

// TestFormValidateTriggerOnBlurReentrantSequence：失焦评估的 Validator 内同步
// 重入 FormInstance 方法不死锁；嵌套 ValidateField / ValidateFields / ResetFields
// 的操作序号更大，其清空/通过结果覆盖较早的外层失焦结果——外层失焦错误不写入
// 快照/界面；随后下一次失焦仍可正常校验。
func TestFormValidateTriggerOnBlurReentrantSequence(t *testing.T) {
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
					Value: func() string { valueCalls++; return input.Get() },
					Child: func() { Input(input, InputPlaceholder("重入输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur())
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
				t.Fatalf("重入 %s 后 calls value=%d validator=%d, want %d/%d（失焦评估启动前/内各读一次）",
					method, valueCalls, validatorCalls, wantValue, wantValidator)
			}
			formBlurExpectCount(t, tt, "外层失焦错误", 0)
			formRulesCheckField(t, tt, "重入失焦", false, "重入帮助")
			formBlurExpectErrors(t, inst, []string{""})

			// 下一次失焦：无重入，Validator 通过 → 正常清错/保持通过。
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

// TestFormValidateTriggerOnBlurDynamicRebuild：ui.Dynamic 整 Form 重建（配置
// 切换）创建新 ruleErrs/新绑定，规则错误归零、旧错误不残留、新构建可失焦校验；
// 旧绑定已关闭，迟到的旧行失焦回调不读旧 Value/不写新构建；在 Value 内触发重建
// 时旧失焦评估不污染新构建。
func TestFormValidateTriggerOnBlurDynamicRebuild(t *testing.T) {
	t.Run("dynamic-rebuild-resets-and-old-callback-stale", func(t *testing.T) {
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
						Rules: []FormRule{{Required: true, Message: "动态必填"}},
						Value: func() string { oldCalls++; return val0.Get() },
						Child: func() { Input(val0, InputPlaceholder("动态输入")) },
					}}, FormController(inst), FormValidateTriggerOnBlur())
					return
				}
				Form([]FormItemConfig{{
					Label: "动态字段", Help: "帮助二",
					Rules: []FormRule{{Required: true, Message: "动态必填"}},
					Value: func() string { newCalls++; return val1.Get() },
					Child: func() { Input(val1, InputPlaceholder("动态输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur())
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		if oldBinding == nil {
			t.Fatal("初始构建应绑定控制器")
		}
		formRulesCheckField(t, tt, "动态字段", false, "帮助一")

		// 首次失焦：老构建写错。
		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("首次失焦 calls old=%d new=%d, want 1/0", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formBlurExpectErrors(t, inst, []string{"动态必填"})

		// 重建：新构建归零、帮助二生效、旧错误不残留、旧绑定关闭。
		stage.Set(1)
		formBlurFrames(tt)
		if !oldBinding.closed.Load() {
			t.Fatal("Dynamic 重建后旧绑定应已关闭")
		}
		formBlurExpectCount(t, tt, "动态必填", 0)
		formRulesCheckField(t, tt, "动态字段", false, "帮助二")
		formBlurExpectErrors(t, inst, []string{""})
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("重建本身不应校验: oldCalls=%d newCalls=%d, want 1/0", oldCalls, newCalls)
		}

		// 迟到的旧行失焦回调：旧绑定 closed → 不读旧 Value、不写新绑定/界面。
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		if oldCalls != 1 || newCalls != 0 {
			t.Fatalf("旧迟到回调不应执行: oldCalls=%d newCalls=%d, want 1/0", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 0)
		formBlurExpectErrors(t, inst, []string{""})
		formRulesCheckField(t, tt, "动态字段", false, "帮助二")

		// 新构建正常失焦校验。
		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 1 || newCalls != 1 {
			t.Fatalf("新构建失焦 calls old=%d new=%d, want 1/1", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formRulesCheckField(t, tt, "动态字段", true, "动态必填")
		formBlurExpectErrors(t, inst, []string{"动态必填"})

		// 再次重建回帮助一：错误再次归零、新绑定可失焦校验。
		stage.Set(0)
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "动态必填", 0)
		formRulesCheckField(t, tt, "动态字段", false, "帮助一")
		formBlurExpectErrors(t, inst, []string{""})
		if oldCalls != 1 || newCalls != 1 {
			t.Fatalf("再次重建不应校验: oldCalls=%d newCalls=%d, want 1/1", oldCalls, newCalls)
		}
		formBlurClickInput(t, tt, "动态字段")
		formBlurLeave(t, tt)
		if oldCalls != 2 || newCalls != 1 {
			t.Fatalf("重建回老分支失焦 calls old=%d new=%d, want 2/1", oldCalls, newCalls)
		}
		formBlurExpectCount(t, tt, "动态必填", 1)
		formBlurExpectErrors(t, inst, []string{"动态必填"})
	})

	t.Run("rebuild-during-blur-value", func(t *testing.T) {
		stage := ui.NewSignal(0)
		inst := NewFormInstance()
		oldValue, oldValidator, newValue, newValidator := 0, 0, 0, 0
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 400, func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					Form([]FormItemConfig{{
						Label: "旧动态字段", Help: "旧动态帮助",
						Value: func() string {
							oldValue++
							if oldValue == 1 {
								stage.Set(1)
							}
							return ""
						},
						Rules: []FormRule{{Validator: func(string) string {
							oldValidator++
							return "旧失焦错误"
						}}},
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("旧动态输入")) },
					}}, FormController(inst), FormValidateTriggerOnBlur())
					return
				}
				Form([]FormItemConfig{{
					Label: "新动态字段", Help: "新动态帮助",
					Value: func() string { newValue++; return "" },
					Rules: []FormRule{{Validator: func(string) string {
						newValidator++
						return "新失焦错误"
					}}},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("新动态输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur())
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		formBlurClickInput(t, tt, "旧动态字段")
		formBlurLeave(t, tt)
		formBlurFrames(tt)
		if oldValue != 1 {
			t.Fatalf("旧构建失焦 Value 调用=%d, want 1", oldValue)
		}
		if !oldBinding.closed.Load() {
			t.Fatal("Value 内触发 Dynamic 重建后旧绑定应已关闭")
		}
		if newValue != 0 || newValidator != 0 {
			t.Fatalf("重建后新构建不应在旧失焦评估中被校验: newValue=%d newValidator=%d", newValue, newValidator)
		}
		formBlurExpectCount(t, tt, "旧失焦错误", 0)
		formBlurExpectCount(t, tt, "新失焦错误", 0)
		formRulesCheckField(t, tt, "新动态字段", false, "新动态帮助")
		formBlurExpectErrors(t, inst, []string{""})

		// 旧回调在重建后迟到也不写新构建。
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		if oldValue != 1 || newValue != 0 || newValidator != 0 {
			t.Fatalf("旧迟到回调不应执行/写新构建: oldValue=%d newValue=%d newValidator=%d", oldValue, newValue, newValidator)
		}
		formBlurExpectCount(t, tt, "新失焦错误", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 新构建失焦校验正常（旧 Validator 的调用次数不作强约束：重建可能发生在
		// 旧评估完成前后，但结果绝不落到新构建）。
		_ = oldValidator
		formBlurClickInput(t, tt, "新动态字段")
		formBlurLeave(t, tt)
		if newValue != 1 || newValidator != 1 {
			t.Fatalf("新构建失焦 calls newValue=%d newValidator=%d, want 1/1", newValue, newValidator)
		}
		formBlurExpectCount(t, tt, "新失焦错误", 1)
		formRulesCheckField(t, tt, "新动态字段", true, "新失焦错误")
		formBlurExpectErrors(t, inst, []string{"新失焦错误"})
	})
}

// TestFormValidateTriggerOnBlurThemeAndShowHideRebuild：主题切换（Apply Dark/Light）
// 与 ui.Show 显隐重建整个 Form 时规则错误归零、旧绑定关闭、新构建可正常失焦
// 校验；卸载/主题重建后旧行的迟到失焦回调不读旧 Value、不写旧/新绑定。
func TestFormValidateTriggerOnBlurThemeAndShowHideRebuild(t *testing.T) {
	t.Run("theme-rebuild-resets-and-validates", func(t *testing.T) {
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
					Rules: []FormRule{{Required: true, Message: "主题必填"}},
					Value: func() string { valueCalls++; return val.Get() },
					Child: func() { Input(val, InputPlaceholder("主题输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur())
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		formRulesCheckField(t, tt, "主题字段", false, "主题帮助")

		// 亮色失焦失败。
		formBlurClickInput(t, tt, "主题字段")
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("亮色失焦 Value=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 1)
		formRulesCheckField(t, tt, "主题字段", true, "主题必填")
		formBlurExpectErrors(t, inst, []string{"主题必填"})

		// 切到暗色重建：旧错误归零、旧绑定关闭、新构建帮助恢复。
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
			t.Fatalf("旧迟到回调不应读旧 Value: valueCalls=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 0)
		formBlurExpectErrors(t, inst, []string{""})

		// 暗色下新构建失焦校验正常。
		formBlurClickInput(t, tt, "主题字段")
		formBlurLeave(t, tt)
		if valueCalls != 2 {
			t.Fatalf("暗色失焦 Value=%d, want 2", valueCalls)
		}
		formBlurExpectCount(t, tt, "主题必填", 1)
		formRulesCheckField(t, tt, "主题字段", true, "主题必填")
		formBlurExpectErrors(t, inst, []string{"主题必填"})

		// 切回亮色再次重建：错误再次归零，新构建可失焦校验。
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

	t.Run("show-hide-unmount-rebind-stale", func(t *testing.T) {
		open := ui.NewSignal(true)
		inst := NewFormInstance()
		val := ui.NewSignal("")
		valueCalls := 0
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.Show(open.Get, func() {
				Form([]FormItemConfig{{
					Label: "显隐字段", Help: "显隐帮助",
					Rules: []FormRule{{Required: true, Message: "显隐必填"}},
					Value: func() string { valueCalls++; return val.Get() },
					Child: func() { Input(val, InputPlaceholder("显隐输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur())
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

		// 隐藏：Form 卸载，绑定关闭并立即解绑。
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
		// 迟到的旧行失焦回调：不读旧 Value、不写旧绑定/不 panic/不影响控制器。
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		if valueCalls != 1 {
			t.Fatalf("卸载后旧回调/点击不应再读 Value: valueCalls=%d, want 1", valueCalls)
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("卸载后旧回调不应重新绑定: %v", errs)
		}

		// 重新显示：新构建绑定恢复、初始无错、帮助显示、可失焦校验。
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

// TestFormValidateTriggerOnBlurRequiredMarkCoexist：FormValidateTriggerOnBlur
// 与 FormRequiredMarkStyle 共存：默认星号与文字标记（必填/选填）在失焦前
// 后保持显示与位置，不被规则错误/Invalid 状态影响；点击文字标记仍聚焦字段；
// 失焦校验只写规则错误，标记不消失，读屏不混入标记文本。
func TestFormValidateTriggerOnBlurRequiredMarkCoexist(t *testing.T) {
	t.Run("asterisk-default", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Required: true, Help: "姓名帮助",
				Rules: []FormRule{{Required: true, Message: "姓名必填"}},
				Value: func() string { return val.Get() },
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur())
			formBlurBlank()
		})
		star0, ok := tt.Find("*")
		if !ok {
			t.Fatalf("默认 Asterisk 应显示星号: texts=%q", tt.Texts())
		}
		formRulesCheckField(t, tt, "姓名", false, "姓名帮助")
		formBlurExpectErrors(t, inst, []string{""})
		formBlurClickInput(t, tt, "姓名")
		formBlurLeave(t, tt)
		star1, ok := tt.Find("*")
		if !ok {
			t.Fatal("失焦校验后星号应仍显示")
		}
		formFeedbackNear(t, star1.X, star0.X, 0.5, "星号 X 不因规则错误移动")
		formFeedbackNear(t, star1.Y, star0.Y, 0.5, "星号 Y 不因规则错误移动")
		formBlurExpectCount(t, tt, "姓名必填", 1)
		formRulesCheckField(t, tt, "姓名", true, "姓名必填")
		formBlurExpectErrors(t, inst, []string{"姓名必填"})
		if tt.HasText("姓名帮助") {
			t.Fatal("规则错误显示时帮助应让位，但星号保留")
		}
	})

	t.Run("text-required", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Required: true, Help: "姓名帮助",
				Rules: []FormRule{{Required: true, Message: "姓名必填"}},
				Value: func() string { return val.Get() },
				Child: func() { Input(val, InputPlaceholder("姓名输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur(),
				FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			formBlurBlank()
		})
		mark0 := formFeedbackMustFind(t, tt, "(必填)")
		if formRulesCountText(tt, "(必填)") != 1 {
			t.Fatalf("TextRequired 应显示一次 (必填): texts=%q", tt.Texts())
		}
		// 点击文字标记仍聚焦字段（旧 label 行为），且不产生校验。
		formBlurClick(t, tt, "(必填)")
		if !formRulesField(t, tt, "姓名").Focused {
			t.Fatal("点击文字标记应聚焦字段")
		}
		formBlurExpectCount(t, tt, "姓名必填", 0)
		formBlurExpectErrors(t, inst, []string{""})
		// 真实移出字段：规则错误显示，文字标记仍存在且位置不变。
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "姓名必填", 1)
		formRulesCheckField(t, tt, "姓名", true, "姓名必填")
		formBlurExpectErrors(t, inst, []string{"姓名必填"})
		if formRulesCountText(tt, "(必填)") != 1 {
			t.Fatalf("规则错误显示时文字标记仍应显示一次: texts=%q", tt.Texts())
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
	})

	t.Run("text-optional", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "备注", Required: false, Help: "备注帮助",
				Rules: []FormRule{{Pattern: `^[a-z]+$`, Message: "只能小写"}},
				Value: func() string { return val.Get() },
				Child: func() { Input(val, InputPlaceholder("备注输入")) },
			}}, FormController(inst), FormValidateTriggerOnBlur(),
				FormRequiredMarkStyle(FormRequiredMarkTextOptional))
			formBlurBlank()
		})
		mark0 := formFeedbackMustFind(t, tt, "(选填)")
		if formRulesCountText(tt, "(选填)") != 1 {
			t.Fatalf("TextOptional 应显示一次 (选填): texts=%q", tt.Texts())
		}
		formRulesCheckField(t, tt, "备注", false, "备注帮助")
		val.Set("AB")
		formBlurFrames(tt)
		formBlurClickInput(t, tt, "备注")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "只能小写", 1)
		formRulesCheckField(t, tt, "备注", true, "只能小写")
		formBlurExpectErrors(t, inst, []string{"只能小写"})
		if formRulesCountText(tt, "(选填)") != 1 {
			t.Fatalf("规则错误显示时选填标记仍应显示一次: texts=%q", tt.Texts())
		}
		mark1 := formFeedbackMustFind(t, tt, "(选填)")
		formFeedbackNear(t, mark1.X, mark0.X, 1, "选填标记 X 不因规则错误移动")
		formFeedbackNear(t, mark1.Y, mark0.Y, 1, "选填标记 Y 不因规则错误移动")
		if tt.HasText("备注帮助") {
			t.Fatal("规则错误显示时 Help 应让位，但选填标记保留")
		}
	})
}

// TestFormValidateTriggerOnBlurConcurrentRace：失焦评估进行中并发调用控制器
// （ValidateFields / ValidateField / ResetFields / Submit / Get*）不死锁、
// 不 panic、回调计数不丢失；最终错误快照与 ruleErrs/界面一致；-race 下由本测试
// 与既有 FormInstance 并发测试共同验证。失焦验证本身不调用提交/失败回调。
func TestFormValidateTriggerOnBlurConcurrentRace(t *testing.T) {
	inst := NewFormInstance()
	var valueCalls, validatorCalls, submitCalls, validated, failed, submits atomic.Int64
	var started, timedOut atomic.Bool
	const goroutines, rounds = 4, 20
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{{
			Label: "并发字段", Help: "并发帮助",
			Rules: []FormRule{
				{Required: true, Message: "并发失焦必填"},
				{Validator: func(string) string { validatorCalls.Add(1); return "" }},
			},
			Value: func() string {
				valueCalls.Add(1)
				if started.CompareAndSwap(false, true) {
					// 失焦评估已分配较早序号并停在 Value 内：起 goroutine 并发
					// 操作控制器（它们读出空值、失败、分配更晚序号）。
					var wg sync.WaitGroup
					for g := 0; g < goroutines; g++ {
						wg.Add(1)
						go func() {
							defer wg.Done()
							for i := 0; i < rounds; i++ {
								switch i % 5 {
								case 0:
									if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发失焦必填"}) {
										t.Errorf("并发 ValidateFields()=%v, want [并发失焦必填]", got)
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
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("并发输入")) },
		}},
			FormController(inst),
			FormValidateTriggerOnBlur(),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits.Add(1) }),
			FormOnFinishFailed(func() { failed.Add(1) }),
			FormOnValidateFailed(func([]string) { validated.Add(1) }))
		formBlurBlank()
	})

	formBlurClickInput(t, tt, "并发字段")
	formBlurLeave(t, tt)
	if timedOut.Load() {
		t.Fatal("并发控制器调用未在超时内完成（可能死锁）")
	}
	if valueCalls.Load() == 0 {
		t.Fatal("失焦校验未读取 Value")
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

	tt.Frame()
	errs := inst.GetFieldsError()
	if len(errs) != 1 {
		t.Fatalf("并发结束后 GetFieldsError()=%v, want 长度 1", errs)
	}
	if errs[0] != "" && errs[0] != "并发失焦必填" {
		t.Fatalf("并发结束后快照=%q, want 空串或 并发失焦必填", errs[0])
	}
	shown := tt.HasText("并发失焦必填")
	if shown != (errs[0] != "") {
		t.Fatalf("并发结束后快照与界面不一致: snapshot=%q shown=%v", errs[0], shown)
	}
	if errs[0] != "" {
		formRulesCheckField(t, tt, "并发字段", true, "并发失焦必填")
	} else {
		formRulesCheckField(t, tt, "并发字段", false, "并发帮助")
	}

	// 并发结束后控制器与失焦校验仍可正常使用：立即校验→显示，Reset 清错，
	// 再次失焦重新显示。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发失焦必填"}) {
		t.Fatalf("并发结束后 ValidateFields()=%v, want [并发失焦必填]", got)
	}
	tt.Frame()
	formBlurExpectCount(t, tt, "并发失焦必填", 1)
	formRulesCheckField(t, tt, "并发字段", true, "并发失焦必填")
	formBlurExpectErrors(t, inst, []string{"并发失焦必填"})

	inst.ResetFields()
	tt.Frame()
	formBlurExpectCount(t, tt, "并发失焦必填", 0)
	formRulesCheckField(t, tt, "并发字段", false, "并发帮助")
	formBlurExpectErrors(t, inst, []string{""})

	formBlurClickInput(t, tt, "并发字段")
	formBlurLeave(t, tt)
	formBlurExpectCount(t, tt, "并发失焦必填", 1)
	formRulesCheckField(t, tt, "并发字段", true, "并发失焦必填")
	formBlurExpectErrors(t, inst, []string{"并发失焦必填"})
}

// TestFormValidateTriggerOnBlurOtherFieldEntryAndBoundaries：R17-04 复查的
// 运行时探针锁定。探针结论（与静态推演不同）：
//   - A 已聚焦时点击 B 字段的普通可聚焦 Button（打开 B 的 Popup）→ MyGo 先把
//     焦点移到 B 行按钮（OnFocusLeave 时 FocusInOverlay=false）→ A 正常失焦
//     校验并显示错误；Popup 再打开。
//   - 触屏 tap 同一 Button（FingerDown/FingerUp）→ 同样先聚焦 B 行按钮 → A 正常
//     失焦校验。
//   - 点击 B 字段自绘不可聚焦 Box（OnClick 打开 Popup）→ MyGo 在按下时先清空
//     A 的焦点（OnFocusLeave 时 FocusInOverlay=false）→ A 正常失焦校验并显示
//     错误；Popup 随后打开。R17-04 担心的「A 的 OnFocusLeave 只看到 B 浮层而
//     被跳过」在 MyGo 点击/触屏路径下不成立。
//   - 真正边界：无指针/焦点中转，直接由应用代码打开他字段 Popup（open.Set(true)）
//     时 A 的 OnFocusLeave 只看到焦点进入浮层且不在任何字段行 → 按「尚未离开」
//     跳过；Popup 关闭后焦点归还 A，A 下一次真实移出（或显式校验/提交）才校验。
//   - Form 位于 Popup 内时，焦点移到浮层内的可聚焦非字段目标（footer 非提交
//     按钮）同样被跳过；提交按钮仍立即校验，错误随后显示。
func TestFormValidateTriggerOnBlurOtherFieldEntryAndBoundaries(t *testing.T) {
	t.Run("click-button-trigger-validates-a", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 520, func() {
			Form([]FormItemConfig{
				{
					Label: "字段A", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("A输入")) },
				},
				{
					Label: "字段B", Help: "B帮助",
					Rules: []FormRule{{Required: true, Message: "B必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() {
						Button("打开B弹层按钮", ButtonOnClick(func() { open.Set(true) }))
					},
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			Popup(open, func() {
				ui.Column().Children(func() {
					Input(b, InputPlaceholder("B弹层输入"))
					Button("关闭B弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "字段A")
		formBlurClick(t, tt, "打开B弹层按钮")
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("点击 B 的 Button 触发器后 B Popup 应打开")
		}
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("普通 Button 打开的 B Popup calls a=%d b=%d, want 1/0（A 应先真实失焦校验）", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectCount(t, tt, "B必填", 0)
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
		if !tt.Focused("B弹层输入") {
			t.Fatal("打开后焦点应在 B 弹层输入框")
		}
		formBlurClick(t, tt, "关闭B弹层")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("关闭后 B Popup 应关闭")
		}
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("关闭 B Popup 不应额外校验: a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		if tt.HasText("A帮助") {
			t.Fatal("A 的规则错误应保留，Help 不应恢复")
		}
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
	})

	t.Run("touch-tap-button-trigger-validates-a", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 520, func() {
			Form([]FormItemConfig{
				{
					Label: "字段A", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("A输入")) },
				},
				{
					Label: "字段B", Help: "B帮助",
					Rules: []FormRule{{Required: true, Message: "B必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() {
						Button("打开B弹层按钮", ButtonOnClick(func() { open.Set(true) }))
					},
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			Popup(open, func() {
				ui.Column().Children(func() {
					Input(b, InputPlaceholder("B弹层输入"))
					Button("关闭B弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "字段A")
		r, ok := tt.Find("打开B弹层按钮")
		if !ok {
			t.Fatal("找不到 B 的打开按钮")
		}
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		tt.FingerDown(p)
		tt.FingerUp(p)
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("触屏 tap B 的 Button 后 B Popup 应打开")
		}
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("触屏 tap Button 打开的 B Popup calls a=%d b=%d, want 1/0（A 应先真实失焦校验）", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectCount(t, tt, "B必填", 0)
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
		if !tt.Focused("B弹层输入") {
			t.Fatal("打开后焦点应在 B 弹层输入框")
		}
	})

	t.Run("click-nonfocusable-box-trigger-validates-a", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 520, func() {
			Form([]FormItemConfig{
				{
					Label: "字段A", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("A输入")) },
				},
				{
					Label: "字段B", Help: "B帮助",
					Rules: []FormRule{{Required: true, Message: "B必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() {
						// 自绘不可聚焦打开入口：无 Focusable/Button，仅 OnClick。
						ui.Box().Style(s.Width(180), s.Height(28)).OnClick(func() { open.Set(true) }).Children(func() {
							ui.Text("打开B弹层")
						})
					},
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			Popup(open, func() {
				ui.Column().Children(func() {
					Input(b, InputPlaceholder("B弹层输入"))
					Button("关闭B弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "字段A")
		formBlurClick(t, tt, "打开B弹层")
		formBlurWait(tt)
		if !open.Get() {
			t.Fatal("点击自绘不可聚焦 Box 后 B Popup 应打开")
		}
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("自绘不可聚焦 Box 打开 B Popup calls a=%d b=%d, want 1/0（按下先清空 A 焦点，A 已真实失焦校验）", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectCount(t, tt, "B必填", 0)
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
		if !tt.Focused("B弹层输入") {
			t.Fatal("打开后焦点应在 B 弹层输入框")
		}
		// 关闭后 A 的错误仍在；再次点空白不会重复校验（A 未重新聚焦）。
		formBlurClick(t, tt, "关闭B弹层")
		formBlurWait(tt)
		formBlurLeave(t, tt)
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("关闭/后续点空白不应额外校验: a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
	})

	t.Run("programmatic-open-boundary", func(t *testing.T) {
		open := ui.NewSignal(false)
		a, b := ui.NewSignal(""), ui.NewSignal("")
		aCalls, bCalls := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 520, func() {
			Form([]FormItemConfig{
				{
					Label: "字段A", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("A输入")) },
				},
				{
					Label: "字段B", Help: "B帮助",
					Rules: []FormRule{{Required: true, Message: "B必填"}},
					Value: func() string { bCalls++; return b.Get() },
					Child: func() {
						Button("打开B弹层按钮", ButtonOnClick(func() { open.Set(true) }))
					},
				},
			}, FormController(inst), FormValidateTriggerOnBlur())
			Popup(open, func() {
				ui.Column().Children(func() {
					Input(b, InputPlaceholder("B弹层输入"))
					Button("关闭B弹层", ButtonOnClick(func() { open.Set(false) }))
				})
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "字段A")
		// 应用代码直接打开他字段 Popup：没有指针/焦点中转，A 的 OnFocusLeave
		// 只见焦点进入浮层且不在任何字段行 → 按尚未离开跳过（已登记边界）。
		open.Set(true)
		formBlurWait(tt)
		if !open.Get() || !tt.Focused("B弹层输入") {
			t.Fatalf("程序化打开后状态异常: open=%v popupInputFocused=%v", open.Get(), tt.Focused("B弹层输入"))
		}
		if aCalls != 0 || bCalls != 0 {
			t.Fatalf("程序化打开他字段 Popup 时边界行为改变: a=%d b=%d, want 0/0（跳过，不读 Value）", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 0)
		formBlurExpectErrors(t, inst, []string{"", ""})

		// 关闭：焦点归还 A；此时仍未校验，A 下一次真实移出才校验。
		formBlurClick(t, tt, "关闭B弹层")
		formBlurWait(tt)
		if open.Get() {
			t.Fatal("关闭后 B Popup 应关闭")
		}
		if !formRulesField(t, tt, "字段A").Focused {
			t.Fatal("关闭程序化打开的 Popup 后焦点应归还 A")
		}
		if aCalls != 0 || bCalls != 0 {
			t.Fatalf("关闭 Popup 本身不应校验: a=%d b=%d, want 0/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 0)
		formRulesCheckField(t, tt, "字段A", false, "A帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})

		// A 再次真实移出：正常校验并显示错误。
		formBlurLeave(t, tt)
		if aCalls != 1 || bCalls != 0 {
			t.Fatalf("A 再次移出后 calls a=%d b=%d, want 1/0", aCalls, bCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formRulesCheckField(t, tt, "字段A", true, "A必填")
		formBlurExpectErrors(t, inst, []string{"A必填", ""})
	})

	t.Run("form-in-popup-non-submit-footer-boundary", func(t *testing.T) {
		open := ui.NewSignal(false)
		a := ui.NewSignal("")
		aCalls, submits, failed := 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 620, func() {
			Button("打开表单弹层", ButtonOnClick(func() { open.Set(true) }))
			Popup(open, func() {
				Form([]FormItemConfig{{
					Label: "弹层字段A", Help: "A帮助",
					Rules: []FormRule{{Required: true, Message: "A必填"}},
					Value: func() string { aCalls++; return a.Get() },
					Child: func() { Input(a, InputPlaceholder("弹层A输入")) },
				}}, FormController(inst), FormValidateTriggerOnBlur(),
					FormFooterSubmit(func(submit func()) {
						Button("普通按钮", ButtonOnClick(func() {}))
						Button("提交按钮", ButtonOnClick(submit))
					}),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }))
			}, PopupPositionOf(PopupBottom), PopupCloseOnMaskClick(true), PopupOnClose(func() { open.Set(false) }))
			formBlurBlank()
		})
		formBlurClick(t, tt, "打开表单弹层")
		formBlurWait(tt)
		if !open.Get() || !formRulesField(t, tt, "弹层字段A").Focused {
			t.Fatalf("打开 Form-in-Popup 后应聚焦首个字段: open=%v focused=%v", open.Get(), formRulesField(t, tt, "弹层字段A").Focused)
		}
		// 焦点从字段 A 移到同一弹层内的 footer 非提交按钮：不在字段行内、
		// FocusInOverlay 恒真 → 按尚未离开跳过（已登记边界）。
		formBlurClick(t, tt, "普通按钮")
		if aCalls != 0 {
			t.Fatalf("Form-in-Popup 的 footer 非提交按钮边界行为改变: aCalls=%d, want 0（跳过，不读 Value）", aCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 0)
		formBlurExpectErrors(t, inst, []string{""})
		formRulesCheckField(t, tt, "弹层字段A", false, "A帮助")

		// 提交按钮立即校验（不受边界影响）：失败回调一次、A 错误显示并写快照。
		formBlurClickInput(t, tt, "弹层字段A")
		formBlurClick(t, tt, "提交按钮")
		if failed != 1 || submits != 0 || aCalls != 1 {
			t.Fatalf("提交后 submits=%d failed=%d aCalls=%d, want 0/1/1", submits, failed, aCalls)
		}
		formBlurExpectCount(t, tt, "A必填", 1)
		formRulesCheckField(t, tt, "弹层字段A", true, "A必填")
		formBlurExpectErrors(t, inst, []string{"A必填"})
	})
}

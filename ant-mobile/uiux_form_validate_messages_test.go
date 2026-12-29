package antmobile

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 移动 FormValidateMessages（Round 20 T3）测试。契约（与 form.go 的
// FormValidateMessages godoc 一致）：
//   - 仅 4 个平铺点号键：required / string.min / string.max / pattern；default
//     与其它键忽略；不新增 Locale；不改 FormRule/FormItemConfig 字段顺序和既有
//     校验语义；FormItemConfig.Required 仍只控 label 标记、不单独产生必填失败。
//   - 变量：${label}=Label 原字符串（非空白不 trim；空/纯空白归一空串；不回退
//     字段名/AriaLabel/LabelContent）；${min}/${max}=MinLen/MaxLen 十进制；
//     ${pattern}=Pattern 原串无斜杠。模板只展开对应键可用集合（required 仅
//     label；string.min=label/min；string.max=label/max；pattern=label/pattern）；
//     Message 只展开规则实际设置的变量（label 总可用；MinLen>0、MaxLen>0、
//     Pattern 非空时对应变量可用）；未设置/不适用/未知 ${foo} 一律原样保留，
//     不替换成 0/空串；单趟替换不二次扫描。
//   - 优先级：原始非空 Message（按规则实际设置变量展开）→ 非空白模板（TrimSpace
//     判空；保留原首尾空白；按模板键可用变量展开）→ 旧 Locale（fmt 行为、不
//     展开）。Validator 非空返回与 DependValidate 返回值原样不套模板。
//   - 提交/footer/失焦/逐项 trigger/ValidateField(s)/Submit/失败回调/界面/快照/
//     GetFieldError(s) 同模板；构建期拷贝、最后者胜、nil/空清除、两 Form 隔离、
//     Dynamic/主题/Show 重建随新构建重读；Reset 后再显示；无模板/空模板/旧
//     Message 无变量时旧像素/文案/Access/Tab 逐字节不变。

// TestFormValidateMessagesDefaultAndNoOpPixelUnchanged：不传/ nil / 空 map / 全
// 空白模板 map / 仅未知键（含 default）时，整图与 sha256 必须与旧镜像
// formExtrasLegacyForm 一致（水平/垂直）；新 Option 不生成节点/不改初始像素。
func TestFormValidateMessagesDefaultAndNoOpPixelUnchanged(t *testing.T) {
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
	noopMaps := []struct {
		name string
		m    map[string]string
	}{
		{"nil-map", nil},
		{"empty-map", map[string]string{}},
		{"whitespace-templates", map[string]string{
			"required": "   ", "string.min": "\t", "string.max": "\n", "pattern": "  ",
		}},
		{"unsupported-keys-only", map[string]string{
			"default": "默认:${label}", "pattern.mismatch": "不匹配:${pattern}",
			"types.number": "数字", "whitespace": "空白", "enum": "枚举",
		}},
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("legacy-whole-image-hash/vertical=%v", vertical), func(t *testing.T) {
			base := newFormBlurTester(t, 390, 380, func() { Form(legacyItems(), FormVertical(vertical)) })
			legacy := newFormBlurTester(t, 390, 380, func() { formExtrasLegacyForm(legacyItems(), FormVertical(vertical)) })
			formFeedbackSameImage(t, base, legacy, "未传 FormValidateMessages 必须与旧实现逐像素一致")
			baseHash := sha256.Sum256(base.Image().Pix)
			legacyHash := sha256.Sum256(legacy.Image().Pix)
			if baseHash != legacyHash {
				t.Fatalf("默认整图 sha256=%x, 旧镜像=%x，应一致", baseHash, legacyHash)
			}
			t.Logf("legacy whole-image sha256=%x (vertical=%v)", legacyHash, vertical)
			for _, nm := range noopMaps {
				t.Run(nm.name, func(t *testing.T) {
					got := newFormBlurTester(t, 390, 380, func() {
						Form(legacyItems(), FormValidateMessages(nm.m), FormVertical(vertical))
					})
					formFeedbackSameImage(t, got, legacy, nm.name+" 初始整图应与旧实现逐字节一致")
					if h := sha256.Sum256(got.Image().Pix); h != legacyHash {
						t.Fatalf("%s 初始整图 sha256=%x, 旧镜像=%x，应一致", nm.name, h, legacyHash)
					}
				})
			}
		})
	}
}

// TestFormValidateMessagesRequiredTemplate：required 模板用于 FormRule.Required
// 的空值失败（value == "" 旧判定不变）；FormItemConfig.Required=false 但规则
// Required=true 同样使用；FormItemConfig.Required=true 但无 Rules 仍不产生校验
// 失败/不显示模板（Required 只控 label 标记，保持既有校验语义）。
func TestFormValidateMessagesRequiredTemplate(t *testing.T) {
	v1, v2, v3 := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
	var validatedCalls [][]string
	submits, failed := 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 460, func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Required: true, Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "备注", Required: false, Help: "备注帮助",
				Rules: []FormRule{{Required: true}},
				Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("备注输入")) },
			},
			{
				Label: "仅标记", Required: true, Help: "仅标记帮助",
				Value: v3.Get, Child: func() { Input(v3, InputPlaceholder("仅标记输入")) },
			},
		},
			FormController(inst),
			FormValidateMessages(map[string]string{"required": "请填写${label}"}),
			FormFooterSubmit(func(submit func()) {
				Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errors []string) {
				validatedCalls = append(validatedCalls, append([]string(nil), errors...))
			}))
		formBlurBlank()
	})
	formBlurExpectErrors(t, inst, []string{"", "", ""})
	formBlurExpectCount(t, tt, "请填写姓名", 0)
	formBlurExpectCount(t, tt, "请填写备注", 0)
	if tt.HasText("请填写仅标记") {
		t.Fatal("Required=true 但无 Rules 的仅标记字段不应显示 required 模板错误")
	}

	formBlurClick(t, tt, "提交")
	if failed != 1 || submits != 0 || len(validatedCalls) != 1 {
		t.Fatalf("提交 failed=%d submits=%d validated=%v, want 1/0/1组", failed, submits, validatedCalls)
	}
	if !slices.Equal(validatedCalls[0], []string{"请填写姓名", "请填写备注"}) {
		t.Fatalf("失败明细=%v, want [请填写姓名 请填写备注]（仅标记字段不参与）", validatedCalls[0])
	}
	formBlurExpectCount(t, tt, "请填写姓名", 1)
	formBlurExpectCount(t, tt, "请填写备注", 1)
	formBlurExpectCount(t, tt, "请填写仅标记", 0)
	formRulesCheckField(t, tt, "姓名", true, "请填写姓名")
	formRulesCheckField(t, tt, "备注", true, "请填写备注")
	formRulesCheckField(t, tt, "仅标记", false, "仅标记帮助")
	formBlurExpectErrors(t, inst, []string{"请填写姓名", "请填写备注", ""})
	if got := formRulesField(t, tt, "仅标记"); got.Invalid || got.Description != "仅标记帮助" {
		t.Fatalf("仅标记字段读屏态=%+v", got)
	}
	if got := inst.ValidateField(2); got != "" {
		t.Fatalf("无 Rules 的仅标记字段 ValidateField(2)=%q, want 空", got)
	}
	// 规则 Required 与 Message 同时存在时 Message 优先并展开变量（在 Message 测试另测）。
}

// TestFormValidateMessagesFourKeysAndVariables：required / string.min /
// string.max / pattern（含非法正则编译失败）逐一触发；模板可同时使用
// ${label} / ${min} / ${max} / ${pattern}；MinLen/MaxLen 按 rune 数。
func TestFormValidateMessagesFourKeysAndVariables(t *testing.T) {
	vals := make([]*ui.Signal[string], 5)
	for i := range vals {
		vals[i] = ui.NewSignal("")
	}
	vals[0].Set("")
	vals[1].Set("ab")  // MinLen 4 → 只有 2 rune
	vals[2].Set("😀😀")  // MaxLen 1 → 2 rune（非字节）
	vals[3].Set("123") // Pattern 不匹配
	vals[4].Set("x")   // 非法正则 "[": 编译失败仍失败
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 700, func() {
		Form([]FormItemConfig{
			{
				Label: "必填字段", Help: "必填帮助",
				Rules: []FormRule{{Required: true}},
				Value: vals[0].Get, Child: func() { Input(vals[0], InputPlaceholder("必填输入")) },
			},
			{
				Label: "短字段", Help: "短帮助",
				Rules: []FormRule{{MinLen: 4}},
				Value: vals[1].Get, Child: func() { Input(vals[1], InputPlaceholder("短输入")) },
			},
			{
				Label: "长字段", Help: "长帮助",
				Rules: []FormRule{{MaxLen: 1}},
				Value: vals[2].Get, Child: func() { Input(vals[2], InputPlaceholder("长输入")) },
			},
			{
				Label: "手机", Help: "手机帮助",
				Rules: []FormRule{{Pattern: `^1\d{10}$`}},
				Value: vals[3].Get, Child: func() { Input(vals[3], InputPlaceholder("手机输入")) },
			},
			{
				Label: "坏正则", Help: "坏正则帮助",
				Rules: []FormRule{{Pattern: `[`}},
				Value: vals[4].Get, Child: func() { Input(vals[4], InputPlaceholder("坏正则输入")) },
			},
		},
			FormController(inst),
			FormValidateMessages(map[string]string{
				"required":   "必填:${label}",
				"string.min": "短:${label}:${min}",
				"string.max": "长:${label}:${max}",
				"pattern":    "格式:${label}:${pattern}",
			}))
		formBlurBlank()
	})
	want := []string{
		"必填:必填字段",
		"短:短字段:4",
		"长:长字段:1",
		`格式:手机:^1\d{10}$`,
		"格式:坏正则:[",
	}
	got := inst.ValidateFields()
	if !slices.Equal(got, want) {
		t.Fatalf("ValidateFields()=%v, want %v", got, want)
	}
	formBlurFrames(tt)
	formBlurExpectErrors(t, inst, want)
	labels := []string{"必填字段", "短字段", "长字段", "手机", "坏正则"}
	for i, w := range want {
		formBlurExpectCount(t, tt, w, 1)
		formRulesCheckField(t, tt, labels[i], true, w)
		if got := inst.GetFieldError(i); got != w {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, got, w)
		}
	}
	// 非法正则以 pattern 模板为错误文案（即使 value 为空编译失败也失败）。
	vals[4].Set("")
	got = inst.ValidateFields()
	if len(got) != 5 || got[4] != "格式:坏正则:[" {
		t.Fatalf("空值 + 非法正则 ValidateFields()=%v, want 第5项仍为 格式:坏正则:[", got)
	}
	// 合法值后四类错误全部清除。
	vals[0].Set("ok")
	vals[1].Set("abcd")
	vals[2].Set("😀")
	vals[3].Set("13800138000")
	vals[4].Set("")
	// 把坏正则换为合法值仍需换规则无法改；仅验证前 4 项通过（第5项坏正则继续失败）。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"格式:坏正则:["}) {
		t.Fatalf("修正前4项后 ValidateFields()=%v, want [格式:坏正则:[]", got)
	}
	tt.Frame()
	for _, i := range []int{0, 1, 2, 3} {
		formRulesCheckField(t, tt, labels[i], false, []string{"必填帮助", "短帮助", "长帮助", "手机帮助"}[i])
	}
	formRulesCheckField(t, tt, "坏正则", true, "格式:坏正则:[")
}

// TestFormValidateMessagesLabelVariableSemantics：${label} 取 FormItemConfig.Label
// 原字符串：空/纯空白 → 空串、不回退字段名/控件 AriaLabel/LabelContent 视觉；
// 非空白 Label 不 trim；LabelContent 不影响；单趟替换不二次展开替换值。
func TestFormValidateMessagesLabelVariableSemantics(t *testing.T) {
	v0, v1, v2, v3, v4, v5 := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("a"), ui.NewSignal("")
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 620, func() {
		Form([]FormItemConfig{
			{
				Label: "", Help: "空标签帮助",
				Rules: []FormRule{{Required: true}},
				Value: v0.Get,
				Child: func() {
					Input(v0, InputPlaceholder("空标签输入"), InputAriaLabel("控件AriaName"))
				},
			},
			{
				Label: "   ", Help: "空白标签帮助",
				Rules: []FormRule{{Required: true}},
				Value: v1.Get,
				Child: func() {
					Input(v1, InputPlaceholder("空白标签输入"), InputAriaLabel("空白控件Aria"))
				},
			},
			{
				Label: " 原样标签 ", Help: "原样帮助",
				Rules: []FormRule{{Required: true}},
				Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("原样输入")) },
			},
			{
				Label: "显示名", Help: "显示帮助",
				LabelContent: func() ui.Element { return ui.Text("自定义视觉") },
				Rules:        []FormRule{{Required: true}},
				Value:        v3.Get,
				Child: func() {
					Input(v3, InputPlaceholder("显示名输入"), InputAriaLabel("控件名D"))
				},
			},
			{
				Label: "${min}", Help: "不二次展开帮助",
				Rules: []FormRule{{MinLen: 2}},
				Value: v4.Get, Child: func() { Input(v4, InputPlaceholder("不二次展开输入")) },
			},
			{
				Label: "标签${foo}", Help: "未知令牌帮助",
				Rules: []FormRule{{Required: true}},
				Value: v5.Get, Child: func() { Input(v5, InputPlaceholder("未知令牌输入")) },
			},
		},
			FormController(inst),
			FormValidateMessages(map[string]string{
				"required":   "必填[${label}]",
				"string.min": "值${label}/${min}",
			}))
		formBlurBlank()
	})
	want := []string{
		"必填[]",
		"必填[]",
		"必填[ 原样标签 ]",
		"必填[显示名]",
		"值${min}/2",
		"必填[标签${foo}]",
	}
	got := inst.ValidateFields()
	if !slices.Equal(got, want) {
		t.Fatalf("ValidateFields()=%v, want %v", got, want)
	}
	formBlurFrames(tt)
	formBlurExpectErrors(t, inst, want)
	formBlurExpectCount(t, tt, "必填[]", 2)
	formBlurExpectCount(t, tt, "必填[ 原样标签 ]", 1)
	formBlurExpectCount(t, tt, "必填[显示名]", 1)
	formBlurExpectCount(t, tt, "值${min}/2", 1)
	formBlurExpectCount(t, tt, "必填[标签${foo}]", 1)
	formBlurExpectCount(t, tt, "必填[控件AriaName]", 0)
	formBlurExpectCount(t, tt, "必填[空白控件Aria]", 0)
	formBlurExpectCount(t, tt, "必填[自定义视觉]", 0)
	formBlurExpectCount(t, tt, "必填[控件名D]", 0)
	formBlurExpectCount(t, tt, "值2/2", 0) // 单趟替换：Label "${min}" 不再展开成 2
	for i, w := range want {
		if g := inst.GetFieldError(i); g != w {
			t.Fatalf("GetFieldError(%d)=%q, want %q", i, g, w)
		}
	}
}

// TestFormValidateMessagesMessagePriorityAndInterpolation：非空旧 Message 原样，
// 含规则实际设置变量的 Message 展开（未知 ${foo} 保留）；空 Message 回退模板；空白
// Message 仍按旧非空原样；非空白模板保留首尾空白；空白/纯空白模板回退 Locale。
func TestFormValidateMessagesMessagePriorityAndInterpolation(t *testing.T) {
	t.Run("old-message-without-vars-unchanged", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true, Message: "旧消息不变"}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板不应出现:${label}"}))
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "旧消息不变" {
			t.Fatalf("旧 Message 无变量=%q, want 旧消息不变", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "旧消息不变", 1)
		formBlurExpectCount(t, tt, "模板不应出现", 0)
	})

	t.Run("message-known-vars-and-unknown-preserved", func(t *testing.T) {
		v := ui.NewSignal("ab")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "密码", Help: "密码帮助",
				Rules: []FormRule{{
					Required: true, MinLen: 4, MaxLen: 7, Pattern: `^[a-z]+$`,
					Message: "字段[${label}] min=${min} max=${max} pat=${pattern} unk=${foo}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("密码输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"required":   "必填模板:${label}",
					"string.min": "最小模板:${label}:${min}",
					"string.max": "最大模板:${label}:${max}",
					"pattern":    "模式模板:${label}:${pattern}",
				}))
			formBlurBlank()
		})
		want := "字段[密码] min=4 max=7 pat=^[a-z]+$ unk=${foo}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("Message 变量展开=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formBlurExpectCount(t, tt, "最小模板", 0)
		formRulesCheckField(t, tt, "密码", true, want)
	})

	t.Run("empty-message-falls-back-template", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "昵称", Help: "昵称帮助",
				Rules: []FormRule{{Required: true, Message: ""}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("昵称输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "请填${label}"}))
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "请填昵称" {
			t.Fatalf("空 Message 应回退模板: got=%q, want 请填昵称", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "请填昵称", 1)
	})

	t.Run("whitespace-message-is-nonempty-raw", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "空白消息", Help: "空白消息帮助",
				Rules: []FormRule{{Required: true, Message: "  "}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("空白消息输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板:${label}"}))
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "  " {
			t.Fatalf("空白 Message 按旧非空原样: got=%q, want 两个空格", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "模板:空白消息", 0)
		formBlurExpectErrors(t, inst, []string{"  "})
	})

	t.Run("template-whitespace-fallback-and-preserve", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"required": "   ", "string.min": "\t", "string.max": "\n", "pattern": "  ",
				}))
			formBlurBlank()
		})
		def := DefaultLocale()
		if got := inst.ValidateField(0); got != def.FormRequired {
			t.Fatalf("空白 required 模板应回退 DefaultLocale.FormRequired: got=%q, want %q", got, def.FormRequired)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, def.FormRequired, 1)

		// 非空模板保留原首尾空白，不 trim。
		v2 := ui.NewSignal("")
		inst2 := NewFormInstance()
		tt2 := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst2),
				FormValidateMessages(map[string]string{"required": " 前[${label}]后 "}))
			formBlurBlank()
		})
		want := " 前[姓名]后 "
		if got := inst2.ValidateField(0); got != want {
			t.Fatalf("非空模板应保留原首尾空白: got=%q, want %q", got, want)
		}
		formBlurFrames(tt2)
		formBlurExpectErrors(t, inst2, []string{want})
	})
}

// TestFormValidateMessagesMessageAvailableVars：FormRule.Message 只展开该规则
// 实际设置的变量——${label} 总可用；${min}/${max} 仅 MinLen>0 / MaxLen>0；
// ${pattern} 仅 Pattern 非空；未设置（含 0/负数）、不适用或未知变量原样保留，
// 不替换成 0/空串。即使失败的是 Required，Message 仍可按规则已设置的其它字段
// 展开（Message 的变量集合按规则设置，不按失败类型）。
func TestFormValidateMessagesMessageAvailableVars(t *testing.T) {
	t.Run("min-only-message", func(t *testing.T) {
		v := ui.NewSignal("a")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "最小字段", Help: "最小帮助",
				Rules: []FormRule{{
					MinLen:  2,
					Message: "M[${label}] min=${min} max=${max} pat=${pattern} foo=${foo}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("最小输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"required": "不应使用", "string.min": "模板不应使用",
					"string.max": "不应使用", "pattern": "不应使用",
				}))
			formBlurBlank()
		})
		want := "M[最小字段] min=2 max=${max} pat=${pattern} foo=${foo}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("MinLen-only Message=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "最小字段", true, want)
		formBlurExpectErrors(t, inst, []string{want})
	})

	t.Run("max-only-message", func(t *testing.T) {
		v := ui.NewSignal("ab")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "最大字段", Help: "最大帮助",
				Rules: []FormRule{{
					MaxLen:  1,
					Message: "M[${label}] min=${min} max=${max} pat=${pattern}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("最大输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"string.max": "模板不应使用"}))
			formBlurBlank()
		})
		want := "M[最大字段] min=${min} max=1 pat=${pattern}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("MaxLen-only Message=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "最大字段", true, want)
		formBlurExpectErrors(t, inst, []string{want})
	})

	t.Run("pattern-only-message", func(t *testing.T) {
		v := ui.NewSignal("x")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "模式字段", Help: "模式帮助",
				Rules: []FormRule{{
					Pattern: `^a/b\d+$`,
					Message: "M[${label}] min=${min} max=${max} pat=${pattern} foo=${foo}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("模式输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"pattern": "模板不应使用"}))
			formBlurBlank()
		})
		want := `M[模式字段] min=${min} max=${max} pat=^a/b\d+$ foo=${foo}`
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("Pattern-only Message=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "模式字段", true, want)
		formBlurExpectErrors(t, inst, []string{want})
	})

	t.Run("required-only-message-variables-preserved", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "必填消息", Help: "必填消息帮助",
				Rules: []FormRule{{
					Required: true,
					Message:  "M[${label}] min=${min} max=${max} pat=${pattern} foo=${foo}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("必填消息输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板不应使用"}))
			formBlurBlank()
		})
		want := "M[必填消息] min=${min} max=${max} pat=${pattern} foo=${foo}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("Required Message 未设置变量应原样=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "必填消息", true, want)
		formBlurExpectErrors(t, inst, []string{want})
	})

	t.Run("nonpositive-limits-treated-unset", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "非正上限", Help: "非正上限帮助",
				Rules: []FormRule{{
					Required: true, MinLen: -2, MaxLen: 0,
					Message: "M[${label}] min=${min} max=${max} pat=${pattern}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("非正上限输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板不应使用"}))
			formBlurBlank()
		})
		want := "M[非正上限] min=${min} max=${max} pat=${pattern}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("负数 MinLen/零 MaxLen 应视为未设置=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formBlurExpectErrors(t, inst, []string{want})
	})

	t.Run("required-failure-expands-other-set-rule-bounds", func(t *testing.T) {
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "必填带界限", Help: "必填带界限帮助",
				Rules: []FormRule{{
					Required: true, MinLen: 3, MaxLen: 6,
					Message: "M[${label}] min=${min} max=${max} pat=${pattern}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("必填带界限输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板不应使用"}))
			formBlurBlank()
		})
		// 首个失败是 Required，但 Message 按规则实际设置展开 min/max；Pattern 未设
		// 仍保留字面量。
		want := "M[必填带界限] min=3 max=6 pat=${pattern}"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("Required 失败但 Message 展开规则已设 min/max=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "必填带界限", true, want)
		formBlurExpectErrors(t, inst, []string{want})
	})
}

// TestFormValidateMessagesValidatorAndDependValidateRaw：FormRule.Validator 非空
// 返回与 DependValidate 返回值均原样（不套模板、不展开变量、Message 不影响
// Validator 返回）；Rules 失败时仍不读依赖/不调 DependValidate。
func TestFormValidateMessagesValidatorAndDependValidateRaw(t *testing.T) {
	vA, vB, vC, vD := ui.NewSignal("x"), ui.NewSignal("x"), ui.NewSignal(""), ui.NewSignal("x")
	validatorCalls, dependB, dependC := 0, 0, 0
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 520, func() {
		Form([]FormItemConfig{
			{
				Label: "验证器字段", Help: "验证器帮助",
				Rules: []FormRule{{
					Required: true,
					Message:  "内置Message不应出现",
					Validator: func(string) string {
						validatorCalls++
						return "验证器原样:${label}:${min}:${pattern}"
					},
				}},
				Value: vA.Get, Child: func() { Input(vA, InputPlaceholder("验证器输入")) },
			},
			{
				Label: "依赖字段", Help: "依赖帮助",
				Rules: []FormRule{{Required: true}},
				Value: vB.Get,
				DependValidate: func(string, map[string]string) string {
					dependB++
					return "依赖原样:${label}:${min}"
				},
				Child: func() { Input(vB, InputPlaceholder("依赖输入")) },
			},
			{
				Label: "规则优先字段", Help: "规则优先帮助",
				Rules:          []FormRule{{Required: true}},
				Value:          vC.Get,
				Dependencies:   []string{"依赖字段"},
				DependValidate: func(string, map[string]string) string { dependC++; return "不应调用" },
				Child:          func() { Input(vC, InputPlaceholder("规则优先输入")) },
			},
			{
				Label: "Message忽略字段", Help: "忽略帮助",
				Rules: []FormRule{{
					Message:   "内置Message不应出现",
					Validator: func(string) string { return "有效验证器:${label}" },
				}},
				Value: vD.Get, Child: func() { Input(vD, InputPlaceholder("忽略输入")) },
			},
		},
			FormController(inst),
			FormValidateMessages(map[string]string{
				"required":   "必填模板:${label}",
				"string.min": "最小模板:${label}:${min}",
				"string.max": "最大模板:${label}:${max}",
				"pattern":    "模式模板:${label}:${pattern}",
			}))
		formBlurBlank()
	})
	want := []string{
		"验证器原样:${label}:${min}:${pattern}",
		"依赖原样:${label}:${min}",
		"必填模板:规则优先字段",
		"有效验证器:${label}",
	}
	if got := inst.ValidateFields(); !slices.Equal(got, want) {
		t.Fatalf("ValidateFields()=%v, want %v", got, want)
	}
	formBlurFrames(tt)
	formBlurExpectErrors(t, inst, want)
	labels := []string{"验证器字段", "依赖字段", "规则优先字段", "Message忽略字段"}
	for i, w := range want {
		formBlurExpectCount(t, tt, w, 1)
		formRulesCheckField(t, tt, labels[i], true, w)
	}
	formBlurExpectCount(t, tt, "内置Message不应出现", 0)
	formBlurExpectCount(t, tt, "最小模板", 0)
	if validatorCalls != 1 || dependB != 1 || dependC != 0 {
		t.Fatalf("校验器/依赖调用 validator=%d dependB=%d dependC=%d, want 1/1/0", validatorCalls, dependB, dependC)
	}
}

// TestFormValidateMessagesLocaleFallbackAndCustomLocale：未配置/空模板时沿用
// installedLocale（空字段回退 DefaultLocale）的旧文案/旧 fmt；模板优先于自定义
// Locale 且不改写 Locale；${label} 始终取字段 Label 而非 Locale 文案。
func TestFormValidateMessagesLocaleFallbackAndCustomLocale(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })

	t.Run("custom-locale-fallback-no-template", func(t *testing.T) {
		SetLocale(&Locale{
			FormRequired: "必填X", FormPattern: "格式X",
			FormMinLenFormat: "至少%dX", FormMaxLenFormat: "最多%dX",
		})
		v0, v1, v2, v3 := ui.NewSignal(""), ui.NewSignal("123"), ui.NewSignal("ab"), ui.NewSignal("ab")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 560, func() {
			Form([]FormItemConfig{
				{Label: "甲", Rules: []FormRule{{Required: true}}, Value: v0.Get, Child: func() { Input(v0, InputPlaceholder("甲输入")) }},
				{Label: "乙", Rules: []FormRule{{Pattern: `^1\d{10}$`}}, Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("乙输入")) }},
				{Label: "丙", Rules: []FormRule{{MinLen: 4}}, Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("丙输入")) }},
				{Label: "丁", Rules: []FormRule{{MaxLen: 1}}, Value: v3.Get, Child: func() { Input(v3, InputPlaceholder("丁输入")) }},
			}, FormController(inst))
			formBlurBlank()
		})
		want := []string{"必填X", "格式X", "至少4X", "最多1X"}
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("自定义 Locale 回退 ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		for i, w := range want {
			formBlurExpectCount(t, tt, w, 1)
			formRulesCheckField(t, tt, []string{"甲", "乙", "丙", "丁"}[i], true, w)
		}
		// 同一自定义 Locale + 全空白模板仍回退该 Locale 文案。
		v4 := ui.NewSignal("")
		inst2 := NewFormInstance()
		tt2 := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{Label: "甲", Rules: []FormRule{{Required: true}}, Value: v4.Get, Child: func() { Input(v4, InputPlaceholder("甲输入")) }}},
				FormController(inst2),
				FormValidateMessages(map[string]string{"required": " \t "}))
			formBlurBlank()
		})
		if got := inst2.ValidateField(0); got != "必填X" {
			t.Fatalf("全空白模板应回退自定义 Locale: got=%q, want 必填X", got)
		}
		formBlurFrames(tt2)
		formBlurExpectCount(t, tt2, "必填X", 1)
	})

	t.Run("template-wins-over-custom-locale-and-locale-unchanged", func(t *testing.T) {
		SetLocale(&Locale{FormRequired: "必填X", FormPattern: "格式X"})
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("姓名输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "模板:${label}"}))
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "模板:姓名" {
			t.Fatalf("模板应优先于自定义 Locale: got=%q, want 模板:姓名", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "模板:姓名", 1)
		formBlurExpectCount(t, tt, "必填X", 0)
		if l := CurrentLocale(); l.FormRequired != "必填X" || l.FormPattern != "格式X" {
			t.Fatalf("FormValidateMessages 不应改写 Locale: %+v", l)
		}
	})

	t.Run("empty-locale-falls-back-default", func(t *testing.T) {
		SetLocale(&Locale{})
		def := DefaultLocale()
		v0, v1, v2, v3 := ui.NewSignal(""), ui.NewSignal("123"), ui.NewSignal("ab"), ui.NewSignal("ab")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 560, func() {
			Form([]FormItemConfig{
				{Label: "甲", Rules: []FormRule{{Required: true}}, Value: v0.Get, Child: func() { Input(v0, InputPlaceholder("甲输入")) }},
				{Label: "乙", Rules: []FormRule{{Pattern: `^1\d{10}$`}}, Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("乙输入")) }},
				{Label: "丙", Rules: []FormRule{{MinLen: 4}}, Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("丙输入")) }},
				{Label: "丁", Rules: []FormRule{{MaxLen: 1}}, Value: v3.Get, Child: func() { Input(v3, InputPlaceholder("丁输入")) }},
			}, FormController(inst))
			formBlurBlank()
		})
		want := []string{
			def.FormRequired,
			def.FormPattern,
			fmt.Sprintf(def.FormMinLenFormat, 4),
			fmt.Sprintf(def.FormMaxLenFormat, 1),
		}
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("空 Locale 应回退 DefaultLocale: got=%v want=%v", got, want)
		}
		formBlurFrames(tt)
		for i, w := range want {
			formBlurExpectCount(t, tt, w, 1)
			formRulesCheckField(t, tt, []string{"甲", "乙", "丙", "丁"}[i], true, w)
		}
	})
}

// TestFormValidateMessagesSubmitAndControllerPaths：提交/footer 提交/旧式自动
// 提交、FormInstance.ValidateField/ValidateFields/Submit、失败回调明细、
// GetFieldError(s)、界面即时显示全部使用同一模板。
func TestFormValidateMessagesSubmitAndControllerPaths(t *testing.T) {
	items := func(v1, v2 *ui.Signal[string]) []FormItemConfig {
		return []FormItemConfig{
			{
				Label: "姓名", Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "手机", Help: "手机帮助",
				Rules: []FormRule{{Pattern: `^1\d{10}$`}},
				Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("手机输入")) },
			},
		}
	}
	tmpl := func() FormOption {
		return FormValidateMessages(map[string]string{
			"required": "请填${label}",
			"pattern":  "错误格式:${label}:${pattern}",
		})
	}
	want := []string{"请填姓名", `错误格式:手机:^1\d{10}$`}

	t.Run("footer-submit-and-callbacks", func(t *testing.T) {
		v1, v2 := ui.NewSignal(""), ui.NewSignal("123")
		var validatedCalls [][]string
		submits, failed := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 420, func() {
			Form(items(v1, v2),
				FormController(inst), tmpl(),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) {
					validatedCalls = append(validatedCalls, append([]string(nil), errors...))
				}))
			formBlurBlank()
		})
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || len(validatedCalls) != 1 || !slices.Equal(validatedCalls[0], want) {
			t.Fatalf("footer 失败提交 submits=%d failed=%d validated=%v, want 0/1/%v", submits, failed, validatedCalls, want)
		}
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectCount(t, tt, want[1], 1)
		formRulesCheckField(t, tt, "姓名", true, want[0])
		formRulesCheckField(t, tt, "手机", true, want[1])
		formBlurExpectErrors(t, inst, want)
		if g := inst.GetFieldError(0); g != want[0] {
			t.Fatalf("GetFieldError(0)=%q, want %q", g, want[0])
		}
		if g := inst.GetFieldError(1); g != want[1] {
			t.Fatalf("GetFieldError(1)=%q, want %q", g, want[1])
		}
		v1.Set("张三")
		v2.Set("13800138000")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 || len(validatedCalls) != 1 {
			t.Fatalf("成功提交 submits=%d failed=%d validated=%d组, want 1/1/1", submits, failed, len(validatedCalls))
		}
		formBlurExpectCount(t, tt, want[0], 0)
		formBlurExpectCount(t, tt, want[1], 0)
		formRulesCheckField(t, tt, "姓名", false, "姓名帮助")
		formRulesCheckField(t, tt, "手机", false, "手机帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
	})

	t.Run("explicit-controller-paths", func(t *testing.T) {
		v1, v2 := ui.NewSignal(""), ui.NewSignal("123")
		submits, failed, validated := 0, 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 420, func() {
			Form(items(v1, v2),
				FormController(inst), tmpl(),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }))
			formBlurBlank()
		})
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectCount(t, tt, want[1], 1)
		formRulesCheckField(t, tt, "姓名", true, want[0])
		formRulesCheckField(t, tt, "手机", true, want[1])
		formBlurExpectErrors(t, inst, want)
		if submits != 0 || failed != 0 || validated != 0 {
			t.Fatalf("显式校验不应调用提交/失败回调: submits=%d failed=%d validated=%d", submits, failed, validated)
		}
		// ValidateField 单项返回模板文案并只写该项快照。
		v1.Set("张三")
		formBlurFrames(tt)
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("合法姓名 ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 0)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectErrors(t, inst, []string{"", want[1]})
		v1.Set("")
		if got := inst.ValidateField(0); got != want[0] {
			t.Fatalf("非法姓名 ValidateField(0)=%q, want %q", got, want[0])
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectErrors(t, inst, want)
		// ResetFields 清空；再 ValidateFields 重新用模板显示。
		inst.ResetFields()
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 0)
		formBlurExpectCount(t, tt, want[1], 0)
		formRulesCheckField(t, tt, "姓名", false, "姓名帮助")
		formRulesCheckField(t, tt, "手机", false, "手机帮助")
		formBlurExpectErrors(t, inst, []string{"", ""})
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("Reset 后 ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectErrors(t, inst, want)
		if submits != 0 || failed != 0 || validated != 0 {
			t.Fatalf("显式路径仍不应调用提交/失败回调: submits=%d failed=%d validated=%d", submits, failed, validated)
		}
		// FormInstance.Submit 走同一模板 + 失败回调明细。
		var validatedCall []string
		inst2 := NewFormInstance()
		tt2 := newFormBlurTester(t, 390, 420, func() {
			Form(items(ui.NewSignal(""), ui.NewSignal("123")),
				FormController(inst2), tmpl(),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) { validatedCall = append([]string(nil), errors...) }))
			formBlurBlank()
		})
		inst2.Submit()
		formBlurFrames(tt2)
		if failed != 1 || !slices.Equal(validatedCall, want) {
			t.Fatalf("Submit 失败回调 failed=%d validated=%v, want 1/%v", failed, validatedCall, want)
		}
		formBlurExpectCount(t, tt2, want[0], 1)
		formBlurExpectCount(t, tt2, want[1], 1)
		formBlurExpectErrors(t, inst2, want)
	})

	t.Run("legacy-footer-auto-submit", func(t *testing.T) {
		v := ui.NewSignal("")
		submits, failed := 0, 0
		var validatedCall []string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "旧页脚字段", Help: "旧页脚帮助",
				Rules: []FormRule{{Required: true}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("旧页脚输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "旧式页脚:${label}"}),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) { validatedCall = append([]string(nil), errors...) }))
			formBlurBlank()
		})
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || !slices.Equal(validatedCall, []string{"旧式页脚:旧页脚字段"}) {
			t.Fatalf("旧式 footer 提交 failed=%d submits=%d validated=%v", failed, submits, validatedCall)
		}
		formBlurExpectCount(t, tt, "旧式页脚:旧页脚字段", 1)
		formRulesCheckField(t, tt, "旧页脚字段", true, "旧式页脚:旧页脚字段")
		formBlurExpectErrors(t, inst, []string{"旧式页脚:旧页脚字段"})
		v.Set("ok")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 1 {
			t.Fatalf("旧式 footer 成功提交 submits=%d failed=%d, want 1/1", submits, failed)
		}
		formBlurExpectCount(t, tt, "旧式页脚:旧页脚字段", 0)
		formRulesCheckField(t, tt, "旧页脚字段", false, "旧页脚帮助")
	})
}

// TestFormValidateMessagesBlurAndItemTriggerPaths：Form 默认 / Form 级 onBlur ×
// 逐项 ValidateTrigger（Inherit/Blur/OnSubmit）的失焦、显式与提交路径都使用同一
// 模板；OnSubmit 反向项失焦不校验/不清错，但提交仍用模板立即校验。
func TestFormValidateMessagesBlurAndItemTriggerPaths(t *testing.T) {
	t.Run("form-default-item-trigger-modes", func(t *testing.T) {
		v0, v1, v2 := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 460, func() {
			Form([]FormItemConfig{
				{
					Label: "失焦甲", Help: "失焦帮助",
					Rules: []FormRule{{Required: true}},
					Value: v0.Get, Child: func() { Input(v0, InputPlaceholder("失焦甲输入")) },
					ValidateTrigger: FormValidateTriggerBlur,
				},
				{
					Label: "仅提交乙", Help: "仅提交帮助",
					Rules: []FormRule{{Required: true}},
					Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("仅提交乙输入")) },
					ValidateTrigger: FormValidateTriggerOnSubmit,
				},
				{
					Label: "继承丙", Help: "继承帮助",
					Rules: []FormRule{{Required: true}},
					Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("继承丙输入")) },
					ValidateTrigger: FormValidateTriggerInherit,
				},
			},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "缺:${label}"}))
			formBlurBlank()
		})
		formBlurExpectErrors(t, inst, []string{"", "", ""})

		formBlurClickInput(t, tt, "失焦甲")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "缺:失焦甲", 1)
		formBlurExpectCount(t, tt, "缺:仅提交乙", 0)
		formBlurExpectCount(t, tt, "缺:继承丙", 0)
		formBlurExpectErrors(t, inst, []string{"缺:失焦甲", "", ""})

		formBlurClickInput(t, tt, "仅提交乙")
		formBlurLeave(t, tt)
		formBlurClickInput(t, tt, "继承丙")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "缺:失焦甲", 1)
		formBlurExpectCount(t, tt, "缺:仅提交乙", 0)
		formBlurExpectCount(t, tt, "缺:继承丙", 0)
		formBlurExpectErrors(t, inst, []string{"缺:失焦甲", "", ""})
		formRulesCheckField(t, tt, "仅提交乙", false, "仅提交帮助")
		formRulesCheckField(t, tt, "继承丙", false, "继承帮助")

		// 显式与提交均立即使用模板校验所有参与项。
		if got := inst.ValidateField(1); got != "缺:仅提交乙" {
			t.Fatalf("ValidateField(1)=%q, want 缺:仅提交乙", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "缺:仅提交乙", 1)
		formRulesCheckField(t, tt, "仅提交乙", true, "缺:仅提交乙")
		formBlurExpectErrors(t, inst, []string{"缺:失焦甲", "缺:仅提交乙", ""})
		want := []string{"缺:失焦甲", "缺:仅提交乙", "缺:继承丙"}
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		for _, w := range want {
			formBlurExpectCount(t, tt, w, 1)
		}
		formBlurExpectErrors(t, inst, want)
	})

	t.Run("form-onblur-item-trigger-reverse", func(t *testing.T) {
		v0, v1 := ui.NewSignal(""), ui.NewSignal("")
		submits, failed := 0, 0
		var validatedCall []string
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 420, func() {
			Form([]FormItemConfig{
				{
					Label: "反向甲", Help: "反向帮助",
					Rules: []FormRule{{Required: true}},
					Value: v0.Get, Child: func() { Input(v0, InputPlaceholder("反向甲输入")) },
					ValidateTrigger: FormValidateTriggerOnSubmit,
				},
				{
					Label: "继承乙", Help: "继承帮助",
					Rules: []FormRule{{Required: true}},
					Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("继承乙输入")) },
					ValidateTrigger: FormValidateTriggerInherit,
				},
			},
				FormController(inst),
				FormValidateTriggerOnBlur(),
				FormValidateMessages(map[string]string{"required": "必填:${label}"}),
				FormFooterSubmit(func(submit func()) {
					Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
				}),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func(errors []string) { validatedCall = append([]string(nil), errors...) }))
			formBlurBlank()
		})

		// Form 级 onBlur 下 OnSubmit 反向项：失焦不校验/不显示模板。
		formBlurClickInput(t, tt, "反向甲")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "必填:反向甲", 0)
		formBlurExpectErrors(t, inst, []string{"", ""})
		formRulesCheckField(t, tt, "反向甲", false, "反向帮助")

		// Inherit 项按 Form 级 onBlur 失焦校验并用模板显示。
		formBlurClickInput(t, tt, "继承乙")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "必填:反向甲", 0)
		formBlurExpectCount(t, tt, "必填:继承乙", 1)
		formRulesCheckField(t, tt, "继承乙", true, "必填:继承乙")
		formBlurExpectErrors(t, inst, []string{"", "必填:继承乙"})

		// 显式校验反向项用模板写错；失焦仍不清错。
		if got := inst.ValidateField(0); got != "必填:反向甲" {
			t.Fatalf("ValidateField(0)=%q, want 必填:反向甲", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "必填:反向甲", 1)
		formBlurExpectErrors(t, inst, []string{"必填:反向甲", "必填:继承乙"})
		formBlurClickInput(t, tt, "反向甲")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "必填:反向甲", 1)
		formBlurExpectErrors(t, inst, []string{"必填:反向甲", "必填:继承乙"})

		// 提交仍立即校验两个参与项并使用模板明细/界面。
		v0.Set("")
		formBlurFrames(tt)
		formBlurClick(t, tt, "提交")
		if failed != 1 || submits != 0 || !slices.Equal(validatedCall, []string{"必填:反向甲", "必填:继承乙"}) {
			t.Fatalf("提交 failed=%d submits=%d validated=%v", failed, submits, validatedCall)
		}
		formBlurExpectCount(t, tt, "必填:反向甲", 1)
		formBlurExpectCount(t, tt, "必填:继承乙", 1)
		formRulesCheckField(t, tt, "反向甲", true, "必填:反向甲")
		formRulesCheckField(t, tt, "继承乙", true, "必填:继承乙")
		formBlurExpectErrors(t, inst, []string{"必填:反向甲", "必填:继承乙"})
	})
}

// TestFormValidateMessagesExternalInvalidAndHelpPriority：模板只改规则错误
// 文案；静态 Invalid/InvalidText 与 InvalidSignal 动态外部错误仍优先显示并写入
// 子控件 Invalid/Description；GetFieldError 返回模板规则错误快照；外部解除后
// 模板错误恢复；无错时仍显示 Help。
func TestFormValidateMessagesExternalInvalidAndHelpPriority(t *testing.T) {
	ext := ui.NewSignal(false)
	valA, valB := ui.NewSignal(""), ui.NewSignal("123")
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 420, func() {
		Form([]FormItemConfig{
			{
				Label: "静态字段", Invalid: true, InvalidText: "静态错误", Help: "静态帮助",
				Rules: []FormRule{{Required: true}},
				Value: valA.Get, Child: func() { Input(valA, InputPlaceholder("静态输入")) },
			},
			{
				Label: "动态字段", InvalidSignal: ext, InvalidText: "外部错误B", Help: "动态帮助",
				Rules: []FormRule{{Pattern: `^[a-z]+$`}},
				Value: valB.Get, Child: func() { Input(valB, InputPlaceholder("动态输入")) },
			},
		},
			FormController(inst),
			FormValidateMessages(map[string]string{
				"required": "模板必填:${label}",
				"pattern":  "模板格式:${label}:${pattern}",
			}))
		formBlurBlank()
	})
	// 初始：静态外部错误显示；模板规则错误尚未评估。
	formRulesCheckField(t, tt, "静态字段", true, "静态错误")
	formRulesCheckField(t, tt, "动态字段", false, "动态帮助")
	formBlurExpectCount(t, tt, "静态错误", 1)
	formBlurExpectCount(t, tt, "模板必填:静态字段", 0)
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 0)
	formBlurExpectErrors(t, inst, []string{"", ""})

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"模板必填:静态字段", "模板格式:动态字段:^[a-z]+$"}) {
		t.Fatalf("ValidateFields()=%v", got)
	}
	formBlurFrames(tt)
	// A 规则错误写快照但界面/读屏静态外部优先。
	formBlurExpectCount(t, tt, "静态错误", 1)
	formBlurExpectCount(t, tt, "模板必填:静态字段", 0)
	formRulesCheckField(t, tt, "静态字段", true, "静态错误")
	// B 无外部错误 → 模板格式错误显示/朗读。
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 1)
	formRulesCheckField(t, tt, "动态字段", true, "模板格式:动态字段:^[a-z]+$")
	formBlurExpectErrors(t, inst, []string{"模板必填:静态字段", "模板格式:动态字段:^[a-z]+$"})
	if g := inst.GetFieldError(0); g != "模板必填:静态字段" {
		t.Fatalf("GetFieldError(0) 应返回模板规则错误快照: %q", g)
	}
	if g := inst.GetFieldError(1); g != "模板格式:动态字段:^[a-z]+$" {
		t.Fatalf("GetFieldError(1)=%q", g)
	}

	// InvalidSignal=true：外部错误 B 优先于模板格式错误；快照仍为模板错误。
	ext.Set(true)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "外部错误B", 1)
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 0)
	formRulesCheckField(t, tt, "动态字段", true, "外部错误B")
	formBlurExpectErrors(t, inst, []string{"模板必填:静态字段", "模板格式:动态字段:^[a-z]+$"})
	ext.Set(false)
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 1)
	formRulesCheckField(t, tt, "动态字段", true, "模板格式:动态字段:^[a-z]+$")

	// 改值不清旧模板错；再次显式校验通过后 B 恢复 Help，A 仍静态错误优先。
	valB.Set("abc")
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 1)
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"模板必填:静态字段"}) {
		t.Fatalf("B 合法后 ValidateFields()=%v, want [模板必填:静态字段]", got)
	}
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "模板格式:动态字段:^[a-z]+$", 0)
	formRulesCheckField(t, tt, "动态字段", false, "动态帮助")
	formBlurExpectCount(t, tt, "静态错误", 1)
	formRulesCheckField(t, tt, "静态字段", true, "静态错误")
	formBlurExpectErrors(t, inst, []string{"模板必填:静态字段", ""})
}

// TestFormValidateMessagesMapLifecycleAndIsolation：多次调用最后者胜、nil/空/
// 全空白/仅未支持键清除模板；构建期拷贝使外部修改原 map 不影响；同窗多 Form
// 模板/默认 Locale 互不串台。
func TestFormValidateMessagesMapLifecycleAndIsolation(t *testing.T) {
	t.Run("last-call-wins-and-clear-variants", func(t *testing.T) {
		cases := []struct {
			name string
			opts []FormOption
			want string
		}{
			{"last-wins", []FormOption{
				FormValidateMessages(map[string]string{"required": "旧:${label}"}),
				FormValidateMessages(map[string]string{"required": "新:${label}"}),
			}, "新:标签"},
			{"nil-clears", []FormOption{
				FormValidateMessages(map[string]string{"required": "旧:${label}"}),
				FormValidateMessages(nil),
			}, "必填"},
			{"empty-clears", []FormOption{
				FormValidateMessages(map[string]string{"required": "旧:${label}"}),
				FormValidateMessages(map[string]string{}),
			}, "必填"},
			{"whitespace-map-clears", []FormOption{
				FormValidateMessages(map[string]string{"required": "旧:${label}"}),
				FormValidateMessages(map[string]string{"required": "   ", "string.min": "\t"}),
			}, "必填"},
			{"unsupported-only-replaces", []FormOption{
				FormValidateMessages(map[string]string{"required": "旧:${label}"}),
				FormValidateMessages(map[string]string{"default": "默认:${label}", "pattern.mismatch": "x"}),
			}, "必填"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				v := ui.NewSignal("")
				inst := NewFormInstance()
				opts := append([]FormOption{FormController(inst)}, tc.opts...)
				tt := newFormBlurTester(t, 390, 340, func() {
					Form([]FormItemConfig{{
						Label: "标签", Help: "标签帮助",
						Rules: []FormRule{{Required: true}},
						Value: v.Get, Child: func() { Input(v, InputPlaceholder("标签输入")) },
					}}, opts...)
					formBlurBlank()
				})
				if got := inst.ValidateField(0); got != tc.want {
					t.Fatalf("ValidateField(0)=%q, want %q", got, tc.want)
				}
				formBlurFrames(tt)
				formBlurExpectCount(t, tt, tc.want, 1)
				formBlurExpectErrors(t, inst, []string{tc.want})
			})
		}
	})

	t.Run("external-map-mutation-isolated", func(t *testing.T) {
		m := map[string]string{"required": "快照:${label}"}
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "标签", Help: "标签帮助",
				Rules: []FormRule{{Required: true}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("标签输入")) },
			}}, FormController(inst), FormValidateMessages(m))
			formBlurBlank()
		})
		m["required"] = "外部改坏:${label}"
		m["string.min"] = "外部增加"
		delete(m, "required")
		m["required"] = "再改:${label}"
		if got := inst.ValidateField(0); got != "快照:标签" {
			t.Fatalf("外部修改原 map 不应影响构建期快照: got=%q, want 快照:标签", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "快照:标签", 1)
		formBlurExpectCount(t, tt, "外部改坏", 0)
		formBlurExpectCount(t, tt, "再改", 0)
		formBlurExpectErrors(t, inst, []string{"快照:标签"})
	})

	t.Run("two-forms-isolated", func(t *testing.T) {
		vA, vB, vC := ui.NewSignal(""), ui.NewSignal(""), ui.NewSignal("")
		instA, instB, instC := NewFormInstance(), NewFormInstance(), NewFormInstance()
		tt := newFormBlurTester(t, 390, 560, func() {
			Form([]FormItemConfig{{
				Label: "甲字段", Help: "甲帮助",
				Rules: []FormRule{{Required: true}},
				Value: vA.Get, Child: func() { Input(vA, InputPlaceholder("甲字段输入")) },
			}}, FormController(instA), FormValidateMessages(map[string]string{"required": "一:${label}"}))
			Form([]FormItemConfig{{
				Label: "乙字段", Help: "乙帮助",
				Rules: []FormRule{{Required: true}},
				Value: vB.Get, Child: func() { Input(vB, InputPlaceholder("乙字段输入")) },
			}}, FormController(instB), FormValidateMessages(map[string]string{"required": "二:${label}"}))
			Form([]FormItemConfig{{
				Label: "丙字段", Help: "丙帮助",
				Rules: []FormRule{{Required: true}},
				Value: vC.Get, Child: func() { Input(vC, InputPlaceholder("丙字段输入")) },
			}}, FormController(instC))
			formBlurBlank()
		})
		if got := instA.ValidateFields(); !slices.Equal(got, []string{"一:甲字段"}) {
			t.Fatalf("FormA ValidateFields()=%v, want [一:甲字段]", got)
		}
		if got := instB.ValidateFields(); !slices.Equal(got, []string{"二:乙字段"}) {
			t.Fatalf("FormB ValidateFields()=%v, want [二:乙字段]", got)
		}
		def := DefaultLocale()
		if got := instC.ValidateFields(); !slices.Equal(got, []string{def.FormRequired}) {
			t.Fatalf("无模板 FormC ValidateFields()=%v, want [%s]", got, def.FormRequired)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "一:甲字段", 1)
		formBlurExpectCount(t, tt, "二:乙字段", 1)
		formBlurExpectCount(t, tt, def.FormRequired, 1)
		formBlurExpectCount(t, tt, "一:乙字段", 0)
		formBlurExpectCount(t, tt, "二:甲字段", 0)
		formRulesCheckField(t, tt, "甲字段", true, "一:甲字段")
		formRulesCheckField(t, tt, "乙字段", true, "二:乙字段")
		formRulesCheckField(t, tt, "丙字段", true, def.FormRequired)
		formBlurExpectErrors(t, instA, []string{"一:甲字段"})
		formBlurExpectErrors(t, instB, []string{"二:乙字段"})
		formBlurExpectErrors(t, instC, []string{def.FormRequired})
	})

	t.Run("duplicate-label-by-index", func(t *testing.T) {
		v0, v1 := ui.NewSignal(""), ui.NewSignal("x")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 420, func() {
			Form([]FormItemConfig{
				{
					Label: "重复", Help: "重复帮助",
					Rules: []FormRule{{Required: true}},
					Value: v0.Get, Child: func() { Input(v0, InputPlaceholder("重复一")) },
				},
				{
					Label: "重复", Help: "重复帮助",
					Rules: []FormRule{{Pattern: `^a+$`}},
					Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("重复二")) },
				},
			},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"required": "同必填:${label}",
					"pattern":  "同格式:${label}:${pattern}",
				}))
			formBlurBlank()
		})
		want := []string{"同必填:重复", "同格式:重复:^a+$"}
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("重复 Label ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectErrors(t, inst, want)

		// 按 index 单独更新：idx0 合法清错不影响 idx1 的模板错误；反之亦然。
		v0.Set("ok")
		formBlurFrames(tt)
		if got := inst.ValidateField(0); got != "" {
			t.Fatalf("重复 Label idx0 合法 ValidateField(0)=%q, want 空", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[0], 0)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectErrors(t, inst, []string{"", want[1]})
		if got := inst.ValidateField(1); got != want[1] {
			t.Fatalf("重复 Label idx1 ValidateField(1)=%q, want %q", got, want[1])
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectErrors(t, inst, []string{"", want[1]})

		v1.Set("aaa")
		formBlurFrames(tt)
		if got := inst.ValidateField(1); got != "" {
			t.Fatalf("重复 Label idx1 合法 ValidateField(1)=%q, want 空", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want[1], 0)
		formBlurExpectErrors(t, inst, []string{"", ""})
	})
}

// TestFormValidateMessagesDynamicThemeShowRebuild：Dynamic 重建可切换模板并
// 归零错误/关闭旧绑定（迟到旧回调不写新构建）；主题重建保留本次模板、错误
// 归零后重新校验仍用同一模板；ui.Show 卸载再显示重新应用模板并归零。
func TestFormValidateMessagesDynamicThemeShowRebuild(t *testing.T) {
	t.Run("dynamic-rebuild-swaps-template-and-resets", func(t *testing.T) {
		stage := ui.NewSignal(0)
		val := ui.NewSignal("")
		valueCalls := 0
		inst := NewFormInstance()
		var oldBinding *formInstanceBinding
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.Dynamic(func() {
				item := FormItemConfig{
					Label: "动态字段", Help: "动态帮助",
					Rules: []FormRule{{Required: true}},
					Value: func() string { valueCalls++; return val.Get() },
					Child: func() { Input(val, InputPlaceholder("动态输入")) },
				}
				if stage.Get() == 0 {
					Form([]FormItemConfig{item}, FormController(inst),
						FormValidateMessages(map[string]string{"required": "旧版:${label}"}))
					return
				}
				Form([]FormItemConfig{item}, FormController(inst),
					FormValidateMessages(map[string]string{"required": "新版:${label}"}))
			})
			formBlurBlank()
		})
		oldBinding = inst.currentBinding()
		if got := inst.ValidateField(0); got != "旧版:动态字段" {
			t.Fatalf("初始 ValidateField(0)=%q, want 旧版:动态字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "旧版:动态字段", 1)
		formBlurExpectErrors(t, inst, []string{"旧版:动态字段"})
		if valueCalls != 1 {
			t.Fatalf("初始校验 Value=%d, want 1", valueCalls)
		}

		stage.Set(1)
		formBlurFrames(tt)
		if !oldBinding.closed.Load() {
			t.Fatal("Dynamic 重建后旧绑定应已关闭")
		}
		formBlurExpectCount(t, tt, "旧版:动态字段", 0)
		formRulesCheckField(t, tt, "动态字段", false, "动态帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if valueCalls != 1 {
			t.Fatalf("重建本身不应校验: valueCalls=%d, want 1", valueCalls)
		}
		// 迟到的旧绑定失焦回调：closed 检查先于任何评估，不读旧 Value、不写新快照。
		oldBinding.validateOnBlur(0)
		formBlurFrames(tt)
		if valueCalls != 1 {
			t.Fatalf("旧迟到回调不应读旧 Value: valueCalls=%d, want 1", valueCalls)
		}
		formBlurExpectCount(t, tt, "新版:动态字段", 0)
		formBlurExpectErrors(t, inst, []string{""})

		if got := inst.ValidateField(0); got != "新版:动态字段" {
			t.Fatalf("重建后 ValidateField(0)=%q, want 新版:动态字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "旧版:动态字段", 0)
		formBlurExpectCount(t, tt, "新版:动态字段", 1)
		formBlurExpectErrors(t, inst, []string{"新版:动态字段"})

		// 换回旧模板：再次重建归零并重读。
		stage.Set(0)
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "新版:动态字段", 0)
		formBlurExpectErrors(t, inst, []string{""})
		if got := inst.ValidateField(0); got != "旧版:动态字段" {
			t.Fatalf("切回后 ValidateField(0)=%q, want 旧版:动态字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "旧版:动态字段", 1)
	})

	t.Run("theme-rebuild-keeps-template-resets-errors", func(t *testing.T) {
		rev := ui.NewSignal(0)
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.DynamicOn(rev.Get, func(v int) {
				if v == 0 {
					Apply(Light())
				} else {
					Apply(Dark())
				}
				Form([]FormItemConfig{{
					Label: "主题字段", Help: "主题帮助",
					Rules: []FormRule{{Required: true}},
					Value: val.Get, Child: func() { Input(val, InputPlaceholder("主题输入")) },
				}},
					FormController(inst),
					FormValidateMessages(map[string]string{"required": "主题模板:${label}"}))
			})
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "主题模板:主题字段" {
			t.Fatalf("亮色 ValidateField(0)=%q, want 主题模板:主题字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "主题模板:主题字段", 1)
		formRulesCheckField(t, tt, "主题字段", true, "主题模板:主题字段")
		formBlurExpectErrors(t, inst, []string{"主题模板:主题字段"})

		rev.Set(1)
		formBlurFrames(tt)
		tt.Frame()
		formBlurExpectCount(t, tt, "主题模板:主题字段", 0)
		formRulesCheckField(t, tt, "主题字段", false, "主题帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if got := inst.ValidateField(0); got != "主题模板:主题字段" {
			t.Fatalf("暗色 ValidateField(0)=%q, want 主题模板:主题字段（模板随本次构建保留）", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "主题模板:主题字段", 1)
		formRulesCheckField(t, tt, "主题字段", true, "主题模板:主题字段")

		rev.Set(0)
		formBlurFrames(tt)
		tt.Frame()
		formBlurExpectCount(t, tt, "主题模板:主题字段", 0)
		formRulesCheckField(t, tt, "主题字段", false, "主题帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if got := inst.ValidateField(0); got != "主题模板:主题字段" {
			t.Fatalf("切回亮色 ValidateField(0)=%q, want 主题模板:主题字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "主题模板:主题字段", 1)
	})

	t.Run("show-hide-reapplies-template-and-resets", func(t *testing.T) {
		open := ui.NewSignal(true)
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			ui.Show(open.Get, func() {
				Form([]FormItemConfig{{
					Label: "显隐字段", Help: "显隐帮助",
					Rules: []FormRule{{Required: true}},
					Value: val.Get, Child: func() { Input(val, InputPlaceholder("显隐输入")) },
				}}, FormController(inst),
					FormValidateMessages(map[string]string{"required": "显隐模板:${label}"}))
			})
			formBlurBlank()
		})
		if got := inst.ValidateField(0); got != "显隐模板:显隐字段" {
			t.Fatalf("显示时 ValidateField(0)=%q, want 显隐模板:显隐字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "显隐模板:显隐字段", 1)
		formBlurExpectErrors(t, inst, []string{"显隐模板:显隐字段"})

		open.Set(false)
		formBlurFrames(tt)
		if tt.HasText("显隐字段") || tt.HasText("显隐模板") {
			t.Fatalf("隐藏后旧 Form 不应残留: texts=%q", tt.Texts())
		}
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("隐藏后应解绑: GetFieldsError()=%v, want nil", errs)
		}
		open.Set(true)
		formBlurFrames(tt)
		formRulesCheckField(t, tt, "显隐字段", false, "显隐帮助")
		formBlurExpectErrors(t, inst, []string{""})
		formBlurExpectCount(t, tt, "显隐模板:显隐字段", 0)
		if got := inst.ValidateField(0); got != "显隐模板:显隐字段" {
			t.Fatalf("重新显示后 ValidateField(0)=%q, want 显隐模板:显隐字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "显隐模板:显隐字段", 1)
		formRulesCheckField(t, tt, "显隐字段", true, "显隐模板:显隐字段")
		formBlurExpectErrors(t, inst, []string{"显隐模板:显隐字段"})
	})
}

// TestFormValidateMessagesResetAndRevalidate：Form 级 onBlur + 模板：失焦显示
// 模板错误 → ResetFields 清错/恢复 Help → 下一次失焦重新按模板显示；显式校验
// 与重置同样使用模板。
func TestFormValidateMessagesResetAndRevalidate(t *testing.T) {
	val := ui.NewSignal("")
	inst := NewFormInstance()
	tt := newFormBlurTester(t, 390, 360, func() {
		Form([]FormItemConfig{{
			Label: "重置字段", Help: "重置帮助",
			Rules: []FormRule{{Required: true}},
			Value: val.Get, Child: func() { Input(val, InputPlaceholder("重置输入")) },
		}},
			FormController(inst),
			FormValidateTriggerOnBlur(),
			FormValidateMessages(map[string]string{"required": "重置模板:${label}"}),
			FormFooterSubmit(func(submit func()) {
				Button("重置", ButtonOnClick(func() { inst.ResetFields() }))
			}))
		formBlurBlank()
	})
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	formBlurExpectCount(t, tt, "重置模板:重置字段", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置模板:重置字段")
	formBlurExpectErrors(t, inst, []string{"重置模板:重置字段"})

	formBlurClick(t, tt, "重置")
	formBlurExpectCount(t, tt, "重置模板:重置字段", 0)
	formRulesCheckField(t, tt, "重置字段", false, "重置帮助")
	formBlurExpectErrors(t, inst, []string{""})

	// 重置后下一次失焦重新显示模板文案。
	formBlurClickInput(t, tt, "重置字段")
	formBlurLeave(t, tt)
	formBlurExpectCount(t, tt, "重置模板:重置字段", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置模板:重置字段")
	formBlurExpectErrors(t, inst, []string{"重置模板:重置字段"})

	// 重置后显式校验同样模板。
	formBlurClick(t, tt, "重置")
	formBlurExpectErrors(t, inst, []string{""})
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"重置模板:重置字段"}) {
		t.Fatalf("Reset 后 ValidateFields()=%v, want [重置模板:重置字段]", got)
	}
	formBlurFrames(tt)
	formBlurExpectCount(t, tt, "重置模板:重置字段", 1)
	formRulesCheckField(t, tt, "重置字段", true, "重置模板:重置字段")
	formBlurExpectErrors(t, inst, []string{"重置模板:重置字段"})
}

// TestFormValidateMessagesDisabledNoRulesNilValue：Disabled 字段失焦不校验但
// 显式校验仍用模板并显示；无规则字段（即使 Value 非 nil）不校验/不套模板/保持
// 旧提交；Rules 非空但 Value nil 的项按 ruleErrs 参与，value="" 走模板。
func TestFormValidateMessagesDisabledNoRulesNilValue(t *testing.T) {
	t.Run("disabled-field-explicit-template", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "禁用字段", Help: "禁用帮助",
				Rules: []FormRule{{Required: true}},
				Value: val.Get, Child: func() {
					Input(val, InputPlaceholder("禁用输入"), InputDisabled(true))
				},
			}}, FormController(inst),
				FormValidateMessages(map[string]string{"required": "禁用模板:${label}"}))
			formBlurBlank()
		})
		info, ok := tt.AccessByRole(ui.RoleTextField, "禁用字段")
		if !ok || info.Focusable {
			t.Fatalf("禁用字段应可定位且不可聚焦: ok=%v info=%+v", ok, info)
		}
		tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "禁用模板:禁用字段", 0)
		formBlurExpectErrors(t, inst, []string{""})
		if got := inst.ValidateField(0); got != "禁用模板:禁用字段" {
			t.Fatalf("禁用字段显式 ValidateField(0)=%q, want 禁用模板:禁用字段", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, "禁用模板:禁用字段", 1)
		formRulesCheckField(t, tt, "禁用字段", true, "禁用模板:禁用字段")
		formBlurExpectErrors(t, inst, []string{"禁用模板:禁用字段"})
	})

	t.Run("no-rules-field-ignores-template", func(t *testing.T) {
		val := ui.NewSignal("")
		submits, failed := 0, 0
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "无规则字段", Help: "无规则帮助",
				Value: val.Get, Child: func() { Input(val, InputPlaceholder("无规则输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"required": "不应出现:${label}"}),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }))
			formBlurBlank()
		})
		formBlurClickInput(t, tt, "无规则字段")
		tt.Type("x")
		formBlurFrames(tt)
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "不应出现:无规则字段", 0)
		formRulesCheckField(t, tt, "无规则字段", false, "无规则帮助")
		formBlurExpectErrors(t, inst, []string{""})
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("无规则 ValidateFields()=%v, want nil", got)
		}
		formBlurClick(t, tt, "提交")
		if submits != 1 || failed != 0 {
			t.Fatalf("无规则旧提交路径 submits=%d failed=%d, want 1/0", submits, failed)
		}
		formBlurExpectCount(t, tt, "不应出现:无规则字段", 0)
		formRulesCheckField(t, tt, "无规则字段", false, "无规则帮助")
	})

	t.Run("nil-value-with-rules-uses-template", func(t *testing.T) {
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 360, func() {
			Form([]FormItemConfig{{
				Label: "无值字段", Help: "无值帮助",
				Rules: []FormRule{{Required: true}},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("无值输入")) },
			}},
				FormController(inst),
				FormValidateTriggerOnBlur(),
				FormValidateMessages(map[string]string{"required": "无值模板:${label}"}))
			formBlurBlank()
		})
		formRulesCheckField(t, tt, "无值字段", false, "无值帮助")
		formBlurClickInput(t, tt, "无值字段")
		formBlurLeave(t, tt)
		formBlurExpectCount(t, tt, "无值模板:无值字段", 1)
		formRulesCheckField(t, tt, "无值字段", true, "无值模板:无值字段")
		formBlurExpectErrors(t, inst, []string{"无值模板:无值字段"})
		if got := inst.ValidateField(0); got != "无值模板:无值字段" {
			t.Fatalf("Value nil 的 Rules Required 显式校验=%q, want 无值模板:无值字段", got)
		}
	})
}

// TestFormValidateMessagesNoNewNodesTabAccessPixels：配置模板（初始无错）与未
// 配置时的初始整图/sha256、可见文本、读屏树（节点/角色/名称/描述/可聚焦性）
// 与 Tab 焦点顺序逐项相同；模板不生成节点；错误时仅规则文案按模板显示。
func TestFormValidateMessagesNoNewNodesTabAccessPixels(t *testing.T) {
	mkItems := func(v1, v2 *ui.Signal[string]) []FormItemConfig {
		return []FormItemConfig{
			{
				Label: "姓名", Required: true, Help: "姓名帮助",
				Rules: []FormRule{{Required: true}},
				Value: v1.Get, Child: func() { Input(v1, InputPlaceholder("姓名输入")) },
			},
			{
				Label: "手机号", Required: true, Help: "手机帮助",
				Rules: []FormRule{{Pattern: `^1\d{10}$`}},
				Value: v2.Get, Child: func() { Input(v2, InputPlaceholder("手机号输入")) },
			},
		}
	}
	v1a, v2a := ui.NewSignal(""), ui.NewSignal("123")
	v1b, v2b := ui.NewSignal(""), ui.NewSignal("123")
	instA, instB := NewFormInstance(), NewFormInstance()
	plain := newFormBlurTester(t, 390, 420, func() {
		Form(mkItems(v1a, v2a), FormController(instA))
		formBlurBlank()
	})
	templated := newFormBlurTester(t, 390, 420, func() {
		Form(mkItems(v1b, v2b), FormController(instB),
			FormValidateMessages(map[string]string{
				"required": "请填${label}",
				"pattern":  "格式错:${label}:${pattern}",
			}))
		formBlurBlank()
	})
	formFeedbackSameImage(t, templated, plain, "配置模板但初始无错时整图应与未配置逐字节一致")
	if h1, h2 := sha256.Sum256(templated.Image().Pix), sha256.Sum256(plain.Image().Pix); h1 != h2 {
		t.Fatalf("初始整图 sha256 不一致: templated=%x plain=%x", h1, h2)
	}
	if !slices.Equal(templated.Texts(), plain.Texts()) {
		t.Fatalf("初始可见文本不一致: templated=%q plain=%q", templated.Texts(), plain.Texts())
	}
	if !reflect.DeepEqual(templated.AccessAll(), plain.AccessAll()) {
		t.Fatalf("初始读屏树应完全一致（不新增节点/不改名称描述/可聚焦性）:\ntemplated=%+v\nplain=%+v",
			templated.AccessAll(), plain.AccessAll())
	}
	// Tab 焦点顺序一致。
	tabNames := func(tt *ui.Tester) []string {
		var out []string
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			name := ""
			for _, ai := range tt.AccessAll() {
				if ai.Focused {
					name = ai.Name
				}
			}
			out = append(out, name)
		}
		return out
	}
	if a, b := tabNames(templated), tabNames(plain); !slices.Equal(a, b) {
		t.Fatalf("Tab 焦点顺序应一致: templated=%v plain=%v", a, b)
	}
	// 触发错误后模板只改规则文案/Invalid/Description；不出现无模板文案。
	if got := instB.ValidateFields(); !slices.Equal(got, []string{"请填姓名", `格式错:手机号:^1\d{10}$`}) {
		t.Fatalf("模板 ValidateFields()=%v", got)
	}
	if got := instA.ValidateFields(); !slices.Equal(got, []string{"必填", "格式不正确"}) {
		t.Fatalf("未配置 ValidateFields()=%v", got)
	}
	formBlurFrames(templated)
	formBlurFrames(plain)
	formBlurExpectCount(t, templated, "请填姓名", 1)
	formBlurExpectCount(t, templated, `格式错:手机号:^1\d{10}$`, 1)
	formBlurExpectCount(t, templated, "必填", 0)
	formBlurExpectCount(t, templated, "格式不正确", 0)
	formRulesCheckField(t, templated, "姓名", true, "请填姓名")
	formRulesCheckField(t, templated, "手机号", true, `格式错:手机号:^1\d{10}$`)
	formBlurExpectCount(t, plain, "必填", 1)
	formBlurExpectCount(t, plain, "格式不正确", 1)
	formRulesCheckField(t, plain, "姓名", true, "必填")
	formRulesCheckField(t, plain, "手机号", true, "格式不正确")
}

// TestFormValidateMessagesPatternRawAndTokenEdgeCases：模板按对应键实际可用
// 变量集合展开——required 仅 label；string.min=label/min；string.max=label/max；
// pattern=label/pattern；不适用于该键的已知变量（即使规则设置了对应字段）与
// 未知/大小写不同/无花括号 token 均原样保留；${pattern} 为 Pattern 原串，不加
// 斜杠、保留反斜杠/斜杠；模板与 Message 均为单趟替换，替换值不再二次扫描。
func TestFormValidateMessagesPatternRawAndTokenEdgeCases(t *testing.T) {
	t.Run("string-min-key-available-vars", func(t *testing.T) {
		pat := `^a/b\d+$`
		v := ui.NewSignal("x") // 长度 1 < MinLen 2 → 失败走 string.min 模板
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "路径", Help: "路径帮助",
				Rules: []FormRule{{MinLen: 2, MaxLen: 5, Pattern: pat}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("路径输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"string.min": "T:${label}|${min}|${max}|${pattern}|${foo}|${LABEL}|$label",
				}))
			formBlurBlank()
		})
		// string.min 仅展开 label/min；max/pattern 虽由规则设置但不可用于该键，原样保留。
		want := `T:路径|2|${max}|${pattern}|${foo}|${LABEL}|$label`
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("string.min 变量集合展开=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "路径", true, want)
	})

	t.Run("required-key-only-label", func(t *testing.T) {
		pat := `^a/b\d+$`
		v := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "必填路径", Help: "必填路径帮助",
				Rules: []FormRule{{Required: true, MinLen: 2, MaxLen: 5, Pattern: pat}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("必填路径输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"required": "R:${label}|${min}|${max}|${pattern}|${foo}|${LABEL}|$label",
				}))
			formBlurBlank()
		})
		// required 仅展开 label；min/max/pattern 即使规则已设置也保持字面量。
		want := `R:必填路径|${min}|${max}|${pattern}|${foo}|${LABEL}|$label`
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("required 变量集合展开=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "必填路径", true, want)
	})

	t.Run("string-max-key-available-vars", func(t *testing.T) {
		pat := `^a/b\d+$`
		v := ui.NewSignal("😀😀") // 2 rune：MinLen 2 通过，MaxLen 1 失败
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "上限", Help: "上限帮助",
				Rules: []FormRule{{MinLen: 2, MaxLen: 1, Pattern: pat}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("上限输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"string.max": "X:${label}|${max}|${min}|${pattern}|${foo}",
				}))
			formBlurBlank()
		})
		// string.max 仅展开 label/max；min/pattern 原样保留。
		want := `X:上限|1|${min}|${pattern}|${foo}`
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("string.max 变量集合展开=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "上限", true, want)
	})

	t.Run("pattern-key-available-vars", func(t *testing.T) {
		pat := `^a/b\d+$`
		v := ui.NewSignal("no-match") // MinLen 1/MaxLen 10 通过，Pattern 不匹配
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "正则", Help: "正则帮助",
				Rules: []FormRule{{MinLen: 1, MaxLen: 10, Pattern: pat}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("正则输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{
					"pattern": "P:${label}|${pattern}|${min}|${max}|${foo}|${LABEL}|$label",
				}))
			formBlurBlank()
		})
		// pattern 仅展开 label/pattern；pattern 为原串无斜杠；min/max 原样保留。
		want := `P:正则|^a/b\d+$|${min}|${max}|${foo}|${LABEL}|$label`
		got := inst.ValidateField(0)
		if got != want {
			t.Fatalf("pattern 变量集合展开=%q, want %q", got, want)
		}
		if strings.HasPrefix(got, "/") {
			t.Fatal("不应给 pattern 加前缀斜杠")
		}
		if strings.Contains(got, "/^a") {
			t.Fatal("pattern 不应被 /.../ 包裹")
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
		formRulesCheckField(t, tt, "正则", true, want)
	})

	t.Run("pattern-template-raw-mismatch", func(t *testing.T) {
		pat := `^foo/bar\\d+$` // 原串包含斜杠与转义
		v := ui.NewSignal("no-match")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "原始", Help: "原始帮助",
				Rules: []FormRule{{Pattern: pat}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("原始输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"pattern": "raw=[${pattern}]"}))
			formBlurBlank()
		})
		want := "raw=[" + pat + "]"
		got := inst.ValidateField(0)
		if got != want {
			t.Fatalf("pattern 模板=%q, want %q", got, want)
		}
		if strings.HasPrefix(got, "raw=[/") || strings.HasSuffix(got, "/]") {
			t.Fatalf("pattern 不应包裹斜杠: %q", got)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
	})

	t.Run("single-pass-template-no-double-expansion", func(t *testing.T) {
		// Label 本身含 string.min 可用的 ${min}；模板 ${label} 的单趟替换结果为
		// 字面 ${min}，不得再被同一趟的 ${min}=2 规则二次展开；模板自身 ${min}
		// 仍正常展开为 2（值 "a" 长度 1 < MinLen 2 失败）。
		v := ui.NewSignal("a")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "${min}", Help: "不二次帮助",
				Rules: []FormRule{{MinLen: 2}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("不二次输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"string.min": "L[${label}]M${min}"}))
			formBlurBlank()
		})
		want := "L[${min}]M2"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("模板单趟替换=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
	})

	t.Run("single-pass-message-no-double-expansion", func(t *testing.T) {
		// Label 本身含 ${max}；Message 的 ${label} 替换结果不得再被 Message 的
		// ${max}=5 规则二次展开；Message 自身 ${max} 正常展开（MinLen 2 失败）。
		v := ui.NewSignal("a")
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 340, func() {
			Form([]FormItemConfig{{
				Label: "${max}", Help: "消息不二次帮助",
				Rules: []FormRule{{
					MinLen: 2, MaxLen: 5,
					Message: "M[${label}]M${max}",
				}},
				Value: v.Get, Child: func() { Input(v, InputPlaceholder("消息不二次输入")) },
			}},
				FormController(inst),
				FormValidateMessages(map[string]string{"string.min": "模板不应使用"}))
			formBlurBlank()
		})
		want := "M[${max}]M5"
		if got := inst.ValidateField(0); got != want {
			t.Fatalf("Message 单趟替换=%q, want %q", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectCount(t, tt, want, 1)
	})
}

// TestFormValidateMessagesLegacyWrapperNoContextRaw（R20-03）：未导出旧兼容
// wrapper formRuleErrorStop / formRulesErrorStop / formRulesError / formRuleError
// 传 nil 上下文时保持旧原文语义——rule.Message 原样返回、不展开 ${label}/
// ${min} 等变量（无 Message 仍回退旧 Locale）；带非 nil 上下文的
// formRulesErrorStopCtx 与生产 Form 路径即使 label 为空也按可用变量集合展开
// （有上下文但 label 为空 != 无上下文）。旧无变量 Message 两条路径均不变。
func TestFormValidateMessagesLegacyWrapperNoContextRaw(t *testing.T) {
	t.Run("rule-error-stop-nil-context-keeps-message-raw", func(t *testing.T) {
		rule := FormRule{
			Required: true, MinLen: 2, MaxLen: 5, Pattern: `^a+$`,
			Message: "请填写${label} / ${min} / ${max} / ${pattern} / ${foo}",
		}
		got, ok := formRuleErrorStop(rule, "", nil)
		if !ok || got != rule.Message {
			t.Fatalf("formRuleErrorStop nil context: (%q, %v), want (%q, true)", got, ok, rule.Message)
		}
	})

	t.Run("rule-error-and-rules-error-nil-context-keep-message-raw", func(t *testing.T) {
		rule := FormRule{Required: true, Message: "请填写${label}"}
		if got := formRuleError(rule, ""); got != rule.Message {
			t.Fatalf("formRuleError nil context=%q, want %q", got, rule.Message)
		}
		rules := []FormRule{{}, {Required: true, Message: "请填写${label} / ${min}"}}
		want := rules[1].Message
		if got, ok := formRulesErrorStop(rules, "", nil); !ok || got != want {
			t.Fatalf("formRulesErrorStop nil context: (%q, %v), want (%q, true)", got, ok, want)
		}
		if got := formRulesError(rules, ""); got != want {
			t.Fatalf("formRulesError nil context=%q, want %q", got, want)
		}
	})

	t.Run("nil-context-no-message-locale-fallback", func(t *testing.T) {
		def := DefaultLocale()
		cases := []struct {
			name string
			rule FormRule
			val  string
			want string
		}{
			{"required", FormRule{Required: true}, "", def.FormRequired},
			{"pattern", FormRule{Pattern: `^a+$`}, "b", def.FormPattern},
			{"min", FormRule{MinLen: 3}, "a", fmt.Sprintf(def.FormMinLenFormat, 3)},
			{"max", FormRule{MaxLen: 1}, "ab", fmt.Sprintf(def.FormMaxLenFormat, 1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				got, ok := formRuleErrorStop(tc.rule, tc.val, nil)
				if !ok || got != tc.want {
					t.Fatalf("nil context no-Message %s: (%q, %v), want (%q, true)", tc.name, got, ok, tc.want)
				}
				if got := formRuleError(tc.rule, tc.val); got != tc.want {
					t.Fatalf("formRuleError no-Message %s=%q, want %q", tc.name, got, tc.want)
				}
			})
		}
	})

	t.Run("nil-context-old-message-without-vars-unchanged", func(t *testing.T) {
		rule := FormRule{Required: true, Message: "旧消息不变"}
		if got, ok := formRuleErrorStop(rule, "", nil); !ok || got != "旧消息不变" {
			t.Fatalf("旧无变量 Message formRuleErrorStop=(%q, %v), want (旧消息不变, true)", got, ok)
		}
		if got := formRuleError(rule, ""); got != "旧消息不变" {
			t.Fatalf("旧无变量 Message formRuleError=%q, want 旧消息不变", got)
		}
		if got := formRulesError([]FormRule{rule}, ""); got != "旧消息不变" {
			t.Fatalf("旧无变量 Message formRulesError=%q, want 旧消息不变", got)
		}
	})

	t.Run("ctx-empty-label-still-expands-message", func(t *testing.T) {
		// 有上下文但 label 为空：Message 的 ${label} 展开为空串，规则实际设置的
		// ${min} 仍展开；这不是无上下文原文路径。
		rule := FormRule{Required: true, MinLen: 2, Message: "请填写${label} / ${min}"}
		for _, label := range []string{"", "   "} {
			got, ok := formRulesErrorStopCtx([]FormRule{rule}, "", &formValidateMessageContext{label: label}, nil)
			if !ok || got != "请填写 / 2" {
				t.Fatalf("非 nil context label=%q: (%q, %v), want (请填写 / 2, true)", label, got, ok)
			}
		}
		// 非 nil 上下文、无 Message 时仍回退 Locale（没有模板）。
		def := DefaultLocale()
		if got, ok := formRuleErrorStopCtx(FormRule{Required: true}, "", &formValidateMessageContext{label: ""}, nil); !ok || got != def.FormRequired {
			t.Fatalf("非 nil context 无 Message=%q/%v, want %q/true", got, ok, def.FormRequired)
		}
	})

	t.Run("ctx-with-label-expands-message-and-template", func(t *testing.T) {
		// 带上下文：Message 按规则实际设置展开（MinLen>0 的 ${min} 展开；未设
		// MaxLen 的 ${max} 保留）。
		msgRule := FormRule{Required: true, MinLen: 2, Message: "消息:${label}:${min}:${max}"}
		got, ok := formRulesErrorStopCtx([]FormRule{msgRule}, "", &formValidateMessageContext{label: "姓名"}, nil)
		if !ok || got != "消息:姓名:2:${max}" {
			t.Fatalf("带 context Message=(%q, %v), want (消息:姓名:2:${max}, true)", got, ok)
		}
		// 带上下文：模板按对应键可用变量展开（string.min 可展开 label/min）。
		mc := &formValidateMessageContext{
			label:    "姓名",
			messages: map[string]string{"string.min": "模板:${label}:${min}"},
		}
		got, ok = formRulesErrorStopCtx([]FormRule{{MinLen: 2}}, "a", mc, nil)
		if !ok || got != "模板:姓名:2" {
			t.Fatalf("带 context 模板=(%q, %v), want (模板:姓名:2, true)", got, ok)
		}
		// required 模板仅 label 可用，${min} 保持字面量。
		mcReq := &formValidateMessageContext{
			label:    "姓名",
			messages: map[string]string{"required": "必填:${label}/${min}"},
		}
		got, ok = formRulesErrorStopCtx([]FormRule{{Required: true, MinLen: 2}}, "", mcReq, nil)
		if !ok || got != "必填:姓名/${min}" {
			t.Fatalf("带 context required 模板=(%q, %v), want (必填:姓名/${min}, true)", got, ok)
		}
	})

	t.Run("production-path-still-expands-including-empty-label", func(t *testing.T) {
		vals := []*ui.Signal[string]{ui.NewSignal(""), ui.NewSignal("a"), ui.NewSignal("")}
		inst := NewFormInstance()
		tt := newFormBlurTester(t, 390, 440, func() {
			Form([]FormItemConfig{
				{
					Label: "姓名", Help: "姓名帮助",
					Rules: []FormRule{{Required: true, MinLen: 2, Message: "生产消息:${label}/${min}/${max}"}},
					Value: vals[0].Get, Child: func() { Input(vals[0], InputPlaceholder("生产姓名输入")) },
				},
				{
					Label: "短名", Help: "短名帮助",
					Rules: []FormRule{{MinLen: 2}},
					Value: vals[1].Get, Child: func() { Input(vals[1], InputPlaceholder("生产短名输入")) },
				},
				{
					Label: "", Help: "空标签帮助",
					Rules: []FormRule{{Required: true, MinLen: 2, Message: "生产空标签:${label}/${min}"}},
					Value: vals[2].Get, Child: func() { Input(vals[2], InputPlaceholder("生产空标签输入")) },
				},
			},
				FormController(inst),
				FormValidateMessages(map[string]string{"string.min": "生产模板:${label}:${min}"}))
			formBlurBlank()
		})
		want := []string{
			"生产消息:姓名/2/${max}",
			"生产模板:短名:2",
			"生产空标签:/2",
		}
		if got := inst.ValidateFields(); !slices.Equal(got, want) {
			t.Fatalf("生产路径 ValidateFields()=%v, want %v", got, want)
		}
		formBlurFrames(tt)
		formBlurExpectErrors(t, inst, want)
		formBlurExpectCount(t, tt, want[0], 1)
		formBlurExpectCount(t, tt, want[1], 1)
		formBlurExpectCount(t, tt, want[2], 1)
		formBlurExpectCount(t, tt, "请填写", 0)
	})
}

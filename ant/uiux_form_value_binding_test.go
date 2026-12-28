package ant_test

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- FormItemValueBinding / SetFieldValue / SetFieldsValue ----------

// 绑定 getter/setter 的基础读写：setter 写回 getter 读取的信号后输入框显示新值；
// 返回值 true 只表示 setter 被调用（不要求 getter 同步）；未知 label 不调用 setter。
func TestFormValueBindingBasicReadWriteAndSetterCallCount(t *testing.T) {
	t.Run("WritesThroughGetterSignal", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var got []string
		tt := fiMount(t, 220, func() {
			ant.FormItem("名称", func() {
				ant.TextInput(sig, ant.Placeholder("名称输入"))
			}, ant.FormItemValueBinding(sig.Get, func(v string) {
				got = append(got, v)
				sig.Set(v)
			}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if v := fxField(t, tt, "名称").Value; v != "" {
			t.Fatalf("初始输入值=%q, want 空串", v)
		}
		if !inst.SetFieldValue("名称", "张三") {
			t.Fatal("SetFieldValue(名称, 张三) 应返回 true")
		}
		if !slices.Equal(got, []string{"张三"}) || sig.Peek() != "张三" {
			t.Fatalf("setter 调用=%v sig=%q, want [张三] / 张三", got, sig.Peek())
		}
		tt.Frame()
		if v := fxField(t, tt, "名称").Value; v != "张三" {
			t.Fatalf("写回后输入框值=%q, want 张三（getter 实时读取）", v)
		}
		if !inst.SetFieldValue("名称", "李四") || sig.Peek() != "李四" || len(got) != 2 {
			t.Fatalf("第二次写入: sig=%q calls=%v", sig.Peek(), got)
		}
		tt.Frame()
		if v := fxField(t, tt, "名称").Value; v != "李四" {
			t.Fatalf("第二次写回后输入框值=%q, want 李四", v)
		}
		if inst.SetFieldValue("未知字段", "x") {
			t.Fatal("未知 label 不应返回 true")
		}
		if len(got) != 2 || inst.GetFieldError("名称") != "" {
			t.Fatalf("未知 label 不应调用 setter/写错误: calls=%v err=%q", got, inst.GetFieldError("名称"))
		}
		if errs := inst.ValidateFields(); errs != nil {
			t.Fatalf("无规则字段 ValidateFields()=%v, want nil", errs)
		}
	})

	t.Run("TrueOnlyMeansSetterCalled", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var calls []string
		tt := fiMount(t, 220, func() {
			ant.FormItem("不写回", func() {
				ant.TextInput(ui.NewSignal("旧值"), ant.Placeholder("不写回输入"))
			}, ant.FormItemValueBinding(func() string { return "旧值" }, func(v string) {
				calls = append(calls, v)
			}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()
		if !inst.SetFieldValue("不写回", "新值") {
			t.Fatal("setter 被调用时应返回 true，即使它没有写回 getter")
		}
		if !slices.Equal(calls, []string{"新值"}) {
			t.Fatalf("setter calls=%v, want [新值]", calls)
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("getter 未同步时 ValidateFields()=%v", got)
		}
	})
}

// 旧 FormItemValue、只读绑定（nil set）、nil getter 只写、nil getter+setter 与
// 普通无值 FormItem 的只读/无值语义，以及旧 FormItemValue 实时校验零变化。
func TestFormValueBindingReadOnlySources(t *testing.T) {
	t.Run("LegacyFormItemValueHasNoSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := fiMount(t, 260, func() {
			ant.FormItem("旧字段", func() {
				ant.TextInput(sig, ant.Placeholder("旧字段输入"))
			}, ant.FormItemValue(sig.Get), ant.FormItemRules(ant.FormRule{Required: true, Message: "旧字段必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if inst.SetFieldValue("旧字段", "x") {
			t.Fatal("FormItemValue 无 setter，SetFieldValue 应返回 false")
		}
		if got := inst.SetFieldsValue(map[string]string{"旧字段": "x"}); got == nil || len(got) != 0 {
			t.Fatalf("FormItemValue SetFieldsValue()=%v, want 非 nil 空切片", got)
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"旧字段必填"}) {
			t.Fatalf("旧 FormItemValue ValidateFields()=%v, want [旧字段必填]", got)
		}
		if sig.Peek() != "" {
			t.Fatalf("SetFieldValue 不应借用旧 getter 写值: sig=%q", sig.Peek())
		}
	})

	t.Run("NilSetterIsReadOnly", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := fiMount(t, 260, func() {
			ant.FormItem("只读", func() {
				ant.TextInput(sig, ant.Placeholder("只读输入"))
			}, ant.FormItemValueBinding(sig.Get, nil), ant.FormItemRules(ant.FormRule{Required: true, Message: "只读必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if inst.SetFieldValue("只读", "x") {
			t.Fatal("nil set 等同只读，SetFieldValue 应返回 false")
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"只读必填"}) {
			t.Fatalf("nil set 的 getter 仍应参与校验: ValidateFields()=%v", got)
		}
	})

	t.Run("NilGetterSetterOnly", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var calls []string
		var finish int
		tt := fiMount(t, 280, func() {
			ant.FormItem("只写", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("只写输入"))
			}, ant.FormItemValueBinding(nil, func(v string) { calls = append(calls, v) }),
				ant.FormItemRequired(), ant.FormItemRules(ant.FormRule{Required: true, Message: "不应校验"}),
				ant.FormItemHelp("只写帮助"))
		}, ant.FormController(inst), ant.FormOnFinish(func() { finish++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if !inst.SetFieldValue("只写", "值") {
			t.Fatal("nil get 但 setter 非 nil 时 SetFieldValue 应可写")
		}
		if !slices.Equal(calls, []string{"值"}) {
			t.Fatalf("setter calls=%v, want [值]", calls)
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("nil getter 不应校验: ValidateFields()=%v", got)
		}
		inst.Submit()
		if finish != 1 {
			t.Fatalf("nil getter 无规则字段 Submit 应成功: finish=%d", finish)
		}
		if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"只写": ""}) {
			t.Fatalf("GetFieldsError()=%v, want {只写: \"\"}", errs)
		}
	})

	t.Run("NilGetterNilSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		tt := fiMount(t, 220, func() {
			ant.FormItem("双无", func() {}, ant.FormItemValueBinding(nil, nil))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()
		if inst.SetFieldValue("双无", "x") {
			t.Fatal("nil getter 且 nil setter 时 SetFieldValue 应返回 false")
		}
		if got := inst.SetFieldsValue(map[string]string{"双无": "x"}); got == nil || len(got) != 0 {
			t.Fatalf("SetFieldsValue()=%v, want 非 nil 空切片", got)
		}
	})

	t.Run("PlainFormItemWithoutValue", func(t *testing.T) {
		inst := ant.NewFormInstance()
		tt := fiMount(t, 220, func() {
			ant.FormItem("无值", func() {}, ant.FormItemRequired(), ant.FormItemRules(ant.FormRule{Required: true, Message: "无值必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()
		if inst.SetFieldValue("无值", "x") {
			t.Fatal("无 FormItemValueBinding 的字段不可写")
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("无 getter 的字段不参与规则校验: ValidateFields()=%v", got)
		}
	})
}

// FormItemValueBinding 与 FormItemValue 同时出现时按选项调用顺序最后者胜出。
func TestFormValueBindingOptionLastWins(t *testing.T) {
	t.Run("BindingThenValueClearsSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var callsA []string
		tt := fiMount(t, 260, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, func(v string) { callsA = append(callsA, v); sig.Set(v) }),
				ant.FormItemValue(sig.Get), ant.FormItemRules(ant.FormRule{Required: true, Message: "末项必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if inst.SetFieldValue("字段", "x") {
			t.Fatal("后调用 FormItemValue 应清空 setter")
		}
		if len(callsA) != 0 {
			t.Fatalf("旧 setter 不应调用: %v", callsA)
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"末项必填"}) {
			t.Fatalf("getter 仍应参与校验: ValidateFields()=%v", got)
		}
	})

	t.Run("ValueThenBindingSetsSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var callsB []string
		tt := fiMount(t, 260, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValue(sig.Get),
				ant.FormItemValueBinding(sig.Get, func(v string) { callsB = append(callsB, v); sig.Set(v) }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "末项必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"末项必填"}) {
			t.Fatalf("初始 ValidateFields()=%v, want [末项必填]", got)
		}
		if !inst.SetFieldValue("字段", "x") || sig.Peek() != "x" {
			t.Fatalf("后调用 FormItemValueBinding 应重设 getter/setter: sig=%q calls=%v", sig.Peek(), callsB)
		}
		if !slices.Equal(callsB, []string{"x"}) {
			t.Fatalf("setter calls=%v, want [x]", callsB)
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("写回后 ValidateFields()=%v, want nil", got)
		}
	})

	t.Run("BindingValueBindingLastSetterWins", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var callsA, callsB []string
		tt := fiMount(t, 260, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, func(v string) { callsA = append(callsA, v); sig.Set("A") }),
				ant.FormItemValue(sig.Get),
				ant.FormItemValueBinding(sig.Get, func(v string) { callsB = append(callsB, v); sig.Set(v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()
		if !inst.SetFieldValue("字段", "B") || sig.Peek() != "B" {
			t.Fatalf("最后 binding 应胜出: sig=%q callsA=%v callsB=%v", sig.Peek(), callsA, callsB)
		}
		if len(callsA) != 0 || !slices.Equal(callsB, []string{"B"}) {
			t.Fatalf("只应调用最后 setter: callsA=%v callsB=%v", callsA, callsB)
		}
	})

	t.Run("BindingThenNilSetterIsReadOnly", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var callsA []string
		tt := fiMount(t, 260, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, func(v string) { callsA = append(callsA, v) }),
				ant.FormItemValueBinding(sig.Get, nil),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "只读必填"}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if inst.SetFieldValue("字段", "x") || len(callsA) != 0 {
			t.Fatalf("最后一次 binding 的 nil set 应清掉旧 setter: callsA=%v", callsA)
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"只读必填"}) {
			t.Fatalf("getter 仍应参与校验: ValidateFields()=%v", got)
		}
	})
}

// binding 的 getter 与 FormItemValue 等价：Required / Rules / Depends / Validate /
// Submit 都读取绑定值；setter 写入后校验看到新值；SetFieldValue 自身不触发回调。
func TestFormValueBindingRulesDependsValidateSubmit(t *testing.T) {
	inst := ant.NewFormInstance()
	user := ui.NewSignal("ab")
	pass := ui.NewSignal("secret")
	confirm := ui.NewSignal("other")
	var finish, finishFailed, validateFailed int
	var failedArgs []string
	tt := fiMount(t, 400, func() {
		ant.FormItem("用户名", func() {
			ant.TextInput(user, ant.Placeholder("用户名输入"))
		}, ant.FormItemRequired(),
			ant.FormItemValueBinding(user.Get, func(v string) { user.Set(v) }),
			ant.FormItemRules(ant.FormRule{MinLen: 3, Message: "用户名至少3个字符"}))
		ant.FormItem("密码", func() {
			ant.TextInput(pass, ant.Placeholder("密码输入"))
		}, ant.FormItemRequired(),
			ant.FormItemValueBinding(pass.Get, func(v string) { pass.Set(v) }))
		ant.FormItem("确认密码", func() {
			ant.TextInput(confirm, ant.Placeholder("确认密码输入"))
		}, ant.FormItemValueBinding(confirm.Get, func(v string) { confirm.Set(v) }),
			ant.FormItemDepends(map[string]func() string{"密码": pass.Get},
				func(cur string, deps map[string]string) string {
					if cur != deps["密码"] {
						return "两次密码不一致"
					}
					return ""
				}))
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

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"用户名至少3个字符", "两次密码不一致"}) {
		t.Fatalf("初始 ValidateFields()=%v", got)
	}
	if !inst.SetFieldValue("用户名", "abc") || !inst.SetFieldValue("确认密码", "secret") {
		t.Fatal("SetFieldValue 写入失败")
	}
	if errs := inst.ValidateFields(); errs != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", errs)
	}
	// Required 与 Depends 的当前值来自 binding getter：清空密码同时触发两者。
	if !inst.SetFieldValue("密码", "") {
		t.Fatal("SetFieldValue(密码, 空) 失败")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项", "两次密码不一致"}) {
		t.Fatalf("密码清空后 ValidateFields()=%v", got)
	}
	if !inst.SetFieldValue("密码", "secret") {
		t.Fatal("SetFieldValue(密码) 失败")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("恢复密码后 ValidateFields()=%v, want nil", got)
	}
	// 以上 SetFieldValue 本身不应触发提交回调。
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("SetFieldValue 不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}
	// Submit 失败路径读取 setter 写入后的新值。
	if !inst.SetFieldValue("用户名", "x") {
		t.Fatal("SetFieldValue(用户名, x) 失败")
	}
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("失败 Submit 回调计数=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if !slices.Equal(failedArgs, []string{"用户名至少3个字符"}) {
		t.Fatalf("OnValidateFailed 明细=%v", failedArgs)
	}
	if inst.GetFieldError("用户名") != "用户名至少3个字符" {
		t.Fatalf("失败后 GetFieldError=%q", inst.GetFieldError("用户名"))
	}
	if !inst.SetFieldValue("用户名", "abc") {
		t.Fatal("SetFieldValue(用户名, abc) 失败")
	}
	inst.Submit()
	if finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 回调计数=%d/%d/%d, want 1/1/1", finish, finishFailed, validateFailed)
	}
	if inst.GetFieldError("用户名") != "" {
		t.Fatalf("成功后 GetFieldError=%q, want 空串", inst.GetFieldError("用户名"))
	}
}

// nil/零值/未绑定实例的 SetFieldValue(s) 安全契约；未绑定实例不会触及挂载表单的 setter。
func TestFormValueBindingNilGetZeroAndUnboundSafety(t *testing.T) {
	var nilInst *ant.FormInstance
	zero := &ant.FormInstance{}
	fresh := ant.NewFormInstance()
	for _, tc := range []struct {
		name string
		inst *ant.FormInstance
	}{
		{"nil", nilInst},
		{"zero", zero},
		{"new", fresh},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inst := tc.inst
			if got, ok := fiCall(t, tc.name+" SetFieldValue", func() any { return inst.SetFieldValue("任意", "值") }).(bool); !ok || got {
				t.Fatalf("未绑定 SetFieldValue=(%v,%v), want false", got, ok)
			}
			if got := fiStrings(t, fiCall(t, tc.name+" SetFieldsValue nil", func() any {
				return inst.SetFieldsValue(nil)
			}), "SetFieldsValue(nil)"); got == nil || len(got) != 0 {
				t.Fatalf("未绑定 SetFieldsValue(nil)=%#v, want 非 nil 空切片", got)
			}
			if got := fiStrings(t, fiCall(t, tc.name+" SetFieldsValue map", func() any {
				return inst.SetFieldsValue(map[string]string{"任意": "值"})
			}), "SetFieldsValue(map)"); got == nil || len(got) != 0 {
				t.Fatalf("未绑定 SetFieldsValue(map)=%#v, want 非 nil 空切片", got)
			}
		})
	}

	t.Run("UnboundInstanceDoesNotReachMountedSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		var calls []string
		tt := fiMount(t, 220, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, func(v string) {
				calls = append(calls, v)
				sig.Set(v)
			}))
		}, ant.FormController(nil))
		defer tt.Close()
		tt.Frame()
		if inst.SetFieldValue("字段", "x") {
			t.Fatal("未绑定实例不应写入无控制器的表单")
		}
		if got := inst.SetFieldsValue(map[string]string{"字段": "y"}); got == nil || len(got) != 0 {
			t.Fatalf("未绑定 SetFieldsValue()=%v, want 非 nil 空切片", got)
		}
		if len(calls) != 0 || sig.Peek() != "" {
			t.Fatalf("未绑定实例不应调用 setter: calls=%v sig=%q", calls, sig.Peek())
		}
	})
}

// ui.Dynamic 重建 FormItem：新注册的 setter 替换旧 setter，旧 setter 永不调用；
// getter/Rules 也随新注册刷新。
func TestFormValueBindingDynamicRebuildReplacesSetter(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	var callsA, callsB []string
	tt := fiMount(t, 320, func() {
		ui.Dynamic(func() {
			if stage.Get() == 0 {
				ant.FormItem("动态", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("动态输入"))
				}, ant.FormItemValueBinding(func() string { return "a" }, func(v string) {
					callsA = append(callsA, v)
				}), ant.FormItemRules(ant.FormRule{
					Check: func(s string) bool { return s == "b" }, Message: "A规则",
				}))
				return
			}
			ant.FormItem("动态", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("动态输入"))
			}, ant.FormItemValueBinding(func() string { return "b" }, func(v string) {
				callsB = append(callsB, v)
			}), ant.FormItemRules(ant.FormRule{
				Check: func(s string) bool { return s == "c" }, Message: "B规则",
			}))
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.Frame()

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"A规则"}) {
		t.Fatalf("初始 ValidateFields()=%v, want [A规则]", got)
	}
	if !inst.SetFieldValue("动态", "one") {
		t.Fatal("初次 SetFieldValue 应返回 true")
	}
	if !slices.Equal(callsA, []string{"one"}) || len(callsB) != 0 {
		t.Fatalf("初次写入 setter: A=%v B=%v", callsA, callsB)
	}

	stage.Set(1)
	tt.Frame()
	if len(callsA) != 1 || len(callsB) != 0 {
		t.Fatalf("重建本身不应调用 setter: A=%v B=%v", callsA, callsB)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"B规则"}) {
		t.Fatalf("重建后 ValidateFields()=%v, want [B规则]", got)
	}
	if !inst.SetFieldValue("动态", "two") {
		t.Fatal("重建后 SetFieldValue 应返回 true")
	}
	if !slices.Equal(callsB, []string{"two"}) || len(callsA) != 1 {
		t.Fatalf("重建后应只调用新 setter: A=%v B=%v", callsA, callsB)
	}
	if !inst.SetFieldValue("动态", "three") {
		t.Fatal("再次写入应为 true")
	}
	if len(callsA) != 1 || !slices.Equal(callsB, []string{"two", "three"}) {
		t.Fatalf("旧 setter 不应复活: A=%v B=%v", callsA, callsB)
	}
}

// ui.Show 隐藏字段不可写（旧注册清除），重显后新 setter 可写；窗口关闭（Tester.Close）
// 后 SetFieldValue 返回 false、SetFieldsValue 返回非 nil 空切片且不再调用旧 setter。
func TestFormValueBindingShowHideAndCleanup(t *testing.T) {
	inst := ant.NewFormInstance()
	show := ui.NewSignal(true)
	input := ui.NewSignal("")
	var setCalls []string
	tt := fiMount(t, 300, func() {
		ui.Show(show.Get, func() {
			ant.FormItem("显隐", func() {
				ant.TextInput(input, ant.Placeholder("显隐输入"))
			}, ant.FormItemValueBinding(input.Get, func(v string) {
				setCalls = append(setCalls, v)
				input.Set(v)
			}))
		})
	}, ant.FormController(inst))
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !inst.SetFieldValue("显隐", "可见") {
		t.Fatal("可见时 SetFieldValue 应返回 true")
	}
	if input.Peek() != "可见" || !slices.Equal(setCalls, []string{"可见"}) {
		t.Fatalf("可见写入: input=%q calls=%v", input.Peek(), setCalls)
	}

	show.Set(false)
	tt.Frame()
	if inst.SetFieldValue("显隐", "隐藏") {
		t.Fatal("隐藏后 SetFieldValue 应返回 false")
	}
	if got := inst.SetFieldsValue(map[string]string{"显隐": "隐藏"}); got == nil || len(got) != 0 {
		t.Fatalf("隐藏后 SetFieldsValue()=%v, want 非 nil 空切片", got)
	}
	if len(setCalls) != 1 {
		t.Fatalf("隐藏后不应调用旧 setter: %v", setCalls)
	}
	if errs := inst.GetFieldsError(); len(errs) != 0 {
		t.Fatalf("隐藏后 GetFieldsError()=%v, want 无活动字段", errs)
	}

	show.Set(true)
	tt.Frame()
	if !inst.SetFieldValue("显隐", "重现") {
		t.Fatal("重显后新注册的 setter 应可写")
	}
	if input.Peek() != "重现" || !slices.Equal(setCalls, []string{"可见", "重现"}) {
		t.Fatalf("重显写入: input=%q calls=%v", input.Peek(), setCalls)
	}

	tt.Close()
	closed = true
	if inst.SetFieldValue("显隐", "关闭") {
		t.Fatal("窗口关闭后 SetFieldValue 应返回 false")
	}
	if got := inst.SetFieldsValue(map[string]string{"显隐": "关闭"}); got == nil || len(got) != 0 {
		t.Fatalf("窗口关闭后 SetFieldsValue()=%v, want 非 nil 空切片", got)
	}
	if len(setCalls) != 2 {
		t.Fatalf("窗口关闭后不应调用旧 setter: %v", setCalls)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("窗口关闭后 ValidateFields()=%v, want nil", got)
	}
}

// SetFieldValue 的 setter 重入卸载整个 Form：setter 只调用一次，本次返回 true
// （true 只表示 setter 已被调用）；调用后的失效复核让后续 SetFieldValue(s) 返回
// false / 非 nil 空切片且不再调用旧 setter。
func TestFormValueBindingSetFieldValueUnbindDuringSetter(t *testing.T) {
	inst := ant.NewFormInstance()
	show := ui.NewSignal(true)
	var calls []string
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Show(show.Get, func() {
				ant.Form(func() {
					ant.FormItem("字段", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("字段输入"))
					}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
						calls = append(calls, v)
						show.Set(false)
					}))
				}, ant.FormController(inst))
			})
		})
	}, 660, 320)
	defer tt.Close()
	tt.Frame()

	if !inst.SetFieldValue("字段", "1") {
		t.Fatal("setter 已被调用时应返回 true（即使调用后绑定失效）")
	}
	if !slices.Equal(calls, []string{"1"}) {
		t.Fatalf("setter calls=%v, want [1]", calls)
	}
	if inst.SetFieldValue("字段", "2") {
		t.Fatal("调用后复核发现绑定失效，后续 SetFieldValue 应返回 false")
	}
	if got := inst.SetFieldsValue(map[string]string{"字段": "3"}); got == nil || len(got) != 0 {
		t.Fatalf("绑定失效后 SetFieldsValue()=%v, want 非 nil 空切片", got)
	}
	if len(calls) != 1 {
		t.Fatalf("绑定失效后不应再调用 setter: calls=%v", calls)
	}
}

// 同一实例绑定两个 Form：后构建者生效；旧 Form 清理不误清新绑定；当前绑定卸载后
// 不回退旧 Form；重新构建的 Form 成为最新绑定（后构建者再次生效）。
func TestFormValueBindingDualFormLastBuiltWins(t *testing.T) {
	inst := ant.NewFormInstance()
	showA, showB := ui.NewSignal(true), ui.NewSignal(true)
	var callsA, callsB []string
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Show(showA.Get, func() {
				ant.Form(func() {
					ant.FormItem("甲", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
					}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsA = append(callsA, v) }))
				}, ant.FormController(inst))
			})
			ui.Show(showB.Get, func() {
				ant.Form(func() {
					ant.FormItem("乙", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
					}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsB = append(callsB, v) }))
				}, ant.FormController(inst))
			})
		})
	}, 660, 360)
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.Frame()

	if inst.SetFieldValue("甲", "a") {
		t.Fatal("旧 Form 的 setter 不应可写（后构建者生效）")
	}
	if !inst.SetFieldValue("乙", "b1") || !slices.Equal(callsB, []string{"b1"}) || len(callsA) != 0 {
		t.Fatalf("后构建的乙应生效: A=%v B=%v", callsA, callsB)
	}

	// 旧 Form 甲清理不得清掉乙的绑定。
	showA.Set(false)
	tt.Frame()
	if !inst.SetFieldValue("乙", "b2") || len(callsB) != 2 {
		t.Fatalf("旧 Form 清理误清新绑定: B=%v", callsB)
	}
	if len(callsA) != 0 {
		t.Fatalf("旧 Form 清理后旧 setter 仍不应调用: A=%v", callsA)
	}

	// 当前绑定乙卸载：控制器未绑定，不回退甲。
	showB.Set(false)
	tt.Frame()
	if inst.SetFieldValue("乙", "b3") {
		t.Fatal("当前绑定卸载后不应可写")
	}
	if got := inst.SetFieldsValue(map[string]string{"甲": "a2", "乙": "b4"}); got == nil || len(got) != 0 {
		t.Fatalf("当前绑定卸载后 SetFieldsValue()=%v, want 非 nil 空切片", got)
	}
	if len(callsA) != 0 || len(callsB) != 2 {
		t.Fatalf("卸载后不应回退旧 Form: A=%v B=%v", callsA, callsB)
	}

	// 重显乙：新构建的 Form 绑定为最新。
	showB.Set(true)
	tt.Frame()
	if !inst.SetFieldValue("乙", "b5") || len(callsB) != 3 || callsB[2] != "b5" {
		t.Fatalf("重显乙后 setter 应生效: B=%v", callsB)
	}

	// 重显甲（后构建）：最新绑定变为甲，乙不可写。
	showA.Set(true)
	tt.Frame()
	if inst.SetFieldValue("乙", "b6") {
		t.Fatal("重显甲后乙（较早构建）不应再可写")
	}
	if !inst.SetFieldValue("甲", "a3") || len(callsA) != 1 || callsA[0] != "a3" {
		t.Fatalf("重显甲后甲 setter 应生效: A=%v", callsA)
	}
	if len(callsB) != 3 {
		t.Fatalf("后构建的甲生效后不应再写乙: B=%v", callsB)
	}
}

// 重复 label：活动字段为最后注册者，只有其 setter 被调用；最后注册者隐藏后
// 槽位不活动（不回退较早 setter）；后注册为只读时较早 setter 被遮蔽。
func TestFormValueBindingDuplicateLabelLastRegistration(t *testing.T) {
	t.Run("LaterSetterWinsAndHideClears", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		var callsA, callsB []string
		tt := fiMount(t, 340, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(func() string { return "A" }, func(v string) { callsA = append(callsA, v) }))
			ui.Show(show.Get, func() {
				ant.FormItem("重名", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("第二个重名输入"))
				}, ant.FormItemValueBinding(func() string { return "B" }, func(v string) { callsB = append(callsB, v) }))
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		if !inst.SetFieldValue("重名", "一") {
			t.Fatal("SetFieldValue 应写入最后注册的 setter")
		}
		if !slices.Equal(callsB, []string{"一"}) || len(callsA) != 0 {
			t.Fatalf("重复 label setter: A=%v B=%v", callsA, callsB)
		}

		show.Set(false)
		tt.Frame()
		if inst.SetFieldValue("重名", "二") {
			t.Fatal("最后注册者隐藏后槽位不活动，不应回退较早 setter")
		}
		if len(callsA) != 0 || len(callsB) != 1 {
			t.Fatalf("隐藏后 setter: A=%v B=%v", callsA, callsB)
		}

		show.Set(true)
		tt.Frame()
		if !inst.SetFieldValue("重名", "三") || !slices.Equal(callsB, []string{"一", "三"}) || len(callsA) != 0 {
			t.Fatalf("重显后 setter: A=%v B=%v", callsA, callsB)
		}
	})

	t.Run("LaterReadOnlyShadowsEarlierSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var callsA []string
		tt := fiMount(t, 320, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(func() string { return "A" }, func(v string) { callsA = append(callsA, v) }))
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValue(func() string { return "B" }),
				ant.FormItemRules(ant.FormRule{
					Check: func(string) bool { return false }, Message: "后注册只读必填",
				}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		if inst.SetFieldValue("重名", "x") {
			t.Fatal("后注册只读 FormItem 应遮蔽较早 setter")
		}
		if got := inst.SetFieldsValue(map[string]string{"重名": "x"}); got == nil || len(got) != 0 {
			t.Fatalf("后注册只读时 SetFieldsValue()=%v, want 非 nil 空切片", got)
		}
		if len(callsA) != 0 {
			t.Fatalf("被遮蔽的旧 setter 不应调用: %v", callsA)
		}
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"后注册只读必填"}) {
			t.Fatalf("后注册 getter 应生效: ValidateFields()=%v", got)
		}
	})
}

// setter 写回响应式 getter 信号：现有 ui.Watch 置 touched 并触发 onChange 实时校验，
// 错误文案/Invalid 随新值出现与消失；但 SetFieldValue 本身不写控制器规则错误快照，
// 也不触发提交回调——GetFieldError 只在后续显式校验后刷新。
func TestFormValueBindingSetFieldValueReactiveOnChange(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 300, func() {
		ant.FormItem("响应式", func() {
			ant.TextInput(sig, ant.Placeholder("响应式输入"))
		}, ant.FormItemValueBinding(sig.Get, func(v string) { sig.Set(v) }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "响应式必填"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if tt.HasText("响应式必填") {
		t.Fatal("未触碰的空字段不应显示错误")
	}
	if !inst.SetFieldValue("响应式", "x") {
		t.Fatal("SetFieldValue(响应式, x) 应返回 true")
	}
	fiSettle(tt)
	if tt.HasText("响应式必填") {
		t.Fatal("首次值变化到有效值不应显示错误")
	}
	if sig.Peek() != "x" {
		t.Fatalf("setter 后信号=%q, want x", sig.Peek())
	}

	// 已触碰后清空：onChange 实时校验显示错误（不依赖显式 ValidateField）。
	if !inst.SetFieldValue("响应式", "") {
		t.Fatal("SetFieldValue(响应式, 空) 应返回 true")
	}
	fiSettle(tt)
	if !tt.HasText("响应式必填") || fxTextCount(tt, "响应式必填") != 1 {
		t.Fatalf("setter 写回响应式信号后应显示一次 onChange 错误文案: count=%d", fxTextCount(tt, "响应式必填"))
	}
	if fa := fxField(t, tt, "响应式"); !fa.Invalid || !strings.Contains(fa.Description, "响应式必填") {
		t.Fatalf("实时错误应为 Invalid 且关联 Description: invalid=%v desc=%q", fa.Invalid, fa.Description)
	}
	if got := inst.GetFieldError("响应式"); got != "" {
		t.Fatalf("SetFieldValue 不应直接写规则错误快照（尚未显式校验）: GetFieldError=%q", got)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("SetFieldValue 不应触发提交/失败回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// 显式单字段校验才写快照。
	if got := inst.ValidateField("响应式"); got != "响应式必填" {
		t.Fatalf("ValidateField(响应式)=%q, want 响应式必填", got)
	}
	if inst.GetFieldError("响应式") != "响应式必填" {
		t.Fatalf("ValidateField 后 GetFieldError=%q", inst.GetFieldError("响应式"))
	}

	// 已触碰字段改回有效值：实时错误消失（快照仍是旧校验结果，直到再次校验）。
	if !inst.SetFieldValue("响应式", "ok") {
		t.Fatal("SetFieldValue(响应式, ok) 应返回 true")
	}
	fiSettle(tt)
	if tt.HasText("响应式必填") {
		t.Fatal("已触碰字段值改好后实时错误应消失")
	}
	if got := inst.GetFieldError("响应式"); got != "响应式必填" {
		t.Fatalf("控制器快照只能在显式校验后刷新: GetFieldError=%q", got)
	}
	if got := inst.ValidateField("响应式"); got != "" || inst.GetFieldError("响应式") != "" {
		t.Fatalf("再次 ValidateField=(%q,%q), want 空串/空串", got, inst.GetFieldError("响应式"))
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("全过程无 Submit，不应有提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}
}

// setter 写非响应式 getter（普通变量）：不触发 touched/onChange，错误文案与 Invalid
// 只在后续 ValidateField / ValidateFields / Submit 时刷新；SetFieldValue 不触发校验。
func TestFormValueBindingSetFieldValueNonReactiveExplicitValidation(t *testing.T) {
	inst := ant.NewFormInstance()
	backing := "x"
	getterCalls := 0
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 300, func() {
		ant.FormItem("非响应式", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("非响应式输入"))
		}, ant.FormItemValueBinding(func() string { getterCalls++; return backing }, func(v string) { backing = v }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "非响应式必填"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	base := getterCalls
	if base < 1 {
		t.Fatalf("构建期 ui.Watch 应至少读取 getter 一次: getterCalls=%d", base)
	}
	if tt.HasText("非响应式必填") {
		t.Fatal("初始不应显示错误")
	}
	if !inst.SetFieldValue("非响应式", "") || backing != "" {
		t.Fatalf("SetFieldValue(空) 写入失败: backing=%q", backing)
	}
	tt.Frame()
	fiSettle(tt)
	if getterCalls != base {
		t.Fatalf("非响应式 getter 的 SetFieldValue 不应触发校验: getterCalls=%d, want %d", getterCalls, base)
	}
	if tt.HasText("非响应式必填") || inst.GetFieldError("非响应式") != "" {
		t.Fatalf("SetFieldValue 不应自动显示/写错误: shown=%v err=%q", tt.HasText("非响应式必填"), inst.GetFieldError("非响应式"))
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("SetFieldValue 不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// 显式 ValidateFields 才读取非响应式 getter 并显示。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"非响应式必填"}) {
		t.Fatalf("ValidateFields()=%v, want [非响应式必填]", got)
	}
	if getterCalls != base+1 {
		t.Fatalf("ValidateFields 应读取一次 getter: getterCalls=%d, want %d", getterCalls, base+1)
	}
	fiSettle(tt)
	if !tt.HasText("非响应式必填") || fxTextCount(tt, "非响应式必填") != 1 {
		t.Fatalf("ValidateFields 后应显示一次错误: count=%d", fxTextCount(tt, "非响应式必填"))
	}
	if fa := fxField(t, tt, "非响应式"); !fa.Invalid || !strings.Contains(fa.Description, "非响应式必填") {
		t.Fatalf("ValidateFields 后字段应 Invalid 并带 Description: invalid=%v desc=%q", fa.Invalid, fa.Description)
	}

	// setter 写入合法值但 getter 非响应式：旧错误仍停留在界面，直到再次显式校验。
	if !inst.SetFieldValue("非响应式", "ok") {
		t.Fatal("SetFieldValue(非响应式, ok) 应返回 true")
	}
	if getterCalls != base+1 {
		t.Fatalf("非响应式 getter 的 SetFieldValue 不应触发校验: getterCalls=%d, want %d", getterCalls, base+1)
	}
	fiSettle(tt)
	if !tt.HasText("非响应式必填") || inst.GetFieldError("非响应式") != "非响应式必填" {
		t.Fatalf("非响应式 getter 的错误只能在显式校验后刷新: shown=%v err=%q",
			tt.HasText("非响应式必填"), inst.GetFieldError("非响应式"))
	}
	if got := inst.ValidateField("非响应式"); got != "" || getterCalls != base+2 {
		t.Fatalf("ValidateField=(%q, getterCalls=%d), want 空串/%d", got, getterCalls, base+2)
	}
	if inst.GetFieldError("非响应式") != "" {
		t.Fatalf("ValidateField 通过后 GetFieldError=%q", inst.GetFieldError("非响应式"))
	}
	fiSettle(tt)
	if tt.HasText("非响应式必填") {
		t.Fatal("ValidateField 通过后错误文案应消失")
	}

	// Submit 同样重新读取非响应式 getter：失败 → 回调和明细，再改有效 → 成功。
	if !inst.SetFieldValue("非响应式", "") {
		t.Fatal("SetFieldValue(空) 失败")
	}
	if getterCalls != base+2 {
		t.Fatalf("非响应式 getter 的 SetFieldValue 不应触发校验: getterCalls=%d, want %d", getterCalls, base+2)
	}
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 || getterCalls != base+3 {
		t.Fatalf("失败 Submit: validateFailed=%d finishFailed=%d finish=%d getterCalls=%d, want 1/1/0/%d",
			validateFailed, finishFailed, finish, getterCalls, base+3)
	}
	fiSettle(tt)
	if !tt.HasText("非响应式必填") {
		t.Fatal("失败 Submit 后错误应显示")
	}
	if !inst.SetFieldValue("非响应式", "ok") {
		t.Fatal("SetFieldValue(ok) 失败")
	}
	if getterCalls != base+3 {
		t.Fatalf("非响应式 getter 的 SetFieldValue 不应触发校验: getterCalls=%d, want %d", getterCalls, base+3)
	}
	inst.Submit()
	if finish != 1 || validateFailed != 1 || finishFailed != 1 || getterCalls != base+4 {
		t.Fatalf("成功 Submit: finish=%d validateFailed=%d finishFailed=%d getterCalls=%d, want 1/1/1/%d",
			finish, validateFailed, finishFailed, getterCalls, base+4)
	}
}

// ResetFields 不清除 setter（Reset 后仍可写），且 SetFieldValue 不绕过 ResetFields 的
// 静音：同值写入不触发 ui.Watch，静音保持，错误仍隐藏；新值经既有 ui.Watch 恢复
// onChange；显式校验无视静音。
func TestFormValueBindingResetKeepsSetterAndMuted(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("x")
	var setCalls []string
	tt := fiMount(t, 300, func() {
		ant.FormItem("复位", func() {
			ant.TextInput(sig, ant.Placeholder("复位输入"))
		}, ant.FormItemValueBinding(sig.Get, func(v string) {
			setCalls = append(setCalls, v)
			sig.Set(v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "复位必填"}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if !inst.SetFieldValue("复位", "") {
		t.Fatal("SetFieldValue(复位, 空) 应返回 true")
	}
	fiSettle(tt)
	if !tt.HasText("复位必填") {
		t.Fatal("首次值变化到空值应触发 onChange 必填错误")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"复位必填"}) {
		t.Fatalf("ValidateFields()=%v, want [复位必填]", got)
	}

	inst.ResetFields()
	fiSettle(tt)
	if tt.HasText("复位必填") || inst.GetFieldError("复位") != "" {
		t.Fatalf("ResetFields 后错误应清除: shown=%v err=%q", tt.HasText("复位必填"), inst.GetFieldError("复位"))
	}
	if sig.Peek() != "" {
		t.Fatalf("ResetFields 不应改应用信号: sig=%q", sig.Peek())
	}

	// Reset 后 setter 仍可写；写入与当前值相同（信号不变化）不会触发 ui.Watch，
	// 因此 ResetFields 的静音保持生效，SetFieldValue 本身不会让错误重新显示。
	before := len(setCalls)
	if !inst.SetFieldValue("复位", "") {
		t.Fatal("ResetFields 后 setter 应仍可写")
	}
	if len(setCalls) != before+1 {
		t.Fatalf("Reset 后 setter 调用次数=%d, want %d", len(setCalls), before+1)
	}
	fiSettle(tt)
	if tt.HasText("复位必填") || inst.GetFieldError("复位") != "" {
		t.Fatalf("SetFieldValue 不应绕过 ResetFields 静音: shown=%v err=%q", tt.HasText("复位必填"), inst.GetFieldError("复位"))
	}

	// 显式校验无视静音并写回快照。
	if got := inst.ValidateField("复位"); got != "复位必填" {
		t.Fatalf("Reset 后 ValidateField=%q, want 复位必填", got)
	}
	fiSettle(tt)
	if !tt.HasText("复位必填") {
		t.Fatal("Reset 后显式 ValidateField 失败应显示错误")
	}

	// 响应式信号真实变化（空→abc）：既有 ui.Watch 解除静音并恢复 onChange 校验；
	// 实时错误消失，但控制器快照仍保留旧值直到再次校验。
	if !inst.SetFieldValue("复位", "abc") {
		t.Fatal("SetFieldValue(复位, abc) 应返回 true")
	}
	if sig.Peek() != "abc" {
		t.Fatalf("setter 后 sig=%q, want abc", sig.Peek())
	}
	fiSettle(tt)
	if tt.HasText("复位必填") {
		t.Fatal("响应式值改好后实时错误应消失")
	}
	if inst.GetFieldError("复位") != "复位必填" {
		t.Fatalf("快照应仍为旧校验结果: GetFieldError=%q", inst.GetFieldError("复位"))
	}
	if got := inst.ValidateField("复位"); got != "" || inst.GetFieldError("复位") != "" {
		t.Fatalf("再次 ValidateField=(%q, %q), want 空串/空串", got, inst.GetFieldError("复位"))
	}

	// 再 Reset 一次后 setter 依旧保留。
	inst.ResetFields()
	fiSettle(tt)
	if !inst.SetFieldValue("复位", "xyz") || sig.Peek() != "xyz" {
		t.Fatalf("再次 Reset 后 setter 应仍可写: sig=%q", sig.Peek())
	}
}

// SetFieldsValue 按字段槽（首次注册）顺序应用；未知/只读/隐藏跳过；空/nil/全未命中
// 返回非 nil 空切片；每个字段恰一次 setter；返回的是实际调用 setter 的顺序副本。
func TestFormValueBindingSetFieldsValueOrderAndFilters(t *testing.T) {
	inst := ant.NewFormInstance()
	showC := ui.NewSignal(true)
	var callsA, callsC, callsD []string
	tt := fiMount(t, 420, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsA = append(callsA, v) }))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValue(func() string { return "" }))
		ui.Show(showC.Get, func() {
			ant.FormItem("丙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("丙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsC = append(callsC, v) }))
		})
		ant.FormItem("丁", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("丁输入"))
		}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsD = append(callsD, v) }))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 先让丙完成首次注册（槽位在甲、乙之后、丁之前），再隐藏它验证“隐藏跳过”。
	showC.Set(false)
	tt.Frame()

	values := map[string]string{"甲": "a1", "乙": "b1", "丙": "c1", "丁": "d1", "未知": "x"}
	got := inst.SetFieldsValue(values)
	if !slices.Equal(got, []string{"甲", "丁"}) {
		t.Fatalf("丙隐藏时 SetFieldsValue()=%v, want [甲 丁]（跳过无 setter 乙/隐藏丙/未知）", got)
	}
	if !slices.Equal(callsA, []string{"a1"}) || !slices.Equal(callsD, []string{"d1"}) || len(callsC) != 0 {
		t.Fatalf("隐藏时 setter: A=%v C=%v D=%v", callsA, callsC, callsD)
	}

	// 丙重新显示后沿用其首次注册的槽位顺序（甲, 乙, 丙, 丁）应用。
	showC.Set(true)
	tt.Frame()
	got = inst.SetFieldsValue(values)
	if !slices.Equal(got, []string{"甲", "丙", "丁"}) {
		t.Fatalf("丙显示后 SetFieldsValue()=%v, want [甲 丙 丁]", got)
	}
	if !slices.Equal(callsA, []string{"a1", "a1"}) || !slices.Equal(callsC, []string{"c1"}) ||
		!slices.Equal(callsD, []string{"d1", "d1"}) {
		t.Fatalf("显示后 setter: A=%v C=%v D=%v", callsA, callsC, callsD)
	}
	if !maps.Equal(values, map[string]string{"甲": "a1", "乙": "b1", "丙": "c1", "丁": "d1", "未知": "x"}) {
		t.Fatalf("SetFieldsValue 不应修改传入 map: %v", values)
	}

	// 空/nil/全未命中：返回非 nil 空切片，不调用任何 setter。
	before := len(callsA) + len(callsC) + len(callsD)
	for _, tc := range []struct {
		name   string
		values map[string]string
	}{
		{"NilMap", nil},
		{"EmptyMap", map[string]string{}},
		{"AllMiss", map[string]string{"未知": "x", "乙": "b2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := inst.SetFieldsValue(tc.values)
			if out == nil || len(out) != 0 {
				t.Fatalf("SetFieldsValue(%s)=%#v, want 非 nil 空切片", tc.name, out)
			}
		})
	}
	if len(callsA)+len(callsC)+len(callsD) != before {
		t.Fatalf("空/未命中调用不应增加 setter 调用: before=%d after=%d",
			before, len(callsA)+len(callsC)+len(callsD))
	}

	// 返回值是独立副本：改动返回值不影响控制器下一次的结果。
	if len(got) > 0 {
		got[0] = "改写"
	}
	again := inst.SetFieldsValue(values)
	if !slices.Equal(again, []string{"甲", "丙", "丁"}) {
		t.Fatalf("返回副本被改写后再次 SetFieldsValue()=%v, want [甲 丙 丁]", again)
	}
}

// 重复 label 在 SetFieldsValue 中只有一个槽位：只调用最后注册的活动 setter 一次，
// 顺序按该 label 首次注册的位置；后注册为只读时跳过且不调用较早 setter。
func TestFormValueBindingSetFieldsValueDuplicateLabel(t *testing.T) {
	t.Run("LastRegisteredSetterOnceInSlotOrder", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var callsA, callsB, callsO []string
		tt := fiMount(t, 360, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(func() string { return "A" }, func(v string) { callsA = append(callsA, v) }))
			ant.FormItem("其它", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("其它输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsO = append(callsO, v) }))
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValueBinding(func() string { return "B" }, func(v string) { callsB = append(callsB, v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		values := map[string]string{"重名": "x", "其它": "y"}
		got := inst.SetFieldsValue(values)
		if !slices.Equal(got, []string{"重名", "其它"}) {
			t.Fatalf("重复 label SetFieldsValue()=%v, want [重名 其它]", got)
		}
		if !slices.Equal(callsB, []string{"x"}) || !slices.Equal(callsO, []string{"y"}) || len(callsA) != 0 {
			t.Fatalf("重复 label setter: A=%v B=%v O=%v", callsA, callsB, callsO)
		}
		got = inst.SetFieldsValue(values)
		if !slices.Equal(got, []string{"重名", "其它"}) || len(callsB) != 2 || len(callsA) != 0 || len(callsO) != 2 {
			t.Fatalf("第二次 SetFieldsValue: got=%v A=%v B=%v O=%v", got, callsA, callsB, callsO)
		}
	})

	t.Run("LaterReadOnlySkipsEarlierSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var callsA, callsO []string
		tt := fiMount(t, 340, func() {
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第一个重名输入"))
			}, ant.FormItemValueBinding(func() string { return "A" }, func(v string) { callsA = append(callsA, v) }))
			ant.FormItem("重名", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("第二个重名输入"))
			}, ant.FormItemValue(func() string { return "B" }))
			ant.FormItem("其它", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("其它输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsO = append(callsO, v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		got := inst.SetFieldsValue(map[string]string{"重名": "x", "其它": "y"})
		if !slices.Equal(got, []string{"其它"}) {
			t.Fatalf("后注册只读时 SetFieldsValue()=%v, want [其它]", got)
		}
		if len(callsA) != 0 || !slices.Equal(callsO, []string{"y"}) {
			t.Fatalf("后注册只读时 setter: A=%v O=%v", callsA, callsO)
		}
	})
}

// SetFieldsValue 的重入与失效语义：隐藏后续字段 → 跳过继续；重新显示后续字段 →
// 使用重新活动的新 setter；卸载/替换绑定 → 立即停止返回已应用；重建后续字段 →
// 使用新活动 setter；setter 改 map + Reset → 快照读取与继续；重入 SetFieldsValue
// → 嵌套调用独立、不死锁。
func TestFormValueBindingSetFieldsValueReentrantInvalidation(t *testing.T) {
	t.Run("HideSubsequentFieldSkipsAndContinues", func(t *testing.T) {
		inst := ant.NewFormInstance()
		showB := ui.NewSignal(true)
		var callsA, callsB, callsC []string
		tt := fiMount(t, 400, func() {
			ant.FormItem("甲", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				callsA = append(callsA, v)
				showB.Set(false)
			}))
			ui.Show(showB.Get, func() {
				ant.FormItem("乙", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
				}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsB = append(callsB, v) }))
			})
			ant.FormItem("丙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("丙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsC = append(callsC, v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		got := fiStrings(t, fiCall(t, "SetFieldsValue 内隐藏后续字段", func() any {
			return inst.SetFieldsValue(map[string]string{"甲": "1", "乙": "2", "丙": "3"})
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲", "丙"}) {
			t.Fatalf("隐藏后续字段后 SetFieldsValue()=%v, want [甲 丙]", got)
		}
		if !slices.Equal(callsA, []string{"1"}) || len(callsB) != 0 || !slices.Equal(callsC, []string{"3"}) {
			t.Fatalf("setter 调用: A=%v B=%v C=%v", callsA, callsB, callsC)
		}
		if _, ok := inst.GetFieldsError()["乙"]; ok {
			t.Fatal("被隐藏的乙不应在 GetFieldsError 中")
		}
	})

	t.Run("ShowSubsequentFieldUsesReactivatedSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		showB := ui.NewSignal(true)
		var callsA, callsB, callsC []string
		tt := fiMount(t, 400, func() {
			ant.FormItem("甲", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				callsA = append(callsA, v)
				showB.Set(true)
			}))
			ui.Show(showB.Get, func() {
				ant.FormItem("乙", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
				}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsB = append(callsB, v) }))
			})
			ant.FormItem("丙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("丙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsC = append(callsC, v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		// 先注册乙的槽位再隐藏：槽位顺序保留，调用开始时乙不活动。
		showB.Set(false)
		tt.Frame()
		got := fiStrings(t, fiCall(t, "SetFieldsValue 内重新显示后续字段", func() any {
			return inst.SetFieldsValue(map[string]string{"甲": "1", "乙": "2", "丙": "3"})
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲", "乙", "丙"}) {
			t.Fatalf("重新显示后续字段后 SetFieldsValue()=%v, want [甲 乙 丙]", got)
		}
		if !slices.Equal(callsA, []string{"1"}) || !slices.Equal(callsB, []string{"2"}) ||
			!slices.Equal(callsC, []string{"3"}) {
			t.Fatalf("重新显示后 setter: A=%v B=%v C=%v", callsA, callsB, callsC)
		}
	})

	t.Run("BindingInvalidatedStopsAndReturnsApplied", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		var callsA, callsB []string
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ui.Show(show.Get, func() {
					ant.Form(func() {
						ant.FormItem("甲", func() {
							ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
						}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
							callsA = append(callsA, v)
							show.Set(false)
						}))
						ant.FormItem("乙", func() {
							ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
						}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsB = append(callsB, v) }))
					}, ant.FormController(inst))
				})
			})
		}, 660, 340)
		defer tt.Close()
		tt.Frame()

		got := fiStrings(t, fiCall(t, "SetFieldsValue 内卸载绑定", func() any {
			return inst.SetFieldsValue(map[string]string{"甲": "1", "乙": "2"})
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲"}) {
			t.Fatalf("绑定失效后 SetFieldsValue()=%v, want [甲]（已应用）", got)
		}
		if !slices.Equal(callsA, []string{"1"}) || len(callsB) != 0 {
			t.Fatalf("绑定失效后不应继续: A=%v B=%v", callsA, callsB)
		}
		if inst.SetFieldValue("乙", "after") {
			t.Fatal("绑定失效后 SetFieldValue 应返回 false")
		}

		// 重新显示：新构建的 Form/绑定恢复可用，新 setter 生效。
		show.Set(true)
		tt.Frame()
		if !inst.SetFieldValue("乙", "after") || !slices.Equal(callsB, []string{"after"}) {
			t.Fatalf("重显后 setter 应可写: B=%v", callsB)
		}
	})

	t.Run("RebuildSubsequentFieldUsesNewSetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		gate := ui.NewSignal(0)
		var callsA, callsOldB, callsNewB []string
		tt := fiMount(t, 380, func() {
			ant.FormItem("甲", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				callsA = append(callsA, v)
				gate.Set(1)
			}))
			ui.Dynamic(func() {
				if gate.Get() == 0 {
					ant.FormItem("乙", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
					}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsOldB = append(callsOldB, v) }))
					return
				}
				ant.FormItem("乙", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
				}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsNewB = append(callsNewB, v) }))
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		got := fiStrings(t, fiCall(t, "SetFieldsValue 内重建后续字段", func() any {
			return inst.SetFieldsValue(map[string]string{"甲": "1", "乙": "2"})
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲", "乙"}) {
			t.Fatalf("重建后续字段后 SetFieldsValue()=%v, want [甲 乙]", got)
		}
		if !slices.Equal(callsA, []string{"1"}) || len(callsOldB) != 0 || !slices.Equal(callsNewB, []string{"2"}) {
			t.Fatalf("重建后应使用新 setter: A=%v oldB=%v newB=%v", callsA, callsOldB, callsNewB)
		}
	})

	t.Run("SetterMutatesMapAndResets", func(t *testing.T) {
		inst := ant.NewFormInstance()
		values := map[string]string{"甲": "1", "乙": "2"}
		var callsA, callsB, callsC []string
		tt := fiMount(t, 380, func() {
			ant.FormItem("甲", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				callsA = append(callsA, v)
				delete(values, "乙")
				values["丙"] = "9"
				inst.ResetFields()
			}))
			ant.FormItem("乙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsB = append(callsB, v) }))
			ant.FormItem("丙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("丙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) { callsC = append(callsC, v) }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		got := fiStrings(t, fiCall(t, "SetFieldsValue 内改 map 并 Reset", func() any {
			return inst.SetFieldsValue(values)
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲", "乙"}) {
			t.Fatalf("setter 改 map 后 SetFieldsValue()=%v, want [甲 乙]（原 values 快照）", got)
		}
		if !slices.Equal(callsA, []string{"1"}) || !slices.Equal(callsB, []string{"2"}) || len(callsC) != 0 {
			t.Fatalf("setter 调用: A=%v B=%v C=%v", callsA, callsB, callsC)
		}
		if !maps.Equal(values, map[string]string{"甲": "1", "丙": "9"}) {
			t.Fatalf("测试前提被破坏: setter 应改到外部 map: %v", values)
		}
	})

	t.Run("ReentrantSetFieldsValue", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var log []string
		var innerGot []string
		tt := fiMount(t, 380, func() {
			ant.FormItem("甲", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				log = append(log, "甲:"+v)
				if v == "outerA" {
					innerGot = inst.SetFieldsValue(map[string]string{"甲": "innerA", "乙": "innerB"})
				}
			}))
			ant.FormItem("乙", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
			}, ant.FormItemValueBinding(func() string { return "" }, func(v string) {
				log = append(log, "乙:"+v)
			}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		got := fiStrings(t, fiCall(t, "SetFieldsValue 重入自身", func() any {
			return inst.SetFieldsValue(map[string]string{"甲": "outerA", "乙": "outerB"})
		}), "SetFieldsValue")
		if !slices.Equal(got, []string{"甲", "乙"}) {
			t.Fatalf("外层 SetFieldsValue()=%v, want [甲 乙]", got)
		}
		if !slices.Equal(innerGot, []string{"甲", "乙"}) {
			t.Fatalf("内层 SetFieldsValue()=%v, want [甲 乙]", innerGot)
		}
		if want := []string{"甲:outerA", "甲:innerA", "乙:innerB", "乙:outerB"}; !slices.Equal(log, want) {
			t.Fatalf("重入调用顺序=%v, want %v", log, want)
		}
	})
}

// SetFieldValue 的 setter 内同步重入各 FormInstance 方法：不死锁、每次 SetFieldValue
// 只调用一次 setter；返回值/最终状态确定。
func TestFormValueBindingReentrantSetterMethods(t *testing.T) {
	methods := []string{
		"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields",
		"ResetFields", "Submit", "SubmitFails", "SetFieldValue", "SetFieldsValue",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := ant.NewFormInstance()
			sig := ui.NewSignal("")
			var calls []string
			var inner any
			armed := false
			var submits, failed, validated atomic.Int64
			tt := fiMount(t, 340, func() {
				ant.FormItem("重入", func() {
					ant.TextInput(sig, ant.Placeholder("重入输入"))
				}, ant.FormItemValueBinding(sig.Get, func(v string) {
					calls = append(calls, v)
					sig.Set(v)
					if v != "outer" || !armed {
						return
					}
					armed = false
					switch method {
					case "GetFieldError":
						inner = inst.GetFieldError("重入")
					case "GetFieldsError":
						inner = inst.GetFieldsError()
					case "ValidateField":
						inner = inst.ValidateField("重入")
					case "ValidateFields":
						inner = inst.ValidateFields()
					case "ResetFields":
						inst.ResetFields()
					case "Submit":
						inst.Submit()
					case "SubmitFails":
						sig.Set("")
						inst.Submit()
					case "SetFieldValue":
						inner = inst.SetFieldValue("重入", "inner")
					case "SetFieldsValue":
						inner = inst.SetFieldsValue(map[string]string{"重入": "inner"})
					}
				}), ant.FormItemRules(ant.FormRule{Required: true, Message: "重入必填"}))
			}, ant.FormController(inst),
				ant.FormOnFinish(func() { submits.Add(1) }),
				ant.FormOnFinishFailed(func() { failed.Add(1) }),
				ant.FormOnValidateFailed(func([]string) { validated.Add(1) }))
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			armed = true
			got, ok := fiCall(t, "setter 内重入 "+method, func() any {
				return inst.SetFieldValue("重入", "outer")
			}).(bool)
			if !ok || !got {
				t.Fatalf("SetFieldValue=(%v,%v), want true", got, ok)
			}

			switch method {
			case "GetFieldError":
				if s, ok := inner.(string); !ok || s != "" {
					t.Fatalf("inner GetFieldError=%v, want 空串", inner)
				}
			case "GetFieldsError":
				errs, ok := inner.(map[string]string)
				if !ok || !maps.Equal(errs, map[string]string{"重入": ""}) {
					t.Fatalf("inner GetFieldsError=%v, want {重入: \"\"}", inner)
				}
			case "ValidateField":
				if s, ok := inner.(string); !ok || s != "" {
					t.Fatalf("inner ValidateField=%v, want 空串", inner)
				}
			case "ValidateFields":
				if errs, ok := inner.([]string); !ok || errs != nil {
					t.Fatalf("inner ValidateFields=%v, want nil", inner)
				}
			case "Submit":
				if submits.Load() != 1 || failed.Load() != 0 || validated.Load() != 0 {
					t.Fatalf("inner Submit 回调=%d/%d/%d, want 1/0/0", submits.Load(), failed.Load(), validated.Load())
				}
			case "SubmitFails":
				if submits.Load() != 0 || failed.Load() != 1 || validated.Load() != 1 {
					t.Fatalf("inner 失败 Submit 回调=%d/%d/%d, want 0/1/1", submits.Load(), failed.Load(), validated.Load())
				}
				if inst.GetFieldError("重入") != "重入必填" {
					t.Fatalf("失败 Submit 后 GetFieldError=%q, want 重入必填", inst.GetFieldError("重入"))
				}
			case "SetFieldValue", "SetFieldsValue":
				if got, ok := inner.(bool); method == "SetFieldValue" && (!ok || !got) {
					t.Fatalf("inner SetFieldValue=%v, want true", inner)
				}
				if vals, ok := inner.([]string); method == "SetFieldsValue" && (!ok || !slices.Equal(vals, []string{"重入"})) {
					t.Fatalf("inner SetFieldsValue=%v, want [重入]", inner)
				}
			}

			// 每次外层 SetFieldValue 只调用一次外层 setter；重入 SetFieldValue(s) 的
			// 内层写入另有其自身一次调用。
			wantCalls := []string{"outer"}
			wantSig := "outer"
			if method == "SetFieldValue" || method == "SetFieldsValue" {
				wantCalls = []string{"outer", "inner"}
				wantSig = "inner"
			}
			if method == "SubmitFails" {
				wantSig = ""
			}
			if !slices.Equal(calls, wantCalls) {
				t.Fatalf("setter 调用=%v, want %v", calls, wantCalls)
			}
			if sig.Peek() != wantSig {
				t.Fatalf("最终信号=%q, want %q", sig.Peek(), wantSig)
			}
			if method != "Submit" && method != "SubmitFails" && (submits.Load() != 0 || failed.Load() != 0 || validated.Load() != 0) {
				t.Fatalf("非提交路径不应有提交回调: %d/%d/%d", submits.Load(), failed.Load(), validated.Load())
			}
		})
	}
}

// SetFieldValue / SetFieldsValue 不触发校验与提交回调；只有显式 Validate/Submit 才
// 读取非响应式 getter 并写错误/回调。
func TestFormValueBindingSetDoesNotTriggerSubmitCallbacks(t *testing.T) {
	inst := ant.NewFormInstance()
	backing := ""
	getterCalls := 0
	var finish, finishFailed, validateFailed atomic.Int64
	tt := fiMount(t, 300, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(func() string { getterCalls++; return backing }, func(v string) { backing = v }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish.Add(1) }),
		ant.FormOnFinishFailed(func() { finishFailed.Add(1) }),
		ant.FormOnValidateFailed(func([]string) { validateFailed.Add(1) }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	base := getterCalls
	if base < 1 {
		t.Fatalf("构建期 ui.Watch 应至少读取 getter 一次: getterCalls=%d", base)
	}

	if !inst.SetFieldValue("字段", "x") {
		t.Fatal("SetFieldValue 应返回 true")
	}
	if got := inst.SetFieldsValue(map[string]string{"字段": "y"}); !slices.Equal(got, []string{"字段"}) {
		t.Fatalf("SetFieldsValue()=%v, want [字段]", got)
	}
	if getterCalls != base || finish.Load() != 0 || finishFailed.Load() != 0 || validateFailed.Load() != 0 {
		t.Fatalf("Set*Value 不应校验/回调: getterCalls=%d callbacks=%d/%d/%d",
			getterCalls, finish.Load(), finishFailed.Load(), validateFailed.Load())
	}
	if inst.GetFieldError("字段") != "" {
		t.Fatalf("Set*Value 后 GetFieldError=%q, want 空串", inst.GetFieldError("字段"))
	}

	// setter 写入非法值但同样不触发校验；显式 ValidateFields 才读取 getter 一次
	// 并写错误快照，仍不触发提交回调。
	if !inst.SetFieldValue("字段", "") {
		t.Fatal("SetFieldValue(空) 应返回 true")
	}
	if getterCalls != base {
		t.Fatalf("SetFieldValue(空) 不应触发校验: getterCalls=%d, want %d", getterCalls, base)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"字段必填"}) {
		t.Fatalf("ValidateFields()=%v, want [字段必填]", got)
	}
	if getterCalls != base+1 || finish.Load() != 0 || finishFailed.Load() != 0 || validateFailed.Load() != 0 {
		t.Fatalf("ValidateFields: getterCalls=%d callbacks=%d/%d/%d, want %d/0/0/0",
			getterCalls, finish.Load(), finishFailed.Load(), validateFailed.Load(), base+1)
	}

	// 改为有效后 Submit 成功（读取 getter 1 次），仅 OnFinish 一次。
	if !inst.SetFieldValue("字段", "ok") {
		t.Fatal("SetFieldValue(ok) 应返回 true")
	}
	if getterCalls != base+1 {
		t.Fatalf("SetFieldValue 不应触发规则: getterCalls=%d, want %d", getterCalls, base+1)
	}
	inst.Submit()
	if getterCalls != base+2 || finish.Load() != 1 || finishFailed.Load() != 0 || validateFailed.Load() != 0 {
		t.Fatalf("成功 Submit: getterCalls=%d callbacks=%d/%d/%d, want %d/1/0/0",
			getterCalls, finish.Load(), finishFailed.Load(), validateFailed.Load(), base+2)
	}

	// 提交后再次 Set*Value 仍不产生任何校验/回调。
	beforeFinish, beforeFailed, beforeValidated := finish.Load(), finishFailed.Load(), validateFailed.Load()
	if !inst.SetFieldValue("字段", "") {
		t.Fatal("SetFieldValue(空) 应返回 true")
	}
	if got := inst.SetFieldsValue(map[string]string{"字段": "z"}); !slices.Equal(got, []string{"字段"}) {
		t.Fatalf("SetFieldsValue()=%v, want [字段]", got)
	}
	if getterCalls != base+2 || finish.Load() != beforeFinish || finishFailed.Load() != beforeFailed || validateFailed.Load() != beforeValidated {
		t.Fatalf("提交后 Set*Value 不应校验/回调: getterCalls=%d callbacks=%d/%d/%d",
			getterCalls, finish.Load(), finishFailed.Load(), validateFailed.Load())
	}
}

// 并发 SetFieldValue / SetFieldsValue / ValidateFields / ValidateField / ResetFields /
// GetFieldsError 无死锁、无 panic、-race 干净；每个 Set*Value 对应恰好一次 setter；
// 结束后主线程校验结果确定。
func TestFormValueBindingConcurrentSetValidateReset(t *testing.T) {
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
	var setA, setB, expA, expB atomic.Int64
	tt := fiMount(t, 360, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(func() string { return read(&a) }, func(v string) {
			setA.Add(1)
			write(&a, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发甲必填"}))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(func() string { return read(&b) }, func(v string) {
			setB.Add(1)
			write(&b, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发乙必填"}))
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
				switch (g + i) % 5 {
				case 0:
					if !inst.SetFieldValue("甲", "") {
						t.Errorf("并发 SetFieldValue(甲) 应返回 true")
					}
					expA.Add(1)
				case 1:
					if !inst.SetFieldValue("乙", "值") {
						t.Errorf("并发 SetFieldValue(乙) 应返回 true")
					}
					expB.Add(1)
				case 2:
					got := inst.SetFieldsValue(map[string]string{"甲": "x", "乙": ""})
					if !slices.Equal(got, []string{"甲", "乙"}) {
						t.Errorf("并发 SetFieldsValue()=%v, want [甲 乙]", got)
					}
					expA.Add(1)
					expB.Add(1)
				case 3:
					for _, msg := range inst.ValidateFields() {
						if msg != "并发甲必填" && msg != "并发乙必填" {
							t.Errorf("并发 ValidateFields 返回意外文案 %q", msg)
						}
					}
				default:
					inst.ResetFields()
				}
				errs := inst.GetFieldsError()
				if len(errs) != 2 {
					t.Errorf("并发 GetFieldsError()=%v, want 2 个字段", errs)
				}
				if e := errs["甲"]; e != "" && e != "并发甲必填" {
					t.Errorf("并发 甲 快照=%q", e)
				}
				if e := errs["乙"]; e != "" && e != "并发乙必填" {
					t.Errorf("并发 乙 快照=%q", e)
				}
				if got := inst.ValidateField("甲"); got != "" && got != "并发甲必填" {
					t.Errorf("并发 ValidateField(甲)=%q", got)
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
		t.Fatal("BUG: 并发 SetFieldValue/Validate/Reset 未在超时内完成（可能死锁）")
	}

	if got, want := setA.Load(), expA.Load(); got != want {
		t.Fatalf("甲 setter 调用次数=%d, want %d", got, want)
	}
	if got, want := setB.Load(), expB.Load(); got != want {
		t.Fatalf("乙 setter 调用次数=%d, want %d", got, want)
	}

	// 并发结束后主线程显式写入/校验，结果确定。
	if !inst.SetFieldValue("甲", "ok") || !inst.SetFieldValue("乙", "ok") {
		t.Fatal("并发结束后主线程 SetFieldValue 应返回 true")
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("两字段均合法后 ValidateFields()=%v, want nil", got)
	}
	if !inst.SetFieldValue("甲", "") {
		t.Fatal("SetFieldValue(甲, 空) 应返回 true")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发甲必填"}) {
		t.Fatalf("甲置空后 ValidateFields()=%v, want [并发甲必填]", got)
	}
	if got := inst.GetFieldError("甲"); got != "并发甲必填" {
		t.Fatalf("最终 GetFieldError(甲)=%q", got)
	}
	if got := inst.GetFieldError("乙"); got != "" {
		t.Fatalf("最终 GetFieldError(乙)=%q, want 空串", got)
	}
}

// 默认像素不变：同一字段/规则/帮助/初始值下，只读的 FormItemValue 与带 setter 的
// FormItemValueBinding 初始整图像素一致；改动值后的实时错误/恢复画面也一致（有
// 控制器时 binding 用 SetFieldValue 写回，与旧路径 sig.Set 的画面一致）。
func TestFormValueBindingDefaultPixelsMatchLegacyValue(t *testing.T) {
	type variant struct {
		legacy     bool
		controller bool
	}
	build := func(t *testing.T, v variant) (*ui.Tester, *ui.Signal[string], *ant.FormInstance) {
		t.Helper()
		sig := ui.NewSignal("x")
		inst := ant.NewFormInstance()
		valueOpt := ant.FormItemValue(sig.Get)
		if !v.legacy {
			valueOpt = ant.FormItemValueBinding(sig.Get, func(s string) { sig.Set(s) })
		}
		var opts []ant.FormOption
		if v.controller {
			opts = append(opts, ant.FormController(inst))
		}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ant.Form(func() {
					ant.FormItem("字段", func() {
						ant.TextInput(sig, ant.Placeholder("字段输入"))
					}, ant.FormItemRequired(), valueOpt, ant.FormItemHelp("字段帮助"))
				}, opts...)
			})
		}, 660, 260)
		return tt, sig, inst
	}

	for _, tc := range []struct {
		name       string
		controller bool
	}{
		{"WithoutController", false},
		{"WithController", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacyTT, legacySig, _ := build(t, variant{legacy: true, controller: tc.controller})
			defer legacyTT.Close()
			bindingTT, bindingSig, inst := build(t, variant{legacy: false, controller: tc.controller})
			defer bindingTT.Close()
			legacyTT.SetLocale("zh-Hans")
			bindingTT.SetLocale("zh-Hans")
			legacyTT.Frame()
			bindingTT.Frame()

			if !fiSamePixels(legacyTT.Image(), bindingTT.Image()) {
				t.Fatal("初始画面：FormItemValueBinding 与旧 FormItemValue 像素不一致")
			}
			if legacyTT.HasText("此项为必填项") || bindingTT.HasText("此项为必填项") {
				t.Fatal("未触碰字段不应显示错误")
			}
			if !legacyTT.HasText("字段帮助") || !bindingTT.HasText("字段帮助") {
				t.Fatal("初始应显示帮助文案")
			}

			// 值清空：两者都进入 touched 并显示同一 onChange 必填错误。
			legacySig.Set("")
			if tc.controller {
				if !inst.SetFieldValue("字段", "") {
					t.Fatal("SetFieldValue(字段, 空) 应返回 true")
				}
			} else {
				bindingSig.Set("")
			}
			fiSettle(legacyTT)
			fiSettle(bindingTT)
			if !legacyTT.HasText("此项为必填项") || !bindingTT.HasText("此项为必填项") {
				t.Fatal("清空后两者都应显示必填错误")
			}
			if !fiSamePixels(legacyTT.Image(), bindingTT.Image()) {
				t.Fatal("实时必填错误画面：FormItemValueBinding 与旧 FormItemValue 像素不一致")
			}

			// 改回有效值：旧路径 sig.Set / 新路径 SetFieldValue，画面恢复一致。
			legacySig.Set("abc")
			if tc.controller {
				if !inst.SetFieldValue("字段", "abc") {
					t.Fatal("SetFieldValue(字段, abc) 应返回 true")
				}
			} else {
				bindingSig.Set("abc")
			}
			fiSettle(legacyTT)
			fiSettle(bindingTT)
			if legacyTT.HasText("此项为必填项") || bindingTT.HasText("此项为必填项") {
				t.Fatal("改回有效值后不应显示错误")
			}
			if !legacyTT.HasText("字段帮助") || !bindingTT.HasText("字段帮助") {
				t.Fatal("改回有效值后应回帮助文案")
			}
			if !fiSamePixels(legacyTT.Image(), bindingTT.Image()) {
				t.Fatal("恢复帮助画面：FormItemValueBinding 与旧 FormItemValue 像素不一致")
			}
		})
	}
}

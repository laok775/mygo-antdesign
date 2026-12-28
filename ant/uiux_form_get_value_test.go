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

// ---------- GetFieldValue / GetFieldsValue (C2) ----------

// 值来源：FormItemValue / FormItemValueBinding / 只读（nil set）/ 无规则有 getter
// 均可读；普通 FormItem、nil getter、FormItemValue(nil) 不可读且不出现于 map；
// 读取不调用 setter、返回 map 是副本。
func TestFormGetValueSources(t *testing.T) {
	inst := ant.NewFormInstance()
	var setCalls []string
	tt := fiMount(t, 620, func() {
		ant.FormItem("旧值", func() {}, ant.FormItemValue(func() string { return "old" }))
		ant.FormItem("绑定", func() {}, ant.FormItemValueBinding(func() string { return "bound" }, func(v string) {
			setCalls = append(setCalls, v)
		}))
		ant.FormItem("只读", func() {}, ant.FormItemValueBinding(func() string { return "readonly" }, nil))
		ant.FormItem("无规则", func() {}, ant.FormItemValueBinding(func() string { return "norules" }, func(v string) {
			setCalls = append(setCalls, v)
		}))
		ant.FormItem("普通", func() {})
		ant.FormItem("空getter", func() {}, ant.FormItemValueBinding(nil, func(v string) {
			setCalls = append(setCalls, v)
		}))
		ant.FormItem("全空", func() {}, ant.FormItemValueBinding(nil, nil))
		ant.FormItem("nil旧值", func() {}, ant.FormItemValue(nil))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	want := map[string]string{
		"旧值": "old", "绑定": "bound", "只读": "readonly", "无规则": "norules",
	}
	got := inst.GetFieldsValue()
	if got == nil {
		t.Fatal("GetFieldsValue() 返回 nil map")
	}
	if !maps.Equal(got, want) {
		t.Fatalf("GetFieldsValue()=%v, want %v", got, want)
	}
	for _, tc := range []struct {
		label, want string
	}{
		{"旧值", "old"},
		{"绑定", "bound"},
		{"只读", "readonly"},
		{"无规则", "norules"},
		{"普通", ""},
		{"空getter", ""},
		{"全空", ""},
		{"nil旧值", ""},
		{"未知", ""},
	} {
		if v := inst.GetFieldValue(tc.label); v != tc.want {
			t.Errorf("GetFieldValue(%q)=%q, want %q", tc.label, v, tc.want)
		}
	}

	// 返回 map 是独立副本：改写它不影响下一次读取。
	got["旧值"] = "改写"
	delete(got, "绑定")
	got["未知"] = "x"
	if again := inst.GetFieldsValue(); !maps.Equal(again, want) {
		t.Fatalf("改写返回 map 后 GetFieldsValue()=%v, want %v", again, want)
	}

	// Get*Value 只读，不调用任何 setter。
	if len(setCalls) != 0 {
		t.Fatalf("Get*Value 不应调用 setter: %v", setCalls)
	}
	// 只有 setter（nil getter）的字段不可读但仍可写；只读/全空字段跳过。
	if got := inst.SetFieldsValue(map[string]string{"只读": "x", "空getter": "x", "全空": "x"}); !slices.Equal(got, []string{"空getter"}) {
		t.Fatalf("SetFieldsValue()=%v, want [空getter]（nil getter 但 setter 非 nil）", got)
	}
	if !slices.Equal(setCalls, []string{"x"}) {
		t.Fatalf("setter 调用=%v, want [x]", setCalls)
	}
	if v := inst.GetFieldValue("空getter"); v != "" {
		t.Fatalf("nil getter 字段 GetFieldValue=%q, want 空串", v)
	}
	_ = inst.GetFieldsValue()
	if len(setCalls) != 1 {
		t.Fatalf("写入后 Get*Value 仍不应调用 setter: %v", setCalls)
	}

	// 无规则但有 getter 的字段不会进入校验路径：ValidateFields 通过，无错误快照。
	if errs := inst.ValidateFields(); errs != nil {
		t.Fatalf("无规则字段 ValidateFields()=%v, want nil", errs)
	}
	if errs := inst.GetFieldsError(); len(errs) != 8 {
		t.Fatalf("GetFieldsError()=%v, want 8 个活动槽位", errs)
	}
}

// GetFieldsValue 按字段槽首次注册顺序逐个调用 getter（结果 map 无序）；无 getter
// 的槽位跳过；隐藏的槽位跳过且重显后保留原槽位顺序；GetFieldValue 对隐藏字段
// 不调用旧 getter。
func TestFormGetValueReadOrder(t *testing.T) {
	inst := ant.NewFormInstance()
	showC := ui.NewSignal(true)
	var order []string
	record := func(label, val string) func() string {
		return func() string {
			order = append(order, label)
			return val
		}
	}
	tt := fiMount(t, 440, func() {
		ant.FormItem("甲", func() {}, ant.FormItemValueBinding(record("甲", "a"), func(string) {}))
		ant.FormItem("乙", func() {})
		ui.Show(showC.Get, func() {
			ant.FormItem("丙", func() {}, ant.FormItemValueBinding(record("丙", "c"), func(string) {}))
		})
		ant.FormItem("丁", func() {}, ant.FormItemValueBinding(record("丁", "d"), func(string) {}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.Frame()

	order = nil
	got := inst.GetFieldsValue()
	if want := []string{"甲", "丙", "丁"}; !slices.Equal(order, want) {
		t.Fatalf("GetFieldsValue getter 调用顺序=%v, want %v", order, want)
	}
	if want := map[string]string{"甲": "a", "丙": "c", "丁": "d"}; !maps.Equal(got, want) {
		t.Fatalf("GetFieldsValue()=%v, want %v", got, want)
	}

	// 隐藏丙：不调用其 getter、不进结果；GetFieldValue 也不调用。
	showC.Set(false)
	tt.Frame()
	order = nil
	if v := inst.GetFieldValue("丙"); v != "" {
		t.Fatalf("隐藏后 GetFieldValue(丙)=%q, want 空串", v)
	}
	if len(order) != 0 {
		t.Fatalf("隐藏字段 GetFieldValue 不应调用旧 getter: %v", order)
	}
	order = nil
	got = inst.GetFieldsValue()
	if want := []string{"甲", "丁"}; !slices.Equal(order, want) {
		t.Fatalf("隐藏后 getter 调用顺序=%v, want %v", order, want)
	}
	if _, ok := got["丙"]; ok || len(got) != 2 {
		t.Fatalf("隐藏后 GetFieldsValue()=%v, want 只含 甲/丁", got)
	}

	// 重显丙：槽位仍是首次注册的位置（甲, 乙, 丙, 丁），读取顺序恢复。
	showC.Set(true)
	tt.Frame()
	order = nil
	got = inst.GetFieldsValue()
	if want := []string{"甲", "丙", "丁"}; !slices.Equal(order, want) {
		t.Fatalf("重显后 getter 调用顺序=%v, want %v", order, want)
	}
	if want := map[string]string{"甲": "a", "丙": "c", "丁": "d"}; !maps.Equal(got, want) {
		t.Fatalf("重显后 GetFieldsValue()=%v, want %v", got, want)
	}
}

// 有 getter 但无 Required/Rules/Depends 的字段：Get*Value 可读；ValidateField /
// ValidateFields / Submit 仍不调用其 getter、不判失败、不写错误快照；有规则字段
// 的 Check/快照行为不受读取影响。
func TestFormGetValueNoRulesGetterDoesNotEnterValidation(t *testing.T) {
	inst := ant.NewFormInstance()
	var noRuleCalls, ruleGetterCalls, requiredGetterCalls, checkCalls int
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 440, func() {
		ant.FormItem("无规则", func() {}, ant.FormItemValueBinding(func() string {
			noRuleCalls++
			return "nr"
		}, func(string) {}))
		ant.FormItem("有规则", func() {}, ant.FormItemValue(func() string {
			ruleGetterCalls++
			return "bad"
		}), ant.FormItemRules(ant.FormRule{
			Check:   func(string) bool { checkCalls++; return false },
			Message: "有规则失败",
		}))
		ant.FormItem("必填", func() {}, ant.FormItemValueBinding(func() string {
			requiredGetterCalls++
			return ""
		}, func(string) {}), ant.FormItemRequired())
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	noBase, ruleBase, reqBase := noRuleCalls, ruleGetterCalls, requiredGetterCalls
	if noBase < 1 || ruleBase < 1 || reqBase < 1 {
		t.Fatalf("构建期 ui.Watch 应读取各 getter: %d/%d/%d", noBase, ruleBase, reqBase)
	}

	if got := inst.GetFieldValue("无规则"); got != "nr" {
		t.Fatalf("GetFieldValue(无规则)=%q, want nr", got)
	}
	if noRuleCalls != noBase+1 || checkCalls != 0 {
		t.Fatalf("GetFieldValue(无规则): noRuleCalls=%d (want %d) checkCalls=%d", noRuleCalls, noBase+1, checkCalls)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"无规则": "nr", "有规则": "bad", "必填": ""}) {
		t.Fatalf("GetFieldsValue()=%v", got)
	}
	if noRuleCalls != noBase+2 || ruleGetterCalls != ruleBase+1 || requiredGetterCalls != reqBase+1 || checkCalls != 0 {
		t.Fatalf("GetFieldsValue 读取计数: no=%d rule=%d req=%d check=%d",
			noRuleCalls, ruleGetterCalls, requiredGetterCalls, checkCalls)
	}
	if inst.GetFieldError("有规则") != "" || tt.HasText("有规则失败") || tt.HasText("此项为必填项") {
		t.Fatalf("Get*Value 不应触发校验/显示错误: err=%q shown=%v/%v",
			inst.GetFieldError("有规则"), tt.HasText("有规则失败"), tt.HasText("此项为必填项"))
	}

	// 不可校验字段 ValidateField 仍不读取 getter。
	if got := inst.ValidateField("无规则"); got != "" {
		t.Fatalf("ValidateField(无规则)=%q, want 空串", got)
	}
	if noRuleCalls != noBase+2 || checkCalls != 0 {
		t.Fatalf("不可校验字段 ValidateField 不应调用 getter/Check: no=%d check=%d", noRuleCalls, checkCalls)
	}

	// ValidateFields：跳过 无规则，只评估有规则与必填；失败顺序按字段槽顺序。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"有规则失败", "此项为必填项"}) {
		t.Fatalf("ValidateFields()=%v, want [有规则失败 此项为必填项]", got)
	}
	if noRuleCalls != noBase+2 {
		t.Fatalf("ValidateFields 不应调用无规则字段 getter: noRuleCalls=%d, want %d", noRuleCalls, noBase+2)
	}
	if checkCalls != 1 || ruleGetterCalls != ruleBase+2 || requiredGetterCalls != reqBase+2 {
		t.Fatalf("ValidateFields 评估计数: check=%d rule=%d req=%d, want 1/%d/%d",
			checkCalls, ruleGetterCalls, requiredGetterCalls, ruleBase+2, reqBase+2)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("ValidateFields 不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{
		"无规则": "", "有规则": "有规则失败", "必填": "此项为必填项",
	}) {
		t.Fatalf("GetFieldsError()=%v", errs)
	}

	// 校验之后读取：不改变快照/回调、不再触发 Check；各 getter 仍各读一次。
	checkBefore, noBefore, ruleBefore, reqBefore := checkCalls, noRuleCalls, ruleGetterCalls, requiredGetterCalls
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"无规则": "nr", "有规则": "bad", "必填": ""}) {
		t.Fatalf("校验后 GetFieldsValue()=%v", got)
	}
	if checkCalls != checkBefore || noRuleCalls != noBefore+1 || ruleGetterCalls != ruleBefore+1 || requiredGetterCalls != reqBefore+1 {
		t.Fatalf("校验后读取计数: check=%d no=%d rule=%d req=%d", checkCalls, noRuleCalls, ruleGetterCalls, requiredGetterCalls)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("读取不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// Submit 同样只评估可校验字段。
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("Submit 回调=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if checkCalls != 2 || noRuleCalls != noBefore+1 {
		t.Fatalf("Submit 评估计数: check=%d noRule=%d (want 2/%d)", checkCalls, noRuleCalls, noBefore+1)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"无规则": "nr", "有规则": "bad", "必填": ""}) {
		t.Fatalf("Submit 后 GetFieldsValue()=%v", got)
	}
}

// 重复 label：最后活动注册的 getter 生效；隐藏最后注册者后槽位不活动且不回退
// 旧 getter；后注册无 getter 遮蔽旧 getter；后注册只读（有 getter）仍可读。
func TestFormGetValueDuplicateLabel(t *testing.T) {
	t.Run("LaterGetterWinsAndHideClears", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		callsA, callsB := 0, 0
		tt := fiMount(t, 360, func() {
			ant.FormItem("重名", func() {}, ant.FormItemValueBinding(func() string {
				callsA++
				return "A"
			}, func(string) {}))
			ui.Show(show.Get, func() {
				ant.FormItem("重名", func() {}, ant.FormItemValueBinding(func() string {
					callsB++
					return "B"
				}, func(string) {}))
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		baseA := callsA
		if got := inst.GetFieldValue("重名"); got != "B" {
			t.Fatalf("重复 label GetFieldValue=%q, want B（最后注册）", got)
		}
		if callsA != baseA {
			t.Fatalf("较早注册的 getter 不应被读取: callsA=%d, want %d", callsA, baseA)
		}
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"重名": "B"}) {
			t.Fatalf("GetFieldsValue()=%v, want {重名: B}", got)
		}
		if callsA != baseA || callsB == 0 {
			t.Fatalf("读取计数: A=%d (base %d) B=%d", callsA, baseA, callsB)
		}

		show.Set(false)
		tt.Frame()
		baseA, baseB := callsA, callsB
		if got := inst.GetFieldValue("重名"); got != "" {
			t.Fatalf("隐藏最后注册者后 GetFieldValue=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
			t.Fatalf("隐藏后 GetFieldsValue()=%v, want 非 nil 空 map", got)
		}
		if callsA != baseA || callsB != baseB {
			t.Fatalf("隐藏后不应调用任何旧 getter: A=%d/%d B=%d/%d", callsA, baseA, callsB, baseB)
		}

		show.Set(true)
		tt.Frame()
		if got := inst.GetFieldValue("重名"); got != "B" {
			t.Fatalf("重显后 GetFieldValue=%q, want B", got)
		}
		if callsA != baseA {
			t.Fatalf("重显后不应回退旧 getter: callsA=%d, want %d", callsA, baseA)
		}
	})

	t.Run("LaterNoGetterShadowsEarlierGetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		callsA := 0
		tt := fiMount(t, 320, func() {
			ant.FormItem("重名", func() {}, ant.FormItemValueBinding(func() string {
				callsA++
				return "A"
			}, func(string) {}))
			ant.FormItem("重名", func() {})
			ant.FormItem("其它", func() {}, ant.FormItemValue(func() string { return "o" }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		baseA := callsA
		if got := inst.GetFieldValue("重名"); got != "" {
			t.Fatalf("后注册无 getter 遮蔽后 GetFieldValue(重名)=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"其它": "o"}) {
			t.Fatalf("GetFieldsValue()=%v, want 只含 其它", got)
		}
		if callsA != baseA {
			t.Fatalf("被遮蔽的旧 getter 不应调用: callsA=%d, want %d", callsA, baseA)
		}
	})

	t.Run("LaterReadOnlyStillReadable", func(t *testing.T) {
		inst := ant.NewFormInstance()
		tt := fiMount(t, 300, func() {
			ant.FormItem("重名", func() {}, ant.FormItemValueBinding(func() string { return "A" }, func(string) {}))
			ant.FormItem("重名", func() {}, ant.FormItemValue(func() string { return "B" }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		if got := inst.GetFieldValue("重名"); got != "B" {
			t.Fatalf("后注册只读 getter GetFieldValue=%q, want B", got)
		}
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"重名": "B"}) {
			t.Fatalf("GetFieldsValue()=%v, want {重名: B}", got)
		}
	})
}

// 字段 ui.Show 隐藏/重显：隐藏不可读且不调用旧 getter，重显后新活动 getter 可读；
// 整个 Form 卸载/窗口关闭同样不可读（非 nil 空 map）；重显 Form 后恢复。
func TestFormGetValueShowHideAndCleanup(t *testing.T) {
	t.Run("FieldShowHide", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		backing := "one"
		tt := fiMount(t, 300, func() {
			ui.Show(show.Get, func() {
				ant.FormItem("显隐", func() {}, ant.FormItemValueBinding(func() string { return backing }, func(v string) { backing = v }))
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		if got := inst.GetFieldValue("显隐"); got != "one" {
			t.Fatalf("显示时 GetFieldValue=%q, want one", got)
		}
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"显隐": "one"}) {
			t.Fatalf("GetFieldsValue()=%v, want {显隐: one}", got)
		}
		show.Set(false)
		tt.Frame()
		if got := inst.GetFieldValue("显隐"); got != "" {
			t.Fatalf("隐藏后 GetFieldValue=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
			t.Fatalf("隐藏后 GetFieldsValue()=%v, want 非 nil 空 map", got)
		}
		if inst.SetFieldValue("显隐", "x") {
			t.Fatal("隐藏后 SetFieldValue 应返回 false")
		}
		show.Set(true)
		tt.Frame()
		if !inst.SetFieldValue("显隐", "two") {
			t.Fatal("重显后 SetFieldValue 应返回 true")
		}
		if got := inst.GetFieldValue("显隐"); got != "two" {
			t.Fatalf("重显后 GetFieldValue=%q, want two", got)
		}
	})

	t.Run("WholeFormUnloadReshowClose", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		backing := "one"
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ui.Show(show.Get, func() {
					ant.Form(func() {
						ant.FormItem("卸载", func() {}, ant.FormItemValueBinding(func() string { return backing }, func(v string) { backing = v }))
					}, ant.FormController(inst))
				})
			})
		}, 660, 320)
		closed := false
		t.Cleanup(func() {
			if !closed {
				tt.Close()
			}
		})
		tt.Frame()

		if got := inst.GetFieldValue("卸载"); got != "one" {
			t.Fatalf("显示时 GetFieldValue=%q, want one", got)
		}
		show.Set(false)
		tt.Frame()
		if got := inst.GetFieldValue("卸载"); got != "" {
			t.Fatalf("Form 卸载后 GetFieldValue=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
			t.Fatalf("Form 卸载后 GetFieldsValue()=%v, want 非 nil 空 map", got)
		}
		show.Set(true)
		tt.Frame()
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"卸载": "one"}) {
			t.Fatalf("重显后 GetFieldsValue()=%v, want {卸载: one}", got)
		}

		tt.Close()
		closed = true
		if got := inst.GetFieldValue("卸载"); got != "" {
			t.Fatalf("窗口关闭后 GetFieldValue=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
			t.Fatalf("窗口关闭后 GetFieldsValue()=%v, want 非 nil 空 map", got)
		}
	})
}

// ui.Dynamic 重建 FormItem：GetFieldValue(s) 使用新注册 getter，旧 getter 不再
// 调用；值随构建分支变化。
func TestFormGetValueDynamicRebuild(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	callsA, callsB := 0, 0
	tt := fiMount(t, 340, func() {
		ui.Dynamic(func() {
			if stage.Get() == 0 {
				ant.FormItem("动态", func() {}, ant.FormItemValueBinding(func() string {
					callsA++
					return "A"
				}, func(string) {}))
				return
			}
			ant.FormItem("动态", func() {}, ant.FormItemValueBinding(func() string {
				callsB++
				return "B"
			}, func(string) {}))
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.Frame()

	baseA := callsA
	if got := inst.GetFieldValue("动态"); got != "A" {
		t.Fatalf("初始 GetFieldValue=%q, want A", got)
	}
	if callsA != baseA+1 || callsB != 0 {
		t.Fatalf("初始读取计数: A=%d (base %d) B=%d", callsA, baseA, callsB)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"动态": "A"}) {
		t.Fatalf("初始 GetFieldsValue()=%v, want {动态: A}", got)
	}

	stage.Set(1)
	tt.Frame()
	afterA := callsA
	if got := inst.GetFieldValue("动态"); got != "B" {
		t.Fatalf("重建后 GetFieldValue=%q, want B", got)
	}
	if callsA != afterA || callsB == 0 {
		t.Fatalf("重建后应只调用新 getter: A=%d (want %d) B=%d", callsA, afterA, callsB)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"动态": "B"}) {
		t.Fatalf("重建后 GetFieldsValue()=%v, want {动态: B}", got)
	}
}

// 同一实例绑定两个 Form：后构建者生效；旧 Form 清理不误清新绑定；当前绑定卸载后
// 不回退旧 Form（空 map）；重显后新绑定可读；重显甲（后构建）后只有甲可读。
func TestFormGetValueDualFormLastBuiltWins(t *testing.T) {
	inst := ant.NewFormInstance()
	showA, showB := ui.NewSignal(true), ui.NewSignal(true)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Show(showA.Get, func() {
				ant.Form(func() {
					ant.FormItem("甲", func() {}, ant.FormItemValue(func() string { return "a" }))
				}, ant.FormController(inst))
			})
			ui.Show(showB.Get, func() {
				ant.Form(func() {
					ant.FormItem("乙", func() {}, ant.FormItemValueBinding(func() string { return "b" }, func(string) {}))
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

	if got := inst.GetFieldValue("甲"); got != "" {
		t.Fatalf("旧 Form 字段 GetFieldValue(甲)=%q, want 空串", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"乙": "b"}) {
		t.Fatalf("初始 GetFieldsValue()=%v, want 只含 乙", got)
	}

	// 旧 Form 清理不得清掉乙的绑定。
	showA.Set(false)
	tt.Frame()
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"乙": "b"}) {
		t.Fatalf("旧 Form 清理后 GetFieldsValue()=%v, want {乙: b}", got)
	}

	// 当前绑定卸载：不可读且不回退甲。
	showB.Set(false)
	tt.Frame()
	if got := inst.GetFieldValue("乙"); got != "" {
		t.Fatalf("当前绑定卸载后 GetFieldValue(乙)=%q, want 空串", got)
	}
	if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
		t.Fatalf("当前绑定卸载后 GetFieldsValue()=%v, want 非 nil 空 map", got)
	}
	if got := inst.GetFieldValue("甲"); got != "" {
		t.Fatalf("卸载后不应回退旧 Form: GetFieldValue(甲)=%q", got)
	}

	// 重显乙：新构建的 Form 绑定为最新。
	showB.Set(true)
	tt.Frame()
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"乙": "b"}) {
		t.Fatalf("重显乙后 GetFieldsValue()=%v, want {乙: b}", got)
	}

	// 重显甲（后构建）：最新绑定变为甲。
	showA.Set(true)
	tt.Frame()
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"甲": "a"}) {
		t.Fatalf("重显甲后 GetFieldsValue()=%v, want {甲: a}", got)
	}
	if got := inst.GetFieldValue("乙"); got != "" {
		t.Fatalf("重显甲后 GetFieldValue(乙)=%q, want 空串", got)
	}
}

// nil / 零值 / 未绑定实例：GetFieldValue 返回 ""；GetFieldsValue 返回非 nil 空 map
// 且每次都是新副本；未绑定实例（含 FormController(nil) 表单）读不到字段。
func TestFormGetValueUnboundNilZero(t *testing.T) {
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
			res := fiCall(t, tc.name+" GetFieldValue", func() any { return inst.GetFieldValue("任意") })
			if got, ok := res.(string); !ok || got != "" {
				t.Fatalf("未绑定 GetFieldValue=(%q,%v), want 空串", got, ok)
			}
			got := fiCall(t, tc.name+" GetFieldsValue", func() any { return inst.GetFieldsValue() }).(map[string]string)
			if got == nil || len(got) != 0 {
				t.Fatalf("未绑定 GetFieldsValue()=%v, want 非 nil 空 map", got)
			}
			got["x"] = "y" // 修改返回副本安全
			if next := inst.GetFieldsValue(); next == nil || len(next) != 0 {
				t.Fatalf("未绑定第二次 GetFieldsValue()=%v, want 非 nil 空 map", next)
			}
		})
	}

	t.Run("MountedWithoutController", func(t *testing.T) {
		inst := ant.NewFormInstance()
		tt := fiMount(t, 260, func() {
			ant.FormItem("字段", func() {}, ant.FormItemValueBinding(func() string { return "x" }, func(string) {}))
		}, ant.FormController(nil))
		defer tt.Close()
		tt.Frame()
		if got := inst.GetFieldValue("字段"); got != "" {
			t.Fatalf("未绑定实例 GetFieldValue=%q, want 空串", got)
		}
		if got := inst.GetFieldsValue(); got == nil || len(got) != 0 {
			t.Fatalf("未绑定实例 GetFieldsValue()=%v, want 非 nil 空 map", got)
		}
	})
}

// SetFieldValue / SetFieldsValue 写回后 GetFieldValue(s) 立即读到新值（非响应式
// 变量与响应式信号均如此；空值也保留在 map 中）；读取不调用 setter。
func TestFormGetValueAfterSetFieldValue(t *testing.T) {
	inst := ant.NewFormInstance()
	name, email := "初始名", ""
	sig := ui.NewSignal("")
	setterCalls := 0
	tt := fiMount(t, 440, func() {
		ant.FormItem("用户名", func() {}, ant.FormItemValueBinding(func() string { return name }, func(v string) {
			setterCalls++
			name = v
		}))
		ant.FormItem("邮箱", func() {}, ant.FormItemValueBinding(func() string { return email }, func(v string) {
			setterCalls++
			email = v
		}))
		ant.FormItem("响应式", func() {}, ant.FormItemValueBinding(sig.Get, func(v string) {
			setterCalls++
			sig.Set(v)
		}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.Frame()

	want := map[string]string{"用户名": "初始名", "邮箱": "", "响应式": ""}
	if got := inst.GetFieldsValue(); !maps.Equal(got, want) {
		t.Fatalf("初始 GetFieldsValue()=%v, want %v（空值有 getter 也在 map 中）", got, want)
	}
	if !inst.SetFieldValue("用户名", "张三") {
		t.Fatal("SetFieldValue(用户名, 张三) 应返回 true")
	}
	if got := inst.GetFieldValue("用户名"); got != "张三" {
		t.Fatalf("SetFieldValue 后 GetFieldValue=%q, want 张三", got)
	}
	if got := inst.GetFieldsValue(); got["用户名"] != "张三" || setterCalls != 1 {
		t.Fatalf("SetFieldValue 后 GetFieldsValue()=%v setterCalls=%d", got, setterCalls)
	}

	if got := inst.SetFieldsValue(map[string]string{"邮箱": "zhang@example.com", "响应式": "x"}); !slices.Equal(got, []string{"邮箱", "响应式"}) {
		t.Fatalf("SetFieldsValue()=%v, want [邮箱 响应式]", got)
	}
	if email != "zhang@example.com" || sig.Peek() != "x" || setterCalls != 3 {
		t.Fatalf("setter 后状态: email=%q sig=%q setterCalls=%d", email, sig.Peek(), setterCalls)
	}
	if got := inst.GetFieldValue("邮箱"); got != "zhang@example.com" {
		t.Fatalf("SetFieldsValue 后 GetFieldValue(邮箱)=%q", got)
	}
	if got := inst.GetFieldValue("响应式"); got != "x" {
		t.Fatalf("SetFieldsValue 后 GetFieldValue(响应式)=%q, want x", got)
	}
	want = map[string]string{"用户名": "张三", "邮箱": "zhang@example.com", "响应式": "x"}
	if got := inst.GetFieldsValue(); !maps.Equal(got, want) {
		t.Fatalf("SetFieldsValue 后 GetFieldsValue()=%v, want %v", got, want)
	}

	// Get*Value 只读：不调用 setter。
	beforeSet := setterCalls
	_ = inst.GetFieldValue("邮箱")
	_ = inst.GetFieldValue("响应式")
	_ = inst.GetFieldsValue()
	if setterCalls != beforeSet {
		t.Fatalf("Get*Value 不应调用 setter: before=%d after=%d", beforeSet, setterCalls)
	}
}

// ResetFields 不改应用侧值，也不清除 getter：Reset 前后 GetFieldValue(s) 读到同一
// 值；读取不清错误快照/触发行显示变化；显式校验/提交仍按应用值工作。
func TestFormGetValueResetKeepsValue(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	tt := fiMount(t, 300, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if got := inst.GetFieldValue("字段"); got != "" {
		t.Fatalf("初始 GetFieldValue=%q, want 空串", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": ""}) {
		t.Fatalf("初始 GetFieldsValue()=%v, want {字段: \"\"}", got)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"字段必填"}) {
		t.Fatalf("初始 ValidateFields()=%v, want [字段必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("字段必填") {
		t.Fatal("ValidateFields 失败后应显示错误")
	}

	// 读取不改变错误快照、不清除界面错误。
	if got := inst.GetFieldValue("字段"); got != "" {
		t.Fatalf("校验后 GetFieldValue=%q, want 空串", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": ""}) {
		t.Fatalf("校验后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "字段必填" || !tt.HasText("字段必填") {
		t.Fatalf("读取不应改变错误快照/界面: err=%q shown=%v", inst.GetFieldError("字段"), tt.HasText("字段必填"))
	}

	if !inst.SetFieldValue("字段", "abc") {
		t.Fatal("SetFieldValue(字段, abc) 应返回 true")
	}
	fiSettle(tt)
	if got := inst.GetFieldValue("字段"); got != "abc" {
		t.Fatalf("SetFieldValue 后 GetFieldValue=%q, want abc", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": "abc"}) {
		t.Fatalf("SetFieldValue 后 GetFieldsValue()=%v", got)
	}
	// 快照仍是上次 ValidateFields 的旧结果（读取与 setter 都不刷新快照）。
	if inst.GetFieldError("字段") != "字段必填" {
		t.Fatalf("SetFieldValue/Get*Value 不应刷新错误快照: GetFieldError=%q", inst.GetFieldError("字段"))
	}

	inst.ResetFields()
	fiSettle(tt)
	if sig.Peek() != "abc" {
		t.Fatalf("ResetFields 不应改应用值: sig=%q", sig.Peek())
	}
	if got := inst.GetFieldValue("字段"); got != "abc" {
		t.Fatalf("ResetFields 后 GetFieldValue=%q, want abc", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": "abc"}) {
		t.Fatalf("ResetFields 后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "" || tt.HasText("字段必填") {
		t.Fatalf("ResetFields 后应清错/静音: err=%q shown=%v", inst.GetFieldError("字段"), tt.HasText("字段必填"))
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("ResetFields 后合法值 ValidateFields()=%v, want nil", got)
	}
}

// GetFieldValue 的 getter 内同步重入 9 类 FormInstance 方法：3s 探针内返回、无
// 自死锁；外层读取返回当前 getter 值，内层操作结果/回调/状态确定。
func TestFormGetValueGetterReentrantMethods(t *testing.T) {
	methods := []string{
		"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields",
		"ResetFields", "Submit", "SubmitFails", "SetFieldValue", "SetFieldsValue",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := ant.NewFormInstance()
			cur := "ok"
			var setterCalls []string
			var inner any
			armed := false
			var submits, failed, validated atomic.Int64
			getter := func() string {
				if !armed {
					return cur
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
					cur = ""
					inst.Submit()
				case "SetFieldValue":
					inner = inst.SetFieldValue("重入", "set-by-getter")
				case "SetFieldsValue":
					inner = inst.SetFieldsValue(map[string]string{"重入": "set-by-fields"})
				}
				return cur
			}
			tt := fiMount(t, 320, func() {
				ant.FormItem("重入", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("重入输入"))
				}, ant.FormItemValueBinding(getter, func(v string) {
					setterCalls = append(setterCalls, v)
					cur = v
				}), ant.FormItemRules(ant.FormRule{Required: true, Message: "重入必填"}))
			}, ant.FormController(inst),
				ant.FormOnFinish(func() { submits.Add(1) }),
				ant.FormOnFinishFailed(func() { failed.Add(1) }),
				ant.FormOnValidateFailed(func([]string) { validated.Add(1) }))
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			armed = true
			res := fiCall(t, "getter 内重入 "+method, func() any {
				return inst.GetFieldValue("重入")
			})
			got, ok := res.(string)
			if !ok {
				t.Fatalf("GetFieldValue 返回 %T, want string", res)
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
			case "SetFieldValue":
				if b, ok := inner.(bool); !ok || !b {
					t.Fatalf("inner SetFieldValue=%v, want true", inner)
				}
			case "SetFieldsValue":
				if vals, ok := inner.([]string); !ok || !slices.Equal(vals, []string{"重入"}) {
					t.Fatalf("inner SetFieldsValue=%v, want [重入]", inner)
				}
			}

			wantGot, wantCur := "ok", "ok"
			switch method {
			case "SubmitFails":
				wantGot, wantCur = "", ""
			case "SetFieldValue":
				wantGot, wantCur = "set-by-getter", "set-by-getter"
			case "SetFieldsValue":
				wantGot, wantCur = "set-by-fields", "set-by-fields"
			}
			if got != wantGot {
				t.Fatalf("GetFieldValue=%q, want %q（getter 内重入 %s）", got, wantGot, method)
			}
			if cur != wantCur {
				t.Fatalf("最终应用值 cur=%q, want %q", cur, wantCur)
			}
			var wantSetter []string
			switch method {
			case "SetFieldValue":
				wantSetter = []string{"set-by-getter"}
			case "SetFieldsValue":
				wantSetter = []string{"set-by-fields"}
			}
			if !slices.Equal(setterCalls, wantSetter) {
				t.Fatalf("setter 调用=%v, want %v", setterCalls, wantSetter)
			}
			if method != "Submit" && method != "SubmitFails" &&
				(submits.Load() != 0 || failed.Load() != 0 || validated.Load() != 0) {
				t.Fatalf("非提交路径不应有提交回调: %d/%d/%d", submits.Load(), failed.Load(), validated.Load())
			}
		})
	}
}

// GetFieldsValue / GetFieldValue 的 getter 重入使后续字段/绑定失效或重建：
//   - 隐藏后续字段 → 跳过并继续；
//   - 重新显示后续字段 → 使用重新活动的新 getter；
//   - 卸载整个 Form（绑定失效）→ 停止剩余 getter，返回已收集（当前字段不计）；
//   - Dynamic 重建后续字段 → 使用新活动 getter，旧 getter 不再调用；
//   - getter 隐藏/重建自身 → 本次读取作废（GetFieldValue 返回 ""，GetFieldsValue
//     跳过该字段并继续后续字段）；下一次按新的活动状态读取。
func TestFormGetValueReentrantInvalidationAndRebuild(t *testing.T) {
	t.Run("HideLaterFieldSkipsAndContinues", func(t *testing.T) {
		inst := ant.NewFormInstance()
		showB := ui.NewSignal(true)
		armed := false
		callsB := 0
		tt := fiMount(t, 380, func() {
			ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
				if armed {
					armed = false
					showB.Set(false)
				}
				return "a"
			}, func(string) {}))
			ui.Show(showB.Get, func() {
				ant.FormItem("乙", func() {}, ant.FormItemValue(func() string {
					callsB++
					return "b"
				}))
			})
			ant.FormItem("丙", func() {}, ant.FormItemValue(func() string { return "c" }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		callsB = 0
		armed = true
		got := fiCall(t, "GetFieldsValue 内隐藏后续字段（getter 重入）", func() any {
			return inst.GetFieldsValue()
		}).(map[string]string)
		if !maps.Equal(got, map[string]string{"甲": "a", "丙": "c"}) {
			t.Fatalf("隐藏后续字段后 GetFieldsValue()=%v, want {甲: a, 丙: c}", got)
		}
		if callsB != 0 {
			t.Fatalf("被隐藏的乙 getter 不应调用: callsB=%d", callsB)
		}
	})

	t.Run("ShowLaterFieldUsesReactivatedGetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		showB := ui.NewSignal(true)
		armed := false
		tt := fiMount(t, 380, func() {
			ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
				if armed {
					armed = false
					showB.Set(true)
				}
				return "a"
			}, func(string) {}))
			ui.Show(showB.Get, func() {
				ant.FormItem("乙", func() {}, ant.FormItemValue(func() string { return "b" }))
			})
			ant.FormItem("丙", func() {}, ant.FormItemValue(func() string { return "c" }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		// 先注册乙槽位再隐藏；调用开始时乙不活动。
		showB.Set(false)
		tt.Frame()
		armed = true
		got := fiCall(t, "GetFieldsValue 内重新显示后续字段（getter 重入）", func() any {
			return inst.GetFieldsValue()
		}).(map[string]string)
		if !maps.Equal(got, map[string]string{"甲": "a", "乙": "b", "丙": "c"}) {
			t.Fatalf("重新显示后续字段后 GetFieldsValue()=%v, want {甲: a, 乙: b, 丙: c}", got)
		}
	})

	t.Run("InvalidatesBindingStopsAndReturnsCollected", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		armed := false
		callsB := 0
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ui.Show(show.Get, func() {
					ant.Form(func() {
						ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
							if armed {
								armed = false
								show.Set(false)
							}
							return "a"
						}, func(string) {}))
						ant.FormItem("乙", func() {}, ant.FormItemValueBinding(func() string {
							callsB++
							return "b"
						}, func(string) {}))
					}, ant.FormController(inst))
				})
			})
		}, 660, 340)
		defer tt.Close()
		tt.Frame()

		callsB = 0
		armed = true
		res := fiCall(t, "GetFieldsValue 内卸载绑定（getter 重入）", func() any {
			return inst.GetFieldsValue()
		})
		got, ok := res.(map[string]string)
		if !ok {
			t.Fatalf("GetFieldsValue 返回 %T", res)
		}
		if got == nil || len(got) != 0 {
			t.Fatalf("绑定失效后 GetFieldsValue()=%v, want 非 nil 空 map（当前字段不计入）", got)
		}
		if callsB != 0 {
			t.Fatalf("绑定失效后不应调用后续 getter: callsB=%d", callsB)
		}
		if v := inst.GetFieldValue("甲"); v != "" {
			t.Fatalf("绑定失效后 GetFieldValue(甲)=%q, want 空串", v)
		}
		if next := inst.GetFieldsValue(); next == nil || len(next) != 0 {
			t.Fatalf("绑定失效后 GetFieldsValue()=%v, want 非 nil 空 map", next)
		}

		// 重显 Form：新绑定可读（armed 已清，getter 不再隐藏）。
		show.Set(true)
		tt.Frame()
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"甲": "a", "乙": "b"}) {
			t.Fatalf("重显后 GetFieldsValue()=%v, want {甲: a, 乙: b}", got)
		}
	})

	t.Run("RebuildLaterFieldUsesNewGetter", func(t *testing.T) {
		inst := ant.NewFormInstance()
		gate := ui.NewSignal(0)
		armed := false
		oldCalls, newCalls := 0, 0
		tt := fiMount(t, 360, func() {
			ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
				if armed {
					armed = false
					gate.Set(1)
				}
				return "a"
			}, func(string) {}))
			ui.Dynamic(func() {
				if gate.Get() == 0 {
					ant.FormItem("乙", func() {}, ant.FormItemValueBinding(func() string {
						oldCalls++
						return "old"
					}, func(string) {}))
					return
				}
				ant.FormItem("乙", func() {}, ant.FormItemValueBinding(func() string {
					newCalls++
					return "new"
				}, func(string) {}))
			})
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		// ui.Watch 构建期会读取旧 getter 一次；清零后验证读取时只调用新 getter。
		oldCalls, newCalls = 0, 0
		armed = true
		got := fiCall(t, "GetFieldsValue 内重建后续字段（getter 重入）", func() any {
			return inst.GetFieldsValue()
		}).(map[string]string)
		if !maps.Equal(got, map[string]string{"甲": "a", "乙": "new"}) {
			t.Fatalf("重建后续字段后 GetFieldsValue()=%v, want {甲: a, 乙: new}", got)
		}
		if oldCalls != 0 {
			t.Fatalf("旧字段 getter 不应被调用: oldCalls=%d", oldCalls)
		}
		if newCalls == 0 {
			t.Fatal("重建后的新 getter 应被调用")
		}
		if gate.Peek() != 1 {
			t.Fatalf("getter 内 gate.Set(1) 未生效: gate=%d", gate.Peek())
		}
	})

	t.Run("SelfHideSkipsFieldAndContinues", func(t *testing.T) {
		inst := ant.NewFormInstance()
		show := ui.NewSignal(true)
		armed := false
		callsB := 0
		tt := fiMount(t, 360, func() {
			ui.Show(show.Get, func() {
				ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
					if armed {
						armed = false
						show.Set(false)
					}
					return "a"
				}, func(string) {}))
			})
			ant.FormItem("乙", func() {}, ant.FormItemValue(func() string {
				callsB++
				return "b"
			}))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		// GetFieldValue：getter 自隐藏后本次读取作废返回 ""，下一次仍不可读。
		callsB = 0
		armed = true
		res := fiCall(t, "GetFieldValue 内隐藏自身", func() any {
			return inst.GetFieldValue("甲")
		})
		if v, ok := res.(string); !ok || v != "" {
			t.Fatalf("getter 自隐藏后 GetFieldValue=(%q,%v), want 空串", v, ok)
		}
		if show.Peek() {
			t.Fatal("getter 内 show.Set(false) 未生效")
		}
		if v := inst.GetFieldValue("甲"); v != "" {
			t.Fatalf("自隐藏后再次 GetFieldValue=%q, want 空串", v)
		}
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"乙": "b"}) {
			t.Fatalf("自隐藏后 GetFieldsValue()=%v, want {乙: b}", got)
		}
		if callsB == 0 {
			t.Fatal("绑定仍可用时，GetFieldsValue 应继续读取后续字段 乙")
		}

		// GetFieldsValue：getter 在遍历中隐藏自身 → 跳过 甲，继续读 乙。
		show.Set(true)
		tt.Frame()
		callsB = 0
		armed = true
		got := fiCall(t, "GetFieldsValue 内隐藏自身", func() any {
			return inst.GetFieldsValue()
		}).(map[string]string)
		if !maps.Equal(got, map[string]string{"乙": "b"}) {
			t.Fatalf("getter 自隐藏后 GetFieldsValue()=%v, want {乙: b}（甲 跳过）", got)
		}
		if show.Peek() || callsB == 0 {
			t.Fatalf("自隐藏/后续读取状态: show=%v callsB=%d", show.Peek(), callsB)
		}
		if next := inst.GetFieldsValue(); !maps.Equal(next, map[string]string{"乙": "b"}) {
			t.Fatalf("自隐藏后下一次 GetFieldsValue()=%v, want {乙: b}", next)
		}
	})

	t.Run("SelfRebuildSkipsOldValueAndNextReadsNew", func(t *testing.T) {
		inst := ant.NewFormInstance()
		gate := ui.NewSignal(0)
		armed := false
		oldCalls, newCalls := 0, 0
		tt := fiMount(t, 360, func() {
			ui.Dynamic(func() {
				if gate.Get() == 0 {
					ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
						oldCalls++
						if armed {
							armed = false
							gate.Set(1)
						}
						return "old"
					}, func(string) {}))
					return
				}
				ant.FormItem("甲", func() {}, ant.FormItemValueBinding(func() string {
					newCalls++
					return "new"
				}, func(string) {}))
			})
			ant.FormItem("乙", func() {}, ant.FormItemValue(func() string { return "b" }))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.Frame()

		// GetFieldValue：getter 重建同 label → 本次作废 ""，下一次读到 new。
		oldCalls, newCalls = 0, 0
		armed = true
		res := fiCall(t, "GetFieldValue 内重建自身", func() any {
			return inst.GetFieldValue("甲")
		})
		if v, ok := res.(string); !ok || v != "" {
			t.Fatalf("getter 重建自身后 GetFieldValue=(%q,%v), want 空串", v, ok)
		}
		if gate.Peek() != 1 || oldCalls != 1 {
			t.Fatalf("自重建状态: gate=%d oldCalls=%d, want 1/1", gate.Peek(), oldCalls)
		}
		if got := inst.GetFieldValue("甲"); got != "new" {
			t.Fatalf("重建后下一次 GetFieldValue=%q, want new", got)
		}
		oldBefore := oldCalls
		if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"甲": "new", "乙": "b"}) {
			t.Fatalf("重建后 GetFieldsValue()=%v, want {甲: new, 乙: b}", got)
		}
		if oldCalls != oldBefore {
			t.Fatalf("旧 getter 不应再调用: oldCalls=%d, want %d", oldCalls, oldBefore)
		}

		// 回到旧分支后 GetFieldsValue：遍历中自重建 → 跳过 甲、继续 乙；下次读到 new。
		gate.Set(0)
		tt.Frame()
		oldCalls, newCalls = 0, 0
		armed = true
		got := fiCall(t, "GetFieldsValue 内重建自身", func() any {
			return inst.GetFieldsValue()
		}).(map[string]string)
		if !maps.Equal(got, map[string]string{"乙": "b"}) {
			t.Fatalf("遍历中自重建后 GetFieldsValue()=%v, want {乙: b}（甲 跳过）", got)
		}
		if gate.Peek() != 1 || oldCalls != 1 {
			t.Fatalf("遍历中自重建状态: gate=%d oldCalls=%d, want 1/1", gate.Peek(), oldCalls)
		}
		if next := inst.GetFieldsValue(); !maps.Equal(next, map[string]string{"甲": "new", "乙": "b"}) {
			t.Fatalf("重建后下一次 GetFieldsValue()=%v, want {甲: new, 乙: b}", next)
		}
		if oldCalls != 1 {
			t.Fatalf("旧 getter 不应再调用: oldCalls=%d, want 1", oldCalls)
		}
	})
}

// 并发 GetFieldValue / GetFieldsValue / SetFieldValue / SetFieldsValue / ValidateFields /
// ValidateField / ResetFields / GetFieldError(s)：无死锁、无 panic、-race 干净；
// 读取只返回允许的当前值；每个 Set*Value 对应恰好一次 setter；结束后结果确定。
func TestFormGetValueConcurrentReadWriteReset(t *testing.T) {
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
	tt := fiMount(t, 380, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemValueBinding(func() string {
			getA.Add(1)
			return read(&a)
		}, func(v string) {
			setA.Add(1)
			write(&a, v)
		}), ant.FormItemRules(ant.FormRule{Required: true, Message: "并发甲必填"}))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValueBinding(func() string {
			getB.Add(1)
			return read(&b)
		}, func(v string) {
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
				switch (g + i) % 6 {
				case 0:
					if v := inst.GetFieldValue("甲"); v != "" && v != "x" {
						t.Errorf("并发 GetFieldValue(甲)=%q, want \"\" 或 x", v)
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
					got := inst.SetFieldsValue(map[string]string{"甲": "x", "乙": ""})
					if !slices.Equal(got, []string{"甲", "乙"}) {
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
				if got := inst.GetFieldsError(); len(got) != 2 {
					t.Errorf("并发 GetFieldsError()=%v, want 2 字段", got)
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
		t.Fatal("BUG: 并发 Get/Set/Validate/Reset 未在超时内完成（可能死锁）")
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

	// 并发结束后主线程显式写入/校验，结果确定。
	if !inst.SetFieldValue("甲", "ok") || !inst.SetFieldValue("乙", "ok") {
		t.Fatal("并发结束后主线程 SetFieldValue 应返回 true")
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"甲": "ok", "乙": "ok"}) {
		t.Fatalf("结束后 GetFieldsValue()=%v, want {甲: ok, 乙: ok}", got)
	}
	if got := inst.GetFieldValue("甲"); got != "ok" {
		t.Fatalf("结束后 GetFieldValue(甲)=%q, want ok", got)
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
	if got := inst.GetFieldValue("甲"); got != "" {
		t.Fatalf("最终 GetFieldValue(甲)=%q, want 空串", got)
	}
	if got := inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"甲": "", "乙": "ok"}) {
		t.Fatalf("最终 GetFieldsValue()=%v, want {甲: \"\", 乙: ok}", got)
	}
}

// GetFieldValue(s) 无校验副作用：不评估规则/不写错误快照/不改 touched/不触发
// 回调；ValidateFields / ValidateField / Submit / ResetFields 的既有结果与回调
// 顺序不变。
func TestFormGetValueNoValidationSideEffects(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("bad")
	checks := 0
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 300, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{
				Check:   func(s string) bool { checks++; return s == "good" },
				Message: "字段错误",
			}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	readBoth := func() map[string]string {
		t.Helper()
		before := checks
		if got := inst.GetFieldValue("字段"); got != sig.Peek() {
			t.Fatalf("GetFieldValue=%q, want 当前信号 %q", got, sig.Peek())
		}
		got := inst.GetFieldsValue()
		if checks != before {
			t.Fatalf("Get*Value 触发规则评估: checks before=%d after=%d", before, checks)
		}
		return got
	}

	if checks != 0 || inst.GetFieldError("字段") != "" || tt.HasText("字段错误") {
		t.Fatalf("初始不应校验/显示错误: checks=%d err=%q shown=%v", checks, inst.GetFieldError("字段"), tt.HasText("字段错误"))
	}
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "bad"}) {
		t.Fatalf("初始 GetFieldsValue()=%v", got)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("Get*Value 不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// 显式 ValidateFields 写错误快照。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"字段错误"}) {
		t.Fatalf("ValidateFields()=%v, want [字段错误]", got)
	}
	if checks != 1 {
		t.Fatalf("ValidateFields 应评估一次 Check: checks=%d", checks)
	}
	fiSettle(tt)
	if !tt.HasText("字段错误") || inst.GetFieldError("字段") != "字段错误" {
		t.Fatalf("ValidateFields 后错误应显示/入快照: shown=%v err=%q", tt.HasText("字段错误"), inst.GetFieldError("字段"))
	}

	// 读取不清快照/不改变界面/不触发回调。
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "bad"}) {
		t.Fatalf("校验后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "字段错误" || !tt.HasText("字段错误") {
		t.Fatalf("读取不应清除错误快照/界面: err=%q shown=%v", inst.GetFieldError("字段"), tt.HasText("字段错误"))
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("读取不应触发提交回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}

	// 已触碰后改为合法值：onChange 实时错误消失；快照仍保留到显式校验。
	sig.Set("good")
	fiSettle(tt)
	if tt.HasText("字段错误") {
		t.Fatal("已触碰字段改为合法值后实时错误应消失")
	}
	if inst.GetFieldError("字段") != "字段错误" {
		t.Fatalf("快照应保留到显式校验: GetFieldError=%q", inst.GetFieldError("字段"))
	}
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "good"}) {
		t.Fatalf("改值后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "字段错误" {
		t.Fatalf("读取不应清除旧错误快照: GetFieldError=%q", inst.GetFieldError("字段"))
	}

	// ResetFields：不改值、清快照、静音。
	inst.ResetFields()
	fiSettle(tt)
	if inst.GetFieldError("字段") != "" || tt.HasText("字段错误") {
		t.Fatalf("ResetFields 后应清错/静音: err=%q shown=%v", inst.GetFieldError("字段"), tt.HasText("字段错误"))
	}
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "good"}) {
		t.Fatalf("ResetFields 后 GetFieldsValue()=%v", got)
	}
	if got := inst.ValidateField("字段"); got != "" || inst.GetFieldError("字段") != "" {
		t.Fatalf("合法值 ValidateField=(%q,%q), want 空串/空串", got, inst.GetFieldError("字段"))
	}

	// 置为非法值 → Submit 失败；读取不改变快照/回调。
	sig.Set("bad")
	fiSettle(tt)
	if !tt.HasText("字段错误") {
		t.Fatal("已触碰字段改为非法值后实时错误应显示")
	}
	inst.Submit()
	if validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("失败 Submit 回调=%d/%d/%d, want 1/1/0", validateFailed, finishFailed, finish)
	}
	if inst.GetFieldError("字段") != "字段错误" {
		t.Fatalf("失败 Submit 后 GetFieldError=%q", inst.GetFieldError("字段"))
	}
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "bad"}) {
		t.Fatalf("Submit 后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "字段错误" || validateFailed != 1 || finishFailed != 1 || finish != 0 {
		t.Fatalf("Submit 后读取改变了状态/回调: err=%q callbacks=%d/%d/%d",
			inst.GetFieldError("字段"), validateFailed, finishFailed, finish)
	}

	// 改有效值 → Submit 成功；读取后回调/快照保持既定结果。
	inst.SetFieldValue("字段", "good")
	fiSettle(tt)
	inst.Submit()
	if finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 回调=%d/%d/%d, want 1/1/1", finish, finishFailed, validateFailed)
	}
	if got := readBoth(); !maps.Equal(got, map[string]string{"字段": "good"}) {
		t.Fatalf("成功 Submit 后 GetFieldsValue()=%v", got)
	}
	if inst.GetFieldError("字段") != "" || finish != 1 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("成功 Submit 后读取改变了状态/回调: err=%q callbacks=%d/%d/%d",
			inst.GetFieldError("字段"), finish, finishFailed, validateFailed)
	}
}

// 读取零回归：相同的两个 Form，一个反复 GetFieldValue(s)，另一个从不读取；
// 初始、ValidateFields 失败后、Submit 失败后、改合法值恢复后、Submit 成功后
// 画面逐像素一致，错误快照与回调计数也一致（读取不改像素/校验/回调）。
func TestFormGetValueReadsDoNotChangePixels(t *testing.T) {
	type rig struct {
		tt             *ui.Tester
		sig            *ui.Signal[string]
		inst           *ant.FormInstance
		finish         int
		finishFailed   int
		validateFailed int
	}
	build := func() *rig {
		r := &rig{sig: ui.NewSignal("bad"), inst: ant.NewFormInstance()}
		r.tt = ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
				ant.Form(func() {
					ant.FormItem("字段", func() {
						ant.TextInput(r.sig, ant.Placeholder("字段输入"))
					}, ant.FormItemValueBinding(r.sig.Get, r.sig.Set),
						ant.FormItemRules(ant.FormRule{
							Check:   func(s string) bool { return s == "good" },
							Message: "字段错误",
						}), ant.FormItemHelp("字段帮助"))
				}, ant.FormController(r.inst),
					ant.FormOnFinish(func() { r.finish++ }),
					ant.FormOnFinishFailed(func() { r.finishFailed++ }),
					ant.FormOnValidateFailed(func([]string) { r.validateFailed++ }))
			})
		}, 620, 280)
		r.tt.SetLocale("zh-Hans")
		return r
	}
	withReads, control := build(), build()
	defer withReads.tt.Close()
	defer control.tt.Close()
	withReads.tt.Frame()
	control.tt.Frame()

	// 初始读取不改变任何东西（不触发校验/错误/像素）。
	for i := 0; i < 3; i++ {
		if got := withReads.inst.GetFieldValue("字段"); got != "bad" {
			t.Fatalf("第 %d 次 GetFieldValue=%q, want bad", i+1, got)
		}
		if got := withReads.inst.GetFieldsValue(); !maps.Equal(got, map[string]string{"字段": "bad"}) {
			t.Fatalf("第 %d 次 GetFieldsValue=%v", i+1, got)
		}
	}
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("初始读取后画面与未读取的对照 Form 不一致")
	}
	if withReads.tt.HasText("字段错误") || control.tt.HasText("字段错误") {
		t.Fatal("读取不应让未校验字段显示错误")
	}

	// ValidateFields 失败：两者结果/错误快照/画面一致。
	gotR := withReads.inst.ValidateFields()
	gotC := control.inst.ValidateFields()
	if !slices.Equal(gotR, []string{"字段错误"}) || !slices.Equal(gotC, []string{"字段错误"}) {
		t.Fatalf("ValidateFields: withReads=%v control=%v", gotR, gotC)
	}
	fiSettle(withReads.tt)
	fiSettle(control.tt)
	if withReads.inst.GetFieldError("字段") != control.inst.GetFieldError("字段") || withReads.inst.GetFieldError("字段") != "字段错误" {
		t.Fatalf("错误快照不一致: withReads=%q control=%q",
			withReads.inst.GetFieldError("字段"), control.inst.GetFieldError("字段"))
	}
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("ValidateFields 后读取/未读取画面不一致")
	}
	_ = withReads.inst.GetFieldsValue()
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("校验后 GetFieldsValue 改变了画面")
	}

	// Submit 失败：两者回调/画面一致。
	withReads.inst.Submit()
	control.inst.Submit()
	fiSettle(withReads.tt)
	fiSettle(control.tt)
	if withReads.validateFailed != 1 || withReads.finishFailed != 1 || withReads.finish != 0 ||
		control.validateFailed != 1 || control.finishFailed != 1 || control.finish != 0 {
		t.Fatalf("失败 Submit 回调不一致: withReads=%d/%d/%d control=%d/%d/%d",
			withReads.validateFailed, withReads.finishFailed, withReads.finish,
			control.validateFailed, control.finishFailed, control.finish)
	}
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("失败 Submit 后读取/未读取画面不一致")
	}
	_ = withReads.inst.GetFieldsValue()
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("Submit 后 GetFieldsValue 改变了画面")
	}

	// 改为合法值恢复：画面一致；GetFieldValue 读到新值；Validate/Submit 结果一致。
	withReads.sig.Set("good")
	control.sig.Set("good")
	fiSettle(withReads.tt)
	fiSettle(control.tt)
	if got := withReads.inst.GetFieldValue("字段"); got != "good" {
		t.Fatalf("恢复后 GetFieldValue=%q, want good", got)
	}
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("恢复合法值后读取/未读取画面不一致")
	}
	if got := withReads.inst.ValidateFields(); got != nil {
		t.Fatalf("withReads ValidateFields()=%v, want nil", got)
	}
	if got := control.inst.ValidateFields(); got != nil {
		t.Fatalf("control ValidateFields()=%v, want nil", got)
	}
	withReads.inst.Submit()
	control.inst.Submit()
	if withReads.finish != 1 || control.finish != 1 ||
		withReads.finishFailed != 1 || control.finishFailed != 1 ||
		withReads.validateFailed != 1 || control.validateFailed != 1 {
		t.Fatalf("成功 Submit 回调不一致: withReads=%d/%d/%d control=%d/%d/%d",
			withReads.validateFailed, withReads.finishFailed, withReads.finish,
			control.validateFailed, control.finishFailed, control.finish)
	}
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("成功 Submit 后读取/未读取画面不一致")
	}
	_ = withReads.inst.GetFieldsValue()
	if !fiSamePixels(withReads.tt.Image(), control.tt.Image()) {
		t.Fatal("最终 GetFieldsValue 改变了画面")
	}
}

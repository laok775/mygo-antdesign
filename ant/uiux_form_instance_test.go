package ant_test

import (
	"image"
	"maps"
	"regexp"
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

// ---------- helpers (fi prefix: no collision with other audit test files) ----------

// fiMount 用统一的外层列容器挂载一个桌面 Form 并返回 Tester（调用方负责 Close）。
func fiMount(t *testing.T, height float32, fn func(), opts ...ant.FormOption) *ui.Tester {
	t.Helper()
	return ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ant.Form(fn, opts...)
		})
	}, 660, height)
}

// fiSettle 走一帧并等错误出现/消失的 100ms 动效（与 FormItem 说明文字的
// Enter/Exit 过渡一致）落稳。
func fiSettle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
}

type fiCallResult struct {
	value any
	panic any
}

// fiCall 在独立 goroutine 中执行 fn 并等待结果；超时即判为可重入死锁，panic
// 也转成测试失败而不是炸掉整个测试进程。
func fiCall(t *testing.T, what string, fn func() any) any {
	t.Helper()
	done := make(chan fiCallResult, 1)
	go func() {
		var r fiCallResult
		defer func() {
			r.panic = recover()
			done <- r
		}()
		r.value = fn()
	}()
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case r := <-done:
		if r.panic != nil {
			t.Fatalf("BUG: %s panicked: %v", what, r.panic)
		}
		return r.value
	case <-timer.C:
		t.Fatalf("BUG: %s did not return within 3s（重入自死锁）", what)
		return nil
	}
}

func fiStrings(t *testing.T, got any, what string) []string {
	t.Helper()
	out, ok := got.([]string)
	if !ok {
		t.Fatalf("%s 返回 %T, want []string", what, got)
	}
	return out
}

// fiSamePixels 比较两张渲染结果的像素（用于证明无控制器/FormController(nil)
// 的旧表单与普通 Form 逐像素一致）。
func fiSamePixels(a, b image.Image) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Bounds() != b.Bounds() {
		return false
	}
	bnd := a.Bounds()
	for y := bnd.Min.Y; y < bnd.Max.Y; y++ {
		for x := bnd.Min.X; x < bnd.Max.X; x++ {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb, ba := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb || aa != ba {
				return false
			}
		}
	}
	return true
}

// ---------- 基础：nil / 零值 / 未绑定安全 ----------

func TestFormInstanceUnboundAndNilSafety(t *testing.T) {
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
			if got := fiStrings(t, fiCall(t, "Unbound ValidateFields", func() any { return inst.ValidateFields() }), "ValidateFields"); got != nil {
				t.Fatalf("未绑定 ValidateFields()=%v, want nil", got)
			}
			if got, ok := fiCall(t, "Unbound ValidateField", func() any { return inst.ValidateField("任意") }).(string); !ok || got != "" {
				t.Fatalf("未绑定 ValidateField=(%q,%v), want 空串", got, ok)
			}
			if got, ok := fiCall(t, "Unbound GetFieldError", func() any { return inst.GetFieldError("任意") }).(string); !ok || got != "" {
				t.Fatalf("未绑定 GetFieldError=(%q,%v), want 空串", got, ok)
			}
			if got, ok := fiCall(t, "Unbound GetFieldsError", func() any { return inst.GetFieldsError() }).(map[string]string); !ok || got != nil {
				t.Fatalf("未绑定 GetFieldsError=(%v,%v), want nil", got, ok)
			}
			fiCall(t, "Unbound Submit", func() any { inst.Submit(); return nil })
			fiCall(t, "Unbound ResetFields", func() any { inst.ResetFields(); return nil })
		})
	}

	// FormController(nil) 不产生绑定，也不 panic：Form 仍按旧行为工作（无
	// 控制器方法可调用，实时校验在 touched 后照常出现）。
	sig := ui.NewSignal("x")
	tt := fiMount(t, 220, func() {
		ant.FormItem("旧字段", func() {
			ant.TextInput(sig, ant.Placeholder("旧字段输入"))
		}, ant.FormItemRequired(), ant.FormItemValue(sig.Get), ant.FormItemHelp("旧字段帮助"))
	}, ant.FormController(nil))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("此项为必填项") {
		t.Fatal("FormController(nil) 不应让未触碰字段显示错误")
	}
	sig.Set("")
	fiSettle(tt)
	if !tt.HasText("此项为必填项") {
		t.Fatal("FormController(nil) 后旧 onChange 实时校验应仍生效")
	}
}

// ---------- ValidateFields：全字段、不短路、无视 touched、写回 UI / 无障碍 ----------

func TestFormInstanceValidateFieldsAllFailuresAndWritesUI(t *testing.T) {
	inst := ant.NewFormInstance()
	name := ui.NewSignal("")
	email := ui.NewSignal("bad")
	end := ui.NewSignal("2026-10-01")
	emailRe := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 440, func() {
		ant.FormItem("用户名", func() {
			ant.TextInput(name, ant.Placeholder("请输入用户名"))
		}, ant.FormItemRequired(), ant.FormItemValue(name.Get), ant.FormItemHelp("用户名帮助"))
		ant.FormItem("邮箱", func() {
			ant.TextInput(email, ant.Placeholder("name@example.com"))
		}, ant.FormItemValue(email.Get),
			ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}),
			ant.FormItemHelp("邮箱帮助"))
		ant.FormItem("结束日期", func() {
			ant.TextInput(end, ant.Placeholder("yyyy-mm-dd"))
		}, ant.FormItemValue(end.Get), ant.FormItemDepends(
			map[string]func() string{"start": func() string { return "2026-11-01" }},
			func(cur string, deps map[string]string) string {
				if deps["start"] > cur {
					return "结束日期不能早于开始日期"
				}
				return ""
			}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.UseScreenReader()
	tt.Frame()

	want := []string{"此项为必填项", "邮箱格式不正确", "结束日期不能早于开始日期"}
	if got := inst.ValidateFields(); !slices.Equal(got, want) {
		t.Fatalf("ValidateFields()=%v, want %v", got, want)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("ValidateFields 不应调用提交/失败回调: finish=%d failed=%d validated=%d", finish, finishFailed, validateFailed)
	}
	// 未做任何值变化（touched 全为 false）也必须写回错误并显示在 UI/无障碍。
	fiSettle(tt)
	wantMap := map[string]string{
		"用户名":  "此项为必填项",
		"邮箱":   "邮箱格式不正确",
		"结束日期": "结束日期不能早于开始日期",
	}
	for label, msg := range wantMap {
		if !tt.HasText(msg) {
			t.Errorf("字段 %s 的错误文案 %q 未显示", label, msg)
		}
		if n := fxTextCount(tt, msg); n != 1 {
			t.Errorf("错误文案 %q 渲染 %d 次, want 1", msg, n)
		}
		fa := fxField(t, tt, label)
		if !fa.Invalid {
			t.Errorf("字段 %s 校验失败后应带 Invalid", label)
		}
		if !strings.Contains(fa.Description, msg) {
			t.Errorf("字段 %s 的 Description=%q 未关联错误 %q", label, fa.Description, msg)
		}
	}
	alerts := strings.Join(tt.Alerts(), "|")
	for _, msg := range want {
		if !strings.Contains(alerts, msg) {
			t.Errorf("错误 %q 未作为 live region 播报: Alerts=%q", msg, alerts)
		}
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, wantMap) {
		t.Fatalf("GetFieldsError()=%v, want %v", errs, wantMap)
	}
	for label, msg := range wantMap {
		if got := inst.GetFieldError(label); got != msg {
			t.Errorf("GetFieldError(%q)=%q, want %q", label, got, msg)
		}
	}

	// 修正所有值后 ValidateFields 通过：写回清错，UI/无障碍恢复。
	name.Set("张三")
	email.Set("zhang@example.com")
	end.Set("2026-12-01")
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("修正后 ValidateFields()=%v, want nil", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"用户名": "", "邮箱": "", "结束日期": ""}) {
		t.Fatalf("通过后 GetFieldsError()=%v, want 全空", errs)
	}
	fiSettle(tt)
	for _, msg := range want {
		if tt.HasText(msg) {
			t.Errorf("通过后错误文案 %q 不应仍显示", msg)
		}
	}
	for _, label := range []string{"用户名", "邮箱", "结束日期"} {
		if fa := fxField(t, tt, label); fa.Invalid {
			t.Errorf("通过后字段 %s 仍带 Invalid", label)
		}
	}
}

// ---------- 规则顺序、trim 语义与 Message 覆盖 ----------

func TestFormInstanceRulesTrimAndOrder(t *testing.T) {
	inst := ant.NewFormInstance()
	emailRe := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	aOnly := regexp.MustCompile(`^a+$`)
	tt := fiMount(t, 900, func() {
		ant.FormItem("必填优先", func() {}, ant.FormItemRequired(),
			ant.FormItemValue(func() string { return "   " }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填文案"}))
		ant.FormItem("规则必填", func() {}, ant.FormItemValue(func() string { return "  " }),
			ant.FormItemRules(ant.FormRule{Required: true}))
		ant.FormItem("规则顺序", func() {}, ant.FormItemValue(func() string { return "ab" }),
			ant.FormItemRules(
				ant.FormRule{MinLen: 3, Message: "至少三字"},
				ant.FormRule{Pattern: emailRe, Message: "格式错误"}))
		ant.FormItem("最短长度", func() {}, ant.FormItemValue(func() string { return "  ab  " }),
			ant.FormItemRules(ant.FormRule{MinLen: 3}))
		ant.FormItem("最长长度", func() {}, ant.FormItemValue(func() string { return "  abcd  " }),
			ant.FormItemRules(ant.FormRule{MaxLen: 3}))
		ant.FormItem("正则默认", func() {}, ant.FormItemValue(func() string { return "bad" }),
			ant.FormItemRules(ant.FormRule{Pattern: aOnly}))
		ant.FormItem("正则自定义", func() {}, ant.FormItemValue(func() string { return "bad" }),
			ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}))
		ant.FormItem("校验trim", func() {}, ant.FormItemValue(func() string { return "  abc  " }),
			ant.FormItemRules(ant.FormRule{Check: func(v string) bool { return v == "abc" }}))
		ant.FormItem("规则先于依赖", func() {}, ant.FormItemValue(func() string { return "x" }),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "规则先报"}),
			ant.FormItemDepends(
				map[string]func() string{"a": func() string { return "b" }},
				func(string, map[string]string) string { return "依赖后报" }))
		ant.FormItem("依赖文案", func() {}, ant.FormItemValue(func() string { return "x" }),
			ant.FormItemDepends(
				map[string]func() string{"a": func() string { return "y" }},
				func(_ string, deps map[string]string) string {
					if deps["a"] == "y" {
						return "依赖失败"
					}
					return ""
				}))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	wantFailed := []string{
		"此项为必填项", // 必填优先：FormItemRequired 先于 Rules（即使 Rules.Required 带 Message）
		"此项为必填项", // 规则必填：FormRule.Required 对 trim 后的空串失败，默认文案
		"至少三字",   // 规则顺序：MinLen 先于 Pattern
		"至少 3 个字符",
		"最多 3 个字符",
		"格式不正确",
		"邮箱格式不正确",
		// 校验trim 通过
		"规则先报", // Rules 先于 Depends
		"依赖失败",
	}
	if got := inst.ValidateFields(); !slices.Equal(got, wantFailed) {
		t.Fatalf("ValidateFields()=%v, want %v", got, wantFailed)
	}
	want := map[string]string{
		"必填优先":   "此项为必填项",
		"规则必填":   "此项为必填项",
		"规则顺序":   "至少三字",
		"最短长度":   "至少 3 个字符",
		"最长长度":   "最多 3 个字符",
		"正则默认":   "格式不正确",
		"正则自定义":  "邮箱格式不正确",
		"校验trim": "",
		"规则先于依赖": "规则先报",
		"依赖文案":   "依赖失败",
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, want) {
		t.Fatalf("GetFieldsError()=%v, want %v", errs, want)
	}
}

// ---------- Submit 成功：清错 + 只调 FormOnFinish 一次 ----------

func TestFormInstanceSubmitSuccessClearsAndCallsFinishOnce(t *testing.T) {
	inst := ant.NewFormInstance()
	nameVal, emailVal := "", "bad"
	emailRe := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	var order []string
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 340, func() {
		ant.FormItem("姓名", func() {
			ant.TextInput(ui.NewSignal(nameVal), ant.Placeholder("姓名"))
		}, ant.FormItemRequired(), ant.FormItemValue(func() string { return nameVal }), ant.FormItemHelp("姓名帮助"))
		ant.FormItem("邮箱", func() {
			ant.TextInput(ui.NewSignal(emailVal), ant.Placeholder("邮箱"))
		}, ant.FormItemValue(func() string { return emailVal }),
			ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "邮箱格式不正确"}),
			ant.FormItemHelp("邮箱帮助"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++; order = append(order, "finish") }),
		ant.FormOnFinishFailed(func() { finishFailed++; order = append(order, "failed") }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++; order = append(order, "validate") }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项", "邮箱格式不正确"}) {
		t.Fatalf("ValidateFields()=%v", got)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("ValidateFields 不应调用回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}
	fiSettle(tt)
	if !tt.HasText("此项为必填项") || !tt.HasText("邮箱格式不正确") {
		t.Fatal("ValidateFields 失败后应显示两处错误")
	}
	// 直接改闭包变量（不触发信号/touched）：界面仍显示上次规则错误快照。
	nameVal, emailVal = "张三", "zhang@example.com"
	tt.Frame()
	if !tt.HasText("此项为必填项") || !tt.HasText("邮箱格式不正确") {
		t.Fatal("仅改应用值未校验时，未触碰字段仍应显示上次规则错误")
	}
	if inst.GetFieldError("姓名") != "此项为必填项" {
		t.Fatal("仅改应用值未校验时应保留上次规则错误快照")
	}

	inst.Submit()
	if finish != 1 || finishFailed != 0 || validateFailed != 0 || !slices.Equal(order, []string{"finish"}) {
		t.Fatalf("成功 Submit: finish=%d failed=%d validated=%d order=%v, want 1/0/0 [finish]",
			finish, finishFailed, validateFailed, order)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"姓名": "", "邮箱": ""}) {
		t.Fatalf("成功 Submit 后 GetFieldsError()=%v, want 全空", errs)
	}
	if inst.GetFieldError("姓名") != "" || inst.GetFieldError("邮箱") != "" {
		t.Fatal("成功 Submit 后 GetFieldError 应为空")
	}
	fiSettle(tt)
	if tt.HasText("此项为必填项") || tt.HasText("邮箱格式不正确") {
		t.Fatal("成功 Submit 后应清掉错误显示")
	}
	for _, label := range []string{"姓名", "邮箱"} {
		if fa := fxField(t, tt, label); fa.Invalid {
			t.Errorf("成功 Submit 后字段 %s 仍带 Invalid", label)
		}
	}
	if fa := fxField(t, tt, "姓名"); !strings.Contains(fa.Description, "姓名帮助") {
		t.Errorf("清错后 Description 应回到帮助: %q", fa.Description)
	}
	inst.Submit()
	if finish != 2 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("再次成功 Submit 应再调 FormOnFinish 一次: %d/%d/%d", finish, finishFailed, validateFailed)
	}
}

// ---------- Submit 失败：回调顺序、各一次、错误副本 ----------

func TestFormInstanceSubmitFailureCallbackOrderAndOnce(t *testing.T) {
	inst := ant.NewFormInstance()
	var order []string
	var gotErrors []string
	var finish, finishFailed, validateFailed int
	okOnly := regexp.MustCompile(`^ok$`)
	tt := fiMount(t, 320, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemRequired(), ant.FormItemValue(func() string { return "" }), ant.FormItemHelp("甲帮助"))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValue(func() string { return "x" }),
			ant.FormItemRules(ant.FormRule{Pattern: okOnly, Message: "乙格式不对"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++; order = append(order, "finish") }),
		ant.FormOnFinishFailed(func() { finishFailed++; order = append(order, "failed") }),
		ant.FormOnValidateFailed(func(errs []string) {
			validateFailed++
			order = append(order, "validate")
			gotErrors = append([]string(nil), errs...)
			for i := range errs {
				errs[i] = "篡改"
			}
		}))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	inst.Submit()
	wantOrder := []string{"validate", "failed"}
	if !slices.Equal(order, wantOrder) || finish != 0 || validateFailed != 1 || finishFailed != 1 {
		t.Fatalf("失败 Submit: order=%v finish=%d validated=%d failed=%d, want %v/0/1/1",
			order, finish, validateFailed, finishFailed, wantOrder)
	}
	if !slices.Equal(gotErrors, []string{"此项为必填项", "乙格式不对"}) {
		t.Fatalf("OnValidateFailed 收到 %v, want 按字段顺序的失败文案", gotErrors)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"甲": "此项为必填项", "乙": "乙格式不对"}) {
		t.Fatalf("失败 Submit 后 GetFieldsError()=%v", errs)
	}
	fiSettle(tt)
	for label, msg := range map[string]string{"甲": "此项为必填项", "乙": "乙格式不对"} {
		if fxTextCount(tt, msg) != 1 {
			t.Errorf("错误 %q 渲染次数 != 1", msg)
		}
		if fa := fxField(t, tt, label); !fa.Invalid || !strings.Contains(fa.Description, msg) {
			t.Errorf("字段 %s 失败后 Invalid/Description 未更新: %+v", label, fa)
		}
	}
	// ValidateFields 只校验不调回调。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项", "乙格式不对"}) {
		t.Fatalf("失败后 ValidateFields()=%v", got)
	}
	if finish != 0 || validateFailed != 1 || finishFailed != 1 {
		t.Fatalf("ValidateFields 不应调用回调: finish=%d validated=%d failed=%d", finish, validateFailed, finishFailed)
	}
	// 再提交一次：每个失败回调再各一次。
	inst.Submit()
	if finish != 0 || validateFailed != 2 || finishFailed != 2 || len(order) != 4 {
		t.Fatalf("再次失败 Submit: finish=%d validated=%d failed=%d order=%v", finish, validateFailed, finishFailed, order)
	}
}

// ---------- ValidateField：只校验并写回目标字段 ----------

func TestFormInstanceValidateFieldSingle(t *testing.T) {
	inst := ant.NewFormInstance()
	aVal, bVal := "", "x"
	var cValueCalls, finish, finishFailed, validateFailed int
	okOnly := regexp.MustCompile(`^ok$`)
	tt := fiMount(t, 340, func() {
		ant.FormItem("甲", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
		}, ant.FormItemRequired(), ant.FormItemValue(func() string { return aVal }), ant.FormItemHelp("甲帮助"))
		ant.FormItem("乙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
		}, ant.FormItemValue(func() string { return bVal }),
			ant.FormItemRules(ant.FormRule{Pattern: okOnly, Message: "乙格式不对"}), ant.FormItemHelp("乙帮助"))
		ant.FormItem("丙", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("丙输入"))
		}, ant.FormItemValue(func() string { cValueCalls++; return "任意" }), ant.FormItemHelp("丙帮助"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	cBase := cValueCalls

	if inst.GetFieldError("乙") != "" {
		t.Fatal("未校验前 GetFieldError 应为空")
	}
	if got := inst.ValidateField("乙"); got != "乙格式不对" {
		t.Fatalf("ValidateField(乙)=%q, want 乙格式不对", got)
	}
	if got := inst.GetFieldError("乙"); got != "乙格式不对" {
		t.Fatalf("ValidateField 后 GetFieldError(乙)=%q", got)
	}
	if got := inst.GetFieldError("甲"); got != "" {
		t.Fatalf("ValidateField(乙) 不应校验甲: %q", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"甲": "", "乙": "乙格式不对", "丙": ""}) {
		t.Fatalf("GetFieldsError()=%v", errs)
	}
	if cValueCalls != cBase {
		t.Fatalf("无规则字段丙不应被控制器调用 Value: calls=%d want=%d", cValueCalls, cBase)
	}
	fiSettle(tt)
	if !tt.HasText("乙格式不对") || tt.HasText("此项为必填项") {
		t.Fatal("ValidateField(乙) 应只显示乙的错误")
	}
	if fa := fxField(t, tt, "乙"); !fa.Invalid {
		t.Fatal("乙校验失败后应 Invalid")
	}
	if fa := fxField(t, tt, "甲"); fa.Invalid {
		t.Fatal("甲未被校验不应 Invalid")
	}
	// 未知 label / 不存在字段：安全返回 ""，不改任何状态。
	if got := inst.ValidateField("不存在"); got != "" {
		t.Fatalf("ValidateField(不存在)=%q, want 空串", got)
	}
	// 校验甲：乙的既有错误保持。
	if got := inst.ValidateField("甲"); got != "此项为必填项" {
		t.Fatalf("ValidateField(甲)=%q", got)
	}
	if got := inst.GetFieldError("乙"); got != "乙格式不对" {
		t.Fatalf("ValidateField(甲) 不应清除乙的错误: %q", got)
	}
	if got := inst.ValidateField("乙"); got != "乙格式不对" {
		t.Fatalf("ValidateField(乙) 应保留其错误: %q", got)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatal("ValidateField 不应调用提交/失败回调")
	}
	// 修正乙后单项校验通过：只清乙，甲保持。
	bVal = "ok"
	if got := inst.ValidateField("乙"); got != "" {
		t.Fatalf("修正后 ValidateField(乙)=%q, want 空串", got)
	}
	if got := inst.GetFieldError("甲"); got != "此项为必填项" {
		t.Fatalf("ValidateField(乙) 通过不应影响甲: %q", got)
	}
	fiSettle(tt)
	if tt.HasText("乙格式不对") {
		t.Fatal("乙校验通过后错误应消失")
	}
	if !tt.HasText("此项为必填项") {
		t.Fatal("甲的错误应保留")
	}
	if fa := fxField(t, tt, "乙"); fa.Invalid {
		t.Fatal("乙通过后 Invalid 应清除")
	}
	if fa := fxField(t, tt, "甲"); !fa.Invalid {
		t.Fatal("甲仍应 Invalid")
	}
	if cValueCalls != cBase {
		t.Fatalf("丙从未被校验，Value 不应被控制器调用: %d want=%d", cValueCalls, cBase)
	}
	// 无规则字段单项校验返回 "" 且不写错误。
	if got := inst.ValidateField("丙"); got != "" {
		t.Fatalf("ValidateField(丙)=%q, want 空串", got)
	}
	if errs := inst.GetFieldsError(); errs["丙"] != "" {
		t.Fatalf("无规则字段丙不应产生错误: %v", errs)
	}
}

// ---------- GetFieldError / GetFieldsError：快照、副本、静态错误不计入 ----------

func TestFormInstanceGetFieldErrorAndGetFieldsError(t *testing.T) {
	inst := ant.NewFormInstance()
	tt := fiMount(t, 320, func() {
		ant.FormItem("必填", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("必填"))
		}, ant.FormItemRequired(), ant.FormItemValue(func() string { return "" }), ant.FormItemHelp("必填帮助"))
		ant.FormItem("静态", func() {
			ant.TextInput(ui.NewSignal("x"), ant.Placeholder("静态"))
		}, ant.FormItemErrorText("静态错误"), ant.FormItemValue(func() string { return "x" }))
		ant.FormItem("无值", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("无值"))
		}, ant.FormItemRequired())
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"必填": "", "静态": "", "无值": ""}) {
		t.Fatalf("未校验 GetFieldsError()=%v, want 所有活动注册字段全空", errs)
	}
	for _, label := range []string{"必填", "静态", "无值", "不存在"} {
		if got := inst.GetFieldError(label); got != "" {
			t.Errorf("未校验 GetFieldError(%q)=%q, want 空串", label, got)
		}
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项"}) {
		t.Fatalf("ValidateFields()=%v, want [此项为必填项]（静态/无值不计入）", got)
	}
	want := map[string]string{"必填": "此项为必填项", "静态": "", "无值": ""}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, want) {
		t.Fatalf("GetFieldsError()=%v, want %v", errs, want)
	}
	if got := inst.GetFieldError("必填"); got != "此项为必填项" {
		t.Errorf("GetFieldError(必填)=%q", got)
	}
	if got := inst.GetFieldError("静态"); got != "" {
		t.Errorf("静态 FormItemErrorText 不应计入 GetFieldError: %q", got)
	}
	if got := inst.GetFieldError("无值"); got != "" {
		t.Errorf("无值字段 GetFieldError=%q, want 空串", got)
	}
	if got := inst.GetFieldError("不存在"); got != "" {
		t.Errorf("未知 label GetFieldError=%q, want 空串", got)
	}
	// 修改返回 map 不影响控制器状态（副本）。
	errs := inst.GetFieldsError()
	errs["必填"] = "篡改"
	delete(errs, "静态")
	errs["新增"] = "x"
	if again := inst.GetFieldsError(); !maps.Equal(again, want) {
		t.Fatalf("修改 GetFieldsError 返回值影响了控制器状态: %v", again)
	}
	fiSettle(tt)
	if !tt.HasText("此项为必填项") || !tt.HasText("静态错误") {
		t.Fatal("ValidateFields 后必填错误与静态错误都应显示")
	}
}

// ---------- ResetFields：清规则错误/静音显示、保留信号值与静态错误 ----------

func TestFormInstanceResetFieldsKeepsSignalsAndStaticError(t *testing.T) {
	inst := ant.NewFormInstance()
	name := ui.NewSignal("x")
	staticVal := ui.NewSignal("")
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 340, func() {
		ant.FormItem("名称", func() {
			ant.TextInput(name, ant.Placeholder("请输入名称"))
		}, ant.FormItemRequired(), ant.FormItemValue(name.Get), ant.FormItemHelp("名称帮助"))
		ant.FormItem("静态", func() {
			ant.TextInput(staticVal, ant.Placeholder("静态输入"))
		}, ant.FormItemErrorText("静态错误"), ant.FormItemValue(staticVal.Get),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "静态规则必填"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 让名称进入 touched（首次值变化：x→空）→ onChange 实时必填错误出现。
	name.Set("")
	fiSettle(tt)
	if !tt.HasText("此项为必填项") {
		t.Fatal("touched 后清空应显示必填错误")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项", "静态规则必填"}) {
		t.Fatalf("ValidateFields()=%v", got)
	}
	fiSettle(tt)
	if !tt.HasText("此项为必填项") || !tt.HasText("静态错误") {
		t.Fatal("校验失败后名称错误与静态错误都应显示")
	}
	if tt.HasText("静态规则必填") {
		t.Fatal("静态 FormItemErrorText 应优先于规则错误文案显示")
	}
	if got := inst.GetFieldError("静态"); got != "静态规则必填" {
		t.Fatalf("静态字段规则快照=%q, want 静态规则必填（静态错误不计入规则快照但要按规则求值）", got)
	}

	inst.ResetFields()
	if name.Peek() != "" {
		t.Fatalf("ResetFields 不应重置应用信号值: name=%q", name.Peek())
	}
	if staticVal.Peek() != "" {
		t.Fatalf("ResetFields 不应重置应用信号值: staticVal=%q", staticVal.Peek())
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"名称": "", "静态": ""}) {
		t.Fatalf("ResetFields 后 GetFieldsError()=%v, want 全空", errs)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatal("ResetFields 不应调用提交/失败回调")
	}
	fiSettle(tt)
	if tt.HasText("此项为必填项") {
		t.Fatal("ResetFields 后已 touched 字段的实时规则错误应清掉（回到未触碰显示）")
	}
	if !tt.HasText("静态错误") {
		t.Fatal("ResetFields 不应清除静态 FormItemErrorText")
	}
	if fa := fxField(t, tt, "静态"); !fa.Invalid {
		t.Fatal("静态错误字段应仍 Invalid")
	}
	if fa := fxField(t, tt, "名称"); fa.Invalid {
		t.Fatal("ResetFields 后名称应不再 Invalid")
	}
	if fa := fxField(t, tt, "名称"); !strings.Contains(fa.Description, "名称帮助") {
		t.Errorf("ResetFields 后 Description 应回到帮助: %q", fa.Description)
	}

	// 下一次值变化恢复 onChange 实时校验。
	name.Set("abc")
	fiSettle(tt)
	if tt.HasText("此项为必填项") {
		t.Fatal("Reset 后填入合法值不应显示错误")
	}
	name.Set("")
	fiSettle(tt)
	if !tt.HasText("此项为必填项") {
		t.Fatal("Reset 后再次值变化应恢复 onChange 实时校验")
	}
	if fa := fxField(t, tt, "名称"); !fa.Invalid {
		t.Fatal("Reset 后再次实时校验失败应重新 Invalid")
	}
	// 下一次显式校验重新读取 Value 计算。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项", "静态规则必填"}) {
		t.Fatalf("Reset 后 ValidateFields()=%v", got)
	}
	if got := inst.GetFieldError("静态"); got != "静态规则必填" {
		t.Fatalf("Reset 后重新校验的静态字段规则快照=%q", got)
	}
	fiSettle(tt)
	if !tt.HasText("此项为必填项") || !tt.HasText("静态错误") || tt.HasText("静态规则必填") {
		t.Fatal("重新校验后名称错误与静态错误应显示、规则文案仍被静态覆盖")
	}
}

// ---------- 静态 FormItemErrorText：优先级最高、不计入失败、不拦截提交 ----------

func TestFormInstanceStaticErrorPriorityAndNonBlocking(t *testing.T) {
	inst := ant.NewFormInstance()
	mail := ui.NewSignal("bad")
	emailRe := regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	var finish, finishFailed, validateFailed int
	tt := fiMount(t, 280, func() {
		ant.FormItem("邮箱", func() {
			ant.TextInput(mail, ant.Placeholder("name@example.com"))
		}, ant.FormItemErrorText("邮箱格式不正确"), ant.FormItemValue(mail.Get),
			ant.FormItemRules(ant.FormRule{Pattern: emailRe, Message: "规则邮箱错误"}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.UseScreenReader()
	tt.Frame()
	if !tt.HasText("邮箱格式不正确") {
		t.Fatal("静态错误应立即可见")
	}
	if tt.HasText("规则邮箱错误") {
		t.Fatal("静态错误存在时规则文案不应显示")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"规则邮箱错误"}) {
		t.Fatalf("ValidateFields()=%v, want [规则邮箱错误]（静态错误不替代规则求值）", got)
	}
	if got := inst.GetFieldError("邮箱"); got != "规则邮箱错误" {
		t.Fatalf("GetFieldError(邮箱)=%q, want 规则邮箱错误", got)
	}
	fiSettle(tt)
	if !tt.HasText("邮箱格式不正确") || tt.HasText("规则邮箱错误") {
		t.Fatal("规则失败后界面仍应只显示静态错误（优先级最高）")
	}
	if fa := fxField(t, tt, "邮箱"); !fa.Invalid || !strings.Contains(fa.Description, "邮箱格式不正确") {
		t.Errorf("静态错误字段的 Invalid/Description 不正确: %+v", fa)
	}

	// 改成合法值 → 规则通过，但静态错误仍在；Submit 不应被静态错误拦截。
	mail.Set("ok@example.com")
	fiSettle(tt)
	if !tt.HasText("邮箱格式不正确") {
		t.Fatal("静态错误不应随值变化消失")
	}
	inst.Submit()
	if finish != 1 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("静态错误不应拦截提交: finish=%d failed=%d validated=%d", finish, finishFailed, validateFailed)
	}
	if got := inst.GetFieldError("邮箱"); got != "" {
		t.Fatalf("规则通过后 GetFieldError(邮箱)=%q, want 空串", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"邮箱": ""}) {
		t.Fatalf("成功 Submit 后 GetFieldsError()=%v", errs)
	}
	fiSettle(tt)
	if !tt.HasText("邮箱格式不正确") {
		t.Fatal("成功 Submit / Reset 不应清除静态 FormItemErrorText")
	}
	if fa := fxField(t, tt, "邮箱"); !fa.Invalid {
		t.Fatal("静态错误字段在成功提交后仍应 Invalid")
	}
}

// ---------- Value 每次重新调用、可读多个信号、不缓存 ----------

func TestFormInstanceValueFreshMultipleSignals(t *testing.T) {
	inst := ant.NewFormInstance()
	first, second := ui.NewSignal("a"), ui.NewSignal("b")
	var valueCalls int
	abRe := regexp.MustCompile(`^a-b$`)
	tt := fiMount(t, 240, func() {
		ant.FormItem("组合", func() {
			ant.TextInput(first, ant.Placeholder("组合"))
		}, ant.FormItemValue(func() string {
			valueCalls++
			return first.Get() + "-" + second.Get()
		}), ant.FormItemRules(ant.FormRule{Pattern: abRe, Message: "组合不匹配"}), ant.FormItemHelp("组合帮助"))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	base := valueCalls
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("初始 a-b 应通过: %v", got)
	}
	if valueCalls != base+1 {
		t.Fatalf("ValidateFields 应重新调用 Value 一次: calls=%d base=%d", valueCalls, base)
	}
	// 不缓存：连续再校验一次仍重新调用 Value。
	beforeSecond := valueCalls
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("连续第二次 ValidateFields 应通过: %v", got)
	}
	if valueCalls != beforeSecond+1 {
		t.Fatalf("连续第二次 ValidateFields 应重新调用 Value 一次: calls=%d want=%d", valueCalls, beforeSecond+1)
	}

	// 修改第二个信号：Value 同时读取两个信号，实时校验据此刷新。
	second.Set("c")
	fiSettle(tt)
	if !tt.HasText("组合不匹配") {
		t.Fatal("Value 读取的第二个信号变化后 onChange 实时校验应显示错误")
	}
	if got := inst.GetFieldError("组合"); got != "" {
		t.Fatalf("仅改值未校验时旧规则快照应仍为空: %q", got)
	}
	beforeValidate := valueCalls
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"组合不匹配"}) {
		t.Fatalf("第二信号变化后 ValidateFields()=%v", got)
	}
	if valueCalls <= beforeValidate {
		t.Fatalf("第二信号变化后 ValidateFields 应重新调用 Value: calls=%d before=%d", valueCalls, beforeValidate)
	}

	second.Set("b")
	fiSettle(tt)
	if tt.HasText("组合不匹配") {
		t.Fatal("值改回合法后实时校验应隐藏错误")
	}
	if got := inst.GetFieldError("组合"); got != "组合不匹配" {
		t.Fatalf("仅改值未校验时规则快照应保留旧错误: %q", got)
	}
	beforeValidate = valueCalls
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("改回合法后 ValidateFields()=%v, want nil", got)
	}
	if valueCalls <= beforeValidate {
		t.Fatalf("改回合法后 ValidateFields 应重新调用 Value: calls=%d before=%d", valueCalls, beforeValidate)
	}
	if got := inst.GetFieldError("组合"); got != "" {
		t.Fatalf("通过后 GetFieldError 应为空: %q", got)
	}
	fiSettle(tt)
	if tt.HasText("组合不匹配") {
		t.Fatal("通过后不应显示错误")
	}
}

// ---------- 无 FormItemValue / 无规则 / 空 Form 提交 ----------

func TestFormInstanceNoValueAndNoRulesSubmit(t *testing.T) {
	t.Run("EmptyForm", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var finish, finishFailed, validateFailed int
		tt := fiMount(t, 200, func() {},
			ant.FormController(inst),
			ant.FormOnFinish(func() { finish++ }),
			ant.FormOnFinishFailed(func() { finishFailed++ }),
			ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
		defer tt.Close()
		tt.Frame()
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("空 Form ValidateFields()=%v, want nil", got)
		}
		if errs := inst.GetFieldsError(); errs == nil || len(errs) != 0 {
			t.Fatalf("空 Form GetFieldsError()=%v, want 非 nil 空 map", errs)
		}
		if got := inst.ValidateField("任意"); got != "" {
			t.Fatalf("空 Form ValidateField=%q, want 空串", got)
		}
		if got := inst.GetFieldError("任意"); got != "" {
			t.Fatalf("空 Form GetFieldError=%q, want 空串", got)
		}
		inst.ResetFields()
		inst.Submit()
		if finish != 1 || finishFailed != 0 || validateFailed != 0 {
			t.Fatalf("空 Form Submit: finish=%d failed=%d validated=%d, want 1/0/0", finish, finishFailed, validateFailed)
		}
		inst.Submit()
		if finish != 2 || finishFailed != 0 || validateFailed != 0 {
			t.Fatalf("空 Form 第二次 Submit: finish=%d failed=%d validated=%d", finish, finishFailed, validateFailed)
		}
	})

	t.Run("FieldsWithoutChecks", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var valueCalls, finish, finishFailed, validateFailed int
		tt := fiMount(t, 400, func() {
			ant.FormItem("只星号", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("只星号"))
			}, ant.FormItemRequired())
			ant.FormItem("有值无规则", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("有值无规则"))
			}, ant.FormItemValue(func() string { valueCalls++; return "x" }))
			ant.FormItem("无值有规则", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("无值有规则"))
			}, ant.FormItemRequired(), ant.FormItemRules(ant.FormRule{Required: true, Message: "不应执行"}))
		}, ant.FormController(inst),
			ant.FormOnFinish(func() { finish++ }),
			ant.FormOnFinishFailed(func() { finishFailed++ }),
			ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		valueBase := valueCalls
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("无任何可校验规则时 ValidateFields()=%v, want nil", got)
		}
		if valueCalls != valueBase {
			t.Fatalf("无可校验规则时不应被控制器调用 Value: calls=%d want=%d", valueCalls, valueBase)
		}
		want := map[string]string{"只星号": "", "有值无规则": "", "无值有规则": ""}
		if errs := inst.GetFieldsError(); !maps.Equal(errs, want) {
			t.Fatalf("GetFieldsError()=%v, want %v", errs, want)
		}
		if got := inst.ValidateField("无值有规则"); got != "" {
			t.Fatalf("无 FormItemValue 的字段 ValidateField=%q, want 空串（Rules 不执行）", got)
		}
		inst.Submit()
		if finish != 1 || finishFailed != 0 || validateFailed != 0 {
			t.Fatalf("无规则 Form Submit: finish=%d failed=%d validated=%d, want 1/0/0", finish, finishFailed, validateFailed)
		}
		fiSettle(tt)
		if tt.HasText("不应执行") || tt.HasText("此项为必填项") {
			t.Fatal("无 FormItemValue 的字段不应显示规则/必填错误")
		}
		if valueCalls != valueBase {
			t.Fatalf("无规则字段的 Value 不应被控制器调用: calls=%d want=%d", valueCalls, valueBase)
		}
	})
}

// ---------- 无控制器 / FormController(nil)：旧像素与旧行为不变 ----------

func TestFormInstanceLegacyWithoutController(t *testing.T) {
	build := func(opts ...ant.FormOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(560)).Children(func() {
				ant.Form(func() {
					ant.FormItem("用户名", func() {
						ant.TextInput(sig, ant.Placeholder("请输入用户名"))
					}, ant.FormItemRequired(), ant.FormItemValue(sig.Get), ant.FormItemHelp("4-16 个字符"))
				}, opts...)
			})
		}, 620, 220)
		return tt, sig
	}
	plain, plainSig := build()
	defer plain.Close()
	nilCtrl, nilSig := build(ant.FormController(nil))
	defer nilCtrl.Close()
	bound, boundSig := build(ant.FormController(ant.NewFormInstance()))
	defer bound.Close()
	plain.SetLocale("zh-Hans")
	nilCtrl.SetLocale("zh-Hans")
	bound.SetLocale("zh-Hans")
	plain.Frame()
	nilCtrl.Frame()
	bound.Frame()
	for name, tt := range map[string]*ui.Tester{"nil-controller": nilCtrl, "bound-unused": bound} {
		if !fiSamePixels(plain.Image(), tt.Image()) {
			t.Fatalf("%s 改变了旧 Form 的像素", name)
		}
	}
	for name, tt := range map[string]*ui.Tester{"plain": plain, "nil-controller": nilCtrl, "bound-unused": bound} {
		if tt.HasText("此项为必填项") {
			t.Fatalf("%s: 未触碰的空字段不应显示必填错误", name)
		}
		if !tt.HasText("4-16 个字符") {
			t.Fatalf("%s: 未触碰时应显示帮助文案", name)
		}
	}
	// 三方都把值清空（首次值变化 → touched → 实时必填错误）；像素保持一致。
	plainSig.Set("")
	nilSig.Set("")
	boundSig.Set("")
	fiSettle(plain)
	fiSettle(nilCtrl)
	fiSettle(bound)
	for name, tt := range map[string]*ui.Tester{"plain": plain, "nil-controller": nilCtrl, "bound-unused": bound} {
		if !tt.HasText("此项为必填项") {
			t.Fatalf("%s: touched 后清空应显示必填错误", name)
		}
		if fa := fxField(t, tt, "用户名"); !fa.Invalid {
			t.Fatalf("%s: touched 后清空应 Invalid", name)
		}
	}
	for name, tt := range map[string]*ui.Tester{"nil-controller": nilCtrl, "bound-unused": bound} {
		if !fiSamePixels(plain.Image(), tt.Image()) {
			t.Fatalf("%s 与旧 Form 的实时校验像素不一致", name)
		}
	}
	// 修正后三方都恢复。
	plainSig.Set("abc")
	nilSig.Set("abc")
	boundSig.Set("abc")
	fiSettle(plain)
	fiSettle(nilCtrl)
	fiSettle(bound)
	for name, tt := range map[string]*ui.Tester{"plain": plain, "nil-controller": nilCtrl, "bound-unused": bound} {
		if !tt.HasText("4-16 个字符") {
			t.Fatalf("%s: 修正后帮助文案应回来", name)
		}
	}
	for name, tt := range map[string]*ui.Tester{"nil-controller": nilCtrl, "bound-unused": bound} {
		if !fiSamePixels(plain.Image(), tt.Image()) {
			t.Fatalf("%s 与旧 Form 修正后的像素不一致", name)
		}
	}
}

// ---------- Dynamic 重建：刷新注册、保留错误、不重复校验 ----------

func TestFormInstanceDynamicRebuildRefresh(t *testing.T) {
	inst := ant.NewFormInstance()
	gate := ui.NewSignal(0)
	v := ui.NewSignal("bad")
	var checkCalls int
	msg := "旧文案"
	checkOK := false
	tt := fiMount(t, 300, func() {
		ui.Dynamic(func() {
			_ = gate.Get()
			ant.FormItem("动态", func() {
				ant.TextInput(v, ant.Placeholder("动态输入"))
			}, ant.FormItemValue(v.Get),
				ant.FormItemRules(ant.FormRule{
					Check:   func(string) bool { checkCalls++; return checkOK },
					Message: msg,
				}),
				ant.FormItemHelp("动态帮助"))
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"旧文案"}) {
		t.Fatalf("初次 ValidateFields()=%v, want [旧文案]", got)
	}
	if checkCalls != 1 {
		t.Fatalf("初次校验 Check 调用次数=%d, want 1", checkCalls)
	}
	fiSettle(tt)
	if !tt.HasText("旧文案") || fxTextCount(tt, "旧文案") != 1 {
		t.Fatal("初次校验后应显示一次旧文案")
	}

	// 无关信号触发 Dynamic 重建 FormItem：控制器错误快照保留并经新注册显示，
	// 不产生重复文案/重复校验。
	gate.Set(1)
	fiSettle(tt)
	if !tt.HasText("旧文案") || fxTextCount(tt, "旧文案") != 1 {
		t.Fatalf("Dynamic 重建后控制器错误应保留且只渲染一次: count=%d", fxTextCount(tt, "旧文案"))
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"旧文案"}) {
		t.Fatalf("Dynamic 重建后 ValidateFields()=%v, want [旧文案]", got)
	}
	if checkCalls != 2 {
		t.Fatalf("重建后一次 ValidateFields 应只评估一次 Check: calls=%d", checkCalls)
	}

	// 构建期规则变化（文案变量）在重建后生效：下一次校验使用刷新后的注册。
	msg = "新文案"
	gate.Set(2)
	fiSettle(tt)
	if !tt.HasText("旧文案") {
		t.Fatal("规则变化但尚未重新校验时，应仍显示上次规则错误快照")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"新文案"}) {
		t.Fatalf("重建刷新规则后 ValidateFields()=%v, want [新文案]", got)
	}
	if checkCalls != 3 {
		t.Fatalf("重建刷新规则后 Check 调用次数=%d, want 3", checkCalls)
	}
	fiSettle(tt)
	if tt.HasText("旧文案") || !tt.HasText("新文案") || fxTextCount(tt, "新文案") != 1 {
		t.Fatal("重建刷新规则后界面应只显示一次新文案")
	}

	// 重建为通过：校验清错。
	checkOK = true
	msg = "不会显示"
	gate.Set(3)
	tt.Frame()
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("重建为通过规则后 ValidateFields()=%v, want nil", got)
	}
	if checkCalls != 4 {
		t.Fatalf("最终 Check 调用次数=%d, want 4", checkCalls)
	}
	if inst.GetFieldError("动态") != "" {
		t.Fatalf("通过后 GetFieldError=%q, want 空串", inst.GetFieldError("动态"))
	}
	fiSettle(tt)
	if tt.HasText("新文案") || tt.HasText("不会显示") {
		t.Fatal("通过后不应显示旧/新规则文案")
	}
}

// ---------- ui.Show 隐藏/重显：隐藏字段不算活动字段，陈旧快照清理 ----------

func TestFormInstanceShowHideRegistration(t *testing.T) {
	inst := ant.NewFormInstance()
	show := ui.NewSignal(true)
	keep := ui.NewSignal("ok")
	hidden := ui.NewSignal("")
	var hiddenValueCalls, finish, finishFailed, validateFailed int
	tt := fiMount(t, 340, func() {
		ant.FormItem("常驻", func() {
			ant.TextInput(keep, ant.Placeholder("常驻输入"))
		}, ant.FormItemValue(keep.Get), ant.FormItemRules(ant.FormRule{Required: true, Message: "常驻必填"}))
		ui.Show(show.Get, func() {
			ant.FormItem("显隐", func() {
				ant.TextInput(hidden, ant.Placeholder("显隐输入"))
			}, ant.FormItemValue(func() string {
				hiddenValueCalls++
				return hidden.Get()
			}), ant.FormItemRules(ant.FormRule{Required: true, Message: "显隐必填"}),
				ant.FormItemHelp("显隐帮助"))
		})
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { finishFailed++ }),
		ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"显隐必填"}) {
		t.Fatalf("显示时 ValidateFields()=%v, want [显隐必填]", got)
	}
	if !maps.Equal(inst.GetFieldsError(), map[string]string{"常驻": "", "显隐": "显隐必填"}) {
		t.Fatalf("显示时 GetFieldsError()=%v", inst.GetFieldsError())
	}
	fiSettle(tt)
	if !tt.HasText("显隐必填") {
		t.Fatal("显示时错误应可见")
	}

	// 隐藏：字段不再是活动注册字段，不参与校验/查询/提交。
	before := hiddenValueCalls
	show.Set(false)
	tt.Frame()
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"常驻": ""}) {
		t.Fatalf("隐藏后 GetFieldsError()=%v, want 只含 常驻", errs)
	}
	if got := inst.GetFieldError("显隐"); got != "" {
		t.Fatalf("隐藏后 GetFieldError(显隐)=%q, want 空串", got)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("隐藏后 ValidateFields()=%v, want nil（隐藏字段不应判失败）", got)
	}
	if got := inst.ValidateField("显隐"); got != "" {
		t.Fatalf("隐藏后 ValidateField(显隐)=%q, want 空串", got)
	}
	if hiddenValueCalls != before {
		t.Fatalf("隐藏后控制器校验不应调用隐藏字段 Value: calls=%d want=%d", hiddenValueCalls, before)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"常驻": ""}) {
		t.Fatalf("隐藏期间校验后 GetFieldsError()=%v, want 只含 常驻", errs)
	}
	inst.Submit()
	if finish != 1 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("隐藏后 Submit: finish=%d failed=%d validated=%d, want 1/0/0", finish, finishFailed, validateFailed)
	}
	// 更早验过的隐藏字段陈旧快照已在隐藏期间 ValidateFields/Submit 中清理。
	fiSettle(tt)
	if tt.HasText("显隐必填") {
		t.Fatal("隐藏后不应残留错误文案")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "显隐"); ok {
		t.Fatal("隐藏后不应再找到显隐输入框")
	}

	// 重显：重新注册（新构建），旧的陈旧快照已清，重新校验后再次显示。
	show.Set(true)
	tt.Frame()
	fiSettle(tt)
	if tt.HasText("显隐必填") {
		t.Fatal("重显后尚未重新校验不应复活已清理的陈旧错误")
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"显隐必填"}) {
		t.Fatalf("重显后 ValidateFields()=%v, want [显隐必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("显隐必填") || fxTextCount(tt, "显隐必填") != 1 {
		t.Fatal("重显校验后应显示一次错误")
	}

	// 再次隐藏：ValidateField 不写旧信号，不触发失败回调。
	show.Set(false)
	tt.Frame()
	before = hiddenValueCalls
	if got := inst.ValidateField("显隐"); got != "" {
		t.Fatalf("再次隐藏后 ValidateField(显隐)=%q, want 空串", got)
	}
	if hiddenValueCalls != before {
		t.Fatalf("再次隐藏后不应调用隐藏字段 Value: calls=%d want=%d", hiddenValueCalls, before)
	}
	inst.Submit()
	if finish != 2 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("再次隐藏后 Submit: finish=%d failed=%d validated=%d, want 2/0/0", finish, finishFailed, validateFailed)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"常驻": ""}) {
		t.Fatalf("再次隐藏后 GetFieldsError()=%v", errs)
	}
}

// ---------- 同一 Form 多个 FormController：最后一项生效，nil 解除绑定 ----------

func TestFormInstanceControllerOptionLastWins(t *testing.T) {
	t.Run("LastInstanceWins", func(t *testing.T) {
		inst1, inst2 := ant.NewFormInstance(), ant.NewFormInstance()
		tt := fiMount(t, 220, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("字段输入"))
			}, ant.FormItemRequired(), ant.FormItemValue(func() string { return "" }))
		}, ant.FormController(inst1), ant.FormController(inst2))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if got := inst1.ValidateFields(); got != nil {
			t.Fatalf("先传入的实例不应生效: ValidateFields()=%v", got)
		}
		if errs := inst1.GetFieldsError(); errs != nil {
			t.Fatalf("先传入的实例不应被绑定: %v", errs)
		}
		if got := inst2.ValidateFields(); !slices.Equal(got, []string{"此项为必填项"}) {
			t.Fatalf("最后传入的实例应生效: ValidateFields()=%v", got)
		}
		fiSettle(tt)
		if !tt.HasText("此项为必填项") {
			t.Fatal("最后传入实例的校验应写回 UI")
		}
	})

	t.Run("NilLastUnbinds", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("x")
		var finish int
		tt := fiMount(t, 220, func() {
			ant.FormItem("旧字段", func() {
				ant.TextInput(sig, ant.Placeholder("旧字段输入"))
			}, ant.FormItemRequired(), ant.FormItemValue(sig.Get), ant.FormItemHelp("旧字段帮助"))
		}, ant.FormController(inst), ant.FormController(nil), ant.FormOnFinish(func() { finish++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if errs := inst.GetFieldsError(); errs != nil {
			t.Fatalf("FormController(nil) 最后生效后实例不应被绑定: %v", errs)
		}
		if got := inst.ValidateFields(); got != nil {
			t.Fatalf("未绑定时 ValidateFields()=%v, want nil", got)
		}
		inst.Submit()
		if finish != 0 {
			t.Fatal("未绑定实例 Submit 不应调用表单回调")
		}
		sig.Set("")
		fiSettle(tt)
		if !tt.HasText("此项为必填项") {
			t.Fatal("控制器被 nil 解除后旧 onChange 实时校验应仍生效")
		}
	})

	t.Run("NilFirstThenInstance", func(t *testing.T) {
		inst := ant.NewFormInstance()
		tt := fiMount(t, 220, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("字段输入"))
			}, ant.FormItemRequired(), ant.FormItemValue(func() string { return "" }))
		}, ant.FormController(nil), ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if got := inst.ValidateFields(); !slices.Equal(got, []string{"此项为必填项"}) {
			t.Fatalf("nil 之后传入的实例应生效: ValidateFields()=%v", got)
		}
	})
}

// ---------- 同一实例绑定多个 Form：后构建者生效、清理按绑定身份 ----------

func TestFormInstanceRebindLastBuiltWins(t *testing.T) {
	inst := ant.NewFormInstance()
	showA, showB := ui.NewSignal(true), ui.NewSignal(true)
	var aFinish, aFailed, aValidated int
	var bFinish, bFailed, bValidated, bValueCalls int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Show(showA.Get, func() {
				ant.Form(func() {
					ant.FormItem("甲", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("甲输入"))
					}, ant.FormItemValue(func() string { return "" }),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "甲必填"}), ant.FormItemHelp("甲帮助"))
				}, ant.FormController(inst),
					ant.FormOnFinish(func() { aFinish++ }),
					ant.FormOnFinishFailed(func() { aFailed++ }),
					ant.FormOnValidateFailed(func([]string) { aValidated++ }))
			})
			ui.Show(showB.Get, func() {
				ant.Form(func() {
					ant.FormItem("乙", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("乙输入"))
					}, ant.FormItemValue(func() string { bValueCalls++; return "" }),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "乙必填"}), ant.FormItemHelp("乙帮助"))
				}, ant.FormController(inst),
					ant.FormOnFinish(func() { bFinish++ }),
					ant.FormOnFinishFailed(func() { bFailed++ }),
					ant.FormOnValidateFailed(func([]string) { bValidated++ }))
			})
		})
	}, 660, 440)
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 后构建的乙是当前控制器目标。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("后构建的乙应生效: ValidateFields()=%v", got)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") || tt.HasText("甲必填") {
		t.Fatal("控制器校验应只写乙的错误")
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"乙": "乙必填"}) {
		t.Fatalf("GetFieldsError()=%v, want 只含乙", errs)
	}

	// 较旧 Form 甲清理不得清掉乙的绑定/快照。
	showA.Set(false)
	tt.Frame()
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"乙": "乙必填"}) {
		t.Fatalf("旧 Form 清理误清新绑定: GetFieldsError()=%v", errs)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("旧 Form 清理后控制器仍应指向乙: ValidateFields()=%v", got)
	}
	inst.Submit()
	if bValidated != 1 || bFailed != 1 || bFinish != 0 || aValidated != 0 || aFailed != 0 || aFinish != 0 {
		t.Fatalf("乙控制器 Submit 计数不对: b=%d/%d/%d a=%d/%d/%d",
			bValidated, bFailed, bFinish, aValidated, aFailed, aFinish)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") {
		t.Fatal("乙失败后错误应显示")
	}

	// 当前目标乙卸载：控制器解绑且不回退到甲；旧 Value / 回调不再调用。
	beforeValue := bValueCalls
	showB.Set(false)
	tt.Frame()
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("当前目标卸载后 GetFieldsError()=%v, want nil", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("当前目标卸载后 ValidateFields()=%v, want nil", got)
	}
	if got := inst.ValidateField("乙"); got != "" {
		t.Fatalf("当前目标卸载后 ValidateField(乙)=%q, want 空串", got)
	}
	if got := inst.GetFieldError("乙"); got != "" {
		t.Fatalf("当前目标卸载后 GetFieldError(乙)=%q, want 空串", got)
	}
	inst.Submit()
	inst.ResetFields()
	if bValueCalls != beforeValue {
		t.Fatalf("卸载后不应调用旧 Value: calls=%d want=%d", bValueCalls, beforeValue)
	}
	if bValidated != 1 || bFailed != 1 || aValidated != 0 || aFailed != 0 {
		t.Fatalf("卸载后控制器空操作不应触发回调: b=%d/%d a=%d/%d", bValidated, bFailed, aValidated, aFailed)
	}
	fiSettle(tt)
	if tt.HasText("乙必填") {
		t.Fatal("隐藏乙后不应残留乙错误")
	}

	// 重显乙：新构建重新绑定同一实例，控制器恢复。
	showB.Set(true)
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"乙必填"}) {
		t.Fatalf("重显后 ValidateFields()=%v, want [乙必填]", got)
	}
	inst.Submit()
	if bValidated != 2 || bFailed != 2 || bFinish != 0 || aValidated != 0 || aFailed != 0 {
		t.Fatalf("重显后 Submit 计数不对: b=%d/%d/%d a=%d/%d/%d",
			bValidated, bFailed, bFinish, aValidated, aFailed, aFinish)
	}
	fiSettle(tt)
	if !tt.HasText("乙必填") {
		t.Fatal("重显后错误应显示")
	}
}

// ---------- 整个 Form 卸载（Show 隐藏/窗口关闭）后清理与重显 ----------

func TestFormInstanceUnloadCleanupAndReshow(t *testing.T) {
	inst := ant.NewFormInstance()
	show := ui.NewSignal(true)
	input := ui.NewSignal("")
	var valueCalls, finish, finishFailed, validateFailed int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Show(show.Get, func() {
				ant.Form(func() {
					ant.FormItem("卸载", func() {
						ant.TextInput(input, ant.Placeholder("卸载输入"))
					}, ant.FormItemValue(func() string { valueCalls++; return "" }),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "卸载必填"}),
						ant.FormItemHelp("卸载帮助"))
				}, ant.FormController(inst),
					ant.FormOnFinish(func() { finish++ }),
					ant.FormOnFinishFailed(func() { finishFailed++ }),
					ant.FormOnValidateFailed(func([]string) { validateFailed++ }))
			})
		})
	}, 660, 320)
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if got := inst.ValidateFields(); !slices.Equal(got, []string{"卸载必填"}) {
		t.Fatalf("显示时 ValidateFields()=%v, want [卸载必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("卸载必填") {
		t.Fatal("显示时错误应可见")
	}
	before := valueCalls

	// ui.Show 隐藏：OnCleanup 同步解绑，控制器全部方法安全空操作。
	show.Set(false)
	tt.Frame()
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("隐藏后 GetFieldsError()=%v, want nil", errs)
	}
	if got := fiStrings(t, fiCall(t, "隐藏后 ValidateFields", func() any { return inst.ValidateFields() }), "ValidateFields"); got != nil {
		t.Fatalf("隐藏后 ValidateFields()=%v, want nil", got)
	}
	if got, ok := fiCall(t, "隐藏后 ValidateField", func() any { return inst.ValidateField("卸载") }).(string); !ok || got != "" {
		t.Fatalf("隐藏后 ValidateField=(%q,%v), want 空串", got, ok)
	}
	if got, ok := fiCall(t, "隐藏后 GetFieldError", func() any { return inst.GetFieldError("卸载") }).(string); !ok || got != "" {
		t.Fatalf("隐藏后 GetFieldError=(%q,%v), want 空串", got, ok)
	}
	fiCall(t, "隐藏后 Submit", func() any { inst.Submit(); return nil })
	fiCall(t, "隐藏后 ResetFields", func() any { inst.ResetFields(); return nil })
	if valueCalls != before {
		t.Fatalf("隐藏后不应调用旧 Value: calls=%d want=%d", valueCalls, before)
	}
	if finish != 0 || finishFailed != 0 || validateFailed != 0 {
		t.Fatalf("隐藏后控制器空操作不应触发旧回调: %d/%d/%d", finish, finishFailed, validateFailed)
	}
	tt.Frame()
	if tt.HasText("卸载必填") {
		t.Fatal("隐藏后旧错误文案不应残留")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "卸载"); ok {
		t.Fatal("隐藏后不应再找到旧输入框")
	}

	// 重显：新 Form 构建重新绑定，控制器恢复可用。
	show.Set(true)
	tt.Frame()
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"卸载必填"}) {
		t.Fatalf("重显后 ValidateFields()=%v, want [卸载必填]", got)
	}
	inst.Submit()
	if finish != 0 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("重显后 Submit 失败计数: finish=%d failed=%d validated=%d, want 0/1/1", finish, finishFailed, validateFailed)
	}
	fiSettle(tt)
	if !tt.HasText("卸载必填") {
		t.Fatal("重显后错误应显示")
	}

	// 窗口关闭（Tester.Close 释放根作用域及 Cleanup）同样按绑定身份解绑。
	before = valueCalls
	tt.Close()
	closed = true
	if errs := inst.GetFieldsError(); errs != nil {
		t.Fatalf("窗口关闭后 GetFieldsError()=%v, want nil", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("窗口关闭后 ValidateFields()=%v, want nil", got)
	}
	if got := inst.ValidateField("卸载"); got != "" {
		t.Fatalf("窗口关闭后 ValidateField=%q, want 空串", got)
	}
	if got := inst.GetFieldError("卸载"); got != "" {
		t.Fatalf("窗口关闭后 GetFieldError=%q, want 空串", got)
	}
	inst.Submit()
	inst.ResetFields()
	if valueCalls != before {
		t.Fatalf("窗口关闭后不应调用旧 Value: calls=%d want=%d", valueCalls, before)
	}
	if finish != 0 || finishFailed != 1 || validateFailed != 1 {
		t.Fatalf("窗口关闭后不应再触发旧回调: finish=%d failed=%d validated=%d", finish, finishFailed, validateFailed)
	}
}

// ---------- Value 内重入控制器方法：不死锁、重入操作序号更大者胜出 ----------

func TestFormInstanceReentryInValue(t *testing.T) {
	methods := []string{"GetFieldError", "GetFieldsError", "ValidateField", "ValidateFields", "ResetFields", "Submit"}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			inst := ant.NewFormInstance()
			var valueCalls, submits, failed, validated int
			var reentered bool
			armed := false
			var innerText string
			tt := fiMount(t, 260, func() {
				ant.FormItem("值重入", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("值重入输入"))
				}, ant.FormItemValue(func() string {
					valueCalls++
					if armed && !reentered {
						reentered = true
						switch method {
						case "GetFieldError":
							innerText = inst.GetFieldError("值重入")
						case "GetFieldsError":
							if errs := inst.GetFieldsError(); len(errs) == 1 && errs["值重入"] == "" {
								innerText = ""
							} else {
								innerText = "unexpected"
							}
						case "ValidateField":
							innerText = inst.ValidateField("值重入")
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
				}), ant.FormItemRules(ant.FormRule{Required: true, Message: "重入必填"}),
					ant.FormItemHelp("值重入帮助"))
			}, ant.FormController(inst),
				ant.FormOnFinish(func() { submits++ }),
				ant.FormOnFinishFailed(func() { failed++ }),
				ant.FormOnValidateFailed(func([]string) { validated++ }))
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()
			armed = true
			base := valueCalls

			got := fiStrings(t, fiCall(t, "Value 内重入 "+method, func() any {
				return inst.ValidateFields()
			}), "Value 内重入后 ValidateFields")
			if !slices.Equal(got, []string{"重入必填"}) {
				t.Fatalf("Value 内重入 %s 后 ValidateFields()=%v, want [重入必填]（本次评估结果）", method, got)
			}
			wantFinal := "重入必填"
			wantExtraCalls := 1
			switch method {
			case "ValidateField", "ValidateFields", "Submit":
				wantExtraCalls = 2
			case "ResetFields":
				wantFinal = ""
			}
			if e := inst.GetFieldError("值重入"); e != wantFinal {
				t.Fatalf("Value 内重入 %s 后 GetFieldError()=%q, want %q", method, e, wantFinal)
			}
			if valueCalls != base+wantExtraCalls {
				t.Fatalf("Value 内重入 %s 后 Value 调用次数=%d, want %d（base=%d）", method, valueCalls, base+wantExtraCalls, base)
			}
			switch method {
			case "GetFieldError", "GetFieldsError":
				if innerText != "" {
					t.Fatalf("Value 内重入 %s 读到 %q, want 空串（外层尚未提交）", method, innerText)
				}
			case "ValidateField", "ValidateFields":
				if innerText != "重入必填" {
					t.Fatalf("Value 内重入 %s 返回 %q, want 重入必填", method, innerText)
				}
			case "Submit":
				if submits != 0 || failed != 1 || validated != 1 {
					t.Fatalf("Value 内重入 Submit: submits=%d failed=%d validated=%d, want 0/1/1", submits, failed, validated)
				}
			}

			fiSettle(tt)
			fa := fxField(t, tt, "值重入")
			if wantFinal != "" {
				if !tt.HasText(wantFinal) || !fa.Invalid || !strings.Contains(fa.Description, wantFinal) {
					t.Fatalf("重入 %s 后界面应显示 %q：has=%v invalid=%v desc=%q",
						method, wantFinal, tt.HasText(wantFinal), fa.Invalid, fa.Description)
				}
			} else {
				if tt.HasText("重入必填") || fa.Invalid || !strings.Contains(fa.Description, "值重入帮助") {
					t.Fatalf("重入 ResetFields 后应清错并回帮助：has=%v invalid=%v desc=%q",
						tt.HasText("重入必填"), fa.Invalid, fa.Description)
				}
			}
		})
	}
}

// ---------- FormRule.Check / Depends 内重入控制器方法 ----------

func TestFormInstanceReentryInRulesAndDepends(t *testing.T) {
	t.Run("CheckResetFields", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var valueCalls, checkCalls, failed int
		reentered := false
		tt := fiMount(t, 240, func() {
			ant.FormItem("规则重入", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("规则重入输入"))
			}, ant.FormItemValue(func() string { valueCalls++; return "x" }),
				ant.FormItemRules(ant.FormRule{Check: func(string) bool {
					checkCalls++
					if !reentered {
						reentered = true
						inst.ResetFields()
					}
					return false
				}, Message: "规则失败"}), ant.FormItemHelp("规则帮助"))
		}, ant.FormController(inst), ant.FormOnFinishFailed(func() { failed++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		base := valueCalls
		got := fiStrings(t, fiCall(t, "Check 内 ResetFields", func() any { return inst.ValidateFields() }), "ValidateFields")
		if !slices.Equal(got, []string{"规则失败"}) {
			t.Fatalf("Check 内重入 Reset 后 ValidateFields()=%v, want [规则失败]（本次评估）", got)
		}
		if inst.GetFieldError("规则重入") != "" {
			t.Fatalf("Check 内较新的 ResetFields 应以更大序号胜出，最终快照应为空: %q", inst.GetFieldError("规则重入"))
		}
		if valueCalls != base+1 || checkCalls != 1 || failed != 0 {
			t.Fatalf("Check 重入计数: value=%d want=%d check=%d failed=%d", valueCalls, base+1, checkCalls, failed)
		}
		fiSettle(tt)
		if tt.HasText("规则失败") {
			t.Fatal("Check 内 ResetFields 后不应显示规则错误")
		}
		if fa := fxField(t, tt, "规则重入"); fa.Invalid || !strings.Contains(fa.Description, "规则帮助") {
			t.Fatalf("Check 内 ResetFields 后应回帮助且不 Invalid: invalid=%v desc=%q", fa.Invalid, fa.Description)
		}
	})

	t.Run("DependsGetterResetFields", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var valueCalls, depCalls int
		reentered := false
		tt := fiMount(t, 240, func() {
			ant.FormItem("依赖重入", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("依赖重入输入"))
			}, ant.FormItemValue(func() string { valueCalls++; return "x" }),
				ant.FormItemDepends(
					map[string]func() string{"其他": func() string {
						depCalls++
						if !reentered {
							reentered = true
							inst.ResetFields()
						}
						return "y"
					}},
					func(string, map[string]string) string { return "依赖失败" }),
				ant.FormItemHelp("依赖帮助"))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		base := valueCalls
		got := fiStrings(t, fiCall(t, "Depends getter 内 ResetFields", func() any { return inst.ValidateFields() }), "ValidateFields")
		if !slices.Equal(got, []string{"依赖失败"}) {
			t.Fatalf("Depends getter 内 Reset 后 ValidateFields()=%v, want [依赖失败]", got)
		}
		if inst.GetFieldError("依赖重入") != "" {
			t.Fatalf("较新 ResetFields 应胜出，最终快照应为空: %q", inst.GetFieldError("依赖重入"))
		}
		if valueCalls != base+1 || depCalls != 1 {
			t.Fatalf("Depends 重入计数: value=%d want=%d dep=%d", valueCalls, base+1, depCalls)
		}
		fiSettle(tt)
		if tt.HasText("依赖失败") {
			t.Fatal("Depends getter 内 ResetFields 后不应显示错误")
		}
	})

	t.Run("DependFnValidateFields", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var valueCalls, decideCalls int
		reentered := false
		tt := fiMount(t, 240, func() {
			ant.FormItem("依赖回调", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("依赖回调输入"))
			}, ant.FormItemValue(func() string { valueCalls++; return "x" }),
				ant.FormItemDepends(
					map[string]func() string{"其他": func() string { return "y" }},
					func(string, map[string]string) string {
						decideCalls++
						if !reentered {
							reentered = true
							_ = inst.ValidateFields()
						}
						return "依赖失败"
					}),
				ant.FormItemHelp("依赖回调帮助"))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		base := valueCalls
		got := fiStrings(t, fiCall(t, "dependFn 内 ValidateFields", func() any { return inst.ValidateFields() }), "ValidateFields")
		if !slices.Equal(got, []string{"依赖失败"}) {
			t.Fatalf("dependFn 内重入 ValidateFields 后外层=%v, want [依赖失败]", got)
		}
		if e := inst.GetFieldError("依赖回调"); e != "依赖失败" {
			t.Fatalf("较新内层 ValidateFields 应写入错误: %q", e)
		}
		if valueCalls != base+2 || decideCalls != 2 {
			t.Fatalf("dependFn 重入计数: value=%d want=%d decide=%d want=2", valueCalls, base+2, decideCalls)
		}
		fiSettle(tt)
		if !tt.HasText("依赖失败") {
			t.Fatal("dependFn 内重入 ValidateFields 后错误应显示")
		}
	})
}

// ---------- 提交回调内重入控制器：不丢/不重复回调、不死锁 ----------

func TestFormInstanceReentryInCallbacks(t *testing.T) {
	t.Run("OnFinishNestedSubmit", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var finish, failed, validated int
		var innerErr string
		tt := fiMount(t, 220, func() {
			ant.FormItem("回调成功", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("回调成功输入"))
			}, ant.FormItemValue(func() string { return "ok" }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "成功必填"}),
				ant.FormItemHelp("成功帮助"))
		}, ant.FormController(inst),
			ant.FormOnFinish(func() {
				finish++
				innerErr = inst.GetFieldError("回调成功")
				if finish == 1 {
					inst.Submit()
				}
			}),
			ant.FormOnFinishFailed(func() { failed++ }),
			ant.FormOnValidateFailed(func([]string) { validated++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		fiCall(t, "OnFinish 内嵌套 Submit", func() any { inst.Submit(); return nil })
		if finish != 2 || failed != 0 || validated != 0 {
			t.Fatalf("OnFinish 嵌套 Submit 计数: finish=%d failed=%d validated=%d, want 2/0/0", finish, failed, validated)
		}
		if innerErr != "" {
			t.Fatalf("OnFinish 内 GetFieldError=%q, want 空串（成功已清错）", innerErr)
		}
		if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"回调成功": ""}) {
			t.Fatalf("嵌套 Submit 后 GetFieldsError()=%v", errs)
		}
	})

	t.Run("FailedCallbacksReenterValidateResetGet", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var validated, failed, finish int
		var innerValidate []string
		var innerField string
		var order []string
		tt := fiMount(t, 240, func() {
			ant.FormItem("回调失败", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("回调失败输入"))
			}, ant.FormItemValue(func() string { return "" }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "回调失败必填"}),
				ant.FormItemHelp("回调失败帮助"))
		}, ant.FormController(inst),
			ant.FormOnValidateFailed(func([]string) {
				validated++
				order = append(order, "validate")
				if validated == 1 {
					_ = inst.GetFieldsError()
					innerValidate = inst.ValidateFields()
					inst.ResetFields()
				}
			}),
			ant.FormOnFinishFailed(func() {
				failed++
				order = append(order, "failed")
				if failed == 1 {
					innerField = inst.ValidateField("回调失败")
				}
			}),
			ant.FormOnFinish(func() {
				finish++
				order = append(order, "finish")
			}))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		fiCall(t, "失败回调内重入 Validate/Reset/Get", func() any { inst.Submit(); return nil })
		if validated != 1 || failed != 1 || finish != 0 || !slices.Equal(order, []string{"validate", "failed"}) {
			t.Fatalf("失败回调计数/顺序: validated=%d failed=%d finish=%d order=%v", validated, failed, finish, order)
		}
		if !slices.Equal(innerValidate, []string{"回调失败必填"}) {
			t.Fatalf("OnValidateFailed 内 ValidateFields()=%v, want [回调失败必填]", innerValidate)
		}
		if innerField != "回调失败必填" {
			t.Fatalf("OnFinishFailed 内 ValidateField=%q, want 回调失败必填", innerField)
		}
		if got := inst.GetFieldError("回调失败"); got != "回调失败必填" {
			t.Fatalf("回调结束后最终快照=%q, want 回调失败必填（Reset 后 ValidateField 重新写入）", got)
		}
		fiSettle(tt)
		if !tt.HasText("回调失败必填") {
			t.Fatal("回调结束后界面应显示重新写入的错误")
		}
	})

	t.Run("OnFinishFailedNestedSubmit", func(t *testing.T) {
		inst := ant.NewFormInstance()
		var validated, failed, finish int
		tt := fiMount(t, 240, func() {
			ant.FormItem("嵌套失败", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("嵌套失败输入"))
			}, ant.FormItemValue(func() string { return "" }),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "嵌套失败必填"}))
		}, ant.FormController(inst),
			ant.FormOnValidateFailed(func([]string) { validated++ }),
			ant.FormOnFinishFailed(func() {
				failed++
				if failed == 1 {
					inst.Submit()
				}
			}),
			ant.FormOnFinish(func() { finish++ }))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		fiCall(t, "OnFinishFailed 内嵌套 Submit", func() any { inst.Submit(); return nil })
		if validated != 2 || failed != 2 || finish != 0 {
			t.Fatalf("OnFinishFailed 嵌套 Submit 计数: validated=%d failed=%d finish=%d, want 2/2/0", validated, failed, finish)
		}
		fiSettle(tt)
		if !tt.HasText("嵌套失败必填") {
			t.Fatal("嵌套失败 Submit 后应显示错误")
		}
	})
}

// ---------- 评估中绑定被替换（Dynamic 重建整棵 Form）：旧评估中止、旧回调不调 ----------

func TestFormInstanceBindingReplacedDuringValue(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	armed := false
	var oldValueCalls, oldSubmits, oldFailed, oldValidated int
	var newValueCalls, newSubmits, newFailed, newValidated int
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Dynamic(func() {
				if stage.Get() == 0 {
					ant.Form(func() {
						ant.FormItem("旧表单", func() {
							ant.TextInput(ui.NewSignal(""), ant.Placeholder("旧输入"))
						}, ant.FormItemValue(func() string {
							oldValueCalls++
							if armed && stage.Peek() == 0 {
								stage.Set(1)
							}
							return ""
						}), ant.FormItemRules(ant.FormRule{Required: true, Message: "旧必填"}),
							ant.FormItemHelp("旧帮助"))
					}, ant.FormController(inst),
						ant.FormOnFinish(func() { oldSubmits++ }),
						ant.FormOnFinishFailed(func() { oldFailed++ }),
						ant.FormOnValidateFailed(func([]string) { oldValidated++ }))
					return
				}
				ant.Form(func() {
					ant.FormItem("新表单", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("新输入"))
					}, ant.FormItemValue(func() string { newValueCalls++; return "新值" }),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "新必填"}),
						ant.FormItemHelp("新帮助"))
				}, ant.FormController(inst),
					ant.FormOnFinish(func() { newSubmits++ }),
					ant.FormOnFinishFailed(func() { newFailed++ }),
					ant.FormOnValidateFailed(func([]string) { newValidated++ }))
			})
		})
	}, 660, 360)
	closed := false
	t.Cleanup(func() {
		if !closed {
			tt.Close()
		}
	})
	tt.SetLocale("zh-Hans")
	tt.Frame()
	oldValueCalls = 0 // 忽略构建期 ui.Watch 的初始快照调用
	armed = true

	got := fiStrings(t, fiCall(t, "Value 内重建并重绑 Form", func() any {
		return inst.ValidateFields()
	}), "Value 内重绑后 ValidateFields")
	if got != nil {
		t.Fatalf("Value 内绑定被替换后旧评估应中止并返回 nil, got %v", got)
	}
	if oldValueCalls != 1 {
		t.Fatalf("旧绑定 Value 调用次数=%d, want 1（发现失效后不再继续）", oldValueCalls)
	}
	if oldSubmits != 0 || oldFailed != 0 || oldValidated != 0 {
		t.Fatalf("旧绑定失效后不应调用其回调: submits=%d failed=%d validated=%d", oldSubmits, oldFailed, oldValidated)
	}
	newBefore := newValueCalls
	if newBefore > 1 {
		t.Fatalf("旧评估中止后不应评估新绑定: newValueCalls=%d（最多构建期 Watch 一次）", newBefore)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"新表单": ""}) {
		t.Fatalf("重绑后 GetFieldsError()=%v, want 只含新绑定空快照", errs)
	}
	if got := inst.ValidateFields(); got != nil {
		t.Fatalf("新绑定 Value 已修正，ValidateFields()=%v, want nil", got)
	}
	if newValueCalls != newBefore+1 {
		t.Fatalf("新绑定 ValidateFields 后 newValueCalls=%d, want %d", newValueCalls, newBefore+1)
	}
	inst.Submit()
	if newSubmits != 1 || oldSubmits != 0 || newFailed != 0 || newValidated != 0 {
		t.Fatalf("新绑定 Submit: newSubmits=%d oldSubmits=%d newFailed=%d newValidated=%d, want 1/0/0/0",
			newSubmits, oldSubmits, newFailed, newValidated)
	}
	fiSettle(tt)
	if tt.HasText("旧表单") || tt.HasText("旧必填") {
		t.Fatal("旧 Form 重建后不应残留标签或错误")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "新表单"); !ok {
		t.Fatal("重绑后应存在新表单输入框")
	}
	if !tt.HasText("新帮助") {
		t.Fatal("新表单应显示帮助文案（未被旧错误污染）")
	}
}

// ---------- 并发：ValidateFields/ValidateField/ResetFields/Submit/Get* 不 panic、不自锁 ----------

func TestFormInstanceConcurrentAccess(t *testing.T) {
	inst := ant.NewFormInstance()
	var submits, failed, validated atomic.Int64
	tt := fiMount(t, 240, func() {
		ant.FormItem("并发重入", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("并发重入输入"))
		}, ant.FormItemValue(func() string { return "" }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "并发重入必填"}),
			ant.FormItemHelp("并发重入帮助"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { submits.Add(1) }),
		ant.FormOnFinishFailed(func() { failed.Add(1) }),
		ant.FormOnValidateFailed(func([]string) { validated.Add(1) }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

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
					if got := inst.ValidateField("并发重入"); got != "并发重入必填" {
						t.Errorf("并发 ValidateField(并发重入)=%q, want 并发重入必填", got)
					}
				default:
					submitCalls.Add(1)
					inst.Submit()
				}
				errs := inst.GetFieldsError()
				if len(errs) != 1 {
					t.Errorf("并发 GetFieldsError()=%v, want 只含一个字段", errs)
				}
				if got := inst.GetFieldError("并发重入"); got != "" && got != "并发重入必填" {
					t.Errorf("并发 GetFieldError(并发重入)=%q, want 空串或 并发重入必填", got)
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
	case <-time.After(20 * time.Second):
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
		t.Fatalf("并发失败 Submit 不应调用 OnFinish: submits=%d", submits.Load())
	}
	errs := inst.GetFieldsError()
	if len(errs) != 1 || (errs["并发重入"] != "" && errs["并发重入"] != "并发重入必填") {
		t.Fatalf("并发结束后 GetFieldsError()=%v, want 一项空串或 并发重入必填", errs)
	}
	fiSettle(tt)
	shown := tt.HasText("并发重入必填")
	if shown != (errs["并发重入"] != "") {
		t.Fatalf("并发结束后规则错误快照与信号/界面不一致: snapshot=%q uiShown=%v", errs["并发重入"], shown)
	}
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"并发重入必填"}) {
		t.Fatalf("并发结束后 ValidateFields()=%v, want [并发重入必填]", got)
	}
	fiSettle(tt)
	if !tt.HasText("并发重入必填") {
		t.Fatal("并发结束后界面应显示并发重入必填")
	}
	if fa := fxField(t, tt, "并发重入"); !fa.Invalid || !strings.Contains(fa.Description, "并发重入必填") {
		t.Fatalf("并发结束后字段应 Invalid 且关联错误: %+v", fa)
	}
}

// ---------- 重复 label：共享槽位、只按最后注册求值/显示一次、查询只出现一次 ----------

func TestFormInstanceDuplicateLabelSharedSlot(t *testing.T) {
	inst := ant.NewFormInstance()
	tt := fiMount(t, 320, func() {
		ant.FormItem("重名", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("第一个重名输入"))
		}, ant.FormItemValue(func() string { return "" }),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "第一条规则"}),
			ant.FormItemHelp("第一条帮助"))
		ant.FormItem("重名", func() {
			ant.TextInput(ui.NewSignal(""), ant.Placeholder("第二个重名输入"))
		}, ant.FormItemValue(func() string { return "x" }),
			ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }, Message: "第二条规则"}),
			ant.FormItemHelp("第二条帮助"))
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	// 重复 label 共享一个字段槽位：失败列表/映射只出现一次，取最后注册的规则求值。
	if got := inst.ValidateFields(); !slices.Equal(got, []string{"第二条规则"}) {
		t.Fatalf("重复 label ValidateFields()=%v, want [第二条规则]（只按最后注册求值一次）", got)
	}
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"重名": "第二条规则"}) {
		t.Fatalf("重复 label GetFieldsError()=%v, want 单一条目", errs)
	}
	if got := inst.GetFieldError("重名"); got != "第二条规则" {
		t.Fatalf("GetFieldError(重名)=%q", got)
	}
	fiSettle(tt)
	if n := fxTextCount(tt, "第二条规则"); n != 1 {
		t.Fatalf("重复 label 的控制器错误只应由最后注册的活动 FormItem 显示一次: count=%d", n)
	}
	if tt.HasText("第一条规则") {
		t.Fatal("被后注册覆盖的较早 FormItem 不应显示控制器错误")
	}
	inst.ResetFields()
	if errs := inst.GetFieldsError(); !maps.Equal(errs, map[string]string{"重名": ""}) {
		t.Fatalf("ResetFields 后 GetFieldsError()=%v", errs)
	}
	fiSettle(tt)
	if tt.HasText("第二条规则") {
		t.Fatal("ResetFields 后重复 label 的错误应清除")
	}
}

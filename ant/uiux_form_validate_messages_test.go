package ant_test

import (
	"regexp"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- R20 FormValidateMessages helpers (fvm prefix) ----------

func fvmSingle(t *testing.T, templates map[string]string, label, value string, itemOpts ...ant.FormItemOption) (*ui.Tester, *ant.FormInstance, *ui.Signal[string]) {
	t.Helper()
	inst := ant.NewFormInstance()
	sig := ui.NewSignal(value)
	opts := append([]ant.FormItemOption{ant.FormItemValueBinding(sig.Get, sig.Set)}, itemOpts...)
	tt := frmMount(t, 660, 380, "", func() {
		ant.FormItem(label, func() {
			ant.TextInput(sig, ant.Placeholder("校验输入"))
		}, opts...)
	}, ant.FormController(inst), ant.FormValidateMessages(templates))
	return tt, inst, sig
}

func fvmSubmit(t *testing.T, tt *ui.Tester, inst *ant.FormInstance) {
	t.Helper()
	inst.Submit()
	tt.Frame()
	fiSettle(tt)
}

func fvmWant(t *testing.T, tt *ui.Tester, inst *ant.FormInstance, label, want string) {
	t.Helper()
	if !tt.HasText(want) {
		t.Fatalf("应显示模板结果 %q: texts=%v", want, tt.Texts())
	}
	if got := inst.GetFieldError(label); got != want {
		t.Fatalf("GetFieldError(%q)=%q want %q", label, got, want)
	}
}

// ---------- 1) 不传/nil/空 map/全空模板：旧 hash/文案/节点不变 ----------

func TestFormValidateMessagesUnsetNilEmptyAndAllBlankUnchanged(t *testing.T) {
	type fixture struct {
		tt   *ui.Tester
		sigs []*ui.Signal[string]
	}
	build := func(t *testing.T, opts ...ant.FormOption) *fixture {
		t.Helper()
		sigReq := ui.NewSignal("x")
		sigRuleReq := ui.NewSignal("x")
		sigMin := ui.NewSignal("abc")
		sigMax := ui.NewSignal("ab")
		sigPat := ui.NewSignal("123")
		sigChk := ui.NewSignal("abc")
		sigDep := ui.NewSignal("12")
		sigStart := ui.NewSignal("11")
		sigStatic := ui.NewSignal("s")
		baseOpts := []ant.FormOption{ant.FormLayout(ant.FormLayoutHorizontal)}
		baseOpts = append(baseOpts, opts...)
		tt := frmMount(t, 660, 620, "", func() {
			ant.FormItem("必填项", func() {
				ant.TextInput(sigReq, ant.Placeholder("必填输入"))
			}, ant.FormItemValueBinding(sigReq.Get, sigReq.Set), ant.FormItemRequired(), ant.FormItemHelp("必填帮助"), ant.FormItemExtra("必填补充"))
			ant.FormItem("规则必填项", func() {
				ant.TextInput(sigRuleReq, ant.Placeholder("规则必填输入"))
			}, ant.FormItemValueBinding(sigRuleReq.Get, sigRuleReq.Set), ant.FormItemRules(ant.FormRule{Required: true}))
			ant.FormItem("最小项", func() {
				ant.TextInput(sigMin, ant.Placeholder("最小输入"))
			}, ant.FormItemValueBinding(sigMin.Get, sigMin.Set), ant.FormItemRules(ant.FormRule{MinLen: 3}))
			ant.FormItem("最大项", func() {
				ant.TextInput(sigMax, ant.Placeholder("最大输入"))
			}, ant.FormItemValueBinding(sigMax.Get, sigMax.Set), ant.FormItemRules(ant.FormRule{MaxLen: 2}))
			ant.FormItem("模式项", func() {
				ant.TextInput(sigPat, ant.Placeholder("模式输入"))
			}, ant.FormItemValueBinding(sigPat.Get, sigPat.Set), ant.FormItemRules(ant.FormRule{Pattern: regexp.MustCompile(`^\d+$`)}))
			ant.FormItem("检查项", func() {
				ant.TextInput(sigChk, ant.Placeholder("检查输入"))
			}, ant.FormItemValueBinding(sigChk.Get, sigChk.Set), ant.FormItemRules(ant.FormRule{Check: func(v string) bool { return len(v) >= 3 }}))
			ant.FormItem("依赖项", func() {
				ant.TextInput(sigDep, ant.Placeholder("依赖输入"))
			}, ant.FormItemValueBinding(sigDep.Get, sigDep.Set), ant.FormItemDepends(map[string]func() string{"start": sigStart.Get}, func(cur string, deps map[string]string) string {
				if deps["start"] != "" && cur < deps["start"] {
					return "依赖错误"
				}
				return ""
			}))
			ant.FormItem("静态项", func() {
				ant.TextInput(sigStatic, ant.Placeholder("静态输入"))
			}, ant.FormItemErrorText("静态错误"))
		}, baseOpts...)
		return &fixture{tt: tt, sigs: []*ui.Signal[string]{sigReq, sigRuleReq, sigMin, sigMax, sigPat, sigChk, sigDep, sigStart, sigStatic}}
	}
	breakAll := func(f *fixture) {
		f.sigs[0].Set("")
		f.sigs[1].Set("")
		f.sigs[2].Set("a")
		f.sigs[3].Set("abcd")
		f.sigs[4].Set("abc")
		f.sigs[5].Set("x")
		f.sigs[6].Set("10")
	}

	baseInit := build(t, ant.FormValidateMessages(nil))
	defer baseInit.tt.Close()
	baseInit.tt.Frame()
	baseErr := build(t)
	defer baseErr.tt.Close()
	breakAll(baseErr)
	fiSettle(baseErr.tt)

	variants := []struct {
		name string
		opts []ant.FormOption
	}{
		{"NoOption", nil},
		{"NilFormOptionSlice", []ant.FormOption{nil}},
		{"NilMap", []ant.FormOption{ant.FormValidateMessages(nil)}},
		{"EmptyMap", []ant.FormOption{ant.FormValidateMessages(map[string]string{})}},
		{"AllBlankTemplates", []ant.FormOption{ant.FormValidateMessages(map[string]string{
			"required": " \t", "string.min": "", "string.max": "\n ", "pattern": "\t", "default": "  ",
		})}},
	}
	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			f := build(t, tc.opts...)
			defer f.tt.Close()
			if !fiSamePixels(baseInit.tt.Image(), f.tt.Image()) {
				t.Fatalf("%s 初始整图应与非模板旧表单逐字节一致", tc.name)
			}
			if !slicesEqualStrings(baseInit.tt.Texts(), f.tt.Texts()) || len(baseInit.tt.AccessAll()) != len(f.tt.AccessAll()) || ftxButtonCount(f.tt) != ftxButtonCount(baseInit.tt) {
				t.Fatalf("%s 初始文本/可访问节点/按钮应与旧表单一致: texts=%v/%v access=%d/%d", tc.name, baseInit.tt.Texts(), f.tt.Texts(), len(baseInit.tt.AccessAll()), len(f.tt.AccessAll()))
			}
			breakAll(f)
			fiSettle(f.tt)
			if !fiSamePixels(baseErr.tt.Image(), f.tt.Image()) {
				t.Fatalf("%s 错误态整图应与非模板旧表单逐字节一致", tc.name)
			}
			if !slicesEqualStrings(baseErr.tt.Texts(), f.tt.Texts()) {
				t.Fatalf("%s 错误态文本应一致: base=%v got=%v", tc.name, baseErr.tt.Texts(), f.tt.Texts())
			}
			// 旧 Locale 文案（未给 Message/模板）仍生效。
			for _, want := range []string{"此项为必填项", "至少 3 个字符", "最多 2 个字符", "格式不正确", "校验未通过", "依赖错误", "静态错误"} {
				if !f.tt.HasText(want) {
					t.Fatalf("%s 错误态应保留旧 Locale 文案 %q: texts=%v", tc.name, want, f.tt.Texts())
				}
			}
			if f.tt.HasText("必填帮助") || !f.tt.HasText("必填补充") {
				t.Fatalf("%s 错误态 help/extra 旧顺序应保留: texts=%v", tc.name, f.tt.Texts())
			}
		})
	}

	// 非空模板在字段有效/无可见错误时也不得新增节点、改变初始画面。
	t.Run("NonEmptyTemplatesInitialNoNodes", func(t *testing.T) {
		f := build(t, ant.FormValidateMessages(map[string]string{
			"required": "R:${label}", "string.min": "MIN:${label}:${min}", "string.max": "MAX:${label}:${max}",
			"pattern": "PAT:${pattern}", "default": "DEF:${label}",
		}))
		defer f.tt.Close()
		if !fiSamePixels(baseInit.tt.Image(), f.tt.Image()) {
			t.Fatal("非空模板在无错误初始画面不应改变像素/布局")
		}
		if !slicesEqualStrings(baseInit.tt.Texts(), f.tt.Texts()) || len(baseInit.tt.AccessAll()) != len(f.tt.AccessAll()) || ftxButtonCount(f.tt) != ftxButtonCount(baseInit.tt) {
			t.Fatalf("非空模板初始不应新增文本/节点: texts=%v/%v access=%d/%d", baseInit.tt.Texts(), f.tt.Texts(), len(baseInit.tt.AccessAll()), len(f.tt.AccessAll()))
		}
	})
}

func slicesEqualStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------- 2) 5 键逐一触发 / Required 两种来源 / Message 胜出 ----------

func TestFormValidateMessagesFiveKeysRequiredSourcesAndMessagePriority(t *testing.T) {
	templates := map[string]string{
		"required":   "R:${label}",
		"string.min": "MIN:${label}:${min}",
		"string.max": "MAX:${label}:${max}",
		"pattern":    "PAT:${label}:${pattern}",
		"default":    "DEF:${label}",
	}
	re := regexp.MustCompile(`^\d+$`)
	cases := []struct {
		name     string
		label    string
		value    string
		itemOpts []ant.FormItemOption
		want     string
	}{
		{"FormItemRequiredUsesRequired", "姓名", "", []ant.FormItemOption{ant.FormItemRequired()}, "R:姓名"},
		{"RuleRequiredUsesRequired", "姓名", "", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{Required: true})}, "R:姓名"},
		{"MinLenUsesStringMin", "年龄", "1", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{MinLen: 3})}, "MIN:年龄:3"},
		{"MaxLenUsesStringMax", "年龄", "12345", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{MaxLen: 2})}, "MAX:年龄:2"},
		{"PatternUsesPattern", "编号", "abc", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{Pattern: re})}, "PAT:编号:/^\\d+$/"},
		{"CheckUsesDefault", "检查", "x", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }})}, "DEF:检查"},
		{"MessageBeatsTemplate", "年龄", "1", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{MinLen: 3, Message: "MSG:${label}:${min}:${foo}"})}, "MSG:年龄:3:${foo}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt, inst, _ := fvmSingle(t, templates, tc.label, tc.value, tc.itemOpts...)
			defer tt.Close()
			fvmSubmit(t, tt, inst)
			fvmWant(t, tt, inst, tc.label, tc.want)
			if tc.name == "MessageBeatsTemplate" {
				if tt.HasText("MIN:年龄:3") {
					t.Fatalf("非空 Message 应优先于 string.min 模板: texts=%v", tt.Texts())
				}
			}
		})
	}
}

// ---------- 3) 变量 label/min/max/pattern；空 label/AriaLabel/未知 token ----------

func TestFormValidateMessagesVariablesAndLabelSource(t *testing.T) {
	t.Run("LabelFromFormItemIgnoringAriaLabel", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := frmMount(t, 660, 300, "", func() {
			ant.FormItem("真实标签", func() {
				ant.TextInput(sig, ant.Placeholder("别名输入"), ant.AriaLabel("控件别名"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired())
		}, ant.FormController(inst), ant.FormValidateMessages(map[string]string{"required": "R:${label}"}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "真实标签", "R:真实标签")
		if tt.HasText("R:控件别名") {
			t.Fatalf("${label} 不应使用 AriaLabel: texts=%v", tt.Texts())
		}
	})

	for _, tc := range []struct {
		name, label string
	}{
		{"EmptyLabel", ""},
		{"WhitespaceLabel", " \t "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, inst, _ := fvmSingle(t, map[string]string{"required": "R:${label}:END"}, tc.label, "", ant.FormItemRequired())
			defer tt.Close()
			fvmSubmit(t, tt, inst)
			if !tt.HasText("R::END") {
				t.Fatalf("%s label 变量应归一为空串: texts=%v", tc.name, tt.Texts())
			}
		})
	}

	t.Run("MinMaxPatternVariables", func(t *testing.T) {
		cases := []struct {
			name, label, value string
			rule               ant.FormRule
			key, want          string
		}{
			{"Min", "长度", "a", ant.FormRule{MinLen: 12}, "string.min", "MIN:长度:12"},
			{"Max", "长度", "abcdefghi", ant.FormRule{MaxLen: 7}, "string.max", "MAX:长度:7"},
		}
		for _, tc := range cases {
			tpl := "MIN:${label}:${min}"
			if tc.key == "string.max" {
				tpl = "MAX:${label}:${max}"
			}
			tt, inst, _ := fvmSingle(t, map[string]string{tc.key: tpl}, tc.label, tc.value, ant.FormItemRules(tc.rule))
			fvmSubmit(t, tt, inst)
			fvmWant(t, tt, inst, tc.label, tc.want)
			tt.Close()
		}
		re := regexp.MustCompile(`(?i)^[a-z]+$`)
		tt, inst, _ := fvmSingle(t, map[string]string{"pattern": "PAT:${label}:${pattern}"}, "编号", "123", ant.FormItemRules(ant.FormRule{Pattern: re}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "编号", "PAT:编号:/"+re.String()+"/")
		if !strings.Contains(re.String(), "(?i)") {
			t.Skip("当前 Go regexp.String 不含内联 flags，跳过 flag 源串断言")
		}
		if !tt.HasText("PAT:编号:/(?i)^[a-z]+$/") {
			t.Fatalf("Go 内联 flags 应保留在 /.../ 源串内: texts=%v", tt.Texts())
		}
	})

	t.Run("UnknownTemplateTokensPreserved", func(t *testing.T) {
		// MinLen 失败时可用的只有 label/min；foo、空 token、带点 token 均非变量。
		tt, inst, _ := fvmSingle(t, map[string]string{"string.min": "T:${label}:${min}:${foo}:${}:${a.b}"}, "项", "a", ant.FormItemRules(ant.FormRule{MinLen: 3}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "项", "T:项:3:${foo}:${}:${a.b}")
	})
}

// ---------- 4) 模板空白/未知 token/各键变量严格性/旧 Message 原样 ----------

func TestFormValidateMessagesTemplateWhitespaceUnknownAndFallback(t *testing.T) {
	t.Run("BlankTemplatesFallbackLocale", func(t *testing.T) {
		cases := []struct {
			name, label, value string
			key                string
			itemOpts           []ant.FormItemOption
			want               string
		}{
			{"Required", "必填", "", "required", []ant.FormItemOption{ant.FormItemRequired()}, "此项为必填项"},
			{"Min", "最短", "a", "string.min", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{MinLen: 3})}, "至少 3 个字符"},
			{"Max", "最长", "abcd", "string.max", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{MaxLen: 2})}, "最多 2 个字符"},
			{"Pattern", "正则", "abc", "pattern", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{Pattern: regexp.MustCompile(`^\d+$`)})}, "格式不正确"},
			{"Default", "检查", "x", "default", []ant.FormItemOption{ant.FormItemRules(ant.FormRule{Check: func(string) bool { return false }})}, "校验未通过"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tt, inst, _ := fvmSingle(t, map[string]string{tc.key: " \t\n "}, tc.label, tc.value, tc.itemOpts...)
				defer tt.Close()
				fvmSubmit(t, tt, inst)
				fvmWant(t, tt, inst, tc.label, tc.want)
			})
		}
	})

	t.Run("NonEmptyTemplatePreservesOuterWhitespace", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, map[string]string{"required": "  R:${label}  "}, "字段", "", ant.FormItemRequired())
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		const want = "  R:字段  "
		if got := inst.GetFieldError("字段"); got != want {
			t.Fatalf("非空模板应保留首尾空白: err=%q want %q", got, want)
		}
		if frmTextCount(tt, want) == 0 {
			t.Fatalf("可见错误文本应保留首尾空白: texts=%v", tt.Texts())
		}
	})

	t.Run("PerKeyVariableSetIsStrict", func(t *testing.T) {
		// string.min 模板只暴露 label/min；即使规则另设 MaxLen/Pattern，${max}/${pattern}
		// 对 string.min 仍是未知变量并原样保留。
		rule := ant.FormRule{MinLen: 3, MaxLen: 10, Pattern: regexp.MustCompile(`^x+$`)}
		tt, inst, _ := fvmSingle(t, map[string]string{"string.min": "T:${label}:${min}:${max}:${pattern}"}, "项", "a", ant.FormItemRules(rule))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "项", "T:项:3:${max}:${pattern}")
	})

	t.Run("SparseMapUsesLocaleForMissingKeys", func(t *testing.T) {
		// 只给 required，string.min 缺失 → 回退旧 Locale。
		tt, inst, _ := fvmSingle(t, map[string]string{"required": "ONLY_REQ:${label}"}, "项", "a", ant.FormItemRules(ant.FormRule{MinLen: 3}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "项", "至少 3 个字符")
	})
}

// ---------- 5) FormRule.Message 插值/未知/无 ${} 的旧 Message 不变 ----------

func TestFormValidateMessagesMessageInterpolationAndPriority(t *testing.T) {
	allTpl := map[string]string{
		"required": "TPL_REQ:${label}", "string.min": "TPL_MIN:${label}:${min}",
		"string.max": "TPL_MAX:${label}:${max}", "pattern": "TPL_PAT:${label}:${pattern}",
		"default": "TPL_DEF:${label}",
	}
	t.Run("MessageExpandsKnownVariablesAndNotFmt", func(t *testing.T) {
		re := regexp.MustCompile(`^x+$`)
		rule := ant.FormRule{
			MinLen: 3, MaxLen: 10, Pattern: re, Check: func(string) bool { return true },
			Message: "M:%d|${label}|${min}|${max}|${pattern}|${foo}|${}",
		}
		tt, inst, _ := fvmSingle(t, allTpl, "项", "a", ant.FormItemRules(rule))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "项", "M:%d|项|3|10|/^x+$/|${foo}|${}")
		if tt.HasText("TPL_MIN:项:3") {
			t.Fatalf("非空 Message 应优先于模板: texts=%v", tt.Texts())
		}
	})
	t.Run("OldMessageWithoutVariablesUnchanged", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, allTpl, "字段", "", ant.FormItemRules(ant.FormRule{Required: true, Message: "旧消息 100% 原样"}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "旧消息 100% 原样")
		if tt.HasText("TPL_REQ") {
			t.Fatalf("旧 Message 不应被模板替换: texts=%v", tt.Texts())
		}
	})
	t.Run("MessageWithUnknownTokenPreserved", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, allTpl, "字段", "", ant.FormItemRules(ant.FormRule{Required: true, Message: "M:${label}:${unknown}"}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "M:字段:${unknown}")
	})
	t.Run("TokenLikeTextNotMatchingRegexPreserved", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, allTpl, "字段", "", ant.FormItemRules(ant.FormRule{Required: true, Message: "M:$x ${} ${a.b} ${label}"}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "M:$x ${} ${a.b} 字段")
	})
}

// ---------- 6) ErrorText 最高优先但不改评估/快照；Depends 原文；help/extra 共存 ----

func TestFormValidateMessagesStaticErrorTextAndDependsRaw(t *testing.T) {
	t.Run("StaticErrorTextRawAndSnapshotUnaffected", func(t *testing.T) {
		tpl := map[string]string{"string.min": "TPL:${label}:${min}"}
		tt, inst, _ := fvmSingle(t, tpl, "静态字段", "a", ant.FormItemRules(ant.FormRule{MinLen: 3}), ant.FormItemErrorText("E:${label}"))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		// 显示层最高：静态 ErrorText 不套模板，原文显示。
		if frmTextCount(tt, "E:${label}") == 0 {
			t.Fatalf("静态 ErrorText 应原样显示（不展开变量）: texts=%v", tt.Texts())
		}
		if frmTextCount(tt, "TPL:静态字段:3") != 0 || tt.HasText("TPL:静态字段:3") {
			t.Fatalf("静态 ErrorText 应覆盖规则模板显示: texts=%v", tt.Texts())
		}
		if got := inst.GetFieldError("静态字段"); got != "TPL:静态字段:3" {
			t.Fatalf("ErrorText 不应改变评估/快照，应仍为模板结果: %q", got)
		}
		field := fxField(t, tt, "静态字段")
		if !field.Invalid || field.Description != "E:${label}" {
			t.Fatalf("静态 ErrorText 错误态 Invalid/Description 不对: %+v", field)
		}
	})

	t.Run("DependsRawNotTemplated", func(t *testing.T) {
		inst := ant.NewFormInstance()
		end, start := ui.NewSignal("12"), ui.NewSignal("11")
		tt := frmMount(t, 660, 320, "", func() {
			ant.FormItem("结束", func() {
				ant.TextInput(end, ant.Placeholder("结束输入"))
			}, ant.FormItemValueBinding(end.Get, end.Set), ant.FormItemDepends(map[string]func() string{"start": start.Get}, func(cur string, deps map[string]string) string {
				if deps["start"] != "" && cur < deps["start"] {
					return "DEP:${label}:${min}:${unknown}"
				}
				return ""
			}))
		}, ant.FormController(inst), ant.FormValidateMessages(map[string]string{"required": "R:${label}", "string.min": "MIN:${label}", "default": "DEF:${label}"}))
		defer tt.Close()
		end.Set("10")
		fiSettle(tt)
		fvmSubmit(t, tt, inst)
		const want = "DEP:${label}:${min}:${unknown}"
		fvmWant(t, tt, inst, "结束", want)
	})

	t.Run("TemplateCoexistsHelpExtraOrder", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, map[string]string{"string.min": "T:${label}:${min}"}, "字段", "a",
			ant.FormItemRules(ant.FormRule{MinLen: 3}), ant.FormItemHelp("帮助文案"), ant.FormItemExtra("补充文案"))
		defer tt.Close()
		if !tt.HasText("帮助文案") || !tt.HasText("补充文案") {
			t.Fatalf("初始 help/extra 应显示: texts=%v", tt.Texts())
		}
		fvmSubmit(t, tt, inst)
		if tt.HasText("帮助文案") || !tt.HasText("补充文案") {
			t.Fatalf("错误应替代 help、extra 常驻: texts=%v", tt.Texts())
		}
		field := fxField(t, tt, "字段")
		if !field.Invalid || field.Description != "T:字段:3\n补充文案" {
			t.Fatalf("模板错误态 Invalid/Description 不对: %+v", field)
		}
	})
}

// ---------- 7) 首个失败决定模板键（规则顺序/单条规则内部顺序） ----------

func TestFormValidateMessagesFirstFailureDecidesKey(t *testing.T) {
	tpl := map[string]string{"required": "R:${label}", "string.min": "MIN:${label}:${min}", "string.max": "MAX:${label}:${max}", "pattern": "PAT:${label}:${pattern}", "default": "DEF:${label}"}
	t.Run("FirstRuleWins", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, tpl, "字段", "x", ant.FormItemRules(
			ant.FormRule{MinLen: 3}, ant.FormRule{MaxLen: 1}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "MIN:字段:3")
		if fvmTextCountContains(tt, "MAX:") {
			t.Fatalf("第二规则不应覆盖首个失败: texts=%v", tt.Texts())
		}
	})
	t.Run("EmptySkipsMinToLaterRequired", func(t *testing.T) {
		tt, inst, _ := fvmSingle(t, tpl, "字段", "", ant.FormItemRules(
			ant.FormRule{MinLen: 3}, ant.FormRule{Required: true}))
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "R:字段")
		if tt.HasText("MIN:字段") {
			t.Fatalf("空值应先跳过 string.min，由后续 Required 命中 required: texts=%v", tt.Texts())
		}
	})
	t.Run("SingleRuleInternalOrder", func(t *testing.T) {
		re := regexp.MustCompile(`^\d+$`)
		cases := []struct {
			name, value string
			rule        ant.FormRule
			want        string
		}{
			{"MinBeforePattern", "x", ant.FormRule{MinLen: 3, Pattern: re, Check: func(string) bool { return false }}, "MIN:字段:3"},
			{"MaxBeforePattern", "abcd", ant.FormRule{MaxLen: 2, Pattern: re, Check: func(string) bool { return false }}, "MAX:字段:2"},
			{"PatternBeforeCheck", "abc", ant.FormRule{Pattern: re, Check: func(string) bool { return false }}, "PAT:字段:/^\\d+$/"},
			{"CheckUsesDefault", "abc", ant.FormRule{Check: func(string) bool { return false }}, "DEF:字段"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				tt, inst, _ := fvmSingle(t, tpl, "字段", tc.value, ant.FormItemRules(tc.rule))
				defer tt.Close()
				fvmSubmit(t, tt, inst)
				fvmWant(t, tt, inst, "字段", tc.want)
			})
		}
	})
}

func fvmTextCountContains(tt *ui.Tester, sub string) bool {
	for _, s := range tt.Texts() {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// ---------- 8) onChange 实时 / ValidateField / ValidateFields / Submit / GetFieldError(s) / 回调 errors ----------

func TestFormValidateMessagesOnChangeAndControllerFullPaths(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("abc")
	var finish, failed, validated int
	var validatedErrors []string
	tt := frmMount(t, 660, 380, "", func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("路径输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{MinLen: 3}))
	}, ant.FormController(inst), ant.FormValidateMessages(map[string]string{"string.min": "P:${label}:${min}"}),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { failed++ }),
		ant.FormOnValidateFailed(func(errs []string) { validated++; validatedErrors = append([]string(nil), errs...) }))
	defer tt.Close()
	const want = "P:字段:3"

	if tt.HasText(want) {
		t.Fatalf("初始合法值不应显示错误: texts=%v", tt.Texts())
	}
	// 1) onChange 实时显示同一模板结果。
	sig.Set("a")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(want) || frmTextCount(tt, want) != 1 {
		t.Fatalf("onChange 实时应显示模板结果一次: texts=%v", tt.Texts())
	}
	if f := fxField(t, tt, "字段"); !f.Invalid || f.Description != want {
		t.Fatalf("onChange 错误态 Invalid/Description 应使用模板: %+v", f)
	}

	// 2) ValidateField：返回/GetFieldError/显示同结果。
	if got := inst.ValidateField("字段"); got != want {
		t.Fatalf("ValidateField=%q want %q", got, want)
	}
	tt.Frame()
	if got := inst.GetFieldError("字段"); got != want {
		t.Fatalf("GetFieldError=%q want %q", got, want)
	}
	if !tt.HasText(want) {
		t.Fatalf("ValidateField 后应显示模板结果: texts=%v", tt.Texts())
	}

	// 3) 合法值后 ValidateField 清空显示/快照。
	sig.Set("abc")
	tt.Frame()
	fiSettle(tt)
	if tt.HasText(want) {
		t.Fatalf("合法值后实时错误应消失: texts=%v", tt.Texts())
	}
	if got := inst.ValidateField("字段"); got != "" {
		t.Fatalf("合法值 ValidateField=%q want 空串", got)
	}
	if inst.GetFieldError("字段") != "" || tt.HasText(want) {
		t.Fatalf("合法值 ValidateField 后显示/快照应清: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
	}

	// 4) ValidateFields：返回清单与 GetFieldsError 均同一模板结果；不触发提交回调。
	sig.Set("x")
	tt.Frame()
	fiSettle(tt)
	gotErrors := inst.ValidateFields()
	if len(gotErrors) != 1 || gotErrors[0] != want {
		t.Fatalf("ValidateFields=%v want [%q]", gotErrors, want)
	}
	if got := inst.GetFieldsError(); len(got) != 1 || got["字段"] != want {
		t.Fatalf("GetFieldsError=%v want map[字段:%q]", got, want)
	}
	if validated != 0 || finish != 0 || failed != 0 {
		t.Fatalf("ValidateFields 不应调用提交/失败回调: validated=%d finish=%d failed=%d", validated, finish, failed)
	}

	// 5) Submit 失败：失败回调 errors / 快照 / 显示一致。
	inst.Submit()
	tt.Frame()
	fiSettle(tt)
	if finish != 0 || failed != 1 || validated != 1 {
		t.Fatalf("Submit 失败回调计数不对: finish=%d failed=%d validated=%d", finish, failed, validated)
	}
	if len(validatedErrors) != 1 || validatedErrors[0] != want {
		t.Fatalf("FormOnValidateFailed errors=%v want [%q]", validatedErrors, want)
	}
	if inst.GetFieldError("字段") != want || !tt.HasText(want) {
		t.Fatalf("Submit 失败快照/显示不对: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
	}

	// 6) Submit 成功：清快照，finish 回调；错误文案仍走模板路径而不是另生成。
	sig.Set("abcd")
	tt.Frame()
	fiSettle(tt)
	inst.Submit()
	tt.Frame()
	if finish != 1 || failed != 1 {
		t.Fatalf("Submit 成功回调计数不对: finish=%d failed=%d", finish, failed)
	}
	if inst.GetFieldError("字段") != "" || inst.GetFieldsError()["字段"] != "" || tt.HasText(want) {
		t.Fatalf("Submit 成功后快照/显示应清: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
	}
}

// ---------- 9) onBlur / 逐项 onChange 覆盖走同一模板结果 ----------

func TestFormValidateMessagesOnBlurAndPerItemTriggerPaths(t *testing.T) {
	inst := ant.NewFormInstance()
	sigBlur, sigLive := ui.NewSignal("a"), ui.NewSignal("abc")
	tt := frmMount(t, 660, 460, "", func() {
		ant.FormItem("失焦字段", func() {
			ant.TextInput(sigBlur, ant.Placeholder("失焦输入"))
		}, ant.FormItemValueBinding(sigBlur.Get, sigBlur.Set),
			ant.FormItemRules(ant.FormRule{MinLen: 3}))
		ant.FormItem("实时字段", func() {
			ant.TextInput(sigLive, ant.Placeholder("实时输入"))
		}, ant.FormItemValueBinding(sigLive.Get, sigLive.Set),
			ant.FormItemRules(ant.FormRule{MinLen: 3}), ant.FormItemValidateTriggerOnChange())
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur(),
		ant.FormValidateMessages(map[string]string{"string.min": "B:${label}:${min}"}))
	defer tt.Close()
	const wantBlur, wantLive = "B:失焦字段:3", "B:实时字段:3"

	if tt.HasText(wantBlur) || tt.HasText(wantLive) {
		t.Fatalf("初始不应误触发: texts=%v", tt.Texts())
	}
	if err := tt.Click("失焦字段"); err != nil {
		t.Fatalf("点击失焦字段 label 失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "失焦字段" {
		t.Fatalf("聚焦后焦点应在失焦字段: %q", got)
	}
	if tt.HasText(wantBlur) {
		t.Fatalf("仅聚焦不应触发 onBlur 错误: texts=%v", tt.Texts())
	}
	// 点击另一字段 label 让焦点真实离开失焦字段 runEl；失焦评估应使用同一
	// 模板，并写控制器快照（同时会聚焦实时字段的输入控件）。
	if err := tt.Click("实时字段"); err != nil {
		t.Fatalf("点击实时字段 label 失败: %v", err)
	}
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(wantBlur) || inst.GetFieldError("失焦字段") != wantBlur {
		t.Fatalf("onBlur 应显示/写入同一模板结果: err=%q texts=%v", inst.GetFieldError("失焦字段"), tt.Texts())
	}
	if f := fxField(t, tt, "失焦字段"); !f.Invalid || f.Description != wantBlur {
		t.Fatalf("onBlur 错误态 Invalid/Description 不对: %+v", f)
	}

	// Form onBlur 内的逐项 onChange 覆盖：值变化立即显示，不等失焦。
	sigLive.Set("a")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(wantLive) || frmTextCount(tt, wantLive) != 1 {
		t.Fatalf("逐项 onChange 覆盖应实时显示模板结果: texts=%v", tt.Texts())
	}
	if f := fxField(t, tt, "实时字段"); !f.Invalid || f.Description != wantLive {
		t.Fatalf("逐项 onChange 错误态 Invalid/Description 不对: %+v", f)
	}
	if !tt.HasText(wantBlur) {
		t.Fatalf("逐项 onChange 不应清除其它字段已有 onBlur 错误: texts=%v", tt.Texts())
	}
}

// ---------- 10) 最后者胜 / nil、空 map 清除 / map 拷贝隔离 ----------

func TestFormValidateMessagesLastWinsNilClearAndMapCopy(t *testing.T) {
	run := func(t *testing.T, opts ...ant.FormOption) (*ui.Tester, *ant.FormInstance) {
		t.Helper()
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		base := []ant.FormOption{ant.FormController(inst)}
		base = append(base, opts...)
		tt := frmMount(t, 660, 240, "", func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("选项输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired())
		}, base...)
		return tt, inst
	}
	check := func(t *testing.T, opts []ant.FormOption, want string) {
		t.Helper()
		tt, inst := run(t, opts...)
		defer tt.Close()
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", want)
	}
	t.Run("LastWins", func(t *testing.T) {
		check(t, []ant.FormOption{
			ant.FormValidateMessages(map[string]string{"required": "OLD:${label}"}),
			ant.FormValidateMessages(map[string]string{"required": "NEW:${label}"}),
		}, "NEW:字段")
	})
	t.Run("NilClears", func(t *testing.T) {
		check(t, []ant.FormOption{
			ant.FormValidateMessages(map[string]string{"required": "OLD:${label}"}),
			ant.FormValidateMessages(nil),
		}, "此项为必填项")
	})
	t.Run("EmptyMapClears", func(t *testing.T) {
		check(t, []ant.FormOption{
			ant.FormValidateMessages(map[string]string{"required": "OLD:${label}"}),
			ant.FormValidateMessages(map[string]string{}),
		}, "此项为必填项")
	})
	t.Run("NilThenNew", func(t *testing.T) {
		check(t, []ant.FormOption{
			ant.FormValidateMessages(map[string]string{"required": "OLD:${label}"}),
			ant.FormValidateMessages(nil),
			ant.FormValidateMessages(map[string]string{"required": "AFTER_NIL:${label}"}),
		}, "AFTER_NIL:字段")
	})
	t.Run("MapCopiedAtOptionApply", func(t *testing.T) {
		msgs := map[string]string{"required": "COPY:${label}"}
		tt, inst := run(t, ant.FormValidateMessages(msgs))
		defer tt.Close()
		// 挂载后外部修改原 map（值改动 + 新增键）不得影响已构建 Form。
		msgs["required"] = "MUTATED:${label}"
		msgs["default"] = "MUTATED_DEFAULT"
		fvmSubmit(t, tt, inst)
		fvmWant(t, tt, inst, "字段", "COPY:字段")
	})
}

// ---------- 11) 两个 Form 模板隔离 ----------

func TestFormValidateMessagesFormIsolation(t *testing.T) {
	instL, instR := ant.NewFormInstance(), ant.NewFormInstance()
	sigL, sigR := ui.NewSignal(""), ui.NewSignal("")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill), s.Gap(12)).Children(func() {
			ant.Form(func() {
				ant.FormItem("左字段", func() {
					ant.TextInput(sigL, ant.Placeholder("左输入"))
				}, ant.FormItemValueBinding(sigL.Get, sigL.Set), ant.FormItemRequired())
			}, ant.FormController(instL), ant.FormValidateMessages(map[string]string{"required": "L:${label}"}))
			ant.Form(func() {
				ant.FormItem("右字段", func() {
					ant.TextInput(sigR, ant.Placeholder("右输入"))
				}, ant.FormItemValueBinding(sigR.Get, sigR.Set), ant.FormItemRequired())
			}, ant.FormController(instR), ant.FormValidateMessages(map[string]string{"required": "R:${label}"}))
		})
	}, 660, 460)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	instL.Submit()
	instR.Submit()
	tt.Frame()
	fiSettle(tt)
	if instL.GetFieldError("左字段") != "L:左字段" || instR.GetFieldError("右字段") != "R:右字段" {
		t.Fatalf("两 Form 模板应互不串扰: left=%q right=%q", instL.GetFieldError("左字段"), instR.GetFieldError("右字段"))
	}
	if !tt.HasText("L:左字段") || !tt.HasText("R:右字段") {
		t.Fatalf("两 Form 应分别显示各自模板结果: texts=%v", tt.Texts())
	}
	if tt.HasText("R:左字段") || tt.HasText("L:右字段") {
		t.Fatalf("模板结果不应交叉串到另一 Form: texts=%v", tt.Texts())
	}
}

// ---------- 12) Dynamic FormItem 重建仍用所在 Form 的模板快照 ----------

func TestFormValidateMessagesDynamicFormItemRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("abc")
	tt := frmMount(t, 660, 340, "", func() {
		ui.Dynamic(func() {
			opts := []ant.FormItemOption{ant.FormItemValueBinding(sig.Get, sig.Set)}
			if stage.Get() == 1 {
				opts = append(opts, ant.FormItemRules(ant.FormRule{MinLen: 3}))
			}
			ant.FormItem("动态字段", func() {
				ant.TextInput(sig, ant.Placeholder("动态校验输入"))
			}, opts...)
		})
	}, ant.FormValidateMessages(map[string]string{"string.min": "D:${label}:${min}"}))
	defer tt.Close()
	const want = "D:动态字段:3"
	if tt.HasText(want) {
		t.Fatalf("初始无规则不应显示错误: texts=%v", tt.Texts())
	}
	sig.Set("a")
	tt.Frame()
	fiSettle(tt)
	if tt.HasText(want) {
		t.Fatalf("stage0 无规则不应显示模板错误: texts=%v", tt.Texts())
	}
	stage.Set(1)
	tt.Frame()
	// 重建后值仍为 "a"；再改一次值触发 touched/onChange。
	sig.Set("x")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(want) || frmTextCount(tt, want) != 1 {
		t.Fatalf("Dynamic 重建后应仍使用所在 Form 的模板: texts=%v", tt.Texts())
	}
	if f := fxField(t, tt, "动态字段"); !f.Invalid || f.Description != want {
		t.Fatalf("Dynamic 重建错误态 Invalid/Description 不对: %+v", f)
	}
	stage.Set(2)
	tt.Frame()
	fiSettle(tt)
	if tt.HasText(want) {
		t.Fatalf("Dynamic 移除规则后错误应消失: texts=%v", tt.Texts())
	}
}

// ---------- 13) 局部主题重建（Light→Dark→Compact）仍用模板快照 ----------

func TestFormValidateMessagesThemeRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("abc")
	tt := frmMount(t, 660, 360, "", func() {
		ui.Dynamic(func() {
			var tok *ant.AntToken
			switch stage.Get() {
			case 1:
				tok = ant.Dark()
			case 2:
				tok = ant.Light(ant.WithDensity(ant.Compact))
			default:
				tok = ant.Light()
			}
			ant.Sub(tok).Children(func() {
				ant.FormItem("主题字段", func() {
					ant.TextInput(sig, ant.Placeholder("主题校验输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRules(ant.FormRule{MinLen: 3}))
			})
		})
	}, ant.FormValidateMessages(map[string]string{"string.min": "T:${label}:${min}"}))
	defer tt.Close()
	const want = "T:主题字段:3"
	check := func(t *testing.T, name, val string) {
		t.Helper()
		sig.Set(val)
		tt.Frame()
		fiSettle(tt)
		if !tt.HasText(want) || frmTextCount(tt, want) != 1 {
			t.Fatalf("%s 主题重建后应显示同一模板结果: texts=%v", name, tt.Texts())
		}
		if f := fxField(t, tt, "主题字段"); !f.Invalid || f.Description != want {
			t.Fatalf("%s 主题重建错误态 Invalid/Description 不对: %+v", name, f)
		}
	}
	stage.Set(1)
	tt.Frame()
	check(t, "Dark", "a")
	stage.Set(2)
	tt.Frame()
	check(t, "Compact", "x")
}

// ---------- 14) 整个 Form 重建换模板，旧模板/旧错误不残留 ----------

func TestFormValidateMessagesWholeFormRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("abc")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				tpl := map[string]string{"string.min": "T0:${label}:${min}"}
				if stage.Get() == 1 {
					tpl = map[string]string{"string.min": "T1:${label}:${min}"}
				} else if stage.Get() == 2 {
					tpl = nil
				}
				ant.Form(func() {
					ant.FormItem("重建字段", func() {
						ant.TextInput(sig, ant.Placeholder("重建校验输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRules(ant.FormRule{MinLen: 3}))
				}, ant.FormValidateMessages(tpl))
			})
		})
	}, 660, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	const want0, want1 = "T0:重建字段:3", "T1:重建字段:3"

	sig.Set("a")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(want0) || frmTextCount(tt, want0) != 1 {
		t.Fatalf("stage0 应显示模板 T0: texts=%v", tt.Texts())
	}
	stage.Set(1)
	tt.Frame()
	if tt.HasText(want0) {
		t.Fatalf("整 Form 重建后不应残留旧模板结果: texts=%v", tt.Texts())
	}
	sig.Set("x") // 新 Form touched 重置；再次值变化触发校验
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText(want1) || frmTextCount(tt, want1) != 1 || tt.HasText(want0) {
		t.Fatalf("整 Form 重建应换新模板 T1: texts=%v", tt.Texts())
	}
	stage.Set(2)
	tt.Frame()
	sig.Set("y")
	tt.Frame()
	fiSettle(tt)
	if tt.HasText(want1) || !tt.HasText("至少 3 个字符") {
		t.Fatalf("整 Form 重建为 nil 模板应回退旧 Locale: texts=%v", tt.Texts())
	}
}

// ---------- 15) 自定义 Locale 不被插值；空模板回退到该 Locale ----------

func TestFormValidateMessagesLocaleFieldsNotInterpolatedAndFallback(t *testing.T) {
	ant.SetLocale(ant.DefaultLocale())
	defer ant.SetLocale(ant.DefaultLocale())
	l := ant.DefaultLocale()
	l.FormRequired = "LOC_REQ:${label}"
	l.FormMinLenFormat = "LOC_MIN:%d:${label}"
	l.FormMaxLenFormat = "LOC_MAX:%d:${label}"
	l.FormPattern = "LOC_PAT:${label}"
	l.FormCheck = "LOC_CHECK:${label}"
	ant.SetLocale(l)

	inst := ant.NewFormInstance()
	sigReq, sigMin, sigPat := ui.NewSignal(""), ui.NewSignal("a"), ui.NewSignal("abc")
	tt := frmMount(t, 660, 520, "", func() {
		ant.FormItem("必填", func() {
			ant.TextInput(sigReq, ant.Placeholder("本地必填输入"))
		}, ant.FormItemValueBinding(sigReq.Get, sigReq.Set), ant.FormItemRequired())
		ant.FormItem("最短", func() {
			ant.TextInput(sigMin, ant.Placeholder("本地最短输入"))
		}, ant.FormItemValueBinding(sigMin.Get, sigMin.Set), ant.FormItemRules(ant.FormRule{MinLen: 3}))
		ant.FormItem("模式", func() {
			ant.TextInput(sigPat, ant.Placeholder("本地模式输入"))
		}, ant.FormItemValueBinding(sigPat.Get, sigPat.Set), ant.FormItemRules(ant.FormRule{Pattern: regexp.MustCompile(`^\d+$`)}))
	}, ant.FormController(inst), ant.FormValidateMessages(map[string]string{
		// required/string.min 留空（或纯空白）→ 回退旧 Locale；pattern 用模板。
		"required": " \t", "string.min": "", "pattern": "PAT:${label}:${pattern}",
	}))
	defer tt.Close()
	inst.Submit()
	tt.Frame()
	fiSettle(tt)

	// 旧 Locale 字段原样使用：里面的 ${label} 不被解析（只有 Message/模板解析变量）。
	if got := inst.GetFieldError("必填"); got != "LOC_REQ:${label}" || frmTextCount(tt, "LOC_REQ:${label}") != 1 {
		t.Fatalf("required 空模板应回退自定义 Locale 原文（不解析变量）: err=%q texts=%v", got, tt.Texts())
	}
	if got := inst.GetFieldError("最短"); got != "LOC_MIN:3:${label}" || frmTextCount(tt, "LOC_MIN:3:${label}") != 1 {
		t.Fatalf("string.min 空模板应回退自定义 Locale 原文（%%d 仍格式化）: err=%q texts=%v", got, tt.Texts())
	}
	// 非空模板仍优先于 Locale，并展开 label/pattern。
	if got := inst.GetFieldError("模式"); got != "PAT:模式:/^\\d+$/" {
		t.Fatalf("pattern 模板应优先且展开变量: err=%q texts=%v", got, tt.Texts())
	}
	if tt.HasText("LOC_PAT:") {
		t.Fatalf("已提供 pattern 模板不应同时显示 Locale 原文: texts=%v", tt.Texts())
	}
}

// ---------- 16) 无 getter/无规则/Disabled 不因新选项误触发 ----------

func TestFormValidateMessagesNoGetterNoRulesAndDisabledNoFalseTrigger(t *testing.T) {
	t.Run("NoGetterAndNoRules", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("abc")
		tt := frmMount(t, 660, 360, "", func() {
			ant.FormItem("无取值", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("无取值输入"))
			}, ant.FormItemRequired())
			ant.FormItem("无规则", func() {
				ant.TextInput(sig, ant.Placeholder("无规则输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set))
		}, ant.FormController(inst), ant.FormValidateMessages(map[string]string{
			"required": "R:${label}", "string.min": "MIN:${label}:${min}", "default": "DEF:${label}",
		}))
		defer tt.Close()
		inst.Submit()
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("无取值") != "" || tt.HasText("R:无取值") {
			t.Fatalf("无 getter 字段不应因模板误触发校验: err=%q texts=%v", inst.GetFieldError("无取值"), tt.Texts())
		}
		sig.Set("")
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("无规则") != "" || tt.HasText("R:无规则") || tt.HasText("MIN:无规则") || tt.HasText("DEF:无规则") {
			t.Fatalf("无规则字段不应因模板误触发校验: err=%q texts=%v", inst.GetFieldError("无规则"), tt.Texts())
		}
	})

	t.Run("DisabledDoesNotFalseTriggerOnBlur", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("a")
		tt := frmMount(t, 660, 300, "", func() {
			ant.FormItem("禁用", func() {
				ant.TextInput(sig, ant.Placeholder("禁用校验输入"), ant.Disabled(true))
			}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRules(ant.FormRule{MinLen: 3}))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur(),
			ant.FormValidateMessages(map[string]string{"string.min": "MIN:${label}:${min}"}))
		defer tt.Close()
		// 点空白/点击禁用行都不能让不可聚焦的 Disabled 字段产生失焦校验错误。
		tt.ClickAt(ui.Point{X: 640, Y: 240})
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("禁用") != "" || tt.HasText("MIN:禁用:3") {
			t.Fatalf("Disabled 字段不应因模板误触发 onBlur 校验: err=%q texts=%v", inst.GetFieldError("禁用"), tt.Texts())
		}
		if f := frmInputByPlaceholder(t, tt, "禁用校验输入"); !f.Disabled {
			t.Fatalf("禁用输入应保持 Disabled Access: %+v", f)
		}
	})
}

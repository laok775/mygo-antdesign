package ant_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- R19 requiredMark helpers (frm prefix) ----------

func frmMount(t *testing.T, w, h float32, density ant.Density, items func(), opts ...ant.FormOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light(ant.WithDensity(density)))
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ant.Form(items, opts...)
		})
	}, w, h)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	return tt
}

func frmFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("未找到可见文本 %q；texts=%v", text, tt.Texts())
	}
	return r
}

func frmTextCount(tt *ui.Tester, text string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == text {
			n++
		}
	}
	return n
}

func frmAccessContains(tt *ui.Tester, sub string) bool {
	if sub == "" {
		return false
	}
	for _, a := range tt.AccessAll() {
		for _, v := range []string{a.Name, a.Value, a.Description, a.Placeholder, a.RoleDescription} {
			if strings.Contains(v, sub) {
				return true
			}
		}
	}
	return false
}

func frmInputByPlaceholder(t *testing.T, tt *ui.Tester, placeholder string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTextField && a.Placeholder == placeholder && a.Bounds.W > 0 && a.Bounds.H > 0 {
			return a
		}
	}
	t.Fatalf("未找到占位符 %q 的可见文本框", placeholder)
	return ui.AccessInfo{}
}

// frmDarkest 返回 rect 内最暗像素的 RGB 和（越小越深）：用于比较 label 正文色与
// 弱色 optional 文案（弱色应明显更亮）。
func frmDarkest(tt *ui.Tester, r ui.Rect) int {
	im := tt.Image()
	b := im.Bounds()
	x0, y0 := int(r.X), int(r.Y)
	x1, y1 := int(r.X+r.W+0.999), int(r.Y+r.H+0.999)
	if x0 < b.Min.X {
		x0 = b.Min.X
	}
	if y0 < b.Min.Y {
		y0 = b.Min.Y
	}
	if x1 > b.Max.X {
		x1 = b.Max.X
	}
	if y1 > b.Max.Y {
		y1 = b.Max.Y
	}
	best := 1 << 30
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			r8, g8, b8, _ := im.At(x, y).RGBA()
			sum := int(r8>>8) + int(g8>>8) + int(b8>>8)
			if sum < best {
				best = sum
			}
		}
	}
	return best
}

func frmNoStarTexts(tt *ui.Tester) []string {
	var out []string
	for _, s := range tt.Texts() {
		if s != "*" {
			out = append(out, s)
		}
	}
	return out
}

// ---------- 1) 默认 / 显式 Asterisk / 非法值 / nil：整图逐像素不变 ----------

func TestFormRequiredMarkDefaultExplicitInvalidPixelsUnchanged(t *testing.T) {
	type variant struct {
		name string
		opts []ant.FormOption
	}
	variants := []variant{
		{"Default", nil},
		{"ExplicitAsterisk", []ant.FormOption{ant.FormRequiredMark(ant.FormRequiredMarkAsterisk)}},
		{"InvalidNegative", []ant.FormOption{ant.FormRequiredMark(ant.FormRequiredMarkKind(-7))}},
		{"InvalidHigh", []ant.FormOption{ant.FormRequiredMark(ant.FormRequiredMarkKind(77))}},
		{"NilIgnored", []ant.FormOption{nil, ant.FormRequiredMark(ant.FormRequiredMarkAsterisk), nil}},
	}
	build := func(t *testing.T, extra []ant.FormOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		opts := []ant.FormOption{ant.FormLayout(ant.FormLayoutHorizontal)}
		opts = append(opts, extra...)
		tt := frmMount(t, 660, 480, "", func() {
			ant.FormItem("必填字段", func() {
				ant.TextInput(sig, ant.Placeholder("像素输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "必填错误"}),
				ant.FormItemRequired(), ant.FormItemHelp("像素帮助"), ant.FormItemExtra("像素补充"),
				ant.FormItemTooltip("像素提示"))
			ant.FormItem("规则字段", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("规则输入"))
			}, ant.FormItemRules(ant.FormRule{Required: true, Message: "规则错误"}))
		}, opts...)
		return tt, sig
	}
	base, baseSig := build(t, nil)
	defer base.Close()
	base.Frame()
	for _, tc := range variants[1:] {
		tt, sig := build(t, tc.opts)
		if !fiSamePixels(base.Image(), tt.Image()) {
			t.Fatalf("%s 初始整图应与默认逐字节一致", tc.name)
		}
		if !slices.Equal(base.Texts(), tt.Texts()) || len(base.AccessAll()) != len(tt.AccessAll()) || ftxButtonCount(tt) != ftxButtonCount(base) {
			t.Fatalf("%s 初始文本/可访问节点/按钮应与默认一致: texts=%v/%v access=%d/%d buttons=%d/%d", tc.name, base.Texts(), tt.Texts(), len(base.AccessAll()), len(tt.AccessAll()), ftxButtonCount(base), ftxButtonCount(tt))
		}
		// 动态错误态也保持一致（明确不是「仅初始帧巧合」）。
		baseSig.Set("")
		sig.Set("")
		fiSettle(base)
		fiSettle(tt)
		if !fiSamePixels(base.Image(), tt.Image()) {
			t.Fatalf("%s 错误态整图应与默认逐字节一致", tc.name)
		}
		baseSig.Set("x")
		sig.Set("x")
		fiSettle(base)
		fiSettle(tt)
		tt.Close()
	}
	if frmTextCount(base, "*") != 1 {
		t.Fatalf("默认 Asterisk 应仅 FormItemRequired 显示一颗星: texts=%v", base.Texts())
	}
	if base.HasText("（可选）") {
		t.Fatal("默认 Asterisk 不应显示可选文案")
	}
}

// ---------- 2) 最后调用胜出 / nil / 多 Form 隔离 ----------

func TestFormRequiredMarkLastWinsNilAndFormIsolation(t *testing.T) {
	build := func(t *testing.T, opts ...ant.FormOption) *ui.Tester {
		t.Helper()
		return frmMount(t, 420, 360, "", func() {
			ant.FormItem("必填项", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("必填输入")) }, ant.FormItemRequired())
			ant.FormItem("规则项", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("规则输入")) }, ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
			ant.FormItem("普通项", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("普通输入")) })
		}, opts...)
	}

	t.Run("OptionalThenHidden", func(t *testing.T) {
		tt := build(t, ant.FormRequiredMark(ant.FormRequiredMarkOptional), nil, ant.FormRequiredMark(ant.FormRequiredMarkHidden))
		defer tt.Close()
		if frmTextCount(tt, "*") != 0 || frmTextCount(tt, "（可选）") != 0 || tt.HasText("（可选）") {
			t.Fatalf("最后 Hidden 应隐藏全部星号/可选文案: texts=%v", tt.Texts())
		}
	})
	t.Run("HiddenNilOptional", func(t *testing.T) {
		tt := build(t, ant.FormRequiredMark(ant.FormRequiredMarkHidden), nil, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if frmTextCount(tt, "*") != 2 || frmTextCount(tt, "（可选）") != 1 {
			t.Fatalf("最后 Optional 应给 必填项+规则项 星号、普通项可选文案: texts=%v", tt.Texts())
		}
	})
	t.Run("OptionalThenInvalidNormalizesAsterisk", func(t *testing.T) {
		tt := build(t, ant.FormRequiredMark(ant.FormRequiredMarkOptional), ant.FormRequiredMark(ant.FormRequiredMarkKind(-1)))
		defer tt.Close()
		if frmTextCount(tt, "*") != 1 || tt.HasText("（可选）") {
			t.Fatalf("Optional 后非法值应归一为 Asterisk（仅 FormItemRequired 星号、无 optional）: texts=%v", tt.Texts())
		}
	})
	t.Run("OptionalThenAsterisk", func(t *testing.T) {
		tt := build(t, ant.FormRequiredMark(ant.FormRequiredMarkOptional), ant.FormRequiredMark(ant.FormRequiredMarkAsterisk))
		defer tt.Close()
		if frmTextCount(tt, "*") != 1 || tt.HasText("（可选）") {
			t.Fatalf("Optional 后显式 Asterisk 应回默认: texts=%v", tt.Texts())
		}
	})

	t.Run("TwoFormsIsolated", func(t *testing.T) {
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill), s.Gap(12)).Children(func() {
				ant.Form(func() {
					ant.FormItem("左必填", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("左必填输入")) }, ant.FormItemRequired())
					ant.FormItem("左可选", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("左可选输入")) })
				}, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
				ant.Form(func() {
					ant.FormItem("右必填", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("右必填输入")) }, ant.FormItemRequired())
					ant.FormItem("右规则", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("右规则输入")) }, ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
				}, ant.FormRequiredMark(ant.FormRequiredMarkHidden))
			})
		}, 660, 420)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
			t.Fatalf("两 Form 标记应各自独立（左 1 星+1 可选，右 Hidden 全无）: texts=%v", tt.Texts())
		}
		if frmAccessContains(tt, "（可选）") {
			t.Fatal("可选文案应视觉-only")
		}
	})
}

// ---------- 3) 三态 × Required 来源 × 三布局矩阵 ----------

func TestFormRequiredMarkThreeStatesRequiredSourcesAndLayouts(t *testing.T) {
	states := []struct {
		name string
		kind ant.FormRequiredMarkKind
	}{
		{"Asterisk", ant.FormRequiredMarkAsterisk},
		{"Optional", ant.FormRequiredMarkOptional},
		{"Hidden", ant.FormRequiredMarkHidden},
	}
	layouts := []struct {
		name string
		k    ant.FormLayoutKind
	}{{"Vertical", ant.FormLayoutVertical}, {"Horizontal", ant.FormLayoutHorizontal}, {"Inline", ant.FormLayoutInline}}
	for _, state := range states {
		for _, itemReq := range []bool{false, true} {
			for _, ruleReq := range []bool{false, true} {
				for _, layout := range layouts {
					name := fmt.Sprintf("%s/itemReq=%v/ruleReq=%v/%s", state.name, itemReq, ruleReq, layout.name)
					t.Run(name, func(t *testing.T) {
						opts := []ant.FormItemOption{}
						if itemReq {
							opts = append(opts, ant.FormItemRequired())
						}
						if ruleReq {
							opts = append(opts, ant.FormItemRules(ant.FormRule{Required: true, Message: "矩阵必填"}))
						}
						tt := frmMount(t, 420, 300, "", func() {
							ant.FormItem("字段", func() {
								ant.TextInput(ui.NewSignal(""), ant.Placeholder("矩阵输入"))
							}, opts...)
						}, ant.FormLayout(layout.k), ant.FormRequiredMark(state.kind))
						defer tt.Close()

						wantStar := false
						wantOptional := false
						switch state.kind {
						case ant.FormRequiredMarkAsterisk:
							wantStar = itemReq
						case ant.FormRequiredMarkOptional:
							wantStar = itemReq || ruleReq
							wantOptional = !wantStar
						case ant.FormRequiredMarkHidden:
							wantStar = false
							wantOptional = false
						}
						if got, want := frmTextCount(tt, "*"), map[bool]int{false: 0, true: 1}[wantStar]; got != want {
							t.Fatalf("星号数量=%d want %d texts=%v", got, want, tt.Texts())
						}
						if got, want := frmTextCount(tt, "（可选）"), map[bool]int{false: 0, true: 1}[wantOptional]; got != want {
							t.Fatalf("可选文案数量=%d want %d texts=%v", got, want, tt.Texts())
						}
						label := frmFind(t, tt, "字段")
						if wantStar {
							star := frmFind(t, tt, "*")
							if !(star.X < label.X) || fexOverlap(star, label) {
								t.Fatalf("星号应在 label 之前且不重叠: star=%+v label=%+v", star, label)
							}
						}
						if wantOptional {
							opt := frmFind(t, tt, "（可选）")
							if opt.X < label.X+label.W-0.5 || fexOverlap(opt, label) {
								t.Fatalf("可选文案应在 label 之后且不重叠: label=%+v opt=%+v", label, opt)
							}
						}
						if frmAccessContains(tt, "（可选）") {
							t.Fatalf("可选文案视觉-only，不应进入任何读屏 Name/Description/Value: %+v", tt.AccessAll())
						}
						field := frmInputByPlaceholder(t, tt, "矩阵输入")
						if field.Name != "字段" {
							t.Fatalf("控件可访问名应始终为 label（可选文案不污染）: %q", field.Name)
						}
						if strings.Contains(field.Description, "（可选）") {
							t.Fatalf("控件 Description 不应包含可选文案: %q", field.Description)
						}
						hasColon := tt.HasText(":")
						if wantColon := layout.k == ant.FormLayoutHorizontal; hasColon != wantColon {
							t.Fatalf("冒号显示=%v want %v texts=%v", hasColon, wantColon, tt.Texts())
						}
						if layout.k == ant.FormLayoutHorizontal {
							colon := frmFind(t, tt, ":")
							if colon.X < label.X+label.W-0.5 || fexOverlap(colon, label) {
								t.Fatalf("水平冒号应在 label/optional 之后: label=%+v opt=%v colon=%+v", label, tt.HasText("（可选）"), colon)
							}
						}
						if field.Bounds.Y < 0 || field.Bounds.Y+field.Bounds.H > 301 {
							t.Fatalf("控件越出测试窗口: %+v", field.Bounds)
						}
					})
				}
			}
		}
	}
}

// ---------- 4) Optional 弱色/间距/AccessHidden/读屏名 ----------

func TestFormRequiredMarkOptionalVisualStyleAndA11y(t *testing.T) {
	for _, dc := range []struct {
		name    string
		density ant.Density
		font    float32
		space   float32
	}{{"Standard", "", 14, 4}, {"Compact", ant.Compact, 13, 3}} {
		t.Run(dc.name, func(t *testing.T) {
			tt := frmMount(t, 480, 300, dc.density, func() {
				ant.FormItem("常用收货地址", func() {
					ant.TextInput(ui.NewSignal(""), ant.Placeholder("可选输入"))
				})
			}, ant.FormRequiredMark(ant.FormRequiredMarkOptional), ant.FormLayout(ant.FormLayoutVertical))
			defer tt.Close()
			label := frmFind(t, tt, "常用收货地址")
			opt := frmFind(t, tt, "（可选）")
			if label.W < 6*dc.font-0.5 {
				t.Fatalf("%s label 应完整显示 %v DIP, got %+v", dc.name, 6*dc.font, label)
			}
			if opt.W < 4*dc.font-0.5 {
				t.Fatalf("%s 可选文案应完整显示 %v DIP, got %+v", dc.name, 4*dc.font, opt)
			}
			if gap := opt.X - (label.X + label.W); gap < dc.space-0.6 || gap > dc.space+0.6 {
				t.Fatalf("%s label 与可选文案间距应=t.Space(1)=%v: gap=%.3f label=%+v opt=%+v", dc.name, dc.space, gap, label, opt)
			}
			if fexAbsFloat(opt.H-label.H) > 0.6 || fexAbsFloat(opt.Y-label.Y) > 0.6 {
				t.Fatalf("%s 可选文案应与 label 同字号/行高并对齐: label=%+v opt=%+v", dc.name, label, opt)
			}
			// 弱色：optional 的最暗像素应明显浅于正文 label。
			dl, do := frmDarkest(tt, label), frmDarkest(tt, opt)
			if do <= dl+30 {
				t.Fatalf("%s 可选文案应为弱色（最暗 RGB 和 %d）明显浅于 label（%d）", dc.name, do, dl)
			}
			if frmAccessContains(tt, "（可选）") {
				t.Fatalf("%s 可选文案必须 AccessHidden，不得进入读屏 Name/Description/Value: %+v", dc.name, tt.AccessAll())
			}
			field := frmInputByPlaceholder(t, tt, "可选输入")
			if field.Name != "常用收货地址" {
				t.Fatalf("%s 控件名应仍为 label: %q", dc.name, field.Name)
			}
			if field.Description != "" {
				t.Fatalf("%s 非必填 optional 不应改控件 Description: %q", dc.name, field.Description)
			}
			if !tt.HasText("（可选）") {
				t.Fatalf("%s 可选文案应可见（仅对读屏隐藏）: texts=%v", dc.name, tt.Texts())
			}
		})
	}
}

// ---------- 5) 空/纯空白 label 策略 ----------

func TestFormRequiredMarkEmptyAndWhitespaceLabelPolicy(t *testing.T) {
	t.Run("OptionalEmptyNonRequired", func(t *testing.T) {
		tt := frmMount(t, 360, 240, "", func() {
			ant.FormItem("", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("空标签输入"), ant.AriaLabel("空标签控件"))
			})
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if tt.HasText("（可选）") || frmTextCount(tt, "*") != 0 {
			t.Fatalf("空 label 非必填不应追加可选文案/星号: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "空标签控件"); fa.Name != "空标签控件" {
			t.Fatalf("空 label 控件可访问名应保持既有回退: %+v", fa)
		}
	})
	t.Run("OptionalEmptyRequired", func(t *testing.T) {
		tt := frmMount(t, 360, 240, "", func() {
			ant.FormItem("", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("空标签必填输入")) }, ant.FormItemRequired())
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if frmTextCount(tt, "*") != 1 || tt.HasText("（可选）") {
			t.Fatalf("空 label 必填仍按必填规则显示星号且不显示可选文案: texts=%v", tt.Texts())
		}
	})
	t.Run("OptionalWhitespace", func(t *testing.T) {
		tt := frmMount(t, 360, 240, "", func() {
			ant.FormItem(" \t ", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("空白标签输入")) })
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if tt.HasText("（可选）") {
			t.Fatalf("仅空白 label 不应显示可选文案: texts=%v", tt.Texts())
		}
	})
	t.Run("OptionalEmptyWithTooltip", func(t *testing.T) {
		tt := frmMount(t, 420, 240, "", func() {
			ant.FormItem("", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("空提示输入"), ant.AriaLabel("空提示控件"))
			}, ant.FormItemTooltip("空字段提示"))
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional), ant.FormLayout(ant.FormLayoutHorizontal))
		defer tt.Close()
		if tt.HasText("（可选）") || frmTextCount(tt, "*") != 0 {
			t.Fatalf("空 label + tooltip 不应显示可选文案/星号: texts=%v", tt.Texts())
		}
		btn := ftxButton(t, tt, "字段说明")
		if btn.Description != "空字段提示" {
			t.Fatalf("空 label tooltip 按钮名回退/Description 不对: %+v", btn)
		}
		if fa := fxField(t, tt, "空提示控件"); fa.Name != "空提示控件" {
			t.Fatalf("AriaLabel 应继续优先作控件名: %+v", fa)
		}
	})
	t.Run("HiddenEmptyRequiredWithTooltip", func(t *testing.T) {
		tt := frmMount(t, 420, 240, "", func() {
			ant.FormItem("", func() {
				ant.TextInput(ui.NewSignal(""), ant.Placeholder("隐藏空输入"), ant.AriaLabel("隐藏空控件"))
			}, ant.FormItemRequired(), ant.FormItemTooltip("隐藏空提示"))
		}, ant.FormRequiredMark(ant.FormRequiredMarkHidden), ant.FormLayout(ant.FormLayoutHorizontal))
		defer tt.Close()
		if frmTextCount(tt, "*") != 0 || tt.HasText("（可选）") {
			t.Fatalf("Hidden 空 label 必填不应显示星号/可选文案: texts=%v", tt.Texts())
		}
		if btn := ftxButton(t, tt, "字段说明"); btn.Description != "隐藏空提示" {
			t.Fatalf("Hidden 空 label tooltip 应保留: %+v", btn)
		}
	})
}

// ---------- 6) Hidden：校验/提交/Invalid/RoleAlert/错误快照/静态错误不变 ----------

func TestFormRequiredMarkHiddenValidationSubmitAndInvalidUnchanged(t *testing.T) {
	type runResult struct {
		tt      *ui.Tester
		inst    *ant.FormInstance
		sigReq  *ui.Signal[string]
		sigRule *ui.Signal[string]
		finish  int
		failed  int
	}
	run := func(t *testing.T, mark ant.FormRequiredMarkKind) *runResult {
		t.Helper()
		inst := ant.NewFormInstance()
		sigReq, sigRule := ui.NewSignal(""), ui.NewSignal("")
		r := &runResult{inst: inst, sigReq: sigReq, sigRule: sigRule}
		r.tt = frmMount(t, 660, 460, "", func() {
			ant.FormItem("必填", func() {
				ant.TextInput(sigReq, ant.Placeholder("必填输入"))
			}, ant.FormItemValueBinding(sigReq.Get, sigReq.Set),
				ant.FormItemRequired(), ant.FormItemRules(ant.FormRule{Required: true, Message: "必填错误"}),
				ant.FormItemHelp("必填帮助"), ant.FormItemExtra("必填补充"))
			ant.FormItem("规则", func() {
				ant.TextInput(sigRule, ant.Placeholder("规则输入"))
			}, ant.FormItemValueBinding(sigRule.Get, sigRule.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
			ant.FormItem("静态", func() {
				ant.TextInput(ui.NewSignal("s"), ant.Placeholder("静态输入"))
			}, ant.FormItemErrorText("静态错误"))
		}, ant.FormController(inst), ant.FormLayout(ant.FormLayoutHorizontal),
			ant.FormRequiredMark(mark),
			ant.FormOnFinish(func() { r.finish++ }),
			ant.FormOnFinishFailed(func() { r.failed++ }))
		return r
	}

	ast := run(t, ant.FormRequiredMarkAsterisk)
	defer ast.tt.Close()
	hid := run(t, ant.FormRequiredMarkHidden)
	defer hid.tt.Close()

	// 初始：只有星号视觉不同；help/extra/静态错误/Invalid/Description 相同。
	if frmTextCount(ast.tt, "*") != 1 || frmTextCount(hid.tt, "*") != 0 {
		t.Fatalf("初始星号 Asterisk/Hidden 应 1/0: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}
	if ast.tt.HasText("（可选）") || hid.tt.HasText("（可选）") {
		t.Fatal("Asterisk/Hidden 不应有可选文案")
	}
	if !ast.tt.HasText("必填帮助") || !hid.tt.HasText("必填帮助") || !ast.tt.HasText("必填补充") || !hid.tt.HasText("必填补充") || !hid.tt.HasText("静态错误") || !hid.tt.HasText("静态错误") {
		t.Fatalf("初始 help/extra/静态错误应保留: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}
	if !slices.Equal(frmNoStarTexts(ast.tt), frmNoStarTexts(hid.tt)) {
		t.Fatalf("初始除星号外文本应一致: ast=%v hid=%v", frmNoStarTexts(ast.tt), frmNoStarTexts(hid.tt))
	}
	fa, fh := fxField(t, ast.tt, "必填"), fxField(t, hid.tt, "必填")
	if fa.Name != fh.Name || fa.Description != fh.Description || fa.Invalid != fh.Invalid || fa.Bounds != fh.Bounds {
		t.Fatalf("初始必填控件 Access 应一致: ast=%+v hid=%+v", fa, fh)
	}
	sa, sh := fxField(t, ast.tt, "静态"), fxField(t, hid.tt, "静态")
	if !sa.Invalid || !sh.Invalid || sa.Description != "静态错误" || sh.Description != "静态错误" {
		t.Fatalf("静态错误应使 Invalid/RoleAlert 描述一致: ast=%+v hid=%+v", sa, sh)
	}

	// Submit 失败：星号隐藏不改校验/回调/错误快照/Invalid/RoleAlert/Description。
	ast.inst.Submit()
	hid.inst.Submit()
	ast.tt.Frame()
	hid.tt.Frame()
	fiSettle(ast.tt)
	fiSettle(hid.tt)
	if ast.finish != 0 || hid.finish != 0 || ast.failed != 1 || hid.failed != 1 {
		t.Fatalf("Submit 失败回调应一致: ast finish=%d failed=%d hid finish=%d failed=%d", ast.finish, ast.failed, hid.finish, hid.failed)
	}
	for name, r := range map[string]*runResult{"ast": ast, "hid": hid} {
		if r.inst.GetFieldError("必填") != "此项为必填项" || r.inst.GetFieldError("规则") != "规则必填" || r.inst.GetFieldError("静态") != "" {
			t.Fatalf("%s Submit 后错误快照不对: 必填=%q 规则=%q 静态=%q", name, r.inst.GetFieldError("必填"), r.inst.GetFieldError("规则"), r.inst.GetFieldError("静态"))
		}
		if !r.tt.HasText("此项为必填项") || !r.tt.HasText("规则必填") || r.tt.HasText("必填帮助") || !r.tt.HasText("必填补充") || !r.tt.HasText("静态错误") {
			t.Fatalf("%s Submit 失败显示不对: texts=%v", name, r.tt.Texts())
		}
		f := fxField(t, r.tt, "必填")
		if !f.Invalid || f.Description != "此项为必填项\n必填补充" {
			t.Fatalf("%s 必填 Invalid/Description 不对: %+v", name, f)
		}
		if f2 := fxField(t, r.tt, "规则"); !f2.Invalid || f2.Description != "规则必填" {
			t.Fatalf("%s 规则 Invalid/Description 不对: %+v", name, f2)
		}
		if f3 := fxField(t, r.tt, "静态"); !f3.Invalid || f3.Description != "静态错误" {
			t.Fatalf("%s 静态 Invalid/Description 不对: %+v", name, f3)
		}
	}
	if !slices.Equal(frmNoStarTexts(ast.tt), frmNoStarTexts(hid.tt)) {
		t.Fatalf("Submit 失败除星号外文本应一致: ast=%v hid=%v", frmNoStarTexts(ast.tt), frmNoStarTexts(hid.tt))
	}

	// 改合法值：实时错误清除；静态错误仍 Invalid/RoleAlert；再次 Submit 成功。
	ast.sigReq.Set("a")
	ast.sigRule.Set("b")
	hid.sigReq.Set("a")
	hid.sigRule.Set("b")
	fiSettle(ast.tt)
	fiSettle(hid.tt)
	if ast.tt.HasText("此项为必填项") || hid.tt.HasText("此项为必填项") || ast.tt.HasText("规则必填") || hid.tt.HasText("规则必填") {
		t.Fatalf("合法值后规则错误应清除: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}
	// 错误快照由最近一次显式校验/提交写入（Submit 成功后清空），实时改值只清显示；
	// Asterisk/Hidden 都不改变这一既有语义。
	if !ast.tt.HasText("静态错误") || !hid.tt.HasText("静态错误") {
		t.Fatal("静态错误不应被规则清错/隐藏星号清除")
	}
	ast.inst.Submit()
	hid.inst.Submit()
	ast.tt.Frame()
	hid.tt.Frame()
	if ast.finish != 1 || hid.finish != 1 || ast.failed != 1 || hid.failed != 1 {
		t.Fatalf("合法值 Submit 成功回调应一致: ast finish=%d failed=%d hid finish=%d failed=%d", ast.finish, ast.failed, hid.finish, hid.failed)
	}
	if ast.inst.GetFieldError("必填") != "" || hid.inst.GetFieldError("必填") != "" {
		t.Fatal("Submit 成功后错误快照应清空")
	}
	if f := fxField(t, hid.tt, "静态"); !f.Invalid || f.Description != "静态错误" {
		t.Fatalf("Submit 成功后静态错误仍应 Invalid: %+v", f)
	}
	if frmTextCount(ast.tt, "*") != 1 || frmTextCount(hid.tt, "*") != 0 {
		t.Fatalf("校验/提交不应改变星号标记: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}

	// ResetFields 清错误快照但不重置标记/静态错误。
	ast.inst.ResetFields()
	hid.inst.ResetFields()
	ast.tt.Frame()
	hid.tt.Frame()
	if ast.inst.GetFieldError("必填") != "" || hid.inst.GetFieldError("必填") != "" || !ast.tt.HasText("静态错误") || !hid.tt.HasText("静态错误") {
		t.Fatalf("ResetFields 后错误快照/静态错误不对: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}
	if frmTextCount(ast.tt, "*") != 1 || frmTextCount(hid.tt, "*") != 0 {
		t.Fatalf("ResetFields 不应改变星号标记: ast=%v hid=%v", ast.tt.Texts(), hid.tt.Texts())
	}
}

// ---------- 7) Optional 规则必填/非必填校验、Set/Get/Validate/Reset 无交互 ----------

func TestFormRequiredMarkOptionalControllerSetGetValidateResetUnaffected(t *testing.T) {
	inst := ant.NewFormInstance()
	sigRule, sigOpt := ui.NewSignal(""), ui.NewSignal("okay")
	tt := frmMount(t, 660, 460, "", func() {
		ant.FormItem("规则", func() {
			ant.TextInput(sigRule, ant.Placeholder("规则输入"))
		}, ant.FormItemValueBinding(sigRule.Get, sigRule.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
		ant.FormItem("可选", func() {
			ant.TextInput(sigOpt, ant.Placeholder("可选输入"))
		}, ant.FormItemValueBinding(sigOpt.Get, sigOpt.Set),
			ant.FormItemRules(ant.FormRule{MinLen: 3, Message: "至少三字"}))
	}, ant.FormController(inst), ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
	defer tt.Close()

	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("Optional 下规则必填应显示星号、非必填可选文案应显示: texts=%v", tt.Texts())
	}
	if tt.HasText("至少三字") {
		t.Fatalf("初始未 touched 不应显示规则错误: texts=%v", tt.Texts())
	}
	inst.Submit()
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("规则") != "规则必填" || !tt.HasText("规则必填") {
		t.Fatalf("Optional 规则必填仍须 Submit 失败并显示错误: err=%q texts=%v", inst.GetFieldError("规则"), tt.Texts())
	}
	if f := fxField(t, tt, "规则"); !f.Invalid || f.Description != "规则必填" {
		t.Fatalf("规则必填失败 Invalid/Description 不对: %+v", f)
	}
	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 || frmAccessContains(tt, "（可选）") {
		t.Fatalf("Submit 失败不应改变标记/读屏: texts=%v", tt.Texts())
	}

	if !inst.SetFieldValue("规则", "ok") {
		t.Fatal("SetFieldValue 应返回 true")
	}
	tt.Frame()
	if got := inst.GetFieldValue("规则"); got != "ok" {
		t.Fatalf("GetFieldValue(规则)=%q", got)
	}
	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatal("SetFieldValue 不应改变标记")
	}
	if errs := inst.ValidateFields(); len(errs) != 0 {
		t.Fatalf("SetFieldValue 合法值后显式 ValidateFields 应通过: %v", errs)
	}
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("规则") != "" || tt.HasText("规则必填") {
		t.Fatalf("合法值显式校验后错误应清除: err=%q texts=%v", inst.GetFieldError("规则"), tt.Texts())
	}

	// SetFieldsValue 写入可选字段非法值 → 校验失败时可选文案仍显示、不进入 Description。
	errs := inst.SetFieldsValue(map[string]string{"规则": "r", "可选": "x"})
	_ = errs
	if errs := inst.ValidateFields(); len(errs) == 0 {
		t.Fatal("可选字段写非法短值后 ValidateFields 应报告错误")
	}
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("可选") != "至少三字" || !tt.HasText("至少三字") {
		t.Fatalf("SetFieldsValue 后可选字段规则错误应生效: err=%q texts=%v", inst.GetFieldError("可选"), tt.Texts())
	}
	if !tt.HasText("（可选）") || frmTextCount(tt, "（可选）") != 1 || frmAccessContains(tt, "（可选）") {
		t.Fatalf("可选字段错误态仍应显示可选文案且视觉-only: texts=%v", tt.Texts())
	}
	if f := fxField(t, tt, "可选"); !f.Invalid || f.Description != "至少三字" || strings.Contains(f.Description, "（可选）") {
		t.Fatalf("可选字段错误态 Invalid/Description 不对: %+v", f)
	}
	if got := inst.GetFieldValue("可选"); got != "x" {
		t.Fatalf("GetFieldValue(可选)=%q", got)
	}

	inst.ResetFields()
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("可选") != "" || inst.GetFieldError("规则") != "" || tt.HasText("至少三字") || tt.HasText("规则必填") {
		t.Fatalf("ResetFields 应清错误快照/显示: 可选=%q 规则=%q texts=%v", inst.GetFieldError("可选"), inst.GetFieldError("规则"), tt.Texts())
	}
	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("ResetFields 不应改变标记: texts=%v", tt.Texts())
	}
	if inst.GetFieldValue("规则") != "r" || inst.GetFieldValue("可选") != "x" {
		t.Fatalf("ResetFields 不应改值: 规则=%q 可选=%q", inst.GetFieldValue("规则"), inst.GetFieldValue("可选"))
	}
}

// ---------- 8) 水平 Optional 可选文案/混合必填全显示 + 控件列对齐（标准/紧凑） ----------

func TestFormRequiredMarkHorizontalWidthAlignmentAndOptionalVisible(t *testing.T) {
	for _, dc := range []struct {
		name    string
		density ant.Density
		font    float32
	}{{"Standard", "", 14}, {"Compact", ant.Compact, 13}} {
		t.Run(dc.name, func(t *testing.T) {
			tt := frmMount(t, 660, 480, dc.density, func() {
				ant.FormItem("字段甲", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("输入甲")) }, ant.FormItemTooltip("提示甲"))
				ant.FormItem("常用收货地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("输入乙")) }, ant.FormItemTooltip("提示乙"))
				ant.FormItem("收货确认地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("输入丙")) }, ant.FormItemRequired(), ant.FormItemTooltip("提示丙"))
				ant.FormItem("备", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("输入丁")) })
				ant.FormItem("规则项", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("输入戊")) }, ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}))
			}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
			defer tt.Close()
			for _, tc := range []struct {
				label string
				n     int
			}{{"字段甲", 3}, {"常用收货地址", 6}, {"收货确认地址", 6}, {"备", 1}, {"规则项", 3}} {
				r := frmFind(t, tt, tc.label)
				if r.W < float32(tc.n)*dc.font-0.5 {
					t.Fatalf("%s %q label 应完整可见(>=%v)，got %+v", dc.name, tc.label, float32(tc.n)*dc.font, r)
				}
				if r.X < 0 || r.X+r.W > 660.5 {
					t.Fatalf("%s %q label 越出窗口: %+v", dc.name, tc.label, r)
				}
			}
			if frmTextCount(tt, "*") != 2 {
				t.Fatalf("%s Optional 下应给 收货确认地址(FormItemRequired)+规则项(Rules.Required) 两颗星: texts=%v", dc.name, tt.Texts())
			}
			if frmTextCount(tt, "（可选）") != 3 {
				t.Fatalf("%s 非必填 字段甲/常用收货地址/备 应有 3 个可选文案: texts=%v", dc.name, tt.Texts())
			}
			opt := frmFind(t, tt, "（可选）")
			if opt.W < 4*dc.font-0.5 {
				t.Fatalf("%s 可选文案应完整可见: %+v", dc.name, opt)
			}
			for _, iconName := range []string{"字段甲 字段说明", "常用收货地址 字段说明", "收货确认地址 字段说明"} {
				btn := ftxButton(t, tt, iconName)
				lab := frmFind(t, tt, strings.TrimSuffix(iconName, " 字段说明"))
				if btn.Bounds.X < lab.X+lab.W-0.5 || fexOverlap(btn.Bounds, lab) {
					t.Fatalf("%s %s 图标应在完整 label/optional 之后且不重叠: label=%+v opt=%+v btn=%+v", dc.name, iconName, lab, opt, btn.Bounds)
				}
				if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
					t.Fatalf("%s 图标盒应不小于图标字号 %v: %+v", dc.name, dc.font, btn.Bounds)
				}
			}
			x := frmInputByPlaceholder(t, tt, "输入甲").Bounds.X
			for _, ph := range []string{"输入乙", "输入丙", "输入丁", "输入戊"} {
				f := frmInputByPlaceholder(t, tt, ph)
				if fexAbsFloat(f.Bounds.X-x) > 0.5 {
					t.Fatalf("%s 混合必填/可选/tooltip 行的控件列起点应统一对齐: 输入甲.X=%.2f %s.X=%.2f", dc.name, x, ph, f.Bounds.X)
				}
				if f.Bounds.X < opt.X+opt.W || fexOverlap(f.Bounds, opt) {
					t.Fatalf("%s 控件不应与可选文案重叠: %s=%+v opt=%+v", dc.name, ph, f.Bounds, opt)
				}
			}
			if frmAccessContains(tt, "（可选）") {
				t.Fatalf("%s 可选文案不得进入读屏名/Description: %+v", dc.name, tt.AccessAll())
			}
		})
	}
}

// ---------- 9) 长 label + 320 窄窗：三布局 Optional 可选+tooltip / Hidden 必填 不溢出 --------

func TestFormRequiredMarkLongLabelNarrowWindowAllLayouts(t *testing.T) {
	longLabel := "这是一个非常非常长的字段标签名称用于验证窄窗口布局不会破版"
	longTip := "这是一段很长很长的字段提示文案用于验证在窄窗口中能够正确换行并且不会溢出窗口边界"
	for _, layout := range []struct {
		name string
		k    ant.FormLayoutKind
	}{{"Vertical", ant.FormLayoutVertical}, {"Horizontal", ant.FormLayoutHorizontal}, {"Inline", ant.FormLayoutInline}} {
		for _, mode := range []string{"OptionalNonRequired", "HiddenRequired"} {
			t.Run(layout.name+"/"+mode, func(t *testing.T) {
				sig := ui.NewSignal("x")
				opts := []ant.FormItemOption{
					ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemHelp("长帮助"), ant.FormItemExtra("长补充"), ant.FormItemTooltip(longTip),
				}
				formOpts := []ant.FormOption{ant.FormLayout(layout.k)}
				if mode == "OptionalNonRequired" {
					formOpts = append(formOpts, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
				} else {
					opts = append(opts, ant.FormItemRequired())
					formOpts = append(formOpts, ant.FormRequiredMark(ant.FormRequiredMarkHidden))
				}
				tt := frmMount(t, 320, 640, "", func() {
					ant.FormItem(longLabel, func() {
						ant.TextInput(sig, ant.Placeholder("窄窗输入"))
					}, opts...)
				}, formOpts...)
				defer tt.Close()

				lab := frmFind(t, tt, longLabel)
				field := frmInputByPlaceholder(t, tt, "窄窗输入")
				btn := ftxButton(t, tt, longLabel+" 字段说明")
				help := frmFind(t, tt, "长帮助")
				extra := frmFind(t, tt, "长补充")
				inWin := func(r ui.Rect) bool {
					return r.X >= -0.5 && r.X+r.W <= 320.5 && r.Y >= -0.5 && r.Y+r.H <= 640.5
				}
				for name, r := range map[string]ui.Rect{"label": lab, "field": field.Bounds, "icon": btn.Bounds, "help": help, "extra": extra} {
					if !inWin(r) {
						t.Fatalf("%s/%s %s 越出 320 窄窗: %+v", layout.name, mode, name, r)
					}
				}
				if fexOverlap(lab, btn.Bounds) || fexOverlap(btn.Bounds, field.Bounds) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) || fexOverlap(help, extra) {
					t.Fatalf("%s/%s 长 label 窄窗不应重叠: label=%+v icon=%+v field=%+v help=%+v extra=%+v", layout.name, mode, lab, btn.Bounds, field.Bounds, help, extra)
				}
				if lab.X < -0.5 || lab.X+lab.W <= 0 {
					t.Fatalf("%s/%s 长 label 应至少可见一部分: %+v", layout.name, mode, lab)
				}
				if layout.k == ant.FormLayoutHorizontal {
					colon := frmFind(t, tt, ":")
					if colon.X < btn.Bounds.X+btn.Bounds.W-0.5 || fexOverlap(colon, btn.Bounds) || fexOverlap(colon, field.Bounds) {
						t.Fatalf("%s/%s 水平冒号应在 icon 后且不与字段重叠: icon=%+v colon=%+v field=%+v", layout.name, mode, btn.Bounds, colon, field.Bounds)
					}
				}
				if mode == "OptionalNonRequired" {
					if frmTextCount(tt, "*") != 0 || !tt.HasText("（可选）") {
						t.Fatalf("%s/%s Optional 非必填长 label 应无星号且有可选文案: texts=%v", layout.name, mode, tt.Texts())
					}
					opt := frmFind(t, tt, "（可选）")
					if !inWin(opt) {
						t.Fatalf("%s/%s 可选文案越出窄窗: %+v", layout.name, mode, opt)
					}
					if fexOverlap(opt, lab) || fexOverlap(opt, btn.Bounds) || fexOverlap(opt, field.Bounds) || fexOverlap(opt, help) || fexOverlap(opt, extra) {
						t.Fatalf("%s/%s 可选文案不应与 label/icon/控件/help/extra 重叠: opt=%+v label=%+v icon=%+v field=%+v", layout.name, mode, opt, lab, btn.Bounds, field.Bounds)
					}
					if frmAccessContains(tt, "（可选）") {
						t.Fatalf("%s/%s 可选文案应视觉-only", layout.name, mode)
					}
				} else {
					if frmTextCount(tt, "*") != 0 || tt.HasText("（可选）") {
						t.Fatalf("%s/%s Hidden 必填长 label 不应有星号/可选文案: texts=%v", layout.name, mode, tt.Texts())
					}
					// 去星号后不留下星号占位：纵向/行内 label 应从内容左缘起（无前置缩进）。
					if layout.k != ant.FormLayoutHorizontal && lab.X > 16.6 {
						t.Fatalf("%s/%s Hidden 去星号后 label 不应留下星号占位: label.X=%.2f rect=%+v", layout.name, mode, lab.X, lab)
					}
					if f := fxField(t, tt, longLabel); f.Invalid || f.Description != "长帮助\n长补充" {
						t.Fatalf("%s/%s Hidden 初始校验/Access 不应改变: %+v", layout.name, mode, f)
					}
				}
			})
		}
	}
}

// ---------- 10) Locale：默认 / 自定义 / 空串回退 / 不影响其它文案 ----------

func TestFormRequiredMarkLocaleDefaultCustomAndFallback(t *testing.T) {
	ant.SetLocale(ant.DefaultLocale())
	defer ant.SetLocale(ant.DefaultLocale())
	t.Run("DefaultValue", func(t *testing.T) {
		if got := ant.DefaultLocale().FormOptional; got != "（可选）" {
			t.Fatalf("DefaultLocale().FormOptional=%q want （可选）", got)
		}
	})
	t.Run("CustomTextAndHorizontalWidth", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.FormOptional = "选填（可留空）"
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())
		tt := frmMount(t, 660, 300, "", func() {
			ant.FormItem("常用收货地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("本地化输入")) }, ant.FormItemTooltip("本地化提示"))
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if tt.HasText("（可选）") || !tt.HasText("选填（可留空）") {
			t.Fatalf("自定义 FormOptional 应替代默认文案: texts=%v", tt.Texts())
		}
		opt := frmFind(t, tt, "选填（可留空）")
		label := frmFind(t, tt, "常用收货地址")
		if opt.W < 7*14-0.5 {
			t.Fatalf("自定义 7 字可选文案应完整显示: %+v", opt)
		}
		if label.W < 6*14-0.5 {
			t.Fatalf("自定义可选文案 coexist 时 6 字 label 应完整显示: %+v", label)
		}
		btn := ftxButton(t, tt, "常用收货地址 字段说明")
		if !(label.X+label.W <= opt.X+0.5 && opt.X+opt.W <= btn.Bounds.X+0.5) {
			t.Fatalf("水平顺序应 label→自定义可选文案→icon: label=%+v opt=%+v btn=%+v", label, opt, btn.Bounds)
		}
		if frmAccessContains(tt, "选填（可留空）") {
			t.Fatalf("自定义可选文案仍应 AccessHidden: %+v", tt.AccessAll())
		}
		if f := fxField(t, tt, "常用收货地址"); f.Name != "常用收货地址" || strings.Contains(f.Description, "选填") {
			t.Fatalf("自定义可选文案不应污染控件可访问名/Description: %+v", f)
		}
	})
	t.Run("EmptyFallsBackDefaultPerField", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.FormOptional = ""
		l.FormRequired = "必填!"
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())
		sig := ui.NewSignal("x")
		tt := frmMount(t, 480, 360, "", func() {
			ant.FormItem("字段", func() { ant.TextInput(sig, ant.Placeholder("回退输入")) }, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired())
			ant.FormItem("普通", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("回退普通输入")) })
		}, ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()
		if !tt.HasText("（可选）") {
			t.Fatalf("FormOptional 空串应按字段回退 DefaultLocale: texts=%v", tt.Texts())
		}
		if tt.HasText("选填（可留空）") {
			t.Fatalf("不应残留上一个自定义 Locale: texts=%v", tt.Texts())
		}
		// 其它 Locale 字段仍遵循自定义表（受影响只限 FormOptional）。
		sig.Set("")
		fiSettle(tt)
		if !tt.HasText("必填!") {
			t.Fatalf("FormOptional 空回退不应影响 FormRequired 等其它 Locale: texts=%v", tt.Texts())
		}
	})
}

// ---------- 11) 与 Tooltip/Help/Extra/动态错误共存顺序 ----------

func TestFormRequiredMarkCoexistTooltipHelpExtraAndDynamicError(t *testing.T) {
	t.Run("OptionalNonRequired", func(t *testing.T) {
		sig := ui.NewSignal("okay")
		tt := frmMount(t, 660, 460, "", func() {
			ant.FormItem("共存字段", func() {
				ant.TextInput(sig, ant.Placeholder("共存输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{MinLen: 3, Message: "至少三字"}),
				ant.FormItemHelp("共存帮助"), ant.FormItemExtra("共存补充"), ant.FormItemTooltip("共存提示"))
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()

		label := frmFind(t, tt, "共存字段")
		opt := frmFind(t, tt, "（可选）")
		btn := ftxButton(t, tt, "共存字段 字段说明")
		colon := frmFind(t, tt, ":")
		if label.W < 4*14-0.5 || opt.W < 4*14-0.5 {
			t.Fatalf("初始 label/可选文案应完整: label=%+v opt=%+v", label, opt)
		}
		if !(label.X+label.W <= opt.X+0.5 && opt.X+opt.W <= btn.Bounds.X+0.5 && btn.Bounds.X+btn.Bounds.W <= colon.X+0.5) {
			t.Fatalf("顺序应 label→可选文案→icon→冒号: label=%+v opt=%+v btn=%+v colon=%+v", label, opt, btn.Bounds, colon)
		}
		help, extra := frmFind(t, tt, "共存帮助"), frmFind(t, tt, "共存补充")
		field := frmInputByPlaceholder(t, tt, "共存输入")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) || fexOverlap(btn.Bounds, field.Bounds) {
			t.Fatalf("初始 help/extra/icon/控件顺序或重叠不对: btn=%+v field=%+v help=%+v extra=%+v", btn.Bounds, field.Bounds, help, extra)
		}
		if field.Name != "共存字段" || field.Description != "共存帮助\n共存补充" || field.Invalid {
			t.Fatalf("初始控件 Access 不对: %+v", field)
		}
		if frmAccessContains(tt, "（可选）") || strings.Contains(field.Name, "共存提示") || strings.Contains(field.Description, "共存提示") {
			t.Fatalf("可选文案/tooltip 文案不应进入控件名/Description: field=%+v optAccess=%v", field, frmAccessContains(tt, "（可选）"))
		}
		if frmTextCount(tt, "*") != 0 || btn.Description != "共存提示" || ftxButtonCount(tt) != 1 {
			t.Fatalf("初始标记/图标不对: stars=%d btn=%+v buttons=%d texts=%v", frmTextCount(tt, "*"), btn, ftxButtonCount(tt), tt.Texts())
		}

		// 动态错误：help 被错误替代，extra 仍在；optional 仍显示且视觉-only。
		sig.Set("x")
		fiSettle(tt)
		err := frmFind(t, tt, "至少三字")
		extra = frmFind(t, tt, "共存补充")
		if tt.HasText("共存帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) {
			t.Fatalf("错误应替代 help 且在 extra 前: texts=%v err=%+v extra=%+v", tt.Texts(), err, extra)
		}
		field = frmInputByPlaceholder(t, tt, "共存输入")
		if !field.Invalid || field.Description != "至少三字\n共存补充" {
			t.Fatalf("错误态 Invalid/Description 不对: %+v", field)
		}
		if !tt.HasText("（可选）") || frmTextCount(tt, "（可选）") != 1 || frmTextCount(tt, "*") != 0 || frmAccessContains(tt, "（可选）") {
			t.Fatalf("错误态可选文案应仍在且不污染读屏: texts=%v", tt.Texts())
		}
		btn = ftxButton(t, tt, "共存字段 字段说明")
		if btn.Description != "共存提示" || ftxButtonCount(tt) != 1 {
			t.Fatalf("错误态图标/Desc 不应变化: %+v", btn)
		}
		opt = frmFind(t, tt, "（可选）")
		if fexOverlap(opt, btn.Bounds) || fexOverlap(opt, err) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) || fexOverlap(btn.Bounds, field.Bounds) {
			t.Fatalf("错误态可选/图标/错误/extra/控件不应重叠: opt=%+v btn=%+v err=%+v extra=%+v field=%+v", opt, btn.Bounds, err, extra, field.Bounds)
		}

		// 改回合法值：错误退场、help 回来；标记与读屏保持。
		sig.Set("okay")
		fiSettle(tt)
		if tt.HasText("至少三字") || !tt.HasText("共存帮助") || !tt.HasText("共存补充") || !tt.HasText("（可选）") {
			t.Fatalf("合法值后 help 应回来且标记仍在: texts=%v", tt.Texts())
		}
		if f := frmInputByPlaceholder(t, tt, "共存输入"); f.Invalid || f.Description != "共存帮助\n共存补充" {
			t.Fatalf("合法值后控件 Access 不对: %+v", f)
		}
	})

	t.Run("HiddenRequired", func(t *testing.T) {
		sig := ui.NewSignal("x")
		tt := frmMount(t, 660, 420, "", func() {
			ant.FormItem("隐藏共存", func() {
				ant.TextInput(sig, ant.Placeholder("隐藏共存输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "隐藏必填"}),
				ant.FormItemHelp("隐藏帮助"), ant.FormItemExtra("隐藏补充"), ant.FormItemTooltip("隐藏提示"))
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkHidden))
		defer tt.Close()
		if frmTextCount(tt, "*") != 0 || tt.HasText("（可选）") || !tt.HasText("隐藏帮助") || !tt.HasText("隐藏补充") || ftxButtonCount(tt) != 1 {
			t.Fatalf("Hidden 初始不应有星号/可选，help/extra/icon 保持: texts=%v", tt.Texts())
		}
		sig.Set("")
		fiSettle(tt)
		if !tt.HasText("隐藏必填") || tt.HasText("隐藏帮助") {
			t.Fatalf("Hidden 错误应显示并替代 help: texts=%v", tt.Texts())
		}
		if f := frmInputByPlaceholder(t, tt, "隐藏共存输入"); !f.Invalid || f.Description != "隐藏必填\n隐藏补充" {
			t.Fatalf("Hidden 错误态 Invalid/Description 不对: %+v", f)
		}
		if btn := ftxButton(t, tt, "隐藏共存 字段说明"); btn.Description != "隐藏提示" || frmTextCount(tt, "*") != 0 {
			t.Fatalf("Hidden 错误态图标/Desc/星号不对: %+v", btn)
		}
	})
}

// ---------- 12) Disabled / Form onBlur / 逐项 onChange 覆盖：标记与校验互不干扰 ----

func TestFormRequiredMarkDisabledOnBlurAndPerItemTriggerUnaffected(t *testing.T) {
	inst := ant.NewFormInstance()
	sigBlur, sigLive, sigOpt, sigDis := ui.NewSignal(""), ui.NewSignal("x"), ui.NewSignal("a"), ui.NewSignal("d")
	tt := frmMount(t, 660, 500, "", func() {
		ant.FormItem("失焦", func() {
			ant.TextInput(sigBlur, ant.Placeholder("失焦输入"))
		}, ant.FormItemValueBinding(sigBlur.Get, sigBlur.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}))
		ant.FormItem("实时", func() {
			ant.TextInput(sigLive, ant.Placeholder("实时输入"))
		}, ant.FormItemValueBinding(sigLive.Get, sigLive.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}),
			ant.FormItemValidateTriggerOnChange())
		ant.FormItem("可选", func() {
			ant.TextInput(sigOpt, ant.Placeholder("可选输入2"))
		}, ant.FormItemValueBinding(sigOpt.Get, sigOpt.Set))
		ant.FormItem("禁用", func() {
			ant.TextInput(sigDis, ant.Placeholder("禁用输入"), ant.Disabled(true))
		}, ant.FormItemValueBinding(sigDis.Get, sigDis.Set), ant.FormItemRequired())
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur(),
		ant.FormRequiredMark(ant.FormRequiredMarkOptional), ant.FormLayout(ant.FormLayoutHorizontal))
	defer tt.Close()

	// 初始：失焦/实时/禁用 3 颗星（规则必填在 Optional 也视为必填）；可选/??? 2 个可选文案
	// （可选、禁用为必填所以只有 可选/实时? 不——实时规则必填、禁用 FormItemRequired → 可选=1）。
	if got := frmTextCount(tt, "*"); got != 3 {
		t.Fatalf("初始星号应 3(失焦+实时规则必填+禁用): got=%d texts=%v", got, tt.Texts())
	}
	if got := frmTextCount(tt, "（可选）"); got != 1 {
		t.Fatalf("初始可选文案应 1(可选字段): got=%d texts=%v", got, tt.Texts())
	}
	if tt.HasText("失焦必填") || tt.HasText("实时必填") {
		t.Fatalf("初始不应显示校验错误: texts=%v", tt.Texts())
	}
	if dis := frmInputByPlaceholder(t, tt, "禁用输入"); !dis.Disabled {
		t.Fatalf("Disabled 字段应仍可被读屏识别 Disabled: %+v", dis)
	}

	// 逐项 onChange 覆盖：值变空立即显示错误，不等待失焦。
	sigLive.Set("")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText("实时必填") {
		t.Fatalf("逐项 onChange 应实时显示错误: err=%q texts=%v", inst.GetFieldError("实时"), tt.Texts())
	}
	if f := frmInputByPlaceholder(t, tt, "实时输入"); !f.Invalid || f.Description != "实时必填" {
		t.Fatalf("实时字段 Invalid/Description 不对: %+v", f)
	}
	if frmTextCount(tt, "*") != 3 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("实时校验不应改变标记: texts=%v", tt.Texts())
	}

	// Form onBlur 继承：聚焦失焦字段再移去实时字段 → 失焦字段校验一次。
	if err := tt.Click("失焦"); err != nil {
		t.Fatalf("点击失焦 label 失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "失焦" {
		t.Fatalf("点击 label 后焦点应在失焦输入: %q", got)
	}
	if tt.HasText("失焦必填") || inst.GetFieldError("失焦") != "" {
		t.Fatalf("仅聚焦不应触发失焦校验: err=%q texts=%v", inst.GetFieldError("失焦"), tt.Texts())
	}
	if err := tt.Click("实时"); err != nil {
		t.Fatalf("点击实时 label 失败: %v", err)
	}
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("失焦") != "失焦必填" || !tt.HasText("失焦必填") {
		t.Fatalf("焦点离开失焦字段应触发失焦校验: err=%q texts=%v", inst.GetFieldError("失焦"), tt.Texts())
	}
	if f := frmInputByPlaceholder(t, tt, "失焦输入"); !f.Invalid || f.Description != "失焦必填" {
		t.Fatalf("失焦字段 Invalid/Description 不对: %+v", f)
	}
	if frmTextCount(tt, "*") != 3 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("失焦校验不应改变标记: texts=%v", tt.Texts())
	}
	if !tt.HasText("实时必填") {
		t.Fatalf("逐项 onChange 错误不应被其它字段失焦干扰: texts=%v", tt.Texts())
	}

	// onBlur 模式改值只更新值，不清旧错；再次真实失焦才重算并清错。
	if !inst.SetFieldValue("失焦", "web") {
		t.Fatal("SetFieldValue(失焦) 应返回 true")
	}
	tt.Frame()
	if inst.GetFieldError("失焦") != "失焦必填" || !tt.HasText("失焦必填") {
		t.Fatalf("onBlur 模式改值不应清除旧错: err=%q texts=%v", inst.GetFieldError("失焦"), tt.Texts())
	}
	if err := tt.Click("失焦"); err != nil {
		t.Fatalf("再次点击失焦 label 失败: %v", err)
	}
	tt.Frame()
	if err := tt.Click("实时"); err != nil {
		t.Fatalf("再次点击实时 label 失败: %v", err)
	}
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("失焦") != "" || tt.HasText("失焦必填") {
		t.Fatalf("合法值再次失焦应清错: err=%q texts=%v", inst.GetFieldError("失焦"), tt.Texts())
	}
	if text := tt.Texts(); !tt.HasText("实时必填") || !tt.HasText("（可选）") {
		t.Fatalf("失焦清错不应影响逐项错误/可选文案: %v", text)
	}
	if frmTextCount(tt, "*") != 3 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("整个 onBlur/逐项流程不应改变标记: texts=%v", tt.Texts())
	}
	if dis := frmInputByPlaceholder(t, tt, "禁用输入"); !dis.Disabled {
		t.Fatalf("流程后 Disabled 字段状态应保持: %+v", dis)
	}
}

// ---------- 13) Dynamic FormItem / 主题重建后仍按所在 Form 的 requiredMark ----------

func TestFormRequiredMarkDynamicAndThemeRebuild(t *testing.T) {
	t.Run("DynamicFormItem", func(t *testing.T) {
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("x")
		tt := frmMount(t, 660, 360, "", func() {
			ui.Dynamic(func() {
				opts := []ant.FormItemOption{ant.FormItemValueBinding(sig.Get, sig.Set)}
				switch stage.Get() {
				case 0:
					opts = append(opts, ant.FormItemTooltip("动态提示0"))
				case 1:
					opts = append(opts, ant.FormItemRequired(), ant.FormItemTooltip("动态提示1"))
				default:
					// 无 tooltip；非必填 → 仍应显示可选文案。
				}
				ant.FormItem("常用动态字段", func() {
					ant.TextInput(sig, ant.Placeholder("动态输入"))
				}, opts...)
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()

		if frmTextCount(tt, "（可选）") != 1 || frmTextCount(tt, "*") != 0 || ftxButtonCount(tt) != 1 {
			t.Fatalf("stage0 非必填应 optional+tooltip: texts=%v", tt.Texts())
		}
		if label := frmFind(t, tt, "常用动态字段"); label.W < 6*14-0.5 {
			t.Fatalf("stage0 6 字 label 应完整: %+v", label)
		}
		if btn := ftxButton(t, tt, "常用动态字段 字段说明"); btn.Description != "动态提示0" {
			t.Fatalf("stage0 图标 Desc=%q", btn.Description)
		}

		stage.Set(1)
		tt.Frame()
		if frmTextCount(tt, "（可选）") != 0 || frmTextCount(tt, "*") != 1 || ftxButtonCount(tt) != 1 {
			t.Fatalf("stage1 规则必填应星号、无 optional、tooltip 仍在: texts=%v", tt.Texts())
		}
		if btn := ftxButton(t, tt, "常用动态字段 字段说明"); btn.Description != "动态提示1" {
			t.Fatalf("stage1 图标 Desc=%q", btn.Description)
		}
		if label := frmFind(t, tt, "常用动态字段"); label.W < 6*14-0.5 {
			t.Fatalf("stage1 添加星号/新提示后 6 字 label 仍应完整: %+v", label)
		}
		if stage0 := frmFind(t, tt, "常用动态字段"); stage0.X <= 16 {
			t.Fatalf("stage1 星号应占位于 label 之前: %+v", stage0)
		}

		stage.Set(2)
		tt.Frame()
		if frmTextCount(tt, "（可选）") != 1 || frmTextCount(tt, "*") != 0 || ftxButtonCount(tt) != 0 {
			t.Fatalf("stage2 移除 tooltip/Required 后仍应保留 Form 的 Optional 标记且无残留图标: texts=%v buttons=%d", tt.Texts(), ftxButtonCount(tt))
		}
		if tt.HasText("动态提示0") || tt.HasText("动态提示1") {
			t.Fatalf("stage2 不应残留旧提示: texts=%v", tt.Texts())
		}
		if f := fxField(t, tt, "常用动态字段"); f.Description != "" || f.Name != "常用动态字段" {
			t.Fatalf("stage2 控件 Access 不对: %+v", f)
		}
	})

	t.Run("LocalThemeRebuild", func(t *testing.T) {
		stage := ui.NewSignal(0)
		sig := ui.NewSignal("x")
		tt := frmMount(t, 660, 420, "", func() {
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
						ant.TextInput(sig, ant.Placeholder("主题输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemTooltip("主题提示"))
				})
			})
		}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
		defer tt.Close()

		check := func(t *testing.T, name string, gap float32) {
			t.Helper()
			if frmTextCount(tt, "（可选）") != 1 || frmTextCount(tt, "*") != 0 || ftxButtonCount(tt) != 1 {
				t.Fatalf("%s 主题重建后 Form 的 Optional 标记/图标应保留: texts=%v", name, tt.Texts())
			}
			lab := frmFind(t, tt, "主题字段")
			opt := frmFind(t, tt, "（可选）")
			if g := opt.X - (lab.X + lab.W); g < gap-0.6 || g > gap+0.6 {
				t.Fatalf("%s 主题重建后可选间距应随主题=t.Space(1)=%v: gap=%.2f", name, gap, g)
			}
			if label := frmFind(t, tt, "主题字段"); float32(label.W) < 4*map[string]float32{"Light": 14, "Dark": 14, "Compact": 13}[name]-0.5 {
				t.Fatalf("%s 主题重建后 label 应完整: %+v", name, label)
			}
			if btn := ftxButton(t, tt, "主题字段 字段说明"); btn.Description != "主题提示" {
				t.Fatalf("%s 主题重建后图标 Desc=%q", name, btn.Description)
			}
			if f := fxField(t, tt, "主题字段"); f.Name != "主题字段" || f.Description != "" {
				t.Fatalf("%s 主题重建后控件 Access 不对: %+v", name, f)
			}
		}
		check(t, "Light", 4)
		stage.Set(1)
		tt.Frame()
		check(t, "Dark", 4)
		stage.Set(2)
		tt.Frame()
		check(t, "Compact", 3)
	})
}

// ---------- 14) 整个 Form 重建：按新 requiredMark 重建，旧自适应/状态不残留 ----------

func TestFormRequiredMarkWholeFormRebuildAppliesNewOption(t *testing.T) {
	stage := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				mark := ant.FormRequiredMarkOptional
				if stage.Get() == 1 {
					mark = ant.FormRequiredMarkHidden
				} else if stage.Get() == 2 {
					mark = ant.FormRequiredMarkAsterisk
				}
				ant.Form(func() {
					ant.FormItem("重建必填", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("重建必填输入")) }, ant.FormItemRequired())
					ant.FormItem("重建可选", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("重建可选输入")) })
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(mark))
			})
		})
	}, 660, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	x0 := frmInputByPlaceholder(t, tt, "重建必填输入").Bounds.X
	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("stage0 Optional 应 1 星+1 可选: texts=%v", tt.Texts())
	}
	if got := frmInputByPlaceholder(t, tt, "重建可选输入"); got.Bounds.X <= 0 {
		t.Fatalf("stage0 控件位置异常: %+v", got.Bounds)
	}

	stage.Set(1)
	tt.Frame()
	if frmTextCount(tt, "*") != 0 || tt.HasText("（可选）") || tt.HasText(":") == false {
		t.Fatalf("stage1 整 Form 重建为 Hidden 后不应残留 Optional 星号/文案: texts=%v", tt.Texts())
	}
	x1 := frmInputByPlaceholder(t, tt, "重建必填输入").Bounds.X
	if !(x1 < x0-1) {
		t.Fatalf("stage1 新 Form 不应沿用旧 Optional 自适应列宽: X0=%.2f X1=%.2f", x0, x1)
	}
	if lab := frmFind(t, tt, "重建必填"); lab.X+lab.W > x1 {
		t.Fatalf("stage1 Hidden label 不应与控件重叠: label=%+v input.X=%.2f", lab, x1)
	}

	stage.Set(2)
	tt.Frame()
	if frmTextCount(tt, "*") != 1 || tt.HasText("（可选）") {
		t.Fatalf("stage2 整 Form 重建为 Asterisk 应恢复仅 FormItemRequired 星号、无 Optional: texts=%v", tt.Texts())
	}
	x2 := frmInputByPlaceholder(t, tt, "重建必填输入").Bounds.X
	if fexAbsFloat(x2-x1) > 0.5 {
		t.Fatalf("stage2 Asterisk 与 Hidden 都应走旧固定 labelWidth: X1=%.2f X2=%.2f", x1, x2)
	}
}

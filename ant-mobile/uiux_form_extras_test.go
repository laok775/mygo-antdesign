package antmobile

import (
	"bytes"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// newFormExtrasTester 在亮色主题、给定窗口尺寸下构建并渲染两帧（布局稳定）。
func newFormExtrasTester(t *testing.T, w, h float32, build func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		build()
	}, w, h)
	tt.Frame()
	tt.Frame()
	t.Cleanup(tt.Close)
	return tt
}

func formExtrasRight(r ui.Rect) float32  { return r.X + r.W }
func formExtrasBottom(r ui.Rect) float32 { return r.Y + r.H }

func formExtrasNear(t *testing.T, got, want, eps float32, what string) {
	t.Helper()
	if float32(math.Abs(float64(got-want))) > eps {
		t.Fatalf("%s: got=%.3f want=%.3f (±%.2f)", what, got, want, eps)
	}
}

// formExtrasSameImage 要求两张渲染帧逐像素一致；否则报告首个差异像素便于定位。
func formExtrasSameImage(t *testing.T, got, want *ui.Tester, what string) {
	t.Helper()
	gi, wi := got.Image(), want.Image()
	if bytes.Equal(gi.Pix, wi.Pix) {
		return
	}
	if gi.Bounds() != wi.Bounds() {
		t.Fatalf("%s: 尺寸不一致 got=%v want=%v", what, gi.Bounds(), wi.Bounds())
	}
	for y := 0; y < gi.Bounds().Dy(); y++ {
		for x := 0; x < gi.Bounds().Dx(); x++ {
			g, w := gi.RGBAAt(x, y), wi.RGBAAt(x, y)
			if g != w {
				t.Fatalf("%s: 首个差异像素(%d,%d) got=%v want=%v", what, x, y, g, w)
			}
		}
	}
	t.Fatalf("%s: 存在像素差异", what)
}

type formExtrasDiff struct {
	x0, y0, x1, y1, count int
}

// formExtrasDiffBounds 返回两帧差异像素的包围盒（含端点，像素坐标）。
func formExtrasDiffBounds(a, b *ui.Tester) formExtrasDiff {
	ai, bi := a.Image(), b.Image()
	d := formExtrasDiff{x0: 1 << 30, y0: 1 << 30, x1: -1, y1: -1}
	w, h := ai.Bounds().Dx(), ai.Bounds().Dy()
	if bi.Bounds().Dx() < w {
		w = bi.Bounds().Dx()
	}
	if bi.Bounds().Dy() < h {
		h = bi.Bounds().Dy()
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if ai.RGBAAt(x, y) == bi.RGBAAt(x, y) {
				continue
			}
			d.count++
			if x < d.x0 {
				d.x0 = x
			}
			if y < d.y0 {
				d.y0 = y
			}
			if x > d.x1 {
				d.x1 = x
			}
			if y > d.y1 {
				d.y1 = y
			}
		}
	}
	return d
}

func formExtrasMustFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("找不到元素 %q", text)
	}
	return r
}

// formExtrasLegacyForm / formExtrasLegacyItem 是改动前 Form（表单容器 + 旧
// FormItem 字段）的测试内镜像，用来在旧表单项字段（新槽位全零值）下做整图
// 回归：Form 必须与这份旧实现逐像素一致。
func formExtrasLegacyForm(items []FormItemConfig, opts ...FormOption) ui.Element {
	cfg := formConfig{}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	font15 := tok.FontSize7

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font15),
				s.Padding(dip8, dip12, dip8, dip16),
				s.AlignSelf(s.Stretch),
			)
		}
		if len(items) > 0 {
			body := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Overflow(s.Clip),
			)
			body.Children(func() {
				for i := range items {
					formExtrasLegacyItem(&items[i], tok, cfg.vertical, i > 0)
				}
			})
		}
		if cfg.footer != nil || cfg.footerSubmit != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			submit := func() {
				if cfg.onSubmit != nil {
					cfg.onSubmit()
				}
			}
			footer.Children(func() {
				if cfg.footerSubmit != nil {
					cfg.footerSubmit(submit)
					return
				}
				if cfg.onSubmit != nil {
					pushFormSubmitScope(c, submit)
					defer popFormSubmitScope(c)
				}
				cfg.footer()
			})
		}
	})
	return root
}

func formExtrasLegacyItem(item *FormItemConfig, tok *MobileToken, vertical bool, withTopBorder bool) {
	c := ui.Current()
	font17, font13, font15 := tok.FontSize9, tok.FontSizeMain, tok.FontSize7
	row := ui.Box().Style(
		s.PaddingStart(dip16),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Stretch),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		content.Children(func() {
			var labelEl ui.Element
			if !vertical && item.Label != "" {
				labelCol := ui.Box().Style(
					s.Width(font17*6.8+dip12),
					s.Shrink(0),
					s.Padding(dip12, dip12, dip12, 0),
				)
				labelCol.Children(func() {
					labelEl = formItemLabel(item.Label, item.Required, font17, tok)
				})
			}
			main := ui.Column().Style(
				s.Grow(1), s.Shrink(1),
				s.Padding(dip12, 0),
				s.MinWidth(0),
			)
			main.Children(func() {
				if vertical {
					if item.Label != "" {
						label := formItemLabel(item.Label, item.Required, font15, tok)
						label.Style(s.MarginBottom(dip4))
						labelEl = label
					}
				}
				if item.Child != nil {
					scope := formItemScope{label: item.Label, labelElement: labelEl}
					if item.InvalidSignal != nil {
						sig := item.InvalidSignal
						scope.invalid = func() bool { return sig.Get() }
						scope.description = func() string {
							if sig.Get() {
								return item.InvalidText
							}
							return item.Help
						}
					} else {
						invalid := item.Invalid
						scope.invalid = func() bool { return invalid }
						scope.description = func() string {
							if invalid {
								return item.InvalidText
							}
							return item.Help
						}
					}
					childWrap := formItemScopeThemed(c, scope).Style(
						s.Width(s.Fill),
						s.AlignSelf(s.Stretch),
						s.Align(s.Center),
						s.Direction(s.Horizontal),
						s.Background(s.Transparent),
					)
					childWrap.Children(item.Child)
				}
				renderMessage := func(invalid bool) {
					text := item.Help
					helpColor := tok.Weak
					if invalid {
						text = item.InvalidText
						helpColor = tok.Danger
					}
					if text != "" {
						ui.Text(text).Style(
							s.TextColor(helpColor),
							s.FontSize(font13),
							s.LineHeight(1.5),
							s.MarginTop(dip4),
						)
					}
				}
				if item.InvalidSignal != nil {
					sig := item.InvalidSignal
					ui.Dynamic(func() { renderMessage(sig.Get()) })
				} else {
					renderMessage(item.Invalid)
				}
			})
		})
	})
}

// TestFormExtrasLegacyBaseline：新字段全零值的旧表单（FormDemo-like、报错/
// 帮助/禁用/只读、动态 InvalidSignal、FormSubmit-like 垂直布局 + footer）
// 必须与改动前的表单项实现整图逐像素一致，并保持原有几何位置。
func TestFormExtrasLegacyBaseline(t *testing.T) {
	demoBuild := func(legacy bool) *ui.Tester {
		return newFormExtrasTester(t, 390, 440, func() {
			items := []FormItemConfig{
				{Label: "姓名", Required: true, Help: "请输入真实姓名", Child: func() {
					Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
				}},
				{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Child: func() {
					Input(ui.NewSignal("138"), InputPlaceholder("请输入手机号"))
				}},
			}
			if legacy {
				formExtrasLegacyForm(items)
			} else {
				Form(items)
			}
		})
	}
	gotDemo, wantDemo := demoBuild(false), demoBuild(true)
	formExtrasSameImage(t, gotDemo, wantDemo, "FormDemo-like（旧字段）整图应与基线一致")

	// 原水平布局几何：label 左 16；输入列 x=16+17*6.8+12=143.6、右缘 390-12=378。
	labelR := formExtrasMustFind(t, gotDemo, "姓名")
	formExtrasNear(t, labelR.X, 16, 0.1, "旧表单 label X")
	nameInput := formExtrasMustFind(t, gotDemo, "请输入姓名")
	formExtrasNear(t, nameInput.X, 16+17*6.8+12, 0.1, "旧表单输入列 X")
	formExtrasNear(t, formExtrasRight(nameInput), 378, 0.1, "无右槽时输入列右缘")
	helpR := formExtrasMustFind(t, gotDemo, "请输入真实姓名")
	formExtrasNear(t, helpR.X, nameInput.X, 0.1, "帮助文案与输入列左对齐")
	if helpR.Y < formExtrasBottom(nameInput) {
		t.Fatalf("帮助文案应在输入下方: help=%+v input=%+v", helpR, nameInput)
	}
	invalidR := formExtrasMustFind(t, gotDemo, "手机号格式不正确")
	formExtrasNear(t, invalidR.X, nameInput.X, 0.1, "错误文案与输入列左对齐")
	if invalidR.Y <= nameInput.Y {
		t.Fatalf("第二行错误文案应在输入下方: invalid=%+v input=%+v", invalidR, nameInput)
	}

	// FormSubmit-like：垂直布局、显式提交/重置、结果反馈（样例同构）。
	submitBuild := func(legacy bool) (*ui.Tester, *ui.Signal[string], *ui.Signal[string]) {
		name := ui.NewSignal("")
		result := ui.NewSignal("")
		tt := newFormExtrasTester(t, 390, 520, func() {
			items := []FormItemConfig{
				{Label: "姓名", Required: true, Help: "提交后显示结果", Child: func() {
					Input(name, InputPlaceholder("请输入姓名"), InputAllowClear(true))
				}},
			}
			opts := []FormOption{
				FormVertical(true),
				FormFooterSubmit(func(submit func()) {
					ui.Column().Style(s.Gap(10), s.AlignSelf(s.Stretch)).Children(func() {
						Button("重置", ButtonFill(FillOutline), ButtonBlock(), ButtonOnClick(func() {
							name.Set("")
							result.Set("已重置")
						}))
						Button("提交", ButtonColor(ColorPrimary), ButtonBlock(), ButtonOnClick(submit))
					})
				}),
				FormOnSubmit(func() {
					if name.Get() == "" {
						result.Set("请先填写姓名")
						return
					}
					result.Set("已提交：" + name.Get())
				}),
			}
			if legacy {
				formExtrasLegacyForm(items, opts...)
			} else {
				Form(items, opts...)
			}
			ui.Text(func() string {
				if result.Get() == "" {
					return "尚未提交"
				}
				return result.Get()
			})
		})
		return tt, name, result
	}
	gotSubmit, submitName, submitResult := submitBuild(false)
	wantSubmit, _, _ := submitBuild(true)
	formExtrasSameImage(t, gotSubmit, wantSubmit, "FormSubmit-like（旧字段）初始整图应与基线一致")

	// 旧交互不变：空值提交提示、填写后提交回显、重置。
	if err := gotSubmit.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	gotSubmit.Frame()
	if submitResult.Get() != "请先填写姓名" {
		t.Fatalf("空值提交结果=%q want 请先填写姓名", submitResult.Get())
	}
	if _, ok := gotSubmit.Find("请先填写姓名"); !ok {
		t.Fatal("空值提交提示应显示")
	}
	if err := gotSubmit.Click("请输入姓名"); err != nil {
		t.Fatalf("点击输入框失败: %v", err)
	}
	gotSubmit.Type("张三")
	if submitName.Get() != "张三" {
		t.Fatalf("输入值=%q want 张三", submitName.Get())
	}
	if err := gotSubmit.Click("提交"); err != nil {
		t.Fatalf("再次点击提交失败: %v", err)
	}
	gotSubmit.Frame()
	if submitResult.Get() != "已提交：张三" {
		t.Fatalf("提交结果=%q want 已提交：张三", submitResult.Get())
	}
	if err := gotSubmit.Click("重置"); err != nil {
		t.Fatalf("点击重置失败: %v", err)
	}
	gotSubmit.Frame()
	if submitResult.Get() != "已重置" || submitName.Get() != "" {
		t.Fatalf("重置后 result=%q name=%q", submitResult.Get(), submitName.Get())
	}

	// 禁用 / 只读输入、静态 Invalid、动态 InvalidSignal：零值新字段下整图逐像素
	// 与旧实现一致（Initial + 切换 InvalidSignal 后）。
	invalid := ui.NewSignal(false)
	stateBuild := func(legacy bool) *ui.Tester {
		return newFormExtrasTester(t, 390, 460, func() {
			items := []FormItemConfig{
				{Label: "动态校验", InvalidSignal: invalid, InvalidText: "动态错误", Help: "动态帮助", Child: func() {
					Input(ui.NewSignal("138"), InputDisabled(true), InputPlaceholder("禁用输入"))
				}},
				{Label: "只读项", Help: "只读帮助", Child: func() {
					Input(ui.NewSignal("只读内容"), InputReadOnly(true), InputPlaceholder("只读占位"))
				}},
				{Label: "静态错误", Invalid: true, InvalidText: "固定错误", Child: func() {
					Input(ui.NewSignal(""), InputPlaceholder("静态输入"))
				}},
			}
			if legacy {
				formExtrasLegacyForm(items)
			} else {
				Form(items)
			}
		})
	}
	gotState, wantState := stateBuild(false), stateBuild(true)
	formExtrasSameImage(t, gotState, wantState, "禁用/只读/InvalidSignal 初始整图应与基线一致")
	invalid.Set(true)
	gotState.Frame()
	wantState.Frame()
	formExtrasSameImage(t, gotState, wantState, "InvalidSignal 切换后整图应与基线一致")

	// 旧 FormFooter 自动绑定提交的 footer 布局也不受新字段影响。
	footerBuild := func(legacy bool) *ui.Tester {
		return newFormExtrasTester(t, 390, 360, func() {
			items := []FormItemConfig{{Label: "姓名", Child: func() { Input(ui.NewSignal("")) }}}
			opts := []FormOption{FormFooter(func() {
				Button("重置", ButtonFill(FillOutline), ButtonOnClick(func() {}))
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			})}
			if legacy {
				formExtrasLegacyForm(items, opts...)
			} else {
				Form(items, opts...)
			}
		})
	}
	formExtrasSameImage(t, footerBuild(false), footerBuild(true), "旧式 FormFooter 整图应与基线一致")
}

// TestFormExtrasLayoutHorizontalVertical：Extra 字符串与 ExtraContent 节点在
// 水平 / 垂直布局都位于行最右侧、右对齐、不与 Child 重叠，读屏可定位；额外
// 节点不把整行包装成 RoleButton。
func TestFormExtrasLayoutHorizontalVertical(t *testing.T) {
	sw := ui.NewSignal(false)
	tt := newFormExtrasTester(t, 390, 340, func() {
		Form([]FormItemConfig{
			{Label: "姓名", Extra: "查看", Arrow: true, Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("姓名输入"))
			}},
			{Label: "通知", ExtraContent: func() {
				ui.Row().Style(s.Gap(dip8), s.Align(s.Center)).Children(func() {
					Badge("3")
					Switch(sw, SwitchAriaLabel("通知开关"))
				})
			}, Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("通知输入"))
			}},
			{Label: "操作", ExtraContent: func() {
				Button("内嵌操作", ButtonSize(SizeSmall), ButtonOnClick(func() {}))
			}, Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("操作输入"))
			}},
		})
	})

	// 第一行：旧 label 宽度与输入列左缘保持不变；Extra 在右槽、箭头在其后。
	labelR := formExtrasMustFind(t, tt, "姓名")
	formExtrasNear(t, labelR.X, 16, 0.1, "水平 label X")
	in1 := formExtrasMustFind(t, tt, "姓名输入")
	formExtrasNear(t, in1.X, 16+17*6.8+12, 0.1, "水平输入列 X")
	extraText := formExtrasMustFind(t, tt, "查看")
	if extraText.X < formExtrasRight(in1)-0.1 {
		t.Fatalf("Extra 与 Child 重叠: input=%+v extra=%+v", in1, extraText)
	}
	// 箭头槽 = 4px padding + 19px icon = 23px，extra 右缘停在 390-12-23=355。
	formExtrasNear(t, formExtrasRight(extraText), 390-12-(dip4+dip19), 1.0, "Extra 右缘（Arrow 在右侧）")
	if _, ok := tt.AccessNamed("查看"); !ok {
		t.Fatal("Extra 字符串应出现在读屏树")
	}

	// 第二行：ExtraContent 里的 Badge + Switch 自然排布在最右；Switch 右缘贴
	// 内容右缘 378，读屏仍为可聚焦 RoleSwitch。
	in2 := formExtrasMustFind(t, tt, "通知输入")
	swInfo, ok := tt.AccessByRole(ui.RoleSwitch, "通知开关")
	if !ok || !swInfo.Focusable {
		t.Fatalf("ExtraContent 内 Switch 应可聚焦: ok=%v info=%+v", ok, swInfo)
	}
	if swInfo.Bounds.X < formExtrasRight(in2)-0.1 {
		t.Fatalf("ExtraContent 与 Child 重叠: input=%+v switch=%+v", in2, swInfo.Bounds)
	}
	formExtrasNear(t, formExtrasRight(swInfo.Bounds), 378, 0.5, "ExtraContent Switch 右缘")
	if _, ok := tt.Find("3"); !ok {
		t.Fatal("ExtraContent 内 Badge 应渲染")
	}

	// 第三行：ExtraContent 内 Button 亦可定位/可聚焦，右缘同样右对齐。
	in3 := formExtrasMustFind(t, tt, "操作输入")
	btnInfo, ok := tt.AccessByRole(ui.RoleButton, "内嵌操作")
	if !ok || !btnInfo.Focusable {
		t.Fatalf("ExtraContent 内 Button 应可聚焦: ok=%v info=%+v", ok, btnInfo)
	}
	if btnInfo.Bounds.X < formExtrasRight(in3)-0.1 {
		t.Fatalf("ExtraContent Button 与 Child 重叠: input=%+v btn=%+v", in3, btnInfo.Bounds)
	}
	formExtrasNear(t, formExtrasRight(btnInfo.Bounds), 378, 0.5, "ExtraContent Button 右缘")

	// 旧表单作用域/读屏不变：输入框名称继承 Label、描述为空；整行不成为按钮。
	inInfo, ok := tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok || !inInfo.Focusable || inInfo.Description != "" {
		t.Fatalf("水平字段读屏信息异常: ok=%v info=%+v", ok, inInfo)
	}
	for _, name := range []string{"姓名", "通知", "操作"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Fatalf("含 extra 的 FormItem 不应把整行包装为 RoleButton（%q）", name)
		}
		if _, ok := tt.AccessByRole(ui.RoleLink, name); ok {
			t.Fatalf("含 extra 的 FormItem 不应把整行包装为 RoleLink（%q）", name)
		}
	}
	// 垂直布局：主列（标题/Child/帮助）保持 x=16 对齐，右槽只在主列右侧且垂直居中。
	swV := ui.NewSignal(false)
	ttv := newFormExtrasTester(t, 390, 320, func() {
		Form([]FormItemConfig{
			{Label: "收货人姓名", Required: true, Help: "请填写真实姓名", Extra: "查看", Arrow: true, Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("收货输入"))
			}},
			{Label: "通知设置", ExtraContent: func() {
				Switch(swV, SwitchAriaLabel("纵向开关"))
			}, Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("通知输入"))
			}},
		}, FormVertical(true))
	})
	vLabel := formExtrasMustFind(t, ttv, "收货人姓名")
	vInput := formExtrasMustFind(t, ttv, "收货输入")
	vHelp := formExtrasMustFind(t, ttv, "请填写真实姓名")
	vExtra := formExtrasMustFind(t, ttv, "查看")
	for _, r := range []ui.Rect{vLabel, vInput, vHelp} {
		formExtrasNear(t, r.X, 16, 0.1, "垂直主列左对齐")
	}
	if !(vLabel.Y < vInput.Y && vInput.Y < vHelp.Y) {
		t.Fatalf("垂直顺序应为 label < input < help: label=%+v input=%+v help=%+v", vLabel, vInput, vHelp)
	}
	if vExtra.X < formExtrasRight(vInput)-0.1 || vExtra.X < formExtrasRight(vHelp)-0.1 {
		t.Fatalf("垂直 Extra 与主列重叠: input=%+v help=%+v extra=%+v", vInput, vHelp, vExtra)
	}
	formExtrasNear(t, formExtrasRight(vExtra), 390-12-(dip4+dip19), 1.0, "垂直 Extra 右缘")
	if _, ok := ttv.AccessNamed("查看"); !ok {
		t.Fatal("垂直 Extra 应出现在读屏树")
	}
	// 垂直 label 在 main 内：帮助文案作为 Description 仍挂在输入框上。
	vInfo, ok := ttv.AccessByRole(ui.RoleTextField, "收货人姓名")
	if !ok || vInfo.Description != "请填写真实姓名" || vInfo.Invalid {
		t.Fatalf("垂直字段读屏信息异常: ok=%v info=%+v", ok, vInfo)
	}
	vSw, ok := ttv.AccessByRole(ui.RoleSwitch, "纵向开关")
	if !ok || !vSw.Focusable {
		t.Fatalf("垂直 ExtraContent Switch 应可聚焦: ok=%v info=%+v", ok, vSw)
	}
	vIn2 := formExtrasMustFind(t, ttv, "通知输入")
	if vSw.Bounds.X < formExtrasRight(vIn2)-0.1 {
		t.Fatalf("垂直 ExtraContent 与 Child 重叠: input=%+v switch=%+v", vIn2, vSw.Bounds)
	}
	formExtrasNear(t, formExtrasRight(vSw.Bounds), 378, 0.5, "垂直 ExtraContent Switch 右缘")
	if _, ok := ttv.AccessByRole(ui.RoleButton, "收货人姓名"); ok {
		t.Fatal("垂直含 extra 的 FormItem 不应成为 RoleButton")
	}
}

// TestFormExtrasArrowSlotsAndOrder：默认箭头 = IconRightOutline 19DIP Light
// (+4px 左 padding)；ArrowIcon SVG 自定义、无效 SVG 回落；ArrowContent 优先且
// 单独非 nil 即显示；nil/空字段不显示；Extra 在左、Arrow 在最右。
func TestFormExtrasArrowSlotsAndOrder(t *testing.T) {
	tok := Light()
	single := func(item FormItemConfig) *ui.Tester {
		item.Label = "姓名"
		item.Child = func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) }
		return newFormExtrasTester(t, 390, 120, func() { Form([]FormItemConfig{item}) })
	}
	heartContent := func() { Icon(IconHeartFill, IconColor(tok.Light), IconSizeDIP(19)) }
	rightContent := func() { Icon(IconRightOutline, IconColor(tok.Light), IconSizeDIP(19)) }

	base := single(FormItemConfig{})
	arrowDefault := single(FormItemConfig{Arrow: true})
	arrowIconRight := single(FormItemConfig{ArrowIcon: IconRightOutline})
	arrowIconHeart := single(FormItemConfig{ArrowIcon: IconHeartFill})
	arrowContentRight := single(FormItemConfig{ArrowContent: rightContent})
	arrowContentHeart := single(FormItemConfig{ArrowContent: heartContent})
	arrowContentOnlyHeart := single(FormItemConfig{ArrowContent: heartContent})
	arrowContentOverride := single(FormItemConfig{
		Arrow: true, ArrowIcon: IconRightOutline, ArrowContent: heartContent,
	})
	arrowInvalidIcon := single(FormItemConfig{ArrowIcon: "not-an-svg"})
	arrowNilFields := single(FormItemConfig{Arrow: false, ArrowIcon: "", ArrowContent: nil})

	if bytes.Equal(base.Image().Pix, arrowDefault.Image().Pix) {
		t.Fatal("Arrow:true 应单独显示箭头")
	}
	formExtrasSameImage(t, arrowDefault, arrowIconRight, "默认箭头应等于显式 IconRightOutline（19DIP/Light）")
	formExtrasSameImage(t, arrowDefault, arrowContentRight, "ArrowContent 渲染默认图标应与默认箭头一致")
	if bytes.Equal(arrowIconRight.Image().Pix, arrowIconHeart.Image().Pix) {
		t.Fatal("ArrowIcon 自定义心跳图标应改变渲染")
	}
	formExtrasSameImage(t, arrowIconHeart, arrowContentHeart, "ArrowContent 应渲染任意自定义箭头节点")
	formExtrasSameImage(t, arrowContentOnlyHeart, arrowIconHeart, "ArrowContent 单独非 nil 应显示箭头")
	formExtrasSameImage(t, arrowContentOverride, arrowIconHeart, "ArrowContent 应优先于 ArrowIcon")
	formExtrasSameImage(t, arrowInvalidIcon, arrowDefault, "无效 ArrowIcon 应回落默认箭头")
	formExtrasSameImage(t, arrowNilFields, base, "新字段零值/nil 不应显示箭头")
	if _, ok := base.AccessByRole(ui.RoleButton, "姓名"); ok {
		t.Fatal("Arrow 单独显示不应让 FormItem 成为 RoleButton")
	}
	if _, ok := arrowDefault.AccessByRole(ui.RoleButton, "姓名"); ok {
		t.Fatal("Arrow 单独显示不应让 FormItem 成为 RoleButton（arrowDefault）")
	}

	// 默认箭头像素证据：与 base 的差异应落在最右内容区（390-12 内），尺寸不超过
	// 19DIP 图标框，包含 Light (#ccc) 实体像素；无左 padding 时图标会更靠左。
	d := formExtrasDiffBounds(base, arrowDefault)
	if d.count == 0 {
		t.Fatal("Arrow:true 未绘制任何箭头像素")
	}
	if d.x0 < 390-12-19 || d.x1 >= 390-12 || d.y0 < 0 || d.y1 > 100 {
		t.Fatalf("默认箭头应位于内容最右侧 19DIP 槽内: bbox=(%d,%d)-(%d,%d)", d.x0, d.y0, d.x1, d.y1)
	}
	if d.x1-d.x0+1 > 19 || d.y1-d.y0+1 > 19 {
		t.Fatalf("默认箭头超出 19DIP 图标框: bbox=(%d,%d)-(%d,%d)", d.x0, d.y0, d.x1, d.y1)
	}
	foundLight := false
	img := arrowDefault.Image()
	for y := d.y0; y <= d.y1 && !foundLight; y++ {
		for x := d.x0; x <= d.x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R == tok.Light.R && p.G == tok.Light.G && p.B == tok.Light.B && p.A != 0 {
				foundLight = true
				break
			}
		}
	}
	if !foundLight {
		t.Fatalf("默认箭头未发现 Light 主题色 %v 的像素（bbox=%+v）", tok.Light, d)
	}

	// Extra + Arrow 顺序与左 padding 4px：无箭头时 Extra 右缘 378；有箭头时右缘
	// 少 23px（=4px padding + 19px 图标），且箭头像素在 Extra 右侧。
	extraOnly := single(FormItemConfig{Extra: "查看"})
	extraArrow := single(FormItemConfig{Extra: "查看", Arrow: true})
	extraOnlyR := formExtrasMustFind(t, extraOnly, "查看")
	extraArrowR := formExtrasMustFind(t, extraArrow, "查看")
	formExtrasNear(t, formExtrasRight(extraOnlyR), 378, 0.5, "无箭头 Extra 右缘")
	delta := formExtrasRight(extraOnlyR) - formExtrasRight(extraArrowR)
	if delta < 22.5 || delta > 23.5 {
		t.Fatalf("Arrow 槽宽度应=%v(4+19): got=%.2f (extraOnly=%+v extraArrow=%+v)", dip4+dip19, delta, extraOnlyR, extraArrowR)
	}
	if d.x0 < int(math.Floor(float64(formExtrasRight(extraArrowR)))) {
		t.Fatalf("箭头应位于 Extra 右侧: arrow.x0=%d extra.right=%.2f", d.x0, formExtrasRight(extraArrowR))
	}
	arrowInput := formExtrasMustFind(t, extraArrow, "姓名输入")
	if arrowInput.X+arrowInput.W > extraArrowR.X+0.1 {
		t.Fatalf("Extra+Arrow 不应与 Child 重叠: input=%+v extra=%+v", arrowInput, extraArrowR)
	}

	// 自定义文字箭头节点：等价于任意 ArrowContent，可定位/读屏。
	textArrow := single(FormItemConfig{ArrowContent: func() { ui.Text("自定义箭头") }})
	if _, ok := textArrow.Find("自定义箭头"); !ok {
		t.Fatal("ArrowContent 自定义节点应渲染")
	}
	if _, ok := textArrow.AccessNamed("自定义箭头"); !ok {
		t.Fatal("ArrowContent 自定义节点应出现在读屏树")
	}
}

// TestFormExtrasLongAndNarrow：390/320 窄宽下长 Extra 字符串单行截断、长
// ExtraContent 节点换行、长 Label 换行、缺 Label，都不溢出/不互相重叠。
func TestFormExtrasLongAndNarrow(t *testing.T) {
	longExtra := "这是一段非常非常非常非常非常非常非常非常非常长的右侧附加文字"
	longLabel := "这是一个非常非常非常非常非常非常长的表单项标签文字"

	checkNoOverlap := func(t *testing.T, input, extra ui.Rect, what string) {
		t.Helper()
		if formExtrasRight(input) > extra.X+0.1 {
			t.Fatalf("%s: Child 与 Extra 重叠 input=%+v extra=%+v", what, input, extra)
		}
	}
	checkInside := func(t *testing.T, r ui.Rect, w float32, what string) {
		t.Helper()
		if r.X < 0 || formExtrasRight(r) > w+0.1 || r.Y < 0 {
			t.Fatalf("%s 超出窗口 %.0f 宽: %+v", what, w, r)
		}
	}

	// 1) 水平 390：长 Extra 字符串 + Arrow；单行截断、右缘 355、700% 上限。
	h390 := newFormExtrasTester(t, 390, 160, func() {
		Form([]FormItemConfig{{Label: "姓名", Extra: longExtra, Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
		}}})
	})
	hIn := formExtrasMustFind(t, h390, "请输入姓名")
	hR, ok := h390.Find(longExtra)
	if !ok {
		t.Fatal("长 Extra 字符串应可定位（截断后仍保留节点）")
	}
	checkNoOverlap(t, hIn, hR, "长 Extra 水平 390")
	checkInside(t, hR, 390, "长 Extra 水平 390")
	formExtrasNear(t, formExtrasRight(hR), 390-12-(dip4+dip19), 1.0, "长 Extra 右缘")
	if hR.H > 22.5+0.6 {
		t.Fatalf("长 Extra 字符串应 SingleLine 单行截断: H=%.2f want≈22.5", hR.H)
	}
	rightWrap390 := float32(390 - 16 - 12 - (17*6.8 + 12))
	if hR.W > rightWrap390*0.70+0.1 {
		t.Fatalf("长 Extra 宽度 %.2f 超过右槽 70%% 上限 %.2f", hR.W, rightWrap390*0.70)
	}
	if hIn.W <= 0 {
		t.Fatalf("长 Extra 下 Child 仍应获得正宽度: %+v", hIn)
	}

	// 2) 水平 320：长 Extra + Arrow 仍不溢出、不挤没 Child。
	h320 := newFormExtrasTester(t, 320, 160, func() {
		Form([]FormItemConfig{{Label: "姓名", Extra: longExtra, Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
		}}})
	})
	h320In := formExtrasMustFind(t, h320, "请输入姓名")
	h320R := formExtrasMustFind(t, h320, longExtra)
	checkNoOverlap(t, h320In, h320R, "长 Extra 水平 320")
	checkInside(t, h320R, 320, "长 Extra 水平 320")
	formExtrasNear(t, formExtrasRight(h320R), 320-12-(dip4+dip19), 1.0, "长 Extra 320 右缘")
	if h320In.W <= 0 {
		t.Fatalf("长 Extra 窄宽下 Child 仍应获得正宽度: %+v", h320In)
	}
	rightWrap320 := float32(320 - 16 - 12 - (17*6.8 + 12))
	if h320R.W > rightWrap320*0.70+0.1 {
		t.Fatalf("320 长 Extra 宽度 %.2f 超过右槽 70%% 上限 %.2f", h320R.W, rightWrap320*0.70)
	}

	// 3) 水平 320：长 Label 换行，留在 label 列内；输入/extra 不越界。
	ll := newFormExtrasTester(t, 320, 240, func() {
		Form([]FormItemConfig{{Label: longLabel, Extra: "查看", Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
		}}})
	})
	llLabel := formExtrasMustFind(t, ll, longLabel)
	if llLabel.H <= 25.5*2 {
		t.Fatalf("长 Label 水平应换行成多行: H=%.2f", llLabel.H)
	}
	if formExtrasRight(llLabel) > 16+17*6.8+0.1 {
		t.Fatalf("长 Label 应留在 label 列内: %+v", llLabel)
	}
	llIn := formExtrasMustFind(t, ll, "请输入姓名")
	llExtra := formExtrasMustFind(t, ll, "查看")
	checkNoOverlap(t, llIn, llExtra, "长 Label 水平 320")
	checkInside(t, llExtra, 320, "长 Label 水平 Extra")
	if formExtrasRight(llIn) > llExtra.X+0.1 {
		t.Fatalf("长 Label 时输入列不应被超过: input=%+v extra=%+v", llIn, llExtra)
	}

	// 4) 垂直 320：长 Label 换行并在主列内；主列与 Extra 不重叠，不溢出。
	lv := newFormExtrasTester(t, 320, 280, func() {
		Form([]FormItemConfig{{Label: longLabel, Extra: longExtra, Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
		}}}, FormVertical(true))
	})
	lvLabel := formExtrasMustFind(t, lv, longLabel)
	if lvLabel.H <= 22.5*2 {
		t.Fatalf("长 Label 垂直应换行成多行: H=%.2f", lvLabel.H)
	}
	lvIn := formExtrasMustFind(t, lv, "请输入姓名")
	lvExtra := formExtrasMustFind(t, lv, longExtra)
	checkNoOverlap(t, lvIn, lvExtra, "长 Label 垂直 320")
	checkInside(t, lvExtra, 320, "长 Label 垂直 Extra")
	if formExtrasRight(lvLabel) > lvExtra.X+0.1 {
		t.Fatalf("垂直长 Label 应留在主列内: label=%+v extra=%+v", lvLabel, lvExtra)
	}
	if lvLabel.X != 16 || lvIn.X != 16 {
		t.Fatalf("垂直长 Label/输入应左对齐 16: label=%+v input=%+v", lvLabel, lvIn)
	}

	// 5) 水平 320：ExtraContent 自定义长文本应换行、不裁切/不溢出，且不压到 Child。
	lc := newFormExtrasTester(t, 320, 240, func() {
		Form([]FormItemConfig{{Label: "姓名", ExtraContent: func() { ui.Text(longExtra) }, Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
		}}})
	})
	lcIn := formExtrasMustFind(t, lc, "请输入姓名")
	lcExtra := formExtrasMustFind(t, lc, longExtra)
	if lcExtra.H <= 22.5+0.6 {
		t.Fatalf("长 ExtraContent 文本应换行而非单行裁切: H=%.2f", lcExtra.H)
	}
	checkNoOverlap(t, lcIn, lcExtra, "长 ExtraContent 320")
	checkInside(t, lcExtra, 320, "长 ExtraContent 320")
	if pad := lcExtra.X - formExtrasRight(lcIn); pad < dip12-0.5 || pad > dip12+0.5 {
		t.Fatalf("ExtraContent 应保留 12px 左内边距: got=%.2f input=%+v text=%+v", pad, lcIn, lcExtra)
	}

	// 6) 缺 Label：输入仍从 16 起，Extra 仍右对齐，不 panic/不溢出。
	nl := newFormExtrasTester(t, 320, 160, func() {
		Form([]FormItemConfig{{Extra: longExtra, Arrow: true, Child: func() {
			Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("无标签占位"))
		}}})
	})
	nlIn, ok := nl.AccessByRole(ui.RoleTextField, "无标签输入")
	if !ok {
		t.Fatal("缺 Label 时显式 AriaLabel 应保留")
	}
	nlExtra := formExtrasMustFind(t, nl, longExtra)
	checkNoOverlap(t, nlIn.Bounds, nlExtra, "缺 Label 320")
	checkInside(t, nlExtra, 320, "缺 Label Extra")
	formExtrasNear(t, nlIn.Bounds.X, 16, 0.1, "缺 Label 输入左缘")
	formExtrasNear(t, formExtrasRight(nlExtra), 320-12-(dip4+dip19), 1.0, "缺 Label Extra 右缘")
}

// TestFormExtrasInvalidHelpWithSlots：带 Extra/Arrow 时 Invalid / InvalidSignal /
// Help 的错误/帮助文案仍显示在 Child 下方主列内，不与右侧槽重叠；子输入 ARIA
// invalid/description 保持不变。
func TestFormExtrasInvalidHelpWithSlots(t *testing.T) {
	const (
		helpText    = "请输入常用手机号"
		invalidText = "手机号格式不正确"
	)
	invalid := ui.NewSignal(false)
	tt := newFormExtrasTester(t, 390, 220, func() {
		Form([]FormItemConfig{{
			Label: "手机号", InvalidSignal: invalid, InvalidText: invalidText, Help: helpText,
			Extra: "已绑定", Arrow: true,
			Child: func() {
				Input(ui.NewSignal("138"), InputPlaceholder("手机号输入"))
			},
		}})
	})
	fieldR := formExtrasMustFind(t, tt, "手机号输入")
	extraR := formExtrasMustFind(t, tt, "已绑定")
	helpR := formExtrasMustFind(t, tt, helpText)
	if helpR.Y < formExtrasBottom(fieldR) {
		t.Fatalf("Help 应在 Child 下方: help=%+v field=%+v", helpR, fieldR)
	}
	formExtrasNear(t, helpR.X, fieldR.X, 0.1, "Help 与 Child 左对齐")
	if formExtrasRight(helpR) > extraR.X+0.1 {
		t.Fatalf("Help 不应压到右侧 Extra: help=%+v extra=%+v", helpR, extraR)
	}
	if _, ok := tt.Find(invalidText); ok {
		t.Fatal("未 invalid 时不应显示 InvalidText")
	}
	info, ok := tt.AccessByRole(ui.RoleTextField, "手机号")
	if !ok || info.Invalid || info.Description != helpText {
		t.Fatalf("非错误态读屏信息异常: ok=%v info=%+v", ok, info)
	}

	invalid.Set(true)
	tt.Frame()
	invalidR := formExtrasMustFind(t, tt, invalidText)
	if _, ok := tt.Find(helpText); ok {
		t.Fatal("invalid 时错误文案应优先于 Help")
	}
	if invalidR.Y < formExtrasBottom(fieldR) {
		t.Fatalf("错误文案应在 Child 下方: invalid=%+v field=%+v", invalidR, fieldR)
	}
	formExtrasNear(t, invalidR.X, fieldR.X, 0.1, "错误文案与 Child 左对齐")
	if formExtrasRight(invalidR) > extraR.X+0.1 {
		t.Fatalf("错误文案不应压到右侧 Extra: invalid=%+v extra=%+v", invalidR, extraR)
	}
	info, ok = tt.AccessByRole(ui.RoleTextField, "手机号")
	if !ok || !info.Invalid || info.Description != invalidText {
		t.Fatalf("错误态读屏信息异常: ok=%v info=%+v", ok, info)
	}

	// 垂直布局 + 静态 Invalid：label < input < error，均在主列 x=16，错误文案右缘
	// 不超过右侧槽；Extra 仍在最右。
	ttv := newFormExtrasTester(t, 390, 240, func() {
		Form([]FormItemConfig{{
			Label: "手机号", Invalid: true, InvalidText: invalidText, Help: helpText,
			Extra: "已绑定", Arrow: true,
			Child: func() {
				Input(ui.NewSignal("138"), InputPlaceholder("垂直手机号输入"))
			},
		}}, FormVertical(true))
	})
	vLabel := formExtrasMustFind(t, ttv, "手机号")
	vField := formExtrasMustFind(t, ttv, "垂直手机号输入")
	vInvalid := formExtrasMustFind(t, ttv, invalidText)
	vExtra := formExtrasMustFind(t, ttv, "已绑定")
	if !(vLabel.Y < vField.Y && vField.Y < vInvalid.Y) {
		t.Fatalf("垂直顺序应为 label < input < invalid: label=%+v field=%+v invalid=%+v", vLabel, vField, vInvalid)
	}
	for _, r := range []ui.Rect{vLabel, vField, vInvalid} {
		formExtrasNear(t, r.X, 16, 0.1, "垂直错误主列左对齐")
	}
	if formExtrasRight(vInvalid) > vExtra.X+0.1 {
		t.Fatalf("垂直错误文案不应压到 Extra: invalid=%+v extra=%+v", vInvalid, vExtra)
	}
	vInfo, ok := ttv.AccessByRole(ui.RoleTextField, "手机号")
	if !ok || !vInfo.Invalid || vInfo.Description != invalidText {
		t.Fatalf("垂直错误态读屏信息异常: ok=%v info=%+v", ok, vInfo)
	}
}

// TestFormExtrasExtraContentClickIsolation：ExtraContent 内 Switch / Button 点击
// 只触发自身，不提交、不聚焦 Child 输入、不误触其它；Child 禁用不改变 Extra
// 交互；旧式 FormFooter 自动提交也不被 Extra 内无回调 Button 触发。
func TestFormExtrasExtraContentClickIsolation(t *testing.T) {
	name := ui.NewSignal("")
	sw := ui.NewSignal(false)
	swDisabledChild := ui.NewSignal(false)
	btnClicks, disabledBtnClicks, submits := 0, 0, 0
	tt := newFormExtrasTester(t, 390, 480, func() {
		Form([]FormItemConfig{
			{
				Label: "姓名", Required: true, Help: "请输入真实姓名",
				ExtraContent: func() {
					Switch(sw, SwitchAriaLabel("订阅开关"))
				},
				Child: func() {
					Input(name, InputPlaceholder("请输入姓名"))
				},
			},
			{
				Label: "操作",
				ExtraContent: func() {
					ui.Row().Style(s.Gap(dip8), s.Align(s.Center)).Children(func() {
						Button("内嵌操作", ButtonSize(SizeSmall), ButtonOnClick(func() { btnClicks++ }))
						Button("空回调", ButtonSize(SizeSmall))
					})
				},
				Child: func() {
					Input(ui.NewSignal(""), InputPlaceholder("操作输入"))
				},
			},
			{
				Label: "禁用输入项",
				ExtraContent: func() {
					ui.Row().Style(s.Gap(dip8), s.Align(s.Center)).Children(func() {
						Switch(swDisabledChild, SwitchAriaLabel("禁用子项开关"))
						Button("禁用子项按钮", ButtonSize(SizeSmall), ButtonOnClick(func() { disabledBtnClicks++ }))
					})
				},
				Child: func() {
					Input(ui.NewSignal("固定"), InputDisabled(true), InputPlaceholder("禁用输入"))
				},
			},
		},
			FormFooter(func() {
				Button("提交", ButtonColor(ColorPrimary), ButtonBlock())
			}),
			FormOnSubmit(func() { submits++ }))
	})

	inputInfo, ok := tt.AccessByRole(ui.RoleTextField, "姓名")
	if !ok || !inputInfo.Focusable || inputInfo.Description != "请输入真实姓名" {
		t.Fatalf("Child 输入读屏信息异常: ok=%v info=%+v", ok, inputInfo)
	}
	inputFocused := func() bool {
		info, ok := tt.AccessByRole(ui.RoleTextField, "姓名")
		return ok && info.Focused
	}
	disabledInputFocused := func() bool {
		info, ok := tt.AccessByRole(ui.RoleTextField, "禁用输入项")
		return ok && info.Focused
	}
	swInfo, ok := tt.AccessByRole(ui.RoleSwitch, "订阅开关")
	if !ok || !swInfo.Focusable {
		t.Fatalf("订阅开关应可聚焦: ok=%v info=%+v", ok, swInfo)
	}
	btnInfo, ok := tt.AccessByRole(ui.RoleButton, "内嵌操作")
	if !ok || !btnInfo.Focusable {
		t.Fatalf("内嵌操作按钮应可聚焦: ok=%v info=%+v", ok, btnInfo)
	}
	plainInfo, ok := tt.AccessByRole(ui.RoleButton, "空回调")
	if !ok {
		t.Fatalf("空回调按钮应存在: info=%+v", plainInfo)
	}
	// 行本体不因 ExtraContent 而变成可点角色；额外控件仍在读屏树。
	if _, ok := tt.AccessByRole(ui.RoleButton, "姓名"); ok {
		t.Fatal("含 ExtraContent 的 FormItem 不应把整行包装为 RoleButton")
	}

	// Switch 点击：只切换自身，不提交、不聚焦 Child 输入、不触按钮。
	tt.ClickAt(swInfo.Bounds.Center())
	if !sw.Get() || btnClicks != 0 || submits != 0 || inputFocused() {
		t.Fatalf("点 ExtraContent Switch: sw=%v btn=%d submit=%d inputFocused=%v", sw.Get(), btnClicks, submits, inputFocused())
	}

	// Button 点击：只触发自身，不提交、不聚焦输入、不误触其它。
	tt.ClickAt(btnInfo.Bounds.Center())
	if btnClicks != 1 || submits != 0 || inputFocused() {
		t.Fatalf("点 ExtraContent Button: btn=%d submit=%d inputFocused=%v", btnClicks, submits, inputFocused())
	}
	// 无 OnClick 的额外 Button 不得被旧式 FormFooter 自动绑定为提交。
	tt.ClickAt(plainInfo.Bounds.Center())
	if submits != 0 {
		t.Fatalf("ExtraContent 内无回调 Button 不应触发旧式自动提交: submits=%d", submits)
	}

	// Child 输入仍正常工作：聚焦、键入更新信号；随后点额外 Switch 不抢输入值。
	if err := tt.Focus("请输入姓名"); err != nil {
		t.Fatalf("聚焦 Child 输入失败: %v", err)
	}
	if !inputFocused() {
		t.Fatal("Child 输入应可获得焦点")
	}
	tt.Type("张")
	if name.Get() != "张" {
		t.Fatalf("Child 输入键入后 signal=%q want 张", name.Get())
	}
	tt.ClickAt(swInfo.Bounds.Center())
	if sw.Get() || submits != 0 || inputFocused() {
		t.Fatalf("输入聚焦后点 Switch: sw=%v submit=%d inputFocused=%v", sw.Get(), submits, inputFocused())
	}
	if name.Get() != "张" {
		t.Fatalf("点 ExtraContent Switch 不应改动 Child 值: %q", name.Get())
	}

	// Child 禁用：ExtraContent 内 Switch/Button 仍可操作，点击也不聚焦禁用输入。
	disInput, ok := tt.AccessByRole(ui.RoleTextField, "禁用输入项")
	if !ok || !disInput.Disabled || disInput.Focusable {
		t.Fatalf("禁用 Child 应为 Disabled/不可聚焦: ok=%v info=%+v", ok, disInput)
	}
	disSw, ok := tt.AccessByRole(ui.RoleSwitch, "禁用子项开关")
	if !ok || disSw.Disabled || !disSw.Focusable {
		t.Fatalf("Child 禁用不应使 ExtraContent Switch 禁用: ok=%v info=%+v", ok, disSw)
	}
	disBtn, ok := tt.AccessByRole(ui.RoleButton, "禁用子项按钮")
	if !ok || disBtn.Disabled || !disBtn.Focusable {
		t.Fatalf("Child 禁用不应使 ExtraContent Button 禁用: ok=%v info=%+v", ok, disBtn)
	}
	tt.ClickAt(disInput.Bounds.Center())
	if disabledInputFocused() {
		t.Fatal("禁用 Child 输入不应获得焦点")
	}
	tt.ClickAt(disSw.Bounds.Center())
	if !swDisabledChild.Get() || submits != 0 || disabledInputFocused() {
		t.Fatalf("Child 禁用时点 Extra Switch: sw=%v submit=%d inputFocused=%v", swDisabledChild.Get(), submits, disabledInputFocused())
	}
	tt.ClickAt(disBtn.Bounds.Center())
	if disabledBtnClicks != 1 || submits != 0 || disabledInputFocused() {
		t.Fatalf("Child 禁用时点 Extra Button: clicks=%d submit=%d inputFocused=%v", disabledBtnClicks, submits, disabledInputFocused())
	}

	// 最后旧式 footer 提交仍可正常触发。
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if submits != 1 {
		t.Fatalf("提交回调触发 %d 次 want 1", submits)
	}
}

// TestFormExtrasMissingLabelNarrow 补充缺 Label 的读屏和像素定位（长宽场景已
// 在 TestFormExtrasLongAndNarrow 覆盖；这里确认无 Label 时 Label 关联为空而
// 显式 AriaLabel 仍生效，且不会误触整个表单提交）。
func TestFormExtrasMissingLabelAccessibility(t *testing.T) {
	submits := 0
	tt := newFormExtrasTester(t, 390, 180, func() {
		Form([]FormItemConfig{
			{Extra: "附加说明", Child: func() {
				Input(ui.NewSignal(""), InputAriaLabel("显式名称"), InputPlaceholder("无标签占位"))
			}},
		}, FormFooter(func() {
			Button("提交", ButtonColor(ColorPrimary), ButtonBlock(), ButtonOnClick(func() { submits++ }))
		}))
	})
	info, ok := tt.AccessByRole(ui.RoleTextField, "显式名称")
	if !ok || !info.Focusable {
		t.Fatalf("缺 Label 时显式 AriaLabel 应生效: ok=%v info=%+v", ok, info)
	}
	if info.Description != "" {
		t.Fatalf("缺 Label 且无 Help 时 Description 应为空: %q", info.Description)
	}
	if _, ok := tt.AccessNamed("附加说明"); !ok {
		t.Fatal("缺 Label 时 Extra 仍应出现在读屏树")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "显式名称"); ok {
		t.Fatal("缺 Label 的 FormItem 不应把整行包装为 RoleButton")
	}
	// 旧提交按钮不被额外槽影响。
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	if submits != 1 {
		t.Fatalf("提交回调触发 %d 次 want 1", submits)
	}
}

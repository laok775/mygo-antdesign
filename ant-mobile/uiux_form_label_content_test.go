package antmobile

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormItemConfig.LabelContent 的 UI/UX 测试（仅 label 位置的视觉节点替换）。
// 语义约定（与 form.go godoc 一致）：
//   - LabelContent 非 nil 且返回有效 Element 时替换 label 处的可见文本；
//     nil / 返回零值 Element 回退旧 Label 文本，整图逐像素不变；
//   - Label 仍是字段键/错误归属、控件 LabelledBy 读屏名与 LabelHelp 的 %s；
//     Required 星号仍在自定义节点前，LabelHelp 按钮仍是节点后的独立焦点项；
//   - 自定义节点受已有 label 槽宽度约束（水平 6.8em 列、垂直主列），不改变
//     控件列、右侧 Extra/Arrow 槽、行高对齐与错误/帮助反馈布局；
//   - Label=="" + LabelContent 仍绘制视觉节点但不构造可命名锚点，不宣称
//     完整可访问名；LabelContent 不参与 Rules / FormInstance / 提交或值模型。

func formLabelContentRight(r ui.Rect) float32   { return r.X + r.W }
func formLabelContentBottom(r ui.Rect) float32  { return r.Y + r.H }
func formLabelContentCenterY(r ui.Rect) float32 { return r.Y + r.H/2 }

func formLabelContentInside(t *testing.T, r ui.Rect, w, h float32, what string) {
	t.Helper()
	if r.X < -0.5 || r.Y < -0.5 || formLabelContentRight(r) > w+0.8 || formLabelContentBottom(r) > h+0.8 {
		t.Fatalf("%s 超出窗口 %.0fx%.0f: %+v", what, w, h, r)
	}
}

func formLabelContentNoOverlap(t *testing.T, a, b ui.Rect, what string) {
	t.Helper()
	if a.X < formLabelContentRight(b)-0.8 && b.X < formLabelContentRight(a)-0.8 &&
		a.Y < formLabelContentBottom(b)-0.8 && b.Y < formLabelContentBottom(a)-0.8 {
		t.Fatalf("%s: 区域重叠 a=%+v b=%+v", what, a, b)
	}
}

// formLabelContentCountNearColor 统计区域中与 c 各通道相差不超过 tol 的像素
// 数，用来确认自定义 label 节点继承了主题文字色（抗锯齿边缘不强求精确值）。
func formLabelContentCountNearColor(img *image.RGBA, r ui.Rect, c s.Color, tol int) int {
	cr, cg, cb := int(c.R), int(c.G), int(c.B)
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(formLabelContentRight(r)))), int(math.Ceil(float64(formLabelContentBottom(r))))
	b := img.Bounds()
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
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			dr, dg, db := int(p.R)-cr, int(p.G)-cg, int(p.B)-cb
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if db < 0 {
				db = -db
			}
			if dr <= tol && dg <= tol && db <= tol {
				n++
			}
		}
	}
	return n
}

// formLabelContentNonBackgroundCount 统计区域内非窗口背景色（近白）的像素数，
// 用于确认 label 列右内边距/间隙没有被长自定义节点溢出绘制。
func formLabelContentNonBackgroundCount(img *image.RGBA, r ui.Rect, bg s.Color) int {
	br, bgc, bb := int(bg.R), int(bg.G), int(bg.B)
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(formLabelContentRight(r)))), int(math.Ceil(float64(formLabelContentBottom(r))))
	b := img.Bounds()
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
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if int(p.R) != br || int(p.G) != bgc || int(p.B) != bb {
				n++
			}
		}
	}
	return n
}

// TestUIUXFormLabelContentFallbackPixel：未传、显式 nil、LabelContent 返回
// 零值 Element 都必须回退旧 Label 文本路径，与旧实现镜像整图逐像素一致；
// 空 Label + 零值/未传同样不产生 label 列或可访问名变化。
func TestUIUXFormLabelContentFallbackPixel(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content func() ui.Element) []FormItemConfig {
				item := FormItemConfig{
					Label: "姓名", Required: true, Help: "请输入真实姓名",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
				}
				if content != nil {
					item.LabelContent = content
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(nil), FormVertical(vertical))
			})
			legacy := newFormFeedbackTester(t, 390, 220, func() {
				formExtrasLegacyForm(makeItems(nil), FormVertical(vertical))
			})
			formFeedbackSameImage(t, base, legacy, "默认未传 LabelContent 应仍与旧实现逐像素一致")

			explicitNil := newFormFeedbackTester(t, 390, 220, func() {
				items := makeItems(nil)
				items[0].LabelContent = nil
				Form(items, FormVertical(vertical))
			})
			zero := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(func() ui.Element { return ui.Element{} }), FormVertical(vertical))
			})
			formFeedbackSameImage(t, explicitNil, base, "显式 LabelContent=nil 应与未传整图一致")
			formFeedbackSameImage(t, zero, base, "LabelContent 返回零值 Element 应回退旧文本且整图一致")

			for name, tt := range map[string]*ui.Tester{"base": base, "nil": explicitNil, "zero": zero} {
				if !tt.HasText("姓名") {
					t.Fatalf("%s: 回退路径应显示旧 Label 文本: texts=%q", name, tt.Texts())
				}
				field := formFeedbackField(t, tt, "姓名")
				if field.Name != "姓名" {
					t.Fatalf("%s: 回退路径字段 Name=%q, want 姓名", name, field.Name)
				}
				if field.Description != "请输入真实姓名" {
					t.Fatalf("%s: 回退路径 Description=%q, want 请输入真实姓名", name, field.Description)
				}
				if n := formFeedbackCountAccessName(tt, "姓名"); n != 1 {
					t.Fatalf("%s: 回退路径读屏名 姓名 应只出现一次，实际 %d", name, n)
				}
			}
		})
	}

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty-label-fallback/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content func() ui.Element) []FormItemConfig {
				item := FormItemConfig{
					Label: "",
					Child: func() {
						Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("无标签占位"))
					},
				}
				if content != nil {
					item.LabelContent = content
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 180, func() {
				Form(makeItems(nil), FormVertical(vertical))
			})
			legacy := newFormFeedbackTester(t, 390, 180, func() {
				formExtrasLegacyForm(makeItems(nil), FormVertical(vertical))
			})
			formFeedbackSameImage(t, base, legacy, "空 Label 默认路径应与旧实现整图一致")
			explicitNil := newFormFeedbackTester(t, 390, 180, func() {
				items := makeItems(nil)
				items[0].LabelContent = nil
				Form(items, FormVertical(vertical))
			})
			zero := newFormFeedbackTester(t, 390, 180, func() {
				Form(makeItems(func() ui.Element { return ui.Element{} }), FormVertical(vertical))
			})
			formFeedbackSameImage(t, explicitNil, base, "空 Label + LabelContent=nil 应与未传整图一致")
			formFeedbackSameImage(t, zero, base, "空 Label + 零值 Element 应回退旧空 Label 路径且整图一致")
			for name, tt := range map[string]*ui.Tester{"base": base, "nil": explicitNil, "zero": zero} {
				field := formFeedbackField(t, tt, "无标签输入")
				if field.Name != "无标签输入" {
					t.Fatalf("%s: 空 Label 回退后显式 AriaLabel 应保留: %+v", name, field)
				}
				if r, ok := tt.Find("无标签输入"); ok && r.W > 0 {
					// 显式 AriaLabel 是控件的命名属性，不应被绘制为独立文本。
					if n := formFeedbackCountAccessName(tt, "无标签输入"); n != 1 {
						t.Fatalf("%s: 显式 AriaLabel 只应命名一个控件节点，实际 %d", name, n)
					}
				}
			}
		})
	}

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty-label-help-fallback/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content func() ui.Element) []FormItemConfig {
				item := FormItemConfig{
					Label: "", LabelHelp: "无标签字段的说明",
					Child: func() {
						Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("无标签占位"))
					},
				}
				if content != nil {
					item.LabelContent = content
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 200, func() {
				Form(makeItems(nil), FormVertical(vertical))
			})
			zero := newFormFeedbackTester(t, 390, 200, func() {
				Form(makeItems(func() ui.Element { return ui.Element{} }), FormVertical(vertical))
			})
			formFeedbackSameImage(t, zero, base, "空 Label + LabelHelp + 零值 Element 应保持旧窄 prefix 路径整图一致")
			for name, tc := range map[string]*ui.Tester{"base": base, "zero": zero} {
				helpName := locOr(installedLocale().FormLabelHelp, DefaultLocale().FormLabelHelp)
				help := formFeedbackButton(t, tc, helpName)
				if !help.Focusable || help.Bounds.W <= 0 || help.Bounds.H <= 0 {
					t.Fatalf("%s: 回退路径应保留可聚焦帮助按钮: %+v", name, help)
				}
				field := formFeedbackField(t, tc, "无标签输入")
				if field.Name != "无标签输入" || field.Description != "" {
					t.Fatalf("%s: 回退路径控件名/描述异常: %+v", name, field)
				}
			}
		})
	}
}

// TestUIUXFormLabelContentReplacesVisualText：自定义文本节点替换可见 Label
// 文本；旧 Label 字符串不再参与绘制（换 Label 字符串整图不变），但仍作为
// 控件 LabelledBy 读屏名；自定义文字不单独进入读屏树；点击自定义文本仍
// 通过 label 关联聚焦控件；继承 label 的色/字号/行高时与旧文本像素一致。
func TestUIUXFormLabelContentReplacesVisualText(t *testing.T) {
	const customText = "自定义标签"
	build := func(label string, vertical bool) *ui.Tester {
		return newFormFeedbackTester(t, 390, 220, func() {
			Form([]FormItemConfig{{
				Label: label,
				LabelContent: func() ui.Element {
					return ui.Text(customText)
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("标签输入")) },
			}}, FormVertical(vertical))
		})
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			a := build("用户名称", vertical)
			b := build("成员编号", vertical)
			// Label 字符串仍写入 LabelledBy 锚点（读屏名），但不再绘制：只替换
			// Label 字符串时自定义节点的整图应完全一致。
			formFeedbackSameImage(t, a, b, "旧 Label 字符串不应再绘制为可见文本")
			for name, tc := range map[string]struct {
				tt    *ui.Tester
				label string
			}{"a": {a, "用户名称"}, "b": {b, "成员编号"}} {
				tt := tc.tt
				if !tt.HasText(customText) {
					t.Fatalf("%s: 应显示自定义文本: texts=%q", name, tt.Texts())
				}
				cr := formFeedbackMustFind(t, tt, customText)
				if cr.W <= 0 || cr.H <= 0 {
					t.Fatalf("%s: 自定义文本应有正尺寸: %+v", name, cr)
				}
				field := formFeedbackField(t, tt, tc.label)
				if field.Name != tc.label {
					t.Fatalf("%s: 字段 Name=%q, want Label=%q（读屏名不被自定义文字替代）", name, field.Name, tc.label)
				}
				if !field.Focusable {
					t.Fatalf("%s: 字段应保持可聚焦: %+v", name, field)
				}
				if n := formFeedbackCountAccessName(tt, tc.label); n != 1 {
					t.Fatalf("%s: Label 读屏名只应命名字段一次，实际 %d", name, n)
				}
				for _, ai := range tt.AccessAll() {
					if strings.Contains(ai.Name, customText) {
						t.Fatalf("%s: 自定义视觉文本不应进入读屏树: %+v", name, ai)
					}
				}
				// 点击自定义文本仍按 LabelledBy 关联聚焦控件（旧 label 点击行为）。
				if err := tt.Click(customText); err != nil {
					t.Fatalf("%s: 点击自定义 label 文本失败: %v", name, err)
				}
				tt.Frame()
				if !formFeedbackField(t, tt, tc.label).Focused {
					t.Fatalf("%s: 点击自定义 label 文本应聚焦控件（LabelledBy 保持）", name)
				}
			}
		})
	}

	t.Run("same-text-keeps-typography-and-geometry", func(t *testing.T) {
		for _, vertical := range []bool{false, true} {
			makeItems := func(content bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "继承样式",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("样式输入")) },
				}
				if content {
					item.LabelContent = func() ui.Element { return ui.Text("继承样式") }
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(false), FormVertical(vertical))
			})
			custom := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(true), FormVertical(vertical))
			})
			baseLabel := formFeedbackMustFind(t, base, "继承样式")
			customBox := formFeedbackMustFind(t, custom, "继承样式")
			baseField := formFeedbackField(t, base, "继承样式")
			customField := formFeedbackField(t, custom, "继承样式")
			formFeedbackNear(t, customBox.X, baseLabel.X, 0.8, "自定义文本起点与旧文本一致")
			formFeedbackNear(t, customBox.Y, baseLabel.Y, 0.8, "自定义文本顶部与旧文本一致")
			formFeedbackNear(t, customBox.H, baseLabel.H, 1.0, "自定义文本行高与旧文本一致")
			formFeedbackNear(t, customField.Bounds.X, baseField.Bounds.X, 0.8, "控件列起点与旧文本一致")
			formFeedbackNear(t, customField.Bounds.W, baseField.Bounds.W, 0.8, "控件列宽度与旧文本一致")
			if n := formLabelContentCountNearColor(custom.Image(), customBox, Light().TextSecondary, 8); n == 0 {
				t.Fatalf("vertical=%v: 自定义文本应继承 label 的 TextSecondary 主题色", vertical)
			}
		}
	})
}

// TestUIUXFormLabelContentIconAndRowHeight：图标节点替换文字时时保留 label
// 槽起点与控件列几何；节点自身 16DIP 高度决定垂直布局行高，水平布局中控件列
// 不因图标变矮而移动；带 LabelHelp 时图标、帮助按钮在 label 行内垂直居中，
// 帮助按钮紧随节点后 4px。
func TestUIUXFormLabelContentIconAndRowHeight(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("icon/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "图标字段",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("图标输入")) },
				}
				if content {
					item.LabelContent = func() ui.Element {
						return Icon(IconStarFill, IconSizeDIP(16)).Label("自定义图标")
					}
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(false), FormVertical(vertical))
			})
			tt := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(true), FormVertical(vertical))
			})
			baseLabel := formFeedbackMustFind(t, base, "图标字段")
			baseField := formFeedbackField(t, base, "图标字段")
			icon := formFeedbackMustFind(t, tt, "自定义图标")
			field := formFeedbackField(t, tt, "图标字段")
			formFeedbackNear(t, icon.W, 16, 0.8, "自定义图标宽度 16DIP")
			formFeedbackNear(t, icon.H, 16, 0.8, "自定义图标高度 16DIP")
			formFeedbackNear(t, icon.X, 16, 0.8, "自定义图标应从 label 槽左缘 16 开始")
			formFeedbackNear(t, icon.Y, baseLabel.Y, 1.0, "自定义图标与旧 label 顶部对齐")
			formFeedbackNear(t, field.Bounds.X, baseField.Bounds.X, 0.8, "控件列起点不因图标改变")
			formFeedbackNear(t, field.Bounds.W, baseField.Bounds.W, 0.8, "控件列宽度不因图标改变")
			if vertical {
				formFeedbackNear(t, field.Bounds.Y, icon.Y+icon.H+4, 0.8, "垂直布局控件应在图标下 4px")
			} else {
				formFeedbackNear(t, field.Bounds.Y, baseField.Bounds.Y, 0.8, "水平布局图标变矮不改变控件列位置")
			}
		})

		t.Run(fmt.Sprintf("icon-with-help/vertical=%v", vertical), func(t *testing.T) {
			tt := newFormFeedbackTester(t, 390, 220, func() {
				Form([]FormItemConfig{{
					Label: "图标字段", LabelHelp: "图标字段说明",
					LabelContent: func() ui.Element {
						return Icon(IconStarFill, IconSizeDIP(16)).Label("自定义图标")
					},
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("图标输入")) },
				}}, FormVertical(vertical))
			})
			icon := formFeedbackMustFind(t, tt, "自定义图标")
			help := formFeedbackButton(t, tt, "图标字段 字段帮助")
			field := formFeedbackField(t, tt, "图标字段")
			formFeedbackNear(t, icon.X, 16, 0.8, "带帮助时图标仍从 label 槽左缘 16 开始")
			formFeedbackNear(t, help.Bounds.X, formLabelContentRight(icon)+4, 0.8, "帮助按钮应在自定义图标后 4px")
			formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(icon), 0.8, "图标与帮助按钮应垂直居中")
			if vertical {
				formFeedbackNear(t, field.Bounds.X, 16, 0.8, "垂直布局控件列起点 16")
				formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(icon)+4, 1.0, "控件应在图标标题行下 4px")
			} else {
				formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "水平布局控件列起点仍为 6.8em label 列")
			}
		})
	}
}

// TestUIUXFormLabelContentRequiredAndHelpGeometry：水平/垂直、Required 开/关、
// LabelHelp 有/无的组合下，自定义节点始终从 label 槽左缘开始；Required 星号
// 绝对定位在节点左侧 -0.6em；LabelHelp 按钮是节点后的独立可聚焦 1em 图标，
// 与节点垂直居中；帮助名/控件名仍只由 Label 决定，自定义视觉文字不进读屏树。
func TestUIUXFormLabelContentRequiredAndHelpGeometry(t *testing.T) {
	const label = "用户名称"
	const customText = "昵称"
	for _, vertical := range []bool{false, true} {
		for _, required := range []bool{false, true} {
			for _, withHelp := range []bool{false, true} {
				t.Run(fmt.Sprintf("vertical=%v/required=%v/help=%v", vertical, required, withHelp), func(t *testing.T) {
					tt := newFormFeedbackTester(t, 390, 240, func() {
						item := FormItemConfig{
							Label: label, Required: required, LabelHelp: "",
							LabelContent: func() ui.Element { return ui.Text(customText) },
							Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("名称输入")) },
						}
						if withHelp {
							item.LabelHelp = "请输入真实姓名"
						}
						Form([]FormItemConfig{item}, FormVertical(vertical))
					})
					font := float32(17)
					if vertical {
						font = 15
					}
					custom := formFeedbackMustFind(t, tt, customText)
					formFeedbackNear(t, custom.X, 16, 0.8, "自定义节点应从 label 槽左缘 16 开始")
					if custom.W <= 0 || custom.H <= 0 {
						t.Fatalf("自定义节点应有正尺寸: %+v", custom)
					}
					star, starOK := tt.Find("*")
					if required {
						if !starOK {
							t.Fatal("Required=true 时星号应仍然可见")
						}
						formFeedbackNear(t, star.X, custom.X-font*0.6, 1.0, "必填星号在自定义节点左 -0.6em")
						formFeedbackNear(t, star.Y, custom.Y, 1.0, "必填星号与自定义节点顶部对齐")
						if formLabelContentRight(star) > custom.X+0.8 {
							t.Fatalf("星号应在节点前，不压住自定义节点: star=%+v custom=%+v", star, custom)
						}
					} else if starOK {
						t.Fatal("Required=false 时不应有星号")
					}
					field := formFeedbackField(t, tt, label)
					if field.Name != label {
						t.Fatalf("字段 Name=%q, want Label=%q（自定义文字不替代读屏名）", field.Name, label)
					}
					if field.Description != "" {
						t.Fatalf("字段 Description=%q, want 空（LabelHelp/自定义节点不污染描述）", field.Description)
					}
					if n := formFeedbackCountAccessName(tt, label); n != 1 {
						t.Fatalf("Label 读屏名应只命名字段一次，实际 %d", n)
					}
					for _, ai := range tt.AccessAll() {
						if strings.Contains(ai.Name, customText) {
							t.Fatalf("自定义视觉文字不应进入读屏树: %+v", ai)
						}
					}
					helpName := label + " 字段帮助"
					if withHelp {
						help := formFeedbackButton(t, tt, helpName)
						if !help.Focusable {
							t.Fatalf("帮助按钮应可聚焦: %+v", help)
						}
						formFeedbackNear(t, help.Bounds.W, font, 0.8, "帮助图标宽度应为 label 字号（1em）")
						formFeedbackNear(t, help.Bounds.H, font, 0.8, "帮助图标高度应为 label 字号（1em）")
						formFeedbackNear(t, help.Bounds.X, formLabelContentRight(custom)+4, 0.8, "帮助按钮应在自定义节点后 4px")
						formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(custom), 0.8, "帮助按钮应与自定义节点垂直居中")
						if _, ok := tt.AccessByRole(ui.RoleButton, customText+" 字段帮助"); ok {
							t.Fatal("帮助按钮朗读名应基于 Label，而不是自定义节点文字")
						}
					} else {
						if _, ok := tt.AccessByRole(ui.RoleButton, helpName); ok {
							t.Fatal("LabelHelp 为空时不应渲染帮助按钮")
						}
					}
					wantFieldX := float32(16)
					if !vertical {
						wantFieldX = 16 + 17*6.8 + 12
					}
					formFeedbackNear(t, field.Bounds.X, wantFieldX, 0.8, "控件列起点保持旧 label 槽几何")
				})
			}
		}
	}
}

// TestUIUXFormLabelContentLabelHelpPopover：自定义 label 节点与 LabelHelp 组合
// 时，帮助按钮仍可点击打开深色气泡；再次点击/点击外部/Esc 关闭，帮助不聚焦
// 控件、不提交；点击自定义 label 文本仍聚焦控件。气泡内容/位置/无障碍行为
// 与旧 Label 文本路径一致，帮助按钮名仍用 Label。
func TestUIUXFormLabelContentLabelHelpPopover(t *testing.T) {
	const label = "密码"
	const customText = "密码视觉标签"
	const helpText = "密码至少 8 位，且需同时包含字母与数字"
	const helpName = label + " 字段帮助"
	tt := newFormFeedbackTester(t, 390, 320, func() {
		Form([]FormItemConfig{{
			Label: label, LabelHelp: helpText,
			LabelContent: func() ui.Element { return ui.Text(customText) },
			Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("密码输入")) },
		}})
		// 留出空白，让“外部区域”位于气泡面板之外（气泡默认在图标下方展开）。
		ui.Box().Style(s.Height(dip120 + dip40))
		ui.Text("外部区域")
	})
	if formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("初始帮助气泡应关闭（Expanded=false）")
	}
	if tt.HasText(helpText) {
		t.Fatal("初始不应显示帮助内容")
	}
	if formFeedbackField(t, tt, label).Focused {
		t.Fatal("初始输入框不应聚焦")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, customText+" 字段帮助"); ok {
		t.Fatal("帮助按钮名不应使用自定义 label 文字")
	}

	// 点击帮助图标打开：焦点在按钮（不是控件），内容只出现一次，按钮 Expanded。
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("点击帮助按钮失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatalf("点击后应显示帮助内容: texts=%q", tt.Texts())
	}
	if n := formFeedbackCountText(tt, helpText); n != 1 {
		t.Fatalf("帮助内容应只出现一次，实际 %d 次", n)
	}
	help := formFeedbackButton(t, tt, helpName)
	if !help.Expanded {
		t.Fatal("打开后帮助按钮应为 Expanded=true")
	}
	if formFeedbackField(t, tt, label).Focused {
		t.Fatal("点击帮助图标不应聚焦表单控件")
	}
	if !help.Focused {
		t.Fatal("点击帮助按钮后焦点应在按钮上（供 Enter/Space 使用）")
	}
	tr := formFeedbackMustFind(t, tt, helpText)
	img := tt.Image()
	if tr.X < 0 || tr.X+tr.W > float32(img.Bounds().Dx()) {
		t.Fatalf("帮助文本溢出窗口: text=%+v window=%v", tr, img.Bounds())
	}
	formFeedbackCheckDarkBackdrop(t, tt, tr)

	// 再次点击图标关闭。
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("再次点击帮助按钮失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) || formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("再次点击帮助图标应关闭气泡并收起 Expanded")
	}

	// 再开 → 点击外部文本关闭。
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("第三次点击帮助按钮失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("第三次点击应重新打开气泡")
	}
	if err := tt.Click("外部区域"); err != nil {
		t.Fatalf("点击外部区域失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) || formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("点击外部应关闭气泡并收起 Expanded")
	}

	// 再开 → Esc 关闭并把焦点留给/还给帮助按钮。
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("再次打开帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) || formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("Esc 应关闭帮助气泡并收起 Expanded")
	}

	// 点击自定义 label 文本仍应聚焦输入框（帮助按钮是独立 sibling，不破坏关联）。
	if err := tt.Click(customText); err != nil {
		t.Fatalf("点击自定义 label 失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, label).Focused {
		t.Fatal("点击自定义 label 文本应聚焦控件（旧行为不变）")
	}
}

// TestUIUXFormLabelContentHorizontalLayout：水平布局下自定义文本仍从 16 起，
// 留在 6.8em label 列内；控件列起点/宽度与旧 Label 文本逐项一致（无右槽与
// Extra+Arrow 两种布局都保持），不挤压右侧槽也不改变行基线。
func TestUIUXFormLabelContentHorizontalLayout(t *testing.T) {
	for _, withSlots := range []bool{false, true} {
		t.Run(fmt.Sprintf("extra-arrow=%v", withSlots), func(t *testing.T) {
			makeItems := func(content bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "用户名称",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("用户输入")) },
				}
				if content {
					item.LabelContent = func() ui.Element { return ui.Text("昵称") }
				}
				if withSlots {
					item.Extra = "查看"
					item.Arrow = true
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 220, func() { Form(makeItems(false)) })
			tt := newFormFeedbackTester(t, 390, 220, func() { Form(makeItems(true)) })
			baseField := formFeedbackField(t, base, "用户名称")
			field := formFeedbackField(t, tt, "用户名称")
			custom := formFeedbackMustFind(t, tt, "昵称")
			formFeedbackNear(t, custom.X, 16, 0.8, "水平布局自定义文本从 16 起")
			if formLabelContentRight(custom) > 16+17*6.8+0.8 {
				t.Fatalf("自定义文本应留在 6.8em label 列内: custom=%+v", custom)
			}
			formFeedbackNear(t, field.Bounds.X, baseField.Bounds.X, 0.8, "控件列起点与旧 Label 一致")
			formFeedbackNear(t, field.Bounds.W, baseField.Bounds.W, 0.8, "控件列宽度与旧 Label 一致")
			formFeedbackNear(t, field.Bounds.Y, baseField.Bounds.Y, 0.8, "控件列纵向位置与旧 Label 一致")
			formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "控件仍从 6.8em label 列 + 12px 后开始")
			if withSlots {
				extra := formFeedbackMustFind(t, tt, "查看")
				formFeedbackNear(t, formLabelContentRight(extra), 390-12-(dip4+dip19), 1.0, "水平 Extra 右缘仍与旧版一致")
				formLabelContentNoOverlap(t, custom, extra, "自定义 label 与 Extra")
				formLabelContentNoOverlap(t, field.Bounds, extra, "水平控件列与 Extra")
				formLabelContentInside(t, extra, 390, 220, "水平 Extra")
			}
		})
	}
}

// TestUIUXFormLabelContentVerticalLayout：垂直布局下自定义节点位于主列顶部、
// 与控件左对齐 16；节点下边距 4px 后是控件；控件列几何与旧 Label 文本一致
// （无右槽与 Extra+Arrow 均验证），不改变右侧槽位置或让节点撑破主列。
func TestUIUXFormLabelContentVerticalLayout(t *testing.T) {
	for _, withSlots := range []bool{false, true} {
		t.Run(fmt.Sprintf("extra-arrow=%v", withSlots), func(t *testing.T) {
			makeItems := func(content bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "用户名称",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("用户输入")) },
				}
				if content {
					item.LabelContent = func() ui.Element { return ui.Text("昵称") }
				}
				if withSlots {
					item.Extra = "查看"
					item.Arrow = true
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 240, func() { Form(makeItems(false), FormVertical(true)) })
			tt := newFormFeedbackTester(t, 390, 240, func() { Form(makeItems(true), FormVertical(true)) })
			baseField := formFeedbackField(t, base, "用户名称")
			field := formFeedbackField(t, tt, "用户名称")
			custom := formFeedbackMustFind(t, tt, "昵称")
			formFeedbackNear(t, custom.X, 16, 0.8, "垂直布局自定义文本与主列左对齐 16")
			formFeedbackNear(t, custom.H, 15*1.5, 0.8, "垂直布局 label 字号 15、行高 1.5")
			formFeedbackNear(t, field.Bounds.X, 16, 0.8, "垂直布局控件从 16 起")
			formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(custom)+4, 0.8, "垂直布局控件在 label 下 4px")
			formFeedbackNear(t, field.Bounds.X, baseField.Bounds.X, 0.8, "垂直布局控件起点与旧 Label 一致")
			formFeedbackNear(t, field.Bounds.W, baseField.Bounds.W, 0.8, "垂直布局控件宽度与旧 Label 一致")
			formFeedbackNear(t, field.Bounds.Y, baseField.Bounds.Y, 0.8, "垂直布局控件纵向位置与旧 Label 一致")
			if formLabelContentRight(custom) > 390-16-12+0.8 {
				t.Fatalf("垂直布局自定义文本应留在主列内: custom=%+v", custom)
			}
			if withSlots {
				extra := formFeedbackMustFind(t, tt, "查看")
				formLabelContentInside(t, extra, 390, 240, "垂直 Extra")
				formLabelContentNoOverlap(t, field.Bounds, extra, "垂直控件与 Extra")
			}
		})
	}
}

// TestUIUXFormLabelContentEmptyLabel：Label=="" 但 LabelContent 有效时仍渲染
// 视觉节点（水平占 6.8em label 列、垂直在控件上方）并保留由控件自身
// AriaLabel 提供的名称；不构造可命名锚点，不把自定义视觉文字当读屏名。
// 未显式 AriaLabel 时，控件读屏属性与旧空 Label 路径一致。空 Label 下的
// LabelHelp 仍用 FormLabelHelp（不套 %s），Required 星号与帮助位置保持。
func TestUIUXFormLabelContentEmptyLabel(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("explicit-aria/vertical=%v", vertical), func(t *testing.T) {
			const visual = "空标签视觉"
			tt := newFormFeedbackTester(t, 390, 240, func() {
				Form([]FormItemConfig{{
					Label: "",
					LabelContent: func() ui.Element {
						return ui.Text(visual)
					},
					Child: func() {
						Input(ui.NewSignal(""), InputAriaLabel("空标签输入"), InputPlaceholder("空标签占位"))
					},
				}}, FormVertical(vertical))
			})
			if !tt.HasText(visual) {
				t.Fatalf("空 Label + LabelContent 应显示视觉节点: texts=%q", tt.Texts())
			}
			custom := formFeedbackMustFind(t, tt, visual)
			formFeedbackNear(t, custom.X, 16, 0.8, "空 Label 自定义节点仍从 16 起")
			field := formFeedbackField(t, tt, "空标签输入")
			if field.Name != "空标签输入" {
				t.Fatalf("显式 AriaLabel 应保留为字段名: %+v", field)
			}
			if field.Description != "" {
				t.Fatalf("空 Label + LabelContent 不应污染字段 Description: %q", field.Description)
			}
			if vertical {
				formFeedbackNear(t, field.Bounds.X, 16, 0.8, "垂直布局控件列从 16 起")
				formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(custom)+4, 0.8, "垂直布局控件在自定义节点下 4px")
			} else {
				formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "空 Label + 自定义节点仍占旧 6.8em label 列")
			}
			for _, ai := range tt.AccessAll() {
				if strings.Contains(ai.Name, visual) {
					t.Fatalf("空 Label 时自定义视觉文字不应成为读屏节点/名称: %+v", ai)
				}
			}
		})
	}

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("no-aria-same-as-old-empty/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "",
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("无名占位")) },
				}
				if content {
					item.LabelContent = func() ui.Element { return ui.Text("无名视觉") }
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 200, func() {
				Form(makeItems(false), FormVertical(vertical))
			})
			tt := newFormFeedbackTester(t, 390, 200, func() {
				Form(makeItems(true), FormVertical(vertical))
			})
			fields := func(tc *ui.Tester) []ui.AccessInfo {
				var out []ui.AccessInfo
				for _, ai := range tc.AccessAll() {
					if ai.Role == ui.RoleTextField {
						out = append(out, ai)
					}
				}
				return out
			}
			baseFields, contentFields := fields(base), fields(tt)
			if len(baseFields) != 1 || len(contentFields) != 1 {
				t.Fatalf("应各有一个文本框: base=%+v content=%+v", baseFields, contentFields)
			}
			b, c := baseFields[0], contentFields[0]
			if c.Name != b.Name || c.Description != b.Description || c.Placeholder != b.Placeholder ||
				c.Focusable != b.Focusable || c.Invalid != b.Invalid || c.Disabled != b.Disabled {
				t.Fatalf("无显式 AriaLabel 时读屏属性应与旧空 Label 一致: base=%+v content=%+v", b, c)
			}
			if !tt.HasText("无名视觉") {
				t.Fatal("空 Label + LabelContent 应仍然显示视觉节点")
			}
			for _, ai := range tt.AccessAll() {
				if strings.Contains(ai.Name, "无名视觉") {
					t.Fatalf("空 Label 自定义视觉文字不应被当作读屏名: %+v", ai)
				}
			}
		})
	}

	t.Run("empty-label-with-required-and-help", func(t *testing.T) {
		const visual = "空标签视觉"
		tt := newFormFeedbackTester(t, 390, 240, func() {
			Form([]FormItemConfig{{
				Label: "", Required: true, LabelHelp: "空标签字段说明",
				LabelContent: func() ui.Element { return ui.Text(visual) },
				Child: func() {
					Input(ui.NewSignal(""), InputAriaLabel("空标签输入"), InputPlaceholder("空标签占位"))
				},
			}})
		})
		custom := formFeedbackMustFind(t, tt, visual)
		star, ok := tt.Find("*")
		if !ok {
			t.Fatal("空 Label + LabelContent + Required 仍应显示星号")
		}
		formFeedbackNear(t, star.X, custom.X-17*0.6, 1.0, "空 Label 下星号仍在自定义节点左 -0.6em")
		if formLabelContentRight(star) > custom.X+0.8 {
			t.Fatalf("空 Label 下星号应在自定义节点前: star=%+v custom=%+v", star, custom)
		}
		emptyHelpName := locOr(installedLocale().FormLabelHelp, DefaultLocale().FormLabelHelp)
		help := formFeedbackButton(t, tt, emptyHelpName)
		if !help.Focusable {
			t.Fatalf("空 Label 帮助按钮应可聚焦: %+v", help)
		}
		formFeedbackNear(t, help.Bounds.X, formLabelContentRight(custom)+4, 0.8, "空 Label 下帮助按钮在自定义节点后 4px")
		if _, ok := tt.AccessByRole(ui.RoleButton, visual+" 字段帮助"); ok {
			t.Fatal("空 Label 帮助按钮名不应套用自定义视觉文字 + 字段帮助")
		}
		field := formFeedbackField(t, tt, "空标签输入")
		formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "空 Label + 内容 + 帮助仍占 6.8em label 列")
		if err := tt.Click(emptyHelpName); err != nil {
			t.Fatalf("点击空 Label 帮助按钮失败: %v", err)
		}
		tt.Frame()
		tt.Frame()
		if !tt.HasText("空标签字段说明") {
			t.Fatalf("空 Label 帮助气泡应打开: texts=%q", tt.Texts())
		}
		if formFeedbackField(t, tt, "空标签输入").Focused {
			t.Fatal("点击帮助不应聚焦控件")
		}
	})
}

// TestUIUXFormLabelContentNarrow320LongText：320 窄窗下长自定义标签文本（中文
// 折行与不可断长单词裁剪）都留在已有 label 槽内，不溢出进右内边距/控件列/
// 右侧 Extra+Arrow 槽；控件仍获得正宽度且可点击输入，纵向位置不被撑乱。
func TestUIUXFormLabelContentNarrow320LongText(t *testing.T) {
	longText := "这是一个非常非常长的自定义标签内容用来验证窄窗折行"

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("wrapped-text/vertical=%v", vertical), func(t *testing.T) {
			sig := ui.NewSignal("")
			tt := newFormFeedbackTester(t, 320, 300, func() {
				Form([]FormItemConfig{{
					Label: "长标签字段",
					LabelContent: func() ui.Element {
						return ui.Text(longText)
					},
					Extra: "查看", Arrow: true,
					Child: func() { Input(sig, InputPlaceholder("窄窗输入")) },
				}}, FormVertical(vertical))
			})
			custom := formFeedbackMustFind(t, tt, longText)
			formFeedbackNear(t, custom.X, 16, 0.8, "窄窗长自定义文本从 16 起")
			lineHeight := float32(17 * 1.5)
			if vertical {
				lineHeight = 15 * 1.5
			}
			if custom.H <= lineHeight*1.5 {
				t.Fatalf("320 窄窗长自定义文本应折成多行而非撑宽: %+v", custom)
			}
			labelRight := float32(16 + 17*6.8)
			if vertical {
				if formLabelContentRight(custom) > 320-16-12+0.8 {
					t.Fatalf("垂直长自定义文本应留在主列内: custom=%+v", custom)
				}
			} else if formLabelContentRight(custom) > labelRight+0.8 {
				t.Fatalf("长自定义文本应留在水平 6.8em label 槽内: custom=%+v labelRight=%.2f", custom, labelRight)
			}
			formLabelContentInside(t, custom, 320, 300, "窄窗长自定义文本")
			field := formFeedbackField(t, tt, "长标签字段")
			if field.Bounds.W <= 20 {
				t.Fatalf("窄窗长自定义文本不应把控件列挤没: field=%+v", field.Bounds)
			}
			if !vertical {
				formFeedbackNear(t, field.Bounds.X, labelRight+12, 0.8, "320 水平布局控件列起点仍为 6.8em label 列 + 12")
			} else {
				formFeedbackNear(t, field.Bounds.X, 16, 0.8, "320 垂直布局控件列起点仍为 16")
			}
			extra := formFeedbackMustFind(t, tt, "查看")
			formLabelContentNoOverlap(t, custom, extra, "窄窗长自定义文本与 Extra")
			formLabelContentInside(t, extra, 320, 300, "窄窗 Extra")
			if !vertical {
				formLabelContentNoOverlap(t, field.Bounds, extra, "窄窗控件列与 Extra")
			}
			// 控件仍可点击聚焦并输入（未被长自定义文本挤成不可操作）。
			tt.ClickAt(field.Bounds.Center())
			tt.Frame()
			if !formFeedbackField(t, tt, "长标签字段").Focused {
				t.Fatal("点击窄窗控件应能聚焦")
			}
			tt.Type("abc")
			tt.Frame()
			if got := sig.Get(); got != "abc" {
				t.Fatalf("窄窗下输入仍应写入信号: got=%q want abc", got)
			}
		})
	}

	t.Run("unbreakable-text-clips-inside-label-slot", func(t *testing.T) {
		const word = "WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW"
		sig := ui.NewSignal("")
		tt := newFormFeedbackTester(t, 320, 240, func() {
			Form([]FormItemConfig{{
				Label: "长单词字段",
				LabelContent: func() ui.Element {
					return ui.Text(word)
				},
				Child: func() { Input(sig, InputPlaceholder("单词输入")) },
			}})
		})
		custom := formFeedbackMustFind(t, tt, word)
		labelRight := float32(16 + 17*6.8)
		if formLabelContentRight(custom) > labelRight+0.8 {
			t.Fatalf("不可断长单词应被 label 槽裁剪，不应撑破 6.8em 列: custom=%+v", custom)
		}
		// label 列右内边距（labelRight..labelRight+12）应保持窗口背景，无文字溢出。
		gap := ui.Rect{X: labelRight + 2, Y: custom.Y, W: 9, H: custom.H}
		if n := formLabelContentNonBackgroundCount(tt.Image(), gap, Light().Background); n != 0 {
			t.Fatalf("长单词不应溢出到 label 列右内边距: 非背景像素=%d gap=%+v custom=%+v", n, gap, custom)
		}
		field := formFeedbackField(t, tt, "长单词字段")
		formFeedbackNear(t, field.Bounds.X, labelRight+12, 0.8, "长单词裁剪后控件列仍从旧固定列开始")
		if field.Bounds.W <= 20 {
			t.Fatalf("长单词裁剪后控件应有正宽度: %+v", field.Bounds)
		}
		tt.ClickAt(field.Bounds.Center())
		tt.Frame()
		tt.Type("ok")
		tt.Frame()
		if got := sig.Get(); got != "ok" {
			t.Fatalf("长单词裁剪后控件仍应可输入: got=%q", got)
		}
	})

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("wrapped-text-with-help/vertical=%v", vertical), func(t *testing.T) {
			const label = "长标签字段"
			const helpText = "长标签字段说明"
			sig := ui.NewSignal("")
			tt := newFormFeedbackTester(t, 320, 300, func() {
				Form([]FormItemConfig{{
					Label: label, LabelHelp: helpText,
					LabelContent: func() ui.Element { return ui.Text(longText) },
					Child:        func() { Input(sig, InputPlaceholder("窄窗输入")) },
				}}, FormVertical(vertical))
			})
			custom := formFeedbackMustFind(t, tt, longText)
			help := formFeedbackButton(t, tt, label+" 字段帮助")
			if help.Bounds.W <= 0 || help.Bounds.H <= 0 {
				t.Fatalf("长自定义文本 + 帮助时图标应仍可见: %+v", help)
			}
			if formLabelContentRight(help.Bounds) > 320-12+0.8 {
				t.Fatalf("长自定义文本 + 帮助时图标不应溢出窗口/主列: help=%+v", help.Bounds)
			}
			if vertical {
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(custom)+4, 0.8, "垂直长文本 + 帮助：图标在自定义节点后 4px")
				formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(custom), 0.8, "垂直长文本 + 帮助：图标与节点垂直居中")
			} else {
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(custom)+4, 0.8, "水平长文本 + 帮助：图标在自定义节点后 4px")
				if formLabelContentRight(help.Bounds) > 16+17*6.8+0.8 {
					t.Fatalf("水平长文本 + 帮助：图标应留在 6.8em label 列内: help=%+v", help.Bounds)
				}
				formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(custom), 0.8, "水平长文本 + 帮助：图标与节点垂直居中")
			}
			if custom.H <= 15*1.5 {
				t.Fatalf("长自定义文本应因帮助槽占位而继续折行: custom=%+v", custom)
			}
			field := formFeedbackField(t, tt, label)
			if field.Bounds.W <= 20 {
				t.Fatalf("长自定义文本 + 帮助不应把控件列挤没: %+v", field.Bounds)
			}
			if vertical {
				formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(custom)+4, 1.0, "垂直长文本 + 帮助：控件在标题行下 4px")
			}
			tt.ClickAt(field.Bounds.Center())
			tt.Frame()
			tt.Type("hi")
			tt.Frame()
			if got := sig.Get(); got != "hi" {
				t.Fatalf("长自定义文本 + 帮助下控件应仍可输入: got=%q", got)
			}
		})
	}
}

// TestUIUXFormLabelContentValidationAndInstance：LabelContent 只换渲染，不改变
// Rules 校验、FormInstance 快照、ResetFields、提交成功/失败回调；错误文案与
// Invalid/Description 仍按旧优先级显示，自定义标签在错误态/重置/提交后都保留，
// 校验更新不重建 label 节点（builder 只在 Form 构建时调用一次）。
func TestUIUXFormLabelContentValidationAndInstance(t *testing.T) {
	val := ui.NewSignal("")
	inst := NewFormInstance()
	submits, failed := 0, 0
	var failedMsgs []string
	contentCalls := 0
	tt := newFormFeedbackTester(t, 390, 300, func() {
		Form([]FormItemConfig{
			{
				Label: "账号", Help: "请输入账号",
				LabelContent: func() ui.Element {
					contentCalls++
					return ui.Text("账号视觉标签")
				},
				Rules: []FormRule{{Required: true, Message: "账号必填"}},
				Value: val.Get,
				Child: func() { Input(val, InputPlaceholder("账号输入")) },
			},
			{
				Label: "备注",
				LabelContent: func() ui.Element {
					return ui.Text("备注视觉标签")
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("备注输入")) },
			},
		},
			FormController(inst),
			FormFooterSubmit(func(submit func()) {
				Button("提交", ButtonColor(ColorPrimary), ButtonOnClick(submit))
			}),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errs []string) { failedMsgs = append([]string(nil), errs...) }),
		)
	})
	if contentCalls != 1 {
		t.Fatalf("初始 builder 调用次数=%d, want 1", contentCalls)
	}
	if !tt.HasText("账号视觉标签") || !tt.HasText("备注视觉标签") {
		t.Fatalf("初始应显示自定义标签: texts=%q", tt.Texts())
	}
	formFeedbackDescriptionEqual(t, tt, "账号", "请输入账号", false, "初始")
	if got := inst.GetFieldsError(); len(got) != 2 || got[0] != "" || got[1] != "" {
		t.Fatalf("初始错误快照=%v, want [\"\" \"\"]", got)
	}

	// ValidateFields 失败：写入规则错误，UI 显示错误文案与 Invalid/Description；
	// 自定义标签仍在，不调提交/失败回调，不改控件值。
	if got := inst.ValidateFields(); len(got) != 1 || got[0] != "账号必填" {
		t.Fatalf("ValidateFields=%v, want [账号必填]", got)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("账号必填") {
		t.Fatalf("规则错误应显示: texts=%q", tt.Texts())
	}
	formFeedbackDescriptionEqual(t, tt, "账号", "账号必填", true, "ValidateFields 失败")
	if !tt.HasText("账号视觉标签") || !tt.HasText("备注视觉标签") {
		t.Fatal("校验错误态应保留自定义标签")
	}
	if got := inst.GetFieldError(0); got != "账号必填" {
		t.Fatalf("GetFieldError(0)=%q, want 账号必填", got)
	}
	if got := inst.GetFieldsError(); len(got) != 2 || got[0] != "账号必填" || got[1] != "" {
		t.Fatalf("失败后错误快照=%v, want [账号必填 \"\"]", got)
	}
	if submits != 0 || failed != 0 || len(failedMsgs) != 0 {
		t.Fatalf("显式校验不应触发提交回调: submits=%d failed=%d msgs=%v", submits, failed, failedMsgs)
	}
	if contentCalls != 1 {
		t.Fatalf("校验状态更新不应重建 label: builder 调用=%d, want 1", contentCalls)
	}

	// ResetFields 只清规则错误，恢复 Help；自定义标签保留，快照清空。
	inst.ResetFields()
	tt.Frame()
	tt.Frame()
	formFeedbackDescriptionEqual(t, tt, "账号", "请输入账号", false, "ResetFields")
	if tt.HasText("账号必填") {
		t.Fatal("ResetFields 后规则错误应清除")
	}
	if !tt.HasText("账号视觉标签") {
		t.Fatal("ResetFields 后自定义标签应保留")
	}
	if got := inst.GetFieldsError(); len(got) != 2 || got[0] != "" || got[1] != "" {
		t.Fatalf("ResetFields 后错误快照=%v, want 全空", got)
	}
	if submits != 0 || failed != 0 {
		t.Fatalf("ResetFields 不应调提交回调: submits=%d failed=%d", submits, failed)
	}

	// 填值后 Submit 成功：清错误、调用 onSubmit 一次。
	val.Set("alice")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 0 || len(failedMsgs) != 0 {
		t.Fatalf("成功提交回调异常: submits=%d failed=%d msgs=%v", submits, failed, failedMsgs)
	}
	formFeedbackDescriptionEqual(t, tt, "账号", "请输入账号", false, "成功提交")
	if tt.HasText("账号必填") || !tt.HasText("账号视觉标签") {
		t.Fatalf("成功提交后应无错误且保留自定义标签: texts=%q", tt.Texts())
	}
	if got := inst.GetFieldsError(); len(got) != 2 || got[0] != "" || got[1] != "" {
		t.Fatalf("成功提交后错误快照=%v, want 全空", got)
	}

	// 清空后 Submit 失败：失败回调各一次、不调 onSubmit；错误重新显示。
	val.Set("")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 1 || len(failedMsgs) != 1 || failedMsgs[0] != "账号必填" {
		t.Fatalf("失败提交回调异常: submits=%d failed=%d msgs=%v", submits, failed, failedMsgs)
	}
	formFeedbackDescriptionEqual(t, tt, "账号", "账号必填", true, "失败提交")
	if !tt.HasText("账号必填") || !tt.HasText("账号视觉标签") {
		t.Fatalf("失败提交后应显示错误且保留自定义标签: texts=%q", tt.Texts())
	}

	// 修正后通过 footer 提交按钮走同一路径成功；旧 Label 文本仍不绘制。
	val.Set("bob")
	tt.Frame()
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if submits != 2 || failed != 1 {
		t.Fatalf("footer 提交回调异常: submits=%d failed=%d", submits, failed)
	}
	if got := inst.GetFieldsError(); len(got) != 2 || got[0] != "" || got[1] != "" {
		t.Fatalf("footer 成功提交后错误快照=%v, want 全空", got)
	}
	for _, label := range []string{"账号", "备注"} {
		if _, ok := tt.AccessByRole(ui.RoleTextField, label); !ok {
			t.Fatalf("提交后字段读屏名 %q 应仍存在", label)
		}
	}
	if contentCalls != 1 {
		t.Fatalf("校验/提交/Reset 后 builder 仍只应调用 1 次，实际 %d", contentCalls)
	}
}

// TestUIUXFormLabelContentExternalInvalidAndFeedback：自定义标签不改变外部
// Invalid/InvalidSignal 的文案优先级、Invalid/Description 状态，也不改变
// HasFeedback 的 Errors/Warnings 列表布局；切换与重置时自定义标签始终保留。
func TestUIUXFormLabelContentExternalInvalidAndFeedback(t *testing.T) {
	t.Run("static-invalid-priority", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 220, func() {
			Form([]FormItemConfig{{
				Label: "邮箱", Invalid: true, InvalidText: "邮箱格式错误", Help: "请输入邮箱",
				LabelContent: func() ui.Element { return ui.Text("邮箱视觉标签") },
				Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
			}})
		})
		if !tt.HasText("邮箱格式错误") || tt.HasText("请输入邮箱") {
			t.Fatalf("Invalid 时错误文案应优先于 Help: texts=%q", tt.Texts())
		}
		if !tt.HasText("邮箱视觉标签") {
			t.Fatal("Invalid 时自定义标签应保留")
		}
		formFeedbackDescriptionEqual(t, tt, "邮箱", "邮箱格式错误", true, "静态 Invalid")
	})

	t.Run("invalid-signal-toggle", func(t *testing.T) {
		ext := ui.NewSignal(false)
		tt := newFormFeedbackTester(t, 390, 220, func() {
			Form([]FormItemConfig{{
				Label: "手机号", InvalidSignal: ext, InvalidText: "手机号格式错误", Help: "请输入手机号",
				LabelContent: func() ui.Element { return ui.Text("手机号视觉标签") },
				Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("手机号输入")) },
			}})
		})
		formFeedbackDescriptionEqual(t, tt, "手机号", "请输入手机号", false, "InvalidSignal=false")
		ext.Set(true)
		tt.Frame()
		tt.Frame()
		formFeedbackDescriptionEqual(t, tt, "手机号", "手机号格式错误", true, "InvalidSignal=true")
		if !tt.HasText("手机号格式错误") || !tt.HasText("手机号视觉标签") {
			t.Fatalf("InvalidSignal=true 应显示错误并保留自定义标签: texts=%q", tt.Texts())
		}
		ext.Set(false)
		tt.Frame()
		tt.Frame()
		formFeedbackDescriptionEqual(t, tt, "手机号", "请输入手机号", false, "InvalidSignal 恢复")
		if tt.HasText("手机号格式错误") || !tt.HasText("手机号视觉标签") {
			t.Fatalf("恢复后应隐藏错误并保留自定义标签: texts=%q", tt.Texts())
		}
	})

	t.Run("has-feedback-lists", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "用户名", Help: "请输入用户名",
				LabelContent: func() ui.Element { return ui.Text("用户名视觉标签") },
				HasFeedback:  true,
				Errors:       []string{"错误一"},
				Warnings:     []string{"警告一"},
				Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("用户名输入")) },
			}})
		})
		if !tt.HasText("用户名视觉标签") || !tt.HasText("错误一") || !tt.HasText("警告一") || !tt.HasText("请输入用户名") {
			t.Fatalf("HasFeedback 列表与自定义标签应同时显示: texts=%q", tt.Texts())
		}
		formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名\n错误一\n警告一", false, "HasFeedback 列表")
		if n := formFeedbackCountText(tt, "错误一"); n != 1 {
			t.Fatalf("错误一应只显示一次，实际 %d", n)
		}
		if n := formFeedbackCountText(tt, "警告一"); n != 1 {
			t.Fatalf("警告一应只显示一次，实际 %d", n)
		}
	})
}

// TestUIUXFormLabelContentDynamicRebuild：ui.DynamicOn 重建 FormItem 时重新
// 调用 LabelContent，旧视觉节点被移除、新节点显示；Label/读屏名保持，点击新
// 自定义文本仍聚焦控件。
func TestUIUXFormLabelContentDynamicRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	calls := 0
	sig := ui.NewSignal("")
	const label = "动态字段"
	tt := ui.NewTester(func() {
		Apply(Light())
		ui.DynamicOn(stage.Get, func(v int) {
			text := "动态标签一"
			if v > 0 {
				text = "动态标签二"
			}
			Form([]FormItemConfig{{
				Label: label,
				LabelContent: func() ui.Element {
					calls++
					return ui.Text(text)
				},
				Child: func() { Input(sig, InputPlaceholder("动态输入")) },
			}})
		})
	}, 390, 220)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	if calls != 1 || !tt.HasText("动态标签一") {
		t.Fatalf("首次构建应调用 builder 一次并显示动态标签一: calls=%d texts=%q", calls, tt.Texts())
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("首次构建字段 Name=%q, want %q", field.Name, label)
	}
	if err := tt.Click("动态标签一"); err != nil {
		t.Fatalf("点击首次自定义标签失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, label).Focused {
		t.Fatal("首次自定义标签的点击应聚焦控件")
	}

	stage.Set(1)
	tt.Frame()
	tt.Frame()
	if calls != 2 {
		t.Fatalf("Dynamic 重建后 builder 应再次调用，calls=%d want 2", calls)
	}
	if !tt.HasText("动态标签二") {
		t.Fatalf("重建后应显示新自定义标签: texts=%q", tt.Texts())
	}
	if tt.HasText("动态标签一") {
		t.Fatalf("重建后旧自定义标签节点应被移除: texts=%q", tt.Texts())
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("重建后字段 Name=%q, want %q", field.Name, label)
	}
	if n := formFeedbackCountAccessName(tt, label); n != 1 {
		t.Fatalf("重建后 Label 读屏名应只出现一次，实际 %d", n)
	}
	if err := tt.Click("动态标签二"); err != nil {
		t.Fatalf("点击重建后的自定义标签失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, label).Focused {
		t.Fatal("重建后点击自定义标签仍应聚焦控件")
	}
}

// TestUIUXFormLabelContentThemeRebuild：主题切换后根视图重建会再次调用
// LabelContent，并保持自定义视觉节点与 Label 读屏名；自定义纯文本继承主题
// TextSecondary 色，亮/暗主题切换后颜色像素随 Token 变化且旧 Label 文本仍不
// 参与绘制。
func TestUIUXFormLabelContentThemeRebuild(t *testing.T) {
	rev := ui.NewSignal(0)
	calls := 0
	const label = "主题字段"
	const visual = "主题视觉标签"
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(v int) {
			if v == 0 {
				Apply(Light())
			} else {
				Apply(Dark())
			}
			Form([]FormItemConfig{{
				Label: label,
				LabelContent: func() ui.Element {
					calls++
					return ui.Text(visual)
				},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("主题输入")) },
			}})
		})
	}, 390, 220)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	if calls != 1 {
		t.Fatalf("亮色初始构建 builder 调用=%d, want 1", calls)
	}
	if !tt.HasText(visual) {
		t.Fatalf("亮色主题应显示自定义标签: texts=%q", tt.Texts())
	}
	lightRect := formFeedbackMustFind(t, tt, visual)
	if n := formLabelContentCountNearColor(tt.Image(), lightRect, Light().TextSecondary, 8); n == 0 {
		t.Fatal("亮色主题下自定义文本应使用 Light().TextSecondary")
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("亮色字段 Name=%q, want %q", field.Name, label)
	}

	rev.Set(1)
	tt.Frame()
	tt.Frame()
	if calls != 2 {
		t.Fatalf("切换暗色主题重建后 builder 应再次调用，calls=%d want 2", calls)
	}
	if !tt.HasText(visual) {
		t.Fatalf("暗色主题应仍显示自定义标签: texts=%q", tt.Texts())
	}
	darkRect := formFeedbackMustFind(t, tt, visual)
	if n := formLabelContentCountNearColor(tt.Image(), darkRect, Dark().TextSecondary, 8); n == 0 {
		t.Fatal("暗色主题下自定义文本应使用 Dark().TextSecondary")
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("暗色字段 Name=%q, want %q", field.Name, label)
	}
	if n := formFeedbackCountAccessName(tt, label); n != 1 {
		t.Fatalf("暗色主题下 Label 读屏名应只出现一次，实际 %d", n)
	}
	for _, ai := range tt.AccessAll() {
		if strings.Contains(ai.Name, visual) {
			t.Fatalf("暗色主题下自定义视觉文字不应进入读屏树: %+v", ai)
		}
	}

	rev.Set(0)
	tt.Frame()
	tt.Frame()
	if calls != 3 || !tt.HasText(visual) {
		t.Fatalf("切回亮色主题应再次重建并显示自定义标签: calls=%d texts=%q", calls, tt.Texts())
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("切回亮色字段 Name=%q, want %q", field.Name, label)
	}
}

// TestUIUXFormLabelContentNestedInteraction：自定义 label 节点含 Button 等交互
// 控件时，按 MyGo 最内层命中规则只触发该控件自身：不聚焦表单控件、不改值、
// 不提交、不触发行/label 的聚焦动作；该节点位于 AccessHidden 子树内，不单独
// 进入读屏树。点击自定义节点中的纯视觉文字仍按 LabelledBy 聚焦控件。
func TestUIUXFormLabelContentNestedInteraction(t *testing.T) {
	clicks, submits := 0, 0
	sig := ui.NewSignal("")
	const label = "操作字段"
	const plain = "纯视觉标签"
	const buttonText = "标签内按钮"
	tt := newFormFeedbackTester(t, 390, 300, func() {
		Form([]FormItemConfig{{
			Label: label,
			LabelContent: func() ui.Element {
				return ui.Column().Style(s.Gap(dip4)).Children(func() {
					ui.Text(plain)
					Button(buttonText, ButtonOnClick(func() { clicks++ }))
				})
			},
			Child: func() { Input(sig, InputPlaceholder("操作输入")) },
		}},
			FormFooter(func() { Button("提交") }),
			FormOnSubmit(func() { submits++ }),
		)
		ui.Text("外部标记")
	})
	if !tt.HasText(plain) || !tt.HasText(buttonText) {
		t.Fatalf("自定义 label 节点应显示纯视觉文字与按钮: texts=%q", tt.Texts())
	}
	field := formFeedbackField(t, tt, label)
	if field.Name != label {
		t.Fatalf("字段 Name=%q, want Label=%q", field.Name, label)
	}
	if n := formFeedbackCountAccessName(tt, label); n != 1 {
		t.Fatalf("Label 读屏名只应命名字段一次，实际 %d", n)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, buttonText); ok {
		t.Fatal("AccessHidden 子树内的嵌套 Button 不应单独进入读屏树")
	}
	for _, ai := range tt.AccessAll() {
		if strings.Contains(ai.Name, plain) {
			t.Fatalf("自定义视觉文字不应成为读屏节点: %+v", ai)
		}
	}

	// 点击嵌套 Button：只运行 Button 自身回调，不聚焦表单控件/不改值/不提交。
	if err := tt.Click(buttonText); err != nil {
		t.Fatalf("点击嵌套自定义按钮失败: %v", err)
	}
	tt.Frame()
	if clicks != 1 {
		t.Fatalf("嵌套按钮回调次数=%d, want 1", clicks)
	}
	if formFeedbackField(t, tt, label).Focused {
		t.Fatal("点击嵌套按钮不应触发 label 的控件聚焦动作")
	}
	if sig.Get() != "" || submits != 0 {
		t.Fatalf("嵌套按钮不应改值或提交: value=%q submits=%d", sig.Get(), submits)
	}
	if tt.HasText("提交") == false {
		t.Fatal("footer 提交按钮应仍在")
	}

	// 点击纯视觉文字（非交互节点）：仍按 LabelledBy 聚焦控件，且不误触按钮。
	if err := tt.Click(plain); err != nil {
		t.Fatalf("点击纯视觉自定义文字失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, label).Focused {
		t.Fatal("点击纯视觉自定义文字应聚焦控件")
	}
	if clicks != 1 {
		t.Fatalf("点击纯视觉文字不应误触嵌套按钮: clicks=%d", clicks)
	}
	if sig.Get() != "" || submits != 0 {
		t.Fatalf("点击纯视觉文字不应改值/提交: value=%q submits=%d", sig.Get(), submits)
	}
	tt.Type("x")
	tt.Frame()
	if sig.Get() != "x" || submits != 0 {
		t.Fatalf("聚焦后输入应正常写入且不提交: value=%q submits=%d", sig.Get(), submits)
	}
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击 footer 提交失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if submits != 1 {
		t.Fatalf("footer 提交回调次数=%d, want 1", submits)
	}
}

package antmobile

import (
	"crypto/sha256"
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// 移动 Form requiredMarkStyle（默认 Asterisk / TextRequired / TextOptional /
// None）的 UI/UX 测试。约定（与 form.go / locale.go godoc 一致）：
//   - 默认零值/显式 Asterisk/非法 kind 回落都与旧星号整图逐字节一致；默认无
//     golden 变化。
//   - 四态只看 FormItemConfig.Required（只控标记，不参与 Rules/依赖校验，也不
//     从 Rules.Required 推导）：text-required 仅 Required=true 显示 "(必填)"，
//     text-optional 仅 Required=false 显示 "(选填)"，none 无标记。
//   - 文字标记为 Weak 色、同字号/行高、左间距 tok.Space(1)=4px；AccessHidden，
//     不并入 LabelledBy/读屏字段名；Help 按钮在 label+标记之后。
//   - 长 label/窄窗 240、320 下文字标记在 label 槽内换行并保持完整宽度，
//     LabelContent 自定义视觉与标记共存，不裁切/撑破/重叠。

func formRequiredMarkImageHash(tt *ui.Tester) [32]byte {
	return sha256.Sum256(tt.Image().Pix)
}

// formRequiredMarkAssertWeak 确认文字标记使用 Light().Weak（#999）而非
// TextSecondary（#666）：最暗像素接近 153、且存在接近 Weak 的核心像素。
// MyGo 文本为亚像素抗锯齿（边缘带彩色 fringe，见探针），因此不要求灰度边。
func formRequiredMarkAssertWeak(t *testing.T, img *image.RGBA, r ui.Rect) {
	t.Helper()
	if r.W <= 0 || r.H <= 0 {
		t.Fatalf("文字标记应有正尺寸: %+v", r)
	}
	b := img.Bounds()
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(formLabelContentRight(r)))), int(math.Ceil(float64(formLabelContentBottom(r))))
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
	minLuma, nonWhite := 255, 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := img.RGBAAt(x, y)
			if p.R == 255 && p.G == 255 && p.B == 255 {
				continue
			}
			nonWhite++
			if luma := (int(p.R) + int(p.G) + int(p.B)) / 3; luma < minLuma {
				minLuma = luma
			}
		}
	}
	if nonWhite == 0 {
		t.Fatalf("文字标记区域 %+v 没有绘制任何像素", r)
	}
	if minLuma < 140 || minLuma > 185 {
		t.Fatalf("文字标记最暗灰度=%d，应接近 Weak(153) 而非 TextSecondary(102) / 背景(255)", minLuma)
	}
	if n := formLabelContentCountNearColor(img, r, Light().Weak, 8); n == 0 {
		t.Fatalf("文字标记区域 %+v 应含接近 Light().Weak 的核心像素", r)
	}
}

func formRequiredMarkSetLocale(t *testing.T, l *Locale) {
	t.Helper()
	saved := CurrentLocale()
	SetLocale(l)
	t.Cleanup(func() { SetLocale(saved) })
}

// TestUIUXFormRequiredMarkDefaultAsteriskPixelUnchanged：未传 FormRequiredMarkStyle
// 的默认 asterisk 与旧实现镜像整图逐字节/hash 完全一致（含 Required 真/假、
// Help、水平/垂直）；旧红星位置不变、无文字括注。
func TestUIUXFormRequiredMarkDefaultAsteriskPixelUnchanged(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			makeItems := func() []FormItemConfig {
				return []FormItemConfig{
					{
						Label: "姓名", Required: true, Help: "请输入姓名",
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
					},
					{
						Label: "备注", Required: false, Help: "可选备注",
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("备注输入")) },
					},
				}
			}
			base := newFormFeedbackTester(t, 390, 280, func() {
				Form(makeItems(), FormVertical(vertical))
			})
			legacy := newFormFeedbackTester(t, 390, 280, func() {
				formExtrasLegacyForm(makeItems(), FormVertical(vertical))
			})
			formFeedbackSameImage(t, base, legacy, "默认 asterisk 应与旧实现整图逐像素一致")
			if hb, hl := formRequiredMarkImageHash(base), formRequiredMarkImageHash(legacy); hb != hl {
				t.Fatalf("默认 asterisk 整图 hash 与旧实现不一致: got=%x want=%x", hb, hl)
			}
			font := float32(17)
			if vertical {
				font = 15
			}
			star, ok := base.Find("*")
			if !ok {
				t.Fatal("Required=true 的旧 asterisk 应仍显示红星")
			}
			formFeedbackNear(t, star.X, 16-font*0.6, 1.0, "默认旧红星仍在 label 左 -0.6em")
			if n := formFeedbackCountText(base, "*"); n != 1 {
				t.Fatalf("仅 Required=true 项应有 1 个星号，实际 %d", n)
			}
			for _, mark := range []string{"(必填)", "(选填)"} {
				if base.HasText(mark) {
					t.Fatalf("默认 asterisk 不应出现文字括注 %q: texts=%q", mark, base.Texts())
				}
			}
			if field := formFeedbackField(t, base, "姓名"); field.Name != "姓名" || field.Description != "请输入姓名" {
				t.Fatalf("默认路径字段 %q 读屏态异常: %+v", "姓名", field)
			}
			if field := formFeedbackField(t, base, "备注"); field.Name != "备注" || field.Description != "可选备注" {
				t.Fatalf("默认路径字段 %q 读屏态异常: %+v", "备注", field)
			}
		})
	}
}

// TestUIUXFormRequiredMarkExplicitAsteriskAndInvalidFallback：显式
// FormRequiredMarkStyle(FormRequiredMarkAsterisk)、未知/非法 kind（正/负）、
// 尾随 nil FormOption 均保持/回落默认 asterisk，整图与 hash 与未传一致。
func TestUIUXFormRequiredMarkExplicitAsteriskAndInvalidFallback(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v", vertical), func(t *testing.T) {
			makeItems := func() []FormItemConfig {
				return []FormItemConfig{
					{
						Label: "姓名", Required: true, Help: "请输入姓名",
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
					},
					{
						Label: "备注", Required: false, Help: "可选备注",
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("备注输入")) },
					},
				}
			}
			base := newFormFeedbackTester(t, 390, 280, func() {
				Form(makeItems(), FormVertical(vertical))
			})
			baseHash := formRequiredMarkImageHash(base)
			cases := []struct {
				name string
				opt  FormOption
			}{
				{"explicit-asterisk", FormRequiredMarkStyle(FormRequiredMarkAsterisk)},
				{"invalid-positive-kind", FormRequiredMarkStyle(FormRequiredMarkKind(999))},
				{"invalid-negative-kind", FormRequiredMarkStyle(FormRequiredMarkKind(-3))},
				{"nil-option-skipped", nil},
			}
			for _, c := range cases {
				t.Run(c.name, func(t *testing.T) {
					tt := newFormFeedbackTester(t, 390, 280, func() {
						Form(makeItems(), FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkAsterisk), c.opt)
					})
					formFeedbackSameImage(t, tt, base, "显式 asterisk/非法回落/ nil 应保持旧整图")
					if h := formRequiredMarkImageHash(tt); h != baseHash {
						t.Fatalf("整图 hash 与默认不一致: got=%x want=%x", h, baseHash)
					}
					if _, ok := tt.Find("*"); !ok {
						t.Fatal("回落 asterisk 应显示红星")
					}
					if tt.HasText("(必填)") || tt.HasText("(选填)") {
						t.Fatalf("回落 asterisk 不应出现文字标记: texts=%q", tt.Texts())
					}
				})
			}
		})
	}
}

// TestUIUXFormRequiredMarkStatesMatrix：四态 × Required true/false × 水平/垂直
// 共 16 组：asterisk 仅 Required=true 显示旧红星；text-required 仅 Required=true
// 显示 "(必填)"；text-optional 仅 Required=false 显示 "(选填)"；none 无任何
// 标记。四态均不改字段 Name/Description、标记不进入读屏树。
func TestUIUXFormRequiredMarkStatesMatrix(t *testing.T) {
	kinds := []struct {
		name string
		kind FormRequiredMarkKind
	}{
		{"asterisk", FormRequiredMarkAsterisk},
		{"text-required", FormRequiredMarkTextRequired},
		{"text-optional", FormRequiredMarkTextOptional},
		{"none", FormRequiredMarkNone},
	}
	for _, k := range kinds {
		for _, required := range []bool{true, false} {
			for _, vertical := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/required=%v/vertical=%v", k.name, required, vertical), func(t *testing.T) {
					tt := newFormFeedbackTester(t, 390, 220, func() {
						Form([]FormItemConfig{{
							Label: "字段", Required: required,
							Child: func() { Input(ui.NewSignal(""), InputPlaceholder("字段输入")) },
						}}, FormVertical(vertical), FormRequiredMarkStyle(k.kind))
					})
					font := float32(17)
					if vertical {
						font = 15
					}
					labelR, labelOK := tt.Find("字段")
					if !labelOK || labelR.W <= 0 || labelR.H <= 0 {
						t.Fatalf("找不到 label 视觉盒: ok=%v rect=%+v", labelOK, labelR)
					}
					field := formFeedbackField(t, tt, "字段")
					if field.Name != "字段" {
						t.Fatalf("字段 Name=%q, want 字段（标记不并入读屏名）", field.Name)
					}
					if field.Description != "" {
						t.Fatalf("字段 Description=%q, want 空（标记不并入描述）", field.Description)
					}
					if n := formFeedbackCountAccessName(tt, "字段"); n != 1 {
						t.Fatalf("字段读屏名应只出现一次，实际 %d", n)
					}

					star, starOK := tt.Find("*")
					wantStar := k.kind == FormRequiredMarkAsterisk && required
					if wantStar {
						if !starOK {
							t.Fatal("asterisk + Required=true 应显示红星")
						}
						formFeedbackNear(t, star.X, labelR.X-font*0.6, 1.0, "asterisk 仍在 label 左 -0.6em")
						if formLabelContentRight(star) > labelR.X+0.8 {
							t.Fatalf("asterisk 应在 label 前，不压住 label: star=%+v label=%+v", star, labelR)
						}
					} else if starOK {
						t.Fatalf("当前态不应有星号: kind=%s required=%v star=%+v", k.name, required, star)
					}

					wantMark := ""
					switch k.kind {
					case FormRequiredMarkTextRequired:
						if required {
							wantMark = "(必填)"
						}
					case FormRequiredMarkTextOptional:
						if !required {
							wantMark = "(选填)"
						}
					}
					for _, markText := range []string{"(必填)", "(选填)"} {
						r, ok := tt.Find(markText)
						if markText == wantMark {
							if !ok || r.W <= 0 || r.H <= 0 {
								t.Fatalf("应显示文字标记 %q: ok=%v rect=%+v", markText, ok, r)
							}
							formFeedbackNear(t, r.H, font*1.5, 0.8, "文字标记应与 label 同字号行高")
							if r.X < labelR.X-0.8 || formLabelContentRight(r) > formLabelContentRight(labelR)+0.8 {
								t.Fatalf("文字标记应在 label 盒内: mark=%+v label=%+v", r, labelR)
							}
						} else if ok {
							t.Fatalf("当前态不应显示文字标记 %q: state kind=%s required=%v vertical=%v", markText, k.name, required, vertical)
						}
					}
					for _, ai := range tt.AccessAll() {
						if strings.Contains(ai.Name, "(必填)") || strings.Contains(ai.Name, "(选填)") {
							t.Fatalf("文字标记不应进入读屏树: %+v", ai)
						}
					}
				})
			}
		}
	}
}

// TestUIUXFormRequiredMarkTextStyleSpacingAndHelpOrder：text-required /
// text-optional 在水平、垂直布局下：Weak 色、同字号行高、左间距
// tok.Space(1)=4px、位于 label 文本后；LabelHelp 在 label+标记整体之后 4px
// 且垂直居中；控件列几何与旧固定列相同，字段名/描述不污染。
func TestUIUXFormRequiredMarkTextStyleSpacingAndHelpOrder(t *testing.T) {
	cases := []struct {
		name     string
		kind     FormRequiredMarkKind
		required bool
		markText string
	}{
		{"text-required", FormRequiredMarkTextRequired, true, "(必填)"},
		{"text-optional", FormRequiredMarkTextOptional, false, "(选填)"},
	}
	const label = "姓名"
	const helpText = "字段帮助说明"
	for _, c := range cases {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/vertical=%v", c.name, vertical), func(t *testing.T) {
				font := float32(17)
				if vertical {
					font = 15
				}
				// 基线：同 label、默认 asterisk、Required=false → 无星无文字，
				// label 盒宽/位置即纯 label 文本框。
				base := newFormFeedbackTester(t, 390, 220, func() {
					Form([]FormItemConfig{{
						Label: label, Required: false,
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("基础输入")) },
					}}, FormVertical(vertical))
				})
				baseLabel := formFeedbackMustFind(t, base, label)

				tt := newFormFeedbackTester(t, 390, 240, func() {
					Form([]FormItemConfig{{
						Label: label, Required: c.required, LabelHelp: helpText,
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("标记输入")) },
					}}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
				})
				labelBox := formFeedbackMustFind(t, tt, label)
				mark := formFeedbackMustFind(t, tt, c.markText)
				help := formFeedbackButton(t, tt, label+" 字段帮助")

				formFeedbackNear(t, mark.X, formLabelContentRight(baseLabel)+4, 0.8, "文字标记左间距应为 tok.Space(1)=4px")
				formFeedbackNear(t, mark.Y, baseLabel.Y, 0.8, "文字标记与 label 同行顶部对齐")
				formFeedbackNear(t, mark.H, font*1.5, 0.8, "文字标记与 label 同字号行高")
				if mark.X < formLabelContentRight(baseLabel)-0.8 {
					t.Fatalf("文字标记不应压住 label 文本: label=%+v mark=%+v", baseLabel, mark)
				}
				if mark.X < labelBox.X-0.8 || formLabelContentRight(mark) > formLabelContentRight(labelBox)+0.8 {
					t.Fatalf("文字标记应在 label 视觉盒内: box=%+v mark=%+v", labelBox, mark)
				}
				formRequiredMarkAssertWeak(t, tt.Image(), mark)

				// Help 在 label+requiredMark 整体之后 4px，并与整行垂直居中。
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(labelBox)+4, 0.8, "Help 应在 label+requiredMark 后 4px")
				formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(labelBox), 0.8, "Help 应与 label+标记行垂直居中")
				if formLabelContentRight(mark) > help.Bounds.X+0.8 {
					t.Fatalf("文字标记应在 Help 之前: mark=%+v help=%+v", mark, help.Bounds)
				}

				field := formFeedbackField(t, tt, label)
				if field.Name != label {
					t.Fatalf("字段 Name=%q, want %q", field.Name, label)
				}
				if field.Description != "" {
					t.Fatalf("字段 Description=%q, want 空", field.Description)
				}
				wantX := float32(16)
				if !vertical {
					wantX = 16 + 17*6.8 + 12
				}
				formFeedbackNear(t, field.Bounds.X, wantX, 0.8, "控件列起点保持旧 label 槽几何")
				for _, ai := range tt.AccessAll() {
					if strings.Contains(ai.Name, c.markText) {
						t.Fatalf("文字标记不应进入读屏树: %+v", ai)
					}
				}
				if !tt.HasText(c.markText) {
					t.Fatalf("文字标记应可见: texts=%q", tt.Texts())
				}
			})
		}
	}
}

// TestUIUXFormRequiredMarkAccessHiddenNoExtraReadNodes：文字标记虽然可见（在
// label 盒内），但整盒 AccessHidden，不产生额外读屏节点，不改变 LabelledBy
// 字段名/描述；Help 按钮仍独立可访问。
func TestUIUXFormRequiredMarkAccessHiddenNoExtraReadNodes(t *testing.T) {
	const label = "邮箱"
	const markText = "(必填)"
	tt := newFormFeedbackTester(t, 390, 220, func() {
		Form([]FormItemConfig{{
			Label: label, Required: true, LabelHelp: "邮箱说明",
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
		}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
	})
	if !tt.HasText(markText) {
		t.Fatalf("文字标记应作为可见文字显示: texts=%q", tt.Texts())
	}
	field := formFeedbackField(t, tt, label)
	if field.Name != label {
		t.Fatalf("字段 Name=%q, want %q（不含标记）", field.Name, label)
	}
	if field.Description != "" {
		t.Fatalf("字段 Description=%q, want 空", field.Description)
	}
	if n := formFeedbackCountAccessName(tt, label); n != 1 {
		t.Fatalf("Label 读屏名应只命名字段一次，实际 %d", n)
	}
	for _, ai := range tt.AccessAll() {
		if strings.Contains(ai.Name, markText) || strings.Contains(ai.Name, "选填") {
			t.Fatalf("标记文本不应成为独立读屏节点或并入名称: %+v", ai)
		}
	}
	// Help 按钮仍按 Label（非 Label+标记）朗读并可聚焦。
	help := formFeedbackButton(t, tt, label+" 字段帮助")
	if !help.Focusable {
		t.Fatalf("Help 按钮应仍可聚焦: %+v", help)
	}
	// 文字标记是 label 盒内一部分：点击它仍按 LabelledBy 聚焦控件（旧 label 行为）。
	if err := tt.Click(markText); err != nil {
		t.Fatalf("点击文字标记失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, label).Focused {
		t.Fatal("点击文字标记仍应聚焦控件")
	}
}

// TestUIUXFormRequiredMarkEmptyLabel：空 Label 且无有效 LabelContent 时不单独
// 构造 label 盒/标记（与旧 asterisk 无 label 一致），LabelHelp 仍按旧窄
// prefix；空 Label + 零值 LabelContent 同样回退旧路径；空 Label + 有效
// LabelContent 时自定义视觉与文字标记共存，占水平 6.8em label 列。
func TestUIUXFormRequiredMarkEmptyLabel(t *testing.T) {
	kinds := []struct {
		name     string
		kind     FormRequiredMarkKind
		required bool
		markText string
	}{
		{"text-required", FormRequiredMarkTextRequired, true, "(必填)"},
		{"text-optional", FormRequiredMarkTextOptional, false, "(选填)"},
	}
	for _, c := range kinds {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprintf("no-content/%s/vertical=%v", c.name, vertical), func(t *testing.T) {
				tt := newFormFeedbackTester(t, 390, 220, func() {
					Form([]FormItemConfig{{
						Label: "", Required: c.required, LabelHelp: "无标签字段说明",
						Child: func() {
							Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("无标签占位"))
						},
					}}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
				})
				for _, mark := range []string{"(必填)", "(选填)"} {
					if tt.HasText(mark) {
						t.Fatalf("空 Label 且无 LabelContent 不应单独显示文字标记 %q: texts=%q", mark, tt.Texts())
					}
				}
				if star, ok := tt.Find("*"); ok {
					t.Fatalf("空 Label 且无 LabelContent 不应显示星号: star=%+v", star)
				}
				helpName := locOr(installedLocale().FormLabelHelp, DefaultLocale().FormLabelHelp)
				help := formFeedbackButton(t, tt, helpName)
				field := formFeedbackField(t, tt, "无标签输入")
				if field.Name != "无标签输入" || field.Description != "" {
					t.Fatalf("空 Label 控件读屏态异常: %+v", field)
				}
				if vertical {
					formFeedbackNear(t, field.Bounds.X, 16, 0.8, "空 Label 垂直控件列起点 16")
					if field.Bounds.Y < formLabelContentBottom(help.Bounds)-0.8 {
						t.Fatalf("空 Label 垂直帮助图标应在控件上方: help=%+v field=%+v", help.Bounds, field.Bounds)
					}
				} else {
					formFeedbackNear(t, field.Bounds.X, formLabelContentRight(help.Bounds)+dip12, 0.8, "空 Label 水平控件列紧随帮助图标 + 右内边距 12")
				}
			})
		}
	}

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("zero-content-fallback/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(content func() ui.Element) []FormItemConfig {
				item := FormItemConfig{
					Label: "", Required: true, LabelHelp: "无标签字段说明",
					Child: func() {
						Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("无标签占位"))
					},
				}
				if content != nil {
					item.LabelContent = content
				}
				return []FormItemConfig{item}
			}
			base := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(nil), FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			})
			zero := newFormFeedbackTester(t, 390, 220, func() {
				Form(makeItems(func() ui.Element { return ui.Element{} }), FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			})
			formFeedbackSameImage(t, zero, base, "空 Label + 零值 LabelContent 应回退旧空 Label/帮助路径且整图一致")
			if zero.HasText("(必填)") || zero.HasText("(选填)") {
				t.Fatalf("空 Label + 零值 LabelContent 不应显示文字标记: texts=%q", zero.Texts())
			}
			if _, ok := zero.Find("*"); ok {
				t.Fatal("空 Label + 零值 LabelContent 不应显示星号")
			}
			helpName := locOr(installedLocale().FormLabelHelp, DefaultLocale().FormLabelHelp)
			formFeedbackButton(t, zero, helpName)
			if field := formFeedbackField(t, zero, "无标签输入"); field.Name != "无标签输入" {
				t.Fatalf("回退路径字段 Name=%q, want 显式 AriaLabel", field.Name)
			}
		})
	}

	for _, c := range kinds {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprintf("with-custom-content/%s/vertical=%v", c.name, vertical), func(t *testing.T) {
				const visual = "空标签视觉"
				tt := newFormFeedbackTester(t, 390, 260, func() {
					Form([]FormItemConfig{{
						Label: "", Required: c.required, LabelHelp: "无标签帮助",
						LabelContent: func() ui.Element { return ui.Text(visual) },
						Child: func() {
							Input(ui.NewSignal(""), InputAriaLabel("空标签输入"), InputPlaceholder("空标签占位"))
						},
					}}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
				})
				custom := formFeedbackMustFind(t, tt, visual)
				mark := formFeedbackMustFind(t, tt, c.markText)
				helpName := locOr(installedLocale().FormLabelHelp, DefaultLocale().FormLabelHelp)
				help := formFeedbackButton(t, tt, helpName)
				field := formFeedbackField(t, tt, "空标签输入")
				if field.Name != "空标签输入" || field.Description != "" {
					t.Fatalf("空 Label + 自定义节点控件读屏态异常: %+v", field)
				}
				if tt.HasText("(必填)") && c.markText != "(必填)" {
					t.Fatalf("不应显示 (必填): texts=%q", tt.Texts())
				}
				if tt.HasText("(选填)") && c.markText != "(选填)" {
					t.Fatalf("不应显示 (选填): texts=%q", tt.Texts())
				}
				for _, ai := range tt.AccessAll() {
					if strings.Contains(ai.Name, c.markText) || strings.Contains(ai.Name, visual) {
						t.Fatalf("空 Label 自定义视觉/标记不应进入读屏树: %+v", ai)
					}
				}
				labelLimit := float32(16 + 17*6.8)
				if vertical {
					labelLimit = 390 - 12
				}
				if custom.X < 16-0.8 || formLabelContentRight(custom) > labelLimit+0.8 || formLabelContentRight(mark) > labelLimit+0.8 {
					t.Fatalf("空 Label 自定义视觉/文字标记应留在 label 槽内: custom=%+v mark=%+v limit=%.2f", custom, mark, labelLimit)
				}
				formLabelContentInside(t, custom, 390, 260, "空 Label 自定义节点")
				formLabelContentInside(t, mark, 390, 260, "空 Label 文字标记")
				if formLabelContentRight(help.Bounds) > labelLimit+0.8 {
					t.Fatalf("空 Label + 自定义节点 + 标记时 Help 不应溢出 label 槽: help=%+v limit=%.2f", help.Bounds, labelLimit)
				}
				if help.Bounds.X < formLabelContentRight(custom)-0.8 || help.Bounds.X < formLabelContentRight(mark)-0.8 {
					t.Fatalf("Help 应在自定义节点+标记之后: custom=%+v mark=%+v help=%+v", custom, mark, help.Bounds)
				}
				if vertical {
					formFeedbackNear(t, field.Bounds.X, 16, 0.8, "空 Label 垂直控件列起点 16")
					if field.Bounds.Y < formLabelContentBottom(mark)-0.8 || field.Bounds.Y < formLabelContentBottom(custom)-0.8 {
						t.Fatalf("垂直布局控件应在自定义视觉+标记之后: field=%+v custom=%+v mark=%+v", field.Bounds, custom, mark)
					}
				} else {
					formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "空 Label + 有效自定义节点仍占 6.8em label 列")
				}
			})
		}
	}
}

// TestUIUXFormRequiredMarkCustomLabelContent：有效 LabelContent 替换旧 Label
// 可见文本（换 Label 字符串整图不变），同时在其后追加文字标记；短自定义
// 文本时标记紧随其后 4px、Help 再后 4px；零值 LabelContent 回退旧文本+标记
// 并与未传 LabelContent 整图一致。
func TestUIUXFormRequiredMarkCustomLabelContent(t *testing.T) {
	cases := []struct {
		name     string
		kind     FormRequiredMarkKind
		required bool
		markText string
	}{
		{"text-required", FormRequiredMarkTextRequired, true, "(必填)"},
		{"text-optional", FormRequiredMarkTextOptional, false, "(选填)"},
	}
	const customText = "昵称"
	const helpText = "字段帮助说明"
	for _, c := range cases {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/vertical=%v", c.name, vertical), func(t *testing.T) {
				font := float32(17)
				if vertical {
					font = 15
				}
				build := func(label string) *ui.Tester {
					return newFormFeedbackTester(t, 390, 240, func() {
						Form([]FormItemConfig{{
							Label: label, Required: c.required, LabelHelp: helpText,
							LabelContent: func() ui.Element { return ui.Text(customText) },
							Child:        func() { Input(ui.NewSignal(""), InputPlaceholder("自定义输入")) },
						}}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
					})
				}
				a := build("用户名称")
				b := build("成员编号")
				formFeedbackSameImage(t, a, b, "自定义 LabelContent 路径下旧 Label 字符串不应再绘制")
				custom := formFeedbackMustFind(t, a, customText)
				mark := formFeedbackMustFind(t, a, c.markText)
				box := formFeedbackMustFind(t, a, "用户名称")
				help := formFeedbackButton(t, a, "用户名称 字段帮助")
				field := formFeedbackField(t, a, "用户名称")
				if field.Name != "用户名称" || field.Description != "" {
					t.Fatalf("自定义 LabelContent + 标记字段读屏态异常: %+v", field)
				}
				formFeedbackNear(t, mark.X, formLabelContentRight(custom)+4, 0.8, "自定义视觉后文字标记间距 4px")
				formFeedbackNear(t, mark.Y, custom.Y, 0.8, "自定义视觉与文字标记同行顶部对齐")
				formFeedbackNear(t, mark.H, font*1.5, 0.8, "文字标记字号/行高与 label 一致")
				formRequiredMarkAssertWeak(t, a.Image(), mark)
				if mark.X < box.X-0.8 || formLabelContentRight(mark) > formLabelContentRight(box)+0.8 {
					t.Fatalf("自定义视觉+标记应在 label 视觉盒内: box=%+v mark=%+v", box, mark)
				}
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(box)+4, 0.8, "Help 应在自定义视觉+标记整体后 4px")
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(mark)+4, 0.8, "短自定义视觉时 Help 紧随文字标记 4px")
				formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(box), 0.8, "Help 应与自定义视觉+标记行垂直居中")
				wantX := float32(16)
				if !vertical {
					wantX = 16 + 17*6.8 + 12
				}
				formFeedbackNear(t, field.Bounds.X, wantX, 0.8, "自定义 LabelContent 不改变控件列起点")
				for _, ai := range a.AccessAll() {
					if strings.Contains(ai.Name, c.markText) || strings.Contains(ai.Name, customText) {
						t.Fatalf("自定义视觉/标记不应进入读屏树: %+v", ai)
					}
				}
				if !a.HasText(c.markText) {
					t.Fatalf("应显示文字标记: texts=%q", a.Texts())
				}
			})
		}
	}

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("zero-labelcontent-fallback/vertical=%v", vertical), func(t *testing.T) {
			makeItems := func(zeroContent bool) []FormItemConfig {
				item := FormItemConfig{
					Label: "姓名", Required: true,
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("回退输入")) },
				}
				if zeroContent {
					item.LabelContent = func() ui.Element { return ui.Element{} }
				}
				return []FormItemConfig{item}
			}
			plain := newFormFeedbackTester(t, 390, 240, func() {
				Form(makeItems(false), FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			})
			zero := newFormFeedbackTester(t, 390, 240, func() {
				Form(makeItems(true), FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			})
			formFeedbackSameImage(t, zero, plain, "零值 LabelContent 应回退旧文本 + 文字标记且整图一致")
			if _, ok := zero.Find("(必填)"); !ok {
				t.Fatalf("回退路径仍应显示 (必填): texts=%q", zero.Texts())
			}
			if field := formFeedbackField(t, zero, "姓名"); field.Name != "姓名" {
				t.Fatalf("回退路径字段 Name=%q, want 姓名", field.Name)
			}
		})
	}
}

// TestUIUXFormRequiredMarkLongLabelNarrowWindow：长 label + text-required /
// text-optional 在 240/320 窄窗、水平/垂直、有/无 LabelHelp 下：label 在槽内
// 折行，文字标记完整宽度（不被裁切/压缩）且留在视觉盒/窗口内，Help 在
// label+标记后 4px 且不重叠，控件列仍有正宽度并可点击输入。
func TestUIUXFormRequiredMarkLongLabelNarrowWindow(t *testing.T) {
	const longLabel = "这是一个非常长的必填字段标签名称"
	const helpText = "字段帮助说明"
	cases := []struct {
		name     string
		kind     FormRequiredMarkKind
		required bool
		markText string
	}{
		{"text-required", FormRequiredMarkTextRequired, true, "(必填)"},
		{"text-optional", FormRequiredMarkTextOptional, false, "(选填)"},
	}
	for _, c := range cases {
		for _, width := range []float32{320, 240} {
			for _, vertical := range []bool{false, true} {
				for _, withHelp := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/w=%.0f/vertical=%v/help=%v", c.name, width, vertical, withHelp), func(t *testing.T) {
						font := float32(17)
						if vertical {
							font = 15
						}
						// 正常宽度参考标记（同字号/同向/同 kind），用于验证窄窗不被压缩。
						ref := newFormFeedbackTester(t, 390, 200, func() {
							Form([]FormItemConfig{{
								Label: "参考", Required: c.required,
								Child: func() { Input(ui.NewSignal(""), InputPlaceholder("参考输入")) },
							}}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
						})
						refMark := formFeedbackMustFind(t, ref, c.markText)

						sig := ui.NewSignal("")
						tt := newFormFeedbackTester(t, width, 360, func() {
							item := FormItemConfig{
								Label: longLabel, Required: c.required,
								Child: func() { Input(sig, InputPlaceholder("窄窗输入")) },
							}
							if withHelp {
								item.LabelHelp = helpText
							}
							Form([]FormItemConfig{item}, FormVertical(vertical), FormRequiredMarkStyle(c.kind))
						})
						box := formFeedbackMustFind(t, tt, longLabel)
						mark := formFeedbackMustFind(t, tt, c.markText)
						field := formFeedbackField(t, tt, longLabel)
						formFeedbackNear(t, mark.W, refMark.W, 0.8, "窄窗文字标记宽度不应被裁切/压缩")
						formFeedbackNear(t, mark.H, refMark.H, 0.8, "窄窗文字标记高度应与参考一致")
						formFeedbackNear(t, mark.H, font*1.5, 0.8, "文字标记同字号行高")
						if mark.X < box.X-0.8 || formLabelContentRight(mark) > formLabelContentRight(box)+0.8 ||
							mark.Y < box.Y-0.8 || formLabelContentBottom(mark) > formLabelContentBottom(box)+0.8 {
							t.Fatalf("窄窗文字标记应在 label 视觉盒内完整可见: box=%+v mark=%+v", box, mark)
						}
						labelLimit := width - 12
						if !vertical {
							labelLimit = 16 + 17*6.8
						}
						if box.X < 16-0.8 || formLabelContentRight(box) > labelLimit+0.8 {
							t.Fatalf("长 label 视觉盒应留在 label 槽内: box=%+v limit=%.2f", box, labelLimit)
						}
						formLabelContentInside(t, box, width, 360, "长 label 视觉盒")
						formLabelContentInside(t, mark, width, 360, "长 label 文字标记")
						if withHelp {
							help := formFeedbackButton(t, tt, longLabel+" 字段帮助")
							formFeedbackNear(t, help.Bounds.X, formLabelContentRight(box)+4, 0.8, "窄窗 Help 应在 label+标记整体后 4px")
							formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(box), 0.8, "窄窗 Help 应与 label+标记行垂直居中")
							if formLabelContentRight(help.Bounds) > labelLimit+0.8 {
								t.Fatalf("窄窗 Help 不应溢出 label 槽: help=%+v limit=%.2f", help.Bounds, labelLimit)
							}
							if formLabelContentRight(mark) > help.Bounds.X+0.8 {
								t.Fatalf("长 label 下文字标记应与 Help 不重叠: mark=%+v help=%+v", mark, help.Bounds)
							}
							formLabelContentInside(t, help.Bounds, width, 360, "窄窗 Help")
						} else if _, ok := tt.AccessByRole(ui.RoleButton, longLabel+" 字段帮助"); ok {
							t.Fatal("未设置 LabelHelp 不应有 Help 按钮")
						}
						if field.Bounds.W <= 20 {
							t.Fatalf("窄窗长 label+标记不应把控件列挤没: field=%+v", field.Bounds)
						}
						formLabelContentInside(t, field.Bounds, width, 360, "窄窗控件")
						if vertical {
							formFeedbackNear(t, field.Bounds.X, 16, 0.8, "垂直布局控件列起点 16")
							formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(box)+4, 1.0, "垂直布局控件应在 label 视觉盒下 4px")
						} else {
							formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "水平布局控件列起点仍为固定 6.8em label 列 + 12")
						}
						// 控件仍可点击聚焦并输入，不被长标签/标记挤压成不可操作。
						tt.ClickAt(field.Bounds.Center())
						tt.Frame()
						if !formFeedbackField(t, tt, longLabel).Focused {
							t.Fatal("窄窗点击控件应能聚焦")
						}
						tt.Type("ok")
						tt.Frame()
						if got := sig.Get(); got != "ok" {
							t.Fatalf("窄窗下控件输入应写入信号: got=%q want ok", got)
						}
					})
				}
			}
		}
	}
}

// TestUIUXFormRequiredMarkCustomLabelContentNarrowWindow：有效 LabelContent
// 长自定义节点 + text-required 在 240/320、水平/垂直、带 LabelHelp 下：自定义
// 视觉在槽内折行、文字标记完整留在视觉盒/窗口内，Help 在整体后 4px 居中，
// 不重叠/不溢出，控件有正宽且可输入。
func TestUIUXFormRequiredMarkCustomLabelContentNarrowWindow(t *testing.T) {
	const customText = "这是一个非常长的自定义标签内容用于验证窄窗折行"
	const label = "字段"
	const markText = "(必填)"
	for _, width := range []float32{320, 240} {
		for _, vertical := range []bool{false, true} {
			t.Run(fmt.Sprintf("w=%.0f/vertical=%v", width, vertical), func(t *testing.T) {
				font := float32(17)
				if vertical {
					font = 15
				}
				ref := newFormFeedbackTester(t, 390, 200, func() {
					Form([]FormItemConfig{{
						Label: "参考", Required: true,
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("参考输入")) },
					}}, FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
				})
				refMark := formFeedbackMustFind(t, ref, markText)

				sig := ui.NewSignal("")
				tt := newFormFeedbackTester(t, width, 360, func() {
					Form([]FormItemConfig{{
						Label: label, Required: true, LabelHelp: "字段帮助",
						LabelContent: func() ui.Element { return ui.Text(customText) },
						Child:        func() { Input(sig, InputPlaceholder("窄窗输入")) },
					}}, FormVertical(vertical), FormRequiredMarkStyle(FormRequiredMarkTextRequired))
				})
				box := formFeedbackMustFind(t, tt, label)
				custom := formFeedbackMustFind(t, tt, customText)
				mark := formFeedbackMustFind(t, tt, markText)
				help := formFeedbackButton(t, tt, label+" 字段帮助")
				field := formFeedbackField(t, tt, label)

				formFeedbackNear(t, mark.W, refMark.W, 0.8, "自定义长内容窄窗下文字标记宽度不应被压缩")
				formFeedbackNear(t, mark.H, refMark.H, 0.8, "文字标记高度应与参考一致")
				if custom.H <= font*1.5*1.5 {
					t.Fatalf("窄窗长自定义视觉应折成多行: custom=%+v", custom)
				}
				labelLimit := width - 12
				if !vertical {
					labelLimit = 16 + 17*6.8
				}
				for name, r := range map[string]ui.Rect{"box": box, "custom": custom, "mark": mark} {
					if r.X < 16-0.8 || formLabelContentRight(r) > labelLimit+0.8 {
						t.Fatalf("窄窗自定义内容 %s 应留在 label 槽内: r=%+v limit=%.2f", name, r, labelLimit)
					}
					formLabelContentInside(t, r, width, 360, "窄窗自定义 "+name)
				}
				if custom.X < box.X-0.8 || formLabelContentRight(custom) > formLabelContentRight(box)+0.8 ||
					custom.Y < box.Y-0.8 || formLabelContentBottom(custom) > formLabelContentBottom(box)+0.8 {
					t.Fatalf("自定义视觉应在 label 视觉盒内: box=%+v custom=%+v", box, custom)
				}
				if mark.X < box.X-0.8 || formLabelContentRight(mark) > formLabelContentRight(box)+0.8 ||
					mark.Y < box.Y-0.8 || formLabelContentBottom(mark) > formLabelContentBottom(box)+0.8 {
					t.Fatalf("文字标记应在 label 视觉盒内完整可见: box=%+v mark=%+v", box, mark)
				}
				formFeedbackNear(t, help.Bounds.X, formLabelContentRight(box)+4, 0.8, "自定义长内容窄窗 Help 应在整体后 4px")
				formFeedbackNear(t, formLabelContentCenterY(help.Bounds), formLabelContentCenterY(box), 0.8, "Help 应与自定义视觉+标记整体垂直居中")
				if formLabelContentRight(help.Bounds) > labelLimit+0.8 {
					t.Fatalf("自定义长内容 + Help 不应溢出 label 槽: help=%+v limit=%.2f", help.Bounds, labelLimit)
				}
				if formLabelContentRight(mark) > help.Bounds.X+0.8 {
					t.Fatalf("文字标记不应与 Help 重叠: mark=%+v help=%+v", mark, help.Bounds)
				}
				formLabelContentInside(t, help.Bounds, width, 360, "窄窗 Help")
				if field.Bounds.W <= 20 {
					t.Fatalf("自定义长内容+标记不应把控件列挤没: field=%+v", field.Bounds)
				}
				if vertical {
					formFeedbackNear(t, field.Bounds.X, 16, 0.8, "垂直布局控件列起点 16")
					formFeedbackNear(t, field.Bounds.Y, formLabelContentBottom(box)+4, 1.0, "垂直布局控件应在 label 视觉盒下 4px")
				} else {
					formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "水平布局控件列起点仍为固定 6.8em label 列 + 12")
				}
				tt.ClickAt(field.Bounds.Center())
				tt.Frame()
				tt.Type("ok")
				tt.Frame()
				if got := sig.Get(); got != "ok" {
					t.Fatalf("窄窗自定义长内容下控件应可输入: got=%q want ok", got)
				}
				for _, ai := range tt.AccessAll() {
					if strings.Contains(ai.Name, markText) || strings.Contains(ai.Name, customText) {
						t.Fatalf("自定义视觉/标记不应进入读屏树: %+v", ai)
					}
				}
			})
		}
	}
}

// TestUIUXFormRequiredMarkLocaleOverrideAndFallback：默认内置 Locale 为简体中文
// （FormRequired「必填」/FormOptional「选填」）；SetLocale 可整体覆盖两文案；
// 空 FormOptional / 空 Locale 经 locOr 回退中文默认（不出现空标记/英文兜底）；
// 读屏字段名仍为 Label，不混入本地化标记。ant-mobile 当前唯一内置语言表是
// DefaultLocale（无独立英文表需同步）。
func TestUIUXFormRequiredMarkLocaleOverrideAndFallback(t *testing.T) {
	restore := CurrentLocale()
	t.Cleanup(func() { SetLocale(restore) })

	t.Run("default-locale-is-chinese", func(t *testing.T) {
		formRequiredMarkSetLocale(t, nil)
		def := DefaultLocale()
		if def.FormRequired != "必填" || def.FormOptional != "选填" {
			t.Fatalf("DefaultLocale 应为简体中文 FormRequired=必填/FormOptional=选填: got %q/%q", def.FormRequired, def.FormOptional)
		}
		cur := CurrentLocale()
		if cur.FormOptional != def.FormOptional || cur.FormRequired != def.FormRequired {
			t.Fatalf("SetLocale(nil) 后 CurrentLocale 应回退默认: %+v", cur)
		}
		tt := newFormFeedbackTester(t, 390, 300, func() {
			Form([]FormItemConfig{{
				Label: "字段甲", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			Form([]FormItemConfig{{
				Label: "字段乙", Required: false,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
		})
		if !tt.HasText("(必填)") || !tt.HasText("(选填)") {
			t.Fatalf("默认 Locale 应显示中文括注: texts=%q", tt.Texts())
		}
		if tt.HasText("()") {
			t.Fatalf("默认 Locale 不应产生空括号: texts=%q", tt.Texts())
		}
	})

	t.Run("custom-locale-overrides-both", func(t *testing.T) {
		l := DefaultLocale()
		l.FormRequired, l.FormOptional = "Required", "Optional"
		formRequiredMarkSetLocale(t, l)
		tt := newFormFeedbackTester(t, 390, 300, func() {
			Form([]FormItemConfig{{
				Label: "字段甲", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			Form([]FormItemConfig{{
				Label: "字段乙", Required: false,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
		})
		if !tt.HasText("(Required)") || !tt.HasText("(Optional)") {
			t.Fatalf("自定义 Locale 应覆盖两态文案: texts=%q", tt.Texts())
		}
		if tt.HasText("(必填)") || tt.HasText("(选填)") {
			t.Fatalf("自定义 Locale 下不应残留中文默认: texts=%q", tt.Texts())
		}
		for _, label := range []string{"字段甲", "字段乙"} {
			field := formFeedbackField(t, tt, label)
			if field.Name != label {
				t.Fatalf("本地化标记不应污染字段名 %q: got %q", label, field.Name)
			}
		}
	})

	t.Run("empty-optional-falls-back-to-default", func(t *testing.T) {
		formRequiredMarkSetLocale(t, &Locale{FormRequired: "必须"})
		tt := newFormFeedbackTester(t, 390, 300, func() {
			Form([]FormItemConfig{{
				Label: "字段甲", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			Form([]FormItemConfig{{
				Label: "字段乙", Required: false,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
		})
		if !tt.HasText("(必须)") {
			t.Fatalf("非空自定义 FormRequired 应生效: texts=%q", tt.Texts())
		}
		if !tt.HasText("(选填)") {
			t.Fatalf("空 FormOptional 应回退默认中文「选填」: texts=%q", tt.Texts())
		}
		if tt.HasText("()") {
			t.Fatalf("空 FormOptional 不应产生空括号: texts=%q", tt.Texts())
		}
	})

	t.Run("empty-locale-falls-back-all-defaults", func(t *testing.T) {
		formRequiredMarkSetLocale(t, &Locale{})
		tt := newFormFeedbackTester(t, 390, 300, func() {
			Form([]FormItemConfig{{
				Label: "字段甲", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			Form([]FormItemConfig{{
				Label: "字段乙", Required: false,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
		})
		if !tt.HasText("(必填)") || !tt.HasText("(选填)") {
			t.Fatalf("完全替换 Locale 且字段为空时应回退中文默认: texts=%q", tt.Texts())
		}
		if tt.HasText("()") {
			t.Fatalf("空 Locale 不应产生空括号: texts=%q", tt.Texts())
		}
	})
}

// TestUIUXFormRequiredMarkFormIsolationAndOptionPrecedence：Form 级样式互相
// 隔离（同窗口多个 Form 各自渲染）；多个 FormRequiredMarkStyle 最后调用者
// 生效（含中间 nil option）；后置非法 kind 回落 asterisk；后置 None 去标记。
func TestUIUXFormRequiredMarkFormIsolationAndOptionPrecedence(t *testing.T) {
	t.Run("two-forms-isolated", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 440, func() {
			Form([]FormItemConfig{{
				Label: "必填表单", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("必填表单输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
			Form([]FormItemConfig{{
				Label: "选填表单", Required: false,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("选填表单输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
			Form([]FormItemConfig{{
				Label: "星号表单", Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("星号表单输入")) },
			}})
		})
		if n := formFeedbackCountText(tt, "(必填)"); n != 1 {
			t.Fatalf("text-required Form 应恰显示一次 (必填)，实际 %d（texts=%q）", n, tt.Texts())
		}
		if n := formFeedbackCountText(tt, "(选填)"); n != 1 {
			t.Fatalf("text-optional Form 应恰显示一次 (选填)，实际 %d（texts=%q）", n, tt.Texts())
		}
		if n := formFeedbackCountText(tt, "*"); n != 1 {
			t.Fatalf("默认 asterisk Form 应恰显示一个星号，实际 %d", n)
		}
		for _, label := range []string{"必填表单", "选填表单", "星号表单"} {
			if field := formFeedbackField(t, tt, label); field.Name != label {
				t.Fatalf("Form 级样式不应污染字段名 %q: got %q", label, field.Name)
			}
		}
	})

	t.Run("later-option-wins", func(t *testing.T) {
		cases := []struct {
			name     string
			opts     []FormOption
			required bool
			wantMark string
			wantStar bool
			noMark   string
		}{
			{
				"required-then-optional",
				[]FormOption{FormRequiredMarkStyle(FormRequiredMarkTextRequired), nil, FormRequiredMarkStyle(FormRequiredMarkTextOptional)},
				false, "(选填)", false, "(必填)",
			},
			{
				"optional-then-required",
				[]FormOption{FormRequiredMarkStyle(FormRequiredMarkTextOptional), FormRequiredMarkStyle(FormRequiredMarkTextRequired)},
				true, "(必填)", false, "(选填)",
			},
			{
				"required-then-none",
				[]FormOption{FormRequiredMarkStyle(FormRequiredMarkTextRequired), FormRequiredMarkStyle(FormRequiredMarkNone)},
				true, "", false, "(必填)",
			},
			{
				"required-then-invalid-falls-back-asterisk",
				[]FormOption{FormRequiredMarkStyle(FormRequiredMarkTextRequired), FormRequiredMarkStyle(FormRequiredMarkKind(999))},
				true, "", true, "(必填)",
			},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				opts := append([]FormOption{FormVertical(false)}, c.opts...)
				tt := newFormFeedbackTester(t, 390, 220, func() {
					Form([]FormItemConfig{{
						Label: "字段", Required: c.required,
						Child: func() { Input(ui.NewSignal(""), InputPlaceholder("输入")) },
					}}, opts...)
				})
				if c.wantMark != "" {
					if r, ok := tt.Find(c.wantMark); !ok || r.W <= 0 || r.H <= 0 {
						t.Fatalf("后调用者生效应显示 %q: ok=%v rect=%+v texts=%q", c.wantMark, ok, r, tt.Texts())
					}
				}
				if c.noMark != "" && tt.HasText(c.noMark) {
					t.Fatalf("后调用者生效后不应显示 %q: texts=%q", c.noMark, tt.Texts())
				}
				if c.wantMark == "" && (tt.HasText("(必填)") || tt.HasText("(选填)")) {
					t.Fatalf("None/asterisk 态不应显示文字标记: texts=%q", tt.Texts())
				}
				star, starOK := tt.Find("*")
				if c.wantStar {
					if !starOK {
						t.Fatal("后置非法 kind 应回落 asterisk 并显示红星")
					}
				} else if starOK {
					t.Fatalf("不应显示星号: star=%+v", star)
				}
			})
		}
	})
}

// TestUIUXFormRequiredMarkFeedbackPriority：Invalid/InvalidSignal 的文案优先级、
// Errors/Warnings 列表、Disabled 状态与字段名/描述不被 requiredMark 改变；文字
// 标记在这些态下仍显示一次且仍在 Help 前。
func TestUIUXFormRequiredMarkFeedbackPriority(t *testing.T) {
	t.Run("static-invalid-with-help-and-labelhelp", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "邮箱", Required: true, Invalid: true, InvalidText: "邮箱格式错误", Help: "请输入邮箱",
				LabelHelp: "邮箱说明",
				Child:     func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
		})
		formRulesCheckField(t, tt, "邮箱", true, "邮箱格式错误")
		if formRulesCountText(tt, "邮箱格式错误") != 1 {
			t.Fatalf("Invalid 错误文案应显示一次: texts=%q", tt.Texts())
		}
		if tt.HasText("请输入邮箱") {
			t.Fatalf("Invalid 时不应回落到 Help: texts=%q", tt.Texts())
		}
		mark := formFeedbackMustFind(t, tt, "(必填)")
		if formFeedbackCountText(tt, "(必填)") != 1 {
			t.Fatalf("Invalid 态文字标记应仍显示一次: texts=%q", tt.Texts())
		}
		help := formFeedbackButton(t, tt, "邮箱 字段帮助")
		if formLabelContentRight(mark) > help.Bounds.X+0.8 {
			t.Fatalf("Invalid 态下文字标记仍应在 Help 前: mark=%+v help=%+v", mark, help.Bounds)
		}
		if strings.Contains(formRulesField(t, tt, "邮箱").Description, "(必填)") {
			t.Fatal("文字标记不应进入字段 Description")
		}
		for _, ai := range tt.AccessAll() {
			if strings.Contains(ai.Name, "(必填)") {
				t.Fatalf("文字标记不应进入读屏树: %+v", ai)
			}
		}
	})

	t.Run("invalid-signal-toggle", func(t *testing.T) {
		ext := ui.NewSignal(false)
		tt := newFormFeedbackTester(t, 390, 240, func() {
			Form([]FormItemConfig{{
				Label: "手机号", Required: false, InvalidSignal: ext,
				InvalidText: "手机号格式错误", Help: "请输入手机号",
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("手机号输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextOptional))
		})
		formRulesCheckField(t, tt, "手机号", false, "请输入手机号")
		if formRulesCountText(tt, "(选填)") != 1 {
			t.Fatalf("初始应显示一次 (选填): texts=%q", tt.Texts())
		}
		ext.Set(true)
		tt.Frame()
		tt.Frame()
		formRulesCheckField(t, tt, "手机号", true, "手机号格式错误")
		if formRulesCountText(tt, "(选填)") != 1 || !tt.HasText("手机号格式错误") {
			t.Fatalf("InvalidSignal=true 时标记与错误应同时显示: texts=%q", tt.Texts())
		}
		ext.Set(false)
		tt.Frame()
		tt.Frame()
		formRulesCheckField(t, tt, "手机号", false, "请输入手机号")
		if formRulesCountText(tt, "(选填)") != 1 || tt.HasText("手机号格式错误") {
			t.Fatalf("恢复后应保留标记并隐藏错误: texts=%q", tt.Texts())
		}
	})

	t.Run("has-feedback-errors-warnings", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 280, func() {
			Form([]FormItemConfig{{
				Label: "用户名", Required: true, Help: "请输入用户名",
				HasFeedback: true, Errors: []string{"错误一"}, Warnings: []string{"警告一"},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("用户名输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
		})
		formRulesCheckField(t, tt, "用户名", false, "请输入用户名\n错误一\n警告一")
		for _, text := range []string{"(必填)", "请输入用户名", "错误一", "警告一"} {
			if formRulesCountText(tt, text) != 1 {
				t.Fatalf("%q 应显示一次: texts=%q", text, tt.Texts())
			}
		}
		if strings.Contains(formRulesField(t, tt, "用户名").Description, "(必填)") {
			t.Fatal("文字标记不应进入字段 Description")
		}
	})

	t.Run("disabled-field-keeps-mark", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 220, func() {
			Form([]FormItemConfig{{
				Label: "禁用字段", Required: true, Help: "禁用帮助",
				Child: func() { Input(ui.NewSignal(""), InputDisabled(true), InputPlaceholder("禁用输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
		})
		field := formFeedbackField(t, tt, "禁用字段")
		if field.Name != "禁用字段" || !field.Disabled || field.Invalid || field.Description != "禁用帮助" {
			t.Fatalf("Disabled 字段读屏态异常: %+v", field)
		}
		if formRulesCountText(tt, "(必填)") != 1 {
			t.Fatalf("Disabled 字段应保留文字标记: texts=%q", tt.Texts())
		}
	})
}

// TestUIUXFormRequiredMarkRulesAndSubmitIndependent：Required 只改标记，不决定
// 校验。Required=true 且无 Rules 的表单直接成功提交（不调失败回调）；Rules
// 失败/成功完全由 FormRule 决定，即使 Required=false（text-required 无标记）
// 或 Required=true（text-optional 无标记）也会按 Rules 失败/清错。
func TestUIUXFormRequiredMarkRulesAndSubmitIndependent(t *testing.T) {
	t.Run("required-true-without-rules-direct-submit", func(t *testing.T) {
		sig := ui.NewSignal("")
		submits, failed, validated := 0, 0, 0
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "标记必填", Required: true, Help: "标记帮助",
				Child: func() { Input(sig, InputPlaceholder("标记输入")) },
			}},
				FormRequiredMarkStyle(FormRequiredMarkTextRequired),
				FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
				FormOnSubmit(func() { submits++ }),
				FormOnFinishFailed(func() { failed++ }),
				FormOnValidateFailed(func([]string) { validated++ }),
			)
		})
		if formRulesCountText(tt, "(必填)") != 1 {
			t.Fatalf("Required=true 应显示 (必填): texts=%q", tt.Texts())
		}
		if _, ok := tt.Find("*"); ok {
			t.Fatal("text-required 不应显示星号")
		}
		formRulesCheckField(t, tt, "标记必填", false, "标记帮助")
		formRulesClick(t, tt, "提交")
		tt.Frame()
		tt.Frame()
		if submits != 1 || failed != 0 || validated != 0 {
			t.Fatalf("Required=true 但无 Rules 应直接成功提交: submits=%d failed=%d validated=%d", submits, failed, validated)
		}
		formRulesCheckField(t, tt, "标记必填", false, "标记帮助")
		if formRulesCountText(tt, "(必填)") != 1 || tt.HasText("标记必填") == false {
			t.Fatalf("提交后标记/Help 应保持: texts=%q", tt.Texts())
		}
	})

	cases := []struct {
		name     string
		kind     FormRequiredMarkKind
		required bool
		absent   string
	}{
		{"text-required/required=false-no-mark", FormRequiredMarkTextRequired, false, "(必填)"},
		{"text-optional/required=true-no-mark", FormRequiredMarkTextOptional, true, "(选填)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sig := ui.NewSignal("")
			submits, failed, validated := 0, 0, 0
			var msgs []string
			tt := newFormFeedbackTester(t, 390, 280, func() {
				Form([]FormItemConfig{{
					Label: "规则字段", Required: c.required, Help: "规则帮助",
					Rules: []FormRule{{Required: true, Message: "规则必填"}},
					Value: sig.Get,
					Child: func() { Input(sig, InputPlaceholder("规则输入")) },
				}},
					FormRequiredMarkStyle(c.kind),
					FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
					FormOnSubmit(func() { submits++ }),
					FormOnFinishFailed(func() { failed++ }),
					FormOnValidateFailed(func(errs []string) {
						validated++
						msgs = append([]string(nil), errs...)
					}),
				)
			})
			if tt.HasText("(必填)") || tt.HasText("(选填)") {
				t.Fatalf("Required=%v 的 %v 态不应显示文字标记: texts=%q", c.required, c.kind, tt.Texts())
			}
			if _, ok := tt.Find("*"); ok {
				t.Fatal("text-* 态不应显示星号")
			}
			formRulesCheckField(t, tt, "规则字段", false, "规则帮助")

			// 空值提交：仅 Rules.Required 生效，字段无标记但失败。
			formRulesClick(t, tt, "提交")
			tt.Frame()
			tt.Frame()
			if submits != 0 || failed != 1 || validated != 1 || len(msgs) != 1 || msgs[0] != "规则必填" {
				t.Fatalf("Rules 失败回调异常: submits=%d failed=%d validated=%d msgs=%v", submits, failed, validated, msgs)
			}
			formRulesCheckField(t, tt, "规则字段", true, "规则必填")
			if formRulesCountText(tt, "规则必填") < 1 {
				t.Fatalf("规则错误应显示: texts=%q", tt.Texts())
			}
			if tt.HasText("(必填)") || tt.HasText("(选填)") {
				t.Fatalf("Rules.Required 不应自动显示文字标记: texts=%q", tt.Texts())
			}

			// 填值后 Rules 通过：清错、恢复 Help、提交成功；标记仍不出现。
			sig.Set("ok")
			tt.Frame()
			formRulesClick(t, tt, "提交")
			tt.Frame()
			tt.Frame()
			if submits != 1 || failed != 1 || validated != 1 {
				t.Fatalf("Rules 通过回调异常: submits=%d failed=%d validated=%d", submits, failed, validated)
			}
			formRulesCheckField(t, tt, "规则字段", false, "规则帮助")
			if tt.HasText("(必填)") || tt.HasText("(选填)") || tt.HasText("规则必填") {
				t.Fatalf("Rules 通过后应清错误且不产生标记: texts=%q", tt.Texts())
			}
		})
	}
}

// TestUIUXFormRequiredMarkDynamicRebuild：ui.DynamicOn 重建 Form 时按本次
// FormRequiredMarkStyle 重新渲染标记（TextRequired→TextOptional）、旧标记
// 不残留、字段读屏名仍为 Label；不是全局状态。
func TestUIUXFormRequiredMarkDynamicRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	const label = "动态标记"
	tt := newFormFeedbackTester(t, 390, 260, func() {
		ui.DynamicOn(stage.Get, func(v int) {
			kind, required := FormRequiredMarkTextRequired, true
			if v > 0 {
				kind, required = FormRequiredMarkTextOptional, false
			}
			Form([]FormItemConfig{{
				Label: label, Required: required,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("动态输入")) },
			}}, FormRequiredMarkStyle(kind))
		})
	})
	if formRulesCountText(tt, "(必填)") != 1 || formFeedbackCountText(tt, "(选填)") != 0 {
		t.Fatalf("首次构建应显示 (必填): texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("*"); ok {
		t.Fatal("TextRequired 不应有星号")
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("首次字段 Name=%q, want %q", field.Name, label)
	}

	stage.Set(1)
	tt.Frame()
	tt.Frame()
	if formRulesCountText(tt, "(选填)") != 1 || tt.HasText("(必填)") {
		t.Fatalf("重建后应显示 (选填) 且旧标记消失: texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("*"); ok {
		t.Fatal("TextOptional 不应有星号")
	}
	field := formFeedbackField(t, tt, label)
	if field.Name != label || field.Description != "" {
		t.Fatalf("重建后字段读屏态异常: %+v", field)
	}
	for _, ai := range tt.AccessAll() {
		if strings.Contains(ai.Name, "(必填)") || strings.Contains(ai.Name, "(选填)") {
			t.Fatalf("重建后文字标记不应进入读屏树: %+v", ai)
		}
	}
}

// TestUIUXFormRequiredMarkThemeRebuildWeakColor：亮/暗主题重建 Form 后文字
// 标记继续显示，颜色随 MobileToken 的 Weak 色切换（亮 #999 / 暗 #808080）；
// 字段读屏名不受污染，标记不进入读屏树。
func TestUIUXFormRequiredMarkThemeRebuildWeakColor(t *testing.T) {
	rev := ui.NewSignal(0)
	const label = "主题标记"
	const markText = "(必填)"
	tt := newFormFeedbackTester(t, 390, 260, func() {
		ui.DynamicOn(rev.Get, func(v int) {
			if v == 0 {
				Apply(Light())
			} else {
				Apply(Dark())
			}
			Form([]FormItemConfig{{
				Label: label, Required: true,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("主题输入")) },
			}}, FormRequiredMarkStyle(FormRequiredMarkTextRequired))
		})
	})
	lightMark := formFeedbackMustFind(t, tt, markText)
	formRequiredMarkAssertWeak(t, tt.Image(), lightMark)
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("亮色字段 Name=%q, want %q", field.Name, label)
	}

	rev.Set(1)
	tt.Frame()
	tt.Frame()
	darkMark := formFeedbackMustFind(t, tt, markText)
	if formLabelContentCountNearColor(tt.Image(), darkMark, Dark().Weak, 12) == 0 {
		t.Fatalf("暗色主题下文字标记应使用 Dark().Weak: mark=%+v", darkMark)
	}
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("暗色字段 Name=%q, want %q", field.Name, label)
	}
	for _, ai := range tt.AccessAll() {
		if strings.Contains(ai.Name, markText) {
			t.Fatalf("暗色主题下文字标记不应进入读屏树: %+v", ai)
		}
	}

	rev.Set(0)
	tt.Frame()
	tt.Frame()
	relightMark := formFeedbackMustFind(t, tt, markText)
	formRequiredMarkAssertWeak(t, tt.Image(), relightMark)
	if field := formFeedbackField(t, tt, label); field.Name != label {
		t.Fatalf("切回亮色字段 Name=%q, want %q", field.Name, label)
	}
}

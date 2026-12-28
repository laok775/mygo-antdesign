package antmobile

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form 反馈与帮助第一包（Errors / Warnings / HasFeedback / LabelHelp /
// HelpIcon）的 UI/UX 测试。除非特别说明，均在 Light、390 宽（或子测指定宽度）
// 下渲染；旧字段路径应与 uiux_form_extras_test.go 中改动前镜像逐像素一致。
// 语义约定（与 form.go godoc 一致）：
//   - HasFeedback=false（默认）：忽略 Errors / Warnings，单条描述保持旧逻辑；
//   - HasFeedback=true：单条描述（外部 Invalid/InvalidSignal → InvalidText，否则
//     规则错误，否则 Help）不变，随后追加 Errors（Danger）与 Warnings（Warning）；
//     空串与和单条完全相同的条目跳过（单条优先），列表不参与校验/Invalid；
//   - LabelHelp 非空：label 文本后出现独立可聚焦帮助 RoleButton 与深色 Popover
//     （默认 top、点击外部/Esc/再次点击关闭），LabelHelp 为空时无图标/无 Tab 停靠点。

func newFormFeedbackTester(t *testing.T, w, h float32, build func()) *ui.Tester {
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

func formFeedbackMustFind(t *testing.T, tt *ui.Tester, text string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("找不到元素 %q: texts=%q", text, tt.Texts())
	}
	return r
}

func formFeedbackNear(t *testing.T, got, want, eps float32, what string) {
	t.Helper()
	if float32(math.Abs(float64(got-want))) > eps {
		t.Fatalf("%s: got=%.3f want=%.3f (±%.2f)", what, got, want, eps)
	}
}

func formFeedbackSameImage(t *testing.T, got, want *ui.Tester, what string) {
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

func formFeedbackCountText(tt *ui.Tester, text string) int {
	n := 0
	for _, got := range tt.Texts() {
		if got == text {
			n++
		}
	}
	return n
}

// formFeedbackCountAccessName 统计读屏树中 Name 精确等于 name 的节点数
// （用于确认列表/单条只暴露一次、旧字段不泄露）。
func formFeedbackCountAccessName(tt *ui.Tester, name string) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Name == name {
			n++
		}
	}
	return n
}

func formFeedbackColorCount(img *image.RGBA, r ui.Rect, c s.Color) int {
	x0, y0 := int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y)))
	x1, y1 := int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))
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
			if p.R == c.R && p.G == c.G && p.B == c.B {
				n++
			}
		}
	}
	return n
}

func formFeedbackField(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, name)
	if !ok {
		t.Fatalf("读屏树找不到输入框 %q: %+v", name, tt.AccessAll())
	}
	return info
}

func formFeedbackButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("读屏树找不到按钮 %q: %+v", name, tt.AccessAll())
	}
	return info
}

// formFeedbackIsDark 报告像素是否为深色 Popover 底（mode=dark 的黑色 75% 叠
// 在浅色底上约 64 灰）附近的灰色；用于验证气泡底色而非断言精确的取整值。
func formFeedbackIsDark(p color.RGBA) bool {
	r, g, b, _ := p.RGBA()
	r8, g8, b8 := int(r>>8), int(g>>8), int(b>>8)
	if r8 < 35 || r8 > 105 {
		return false
	}
	dr := r8 - g8
	if dr < 0 {
		dr = -dr
	}
	dg := g8 - b8
	if dg < 0 {
		dg = -dg
	}
	return dr <= 4 && dg <= 4
}

// formFeedbackCheckDarkBackdrop 在气泡文本的上/左/右内边距内取样，确认深色
// 底存在（底为 overlayBlack(0.75) 叠主题底，非白色/透明），并确认文本在窗口内。
func formFeedbackCheckDarkBackdrop(t *testing.T, tt *ui.Tester, textRect ui.Rect) {
	t.Helper()
	img := tt.Image()
	b := img.Bounds()
	points := [][2]int{
		{int(textRect.X + textRect.W/2), int(textRect.Y - 3)},              // 文本上方：面板上内边距 8px 内
		{int(textRect.X - 5), int(textRect.Y + textRect.H/2)},              // 文本左侧：面板左内边距 12px 内
		{int(textRect.X + textRect.W + 5), int(textRect.Y + textRect.H/2)}, // 文本右侧
	}
	for _, p := range points {
		if p[0] < 0 || p[1] < 0 || p[0] >= b.Dx() || p[1] >= b.Dy() {
			t.Fatalf("气泡内边距取样点 %v 越出窗口 %v（text=%+v）", p, b, textRect)
		}
		px := img.RGBAAt(p[0], p[1])
		if !formFeedbackIsDark(px) {
			t.Fatalf("气泡 %v 处应为深色底（黑 75%% 叠底），实际 %v（text=%+v）", p, px, textRect)
		}
	}
}

func formFeedbackDescriptionEqual(t *testing.T, tt *ui.Tester, name, want string, invalid bool, what string) {
	t.Helper()
	info := formFeedbackField(t, tt, name)
	if info.Description != want {
		t.Fatalf("%s: 字段 %q Description=%q, want %q", what, name, info.Description, want)
	}
	if info.Invalid != invalid {
		t.Fatalf("%s: 字段 %q Invalid=%v, want %v", what, name, info.Invalid, invalid)
	}
}

// formFeedbackAssertWeakIcon 验证帮助图标为 Weak 色：1em 细线 SVG 在 1x 下
// 只有抗锯齿像素（不会出现精确 #999），但所有非白像素应为灰度（Weak 153 与
// 白底的混合），且最暗像素接近 Weak（157 左右）而不是 TextSecondary(102) 或
// Light(204)。
func formFeedbackAssertWeakIcon(t *testing.T, img *image.RGBA, r ui.Rect) {
	t.Helper()
	minLuma, nonWhite := 255, 0
	b := img.Bounds()
	for y := int(math.Floor(float64(r.Y))); y < int(math.Ceil(float64(r.Y+r.H))); y++ {
		for x := int(math.Floor(float64(r.X))); x < int(math.Ceil(float64(r.X+r.W))); x++ {
			if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
				continue
			}
			p := img.RGBAAt(x, y)
			if p.R == 255 && p.G == 255 && p.B == 255 {
				continue
			}
			nonWhite++
			dr, dg := int(p.R)-int(p.G), int(p.G)-int(p.B)
			if dr < 0 {
				dr = -dr
			}
			if dg < 0 {
				dg = -dg
			}
			if dr > 2 || dg > 2 {
				t.Fatalf("帮助图标应为灰度 Weak 色，%v 处得到 %v", [2]int{x, y}, p)
			}
			if luma := (int(p.R) + int(p.G) + int(p.B)) / 3; luma < minLuma {
				minLuma = luma
			}
		}
	}
	if nonWhite == 0 {
		t.Fatalf("帮助图标区域 %+v 没有绘制任何像素", r)
	}
	if minLuma < 150 || minLuma > 175 {
		t.Fatalf("帮助图标最暗像素灰度=%d，应接近 Weak(153) 抗锯齿（TextSecondary≈102 / Light≈204）", minLuma)
	}
}

// TestFormFeedbackLegacyBaselineUnchanged：不传新字段（以及传了但等价于旧
// 行为的组合）必须与改动前 Form 镜像逐像素一致；新字段不泄露进旧画面。
func TestFormFeedbackLegacyBaselineUnchanged(t *testing.T) {
	baseItems := func() []FormItemConfig {
		return []FormItemConfig{
			{Label: "姓名", Required: true, Help: "请输入真实姓名", Child: func() {
				Input(ui.NewSignal(""), InputPlaceholder("请输入姓名"))
			}},
			{Label: "手机号", Invalid: true, InvalidText: "手机号格式不正确", Help: "请输入手机号", Child: func() {
				Input(ui.NewSignal("138"), InputPlaceholder("请输入手机号"))
			}},
		}
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v/legacy-fields", vertical), func(t *testing.T) {
			got := newFormFeedbackTester(t, 390, 360, func() {
				Form(baseItems(), FormVertical(vertical))
			})
			want := newFormFeedbackTester(t, 390, 360, func() {
				formExtrasLegacyForm(baseItems(), FormVertical(vertical))
			})
			formFeedbackSameImage(t, got, want, "旧字段默认路径应与改动前镜像逐像素一致")
		})
	}

	itemsWithLists := func() []FormItemConfig {
		items := baseItems()
		items[0].Errors = []string{"列表错误一", "列表错误二"}
		items[0].Warnings = []string{"列表警告一"}
		items[1].Errors = []string{"列表错误三"}
		items[1].Warnings = []string{"列表警告二"}
		return items
	}
	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("vertical=%v/has-feedback-false-ignores-lists", vertical), func(t *testing.T) {
			got := newFormFeedbackTester(t, 390, 360, func() {
				Form(itemsWithLists(), FormVertical(vertical))
			})
			want := newFormFeedbackTester(t, 390, 360, func() {
				formExtrasLegacyForm(itemsWithLists(), FormVertical(vertical))
			})
			formFeedbackSameImage(t, got, want, "HasFeedback=false 时 Errors/Warnings 必须完全不起作用（像素同旧版）")
			for _, text := range []string{"列表错误一", "列表错误二", "列表警告一", "列表错误三", "列表警告二"} {
				if got.HasText(text) {
					t.Fatalf("HasFeedback=false 不应显示 %q", text)
				}
				if n := formFeedbackCountAccessName(got, text); n != 0 {
					t.Fatalf("HasFeedback=false 不应把 %q 暴露给读屏（%d 个）", text, n)
				}
			}
		})
	}

	t.Run("has-feedback-true-empty-lists-keeps-old-pixels", func(t *testing.T) {
		items := baseItems()
		items[0].HasFeedback = true
		items[0].Errors = []string{"", ""}
		items[0].Warnings = []string{""}
		got := newFormFeedbackTester(t, 390, 360, func() { Form(items) })
		want := newFormFeedbackTester(t, 390, 360, func() { formExtrasLegacyForm(items) })
		formFeedbackSameImage(t, got, want, "HasFeedback=true 但列表为空/空串时应回落到旧单条路径，像素不变")
	})

	t.Run("help-icon-without-label-help-is-ignored", func(t *testing.T) {
		items := baseItems()
		items[0].HelpIcon = IconExclamationCircleOutline
		items[0].LabelHelp = ""
		got := newFormFeedbackTester(t, 390, 360, func() { Form(items) })
		want := newFormFeedbackTester(t, 390, 360, func() { formExtrasLegacyForm(items) })
		formFeedbackSameImage(t, got, want, "LabelHelp 为空时 HelpIcon 必须被忽略（像素同旧版）")
		for _, a := range got.AccessAll() {
			if a.Role == ui.RoleButton {
				t.Fatalf("LabelHelp 为空不应新增帮助图标按钮: %+v", a)
			}
		}
	})
}

// TestFormFeedbackErrorsAndWarningsRenderAndRead：HasFeedback=true 时多条
// Errors（Danger）与 Warnings（Warning）按序渲染在原单条描述之后、与 Child
// 左对齐、行高/字号与旧错误/帮助文案一致、每项上边距 4px；每行同时暴露为
// 独立静态文本节点并汇总进控件 Description 供读屏读取；单独反馈列表不把
// 控件标为 Invalid。
func TestFormFeedbackErrorsAndWarningsRenderAndRead(t *testing.T) {
	tt := newFormFeedbackTester(t, 390, 320, func() {
		Form([]FormItemConfig{
			{
				Label: "账号", HasFeedback: true,
				Errors:   []string{"错误一", "", "错误二"},
				Warnings: []string{"警告一", "警告二"},
				Child:    func() { Input(ui.NewSignal(""), InputPlaceholder("账号输入")) },
			},
			{
				Label: "昵称", Help: "请输入昵称", HasFeedback: true,
				Errors:   []string{"昵称错误"},
				Warnings: []string{"昵称警告"},
				Child:    func() { Input(ui.NewSignal(""), InputPlaceholder("昵称输入")) },
			},
		})
	})
	tok := Light()
	img := tt.Image()

	// 第一项：仅反馈列表（无单条）。空串条目忽略，Errors 全部在 Warnings 之前。
	for _, text := range []string{"错误一", "错误二", "警告一", "警告二"} {
		if n := formFeedbackCountText(tt, text); n != 1 {
			t.Fatalf("反馈文案 %q 应显示一次，实际 %d 次（texts=%q）", text, n, tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleText, text); !ok {
			t.Fatalf("反馈文案 %q 应作为静态文本暴露给读屏", text)
		}
	}
	acc := formFeedbackField(t, tt, "账号")
	if acc.Invalid {
		t.Fatal("仅 HasFeedback 的 Errors/Warnings 不应把控件标为 Invalid（不参与校验）")
	}
	if acc.Description != "错误一\n错误二\n警告一\n警告二" {
		t.Fatalf("账号 Description=%q, want 逐行错误/警告", acc.Description)
	}
	e1 := formFeedbackMustFind(t, tt, "错误一")
	e2 := formFeedbackMustFind(t, tt, "错误二")
	w1 := formFeedbackMustFind(t, tt, "警告一")
	w2 := formFeedbackMustFind(t, tt, "警告二")
	// 位置：Child 下方、与 Child 左对齐；顺序 Errors → Warnings；字号 13px 行高 1.5 = 19.5。
	if e1.Y < acc.Bounds.Y+acc.Bounds.H {
		t.Fatalf("错误一应在输入框下方: err=%+v input=%+v", e1, acc.Bounds)
	}
	formFeedbackNear(t, e1.Y, acc.Bounds.Y+acc.Bounds.H+4, 0.6, "首个反馈行与 Child 间距 4px")
	for _, r := range []ui.Rect{e2, w1, w2} {
		formFeedbackNear(t, r.X, acc.Bounds.X, 0.6, "反馈行与 Child 左对齐")
	}
	if !(e1.Y < e2.Y && e2.Y < w1.Y && w1.Y < w2.Y) {
		t.Fatalf("反馈行顺序应为 错误一<错误二<警告一<警告二: %+v %+v %+v %+v", e1, e2, w1, w2)
	}
	formFeedbackNear(t, e2.Y, e1.Y+e1.H+4, 0.7, "相邻反馈行间距 4px（每行上边距 4px）")
	formFeedbackNear(t, w1.Y, e2.Y+e2.H+4, 0.7, "Errors→Warnings 间距 4px")
	formFeedbackNear(t, w2.Y, w1.Y+w1.H+4, 0.7, "相邻 Warnings 间距 4px")
	for _, r := range []ui.Rect{e1, e2, w1, w2} {
		formFeedbackNear(t, r.H, 19.5, 0.7, "反馈行字号 13px × 行高 1.5")
	}
	// 颜色：Errors 全部 Danger、无 Warning 色；Warnings 全部 Warning、无 Danger 色。
	for _, r := range []ui.Rect{e1, e2} {
		if formFeedbackColorCount(img, r, tok.Danger) == 0 {
			t.Fatalf("Errors 行 %+v 应为 Danger 色", r)
		}
		if n := formFeedbackColorCount(img, r, tok.Warning); n != 0 {
			t.Fatalf("Errors 行 %+v 不应含 Warning 色像素（%d）", r, n)
		}
	}
	for _, r := range []ui.Rect{w1, w2} {
		if formFeedbackColorCount(img, r, tok.Warning) == 0 {
			t.Fatalf("Warnings 行 %+v 应为 Warning 色", r)
		}
		if n := formFeedbackColorCount(img, r, tok.Danger); n != 0 {
			t.Fatalf("Warnings 行 %+v 不应含 Danger 色像素（%d）", r, n)
		}
	}

	// 第二项：单条 Help（弱色）在列表之前，Errors 再 Warnings；间距/对齐一致。
	helpR := formFeedbackMustFind(t, tt, "请输入昵称")
	ne := formFeedbackMustFind(t, tt, "昵称错误")
	nw := formFeedbackMustFind(t, tt, "昵称警告")
	info := formFeedbackField(t, tt, "昵称")
	if info.Description != "请输入昵称\n昵称错误\n昵称警告" {
		t.Fatalf("昵称 Description=%q, want 单条 Help 后追加列表", info.Description)
	}
	if info.Invalid {
		t.Fatal("仅 Help + 反馈列表不应标 Invalid")
	}
	if !(helpR.Y < ne.Y && ne.Y < nw.Y) {
		t.Fatalf("单条 Help 应在 Errors/Warnings 之前: help=%+v error=%+v warning=%+v", helpR, ne, nw)
	}
	formFeedbackNear(t, ne.Y, helpR.Y+helpR.H+4, 0.7, "Help→Errors 间距 4px")
	formFeedbackNear(t, nw.Y, ne.Y+ne.H+4, 0.7, "Errors→Warnings 间距 4px")
	formFeedbackNear(t, helpR.X, ne.X, 0.6, "Help/Errors 左对齐")
	if formFeedbackColorCount(img, helpR, tok.Weak) == 0 {
		t.Fatal("单条 Help 应保持 Weak 色")
	}
	if n := formFeedbackColorCount(img, helpR, tok.Danger); n != 0 {
		t.Fatalf("单条 Help 不应含 Danger 像素（%d）", n)
	}
}

// TestFormFeedbackSingleDescriptionPriorityAndDedupe：HasFeedback=true 时原
// 单条描述优先级不变（外部 Invalid → InvalidText，否则规则错误，否则 Help），
// 列表追加其后；与单条相同的文案只显示一次（单条优先，颜色跟单条）；外部
// Invalid 为真且 InvalidText 为空时仍不回落 Help（旧行为），列表照常追加。
func TestFormFeedbackSingleDescriptionPriorityAndDedupe(t *testing.T) {
	t.Run("invalid-text-wins-over-help-and-lists-dedupe", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Invalid: true, InvalidText: "外部错误", Help: "帮助文案",
				HasFeedback: true,
				Errors:      []string{"外部错误", "列表错误"},
				Warnings:    []string{"警告一"},
				Child:       func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
			}})
		})
		tok := Light()
		img := tt.Image()
		for _, text := range []string{"外部错误", "列表错误", "警告一"} {
			if n := formFeedbackCountText(tt, text); n != 1 {
				t.Fatalf("%q 应只显示一次，实际 %d 次（texts=%q）", text, n, tt.Texts())
			}
		}
		if n := formFeedbackCountAccessName(tt, "外部错误"); n != 1 {
			t.Fatalf("与单条重复的 Errors 条目不应额外暴露给读屏：%d", n)
		}
		if tt.HasText("帮助文案") {
			t.Fatal("外部 Invalid 为真时不应回落到 Help")
		}
		extR := formFeedbackMustFind(t, tt, "外部错误")
		listR := formFeedbackMustFind(t, tt, "列表错误")
		warnR := formFeedbackMustFind(t, tt, "警告一")
		if !(extR.Y < listR.Y && listR.Y < warnR.Y) {
			t.Fatalf("顺序应为单条外部错误→Errors→Warnings: %+v %+v %+v", extR, listR, warnR)
		}
		if formFeedbackColorCount(img, extR, tok.Danger) == 0 {
			t.Fatal("单条 InvalidText 应为 Danger")
		}
		if formFeedbackColorCount(img, listR, tok.Danger) == 0 {
			t.Fatal("追加的 Errors 行应为 Danger")
		}
		if formFeedbackColorCount(img, warnR, tok.Warning) == 0 {
			t.Fatal("追加的 Warnings 行应为 Warning")
		}
		formFeedbackDescriptionEqual(t, tt, "姓名", "外部错误\n列表错误\n警告一", true, "外部 Invalid 优先")
	})

	t.Run("single-help-dedupe-keeps-single-style", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Help: "帮助文案", HasFeedback: true,
				Errors:   []string{"帮助文案", "其他错误"},
				Warnings: []string{"其他警告"},
				Child:    func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
			}})
		})
		tok := Light()
		img := tt.Image()
		if n := formFeedbackCountText(tt, "帮助文案"); n != 1 {
			t.Fatalf("与单条 Help 相同的 Errors 条目不应重复显示：%d 次", n)
		}
		if n := formFeedbackCountAccessName(tt, "帮助文案"); n != 1 {
			t.Fatalf("与单条 Help 相同的 Errors 条目不应重复暴露给读屏：%d", n)
		}
		helpR := formFeedbackMustFind(t, tt, "帮助文案")
		errR := formFeedbackMustFind(t, tt, "其他错误")
		warnR := formFeedbackMustFind(t, tt, "其他警告")
		if !(helpR.Y < errR.Y && errR.Y < warnR.Y) {
			t.Fatalf("顺序应为 Help 单条→Errors→Warnings: %+v %+v %+v", helpR, errR, warnR)
		}
		if formFeedbackColorCount(img, helpR, tok.Weak) == 0 {
			t.Fatal("被去重的单条 Help 应保持 Weak 色（单条优先）")
		}
		if n := formFeedbackColorCount(img, helpR, tok.Danger); n != 0 {
			t.Fatalf("被去重的单条 Help 不应变成 Danger 色（%d 像素）", n)
		}
		formFeedbackDescriptionEqual(t, tt, "姓名", "帮助文案\n其他错误\n其他警告", false, "Help 优先且列表追加")
	})

	t.Run("invalid-with-empty-invalid-text-does-not-fall-back-to-help", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Invalid: true, InvalidText: "", Help: "帮助文案",
				HasFeedback: true,
				Errors:      []string{"错误A"},
				Warnings:    []string{"警告A"},
				Child:       func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
			}})
		})
		if tt.HasText("帮助文案") {
			t.Fatal("Invalid 为真且 InvalidText 为空时不应回落到 Help（保持旧行为）")
		}
		for _, text := range []string{"错误A", "警告A"} {
			if n := formFeedbackCountText(tt, text); n != 1 {
				t.Fatalf("%q 应显示一次，实际 %d 次", text, n)
			}
		}
		info := formFeedbackField(t, tt, "姓名")
		if info.Description != "错误A\n警告A" || !info.Invalid {
			t.Fatalf("Description=%q Invalid=%v, want 错误A\\n警告A / true", info.Description, info.Invalid)
		}
		errR := formFeedbackMustFind(t, tt, "错误A")
		formFeedbackNear(t, errR.Y, info.Bounds.Y+info.Bounds.H+4, 0.6, "无单条时首个 Errors 行仍紧贴 Child 下方 4px")
	})

	t.Run("has-feedback-false-shows-only-old-single", func(t *testing.T) {
		tt := newFormFeedbackTester(t, 390, 260, func() {
			Form([]FormItemConfig{{
				Label: "姓名", Invalid: true, InvalidText: "外部错误", Help: "帮助文案",
				HasFeedback: false,
				Errors:      []string{"列表错误"},
				Warnings:    []string{"列表警告"},
				Child:       func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
			}})
		})
		if !tt.HasText("外部错误") || tt.HasText("帮助文案") || tt.HasText("列表错误") || tt.HasText("列表警告") {
			t.Fatalf("HasFeedback=false 应只显示旧单条外部错误: texts=%q", tt.Texts())
		}
		formFeedbackDescriptionEqual(t, tt, "姓名", "外部错误", true, "HasFeedback=false 旧逻辑")
	})
}

// TestFormFeedbackHasFeedbackFalseIgnoresLists：HasFeedback=false（默认）时
// 无论静态 Invalid、动态 InvalidSignal 还是 Help，Errors/Warnings 都不渲染、
// 不进入 Description，也不产生读屏节点。
func TestFormFeedbackHasFeedbackFalseIgnoresLists(t *testing.T) {
	ext := ui.NewSignal(false)
	tt := newFormFeedbackTester(t, 390, 300, func() {
		Form([]FormItemConfig{
			{Label: "甲", Help: "甲帮助", Errors: []string{"甲错误"}, Warnings: []string{"甲警告"},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("甲输入")) }},
			{Label: "乙", Invalid: true, InvalidText: "乙无效", Errors: []string{"乙错误"}, Warnings: []string{"乙警告"},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("乙输入")) }},
			{Label: "丙", InvalidSignal: ext, InvalidText: "丙无效", Help: "丙帮助",
				Errors: []string{"丙错误"}, Warnings: []string{"丙警告"},
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("丙输入")) }},
		})
	})
	checkNone := func(what string) {
		t.Helper()
		for _, text := range []string{"甲错误", "甲警告", "乙错误", "乙警告", "丙错误", "丙警告"} {
			if tt.HasText(text) {
				t.Fatalf("%s: HasFeedback=false 不应显示 %q", what, text)
			}
			if n := formFeedbackCountAccessName(tt, text); n != 0 {
				t.Fatalf("%s: HasFeedback=false 不应把 %q 暴露给读屏", what, text)
			}
		}
	}
	checkNone("初始")
	formFeedbackDescriptionEqual(t, tt, "甲", "甲帮助", false, "甲")
	formFeedbackDescriptionEqual(t, tt, "乙", "乙无效", true, "乙")
	formFeedbackDescriptionEqual(t, tt, "丙", "丙帮助", false, "丙初始")

	ext.Set(true)
	tt.Frame()
	tt.Frame()
	checkNone("InvalidSignal=true")
	formFeedbackDescriptionEqual(t, tt, "丙", "丙无效", true, "丙 InvalidSignal=true")

	ext.Set(false)
	tt.Frame()
	tt.Frame()
	checkNone("InvalidSignal=false")
	formFeedbackDescriptionEqual(t, tt, "丙", "丙帮助", false, "丙 InvalidSignal=false")
}

// TestFormFeedbackDynamicInvalidSignalKeepsLists：InvalidSignal 切换时单条
// 描述与 Errors/Warnings 列表一起重算且稳定：列表不丢不重、去重随单条文案
// 变化正确切换、控件 Invalid/Description 同步；反复切换不会累积节点。
func TestFormFeedbackDynamicInvalidSignalKeepsLists(t *testing.T) {
	ext := ui.NewSignal(false)
	tt := newFormFeedbackTester(t, 390, 280, func() {
		Form([]FormItemConfig{{
			Label: "用户名", InvalidSignal: ext, InvalidText: "字段错误A", Help: "帮助文案",
			HasFeedback: true,
			Errors:      []string{"字段错误A", "字段错误B"},
			Warnings:    []string{"字段警告"},
			Child:       func() { Input(ui.NewSignal(""), InputPlaceholder("用户名输入")) },
		}})
	})
	checkState := func(what string, wantDesc string, wantInvalid bool) {
		t.Helper()
		formFeedbackDescriptionEqual(t, tt, "用户名", wantDesc, wantInvalid, what)
		for _, text := range []string{"帮助文案", "字段错误A", "字段错误B", "字段警告"} {
			if n := formFeedbackCountText(tt, text); n > 1 {
				t.Fatalf("%s: %q 重复显示 %d 次（texts=%q）", what, text, n, tt.Texts())
			}
		}
		if n := formFeedbackCountAccessName(tt, "字段错误A"); n != 1 {
			t.Fatalf("%s: 字段错误A 应恰好暴露一次，实际 %d", what, n)
		}
	}

	// 初始：单条 Help，Errors 两项都显示。
	checkState("初始", "帮助文案\n字段错误A\n字段错误B\n字段警告", false)
	if !tt.HasText("帮助文案") || tt.HasText("服务端错误") {
		t.Fatalf("初始应显示 Help 和列表: texts=%q", tt.Texts())
	}

	// 外部 Invalid 为真：单条变成“字段错误A”，列表里的同文案去重（只一次）。
	ext.Set(true)
	tt.Frame()
	tt.Frame()
	checkState("InvalidSignal=true", "字段错误A\n字段错误B\n字段警告", true)
	if tt.HasText("帮助文案") {
		t.Fatal("外部 Invalid 为真时 Help 应让位")
	}
	if n := formFeedbackCountText(tt, "字段错误A"); n != 1 {
		t.Fatalf("单条与列表重复的 字段错误A 应只显示一次，实际 %d 次", n)
	}
	// 单条行与剩余列表顺序：字段错误A→字段错误B→字段警告。
	aR := formFeedbackMustFind(t, tt, "字段错误A")
	bR := formFeedbackMustFind(t, tt, "字段错误B")
	wR := formFeedbackMustFind(t, tt, "字段警告")
	if !(aR.Y < bR.Y && bR.Y < wR.Y) {
		t.Fatalf("切换后顺序应保持 单条→Errors→Warnings: %+v %+v %+v", aR, bR, wR)
	}

	// 切回 false：Help 回来，列表两项错误都回来，警告仍在；不重复不丢。
	ext.Set(false)
	tt.Frame()
	tt.Frame()
	checkState("InvalidSignal=false", "帮助文案\n字段错误A\n字段错误B\n字段警告", false)
	if !tt.HasText("帮助文案") {
		t.Fatal("InvalidSignal 关闭后 Help 应恢复")
	}

	// 再切 true/false 两轮，节点数/顺序稳定、不累积。
	for i := 0; i < 2; i++ {
		ext.Set(true)
		tt.Frame()
		ext.Set(false)
		tt.Frame()
	}
	checkState("多次切换后", "帮助文案\n字段错误A\n字段错误B\n字段警告", false)
	if n := len(tt.Texts()); n > 12 {
		t.Fatalf("多次切换后可见文本节点疑似累积: %d %q", n, tt.Texts())
	}
}

// TestFormFeedbackRulesAndFormInstanceInteraction：Rules / FormInstance 与
// 反馈列表互不影响——规则错误仍只通过单条描述按旧优先级显示（外部 Invalid
// 为真时让位），Errors/Warnings 始终按自身列表追加、不进错误快照、不拦截
// 提交、不被 ResetFields 清除、不改变回调与外部 InvalidSignal。
func TestFormFeedbackRulesAndFormInstanceInteraction(t *testing.T) {
	val := ui.NewSignal("")
	ext := ui.NewSignal(false)
	inst := NewFormInstance()
	submits, failed := 0, 0
	var failedMsgs []string
	const listDesc = "字段错误一\n字段错误二\n字段警告"
	tt := newFormFeedbackTester(t, 390, 260, func() {
		Form([]FormItemConfig{{
			Label: "用户名", Help: "请输入用户名",
			InvalidSignal: ext, InvalidText: "服务端已占用",
			Rules:       []FormRule{{Required: true, Message: "账号必填"}},
			Value:       val.Get,
			HasFeedback: true,
			Errors:      []string{"字段错误一", "字段错误二"},
			Warnings:    []string{"字段警告"},
			Child:       func() { Input(val, InputPlaceholder("用户名输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }),
			FormOnValidateFailed(func(errs []string) { failedMsgs = append([]string(nil), errs...) }))
	})
	checkLists := func(what string) {
		t.Helper()
		for _, text := range []string{"字段错误一", "字段错误二", "字段警告"} {
			if n := formFeedbackCountText(tt, text); n != 1 {
				t.Fatalf("%s: 列表文案 %q 应始终显示一次，实际 %d 次（texts=%q）", what, text, n, tt.Texts())
			}
		}
	}

	// 初始：Help + 列表，有效；控件错误快照为空。
	checkLists("初始")
	formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名\n"+listDesc, false, "初始")
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("初始 GetFieldError=%q, want 空", got)
	}
	if got := inst.GetFieldsError(); len(got) != 1 || got[0] != "" {
		t.Fatalf("初始 GetFieldsError=%v, want [\"\"]", got)
	}

	// ValidateFields 失败：写入规则错误，UI 单条显示并追加列表；不调提交回调。
	if got := inst.ValidateFields(); len(got) != 1 || got[0] != "账号必填" {
		t.Fatalf("ValidateFields=%v, want [账号必填]", got)
	}
	tt.Frame()
	tt.Frame()
	checkLists("ValidateFields 失败")
	formFeedbackDescriptionEqual(t, tt, "用户名", "账号必填\n"+listDesc, true, "ValidateFields 失败")
	if n := formFeedbackCountText(tt, "账号必填"); n != 1 {
		t.Fatalf("规则错误应显示一次，实际 %d", n)
	}
	if got := inst.GetFieldError(0); got != "账号必填" {
		t.Fatalf("GetFieldError=%q, want 账号必填", got)
	}
	if submits != 0 || failed != 0 || len(failedMsgs) != 0 {
		t.Fatalf("显式校验不应调回调: submits=%d failed=%d msgs=%v", submits, failed, failedMsgs)
	}

	// ResetFields 只清规则错误：Help 恢复、列表保留、外部状态不动、不调回调。
	inst.ResetFields()
	tt.Frame()
	tt.Frame()
	checkLists("ResetFields")
	formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名\n"+listDesc, false, "ResetFields")
	if tt.HasText("账号必填") {
		t.Fatal("ResetFields 后规则错误应清除")
	}
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("ResetFields 后 GetFieldError=%q, want 空", got)
	}
	if submits != 0 || failed != 0 {
		t.Fatalf("ResetFields 不应调回调: submits=%d failed=%d", submits, failed)
	}

	// Submit 失败：规则错误显示、列表仍在；回调各一次。
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 0 || failed != 1 || len(failedMsgs) != 1 || failedMsgs[0] != "账号必填" {
		t.Fatalf("Submit 失败: submits=%d failed=%d msgs=%v", submits, failed, failedMsgs)
	}
	checkLists("Submit 失败")
	formFeedbackDescriptionEqual(t, tt, "用户名", "账号必填\n"+listDesc, true, "Submit 失败")

	// 修正后 Submit 成功：清规则错误，恢复 Help + 列表，OnSubmit 一次。
	val.Set("张三")
	tt.Frame()
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 1 || ext.Get() {
		t.Fatalf("Submit 成功: submits=%d failed=%d ext=%v", submits, failed, ext.Get())
	}
	checkLists("Submit 成功")
	formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名\n"+listDesc, false, "Submit 成功")
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("成功提交后 GetFieldError=%q, want 空", got)
	}

	// 外部 InvalidSignal=true：单条显示 InvalidText（规则通过时也显示），列表
	// 仍追加；外部错误不进 GetFieldError，也不被提交清除。
	ext.Set(true)
	tt.Frame()
	tt.Frame()
	checkLists("外部 Invalid=true")
	formFeedbackDescriptionEqual(t, tt, "用户名", "服务端已占用\n"+listDesc, true, "外部 Invalid=true")
	if got := inst.GetFieldError(0); got != "" {
		t.Fatalf("外部 Invalid 不应计入 GetFieldError: %q", got)
	}
	inst.Submit()
	tt.Frame()
	tt.Frame()
	if submits != 2 || !ext.Get() {
		t.Fatalf("外部 Invalid 不应拦截有效提交或改写信号: submits=%d ext=%v", submits, ext.Get())
	}
	checkLists("外部 Invalid 下 Submit 成功")
	formFeedbackDescriptionEqual(t, tt, "用户名", "服务端已占用\n"+listDesc, true, "外部 Invalid 下 Submit 成功")

	// 外部 Invalid 关闭后：规则错误在下一轮校验前不显示，Help 恢复；列表仍在。
	ext.Set(false)
	tt.Frame()
	tt.Frame()
	checkLists("外部 Invalid=false")
	formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名\n"+listDesc, false, "外部 Invalid=false")

	// ValidateField 单项校验仍按规则写错；ResetFields 再清；列表不参与。
	val.Set("")
	tt.Frame()
	if got := inst.ValidateField(0); got != "账号必填" {
		t.Fatalf("ValidateField=%q, want 账号必填", got)
	}
	tt.Frame()
	tt.Frame()
	checkLists("ValidateField")
	formFeedbackDescriptionEqual(t, tt, "用户名", "账号必填\n"+listDesc, true, "ValidateField")
	inst.ResetFields()
	tt.Frame()
	tt.Frame()

	// 旧式 footer 按钮点击仍走同一校验路径。
	val.Set("")
	tt.Frame()
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if failed != 2 || submits != 2 {
		t.Fatalf("footer 提交失败路径: failed=%d submits=%d, want 2/2", failed, submits)
	}
	checkLists("footer 提交失败")

	t.Run("has-feedback-false-with-rules", func(t *testing.T) {
		val := ui.NewSignal("")
		inst := NewFormInstance()
		tt := newFormFeedbackTester(t, 390, 220, func() {
			Form([]FormItemConfig{{
				Label: "用户名", Help: "请输入用户名",
				Rules:       []FormRule{{Required: true, Message: "账号必填"}},
				Value:       val.Get,
				HasFeedback: false,
				Errors:      []string{"字段错误一"},
				Warnings:    []string{"字段警告"},
				Child:       func() { Input(val, InputPlaceholder("用户名输入")) },
			}}, FormController(inst))
		})
		if got := inst.ValidateFields(); len(got) != 1 || got[0] != "账号必填" {
			t.Fatalf("HasFeedback=false 的 ValidateFields=%v, want [账号必填]", got)
		}
		tt.Frame()
		tt.Frame()
		formFeedbackDescriptionEqual(t, tt, "用户名", "账号必填", true, "HasFeedback=false 规则失败")
		if tt.HasText("字段错误一") || tt.HasText("字段警告") {
			t.Fatalf("HasFeedback=false 不应显示列表: texts=%q", tt.Texts())
		}
		if got := inst.GetFieldError(0); got != "账号必填" {
			t.Fatalf("HasFeedback=false GetFieldError=%q, want 账号必填", got)
		}
		inst.ResetFields()
		tt.Frame()
		tt.Frame()
		formFeedbackDescriptionEqual(t, tt, "用户名", "请输入用户名", false, "HasFeedback=false Reset")
	})
}

// formFeedbackCheckLabelHelpGeometry 检查水平/垂直、有/无必填星号下帮助
// 图标的几何与无障碍：图标在 label 文本后 4px、1em（17/15 DIP）、与文本垂直
// 居中、Weak 色；label 文本盒与控件列几何不变；控件 Name/Description 不被
// LabelHelp/朗读名污染；星号位置不变。
func formFeedbackCheckLabelHelpGeometry(t *testing.T, vertical, required bool) {
	t.Helper()
	tt := newFormFeedbackTester(t, 390, 220, func() {
		Form([]FormItemConfig{{
			Label: "姓名", Required: required, LabelHelp: "请输入真实姓名",
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
		}}, FormVertical(vertical))
	})
	help := formFeedbackButton(t, tt, "姓名 字段帮助")
	if !help.Focusable {
		t.Fatalf("帮助按钮应可聚焦: %+v", help)
	}
	labelR := formFeedbackMustFind(t, tt, "姓名")
	font := float32(17)
	inputX := float32(16 + 17*6.8 + 12)
	if vertical {
		font = 15
		inputX = 16
	}
	formFeedbackNear(t, help.Bounds.W, font, 0.8, "帮助图标宽度应为 label 字号（1em）")
	formFeedbackNear(t, help.Bounds.H, font, 0.8, "帮助图标高度应为 label 字号（1em）")
	formFeedbackNear(t, help.Bounds.X, labelR.X+labelR.W+4, 0.8, "帮助图标应在 label 文本后 4px")
	formFeedbackNear(t, help.Bounds.Y+help.Bounds.H/2, labelR.Y+labelR.H/2, 0.8, "帮助图标应与 label 文本垂直居中")
	field := formFeedbackField(t, tt, "姓名")
	formFeedbackNear(t, field.Bounds.X, inputX, 0.8, "控件列起点应与旧版一致")
	if field.Name != "姓名" {
		t.Fatalf("控件 Name=%q, want 姓名（LabelHelp 不应污染控件名称）", field.Name)
	}
	if field.Description != "" {
		t.Fatalf("控件 Description=%q, want 空（LabelHelp 不应混入控件描述）", field.Description)
	}
	if strings.Contains(field.Description, "字段帮助") || strings.Contains(field.Name, "字段帮助") {
		t.Fatalf("帮助图标朗读名不应进入控件 Name/Description: %+v", field)
	}
	starR, starOK := tt.Find("*")
	if required {
		if !starOK {
			t.Fatal("Required=true 时星号应仍然可见")
		}
		formFeedbackNear(t, starR.X, labelR.X-font*0.6, 1.0, "必填星号仍在 label 左 -0.6em")
	} else if starOK {
		t.Fatal("Required=false 时不应有星号")
	}
	formFeedbackAssertWeakIcon(t, tt.Image(), help.Bounds)
}

// TestFormLabelHelpIconGeometry：LabelHelp 非空时帮助图标在水平/垂直布局、
// 有/无必填星号下的位置、尺寸、颜色与无障碍；label 为空时仍渲染图标且
// 控件名/描述不被污染（水平窄 prefix、垂直标题行，均可点击打开气泡）。
func TestFormLabelHelpIconGeometry(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		for _, required := range []bool{true, false} {
			t.Run(fmt.Sprintf("vertical=%v/required=%v", vertical, required), func(t *testing.T) {
				formFeedbackCheckLabelHelpGeometry(t, vertical, required)
			})
		}
	}

	t.Run("long-label-wraps-within-prefix", func(t *testing.T) {
		const longLabel = "非常长的字段标签名称"
		tt := newFormFeedbackTester(t, 390, 240, func() {
			Form([]FormItemConfig{{
				Label: longLabel, LabelHelp: "字段帮助说明",
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("长标签输入")) },
			}})
		})
		help := formFeedbackButton(t, tt, longLabel+" 字段帮助")
		labelR := formFeedbackMustFind(t, tt, longLabel)
		field := formFeedbackField(t, tt, longLabel)
		formFeedbackNear(t, field.Bounds.X, 16+17*6.8+12, 0.8, "长 label 时控件列起点仍为旧 6.8em 列宽")
		// label 内容区右缘 = 16 + 17*6.8 = 131.6（labelCol 宽 6.8em + 右内边距 12）。
		contentRight := float32(16 + 17*6.8)
		if help.Bounds.X+help.Bounds.W > contentRight+0.8 {
			t.Fatalf("长 label 折行后帮助图标不应溢出 label 列: help=%+v contentRight=%.2f", help.Bounds, contentRight)
		}
		if help.Bounds.X < labelR.X+labelR.W-0.8 {
			t.Fatalf("长 label 折行后帮助图标仍在 label 文本盒后: label=%+v help=%+v", labelR, help.Bounds)
		}
		if labelR.H <= 26 {
			t.Fatalf("长 label 应在 label 列内折行（高度应大于单行 25.5）: label=%+v", labelR)
		}
		formFeedbackNear(t, help.Bounds.Y+help.Bounds.H/2, labelR.Y+labelR.H/2, 0.8, "长 label 折行后图标与 label 块垂直居中")
		formFeedbackNear(t, help.Bounds.W, 17, 0.8, "长 label 折行后图标仍 1em=17 DIP")
	})

	for _, vertical := range []bool{false, true} {
		t.Run(fmt.Sprintf("empty-label/vertical=%v", vertical), func(t *testing.T) {
			tt := newFormFeedbackTester(t, 390, 200, func() {
				Form([]FormItemConfig{{
					LabelHelp: "无标签字段的说明",
					Child: func() {
						Input(ui.NewSignal(""), InputAriaLabel("无标签输入"), InputPlaceholder("请输入"))
					},
				}}, FormVertical(vertical))
			})
			help := formFeedbackButton(t, tt, "字段帮助")
			if !help.Focusable || help.Bounds.W <= 0 || help.Bounds.H <= 0 {
				t.Fatalf("空 label 时应渲染可聚焦的字段帮助按钮: %+v", help)
			}
			field := formFeedbackField(t, tt, "无标签输入")
			if field.Name != "无标签输入" {
				t.Fatalf("空 label 控件 Name=%q, want 显式 AriaLabel", field.Name)
			}
			if field.Description != "" {
				t.Fatalf("空 label 控件 Description=%q, want 空", field.Description)
			}
			if strings.Contains(field.Description, "字段帮助") || strings.Contains(field.Description, "无标签字段的说明") {
				t.Fatalf("LabelHelp 不应混入控件 Description: %q", field.Description)
			}
			font := float32(17)
			if vertical {
				font = 15
			}
			formFeedbackNear(t, help.Bounds.W, font, 0.8, "空 label 帮助图标宽度=label 字号")
			formFeedbackNear(t, help.Bounds.H, font, 0.8, "空 label 帮助图标高度=label 字号")
			formFeedbackNear(t, help.Bounds.X, 16+4, 0.8, "空 label 帮助图标左缘=行左内边距 16 + 4px")
			if vertical {
				formFeedbackNear(t, field.Bounds.X, 16, 0.8, "空 label 垂直布局控件列起点 16")
				if field.Bounds.Y < help.Bounds.Y+help.Bounds.H {
					t.Fatalf("空 label 垂直布局帮助图标应在控件上方: help=%+v field=%+v", help.Bounds, field.Bounds)
				}
			} else {
				formFeedbackNear(t, field.Bounds.X, help.Bounds.X+help.Bounds.W+dip12, 0.8, "空 label 水平布局控件列紧随图标 + 右内边距 12")
			}
			// 空 label 的帮助气泡同样可点击打开并显示文案。
			if err := tt.Click("字段帮助"); err != nil {
				t.Fatalf("空 label 点击帮助失败: %v", err)
			}
			tt.Frame()
			tt.Frame()
			if !tt.HasText("无标签字段的说明") {
				t.Fatalf("空 label 帮助应打开气泡并显示内容: texts=%q", tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			tt.Frame()
			if tt.HasText("无标签字段的说明") {
				t.Fatal("空 label 帮助气泡应可 Esc 关闭")
			}
		})
	}
}

// TestFormLabelHelpPopoverClickToggleAndDarkStyle：点击帮助图标打开深色
// Popover（黑 75% 底、圆角/箭头、与图标间距 12px、默认 top 在上方空间不足
// 时翻到下方、窗口内夹取不溢出）；再次点击图标、点击外部关闭；多次开关
// 只出现一份内容；点击帮助不聚焦控件、不选中；点击 label 仍正常聚焦控件。
func TestFormLabelHelpPopoverClickToggleAndDarkStyle(t *testing.T) {
	const helpText = "密码至少 8 位，且需同时包含字母与数字"
	tt := newFormFeedbackTester(t, 390, 320, func() {
		Form([]FormItemConfig{{
			Label: "密码", LabelHelp: helpText,
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("密码输入")) },
		}})
		// 留出空白，让“外部区域”位于气泡面板之外（气泡默认在图标下方展开）。
		ui.Box().Style(s.Height(dip120 + dip40))
		ui.Text("外部区域")
	})
	const helpName = "密码 字段帮助"
	if formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("初始帮助气泡应关闭（Expanded=false）")
	}
	if tt.HasText(helpText) {
		t.Fatal("初始不应显示帮助内容")
	}
	if formFeedbackField(t, tt, "密码").Focused {
		t.Fatal("初始输入框不应聚焦")
	}

	// 点击图标打开：焦点在按钮（不是控件），内容只出现一次，按钮 Expanded。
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
	if formFeedbackField(t, tt, "密码").Focused {
		t.Fatal("点击帮助图标不应聚焦表单控件")
	}
	if !help.Focused {
		t.Fatal("点击帮助按钮后焦点应在按钮上（供 Enter/Space 使用）")
	}

	// 深色底、窗口内夹取、贴近图标（下方 12px）。
	tr := formFeedbackMustFind(t, tt, helpText)
	img := tt.Image()
	if tr.X < 0 || tr.X+tr.W > float32(img.Bounds().Dx()) {
		t.Fatalf("帮助文本溢出窗口: text=%+v window=%v", tr, img.Bounds())
	}
	panelLeft, panelRight := tr.X-dip12, tr.X+tr.W+dip12
	if panelLeft < 0 || panelRight > float32(img.Bounds().Dx()) {
		t.Fatalf("帮助气泡面板应夹在窗口内: left=%.1f right=%.1f width=%d", panelLeft, panelRight, img.Bounds().Dx())
	}
	// 上方空间不足 → 默认 top 翻到下方；面板外缘与图标间距 12px。
	if tr.Y < help.Bounds.Y+help.Bounds.H {
		t.Fatalf("此布局气泡应翻到图标下方: text=%+v icon=%+v", tr, help.Bounds)
	}
	formFeedbackNear(t, tr.Y-dip8-(help.Bounds.Y+help.Bounds.H), 12, 1.0, "气泡面板与图标间距 12px")
	formFeedbackCheckDarkBackdrop(t, tt, tr)
	// 箭头：锚点中心在面板上沿外 8px 的楔形内，gap 中部应已是深色（白底上的箭头）。
	arrowPx := img.RGBAAt(int(math.Round(float64(help.Bounds.X+help.Bounds.W/2))), int(tr.Y-dip8-dip4))
	if !formFeedbackIsDark(arrowPx) {
		t.Fatalf("气泡应带指向图标的深色箭头：gap 中点像素=%v", arrowPx)
	}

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

	// 反复开关仍只有一份内容。
	for i := 0; i < 2; i++ {
		if err := tt.Click(helpName); err != nil {
			t.Fatalf("第 %d 次重开失败: %v", i+1, err)
		}
		tt.Frame()
		tt.Frame()
		if n := formFeedbackCountText(tt, helpText); n != 1 {
			t.Fatalf("第 %d 次重开后帮助内容应只出现一次，实际 %d", i+1, n)
		}
		if err := tt.Click(helpName); err != nil {
			t.Fatalf("第 %d 次重关失败: %v", i+1, err)
		}
		tt.Frame()
		tt.Frame()
		if tt.HasText(helpText) {
			t.Fatalf("第 %d 次关闭后帮助内容不应可见", i+1)
		}
	}

	// 点击 label 文本仍应聚焦输入框（帮助按钮是独立 sibling，不破坏 label 关联）。
	if err := tt.Click("密码"); err != nil {
		t.Fatalf("点击 label 失败: %v", err)
	}
	tt.Frame()
	if !formFeedbackField(t, tt, "密码").Focused {
		t.Fatal("点击 label 文本应聚焦控件（旧行为不变）")
	}
}

// TestFormLabelHelpPopoverKeyboardAndFocus：帮助按钮是独立 Tab 停靠点（输入
// 框之前）；Enter/Space 打开/关闭气泡而不提交；Esc 关闭并把焦点留/还给按钮；
// 再次 Tab 才到输入框。
func TestFormLabelHelpPopoverKeyboardAndFocus(t *testing.T) {
	const helpText = "键盘打开帮助"
	tt := newFormFeedbackTester(t, 390, 280, func() {
		Form([]FormItemConfig{{
			Label: "邮箱", LabelHelp: helpText,
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
		}})
	})
	const helpName = "邮箱 字段帮助"
	if formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("初始输入框不应聚焦")
	}
	// 首个 Tab 应停在帮助图标按钮（不是输入框）。
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(helpName) {
		t.Fatalf("首个 Tab 停靠点应为帮助按钮 %q: focused help=%v field=%v", helpName, tt.Focused(helpName), formFeedbackField(t, tt, "邮箱").Focused)
	}
	if formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("首个 Tab 不应直接跳到输入框（LabelHelp 增加了一个 Tab 停靠点）")
	}

	// Enter 打开。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("Enter 应打开帮助气泡")
	}
	if !formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("Enter 打开后应 Expanded=true")
	}
	if !tt.Focused(helpName) || formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("Enter 打开后焦点应留在帮助按钮、不进入控件")
	}
	// Esc 关闭，焦点保持在/回到帮助按钮。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) || formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("Esc 应关闭帮助气泡并收起 Expanded")
	}
	if !tt.Focused(helpName) {
		t.Fatal("Esc 关闭后焦点应回到帮助按钮")
	}
	if formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("Esc 关闭后焦点不应落到控件")
	}

	// Space 打开、再 Space 关闭（Space 在释放时点击）。
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("Space 应打开帮助气泡")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) {
		t.Fatal("再次 Space 应关闭帮助气泡")
	}
	if !tt.Focused(helpName) {
		t.Fatal("Space 开关后焦点应留在帮助按钮")
	}

	// Enter 重新打开后，Tab 才前往输入框（旧第二个停靠点）。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("Enter 应再次打开帮助气泡")
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("帮助按钮之后的 Tab 应到达输入框")
	}
	// Shift+Tab 回到帮助按钮；此时气泡已被 Tab 离开？无论开合，按钮仍可再次
	// Enter 切换；用 Esc 确保关闭后检查焦点归还到按钮。
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) {
		t.Fatal("Esc 应关闭帮助气泡")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	tt.Frame()
	if !tt.Focused(helpName) {
		t.Fatal("Shift+Tab 应回到帮助按钮")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("回到帮助按钮后 Enter 应打开气泡")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) || !tt.Focused(helpName) {
		t.Fatal("Esc 关闭后应隐藏气泡且焦点留在帮助按钮")
	}
}

// TestFormLabelHelpPopoverNarrowWrapAndClamp：长帮助文案在宽/窄窗口都按
// 窗口宽度（宽 - 48）换行、面板保持在窗口内（夹取）、箭头存在、气泡紧邻
// 图标；覆盖 390 / 240 / 200 宽。
func TestFormLabelHelpPopoverNarrowWrapAndClamp(t *testing.T) {
	long := strings.Repeat("这是一段较长的帮助文案，用来验证窄屏换行与窗口内夹取。", 3)
	for _, width := range []float32{390, 240, 200} {
		t.Run(fmt.Sprintf("width=%v", width), func(t *testing.T) {
			tt := newFormFeedbackTester(t, width, 460, func() {
				Form([]FormItemConfig{{
					Label: "邮箱", LabelHelp: long,
					Child: func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
				}})
			})
			const helpName = "邮箱 字段帮助"
			if err := tt.Click(helpName); err != nil {
				t.Fatalf("width=%v 点击帮助失败: %v", width, err)
			}
			tt.Frame()
			tt.Frame()
			help := formFeedbackButton(t, tt, helpName)
			tr := formFeedbackMustFind(t, tt, long)
			maxW := width - 48
			if tr.W > maxW+0.8 {
				t.Fatalf("width=%v 长文本宽 %.2f 超出 max-width(width-48=%.2f)", width, tr.W, maxW)
			}
			if tr.H <= 30 {
				t.Fatalf("width=%v 长文本应折成多行，实际高 %.2f", width, tr.H)
			}
			if tr.X < 16-0.8 || tr.X+tr.W > width-16+0.8 {
				t.Fatalf("width=%v 文本应在窗口内（左右各留 16）: rect=%+v", width, tr)
			}
			panelLeft, panelRight := tr.X-dip12, tr.X+tr.W+dip12
			if panelLeft < 0 || panelRight > width {
				t.Fatalf("width=%v 气泡面板应在窗口内: left=%.2f right=%.2f", width, panelLeft, panelRight)
			}
			// 气泡在图标下方 12px，紧贴图标。
			formFeedbackNear(t, tr.Y-dip8-(help.Bounds.Y+help.Bounds.H), 12, 1.0, fmt.Sprintf("width=%v 气泡与图标间距 12px", width))
			formFeedbackCheckDarkBackdrop(t, tt, tr)
			// 箭头在 gap 中部（锚点水平中心）应为深色。
			img := tt.Image()
			arrowPx := img.RGBAAt(int(math.Round(float64(help.Bounds.X+help.Bounds.W/2))), int(tr.Y-dip8-dip4))
			if !formFeedbackIsDark(arrowPx) {
				t.Fatalf("width=%v 气泡箭头缺失：gap 中点像素=%v", width, arrowPx)
			}
		})
	}
}

// TestFormLabelHelpDoesNotSubmitFocusOrValidate：点击/键盘操作帮助图标只切换
// 气泡，不触发 Form 提交/校验回调、不写入规则错误快照、不改变控件值/焦点；
// 点击 label 或气泡外控件时正常聚焦；随后表单校验与提交仍按 Rules 工作。
func TestFormLabelHelpDoesNotSubmitFocusOrValidate(t *testing.T) {
	const helpText = "这是 label 侧帮助，不是控件描述"
	val := ui.NewSignal("")
	inst := NewFormInstance()
	submits, failed := 0, 0
	tt := newFormFeedbackTester(t, 390, 320, func() {
		Form([]FormItemConfig{{
			Label: "邮箱", Required: true, LabelHelp: helpText, Help: "请输入邮箱",
			Rules:       []FormRule{{Required: true, Message: "邮箱必填"}},
			Value:       val.Get,
			HasFeedback: true,
			Errors:      []string{"邮箱格式错误"},
			Warnings:    []string{"邮箱未验证"},
			Child:       func() { Input(val, InputPlaceholder("邮箱输入")) },
		}},
			FormController(inst),
			FormFooter(func() { Button("提交", ButtonColor(ColorPrimary), ButtonBlock()) }),
			FormOnSubmit(func() { submits++ }),
			FormOnFinishFailed(func() { failed++ }))
	})
	const helpName = "邮箱 字段帮助"
	const baseDesc = "请输入邮箱\n邮箱格式错误\n邮箱未验证"
	field := formFeedbackField(t, tt, "邮箱")
	if field.Focused {
		t.Fatal("初始输入框不应聚焦")
	}
	if field.Name != "邮箱" || field.Description != baseDesc {
		t.Fatalf("控件 Name/Description 应保持纯 label/Help+列表: Name=%q Description=%q", field.Name, field.Description)
	}
	if strings.Contains(field.Description, helpText) || strings.Contains(field.Description, "字段帮助") {
		t.Fatalf("LabelHelp 内容/朗读名不应混入控件 Description: %q", field.Description)
	}

	// 点击帮助：打开气泡，不聚焦/选中控件，不提交/校验。
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("点击帮助应显示气泡内容")
	}
	if formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("点击帮助不应聚焦控件")
	}
	if val.Get() != "" {
		t.Fatalf("点击帮助不应改写控件值: %q", val.Get())
	}
	if submits != 0 || failed != 0 {
		t.Fatalf("点击帮助不应触发表单提交/失败回调: submits=%d failed=%d", submits, failed)
	}
	if inst.GetFieldError(0) != "" || tt.HasText("邮箱必填") {
		t.Fatal("点击帮助不应触发 Rules 校验/错误展示")
	}
	if !formFeedbackButton(t, tt, helpName).Focused {
		t.Fatal("点击后焦点应在帮助按钮上")
	}

	// Enter 只切换气泡：关闭→打开，均不提交/校验。
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) {
		t.Fatal("Enter 应关闭已打开的气泡")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if !tt.HasText(helpText) {
		t.Fatal("Enter 应重新打开气泡")
	}
	if submits != 0 || failed != 0 || inst.GetFieldError(0) != "" {
		t.Fatal("Enter 切换帮助气泡不应提交/校验")
	}

	// 点击气泡外的输入框：气泡关闭并正常聚焦控件，仍不提交。
	if err := tt.Click("邮箱输入"); err != nil {
		t.Fatalf("点击输入框失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) {
		t.Fatal("点击外部输入框应关闭气泡")
	}
	if !formFeedbackField(t, tt, "邮箱").Focused {
		t.Fatal("点击输入框应正常聚焦控件")
	}
	if submits != 0 || failed != 0 {
		t.Fatal("关闭气泡/聚焦控件不应提交")
	}

	// 表单校验/提交路径不受帮助影响：先失败（规则错误 + 列表），再成功后提交。
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("点击提交失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if submits != 0 || failed != 1 {
		t.Fatalf("提交失败路径: submits=%d failed=%d, want 0/1", submits, failed)
	}
	if n := formFeedbackCountText(tt, "邮箱必填"); n != 1 {
		t.Fatalf("规则错误应显示一次，实际 %d", n)
	}
	if !tt.HasText("邮箱格式错误") || !tt.HasText("邮箱未验证") {
		t.Fatal("提交失败后反馈列表应仍显示")
	}
	if got := inst.GetFieldError(0); got != "邮箱必填" {
		t.Fatalf("GetFieldError=%q, want 邮箱必填", got)
	}
	val.Set("a@b.c")
	tt.Frame()
	if err := tt.Click("提交"); err != nil {
		t.Fatalf("修正后点击提交失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if submits != 1 || failed != 1 {
		t.Fatalf("修正提交: submits=%d failed=%d, want 1/1", submits, failed)
	}
	if tt.HasText("邮箱必填") || inst.GetFieldError(0) != "" {
		t.Fatal("成功提交应清除规则错误")
	}
	if !tt.HasText("邮箱格式错误") || !tt.HasText("邮箱未验证") {
		t.Fatal("成功提交不应清除反馈列表")
	}
	formFeedbackDescriptionEqual(t, tt, "邮箱", baseDesc, false, "成功提交后")
}

// TestFormHelpIconCustomAndFallback：HelpIcon 有效自定义 SVG 替换默认
// QuestionCircleOutline（图标区像素变化）；空串/非法源码回落默认（整图与
// 默认一致）；帮助按钮的无障碍名/尺寸/Weak 色不变。
func TestFormHelpIconCustomAndFallback(t *testing.T) {
	build := func(icon string) *ui.Tester {
		return newFormFeedbackTester(t, 390, 180, func() {
			Form([]FormItemConfig{{
				Label: "姓名", LabelHelp: "姓名帮助", HelpIcon: icon,
				Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
			}})
		})
	}
	def := build("")
	explicit := build(IconQuestionCircleOutline)
	formFeedbackSameImage(t, explicit, def, "HelpIcon=IconQuestionCircleOutline 应与空串回落默认整图一致")
	invalid := build("<svg not closed")
	formFeedbackSameImage(t, invalid, def, "非法 HelpIcon 源码应回落默认图标（整图一致）")
	custom := build(IconExclamationCircleOutline)
	if bytes.Equal(custom.Image().Pix, def.Image().Pix) {
		t.Fatal("有效自定义 HelpIcon 应替换默认 QuestionCircle 图形（整图像素应变化）")
	}
	for _, tt := range []*ui.Tester{def, explicit, invalid, custom} {
		help := formFeedbackButton(t, tt, "姓名 字段帮助")
		if !help.Focusable {
			t.Fatalf("帮助按钮应可聚焦: %+v", help)
		}
		formFeedbackNear(t, help.Bounds.W, 17, 0.8, "自定义/回落图标尺寸仍为 label 字号 17")
		formFeedbackNear(t, help.Bounds.H, 17, 0.8, "自定义/回落图标高度仍为 17")
		formFeedbackAssertWeakIcon(t, tt.Image(), help.Bounds)
		field := formFeedbackField(t, tt, "姓名")
		if field.Name != "姓名" || field.Description != "" {
			t.Fatalf("HelpIcon 不应改变控件 Name/Description: %+v", field)
		}
	}
}

// TestFormLabelHelpEmptyNoIconNoTabStop：LabelHelp 为空（即使 HelpIcon 非空）
// 不渲染图标、不增加 Tab 停靠点、整图与旧版一致；对照 LabelHelp 非空时首个
// Tab 停靠点变成帮助按钮，而控件 Name/Description 不被污染。
func TestFormLabelHelpEmptyNoIconNoTabStop(t *testing.T) {
	items := []FormItemConfig{{
		Label: "姓名", Help: "旧帮助", HelpIcon: IconExclamationCircleOutline, LabelHelp: "",
		Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
	}}
	got := newFormFeedbackTester(t, 390, 180, func() { Form(items) })
	want := newFormFeedbackTester(t, 390, 180, func() { formExtrasLegacyForm(items) })
	formFeedbackSameImage(t, got, want, "LabelHelp 为空时即使 HelpIcon 非空也不渲染图标/整图同旧版")
	for _, a := range got.AccessAll() {
		if a.Role == ui.RoleButton {
			t.Fatalf("LabelHelp 为空不应新增 RoleButton: %+v", a)
		}
	}
	if got.HasText("字段帮助") {
		t.Fatalf("LabelHelp 为空不应出现帮助朗读名/图标: texts=%q", got.Texts())
	}
	// 首个 Tab 直接到输入框。
	got.Key(0, ui.KeyTab)
	got.Frame()
	if !formFeedbackField(t, got, "姓名").Focused {
		t.Fatal("LabelHelp 为空时首个 Tab 停靠点应直接是输入框")
	}

	withHelp := newFormFeedbackTester(t, 390, 180, func() {
		Form([]FormItemConfig{{
			Label: "姓名", LabelHelp: "字段帮助文案",
			Child: func() { Input(ui.NewSignal(""), InputPlaceholder("姓名输入")) },
		}})
	})
	withHelp.Key(0, ui.KeyTab)
	withHelp.Frame()
	if !withHelp.Focused("姓名 字段帮助") {
		t.Fatal("LabelHelp 非空时首个 Tab 停靠点应为帮助按钮")
	}
	if formFeedbackField(t, withHelp, "姓名").Focused {
		t.Fatal("LabelHelp 非空时首个 Tab 不应直接停在输入框")
	}
	info := formFeedbackField(t, withHelp, "姓名")
	if info.Name != "姓名" || info.Description != "" {
		t.Fatalf("LabelHelp 不应混入控件 Name/Description: Name=%q Description=%q", info.Name, info.Description)
	}
}

// TestFormLabelHelpLocaleFallbackAndOverride：帮助按钮朗读名走 Locale：
// FormLabelHelpFormat（%s=label）/ FormLabelHelp（空 label），空字段回退
// DefaultLocale；自定义可覆盖；只有一项自定义时另一项各自回退。
func TestFormLabelHelpLocaleFallbackAndOverride(t *testing.T) {
	saved := CurrentLocale()
	t.Cleanup(func() { SetLocale(saved) })
	def := DefaultLocale()
	if def.FormLabelHelpFormat == "" || def.FormLabelHelp == "" {
		t.Fatal("DefaultLocale 应提供 FormLabelHelpFormat / FormLabelHelp 非空默认值")
	}
	build := func(label, help string) *ui.Tester {
		return newFormFeedbackTester(t, 390, 160, func() {
			Form([]FormItemConfig{{
				Label: label, LabelHelp: help,
				Child: func() { Input(ui.NewSignal(""), InputAriaLabel("字段输入")) },
			}})
		})
	}
	t.Run("empty-locale-falls-back-to-default", func(t *testing.T) {
		SetLocale(&Locale{})
		formFeedbackButton(t, build("姓名", "帮助"), "姓名 字段帮助")
		formFeedbackButton(t, build("", "帮助"), "字段帮助")
	})
	t.Run("custom-format-and-empty-label-name", func(t *testing.T) {
		l := DefaultLocale()
		l.FormLabelHelpFormat = "Help for %s"
		l.FormLabelHelp = "Field help"
		SetLocale(l)
		formFeedbackButton(t, build("姓名", "帮助"), "Help for 姓名")
		formFeedbackButton(t, build("", "帮助"), "Field help")
	})
	t.Run("partial-locale-falls-back-per-field", func(t *testing.T) {
		SetLocale(&Locale{FormLabelHelp: "自定义字段帮助"})
		formFeedbackButton(t, build("姓名", "帮助"), "姓名 字段帮助")
		formFeedbackButton(t, build("", "帮助"), "自定义字段帮助")
		SetLocale(&Locale{FormLabelHelpFormat: "%s 自定义帮助"})
		formFeedbackButton(t, build("姓名", "帮助"), "姓名 自定义帮助")
		formFeedbackButton(t, build("", "帮助"), "字段帮助")
	})
	t.Run("restored-locale-used", func(t *testing.T) {
		SetLocale(saved)
		wantNamed := fmt.Sprintf(locOr(saved.FormLabelHelpFormat, def.FormLabelHelpFormat), "姓名")
		wantEmpty := locOr(saved.FormLabelHelp, def.FormLabelHelp)
		formFeedbackButton(t, build("姓名", "帮助"), wantNamed)
		formFeedbackButton(t, build("", "帮助"), wantEmpty)
	})
}

// TestFormLabelHelpCombinedWithFeedbackAndSlots：垂直布局 + Help + 反馈列表 +
// LabelHelp + Required + Extra/Arrow 可以共存：图标在标题行、列表在原单条
// 之后依次渲染、Extra/Arrow 槽位不变；点击帮助打开深色气泡时列表保持可见，
// 再次点击图标关闭；控件 Name/Description 只含 label 与旧单条/列表。
func TestFormLabelHelpCombinedWithFeedbackAndSlots(t *testing.T) {
	const helpText = "邮箱将用于接收登录通知，请填写常用地址"
	tt := newFormFeedbackTester(t, 390, 380, func() {
		Form([]FormItemConfig{{
			Label: "邮箱", Required: true, LabelHelp: helpText, Help: "用于接收通知",
			Extra: "选填", Arrow: true,
			HasFeedback: true,
			Errors:      []string{"邮箱格式错误"},
			Warnings:    []string{"邮箱尚未验证"},
			Child:       func() { Input(ui.NewSignal(""), InputPlaceholder("邮箱输入")) },
		}}, FormVertical(true))
	})
	const helpName = "邮箱 字段帮助"
	help := formFeedbackButton(t, tt, helpName)
	labelR := formFeedbackMustFind(t, tt, "邮箱")
	formFeedbackNear(t, help.Bounds.X, labelR.X+labelR.W+4, 0.8, "垂直布局帮助图标在 label 文本后 4px")
	formFeedbackNear(t, help.Bounds.W, 15, 0.8, "垂直布局帮助图标 15 DIP")
	if !tt.HasText("*") {
		t.Fatal("Required 星号应保留")
	}
	if !tt.HasText("选填") {
		t.Fatal("Extra 槽位文案应保留")
	}
	if n := formFeedbackColorCount(tt.Image(), formFeedbackMustFind(t, tt, "选填"), Light().Weak); n == 0 {
		t.Fatal("Extra 仍应为 Weak 色（旧列表槽位）")
	}
	field := formFeedbackField(t, tt, "邮箱")
	if field.Name != "邮箱" {
		t.Fatalf("控件 Name=%q, want 邮箱", field.Name)
	}
	if field.Description != "用于接收通知\n邮箱格式错误\n邮箱尚未验证" {
		t.Fatalf("Description=%q, want Help+Errors+Warnings（不含 LabelHelp）", field.Description)
	}
	if strings.Contains(field.Description, helpText) || strings.Contains(field.Description, "字段帮助") {
		t.Fatalf("LabelHelp 不应混入控件 Description: %q", field.Description)
	}
	helpR := formFeedbackMustFind(t, tt, "用于接收通知")
	errR := formFeedbackMustFind(t, tt, "邮箱格式错误")
	warnR := formFeedbackMustFind(t, tt, "邮箱尚未验证")
	if !(helpR.Y < errR.Y && errR.Y < warnR.Y) {
		t.Fatalf("垂直布局顺序应为 Help→Errors→Warnings: %+v %+v %+v", helpR, errR, warnR)
	}
	formFeedbackNear(t, errR.Y, helpR.Y+helpR.H+4, 0.7, "Help→Errors 间距 4px")
	formFeedbackNear(t, warnR.Y, errR.Y+errR.H+4, 0.7, "Errors→Warnings 间距 4px")
	if helpR.Y < field.Bounds.Y+field.Bounds.H {
		t.Fatalf("列表应在 Child 下方: help=%+v field=%+v", helpR, field.Bounds)
	}

	if err := tt.Click(helpName); err != nil {
		t.Fatalf("点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	popR := formFeedbackMustFind(t, tt, helpText)
	formFeedbackCheckDarkBackdrop(t, tt, popR)
	for _, text := range []string{"邮箱格式错误", "邮箱尚未验证"} {
		if n := formFeedbackCountText(tt, text); n != 1 {
			t.Fatalf("气泡打开时反馈列表 %q 应保持一次，实际 %d", text, n)
		}
	}
	if n := formFeedbackCountText(tt, helpText); n != 1 {
		t.Fatalf("帮助内容应只出现一次，实际 %d", n)
	}
	if err := tt.Click(helpName); err != nil {
		t.Fatalf("再次点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText(helpText) {
		t.Fatal("再次点击图标应关闭气泡")
	}
	if formFeedbackButton(t, tt, helpName).Expanded {
		t.Fatal("关闭后 Expanded 应为 false")
	}
}

// TestFormFeedbackDynamicRebuildConsistency：ui.Dynamic 重建 Form（配置切换
// HasFeedback / Errors / Warnings / LabelHelp）后节点/信号保持一致：旧列表与
// 旧气泡内容不残留、新列表/帮助立即生效，重新打开气泡得到新内容；InvalidSignal
// 切换仍能正确重算新列表；改回旧配置时恢复旧行为。关闭气泡后重建也不留层。
func TestFormFeedbackDynamicRebuildConsistency(t *testing.T) {
	rebuild := ui.NewSignal(0)
	ext := ui.NewSignal(false)
	val := ui.NewSignal("")
	tt := newFormFeedbackTester(t, 390, 340, func() {
		ui.Dynamic(func() {
			switch rebuild.Get() {
			case 0:
				Form([]FormItemConfig{{
					Label: "用户名", LabelHelp: "帮助一", HasFeedback: true,
					Errors: []string{"错误一"}, Warnings: []string{"警告一"},
					InvalidSignal: ext, InvalidText: "外部一", Help: "帮助文案",
					Child: func() { Input(val, InputPlaceholder("用户名输入")) },
				}})
			case 1:
				Form([]FormItemConfig{{
					Label: "用户名", LabelHelp: "帮助二", HasFeedback: true,
					Errors: []string{"错误二", "错误三"}, Warnings: []string{"警告二"},
					InvalidSignal: ext, InvalidText: "外部一", Help: "帮助文案",
					Child: func() { Input(val, InputPlaceholder("用户名输入")) },
				}})
			default:
				Form([]FormItemConfig{{
					Label: "用户名", HasFeedback: false,
					Errors: []string{"错误四"}, Help: "旧帮助",
					Child: func() { Input(val, InputPlaceholder("用户名输入")) },
				}})
			}
		})
	})

	// 初始态：列表 + 帮助一；打开气泡后重建，旧层应随旧 Form 卸载。
	formFeedbackDescriptionEqual(t, tt, "用户名", "帮助文案\n错误一\n警告一", false, "重建前")
	formFeedbackButton(t, tt, "用户名 字段帮助")
	if err := tt.Click("用户名 字段帮助"); err != nil {
		t.Fatalf("重建前点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("帮助一") {
		t.Fatal("重建前应打开 帮助一 气泡")
	}

	rebuild.Set(1)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if tt.HasText("帮助一") {
		t.Fatal("重建后旧气泡内容/层不应残留")
	}
	if tt.HasText("错误一") || tt.HasText("警告一") {
		t.Fatal("重建后应使用新 Errors/Warnings，旧列表不应残留")
	}
	for _, text := range []string{"错误二", "错误三", "警告二"} {
		if n := formFeedbackCountText(tt, text); n != 1 {
			t.Fatalf("重建后 %q 应显示一次，实际 %d（texts=%q）", text, n, tt.Texts())
		}
	}
	formFeedbackDescriptionEqual(t, tt, "用户名", "帮助文案\n错误二\n错误三\n警告二", false, "重建为配置 1")
	if err := tt.Click("用户名 字段帮助"); err != nil {
		t.Fatalf("重建后点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if tt.HasText("帮助一") || !tt.HasText("帮助二") {
		t.Fatalf("重建后气泡应显示新内容 帮助二、不含 帮助一: texts=%q", tt.Texts())
	}
	if err := tt.Click("用户名 字段帮助"); err != nil {
		t.Fatalf("重建后关闭帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()

	// InvalidSignal 切换：新列表保持、单条替换、去重正确。
	ext.Set(true)
	tt.Frame()
	tt.Frame()
	formFeedbackDescriptionEqual(t, tt, "用户名", "外部一\n错误二\n错误三\n警告二", true, "重建后 InvalidSignal=true")
	for _, text := range []string{"错误二", "错误三", "警告二"} {
		if n := formFeedbackCountText(tt, text); n != 1 {
			t.Fatalf("InvalidSignal 切换后 %q 应保持一次，实际 %d", text, n)
		}
	}
	if tt.HasText("帮助文案") {
		t.Fatal("InvalidSignal=true 时 Help 应让位")
	}
	ext.Set(false)
	tt.Frame()
	tt.Frame()
	formFeedbackDescriptionEqual(t, tt, "用户名", "帮助文案\n错误二\n错误三\n警告二", false, "重建后 InvalidSignal=false")
	if !tt.HasText("帮助文案") {
		t.Fatal("InvalidSignal=false 后 Help 应恢复")
	}

	// 重建为 HasFeedback=false + 无 LabelHelp：列表与图标消失、旧帮助生效。
	rebuild.Set(2)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if tt.HasText("错误二") || tt.HasText("警告二") || tt.HasText("外部一") || tt.HasText("帮助二") {
		t.Fatalf("重建为配置 2 后旧内容不应残留: texts=%q", tt.Texts())
	}
	if !tt.HasText("旧帮助") || tt.HasText("错误四") {
		t.Fatalf("配置 2 应只显示旧帮助并忽略 Errors: texts=%q", tt.Texts())
	}
	formFeedbackDescriptionEqual(t, tt, "用户名", "旧帮助", false, "重建为配置 2")
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton {
			t.Fatalf("配置 2 无 LabelHelp 不应有帮助按钮: %+v", a)
		}
	}
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if !formFeedbackField(t, tt, "用户名").Focused {
		t.Fatal("配置 2 首个 Tab 停靠点应为输入框")
	}

	// 再重建回配置 0：新列表/帮助恢复，气泡可用。
	rebuild.Set(0)
	tt.Frame()
	tt.Frame()
	tt.Frame()
	formFeedbackDescriptionEqual(t, tt, "用户名", "帮助文案\n错误一\n警告一", false, "重建回配置 0")
	if !tt.HasText("错误一") || tt.HasText("旧帮助") {
		t.Fatalf("重建回配置 0 后应恢复列表与旧单条: texts=%q", tt.Texts())
	}
	help := formFeedbackButton(t, tt, "用户名 字段帮助")
	if err := tt.Click("用户名 字段帮助"); err != nil {
		t.Fatalf("重建回配置 0 后点击帮助失败: %v", err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("帮助一") || !help.Focusable {
		t.Fatalf("重建回配置 0 后气泡应显示 帮助一: texts=%q", tt.Texts())
	}
}

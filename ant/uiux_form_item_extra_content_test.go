package ant_test

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- R21 FormItemExtraContent helpers (fcx prefix) ----------

func fcxContent(text string) ant.FormItemOption {
	return ant.FormItemExtraContent(func() { ui.Text(text) })
}

func fcxAccess(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok || a.Bounds.W <= 0 || a.Bounds.H <= 0 {
		t.Fatalf("未找到可见 role=%d name=%q: access=%+v", role, name, tt.AccessAll())
	}
	return a
}

func fcxClickAccess(t *testing.T, tt *ui.Tester, a ui.AccessInfo) {
	t.Helper()
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
	tt.Frame()
}

// ---------- R23 焦点环裁剪回归 helpers（按 Button Bounds 外扩 6 DIP 统计与未聚焦基线的像素差异） ----------

type fcxRingStats struct {
	inside, outside, left, right, top, bottom int
}

func fcxDiffRegion(a, b *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y + 0.5); y < int(r.Y+r.H+0.5); y++ {
		for x := int(r.X + 0.5); x < int(r.X+r.W+0.5); x++ {
			r1, g1, b1, _ := a.At(x, y).RGBA()
			r2, g2, b2, _ := b.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				n++
			}
		}
	}
	return n
}

// fcxRing 比较未聚焦基线 base 与已聚焦 tt 的整图，返回 Button rect 内与
// 四边外扩 pad 带内的变化像素统计。MyGo 默认环宽 3、offset 1，pad=6 覆盖 1..4。
func fcxRing(tt, base *ui.Tester, r ui.Rect, pad float32) fcxRingStats {
	before, after := base.Image(), tt.Image()
	inner := fcxDiffRegion(before, after, r)
	outerR := ui.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
	outer := fcxDiffRegion(before, after, outerR)
	left := fcxDiffRegion(before, after, ui.Rect{X: r.X - pad, Y: r.Y - pad, W: pad, H: r.H + 2*pad})
	right := fcxDiffRegion(before, after, ui.Rect{X: r.X + r.W, Y: r.Y - pad, W: pad, H: r.H + 2*pad})
	top := fcxDiffRegion(before, after, ui.Rect{X: r.X, Y: r.Y - pad, W: r.W, H: pad})
	bottom := fcxDiffRegion(before, after, ui.Rect{X: r.X, Y: r.Y + r.H, W: r.W, H: pad})
	return fcxRingStats{inside: inner, outside: outer - inner, left: left, right: right, top: top, bottom: bottom}
}

func fcxRingNear(t *testing.T, label string, got, want int) {
	t.Helper()
	if d := got - want; d < -2 || d > 2 {
		t.Fatalf("%s=%d 应与独立 Button 参照=%d 一致（容差2）", label, got, want)
	}
}

// ---------- 1) 不传 / ExtraContent(nil)：旧无 extra / 旧字符串路径逐字节不变 ----

func TestFormItemExtraContentDefaultNilAndOldStringPathUnchanged(t *testing.T) {
	build := func(t *testing.T, variant int) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sigA := ui.NewSignal("x")
		sigB := ui.NewSignal("x")
		optsA := []ant.FormItemOption{
			ant.FormItemValueBinding(sigA.Get, sigA.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段A必填"}),
			ant.FormItemHelp("字段A帮助"), ant.FormItemExtra("字段A旧说明"),
		}
		optsB := []ant.FormItemOption{ant.FormItemValueBinding(sigB.Get, sigB.Set), ant.FormItemRules(ant.FormRule{MinLen: 3})}
		switch variant {
		case 1: // nil 后置：清除内容并回退最后设置的字符串 extra。
			optsA = append(optsA, ant.FormItemExtraContent(nil))
			optsB = append(optsB, ant.FormItemExtraContent(nil))
		case 2: // nil 前置：后传字符串 extra 仍回退旧字符串路径。
			optsA = append([]ant.FormItemOption{ant.FormItemExtraContent(nil)}, optsA...)
			optsB = append([]ant.FormItemOption{ant.FormItemExtraContent(nil)}, optsB...)
		}
		tt := frmMount(t, 660, 420, "", func() {
			ant.FormItem("字段A", func() {
				ant.TextInput(sigA, ant.Placeholder("A输入"))
			}, optsA...)
			ant.FormItem("字段B", func() {
				ant.TextInput(sigB, ant.Placeholder("B输入"))
			}, optsB...)
		})
		return tt, sigA
	}
	base, baseSig := build(t, 0)
	defer base.Close()
	for _, tc := range []struct {
		name string
		v    int
	}{{"NilAfterString", 1}, {"NilBeforeString", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			tt, sig := build(t, tc.v)
			defer tt.Close()
			if !fiSamePixels(base.Image(), tt.Image()) {
				t.Fatalf("%s 初始整图应与旧字符串/无 extra 表单逐字节一致", tc.name)
			}
			if !slicesEqualStrings(base.Texts(), tt.Texts()) || len(base.AccessAll()) != len(tt.AccessAll()) {
				t.Fatalf("%s 初始文本/Access 应与旧表单一致: texts=%v/%v access=%d/%d", tc.name, base.Texts(), tt.Texts(), len(base.AccessAll()), len(tt.AccessAll()))
			}
			baseSig.Set("")
			sig.Set("")
			fiSettle(base)
			fiSettle(tt)
			if !fiSamePixels(base.Image(), tt.Image()) {
				t.Fatalf("%s 动态错误态整图应与旧表单逐字节一致", tc.name)
			}
			if !tt.HasText("字段A旧说明") || tt.HasText("字段A帮助") {
				t.Fatalf("%s 动态错误态旧 extra/help 路径不对: texts=%v", tc.name, tt.Texts())
			}
			if f := fxField(t, tt, "字段A"); !f.Invalid || f.Description != "字段A必填\n字段A旧说明" {
				t.Fatalf("%s 动态错误态 Invalid/Description 不对: %+v", tc.name, f)
			}
			baseSig.Set("x")
			sig.Set("x")
			fiSettle(base)
			fiSettle(tt)
		})
	}
}

// ---------- 2) 内容优先 / 多次覆盖 / nil 清除回退字符串 / 空串 ----------

func TestFormItemExtraContentPriorityLastWinsAndNilFallback(t *testing.T) {
	build := func(t *testing.T, opts ...ant.FormItemOption) *ui.Tester {
		t.Helper()
		return frmMount(t, 480, 320, "", func() {
			ant.FormItem("字段", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("额外输入"))
			}, opts...)
		})
	}
	check := func(t *testing.T, name string, opts []ant.FormItemOption, visible, hidden []string, desc string) {
		t.Helper()
		tt := build(t, opts...)
		defer tt.Close()
		for _, s := range visible {
			if frmTextCount(tt, s) != 1 {
				t.Fatalf("%s 应显示 %q 一次: texts=%v", name, s, tt.Texts())
			}
		}
		for _, s := range hidden {
			if tt.HasText(s) || frmTextCount(tt, s) != 0 {
				t.Fatalf("%s 不应显示 %q: texts=%v", name, s, tt.Texts())
			}
		}
		if f := fxField(t, tt, "字段"); f.Name != "字段" || f.Description != desc {
			t.Fatalf("%s 控件 Access 不对（内容/字符串应不影响可访问名/Description）: %+v want desc %q", name, f, desc)
		}
	}
	contentA := func() ant.FormItemOption { return fcxContent("内容A") }
	contentB := func() ant.FormItemOption { return fcxContent("内容B") }

	t.Run("ContentOnly", func(t *testing.T) {
		check(t, "ContentOnly", []ant.FormItemOption{contentA()}, []string{"内容A"}, []string{"内容B"}, "")
	})
	t.Run("ContentThenStringContentWins", func(t *testing.T) {
		check(t, "ContentThenString", []ant.FormItemOption{contentA(), ant.FormItemExtra("字符串B")}, []string{"内容A"}, []string{"字符串B", "内容B"}, "")
	})
	t.Run("StringThenContentContentWins", func(t *testing.T) {
		check(t, "StringThenContent", []ant.FormItemOption{ant.FormItemExtra("字符串B"), contentA()}, []string{"内容A"}, []string{"字符串B"}, "")
	})
	t.Run("LastContentWins", func(t *testing.T) {
		check(t, "LastContentWins", []ant.FormItemOption{contentA(), contentB()}, []string{"内容B"}, []string{"内容A"}, "")
	})
	t.Run("NilClearsToLastString", func(t *testing.T) {
		check(t, "NilClearsToLastString", []ant.FormItemOption{
			ant.FormItemExtra("旧字符串"), ant.FormItemExtra("新字符串"), contentA(), ant.FormItemExtraContent(nil),
		}, []string{"新字符串"}, []string{"内容A", "旧字符串"}, "新字符串")
	})
	t.Run("ContentNilBeforeString", func(t *testing.T) {
		check(t, "ContentNilBeforeString", []ant.FormItemOption{contentA(), ant.FormItemExtraContent(nil), ant.FormItemExtra("字符串B")}, []string{"字符串B"}, []string{"内容A"}, "字符串B")
	})
	t.Run("ContentThenNilNoStringOldPathPixels", func(t *testing.T) {
		base := build(t)
		defer base.Close()
		tt := build(t, contentA(), ant.FormItemExtraContent(nil))
		defer tt.Close()
		if tt.HasText("内容A") {
			t.Fatalf("nil 清除内容后不应残留内容: texts=%v", tt.Texts())
		}
		if !fiSamePixels(base.Image(), tt.Image()) {
			t.Fatal("内容清除且无字符串 extra 应回到旧无 extra 路径像素")
		}
	})
	t.Run("ContentWithEmptyStringExtraStillContent", func(t *testing.T) {
		check(t, "ContentWithEmptyString", []ant.FormItemOption{contentA(), ant.FormItemExtra("")}, []string{"内容A"}, nil, "")
	})
	t.Run("NilAfterEmptyStringBackToOldPath", func(t *testing.T) {
		base := build(t)
		defer base.Close()
		tt := build(t, ant.FormItemExtra("旧字符串"), ant.FormItemExtra(""), contentA(), ant.FormItemExtraContent(nil))
		defer tt.Close()
		if tt.HasText("内容A") || tt.HasText("旧字符串") {
			t.Fatalf("nil 清除后字符串末次为空应回旧无 extra: texts=%v", tt.Texts())
		}
		if !fiSamePixels(base.Image(), tt.Image()) {
			t.Fatal("nil 清除内容 + 空字符串应回到旧无 extra 路径像素")
		}
	})
}

// ---------- 3) 空闭包仍走内容路径；内容区域间距与字符串 extra 等价 ----------

func TestFormItemExtraContentEmptyClosureUsesContentPathAndSpacing(t *testing.T) {
	for _, dc := range []struct {
		name    string
		density ant.Density
	}{{"Standard", ""}, {"Compact", ant.Compact}} {
		t.Run(dc.name, func(t *testing.T) {
			gap := float32(ant.Light(ant.WithDensity(dc.density)).Spacing)
			build := func(t *testing.T, opts ...ant.FormItemOption) *ui.Tester {
				t.Helper()
				sig1, sig2 := ui.NewSignal("x"), ui.NewSignal("x")
				base := []ant.FormItemOption{ant.FormItemHelp("帮助文本")}
				base = append(base, opts...)
				return frmMount(t, 360, 420, dc.density, func() {
					ant.FormItem("字段", func() {
						ant.TextInput(sig1, ant.Placeholder("空闭包输入"))
					}, base...)
					ant.FormItem("下一项", func() {
						ant.TextInput(sig2, ant.Placeholder("下一项输入"))
					})
				})
			}
			none := build(t)
			defer none.Close()
			str := build(t, ant.FormItemExtra("字符串EXTRA"))
			defer str.Close()
			empty := build(t, ant.FormItemExtraContent(func() {}))
			defer empty.Close()
			emptyStr := build(t, ant.FormItemExtraContent(func() {}), ant.FormItemExtra("字符串EXTRA"))
			defer emptyStr.Close()

			yNone, yStr := frmFind(t, none, "下一项").Y, frmFind(t, str, "下一项").Y
			yEmpty, yEmptyStr := frmFind(t, empty, "下一项").Y, frmFind(t, emptyStr, "下一项").Y
			if d := yEmpty - yNone; d < gap-0.6 || d > gap+0.6 {
				t.Fatalf("%s 空闭包应创建内容区域：下一项较无 extra 下移 t.Space(1)=%.1f，实际 %.2f", dc.name, gap, d)
			}
			if yStr <= yEmpty+5 {
				t.Fatalf("%s 字符串 extra 应比空内容多出文本高度: string nextY=%.2f empty nextY=%.2f", dc.name, yStr, yEmpty)
			}
			if fexAbsFloat(yEmptyStr-yEmpty) > 0.2 {
				t.Fatalf("%s 空闭包+字符串应抑制字符串并保持与纯空闭包相同区域: %.2f vs %.2f", dc.name, yEmptyStr, yEmpty)
			}
			if none.HasText("字符串EXTRA") || empty.HasText("字符串EXTRA") || emptyStr.HasText("字符串EXTRA") || str.HasText("字符串EXTRA") == false {
				t.Fatalf("%s 空闭包优先抑制字符串，纯字符串路径仍显示: texts none=%v empty=%v emptyStr=%v str=%v", dc.name, none.Texts(), empty.Texts(), emptyStr.Texts(), str.Texts())
			}
			if got := fxField(t, none, "字段").Description; got != "帮助文本" {
				t.Fatalf("%s 无 extra desc=%q", dc.name, got)
			}
			if got := fxField(t, empty, "字段").Description; got != "帮助文本" {
				t.Fatalf("%s 空闭包 desc 应仅帮助（内容/字符串不进入）: %q", dc.name, got)
			}
			if got := fxField(t, emptyStr, "字段").Description; got != "帮助文本" {
				t.Fatalf("%s 空闭包+字符串 desc 应仅帮助（字符串被抑制）: %q", dc.name, got)
			}
			if got := fxField(t, str, "字段").Description; got != "帮助文本\n字符串EXTRA" {
				t.Fatalf("%s 纯字符串旧 desc 应保留: %q", dc.name, got)
			}
		})
	}
}

// ---------- 4) 静态/Dynamic/整 Form 重建：闭包每次构建调用一次，节点更新 ----

func TestFormItemExtraContentCallsOnceAcrossDynamicAndWholeFormRebuild(t *testing.T) {
	t.Run("DynamicFormItem", func(t *testing.T) {
		calls := 0
		stage := ui.NewSignal(0)
		tt := frmMount(t, 660, 340, "", func() {
			ui.Dynamic(func() {
				opts := []ant.FormItemOption{ant.FormItemExtraContent(func() {
					calls++
					ui.Text(fmt.Sprintf("动态内容#%d", calls))
				})}
				if stage.Get() >= 1 {
					opts = append(opts, ant.FormItemHelp("动态帮助"))
				}
				ant.FormItem("字段", func() {
					ant.TextInput(ui.NewSignal("x"), ant.Placeholder("动态内容输入"))
				}, opts...)
			})
		})
		defer tt.Close()
		if calls != 1 || frmTextCount(tt, "动态内容#1") != 1 {
			t.Fatalf("静态构建闭包应调用一次: calls=%d texts=%v", calls, tt.Texts())
		}
		stage.Set(1)
		tt.Frame()
		if calls != 2 || frmTextCount(tt, "动态内容#2") != 1 || tt.HasText("动态内容#1") {
			t.Fatalf("Dynamic FormItem 重建应再调用一次并替换节点: calls=%d texts=%v", calls, tt.Texts())
		}
		if !tt.HasText("动态帮助") {
			t.Fatalf("Dynamic 重建后帮助应显示: texts=%v", tt.Texts())
		}
	})
	t.Run("WholeFormRebuild", func(t *testing.T) {
		calls := 0
		stage := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
				ui.Dynamic(func() {
					help := ""
					if stage.Get() == 1 {
						help = "重建帮助"
					}
					ant.Form(func() {
						opts := []ant.FormItemOption{ant.FormItemExtraContent(func() {
							calls++
							ui.Text(fmt.Sprintf("表单内容#%d", calls))
						})}
						if help != "" {
							opts = append(opts, ant.FormItemHelp(help))
						}
						ant.FormItem("字段", func() {
							ant.TextInput(ui.NewSignal("x"), ant.Placeholder("重建内容输入"))
						}, opts...)
					})
				})
			})
		}, 660, 340)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if calls != 1 || frmTextCount(tt, "表单内容#1") != 1 {
			t.Fatalf("初始整 Form 构建闭包应调用一次: calls=%d texts=%v", calls, tt.Texts())
		}
		stage.Set(1)
		tt.Frame()
		if calls != 2 || frmTextCount(tt, "表单内容#2") != 1 || tt.HasText("表单内容#1") {
			t.Fatalf("整 Form 重建应再调用一次并替换节点: calls=%d texts=%v", calls, tt.Texts())
		}
	})
}

// ---------- 5) 任意节点：不注入弱色/字号/SingleLine，Button/Link/Tag/Row 保持固有样式 ----

func TestFormItemExtraContentArbitraryNodesKeepIntrinsicStyle(t *testing.T) {
	linkClicks := 0
	tt := frmMount(t, 660, 520, "", func() {
		ant.FormItem("字段", func() {
			ant.TextInput(ui.NewSignal("x"), ant.Placeholder("样式输入"))
		}, ant.FormItemExtraContent(func() {
			ui.Text("内容文本")
			ui.Text("自定义二十").Style(s.FontSize(20))
			ant.Button("额外按钮")
			ant.Link("查看链接", "", ant.OnClick(func() { linkClicks++ }))
			ant.Tag("标签")
			ui.Row().Style(s.Gap(8)).Children(func() {
				ant.Button("行内按钮")
			})
		}))
	})
	defer tt.Close()
	// 独立参照：相同主题下的 Button/Link 固有宽高。
	ref := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ant.Button("额外按钮")
			ant.Link("查看链接", "")
		})
	}, 660, 260)
	defer ref.Close()
	ref.Frame()
	btnRef := fcxAccess(t, ref, ui.RoleButton, "额外按钮")
	linkRef := fcxAccess(t, ref, ui.RoleLink, "查看链接")

	field := fxField(t, tt, "字段")
	label := frmFind(t, tt, "字段")
	contentText := frmFind(t, tt, "内容文本")
	styledText := frmFind(t, tt, "自定义二十")
	btn := fcxAccess(t, tt, ui.RoleButton, "额外按钮")
	link := fcxAccess(t, tt, ui.RoleLink, "查看链接")
	inlineBtn := fcxAccess(t, tt, ui.RoleButton, "行内按钮")
	tagRect := frmFind(t, tt, "标签")

	// 默认 Text 保持正常 14 字号行高，而非字符串 extra 的弱色小字(约15.84)。
	if fexAbsFloat(contentText.H-label.H) > 0.6 {
		t.Fatalf("内容默认 Text 不应被注入说明字号/行高: content=%+v label=%+v", contentText, label)
	}
	if styledText.H <= label.H+4 {
		t.Fatalf("调用方自定义 FontSize(20) 不应被覆盖: styled=%+v label=%+v", styledText, label)
	}
	// 内容 Text 保持正文色（非 weak 说明弱色）：最暗像素应接近 label 正文。
	if d, dl := frmDarkest(tt, contentText), frmDarkest(tt, label); d > dl+20 {
		t.Fatalf("内容默认 Text 不应被注入弱色: content darkest=%d label=%d", d, dl)
	}
	if fexAbsFloat(btn.Bounds.W-btnRef.Bounds.W) > 0.5 || fexAbsFloat(btn.Bounds.H-btnRef.Bounds.H) > 0.5 {
		t.Fatalf("Button 应保持固有宽高（不被外层拉伸）: got=%+v ref=%+v", btn.Bounds, btnRef.Bounds)
	}
	if btn.Bounds.W >= 300 {
		t.Fatalf("Button 不应被外层容器拉满宽: %+v", btn.Bounds)
	}
	if fexAbsFloat(link.Bounds.W-linkRef.Bounds.W) > 0.5 || fexAbsFloat(link.Bounds.H-linkRef.Bounds.H) > 0.5 {
		t.Fatalf("Link 应保持固有宽高: got=%+v ref=%+v", link.Bounds, linkRef.Bounds)
	}
	if tagRect.W <= 0 || tagRect.H <= 0 || inlineBtn.Bounds.W >= 300 {
		t.Fatalf("Tag/Row 内 Button 应可见并保持固有宽度: tag=%+v inline=%+v", tagRect, inlineBtn.Bounds)
	}
	if field.Name != "字段" || field.Description != "" {
		t.Fatalf("任意内容不应进入控件名/Description: %+v", field)
	}
	if linkClicks != 0 {
		t.Fatalf("仅渲染不应触发 Link 回调: %d", linkClicks)
	}
}

// ---------- 6) 点击隔离：Button/Link 只触发自身回调，不聚焦输入/校验/提交/改值 ----

func TestFormItemExtraContentClickIsolation(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	btnClicks, linkClicks := 0, 0
	finish, failed, validated := 0, 0, 0
	tt := frmMount(t, 660, 400, "", func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("点击输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "点击必填"}),
			ant.FormItemExtraContent(func() {
				ant.Button("额外按钮", ant.OnClick(func() { btnClicks++ }))
				ant.Link("查看链接", "", ant.OnClick(func() { linkClicks++ }))
			}))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }),
		ant.FormOnFinishFailed(func() { failed++ }),
		ant.FormOnValidateFailed(func([]string) { validated++ }))
	defer tt.Close()

	// 先让输入持有焦点，再点击内容 Button：焦点仅按 Button 自身语义移动。
	if err := tt.Click("字段"); err != nil {
		t.Fatalf("点击字段 label 失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "字段" {
		t.Fatalf("聚焦后焦点应在字段输入: %q", got)
	}
	btn := fcxAccess(t, tt, ui.RoleButton, "额外按钮")
	fcxClickAccess(t, tt, btn)
	if btnClicks != 1 || linkClicks != 0 {
		t.Fatalf("点击内容 Button 应只触发自身回调一次: button=%d link=%d", btnClicks, linkClicks)
	}
	if got := ftxFocusName(tt); got == "字段" || got != "额外按钮" {
		t.Fatalf("点击内容 Button 后焦点不应留在/回到字段输入，而为 Button 自身: %q", got)
	}
	if tt.HasText("点击必填") || inst.GetFieldError("字段") != "" {
		t.Fatalf("点击内容 Button 不应触发行校验: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
	}
	if sig.Peek() != "" || finish != 0 || failed != 0 || validated != 0 {
		t.Fatalf("点击内容 Button 不应改值/提交/校验回调: value=%q finish=%d failed=%d validated=%d", sig.Peek(), finish, failed, validated)
	}

	link := fcxAccess(t, tt, ui.RoleLink, "查看链接")
	fcxClickAccess(t, tt, link)
	if linkClicks != 1 || btnClicks != 1 {
		t.Fatalf("点击内容 Link 应只触发自身回调一次: button=%d link=%d", btnClicks, linkClicks)
	}
	if got := ftxFocusName(tt); got == "字段" {
		t.Fatalf("点击内容 Link 不应聚焦字段输入: %q", got)
	}
	if tt.HasText("点击必填") || inst.GetFieldError("字段") != "" || sig.Peek() != "" || finish != 0 || failed != 0 || validated != 0 {
		t.Fatalf("点击内容 Link 不应触发校验/提交/改值: value=%q finish=%d failed=%d validated=%d err=%q texts=%v", sig.Peek(), finish, failed, validated, inst.GetFieldError("字段"), tt.Texts())
	}
}

// ---------- 7) 读屏/Tab：内容不进入控件名/Description，仅节点自身语义与 Tab 停靠 ----

func TestFormItemExtraContentReadingAndTabSemantics(t *testing.T) {
	t.Run("PlainTextNoExtraTabStop", func(t *testing.T) {
		tt := frmMount(t, 660, 440, "", func() {
			ant.FormItem("字段", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("读屏输入"))
			}, ant.FormItemHelp("字段帮助"), ant.FormItemExtraContent(func() {
				ui.Text("额外文本")
			}))
			ant.FormItem("下一项", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("读屏下一项"))
			})
		})
		defer tt.Close()
		field := fxField(t, tt, "字段")
		if field.Name != "字段" || field.Description != "字段帮助" || strings.Contains(field.Description, "额外文本") {
			t.Fatalf("内容不应进入控件名/Description: %+v", field)
		}
		if got := fcxAccess(t, tt, ui.RoleText, "额外文本"); got.Bounds.W <= 0 {
			t.Fatalf("内容静态文本应按自身语义可访问: %+v", got)
		}
		for _, a := range tt.AccessAll() {
			if a.Bounds.W > 0 && a.Bounds.H > 0 && a.Role == ui.RoleButton {
				t.Fatalf("纯文本内容不应新增按钮/Role: %+v", a)
			}
			if a.Bounds.W > 0 && a.Bounds.H > 0 && a.Focusable && a.Name != "字段" && a.Name != "下一项" {
				t.Fatalf("纯文本内容不应新增焦点停靠: %+v", a)
			}
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段" {
			t.Fatalf("Tab1 应字段输入: %q", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "下一项" {
			t.Fatalf("纯文本内容不应插入 Tab 停靠，Tab2 应下一项输入: %q", got)
		}
	})

	t.Run("CallerButtonIsOwnTabStopAfterInput", func(t *testing.T) {
		tt := frmMount(t, 660, 440, "", func() {
			ant.FormItem("字段", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("读屏按钮输入"))
			}, ant.FormItemExtraContent(func() {
				ant.Button("额外按钮")
			}))
			ant.FormItem("下一项", func() {
				ant.TextInput(ui.NewSignal("x"), ant.Placeholder("读屏按钮下一项"))
			})
		})
		defer tt.Close()
		field := fxField(t, tt, "字段")
		if field.Name != "字段" || field.Description != "" {
			t.Fatalf("Button 内容不应并入控件名/Description: %+v", field)
		}
		btn := fcxAccess(t, tt, ui.RoleButton, "额外按钮")
		if btn.Description != "" {
			t.Fatalf("内容 Button 不应自动获得额外 Description: %+v", btn)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段" {
			t.Fatalf("Tab1 应字段输入: %q", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "额外按钮" {
			t.Fatalf("Tab2 应为调用方 Button 的自身停靠: %q", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "下一项" {
			t.Fatalf("Tab3 应下一项输入: %q", got)
		}
	})
}

// ---------- 8) 三布局 × 标准/紧凑 × 320 窄窗：长内容换行、多子项换行、不溢出 ----

func TestFormItemExtraContentLayoutsAndNarrowWidths(t *testing.T) {
	long := "这是一段很长很长的额外说明内容用来验证窄窗口下能换行且不会横向溢出到窗口之外并且继续多写一些文字"
	for _, dc := range []struct {
		name    string
		density ant.Density
	}{{"Standard", ""}, {"Compact", ant.Compact}} {
		for _, layout := range []struct {
			name string
			k    ant.FormLayoutKind
		}{{"Vertical", ant.FormLayoutVertical}, {"Horizontal", ant.FormLayoutHorizontal}, {"Inline", ant.FormLayoutInline}} {
			t.Run(dc.name+"/"+layout.name, func(t *testing.T) {
				sig := ui.NewSignal("x")
				tt := frmMount(t, 320, 640, dc.density, func() {
					ant.FormItem("布局字段", func() {
						ant.TextInput(sig, ant.Placeholder("布局输入"))
					}, ant.FormItemHelp("布局帮助"), ant.FormItemExtraContent(func() {
						ui.Text(long)
						ui.Row().Style(s.Wrap(true), s.Gap(4)).Children(func() {
							for i := 0; i < 6; i++ {
								ant.Button(fmt.Sprintf("动作%d", i))
							}
						})
					}))
				}, ant.FormLayout(layout.k))
				defer tt.Close()
				input := frmInputByPlaceholder(t, tt, "布局输入")
				help := frmFind(t, tt, "布局帮助")
				lr := frmFind(t, tt, long)
				if lr.X < -0.5 || lr.X+lr.W > 320.5 || lr.W > 288.5 {
					t.Fatalf("%s/%s 320 长内容应换行且不横向溢出: %+v", dc.name, layout.name, lr)
				}
				if lr.H <= 30 {
					t.Fatalf("%s/%s 320 长内容应折成多行（高度>30）: %+v", dc.name, layout.name, lr)
				}
				if lr.Y < help.Y+help.H-0.5 || lr.Y < input.Bounds.Y+input.Bounds.H-0.5 {
					t.Fatalf("%s/%s 内容应排在控件/帮助之后: content=%+v help=%+v input=%+v", dc.name, layout.name, lr, help, input.Bounds)
				}
				ys := map[int]bool{}
				for i := 0; i < 6; i++ {
					name := fmt.Sprintf("动作%d", i)
					b := fcxAccess(t, tt, ui.RoleButton, name)
					if b.Bounds.X < -0.5 || b.Bounds.X+b.Bounds.W > 320.5 {
						t.Fatalf("%s/%s 320 多子项 %s 越出窗口: %+v", dc.name, layout.name, name, b.Bounds)
					}
					if b.Bounds.W >= 288 {
						t.Fatalf("%s/%s 动作按钮不应被拉满宽: %+v", dc.name, layout.name, b.Bounds)
					}
					if fexOverlap(b.Bounds, input.Bounds) || fexOverlap(b.Bounds, lr) {
						t.Fatalf("%s/%s 动作按钮不应与输入/长文本重叠: btn=%+v input=%+v text=%+v", dc.name, layout.name, b.Bounds, input.Bounds, lr)
					}
					ys[int(b.Bounds.Y+0.5)] = true
				}
				if len(ys) < 2 {
					t.Fatalf("%s/%s 六个动作按钮在 320 窄窗应换行成多行: ys=%v", dc.name, layout.name, ys)
				}
			})
		}
	}
}

// ---------- 9) RTL 构建 + 运行期切换：内容镜像、Button 固有宽度与点击仍可用 ----

func TestFormItemExtraContentRTLBuildAndRuntime(t *testing.T) {
	clicks := 0
	build := func(t *testing.T, rtl bool) *ui.Tester {
		t.Helper()
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			col := ui.Column().Style(s.Padding(16), s.Width(s.Fill))
			if rtl {
				col = col.Direction(ui.RightToLeft)
			}
			col.Children(func() {
				ant.Form(func() {
					ant.FormItem("字段", func() {
						ant.TextInput(ui.NewSignal("x"), ant.Placeholder("RTL输入"), ant.AriaLabel("RTL输入控件"))
					}, ant.FormItemExtraContent(func() {
						ant.Button("额外按钮", ant.OnClick(func() { clicks++ }))
					}))
				})
			})
		}, 360, 280)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt
	}
	ltr := build(t, false)
	defer ltr.Close()
	rtl := build(t, true)
	defer rtl.Close()
	bl := fcxAccess(t, ltr, ui.RoleButton, "额外按钮")
	br := fcxAccess(t, rtl, ui.RoleButton, "额外按钮")
	if fexAbsFloat(bl.Bounds.X-16) > 1 {
		t.Fatalf("LTR 内容 Button 应贴内容左缘 x=16: %+v", bl.Bounds)
	}
	if fexAbsFloat((br.Bounds.X+br.Bounds.W)-(360-16)) > 1 {
		t.Fatalf("RTL 构建内容 Button 应镜像贴右缘 344: %+v", br.Bounds)
	}
	if fexAbsFloat(bl.Bounds.W-br.Bounds.W) > 0.5 || fexAbsFloat(bl.Bounds.H-br.Bounds.H) > 0.5 {
		t.Fatalf("RTL 不应改变内容 Button 固有宽高: LTR=%+v RTL=%+v", bl.Bounds, br.Bounds)
	}
	fcxClickAccess(t, rtl, br)
	if clicks != 1 {
		t.Fatalf("RTL 构建内容 Button 应可点击一次: clicks=%d", clicks)
	}

	// 运行期 LTR→RTL：同一 tester 内容镜像，Button 仍可点击。
	run := build(t, false)
	defer run.Close()
	b0 := fcxAccess(t, run, ui.RoleButton, "额外按钮")
	if b0.Bounds.X > 20 {
		t.Fatalf("运行期切换前 Button 应在左侧: %+v", b0.Bounds)
	}
	run.SetDirection(ui.RightToLeft)
	run.Frame()
	run.Frame()
	b1 := fcxAccess(t, run, ui.RoleButton, "额外按钮")
	if fexAbsFloat((b1.Bounds.X+b1.Bounds.W)-(360-16)) > 1 {
		t.Fatalf("运行期 RTL 后内容 Button 应镜像贴右缘: %+v", b1.Bounds)
	}
	fcxClickAccess(t, run, b1)
	if clicks != 2 {
		t.Fatalf("运行期 RTL 后内容 Button 应可点击一次: clicks=%d", clicks)
	}
}

// ---------- 10) 与 Tooltip/Required/Optional/Help/ErrorText/字符串 extra 共存 ----------

func TestFormItemExtraContentCoexistTooltipMarkHelpStaticErrorAndString(t *testing.T) {
	inst := ant.NewFormInstance()
	sigA := ui.NewSignal("okay")
	tt := frmMount(t, 660, 520, "", func() {
		ant.FormItem("共存字段", func() {
			ant.TextInput(sigA, ant.Placeholder("共存输入"))
		}, ant.FormItemValueBinding(sigA.Get, sigA.Set),
			ant.FormItemRules(ant.FormRule{MinLen: 3, Message: "至少三字"}),
			ant.FormItemHelp("共存帮助"), ant.FormItemExtra("字符串应被抑制"), ant.FormItemTooltip("共存提示"),
			ant.FormItemExtraContent(func() { ui.Text("富内容A") }))
		ant.FormItem("静态字段", func() {
			ant.TextInput(ui.NewSignal("x"), ant.Placeholder("静态输入2"))
		}, ant.FormItemRequired(), ant.FormItemErrorText("静态错误"), ant.FormItemExtra("静态字符串应被抑制"),
			ant.FormItemExtraContent(func() { ui.Text("静态内容B") }))
	}, ant.FormController(inst), ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
	defer tt.Close()

	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 {
		t.Fatalf("Optional 标记不应被内容影响（静态字段星号、共存字段可选）: texts=%v", tt.Texts())
	}
	if !tt.HasText("富内容A") || !tt.HasText("静态内容B") || tt.HasText("字符串应被抑制") || tt.HasText("静态字符串应被抑制") {
		t.Fatalf("内容应显示且字符串 extra 被抑制: texts=%v", tt.Texts())
	}
	label, opt := frmFind(t, tt, "共存字段"), frmFind(t, tt, "（可选）")
	btn := ftxButton(t, tt, "共存字段 字段说明")
	colon := frmFind(t, tt, ":")
	if !(label.X+label.W <= opt.X+0.5 && opt.X+opt.W <= btn.Bounds.X+0.5 && btn.Bounds.X+btn.Bounds.W <= colon.X+0.5) {
		t.Fatalf("label→可选→tooltip→冒号顺序不应被内容影响: label=%+v opt=%+v btn=%+v colon=%+v", label, opt, btn.Bounds, colon)
	}
	help, contentA := frmFind(t, tt, "共存帮助"), frmFind(t, tt, "富内容A")
	if contentA.Y < help.Y+help.H-0.5 {
		t.Fatalf("内容应排在帮助之后: help=%+v content=%+v", help, contentA)
	}
	fa := fxField(t, tt, "共存字段")
	if fa.Name != "共存字段" || fa.Description != "共存帮助" || fa.Invalid {
		t.Fatalf("初始控件 Access 不应含内容/字符串/tooltip: %+v", fa)
	}
	fb := frmInputByPlaceholder(t, tt, "静态输入2")
	if fb.Name != "静态字段" || fb.Description != "静态错误" || !fb.Invalid {
		t.Fatalf("静态 ErrorText/Invalid 不应被内容改变: %+v", fb)
	}
	staticErr, contentB := frmFind(t, tt, "静态错误"), frmFind(t, tt, "静态内容B")
	if contentB.Y < staticErr.Y+staticErr.H-0.5 {
		t.Fatalf("静态错误内容应在错误之后: err=%+v content=%+v", staticErr, contentB)
	}

	// 动态错误：help 退场、错误出现；内容保持常驻且仍在错误之后。
	sigA.Set("x")
	fiSettle(tt)
	err := frmFind(t, tt, "至少三字")
	contentA = frmFind(t, tt, "富内容A")
	if tt.HasText("共存帮助") {
		t.Fatalf("错误出现后 help 应隐藏: texts=%v", tt.Texts())
	}
	if contentA.Y < err.Y+err.H-0.5 {
		t.Fatalf("动态错误后内容应仍在错误之后常驻: err=%+v content=%+v", err, contentA)
	}
	fa = fxField(t, tt, "共存字段")
	if !fa.Invalid || fa.Description != "至少三字" || strings.Contains(fa.Description, "富内容A") || strings.Contains(fa.Description, "字符串应被抑制") {
		t.Fatalf("动态错误态 Accessibility 不应包含内容/字符串: %+v", fa)
	}
	if frmTextCount(tt, "*") != 1 || frmTextCount(tt, "（可选）") != 1 || !tt.HasText("静态内容B") {
		t.Fatalf("动态错误不应改变标记/其它字段内容: texts=%v", tt.Texts())
	}
}

// ---------- 11) Disabled / onBlur / 逐项 onChange：内容/回调与校验互不干扰 ----

func TestFormItemExtraContentDisabledOnBlurAndPerItemTrigger(t *testing.T) {
	inst := ant.NewFormInstance()
	sigBlur, sigLive, sigDis := ui.NewSignal(""), ui.NewSignal("x"), ui.NewSignal("d")
	btnClicks := 0
	tt := frmMount(t, 660, 560, "", func() {
		ant.FormItem("失焦", func() {
			ant.TextInput(sigBlur, ant.Placeholder("失焦内容输入"))
		}, ant.FormItemValueBinding(sigBlur.Get, sigBlur.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}),
			ant.FormItemExtraContent(func() {
				ui.Text("失焦内容")
				ant.Button("失焦动作", ant.OnClick(func() { btnClicks++ }))
			}))
		ant.FormItem("实时", func() {
			ant.TextInput(sigLive, ant.Placeholder("实时内容输入"))
		}, ant.FormItemValueBinding(sigLive.Get, sigLive.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}),
			ant.FormItemValidateTriggerOnChange(),
			ant.FormItemExtraContent(func() { ui.Text("实时内容") }))
		ant.FormItem("禁用", func() {
			ant.TextInput(sigDis, ant.Placeholder("禁用内容输入"), ant.Disabled(true))
		}, ant.FormItemValueBinding(sigDis.Get, sigDis.Set),
			ant.FormItemExtraContent(func() {
				ui.Text("禁用内容")
				ant.Button("禁用动作", ant.OnClick(func() { btnClicks++ }))
			}))
	}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
	defer tt.Close()

	for _, s := range []string{"失焦内容", "实时内容", "禁用内容"} {
		if frmTextCount(tt, s) != 1 {
			t.Fatalf("初始内容 %q 应显示一次: texts=%v", s, tt.Texts())
		}
	}
	if tt.HasText("失焦必填") || tt.HasText("实时必填") || inst.GetFieldError("失焦") != "" || inst.GetFieldError("实时") != "" {
		t.Fatalf("初始不应误触发校验: errs=%q/%q texts=%v", inst.GetFieldError("失焦"), inst.GetFieldError("实时"), tt.Texts())
	}
	if dis := frmInputByPlaceholder(t, tt, "禁用内容输入"); !dis.Disabled {
		t.Fatalf("Disabled 字段输入应保持 Disabled Access: %+v", dis)
	}
	// Disabled 字段内容仍显示、Button 仍按自身语义可点击，不触发校验/提交/改值。
	disBtn := fcxAccess(t, tt, ui.RoleButton, "禁用动作")
	fcxClickAccess(t, tt, disBtn)
	if btnClicks != 1 || tt.HasText("失焦必填") || tt.HasText("实时必填") || inst.GetFieldError("失焦") != "" || inst.GetFieldError("实时") != "" {
		t.Fatalf("点击 Disabled 字段内容 Button 应仅触发自身回调且不校验: clicks=%d errs=%q/%q texts=%v", btnClicks, inst.GetFieldError("失焦"), inst.GetFieldError("实时"), tt.Texts())
	}
	if sigDis.Peek() != "d" || frmTextCount(tt, "禁用内容") != 1 {
		t.Fatalf("Disabled 字段内容/值不应变化: value=%q texts=%v", sigDis.Peek(), tt.Texts())
	}

	// onBlur 继承：聚焦失焦字段后移至实时字段 label -> 失焦字段校验失败，内容保持。
	if err := tt.Click("失焦"); err != nil {
		t.Fatalf("点击失焦 label 失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "失焦" {
		t.Fatalf("点击 label 后焦点应在失焦输入: %q", got)
	}
	if tt.HasText("失焦必填") {
		t.Fatalf("仅聚焦不应触发失焦校验: texts=%v", tt.Texts())
	}
	if err := tt.Click("实时"); err != nil {
		t.Fatalf("点击实时 label 失败: %v", err)
	}
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("失焦") != "失焦必填" || !tt.HasText("失焦必填") {
		t.Fatalf("焦点离开失焦字段应触发 onBlur 校验: err=%q texts=%v", inst.GetFieldError("失焦"), tt.Texts())
	}
	if f := frmInputByPlaceholder(t, tt, "失焦内容输入"); !f.Invalid || f.Description != "失焦必填" {
		t.Fatalf("失焦错误态 Invalid/Description 不对: %+v", f)
	}
	if !tt.HasText("失焦内容") || !tt.HasText("实时内容") || !tt.HasText("禁用内容") {
		t.Fatalf("onBlur 校验不应隐藏内容: texts=%v", tt.Texts())
	}

	// Form onBlur 中的逐项 onChange 覆盖：值变化立即显示；内容保持。
	sigLive.Set("")
	tt.Frame()
	fiSettle(tt)
	if !tt.HasText("实时必填") || frmTextCount(tt, "实时必填") != 1 {
		t.Fatalf("逐项 onChange 应实时显示错误: texts=%v", tt.Texts())
	}
	if f := frmInputByPlaceholder(t, tt, "实时内容输入"); !f.Invalid || f.Description != "实时必填" {
		t.Fatalf("实时字段 Invalid/Description 不对: %+v", f)
	}
	if !tt.HasText("失焦内容") || !tt.HasText("实时内容") || !tt.HasText("禁用内容") {
		t.Fatalf("实时错误不应隐藏/改变内容: texts=%v", tt.Texts())
	}

	// onBlur 改值不清旧错；再次真实失焦重算清错，内容始终常驻。
	if !inst.SetFieldValue("失焦", "ok") {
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
	if !tt.HasText("实时必填") || !tt.HasText("失焦内容") || !tt.HasText("实时内容") || !tt.HasText("禁用内容") {
		t.Fatalf("清错不应影响逐项错误/内容常驻: texts=%v", tt.Texts())
	}
	if fxField(t, tt, "实时").Invalid != true {
		t.Fatal("实时字段错误态应保持 Invalid")
	}
}

// ---------- 12) Controller Set/Get/Validate/Reset 与重复 label 不受内容影响 ----

func TestFormItemExtraContentControllerSetGetValidateResetAndDuplicateLabel(t *testing.T) {
	t.Run("ControllerPaths", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		finish, failed := 0, 0
		tt := frmMount(t, 660, 380, "", func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("控制器内容输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "控制器必填"}),
				ant.FormItemExtraContent(func() { ui.Text("控制器内容") }))
		}, ant.FormController(inst),
			ant.FormOnFinish(func() { finish++ }),
			ant.FormOnFinishFailed(func() { failed++ }))
		defer tt.Close()
		inst.Submit()
		tt.Frame()
		fiSettle(tt)
		if finish != 0 || failed != 1 || inst.GetFieldError("字段") != "控制器必填" || !tt.HasText("控制器必填") {
			t.Fatalf("Submit 失败/快照不对: finish=%d failed=%d err=%q texts=%v", finish, failed, inst.GetFieldError("字段"), tt.Texts())
		}
		if !tt.HasText("控制器内容") {
			t.Fatalf("校验失败不应隐藏内容: texts=%v", tt.Texts())
		}
		if f := fxField(t, tt, "字段"); !f.Invalid || f.Description != "控制器必填" {
			t.Fatalf("错误态 Invalid/Description 不应包含内容: %+v", f)
		}
		if !inst.SetFieldValue("字段", "ok") {
			t.Fatal("SetFieldValue 应返回 true")
		}
		if got := inst.GetFieldValue("字段"); got != "ok" {
			t.Fatalf("GetFieldValue=%q", got)
		}
		if errs := inst.ValidateFields(); len(errs) != 0 {
			t.Fatalf("合法值 ValidateFields=%v", errs)
		}
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("字段") != "" || tt.HasText("控制器必填") || !tt.HasText("控制器内容") {
			t.Fatalf("ValidateFields 通过后错误应清且内容保持: err=%q texts=%v", inst.GetFieldError("字段"), tt.Texts())
		}
		inst.ResetFields()
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("字段") != "" || !tt.HasText("控制器内容") || inst.GetFieldValue("字段") != "ok" {
			t.Fatalf("ResetFields 不应清内容/改值: err=%q value=%q texts=%v", inst.GetFieldError("字段"), inst.GetFieldValue("字段"), tt.Texts())
		}
	})

	t.Run("DuplicateLabelKeepsBothContents", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sigA, sigB := ui.NewSignal(""), ui.NewSignal("")
		tt := frmMount(t, 660, 460, "", func() {
			ant.FormItem("重复", func() {
				ant.TextInput(sigA, ant.Placeholder("重复输入甲"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set), ant.FormItemRequired(),
				ant.FormItemExtraContent(func() { ui.Text("重复内容甲") }))
			ant.FormItem("重复", func() {
				ant.TextInput(sigB, ant.Placeholder("重复输入乙"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set), ant.FormItemRequired(),
				ant.FormItemExtraContent(func() { ui.Text("重复内容乙") }))
		}, ant.FormController(inst))
		defer tt.Close()
		inst.Submit()
		tt.Frame()
		fiSettle(tt)
		// 既有重复 label 语义：共享槽位只按最后注册的活动项求值/显示一次；
		// 内容在两字段各自常驻，不受共享槽位影响。
		first := frmInputByPlaceholder(t, tt, "重复输入甲")
		last := frmInputByPlaceholder(t, tt, "重复输入乙")
		if first.Invalid || !last.Invalid || inst.GetFieldError("重复") != "此项为必填项" {
			t.Fatalf("重复 label 既有活动槽 Invalid/错误不对: first=%v last=%v err=%q", first.Invalid, last.Invalid, inst.GetFieldError("重复"))
		}
		if got := frmTextCount(tt, "此项为必填项"); got != 1 {
			t.Fatalf("重复 label 错误只应显示一次: count=%d texts=%v", got, tt.Texts())
		}
		if frmTextCount(tt, "重复内容甲") != 1 || frmTextCount(tt, "重复内容乙") != 1 {
			t.Fatalf("重复 label 两内容应各自常驻: texts=%v", tt.Texts())
		}
		inst.ResetFields()
		tt.Frame()
		fiSettle(tt)
		if inst.GetFieldError("重复") != "" || !tt.HasText("重复内容甲") || !tt.HasText("重复内容乙") {
			t.Fatalf("Reset 后共享错误应清、两内容保持: err=%q texts=%v", inst.GetFieldError("重复"), tt.Texts())
		}
	})
}

// ---------- 13) 动态错误/帮助 100ms 过渡：内容保持常驻，退场曲线与无 extra/字符串 extra 一致 --

func TestFormItemExtraContentExplainExitMotion(t *testing.T) {
	motionTester := func(t *testing.T, help string, withContent bool) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
				ant.Form(func() {
					opts := []ant.FormItemOption{
						ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
					}
					if help != "" {
						opts = append(opts, ant.FormItemHelp(help))
					}
					if withContent {
						opts = append(opts, ant.FormItemExtraContent(func() { ui.Text("常驻内容") }))
					}
					ant.FormItem("字段", func() {
						ant.TextInput(sig, ant.Placeholder("动效输入"))
					}, opts...)
				})
				ui.Text("下方标记")
			})
		}, 660, 420)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}
	type sample struct {
		y       float32
		red     int
		neutral int
		img     *image.RGBA
	}
	take := func(t *testing.T, tt *ui.Tester, below string, band ui.Rect) sample {
		t.Helper()
		return sample{y: fbuxRect(t, tt, below).Y, red: fexRedPixels(tt, band), neutral: fexNeutralDarkPixels(tt, band), img: fexCloneImage(tt.Image())}
	}
	bandBetween := func(field ui.AccessInfo, lower float32, width float32) ui.Rect {
		top := field.Bounds.Y + field.Bounds.H + 8
		return ui.Rect{X: 20, Y: top, W: width, H: lower - top - 1}
	}

	t.Run("ErrorOnlyExitMatchesNoExtra", func(t *testing.T) {
		baseTT, baseSig := motionTester(t, "", false)
		defer baseTT.Close()
		extraTT, extraSig := motionTester(t, "", true)
		defer extraTT.Close()
		baseSig.Set("")
		extraSig.Set("")
		baseTT.Frame()
		extraTT.Frame()
		baseTT.Advance(220 * time.Millisecond)
		baseTT.Frame()
		extraTT.Advance(220 * time.Millisecond)
		extraTT.Frame()
		baseField := fxField(t, baseTT, "字段")
		extraField := fxField(t, extraTT, "字段")
		baseMarkerBefore := fbuxRect(t, baseTT, "下方标记")
		extraBefore := fbuxRect(t, extraTT, "常驻内容")
		baseBand := bandBetween(baseField, baseMarkerBefore.Y, 560)
		extraBand := bandBetween(extraField, extraBefore.Y, 560)

		baseSig.Set("ok")
		baseTT.Frame()
		extraSig.Set("ok")
		extraTT.Frame()
		if !baseTT.FrameRequested() || !extraTT.FrameRequested() {
			t.Fatalf("错误退场首帧应请求动效帧: noExtra=%v content=%v", baseTT.FrameRequested(), extraTT.FrameRequested())
		}
		base0, extra0 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base50, extra50 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base100, extra100 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(80 * time.Millisecond)
		extraTT.Advance(80 * time.Millisecond)
		baseEnd, extraEnd := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)

		for name, s := range map[string]struct{ t0, t50, t100, end sample }{
			"noExtra": {base0, base50, base100, baseEnd}, "content": {extra0, extra50, extra100, extraEnd},
		} {
			if !(s.t0.y > s.end.y+5) || !(s.t0.y >= s.t50.y-0.5) || !(s.t50.y >= s.t100.y-0.5) {
				t.Fatalf("%s 内容/下方标记应随退场高度平滑上移并在 0/50/100ms 处于中间态: %+v", name, s)
			}
		}
		for name, pair := range map[string][2]sample{"t0": {base0, extra0}, "t50": {base50, extra50}, "t100": {base100, extra100}, "end": {baseEnd, extraEnd}} {
			if d := fexAbsFloat((pair[1].y - extraEnd.y) - (pair[0].y - baseEnd.y)); d > 3 {
				t.Fatalf("%s 内容路径位移应与无 extra 下方标记一致（差 %.2f）", name, d)
			}
		}
		if fexBandDiff(base0.img, baseEnd.img, baseBand) <= 100 || fexBandDiff(extra0.img, extraEnd.img, extraBand) <= 100 {
			t.Fatalf("错误退场首帧应仍有退场节点: diff noExtra=%d content=%d",
				fexBandDiff(base0.img, baseEnd.img, baseBand), fexBandDiff(extra0.img, extraEnd.img, extraBand))
		}
		if base0.red <= baseEnd.red+50 || extra0.red <= extraEnd.red+50 {
			t.Fatalf("错误退场首帧红像素应显著高于结束静态值: noExtra=%d→%d content=%d→%d", base0.red, baseEnd.red, extra0.red, extraEnd.red)
		}
		if fexBandDiff(base100.img, baseEnd.img, baseBand) > 2 || fexBandDiff(extra100.img, extraEnd.img, extraBand) > 2 {
			t.Fatalf("错误退场 100ms 应已收尽回结束帧: diff noExtra=%d content=%d",
				fexBandDiff(base100.img, baseEnd.img, baseBand), fexBandDiff(extra100.img, extraEnd.img, extraBand))
		}
		if fxTextCount(extraTT, "常驻内容") != 1 {
			t.Fatalf("错误退场全程内容应常驻一次: count=%d", fxTextCount(extraTT, "常驻内容"))
		}
	})

	t.Run("HelpSwapExitMatchesNoExtra", func(t *testing.T) {
		baseTT, baseSig := motionTester(t, "字段帮助", false)
		defer baseTT.Close()
		extraTT, extraSig := motionTester(t, "字段帮助", true)
		defer extraTT.Close()
		extraBefore := fbuxRect(t, extraTT, "常驻内容")
		baseMarkerBefore := fbuxRect(t, baseTT, "下方标记")
		baseField := fxField(t, baseTT, "字段")
		extraField := fxField(t, extraTT, "字段")
		baseBand := bandBetween(baseField, baseMarkerBefore.Y, 560)
		extraBand := bandBetween(extraField, extraBefore.Y, 560)

		baseSig.Set("")
		baseTT.Frame()
		extraSig.Set("")
		extraTT.Frame()
		if !baseTT.FrameRequested() || !extraTT.FrameRequested() {
			t.Fatalf("错误出现/帮助退场首帧应请求动效帧: noExtra=%v content=%v", baseTT.FrameRequested(), extraTT.FrameRequested())
		}
		if baseTT.HasText("字段帮助") || extraTT.HasText("字段帮助") || !baseTT.HasText("字段必填") || !extraTT.HasText("字段必填") {
			t.Fatalf("错误出现时 help 应退出、错误可读: base=%v content=%v", baseTT.Texts(), extraTT.Texts())
		}
		base0, extra0 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base50, extra50 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(50 * time.Millisecond)
		extraTT.Advance(50 * time.Millisecond)
		base100, extra100 := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)
		baseTT.Advance(80 * time.Millisecond)
		extraTT.Advance(80 * time.Millisecond)
		baseEnd, extraEnd := take(t, baseTT, "下方标记", baseBand), take(t, extraTT, "常驻内容", extraBand)

		for name, s := range map[string]struct{ t0, t50, t100, end sample }{
			"noExtra": {base0, base50, base100, baseEnd}, "content": {extra0, extra50, extra100, extraEnd},
		} {
			band := baseBand
			if name == "content" {
				band = extraBand
			}
			if s.t0.neutral <= s.end.neutral+50 {
				t.Fatalf("%s 帮助退场首帧影子灰像素应显著高于结束静态值: t0=%d end=%d", name, s.t0.neutral, s.end.neutral)
			}
			if fexBandDiff(s.t0.img, s.end.img, band) <= fexBandDiff(s.t50.img, s.end.img, band) {
				t.Fatalf("%s 帮助退场首帧像素差应大于 50ms: %d vs %d", name, fexBandDiff(s.t0.img, s.end.img, band), fexBandDiff(s.t50.img, s.end.img, band))
			}
			if fexBandDiff(s.t100.img, s.end.img, band) > 2 {
				t.Fatalf("%s 帮助退场/错误入场 100ms 应已落定: diff=%d", name, fexBandDiff(s.t100.img, s.end.img, band))
			}
		}
		if baseEnd.red <= 0 || extraEnd.red <= 0 {
			t.Fatalf("错误入场落定应有红像素: noExtra=%d content=%d", baseEnd.red, extraEnd.red)
		}
		if fxTextCount(extraTT, "常驻内容") != 1 {
			t.Fatalf("帮助退场/错误入场后内容应仍常驻一次: count=%d", fxTextCount(extraTT, "常驻内容"))
		}
		for name, pair := range map[string][2]sample{"t0": {base0, extra0}, "t50": {base50, extra50}, "t100": {base100, extra100}, "end": {baseEnd, extraEnd}} {
			if d := fexAbsFloat((pair[1].y - extraEnd.y) - (pair[0].y - baseEnd.y)); d > 3 {
				t.Fatalf("%s 内容路径位移应与无 extra 下方标记一致（差 %.2f）", name, d)
			}
		}
	})
}

// ---------- 14) 亮暗 × 标准/紧凑主题重建：内容仍显示、固有样式保持、每次重建一次 --------

func TestFormItemExtraContentThemeDensityRebuild(t *testing.T) {
	stage := ui.NewSignal(0)
	calls := 0
	tt := frmMount(t, 660, 360, "", func() {
		ui.Dynamic(func() {
			var tok *ant.AntToken
			switch stage.Get() {
			case 1:
				tok = ant.Light(ant.WithDensity(ant.Compact))
			case 2:
				tok = ant.Dark()
			case 3:
				tok = ant.Dark(ant.WithDensity(ant.Compact))
			default:
				tok = ant.Light()
			}
			ant.Sub(tok).Children(func() {
				ant.FormItem("字段", func() {
					ant.TextInput(ui.NewSignal("x"), ant.Placeholder("主题内容输入"))
				}, ant.FormItemExtraContent(func() {
					calls++
					ui.Text(fmt.Sprintf("主题内容#%d", calls))
					ant.Button("主题按钮")
				}))
			})
		})
	}, ant.FormLayout(ant.FormLayoutVertical))
	defer tt.Close()
	check := func(t *testing.T, name string) {
		t.Helper()
		if frmTextCount(tt, fmt.Sprintf("主题内容#%d", calls)) != 1 {
			t.Fatalf("%s 主题重建后应显示新内容节点#%d: calls=%d texts=%v", name, calls, calls, tt.Texts())
		}
		if b := fcxAccess(t, tt, ui.RoleButton, "主题按钮"); b.Bounds.W >= 300 || b.Bounds.W <= 0 {
			t.Fatalf("%s 主题重建后内容 Button 应保持固有宽度: %+v", name, b.Bounds)
		}
		if f := fxField(t, tt, "字段"); f.Name != "字段" || f.Description != "" {
			t.Fatalf("%s 主题重建后内容不应进入控件 Access: %+v", name, f)
		}
	}
	check(t, "LightStandard")
	for i, name := range []string{"LightCompact", "DarkStandard", "DarkCompact"} {
		stage.Set(i + 1)
		tt.Frame()
		check(t, name)
	}
	if calls != 4 {
		t.Fatalf("亮/暗 × 标准/紧凑四次主题重建闭包应共调用 4 次: calls=%d", calls)
	}
}

// ---------- 15) R23 R21-01 焦点环像素回归：裁剪槽不得裁掉内容内 Button 四边环 ----

// TestFormItemExtraContentFocusRingVisibleNotClipped 对标准/紧凑 × LTR/RTL 四组
// 布局比较：额外内容内 Button 聚焦后的 rect 内/四边差异像素，与同窗独立 Button
// （无祖先 Clip）聚焦参照逐边一致，四边均有环；另一 Button 聚焦时未聚焦的额外
// Button 区域无任何变化（无环）。基线与两个聚焦态使用同构、独立的新 Tester。
func TestFormItemExtraContentFocusRingVisibleNotClipped(t *testing.T) {
	for _, dc := range []struct {
		name    string
		density ant.Density
		rtl     bool
	}{
		{"Standard/LTR", "", false},
		{"Compact/LTR", ant.Compact, false},
		{"Standard/RTL", "", true},
		{"Compact/RTL", ant.Compact, true},
	} {
		t.Run(dc.name, func(t *testing.T) {
			build := func(t *testing.T) *ui.Tester {
				t.Helper()
				tt := ui.NewTester(func() {
					ant.Apply(ant.Light(ant.WithDensity(dc.density)))
					col := ui.Column().Style(s.Padding(16), s.Width(s.Fill), s.Gap(12))
					if dc.rtl {
						col = col.Direction(ui.RightToLeft)
					}
					col.Children(func() {
						ant.Form(func() {
							ant.FormItem("字段", func() {
								ant.TextInput(ui.NewSignal("x"), ant.Placeholder("环输入"))
							}, ant.FormItemExtraContent(func() {
								ant.Button("额外按钮")
							}))
						})
						ui.Row().Style(s.Width(s.Fill)).Children(func() {
							ant.Button("独立按钮")
						})
					})
				}, 660, 360)
				tt.SetLocale("zh-Hans")
				tt.Frame()
				return tt
			}
			plain := build(t)
			defer plain.Close()
			extraPlain := fcxAccess(t, plain, ui.RoleButton, "额外按钮")
			refPlain := fcxAccess(t, plain, ui.RoleButton, "独立按钮")

			focusedExtra := build(t)
			defer focusedExtra.Close()
			if err := focusedExtra.Focus("额外按钮"); err != nil {
				t.Fatalf("聚焦额外按钮失败: %v", err)
			}
			focusedExtra.Frame()
			extra := fcxAccess(t, focusedExtra, ui.RoleButton, "额外按钮")
			if fexAbsFloat(extra.Bounds.X-extraPlain.Bounds.X) > 0.5 || fexAbsFloat(extra.Bounds.Y-extraPlain.Bounds.Y) > 0.5 ||
				fexAbsFloat(extra.Bounds.W-extraPlain.Bounds.W) > 0.5 || fexAbsFloat(extra.Bounds.H-extraPlain.Bounds.H) > 0.5 {
				t.Fatalf("聚焦不应改变额外 Button 布局: before=%+v after=%+v", extraPlain.Bounds, extra.Bounds)
			}
			ringExtra := fcxRing(focusedExtra, plain, extra.Bounds, 6)

			focusedRef := build(t)
			defer focusedRef.Close()
			if err := focusedRef.Focus("独立按钮"); err != nil {
				t.Fatalf("聚焦独立按钮失败: %v", err)
			}
			focusedRef.Frame()
			ref := fcxAccess(t, focusedRef, ui.RoleButton, "独立按钮")
			if fexAbsFloat(ref.Bounds.X-refPlain.Bounds.X) > 0.5 || fexAbsFloat(ref.Bounds.Y-refPlain.Bounds.Y) > 0.5 ||
				fexAbsFloat(ref.Bounds.W-refPlain.Bounds.W) > 0.5 || fexAbsFloat(ref.Bounds.H-refPlain.Bounds.H) > 0.5 {
				t.Fatalf("聚焦不应改变独立 Button 布局: before=%+v after=%+v", refPlain.Bounds, ref.Bounds)
			}
			ringRef := fcxRing(focusedRef, plain, ref.Bounds, 6)
			t.Logf("%s extraRect=%+v extraRing=%+v refRect=%+v refRing=%+v", dc.name, extra.Bounds, ringExtra, ref.Bounds, ringRef)

			for _, side := range []struct {
				name      string
				got, want int
			}{
				{"left", ringExtra.left, ringRef.left},
				{"right", ringExtra.right, ringRef.right},
				{"top", ringExtra.top, ringRef.top},
				{"bottom", ringExtra.bottom, ringRef.bottom},
				{"inside", ringExtra.inside, ringRef.inside},
				{"outside", ringExtra.outside, ringRef.outside},
			} {
				fcxRingNear(t, dc.name+" 额外 Button 焦点环 "+side.name, side.got, side.want)
			}
			if ringExtra.left <= 0 || ringExtra.right <= 0 || ringExtra.top <= 0 || ringExtra.bottom <= 0 {
				t.Fatalf("%s 额外 Button 焦点环应四边完整可见: ring=%+v（独立参照=%+v）", dc.name, ringExtra, ringRef)
			}
			if ringRef.left <= 0 || ringRef.right <= 0 || ringRef.top <= 0 || ringRef.bottom <= 0 {
				t.Fatalf("%s 独立参照 Button 焦点环无效: ring=%+v", dc.name, ringRef)
			}
			// 独立参照 Button 聚焦时，额外 Button 未聚焦，其 rect/环带应无变化。
			ringUnfocused := fcxRing(focusedRef, plain, extra.Bounds, 6)
			if ringUnfocused.inside != 0 || ringUnfocused.outside != 0 {
				t.Fatalf("%s 未聚焦额外 Button 不应出现焦点环/样式变化: ring=%+v", dc.name, ringUnfocused)
			}
		})
	}
}

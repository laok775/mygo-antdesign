package ant_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// ---------- helpers (ftx prefix; reuse fi*/fx*/fbt*/fex*/fbux* from existing tests) ----------

func ftxButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == name && a.Bounds.W > 0 && a.Bounds.H > 0 {
			return a
		}
	}
	var got []string
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Bounds.W > 0 && a.Bounds.H > 0 {
			got = append(got, a.Name)
		}
	}
	t.Fatalf("未找到可见 RoleButton %q（现有按钮=%v）", name, got)
	return ui.AccessInfo{}
}

func ftxButtonCount(tt *ui.Tester) int {
	n := 0
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton && a.Bounds.W > 0 && a.Bounds.H > 0 {
			n++
		}
	}
	return n
}

func ftxFocusName(tt *ui.Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return a.Name
		}
	}
	return ""
}

func ftxCenter(a ui.AccessInfo) ui.Point {
	return ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2}
}

func ftxHover(tt *ui.Tester, a ui.AccessInfo, wait time.Duration) {
	tt.MoveTo(ftxCenter(a))
	tt.Advance(wait)
	tt.Frame()
}

// 默认/空串/纯空白 FormItemTooltip：初始与错误状态整图逐像素与旧 FormItem 一致，
// 无 RoleButton/新增节点/Tab 停靠；控制 Description 保持旧帮助+额外说明文本。
func TestFormItemTooltipDefaultEmptyWhitespacePixelsUnchanged(t *testing.T) {
	build := func(extraOpts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
		t.Helper()
		sig := ui.NewSignal("x")
		opts := []ant.FormItemOption{
			ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("帮助说明"),
			ant.FormItemExtra("补充说明"),
		}
		opts = append(opts, extraOpts...)
		tt := fiMount(t, 360, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, opts...)
		})
		tt.SetLocale("zh-Hans")
		tt.Frame()
		return tt, sig
	}
	legacy, sigLegacy := build()
	defer legacy.Close()
	empty, sigEmpty := build(ant.FormItemTooltip(""))
	defer empty.Close()
	ws, sigWS := build(ant.FormItemTooltip(" \t\n "))
	defer ws.Close()

	if !fiSamePixels(legacy.Image(), empty.Image()) || !fiSamePixels(legacy.Image(), ws.Image()) {
		t.Fatal("Tooltip 为空/纯空白时初始画面应与旧 FormItem 逐像素一致")
	}
	if len(legacy.Texts()) != len(empty.Texts()) || len(legacy.Texts()) != len(ws.Texts()) ||
		len(legacy.AccessAll()) != len(empty.AccessAll()) || len(legacy.AccessAll()) != len(ws.AccessAll()) {
		t.Fatalf("空 tooltip 不应新增文本/可访问节点: texts=%v/%v access=%d/%d",
			legacy.Texts(), empty.Texts(), len(legacy.AccessAll()), len(empty.AccessAll()))
	}
	for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
		if n := ftxButtonCount(tt); n != 0 {
			t.Fatalf("%s 空 tooltip 不应渲染 icon RoleButton: count=%d", name, n)
		}
		if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n补充说明" || fa.Invalid {
			t.Fatalf("%s 初始 Access 不对: Invalid=%v Description=%q", name, fa.Invalid, fa.Description)
		}
		// 无 tooltip 时 Tab 第一站仍是输入控件（没有新增停靠）。
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段" {
			t.Fatalf("%s 空 tooltip 不应新增 Tab 停靠: firstFocus=%q", name, got)
		}
	}

	sigLegacy.Set("")
	sigEmpty.Set("")
	sigWS.Set("")
	fiSettle(legacy)
	fiSettle(empty)
	fiSettle(ws)
	if !fiSamePixels(legacy.Image(), empty.Image()) || !fiSamePixels(legacy.Image(), ws.Image()) {
		t.Fatal("Tooltip 为空/纯空白时错误状态画面应与旧 FormItem 逐像素一致")
	}
	for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": empty, "whitespace": ws} {
		fa := fxField(t, tt, "字段")
		if !fa.Invalid || fa.Description != "字段必填\n补充说明" || ftxButtonCount(tt) != 0 {
			t.Fatalf("%s 错误状态 Access 不对: Invalid=%v Description=%q buttons=%d",
				name, fa.Invalid, fa.Description, ftxButtonCount(tt))
		}
	}
}

// 有效 tooltip：icon 在 label 文本之后、星号之后、输入控件之前；尺寸/弱色；
// Tab 顺序为输入控件 → 图标 → 下一字段；按钮 Name/Description 与控件分离。
func TestFormItemTooltipVisualGeometryAndTabOrder(t *testing.T) {
	sigName, sigMail, sigReq := ui.NewSignal("a"), ui.NewSignal("b"), ui.NewSignal("c")
	tt := fiMount(t, 460, func() {
		ant.FormItem("用户名", func() {
			ant.TextInput(sigName, ant.Placeholder("用户名输入"))
		}, ant.FormItemValueBinding(sigName.Get, sigName.Set),
			ant.FormItemRequired(), ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
			ant.FormItemTooltip("用户名说明"))
		ant.FormItem("必填项", func() {
			ant.TextInput(sigReq, ant.Placeholder("必填输入"))
		}, ant.FormItemRequired(), ant.FormItemTooltip("必填项说明"))
		ant.FormItem("邮箱", func() {
			ant.TextInput(sigMail, ant.Placeholder("邮箱输入"))
		}, ant.FormItemValueBinding(sigMail.Get, sigMail.Set))
	})
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	label := fexRect(t, tt, "用户名")
	star := fexRect(t, tt, "*")
	btn := ftxButton(t, tt, "用户名 字段说明")
	field := fxField(t, tt, "用户名")
	help := fexRect(t, tt, "帮助说明")
	extra := fexRect(t, tt, "补充说明")

	if !(star.X < label.X) || !(label.X+label.W <= btn.Bounds.X+0.5) {
		t.Fatalf("视觉顺序应为 星号→label→icon: star=%+v label=%+v btn=%+v", star, label, btn.Bounds)
	}
	if btn.Bounds.W < 14 || btn.Bounds.H < 14 || btn.Bounds.W > 22 || btn.Bounds.H > 22 {
		t.Fatalf("tooltip icon 按钮尺寸应约一说明行/16：%+v", btn.Bounds)
	}
	if fexAbsFloat((btn.Bounds.Y+btn.Bounds.H/2)-(label.Y+label.H/2)) > 2 {
		t.Fatalf("icon 应与 label 文本垂直居中对齐: label=%+v btn=%+v", label, btn.Bounds)
	}
	if btn.Bounds.Y+btn.Bounds.H > field.Bounds.Y+0.5 {
		t.Fatalf("icon 应位于输入控件上方（label 行）: btn=%+v field=%+v", btn.Bounds, field.Bounds)
	}
	if fexOverlap(btn.Bounds, field.Bounds) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) || fexOverlap(btn.Bounds, label) || fexOverlap(btn.Bounds, star) {
		t.Fatalf("icon 不应与 label/星号/控件/help/extra 重叠: btn=%+v field=%+v help=%+v extra=%+v", btn.Bounds, field.Bounds, help, extra)
	}
	if help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
		t.Fatalf("help 应在 extra 之前且不重叠: help=%+v extra=%+v", help, extra)
	}
	// 弱色（非白/非纯黑主文本；弱说明/图标色）——仅锁明显可绘且偏弱。
	if d := fexDarkest(tt, btn.Bounds); d < 100 || d > 700 {
		t.Fatalf("tooltip icon 应绘制为主题弱色而非不可见/纯黑: darkestSum=%d", d)
	}
	if fa := fxField(t, tt, "用户名"); fa.Name != "用户名" || fa.Description != "帮助说明\n补充说明" || fa.Invalid {
		t.Fatalf("控件名/Description 不应含 tooltip 文案/名称: Name=%q Description=%q", fa.Name, fa.Description)
	}
	if btn.Name != "用户名 字段说明" || btn.Description != "用户名说明" {
		t.Fatalf("tooltip 按钮 Access 不对: Name=%q Description=%q", btn.Name, btn.Description)
	}
	if tt.HasText("用户名说明") || tt.HasText(":") {
		t.Fatalf("初始不应显示提示/纵向布局不应有冒号: texts=%v", tt.Texts())
	}

	// Tab 顺序：输入控件 → label 后图标 → 下一字段输入控件；焦点图标时提示立即显示。
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "用户名" {
		t.Fatalf("Tab1 应聚焦输入控件（而非 label 行图标）: focus=%q", got)
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "用户名 字段说明" {
		t.Fatalf("Tab2 应聚焦 tooltip 图标按钮: focus=%q", got)
	}
	if !tt.HasText("用户名说明") {
		t.Fatalf("键盘聚焦图标应立即显示 tooltip: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "必填项" {
		t.Fatalf("Tab3 应进入下一字段输入控件: focus=%q", got)
	}
	if tt.HasText("用户名说明") {
		t.Fatal("焦点离开图标后 tooltip 应隐藏")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if got := ftxFocusName(tt); got != "用户名 字段说明" || !tt.HasText("用户名说明") {
		t.Fatalf("ShiftTab 回到图标应重新显示提示: focus=%q texts=%v", got, tt.Texts())
	}

	// 第二个 Required 字段：星号在 label 前，icon 在星号+label 后。
	star2 := fexRect(t, tt, "*") // 第一个星号（用户名）；必填项星号在其后
	_ = star2
	lb2 := fbuxRect(t, tt, "必填项")
	b2 := ftxButton(t, tt, "必填项 字段说明")
	if !(b2.Bounds.X > lb2.X+lb2.W) || b2.Description != "必填项说明" {
		t.Fatalf("第二字段图标应在 label 后: label=%+v btn=%+v", lb2, b2.Bounds)
	}
}

// 键盘聚焦立即显示/Esc 隐藏且焦点留在图标、焦点离开再回来恢复；窗口失焦隐藏。
func TestFormItemTooltipKeyboardFocusEsc(t *testing.T) {
	sig := ui.NewSignal("")
	var finish, finishFailed int
	tt := fiMount(t, 360, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
			ant.FormItemTooltip("这是字段说明"))
	}, ant.FormOnFinish(func() { finish++ }), ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "字段 字段说明")
	if tt.HasText("这是字段说明") {
		t.Fatal("初始不应显示 tooltip")
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "字段" {
		t.Fatalf("Tab1 应聚焦输入: %q", got)
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "字段 字段说明" {
		t.Fatalf("Tab2 应聚焦图标: %q", got)
	}
	if !tt.HasText("这是字段说明") {
		t.Fatalf("Tab 聚焦图标应立即显示 tooltip（键盘提示）: texts=%v", tt.Texts())
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("这是字段说明") || ftxFocusName(tt) != "字段 字段说明" {
		t.Fatalf("等待后提示应保持且焦点仍在按钮: focus=%q texts=%v", ftxFocusName(tt), tt.Texts())
	}

	// Esc：隐藏，焦点不丢/不归还到别处（仍在按钮），不触发校验/提交/值变化。
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("这是字段说明") {
		t.Fatal("Esc 应隐藏 tooltip")
	}
	if got := ftxFocusName(tt); got != "字段 字段说明" {
		t.Fatalf("Esc 后焦点应留在图标按钮: %q", got)
	}
	if sig.Peek() != "" || finish != 0 || finishFailed != 0 {
		t.Fatalf("Esc 不应改值/提交: sig=%q finish=%d failed=%d", sig.Peek(), finish, finishFailed)
	}

	// 焦点离开图标（Tab 走）→ 提示隐藏；ShiftTab 回来 → 重新立即显示。
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got == "字段 字段说明" {
		t.Fatalf("Tab 应离开图标: focus=%q", got)
	}
	if tt.HasText("这是字段说明") {
		t.Fatal("焦点离开图标后 tooltip 应隐藏")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if got := ftxFocusName(tt); got != "字段 字段说明" || !tt.HasText("这是字段说明") {
		t.Fatalf("ShiftTab 回到图标应恢复提示: focus=%q texts=%v", got, tt.Texts())
	}

	// 窗口失焦：焦点丢失时提示隐藏。
	tt.SetFocused(false)
	tt.Frame()
	if tt.HasText("这是字段说明") {
		t.Fatal("窗口失焦后 tooltip 应隐藏")
	}
	if got := ftxFocusName(tt); got == "字段 字段说明" {
		t.Fatalf("窗口失焦后焦点不应仍在图标: %q", got)
	}
	tt.SetFocused(true)
	tt.Frame()

	// 图标仍存在（不因失焦/重建消失），焦点回来后再 Tab 可到达。
	_ = btn
}

// 悬停延迟显示（antd 对齐 100ms）、指针离开隐藏、点击图标后提示中止且不改值/提交；
// 焦点通过标签点击回到输入控件后，重新悬停可恢复。
func TestFormItemTooltipHoverDelayAndPointerLeave(t *testing.T) {
	sig := ui.NewSignal("x")
	var finish, finishFailed int
	tt := fiMount(t, 360, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
			ant.FormItemTooltip("悬停提示"))
	}, ant.FormOnFinish(func() { finish++ }), ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "字段 字段说明")
	if tt.HasText("悬停提示") {
		t.Fatal("悬停前不应显示 tooltip")
	}
	center := ftxCenter(btn)
	tt.MoveTo(center)
	seenAt := time.Duration(0)
	for frame := 1; frame <= 16; frame++ {
		if tt.HasText("悬停提示") {
			seenAt = time.Duration(frame) * 16 * time.Millisecond
			break
		}
		tt.Frame()
	}
	if seenAt == 0 {
		t.Fatal("悬停 256ms 内仍未显示 tooltip")
	}
	if seenAt < 80*time.Millisecond || seenAt > 160*time.Millisecond {
		t.Fatalf("悬停显示延迟=%v，want 约 100ms（80–160ms 含帧量化）", seenAt)
	}
	if got := ftxFocusName(tt); got != "" {
		t.Fatalf("悬停显示提示不应抢/改变键盘焦点: focus=%q", got)
	}
	if sig.Peek() != "x" || finish != 0 || finishFailed != 0 {
		t.Fatalf("悬停不应改值/提交: sig=%q", sig.Peek())
	}

	// 指针离开隐藏。
	tt.MoveTo(ui.Point{X: 620, Y: 340})
	tt.Frame()
	if tt.HasText("悬停提示") {
		t.Fatal("指针离开图标后 tooltip 应隐藏")
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if tt.HasText("悬停提示") {
		t.Fatal("指针离开后等待仍不应显示 tooltip")
	}

	// 再悬停 → 显示；点击图标（press）中止提示，焦点落按钮但不聚焦输入，不改值/不校验。
	ftxHover(tt, btn, 200*time.Millisecond)
	if !tt.HasText("悬停提示") {
		t.Fatal("再次悬停应显示 tooltip")
	}
	tt.ClickAt(center)
	tt.Frame()
	if tt.HasText("悬停提示") {
		t.Fatal("点击图标（press）应隐藏当前 tooltip")
	}
	if ftxFocusName(tt) != "字段 字段说明" {
		t.Fatalf("点击图标后焦点应在图标而非输入控件: focus=%q", ftxFocusName(tt))
	}
	if sig.Peek() != "x" || finish != 0 || finishFailed != 0 {
		t.Fatalf("点击图标不应改值/提交: sig=%q finish=%d failed=%d", sig.Peek(), finish, finishFailed)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if tt.HasText("悬停提示") {
		t.Fatal("press 中止后指针仍停图标上不应自行重新弹出")
	}

	// 点击 label 文本 → 焦点回到输入控件；移开指针再悬停 → 提示可恢复。
	if err := tt.Click("字段"); err != nil {
		t.Fatalf("点击 label 文本失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "字段" {
		t.Fatalf("点击 label 文本应聚焦输入控件: focus=%q", got)
	}
	tt.MoveTo(ui.Point{X: 620, Y: 340})
	tt.Frame()
	ftxHover(tt, btn, 200*time.Millisecond)
	if !tt.HasText("悬停提示") {
		t.Fatalf("焦点回输入后指针重新悬停应恢复 tooltip: texts=%v", tt.Texts())
	}
}

// 点击图标/Enter/Space 不触发校验/提交/值变化，不聚焦输入控件；点击 label 文本
// 仍聚焦控件；错误/help/extra 与控件 Description 不变。
func TestFormItemTooltipClickIsolationAndLabelClick(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	var finish, finishFailed int
	tt := fiMount(t, 360, func() {
		ant.FormItem("字段", func() {
			ant.TextInput(sig, ant.Placeholder("字段输入"))
		}, ant.FormItemValueBinding(sig.Get, sig.Set),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
			ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
			ant.FormItemTooltip("点击提示"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }), ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "字段 字段说明")
	center := ftxCenter(btn)
	tt.ClickAt(center)
	tt.Frame()
	if got := ftxFocusName(tt); got != "字段 字段说明" {
		t.Fatalf("点击图标后焦点应在图标按钮: %q", got)
	}
	if inst.GetFieldError("字段") != "" || inst.GetFieldValue("字段") != "" || sig.Peek() != "" {
		t.Fatalf("点击图标不应触发校验/改值: err=%q val=%q sig=%q", inst.GetFieldError("字段"), inst.GetFieldValue("字段"), sig.Peek())
	}
	if tt.HasText("字段必填") || finish != 0 || finishFailed != 0 {
		t.Fatalf("点击图标不应触发 Required/提交: texts=%v finish=%d failed=%d", tt.Texts(), finish, finishFailed)
	}
	if !tt.HasText("帮助说明") || !tt.HasText("补充说明") ||
		fxField(t, tt, "字段").Description != "帮助说明\n补充说明" {
		t.Fatalf("点击图标不应改变 help/extra/Description: texts=%v desc=%q", tt.Texts(), fxField(t, tt, "字段").Description)
	}

	// Enter/Space 在图标上：不提交/校验/改值，焦点保持，提示不会常驻可见文本。
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Key(0, key)
		tt.Frame()
		if inst.GetFieldError("字段") != "" || sig.Peek() != "" || finish != 0 || finishFailed != 0 {
			t.Fatalf("图标上 %v 不应触发校验/提交/改值: err=%q sig=%q", key, inst.GetFieldError("字段"), sig.Peek())
		}
		if got := ftxFocusName(tt); got != "字段 字段说明" {
			t.Fatalf("图标上 %v 后焦点应仍在图标: %q", key, got)
		}
	}

	// 点击 label 文本：焦点回输入控件，仍不触发值变化/校验（未改值）；提示不显示。
	if err := tt.Click("字段"); err != nil {
		t.Fatalf("点击 label 文本失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got != "字段" {
		t.Fatalf("点击 label 文本应聚焦输入控件: focus=%q", got)
	}
	if tt.HasText("点击提示") || tt.HasText("字段必填") || sig.Peek() != "" {
		t.Fatalf("点击 label 文本后不应显示提示/错误或改值: texts=%v", tt.Texts())
	}
	// 从输入点回图标：输入未改动、默认 onChange 不校验；回到图标仍无错误。
	tt.ClickAt(center)
	tt.Frame()
	if got := ftxFocusName(tt); got != "字段 字段说明" || inst.GetFieldError("字段") != "" || tt.HasText("字段必填") {
		t.Fatalf("再次点图标不应触发校验: focus=%q err=%q texts=%v", got, inst.GetFieldError("字段"), tt.Texts())
	}
}

// 重复传 FormItemTooltip 最后者生效（nil 忽略）；空串/纯空白清除后回到旧 FormItem
// 像素/节点/Tab 顺序，Description 仍只有 help+extra。
func TestFormItemTooltipOptionLastWinsAndClearing(t *testing.T) {
	t.Run("LastWinsIgnoresNil", func(t *testing.T) {
		var nilOpt ant.FormItemOption
		sig := ui.NewSignal("x")
		tt := fiMount(t, 360, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
				ant.FormItemTooltip("第一版提示"), nilOpt, ant.FormItemTooltip("第二版提示"), nilOpt)
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		btn := ftxButton(t, tt, "字段 字段说明")
		if btn.Description != "第二版提示" || ftxButtonCount(tt) != 1 {
			t.Fatalf("最后者应生效且只有一个图标: desc=%q buttons=%d", btn.Description, ftxButtonCount(tt))
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段" {
			t.Fatalf("Tab1 应输入控件: %q", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段 字段说明" {
			t.Fatalf("Tab2 应图标: %q", got)
		}
		if !tt.HasText("第二版提示") || tt.HasText("第一版提示") {
			t.Fatalf("应只显示最后版提示: texts=%v", tt.Texts())
		}
		if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n补充说明" {
			t.Fatalf("控件 Description 不应含 tooltip: %q", fa.Description)
		}
	})

	t.Run("EmptyOrWhitespaceClearsToLegacyPixels", func(t *testing.T) {
		build := func(extraOpts ...ant.FormItemOption) (*ui.Tester, *ui.Signal[string]) {
			t.Helper()
			sig := ui.NewSignal("x")
			opts := []ant.FormItemOption{
				ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
				ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
			}
			opts = append(opts, extraOpts...)
			tt := fiMount(t, 360, func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, opts...)
			})
			tt.SetLocale("zh-Hans")
			tt.Frame()
			return tt, sig
		}
		legacy, sigLegacy := build()
		defer legacy.Close()
		clearedEmpty, sigEmpty := build(ant.FormItemTooltip("第一版提示"), ant.FormItemTooltip(""))
		defer clearedEmpty.Close()
		clearedWS, sigWS := build(ant.FormItemTooltip("第一版提示"), ant.FormItemTooltip(" \t\n "))
		defer clearedWS.Close()

		if !fiSamePixels(legacy.Image(), clearedEmpty.Image()) || !fiSamePixels(legacy.Image(), clearedWS.Image()) {
			t.Fatal("Tooltip 先设后清空/清空白时初始画面应与无 tooltip 旧 FormItem 逐像素一致")
		}
		for name, tt := range map[string]*ui.Tester{"legacy": legacy, "empty": clearedEmpty, "ws": clearedWS} {
			if ftxButtonCount(tt) != 0 {
				t.Fatalf("%s 清空后不应残留图标按钮", name)
			}
			tt.Key(0, ui.KeyTab)
			if got := ftxFocusName(tt); got != "字段" {
				t.Fatalf("%s 清空后 Tab 第一站应输入控件: %q", name, got)
			}
			if fa := fxField(t, tt, "字段"); fa.Description != "帮助说明\n补充说明" {
				t.Fatalf("%s 清空后 Description=%q", name, fa.Description)
			}
		}
		sigLegacy.Set("")
		sigEmpty.Set("")
		sigWS.Set("")
		fiSettle(legacy)
		fiSettle(clearedEmpty)
		fiSettle(clearedWS)
		if !fiSamePixels(legacy.Image(), clearedEmpty.Image()) || !fiSamePixels(legacy.Image(), clearedWS.Image()) {
			t.Fatal("Tooltip 清空后错误状态画面应与无 tooltip 旧 FormItem 逐像素一致")
		}
		if tt := clearedEmpty; tt.HasText("第一版提示") || tt.HasText("帮助说明") || !tt.HasText("字段必填") {
			t.Fatalf("清空后提示/错误状态不对: texts=%v", tt.Texts())
		}
	})
}

// 按钮朗读名：有 label 用 Locale.FormTooltipFormat，空 label 用 Locale.FormTooltip；
// 自定义 Locale 覆盖、空串逐字段回退 DefaultLocale；tooltip 文案只作按钮 Description，
// 不成为控件名称/Description，不误用 AriaLabel。
func TestFormItemTooltipNamesAndLocale(t *testing.T) {
	t.Run("LabelAndEmptyLabelNames", func(t *testing.T) {
		sigMail, sigEmpty := ui.NewSignal("a"), ui.NewSignal("b")
		tt := fiMount(t, 360, func() {
			ant.FormItem("邮箱", func() {
				ant.TextInput(sigMail, ant.Placeholder("邮箱输入"))
			}, ant.FormItemValueBinding(sigMail.Get, sigMail.Set), ant.FormItemTooltip("邮箱说明"))
			ant.FormItem("", func() {
				ant.TextInput(sigEmpty, ant.Placeholder("空标签输入"), ant.AriaLabel("隐藏标签输入"))
			}, ant.FormItemValueBinding(sigEmpty.Get, sigEmpty.Set), ant.FormItemTooltip("空标签提示"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		b1 := ftxButton(t, tt, "邮箱 字段说明")
		b2 := ftxButton(t, tt, "字段说明")
		if b1.Description != "邮箱说明" || b2.Description != "空标签提示" || ftxButtonCount(tt) != 2 {
			t.Fatalf("按钮 Name/Description 不对: b1=(%q,%q) b2=(%q,%q) count=%d", b1.Name, b1.Description, b2.Name, b2.Description, ftxButtonCount(tt))
		}
		fa1 := fxField(t, tt, "邮箱")
		if fa1.Name != "邮箱" || fa1.Description != "" || strings.Contains(fa1.Name+fa1.Description, "邮箱说明") {
			t.Fatalf("有 label 控件不应含 tooltip 文案/名称: %+v", fa1)
		}
		fa2 := fxField(t, tt, "隐藏标签输入")
		if fa2.Name != "隐藏标签输入" || fa2.Description != "" || fa2.Name == "字段说明" || strings.Contains(fa2.Name+fa2.Description, "空标签提示") {
			t.Fatalf("空 label 控件名应仍由 AriaLabel 决定，不被 icon/tooltip 占用: %+v", fa2)
		}
		if tt.HasText("邮箱说明") || tt.HasText("空标签提示") {
			t.Fatalf("初始不应显示 tooltip 文本: texts=%v", tt.Texts())
		}
		// Tab 顺序：邮箱输入 → 邮箱图标 → 空 label 字段输入 → 空 label 图标。
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "邮箱" {
			t.Fatalf("Tab1=%q want 邮箱", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "邮箱 字段说明" || !tt.HasText("邮箱说明") {
			t.Fatalf("Tab2=%q want 邮箱图标并显示提示", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "隐藏标签输入" {
			t.Fatalf("Tab3=%q want 空标签输入控件", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段说明" || !tt.HasText("空标签提示") {
			t.Fatalf("Tab4=%q want 空标签 tooltip 按钮并显示提示", got)
		}
	})

	t.Run("LocaleCustomNames", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.FormTooltipFormat = "查看 %s 说明"
		l.FormTooltip = "查看字段说明"
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())
		sigA, sigB := ui.NewSignal("a"), ui.NewSignal("b")
		tt := fiMount(t, 340, func() {
			ant.FormItem("手机", func() {
				ant.TextInput(sigA, ant.Placeholder("手机输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set), ant.FormItemTooltip("手机提示"))
			ant.FormItem("", func() {
				ant.TextInput(sigB, ant.Placeholder("空输入"), ant.AriaLabel("空字段控件"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set), ant.FormItemTooltip("空字段提示"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		b1 := ftxButton(t, tt, "查看 手机 说明")
		b2 := ftxButton(t, tt, "查看字段说明")
		if b1.Description != "手机提示" || b2.Description != "空字段提示" {
			t.Fatalf("自定义 Locale 下按钮 Description 应仍为 tooltip 文案: %q / %q", b1.Description, b2.Description)
		}
		if fa := fxField(t, tt, "手机"); fa.Name != "手机" || fa.Description != "" {
			t.Fatalf("Locale 不应改变控件可访问名/Description: %+v", fa)
		}
		if fa := fxField(t, tt, "空字段控件"); fa.Name != "空字段控件" || fa.Description != "" {
			t.Fatalf("空 label AriaLabel 仍应优先: %+v", fa)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "查看 手机 说明" || !tt.HasText("手机提示") {
			t.Fatalf("自定义 Locale 名字应生效且提示可开: focus=%q texts=%v", got, tt.Texts())
		}
	})

	t.Run("LocaleEmptyFallsBackDefault", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.FormTooltipFormat = ""
		l.FormTooltip = ""
		l.FormRequired = "必填!"
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())
		dl := ant.DefaultLocale()
		if dl.FormTooltipFormat == "" || dl.FormTooltip == "" {
			t.Fatalf("DefaultLocale 的 FormTooltipFormat/FormTooltip 不应为空: %q/%q", dl.FormTooltipFormat, dl.FormTooltip)
		}
		sigA, sigB := ui.NewSignal("a"), ui.NewSignal("b")
		tt := fiMount(t, 340, func() {
			ant.FormItem("地址", func() {
				ant.TextInput(sigA, ant.Placeholder("地址输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set), ant.FormItemRequired(), ant.FormItemTooltip("地址提示"))
			ant.FormItem("", func() {
				ant.TextInput(sigB, ant.Placeholder("空输入"), ant.AriaLabel("空字段控件"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set), ant.FormItemTooltip("空提示"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		b1 := ftxButton(t, tt, "地址 字段说明")
		b2 := ftxButton(t, tt, "字段说明")
		if b1.Description != "地址提示" || b2.Description != "空提示" {
			t.Fatalf("空 Locale 回退默认后按钮 Description 应仍为 tooltip 文案: %q/%q", b1.Description, b2.Description)
		}
		// 未改动的其它 Locale 字段不受影响（必填自定义仍生效）。
		sigA.Set("")
		sigA.Set("x")
		sigA.Set("")
		fiSettle(tt)
		if !tt.HasText("必填!") {
			t.Fatalf("FormTooltip 空字段回退不应影响其它 Locale: texts=%v", tt.Texts())
		}
	})

	t.Run("LocalePartialFallback", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.FormTooltipFormat = "提示：%s"
		l.FormTooltip = ""
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())
		sigA, sigB := ui.NewSignal("a"), ui.NewSignal("b")
		tt := fiMount(t, 340, func() {
			ant.FormItem("地址", func() {
				ant.TextInput(sigA, ant.Placeholder("地址输入"))
			}, ant.FormItemValueBinding(sigA.Get, sigA.Set), ant.FormItemTooltip("地址提示"))
			ant.FormItem("", func() {
				ant.TextInput(sigB, ant.Placeholder("空输入"), ant.AriaLabel("空字段控件"))
			}, ant.FormItemValueBinding(sigB.Get, sigB.Set), ant.FormItemTooltip("空提示"))
		})
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		_ = ftxButton(t, tt, "提示：地址")
		_ = ftxButton(t, tt, "字段说明") // 空 label 的 FormTooltip 空串回退默认
	})
}

// tooltip 只作按钮自身 Description/气泡；不进入控件 Description/descOf、不新增
// RoleAlert/重复播报；动态错误与 extra/help 的合并顺序完全保持。
func TestFormItemTooltipControlDescriptionAndAlertsUnaffected(t *testing.T) {
	sig := ui.NewSignal("x")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ant.Form(func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired(),
					ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
					ant.FormItemTooltip("仅按钮提示文字"))
			})
		})
	}, 660, 360)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.UseScreenReader()
	tt.Frame()

	btn := ftxButton(t, tt, "字段 字段说明")
	fa := fxField(t, tt, "字段")
	if btn.Description != "仅按钮提示文字" {
		t.Fatalf("按钮 Description 应等于 tooltip 文案: %q", btn.Description)
	}
	if fa.Description != "帮助说明\n补充说明" || strings.Contains(fa.Description, "仅按钮提示文字") || strings.Contains(fa.Name, "仅按钮提示文字") {
		t.Fatalf("tooltip 文案不应进入控件 Description/Name: Name=%q Description=%q", fa.Name, fa.Description)
	}
	if alerts := tt.Alerts(); len(alerts) != 0 {
		t.Fatalf("初始无错误/未显示提示不应有 alert: %v", alerts)
	}

	// 动态错误：控件 Description 仍按错误→extra（help 隐藏），tooltip 文案不在其中。
	sig.Set("")
	fiSettle(tt)
	btn = ftxButton(t, tt, "字段 字段说明")
	fa = fxField(t, tt, "字段")
	if fa.Description != "此项为必填项\n补充说明" || strings.Contains(fa.Description, "仅按钮提示文字") || !fa.Invalid {
		t.Fatalf("错误时控件 Description 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	alerts := tt.Alerts()
	joined := strings.Join(alerts, "|")
	if !strings.Contains(joined, "此项为必填项") {
		t.Fatalf("错误仍应作为 RoleAlert 播报: %v", alerts)
	}
	if strings.Contains(joined, "仅按钮提示文字") || strings.Contains(joined, "补充说明") {
		t.Fatalf("tooltip/extra 不应作为 RoleAlert 播报: %v", alerts)
	}
	if btn.Description != "仅按钮提示文字" {
		t.Fatalf("错误时按钮 Description 仍应为 tooltip 文案: %q", btn.Description)
	}

	// 打开 tooltip 显示浮层文本时：不改变控件 Description、不产生新 alert。
	ftxHover(tt, btn, 200*time.Millisecond)
	if !tt.HasText("仅按钮提示文字") {
		t.Fatalf("悬停应显示 tooltip 文案: texts=%v", tt.Texts())
	}
	fa = fxField(t, tt, "字段")
	if fa.Description != "此项为必填项\n补充说明" || strings.Contains(fa.Description, "仅按钮提示文字") {
		t.Fatalf("打开 tooltip 后控件 Description 不应改变/包含提示: %q", fa.Description)
	}
	tt.MoveTo(ui.Point{X: 620, Y: 330})
	tt.Frame()

	// 修正：Description 回到 help→extra，按钮提示不残留。
	sig.Set("ok")
	fiSettle(tt)
	fa = fxField(t, tt, "字段")
	if fa.Invalid || fa.Description != "帮助说明\n补充说明" || strings.Contains(fa.Description, "仅按钮提示文字") {
		t.Fatalf("修正后控件 Description 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// 纵向/水平/行内布局：星号→label→icon→（水平既有冒号）；icon 与 label 居中对齐、
// 不重叠；Tab 顺序输入→图标；错误态 icon/extra 仍在且顺序不变。
func TestFormItemTooltipLayoutsAndGeometry(t *testing.T) {
	cases := []struct {
		name   string
		layout ant.FormLayoutKind
	}{
		{"Vertical", ant.FormLayoutVertical},
		{"Horizontal", ant.FormLayoutHorizontal},
		{"Inline", ant.FormLayoutInline},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inst := ant.NewFormInstance()
			sig := ui.NewSignal("x")
			opts := []ant.FormOption{ant.FormController(inst), ant.FormLayout(tc.layout)}
			tt := fiMount(t, 420, func() {
				ant.FormItem("字段", func() {
					ant.TextInput(sig, ant.Placeholder("字段输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
					ant.FormItemRequired(), ant.FormItemHelp("布局帮助"), ant.FormItemExtra("布局补充"),
					ant.FormItemTooltip("布局提示"))
			}, opts...)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			label := fexRect(t, tt, "字段")
			star := fexRect(t, tt, "*")
			btn := ftxButton(t, tt, "字段 字段说明")
			field := fxField(t, tt, "字段")
			help := fexRect(t, tt, "布局帮助")
			extra := fexRect(t, tt, "布局补充")
			if !(star.X < label.X) || !(label.X+label.W <= btn.Bounds.X+0.5) {
				t.Fatalf("%s 视觉顺序应 星号→label→icon: star=%+v label=%+v btn=%+v", tc.name, star, label, btn.Bounds)
			}
			if fexAbsFloat((btn.Bounds.Y+btn.Bounds.H/2)-(label.Y+label.H/2)) > 2 {
				t.Fatalf("%s icon 应与 label 居中对齐: label=%+v btn=%+v", tc.name, label, btn.Bounds)
			}
			if fexOverlap(btn.Bounds, field.Bounds) || fexOverlap(btn.Bounds, label) || fexOverlap(btn.Bounds, star) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
				t.Fatalf("%s icon 不应与 label/星号/控件/help/extra 重叠: btn=%+v field=%+v help=%+v extra=%+v", tc.name, btn.Bounds, field.Bounds, help, extra)
			}
			if btn.Bounds.X < 0 || btn.Bounds.X+btn.Bounds.W > 660.5 || btn.Bounds.Y < 0 || btn.Bounds.Y+btn.Bounds.H > 420.5 {
				t.Fatalf("%s icon 越出窗口: %+v", tc.name, btn.Bounds)
			}
			if tc.layout == ant.FormLayoutHorizontal {
				colon := fexRect(t, tt, ":")
				if !(btn.Bounds.X+btn.Bounds.W <= colon.X+0.5) || !(colon.X >= label.X+label.W) {
					t.Fatalf("Horizontal 冒号应在 icon 之后: label=%+v btn=%+v colon=%+v", label, btn.Bounds, colon)
				}
				if fexOverlap(btn.Bounds, colon) {
					t.Fatalf("Horizontal icon 不应与冒号重叠: btn=%+v colon=%+v", btn.Bounds, colon)
				}
			} else if tt.HasText(":") {
				t.Fatalf("%s 不应显示水平冒号: texts=%v", tc.name, tt.Texts())
			}
			if help.Y+help.H > extra.Y+0.5 || fexOverlap(help, extra) {
				t.Fatalf("%s help 应在 extra 前且不重叠: help=%+v extra=%+v", tc.name, help, extra)
			}
			if fa := fxField(t, tt, "字段"); fa.Description != "布局帮助\n布局补充" || fa.Name != "字段" {
				t.Fatalf("%s 初始控件 Access 不对: Name=%q Description=%q", tc.name, fa.Name, fa.Description)
			}

			// Tab：输入控件 → 图标；图标聚焦立即显示提示；ShiftTab 回输入。
			tt.Key(0, ui.KeyTab)
			if got := ftxFocusName(tt); got != "字段" {
				t.Fatalf("%s Tab1 应输入控件: %q", tc.name, got)
			}
			tt.Key(0, ui.KeyTab)
			if got := ftxFocusName(tt); got != "字段 字段说明" {
				t.Fatalf("%s Tab2 应图标: %q", tc.name, got)
			}
			if !tt.HasText("布局提示") {
				t.Fatalf("%s 焦点图标应显示提示: texts=%v", tc.name, tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Key(ui.Shift, ui.KeyTab)
			if got := ftxFocusName(tt); got != "字段" {
				t.Fatalf("%s ShiftTab 应回输入控件: %q", tc.name, got)
			}

			// 失败：错误替代 help，extra 仍在错误后，icon 仍不重叠。
			sig.Set("")
			fiSettle(tt)
			err := fexRect(t, tt, "此项为必填项")
			btn = ftxButton(t, tt, "字段 字段说明")
			helpRect, helpShown := tt.Find("布局帮助")
			_ = helpRect
			if helpShown {
				t.Fatalf("%s 错误时 help 应隐藏: texts=%v", tc.name, tt.Texts())
			}
			extra = fexRect(t, tt, "布局补充")
			field = fxField(t, tt, "字段")
			if tt.HasText(":") != (tc.layout == ant.FormLayoutHorizontal) {
				t.Fatalf("%s 错误后冒号显示策略变化", tc.name)
			}
			if !(err.Y < extra.Y) || err.Y+err.H > extra.Y+0.5 || fexOverlap(err, extra) {
				t.Fatalf("%s 错误应在 extra 前且不重叠: err=%+v extra=%+v", tc.name, err, extra)
			}
			if fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) || fexOverlap(btn.Bounds, field.Bounds) {
				t.Fatalf("%s 错误态 icon 不应与错误/extra/控件重叠: btn=%+v err=%+v extra=%+v", tc.name, btn.Bounds, err, extra)
			}
			if btn.Description != "布局提示" || ftxButtonCount(tt) != 1 {
				t.Fatalf("%s 错误态 icon 应仍在且 Description 不变: %q count=%d", tc.name, btn.Description, ftxButtonCount(tt))
			}
			if fa := fxField(t, tt, "字段"); !fa.Invalid || fa.Description != "此项为必填项\n布局补充" {
				t.Fatalf("%s 错误态 Access 不对: Invalid=%v Description=%q", tc.name, fa.Invalid, fa.Description)
			}
		})
	}
}

// 窄窗（340px）长 label + 长 tooltip：icon 不越界、不与 label/控件/help/extra 重叠；
// 长标签/提示气泡在窄窗内正确换行不破版；Tab/悬停可开；错误态仍不重叠。
func TestFormItemTooltipNarrowLongLabelAndBubbleWrap(t *testing.T) {
	longLabel := "这是一个非常非常长的字段标签名称用于验证窄窗口布局不会破版"
	longTip := "这是一段很长很长的字段提示文案用于验证在窄窗口中能够正确换行并且不会溢出窗口边界"
	cases := []struct {
		name   string
		layout ant.FormLayoutKind
	}{
		{"VerticalNarrow", ant.FormLayoutVertical},
		{"HorizontalNarrow", ant.FormLayoutHorizontal},
		{"InlineNarrow", ant.FormLayoutInline},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sig := ui.NewSignal("x")
			tt := ui.NewTester(func() {
				ant.Apply(ant.Light())
				ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
					ant.Form(func() {
						ant.FormItem(longLabel, func() {
							ant.TextInput(sig, ant.Placeholder("长标签输入"))
						}, ant.FormItemValueBinding(sig.Get, sig.Set),
							ant.FormItemRequired(), ant.FormItemHelp("长帮助"), ant.FormItemExtra("长补充"),
							ant.FormItemTooltip(longTip))
					}, ant.FormLayout(tc.layout))
				})
			}, 340, 560)
			defer tt.Close()
			tt.SetLocale("zh-Hans")
			tt.Frame()

			btn := ftxButton(t, tt, longLabel+" 字段说明")
			if btn.Bounds.X < -0.5 || btn.Bounds.X+btn.Bounds.W > 340.5 || btn.Bounds.Y < -0.5 || btn.Bounds.Y+btn.Bounds.H > 560.5 {
				t.Fatalf("%s 长 label 下 icon 越出 340px 窄窗: %+v", tc.name, btn.Bounds)
			}
			var field ui.AccessInfo
			foundField := false
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTextField && a.Placeholder == "长标签输入" && a.Bounds.W > 0 && a.Bounds.H > 0 {
					field, foundField = a, true
					break
				}
			}
			if !foundField {
				t.Fatalf("%s 未找到占位符为 长标签输入 的文本框", tc.name)
			}
			if field.Name != longLabel {
				t.Fatalf("%s 输入控件名应仍来自长 label（不被截断成 tooltip 名）: Name=%q", tc.name, field.Name)
			}
			if fexOverlap(btn.Bounds, field.Bounds) {
				t.Fatalf("%s icon 不应与输入控件重叠: btn=%+v field=%+v", tc.name, btn.Bounds, field.Bounds)
			}
			// 长帮助/extra/错误在窄窗也应可见且在窗口内；不要求长 label 不换行（保持
			// 既有 label 截断/换行策略），但 icon 不应被推到窗外或覆盖控件。
			help := fexRect(t, tt, "长帮助")
			extra := fexRect(t, tt, "长补充")
			if help.X < -0.5 || help.X+help.W > 340.5 || extra.X < -0.5 || extra.X+extra.W > 340.5 {
				t.Fatalf("%s 窄窗 help/extra 越界: help=%+v extra=%+v", tc.name, help, extra)
			}
			if fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
				t.Fatalf("%s 窄窗 icon/help/extra 不应重叠: btn=%+v help=%+v extra=%+v", tc.name, btn.Bounds, help, extra)
			}

			// Tab 输入→图标，长 tip 在窄窗内换行不溢出。
			tt.Key(0, ui.KeyTab)
			if got := ftxFocusName(tt); got != longLabel {
				t.Fatalf("%s Tab1 应长 label 输入控件: %q", tc.name, got)
			}
			tt.Key(0, ui.KeyTab)
			if got := ftxFocusName(tt); got != longLabel+" 字段说明" {
				t.Fatalf("%s Tab2 应图标: %q", tc.name, got)
			}
			if !tt.HasText(longTip) {
				t.Fatalf("%s 焦点图标应显示长提示: texts=%v", tc.name, tt.Texts())
			}
			tipRect := fexRect(t, tt, longTip)
			if tipRect.X < -0.5 || tipRect.X+tipRect.W > 340.5 || tipRect.Y < -0.5 || tipRect.Y+tipRect.H > 560.5 {
				t.Fatalf("%s 长 tooltip 气泡越出窄窗: %+v", tc.name, tipRect)
			}
			if tipRect.H < 30 {
				t.Fatalf("%s 长 tooltip 应在窄窗/最大宽度内换行（高度>30）: %+v", tc.name, tipRect)
			}
			tt.Key(0, ui.KeyEscape)
			if tt.HasText(longTip) {
				t.Fatalf("%s Esc 应关闭长提示", tc.name)
			}

			// 错误态：长帮助隐藏，extra/错误/icon 不重叠、不越界。
			sig.Set("")
			fiSettle(tt)
			err := fexRect(t, tt, "此项为必填项")
			extra = fexRect(t, tt, "长补充")
			if tt.HasText("长帮助") {
				t.Fatalf("%s 错误时 help 应隐藏: texts=%v", tc.name, tt.Texts())
			}
			btn = ftxButton(t, tt, longLabel+" 字段说明")
			if err.X < -0.5 || err.X+err.W > 340.5 || extra.X < -0.5 || extra.X+extra.W > 340.5 {
				t.Fatalf("%s 错误态错误/extra 越出窄窗: err=%+v extra=%+v", tc.name, err, extra)
			}
			if !(err.Y < extra.Y) || fexOverlap(err, extra) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) {
				t.Fatalf("%s 错误态错误/extra/icon 顺序或重叠不对: btn=%+v err=%+v extra=%+v", tc.name, btn.Bounds, err, extra)
			}
			if btn.Bounds.X < -0.5 || btn.Bounds.X+btn.Bounds.W > 340.5 {
				t.Fatalf("%s 错误态 icon 越出窄窗: %+v", tc.name, btn.Bounds)
			}
		})
	}
}

// tooltip 与 help/extra/动态规则错误、静态 FormItemErrorText 共存：顺序/优先级
// 完全保持，icon 常驻不重叠，不因错误/Reset 消失；打开提示不改错误/文案。
func TestFormItemTooltipHelpExtraErrorCoexist(t *testing.T) {
	t.Run("DynamicRuleError", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("x")
		tt := fiMount(t, 400, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "字段必填"}),
				ant.FormItemHelp("帮助说明"), ant.FormItemExtra("补充说明"),
				ant.FormItemTooltip("共存提示"))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		btn := ftxButton(t, tt, "字段 字段说明")
		help := fexRect(t, tt, "帮助说明")
		extra := fexRect(t, tt, "补充说明")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("初始 help/extra/icon 顺序或重叠不对: btn=%+v help=%+v extra=%+v", btn.Bounds, help, extra)
		}

		sig.Set("")
		fiSettle(tt)
		err := fexRect(t, tt, "字段必填")
		extra = fexRect(t, tt, "补充说明")
		btn = ftxButton(t, tt, "字段 字段说明")
		if tt.HasText("帮助说明") {
			t.Fatalf("错误时 help 应隐藏: texts=%v", tt.Texts())
		}
		if !(err.Y < extra.Y) || err.Y+err.H > extra.Y+0.5 || fexOverlap(err, extra) {
			t.Fatalf("错误应在 extra 前且不重叠: err=%+v extra=%+v", err, extra)
		}
		if fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) || ftxButtonCount(tt) != 1 || btn.Description != "共存提示" {
			t.Fatalf("错误态 icon 应常驻且不重叠: btn=%+v err=%+v extra=%+v count=%d", btn.Bounds, err, extra, ftxButtonCount(tt))
		}
		if fa := fxField(t, tt, "字段"); fa.Description != "字段必填\n补充说明" || strings.Contains(fa.Description, "共存提示") {
			t.Fatalf("错误态 Description 不对: %q", fa.Description)
		}
		// 错误态打开提示不改错误/说明/值。
		ftxHover(tt, btn, 200*time.Millisecond)
		if !tt.HasText("共存提示") {
			t.Fatalf("错误态应可悬停显示提示: texts=%v", tt.Texts())
		}
		tt.MoveTo(ui.Point{X: 620, Y: 380})
		tt.Frame()
		if inst.GetFieldValue("字段") != "" || inst.GetFieldError("字段") != "" {
			t.Fatalf("打开提示不应改值/写快照: val=%q err=%q", inst.GetFieldValue("字段"), inst.GetFieldError("字段"))
		}

		// 修正：错误清除，help→extra 恢复，icon 仍在；Reset 后同样。
		sig.Set("ok")
		fiSettle(tt)
		help = fexRect(t, tt, "帮助说明")
		extra = fexRect(t, tt, "补充说明")
		if tt.HasText("字段必填") || !(help.Y < extra.Y) || fexOverlap(help, extra) || ftxButtonCount(tt) != 1 {
			t.Fatalf("修正后 help/extra/icon 不对: texts=%v help=%+v extra=%+v", tt.Texts(), help, extra)
		}
		inst.ResetFields()
		fiSettle(tt)
		help = fexRect(t, tt, "帮助说明")
		extra = fexRect(t, tt, "补充说明")
		btn = ftxButton(t, tt, "字段 字段说明")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("Reset 后 help/extra/icon 顺序不对: btn=%+v help=%+v extra=%+v", btn.Bounds, help, extra)
		}
		if fa := fxField(t, tt, "字段"); fa.Invalid || fa.Description != "帮助说明\n补充说明" {
			t.Fatalf("Reset 后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
	})

	t.Run("StaticErrorText", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("x")
		tt := fiMount(t, 380, func() {
			ant.FormItem("静态", func() {
				ant.TextInput(sig, ant.Placeholder("静态输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "规则必填"}),
				ant.FormItemErrorText("静态错误"), ant.FormItemHelp("静态帮助"), ant.FormItemExtra("静态补充"),
				ant.FormItemTooltip("静态提示"))
		}, ant.FormController(inst))
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		err := fexRect(t, tt, "静态错误")
		extra := fexRect(t, tt, "静态补充")
		btn := ftxButton(t, tt, "静态 字段说明")
		if tt.HasText("静态帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("静态错误初始顺序不对: btn=%+v err=%+v extra=%+v texts=%v", btn.Bounds, err, extra, tt.Texts())
		}
		if fa := fxField(t, tt, "静态"); !fa.Invalid || fa.Description != "静态错误\n静态补充" || strings.Contains(fa.Description, "静态提示") {
			t.Fatalf("静态错误初始 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
		}
		// 静态错误下打开 tooltip：不改静态错误/extra/Description。
		ftxHover(tt, btn, 200*time.Millisecond)
		if !tt.HasText("静态提示") || !tt.HasText("静态错误") || !tt.HasText("静态补充") {
			t.Fatalf("静态错误下打开提示不应影响其他文本: texts=%v", tt.Texts())
		}
		tt.MoveTo(ui.Point{X: 620, Y: 360})
		tt.Frame()
		inst.ResetFields()
		fiSettle(tt)
		err = fexRect(t, tt, "静态错误")
		extra = fexRect(t, tt, "静态补充")
		btn = ftxButton(t, tt, "静态 字段说明")
		if inst.GetFieldError("静态") != "" || tt.HasText("静态帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("Reset 后静态错误/extra/icon 不对: err=%q btn=%+v errRect=%+v extra=%+v", inst.GetFieldError("静态"), btn.Bounds, err, extra)
		}
	})
}

// Disabled 字段：内容禁用仍显示富 required/help/extra 与 tooltip icon；icon 可 Tab
// 聚焦/悬停看提示、Esc 关闭，不触发校验/提交/改值；点击 label 不聚焦禁用输入。
func TestFormItemTooltipDisabledField(t *testing.T) {
	inst := ant.NewFormInstance()
	sig := ui.NewSignal("")
	var finish, finishFailed int
	tt := fiMount(t, 380, func() {
		ant.FormItem("禁用", func() {
			ant.TextInput(sig, ant.Placeholder("禁用输入"), ant.Disabled(true))
		}, ant.FormItemValueBinding(sig.Get, sig.Set), ant.FormItemRequired(),
			ant.FormItemRules(ant.FormRule{Required: true, Message: "禁用必填"}),
			ant.FormItemHelp("禁用帮助"), ant.FormItemExtra("禁用补充"),
			ant.FormItemTooltip("禁用提示"))
	}, ant.FormController(inst),
		ant.FormOnFinish(func() { finish++ }), ant.FormOnFinishFailed(func() { finishFailed++ }))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	if fa := fxField(t, tt, "禁用"); !fa.Disabled {
		t.Fatal("输入控件应为 Disabled")
	}
	if !tt.HasText("*") || !tt.HasText("禁用帮助") || !tt.HasText("禁用补充") {
		t.Fatalf("Disabled 字段应仍显示星号/help/extra: texts=%v", tt.Texts())
	}
	btn := ftxButton(t, tt, "禁用 字段说明")
	if btn.Description != "禁用提示" {
		t.Fatalf("Disabled 字段 tooltip 按钮 Description=%q", btn.Description)
	}
	// 点击图标：不触发校验/提交/改值；焦点到图标（输入未被聚焦）。
	tt.ClickAt(ftxCenter(btn))
	tt.Frame()
	if got := ftxFocusName(tt); got != "禁用 字段说明" {
		t.Fatalf("点击图标后焦点应在图标: %q", got)
	}
	if inst.GetFieldError("禁用") != "" || tt.HasText("禁用必填") || sig.Peek() != "" || finish != 0 || finishFailed != 0 {
		t.Fatalf("Disabled 字段点图标不应触发校验/提交/改值: err=%q sig=%q finish=%d failed=%d texts=%v",
			inst.GetFieldError("禁用"), sig.Peek(), finish, finishFailed, tt.Texts())
	}

	// 清焦点后 Tab：禁用的输入被跳过，图标是第一站；键盘聚焦显示提示；Esc 隐藏。
	if err := tt.Click("禁用"); err != nil {
		t.Fatalf("点击禁用 label 失败: %v", err)
	}
	tt.Frame()
	if got := ftxFocusName(tt); got == "禁用" {
		t.Fatal("点击 label 不应聚焦 Disabled 输入控件")
	}
	tt.ClickAt(ui.Point{X: 600, Y: 370}) // 点空白清焦点
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "禁用 字段说明" {
		t.Fatalf("Disable 输入应被 Tab 跳过，第一站应为 tooltip 图标: %q", got)
	}
	if !tt.HasText("禁用提示") {
		t.Fatalf("Disabled 字段键盘聚焦图标应显示提示: texts=%v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("禁用提示") || ftxFocusName(tt) != "禁用 字段说明" {
		t.Fatalf("Disabled 字段 Esc 应关提示且焦点留按钮: focus=%q texts=%v", ftxFocusName(tt), tt.Texts())
	}
	// 悬停也可看提示（先点空白让焦点离开按钮：Esc 后的 dismissed 直到焦点/指针
	// 离开才清除）。
	tt.ClickAt(ui.Point{X: 600, Y: 370})
	tt.Frame()
	tt.MoveTo(ui.Point{X: 610, Y: 360})
	tt.Frame()
	tt.MoveTo(ftxCenter(btn))
	tt.Advance(220 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("禁用提示") {
		t.Fatalf("Disabled 字段悬停应显示提示: texts=%v", tt.Texts())
	}
	tt.MoveTo(ui.Point{X: 600, Y: 370})
	tt.Frame()
	// 图标上 Enter/Space 不提交/校验。
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if finish != 0 || finishFailed != 0 || inst.GetFieldError("禁用") != "" || sig.Peek() != "" {
		t.Fatalf("Disabled 字段图标键盘操作不应提交/校验: finish=%d failed=%d err=%q sig=%q",
			finish, finishFailed, inst.GetFieldError("禁用"), sig.Peek())
	}
}

// Dynamic 重建 FormItem：tooltip 文案按重建 Options 更新/移除、旧提示不残留，
// 图标仍可 Tab/悬停使用；控件 Name/Description 仍只来自 label/help/extra。
func TestFormItemTooltipDynamicFormItemUpdates(t *testing.T) {
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("x")
	tt := fiMount(t, 420, func() {
		ui.Dynamic(func() {
			opts := []ant.FormItemOption{
				ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "动态必填"}),
				ant.FormItemHelp("动态帮助"), ant.FormItemExtra("动态补充"),
			}
			switch stage.Get() {
			case 0:
				opts = append(opts, ant.FormItemTooltip("第一版提示"))
			case 1:
				opts = append(opts, ant.FormItemTooltip("第二版提示"))
			default:
				opts = append(opts, ant.FormItemTooltip(""))
			}
			ant.FormItem("动态", func() {
				ant.TextInput(sig, ant.Placeholder("动态输入"))
			}, opts...)
		})
	})
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "动态 字段说明")
	if btn.Description != "第一版提示" {
		t.Fatalf("stage0 按钮 Description=%q", btn.Description)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "动态 字段说明" || !tt.HasText("第一版提示") {
		t.Fatalf("stage0 Tab 图标应显示第一版提示: focus=%q texts=%v", got, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)

	stage.Set(1)
	tt.Frame()
	btn = ftxButton(t, tt, "动态 字段说明")
	if btn.Description != "第二版提示" || tt.HasText("第一版提示") {
		t.Fatalf("stage1 重建后按钮 Description/旧提示状态不对: desc=%q texts=%v", btn.Description, tt.Texts())
	}
	// 清焦点（重建可能保留焦点位置），Tab 输入→图标 → 显示新版提示。
	tt.ClickAt(ui.Point{X: 600, Y: 410})
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "动态" {
		t.Fatalf("stage1 Tab1 应输入控件: %q", got)
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "动态 字段说明" || !tt.HasText("第二版提示") || tt.HasText("第一版提示") {
		t.Fatalf("stage1 图标应显示第二版提示: focus=%q texts=%v", got, tt.Texts())
	}
	if fa := fxField(t, tt, "动态"); fa.Description != "动态帮助\n动态补充" || strings.Contains(fa.Description, "第二版提示") {
		t.Fatalf("stage1 控件 Description 不应含 tooltip: %q", fa.Description)
	}
	tt.Key(0, ui.KeyEscape)

	// stage2：移除 tooltip → 无按钮、无提示；Tab 直接到输入控件；help+extra 保留。
	stage.Set(2)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 600, Y: 410})
	tt.Frame()
	if ftxButtonCount(tt) != 0 || tt.HasText("第一版提示") || tt.HasText("第二版提示") {
		t.Fatalf("stage2 移除 tooltip 后不应残留图标/提示: buttons=%d texts=%v", ftxButtonCount(tt), tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "动态" {
		t.Fatalf("stage2 无 tooltip Tab1 应输入控件: %q", got)
	}
	if fa := fxField(t, tt, "动态"); fa.Description != "动态帮助\n动态补充" || !tt.HasText("动态帮助") || !tt.HasText("动态补充") {
		t.Fatalf("stage2 移除 tooltip 后 help/extra/Description 不对: %q texts=%v", fa.Description, tt.Texts())
	}
}

// 局部主题重建（Dynamic inside Form 内 ant.Sub Light→Dark→Compact）：FormItem
// 重建后 tooltip 图标/提示仍存在可开，错误快照保留、help/extra 顺序正确。
func TestFormItemTooltipThemeRebuild(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("x")
	tt := fiMount(t, 480, func() {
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
				ant.FormItem("主题", func() {
					ant.TextInput(sig, ant.Placeholder("主题输入"))
				}, ant.FormItemValueBinding(sig.Get, sig.Set),
					ant.FormItemRules(ant.FormRule{Required: true, Message: "主题必填"}),
					ant.FormItemHelp("主题帮助"), ant.FormItemExtra("主题补充"),
					ant.FormItemTooltip("主题提示"))
			})
		})
	}, ant.FormController(inst))
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "主题 字段说明")
	if btn.Description != "主题提示" {
		t.Fatalf("亮色初始按钮 Description=%q", btn.Description)
	}
	// 触发错误：错误替代 help，extra 仍在，tooltip 图标仍在。
	sig.Set("")
	fiSettle(tt)
	err := fexRect(t, tt, "主题必填")
	extra := fexRect(t, tt, "主题补充")
	btn = ftxButton(t, tt, "主题 字段说明")
	if tt.HasText("主题帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) {
		t.Fatalf("亮色错误态 tooltip/错误/extra 顺序不对: btn=%+v err=%+v extra=%+v texts=%v", btn.Bounds, err, extra, tt.Texts())
	}
	if fa := fxField(t, tt, "主题"); !fa.Invalid || fa.Description != "主题必填\n主题补充" || strings.Contains(fa.Description, "主题提示") {
		t.Fatalf("亮色错误态控件 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}

	// 逐个主题重建：按钮 Description/Name 保持，Tab 可到图标并显示提示，错误/extra 仍在。
	for _, next := range []struct {
		name  string
		stage int
	}{
		{"Dark", 1},
		{"CompactLight", 2},
	} {
		stage.Set(next.stage)
		tt.Frame()
		fiSettle(tt)
		btn = ftxButton(t, tt, "主题 字段说明")
		if btn.Description != "主题提示" || ftxButtonCount(tt) != 1 {
			t.Fatalf("%s 主题重建后 tooltip 按钮不对: desc=%q count=%d", next.name, btn.Description, ftxButtonCount(tt))
		}
		if fa := fxField(t, tt, "主题"); !fa.Invalid || fa.Description != "主题必填\n主题补充" {
			t.Fatalf("%s 主题重建后错误快照/Description 不对: Invalid=%v Description=%q", next.name, fa.Invalid, fa.Description)
		}
		tt.ClickAt(ui.Point{X: 600, Y: 460})
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "主题" {
			t.Fatalf("%s 主题重建后 Tab1 应输入控件: %q", next.name, got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "主题 字段说明" || !tt.HasText("主题提示") {
			t.Fatalf("%s 主题重建后图标应显示提示: focus=%q texts=%v", next.name, got, tt.Texts())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	}

	// 修正：错误清除，help→extra 恢复，tooltip 仍可用。
	sig.Set("ok")
	fiSettle(tt)
	help := fexRect(t, tt, "主题帮助")
	extra = fexRect(t, tt, "主题补充")
	btn = ftxButton(t, tt, "主题 字段说明")
	if tt.HasText("主题必填") || !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
		t.Fatalf("主题重建后修正 help/extra/icon 顺序不对: btn=%+v help=%+v extra=%+v texts=%v", btn.Bounds, help, extra, tt.Texts())
	}
	if fa := fxField(t, tt, "主题"); fa.Invalid || fa.Description != "主题帮助\n主题补充" {
		t.Fatalf("主题重建后修正 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
}

// 整个 Form 重建（ui.Dynamic 替换 Form）：新 Form 的 tooltip 按重建时文案重建，
// 旧 Form 错误快照归零，help/extra/图标仍正常；旧提示不残留。
func TestFormItemTooltipWholeFormRebuild(t *testing.T) {
	inst := ant.NewFormInstance()
	stage := ui.NewSignal(0)
	sig := ui.NewSignal("x")
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(600)).Children(func() {
			ui.Dynamic(func() {
				tip := "重建提示一"
				if stage.Get() == 1 {
					tip = "重建提示二"
				}
				ant.Form(func() {
					ant.FormItem("重建", func() {
						ant.TextInput(sig, ant.Placeholder("重建输入"))
					}, ant.FormItemValueBinding(sig.Get, sig.Set),
						ant.FormItemRules(ant.FormRule{Required: true, Message: "重建必填"}),
						ant.FormItemHelp("重建帮助"), ant.FormItemExtra("重建补充"),
						ant.FormItemTooltip(tip))
				}, ant.FormController(inst))
			})
		})
	}, 660, 420)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()

	btn := ftxButton(t, tt, "重建 字段说明")
	if btn.Description != "重建提示一" {
		t.Fatalf("stage0 按钮 Description=%q", btn.Description)
	}
	// stage0 错误：错误+extra，help 隐藏，icon 仍在。
	sig.Set("")
	fiSettle(tt)
	err := fexRect(t, tt, "重建必填")
	extra := fexRect(t, tt, "重建补充")
	btn = ftxButton(t, tt, "重建 字段说明")
	if tt.HasText("重建帮助") || !(err.Y < extra.Y) || fexOverlap(err, extra) || fexOverlap(btn.Bounds, err) || fexOverlap(btn.Bounds, extra) {
		t.Fatalf("stage0 错误态顺序不对: btn=%+v err=%+v extra=%+v texts=%v", btn.Bounds, err, extra, tt.Texts())
	}

	// stage1：整 Form 重建 → 旧错误/快照归零，新提示文案生效，help+extra 回来，icon 新节点可用。
	stage.Set(1)
	tt.Frame()
	fiSettle(tt)
	if inst.GetFieldError("重建") != "" || tt.HasText("重建必填") || tt.HasText("重建提示一") {
		t.Fatalf("整 Form 重建后旧错误/旧提示应清除: err=%q texts=%v", inst.GetFieldError("重建"), tt.Texts())
	}
	btn = ftxButton(t, tt, "重建 字段说明")
	if btn.Description != "重建提示二" || ftxButtonCount(tt) != 1 {
		t.Fatalf("stage1 重建后按钮 Description/数量不对: %q count=%d", btn.Description, ftxButtonCount(tt))
	}
	help := fexRect(t, tt, "重建帮助")
	extra = fexRect(t, tt, "重建补充")
	if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
		t.Fatalf("stage1 重建后 help/extra/icon 顺序不对: btn=%+v help=%+v extra=%+v", btn.Bounds, help, extra)
	}
	if fa := fxField(t, tt, "重建"); fa.Invalid || fa.Description != "重建帮助\n重建补充" {
		t.Fatalf("stage1 重建后 Access 不对: Invalid=%v Description=%q", fa.Invalid, fa.Description)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if got := ftxFocusName(tt); got != "重建 字段说明" || !tt.HasText("重建提示二") || tt.HasText("重建提示一") {
		t.Fatalf("整 Form 重建后图标应显示新提示: focus=%q texts=%v", got, tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
}

// Form onBlur / 逐项 trigger：点图标在实际焦点离开输入时才触发失焦校验（图标在
// runEl 外）；输入未聚焦时点图标不校验；onChange 项无失焦校验，点图标不误触发。
func TestFormItemTooltipOnBlurAndOnChangeTrigger(t *testing.T) {
	t.Run("OnBlurFieldValidationWhenFocusMovesToIcon", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := fiMount(t, 400, func() {
			ant.FormItem("字段", func() {
				ant.TextInput(sig, ant.Placeholder("字段输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "失焦必填"}),
				ant.FormItemHelp("失焦帮助"), ant.FormItemExtra("失焦补充"),
				ant.FormItemTooltip("失焦提示"))
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		btn := ftxButton(t, tt, "字段 字段说明")
		// 输入未聚焦时点击图标：焦点直接到图标，不离开 runEl → 不应失焦校验。
		tt.ClickAt(ftxCenter(btn))
		tt.Frame()
		if got := ftxFocusName(tt); got != "字段 字段说明" {
			t.Fatalf("点击图标后焦点应在图标: %q", got)
		}
		if tt.HasText("失焦必填") || inst.GetFieldError("字段") != "" {
			t.Fatalf("输入未聚焦时点图标不应触发失焦校验: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
		}

		// 清焦点后 Tab：输入（不校验）→ 图标（焦点离开输入 → 失焦校验，同时显示提示）。
		tt.ClickAt(ui.Point{X: 600, Y: 390})
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段" {
			t.Fatalf("Tab1 应输入控件: %q", got)
		}
		if tt.HasText("失焦必填") || inst.GetFieldError("字段") != "" {
			t.Fatalf("仅聚焦输入不应失焦校验: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段 字段说明" {
			t.Fatalf("Tab2 应图标: %q", got)
		}
		if !tt.HasText("失焦必填") || inst.GetFieldError("字段") != "失焦必填" {
			t.Fatalf("焦点从输入移到图标应触发失焦校验: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
		}
		if !tt.HasText("失焦提示") || tt.HasText("失焦帮助") || !tt.HasText("失焦补充") {
			t.Fatalf("焦点在图标应显示提示、帮助隐藏、extra 常驻: texts=%v", tt.Texts())
		}
		fb := fxField(t, tt, "字段")
		if !fb.Invalid || fb.Description != "失焦必填\n失焦补充" {
			t.Fatalf("失焦失败 Access 不对: Invalid=%v Description=%q", fb.Invalid, fb.Description)
		}

		// 点 label 回输入（旧错保持）；写合法值后 Tab 到图标，第二次失焦校验通过清错。
		if err := tt.Click("字段"); err != nil {
			t.Fatalf("点击 label 失败: %v", err)
		}
		tt.Frame()
		if got := ftxFocusName(tt); got != "字段" || !tt.HasText("失焦必填") {
			t.Fatalf("点击 label 后应聚焦输入且旧错保留: focus=%q texts=%v", got, tt.Texts())
		}
		if !inst.SetFieldValue("字段", "ok") {
			t.Fatal("SetFieldValue 应返回 true")
		}
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "字段 字段说明" {
			t.Fatalf("Tab 应到图标触发再次失焦: %q", got)
		}
		fiSettle(tt)
		if tt.HasText("失焦必填") || inst.GetFieldError("字段") != "" {
			t.Fatalf("合法值再次失焦应清错: texts=%v err=%q", tt.Texts(), inst.GetFieldError("字段"))
		}
		help := fexRect(t, tt, "失焦帮助")
		extra := fexRect(t, tt, "失焦补充")
		btn = ftxButton(t, tt, "字段 字段说明")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("清错后 help/extra/icon 顺序不对: btn=%+v help=%+v extra=%+v", btn.Bounds, help, extra)
		}
		if !tt.HasText("失焦提示") {
			t.Fatalf("图标聚焦时提示应仍显示: texts=%v", tt.Texts())
		}
	})

	t.Run("OnChangeFieldIgnoresIconFocus", func(t *testing.T) {
		inst := ant.NewFormInstance()
		sig := ui.NewSignal("")
		tt := fiMount(t, 400, func() {
			ant.FormItem("实时", func() {
				ant.TextInput(sig, ant.Placeholder("实时输入"))
			}, ant.FormItemValueBinding(sig.Get, sig.Set),
				ant.FormItemRules(ant.FormRule{Required: true, Message: "实时必填"}),
				ant.FormItemHelp("实时帮助"), ant.FormItemExtra("实时补充"),
				ant.FormItemTooltip("实时提示"), ant.FormItemValidateTriggerOnChange())
		}, ant.FormController(inst), ant.FormValidateTriggerOnBlur())
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()

		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "实时" {
			t.Fatalf("Tab1 应输入控件: %q", got)
		}
		tt.Key(0, ui.KeyTab)
		if got := ftxFocusName(tt); got != "实时 字段说明" {
			t.Fatalf("Tab2 应图标: %q", got)
		}
		if !tt.HasText("实时提示") {
			t.Fatalf("onChange 项图标聚焦应显示提示: texts=%v", tt.Texts())
		}
		// onChange 项没有 OnFocusLeave；焦点移到图标不应触发失焦校验/错误/快照。
		if tt.HasText("实时必填") || inst.GetFieldError("实时") != "" || sig.Peek() != "" {
			t.Fatalf("onChange 项点/聚焦图标不应误触发失焦校验: texts=%v err=%q sig=%q", tt.Texts(), inst.GetFieldError("实时"), sig.Peek())
		}
		help := fexRect(t, tt, "实时帮助")
		extra := fexRect(t, tt, "实时补充")
		btn := ftxButton(t, tt, "实时 字段说明")
		if !(help.Y < extra.Y) || fexOverlap(help, extra) || fexOverlap(btn.Bounds, help) || fexOverlap(btn.Bounds, extra) {
			t.Fatalf("onChange 项 help/extra/icon 顺序不对: btn=%+v help=%+v extra=%+v", btn.Bounds, help, extra)
		}
		// 点击空白/返回输入不产生失焦错误；再点图标（输入未聚焦）也不校验。
		tt.ClickAt(ui.Point{X: 600, Y: 390})
		tt.Frame()
		tt.ClickAt(ftxCenter(btn))
		tt.Frame()
		if tt.HasText("实时必填") || inst.GetFieldError("实时") != "" {
			t.Fatalf("onChange 项点图标不应误触发失焦校验: texts=%v err=%q", tt.Texts(), inst.GetFieldError("实时"))
		}
	})
}

// Round 18 复查回归（R18-01/02/03）：水平标签列自适应不截断、紧凑档固定
// 250 最大宽 + 按钮盒不裁图标、带 tooltip 字段的 Access 树序/Tab 顺序锁定。
func TestFormItemTooltipRound18Regressions(t *testing.T) {
	t.Run("R18-01HorizontalLabelNotTruncated", func(t *testing.T) {
		for _, dc := range []struct {
			name    string
			density ant.Density
			font    float32
		}{{"Standard", "", 14}, {"Compact", ant.Compact, 13}} {
			t.Run(dc.name, func(t *testing.T) {
				// 旧无 tooltip 水平：标准仍完整 84 DIP；紧凑保持旧 72 列行为。
				noTip := frmMount(t, 640, 300, dc.density, func() {
					ant.FormItem("常用收货地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("未加提示输入")) })
				}, ant.FormLayout(ant.FormLayoutHorizontal))
				defer noTip.Close()
				oldLab := frmFind(t, noTip, "常用收货地址")
				oldInput := frmInputByPlaceholder(t, noTip, "未加提示输入")
				if dc.density == "" {
					if oldLab.W < 6*dc.font-0.5 {
						t.Fatalf("无 tooltip 标准旧水平 6 字 label 应仍完整: %+v", oldLab)
					}
				}

				// 有 tooltip：6 字完整、图标/冒号/输入列不重叠；控件列统一扩宽。
				withTip := frmMount(t, 640, 660, dc.density, func() {
					ant.FormItem("常用收货地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("六字提示输入")) }, ant.FormItemTooltip("说明"))
					ant.FormItem("字段", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("短字提示输入")) }, ant.FormItemTooltip("短说明"))
					ant.FormItem("常用必填地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("必填提示输入")) }, ant.FormItemRequired(), ant.FormItemTooltip("必填说明"))
					for _, n := range []int{3, 4, 5, 7} {
						lab := strings.Repeat("界", n)
						ant.FormItem(lab, func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("边界输入"+lab)) }, ant.FormItemTooltip("边界说明"))
					}
				}, ant.FormLayout(ant.FormLayoutHorizontal))
				defer withTip.Close()
				for _, tc := range []struct {
					label string
					n     int
				}{{"常用收货地址", 6}, {"字段", 2}, {"常用必填地址", 6}, {"界界界", 3}, {"界界界界", 4}, {"界界界界界", 5}, {"界界界界界界界", 7}} {
					lab := frmFind(t, withTip, tc.label)
					if lab.W < float32(tc.n)*dc.font-0.5 {
						t.Fatalf("%s %q 带 tooltip 应完整可见(>=%v): %+v", dc.name, tc.label, float32(tc.n)*dc.font, lab)
					}
					btn := ftxButton(t, withTip, tc.label+" 字段说明")
					if btn.Bounds.X < lab.X+lab.W-0.5 || fexOverlap(btn.Bounds, lab) {
						t.Fatalf("%s %q 图标应与完整 label 不重叠: label=%+v btn=%+v", dc.name, tc.label, lab, btn.Bounds)
					}
					if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
						t.Fatalf("%s 图标盒不得小于图标字号 %v: %+v", dc.name, dc.font, btn.Bounds)
					}
				}
				colon := frmFind(t, withTip, ":")
				btn6 := ftxButton(t, withTip, "常用收货地址 字段说明")
				field6 := frmInputByPlaceholder(t, withTip, "六字提示输入")
				if colon.X < btn6.Bounds.X+btn6.Bounds.W-0.5 || fexOverlap(colon, btn6.Bounds) || field6.Bounds.X < colon.X+colon.W-0.5 || fexOverlap(field6.Bounds, colon) {
					t.Fatalf("%s 水平冒号/图标/控件列不应重叠: icon=%+v colon=%+v field=%+v", dc.name, btn6.Bounds, colon, field6.Bounds)
				}
				if oldInput.Bounds.X >= field6.Bounds.X {
					t.Fatalf("%s 带 tooltip 的 6 字行应扩宽 label 列并把控件列右移（不是只挤压 label）: oldX=%.2f newX=%.2f", dc.name, oldInput.Bounds.X, field6.Bounds.X)
				}
				// 混合行控件列仍对齐（本表统一富标签列宽）。
				for _, ph := range []string{"短字提示输入", "必填提示输入", "边界输入界界界界界界界"} {
					if f := frmInputByPlaceholder(t, withTip, ph); fexAbsFloat(f.Bounds.X-field6.Bounds.X) > 0.5 {
						t.Fatalf("%s 混合 label 长度行控件列应统一对齐: 六字X=%.2f %s.X=%.2f", dc.name, field6.Bounds.X, ph, f.Bounds.X)
					}
				}

				// Optional 可选文案 + tooltip：label/可选文案完整、顺序 label→可选→icon→冒号。
				optTT := frmMount(t, 640, 300, dc.density, func() {
					ant.FormItem("常用收货地址", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("可选提示输入")) }, ant.FormItemTooltip("说明"))
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
				defer optTT.Close()
				olab := frmFind(t, optTT, "常用收货地址")
				oopt := frmFind(t, optTT, "（可选）")
				obtn := ftxButton(t, optTT, "常用收货地址 字段说明")
				ocolon := frmFind(t, optTT, ":")
				if olab.W < 6*dc.font-0.5 || oopt.W < 4*dc.font-0.5 {
					t.Fatalf("%s 可选+tooltip 下 label/可选应完整: label=%+v opt=%+v", dc.name, olab, oopt)
				}
				if !(olab.X+olab.W <= oopt.X+0.5 && oopt.X+oopt.W <= obtn.Bounds.X+0.5 && obtn.Bounds.X+obtn.Bounds.W <= ocolon.X+0.5) {
					t.Fatalf("%s 顺序应 label→可选→icon→冒号: label=%+v opt=%+v icon=%+v colon=%+v", dc.name, olab, oopt, obtn.Bounds, ocolon)
				}
				// 空 label + tooltip：无可选文案、图标仍可用。
				emptyTT := frmMount(t, 480, 240, dc.density, func() {
					ant.FormItem("", func() {
						ant.TextInput(ui.NewSignal(""), ant.Placeholder("空标签输入2"), ant.AriaLabel("空标签控件2"))
					}, ant.FormItemTooltip("空标签提示2"))
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
				defer emptyTT.Close()
				if emptyTT.HasText("（可选）") || frmTextCount(emptyTT, "*") != 0 {
					t.Fatalf("%s 空 label+tooltip 不应显示可选/星号: texts=%v", dc.name, emptyTT.Texts())
				}
				if b := ftxButton(t, emptyTT, "字段说明"); b.Description != "空标签提示2" {
					t.Fatalf("%s 空 label tooltip 按钮不对: %+v", dc.name, b)
				}
			})
		}
	})

	t.Run("R18-02CompactMaxWidthAndButtonBox", func(t *testing.T) {
		long := "这是一段很长很长的字段提示文案用于验证在窄窗口中能够正确换行并且不会溢出窗口边界并且再多一些"
		for _, dc := range []struct {
			name    string
			density ant.Density
		}{{"Standard", ""}, {"Compact", ant.Compact}} {
			t.Run(dc.name, func(t *testing.T) {
				tok := ant.Light(ant.WithDensity(dc.density))
				wantBox := max(tok.Spacing*4, tok.FontSize)
				sig := ui.NewSignal("x")
				tt := ui.NewTester(func() {
					ant.Apply(ant.Light(ant.WithDensity(dc.density)))
					ui.Column().Style(s.Padding(24), s.Width(660)).Children(func() {
						ant.Form(func() {
							ant.FormItem("字段", func() { ant.TextInput(sig, ant.Placeholder("气泡输入")) }, ant.FormItemTooltip(long))
						})
					})
				}, 700, 420)
				defer tt.Close()
				tt.SetLocale("zh-Hans")
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				btn := ftxButton(t, tt, "字段 字段说明")
				if fexAbsFloat(btn.Bounds.W-wantBox) > 0.6 || fexAbsFloat(btn.Bounds.H-wantBox) > 0.6 {
					t.Fatalf("%s 图标按钮盒应=max(t.Space(4),t.FontSize)=%.1f（不小于图标 %.1f）: %+v", dc.name, wantBox, tok.FontSize, btn.Bounds)
				}
				formTip := frmFind(t, tt, long)
				if dc.density == ant.Compact && (formTip.W < 200 || formTip.H > 72) {
					t.Fatalf("紧凑档 tooltip 最大宽应固定 250 DIP（不得再缩为 187.5 多折行）: %+v", formTip)
				}
				// 与同窗口同为 compact 的 ant.Tooltip 对照（应同一最大宽/行数）。
				antTT := ui.NewTester(func() {
					ant.Apply(ant.Light(ant.WithDensity(dc.density)))
					ui.Column().Style(s.Padding(24), s.Width(660)).Children(func() {
						ant.Tooltip(long, func() { ant.Button("锚点") })
					})
				}, 700, 420)
				defer antTT.Close()
				antTT.SetLocale("zh-Hans")
				antTT.Frame()
				anchor := ftxButton(t, antTT, "锚点")
				ftxHover(antTT, anchor, 250*time.Millisecond)
				antTip := frmFind(t, antTT, long)
				if fexAbsFloat(formTip.W-antTip.W) > 10 || fexAbsFloat(formTip.H-antTip.H) > 3 {
					t.Fatalf("%s FormItemTooltip 应与 ant.Tooltip 最大宽一致（W差<=10，H差<=3）: form=%+v ant=%+v", dc.name, formTip, antTip)
				}
			})
		}
	})

	t.Run("R18-03AccessTreeOrderAndTab", func(t *testing.T) {
		type ev struct {
			role ui.AccessRole
			name string
		}
		collect := func(tt *ui.Tester) []ev {
			var out []ev
			for _, a := range tt.AccessAll() {
				if a.Bounds.W <= 0 || a.Bounds.H <= 0 {
					continue
				}
				switch {
				case a.Role == ui.RoleTextField && (a.Name == "字段A" || a.Name == "字段B"):
					out = append(out, ev{a.Role, a.Name})
				case a.Role == ui.RoleText && (a.Name == "字段A" || a.Name == "字段B"):
					out = append(out, ev{a.Role, a.Name})
				case a.Role == ui.RoleButton && a.Name == "字段A 字段说明":
					out = append(out, ev{a.Role, a.Name})
				}
			}
			return out
		}
		tt := frmMount(t, 480, 360, "", func() {
			ant.FormItem("字段A", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("A输入")) }, ant.FormItemTooltip("A提示"))
			ant.FormItem("字段B", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("B输入")) })
		})
		defer tt.Close()
		got := collect(tt)
		want := []ev{
			{ui.RoleTextField, "字段A"}, {ui.RoleText, "字段A"}, {ui.RoleButton, "字段A 字段说明"},
			{ui.RoleText, "字段B"}, {ui.RoleTextField, "字段B"},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("带 tooltip 字段接受树序应为 输入→label→按钮（无 tooltip 仍 label→输入）: got=%v want=%v", got, want)
		}
		tt.Key(0, ui.KeyTab)
		if f := ftxFocusName(tt); f != "字段A" {
			t.Fatalf("Tab1 应字段A 输入: %q", f)
		}
		tt.Key(0, ui.KeyTab)
		if f := ftxFocusName(tt); f != "字段A 字段说明" {
			t.Fatalf("Tab2 应字段A 图标: %q", f)
		}
		tt.Key(0, ui.KeyTab)
		if f := ftxFocusName(tt); f != "字段B" {
			t.Fatalf("Tab3 应字段B 输入: %q", f)
		}
		tt.Key(ui.Shift, ui.KeyTab)
		if f := ftxFocusName(tt); f != "字段A 字段说明" {
			t.Fatalf("ShiftTab 应回字段A 图标: %q", f)
		}

		noTip := frmMount(t, 480, 240, "", func() {
			ant.FormItem("字段B", func() { ant.TextInput(ui.NewSignal(""), ant.Placeholder("无提示B输入")) })
		})
		defer noTip.Close()
		ngot := collect(noTip)
		nwant := []ev{{ui.RoleText, "字段B"}, {ui.RoleTextField, "字段B"}}
		if !slices.Equal(ngot, nwant) {
			t.Fatalf("无 tooltip 字段应保持旧 Access 树序 label→输入: got=%v want=%v", ngot, nwant)
		}
		noTip.Key(0, ui.KeyTab)
		if f := ftxFocusName(noTip); f != "字段B" {
			t.Fatalf("无 tooltip Tab1 应仍直接到输入: %q", f)
		}
	})
}

// ftxNaturalWidth 用独立 ui.Row + SingleLine 文本测自然宽度，作为 R19-01 实绘
// label/可选文案宽度的对照（不经过 Form labelRow 的列宽估算）。
func ftxNaturalWidth(t *testing.T, density ant.Density, text string) float32 {
	t.Helper()
	tok := ant.Light(ant.WithDensity(density))
	tt := ui.NewTester(func() {
		ant.Apply(tok)
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			ui.Row().Children(func() {
				ui.Text(text).Style(s.FontSize(tok.FontSize), s.SingleLine(true))
			})
		})
	}, 1000, 100)
	defer tt.Close()
	tt.Frame()
	r, ok := tt.Find(text)
	if !ok {
		t.Fatalf("自然宽对照未找到文本 %q", text)
	}
	return r.W
}

func ftxWithOptionalLocale(t *testing.T, optional string, fn func()) {
	t.Helper()
	if optional == "" {
		fn()
		return
	}
	l := ant.DefaultLocale()
	l.FormOptional = optional
	ant.SetLocale(l)
	defer ant.SetLocale(ant.DefaultLocale())
	fn()
}

// Round 19 复查 R19-01：保守 ASCII 上界 + 65% 上限下的收缩优先级回归。
func TestFormItemTooltipWideGlyphAndCustomOptionalLayout(t *testing.T) {
	ant.SetLocale(ant.DefaultLocale())
	defer ant.SetLocale(ant.DefaultLocale())
	for _, dc := range []struct {
		name    string
		density ant.Density
		font    float32
	}{{"Standard", "", 14}, {"Compact", ant.Compact, 13}} {
		t.Run(dc.name+"/WideGlyphLabelsMatchNaturalWidth", func(t *testing.T) {
			labels := []string{
				"WWWWWWWW", "MMMMMMMMMM", "@@@@@@@@@@", "字段WWW", "Shipping WWW",
				"Shipping Address", "12345678901234567890", "URL / API Key", "Amount (USD)", "mixed W@%&",
				"😀😀😀😀😀😀😀😀", "🚀🚀🚀🚀🚀🚀🚀🚀", "👍👍👍👍👍👍👍👍",
				"☺☺☺☺☺☺☺☺", "⌫⌫⌫⌫⌫⌫⌫⌫", "ǄǄǄǄǄǄǄǄ",
				"😀😀😀😀昵称", "😀😀😀昵称", "👍👍👍👍收货人",
				"❤️❤️❤️❤️", "👨‍👩‍👧‍👦👨‍👩‍👧‍👦", "🏳️‍🌈🏳️‍🌈",
			}
			tt := frmMount(t, 700, 1500, dc.density, func() {
				for i := range labels {
					label := labels[i]
					sig := ui.NewSignal("x")
					ant.FormItem(label, func() {
						ant.TextInput(sig, ant.Placeholder("宽字输入-"+label))
					}, ant.FormItemTooltip("宽字说明"))
				}
			}, ant.FormLayout(ant.FormLayoutHorizontal))
			defer tt.Close()
			inputX := float32(-1)
			for _, label := range labels {
				nat := ftxNaturalWidth(t, dc.density, label)
				lab := frmFind(t, tt, label)
				if lab.W < nat-0.5 {
					t.Fatalf("%s %q 实绘宽 %.2f < 自然宽 %.2f（截断）", dc.name, label, lab.W, nat)
				}
				if lab.W > nat+1 {
					t.Fatalf("%s %q 实绘宽 %.2f 不应超过自然宽 %.2f 太多", dc.name, label, lab.W, nat)
				}
				btn := ftxButton(t, tt, label+" 字段说明")
				if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
					t.Fatalf("%s %q 图标盒应完整（>=%.1f）: %+v", dc.name, label, dc.font, btn.Bounds)
				}
				if btn.Bounds.X < lab.X+lab.W-0.5 || fexOverlap(btn.Bounds, lab) {
					t.Fatalf("%s %q 图标应在完整 label 之后且不重叠: label=%+v btn=%+v", dc.name, label, lab, btn.Bounds)
				}
				input := frmInputByPlaceholder(t, tt, "宽字输入-"+label)
				if fexOverlap(btn.Bounds, input.Bounds) || input.Bounds.X < btn.Bounds.X+btn.Bounds.W-0.5 {
					t.Fatalf("%s %q 图标不应与输入控件重叠: btn=%+v input=%+v", dc.name, label, btn.Bounds, input.Bounds)
				}
				if inputX < 0 {
					inputX = input.Bounds.X
				} else if fexAbsFloat(input.Bounds.X-inputX) > 0.5 {
					t.Fatalf("%s 宽字形/混合各行控件列起点应统一对齐: 首行X=%.2f %q.X=%.2f", dc.name, inputX, label, input.Bounds.X)
				}
			}
			// 冒号/图标/输入列不重叠（所有行图标/冒号列相同，取首行同基准）。
			colon := frmFind(t, tt, ":")
			firstBtn := ftxButton(t, tt, labels[0]+" 字段说明")
			firstInput := frmInputByPlaceholder(t, tt, "宽字输入-"+labels[0])
			if colon.X < firstBtn.Bounds.X+firstBtn.Bounds.W-0.5 || fexOverlap(colon, firstBtn.Bounds) ||
				colon.X+colon.W > firstInput.Bounds.X+0.5 || fexOverlap(colon, firstInput.Bounds) {
				t.Fatalf("%s 冒号应在图标后且不越过 label 行进入输入控件: icon=%+v colon=%+v input=%+v", dc.name, firstBtn.Bounds, colon, firstInput.Bounds)
			}
		})

		t.Run(dc.name+"/CustomOptionalShortLabels", func(t *testing.T) {
			cases := []struct {
				label, optional string
			}{
				{"ID", "OPTIONAL (WWW)"},
				{"ID", "WWW OPTIONAL"},
				{"ID", "WWWWWWWW"},
				{"姓名", "WWWWWWWW"},
				{"姓名", "WWWWWWWWWWWWWW"},
			}
			for _, tc := range cases {
				t.Run(tc.optional+"/"+tc.label, func(t *testing.T) {
					ftxWithOptionalLocale(t, tc.optional, func() {
						nl := ftxNaturalWidth(t, dc.density, tc.label)
						no := ftxNaturalWidth(t, dc.density, tc.optional)
						sig := ui.NewSignal("x")
						tt := frmMount(t, 700, 260, dc.density, func() {
							ant.FormItem(tc.label, func() {
								ant.TextInput(sig, ant.Placeholder("自定义可选输入"))
							}, ant.FormItemTooltip("说明"))
						}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
						defer tt.Close()
						lab, opt := frmFind(t, tt, tc.label), frmFind(t, tt, tc.optional)
						if lab.X <= 0 && lab.W <= 0 {
							t.Fatalf("%s 短 label 不应被压到零宽: %+v", dc.name, lab)
						}
						if lab.W < nl-0.5 {
							t.Fatalf("%s label %q 应完整可见（自然 %.2f）: %+v", dc.name, tc.label, nl, lab)
						}
						if opt.W < no-0.5 {
							t.Fatalf("%s 自定义可选文案 %q 应完整可见（自然 %.2f）: %+v", dc.name, tc.optional, no, opt)
						}
						btn := ftxButton(t, tt, tc.label+" 字段说明")
						colon := frmFind(t, tt, ":")
						input := frmInputByPlaceholder(t, tt, "自定义可选输入")
						if !(lab.X+lab.W <= opt.X+0.5 && opt.X+opt.W <= btn.Bounds.X+0.5 && btn.Bounds.X+btn.Bounds.W <= colon.X+0.5) {
							t.Fatalf("%s 顺序应 label→可选→icon→冒号: label=%+v opt=%+v btn=%+v colon=%+v", dc.name, lab, opt, btn.Bounds, colon)
						}
						if colon.X+colon.W > input.Bounds.X+0.5 || fexOverlap(colon, input.Bounds) || fexOverlap(btn.Bounds, input.Bounds) || fexOverlap(opt, btn.Bounds) {
							t.Fatalf("%s 冒号右缘应≤输入左缘且互不重叠: opt=%+v btn=%+v colon=%+v input=%+v", dc.name, opt, btn.Bounds, colon, input.Bounds)
						}
						if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
							t.Fatalf("%s 图标盒应完整: %+v", dc.name, btn.Bounds)
						}
						if frmAccessContains(tt, tc.optional) {
							t.Fatalf("%s 可选文案应视觉-only: %+v", dc.name, tt.AccessAll())
						}
					})
				})
			}
		})

		t.Run(dc.name+"/Narrow320CapShrinksOptionalNotLabel", func(t *testing.T) {
			ftxWithOptionalLocale(t, "WWWWWWWWWWWWWW", func() {
				nl := ftxNaturalWidth(t, dc.density, "姓名")
				no := ftxNaturalWidth(t, dc.density, "WWWWWWWWWWWWWW")
				sig := ui.NewSignal("x")
				tt := frmMount(t, 320, 260, dc.density, func() {
					ant.FormItem("姓名", func() {
						ant.TextInput(sig, ant.Placeholder("窄窗可选输入"))
					}, ant.FormItemTooltip("说明"))
				}, ant.FormLayout(ant.FormLayoutHorizontal), ant.FormRequiredMark(ant.FormRequiredMarkOptional))
				defer tt.Close()
				lab, opt := frmFind(t, tt, "姓名"), frmFind(t, tt, "WWWWWWWWWWWWWW")
				btn := ftxButton(t, tt, "姓名 字段说明")
				colon := frmFind(t, tt, ":")
				input := frmInputByPlaceholder(t, tt, "窄窗可选输入")
				if lab.W < nl-0.5 {
					t.Fatalf("%s 320 上限下应先裁可选文案，label %q 仍应完整: label=%+v nat=%.2f", dc.name, "姓名", lab, nl)
				}
				if opt.W <= 0 || opt.W >= no-0.5 {
					t.Fatalf("%s 320 超长可选文案应显著收缩但仍可见: opt=%+v nat=%.2f", dc.name, opt, no)
				}
				if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
					t.Fatalf("%s 320 下图标盒不得被裁: %+v", dc.name, btn.Bounds)
				}
				if colon.X+colon.W > input.Bounds.X+0.5 || fexOverlap(colon, input.Bounds) || fexOverlap(colon, btn.Bounds) {
					t.Fatalf("%s 320 下冒号右缘≤输入左缘、不重叠: btn=%+v colon=%+v input=%+v", dc.name, btn.Bounds, colon, input.Bounds)
				}
				for name, r := range map[string]ui.Rect{"label": lab, "opt": opt, "btn": btn.Bounds, "colon": colon, "input": input.Bounds} {
					if r.X < -0.5 || r.X+r.W > 320.5 {
						t.Fatalf("%s 320 %s 越出窗口: %+v", dc.name, name, r)
					}
				}
				if fexOverlap(lab, opt) || fexOverlap(opt, btn.Bounds) || fexOverlap(btn.Bounds, input.Bounds) || fexOverlap(opt, input.Bounds) || fexOverlap(lab, btn.Bounds) {
					t.Fatalf("%s 320 收缩后各子项不应重叠: label=%+v opt=%+v btn=%+v input=%+v", dc.name, lab, opt, btn.Bounds, input.Bounds)
				}
			})
		})

		t.Run(dc.name+"/Narrow320LongWideLabelClipsOnly", func(t *testing.T) {
			label := "WWWWWWWWWWWWWWWWWWWW"
			nat := ftxNaturalWidth(t, dc.density, label)
			sig := ui.NewSignal("x")
			tt := frmMount(t, 320, 260, dc.density, func() {
				ant.FormItem(label, func() {
					ant.TextInput(sig, ant.Placeholder("窄窗长字输入"))
				}, ant.FormItemTooltip("说明"))
			}, ant.FormLayout(ant.FormLayoutHorizontal))
			defer tt.Close()
			lab := frmFind(t, tt, label)
			btn := ftxButton(t, tt, label+" 字段说明")
			colon := frmFind(t, tt, ":")
			input := frmInputByPlaceholder(t, tt, "窄窗长字输入")
			if lab.W <= 0 || lab.W >= nat-0.5 {
				t.Fatalf("%s 320 65%% 上限下超长宽字形 label 应只裁剪且保持可见非零: lab=%+v nat=%.2f", dc.name, lab, nat)
			}
			if btn.Bounds.W < dc.font || btn.Bounds.H < dc.font {
				t.Fatalf("%s 320 超长 label 下图标盒不得被裁: %+v", dc.name, btn.Bounds)
			}
			if colon.X+colon.W > input.Bounds.X+0.5 || fexOverlap(colon, input.Bounds) || fexOverlap(btn.Bounds, colon) || fexOverlap(lab, btn.Bounds) {
				t.Fatalf("%s 320 长 label 下只裁 label、固定子项不重叠: label=%+v btn=%+v colon=%+v input=%+v", dc.name, lab, btn.Bounds, colon, input.Bounds)
			}
			for name, r := range map[string]ui.Rect{"label": lab, "btn": btn.Bounds, "colon": colon, "input": input.Bounds} {
				if r.X < -0.5 || r.X+r.W > 320.5 {
					t.Fatalf("%s 320 %s 越出窗口: %+v", dc.name, name, r)
				}
			}
		})
	}
}

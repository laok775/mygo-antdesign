package antmobile

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 关于未键名字面量的兼容边界：Go 要求未键名结构体字面量为每个字段都给出值
// （不能省略尾部字段），因此给结构体追加字段后，旧的“只写旧字段”的未键名
// 字面量仍会因 too few values 而编译失败——尾部追加并不能让这种旧源码零改动。
// 尾部追加守住的是：旧字段的相对顺序与类型完全不变（不被新字段挤占/错位），
// 未键名调用方只需在末尾补上新字段的零值即可继续使用且逐字段落位正确；
// 键值字面量则完全无需改动。若未来把新字段插回旧字段中间，本测试的未键名
// 字面量会因类型不符/落位错误而立即失败。

// TestFormItemConfigUnkeyedLiteralFieldOrder 用未键名字面量按旧字段顺序构造
// FormItemConfig（Value / Rules 与反馈/帮助第一包的 Errors / Warnings /
// HasFeedback / LabelHelp / HelpIcon 与 LabelContent、Dependencies /
// DependValidate、ValidateTrigger 只在末尾占位），验证旧字段全部落在旧位置，
// 后续字段确实位于末尾；并验证只写旧字段的键值字面量无需改动。
func TestFormItemConfigUnkeyedLiteralFieldOrder(t *testing.T) {
	invalidSig := ui.NewSignal(false)
	child := func() {}
	extraContent := func() {}
	arrowContent := func() {}
	// 旧字段顺序：Label, Required, Invalid, InvalidSignal, InvalidText, Help,
	// Child, Extra, ExtraContent, Arrow, ArrowIcon, ArrowContent；随后是依次
	// 追加的 Value, Rules, Errors, Warnings, HasFeedback, LabelHelp, HelpIcon,
	// LabelContent, Dependencies, DependValidate, ValidateTrigger。
	cfg := FormItemConfig{
		"姓名", true, true, invalidSig, "错误文案", "帮助文案",
		child, "额外文案", extraContent, true, IconRightOutline, arrowContent,
		nil, nil, nil, nil, false, "", "", nil, nil, nil,
		FormValidateTriggerInherit,
	}
	if cfg.Label != "姓名" || !cfg.Required || !cfg.Invalid {
		t.Errorf("旧位置 Label/Required/Invalid 落位错误: %+v", cfg)
	}
	if cfg.InvalidSignal != invalidSig {
		t.Error("旧位置 InvalidSignal 落位错误")
	}
	if cfg.InvalidText != "错误文案" || cfg.Help != "帮助文案" {
		t.Errorf("旧位置 InvalidText/Help 落位错误: %q/%q", cfg.InvalidText, cfg.Help)
	}
	if cfg.Child == nil || cfg.Extra != "额外文案" || cfg.ExtraContent == nil {
		t.Error("旧位置 Child/Extra/ExtraContent 落位错误")
	}
	if !cfg.Arrow || cfg.ArrowIcon != IconRightOutline || cfg.ArrowContent == nil {
		t.Error("旧位置 Arrow/ArrowIcon/ArrowContent 落位错误")
	}
	if cfg.Value != nil || cfg.Rules != nil {
		t.Error("末尾的 Value / Rules 零值占位落位错误")
	}
	if cfg.Errors != nil || cfg.Warnings != nil || cfg.HasFeedback || cfg.LabelHelp != "" || cfg.HelpIcon != "" {
		t.Error("末尾的 Errors / Warnings / HasFeedback / LabelHelp / HelpIcon 零值占位落位错误")
	}
	if cfg.LabelContent != nil {
		t.Error("末尾的 LabelContent 零值占位落位错误")
	}
	if cfg.Dependencies != nil || cfg.DependValidate != nil {
		t.Error("末尾的 Dependencies / DependValidate 零值占位落位错误")
	}
	if cfg.ValidateTrigger != FormValidateTriggerInherit {
		t.Error("末尾的 ValidateTrigger 零值占位落位错误")
	}

	// 未键名写法把后加字段值放在末尾时，Value / Rules、反馈/帮助及
	// LabelContent / Dependencies / DependValidate 字段应正确落位。
	reads := 0
	contentCalls := 0
	dependCalls := 0
	withNew := FormItemConfig{
		"邮箱", false, false, nil, "", "", nil, "", nil, false, "", nil,
		func() string { reads++; return "a@b.c" },
		[]FormRule{{Required: true}},
		[]string{"错误一", "错误二"}, []string{"警告一"}, true, "邮箱格式说明", IconExclamationCircleOutline,
		func() ui.Element { contentCalls++; return ui.Element{} },
		[]string{"邮箱", "密码"},
		func(string, map[string]string) string { dependCalls++; return "" },
		FormValidateTriggerBlur,
	}
	if withNew.Label != "邮箱" || withNew.Value == nil || len(withNew.Rules) != 1 {
		t.Fatal("未键名末尾 Value / Rules 未正确落位")
	}
	if got := withNew.Value(); got != "a@b.c" || reads != 1 {
		t.Errorf("Value 调用结果=%q reads=%d，want a@b.c / 1", got, reads)
	}
	if !withNew.Rules[0].Required {
		t.Error("Rules 字段内容落位错误")
	}
	if len(withNew.Errors) != 2 || len(withNew.Warnings) != 1 || !withNew.HasFeedback ||
		withNew.LabelHelp != "邮箱格式说明" || withNew.HelpIcon != IconExclamationCircleOutline {
		t.Errorf("末尾的 Errors/Warnings/HasFeedback/LabelHelp/HelpIcon 落位错误: %+v", withNew)
	}
	if withNew.LabelContent == nil {
		t.Fatal("未键名末尾 LabelContent 未正确落位")
	}
	withNew.LabelContent()
	if contentCalls != 1 {
		t.Errorf("LabelContent 调用次数=%d，want 1", contentCalls)
	}
	if len(withNew.Dependencies) != 2 || withNew.Dependencies[0] != "邮箱" || withNew.Dependencies[1] != "密码" {
		t.Fatalf("未键名末尾 Dependencies 未正确落位: %v", withNew.Dependencies)
	}
	if withNew.DependValidate == nil {
		t.Fatal("未键名末尾 DependValidate 未正确落位")
	}
	withNew.DependValidate("a@b.c", map[string]string{"邮箱": "a@b.c", "密码": "x"})
	if dependCalls != 1 {
		t.Errorf("DependValidate 调用次数=%d，want 1", dependCalls)
	}
	if withNew.ValidateTrigger != FormValidateTriggerBlur {
		t.Errorf("未键名末尾 ValidateTrigger 未正确落位: %v", withNew.ValidateTrigger)
	}

	// 只写旧字段的键值字面量（Round 7 之前的常见写法）无需任何改动。
	keyed := FormItemConfig{
		Label: "姓名", Required: true, Invalid: false, InvalidSignal: invalidSig,
		InvalidText: "错误文案", Help: "帮助文案", Child: child, Extra: "额外文案",
		ExtraContent: extraContent, Arrow: true, ArrowIcon: IconRightOutline,
		ArrowContent: arrowContent,
	}
	if keyed.Label != "姓名" || keyed.InvalidSignal != invalidSig || keyed.Child == nil {
		t.Error("旧键值字面量落位错误")
	}
	if keyed.Value != nil || keyed.Rules != nil {
		t.Error("旧键值字面量未设置的新字段应为零值")
	}
	if keyed.Errors != nil || keyed.Warnings != nil || keyed.HasFeedback || keyed.LabelHelp != "" || keyed.HelpIcon != "" {
		t.Error("旧键值字面量未设置的反馈/帮助字段应为零值")
	}
	if keyed.LabelContent != nil {
		t.Error("旧键值字面量未设置的 LabelContent 应为零值")
	}
	if keyed.Dependencies != nil || keyed.DependValidate != nil {
		t.Error("旧键值字面量未设置的 Dependencies / DependValidate 应为零值")
	}
	if keyed.ValidateTrigger != FormValidateTriggerInherit {
		t.Errorf("旧键值字面量未设置的 ValidateTrigger 应为零值 Inherit: %v", keyed.ValidateTrigger)
	}
}

// TestListItemUnkeyedLiteralFieldOrder 同上：TitleContent 只能在 ListItem 末尾，
// 旧字段顺序不变；只写旧字段的键值字面量无需改动。
func TestListItemUnkeyedLiteralFieldOrder(t *testing.T) {
	children := func() {}
	descriptionContent := func() {}
	extraContent := func() {}
	prefix := func() {}
	arrowContent := func() {}
	onClick := func() {}
	// 旧字段顺序：Title, Description, Extra, Children, DescriptionContent,
	// ExtraContent, Prefix, Arrow, ArrowIcon, ArrowContent, Clickable,
	// HideArrow, Disabled, OnClick；随后是末尾追加的 TitleContent。
	item := ListItem{
		"订单详情", "说明文案", "查看", children, descriptionContent,
		extraContent, prefix, true, IconRightOutline, arrowContent,
		true, true, true, onClick,
		nil,
	}
	if item.Title != "订单详情" || item.Description != "说明文案" || item.Extra != "查看" {
		t.Errorf("旧位置 Title/Description/Extra 落位错误: %+v", item)
	}
	if item.Children == nil || item.DescriptionContent == nil || item.ExtraContent == nil {
		t.Error("旧位置 Children/DescriptionContent/ExtraContent 落位错误")
	}
	if item.Prefix == nil || !item.Arrow || item.ArrowIcon != IconRightOutline || item.ArrowContent == nil {
		t.Error("旧位置 Prefix/Arrow/ArrowIcon/ArrowContent 落位错误")
	}
	if !item.Clickable || !item.HideArrow || !item.Disabled || item.OnClick == nil {
		t.Error("旧位置 Clickable/HideArrow/Disabled/OnClick 落位错误")
	}
	if item.TitleContent != nil {
		t.Error("末尾的 TitleContent 零值占位落位错误")
	}

	// 未键名写法把 TitleContent 放在最后一位时应正确落位。
	node := func() {}
	withNew := ListItem{
		"订单详情", "", "", nil, nil, nil, nil, false, "", nil,
		false, false, false, nil,
		node,
	}
	if withNew.Title != "订单详情" || withNew.TitleContent == nil {
		t.Fatal("未键名末尾 TitleContent 未正确落位")
	}

	// 只写旧字段的键值字面量无需任何改动。
	keyed := ListItem{
		Title: "订单详情", Description: "说明文字", Extra: "查看",
		Children: children, DescriptionContent: descriptionContent,
		ExtraContent: extraContent, Prefix: prefix, Arrow: true,
		ArrowIcon: IconRightOutline, ArrowContent: arrowContent,
		Clickable: true, HideArrow: true, Disabled: true, OnClick: onClick,
	}
	if keyed.Title != "订单详情" || keyed.OnClick == nil || keyed.ArrowContent == nil {
		t.Error("旧键值字面量落位错误")
	}
	if keyed.TitleContent != nil {
		t.Error("旧键值字面量未设置的 TitleContent 应为零值")
	}
}

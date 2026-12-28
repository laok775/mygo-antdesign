package antmobile

import (
	"fmt"
	"reflect"
	"regexp"
	"sync"
	"unicode/utf8"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form / FormItem（antd-mobile v5.43.0 自建，docs/design/16 §6.5）。
//
// 视觉规格（form.css / form-item.css）：Form 内部由 List 承载（行左内边距
// 16px、content 右内边距 12px、body 仅上下 1px 边）；每项 content 顶边为
// 1px 分隔线（首项与 body 上边合并）；主区上下 12px。水平布局 label 作
// prefix：宽 6.8em（17px 字号下 115.6px）、右内边距 12px、上下 12px、
// TextSecondary 色、行高 1.5；必填星号绝对定位 left -0.6em、Danger 色、
// SimSun。垂直布局 label 在主区顶部：15px、下边距 4px。child 区为
// flex 且子项 flex:auto；错误文案 Danger、警告 Warning，均上边距 4px；
// footer 内边距 20px 12px。校验状态由应用侧驱动：静态 Invalid 或响应式
// InvalidSignal（优先）。

// FormItemConfig 描述一个表单项。
type FormItemConfig struct {
	// Label 左侧标签（水平布局作 prefix，垂直布局作标题）。
	Label string
	// Required 必填标记（label 前红色星号）。只控制星号显示，不参与 Rules
	// 校验；规则必填请用 FormRule.Required（两者可同时设置）。
	Required bool
	// Invalid 错误态（输入高亮 + 错误文案红字）。
	Invalid bool
	// InvalidSignal 动态错误态（可选）。非 nil 时优先于 Invalid，并随其变化
	// 刷新错误文案以及子控件的 Invalid / Description 无障碍状态。
	InvalidSignal *ui.Signal[bool]
	// InvalidText 错误文案（Invalid 时显示）。
	InvalidText string
	// Help 帮助文案（错误文案优先于它）。
	Help string
	// Value 提交时读取本项当前值，供 Rules 校验（通常传信号读取函数，如
	// sig.Get）。可组合多个信号（如 func() string { return a.Get() + b.Get() }），
	// 每次提交都会重新调用，不缓存。Value 为 nil 时按空串 "" 处理：Required
	// 将其视为空值而失败，未设 Required 时 MinLen/MaxLen 与合法 Pattern 跳过
	// 空串（非法 Pattern 仍失败），Validator 仍以空串调用。没有 Rules 的项
	// 完全不调用 Value。
	Value func() string
	// Rules 同步字符串校验规则（见 FormRule），仅在 Form 提交时按 items 顺序
	// 校验，本阶段不做 blur/change 实时校验。nil / 空切片表示本项不参与规则
	// 校验，走旧表单路径。成功提交会清空本项规则错误；含 Rules 的项即使外部
	// Invalid / InvalidSignal 为真也会参与校验（外部 invalid 只影响显示优先级
	// 与子控件无障碍状态，不拦截提交）。
	Rules []FormRule
	// Child 控件区内容闭包（Input / Picker 行等）。
	Child func()
	// Extra 右侧附加文案（对应 antd-mobile FormItem 的 extra 字符串形态：
	// 弱色 15px、行高 1.5、左内边距 12px、最大宽度为右槽区域的 70%、单行
	// 截断）。ExtraContent 非 nil 时忽略本字段。
	Extra string
	// ExtraContent 右侧任意节点（Badge / Switch / Button / 图标等，对应
	// antd-mobile FormItem 的 extra ReactNode 形态）。非 nil 时优先于 Extra
	// 并忽略之；沿用 List.Item extra 槽位：不伸缩、左内边距 12px、弱色
	// 15px、行高 1.5、最大宽度为右槽区域的 70%，内容水平排列并垂直居中；
	// 不套用字符串的 SingleLine 截断，由内容自行控制。nil 回落 Extra；非 nil
	// 即使不绘制节点也占用槽位，空槽请传 nil。
	ExtraContent func()
	// Arrow 是否显示右箭头（对应 antd-mobile FormItem 的 arrow）。单独置
	// true 仍只显示箭头，不会因此让整行可点击或获得按钮语义；箭头固定位于
	// Extra 之后的最右侧。
	Arrow bool
	// ArrowIcon 自定义右箭头（SVG 源码常量，对应 antd-mobile arrowIcon 的
	// 图形形态）。非空即显示并替换默认 IconRightOutline（19DIP Light 色、
	// 左内边距 4px）；空串或无效源码沿用 Arrow 的显隐规则并回落默认箭头。
	// ArrowContent 非 nil 时忽略本字段。
	ArrowIcon string
	// ArrowContent 自定义右箭头节点（对应 antd-mobile arrow / arrowIcon 的
	// ReactNode 形态）。非 nil 即显示并优先于 ArrowIcon 与默认箭头；仍占原
	// 箭头槽位（左内边距 4px），节点自身颜色/尺寸不强制为 19DIP Light。nil
	// 回落 ArrowIcon / 默认箭头；非 nil 即视为提供箭头，不需要箭头请传 nil。
	ArrowContent func()
}

// FormRule 一条同步字符串校验规则。Form 提交时按表单 items 顺序、每项按
// Rules 切片顺序评估，某项取第一条失败规则的文案作为唯一错误；所有含 Rules
// 的项都会被评估（不因前一项失败而短路）。
//
// 单条规则内部按以下顺序检查，遇第一个失败即返回：
//  1. Required：仅当 value == "" 时失败。不会自动 trim，纯空白字符串视为
//     非空（对齐 async-validator 默认 whitespace=false 的上游行为；如需把
//     空白判为空，请用 Validator 或自行 trim 后再传 Value）。
//  2. Pattern 编译：Pattern 非空时按 Go regexp 编译；编译失败按本规则校验
//     失败处理（返回 Message 或本地化 FormPattern），绝不 panic。即使 value
//     为空，未设 Required 时非法 Pattern 也会失败（尽早暴露错误配置）。
//  3. MinLen / MaxLen：仅在 value 非空时检查，0（或负数）表示未设置；长度
//     按 rune 计数（utf8.RuneCountInString，中文/emoji 每个算一个字符）。
//  4. Pattern 匹配：合法 Pattern 仅对非空 value 检查；未设 Required 的空串
//     跳过长度检查与正则匹配（对齐 async-validator 可选规则跳过空值）。
//  5. Validator：非 nil 时总会调用（包括未设 Required 的空串），返回非空
//     字符串即作为错误消息；其返回值优先于 Message，原样展示，不再套用
//     默认文案。
//
// 第 1–4 步的内置规则失败时，Message 非空则用 Message，否则回退当前
// Locale 的 FormRequired / FormPattern / FormMinLenFormat / FormMaxLenFormat
// （空字段回退 DefaultLocale）。零值 FormRule（各字段均为零）无约束，通过。
//
// 本阶段仅支持同步字符串规则：异步校验、字段依赖（dependencies）、
// FormInstance、初始值、blur/change 实时校验与 hasFeedback/helpIcon 均未
// 实现。Required 只负责校验，label 前的必填星号仍由 FormItemConfig.Required
// 控制，不会从 Rules 自动推导。
type FormRule struct {
	// Required 必填：仅 value == "" 失败（不 trim，纯空格算非空）。
	Required bool
	// Pattern Go regexp（RE2）语法；非空时编译并按此匹配，编译失败视为该
	// 规则失败（不 panic）。
	Pattern string
	// MinLen / MaxLen 字符数上下限（按 rune 计；0 或负数表示未设置）。
	MinLen int
	MaxLen int
	// Validator 自定义校验：接收原始 value（不 trim），返回非空字符串即错误
	// 消息（原样显示）；返回空串表示通过。nil 表示未设置。
	Validator func(value string) string
	// Message 内置规则（Required / Pattern / MinLen / MaxLen）失败时的文案；
	// 空串则用当前 Locale 的默认文案。不影响 Validator 的返回值。
	Message string
}

// FormOption 定制表单容器。
type FormOption func(*formConfig)

type formConfig struct {
	header           string
	footer           func()
	footerSubmit     func(submit func())
	onSubmit         func()
	onFinishFailed   func()
	onValidateFailed func(errors []string)
	vertical         bool
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
//
// 旧式用法下，若 footer 内的 Button 没有自己的 ButtonOnClick，Form 会把
// FormOnSubmit 自动接到这个按钮的点击 / 键盘激活上；按钮自带 OnClick 的
// 常规按钮（如「重置」）不会触发提交。footer 内放多个按钮或需要把提交
// 接到自定义控件时，请改用 FormFooterSubmit 显式传入 submit。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormFooterSubmit 显式构建底部区并把 submit 回调交给闭包：提交按钮直接
// 用 ButtonOnClick(submit)（键盘 Enter 同样有效），重置按钮只绑定自己的
// 回调，互不干扰：
//
//	antmobile.Form(items,
//	    antmobile.FormFooterSubmit(func(submit func()) {
//	        antmobile.Button("重置", antmobile.ButtonOnClick(reset))
//	        antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary),
//	            antmobile.ButtonBlock(), antmobile.ButtonOnClick(submit))
//	    }),
//	    antmobile.FormOnSubmit(save))
//
// 同时设置 FormFooterSubmit 与 FormFooter 时以 FormFooterSubmit 为准。
func FormFooterSubmit(build func(submit func())) FormOption {
	return func(c *formConfig) { c.footerSubmit = build }
}

// FormOnSubmit 提交回调：由 FormFooterSubmit 显式传入的 submit 触发；旧式
// FormFooter 中无自身 OnClick 的提交按钮也会自动绑定（见 FormFooter）。
// 含 Rules 的表单仅在全部规则通过时调用一次；无 Rules 的旧表单仍直接调用，
// 不受外部 Invalid / InvalidSignal 影响。
func FormOnSubmit(fn func()) FormOption { return func(c *formConfig) { c.onSubmit = fn } }

// FormOnFinishFailed 规则校验失败回调：每次提交时存在项含 Rules 且校验失败，
// 调用一次（同一提交只调用一次），同时不调用 FormOnSubmit。调用时所有含
// Rules 的项已完成评估并写回规则错误，界面经信号刷新显示错误。仅在没有任何
// 含 Rules 的项时永不调用（旧无规则表单行为不变）；外部 Invalid / InvalidSignal
// 不拦截提交，也不会触发本回调。
func FormOnFinishFailed(fn func()) FormOption {
	return func(c *formConfig) { c.onFinishFailed = fn }
}

// FormOnValidateFailed 可选的校验失败明细回调：参数按 items 顺序列出本次
// 提交每个失败项的首条错误文案（通过项不出现）。与 FormOnFinishFailed 在
// 同一次失败提交中各调用一次，先调用本回调再调用 FormOnFinishFailed。
// 无 Rules 的表单不调用。回调收到的切片为本次提交的独立副本。
func FormOnValidateFailed(fn func(errors []string)) FormOption {
	return func(c *formConfig) { c.onValidateFailed = fn }
}

// FormVertical 垂直布局（label 在控件上方，15px + 4px 下边距；默认水平
// 布局 label 在左侧作 prefix，宽 6.8em）。
func FormVertical(b bool) FormOption { return func(c *formConfig) { c.vertical = b } }

// formRuleError 评估单条规则：通过返回 ""，失败返回首条错误文案。顺序与
// 空值约定见 FormRule godoc。
func formRuleError(rule FormRule, value string) string {
	l, def := installedLocale(), DefaultLocale()
	msg := rule.Message
	if rule.Required && value == "" {
		if msg != "" {
			return msg
		}
		return locOr(l.FormRequired, def.FormRequired)
	}
	var re *regexp.Regexp
	if rule.Pattern != "" {
		compiled, err := regexp.Compile(rule.Pattern)
		if err != nil {
			// 编译失败按校验失败处理（即使 value 为空），不 panic。
			if msg != "" {
				return msg
			}
			return locOr(l.FormPattern, def.FormPattern)
		}
		re = compiled
	}
	if value != "" {
		runes := utf8.RuneCountInString(value)
		if rule.MinLen > 0 && runes < rule.MinLen {
			if msg != "" {
				return msg
			}
			return fmt.Sprintf(locOr(l.FormMinLenFormat, def.FormMinLenFormat), rule.MinLen)
		}
		if rule.MaxLen > 0 && runes > rule.MaxLen {
			if msg != "" {
				return msg
			}
			return fmt.Sprintf(locOr(l.FormMaxLenFormat, def.FormMaxLenFormat), rule.MaxLen)
		}
		if re != nil && !re.MatchString(value) {
			if msg != "" {
				return msg
			}
			return locOr(l.FormPattern, def.FormPattern)
		}
	}
	if rule.Validator != nil {
		if errText := rule.Validator(value); errText != "" {
			return errText
		}
	}
	return ""
}

// formRulesError 按 Rules 切片顺序取第一条失败规则的文案；全通过返回 ""。
func formRulesError(rules []FormRule, value string) string {
	for _, rule := range rules {
		if msg := formRuleError(rule, value); msg != "" {
			return msg
		}
	}
	return ""
}

// Form 表单容器（项切片驱动；提交按钮由 FormFooter 提供）：
//
//	antmobile.Form([]antmobile.FormItemConfig{
//	    {Label: "姓名", Required: true, Child: func() { antmobile.Input(name) }},
//	}, antmobile.FormFooter(func() { antmobile.Button("提交", ...) }))
//
// 含 Rules 的表单项在提交（FormFooter 自动绑定按钮 / FormFooterSubmit 的
// submit）时同步校验：按 items 顺序评估所有含 Rules 的项（不短路），每项取
// 第一条失败规则文案；失败时写回该项内部错误信号、调用 FormOnFinishFailed
// （以及可选的 FormOnValidateFailed）一次，不调用 FormOnSubmit；全部通过时
// 清空规则错误并调用 FormOnSubmit 一次。无 Rules 的表单完全保留旧行为（直接
// 提交，不调用失败回调）；外部 Invalid / InvalidSignal 只影响显示文案优先级
// 与子控件 Invalid/Description，不拦截提交，也不会被规则校验写入。
func Form(items []FormItemConfig, opts ...FormOption) ui.Element {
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

	// 仅给含 Rules 的项创建内部规则错误信号；无 Rules 的旧路径不创建额外
	// 状态，渲染与提交均与旧实现一致。
	ruleErrs := make([]*ui.Signal[string], len(items))
	hasRules := false
	for i := range items {
		if len(items[i].Rules) > 0 {
			ruleErrs[i] = ui.NewSignal("")
			hasRules = true
		}
	}
	submit := func() {
		if !hasRules {
			// 无 Rules：旧语义原样直接提交；外部 invalid 不拦截。
			if cfg.onSubmit != nil {
				cfg.onSubmit()
			}
			return
		}
		var errs []string
		failed := false
		for i := range items {
			if ruleErrs[i] == nil {
				continue
			}
			value := ""
			if items[i].Value != nil {
				value = items[i].Value()
			}
			msg := formRulesError(items[i].Rules, value)
			ruleErrs[i].Set(msg)
			if msg != "" {
				failed = true
				errs = append(errs, msg)
			}
		}
		if failed {
			if cfg.onValidateFailed != nil {
				cfg.onValidateFailed(errs)
			}
			if cfg.onFinishFailed != nil {
				cfg.onFinishFailed()
			}
			return
		}
		if cfg.onSubmit != nil {
			cfg.onSubmit()
		}
	}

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
			// List body：仅上下 1px 边、背景 Background、裁切圆角/内线。
			body := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Overflow(s.Clip),
			)
			body.Children(func() {
				for i := range items {
					formItem(&items[i], tok, cfg.vertical, i > 0, ruleErrs[i])
				}
			})
		}
		if cfg.footer != nil || cfg.footerSubmit != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			footer.Children(func() {
				if cfg.footerSubmit != nil {
					cfg.footerSubmit(submit)
					return
				}
				// 旧式 FormFooter：无自身 OnClick 的 Button 在构建期自动继承
				// 提交回调（Button 优先读取该作用域；多个按钮互不影响，键盘
				// 激活也走 Button 的 OnClick，不再用 footer 级指针监听——那会
				// 把重置按钮和空白区点击也算成提交）。
				// 只有 onSubmit 的旧路径条件不变；含 Rules 时即使没有
				// onSubmit（仅设置了失败回调）也要能经由按钮触发校验。
				if cfg.onSubmit != nil || hasRules {
					pushFormSubmitScope(c, submit)
					defer popFormSubmitScope(c)
				}
				cfg.footer()
			})
		}
	})
	return root
}

// formSubmitScopes 记录当前正在构建的旧式 Form footer 的提交回调。以
// *ui.Context 分桶（一个窗口一个上下文），构建期同步 push/pop；Button 只在
// 自己的 ButtonOnClick 未设置时继承，避免干扰 footer 内的重置 / 取消按钮。
var formSubmitScopes = struct {
	sync.Mutex
	byContext map[*ui.Context][]func()
}{byContext: map[*ui.Context][]func(){}}

func pushFormSubmitScope(c *ui.Context, submit func()) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	formSubmitScopes.byContext[c] = append(formSubmitScopes.byContext[c], submit)
}

func popFormSubmitScope(c *ui.Context) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) <= 1 {
		delete(formSubmitScopes.byContext, c)
		return
	}
	formSubmitScopes.byContext[c] = stack[:len(stack)-1]
}

func activeFormSubmit(c *ui.Context) func() {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

// formItemScope 是构建 FormItem.Child 时传递给子输入控件的无障碍上下文：
// 未显式给 AriaLabel 的字段继承可见 Label，帮助/错误文案作为 Description；
// invalid 可与 InvalidSignal 绑定，动态刷新输入框状态。
type formItemScope struct {
	label        string
	labelElement ui.Element
	description  func() string
	invalid      func() bool
}

// formItemScopeState 是随局部主题指针继承的构建上下文（与 ant 的 buildScope
// 同思路）：base 返回未淡化的基准主题，markers 把作用域身份挂在基准主题的
// 逐字段拷贝上；item 为 nil 表示只是 Sub 的主题继承锚点。
//
// marker 保留 InactiveAccent，非活动窗口由 MyGo 绘制期淡化（构建期 t.Accent
// 仍是激活色，不会烘焙灰）；销毁/换主题时把 marker 还进按窗口的复用池，
// 下一轮同内容重建复用同一指针，避免 engine.dims 的淡化缓存随动态表单增长。
type formItemScopeState struct {
	item    *formItemScope
	ctx     *ui.Context
	base    func() *ui.Theme
	markers map[*ui.Theme]*ui.Theme
	// local 表示 base 固定为 antmobile.Sub 的局部主题；顶层 FormItem 跟随
	// 窗口主题（base 经 ctx.Theme() 动态读取），裸 ui.Themed 不支持。
	local bool
	// tok 是 marker 继承的 MobileToken；tokenOf 经 formItemScopes 取回，
	// 不再把临时 marker 指针记进弱键 tokenOfTh 表。
	tok *MobileToken
}

type formScopeMarkerPool struct {
	mu        sync.Mutex
	buckets   []*formScopeMarkerBucket
	live      int
	peak      int
	freeCount int
}

// formScopeMarkerPool 与 ant.markerPool 同策略：按可见主题内容分桶；窗口
// 激活时空闲 bucket 上限 2×peak，非活动窗口保留全部主题桶（MyGo engine.dims
// 按 marker 指针缓存淡化副本，淘汰后主题再轮转只会制造新的缓存条目）。
type formScopeMarkerBucket struct {
	theme ui.Theme
	free  []*ui.Theme
}

func markerThemesEqual(a, b *ui.Theme) bool {
	if a == nil || b == nil {
		return a == b
	}
	if *a == *b {
		return true
	}
	va, vb := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	typ := va.Type()
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath != "" {
			continue
		}
		x, y := va.Field(i), vb.Field(i)
		if !x.CanInterface() || !y.CanInterface() || x.Interface() != y.Interface() {
			return false
		}
	}
	return true
}

// formScopeMarkerPools 用弱引用窗口 Context 作 key：池里只有 marker 主题，
// 不能强引用窗口/engine 导致多窗口反复创建后 Context 无法回收。
var formScopeMarkerPools sync.Map // map[weak.Pointer[ui.Context]]*formScopeMarkerPool

func formScopeMarkerPoolOf(c *ui.Context) *formScopeMarkerPool {
	key := weak.Make(c)
	if v, ok := formScopeMarkerPools.Load(key); ok {
		return v.(*formScopeMarkerPool)
	}
	p := &formScopeMarkerPool{}
	if v, loaded := formScopeMarkerPools.LoadOrStore(key, p); loaded {
		return v.(*formScopeMarkerPool)
	}
	// 顺带清掉已关闭窗口的死弱键项。
	formScopeMarkerPools.Range(func(k, val any) bool {
		if k.(weak.Pointer[ui.Context]).Value() == nil {
			formScopeMarkerPools.Delete(k)
		}
		return true
	})
	return p
}

func (p *formScopeMarkerPool) bucketIndexLocked(theme *ui.Theme) int {
	for i, b := range p.buckets {
		if markerThemesEqual(&b.theme, theme) {
			return i
		}
	}
	return -1
}

func (p *formScopeMarkerPool) removeBucketLocked(i int) {
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = nil
	p.buckets = p.buckets[:len(p.buckets)-1]
}

func (p *formScopeMarkerPool) moveBucketToEndLocked(i int) {
	if i < 0 || i == len(p.buckets)-1 {
		return
	}
	b := p.buckets[i]
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = b
}

func (p *formScopeMarkerPool) take(base *ui.Theme) *ui.Theme {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live++
	if p.live > p.peak {
		p.peak = p.live
	}
	i := p.bucketIndexLocked(base)
	if i < 0 {
		return nil
	}
	b := p.buckets[i]
	if len(b.free) == 0 {
		p.moveBucketToEndLocked(i)
		return nil
	}
	m := b.free[len(b.free)-1]
	b.free[len(b.free)-1] = nil
	b.free = b.free[:len(b.free)-1]
	p.freeCount--
	if len(b.free) == 0 {
		p.removeBucketLocked(i)
	} else {
		p.moveBucketToEndLocked(i)
	}
	return m
}

func (p *formScopeMarkerPool) put(m *ui.Theme, active bool) {
	if m == nil {
		return
	}
	p.mu.Lock()
	i := p.bucketIndexLocked(m)
	if i < 0 {
		p.buckets = append(p.buckets, &formScopeMarkerBucket{theme: *m})
		i = len(p.buckets) - 1
	} else {
		p.moveBucketToEndLocked(i)
		i = len(p.buckets) - 1
	}
	p.buckets[i].free = append(p.buckets[i].free, m)
	p.freeCount++
	if p.live > 0 {
		p.live--
	}
	// 窗口激活时 engine.dims 已清空，可把空闲 bucket 淘汰到 2×peak；非活动
	// 窗口里每个可见主题的 marker 指针都进了 engine.dims，淘汰后主题再轮转
	// 回来又会分配新指针并再增一条缓存，因此非活动期间保留全部主题桶（按
	// 可见主题数增长，与 MyGo 缓存同阶；同一组主题重复轮转不再增长）。
	if active {
		for p.freeCount > 2*p.peak && len(p.buckets) > 0 {
			b := p.buckets[0]
			m := b.free[len(b.free)-1]
			b.free[len(b.free)-1] = nil
			b.free = b.free[:len(b.free)-1]
			p.freeCount--
			if len(b.free) == 0 {
				p.removeBucketLocked(0)
			}
			_ = m
		}
	}
	p.mu.Unlock()
}

var formItemScopes sync.Map // map[*ui.Theme]*formItemScopeState

func formItemScopeForTheme(th *ui.Theme) *formItemScopeState {
	if th == nil {
		return nil
	}
	v, ok := formItemScopes.Load(th)
	if !ok {
		return nil
	}
	return v.(*formItemScopeState)
}

func activeFormItemScope(c *ui.Context) (formItemScope, bool) {
	st := formItemScopeForTheme(themeOf(c))
	if st == nil || st.item == nil {
		return formItemScope{}, false
	}
	return *st.item, true
}

// formItemScopeThemed 为 FormItem.Child 建立作用域并用主题函数包住子树。
func formItemScopeThemed(c *ui.Context, scope formItemScope) ui.Element {
	st := &formItemScopeState{
		item:    &scope,
		ctx:     c,
		markers: map[*ui.Theme]*ui.Theme{},
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil {
		st.ctx, st.base = p.ctx, p.base
		st.local = p.local
	}
	if st.base == nil {
		// 顶层：跟随窗口主题（SetTheme 换指针后函数重算）。构建时位于裸
		// ui.Themed 内的初始读取仍得到外层局部主题，但裸 ui.Themed 不提供
		// 可追踪的局部主题来源，SetTheme 后会回到窗口主题：不受支持，
		// 局部主题请使用 antmobile.Sub（固定 base，不跟随窗口）。
		baseCtx := st.ctx
		st.base = func() *ui.Theme { return baseCtx.Theme() }
	}
	return formItemScopeThemedState(st)
}

// formItemScopeThemedState 把已建立的作用域状态变成 ui.Themed 子树，并在
// 子树移除时注销/归还 marker；主题函数读取的 ctx.Theme() 会随窗口 SetTheme
// 重算，换到新基准主题的 marker。
func formItemScopeThemedState(st *formItemScopeState) ui.Element {
	ui.OnCleanup(func() {
		p := formScopeMarkerPoolOf(st.ctx)
		active := st.ctx == nil || st.ctx.WindowActive().Get()
		for b, m := range st.markers {
			formItemScopes.CompareAndDelete(m, st)
			p.put(m, active)
			delete(st.markers, b)
		}
		st.markers = nil
	})
	return ui.Themed(st.themeNow)
}

// themeNow 返回本作用域此刻应使用的 marker 主题。
func (st *formItemScopeState) themeNow() *ui.Theme {
	if st.base == nil {
		return nil
	}
	base := st.base()
	if base == nil {
		return nil
	}
	if m := st.markers[base]; m != nil {
		return m
	}
	p := formScopeMarkerPoolOf(st.ctx)
	active := st.ctx == nil || st.ctx.WindowActive().Get()
	// 先占新主题的 marker，再归还旧版：切换过渡期旧 marker 仍计入 live，
	// peak 包含「替换期同时在用的 marker」，LRU 淘汰不会立刻清掉刚腾出的
	// 旧主题桶（交替明暗主题时两个指针都能长期复用，dims 不随切换次数增长）。
	m := p.take(base)
	if m == nil {
		nt := *base
		m = &nt
	} else {
		*m = *base
	}
	// 基准主题已经换过（SetTheme 新增了一个 *ui.Theme）：旧 marker 不再有人
	// 用，注销并还回复用池。
	for b, old := range st.markers {
		formItemScopes.CompareAndDelete(old, st)
		p.put(old, active)
		delete(st.markers, b)
	}
	st.markers[base] = m
	st.tok = mobileTokenForTheme(base)
	formItemScopes.Store(m, st)
	return m
}

// inheritFormItemScope 让 antmobile.Sub 新建的主题继承外层 FormItem 的
// scope（MyGo 的 Themed 换了 Theme 指针，不登记会在 Sub 处断链）。即使
// 外层没有 FormItem，也登记一个 item=nil 的锚点，让 Sub 内稍后创建的
// FormItem 继承这层固定局部主题而不是退回窗口主题。返回值随后交给
// formItemScopeThemedState，让 Sub 也走受控 marker 复用路径。
func inheritFormItemScope(t *ui.Theme) *formItemScopeState {
	c := ui.Current()
	st := &formItemScopeState{
		ctx:     c,
		base:    func() *ui.Theme { return t },
		markers: map[*ui.Theme]*ui.Theme{},
		local:   true,
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil && p.item != nil {
		item := *p.item
		st.item = &item
	}
	return st
}

// mobileTokenForTheme 按 *ui.Theme 指针取回已登记（Sub/build/Apply）的
// MobileToken；未登记裸 ui.Theme 则回退到 tokenForTheme 的派生结果。
func mobileTokenForTheme(th *ui.Theme) *MobileToken {
	if th == nil {
		return nil
	}
	tokenMu.RLock()
	tok := tokenOfTh[weak.Make(th)]
	tokenMu.RUnlock()
	if tok != nil {
		return tok
	}
	return tokenForTheme(th)
}

// formItemLabel 渲染 label 文本与必填星号。
func formItemLabel(text string, required bool, fontSize float32, tok *MobileToken) ui.Element {
	box := ui.Box().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
	)
	// 作为 LabelledBy 的目标：名称取纯 label 文本（不含装饰星号），并
	// 从浏览树隐藏，避免读屏把同一文案读两遍。
	box.Label(text).AccessHidden(true)
	box.Children(func() {
		if required {
			ui.Text("*").Style(
				s.Position(s.Absolute),
				s.Left(-fontSize*0.6),
				s.Top(0),
				s.TextColor(tok.Danger),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
			).AccessHidden(true) // 装饰星号不进入 LabelledBy 计算的朗读名
		}
		ui.Text(text).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(fontSize),
			s.LineHeight(1.5),
		)
	})
	return box
}

// formItemExtra 渲染 FormItem 右侧 extra 槽位（ExtraContent 优先于 Extra）。
// 与 List.Item 的 extra 槽位共用规格：不伸缩、左内边距 12px、弱色 15px、
// 行高 1.5、最大宽度为右槽区域的 70%。字符串形态单行截断；自定义节点形态
// 不强制截断，由节点自行控制。
func formItemExtra(item *FormItemConfig, tok *MobileToken) {
	if item.ExtraContent != nil {
		extra := ui.Row().Style(
			s.Shrink(0),
			s.PaddingStart(dip12),
			s.MaxWidth(s.Percent(70)),
			s.TextColor(tok.Weak),
			s.FontSize(tok.FontSize7),
			s.LineHeight(1.5),
			s.Align(s.Center),
		)
		extra.Children(item.ExtraContent)
		return
	}
	if item.Extra != "" {
		ui.Text(item.Extra).Style(
			s.TextColor(tok.Weak),
			s.FontSize(tok.FontSize7),
			s.LineHeight(1.5),
			s.Shrink(0),
			s.PaddingStart(dip12),
			s.MaxWidth(s.Percent(70)),
			s.SingleLine(true),
		)
	}
}

// formItemArrow 渲染 FormItem 最右侧箭头槽位（ArrowContent 优先于 ArrowIcon
// 与默认 IconRightOutline）。默认箭头 19DIP Light 色、左内边距 4px，与
// List.Item 的 arrow 槽位一致。
func formItemArrow(item *FormItemConfig, tok *MobileToken) {
	arrow := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip4), s.Align(s.Center))
	arrow.Children(func() {
		if item.ArrowContent != nil {
			item.ArrowContent()
			return
		}
		arrowIcon := item.ArrowIcon
		if _, ok := parseSVG(arrowIcon); !ok {
			arrowIcon = IconRightOutline
		}
		Icon(arrowIcon, IconColor(tok.Light), IconSizeDIP(19))
	})
}

// formItem 渲染一行表单项（label 列 + 控件列，或垂直布局的 label + 控件）。
// ruleErr 仅在该项含 Rules 时非 nil，是本项的内部规则错误信号。
func formItem(item *FormItemConfig, tok *MobileToken, vertical bool, withTopBorder bool, ruleErr *ui.Signal[string]) {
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
				// 水平布局：label 作 prefix，内容宽 6.8em + 右内边距 12px。
				labelCol := ui.Box().Style(
					s.Width(font17*6.8+dip12),
					s.Shrink(0),
					s.Padding(dip12, dip12, dip12, 0),
				)
				labelCol.Children(func() {
					labelEl = formItemLabel(item.Label, item.Required, font17, tok)
				})
			}
			buildMain := func() ui.Element {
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
						// child 区 display:flex，普通位置子项 flex:auto。
						scope := formItemScope{label: item.Label, labelElement: labelEl}
						switch {
						case ruleErr != nil:
							// 规则错误与外部 Invalid / InvalidSignal 共存：外部
							// invalid 优先显示/朗读 InvalidText；否则显示规则
							// 错误；都没有时回落到 Help。外部状态不拦截提交，
							// 成功提交只清规则错误，不写外部信号。
							invalidSig := item.InvalidSignal
							externalInvalid := func() bool {
								if invalidSig != nil {
									return invalidSig.Get()
								}
								return item.Invalid
							}
							scope.invalid = func() bool {
								return externalInvalid() || ruleErr.Get() != ""
							}
							scope.description = func() string {
								if externalInvalid() {
									return item.InvalidText
								}
								if msg := ruleErr.Get(); msg != "" {
									return msg
								}
								return item.Help
							}
						case item.InvalidSignal != nil:
							sig := item.InvalidSignal
							scope.invalid = func() bool { return sig.Get() }
							scope.description = func() string {
								if sig.Get() {
									return item.InvalidText
								}
								return item.Help
							}
						default:
							invalid := item.Invalid
							scope.invalid = func() bool { return invalid }
							scope.description = func() string {
								if invalid {
									return item.InvalidText
								}
								return item.Help
							}
						}
						// Themed 是一个 column；保留原 childWrap 的横向 flex 布局。
						childWrap := formItemScopeThemed(c, scope).Style(
							s.Width(s.Fill),
							s.AlignSelf(s.Stretch),
							s.Align(s.Center),
							s.Direction(s.Horizontal),
							s.Background(s.Transparent),
						)
						childWrap.Children(item.Child)
					}
					renderMessage := func(text string, errorText bool) {
						if text == "" {
							return
						}
						textColor := tok.Weak
						if errorText {
							textColor = tok.Danger
						}
						ui.Text(text).Style(
							s.TextColor(textColor),
							s.FontSize(font13),
							s.LineHeight(1.5),
							s.MarginTop(dip4),
						)
					}
					renderInvalidMessage := func(invalid bool) {
						// 错误文案优先于帮助文案；Invalid 但 InvalidText 为空时
						// 也不回落到 Help（保持旧行为）。
						if invalid {
							renderMessage(item.InvalidText, true)
							return
						}
						renderMessage(item.Help, false)
					}
					switch {
					case ruleErr != nil:
						invalidSig := item.InvalidSignal
						ui.Dynamic(func() {
							external := item.Invalid
							if invalidSig != nil {
								external = invalidSig.Get()
							}
							if external {
								renderMessage(item.InvalidText, true)
								return
							}
							if msg := ruleErr.Get(); msg != "" {
								renderMessage(msg, true)
								return
							}
							renderMessage(item.Help, false)
						})
					case item.InvalidSignal != nil:
						sig := item.InvalidSignal
						ui.Dynamic(func() { renderInvalidMessage(sig.Get()) })
					default:
						renderInvalidMessage(item.Invalid)
					}
				})
				return main
			}
			hasExtra := item.ExtraContent != nil || item.Extra != ""
			showArrow := item.Arrow || item.ArrowIcon != "" || item.ArrowContent != nil
			if !hasExtra && !showArrow {
				// 零值新字段保持旧路径：不新增包裹层，布局/像素与旧版完全一致。
				buildMain()
				return
			}
			// 右槽区只占 label 之后的空间；extra 的 70% 上限以该区域为基准，
			// main 保持 MinWidth 0 并至少获得剩余空间，窄宽不溢出。
			right := ui.Row().Style(
				s.Grow(1),
				s.Shrink(1),
				s.MinWidth(0),
				s.Align(s.Center),
			)
			right.Children(func() {
				main := buildMain()
				main.Style(s.AlignSelf(s.Stretch))
				if hasExtra {
					formItemExtra(item, tok)
				}
				if showArrow {
					formItemArrow(item, tok)
				}
			})
		})
	})
}

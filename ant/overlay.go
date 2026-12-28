package ant

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ---------- Tooltip ----------

// TooltipOption 定制 Tooltip。
type TooltipOption func(*tooltipConfig)

type tooltipConfig struct {
	maxWidth float32
	color    *style.Color
}

// TooltipMaxWidthDIP 气泡最大宽度（裸 DIP，默认 250，同 antd Tooltip 的
// tooltipMaxWidth）；超出时文字换行。传 <= 0 表示不限制宽度。
// 气泡宽度没有 SizeKind 档位，因此直接以 DIP 给值并以 DIP 后缀标明单位。
func TooltipMaxWidthDIP(dip float32) TooltipOption {
	return func(c *tooltipConfig) { c.maxWidth = dip }
}

// TooltipColor 自定义气泡底色（antd color 预设，如深蓝、红色）；文字自动
// 使用主题反差色。
func TooltipColor(col style.Color) TooltipOption {
	return func(c *tooltipConfig) { c.color = &col }
}

// Tooltip 文字提示（antd Tooltip）：悬停或键盘聚焦锚点时显示反色小气泡。
// 复用 MyGo 的 TooltipBase（键盘聚焦立即显示、Esc 关闭），默认最大宽度 250
// 并换行。外观按 antd 的「反色底 + 反色文字」绘制：
//
//	ant.Tooltip("删除后不可恢复", func() {
//	    ant.Button("删除", ant.Danger())
//	})
func Tooltip(text string, anchor func(), opts ...TooltipOption) ui.Element {
	c := ui.Current()
	cfg := &tooltipConfig{maxWidth: 250}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row()
		anchorEl.Children(anchor)
	})
	// 反色小气泡：主体 + 朝向锚点的小三角箭头。默认 maxWidth=250 由
	// antd tooltipMaxWidth 复刻；超长文案在宽度内换行。
	bg := internal.InverseFill(t)
	fg := internal.InverseText(t)
	if cfg.color != nil {
		bg = *cfg.color
		// 自定义底色可能是浅色（如主色浅色阶），此时反色文字会看不清：
		// 按底色亮度切到正文色，保证对比度。
		if internal.Luma(bg) > 0.6 {
			fg = style.Palette.Text
		}
	}
	ui.TooltipBase(anchorEl, text, func(tip ui.Element) {
		// 1.0 提示文本同时用作锚点的无障碍名称（TooltipBase 的第二个参数）。
		// antd Tooltip：内边距 6px 8px、圆角 6。
		attrs := []style.Attr{
			style.Padding(t.Space(1.5), t.Space(2)),
			style.Radius(t.Radius),
			style.Background(bg),
			// antd tooltip/style/index.js:32-43：min-width 28（radius*2+arrow16）、
			// min-height 32（controlHeight）、行高 22（1.5715×14），单行实际 34px。
			style.MinWidth(t.Space(7)),
			style.MinHeight(t.Space(8)),
			// antd Tooltip：zoom-big-fast 100ms scale(0.8)→1 + 淡入；入场
			// EaseOutCirc、退场 EaseInOutCirc（style/motion/zoom.js）。
			ui.Animate(&ui.Transition{Animation: internal.MotionZoomFastIn(), ExitEase: internal.EaseInOutCirc, Pose: true, Opacity: true}),
			style.Enter(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
			style.Exit(style.Opacity(0), style.Pose(style.Transform{Scale: 0.8})),
		}
		if cfg.maxWidth > 0 {
			attrs = append(attrs, style.MaxWidth(cfg.maxWidth))
		}
		tip.Style(attrs...)
		// 箭头用 DrawOver 画在气泡外侧，不占用文本布局宽度；方向取该浮层布局
		// 后的 AttachedPlacement（空间不足时 MyGo 会翻到另一侧），中心跟随锚点
		// 并夹在气泡边缘内。antd 6.7.2 Tooltip 箭头是 sizePopupArrow=16 的圆角
		// 楔形（roundedArrow.js 的 getArrowToken/genRoundedArrow）；
		tip.DrawOver(func(p *ui.Painter, r ui.Rect) {
			drawPanelArrow(p, tip, anchorEl, r, bg)
		})
		tip.Children(func() {
			ui.Text(text).Style(style.TextColor(fg), style.FontSize(t.FontSize), style.LineHeight(1.5715))
		})
	})
	return host
}

// drawPanelArrow 在 Tooltip/Popover/Popconfirm 的 AttachedPlacement 侧画
// antd 圆角楔形箭头：离气泡边1px基线向内重叠，arrowOffset12夹在内容边缘内。
// antd 6.7.2 的 Tooltip 与 Popover 都给 getArrowStyle 传 arrowShadow:false
// （tooltip/style/index.js:105-107、popover/style/index.js:84-85），roundedArrow
// 的箭头本体只有 bg 填充 + clip-path，没有描边或自带阴影；Popover/Popconfirm
// 的柔和轮廓来自根上的 dropShadowPopover。本地面板已有多层阴影/暗色边框补偿，
// 箭头只填面板同色，不再另描 1px 灰线（此前用 t.Border 的近似已移除）。
func drawPanelArrow(p *ui.Painter, panel, anchor ui.Element, r ui.Rect, bg style.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	ab := anchor.Bounds()
	side := panel.AttachedPlacement().Side
	if side == 0 {
		if r.Y >= ab.Y+ab.H {
			side = ui.SideBottom
		} else {
			side = ui.SideTop
		}
	}
	const offset, top = float32(12), float32(1)
	drawArrow := func(cx, baseY, rotation float32) {
		arrowPath := tooltipRoundedArrowPath(cx, baseY)
		p.Transform(ui.Rotation(rotation).Around(cx, baseY), func() {
			p.FillPath(arrowPath, bg)
		})
	}
	switch side {
	case ui.SideBottom: // 气泡在锚点下方，箭头在顶边向上
		x := clampF(ab.X+ab.W/2, r.X+offset, r.X+r.W-offset)
		drawArrow(x, r.Y+top, 0)
	case ui.SideTop: // 气泡在锚点上方，箭头在底边向下
		x := clampF(ab.X+ab.W/2, r.X+offset, r.X+r.W-offset)
		drawArrow(x, r.Y+r.H-top, 180)
	case ui.SideLeft: // 气泡在锚点左侧，箭头在右边向右
		y := clampF(ab.Y+ab.H/2, r.Y+offset, r.Y+r.H-offset)
		drawArrow(r.X+r.W-top, y, 90)
	case ui.SideRight: // 气泡在锚点右侧，箭头在左边向左
		y := clampF(ab.Y+ab.H/2, r.Y+offset, r.Y+r.H-offset)
		drawArrow(r.X+top, y, -90)
	}
}

// tooltipRoundedArrowOutline 生成 antd 6.7.2 roundedArrow.js 的向上箭头外轮廓
// （不闭合基线）：基线 y=baseY 宽16；外侧下角用 radius4 弧、尖端用 radius2
// 弧、尖端顶部在 baseY-5.515。Path 没有 ArcTo，用每弧12段线贴近小圆弧。
func tooltipRoundedArrowOutline(cx, baseY float32) *ui.Path {
	var path ui.Path
	path.MoveTo(cx-8, baseY)
	addArc := func(ox, oy, radius, from, to float32) {
		const steps = 12
		for i := 1; i <= steps; i++ {
			a := (from + (to-from)*float32(i)/steps) * math.Pi / 180
			path.LineTo(
				ox+radius*float32(math.Cos(float64(a))),
				oy+radius*float32(math.Sin(float64(a))),
			)
		}
	}
	// 左外弧：center(cx-8, baseY-4), radius4, 90°→45°。
	addArc(cx-8, baseY-4, 4, 90, 45)
	// 斜边到尖端弧起点(cx-1.414, baseY-4.929)。
	path.LineTo(cx-1.41421356, baseY-4.928932)
	// 尖端弧：center(cx, baseY-3.515), radius2, 225°→315°（经过上方270°）。
	addArc(cx, baseY-3.515, 2, 225, 315)
	// 斜边到右外弧起点(cx+5.172, baseY-1.172)。
	path.LineTo(cx+5.171573, baseY-1.171573)
	// 右外弧：center(cx+8, baseY-4), radius4, 135°→90°。
	addArc(cx+8, baseY-4, 4, 135, 90)
	return &path
}

// tooltipRoundedArrowPath 是闭合基线的填充楔形。
func tooltipRoundedArrowPath(cx, baseY float32) *ui.Path {
	return tooltipRoundedArrowOutline(cx, baseY).Close()
}

// clampF 把 v 夹到 [lo, hi]；lo > hi（气泡比箭头还窄）时返回中点。
func clampF(v, lo, hi float32) float32 {
	if lo > hi {
		return (lo + hi) / 2
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ---------- Popconfirm ----------

// PopconfirmOption 定制 Popconfirm。
type PopconfirmOption func(*popconfirmConfig)

type popconfirmConfig struct {
	message           string
	onConfirm         func()
	onCancel          func()
	onOpenChange      func(open bool)
	onTrigger         func()
	onTriggerClick    bool
	danger            bool
	hover             bool
	title             string
	okText            string
	cancelText        string
	showCancel        bool
	showIcon          bool
	icon              string
	disabled          bool
	disabledSignal    *ui.Signal[bool]
	okType            ButtonVariantKind
	open              *ui.Signal[bool]
	okButtonProps     []ControlOption
	cancelButtonProps []ControlOption
}

// PopconfirmOnConfirm 确认回调（antd onConfirm）。
func PopconfirmOnConfirm(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) { c.onConfirm = fn }
}

// PopconfirmOnCancel 取消回调（antd onCancel）：点击取消按钮时先把内部 open 置 false
// 并触发 PopconfirmOnOpenChange(false)（若设置了该回调），随后调用 fn（恰好一次）。
// 本库通过 ui.Flush 让关闭写入产生的回调在 OnCancel 之前完成，以对齐上游
// popconfirm/index.js 的 settingOpen(false) → onCancelProp 字面顺序。不触发
// PopconfirmOnConfirm，也不改变原有的取消关闭行为。fn 为 nil 或未传本选项时不调用。
//
// 回调顺序（OnOpenChange 已设置时）：
// 内部 open.Set(false) → PopconfirmOnOpenChange(false) → PopconfirmOnCancel。
func PopconfirmOnCancel(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) { c.onCancel = fn }
}

// PopconfirmOnOpenChange 气泡开合变化回调（antd onOpenChange）：仅在布尔开合状态
// 真正发生变化时调用一次，参数是变化后的状态。未传 PopconfirmOpen 时使用内部
// open（初始 false）；传入 PopconfirmOpen 时跟随该受控信号，挂载初值（包括 true）
// 都不调用；对同一状态重复置位不会重复调用。
//
// 触发路径：
//   - 打开：指针释放/点击触发器、Enter/Space、PopconfirmOnTriggerClick，以及
//     PopconfirmHover 的 100ms 悬停进入，打开后各触发一次 OnOpenChange(true)。
//   - 关闭：取消按钮、确认按钮、Esc、点击外部，以及 PopconfirmHover 的离开延迟自动
//     关闭，在内部 open 变为 false 后各触发一次 OnOpenChange(false)。
//   - 使用 PopconfirmOpen 时，外部对该信号的 Set(true)/Set(false) 也是真实跃迁，
//     每次各触发一次；内部交互写回同一信号时同样只回调一次。
//   - 确认按钮顺序：PopconfirmOnConfirm → 内部 open.Set(false) → OnOpenChange(false)；
//     取消按钮顺序：内部 open.Set(false) → OnOpenChange(false) → PopconfirmOnCancel。
//
// 上游 antd 6.7.2 的 PopconfirmProps 只有 onOpenChange，没有 onClose；本地按上游命名
// 新增本选项，不新增非上游的 PopconfirmOnClose。fn 为 nil 或未传本选项时不改变任何
// 行为。回调在 Watch 中按状态变化执行，可在其中写应用信号；不要在回调里再次触发同一个
// Popconfirm 的开合，否则那会构成一次新的状态变化。
func PopconfirmOnOpenChange(fn func(open bool)) PopconfirmOption {
	return func(c *popconfirmConfig) { c.onOpenChange = fn }
}

// PopconfirmOnTriggerClick 显式启用 Popconfirm 对 trigger.OnClick 的独占，并在
// 气泡开合状态切换之后调用 fn（可为 nil）。该模式让鼠标、Enter/Space 与辅助技术
// AccessPress 共用 OnClick 路径，但会替换 trigger 闭包内已有的 OnClick；仅适用于
// 没有自带点击处理的触发器，不要用于 Switch / Checkbox / Link 等自带行为的控件。
//
// 与 PopconfirmDisabled(true) 同用时仍会替换 trigger 已有的 OnClick：每次指针
// 点击或 Enter/Space 激活仍调用 fn（按住 Enter/Space 的重复键仍按原规则过滤），
// 但不切换气泡开合，因此不会触发 PopconfirmOnOpenChange(true)。默认路径
// （未传本选项）在禁用时保留触发器自己的 OnClick/OnPointer/OnKey。
func PopconfirmOnTriggerClick(fn func()) PopconfirmOption {
	return func(c *popconfirmConfig) {
		c.onTrigger = fn
		c.onTriggerClick = true
	}
}

// PopconfirmDanger 确认按钮用危险色（antd okButtonProps danger 的等价物）。
// 默认确认按钮是主色（antd okType 默认 primary，非 danger）。
func PopconfirmDanger() PopconfirmOption {
	return func(c *popconfirmConfig) { c.danger = true }
}

// PopconfirmTitle 气泡内的标题（antd title）。
func PopconfirmTitle(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.title = s }
}

// PopconfirmOkText 确认按钮文字（默认「确定」）。
func PopconfirmOkText(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.okText = s }
}

// PopconfirmCancelText 取消按钮文字（默认「取消」）。
func PopconfirmCancelText(s string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.cancelText = s }
}

// PopconfirmShowCancel 是否显示取消按钮（antd showCancel，默认 true）。
// 传入 false 时面板只渲染确认按钮，按钮行仍靠右对齐、确认按钮的右缘与尺寸
// 不变；确认按钮仍可指针点击与键盘 Enter/Space 激活，顺序保持
// PopconfirmOnConfirm → 关闭 → PopconfirmOnOpenChange(false)，而取消按钮不存在，
// PopconfirmOnCancel 不会触发。只对 Popconfirm 生效；nil 选项由 Popconfirm 跳过。
func PopconfirmShowCancel(b bool) PopconfirmOption {
	return func(c *popconfirmConfig) { c.showCancel = b }
}

// PopconfirmShowIcon 是否显示消息行左侧的 14px 警告图标（antd icon 为 null
// 的隐藏语义，默认 true）。传入 false 时整个图标槽不占位：标题/正文左移到面板
// 内容内边距，按钮行位置不因隐藏图标改变；PopconfirmIcon 随之忽略。只对
// Popconfirm 生效。
func PopconfirmShowIcon(b bool) PopconfirmOption {
	return func(c *popconfirmConfig) { c.showIcon = b }
}

// PopconfirmIcon 自定义消息行左侧的图标（antd icon 可换 ReactNode），参数为
// SVG 源码（同 Icon / ButtonIcon 接收的包内图标常量，如 ant.QuestionCircle
// 或任意可解析的 SVG 字符串）。图标仍放在原来的 14px 槽内、按 14px 绘制，
// 颜色取主题的警告语义色（currentColor 跟随，显式多色 SVG 保留自身颜色）；
// 标题/正文位置与默认图标时一致。空串或无法解析的 SVG 回落默认的实心感叹号
// 图标（不会出现 Icon 的「?」占位）；与 PopconfirmShowIcon(false) 同用时图标
// 隐藏且不占位。默认不传 / 传空串都不改变原有画面。选项顺序无关。
func PopconfirmIcon(svg string) PopconfirmOption {
	return func(c *popconfirmConfig) { c.icon = svg }
}

// PopconfirmOkType 选择确认按钮样式（antd okType），复用按钮的
// ButtonVariantKind 枚举；映射对齐 antd LegacyButtonType：
//   - VariantSolid（及零值、未知值、VariantFilled）→ primary（主色实底，默认）；
//   - VariantOutlined → default（默认描边按钮）；
//   - VariantDashed → dashed；
//   - VariantText → text；
//   - VariantLink → link。
//
// 与 PopconfirmDanger 组合时：未显式指定 okType 或值为 primary 仍保持既有的
// 「主色实底 + 危险红」；显式指定其它类型时该类型以危险色绘制（如 default 红
// 描边、text 红字、link 红链接），对齐上游 okType + okButtonProps.danger 的语义。
// 默认不传时确认按钮仍是原来的 Primary 小按钮（与显式 VariantSolid 逐像素一致）；
// 选项顺序无关，nil 跳过。
func PopconfirmOkType(v ButtonVariantKind) PopconfirmOption {
	return func(c *popconfirmConfig) { c.okType = v }
}

// PopconfirmOkButtonProps 把一组按钮选项叠加到 Popconfirm 内部的确认按钮上
// （antd okButtonProps）。每个 ControlOption 只作用于这一个确认按钮，不作用于
// 取消按钮、触发器或页面其它 Button；按钮仍由内部 Button 绘制，视觉、几何、角色、
// ARIA、焦点与点击区域都沿用内部 Button。
//
// 支持的选项就是 Button 支持的 ControlOption：Disabled(bool)、Loading(bool)、
// ButtonLoadingSignal(*ui.Signal[bool])、Size(SizeKind)、AriaLabel(string)、
// OnClick(func())，以及 Primary/Dashed/ButtonText/ButtonLink、ButtonVariant、
// ButtonColor、Danger、Ghost、Block、ButtonShape、ButtonIcon、ButtonIconPlacement、
// ButtonAutoInsertSpace 等纯按钮属性；Button 不读取的共享选项（Placeholder、
// AllowClear、Invalid、OnChange 等）照旧被忽略。Size 覆盖 Popconfirm 默认的 Small，
// 因此按钮尺寸与面板高度按内部 Button 变化。
//
// 叠加顺序与上游 popconfirm/PurePanel.js 一致：内部默认选项（Small，以及
// PopconfirmOkType/PopconfirmDanger 派生的变体与危险色）先应用，再应用本选项，
// 最后绑定内部确认动作；用户传 Size/ButtonVariant/Primary 等可覆盖内部默认样式，
// PopconfirmDanger 的危险色仍按 Button 的 danger 语义保留。多次调用本选项时列表
// 按传入顺序追加（同字段后写胜出）；Popconfirm 各 Option 的传入顺序不影响合成
// 结果，nil 选项跳过。不传、传空列表或只传 nil 时确认按钮与旧实现逐字节一致。
//
// Disabled(true) / Loading(true) / ButtonLoadingSignal 为 true（静态 Loading 与信号
// 同传时以信号为准，同 Button）时，按钮的指针点击、Enter、Space 都被内部 Button 的
// 禁用/加载守卫拦截：不调用 PopconfirmOnConfirm，不写 open，不触发
// PopconfirmOnOpenChange(false)，本选项的 OnClick 也不执行；气泡保持打开，Esc、
// 外部点击等其它关闭路径照旧。Loading 仍可聚焦（同 Button），Disabled 不可聚焦。
//
// OnClick 与上游一样受支持并合并：按钮可用时先执行内部确认逻辑（PopconfirmOnConfirm
// → 关闭 → PopconfirmOnOpenChange(false)），再调用这里传入的 OnClick（对齐上游
// ActionButton 的 actionFn → close → buttonOnClick 顺序）；未传 OnClick 时内部逻辑
// 不变。disabled/loading 时整个点击（含 props OnClick）都不执行。
func PopconfirmOkButtonProps(opts ...ControlOption) PopconfirmOption {
	return func(c *popconfirmConfig) { c.okButtonProps = append(c.okButtonProps, opts...) }
}

// PopconfirmCancelButtonProps 把一组按钮选项叠加到 Popconfirm 内部的取消按钮上
// （antd cancelButtonProps）。每个 ControlOption 只作用于这一个取消按钮；按钮仍由
// 内部 Button 绘制，视觉、几何、角色、ARIA、焦点与点击区域沿用 Button。支持范围
// 同 PopconfirmOkButtonProps：Disabled、Loading、ButtonLoadingSignal、Size、
// AriaLabel、OnClick 及其它 Button 读取的纯按钮属性（取消按钮内部默认 Size(Small)，
// 本选项可覆盖；Button 不读取的共享选项忽略）。
//
// 顺序与上游 popconfirm/PurePanel.js:63-67 一致：内部默认 Size(Small) 先应用，再
// 应用本选项，最后绑定内部取消动作（上游取消 onClick 固定为 onInternalCancel，
// 会先关闭并调用 PopconfirmOnCancel，再调用 cancelButtonProps.onClick）。多次调用
// 按顺序追加，Popconfirm 选项顺序无关，nil 跳过；不传或空列表时取消按钮逐字节不变。
//
// Disabled(true) / Loading(true) / ButtonLoadingSignal 为 true 时，指针点击、Enter、
// Space 被内部 Button 守卫拦截：不调用 PopconfirmOnCancel，不写 open，不触发
// PopconfirmOnOpenChange(false)，props OnClick 也不执行；气泡保持打开，Esc、外部
// 点击等其它关闭路径照旧。ShowCancel(false) 时不渲染取消按钮，本选项被忽略。
//
// OnClick 与上游一样受支持并合并：可用时先关闭并触发 PopconfirmOnOpenChange(false)、
// PopconfirmOnCancel，再调用 props OnClick；未传时既有行为不变。
func PopconfirmCancelButtonProps(opts ...ControlOption) PopconfirmOption {
	return func(c *popconfirmConfig) { c.cancelButtonProps = append(c.cancelButtonProps, opts...) }
}

// PopconfirmDisabled 禁用确认气泡的开合（antd Popconfirm disabled，默认 false）。
// 传入 true 后，指针点击、Enter/Space、PopconfirmOnTriggerClick、PopconfirmHover
// 的悬停进入与内部 toggleOpen 等所有打开入口都不会打开气泡（也不启动悬停
// timer），不会触发 PopconfirmOnOpenChange(true)、PopconfirmOnConfirm 或
// PopconfirmOnCancel；关闭态下的 Esc / 外部点击 / 卸载不 panic、无回调，也不
// 创建遮罩或阻塞页面其它控件。
//
// 与上游 antd 6.7.2 一致，本选项只拦截气泡开合（上游仅拦 onInternalOpenChange），
// 不把触发器变成 MyGo 禁用：不对 anchor 调用 Disabled(true)，不置灰、不改变大小/
// 布局/外观，不移出焦点；触发器仍然可聚焦、可点击、可悬停，自身 OnClick /
// OnPointer / OnKey 等回调照常执行。默认 click 路径不接管触发器 OnClick。显式
// 的 PopconfirmOnTriggerClick 是本地扩展，仍按既有约定替换触发器自己的 OnClick；
// 禁用时其 fn 仍会在每次指针点击/Enter/Space 激活后执行一次（重复键过滤不变），
// 只是不切换气泡开合。ShowCancel/ShowIcon/Icon/OkType/Danger 等外观选项不受影响，
// 但禁用时面板没有打开入口，因此确认/取消按钮、Esc 与外部点击都没有可交互面板。
//
// 与 PopconfirmOpen 组用时对齐上游「disabled 只拦内部 onInternalOpenChange，不拦
// 受控 open 的展示」：受控初值 true 或外部 Set(true) 仍会显示气泡；触发器点击/
// Enter/Space/PopconfirmOnTriggerClick/hover 进入不改变信号也不回调（hover 不建
// 定时器）；受控实例上的 Esc/外部点击也被拦截、气泡保持打开；确认/取消按钮与外部
// Set(false) 仍写信号并关闭（各触发一次 OnOpenChange(false)）。禁用 + 受控的关闭
// 不经过内部 toggleOpen，因此不违反「禁用时内部入口不打开」。
//
// 本选项是构建期静态值（v2 只构建一次视图），同一已挂载实例不能在打开后原地把
// 静态值变为 true；需要运行时切换请用 PopconfirmDisabledSignal（有效禁用 = 静态
// true OR 信号当前 true，静态 true 始终优先、信号无法解除）。若应用改用
// ui.Show/ui.Dynamic 在已打开后条件重建为 PopconfirmDisabled(true) 的新实例，
// 旧实例随子树卸载、其已打开气泡随之关闭并清理悬停 timer，新实例从 open=false
// （或受控信号当前值）起步。PopconfirmDisabled(false) 或未设置时一切旧行为逐像素
// 不变。只对 Popconfirm 生效；nil 跳过。
func PopconfirmDisabled(b bool) PopconfirmOption {
	return func(c *popconfirmConfig) { c.disabled = b }
}

// PopconfirmDisabledSignal 用信号动态控制确认气泡的禁用（有效禁用 = 静态
// PopconfirmDisabled(true) OR 本信号当前 true；nil 等价未传）。与静态
// PopconfirmDisabled 一样只拦开合与内部关闭，不置灰、不把触发器变成 MyGo 禁用、
// 不改其大小/布局/ARIA/焦点，也不吞触发器自身的 OnClick/OnPointer/OnKey：触发器
// 仍可聚焦、可点击、可悬停，自带回调照常执行（见 PopconfirmDisabled）。信号只在
// 事件、hover 定时器与开合镜像实际发生时读取（不缓存构建期值），因此 true→false
// 立即恢复所有入口；选项顺序无关，nil/零值安全，未传或传 nil 时旧行为、画面与
// 回调时序逐字节不变（回归测试见 uiux_popconfirm_disabled_signal_test.go）。
//
// 禁用期间的行为与静态等价：
//   - 打开入口全部被拦：指针释放/点击、辅助技术 OnClick、Enter/Space、
//     PopconfirmOnTriggerClick 的开合部分、PopconfirmHover 的 100ms 悬停进入都不
//     写 open、不触发 OnOpenChange(true)/OnConfirm/OnCancel；OnTriggerClick 的附带
//     回调仍执行（只拦开合，不吞）。
//   - PopconfirmHover：禁用期间不建新 timer；已有的 pending enter 被取消（不会延迟
//     幽灵打开），pending close 被取消（不会延迟关闭）；信号转 false 时按当前指针
//     位置重新评估——仍在锚点/面板内且未打开则重新计 100ms 进入，已由悬停打开且
//     指针在外部则重新计 100ms 离开；点击/键盘打开的不会被离开误关（同旧规则）。
//   - 已打开（点击/键盘/悬停/受控初值或外部 Set 打开）时信号变 true：**不关闭**气泡、
//     不改写 open、不触发任何 OnOpenChange/OnConfirm/OnCancel（对齐上游 antd
//     disabled 只拦内部 onInternalOpenChange，不强制关；也与静态 disabled + 受控
//     open 的既有语义一致）。期间 Esc、外部点击、hover 离开自动关闭等内部 dismiss
//     被拦截（气泡保持、焦点不丢）；触发器点击不开合；确认/取消按钮仍可关闭气泡
//     （写到 open=false，按原有顺序各回调一次，同静态 disabled + 受控 open），
//     受控 open 的外部 Set(false) 也仍关闭，外部 Set(true)/初值 true 仍显示。信号
//     true 本身从不隐式关闭气泡，所以不会因为切换信号而误发 OnOpenChange(false)。
//   - 信号变回 false（且静态未禁用）后所有入口与关闭路径恢复：点击/Enter/Space、
//     hover 进入、Esc/外部点击关闭、受控 dismiss 写回 open 均照旧；已打开的气泡
//     不会仅因信号恢复而关闭（悬停所有且指针在外时按 100ms 离开规则关闭）。
//
// 与 PopconfirmOpen 组合：受控外部 Set(true) 在禁用时仍显示（上游 disabled 不拦受控
// 展示）；禁用期间受控 Esc/外部点击被镜像拦截、保持打开；信号恢复 false 后下一次
// Esc/外部点击会把受控信号写为 false 并触发一次 OnOpenChange(false)。与
// PopconfirmOkButtonProps/PopconfirmCancelButtonProps 的组合互不影响：按钮自身的
// Disabled/Loading/ButtonLoadingSignal 照旧只作用于对应按钮，disabled 信号不会越过
// 按钮级 props 的禁用/加载守卫，也不会替代它们。动态 disabled 只影响 Popconfirm；
// 静态 PopconfirmDisabled 仍是构建期快照，两者互不改写。不要把同一个信号同时用作
// PopconfirmOpen（同一信号同时表示「禁用」与「打开」会自相矛盾，行为未定义）。
func PopconfirmDisabledSignal(sig *ui.Signal[bool]) PopconfirmOption {
	return func(c *popconfirmConfig) { c.disabledSignal = sig }
}

// PopconfirmHover 为 Popconfirm 开启 antd trigger="hover" 的 100ms 悬停生命
// 周期（opt-in；不传时保持默认的 antd click 行为，悬停不打开也不关闭）：指针
// 进入锚点并停留 100ms（antd mouseEnterDelay 默认 0.1s）后打开面板；离开锚点
// 与面板后保持 100ms（mouseLeaveDelay 默认 0.1s）再关闭；锚点与面板互移时
// 取消待关闭，进入延迟期间离开则撤销待打开，不留幽灵气泡。
//
// 只有由悬停打开的（hoverOwned）才会在离开后自动关闭；经指针点击、Enter/Space、
// PopconfirmOnTriggerClick 或辅助技术打开的不会因指针离开被误关。点击外部或
// Esc 仍由 PopoverBase 立即关闭；面板内的确认/取消按钮可正常交互，
// PopconfirmOnConfirm 恰好触发一次；PopconfirmOnCancel 仅在取消按钮点击时触发一次；
// PopconfirmOnOpenChange 在悬停进入打开、离开自动关闭及上述点击/键盘/Esc/外部点击
// 路径的每次开合变化后各触发一次。组件卸载或关闭时取消 pending 定时器。
//
// 与 antd 的差异：antd trigger="hover" 由 rc-trigger 仅挂 hover 分支（不处理
// click/focus），鼠标点击与键盘 Enter 都不打开；本库把悬停作为附加触发，保留
// 原有的指针释放、Enter/Space、PopconfirmOnTriggerClick 与触发器自己的 OnClick
// 路径（本地触发器仍需可聚焦、可键盘操作）。因此 hover 模式下点击锚点仍按本地
// toggle 开合：悬停打开后点击锚点会收起。进入/离开延迟固定 100ms，不提供自定义。
// 与 PopconfirmDisabled(true) 或 PopconfirmDisabledSignal 当前 true 同用时，悬停
// 期间不建 enter/close timer、不打开气泡；动态信号转 false 后（静态未禁用）若指针
// 仍停留在锚点/面板内会重新计 100ms 进入，否则等待下一次进入。禁用打开中的气泡
// 不会被悬停离开关闭；恢复后按 hoverOwned 与当前指针位置重新评估离开关闭。
func PopconfirmHover() PopconfirmOption {
	return func(c *popconfirmConfig) { c.hover = true }
}

// PopconfirmOpen 用调用方持有的信号接管气泡开合（antd 受控 open）。传入的信号
// 就是真实开合源：初值 true 时组件构建后直接显示气泡（锚点几何与默认一致，不
// 依赖先点击）；外部 open.Set(true/false) 同步打开/关闭（关闭时清理悬停定时器/
// 所有权并由 PopoverBase 归还焦点）；指针点击、Enter/Space、PopconfirmOnTriggerClick、
// PopconfirmHover 的悬停进入/离开、确认/取消、Esc 与外部点击都会写回同一个信号。
// 每次信号的真实布尔跃迁只触发一次 PopconfirmOnOpenChange（重复写等值不唤醒、
// 不重复回调；挂载时的初值不当作变化，包括初值 true 不触发 OnOpenChange(true)）。
// 传入 nil 等价于不传：使用旧的内部 open（初值 false，由控件自管），旧行为、
// 画面与回调时序逐字节不变。
//
// 与上游受控 open 的差异：antd 由父组件改 open prop 不会调用 onOpenChange（它只
// 报告内部 onOpenChange）；本地信号同时是状态与事件源，挂载后的外部 Set 也是一次
// 真实跃迁，会触发一次 OnOpenChange，回调内可再写该信号（注意重入）。卸载不重置
// 外部信号、也不伪造 OnOpenChange(false)：若以同一仍为 true 的信号重建 Popconfirm，
// 新实例会依初值 true 直接显示；需要关闭请在卸载前 Set(false)。
//
// 与 PopconfirmDisabled(true) 组合时对齐上游「disabled 只拦内部 onInternalOpenChange」：
// 受控初值 true 或外部 Set(true) 仍会显示气泡；点击/Enter/Space/PopconfirmOnTriggerClick/
// hover 进入不改变信号、不回调（hover 不建定时器）；受控实例上的 Esc/外部点击也被
// 拦截并保持打开；确认/取消（写到信号 false）与外部 Set(false) 仍关闭并触发一次
// OnOpenChange(false)。
//
// 与 PopconfirmHover 组合时：悬停 100ms 打开/离开 100ms 关闭都写同一信号并触发
// 一次 OnOpenChange；外部 Set(true) 打开的（hoverOwned=false）不会被离开自动关闭；
// 悬停进入延迟内外部 Set(true) 会取消待打开的 enter 定时器；外部 Set(false) 关闭
// 会取消 pending close 并清所有权。重复 Set(false)（值未变化）不会唤醒信号，所以
// 不会撤销已排队的 enter 定时器（MyGo Signal 等值写入不唤醒的既有语义）。
// 与 PopconfirmDisabledSignal 组合时禁用期间 Esc/外部点击不会改写受控信号；
// 恢复后照旧写回并回调。动态切换静态 PopconfirmDisabled 仍不支持，见该选项。
func PopconfirmOpen(open *ui.Signal[bool]) PopconfirmOption {
	return func(c *popconfirmConfig) { c.open = open }
}

// Popconfirm 气泡确认（antd Popconfirm）：点击触发器弹出确认气泡，
// 确认后执行 PopconfirmOnConfirm。message 为必填正文（antd description），
// 位置参数顺序与 Tooltip(text, anchor) 一致；确认按钮默认主色，
// PopconfirmDanger 显式开红色。trigger 必须返回触发器元素本身。
//
// 默认保留 trigger 自身的 OnClick：Popconfirm 通过指针释放与 Enter/Space 开合，
// 所以 Button、Switch、Checkbox、Link 等控件原有的点击行为照常执行。默认路径
// 不接管 OnClick；触发器已有自己的 OnClick 时，辅助技术的 AccessPress 只会执行
// 那个回调，不会开合气泡。
//
// 只有显式传入 PopconfirmOnTriggerClick 才改走 trigger.OnClick 这条统一激活路径；
// 此模式会替换 trigger 闭包内已有的 OnClick，仅适用于无自带点击处理的触发器。
// 点击触发器时要执行的非破坏性附带逻辑，在该模式下也改由该选项的 fn 提供：
//
//	ant.Popconfirm("确定删除这一项？", func() ui.Element {
//	    return ant.Button("删除")
//	}, ant.PopconfirmOnConfirm(app.remove))
//
// 气泡的开关默认为内部 *ui.Signal[bool]（初值 false）：点击触发器开合，点击外部
// 或按 Esc 由 MyGo 1.0 的 PopoverBase 关闭。传入 PopconfirmOpen(sig) 时改由该
// 受控信号持有并写回，见 PopconfirmOpen；传入 nil 与不传等价。
//
// 可选外观/行为：PopconfirmShowCancel(false) 隐藏取消按钮，PopconfirmShowIcon(false)
// / PopconfirmIcon(svg) 隐藏或替换消息图标，PopconfirmOkType(kind) 切换确认按钮
// 类型（默认仍为 primary；PopconfirmDanger 仍是既有的红色确认主按钮），
// PopconfirmOkButtonProps/PopconfirmCancelButtonProps 为对应按钮叠加 Button 选项
// （如 Disabled/Loading/ButtonLoadingSignal/Size/AriaLabel/OnClick），
// PopconfirmOpen(sig) 接管受控开合，
// PopconfirmDisabledSignal(sig) 动态控制禁用开合（静态 PopconfirmDisabled 仍是
// 构建期值，两者 OR 生效），
// PopconfirmDisabled(true) 只禁用确认气泡开合（触发器不加 MyGo 禁用、不置灰、
// 仍可聚焦/点击，自身 OnClick 与 PopconfirmOnTriggerClick 的回调照常执行，见
// PopconfirmDisabled）。它们都是加法式选项：不传时默认画面、几何与回调完全
// 不变，nil 跳过，选项顺序无关。
//
// 可选回调：取消按钮先关闭并触发 PopconfirmOnOpenChange(false)，随后调用
// PopconfirmOnCancel（对齐上游 settingOpen(false) → onCancelProp）；确认按钮则先调用
// PopconfirmOnConfirm，随后关闭并触发 OnOpenChange(false)；PopconfirmOnOpenChange 在
// 每次内部开合状态真正变化后调用一次（初始不调用，悬停路径同样适用）。三者未传或为
// nil 都不改变默认行为。
//
// 传入 PopconfirmHover() 时额外获得 100ms 悬停进入/离开生命周期（见该选项）；
// 它不替换上述点击/Enter-Space/OnTriggerClick 路径，所以 hover 模式下触发器
// 仍可点击与键盘开合，且只有悬停打开的才会被指针离开自动关闭。antd 的
// trigger="hover" 在 rc-trigger 只挂 hover 分支、不处理点击/焦点，这是本地为
// 键盘可操作与旧路径保留的有意差异。
//
// 重要：真实动作只放 PopconfirmOnConfirm，由气泡确认后调用。默认路径会同时
// 执行 trigger 自己的 OnClick（如直接删除），因此不要在那里挂真实动作；opt-in
// 路径则会把该 OnClick 整个替换，不能在 Switch / Checkbox / Link 上使用。
func Popconfirm(message string, trigger func() ui.Element,
	opts ...PopconfirmOption) ui.Element {
	c := ui.Current()
	cfg := &popconfirmConfig{
		message: message, okText: loc().Ok, cancelText: loc().Cancel,
		showCancel: true, showIcon: true,
	}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	host := ui.Row()
	open := cfg.open
	if open == nil {
		open = ui.NewSignal(false)
	}
	var anchor, trig ui.Element
	host.Children(func() {
		anchor = ui.Row()
		anchor.Children(func() { trig = trigger() })
	})
	// disabledNow 在实际事件/定时器/Watch 时读取：静态 PopconfirmDisabled(true)
	// 与 PopconfirmDisabledSignal 当前 true 任一为真即禁用（静态 true 始终禁，信号
	// 无法解除）；Peek 不产生订阅，动态切换即时生效。
	disabledNow := func() bool {
		return cfg.disabled || (cfg.disabledSignal != nil && cfg.disabledSignal.Peek())
	}
	// PopconfirmDisabled 只拦气泡开合（上游只拦 onInternalOpenChange），
	// 绝不对 anchor 调 Disabled(true)：触发器保持原外观、可聚焦、自带回调照常。
	toggleOpen := func() {
		if disabledNow() {
			return
		}
		open.Set(!open.Peek())
	}
	var hover *hoverLifecycle
	if cfg.hover {
		// cancelOnOpen：hover 进入延迟内被点击/键盘/外部打开时立即撤销 pending
		// enter；关闭时也清掉 close 定时器，避免与点击路径叠 timer。
		// 生命周期始终安装（含初始禁用）：change()/定时器回调按 disabledNow 即时
		// 判断，禁用时不建 timer、不打开；动态信号转 false 时重新评估指针状态。
		hover = newHoverLifecycle(c, open, true)
		hover.disabled = disabledNow
		anchor.OnHover(hover.anchor)
		if cfg.disabledSignal != nil {
			// 信号变化时重算 hover：转 true 取消 pending enter/close（不延迟幽灵
			// 打开、不延迟关闭）；转 false 按当前指针位置重新计时进入/离开。
			ui.Watch(cfg.disabledSignal.Get, func(on, prev bool) {
				if on != prev {
					hover.change()
				}
			})
		}
	}
	if cfg.onTriggerClick {
		// 显式 opt-in：MyGo 的 OnClick 单槽同时承担鼠标、键盘与 AccessPress。
		// 这会取代 trigger 内已有的点击处理，调用方改用 onTrigger 提供附带逻辑。
		trig.OnClick(func() {
			toggleOpen()
			if cfg.onTrigger != nil {
				// 禁用只拦 toggleOpen：OnTriggerClick 的附带回调仍执行，不吞掉。
				cfg.onTrigger()
			}
		})
		// OnClick 路径本身没有旧 OnKey 路径的 repeat 过滤；按住 Enter 会反复
		// 激活并来回开合气泡。重复键在到达默认激活前消费掉，首次按键不受影响。
		trig.OnKey(func(k ui.KeyEvent) bool {
			return k.Repeat && k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace)
		})
	} else {
		// 默认路径不覆盖 OnClick，保留 Switch / Checkbox / Link / 带 OnClick 的
		// Button 等控件自己的点击行为。
		pressed := false
		trig.OnPointer(func(ev ui.PointerEvent) {
			if ev.Button != 0 {
				pressed = false
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				pressed = true
			case ui.PointerRelease:
				if pressed {
					pressed = false
					if trig.Bounds().Contains(ev.Window) {
						toggleOpen()
					}
				}
			case ui.PointerCancel:
				pressed = false
			}
		})
		trig.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods == 0 && !k.Repeat && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace) {
				toggleOpen()
			}
			return false
		})
	}

	// view 是交给 PopoverBase 的展示信号。未使用禁用能力时 view 就是 open 本身
	// （外部 Set 与内部交互直接互相可见）。一旦存在静态禁用（受控）或动态禁用
	// 信号，就用独立镜像承接展示：PopoverBase 的 dismiss 写 view=false 时，先看
	// disabledNow——禁用且 open 仍为 true 则把展示态恢复为 true（对齐上游 disabled
	// 只拦内部 onInternalOpenChange：不拦受控展示、Esc/外部点击/触发器点击不改变
	// 受控值，先于 showLayer 的 Watch 注册借用 MyGo refusable held 保留原浮层/焦点）；
	// 未禁用则把 false 写回 open（内部/受控开合真实跃迁、清理 hover 并回调一次）。
	// 确认/取消、点击、hover 与外部 Set 都仍写 open，经镜像 Watch 同步到 view。
	view := open
	if (cfg.open != nil && cfg.disabled) || cfg.disabledSignal != nil {
		view = ui.NewSignal(open.Peek())
		syncing := false
		ui.Watch(open.Get, func(on, prev bool) {
			if on != prev || view.Peek() != on {
				syncing = true
				view.Set(on)
				syncing = false
			}
		})
		ui.Watch(view.Get, func(on, _ bool) {
			if syncing || on {
				return
			}
			if disabledNow() && open.Peek() {
				view.Set(true)
				return
			}
			if open.Peek() {
				open.Set(false)
			}
		})
	}
	ui.PopoverBase(anchor, view, func(panel ui.Element) {
		if hover != nil {
			panel.OnHover(hover.panel)
		}
		panel = internal.PopupPanel(t, panel)
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			drawPanelArrow(p, panel, anchor, r, internal.BgElevated(t))
		})
		box := ui.Column().Style(style.MinWidth(t.Space(44)), style.Padding(t.Space(3)))
		box.Children(func() {
			// antd 6.7.2 Popconfirm：message 行 = 警告图标（ExclamationCircleFilled，
			// 14px、colorWarning、与文字间距 8px）+ [title 600 / description 正文色]；
			// description 与 title 间距 marginXXS 4px；message 行下留 marginXS 8px 再放按钮。
			msgRow := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start), style.MarginBottom(t.Space(2)))
			msgRow.Children(func() {
				if cfg.showIcon {
					// antd 6.7.2 Popconfirm：message 行 = 图标槽（14px）+ 文字列；
					// showIcon=false 时整个图标槽不渲染、不占位。
					iconBox := ui.Box().Style(style.Width(t.Space(3.5)), style.Height(t.Space(3.5)), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
					iconBox.Children(func() {
						if cfg.icon != "" {
							if _, ok := parseSVG(cfg.icon); ok {
								// 自定义 SVG 仍用 14px 图标槽，颜色取警告语义色，
								// 与默认实心感叹号的尺寸/风格对齐。
								Icon(cfg.icon, IconSizeDIP(t.Space(3.5)), IconColor(alertColor(t, StatusWarning)))
								return
							}
						}
						// 默认图标沿用既有绘制；空串/无效 SVG 也走这里。
						alertGlyph(StatusWarning, alertColor(t, StatusWarning), t.Space(3.5))
					})
				}
				textCol := ui.Column().Style(style.Grow(1), style.Gap(t.Space(1)))
				textCol.Children(func() {
					if cfg.title != "" {
						weight := 600
						if cfg.message == "" {
							weight = 400 // antd：title 是唯一子节点时字重 400
						}
						ui.Text(cfg.title).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize), style.FontWeight(weight))
					}
					// antd 6.7.2 Popconfirm 的 description 是 colorText（不是 0.45 灰）。
					ui.Text(cfg.message).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			})
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Justify(style.End))
			row.Children(func() {
				if cfg.showCancel {
					cancelBase := []ControlOption{Size(Small)}
					cancelAction := func() {
						open.Set(false)
						if cfg.onCancel != nil {
							// 上游 popconfirm/index.js:60-68 先 settingOpen(false)（同步
							// onOpenChange(false)）再 onCancelProp；事件处理器会批处理写入，
							// 用 Flush 先让关闭 watch 运行，保证可观察的回调顺序一致。
							ui.Flush()
							cfg.onCancel()
						}
					}
					Button(cfg.cancelText, popconfirmButtonOptions(cancelBase, cfg.cancelButtonProps, cancelAction)...)
				}
				// antd okType 默认 primary；danger 由 PopconfirmDanger 显式开启。
				okClick := func() {
					if cfg.onConfirm != nil {
						cfg.onConfirm()
					}
					open.Set(false)
				}
				okBase := popconfirmOkOptions(cfg.okType, cfg.danger)
				okBase = append(okBase, Size(Small))
				Button(cfg.okText, popconfirmButtonOptions(okBase, cfg.okButtonProps, okClick)...)
			})
		})
	})
	if cfg.onOpenChange != nil {
		// 在 PopoverBase 之后注册：开合变化时先让 hoverLifecycle 清理定时器与所有权、
		// 让浮层更新，再通知应用；挂载初值（含受控 true）不触发；Signal 只在值变化
		// 时唤醒；受控信号的外部 Set 与内部写回同样只通知一次。
		onOpenChange := cfg.onOpenChange
		first := true
		ui.Watch(open.Get, func(on, prev bool) {
			if first {
				first = false
				return
			}
			if on != prev {
				onOpenChange(on)
			}
		})
	}
	return host
}

// popconfirmButtonOptions 合成内部确认/取消按钮的最终选项：内部默认（base）→ 用户
// 的 Button props（可覆盖默认样式）→ 唯一的组合 OnClick。OnClick 先执行内部动作，
// 若用户也传了 OnClick，则先 ui.Flush() 让关闭写入的 Watch（OnOpenChange(false)、
// 浮层关闭、焦点归还）运行，再调用用户回调，对齐上游 ActionButton/onInternalCancel
// 的「内部完成后再调 props.onClick」顺序。整个组合回调仍包在 Button 的
// disabled/loading 守卫内，因此静态或动态 loading/disabled 时两者都不执行。
func popconfirmButtonOptions(base, props []ControlOption, action func()) []ControlOption {
	probe := &controlConfig{}
	applyOptions(probe, props)
	opts := make([]ControlOption, 0, len(base)+len(props)+1)
	opts = append(opts, base...)
	opts = append(opts, props...)
	opts = append(opts, OnClick(func() {
		action()
		if probe.onClick != nil {
			ui.Flush()
			probe.onClick()
		}
	}))
	return opts
}

// popconfirmOkOptions 把 PopconfirmOkType 的按钮变体映射到 Button 选项，
// 并把 PopconfirmDanger 合并为危险色。未显式设置（零值）/VariantSolid/
// VariantFilled/未知值回落 antd okType 默认的 primary（Primary 选项）；其余
// 变体分别对应 default（不追加类型选项，即描边）/dashed/text/link。danger 在
// 类型选项之后追加，保持既有「Primary + Danger」的选项顺序与红色主按钮外观。
func popconfirmOkOptions(kind ButtonVariantKind, danger bool) []ControlOption {
	opts := make([]ControlOption, 0, 2)
	switch kind {
	case VariantOutlined: // antd default
	case VariantDashed:
		opts = append(opts, Dashed())
	case VariantText:
		opts = append(opts, ButtonText())
	case VariantLink:
		opts = append(opts, ButtonLink())
	default: // "", VariantSolid, VariantFilled, unknown → antd primary
		opts = append(opts, Primary())
	}
	if danger {
		opts = append(opts, Danger())
	}
	return opts
}

// PopoverOption 定制 Popover。
type PopoverOption func(*popoverConfig)

type popoverConfig struct {
	title string
	hover bool
}

// PopoverTitle 气泡标题（antd Popover 的 title）：600 字重，标题与内容之间以 1px
// 分隔线断开；不传时只有内容（与 antd 省略 title 时一致）：
//
//	open := ui.NewSignal(false)
//	ant.Popover(func() {
//	    ant.Button("详情", ant.OnClick(func() { open.Set(!open.Peek()) }))
//	}, open, func() {
//	    ant.Paragraph("内容")
//	}, ant.PopoverTitle("标题"))
func PopoverTitle(s string) PopoverOption {
	return func(c *popoverConfig) { c.title = s }
}

// PopoverHover 为 Popover 开启 antd 默认的悬停生命周期（opt-in；默认仍完全
// 受控、不自动触发）：指针在锚点停留 100ms（mouseEnterDelay）后把 open 置
// true；离开锚点与面板后保持 100ms（mouseLeaveDelay）再置 false；从锚点移到
// 面板或反向移入时取消待关闭；进入延迟期间离开则撤销待打开，不闪幽灵气泡。
//
// 只有由本选项的悬停打开（hoverOwned）才会自动关闭：应用外部 open.Set(true)
// 打开、或调用方自己点击打开的受控气泡，不会因指针离开被误关。点击面板外
// 部/Esc 仍由 PopoverBase 立即关回 false；调用方在锚点上的 OnClick 仍照常
// 执行。需要完全固定的受控开关时不要传本选项。
func PopoverHover() PopoverOption {
	return func(c *popoverConfig) { c.hover = true }
}

// hoverTriggerDelay 是 PopoverHover / PopconfirmHover 的进入与离开延迟：antd
// 6.7.2 Popover/Popconfirm 的 mouseEnterDelay/mouseLeaveDelay 默认 0.1s。
const hoverTriggerDelay = 100 * time.Millisecond

// hoverLifecycle 是 PopoverHover 与 PopconfirmHover 共用的 100ms 双区悬停状态
// 机：指针在锚点或面板内（anchorHover/panelHover）时延迟打开；两者都离开后
// 延迟关闭。只有 hoverOwned（由悬停打开的）会被离开自动关闭；外部/点击/键盘
// 打开的不会被误关。open 变 false 或组件清理时取消 pending 定时器并清所有权；
// cancelOnOpen 为真时打开也会取消 pending 的进入/关闭定时器。
type hoverLifecycle struct {
	c                      *ui.Context
	open                   *ui.Signal[bool]
	disabled               func() bool
	anchorHover            bool
	panelHover             bool
	hoverOwned             bool
	enterTimer, closeTimer func()
	cancelOnOpen           bool
}

func newHoverLifecycle(c *ui.Context, open *ui.Signal[bool], cancelOnOpen bool) *hoverLifecycle {
	h := &hoverLifecycle{c: c, open: open, cancelOnOpen: cancelOnOpen}
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			if h.cancelOnOpen {
				h.cancelEnter()
				h.cancelClose()
			}
			return
		}
		h.cancelEnter()
		h.cancelClose()
		h.panelHover = false
		h.hoverOwned = false
	})
	ui.OnCleanup(func() {
		h.cancelEnter()
		h.cancelClose()
	})
	return h
}

func (h *hoverLifecycle) cancelEnter() {
	if h.enterTimer != nil {
		h.enterTimer()
		h.enterTimer = nil
	}
}

func (h *hoverLifecycle) cancelClose() {
	if h.closeTimer != nil {
		h.closeTimer()
		h.closeTimer = nil
	}
}

// blocked reports whether opening/closing by hover is disabled now. PopoverHover
// leaves disabled nil; Popconfirm sets it from its static/dynamic disabled state.
func (h *hoverLifecycle) blocked() bool { return h.disabled != nil && h.disabled() }

// anchor 记录指针是否在锚点（含其子元素）内；panel 记录是否在面板内。
func (h *hoverLifecycle) anchor(in bool) {
	h.anchorHover = in
	h.change()
}

func (h *hoverLifecycle) panel(in bool) {
	h.panelHover = in
	h.change()
}

func (h *hoverLifecycle) change() {
	if h.blocked() {
		// 禁用期间不发起新开、不自动关闭：取消两端的 pending 定时器，但保留
		// anchorHover/panelHover/hoverOwned；信号恢复 false 时由外部再次调用
		// change()，按当前指针与打开状态重新计时进入/离开。
		h.cancelEnter()
		h.cancelClose()
		return
	}
	if h.anchorHover || h.panelHover {
		h.cancelClose()
		if h.open.Peek() || h.enterTimer != nil {
			return
		}
		h.enterTimer = h.c.After(hoverTriggerDelay, func() {
			h.enterTimer = nil
			if h.blocked() {
				return
			}
			if (h.anchorHover || h.panelHover) && !h.open.Peek() {
				h.hoverOwned = true
				h.open.Set(true)
			}
		})
		return
	}
	h.cancelEnter()
	h.cancelClose()
	if !h.open.Peek() || !h.hoverOwned {
		return
	}
	h.closeTimer = h.c.After(hoverTriggerDelay, func() {
		h.closeTimer = nil
		if h.blocked() {
			return
		}
		if !h.anchorHover && !h.panelHover && h.hoverOwned {
			h.hoverOwned = false
			h.open.Set(false)
		}
	})
}

// Popover 通用气泡卡片（antd Popover）：完全由 open 信号控制的锚定浮层（本控件
// 不处理点击，点击开合请在 anchor 闭包里自己置位），内容与触发器都可由调用方
// 构建。open 由调用方用 ui.NewSignal 创建并持有：
//
//	detailOpen := ui.NewSignal(false)
//	ant.Popover(func() {
//	    ant.Button("详情", ant.OnClick(func() { detailOpen.Set(!detailOpen.Peek()) }))
//	}, detailOpen, func() {
//	    ant.Paragraph("气泡内容")
//	}, ant.PopoverTitle("标题"))
//
// 1.0 的 ui.PopoverBase 直接接收锚点元素与开关信号，弹出的面板由 MyGo 管理
// 生命周期；点击面板外部或按 Esc 会把 open 置 false。
func Popover(anchor func(), open *ui.Signal[bool], body func(), opts ...PopoverOption) ui.Element {
	c := ui.Current()
	cfg := &popoverConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	host := ui.Row()
	var anchorEl ui.Element
	host.Children(func() {
		anchorEl = ui.Row()
		anchorEl.Children(anchor)
	})
	var hover *hoverLifecycle
	if cfg.hover {
		// 与 antd Popover（tooltip/index.js:76-77）默认同为 100ms 进入/离开。
		// Popover 的受控 open 可在进入延迟中被外部置 true：保持原语义（不取消
		// 定时器，回调触发时看到 open 已 true 即不夺取所有权）。
		hover = newHoverLifecycle(c, open, false)
		anchorEl.OnHover(hover.anchor)
	}
	ui.PopoverBase(anchorEl, open, func(panel ui.Element) {
		if cfg.hover {
			panel.OnHover(hover.panel)
		}
		panel = internal.PopupPanel(t, panel)
		panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
			drawPanelArrow(p, panel, anchorEl, r, internal.BgElevated(t))
		})
		box := ui.Column().Style(style.MinWidth(t.Space(44)), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		box.Children(func() {
			if cfg.title != "" {
				// antd 6.7.2 Popover（非 wireframe）：标题下无分割线、无额外 padding，
				// 只有 titleMarginBottom 8px——由外层 Column 的 Gap(8) 承担。
				head := ui.Row().Style(style.Width(style.Fill))
				head.Children(func() {
					ui.Text(cfg.title).Style(style.TextColor(style.Palette.Text), style.FontWeight(600), style.FontSize(t.FontSize), style.SingleLine(true))
				})
			}
			body()
		})
	})
	return host
}

// ContextMenuItem 右键菜单项。
type ContextMenuItem struct {
	// ID 选择回调的标识（留空用 Label）。
	ID string
	// Label 显示文字。
	Label string
	// Danger 危险项（红色文字，如删除）。
	Danger bool
}

// ContextMenuOption 定制 ContextMenu。
type ContextMenuOption func(*contextMenuConfig)

type contextMenuConfig struct{ onSelect func(id string) }

// ContextMenuOnSelect 选择菜单项后的回调，参数为 ContextMenuItem.ID（留空时
// 为 Label）。
func ContextMenuOnSelect(fn func(id string)) ContextMenuOption {
	return func(c *contextMenuConfig) { c.onSelect = fn }
}

// ContextMenu 右键菜单（antd Dropdown trigger="contextMenu"）：在目标元素上
// 右键或按菜单键弹出，选择后经 ContextMenuOnSelect 回调：
//
//	ant.ContextMenu(func() {
//	    ant.Paragraph("右键这一行")
//	}, []ant.ContextMenuItem{
//	    {ID: "rename", Label: "重命名"},
//	    {ID: "delete", Label: "删除", Danger: true},
//	}, ant.ContextMenuOnSelect(app.handleMenu))
func ContextMenu(target func(),
	items []ContextMenuItem, opts ...ContextMenuOption) ui.Element {
	c := ui.Current()
	cfg := &contextMenuConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 宿主与目标行都撑满宽度：右键菜单的目标通常是一整行（列表行、卡片），
	// 不撑满时子元素的 FillWidth 失效、可右键区域缩成内容宽。
	host := ui.Row().Style(style.Width(style.Fill))
	var targetEl ui.Element
	host.Children(func() {
		targetEl = ui.Row().Style(style.Width(style.Fill))
		targetEl.Children(target)
	})
	open := ui.NewSignal(false)
	m := ui.ContextMenuBase(targetEl, open)
	m.Popup(func(panel ui.Element) {
		// antd 6.7.2 Dropdown 菜单：内边距 4、圆角 borderRadiusLG(8)、
		// boxShadowSecondary 三层，无描边（此前 1px border + radius 6 且无投影）。
		shadows := internal.PanelShadows(t)
		panel.Style(
			style.Padding(t.Space(1)),
			style.Radius(internal.ControlRadius(t, Large)),
			style.Background(style.Palette.Surface),
			style.Shadow(shadows[0], shadows[1:]...),
			// antd Dropdown 菜单触发（trigger="contextMenu"）复用 dropdown 的
			// slide-up 200ms：enter EaseOutQuint / exit EaseInQuint，scaleY .8→1。
			// 右键菜单在指针处弹出，沿锚点指针位置展开。
			ui.Animate(&ui.Transition{Animation: internal.MotionSlideIn(), ExitEase: internal.EaseInQuint, Pose: true, Opacity: true}),
			style.Enter(style.Opacity(0), style.Pose(style.Transform{ScaleY: 0.8})),
			style.Exit(style.Opacity(0), style.Pose(style.Transform{ScaleY: 0.8})),
		)
		for _, it := range items {
			fg := style.Palette.Text
			if it.Danger {
				fg = style.Palette.Danger
			}
			// antd 菜单项：padding 5×12、字号 14、lineHeight 22 → 32 高，圆角
			// borderRadiusSM(4)，悬停 controlItemBgHover=colorFillTertiary(0.04)
			//（危险项同样浅底、文字保持 colorError）。
			item := m.Item().Style(
				style.Padding(t.Space(1.25), t.Space(3)),
				style.Radius(internal.ControlRadius(t, Small)),
				style.Hover(style.Background(internal.FillTertiary(t))),
				// antd dropdown/style/index.js:201-214 的 .ant-dropdown-menu-item
				// transition all 200ms（CSS 默认 ease），底色/hover 走该 Colors 过渡。
				ui.Animate(&ui.Transition{Animation: dropdownMenuMotion, Colors: true}),
			)
			item.Children(func() {
				ui.Text(it.Label).Style(
					style.TextColor(fg),
					style.FontSize(t.FontSize),
					style.FixedLineHeight(t.Space(5.5)), // antd lineHeight 22 → 条目 32 高
					style.SingleLine(true),
				)
			})
			// MenuParts.Item 被选中时会先关闭弹层再运行 OnClick（MyGo 1.0 行为）。
			item.OnClick(func() {
				if cfg.onSelect != nil {
					id := it.ID
					if id == "" {
						id = it.Label
					}
					cfg.onSelect(id)
				}
			})
		}
	})
	return host
}

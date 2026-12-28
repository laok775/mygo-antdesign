package ant

import (
	"regexp"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// SizeKind 控件尺寸档（antd size）。提供 Small / Middle / Large 常量
// （antd 6.3 起把 middle 更名为 medium，取值含义不变）。
type SizeKind = internal.SizeKind

const (
	Small  = internal.SizeSmall
	Middle = internal.SizeMiddle
	Large  = internal.SizeLarge
)

// ButtonColorKind 对齐 antd Button 的 color 属性（选项 ButtonColor 的取值类型）。
type ButtonColorKind string

const (
	ColorDefault  ButtonColorKind = "default"
	ColorPrimary  ButtonColorKind = "primary"
	ColorDanger   ButtonColorKind = "danger"
	ColorPurple   ButtonColorKind = "purple"
	ColorGeekblue ButtonColorKind = "geekblue"
	ColorCyan     ButtonColorKind = "cyan"
	ColorMagenta  ButtonColorKind = "magenta"
)

// ButtonVariantKind 对齐 antd Button 的 variant 属性（选项 ButtonVariant 的取值类型）。
type ButtonVariantKind string

const (
	VariantSolid    ButtonVariantKind = "solid"
	VariantOutlined ButtonVariantKind = "outlined"
	VariantDashed   ButtonVariantKind = "dashed"
	VariantFilled   ButtonVariantKind = "filled"
	VariantText     ButtonVariantKind = "text"
	VariantLink     ButtonVariantKind = "link"
)

// ButtonShapeKind 按钮形状（antd shape；选项 ButtonShape 的取值类型）。
type ButtonShapeKind string

const (
	ShapeDefault ButtonShapeKind = "default"
	ShapeCircle  ButtonShapeKind = "circle" // 圆形：图标按钮为正圆
	ShapeRound   ButtonShapeKind = "round"  // 胶囊：两端半圆
)

// ButtonIconPlacementKind 按钮图标位置（antd iconPlacement；选项 ButtonIconPlacement 的取值类型）。
type ButtonIconPlacementKind string

const (
	IconPlacementStart ButtonIconPlacementKind = "start"
	IconPlacementEnd   ButtonIconPlacementKind = "end"
)

// Primary 主按钮（antd type="primary"，等价 VariantSolid + ColorPrimary）。
func Primary() ControlOption {
	return func(c *controlConfig) { c.variant = VariantSolid; c.color = ColorPrimary }
}

// Dashed 虚线按钮（antd type="dashed"，等价 VariantDashed）。
func Dashed() ControlOption {
	return func(c *controlConfig) { c.variant = VariantDashed }
}

// ButtonText 文字按钮（antd type="text"，等价 VariantText）。
func ButtonText() ControlOption {
	return func(c *controlConfig) { c.variant = VariantText }
}

// ButtonLink 链接按钮（antd type="link"，等价 VariantLink + ColorPrimary）。
func ButtonLink() ControlOption {
	return func(c *controlConfig) { c.variant = VariantLink; c.color = ColorPrimary }
}

// ButtonColor 设置按钮色彩（antd color 属性）。与 ButtonVariant 组合可派生
// 更多变体；默认 ColorDefault（灰系）。
func ButtonColor(v ButtonColorKind) ControlOption {
	return func(c *controlConfig) { c.color = v }
}

// ButtonVariant 设置按钮变体（antd variant 属性）。默认
// VariantOutlined。
func ButtonVariant(v ButtonVariantKind) ControlOption {
	return func(c *controlConfig) { c.variant = v }
}

// Danger 危险变体（antd danger）。
func Danger() ControlOption { return func(c *controlConfig) { c.danger = true } }

// Size 设置尺寸档。
func Size(s SizeKind) ControlOption { return func(c *controlConfig) { c.size = s } }

// Loading 加载态（antd loading）：禁点。Button 整颗按钮 65% 不透明度并在文字前
// 显示加载指示；Switch 在滑块内显示旋转指示。其余收 ControlOption 的控件暂不支持。
func Loading(b bool) ControlOption { return func(c *controlConfig) { c.loading = b } }

// ButtonLoadingSignal 运行时绑定按钮的 loading 状态（antd Button 的 loading
// 可随请求动态切换）。信号为 true 时按钮显示 LoadingOutlined、拦截点击、仍
// 可聚焦；为 false 时恢复。默认加载图标按 antd DefaultLoadingIcon 与
// button/style 的 CSSMotion 在 300ms（motionEaseInOut）内展开/收起：宽度、
// 不透明度、缩放与图标间距随进度变化；整颗按钮的不透明度在 200ms 内过渡到
// 既有的 0.65。传入本选项后以信号为准，忽略 Loading(bool) 的静态值；信号为
// nil 等同未传，保持 Loading(bool) 的旧静态路径。仅 Button 读取；ReduceMotion
// 下直接到位且不旋转。
func ButtonLoadingSignal(sig *ui.Signal[bool]) ControlOption {
	return func(c *controlConfig) { c.loadingSignal = sig }
}

// Disabled 禁用（antd disabled）。按钮为 antd 禁用配色（浅灰底、25% 文字、
// 灰描边），其余控件各自按 antd 的禁用态绘制。
func Disabled(b bool) ControlOption { return func(c *controlConfig) { c.disabled = b } }

// Block 宽度撑满父容器（antd block）。
func Block() ControlOption { return func(c *controlConfig) { c.block = true } }

// Ghost 幽灵按钮：背景透明，文字与描边保留变体色；默认色幽灵为白字白描边，
// 用于深色 / 花色背景（antd ghost）。实底变体会按 antd 规则转为描边。
func Ghost() ControlOption { return func(c *controlConfig) { c.ghost = true } }

// ButtonShape 设置形状：ShapeCircle（圆形）/ ShapeRound（胶囊）。图标按钮配
// ShapeCircle 即 antd 的圆形图标按钮。
func ButtonShape(s ButtonShapeKind) ControlOption { return func(c *controlConfig) { c.shape = s } }

// ButtonIcon 设置图标，svg 为包内图标常量（Search / Download / Plus …），
// 图标颜色跟随按钮文字：
//
//	ant.Button("搜索", ant.Primary(), ant.ButtonIcon(ant.Search))
//	ant.Button("", ant.Primary(), ant.ButtonIcon(ant.Search), ant.ButtonShape(ant.ShapeCircle))
func ButtonIcon(svg string) ControlOption { return func(c *controlConfig) { c.icon = svg } }

// ButtonIconPlacement 设置图标位置：IconPlacementStart（默认，在文字前）或
// IconPlacementEnd（在文字后）。
func ButtonIconPlacement(p ButtonIconPlacementKind) ControlOption {
	return func(c *controlConfig) { c.iconPos = p }
}

// ButtonAutoInsertSpace 两个汉字的按钮文案之间是否插入空格（antd
// autoInsertSpace，默认 true）。只对无图标的非文字 / 链接变体（描边 /
// 虚线 / 实底 / 填充）按钮生效。
func ButtonAutoInsertSpace(b bool) ControlOption { return func(c *controlConfig) { c.insertSp = b } }

// OnClick 点击回调，目前仅 Button 与 Link 读取（其余收 ControlOption 的控件
// 暂不支持，见 option_matrix_test.go）。直接绑定 MyGo 的 Element.OnClick，
// 语义对齐 React 的 onClick：一次点击只触发一次；loading / disabled 时由
// 守卫拦截。
func OnClick(fn func()) ControlOption { return func(c *controlConfig) { c.onClick = fn } }

// rxTwoCNChar 与 antd 一致：恰好两个 CJK 统一表意文字。
var rxTwoCNChar = regexp.MustCompile(`^[\x{4e00}-\x{9fa5}]{2}$`)

// Button 创建 Ant Design 风格的按钮，基于 MyGo 的 ButtonBase（无外观
// 底座，自带焦点、键盘 Enter/Space 与无障碍支持）：
//
//	ant.Button("保存", ant.Primary())
//	ant.Button("删除", ant.Danger(), ant.OnClick(app.remove))
//	ant.Button("下载", ant.ButtonIcon(ant.Download), ant.ButtonIconPlacement(ant.IconPlacementEnd))
//
// 默认 type=default / variant=outlined / size=middle；推荐按
// type → shape → size → loading → disabled 的顺序设置选项（同 antd）。
// 共享选项中 Size / Disabled / Loading / AriaLabel 与 OnClick 生效；
// OnChange 不是按钮语义（用 OnClick），Placeholder / AllowClear / Invalid 不生效。
func Button(label string, opts ...ControlOption) ui.Element {
	c := ui.Current()
	cfg := &controlConfig{
		variant: VariantOutlined, color: ColorDefault,
		size: internal.SizeMiddle, insertSp: true, iconPos: IconPlacementStart,
	}
	applyOptions(cfg, opts)

	t := ui.Untrack(c.Theme)
	// danger 优先于 color（antd：danger 标志使按钮呈红色语义）。
	if cfg.danger {
		cfg.color = ColorDanger
	}
	variant, color := string(cfg.variant), string(cfg.color)
	pal := buttonPalette2(t, variant, color, cfg.ghost)
	if cfg.disabled {
		pal = buttonDisabled(t, variant)
	}
	guard := cfg.disabled || cfg.loading
	// 动态 loading 以 ButtonLoadingSignal 为准（覆盖静态 Loading(bool)）；
	// 未传信号时读取静态值，旧路径与旧外观保持不变。
	dynamic := cfg.loadingSignal != nil
	loadingNow := func() bool { return cfg.loading }
	initialLoading := cfg.loading
	if dynamic {
		sig := cfg.loadingSignal
		loadingNow = func() bool { return sig.Get() }
		initialLoading = sig.Peek()
	}
	guardNow := func() bool { return cfg.disabled || loadingNow() }
	// 图标尺寸 = 按钮内容字号（antd .anticon 1em）；图标与文字间距 antd
	// iconGap = marginXS = 8。字体/间距也供加载槽的动画宽度使用。
	font := internal.ControlFont(t, cfg.size)
	iconGap := t.Space(2)
	reduceMotion := ui.Untrack(c.Preferences).ReduceMotion
	var loadingSpin *ui.Animated
	if !reduceMotion {
		if dynamic {
			// 动态 loading 的旋转在信号 true 时 Play、false 时 Stop（见下方
			// Watch），静止不请求帧；ReduceMotion 时不建，保留静态图标。
			loadingSpin = ui.NewAnimated(0, ui.Animation{})
		} else if cfg.loading {
			// antd DefaultLoadingIcon 内的 LoadingOutlined 走 .anticon-spin：
			// loadingCircle 1s infinite linear（0→360°）。ReduceMotion 时不建
			// 循环动画，仍保留静态图标（TimelinePending 的既有取舍）。
			loadingSpin = ui.Loop(time.Second, ui.Linear)
		}
	}
	// antd DefaultLoadingIcon（非 existIcon）的 CSSMotion：300ms 内 width /
	// opacity / scale 由 0→1，图标与文字之间的 iconGap 同步由 0→8。槽宽度 =
	// p*(font+gap)，外层按钮不再另加 Gap，收起时不会残留 8px 空位。
	var loadProgress, slotShift *ui.Animated
	if dynamic && cfg.icon == "" {
		p0 := float32(0)
		// slotShift 让固定 1em 宽的字形盒在 p*font 的可见槽内居中：start
		// 向左移 -(1-p)font/2，end 从槽左侧移到 p*iconGap+p*font/2 处。
		// 槽本身只设置宽度并左对齐，避免父 Row 对超宽子项的 justify 回退。
		s0 := float32(-font / 2)
		if initialLoading {
			s0 = 0
			if cfg.iconPos == IconPlacementEnd {
				s0 = iconGap
			}
		}
		if initialLoading {
			p0 = 1
		}
		loadProgress = ui.NewAnimated(p0, ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseAntdInOut})
		slotShift = ui.NewAnimated(s0, ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseAntdInOut})
	}
	// antd Button 根节点 transition 含 opacity 200ms motionEaseInOut。这里用
	// Animated + LiveOpacity 而不是 Transition.Opacity：ui.Animated 在
	// ReduceMotion 下自动立即到位（不请求帧），且不依赖构建期是否已开启
	// ReduceMotion（Tester/桌面在运行时切换偏好也成立）。
	var fade *ui.Animated
	if dynamic {
		f0 := float32(1)
		if initialLoading {
			f0 = 0.65
		}
		fade = ui.NewAnimated(f0, ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseAntdInOut})
	}
	if dynamic {
		sig := cfg.loadingSignal
		spinFrames := []ui.Keyframe{{Value: 0}, {At: time.Second, Value: 1, Ease: ui.Linear}}
		ui.Watch(sig.Get, func(on, _ bool) {
			if loadProgress != nil {
				if on {
					loadProgress.Set(1)
				} else {
					loadProgress.Set(0)
				}
			}
			if slotShift != nil {
				target := float32(-font / 2)
				if on {
					target = 0
					if cfg.iconPos == IconPlacementEnd {
						target = iconGap
					}
				}
				slotShift.Set(target)
			}
			if fade != nil {
				if on {
					fade.Set(0.65)
				} else {
					fade.Set(1)
				}
			}
			if loadingSpin != nil {
				if on {
					// 取消后重新展开时从 0° 起转，保持 1s 线性循环相位。
					loadingSpin.Jump(0)
					loadingSpin.Play(spinFrames, ui.KeyframeOptions{Repeat: ui.RepeatForever})
				} else {
					loadingSpin.Stop()
				}
			}
		})
	}
	iconOnly := cfg.icon != "" && label == ""
	// 动态 loading + 默认加载图标时由加载槽自己容纳 iconGap，按钮根不再另加
	// Gap，避免收起时残留空位。
	rootGap := iconGap
	if dynamic && cfg.icon == "" {
		rootGap = 0
	}

	// 圆形 / 仅图标的按钮是控件高度见方的正方形，内边距归零。
	h := internal.ControlHeight(t, cfg.size)
	padX := internal.ButtonPaddingX(t, cfg.size)
	radius := internal.ControlRadius(t, cfg.size)
	fg := pal.Fg
	ringRadius := radius

	bw, borderColor := pal.BorderWidth, pal.Border
	if bw == 0 {
		// antd 所有按钮都保留 1px 描边（无描边变体用透明描边），否则 text/link/
		// filled 会比同文案的描边按钮窄 2px，并排成列时左缘累积错位。
		bw, borderColor = 1, style.Transparent
	}
	attrs := []style.Attr{
		style.Height(h),
		style.Padding(0, padX),
		style.Radius(radius),
		// antd 6 Button：color/background/border/box-shadow 200ms easeInOut 过渡。
		ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true}),
		style.Gap(rootGap),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Background(pal.Bg),
		style.BorderWidth(bw),
		style.BorderColor(borderColor),
		// 文字色落在按钮底座上，子 Text / Icon 继承；Hover / Pressed 才能用状态色
		// 覆盖它（v1 每帧按交互态取 pal.FgHover / pal.FgPressed）。
		style.TextColor(fg),
	}
	if pal.Shadow.A > 0 {
		// antd 6.7.2 Button：solid / outlined / dashed 带 `0 2px 0 0` 的底部
		// 描边阴影（button/style/variant.js 的 boxShadow: varRef('shadow')；
		// token.js 的 defaultShadow / primaryShadow / dangerShadow / 预设色）。
		// 偏移 2px 即 controlOutlineWidth；不随密度缩放，与描边同属 1–2px 视觉基准。
		// filled / text / link / ghost 与禁用态没有阴影（pal.Shadow 为零值）。
		attrs = append(attrs, style.Shadow(style.BoxShadow{Y: 2 * internal.LineWidth, Color: pal.Shadow}))
	}
	if pal.Dashed {
		attrs = append(attrs, style.BorderStyle(style.Dashed))
	}
	if cfg.block {
		// antd block：宽度撑满父容器（Column 中需显式交叉轴拉伸）。
		attrs = append(attrs, style.Width(style.Fill), style.AlignSelf(style.Stretch))
	} else {
		// antd 按钮是行内元素、按内容取宽：MyGo 的 Column 默认在交叉轴拉伸子级，
		// 不显式 Start 时竖排按钮会被拉成整列宽。
		attrs = append(attrs, style.AlignSelf(style.Start))
	}
	if iconOnly {
		// antd .ant-btn-icon-only：宽度 = 控件高度（正方形），内边距归零。
		attrs = append(attrs, style.Width(h), style.Height(h), style.Padding(0))
	}
	if dynamic && cfg.icon == "" && label == "" {
		// 无文案、无自定义图标时，antd loading 一开启即为 .ant-btn-icon-only：
		// 宽度 = 控件高度、内边距归零；收起后回到普通空按钮的内边距。
		attrs = append(attrs, style.When(loadingNow, style.Width(h), style.Padding(0)))
	}
	switch cfg.shape {
	case ShapeCircle:
		// 圆形：minWidth = 控件高度、无内边距、border-radius 50%。
		attrs = append(attrs, style.Padding(0), style.MinWidth(h), style.Radius(h/2))
		ringRadius = h / 2
	case ShapeRound:
		attrs = append(attrs, style.Radius(h/2))
		ringRadius = h / 2
	}
	if dynamic && !cfg.disabled {
		// 动态 loading 的按钮始终保留 Hover / Pressed 状态（antd 的 loading
		// 类只覆写 opacity 与 cursor，不屏蔽 hover）；点击是否触发仍由 guardNow
		// 与 Wave 守卫按当前 loading 拦截。
		attrs = append(attrs,
			style.Hover(style.Background(pal.BgHover), style.BorderColor(pal.BorderHover), style.TextColor(pal.FgHover)),
			style.Pressed(style.Background(pal.BgPressed), style.BorderColor(pal.BorderPressed), style.TextColor(pal.FgPressed)),
		)
	} else if !dynamic && !guard {
		// 交互态交给 MyGo 的样式状态（不再每帧轮询）：底色、描边与文字三态
		// 接线——variant.go 已计算 FgHover / FgPressed，默认描边悬停变主色
		// 文字、彩色 text/link 悬停文字变 hover 阶，与 antd 一致。
		attrs = append(attrs,
			style.Hover(style.Background(pal.BgHover), style.BorderColor(pal.BorderHover), style.TextColor(pal.FgHover)),
			style.Pressed(style.Background(pal.BgPressed), style.BorderColor(pal.BorderPressed), style.TextColor(pal.FgPressed)),
		)
	}
	if dynamic {
		// 动态 loading：整颗按钮 0.65 不透明度由 Animated 在 200ms 内补间
		// （antd opacityLoading + 200ms motionEaseInOut）；ReduceMotion 立即到位。
		attrs = append(attrs, ui.LiveOpacity(fade))
	} else if cfg.loading {
		// loading：整颗按钮 65% 不透明度（antd opacityLoading），点击由下方
		// guard 拦截；配色由 DimDisabled(false) 保持原样。注意 antd 的 loading
		// 不等于 disabled：按钮仍可聚焦（antd Button.js 只把 Disabled 传给
		// disabled），因此这里不再把 loading 并入 Disabled（见文件末尾的
		// .Disabled 调用），两处语义保持一致。
		attrs = append(attrs, style.Opacity(0.65))
	}
	el := ui.ButtonBase().Style(attrs...)
	el = joinRadius(el, radius)
	var wave *clickWave
	var hover *ui.Signal[bool]
	waveOn := !isUnBorderedVariant(variant) && (dynamic && !cfg.disabled || !dynamic && !guard)
	if waveOn {
		// antd 6.7.2 Button.js 只在非 text/link 变体上挂 Wave，且 disabled
		// 由浏览器阻止 click、loading 明确传 disabled: innerLoading。
		join := joinPos(compactJoin.Load())
		hover = ui.NewSignal(false)
		wave = attachClickWave(el, clickWaveConfig{
			radii: func(ui.Rect) [4]float32 {
				switch join {
				case joinFirst:
					return [4]float32{radius, 0, 0, radius}
				case joinLast:
					return [4]float32{0, radius, radius, 0}
				case joinMiddle:
					return [4]float32{}
				}
				return [4]float32{ringRadius, ringRadius, ringRadius, ringRadius}
			},
			color: func() style.Color {
				// antd 在 click 后的 rAF 读 getComputedStyle；鼠标点击时
				// :hover 生效，边框/底色已经切到 hover 阶（默认按钮的环是
				// colorPrimaryHover，而不是灰描边）。键盘激活用常态。
				if hover.Peek() {
					return targetWaveColor(t, pal.BorderHover, pal.BgHover)
				}
				return targetWaveColor(t, pal.Border, pal.Bg)
			},
			fallback: t.Accent,
		})
		el.OnHover(func(in bool) { hover.Set(in) })
	}
	if dynamic {
		el.Children(func() {
			loadingIcon := func() {
				if cfg.icon != "" {
					// antd DefaultLoadingIcon 的 existIcon 分支：图标槽宽度固定
					// 为 1em，直接在自定义图标与 LoadingOutlined 间切换，不走
					// width CSSMotion，只有根 opacity 随 200ms 过渡。
					ui.Show(loadingNow, func() {
						glyph := Icon(IconLoading, IconSizeDIP(font))
						if loadingSpin != nil {
							glyph.Style(style.Rotate(func() float32 { return loadingSpin.Get() * 360 }))
						}
					}, func() {
						// 不显式给色：图标继承按钮底座（含 Hover / Pressed）文字色。
						Icon(cfg.icon, IconSizeDIP(font))
					})
					return
				}
				// 默认加载图标：槽宽 = p*(font+gap)，固定 1em 宽的字形盒经
				// LivePose 平移+缩放后恰好落在 [0,p*font]（start）或
				// [p*gap,p*(font+gap)]（end）；槽本身始终左对齐，避免超宽子项
				// 触发 justify 回退。p=0 时槽宽 0、字形 opacity/scale 0。
				slotGap := iconGap
				if label == "" {
					slotGap = 0 // icon-only：加载图标后没有文字，不需要 iconGap
				}
				slot := ui.Row().Style(
					style.Width(func() float32 { return loadProgress.Get() * (font + slotGap) }),
					style.Height(font),
					style.Justify(style.Start),
					style.Align(style.Center),
					style.NoShrink(true),
				)
				slot.Children(func() {
					glyph := Icon(IconLoading, IconSizeDIP(font))
					glyph.Style(
						style.NoShrink(true),
						ui.LiveOpacity(loadProgress),
						ui.LivePose(ui.AnimatedPose{Scale: loadProgress, X: slotShift}),
					)
					if loadingSpin != nil {
						glyph.Style(style.Rotate(func() float32 { return loadingSpin.Get() * 360 }))
					}
				})
			}
			if cfg.iconPos == IconPlacementEnd {
				buttonLabel(label, font, cfg, loadingNow)
				loadingIcon()
			} else {
				loadingIcon()
				buttonLabel(label, font, cfg, loadingNow)
			}
		})
	} else {
		el.Children(func() {
			icon := func() {
				if cfg.loading {
					// antd DefaultLoadingIcon：LoadingOutlined（不是 Spin 的四点
					// Looper），1em 随按钮内容字号，颜色继承当前按钮文字色。
					glyph := Icon(IconLoading, IconSizeDIP(font))
					if loadingSpin != nil {
						glyph.Style(style.Rotate(func() float32 { return loadingSpin.Get() * 360 }))
					}
					_ = glyph
				} else if cfg.icon != "" {
					// 不显式给色：图标继承按钮底座（含 Hover / Pressed 状态）的文字色。
					Icon(cfg.icon, IconSizeDIP(font))
				}
			}
			if cfg.iconPos == IconPlacementEnd {
				buttonLabel(label, font, cfg, nil)
				icon()
			} else {
				icon()
				buttonLabel(label, font, cfg, nil)
			}
		})
	}

	// 禁用态由 antd 配色自行绘制：关闭 MyGo 的半透明置灰（DimDisabled），
	// 只保留「不响应点击、不取焦点」。loading 只拦截点击（上方 guard 与
	// OnClick 守卫），不做 Disabled：antd 的 loading 按钮仍可聚焦，Disabled
	// 才是不可聚焦 / 朗读为禁用的唯一来源。
	el.Disabled(cfg.disabled).DimDisabled(false)
	// AriaLabel：显式朗读名（antd aria-label），图标按钮尤其需要。
	if cfg.label != "" {
		el.Label(cfg.label)
	}

	if cfg.onClick != nil || wave != nil {
		el.OnClick(func() {
			if guardNow() {
				return
			}
			if wave != nil {
				wave.start()
			}
			if cfg.onClick != nil {
				cfg.onClick()
			}
		})
	}
	return el
}

// buttonLabel 渲染按钮文字：autoInsertSpace 为开、无图标、非文字 / 链接变体且
// 文案恰为两个汉字时，在两字之间留 0.34em——与 antd 相同用 letter-spacing 实现
// （尾部多出的一档用负外边距抵消），文本节点保持完整，便于查找与无障碍朗读。
// loadingNow 非 nil 时用于动态 loading：antd 在 innerLoading 时去掉
// two-chinese-chars 的 0.34em 字距，loading 结束后恢复；nil 走旧的静态判断。
func buttonLabel(label string, font float32, cfg *controlConfig, loadingNow func() bool) {
	if label == "" {
		return
	}
	txt := ui.Text(label).Style(style.FontSize(font), style.SingleLine(true))
	if cfg.insertSp && cfg.icon == "" && !isUnBorderedVariant(string(cfg.variant)) && rxTwoCNChar.MatchString(label) {
		sp := font * 0.34
		if loadingNow != nil {
			txt.Style(style.When(func() bool { return !loadingNow() }, style.LetterSpacing(sp), style.MarginEnd(-sp)))
		} else if !cfg.loading {
			txt.Style(style.LetterSpacing(sp), style.MarginEnd(-sp))
		}
	}
}

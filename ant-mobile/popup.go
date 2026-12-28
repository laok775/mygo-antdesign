package antmobile

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popup / CenterPopup（antd-mobile v5.43.0 Popup 自建，docs/design/16 §6.6）。
//
// 对齐 popup.css / popup.js 与 center-popup.css / center-popup.js：
// Popup 四向滑出层（bottom / top / left / right，弹簧 mass 0.4 / tension 300 /
// friction 30，从屏幕外平移到 0），body 白底无圆角；CenterPopup 居中卡片
// （min-width 280、max-width 75vw、圆角 8、scale 0.8→1 + opacity 0→1，
// 弹簧 mass 1.2 / tension 200 / friction 25）。遮罩默认 rgba(0,0,0,0.55)。
// 关闭图标 18px Weak 色、内边距 4px、距角 8px（各方向位置见 popup.css）。

// PopupPosition 弹出方向。
type PopupPosition string

const (
	PopupBottom PopupPosition = "bottom"
	PopupTop    PopupPosition = "top"
	PopupLeft   PopupPosition = "left"
	PopupRight  PopupPosition = "right"
	PopupCenter PopupPosition = "center" // CenterPopup
)

// PopupOption 定制弹出层。
type PopupOption func(*popupConfig)

type popupConfig struct {
	position       PopupPosition
	closeOnMask    bool
	showCloseIcon  bool
	closeIcon      string
	onClose        func()
	onMaskClick    func()
	afterShow      func()
	afterClose     func()
	topRadius      float32 // Picker / Cascader 弹层顶部 8px 圆角
	closeOnMaskFn  func()
	closeOnSwipe   bool
	showMask       bool
	destroyOnClose bool
	forceRender    bool
}

// PopupPositionOf 设置弹出方向（默认 bottom；center 即 CenterPopup）。
func PopupPositionOf(p PopupPosition) PopupOption { return func(c *popupConfig) { c.position = p } }

// PopupCloseOnMaskClick 点击遮罩关闭（antd-mobile Popup 默认关；false 关闭该行为）。
func PopupCloseOnMaskClick(b bool) PopupOption { return func(c *popupConfig) { c.closeOnMask = b } }

// PopupShowMask 是否渲染遮罩（antd-mobile Popup mask，默认 true）。false 时
// 不渲染 Mask/其淡入与点击；浮层本体/位置/圆角/关闭图标/其它关闭路径不变。
func PopupShowMask(b bool) PopupOption { return func(c *popupConfig) { c.showMask = b } }

// PopupCloseOnSwipe 向屏幕外侧快速轻扫关闭浮层（antd-mobile Popup closeOnSwipe，
// 默认 false）。仅 PopupBottom 向下、PopupTop 向上生效：在 250ms 内纵向移动
// 超过 50 DIP、均速超过 0.5 DIP/ms 的轻扫会触发 PopupOnClose 并关闭信号；
// 反向、过短、过慢或被取消的手势不关闭。左右侧弹层与 CenterPopup 不响应
// （CenterPopup 上游并无 closeOnSwipe 属性）。阈值取 antd-mobile 5.43.0
// 所用 @use-gesture/core 10.3.0 useDrag 的默认 swipe 参数，均速按整段指针
// 手势近似其末段速度。
func PopupCloseOnSwipe(b bool) PopupOption { return func(c *popupConfig) { c.closeOnSwipe = b } }

// PopupShowCloseIcon 显示右上 / 内侧关闭图标（默认关）。
func PopupShowCloseIcon(b bool) PopupOption { return func(c *popupConfig) { c.showCloseIcon = b } }

// PopupDestroyOnClose 关闭退场完成后销毁内容（对应 antd-mobile Popup
// destroyOnClose；默认 false，对齐上游 popup-base-props.js）。false 时首次
// 显示后关闭只隐藏内容，再次打开沿用同一内容节点（输入文本、局部状态、
// 滚动位置保留，不重新构建）；true 时退场 ghost 结束即卸载内容，再次打开
// 重新构建（状态重置）。与 PopupForceRender(true) 同时为 true 时按上游
// ShouldRender 先判 forceRender，内容始终保留，仅隐藏。
func PopupDestroyOnClose(b bool) PopupOption {
	return func(c *popupConfig) { c.destroyOnClose = b }
}

// PopupForceRender 首帧即构建隐藏内容（对应 antd-mobile Popup forceRender；
// 默认 false）。未打开时内容不占布局、不绘制、不可聚焦/点击、不进入读屏树；
// 首次打开直接复用，不重新构建；初始 open=true 时与其他 Popup 一样直接显示
// 终态、不播入场动画。默认 false 时从未显示过的 Popup 在首次打开前不构建内容。
func PopupForceRender(b bool) PopupOption { return func(c *popupConfig) { c.forceRender = b } }

// PopupCloseIcon 自定义关闭图标（SVG 源码字符串；对应 antd-mobile closeIcon，
// 但本地只收 SVG 字符串）。空串或解析失败回落 IconCloseOutline；不改变既有
// 26×26 命中区、距角 8 DIP、Weak 色与 18 DIP 尺寸，仅在 PopupShowCloseIcon(true)
// 时渲染。
func PopupCloseIcon(svg string) PopupOption { return func(c *popupConfig) { c.closeIcon = svg } }

// PopupOnClose 用户交互关闭回调（遮罩点击 / 关闭图标 / 启用后的轻扫均触发；
// 仅应用侧 Set(false) 不触发），与 antd-mobile 的 onClose 一致。
func PopupOnClose(fn func()) PopupOption { return func(c *popupConfig) { c.onClose = fn } }

// PopupOnMaskClick 点击可见遮罩的回调（对应 antd-mobile Popup onMaskClick；
// 本地无事件对象/参数）。不论 PopupCloseOnMaskClick 开关都会触发；若该开关
// 为 true，回调先于 PopupOnClose 与关闭信号执行。PopupShowMask(false) 无遮罩
// 时不触发；回调本身不改变关闭行为、焦点或其它属性。
func PopupOnMaskClick(fn func()) PopupOption {
	return func(c *popupConfig) { c.onMaskClick = fn }
}

// PopupAfterShow 入场停稳后回调（对应 antd-mobile Popup afterShow；本地无参数、
// 无事件对象，默认 nil）。仅在 open 由 false 变为 true、内容层已真正显示且本
// 弹层体/居中卡片与遮罩的入场弹簧（popupSlideSpring / centerSpring /
// maskSpring）全部停稳后调用一次：首帧、动画中间以及入场途中又关闭都不调用。
// 初始 open=true 属直接显示（本地不播入场动画，且与上游初始 visible=true 时
// 无位移的 spring 不触发 onRest 一致），不调用；关闭后再次打开会再次调用。
// 退场 ghost 中重新打开而停稳时也按新一轮打开调用一次。关闭时 pending 的
// afterShow 自动取消，组件卸载后不会迟到调用；回调运行时 open 仍为 true，
// 可读当前上下文，也可在回调内改 open 触发下一轮生命周期。
func PopupAfterShow(fn func()) PopupOption { return func(c *popupConfig) { c.afterShow = fn } }

// PopupAfterClose 退场停稳后回调（对应 antd-mobile Popup afterClose；本地无参数、
// 无事件对象，默认 nil）。在 open 变为 false 之后、遮罩与弹层体/居中卡片的
// 退场弹簧全部结束、内容层隐藏（destroyOnClose 时销毁）、模态层关闭并归还焦点
// 后的下一处理拍调用一次：退场首帧与动画中间不调用。与退出动作发生时即触发的
// PopupOnClose（用户交互关闭回调）不同；外部 open.Set(false)、遮罩点击、关闭
// 图标、Esc、确认/取消与轻扫关闭最终都归一到 open=false，因而都会触发本回调。
// open 在内容真正显示前又关闭（从未显示）与初始 open=false 不调用；退场途中
// 重新打开会取消这次 pending 的 afterClose，组件卸载也会取消 pending 回调、
// 不迟到也不 panic。
func PopupAfterClose(fn func()) PopupOption { return func(c *popupConfig) { c.afterClose = fn } }

// popupTopRadius 仅供同包 Picker / Cascader 弹层设置顶部 8px 圆角。
func popupTopRadius(r float32) PopupOption { return func(c *popupConfig) { c.topRadius = r } }

// popupCloseMaskHook 遮罩点击时先调用 fn（Cascader 的 onCancel 语义）。
func popupCloseMaskHook(fn func()) PopupOption { return func(c *popupConfig) { c.closeOnMaskFn = fn } }

// 弹簧参数（popup.js / center-popup.js useSpring config）。
var (
	popupSlideSpring = ui.Animation{Spring: ui.SpringOptions{Mass: 0.4, Stiffness: 300, Damping: 30, Precision: 0.1}}
	centerSpring     = clampedSpringAnimation(ui.SpringOptions{Mass: 1.2, Stiffness: 200, Damping: 25})
	maskSpring       = ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 250, Damping: 30, Precision: 0.01}}
)

// clampedSpringAnimation 实现 react-spring 的 clamp:true：沿着原 spring 的
// 轨迹走到首次到达 target 的时刻就停住，不越过 1 再回弹。MyGo 的
// SpringOptions 没有 clamp；用同一 SpringOptions.Progress 在首次到 1 前
// 采样为 Duration+Easing，可保留原轨迹并钳在 [0,1]。
func clampedSpringAnimation(o ui.SpringOptions) ui.Animation {
	for t := time.Duration(time.Millisecond); t <= 2*time.Second; t += time.Millisecond {
		if o.Progress(t) >= 1 {
			return ui.Animation{Duration: t, Ease: func(u float32) float32 {
				if u <= 0 {
					return 0
				}
				if u >= 1 {
					return 1
				}
				v := o.Progress(time.Duration(float64(u) * float64(t)))
				if v > 1 {
					return 1
				}
				return float32(v)
			}}
		}
	}
	return ui.Animation{Spring: o}
}

// popupPhase 是内容层当前所处的显示阶段：Hidden 时内容保持挂载但隐藏
// （destroyOnClose 时卸载），Enter / Shown / Exiting 时显示并按对应样式目标
// 驱动入场/退场弹簧。Enter 与 Exiting 使用同一个出场样式，所以再次打开或
// 关闭时弹簧从当前进度重新指向目标（退场途中重开自然回弹）。
type popupPhase uint8

const (
	popupHidden popupPhase = iota
	popupEnter
	popupShown
	popupExiting
)

// popupLifecycle 是一个 Popup 实例的 afterShow / afterClose 与内容生命周期状态。
// 字段只在窗口主线程上串行读写（构建、Watch apply、行/层 OnCleanup、AfterFrame
// 与 After(0) 处理器），不参与响应式绑定。
type popupLifecycle struct {
	shownRound   bool // 本轮 open 已真正显示（进入 Shown，或初始 open=true）
	showPending  bool // open 已 false→true，尚待入场停稳后调用 afterShow
	closePending bool // open 已 true→false 且内容已显示，尚待退场收尾后调用 afterClose
	closeCancel  func()
	quiet        int         // 入场路径在目标帧观察到静止的次数（1=已安排单次 After(0) 复核）
	exitQuiet    int         // 退场路径在目标帧观察到静止的次数（1=已安排单次 After(0) 复核）
	quietCancel  func()      // 单次静止复核 timer 的取消函数
	movingNow    func() bool // 内容/遮罩的 Transitioning 是否仍在动（阶段分支建立后可用）
	disposed     bool        // Popup 组件卸载/owner 销毁后不再投递任何生命周期回调
}

// Popup 受控弹出层（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Popup(open, func() { /* 内容 */ },
//	    antmobile.PopupPositionOf(antmobile.PopupBottom))
//
// 对齐 antd-mobile Popup 的内容生命周期（utils/should-render.js）：默认
// destroyOnClose=false，首次显示后内容节点常驻，关闭时只隐藏（不占布局/不绘制/
// 不可聚焦/点击/不进入读屏树），再次打开沿用同一节点与局部状态并重播入场；
// PopupDestroyOnClose(true) 在退场完成后卸载、重开重建；PopupForceRender(true)
// 首帧构建隐藏内容。模态/焦点归还/遮罩层仍按每次打开独立管理：关闭后背景
// 恢复可达，焦点回到触发元素。
func Popup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.Popup: open signal must not be nil")
	}
	cfg := popupConfig{position: PopupBottom, showMask: true}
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
	initial := open.Peek()
	var phase *ui.Signal[popupPhase]
	if initial {
		phase = ui.NewSignal(popupShown)
	} else {
		phase = ui.NewSignal(popupHidden)
	}
	// alive 控制模态内容层与焦点归还层的存在（open 或退场进行中）；已显示过
	// （visited）且非 destroyOnClose 时内容层在 alive=false 后仍保活隐藏。
	alive := ui.NewSignal(initial)
	visited := ui.NewSignal(initial)
	life := &popupLifecycle{shownRound: initial}
	cancelQuiet := func() {
		if life.quietCancel != nil {
			life.quietCancel()
			life.quietCancel = nil
		}
	}
	ui.OnCleanup(func() {
		life.disposed = true
		life.showPending = false
		life.closePending = false
		cancelQuiet()
		if life.closeCancel != nil {
			life.closeCancel()
			life.closeCancel = nil
		}
	})

	// ticket 是焦点归还层的可编程聚焦锚点（不在 Tab 序、不进入读屏树）。
	// 该层在每次打开（含退场中重开的首拍）的同一处理里先于内容层打开，记住
	// 当时持有焦点的触发元素；关闭收尾时先把焦点放到 ticket，再关层，让层按
	// MyGo 模态层归还规则把焦点还给触发元素（退场中重开沿用第一次的触发元素）。
	// 不能用内容层自身归还：保活时内容层不再关闭，拿不到每次打开时的触发元素。
	var ticket ui.Element
	ui.Show(alive, func() {
		ui.Overlay(func() {
			ticket = ui.Box().Style(s.Width(0), s.Height(0)).TabStop(false).AccessHidden(true)
		})
	})

	hideNow := func() {
		cancelQuiet()
		life.quiet = 0
		life.exitQuiet = 0
		phase.Set(popupHidden)
		if ticket.Valid() {
			ticket.Focus()
		}
		alive.Set(false)
	}

	finish := func() {
		if life.disposed || open.Peek() || phase.Peek() != popupExiting {
			return
		}
		hideNow()
		life.exitQuiet = 0
		if cfg.afterClose == nil || !life.closePending {
			life.closePending = false
			return
		}
		life.closePending = false
		if life.closeCancel != nil {
			life.closeCancel()
			life.closeCancel = nil
		}
		// 退场弹簧已停、内容已隐藏/销毁、模态已解除、焦点已归还；下一处理拍
		// 再通知应用（此时可安全读上下文/改 open）。退场途中重开或组件卸载会
		// 取消这个 pending 回调。
		life.closeCancel = c.After(0, func() {
			life.closeCancel = nil
			if life.disposed || open.Peek() || alive.Peek() || phase.Peek() != popupHidden {
				return
			}
			if cfg.afterClose != nil {
				cfg.afterClose()
			}
		})
	}

	firstWatch := true
	ui.Watch(open.Get, func(on, _ bool) {
		if firstWatch {
			// ui.Watch 的首次 apply 是构建期初始值（prev 为零值），不是一次开合；
			// 初始 open=true 的 afterShow 因而不触发（上游同）。
			firstWatch = false
			return
		}
		if on {
			// 无动效退场目标帧已静止、正在等单次复核时重开：此时 Enter 与
			// Exiting 的出场样式同为屏外，切换回 Enter 可能没有任何可绘制
			// 变化，MyGo 会在帧首提前返回而不调用 AfterFrame，Enter→Shown
			// 就永远推进不了。直接回 Shown，让目标态变化触发绘制并走复核。
			exitingAtRest := phase.Peek() == popupExiting && life.exitQuiet > 0 &&
				(life.movingNow == nil || !life.movingNow())
			if life.closeCancel != nil {
				life.closeCancel()
				life.closeCancel = nil
			}
			cancelQuiet()
			life.closePending = false
			life.showPending = cfg.afterShow != nil
			life.quiet = 0
			life.exitQuiet = 0
			switch phase.Peek() {
			case popupHidden:
				life.shownRound = false
				// 先开焦点归还层（记住此刻的触发元素），再让内容层出现并取得
				// 模态焦点。
				visited.Set(true)
				alive.Set(true)
				phase.Set(popupEnter)
			case popupExiting:
				if exitingAtRest {
					phase.Set(popupShown)
				} else {
					// 退场途中重开：内容层与焦点归还层都还在，弹簧从当前位置回弹。
					phase.Set(popupEnter)
				}
			case popupEnter, popupShown:
				// 已显示/正在进入，沿用同一轮。
			}
			return
		}
		cancelQuiet()
		life.quiet = 0
		life.exitQuiet = 0
		life.showPending = false
		switch phase.Peek() {
		case popupHidden:
			life.closePending = false
			alive.Set(false)
		case popupEnter:
			if !life.shownRound {
				// 从未真正显示（内容行建出前又关闭）：不播退场、不调 afterClose。
				life.closePending = false
				hideNow()
				return
			}
			life.closePending = cfg.afterClose != nil
			life.exitQuiet = 0
			phase.Set(popupExiting)
		case popupShown:
			life.closePending = cfg.afterClose != nil
			life.exitQuiet = 0
			phase.Set(popupExiting)
		case popupExiting:
			if cfg.afterClose != nil {
				life.closePending = true
			}
		}
	})

	// ShouldRender：forceRender 始终渲染；alive（open/退场中）渲染；曾显示过
	// 且非 destroyOnClose 时保留；否则不渲染。与上游 utils/should-render.js 一致：
	// forceRender 优先于 destroyOnClose。
	shouldRender := func() bool {
		if cfg.forceRender || alive.Get() {
			return true
		}
		return !cfg.destroyOnClose && visited.Get()
	}

	ui.Show(shouldRender, func() {
		ui.Overlay(func() {
			stage := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
			// 关闭/从未打开时不占布局、不绘制、不接收输入、不进入读屏树；退场
			// 中不可交互、不可聚焦、不进读屏树（对齐旧 ghost 的 inert 语义，也让
			// Dialog 的 Esc OverlayShortcut 在退场中不重复触发）。
			stage.Hidden(func() bool { return phase.Get() == popupHidden })
			stage.AccessHidden(func() bool {
				p := phase.Get()
				return p == popupHidden || p == popupExiting
			})
			stage.IgnoreInput(func() bool { return phase.Get() == popupExiting })
			// 常驻内容层本身是模态层；隐藏时 MyGo 自动解除模态（syncModal），
			// 显示时重新取得焦点，关闭后背景/读屏/键盘完全恢复可达。
			stage.Modal()
			var movers []ui.Reader[bool]
			stage.Children(func() {
				if cfg.showMask {
					mask := Mask()
					mask.Style(
						ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
						// 显示阶段 opacity 1；出场样式（Enter/Exit/Hidden）为 0，
						// 由 maskSpring 在 Shown 与 0 之间淡入/淡出（对齐上游
						// useInnerVisible + maskSpring）。
						s.Opacity(func() float32 {
							if phase.Get() == popupShown {
								return 1
							}
							return 0
						}),
					)
					if cfg.closeOnMask || cfg.onMaskClick != nil {
						mask.OnClick(func() {
							if cfg.onMaskClick != nil {
								cfg.onMaskClick()
							}
							if !cfg.closeOnMask {
								return
							}
							if cfg.closeOnMaskFn != nil {
								cfg.closeOnMaskFn()
							}
							if cfg.onClose != nil {
								cfg.onClose()
							}
							open.Set(false)
						})
					}
					movers = append(movers, mask.Transitioning())
				}
				if cfg.position == PopupCenter {
					card := buildCenterPopup(cfg, content, tok, open, phase)
					movers = append(movers, card.Transitioning())
				} else {
					body := ui.Column().Style(
						s.Position(s.Absolute),
						s.Background(tok.Background),
						s.AlignSelf(s.Stretch),
					)
					enter := s.Transform{}
					switch cfg.position {
					case PopupBottom:
						body.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Width(s.Fill))
						enter = s.Transform{YPercent: 100}
					case PopupTop:
						body.Style(s.Left(0), s.Right(0), s.Top(0), s.Width(s.Fill))
						enter = s.Transform{YPercent: -100}
					case PopupLeft:
						body.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
						enter = s.Transform{XPercent: -100}
					case PopupRight:
						body.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
						enter = s.Transform{XPercent: 100}
					}
					body.Style(
						ui.Animate(&ui.Transition{Animation: popupSlideSpring, Pose: true}),
						// 出场样式（离屏）在 Enter/Exit/Hidden 时生效；Shown 时
						// 为终态。样式变化由 popupSlideSpring 驱动，与上游同一条
						// 弹簧；退场中重开时从当前位置回弹到终态。
						s.Pose(func() s.Transform {
							if phase.Get() == popupShown {
								return s.Transform{}
							}
							return enter
						}),
					)
					if cfg.topRadius > 0 {
						// s.Radius 四参数语义为 CSS border-radius：TL, TR, BR, BL
						//（MyGo style.Round）。底部弹层只圆顶部两角：(r, r, 0, 0)。
						// 此前 (r, 0, r, 0) 按 TL,TR,BR,BL 解释圆的是对角，顶部两角
						// 仍是直角。
						body.Style(s.Radius(cfg.topRadius, cfg.topRadius, 0, 0), s.Overflow(s.Clip))
					}
					// 内容先挂、关闭图标后挂：后画的兄弟在上层，否则满宽 header /
					// 按钮会盖住图标（既看不见也点不到）。
					body.Children(content)
					if cfg.showCloseIcon {
						spot := closeSpot{right: 8, top: 8}
						switch cfg.position {
						case PopupTop:
							spot = closeSpot{right: 8, bottom: 8}
						case PopupLeft:
							spot = closeSpot{right: 8, top: 8}
						case PopupRight:
							spot = closeSpot{left: 8, top: 8}
						}
						popupCloseIcon(body, tok, spot, open, cfg)
					}
					movers = append(movers, body.Transitioning())
				}
			})
			// movers 承载入场/退场弹簧（遮罩、弹层体或居中卡片），afterShow
			// 等它们全部由动到静，与 Tester.Animating() 的结束帧一致；退场弹簧
			// 停稳也是内容隐藏/销毁、解除模态与归还焦点的信号。
			moving := func() bool {
				for _, m := range movers {
					if m.Get() {
						return true
					}
				}
				return false
			}
			life.movingNow = moving
			callAfterShow := func() {
				if life.disposed || !open.Peek() || !life.showPending {
					return
				}
				cancelQuiet()
				life.quiet = 0
				life.showPending = false
				if cfg.afterShow != nil {
					cfg.afterShow()
				}
			}
			ui.Watch(moving, func(on, _ bool) {
				if life.disposed {
					return
				}
				if on {
					// 动画确实启动：此前目标帧看到的静止可能只是本帧的
					// Transitioning 检查尚未刷新（AfterFrame 钩子顺序），
					// 取消单次复核，照旧由本 Watch 的 false 分支收尾。
					cancelQuiet()
					life.quiet = 0
					life.exitQuiet = 0
					return
				}
				cancelQuiet()
				life.quiet = 0
				life.exitQuiet = 0
				if open.Peek() {
					if phase.Peek() == popupShown && life.showPending {
						callAfterShow()
					}
					return
				}
				if phase.Peek() == popupExiting {
					finish()
				}
			})
			// 无动效路径（ReduceMotion / 局部 DisableAnimations）不会触发
			// Transitioning 的 true→false，AfterFrame 之后也不会再自动有帧。
			// 因此目标帧一旦看到 moving()==false，只安排一次 After(0) 复核：
			// 它在该帧的 Transitioning 检查刷新后运行，不依赖新的布局/重绘，
			// 也不轮询；若动画其实已启动则由 moving Watch 接管并取消它。
			var checkSettled func()
			scheduleQuietCheck := func() {
				if life.quietCancel != nil {
					return
				}
				life.quietCancel = c.After(0, func() {
					life.quietCancel = nil
					if life.disposed {
						return
					}
					checkSettled()
				})
			}
			checkSettled = func() {
				if life.disposed {
					return
				}
				if open.Peek() && phase.Peek() == popupShown && life.showPending {
					if moving() {
						life.quiet = 0
						cancelQuiet()
						return
					}
					// 第一眼静止安排在下一处理拍复核；再次静止即视为停稳
					// （有动效时该帧内 Watch 会先取消复核并按原时序收尾）。
					if life.quiet >= 1 {
						life.quiet = 0
						cancelQuiet()
						callAfterShow()
						return
					}
					life.quiet = 1
					scheduleQuietCheck()
					return
				}
				if !open.Peek() && phase.Peek() == popupExiting {
					if moving() {
						life.exitQuiet = 0
						cancelQuiet()
						return
					}
					if life.exitQuiet >= 1 {
						life.exitQuiet = 0
						cancelQuiet()
						finish()
						return
					}
					life.exitQuiet = 1
					scheduleQuietCheck()
					return
				}
				cancelQuiet()
				life.quiet = 0
				life.exitQuiet = 0
			}
			ui.AfterFrame(func() {
				if life.disposed {
					return
				}
				switch phase.Peek() {
				case popupEnter:
					if open.Peek() {
						// 先以出场样式布局一帧，再切到终态让弹簧从起点起步；
						// 退场途中重开的弹簧会从当前位置直接回弹到终态。
						phase.Set(popupShown)
						life.shownRound = true
						life.quiet = 0
						life.exitQuiet = 0
						cancelQuiet()
					}
				case popupShown:
					if open.Peek() && life.showPending {
						checkSettled()
					}
				case popupExiting:
					if !open.Peek() {
						checkSettled()
					}
				}
			})
			if cfg.closeOnSwipe && (cfg.position == PopupBottom || cfg.position == PopupTop) {
				var (
					swipeStart ui.Point
					swipeAt    time.Time
					swipeOn    bool
				)
				stage.DragAxis(s.Vertical).OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						swipeStart = ev.Window
						swipeAt = c.Now()
						swipeOn = true
					case ui.PointerRelease, ui.PointerCancel:
						if !swipeOn {
							return
						}
						swipeOn = false
						if ev.Kind != ui.PointerRelease || !open.Peek() {
							return
						}
						if !popupSwipeCloses(cfg.position, ev.Window.Y-swipeStart.Y, c.Now().Sub(swipeAt)) {
							return
						}
						if cfg.onClose != nil {
							cfg.onClose()
						}
						open.Set(false)
					}
				})
			}
		})
	})
	return ui.Box()
}

const (
	popupSwipeDistanceDIP         = float32(50)
	popupSwipeMaxDuration         = 250 * time.Millisecond
	popupSwipeMinVelocityDIPPerMS = float32(0.5)
)

// popupSwipeCloses 判读一次纵向手势是否达到 antd-mobile Popup closeOnSwipe
// 的关闭阈值。dy 为窗口 DIP 位移，elapsed 为按压至松开的时长；elapsed 为零
// （同一时钟刻度的快速样本或 Tester 未推进时钟）按极短轻扫处理。方向由
// position 决定：bottom 只认向下（dy>0），top 只认向上（dy<0）。
func popupSwipeCloses(position PopupPosition, dy float32, elapsed time.Duration) bool {
	if position != PopupBottom && position != PopupTop {
		return false
	}
	if elapsed < 0 || elapsed >= popupSwipeMaxDuration {
		return false
	}
	if position == PopupBottom && dy <= 0 || position == PopupTop && dy >= 0 {
		return false
	}
	dist := absf(dy)
	if dist <= popupSwipeDistanceDIP {
		return false
	}
	if elapsed == 0 {
		return true
	}
	velocity := dist / (float32(elapsed) / float32(time.Millisecond))
	return velocity > popupSwipeMinVelocityDIPPerMS
}

// buildCenterPopup 渲染 CenterPopup：overlay 顶层的白色圆角卡片直接居中
// 挂载（min-width 280 / max-width 75vw / radius 8，scale 0.8→1 + opacity 0→1）。
// 关闭图标按 v5.43 center-popup.css 绝对定位在卡片右上（right/top 8px），
// 不占布局流、不把内容整体下压。MyGo 的 Overflow(Clip) 会把绝对定位子级
// 排除出命中测试，因此做成双层：外层负责圆角背景 + 动画 + 定位关闭图标，
// 内层只负责把内容裁进圆角——既不占位，关闭图标又可命中。
// phase 驱动卡片样式目标：Shown 时终态，Enter/Exit/Hidden 时为 0.8 / 透明
// （由 centerSpring 钳位曲线过渡到终态或退回出场样式）。
func buildCenterPopup(cfg popupConfig, content func(), tok *MobileToken, open *ui.Signal[bool], phase *ui.Signal[popupPhase]) ui.Element {
	card := ui.Column().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
		ui.Animate(&ui.Transition{Animation: centerSpring, Opacity: true, Pose: true}),
		s.Opacity(func() float32 {
			if phase.Get() == popupShown {
				return 1
			}
			return 0
		}),
		s.Pose(func() s.Transform {
			if phase.Get() == popupShown {
				return s.Transform{}
			}
			return s.Transform{Scale: 0.8}
		}),
	).PassThrough(true)
	card.Children(func() {
		surface := ui.Box().Style(
			s.Background(tok.Background),
			s.Radius(tok.RadiusM),
			s.MinWidth(dip280),
			s.MaxWidth(s.Percent(75)),
			s.Shrink(0),
			s.Position(s.Relative),
		)
		surface.Children(func() {
			inner := ui.Column().Style(
				s.Width(s.Fill),
				s.Radius(tok.RadiusM),
				s.Overflow(s.Clip),
			)
			inner.Children(content)
		})
		if cfg.showCloseIcon {
			// 26×26 命中区（18px 图标 + 4px padding），悬浮右上角，不占高度。
			popupCloseIcon(surface, tok, closeSpot{right: 8, top: 8}, open, cfg)
		}
	})
	return card
}

// closeSpot 关闭图标在弹出体内的方位（DIP 距角 8px，popup.css）。
type closeSpot struct {
	left, right, top, bottom float32
}

// popupCloseIcon 在弹出体内放一个绝对定位的关闭图标（18px Weak 色）。
func popupCloseIcon(body ui.Element, tok *MobileToken, spot closeSpot, open *ui.Signal[bool], cfg popupConfig) {
	attrs := []s.Attr{s.Position(s.Absolute), s.Padding(sp4)}
	switch {
	case spot.right > 0 && spot.top > 0:
		attrs = append(attrs, s.Right(spot.right), s.Top(spot.top))
	case spot.right > 0 && spot.bottom > 0:
		attrs = append(attrs, s.Right(spot.right), s.Bottom(spot.bottom))
	case spot.left > 0 && spot.top > 0:
		attrs = append(attrs, s.Left(spot.left), s.Top(spot.top))
	}
	body.Children(func() {
		icon := ui.ButtonBase().Style(attrs...)
		icon.Label(loc().Close)
		icon.Children(func() {
			closeIcon := cfg.closeIcon
			if _, ok := parseSVG(closeIcon); !ok {
				closeIcon = IconCloseOutline
			}
			Icon(closeIcon, IconColor(tok.Weak), IconSizeDIP(18))
		})
		icon.OnClick(func() {
			if open != nil {
				open.Set(false)
			}
			if cfg.onClose != nil {
				cfg.onClose()
			}
		})
	})
}

// sp4 popup.less close-icon padding: 4px（组件基准）。
const sp4 = float32(4)

// CenterPopup 居中弹出层（Popup 的 center 档独立入口，与 antd-mobile 的
// CenterPopup 对应）：
//
//	open := ui.NewSignal(false)
//	antmobile.CenterPopup(open, func() { /* 居中内容 */ })
func CenterPopup(open *ui.Signal[bool], content func(), opts ...PopupOption) ui.Element {
	if open == nil {
		panic("antmobile.CenterPopup: open signal must not be nil")
	}
	all := append([]PopupOption{PopupPositionOf(PopupCenter)}, opts...)
	return Popup(open, content, all...)
}

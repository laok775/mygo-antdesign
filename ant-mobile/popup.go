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
	position      PopupPosition
	closeOnMask   bool
	showCloseIcon bool
	closeIcon     string
	onClose       func()
	onMaskClick   func()
	afterShow     func()
	afterClose    func()
	topRadius     float32 // Picker / Cascader 弹层顶部 8px 圆角
	closeOnMaskFn func()
	closeOnSwipe  bool
	showMask      bool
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
// 退场 ghost/弹簧全部结束（For 行回收、alive=false）后的下一处理拍调用一次：
// 退场首帧与动画中间不调用。与退出动作发生时即触发的 PopupOnClose（用户交互
// 关闭回调）不同；外部 open.Set(false)、遮罩点击、关闭图标、Esc、确认/取消与
// 轻扫关闭最终都归一到 open=false，因而都会触发本回调。open 在内容行建出前
// 又关闭（从未真正显示）与初始 open=false 不调用；退场途中重新打开会取消这次
// pending 的 afterClose，组件卸载也会取消 pending 回调、不迟到也不 panic。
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

// popupLifecycle 是一个 Popup 实例的 afterShow / afterClose 生命周期状态。
// 字段只在窗口主线程上串行读写（构建、Watch apply、行 OnCleanup、AfterFrame
// 与 After(0) 处理器），不参与响应式绑定。
type popupLifecycle struct {
	showPending  bool // open 已 false→true，尚待入场停稳后调用 afterShow
	closePending bool // open 已 true→false 且内容行已建出，尚待退场收尾后调用 afterClose
	closeCancel  func()
	disposed     bool // Popup 组件卸载/owner 销毁后不再投递任何生命周期回调
}

// Popup 受控弹出层（开合由信号绑定）：
//
//	open := ui.NewSignal(false)
//	antmobile.Popup(open, func() { /* 内容 */ },
//	    antmobile.PopupPositionOf(antmobile.PopupBottom))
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
	life := &popupLifecycle{}
	ui.OnCleanup(func() {
		life.disposed = true
		life.showPending = false
		life.closePending = false
		if life.closeCancel != nil {
			life.closeCancel()
			life.closeCancel = nil
		}
	})

	// antd-mobile Popup 的 react-spring 退场要保留节点直到 onRest，而
	// MyGo 在层/子树刚建的同一帧会跳过 Enter（父节点尚未 laid）。分两拍：
	// alive 开 Overlay+Modal 层并让它先布局一帧；AfterFrame 后 shown 才在
	// 已布局的层内用单行 For 建带 Enter/Exit 的 mask/body。退场时先
	// shown=false，For 的 ghost 走完 spring 后 OnCleanup 再 alive=false
	// 关层并解除模态/归还焦点。首帧 open=true 时两信号同帧建出且不播 Enter。
	alive := ui.NewSignal(open.Get())
	shown := ui.NewSignal(open.Get())
	rows := ui.NewSignal(0)
	firstWatch := true
	ui.Watch(open.Get, func(on, _ bool) {
		if firstWatch {
			// ui.Watch 的首次 apply 是构建期初始值（prev 为零值），不是一次开合；
			// 初始 open=true 的 afterShow 因而不触发（上游同）。
			firstWatch = false
			return
		}
		if on {
			if life.closeCancel != nil {
				life.closeCancel()
				life.closeCancel = nil
			}
			life.closePending = false
			if cfg.afterShow != nil {
				life.showPending = true
			}
			alive.Set(true)
			return
		}
		life.showPending = false
		shown.Set(false)
		// 若内容行尚未真正建出就关了，没有 ghost 的 OnCleanup 可等。
		if rows.Peek() == 0 {
			alive.Set(false)
			life.closePending = false
			return
		}
		if cfg.afterClose != nil {
			life.closePending = true
		}
	})
	ui.Show(alive, func() {
		modalSet := false
		ui.Overlay(func() {
			// 真正的模态层：焦点移入并在弹层内循环，背景控件 / 读屏不可达，
			// 关闭后焦点回到触发元素；否则仅标 RoleDialog 的「伪模态」仍能用
			// Tab 走到遮罩后的页面。Popup 承载 Dialog / Modal / ActionSheet /
			// 各底部面板，一处修复覆盖全部。
			layer := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
			layer.Children(func() {
				ui.AfterFrame(func() {
					if open.Peek() && !shown.Peek() {
						shown.Set(true)
					}
				})
				ui.For(func() []bool {
					if shown.Get() {
						return []bool{true}
					}
					return nil
				}, func(v bool) bool { return v }, func(bool) {
					rows.Set(rows.Peek() + 1)
					ui.OnCleanup(func() {
						rows.Set(rows.Peek() - 1)
						if open.Peek() || rows.Peek() != 0 {
							return
						}
						alive.Set(false)
						if cfg.afterClose == nil || !life.closePending || life.disposed {
							return
						}
						life.closePending = false
						if life.closeCancel != nil {
							life.closeCancel()
							life.closeCancel = nil
						}
						// 退场 ghost/弹簧已随行回收结束、alive 已置 false；
						// 下一处理拍再通知应用（此时可安全读上下文/改 open）。
						// 退场途中重开或组件卸载会取消这个 pending 回调。
						life.closeCancel = c.After(0, func() {
							life.closeCancel = nil
							if life.disposed || open.Peek() || alive.Peek() || rows.Peek() != 0 {
								return
							}
							if cfg.afterClose != nil {
								cfg.afterClose()
							}
						})
					})
					// movers 是本行里真正承载入场/退场动效的元素（遮罩、弹层体
					// 或居中卡片）；afterShow 等它们全部由动到静，与
					// Tester.Animating() 的结束帧一致。
					var movers []ui.Reader[bool]
					if cfg.showMask {
						mask := Mask()
						mask.Style(
							// 对齐 antd-mobile popup.js:70-93 的 useInnerVisible 与
							// mask.js:46-56 的 maskSpring：打开时遮罩从 opacity 0 淡入
							// 到终态，关闭仍由 Exit 淡出到 0。Enter(Opacity 0) 的挂载
							// 帧 opacity 为 0、整体不可命中（Round170 曾因"打开首帧即
							// 点遮罩/关闭"的测试失败而没做）；推进一帧后即可命中，
							// 真实用户不会在首帧内点击，新增回归
							// uiux_popup_mask_enter_test.go 先等一帧再点，不退回无入场。
							ui.Animate(&ui.Transition{Animation: maskSpring, Opacity: true}),
							s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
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
						if cfg.afterShow != nil {
							movers = append(movers, mask.Transitioning())
						}
					}
					if cfg.position == PopupCenter {
						card := buildCenterPopup(cfg, content, tok, open)
						if cfg.afterShow != nil {
							movers = append(movers, card.Transitioning())
						}
					} else {
						body := ui.Column().Style(
							s.Position(s.Absolute),
							s.Background(tok.Background),
							s.AlignSelf(s.Stretch),
						)
						enter := s.Pose(s.Transform{})
						switch cfg.position {
						case PopupBottom:
							body.Style(s.Left(0), s.Right(0), s.Bottom(0), s.Width(s.Fill))
							enter = s.Pose(s.Transform{YPercent: 100})
						case PopupTop:
							body.Style(s.Left(0), s.Right(0), s.Top(0), s.Width(s.Fill))
							enter = s.Pose(s.Transform{YPercent: -100})
						case PopupLeft:
							body.Style(s.Left(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
							enter = s.Pose(s.Transform{XPercent: -100})
						case PopupRight:
							body.Style(s.Right(0), s.Top(0), s.Bottom(0), s.Height(s.Fill))
							enter = s.Pose(s.Transform{XPercent: 100})
						}
						body.Style(
							ui.Animate(&ui.Transition{Animation: popupSlideSpring, Pose: true}),
							s.Enter(enter), s.Exit(enter),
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
						if cfg.afterShow != nil {
							movers = append(movers, body.Transitioning())
						}
					}
					if cfg.afterShow != nil && len(movers) > 0 {
						// 真实动效停稳的精确信号：checkTransitioning 在本帧后置
						// 钩子里把行内元素的 flagMoving 变化写回这些信号，此时
						// Tester.Animating() 已为 false。
						ui.Watch(func() bool {
							for _, m := range movers {
								if m.Get() {
									return true
								}
							}
							return false
						}, func(moving, prev bool) {
							if !prev || moving || life.disposed || !open.Peek() || !life.showPending {
								return
							}
							life.showPending = false
							cfg.afterShow()
						})
						// 无动效路径（ReduceMotion/瞬时或首帧无法 Enter）：若连续
						// 两帧都没有任何动效，则视为已直接显示完成。正常动效时
						// 上一帧 checkTransitioning 已把 moving 置真，不会误触发。
						quiet := 0
						ui.AfterFrame(func() {
							if life.disposed || !open.Peek() || !life.showPending {
								quiet = 0
								return
							}
							for _, m := range movers {
								if m.Peek() {
									quiet = 0
									return
								}
							}
							quiet++
							if quiet < 2 {
								return
							}
							quiet = 0
							life.showPending = false
							cfg.afterShow()
						})
					}
					if !modalSet {
						modalSet = true
						layer.Modal()
						// Modal 在层打开后才设，MyGo 不再按层打开路径找首焦点；
						// 先把焦点放进 layer，Dialog/Modal 自己内容的 AutoFocus
						// 会在布局时再移到标题容器。
						layer.Focus()
					}
				})
			})
			if cfg.closeOnSwipe && (cfg.position == PopupBottom || cfg.position == PopupTop) {
				var (
					swipeStart ui.Point
					swipeAt    time.Time
					swipeOn    bool
				)
				layer.DragAxis(s.Vertical).OnPointer(func(ev ui.PointerEvent) {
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
func buildCenterPopup(cfg popupConfig, content func(), tok *MobileToken, open *ui.Signal[bool]) ui.Element {
	card := ui.Column().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent),
		ui.Animate(&ui.Transition{Animation: centerSpring, Opacity: true, Pose: true}),
		s.Enter(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
		s.Exit(s.Opacity(0), s.Pose(s.Transform{Scale: 0.8})),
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

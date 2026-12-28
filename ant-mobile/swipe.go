package antmobile

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mobile "github.com/egoist/mygo/ui/mobile"
)

// PageIndicator / Swiper / SwipeAction / PullToRefresh
// （antd-mobile v5.43.0 封装，docs/design/16 §6.4 / 6.6）。

// PageIndicatorOption 定制页码指示器。
type PageIndicatorOption func(*pageIndicatorConfig)

type pageIndicatorConfig struct {
	color      s.Color
	white      bool
	vertical   bool
	totalDIP   float32 // 空心圆直径
	currentDIP float32 // 实心圆直径
}

// PageIndicatorColor 覆盖圆点色（默认主色）。
func PageIndicatorColor(c s.Color) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.color = c }
}

// PageIndicatorWhite 白色圆点配色（对应 antd-mobile color="white"，默认
// false=primary）。true 且未另外传 PageIndicatorColor 时：激活点用
// tok.TextLightSolid、非激活点用其 Alpha(0.5)；同时传 PageIndicatorColor(c)
// 时自定义色优先（白色仅覆盖默认 primary）。不改尺寸、方向、读屏或页码信号。
func PageIndicatorWhite(b bool) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.white = b }
}

// PageIndicatorVertical 纵向页码指示器（对应 antd-mobile direction="vertical"，
// 默认 false=horizontal）。true 时圆点纵向排列，间距为 3 的纵向 gap；激活点
// 的 currentDIP 作用于高度（默认 3×13），未激活仍 totalDIP 见方（默认3×3）。
// 不改颜色、RoleStatus 朗读、当前页信号或其它选项。
func PageIndicatorVertical(b bool) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.vertical = b }
}

// PageIndicatorDIP 覆盖圆点直径（裸 DIP；默认普通 3 / 激活 13）。
func PageIndicatorDIP(total, current float32) PageIndicatorOption {
	return func(cfg *pageIndicatorConfig) { cfg.totalDIP, cfg.currentDIP = total, current }
}

// PageIndicator 受控页码指示器（当前页由信号绑定）：
//
//	page := ui.NewSignal(0)
//	antmobile.PageIndicator(page, 5)
func PageIndicator(page *ui.Signal[int], count int, opts ...PageIndicatorOption) ui.Element {
	if page == nil {
		panic("antmobile.PageIndicator: page signal must not be nil")
	}
	cfg := pageIndicatorConfig{totalDIP: 3, currentDIP: 13}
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
	activeColor := cfg.color
	inactiveColor := tok.Light
	if activeColor == (s.Color{}) {
		if cfg.white {
			activeColor = tok.TextLightSolid
			inactiveColor = activeColor.Alpha(0.5)
		} else {
			activeColor = tok.Primary
		}
	} else {
		inactiveColor = activeColor.Alpha(0.5)
	}
	const dotGap = float32(3)    // page-indicator.css --dot-spacing: 3px
	const dotRadius = float32(1) // --dot-border-radius: 1px
	attrs := []s.Attr{
		s.Gap(dotGap),
		s.Align(s.Center),
		s.AlignSelf(s.Start),
		s.Shrink(0),
	}
	if cfg.vertical {
		attrs = append(attrs, s.Direction(s.Vertical))
	}
	row := ui.Row().Style(attrs...).Role(ui.RoleStatus).Label(func() string {
		if count <= 0 {
			return ""
		}
		cur := clampInt(page.Get(), 0, count-1)
		return fmt.Sprintf(loc().PageIndicatorFormat, cur+1, count)
	})
	row.Children(func() {
		for i := 0; i < count; i++ {
			idx := i
			dot := ui.Box().Style(s.Shrink(0))
			dot.Style(s.Dynamic(func() s.Attr {
				if page.Get() == idx {
					width, height := cfg.currentDIP, cfg.totalDIP
					if cfg.vertical {
						width, height = cfg.totalDIP, cfg.currentDIP
					}
					return s.Of(
						s.Width(width), s.Height(height),
						s.Radius(dotRadius),
						s.Background(activeColor),
					)
				}
				return s.Of(
					s.Width(cfg.totalDIP), s.Height(cfg.totalDIP),
					s.Radius(dotRadius),
					s.Background(inactiveColor),
				)
			}))
		}
	})
	return row
}

// SwiperOption 定制轮播。
type SwiperOption func(*swiperConfig)

type swiperConfig struct {
	autoplay         bool
	autoplayInterval time.Duration
	loop             bool
	indicator        bool
	indicatorColor   s.Color
	indicatorWhite   bool
	heightDIP        float32
	onChange         func(index int)
}

// SwiperAutoplay 自动播放（向前；间隔默认3s，可用
// SwiperAutoplayInterval 调整；Reduce Motion 停止；手指按住/拖动 Swiper
// 期间暂停，松手或取消后重新完整等待一个 interval）。
func SwiperAutoplay(b bool) SwiperOption { return func(c *swiperConfig) { c.autoplay = b } }

// SwiperAutoplayInterval 自动播放间隔（对应 antd-mobile
// autoplayInterval，默认3s；非正值回退默认3s）。
func SwiperAutoplayInterval(d time.Duration) SwiperOption {
	return func(c *swiperConfig) { c.autoplayInterval = d }
}

// SwiperLoop 循环播放。
func SwiperLoop(b bool) SwiperOption { return func(c *swiperConfig) { c.loop = b } }

// SwiperIndicator 显示底部页码指示器（默认开）。
func SwiperIndicator(b bool) SwiperOption { return func(c *swiperConfig) { c.indicator = b } }

// SwiperIndicatorColor 指示器圆点自定义色（对应 antd-mobile Swiper
// indicatorProps.color 的自定义色；默认主题主色）。零色回落默认；非零色覆盖
// SwiperIndicatorWhite(true) 的白色预设，并同时作用激活点与同色 α0.5 的非激活点。
// 不改指示器位置/尺寸/页码、滑动、自动播放或 OnChange。
func SwiperIndicatorColor(c s.Color) SwiperOption {
	return func(cfg *swiperConfig) { cfg.indicatorColor = c }
}

// SwiperIndicatorWhite 指示器白色圆点（对应 antd-mobile Swiper
// indicatorProps.color='white'，默认 false）。true 时激活点为 TextLightSolid、
// 非激活点为同色 α0.5；SwiperIndicatorColor 非零时自定义色优先。仅在
// SwiperIndicator(true) 且页数大于 1 时可见；不改其它行为。
func SwiperIndicatorWhite(b bool) SwiperOption {
	return func(cfg *swiperConfig) { cfg.indicatorWhite = b }
}

// SwiperHeightDIP 轮播高度（裸 DIP；默认 160）。
func SwiperHeightDIP(dip float32) SwiperOption { return func(c *swiperConfig) { c.heightDIP = dip } }

// SwiperOnChange 翻页回调。
func SwiperOnChange(fn func(index int)) SwiperOption {
	return func(c *swiperConfig) { c.onChange = fn }
}

// swiperHeight 默认轮播高度（组件基准）。
const swiperHeight = float32(160)

// swiperAutoplayInterval 自动播放间隔（antd-mobile 默认 3000ms）。
const swiperAutoplayInterval = 3 * time.Second

// Swiper 受控轮播（当前页由信号绑定；页面构建闭包按索引取内容；手指横滑
// 翻页由 mobile.PageView 承担，PageIndicator 悬浮在底部）：
//
//	page := ui.NewSignal(0)
//	antmobile.Swiper(page, 3, func(i int) { /* 第 i 页内容 */ },
//	    antmobile.SwiperAutoplay(true))
func Swiper(page *ui.Signal[int], count int, build func(i int), opts ...SwiperOption) ui.Element {
	if page == nil {
		panic("antmobile.Swiper: page signal must not be nil")
	}
	cfg := swiperConfig{indicator: true, heightDIP: swiperHeight, autoplayInterval: swiperAutoplayInterval}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.autoplayInterval <= 0 {
		cfg.autoplayInterval = swiperAutoplayInterval
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sp := tok.Spacing

	root := ui.Column().Style(
		s.Height(cfg.heightDIP),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Box),
		s.Position(s.Relative),
	)
	root.Children(func() {
		mobile.PageView(page, count, build).Style(s.Grow(1), s.Shrink(1), s.AlignSelf(s.Stretch))
		if cfg.indicator && count > 1 {
			ui.Row().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(sp*2),
				s.Justify(s.Center),
			).Children(func() {
				PageIndicator(page, count, PageIndicatorColor(cfg.indicatorColor), PageIndicatorWhite(cfg.indicatorWhite))
			})
		}
	})
	if cfg.onChange != nil && count > 0 {
		first := true
		ui.Watch(page.Get, func(v, prev int) {
			if first {
				first = false
				return
			}
			if v != prev {
				cfg.onChange(v)
			}
		})
	}
	if cfg.autoplay && count > 1 {
		var cancel func()
		var pressing, cleaned bool
		// 对应 swiper.js:132-160,231-247：dragging 为真时 effect 清掉 autoplay
		// timeout，dragging 回 false 后重新排完整 autoplayInterval；拖动期间不
		// 自动翻页。MyGo 的 mobile.PageView 把 dragging 在 PointerPress 置真、
		// 松手置假（ui/mobile/mobile.go:142,164），而 ObserveInput 只能看到按下
		// /松开（看不到 PointerMove 与 intentional），所以这里与本地 PageView
		// 的 dragging 同相：按下即停表，松手（含 PointerCancel）后整段重排。
		// 与上游的差别：上游 tap/按住不动不进入 dragging、不重置计时；本地轻触
		// 也重置为完整 interval（更保守，宁可不打断拖动）。
		var schedule func()
		stop := func() {
			if cancel != nil {
				cancel()
				cancel = nil
			}
		}
		canRun := func() bool {
			return !ui.Untrack(c.Preferences).ReduceMotion
		}
		schedule = func() {
			if cleaned || pressing || !canRun() {
				return
			}
			stop()
			cancel = c.After(cfg.autoplayInterval, func() {
				cancel = nil
				if cleaned || pressing || !canRun() {
					return // 减弱动态：不自动翻页
				}
				cur := page.Peek()
				next := cur + 1
				if cfg.loop {
					next = ((next % count) + count) % count
				} else if next < 0 || next >= count {
					// 上游 swipeTo 在非 loop 边界 clamped 到当前索引；但
					// runTimeSwiper 仍无条件续排，手动换页后自动播放继续。
					next = cur
				}
				if next != cur {
					page.Set(next)
				}
				schedule()
			})
		}
		ui.OnCleanup(func() {
			cleaned = true
			stop()
		})
		endPress := func() {
			if !pressing {
				return
			}
			pressing = false
			if canRun() {
				schedule() // 从松手/取消起重新完整等待一个 interval
			} else {
				stop()
			}
		}
		if canRun() {
			schedule()
		}
		// root 上观察（capture 阶段，不消费输入）：按下即取消待触发 timer，
		// 松开/取消结束按压态；不拦截 PageView 的拖动与页面点击。
		root.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				if ev.Button != 0 {
					return
				}
				pressing = true
				stop()
			case ui.InputPointerUp:
				endPress()
			}
		})
		// ObserveInput 看不到落在控件外/子树外的松开：拖动换页时 PageView 会在
		// 松手回调里写 page，在这里补结束按压态；未换页时靠下一次按到控件外
		// （OnPressOutside）补结束，避免 autoplay 永久停在暂停态。
		ui.Watch(page.Get, func(v, prev int) {
			if pressing && v != prev {
				endPress()
			}
		})
		root.OnPressOutside(endPress)
		// Reduce Motion 切换时立即停表；关闭后若非按压中则恢复完整 interval。
		ui.Watch(func() bool { return c.Preferences().ReduceMotion }, func(on, prev bool) {
			if on == prev {
				return
			}
			if on {
				stop()
				return
			}
			if !pressing {
				schedule()
			}
		})
	}
	return root
}

// SwipeActionAction 描述滑动操作按钮。
type SwipeActionAction struct {
	// Text 按钮文字。
	Text string
	// Icon 按钮图标（包内 SVG 常量，可选；有图标时图标在文案上方）。
	Icon string
	// Background 按钮底色（零值 = antd-mobile 默认 light，即主题 Light 色）。
	Background s.Color
	// OnTap 点击回调。
	OnTap func()
}

// SwipeActionOption 定制滑动行。
type SwipeActionOption func(*swipeActionConfig)

type swipeActionConfig struct {
	right               []SwipeActionAction
	left                []SwipeActionAction
	onClose             func()
	closeOnTouchOutside bool
	closeOnAction       bool
	onActionsReveal     func(left bool)
}

// SwipeActionRight 左侧滑露出的按钮组（antd-mobile rightActions 语义）。
func SwipeActionRight(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.right = actions }
}

// SwipeActionLeft 右侧滑露出的按钮组（antd-mobile leftActions 语义）。
func SwipeActionLeft(actions ...SwipeActionAction) SwipeActionOption {
	return func(c *swipeActionConfig) { c.left = actions }
}

// SwipeActionOnClose 收起回调（关闭 CloseOnAction 时动作点击不收起也不触发；
// 点内容/点行外仍触发）。
func SwipeActionOnClose(fn func()) SwipeActionOption {
	return func(c *swipeActionConfig) { c.onClose = fn }
}

// SwipeActionCloseOnTouchOutside 展开后点击行外区域是否自动收起（默认开，
// 对齐 antd-mobile closeOnTouchOutside 默认 true）；收起时触发 OnClose。
func SwipeActionCloseOnTouchOutside(b bool) SwipeActionOption {
	return func(c *swipeActionConfig) { c.closeOnTouchOutside = b }
}

// SwipeActionCloseOnAction 点击动作按钮后是否自动收起（对应 antd-mobile
// closeOnAction，默认 true）。false 时动作按钮仍触发 OnTap，但保持展开、不
// 调用 SwipeActionOnClose；点内容/行外/点内容遮罩的既有收起路径不受影响。
func SwipeActionCloseOnAction(b bool) SwipeActionOption {
	return func(c *swipeActionConfig) { c.closeOnAction = b }
}

// SwipeActionOnActionsReveal 拖拽松手吸附到动作位置时的回调（对应 antd-mobile
// onActionsReveal；本地只传方向 bool，不带事件对象）。left=true 表示左侧动作
// （SwipeActionLeft，向右滑露出），false 表示右侧动作（SwipeActionRight，向左
// 滑露出）；再次吸附到同一侧也会回调；未越过阈值收拢、取消手势或 OnClose
// 不会回调，不改吸附/动画/OnClose 行为。
func SwipeActionOnActionsReveal(fn func(left bool)) SwipeActionOption {
	return func(c *swipeActionConfig) { c.onActionsReveal = fn }
}

// SwipeAction 滑动操作行（复用 mobile.SwipeRow：手指横滑露出按钮、松手
// 回弹吸附；点击内容区收起）：
//
//	antmobile.SwipeAction(func() { antmobile.List([]antmobile.ListItem{{Title: "左滑我"}}) },
//	    antmobile.SwipeActionRight(antmobile.SwipeActionAction{Text: "删除", OnTap: func() {}}))
func SwipeAction(content func(), opts ...SwipeActionOption) ui.Element {
	cfg := swipeActionConfig{closeOnTouchOutside: true, closeOnAction: true}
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

	// antd-mobile swipe-action.css：spring tension 200 / friction 30。
	anim := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Mass: 1, Stiffness: 200, Damping: 30}})
	// settled 表示操作区停在展开位（用于盖上点击层：展开时点内容先收起并
	// 拦截内容自身的点击，对应 antd-mobile content onClickCapture）。
	settled := ui.NewSignal(false)
	var leftRow, rightRow ui.Element
	var dragging bool
	var startWinX, startX float32
	// closeSwipe 统一收起路径：动作按钮 / 点击内容 / 点击行外都触发 OnClose
	// （antd-mobile 的 close() 内统一调用 props.onClose）。
	closeSwipe := func() {
		anim.Set(0)
		settled.Set(false)
		if cfg.onClose != nil {
			cfg.onClose()
		}
	}

	rowWidth := func(el ui.Element) float32 {
		b := el.Bounds()
		if b.W < 0 {
			return 0
		}
		return b.W
	}
	nearest := func(p float32, bounds []float32) float32 {
		best := bounds[0]
		bestD := absf(p - best)
		for _, b := range bounds[1:] {
			if d := absf(p - b); d < bestD {
				best, bestD = b, d
			}
		}
		return best
	}
	onPtr := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging = true
			startWinX = ev.Window.X
			startX = anim.Peek()
		case ui.PointerMove:
			if !dragging {
				return
			}
			leftW := rowWidth(leftRow)
			rightW := rowWidth(rightRow)
			x := startX + ev.Window.X - startWinX
			if x > leftW {
				x = leftW
			}
			if x < -rightW {
				x = -rightW
			}
			anim.Jump(x)
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			if ev.Kind != ui.PointerRelease {
				anim.Set(0)
				settled.Set(false)
				return
			}
			leftW := rowWidth(leftRow)
			rightW := rowWidth(rightRow)
			x := anim.Peek()
			target := nearest(x, []float32{-rightW, 0, leftW})
			anim.Set(target)
			settled.Set(target != 0)
			if target != 0 && cfg.onActionsReveal != nil {
				cfg.onActionsReveal(target > 0)
			}
		}
	}

	root := ui.Box().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Background(tok.Background),
	)
	root.DragAxis(s.Horizontal).OnPointer(onPtr)
	root.Children(func() {
		track := ui.Box().Style(
			s.Width(s.Fill),
			s.Position(s.Relative),
			ui.LivePose(ui.AnimatedPose{X: anim}),
		)
		track.Children(func() {
			renderActions := func(actions []SwipeActionAction, rightSide bool) ui.Element {
				row := ui.Row().Style(
					s.Position(s.Absolute),
					s.Top(0), s.Bottom(0),
					s.Align(s.Stretch),
					s.Shrink(0),
				)
				if rightSide {
					row.Style(s.Left(s.Percent(100)))
				} else {
					row.Style(s.Right(s.Percent(100)))
				}
				row.Children(func() {
					for i := range actions {
						a := &actions[i]
						bg := a.Background
						if bg == (s.Color{}) {
							// antd-mobile swipe-action 默认 action color = 'light'。
							bg = tok.Light
						}
						btn := ui.ButtonBase().Style(
							s.Padding(0, dip20),
							s.Radius(0),
							s.BorderWidth(0),
							s.Background(bg),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Shrink(0),
							s.AlignSelf(s.Stretch),
							s.Pressed(s.Background(darken(bg, 0.08))),
						)
						btn.Children(func() {
							if a.Icon != "" {
								Icon(a.Icon, IconColor(tok.TextLightSolid), IconSizeDIP(tok.FontSize7))
							}
							ui.Text(a.Text).Style(
								s.TextColor(tok.TextLightSolid),
								s.FontSize(tok.FontSize9),
								s.LineHeight(1.4),
								s.SingleLine(true),
							)
						})
						if a.OnTap != nil || (cfg.closeOnAction && cfg.onClose != nil) {
							btn.OnClick(func() {
								if cfg.closeOnAction {
									closeSwipe()
								}
								if a.OnTap != nil {
									a.OnTap()
								}
							})
						}
					}
				})
				return row
			}
			// 左 / 右动作行（绝对定位在内容外两侧，随 track 位移露出）。
			if len(cfg.left) > 0 {
				leftRow = renderActions(cfg.left, false)
			}
			if len(cfg.right) > 0 {
				rightRow = renderActions(cfg.right, true)
			}
			// 内容层。
			body := ui.Box().Style(s.Width(s.Fill), s.Position(s.Relative), s.Background(tok.Background))
			body.Children(func() {
				content()
				// 展开后内容上方盖一层透明点击层：点击内容只收起，不透传给内容按钮。
				ui.Dynamic(func() {
					if !settled.Get() {
						return
					}
					blocker := ui.Box().Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
						s.Background(s.Transparent),
					).Role(ui.RoleButton)
					blocker.OnClick(func() {
						closeSwipe()
					})
				})
			})
		})
	})
	if cfg.closeOnTouchOutside {
		root.OnPressOutside(func() {
			if settled.Peek() {
				closeSwipe()
			}
		})
	}
	return root
}

// PullToRefreshOption 定制下拉刷新。
type PullToRefreshOption func(*ptrConfig)

type ptrConfig struct {
	onRefresh      func()
	completeDelay  time.Duration
	refreshingText string
	completeText   string
}

// pullRefreshDefaultCompleteDelay 刷新完成后保留完成态的默认时长
// （antd-mobile PullToRefresh defaultProps completeDelay:500）。
const pullRefreshDefaultCompleteDelay = 500 * time.Millisecond

// PullToRefreshOnRefresh 下拉触发刷新回调（完成后由应用置 refreshing=false）。
func PullToRefreshOnRefresh(fn func()) PullToRefreshOption {
	return func(c *ptrConfig) { c.onRefresh = fn }
}

// PullToRefreshCompleteDelay 刷新完成（refreshing true→false）后保留
// 「刷新成功」完成态的时长（antd-mobile completeDelay，默认500ms；
// <=0 立即收起）。完成后到时才让 MyGo 指示器开始回弹收起。
func PullToRefreshCompleteDelay(d time.Duration) PullToRefreshOption {
	return func(c *ptrConfig) { c.completeDelay = d }
}

// PullToRefreshRefreshingText 刷新中显示文案（antd-mobile
// refreshingText；空使用 Locale.PullLoading）。
func PullToRefreshRefreshingText(text string) PullToRefreshOption {
	return func(c *ptrConfig) { c.refreshingText = text }
}

// PullToRefreshCompleteText 刷新完成态显示文案（antd-mobile
// completeText；空使用 Locale.PullDone）。
func PullToRefreshCompleteText(text string) PullToRefreshOption {
	return func(c *ptrConfig) { c.completeText = text }
}

// PullToRefresh 受控下拉刷新容器（refreshing 信号驱动状态文案）：
//
//	refreshing := ui.NewSignal(false)
//	antmobile.PullToRefresh(refreshing, func() { /* 内容 */ },
//	    antmobile.PullToRefreshOnRefresh(func() { refreshing.Set(true); /* 拉数据 */ }))
func PullToRefresh(refreshing *ui.Signal[bool], content func(), opts ...PullToRefreshOption) ui.Element {
	if refreshing == nil {
		panic("antmobile.PullToRefresh: refreshing signal must not be nil")
	}
	cfg := ptrConfig{completeDelay: pullRefreshDefaultCompleteDelay}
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
	// MyGo 的原生 PullToRefresh 只认识一个refreshing布尔：它在拉到阈值时
	// 置true再回调，false就立刻回弹。antd-mobile则是在 onRefresh Promise
	// resolve后先进入complete、显示completeText并等待completeDelay再reset
	// （pull-to-refresh.js:67-84）。这里用内部shown驱动原生手势/回弹，用
	// external refreshing的true→false启动完成态，delay到后才让shown回落。
	shown := ui.NewSignal(refreshing.Peek())
	completed := ui.NewSignal(false)
	var completeCancel func()
	stopComplete := func() {
		if completeCancel != nil {
			completeCancel()
			completeCancel = nil
		}
	}
	ui.OnCleanup(stopComplete)
	beginComplete := func() {
		if !shown.Peek() || completed.Peek() {
			return
		}
		if cfg.completeDelay <= 0 {
			completed.Set(false)
			shown.Set(false)
			return
		}
		completed.Set(true)
		completeCancel = c.After(cfg.completeDelay, func() {
			completeCancel = nil
			completed.Set(false)
			shown.Set(false)
		})
	}
	ui.Watch(refreshing.Get, func(on, was bool) {
		if on {
			stopComplete()
			completed.Set(false)
			shown.Set(true)
			return
		}
		if was && shown.Peek() {
			beginComplete()
		}
	})
	// antd-mobile PullToRefresh：可滚动内容顶部下拉超过阈值（60px）后刷新；
	// 刷新中 head 高 40px（文案「加载中...」）。手势 / 回弹由 MyGo
	// ScrollView.PullToRefresh 提供（touchPull 阈值同为 60）。
	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Grow(1), s.Shrink(1),
		s.Position(s.Relative),
		s.Background(tok.Background),
	)
	root.Children(func() {
		scroll := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Grow(1), s.Shrink(1),
			s.AlignSelf(s.Stretch),
		).PullToRefresh(shown, func() {
			// 保留旧行为：原生拉到阈值时外部refreshing先被置true，再跑回调；
			// 回调同步完成（立刻Set(false)）时直接进入完成态。
			if !refreshing.Peek() {
				refreshing.Set(true)
			}
			if cfg.onRefresh != nil {
				cfg.onRefresh()
			}
			if !refreshing.Peek() {
				beginComplete()
			}
		})
		scroll.Children(content)
		// 下拉松手触发刷新期间显示状态文案（antd-mobile head 文案）。
		ui.Dynamic(func() {
			if !shown.Get() {
				return
			}
			label := cfg.refreshingText
			if label == "" {
				label = loc().PullLoading
			}
			if completed.Get() {
				label = cfg.completeText
				if label == "" {
					label = loc().PullDone
				}
			}
			row := ui.Row().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0),
				s.Height(dip60),
				s.Align(s.Center), s.Justify(s.Center),
				s.PaddingTop(dip24),
			).PassThrough(true)
			row.Children(func() {
				ui.Text(label).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
					s.SingleLine(true),
				)
			})
		})
	})
	return root
}

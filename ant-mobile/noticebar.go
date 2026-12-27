package antmobile

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NoticeBar（antd-mobile v5.43.0 NoticeBar，docs/design/16 §6.7）。
//
// 视觉规格（notice-bar.css）：默认 Weak 底 / Weak 上下边 / 白字；高 40px、
// 盒模型 border-box、左右 12px；左侧 18px 图标（SoundOutline）右间距 8px；
// 内容区 flex:1 裁切单行 15px；右侧关闭按钮 24×24、margin-right -3px、
// 18px 图标。NoticeBarColor 覆盖时按自定义主题色淡化底 / 描边 + 该色字与
// 图标。wrap 模式（NoticeBarScroll 以外的多行形态）按 8px 上下内边距 /
// 22px 行高。点击关闭按钮隐藏整条并触发回调。

const (
	marqueeDefaultDelay    = 2 * time.Second
	marqueeDefaultSpeedDIP = float32(50) // antd-mobile speed 默认50px/s
)

// marqueeDuration 对齐 notice-bar.js:55 的
// `transitionDuration = Math.round(distance / speed) + 's'`：每段时长按
// 当前 speedDIP（px/s）四舍五入到整秒。首轮 distance=文本宽，后续为
// 容器宽+文本宽（:46-56）。极小 distance/极快 speed 取整为0时用1s，
// 避免本地 c.After(0) 循环空转（CSS 0s transition 也不触发 transitionend）。
func marqueeDuration(distancePx, speedDIP float64) time.Duration {
	secs := math.Round(distancePx / speedDIP)
	if secs < 1 {
		secs = 1
	}
	return time.Duration(secs) * time.Second
}

// NoticeBarOption 定制公告栏。
type NoticeBarOption func(*noticeBarConfig)

type noticeBarConfig struct {
	icon        string
	color       s.Color
	closable    bool
	closeIcon   string
	extra       string
	onClick     func()
	onClose     func()
	scroll      bool
	wrap        bool
	shape       ShapeKind
	bordered    bool
	borderedSet bool
	delay       time.Duration
	speedDIP    float32
}

// NoticeBarIcon 覆盖左侧图标（默认 SoundOutline）。
func NoticeBarIcon(svg string) NoticeBarOption { return func(c *noticeBarConfig) { c.icon = svg } }

// NoticeBarCloseIcon 自定义右侧关闭图标（SVG 源码常量，对应 antd-mobile
// closeIcon，但本地只收 SVG 字符串）。空串回落默认 IconCloseOutline；
// 图标仍继承关闭按钮的主题前景色与 tok.FontSize10 尺寸，不改变
// Closable/OnClose/OnClick、隐藏整条或跑马灯停止逻辑。
func NoticeBarCloseIcon(svg string) NoticeBarOption {
	return func(c *noticeBarConfig) { c.closeIcon = svg }
}

// NoticeBarColor 覆盖主题色（自定义背景淡化 + 文字/图标色）。
func NoticeBarColor(c s.Color) NoticeBarOption { return func(cfg *noticeBarConfig) { cfg.color = c } }

// NoticeBarClosable 显示右侧关闭按钮。
func NoticeBarClosable(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.closable = b } }

// NoticeBarExtra 右侧附加文案（对应 antd-mobile extra，显示在关闭按钮左侧；
// 本地只收字符串）。非空时即使未开启 Closable 也会创建右区；空串不显示。
// 沿用当前公告栏前景色与 tok.FontSize7 字号、单行不收缩；不附加独立点击
// 回调（点击该文案仍触发整条 OnClick），不改变关闭/隐藏/跑马灯行为。
func NoticeBarExtra(text string) NoticeBarOption { return func(c *noticeBarConfig) { c.extra = text } }

// NoticeBarOnClick 点击回调（整条公告栏）。
func NoticeBarOnClick(fn func()) NoticeBarOption { return func(c *noticeBarConfig) { c.onClick = fn } }

// NoticeBarOnClose 点击关闭按钮回调（隐藏整条并触发；未设置时回退到 OnClick）。
func NoticeBarOnClose(fn func()) NoticeBarOption { return func(c *noticeBarConfig) { c.onClose = fn } }

// NoticeBarScroll 内容超宽时跑马灯滚动（antd-mobile 默认即超宽滚动：延迟 2s、
// 速度 50px/s 循环；传 false 关闭，退化为单行裁切）。
func NoticeBarScroll(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.scroll = b } }

// NoticeBarDelay 设置首轮滚动前的等待时长（antd-mobile delay，默认2s；
// <=0 表示立即开始；Resize 同时遵守这个 delay 锁，见 notice-bar.js）。
func NoticeBarDelay(d time.Duration) NoticeBarOption {
	return func(c *noticeBarConfig) { c.delay = d }
}

// NoticeBarSpeedDIP 设置跑马灯速度（裸 DIP/秒；antd-mobile speed，默认
// 50）。每段时长仍按上游 Math.round(distance/speed) 取整到整秒；非正或
// 非有限值回退默认50。
func NoticeBarSpeedDIP(speed float32) NoticeBarOption {
	return func(c *noticeBarConfig) { c.speedDIP = speed }
}

// NoticeBarWrap 多行换行显示（antd-mobile wrap）。
func NoticeBarWrap(b bool) NoticeBarOption { return func(c *noticeBarConfig) { c.wrap = b } }

// NoticeBarShape 公告栏形状（antd-mobile shape）：ShapeNeutral 为4px圆角，
// ShapeRounded 为两端1000px胶囊，ShapeRectangular/ShapeDefault/零值/未知值
// 保持直角矩形。只改公告栏圆角，不改颜色/边框/高度/内容布局。
func NoticeBarShape(k ShapeKind) NoticeBarOption { return func(c *noticeBarConfig) { c.shape = k } }

// NoticeBarBordered 边框可见范围（antd-mobile bordered）：零值默认 'block'
// 只保留上下边框；true 四边都显示；false 去掉上下边框（左右仍无边框）。
// 使用既有公告栏边框色/1px宽度，不改圆角/背景/布局。
func NoticeBarBordered(b bool) NoticeBarOption {
	return func(c *noticeBarConfig) { c.bordered, c.borderedSet = b, true }
}

// NoticeBar 公告栏：
//
//	antmobile.NoticeBar("活动倒计时 3 天")
func NoticeBar(content string, opts ...NoticeBarOption) ui.Element {
	cfg := noticeBarConfig{
		icon: IconSoundOutline, scroll: true,
		delay: marqueeDefaultDelay, speedDIP: marqueeDefaultSpeedDIP,
	}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.delay < 0 {
		cfg.delay = 0
	}
	if !(cfg.speedDIP > 0) || math.IsInf(float64(cfg.speedDIP), 0) {
		cfg.speedDIP = marqueeDefaultSpeedDIP
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	bg, border, fg := tok.Weak, tok.Weak, tok.TextLightSolid
	if cfg.color != (s.Color{}) {
		// 自定义色：淡化底（12%）+ 20% 描边 + 原色文字/图标。
		bg = cfg.color.Alpha(0.12)
		border = cfg.color.Alpha(0.2)
		fg = cfg.color
	}

	visible := ui.NewSignal(true) // true = 显示（此前误名 hidden，语义相反）
	root := ui.Box().Style(s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Show(visible, func() {
			var stopMarquee func()
			// 清理挂在可见分支本身：关闭/隐藏会 dispose 这个 owner，跑马灯
			// 定时器随之停止；外层组件的 cleanup 在整条公告销毁前不会跑。
			ui.OnCleanup(func() {
				if stopMarquee != nil {
					stopMarquee()
				}
			})
			borderWidth := s.BorderWidth(1, 0, 1, 0)
			if cfg.borderedSet {
				if cfg.bordered {
					borderWidth = s.BorderWidth(1)
				} else {
					borderWidth = s.BorderWidth(0)
				}
			}
			bar := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Padding(0, dip12),
				s.Background(bg),
				borderWidth,
				s.BorderColor(border),
			)
			switch cfg.shape {
			case ShapeNeutral:
				bar.Style(s.Radius(dip4))
			case ShapeRounded:
				bar.Style(s.Radius(1000))
			}
			if cfg.wrap {
				bar.Style(s.Height(s.Auto), s.Padding(dip8, dip12), s.Align(s.Start))
			} else {
				bar.Style(s.Height(dip40))
			}
			bar.Children(func() {
				left := ui.Row().Style(s.Shrink(0), s.PaddingEnd(dip8))
				left.Children(func() {
					Icon(cfg.icon, IconColor(fg), IconSizeDIP(18))
				})
				if cfg.scroll && !cfg.wrap {
					// 跑马灯：内容超宽时按 antd-mobile 节奏滚动（延迟 2s、线速
					// 50px/s，首轮从 0 滚出左缘，之后从容器右缘滚入并循环）。
					font := tok.FontSize7
					slide := ui.NewAnimated(0, ui.Animation{Duration: time.Second, Ease: ui.Linear})
					var txt ui.Element
					box := ui.Row().Style(
						s.Grow(1), s.Shrink(1),
						s.MinWidth(0),
						s.AlignSelf(s.Stretch),
						s.Align(s.Center),
						s.Overflow(s.Clip),
					)
					box.Children(func() {
						txt = ui.Text(content).Style(
							s.TextColor(fg),
							s.FontSize(font),
							s.SingleLine(true),
							s.Grow(0), s.Shrink(0),
							ui.LivePose(ui.AnimatedPose{X: slide}),
						)
					})
					// 对齐 notice-bar.js:32-70 的状态：delayLock 在首个2s定时器
					// 后才解锁；start() 先判断当前 container>=text（此时取消动画、
					// 清 transform 并停），再在 animating 时早退；自然一轮结束
					// (transitionend) 后再用当时的尺寸重算下一轮。Resize/Mutation
					// 都会调用 start()，所以 Effect 跟随 txt/box 尺寸重跑。
					var timer func()
					var delayDone, running, hasTransform bool
					stopMarquee = func() {
						if timer != nil {
							timer()
							timer = nil
						}
						slide.Jump(0)
					}
					var start func()
					start = func() {
						tw := txt.Size().Get().Width
						bw := box.Size().Get().Width
						if tw <= 0 || bw <= 0 || !delayDone {
							return
						}
						if tw <= bw {
							// 上游 :39-43 在 animating 判断之前：内容已可完整
							// 显示时立即停、清 transition 与 transform。
							running, hasTransform = false, false
							if timer != nil {
								timer()
								timer = nil
							}
							slide.Jump(0)
							return
						}
						if running || ui.Untrack(c.Preferences).ReduceMotion {
							return
						}
						initial := !hasTransform
						var dist float64
						if initial {
							slide.Jump(0)
							dist = float64(tw)
						} else {
							// 后续轮先从当前容器右缘瞬移，再滚出左缘。
							slide.Jump(bw)
							dist = float64(bw) + float64(tw)
						}
						dur := marqueeDuration(dist, float64(cfg.speedDIP))
						hasTransform, running = true, true
						slide.Animate(-tw, ui.Animation{Duration: dur, Ease: ui.Linear})
						timer = c.After(dur, func() {
							timer = nil
							running = false // onTransitionEnd 后再 start()
							start()
						})
					}
					timer = c.After(cfg.delay, func() {
						timer = nil
						delayDone = true
						start()
					})
					ui.Effect(func() { start() })
				} else {
					contentBox := ui.Row().Style(
						s.Grow(1), s.Shrink(1),
						s.MinWidth(0),
						s.Overflow(s.Clip),
						s.Align(s.Center),
					)
					contentBox.Children(func() {
						txt := ui.Text(content).Style(
							s.TextColor(fg),
							s.FontSize(tok.FontSize7),
						)
						if cfg.wrap {
							txt.Style(s.LineHeight(22.0 / 15.0))
						} else {
							txt.Style(s.SingleLine(true))
						}
					})
				}
				if cfg.extra != "" || cfg.closable {
					right := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip12), s.Align(s.Center))
					right.Children(func() {
						if cfg.extra != "" {
							ui.Text(cfg.extra).Style(
								s.TextColor(fg),
								s.FontSize(tok.FontSize7),
								s.Shrink(0),
								s.SingleLine(true),
							)
						}
						if cfg.closable {
							closeBtn := ui.ButtonBase().Style(
								s.Width(dip24), s.Height(dip24),
								s.MarginEnd(-dip3),
								s.Background(s.Transparent),
								s.Align(s.Center), s.Justify(s.Center),
							)
							closeBtn.Label(loc().Close)
							closeBtn.Children(func() {
								icon := cfg.closeIcon
								if icon == "" {
									icon = IconCloseOutline
								}
								Icon(icon, IconColor(fg), IconSizeDIP(tok.FontSize10))
							})
							closeBtn.OnClick(func() {
								if stopMarquee != nil {
									stopMarquee()
								}
								visible.Set(false)
								if cfg.onClose != nil {
									cfg.onClose()
								} else if cfg.onClick != nil {
									cfg.onClick()
								}
							})
						}
					})
				}
			})
			if cfg.onClick != nil {
				bar.OnClick(cfg.onClick)
			}
		})
	})
	return root
}

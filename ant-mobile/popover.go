package antmobile

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Popover（antd-mobile v5.43.0 Popover 自建，docs/design/16 §6.6）。
//
// 锚点旁的气泡面板：默认浅色（Background 底 + 0 0 30px rgba(51,51,51,.2)
// 阴影 + 15px 文字，对齐 antd-mobile mode='light'），PopoverDark(true) 切深色
// （黑 75% 底、白字无阴影，mode='dark'）；圆角 RadiusM、内边距 8px 12px、
// 8px 箭头；面板经 MyGo 的 AttachTo 跟随锚点并在空间不足时翻面；点击外部
// 或 Esc 关闭。

// PopoverPlacement 气泡相对锚点的方位（antd-mobile Popover placement）。
// 支持 top/right/bottom/left 及 -start/-end 变体；旧版 topLeft/topRight/
// bottomLeft/bottomRight/leftTop/leftBottom/rightTop/rightBottom 别名也归一
// 到对应 -start/-end（normalize-placement.js）。未指定时默认 top（antd-mobile）。
type PopoverPlacement string

const (
	PopoverBottom      PopoverPlacement = "bottom"
	PopoverTop         PopoverPlacement = "top"
	PopoverLeft        PopoverPlacement = "left"
	PopoverRight       PopoverPlacement = "right"
	PopoverBottomStart PopoverPlacement = "bottom-start"
	PopoverBottomEnd   PopoverPlacement = "bottom-end"
	PopoverTopStart    PopoverPlacement = "top-start"
	PopoverTopEnd      PopoverPlacement = "top-end"
	PopoverLeftStart   PopoverPlacement = "left-start"
	PopoverLeftEnd     PopoverPlacement = "left-end"
	PopoverRightStart  PopoverPlacement = "right-start"
	PopoverRightEnd    PopoverPlacement = "right-end"
)

// PopoverOption 定制气泡。
type PopoverOption func(*popoverConfig)

type popoverConfig struct {
	content   func()
	placement PopoverPlacement
	arrow     bool
	dark      bool
	onClose   func()
	onVisible func(visible bool)
	// 以下字段由 PopoverMenu 使用；普通 Popover 的 content 分支不读取它们。
	isMenu      bool
	menuActions []PopoverMenuItem
	maxCount    int
	onAction    func(PopoverMenuItem)
}

// PopoverContent 气泡内容闭包。
func PopoverContent(fn func()) PopoverOption { return func(c *popoverConfig) { c.content = fn } }

// PopoverPlacementOf 气泡方位（默认上方、沿锚点水平居中；antd-mobile 的
// top/right/bottom/left 同样沿锚点居中，-start/-end 则贴锚点起/终边对齐）。
// 也接受旧 topLeft 等别名（见 PopoverPlacement）。
func PopoverPlacementOf(p PopoverPlacement) PopoverOption {
	return func(c *popoverConfig) { c.placement = p }
}

// PopoverArrow 显示指向锚点的箭头（默认开）。
func PopoverArrow(b bool) PopoverOption { return func(c *popoverConfig) { c.arrow = b } }

// PopoverDark 深色气泡（antd-mobile mode='dark'：黑 75% 底、白字、无阴影；默认浅色）。
func PopoverDark(b bool) PopoverOption { return func(c *popoverConfig) { c.dark = b } }

// PopoverOnClose 关闭回调（点击外部 / Esc）。
func PopoverOnClose(fn func()) PopoverOption { return func(c *popoverConfig) { c.onClose = fn } }

// PopoverOnVisibleChange 气泡可见性变化回调（对应 antd-mobile Popover
// onVisibleChange；本地只收 bool，无事件/info）。观察受控 open 信号，仅布尔值
// 真正变化后调用一次：初始构建不调；锚点切换、外部 open.Set、点击外部/Esc
// 都触发，true/false 均回调且同值不重复。Effect 在后续布局帧评估：点击外部
// 或 Esc 时先同步 PopoverOnClose，再回调 false；外部 Set 不触发 OnClose。
// nil 不挂观察；不改 open/打开关闭/PopoverMenu 或其它 Option。
func PopoverOnVisibleChange(fn func(visible bool)) PopoverOption {
	return func(c *popoverConfig) { c.onVisible = fn }
}

// Popover 在锚元素旁显示受控气泡面板（open 由信号绑定）：
//
//	open := ui.NewSignal(false)
//	btn := antmobile.Button("更多", antmobile.ButtonOnClick(func() { open.Set(!open.Peek()) }))
//	antmobile.Popover(btn, open, antmobile.PopoverContent(func() { ui.Text("气泡内容") }))
func Popover(anchor ui.Element, open *ui.Signal[bool], opts ...PopoverOption) ui.Element {
	if open == nil {
		panic("antmobile.Popover: open signal must not be nil")
	}
	cfg := popoverConfig{placement: PopoverTop, arrow: true}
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

	closePop := func() {
		if open.Peek() {
			open.Set(false)
			if cfg.onClose != nil {
				cfg.onClose()
			}
		}
	}
	// 点击锚点外部关闭（锚点本身由应用切换 open，故不在此关闭）。
	anchor.OnPressOutside(closePop)
	side, align := popoverSideAlign(cfg.placement)
	bg := tok.Background // popover default mode=light --background #fff
	panelAttrs := []s.Attr{
		s.Background(bg),
		s.Radius(tok.RadiusM),
		s.Padding(dip8, dip12),
		s.MinWidth(dip32),
		s.FontSize(tok.FontSize7),
		s.TextColor(tok.Text),
		// popover.css .adm-popover-inner: box-shadow 0 0 30px 0 rgba(51,51,51,.2)
		s.Shadow(s.BoxShadow{Blur: 30, Color: popoverLightShadow}),
	}
	if cfg.dark {
		bg = overlayBlack(0.75) // popover-dark --background
		panelAttrs = []s.Attr{
			s.Background(bg),
			s.Radius(tok.RadiusM),
			s.Padding(dip8, dip12),
			s.MinWidth(dip32),
			s.FontSize(tok.FontSize7),
			s.TextColor(tok.TextLightSolid),
		}
	}
	if cfg.isMenu {
		// popover-menu.css：--content-padding:0、list min-width:120px；
		// patch.css 覆盖菜单暗底为 rgba(0,0,0,.9)，边框/按压用 #333。
		if cfg.dark {
			bg = overlayBlack(0.9)
		}
		panelAttrs = []s.Attr{
			s.Background(bg),
			s.Radius(tok.RadiusM),
			s.Padding(0),
			s.MinWidth(dip120),
			s.FontSize(tok.FontSize7),
			s.TextColor(tok.Text),
		}
		if cfg.dark {
			panelAttrs[len(panelAttrs)-1] = s.TextColor(tok.TextLightSolid)
		} else {
			panelAttrs = append(panelAttrs, s.Shadow(s.BoxShadow{Blur: 30, Color: popoverLightShadow}))
		}
	}
	ui.Show(open, func() {
		ui.AttachTo(anchor, ui.Placement{Side: side, Align: align, Offset: 12}, func(panel ui.Element) {
			panel.Style(panelAttrs...)
			// Esc 关闭（overlay 层快捷键；与注释「点击外部或 Esc 关闭」一致）。
			panel.OverlayShortcut(0, ui.KeyEscape, closePop)
			if cfg.arrow {
				// 箭头不再写死左/上16px：用实际面板矩形和锚点bounds在 DrawOver
				// 里按 AttachedPlacement（含翻转）沿锚点中心夹在面板内12px处，
				// 与floating-ui Arrow(padding12)同向。路径为antd Arrow 30×16源码
				// 的0.5倍(15×8，朝向锚点的圆角楔形)，取代旧的8×8旋转方块。
				panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
					actual := panel.AttachedPlacement().Side
					if actual == 0 {
						actual = side
					}
					drawMobilePopoverArrow(p, r, anchor.Bounds(), actual, bg)
				})
			}
			if cfg.isMenu {
				menuBorder := tok.Border
				if cfg.dark {
					menuBorder = darken(tok.Text, 0.78)
				}
				renderPopoverMenu(&cfg, tok, menuBorder, closePop)
			} else if cfg.content != nil {
				cfg.content()
			}
		})
	})
	if cfg.onVisible != nil {
		last := open.Peek()
		ui.Effect(func() {
			visible := open.Get()
			if visible == last {
				return
			}
			last = visible
			cfg.onVisible(visible)
		})
	}
	return anchor
}

// normalizePopoverPlacement 把 antd-mobile normalize-placement.js 的旧别名
// 归一到现代 -start/-end 值。
func normalizePopoverPlacement(p PopoverPlacement) PopoverPlacement {
	switch p {
	case "topLeft":
		return PopoverTopStart
	case "topRight":
		return PopoverTopEnd
	case "bottomLeft":
		return PopoverBottomStart
	case "bottomRight":
		return PopoverBottomEnd
	case "leftTop":
		return PopoverLeftStart
	case "leftBottom":
		return PopoverLeftEnd
	case "rightTop":
		return PopoverRightStart
	case "rightBottom":
		return PopoverRightEnd
	}
	return p
}

// popoverSideAlign 把antd-mobile的12个placement值映射为MyGo Side+Alignment：
// 无后缀的top/right/bottom/left沿锚点居中；-start/-end对齐锚点起/终边。
func popoverSideAlign(p PopoverPlacement) (ui.Side, s.Alignment) {
	switch normalizePopoverPlacement(p) {
	case PopoverTop:
		return ui.SideTop, s.Center
	case PopoverTopStart:
		return ui.SideTop, s.Start
	case PopoverTopEnd:
		return ui.SideTop, s.End
	case PopoverRight:
		return ui.SideRight, s.Center
	case PopoverRightStart:
		return ui.SideRight, s.Start
	case PopoverRightEnd:
		return ui.SideRight, s.End
	case PopoverLeft:
		return ui.SideLeft, s.Center
	case PopoverLeftStart:
		return ui.SideLeft, s.Start
	case PopoverLeftEnd:
		return ui.SideLeft, s.End
	case PopoverBottomStart:
		return ui.SideBottom, s.Start
	case PopoverBottomEnd:
		return ui.SideBottom, s.End
	default: // PopoverBottom及未知值保持本地原默认方向
		return ui.SideBottom, s.Center
	}
}

// mobilePopoverArrowShape 是 antd-mobile arrow.js 的 SVG path
// （viewBox 30×16）按0.5倍缩小并把“朝下”改为朝上，基线y=baseY、中心cx：
// 底边宽15，两侧斜边与两段三次贝塞尔形成圆滑尖端，顶端约高出8.119。
func mobilePopoverArrowShape(cx, baseY float32) *ui.Path {
	var path ui.Path
	path.MoveTo(cx-7.5, baseY)
	path.LineTo(cx+7.5, baseY)
	path.LineTo(cx+1.536445, baseY-7.156269)
	path.CubeTo(cx+0.829315, baseY-8.004823, cx-0.431815, baseY-8.119471, cx-1.28037, baseY-7.412343)
	path.CubeTo(cx-1.373295, baseY-7.334904, cx-1.459005, baseY-7.249195, cx-1.536445, baseY-7.156269)
	path.LineTo(cx-7.5, baseY)
	path.Close()
	return &path
}

// drawMobilePopoverArrow 在面板朝向锚点的一侧画antd-mobile箭头；baseY/baseX
// 位于面板边，箭头向外伸8px；沿锚点中心并夹在面板边内12px，与Arrow middleware
// 的padding12一致。四向旋转与popover.js的top0/bottom180/left270/right90等价：
// 本地路径已朝上，所以 top→180、bottom→0、left→90、right→-90。
func drawMobilePopoverArrow(p *ui.Painter, r, anchor ui.Rect, side ui.Side, bg s.Color) {
	if r.W <= 0 || r.H <= 0 || bg.A <= 0 {
		return
	}
	const inset = float32(12)
	switch side {
	case ui.SideTop: // 面板在锚点上方，箭头从底边向下
		cx := clampFinite(anchor.X+anchor.W/2, r.X+inset, r.X+r.W-inset)
		baseY := r.Y + r.H
		p.Transform(ui.Rotation(180).Around(cx, baseY), func() {
			p.FillPath(mobilePopoverArrowShape(cx, baseY), bg)
		})
	case ui.SideLeft: // 面板在锚点左侧，箭头从右边向右
		cy := clampFinite(anchor.Y+anchor.H/2, r.Y+inset, r.Y+r.H-inset)
		baseX := r.X + r.W
		p.Transform(ui.Rotation(90).Around(baseX, cy), func() {
			p.FillPath(mobilePopoverArrowShape(baseX, cy), bg)
		})
	case ui.SideRight: // 面板在锚点右侧，箭头从左边向左
		cy := clampFinite(anchor.Y+anchor.H/2, r.Y+inset, r.Y+r.H-inset)
		baseX := r.X
		p.Transform(ui.Rotation(-90).Around(baseX, cy), func() {
			p.FillPath(mobilePopoverArrowShape(baseX, cy), bg)
		})
	default: // SideBottom（或未知）：面板在锚点下方，箭头从顶边向上
		cx := clampFinite(anchor.X+anchor.W/2, r.X+inset, r.X+r.W-inset)
		p.FillPath(mobilePopoverArrowShape(cx, r.Y), bg)
	}
}

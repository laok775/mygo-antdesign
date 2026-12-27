package antmobile

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Empty / ProgressBar / ProgressCircle / Rate / Slider / Stepper
// （antd-mobile v5.43.0 反馈与数值输入，docs/design/16 §6.5–6.6）。

// EmptyOption 定制空状态。
type EmptyOption func(*emptyConfig)

type emptyConfig struct {
	description string
	image       ui.Element
	onClick     func()
}

// EmptyDescription 空状态描述（默认 Locale「暂无数据」）。
func EmptyDescription(text string) EmptyOption { return func(c *emptyConfig) { c.description = text } }

// EmptyImage 自定义空状态图像（对应 antd-mobile Empty 的 image 自定义节点形态；
// 本地接受 ui.Element）。有效元素替换内置插图，尺寸/内容/样式由调用方配置；
// 零值/无效元素回落内置 SVG 图。不改 description、OnClick 或默认插图。
func EmptyImage(img ui.Element) EmptyOption { return func(c *emptyConfig) { c.image = img } }

// EmptyOnClick 点击回调（整块可点击的场景）。
func EmptyOnClick(fn func()) EmptyOption { return func(c *emptyConfig) { c.onClick = fn } }

// Empty 空状态占位：居中图标 + 弱色描述。
//
//	antmobile.Empty()
//	antmobile.Empty(antmobile.EmptyDescription("没有订单"))
func Empty(opts ...EmptyOption) ui.Element {
	cfg := emptyConfig{description: loc().Empty}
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
	col := ui.Column().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Padding(dip24, 0),
		s.AlignSelf(s.Stretch),
	)
	col.Children(func() {
		imgRow := ui.Row().Style(s.AlignSelf(s.Stretch), s.Justify(s.Center))
		imgRow.Children(func() {
			if cfg.image.Valid() {
				cfg.image.ReparentTo(imgRow)
				return
			}
			if svg, ok := parseSVG(emptyIconSVG); ok {
				ui.Image(svg).Style(s.Width(dip64), s.Height(dip41))
			}
		})
		if cfg.description != "" {
			ui.Text(cfg.description).Style(
				s.TextColor(tok.Light),
				s.FontSize(tok.FontSize6),
				s.MarginTop(dip8),
			)
		}
	})
	if cfg.onClick != nil {
		col.OnClick(cfg.onClick)
	}
	return col
}

// ProgressBarOption 定制进度条。
type ProgressBarOption func(*progressBarConfig)

type progressBarConfig struct {
	color      s.Color
	text       bool
	textFormat *func(percent float32) string // pointer keeps config comparable
	rounded    bool
}

// ProgressBarColor 覆盖进度色（默认主色）。
func ProgressBarColor(c s.Color) ProgressBarOption {
	return func(cfg *progressBarConfig) { cfg.color = c }
}

// ProgressBarText 显示默认百分比文字（覆盖前先清空 ProgressBarTextFormat）。
func ProgressBarText(b bool) ProgressBarOption {
	return func(cfg *progressBarConfig) { cfg.text, cfg.textFormat = b, nil }
}

// ProgressBarTextFormat 自定义百分比文字（对应 antd-mobile ProgressBar text 的
// 函数形态）。fn 接收显示用、已归到 0–100 的 percent（与默认文本相同的 shown
// 值，不是宽度动画中间值）并返回字符串；在 ui.Dynamic 中读取信号，percent
// 变化后文字随之更新。nil 等同于不显示文本。文本盒宽度/颜色/字号/行高沿用
// 默认文本；不改变进度绘制/动画/圆角/颜色。与 ProgressBarText 同设时后传者生效。
func ProgressBarTextFormat(fn func(percent float32) string) ProgressBarOption {
	return func(cfg *progressBarConfig) {
		if fn == nil {
			cfg.textFormat, cfg.text = nil, false
			return
		}
		f := fn
		cfg.textFormat, cfg.text = &f, true
	}
}

// ProgressBarRounded 控制轨道与填充是否圆角（antd-mobile rounded，默认 true）。
// false 时两者均为直角；不改高度、颜色、文字、动画、文本格式或其它进度语义。
func ProgressBarRounded(b bool) ProgressBarOption {
	return func(cfg *progressBarConfig) { cfg.rounded = b }
}

// ProgressBar 受控线性进度条（值 0–100 由信号绑定）：
//
//	p := ui.NewSignal(60.0)
//	antmobile.ProgressBar(p, antmobile.ProgressBarText(true))
func ProgressBar(percent *ui.Signal[float32], opts ...ProgressBarOption) ui.Element {
	if percent == nil {
		panic("antmobile.ProgressBar: percent signal must not be nil")
	}
	cfg := progressBarConfig{rounded: true}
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
	const barH = float32(8) // progress-bar.css --track-width: 8px

	// 百分比先归一到有限的 0–100：NaN/±Inf 直接交给 MyGo 动画会 panic
	// （ui: animation values must be finite），NaN 还会渗入绘制矩形。
	shown := ui.NewSignal(sanitizePercent(percent.Peek()))
	// 宽度 0.3s 过渡（antd-mobile .adm-progress-bar-fill transition width .3s）。
	anim := ui.NewAnimated(shown.Peek(), ui.Animation{Duration: 300 * time.Millisecond, Ease: easeCSS})
	ui.Watch(percent.Get, func(v, _ float32) {
		clean := sanitizePercent(v)
		shown.Set(clean)
		anim.Set(clean)
	})

	row := ui.Row().Style(
		s.Align(s.Center),
		s.AlignSelf(s.Stretch),
	)
	radius := barH // 默认 rounded: true
	if !cfg.rounded {
		radius = 0
	}
	row.Children(func() {
		track := ui.Box().Style(
			s.Grow(1), s.Shrink(1),
			s.Height(barH),
			s.Radius(radius),
			s.Background(tok.Border),
			s.Overflow(s.Clip),
		)
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			v := anim.Peek()
			if v > 100 {
				v = 100
			}
			if v < 0 {
				v = 0
			}
			if v <= 0 {
				return
			}
			w := r.W * v / 100
			color := cfg.color
			if color == (s.Color{}) {
				color = tok.Primary
			}
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color, radius)
		})
		ui.Effect(func() {
			anim.Get()
			track.Repaint()
		})
		if cfg.text {
			textBox := ui.Box().Style(
				s.Width(dip56),
				s.PaddingStart(dip8),
				s.Shrink(0),
				s.AlignSelf(s.Stretch),
				s.Justify(s.Center),
			)
			textBox.Children(func() {
				if cfg.textFormat != nil {
					fn := *cfg.textFormat
					ui.Dynamic(func() {
						ui.Text(fn(shown.Get())).Style(
							s.TextColor(tok.Weak),
							s.FontSize(tok.FontSizeMain),
							s.LineHeight(1.5),
						)
					})
					return
				}
				ui.Textf("%.0f%%", shown).Style(
					s.TextColor(tok.Weak),
					s.FontSize(tok.FontSizeMain),
					s.LineHeight(1.5),
				)
			})
		}
	})
	return row
}

// ProgressCircleOption 定制环形进度。
type ProgressCircleOption func(*progressCircleConfig)

type progressCircleConfig struct {
	sizeDIP       float32
	color         s.Color
	trackColor    s.Color
	trackWidthDIP float32
}

// ProgressCircleSizeDIP 环直径（裸 DIP，默认 50）。
func ProgressCircleSizeDIP(dip float32) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.sizeDIP = dip }
}

// ProgressCircleColor 覆盖进度色。
func ProgressCircleColor(c s.Color) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.color = c }
}

// ProgressCircleTrackColor 覆盖轨道颜色（antd-mobile --track-color，默认主题 Border 色）。
func ProgressCircleTrackColor(c s.Color) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.trackColor = c }
}

// ProgressCircleTrackWidthDIP 覆盖轨道/进度弧线宽（antd-mobile --track-width，
// 裸 DIP，默认3）。圆环半径随线宽按 r.W/2-线宽/2 调整；不改尺寸/进度色/动画。
func ProgressCircleTrackWidthDIP(dip float32) ProgressCircleOption {
	return func(cfg *progressCircleConfig) { cfg.trackWidthDIP = dip }
}

// ProgressCircle 受控环形进度（值 0–100 由信号绑定）：
//
//	p := ui.NewSignal(72.0)
//	antmobile.ProgressCircle(p)
func ProgressCircle(percent *ui.Signal[float32], opts ...ProgressCircleOption) ui.Element {
	if percent == nil {
		panic("antmobile.ProgressCircle: percent signal must not be nil")
	}
	cfg := progressCircleConfig{sizeDIP: 50, trackWidthDIP: 3}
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
	stroke := cfg.trackWidthDIP // progress-circle.css --track-width: 3px default

	// 同 ProgressBar：非有限百分比在进入动画 / 弧线计算前归一为 0–100。
	clean := sanitizePercent(percent.Peek())
	// 弧长过渡 0.35s（progress-circle.css transition stroke-dashoffset 0.35s）。
	anim := ui.NewAnimated(clean, ui.Animation{Duration: 350 * time.Millisecond, Ease: easeCSS})
	ui.Watch(percent.Get, func(v, _ float32) { anim.Set(sanitizePercent(v)) })

	el := ui.Box().Style(s.Width(cfg.sizeDIP), s.Height(cfg.sizeDIP), s.Shrink(0))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		v := anim.Peek()
		if v > 100 {
			v = 100
		}
		if v < 0 {
			v = 0
		}
		// 轨道：Border 色满环。
		var track ui.Path
		track.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-stroke/2)
		trackColor := cfg.trackColor
		if trackColor == (s.Color{}) {
			trackColor = tok.Border
		}
		p.StrokePath(&track, stroke, trackColor)
		// 进度弧：从顶部顺时针，圆头端点。
		if v > 0 {
			color := cfg.color
			if color == (s.Color{}) {
				color = tok.Primary
			}
			arc := arcPath(r, stroke/2, -90, -90+360*v/100)
			p.StrokePath(arc, stroke, color)
		}
	})
	ui.Effect(func() {
		anim.Get()
		el.Repaint()
	})
	return el
}

// sanitizePercent 把进度百分比归一为有限的 0–100：NaN → 0，+Inf → 100，
// -Inf → 0，其余夹到区间内。供 ProgressBar / ProgressCircle 的动画与绘制使用。
func sanitizePercent(v float32) float32 {
	f := float64(v)
	if math.IsNaN(f) || f <= 0 {
		return 0
	}
	if f >= 100 {
		return 100
	}
	return v
}

// arcPath 圆弧路径（角度制，0 = 3 点钟方向；steps 每 3° 一段折线近似）。
func arcPath(r ui.Rect, inset float32, from, to float32) *ui.Path {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := r.W/2 - inset
	var path ui.Path
	for a := from; a <= to; a += 3 {
		x := cx + rad*cosd(a)
		y := cy + rad*sind(a)
		if a == from {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	return &path
}

func cosd(deg float32) float32 {
	return float32(math.Cos(float64(deg) * math.Pi / 180))
}

func sind(deg float32) float32 {
	return float32(math.Sin(float64(deg) * math.Pi / 180))
}

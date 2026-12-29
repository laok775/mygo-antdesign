package ant

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// ---------- Empty ----------

// EmptyOption 定制 Empty。
type EmptyOption func(*emptyConfig)

type emptyConfig struct {
	description string
	image       func()
	footer      func()
}

// EmptyDescription 覆盖默认描述文字（antd description）。
func EmptyDescription(s string) EmptyOption { return func(c *emptyConfig) { c.description = s } }

// EmptyImage 自定义插画（替换默认的空状态图形）。
func EmptyImage(fn func()) EmptyOption { return func(c *emptyConfig) { c.image = fn } }

// EmptyFooter 底部操作区（如「新建」按钮）。
func EmptyFooter(fn func()) EmptyOption { return func(c *emptyConfig) { c.footer = fn } }

// Empty 空状态（antd Empty）：居中的插画 + 描述 + 可选操作区。
//
//	ant.Empty(ant.EmptyDescription("暂无数据"))
//	ant.Empty(ant.EmptyFooter(func() { ant.Button("新建", ant.Primary()) }))
func Empty(opts ...EmptyOption) ui.Element {
	c := ui.Current()
	cfg := &emptyConfig{description: loc().Empty}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	el := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(6), t.Space(4)), style.Align(style.Center), style.Gap(t.Space(2)))
	el.Children(func() {
		if cfg.image != nil {
			cfg.image()
		} else {
			// 默认插画：64px 的浅灰线性图标（antd Empty.PRESENTED_IMAGE_SIMPLE 的观感）。
			Icon(Folder, IconSizeDIP(t.Space(16)), IconColor(internal.TextQuaternary(t)))
		}
		// antd：描述 14px colorTextDescription。
		ui.Text(cfg.description).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
		if cfg.footer != nil {
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(2), 0, 0, 0))
			row.Children(cfg.footer)
		}
	})
	return el
}

// ---------- Result ----------

// ResultOption 定制 Result。
type ResultOption func(*resultConfig)

type resultConfig struct {
	subTitle string
	extra    func()
}

// ResultSubTitle 副标题（antd subTitle）。
func ResultSubTitle(s string) ResultOption { return func(c *resultConfig) { c.subTitle = s } }

// ResultExtra 操作区（如「返回首页」按钮）。
func ResultExtra(fn func()) ResultOption { return func(c *resultConfig) { c.extra = fn } }

// Result 结果页（antd Result）：状态图标 + 标题 + 副标题 + 操作区。状态取值
// 同 ant.Status：StatusSuccess / StatusError / StatusWarning，其余（含零值
// StatusInfo）为信息蓝：
//
//	ant.Result(ant.StatusSuccess, "操作成功", ant.ResultSubTitle("订单已提交"))
//	ant.Result(ant.StatusError, "提交失败", ant.ResultExtra(func() {
//	    ant.Button("重试", ant.Primary())
//	}))
func Result(status Status, title string, opts ...ResultOption) ui.Element {
	c := ui.Current()
	cfg := &resultConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	var (
		tip   = InfoCircle
		color = style.Palette.Accent
	)
	switch status {
	case StatusSuccess:
		tip, color = Check, style.Palette.Success
	case StatusError:
		tip, color = Close, style.Palette.Danger
	case StatusWarning:
		tip, color = InfoCircle, style.Palette.Warning
	}

	// antd Result：padding 48/32（paddingLG*2 / paddingXL），图标下 24、
	// 标题上下 8（Collapse 后与外层 gap 合成 24/8/24）、extra 上 24。
	el := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(12), t.Space(8)), style.Align(style.Center), style.Gap(t.Space(2)))
	el.Children(func() {
		// antd Result：72px 实心语义色圆 + 白色字形（CheckCircleFilled 观感），
		// 标题 24px 常规字重，副标题 14px colorTextDescription，操作区上留 24px。
		holder := ui.Box().Style(style.Width(t.Space(18)), style.Height(t.Space(18)), style.Radius(t.Space(9)), style.Background(color), style.Margin(0, 0, t.Space(4), 0), style.Align(style.Center), style.Justify(style.Center))
		holder.Children(func() {
			switch status {
			case StatusWarning:
				// 感叹号（ExclamationCircleFilled）：白色竖条 + 圆点。
				g := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				g.Draw(func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.14
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.22, W: w, H: r.H * 0.36}, style.Palette.AccentText, w/2)
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.66, W: w, H: w}, style.Palette.AccentText, w/2)
				})
				g.Children(func() {})
			case StatusInfo:
				// 信息（InfoCircleFilled）：白色「i」。
				g := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)))
				g.Draw(func(p *ui.Painter, r ui.Rect) {
					w := r.W * 0.14
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.22, W: w, H: w}, style.Palette.AccentText, w/2)
					p.Fill(ui.Rect{X: r.X + (r.W-w)/2, Y: r.Y + r.H*0.4, W: w, H: r.H * 0.38}, style.Palette.AccentText, w/2)
				})
				g.Children(func() {})
			default:
				Icon(tip, IconSizeDIP(t.Space(10)), IconColor(style.Palette.AccentText))
			}
		})
		// antd Result 的标题 / 副标题在窄容器里会换行（text-align: center），
		// 不能用 SingleLine 截断长结果文案。
		ui.Text(title).Style(style.FontSize(internal.Rem(t, 1.71)), style.LineHeight(1.4), style.TextColor(style.Palette.Text), style.TextAlign(style.Center))
		if cfg.subTitle != "" {
			ui.Text(cfg.subTitle).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize), style.TextAlign(style.Center))
		}
		if cfg.extra != nil {
			// 与 Column 的 8px Gap 合成 antd extra 的 24px 上外边距。
			row := ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(4), 0, 0, 0))
			row.Children(cfg.extra)
		}
	})
	return el
}

// ---------- Skeleton ----------

// SkeletonOption 定制 Skeleton。
type SkeletonOption func(*skeletonConfig)

type skeletonConfig struct {
	rows   int
	avatar bool
	title  bool
	active bool
}

// SkeletonRows 段落行数（默认 3）。
func SkeletonRows(n int) SkeletonOption { return func(c *skeletonConfig) { c.rows = n } }

// SkeletonAvatar 左侧显示圆形头像占位（antd avatar）。
func SkeletonAvatar() SkeletonOption { return func(c *skeletonConfig) { c.avatar = true } }

// SkeletonTitle 顶部显示标题条（antd title，默认 true）。
func SkeletonTitle(b bool) SkeletonOption { return func(c *skeletonConfig) { c.title = b } }

// SkeletonActive 扫光动画（antd active）。默认关闭（静态骨架，保证截图
// 基线稳定）；开启后按 antd 的 1.4s ease 无限循环做渐变扫光，系统开启
// 「减少动态效果」时自动保持静态。
func SkeletonActive() SkeletonOption { return func(c *skeletonConfig) { c.active = true } }

// Skeleton 骨架屏（antd Skeleton）。默认静态骨架，SkeletonActive()
// 开启渐变扫光动画：
//
//	ant.Skeleton(ant.SkeletonAvatar(), ant.SkeletonRows(4), ant.SkeletonActive())
func Skeleton(opts ...SkeletonOption) ui.Element {
	c := ui.Current()
	cfg := &skeletonConfig{rows: 3, title: true}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	fill := internal.FillContent(t)                         // antd colorFillContent：渐变起始色（亮 0.06 / 暗 0.08）
	highlight := internal.Fill(t)                           // antd colorFill：渐变高光（亮 0.15 / 暗 0.18）
	radius := internal.ControlRadius(t, internal.SizeSmall) // antd borderRadiusSM（=4）

	// antd Skeleton active：400% 宽的 linear-gradient 扫光，1.4s ease 无限循环，
	// background-position 100% → 0（高光自右向左）。用 ui.Loop 取 0..1 相位，
	// 在 Draw 里铺一条随相位移动的渐变；只重绘，不绑定 / 不重建样式。减少动态
	// 效果时 sweep 为 nil，退化为静态底色。头像在 antd 里同样参与 active 扫光。
	var sweep *ui.Animated
	if cfg.active && !ui.Untrack(c.Preferences).ReduceMotion {
		sweep = ui.Loop(1400*time.Millisecond, internal.EaseCSS)
	}
	paint := func(el ui.Element, rad float32) {
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			if sweep == nil {
				p.Fill(r, fill, rad)
				return
			}
			// Draw 里读动画值不会自动让节点随帧重绘；AnimationFrame 把当前
			// 绘制节点挂到帧循环上，扫光才真的逐帧移动。
			p.AnimationFrame()
			// 高光中心随相位从 0.75 移到 0.25，带宽 0.5：相位 0 时在右，
			// 相位 1 时在左，与 antd 的 100%→0 扫光方向一致。
			center := 0.75 - 0.5*sweep.Peek()
			stops := []ui.GradientStop{
				{Color: fill, At: 0},
				{Color: fill, At: center - 0.25},
				{Color: highlight, At: center},
				{Color: fill, At: center + 0.25},
				{Color: fill, At: 1},
			}
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: stops}, rad)
		})
	}

	// barPct 按容器百分比宽度的骨架条（antd 标题 / 末行按百分比取宽）。百分比
	// 必须在 Row 的主轴上按 Grow 比例分配：BasisPercent 作用于父容器主轴，
	// 放在 Column 里会作用到高度上、宽度塌缩为 0。
	barPct := func(pct float32) {
		row := ui.Row().Style(style.Width(style.Fill))
		row.Children(func() {
			b := ui.Box().Style(style.Height(t.Space(4)), style.Grow(pct), style.Radius(radius))
			b.Children(func() {})
			paint(b, radius)
			if pct < 100 {
				ui.Box().Style(style.Grow(100 - pct)).Children(func() {})
			}
		})
	}
	el := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(4)), style.Align(style.Start))

	el.Children(func() {
		if cfg.avatar {
			av := ui.Box().Style(style.Width(t.Space(10)), style.Height(t.Space(10)), style.Radius(t.Space(5)))
			av.Children(func() {})
			paint(av, t.Space(5))
		}
		// antd：有头像时标题 marginBlockStart=12；标题→段落 无头像 24、有头像 28；
		// 段落行间统一 16（此前 28 同时作用于行间导致三行段落过松）。
		body := ui.Column().Style(style.Grow(1), style.Align(style.Start))
		spacer := func(h float32) {
			ui.Box().Style(style.Width(style.Fill), style.Height(h)).Children(func() {})
		}
		body.Children(func() {
			if cfg.title {
				if cfg.avatar {
					spacer(t.Space(3))
				}
				// antd getTitleBasicProps：有头像 + 段落 50%、无头像有段落 38%、仅标题 100%。
				titlePct := float32(38)
				switch {
				case cfg.rows == 0:
					titlePct = 100
				case cfg.avatar:
					titlePct = 50
				}
				barPct(titlePct)
				if cfg.rows > 0 {
					gap := t.Space(6)
					if cfg.avatar {
						gap = t.Space(7)
					}
					spacer(gap)
				}
			}
			for i := 0; i < cfg.rows; i++ {
				if i > 0 {
					spacer(t.Space(4))
				}
				if i == cfg.rows-1 {
					// antd：三行及以上时段落末行宽 61%，其余满宽。
					lastPct := float32(100)
					if cfg.rows >= 3 {
						lastPct = 61
					}
					barPct(lastPct)
				} else {
					line := ui.Box().Style(style.Height(t.Space(4)), style.Width(style.Fill), style.Radius(radius))
					line.Children(func() {})
					paint(line, radius)
				}
			}
		})
	})
	return el
}

// ---------- Statistic ----------

// StatisticOption 定制 Statistic。
type StatisticOption func(*statisticConfig)

type statisticConfig struct {
	prefix    string
	suffix    string
	trend     int // 1 上升 / -1 下降 / 0 无
	precision int
	formatter func(float64) string
}

// StatisticPrefix 数值前缀（如 "¥"）。
func StatisticPrefix(s string) StatisticOption { return func(c *statisticConfig) { c.prefix = s } }

// StatisticSuffix 数值后缀（如 "%"、"次"）。
func StatisticSuffix(s string) StatisticOption { return func(c *statisticConfig) { c.suffix = s } }

// StatisticPrecision 小数位数（antd precision）。
func StatisticPrecision(n int) StatisticOption { return func(c *statisticConfig) { c.precision = n } }

// StatisticTrendUp 上升趋势（中文习惯：红涨）。
func StatisticTrendUp() StatisticOption { return func(c *statisticConfig) { c.trend = 1 } }

// StatisticTrendDown 下降趋势（中文习惯：绿跌）。
func StatisticTrendDown() StatisticOption { return func(c *statisticConfig) { c.trend = -1 } }

// StatisticFormatter 自定义数值格式（antd formatter）；未设置时按 precision
// 保留小数并加千分位。
func StatisticFormatter(fn func(float64) string) StatisticOption {
	return func(c *statisticConfig) { c.formatter = fn }
}

// formatNumber 千分位格式化（antd Statistic 默认分组），支持负数与小数。
func formatNumber(v float64, precision int) string {
	// 非有限值（±Inf / NaN）没有千分位概念，直接返回原样字符串，避免把
	// "+Inf" 当成普通小数位串插入逗号（此前会输出 "+,Inf"）。
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'f', precision, 64)
	}
	s := strconv.FormatFloat(v, 'f', precision, 64)
	neg := ""
	if len(s) > 0 && s[0] == '-' {
		neg, s = "-", s[1:]
	}
	intPart, frac := s, ""
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			intPart, frac = s[:i], s[i:]
			break
		}
	}
	var b []byte
	for i := 0; i < len(intPart); i++ {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, intPart[i])
	}
	return neg + string(b) + frac
}

// Statistic 统计数值（antd Statistic）：标题 + 大字号数值 + 可选前缀/后缀/趋势。
//
//	ant.Statistic("销售额", 126560, ant.StatisticPrefix("¥"), ant.StatisticTrendUp())
//	ant.Statistic("转化率", 12.3, ant.StatisticSuffix("%"), ant.StatisticPrecision(1))
func Statistic(title string, value float64, opts ...StatisticOption) ui.Element {
	c := ui.Current()
	cfg := &statisticConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)

	el := ui.Column().Style(style.Gap(t.Space(1)))
	el.Children(func() {
		// antd Statistic：标题 14px colorTextDescription；内容 24px/600；前后缀 colorText。
		ui.Text(title).Style(style.TextColor(internal.TextTertiary(t)), style.FontSize(t.FontSize))
		row := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1)))
		row.Children(func() {
			if cfg.prefix != "" {
				ui.Text(cfg.prefix).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71))) // antd 前后缀继承数值字号（24px）
			}
			var text string
			if cfg.formatter != nil {
				text = cfg.formatter(value)
			} else {
				text = formatNumber(value, cfg.precision)
			}
			ui.Text(text).
				Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71)), style.FontWeight(600))
			if cfg.suffix != "" {
				ui.Text(cfg.suffix).Style(style.TextColor(style.Palette.Text), style.FontSize(internal.Rem(t, 1.71)))
			}
			switch cfg.trend {
			case 1:
				Icon(Up, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(style.Palette.Danger))
			case -1:
				Icon(Down, IconSizeDIP(internal.Rem(t, 1.29)), IconColor(style.Palette.Success))
			}
		})
	})
	return el
}

// ---------- Descriptions ----------

// DescriptionItem 描述列表的一项（antd Descriptions.Item）。
type DescriptionItem struct {
	Label string
	Value string
	// ValueContent 自定义值节点（antd Descriptions.Item 的 children ReactNode）：
	// 在行构建与 Dynamic、主题等重建时调用，返回有效 ui.Element 时替换该条目的
	// Value 文本；有效节点即视为有内容，Value 可为空，Value 仍保留作回退。nil 或
	// 返回零值 Element 时逐字节回落旧 ui.Text(Value) 路径（Value 为空时保持旧
	// 空值布局）。不向返回节点注入颜色、字号、宽度或单行样式，不加
	// Description / LabelledBy / Role；读屏名、焦点停靠与交互由节点自身及调用方
	// 负责（节点文本与角色按 MyGo 自然进入可达树），值槽包装只约束宽度防窄窗
	// 溢出。闭包在每次构建时重新调用，不缓存节点身份。
	//
	// 所有权：每次调用必须新建并返回本次值槽专用的节点，不得返回已缓存、已挂载
	// 到其它父容器或多项共享的节点。若返回同一生命周期边界内已挂载在别处的
	// 节点，值槽会按 ui.Element.ReparentTo 语义把它从原父容器移入当前值槽（原
	// 位置内容随之消失）；多个条目返回同一共享节点时，只有最后一项保留该节点，
	// 先前值槽为空且不会回落 Value。返回 managed / For 行或跨生命周期边界等
	// ReparentTo 失败的已挂节点时，节点留在原位、临时槽移除并回落旧 Value；
	// 返回失效或零值 Element 同样回落旧 Value。
	ValueContent func() ui.Element
}

// DescriptionsOption 定制 Descriptions。
type DescriptionsOption func(*descriptionsConfig)

type descriptionsConfig struct {
	columns  int
	title    string
	bordered bool
	vertical bool
	colon    bool
	extra    func()
	size     internal.SizeKind
}

// DescriptionsColumns 每行列数（默认 3）。
func DescriptionsColumns(n int) DescriptionsOption {
	return func(c *descriptionsConfig) { c.columns = n }
}

// DescriptionsTitle 列表标题。
func DescriptionsTitle(s string) DescriptionsOption {
	return func(c *descriptionsConfig) { c.title = s }
}

// DescriptionsExtra 标题栏末端额外区（antd Descriptions extra，可放 Button、Tag、
// Link、Text 等任意节点）：fn 为子构建闭包，与 CardExtra / ResultExtra 一致，内容
// 的读屏名、焦点与固有宽度由调用方负责。header 与标题同一行、垂直居中；标题保持
// 旧字号/粗细/颜色并单行省略（Grow(1) + SingleLine(true)），extra 槽在末端
// （LTR 靠右、RTL 镜像），多个子项并排并以主题间距分隔且保持固有宽度、不拉伸。
// 槽宽不足时多个或超宽子项在 extra 槽内按主题间距折行，保持自身宽度；单个
// 不可拆的超宽子项（例如长 Button）在 extra 槽边界裁剪，不越出内容区。
// 槽四边预留主题焦点环槽（t.FocusRingOffset + t.FocusRingWidth，负值按 0；
// 标准/紧凑 4 DIP）并以负纵向 / 逻辑起始 margin 抵消布局占位：header 高度、
// 标题下距与标题↔extra 逻辑间距不变，extra 实际内容在内容末端内缩一个环槽宽
// （标准 4 DIP），键盘聚焦 Button / Link 时完整的四边焦点环（外侧 3px + 1px
// 间隔）绘制在环槽内不被槽边界裁剪；宽内容仍在内容区右/左缘与槽边界裁剪。
// 仅传 extra 不传标题时仍生成 header，extra 末端对齐；header 下方承接原标题的
// 底部间距。多次调用以最后一次为准；传 nil 清除额外区并回到旧标题路径（旧
// title-only 逐字节不变）。空闭包（非 nil 但不构建节点）仍走 extra header 路径，
// 标题单行规则随之生效，但不渲染额外内容；如需旧 title-only 逐字节请传 nil。
// header 的间距由标题（或仅 extra 时的前导空槽）的 MarginEnd(主题 Space(2))
// 承担而不占用 extra 槽的 MaxWidth(100%)：标题非空时始终保留 Grow(1) +
// MinWidth(Space(6)) 的正宽并单行省略，extra 槽按剩余宽度收缩、折行或裁剪，
// 标题、间距与 extra 的总宽始终留在内容区内；正常短 extra 的布局与像素不变。
// extra 不进入标签/值槽、行点击或 Description/LabelledBy，也不自动添加 Role。
//
//	ant.Descriptions(items, ant.DescriptionsTitle("账号信息"),
//	    ant.DescriptionsExtra(func() { ant.Button("编辑", ant.ButtonLink()) }))
func DescriptionsExtra(fn func()) DescriptionsOption {
	return func(c *descriptionsConfig) { c.extra = fn }
}

// DescriptionsBordered 带边框（antd bordered）：外框 + 单元格网格线 +
// 浅灰标签列。
func DescriptionsBordered() DescriptionsOption {
	return func(c *descriptionsConfig) { c.bordered = true }
}

// DescriptionsVertical 纵向布局（antd layout="vertical"）：每个条目渲染为
// label 行在上、content 行在下，并按 DescriptionsColumns 的列对齐（同一行中
// 各列共享 label 行高与 content 行高，末行不足列数时条目留在各自列上）。
// 默认关闭（水平布局）。带边框时保留外框、网格线、标签底色与圆角；非边框时
// 沿用水平布局的主题列间距（标准密度 16px）。纵向布局始终不显示标签冒号。
func DescriptionsVertical() DescriptionsOption {
	return func(c *descriptionsConfig) { c.vertical = true }
}

// DescriptionsColon 是否在标签后显示冒号（antd colon，默认 true）。仅对非边框
// 且非纵向（水平）布局生效：传 false 时标签不带 ":"、按标签原文自然占宽，值的
// 起点随之左移；bordered 与 vertical 布局下无论传 true 还是 false 都保持无冒号。
// 不传时保持旧的冒号行为。
func DescriptionsColon(b bool) DescriptionsOption {
	return func(c *descriptionsConfig) { c.colon = b }
}

// DescriptionsSize 尺寸档（antd Descriptions size）：Small / Middle / Large
// 三档，默认 Large（与不传选项的旧版式逐字节一致）。注意 SizeKind 的零值是
// Middle，因此配置字段显式初始化为 Large；显式传 Middle 得到中档，传 Small
// 得小档；其它未知数值归一为 Large。多次调用以最后一次为准。
//
// size 只作用于网格的间距与单元格内边距，均按主题 Space 随标准 / 紧凑密度
// 缩放，不改字号、行高、标题字号 / 字重 / 下边距、颜色、冒号或标签最小宽度，
// 也不改 Extra 标题栏、ValueContent 自定义节点与 Desc 外层边距：
//   - bordered（水平与纵向相同）：单元格上下 / 左右内边距，
//     Large Space(4) / Space(6)、Middle Space(3) / Space(6)、
//     Small Space(2) / Space(4)；
//   - 非 bordered：列间距 GapX 固定 Space(4)；纵向 GapY（水平布局的相邻条目
//     行距，以及纵向布局的 label→content 间距与相邻条目间距离）为
//     Large Space(4)、Middle Space(3)、Small Space(2)。
//
// 非 bordered 用网格 GapY 对应上游按行设置 paddingBottom 的 itemPaddingBottom
// 语义：纵向布局中 label 行与 content 行相邻，二者间距即同一 GapY，随档位缩放。
func DescriptionsSize(s SizeKind) DescriptionsOption {
	return func(c *descriptionsConfig) { c.size = normalizeDescriptionsSize(internal.SizeKind(s)) }
}

// normalizeDescriptionsSize 将未知档位归一为默认 Large（SizeKind 的零值是
// Middle，不能用作“未指定”）。仅合法枚举值直接通过。
func normalizeDescriptionsSize(s internal.SizeKind) internal.SizeKind {
	switch s {
	case internal.SizeSmall, internal.SizeMiddle, internal.SizeLarge:
		return s
	default:
		return internal.SizeLarge
	}
}

// descriptionsCellPadding 返回 bordered 单元格的上下 / 左右内边距：Large 16/24
// （Space(4)/Space(6)）、Middle 12/24（Space(3)/Space(6)）、Small 8/16
// （Space(2)/Space(4)）；未知值回落 Large。
func descriptionsCellPadding(t *ui.Theme, size internal.SizeKind) (v, h float32) {
	switch size {
	case internal.SizeSmall:
		return t.Space(2), t.Space(4)
	case internal.SizeMiddle:
		return t.Space(3), t.Space(6)
	default:
		return t.Space(4), t.Space(6)
	}
}

// descriptionsRowGap 返回非 bordered 网格的行间距 GapY：Large 16 / Middle 12 /
// Small 8（Space(4)/Space(3)/Space(2)）；未知值回落 Large。列间距保持 Space(4)。
func descriptionsRowGap(t *ui.Theme, size internal.SizeKind) float32 {
	switch size {
	case internal.SizeSmall:
		return t.Space(2)
	case internal.SizeMiddle:
		return t.Space(3)
	default:
		return t.Space(4)
	}
}

// descriptionsLabel 描述列表的标签：非边框水平布局按 antd colon（默认 true）在
// 标签后显示冒号，colon=false 时不显示且标签自然占宽；带边框时 antd 隐藏
// ::after 冒号，标签为 colorTextSecondary，否则 colorTextTertiary；纵向布局
// （bordered 或非 bordered）同样不显示冒号。
func descriptionsLabel(label string, t *ui.Theme, bordered, colon bool) ui.Element {
	col := internal.TextTertiary(t)
	text := label
	if bordered {
		col = t.TextMuted
	} else if colon {
		text = label + ":"
	}
	return ui.Text(text).Style(style.TextColor(col), style.FontSize(t.FontSize))
}

// descriptionsValueSlot 尝试在当前值槽里放入条目的自定义值节点：ValueContent
// 为 nil、返回零值 Element 或节点无法挂入值槽时返回 false，并移除临时槽（连同
// 闭包内构建的节点），调用方按旧 ui.Text(it.Value) 路径构建；成功时留下一个
// 自适应宽度的值槽包装并返回 true。
//
// grow 用于非边框水平布局：包装在标签后的 Row 里占满剩余宽度；其余布局的既有
// 值槽已给出完整宽度，包装按 Width(Fill) 约束子节点。包装用 Align(Start) 而非
// 默认 Stretch，不把调用方的 Tag / Button 拉满整槽，长文本仍按槽宽换行；不向
// 自定义节点注入颜色 / 字号 / 单行等样式。
func descriptionsValueSlot(it DescriptionItem, grow bool) bool {
	if it.ValueContent == nil {
		return false
	}
	var slot ui.Element
	if grow {
		slot = ui.Box().Style(style.Grow(1), style.MinWidth(style.Px(0)), style.Align(style.Start))
	} else {
		slot = ui.Box().Style(style.Width(style.Fill), style.MinWidth(style.Px(0)), style.Align(style.Start))
	}
	var custom ui.Element
	slot.Children(func() {
		custom = it.ValueContent()
	})
	if custom.Valid() && custom.ReparentTo(slot) {
		return true
	}
	slot.Remove()
	return false
}

// descriptionsVerticalGrid 按 antd layout="vertical" 构建网格：每个条目独占一列
// 并显式放进两条相邻网格行（label 在上、content 在下，列号由条目索引决定），
// 因此同一行所有列的 label 行高 / content 行高一致，长文案换行不会让相邻列的
// content 错位，最后一行不足 columns 时也不会被挤到前面的列。
func descriptionsVerticalGrid(items []DescriptionItem, cfg *descriptionsConfig, t *ui.Theme) ui.Element {
	cols := cfg.columns
	var grid ui.Element
	if cfg.bordered {
		grid = ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.Gap(0), style.Width(style.Fill), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(internal.SplitColor(t)), style.Background(style.Palette.Surface))
	} else {
		grid = ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.GapX(t.Space(4)), style.GapY(descriptionsRowGap(t, cfg.size)), style.Width(style.Fill))
	}
	grid.Children(func() {
		padV, padH := descriptionsCellPadding(t, cfg.size)
		for i, it := range items {
			row := i / cols
			col := i%cols + 1
			labelRow := row*2 + 1
			contentRow := row*2 + 2
			if cfg.bordered {
				label := ui.Box().Style(style.ColumnStart(col), style.RowStart(labelRow), style.MinWidth(style.Px(0)), style.Padding(padV, padH), style.Background(internal.FillAlter(t)), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
				label.Children(func() {
					descriptionsLabel(it.Label, t, true, false)
				})
				val := ui.Box().Style(style.ColumnStart(col), style.RowStart(contentRow), style.MinWidth(style.Px(0)), style.Padding(padV, padH), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
				val.Children(func() {
					if descriptionsValueSlot(it, false) {
						return
					}
					ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
				continue
			}
			// 非边框纵向：标签在上、值在下，各自独占一列的网格单元；列宽由
			// Fr(1) 等分，列间距固定 GapX（Space(4)），label→content 间距与
			// 相邻条目间距离使用同一 size 行间距 GapY（Large 16 / Middle 12 /
			// Small 8，随密度缩放）。
			label := ui.Box().Style(style.ColumnStart(col), style.RowStart(labelRow), style.MinWidth(style.Px(0)))
			label.Children(func() {
				descriptionsLabel(it.Label, t, false, false)
			})
			val := ui.Box().Style(style.ColumnStart(col), style.RowStart(contentRow), style.MinWidth(style.Px(0)))
			val.Children(func() {
				if descriptionsValueSlot(it, false) {
					return
				}
				ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
			})
		}
	})
	return grid
}

// Descriptions 描述列表（antd Descriptions）：标签 / 值成对布局，支持列数、标题、
// 标题栏额外区（DescriptionsExtra）、边框、纵向布局、冒号控制与尺寸档
// （DescriptionsSize）。默认水平布局、非边框、标签带冒号（旧行为）、Large 尺寸；
// 纵向布局用 DescriptionsVertical() 开启，非边框水平布局可用
// DescriptionsColon(false) 隐藏标签冒号；bordered 与 vertical 始终无冒号。
// 尺寸档只影响网格间距与单元格内边距，不改字体、标题样式或外层边距。
//
//	ant.Descriptions([]ant.DescriptionItem{
//	    {Label: "用户名", Value: "张三"},
//	    {Label: "状态", Value: "已启用"},
//	}, ant.DescriptionsColumns(2), ant.DescriptionsTitle("账号信息"))
//
//	ant.Descriptions([]ant.DescriptionItem{
//	    {Label: "用户名", Value: "张三"},
//	    {Label: "状态", Value: "已启用"},
//	}, ant.DescriptionsColumns(2), ant.DescriptionsVertical(), ant.DescriptionsBordered())
func Descriptions(items []DescriptionItem, opts ...DescriptionsOption) ui.Element {
	c := ui.Current()
	cfg := &descriptionsConfig{columns: 3, colon: true, size: internal.SizeLarge}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	cfg.size = normalizeDescriptionsSize(cfg.size)
	if cfg.columns < 1 {
		cfg.columns = 1
	}
	t := ui.Untrack(c.Theme)

	// antd Descriptions：标题与表格的间距由 titleMarginBottom（≈22px）单独承担；
	// 无边框行 / 列间距为 itemPaddingBottom / itemPaddingEnd（16px），不能用同一
	// 个 8px Gap（此前标题下距与行距都只有 antd 的一半左右）。
	el := ui.Column().Style(style.Width(style.Fill))
	el.Children(func() {
		if cfg.extra != nil {
			// antd Descriptions header：title 与 extra 为兄弟，flex 垂直居中，
			// header 的 marginBottom 承接旧 titleMarginBottom（Space(5.5)）。header
			// 不设 Gap，间距由标题（仅 extra 时为前导空槽）的逻辑 MarginEnd(Space(2))
			// 承担（LTR 右 / RTL 左），不计入 extra 槽的 MaxWidth(100%) 预算。
			// 标题非空时保留 Grow(1) + MinWidth(Space(6)) + SingleLine(true)，即使
			// extra 超宽也保留正宽并单行省略；extra 槽可收缩 + Wrap + MaxWidth(100%)
			// + Overflow(Clip)：宽余时在末端并排、保持子项固有宽度；余量不足时
			// 多个/超宽子项在槽内折行，单个不可拆的超宽子项在槽边界裁剪，整体不
			// 越出内容区。仅 extra 时前导 Grow(1) 空槽把 extra 推到末端。
			header := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Margin(0, 0, t.Space(5.5), 0))
			header.Children(func() {
				if cfg.title != "" {
					ui.Text(cfg.title).Style(style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600), style.TextColor(style.Palette.Text), style.Grow(1), style.MinWidth(t.Space(6)), style.SingleLine(true), style.MarginEnd(t.Space(2)))
				} else {
					ui.Box().Style(style.Grow(1), style.MarginEnd(t.Space(2))).Children(func() {})
				}
				// extra 槽不向调用方节点注入样式；节点保持固有宽度。四边透明 padding
				// 为焦点环留出 t.FocusRingOffset+t.FocusRingWidth 的环槽，负纵向 /
				// 逻辑起始 margin 抵消占位；末端 margin 0 使裁剪边界仍停在内容区
				// 末端（环槽填在内容区末端内缩处），header 高度与标题↔extra 间距不变。
				ring := t.FocusRingOffset + t.FocusRingWidth
				if ring < 0 {
					ring = 0
				}
				extra := ui.Row().Style(
					style.MinWidth(style.Px(0)),
					style.Align(style.Center),
					style.Gap(t.Space(2)),
					style.Wrap(true),
					style.MaxWidth(style.Percent(100)),
					style.Padding(ring),
					style.MarginTop(-ring),
					style.MarginBottom(-ring),
					style.MarginStart(-ring),
					style.MarginEnd(0),
					style.Overflow(style.Clip),
				)
				extra.Children(cfg.extra)
			})
		} else if cfg.title != "" {
			// extra == nil：完全保留旧 title-only 路径（节点/边距/像素不变）。
			ui.Text(cfg.title).Style(style.FontSize(internal.Rem(t, 1.14)), style.FontWeight(600), style.TextColor(style.Palette.Text), style.Margin(0, 0, t.Space(5.5), 0))
		}
		if cfg.vertical {
			descriptionsVerticalGrid(items, cfg, t)
			return
		}
		grid := ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.GapX(t.Space(4)), style.GapY(descriptionsRowGap(t, cfg.size)), style.Width(style.Fill))
		if cfg.bordered {
			// antd 带边框描述列表：外框 + 内部网格线（单元格右/下边线，
			// 首行与最左列的线由外框补齐），标签列浅灰底。
			grid = ui.Box().Style(style.Columns(style.Repeat(cfg.columns, style.Fr(1))), style.Gap(0), style.Width(style.Fill), style.Radius(internal.ControlRadius(t, Large)), style.BorderWidth(1), style.BorderColor(internal.SplitColor(t)), style.Background(style.Palette.
				Surface))
		}
		grid.Children(func() {
			padV, padH := descriptionsCellPadding(t, cfg.size)
			for _, it := range items {
				if cfg.bordered {
					cell := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch))
					cell.Children(func() {
						// 标签列最小 72px、随内容增宽（antd 标签列宽随内容）；内边距随 size。
						label := ui.Box().Style(style.MinWidth(t.Space(18)), style.NoShrink(true), style.Padding(padV, padH), style.Background(internal.FillAlter(t)), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						label.Children(func() {
							descriptionsLabel(it.Label, t, true, false)
						})
						val := ui.Box().Style(style.Grow(1), style.Padding(padV, padH), style.BorderWidth(1), style.BorderWidth(0, 1, 1, 0), style.BorderColor(internal.SplitColor(t)))
						val.Children(func() {
							if descriptionsValueSlot(it, false) {
								return
							}
							ui.Text(it.Value).Style(style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
						})
					})
					continue
				}
				// 默认水平布局（antd layout="horizontal"）：标签与值同一行，标签
				// colorTextTertiary；上下堆叠由 DescriptionsVertical() 显式开启。
				// antd 以 baseline 对齐标签 / 值，且内容用 break-word 换行；此前
				// SingleLine 会把窄列或长文案裁掉。标签不收缩，值占满剩余宽度换行。
				cell := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Baseline), style.MinWidth(style.Px(0)))
				cell.Children(func() {
					descriptionsLabel(it.Label, t, false, cfg.colon).Style(style.NoShrink(true))
					if descriptionsValueSlot(it, true) {
						return
					}
					ui.Text(it.Value).Style(style.Grow(1), style.TextColor(style.Palette.Text), style.FontSize(t.FontSize))
				})
			}
		})
	})
	return el
}

// ---------- Timeline ----------

// TimelineColor 时间轴节点的颜色预设（antd Timeline color：blue / green / red /
// gray / default）。它是颜色预设而非语义状态（default / gray 在 Status 中没有
// 对应），故不复用 ant.Status；TimelineDefault 与 TimelineBlue 等价，均为品牌色。
type TimelineColor string

const (
	TimelineDefault TimelineColor = "default"
	TimelineBlue    TimelineColor = "blue"
	TimelineGreen   TimelineColor = "green"
	TimelineRed     TimelineColor = "red"
	TimelineGray    TimelineColor = "gray"
)

// Timeline 的节点 / 连线 / 待办图标是 antd Steps 的固定视觉基准，不随密度
// 缩放（紧凑档仍为 10px 节点、2px 连线）。
const (
	timelineDotSizeDIP     float32 = 10
	timelineTailWidthDIP   float32 = 2
	timelinePendingIconDIP float32 = 14
)

// TimelineItem 时间轴的一项。
type TimelineItem struct {
	// Title 左列标题（antd 6.7.2 Timeline item.title；右对齐，如时间 / 阶段名）。
	Title string
	// Description 右列内容（antd 6.7.2 item.content；可选）。
	Description string
	// Color 节点颜色（默认 TimelineDefault = 主色）。
	Color TimelineColor
}

// TimelineOption 定制 Timeline。
type TimelineOption func(*timelineConfig)

type timelineConfig struct{ pending string }

// TimelinePending 在末尾追加一个待办节点（antd Timeline pending）：
// 主色旋转的 loading 图标 + 次要色文字，表示尚未发生的步骤。
func TimelinePending(text string) TimelineOption {
	return func(c *timelineConfig) { c.pending = text }
}

func timelineDotColor(t *ui.Theme, c TimelineColor) style.Color {
	switch c {
	case TimelineGreen:
		return t.Success
	case TimelineRed:
		return t.Danger
	case TimelineGray:
		// antd 灰色节点 = colorTextDisabled（.25 浅灰），不是次要文字色。
		return internal.PlaceholderColor(t)
	case TimelineDefault, TimelineBlue:
		return t.Accent
	default:
		return t.Accent
	}
}

// Timeline 时间轴（antd 6.7.2 Timeline）：竖向三列——左列 Title（右对齐）、
// 中间节点 + 连接线、右列 Description（次要用色）。有 Title 的项按 6.7.2
// 的 layout-alternate 形态分列，而非 v5 的标题 / 描述上下堆叠。
//
//	ant.Timeline([]ant.TimelineItem{
//	    {Title: "09:00", Description: "创建订单"},
//	    {Title: "12:30", Description: "已发货", Color: ant.TimelineGreen},
//	})
func Timeline(items []TimelineItem, opts ...TimelineOption) ui.Element {
	c := ui.Current()
	cfg := &timelineConfig{}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	// 待办 loading 图标：antd pending 是旋转的 LoadingOutlined（主色）。
	var spin *ui.Animated
	if cfg.pending != "" && !ui.Untrack(c.Preferences).ReduceMotion {
		spin = ui.Loop(time.Second, ui.Linear)
	}

	el := ui.Column().Style(style.Width(style.Fill))
	el.Children(func() {
		for i, it := range items {
			// 三列：左列 Grow(1) 右对齐 Title、10px 轨道、右列 Grow(1) 内容。
			// 两侧各 16px Gap → antd alternate-gap = margin*2 + dot（16+10+16）。
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(4)))
			row.Children(func() {
				left := ui.Column().Style(style.Grow(1), style.Align(style.End), style.Padding(0, 0, t.Space(5), 0))
				left.Children(func() {
					if it.Title != "" {
						ui.Text(it.Title).Style(style.TextColor(t.Text), style.FontSize(t.FontSize), style.TextAlign(style.End))
					}
				})
				// 中列：节点 + 向下连接线（最后一项不画线）；固定 10px / 2px。
				rail := ui.Column().Style(style.Width(timelineDotSizeDIP), style.Align(style.Center))
				rail.Children(func() {
					// antd 6：Timeline 是 type="dot" 的 Steps 且 current 指向最后一项，
					// 未指定颜色的节点一律 finish（主色）；灰色等语义色须显式指定。
					dotColor := it.Color
					if dotColor == "" {
						dotColor = TimelineDefault
					}
					dot := ui.Box().Style(style.Width(timelineDotSizeDIP), style.Height(timelineDotSizeDIP), style.Radius(timelineDotSizeDIP/2), style.Background(style.Palette.
						Surface), style.BorderWidth(2), style.BorderColor(timelineDotColor(t, dotColor)))
					dot.Children(func() {})
					if i < len(items)-1 || cfg.pending != "" {
						line := ui.Box().Style(style.Width(timelineTailWidthDIP), style.Grow(1), style.Background(internal.SplitColor(t)))
						line.Children(func() {})
					}
				})
				// 右列：内容（antd item.content）。文字用 colorTextDescription 一档
				// （0.65），保证 14px 时间副文对白底 ≥4.5:1；不再用 0.45 第三级色。
				body := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				body.Children(func() {
					if it.Description != "" {
						ui.Text(it.Description).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize))
					}
				})
			})
		}
		// 待办节点：主色 loading 图标 + 次要色文字（antd pending）。
		if cfg.pending != "" {
			row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Stretch), style.Gap(t.Space(4)))
			row.Children(func() {
				left := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				left.Children(func() {})
				rail := ui.Column().Style(style.Width(timelineDotSizeDIP), style.Align(style.Center))
				rail.Children(func() {
					pend := Icon(IconLoading, IconSizeDIP(timelinePendingIconDIP), IconColor(t.Accent))
					if spin != nil {
						pend.Style(style.Rotate(func() float32 { return spin.Get() * 360 }))
					}
				})
				body := ui.Column().Style(style.Grow(1), style.Padding(0, 0, t.Space(5), 0))
				body.Children(func() {
					ui.Text(cfg.pending).Style(style.TextColor(t.TextMuted), style.FontSize(t.FontSize))
				})
			})
		}
	})
	return el
}

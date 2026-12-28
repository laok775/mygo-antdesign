package antmobile

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Rate / Slider / Stepper（antd-mobile v5.43.0 换肤，docs/design/16 §6.5）。
//
// Rate：星 24px（padding 3px、antd 原生 Star SVG 路径 42×40，每星盒 31.2×30）、
// 选中 antd-mobile Yellow（--adm-color-yellow #ff9f18）、未选中 Border 灰；
// allowHalf 时左半叠加同形星（50% 裁切）。
// Slider：容器 padding 5px 14px，轨道 3px FillContent 圆角 3、填充主色、
// thumb 28px 白底圆 + 阴影 0 2px 5px rgba(0,0,0,.12) + 12px 三竖条图标；
// 禁用填充叠白 60%、图标 40% 透明、阴影减半。
// Stepper：100×28（44 输入 + 2×28 按钮）、无边框、圆角 2px、溢出裁切；
// 按钮 FillContent 底、Primary 15px 图标（边界/禁用变 Weak）、按压 8% 黑叠层；
// 中间 2px 透明左右边隔开，输入 FillContent 底、13px 居中。

// ---------- Rate ----------

// RateOption 定制评分。
type RateOption func(*rateConfig)

type rateConfig struct {
	max       int
	allowHalf bool
	clearable bool
	disabled  bool
	readOnly  bool
	onChange  func()
	label     string
	icon      string
}

// RateCount 星标个数（默认 5）。
func RateCount(n int) RateOption { return func(c *rateConfig) { c.max = n } }

// RateAllowHalf 允许半星（值信号用 *ui.Signal[float64] 保存 x.5）。
func RateAllowHalf(b bool) RateOption { return func(c *rateConfig) { c.allowHalf = b } }

// RateClearable 再点当前星清零（antd-mobile 默认开启）。
func RateClearable(b bool) RateOption { return func(c *rateConfig) { c.clearable = b } }

// RateDisabled 禁用。
func RateDisabled(b bool) RateOption { return func(c *rateConfig) { c.disabled = b } }

// RateReadOnly 只读评分（对应 antd-mobile readOnly，默认 false）：不可点击/拖动/
// 键盘改值，但仍可聚焦、保留当前分值、读屏 Range/Value/ReadOnly 语义与正常颜色；
// 区别于 RateDisabled 的 Disabled 语义与不可聚焦。
func RateReadOnly(b bool) RateOption { return func(c *rateConfig) { c.readOnly = b } }

// RateOnChange 评分变化回调。
func RateOnChange(fn func()) RateOption { return func(c *rateConfig) { c.onChange = fn } }

// RateAriaLabel 无障碍朗读名。
func RateAriaLabel(label string) RateOption { return func(c *rateConfig) { c.label = label } }

// RateIcon 自定义评分图形（SVG 源码常量，对应 antd-mobile Rate character，但
// 本地只收 SVG 字符串）。空串或解析失败回落默认星形；非空按24×24等内容居中
// 放入既有星盒，保留选中 Yellow/未选 Border 色、半星裁剪、300ms 颜色动画、
// 点击/键盘/读屏与整体布局尺寸；不提供 inactiveIcon 或单独颜色/尺寸开关。
func RateIcon(svg string) RateOption {
	return func(c *rateConfig) { c.icon = svg }
}

// rateValue 是 Rate 值信号的元素类型：int 用于整星，float64 可保存半星。
type rateValue interface {
	~int | ~float64
}

// antd-mobile rate/star.js 原形 SVG（42×40）。
const rateStarSVG = `<svg viewBox="0 0 42 40" xmlns="http://www.w3.org/2000/svg"><path d="m21 34-10.52 5.53a2 2 0 0 1-2.902-2.108l2.01-11.714-8.511-8.296a2 2 0 0 1 1.108-3.411l11.762-1.71 5.26-10.657a2 2 0 0 1 3.586 0l5.26 10.658L39.815 14a2 2 0 0 1 1.108 3.411l-8.51 8.296 2.009 11.714a2 2 0 0 1-2.902 2.109L21 34Z" fill="currentColor" fill-rule="evenodd"/></svg>`

// rateStarGeometry 常量：星字号 24、padding 0.125em=3、SVG 42×40 宽高比。
const (
	rateStarSize = float32(24)
	rateStarPad  = float32(3)
	rateStarImgW = rateStarSize * 42.0 / 40.0 // 25.2
	rateStarBoxW = rateStarImgW + 2*rateStarPad
	rateStarBoxH = rateStarSize + 2*rateStarPad
)

// Rate 受控评分（整星值 *ui.Signal[int]）：
//
//	v := ui.NewSignal(0)
//	antmobile.Rate(v, antmobile.RateCount(5))
func Rate(value *ui.Signal[int], opts ...RateOption) ui.Element {
	return rateOf(value, opts...)
}

// RateFloat 半星评分（*ui.Signal[float64]；配合 RateAllowHalf 使用）。
func RateFloat(value *ui.Signal[float64], opts ...RateOption) ui.Element {
	return rateOf(value, opts...)
}

func rateOf[T rateValue](value *ui.Signal[T], opts ...RateOption) ui.Element {
	if value == nil {
		panic("antmobile.Rate: value signal must not be nil")
	}
	cfg := rateConfig{max: 5, clearable: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.max <= 0 {
		cfg.max = 5
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	starSVG, _ := parseSVG(rateStarSVG)
	starImgW := rateStarImgW
	starPadX := rateStarPad
	if cfg.icon != "" {
		if svg, ok := parseSVG(cfg.icon); ok {
			starSVG = svg
			starImgW = rateStarSize
			starPadX = (rateStarBoxW - rateStarSize) / 2
		}
	}
	get := func() float64 { return float64(value.Get()) }
	apply := func(v float64) {
		v = math.Max(0, math.Min(float64(cfg.max), v))
		// 先按信号元素类型 T 转换（int 信号会截断 x.5），再与当前值比较：
		// 否则 int 信号 + RateAllowHalf 点半星/按 0.5 步进时，值没变却每次都
		// 触发 OnChange（apply(2.5) → Set(2)，仍 ≠ get()=2）。
		converted := T(v)
		if converted == value.Peek() {
			return
		}
		value.Set(converted)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}
	bound := func(x float32) float64 {
		w := rateStarBoxW * float32(cfg.max)
		if w <= 0 {
			return 0
		}
		raw := float64(x/w) * float64(cfg.max)
		if raw < 0 {
			raw = 0
		}
		if raw > float64(cfg.max) {
			raw = float64(cfg.max)
		}
		var v float64
		if cfg.allowHalf {
			v = math.Ceil(raw*2) / 2
		} else {
			v = math.Ceil(raw)
		}
		return math.Max(0, math.Min(float64(cfg.max), v))
	}
	anim := ui.Animation{Duration: 300 * time.Millisecond, Ease: easeCSS}
	colorFor := func(active bool) s.Color {
		if active {
			return tok.Yellow
		}
		return tok.Border
	}
	root := ui.Row().Style(
		s.Width(rateStarBoxW*float32(cfg.max)),
		s.Height(rateStarBoxH),
		s.Shrink(0),
		s.AlignSelf(s.Start),
		s.Align(s.Center),
	)
	if cfg.label != "" {
		root.Label(cfg.label)
	} else {
		// 未显式给朗读名时用 Locale.RatingStarsFormat 的默认名（如「5 星」），
		// 避免 slider 以无名控件暴露给读屏。
		root.Label(fmt.Sprintf(loc().RatingStarsFormat, cfg.max))
	}
	// 读屏语义：slider（0..max，当前分值，步长 1 / 0.5）；方向键 / Home / End
	// 调整，clearable 时 Backspace 清零。指针点击 / 拖动逻辑保持不变。
	rateStep := float64(1)
	if cfg.allowHalf {
		rateStep = 0.5
	}
	root.Role(ui.RoleSlider).
		Range(0, float64(cfg.max), get).
		Step(rateStep).
		Value(func() string { return strconv.FormatFloat(get(), 'f', -1, 64) }).
		AccessDisabled(cfg.disabled)
	if cfg.readOnly {
		root.ReadOnly(true)
	}
	if !cfg.disabled {
		root.Focusable()
	}
	if !cfg.disabled && !cfg.readOnly {
		root.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyRight, ui.KeyUp:
				apply(math.Min(float64(cfg.max), get()+rateStep))
				return true
			case ui.KeyLeft, ui.KeyDown:
				apply(math.Max(0, get()-rateStep))
				return true
			case ui.KeyHome:
				apply(0)
				return true
			case ui.KeyEnd:
				apply(float64(cfg.max))
				return true
			case ui.KeyBackspace:
				if cfg.clearable {
					apply(0)
					return true
				}
			}
			return false
		})
		var pressing bool
		var moved bool
		var pressX float32
		var pressVal float64
		root.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button != 0 {
					return
				}
				pressing = true
				moved = false
				pressX = ev.X
				pressVal = get()
			case ui.PointerMove:
				if !pressing {
					return
				}
				if !moved && math.Abs(float64(ev.X-pressX)) > 4 {
					moved = true
				}
				if moved {
					apply(bound(ev.X))
				}
			case ui.PointerRelease, ui.PointerCancel:
				if !pressing {
					return
				}
				pressing = false
				if !moved && ev.Kind == ui.PointerRelease {
					v := bound(ev.X)
					if cfg.clearable && v == pressVal {
						if pressVal != 0 {
							apply(0)
						}
					} else {
						apply(v)
					}
				}
			}
		})
	} else if cfg.disabled {
		root.Disabled(true).DimDisabled(false)
	}
	root.Children(func() {
		for i := 0; i < cfg.max; i++ {
			star := float64(i + 1)
			halfVal := float64(i) + 0.5
			box := ui.Box().Style(
				s.Position(s.Relative),
				s.Width(rateStarBoxW),
				s.Height(rateStarBoxH),
				s.Shrink(0),
			)
			box.Children(func() {
				renderStar := func(active func() bool, half bool) {
					var layer ui.Element
					if half {
						layer = ui.Box().Style(
							s.Position(s.Absolute),
							s.Left(0), s.Top(0),
							s.Width(rateStarBoxW*0.5), s.Height(rateStarBoxH),
							s.Padding(rateStarPad, 0, rateStarPad, starPadX),
							s.Overflow(s.Clip),
						)
					} else {
						layer = ui.Box().Style(
							s.Width(rateStarBoxW), s.Height(rateStarBoxH),
							s.Padding(rateStarPad, starPadX),
						)
					}
					layer.Children(func() {
						if starSVG == nil {
							return
						}
						ui.Image(starSVG).Style(
							s.Width(starImgW), s.Height(rateStarSize),
							s.Dynamic(func() s.Attr {
								if active() {
									return s.TextColor(colorFor(true))
								}
								return s.TextColor(colorFor(false))
							}),
							ui.Animate(&ui.Transition{Animation: anim, Colors: true}),
						)
					})
				}
				renderStar(func() bool { return get() >= star }, false)
				if cfg.allowHalf {
					renderStar(func() bool { return get() >= halfVal }, true)
				}
			})
		}
	})
	return root
}

// ---------- Slider ----------

// SliderOption 定制滑块。
type SliderOption func(*sliderConfig)

type sliderConfig struct {
	lo              float64
	hi              float64
	hasRange        bool
	step            float64
	disabled        bool
	onChange        func()
	onAfter         func()
	label           string
	ticks           bool
	fillColor       s.Color
	marks           map[float64]string
	popover         bool
	residentPopover bool
	popoverFormat   func(value float64) string
}

// SliderRange 滑块取值区间（默认 0–100）。
func SliderRange(lo, hi float64) SliderOption {
	return func(c *sliderConfig) { c.lo, c.hi, c.hasRange = lo, hi, true }
}

// SliderStep 步长（默认 1，与 antd-mobile 一致；0 = 连续）。无有效
// SliderMarks 时按步长吸附（0 为连续），并作为读屏 Step（>0 时）；
// 存在有效 marks 时按上游 pointList 语义由 marks 键替换取值点，Step
// 不再参与吸附/键盘取值（>0 时仍作为读屏 Step 元数据）。
func SliderStep(step float64) SliderOption { return func(c *sliderConfig) { c.step = step } }

// SliderDisabled 禁用。
func SliderDisabled(b bool) SliderOption { return func(c *sliderConfig) { c.disabled = b } }

// SliderOnChange 值变化回调。
func SliderOnChange(fn func()) SliderOption { return func(c *sliderConfig) { c.onChange = fn } }

// SliderOnAfterChange 滑块一次指针交互结束后的回调（对应 antd-mobile Slider
// onAfterChange；本地无参数，从信号读取值）。主按钮在滑块上按下后，同一次
// 指针手势释放时调用一次，覆盖轨道点击/拖动松手（即使值未变化也调用）；
// PointerCancel 清除手势、不调用。不消费事件、不改拖动/值/OnChange/键盘；
// 程序 Set、键盘和辅助技术步进不触发。nil 不挂 OnPointer。
func SliderOnAfterChange(fn func()) SliderOption {
	return func(c *sliderConfig) { c.onAfter = fn }
}

// SliderAriaLabel 无障碍朗读名。
func SliderAriaLabel(label string) SliderOption { return func(c *sliderConfig) { c.label = label } }

// SliderTicks 显示轨道刻度点（antd-mobile Slider ticks，默认 false）。
// 无有效 marks 时，点在区间内按步长含端点等距分布；仅在 step>0、区间
// 有效且点数不超过1001时显示。存在有效 SliderMarks 时按上游 pointList
// 语义，刻度点改画在 marks 键上（不再按步长分布，由 ticks 开关控制是否
// 画点）。≤当前值的点为 fill 色（默认 Primary），其余为 FillContent。
// ticks 本身不改变吸附/拖动/键盘/信号；marks 则按 SliderMarks 的吸附
// 语义参与取值。
func SliderTicks(b bool) SliderOption { return func(c *sliderConfig) { c.ticks = b } }

// SliderFillColor 覆盖填充/激活刻度/thumb 图标色（antd-mobile Slider --fill-color，
// 默认主题 Primary）。零值回落默认；轨道与未激活刻度仍用 FillContent。
func SliderFillColor(c s.Color) SliderOption { return func(cfg *sliderConfig) { cfg.fillColor = c } }

// sliderMarksMax 是 SliderMarks 每次绘制保留的标注上限（按键值升序取前
// sliderMarksMax 个），避免极大 map 拖慢绘制；超出上限的高值标注被省略。
const sliderMarksMax = 100

// sliderMark 是一个已校验、排序好的标注绘制项；pos 为 [0,1] 区间比例。
type sliderMark struct {
	value float64
	pos   float32
	text  string
}

// sliderMarksFor 过滤并规范化 marks：忽略空文案、NaN/±Inf 与区间外键值，
// 按键值升序排序，最多保留 sliderMarksMax 个。区间无效（hi<=lo 或非有限）
// 时返回 nil。
func sliderMarksFor(marks map[float64]string, lo, hi float64) []sliderMark {
	if len(marks) == 0 || !(hi > lo) || math.IsNaN(lo) || math.IsInf(lo, 0) || math.IsNaN(hi) || math.IsInf(hi, 0) {
		return nil
	}
	keys := make([]float64, 0, len(marks))
	for v, text := range marks {
		if text == "" || math.IsNaN(v) || math.IsInf(v, 0) || v < lo || v > hi {
			continue
		}
		keys = append(keys, v)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Float64s(keys)
	if len(keys) > sliderMarksMax {
		keys = keys[:sliderMarksMax]
	}
	out := make([]sliderMark, len(keys))
	for i, v := range keys {
		out[i] = sliderMark{value: v, pos: float32((v - lo) / (hi - lo)), text: marks[v]}
	}
	return out
}

// sliderNearestMark returns the mark nearest to v using antd-mobile's
// nearest(): candidates are scanned in ascending order and a later candidate
// replaces the earlier one unless the earlier is strictly closer, so an
// equidistant value picks the larger mark. marks must be non-empty and sorted.
func sliderNearestMark(marks []sliderMark, v float64) sliderMark {
	best := 0
	for i := 1; i < len(marks); i++ {
		if math.Abs(marks[best].value-v) < math.Abs(marks[i].value-v) {
			continue
		}
		best = i
	}
	return marks[best]
}

// sliderNearestMarkIndex is sliderNearestMark's index in marks.
func sliderNearestMarkIndex(marks []sliderMark, v float64) int {
	best := 0
	for i := 1; i < len(marks); i++ {
		if math.Abs(marks[best].value-v) < math.Abs(marks[i].value-v) {
			continue
		}
		best = i
	}
	return best
}

// SliderMarks 在轨道下方绘制关键刻度文字（对应 antd-mobile Slider marks）：
// 键为取值、值为文案；文字按区间比例居中对齐到轨道，再水平夹在轨道内
// （两端不溢出控件），过长文案单行省略。区间外键值、空文案与 NaN/±Inf
// 键忽略；0 个有效标注时不占高度、不绘制。激活态（当前值 >= 标注值）用
// 填充色（同 SliderTicks，受 SliderFillColor 覆盖），其余用主题 Text；
// 禁用时整行文字按上游透明度 0.4 绘制。为容纳文字行，存在有效 marks 时
// 控件高度由 29 增至 50，无 marks 时保持旧高度。
//
// 存在有效 marks 时按上游 pointList 语义参与取值（是交互吸附点，不再
// 只是装饰）：
//   - 指针点击轨道与拖动以指针位置对应的区间值取最近 marks 键（与上游
//     getValueByPosition / nearest 一致；等距取较大值；区间夹到 lo..hi
//     后吸附）。不额外包含 lo/hi 端点：只有 marks 键能作为写回值；只有
//     1 个 mark 时所有指针位置都取该键。
//   - 键盘（本地 SliderBase 键盘扩展；上游 slider.js 没有键盘 handler）
//     在 marks 键之间移动：当前值恰为某 mark 时 ←/↓ 到前一个 mark、
//     →/↑ 到后一个 mark（到两端停住）；当前值不在 marks 时，方向键先
//     跳到最近 mark（同上游 nearest，等距取较大值），之后再按键才移到
//     相邻 mark；Home/End 跳到首个/最后一个 mark（不额外用 lo/hi）。
//     辅助技术的 increment/decrement 经同方向键路径，每次移动一个 mark。
//   - SliderStep 在有效 marks 时不再约束取值（marks 键可为非 step 对齐
//     值）；step=0 时同样按 marks 吸附。>0 的 Step 仍作为读屏 Step 元数据。
//   - 与 SliderTicks 同时使用时，按上游 slider.js:Ticks.points=pointList，
//     轨道刻度点画在 marks 键上，而不是 Step 点列；marks 文字仍在下方独立
//     一行。marks 自身不画轨道点，需 SliderTicks(true) 才显示点。
//   - 程序 Set 不被吸附：信号保留设定值，thumb/填充/激活态按该值显示
//     （当前值可不在 marks 上）。OnChange 仅在交互实际改值（新旧值不同）
//     时触发；OnAfterChange 仍按既有规则在指针释放时一次。禁用时无指针/
//     键盘交互，marks 仍按 0.4 透明度绘制。
//
// 无效 marks（全部被过滤）回退到旧的 Step/键盘/读屏行为与高度 29；sliderMarksFor
// 最多保留按键值升序的前 100 个。读屏不暴露这些自绘标注，marks 也不改变
// Slider 既有的 Role/Range/Step/Focusable/Now 元数据。不提供自定义标注文字
// 颜色；上游 marks.js 的 -text-active 类在发布 CSS 中没有对应规则，本地按
// 激活态填充色呈现（若需完全无色差可视为本地增强）。
func SliderMarks(marks map[float64]string) SliderOption {
	return func(c *sliderConfig) { c.marks = marks }
}

// SliderPopover 控制拖动/点按数值气泡（对应 antd-mobile Slider popover，
// 上游默认 false，本地同样默认 false 以保持旧画面）。只有 true 时气泡
// 才可能显示；SliderResidentPopover 不能单独启用气泡。true 且未开常驻
// 时，主指针按下或拖动期间在 thumb 上方显示当前值气泡，释放或 PointerCancel
// 隐藏；在轨道上点按（按下）同样显示，松手隐藏。气泡只在拖动/按下期间
// 出现，键盘步进与程序 Set 不显示（常驻显示需同时 SliderPopover(true)
// 与 SliderResidentPopover(true)）。禁用时不显示且不改变交互（常驻+popover
// 的禁用组合例外：与上游 visible=residentPopover||dragging 一致，常驻仍
// 绘制；此时无拖动/改值）。气泡位于深色（rgba(0,0,0,.75)）圆角 RadiusM + 白字
// + 8px 箭头、无阴影（上游 Slider 的 mode='dark'），水平跟随 thumb 并夹
// 在控件左右边界内，垂直在 thumb/轨道上方 12px（加 8px 箭头）；纯绘制，
// 不参与布局、不拦截指针、不改值/事件/OnChange/OnAfterChange，无动画与
// timer。注意：气泡画在控件自身布局盒上方，需要父容器不设 Overflow Clip
// 并留有上方空间，否则会被父容器裁切（本地不为气泡撑高布局，故不预留）。
// 气泡文字默认同 Stepper 数值格式（整数省略小数位、小数用最短十进制），
// 可用 SliderPopoverFormat 覆盖；不支持返回 ui.Element 的节点内容。
func SliderPopover(b bool) SliderOption {
	return func(c *sliderConfig) { c.popover = b }
}

// SliderResidentPopover 控制数值气泡是否常驻显示（对应 antd-mobile Slider
// residentPopover，上游默认 false）。它只控制 popover 气泡的显隐，不启用
// 气泡：与上游 thumb.js 一致，只有 SliderPopover(true) 时才渲染气泡节点；
// 单独 SliderResidentPopover(true)、或 SliderPopover(false)+Resident(true)
// 都不显示气泡。同时 SliderPopover(true) 时，无论是否交互都显示当前值气泡，
// 初始渲染、值变化、键盘步进与程序 Set 都跟随 thumb；禁用时仍显示（同上游
// visible = residentPopover || dragging，禁用不启动拖动但常驻为真）。同样
// 纯绘制、无布局占位、不拦截指针、无动画/timer。
func SliderResidentPopover(b bool) SliderOption {
	return func(c *sliderConfig) { c.residentPopover = b }
}

// SliderPopoverFormat 覆盖气泡文字格式（对应 antd-mobile popover 函数形式，
// 本地收 float64 -> string，不支持返回节点，且不单独启用气泡：必须同时
// SliderPopover(true)（或再配 Resident）才有气泡，单独传 format/nil 不显示
// 气泡；这是与上游函数形式 popover 会自带内容节点的本地差异）。仅影响
// 气泡文字；nil 恢复默认格式（同 Stepper：整数省略小数、小数用最短十进制）。
// 返回空串时仍按气泡最小宽度绘制空白；过长文字单行省略以不超出控件。
func SliderPopoverFormat(fn func(value float64) string) SliderOption {
	return func(c *sliderConfig) { c.popoverFormat = fn }
}

// Slider 受控滑块（值由信号绑定，范围走 Option）：
//
//	v := ui.NewSignal(50.0)
//	antmobile.Slider(v, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
func Slider(value *ui.Signal[float64], opts ...SliderOption) ui.Element {
	if value == nil {
		panic("antmobile.Slider: value signal must not be nil")
	}
	cfg := sliderConfig{step: 1}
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
	fillColor := cfg.fillColor
	if fillColor == (s.Color{}) {
		fillColor = tok.Primary
	}
	lo, hi := float64(0), float64(100)
	if cfg.hasRange {
		lo, hi = cfg.lo, cfg.hi
	}
	type sliderTick struct {
		value float64
		pos   float32
	}
	marks := sliderMarksFor(cfg.marks, lo, hi)
	var ticks []sliderTick
	if len(marks) > 0 {
		// 上游 pointList：有 marks 时 ticks 也取 marks 键（替换 step 点列）。
		if cfg.ticks {
			ticks = make([]sliderTick, 0, len(marks))
			for _, m := range marks {
				ticks = append(ticks, sliderTick{value: m.value, pos: m.pos})
			}
		}
	} else if cfg.ticks && hi > lo && cfg.step > 0 && !math.IsNaN(hi) && !math.IsInf(hi, 0) && !math.IsNaN(lo) && !math.IsInf(lo, 0) {
		count := math.Floor((hi-lo)/cfg.step + 1e-9)
		if count >= 0 && count <= 1000 {
			ticks = make([]sliderTick, 0, int(count)+1)
			for i := 0; i <= int(count); i++ {
				v := lo + float64(i)*cfg.step
				ticks = append(ticks, sliderTick{value: v, pos: float32((v - lo) / (hi - lo))})
			}
		}
	}
	var el ui.Element
	if len(marks) > 0 {
		// 有有效 marks 时自建滑块交互：上游 getValueByPosition 以 pointList
		// （marks 键）为吸附候选，不再按 Step 取整；这里保留本地 SliderBase
		// 的 Role/Range/Step/Focusable/读屏 Now、指针绝对定位与键盘模型。
		if cfg.step < 0 {
			panic("antmobile.Slider: SliderStep must not be negative")
		}
		el = ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Range(lo, hi, value).
			DragAxis(s.Horizontal)
		if cfg.step > 0 {
			el = el.Step(cfg.step)
		}
		setMark := func(target float64) {
			if value.Peek() == target {
				return
			}
			value.Set(target)
			el.SetChanged()
		}
		el.OnPointer(func(ev ui.PointerEvent) {
			if cfg.disabled {
				return
			}
			if (ev.Kind != ui.PointerPress && ev.Kind != ui.PointerMove) || ev.Button != 0 {
				return
			}
			contentW := el.Bounds().W - 28
			if contentW < 1 {
				contentW = 1
			}
			f := (ev.X - 14) / contentW
			if ui.Current().Direction() == ui.RightToLeft {
				f = 1 - f
			}
			if f < 0 {
				f = 0
			} else if f > 1 {
				f = 1
			}
			target := lo + float64(f)*(hi-lo)
			setMark(sliderNearestMark(marks, target).value)
		})
		el.OnKey(func(k ui.KeyEvent) bool {
			if cfg.disabled || k.Mods != 0 {
				return false
			}
			key := k.Key
			if ui.Current().Direction() == ui.RightToLeft {
				switch key {
				case ui.KeyLeft:
					key = ui.KeyRight
				case ui.KeyRight:
					key = ui.KeyLeft
				}
			}
			cur := value.Peek()
			idx := sliderNearestMarkIndex(marks, cur)
			exact := cur == marks[idx].value
			switch key {
			case ui.KeyLeft, ui.KeyDown:
				if exact && idx > 0 {
					idx--
				}
			case ui.KeyRight, ui.KeyUp:
				if exact && idx < len(marks)-1 {
					idx++
				}
			case ui.KeyHome:
				idx = 0
			case ui.KeyEnd:
				idx = len(marks) - 1
			default:
				return false
			}
			setMark(marks[idx].value)
			return true
		})
	} else {
		el = ui.SliderBase(value, lo, hi, ui.SliderOptions{Step: cfg.step})
	}
	height := dip29
	if len(marks) > 0 {
		// 上游 mark 行：margin-top 10px + 高 11px；轨道容器底部 8、容器
		// 下内边距 5 保持不变，故总高 29 + 10 + 11 = 50。
		height = dip29 + dip10 + dip11
	}
	el.Style(
		s.Height(height),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Padding(dip5, dip14),
	)
	// pressing 只记录主指针在本控件上的按下/拖动（用于 SliderPopover）；
	// 释放/Cancel 清零，不消费事件、不写信号、不启 timer。
	pressing := false
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		// 内容区：padding 5px 14px 内，轨道容器上下 8px，轨道高 3px。
		x0 := r.X + 14
		w := r.W - 28
		if w < 0 {
			w = 0
		}
		trackY := r.Y + 5 + 8
		const trackH = float32(3)
		f := float32(0)
		if hi > lo {
			f = float32(math.Max(0, math.Min(1, (value.Peek()-lo)/(hi-lo))))
		}
		track := ui.Rect{X: x0, Y: trackY, W: w, H: trackH}
		p.Fill(track, tok.FillContent, 3)
		fillW := w * f
		if fillW > 0 {
			fill := ui.Rect{X: x0, Y: trackY, W: fillW, H: trackH}
			p.Fill(fill, fillColor, 3)
			if cfg.disabled {
				p.Fill(fill, pureWhite.Alpha(0.6), 3)
			}
		}
		// 刻度点：7×7 圆点中心与3px轨道中线对齐（antd-mobile ticks top:-2/margin-left:-3）。
		for _, t := range ticks {
			tcx := x0 + w*t.pos
			tr := ui.Rect{X: tcx - 3.5, Y: trackY + trackH/2 - 3.5, W: 7, H: 7}
			tc := tok.FillContent
			active := t.value <= value.Peek()
			if active {
				tc = fillColor
			}
			p.Fill(tr, tc, 3.5)
			if cfg.disabled && active {
				p.Fill(tr, pureWhite.Alpha(0.6), 3.5)
			}
		}
		// 标注文字：轨道容器下方另起一行（margin-top 10、高 11），按区间
		// 比例居中后夹在轨道范围内；单行省略避免超宽。激活用填充色，非激活
		// 用主题 Text，禁用按上游整行 0.4 透明度。
		if len(marks) > 0 {
			markY := trackY + trackH + dip8 + dip10
			markStyle := s.Of(s.FontSize(tok.FontSize(3)), s.MaxLines(1))
			for _, m := range marks {
				line := p.ShapeText(m.text, markStyle, w)
				if line == nil {
					continue
				}
				mx := clampFinite(x0+w*m.pos-line.Width/2, x0, x0+w-line.Width)
				mc := tok.Text
				if m.value <= value.Peek() {
					mc = fillColor
				}
				if cfg.disabled {
					mc = mc.Alpha(0.4)
				}
				p.Text(line, mx, markY, mc)
			}
		}
		cx := x0 + w*f
		cy := trackY + trackH/2
		thumb := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
		shadowAlpha := float32(0.12)
		if cfg.disabled {
			shadowAlpha = 0.06
		}
		p.Shadow(thumb, 14, 0, 2, 5, 0, overlayBlack(shadowAlpha))
		p.Fill(thumb, tok.TextLightSolid, 14)
		// 12×12 ThumbIcon（24 viewBox：三根圆角竖条，scale 0.5）。
		iconColor := fillColor
		if cfg.disabled {
			iconColor = fillColor.Alpha(0.4)
		}
		ix, iy := cx-6, cy-6
		p.Fill(ui.Rect{X: ix + 5, Y: iy, W: 2, H: 12}, iconColor, 1)
		p.Fill(ui.Rect{X: ix, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
		p.Fill(ui.Rect{X: ix + 10, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
		// 数值气泡：popover 为真时，常驻或主指针按下/拖动期间显示（上游
		// thumb.js 只有 popover 有内容节点时才渲染气泡，resident 只控制
		// visible）。跟随 thumb
		// 水平中心并夹在控件左右边界内；气泡底边在 thumb 顶上方 12px，
		// 8px 箭头向下指向 thumb（同上游 Popover placement=top、offset 12、
		// mode=dark、arrow-size 8）。纯绘制，不改布局/命中。
		if cfg.popover && (cfg.residentPopover || (pressing && !cfg.disabled)) {
			text := formatStepper(value.Peek())
			if cfg.popoverFormat != nil {
				text = cfg.popoverFormat(value.Peek())
			}
			padX, padY := dip12, dip8
			innerLimit := r.W - 2*padX
			if innerLimit < 1 {
				innerLimit = 1
			}
			line := p.ShapeText(text, s.Of(s.FontSize(tok.FontSize(7)), s.MaxLines(1)), innerLimit)
			textW, textH := float32(0), tok.FontSize(7)
			if line != nil {
				textW = line.Width
				if line.Height > 0 {
					textH = line.Height
				}
			}
			bubbleW := textW + 2*padX
			if bubbleW < dip32 {
				bubbleW = dip32
			}
			if bubbleW > r.W {
				bubbleW = r.W
			}
			bubbleH := textH + 2*padY
			fc := clampFinite(f, 0, 1)
			anchorX := x0 + w*fc
			bubbleX := clampFinite(anchorX-bubbleW/2, r.X, r.X+r.W-bubbleW)
			bubbleY := cy - 14 - dip12 - bubbleH
			bubble := ui.Rect{X: bubbleX, Y: bubbleY, W: bubbleW, H: bubbleH}
			popBG := overlayBlack(0.75)
			p.Fill(bubble, popBG, tok.RadiusM)
			// 箭头同 antd-mobile arrow.js 外形（0.5 倍），沿 thumb 中心夹在
			// 气泡边内 12px，与上游 Arrow middleware padding 12 一致。
			drawMobilePopoverArrow(p, bubble, ui.Rect{X: anchorX - 14, Y: cy - 14, W: 28, H: 28}, ui.SideTop, popBG)
			if line != nil {
				p.Text(line, bubble.X+(bubble.W-textW)/2, bubble.Y+(bubble.H-textH)/2, tok.TextLightSolid)
			}
		}
	})
	ui.Effect(func() {
		value.Get()
		el.Repaint()
	})
	el.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.label != "" {
		el.Label(cfg.label)
	}
	if cfg.onChange != nil {
		el.OnChange(cfg.onChange)
	}
	if cfg.onAfter != nil {
		active := false
		el.OnPointer(func(ev ui.PointerEvent) {
			if cfg.disabled {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				active = ev.Button == 0
			case ui.PointerRelease:
				if active {
					active = false
					cfg.onAfter()
				}
			case ui.PointerCancel:
				active = false
			}
		})
	}
	if cfg.popover && !cfg.residentPopover {
		el.OnPointer(func(ev ui.PointerEvent) {
			if cfg.disabled {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 && !pressing {
					pressing = true
					el.Repaint()
				}
			case ui.PointerRelease, ui.PointerCancel:
				if pressing {
					pressing = false
					el.Repaint()
				}
			}
		})
	}
	return el
}

// ---------- Stepper ----------

// StepperOption 定制步进器。
type StepperOption func(*stepperConfig)

type stepperConfig struct {
	min           float64
	max           float64
	hasMax        bool
	step          float64
	digits        int
	formatter     func(float64) string
	parser        func(string) float64
	onFocus       func()
	onBlur        func()
	disabled      bool
	inputReadOnly bool
	onChange      func()
	label         string
}

// StepperRange 取值区间（未设置时下界 0、无上界；max 仅在设置后生效）。
func StepperRange(lo, hi float64) StepperOption {
	return func(c *stepperConfig) { c.min, c.max, c.hasMax = lo, hi, true }
}

// StepperStep 步长（默认 1）。
func StepperStep(step float64) StepperOption { return func(c *stepperConfig) { c.step = step } }

// StepperDigits 固定小数位数（对应 antd-mobile digits，默认未设置 = -1）。
// n>=0 时未聚焦显示固定 n 位小数；聚焦显示原始数值（不补零），失焦或按钮/键盘
// 步进后重新格式化；提交与步进会先按既有范围/步长归一化，再取整到 n 位小数且
// 仍受 min/max 钳制。n<0 等价未设置，保持旧格式与不取整；不改控件外观/尺寸/
// 焦点、disabled、inputReadOnly、OnChange 形态或其它 Stepper Option。
func StepperDigits(n int) StepperOption { return func(c *stepperConfig) { c.digits = n } }

// StepperFormatter 自定义数值展示（对应 antd-mobile formatter；本地只收
// float64 → string，不传 nil 可选值）。未聚焦时替换默认/StepperDigits 的显示；
// 聚焦时仍显示原始数值，失焦/按钮/键盘步进后再次调用；digits 的取整仍作用于
// 提交的数值（formatter 只控制显示文字，不改变信号/解析/步长/范围/OnChange）。
// nil 恢复默认显示；返回空串会显示为空。
func StepperFormatter(fn func(value float64) string) StepperOption {
	return func(c *stepperConfig) { c.formatter = fn }
}

// StepperParser 自定义输入解析（对应 antd-mobile parser；本地只收去首尾空白后
// 的非空文本）。非 nil 时替代默认 ParseFloat 把键入文本转成 float64；返回 NaN/
// Inf 不提交且不改信号，合法值仍走既有范围/步长/精度归一与 OnChange。不改变
// 聚焦文本、默认显示、按钮/键盘步进或 formatter；nil 恢复默认解析。
func StepperParser(fn func(text string) float64) StepperOption {
	return func(c *stepperConfig) { c.parser = fn }
}

// StepperOnFocus 输入框获得焦点时回调（对应 antd-mobile Stepper 继承的
// onFocus，本地无事件对象）。仅在真实焦点进入时触发：内部先设置聚焦状态并
// 在 digits/formatter 有效时切回原始数值，再调用本回调；不改值/范围/步长/
// OnChange；程序 Set 不触发，已聚焦时再次 Focus 由引擎过滤不重复回调。
func StepperOnFocus(fn func()) StepperOption { return func(c *stepperConfig) { c.onFocus = fn } }

// StepperOnBlur 输入框失去焦点时回调（对应 antd-mobile Stepper 继承的 onBlur，
// 本地无事件对象）。仅在真实焦点离开时触发：内部先退出聚焦状态并回写
// formatter/digits/默认显示，再调用本回调；不改值/OnChange；失焦后再次点击
// 外部不重复回调（由真实焦点切换驱动）。
func StepperOnBlur(fn func()) StepperOption { return func(c *stepperConfig) { c.onBlur = fn } }

// StepperDisabled 禁用。
func StepperDisabled(b bool) StepperOption { return func(c *stepperConfig) { c.disabled = b } }

// StepperInputReadOnly 输入框只读（对应 antd-mobile inputReadOnly，默认 false）。
// true 时不接受输入框键入，也停用本地既有 OnKey 上下/Home/End 步进；+/- 按钮、
// 范围/步长/OnChange、焦点/读屏与既有视觉保持，区别于 StepperDisabled 的整组禁用/淡化。
func StepperInputReadOnly(b bool) StepperOption {
	return func(c *stepperConfig) { c.inputReadOnly = b }
}

// StepperOnChange 值变化回调。
func StepperOnChange(fn func()) StepperOption { return func(c *stepperConfig) { c.onChange = fn } }

// StepperAriaLabel 无障碍朗读名。
func StepperAriaLabel(label string) StepperOption { return func(c *stepperConfig) { c.label = label } }

// stepperHeight 步进器高度（antd-mobile 组件基准 28px）。
const stepperHeight = float32(28)

// Stepper 受控步进器（值由信号绑定；antd-mobile 的「− 值 +」外观）：
//
//	v := ui.NewSignal(1.0)
//	antmobile.Stepper(v, antmobile.StepperRange(0, 10), antmobile.StepperStep(1))
func Stepper(value *ui.Signal[float64], opts ...StepperOption) ui.Element {
	if value == nil {
		panic("antmobile.Stepper: value signal must not be nil")
	}
	cfg := stepperConfig{step: 1, digits: -1}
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
	display := func(v float64) string {
		if cfg.formatter != nil {
			return cfg.formatter(v)
		}
		if cfg.digits >= 0 {
			return formatStepperDigits(v, cfg.digits)
		}
		return formatStepper(v)
	}

	normalize := func(v float64) float64 {
		if v < cfg.min {
			v = cfg.min
		}
		if cfg.hasMax && v > cfg.max {
			v = cfg.max
		}
		if cfg.step > 0 {
			// 极端的有限值（如 1e308、step 1e-300）在按 step 取整的中间
			// 运算里可能溢出成 ±Inf：此时保留已钳制好的有限 v，不能把
			// 非有限值写进受控信号。正常的有限结果仍照旧 round。
			snapped := cfg.min + math.Round((v-cfg.min)/cfg.step)*cfg.step
			snapped = math.Round(snapped*1e6) / 1e6
			if !math.IsNaN(snapped) && !math.IsInf(snapped, 0) {
				v = snapped
			}
			if cfg.hasMax && v > cfg.max {
				v = cfg.max
			}
		}
		if cfg.digits >= 0 {
			if rounded := roundStepperDigits(v, cfg.digits); !math.IsNaN(rounded) && !math.IsInf(rounded, 0) {
				v = rounded
			}
			// 范围优先：四舍五入不能把已钳制的值带出边界。
			if v < cfg.min {
				v = cfg.min
			}
			if cfg.hasMax && v > cfg.max {
				v = cfg.max
			}
		}
		return v
	}
	commit := func(v float64) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		v = normalize(v)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		if v == value.Peek() {
			return
		}
		value.Set(v)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}

	focused := false
	text := ui.NewSignal(display(value.Peek()))
	ui.Watch(value.Get, func(v, _ float64) {
		if !focused {
			text.Set(display(v))
		}
	})

	const (
		inputW  = float32(44)
		buttonW = stepperHeight
		rootW   = inputW + 2*buttonW // 100
	)
	root := ui.Row().Style(
		s.Width(rootW), s.Height(stepperHeight),
		s.AlignSelf(s.Start),
		s.Shrink(0),
		s.Align(s.Center),
		s.Position(s.Relative),
		s.Radius(dip2),
		s.Overflow(s.Clip),
	)
	root.Children(func() {
		stepBtn := func(down bool) ui.Element {
			btn := ui.ButtonBase().Style(
				s.Width(buttonW), s.Height(stepperHeight),
				s.Shrink(0),
				s.BorderWidth(0),
				s.Radius(0),
				s.Background(tok.FillContent),
				s.Align(s.Center), s.Justify(s.Center),
			)
			if !cfg.disabled {
				btn.Style(s.Pressed(s.Background(darken(tok.FillContent, 0.08))))
			}
			if down {
				btn.Label(loc().StepDown)
			} else {
				btn.Label(loc().StepUp)
			}
			btn.Children(func() {
				ui.Dynamic(func() {
					v := value.Get()
					off := cfg.disabled ||
						(down && v <= cfg.min) ||
						(!down && cfg.hasMax && v >= cfg.max)
					color := tok.Primary
					if off {
						color = tok.Weak
					}
					svg := IconAddOutline
					if down {
						svg = IconMinusOutline
					}
					Icon(svg, IconColor(color), IconSizeDIP(tok.FontSize7))
				})
			})
			// 边界与整组禁用都暴露 disabled 语义（不可聚焦 / 点击），并且不
			// 进入 ButtonBase 默认的整块淡化（只有图标变灰，与 antd 一致）。
			btn.Disabled(func() bool {
				v := value.Get()
				return cfg.disabled ||
					(down && v <= cfg.min) ||
					(!down && cfg.hasMax && v >= cfg.max)
			}).DimDisabled(false)
			btn.OnClick(func() {
				v := value.Peek()
				if down {
					if v <= cfg.min {
						return
					}
					commit(v - cfg.step)
				} else {
					if cfg.hasMax && v >= cfg.max {
						return
					}
					commit(v + cfg.step)
				}
				// 输入框聚焦时 Watch 不覆盖用户输入；按钮步进后主动同步展示文本。
				text.Set(display(value.Peek()))
			})
			return btn
		}
		stepBtn(true)
		middle := ui.Row().Style(
			s.Grow(1), s.Shrink(1),
			s.Height(stepperHeight),
			s.MinWidth(0),
			s.BorderWidth(0, 2, 0, 2),
			s.BorderColor(s.Transparent),
		)
		middle.Children(func() {
			textInput := ui.TextInput(text)
			if cfg.inputReadOnly {
				// 必须在 .Style 之前对 *ui.TextInputElement 调用真正的 ReadOnly，
				// 之后 field 是 ui.Element，其 ReadOnly 只是辅助技术状态、不拦截编辑。
				textInput.ReadOnly(true)
			}
			field := textInput.Style(
				s.Grow(1), s.Shrink(1),
				s.MinWidth(0),
				s.Height(stepperHeight),
				s.MinHeight(stepperHeight),
				s.Padding(0),
				s.BorderWidth(0),
				s.Radius(0),
				s.Background(tok.FillContent),
				s.FontSize(tok.FontSizeMain),
				s.TextColor(tok.Text),
				s.TextAlign(s.Center),
			)
			field.Role(ui.RoleTextField)
			if cfg.label != "" {
				field.Label(cfg.label)
			}
			field.OnFocus(func(in bool) {
				focused = in
				if in {
					if cfg.digits >= 0 || cfg.formatter != nil {
						// 聚焦时显示原始数值；失焦后再按 digits/formatter 格式化。
						text.Set(formatStepper(value.Peek()))
					}
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
					return
				}
				// 失焦后回写格式化文本（antd stepper 同）。
				text.Set(display(value.Peek()))
				if cfg.onBlur != nil {
					cfg.onBlur()
				}
			})
			field.OnChange(func() {
				raw := strings.TrimSpace(text.Get())
				if raw == "" {
					return
				}
				var f float64
				if cfg.parser != nil {
					f = cfg.parser(raw)
				} else {
					var err error
					f, err = strconv.ParseFloat(raw, 64)
					if err != nil {
						return
					}
				}
				if math.IsNaN(f) || math.IsInf(f, 0) {
					return
				}
				commit(f)
			})
			// 键盘步进：上 / 下方向键按 step 调整，Home / End 跳到范围边界
			// （与数字输入框的常见 a11y 习惯一致，并遵守 min / max 钳制）。
			field.OnKey(func(k ui.KeyEvent) bool {
				// 带修饰键的 Home/End/↑/↓ 是文本编辑快捷键（Shift 选择、
				// Ctrl/Alt 移动光标等），不能被步进器劫持。
				if cfg.disabled || cfg.inputReadOnly || k.Mods != 0 {
					return false
				}
				apply := func(v float64) {
					commit(v)
					text.Set(display(value.Peek()))
				}
				switch k.Key {
				case ui.KeyUp:
					apply(value.Peek() + cfg.step)
					return true
				case ui.KeyDown:
					apply(value.Peek() - cfg.step)
					return true
				case ui.KeyHome:
					apply(cfg.min)
					return true
				case ui.KeyEnd:
					if cfg.hasMax {
						apply(cfg.max)
						return true
					}
				}
				return false
			})
			if cfg.disabled {
				field.Disabled(true).DimDisabled(false)
				field.Style(s.Opacity(0.4))
			}
		})
		stepBtn(false)
	})
	// 朗读名绑在内部 textfield 上（而非只挂在外层 Row），读屏聚焦输入框时
	// 才能读出「购买数量」这类标签；外层 Row 无 role，不需要重复命名。
	return root
}

// formatStepper 把步进器数值格式化为展示文本（整数省略小数位）。
func formatStepper(v float64) string {
	if v == math.Trunc(v) {
		if v >= math.MinInt64 && v < math.MaxInt64 {
			return strconv.FormatInt(int64(v), 10)
		}
		// 超出 int64 的整数不能转换（会回绕成负数），用紧凑的指数形式。
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// formatStepperDigits 将有限值显示为固定 n 位小数（StepperDigits）。
func formatStepperDigits(v float64, digits int) string {
	return strconv.FormatFloat(v, 'f', digits, 64)
}

// roundStepperDigits 把有限值按 n 位小数取整；无法解析时保留原值。
func roundStepperDigits(v float64, digits int) float64 {
	if digits < 0 {
		return v
	}
	r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', digits, 64), 64)
	if err != nil || math.IsNaN(r) || math.IsInf(r, 0) {
		return v
	}
	return r
}

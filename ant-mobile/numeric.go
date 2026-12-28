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
	icon            string
}

// SliderRange 滑块取值范围（默认 0–100）：min 与 max，是取值区间 Option，
// **不是双柄入口**；要同时绑定低/高两个值请用 SliderPair（见其 godoc）。
// Slider 与 SliderPair 都接受本选项；Pair 的两柄、填充/激活区间与读屏
// Range 都以此为准。lo >= hi 的退化/非法区间沿用旧行为（仍不 panic；双柄
// 按各自值钳制显示、填充与 marks/ticks 不激活）。
func SliderRange(lo, hi float64) SliderOption {
	return func(c *sliderConfig) { c.lo, c.hi, c.hasRange = lo, hi, true }
}

// SliderStep 步长（默认 1，与 antd-mobile 一致；0 = 连续）。无有效
// SliderMarks 时按步长吸附（0 为连续），并作为读屏 Step（>0 时）；
// 存在有效 marks 时按上游 pointList 语义由 marks 键替换取值点，Step
// 不再参与方向键/指针的吸附与取值（>0 时仍作为读屏 Step 元数据）。
// 存在有效 marks 时 PageUp / PageDown 的大步长仍按区间 1/10 计算，并在
// step>0 时对齐到 step（对齐后仍只落到 marks 键，见 SliderMarks）；step<=0
// 时大步长为区间 1/10。负 step panic（两入口一致）。
func SliderStep(step float64) SliderOption { return func(c *sliderConfig) { c.step = step } }

// SliderDisabled 禁用（Slider 与 SliderPair 共用）：不可指针拖动/轨道点击/
// 键盘操作，不可聚焦；双柄两柄都表现为 Disabled 读屏语义。仍然绘制并
// 跟随外部程序 Set；常驻气泡与 SliderPopover(true)+SliderResidentPopover(true)
// 的禁用组合按既有规则保留。
func SliderDisabled(b bool) SliderOption { return func(c *sliderConfig) { c.disabled = b } }

// SliderOnChange 值变化回调。Slider 改动值时一次；SliderPair 任一柄被指针/
// 键盘实际改动时一次（同一次手势内多次实际变化各一次；仅实际变化触发；
// 程序 Set 不吸附、不触发，PointerCancel 与无变化操作也不触发）。回调内两个信号
// 都已写入本次的新值（只写被操作的那一柄）。
func SliderOnChange(fn func()) SliderOption { return func(c *sliderConfig) { c.onChange = fn } }

// SliderOnAfterChange 滑块一次指针交互结束后的回调（对应 antd-mobile Slider
// onAfterChange；本地无参数，从信号读取值）。主按钮在滑块上按下后，同一次
// 指针手势释放时调用一次，覆盖轨道点击/拖动松手（即使值未变化也调用）；
// PointerCancel 清除手势、不调用。不消费事件、不改拖动/值/OnChange/键盘；
// 程序 Set、键盘和辅助技术步进不触发。nil 不挂 OnPointer。SliderPair 同样
// 每个指针手势（低柄、高柄、轨道按下/拖动、两柄重合并按方向解锁）释放时
// 一次，值未变也一次；PointerCancel 不调用；键盘/程序 Set/辅助技术不调用。
func SliderOnAfterChange(fn func()) SliderOption {
	return func(c *sliderConfig) { c.onAfter = fn }
}

// SliderAriaLabel 无障碍朗读名。SliderPair 的两个 thumb 各自是独立
// RoleSlider 节点，共用同一个 SliderAriaLabel（与上游两 Thumb 共用
// aria-label 一致）；未传时与 Slider 一样不额外命名（可传本选项命名）。
func SliderAriaLabel(label string) SliderOption { return func(c *sliderConfig) { c.label = label } }

// SliderTicks 显示轨道刻度点（antd-mobile Slider ticks，默认 false）。
// 无有效 marks 时，点在区间内按步长含端点等距分布；仅在 step>0、区间
// 有效且点数不超过1001时显示。存在有效 SliderMarks 时按上游 pointList
// 语义，刻度点改画在 marks 键上（不再按步长分布，由 ticks 开关控制是否
// 画点）。单柄 Slider 上 ≤当前值的点为 fill 色（默认 Primary），其余为
// FillContent；SliderPair 上位于闭区间 [low,high] 内的点为 fill 色（两柄
// 之间的区间，上游 ticks active = lowerBound..upperBound），其余为
// FillContent，禁用时激活点同样叠白 0.6 淡化。ticks 本身不改变吸附/拖动/
// 键盘/信号；marks 则按 SliderMarks 的吸附语义参与取值。
func SliderTicks(b bool) SliderOption { return func(c *sliderConfig) { c.ticks = b } }

// SliderFillColor 覆盖填充/激活刻度/thumb 图标色（antd-mobile Slider --fill-color，
// 默认主题 Primary）。零值回落默认；轨道与未激活刻度仍用 FillContent。
// 对 SliderPair 同时作用于 [low,high] 区间填充、区间内激活刻度/标注与两个
// thumb 的图标（含 SliderIcon 自定义图标）；不作用于未填充轨道与区间外项。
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

// sliderLargeStep mirrors ui.SliderBase's PageUp/PageDown large step: a tenth
// of the range, at least one keyboard step, and aligned to the step when the
// step is positive (the step is range/100 when 0). A degenerate range gives 0.
func sliderLargeStep(step, lo, hi float64) float64 {
	if !(hi > lo) || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return 0
	}
	unit := step
	if unit <= 0 {
		unit = (hi - lo) / 100
	}
	large := (hi - lo) / 10
	if large < unit {
		large = unit
	}
	if step > 0 {
		large = math.Max(step, math.Round(large/step)*step)
	}
	return large
}

// sliderPageMarkIndex maps PageUp/PageDown to a marks candidate for a slider
// whose current value is cur. Only marks strictly ahead in the direction of
// travel are reachable (so one end stays put and a non-mark current value never
// moves backwards): the first mark at or past cur±large, or the last reachable
// mark when the target passes them; -1 when there is no mark that way. marks
// must be sorted and non-empty.
func sliderPageMarkIndex(marks []sliderMark, cur float64, up bool, large float64) int {
	first, last := -1, -1
	for i, m := range marks {
		if up {
			if m.value <= cur {
				continue
			}
		} else if m.value >= cur {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
	}
	if first < 0 {
		return -1
	}
	if up {
		want := cur + large
		if want <= marks[first].value {
			return first
		}
		for i := first; i <= last; i++ {
			if marks[i].value >= want {
				return i
			}
		}
		return last
	}
	want := cur - large
	if want >= marks[last].value {
		return last
	}
	for i := last; i >= first; i-- {
		if marks[i].value <= want {
			return i
		}
	}
	return first
}

// sliderClamp clamps v into [lo,hi]. Non-finite values and reversed/degenerate
// ranges fall back to lo so drawing and hit testing never see NaN.
func sliderClamp(v, lo, hi float64) float64 {
	if !(hi >= lo) || math.IsNaN(lo) || math.IsNaN(hi) {
		return lo
	}
	if math.IsNaN(v) {
		return lo
	}
	return math.Max(lo, math.Min(hi, v))
}

// sliderFrac is v's position in [lo,hi] as a fraction clamped to [0,1]; 0 for
// NaN/infinity or a degenerate/reversed range.
func sliderFrac(v, lo, hi float64) float32 {
	if !(hi > lo) || math.IsNaN(lo) || math.IsNaN(hi) || math.IsInf(lo, 0) || math.IsInf(hi, 0) {
		return 0
	}
	f := (v - lo) / (hi - lo)
	if math.IsNaN(f) {
		return 0
	}
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return float32(f)
}

// sliderDecimals reports how many digits v has after the decimal point when
// written as briefly as it reads back the same (ui.SliderBase's decimals).
func sliderDecimals(v float64) int {
	str := strconv.FormatFloat(math.Abs(v), 'e', -1, 64)
	mant, exp, _ := strings.Cut(str, "e")
	e, _ := strconv.Atoi(exp)
	digits := 0
	if _, frac, ok := strings.Cut(mant, "."); ok {
		digits = len(frac)
	}
	return max(digits-e, 0)
}

// sliderSnap mirrors ui.SliderBase's snap: v rounded to lo + k*step, kept
// within hi (one step down when rounding passes it) and cleaned of float
// noise to the decimals of step and lo. step<=0 leaves v unchanged.
func sliderSnap(v, lo, hi, step float64) float64 {
	if step <= 0 {
		return v
	}
	v = lo + math.Round((v-lo)/step)*step
	if v > hi+step*1e-9 {
		v -= step
	}
	d := max(sliderDecimals(step), sliderDecimals(lo))
	if d >= 15 {
		return math.Min(v, hi)
	}
	r, err := strconv.ParseFloat(strconv.FormatFloat(v, 'f', d, 64), 64)
	if err != nil {
		return math.Min(v, hi)
	}
	return math.Min(r, hi)
}

// SliderMarks 在轨道下方绘制关键刻度文字（对应 antd-mobile Slider marks）：
// 键为取值、值为文案；文字按区间比例居中对齐到轨道，再水平夹在轨道内
// （两端不溢出控件），过长文案单行省略。区间外键值、空文案与 NaN/±Inf
// 键忽略；0 个有效标注时不占高度、不绘制。激活态单柄 Slider 为当前值 >=
// 标注值；SliderPair 为标注值落在闭区间 [low,high] 内（两端含，即上游
// marks.js 的 lowerBound/upperBound 语义；程序 Set 交叉/越界时按两柄各自
// 钳制后的显示值取 min..max）。激活用填充色（同 SliderTicks，受
// SliderFillColor 覆盖），其余用主题 Text；禁用时整行文字按上游透明度
// 0.4 绘制。为容纳文字行，存在有效 marks 时控件高度由 29 增至 50，无
// marks 时保持旧高度。
//
// 存在有效 marks 时按上游 pointList 语义参与取值（是交互吸附点，不再
// 只是装饰）：
//   - 指针点击轨道与拖动以指针位置对应的区间值取最近 marks 键（与上游
//     getValueByPosition / nearest 一致；等距取较大值；区间夹到 lo..hi
//     后吸附）。不额外包含 lo/hi 端点：只有 marks 键能作为写回值；只有
//     1 个 mark 时所有指针位置都取该键。SliderPair 上指针只作用于命中的
//     柄或轨道点击所选柄，且最后仍受对侧柄硬钳制（可能落在非 mark 的
//     对侧值上）。
//   - 键盘（本地扩展；上游 slider.js 没有键盘 handler）在 marks 键之间
//     移动：当前值恰为某 mark 时 ←/↓ 到前一个 mark、→/↑ 到后一个 mark
//     （到两端停住）；当前值不在 marks 时，方向键先跳到最近 mark（同
//     上游 nearest，等距取较大值），之后再按键才移到相邻 mark；Home/End
//     跳到首个/最后一个 mark（不额外用 lo/hi）；PageUp/PageDown 先按
//     大步长（与无 marks 的 SliderBase 一致：区间 1/10，step>0 时对齐
//     step；step<=0 时区间 1/10）算目标值，再在当前值前进方向上的
//     marks 中取首个越过目标者、超过末 mark 夹到末 mark；当前值不在
//     marks 时同样从当前值沿方向找，没有方向候选则停住。Page 键即使
//     未改值也返回已处理（吞掉滚动）；禁用或带修饰键不处理。
//     辅助技术的 increment/decrement 经同方向键路径，每次移动一个 mark。
//     SliderPair 上键盘只作用于当前聚焦的柄，Home/End/方向键/Page 键都
//     受对侧柄硬钳制；另一端 marks 不可达时夹到对侧值。
//   - SliderStep 在有效 marks 时不再约束方向键/指针的取值（marks 键可为
//     非 step 对齐值）；step=0 时同样按 marks 吸附。>0 的 Step 仍作为读屏
//     Step 元数据，并作为 PageUp/PageDown 大步长的对齐基准。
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
// SliderPair 上每个 thumb 各有一个气泡：非 resident 时只显示当前按下/拖动
// 那一柄的气泡（两柄完全重合且尚未按移动方向解锁时先按上层高柄），随该柄
// 移动/取值/夹边；释放或 PointerCancel 全部隐藏。键盘与程序 Set 同样不显示
// 非 resident 气泡；禁用时不显示。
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
// SliderPair 与上游每个 Thumb 都渲染 Popover 一致：resident 时两个 thumb
// 各自绘制自己的常驻气泡（各取自己显示值、各自锚在自己的 thumb 上并夹在
// 控件内），两柄重合或近邻时气泡可能互相重叠（高柄后画在上层），本地不做
// 去重/错位；禁用 + resident 时两柄气泡仍显示。非 resident 时见
// SliderPopover。
func SliderResidentPopover(b bool) SliderOption {
	return func(c *sliderConfig) { c.residentPopover = b }
}

// SliderPopoverFormat 覆盖气泡文字格式（对应 antd-mobile popover 函数形式，
// 本地收 float64 -> string，不支持返回节点，且不单独启用气泡：必须同时
// SliderPopover(true)（或再配 Resident）才有气泡，单独传 format/nil 不显示
// 气泡；这是与上游函数形式 popover 会自带内容节点的本地差异）。仅影响
// 气泡文字；nil 恢复默认格式（同 Stepper：整数省略小数、小数用最短十进制）。
// 返回空串时仍按气泡最小宽度绘制空白；过长文字单行省略以不超出控件。
// SliderPair 上同一个格式函数分别作用于两个 thumb 各自的显示值。
func SliderPopoverFormat(fn func(value float64) string) SliderOption {
	return func(c *sliderConfig) { c.popoverFormat = fn }
}

// SliderIcon 自定义 thumb 图标（对应 antd-mobile Slider icon，但本地只收
// SVG 源码字符串，同 RateIcon/ImageUploaderDeleteIcon 的字符串约定）。
// 对单柄 Slider 与 SliderPair 的两柄都生效：SVG 以 16×16 DIP 居中画在既有
// 28×28 白色圆形 thumb 内（默认三竖条仍为 12×12）；颜色取填充色（默认
// 主题 Primary，受 SliderFillColor 覆盖），禁用时同默认图标按 0.4 透明
// 淡化；不改变 thumb/轨道/命中/气泡/读屏/布局与尺寸。空串、解析失败的 SVG
// 或 nil 选项均回落默认三竖条，与未传 SliderIcon 时整图像素一致；未传时旧
// 默认像素零变化。自定义图标在单柄的普通 SliderBase 路径与 marks 自绘
// 路径、以及 SliderPair 中都同样绘制。不支持上游的 ReactNode 节点内容。
func SliderIcon(svg string) SliderOption {
	return func(c *sliderConfig) { c.icon = svg }
}

// Slider 受控单柄滑块（值由信号绑定，范围走 Option）：
//
//	v := ui.NewSignal(50.0)
//	antmobile.Slider(v, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
//
// 双柄区间滑块用 SliderPair（两个 *ui.Signal[float64]）；SliderRange 只是
// 取值区间 Option，不是双柄入口。未传 SliderIcon（或传空/非法 SVG）且沿用
// 旧选项时行为与整图保持旧默认；默认/无 marks 路径仍由 ui.SliderBase 承担
// 输入，marks 路径为本地自绘交互（含键盘扩展与 PageUp/PageDown）。RTL 下
// marks 路径镜像物理坐标（lo 在右；填充/刻度/marks/thumb/气泡/命中一致），
// 指针与方向键仍按镜像后的值语义，Now 仍为数值；无 marks 路径沿用
// ui.SliderBase 的原生 RTL。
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
	var iconSVG *ui.SVG
	if cfg.icon != "" {
		if svg, ok := parseSVG(cfg.icon); ok {
			iconSVG = svg
		}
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
	// displayValue is the value the marks thumb shows: the user signal clamped
	// to [lo,hi]. It is shared by the thumb position, ticks/marks activation,
	// the popover text and Range's Now, so a program Set outside the range keeps
	// aria-valuenow inside [aria-valuemin,aria-valuemax] without rewriting the
	// user signal. The plain (no marks) path keeps its old raw display.
	displayValue := func(v float64) float64 {
		return sliderClamp(v, lo, hi)
	}
	var el ui.Element
	if len(marks) > 0 {
		// 有有效 marks 时自建滑块交互：上游 getValueByPosition 以 pointList
		// （marks 键）为吸附候选，不再按 Step 取整；这里保留本地 SliderBase
		// 的 Role/Range/Step/Focusable/读屏 Now、指针绝对定位；键盘为本地
		// 扩展（方向/Home/End/PageUp/PageDown），方向键在 marks 间移动，
		// Page 键按 SliderBase 的大步长算目标后落到方向上的 marks。
		if cfg.step < 0 {
			panic("antmobile.Slider: SliderStep must not be negative")
		}
		el = ui.Box().
			Focusable().
			Role(ui.RoleSlider).
			Range(lo, hi, func() float64 {
				return displayValue(value.Get())
			}).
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
			case ui.KeyPageUp, ui.KeyPageDown:
				pidx := sliderPageMarkIndex(marks, cur, key == ui.KeyPageUp, sliderLargeStep(cfg.step, lo, hi))
				if pidx < 0 {
					// 没有方向候选：停住，但仍消费 Page 键（吞掉滚动）。
					return true
				}
				setMark(marks[pidx].value)
				return true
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
		shown := value.Peek()
		if len(marks) > 0 {
			shown = displayValue(shown)
		}
		f := float32(0)
		if hi > lo {
			f = float32(math.Max(0, math.Min(1, (shown-lo)/(hi-lo))))
		}
		// Right to left the value axis is mirrored: the minimum sits at the
		// right. f stays the value fraction; pos is where it is painted.
		rtl := ui.Current().Direction() == ui.RightToLeft
		mirror := func(vpos float32) float32 {
			if rtl {
				return 1 - vpos
			}
			return vpos
		}
		pos := mirror(f)
		track := ui.Rect{X: x0, Y: trackY, W: w, H: trackH}
		p.Fill(track, tok.FillContent, 3)
		from := float32(0)
		if rtl {
			from = 1
		}
		loPos, hiPos := from, pos
		if loPos > hiPos {
			loPos, hiPos = hiPos, loPos
		}
		fillW := w * (hiPos - loPos)
		if fillW > 0 {
			fill := ui.Rect{X: x0 + w*loPos, Y: trackY, W: fillW, H: trackH}
			p.Fill(fill, fillColor, 3)
			if cfg.disabled {
				p.Fill(fill, pureWhite.Alpha(0.6), 3)
			}
		}
		// 刻度点：7×7 圆点中心与3px轨道中线对齐（antd-mobile ticks top:-2/margin-left:-3）。
		for _, t := range ticks {
			tcx := x0 + w*mirror(t.pos)
			tr := ui.Rect{X: tcx - 3.5, Y: trackY + trackH/2 - 3.5, W: 7, H: 7}
			tc := tok.FillContent
			active := t.value <= shown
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
				mx := clampFinite(x0+w*mirror(m.pos)-line.Width/2, x0, x0+w-line.Width)
				mc := tok.Text
				if m.value <= shown {
					mc = fillColor
				}
				if cfg.disabled {
					mc = mc.Alpha(0.4)
				}
				p.Text(line, mx, markY, mc)
			}
		}
		cx := x0 + w*pos
		cy := trackY + trackH/2
		thumb := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
		shadowAlpha := float32(0.12)
		if cfg.disabled {
			shadowAlpha = 0.06
		}
		p.Shadow(thumb, 14, 0, 2, 5, 0, overlayBlack(shadowAlpha))
		p.Fill(thumb, tok.TextLightSolid, 14)
		// 默认 12×12 ThumbIcon（24 viewBox：三根圆角竖条，scale 0.5）；
		// SliderIcon 有效时以 16×16 居中绘制自定义 SVG（p.Icon 按颜色
		// 涂色；默认三竖条逐像素保持旧画面）。
		iconColor := fillColor
		if cfg.disabled {
			iconColor = fillColor.Alpha(0.4)
		}
		if iconSVG != nil {
			p.Icon(iconSVG, ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, iconColor)
		} else {
			ix, iy := cx-6, cy-6
			p.Fill(ui.Rect{X: ix + 5, Y: iy, W: 2, H: 12}, iconColor, 1)
			p.Fill(ui.Rect{X: ix, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
			p.Fill(ui.Rect{X: ix + 10, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
		}
		// 数值气泡：popover 为真时，常驻或主指针按下/拖动期间显示（上游
		// thumb.js 只有 popover 有内容节点时才渲染气泡，resident 只控制
		// visible）。跟随 thumb
		// 水平中心并夹在控件左右边界内；气泡底边在 thumb 顶上方 12px，
		// 8px 箭头向下指向 thumb（同上游 Popover placement=top、offset 12、
		// mode=dark、arrow-size 8）。纯绘制，不改布局/命中。
		if cfg.popover && (cfg.residentPopover || (pressing && !cfg.disabled)) {
			text := formatStepper(shown)
			if cfg.popoverFormat != nil {
				text = cfg.popoverFormat(shown)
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
			fc := clampFinite(pos, 0, 1)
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

// SliderPair 双柄区间滑块（对应 antd-mobile Slider 的 range 模式；本地不用
// range bool，而由两个 *ui.Signal[float64] 分别绑定低/高值）：
//
//	lo, hi := ui.NewSignal(20.0), ui.NewSignal(80.0)
//	antmobile.SliderPair(lo, hi, antmobile.SliderRange(0, 100), antmobile.SliderStep(5))
//
// 与 Slider 共用 SliderOption 全集：SliderRange（取值区间，不是双柄入口）、
// SliderStep、SliderDisabled、SliderOnChange、SliderOnAfterChange、
// SliderAriaLabel、SliderTicks、SliderFillColor、SliderMarks、SliderPopover、
// SliderResidentPopover、SliderPopoverFormat 与 SliderIcon 全部生效。两个信号都
// 不为 nil，任一为 nil 时与 Slider 一样 panic（"low"/"high signal must not be
// nil"）。不改变 Slider 的签名/默认画面/行为。
//
// 值模型（硬钳制，区别于上游 sortValue 的交换）：
//   - 交互写值始终 low <= high：低柄不能超过高柄当前值、高柄不能低于低柄
//     当前值；指针/键盘/轨道点击对某柄的目标值先夹到 [lo,hi]，再夹到
//     [lo, 高柄值]（低柄）或 [低柄值, hi]（高柄）。marks 吸附后仍受此硬钳制，
//     故贴到对侧值时得到的可能不是 mark 键；键盘 Page 键亦可贴到对侧值。
//   - 程序 Set 不吸附、不改写/交换另一信号、不触发 OnChange/OnAfterChange：
//     两信号原样保留（可越界或交叉）。显示时每个柄各自夹到 [lo,hi]，填充
//     区间、ticks/marks 激活区间取两柄显示值排序后的 min..max，几何始终
//     合法；读屏 Range(lo,hi,fn) 的 Now 读该柄夹取后的显示值（与 thumb 位置
//     和气泡一致，落在 [lo,hi]），不写用户信号、不触发回调。非法/退化区间
//     （hi<=lo 或非有限边界）不绘制区间填充、两柄画在最小端（LTR 左端 /
//     RTL 右端），交互写入夹到 lo。
//   - low==high 时两柄视觉重合：高柄后绘制在上层。按下命中重合区域（两柄
//     的 32×29 命中盒都含按下点且中心相同；命中盒宽 32、等于控件全高 29、
//     含 28×28 可见圆）时先不写值，按首次移动方向解锁：
//     向右→拖高柄、向左→拖低柄；若按住不移动（点击）则取上层高柄（不写值，
//     仍触发一次 OnAfterChange）。两柄近邻且命中盒重叠但中心不同时取离按下点
//     水平更近的柄，正中点等距按低柄。两柄重合时轨道点击（按下点在命中盒外）
//     仍按下面的等距规则选低柄：落在重合点左侧可把低柄向左拉开；落在右侧
//     因低柄不能超过高柄而保持不动（要向右拉开需直接拖重合的 thumb 向右）。
//
// 指针与回调（与单柄 marks 路径同口径）：
//   - 每个 thumb 是 32×29 命中区（宽 32、控件全高 29，含 28×28 可见圆），
//     命中后锁定该柄；在轨道其他位置按下时按该点吸附后的目标值选最近柄：
//     |target-low| >
//     |target-high| 才选高柄，否则选低柄（等距→低柄，与上游 onTrackClick 的
//     严格 > 及审计建议一致）。按下即按指针位置写入选中的柄（轨道按下与
//     SliderBase/单柄 marks 一致立即生效），拖动持续按指针位置重算。
//   - 命中一个柄、或轨道点击选中某柄时，把键盘焦点给该柄。OnChange 只在
//     被写信号的值实际变化时调用一次（同一次手势多次变化各一次，回调时该
//     信号已是新值）；程序 Set、未改值的释放、PointerCancel 不调用。
//     OnAfterChange 在每个主指针手势释放时调用一次（低/高柄、轨道、重合
//     点击；值未变也一次），PointerCancel 不调用；键盘/程序 Set/读屏步进
//     不调用。OnPointer 被按下的节点（低/高柄或轨道根）都会得到同一套处理。
//   - 禁用：根与两柄继承 Disabled；不可指针/键盘/聚焦，无气泡按下效果
//     （常驻气泡例外仍画），不写值不回调。
//
// 键盘与读屏（本地扩展；上游 slider.js 没有键盘 handler）：
//   - 根节点不带 Role/Focusable；两个 thumb 各自是独立的 RoleSlider 节点
//     （未禁用时 Focusable；禁用时 Disabled 且不 Focusable，Tab 与 Focus()
//     都不进入），Range(lo,hi,displayNow)、Step（step>0 时；marks 存在时仍只
//     作为读屏 Step 与 Page 大步长基准）、同一个 SliderAriaLabel（未传时不
//     命名，同 Slider）；Tab 顺序稳定为低柄→高柄，Now 各自跟随该柄夹取后的
//     显示值（程序 Set 越界/交叉时也随显示实时更新）。
//   - 只有当前聚焦的柄响应键盘，作用于该柄且夹到自己的允许范围：←/↓ 减、
//     →/↑ 加、PageDown/PageUp 减/加 SliderBase 同样的大步长（区间 1/10，step>0
//     对齐 step，step<=0 用区间 1/10）、Home 到本柄下界（低柄 lo，高柄=低柄值）、
//     End 到本柄上界（高柄 hi，低柄=高柄值）。无有效 marks 时按 step 吸附
//     （step=0 连续，方向键步长=区间/100，同 ui.SliderBase；回写仍夹到允许
//     范围）。有有效 marks 时规则同 Slider 单柄：方向键在 marks 间移动（当前
//     非 mark 先跳到最近 mark、等距取较大；Home/End 到首/末 mark；Page 按方向
//     取越过目标的 mark/夹到方向末 mark/无方向候选则停住并消费按键），最后仍
//     夹到对侧值。带修饰键或不支持的键不处理（返回 false）；Space/Enter 无行为。
//   - 键盘/辅助技术步进不触发 OnAfterChange；方向键不改另一柄；到达允许
//     端后不重复 OnChange。
//
// 视觉/布局：
//   - 轨道/刻度/标注几何与 Slider 一致：填充只在 [low,high] 显示区间
//     （fillStart/fillSize 等价），ticks 与 marks 激活区间为闭区间 [low,high]
//     （上游 ticks/marks 的 lowerBound..upperBound）；marks 行高 29→50；
//     两个 thumb 各画 28×28 白圆、阴影与图标（默认三竖条或 SliderIcon 自定义
//     SVG 16×16 居中），禁用时填充/激活刻度叠白 0.6、图标 0.4、阴影 0.06；
//     拖动时只重绘不改布局（子命中节点为绝对定位，不影响高度/宽度）。
//     RTL 下物理轴镜像（lo 在右）：填充起止、ticks/marks 的 x、thumb 圆、
//     气泡锚点、thumb 元素 Left（AccessInfo.Bounds）与 hitThumb 共用同一
//     镜像物理比例；指针/键盘输入仍按值语义镜像（物理右→减），Now/Min/Max
//     数值、Step、Role 与 Tab 顺序（低→高）不变，重合柄拖动方向亦按 RTL
//     镜像（物理右→低柄）。
//   - 气泡逐柄：非 resident 时只给当前按下/拖动柄画气泡，文本取该柄显示值
//     （钳制后）并经 PopoverFormat；位置随该柄中心并夹在控件内、画在其上方
//     12px+箭头。resident 时两柄都常驻画各自气泡（上游每个 Thumb 都渲染
//     Popover）；两柄重合/近邻时两个气泡可能重叠（高柄后画在上层），不去重
//     也不互相错位；禁用+resident 仍画（上游 visible=resident||dragging）。
//     纯绘制，不拦截指针、不改布局/读屏/回调、无 timer。
//   - 旧单柄 Slider 不变：SliderPair 是新入口，不传新选项的 Slider 仍走旧
//     路径与原整图像素。SliderIcon 对 Slider 仅在非空合法 SVG 时替换图标，
//     SliderPair 的默认（不传 SliderIcon）整图由新入口决定。
func SliderPair(low, high *ui.Signal[float64], opts ...SliderOption) ui.Element {
	if low == nil {
		panic("antmobile.SliderPair: low signal must not be nil")
	}
	if high == nil {
		panic("antmobile.SliderPair: high signal must not be nil")
	}
	cfg := sliderConfig{step: 1}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.step < 0 {
		panic("antmobile.SliderPair: SliderStep must not be negative")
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
	var iconSVG *ui.SVG
	if cfg.icon != "" {
		if svg, ok := parseSVG(cfg.icon); ok {
			iconSVG = svg
		}
	}
	lo, hi := float64(0), float64(100)
	if cfg.hasRange {
		lo, hi = cfg.lo, cfg.hi
	}
	validRange := hi > lo && !math.IsNaN(lo) && !math.IsNaN(hi) && !math.IsInf(lo, 0) && !math.IsInf(hi, 0)
	type sliderTick struct {
		value float64
		pos   float32
	}
	marks := sliderMarksFor(cfg.marks, lo, hi)
	var ticks []sliderTick
	if len(marks) > 0 {
		if cfg.ticks {
			ticks = make([]sliderTick, 0, len(marks))
			for _, m := range marks {
				ticks = append(ticks, sliderTick{value: m.value, pos: m.pos})
			}
		}
	} else if cfg.ticks && validRange && cfg.step > 0 {
		count := math.Floor((hi-lo)/cfg.step + 1e-9)
		if count >= 0 && count <= 1000 {
			ticks = make([]sliderTick, 0, int(count)+1)
			for i := 0; i <= int(count); i++ {
				v := lo + float64(i)*cfg.step
				ticks = append(ticks, sliderTick{value: v, pos: float32((v - lo) / (hi - lo))})
			}
		}
	}
	height := dip29
	if len(marks) > 0 {
		height = dip29 + dip10 + dip11
	}

	sigs := [2]*ui.Signal[float64]{low, high}
	var root, lowEl, highEl ui.Element
	// display is a thumb's displayed value: its own signal clamped to [lo,hi],
	// with no snapping and no rewriting of either signal. It is shared by the
	// thumb position, the popover and the accessible Range Now, so ARIA always
	// reads what that thumb actually shows (program Set may leave the raw signal
	// out of range or crossed). dv is the drawing name; df is its fraction.
	display := func(k int) float64 {
		if !validRange {
			return lo
		}
		return sliderClamp(sigs[k].Peek(), lo, hi)
	}
	dv := display
	df := func(k int) float32 {
		if !validRange {
			return 0
		}
		return sliderFrac(display(k), lo, hi)
	}
	// rtl reports the live layout direction (read on each use so a window
	// direction change repaints and re-runs the thumb style binding).
	rtl := func() bool { return ui.Current().Direction() == ui.RightToLeft }
	// mirror maps a value fraction (0=lo, 1=hi) to a physical fraction from the
	// left; RTL mirrors it so the minimum sits at the right.
	mirror := func(f float32) float32 {
		if rtl() {
			return 1 - f
		}
		return f
	}
	// pos is thumb k's physical fraction from the left: shared by the thumb
	// style (Left / AccessInfo.Bounds), hitThumb, drawing and the bubble anchor.
	pos := func(k int) float32 { return mirror(df(k)) }
	// boundsFor gives the allowed range of thumb k for user interaction: the
	// full range with the other thumb's displayed value as the hard stop.
	boundsFor := func(k int) (float64, float64) {
		if !validRange {
			return lo, lo
		}
		if k == 0 {
			return lo, sliderClamp(high.Peek(), lo, hi)
		}
		return sliderClamp(low.Peek(), lo, hi), hi
	}
	setThumb := func(k int, v float64) {
		if !validRange {
			v = lo
		} else {
			v = sliderClamp(v, lo, hi)
			if len(marks) == 0 {
				v = sliderSnap(v, lo, hi, cfg.step)
			}
			from, to := boundsFor(k)
			if v < from {
				v = from
			} else if v > to {
				v = to
			}
		}
		sig := sigs[k]
		if sig.Peek() == v {
			return
		}
		sig.Set(v)
		root.SetChanged()
	}
	// targetAt maps a pointer's local x (from the control's left edge) to the
	// value it points at, snapping to marks (nearest, ties to the larger mark)
	// or to the step grid when there are no valid marks. RTL reverses the
	// direction as the single Slider does.
	targetAt := func(lx float32) float64 {
		if !validRange {
			return lo
		}
		w := root.Bounds().W - dip28
		if w < 1 {
			w = 1
		}
		f := (lx - dip14) / w
		if ui.Current().Direction() == ui.RightToLeft {
			f = 1 - f
		}
		if f < 0 {
			f = 0
		} else if f > 1 {
			f = 1
		}
		v := lo + float64(f)*(hi-lo)
		if len(marks) > 0 {
			return sliderNearestMark(marks, v).value
		}
		return sliderSnap(sliderClamp(v, lo, hi), lo, hi, cfg.step)
	}
	// hitThumb returns 0/1 for a thumb's 32×29 hit box, -2 when two coincident
	// thumbs' boxes both hold the point (direction decides; a click is the top
	// high thumb), -1 for the track.
	hitThumb := func(lx, ly float32) int {
		w := root.Bounds().W - dip28
		if w < 0 {
			w = 0
		}
		cy := dip29 / 2
		cx0, cx1 := dip14+w*pos(0), dip14+w*pos(1)
		h0 := math.Abs(float64(lx-cx0)) <= float64(dip16) && math.Abs(float64(ly-cy)) <= float64(cy)
		h1 := math.Abs(float64(lx-cx1)) <= float64(dip16) && math.Abs(float64(ly-cy)) <= float64(cy)
		switch {
		case h0 && h1:
			if cx0 == cx1 {
				return -2
			}
			if math.Abs(float64(lx-cx0)) <= math.Abs(float64(lx-cx1)) {
				return 0
			}
			return 1
		case h0:
			return 0
		case h1:
			return 1
		}
		return -1
	}
	// focusThumb moves keyboard focus to the chosen thumb without a pointer
	// ring (the pointer press made focusVisible false); a no-op if not built.
	focusThumb := func(k int) {
		if k == 0 {
			if lowEl.Valid() {
				lowEl.Focus()
			}
		} else if highEl.Valid() {
			highEl.Focus()
		}
	}

	dragging := -1    // -1 none, -2 coincident thumbs awaiting direction, 0 low, 1 high
	bubbleThumb := -1 // thumb whose non-resident popover shows, -1 none
	gestureActive := false
	var pressX float32

	pointerHandler := func(ev ui.PointerEvent) {
		if cfg.disabled {
			return
		}
		rb := root.Bounds()
		lx, ly := ev.Window.X-rb.X, ev.Window.Y-rb.Y
		switch ev.Kind {
		case ui.PointerPress:
			gestureActive = ev.Button == 0
			if ev.Button != 0 {
				dragging, bubbleThumb = -1, -1
				return
			}
			hit := hitThumb(lx, ly)
			if hit == -2 {
				dragging, pressX, bubbleThumb = -2, lx, 1
				focusThumb(1)
				root.Repaint()
				return
			}
			k := hit
			if k < 0 {
				target := targetAt(lx)
				k = 0
				if math.Abs(target-dv(0)) > math.Abs(target-dv(1)) {
					k = 1
				}
			}
			dragging, bubbleThumb = k, k
			focusThumb(k)
			setThumb(k, targetAt(lx))
			root.Repaint()
		case ui.PointerMove:
			if !gestureActive || dragging == -1 || ev.Button != 0 {
				return
			}
			if dragging == -2 {
				if lx == pressX {
					return
				}
				moveRight := lx > pressX
				if ui.Current().Direction() == ui.RightToLeft {
					// RTL: physical right decreases the value, so it drags the
					// low thumb (the reverse of LTR's physical right -> high).
					moveRight = !moveRight
				}
				if moveRight {
					dragging = 1
				} else {
					dragging = 0
				}
				bubbleThumb = dragging
				focusThumb(dragging)
			}
			setThumb(dragging, targetAt(lx))
			root.Repaint()
		case ui.PointerRelease:
			wasActive := gestureActive
			gestureActive, dragging, bubbleThumb = false, -1, -1
			if wasActive && cfg.onAfter != nil {
				cfg.onAfter()
			}
			root.Repaint()
		case ui.PointerCancel:
			gestureActive, dragging, bubbleThumb = false, -1, -1
			root.Repaint()
		}
	}
	keyHandler := func(k int) func(ui.KeyEvent) bool {
		return func(ke ui.KeyEvent) bool {
			if cfg.disabled || ke.Mods != 0 {
				return false
			}
			cur := sigs[k].Peek()
			from, to := boundsFor(k)
			key := ke.Key
			if ui.Current().Direction() == ui.RightToLeft {
				switch key {
				case ui.KeyLeft:
					key = ui.KeyRight
				case ui.KeyRight:
					key = ui.KeyLeft
				}
			}
			if len(marks) > 0 {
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
				case ui.KeyPageUp, ui.KeyPageDown:
					pidx := sliderPageMarkIndex(marks, cur, key == ui.KeyPageUp, sliderLargeStep(cfg.step, lo, hi))
					if pidx < 0 {
						return true
					}
					setThumb(k, marks[pidx].value)
					return true
				default:
					return false
				}
				setThumb(k, marks[idx].value)
				return true
			}
			step := cfg.step
			if step <= 0 {
				step = (hi - lo) / 100
				if !validRange || step < 0 {
					step = 0
				}
			}
			large := sliderLargeStep(cfg.step, lo, hi)
			var target float64
			switch key {
			case ui.KeyLeft, ui.KeyDown:
				target = cur - step
			case ui.KeyRight, ui.KeyUp:
				target = cur + step
			case ui.KeyPageDown:
				target = cur - large
			case ui.KeyPageUp:
				target = cur + large
			case ui.KeyHome:
				target = from
			case ui.KeyEnd:
				target = to
			default:
				return false
			}
			setThumb(k, target)
			return true
		}
	}

	root = ui.Box().Style(
		s.Height(height),
		s.AlignSelf(s.Stretch),
		s.Shrink(1),
		s.Padding(dip5, dip14),
		s.Position(s.Relative),
	)
	root.Children(func() {
		// rail spans the track: root-x + 14 .. root-x + rootW - 14, and is the
		// full 29-DIP control height (its midline is the track's midline at
		// 14.5). Thumb hit boxes are 32 wide and 29 high, so their accessible
		// bounds fit the control and never need clipping.
		rail := ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(dip14), s.Right(dip14),
			s.Top(0), s.Height(dip29),
		)
		rail.Children(func() {
			for k := 0; k < 2; k++ {
				kk := k
				thumb := ui.Box().Style(
					s.Position(s.Absolute),
					s.Top(0),
					s.Width(dip32), s.Height(dip29),
					s.Radius(dip16),
					s.Margin(0, 0, 0, -dip16),
					s.Dynamic(func() s.Attr {
						// Read both through Get so the style follows either
						// signal moving (the other thumb's value changes the
						// display only when crossed/clamped, but it is cheap),
						// and pos reads the live direction so RTL mirrors the
						// thumb (and its accessible bounds) to the right-hand
						// minimum. It is the same physical fraction as drawing.
						low.Get()
						high.Get()
						return s.Left(s.Percent(pos(kk) * 100))
					}),
				)
				// Now follows the displayed clamp, not the raw user signal:
				// MyGo's Range accepts a derived func() float64; reading both
				// signals through Get subscribes it to either signal, and its
				// binding only updates access props (no signal write, no
				// OnChange/OnAfterChange, no layout or repaint change).
				thumb.Role(ui.RoleSlider).Range(lo, hi, func() float64 {
					low.Get()
					high.Get()
					return display(kk)
				})
				// A disabled thumb must not advertise itself as focusable:
				// MyGo computes the accessible Focusable state from the node's
				// own flag, while Disabled alone only inherits the disabled
				// state down to children. Not making it Focusable at all also
				// keeps Tab and Focus() off it.
				if !cfg.disabled {
					thumb = thumb.Focusable()
				}
				if cfg.step > 0 {
					thumb = thumb.Step(cfg.step)
				}
				if cfg.label != "" {
					thumb.Label(cfg.label)
				}
				thumb.OnPointer(pointerHandler)
				thumb.OnKey(keyHandler(kk))
				if kk == 0 {
					lowEl = thumb
				} else {
					highEl = thumb
				}
			}
		})
	})
	root.Disabled(cfg.disabled).DimDisabled(false)
	if cfg.onChange != nil {
		root.OnChange(cfg.onChange)
	}
	root.OnPointer(pointerHandler)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		x0 := r.X + 14
		w := r.W - 28
		if w < 0 {
			w = 0
		}
		trackY := r.Y + 5 + 8
		const trackH = float32(3)
		d0, d1 := dv(0), dv(1)
		f0, f1 := pos(0), pos(1)
		fl, fh := f0, f1
		if fl > fh {
			fl, fh = fh, fl
		}
		activeLo, activeHi := d0, d1
		if activeLo > activeHi {
			activeLo, activeHi = activeHi, activeLo
		}
		track := ui.Rect{X: x0, Y: trackY, W: w, H: trackH}
		p.Fill(track, tok.FillContent, 3)
		fillW := w * (fh - fl)
		if fillW > 0 {
			fill := ui.Rect{X: x0 + w*fl, Y: trackY, W: fillW, H: trackH}
			p.Fill(fill, fillColor, 3)
			if cfg.disabled {
				p.Fill(fill, pureWhite.Alpha(0.6), 3)
			}
		}
		for _, t := range ticks {
			tcx := x0 + w*mirror(t.pos)
			tr := ui.Rect{X: tcx - 3.5, Y: trackY + trackH/2 - 3.5, W: 7, H: 7}
			tc := tok.FillContent
			active := validRange && t.value >= activeLo && t.value <= activeHi
			if active {
				tc = fillColor
			}
			p.Fill(tr, tc, 3.5)
			if cfg.disabled && active {
				p.Fill(tr, pureWhite.Alpha(0.6), 3.5)
			}
		}
		if len(marks) > 0 {
			markY := trackY + trackH + dip8 + dip10
			markStyle := s.Of(s.FontSize(tok.FontSize(3)), s.MaxLines(1))
			for _, m := range marks {
				line := p.ShapeText(m.text, markStyle, w)
				if line == nil {
					continue
				}
				mx := clampFinite(x0+w*mirror(m.pos)-line.Width/2, x0, x0+w-line.Width)
				mc := tok.Text
				if validRange && m.value >= activeLo && m.value <= activeHi {
					mc = fillColor
				}
				if cfg.disabled {
					mc = mc.Alpha(0.4)
				}
				p.Text(line, mx, markY, mc)
			}
		}
		cy := trackY + trackH/2
		// Both thumbs are painted, low first and high last (the high thumb is
		// on top where they coincide).
		for k := 0; k < 2; k++ {
			f := f0
			if k == 1 {
				f = f1
			}
			cx := x0 + w*f
			thumb := ui.Rect{X: cx - 14, Y: cy - 14, W: 28, H: 28}
			shadowAlpha := float32(0.12)
			if cfg.disabled {
				shadowAlpha = 0.06
			}
			p.Shadow(thumb, 14, 0, 2, 5, 0, overlayBlack(shadowAlpha))
			p.Fill(thumb, tok.TextLightSolid, 14)
			iconColor := fillColor
			if cfg.disabled {
				iconColor = fillColor.Alpha(0.4)
			}
			if iconSVG != nil {
				p.Icon(iconSVG, ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, iconColor)
			} else {
				ix, iy := cx-6, cy-6
				p.Fill(ui.Rect{X: ix + 5, Y: iy, W: 2, H: 12}, iconColor, 1)
				p.Fill(ui.Rect{X: ix, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
				p.Fill(ui.Rect{X: ix + 10, Y: iy + 2, W: 2, H: 8}, iconColor, 1)
			}
		}
		// One bubble per thumb: resident draws both, otherwise only the pressed
		// thumb (bubbleThumb) while it is held. Each is anchored to its own thumb
		// and clamped to the control's horizontal bounds.
		if cfg.popover {
			for k := 0; k < 2; k++ {
				if !cfg.residentPopover && (bubbleThumb != k || cfg.disabled) {
					continue
				}
				val := d0
				f := f0
				if k == 1 {
					val, f = d1, f1
				}
				text := formatStepper(val)
				if cfg.popoverFormat != nil {
					text = cfg.popoverFormat(val)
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
				drawMobilePopoverArrow(p, bubble, ui.Rect{X: anchorX - 14, Y: cy - 14, W: 28, H: 28}, ui.SideTop, popBG)
				if line != nil {
					p.Text(line, bubble.X+(bubble.W-textW)/2, bubble.Y+(bubble.H-textH)/2, tok.TextLightSolid)
				}
			}
		}
	})
	ui.Effect(func() {
		low.Get()
		high.Get()
		root.Repaint()
	})
	return root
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
	empty         *ui.Signal[bool]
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
// nil 恢复默认显示；返回空串会显示为空。启用 StepperAllowEmpty 且处于空态时，
// 空串显示优先于本 formatter（不调用 formatter）。
func StepperFormatter(fn func(value float64) string) StepperOption {
	return func(c *stepperConfig) { c.formatter = fn }
}

// StepperParser 自定义输入解析（对应 antd-mobile parser；本地只收去首尾空白后
// 的非空文本）。非 nil 时替代默认 ParseFloat 把键入文本转成 float64；返回 NaN/
// Inf 不提交且不改信号（启用 StepperAllowEmpty 时按空态处理：置 empty=true 并
// 触发一次 OnChange），合法值仍走既有范围/步长/精度归一与 OnChange。不改变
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
// 范围/步长/OnChange、焦点/读屏与既有视觉保持，区别于 StepperDisabled 的整组
// 禁用/淡化。启用 StepperAllowEmpty 时只读不阻止 +/- 从空态（底数 0）起步。
func StepperInputReadOnly(b bool) StepperOption {
	return func(c *stepperConfig) { c.inputReadOnly = b }
}

// StepperAllowEmpty 传入外部受控的逻辑空态信号（对应 antd-mobile allowEmpty，
// 加法式扩展；nil option 或 nil 信号等同未传，完全保持旧行为、旧画面与旧
// OnChange 语义）。value 仍始终保留最近一次数值（不以 NaN 代替空），empty 是
// 独立的逻辑空态真源：
//
//   - empty.Peek()==true 时，无论聚焦还是失焦都显示空串（空态优先于 formatter/
//     digits），不写 value；聚焦空态开始键入后显示键入原文，并按解析结果提交
//     或回到空态。
//   - 用户把输入清空（去首尾空白后为空）时，若尚未 empty，则置 empty=true 并
//     调用一次 OnChange，保留 value；重复清空不重复回调。
//   - 启用本选项时，无法解析的文本（默认 ParseFloat 失败）或 parser 返回 NaN/
//     Inf 也按空态处理（置 empty=true，尚未 empty 时调用一次 OnChange，保留
//     value）；聚焦期间保留键入原文，失焦显示空串。未启用时这些输入仍按旧
//     行为不提交、失焦回显旧值。
//   - 空态下点 +/- 以 0 为底数做 0±step 再走既有范围/步长/精度归一；空态下
//     按 Up/Down 为 0±step、Home 为下界、End 为上界（均归一）。动作会清
//     empty=false 并写值，即使结果等于保留的旧 value 也调用一次 OnChange（空
//     →数值是一次有效变化）；空态下加减按钮不会因 min/max 被判为边界禁用，
//     StepperDisabled 仍全禁；StepperInputReadOnly 只锁输入文本（以及既有
//     键盘步进拦截），不阻止 +/- 从空态起步。
//   - 程序写入 empty.Set(true) 只显示空串、写入 empty.Set(false) 只显示当前
//     value 的格式化文本，均不触发 OnChange；外部 value.Set(v) 到不同数值时
//     自动清 empty=false（Watch 同步，不触发 OnChange）。若外部把 value 设回
//     与保留值相同的数，Signal 等值不唤醒，无法自动清空，需显式 empty.Set(false)。
//   - 失焦时仍为空保持 empty、显示空串、不写 value、不重复 OnChange；
//     StepperOnFocus/StepperOnBlur 回调照旧；OnChange 只由用户动作导致的有效
//     变化（数值变化或空↔数值）各触发一次，程序写入不回调。
//
// 本选项只覆盖空态；antd-mobile 的 stringMode 与独立 StepperNullable 入口不在
// 范围内。
func StepperAllowEmpty(empty *ui.Signal[bool]) StepperOption {
	return func(c *stepperConfig) { c.empty = empty }
}

// StepperOnChange 值变化回调（对应 antd-mobile onChange，本地无参数，调用时
// value/empty 信号已是新值）。仅由用户动作导致的有效变化触发，一次动作至多
// 一次：数值变化，或启用 StepperAllowEmpty 后的空↔数值（含空态动作结果等于
// 保留旧值）；程序写入不回调。
func StepperOnChange(fn func()) StepperOption { return func(c *stepperConfig) { c.onChange = fn } }

// StepperAriaLabel 无障碍朗读名。
func StepperAriaLabel(label string) StepperOption { return func(c *stepperConfig) { c.label = label } }

// stepperHeight 步进器高度（antd-mobile 组件基准 28px）。
const stepperHeight = float32(28)

// Stepper 受控步进器（值由信号绑定；antd-mobile 的「− 值 +」外观）：
//
//	v := ui.NewSignal(1.0)
//	antmobile.Stepper(v, antmobile.StepperRange(0, 10), antmobile.StepperStep(1))
//
// 传入 StepperAllowEmpty 可用第二个受控信号表示逻辑空态；未传时行为与旧版一致。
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
	allowEmpty := cfg.empty != nil
	shown := func() string {
		if allowEmpty && cfg.empty.Peek() {
			return ""
		}
		return display(value.Peek())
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
	// emptyChangedByUs 标记 Stepper 自身改写 empty（用户清空/提交、外部
	// value.Set 自动清空）：此时显示文字已由输入框原文或动作处理函数决定，空态
	// 的 Watch 只同步外部 empty.Set，避免覆盖聚焦期间用户键入的原文。
	emptyChangedByUs := false
	commit := func(v float64) {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		v = normalize(v)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return
		}
		if !allowEmpty {
			if v == value.Peek() {
				return
			}
			value.Set(v)
			if cfg.onChange != nil {
				cfg.onChange()
			}
			return
		}
		wasEmpty := cfg.empty.Peek()
		changed := v != value.Peek()
		if !wasEmpty && !changed {
			return
		}
		if changed {
			value.Set(v)
		}
		if wasEmpty {
			// 空 → 数值是一次有效变化：即使结果等于保留的旧值，也清空并回调。
			emptyChangedByUs = true
			cfg.empty.Set(false)
		}
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}
	clearEmpty := func() {
		if !allowEmpty || cfg.empty.Peek() {
			return
		}
		emptyChangedByUs = true
		cfg.empty.Set(true)
		if cfg.onChange != nil {
			cfg.onChange()
		}
	}

	focused := false
	text := ui.NewSignal(shown())
	if !allowEmpty {
		ui.Watch(value.Get, func(v, _ float64) {
			if !focused {
				text.Set(display(v))
			}
		})
	} else {
		// allowEmpty 下 value 的 Watch 负责把外部 value.Set 到不同值同步成非空，
		// 并在非聚焦时刷新显示；初始 apply 不得把初始 empty=true 清掉。
		first := true
		ui.Watch(value.Get, func(v, prev float64) {
			if first {
				first = false
				return
			}
			if v != prev && cfg.empty.Peek() {
				emptyChangedByUs = true
				cfg.empty.Set(false)
			}
			if !focused {
				text.Set(shown())
			}
		})
		// empty 的 Watch 只处理程序/外部 empty.Set 的文字同步；Stepper 内部
		// 改写 empty 时显示文字由键入原文或动作处理函数决定。
		ui.Watch(cfg.empty.Get, func(isEmpty, _ bool) {
			if emptyChangedByUs {
				emptyChangedByUs = false
				return
			}
			if isEmpty {
				text.Set("")
				return
			}
			text.Set(display(value.Peek()))
		})
	}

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
			// empty 分支：空态只受整组 disabled 约束，不因 min/max 判为边界禁用。
			off := func() bool {
				v := value.Get()
				if cfg.disabled {
					return true
				}
				if allowEmpty && cfg.empty.Get() {
					return false
				}
				return (down && v <= cfg.min) || (!down && cfg.hasMax && v >= cfg.max)
			}
			btn.Children(func() {
				ui.Dynamic(func() {
					color := tok.Primary
					if off() {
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
			btn.Disabled(off).DimDisabled(false)
			btn.OnClick(func() {
				if allowEmpty && cfg.empty.Peek() {
					// 空态以 0 为底数做 0±step，再走既有归一；即使结果等于保留的
					// 旧 value，commit 也会清 empty 并恰好回调一次 OnChange。
					if down {
						commit(0 - cfg.step)
					} else {
						commit(0 + cfg.step)
					}
					text.Set(shown())
					return
				}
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
				text.Set(shown())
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
					if allowEmpty && cfg.empty.Peek() {
						// 空态优先：即使开启 digits/formatter 也保持空串，不把保留值写回。
						text.Set("")
					} else if cfg.digits >= 0 || cfg.formatter != nil {
						// 聚焦时显示原始数值；失焦后再按 digits/formatter 格式化。
						text.Set(formatStepper(value.Peek()))
					}
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
					return
				}
				// 失焦后回写格式化文本（antd stepper 同）；空态优先显示空串。
				text.Set(shown())
				if cfg.onBlur != nil {
					cfg.onBlur()
				}
			})
			field.OnChange(func() {
				raw := strings.TrimSpace(text.Get())
				if raw == "" {
					if allowEmpty {
						clearEmpty()
					}
					return
				}
				var f float64
				if cfg.parser != nil {
					f = cfg.parser(raw)
				} else {
					var err error
					f, err = strconv.ParseFloat(raw, 64)
					if err != nil {
						if allowEmpty {
							clearEmpty()
						}
						return
					}
				}
				if math.IsNaN(f) || math.IsInf(f, 0) {
					if allowEmpty {
						clearEmpty()
					}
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
					text.Set(shown())
				}
				base := value.Peek()
				if allowEmpty && cfg.empty.Peek() {
					// 空态键盘步进/跳边界按底数 0 起步，不从保留的旧值起跳。
					base = 0
				}
				switch k.Key {
				case ui.KeyUp:
					apply(base + cfg.step)
					return true
				case ui.KeyDown:
					apply(base - cfg.step)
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

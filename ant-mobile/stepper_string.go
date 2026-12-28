package antmobile

import (
	"math/big"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---------- 精确十进制（StepperString 专用） ----------
//
// 值表示为 signed digits / 10^scale 的定点数：digits 是带符号 *big.Int，scale
// >= 0 是小数位数；规范化后 scale>0 时 digits 不被 10 整除，零始终为 digits=0、
// scale=0。加减、比较、按 digits 舍入全部走 big.Int，绝不经过 float64。

type stepperDec struct {
	digits *big.Int // nil 只出现在未初始化的零值；有效十进制始终非 nil
	scale  int
}

func stepperDecZero() stepperDec {
	return stepperDec{digits: new(big.Int)}
}

func stepperDecFromInt64(n int64) stepperDec {
	return stepperDec{digits: big.NewInt(n)}
}

func stepperDecPow10(n int) *big.Int {
	if n <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
}

func stepperDecNormalize(d stepperDec) stepperDec {
	if d.digits == nil || d.digits.Sign() == 0 {
		return stepperDecZero()
	}
	z := new(big.Int).Set(d.digits)
	if d.scale <= 0 {
		return stepperDec{digits: z, scale: 0}
	}
	ten := big.NewInt(10)
	q, r := new(big.Int), new(big.Int)
	scale := d.scale
	for scale > 0 {
		q.QuoRem(z, ten, r)
		if r.Sign() != 0 {
			break
		}
		z.Set(q)
		scale--
	}
	return stepperDec{digits: z, scale: scale}
}

// parseStepperDec 按 StepperString 的十进制语法解析文本：去首尾空白后允许一个
// 可选前导 '-'、若干十进制数字和一个可选小数点；至少一个数字；允许前导零与
// "1."、".5" 两种省略写法；拒绝 '+'、科学计数法、空白内部字符、千分位、下划线
// 与非 ASCII 数字；负零规范化为零。
func parseStepperDec(raw string) (stepperDec, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return stepperDec{}, false
	}
	neg := false
	if s[0] == '-' {
		neg = true
		s = s[1:]
		if s == "" {
			return stepperDec{}, false
		}
	}
	if s[0] == '+' {
		return stepperDec{}, false
	}
	var b strings.Builder
	seenDot := false
	intDigits, fracDigits := 0, 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '.' {
			if seenDot {
				return stepperDec{}, false
			}
			seenDot = true
			continue
		}
		if c < '0' || c > '9' {
			return stepperDec{}, false
		}
		b.WriteByte(c)
		if seenDot {
			fracDigits++
		} else {
			intDigits++
		}
	}
	if intDigits == 0 && fracDigits == 0 {
		return stepperDec{}, false
	}
	z, ok := new(big.Int).SetString(b.String(), 10)
	if !ok {
		return stepperDec{}, false
	}
	if neg && z.Sign() != 0 {
		z.Neg(z)
	}
	return stepperDecNormalize(stepperDec{digits: z, scale: fracDigits}), true
}

// String 返回规范化十进制串：无前导零、无小数尾零、整数不带小数点、零不带符号。
func (d stepperDec) String() string {
	if d.digits == nil || d.digits.Sign() == 0 {
		return "0"
	}
	if d.scale == 0 {
		return d.digits.String()
	}
	neg := d.digits.Sign() < 0
	mag := new(big.Int).Abs(d.digits).String()
	if len(mag) <= d.scale {
		mag = strings.Repeat("0", d.scale-len(mag)+1) + mag
	}
	out := mag[:len(mag)-d.scale] + "." + mag[len(mag)-d.scale:]
	if neg {
		return "-" + out
	}
	return out
}

func stepperDecCmp(a, b stepperDec) int {
	av, bv := a.digits, b.digits
	if av == nil {
		av = new(big.Int)
	}
	if bv == nil {
		bv = new(big.Int)
	}
	switch {
	case a.scale == b.scale:
		return av.Cmp(bv)
	case a.scale < b.scale:
		return new(big.Int).Mul(av, stepperDecPow10(b.scale-a.scale)).Cmp(bv)
	default:
		return av.Cmp(new(big.Int).Mul(bv, stepperDecPow10(a.scale-b.scale)))
	}
}

func stepperDecAdd(a, b stepperDec) stepperDec {
	if a.digits == nil {
		a = stepperDecZero()
	}
	if b.digits == nil {
		b = stepperDecZero()
	}
	scale := a.scale
	if b.scale > scale {
		scale = b.scale
	}
	x := new(big.Int).Mul(a.digits, stepperDecPow10(scale-a.scale))
	y := new(big.Int).Mul(b.digits, stepperDecPow10(scale-b.scale))
	x.Add(x, y)
	return stepperDecNormalize(stepperDec{digits: x, scale: scale})
}

func stepperDecSub(a, b stepperDec) stepperDec {
	if b.digits == nil {
		return stepperDecNormalize(a)
	}
	return stepperDecAdd(a, stepperDec{digits: new(big.Int).Neg(b.digits), scale: b.scale})
}

// stepperDecRound 把 d 按 digits 位小数舍入：平局远离零（四舍五入；1.005→1.01、
// -1.005→-1.01），与 mini-decimal toFixed 的 half-up 语义一致。digits<0 不取整。
func stepperDecRound(d stepperDec, digits int) stepperDec {
	d = stepperDecNormalize(d)
	if digits < 0 || d.digits == nil || d.digits.Sign() == 0 || d.scale <= digits {
		return d
	}
	div := stepperDecPow10(d.scale - digits)
	abs := new(big.Int).Abs(d.digits)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(abs, div, r)
	if new(big.Int).Lsh(r, 1).Cmp(div) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if d.digits.Sign() < 0 {
		q.Neg(q)
	}
	return stepperDecNormalize(stepperDec{digits: q, scale: digits})
}

// stepperDecFixed 返回 d 的固定 digits 位小数显示：先按 stepperDecRound 舍入，
// 再补齐尾零；digits<0 返回规范化串。负零舍入后不带负号。
func stepperDecFixed(d stepperDec, digits int) string {
	if digits < 0 {
		return d.String()
	}
	r := stepperDecRound(d, digits)
	if r.digits == nil || r.digits.Sign() == 0 {
		if digits == 0 {
			return "0"
		}
		return "0." + strings.Repeat("0", digits)
	}
	neg := r.digits.Sign() < 0
	mag := new(big.Int).Abs(r.digits)
	if r.scale < digits {
		mag.Mul(mag, stepperDecPow10(digits-r.scale))
	}
	out := mag.String()
	if digits == 0 {
		if neg {
			return "-" + out
		}
		return out
	}
	if len(out) <= digits {
		out = strings.Repeat("0", digits-len(out)+1) + out
	}
	out = out[:len(out)-digits] + "." + out[len(out)-digits:]
	if neg {
		return "-" + out
	}
	return out
}

// ---------- StepperString ----------

// StepperStringOption 定制 StepperString。
type StepperStringOption func(*stepperStringConfig)

type stepperStringConfig struct {
	min, max       stepperDec
	hasMin, hasMax bool
	step           stepperDec
	digits         int
	formatter      func(string) string
	parser         func(string) string
	onFocus        func()
	onBlur         func()
	disabled       bool
	inputReadOnly  bool
	onChange       func()
	label          string
	empty          *ui.Signal[bool]
}

// StepperStringRange 设置闭区间 [min, max]（十进制字符串；空串表示该端不限）。
// 默认两端都不限（与数值 Stepper 的默认 min=0 不同）：空态下 +/- 仍以 0 为底数
// 做 0±step，只有设置过 min 时才会钳到非负/下界。min 或 max 为空或非法时只忽略
// 该端；两端都有效但 min>max 时整段区间视为无效配置、两端均不钳制（不交换边界）。
// 范围比较全部走精确十进制。键盘 Home 仅在设置 min 时生效，End 仅在设置 max 时
// 生效。
func StepperStringRange(min, max string) StepperStringOption {
	return func(c *stepperStringConfig) {
		c.hasMin, c.hasMax = false, false
		c.min, c.max = stepperDec{}, stepperDec{}
		lo, lok := parseStepperDec(min)
		hi, hok := parseStepperDec(max)
		switch {
		case lok && hok:
			if stepperDecCmp(lo, hi) > 0 {
				return
			}
			c.min, c.max = lo, hi
			c.hasMin, c.hasMax = true, true
		case lok:
			c.min, c.hasMin = lo, true
		case hok:
			c.max, c.hasMax = hi, true
		}
	}
}

// StepperStringStep 设置步长（十进制字符串，默认 "1"；空串、0、负数与非法文本
// 回退默认 "1"）。步长只用于 +/- 按钮、Up/Down 以及空态下以 0 为底数的加减；键入
// 文本不会按 step 网格吸附（对齐 antd-mobile stringMode 的 setValueWithCheck：
// 输入只走范围钳制 + digits 舍入）。步长必须是正数。
func StepperStringStep(step string) StepperStringOption {
	return func(c *stepperStringConfig) {
		d, ok := parseStepperDec(step)
		if !ok || d.digits == nil || d.digits.Sign() <= 0 {
			c.step = stepperDecFromInt64(1)
			return
		}
		c.step = d
	}
}

// StepperStringDigits 设置固定小数位数（-1 表示不限，默认 -1；任意 n<0 等价 -1）。
// n>=0 时：提交值/步进结果按 n 位小数舍入（绝对值 half-up：四舍五入，平局远离
// 零，例如 1.005→1.01、-1.005→-1.01），随后再次按 min/max 钳制（范围优先，舍入
// 不能把值带出区间）；非聚焦默认显示为固定 n 位（补零），聚焦时显示规范化原始值。
// formatter 只接管显示，digits 的舍入仍作用于写回的数值。与数值 Stepper 的
// float64 取整不同，这里全程精确十进制。
func StepperStringDigits(n int) StepperStringOption {
	return func(c *stepperStringConfig) {
		if n < 0 {
			n = -1
		}
		c.digits = n
	}
}

// StepperStringFormatter 自定义非聚焦显示：接收规范化十进制串（无前导零/小数
// 尾零），返回显示文本；nil 恢复默认（digits 固定小数位或规范化串）。只影响显示，
// 不改变 value 信号、解析、步长、范围、OnChange 或键盘；聚焦时仍显示规范化原始
// 值，失焦或 +/- /键盘步进后重新调用。返回空串会显示为空但不置逻辑空态。启用
// StepperStringAllowEmpty 且处于空态时，空串优先于 formatter（不调用）；外部/初始
// 的非法十进制原样显示，也不调用 formatter。
func StepperStringFormatter(fn func(string) string) StepperStringOption {
	return func(c *stepperStringConfig) { c.formatter = fn }
}

// StepperStringParser 自定义用户输入解析：只在输入框 OnChange 收到非空、已
// TrimSpace 的文本时调用（对应 antd-mobile parser），替代默认十进制解析；返回
// 十进制字符串（仍按同一语法解析，可含首尾空白与前导零）。不用于外部 value、
// +/- 按钮、Up/Down/Home/End 或失焦显示。返回空串、'+'、科学计数法等非法文本时
// 按无效输入处理：未启用 StepperStringAllowEmpty 时保持旧行为（不提交、失焦回显
// 旧显示）；启用时按空态处理（置 empty=true，尚未空时 OnChange 一次）。nil 恢复
// 默认解析。
func StepperStringParser(fn func(string) string) StepperStringOption {
	return func(c *stepperStringConfig) { c.parser = fn }
}

// StepperStringAllowEmpty 传入外部受控的逻辑空态信号；nil option 或 nil 信号等同
// 未传，保持无空态时的旧行为/画面。value 继续保留最近有效十进制串（不写空串代替
// 空态），empty 是独立真源。语义与数值 Stepper 的 StepperAllowEmpty 对齐并适配
// 字符串：
//
//   - empty.Peek()==true 时无论聚焦/失焦都显示空串（空态优先于 formatter/digits），
//     不写 value；聚焦空态开始键入后显示键入原文，按解析结果提交或回空态。
//   - 用户清空输入（TrimSpace 后为空）时，若尚未 empty，置 empty=true 并调用一次
//     OnChange，保留 value；重复清空不重复回调。
//   - 启用本选项时，无法解析的输入或 parser 返回非法十进制也按空态处理（置
//     empty=true，尚未空时 OnChange 一次，保留 value）；聚焦期间保留键入原文，
//     失焦显示空串。未启用时这些输入不提交、失焦回显旧显示。
//   - 空态下 +/- 以 0 为底数做 0±step 再走范围/digits 归一；Up/Down 同理，Home=
//     min（已设置时）、End=max（已设置时），均归一。动作清 empty=false 并写规范值；
//     即使结果与保留值解析相等也清空并调用一次 OnChange（空→数值是一次变化）。
//     空态下按钮不会因 min/max 被判边界禁用（disabled 仍全禁）；inputReadOnly 只锁
//     输入文本与既有键盘拦截，不阻止 +/- 从空态起步。
//   - 程序 empty.Set(true) 只显示空串、empty.Set(false) 只显示当前 value 的显示文本
//     （空态时保留的 value 仍参与显示），均不触发 OnChange；外部 value.Set 到不同
//     的原始字符串（即使解析值相等，如 "1.2"→"1.20"）会自动清 empty=false（Watch
//     同步，不触发 OnChange）。若外部把 value 设回与当前完全相同的字符串，Signal
//     等值不唤醒，无法自动清空，需显式 empty.Set(false)。
//   - 失焦时仍为空保持 empty、显示空串、不写 value、不重复 OnChange；
//     StepperStringOnFocus/StepperStringOnBlur 照旧；OnChange 只由用户动作导致的
//     有效变化（解析值变化或空↔数值）各触发一次，程序写入不回调。
func StepperStringAllowEmpty(empty *ui.Signal[bool]) StepperStringOption {
	return func(c *stepperStringConfig) { c.empty = empty }
}

// StepperStringDisabled 整组禁用（输入框不可聚焦/淡化，加减按钮禁用，不响应键入
// 与键盘步进）。空态下也全禁。
func StepperStringDisabled(b bool) StepperStringOption {
	return func(c *stepperStringConfig) { c.disabled = b }
}

// StepperStringInputReadOnly 输入框只读（对应 antd-mobile inputReadOnly，默认
// false）：true 时不接受输入框键入，也停用本地既有 Up/Down/Home/End 步进；+/-
// 按钮、范围/步长/OnChange、焦点/读屏与静态视觉保持，区别于 StepperStringDisabled
// 的整组禁用淡化。只读不阻止 +/- 从空态（底数 0）起步。
func StepperStringInputReadOnly(b bool) StepperStringOption {
	return func(c *stepperStringConfig) { c.inputReadOnly = b }
}

// StepperStringOnFocus 输入框获得焦点时回调（对应 antd-mobile Stepper 继承的
// onFocus，本地无事件对象）。仅在真实焦点进入时触发：内部先设置聚焦状态并把
// 文本切为规范化原始值（空态为空串），再调用本回调；不改 value/范围/步长/
// OnChange；程序 Set 不触发，已聚焦时再次 Focus 由引擎过滤不重复。
func StepperStringOnFocus(fn func()) StepperStringOption {
	return func(c *stepperStringConfig) { c.onFocus = fn }
}

// StepperStringOnBlur 输入框失去焦点时回调（对应 antd-mobile Stepper 继承的
// onBlur，本地无事件对象）。仅在真实焦点离开时触发：内部先退出聚焦状态并回写
// digits/formatter/默认显示（空态为空串；聚焦期间的非法原文被丢弃），再调用本
// 回调；不改 value/OnChange；已失焦后再次点击外部不重复。
func StepperStringOnBlur(fn func()) StepperStringOption {
	return func(c *stepperStringConfig) { c.onBlur = fn }
}

// StepperStringOnChange 值变化回调（对应 antd-mobile onChange，本地无参数，调用时
// value/empty 信号已是新值）。仅由用户动作导致的有效变化触发，一次动作至多一次：
// 规范化后的解析值实际变化（忽略前导零/尾零等表示差异），或启用
// StepperStringAllowEmpty 后的空↔数值（含空态动作结果与保留值解析相等）；程序
// 写入不回调。
func StepperStringOnChange(fn func()) StepperStringOption {
	return func(c *stepperStringConfig) { c.onChange = fn }
}

// StepperStringAriaLabel 无障碍朗读名（与数值 Stepper 一致：绑在内部输入框的
// RoleTextField 上；未设置时不额外命名）。
func StepperStringAriaLabel(label string) StepperStringOption {
	return func(c *stepperStringConfig) { c.label = label }
}

// StepperString 是字符串值的受控步进器（对应 antd-mobile Stepper 的 stringMode）：
// 与 Stepper 相同的「− 值 +」固定 100×28 外观、焦点/禁用/只读/空态/读屏与 RTL
// 行为，但值模型是 *ui.Signal[string] 与精确十进制运算，不经过 float64。
//
// 十进制语法：去首尾空白后，允许一个可选前导 '-'、十进制数字与至多一个小数点；
// 至少一个数字；允许前导零以及 "12."、".5" 两种省略写法。不接受 '+'、科学计数法
// （"1e3"）、千分位、下划线、内部空白、非 ASCII 数字、空串或单独 "-"/"."。规范化
// 结果省略前导零与小数尾零，负零写成 "0"（"-0.00"→"0"）。
//
// 默认：step="1"，范围两端不限，digits=-1（不取整/不补零），无 formatter/parser，
// 无空态信号。value 是受控信号（nil 会 panic）；用户动作写回规范化后的十进制串，
// 程序写入的 value 不会被控制改写（只按十进制解析用于显示/运算），OnChange 只在
// 用户动作使解析值实际变化或空↔数值时调用一次，程序写入不回调。
//
// 归一：键入/提交先按 min/max 钳制，再按 digits 舍入并再次钳制（范围优先）；键入
// 文本不按 step 网格吸附（对齐上游 stringMode 的 setValueWithCheck，step 只用于
// +/-、Up/Down）。非聚焦默认显示规范化值（digits>=0 固定小数位），聚焦显示规范化
// 原始值；formatter 只替换非聚焦显示；初始/外部引入的非法十进制串（含初始 ""）
// 原样显示且不被改写，算术与按钮边界按其底数 0 处理。
//
// 与数值 Stepper 一样保留 RoleTextField + 朗读名，不引入 spinbutton/aria-valuenow
// 或新 Locale 文案；加减按钮复用 loc().StepDown/StepUp。stringMode 与数值 Stepper
// 独立共存，不影响旧 Stepper/StepperAllowEmpty。未提供自定义图标选项（数值 Stepper
// 也没有对应能力）；不提供 StepperNullable 双入口、科学计数法、长按连发等扩展。
func StepperString(value *ui.Signal[string], opts ...StepperStringOption) ui.Element {
	if value == nil {
		panic("antmobile.StepperString: value signal must not be nil")
	}
	cfg := stepperStringConfig{step: stepperDecFromInt64(1), digits: -1}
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

	displayDec := func(d stepperDec) string {
		if cfg.formatter != nil {
			return cfg.formatter(d.String())
		}
		if cfg.digits >= 0 {
			return stepperDecFixed(d, cfg.digits)
		}
		return d.String()
	}
	allowEmpty := cfg.empty != nil
	// shown 是非聚焦的格式化显示文本；空态优先，非法外部/初始原文原样显示。
	shown := func() string {
		if allowEmpty && cfg.empty.Peek() {
			return ""
		}
		raw := value.Peek()
		d, ok := parseStepperDec(raw)
		if !ok {
			return raw
		}
		return displayDec(d)
	}
	// focusShown 是聚焦时的原始文本：空态为空串；合法值显示规范化串（不补零/不
	// 套 formatter）；非法外部原文原样显示。
	focusShown := func() string {
		if allowEmpty && cfg.empty.Peek() {
			return ""
		}
		raw := value.Peek()
		d, ok := parseStepperDec(raw)
		if !ok {
			return raw
		}
		return d.String()
	}
	normalize := func(d stepperDec) stepperDec {
		if cfg.hasMin && stepperDecCmp(d, cfg.min) < 0 {
			d = cfg.min
		}
		if cfg.hasMax && stepperDecCmp(d, cfg.max) > 0 {
			d = cfg.max
		}
		if cfg.digits >= 0 {
			d = stepperDecRound(d, cfg.digits)
			// 范围优先：舍入不能把值带出 min/max。
			if cfg.hasMin && stepperDecCmp(d, cfg.min) < 0 {
				d = cfg.min
			}
			if cfg.hasMax && stepperDecCmp(d, cfg.max) > 0 {
				d = cfg.max
			}
		}
		return d
	}

	// emptyChangedByUs 标记 StepperString 自身改写 empty（用户清空/提交、外部
	// value.Set 自动清空）：此时显示文字已由键入原文或动作处理函数决定，empty 的
	// Watch 只同步外部 empty.Set，避免覆盖聚焦期间用户键入的原文。
	emptyChangedByUs := false
	commit := func(d stepperDec) {
		d = normalize(d)
		wasEmpty := allowEmpty && cfg.empty.Peek()
		prevRaw := value.Peek()
		prev, prevOK := parseStepperDec(prevRaw)
		changed := !prevOK || stepperDecCmp(prev, d) != 0
		if !wasEmpty && !changed {
			return
		}
		canon := d.String()
		if canon != prevRaw {
			value.Set(canon)
		}
		if wasEmpty {
			// 空 → 数值是一次有效变化：即使解析结果等于保留值，也清空并回调。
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
		ui.Watch(value.Get, func(_, _ string) {
			if !focused {
				text.Set(shown())
			}
		})
	} else {
		// allowEmpty 下 value 的 Watch 负责把外部 value.Set 到不同原始字符串同步
		// 成非空，并在非聚焦时刷新显示；初始 apply 不得把初始 empty=true 清掉。
		first := true
		ui.Watch(value.Get, func(v, prev string) {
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
		// empty 的 Watch 只处理程序/外部 empty.Set 的文字同步；内部改写 empty 时
		// 显示文字由键入原文或动作处理函数决定。
		ui.Watch(cfg.empty.Get, func(isEmpty, _ bool) {
			if emptyChangedByUs {
				emptyChangedByUs = false
				return
			}
			if isEmpty {
				text.Set("")
				return
			}
			text.Set(shown())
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
			// 非法/空字符串 value 按 0 作为边界与步进底数（对齐上游 invalid decimal 的
			// 加法底数），不左右按钮可用性造成意外禁用。
			off := func() bool {
				raw := value.Get()
				if cfg.disabled {
					return true
				}
				if allowEmpty && cfg.empty.Get() {
					return false
				}
				d, ok := parseStepperDec(raw)
				if !ok {
					d = stepperDecZero()
				}
				if down {
					return cfg.hasMin && stepperDecCmp(d, cfg.min) <= 0
				}
				return cfg.hasMax && stepperDecCmp(d, cfg.max) >= 0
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
			// 边界与整组禁用都暴露 disabled 语义（不可聚焦/点击），但不进入
			// ButtonBase 默认的整块淡化（只有图标变灰，与 antd 一致）。
			btn.Disabled(off).DimDisabled(false)
			btn.OnClick(func() {
				if allowEmpty && cfg.empty.Peek() {
					// 空态以 0 为底数做 0±step，再走范围/digits 归一；即使结果等于
					// 保留值，commit 也会清 empty 并恰好回调一次 OnChange。
					if down {
						commit(stepperDecSub(stepperDecZero(), cfg.step))
					} else {
						commit(stepperDecAdd(stepperDecZero(), cfg.step))
					}
					text.Set(shown())
					return
				}
				cur, ok := parseStepperDec(value.Peek())
				if !ok {
					cur = stepperDecZero()
				}
				if down {
					if cfg.hasMin && stepperDecCmp(cur, cfg.min) <= 0 {
						return
					}
					commit(stepperDecSub(cur, cfg.step))
				} else {
					if cfg.hasMax && stepperDecCmp(cur, cfg.max) >= 0 {
						return
					}
					commit(stepperDecAdd(cur, cfg.step))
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
					// 聚焦显示规范化原始值（不补零/不套 formatter）；空态为空串。
					text.Set(focusShown())
					if cfg.onFocus != nil {
						cfg.onFocus()
					}
					return
				}
				// 失焦后回写格式化显示文本；空态优先空串，非法输入丢弃回显旧值。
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
				parsed := raw
				if cfg.parser != nil {
					parsed = cfg.parser(raw)
				}
				d, ok := parseStepperDec(parsed)
				if !ok {
					if allowEmpty {
						clearEmpty()
					}
					return
				}
				commit(d)
			})
			// 键盘步进：上 / 下方向键按精确 step 调整，Home / End 跳到已设置的
			// 范围边界（Home 无 min / End 无 max 时返回 false 让文本编辑处理）；
			// 空态按底数 0 起步，不从保留旧值起跳。
			field.OnKey(func(k ui.KeyEvent) bool {
				if cfg.disabled || cfg.inputReadOnly || k.Mods != 0 {
					return false
				}
				apply := func(d stepperDec) {
					commit(d)
					text.Set(shown())
				}
				base, ok := parseStepperDec(value.Peek())
				if allowEmpty && cfg.empty.Peek() {
					base, ok = stepperDecZero(), true
				}
				if !ok {
					base = stepperDecZero()
				}
				switch k.Key {
				case ui.KeyUp:
					apply(stepperDecAdd(base, cfg.step))
					return true
				case ui.KeyDown:
					apply(stepperDecSub(base, cfg.step))
					return true
				case ui.KeyHome:
					if cfg.hasMin {
						apply(cfg.min)
						return true
					}
					return false
				case ui.KeyEnd:
					if cfg.hasMax {
						apply(cfg.max)
						return true
					}
					return false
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
	// 朗读名绑在内部 textfield 上（而非只挂在外层 Row），读屏聚焦输入框时才能
	// 读出「购买数量」这类标签；外层 Row 无 role，不需要重复命名。
	return root
}

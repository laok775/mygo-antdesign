package antmobile

import (
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar / CalendarRange / CalendarPicker / CalendarPickerView
// （antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// 两套月视图均按 antd-mobile 源码与样式精确实现：
//   - Calendar / CalendarRange：calendar.css（顶部年月切换、星期行 45px、
//     6×7 网格含相邻月灰字、格高 48、选中整格主色、开始/结束 4px 圆角）；
//   - CalendarPickerView / Range：calendar-picker-view.css（顶部标题 12px
//     内边距 + 45px 星期行 + 64vh 滚动月列表、吸顶月标题 8×20 灰底、格高
//     55、区间内浅主色 rgba(primary,.1)、两端主色 + 4px 圆角、顶部「今日 /
//     开始 / 结束 / 开始/结束」9px 标签）；
//   - CalendarPicker / Range：底部弹层（圆角 8、关闭按钮、确认页脚）。

// 月视图尺寸（组件基准）。
const (
	calendarCellDIP        = float32(48) // 旧 Calendar 日期格高
	calendarWeekMarkDIP    = float32(45) // 星期标题行高
	calendarPickerCellDIP  = float32(55) // CalendarPickerView 日期格高
	calendarPickerBodyRate = float32(0.64)
	calendarPickerMinRate  = float32(0.8)
)

// 月切换箭头（取自 antd-mobile calendar/arrow-left(-double).js 的 SVG 路径）。
const (
	calendarArrowLeftSVG   = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 44 44"><g transform="translate(12,4)" fill="currentColor" fill-rule="nonzero"><path d="M19.4833058,2.71985611 L3.53051139,17.0699744 C3.0173831,17.5315665 2.97522952,18.3220903 3.43630803,18.8357433 L3.43630796,18.8357432 C3.46601289,18.8688164 3.49745845,18.9002801 3.53051133,18.9300007 L19.4833057,33.2801611 C20.1234001,33.8559077 20.1759552,34.8420707 19.6007967,35.4827774 C19.0256382,36.1235263 18.0404824,36.1761351 17.400388,35.6003885 L1.44759367,21.2502703 L1.4475933,21.25027 C1.33208743,21.1463692 1.22220259,21.036372 1.11840792,20.920748 C-0.49302969,19.1256817 -0.345639536,16.3628317 1.4475933,14.7497465 L17.4003877,0.399628282 C18.0404821,-0.176160428 19.0256378,-0.123509422 19.6007963,0.517239417 C20.1759548,1.1579461 20.1233997,2.14410915 19.4833053,2.7198557 L19.4833058,2.71985611 Z"/></g></svg>`
	calendarArrowDoubleSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 44 44"><g transform="translate(7,4)" fill="currentColor" fill-rule="nonzero"><path d="M19.4833058,2.71985611 L3.53051139,17.0699744 C3.0173831,17.5315665 2.97522952,18.3220903 3.43630803,18.8357433 L3.43630796,18.8357432 C3.46601289,18.8688164 3.49745845,18.9002801 3.53051133,18.9300007 L19.4833057,33.2801611 C20.1234001,33.8559077 20.1759552,34.8420707 19.6007967,35.4827774 C19.0256382,36.1235263 18.0404824,36.1761351 17.400388,35.6003885 L1.44759367,21.2502703 L1.4475933,21.25027 C1.33208743,21.1463692 1.22220259,21.036372 1.11840792,20.920748 C-0.49302969,19.1256817 -0.345639536,16.3628317 1.4475933,14.7497465 L17.4003877,0.399628282 C18.0404821,-0.176160428 19.0256378,-0.123509422 19.6007963,0.517239417 C20.1759548,1.1579461 20.1233997,2.14410915 19.4833053,2.7198557 L19.4833058,2.71985611 Z"/><path d="M19.5305114,17.0699744 C19.0173831,17.5315665 18.9752295,18.3220903 19.436308,18.8357433 C19.4660129,18.8688164 19.4974585,18.9002801 19.5305113,18.9300007 L29.4833057,27.2801611 C30.1234001,27.8559077 30.1759552,28.8420707 29.6007967,29.4827774 C29.0256382,30.1235263 28.0404824,30.1761351 27.400388,29.6003885 L17.4475937,21.2502703 C17.3320874,21.1463692 17.2222026,21.036372 17.1184079,20.920748 C15.5069703,19.1256817 15.6543605,16.3628317 17.4475933,14.7497465 L27.4003877,6.39962828 C28.0404821,5.82383957 29.0256378,5.87649058 29.6007963,6.51723942 C30.1759548,7.1579461 30.1233997,8.14410915 29.4833053,8.7198557 L19.5305114,17.0699744 Z"/></g></svg>`
)

// CalendarOption 定制日历。
type CalendarOption func(*calendarConfig)

type calendarConfig struct {
	onChoose     func(day time.Time)
	onRange      func(start, end time.Time)
	title        string
	titleContent func() ui.Element
	hideTitle    bool
	minDate      time.Time
	maxDate      time.Time
	minPage      time.Time
	maxPage      time.Time
	allowClear   bool

	shouldDisableDate func(day time.Time) bool

	weekStart         time.Weekday
	cellHeightDIP     float32
	renderLabel       func(day time.Time) ui.Element
	renderDate        func(day time.Time) ui.Element
	cellRender        func(origin ui.Element, day time.Time) ui.Element
	renderTop         func(day time.Time) ui.Element
	renderBottom      func(day time.Time) ui.Element
	confirmText       string
	hideHeader        bool
	titleReserveClose bool
	dayAriaLabel      func(day time.Time) string
	month             *ui.Signal[time.Time]
	onMonthChange     func(month time.Time)
	today             time.Time
	prevYearButton    func() ui.Element
	prevMonthButton   func() ui.Element
	nextMonthButton   func() ui.Element
	nextYearButton    func() ui.Element
}

// CalendarOnChoose 单日选择回调（Calendar 即时回调；CalendarPicker 在
// 点击确认时回调，清空时传零值 time.Time{}）。
func CalendarOnChoose(fn func(day time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onChoose = fn }
}

// CalendarOnRange 区间选择完成回调（区间模式第二次点击后触发，已按先后
// 排序并按天归零；清空时回调两个零值）。
func CalendarOnRange(fn func(start, end time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onRange = fn }
}

// CalendarTitle 弹层 / CalendarPickerView 顶部标题文本（对应 antd-mobile
// CalendarPickerViewProps.title 的字符串形态）。仅作用于 CalendarPickerView /
// CalendarPickerViewRange / CalendarPicker / CalendarPickerRange 四个 Picker
// 入口；普通 Calendar / CalendarRange 没有标题槽（月头由 CalendarHideHeader
// 控制），忽略本选项。
//
// 空串（含未传）回退当前 Locale 的 CalendarTitle，与旧行为一致。优先级：
// CalendarHideTitle(true) > 非 nil 的 CalendarTitleContent 返回有效节点 >
// 非空 CalendarTitle > Locale 默认标题。零值 ui.Element 的 Content 不参与
// 替换，仍显示这里的文本；同选项传多次时最后一次生效。
func CalendarTitle(text string) CalendarOption { return func(c *calendarConfig) { c.title = text } }

// CalendarTitleContent 自定义 Picker 系列顶部标题节点（对应 antd-mobile
// CalendarPickerViewProps.title 的 ReactNode 形态）。仅作用于
// CalendarPickerView / CalendarPickerViewRange / CalendarPicker /
// CalendarPickerRange 四个有顶部标题槽的入口；普通 Calendar / CalendarRange
// 的月视图头部由 CalendarHideHeader 与 CalendarPrev*/Next*Button 管理，没有
// 标题槽，本选项被忽略且 fn 不会被调用。
//
// 优先级与回退（与传入先后无关）：
//   - CalendarHideTitle(true) 优先：整个标题栏不构建，本回调不会被调用；
//   - 否则 fn 非 nil 时在标题槽内调用一次，返回有效 ui.Element 就替换默认
//     标题文本/节点；fn == nil 或返回零值 ui.Element{}（!Valid()）时回退到
//     CalendarTitle 的非空文本，仍为空则用当前 Locale 的 CalendarTitle，与旧
//     画面一致；
//   - 返回有效但视觉为空的节点（例如空 Box）视为有意替换，不会回退文本。
//
// 调用次数与时机：每次构建 PickerView 视图调用一次（标题在月列表 Dynamic
// 之外，滚动 / 选日 / 外部信号变化不会再次调用）。CalendarPicker /
// CalendarPickerRange 的视图在 Popup 内容首次构建（首次打开）时调用一次；默认
// 保活的弹层关闭后重开沿用同一标题节点，不再次调用，初始 open=false 时打开前
// 不调用；销毁或重建整棵视图时重新调用。多次传本选项时最后一次生效；
// CalendarTitleContent(nil) 等同未设置，并清除此前设置的回调。
//
// 样式与布局：返回节点放在原头部 Row 的 12 DIP 内边距与底线之内，水平 / 垂直
// 居中；标题槽继承默认标题的 18 DIP 字号、主题 Text 色与字重（节点自身
// TextColor / FontSize / FontWeight 等显式样式会覆盖）。槽占满可用宽度并
// Shrink + MinWidth 0 + Overflow Clip：返回节点为文本时自动追加 SingleLine
// （超长单行省略），其他节点继承 NoWrap（文本不换行、超出部分被裁剪），不撑宽
// 头部 / 窗口（320 宽窄窗也稳定），不改变日期格高度、月列表滚动位置与顶部
// 12 DIP 内边距。CalendarPicker / CalendarPickerRange 弹层中槽两侧对称再收窄
// 32 DIP（居中不变），避免与右上角关闭按钮重叠；纯文本节点与旧标题同高，头部
// 高度 / 关闭动画 / 弹层高度 / 确认页脚布局不变。
//
// 无障碍与交互：标题槽与原标题一样只是普通文本 / 容器，不新增 RoleButton、
// 按钮、Tab 焦点或读屏节点；未自定义时旧文本节点保持原样。若自定义节点里放
// Button / ButtonBase 等可交互控件，按 MyGo 最内层命中规则：点击 / 键盘只触发
// 内嵌控件自身，不冒泡到标题（标题本身无点击处理）；需要交互请内嵌可交互控件，
// 不要把交互只挂在外层。节点里的文案由调用方负责（本库不新增 locale 文案）。
func CalendarTitleContent(fn func() ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.titleContent = fn }
}

// CalendarHideTitle 隐藏 Picker 系列顶部标题栏（对应 antd-mobile
// CalendarPickerViewProps.title = false），默认 false。true 时整个标题栏
// （头部 Row 及其 12 DIP 上下内边距 / 底部 1px 线、默认标题、CalendarTitle
// 文本与 CalendarTitleContent 节点）都不构建、不占位：星期行直接顶到顶部；
// 月列表、日期格高度、点击 / 键盘 / ARIA、滚动、CalendarConfirmText 与确认 /
// 取消 / 关闭保持原有行为，CalendarTitleContent 回调不会被调用（隐藏优先，与
// 传入顺序无关）。
//
// 仅作用于 CalendarPickerView / CalendarPickerViewRange / CalendarPicker /
// CalendarPickerRange 四个 Picker 入口；普通 Calendar / CalendarRange 的月视图
// 头部（上一年 / 上月 / 年月 / 下月 / 下一年）不看本选项，继续由
// CalendarHideHeader 控制（两者互不混用；Calendar / CalendarRange 上传本选项
// 无任何效果）。CalendarTitle("") 在 HideTitle(false) 时仍按旧行为回退 Locale
// 默认标题。弹层右上角关闭按钮保持原方位。多次传入时最后一次生效。
func CalendarHideTitle(b bool) CalendarOption {
	return func(c *calendarConfig) { c.hideTitle = b }
}

// calendarTitleReserveClose 仅由 CalendarPicker / CalendarPickerRange 弹层
// 在转成视图选项时追加：为标题槽两侧预留关闭按钮的避让宽度（居中不变）。
func calendarTitleReserveClose(b bool) CalendarOption {
	return func(c *calendarConfig) { c.titleReserveClose = b }
}

// CalendarMinDate 可选最小日期（含当天；零值不限制）。
func CalendarMinDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.minDate = d }
}

// CalendarMaxDate 可选最大日期（含当天；零值不限制）。
func CalendarMaxDate(d time.Time) CalendarOption {
	return func(c *calendarConfig) { c.maxDate = d }
}

// CalendarMinPage 限制 Calendar / CalendarRange 可导航可见页的下界（含该
// 月；零值不限制）。按 t 的公历 year / month 归一到当月，日、时刻与其
// Location 不参与页边界比较。
//
// 页边界以「可见月份」为单位，与 CalendarMinDate / CalendarMaxDate 的「可
// 选日期」正交：
//   - 初始可见页或运行中的当前页落在页范围之外时，夹取到最近的边界月；
//     自管游标与外部 CalendarMonth 绑定都会被夹取（超界绑定值会写回对应
//     信号，但不会触发 CalendarOnMonthChange）。
//   - 头部的上一年 / 上月 / 下月 / 下一年在对应目标月越界时进入
//     Disabled（不可点击、不可聚焦、读屏读出 Disabled）；点击禁用按钮不改
//     页、不触发 CalendarOnMonthChange。
//   - 键盘跨月方向键与相邻月日期格同样不越过页边界：目标月越界的相邻月格
//     按禁用日处理（Disabled、不可聚焦、不可点击 / 回车 / 空格）；方向键
//     不改变可见页，也不移动焦点。
//   - 页范围与日期范围同时配置时，导航目标是同时满足两者的月：目标月必须
//     落在页范围内，且目标月至少有一天落在 [minDate, maxDate] 内（即该月
//     首日不晚于 maxDate、末日不早于 minDate）。若 minDate 晚于 maxDate，
//     日期区间为空，任何目标月都不可导航。日期格仍按原有规则逐日取交集。
//     未配置 CalendarMinPage / CalendarMaxPage 时，CalendarMinDate /
//     CalendarMaxDate 保持旧行为：只禁用日期格，不参与翻页按钮与跨月键的
//     启用判定（旧画面 / 交互零变化）。
//   - CalendarShouldDisableDate 只作用于实际渲染的日期格，不参与翻页按钮
//     的启用判定，也不会为未渲染月份调用谓词；目标月内全部日期被谓词禁用
//     时仍可翻到该月（日期格全部禁用），与旧行为一致。
//   - 页范围只约束可见页；不会按日期范围夹取初始可见页。初始页可以落在页
//     范围内但完全位于日期范围外，此时该月日期格全部禁用，可导航目标仍按
//     上面的交集规则判定。
//
// 若同时配置的 minPage 晚于 maxPage，按确定规则收缩为单页范围：以
// minPage 为准，maxPage 视作与 minPage 相同（只停在该页，四个翻页按钮全部
// 禁用）。零值边界表示该方向不设限。
//
// 仅作用于 Calendar / CalendarRange 月视图；CalendarPickerView /
// CalendarPickerViewRange / CalendarPicker / CalendarPickerRange 的月列表
// 没有翻页游标（上游 CalendarPickerView 也没有 minPage / maxPage），本选
// 项被忽略，它们的月份范围仍由 CalendarMinDate / CalendarMaxDate 决定。
func CalendarMinPage(t time.Time) CalendarOption {
	return func(c *calendarConfig) { c.minPage = t }
}

// CalendarMaxPage 限制 Calendar / CalendarRange 可导航可见页的上界（含该
// 月；零值不限制）。语义、夹取、按钮 / 键盘禁用、与日期范围 / 谓词的组合
// 及 minPage > maxPage 的处理见 CalendarMinPage；同时配置时以 minPage 为
// 准收缩为单页。仅作用于 Calendar / CalendarRange；Picker 系列忽略。
func CalendarMaxPage(t time.Time) CalendarOption {
	return func(c *calendarConfig) { c.maxPage = t }
}

// CalendarShouldDisableDate 按业务规则禁用任意日期（Calendar / CalendarRange /
// CalendarPicker / CalendarPickerRange / CalendarPickerView /
// CalendarPickerViewRange 共用；DatePicker / DatePickerView 不使用本选项，
// 仍走 DatePickerFilter）。fn 返回 true 表示该日期禁用；nil 等价不传，多次
// 传入时最后一次生效。
//
// 调用契约：谓词只对月视图实际渲染的日期格调用——Calendar / CalendarRange 的
// 6×7=42 格（含相邻月日期格），CalendarPickerView / CalendarPickerViewRange
// 的可见月份内每日格（列表视图不渲染相邻月占位日）。参数按天归零为 00:00:00
// （无纳秒），Location 沿用该网格的时区（通常来自 day / start / CalendarMonth
// / minDate / CalendarToday，未指定时为 time.Local）。翻月、翻年、Dynamic
// 重建、键盘跳转与 Picker 确认有效性校验都会再次调用；fn 应为纯函数、无副作用。
//
// 判定与 min/max 取交集：CalendarMinDate / CalendarMaxDate 越界的日期仍禁用，
// 谓词仍会收到这些日期格（上游传入 shouldDisableDate 时不再判断 min/max；本地
// 有意取交集）。禁用格：日期数字用主题 Light（对齐上游 .adm-calendar-cell-disabled
// / --adm-color-light，#ccc 亮色 / #4d4d4d 暗色），暴露 Disabled 语义且不可聚焦，
// 不响应点击 / Enter / Space，不写信号也不触发 OnChoose / OnRange；无可用
// hover/pressed 态（日期格本身只有选中底，不存在可用态高亮）。
// 键盘：禁用格不可聚焦且不进入 Tab 顺序；方向键与 Home / End 跳过禁用日
// （方向键沿方向最多探查 42 步，找不到可用日时焦点不动，不会卡死）。
//
// 单日 / Range：选中值不会因谓词或外部 Set 变为禁用而自动清除——仍显示
// Selected + Disabled；选中底（主色底、端点半圆角、PickerView 区间中间 10%
// 主色底）保留，日期数字按上游 disabled.selected 改用 Light。Range 只禁止
// 端点落在禁用日，允许区间跨过中间禁用日（中间日仍显示选中底色 + 弱化数字）。
// CalendarAllowClear（再次点击可选已选日清空）与今日指示、RenderLabel 保留；
// 被禁用且已选的日期格不可点击，故不能靠点击该禁用格清空（可改选其他可选日
// 或外部清空）。今日若被禁用，日期数字同样用 Light（今日标记文字在
// CalendarPickerView 中保留但用 Light）。
//
// CalendarPicker（配置了本谓词时）：禁用格不进入草稿；确认时若当前草稿的任一
// 端点为禁用日（谓词或 min/max 交集），确认按钮禁用（40% 不透明度、Disabled），
// 不写回、不回调、不关闭，改选可选日期后恢复可用。上游 CalendarPicker 确认始终
// 可点并原样回传草稿；本地选择更严格地拒绝提交无效草稿。未配置本谓词时确认
// 保持旧行为（始终可点）。CalendarPickerView 无确认按钮，外部禁用值同样保留为
// Selected + Disabled，不自动写回或清除。
func CalendarShouldDisableDate(fn func(day time.Time) bool) CalendarOption {
	return func(c *calendarConfig) { c.shouldDisableDate = fn }
}

// CalendarAllowClear 再次点击已选日期是否清空（默认开，与 antd-mobile 一致）。
func CalendarAllowClear(b bool) CalendarOption {
	return func(c *calendarConfig) { c.allowClear = b }
}

// CalendarWeekStart 每周起始日（默认 time.Sunday；越界值按周日处理）。
// 旋转星期标题行并调整网格列偏移，作用于 Calendar / CalendarRange 月视图
// 以及 CalendarPickerView（含 CalendarPicker 弹层内的月列表）。
func CalendarWeekStart(day time.Weekday) CalendarOption {
	return func(c *calendarConfig) { c.weekStart = day }
}

// CalendarCellHeightDIP 覆盖 Calendar / CalendarRange 月视图日期格的固定高度
// （DIP，默认 48；<=0 使用默认值）。搭配 CalendarRenderLabel 展示多行标签
// 时可增高（如 64）。不作用于 CalendarPickerView 列表视图（固定 55）。
func CalendarCellHeightDIP(dip float32) CalendarOption {
	return func(c *calendarConfig) { c.cellHeightDIP = dip }
}

// CalendarRenderLabel 自定义 Calendar / CalendarRange 月视图日期数字下方的
// 标签（类似 antd-mobile renderLabel）。对月视图全部 42 个日期格（含相邻月
// 日期、禁用日期）调用，返回的元素成为该日期格的子元素，取代默认的 12DIP
// 空占位行；返回零值 ui.Element 时保留空占位。调用发生在日期格列内，返回
// 元素应在回调内创建。标签与日期数字一起被裁剪在固定高度的日期格内；需要
// 更多行请同时调大 CalendarCellHeightDIP。不作用于 CalendarPickerView 列表视图。
func CalendarRenderLabel(fn func(day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.renderLabel = fn }
}

// CalendarRenderDate 自定义日期数字的渲染内容（对应 antd-mobile renderDate）。
// 对 Calendar / CalendarRange 月视图的全部 42 个日期格（含相邻月、选中、
// 今日、禁用格）以及 CalendarPickerView / CalendarPickerViewRange /
// CalendarPicker / CalendarPickerRange 列表视图实际渲染的月内每日格调用；
// 返回元素取代原日期数字并位于原数字槽位。
//
// 调用契约：day 按天归零为 00:00:00（无纳秒），Location 沿用该网格的时区
// （通常来自 day / start / CalendarMonth / minDate / CalendarToday，未指
// 定时为 time.Local），与 CalendarRenderLabel / CalendarDayAriaLabel /
// CalendarShouldDisableDate 收到的是同一个本地日期。fn 在日期格构建 / 重建
// 时调用，应在回调内创建并返回节点；返回零值 ui.Element 时回退旧的日期数字
// （整图像素一致）。nil 等价不传。不强制捕获 panic。
//
// 保留不变的部分：日期格外层布局（Calendar 的列内对齐 / 固定格高与裁剪、
// PickerView 的 22 DIP 日期行）、选中底与圆角（Calendar 主色底 / PickerView
// 区间浅主色与端点主色）、禁用 / 今日 / 相邻月的文字色与 AccessDisabled /
// AccessSelected 语义、点击选择、方向键 / Home / End / 回车 / 空格、按钮角
// 色、朗读名（默认 ISO 日期；Calendar / CalendarRange 仍取 CalendarDayAriaLabel
// 的自定义值，RenderDate 不改变朗读名）。禁用格即使渲染了自定义节点也仍不
// 可点、不可聚焦、不响应键盘。
//
// 颜色与字号继承：返回元素默认继承原日期数字的文字色与字号，因此
// Calendar 中可选选中格 = TextLightSolid、禁用格（含已选禁用格）= Light、
// 可选今日格 = Primary、相邻月格 = Light；PickerView 中对应 Text / Light /
// TextLightSolid 与 8 档字号、22/16 行高。ui.Text 与未显式传 IconColor 的
// Icon（跟随文本色）会自动保持这些状态色；节点内显式 TextColor / FontSize
// 优先于继承值，可用于覆盖（例如选中格上强制自定义颜色）。不要把日期格的
// 点击 / 键盘处理塞进返回节点：外层日期格仍是唯一的 RoleButton；返回节点里
// 若含交互子节点，按 MyGo 命中规则只派发给该子节点，不冒泡到外层日期格。
//
// 与 CalendarRenderLabel 的关系：CalendarRenderDate 只替换日期数字，位于
// 数字槽；CalendarRenderLabel 仍在下方渲染顶部小标签（Calendar / CalendarRange），
// 二者可同时使用。RenderDate 不作用于 RenderLabel，也不改变 PickerView 顶部
// 「今日 / 开始 / 结束」标签与底部 14 DIP 占位。内容超出日期格时按原格子
// 的裁剪规则处理（Calendar 列内 Overflow Clip；PickerView 无额外裁剪），应
// 保证内容适合格宽。
//
// 适用入口：Calendar、CalendarRange、CalendarPickerView、
// CalendarPickerViewRange、CalendarPicker、CalendarPickerRange（后四者经
// CalendarPicker 弹层透传）。与新增槽位选项的关系：CalendarCellRender 在
// RenderDate / RenderLabel 之后取得整个默认日期内容节点（可包裹或替换）；
// CalendarRenderTop / CalendarRenderBottom 只作用于 Picker 系列的日期格
// 上下 14 DIP 标签槽，不替换日期数字；CalendarConfirmText 只改 Picker 页脚
// 确认按钮文案。Calendar 的标题仍是 string（CalendarTitle / CalendarHideHeader），
// 本轮不把 title 节点化；上游 renderTop / renderBottom 只属于 PickerView。
func CalendarRenderDate(fn func(day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.renderDate = fn }
}

// CalendarCellRender 在默认日期内容外层提供自定义包裹 / 替换（对应
// antd-mobile Calendar 的 cellRender(oriNode, {date})，本地适配为
// (origin, day)）。仅作用于 Calendar / CalendarRange 六周网格的每个日期格；
// CalendarPickerView / CalendarPickerViewRange / CalendarPicker /
// CalendarPickerRange 忽略本选项（上游 calendar-picker-view 没有 cellRender，
// fn 不会被调用）。nil 等价不传，恢复旧的构建路径与整图像素。
//
// 调用时机与 origin：对 Calendar / CalendarRange 的 42 个日期格（含相邻月、
// 今日、选中、禁用格）各调用一次；day 为按天归零的 00:00:00（无纳秒、保留
// 网格 Location），与 CalendarRenderDate / CalendarRenderLabel /
// CalendarDayAriaLabel / CalendarShouldDisableDate 收到的是同一个日期。
// 构建顺序固定为：先按 CalendarRenderDate 得到日期数字槽（未传或回调返回零值
// 时为默认日号），再在其下方构建 CalendarRenderLabel（未传或返回零值时是
// 默认 12 DIP 空占位），这两部分合起来成为 origin。因此 RenderDate 的零值
// 回退仍先生效，cellRender 总是看到已经确定的日期数字与标签。origin 是一个
// 宽高填满日期格、水平居中、底对齐并裁剪的 ui.Column 节点；回调内可以把
// origin 原样返回（不改内容），或新建容器后调用 origin.ReparentTo(container)
// 把它移入其中再返回容器（包裹；origin 的数字、标签与继承色一起保留），也
// 可以忽略 origin 直接返回新节点（完全替换默认内容，RenderDate / RenderLabel
// 的结果不再显示）。若返回零值（或无效）ui.Element，组件保留 origin 回退旧
// 内容，并移除回调中已创建但未返回的临时节点，不残留。同一日期格的
// CalendarRenderDate 回调先于 CalendarCellRender 调用。
//
// 外层日期格不变：选中 / 区间的主题主色底与 4 DIP 圆角、今日与禁用文字色、
// 可点击选择 / 区间两次点击 / AllowClear、方向键 / Home / End / Enter / Space、
// 禁用格不可点不可聚焦、RoleButton、CalendarDayAriaLabel 或默认 ISO 朗读名、
// AccessSelected / AccessDisabled / Focusable 全部仍由外层日期格负责；本选项
// 只替换 / 包裹日期格内部内容。origin 内的默认数字与标签继承原日期格状态色
// （选中可选 = TextLightSolid、禁用 / 相邻月 = Light、可选今日 = Primary）；
// 回调自己新建且不包裹 origin 的节点按 MyGo 普通主题色绘制，如需状态色请
// 显式设置。不要依赖内嵌可交互控件：外层日期格仍是唯一的 RoleButton，若自定义
// 节点里放 ButtonBase 等可交互子节点，按 MyGo 命中规则指针会先命中子节点而不
// 冒泡到日期格（不选日期）；禁用格没有外层点击 / 键盘处理器，自定义节点应为
// 纯视觉内容。Calendar 的 42 格布局（含固定格高 / 裁剪）不变，内容应适合格宽。
func CalendarCellRender(fn func(origin ui.Element, day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.cellRender = fn }
}

// CalendarRenderTop 自定义 Picker 系列日期格日期数字上方的顶部标签槽
// （对应 antd-mobile CalendarPickerViewProps.renderTop，上游
// `renderTop?: (date) => ReactNode | false`）。仅作用于
// CalendarPickerView / CalendarPickerViewRange / CalendarPicker /
// CalendarPickerRange；Calendar / CalendarRange 忽略本选项（上游 Calendar 没有
// renderTop，fn 不会被调用）。CalendarConfirmText 不影响本槽，CalendarTitle
// 仍只控制弹层 / 视图顶部标题与滚动月标题。
//
// 默认路径（fn == nil）：保持旧画面——每个日期格始终有 14 DIP 高的顶部槽，
// 槽内按旧规则显示区间开始 / 结束 / 开始/结束或「今日」标签（无标签时为
// 空白，但 14 DIP 高度保留），文字颜色沿用原状态色（普通 = Weak、禁用 =
// Light、选中 = TextLightSolid）、字号 1 档（默认 9 DIP）。显式传 nil 等价不传。
//
// 提供 fn（非 nil）后：对滚动列表实际渲染的每个月内日期格各调用一次（不调用
// 空占位格，也不调用范围外月份；日期归零 / Location 口径与 CalendarRenderDate
// 相同），fn 取代默认「今日 / 开始 / 结束 / 开始/结束」文案：返回非零元素时
// 该节点显示在日期数字上方的固定 14 DIP 槽内（宽填满格宽、水平 / 垂直居中、
// 文本色继承上述状态色与字号 1 档（默认 9 DIP）、溢出裁剪；显式 TextColor / FontSize 可
// 覆盖）。返回零值 ui.Element 表示该日隐藏顶部槽：不渲染该槽节点、不占
// 14 DIP 高度、也不回退默认文案（等价上游 renderTop: false 的关闭语义，逐格
// 生效）；回调中已创建但未返回的节点随临时槽移除。隐藏 / 显示顶部槽会让同一
// 列的日期数字在格内垂直居中位置变化，但日期格的固定 55 DIP 高、行距、滚动
// 列表与相邻格位置不变。固定 14 DIP 槽把自定义内容夹在槽内，超出部分被裁剪，
// 不会盖住日期数字或相邻行；需要更丰富内容时请放适合 14 DIP 高的小节点。
//
// 保留不变：日期数字（含 CalendarRenderDate 结果）、选中 / 区间底色与圆角、
// 禁用 / 今日语义、点击选择 / 区间两次点击 / 草稿确认、方向键 / Home / End /
// Enter / Space、禁用格不可交互、RoleButton 与 ISO 朗读名。顶部槽仍是日期格
// 内部内容（外层 RoleButton 的子节点在读屏中为 presentational），不要放可
// 交互子节点；否则指针先命中子节点而不选日期。仅外观槽位变化，不改月标题 /
// 星期行 / 确认按钮。
func CalendarRenderTop(fn func(day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.renderTop = fn }
}

// CalendarRenderBottom 自定义 Picker 系列日期格日期数字下方的底部标签槽
// （对应 antd-mobile CalendarPickerViewProps.renderBottom，上游
// `renderBottom?: (date) => ReactNode | false`）。适用入口、调用日期口径、
// 零值隐藏 / 非零占槽、固定 14 DIP 槽与裁剪、继承状态色 / 字号 1 档、不改
// 日期数字 / 点击 / 键盘 / ARIA 等语义均同 CalendarRenderTop；本槽位于日期
// 数字下方。
//
// 默认路径（fn == nil）：保持旧画面与旧布局——日期数字下方始终有 14 DIP 高
// 的空白底部占位行（CalendarPickerView 既有实现），不会新增文案或节点。
// 显式传 nil 等价不传。提供 fn 后，返回非零元素占该 14 DIP 槽（替换空占位）；
// 返回零值 ui.Element 时整个底部槽不渲染、不占 14 DIP 高度（等价上游
// renderBottom: false；不显示也不回退空占位），回调中创建但未返回的节点一并
// 移除。顶 / 底槽可同时自定义（两次回调均调用，各自独立决定显示与否），也
// 可与 CalendarRenderDate 组合。仅作用于 PickerView / Picker 四个入口；
// Calendar / CalendarRange 忽略（fn 不会被调用）。
func CalendarRenderBottom(fn func(day time.Time) ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.renderBottom = fn }
}

// CalendarConfirmText 覆盖 CalendarPicker / CalendarPickerRange 底部页脚确认
// 按钮的文案（对应 antd-mobile CalendarPickerViewProps.confirmText）。仅作用于
// 带确认按钮的两个 Picker 弹层入口；CalendarPickerView / CalendarPickerViewRange
// 没有确认按钮，忽略本选项；Calendar / CalendarRange 也没有确认按钮，忽略。
//
// 优先级：非空 text 直接使用；text == ""（含未传 / 显式空串）回退到当前
// Locale 的 CalendarConfirm（antmobile.SetLocale 定制的值）；若该值也为空，
// 再回退 DefaultLocale().CalendarConfirm，避免出现空文案按钮。旧默认值未传 /
// 空串时与旧实现一致（默认 Locale 为「确认」）。调用方可在按钮文案里使用任意
// 文本（不做本地化改写 / 截断），显式传入的文案只影响确认按钮，不改
// CalendarTitle、再次点击已选日期的 CalendarAllowClear 清空行为、点击确认
// 写回 / 回调 / 关闭、CalendarPicker 的禁用校验（CalendarShouldDisableDate
// 越界 / 禁用端点时按钮仍 Disabled 且不提交）以及全宽布局。
func CalendarConfirmText(text string) CalendarOption {
	return func(c *calendarConfig) { c.confirmText = text }
}

// CalendarPrevYearButton 自定义 Calendar / CalendarRange 头部「上一年」按钮
// 的视觉内容（对应 antd-mobile prevYearButton）。fn 在对应按钮容器内调用，
// 返回元素替换默认的双箭头图标；nil 或返回零值 ui.Element 时回退默认箭头，
// 保留原位置、命中区域、按钮语义、朗读名与禁用态。
//
// 外层按钮始终是 RoleButton：朗读名固定为当前 Locale 的
// CalendarPrevYear（不会因自定义内容里的文字而改变），可聚焦，点击 /
// Enter / Space 触发上一年翻页。目标页越出页范围（或同时配置的日期范围，
// 见 CalendarMinPage）时外层 Disabled：不可点击、不可聚焦，自定义节点同样
// 不响应点击与键盘（MyGo 的 Disabled 会级联到内部）。
//
// 不强制自定义节点的颜色 / 字号 / 尺寸：返回节点按原样放入按钮，节点自身
// 的显式样式生效，默认箭头仍为 Primary 色 22 DIP。自定义内容不会继承默认
// 箭头的旋转：只有回退的默认箭头在「下月 / 下一年」按钮上旋转 180°。
//
// 嵌套交互：自定义节点内可以放 ButtonBase / Button 等可交互节点，按 MyGo
// 的命中规则最深的可交互节点先命中且不冒泡——点内嵌按钮（或内嵌节点自身
// 聚焦后按 Enter / Space）只触发内嵌回调，不会翻页；要触发翻页可点击外层
// 未被内嵌节点覆盖的区域，或聚焦外层按钮按 Enter / Space。外层禁用时内嵌
// 节点也被级联禁用（不响应点击 / 键盘）。读屏按 MyGo / ARIA 规则把外层
// RoleButton 的子节点当 presentational：只暴露外层按钮与固定 Locale 朗读名，
// 内嵌 ButtonBase 不会成为第二个 RoleButton；内嵌节点仍按指针命中（以及可
// 聚焦时的键盘）工作。返回节点在头部构建 / 重建时调用，应在回调内创建。
//
// 仅作用于有翻页头部的 Calendar / CalendarRange；CalendarHideHeader(true)
// 时头部不构建、本回调不会调用；CalendarPickerView / CalendarPicker 没有
// 四向翻页按钮（上游 CalendarPickerView 也无此 props），本选项被忽略。
func CalendarPrevYearButton(fn func() ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.prevYearButton = fn }
}

// CalendarPrevMonthButton 自定义 Calendar / CalendarRange 头部「上个月」按钮
// 的视觉内容（对应 antd-mobile prevMonthButton）。语义、零值回退、无障碍名
// （CalendarPrevMonth）、禁用级联与内嵌交互规则同 CalendarPrevYearButton；
// 仅作用于 Calendar / CalendarRange，Picker 系列忽略。
func CalendarPrevMonthButton(fn func() ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.prevMonthButton = fn }
}

// CalendarNextMonthButton 自定义 Calendar / CalendarRange 头部「下个月」按钮
// 的视觉内容（对应 antd-mobile nextMonthButton）。语义、零值回退、无障碍名
// （CalendarNextMonth）、禁用级联与内嵌交互规则同 CalendarPrevYearButton；
// 自定义节点不旋转；仅作用于 Calendar / CalendarRange，Picker 系列忽略。
func CalendarNextMonthButton(fn func() ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.nextMonthButton = fn }
}

// CalendarNextYearButton 自定义 Calendar / CalendarRange 头部「下一年」按钮
// 的视觉内容（对应 antd-mobile nextYearButton）。语义、零值回退、无障碍名
// （CalendarNextYear）、禁用级联与内嵌交互规则同 CalendarPrevYearButton；
// 自定义节点不旋转；仅作用于 Calendar / CalendarRange，Picker 系列忽略。
func CalendarNextYearButton(fn func() ui.Element) CalendarOption {
	return func(c *calendarConfig) { c.nextYearButton = fn }
}

// CalendarHideHeader 隐藏 Calendar / CalendarRange 月视图内置头部（上一年 /
// 上月 / 年月标题 / 下月 / 下一年），默认 false。星期标题行与日期网格仍渲染。
// 不作用于 CalendarPickerView 列表视图。隐藏后组件不再提供月份标题，调用方
// 需要在外部提供月份标题（可见文本或可访问名），否则读屏用户会失去月份上下文。
// Picker 系列的顶部标题栏由 CalendarHideTitle 单独控制，两者互不混用。
func CalendarHideHeader(b bool) CalendarOption {
	return func(c *calendarConfig) { c.hideHeader = b }
}

// CalendarDayAriaLabel 自定义 Calendar / CalendarRange 月视图日期格的朗读名
// （aria-label）；默认 nil 保持 ISO 日期 "2006-01-02"。回调返回空串时回退到
// 默认 ISO 日期。日期格仍为 button 角色并保留选中 / 禁用语义；不作用于
// CalendarPickerView 列表视图。
func CalendarDayAriaLabel(fn func(day time.Time) string) CalendarOption {
	return func(c *calendarConfig) { c.dayAriaLabel = fn }
}

// CalendarMonth 把 Calendar / CalendarRange 月视图的可见月份绑定到外部信号
// （值按 monthStartOf 归一为当月 1 日零点）。默认 nil：组件自管可见月份，并
// 继续跟随 day 信号自动翻月。非 nil 时以该信号为游标，不再自动跟随 day；
// 信号初始为零值会按 day（区间取 start，为零再取 end，仍为零取当前时间）
// 所在月份初始化，非零初值保留。内置头部翻页、点击相邻月日期与跨月方向键
// 会 Set 该信号；外部直接 Set 也会刷新可见月份。
// 不要把该信号与 day（或区间的 start / end）设为同一个信号：跨月方向键与
// 相邻月点击写回可见月份时会同时改写被复用的选中值。零值只在初始化时按
// day / 当前日播种；运行中被重置为零时仍显示初始播种月份。
func CalendarMonth(month *ui.Signal[time.Time]) CalendarOption {
	return func(c *calendarConfig) { c.month = month }
}

// CalendarOnMonthChange 可见月份因内置交互实际变化时的回调（上一年 / 上月 /
// 下月 / 下一年、点击相邻月日期、跨月方向键），参数为变化后月份的 1 日零点
// （保留目标页的 Location，可用 Year() / Month() 取公历年与月）。
//
// 这是本地已有的「页变化」回调，等价覆盖上游 antd-mobile Calendar 的
// onPageChange(year, month)：本轮不重复新增 CalendarOnPageChange；需要上游
// 的 (year int, month time.Month) 形状时直接包一层
// CalendarOnMonthChange(func(m time.Time) { fn(m.Year(), m.Month()) }) 即可。
//
// 触发时机与边界：初始挂载不调用；仅当可见页实际变化时调用一次；头部按钮
// 在页边界 / 日期范围边界被禁用、点击被禁用按钮、以及目标被夹取而没有实际
// 页变化时不调用；外部直接改写 CalendarMonth（含超界值被夹取写回）、day 外
// 部变更触发自动翻月、初始或外部页被夹取都不触发；组件自管可见月份时同样
// 触发。CalendarMinPage / CalendarMaxPage 只约束可见页，不改变本回调「实际
// 页变化才一次」的语义。仅 Calendar / CalendarRange 适用；CalendarPickerView /
// CalendarPicker 的滚动月列表不触发本回调。默认 nil。
func CalendarOnMonthChange(fn func(month time.Time)) CalendarOption {
	return func(c *calendarConfig) { c.onMonthChange = fn }
}

// CalendarToday 指定「今天」的日期（裸 time.Time，按天归零；零值 = 真实
// time.Now）。用于固定测试 / 截图时钟或应用自有 now 来源，使日期格的今日
// 高亮与 CalendarPickerView 的默认可见月份（当月 .. +6 月）都可确定复现。
func CalendarToday(day time.Time) CalendarOption {
	return func(c *calendarConfig) { c.today = day }
}

// calendarTodayOf 返回配置的今天；未配置时回退真实 time.Now。
func calendarTodayOf(cfg calendarConfig) time.Time {
	if cfg.today.IsZero() {
		return dateOnlyOf(time.Now())
	}
	return dateOnlyOf(cfg.today)
}

func parseCalendarOptions(opts []CalendarOption) calendarConfig {
	cfg := calendarConfig{allowClear: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	return cfg
}

// calendarSelector 封装单日 / 区间选择的点击状态机（两种月视图共用）。
type calendarSelector struct {
	start, end *ui.Signal[time.Time] // end == nil 为单日模式
	cfg        *calendarConfig
	picking    bool
	lastStart  time.Time
}

func (sc *calendarSelector) single() bool { return sc.end == nil }

// click 处理点击某天（d 已按天归零；disabledDay 为渲染时求得的禁用结果）。
func (sc *calendarSelector) click(d time.Time, disabledDay bool) {
	if disabledDay {
		return
	}
	if sc.single() {
		cur := dateOnlyOf(sc.start.Peek())
		if sc.cfg.allowClear && !cur.IsZero() && sameCalendarDay(cur, d) {
			sc.start.Set(time.Time{})
			if sc.cfg.onChoose != nil {
				sc.cfg.onChoose(time.Time{})
			}
			return
		}
		sc.start.Set(d)
		if sc.cfg.onChoose != nil {
			sc.cfg.onChoose(d)
		}
		return
	}
	start, end := dateOnlyOf(sc.start.Peek()), dateOnlyOf(sc.end.Peek())
	// 外部改写起点时放弃进行中的选择。
	if sc.picking && !sameCalendarDay(start, sc.lastStart) {
		sc.picking = false
	}
	hasRange := !start.IsZero() && !end.IsZero()
	if sc.cfg.allowClear && hasRange && sameCalendarDay(start, end) && sameCalendarDay(start, d) {
		sc.picking = false
		sc.start.Set(time.Time{})
		sc.end.Set(time.Time{})
		if sc.cfg.onRange != nil {
			sc.cfg.onRange(time.Time{}, time.Time{})
		}
		return
	}
	if !hasRange || !sc.picking {
		sc.picking = true
		sc.lastStart = d
		sc.start.Set(d)
		sc.end.Set(d)
		return
	}
	a, b := start, d
	if calendarDayBefore(b, a) {
		a, b = b, a
	}
	sc.picking = false
	sc.start.Set(a)
	sc.end.Set(b)
	if sc.cfg.onRange != nil {
		sc.cfg.onRange(a, b)
	}
}

// monthDisabled 报告日期是否在 min/max 之外（按日历字段比较，不比较具体时刻）。
func monthDisabled(d, minD, maxD time.Time) bool {
	if !minD.IsZero() && calendarDayBefore(d, minD) {
		return true
	}
	if !maxD.IsZero() && calendarDayAfter(d, maxD) {
		return true
	}
	return false
}

// calendarPageBefore reports whether a's civil year/month is earlier than b's,
// ignoring the day, time and Location of either value.
func calendarPageBefore(a, b time.Time) bool {
	ay, am := a.Year(), a.Month()
	by, bm := b.Year(), b.Month()
	if ay != by {
		return ay < by
	}
	return am < bm
}

// calendarPageAfter reports whether a's civil year/month is later than b's.
func calendarPageAfter(a, b time.Time) bool { return calendarPageBefore(b, a) }

// calendarPageBoundsOf normalizes configured month bounds: a zero time is
// unbounded; when both are set and minPage is later than maxPage, the range
// collapses to the single page minPage (min wins, maxPage is treated as
// minPage).
func calendarPageBoundsOf(cfg calendarConfig) (minP, maxP time.Time, bounded bool) {
	minP, maxP = cfg.minPage, cfg.maxPage
	if !minP.IsZero() {
		minP = monthStartOf(minP)
	}
	if !maxP.IsZero() {
		maxP = monthStartOf(maxP)
	}
	if !minP.IsZero() && !maxP.IsZero() && calendarPageBefore(maxP, minP) {
		maxP = minP
	}
	return minP, maxP, !minP.IsZero() || !maxP.IsZero()
}

// calendarClampPage clamps month to the nearest configured page boundary,
// keeping month's Location for the returned first-of-month (only the civil
// year/month come from the boundary).
func calendarClampPage(month, minP, maxP time.Time) time.Time {
	y, m := month.Year(), month.Month()
	if !minP.IsZero() && calendarPageBefore(month, minP) {
		y, m = minP.Year(), minP.Month()
	}
	if !maxP.IsZero() && calendarPageAfter(month, maxP) {
		y, m = maxP.Year(), maxP.Month()
	}
	return time.Date(y, m, 1, 0, 0, 0, 0, month.Location())
}

// calendarPageInRange reports whether target's civil month is inside the
// normalized [minP, maxP] page range (zero bounds unrestricted).
func calendarPageInRange(target, minP, maxP time.Time) bool {
	if !minP.IsZero() && calendarPageBefore(target, minP) {
		return false
	}
	if !maxP.IsZero() && calendarPageAfter(target, maxP) {
		return false
	}
	return true
}

// calendarMonthReachable reports whether target's month contains at least one
// civil day inside [minD, maxD]. An inverted date range (minD after maxD) is
// empty, so no month is reachable. Zero bounds do not restrict.
func calendarMonthReachable(target, minD, maxD time.Time) bool {
	if !minD.IsZero() && !maxD.IsZero() && calendarDayAfter(minD, maxD) {
		return false
	}
	y, m := target.Year(), target.Month()
	loc := target.Location()
	first := time.Date(y, m, 1, 0, 0, 0, 0, loc)
	last := time.Date(y, m+1, 0, 0, 0, 0, 0, loc)
	if !minD.IsZero() && calendarDayBefore(last, minD) {
		return false
	}
	if !maxD.IsZero() && calendarDayAfter(first, maxD) {
		return false
	}
	return true
}

// calendarPageNavAllowed reports whether Calendar / CalendarRange may navigate
// to target's month. Without any page bound configured, navigation is
// unrestricted (old behavior; date bounds alone never gate the arrows or
// cross-month keys). With a page bound configured, target must be inside the
// page range and, when date bounds are also set, its month must contain at
// least one date inside [minD, maxD]. shouldDisableDate is deliberately not
// consulted: it only applies to rendered day cells.
func calendarPageNavAllowed(target, minP, maxP, minD, maxD time.Time, pageBounded bool) bool {
	if !pageBounded {
		return true
	}
	tm := monthStartOf(target)
	if !calendarPageInRange(tm, minP, maxP) {
		return false
	}
	if !minD.IsZero() || !maxD.IsZero() {
		return calendarMonthReachable(tm, minD, maxD)
	}
	return true
}

// calendarKeySkipSteps 是键盘跳过禁用日时沿方向最多尝试的步数（覆盖 6 周
// 月视图；整段全禁用时不至于无界循环）。
const calendarKeySkipSteps = 42

// calendarDayDisabled 统一禁用判定：谓词（若有）与 min/max 取交集。谓词对每个
// 渲染日期格都会被调用（即使已超出 min/max）；传入日期统一按天归零并保留
// Location。未被谓词禁用时走原 monthDisabled，默认零变化。
func calendarDayDisabled(d, minD, maxD time.Time, cfg *calendarConfig) bool {
	day := dateOnlyOf(d)
	if cfg.shouldDisableDate != nil && cfg.shouldDisableDate(day) {
		return true
	}
	return monthDisabled(day, minD, maxD)
}

// calendarKeyTarget 从 from 按 delta 天步进，返回可聚焦目标。未配置谓词时
// 保持旧行为：目标越界 / 不可用即不移动。配置谓词时跳过禁用日（含 min/max
// 与可选 allow 范围判定），最多 calendarKeySkipSteps 步；找不到则不移动。
func calendarKeyTarget(from time.Time, delta int, minD, maxD time.Time, cfg *calendarConfig, allow func(time.Time) bool) (time.Time, bool) {
	target := from.AddDate(0, 0, delta)
	if cfg.shouldDisableDate == nil {
		if monthDisabled(target, minD, maxD) || (allow != nil && !allow(target)) {
			return time.Time{}, false
		}
		return target, true
	}
	for i := 0; i < calendarKeySkipSteps; i++ {
		if !calendarDayDisabled(target, minD, maxD, cfg) && (allow == nil || allow(target)) {
			return target, true
		}
		target = target.AddDate(0, 0, delta)
	}
	return time.Time{}, false
}

// calendarEdgeTarget 返回 Home / End 目标。未配置谓词时保持旧行为（直接取
// 月首 / 月末，越界或 allow 不允许即不移动）；配置谓词时从月首 / 月末向内
// 查找当月首个可用日期，全月禁用则不移动。
func calendarEdgeTarget(year int, month time.Month, loc *time.Location, end bool, minD, maxD time.Time, cfg *calendarConfig, allow func(time.Time) bool) (time.Time, bool) {
	first := time.Date(year, month, 1, 0, 0, 0, 0, loc)
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, loc)
	if cfg.shouldDisableDate == nil {
		target := first
		if end {
			target = last
		}
		if monthDisabled(target, minD, maxD) || (allow != nil && !allow(target)) {
			return time.Time{}, false
		}
		return target, true
	}
	for i := 0; i < last.Day(); i++ {
		target := first.AddDate(0, 0, i)
		if end {
			target = last.AddDate(0, 0, -i)
		}
		if !calendarDayDisabled(target, minD, maxD, cfg) && (allow == nil || allow(target)) {
			return target, true
		}
	}
	return time.Time{}, false
}

// calendarPickInvalid 报告 Picker 草稿是否含禁用端点（单日看 start，区间看
// start / end；零值视为未选，不算禁用）。用于确认按钮的禁用状态。
func calendarPickInvalid(startD, endD time.Time, single bool, minD, maxD time.Time, cfg *calendarConfig) bool {
	if !startD.IsZero() && calendarDayDisabled(startD, minD, maxD, cfg) {
		return true
	}
	if !single && !endD.IsZero() && calendarDayDisabled(endD, minD, maxD, cfg) {
		return true
	}
	return false
}

// sameCalendarDay reports whether a and b name the same civil day, ignoring
// their Location and time of day. min/max bounds and selected values may come
// from UTC-parsed timestamps while the grid is built in a local zone; comparing
// the calendar fields keeps "含当天" true across locations.
func sameCalendarDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// calendarDayBefore reports whether a is an earlier civil day than b.
func calendarDayBefore(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	if ay != by {
		return ay < by
	}
	if am != bm {
		return am < bm
	}
	return ad < bd
}

// calendarDayAfter reports whether a is a later civil day than b.
func calendarDayAfter(a, b time.Time) bool { return calendarDayBefore(b, a) }

func calendarWeekdays() []string {
	wd := loc().CalendarWeekdays
	if len(wd) < 7 {
		wd = DefaultLocale().CalendarWeekdays
	}
	return wd
}

// calendarWeekStartOf 归一每周起始日：零值即周日，越界值回退到周日。
func calendarWeekStartOf(day time.Weekday) time.Weekday {
	if day < time.Sunday || day > time.Saturday {
		return time.Sunday
	}
	return day
}

// Calendar 独立月视图（单日选择；值由 time.Time 信号绑定）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.Calendar(day,
//	    antmobile.CalendarOnChoose(func(d time.Time) { /* 选中某天 */ }))
func Calendar(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.Calendar: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return legacyCalendar(day, nil, cfg)
}

// CalendarRange 区间月视图（起止各一个 time.Time 信号）：两次点击成区间，
// 完成后再次点击开启新一轮选择（与 antd-mobile Calendar range 一致）。
func CalendarRange(start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if start == nil {
		panic("antmobile.CalendarRange: start signal must not be nil")
	}
	if end == nil {
		panic("antmobile.CalendarRange: end signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return legacyCalendar(start, end, cfg)
}

// legacyCalendar 实现 antd-mobile Calendar（calendar.css）：6×7 网格含
// 相邻月日期（灰字、可点切换月份），顶部上一年 / 上月 / 标题 / 下月 / 下一年。
func legacyCalendar(day, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	sel := &calendarSelector{start: day, end: end, cfg: &cfg}
	l := loc()

	seed := day.Peek()
	if seed.IsZero() && end != nil {
		seed = end.Peek()
	}
	if seed.IsZero() {
		seed = calendarTodayOf(cfg)
	}
	// 页范围先归一（含 minPage > maxPage 收缩为单页）；日期范围与页范围正交。
	minP, maxP, pageBounded := calendarPageBoundsOf(cfg)
	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	seedMonth := monthStartOf(seed)
	if pageBounded {
		// 初始可见页落在页范围外时夹到最近边界。
		seedMonth = calendarClampPage(seedMonth, minP, maxP)
	}
	var cursor *ui.Signal[time.Time]
	if cfg.month != nil {
		// 外部绑定可见月份：零值初值按选中日（或当前时间）所在月份播种，
		// 非零初值保留（配置页范围时由下方 Watch 夹取）；由该信号决定可见
		// 月份，因此不再让 day 自动翻月。
		cursor = cfg.month
		// 视图构建期不能直接写信号（mygo vet）。零值播种放在 Watch 的 apply 里；
		// Watch 会立即跑首次 apply，并在信号被外部重置为零值时重新播种。
		ui.Watch(cursor.Get, func(v, _ time.Time) {
			if v.IsZero() {
				cursor.Set(seedMonth)
			}
		})
		if pageBounded {
			// 外部 Set 到页范围外的月份时夹写到最近边界；只夹可见游标，不
			// 触发 CalendarOnMonthChange（等价于外部直接改写，不算内置交互）。
			ui.Watch(cursor.Get, func(v, _ time.Time) {
				if v.IsZero() {
					return
				}
				ms := monthStartOf(v)
				if clamped := calendarClampPage(ms, minP, maxP); !clamped.Equal(ms) {
					cursor.Set(clamped)
				}
			})
		}
	} else {
		cursor = ui.NewSignal(seedMonth)
		ui.Watch(day.Get, func(v, _ time.Time) {
			if v.IsZero() {
				return
			}
			ms := monthStartOf(v)
			if pageBounded {
				ms = calendarClampPage(ms, minP, maxP)
			}
			if ms != cursor.Peek() {
				cursor.Set(ms)
			}
		})
	}
	// setMonth 是内置翻月（头部按钮 / 相邻月日期 / 跨月方向键）的统一入口：
	// 归一为月初写入 cursor，并在可见月实际变化时触发 CalendarOnMonthChange。
	// 外部直接改写 CalendarMonth 不经过这里，因此不会触发回调。
	setMonth := func(month time.Time) {
		ms := monthStartOf(month)
		if pageBounded && !calendarPageNavAllowed(ms, minP, maxP, minD, maxD, true) {
			return
		}
		prev := monthStartOf(cursor.Peek())
		if pageBounded {
			prev = calendarClampPage(prev, minP, maxP)
		}
		cursor.Set(ms)
		if cfg.onMonthChange != nil && !prev.Equal(ms) {
			cfg.onMonthChange(ms)
		}
	}
	navAllowed := func(target time.Time) bool {
		return !pageBounded || calendarPageNavAllowed(target, minP, maxP, minD, maxD, true)
	}
	weekStart := calendarWeekStartOf(cfg.weekStart)
	cellH := calendarCellDIP
	if cfg.cellHeightDIP > 0 {
		cellH = cfg.cellHeightDIP
	}
	today := calendarTodayOf(cfg)
	// 键盘方向键跨月时先切换 cursor，再等 Dynamic 重建完网格后聚焦目标格。
	cellsByDate := map[time.Time]ui.Element{}
	var pendingTarget time.Time

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
	)
	root.Children(func() {
		ui.Dynamic(func() {
			cur := cursor.Get()
			if cur.IsZero() {
				// 外部把 CalendarMonth 写回零值时仍展示有效月份。
				cur = seedMonth
			}
			cur = monthStartOf(cur)
			if pageBounded {
				// 页范围之外的当前页夹到最近边界（显示与后续导航都以 cur 为准）。
				cur = calendarClampPage(cur, minP, maxP)
			}
			start := dateOnlyOf(day.Get())
			var endD time.Time
			if end != nil {
				endD = dateOnlyOf(end.Get())
			}
			year, month := cur.Year(), cur.Month()
			cellsByDate = map[time.Time]ui.Element{}

			// 头部：padding-top 4；按钮 padding 4px 8px，箭头高 22。
			// CalendarHideHeader 为 true 时整个头部不构建（星期行与网格保留）。
			if !cfg.hideHeader {
				header := ui.Row().Style(
					s.AlignSelf(s.Stretch),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.PaddingTop(dip4),
				)
				arrowBtn := func(label, svg string, rotate, enabled bool, onClick func(), custom func() ui.Element) {
					btn := ui.ButtonBase().Style(
						s.Background(s.Transparent),
						s.Padding(dip4, dip8),
						s.Shrink(0),
					)
					btn.Label(label)
					btn.Children(func() {
						if custom != nil {
							// 自定义节点在按钮容器内构建；返回零值 Element
							// 时移除空槽并回退默认箭头（位置 / 命中 / aria 不变）。
							var built ui.Element
							slot := ui.Box().Style(s.Align(s.Center), s.Justify(s.Center))
							slot.Children(func() { built = custom() })
							if built.Valid() {
								return
							}
							slot.Remove()
						}
						icon := Icon(svg, IconSizeDIP(22), IconColor(tok.Primary))
						if rotate {
							icon.Style(s.Rotate(180))
						}
					})
					btn.OnClick(func() {
						if enabled {
							onClick()
						}
					})
					if !enabled {
						btn.Disabled(true)
					}
				}
				prevYear := cur.AddDate(-1, 0, 0)
				prevMonth := cur.AddDate(0, -1, 0)
				nextMonth := cur.AddDate(0, 1, 0)
				nextYear := cur.AddDate(1, 0, 0)
				header.Children(func() {
					arrowBtn(l.CalendarPrevYear, calendarArrowDoubleSVG, false, navAllowed(prevYear), func() {
						setMonth(prevYear)
					}, cfg.prevYearButton)
					arrowBtn(l.CalendarPrevMonth, calendarArrowLeftSVG, false, navAllowed(prevMonth), func() {
						setMonth(prevMonth)
					}, cfg.prevMonthButton)
					monthFmt := l.CalendarMonthFormat
					if monthFmt == "" {
						monthFmt = DefaultLocale().CalendarMonthFormat
					}
					titleBox := ui.Box().Style(
						s.Grow(1), s.Shrink(1),
						s.Align(s.Center), s.Justify(s.Center),
					)
					titleBox.Children(func() {
						ui.Text(cur.Format(monthFmt)).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize(10)),
						)
					})
					arrowBtn(l.CalendarNextMonth, calendarArrowLeftSVG, true, navAllowed(nextMonth), func() {
						setMonth(nextMonth)
					}, cfg.nextMonthButton)
					arrowBtn(l.CalendarNextYear, calendarArrowDoubleSVG, true, navAllowed(nextYear), func() {
						setMonth(nextYear)
					}, cfg.nextYearButton)
				})
			}

			// 星期行：高 45、底部 1px 线、字号 15、左右 8。
			weekdays := calendarWeekdays()
			mark := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Height(calendarWeekMarkDIP),
				s.Padding(0, dip8),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Align(s.Center),
			)
			mark.Children(func() {
				for i := 0; i < 7; i++ {
					cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center))
					cell.Children(func() {
						ui.Text(weekdays[(int(weekStart)+i)%7]).Style(
							s.TextColor(tok.Text),
							s.FontSize(tok.FontSize(7)),
						)
					})
				}
			})

			// 日期网格：固定 6 行（42 格），含相邻月日期。
			first := time.Date(year, month, 1, 0, 0, 0, 0, cur.Location())
			// 表头从 weekStart（默认周日 = CalendarWeekdays[0]）开始：
			// offset = 1 号所在列（与 pickerCalendarView 同一套网格口径）。
			offset := (int(first.Weekday()) - int(weekStart) + 7) % 7
			gridStart := first.AddDate(0, 0, -offset)
			cells := ui.Column().Style(s.AlignSelf(s.Stretch), s.Padding(dip8, dip8, dip4))
			cells.Children(func() {
				for w := 0; w < 6; w++ {
					line := ui.Row().Style(s.AlignSelf(s.Stretch))
					line.Children(func() {
						for col := 0; col < 7; col++ {
							d := gridStart.AddDate(0, 0, w*7+col)
							inMonth := d.Month() == month && d.Year() == year
							disabledDay := calendarDayDisabled(d, minD, maxD, &cfg)
							if !disabledDay && pageBounded {
								// 页范围之外的相邻月格（目标月不可导航）按禁用日处理：
								// 不切月、不选中、不可聚焦、不进入键盘焦点。
								disabledDay = !calendarPageNavAllowed(monthStartOf(d), minP, maxP, minD, maxD, true)
							}
							isBegin := inMonth && !start.IsZero() && sameCalendarDay(d, start)
							isEnd := inMonth && !endD.IsZero() && sameCalendarDay(d, endD)
							isSelect := false
							if sel.single() {
								isSelect = isBegin || isEnd
							} else if inMonth && !start.IsZero() && !endD.IsZero() {
								isSelect = isBegin || isEnd || (calendarDayAfter(d, start) && calendarDayBefore(d, endD))
							}
							cell := ui.Box().Style(
								s.Grow(1), s.Shrink(1),
								s.Height(cellH),
								s.MarginBottom(dip4),
								s.Padding(dip2),
								s.AlignSelf(s.Stretch),
							)
							textColor := tok.Text
							if !inMonth || disabledDay {
								textColor = tok.Light
							}
							if inMonth && sameCalendarDay(d, today) && !isSelect && !disabledDay {
								textColor = tok.Primary
							}
							// antd-mobile calendar.css：区间内所有选中日都是实底主色 +
							// 白字；仅 begin 左圆角、end 右圆角，中间日不加圆角
							// （浅主色 10% 是 CalendarPickerView 的样式，不用于 Calendar）。
							if isSelect {
								if disabledDay {
									// 上游 .cell-disabled.cell-selected：选中底保留主色，
									// 日期数字改用 Light（disabled 规则在 selected 之后）。
									textColor = tok.Light
								} else {
									textColor = tok.TextLightSolid
								}
								cell.Style(s.Background(tok.Primary))
								if isBegin && !isEnd {
									cell.Style(s.Radius(dip4, 0, 0, dip4))
								} else if isEnd && !isBegin {
									cell.Style(s.Radius(0, dip4, dip4, 0))
								} else if isBegin && isEnd {
									cell.Style(s.Radius(dip4))
								}
							}
							dd := dateOnlyOf(d)
							cell.Children(func() {
								buildContent := func() ui.Element {
									col := ui.Column().Style(
										s.Width(s.Fill), s.Height(s.Fill),
										s.Align(s.Center),
										s.Justify(s.End),
										s.Overflow(s.Clip),
									)
									col.Children(func() {
										if cfg.renderDate != nil {
											// 自定义日期数字：槽继承原数字文字色 / 字号，
											// 只替换数字节点；返回零值 Element 时回退旧数字。
											var built ui.Element
											slot := ui.Box().Style(
												s.TextColor(textColor),
												s.FontSize(tok.FontSize(10)),
												s.Align(s.Center),
												s.Justify(s.Center),
											)
											slot.Children(func() { built = cfg.renderDate(dd) })
											if built.Valid() {
												// 保留该格的自定义节点，继续渲染下方标签。
											} else {
												slot.Remove()
												ui.Text(strconv.Itoa(d.Day())).Style(
													s.TextColor(textColor),
													s.FontSize(tok.FontSize(10)),
												)
											}
										} else {
											ui.Text(strconv.Itoa(d.Day())).Style(
												s.TextColor(textColor),
												s.FontSize(tok.FontSize(10)),
											)
										}
										// 自定义标签（antd renderLabel）：在列内创建并取代
										// 默认 12DIP 空占位；零值 Element 回退到空占位。
										if cfg.renderLabel != nil {
											if label := cfg.renderLabel(dd); label.Valid() {
												return
											}
										}
										// 底部 12px 预留行（antd renderLabel 空）。
										ui.Box().Style(s.Height(dip12))
									})
									return col
								}
								if cfg.cellRender == nil {
									buildContent()
									return
								}
								// origin 先放进临时 holder，便于回调把它 ReparentTo
								// 到自己的包裹容器；arena 收集回调里创建的所有节点，
								// 返回零值时可整体移除（不留孤儿节点）。
								holder := ui.Box()
								var origin ui.Element
								holder.Children(func() { origin = buildContent() })
								arena := ui.Box()
								var wrapped ui.Element
								arena.Children(func() { wrapped = cfg.cellRender(origin, dd) })
								if wrapped.Valid() {
									if wrapped.ReparentTo(cell) {
										arena.Remove()
									}
									// 回调若包裹了 origin，holder 已空；若返回全新的
									// 替换节点，holder 里的 origin 随 holder 一起移除。
									holder.Remove()
									return
								}
								arena.Remove()
								if !origin.ReparentTo(cell) {
									// 保底：搬运失败时保留 holder 中的原内容。
									return
								}
								holder.Remove()
							})
							ariaLabel := dd.Format("2006-01-02")
							if cfg.dayAriaLabel != nil {
								if custom := cfg.dayAriaLabel(dd); custom != "" {
									ariaLabel = custom
								}
							}
							cell.Role(ui.RoleButton).Label(ariaLabel).AccessSelected(isSelect)
							if disabledDay {
								cell.AccessDisabled(true)
							} else {
								cell.Focusable()
								inM := inMonth
								cell.OnClick(func() {
									if !inM {
										setMonth(dd)
									}
									sel.click(dd, disabledDay)
								})
								cell.OnKey(func(k ui.KeyEvent) bool {
									if k.Mods != 0 {
										return false
									}
									switch k.Key {
									case ui.KeyEnter, ui.KeySpace:
										if !inM {
											// 相邻月格：切月会重建整个 Dynamic，焦点
											// 按位置无法自动恢复；与跨月方向键共用
											// pendingTarget，重建后延后一帧聚焦该格。
											pendingTarget = dd
											setMonth(dd)
										}
										sel.click(dd, disabledDay)
										return true
									case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
										delta := 0
										switch k.Key {
										case ui.KeyLeft:
											delta = -1
										case ui.KeyRight:
											delta = 1
										case ui.KeyUp:
											delta = -7
										case ui.KeyDown:
											delta = 7
										}
										target, ok := calendarKeyTarget(dd, delta, minD, maxD, &cfg, nil)
										if !ok {
											return true
										}
										if target.Year() != year || target.Month() != month {
											if pageBounded && !calendarPageInRange(monthStartOf(target), minP, maxP) {
												// 键盘同样不越过页边界：不切页、不移动焦点。
												return true
											}
											pendingTarget = target
											setMonth(target)
										} else if el, ok := cellsByDate[target]; ok {
											el.Focus()
										}
										return true
									case ui.KeyHome, ui.KeyEnd:
										target, ok := calendarEdgeTarget(year, month, cur.Location(), k.Key == ui.KeyEnd, minD, maxD, &cfg, nil)
										if !ok {
											return true
										}
										if el, ok := cellsByDate[target]; ok {
											el.Focus()
										}
										return true
									}
									return false
								})
								if inMonth {
									cellsByDate[dd] = cell
								}
							}
						}
					})
				}
			})
			// 跨月方向键：cursor 变化触发本 Dynamic 重建；重建完成后延后一帧
			// 聚焦目标格（此时新格已挂载；同月移动在 OnKey 里直接 Focus）。
			if !pendingTarget.IsZero() {
				f := pendingTarget
				if el, ok := cellsByDate[f]; ok {
					c.After(0, func() {
						pendingTarget = time.Time{}
						el.Focus()
					})
				}
			}
		})
	})
	return root
}

// CalendarPickerView 内嵌月列表（antd-mobile CalendarPickerView：顶部标题
// + 星期行 + 64vh 滚动月列表，默认从当月到未来 6 个月，含吸顶月标题与
// 「今日 / 开始 / 结束」标签）：
//
//	day := ui.NewSignal(time.Now())
//	antmobile.CalendarPickerView(day)
func CalendarPickerView(day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if day == nil {
		panic("antmobile.CalendarPickerView: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return pickerCalendarView(day, nil, cfg)
}

// CalendarPickerViewRange 区间版 CalendarPickerView（起止两个信号）。
func CalendarPickerViewRange(start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if start == nil {
		panic("antmobile.CalendarPickerViewRange: start signal must not be nil")
	}
	if end == nil {
		panic("antmobile.CalendarPickerViewRange: end signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return pickerCalendarView(start, end, cfg)
}

// pickerCalendarView 实现 antd-mobile CalendarPickerView：可滚动月列表。
func pickerCalendarView(start, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	l := loc()
	weekStart := calendarWeekStartOf(cfg.weekStart)
	sel := &calendarSelector{start: start, end: end, cfg: &cfg}
	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	today := calendarTodayOf(cfg)
	// 可滚动月列表在单次 Dynamic 内渲染全部月份；方向键跨月时直接从
	// pickerCells 取目标格并 Focus（目标不在已渲染范围时由 OnKey 拦截）。
	pickerCells := map[time.Time]ui.Element{}
	title := cfg.title
	if title == "" {
		title = l.CalendarTitle
	}
	sizeH := c.Size().Peek().Height
	if sizeH <= 0 {
		sizeH = 640
	}
	bodyH := sizeH * calendarPickerBodyRate

	root := ui.Column().Style(
		s.AlignSelf(s.Stretch),
		s.Width(s.Fill),
		s.Background(tok.Background),
	)
	root.Children(func() {
		// 顶部标题：padding 12、底部 1px、字号 18 居中。
		// CalendarHideTitle(true) 时整个标题槽（含默认文本 / 自定义节点）不
		// 构建、不占位，也不调用 CalendarTitleContent 回调。
		if !cfg.hideTitle {
			header := ui.Row().Style(
				s.AlignSelf(s.Stretch),
				s.Padding(dip12, dip12),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Align(s.Center),
				s.Justify(s.Center),
			)
			header.Children(func() {
				if cfg.titleContent != nil {
					// 自定义节点槽：继承默认标题字号 / 颜色 / 字重，单行裁剪并
					// 约束宽度（320 窄窗 / 超长内容都不撑破头部）。弹层里额外
					// 两侧对称留白，避免与右上角关闭按钮重叠；短内容居中不变。
					slotAttrs := []s.Attr{
						s.Grow(1), s.Shrink(1), s.MinWidth(0),
						s.Align(s.Center), s.Justify(s.Center),
						s.Overflow(s.Clip),
						s.NoWrap(true),
						s.TextAlign(s.Center),
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize(10)),
					}
					if cfg.titleReserveClose {
						slotAttrs = append(slotAttrs, s.Padding(0, tok.Space(8)))
					}
					slot := ui.Box().Style(slotAttrs...)
					var built ui.Element
					slot.Children(func() { built = cfg.titleContent() })
					if built.Valid() {
						// 文本根节点自动单行省略；其它节点靠槽的 NoWrap +
						// Overflow Clip 保高、限宽。
						built.Style(s.SingleLine(true))
						return
					}
					// nil / 零值（!Valid）回退既有 CalendarTitle / Locale 文本；
					// 回调内创建但未返回的节点随槽移除。
					slot.Remove()
				}
				ui.Text(title).Style(
					s.TextColor(tok.Text),
					s.FontSize(tok.FontSize(10)),
					s.TextAlign(s.Center),
				)
			})
		}
		// 星期行：高 45、字号 14（--adm-font-size-6）、左右 8、底部 1px。
		weekdays := calendarWeekdays()
		mark := ui.Row().Style(
			s.AlignSelf(s.Stretch),
			s.Height(calendarWeekMarkDIP),
			s.Padding(0, dip8),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(tok.Border),
			s.Align(s.Center),
		)
		mark.Children(func() {
			for i := 0; i < 7; i++ {
				cell := ui.Box().Style(s.Grow(1), s.Shrink(1), s.Align(s.Center), s.Justify(s.Center))
				cell.Children(func() {
					ui.Text(weekdays[(int(weekStart)+i)%7]).Style(
						s.TextColor(tok.Text),
						s.FontSize(tok.FontSize(6)),
					)
				})
			}
		})
		// 滚动月列表：高 64vh。
		scroll := ui.ScrollView().Style(
			s.Width(s.Fill),
			s.Height(bodyH),
			s.AlignSelf(s.Stretch),
		)
		scroll.Children(func() {
			ui.Dynamic(func() {
				pickerCells = map[time.Time]ui.Element{}
				sVal := dateOnlyOf(start.Get())
				var eVal time.Time
				if end != nil {
					eVal = dateOnlyOf(end.Get())
				}
				nowMonth := monthStartOf(today)
				minM := nowMonth
				maxM := nowMonth.AddDate(0, 6, 0)
				// 显式 min/max 直接决定可滚动月份范围（antd calendar-picker-view
				// 的 minDay/maxDay）；未设边界时才用「当前月..+6 月」默认并因
				// 外部选中值越界而扩展。
				if !cfg.minDate.IsZero() {
					minM = monthStartOf(cfg.minDate)
				} else {
					if !sVal.IsZero() && monthStartOf(sVal).Before(minM) {
						minM = monthStartOf(sVal)
					}
					if !eVal.IsZero() && monthStartOf(eVal).Before(minM) {
						minM = monthStartOf(eVal)
					}
				}
				if !cfg.maxDate.IsZero() {
					maxM = monthStartOf(cfg.maxDate)
				} else {
					if !sVal.IsZero() && monthStartOf(sVal).After(maxM) {
						maxM = monthStartOf(sVal)
					}
					if !eVal.IsZero() && monthStartOf(eVal).After(maxM) {
						maxM = monthStartOf(eVal)
					}
				}
				// 只给了远期的 minDate、未给 maxDate 时，默认上限（当前月 + 6）
				// 可能早于 minM；此时不能让后面的 minM=maxM 把范围塌缩到默认上限，
				// 否则整个面板只有一个月且全部日期被 minDate 禁用。展示 min 起 7 个月。
				if cfg.maxDate.IsZero() && !cfg.minDate.IsZero() && maxM.Before(minM) {
					maxM = minM.AddDate(0, 6, 0)
				}
				if minM.After(maxM) {
					minM = maxM
				}
				// 键盘跳过的额外边界：目标所属月份必须在当前可见月份范围内
				// （CalendarPickerView 不会渲染范围外的月份）。
				monthOK := func(t time.Time) bool {
					tm := monthStartOf(t)
					return !tm.Before(minM) && !tm.After(maxM)
				}
				monthFmt := l.CalendarMonthFormat
				if monthFmt == "" {
					monthFmt = DefaultLocale().CalendarMonthFormat
				}
				for m := minM; !m.After(maxM); m = m.AddDate(0, 1, 0) {
					cursor := m
					block := ui.Column().Style(s.AlignSelf(s.Stretch))
					block.Children(func() {
						// 吸顶月标题：灰底 box、padding 8×20、字号 18 居中。
						mt := ui.Row().Style(
							s.Position(s.Sticky),
							s.Top(0),
							s.Background(tok.Box),
							s.Padding(dip8, dip20),
							s.AlignSelf(s.Stretch),
							s.Align(s.Center),
							s.Justify(s.Center),
						)
						mt.Children(func() {
							ui.Text(cursor.Format(monthFmt)).Style(
								s.TextColor(tok.Text),
								s.FontSize(tok.FontSize(10)),
								s.TextAlign(s.Center),
							)
						})
						// 日期网格：4×8 内边距、格宽 1/7、高 55、下边距 4、内边距 2。
						grid := ui.Column().Style(s.AlignSelf(s.Stretch), s.Padding(dip4, dip8))
						grid.Children(func() {
							year, month := cursor.Year(), cursor.Month()
							first := time.Date(year, month, 1, 0, 0, 0, 0, cursor.Location())
							offset := (int(first.Weekday()) - int(weekStart) + 7) % 7
							days := time.Date(year, month+1, 0, 0, 0, 0, 0, cursor.Location()).Day()
							rows := (offset + days + 6) / 7
							line := func(w int) {
								row := ui.Row().Style(s.AlignSelf(s.Stretch))
								row.Children(func() {
									for col := 0; col < 7; col++ {
										idx := w*7 + col - offset
										if idx < 0 || idx >= days {
											ui.Box().Style(
												s.Grow(1), s.Shrink(1),
												s.Height(calendarPickerCellDIP),
												s.MarginBottom(dip4),
											)
											continue
										}
										d := time.Date(year, month, idx+1, 0, 0, 0, 0, cursor.Location())
										disabledDay := calendarDayDisabled(d, minD, maxD, &cfg)
										isBegin := !sVal.IsZero() && sameCalendarDay(d, sVal)
										isEnd := !eVal.IsZero() && sameCalendarDay(d, eVal)
										isSelect := false
										if sel.single() {
											isSelect = isBegin || isEnd
										} else if !sVal.IsZero() && !eVal.IsZero() {
											isSelect = isBegin || isEnd || (calendarDayAfter(d, sVal) && calendarDayBefore(d, eVal))
										}
										cell := ui.Box().Style(
											s.Grow(1), s.Shrink(1),
											s.Height(calendarPickerCellDIP),
											s.MarginBottom(dip4),
											s.Padding(dip2),
											s.AlignSelf(s.Stretch),
										)
										// 选中底色与圆角（calendar-picker-view.css）。
										if isBegin || isEnd {
											cell.Style(s.Background(tok.Primary))
											if isBegin && !isEnd {
												cell.Style(s.Radius(dip4, 0, 0, dip4))
											} else if isEnd && !isBegin {
												cell.Style(s.Radius(0, dip4, dip4, 0))
											} else {
												cell.Style(s.Radius(dip4))
											}
										} else if isSelect {
											cell.Style(s.Background(tok.Primary.Alpha(0.1)))
										}
										dateColor := tok.Text
										if disabledDay {
											dateColor = tok.Light
										} else if isSelect {
											if isBegin || isEnd {
												dateColor = tok.TextLightSolid
											}
										} else if sameCalendarDay(d, today) {
											dateColor = tok.Primary
										}
										// 顶部标签：开始 / 结束 / 开始/结束 / 今日。
										topLabel := ""
										if !sel.single() {
											switch {
											case isBegin && isEnd:
												topLabel = l.CalendarStartAndEnd
											case isBegin:
												topLabel = l.CalendarStart
											case isEnd:
												topLabel = l.CalendarEnd
											}
										}
										if topLabel == "" && sameCalendarDay(d, today) && !isSelect {
											topLabel = l.CalendarToday
										}
										topColor := tok.Weak
										if isSelect {
											topColor = tok.TextLightSolid
										} else if disabledDay {
											topColor = tok.Light
										}
										dd := dateOnlyOf(d)
										cell.Children(func() {
											colB := ui.Column().Style(
												s.Width(s.Fill), s.Height(s.Fill),
												s.Align(s.Center),
												s.Justify(s.Center),
											)
											colB.Children(func() {
												// renderTop / renderBottom 自定义槽：固定 14 DIP 高，
												// 继承原顶部标签的状态色与字号；返回零值时整槽移除
												// （不占高度），回调里创建但未返回的节点也一并移除。
												renderSlot := func(fn func(time.Time) ui.Element) {
													slot := ui.Box().Style(
														s.Height(dip14),
														s.Align(s.Center), s.Justify(s.Center),
														s.AlignSelf(s.Stretch),
														s.Overflow(s.Clip),
														s.TextColor(topColor),
														s.FontSize(tok.FontSize(1)),
													)
													var built ui.Element
													slot.Children(func() { built = fn(dd) })
													if !built.Valid() {
														slot.Remove()
													}
												}
												if cfg.renderTop == nil {
													top := ui.Box().Style(
														s.Height(dip14), s.Align(s.Center), s.Justify(s.Center),
														s.AlignSelf(s.Stretch),
													)
													top.Children(func() {
														ui.Text(topLabel).Style(
															s.TextColor(topColor),
															s.FontSize(tok.FontSize(1)),
														)
													})
												} else {
													renderSlot(cfg.renderTop)
												}
												dt := ui.Row().Style(
													s.Height(dip22),
													s.Align(s.Center), s.Justify(s.Center),
													s.AlignSelf(s.Stretch),
												)
												dt.Children(func() {
													if cfg.renderDate != nil {
														// 自定义日期数字：槽继承 PickerView 原日期的
														// 文字色 / 8 档字号 / 22 行高；零值回退旧数字。
														var built ui.Element
														slot := ui.Box().Style(
															s.TextColor(dateColor),
															s.FontSize(tok.FontSize(8)),
															s.LineHeight(22.0/16.0),
															s.Align(s.Center),
															s.Justify(s.Center),
														)
														slot.Children(func() { built = cfg.renderDate(dd) })
														if built.Valid() {
															// 保留自定义节点；顶部标签 / 底部占位不变。
														} else {
															slot.Remove()
															ui.Text(strconv.Itoa(d.Day())).Style(
																s.TextColor(dateColor),
																s.FontSize(tok.FontSize(8)),
																s.LineHeight(22.0/16.0),
															)
														}
													} else {
														ui.Text(strconv.Itoa(d.Day())).Style(
															s.TextColor(dateColor),
															s.FontSize(tok.FontSize(8)),
															s.LineHeight(22.0/16.0),
														)
													}
												})
												if cfg.renderBottom == nil {
													// 底部 14px 预留行（renderBottom 默认空）。
													ui.Box().Style(s.Height(dip14))
												} else {
													renderSlot(cfg.renderBottom)
												}
											})
										})
										cell.Role(ui.RoleButton).Label(dd.Format("2006-01-02")).AccessSelected(isSelect)
										if disabledDay {
											cell.AccessDisabled(true)
										} else {
											cell.Focusable()
											cell.OnClick(func() {
												sel.click(dd, disabledDay)
											})
											cell.OnKey(func(k ui.KeyEvent) bool {
												if k.Mods != 0 {
													return false
												}
												switch k.Key {
												case ui.KeyEnter, ui.KeySpace:
													sel.click(dd, disabledDay)
													return true
												case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
													delta := 0
													switch k.Key {
													case ui.KeyLeft:
														delta = -1
													case ui.KeyRight:
														delta = 1
													case ui.KeyUp:
														delta = -7
													case ui.KeyDown:
														delta = 7
													}
													target, ok := calendarKeyTarget(dd, delta, minD, maxD, &cfg, monthOK)
													if !ok {
														return true
													}
													if el, ok := pickerCells[target]; ok {
														el.Focus()
													}
													return true
												case ui.KeyHome, ui.KeyEnd:
													target, ok := calendarEdgeTarget(year, month, cursor.Location(), k.Key == ui.KeyEnd, minD, maxD, &cfg, monthOK)
													if !ok {
														return true
													}
													if el, ok := pickerCells[target]; ok {
														el.Focus()
													}
													return true
												}
												return false
											})
											pickerCells[dd] = cell
										}
									}
								})
							}
							for w := 0; w < rows; w++ {
								line(w)
							}
						})
					})
				}
			})
		})
	})
	return root
}

// CalendarPickerTitle / footer 共用：底部弹层内容（CalendarPickerView + 分隔线 + 确认按钮）。
func calendarPickerSheet(open *ui.Signal[bool], start, end *ui.Signal[time.Time], cfg calendarConfig) ui.Element {
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	minD, maxD := dateOnlyOf(cfg.minDate), dateOnlyOf(cfg.maxDate)
	// 确认按钮文案：非空选项优先；空串回退当前 Locale，再回退默认 Locale，
	// 避免定制 Locale 漏填 CalendarConfirm 时出现空文案按钮。
	confirmText := cfg.confirmText
	if confirmText == "" {
		confirmText = locOr(loc().CalendarConfirm, DefaultLocale().CalendarConfirm)
	}
	sizeH := c.Size().Peek().Height
	if sizeH <= 0 {
		sizeH = 640
	}
	sheet := ui.Column().Style(
		s.Width(s.Fill),
		s.AlignSelf(s.Stretch),
		s.Background(tok.Background),
		s.Radius(tok.RadiusM, tok.RadiusM, 0, 0),
		s.MinHeight(sizeH*calendarPickerMinRate),
	)
	// 弹层内部先写草稿信号，确认时才回写外部值并触发 OnChoose / OnRange；
	// 这样取消 / 关闭不修改外部信号，也不会在点选当天 / 区间第二击就提前
	// 触发一次回调、确认时又触发第二次（对齐 antd CalendarPicker 的弹层语义）。
	draftStart := ui.NewSignal(dateOnlyOf(start.Peek()))
	var draftEnd *ui.Signal[time.Time]
	if end != nil {
		draftEnd = ui.NewSignal(dateOnlyOf(end.Peek()))
	}
	// Popup 默认关闭后保活内容（不再每次重开重建），草稿信号必须随每次真正
	// 重新打开重置为外部当前值：取消/关闭不改外部值，重开仍从外部值开始；
	// 首拍 apply 是构建期的初始值，跳过（初始 open=true 已取外部值）。
	firstOpenWatch := true
	ui.Watch(open.Get, func(on, _ bool) {
		if firstOpenWatch {
			firstOpenWatch = false
			return
		}
		if !on {
			return
		}
		draftStart.Set(dateOnlyOf(start.Peek()))
		if draftEnd != nil {
			draftEnd.Set(dateOnlyOf(end.Peek()))
		}
	})
	// 弹层右上角有关闭按钮：标题槽两侧对称预留避让宽度（仅自定义节点路径
	// 生效，默认标题画面逐像素不变）。
	viewOpts := append(withCalendarViewOptions(cfg), calendarTitleReserveClose(true))
	sheet.Children(func() {
		if draftEnd == nil {
			CalendarPickerView(draftStart, viewOpts...)
		} else {
			CalendarPickerViewRange(draftStart, draftEnd, viewOpts...)
		}
		// 分隔线（divider 在页脚顶部 margin-top 0）。
		ui.Box().Style(
			s.Height(1),
			s.AlignSelf(s.Stretch),
			s.MarginBottom(dip16),
			s.Background(tok.Border),
		)
		footer := ui.Box().Style(
			s.AlignSelf(s.Stretch),
			s.Padding(0, dip20, dip16, dip20),
		)
		commitDraft := func() {
			cs := dateOnlyOf(draftStart.Peek())
			var ce time.Time
			if draftEnd != nil {
				ce = dateOnlyOf(draftEnd.Peek())
			}
			// 点击时重新读取草稿并复验，避免同帧写入后的过期快照；未配置谓词
			// 时保持旧行为（确认始终提交草稿，不做禁用校验）。
			if cfg.shouldDisableDate != nil && calendarPickInvalid(cs, ce, draftEnd == nil, minD, maxD, &cfg) {
				return
			}
			if !cs.Equal(dateOnlyOf(start.Peek())) {
				start.Set(cs)
			}
			if draftEnd == nil {
				if cfg.onChoose != nil {
					cfg.onChoose(cs)
				}
			} else {
				if !ce.Equal(dateOnlyOf(end.Peek())) {
					end.Set(ce)
				}
				if cfg.onRange != nil {
					cfg.onRange(cs, ce)
				}
			}
			open.Set(false)
		}
		footer.Children(func() {
			// 未配置谓词：保持旧的直接确认按钮（零像素 / 交互差异）。
			if cfg.shouldDisableDate == nil {
				Button(confirmText,
					ButtonColor(ColorPrimary),
					ButtonBlock(),
					ButtonOnClick(commitDraft),
				)
				return
			}
			// 草稿端点落入禁用日（外部值、min/max 越界或谓词判定）时确认按钮
			// 禁用：不写回、不回调、不关闭；用户改选可选日期后由 Dynamic 恢复。
			// 上游 CalendarPicker 的确认始终可点并原样回传草稿；本地按更严格
			// 的“拒绝提交无效草稿”处理（见 CalendarShouldDisableDate godoc）。
			ui.Dynamic(func() {
				chosenStart := dateOnlyOf(draftStart.Get())
				var chosenEnd time.Time
				if draftEnd != nil {
					chosenEnd = dateOnlyOf(draftEnd.Get())
				}
				invalid := calendarPickInvalid(chosenStart, chosenEnd, draftEnd == nil, minD, maxD, &cfg)
				Button(confirmText,
					ButtonColor(ColorPrimary),
					ButtonBlock(),
					ButtonDisabled(invalid),
					ButtonOnClick(commitDraft),
				)
			})
		})
	})
	return sheet
}

// withCalendarViewOptions 把配置转回日历视图选项（CalendarPickerView 使用）。
// 弹层用草稿信号渲染，因此不把 OnChoose / OnRange 透传给视图——回调只在
// 点击确认时由 calendarPickerSheet 触发一次。
func withCalendarViewOptions(cfg calendarConfig) []CalendarOption {
	out := []CalendarOption{
		CalendarAllowClear(cfg.allowClear),
		CalendarWeekStart(cfg.weekStart),
		CalendarToday(cfg.today),
	}
	if cfg.title != "" {
		out = append(out, CalendarTitle(cfg.title))
	}
	if cfg.titleContent != nil {
		out = append(out, CalendarTitleContent(cfg.titleContent))
	}
	if cfg.hideTitle {
		out = append(out, CalendarHideTitle(true))
	}
	if !cfg.minDate.IsZero() {
		out = append(out, CalendarMinDate(cfg.minDate))
	}
	if !cfg.maxDate.IsZero() {
		out = append(out, CalendarMaxDate(cfg.maxDate))
	}
	if cfg.shouldDisableDate != nil {
		out = append(out, CalendarShouldDisableDate(cfg.shouldDisableDate))
	}
	if cfg.renderDate != nil {
		out = append(out, CalendarRenderDate(cfg.renderDate))
	}
	if cfg.renderTop != nil {
		out = append(out, CalendarRenderTop(cfg.renderTop))
	}
	if cfg.renderBottom != nil {
		out = append(out, CalendarRenderBottom(cfg.renderBottom))
	}
	return out
}

// CalendarPicker 日历选择弹层（open 由 bool 信号绑定；底部圆角弹层 +
// 关闭按钮 + 确认页脚；点击确认时触发 CalendarOnChoose 并关闭）：
//
//	open := ui.NewSignal(false)
//	day := ui.NewSignal(time.Now())
//	antmobile.CalendarPicker(open, day)
func CalendarPicker(open *ui.Signal[bool], day *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if open == nil {
		panic("antmobile.CalendarPicker: open signal must not be nil")
	}
	if day == nil {
		panic("antmobile.CalendarPicker: day signal must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return Popup(open, func() {
		calendarPickerSheet(open, day, nil, cfg)
	}, PopupPositionOf(PopupBottom), PopupShowCloseIcon(true), popupTopRadius(8))
}

// CalendarPickerRange 区间版日历选择弹层（底部弹层 + 确认页脚）。
func CalendarPickerRange(open *ui.Signal[bool], start, end *ui.Signal[time.Time], opts ...CalendarOption) ui.Element {
	if open == nil {
		panic("antmobile.CalendarPickerRange: open signal must not be nil")
	}
	if start == nil || end == nil {
		panic("antmobile.CalendarPickerRange: start and end signals must not be nil")
	}
	cfg := parseCalendarOptions(opts)
	return Popup(open, func() {
		calendarPickerSheet(open, start, end, cfg)
	}, PopupPositionOf(PopupBottom), PopupShowCloseIcon(true), popupTopRadius(8))
}

// monthStartOf 返回 t 所在月份的 1 日零点（保留时区）。
func monthStartOf(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
}

// dateOnlyOf 按天归零（零值保持零值）。
func dateOnlyOf(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

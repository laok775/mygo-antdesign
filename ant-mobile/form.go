package antmobile

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Form / FormItem（antd-mobile v5.43.0 自建，docs/design/16 §6.5）。
//
// 视觉规格（form.css / form-item.css）：Form 内部由 List 承载（行左内边距
// 16px、content 右内边距 12px、body 仅上下 1px 边）；每项 content 顶边为
// 1px 分隔线（首项与 body 上边合并）；主区上下 12px。水平布局 label 作
// prefix：宽 6.8em（17px 字号下 115.6px）、右内边距 12px、上下 12px、
// TextSecondary 色、行高 1.5；必填星号绝对定位 left -0.6em、Danger 色、
// SimSun。垂直布局 label 在主区顶部：15px、下边距 4px。child 区为
// flex 且子项 flex:auto；错误文案 Danger、警告 Warning，均上边距 4px；
// footer 内边距 20px 12px。校验状态可由应用侧驱动：静态 Invalid 或响应式
// InvalidSignal（优先）；也可由 Rules 校验或 FormController / FormInstance
// 控制器驱动。反馈/帮助对齐上游 form-item.js：HasFeedback 不是桌面式对勾
// 图标，只是在 description 下追加 Errors（Danger）/ Warnings（Warning）列表；
// LabelHelp 才是 label 文本后的 QuestionCircle 帮助按钮与深色 Popover
// （mode=dark、trigger=click），与本地既有描述区 Help 文案是不同语义。
// LabelContent 只替换 label 位置的视觉节点：Label 仍提供字段名/读屏名与
// LabelHelp 文案，不改变校验、错误快照、Reset 或提交行为。
// Dependencies / DependValidate 提供跨字段校验：默认只在提交/显式校验时同步
// 执行，Form 级或本项（FormItemConfig.ValidateTrigger）处于失焦模式时另在本项
// 行根失焦时执行；Rules 优先，通过后按 items 顺序读取依赖当前 Value()；不做
// onChange 实时校验、不自动重算，DependValidate 为 nil 时保持旧无依赖路径。

// FormItemConfig 描述一个表单项。
type FormItemConfig struct {
	// Label 左侧标签（水平布局作 prefix，垂直布局作标题）；同时是字段键/依赖
	// 匹配、读屏字段名来源与 FormValidateMessages 的 "${label}" 变量源：非空白
	// Label 原样取用（不 trim），空或纯空白 Label 归一为空串，不回退字段名/控件
	// AriaLabel/LabelContent 视觉。LabelContent 只替换可见内容，不改变 "${label}"。
	Label string
	// Required 必填标记开关（对应 antd-mobile FormItem 的 required）。只控制
	// label 位置的必填标记显示，具体形态由 Form 级 FormRequiredMarkStyle 决定：
	// 默认 Asterisk 在 label 前显示红色星号；TextRequired 仅在 Required=true
	// 时于 label 后显示 "(必填)"；TextOptional 仅在 Required=false 时于 label
	// 后显示 "(选填)"；None 不显示任何标记。无论哪种标记样式，本字段都不参与
	// Rules / Dependencies / DependValidate 校验（规则必填仍请用
	// FormRule.Required，两者可同时设置）；也不会从 Rules.Required 自动推导。
	Required bool
	// Invalid 错误态（输入高亮 + 错误文案红字）。
	Invalid bool
	// InvalidSignal 动态错误态（可选）。非 nil 时优先于 Invalid，并随其变化
	// 刷新错误文案以及子控件的 Invalid / Description 无障碍状态。
	InvalidSignal *ui.Signal[bool]
	// InvalidText 错误文案（Invalid 时显示）。
	InvalidText string
	// Help 帮助文案（错误文案优先于它）。
	Help string
	// Child 控件区内容闭包（Input / Picker 行等）。
	Child func()
	// Extra 右侧附加文案（对应 antd-mobile FormItem 的 extra 字符串形态：
	// 弱色 15px、行高 1.5、左内边距 12px、最大宽度为右槽区域的 70%、单行
	// 截断）。ExtraContent 非 nil 时忽略本字段。
	Extra string
	// ExtraContent 右侧任意节点（Badge / Switch / Button / 图标等，对应
	// antd-mobile FormItem 的 extra ReactNode 形态）。非 nil 时优先于 Extra
	// 并忽略之；沿用 List.Item extra 槽位：不伸缩、左内边距 12px、弱色
	// 15px、行高 1.5、最大宽度为右槽区域的 70%，内容水平排列并垂直居中；
	// 不套用字符串的 SingleLine 截断，由内容自行控制。nil 回落 Extra；非 nil
	// 即使不绘制节点也占用槽位，空槽请传 nil。
	ExtraContent func()
	// Arrow 是否显示右箭头（对应 antd-mobile FormItem 的 arrow）。单独置
	// true 仍只显示箭头，不会因此让整行可点击或获得按钮语义；箭头固定位于
	// Extra 之后的最右侧。
	Arrow bool
	// ArrowIcon 自定义右箭头（SVG 源码常量，对应 antd-mobile arrowIcon 的
	// 图形形态）。非空即显示并替换默认 IconRightOutline（19DIP Light 色、
	// 左内边距 4px）；空串或无效源码沿用 Arrow 的显隐规则并回落默认箭头。
	// ArrowContent 非 nil 时忽略本字段。
	ArrowIcon string
	// ArrowContent 自定义右箭头节点（对应 antd-mobile arrow / arrowIcon 的
	// ReactNode 形态）。非 nil 即显示并优先于 ArrowIcon 与默认箭头；仍占原
	// 箭头槽位（左内边距 4px），节点自身颜色/尺寸不强制为 19DIP Light。nil
	// 回落 ArrowIcon / 默认箭头；非 nil 即视为提供箭头，不需要箭头请传 nil。
	ArrowContent func()
	// Value 提交或显式校验时读取本项当前值，供 Rules / DependValidate 校验
	// （通常传信号读取函数，如 sig.Get）。可组合多个信号（如 func() string {
	// return a.Get() + b.Get() }），每次提交或显式校验（FormInstance.ValidateFields /
	// ValidateField）都会重新调用，不缓存。Value 为 nil 时按空串 "" 处理：
	// Required 将其视为空值而失败，未设 Required 时 MinLen/MaxLen 与合法
	// Pattern 跳过空串（非法 Pattern 仍失败），Validator / DependValidate 仍
	// 以空串调用。本项既无 Rules 且 DependValidate 为 nil 时自身评估不调用
	// Value；但若其他项的 Dependencies 指向本项 Label，其评估仍可能读取本项
	// Value（见 Dependencies）。回调在不持有控制器内部锁时调用，可以同步重入
	// FormInstance 的方法（重入/并发语义见 FormInstance）；递归调用自身的
	// 终止由应用侧负责。
	//
	// 字段顺序：Value / Rules 仅追加在 FormItemConfig 末尾，以保持既有字段的
	// 相对顺序与类型不变（Value / Rules 之后的 Errors / Warnings / HasFeedback /
	// LabelHelp / HelpIcon / LabelContent / Dependencies / DependValidate
	// 同样只在既有字段之后追加）；旧的未键名字面量需在末尾补齐这些后加字段
	// 的零值才能继续编译（Go 要求未键名字面量列出全部字段），后续新增字段
	// 同样只能追加在末尾。
	Value func() string
	// Rules 同步字符串校验规则（见 FormRule），默认仅在 Form 提交或
	// FormInstance.ValidateFields / ValidateField 显式校验时按 items 顺序
	// 校验；所在 Form 传 FormValidateTriggerOnBlur() 或本项 ValidateTrigger 为
	// FormValidateTriggerBlur 时另在本项行根真实失焦时校验（初始/聚焦/值变化不
	// 校验；FormValidateTriggerOnSubmit 强制本项仅提交/显式校验，见
	// ValidateTrigger 与 FormValidateTriggerOnBlur）。nil / 空切片且
	// DependValidate 为 nil 表示本项不参与规则校验，走旧表单路径（任何模式下都
	// 不挂失焦校验）；DependValidate 非 nil 时即使 Rules 为空也参与校验（见
	// DependValidate）。成功提交或成功的显式校验会清空本项规则错误；含 Rules
	// 的项即使外部 Invalid / InvalidSignal 为真也会参与校验（外部 invalid 只
	// 影响显示优先级与子控件无障碍状态，不拦截提交）。
	Rules []FormRule
	// Errors 反馈错误文案列表（对应 antd-mobile FormItem 的 errors 数组）。
	// 仅 HasFeedback=true 时在 description 区追加：位于原单条描述之后、
	// Warnings 之前，逐项 Danger 色、13px、行高 1.5、上边距 4px；空串条目
	// 忽略；与当前单条描述完全相同的条目跳过（单条优先，同屏只显示一次）。
	// HasFeedback=false 时完全不参与渲染与无障碍描述（即使非空）。
	Errors []string
	// Warnings 反馈警告文案列表（对应 antd-mobile FormItem 的 warnings 数组）。
	// 仅 HasFeedback=true 时在 Errors 之后追加，逐项 Warning 色、13px、行高
	// 1.5、上边距 4px；空串条目忽略；与当前单条描述完全相同的条目跳过。
	// HasFeedback=false 时完全不参与渲染与无障碍描述（即使非空）。
	Warnings []string
	// HasFeedback 是否显示 Errors / Warnings 反馈列表（对应 antd-mobile
	// FormItem 的 hasFeedback，默认 false）。注意上游 hasFeedback 不是桌面式
	// 对勾/红叉图标，而只是开启 description 下错误/警告文本列表的开关：
	//   - false（默认）：完全保持旧逻辑——单条描述依次取外部 Invalid（或
	//     InvalidSignal）为真时的 InvalidText、否则规则错误、否则 Help（规则
	//     错误仅参与校验的项有；外部 Invalid 为真且 InvalidText 为空时仍不
	//     回落 Help），忽略 Errors / Warnings；布局/像素与旧版一致。
	//   - true：原单条描述逻辑不变（优先级不变、样式不变），随后按 Errors →
	//     Warnings 顺序逐项追加非空条目（Danger / Warning 色、13px、行高 1.5、
	//     上边距 4px）；与当前单条描述文案相同的条目不再重复追加（单条优先，
	//     该文案按单条样式显示）；Errors / Warnings 内部各自按传入顺序逐项
	//     渲染、互不去重。列表会一并加入子控件的无障碍 Description（换行
	//     分隔），读屏可读。HasFeedback=true 但两列表均为空（或仅空串）时
	//     仍走旧单条路径，像素与旧版一致。规则错误仍只由单条描述显示（外部
	//     Invalid 为真时按旧优先级让位隐藏），不会自动并入 Errors；列表也不
	//     参与 Rules 校验、FormInstance 错误快照或外部 Invalid 状态。
	HasFeedback bool
	// LabelHelp label 侧帮助文案（对应 antd-mobile FormItem 的 help；与本地
	// 既有 Help 不同：Help 是控件下方描述区的弱色单条帮助文案，LabelHelp 是
	// label 文本后帮助图标的深色 Popover 内容）。非空时在 label 文本后渲染
	// 一个可点击帮助图标按钮（默认 IconQuestionCircleOutline；HelpIcon 可
	// 覆盖）：水平布局位于 label 文本之后、垂直布局位于标题行；按钮可 Tab
	// 聚焦、Enter/Space 打开、再次点击关闭，点击外部/Esc 关闭并保持/归还
	// 焦点；点击不聚焦控件、不触发行点击或表单提交，也不并入控件自身的
	// AriaLabel/Description。按钮朗读名走 Locale 的 FormLabelHelpFormat
	// （有 Label 时）或 FormLabelHelp（Label 为空时），空串回退 DefaultLocale。
	// 空串时不渲染图标、不增加 Tab 停靠点，label 布局与旧版逐像素一致；此时
	// HelpIcon 被忽略。气泡内容为纯文本，超宽按窗口宽度换行并在窗口内夹取，
	// 不溢出；空 Label 时仍渲染图标并在水平布局作窄 prefix、垂直布局作标题行。
	LabelHelp string
	// HelpIcon label 侧帮助图标的自定义 SVG 源码（对应 antd-mobile FormItem
	// 的 helpIcon；如包内图标常量）。仅 LabelHelp 非空时生效；空串或无法解析
	// 的源码回落默认 IconQuestionCircleOutline；有效源码替换默认图形，尺寸
	// 仍为当前 label 字号（水平 17 DIP、垂直 15 DIP）、Weak 色、左间距 4px。
	// LabelHelp 为空时忽略本字段（不渲染图标，旧图不变）。
	HelpIcon string
	// LabelContent 自定义 label 位置的视觉节点（对应 antd-mobile FormItem 的
	// label ReactNode；本地 Label 仍为 string）。非 nil 时先调用闭包：返回有效
	// ui.Element（Valid）则替换 label 位置的可见文本（旧 Label 文本不再绘制）；
	// nil 或返回零值 Element 时回退旧 Label 文本，整图/行为与未传逐像素一致。
	//
	// Label 仍必填并继续作为字段键/错误归属、控件 LabelledBy 的读屏名，以及
	// LabelHelp 组合时的 FormLabelHelpFormat（%s = Label）文案；不因自定义节点
	// 内的可见文字或图标改变读屏名。Required 红星仍绝对定位在 label 前（左
	// -0.6em），LabelHelp 帮助按钮仍是其后的独立可聚焦 RoleButton，气泡内容、
	// 外部关闭与定位不变；水平布局 label 列宽仍为 6.8em + 右内边距 12px
	// （空 Label 但自定义节点有效时同样占该列），垂直布局仍在主列顶部、help
	// 行下边距 4px。不改变控件列宽、行内对齐、Extra/Arrow 槽或反馈文案布局。
	//
	// 自定义节点位于 label 文本盒内，仅替换视觉：继承 label 的 TextSecondary
	// 色、当前字号与 1.5 行高（节点自身的显式样式优先），不继承单行截断，也
	// 不强制为特定控件样式；节点宽度受现有 label 槽约束（可收缩、MaxWidth
	// 100%、横向 Clip），长文本在列内折行或裁剪，不撑破 320/窄窗，不挤压
	// 控件列或右侧 Extra/Arrow 槽。多节点请自行用 Row/Column 组合。
	//
	// 读屏与交互边界：label 文本盒（含自定义节点）标记 AccessHidden，读屏名
	// 仍只由 Label 提供；本字段不会为自定义节点新增 Role、焦点或读屏节点。
	// Label=="" 且 LabelContent 有效时仍绘制视觉节点并占水平 label 列，但不
	// 构造可命名锚点（LabelledBy 仍为空），因此不宣称完整可访问名；需要朗读名
	// 请同时给 Label 或给控件显式 AriaLabel（如 InputAriaLabel）。若自定义节点
	// 内包含可交互控件（如 Button/Switch），按 MyGo 最内层命中规则，点击/键盘
	// 只由该控件自身处理，不冒泡触发行/label 聚焦、表单校验或提交；但该控件在
	// AccessHidden 子树内，不独立进入读屏树，请不要把嵌套交互控件当作无障碍
	// 可达的唯一入口，需要独立读屏操作时请把按钮放在 label 外。
	//
	// LabelContent 只做渲染层替换：不改变 Rules / Dependencies / DependValidate /
	// FormInstance 校验、错误快照、ResetFields、成功提交与
	// Invalid/InvalidSignal/Help/Errors/Warnings 的优先级和布局；不涉及
	// validateTrigger/initialValues/normalize 或非字符串值。FormRequiredMarkStyle
	// 的标记仍按 FormItemConfig.Required 独立渲染：Asterisk 红星在自定义视觉前，
	// text-required / text-optional 括注在自定义视觉后（见 FormRequiredMarkStyle），
	// LabelHelp 再后；自定义节点不会替换或抑制标记。闭包在每次 FormItem 构建/
	// 动态或主题重建时各调用一次。
	LabelContent func() ui.Element
	// Dependencies 依赖字段的 Label 列表（同步提交模型的跨字段依赖子集），
	// 仅在 DependValidate 非 nil 时生效；DependValidate 为 nil 时完全忽略本
	// 字段（不分配错误信号、不额外调用 Value）。每个 key 是另一个项（或本项
	// 自身）的 FormItemConfig.Label（精确匹配）；评估本项时按 items 顺序扫描：
	// 同一 Label 有多个项时只取 items 中第一个匹配项；未命中任何项的 key、
	// 或命中项 Value 为 nil 时，deps 中该 key 的值为 ""。Dependencies 中重复
	// 的 key 只读取/提交一次；所有 key 都出现在 DependValidate 收到的独立新
	// map 中（包括缺失值 ""）。
	//
	// 读取时机（提交/显式校验；所在 Form 传 FormValidateTriggerOnBlur() 或本项
	// ValidateTrigger 为 FormValidateTriggerBlur 时另含本项行根真实失焦）：先读
	// 本项 Value 一次并按 Rules 评估；Rules 有失败时
	// 立即返回该文案，不读取依赖值、不调用 DependValidate；Rules 通过后才按
	// items 顺序读取每个尚未收集的依赖 key 对应首项的当前 Value() 一次
	// （依赖项自身有无 Rules/DependValidate 不影响读取，也不递归校验它）。
	// 所有依赖（包括与本项同名的自身依赖）统一遵循这个「首个匹配项」规则：
	// 当本项是自己 Label 的首个匹配项时，依赖扫描会再读一次本项 Value()（本项
	// 自身一次 + 依赖扫描一次）；当本项是同一 Label 的后续重复项时，
	// deps[本项.Label] 取首项的值，可能不等于本项传给 DependValidate 的
	// value，且依赖扫描不会重读本项（自身依赖不递归校验）。因此无 Dependencies
	// 的旧字段 Value 调用次数不变；有 Dependencies 且 DependValidate 非 nil 的
	// 项会在 Rules 通过后额外读取依赖项（首项）的 Value()。若某次 Value 回调在
	// 校验中使绑定失效/Form 卸载，评估立即中止，不写失效绑定。
	Dependencies []string
	// DependValidate 跨字段同步校验（对应 antd-mobile / rc-field-form 的
	// dependencies 校验函数在本地同步字符串模型的投影）。非 nil 即视为
	// 「含规则项」：即使 Rules 为空也参与所有规则路径——hasRules、规则错误
	// 信号（ruleErrs）、FormFooter 自动提交校验、FormInstance.ValidateFields /
	// ValidateField / Submit、OnFinishFailed / OnValidateFailed、
	// GetFieldError / GetFieldsError 错误快照与界面错误显示；nil 时完全保持
	// 旧行为，不分配错误信号、不额外调用 Value。
	//
	// 调用顺序与返回值：Rules 先评估（第一条失败即唯一文案）；Rules 通过且本
	// 字段非 nil 时调用 DependValidate(value, deps)。value 是本项本次读取的
	// 当前值（Value nil 时为 ""，与 Rules 使用同一个值，不重新读取）；deps 按
	// Dependencies 规则收集（每项 key 都存在，缺失/Value nil 为 ""；是本次调用
	// 的独立 map，可自由修改，不影响其它项或后续评估；Dependencies 为空时也
	// 传入非 nil 空 map）。value 始终是本项自身值；当本项是重复 Label 的后续项
	// 且依赖了自身 Label 时，deps[本项.Label] 取 items 首项的值，可能不等于
	// value。返回非空字符串即失败，原样作为本项唯一错误文案（不再套
	// Locale/Message）；返回 "" 通过。Rules 失败时不会调用 DependValidate；
	// DependValidate 失败也不会继续合并 Rules 的错误。评估所有项时不因前面的
	// 失败短路其余项。
	//
	// 触发时机与边界：默认仅在提交（FormFooter / Submit）或显式校验
	// （ValidateFields / ValidateField）时同步执行；所在 Form 传
	// FormValidateTriggerOnBlur() 或本项 ValidateTrigger 为 FormValidateTriggerBlur
	// 时另在本项行根真实失焦时同步执行（初始、聚焦、值变化与焦点仅进入浮层时都
	// 不执行）；FormValidateTriggerOnSubmit 强制本项仅提交/显式校验。不做 onChange
	// 实时校验或依赖自动重算：其它字段值变化不会自动重校验本项，下一次失焦（若
	// 本项处于失焦模式）/提交/显式校验才读取依赖新值。ValidateField 单字段校验同样读取
	// 其 Dependencies 当前值。DependValidate 在锁外调用，可同步重入 FormInstance
	// 方法（重入/并发/序号语义同 FormInstance，递归终止由应用侧负责）；每次调用
	// 用户回调（Value、Rules Validator、DependValidate）前后都检查绑定 still，
	// 绑定失效/重绑即停止，不再调用剩余依赖 Value 或 DependValidate，也不写失效
	// 绑定/调用其回调。
	DependValidate func(value string, deps map[string]string) string
	// ValidateTrigger 本项校验触发模式（FormValidateTriggerKind；对应 antd-mobile
	// FormItem 从 RcFieldProps 继承的 validateTrigger 逐项覆盖；移动 Form 沿用
	// FormItemConfig 数据模型，用枚举字段只追加在末尾）。零值
	// FormValidateTriggerInherit（未知数值同样归一为 Inherit）继承本次 Form 构建
	// 的 FormValidateTriggerOnBlur() 开关：Form 未传即仅提交/显式校验，Form 传了
	// 即失焦校验。FormValidateTriggerBlur 强制本项失焦校验（Form 未开时单项启用）；
	// FormValidateTriggerOnSubmit 强制本项仅提交/显式校验（Form 级 onBlur 下逐项
	// 反向退回本地默认；OnSubmit 是本地默认模型动词，不是上游 validateTrigger
	// 值，上游动词为 onChange/onBlur；本地不做 onChange 实时）。命名说明：Form 级
	// 开关函数 FormValidateTriggerOnBlur() 与枚举常量同名冲突，故 onBlur 常量缩短为
	// FormValidateTriggerBlur（用法 FormItemConfig{ValidateTrigger: FormValidateTriggerBlur}）。
	//
	// 只影响本次 Form 构建中「本项是否在字段行根真实失焦时评估」：仅当本项按上述
	// 规则处于失焦模式且参与校验（Rules 非空或 DependValidate 非 nil；两者皆无的项
	// 不建 ruleErrs，任何模式都不挂失焦校验、Value 也不因失焦读取）时才挂
	// OnFocusLeave；FormValidateTriggerOnSubmit 项不挂失焦回调，失焦不读 Value、
	// 不置错/清错，但提交/ValidateFields/ValidateField 仍立即校验并写回同一错误
	// 快照。挂载后的全部语义与 FormValidateTriggerOnBlur 的 onBlur 模式完全一致：
	// 初始/聚焦/键入/改值不校验；真实失焦按当前 Value() 先 Rules 后 DependValidate
	//（Rules 失败不读依赖/不调 DependValidate；Dependencies 按 items 顺序只读首项；
	// 自身依赖读本项两次），写 ruleErrs[index] 与错误快照；提交/显式校验按序号覆盖；
	// ResetFields 清错；外部 Invalid/InvalidSignal 优先级与 Help 让位不变；Popup
	// 浮层防护、重复 Label 按 index、Dynamic/主题/Show 重建归零与旧迟到回调不写
	// 新绑定、并发序号与锁外回调均沿用 R17 实现。只读本次 Form 构建的该项配置，
	// 不写全局/不影响其它 Form；与 FormRequiredMarkStyle 独立共存。
	//
	// 不新增值源；不做 onChange 实时校验、异步校验、initialValues、normalize、
	// 非字符串值或依赖变化自动重算，也不接受数组/组合 trigger。
	ValidateTrigger FormValidateTriggerKind
}

// FormRule 一条同步字符串校验规则。Form 提交/显式校验（以及 Form 级/本项
// Blur 模式的失焦校验）时按表单 items 顺序、每项按
// Rules 切片顺序评估，某项取第一条失败规则的文案作为唯一错误；所有参与
// 校验的项（Rules 非空或 DependValidate 非 nil）都会被评估（不因前一项失败
// 而短路），DependValidate 仅在 Rules 通过后调用。
//
// 单条规则内部按以下顺序检查，遇第一个失败即返回：
//  1. Required：仅当 value == "" 时失败。不会自动 trim，纯空白字符串视为
//     非空（对齐 async-validator 默认 whitespace=false 的上游行为；如需把
//     空白判为空，请用 Validator 或自行 trim 后再传 Value）。
//  2. Pattern 编译：Pattern 非空时按 Go regexp 编译；编译失败按本规则校验
//     失败处理（返回 Message 或本地化 FormPattern），绝不 panic。即使 value
//     为空，未设 Required 时非法 Pattern 也会失败（尽早暴露错误配置）。
//  3. MinLen / MaxLen：仅在 value 非空时检查，0（或负数）表示未设置；长度
//     按 rune 计数（utf8.RuneCountInString，中文/emoji 每个算一个字符）。
//  4. Pattern 匹配：合法 Pattern 仅对非空 value 检查；未设 Required 的空串
//     跳过长度检查与正则匹配（对齐 async-validator 可选规则跳过空值）。
//  5. Validator：非 nil 时总会调用（包括未设 Required 的空串），返回非空
//     字符串即作为错误消息；其返回值优先于 Message，原样展示，不再套用
//     默认文案。
//
// 第 1–4 步的内置规则失败时，文案优先级为：非空 FormRule.Message（只展开该
// 规则实际设置的变量：${label} 总可用，${min}/${max} 仅 MinLen>0 / MaxLen>0，
// ${pattern} 仅 Pattern 非空；未设置/未知变量原样保留；无 ${...} 的旧 Message
// 原样）→ 本次 Form FormValidateMessages 的对应非空白模板（required /
// string.min / string.max / pattern；仅空白视为未设置；模板只展开对应键可用
// 的变量集合，见 FormValidateMessages）→ 当前 Locale 的 FormRequired /
// FormPattern / FormMinLenFormat / FormMaxLenFormat（空字段回退 DefaultLocale；
// 沿用旧 fmt 行为，不做 ${...} 替换）。Validator 非空返回与 DependValidate
// 返回值原样，不套模板/不展开变量。零值 FormRule（各字段均为零）无约束，通过。
//
// 本阶段仅支持同步字符串规则；可编程控制器见 FormInstance（ValidateFields /
// Submit / GetFieldError / GetFieldsError / ResetFields / ValidateField）。
// 反馈/帮助第一包（FormItemConfig.Errors / Warnings / HasFeedback /
// LabelHelp / HelpIcon）与 label 视觉节点（LabelContent，仅替换可见内容，
// Label 仍为读屏名/字段键）都只是渲染层加法，不参与校验。跨字段同步依赖
// 校验由 FormItemConfig.Dependencies / DependValidate 提供（默认只在提交/显式
// 校验时读取当前 Value()，非实时；Form 级或本项 ValidateTrigger 处于失焦模式时
// 另在本项行根失焦时读取）；逐项触发由 FormItemConfig.ValidateTrigger
// （FormValidateTriggerKind：Inherit/Blur/OnSubmit）覆盖；异步校验、初始值
// （initialValues）、onChange 实时校验、validateFirst、normalize、非字符串类型、
// 帮助节点内容，以及 setFieldValue / setFieldsValue 等应用侧值写入接口均未实现。
// Required 只负责校验，label 前的必填星号仍由 FormItemConfig.Required 控制，
// 不会从 Rules 自动推导。
type FormRule struct {
	// Required 必填：仅 value == "" 失败（不 trim，纯空格算非空）。失败文案可被
	// FormValidateMessages 的 "required" 模板定制（Message → 模板 → Locale）。
	Required bool
	// Pattern Go regexp（RE2）语法；非空时编译并按此匹配，编译失败视为该
	// 规则失败（不 panic）。失败走 "pattern" 模板，${pattern} 为 Pattern 原串
	// （不加斜杠；仅 pattern 模板与 Pattern 非空时的 Message 可展开该变量）。
	Pattern string
	// MinLen / MaxLen 字符数上下限（按 rune 计；0 或负数表示未设置）。失败分别
	// 走 "string.min" / "string.max" 模板，${min}/${max} 为对应十进制 int（仅
	// 对应模板键可用；Message 中仅 MinLen>0 / MaxLen>0 时可用，未设置时原样保留）。
	MinLen int
	MaxLen int
	// Validator 自定义校验：接收原始 value（不 trim），返回非空字符串即错误
	// 消息（原样显示：不套 FormValidateMessages 模板、不展开变量、忽略 Message）；
	// 返回空串表示通过。nil 表示未设置。回调在不持有控制器内部锁时调用，可以
	// 同步重入 FormInstance 的方法（重入/并发语义见 FormInstance）；递归调用自身
	// 的终止由应用侧负责。
	Validator func(value string) string
	// Message 内置规则（Required / Pattern / MinLen / MaxLen）失败时的文案；
	// 非空时优先于 FormValidateMessages 模板与 Locale，只展开该规则实际设置的
	// 变量：${label} 总可用，${min}/${max} 仅 MinLen>0 / MaxLen>0，${pattern}
	// 仅 Pattern 非空；未设置/不适用/未知变量（如 ${foo}）原样保留，不替换成
	// 0/空串；不含 "${" 的旧 Message 原样。空串则用 FormValidateMessages 模板，
	// 再回退当前 Locale 默认文案。不影响 Validator 的返回值。
	Message string
}

// FormOption 定制表单容器。
type FormOption func(*formConfig)

type formConfig struct {
	header                string
	footer                func()
	footerSubmit          func(submit func())
	onSubmit              func()
	onFinishFailed        func()
	onValidateFailed      func(errors []string)
	vertical              bool
	instance              *FormInstance
	requiredMarkStyle     FormRequiredMarkKind
	validateTriggerOnBlur bool
	validateMessages      map[string]string
}

// FormHeader 表单头文案。
func FormHeader(text string) FormOption { return func(c *formConfig) { c.header = text } }

// FormFooter 底部区闭包（提交按钮等）。
//
// 旧式用法下，若 footer 内的 Button 没有自己的 ButtonOnClick，Form 会把
// FormOnSubmit 自动接到这个按钮的点击 / 键盘激活上；按钮自带 OnClick 的
// 常规按钮（如「重置」）不会触发提交。footer 内放多个按钮或需要把提交
// 接到自定义控件时，请改用 FormFooterSubmit 显式传入 submit。
func FormFooter(fn func()) FormOption { return func(c *formConfig) { c.footer = fn } }

// FormFooterSubmit 显式构建底部区并把 submit 回调交给闭包：提交按钮直接
// 用 ButtonOnClick(submit)（键盘 Enter 同样有效），重置按钮只绑定自己的
// 回调，互不干扰：
//
//	antmobile.Form(items,
//	    antmobile.FormFooterSubmit(func(submit func()) {
//	        antmobile.Button("重置", antmobile.ButtonOnClick(reset))
//	        antmobile.Button("提交", antmobile.ButtonColor(antmobile.ColorPrimary),
//	            antmobile.ButtonBlock(), antmobile.ButtonOnClick(submit))
//	    }),
//	    antmobile.FormOnSubmit(save))
//
// 同时设置 FormFooterSubmit 与 FormFooter 时以 FormFooterSubmit 为准。
func FormFooterSubmit(build func(submit func())) FormOption {
	return func(c *formConfig) { c.footerSubmit = build }
}

// FormOnSubmit 提交回调：由 FormFooterSubmit 显式传入的 submit 触发；旧式
// FormFooter 中无自身 OnClick 的提交按钮也会自动绑定（见 FormFooter）；
// FormInstance.Submit 走同一条提交路径。有参与校验项（Rules 非空或
// DependValidate 非 nil）的表单仅在全部规则通过时调用一次；既无 Rules 且
// DependValidate 为 nil 的旧表单仍直接调用，不受外部 Invalid / InvalidSignal
// 影响。FormInstance.ValidateFields / ValidateField 只校验、不清错也不调用
// 本回调。
func FormOnSubmit(fn func()) FormOption { return func(c *formConfig) { c.onSubmit = fn } }

// FormOnFinishFailed 规则校验失败回调：每次提交（按钮或 FormInstance.Submit）
// 时存在参与校验项（Rules 非空或 DependValidate 非 nil）且校验失败，调用一次
// （同一提交只调用一次），同时不调用 FormOnSubmit。调用时所有参与校验项已
// 完成评估并写回规则错误，界面经信号刷新显示错误。仅在没有任何参与校验项时
// 永不调用（旧无规则表单行为不变）；外部 Invalid / InvalidSignal 不拦截提交，
// 也不会触发本回调。FormInstance.ValidateFields / ValidateField 的显式校验
// 不调用本回调。
func FormOnFinishFailed(fn func()) FormOption {
	return func(c *formConfig) { c.onFinishFailed = fn }
}

// FormOnValidateFailed 可选的校验失败明细回调：参数按 items 顺序列出本次
// 提交每个失败项的首条错误文案（通过项不出现）。与 FormOnFinishFailed 在
// 同一次失败提交中各调用一次，先调用本回调再调用 FormOnFinishFailed。
// 无参与校验项的表单不调用。回调收到的切片为本次提交的独立副本。
// FormInstance.ValidateFields / ValidateField 的显式校验不调用本回调。
func FormOnValidateFailed(fn func(errors []string)) FormOption {
	return func(c *formConfig) { c.onValidateFailed = fn }
}

// FormVertical 垂直布局（label 在控件上方，15px + 4px 下边距；默认水平
// 布局 label 在左侧作 prefix，宽 6.8em）。
func FormVertical(b bool) FormOption { return func(c *formConfig) { c.vertical = b } }

// FormRequiredMarkKind 移动 Form 的必填标记视觉样式（对齐 antd-mobile Form
// 的 requiredMarkStyle）。只影响 label 位置的装饰标记；四态完全按
// FormItemConfig.Required 布尔值映射（它只控制标记显示，不参与校验，也不读
// Rules.Required）。默认零值为 FormRequiredMarkAsterisk，保持旧星号与旧像素。
type FormRequiredMarkKind int

const (
	// FormRequiredMarkAsterisk 默认零值：Required=true 时在 label 前显示红色
	// 星号（Danger 色、绝对定位 left -0.6em，与旧 formItemLabel 一致）；
	// Required=false 不显示。与未传 FormRequiredMarkStyle 的旧实现逐像素一致。
	FormRequiredMarkAsterisk FormRequiredMarkKind = iota
	// FormRequiredMarkTextRequired 仅在 Required=true 时，在 label 视觉内容后
	// 显示括注 "(必填)"（括号与 Locale 的 FormRequired，即 "("+文本+")"）；
	// Weak 色、与 label 同字号/行高、左间距 tok.Space(1)（默认 4px）。Required
	// 为 false 或 Rules.Required 不参与此项判定（只看 FormItemConfig.Required）。
	FormRequiredMarkTextRequired
	// FormRequiredMarkTextOptional 仅在 Required=false 时，在 label 视觉内容后
	// 显示括注 "(选填)"（括号与 Locale 的 FormOptional）；样式同 TextRequired。
	// Required=true 时不显示任何标记（对齐上游 text-optional 只给非必填）。
	FormRequiredMarkTextOptional
	// FormRequiredMarkNone 不显示任何必填标记（无星号、无文字）；Required 仍
	// 只作为字段属性保留，不参与校验。
	FormRequiredMarkNone
)

// normalizeFormRequiredMarkKind 把未知/非法 kind 归一为默认 Asterisk；合法值
// 原样返回。仅供本次 Form 构建的配置读取使用，不写全局状态。
func normalizeFormRequiredMarkKind(kind FormRequiredMarkKind) FormRequiredMarkKind {
	switch kind {
	case FormRequiredMarkAsterisk, FormRequiredMarkTextRequired,
		FormRequiredMarkTextOptional, FormRequiredMarkNone:
		return kind
	default:
		return FormRequiredMarkAsterisk
	}
}

// FormRequiredMarkStyle 设置本次 Form 构建的必填标记样式（对齐 antd-mobile
// Form 的 requiredMarkStyle；仅移动端）。默认零值 FormRequiredMarkAsterisk
// 保持旧红色星号与旧整图像素；TextRequired / TextOptional 在 label 视觉内容
// 后追加 Locale 括注（"(必填)"/"(选填)"，Weak 色、左间距 tok.Space(1)）；
// None 去掉标记。四态只看 FormItemConfig.Required：Required 只控制标记显示，
// 不参与 Rules/Dependencies/DependValidate 校验（规则必填仍用
// FormRule.Required）。
//
// 选项只影响本次 Form 构建，不写全局主题/Locale；多个 FormRequiredMarkStyle
// 选项最后调用者生效，nil 选项被跳过，未知/非法 kind 回落到
// FormRequiredMarkAsterisk。标记文本在 label 盒内 AccessHidden，不并入
// LabelledBy/读屏字段名；Help 按钮始终位于 label+标记之后（上游 label,
// requiredMark, help）。空 Label 且没有有效 LabelContent 时不单独渲染标记
// （与旧 asterisk 无 label 盒一致），LabelHelp 仍按旧空 Label 窄 prefix；空
// Label + 有效 LabelContent 时标记与自定义视觉共存。文字标记在 label 槽内可
// 折行：短 label 与标记同行；长 label / 窄窗 240、320 下先让 label 文本在槽内
// 折行，放不下时文字标记换到下一行（保留 4px 起始间距）且自身 Shrink(0) 保持
// 完整宽度；整盒 MaxWidth(Fill) 留在固定 label 槽/主列内，不改变控件列宽，
// 标记不裁切/不撑破/不与 Help 重叠，Help 仍在整体后 4px 并垂直居中。详见
// formItemLabelTextMarkVisual 注释。默认无标记变化不触 golden。
func FormRequiredMarkStyle(kind FormRequiredMarkKind) FormOption {
	return func(c *formConfig) {
		c.requiredMarkStyle = normalizeFormRequiredMarkKind(kind)
	}
}

// FormValidateTriggerKind 移动 Form 单项 ValidateTrigger 的取值（FormItemConfig.
// ValidateTrigger 的类型；对齐 antd-mobile FormItem 继承自 RcFieldProps 的
// validateTrigger 在本地同步字符串模型下的枚举子集）。移动 Form 是数据配置模型，
// 故沿用枚举字段而不引入 FormItemOption；只有 FormItemConfig.ValidateTrigger 读取
// 它，只影响本次 Form 构建的该项，不写全局/不影响其它 Form。未知数值归一为
// FormValidateTriggerInherit（按继承处理）。
//
// 命名说明：包级 Form 级开关函数 FormValidateTriggerOnBlur() 已占用该标识符，
// Go 同包不能同时声明同名常量，因此 onBlur 枚举值缩短为 FormValidateTriggerBlur
// （不是 FormValidateTriggerOnBlur）；FormValidateTriggerInherit 与
// FormValidateTriggerOnSubmit 名称无冲突。用法：
//
//	antmobile.FormItemConfig{Label: "姓名", ValidateTrigger: antmobile.FormValidateTriggerBlur, ...}
//	antmobile.FormItemConfig{Label: "备注", ValidateTrigger: antmobile.FormValidateTriggerOnSubmit, ...}
type FormValidateTriggerKind int

const (
	// FormValidateTriggerInherit 零值默认：继承本次 Form 构建的 Form 级
	// FormValidateTriggerOnBlur() 设置——Form 传了开关则本项失焦校验，否则仅提交/
	// 显式校验（旧默认）。未知/非法数值同样按 Inherit 处理。
	FormValidateTriggerInherit FormValidateTriggerKind = iota
	// FormValidateTriggerBlur 本项强制失焦校验（覆盖 Form 级设置）：即使 Form 未传
	// FormValidateTriggerOnBlur()，本项也在字段行根真实失焦时按当前 Value() 评估；
	// 只有参与校验（Rules 非空或 DependValidate 非 nil）的项才挂 OnFocusLeave；
	// 初始/聚焦/键入/改值不校验，失败不读依赖/不调 DependValidate。与包级函数
	// FormValidateTriggerOnBlur() 不同名（见 FormValidateTriggerKind 命名说明）。
	FormValidateTriggerBlur
	// FormValidateTriggerOnSubmit 本项强制仅提交/显式校验（覆盖 Form 级设置）：
	// 即使 Form 传了 FormValidateTriggerOnBlur()，本项也不挂失焦回调、不因失焦读
	// Value/置错/清错；提交、FormInstance.Submit、ValidateFields、ValidateField
	// 仍立即校验并写回同一错误快照。命名与语义：OnSubmit 是本地默认模型（仅提交/
	// 显式校验）的动词，不是上游 antd validateTrigger 的合法值——上游动词是
	// onChange/onBlur（antd-mobile FormItem 继承自 RcFieldProps），没有 onSubmit；
	// 本地不实现 onChange 实时（缺值源），这里用 OnSubmit 表示退回 submit-only，
	// 不等同于上游 validateTrigger="onChange"（不会因值变化实时校验）。
	FormValidateTriggerOnSubmit
)

// normalizeFormValidateTriggerKind 把未知/非法 kind 归一为
// FormValidateTriggerInherit（继承 Form 级）；三个合法值原样返回。仅供本次 Form
// 构建读取使用，不写全局状态。
func normalizeFormValidateTriggerKind(kind FormValidateTriggerKind) FormValidateTriggerKind {
	switch kind {
	case FormValidateTriggerInherit, FormValidateTriggerBlur, FormValidateTriggerOnSubmit:
		return kind
	default:
		return FormValidateTriggerInherit
	}
}

// formItemBlurMode 合并 Form 级默认与单项 ValidateTrigger，报告本项是否处于失焦
// 模式：Inherit（含未知归一）返回 formBlur；Blur 恒 true；OnSubmit 恒 false。
func formItemBlurMode(formBlur bool, kind FormValidateTriggerKind) bool {
	switch normalizeFormValidateTriggerKind(kind) {
	case FormValidateTriggerBlur:
		return true
	case FormValidateTriggerOnSubmit:
		return false
	default:
		return formBlur
	}
}

// FormValidateTriggerOnBlur 把本次 Form 构建的默认校验触发切换为失焦校验（对齐
// antd validateTrigger="onBlur" 的 Form 级开关；仅移动端本包）：未传（默认）时
// 完全保持旧行为——不挂 OnFocusLeave、不新增信号/绑定，提交、错误显示与像素均与
// 旧版一致；传一次即作为本次构建中所有未显式覆盖项（FormItemConfig.ValidateTrigger
// 为零值 FormValidateTriggerInherit 或未知数值）的默认失焦模式，只对参与校验项
// （Rules 非空或 DependValidate 非 nil）生效，只读本次 Form 构建配置，不写全局
// 主题/Locale/其它 Form。逐项可用 FormItemConfig.ValidateTrigger =
// FormValidateTriggerBlur 强制失焦（Form 未开时单项启用），或用
// FormValidateTriggerOnSubmit 强制仅提交/显式校验（Form 开时逐项反向退回）；
// 完整合并规则见 FormValidateTriggerKind / FormItemConfig.ValidateTrigger。不提供
// onChange 实时模式（缺值源）。
//
// onBlur 模式下：
//   - 初始构建不校验、不显示规则错误；字段聚焦、键入、选择等值变化只更新应用
//     值，不即时置错、也不清除已显示的错误。已显示的错误保留到本项下一次失焦
//     或显式校验/提交/ResetFields。
//     外部 Invalid / InvalidSignal 仍按旧优先级显示其 InvalidText（不属规则
//     错误，初始/失焦前后都按旧逻辑显示，失焦只写规则错误信号/快照）。
//   - 对处于失焦模式的项（Inherit 且 Form 开关打开，或逐项 FormValidateTriggerBlur）
//     且参与校验（ruleErrs 非 nil）的项：只有字段行根（formItem 返回的整行 Box，
//     含 label、控件、Extra/Arrow 与反馈区）的 ui.Element.OnFocusLeave，且焦点没有
//     落入打开的浮层（或 Form 本身在浮层内、焦点仍在另一字段行内）时，才对该行
//     下标项按当前 Value() 同步评估一次。FormValidateTriggerOnSubmit 强制项不挂
//     失焦回调：失焦不读 Value、不评估、不置错/清错，只由提交/显式校验触发。
//     评估复用既有 Rules 优先 → 依赖
//     DependValidate 语义（formItemValidationErrorStop；Rules 失败不读依赖、
//     不调 DependValidate，Dependencies 按 items 顺序只读首个匹配项 Value()）。
//     结果按绑定操作序号写回本项 ruleErrs[index] 与错误快照；界面规则错误、
//     子控件 Invalid/Description、Help 让位、FormInstance.GetField(s)Error 均
//     沿用旧路径。失焦验证不调用 OnSubmit / OnFinishFailed / OnValidateFailed。
//   - 焦点在行内移动（Input/TextArea 内、Selector/CheckList 选项间 Tab、label/
//     Extra、LabelHelp 按钮等）不触发；点击其它字段/按钮/空白、Tab 移出、窗口
//     失焦都会触发。Disabled 或从未获得焦点的行不会产生 OnFocusLeave。
//   - 弹层（探针结论）：移动 Popup（Popup 包裹 Picker/DatePicker/任意可聚焦内容，
//     以及内部用 Popup 的 CalendarPicker/Cascader/ActionSheet/Dialog/Modal）走
//     MyGo ui.Overlay + Modal 层，不是 anchor 挂接浮层；打开时焦点进入弹层会被
//     MyGo 报告为行根 OnFocusLeave。这里不用延时或时间窗口：在该回调里检查
//     ui.Context.FocusInOverlay() 且用 FocusWithin 确认焦点不在本 Form 的另一
//     字段行内；焦点落在打开的浮层且不在任一字段行内即视为尚未离开字段，本次
//     不校验（不读 Value、不分配序号、不改错误）；弹层取消/关闭后焦点归还到
//     行内触发元素，之后再真正移出字段才校验，弹层内改值也只改应用值。因此
//     Picker/自定义 Popup 字段可以挂失焦校验，打开与在弹层内操作不会过早置错；
//     行内 Selector/CheckList 不是弹层、焦点仅在行内选项间移动，也不会误触发。
//     边界与 Form 在浮层内：焦点落入打开的浮层且不在本 Form 任一字段行内时按
//     「尚未离开」处理，不校验；之后焦点回到本字段再移出、或显式校验/提交后
//     再失焦才校验（MyGo 公开 API 无法在 OnFocusLeave 中判断浮层锚点归属，这里
//     不猜测、不延时）。若 Form 本身构建在打开的 Popup/Dialog 等浮层内（此时
//     FocusInOverlay 恒真），焦点在本 Form 的字段行之间移动仍在另一字段行根内，
//     视为真实失焦并按行根 OnFocusLeave 校验本项；焦点进入字段打开的嵌套弹层
//     则不在任何字段行内，仍视为尚未离开而不校验。
//     真实边界（运行时探针）：只有焦点不经过任何字段行/主窗口非浮层目标、直接
//     进入浮层内容且最终不在字段行内时才跳过——例如 A 已聚焦时应用代码/快捷键
//     直接打开他字段的 Popup（open.Set(true)，无指针焦点中转），或焦点移到 Form
//     所在弹层内的可聚焦非字段目标（如 footer 非提交按钮、另一字段的弹层/菜单）。
//     此时原字段 A 的 OnFocusLeave 按「尚未离开」处理，不读 Value/不置错；待
//     Popup 关闭把焦点归还 A（A 下次真实移出）、或显式校验/提交/Reset 后才校验。
//     探针另确认正常交互不属于边界：点击/触屏 tap 普通可聚焦 Button 打开他字段
//     Popup、点击自绘不可聚焦 Box（OnClick 打开 Popup）或点击不可聚焦空白，MyGo
//     都会在焦点进入 Popup 前先移出/清空 A 的焦点（OnFocusLeave 时
//     FocusInOverlay()==false），A 正常失焦校验并显示错误。这是「FocusInOverlay
//   - 是否仍在其它字段行内」判断的可接受边界（不伪造层身份、不延时）。
//   - 提交（FormFooter 自动绑定、FormFooterSubmit 的 submit、
//     FormInstance.Submit）与 FormInstance.ValidateFields / ValidateField 仍
//     立即校验并写回结果，无视是否失焦过；它们与失焦验证共用绑定操作序号，
//     后开始者胜出：较晚的显式校验/提交覆盖较早失焦结果，较早失焦结果也不会
//     覆盖更晚开始的 ResetFields/显式校验。ResetFields 用新序号清空全部规则
//     错误后，本项下一次失焦或显式校验会重新显示。依赖字段值变化不自动重算
//     本项；只在本次失焦（Rules 通过后）或显式校验时重新读取依赖当前值。
//     Value 读取次数、Rules 失败跳过依赖/DependValidate 均保持既有契约。
//   - 重复 Label 的规则错误与快照始终按 items 下标存储：每个重复项的行根失焦
//     只写自己的 index，互不串台；Dependencies 仍按 items 顺序取首个匹配项。
//   - Dynamic 重建或主题切换重建整个 Form 时创建新的 ruleErrs 与绑定，规则
//     错误回到初始空、旧绑定关闭；旧行的迟到失焦回调不写新构建（本轮不保留
//     旧错误，整 Form 重建归零）。Form 卸载后旧 OnFocusLeave 回调同样因
//     closed/still 与序号检查不写旧绑定、不再调用剩余 Value/Validator/
//     DependValidate。Value/Validator/DependValidate 仍在锁外调用，可同步重入
//     FormInstance 方法；并发/重入序号语义与既有 FormInstance 一致；内部
//     错误快照与 ruleErrs 发布受既有互斥与串行发布保护，-race 安全。
//
// 本轮支持 Form 级默认 + 逐项 FormItemConfig.ValidateTrigger 枚举覆盖（Inherit/
// Blur/OnSubmit）；不提供 onChange 实时校验（缺值源）、数组/组合 trigger、异步
// 校验、initialValues、normalize、非字符串值或依赖自动重算。
func FormValidateTriggerOnBlur() FormOption {
	return func(c *formConfig) { c.validateTriggerOnBlur = true }
}

// FormValidateMessages 定制本次 Form 构建的规则校验文案模板（对应 antd /
// antd-mobile 的 Form validateMessages 在本地同步字符串规则模型下的受限子集；
// Form 级选项，只影响本次 Form 构建）。messages 是平铺点号键 map，仅支持 4 个键：
//   - "required"：FormRule.Required 对空值（value == ""，旧判定不 trim）失败时
//     使用。FormItemConfig.Required 仍只控 label 位置的必填标记，不参与校验、也
//     不会单独产生必填失败（保持既有校验语义；两者同时设置时由 FormRule.Required
//     的失败走本键）。首个失败规则的时机与 Rules 切片顺序完全沿用旧逻辑。
//   - "string.min"：FormRule.MinLen 不满足（按 rune 数；仅非空值检查，0/负数表示
//     未设置，旧语义不变）时使用。
//   - "string.max"：FormRule.MaxLen 不满足（同上）时使用。
//   - "pattern"：FormRule.Pattern 不匹配，或 Pattern 编译失败（编译失败按 pattern
//     失败处理的旧语义不变，即使 value 为空）时使用。
//
// 其它键一律忽略；"default" 不支持且被忽略——移动 Form 只有上述四种内置规则
// 失败及 Validator/DependValidate，没有桌面 Check 通用失败路径，故不提供桌面
// default→Check 的本地映射。也不支持 pattern.mismatch、types、enum、whitespace、
// date、number、array 等上游其它键/嵌套对象；不新增 Locale 字段，不改 FormRule /
// FormItemConfig 字段顺序、校验语义或旧默认文案。
//
// 变量（只做字面量变量替换，不再走 fmt/二次格式化，也不递归扫描替换结果；只
// 展开当前文案实际可用的变量，其余——包括已知但未设置/不适用于该模板键的变量
// ——一律原样保留，不替换成 0 或空串）：
//   - ${label}：FormItemConfig.Label 原字符串（非空白 Label 不 trim 原样替换；空
//     或纯空白 Label 归一为空串，不回退字段名/控件名、LabelContent 视觉内容、
//     控件 AriaLabel 或 LabelHelp 文案）。模板与 Message 都始终可用。
//   - 模板的可用变量集合严格按所用键（镜像桌面最终契约）：
//     required   仅 ${label}；
//     string.min 仅 ${label}、${min}；
//     string.max 仅 ${label}、${max}；
//     pattern    仅 ${label}、${pattern}。
//     不可用变量保持字面量：required 模板中的 ${min}/${max}/${pattern}、string.min
//     模板中的 ${max}/${pattern}、string.max 模板中的 ${min}/${pattern}、pattern
//     模板中的 ${min}/${max} 即使该规则设置了对应字段也不展开。
//   - FormRule.Message 的可用变量集合按该规则实际设置：${label} 总可用；${min}
//     仅 MinLen > 0；${max} 仅 MaxLen > 0；${pattern} 仅 Pattern 非空（Pattern 为
//     Go 正则源串，不加斜杠；桌面 RegExp 字符串化的 "/pattern/" 形态不适用，记
//     本地差异）。未设置（含 MinLen/MaxLen<=0、Pattern 空）时对应变量原样保留。
//   - 未知 ${foo} 原样保留（不学上游变成 undefined）；替换值不再被二次扫描。
//
// 单条内置规则失败（Required/string.min/string.max/pattern）的文案优先级：
//  1. 非空 FormRule.Message：原样优先（按原始 Message 是否非空判断，即使展开后
//     为空串也不回退模板/Locale），只展开该规则实际设置的变量（见上）；不含
//     "${" 的旧 Message 逐字节不变，未设置/未知变量原样保留；
//  2. 对应 FormValidateMessages 模板：仅当 strings.TrimSpace(模板) 非空才视为已
//     设置（空串/纯空白视为未设置并回退 Locale）；非空模板保留原首尾空白，不
//     trim，只展开该模板键可用集合中的变量（见上），其余原样保留；
//  3. 既有 Locale 文案：installedLocale / DefaultLocale 的 FormRequired /
//     FormPattern / FormMinLenFormat / FormMaxLenFormat，沿用旧 fmt 行为，不做
//     ${...} 变量替换。
//     触发时机与顺序不变：Required 仅 value == "" 失败（纯空白算非空）；MinLen/MaxLen
//     仅非空值检查；合法 Pattern 仅非空值匹配；Pattern 编译失败仍按失败处理。
//     FormRule.Validator 返回非空文案时原样作为错误（不套模板、不展开变量、忽略
//     Message）；DependValidate 返回值原样（不套模板/不展开）；两者与 Rules/模板的
//     既有优先级不变（Rules 失败时不读依赖/不调 DependValidate）。这是与上游「对
//     所有错误字符串做 replaceMessage」的本地边界。
//
// 应用与生命周期：传入后立即拷贝 map（外部之后修改原 map 不影响本次/已构建
// Form）；同一 Form 多次传本选项以最后一次为准（每次按当时 map 拷贝并覆盖前值）；
// nil 或空 map 清除模板（回退 Locale）；仅含未支持键的 map 等同未配置（不改旧
// 文案/像素）。配置只读本次 Form 构建，不写全局/不改 Locale/不影响其它 Form；
// 与 FormRequiredMarkStyle、FormValidateTriggerOnBlur、逐项
// FormItemConfig.ValidateTrigger（Inherit/Blur/OnSubmit）独立共存。
//
// 全路径同一结果：提交（旧式 FormFooter 自动绑定 / FormFooterSubmit 的 submit /
// FormInstance.Submit）、失焦模式（Form 级 onBlur 或逐项 Blur 的行根真实失焦；
// 逐项 OnSubmit 不挂失焦）、显式 FormInstance.ValidateField / ValidateFields 的返回
// 值与错误快照、失败回调 FormOnValidateFailed 明细 / FormOnFinishFailed、界面即时
// 规则错误/Invalid/Description 与 GetFieldError / GetFieldsError 均经同一评估读取
// 模板。模板在 Form 构建期随 items 交给本次绑定；Dynamic/主题/ui.Show 重建整 Form
// 时随新构建重新读取（整 Form 重建可换模板，错误归零、旧绑定关闭、迟到旧回调不
// 写新构建）；重复 Label 各按 items 下标的独立规则与自身 Label 字符串展开；Reset
// 后下一次失焦/显式校验按当前绑定模板重新生成；禁用/无规则/无 Value 的旧路径
// 不变（无 Rules 且 DependValidate nil 的项不校验；Rules/DependValidate 非空项仍
// 参与，Value nil 按 "" 处理）。
//
// 未传本选项（或 nil/空/全空白模板/仅未知键/旧 Message 无变量）时，节点、像素、
// 文案、Tab/Access 与旧实现逐字节一致；本选项不生成节点、不改 Invalid/布局或
// Locale。不做 onChange 实时校验、异步校验、initialValues、normalize、非字符串
// 值、依赖变化自动重算或数组/组合 trigger。
func FormValidateMessages(messages map[string]string) FormOption {
	return func(c *formConfig) {
		c.validateMessages = copyFormValidateMessages(messages)
	}
}

const (
	formValidateMessageRequired = "required"
	formValidateMessageMin      = "string.min"
	formValidateMessageMax      = "string.max"
	formValidateMessagePattern  = "pattern"
)

// copyFormValidateMessages 在 FormValidateMessages 应用时拷贝受支持的 4 个键
// （外部后续修改原 map 不影响本次构建；仅含未支持键/空 map → nil 等同未配置）。
func copyFormValidateMessages(messages map[string]string) map[string]string {
	if len(messages) == 0 {
		return nil
	}
	copied := make(map[string]string, len(messages))
	for _, key := range []string{formValidateMessageRequired, formValidateMessageMin, formValidateMessageMax, formValidateMessagePattern} {
		if v, ok := messages[key]; ok {
			copied[key] = v
		}
	}
	if len(copied) == 0 {
		return nil
	}
	return copied
}

// formValidateMessageTemplate 取已设置的有效模板：map 未配置/键不存在/纯空白
// 返回 false（回退 Locale）；非空模板原样返回（保留原首尾空白，不 trim）。
func formValidateMessageTemplate(messages map[string]string, key string) (string, bool) {
	if len(messages) == 0 {
		return "", false
	}
	tpl, ok := messages[key]
	if !ok || strings.TrimSpace(tpl) == "" {
		return "", false
	}
	return tpl, true
}

// formValidateMessageVars 是本次展开允许替换的变量集合（位掩码）。模板按所用
// 键的可用变量集合构造；FormRule.Message 按规则实际设置的变量构造。未加入集合
// 的已知变量与未知变量一样原样保留（不替换成 0/空串）。
type formValidateMessageVars uint8

const (
	formValidateMessageVarLabel formValidateMessageVars = 1 << iota
	formValidateMessageVarMin
	formValidateMessageVarMax
	formValidateMessageVarPattern
)

// formValidateMessageTemplateVars 返回模板键实际可用的变量集合：
// required 仅 ${label}；string.min 仅 ${label}/${min}；string.max 仅 ${label}/
// ${max}；pattern 仅 ${label}/${pattern}。同一规则即使设置了其它字段，也不在
// 该模板中展开其它变量（例如 required 模板里的 ${min} 保持字面量）。
func formValidateMessageTemplateVars(key string) formValidateMessageVars {
	switch key {
	case formValidateMessageRequired:
		return formValidateMessageVarLabel
	case formValidateMessageMin:
		return formValidateMessageVarLabel | formValidateMessageVarMin
	case formValidateMessageMax:
		return formValidateMessageVarLabel | formValidateMessageVarMax
	case formValidateMessagePattern:
		return formValidateMessageVarLabel | formValidateMessageVarPattern
	default:
		return formValidateMessageVarLabel
	}
}

// formValidateMessageRuleVars 返回 FormRule.Message 实际可展开的变量集合：
// ${label} 总可用；${min}/${max} 仅分别在规则 MinLen > 0 / MaxLen > 0 时可用；
// ${pattern} 仅在规则 Pattern 非空时可用（未设置/负数上限等不替换，原样保留）。
func formValidateMessageRuleVars(rule FormRule) formValidateMessageVars {
	vars := formValidateMessageVarLabel
	if rule.MinLen > 0 {
		vars |= formValidateMessageVarMin
	}
	if rule.MaxLen > 0 {
		vars |= formValidateMessageVarMax
	}
	if rule.Pattern != "" {
		vars |= formValidateMessageVarPattern
	}
	return vars
}

// expandFormValidateMessage 只对 vars 允许的变量做单趟字面量替换：${label} 取
// item.Label（非空白原样，空/纯空白归一空串）、${min}/${max} 为规则 MinLen/
// MaxLen 十进制、${pattern} 为 Pattern 原串（无斜杠）。允许集合之外的已知变量
// （如 required 模板中的 ${min}）与未知 ${foo} 一样原样保留；替换结果不二次
// 扫描。text 不含 "${" 或无可替换变量时快速原样返回（旧 Message 无变量时逐字
// 节不变）。
func expandFormValidateMessage(text, label string, rule FormRule, vars formValidateMessageVars) string {
	if !strings.Contains(text, "${") {
		return text
	}
	if strings.TrimSpace(label) == "" {
		label = ""
	}
	replacements := make([]string, 0, 8)
	if vars&formValidateMessageVarLabel != 0 {
		replacements = append(replacements, "${label}", label)
	}
	if vars&formValidateMessageVarMin != 0 {
		replacements = append(replacements, "${min}", strconv.Itoa(rule.MinLen))
	}
	if vars&formValidateMessageVarMax != 0 {
		replacements = append(replacements, "${max}", strconv.Itoa(rule.MaxLen))
	}
	if vars&formValidateMessageVarPattern != 0 {
		replacements = append(replacements, "${pattern}", rule.Pattern)
	}
	if len(replacements) == 0 {
		return text
	}
	return strings.NewReplacer(replacements...).Replace(text)
}

// FormInstance 是 Form 的可编程校验控制器，对齐 antd-mobile FormInstance 在
// 本地同步字符串校验范围内可表达的字段子集：ValidateFields、Submit、
// GetFieldError、GetFieldsError、ResetFields，以及本地扩展的 ValidateField
// （上游 validateFields 可按字段名校验；本地按 items 顺序的下标寻址）。
//
// 值仍由应用侧持有：每项当前值由 FormItemConfig.Value 闭包读取，本控制器不
// 提供 setFieldValue / setFieldsValue / getFieldsValue / initialValues 等
// 应用侧值写入或读取接口，也不做异步校验、onChange 实时校验、normalize 或非
// 字符串类型；失焦校验由 Form 级 FormValidateTriggerOnBlur() 与逐项
// FormItemConfig.ValidateTrigger（Inherit/Blur/OnSubmit）共同决定（默认关；
// 失焦只写本项规则错误快照，显式校验/提交/ResetFields 仍立即生效，见该选项）。
// FormValidateMessages 模板对所有提交/显式校验/失焦的规则错误文案（含本控制器
// 返回值与错误快照、失败回调明细）统一生效；Validator 非空返回与 DependValidate
// 返回值原样（不套模板/不展开）。
// 跨字段同步依赖校验由
// FormItemConfig.Dependencies / DependValidate 提供：默认只在提交/显式校验时
// 读取依赖项当前 Value()（DependValidate 非 nil 即视为含规则项），失焦模式下
// 另在行根失焦时读取，不做 onChange 实时校验或依赖变化自动重算。
//
// 零值 FormInstance 可直接使用（NewFormInstance 只是返回 &FormInstance{} 的
// 便捷构造）；内含互斥锁，开始使用后不要复制。
//
// 绑定与未绑定语义：
//   - 通过 FormController(inst) 把实例绑定到 Form：Form 构建时把本次构建
//     items 的规则错误信号、错误快照与提交/失败回调安装到实例。
//   - 绑定前所有方法安全：ValidateFields / ValidateField 返回 nil / ""，
//     Submit / ResetFields 无操作，GetFieldError 返回 ""，GetFieldsError 返回
//     nil。
//   - nil *FormInstance 的所有方法都是安全空操作（不 panic）；FormController(nil)
//     不产生绑定。
//   - 同一个 Form 多次传 FormController 时以最后一个选项为准（后传 nil 即解除
//     绑定，表单自身 footer 按钮仍按自身 Rules 校验）。
//   - 同一个实例绑定多个 Form 时后构建者生效：控制器方法只操作最近一次构建的
//     Form；更早构建的 Form 仍照常渲染，其自身 footer 按钮仍按自己的 items
//     校验并刷新自己的错误，只是不再是控制器目标。按同一实例重建 Form 同样
//     改绑到新构建。绑定状态在 Form 存活期间由实例强引用持有（不依赖弱引用），
//     不会因 GC 丢失。
//   - Form 所在作用域卸载（ui.Show 隐藏、ui.Dynamic 重建、窗口销毁等使本次构建
//     离开视图）时，构建时注册的 ui.OnCleanup 按绑定身份自动解绑：仅当实例当前
//     仍是该次构建时清空绑定；已被后构建 Form 覆盖的旧绑定清理不会清掉新绑定。
//     最新构建卸载后控制器变为未绑定，不回退到较早构建的 Form（较早且仍存活
//     Form 的 footer 仍独立工作）。解绑/清理后的绑定立即失效：控制器方法对
//     已失效绑定不写快照/信号、不调用其 Value / Validator / OnSubmit /
//     OnFinishFailed / OnValidateFailed；此时 ValidateFields / ValidateField
//     返回 nil / ""，Submit / ResetFields 无操作，GetFieldError / GetFieldsError
//     返回 "" / nil。重新显示或重建 Form 会构建新绑定并恢复控制器。
//
// 并发与重入：
//   - Value、Validator、OnSubmit、OnFinishFailed、OnValidateFailed 都在不持有
//     控制器内部互斥锁时调用；它们可以同步重入任意 FormInstance 方法
//     （ValidateFields / ValidateField / Submit / ResetFields / GetFieldError /
//     GetFieldsError），不会自死锁或 panic。回调内再次调用 Submit 是普通嵌套
//     调用，没有内部防抖/深度限制：无限递归由应用侧回调自行终止；有限层的
//     嵌套每次都会完整评估并按本调用结果触发回调。
//   - 每次校验、提交的校验阶段与 ResetFields 在开始时按绑定分配单调递增的
//     操作序号；评估在锁外完成后回到绑定提交时按项比较序号：仅当本次序号
//     比该项已提交的序号更新时才写入该项错误快照。较晚开始的操作（如
//     Validator / Value 内重入的 ResetFields、ValidateFields、ValidateField、
//     Submit）不会被较早开始但较晚结束的评估覆盖；ResetFields 以新序号清空
//     所有尚未被更新序号覆盖的项；ValidateField 只更新目标项，并发/重入写
//     其它字段互不覆盖，也不受其它字段写入影响。最终每项由「开始最晚且已
//     完成提交」的操作为准，与并发完成顺序无关。
//   - ValidateFields 返回的失败列表、ValidateField 返回的文案、Submit 选择
//     成功还是失败回调，都来自本次调用自己的评估结果（与既有行为一致）；即使
//     该次写入随后被更新序号的操作覆盖，也不改写本次返回值。绑定保持有效时，
//     每次 Submit 仍先调用 OnValidateFailed 再调用 OnFinishFailed（若设）各
//     至多一次，成功则只调用 OnSubmit 一次；其它并发/重入操作不丢也不重复这些
//     回调。若回调使绑定失效（卸载或控制器重绑到新 Form），后续旧绑定回调
//     不再调用。
//   - 评估或提交期间若当前绑定被卸载，或控制器被重绑定到新 Form，本次调用
//     立即中止：不再调用剩余 Value / Validator，不写失效绑定，不调用该绑定的
//     提交/失败回调；ValidateFields / ValidateField 返回 nil / ""，Submit 无
//     操作。Form 自身的 footer 提交闭包只受卸载影响，不受控制器重绑定影响
//     （旧 Form 仍存活时仍独立校验、刷新自己的错误并触发自己的回调）。
//   - 错误快照由绑定内 stateMu 保护，只在内存快照读写时短暂持有；规则错误
//     信号永远不持有控制器锁发布，且同一绑定同一时刻只有一个发布者，发布
//     期间若快照被并发/重入更新则继续发布到最新快照，因此 reactive 订阅者
//     在信号发布中重入控制器也不会自死锁；此时嵌套写入的快照立即可读，其
//     信号由当前发布者在订阅者返回后一并对齐到最新快照。与点击提交按钮的
//     闭包一致，校验与 Submit 在调用线程同步读取 Value、调用 Validator、发布
//     规则错误信号并触发回调；规则错误信号属于窗口线程，从其它协程调用并
//     需要刷新界面时，请按 MyGo 约定经该窗口的 Context.Post 投递到窗口线程。
type FormInstance struct {
	mu      sync.Mutex
	binding *formInstanceBinding
}

// NewFormInstance 返回一个尚未绑定的 FormInstance；零值同样可用。
func NewFormInstance() *FormInstance { return &FormInstance{} }

// FormController 把 inst 绑定为 Form 的校验控制器（语义见 FormInstance）。
// 控制器在 Form 构建时安装；同一 Form 多次传本选项时以最后一项为准，
// FormController(nil) 解除先前选项的绑定且不 panic。未传本选项或传 nil 时
// Form 行为与旧版完全一致。
func FormController(inst *FormInstance) FormOption {
	return func(c *formConfig) { c.instance = inst }
}

// formInstanceBinding 是 Form 某一次构建安装到 FormInstance 的状态。items /
// ruleErrs / 回调在构建期填好，此后只读；closed 标记本次构建所在 Form 作用域
// 已清理（在解绑前置位，使在途评估/提交能立即发现失效）。errors 是当前规则
// 错误快照（长度恒等于 items 数，无错为 ""）；lastSeq 记录每项最后一次被接受
// 的写入序号；nextSeq 分配操作序号；revision / publishing 协调规则错误信号
// 的串行发布。以上状态字段由 stateMu 保护，且 stateMu 只在内存快照读写时
// 短暂持有，绝不在调用用户 Value / Validator / 提交回调或设置规则错误信号时
// 持有。
type formInstanceBinding struct {
	items            []FormItemConfig
	ruleErrs         []*ui.Signal[string]
	hasRules         bool // 是否存在参与校验的项（Rules 非空或 DependValidate 非 nil）
	onSubmit         func()
	onFinishFailed   func()
	onValidateFailed func(errors []string)
	// validateMessages 是本次构建 FormValidateMessages 的私有拷贝（只读；nil 表示
	// 未配置/清除）。所有评估路径（提交/显式校验/失焦，含 FormInstance）共用。
	validateMessages map[string]string

	closed atomic.Bool

	stateMu    sync.RWMutex
	errors     []string
	lastSeq    []uint64
	nextSeq    uint64
	revision   uint64
	publishing bool
}

// bind 安装最新一次构建的绑定；后绑定覆盖先绑定（FormInstance godoc）。
func (inst *FormInstance) bind(b *formInstanceBinding) {
	if inst == nil || b == nil {
		return
	}
	inst.mu.Lock()
	inst.binding = b
	inst.mu.Unlock()
}

// unbind 在 Form 作用域清理时按绑定身份解绑：先关闭本次构建的绑定（让在途
// 评估/提交立即发现失效），再仅在实例当前绑定仍是它时置 nil——旧 Form 清理
// 不会误清后构建的新绑定。最新构建卸载后控制器变为未绑定，不回退旧 Form。
func (inst *FormInstance) unbind(b *formInstanceBinding) {
	if inst == nil || b == nil {
		return
	}
	b.closed.Store(true)
	inst.mu.Lock()
	if inst.binding == b {
		inst.binding = nil
	}
	inst.mu.Unlock()
}

// currentBinding 返回当前绑定的 Form 构建状态；未绑定返回 nil。
func (inst *FormInstance) currentBinding() *formInstanceBinding {
	if inst == nil {
		return nil
	}
	inst.mu.Lock()
	defer inst.mu.Unlock()
	return inst.binding
}

// usable 报告该绑定是否仍可用于一次操作。owner == nil 是 Form 自身 footer
// 提交路径，只受卸载影响；owner 非 nil 是控制器调用，控制器被重绑到别的
// Form 后旧绑定也不再可用。
func (b *formInstanceBinding) usable(owner *FormInstance) bool {
	if b == nil || b.closed.Load() {
		return false
	}
	if owner == nil {
		return true
	}
	return owner.currentBinding() == b
}

// allocSeq 分配本次操作序号（调用开始时）。序号只增不减，是重入/并发提交
// 时「较晚开始者胜出」的依据。
func (b *formInstanceBinding) allocSeq() uint64 {
	b.stateMu.Lock()
	b.nextSeq++
	seq := b.nextSeq
	b.stateMu.Unlock()
	return seq
}

// markChangedLocked 在已持有 stateMu 写锁、错误快照被接受后递增 revision，
// 并返回调用方是否应成为唯一信号发布者。已有发布者时由它循环发布到最新
// 快照，新提交者直接返回（不在锁内/发布中等待，避免重入自锁）。
func (b *formInstanceBinding) markChangedLocked() bool {
	b.revision++
	if b.publishing {
		return false
	}
	b.publishing = true
	return true
}

// stopPublishing 在发布因绑定失效中止时释放发布者标记。
func (b *formInstanceBinding) stopPublishing() {
	b.stateMu.Lock()
	b.publishing = false
	b.stateMu.Unlock()
}

// drainPublish 串行发布规则错误信号到最新快照：不持有 stateMu 调用 Signal.Set
// （订阅者的 reactive 回调可能同步执行并可重入控制器），发布前后用 revision
// 判断快照是否又被更新，直到信号与快照一致。绑定已清理时立即停止，不再写
// 旧信号。
func (b *formInstanceBinding) drainPublish() {
	for {
		if b.closed.Load() {
			b.stopPublishing()
			return
		}
		b.stateMu.RLock()
		rev := b.revision
		vals := append([]string(nil), b.errors...)
		b.stateMu.RUnlock()
		for i, sig := range b.ruleErrs {
			if sig == nil {
				continue
			}
			if b.closed.Load() {
				b.stopPublishing()
				return
			}
			sig.Set(vals[i])
		}
		b.stateMu.Lock()
		if b.revision == rev {
			b.publishing = false
			b.stateMu.Unlock()
			return
		}
		b.stateMu.Unlock()
	}
}

// commit 在绑定锁内提交一次快照写入并（若需要）发布信号。owner == nil 是
// Form 自身 footer 路径，只检查绑定未清理；owner 非 nil 是控制器路径，还要求
// 绑定仍是实例当前目标（锁序：inst.mu -> b.stateMu，不跨用户回调）。
// 写入闭包只能做内存快照写入，不得调用用户代码或设置信号。
func (b *formInstanceBinding) commit(owner *FormInstance, write func() []int) (updated []int, live bool) {
	var drain bool
	if owner != nil {
		owner.mu.Lock()
		if owner.binding != b || b.closed.Load() {
			owner.mu.Unlock()
			return nil, false
		}
		b.stateMu.Lock()
		updated = write()
		if len(updated) > 0 {
			drain = b.markChangedLocked()
		}
		b.stateMu.Unlock()
		owner.mu.Unlock()
	} else {
		if b.closed.Load() {
			return nil, false
		}
		b.stateMu.Lock()
		updated = write()
		if len(updated) > 0 {
			drain = b.markChangedLocked()
		}
		b.stateMu.Unlock()
	}
	if drain {
		b.drainPublish()
	}
	return updated, true
}

// commitAll 按操作序号提交全部项（msgs 长度 = items 数）。只有序号比该项
// lastSeq 更新的项才被接受；返回被接受的项下标与绑定是否仍有效。
func (b *formInstanceBinding) commitAll(owner *FormInstance, seq uint64, msgs []string) ([]int, bool) {
	return b.commit(owner, func() []int {
		var updated []int
		for i := range b.errors {
			if seq <= b.lastSeq[i] {
				continue
			}
			b.errors[i] = msgs[i]
			b.lastSeq[i] = seq
			updated = append(updated, i)
		}
		return updated
	})
}

// commitOne 只按操作序号提交一项（ValidateField）：不影响其它项，也不受
// 其它项更新序号影响。
func (b *formInstanceBinding) commitOne(owner *FormInstance, seq uint64, index int, msg string) ([]int, bool) {
	return b.commit(owner, func() []int {
		if seq <= b.lastSeq[index] {
			return nil
		}
		b.errors[index] = msg
		b.lastSeq[index] = seq
		return []int{index}
	})
}

// validateOnBlur 是失焦模式（Form 级 FormValidateTriggerOnBlur() 或逐项
// FormValidateTriggerBlur）下行根 OnFocusLeave 的失焦校验：index 为本次构建
// items 下标（重复 Label 各按 index，不按 Label 合并
// 或串台）。是否把焦点落入浮层视为尚未离开由调用方（Form 构建时的行根失焦
// 闭包，见 formBlurFocusInOtherRow）判断；本方法只做绑定有效性检查、分配操作
// 序号并在锁外按当前 Value() 用 formItemValidationErrorStop（传入本绑定
// validateMessages 与当前 item.Label，模板与提交/显式路径一致）评估本项，仅把结果
// 写回本项错误快照与 ruleErrs[index]（commitOne 按序号覆盖更早结果，不影响
// 其它项）。失焦验证不调用提交/失败回调。owner 为 nil 与 Form 自身 footer 提交
// 同路径：只受本次构建卸载影响，不因控制器重绑到别的 Form 而失效。绑定已清理
// 或评估中失效时立即中止：不写失效绑定、不再调用剩余用户回调。
func (b *formInstanceBinding) validateOnBlur(index int) {
	if b == nil || index < 0 || index >= len(b.items) || index >= len(b.ruleErrs) || b.ruleErrs[index] == nil {
		return
	}
	if !b.usable(nil) {
		return
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(nil) }
	if !still() {
		return
	}
	msg, ok := formItemValidationErrorStop(&b.items[index], b.items, b.validateMessages, still)
	if !ok {
		return
	}
	b.commitOne(nil, seq, index, msg)
}

// formBlurFocusInOtherRow 报告当前键盘焦点是否落在本次 Form 构建的另一字段
// 行根（rows 中除 index 外）内。用于区分「Form 本身位于打开的浮层（Popup/
// Dialog 等）内时焦点在本 Form 字段行之间移动」与「焦点进入字段打开的弹层」：
// 前者当前焦点仍在另一字段行子树内，属于真实失焦、应校验；后者焦点在弹层/浮层
// 内容中而不在任何字段行内，应视为尚未离开。只看 FocusWithin 的 parent 链（与
// OnFocusLeave 的 leadsTo 不同，不沿浮层 anchor 追溯），且仅在调用方已确认
// FocusInOverlay() 为真时按需调用；不在 reactive 跟踪上下文中（readFocus 不订阅）。
func formBlurFocusInOtherRow(rows []ui.Element, index int) bool {
	for i := range rows {
		if i == index || !rows[i].Valid() {
			continue
		}
		if rows[i].FocusWithin() {
			return true
		}
	}
	return false
}

// formItemValidationErrorStop 评估单个表单项并返回其唯一错误文案（"" 表示
// 通过）。优先级：先读本项 Value 一次并按 Rules 评估；Rules 失败立即返回其
// 首条文案，不读取依赖值且不调用 DependValidate；Rules 通过后若
// DependValidate 为 nil 则通过，否则按 items 顺序收集 Dependencies 中尚未
// 收集的 key 对应首个匹配项的当前 Value()（缺失 Label / Value nil → ""），
// 再以独立 deps map 调用 DependValidate(value, deps)。value 与本项 Rules 使用
// 同一次读取结果。所有依赖（含与本项同名的自身依赖）都统一按 items 顺序取
// 首个匹配项：本项若是该 Label 的首项，依赖扫描会再读一次本项 Value()；本项
// 若是同一 Label 的后续重复项，deps[Label] 取首项值而非本项 value，且不重读
// 本项。依赖扫描只读首项 Value()，不会递归校验首项或本项的 DependValidate。
// 规则内置失败文案经 formRulesErrorStopCtx 按 FormValidateMessages 模板 +
// item.Label 展开（Message → 模板 → Locale）；DependValidate 返回值原样（不套
// 模板/不展开）。still 非 nil 时在每次用户回调（Value、Validator、
// DependValidate）前后检查绑定是否仍有效；失效返回 ok=false，不再调用剩余回调。
func formItemValidationErrorStop(item *FormItemConfig, items []FormItemConfig, validateMessages map[string]string, still func() bool) (string, bool) {
	if still != nil && !still() {
		return "", false
	}
	value := ""
	if item.Value != nil {
		value = item.Value()
	}
	if still != nil && !still() {
		return "", false
	}
	msg, ruleOK := formRulesErrorStopCtx(item.Rules, value, &formValidateMessageContext{label: item.Label, messages: validateMessages}, still)
	if !ruleOK || (still != nil && !still()) {
		return "", false
	}
	if msg != "" {
		return msg, true
	}
	if item.DependValidate == nil {
		return "", true
	}
	deps := make(map[string]string, len(item.Dependencies))
	if len(item.Dependencies) > 0 {
		wanted := make(map[string]struct{}, len(item.Dependencies))
		for _, key := range item.Dependencies {
			deps[key] = ""
			wanted[key] = struct{}{}
		}
		// 按 items 顺序扫描：每个依赖 key 只收集首个 Label 匹配项（含与本项
		// 同名的自身依赖；本项若是后续重复项也取首项，不特殊优先本项）；
		// 找不到的 key 保持 ""。
		for j := range items {
			key := items[j].Label
			if _, ok := wanted[key]; !ok {
				continue
			}
			delete(wanted, key)
			if still != nil && !still() {
				return "", false
			}
			depValue := ""
			if items[j].Value != nil {
				depValue = items[j].Value()
			}
			if still != nil && !still() {
				return "", false
			}
			deps[key] = depValue
		}
	}
	if still != nil && !still() {
		return "", false
	}
	errText := item.DependValidate(value, deps)
	if still != nil && !still() {
		return "", false
	}
	return errText, true
}

// evaluate 在锁外按 items 顺序计算所有参与规则校验项的错误（不短路）：项含
// Rules 非空或 DependValidate 非 nil 时参与；两者皆无的项跳过且与旧版一样不
// 调用自身 Value（但可能被其它项的 Dependencies 读取）。每项先 Rules 后
// DependValidate，规则错误取首条失败文案；msgs 长度恒为 items 数，失败项对应
// 下标非空、通过项与无校验项为 ""；failed 只含失败项首条文案，按 items 顺序
// 排列。still 非 nil 时每次调用用户 Value / Validator / DependValidate 前后
// 检查绑定是否仍有效；失效立即返回 ok=false，不再调用剩余用户回调。
func (b *formInstanceBinding) evaluate(still func() bool) (msgs, failed []string, ok bool) {
	msgs = make([]string, len(b.items))
	for i := range b.items {
		if b.ruleErrs[i] == nil {
			continue
		}
		msg, okItem := formItemValidationErrorStop(&b.items[i], b.items, b.validateMessages, still)
		if !okItem {
			return nil, nil, false
		}
		msgs[i] = msg
		if msg != "" {
			failed = append(failed, msg)
		}
	}
	return msgs, failed, true
}

// submit 是表单提交按钮与 FormInstance.Submit 共用的完整提交路径：无参与
// 校验项（Rules 为空且 DependValidate nil）沿旧路径直接调用 FormOnSubmit；
// 有参与项时先校验全部项（Rules 优先，通过后 DependValidate），失败先调用
// FormOnValidateFailed（若设）再调用 FormOnFinishFailed（若设）各一次且不调
// FormOnSubmit，通过时清规则错误并调用 FormOnSubmit 一次。owner == nil 是
// Form 自身 footer 路径，owner 非 nil 是控制器 Submit 路径（见 usable）。
// 所有用户回调都在锁外调用；绑定失效后不再调用旧回调。
func (b *formInstanceBinding) submit(owner *FormInstance) {
	if !b.usable(owner) {
		return
	}
	if !b.hasRules {
		if b.usable(owner) && b.onSubmit != nil {
			b.onSubmit()
		}
		return
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(owner) }
	if !still() {
		return
	}
	msgs, failed, ok := b.evaluate(still)
	if !ok {
		return
	}
	if _, live := b.commitAll(owner, seq, msgs); !live {
		return
	}
	if len(failed) > 0 {
		if still() && b.onValidateFailed != nil {
			b.onValidateFailed(append([]string(nil), failed...))
		}
		if still() && b.onFinishFailed != nil {
			b.onFinishFailed()
		}
		return
	}
	if still() && b.onSubmit != nil {
		b.onSubmit()
	}
}

// ValidateFields 按 items 顺序校验所有参与校验的项（Rules 非空或
// DependValidate 非 nil）并写回规则错误：写回内部规则错误信号，界面据此刷新
// 错误文案与子控件 Invalid / Description；每项先 Rules 后 DependValidate，
// 依赖项当前 Value() 按 Dependencies 读取。两者皆无的项不调用自身 Value（但仍
// 可能被其它项的 Dependencies 读取）。返回按 items 顺序排列的失败项首条错误
// 文案；nil 表示通过（没有任何参与校验项的旧表单也返回 nil，且不调用自身
// Value）。本方法不调用 FormOnSubmit / FormOnFinishFailed /
// FormOnValidateFailed；需要统一失败回调请用 Submit。未绑定时返回 nil。
func (inst *FormInstance) ValidateFields() []string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() || !b.hasRules {
		return nil
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(inst) }
	if !still() {
		return nil
	}
	msgs, failed, ok := b.evaluate(still)
	if !ok {
		return nil
	}
	if _, live := b.commitAll(inst, seq, msgs); !live {
		return nil
	}
	if len(failed) == 0 {
		return nil
	}
	return failed
}

// Submit 走与点击表单提交按钮相同的完整提交路径：无参与校验项（Rules 为空且
// DependValidate nil）的表单直接调用 FormOnSubmit（不校验、不调失败回调、
// 不调用自身 Value）；有参与项时校验全部项（Rules 优先，通过后
// DependValidate）并按结果清错或写错，失败先调用 FormOnValidateFailed（若设）
// 再调用 FormOnFinishFailed（若设）各一次且不调用 FormOnSubmit，全部通过调用
// FormOnSubmit 一次。未绑定或 nil 实例为安全空操作。
func (inst *FormInstance) Submit() {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return
	}
	b.submit(inst)
}

// GetFieldError 返回第 index 项（items 顺序，0 起）当前保存的规则错误文案；
// 未提交 / 未校验前为空串，外部 Invalid / InvalidSignal 不计入（只返回规则
// 校验产生的错误，即使外部错误正在界面优先显示）。成功校验 / ResetFields
// 后清空；只改应用值未校验时保留旧错误。越界、未绑定或 nil 实例返回 ""。
func (inst *FormInstance) GetFieldError(index int) string {
	b := inst.currentBinding()
	if b == nil {
		return ""
	}
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	if index < 0 || index >= len(b.errors) {
		return ""
	}
	return b.errors[index]
}

// GetFieldsError 按 items 顺序返回每一项当前规则错误（长度 = items 数，无错
// 或未参与校验的项为 ""）。与 ValidateFields 的区别：ValidateFields 返回本次
// 校验仅失败项的文案（通过项不出现），本方法返回已保存的全部项错误快照。
// 返回独立副本，修改它不影响控制器状态。未绑定或 nil 实例返回 nil。
func (inst *FormInstance) GetFieldsError() []string {
	b := inst.currentBinding()
	if b == nil {
		return nil
	}
	b.stateMu.RLock()
	defer b.stateMu.RUnlock()
	return append([]string(nil), b.errors...)
}

// ResetFields 清空所有规则错误（错误快照与界面显示的规则错误），不重置应用
// 信号值、不修改外部 Invalid / InvalidSignal、不调用 OnSubmit / 失败回调；
// 外部 Invalid / InvalidSignal 仍按既有优先级显示其 InvalidText。下一次
// Submit / ValidateFields / ValidateField 重新读取 Value 计算。未绑定或 nil
// 实例为安全空操作。
func (inst *FormInstance) ResetFields() {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return
	}
	seq := b.allocSeq()
	b.commitAll(inst, seq, make([]string, len(b.items)))
}

// ValidateField 是本地扩展的单字段显式校验：只校验第 index 项（items 顺序，
// 0 起）并在其参与校验（Rules 非空或 DependValidate 非 nil）时写回该项规则
// 错误，不影响其它项的错误；该项 Dependencies 指向的依赖当前值会一并读取，
// 但不校验依赖项自身。返回该项首条失败文案，通过、无校验项、越界或未绑定
// 均返回 ""。不调用 FormOnSubmit / FormOnFinishFailed / FormOnValidateFailed。
func (inst *FormInstance) ValidateField(index int) string {
	b := inst.currentBinding()
	if b == nil || b.closed.Load() {
		return ""
	}
	if index < 0 || index >= len(b.items) || b.ruleErrs[index] == nil {
		return ""
	}
	seq := b.allocSeq()
	still := func() bool { return b.usable(inst) }
	if !still() {
		return ""
	}
	msg, ok := formItemValidationErrorStop(&b.items[index], b.items, b.validateMessages, still)
	if !ok {
		return ""
	}
	if _, live := b.commitOne(inst, seq, index, msg); !live {
		return ""
	}
	return msg
}

// formRuleError 评估单条规则：通过返回 ""，失败返回首条错误文案。顺序与
// 空值约定见 FormRule godoc。
func formRuleError(rule FormRule, value string) string {
	msg, _ := formRuleErrorStop(rule, value, nil)
	return msg
}

// formValidateMessageContext 把本次 Form 构建的文案模板与当前项 Label 送入规则
// 评估（只读；label/messages 均来自构建期快照）。指针为 nil 表示「无上下文」
// （旧兼容 wrapper，规则 Message 必须原文返回、不展开变量）；非 nil 表示有绑定
// 上下文（生产路径即使 label 为空、messages 为 nil 也传非 nil，此时 Message 的
// ${label} 展开为空串、规则实际设置的其它变量正常展开）。不能以零值/空 label
// 判断无上下文。
type formValidateMessageContext struct {
	label    string
	messages map[string]string
}

// formRuleBuiltinMessage 为一次内置规则失败（Required/MinLen/MaxLen/Pattern）
// 按优先级选文案：原始非空 FormRule.Message（mc==nil 时原文返回、不插值；
// mc!=nil 时只展开该规则实际设置的变量：label 总可用、MinLen>0/MaxLen>0/Pattern
// 非空时各自变量可用）→ 非空白模板（仅 mc!=nil；保留原首尾空白，只展开对应键
// 的可用变量集合：required 仅 label、min 为 label/min、max 为 label/max、
// pattern 为 label/pattern）→ localeText()（installedLocale/DefaultLocale 旧
// 文案，不做 ${...} 替换）。未设置/不适用于当前文案（Message 或模板键）的变量
// 一律原样保留（不替换成 0/空串）。localeText 只在回退时求值，保持旧路径不做
// 多余格式。
func formRuleBuiltinMessage(rule FormRule, key string, mc *formValidateMessageContext, localeText func() string) string {
	if rule.Message != "" {
		if mc == nil {
			return rule.Message
		}
		return expandFormValidateMessage(rule.Message, mc.label, rule, formValidateMessageRuleVars(rule))
	}
	if mc != nil {
		if tpl, ok := formValidateMessageTemplate(mc.messages, key); ok {
			return expandFormValidateMessage(tpl, mc.label, rule, formValidateMessageTemplateVars(key))
		}
	}
	return localeText()
}

// formRuleErrorStop 是 formRuleError 的可中止版本（无模板上下文，保留旧签名供
// 既有调用/测试；等价于 formRuleErrorStopCtx 传 nil 上下文：rule.Message 原文
// 返回、不展开变量，无 Message 时照旧回退 Locale）。
func formRuleErrorStop(rule FormRule, value string, still func() bool) (msg string, ok bool) {
	return formRuleErrorStopCtx(rule, value, nil, still)
}

// formRuleErrorStopCtx 是 formRuleErrorStop 的带模板上下文版本：still 非 nil 时
// 在调用用户 Validator 前检查绑定是否仍有效，失效返回 ok=false（不再调用该
// Validator）。内置规则不调用用户代码，不检查。内置 Required/MinLen/MaxLen/
// Pattern 失败文案按 Message → 模板 → Locale 经同一条 formRuleBuiltinMessage
// 路径；Validator 非空返回原样（不套模板/不展开/忽略 Message）。mc==nil 是旧
// wrapper/兼容路径：Message 原文返回、模板不生效、回退旧 Locale；mc!=nil 是带
// 绑定上下文的路径，即使 label 为空也按可用变量集合展开（有上下文但 label 为空
// 不等同于无上下文）。未传模板且旧 Message 不含 "${" 时两条路径逐字节一致。
func formRuleErrorStopCtx(rule FormRule, value string, mc *formValidateMessageContext, still func() bool) (msg string, ok bool) {
	l, def := installedLocale(), DefaultLocale()
	if rule.Required && value == "" {
		return formRuleBuiltinMessage(rule, formValidateMessageRequired, mc, func() string {
			return locOr(l.FormRequired, def.FormRequired)
		}), true
	}
	var re *regexp.Regexp
	if rule.Pattern != "" {
		compiled, err := regexp.Compile(rule.Pattern)
		if err != nil {
			// 编译失败按校验失败处理（即使 value 为空），不 panic；文案仍走
			// Message → pattern 模板 → Locale.FormPattern。
			return formRuleBuiltinMessage(rule, formValidateMessagePattern, mc, func() string {
				return locOr(l.FormPattern, def.FormPattern)
			}), true
		}
		re = compiled
	}
	if value != "" {
		runes := utf8.RuneCountInString(value)
		if rule.MinLen > 0 && runes < rule.MinLen {
			return formRuleBuiltinMessage(rule, formValidateMessageMin, mc, func() string {
				return fmt.Sprintf(locOr(l.FormMinLenFormat, def.FormMinLenFormat), rule.MinLen)
			}), true
		}
		if rule.MaxLen > 0 && runes > rule.MaxLen {
			return formRuleBuiltinMessage(rule, formValidateMessageMax, mc, func() string {
				return fmt.Sprintf(locOr(l.FormMaxLenFormat, def.FormMaxLenFormat), rule.MaxLen)
			}), true
		}
		if re != nil && !re.MatchString(value) {
			return formRuleBuiltinMessage(rule, formValidateMessagePattern, mc, func() string {
				return locOr(l.FormPattern, def.FormPattern)
			}), true
		}
	}
	if rule.Validator != nil {
		if still != nil && !still() {
			return "", false
		}
		if errText := rule.Validator(value); errText != "" {
			return errText, true // Validator 非空返回原样：不套模板/不展开/忽略 Message
		}
	}
	return "", true
}

// formRulesError 按 Rules 切片顺序取第一条失败规则的文案；全通过返回 ""。
func formRulesError(rules []FormRule, value string) string {
	msg, _ := formRulesErrorStop(rules, value, nil)
	return msg
}

// formRulesErrorStop 是 formRulesError 的可中止版本（无模板上下文，保留旧签名
// 供既有调用/测试；等价于 formRulesErrorStopCtx 传 nil 上下文：rule.Message 原文
// 返回、不展开变量，无 Message 时照旧回退 Locale）。
func formRulesErrorStop(rules []FormRule, value string, still func() bool) (string, bool) {
	return formRulesErrorStopCtx(rules, value, nil, still)
}

// formRulesErrorStopCtx 是 formRulesErrorStop 的带模板上下文版本：在调用用户
// Validator 前逐条检查 still，失效时返回 ok=false 并停止评估剩余规则（不调用
// 它们）。逐条经 formRuleErrorStopCtx，模板/Message/Validator 语义同该函数。
// mc==nil 保留旧原文 Message/Locale 路径；mc!=nil 即使 label 为空也按可用集合
// 展开。
func formRulesErrorStopCtx(rules []FormRule, value string, mc *formValidateMessageContext, still func() bool) (string, bool) {
	for _, rule := range rules {
		msg, ok := formRuleErrorStopCtx(rule, value, mc, still)
		if !ok {
			return "", false
		}
		if msg != "" {
			return msg, true
		}
	}
	return "", true
}

// Form 表单容器（项切片驱动；提交按钮由 FormFooter 提供）：
//
//	antmobile.Form([]antmobile.FormItemConfig{
//	    {Label: "姓名", Required: true, Child: func() { antmobile.Input(name) }},
//	}, antmobile.FormFooter(func() { antmobile.Button("提交", ...) }))
//
// 参与校验的表单项（Rules 非空或 DependValidate 非 nil）在提交（FormFooter
// 自动绑定按钮 / FormFooterSubmit 的 submit / 绑定了 FormController 时的
// FormInstance.Submit）时同步校验：按 items 顺序评估所有参与项（不短路），
// 每项先 Rules 后 DependValidate 取唯一失败文案；DependValidate 按
// Dependencies 读取被依赖项当前 Value() 并以独立 map 传入（见
// FormItemConfig.DependValidate）。失败时写回该项内部错误信号、调用
// FormOnFinishFailed（以及可选的 FormOnValidateFailed）一次，不调用
// FormOnSubmit；全部通过时清空规则错误并调用 FormOnSubmit 一次。既无 Rules
// 且 DependValidate 为 nil 的表单完全保留旧行为（直接提交，不调用失败回调）；
// 外部 Invalid / InvalidSignal 只影响显示文案优先级与子控件
// Invalid/Description，不拦截提交，也不会被规则校验写入。
//
// 传入 FormController(inst) 时本次构建绑定为 inst 的当前目标：
// FormInstance.ValidateFields / ValidateField 只校验并写回规则错误（不调用
// 提交/失败回调），ResetFields 清空规则错误，GetFieldError / GetFieldsError
// 读取当前规则错误；同一实例后构建者生效（见 FormInstance）。Form 所在作用域
// 清理（隐藏/重建/窗口销毁）时按绑定身份自动从实例解绑；同一表单 footer 的
// 提交闭包始终持有本次构建的绑定，不因控制器被重绑而失效。
//
// FormRequiredMarkStyle 控制本次构建 label 位置的必填标记样式（默认星号；
// text-required/text-optional/none）；只按 FormItemConfig.Required 决定标记
// 显示，不改 Rules/Dependencies/DependValidate 校验、提交、错误快照或控件列。
// 未知 kind 回落星号；只读本次 Form 配置，不写全局。
//
// FormValidateTriggerOnBlur 把本次构建的默认校验触发改为失焦校验（默认不传完全
// 保持旧行为：不挂 OnFocusLeave、不新增信号，仅提交/显式校验）；逐项可用
// FormItemConfig.ValidateTrigger 覆盖（零值 Inherit/未知值继承本开关；Blur 强制
// 本项失焦；OnSubmit 强制本项仅提交/显式校验，即使本开关打开也不挂失焦回调）。
// 失焦项：初始不校验、聚焦/改值不即时置错或清错；仅在字段行根真实失焦（焦点未
// 进入打开的浮层；Form 本身在浮层内时焦点仍在另一字段行内也算真实失焦）时按当前
// Value() 评估本项并写回规则错误/快照，弹层字段在弹层关闭回到行内后再移出才校验；
// 提交/ValidateFields/ValidateField 仍立即校验并按既有序号覆盖失焦结果，ResetFields
// 清错后再失焦/显式校验才恢复显示；Dynamic/主题重建归零、卸载后旧回调不写旧
// 绑定。完整契约、逐项矩阵与边界见 FormValidateTriggerOnBlur /
// FormValidateTriggerKind / FormItemConfig.ValidateTrigger。
//
// FormValidateMessages 用平铺点号模板定制本次构建的规则校验文案（仅
// "required"/"string.min"/"string.max"/"pattern" 4 键；模板按所用键、Message 按
// 规则实际设置分别支持 ${label}/${min}/${max}/${pattern} 的子集（未设置/不适用
// 变量原样保留）；"default" 与其它键忽略；Message → 模板 → Locale，
// Validator/DependValidate 原样）。模板在构建期拷贝并随绑定交给提交/失败回调/
// 失焦/显式校验/GetFieldError(s) 等全部路径；Dynamic/主题/整 Form 重建随新构建
// 重读；默认不传/空模板/旧无变量 Message 时像素/文案/节点/Access 与旧实现一致。
// 完整键/变量/优先级与本地差异见 FormValidateMessages。
func Form(items []FormItemConfig, opts ...FormOption) ui.Element {
	cfg := formConfig{}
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
	font15 := tok.FontSize7
	requiredMark := normalizeFormRequiredMarkKind(cfg.requiredMarkStyle)

	// 仅给参与校验的项（Rules 非空或 DependValidate 非 nil）创建内部规则错误
	// 信号；两者皆无的旧路径不创建额外信号，渲染与提交均与旧实现一致。
	ruleErrs := make([]*ui.Signal[string], len(items))
	hasRules := false
	for i := range items {
		if len(items[i].Rules) > 0 || items[i].DependValidate != nil {
			ruleErrs[i] = ui.NewSignal("")
			hasRules = true
		}
	}
	// 本次构建的规则状态与提交路径集中到绑定：footer 按钮、显式 submit 与
	// FormInstance.Submit 走同一条路径；无 controller 时绑定不会被外部持有。
	b := &formInstanceBinding{
		items:            items,
		ruleErrs:         ruleErrs,
		hasRules:         hasRules,
		onSubmit:         cfg.onSubmit,
		onFinishFailed:   cfg.onFinishFailed,
		onValidateFailed: cfg.onValidateFailed,
		validateMessages: cfg.validateMessages,
		errors:           make([]string, len(items)),
		lastSeq:          make([]uint64, len(items)),
	}
	if cfg.instance != nil {
		// 只安装引用，不改写/清空实例上的任何东西：后构建者覆盖先前的绑定，
		// 旧 Form 自己的 footer 提交闭包仍持有自己的 b 并正常工作。
		inst := cfg.instance
		inst.bind(b)
		// Form 作用域清理时按绑定身份解绑（ui.Show 隐藏 / ui.Dynamic 重建 /
		// 窗口销毁都会 Dispose 本次构建所在 owner 并运行此回调）。unbind 仅在
		// inst.binding 仍是 b 时置 nil，旧 Form 清理不会误清后绑定的新 Form。
		ui.OnCleanup(func() { inst.unbind(b) })
	}
	submit := func() { b.submit(nil) }

	root := ui.Column().Style(s.AlignSelf(s.Stretch), s.Background(tok.Background))
	root.Children(func() {
		if cfg.header != "" {
			ui.Text(cfg.header).Style(
				s.TextColor(tok.Weak),
				s.FontSize(font15),
				s.Padding(dip8, dip12, dip8, dip16),
				s.AlignSelf(s.Stretch),
			)
		}
		if len(items) > 0 {
			// List body：仅上下 1px 边、背景 Background、裁切圆角/内线。
			body := ui.Column().Style(
				s.AlignSelf(s.Stretch),
				s.Background(tok.Background),
				s.BorderWidth(1, 0, 1, 0),
				s.BorderColor(tok.Border),
				s.Overflow(s.Clip),
			)
			body.Children(func() {
				rows := make([]ui.Element, len(items))
				for i := range items {
					rows[i] = formItem(&items[i], tok, cfg.vertical, i > 0, ruleErrs[i], requiredMark)
				}
				// 逐项合并 Form 级默认与 FormItemConfig.ValidateTrigger：只有处于
				// 失焦模式且参与校验（ruleErrs 非 nil）的项才挂行根 OnFocusLeave；
				// FormValidateTriggerOnSubmit 项与无规则项不挂（保持旧 submit-only
				// 路径，失焦不读 Value/不置错/不清错）。
				for i := range rows {
					if ruleErrs[i] == nil || !rows[i].Valid() {
						continue
					}
					if !formItemBlurMode(cfg.validateTriggerOnBlur, items[i].ValidateTrigger) {
						continue
					}
					// index 捕获本次循环下标，重复 Label 各写自己的 ruleErrs[index]。
					idx := i
					rows[i].OnFocusLeave(func() {
						// 焦点落入打开的浮层（MyGo Modal 浮层不是 anchor 挂接，
						// 打开字段弹层会过早触发行根 OnFocusLeave）时，先看焦点
						// 是否其实落在本 Form 的另一字段行内（Form 本身在弹层
						// 里切换字段 → 真实失焦）；否则视为尚未离开字段，不校验。
						if c.FocusInOverlay() && !formBlurFocusInOtherRow(rows, idx) {
							return
						}
						b.validateOnBlur(idx)
					})
				}
			})
		}
		if cfg.footer != nil || cfg.footerSubmit != nil {
			footer := ui.Column().Style(
				s.Padding(dip20, dip12),
				s.AlignSelf(s.Stretch),
			)
			footer.Children(func() {
				if cfg.footerSubmit != nil {
					cfg.footerSubmit(submit)
					return
				}
				// 旧式 FormFooter：无自身 OnClick 的 Button 在构建期自动继承
				// 提交回调（Button 优先读取该作用域；多个按钮互不影响，键盘
				// 激活也走 Button 的 OnClick，不再用 footer 级指针监听——那会
				// 把重置按钮和空白区点击也算成提交）。
				// 只有 onSubmit 的旧路径条件不变；有参与校验项（Rules 或
				// DependValidate）时即使没有 onSubmit（仅设置了失败回调）也要
				// 能经由按钮触发校验。
				if cfg.onSubmit != nil || hasRules {
					pushFormSubmitScope(c, submit)
					defer popFormSubmitScope(c)
				}
				cfg.footer()
			})
		}
	})
	return root
}

// formSubmitScopes 记录当前正在构建的旧式 Form footer 的提交回调。以
// *ui.Context 分桶（一个窗口一个上下文），构建期同步 push/pop；Button 只在
// 自己的 ButtonOnClick 未设置时继承，避免干扰 footer 内的重置 / 取消按钮。
var formSubmitScopes = struct {
	sync.Mutex
	byContext map[*ui.Context][]func()
}{byContext: map[*ui.Context][]func(){}}

func pushFormSubmitScope(c *ui.Context, submit func()) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	formSubmitScopes.byContext[c] = append(formSubmitScopes.byContext[c], submit)
}

func popFormSubmitScope(c *ui.Context) {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) <= 1 {
		delete(formSubmitScopes.byContext, c)
		return
	}
	formSubmitScopes.byContext[c] = stack[:len(stack)-1]
}

func activeFormSubmit(c *ui.Context) func() {
	formSubmitScopes.Lock()
	defer formSubmitScopes.Unlock()
	stack := formSubmitScopes.byContext[c]
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

// formItemScope 是构建 FormItem.Child 时传递给子输入控件的无障碍上下文：
// 未显式给 AriaLabel 的字段继承可见 Label，帮助/错误文案作为 Description；
// invalid 可与 InvalidSignal 绑定，动态刷新输入框状态。
type formItemScope struct {
	label        string
	labelElement ui.Element
	description  func() string
	invalid      func() bool
}

// formItemScopeState 是随局部主题指针继承的构建上下文（与 ant 的 buildScope
// 同思路）：base 返回未淡化的基准主题，markers 把作用域身份挂在基准主题的
// 逐字段拷贝上；item 为 nil 表示只是 Sub 的主题继承锚点。
//
// marker 保留 InactiveAccent，非活动窗口由 MyGo 绘制期淡化（构建期 t.Accent
// 仍是激活色，不会烘焙灰）；销毁/换主题时把 marker 还进按窗口的复用池，
// 下一轮同内容重建复用同一指针，避免 engine.dims 的淡化缓存随动态表单增长。
type formItemScopeState struct {
	item    *formItemScope
	ctx     *ui.Context
	base    func() *ui.Theme
	markers map[*ui.Theme]*ui.Theme
	// local 表示 base 固定为 antmobile.Sub 的局部主题；顶层 FormItem 跟随
	// 窗口主题（base 经 ctx.Theme() 动态读取），裸 ui.Themed 不支持。
	local bool
	// tok 是 marker 继承的 MobileToken；tokenOf 经 formItemScopes 取回，
	// 不再把临时 marker 指针记进弱键 tokenOfTh 表。
	tok *MobileToken
}

type formScopeMarkerPool struct {
	mu        sync.Mutex
	buckets   []*formScopeMarkerBucket
	live      int
	peak      int
	freeCount int
}

// formScopeMarkerPool 与 ant.markerPool 同策略：按可见主题内容分桶；窗口
// 激活时空闲 bucket 上限 2×peak，非活动窗口保留全部主题桶（MyGo engine.dims
// 按 marker 指针缓存淡化副本，淘汰后主题再轮转只会制造新的缓存条目）。
type formScopeMarkerBucket struct {
	theme ui.Theme
	free  []*ui.Theme
}

func markerThemesEqual(a, b *ui.Theme) bool {
	if a == nil || b == nil {
		return a == b
	}
	if *a == *b {
		return true
	}
	va, vb := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	typ := va.Type()
	for i := 0; i < typ.NumField(); i++ {
		if typ.Field(i).PkgPath != "" {
			continue
		}
		x, y := va.Field(i), vb.Field(i)
		if !x.CanInterface() || !y.CanInterface() || x.Interface() != y.Interface() {
			return false
		}
	}
	return true
}

// formScopeMarkerPools 用弱引用窗口 Context 作 key：池里只有 marker 主题，
// 不能强引用窗口/engine 导致多窗口反复创建后 Context 无法回收。
var formScopeMarkerPools sync.Map // map[weak.Pointer[ui.Context]]*formScopeMarkerPool

func formScopeMarkerPoolOf(c *ui.Context) *formScopeMarkerPool {
	key := weak.Make(c)
	if v, ok := formScopeMarkerPools.Load(key); ok {
		return v.(*formScopeMarkerPool)
	}
	p := &formScopeMarkerPool{}
	if v, loaded := formScopeMarkerPools.LoadOrStore(key, p); loaded {
		return v.(*formScopeMarkerPool)
	}
	// 顺带清掉已关闭窗口的死弱键项。
	formScopeMarkerPools.Range(func(k, val any) bool {
		if k.(weak.Pointer[ui.Context]).Value() == nil {
			formScopeMarkerPools.Delete(k)
		}
		return true
	})
	return p
}

func (p *formScopeMarkerPool) bucketIndexLocked(theme *ui.Theme) int {
	for i, b := range p.buckets {
		if markerThemesEqual(&b.theme, theme) {
			return i
		}
	}
	return -1
}

func (p *formScopeMarkerPool) removeBucketLocked(i int) {
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = nil
	p.buckets = p.buckets[:len(p.buckets)-1]
}

func (p *formScopeMarkerPool) moveBucketToEndLocked(i int) {
	if i < 0 || i == len(p.buckets)-1 {
		return
	}
	b := p.buckets[i]
	copy(p.buckets[i:], p.buckets[i+1:])
	p.buckets[len(p.buckets)-1] = b
}

func (p *formScopeMarkerPool) take(base *ui.Theme) *ui.Theme {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.live++
	if p.live > p.peak {
		p.peak = p.live
	}
	i := p.bucketIndexLocked(base)
	if i < 0 {
		return nil
	}
	b := p.buckets[i]
	if len(b.free) == 0 {
		p.moveBucketToEndLocked(i)
		return nil
	}
	m := b.free[len(b.free)-1]
	b.free[len(b.free)-1] = nil
	b.free = b.free[:len(b.free)-1]
	p.freeCount--
	if len(b.free) == 0 {
		p.removeBucketLocked(i)
	} else {
		p.moveBucketToEndLocked(i)
	}
	return m
}

func (p *formScopeMarkerPool) put(m *ui.Theme, active bool) {
	if m == nil {
		return
	}
	p.mu.Lock()
	i := p.bucketIndexLocked(m)
	if i < 0 {
		p.buckets = append(p.buckets, &formScopeMarkerBucket{theme: *m})
		i = len(p.buckets) - 1
	} else {
		p.moveBucketToEndLocked(i)
		i = len(p.buckets) - 1
	}
	p.buckets[i].free = append(p.buckets[i].free, m)
	p.freeCount++
	if p.live > 0 {
		p.live--
	}
	// 窗口激活时 engine.dims 已清空，可把空闲 bucket 淘汰到 2×peak；非活动
	// 窗口里每个可见主题的 marker 指针都进了 engine.dims，淘汰后主题再轮转
	// 回来又会分配新指针并再增一条缓存，因此非活动期间保留全部主题桶（按
	// 可见主题数增长，与 MyGo 缓存同阶；同一组主题重复轮转不再增长）。
	if active {
		for p.freeCount > 2*p.peak && len(p.buckets) > 0 {
			b := p.buckets[0]
			m := b.free[len(b.free)-1]
			b.free[len(b.free)-1] = nil
			b.free = b.free[:len(b.free)-1]
			p.freeCount--
			if len(b.free) == 0 {
				p.removeBucketLocked(0)
			}
			_ = m
		}
	}
	p.mu.Unlock()
}

var formItemScopes sync.Map // map[*ui.Theme]*formItemScopeState

func formItemScopeForTheme(th *ui.Theme) *formItemScopeState {
	if th == nil {
		return nil
	}
	v, ok := formItemScopes.Load(th)
	if !ok {
		return nil
	}
	return v.(*formItemScopeState)
}

func activeFormItemScope(c *ui.Context) (formItemScope, bool) {
	st := formItemScopeForTheme(themeOf(c))
	if st == nil || st.item == nil {
		return formItemScope{}, false
	}
	return *st.item, true
}

// formItemScopeThemed 为 FormItem.Child 建立作用域并用主题函数包住子树。
func formItemScopeThemed(c *ui.Context, scope formItemScope) ui.Element {
	st := &formItemScopeState{
		item:    &scope,
		ctx:     c,
		markers: map[*ui.Theme]*ui.Theme{},
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil {
		st.ctx, st.base = p.ctx, p.base
		st.local = p.local
	}
	if st.base == nil {
		// 顶层：跟随窗口主题（SetTheme 换指针后函数重算）。构建时位于裸
		// ui.Themed 内的初始读取仍得到外层局部主题，但裸 ui.Themed 不提供
		// 可追踪的局部主题来源，SetTheme 后会回到窗口主题：不受支持，
		// 局部主题请使用 antmobile.Sub（固定 base，不跟随窗口）。
		baseCtx := st.ctx
		st.base = func() *ui.Theme { return baseCtx.Theme() }
	}
	return formItemScopeThemedState(st)
}

// formItemScopeThemedState 把已建立的作用域状态变成 ui.Themed 子树，并在
// 子树移除时注销/归还 marker；主题函数读取的 ctx.Theme() 会随窗口 SetTheme
// 重算，换到新基准主题的 marker。
func formItemScopeThemedState(st *formItemScopeState) ui.Element {
	ui.OnCleanup(func() {
		p := formScopeMarkerPoolOf(st.ctx)
		active := st.ctx == nil || st.ctx.WindowActive().Get()
		for b, m := range st.markers {
			formItemScopes.CompareAndDelete(m, st)
			p.put(m, active)
			delete(st.markers, b)
		}
		st.markers = nil
	})
	return ui.Themed(st.themeNow)
}

// themeNow 返回本作用域此刻应使用的 marker 主题。
func (st *formItemScopeState) themeNow() *ui.Theme {
	if st.base == nil {
		return nil
	}
	base := st.base()
	if base == nil {
		return nil
	}
	if m := st.markers[base]; m != nil {
		return m
	}
	p := formScopeMarkerPoolOf(st.ctx)
	active := st.ctx == nil || st.ctx.WindowActive().Get()
	// 先占新主题的 marker，再归还旧版：切换过渡期旧 marker 仍计入 live，
	// peak 包含「替换期同时在用的 marker」，LRU 淘汰不会立刻清掉刚腾出的
	// 旧主题桶（交替明暗主题时两个指针都能长期复用，dims 不随切换次数增长）。
	m := p.take(base)
	if m == nil {
		nt := *base
		m = &nt
	} else {
		*m = *base
	}
	// 基准主题已经换过（SetTheme 新增了一个 *ui.Theme）：旧 marker 不再有人
	// 用，注销并还回复用池。
	for b, old := range st.markers {
		formItemScopes.CompareAndDelete(old, st)
		p.put(old, active)
		delete(st.markers, b)
	}
	st.markers[base] = m
	st.tok = mobileTokenForTheme(base)
	formItemScopes.Store(m, st)
	return m
}

// inheritFormItemScope 让 antmobile.Sub 新建的主题继承外层 FormItem 的
// scope（MyGo 的 Themed 换了 Theme 指针，不登记会在 Sub 处断链）。即使
// 外层没有 FormItem，也登记一个 item=nil 的锚点，让 Sub 内稍后创建的
// FormItem 继承这层固定局部主题而不是退回窗口主题。返回值随后交给
// formItemScopeThemedState，让 Sub 也走受控 marker 复用路径。
func inheritFormItemScope(t *ui.Theme) *formItemScopeState {
	c := ui.Current()
	st := &formItemScopeState{
		ctx:     c,
		base:    func() *ui.Theme { return t },
		markers: map[*ui.Theme]*ui.Theme{},
		local:   true,
	}
	if p := formItemScopeForTheme(themeOf(c)); p != nil && p.item != nil {
		item := *p.item
		st.item = &item
	}
	return st
}

// mobileTokenForTheme 按 *ui.Theme 指针取回已登记（Sub/build/Apply）的
// MobileToken；未登记裸 ui.Theme 则回退到 tokenForTheme 的派生结果。
func mobileTokenForTheme(th *ui.Theme) *MobileToken {
	if th == nil {
		return nil
	}
	tokenMu.RLock()
	tok := tokenOfTh[weak.Make(th)]
	tokenMu.RUnlock()
	if tok != nil {
		return tok
	}
	return tokenForTheme(th)
}

// formItemLabel 渲染 label 文本与必填星号。
func formItemLabel(text string, required bool, fontSize float32, tok *MobileToken) ui.Element {
	box := ui.Box().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
	)
	// 作为 LabelledBy 的目标：名称取纯 label 文本（不含装饰星号），并
	// 从浏览树隐藏，避免读屏把同一文案读两遍。
	box.Label(text).AccessHidden(true)
	box.Children(func() {
		if required {
			ui.Text("*").Style(
				s.Position(s.Absolute),
				s.Left(-fontSize*0.6),
				s.Top(0),
				s.TextColor(tok.Danger),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
			).AccessHidden(true) // 装饰星号不进入 LabelledBy 计算的朗读名
		}
		ui.Text(text).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(fontSize),
			s.LineHeight(1.5),
		)
	})
	return box
}

// formItemRequiredMarkText 返回 text-required / text-optional 在当前项
// FormItemConfig.Required 下应显示的括注文本（含括号）；asterisk/none 或该态
// 不显示时返回 ""。只看 Required，不读 Rules.Required；FormRequired /
// FormOptional 空串经 locOr 回退 DefaultLocale（中文默认，不用英文兜底）。
func formItemRequiredMarkText(item *FormItemConfig, requiredMark FormRequiredMarkKind) string {
	switch requiredMark {
	case FormRequiredMarkTextRequired:
		if !item.Required {
			return ""
		}
		l, def := installedLocale(), DefaultLocale()
		return "(" + locOr(l.FormRequired, def.FormRequired) + ")"
	case FormRequiredMarkTextOptional:
		if item.Required {
			return ""
		}
		l, def := installedLocale(), DefaultLocale()
		return "(" + locOr(l.FormOptional, def.FormOptional) + ")"
	default:
		return ""
	}
}

// formItemLabelTextMarkVisual 渲染 text-required / text-optional 的视觉盒：
// label 内容（旧文本或有效 LabelContent）在前，括注文本在后，二者在同一
// 可换行 Row 中（Weak 色、同字号/行高、标记左间距 tok.Space(1)）。标记文本
// AccessHidden，不进入 LabelledBy 名称。窄窗/长 label 时 Row 折行（Wrap），
// label 体可收缩折行、标记 Shrink(0) 保持完整，不横向裁切标记；整个盒受父
// label 槽 MaxWidth(Fill) 约束，横向布局留在 6.8em 列内、垂直布局留在主列内，
// 不撑破窗口/控件列。Label 为空且无效 LabelContent 时无 label 体、不追加
// 标记，由调用方移除空盒。放不下时 Row 将标记换到下一行（标记的
// MarginStart tok.Space(1) 在行首保留缩进），不横向裁切标记。Help 按钮由
// formItemLabelRow 放在整个视觉盒之后。
func formItemLabelTextMarkVisual(item *FormItemConfig, fontSize float32, tok *MobileToken, markText string) (ui.Element, ui.Element, bool) {
	box := ui.Row().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
		s.MaxWidth(s.Fill),
		s.Wrap(true),
	)
	if item.Label != "" {
		box.Label(item.Label).AccessHidden(true)
	} else {
		box.AccessHidden(true)
	}
	usedCustom := false
	box.Children(func() {
		if item.LabelContent != nil {
			slot := ui.Box().Style(
				s.TextColor(tok.TextSecondary),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
				s.MinWidth(0),
				s.MaxWidth(s.Fill),
				s.Shrink(1),
				s.Overflow(s.ClipX),
			)
			var built ui.Element
			slot.Children(func() { built = item.LabelContent() })
			if built.Valid() {
				usedCustom = true
			} else {
				slot.Remove()
			}
		}
		if !usedCustom && item.Label != "" {
			ui.Text(item.Label).Style(
				s.TextColor(tok.TextSecondary),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
				s.Shrink(1),
				s.MinWidth(0),
			)
		}
		if usedCustom || item.Label != "" {
			ui.Text(markText).Style(
				s.TextColor(tok.Weak),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
				s.MarginStart(tok.Space(1)),
				s.Shrink(0),
			).AccessHidden(true)
		}
	})
	if !usedCustom && item.Label == "" {
		return box, ui.Element{}, false
	}
	anchor := ui.Element{}
	if item.Label != "" {
		anchor = box
	}
	return box, anchor, true
}

// formItemLabelVisual 渲染 label 位置的视觉盒：LabelContent 非 nil 时在旧
// label 盒内尝试自定义节点；返回有效 Element 时替换旧 Label 文本，否则（或
// 未设置时）回退旧 formItemLabel 文本路径。返回视觉盒、作为 LabelledBy 锚点
// 的盒子（仅 Label 非空时非零）以及是否存在可显示的 label 内容。
//
// requiredMark 为本次 Form 构建的标记样式（已归一）：Asterisk 且 Required 时
// 保留旧盒前红星；None 与 text-* 不显示标记的场景沿用旧盒但无星号；
// text-required / text-optional 显示括注时改走 formItemLabelTextMarkVisual
// （label 内容 + Weak 括注的换行 Row）。自定义路径沿用旧盒的定位/字号/行高/
// TextSecondary 色与星号结构，并在盒内以 MinWidth(0)+MaxWidth(Fill)+ClipX 的
// 自适应槽包裹节点，使长内容只占已有 label 槽宽度。Label 仍写入盒的 Label
// 并 AccessHidden(true)，作为 LabelledBy 名称；自定义节点与标记文本因此不
// 单独进入读屏树。Label 为空时同样 AccessHidden(true) 但不设置 Label，调用方
// 不把该盒作为 LabelledBy 锚点（与旧空 Label 一样不宣称可访问名）。
func formItemLabelVisual(item *FormItemConfig, fontSize float32, tok *MobileToken, requiredMark FormRequiredMarkKind) (ui.Element, ui.Element, bool) {
	requiredMark = normalizeFormRequiredMarkKind(requiredMark)
	if markText := formItemRequiredMarkText(item, requiredMark); markText != "" {
		return formItemLabelTextMarkVisual(item, fontSize, tok, markText)
	}
	star := requiredMark == FormRequiredMarkAsterisk && item.Required
	if item.LabelContent == nil {
		if item.Label == "" {
			return ui.Element{}, ui.Element{}, false
		}
		box := formItemLabel(item.Label, star, fontSize, tok)
		return box, box, true
	}
	box := ui.Box().Style(
		s.Position(s.Relative),
		s.TextColor(tok.TextSecondary),
		s.FontSize(fontSize),
		s.LineHeight(1.5),
		s.AlignSelf(s.Start),
	)
	if item.Label != "" {
		box.Label(item.Label).AccessHidden(true)
	} else {
		box.AccessHidden(true)
	}
	usedCustom := false
	box.Children(func() {
		if star {
			ui.Text("*").Style(
				s.Position(s.Absolute),
				s.Left(-fontSize*0.6),
				s.Top(0),
				s.TextColor(tok.Danger),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
			).AccessHidden(true) // 装饰星号不进入 LabelledBy 计算的朗读名
		}
		if item.LabelContent != nil {
			// 纯视觉槽：继承 label 文字色/字号/行高，不强制截断；宽度受 label
			// 槽约束（可收缩 + MaxWidth(Fill) + ClipX），长内容折行或横向裁剪，
			// 不撑破容器。ClipX 只裁自定义节点，星号在盒外绝对定位不受影响。
			slot := ui.Box().Style(
				s.TextColor(tok.TextSecondary),
				s.FontSize(fontSize),
				s.LineHeight(1.5),
				s.MinWidth(0),
				s.MaxWidth(s.Fill),
				s.Shrink(1),
				s.Overflow(s.ClipX),
			)
			var built ui.Element
			slot.Children(func() { built = item.LabelContent() })
			if built.Valid() {
				usedCustom = true
				return
			}
			// 零值 Element = builder 未产出节点：移除空槽，回退旧文本路径。
			slot.Remove()
		}
		if item.Label == "" {
			return
		}
		ui.Text(item.Label).Style(
			s.TextColor(tok.TextSecondary),
			s.FontSize(fontSize),
			s.LineHeight(1.5),
		)
	})
	if !usedCustom && item.Label == "" {
		return box, ui.Element{}, false
	}
	anchor := ui.Element{}
	if item.Label != "" {
		anchor = box
	}
	if usedCustom {
		// 自定义节点可能自带较大的固有宽度（长字符串/Row）；与父 label 槽
		// 同宽上限，保证水平列内收缩、垂直主列内折行而不撑破窄窗。
		box.Style(s.MaxWidth(s.Fill))
	}
	return box, anchor, true
}

// formItemLabelHelpName 返回 label 侧帮助按钮的朗读名：有 label 时套
// FormLabelHelpFormat（%s = label），label 为空时用 FormLabelHelp；空字段
// 经 locOr 回退 DefaultLocale。
func formItemLabelHelpName(label string) string {
	l, def := installedLocale(), DefaultLocale()
	if label == "" {
		return locOr(l.FormLabelHelp, def.FormLabelHelp)
	}
	return fmt.Sprintf(locOr(l.FormLabelHelpFormat, def.FormLabelHelpFormat), label)
}

// formItemLabelRow 渲染 label 视觉节点与 LabelHelp 对应的帮助图标按钮（仅在
// LabelHelp 非空时由 formItem 使用）。返回整行、作为 LabelledBy 目标的纯
// label 元素与是否存在可显示的 label 内容；label 为空且自定义节点无效时不
// 构造 label 视觉盒，第二个返回值为零值 Element。label 视觉盒按 requiredMark
// 渲染（星号/文字括注/无；文字括注在 label 内容之后），Help 按钮始终是整盒
// 之后的独立 sibling：不进入 AccessHidden 的 label 盒，读屏可单独到达，也
// 不会改变控件名称/描述（LabelledBy 仍取 label 盒的 Label）。
func formItemLabelRow(item *FormItemConfig, text string, fontSize float32, tok *MobileToken, c *ui.Context, requiredMark FormRequiredMarkKind) (ui.Element, ui.Element, bool) {
	row := ui.Row().Style(s.AlignSelf(s.Start))
	var labelEl ui.Element
	hasLabel := false
	row.Children(func() {
		if text != "" || item.LabelContent != nil {
			visual, anchor, has := formItemLabelVisual(item, fontSize, tok, requiredMark)
			if has {
				hasLabel = true
				labelEl = anchor
				// 放进 Row 后覆盖旧 AlignSelf(Start)（列布局的横向起点）：与
				// 帮助图标垂直居中；长 label 可在剩余宽度内折行，不挤出图标。
				visual.Style(
					s.AlignSelf(s.Center),
					s.Shrink(1),
					s.MinWidth(0),
				)
			} else {
				visual.Remove()
			}
		}
		formItemHelpButton(item, fontSize, tok, c, formItemLabelHelpName(item.Label))
	})
	return row, labelEl, hasLabel
}

// formItemHelpButton 渲染 label 侧帮助图标按钮并挂接深色 Popover（对齐上游
// form-item.js：Popover mode='dark'、trigger='click'、默认 placement='top'，
// 图标空/无效回落 QuestionCircleOutline）。按钮是独立 RoleButton：可 Tab
// 聚焦，MyGo 标准 OnClick 路径让 Enter/Space 切换气泡；再次点击图标、点击
// 外部或 Esc 关闭（Esc 时焦点留在/回到按钮）。点击只切换气泡开关，不聚焦
// 表单控件、不触发行点击或表单提交；无障碍名由 Locale 提供，不混入控件名。
// 图标跟随 label 字号（1em）、Weak 色、左间距 4px（上游 label-help
// margin-left:4px）。气泡文本按窗口宽度（-24px 外边距 - 24px 面板内边距）
// 包裹换行，配合 Popover 的窗口夹取在窄宽内不溢出。
func formItemHelpButton(item *FormItemConfig, fontSize float32, tok *MobileToken, c *ui.Context, helpName string) ui.Element {
	open := ui.NewSignal(false)
	btn := ui.Box().Style(
		s.Shrink(0),
		s.AlignSelf(s.Center),
		s.MarginStart(dip4),
		s.TextColor(tok.Weak),
	).Focusable().Role(ui.RoleButton).Label(helpName).Expanded(func() bool { return open.Get() })
	btn.Children(func() {
		icon := item.HelpIcon
		if _, ok := parseSVG(icon); !ok {
			icon = IconQuestionCircleOutline
		}
		Icon(icon, IconSizeDIP(fontSize), IconColor(tok.Weak))
	})
	btn.OnClick(func() { open.Set(!open.Peek()) })
	helpText := item.LabelHelp
	Popover(btn, open,
		PopoverDark(true),
		PopoverContent(func() {
			ui.Text(helpText).Style(
				// 上游 .adm-popover-inner max-width: calc(100vw - 24px)，内部
				// 内容左右内边距各 12px；本地再留出窗口夹取 4px + 12px 余量，
				// 长文案按窗口宽度折行，不溢出。
				s.LineHeight(1.5),
				s.MaxWidth(func() float32 {
					w := c.Size().Get().Width - dip24*2
					if w < 0 {
						return 0
					}
					return w
				}),
			)
		}),
	)
	return btn
}

// formItemSingleText 计算旧版单条描述文案：规则项与外部 Invalid /
// InvalidSignal 共存时外部优先（InvalidText），否则规则错误，否则 Help；
// 无规则项只有外部 Invalid / InvalidSignal 与 Help。外部 invalid 为真但
// InvalidText 为空时仍返回空串，不回落 Help（保持旧行为）。ruleErr 为 nil
// 表示本项不参与校验（Rules 为空且 DependValidate 为 nil）。此函数只读信号；
// 调用方负责把它放进 Dynamic 等响应式上下文里。
func formItemSingleText(item *FormItemConfig, ruleErr *ui.Signal[string]) string {
	if ruleErr != nil {
		external := item.Invalid
		if item.InvalidSignal != nil {
			external = item.InvalidSignal.Get()
		}
		if external {
			return item.InvalidText
		}
		if msg := ruleErr.Get(); msg != "" {
			return msg
		}
		return item.Help
	}
	if item.InvalidSignal != nil {
		if item.InvalidSignal.Get() {
			return item.InvalidText
		}
		return item.Help
	}
	if item.Invalid {
		return item.InvalidText
	}
	return item.Help
}

// formItemSingleIsError 报告单条描述当前是否为错误态（Danger）；与
// formItemSingleText 同一判定来源，保证文案为空时样式分支也不漂移。
func formItemSingleIsError(item *FormItemConfig, ruleErr *ui.Signal[string]) bool {
	if ruleErr != nil {
		external := item.Invalid
		if item.InvalidSignal != nil {
			external = item.InvalidSignal.Get()
		}
		return external || ruleErr.Get() != ""
	}
	if item.InvalidSignal != nil {
		return item.InvalidSignal.Get()
	}
	return item.Invalid
}

// formItemHasFeedbackText 报告 HasFeedback=true 时是否存在至少一条非空的
// Errors / Warnings（空串不渲染）。false 时新字段完全不参与渲染。
func formItemHasFeedbackText(item *FormItemConfig) bool {
	if !item.HasFeedback {
		return false
	}
	for _, text := range item.Errors {
		if text != "" {
			return true
		}
	}
	for _, text := range item.Warnings {
		if text != "" {
			return true
		}
	}
	return false
}

// formItemFeedbackDescription 把 HasFeedback=true 的 Errors / Warnings 列表
// 追加到单条描述之后（空串及与单条完全相同的条目跳过；换行分隔），供子控件
// Description 读屏使用。单条为空时不留下空行；列表全被跳过时只返回单条。
func formItemFeedbackDescription(single string, errors, warnings []string) string {
	parts := make([]string, 0, 1+len(errors)+len(warnings))
	if single != "" {
		parts = append(parts, single)
	}
	for _, text := range errors {
		if text == "" || text == single {
			continue
		}
		parts = append(parts, text)
	}
	for _, text := range warnings {
		if text == "" || text == single {
			continue
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, "\n")
}

// formItemExtra 渲染 FormItem 右侧 extra 槽位（ExtraContent 优先于 Extra）。
// 与 List.Item 的 extra 槽位共用规格：不伸缩、左内边距 12px、弱色 15px、
// 行高 1.5、最大宽度为右槽区域的 70%。字符串形态单行截断；自定义节点形态
// 不强制截断，由节点自行控制。
func formItemExtra(item *FormItemConfig, tok *MobileToken) {
	if item.ExtraContent != nil {
		extra := ui.Row().Style(
			s.Shrink(0),
			s.PaddingStart(dip12),
			s.MaxWidth(s.Percent(70)),
			s.TextColor(tok.Weak),
			s.FontSize(tok.FontSize7),
			s.LineHeight(1.5),
			s.Align(s.Center),
		)
		extra.Children(item.ExtraContent)
		return
	}
	if item.Extra != "" {
		ui.Text(item.Extra).Style(
			s.TextColor(tok.Weak),
			s.FontSize(tok.FontSize7),
			s.LineHeight(1.5),
			s.Shrink(0),
			s.PaddingStart(dip12),
			s.MaxWidth(s.Percent(70)),
			s.SingleLine(true),
		)
	}
}

// formItemArrow 渲染 FormItem 最右侧箭头槽位（ArrowContent 优先于 ArrowIcon
// 与默认 IconRightOutline）。默认箭头 19DIP Light 色、左内边距 4px，与
// List.Item 的 arrow 槽位一致。
func formItemArrow(item *FormItemConfig, tok *MobileToken) {
	arrow := ui.Row().Style(s.Shrink(0), s.PaddingStart(dip4), s.Align(s.Center))
	arrow.Children(func() {
		if item.ArrowContent != nil {
			item.ArrowContent()
			return
		}
		arrowIcon := item.ArrowIcon
		if _, ok := parseSVG(arrowIcon); !ok {
			arrowIcon = IconRightOutline
		}
		Icon(arrowIcon, IconColor(tok.Light), IconSizeDIP(19))
	})
}

// formItem 渲染一行表单项（label 列 + 控件列，或垂直布局的 label + 控件），
// 并返回整行根 Box（label/控件/Extra/Arrow/反馈区都在其中）。Form 可在该行根
// 按 Form 级/逐项失焦模式挂 OnFocusLeave 做失焦校验。
// ruleErr 仅在该项参与校验（Rules 非空或 DependValidate 非 nil）时非 nil，
// 是本项的内部规则错误信号。requiredMark 为本次 Form 构建归一后的必填标记
// 样式，只影响 label 装饰；Required 仍不参与校验。
func formItem(item *FormItemConfig, tok *MobileToken, vertical bool, withTopBorder bool, ruleErr *ui.Signal[string], requiredMark FormRequiredMarkKind) ui.Element {
	c := ui.Current()
	font17, font13, font15 := tok.FontSize9, tok.FontSizeMain, tok.FontSize7
	row := ui.Box().Style(
		s.PaddingStart(dip16),
		s.Background(tok.Background),
		s.LineHeight(1.5),
		s.Position(s.Relative),
		s.AlignSelf(s.Stretch),
	)
	row.Children(func() {
		content := ui.Row().Style(
			s.Align(s.Stretch),
			s.PaddingEnd(dip12),
			s.BorderColor(tok.Border),
		)
		if withTopBorder {
			content.Style(s.BorderWidth(1, 0, 0, 0))
		}
		content.Children(func() {
			var labelEl ui.Element
			if !vertical && (item.Label != "" || item.LabelContent != nil || item.LabelHelp != "") {
				labelCol := ui.Box().Style(
					s.Shrink(0),
					s.Padding(dip12, dip12, dip12, 0),
				)
				hasLabel := false
				labelCol.Children(func() {
					switch {
					case item.LabelHelp != "":
						// LabelHelp 非空：label 行（视觉节点 + 独立帮助按钮）。无
						// 可显示 label 内容时只渲染帮助图标，prefix 收窄为图标
						// 宽度 + 右内边距 12px（保持旧空 Label 路径）。
						_, labelEl, hasLabel = formItemLabelRow(item, item.Label, font17, tok, c, requiredMark)
					case item.Label != "" || item.LabelContent != nil:
						visual, anchor, has := formItemLabelVisual(item, font17, tok, requiredMark)
						hasLabel = has
						if has {
							labelEl = anchor
						} else {
							visual.Remove()
						}
					}
				})
				if hasLabel {
					// 水平布局：label 作 prefix，内容宽 6.8em + 右内边距 12px。
					// 空 Label 但 LabelContent 有效时同样占该列，保证控件列宽不变。
					labelCol.Style(s.Width(font17*6.8 + dip12))
				} else if item.LabelHelp == "" {
					// 无任何可显示 label 内容：不占 prefix 列，保持旧空 Label 路径。
					labelCol.Remove()
				}
			}
			buildMain := func() ui.Element {
				main := ui.Column().Style(
					s.Grow(1), s.Shrink(1),
					s.Padding(dip12, 0),
					s.MinWidth(0),
				)
				main.Children(func() {
					if vertical {
						switch {
						case item.LabelHelp != "":
							// 垂直布局标题行：label 视觉节点 + 帮助按钮，行下边距 4px。
							labelRow, rowLabel, hasLabel := formItemLabelRow(item, item.Label, font15, tok, c, requiredMark)
							labelRow.Style(s.MarginBottom(dip4))
							if hasLabel {
								labelEl = rowLabel
							}
						case item.Label != "" || item.LabelContent != nil:
							visual, anchor, has := formItemLabelVisual(item, font15, tok, requiredMark)
							if has {
								visual.Style(s.MarginBottom(dip4))
								labelEl = anchor
							} else {
								visual.Remove()
							}
						}
					}
					if item.Child != nil {
						// child 区 display:flex，普通位置子项 flex:auto。
						scope := formItemScope{label: item.Label, labelElement: labelEl}
						// 规则错误与外部 Invalid / InvalidSignal 共存：外部
						// invalid 优先显示/朗读 InvalidText；否则显示规则错误；
						// 都没有时回落到 Help。外部状态不拦截提交，成功提交只清
						// 规则错误，不写外部信号。HasFeedback=true 时再把
						// Errors / Warnings 追加到 Description（读屏可读）；false
						// 时不读取新字段，与旧版逐项一致。
						scope.invalid = func() bool {
							if ruleErr != nil {
								if item.InvalidSignal != nil {
									return item.InvalidSignal.Get() || ruleErr.Get() != ""
								}
								return item.Invalid || ruleErr.Get() != ""
							}
							if item.InvalidSignal != nil {
								return item.InvalidSignal.Get()
							}
							return item.Invalid
						}
						scope.description = func() string {
							single := formItemSingleText(item, ruleErr)
							if !item.HasFeedback {
								return single
							}
							return formItemFeedbackDescription(single, item.Errors, item.Warnings)
						}
						// Themed 是一个 column；保留原 childWrap 的横向 flex 布局。
						childWrap := formItemScopeThemed(c, scope).Style(
							s.Width(s.Fill),
							s.AlignSelf(s.Stretch),
							s.Align(s.Center),
							s.Direction(s.Horizontal),
							s.Background(s.Transparent),
						)
						childWrap.Children(item.Child)
					}
					renderMessage := func(text string, color s.Color) {
						if text == "" {
							return
						}
						ui.Text(text).Style(
							s.TextColor(color),
							s.FontSize(font13),
							s.LineHeight(1.5),
							s.MarginTop(dip4),
						)
					}
					renderSingle := func(text string, errorText bool) {
						textColor := tok.Weak
						if errorText {
							textColor = tok.Danger
						}
						renderMessage(text, textColor)
					}
					renderInvalidMessage := func(invalid bool) {
						// 错误文案优先于帮助文案；Invalid 但 InvalidText 为空时
						// 也不回落到 Help（保持旧行为）。
						if invalid {
							renderSingle(item.InvalidText, true)
							return
						}
						renderSingle(item.Help, false)
					}
					if item.HasFeedback && formItemHasFeedbackText(item) {
						// 反馈第一包：单条描述 + Errors（Danger）+ Warnings（Warning）
						// 放进同一个 Dynamic——InvalidSignal 切换/规则错误变化时
						// 一起重算，去重与顺序始终一致。HasFeedback=false 或列表
						// 为空时走下面原旧分支，像素/行为不变。
						ui.Dynamic(func() {
							single := formItemSingleText(item, ruleErr)
							renderSingle(single, formItemSingleIsError(item, ruleErr))
							for _, text := range item.Errors {
								if text == "" || text == single {
									continue
								}
								renderMessage(text, tok.Danger)
							}
							for _, text := range item.Warnings {
								if text == "" || text == single {
									continue
								}
								renderMessage(text, tok.Warning)
							}
						})
					} else {
						switch {
						case ruleErr != nil:
							invalidSig := item.InvalidSignal
							ui.Dynamic(func() {
								external := item.Invalid
								if invalidSig != nil {
									external = invalidSig.Get()
								}
								if external {
									renderSingle(item.InvalidText, true)
									return
								}
								if msg := ruleErr.Get(); msg != "" {
									renderSingle(msg, true)
									return
								}
								renderSingle(item.Help, false)
							})
						case item.InvalidSignal != nil:
							sig := item.InvalidSignal
							ui.Dynamic(func() { renderInvalidMessage(sig.Get()) })
						default:
							renderInvalidMessage(item.Invalid)
						}
					}
				})
				return main
			}
			hasExtra := item.ExtraContent != nil || item.Extra != ""
			showArrow := item.Arrow || item.ArrowIcon != "" || item.ArrowContent != nil
			if !hasExtra && !showArrow {
				// 零值新字段保持旧路径：不新增包裹层，布局/像素与旧版完全一致。
				buildMain()
				return
			}
			// 右槽区只占 label 之后的空间；extra 的 70% 上限以该区域为基准，
			// main 保持 MinWidth 0 并至少获得剩余空间，窄宽不溢出。
			right := ui.Row().Style(
				s.Grow(1),
				s.Shrink(1),
				s.MinWidth(0),
				s.Align(s.Center),
			)
			right.Children(func() {
				main := buildMain()
				main.Style(s.AlignSelf(s.Stretch))
				if hasExtra {
					formItemExtra(item, tok)
				}
				if showArrow {
					formItemArrow(item, tok)
				}
			})
		})
	})
	return row
}

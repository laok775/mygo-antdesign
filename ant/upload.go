package ant

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// uploadHoverColorMotion 对齐 antd upload/style/dragger.js:18、picture.js:103
// 的 border-color 300ms（未写 timing-function → CSS 默认 ease），以及 list.js:27
// 的 background-color 300ms。悬停 / 拖入 / 状态切换的颜色都按这个曲线过渡。
var uploadHoverColorMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}

// UploadStatus 上传文件在列表中的状态（antd UploadFile.status）。
type UploadStatus int

const (
	// UploadDone 已完成（零值）：列表行只显示文件名。
	UploadDone UploadStatus = iota
	// UploadUploading 上传中：行内显示进度条与百分比；图片卡片显示百分比。
	UploadUploading
	// UploadError 上传失败：行内显示 Error（为空时用 Locale.UploadError），
	// 名称 / 图标 / 图片卡片描边转 Danger 色；移除按钮常显。
	UploadError
)

// UploadFile 已加入上传列表的一个文件。
type UploadFile struct {
	Name string // 文件名（不含目录）
	Path string // 完整路径
	// Status 文件状态（antd file.status）：零值 UploadDone；上传中用
	// UploadUploading 并在 Percent 里给 0–100 的进度；失败用 UploadError。
	Status UploadStatus
	// Percent 上传进度 0–100（超出按 0–100 钳制），仅 UploadUploading 显示。
	Percent int
	// Error 失败原因（仅 UploadError）；留空时显示 Locale.UploadError。
	Error string
}

// UploadOption 定制 Upload。
type UploadOption func(*uploadConfig)

type uploadConfig struct {
	accept   string // 提示的文件类型说明
	multiple bool
	onChange func(files []UploadFile)
	onReject func(files []UploadFile) // 被扩展名过滤或 UploadBeforeUpload 否决的路径
	// 添加前业务校验（antd beforeUpload）：返回 false 的文件不加入列表，
	// 并进入与扩展名过滤相同的 rejected 批次交给 UploadOnReject。
	beforeUpload func(file UploadFile) bool
	// 删除前确认（antd onRemove）：返回 false 取消移除；nil 保持旧行为。
	onRemove func(file UploadFile) bool
	hint     string
	disabled bool
	exts     []string        // 允许的扩展名（含点，如 ".png"）；空表示不限
	maxCount int             // 最多文件数；0 表示不限
	picture  bool            // 图片卡片样式（antd picture-card）
	picker   func() []string // 自定义文件选择（注入）；nil 时用系统对话框
	// 是否渲染文件列表（antd showUploadList）；nil 默认 true，false 仅隐藏
	// 列表 / 图片卡片文件格，保留上传入口与 maxCount 计数。
	showUploadList *bool
	// 预览 / 下载操作（antd onPreview / onDownload）：本地 UploadFile 没有
	// URL / thumbUrl，控件不内建打开链接或保存文件的动作，只在回调里交给
	// 调用方处理。对应回调为 nil 时不渲染按钮。
	onPreview  func(UploadFile)
	onDownload func(UploadFile)
	// 显式覆盖操作图标显隐（antd showPreviewIcon / showDownloadIcon）。
	// nil 表示本地默认：仅当对应回调非 nil 时显示，保证旧画面零变化。
	showPreviewIcon  *bool
	showDownloadIcon *bool
	// 移除按钮显隐（antd showUploadList.showRemoveIcon）。nil 表示本地默认
	// true（移除按钮始终显示，与旧画面一致）；显式 false 隐藏移除入口。
	showRemoveIcon *bool
	// 自定义操作图标 SVG 源码（antd removeIcon / previewIcon / downloadIcon）；
	// 空串或解析失败回落内置 Close / Eye / Download。
	removeIconSVG   string
	previewIconSVG  string
	downloadIconSVG string
	// 自定义列表行 / 图片卡片文件格包装（antd itemRender 的本地包装式切片）：
	// nil 不启用；fn 收到已构建的 origin、当前文件与 files 只读快照。
	itemRender func(origin ui.Element, file UploadFile, files []UploadFile) ui.Element
	// 文本列表行每文件额外内容（antd showUploadList.extra 的每文件函数形态）：
	// nil 不启用；fn 在行内容构建时按当前文件调用，返回行内节点。
	listExtra func(file UploadFile) ui.Element
	// 文本列表行 / 图片卡片图标渲染（antd iconRender 的本地布尔形态）：
	// nil 不启用；fn 在当前图标槽按当前文件与是否图片卡片构建节点。
	iconRender func(file UploadFile, pictureCard bool) ui.Element
}

// UploadPictureCard 图片卡片样式（antd listType="picture-card"）：
// 已选文件以方形缩略格平铺，末尾是「+ 上传」格。
func UploadPictureCard() UploadOption { return func(c *uploadConfig) { c.picture = true } }

// UploadMultiple 允许一次选择多个文件。
func UploadMultiple() UploadOption { return func(c *uploadConfig) { c.multiple = true } }

// UploadAcceptHint 文件类型的说明文字（如 "图片或 PDF"，antd accept 的提示
// 形式），显示为拖放区的第二行。真正限制可选类型请用 UploadExtensions；
// UploadPictureCard 样式下不显示本提示。
func UploadAcceptHint(desc string) UploadOption { return func(c *uploadConfig) { c.accept = desc } }

// UploadExtensions 限定可选文件类型（antd accept）：扩展名可带点（".png"）
// 也可不带（"png"），不区分大小写；不在列表中的文件会被忽略并报告给
// UploadOnReject。系统文件对话框也按该列表设置 Filters（若平台支持），
// 避免用户先选到不支持的类型再被静默丢弃。
func UploadExtensions(exts []string) UploadOption {
	return func(c *uploadConfig) { c.exts = append(c.exts, exts...) }
}

// UploadMaxCount 最多文件数（antd maxCount）：达到上限后新增文件被忽略，
// 拖放区进入禁用观感（不响应点击 / 悬停高亮、不进入焦点）；图片卡片样式下
// 最后的上传格在达到上限时隐藏。
func UploadMaxCount(n int) UploadOption { return func(c *uploadConfig) { c.maxCount = n } }

// UploadHint 拖放区的主提示文字（默认「点击选择或拖拽文件到此处」）；
// 文件类型的第二行说明用 UploadAcceptHint。
func UploadHint(s string) UploadOption { return func(c *uploadConfig) { c.hint = s } }

// UploadShowUploadList 是否渲染文件列表（antd showUploadList，默认 true）。
// 传 false 时隐藏文字列表的全部文件行，或图片卡片样式的全部已选文件格，但
// 保留拖放区 / 上传按钮 / 图片卡片的「+」添加格，文件仍可继续选择添加，
// UploadMaxCount 仍按信号中的全部文件计数（包括隐藏的文件；列表模式已满时
// 拖放区仍进入禁用态，图片卡片已满时添加格仍隐藏）；UploadOnChange 照常
// 触发。隐藏的列表 / 文件格不参与布局（不留下空白或分隔），也不进入无障碍
// 树，因此其中的移除 / 预览 / 下载按钮与对应回调都不存在、不会触发。
// 需要在显示 / 隐藏之间切换时，请以不同 Option 重建 Upload（v2 只构建一次）。
//
// 上游 showUploadList 还支持对象形式（showRemoveIcon / showPreviewIcon /
// showDownloadIcon 等逐项配置）；本地不提供对象形式，逐项布尔显隐用
// UploadShowRemoveIcon / UploadShowPreviewIcon / UploadShowDownloadIcon，自定义
// 操作图标用 UploadRemoveIcon / UploadPreviewIcon / UploadDownloadIcon；列表行 /
// 卡片文件格的包装用独立的 UploadItemRender（不做替换式 itemRender），文本行
// 每文件额外内容用 UploadListExtra，文件图标自定义用 UploadIconRender；
// showUploadList 对象整体等仍未提供。最后一次调用本选项生效。
func UploadShowUploadList(b bool) UploadOption {
	return func(c *uploadConfig) { c.showUploadList = &b }
}

// UploadDisabled 禁用整个上传（antd Upload disabled，默认 false）：拖放区 /
// 图片卡片上传格变灰，不可点击、不可拖入、不进入焦点；已选文件的移除按钮、
// 预览 / 下载操作按钮与图片卡片的预览 / 下载 / 删除点击也一并禁用（文件仍
// 显示，卡片仍保留旧的占位提示）。状态由调用方在构建期决定；需要动态禁用
// 请重建控件。
func UploadDisabled() UploadOption { return func(c *uploadConfig) { c.disabled = true } }

// UploadOnReject 被拒绝文件回调（antd beforeUpload 拒绝的本地化提示需求）：
// files 是本次被拒绝的文件（Name + Path），包含 UploadExtensions 扩展名不符
// 的文件与 UploadBeforeUpload 返回 false 的文件，按本次选择的路径顺序合并为
// 一个切片；一次添加只调用一次。若本次同时有文件成功加入，先调用
// UploadOnChange 再调用本回调（沿用旧顺序）。对话框已按扩展名过滤时通常不会
// 触发扩展名拒绝；拖入 / 注入路径或 beforeUpload 否决时可用于提示用户。
func UploadOnReject(fn func(files []UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onReject = fn }
}

// UploadBeforeUpload 在文件加入列表前同步校验（对应的 antd beforeUpload，
// 本地仅同步 bool）：fn 返回 false 时该文件不加入 files，也不占 UploadMaxCount
// 名额；返回 true 或未设置 / 传 nil 时照常加入。回调参数是本次添加时的
// UploadFile 快照，只填 Name / Path，其余字段为新建项的初始值（Status 零值
// UploadDone、Percent 0、Error 空）；回调不应修改 files 信号。
//
// 被拒绝的文件复用既有拒绝反馈：进入 UploadOnReject 的批次（与扩展名不符的
// 文件合并为一个切片，按本次选择的路径顺序排列），一次添加只调用一次
// UploadOnReject；若本次同时有文件成功加入，仍先调用 UploadOnChange 再调用
// UploadOnReject（旧顺序）。被拒绝的文件不会加入列表，因此不会出现
// UploadError 行，也没有额外内建错误提示——提示交给 UploadOnReject。
//
// 每个候选路径调用一次 fn（一次选多个文件时逐个判断，前一个被拒绝不影响
// 后一个）。与本地既有过滤的顺序为：先看是否已达 UploadMaxCount（已达上限
// 时本次剩余路径不再处理，既不检查扩展名也不调用 fn，沿旧的上限行为）→
// UploadExtensions 扩展名过滤（扩展名不符的路径不会调用 fn）→ 路径去重（已
// 在列表中的重复路径不调用 fn）→ 调用 fn → 加入。被 fn 拒绝的路径不占上限
// 名额，因此同批后续文件仍可填满列表。最后一次调用本选项生效。
//
// 与上游差异：antd 的 beforeUpload 返回 false 时仍会把文件放进 fileList（只是
// 不上传；要完全不加入需返回 LIST_IGNORE），并支持 Promise / 异步结果、
// Blob/File 转换与 (file, fileList) 两个参数；本地按需求把 false 定义为
// 「不加入列表」并经 UploadOnReject 反馈，只支持同步 bool 与单个参数，不支持
// Promise、异步校验、LIST_IGNORE 或转换文件；大文件 / 异步校验属未做边界。
func UploadBeforeUpload(fn func(file UploadFile) bool) UploadOption {
	return func(c *uploadConfig) { c.beforeUpload = fn }
}

// UploadOpenDialog 替换「打开系统文件对话框」的注入点：设置后点击拖放区不再
// 打开系统对话框（其调用是同步阻塞的，无窗口的 Tester 环境无法触发），
// 改为调用 fn 并把返回的路径加入列表——测试与自动化场景可注入假路径：
//
//	ant.Upload(files, ant.UploadOpenDialog(func() []string { return []string{"/tmp/a.png"} }))
func UploadOpenDialog(fn func() []string) UploadOption {
	return func(c *uploadConfig) { c.picker = fn }
}

// UploadOnChange 文件列表变化回调（antd onChange）；列表本身由调用方经
// Upload 的 files 信号持有，回调里读取 files.Peek() 亦可。
func UploadOnChange(fn func(files []UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onChange = fn }
}

// UploadOnRemove 在文件真正被移除前同步确认（对应的 antd onRemove）：fn 返回
// false 时取消本次移除，返回 true 时照旧移除；未设置或传 nil 时照旧无条件
// 移除。回调参数是待删的 UploadFile 快照（含 Name / Path / Status / Percent /
// Error 等当前字段），在删除文件、写回 files 信号与触发 UploadOnChange 之前
// 调用。适用于列表的移除按钮（鼠标点击与键盘 Enter / Space）、图片卡片本体
// 的旧「点击移除」路径以及图片卡片操作行的移除按钮：这些路径共用同一确认
// 网关；预览 / 下载按钮只触发各自回调，不经过移除确认。UploadDisabled 时不
// 渲染移除入口、不调用 fn，也不移除文件。返回 false 时不修改 files、不调用
// UploadOnChange，文件仍在列表中并可再次尝试删除；返回 true 时保持旧的移除
// 与回调行为（一次允许的移除触发一次 UploadOnChange）。最后一次调用本选项
// 生效。
//
// 传 UploadShowRemoveIcon(false) 时上述移除入口均不渲染（列表行与图片卡片
// 操作行不占位、不可聚焦/点击，只配下载回调的卡片本体与纯移除旧卡片的本体
// 也不再当作移除按钮），因此不会调用本回调；文件仍保留在 files 信号中，重建
// 为默认 / 显式 true 后仍可正常移除。
//
// 与上游差异：antd onRemove 可无返回值、返回 bool 或 Promise，只有解析为
// false 才取消（其余移除）；本地是同步 bool 回调，false 取消、true 允许，
// 不设置 / nil 表示旧的无条件移除（Go 的 bool 回调无法表达「无返回」），不
// 支持 Promise / 异步确认；回调应只读判断，不要在回调内自行改写 files。
func UploadOnRemove(fn func(file UploadFile) bool) UploadOption {
	return func(c *uploadConfig) { c.onRemove = fn }
}

// UploadOnPreview 点击文件列表行的预览按钮（或图片卡片本体的缩略图区域 /
// 预览按钮）时回调，参数是点击当时列表中确切的那条 UploadFile（本地字段
// Name / Path / Status / Percent / Error 原样传入）。不传或传 nil 时不渲染
// 预览按钮（本地 UploadFile 没有 URL / thumbUrl，不会内建浏览器预览）。
// 回调只读文件列表，不删除文件、不写回 files 信号，因此不会触发 UploadOnChange
// 或 UploadOnReject；若在回调里自行修改 files 信号，那是调用方的行为。
//
// 预览按钮默认只在 UploadOnPreview 非 nil 时显示；状态规则：UploadDone /
// UploadError 可预览，UploadUploading 不渲染；UploadDisabled 时不渲染也不
// 触发。可用 UploadShowPreviewIcon 显式隐藏或重新显示。
func UploadOnPreview(fn func(UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onPreview = fn }
}

// UploadOnDownload 点击文件列表行的下载按钮（或图片卡片的下载按钮）时回调，
// 参数是点击当时列表中确切的那条 UploadFile。不传或传 nil 时不渲染下载按钮
// （本地不内建打开 URL / 保存文件的动作，请自行在回调里处理下载）。回调不会
// 删除文件或写回 files 信号，因此不会触发 UploadOnChange 或 UploadOnReject。
//
// 下载按钮默认只在 UploadOnDownload 非 nil 时显示，且只在 UploadDone 状态渲染
// （对齐 antd downloadIcon 仅 done）；UploadUploading / UploadError /
// UploadDisabled 均不渲染也不触发。可用 UploadShowDownloadIcon 显式隐藏或
// 重新显示。
func UploadOnDownload(fn func(UploadFile)) UploadOption {
	return func(c *uploadConfig) { c.onDownload = fn }
}

// UploadShowPreviewIcon 显式覆盖预览按钮的显隐（antd showPreviewIcon）。
// 未调用本选项时采用本地默认：仅当 UploadOnPreview 非 nil 才显示预览按钮
// ——上游 showPreviewIcon 默认 true，但上游只有 file.url / thumbUrl 存在时才
// 渲染眼睛；本地 UploadFile 无 URL / 缩略图，默认渲染只会得到无操作按钮，且
// 会破坏旧 Upload 画面，因此本地默认不显示，这是有意的兼容取舍。
//
// 显式 true 也不能凭空产生预览动作：仍须 UploadOnPreview 非 nil（否则不渲染
// 无操作按钮）；显式 false 可隐藏已配置回调的预览按钮。无论布尔值如何，状态
// 规则（UploadUploading 不渲染、UploadDisabled 不渲染）始终生效。
func UploadShowPreviewIcon(b bool) UploadOption {
	return func(c *uploadConfig) { c.showPreviewIcon = &b }
}

// UploadShowDownloadIcon 显式覆盖下载按钮的显隐（antd showDownloadIcon，上游
// 默认 false）。未调用本选项时采用本地默认：仅当 UploadOnDownload 非 nil 才
// 显示下载按钮，保证旧画面零变化。
//
// 显式 true 同样需要 UploadOnDownload 非 nil（本地没有内建下载动作，无回调时
// 不渲染无操作按钮）；显式 false 可隐藏已配置回调的下载按钮。无论布尔值如何，
// 状态规则（仅 UploadDone 渲染、UploadDisabled 不渲染）始终生效。
func UploadShowDownloadIcon(b bool) UploadOption {
	return func(c *uploadConfig) { c.showDownloadIcon = &b }
}

// UploadShowRemoveIcon 显式覆盖移除按钮的显隐（antd showUploadList.showRemoveIcon）。
// 未调用本选项时采用本地默认：移除按钮始终渲染（即使 UploadOnRemove 为 nil，
// 点击仍直接移除文件），与旧画面一致。显式 false 时列表行与图片卡片操作行的
// 移除图标都不渲染、不占位、不可聚焦/点击，也不调用 UploadOnRemove；纯移除的
// 旧图片卡片不再把卡片本体当作「点击移除」按钮（不渲染移除朗读名与悬停提示，
// 卡片本体不可聚焦/点击），只配下载回调的卡片本体也不再走旧移除路径。隐藏只
// 影响移除入口：文件仍保留在 files 信号中，列表计数 / UploadMaxCount / 预览 /
// 下载不受影响，也不会触发 UploadOnChange。显式 true 恢复默认显示；最后调用
// 本选项生效，可在 false 之后再次调用 true 恢复。无论布尔值如何，
// UploadDisabled 与 UploadShowUploadList(false) 的旧规则始终生效（禁用时不
// 渲染操作按钮，隐藏列表时不渲染文件行/文件格）；列表行 UploadUploading 时
// 移除图标按旧规则仍可显示（显式 false 时隐藏），图片卡片上传中旧操作行本就
// 不显示，旧本体移除路径仅在默认 / 显式 true 时保留。显式 false 且仅配置了
// 预览回调时，UploadUploading 的图片卡片本体没有可用动作，按纯展示节点渲染
// （不可聚焦 / 无按钮语义 / 点击无动作）；状态变为 UploadDone / UploadError
// 后本体恢复为可预览按钮，再次进入上传中时又回到纯展示。
func UploadShowRemoveIcon(b bool) UploadOption {
	return func(c *uploadConfig) { c.showRemoveIcon = &b }
}

// UploadRemoveIcon 自定义移除按钮图标（antd showUploadList.removeIcon，本地只收
// SVG 源码字符串，同 ImageUploaderDeleteIcon / SliderIcon 的字符串约定；例如
// 内置图标常量 ant.Close 或 <svg ...> 源码，不是图标名字符串）。默认使用内置
// Close；空串或解析失败回落 Close。仅替换列表行与图片卡片操作行里移除按钮内
// 的图标：按钮角色 / 朗读名（含文件名）/ 20×20 命中区 / 悬停背景 / 焦点环 /
// Enter、Space、点击行为以及 TextMuted→Danger（Error 态）颜色与 300ms 过渡
// 都保持不变，图标仍按 t.Space(2.5)（10 DIP）绘制。仅当移除按钮实际显示时
// 生效（见 UploadShowRemoveIcon、UploadDisabled、UploadShowUploadList）；纯移除
// 旧图片卡片没有独立移除图标，本选项不会为其新增操作行或改变旧卡片本体。
// 自定义 SVG 建议使用 currentColor 填充/描边（同内置图标约定），这样操作色
// 才能随 Done / Error 状态过渡。
func UploadRemoveIcon(svg string) UploadOption {
	return func(c *uploadConfig) { c.removeIconSVG = svg }
}

// UploadPreviewIcon 自定义预览按钮图标（antd showUploadList.previewIcon，SVG
// 源码字符串约定同 UploadRemoveIcon）。默认使用内置 Eye；空串或解析失败回落
// Eye。仅替换预览按钮内的图标：角色 / 朗读名 / 20×20 命中区 / 悬停背景 / 焦点
// 环 / Enter、Space、点击行为以及 TextMuted→Danger（Error 态）颜色与 300ms
// 过渡保持不变，图标仍按 t.Space(2.5)（10 DIP）绘制。仅在预览按钮实际显示时
// 生效（UploadOnPreview 非 nil、状态为 Done/Error、未禁用、未被
// UploadShowPreviewIcon(false) 关闭）；上传中 / 禁用 / 隐藏列表等不显示预览的
// 状态不会因本选项改变画面或行为。
func UploadPreviewIcon(svg string) UploadOption {
	return func(c *uploadConfig) { c.previewIconSVG = svg }
}

// UploadDownloadIcon 自定义下载按钮图标（antd showUploadList.downloadIcon，SVG
// 源码字符串约定同 UploadRemoveIcon）。默认使用内置 Download；空串或解析失败
// 回落 Download。仅替换下载按钮内的图标：角色 / 朗读名 / 20×20 命中区 / 悬停
// 背景 / 焦点环 / Enter、Space、点击行为以及 TextMuted→Danger（Error 态）颜色
// 与 300ms 过渡保持不变，图标仍按 t.Space(2.5)（10 DIP）绘制。仅在下载按钮实际
// 显示时生效（UploadOnDownload 非 nil、状态为 UploadDone、未禁用、未被
// UploadShowDownloadIcon(false) 关闭）；UploadUploading / UploadError / 禁用 /
// 隐藏列表等不显示下载的状态不会因本选项改变画面或行为。
func UploadDownloadIcon(svg string) UploadOption {
	return func(c *uploadConfig) { c.downloadIconSVG = svg }
}

// UploadItemRender 自定义上传列表行 / 图片卡片文件格的包装（antd itemRender
// 的本地包装式最小切片：不提供 actions 对象，也不替换 origin 的内置内容）。
//
// fn 在文件首次进入当前列表、该行 / 卡片刚构建时调用一次：origin 是控件已
// 构建好的整行 / 整卡片节点（列表行含文件图标、名称、进度 / 错误文案与预览 /
// 下载 / 移除按钮；图片卡片文件格含缩略格、操作行与焦点 / 悬停行为），file
// 是该文件当时的 UploadFile 值，files 是当时整个列表的独立切片快照（修改该
// 切片或其元素不会影响控件状态，也不会随之后的更新变化）。fn 应返回一个包装
// 容器；控件会把 origin 追加到返回节点的末尾（调用方只需构建包装容器与标记
// 等额外节点，不要在 fn 内自行把 origin ReparentTo 到别处，以免顺序被再次
// 改变）。控件还会在返回节点外包一层不添加视觉样式的库容器，仅承担与原行 /
// 卡片同款 300ms 退场动画，避免包装层丢失 ForStore 退场（该外层不设 Enter，
// 入场仍由 origin 自己播放，不叠加淡入 / 折叠）。返回零值 ui.Element 时回落
// 原样 origin（不建包装、不建退场外层）；fn 为 nil / 未调用本选项时整条路径与
// 旧版逐字节一致，不做额外构建。
//
// 包装只发生一次：文件 Status / Percent / Error 变化时，origin 内既有的
// ForStore 行身份、焦点、300ms 入场 / 退场动画与 Percent 动画继续原地更新，
// 控件不会重新调用 fn，也不会重建包装层或重播入场。因此 fn 收到的 file / files
// 是首次构建时的快照；需要随状态变化的内容请保留 origin 内建部分，或在包装层
// 自行监听信号。删除文件后该行（含包装标记 / 额外节点）随原退场动画淡出；之后
// 新出现的文件（或列表键变化）会再次调用 fn，并收到当时最新的 files（不含已
// 删除项）。
//
// 包装只作用于实际显示的文件列表 / 图片卡片文件格：UploadShowUploadList(false)
// 时不构建行、不调用 fn，也不为包装做额外工作；UploadDisabled、UploadDone /
// UploadUploading / UploadError、UploadShowRemoveIcon 与预览 / 下载 / 移除
// 选项的全部既有状态与优先级不变。origin 内的按钮仍可聚焦、Tab、Enter / Space
// 激活、悬停显形并触发原回调；包装容器及额外节点的样式、交互与无障碍语义由
// 调用方负责，请不要在包装层重复提供 origin 已有的动作。
//
// 与上游差异：上游 itemRender 为 React 节点并附 actions 对象（download /
// preview / remove 回调）与完整 fileList；本地只做包装式，不提供 actions 对象，
// 不支持替换式 itemRender，fn 只在行构建时调用一次而非每次渲染，files 是只读
// 值切片快照。UploadShowUploadList 对象形式、customRequest、actions 对象仍不
// 支持；每文件额外内容用独立的 UploadListExtra（属于 origin 内部行内容，先构建
// 完整 origin 再由本选项包装，互不改写）。最后一次调用本选项生效；传 nil 等同
// 不启用。
func UploadItemRender(fn func(origin ui.Element, file UploadFile, files []UploadFile) ui.Element) UploadOption {
	return func(c *uploadConfig) { c.itemRender = fn }
}

// UploadListExtra 为文本文件列表的每个文件行追加额外内容（对应 antd
// showUploadList.extra 的每文件函数形态；本地独立选项，不提供 showUploadList
// 对象整体）。
//
// fn 仅在文本列表行内容构建时调用，参数是该行当前的 UploadFile：文件首次进入
// 列表并构建行时调用一次；Status / Percent / Error 等变化使行内容重建时会再次
// 调用并传入当时的文件（与行内建名称 / 进度 / 错误文案 / 操作按钮的 ForStore +
// ui.Dynamic 重建一致），因此 extra 可以读取当前状态与进度。行的外层身份、
// 300ms 入场 / 退场动画、行级 hover 不重建、不重播，Percent 进度补间继续由原
// 动画驱动。若希望 Percent 更新时不重建自己的节点/保留内部状态，请使用调用方
// 持有的 Signal / Store 或把状态放在节点之外，不要依赖 extra 节点身份。
//
// 仅文本列表行调用：UploadPictureCard 图片卡片不调用、不渲染此内容；
// UploadShowUploadList(false) 不构建行、不调用；空列表无调用，首次添加或删除
// 后的新行按实际显示文件调用。UploadDisabled 时行仍显示并照常调用（disabled
// 只禁用上传入口与内建操作，不替调用方禁用 extra 里的自定义控件）。
//
// fn 应在当前行内容作用域内构建并返回一个有效 ui.Element；返回有效节点时控件
// 将它紧接在文件名之后、预览 / 下载 / 移除操作按钮之前（对齐上游
// list-item-name 内紧跟 file.name 的 inline extra）；Done 与 UploadUploading /
// UploadError 三种行统一把「文件名 + extra」放进一个占满剩余宽度的名称行
// （t.Space(1) 间距）：文件名本身不 Grow，短文件名时 extra 紧邻文件名（不会
// 被推到行尾 / 操作区前）；名称行整体 Grow（Done）/ Width(Fill)（上传中 / 失败）
// 占满剩余宽度，使操作区仍靠右；长文件名时名称 shrink + 单行省略（SingleLine），
// extra 固定 Shrink(0) 保持完整可见，不会被裁掉或挤走；进度条 / 错误文案仍在
// 名称行下方。extra 是独立节点，不并入文件名字符串或行的朗读名（除非调用方
// 自己在 extra 内写入文本）；若 extra 内含可交互控件，它按行内 DOM 顺序位于
// 文件名之后、内建操作按钮之前进入 Tab 顺序，点击 / Enter / Space 按最内层
// 命中的控件处理，不触发内建预览 / 下载 / 移除 / OnChange（回调由调用方负责，
// 请不要在 extra 中重复内建动作）。返回零值 ui.Element（或节点无效）时不建额外
// 节点、不改变旧行布局与像素；fn 为 nil / 未调用本选项时完全不调用、不建任何
// 节点，旧路径零变化。同一选项最后调用生效，后传 nil 可禁用。
//
// 与 UploadItemRender 可共存且互不改写：extra 属于 origin 内部行内容（在名称
// 之后操作之前），先构建完整 origin（含 extra），再由 UploadItemRender 包装
// origin；包装层的 ReparentTo / 退场外层不改变 extra 的位置、焦点或回调。
//
// 与上游差异：上游 extra 是 showUploadList 对象字段（可为静态 ReactNode 或
// (file)=>ReactNode），挂在文件名的 span 内并会进入卡片；本地仅提供每文件函数
// 形态、仅用于文本列表行，额外节点作为行弹性布局中的独立项（仍位于名称后、
// 操作前）。showUploadList 对象整体、按文件函数形态的 show*Icon、customRequest、
// actions 对象等仍不支持。
func UploadListExtra(fn func(file UploadFile) ui.Element) UploadOption {
	return func(c *uploadConfig) { c.listExtra = fn }
}

// UploadIconRender 自定义文本列表行 / 图片卡片文件格的图标（antd iconRender；
// 本地签名用 pictureCard bool 区分槽位：文本列表行为 false，UploadPictureCard
// 图片卡片为 true。上游第二参为 listType 字符串，本地无 picture / picture-circle
// 独立 listType，只区分两槽）。
//
// 未调用 / nil fn：不调用、不建包装，两槽旧默认 File 图标（文本行
// Done/Uploading 为 TextMuted、Error 为 Danger，尺寸 t.Space(4)；图片卡片
// Done/Uploading 为 Accent、Error 为 Danger，尺寸 internal.Rem(t, 2.14)）与旧
// 画面、位置、像素完全不变。fn 在同一图标槽的 ui.Dynamic 内容构建时按当前文件
// 调用，传入当前 store.Peek() 的 UploadFile 与是否图片卡片；Percent / Status /
// Error 变化重建该行内容时会再次调用，不承诺只调一次，也不保证自定义节点身份
// 稳定（不要在多次调用之间依赖节点身份或内部状态；需要跨更新状态请使用调用方
// 持有的 Signal / Store）。空列表不调用；UploadShowUploadList(false) 不构建行，
// 不调用。UploadDisabled 时文件行 / 卡片仍显示，fn 仍调用且自定义图标照常渲染
// —— disabled 只禁用上传入口与内建操作，不禁用调用方的图标内容。
//
// fn 应在当前图标槽作用域内构建并返回有效 ui.Element：有效节点直接取代默认
// 图标，控件不套默认尺寸 / 颜色（Accent / Danger / Muted），请调用方自行 Style；
// 若返回元素未设尺寸 / 颜色则按 MyGo 元素默认呈现。返回零值 ui.Element 或无效
// 节点时回落上述对应槽 / 状态的默认 File 图标（颜色、尺寸、位置与旧默认一致）。
// 图标槽本身不新增按钮、焦点停靠点、朗读名或额外包装节点；若 fn 返回可交互
// 节点，其焦点、命中与无障碍语义由调用方负责（属自定义内容，不属内建操作）。
// 行布局、名称、UploadListExtra、进度 / 错误文案、预览 / 下载 / 移除按钮、
// OnRemove / OnChange 与 300ms 入场 / 退场 / Percent 动画均不改变。
//
// 与 UploadItemRender / UploadListExtra 共存：icon 属 origin 内部图标槽，
// extra 仍在名称后、操作前，itemRender 仍包整行；包装层的 ReparentTo / 退场
// 外层不改变图标位置或回调。UploadRemoveIcon / UploadPreviewIcon /
// UploadDownloadIcon 只换操作按钮图标，不影响本图标槽。同一选项最后调用生效，
// 后传 nil 可禁用并恢复旧默认图标。
//
// 与上游差异：上游 iconRender 第二参为 listType 字符串且可返回 ReactNode；
// 本地只传 pictureCard bool，仅文本列表行与 UploadPictureCard 两槽；本地
// Uploading 文本行默认图标仍是 File（上游为 LoadingOutlined），以保持旧像素。
func UploadIconRender(fn func(file UploadFile, pictureCard bool) ui.Element) UploadOption {
	return func(c *uploadConfig) { c.iconRender = fn }
}

// Upload 上传控件（antd Upload）。files 为文件列表信号（antd fileList），由
// 调用方持有：预置初始值直接给信号初值，用户增删文件时控件写回信号。点击
// 拖放区打开系统文件对话框；接受从系统拖入的文件；每项可移除：
//
//	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
//	ant.Upload(files, ant.UploadMultiple(), ant.UploadOnChange(func(fs []ant.UploadFile) { ... }))
//
// 文件状态用 UploadFile.Status / Percent / Error 表达（antd file.status）：
// UploadUploading 在行内显示进度条与百分比，UploadError 显示错误文案与
// Danger 态并常显移除按钮；UploadDisabled 禁用全部交互。这些状态由调用方
// 写入 files 信号（控件不自行推进进度）。
//
// 文件列表行与图片卡片可带预览 / 下载操作（antd onPreview / onDownload）：
// 传 UploadOnPreview / UploadOnDownload 后，完成态列表行自左向右显示「预览
// 眼睛、下载、移除」操作区（错误态只显示预览与移除，下载仅完成态）；上传中
// 不显示预览 / 下载。操作按钮平时透明、悬停所在行或键盘聚焦时显现，仍可
// Tab 到达；回调收到点击当时的 UploadFile，不改变列表、不触发 UploadOnChange。
// 图片卡片传 UploadOnPreview 后，点击卡片本体（缩略图区域）或眼睛按钮预览，
// 悬停 / 聚焦时在卡片底部操作行显示预览、下载与移除图标；只传下载回调则保
// 留卡片本体点击移除的旧行为，并提供下载 / 移除按钮。未传回调时列表与卡片
// 的画面、点击命中与旧版本完全一致；默认不渲染预览 / 下载按钮（上游
// showPreviewIcon 默认 true，但本地没有 URL / 缩略图，见 UploadOnPreview）。
// UploadDisabled 时所有操作按钮都不渲染且不触发。
//
// 移除入口默认始终显示；UploadShowRemoveIcon(false) 可显式隐藏列表行与图片卡片
// 操作行的移除图标（不占位、不可聚焦/点击，不触发 UploadOnRemove；文件仍保留），
// UploadShowRemoveIcon(true) 恢复默认。UploadRemoveIcon / UploadPreviewIcon /
// UploadDownloadIcon 可用 SVG 源码替换对应按钮图标（空串/非法 SVG 回落内置
// Close / Eye / Download），按钮位置、尺寸、朗读名、颜色、焦点与点击/键盘行为
// 不变；图标只在对应按钮实际显示时生效。
//
// 文本列表行可用 UploadListExtra 在每个文件的名字后、操作按钮前追加额外内容
// （图片卡片不调用 / 不渲染；零值返回回落旧行布局；与 UploadItemRender 包装
// 可共存、extra 属于 origin 内部）。未传 / nil 时旧画面与像素零变化。
//
// 文本列表行 / 图片卡片文件格的图标可用 UploadIconRender 按当前文件与是否图片
// 卡片自定义：返回有效节点直接替换默认 File（不套默认颜色 / 尺寸），零值 /
// 无效节点回落该槽 / 状态的旧默认图标；不新增按钮 / 焦点 / 读屏节点。未传 /
// nil 时旧图标调用与像素零变化。
//
// 添加前校验、删除前确认与列表显隐：UploadBeforeUpload 在加入前同步否决
// （false 不加入，经 UploadOnReject 报告）；UploadOnRemove 在删除前同步确认
// （false 取消移除）；UploadShowUploadList(false) 隐藏文件列表 / 图片卡片文件
// 格但保留上传入口。三者默认不传时与旧版本的画面、行为、动效与像素一致。
//
// 与 v1 的差异：files 绑定由 *[]UploadFile 改为 *ui.Signal[[]UploadFile]
// （切片不可比较，请用 ui.NewSignalFunc 创建；相等函数可用 slices.Equal 或
// nil）。列表用 ui.For 按 uploadKey 键增量渲染（Path 优先，空 Path 回退
// 到 Name，见 uploadKey），文件拖入高亮用 s.When 绑定 OnFileDragOver 写入
// 的信号，不再每帧轮询 Hovered / FileDragOver / DropData。
func Upload(files *ui.Signal[[]UploadFile], opts ...UploadOption) ui.Element {
	c := ui.Current()
	cfg := &uploadConfig{hint: loc().UploadHint}
	for _, o := range opts {
		if o != nil {
			o(cfg)
		}
	}
	t := ui.Untrack(c.Theme)
	removeSVG := uploadActionIconSVG(cfg.removeIconSVG, Close)
	previewSVG := uploadActionIconSVG(cfg.previewIconSVG, Eye)
	downloadSVG := uploadActionIconSVG(cfg.downloadIconSVG, Download)

	host := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))

	host.Children(func() {
		if cfg.picture {
			// 图片卡片：方形格子 + 末尾「+」格。
			grid := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Wrap(true))
			grid.Children(func() {
				// UploadShowUploadList(false)：不构建文件格，只保留末尾「+」格。
				// 条件在构建期决定，隐藏时文件格不占布局也不进入无障碍树。
				if cfg.showUploadListShown() {
					// ForStore 保持同 key 行的身份：Percent 变化只更新行内绑定，
					// 不再把整格/整行重建并重播 Enter（此前 ui.For 会重建行）。
					ui.ForStore(files, uploadKey, func(store *ui.Store[UploadFile]) {
						// 悬停时显示「移除」文字或操作按钮，并把描边转为主色（antd
						// picture-card 的 mask 提示）；用行内信号跟随悬停，避免每帧轮询
						// Hovered()。
						// 状态行固定预留一行高度，hover 只改透明度，不再造成内容上移。
						hovered := ui.NewSignal(false)
						// 卡片本体键盘聚焦：与悬停、操作按钮聚焦并列，任一为真时底部
						// 操作行显现；只给有新增操作入口的卡片挂 OnFocus，旧卡片/禁用
						// 卡片不接，保持原样。
						cardFocus := ui.NewSignal(false)
						// 新增的预览 / 下载 / 移除图标按钮的聚焦态：任一聚焦时整行操作
						// 按钮显现（与列表行一致），保证键盘 Tab 到透明按钮时可见。
						previewFocused := ui.NewSignal(false)
						downloadFocused := ui.NewSignal(false)
						removeFocused := ui.NewSignal(false)
						// 操作图标颜色沿用列表行：默认 TextMuted，错误态 Danger，300ms
						// EaseCSS 过渡；只在配置了新回调时使用，不改变旧卡片。
						actionColor := ui.AnimateColorTo(func() s.Color {
							if store.Get().Status == UploadError {
								return s.Palette.Danger
							}
							return s.Palette.TextMuted
						}, uploadHoverColorMotion)
						// 有新增操作入口（回调非 nil 且未显式关闭，且未禁用）时，卡片
						// 结构改为 wrapper（悬停/进出场动画）+ 内层 ButtonBase 卡片本体
						// + 平级操作按钮层：MyGo 把按钮的子节点按 presentational 处理，
						// 操作按钮若嵌在卡片 ButtonBase 内就不进入无障碍树，键盘也
						// 无法单独聚焦；平级后每个按钮各自可读、可 Tab、可命中。
						hasNewActions := !cfg.disabled && (cfg.previewIconShown() || cfg.downloadIconShown())
						// 卡片本体是否可交互按当前文件状态决定：默认 / 显式 true 的
						// 移除入口始终可点（含上传中旧路径）；隐藏移除时只有
						// Done/Error 且配置了预览回调才把本体作为预览按钮；上传中
						// 或没有可用动作时本体为纯展示 Box（不可聚焦/无按钮语义/
						// 点击无动作）。Disabled 仍保留旧 Disabled ButtonBase。
						cardBodyInteractive := func(f UploadFile) bool {
							if cfg.disabled {
								return true
							}
							if cfg.removeIconShown() {
								return true
							}
							return cfg.previewIconShown() && f.Status != UploadUploading
						}
						// 卡片当前是否有可用动作（用于 hover 描边提示）：移除入口
						// 显示时始终有；隐藏时 Done/Error 的预览或 Done 的下载才
						// 算有动作（上传中不显示操作行，不再给出可交互提示）。
						cardActionable := func(f UploadFile) bool {
							if cfg.disabled {
								return false
							}
							return cfg.removeIconShown() ||
								(cfg.previewIconShown() && f.Status != UploadUploading) ||
								(cfg.downloadIconShown() && f.Status == UploadDone)
						}
						baseAttrs := []s.Attr{
							s.Width(t.Space(26)),
							s.Height(t.Space(26)),
							s.Radius(internal.ControlRadius(t, Large)),
							s.BorderWidth(1),
							// 边框颜色/虚线由下面的覆盖层绘制（要有独立的 Colors 过渡，
							// 不能占用本 cell 的 EaseInOutCirc Enter/Exit Transition）。
							s.BorderColor(s.Transparent),
							s.Background(s.Palette.Surface),
							s.Align(s.Center),
							s.Justify(s.Center),
						}
						cellAttrs := append([]s.Attr{}, baseAttrs...)
						if !hasNewActions {
							// antd picture-card 增删：300ms EaseInOutCirc 的 size/opacity
							// （upload/style/motion.js:26-39 的 animate-inline）。
							cellAttrs = append(cellAttrs,
								ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Opacity: true, Size: true}),
								s.Enter(s.Collapse(true), s.Opacity(0)),
								s.Exit(s.Collapse(true), s.Opacity(0)),
							)
						}
						buildCell := func() ui.Element {
							f0 := store.Peek()
							cellInteractive := cardBodyInteractive(f0)
							var cell ui.Element
							if cellInteractive {
								cell = ui.ButtonBase().Style(cellAttrs...)
								cell.Label(func() string {
									f := store.Get()
									// 存在可用的预览入口时，卡片本体的主点击是预览而不是移除
									// （antd 点击缩略图预览）；朗读名用文件名，具体操作由平级
									// 的眼睛 / 下载 / 移除按钮给出，避免与眼睛按钮重名。移除
									// 被显式隐藏时卡片本体也不再用移除朗读名。
									if cfg.disabled || (cfg.previewIconShown() && f.Status != UploadUploading) || !cfg.removeIconShown() {
										return f.Name
									}
									return sprintf(loc().UploadRemoveFormat, f.Name)
								})
							} else {
								cell = ui.Box().Style(cellAttrs...)
							}
							if !hasNewActions {
								cell.OnHover(func(in bool) { hovered.Set(in) })
							}
							if hasNewActions {
								// 卡片本体 Tab / 点击聚焦时也显示底部操作行（godoc
								// 「悬停 / 聚焦」）；失焦交给操作按钮的聚焦信号继续
								// 维持显示，两者都不再聚焦时才恢复透明。
								cell.OnFocus(func(in bool) { cardFocus.Set(in) })
							}
							cell.Children(func() {
								ui.Dynamic(func() {
									f := store.Get()
									isErr := f.Status == UploadError
									bodyAttrs := []s.Attr{s.Align(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(1))}
									if hasNewActions && f.Status != UploadUploading {
										// 操作按钮是卡片底部覆盖层：给内容留出底部内边距，
										// 避免文件名 / 错误文案被操作行压住。
										bodyAttrs = append(bodyAttrs, s.PaddingBottom(t.Space(6)))
									}
									body := ui.Column().Style(bodyAttrs...)
									body.Children(func() {
										iconColor := s.Palette.Accent
										if isErr {
											iconColor = s.Palette.Danger
										}
										// antd 缩略图图标 30px 主色（或调用方 UploadIconRender）。
										uploadIconSlot(cfg, store.Peek(), true, iconColor, internal.Rem(t, 2.14))
										nameColor := s.Palette.TextMuted
										if isErr {
											nameColor = s.Palette.Danger
										}
										ui.Text(trimName(f.Name, 7)).Style(s.TextColor(nameColor), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
										switch f.Status {
										case UploadUploading:
											ui.Text(fmt.Sprintf("%d%%", clampPercent(f.Percent))).Style(s.TextColor(s.Palette.Accent), s.FontSize(internal.FontText(t, 0.78)), s.SingleLine(true))
										case UploadError:
											msg := f.Error
											if msg == "" {
												msg = loc().UploadError
											}
											ui.Text(trimName(msg, 9)).Style(s.TextColor(s.Palette.Danger), s.FontSize(internal.FontText(t, 0.78)), s.SingleLine(true))
										}
										// 旧占位：没有新增操作入口时，Done 状态固定占位
										// 「点击移除」文字（hover 只改透明度）。有新增操作
										// 时底部改为平级操作覆盖层，不再渲染该文字。
										// 禁用卡片沿用旧画面：即使显式隐藏移除，旧卡片
										// 本来就不可交互，保留其隐形的旧占位布局不变。
										if !hasNewActions && (cfg.disabled || cfg.removeIconShown()) && f.Status == UploadDone {
											ui.Text(loc().UploadRemove).Style(
												s.TextColor(s.Palette.Danger),
												s.FontSize(internal.FontText(t, 0.78)),
												s.SingleLine(true),
												s.Opacity(func() float32 {
													if hovered.Get() {
														return 1
													}
													return 0
												}),
												// antd picture.js:162-170：actions 容器 transition: all 300ms，
												// hover 时 opacity 0→1；文字占位固定、仅透明度渐变。
												ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true}),
											)
										}
									})
								})
								// 已选 picture-card 文件格的描边：antd picture.js:103
								// border-color 300ms。覆盖层覆盖 cell 的透明 1px 边框，
								// 独立 Colors 过渡不和 cell 的 Enter/Exit Transition 冲突。
								// 状态驱动态：错误红实线、上传中虚线、其余灰实线；
								// 错误行不挂主色 hover，hover 色为 colorPrimary。
								ui.Box().Style(
									s.Position(s.Absolute),
									s.Left(-internal.LineWidth), s.Top(-internal.LineWidth),
									s.Right(-internal.LineWidth), s.Bottom(-internal.LineWidth),
									s.Radius(internal.ControlRadius(t, Large)),
									s.BorderWidth(1),
									s.Dynamic(func() s.Attr {
										f := store.Get()
										bc, bs := s.Palette.Border, s.Solid
										switch f.Status {
										case UploadError:
											bc = s.Palette.Danger
										case UploadUploading:
											bs = s.Dashed
										}
										if !cfg.disabled && cardActionable(f) && f.Status != UploadError && hovered.Get() {
											bc = s.Palette.Accent
										}
										return s.Of(s.BorderColor(bc), s.BorderStyle(bs))
									}),
									ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
								).PassThrough(true)
							})
							if cellInteractive && !cfg.disabled {
								cell.OnClick(func() {
									f := store.Peek()
									// 配置了可用的预览入口时，卡片本体主点击走预览（antd
									// 点击缩略图预览）；只配下载 / 无回调时保留旧移除行为。
									if cfg.previewIconShown() && f.Status != UploadUploading {
										cfg.onPreview(f)
										return
									}
									if cfg.removeIconShown() {
										removeUploadFileChecked(cfg, files, f)
									}
								})
							}
							if cellInteractive {
								cell.Disabled(cfg.disabled)
							}
							return cell
						}
						if !hasNewActions {
							cell := buildCell()
							uploadItemRenderElement(cfg, cell, store, files,
								ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Opacity: true, Size: true})
							return
						}
						// 新操作模式：wrapper 承担悬停状态与进出场动画；卡片本体和
						// 底部操作覆盖层是兄弟节点，操作按钮才能进入无障碍树。
						card := ui.Box().Style(
							s.Width(t.Space(26)),
							s.Height(t.Space(26)),
							s.Position(s.Relative),
							ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Opacity: true, Size: true}),
							s.Enter(s.Collapse(true), s.Opacity(0)),
							s.Exit(s.Collapse(true), s.Opacity(0)),
						)
						card.OnHover(func(in bool) { hovered.Set(in) })
						card.Children(func() {
							// 预览回调存在且移除被隐藏：卡片本体的可交互性随状态在
							// 纯展示 Box（Uploading）与可预览 ButtonBase（Done /
							// Error）之间切换，需要随存储状态重建；默认 / 显式
							// true / 仅移除 / 仅下载等路径仍一次性构建，保持旧节点
							// 身份与焦点（Round 10）。
							if cfg.previewIconShown() && !cfg.removeIconShown() && !cfg.disabled {
								ui.Dynamic(func() {
									_ = store.Get()
									buildCell()
								})
							} else {
								buildCell()
							}
							ui.Dynamic(func() {
								f := store.Get()
								// 上传中不显示操作（antd picture-card 的 actions 在
								// uploading 隐藏）；错误态只显示预览 + 移除，下载仅 Done。
								if f.Status == UploadUploading {
									return
								}
								showPreview := cfg.previewIconShown()
								showDownload := cfg.downloadIconShown() && f.Status == UploadDone
								if !showPreview && !showDownload {
									return
								}
								actionOpacity := func() float32 {
									if hovered.Get() || cardFocus.Get() || previewFocused.Get() || downloadFocused.Get() || removeFocused.Get() {
										return 1
									}
									return 0
								}
								actions := ui.Row().Style(
									s.Position(s.Absolute),
									s.Left(0), s.Right(0), s.Bottom(t.Space(1)),
									s.Gap(t.Space(1)),
									s.Align(s.Center),
									s.Justify(s.Center),
								)
								actions.Children(func() {
									if showPreview {
										uploadIconAction(t, previewSVG, uploadPreviewLabel(f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											internal.FillSecondary(t),
											func(in bool) { previewFocused.Set(in) },
											func() { cfg.onPreview(store.Peek()) })
									}
									if showDownload {
										uploadIconAction(t, downloadSVG, uploadDownloadLabel(f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											internal.FillSecondary(t),
											func(in bool) { downloadFocused.Set(in) },
											func() { cfg.onDownload(store.Peek()) })
									}
									if cfg.removeIconShown() {
										uploadIconAction(t, removeSVG, sprintf(loc().UploadRemoveFormat, f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											t.Danger.Mix(t.Surface, 0.86),
											func(in bool) { removeFocused.Set(in) },
											func() {
												removeUploadFileChecked(cfg, files, store.Peek())
											})
									}
								})
							})
						})
						uploadItemRenderElement(cfg, card, store, files,
							ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc}, Opacity: true, Size: true})
					})
				}
				// antd picture-card 上传格：1px 虚线描边 + colorFillAlter 底、主色上传图标。
				addAttrs := []s.Attr{
					s.Width(t.Space(26)),
					s.Height(t.Space(26)),
					s.Radius(internal.ControlRadius(t, Large)),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.BorderStyle(s.Dashed),
					s.Background(internal.FillAlter(t)),
					ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
					s.Align(s.Center),
					s.Justify(s.Center),
				}
				if !cfg.disabled {
					addAttrs = append(addAttrs, s.Hover(s.BorderColor(s.Palette.Accent)))
				}
				add := ui.ButtonBase().Style(addAttrs...).Label(loc().UploadClick)
				add.Children(func() {
					body := ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(1)))
					body.Children(func() {
						Icon(IconUpload, IconSizeDIP(t.Space(7.5)), IconColor(s.Palette.Accent))
						ui.Text(loc().UploadText).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.FontText(t, 0.86)))
					})
				})
				add.OnClick(func() {
					if !cfg.disabled {
						openDialog(cfg, files)
					}
				})
				// 达到数量上限后隐藏上传格（antd picture-card 行为）：不再弹出
				// 文件对话框、也不接收拖放新增；禁用态保留置灰的上传格（antd
				// disabled）。
				add.Hidden(func() bool {
					return !cfg.disabled && cfg.maxCount > 0 && len(files.Get()) >= cfg.maxCount
				})
				add.Disabled(cfg.disabled)
			})
			return
		}

		// 拖放区：ButtonBase 提供点击，同时是原生拖放目的地。
		// 文件拖入时边框与底色切换为品牌色（OnFileDragOver 写入信号，样式响应）。
		dragOver := ui.NewSignal(false)
		// locked：禁用，或达到 UploadMaxCount。达到上限后拖放区进入禁用观感
		// （不再响应点击 / 悬停、不进入焦点、读屏报告 disabled），避免“看似还能
		// 上传、点了没反应”。
		locked := func() bool {
			return cfg.disabled || (cfg.maxCount > 0 && len(files.Get()) >= cfg.maxCount)
		}
		zoneRadius := internal.ControlRadius(t, Large)
		zone := ui.ButtonBase().Style(
			s.Width(s.Fill),
			s.MinHeight(t.Space(24)),
			s.Padding(t.Space(6)),
			s.Radius(zoneRadius),
			s.Justify(s.Center),
			s.Align(s.Center),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.BorderStyle(s.Dashed),
			s.Background(internal.FillAlter(t)),
			// antd Dragger 悬停描边 colorPrimaryHover；禁用 / 已满时不应用 hover。
			// border-color 300ms（dragger.js:18），Colors 也会补 dragOver 的背景/描边。
			s.When(func() bool { return !locked() }, s.Hover(s.BorderColor(HoverColor(t, t.Accent)))),
			ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true}),
			s.When(dragOver,
				s.Background(BgColor(t, t.Accent)),
				s.BorderColor(s.Palette.Accent),
				s.BorderStyle(s.Solid),
			),
		)
		// antd upload/style/dragger.js:22-30 的焦点规则在 `.ant-upload-btn`
		// （rc-upload AjaxUploader 渲染的内层 role=button），不是外层的
		// .ant-upload-drag 边框盒：内层按钮 border box 缩进外层1px，直接
		// `outline: 3px solid colorPrimaryBorder` 且未设 offset（CSS 默认0），
		// 环从外层 bounds 外2px起贴住边框。MyGo ButtonBase 自动环默认 offset1
		// 画到外4px并留1px白缝；关闭自动环，给内缩1px的按钮盒设 offset0 自绘。
		zone.FocusRing(false).FocusRingOffset(0).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if zone.FocusVisible() {
				p.FocusRing(ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}, zoneRadius)
			}
		})
		zone.OnFileDragOver(func(over bool) {
			if locked() {
				dragOver.Set(false)
				return
			}
			dragOver.Set(over)
		})
		zone.OnFileDrop(func(paths []string) {
			dragOver.Set(false)
			if cfg.disabled || len(paths) == 0 {
				return
			}
			changed, rejected := addPaths(cfg, files, paths)
			if changed {
				fireUpload(cfg, files)
			}
			fireReject(cfg, rejected)
		})
		zone.Children(func() {
			body := ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.Center))
			body.Children(func() {
				Icon(IconUpload, IconSizeDIP(t.Space(12)), IconColor(s.Palette.Accent)) // antd 拖放图标 48px 主色
				ui.Text(cfg.hint).Style(s.TextColor(s.Palette.Text), s.FontSize(internal.ControlFont(t, Large)))
				if cfg.accept != "" {
					ui.Text(sprintf(loc().UploadAcceptFormat, cfg.accept)).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(t.FontSize))
				}
			})
		})
		// 点击打开系统文件对话框（阻塞至对话框关闭）。
		zone.OnClick(func() {
			if !cfg.disabled {
				openDialog(cfg, files)
			}
		})
		// 禁用 / 已满：不进入焦点、不接受输入、读屏报告 disabled；用 MyGo 的
		// DisabledOpacity 统一置灰（不再单独画禁用色，避免叠两层）。
		zone.Disabled(locked)

		// 文件列表：按 uploadKey 键增量渲染（Path 优先，空 Path 回退 Name）。
		// UploadShowUploadList(false)：不构建列表行，拖放区下方不留空白 / 分隔。
		if cfg.showUploadListShown() {
			ui.ForStore(files, uploadKey, func(store *ui.Store[UploadFile]) {
				// 行悬停 / 移除按钮聚焦：浅灰底；移除按钮平时 opacity 0（视觉隐藏但
				// 仍可聚焦、可被读屏定位），悬停该行或键盘聚焦到它时显现——不能按
				// 悬停状态把按钮设成 Disabled，否则键盘用户永远 Tab 不到、删不掉文件。
				hovered := ui.NewSignal(false)
				focused := ui.NewSignal(false)
				// 新增预览 / 下载按钮各自的聚焦态：任一操作按钮聚焦时整组操作显现
				// （与旧移除按钮的聚焦显形同一视觉规则）。
				previewFocused := ui.NewSignal(false)
				downloadFocused := ui.NewSignal(false)
				// antd upload/style/list.js:49-51/85-89：操作区 icon color
				// actionsColor（colorIcon）→ error 态 colorError，transition all
				// 300ms。Close Icon 位于随 Status 重建的 ui.Dynamic 内，所以把颜色
				// 做成在 ForStore 行作用域里的持久 AnimatedColor，由子 Icon 用
				// TextColor 绑定读取，在重建前后继续同一条补间。
				actionColor := ui.AnimateColorTo(func() s.Color {
					if store.Get().Status == UploadError {
						return s.Palette.Danger
					}
					return s.Palette.TextMuted
				}, uploadHoverColorMotion)
				// 进度条宽度：Percent 变化时保留同一 Animated，300ms EaseInOutCirc
				// 移动（antd Progress 轨道过渡）；初值直接到位，不播入场。
				initialPct := clampPercent(store.Peek().Percent)
				pctAnim := ui.NewAnimated(float32(initialPct), ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseInOutCirc})
				ui.Watch(func() int {
					return clampPercent(store.Get().Percent)
				}, func(next, _ int) {
					pctAnim.Set(float32(next))
				})
				rowAttrs := []s.Attr{
					s.Width(s.Fill),
					s.Gap(t.Space(2)),
					s.Align(s.Center),
					s.Padding(t.Space(1), t.Space(2)),
					s.Radius(t.Radius * 0.67),
					// antd Upload 列表项增删：opacity/height 300ms（upload/style/list.js:95）。
					// antd list.js:27：background-color 300ms；同一行 Enter/Exit 的
					// opacity/height 也是 300ms EaseCSS，Colors 合并进同一条 Transition。
					ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true, Size: true, Colors: true}),
					s.Enter(s.Collapse(true), s.Opacity(0)),
					s.Exit(s.Collapse(true), s.Opacity(0)),
					// antd upload/style/list.js:37：文件名 `transition: all 300ms`。
					// 文件名由下面的 ui.Dynamic 随 Status 重建，子 Text 无法自己
					// 保留过渡；把颜色放在持久的行上，让新 Text 继承正在补间的
					// 行文字色（Colors 已在上面的 300ms Transition 里）。
					s.TextColor(func() s.Color {
						f := store.Get()
						if f.Status == UploadError {
							return s.Palette.Danger
						}
						if cfg.disabled {
							return internal.TextDisabled(t)
						}
						return s.Palette.Text
					}),
				}
				if !cfg.disabled {
					rowAttrs = append(rowAttrs, s.Hover(s.Background(s.Palette.SurfaceHover)))
				}
				row := ui.Row().Style(rowAttrs...)
				row.OnHover(func(in bool) { hovered.Set(in) })
				row.Children(func() {
					ui.Dynamic(func() {
						f := store.Get()
						isErr := f.Status == UploadError
						iconColor := s.Palette.TextMuted
						if isErr {
							iconColor = s.Palette.Danger
						}
						uploadIconSlot(cfg, store.Peek(), false, iconColor, t.Space(4))
						if f.Status == UploadDone {
							// 名称占满剩余宽度，操作按钮靠右（antd .ant-upload-list-item-actions）。
							uploadListExtraDoneNameLine(t, cfg, f)
						} else {
							// 上传中 / 失败：名称下方一行进度条（或错误文案），antd 的
							// list-item-progress 位置。
							content := ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5)), s.Align(s.Start))
							content.Children(func() {
								uploadListExtraStatusNameLine(t, cfg, f)
								if f.Status == UploadUploading {
									pct := clampPercent(f.Percent)
									bar := ui.Row().Style(
										s.Width(s.Fill),
										s.Height(t.Space(0.75)),
										s.Radius(t.Space(0.375)),
										s.Background(internal.FillSecondary(t)),
									)
									bar.Children(func() {
										ui.Box().Style(
											s.Width(func() float32 {
												return bar.Size().Get().Width * pctAnim.Get() / 100
											}),
											s.Height(s.Fill),
											s.Radius(t.Space(0.375)),
											s.Background(s.Palette.Accent),
										).Children(func() {})
									})
									ui.Text(fmt.Sprintf("%d%%", pct)).Style(s.TextColor(internal.TextTertiary(t)), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
								} else {
									msg := f.Error
									if msg == "" {
										msg = loc().UploadError
									}
									ui.Text(msg).Style(s.TextColor(s.Palette.Danger), s.FontSize(internal.FontText(t, 0.86)), s.SingleLine(true))
								}
							})
						}
						if !cfg.disabled {
							showPreview := cfg.previewIconShown() && f.Status != UploadUploading
							showDownload := cfg.downloadIconShown() && f.Status == UploadDone
							showRemove := cfg.removeIconShown()
							if !showPreview && !showDownload {
								// 旧默认：没有新增操作入口时，保持原样的单个移除按钮
								// （节点、尺寸、hover 色、聚焦显形都不变）。
								if showRemove {
									x := ui.ButtonBase().Style(
										s.Width(t.Space(5)),
										s.Height(t.Space(5)),
										s.Radius(t.Radius*0.67),
										s.Align(s.Center),
										s.Justify(s.Center),
										s.Opacity(func() float32 {
											if isErr || hovered.Get() || focused.Get() {
												return 1
											}
											return 0
										}),
										s.Hover(s.Background(t.Danger.Mix(t.Surface, 0.86))),
									).Label(sprintf(loc().UploadRemoveFormat, f.Name))
									x.OnFocus(func(in bool) { focused.Set(in) })
									x.Children(func() {
										Icon(removeSVG, IconSizeDIP(t.Space(2.5))).Style(s.TextColor(func() s.Color { return actionColor.Get() }))
									})
									x.OnClick(func() {
										removeUploadFileChecked(cfg, files, store.Peek())
									})
								}
							} else {
								// 新增操作区：预览眼睛 → 下载 → 移除（antd 操作顺序），
								// 图标按钮 20×20，与旧移除按钮同尺寸；平时透明、悬停
								// 行或任一按钮聚焦时显现，Error 态常显（antd list.js:89）。
								actionOpacity := func() float32 {
									if isErr || hovered.Get() || focused.Get() || previewFocused.Get() || downloadFocused.Get() {
										return 1
									}
									return 0
								}
								actions := ui.Row().Style(
									s.Gap(t.Space(1)),
									s.Align(s.Center),
									s.Justify(s.End),
								)
								actions.Children(func() {
									if showPreview {
										uploadIconAction(t, previewSVG, uploadPreviewLabel(f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											internal.FillSecondary(t),
											func(in bool) { previewFocused.Set(in) },
											func() { cfg.onPreview(store.Peek()) })
									}
									if showDownload {
										uploadIconAction(t, downloadSVG, uploadDownloadLabel(f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											internal.FillSecondary(t),
											func(in bool) { downloadFocused.Set(in) },
											func() { cfg.onDownload(store.Peek()) })
									}
									if showRemove {
										uploadIconAction(t, removeSVG, sprintf(loc().UploadRemoveFormat, f.Name),
											func() s.Color { return actionColor.Get() },
											actionOpacity,
											t.Danger.Mix(t.Surface, 0.86),
											func(in bool) { focused.Set(in) },
											func() {
												removeUploadFileChecked(cfg, files, store.Peek())
											})
									}
								})
							}
						}
					})
				})
				uploadItemRenderElement(cfg, row, store, files,
					ui.Transition{Animation: uploadHoverColorMotion, Opacity: true, Size: true})
			})
		}
	})
	return host
}

// clampPercent 把上传进度钳到 0–100。
func clampPercent(p int) int {
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

// previewIconShown 返回是否应渲染预览按钮：默认跟随 UploadOnPreview 是否
// 非 nil，显式 UploadShowPreviewIcon 可覆盖；但无论布尔值如何都要求回调存在
// （本地无内建预览，避免无操作按钮）。
func (cfg *uploadConfig) previewIconShown() bool {
	if cfg.onPreview == nil {
		return false
	}
	if cfg.showPreviewIcon != nil {
		return *cfg.showPreviewIcon
	}
	return true
}

// downloadIconShown 返回是否应渲染下载按钮：默认跟随 UploadOnDownload 是否
// 非 nil，显式 UploadShowDownloadIcon 可覆盖；同样要求回调存在。
func (cfg *uploadConfig) downloadIconShown() bool {
	if cfg.onDownload == nil {
		return false
	}
	if cfg.showDownloadIcon != nil {
		return *cfg.showDownloadIcon
	}
	return true
}

// removeIconShown 返回是否应渲染移除入口：本地默认 true（无论 UploadOnRemove
// 是否为 nil，旧移除按钮始终显示），显式 UploadShowRemoveIcon 可覆盖。
func (cfg *uploadConfig) removeIconShown() bool {
	if cfg.showRemoveIcon != nil {
		return *cfg.showRemoveIcon
	}
	return true
}

// showUploadListShown 返回是否渲染文件列表 / 图片卡片文件格：未调用
// UploadShowUploadList 时默认 true（与旧画面一致），显式 false 隐藏。
func (cfg *uploadConfig) showUploadListShown() bool {
	return cfg.showUploadList == nil || *cfg.showUploadList
}

// uploadPreviewLabel 返回预览按钮的朗读名（含文件名）；自定义 Locale 漏填
// UploadPreviewFormat 时回退 DefaultLocale，避免空朗读名。
func uploadPreviewLabel(name string) string {
	format := loc().UploadPreviewFormat
	if format == "" {
		format = DefaultLocale().UploadPreviewFormat
	}
	return sprintf(format, name)
}

// uploadDownloadLabel 返回下载按钮的朗读名（含文件名）；空字段回退默认。
func uploadDownloadLabel(name string) string {
	format := loc().UploadDownloadFormat
	if format == "" {
		format = DefaultLocale().UploadDownloadFormat
	}
	return sprintf(format, name)
}

// uploadActionIconSVG 解析自定义操作图标（removeIcon / previewIcon /
// downloadIcon）：空串或解析失败回落内置默认 SVG 源码常量，保证与默认图标
// 使用相同的尺寸、颜色与按钮外壳。
func uploadActionIconSVG(custom, fallback string) string {
	if custom != "" {
		if _, ok := parseSVG(custom); ok {
			return custom
		}
	}
	return fallback
}

// uploadItemRenderElement 在列表行 / 图片卡片文件格构建完成后应用包装式
// UploadItemRender：未启用时零开销直接返回 origin；file / files 每次调用都
// 取当前值并复制独立切片；fn 返回零值时回落 origin；否则把 origin 整体移到
// 返回容器的末尾（ReparentTo 保留节点、状态、焦点与动画绑定；若移动失败则
// 移除无效包装并回落 origin）。
//
// ForStore 的退场只作用于行的顶层节点：用户包装容器若没有 Exit，会在移除时
// 立即消失并带走 origin，丢失原行 300ms 退场。因此控件在用户包装层外包一个
// 仅承担退场动画的库容器（exit 为原行 / 卡片同款 Transition，Exit 同款
// Collapse+Opacity），不设置 Enter，入场动画仍由 origin 自身播放，避免双重
// 淡入 / 折叠。默认未传 itemRender 时完全不建外层，旧路径节点与像素不变。
func uploadItemRenderElement(cfg *uploadConfig, origin ui.Element, store *ui.Store[UploadFile], files *ui.Signal[[]UploadFile], exit ui.Transition) ui.Element {
	if cfg.itemRender == nil {
		return origin
	}
	snapshot := append([]UploadFile(nil), files.Peek()...)
	wrapped := cfg.itemRender(origin, store.Peek(), snapshot)
	if !wrapped.Valid() || wrapped.ID() == origin.ID() {
		return origin
	}
	outer := ui.Box().Style(
		ui.Animate(&exit),
		s.Exit(s.Collapse(true), s.Opacity(0)),
	)
	if !wrapped.ReparentTo(outer) {
		outer.Remove()
		return origin
	}
	if !origin.Valid() || !origin.ReparentTo(wrapped) {
		outer.Remove()
		return origin
	}
	return outer
}

// uploadIconSlot 在文本列表行 / 图片卡片图标槽构建图标：未配置 UploadIconRender
// 时走旧默认 Icon；配置后按当前文件与 pictureCard 调用 fn，返回有效节点时原样
// 作为槽内容（不额外包节点、不套默认尺寸 / 颜色）；返回零值 / 无效节点时回落
// 旧默认 File，颜色与尺寸使用调用方传入的对应槽 / 状态既有默认值。
func uploadIconSlot(cfg *uploadConfig, f UploadFile, pictureCard bool, fallbackColor s.Color, fallbackSize float32) {
	if cfg.iconRender != nil {
		if custom := cfg.iconRender(f, pictureCard); custom.Valid() {
			return
		}
	}
	Icon(File, IconSizeDIP(fallbackSize), IconColor(fallbackColor))
}

// uploadListExtraDoneNameLine 在 Done 列表行构建名称行：未启用 UploadListExtra
// 时保持旧版直接 Text(Grow) 节点；fn 返回有效节点时用 Grow(1) 的名称行包住
// 「名称（自然宽、可 shrink 单行省略）+ extra（NoShrink）」，extra 紧跟名称
// 之后、操作区之前；名称行占满剩余宽度，短名称时 extra 邻接名称而非行尾，长
// 名称时名称省略而 extra 完整，操作区仍靠右；fn 返回零值 / 无效节点时移除临时
// 名称行并回落旧版直接 Text，保持旧布局与像素。
func uploadListExtraDoneNameLine(t *ui.Theme, cfg *uploadConfig, f UploadFile) {
	if cfg.listExtra == nil {
		ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.Grow(1), s.SingleLine(true))
		return
	}
	nameRow := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1)))
	var extra ui.Element
	nameRow.Children(func() { extra = cfg.listExtra(f) })
	if extra.Valid() && extra.ID() != nameRow.ID() {
		extra = extra.Style(s.NoShrink(true))
		nameText := ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.MinWidth(0), s.Shrink(1), s.SingleLine(true))
		if nameText.ReparentBefore(nameRow, extra) {
			return
		}
		nameText.Remove()
	}
	nameRow.Remove()
	ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.Grow(1), s.SingleLine(true))
}

// uploadListExtraStatusNameLine 在 Uploading / Error 列表行的内容列内构建
// 名称行：未启用 / 零值返回时保持旧版直接名称 Text；有效 extra 时用填满内容列
// 的名称行包住「名称（自然宽、可 shrink 单行省略）+ extra（NoShrink）」，extra
// 紧跟名称之后、操作按钮之前；进度条 / 错误文案仍由调用方在其下方构建。
func uploadListExtraStatusNameLine(t *ui.Theme, cfg *uploadConfig, f UploadFile) {
	if cfg.listExtra == nil {
		ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.SingleLine(true))
		return
	}
	nameRow := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1)))
	var extra ui.Element
	nameRow.Children(func() { extra = cfg.listExtra(f) })
	if extra.Valid() && extra.ID() != nameRow.ID() {
		extra = extra.Style(s.NoShrink(true))
		nameText := ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.MinWidth(0), s.Shrink(1), s.SingleLine(true))
		if nameText.ReparentBefore(nameRow, extra) {
			return
		}
		nameText.Remove()
	}
	nameRow.Remove()
	ui.Text(f.Name).Style(s.FontSize(t.FontSize), s.SingleLine(true))
}

// uploadIconAction 构造列表行 / 图片卡片里的图标操作按钮（预览、下载、
// 移除共用）：20×20，与既有移除按钮同尺寸；图标用调用方给出的主题色 getter
// （列表行沿用 TextMuted→Danger 300ms 过渡）；hover 背景由调用方按操作语义
// 传入主题色；Label 是含文件名的朗读名，ButtonBase 提供 Enter / Space 激活、
// 可聚焦与焦点环。平时可透明（由 opacity 驱动），但仍在无障碍树中可聚焦。
func uploadIconAction(t *ui.Theme, icon, label string, color func() s.Color, opacity func() float32, hover s.Color, onFocus func(bool), onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(
		s.Width(t.Space(5)),
		s.Height(t.Space(5)),
		s.Radius(t.Radius*0.67),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Opacity(opacity),
		s.Hover(s.Background(hover)),
	).Label(label)
	btn.OnFocus(onFocus)
	btn.Children(func() {
		Icon(icon, IconSizeDIP(t.Space(2.5))).Style(s.TextColor(color))
	})
	btn.OnClick(onClick)
	return btn
}

// trimName 截断过长的文件名：保留前 max-1 个字符并以省略号结尾
// （如「报告-2026-v2.docx」→「报告-2026-…」）。缩略格空间有限，
// 扩展名不保证保留。
func trimName(name string, max int) string {
	r := []rune(name)
	if len(r) <= max {
		return name
	}
	return string(r[:max-1]) + "…"
}

// uploadDialogFilters 把 UploadExtensions 的扩展名列表变成系统对话框的
// FileFilter（去掉前导点；MyGo 的 FileFilter.Extensions 两者都接受）。
// 返回 nil 表示不限类型。
func uploadDialogFilters(cfg *uploadConfig) []mygo.FileFilter {
	exts := make([]string, 0, len(cfg.exts))
	for _, e := range cfg.exts {
		e = strings.TrimSpace(strings.ToLower(e))
		e = strings.TrimPrefix(e, ".")
		if e != "" {
			exts = append(exts, e)
		}
	}
	if len(exts) == 0 {
		return nil
	}
	return []mygo.FileFilter{{Name: loc().UploadDialog, Extensions: exts}}
}

// openDialog 打开系统文件选择对话框并合并结果。禁用或已达 UploadMaxCount
// 上限时直接返回（非 picture-card 模式的点击入口受拖放区 Disabled 门控，
// 与 picture-card 的隐藏「+」格行为一致）。
func openDialog(cfg *uploadConfig, files *ui.Signal[[]UploadFile]) {
	if cfg.disabled {
		return
	}
	if cfg.maxCount > 0 && len(files.Peek()) >= cfg.maxCount {
		return
	}
	var paths []string
	if cfg.picker != nil {
		paths = cfg.picker()
	} else {
		var err error
		paths, err = mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    loc().UploadDialog,
			Multiple: cfg.multiple,
			Filters:  uploadDialogFilters(cfg),
		})
		if err != nil {
			return
		}
	}
	if len(paths) == 0 {
		return
	}
	changed, rejected := addPaths(cfg, files, paths)
	if changed {
		fireUpload(cfg, files)
	}
	fireReject(cfg, rejected)
}

// addPaths 把路径加入列表（按路径去重，按扩展名、数量上限与 UploadBeforeUpload
// 过滤），写回 files 信号；返回列表是否实际发生变化（用于决定是否触发
// UploadOnChange），以及因扩展名不符或被 UploadBeforeUpload 否决的文件（供
// UploadOnReject 报告；数量超限的按 antd maxCount 截断，不计入 rejected）。
// 顺序保持旧行为：上限已满时直接 break（后续路径不再检查），然后扩展名、
// 重复路径，最后才调用 UploadBeforeUpload；被否决的文件不追加、不占上限。
func addPaths(cfg *uploadConfig, files *ui.Signal[[]UploadFile], paths []string) (bool, []UploadFile) {
	cur := files.Peek()
	next := append([]UploadFile(nil), cur...)
	changed := false
	var rejected []UploadFile
	for _, p := range paths {
		if cfg.maxCount > 0 && len(next) >= cfg.maxCount {
			break
		}
		if !allowedExt(cfg, p) {
			rejected = append(rejected, UploadFile{Name: filepath.Base(p), Path: p})
			continue
		}
		f := UploadFile{Name: filepath.Base(p), Path: p}
		dup := false
		for _, existing := range next {
			if existing.Path == f.Path {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if cfg.beforeUpload != nil && !cfg.beforeUpload(f) {
			rejected = append(rejected, f)
			continue
		}
		next = append(next, f)
		changed = true
	}
	if changed {
		files.Set(next)
	}
	return changed, rejected
}

// allowedExt 判断扩展名是否在允许列表内（不区分大小写；"png" 与 ".png" 等价）。
func allowedExt(cfg *uploadConfig, path string) bool {
	if len(cfg.exts) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, want := range cfg.exts {
		w := strings.ToLower(want)
		if !strings.HasPrefix(w, ".") {
			w = "." + w
		}
		if w == ext {
			return true
		}
	}
	return false
}

// uploadKey 返回列表项在 ui.For 中的稳定唯一键：Path 非空用 Path，空 Path
// （只给了 Name 的预置文件，如 antd defaultFileList）回退到 Name。同一 Name
// 的多个空 Path 项没有可区分的信息，按同一项处理（需要区分请提供 Path）。
func uploadKey(f UploadFile) string {
	if f.Path != "" {
		return "path:" + f.Path
	}
	return "name:" + f.Name
}

// removeUploadFile 按 uploadKey 移除匹配的第一项并写回信号（不按行下标，
// 避免列表变化后错位）。空 Path 的预置项必须按 Name 匹配，否则会误删第一条
// 只带 Name 的文件。
func removeUploadFile(files *ui.Signal[[]UploadFile], target UploadFile) {
	cur := files.Peek()
	key := uploadKey(target)
	idx := -1
	for i, f := range cur {
		if uploadKey(f) == key {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	next := make([]UploadFile, 0, len(cur)-1)
	next = append(next, cur[:idx]...)
	next = append(next, cur[idx+1:]...)
	files.Set(next)
}

// removeUploadFileChecked 是列表移除按钮、键盘激活与图片卡片移除（本体旧路径
// / 操作行移除按钮）共用的删除网关：UploadDisabled 或无权限时不动文件；配置
// UploadOnRemove 时先以当前待删快照同步确认，返回 false 直接取消（不写
// files、不触发 OnChange）；允许或未配置时沿用 removeUploadFile + fireUpload
// 的旧删除与回调行为。
func removeUploadFileChecked(cfg *uploadConfig, files *ui.Signal[[]UploadFile], target UploadFile) {
	if cfg.disabled {
		return
	}
	if cfg.onRemove != nil && !cfg.onRemove(target) {
		return
	}
	removeUploadFile(files, target)
	fireUpload(cfg, files)
}

// fireUpload 变化回调。
func fireUpload(cfg *uploadConfig, files *ui.Signal[[]UploadFile]) {
	if cfg.onChange != nil {
		cfg.onChange(files.Peek())
	}
}

// fireReject 被扩展名过滤或 UploadBeforeUpload 否决的文件回调。
func fireReject(cfg *uploadConfig, rejected []UploadFile) {
	if cfg.onReject != nil && len(rejected) > 0 {
		cfg.onReject(rejected)
	}
}

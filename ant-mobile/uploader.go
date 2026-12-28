package antmobile

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageUploader（antd-mobile v5.43.0 Experimental，docs/design/16 §6.8）。
//
// Experimental — 对齐 antd-mobile v5.43.0 实验性接口，后续可能随上游调整。
// 选图能力经接口抽象（桌面回退文件对话框；移动端接 plugins/imagepicker，
// 由应用注入 UploadSource），测试用注入桩。上传状态（上传中 / 失败）由应用
// 信号驱动；预览（OnPreview）与失败重试（OnRetry）仅回调，查看器打开与实际
// 重传 / 更新 items 由应用完成。

// ImageUploadItem 一个已选图片项。
type ImageUploadItem struct {
	// ID 唯一标识。
	ID string
	// URL 预览地址：远端 URL，或内联 SVG 标记（`<svg ...>`，由 Image 本地
	// 直接解析，离线示例 / 本地缩略图无需网络）。
	URL string
	// Uploading 上传中（遮罩转圈）。
	Uploading bool
	// Failed 失败（可重试）。
	Failed bool
}

// ImageUploadSource 平台选图接口（桌面回退文件对话框；移动端注入插件）。
type ImageUploadSource func(pick func(url string))

// ImageUploaderOption 定制图片上传器。
type ImageUploaderOption func(*uploaderConfig)

type uploaderConfig struct {
	maxCount      int
	columns       int
	source        ImageUploadSource
	onRemove      func(item ImageUploadItem)
	onChange      func(items []ImageUploadItem)
	onPreview     func(index int, item ImageUploadItem)
	onRetry       func(index int, item ImageUploadItem)
	imageFit      ImageFitKind
	deletable     bool
	showUpload    bool
	showFailed    bool
	deleteIcon    string
	onCountExceed func(exceed int)
	disableUpload bool
	beforeAdd     func(item ImageUploadItem) bool
	onDelete      func(item ImageUploadItem) bool
	renderItem    func(index int, item ImageUploadItem) ui.Element
	uploadContent func() ui.Element
}

// ImageUploaderMaxCount 最大张数（默认 9；与 antd-mobile 默认 0 = 不限不同，
// 保留本地历史默认以免默认画面变化）。
//
// n <= 0 表示不限：ShowUpload 为 true 时始终显示添加格，source 结果可追加任意
// 张，OnCountExceed 不会触发；负数与 0 同义。n > 0 时最多保留 n 个可见条目
// （ShowFailed(false) 时隐藏的 Failed 项不占名额；ShowFailed(true) 时即全部
// 条目）：已满后不再渲染添加格；本次构建发起的选图源迟到的结果按本次构建的
// maxCount 判定，超出时丢弃并按其超出张数调用本次构建的 OnCountExceed。
//
// MaxCount 是构建期快照（见 ImageUploader 的构建期快照边界）：重建为更小的
// 上限不会追溯作废旧构建已发起的在途 source；旧回调仍按旧 maxCount / 旧
// OnCountExceed 判定，可能追加到超过新上限。新上限只约束新构建的添加格与
// 新构建之后发起的 source 结果。
func ImageUploaderMaxCount(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.maxCount = n }
}

// ImageUploaderOnCountExceed 选图结果将超过 maxCount 时的回调（对应
// antd-mobile onCountExceed；本地 source 每次只回一个 URL，无批量 File）。
//
// 本次构建发起的 source 回调每次给出一个 URL 时，组件按到达时刻的
// items.Peek() 快照与本次构建的 maxCount 判定：若 maxCount > 0 且
// visible+1 > maxCount，则丢弃该结果并同步调用一次 fn(exceed)，
// exceed = visible+1-maxCount（至少 1）；visible 为当前 items 在本次构建的
// ShowFailed 配置下的可见条目数（ShowFailed(true) 时为 len(current)；
// ShowFailed(false) 时为非 Failed 条目数，隐藏的 Failed 不计入）。列表恰好
// 已满时迟到一张为 1；若可见条目已被外部加到超过上限，则报告这次添加会造成
// 的全部超出张数。同一构建的多个迟到 source 结果按到达顺序各自判定、各回调
// 一次。回调不修改 items（隐藏的 Failed 也保留），不调用 OnChange /
// OnRemove / OnDelete。
//
// 以下情况不触发：未超出本次构建的 maxCount；maxCount <= 0（不限）；
// BeforeAdd 返回 false；本次构建未传或 nil（此时静默丢弃）。DisableUpload(true)
// 只表示本次构建的添加格不可用（不发起新 source），并不是“丢弃迟到结果”的
// 开关：重建为 DisableUpload(true) 前旧构建已发起的在途 source 仍按旧
// maxCount 与旧 OnCountExceed 判定，可能追加并调用旧 OnChange；新构建的
// OnCountExceed 不会被调用。
//
// 回调在 UI 线程同步运行；是否提示由应用回调自行决定。
func ImageUploaderOnCountExceed(fn func(exceed int)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onCountExceed = fn }
}

// ImageUploaderColumns 每行张数（默认 3）。
func ImageUploaderColumns(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.columns = n }
}

// ImageUploaderSource 平台选图接口注入。
//
// 每次点击本次构建的添加格调用一次 src，传入的 pick 回调绑定本次构建的
// 配置快照：异步返回后仍按该快照判定与回调，不受之后重建的新选项影响
// （见 ImageUploader 的构建期快照边界）。
func ImageUploaderSource(src ImageUploadSource) ImageUploaderOption {
	return func(c *uploaderConfig) { c.source = src }
}

// ImageUploaderOnRemove 移除通知回调（item 为被点击条目的值副本）。
//
// 保持旧的本地模型：组件不替应用摘除 items，也不自动调用 OnChange。传了
// ImageUploaderOnDelete 时先同步调用 OnDelete，返回 false 则本次不调用
// OnRemove；否则调用本回调，应用可在此更新 items（并可自行调用 OnChange）。
// 顺序固定为 OnDelete → OnRemove；删除角标未渲染（Deletable(false)）、
// 预览 / 重试 / 上传遮罩命中等其它路径不调用本回调。ShowFailed(false) 时
// Failed 项不渲染角标，不会调用本回调。
func ImageUploaderOnRemove(fn func(item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onRemove = fn }
}

// ImageUploaderOnDelete 删除角标激活前的同步否决回调（对应 antd-mobile
// onDelete 的 boolean 语义；本地无 Promise）。
//
// 删除角标被点击或 Enter / Space 激活后、调用 OnRemove 之前先调用
// fn(item)，item 为当前条目的值副本。返回 false 表示取消本次删除：不修改
// items、不调用 OnRemove / OnChange；返回 true 或未传（nil）时沿用旧路径：
// 仅调用 OnRemove 通知（若已传）。
//
// 本地删除模型是应用驱动：组件不替应用摘除 items，也不主动调用 OnChange；
// 应用在 OnRemove 中自行 items.Set（并可自行调用 OnChange）。固定顺序为
// OnDelete → OnRemove。预览 / 重试 / 上传遮罩等其它命中路径不调用本回调；
// Deletable(false) 不渲染角标，因而也不会调用；DisableUpload(true) 只禁添加
// 格，不改变已选图片的删除角标与 OnDelete；ShowFailed(false) 时 Failed 项
// 不渲染角标，因而也不会调用本回调。
func ImageUploaderOnDelete(fn func(item ImageUploadItem) bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onDelete = fn }
}

// ImageUploaderOnChange 集合变化回调（items 为本次写入信号的新切片）。
//
// 仅在新选图结果通过 BeforeAdd / maxCount 检查并加入 items 后调用一次；
// 被 BeforeAdd 拒绝、超出 maxCount（OnCountExceed）或被 OnDelete 否决的
// 操作都不调用。删除路径保持旧模型不调用（应用在 OnRemove 中更新 items 后
// 自行通知）。ShowFailed(false) 只隐藏 Failed 项的格与计数：它们仍保留在
// items 信号中，新结果通过检查后的 next 仍是完整 current + candidate（含隐藏
// Failed，不自动清理），本回调收到的也是完整 next。未传或 nil 时无动作。
//
// 配置是构建期快照（见 ImageUploader 的构建期快照边界）：重建前旧构建已
// 发起的在途 source 在追加成功后调用的是旧构建的 OnChange，不是新构建的
// OnChange；新构建的 OnChange 只服务新构建之后发起的 source 结果。
func ImageUploaderOnChange(fn func(items []ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onChange = fn }
}

// ImageUploaderOnPreview 点击非上传中的图片格时回调（index 为当前 items 切片的
// 0 基原始索引，item 为当前 item 副本）。仅回调，不内置图片查看器：应用可在
// 其中打开 ImageViewer，不传时图片格保持旧外观/结构，不增加 Tab 停靠点或
// 按钮角色。回调不触发 OnRemove / OnChange，也不直接修改 items；上传中
// （Uploading）遮罩优先，不显示、不触发预览。ShowFailed(false) 时 Failed 项
// 不渲染故不回调；隐藏项前移也不重编号，可见格仍传它在本构建 items 中的原始
// index（可能非连续，应用用 items[index] 定位）。
func ImageUploaderOnPreview(fn func(index int, item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onPreview = fn }
}

// ImageUploaderOnRetry 失败格的重试回调（index 为当前 items 切片的 0 基原始
// 索引，item 为当前 item 副本）。仅 Failed 且非 Uploading 的格显示居中重试
// 按钮；回调只通知应用发起重传并更新 items，不直接改信号，也不触发 OnPreview
// / OnRemove / OnChange。未传、非失败或上传中时不显示重试按钮，保持旧外观。
// ShowFailed(false) 时 Failed 项全部隐藏、没有重试按钮，本回调不会触发；
// ShowFailed(true) 时可见失败格的 index 仍为 items 原始下标。
func ImageUploaderOnRetry(fn func(index int, item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onRetry = fn }
}

// ImageUploaderImageFit 覆盖缩略图填充方式（antd-mobile imageFit，对应
// ImageFitKind；默认 ImageFitCover）。空串回落 Cover；不改上传/移除/计数。
func ImageUploaderImageFit(k ImageFitKind) ImageUploaderOption {
	return func(c *uploaderConfig) { c.imageFit = k }
}

// ImageUploaderDeletable 是否显示已选图片的右上角移除角标（antd-mobile
// deletable，默认 true）。false 时角标不渲染、不可点击移除；不改上传/计数。
func ImageUploaderDeletable(b bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.deletable = b }
}

// ImageUploaderShowUpload 是否显示添加图片格（antd-mobile showUpload，默认 true）。
// false 时即使未满 maxCount 也不渲染添加格/读屏按钮；已选图/移除/上传状态不变。
// 与 DisableUpload(true) 的区别：false 完全不渲染添加格，true 保留添加格但
// 置为不可用。
func ImageUploaderShowUpload(b bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.showUpload = b }
}

// ImageUploaderShowFailed 是否渲染 Failed 的已选图片项（antd-mobile
// showFailed，默认 true）。
//
// true（默认）保持旧行为：Failed 项照常占格并显示旧红边，提供预览 / 重试 /
// 删除角标及对应回调。false 时 Failed 项隐藏：
//   - 不渲染格子、不调用 RenderItem，不创建预览 / 重试 / 删除角标或任何读屏 /
//     Tab 节点；OnPreview / OnRetry / OnDelete / OnRemove 对它们不会触发；
//   - 不占网格格位、不计入每行排布与 ShowUpload 的 maxCount 判断，也不计入
//     source 结果的上限 / OnCountExceed（maxCount > 0 时 exceed = 可见非
//     Failed 数量 + 1 - maxCount）；
//   - 仍保留在 items 信号中：组件不自动删除、不自动改 Failed、不因此调用
//     OnChange / OnCountExceed；后续添加的 OnChange next 仍包含这些 Failed 项
//     （未传 OnChange 时也不会凭空清理）；重建为 ShowFailed(true) 后可重新显示。
//
// 仅 Failed 参与隐藏：Uploading=true 且 Failed=false 的上传中项仍显示旧遮罩；
// Failed=true 且 Uploading=true 的项在 false 下隐藏（Failed 优先）。Failed 由
// 应用信号驱动，外部翻转 Failed 后本构建的 Dynamic 会重新排布，无需重建；
// ShowFailed 本身是构建期快照（见 ImageUploader 的构建期快照边界）：切换
// true/false 需重建 ImageUploader。重建前旧构建已发起的在途 source 仍按旧
// 构建的 ShowFailed / maxCount 计数（见 MaxCount / OnCountExceed）。
//
// 可见格的 index 回调仍为原始 items 下标：隐藏项前移后，首格也可能传 index>0；
// 可见与隐藏项混合时应用用 items[index] 即可定位（朗读名 1 基序号同样按原始
// 下标）。与 ShowUpload(false) 组合时全隐藏则不渲染任何行（根高 0）；
// DisableUpload / Deletable / BeforeAdd 的旧规则不变。显式 true 与未传逐字节
// 一致。
func ImageUploaderShowFailed(b bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.showFailed = b }
}

// ImageUploaderDisableUpload 是否禁用添加图片格（默认 false；对应 antd-mobile
// disableUpload，本地语义为添加格仍可见但不可用）。
//
// true 时添加格仍留在网格中并暴露 RoleButton / 朗读名，但以 MyGo Disabled
// 状态渲染：不可聚焦（Tab 跳过）、不接受点击、读屏读作 Disabled、按主题禁用
// 透明度淡化，本次构建也不会调用 ImageUploadSource。已选图片的预览 / 重试 /
// 删除角标及其回调、键盘激活、上传中遮罩全部不受影响。与 ShowUpload(false)
// 组合时添加格不渲染；与 MaxCount(0) 组合时添加格仍被禁用。显式 false 与
// 未传逐字节一致。
//
// DisableUpload 是构建期快照（见 ImageUploader 的构建期快照边界）：只禁用
// 本次构建的添加格，不绑定点击、不调用 Source。重建为 DisableUpload(true)
// 不会撤销重建前旧构建已发起的在途 source：旧回调仍按旧构建的
// BeforeAdd / MaxCount / OnChange / OnCountExceed 处理，可能继续追加并调用
// 旧 OnChange；新构建的选项与回调不会被用于这些旧结果。
func ImageUploaderDisableUpload(b bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.disableUpload = b }
}

// ImageUploaderBeforeAdd 在选图结果加入 items 之前同步过滤（本地语义的
// beforeUpload；本地 source 只回 URL，无 File / 异步转换，故不冒充上游名）。
//
// 本次构建发起的 source 回调给出 url 后，组件构造候选
// ImageUploadItem{ID: url, URL: url}（Uploading / Failed 为 false）并调用
// fn(item)。返回 false 则丢弃：不加入 items、不调用 OnChange / OnRemove、
// 不占 maxCount 名额，也不触发 OnCountExceed；返回 true 后组件重新读取当前
// items.Peek() 快照，再检查本次构建的 maxCount（ShowFailed(false) 时按非
// Failed 可见数量计；超限时丢弃并按超出张数调用本次构建的 OnCountExceed），
// 通过才追加并调用本次构建的 OnChange。fn 为 nil 等价于直接放行（旧行为）。
//
// 固定顺序（本次构建的每个 source 结果）：构造候选 item → BeforeAdd →
// 上限检查 / OnCountExceed → 写入 items → OnChange。BeforeAdd 在上限检查
// 之前（对应上游 beforeUpload 先于 maxCount 截断）：满额时被 BeforeAdd
// 拒绝不会误报超限。DisableUpload 不是逐个结果检查的步骤——它只禁用本次
// 构建的添加格，旧构建已发起的在途结果不会因此被丢弃。
//
// 配置是构建期快照（见 ImageUploader 的构建期快照边界）：重建为新的
// BeforeAdd 后，旧构建已发起的在途 source 仍调用旧 BeforeAdd，新 BeforeAdd
// 不会被调用；旧结果也不会按新构建的规则过滤。新 BeforeAdd 只作用于新构建
// 之后发起的 source 结果。
//
// 回调在 UI 线程同步运行，传入候选 item 的值副本；在其中读取 items.Peek()
// 得到加入前的当前集合，也可在其中 items.Set 修改集合——组件在回调返回后
// 重新 Peek，不会用旧快照覆盖更新。本选项不是“上传前拦截”：选图 / 上传
// 副作用已在应用侧发生，它只过滤结果。
func ImageUploaderBeforeAdd(fn func(item ImageUploadItem) bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.beforeAdd = fn }
}

// ImageUploaderDeleteIcon 自定义移除角标图标（SVG 源码常量；对应 antd-mobile
// deleteIcon，但本地只收 SVG 字符串）。空串或解析失败回落 IconCloseOutline；
// 仍用 TextLightSolid 色与8 DIP尺寸，放在既有14×14角标里。
func ImageUploaderDeleteIcon(svg string) ImageUploaderOption {
	return func(c *uploaderConfig) { c.deleteIcon = svg }
}

// ImageUploaderRenderItem 自定义已选图片格的内容（本地适配上游 renderItem /
// children 的图片内容；不传时使用默认 Image 缩略图）。
//
// fn(index, item) 随网格重建调用：index 为当前 items 切片的 0 基索引，item
// 为当前条目的值副本；items 信号变化（增删 / 重排 / 状态变化）后会重新调用
// 并重建。返回的 ui.Element 取代最内层默认 Image，被施加与原缩略图相同的
// 80×80 宽高并放在 80×80 圆角裁剪格内。cell 的失败红边、
// 右上删除角标、预览 / 重试 / 上传中遮罩及其焦点、键盘与读屏语义全部保留；
// 这些交互层在自定义内容之上、优先命中——请把自定义节点当纯展示内容，
// 不要依赖它自行截获删除 / 预览 / 重试点击。返回零值 ui.Element（或 fn 为
// nil）回退默认 Image；未传时整图与旧行为逐字节一致。ShowFailed(false) 时
// Failed 项不渲染、不调用 fn；可见项的 index 仍为原始 items 下标（可能非连续）。
func ImageUploaderRenderItem(fn func(index int, item ImageUploadItem) ui.Element) ImageUploaderOption {
	return func(c *uploaderConfig) { c.renderItem = fn }
}

// ImageUploaderUploadContent 自定义添加图片格的视觉内容（本地适配上游
// children；默认是 IconAddOutline 32 DIP 图标）。fn 返回的元素放在添加
// ButtonBase 内替代默认图标；返回零值 ui.Element 或 fn 为 nil 时回退默认
// 图标。外层按钮的 Role、朗读名（ImageUploaderAdd）、80×80 命中区、点击
// 触发 ImageUploadSource 与禁用态（DisableUpload）仍由组件负责；自定义
// 内容应作为纯展示节点，不要在其中放嵌套交互控件。随网格（items）重建。
func ImageUploaderUploadContent(fn func() ui.Element) ImageUploaderOption {
	return func(c *uploaderConfig) { c.uploadContent = fn }
}

// uploaderCell 图片格边长（组件基准；antd-mobile 约 80px）。
const uploaderCell = float32(80)

// uploaderRetrySize 失败格重试图标按钮的直径（居中于 80×80 格）；32×32 与
// 右上 14×14 删除角标不相交（中心圆 x/y 24..56，删除角标 x66..80、y0..14）。
const (
	uploaderRetrySize  = float32(32)
	uploaderRetryInset = (uploaderCell - uploaderRetrySize) / 2
)

// uploaderActionLabel 用当前 Locale 的朗读名格式包裹 1 基序号；空字段回退默认。
func uploaderActionLabel(cur, def string, index int) string {
	return fmt.Sprintf(locOr(cur, def), index+1)
}

// ImageUploader 受控图片上传格（集合由切片信号绑定；切片用
// ui.NewSignalFunc 创建——结构切片 == 不可比较，equal 传 nil 每次 Set
// 都唤醒读取方）：
//
//	items := ui.NewSignalFunc([]ImageUploadItem{}, nil)
//	antmobile.ImageUploader(items)
//
// 构建期快照边界：ImageUploaderOption（MaxCount、DisableUpload、
// BeforeAdd、OnChange、OnCountExceed、OnRemove / OnDelete、ShowUpload、
// ShowFailed 等）只属于本次 ImageUploader 调用构建的配置快照，不跨构建共享
// 动态状态。
// 应用切换选项时应重建 ImageUploader（例如在 ui.Dynamic 中按状态切换）；
// 重建前旧构建的 ImageUploadSource 已发起但尚未返回的 source 回调，仍绑定
// 旧快照：按旧 BeforeAdd / 旧 ShowFailed / 旧 MaxCount 判定，写入同一个 items 信号，并调用
// 旧 OnChange / 旧 OnCountExceed。新构建的 DisableUpload(true)、更小
// MaxCount、新 BeforeAdd / OnChange / OnCountExceed 不会追溯作用于这些在途
// 结果，也不会被它们调用。特别地，DisableUpload(true) 只在本次构建内禁用
// 添加格（不绑定点击、不调用 Source），不是“重建后作废迟到结果”的开关；
// 需要取消在途选图或按当前状态拦截结果时，由应用在 ImageUploadSource /
// BeforeAdd / OnChange 中自行处理。
//
// ShowFailed(false) 只影响渲染与可见计数：Failed 项不渲染、不占格、不计入
// maxCount / OnCountExceed，但仍保留在 items 信号中；可见格的 index 回调仍为
// 原始 items 下标（详见 ImageUploaderShowFailed）。
func ImageUploader(items *ui.Signal[[]ImageUploadItem], opts ...ImageUploaderOption) ui.Element {
	if items == nil {
		panic("antmobile.ImageUploader: items signal must not be nil")
	}
	cfg := uploaderConfig{maxCount: 9, columns: 3, imageFit: ImageFitCover, deletable: true, showUpload: true, showFailed: true}
	for _, o := range opts {
		if o != nil {
			o(&cfg)
		}
	}
	if cfg.columns < 1 {
		cfg.columns = 3
	}
	if cfg.imageFit == "" {
		cfg.imageFit = ImageFitCover
	}
	c := ui.Current()
	tok := tokenOf(c)
	if tok == nil {
		tok = fallbackToken
	}
	const gap = float32(12) // image-uploader.css --gap: 12px

	root := ui.Column().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
	root.Children(func() {
		ui.Dynamic(func() {
			list := items.Get()
			// visible 保存参与渲染与计数的原始 items 下标：默认 ShowFailed(true)
			// 时即全部下标；ShowFailed(false) 时跳过 Failed 项（Uploading 且非
			// Failed 仍显示）。Failed 项仍留在 items 信号里。
			visible := make([]int, 0, len(list))
			for i := range list {
				if !cfg.showFailed && list[i].Failed {
					continue
				}
				visible = append(visible, i)
			}
			slots := len(visible)
			// maxCount <= 0 表示不限（上游 0 = 不限；本地负数同义），始终保留
			// 添加格；maxCount > 0 时可见条目满额后不再渲染添加格。
			if cfg.showUpload && (cfg.maxCount <= 0 || len(visible) < cfg.maxCount) {
				slots++
			}
			for r := 0; r*cfg.columns < slots; r++ {
				row := ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
				row.Children(func() {
					for cc := 0; cc < cfg.columns; cc++ {
						i := r*cfg.columns + cc
						if i < len(visible) {
							// 下标为原始 items 下标：隐藏 Failed 后仍不重编号，
							// 回调与朗读名按 items[index] 定位。
							idx := visible[i]
							uploaderCellBox(idx, list[idx], cfg, tok)
						} else if cfg.showUpload && i == len(visible) && (cfg.maxCount <= 0 || len(visible) < cfg.maxCount) {
							uploaderAddCell(items, cfg, tok)
						}
					}
				})
			}
		})
	})
	return root
}

// uploaderVisibleCount 返回本次构建 ShowFailed 配置下参与网格/上限计数的可见
// 条目数：ShowFailed(true) 为全部条目；false 时只计非 Failed 条目（Uploading
// 且非 Failed 仍计）。
func uploaderVisibleCount(list []ImageUploadItem, showFailed bool) int {
	if showFailed {
		return len(list)
	}
	n := 0
	for _, item := range list {
		if !item.Failed {
			n++
		}
	}
	return n
}

// uploaderAddCell 渲染添加图片格（80×80 ButtonBase）。DisableUpload(true) 时
// 仍渲染但以 Disabled 置灰且不绑定 OnClick：不可聚焦 / 点击 / 调用 Source；
// UploadContent 只替换图标内容，外层按钮语义不变。点击后 source 的迟到 URL
// 按到达时刻的当前 items 快照与该次构建的配置判定，顺序固定为：BeforeAdd
// → maxCount 上限（OnCountExceed）→ 写入 items → OnChange。cfg 是本次构建
// 的值拷贝，source 回调始终按旧快照处理，不读取重建后的新配置。
func uploaderAddCell(items *ui.Signal[[]ImageUploadItem], cfg uploaderConfig, tok *MobileToken) ui.Element {
	add := ui.ButtonBase().Style(
		s.Width(uploaderCell), s.Height(uploaderCell),
		s.Background(tok.Box),
		s.Radius(tok.RadiusS),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	)
	add.Label(locOr(loc().ImageUploaderAdd, DefaultLocale().ImageUploaderAdd))
	if cfg.disableUpload {
		// MyGo Disabled：移除焦点 / 输入，读屏 Disabled，按主题禁用透明度
		// 淡化；不再绑定 OnClick。
		add.Disabled(true)
	}
	add.Children(func() {
		if cfg.uploadContent != nil {
			if built := cfg.uploadContent(); built.Valid() {
				return
			}
		}
		Icon(IconAddOutline, IconColor(tok.Weak), IconSizeDIP(32))
	})
	if !cfg.disableUpload {
		add.OnClick(func() {
			if cfg.source == nil {
				return
			}
			cfg.source(func(url string) {
				// 选图可能异步返回：按到达时刻的当前集合与该次构建的快照判定。
				// cfg 是本次构建的值拷贝；重建后的新配置不追溯影响已在途的
				// 旧回调（DisableUpload(true) 只会让新构建不再绑定点击 / 发起
				// source）。
				candidate := ImageUploadItem{ID: url, URL: url}
				if cfg.beforeAdd != nil && !cfg.beforeAdd(candidate) {
					return
				}
				current := items.Peek()
				if cfg.maxCount > 0 {
					// 上限按本次构建（旧快照）的 ShowFailed 可见计数判定；
					// ShowFailed(false) 时隐藏的 Failed 不占名额。
					if exceed := uploaderVisibleCount(current, cfg.showFailed) + 1 - cfg.maxCount; exceed > 0 {
						// 超限：丢弃且不改 items / 不调 OnChange；exceed 为这次
						// 添加将超出可见上限的张数（恰满时加一张 = 1）。
						if cfg.onCountExceed != nil {
							cfg.onCountExceed(exceed)
						}
						return
					}
				}
				next := append(append([]ImageUploadItem{}, current...), candidate)
				items.Set(next)
				if cfg.onChange != nil {
					cfg.onChange(next)
				}
			})
		})
	}
	return add
}

// uploaderCellBox 渲染一个已选图片格（预览/重试交互层 + 移除角标 + 状态遮罩）。
func uploaderCellBox(index int, item ImageUploadItem, cfg uploaderConfig, tok *MobileToken) ui.Element {
	el := ui.Box().Style(
		s.Width(uploaderCell), s.Height(uploaderCell),
		s.Radius(tok.RadiusS),
		s.Background(tok.Box),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Shrink(0),
	)
	if item.Failed {
		// 失败格：1px 纯红描边（image-uploader.css cell-fail）。
		el.Style(s.BorderWidth(1), s.BorderColor(uploaderFailBorder))
	}
	el.Children(func() {
		// 最内层图片内容：RenderItem 返回有效元素时替换默认缩略图（施加同
		// 等 80×80 尺寸），零值 / nil 回退默认 Image；下面的交互与遮罩层
		// 始终保留并绘制在其上。
		rendered := false
		if cfg.renderItem != nil {
			if custom := cfg.renderItem(index, item); custom.Valid() {
				custom.Style(s.Width(uploaderCell), s.Height(uploaderCell))
				rendered = true
			}
		}
		if !rendered {
			Image(item.URL, ImageFit(cfg.imageFit)).Style(
				s.Width(uploaderCell), s.Height(uploaderCell),
			)
		}
		// 预览/重试层与删除角标是平级 ButtonBase，不嵌套在会吞并子节点语义的
		// 按钮里（MyGo 将按钮、复选等内部的子节点当作 presentational）。上传中
		// 遮罩优先：不生成预览/重试入口；其余情况下后声明的重试、删除角标位于
		// 预览透明层之上，命中各自区域时只触发自身。
		if cfg.onPreview != nil && !item.Uploading {
			preview := ui.ButtonBase().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0),
				s.Width(uploaderCell), s.Height(uploaderCell),
				s.Background(s.Transparent),
				s.Radius(tok.RadiusS),
			)
			preview.Label(uploaderActionLabel(
				loc().ImageUploaderPreviewFormat, DefaultLocale().ImageUploaderPreviewFormat, index,
			))
			preview.OnClick(func() {
				cfg.onPreview(index, item)
			})
		}
		if cfg.onRetry != nil && item.Failed && !item.Uploading {
			// 失败重试：居中 32×32 圆形遮罩（黑 70% 与删除角标同基准）+ 18 DIP
			// 白色 redo 图标；不改变失败格旧红边，也不遮挡右上删除角标。
			retry := ui.ButtonBase().Style(
				s.Position(s.Absolute),
				s.Left(uploaderRetryInset), s.Top(uploaderRetryInset),
				s.Width(uploaderRetrySize), s.Height(uploaderRetrySize),
				s.Radius(uploaderRetrySize/2),
				s.Background(overlayBlack(0.7)),
				s.Align(s.Center), s.Justify(s.Center),
			)
			retry.Label(uploaderActionLabel(
				loc().ImageUploaderRetryFormat, DefaultLocale().ImageUploaderRetryFormat, index,
			))
			retry.Children(func() {
				Icon(IconRedoOutline, IconColor(tok.TextLightSolid), IconSizeDIP(18))
			})
			retry.OnClick(func() {
				cfg.onRetry(index, item)
			})
		}
		if cfg.deletable {
			// 移除角标：右上 14×14 黑 70% 底、左下 12px 圆角。
			rm := ui.ButtonBase().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0),
				s.Width(dip14), s.Height(dip14),
				s.Radius(0, 0, 0, dip12),
				s.Background(overlayBlack(0.7)),
				s.Align(s.Center), s.Justify(s.Center),
				s.Shrink(0),
			)
			rm.Label(locOr(loc().ImageUploaderDelete, DefaultLocale().ImageUploaderDelete))
			rm.Children(func() {
				deleteIcon := cfg.deleteIcon
				if _, ok := parseSVG(deleteIcon); !ok {
					deleteIcon = IconCloseOutline
				}
				Icon(deleteIcon, IconColor(tok.TextLightSolid), IconSizeDIP(8))
			})
			rm.OnClick(func() {
				// OnDelete 是删除前同步否决：false 直接返回（不改 items、不调
				// OnRemove / OnChange）；true 或未传则走旧路径，仅通知 OnRemove。
				// 组件不替应用摘除 items（应用在 OnRemove 中更新信号）。
				if cfg.onDelete != nil && !cfg.onDelete(item) {
					return
				}
				if cfg.onRemove != nil {
					cfg.onRemove(item)
				}
			})
		}
		if item.Uploading {
			// cell-mask：上 8px 内边距纵向居中，32px 白色 SpinLoading + 12px 文案。
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
				s.Background(uploaderLoadingMask),
				s.Direction(s.Vertical),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.PaddingTop(dip8),
			).Children(func() {
				SpinLoading(LoadingColor(tok.TextLightSolid), LoadingSizeDIP(32))
				ui.Text(locOr(loc().ImageUploaderUploading, DefaultLocale().ImageUploaderUploading)).Style(
					s.TextColor(tok.TextLightSolid),
					s.FontSize(tok.FontSize4),
					s.Padding(dip6, dip4),
				)
			})
		}
	})
	return el
}

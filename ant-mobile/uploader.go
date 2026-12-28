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
	maxCount   int
	columns    int
	source     ImageUploadSource
	onRemove   func(item ImageUploadItem)
	onChange   func(items []ImageUploadItem)
	onPreview  func(index int, item ImageUploadItem)
	onRetry    func(index int, item ImageUploadItem)
	imageFit   ImageFitKind
	deletable  bool
	showUpload bool
	deleteIcon string
}

// ImageUploaderMaxCount 最大张数（默认 9）。
func ImageUploaderMaxCount(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.maxCount = n }
}

// ImageUploaderColumns 每行张数（默认 3）。
func ImageUploaderColumns(n int) ImageUploaderOption {
	return func(c *uploaderConfig) { c.columns = n }
}

// ImageUploaderSource 平台选图接口注入。
func ImageUploaderSource(src ImageUploadSource) ImageUploaderOption {
	return func(c *uploaderConfig) { c.source = src }
}

// ImageUploaderOnRemove 移除回调。
func ImageUploaderOnRemove(fn func(item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onRemove = fn }
}

// ImageUploaderOnChange 集合变化回调。
func ImageUploaderOnChange(fn func(items []ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onChange = fn }
}

// ImageUploaderOnPreview 点击非上传中的图片格时回调（index 为当前 items 切片的
// 0 基索引，item 为当前 item 副本）。仅回调，不内置图片查看器：应用可在其中
// 打开 ImageViewer，不传时图片格保持旧外观/结构，不增加 Tab 停靠点或按钮角色。
// 回调不触发 OnRemove / OnChange，也不直接修改 items；上传中（Uploading）遮罩
// 优先，不显示、不触发预览。
func ImageUploaderOnPreview(fn func(index int, item ImageUploadItem)) ImageUploaderOption {
	return func(c *uploaderConfig) { c.onPreview = fn }
}

// ImageUploaderOnRetry 失败格的重试回调（index 为当前 items 切片的 0 基索引，
// item 为当前 item 副本）。仅 Failed 且非 Uploading 的格显示居中重试按钮；
// 回调只通知应用发起重传并更新 items，不直接改信号，也不触发 OnPreview /
// OnRemove / OnChange。未传、非失败或上传中时不显示重试按钮，保持旧外观。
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
func ImageUploaderShowUpload(b bool) ImageUploaderOption {
	return func(c *uploaderConfig) { c.showUpload = b }
}

// ImageUploaderDeleteIcon 自定义移除角标图标（SVG 源码常量；对应 antd-mobile
// deleteIcon，但本地只收 SVG 字符串）。空串或解析失败回落 IconCloseOutline；
// 仍用 TextLightSolid 色与8 DIP尺寸，放在既有14×14角标里。
func ImageUploaderDeleteIcon(svg string) ImageUploaderOption {
	return func(c *uploaderConfig) { c.deleteIcon = svg }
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
func ImageUploader(items *ui.Signal[[]ImageUploadItem], opts ...ImageUploaderOption) ui.Element {
	if items == nil {
		panic("antmobile.ImageUploader: items signal must not be nil")
	}
	cfg := uploaderConfig{maxCount: 9, columns: 3, imageFit: ImageFitCover, deletable: true, showUpload: true}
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
			slots := len(list)
			if cfg.showUpload && len(list) < cfg.maxCount {
				slots++
			}
			for r := 0; r*cfg.columns < slots; r++ {
				row := ui.Row().Style(s.Gap(gap), s.AlignSelf(s.Stretch))
				row.Children(func() {
					for cc := 0; cc < cfg.columns; cc++ {
						i := r*cfg.columns + cc
						if i < len(list) {
							item := list[i]
							uploaderCellBox(i, item, cfg, tok)
						} else if cfg.showUpload && i == len(list) && len(list) < cfg.maxCount {
							add := ui.ButtonBase().Style(
								s.Width(uploaderCell), s.Height(uploaderCell),
								s.Background(tok.Box),
								s.Radius(tok.RadiusS),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Shrink(0),
							)
							add.Label(locOr(loc().ImageUploaderAdd, DefaultLocale().ImageUploaderAdd))
							add.Children(func() {
								Icon(IconAddOutline, IconColor(tok.Weak), IconSizeDIP(32))
							})
							add.OnClick(func() {
								if cfg.source != nil {
									cfg.source(func(url string) {
										current := items.Peek()
										// 选图可能异步返回；点击添加后列表又达到上限时，
										// 迟到的结果不能再追加越过 maxCount。
										if cfg.maxCount <= 0 || len(current) >= cfg.maxCount {
											return
										}
										next := append(append([]ImageUploadItem{}, current...), ImageUploadItem{ID: url, URL: url})
										items.Set(next)
										if cfg.onChange != nil {
											cfg.onChange(next)
										}
									})
								}
							})
						}
					}
				})
			}
		})
	})
	return root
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
		Image(item.URL, ImageFit(cfg.imageFit)).Style(
			s.Width(uploaderCell), s.Height(uploaderCell),
		)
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

package antmobile

import (
	"bytes"
	"image"
	"image/color"
	"reflect"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
)

// uiux_uploader_show_failed_test.go 覆盖 ImageUploaderShowFailed(b bool)（Round 14
// C4，本地受控适配）：
//   - 默认 / 显式 true 旧行为逐字节不变（整图 hash 同 Round 11 基线）；
//   - false 时 Failed 项不渲染/不占格/不计 maxCount/不调用 RenderItem 与任何
//     交互回调；仍在 items 信号中，OnChange 的完整 next 保留 Failed 项；
//   - 可见格 index 回调仍为原始 items 下标（可能非连续），朗读名同原始下标；
//   - 仅 Failed 参与隐藏：Uploading 且非 Failed 仍显示；Failed+Uploading 也隐藏；
//   - ShowFailed 为构建期快照：Failed 翻转由同一构建的 Dynamic 重排，切换
//     ShowFailed 需重建；在途 source 仍按旧构建的 ShowFailed 可见计数判定
//     （沿用 Round 11 构建期快照边界，见 uiux_uploader_late_config_test.go）。
//
// 本地 ImageUploadItem 没有 Error 字段：唯一隐藏判据是 Failed，Uploading 不单独
// 隐藏，也不把非 Failed 的上传中项误当作失败。

// ShowFailed(false) 混合场景（3 项：正常 / Failed / Uploading；300×220）整图
// FNV-1a 64 位 hash：可见 [正常, Uploading] 占首两格 + 添加格 → 仅 1 行。
const uploaderShowFailedFalseHash = uint64(0x241c7f3707f6ef09)

var (
	uploaderShowFailedGreen   = color.RGBA{R: 0, G: 200, B: 0, A: 255}
	uploaderShowFailedYellow  = color.RGBA{R: 255, G: 220, B: 0, A: 255}
	uploaderShowFailedMagenta = color.RGBA{R: 255, G: 0, B: 255, A: 255}
	uploaderShowFailedCyan    = color.RGBA{R: 0, G: 200, B: 200, A: 255}
	uploaderShowFailedOrange  = color.RGBA{R: 255, G: 150, B: 0, A: 255}
	uploaderShowFailedPurple  = color.RGBA{R: 128, G: 0, B: 255, A: 255}
	uploaderShowFailedWhite   = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)

func uploaderShowFailedSVG(fill string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="80" viewBox="0 0 80 80"><rect width="80" height="80" fill="` + fill + `"/></svg>`
}

func uploaderShowFailedCountColor(img *image.RGBA, c color.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == c {
				n++
			}
		}
	}
	return n
}

func uploaderShowFailedButtonCount(tt *ui.Tester) (buttons, focusables int) {
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleButton {
			continue
		}
		buttons++
		if a.Focusable {
			focusables++
		}
	}
	return buttons, focusables
}

// TestUIUXMobileImageUploaderShowFailedDefaultPixelsUnchanged 不传 / 显式 true
// 与旧默认整图 hash、像素、可访问树逐字节一致；显式 false 应真正隐藏 Failed
// 并锁定新整图 hash。
func TestUIUXMobileImageUploaderShowFailedDefaultPixelsUnchanged(t *testing.T) {
	newItems := func() *ui.Signal[[]ImageUploadItem] {
		return uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
			ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
			ImageUploadItem{ID: "c", URL: uploaderActionsSVG, Uploading: true},
		)
	}
	def := uploaderActionsTT(t, newItems(), 300, 220)
	explicitTrue := uploaderActionsTT(t, newItems(), 300, 220, ImageUploaderShowFailed(true))
	if !bytes.Equal(def.Image().Pix, explicitTrue.Image().Pix) {
		t.Fatal("ImageUploaderShowFailed(true) 应与未传默认整图逐字节一致")
	}
	if !reflect.DeepEqual(def.AccessAll(), explicitTrue.AccessAll()) {
		t.Fatalf("ImageUploaderShowFailed(true) 不应改变可访问树：def=%+v true=%+v", def.AccessAll(), explicitTrue.AccessAll())
	}
	if got := uploaderRemainingHash(def); got != uploaderRemainingHashDefault {
		t.Fatalf("默认 3 格整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashDefault)
	}
	if got := uploaderRemainingHash(explicitTrue); got != uploaderRemainingHashDefault {
		t.Fatalf("ShowFailed(true) 3 格整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashDefault)
	}

	emptyDef := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100)
	emptyTrue := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100, ImageUploaderShowFailed(true))
	if !bytes.Equal(emptyDef.Image().Pix, emptyTrue.Image().Pix) || !reflect.DeepEqual(emptyDef.AccessAll(), emptyTrue.AccessAll()) {
		t.Fatal("空列表 ShowFailed(true) 应与未传默认整图/可访问树一致")
	}
	if got := uploaderRemainingHash(emptyDef); got != uploaderRemainingHashEmpty {
		t.Fatalf("默认空列表整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashEmpty)
	}
	if got := uploaderRemainingHash(emptyTrue); got != uploaderRemainingHashEmpty {
		t.Fatalf("ShowFailed(true) 空列表整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashEmpty)
	}

	falseTT := uploaderActionsTT(t, newItems(), 300, 220, ImageUploaderShowFailed(false))
	if bytes.Equal(def.Image().Pix, falseTT.Image().Pix) {
		t.Fatal("ShowFailed(false) 隐藏 Failed 应改变混合场景整图")
	}
	if got := uploaderRemainingHash(falseTT); got != uploaderShowFailedFalseHash {
		t.Fatalf("ShowFailed(false) 混合场景整图 hash=%#x，want %#x", got, uploaderShowFailedFalseHash)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseHidesFailedAndReflowsGrid 混合列表
// 中 Failed 不渲染、不占格、不计行数：可见项按原顺序前移，添加格紧跟可见项；
// 隐藏项不调用 RenderItem、无预览/重试/删除入口、颜色不出现。
func TestUIUXMobileImageUploaderShowFailedFalseHidesFailedAndReflowsGrid(t *testing.T) {
	state := []ImageUploadItem{
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		{ID: "b", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "c", URL: uploaderShowFailedSVG("#ffdc00")},
		{ID: "d", URL: uploaderShowFailedSVG("#00c8c8"), Uploading: true},
		{ID: "e", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		{ID: "f", URL: uploaderShowFailedSVG("#8000ff"), Failed: true, Uploading: true},
	}
	var renderIdx []int
	var renderIDs []string
	var previewIdx []int
	var retried []int
	var removed []string
	tt := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 200,
		ImageUploaderShowFailed(false),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIdx = append(previewIdx, index) }),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { retried = append(retried, index) }),
		ImageUploaderOnDelete(func(ImageUploadItem) bool { return true }),
		ImageUploaderOnRemove(func(item ImageUploadItem) { removed = append(removed, item.ID) }),
		ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
			renderIdx = append(renderIdx, index)
			renderIDs = append(renderIDs, item.ID)
			return ui.Element{}
		}),
	)
	// 可见 [a(0), c(2), d(3)]：第 1 行占 3 格；添加格在可见 index3 → 第 2 行首格。
	pv0, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(0))
	if !ok || pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("a 预览应在 {0 0 80 80}，ok=%v bounds=%+v", ok, pv0.Bounds)
	}
	pv2, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(2))
	if !ok || pv2.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
		t.Fatalf("c 预览应前移到 {92 0 80 80}，ok=%v bounds=%+v", ok, pv2.Bounds)
	}
	// 隐藏 Failed (1,4,5) 与上传中 (3) 都不应有预览；隐藏项也不应有重试。
	for _, idx := range []int{1, 3, 4, 5} {
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(idx))
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(idx))
	}
	for i := 0; i < 6; i++ {
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(i))
	}
	add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
	if !ok || add.Bounds != (ui.Rect{X: 0, Y: 92, W: 80, H: 80}) {
		t.Fatalf("添加格应在 {0 92 80 80}（紧跟可见项，不占隐藏 Failed 格），ok=%v bounds=%+v", ok, add.Bounds)
	}
	// 2 预览 + 3 删除（含上传中 d）+ 1 添加；全部可聚焦；无重试按钮。
	if buttons, focusables := uploaderShowFailedButtonCount(tt); buttons != 6 || focusables != 6 {
		t.Fatalf("可见按钮应 6 个且均可聚焦（2 预览+3 删除+1 添加），got buttons=%d focusables=%d", buttons, focusables)
	}

	img := tt.Image()
	if p := img.RGBAAt(40, 40); p != uploaderShowFailedGreen {
		t.Fatalf("首格应为 a（绿），got=%+v", p)
	}
	if p := img.RGBAAt(132, 40); p != uploaderShowFailedYellow {
		t.Fatalf("第二格应前移为 c（黄），got=%+v", p)
	}
	if p := img.RGBAAt(224, 40); p == uploaderShowFailedCyan {
		t.Fatalf("第三格 d 上传中应被遮罩压暗，不应是纯青色，got=%+v", p)
	}
	if !tt.HasText(DefaultLocale().ImageUploaderUploading) {
		t.Fatal("可见的 Uploading 项仍应显示上传中遮罩文案")
	}
	for _, c := range []color.RGBA{uploaderShowFailedMagenta, uploaderShowFailedOrange, uploaderShowFailedPurple} {
		if n := uploaderShowFailedCountColor(img, c); n != 0 {
			t.Fatalf("隐藏 Failed 项的颜色 %+v 不应出现在整图（出现 %d 像素）", c, n)
		}
	}
	// 第二行仅添加格；其后与下方应空白（不产生第 3 行）。
	if p := img.RGBAAt(40, 132); p == uploaderShowFailedWhite {
		t.Fatalf("第二行首格应为添加格中心（非白），got=%+v", p)
	}
	for _, pt := range [][2]int{{92, 132}, {132, 132}, {200, 132}, {40, 190}, {132, 190}} {
		if p := img.RGBAAt(pt[0], pt[1]); p != uploaderShowFailedWhite {
			t.Fatalf("超出可见项+添加格的位置 (%d,%d) 应空白，got=%+v", pt[0], pt[1], p)
		}
	}
	if !reflect.DeepEqual(renderIdx, []int{0, 2, 3}) || !reflect.DeepEqual(renderIDs, []string{"a", "c", "d"}) {
		t.Fatalf("RenderItem 只应为可见项按原始下标调用一次：idx=%v ids=%v", renderIdx, renderIDs)
	}

	// 命中：点击隐藏 b 的原位置 (92,40) 落到前移的 c → 原始 index 2。
	if err := tt.Click(uploaderActionsPreviewName(0)); err != nil {
		t.Fatalf("click preview a: %v", err)
	}
	tt.ClickAt(ui.Point{X: 132, Y: 40})
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{0, 2}) {
		t.Fatalf("预览回调应为原始下标 [0 2]，got=%v", previewIdx)
	}
	// 删除角标只对可见三项生效（a / c / 上传中 d），隐藏 Failed 不进入回调。
	tt.ClickAt(ui.Point{X: 73, Y: 7})
	tt.ClickAt(ui.Point{X: 165, Y: 7})
	tt.ClickAt(ui.Point{X: 257, Y: 7})
	tt.Frame()
	if !reflect.DeepEqual(removed, []string{"a", "c", "d"}) {
		t.Fatalf("删除只应命中可见项 a/c/d，got=%v", removed)
	}
	if len(retried) != 0 {
		t.Fatalf("ShowFailed(false) 下不应有重试回调，got=%v", retried)
	}

	t.Run("columns 2 rows count only visible items", func(t *testing.T) {
		state2 := []ImageUploadItem{
			{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
			{ID: "b", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			{ID: "c", URL: uploaderShowFailedSVG("#ffdc00")},
			{ID: "d", URL: uploaderShowFailedSVG("#00c8c8")},
			{ID: "e", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		}
		var idx []int
		tt2 := uploaderActionsTT(t, uploaderActionsSignal(state2...), 220, 200,
			ImageUploaderShowFailed(false), ImageUploaderColumns(2),
			ImageUploaderOnPreview(func(i int, _ ImageUploadItem) { idx = append(idx, i) }),
		)
		// 可见 a(0), c(2), d(3)：2 列 → row0 a,c；row1 d,添加格。
		pv0 := uploaderActionsButton(t, tt2, uploaderActionsPreviewName(0))
		pv2 := uploaderActionsButton(t, tt2, uploaderActionsPreviewName(2))
		pv3 := uploaderActionsButton(t, tt2, uploaderActionsPreviewName(3))
		add2 := uploaderActionsButton(t, tt2, DefaultLocale().ImageUploaderAdd)
		if pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) || pv2.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) ||
			pv3.Bounds != (ui.Rect{X: 0, Y: 92, W: 80, H: 80}) || add2.Bounds != (ui.Rect{X: 92, Y: 92, W: 80, H: 80}) {
			t.Fatalf("2 列排布应仅按可见项：pv0=%+v pv2=%+v pv3=%+v add=%+v", pv0.Bounds, pv2.Bounds, pv3.Bounds, add2.Bounds)
		}
		for _, hiddenIdx := range []int{1, 4} {
			uploaderActionsNoButton(t, tt2, uploaderActionsPreviewName(hiddenIdx))
		}
		if p := tt2.Image().RGBAAt(40, 132); p != uploaderShowFailedCyan {
			t.Fatalf("row1 col0 应为 d（青），got=%+v", p)
		}
		if p := tt2.Image().RGBAAt(0, 184); p != uploaderShowFailedWhite {
			t.Fatalf("可见 3 项 + 添加格只占 2 行，row2 应空白，got=%+v", p)
		}
		tt2.ClickAt(ui.Point{X: 40, Y: 132}) // d
		tt2.ClickAt(ui.Point{X: 132, Y: 40}) // c
		tt2.Frame()
		if !reflect.DeepEqual(idx, []int{3, 2}) {
			t.Fatalf("2 列命中应按原始下标 [3 2]，got=%v", idx)
		}
	})
}

// TestUIUXMobileImageUploaderShowFailedFalseCallbacksUseOriginalIndex 可见格的
// 预览/删除/RenderItem 都按原始 items 下标；隐藏 Failed 与上传中可见项没有
// 预览；上传中可见项仍可删除；显示顺序按可见子序列。
func TestUIUXMobileImageUploaderShowFailedFalseCallbacksUseOriginalIndex(t *testing.T) {
	state := []ImageUploadItem{
		{ID: "f0", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		{ID: "up", URL: uploaderShowFailedSVG("#00c8c8"), Uploading: true},
		{ID: "b", URL: uploaderShowFailedSVG("#ffdc00")},
	}
	var previewIdx []int
	var previewIDs []string
	var retryIdx []int
	var deleteIDs, removeIDs []string
	var renderIdx []int
	items := uploaderActionsSignal(state...)
	tt := uploaderActionsTT(t, items, 300, 100,
		ImageUploaderShowFailed(false),
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, item ImageUploadItem) {
			previewIdx = append(previewIdx, index)
			previewIDs = append(previewIDs, item.ID)
		}),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { retryIdx = append(retryIdx, index) }),
		ImageUploaderOnDelete(func(item ImageUploadItem) bool {
			deleteIDs = append(deleteIDs, item.ID)
			return true
		}),
		ImageUploaderOnRemove(func(item ImageUploadItem) { removeIDs = append(removeIDs, item.ID) }),
		ImageUploaderRenderItem(func(index int, _ ImageUploadItem) ui.Element {
			renderIdx = append(renderIdx, index)
			return ui.Element{}
		}),
	)
	// 可见：a(原始 1)、up(3)、b(4) 依次在 x0/x92/x184 三格。
	pv1, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(1))
	if !ok || pv1.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("a 应以原始下标 1 生成预览名并位于 {0 0 80 80}，ok=%v bounds=%+v", ok, pv1.Bounds)
	}
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(2))
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(3)) // 上传中优先：无预览
	pv4, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(4))
	if !ok || pv4.Bounds != (ui.Rect{X: 184, Y: 0, W: 80, H: 80}) {
		t.Fatalf("b 应以原始下标 4 生成预览名并位于 {184 0 80 80}，ok=%v bounds=%+v", ok, pv4.Bounds)
	}
	for i := 0; i < 5; i++ {
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(i))
	}
	if !reflect.DeepEqual(renderIdx, []int{1, 3, 4}) {
		t.Fatalf("RenderItem 只应为可见项以原始下标调用 [1 3 4]，got=%v", renderIdx)
	}

	// 预览点击：原始 index 1 / 4；上传中可见项点击无响应；隐藏项不回调。
	if err := tt.Click(uploaderActionsPreviewName(1)); err != nil {
		t.Fatalf("click preview a: %v", err)
	}
	tt.ClickAt(ui.Point{X: 224, Y: 40}) // b
	tt.ClickAt(ui.Point{X: 132, Y: 40}) // up（上传中遮罩）
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{1, 4}) || !reflect.DeepEqual(previewIDs, []string{"a", "b"}) {
		t.Fatalf("预览应收到原始 index/item：idx=%v ids=%v", previewIdx, previewIDs)
	}

	// 删除：a(1) / up(3，上传中仍可删) / b(4)，按原始顺序；隐藏项不参与。
	tt.ClickAt(ui.Point{X: 73, Y: 7})
	tt.ClickAt(ui.Point{X: 165, Y: 7})
	tt.ClickAt(ui.Point{X: 257, Y: 7})
	tt.Frame()
	if !reflect.DeepEqual(deleteIDs, []string{"a", "up", "b"}) || !reflect.DeepEqual(removeIDs, []string{"a", "up", "b"}) {
		t.Fatalf("删除应只对可见项 a/up/b 触发 OnDelete→OnRemove：delete=%v remove=%v", deleteIDs, removeIDs)
	}
	if len(retryIdx) != 0 {
		t.Fatalf("ShowFailed(false) 不应触发 OnRetry，got=%v", retryIdx)
	}

	// 键盘激活原始 idx4 的预览。
	if err := tt.Focus(uploaderActionsPreviewName(4)); err != nil {
		t.Fatalf("focus preview b: %v", err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{1, 4, 4}) || !reflect.DeepEqual(previewIDs, []string{"a", "b", "b"}) {
		t.Fatalf("键盘预览应仍传原始 index 4/item b：idx=%v ids=%v", previewIdx, previewIDs)
	}

	// 组件不替应用改 items：Failed 项及状态保持。
	cur := items.Get()
	if len(cur) != 5 || !cur[0].Failed || !cur[2].Failed || !cur[3].Uploading || cur[1].ID != "a" || cur[4].ID != "b" {
		t.Fatalf("组件不应改 items/Failed 状态，got=%+v", cur)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseTabNavigationOnlyVisible 焦点/Tab
// 只进入可见格按钮：隐藏 Failed 不产生预览/重试/删除节点；可见两格预览可按
// Tab 到达，首个删除角标键盘激活只作用于首个可见项（原始 idx0）。
func TestUIUXMobileImageUploaderShowFailedFalseTabNavigationOnlyVisible(t *testing.T) {
	state := []ImageUploadItem{
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "b", URL: uploaderShowFailedSVG("#ffdc00")},
	}
	deletes, removes := 0, 0
	tt := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 100,
		ImageUploaderShowFailed(false),
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(int, ImageUploadItem) {}),
		ImageUploaderOnDelete(func(ImageUploadItem) bool { deletes++; return true }),
		ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
	)
	pv0 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	pv2 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(2))
	if pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) || pv2.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
		t.Fatalf("可见两格预览应在 {0 0}/{92 0} 80×80：pv0=%+v pv2=%+v", pv0.Bounds, pv2.Bounds)
	}
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(1))
	// 预览×2 + 删除×2 = 4 个可聚焦按钮；隐藏项或添加格不参与。
	if buttons, focusables := uploaderShowFailedButtonCount(tt); buttons != 4 || focusables != 4 {
		t.Fatalf("应只有 4 个可聚焦按钮（2 预览 + 2 删除），got buttons=%d focusables=%d", buttons, focusables)
	}
	seen := map[string]bool{}
	for i := 0; i < 8; i++ {
		tt.Key(0, ui.KeyTab)
		for _, name := range []string{uploaderActionsPreviewName(0), uploaderActionsPreviewName(2)} {
			if tt.Focused(name) {
				seen[name] = true
			}
		}
		if tt.Focused(uploaderActionsPreviewName(1)) || tt.Focused(uploaderActionsRetryName(1)) || tt.Focused(DefaultLocale().ImageUploaderAdd) {
			t.Fatalf("Tab 第 %d 次聚焦了隐藏/不应存在的入口", i+1)
		}
	}
	if !seen[uploaderActionsPreviewName(0)] || !seen[uploaderActionsPreviewName(2)] {
		t.Fatalf("Tab 应能到达两个可见预览入口：seen=%v", seen)
	}
	if err := tt.Focus(DefaultLocale().ImageUploaderDelete); err != nil {
		t.Fatalf("focus delete: %v", err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	tt.KeyRelease(0, ui.KeyEnter)
	tt.Frame()
	if deletes != 1 || removes != 1 {
		t.Fatalf("首个删除角标键盘激活应只触发一次 OnDelete+OnRemove：delete=%d remove=%d", deletes, removes)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseAllFailedShowsOnlyAddAndReadd 单个 /
// 全部 Failed：ShowFailed(false) 时只剩添加格（与空列表同图），无任何预览/重试/
// 删除/RenderItem 调用；添加新项后 OnChange 的 next 保留 Failed 项，新项以原始
// 下标回调并显示在首格。
func TestUIUXMobileImageUploaderShowFailedFalseAllFailedShowsOnlyAddAndReadd(t *testing.T) {
	t.Run("single failed hidden then add new keeps failed in next", func(t *testing.T) {
		failedItem := ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true}
		items := uploaderActionsSignal(failedItem)
		changes := 0
		var last []ImageUploadItem
		preview, retry, deletes, removes, render := 0, 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 300, 200,
			ImageUploaderShowFailed(false),
			ImageUploaderSource(func(pick func(string)) { pick("new.jpg") }),
			ImageUploaderOnChange(func(list []ImageUploadItem) {
				changes++
				last = list
			}),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retry++ }),
			ImageUploaderOnDelete(func(ImageUploadItem) bool { deletes++; return true }),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
			ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
				render++
				if index != 1 || item.ID != "new.jpg" {
					t.Errorf("RenderItem 只应以原始 index=1 收到新项 new.jpg，got index=%d item=%+v", index, item)
				}
				return ui.Element{}
			}),
		)
		// 初始只有添加格（x0,y0）；没有隐藏失败格的任何入口或像素。
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
			t.Fatalf("单 Failed 全隐藏时仅应有添加格于 {0 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
		if buttons, focusables := uploaderShowFailedButtonCount(tt); buttons != 1 || focusables != 1 {
			t.Fatalf("应只有 1 个可聚焦添加按钮，got buttons=%d focusables=%d", buttons, focusables)
		}
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
		uploaderActionsNoButton(t, tt, DefaultLocale().ImageUploaderDelete)
		if render != 0 || preview != 0 || retry != 0 || deletes != 0 || removes != 0 {
			t.Fatalf("隐藏 Failed 不应触发任何渲染/交互回调：render=%d preview=%d retry=%d delete=%d remove=%d", render, preview, retry, deletes, removes)
		}
		if n := uploaderShowFailedCountColor(tt.Image(), uploaderShowFailedMagenta); n != 0 {
			t.Fatalf("隐藏 Failed 的洋红不应出现，got %d 像素", n)
		}

		// 点击添加 → new.jpg 追加在 Failed 之后；可见的只有 new（原始 idx1）。
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add: %v", err)
		}
		tt.Frame()
		wantNew := ImageUploadItem{ID: "new.jpg", URL: "new.jpg"}
		got := items.Get()
		if len(got) != 2 || got[0] != failedItem || got[1] != wantNew {
			t.Fatalf("追加后 items 应保留 Failed 并追加 new：got=%+v", got)
		}
		if changes != 1 || len(last) != 2 || last[0] != failedItem || last[1] != wantNew {
			t.Fatalf("OnChange 应调用一次并收到含隐藏 Failed 的完整 next：changes=%d last=%+v", changes, last)
		}
		if render != 1 {
			t.Fatalf("新可见项应以原始 idx1 调用 RenderItem 一次，got=%d", render)
		}
		if n := uploaderShowFailedCountColor(tt.Image(), uploaderShowFailedMagenta); n != 0 {
			t.Fatalf("隐藏 Failed 的洋红仍不应出现，got %d 像素", n)
		}
		pv, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(1))
		if !ok || pv.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
			t.Fatalf("新项应以原始下标 1 出现在首格预览：ok=%v bounds=%+v", ok, pv.Bounds)
		}
		add, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("新项后添加格应移到第二格 {92 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
		// 预览/删除新项只回调新项，不涉及隐藏 Failed。
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.Frame()
		if preview != 1 {
			t.Fatalf("新项预览应 +1，got=%d", preview)
		}
		tt.ClickAt(ui.Point{X: 73, Y: 7})
		tt.Frame()
		if deletes != 1 || removes != 1 {
			t.Fatalf("新项删除应只 +1 OnDelete/OnRemove：delete=%d remove=%d", deletes, removes)
		}
		if got := items.Get(); len(got) != 2 || !got[0].Failed || got[0].URL != failedItem.URL || got[1] != wantNew {
			t.Fatalf("交互后 items 应保持 Failed 与 new 不变（旧应用驱动模型），got=%+v", got)
		}
	})

	t.Run("all failed renders same as empty add-only cell", func(t *testing.T) {
		state := []ImageUploadItem{
			{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
			{ID: "f3", URL: uploaderShowFailedSVG("#8000ff"), Failed: true, Uploading: true},
		}
		items := uploaderActionsSignal(state...)
		render, preview, retry, deletes := 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 300, 200,
			ImageUploaderShowFailed(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retry++ }),
			ImageUploaderOnDelete(func(ImageUploadItem) bool { deletes++; return true }),
			ImageUploaderRenderItem(func(int, ImageUploadItem) ui.Element { render++; return ui.Element{} }),
		)
		empty := uploaderActionsTT(t, uploaderActionsSignal(), 300, 200)
		if !bytes.Equal(tt.Image().Pix, empty.Image().Pix) {
			t.Fatal("全部 Failed + ShowFailed(false) 的整图应与空列表（仅添加格）逐字节一致")
		}
		if !reflect.DeepEqual(tt.AccessAll(), empty.AccessAll()) {
			t.Fatalf("全部 Failed 隐藏后应只有添加格的可访问树：got=%+v want=%+v", tt.AccessAll(), empty.AccessAll())
		}
		if buttons, focusables := uploaderShowFailedButtonCount(tt); buttons != 1 || focusables != 1 {
			t.Fatalf("全部 Failed 时仅添加格按钮，got buttons=%d focusables=%d", buttons, focusables)
		}
		if render != 0 || preview != 0 || retry != 0 || deletes != 0 {
			t.Fatalf("全部 Failed 不应调用 RenderItem/预览/重试/删除：render=%d preview=%d retry=%d delete=%d", render, preview, retry, deletes)
		}
		// 点添加格（未配 source）不改 items、不清理 Failed。
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.Frame()
		if got := items.Get(); len(got) != 3 || !got[0].Failed || !got[1].Failed || !got[2].Failed {
			t.Fatalf("不应自动清理 Failed，got=%+v", got)
		}
	})

	t.Run("all failed with showUpload false is empty like no items", func(t *testing.T) {
		items := uploaderActionsSignal(
			ImageUploadItem{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			ImageUploadItem{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		)
		tt := uploaderActionsTT(t, items, 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false),
		)
		empty := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false),
		)
		if !bytes.Equal(tt.Image().Pix, empty.Image().Pix) {
			t.Fatal("全部 Failed + ShowUpload(false) 应不渲染任何行（整图与空列表同）")
		}
		if !reflect.DeepEqual(tt.AccessAll(), empty.AccessAll()) {
			t.Fatal("全部 Failed + ShowUpload(false) 应无可访问节点")
		}
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton {
				t.Fatalf("不应有按钮节点：%+v", a)
			}
		}
		if got := items.Get(); len(got) != 2 || !got[0].Failed || !got[1].Failed {
			t.Fatalf("空态仍应保留 Failed items，got=%+v", got)
		}
	})
}

// TestUIUXMobileImageUploaderShowFailedFalseMaxCountCountsOnlyVisible maxCount
// 只计可见（非 Failed）项：2 Failed + 1 正常 + MaxCount(2) 仍可再添加 1 项；之后
// 可见满额隐藏添加格，迟到项 exceed=1；OnChange 保留 Failed；MaxCount(0) 不限。
func TestUIUXMobileImageUploaderShowFailedFalseMaxCountCountsOnlyVisible(t *testing.T) {
	t.Run("maxCount 2 with hidden failed allows one more then exceeds", func(t *testing.T) {
		failed1 := ImageUploadItem{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true}
		failed2 := ImageUploadItem{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true}
		normal := ImageUploadItem{ID: "a", URL: uploaderShowFailedSVG("#00c800")}
		items := uploaderActionsSignal(failed1, normal, failed2)
		var picks []func(string)
		changes := 0
		var last []ImageUploadItem
		var exceedVals []int
		tt := uploaderActionsTT(t, items, 300, 200,
			ImageUploaderShowFailed(false),
			ImageUploaderMaxCount(2),
			ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
			ImageUploaderOnChange(func(list []ImageUploadItem) {
				changes++
				last = list
			}),
			ImageUploaderOnCountExceed(func(n int) { exceedVals = append(exceedVals, n) }),
		)
		// 隐藏 f1/f2 后仅 1 个可见项（normal，原始 idx1）→ 添加格位于可见 index1 (x92,y0)。
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("2 Failed + 1 正常 + MaxCount(2) 应显示添加格于 {92 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add: %v", err)
		}
		if len(picks) != 1 {
			t.Fatalf("应捕获 1 个 source 回调，got=%d", len(picks))
		}
		picks[0]("b.jpg")
		tt.Frame()
		wantB := ImageUploadItem{ID: "b.jpg", URL: "b.jpg"}
		got := items.Get()
		if len(got) != 4 || got[0] != failed1 || got[1] != normal || got[2] != failed2 || got[3] != wantB {
			t.Fatalf("可见未满（1→2）应接受 b.jpg 并保留 Failed：got=%+v", got)
		}
		if changes != 1 || len(last) != 4 || last[0] != failed1 || last[2] != failed2 || last[3] != wantB {
			t.Fatalf("OnChange 应一次并收到含 Failed 的完整 next：changes=%d last=%+v", changes, last)
		}
		if len(exceedVals) != 0 {
			t.Fatalf("未超限不应调用 OnCountExceed，got=%v", exceedVals)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("2 个可见项满 MaxCount(2) 后应隐藏添加格（隐藏 Failed 不占位）")
		}
		// 同一迟到闭包再交付第 3 个可见项：exceed = 2+1-2 = 1（不是 4+1-2=3）。
		picks[0]("c.jpg")
		tt.Frame()
		if got := items.Get(); len(got) != 4 || got[3] != wantB {
			t.Fatalf("超过可见上限的 c.jpg 不应加入，got=%+v", got)
		}
		if changes != 1 || !reflect.DeepEqual(exceedVals, []int{1}) {
			t.Fatalf("应调用 OnCountExceed(1) 一次且不调 OnChange：changes=%d vals=%v", changes, exceedVals)
		}
	})

	t.Run("maxCount 0 unlimited with hidden failed", func(t *testing.T) {
		items := uploaderActionsSignal(
			ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			ImageUploadItem{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		)
		n, changes, exceeds := 0, 0, 0
		tt := uploaderActionsTT(t, items, 300, 200,
			ImageUploaderShowFailed(false), ImageUploaderMaxCount(0),
			ImageUploaderSource(func(pick func(string)) {
				n++
				pick("new-" + strconv.Itoa(n) + ".jpg")
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
			ImageUploaderOnCountExceed(func(int) { exceeds++ }),
		)
		for i := 0; i < 2; i++ {
			if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
				t.Fatalf("click add %d: %v", i+1, err)
			}
			tt.Frame()
		}
		got := items.Get()
		if len(got) != 4 || got[0].ID != "f" || !got[0].Failed || got[1].ID != "a" ||
			got[2].URL != "new-1.jpg" || got[3].URL != "new-2.jpg" {
			t.Fatalf("MaxCount(0) 应不限并可连续追加 2 项（保留 Failed）：got=%+v", got)
		}
		if changes != 2 || exceeds != 0 {
			t.Fatalf("MaxCount(0) 追加 2 项：changes=%d exceeds=%d，want 2/0", changes, exceeds)
		}
		// 可见 3 项 + 添加格 → 2 行：添加格第 2 行首格 {0 92 80 80}。
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 0, Y: 92, W: 80, H: 80}) {
			t.Fatalf("MaxCount(0) 下可见 3 项后添加格应仍在 {0 92 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
	})
}

// TestUIUXMobileImageUploaderShowFailedFalseOnCountExceedUsesVisibleCount 可见
// 计数满额时迟到结果只按可见数报告 exceed（2 可见 + 2 隐藏 Failed、MaxCount2 →
// exceed=1 而非 3）；把可见项翻转成 Failed 后添加格恢复，旧迟到闭包可加入。
func TestUIUXMobileImageUploaderShowFailedFalseOnCountExceedUsesVisibleCount(t *testing.T) {
	items := uploaderActionsSignal()
	var picks []func(string)
	changes := 0
	var vals []int
	tt := uploaderActionsTT(t, items, 300, 100,
		ImageUploaderShowFailed(false), ImageUploaderMaxCount(2),
		ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		ImageUploaderOnCountExceed(func(n int) { vals = append(vals, n) }),
	)
	for i := 0; i < 2; i++ {
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add %d: %v", i+1, err)
		}
	}
	if len(picks) != 2 {
		t.Fatalf("应捕获 2 个 source 回调，got=%d", len(picks))
	}
	// 2 隐藏 Failed + 2 可见 = 4 项：可见计数已满 2 → 添加格应隐藏。
	items.Set([]ImageUploadItem{
		{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		{ID: "b", URL: uploaderShowFailedSVG("#ffdc00")},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("可见计数 2 已满 MaxCount(2) 时应隐藏添加格（尽管总 items=4）")
	}
	// 迟到 c：按可见 2 + 1 - 2 = 1 丢弃，而不是按总 4 + 1 - 2 = 3。
	picks[0]("c.jpg")
	tt.Frame()
	got := items.Get()
	if len(got) != 4 || got[0].ID != "f1" || !got[0].Failed || got[3].ID != "b" {
		t.Fatalf("超可见上限的 c 不应加入且 Failed 保留：got=%+v", got)
	}
	if changes != 0 || !reflect.DeepEqual(vals, []int{1}) {
		t.Fatalf("超限应只按可见计数报 exceed=1：changes=%d vals=%v", changes, vals)
	}
	// 把 b 翻转为 Failed：可见计数 1 → 添加格恢复。
	items.Set([]ImageUploadItem{
		{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
		{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		{ID: "b", URL: uploaderShowFailedSVG("#ffdc00"), Failed: true},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
		t.Fatal("可见计数降到 1 后（MaxCount=2）添加格应恢复")
	}
	// 旧闭包再交付 d：可见 1 + 1 = 2 ≤ 2 → 接受；next 保留全部 Failed。
	picks[1]("d.jpg")
	tt.Frame()
	got = items.Get()
	if len(got) != 5 || got[0].ID != "f1" || got[2].ID != "f2" || !got[3].Failed || got[4].ID != "d.jpg" {
		t.Fatalf("可见计数降到 1 后迟到 d 应加入并保留 Failed：got=%+v", got)
	}
	if changes != 1 || !reflect.DeepEqual(vals, []int{1}) {
		t.Fatalf("接受 d 后：changes=%d vals=%v，want 1/[1]", changes, vals)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseBeforeAddStillPrecedesVisibleCap
// BeforeAdd 仍先于可见上限检查：满额时拒绝不误报超限；放行后才 OnCountExceed(1)
// （可见 1 + 1 - 1，而不是计入隐藏 Failed 的 3）。
func TestUIUXMobileImageUploaderShowFailedFalseBeforeAddStillPrecedesVisibleCap(t *testing.T) {
	items := uploaderActionsSignal(
		ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
	)
	var picks []func(string)
	var trace []string
	allow := false
	tt := uploaderActionsTT(t, items, 300, 100,
		ImageUploaderShowFailed(false), ImageUploaderMaxCount(1),
		ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
		ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
			trace = append(trace, "before:"+item.ID)
			return allow
		}),
		ImageUploaderOnCountExceed(func(n int) { trace = append(trace, "exceed:"+strconv.Itoa(n)) }),
		ImageUploaderOnChange(func([]ImageUploadItem) { trace = append(trace, "change") }),
	)
	for i := 0; i < 2; i++ {
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add %d: %v", i+1, err)
		}
	}
	if len(picks) != 2 {
		t.Fatalf("应捕获 2 个 source 回调，got=%d", len(picks))
	}
	// 交付前外部加 1 个可见项：可见=1 满额，隐藏 Failed 不计；添加格隐藏。
	items.Set([]ImageUploadItem{
		{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
		{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
	})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("可见满额（MaxCount=1）时不应显示添加格")
	}
	allow = false
	picks[0]("reject.jpg")
	tt.Frame()
	if !reflect.DeepEqual(trace, []string{"before:reject.jpg"}) {
		t.Fatalf("满额 + BeforeAdd 拒绝应只调用 BeforeAdd（不报超限）：trace=%v", trace)
	}
	if got := items.Get(); len(got) != 2 || got[0].ID != "f" || !got[0].Failed || got[1].ID != "a" {
		t.Fatalf("被拒绝结果不应改 items：got=%+v", got)
	}
	trace = nil
	allow = true
	picks[1]("over.jpg")
	tt.Frame()
	if !reflect.DeepEqual(trace, []string{"before:over.jpg", "exceed:1"}) {
		t.Fatalf("满额 + BeforeAdd 放行应顺序 before → exceed:1（按可见 1+1-1），got=%v", trace)
	}
	if got := items.Get(); len(got) != 2 || got[0].ID != "f" || got[1].ID != "a" {
		t.Fatalf("超限迟到项不应改 items：got=%+v", got)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseFailedFlipReflowsAndTrueRestores
// Failed 标志翻转由同一构建的 Dynamic 自动重排/重编号（原始下标不变），不调用
// OnChange；重建为 ShowFailed(true) 后全部（含 Failed）恢复显示、旧红边/重试等
// 旧行为恢复。
func TestUIUXMobileImageUploaderShowFailedFalseFailedFlipReflowsAndTrueRestores(t *testing.T) {
	greenItem := ImageUploadItem{ID: "a", URL: uploaderShowFailedSVG("#00c800")}
	magentaItem := ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true}
	yellowItem := ImageUploadItem{ID: "b", URL: uploaderShowFailedSVG("#ffdc00")}
	items := uploaderActionsSignal(greenItem, magentaItem, yellowItem)
	var previewIdx []int
	var renderIdx []int
	changes := 0
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderShowFailed(false),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIdx = append(previewIdx, index) }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		ImageUploaderRenderItem(func(index int, _ ImageUploadItem) ui.Element {
			renderIdx = append(renderIdx, index)
			return ui.Element{}
		}),
	)
	if p := tt.Image().RGBAAt(40, 40); p != uploaderShowFailedGreen {
		t.Fatalf("初始首格应为 a（绿），got=%+v", p)
	}
	if p := tt.Image().RGBAAt(132, 40); p != uploaderShowFailedYellow {
		t.Fatalf("初始 b 应前移到第二格（黄），got=%+v", p)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(1)); ok {
		t.Fatal("初始隐藏的 f 不应有预览入口")
	}
	if !reflect.DeepEqual(renderIdx, []int{0, 2}) {
		t.Fatalf("初始 RenderItem 应只收到可见原始下标 [0 2]，got=%v", renderIdx)
	}

	// 翻转 f.Failed=false → 三项可见：x0 绿、x92 洋红、x184 黄；添加格移到 x0,y92。
	items.Set([]ImageUploadItem{greenItem, {ID: "f", URL: magentaItem.URL}, yellowItem})
	tt.Frame()
	if p := tt.Image().RGBAAt(132, 40); p != uploaderShowFailedMagenta {
		t.Fatalf("f 翻转可见后第二格应为洋红，got=%+v", p)
	}
	if pv, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(1)); !ok || pv.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
		t.Fatalf("f 可见后预览应按原始下标 1 在 {92 0 80 80}：ok=%v bounds=%+v", ok, pv.Bounds)
	}
	if add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok || add.Bounds != (ui.Rect{X: 0, Y: 92, W: 80, H: 80}) {
		t.Fatalf("3 项可见后添加格应在 {0 92 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
	}
	if !reflect.DeepEqual(renderIdx, []int{0, 2, 0, 1, 2}) {
		t.Fatalf("f 可见后 RenderItem 应以 [0 1 2] 重建，got=%v", renderIdx)
	}
	tt.ClickAt(ui.Point{X: 132, Y: 40}) // 洋红格（原始 idx1）
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{1}) {
		t.Fatalf("点击洋红格应回调原始 index 1，got=%v", previewIdx)
	}

	// 翻转 a.Failed=true → 可见 f(1), b(2)：x0 洋红、x92 黄；添加格 x184。
	items.Set([]ImageUploadItem{{ID: "a", URL: greenItem.URL, Failed: true}, {ID: "f", URL: magentaItem.URL}, yellowItem})
	tt.Frame()
	if p := tt.Image().RGBAAt(40, 40); p != uploaderShowFailedMagenta {
		t.Fatalf("a 翻转隐藏后首格应为洋红（f），got=%+v", p)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(0)); ok {
		t.Fatal("a 隐藏后不应有原始 idx0 的预览入口")
	}
	if pv, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(1)); !ok || pv.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("f 应前移到首格（原始下标 1）：ok=%v bounds=%+v", ok, pv.Bounds)
	}
	if !reflect.DeepEqual(renderIdx[len(renderIdx)-2:], []int{1, 2}) {
		t.Fatalf("a 隐藏后 RenderItem 应以 [1 2] 重建，got=%v", renderIdx)
	}
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{1, 1}) {
		t.Fatalf("前移后的 f 点击仍应回调原始 index 1，got=%v", previewIdx)
	}
	if changes != 0 {
		t.Fatalf("外部 Failed 翻转不应调用 OnChange，got=%d", changes)
	}
	if got := items.Get(); len(got) != 3 || !got[0].Failed || got[1].Failed || got[2].Failed {
		t.Fatalf("Failed 翻转应只由应用信号驱动，组件不改：got=%+v", got)
	}

	// 重建为 ShowFailed(true)：全部恢复显示，旧红边 / 预览 / 重试语义回归。
	retried := 0
	restoredPreview := 0
	restored := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderShowFailed(true),
		ImageUploaderOnPreview(func(int, ImageUploadItem) { restoredPreview++ }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
	)
	for i := 0; i < 3; i++ {
		uploaderActionsButton(t, restored, uploaderActionsPreviewName(i))
	}
	addR, ok := restored.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
	if !ok || addR.Bounds != (ui.Rect{X: 0, Y: 92, W: 80, H: 80}) {
		t.Fatalf("ShowFailed(true) 后 3 项 + 添加格应在 {0 92 80 80}：ok=%v bounds=%+v", ok, addR.Bounds)
	}
	// a 为 Failed 且 OnRetry 打开：中心被重试遮罩覆盖，取重试圆外 (12,40) 验绿。
	if p := restored.Image().RGBAAt(12, 40); p != uploaderShowFailedGreen {
		t.Fatalf("恢复后首格 a 重试圆外应为绿（带失败红边），got=%+v", p)
	}
	if p := restored.Image().RGBAAt(0, 40); p.R != 255 || p.G != 0 || p.B != 0 {
		t.Fatalf("恢复后 a 失败格旧红边应保留在 (0,40)，got=%+v", p)
	}
	// 失败格中心被重试圆覆盖：点重试圆外左侧（12,40）命中预览层。
	restored.ClickAt(ui.Point{X: 12, Y: 40})
	restored.Frame()
	if restoredPreview != 1 {
		t.Fatalf("ShowFailed(true) 失败格预览应回调一次，got=%d", restoredPreview)
	}
	if retried != 0 {
		t.Fatalf("未点重试按钮不应触发 OnRetry，got=%d", retried)
	}
}

// TestUIUXMobileImageUploaderShowFailedFalseCombinesOldOptions ShowFailed(false)
// 与 ShowUpload(false) / DisableUpload(true) / Deletable(false) 的组合按旧规则
// 优先：ShowUpload(false) 隐藏添加格（全失败时根高 0）；DisableUpload 仅禁用
// 添加格且其可见名额按非 Failed 计；Deletable(false) 只去掉可见格角标。
func TestUIUXMobileImageUploaderShowFailedFalseCombinesOldOptions(t *testing.T) {
	t.Run("showUpload false hides add and all-failed list renders nothing", func(t *testing.T) {
		mixed := []ImageUploadItem{
			{ID: "a", URL: uploaderShowFailedSVG("#00c800")},
			{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			{ID: "b", URL: uploaderShowFailedSVG("#ffdc00")},
		}
		var renderIdx []int
		tt := uploaderActionsTT(t, uploaderActionsSignal(mixed...), 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) {}),
			ImageUploaderRenderItem(func(index int, _ ImageUploadItem) ui.Element {
				renderIdx = append(renderIdx, index)
				return ui.Element{}
			}),
		)
		pv0 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
		pv2 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(2))
		if pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) || pv2.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("ShowUpload(false) 应只留可见两格：pv0=%+v pv2=%+v", pv0.Bounds, pv2.Bounds)
		}
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(1))
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("ShowUpload(false) 即使可见未满也不应显示添加格")
		}
		if !reflect.DeepEqual(renderIdx, []int{0, 2}) {
			t.Fatalf("ShowUpload(false) + ShowFailed(false) RenderItem 应只收到 [0 2]，got=%v", renderIdx)
		}
		if p := tt.Image().RGBAAt(224, 40); p != uploaderShowFailedWhite {
			t.Fatalf("ShowUpload(false) 后原添加格位置应空白，got=%+v", p)
		}
		// 全失败 + ShowUpload(false) → 与空列表同（不渲染任何行）。
		allFailed := uploaderActionsSignal(
			ImageUploadItem{ID: "f1", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			ImageUploadItem{ID: "f2", URL: uploaderShowFailedSVG("#ff9600"), Failed: true},
		)
		afTT := uploaderActionsTT(t, allFailed, 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false))
		emptyTT := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false))
		if !bytes.Equal(afTT.Image().Pix, emptyTT.Image().Pix) {
			t.Fatal("全失败 + ShowUpload(false) 应与空列表 ShowUpload(false) 整图一致（根高 0 空白）")
		}
		if !reflect.DeepEqual(afTT.AccessAll(), emptyTT.AccessAll()) {
			t.Fatal("全失败 + ShowUpload(false) 不应有可访问节点")
		}
		if _, ok := afTT.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("ShowUpload(false) 不应有添加按钮")
		}
	})

	t.Run("disable upload keeps disabled add positioned by visible count", func(t *testing.T) {
		normal := ImageUploadItem{ID: "a", URL: uploaderShowFailedSVG("#00c800")}
		items := uploaderActionsSignal(
			ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			normal,
		)
		preview, retry, deletes, removes, source := 0, 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 300, 200,
			ImageUploaderShowFailed(false), ImageUploaderDisableUpload(true),
			ImageUploaderSource(func(pick func(string)) { source++; pick("x.jpg") }),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retry++ }),
			ImageUploaderOnDelete(func(ImageUploadItem) bool { deletes++; return true }),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
		)
		// 可见 1 项（normal，原始 idx1）→ a 在 x0；添加格在可见 index1 (x92) 且禁用。
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !add.Disabled || add.Focusable || add.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("DisableUpload+ShowFailed(false) 添加格应位于 {92 0 80 80} 且 Disabled/不可聚焦：%+v ok=%v", add, ok)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, uploaderActionsPreviewName(0)); ok {
			t.Fatal("隐藏 Failed 不应有原始 idx0 预览")
		}
		pv := uploaderActionsButton(t, tt, uploaderActionsPreviewName(1))
		if pv.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
			t.Fatalf("normal 应前移到首格：%+v", pv.Bounds)
		}
		tt.ClickAt(ui.Point{X: 132, Y: 40}) // 禁用添加格中心
		tt.Frame()
		if source != 0 {
			t.Fatalf("禁用添加格不应调用 Source，got=%d", source)
		}
		tt.ClickAt(ui.Point{X: 40, Y: 40}) // normal 预览
		tt.Frame()
		if preview != 1 {
			t.Fatalf("禁用添加不影响可见格预览，got=%d", preview)
		}
		tt.ClickAt(ui.Point{X: 73, Y: 7}) // normal 删除角标
		tt.Frame()
		if deletes != 1 || removes != 1 || retry != 0 {
			t.Fatalf("禁用添加不影响可见格删除：delete=%d remove=%d retry=%d", deletes, removes, retry)
		}
		if got := items.Get(); len(got) != 2 || !got[0].Failed || got[1] != normal {
			t.Fatalf("items 应保持 Failed+normal，got=%+v", got)
		}
	})

	t.Run("deletable false leaves preview on visible cells and no delete for hidden", func(t *testing.T) {
		state := []ImageUploadItem{
			{ID: "f", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true},
			{ID: "a", URL: uploaderShowFailedSVG("#ffdc00")},
			{ID: "b", URL: uploaderShowFailedSVG("#00c800")},
		}
		var previewIdx []int
		deletes, removes := 0, 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 100,
			ImageUploaderShowFailed(false), ImageUploaderShowUpload(false), ImageUploaderDeletable(false),
			ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIdx = append(previewIdx, index) }),
			ImageUploaderOnDelete(func(ImageUploadItem) bool { deletes++; return true }),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
		)
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderDelete); ok {
			t.Fatal("Deletable(false) 不应有删除角标")
		}
		pv1 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(1))
		pv2 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(2))
		if pv1.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) || pv2.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("Deletable(false) 下可见预览应保留：pv1=%+v pv2=%+v", pv1.Bounds, pv2.Bounds)
		}
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.ClickAt(ui.Point{X: 132, Y: 40})
		tt.Frame()
		if !reflect.DeepEqual(previewIdx, []int{1, 2}) || deletes != 0 || removes != 0 {
			t.Fatalf("Deletable(false)+ShowFailed(false) 只能预览可见格：idx=%v delete=%d remove=%d", previewIdx, deletes, removes)
		}
	})
}

// TestUIUXMobileImageUploaderShowFailedLateSourceBuildBoundary ShowFailed 是
// 构建期快照：旧构建已发起的在途 source 仍按旧构建的 ShowFailed 可见计数 /
// 旧 maxCount / 旧 BeforeAdd 判定，新构建的 ShowFailed 不追溯改变旧结果；
// 新构建自己的结果按新构建的可见计数判定。
func TestUIUXMobileImageUploaderShowFailedLateSourceBuildBoundary(t *testing.T) {
	t.Run("old showFailed false in-flight accepted under old visible cap", func(t *testing.T) {
		failed := ImageUploadItem{ID: "F", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true}
		normal := ImageUploadItem{ID: "A", URL: uploaderShowFailedSVG("#00c800")}
		items := uploaderActionsSignal(failed, normal)
		stage := ui.NewSignal(0)
		var oldPicks, newPicks []func(string)
		var oldBefore, newBefore []string
		oldChanges, newChanges := 0, 0
		oldExceeds, newExceeds := 0, 0
		var oldLast, newLast []ImageUploadItem
		build := func(v int) []ImageUploaderOption {
			if v == 0 {
				return []ImageUploaderOption{
					ImageUploaderShowFailed(false), ImageUploaderMaxCount(2),
					ImageUploaderSource(func(pick func(string)) { oldPicks = append(oldPicks, pick) }),
					ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
						oldBefore = append(oldBefore, item.ID)
						return true
					}),
					ImageUploaderOnChange(func(list []ImageUploadItem) {
						oldChanges++
						oldLast = list
					}),
					ImageUploaderOnCountExceed(func(int) { oldExceeds++ }),
				}
			}
			return []ImageUploaderOption{
				ImageUploaderShowFailed(true), ImageUploaderMaxCount(2),
				ImageUploaderSource(func(pick func(string)) { newPicks = append(newPicks, pick) }),
				ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
					newBefore = append(newBefore, item.ID)
					return true
				}),
				ImageUploaderOnChange(func(list []ImageUploadItem) {
					newChanges++
					newLast = list
				}),
				ImageUploaderOnCountExceed(func(int) { newExceeds++ }),
			}
		}
		tt := uploaderLateConfigTT(t, items, stage, build, 300, 100)
		// 旧构建 ShowFailed(false)：仅 A 可见（原始 idx1→首格 x0），可见 1 < MaxCount2
		// → 添加格在可见 index1 (x92)。
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("旧构建 ShowFailed(false) 添加格应在 {92 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("旧构建 click add: %v", err)
		}
		if len(oldPicks) != 1 {
			t.Fatalf("旧构建点击应捕获 1 个 source 回调，got=%d", len(oldPicks))
		}
		// 重建 ShowFailed(true)：F、A 都可见（2 项＝MaxCount2）→ 无添加格。
		stage.Set(1)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("新构建 ShowFailed(true) 下 F+A 已满 MaxCount(2)，不应有添加格")
		}
		// 旧在途结果按旧 showFailed=false 可见计数：1 可见 + 1 = 2 ≤ 2 → 接受，
		// next 保留 F；若误用新 ShowFailed(true) 会按 2+1-2=1 拒绝。
		oldPicks[0]("late.jpg")
		tt.Frame()
		want := ImageUploadItem{ID: "late.jpg", URL: "late.jpg"}
		got := items.Get()
		if len(got) != 3 || got[0] != failed || got[1] != normal || got[2] != want {
			t.Fatalf("旧在途结果应按旧 ShowFailed(false) 快照接受并保留 F，got=%+v", got)
		}
		if !reflect.DeepEqual(oldBefore, []string{"late.jpg"}) || oldChanges != 1 || len(oldLast) != 3 || oldLast[2] != want || oldExceeds != 0 {
			t.Fatalf("旧快照回调应执行一次：before=%v changes=%d last=%+v exceeds=%d", oldBefore, oldChanges, oldLast, oldExceeds)
		}
		if len(newBefore) != 0 || newChanges != 0 || newExceeds != 0 || newLast != nil {
			t.Fatalf("新构建配置不应误判旧在途结果：before=%v changes=%d exceeds=%d last=%+v", newBefore, newChanges, newExceeds, newLast)
		}
		// 新构建 ShowFailed(true) 渲染 3 项（F 在首格，保留红边/洋红中心），无添加格。
		if p := tt.Image().RGBAAt(40, 40); p != uploaderShowFailedMagenta {
			t.Fatalf("新构建 ShowFailed(true) 应把 F 显示回首格（洋红），got=%+v", p)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("新构建可见 3 项 > MaxCount(2) 不应显示添加格")
		}
	})

	t.Run("old showFailed true in-flight rejected under old full count even after new hides failed", func(t *testing.T) {
		normal := ImageUploadItem{ID: "A", URL: uploaderShowFailedSVG("#00c800")}
		failed := ImageUploadItem{ID: "F", URL: uploaderShowFailedSVG("#ff00ff"), Failed: true}
		items := uploaderActionsSignal(normal)
		stage := ui.NewSignal(0)
		var oldPicks, newPicks []func(string)
		var oldBefore, newBefore []string
		oldChanges, newChanges := 0, 0
		oldExceeds, newExceeds := 0, 0
		var oldVals, newVals []int
		build := func(v int) []ImageUploaderOption {
			if v == 0 {
				// 旧构建未传 ShowFailed → 默认 true（全部计数）。
				return []ImageUploaderOption{
					ImageUploaderMaxCount(2),
					ImageUploaderSource(func(pick func(string)) { oldPicks = append(oldPicks, pick) }),
					ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
						oldBefore = append(oldBefore, item.ID)
						return true
					}),
					ImageUploaderOnChange(func([]ImageUploadItem) { oldChanges++ }),
					ImageUploaderOnCountExceed(func(n int) {
						oldExceeds++
						oldVals = append(oldVals, n)
					}),
				}
			}
			return []ImageUploaderOption{
				ImageUploaderShowFailed(false), ImageUploaderMaxCount(2),
				ImageUploaderSource(func(pick func(string)) { newPicks = append(newPicks, pick) }),
				ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
					newBefore = append(newBefore, item.ID)
					return true
				}),
				ImageUploaderOnChange(func([]ImageUploadItem) { newChanges++ }),
				ImageUploaderOnCountExceed(func(n int) {
					newExceeds++
					newVals = append(newVals, n)
				}),
			}
		}
		tt := uploaderLateConfigTT(t, items, stage, build, 300, 100)
		// 旧构建 ShowFailed(true)：1 项 → 添加格 x92；点击捕获在途 source。
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("旧构建 click add: %v", err)
		}
		if len(oldPicks) != 1 {
			t.Fatalf("旧构建点击应捕获 1 个 source 回调，got=%d", len(oldPicks))
		}
		// 交付前外部加 Failed F：旧构建（true）计 2 项已满 → 添加格隐藏。
		items.Set([]ImageUploadItem{normal, failed})
		tt.Frame()
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("旧构建 ShowFailed(true) 下 A+F 已满 MaxCount(2)，不应有添加格")
		}
		// 重建 ShowFailed(false)：A 可见 1 项 → 新构建添加格出现（隐藏 F 不计）。
		stage.Set(1)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || add.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("新构建 ShowFailed(false) 添加格应在 {92 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
		}
		// 旧在途结果按旧 showFailed=true 的 len=2 计 → exceed=2+1-2=1 丢弃；
		// 若误用新 ShowFailed(false) 会把可见 1 当未满而接受。
		oldPicks[0]("oldlate.jpg")
		tt.Frame()
		got := items.Get()
		if len(got) != 2 || got[0] != normal || got[1] != failed {
			t.Fatalf("旧在途结果应按旧 ShowFailed(true) 满额被拒绝，got=%+v", got)
		}
		if oldChanges != 0 || oldExceeds != 1 || !reflect.DeepEqual(oldVals, []int{1}) || !reflect.DeepEqual(oldBefore, []string{"oldlate.jpg"}) {
			t.Fatalf("旧快照应按旧上限拒绝：before=%v changes=%d exceeds=%d vals=%v", oldBefore, oldChanges, oldExceeds, oldVals)
		}
		if newChanges != 0 || newExceeds != 0 || len(newVals) != 0 || len(newBefore) != 0 {
			t.Fatalf("新构建回调不应参与旧结果：before=%v changes=%d exceeds=%d vals=%v", newBefore, newChanges, newExceeds, newVals)
		}
		// 新构建自己的结果按 ShowFailed(false) 可见计数：1 可见 + 1 = 2 ≤ 2 接受。
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("新构建 click add: %v", err)
		}
		if len(newPicks) != 1 {
			t.Fatalf("新构建点击应捕获 1 个 source 回调，got=%d", len(newPicks))
		}
		newPicks[0]("new.jpg")
		tt.Frame()
		want := ImageUploadItem{ID: "new.jpg", URL: "new.jpg"}
		got = items.Get()
		if len(got) != 3 || got[0] != normal || got[1] != failed || got[2] != want {
			t.Fatalf("新构建结果应按可见计数接受并保留 F，got=%+v", got)
		}
		if newChanges != 1 || newExceeds != 0 || !reflect.DeepEqual(newBefore, []string{"new.jpg"}) {
			t.Fatalf("新构建放行：before=%v changes=%d exceeds=%d", newBefore, newChanges, newExceeds)
		}
		if oldChanges != 0 || oldExceeds != 1 || len(oldBefore) != 1 {
			t.Fatalf("新构建结果不应触发旧回调：before=%v changes=%d exceeds=%d", oldBefore, oldChanges, oldExceeds)
		}
		// 新构建可见满 2 → 添加格隐藏；再迟到一张 → 新 exceed=1（按可见 2+1-2，
		// 而不是按总 3+1-2=2）。
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("新构建 2 个可见项满 MaxCount(2) 后不应有添加格")
		}
		newPicks[0]("new2.jpg")
		tt.Frame()
		if got := items.Get(); len(got) != 3 || got[2] != want {
			t.Fatalf("新构建超可见上限的 new2 不应加入，got=%+v", got)
		}
		if newChanges != 1 || newExceeds != 1 || !reflect.DeepEqual(newVals, []int{1}) {
			t.Fatalf("新构建应按可见计数报 exceed=1：changes=%d exceeds=%d vals=%v", newChanges, newExceeds, newVals)
		}
	})
}

// TestUIUXMobileImageUploaderShowFailedOnlyFailedGatesVisibility 唯一隐藏判据
// 是 Failed：Failed=false 且 Uploading 的项仍显示（旧遮罩、不可预览/重试、可
// 删除）；Failed=true 且 Uploading 在 false 下隐藏（Failed 优先）；showFailed
// true 时全部恢复并保持旧优先级（上传中遮罩优先于失败重试）。
func TestUIUXMobileImageUploaderShowFailedOnlyFailedGatesVisibility(t *testing.T) {
	normal := ImageUploadItem{ID: "n", URL: uploaderShowFailedSVG("#00c800")}
	uploading := ImageUploadItem{ID: "up", URL: uploaderShowFailedSVG("#00c8c8"), Uploading: true}
	failedUploading := ImageUploadItem{ID: "fu", URL: uploaderShowFailedSVG("#8000ff"), Failed: true, Uploading: true}
	failedOnly := ImageUploadItem{ID: "f", URL: uploaderShowFailedSVG("#ff9600"), Failed: true}
	items := uploaderActionsSignal(normal, uploading, failedUploading, failedOnly)

	var renderIdx []int
	var previewIdx []int
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderShowFailed(false),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIdx = append(previewIdx, index) }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { t.Error("ShowFailed(false) 不应有可见失败格/重试入口") }),
		ImageUploaderOnDelete(func(ImageUploadItem) bool { return true }),
		ImageUploaderRenderItem(func(index int, _ ImageUploadItem) ui.Element {
			renderIdx = append(renderIdx, index)
			return ui.Element{}
		}),
	)
	// 可见 [n(0), up(1)] → x0 绿、x92 上传中遮罩；添加格 x184。失败项 (2,3) 无入口。
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(1)) // Uploading 优先：无预览
	for _, idx := range []int{2, 3} {
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(idx))
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(idx))
	}
	if !reflect.DeepEqual(renderIdx, []int{0, 1}) {
		t.Fatalf("ShowFailed(false) RenderItem 应只收到 [0 1]（非 Failed 的上传中项仍渲染），got=%v", renderIdx)
	}
	if p := tt.Image().RGBAAt(40, 40); p != uploaderShowFailedGreen {
		t.Fatalf("首格应为 normal（绿），got=%+v", p)
	}
	if p := tt.Image().RGBAAt(132, 40); p == uploaderShowFailedCyan {
		t.Fatalf("Uploading 非 Failed 项应显示旧遮罩（非纯青），got=%+v", p)
	}
	if !tt.HasText(DefaultLocale().ImageUploaderUploading) {
		t.Fatal("Uploading 非 Failed 项应保留上传中遮罩文案")
	}
	for _, c := range []color.RGBA{uploaderShowFailedPurple, uploaderShowFailedOrange} {
		if n := uploaderShowFailedCountColor(tt.Image(), c); n != 0 {
			t.Fatalf("Failed 项（含 Failed+Uploading）在 false 下应隐藏，颜色 %+v 出现 %d 像素", c, n)
		}
	}
	if add, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok || add.Bounds != (ui.Rect{X: 184, Y: 0, W: 80, H: 80}) {
		t.Fatalf("2 个可见项后添加格应在 {184 0 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
	}
	tt.ClickAt(ui.Point{X: 224, Y: 40}) // 上传中可见项中心：无预览
	tt.ClickAt(ui.Point{X: 40, Y: 40})  // normal 预览
	tt.Frame()
	if !reflect.DeepEqual(previewIdx, []int{0}) {
		t.Fatalf("上传中可见项不应触发预览，只有 normal 回调：got=%v", previewIdx)
	}

	// ShowFailed(true)：4 项全部可见，保持旧上传中优先（Failed+Uploading 有红边/
	// 遮罩、无预览/重试）；普通 Failed 有预览与重试。
	var truePreview, trueRetry []int
	all := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderShowFailed(true),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { truePreview = append(truePreview, index) }),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { trueRetry = append(trueRetry, index) }),
	)
	uploaderActionsButton(t, all, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, all, uploaderActionsPreviewName(1))
	uploaderActionsNoButton(t, all, uploaderActionsPreviewName(2))
	uploaderActionsNoButton(t, all, uploaderActionsRetryName(2))
	uploaderActionsButton(t, all, uploaderActionsPreviewName(3))
	uploaderActionsButton(t, all, uploaderActionsRetryName(3))
	if add, ok := all.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok || add.Bounds != (ui.Rect{X: 92, Y: 92, W: 80, H: 80}) {
		t.Fatalf("ShowFailed(true) 4 项 + 添加格应位于 {92 92 80 80}：ok=%v bounds=%+v", ok, add.Bounds)
	}
	// 几何：n(0) 绿；up(1) 遮罩；failedUploading(2) 红边+遮罩；failedOnly(3) 失败红边。
	if p := all.Image().RGBAAt(40, 40); p != uploaderShowFailedGreen {
		t.Fatalf("ShowFailed(true) 首格应为 normal（绿），got=%+v", p)
	}
	if p := all.Image().RGBAAt(132, 40); p == uploaderShowFailedCyan {
		t.Fatalf("ShowFailed(true) up 仍应被上传遮罩盖住，got=%+v", p)
	}
	if p := all.Image().RGBAAt(184, 40); p.R != 255 || p.G != 0 || p.B != 0 {
		t.Fatalf("Failed+Uploading 仍应保留旧红边在 (184,40)，got=%+v", p)
	}
	if p := all.Image().RGBAAt(0, 132); p.R != 255 || p.G != 0 || p.B != 0 {
		t.Fatalf("ShowFailed(true) 普通 Failed 旧红边应在 (0,132)，got=%+v", p)
	}
	// Failed+Uploading 中心（上传中优先）：无预览/重试回调。
	all.ClickAt(ui.Point{X: 224, Y: 40})
	// 普通 Failed（row1 col0：x0,y92）：重试圆外左侧预览 → 原始 idx3。
	all.ClickAt(ui.Point{X: 12, Y: 132})
	all.Frame()
	if !reflect.DeepEqual(truePreview, []int{3}) || len(trueRetry) != 0 {
		t.Fatalf("Failed+Uploading 中心不应触发预览/重试；普通 Failed 左侧应预览 idx3：preview=%v retry=%v", truePreview, trueRetry)
	}
}

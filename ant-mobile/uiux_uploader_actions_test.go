package antmobile

import (
	"bytes"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// uiux_uploader_actions_test.go 覆盖 ImageUploader 的预览/失败重试加法式交互：
// 默认无回调保持旧像素/结构；预览/重试为平级 ButtonBase 透明覆盖层；上传中
// 遮罩优先；删除角标仍只触发 OnRemove。
const uploaderActionsSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#0000ff"/><rect width="80" height="20" fill="#ff0000"/></svg>`

func uploaderActionsPreviewName(index int) string {
	return fmt.Sprintf("预览第 %d 张图片", index+1)
}

func uploaderActionsRetryName(index int) string {
	return fmt.Sprintf("重试第 %d 张图片上传", index+1)
}

// uploaderActionsTT 建一个 Light 主题的 ImageUploader Tester 并先跑两帧
// （一帧完成首次布局/访问树，一帧观察信号驱动的重排）。
func uploaderActionsTT(t *testing.T, items *ui.Signal[[]ImageUploadItem], width, height float32, opts ...ImageUploaderOption) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		Apply(Light())
		ImageUploader(items, opts...)
	}, width, height)
	t.Cleanup(tt.Close)
	tt.Frame()
	tt.Frame()
	return tt
}

func uploaderActionsButton(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("missing role=button name=%q; access=%+v", name, tt.AccessAll())
	}
	return info
}

func uploaderActionsNoButton(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if info, ok := tt.AccessByRole(ui.RoleButton, name); ok {
		t.Fatalf("unexpected role=button name=%q bounds=%+v", name, info.Bounds)
	}
}

func uploaderActionsRectsOverlap(a, b ui.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func uploaderActionsSignal(items ...ImageUploadItem) *ui.Signal[[]ImageUploadItem] {
	return ui.NewSignalFunc(items, nil)
}

// TestUIUXMobileImageUploaderActionsDefaultUnchanged 不传/显式 nil 回调保持
// 整图逐字节一致、既有按钮（移除/添加）与 Tab 停靠点数量不变、无预览/重试角色。
func TestUIUXMobileImageUploaderActionsDefaultUnchanged(t *testing.T) {
	newItems := func() *ui.Signal[[]ImageUploadItem] {
		return uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
			ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
			ImageUploadItem{ID: "c", URL: uploaderActionsSVG, Uploading: true},
		)
	}
	def := uploaderActionsTT(t, newItems(), 300, 220)
	nilOpt := uploaderActionsTT(t, newItems(), 300, 220,
		ImageUploaderOnPreview(nil), ImageUploaderOnRetry(nil))
	if !bytes.Equal(def.Image().Pix, nilOpt.Image().Pix) {
		t.Fatal("显式 nil 的 OnPreview/OnRetry 应与未传默认整图逐字节一致")
	}
	if !reflect.DeepEqual(def.AccessAll(), nilOpt.AccessAll()) {
		t.Fatalf("显式 nil 回调不应改变无障碍树：def=%+v nil=%+v", def.AccessAll(), nilOpt.AccessAll())
	}
	// 失败格旧 1px 红边保留（第 2 格 x92 起）。
	if got := def.Image().RGBAAt(92, 40); got.R != 255 || got.G != 0 || got.B != 0 {
		t.Fatalf("默认失败格旧红边应保留在 (92,40)，got=%+v", got)
	}
	byName := map[string]int{}
	focusable := 0
	for _, a := range def.AccessAll() {
		if a.Role != ui.RoleButton {
			continue
		}
		byName[a.Name]++
		if a.Focusable {
			focusable++
			if strings.HasPrefix(a.Name, "预览") || strings.HasPrefix(a.Name, "重试") {
				t.Fatalf("默认不应有预览/重试按钮：%q", a.Name)
			}
		}
	}
	want := map[string]int{DefaultLocale().ImageUploaderDelete: 3, DefaultLocale().ImageUploaderAdd: 1}
	if !reflect.DeepEqual(byName, want) {
		t.Fatalf("默认按钮集合=%v，want %v", byName, want)
	}
	if focusable != 4 {
		t.Fatalf("默认 Tab 停靠点应仍为 3 个移除 + 1 个添加 = 4，got=%d", focusable)
	}
	for i := 0; i < 3; i++ {
		uploaderActionsNoButton(t, def, uploaderActionsPreviewName(i))
		uploaderActionsNoButton(t, def, uploaderActionsRetryName(i))
	}
}

// TestUIUXMobileImageUploaderPreviewClickAndIndex 点击预览的索引/当前列表/副本
// 语义，以及点击预览不触发 OnRemove / OnChange / OnRetry。
func TestUIUXMobileImageUploaderPreviewClickAndIndex(t *testing.T) {
	items := uploaderActionsSignal(
		ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "b", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "c", URL: uploaderActionsSVG},
	)
	var indexes []int
	var gotItems []ImageUploadItem
	removed, changed, retried := 0, 0, 0
	tt := uploaderActionsTT(t, items, 300, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, item ImageUploadItem) {
			indexes = append(indexes, index)
			gotItems = append(gotItems, item)
			// 修改回调参数不应影响信号里的当前 item（参数为副本）。
			item.ID = "mutated"
			item.URL = "mutated"
		}),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
	)
	if err := tt.Click(uploaderActionsPreviewName(0)); err != nil {
		t.Fatalf("click preview #1: %v", err)
	}
	tt.ClickAt(ui.Point{X: 132, Y: 40}) // 第 2 格中心（x92..171）
	if err := tt.Click(uploaderActionsPreviewName(2)); err != nil {
		t.Fatalf("click preview #3: %v", err)
	}
	if !reflect.DeepEqual(indexes, []int{0, 1, 2}) {
		t.Fatalf("预览索引=%v，want [0 1 2]", indexes)
	}
	if len(gotItems) != 3 || gotItems[0].ID != "a" || gotItems[1].ID != "b" || gotItems[2].ID != "c" {
		t.Fatalf("预览 item 参数=%+v，want a/b/c", gotItems)
	}
	if removed != 0 || changed != 0 || retried != 0 {
		t.Fatalf("预览不应触发其它回调：remove=%d change=%d retry=%d", removed, changed, retried)
	}
	cur := items.Get()
	if len(cur) != 3 || cur[0].ID != "a" || cur[0].URL != uploaderActionsSVG || cur[0].Failed || cur[0].Uploading {
		t.Fatalf("预览不应改写信号，当前 items=%+v", cur)
	}

	// 移除并重排后，使用当前列表的 0 基索引与当前 item。
	items.Set([]ImageUploadItem{
		{ID: "c", URL: uploaderActionsSVG},
		{ID: "a", URL: uploaderActionsSVG},
	})
	tt.Frame()
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(2))
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(3))
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if err := tt.Click(uploaderActionsPreviewName(1)); err != nil {
		t.Fatalf("click reindexed preview #2: %v", err)
	}
	if !reflect.DeepEqual(indexes, []int{0, 1, 2, 0, 1}) {
		t.Fatalf("移除/重排后预览索引=%v，want [0 1 2 0 1]", indexes)
	}
	if gotItems[3].ID != "c" || gotItems[4].ID != "a" {
		t.Fatalf("移除/重排后 item 参数=%s/%s，want c/a", gotItems[3].ID, gotItems[4].ID)
	}
	if removed != 0 || changed != 0 || retried != 0 {
		t.Fatalf("重排后的预览仍不应触发其它回调：remove=%d change=%d retry=%d", removed, changed, retried)
	}
}

// TestUIUXMobileImageUploaderPreviewKeyboardAndRemoveHit 预览按钮的角色/几何、
// Enter/Space 激活一次、移除角标命中只移除而不预览。
func TestUIUXMobileImageUploaderPreviewKeyboardAndRemoveHit(t *testing.T) {
	items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG})
	preview, removed, changed := 0, 0, 0
	tt := uploaderActionsTT(t, items, 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, item ImageUploadItem) {
			if index != 0 || item.ID != "a" {
				t.Errorf("预览参数 index=%d item.ID=%q，want 0/a", index, item.ID)
			}
			preview++
		}),
		ImageUploaderOnRemove(func(item ImageUploadItem) {
			if item.ID != "a" {
				t.Errorf("移除 item.ID=%q，want a", item.ID)
			}
			removed++
		}),
		ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
	)
	info := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	if info.Role != ui.RoleButton || !info.Focusable || info.Selected || info.Selectable {
		t.Fatalf("预览按钮角色/可聚焦/未选中不符：%+v", info)
	}
	if info.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("预览透明层应铺满 80×80 格，bounds=%+v", info.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleTab, uploaderActionsPreviewName(0)); ok {
		t.Fatal("预览按钮不应误报 RoleTab")
	}
	if err := tt.Focus(uploaderActionsPreviewName(0)); err != nil {
		t.Fatalf("focus preview: %v", err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if preview != 1 {
		t.Fatalf("Enter 按下应触发预览一次，got=%d", preview)
	}
	tt.KeyRelease(0, ui.KeyEnter)
	if preview != 1 {
		t.Fatalf("Enter 释放不应重复触发预览，got=%d", preview)
	}
	tt.KeyPress(0, ui.KeySpace)
	if preview != 1 {
		t.Fatalf("Space 按下不应触发预览（释放时单击），got=%d", preview)
	}
	tt.KeyRelease(0, ui.KeySpace)
	if preview != 2 {
		t.Fatalf("Space 释放应触发预览一次，got=%d", preview)
	}
	if removed != 0 || changed != 0 {
		t.Fatalf("预览键盘激活不应触发移除/改集合：removed=%d changed=%d", removed, changed)
	}

	if err := tt.Click(DefaultLocale().ImageUploaderDelete); err != nil {
		t.Fatalf("click remove label: %v", err)
	}
	if removed != 1 || preview != 2 || changed != 0 {
		t.Fatalf("点击移除应只 +=1 remove：removed=%d preview=%d changed=%d", removed, preview, changed)
	}
	// 删除角标中心（x66..79/y0..13）的坐标点击也只命中移除。
	tt.ClickAt(ui.Point{X: 73, Y: 7})
	if removed != 2 || preview != 2 {
		t.Fatalf("坐标点击删除角标不应误触预览：removed=%d preview=%d", removed, preview)
	}
	// 预览透明层在角标之外仍可命中。
	tt.ClickAt(ui.Point{X: 20, Y: 40})
	if preview != 3 || removed != 2 || changed != 0 {
		t.Fatalf("移除角标外点击应触发预览：preview=%d removed=%d changed=%d", preview, removed, changed)
	}
}

// TestUIUXMobileImageUploaderRetryVisibility 重试仅在 Failed && !Uploading 且
// OnRetry 非 nil 时出现；无 OnRetry 的失败格保持旧像素（仅透明预览层不影响像素）。
func TestUIUXMobileImageUploaderRetryVisibility(t *testing.T) {
	t.Run("normal cell has no retry and keeps pixels", func(t *testing.T) {
		state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG}
		def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
		retried := 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }))
		if !bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("OnRetry 对非失败格不应改变整图像素")
		}
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		if retried != 0 {
			t.Fatalf("非失败格点击不应触发重试，got=%d", retried)
		}
	})

	t.Run("failed without OnRetry keeps old look", func(t *testing.T) {
		state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true}
		def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
		preview := 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(nil))
		if !bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("无 OnRetry 的失败格（仅 OnPreview 透明层）应与默认旧图逐字节一致")
		}
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
		if got := tt.Image().RGBAAt(40, 40); got.R != 255 || got.G != 0 || got.B != 0 {
			t.Fatalf("无 OnRetry 的失败格中心应保持旧红图，got=%+v", got)
		}
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		if preview != 1 {
			t.Fatalf("失败格无重试时仍应可预览，got=%d", preview)
		}
	})

	t.Run("failed with OnRetry adds centered overlay", func(t *testing.T) {
		state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true}
		def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
		retried := 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }))
		if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("Failed + OnRetry 应显示重试遮罩，整图应与默认不同")
		}
		uploaderActionsNoButton(t, def, uploaderActionsRetryName(0))
		info := uploaderActionsButton(t, tt, uploaderActionsRetryName(0))
		if info.Role != ui.RoleButton || !info.Focusable || info.Selected || info.Selectable {
			t.Fatalf("重试按钮角色/焦点/选中态不符：%+v", info)
		}
		if info.Bounds != (ui.Rect{X: 25, Y: 25, W: 32, H: 32}) {
			t.Fatalf("重试按钮 bounds=%+v，want {25 25 32 32}（32×32 居中于带 1px 红边的格）", info.Bounds)
		}
		if got := def.Image().RGBAAt(40, 40); got.R != 255 || got.G != 0 || got.B != 0 {
			t.Fatalf("默认失败格中心应保持旧红图，got=%+v", got)
		}
		got := tt.Image().RGBAAt(40, 40)
		if got.R >= 150 || got.G > 20 || got.B > 20 {
			t.Fatalf("重试覆盖层中心应为黑 70%% 压在红图上（约 76,0,0），got=%+v", got)
		}
		white := 0
		for y := 25; y < 57; y++ {
			for x := 25; x < 57; x++ {
				c := tt.Image().RGBAAt(x, y)
				if c.R > 200 && c.G > 200 && c.B > 200 {
					white++
				}
			}
		}
		if white == 0 {
			t.Fatal("重试按钮内应有白色 redo 图标像素")
		}
		if err := tt.Click(uploaderActionsRetryName(0)); err != nil {
			t.Fatalf("click retry: %v", err)
		}
		if retried != 1 {
			t.Fatalf("点击重试应回调一次，got=%d", retried)
		}
	})

	t.Run("uploading normal suppresses retry and keeps pixels", func(t *testing.T) {
		state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Uploading: true}
		def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
		retried, preview := 0, 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }))
		if !bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("上传中格应保持默认上传遮罩像素（不叠加预览/重试）")
		}
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		if retried != 0 || preview != 0 {
			t.Fatalf("上传中格点击不应触发预览/重试：retried=%d preview=%d", retried, preview)
		}
	})

	t.Run("failed and uploading keeps uploading precedence", func(t *testing.T) {
		state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true, Uploading: true}
		def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
		retried, preview := 0, 0
		tt := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }))
		if !bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("Failed+Uploading 应上传中优先，整图与默认上传中失败格一致")
		}
		if got := tt.Image().RGBAAt(0, 40); got.R != 255 || got.G != 0 || got.B != 0 {
			t.Fatalf("Failed+Uploading 旧红边仍应保留，got=%+v", got)
		}
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		if retried != 0 || preview != 0 {
			t.Fatalf("Failed+Uploading 点击不应触发预览/重试：retried=%d preview=%d", retried, preview)
		}
	})
}

// TestUIUXMobileImageUploaderRetryActivationAndIsolation 失败格重试的点击/
// Enter/Space 一次语义、索引/副本参数、与其他回调隔离，以及成功格预览仍可用。
func TestUIUXMobileImageUploaderRetryActivationAndIsolation(t *testing.T) {
	items := uploaderActionsSignal(
		ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
	)
	var retryIndexes []int
	var retryItems []ImageUploadItem
	preview, removed, changed := 0, 0, 0
	tt := uploaderActionsTT(t, items, 220, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, item ImageUploadItem) {
			if index == 1 && item.ID != "b" {
				t.Errorf("失败格预览 item.ID=%q，want b", item.ID)
			}
			preview++
		}),
		ImageUploaderOnRetry(func(index int, item ImageUploadItem) {
			retryIndexes = append(retryIndexes, index)
			retryItems = append(retryItems, item)
			item.ID = "mutated"
		}),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
	)
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	retry := uploaderActionsButton(t, tt, uploaderActionsRetryName(1))
	if retry.Bounds != (ui.Rect{X: 117, Y: 25, W: 32, H: 32}) {
		t.Fatalf("第 2 格重试 bounds=%+v，want {117 25 32 32}（x92 起 + 1px 边 + 24 内缩）", retry.Bounds)
	}
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(1))

	if err := tt.Click(uploaderActionsRetryName(1)); err != nil {
		t.Fatalf("click retry #2: %v", err)
	}
	if !reflect.DeepEqual(retryIndexes, []int{1}) || len(retryItems) != 1 || retryItems[0].ID != "b" {
		t.Fatalf("重试回调参数 indexes=%v items=%+v，want [1] / b", retryIndexes, retryItems)
	}
	if preview != 0 || removed != 0 || changed != 0 {
		t.Fatalf("重试不应触发其它回调：preview=%d remove=%d change=%d", preview, removed, changed)
	}
	if cur := items.Get(); cur[1].ID != "b" || !cur[1].Failed {
		t.Fatalf("重试应只回调，不直接改信号，当前 items=%+v", cur)
	}

	if err := tt.Focus(uploaderActionsRetryName(1)); err != nil {
		t.Fatalf("focus retry: %v", err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if len(retryIndexes) != 2 {
		t.Fatalf("重试 Enter 按下应触发一次，got=%d", len(retryIndexes))
	}
	tt.KeyRelease(0, ui.KeyEnter)
	if len(retryIndexes) != 2 {
		t.Fatalf("重试 Enter 释放不应重复触发，got=%d", len(retryIndexes))
	}
	if err := tt.Focus(uploaderActionsRetryName(1)); err != nil {
		t.Fatalf("refocus retry: %v", err)
	}
	tt.KeyPress(0, ui.KeySpace)
	if len(retryIndexes) != 2 {
		t.Fatalf("重试 Space 按下不应触发（释放时单击），got=%d", len(retryIndexes))
	}
	tt.KeyRelease(0, ui.KeySpace)
	if len(retryIndexes) != 3 {
		t.Fatalf("重试 Space 释放应触发一次，got=%d", len(retryIndexes))
	}
	if retryIndexes[2] != 1 || retryItems[2].ID != "b" {
		t.Fatalf("重试键盘参数 indexes=%v items=%+v", retryIndexes, retryItems)
	}
	if preview != 0 || removed != 0 || changed != 0 {
		t.Fatalf("重试键盘激活不应触发其它回调：preview=%d remove=%d change=%d", preview, removed, changed)
	}

	// 正常格点击预览仍只走 OnPreview，normal cell 无重试。
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if preview != 1 || len(retryIndexes) != 3 || removed != 0 || changed != 0 {
		t.Fatalf("正常格预览命中错误：preview=%d retry=%d remove=%d change=%d", preview, len(retryIndexes), removed, changed)
	}
	// 失败格的重试圆圈之外仍可预览（x102 位于重试 x117..148 左侧）。
	tt.ClickAt(ui.Point{X: 102, Y: 40})
	if preview != 2 || len(retryIndexes) != 3 {
		t.Fatalf("失败格重试之外预览命中错误：preview=%d retry=%d", preview, len(retryIndexes))
	}
	if removed != 0 || changed != 0 {
		t.Fatalf("预览不应触发移除/改集合：remove=%d change=%d", removed, changed)
	}
}

// TestUIUXMobileImageUploaderFailedBothActionsLayoutAndHits 失败格同时有预览与
// 重试时的平级按钮层：两动作都在无障碍树、互不遮挡、命中只响应自身；删除角标
// 仍可点且外观保持；失败红边保留。
func TestUIUXMobileImageUploaderFailedBothActionsLayoutAndHits(t *testing.T) {
	state := ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true}
	def := uploaderActionsTT(t, uploaderActionsSignal(state), 200, 100, ImageUploaderShowUpload(false))
	items := uploaderActionsSignal(state)
	var previewIndexes, retryIndexes []int
	var previewItems, retryItems []ImageUploadItem
	removed, changed := 0, 0
	tt := uploaderActionsTT(t, items, 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, item ImageUploadItem) {
			previewIndexes = append(previewIndexes, index)
			previewItems = append(previewItems, item)
			item.ID = "mutated"
		}),
		ImageUploaderOnRetry(func(index int, item ImageUploadItem) {
			retryIndexes = append(retryIndexes, index)
			retryItems = append(retryItems, item)
			item.ID = "mutated"
		}),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
	)
	names := []string{
		uploaderActionsPreviewName(0),
		uploaderActionsRetryName(0),
		DefaultLocale().ImageUploaderDelete,
	}
	for _, name := range names {
		info := uploaderActionsButton(t, tt, name)
		if info.Role != ui.RoleButton || !info.Focusable || info.Selected || info.Selectable || info.Disabled {
			t.Fatalf("%q 角色/焦点/选中/禁用不符：%+v", name, info)
		}
	}
	buttonCount := 0
	wantButton := map[string]bool{names[0]: true, names[1]: true, names[2]: true}
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleButton {
			buttonCount++
			if !wantButton[a.Name] {
				t.Fatalf("意外按钮 %q", a.Name)
			}
		}
	}
	if buttonCount != 3 {
		t.Fatalf("失败格+双回调应恰有预览/重试/删除 3 个按钮，got=%d", buttonCount)
	}

	pv := uploaderActionsButton(t, tt, names[0])
	rt := uploaderActionsButton(t, tt, names[1])
	rm := uploaderActionsButton(t, tt, names[2])
	if pv.Bounds != (ui.Rect{X: 1, Y: 1, W: 78, H: 78}) {
		t.Fatalf("失败格预览层 bounds=%+v，want {1 1 78 78}（红边内 78×78）", pv.Bounds)
	}
	if rt.Bounds != (ui.Rect{X: 25, Y: 25, W: 32, H: 32}) {
		t.Fatalf("失败格重试 bounds=%+v，want {25 25 32 32}", rt.Bounds)
	}
	if rm.Bounds != (ui.Rect{X: 65, Y: 1, W: 14, H: 14}) {
		t.Fatalf("失败格删除角标 bounds=%+v，want {65 1 14 14}", rm.Bounds)
	}
	if uploaderActionsRectsOverlap(rt.Bounds, rm.Bounds) {
		t.Fatalf("重试按钮不得遮挡删除角标：retry=%+v remove=%+v", rt.Bounds, rm.Bounds)
	}
	if rt.Bounds.X+rt.Bounds.W > rm.Bounds.X {
		t.Fatalf("重试右缘 %v 应小于删除左缘 %v", rt.Bounds.X+rt.Bounds.W, rm.Bounds.X)
	}

	defImg, actImg := def.Image(), tt.Image()
	if bytes.Equal(defImg.Pix, actImg.Pix) {
		t.Fatal("Failed+双回调应因重试遮罩与默认旧图不同")
	}
	// 默认失败格中心纯红；加层后中心为黑 70% 压红（约 76,0,0）。
	if got := defImg.RGBAAt(40, 40); got.R != 255 || got.G != 0 || got.B != 0 {
		t.Fatalf("默认失败格中心应为纯红，got=%+v", got)
	}
	if got := actImg.RGBAAt(40, 40); got.R >= 150 || got.G > 20 || got.B > 20 {
		t.Fatalf("重试覆盖层中心应为深红遮罩，got=%+v", got)
	}
	if got := actImg.RGBAAt(0, 40); got.R != 255 || got.G != 0 || got.B != 0 {
		t.Fatalf("失败格旧 1px 红边应保留，got=%+v", got)
	}
	// 删除角标区域内（含底部黑 70% 与心形切口）像素与默认失败格一致：未被重试/预览盖住。
	for y := int(rm.Bounds.Y); y < int(rm.Bounds.Y+rm.Bounds.H); y++ {
		for x := int(rm.Bounds.X); x < int(rm.Bounds.X+rm.Bounds.W); x++ {
			if defImg.RGBAAt(x, y) != actImg.RGBAAt(x, y) {
				t.Fatalf("删除角标区域 (%d,%d) 像素被改动：def=%+v act=%+v",
					x, y, defImg.RGBAAt(x, y), actImg.RGBAAt(x, y))
			}
		}
	}
	minX, minY, maxX, maxY, diffs := 9999, 9999, -1, -1, 0
	for y := 0; y < actImg.Bounds().Dy(); y++ {
		for x := 0; x < actImg.Bounds().Dx(); x++ {
			if defImg.RGBAAt(x, y) == actImg.RGBAAt(x, y) {
				continue
			}
			diffs++
			minX, maxX = min(minX, x), max(maxX, x)
			minY, maxY = min(minY, y), max(maxY, y)
		}
	}
	if diffs == 0 {
		t.Fatal("应存在重试覆盖层像素差异")
	}
	if minX < 24 || maxX > int(rt.Bounds.X+rt.Bounds.W) || minY < 24 || maxY > int(rt.Bounds.Y+rt.Bounds.H) {
		t.Fatalf("差异应仅限重试按钮区域：diffs=%d bbox=(%d,%d)-(%d,%d) retry=%+v", diffs, minX, minY, maxX, maxY, rt.Bounds)
	}

	// 命中层级：中心只重试、左侧/右侧只预览、角标只移除；同时验证回调参数副本。
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if !reflect.DeepEqual(retryIndexes, []int{0}) || len(previewIndexes) != 0 || removed != 0 || changed != 0 {
		t.Fatalf("中心点击应只重试：retry=%v preview=%v remove=%d change=%d", retryIndexes, previewIndexes, removed, changed)
	}
	tt.ClickAt(ui.Point{X: 12, Y: 40})
	if !reflect.DeepEqual(previewIndexes, []int{0}) || len(retryIndexes) != 1 || removed != 0 || changed != 0 {
		t.Fatalf("重试左侧点击应只预览：preview=%v retry=%v remove=%d change=%d", previewIndexes, retryIndexes, removed, changed)
	}
	tt.ClickAt(ui.Point{X: 60, Y: 40})
	if len(previewIndexes) != 2 || len(retryIndexes) != 1 || removed != 0 || changed != 0 {
		t.Fatalf("重试右侧点击应只预览：preview=%d retry=%d remove=%d change=%d", len(previewIndexes), len(retryIndexes), removed, changed)
	}
	tt.ClickAt(ui.Point{X: 73, Y: 7})
	if removed != 1 || len(previewIndexes) != 2 || len(retryIndexes) != 1 || changed != 0 {
		t.Fatalf("删除角标坐标点击应只移除：remove=%d preview=%d retry=%d change=%d", removed, len(previewIndexes), len(retryIndexes), changed)
	}
	if err := tt.Click(names[2]); err != nil {
		t.Fatalf("click remove label: %v", err)
	}
	if removed != 2 || len(previewIndexes) != 2 || len(retryIndexes) != 1 || changed != 0 {
		t.Fatalf("删除角标读屏点击应只移除：remove=%d preview=%d retry=%d change=%d", removed, len(previewIndexes), len(retryIndexes), changed)
	}
	// 失败格上预览按钮的中央被重试覆盖，但其读屏/键盘激活仍可达。
	if err := tt.Focus(names[0]); err != nil {
		t.Fatalf("focus preview on failed cell: %v", err)
	}
	tt.KeyPress(0, ui.KeyEnter)
	if len(previewIndexes) != 3 || len(retryIndexes) != 1 || removed != 2 || changed != 0 {
		t.Fatalf("失败格预览键盘激活错误：preview=%d retry=%d remove=%d change=%d", len(previewIndexes), len(retryIndexes), removed, changed)
	}
	tt.KeyRelease(0, ui.KeyEnter)

	if len(previewItems) != 3 || previewItems[0].ID != "a" || previewItems[0].Failed != true {
		t.Fatalf("预览参数 items=%+v", previewItems)
	}
	if len(retryItems) != 1 || retryItems[0].ID != "a" || retryItems[0].Failed != true {
		t.Fatalf("重试参数 items=%+v", retryItems)
	}
	if cur := items.Get(); len(cur) != 1 || cur[0].ID != "a" || !cur[0].Failed || cur[0].Uploading {
		t.Fatalf("预览/重试/移除回调不应改写内部信号，当前 items=%+v", cur)
	}
}

// TestUIUXMobileImageUploaderUploadingSuppressesActions Uploading 优先于
// Failed/OnPreview/OnRetry；删除角标上传中仍可移除且不误触预览/重试；状态切换即生效。
func TestUIUXMobileImageUploaderUploadingSuppressesActions(t *testing.T) {
	items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Uploading: true})
	preview, retried, removed, changed := 0, 0, 0, 0
	tt := uploaderActionsTT(t, items, 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
	)
	defUploading := uploaderActionsTT(t, uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Uploading: true}), 200, 100, ImageUploaderShowUpload(false))
	if !bytes.Equal(defUploading.Image().Pix, tt.Image().Pix) {
		t.Fatal("普通上传中格叠加回调不应改变整图像素")
	}
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	uploaderActionsButton(t, tt, DefaultLocale().ImageUploaderDelete)
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if preview != 0 || retried != 0 || removed != 0 || changed != 0 {
		t.Fatalf("上传中点击不应触发任何动作：preview=%d retry=%d remove=%d change=%d", preview, retried, removed, changed)
	}

	// Failed+Uploading：上传中优先；红边保留，整图仍与无回调默认一致。
	items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG, Failed: true, Uploading: true}})
	tt.Frame()
	defFailedUp := uploaderActionsTT(t, uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true, Uploading: true}), 200, 100, ImageUploaderShowUpload(false))
	actFailedUp := uploaderActionsTT(t, uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true, Uploading: true}), 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(int, ImageUploadItem) {}),
		ImageUploaderOnRetry(func(int, ImageUploadItem) {}))
	if !bytes.Equal(defFailedUp.Image().Pix, actFailedUp.Image().Pix) {
		t.Fatal("Failed+Uploading 应上传中优先，像素与无回调默认上传失败格一致")
	}
	if got := tt.Image().RGBAAt(0, 40); got.R != 255 || got.G != 0 || got.B != 0 {
		t.Fatalf("Failed+Uploading 旧红边应保留，got=%+v", got)
	}
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if preview != 0 || retried != 0 || removed != 0 || changed != 0 {
		t.Fatalf("Failed+Uploading 点击不应触发预览/重试：preview=%d retry=%d remove=%d change=%d", preview, retried, removed, changed)
	}
	// 上传中仍可移除；移除不误触预览/重试。
	if err := tt.Click(DefaultLocale().ImageUploaderDelete); err != nil {
		t.Fatalf("click remove while uploading: %v", err)
	}
	if removed != 1 || preview != 0 || retried != 0 || changed != 0 {
		t.Fatalf("上传中移除应只触发 OnRemove：remove=%d preview=%d retry=%d change=%d", removed, preview, retried, changed)
	}

	// 上传结束仍失败：预览+重试同时出现并可用。
	items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG, Failed: true}})
	tt.Frame()
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsButton(t, tt, uploaderActionsRetryName(0))
	uploaderActionsButton(t, tt, DefaultLocale().ImageUploaderDelete)
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if retried != 1 || preview != 0 || removed != 1 || changed != 0 {
		t.Fatalf("失败上传结束后中心点击应只重试：retry=%d preview=%d remove=%d change=%d", retried, preview, removed, changed)
	}
	tt.ClickAt(ui.Point{X: 12, Y: 40})
	if preview != 1 || retried != 1 || removed != 1 || changed != 0 {
		t.Fatalf("失败上传结束后重试之外应只预览：preview=%d retry=%d remove=%d change=%d", preview, retried, removed, changed)
	}

	// 再次进入上传中：预览/重试立即消失，点击无响应。
	items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG, Uploading: true}})
	tt.Frame()
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if preview != 1 || retried != 1 || removed != 1 || changed != 0 {
		t.Fatalf("重新上传中点击不应触发任何动作：preview=%d retry=%d remove=%d change=%d", preview, retried, removed, changed)
	}
}

// TestUIUXMobileImageUploaderGridColumnsMaxCount 网格/列数/最大数量与预览/重试
// 组合：2 列跨行几何、满 maxCount 无添加格、移除后当前索引与添加格恢复。
func TestUIUXMobileImageUploaderGridColumnsMaxCount(t *testing.T) {
	items := uploaderActionsSignal(
		ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
		ImageUploadItem{ID: "c", URL: uploaderActionsSVG, Failed: true},
	)
	var previewIndexes, retryIndexes []int
	tt := uploaderActionsTT(t, items, 200, 230,
		ImageUploaderColumns(2), ImageUploaderMaxCount(3),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIndexes = append(previewIndexes, index) }),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { retryIndexes = append(retryIndexes, index) }),
	)
	for i := 0; i < 3; i++ {
		uploaderActionsButton(t, tt, uploaderActionsPreviewName(i))
	}
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	rt1 := uploaderActionsButton(t, tt, uploaderActionsRetryName(1))
	rt2 := uploaderActionsButton(t, tt, uploaderActionsRetryName(2))
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("满 maxCount=3 时不应有添加格")
	}
	pv0 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	pv2 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(2))
	if pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("2 列第 1 格预览 bounds=%+v", pv0.Bounds)
	}
	if pv2.Bounds != (ui.Rect{X: 1, Y: 93, W: 78, H: 78}) {
		t.Fatalf("2 列第 3 格（第 2 行失败格）预览 bounds=%+v，want {1 93 78 78}", pv2.Bounds)
	}
	if rt1.Bounds != (ui.Rect{X: 117, Y: 25, W: 32, H: 32}) {
		t.Fatalf("2 列第 2 格重试 bounds=%+v，want {117 25 32 32}", rt1.Bounds)
	}
	if rt2.Bounds != (ui.Rect{X: 25, Y: 117, W: 32, H: 32}) {
		t.Fatalf("2 列第 3 格重试 bounds=%+v，want {25 117 32 32}", rt2.Bounds)
	}

	tt.ClickAt(ui.Point{X: 40, Y: 40})
	tt.ClickAt(ui.Point{X: 132, Y: 40})
	tt.ClickAt(ui.Point{X: 10, Y: 132})
	if !reflect.DeepEqual(previewIndexes, []int{0, 2}) || !reflect.DeepEqual(retryIndexes, []int{1}) {
		t.Fatalf("跨行命中索引 preview=%v retry=%v，want [0 2] / [1]", previewIndexes, retryIndexes)
	}

	// 应用移除失败的 B：当前列表 C 前移为 index 1，重试标签/几何/参数跟着变；
	// 未满 maxCount 时添加格恢复。
	items.Set([]ImageUploadItem{
		{ID: "a", URL: uploaderActionsSVG},
		{ID: "c", URL: uploaderActionsSVG, Failed: true},
	})
	tt.Frame()
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(2))
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(2))
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(1))
	rtNow := uploaderActionsButton(t, tt, uploaderActionsRetryName(1))
	if rtNow.Bounds != (ui.Rect{X: 117, Y: 25, W: 32, H: 32}) {
		t.Fatalf("移除后 C 前移，重试 bounds=%+v，want {117 25 32 32}", rtNow.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
		t.Fatal("移除后 len=2<maxCount=3，应恢复添加格")
	}
	tt.ClickAt(ui.Point{X: 132, Y: 40})
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	tt.ClickAt(ui.Point{X: 102, Y: 40}) // C 的预览区左侧（避开重试 x117..148）
	if !reflect.DeepEqual(previewIndexes, []int{0, 2, 0, 1}) {
		t.Fatalf("移除后预览索引=%v，want [0 2 0 1]", previewIndexes)
	}
	if !reflect.DeepEqual(retryIndexes, []int{1, 1}) {
		t.Fatalf("移除后重试索引=%v，want [1 1]", retryIndexes)
	}
}

// TestUIUXMobileImageUploaderPreviewWithoutDeletable 关闭 deletable 时预览/重试
// 仍可访问，且不产生删除/添加角色。
func TestUIUXMobileImageUploaderPreviewWithoutDeletable(t *testing.T) {
	items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG})
	preview, retried, removed := 0, 0, 0
	tt := uploaderActionsTT(t, items, 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderDeletable(false),
		ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
	)
	uploaderActionsNoButton(t, tt, DefaultLocale().ImageUploaderDelete)
	uploaderActionsNoButton(t, tt, DefaultLocale().ImageUploaderAdd)
	pv := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	if pv.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
		t.Fatalf("deletable=false 预览层 bounds=%+v，want {0 0 80 80}", pv.Bounds)
	}
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if preview != 1 || removed != 0 {
		t.Fatalf("deletable=false 点击格应预览：preview=%d remove=%d", preview, removed)
	}

	items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG, Failed: true}})
	tt.Frame()
	uploaderActionsNoButton(t, tt, DefaultLocale().ImageUploaderDelete)
	uploaderActionsNoButton(t, tt, DefaultLocale().ImageUploaderAdd)
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsButton(t, tt, uploaderActionsRetryName(0))
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if retried != 1 || preview != 1 || removed != 0 {
		t.Fatalf("deletable=false 失败格中心应只重试：retry=%d preview=%d remove=%d", retried, preview, removed)
	}
	tt.ClickAt(ui.Point{X: 12, Y: 40})
	if preview != 2 || retried != 1 || removed != 0 {
		t.Fatalf("deletable=false 失败格左侧应只预览：preview=%d retry=%d remove=%d", preview, retried, removed)
	}
}

// TestUIUXMobileImageUploaderActionsKeepImageFitAndDeleteIcon ImageFit=Contain 与
// 自定义 DeleteIcon 在叠加回调时保持生效；预览/重试不破坏缩略图填充和删除角标。
func TestUIUXMobileImageUploaderActionsKeepImageFitAndDeleteIcon(t *testing.T) {
	light := Light()
	items := uploaderActionsSignal(
		ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
	)
	def := uploaderActionsTT(t, uploaderActionsSignal(
		ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
		ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
	), 220, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderImageFit(ImageFitContain),
		ImageUploaderDeleteIcon(IconHeartFill),
	)
	preview, retried := 0, 0
	removedID := ""
	tt := uploaderActionsTT(t, items, 220, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderImageFit(ImageFitContain),
		ImageUploaderDeleteIcon(IconHeartFill),
		ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
		ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
		ImageUploaderOnRemove(func(item ImageUploadItem) { removedID = item.ID }),
	)
	pv0 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	pv1 := uploaderActionsButton(t, tt, uploaderActionsPreviewName(1))
	uploaderActionsButton(t, tt, uploaderActionsRetryName(1))
	if pv0.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) || pv1.Bounds != (ui.Rect{X: 93, Y: 1, W: 78, H: 78}) {
		t.Fatalf("预览层几何不符：pv0=%+v pv1=%+v", pv0.Bounds, pv1.Bounds)
	}

	defImg, actImg := def.Image(), tt.Image()
	// 正常格（含透明预览层）完全不变；Contain 的上下 FillContent 留白仍生效。
	for y := 0; y < 80; y++ {
		for x := 0; x < 80; x++ {
			if defImg.RGBAAt(x, y) != actImg.RGBAAt(x, y) {
				t.Fatalf("正常格 (%d,%d) 被预览层改动：def=%+v act=%+v", x, y, defImg.RGBAAt(x, y), actImg.RGBAAt(x, y))
			}
		}
	}
	if got := actImg.RGBAAt(40, 5); got.R != light.FillContent.R || got.G != light.FillContent.G || got.B != light.FillContent.B || got.A != light.FillContent.A {
		t.Fatalf("ImageFitContain 应保留上下 FillContent 留白：got=%+v want=%+v", got, light.FillContent)
	}
	// 失败格的删除角标区域（绝对 x157..170 / y1..14）与自定义心形图标像素不变。
	for y := 1; y <= 14; y++ {
		for x := 157; x <= 170; x++ {
			if defImg.RGBAAt(x, y) != actImg.RGBAAt(x, y) {
				t.Fatalf("失败格删除角标区域 (%d,%d) 被改动：def=%+v act=%+v", x, y, defImg.RGBAAt(x, y), actImg.RGBAAt(x, y))
			}
		}
	}
	if bytes.Equal(defImg.Pix, actImg.Pix) {
		t.Fatal("失败格重试遮罩应产生差异")
	}

	tt.ClickAt(ui.Point{X: 40, Y: 40})
	tt.ClickAt(ui.Point{X: 132, Y: 40})
	tt.ClickAt(ui.Point{X: 164, Y: 8}) // 失败格右上角删除角标中心
	if preview != 1 || retried != 1 || removedID != "b" {
		t.Fatalf("组合选项命中错误：preview=%d retry=%d removedID=%q", preview, retried, removedID)
	}
	if cur := items.Get(); len(cur) != 2 || !cur[1].Failed {
		t.Fatalf("回调不应自行改信号：%+v", cur)
	}
}

// TestUIUXMobileImageUploaderPreviewRetryLocaleFormats Locale 覆盖预览/重试朗读名
// （1 基序号）、空字段回退默认，且不影响其它文案。
func TestUIUXMobileImageUploaderPreviewRetryLocaleFormats(t *testing.T) {
	old := CurrentLocale()
	t.Cleanup(func() { SetLocale(old) })
	state := []ImageUploadItem{
		{ID: "a", URL: uploaderActionsSVG},
		{ID: "b", URL: uploaderActionsSVG, Failed: true},
	}

	SetLocale(func() *Locale {
		l := DefaultLocale()
		l.ImageUploaderPreviewFormat = "查看图片 %d"
		l.ImageUploaderRetryFormat = "重新上传第 %d 张"
		return l
	}())
	var previewIndexes, retryIndexes []int
	custom := uploaderActionsTT(t, uploaderActionsSignal(state...), 220, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIndexes = append(previewIndexes, index) }),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { retryIndexes = append(retryIndexes, index) }),
	)
	pv1 := uploaderActionsButton(t, custom, "查看图片 1")
	uploaderActionsButton(t, custom, "查看图片 2")
	rt2 := uploaderActionsButton(t, custom, "重新上传第 2 张")
	if !pv1.Focusable || !rt2.Focusable {
		t.Fatalf("自定义文案按钮应可聚焦：pv=%+v rt=%+v", pv1, rt2)
	}
	uploaderActionsNoButton(t, custom, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, custom, uploaderActionsRetryName(1))
	uploaderActionsButton(t, custom, DefaultLocale().ImageUploaderDelete)

	if err := custom.Click("查看图片 1"); err != nil {
		t.Fatalf("click custom preview label: %v", err)
	}
	if err := custom.Click("重新上传第 2 张"); err != nil {
		t.Fatalf("click custom retry label: %v", err)
	}
	if !reflect.DeepEqual(previewIndexes, []int{0}) || !reflect.DeepEqual(retryIndexes, []int{1}) {
		t.Fatalf("自定义文案回调索引错误：preview=%v retry=%v", previewIndexes, retryIndexes)
	}

	// 空字段：经 locOr 回退默认文案。
	empty := DefaultLocale()
	empty.ImageUploaderPreviewFormat = ""
	empty.ImageUploaderRetryFormat = ""
	SetLocale(empty)
	fallback := uploaderActionsTT(t, uploaderActionsSignal(state...), 220, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnPreview(func(index int, _ ImageUploadItem) { previewIndexes = append(previewIndexes, index) }),
		ImageUploaderOnRetry(func(index int, _ ImageUploadItem) { retryIndexes = append(retryIndexes, index) }),
	)
	uploaderActionsButton(t, fallback, uploaderActionsPreviewName(0))
	uploaderActionsButton(t, fallback, uploaderActionsPreviewName(1))
	uploaderActionsButton(t, fallback, uploaderActionsRetryName(1))
	uploaderActionsNoButton(t, fallback, "查看图片 1")
	if err := fallback.Click(uploaderActionsPreviewName(0)); err != nil {
		t.Fatalf("click fallback preview label: %v", err)
	}
	if err := fallback.Click(uploaderActionsRetryName(1)); err != nil {
		t.Fatalf("click fallback retry label: %v", err)
	}
	if !reflect.DeepEqual(previewIndexes, []int{0, 0}) || !reflect.DeepEqual(retryIndexes, []int{1, 1}) {
		t.Fatalf("空字段回退后回调索引错误：preview=%v retry=%v", previewIndexes, retryIndexes)
	}
}

// TestUIUXMobileImageUploaderAppDrivenRetryFlow 应用在 OnRetry 里发起重传并更新
// items：组件只回调，不内置重传；状态切到上传中后入口隐藏，成功后预览恢复。
func TestUIUXMobileImageUploaderAppDrivenRetryFlow(t *testing.T) {
	items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG, Failed: true})
	retryCalls, previewCalls := 0, 0
	tt := uploaderActionsTT(t, items, 200, 100,
		ImageUploaderShowUpload(false),
		ImageUploaderOnRetry(func(index int, item ImageUploadItem) {
			if index != 0 || item.ID != "a" || !item.Failed {
				t.Errorf("重试参数错误：index=%d item=%+v", index, item)
			}
			retryCalls++
			next := item
			next.Failed = false
			next.Uploading = true
			items.Set([]ImageUploadItem{next})
		}),
		ImageUploaderOnPreview(func(int, ImageUploadItem) { previewCalls++ }),
		ImageUploaderOnRemove(func(ImageUploadItem) {}),
		ImageUploaderOnChange(func([]ImageUploadItem) {}),
	)
	if err := tt.Click(uploaderActionsRetryName(0)); err != nil {
		t.Fatalf("click retry in app flow: %v", err)
	}
	if retryCalls != 1 || previewCalls != 0 {
		t.Fatalf("重试应只调用 OnRetry 一次：retry=%d preview=%d", retryCalls, previewCalls)
	}
	if cur := items.Peek(); len(cur) != 1 || cur[0].ID != "a" || !cur[0].Uploading || cur[0].Failed {
		t.Fatalf("应用回调更新后 items 应为上传中，got=%+v", cur)
	}
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsButton(t, tt, DefaultLocale().ImageUploaderDelete)
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if retryCalls != 1 || previewCalls != 0 {
		t.Fatalf("重传上传中再点格不应触发：retry=%d preview=%d", retryCalls, previewCalls)
	}

	// 上传成功：应用把 item 置回普通状态，预览入口恢复、重试消失。
	items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG}})
	tt.Frame()
	uploaderActionsButton(t, tt, uploaderActionsPreviewName(0))
	uploaderActionsNoButton(t, tt, uploaderActionsRetryName(0))
	tt.ClickAt(ui.Point{X: 40, Y: 40})
	if retryCalls != 1 || previewCalls != 1 {
		t.Fatalf("上传成功后点击应只预览：retry=%d preview=%d", retryCalls, previewCalls)
	}
}

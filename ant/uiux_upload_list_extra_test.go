package ant_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func uploadListExtraState(f ant.UploadFile) string {
	switch f.Status {
	case ant.UploadUploading:
		return fmt.Sprintf("uploading:%d", f.Percent)
	case ant.UploadError:
		return "error:" + f.Error
	default:
		return "done"
	}
}

func uploadListExtraButton(label string, clicks *int) ui.Element {
	btn := ui.ButtonBase().Style(s.Width(120), s.Height(24)).Label(label)
	btn.OnClick(func() { *clicks = *clicks + 1 })
	btn.Children(func() { ui.Text(label) })
	return btn
}

func uploadListExtraNear(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1.0
}

// TestUploadListExtraDefaultNilAndZeroFallback：未传 UploadListExtra、显式 nil、
// 每次返回零值 ui.Element 时整图 hash 与旧基线一致（列表 / 图片卡片），零值
// 不留下额外节点/布局变化；最后一次调用生效：fn 后传 nil 禁用，nil 后传 fn
// 启用。
func TestUploadListExtraDefaultNilAndZeroFallback(t *testing.T) {
	const (
		wantPlainListHash = "2c25cc94da698483fe96b1bbc4af81e0be90f7f8cf4e5f207fae9d57ec9a310b"
		wantPlainCardHash = "f3e4652585dede785c846671405bb10dee859ae173db55aaeff3067bdedda3fc"
	)
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("list default nil zero fallback hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles)
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainListHash {
			t.Errorf("默认列表整图 hash=%s，want 旧基线 %s", got, wantPlainListHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(620, 420, nilFiles, ant.UploadListExtra(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadListExtra(nil) 与默认列表相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(620, 420, zeroFiles, ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			zeroCalls++
			return ui.Element{}
		}))
		defer zeroTT.Close()
		if zeroCalls != len(seed) {
			t.Errorf("零值回落 extra 调用次数=%d，want %d", zeroCalls, len(seed))
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("零值 extra 回退与默认列表相差 %d 像素，want 0", d)
		}
	})

	t.Run("card default nil zero fallback hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(420, 360, baseFiles, ant.UploadPictureCard())
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainCardHash {
			t.Errorf("默认图片卡片整图 hash=%s，want 旧基线 %s", got, wantPlainCardHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(420, 360, nilFiles, ant.UploadPictureCard(), ant.UploadListExtra(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadListExtra(nil) 与默认卡片相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(420, 360, zeroFiles, ant.UploadPictureCard(),
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
		defer zeroTT.Close()
		if zeroCalls != 0 {
			t.Errorf("图片卡片不应调用 UploadListExtra：calls=%d，want 0", zeroCalls)
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("图片卡片+UploadListExtra 与默认相差 %d 像素，want 0", d)
		}
	})

	t.Run("last option wins nil disables nonnil enables", func(t *testing.T) {
		seedOne := []ant.UploadFile{{Name: "a.pdf", Path: "/tmp/a.pdf"}}
		baseFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		base := uploadActionsTester(620, 260, baseFiles)
		defer base.Close()
		disabledCalls := 0
		disabledFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		disabled := uploadActionsTester(620, 260, disabledFiles,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				disabledCalls++
				return ui.Text("should-not-show")
			}),
			ant.UploadListExtra(nil))
		defer disabled.Close()
		if disabledCalls != 0 || disabled.HasExactText("should-not-show") {
			t.Errorf("fn 后传 nil 应禁用 extra：calls=%d shown=%v", disabledCalls, disabled.HasExactText("should-not-show"))
		}
		if d := uiuxDiff(base.Image(), disabled.Image()); d != 0 {
			t.Errorf("fn 后传 nil 与默认相差 %d 像素，want 0", d)
		}
		enabledCalls := 0
		enabledFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		enabled := uploadActionsTester(620, 260, enabledFiles,
			ant.UploadListExtra(nil),
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				enabledCalls++
				return ui.Text("extra:a.pdf")
			}))
		defer enabled.Close()
		if enabledCalls != 1 || !enabled.HasExactText("extra:a.pdf") {
			t.Errorf("nil 后传 fn 应启用 extra：calls=%d shown=%v", enabledCalls, enabled.HasExactText("extra:a.pdf"))
		}
	})
}

// TestUploadListExtraListGeometryAllStates：Done / Uploading / Error 三种文本行
// 中 extra 都位于文件名之后、操作按钮之前并与文件名单行显示；Done 的预览/下载/
// 移除和 Uploading / Error 的旧按钮/进度/错误文案位置不被打乱；单独纯文本 extra
// 不并入文件名文本。默认无回调单移除按钮也在 extra 之后。
func TestUploadListExtraListGeometryAllStates(t *testing.T) {
	t.Run("done name extra before preview download remove", func(t *testing.T) {
		seed := ant.UploadFile{Name: "done.pdf", Path: "/tmp/done.pdf"}
		calls := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 300, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				calls++
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		if calls != 1 {
			t.Fatalf("Done 行 extra 调用次数=%d，want 1", calls)
		}
		nameRect, ok := tt.Find(seed.Name)
		extraRect, ok2 := tt.Find("extra:" + seed.Name)
		if !ok || !ok2 {
			t.Fatalf("找不到文件名或 extra：name=%v extra=%v", ok, ok2)
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		download := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if !uploadListExtraNear(nameRect.Y, extraRect.Y) {
			t.Errorf("extra 应与文件名单行：name=%+v extra=%+v", nameRect, extraRect)
		}
		if extraRect.X < nameRect.X+nameRect.W-0.6 {
			t.Errorf("extra 应在文件名之后：name=%+v extra=%+v", nameRect, extraRect)
		}
		if extraRect.X+extraRect.W > preview.Bounds.X+1.0 {
			t.Errorf("extra 应在预览按钮之前：extra=%+v preview=%+v", extraRect, preview.Bounds)
		}
		if !(preview.Bounds.X < download.Bounds.X && download.Bounds.X < remove.Bounds.X) {
			t.Errorf("操作按钮顺序异常：preview=%+v download=%+v remove=%+v", preview.Bounds, download.Bounds, remove.Bounds)
		}
		if !tt.HasExactText(seed.Name) || !tt.HasExactText("extra:"+seed.Name) {
			t.Error("文件名与 extra 应为独立文本节点，extra 不应并入文件名")
		}
	})

	t.Run("default single remove after extra", func(t *testing.T) {
		seed := ant.UploadFile{Name: "single.pdf", Path: "/tmp/single.pdf"}
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok := tt.Find("extra:" + seed.Name)
		if !ok {
			t.Fatal("找不到 extra 文本")
		}
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if extraRect.X < nameRect.X+nameRect.W-0.6 || extraRect.X+extraRect.W > remove.Bounds.X+1.0 {
			t.Errorf("extra 应在文件名后、旧移除按钮前：name=%+v extra=%+v remove=%+v", nameRect, extraRect, remove.Bounds)
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, remove)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("带 extra 的旧移除应生效：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("uploading and error inline name before progress actions", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
			{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
		}
		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := uploadActionsTester(700, 360, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		upName, _ := tt.Find("up.pdf")
		upExtra, ok := tt.Find("extra:up.pdf")
		if !ok {
			t.Fatal("找不到 uploading extra")
		}
		upRemove := uploadIconsButton(t, tt, uploadGuardRemoveLabel("up.pdf"))
		if !uploadListExtraNear(upName.Y, upExtra.Y) || upExtra.X < upName.X+upName.W-0.6 || upExtra.X+upExtra.W > upRemove.Bounds.X+1.0 {
			t.Errorf("Uploading 行 extra 位置不符：name=%+v extra=%+v remove=%+v", upName, upExtra, upRemove.Bounds)
		}
		if pct, ok := tt.Find("40%"); !ok || pct.Y < upName.Y+upName.H-0.6 {
			t.Errorf("Uploading 进度应在名称行下方：pct=%+v ok=%v name=%+v", pct, ok, upName)
		}

		badName, _ := tt.Find("bad.pdf")
		badExtra, ok := tt.Find("extra:bad.pdf")
		if !ok {
			t.Fatal("找不到 error extra")
		}
		badPreview := uploadIconsButton(t, tt, uploadGuardPreviewLabel("bad.pdf"))
		badRemove := uploadIconsButton(t, tt, uploadGuardRemoveLabel("bad.pdf"))
		if !uploadListExtraNear(badName.Y, badExtra.Y) || badExtra.X < badName.X+badName.W-0.6 || badExtra.X+badExtra.W > badPreview.Bounds.X+1.0 {
			t.Errorf("Error 行 extra 位置不符：name=%+v extra=%+v preview=%+v", badName, badExtra, badPreview.Bounds)
		}
		if !(badPreview.Bounds.X < badRemove.Bounds.X) {
			t.Errorf("Error 操作顺序异常：preview=%+v remove=%+v", badPreview.Bounds, badRemove.Bounds)
		}
		if errRect, ok := tt.Find("网络中断"); !ok || errRect.Y < badName.Y+badName.H-0.6 {
			t.Errorf("Error 文案应在名称行下方：err=%+v ok=%v name=%+v", errRect, ok, badName)
		}
	})

	t.Run("long name keeps extra visible before actions", func(t *testing.T) {
		seed := ant.UploadFile{Name: "a-very-long-upload-filename-for-layout-check.pdf", Path: "/tmp/long.pdf"}
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 300, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return ui.Text("extra:long")
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok := tt.Find("extra:long")
		if !ok {
			t.Fatal("长文件名下找不到 extra")
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if nameRect.X+nameRect.W > extraRect.X+0.6 || extraRect.X+extraRect.W > preview.Bounds.X+1.0 ||
			!(preview.Bounds.X < remove.Bounds.X) || remove.Bounds.X+remove.Bounds.W > 700 {
			t.Errorf("长文件名下 extra/操作区被挤出或重叠：name=%+v extra=%+v preview=%+v remove=%+v",
				nameRect, extraRect, preview.Bounds, remove.Bounds)
		}
	})
}

// TestUploadListExtraInteractiveTabOrder：extra 内可交互控件按最内层命中，点击 /
// Enter / Space 只触发自身；Tab 顺序为 extra（文件名之后）→ 预览 → 下载 → 移除
// （Uploading 行旧移除按钮前也在 extra 后）。extra 不触发内置动作/文件变化。
func TestUploadListExtraInteractiveTabOrder(t *testing.T) {
	t.Run("done extra button before preview download remove", func(t *testing.T) {
		seed := ant.UploadFile{Name: "done.pdf", Path: "/tmp/done.pdf"}
		extraClicks, previews, downloads, removes, changes := 0, 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(760, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return uploadListExtraButton("extra-btn:"+file.Name, &extraClicks)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		extraInfo := uploadIconsButton(t, tt, "extra-btn:done.pdf")
		nameRect, _ := tt.Find("done.pdf")
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		if nameRect.X+nameRect.W > extraInfo.Bounds.X+1.0 || extraInfo.Bounds.X+extraInfo.Bounds.W > previewInfo.Bounds.X+1.0 {
			t.Errorf("extra 按钮应在文件名后、预览按钮前：name=%+v extra=%+v preview=%+v", nameRect, extraInfo.Bounds, previewInfo.Bounds)
		}
		uploadIconsClickButton(t, tt, extraInfo)
		if extraClicks != 1 || previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("点击 extra 按钮应只触发自身：extra=%d previews=%d downloads=%d removes=%d changes=%d files=%v",
				extraClicks, previews, downloads, removes, changes, files.Peek())
		}
		if err := tt.Focus("extra-btn:done.pdf"); err != nil {
			t.Fatalf("聚焦 extra 按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if extraClicks != 3 || previews != 0 || downloads != 0 || removes != 0 || changes != 0 {
			t.Errorf("extra 按钮 Enter/Space 应各触发一次：extra=%d previews=%d downloads=%d removes=%d changes=%d",
				extraClicks, previews, downloads, removes, changes)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
			t.Errorf("Tab 应从 extra 到预览，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
			t.Errorf("Tab 应从预览到下载，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
			t.Errorf("Tab 应从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || previews != 0 || downloads != 0 || extraClicks != 3 {
			t.Errorf("内置移除仍应生效：removes=%d changes=%d files=%v previews=%d downloads=%d extra=%d",
				removes, changes, files.Peek(), previews, downloads, extraClicks)
		}
	})

	t.Run("uploading extra button before old single remove", func(t *testing.T) {
		seed := ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40}
		extraClicks, previews, downloads, removes, changes := 0, 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(760, 300, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return uploadListExtraButton("extra-btn:"+file.Name, &extraClicks)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		extra := uploadIconsButton(t, tt, "extra-btn:up.pdf")
		if extra.Bounds.X+extra.Bounds.W > remove.Bounds.X+1.0 {
			t.Errorf("Uploading 行 extra 按钮应在旧移除按钮前：extra=%+v remove=%+v", extra.Bounds, remove.Bounds)
		}
		if err := tt.Focus("extra-btn:up.pdf"); err != nil {
			t.Fatalf("聚焦 extra 按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
			t.Errorf("Tab 应从 Uploading extra 到旧移除按钮，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || previews != 0 || downloads != 0 || extraClicks != 0 {
			t.Errorf("Uploading 旧移除应生效：removes=%d changes=%d files=%v previews=%d downloads=%d extra=%d",
				removes, changes, files.Peek(), previews, downloads, extraClicks)
		}
	})
}

// TestUploadListExtraPictureCardIgnored：UploadPictureCard 图片卡片完全不调用
// UploadListExtra，也不渲染额外内容；带回调的三态卡片整图与旧卡片逐像素一致。
func TestUploadListExtraPictureCardIgnored(t *testing.T) {
	seed := []ant.UploadFile{
		{Name: "done.png", Path: "/tmp/done.png"},
		{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.png", Path: "/tmp/bad.png", Status: ant.UploadError, Error: "网络中断"},
	}
	baseFiles := ui.NewSignalFunc(seed, slices.Equal)
	base := uploadActionsTester(620, 360, baseFiles, ant.UploadPictureCard(),
		ant.UploadOnPreview(func(ant.UploadFile) {}),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer base.Close()
	calls := 0
	previews := 0
	files := ui.NewSignalFunc(seed, slices.Equal)
	tt := uploadActionsTester(620, 360, files, ant.UploadPictureCard(),
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			calls++
			return ui.Text("extra-should-not-appear:" + file.Name)
		}),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer tt.Close()
	if calls != 0 {
		t.Errorf("图片卡片不应调用 UploadListExtra：calls=%d，want 0", calls)
	}
	if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
		t.Errorf("图片卡片+UploadListExtra 与默认卡片相差 %d 像素，want 0", d)
	}
	for _, f := range seed {
		if tt.HasText("extra-should-not-appear:" + f.Name) {
			t.Errorf("图片卡片不应渲染 extra：%s", f.Name)
		}
	}
	uploadIconsHover(t, tt, seed[0].Name)
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed[0].Name)))
	if previews != 1 || len(files.Peek()) != len(seed) || calls != 0 {
		t.Errorf("图片卡片原预览仍应生效且不调 extra：previews=%d files=%d calls=%d", previews, len(files.Peek()), calls)
	}
}

// TestUploadListExtraHiddenListSkips：UploadShowUploadList(false) 不调用
// UploadListExtra，且隐藏列表画面与旧隐藏态逐像素一致；仍可添加文件/保留
// 文件，但隐藏期间不调用 extra。
func TestUploadListExtraHiddenListSkips(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "hidden.pdf", Path: "/tmp/hidden.pdf"}
	baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	base := uploadActionsTester(620, 300, baseFiles, ant.UploadShowUploadList(false))
	defer base.Close()
	calls, changes, picks := 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(620, 300, files,
		ant.UploadShowUploadList(false),
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			calls++
			return ui.Text("extra:" + file.Name)
		}),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/new.pdf"} }))
	defer tt.Close()
	if calls != 0 {
		t.Errorf("隐藏列表时 UploadListExtra 不应调用：calls=%d", calls)
	}
	if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
		t.Errorf("隐藏列表+extra 与旧隐藏画面相差 %d 像素，want 0", d)
	}
	if tt.HasText("extra:hidden.pdf") || tt.HasExactText(seed.Name) {
		t.Error("隐藏列表不应渲染文件名或 extra")
	}
	if len(files.Peek()) != 1 {
		t.Errorf("隐藏列表后文件应保留：%v", files.Peek())
	}
	uploadIconsHover(t, tt, dl.UploadHint)
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, dl.UploadHint))
	uploadActionsSettle(tt)
	if picks != 1 || changes != 1 || len(files.Peek()) != 2 || calls != 0 {
		t.Errorf("隐藏列表添加后不应调用 extra：picks=%d changes=%d files=%v calls=%d", picks, changes, files.Peek(), calls)
	}
}

// TestUploadListExtraEmptyAddPartialUpdateDelete：空列表不调用；首次添加按实际
// 文件调用；只更新某行 Percent/状态时只重调该行 extra（其余行不重调）；删除
// 不重调保留行；新增行按当前 file 调用；无重复/幽灵调用。
func TestUploadListExtraEmptyAddPartialUpdateDelete(t *testing.T) {
	perFile := map[string]int{}
	seen := map[string]ant.UploadFile{}
	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
	tt := uploadActionsTester(700, 360, files,
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			perFile[file.Name]++
			seen[file.Name] = file
			return ui.Text("extra:" + file.Name)
		}),
		ant.UploadOnPreview(func(ant.UploadFile) {}),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer tt.Close()
	if len(perFile) != 0 || tt.HasText("extra:") {
		t.Errorf("空列表不应调用 extra：perFile=%v", perFile)
	}
	a := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	b := ant.UploadFile{Name: "b.pdf", Path: "/tmp/b.pdf", Status: ant.UploadUploading, Percent: 30}
	files.Set([]ant.UploadFile{a, b})
	uploadActionsSettle(tt)
	if perFile["a.pdf"] != 1 || perFile["b.pdf"] != 1 {
		t.Fatalf("首次添加后调用次数不符：%v", perFile)
	}
	if !tt.HasExactText("extra:a.pdf") || !tt.HasExactText("extra:b.pdf") {
		t.Error("首次添加后应显示两行 extra")
	}
	b70 := b
	b70.Percent = 70
	files.Set([]ant.UploadFile{a, b70})
	uploadActionsSettle(tt)
	if perFile["a.pdf"] != 1 || perFile["b.pdf"] != 2 {
		t.Errorf("只更新 b Percent 应只重调 b 行 extra：perFile=%v", perFile)
	}
	if seen["b.pdf"].Percent != 70 || seen["a.pdf"] != a {
		t.Errorf("extra 收到的当前 file 不符：seen=%+v", seen)
	}
	aErr := a
	aErr.Status = ant.UploadError
	aErr.Error = "网络中断"
	files.Set([]ant.UploadFile{aErr, b70})
	uploadActionsSettle(tt)
	if perFile["a.pdf"] != 2 || perFile["b.pdf"] != 2 {
		t.Errorf("只更新 a 状态应只重调 a 行：perFile=%v", perFile)
	}
	if seen["a.pdf"].Status != ant.UploadError || seen["a.pdf"].Error != "网络中断" {
		t.Errorf("extra 未收到 a 的 Error 当前状态：%+v", seen["a.pdf"])
	}
	// 删除 a：保留行 b 不应重调。
	uploadIconsHover(t, tt, "a.pdf")
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel("a.pdf")))
	uploadActionsSettle(tt)
	if len(files.Peek()) != 1 || files.Peek()[0].Name != "b.pdf" {
		t.Fatalf("删除 a 后 files=%v", files.Peek())
	}
	if perFile["b.pdf"] != 2 || perFile["a.pdf"] != 2 {
		t.Errorf("删除 a 不应重调保留行 b：perFile=%v", perFile)
	}
	if tt.HasText("extra:a.pdf") || !tt.HasExactText("extra:b.pdf") {
		t.Error("删除后 extra 标记应只保留 b")
	}
	c := ant.UploadFile{Name: "c.pdf", Path: "/tmp/c.pdf"}
	files.Set([]ant.UploadFile{b70, c})
	uploadActionsSettle(tt)
	if perFile["b.pdf"] != 2 || perFile["c.pdf"] != 1 {
		t.Errorf("新增 c 应只调用新行 extra：perFile=%v", perFile)
	}
	if seen["c.pdf"] != c || !tt.HasExactText("extra:c.pdf") {
		t.Errorf("新增 c 的 extra 快照/标记不符：seen=%+v", seen["c.pdf"])
	}
}

// TestUploadListExtraPercentAndStatusRebuildContract：契约——extra 在行内容
// 重建时按当前 file 重新调用（Percent/状态变化会重建该行内容并重调该行 extra，
// 其他行不重调），因此 extra 可实时读取 Percent / Status / Error；行外层身份与
// 入场/退场不重播（由动画测试另测）。
func TestUploadListExtraPercentAndStatusRebuildContract(t *testing.T) {
	t.Run("percent update only changed row recalls", func(t *testing.T) {
		up1 := ant.UploadFile{Name: "one.pdf", Path: "/tmp/one.pdf", Status: ant.UploadUploading, Percent: 40}
		up2 := ant.UploadFile{Name: "two.pdf", Path: "/tmp/two.pdf", Status: ant.UploadUploading, Percent: 30}
		perFile := map[string]int{}
		files := ui.NewSignalFunc([]ant.UploadFile{up1, up2}, slices.Equal)
		tt := uploadActionsTester(700, 340, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				perFile[file.Name]++
				return ui.Text(fmt.Sprintf("p:%s:%d", file.Name, file.Percent))
			}))
		defer tt.Close()
		if perFile["one.pdf"] != 1 || perFile["two.pdf"] != 1 {
			t.Fatalf("初始调用次数=%v，want 各 1", perFile)
		}
		if !tt.HasExactText("p:one.pdf:40") || !tt.HasExactText("p:two.pdf:30") {
			t.Error("初始 extra 未显示当前 Percent")
		}
		next := up1
		next.Percent = 70
		files.Set([]ant.UploadFile{next, up2})
		tt.Frame()
		if perFile["one.pdf"] != 2 || perFile["two.pdf"] != 1 {
			t.Errorf("Percent 更新只应重调 one 行：perFile=%v", perFile)
		}
		if !tt.HasExactText("p:one.pdf:70") || tt.HasText("p:one.pdf:40") {
			t.Errorf("extra 应显示新 Percent 70：70=%v old40=%v", tt.HasExactText("p:one.pdf:70"), tt.HasText("p:one.pdf:40"))
		}
		if !tt.HasExactText("p:two.pdf:30") {
			t.Error("未更新行 extra 应保持")
		}
		uploadActionsSettle(tt)
		if perFile["one.pdf"] != 2 || perFile["two.pdf"] != 1 {
			t.Errorf("Percent 动画停稳后不应额外重调：perFile=%v", perFile)
		}
	})

	t.Run("status transitions recall with current file state", func(t *testing.T) {
		seed := ant.UploadFile{Name: "state.pdf", Path: "/tmp/state.pdf"}
		perFile := 0
		seen := []ant.UploadFile{}
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				perFile++
				seen = append(seen, file)
				return ui.Text("state:" + uploadListExtraState(file))
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()
		if perFile != 1 || !tt.HasExactText("state:done") {
			t.Fatalf("Done 初始 extra 不符：calls=%d done=%v", perFile, tt.HasExactText("state:done"))
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))

		up := seed
		up.Status = ant.UploadUploading
		up.Percent = 50
		files.Set([]ant.UploadFile{up})
		uploadActionsSettle(tt)
		if perFile != 2 || !tt.HasExactText("state:uploading:50") || tt.HasText("state:done") {
			t.Errorf("Uploading 状态 extra 未更新：calls=%d uploading50=%v staleDone=%v",
				perFile, tt.HasExactText("state:uploading:50"), tt.HasText("state:done"))
		}
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))

		bad := seed
		bad.Status = ant.UploadError
		bad.Error = "网络中断"
		files.Set([]ant.UploadFile{bad})
		uploadActionsSettle(tt)
		if perFile != 3 || !tt.HasExactText("state:error:网络中断") {
			t.Errorf("Error 状态 extra 未更新：calls=%d err=%v", perFile, tt.HasExactText("state:error:网络中断"))
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))

		files.Set([]ant.UploadFile{seed})
		uploadActionsSettle(tt)
		if perFile != 4 || !tt.HasExactText("state:done") || seen[len(seen)-1] != seed {
			t.Errorf("回到 Done 状态 extra 未按当前 file 更新：calls=%d done=%v last=%+v", perFile, tt.HasExactText("state:done"), seen[len(seen)-1])
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
	})
}

// TestUploadListExtraWithItemRender：extra 属于 origin 内部行内容，先构建完整
// origin（名称 + extra + 操作），再由 UploadItemRender 包装：外层标记在整行外，
// 几何/命中/Tab 仍为 名称后 extra、extra 后操作；Percent 更新重调 extra 但不
// 重调 itemRender、wrapper/origin 节点身份保持。
func TestUploadListExtraWithItemRender(t *testing.T) {
	t.Run("extra inside origin wrapper outside geometry and actions", func(t *testing.T) {
		seed := ant.UploadFile{Name: "done.pdf", Path: "/tmp/done.pdf"}
		wrapperCalls, extraCalls := 0, 0
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(760, 340, files,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
				wrapperCalls++
				return uploadItemRenderListWrapper("wrap:" + file.Name)
			}),
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if wrapperCalls != 1 || extraCalls != 1 {
			t.Fatalf("组合调用次数不符：wrapper=%d extra=%d，want 1/1", wrapperCalls, extraCalls)
		}
		marker, ok := tt.Find("wrap:" + seed.Name)
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok2 := tt.Find("extra:" + seed.Name)
		if !ok || !ok2 {
			t.Fatalf("组合缺少标记：marker=%v extra=%v", ok, ok2)
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		if marker.Y+marker.H > nameRect.Y+0.6 {
			t.Errorf("itemRender 包装标记应在 origin（含 extra）之上：marker=%+v name=%+v", marker, nameRect)
		}
		if extraRect.X < nameRect.X+nameRect.W-0.6 || extraRect.X+extraRect.W > preview.Bounds.X+1.0 {
			t.Errorf("extra 应在 origin 内的名称后、操作前：name=%+v extra=%+v preview=%+v", nameRect, extraRect, preview.Bounds)
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, preview)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name)))
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("组合后预览/下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || wrapperCalls != 1 || extraCalls != 1 {
			t.Errorf("组合后移除异常：removes=%d changes=%d files=%v wrapper=%d extra=%d",
				removes, changes, files.Peek(), wrapperCalls, extraCalls)
		}
	})

	t.Run("percent update recalls extra not itemRender", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40}
		wrapperCalls, extraCalls := 0, 0
		var wrapperEl, originEl ui.Element
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		tt := uploadActionsTester(700, 340, files,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
				wrapperCalls++
				originEl = origin
				w := uploadItemRenderListWrapper("wrap:" + file.Name)
				wrapperEl = w
				return w
			}),
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text(fmt.Sprintf("p:%d", file.Percent))
			}))
		defer tt.Close()
		if wrapperCalls != 1 || extraCalls != 1 || !tt.HasExactText("p:40") {
			t.Fatalf("初始组合调用/文本不符：wrapper=%d extra=%d p40=%v", wrapperCalls, extraCalls, tt.HasExactText("p:40"))
		}
		wrapperID, originID := wrapperEl.ID(), originEl.ID()
		next := up
		next.Percent = 70
		files.Set([]ant.UploadFile{next})
		uploadActionsSettle(tt)
		if extraCalls != 2 || !tt.HasExactText("p:70") || tt.HasText("p:40") {
			t.Errorf("Percent 更新应只重调 extra 并显示 70：extraCalls=%d p70=%v stale40=%v",
				extraCalls, tt.HasExactText("p:70"), tt.HasText("p:40"))
		}
		if wrapperCalls != 1 || wrapperEl.ID() != wrapperID || originEl.ID() != originID ||
			!wrapperEl.Valid() || !originEl.Valid() {
			t.Errorf("Percent 更新不应重建/重调 itemRender：wrapperCalls=%d wrapperID=%d/%d originID=%d/%d valid=%v/%v",
				wrapperCalls, wrapperEl.ID(), wrapperID, originEl.ID(), originID, wrapperEl.Valid(), originEl.Valid())
		}
		if !tt.HasExactText("wrap:up.pdf") {
			t.Error("Percent 更新后 itemRender 包装标记应保持")
		}
	})
}

// TestUploadListExtraOriginActionsAndOnRemoveCancel：带 extra 的列表行内置预览 /
// 下载 / 移除回调、OnRemove 取消与重试、OnChange 计数均保持旧语义；extra 不拦截
// 内置按钮命中，回调不会再次调用 extra。
func TestUploadListExtraOriginActionsAndOnRemoveCancel(t *testing.T) {
	t.Run("preview download remove callbacks", func(t *testing.T) {
		seed := ant.UploadFile{Name: "act.pdf", Path: "/tmp/act.pdf"}
		extraCalls, previews, downloads, removes, changes := 0, 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if extraCalls != 1 {
			t.Fatalf("extra 初始调用次数=%d，want 1", extraCalls)
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name)))
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name)))
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || extraCalls != 1 {
			t.Errorf("带 extra 预览/下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v extra=%d",
				previews, downloads, removes, changes, files.Peek(), extraCalls)
		}
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || extraCalls != 1 {
			t.Errorf("带 extra 移除异常：removes=%d changes=%d files=%v extra=%d", removes, changes, files.Peek(), extraCalls)
		}
	})

	t.Run("OnRemove false cancel and retry keeps extra row", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cancel.pdf", Path: "/tmp/cancel.pdf"}
		extraCalls := 0
		allow := false
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return allow }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 1 || changes != 0 || len(files.Peek()) != 1 || extraCalls != 1 || !tt.HasExactText("extra:"+seed.Name) {
			t.Errorf("OnRemove false 应取消并保留 extra 行：removes=%d changes=%d files=%v extra=%d marker=%v",
				removes, changes, files.Peek(), extraCalls, tt.HasExactText("extra:"+seed.Name))
		}
		allow = true
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 2 || changes != 1 || len(files.Peek()) != 0 || extraCalls != 1 {
			t.Errorf("允许后应移除一次且不重调 extra：removes=%d changes=%d files=%v extra=%d", removes, changes, files.Peek(), extraCalls)
		}
	})
}

// TestUploadListExtraDisabledAndHiddenIcons：UploadDisabled 时文本行仍显示、
// extra 仍调用/渲染且其中自定义控件归调用方控制（可交互），内置操作按钮仍不
// 渲染/不回调；隐藏移除/预览/下载、非法自定义图标回退等旧优先级不变。
func TestUploadListExtraDisabledAndHiddenIcons(t *testing.T) {
	seed := ant.UploadFile{Name: "dis.pdf", Path: "/tmp/dis.pdf"}

	t.Run("disabled list shows extra and extra control stays interactive", func(t *testing.T) {
		extraCalls, extraClicks, previews, downloads, removes, changes := 0, 0, 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files, ant.UploadDisabled(),
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				w := ui.Row().Style(s.Gap(4), s.Align(s.Center))
				w.Children(func() {
					ui.Text("extra:" + file.Name)
					uploadListExtraButton("extra-btn:"+file.Name, &extraClicks)
				})
				return w
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if extraCalls != 1 || !tt.HasExactText("extra:"+seed.Name) {
			t.Errorf("禁用列表应仍调用/显示 extra：calls=%d marker=%v", extraCalls, tt.HasExactText("extra:"+seed.Name))
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name), uploadGuardRemoveLabel(seed.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, "extra-btn:"+seed.Name))
		if extraClicks != 1 || previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用列表 extra 控件应可交互且内置回调不触发：extra=%d previews=%d downloads=%d removes=%d changes=%d files=%v",
				extraClicks, previews, downloads, removes, changes, files.Peek())
		}
	})

	t.Run("hide all icons with extra", func(t *testing.T) {
		extraCalls := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
			ant.UploadShowRemoveIcon(false),
			ant.UploadShowPreviewIcon(false),
			ant.UploadShowDownloadIcon(false),
			ant.UploadRemoveIcon("bad svg"),
			ant.UploadPreviewIcon("bad svg"),
			ant.UploadDownloadIcon("bad svg"))
		defer tt.Close()
		if extraCalls != 1 || !tt.HasExactText("extra:"+seed.Name) {
			t.Errorf("隐藏全部图标后 extra 应仍显示：calls=%d marker=%v", extraCalls, tt.HasExactText("extra:"+seed.Name))
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name), uploadGuardRemoveLabel(seed.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok := tt.Find("extra:" + seed.Name)
		if !ok || extraRect.X < nameRect.X+nameRect.W-0.6 {
			t.Errorf("隐藏全部图标后 extra 仍应在文件名后：name=%+v extra=%+v", nameRect, extraRect)
		}
	})

	t.Run("hide remove keeps preview download after extra", func(t *testing.T) {
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 320, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				return ui.Text("extra:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadShowRemoveIcon(false),
			ant.UploadRemoveIcon("bad svg"))
		defer tt.Close()
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, tt, seed.Name)
		extraRect, _ := tt.Find("extra:" + seed.Name)
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		download := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		if extraRect.X+extraRect.W > preview.Bounds.X+1.0 || preview.Bounds.X >= download.Bounds.X {
			t.Errorf("隐藏移除后 extra/预览/下载顺序异常：extra=%+v preview=%+v download=%+v", extraRect, preview.Bounds, download.Bounds)
		}
		uploadIconsClickButton(t, tt, preview)
		uploadIconsClickButton(t, tt, download)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("隐藏移除后带 extra 的预览/下载应通：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})

	t.Run("invalid remove icon fallback with extra still removes", func(t *testing.T) {
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 300, files,
			ant.UploadListExtra(func(file ant.UploadFile) ui.Element { return ui.Text("extra:" + file.Name) }),
			ant.UploadShowRemoveIcon(true),
			ant.UploadRemoveIcon("not svg"),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, tt, seed.Name)
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if remove.Bounds.W < 19.4 || remove.Bounds.W > 20.6 {
			t.Errorf("非法图标回退后的移除按钮 bounds=%+v，want 20×20", remove.Bounds)
		}
		uploadIconsClickButton(t, tt, remove)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("非法 RemoveIcon 回退后带 extra 移除应生效：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})
}

// TestUploadListExtraRTLAndCompact：紧凑档与 RTL 下 extra 仍位于逻辑「文件名后、
// 操作前」；RTL 行内物理顺序镜像（操作在左、extra 居中、文件名在右），不破坏
// 名称后/操作前契约；紧凑档保持名称 → extra → 预览 → 下载 → 移除。
func TestUploadListExtraRTLAndCompact(t *testing.T) {
	seed := ant.UploadFile{Name: "dir.pdf", Path: "/tmp/dir.pdf"}
	dirTester := func(theme ant.ThemeOption, dir ui.Direction) *ui.Tester {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := ui.NewTester(func() {
			if theme == nil {
				ant.Apply(ant.Light())
			} else {
				ant.Apply(ant.Light(theme))
			}
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Direction(dir).Children(func() {
				ant.Upload(files,
					ant.UploadListExtra(func(file ant.UploadFile) ui.Element { return ui.Text("extra:" + file.Name) }),
					ant.UploadOnPreview(func(ant.UploadFile) {}),
					ant.UploadOnDownload(func(ant.UploadFile) {}),
					ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
			})
		}, 760, 300)
		tt.SetLocale("zh-Hans")
		uploadActionsSettle(tt)
		return tt
	}

	t.Run("compact density order", func(t *testing.T) {
		tt := dirTester(ant.WithDensity(ant.Compact), ui.LeftToRight)
		defer tt.Close()
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok := tt.Find("extra:" + seed.Name)
		if !ok {
			t.Fatal("紧凑档找不到 extra")
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		download := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if !uploadListExtraNear(nameRect.Y, extraRect.Y) ||
			extraRect.X < nameRect.X+nameRect.W-0.6 ||
			extraRect.X+extraRect.W > preview.Bounds.X+1.0 ||
			!(preview.Bounds.X < download.Bounds.X && download.Bounds.X < remove.Bounds.X) {
			t.Errorf("紧凑档额外位置/顺序不符：name=%+v extra=%+v preview=%+v download=%+v remove=%+v",
				nameRect, extraRect, preview.Bounds, download.Bounds, remove.Bounds)
		}
	})

	t.Run("rtl mirrors while keeping logical order", func(t *testing.T) {
		tt := dirTester(nil, ui.RightToLeft)
		defer tt.Close()
		nameRect, _ := tt.Find(seed.Name)
		extraRect, ok := tt.Find("extra:" + seed.Name)
		if !ok {
			t.Fatal("RTL 找不到 extra")
		}
		preview := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		remove := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		// RTL 物理镜像：操作区在左、extra 居中、文件名在右；逻辑仍是名称后
		// extra、extra 后操作。
		if !(remove.Bounds.X+remove.Bounds.W <= extraRect.X+1.0 && extraRect.X+extraRect.W <= nameRect.X+0.6) {
			t.Errorf("RTL 物理顺序应镜像：remove=%+v preview=%+v extra=%+v name=%+v",
				remove.Bounds, preview.Bounds, extraRect, nameRect)
		}
		if !(remove.Bounds.X < preview.Bounds.X) {
			t.Errorf("RTL 操作区应物理镜像（移除在预览左）：preview=%+v remove=%+v", preview.Bounds, remove.Bounds)
		}
		if !uploadListExtraNear(nameRect.Y, extraRect.Y) {
			t.Errorf("RTL extra 应与文件名同一行：name=%+v extra=%+v", nameRect, extraRect)
		}
	})
}

// TestUploadListExtraEnterExitAnimationPreserved：extra 是行内 Dynamic 内容，
// 增加它不改变行外层 300ms 入场 / 退场动画与行身份；删除行不重调 extra；
// 入场首帧淡入、退场经过中间淡出帧后消失。
func TestUploadListExtraEnterExitAnimationPreserved(t *testing.T) {
	files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
	extraCalls := 0
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Upload(files, ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
				extraCalls++
				return ui.Text("extra:" + file.Name)
			}))
		})
	}, 760, 320)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if extraCalls != 0 {
		t.Fatalf("空列表 extra 调用次数=%d，want 0", extraCalls)
	}
	seed := ant.UploadFile{Name: "anim.pdf", Path: "/tmp/anim.pdf"}
	files.Set([]ant.UploadFile{seed})
	tt.Frame()
	if extraCalls != 1 {
		t.Fatalf("首次添加后 extra 调用次数=%d，want 1", extraCalls)
	}
	nameRect, ok := tt.Find(seed.Name)
	if !ok {
		t.Fatal("找不到入场文件名")
	}
	sample := ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 80, H: nameRect.H}
	firstSum := uploadMinRGBSum(tt.Image(), sample)
	if firstSum < 600 {
		t.Errorf("入场首帧文件名应接近白：minSum=%d", firstSum)
	}
	samples := []int{firstSum}
	for i := 0; i < 80 && tt.FrameRequested(); i++ {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		samples = append(samples, uploadMinRGBSum(tt.Image(), sample))
	}
	if tt.FrameRequested() {
		t.Fatal("带 extra 的入场动画超过预期帧仍未停稳")
	}
	if final := samples[len(samples)-1]; final > 160 {
		t.Errorf("入场终态文件名应完全显示：minSum=%d samples=%v", final, samples)
	}
	enterFinal := samples[len(samples)-1]
	if !slices.ContainsFunc(samples, func(v int) bool { return v > 250 && v < 700 }) {
		t.Errorf("入场应经过中间淡入值：samples=%v", samples)
	}
	if !tt.HasExactText("extra:" + seed.Name) {
		t.Error("入场后 extra 应显示")
	}

	files.Set([]ant.UploadFile{})
	tt.Frame()
	if !tt.FrameRequested() {
		t.Fatal("移除带 extra 的行应启动 300ms 退场")
	}
	sawFade := false
	for i := 0; i < 40 && tt.FrameRequested(); i++ {
		sum := uploadMinRGBSum(tt.Image(), sample)
		if sum > enterFinal+50 && sum < 760 {
			sawFade = true
		}
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	if tt.FrameRequested() {
		t.Fatal("带 extra 的退场动画超过预期帧仍未停稳")
	}
	if !sawFade {
		t.Error("带 extra 的行退场应经过淡出中间帧")
	}
	if tt.HasExactText(seed.Name) || tt.HasExactText("extra:"+seed.Name) {
		t.Error("退场结束后文件名/extra 应消失")
	}
	if extraCalls != 1 {
		t.Errorf("删除行不应重调 extra：calls=%d，want 1", extraCalls)
	}
}

// TestUploadListExtraZeroFallbackDuringStateChange：Done 有 extra，变为
// Uploading 时 fn 返回零值应回退旧 Uploading 行布局（无额外节点；进度/名称/
// 移除位置与不传 extra 的旧画面一致），回到 Done 后有效 extra 再出现；每次
// 重建按当前状态调用一次。
func TestUploadListExtraZeroFallbackDuringStateChange(t *testing.T) {
	seed := ant.UploadFile{Name: "zero.pdf", Path: "/tmp/zero.pdf"}
	calls := 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(700, 300, files,
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			calls++
			if file.Status == ant.UploadUploading {
				return ui.Element{}
			}
			return ui.Text("extra:" + file.Name)
		}),
		ant.UploadOnPreview(func(ant.UploadFile) {}),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer tt.Close()
	if calls != 1 || !tt.HasExactText("extra:"+seed.Name) {
		t.Fatalf("Done 初始 extra 未生效：calls=%d shown=%v", calls, tt.HasExactText("extra:"+seed.Name))
	}
	up := seed
	up.Status = ant.UploadUploading
	up.Percent = 50
	files.Set([]ant.UploadFile{up})
	uploadActionsSettle(tt)
	if calls != 2 || tt.HasText("extra:"+seed.Name) {
		t.Errorf("Uploading 零值回退后不应有 extra 节点：calls=%d shown=%v", calls, tt.HasText("extra:"+seed.Name))
	}
	upBaselineFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
	upBaseline := uploadActionsTester(700, 300, upBaselineFiles,
		ant.UploadOnPreview(func(ant.UploadFile) {}),
		ant.UploadOnDownload(func(ant.UploadFile) {}),
		ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
	defer upBaseline.Close()
	if d := uiuxDiff(upBaseline.Image(), tt.Image()); d != 0 {
		t.Errorf("Uploading 零值回退与旧 Uploading 布局相差 %d 像素，want 0", d)
	}
	uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
	uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
	uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))

	files.Set([]ant.UploadFile{seed})
	uploadActionsSettle(tt)
	if calls != 3 || !tt.HasExactText("extra:"+seed.Name) {
		t.Errorf("回到 Done 后有效 extra 应再现：calls=%d shown=%v", calls, tt.HasExactText("extra:"+seed.Name))
	}
	nameRect, _ := tt.Find(seed.Name)
	extraRect, ok := tt.Find("extra:" + seed.Name)
	if !ok || extraRect.X < nameRect.X+nameRect.W-0.6 {
		t.Errorf("回到 Done 后 extra 位置不符：name=%+v extra=%+v", nameRect, extraRect)
	}
}

// TestUploadListExtraPureTextNoFocusStop：纯文本/装饰 extra 不新增按钮或焦点
// 停靠点；Tab 顺序仍精确为 预览 → 下载 → 移除；extra 文本不改变 origin 内
// 按钮朗读名/命中区/焦点环显形。
func TestUploadListExtraPureTextNoFocusStop(t *testing.T) {
	seed := ant.UploadFile{Name: "text.pdf", Path: "/tmp/text.pdf"}
	previews, downloads, removes, changes := 0, 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(700, 300, files,
		ant.UploadListExtra(func(file ant.UploadFile) ui.Element {
			return ui.Text("extra:" + file.Name)
		}),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()
	labels := []string{
		uploadGuardPreviewLabel(seed.Name),
		uploadGuardDownloadLabel(seed.Name),
		uploadGuardRemoveLabel(seed.Name),
	}
	for _, label := range labels {
		info := uploadIconsButton(t, tt, label)
		if info.Bounds.W < 19.4 || info.Bounds.W > 20.6 || info.Bounds.H < 19.4 || info.Bounds.H > 20.6 {
			t.Errorf("纯文本 extra 不应改变按钮 %q 命中区：%+v", label, info.Bounds)
		}
	}
	if err := tt.Focus(labels[0]); err != nil {
		t.Fatalf("聚焦预览按钮失败: %v", err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(labels[0]) {
		t.Fatal("纯文本 extra 下预览按钮未获得焦点")
	}
	if got := uploadMinRGBSum(tt.Image(), uploadIconsButton(t, tt, labels[0]).Bounds); got >= 700 {
		t.Errorf("纯文本 extra 下预览聚焦显形异常：minSum=%d", got)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || downloads != 0 || removes != 0 {
		t.Errorf("Enter 预览异常：previews=%d downloads=%d removes=%d", previews, downloads, removes)
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[1]) {
		t.Errorf("Tab 应直接从预览到下载（纯文本 extra 无焦点停靠），focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[2]) {
		t.Errorf("Tab 应直接从下载到移除（纯文本 extra 无焦点停靠），focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if removes != 1 || changes != 1 || len(files.Peek()) != 0 || previews != 1 || downloads != 0 {
		t.Errorf("Space 移除异常：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	for _, name := range []string{"extra:" + seed.Name} {
		if tt.Focused(name) {
			t.Errorf("纯文本 extra %q 不应获得焦点", name)
		}
	}
}

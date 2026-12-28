package ant_test

import (
	"crypto/sha256"
	"fmt"
	"image"
	"math"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// 三个互不相同、填充 currentColor 的测试 SVG：与内置 Close / Eye / Download
// 的描边轮廓明显不同，可用来验证「替换图标本身」并采样颜色是否仍跟随主题
// 操作色（Done 态 TextMuted、Error 态 Danger）。
const (
	uploadTestSquareSVG  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" fill="currentColor"/></svg>`
	uploadTestCircleSVG  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="currentColor"/></svg>`
	uploadTestDiamondSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M12 1l11 11-11 11L1 12z" fill="currentColor"/></svg>`
)

func uploadIconsHash(img *image.RGBA) string {
	sum := sha256.Sum256(img.Pix)
	return fmt.Sprintf("%x", sum)
}

func uploadIconsButton(t *testing.T, tt *ui.Tester, label string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		t.Fatalf("找不到按钮 %q", label)
	}
	return info
}

func uploadIconsNoButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if info, ok := tt.AccessByRole(ui.RoleButton, label); ok {
		t.Errorf("不应出现按钮 %q：bounds=%+v disabled=%v focusable=%v", label, info.Bounds, info.Disabled, info.Focusable)
	}
}

func uploadIconsHover(t *testing.T, tt *ui.Tester, target string) {
	t.Helper()
	if err := tt.Hover(target); err != nil {
		t.Fatalf("悬停 %q 失败: %v", target, err)
	}
	uploadActionsSettle(tt)
}

func uploadIconsClickButton(t *testing.T, tt *ui.Tester, info ui.AccessInfo) {
	t.Helper()
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
}

// uploadIconsDiff 返回两图差异像素数及差异包围盒。
func uploadIconsDiff(a, b *image.RGBA) (n, minX, minY, maxX, maxY int) {
	minX, minY = 1<<30, 1<<30
	maxX, maxY = -1, -1
	br := a.Bounds()
	for y := br.Min.Y; y < br.Max.Y; y++ {
		for x := br.Min.X; x < br.Max.X; x++ {
			if a.RGBAAt(x, y) == b.RGBAAt(x, y) {
				continue
			}
			n++
			if x < minX {
				minX = x
			}
			if y < minY {
				minY = y
			}
			if x > maxX {
				maxX = x
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	return n, minX, minY, maxX, maxY
}

func uploadIconsInRect(x, y int, r ui.Rect) bool {
	return float32(x) >= r.X-1 && float32(x) <= r.X+r.W+1 &&
		float32(y) >= r.Y-1 && float32(y) <= r.Y+r.H+1
}

// uploadIconsAssertDiffInsideRects 断言 a/b 存在差异，且所有差异像素都落在给定
// 按钮 bounds 内（允许 1px 取整误差）；用于验证自定义图标只替换按钮内图标，
// 不影响其他按钮、文字、边框或布局。
func uploadIconsAssertDiffInsideRects(t *testing.T, desc string, a, b *image.RGBA, rects []ui.Rect) int {
	t.Helper()
	n, minX, minY, maxX, maxY := uploadIconsDiff(a, b)
	if n == 0 {
		t.Fatalf("%s: 应有差异像素，但整图相同", desc)
	}
	outside := 0
	br := a.Bounds()
	for y := br.Min.Y; y < br.Max.Y; y++ {
		for x := br.Min.X; x < br.Max.X; x++ {
			if a.RGBAAt(x, y) == b.RGBAAt(x, y) {
				continue
			}
			inside := false
			for _, r := range rects {
				if uploadIconsInRect(x, y, r) {
					inside = true
					break
				}
			}
			if !inside {
				outside++
			}
		}
	}
	if outside != 0 {
		t.Errorf("%s: 有 %d 个差异像素落在按钮 bounds 之外；n=%d bbox=(%d,%d)-(%d,%d) rects=%+v",
			desc, outside, n, minX, minY, maxX, maxY, rects)
	}
	return n
}

func uploadIconsDiffCountIn(a, b *image.RGBA, r ui.Rect) int {
	n := 0
	for y := int(r.Y) - 1; y <= int(r.Y+r.H)+1; y++ {
		for x := int(r.X) - 1; x <= int(r.X+r.W)+1; x++ {
			if x < a.Bounds().Min.X || y < a.Bounds().Min.Y || x >= a.Bounds().Max.X || y >= a.Bounds().Max.Y {
				continue
			}
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func uploadIconsSameRect(t *testing.T, desc string, want, got ui.Rect) {
	t.Helper()
	if math.Abs(float64(want.X-got.X)) > 0.6 || math.Abs(float64(want.Y-got.Y)) > 0.6 ||
		math.Abs(float64(want.W-got.W)) > 0.6 || math.Abs(float64(want.H-got.H)) > 0.6 {
		t.Errorf("%s: bounds=%+v，want %+v", desc, got, want)
	}
}

func uploadIconsFocusedNames(tt *ui.Tester) []string {
	var names []string
	for _, a := range tt.AccessAll() {
		if a.Focused {
			names = append(names, a.Name)
		}
	}
	return names
}

// TestUploadListIconsDefaultPixelEqual：不传新 Option 时，列表与图片卡片的
// 初始整图 SHA-256 与改动前基线逐字节一致；显式传 true / 空串 / 非法 SVG /
// 默认内置图标源码 / nil 回调时整图 hash 仍与默认一致（新 Option 默认零变化）。
func TestUploadListIconsDefaultPixelEqual(t *testing.T) {
	const (
		wantListHash      = "11160ac3e557e2ab7a1cc23163c743bc3ce30f92158a7df6595d86e4e21b9f5f"
		wantPlainListHash = "2c25cc94da698483fe96b1bbc4af81e0be90f7f8cf4e5f207fae9d57ec9a310b"
		wantCardHash      = "74bc571f287e30040c6b4d97c8f104f9840b8f40f4f0b11560d647ab1866e7ca"
		wantPlainCardHash = "f3e4652585dede785c846671405bb10dee859ae173db55aaeff3067bdedda3fc"
	)
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}
	noop := func(ant.UploadFile) {}

	t.Run("list with actions baseline and explicit defaults", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles,
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantListHash {
			t.Errorf("默认列表整图 hash=%s，want 基线 %s", got, wantListHash)
		}
		explicitFiles := ui.NewSignalFunc(seed, slices.Equal)
		explicit := uploadActionsTester(620, 420, explicitFiles,
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
			ant.UploadShowRemoveIcon(true), ant.UploadRemoveIcon(""),
			ant.UploadPreviewIcon("not svg"), ant.UploadDownloadIcon(""))
		defer explicit.Close()
		if got := uploadIconsHash(explicit.Image()); got != wantListHash {
			t.Errorf("显式 true/空串/非法 SVG 列表 hash=%s，want %s", got, wantListHash)
		}
		defaultIconsFiles := ui.NewSignalFunc(seed, slices.Equal)
		defaultIcons := uploadActionsTester(620, 420, defaultIconsFiles,
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
			ant.UploadRemoveIcon(ant.Close), ant.UploadPreviewIcon(ant.Eye),
			ant.UploadDownloadIcon(ant.Download))
		defer defaultIcons.Close()
		if got := uploadIconsHash(defaultIcons.Image()); got != wantListHash {
			t.Errorf("显式传内置默认图标源码的列表 hash=%s，want %s", got, wantListHash)
		}
	})

	t.Run("plain list baseline and explicit nil/true", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles)
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainListHash {
			t.Errorf("无回调默认列表整图 hash=%s，want 基线 %s", got, wantPlainListHash)
		}
		explicitFiles := ui.NewSignalFunc(seed, slices.Equal)
		explicit := uploadActionsTester(620, 420, explicitFiles,
			ant.UploadOnPreview(nil), ant.UploadOnDownload(nil), ant.UploadOnRemove(nil),
			ant.UploadShowRemoveIcon(true), ant.UploadRemoveIcon(""),
			ant.UploadPreviewIcon("not svg"), ant.UploadDownloadIcon(""))
		defer explicit.Close()
		if got := uploadIconsHash(explicit.Image()); got != wantPlainListHash {
			t.Errorf("无回调显式 nil/true 列表 hash=%s，want %s", got, wantPlainListHash)
		}
	})

	t.Run("picture card with actions baseline and explicit defaults", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(420, 360, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantCardHash {
			t.Errorf("默认图片卡片整图 hash=%s，want 基线 %s", got, wantCardHash)
		}
		explicitFiles := ui.NewSignalFunc(seed, slices.Equal)
		explicit := uploadActionsTester(420, 360, explicitFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
			ant.UploadShowRemoveIcon(true), ant.UploadRemoveIcon(""),
			ant.UploadPreviewIcon("bad svg"), ant.UploadDownloadIcon(""))
		defer explicit.Close()
		if got := uploadIconsHash(explicit.Image()); got != wantCardHash {
			t.Errorf("显式 true/非法图标图片卡片 hash=%s，want %s", got, wantCardHash)
		}
	})

	t.Run("plain picture card baseline and explicit nil/true", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(420, 360, baseFiles, ant.UploadPictureCard())
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainCardHash {
			t.Errorf("无回调默认图片卡片整图 hash=%s，want 基线 %s", got, wantPlainCardHash)
		}
		explicitFiles := ui.NewSignalFunc(seed, slices.Equal)
		explicit := uploadActionsTester(420, 360, explicitFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(nil), ant.UploadOnDownload(nil), ant.UploadOnRemove(nil),
			ant.UploadShowRemoveIcon(true), ant.UploadRemoveIcon(""))
		defer explicit.Close()
		if got := uploadIconsHash(explicit.Image()); got != wantPlainCardHash {
			t.Errorf("无回调显式 nil/true 图片卡片 hash=%s，want %s", got, wantPlainCardHash)
		}
	})
}

// TestUploadShowRemoveIconHidesListRemove：UploadShowRemoveIcon(false) 显式隐藏
// 列表行的移除按钮：Done / Error / Uploading 行均不渲染移除按钮（不占位、无
// 读屏按钮、不可聚焦/点击、不调 OnRemove），预览 / 下载按钮在各自既有的状态
// 规则下仍显示并可用；仅移除（无回调）的旧列表只剩文件名；显式隐藏时文件仍
// 保留、Tab 不会再落到移除按钮上。
func TestUploadShowRemoveIconHidesListRemove(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("preview download remain and no remove in any status", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles,
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		oldRemove := map[string]ui.Rect{}
		for _, f := range seed {
			oldRemove[f.Name] = uploadIconsButton(t, base, uploadGuardRemoveLabel(f.Name)).Bounds
		}

		files := ui.NewSignalFunc(seed, slices.Equal)
		var previews, downloads, removes, changes int
		var previewed, downloaded []ant.UploadFile
		tt := uploadActionsTester(620, 420, files,
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews++; previewed = append(previewed, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads++; downloaded = append(downloaded, f) }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		for _, f := range seed {
			uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(f.Name))
			_, hasPreview := tt.AccessByRole(ui.RoleButton, uploadGuardPreviewLabel(f.Name))
			if want := f.Status != ant.UploadUploading; hasPreview != want {
				t.Errorf("%s: 预览按钮存在=%v，want %v", f.Name, hasPreview, want)
			}
			_, hasDownload := tt.AccessByRole(ui.RoleButton, uploadGuardDownloadLabel(f.Name))
			if want := f.Status == ant.UploadDone; hasDownload != want {
				t.Errorf("%s: 下载按钮存在=%v，want %v", f.Name, hasDownload, want)
			}
		}
		for _, gone := range []string{dl.UploadRemove, dl.UploadPreviewFormat} {
			if tt.HasText(gone) {
				t.Errorf("隐藏移除后不应残留文案 %q", gone)
			}
		}

		uploadIconsHover(t, tt, "done.pdf")
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel("done.pdf"))
		uploadIconsClickButton(t, tt, previewInfo)
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel("done.pdf"))
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || len(previewed) != 1 || previewed[0].Name != "done.pdf" ||
			downloads != 1 || len(downloaded) != 1 || downloaded[0].Name != "done.pdf" {
			t.Errorf("预览/下载仍应可用：previews=%d %+v downloads=%d %+v", previews, previewed, downloads, downloaded)
		}
		if removes != 0 || changes != 0 || len(files.Peek()) != len(seed) {
			t.Errorf("预览/下载不应触发移除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}

		// 旧移除按钮的位置现在可能由右对齐的下载/预览按钮占据；点击它不应触发
		// OnRemove / 删除 / OnChange。Uploading 行没有其它按钮，点击更应无动作。
		for _, f := range seed {
			tt.ClickAt(oldRemove[f.Name].Center())
			tt.Frame()
		}
		if removes != 0 || changes != 0 || len(files.Peek()) != len(seed) {
			t.Errorf("点击旧移除位置不应移除文件：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}

		// Tab：预览 → 下载之后不再经过移除按钮；任何焦点名都不是移除朗读名。
		if err := tt.Focus(uploadGuardPreviewLabel("done.pdf")); err != nil {
			t.Fatalf("聚焦预览失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel("done.pdf")) {
			t.Fatal("预览按钮未获得焦点")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardDownloadLabel("done.pdf")) {
			t.Errorf("Tab 应从预览到下载（跳过不存在的移除）")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		for _, f := range seed {
			if tt.Focused(uploadGuardRemoveLabel(f.Name)) {
				t.Errorf("Tab 后仍聚焦隐藏的移除按钮 %q", f.Name)
			}
		}
		for _, name := range uploadIconsFocusedNames(tt) {
			for _, f := range seed {
				if name == uploadGuardRemoveLabel(f.Name) {
					t.Errorf("隐藏移除后不应有焦点落在移除按钮 %q 上", name)
				}
			}
		}
	})

	t.Run("only remove without callbacks leaves name and skips Tab", func(t *testing.T) {
		name := "solo.pdf"
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{{Name: name, Path: "/tmp/solo.pdf"}}, slices.Equal)
		base := uploadActionsTester(620, 260, baseFiles,
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		oldRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{{Name: name, Path: "/tmp/solo.pdf"}}, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(620, 260, files,
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(name))
		if !tt.HasExactText(name) {
			t.Errorf("仅移除列表隐藏移除后应继续显示文件名 %q", name)
		}
		uploadIconsHover(t, tt, name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(name))
		tt.ClickAt(oldRemove.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("无回调仅移除被隐藏后点击旧位置不应删除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		if err := tt.Focus(uploadGuardRemoveLabel(name)); err == nil && tt.Focused(uploadGuardRemoveLabel(name)) {
			t.Error("隐藏移除按钮不应可 Focus")
		}
		seen := map[string]bool{}
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			uploadActionsSettle(tt)
			for _, n := range uploadIconsFocusedNames(tt) {
				seen[n] = true
			}
		}
		if seen[uploadGuardRemoveLabel(name)] {
			t.Error("隐藏移除后 Tab 仍会落到移除按钮上")
		}
	})

	t.Run("uploading row has no remove when hidden", func(t *testing.T) {
		up := ant.UploadFile{Name: "uploading.pdf", Path: "/tmp/uploading.pdf", Status: ant.UploadUploading, Percent: 35}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(620, 260, baseFiles,
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		oldRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(up.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(620, 260, files,
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		uploadIconsHover(t, tt, up.Name)
		tt.ClickAt(oldRemove.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中隐藏移除后点击旧位置不应删除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})
}

// TestUploadShowRemoveIconExplicitTrueAndOverride：显式 true 恢复默认显示，
// 与未传整图逐像素一致且可正常移除（含 OnRemove nil 仍可直接删）；false 后
// 再 true 的最后一次调用生效；true 后再 false 则隐藏；OnRemove false 取消与
// 重试也保持旧语义（列表与图片卡片均测）。
func TestUploadShowRemoveIconExplicitTrueAndOverride(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}

	t.Run("list explicit true equals default and removes", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 260, baseFiles)
		defer base.Close()
		var removes, changes int
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		explicit := uploadActionsTester(620, 260, files,
			ant.UploadShowRemoveIcon(true),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer explicit.Close()
		if d := uiuxDiff(base.Image(), explicit.Image()); d != 0 {
			t.Errorf("显式 true 列表与默认整图相差 %d 像素，want 0", d)
		}
		info := uploadIconsButton(t, explicit, uploadGuardRemoveLabel(seed.Name))
		if info.Disabled || !info.Focusable {
			t.Errorf("显式 true 移除按钮应可用且可聚焦：%+v", info)
		}
		uploadIconsHover(t, explicit, seed.Name)
		uploadIconsClickButton(t, explicit, info)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("显式 true 点击移除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("last option wins false then true and true then false", func(t *testing.T) {
		restoredFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		restored := uploadActionsTester(620, 260, restoredFiles,
			ant.UploadShowRemoveIcon(false), ant.UploadShowRemoveIcon(true))
		defer restored.Close()
		uploadIconsButton(t, restored, uploadGuardRemoveLabel(seed.Name))

		hiddenFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		hidden := uploadActionsTester(620, 260, hiddenFiles,
			ant.UploadShowRemoveIcon(true), ant.UploadShowRemoveIcon(false))
		defer hidden.Close()
		uploadIconsNoButton(t, hidden, uploadGuardRemoveLabel(seed.Name))
		if len(hiddenFiles.Peek()) != 1 {
			t.Errorf("隐藏移除后文件应保留：%v", hiddenFiles.Peek())
		}
	})

	t.Run("explicit true with nil OnRemove still removes", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		changes := 0
		tt := uploadActionsTester(620, 260, files,
			ant.UploadShowRemoveIcon(true), ant.UploadOnRemove(nil),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("OnRemove nil 显式 true 应直接移除一次：files=%v changes=%d", files.Peek(), changes)
		}
	})

	t.Run("explicit true keeps OnRemove cancel and retry", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		allow := false
		calls, changes := 0, 0
		tt := uploadActionsTester(620, 260, files,
			ant.UploadShowRemoveIcon(true),
			ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return allow }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, tt, seed.Name)
		info := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsClickButton(t, tt, info)
		if calls != 1 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("OnRemove false 应取消移除：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}
		allow = true
		uploadIconsHover(t, tt, seed.Name)
		info = uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsClickButton(t, tt, info)
		if calls != 2 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("允许后应移除一次：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}
	})

	t.Run("picture card explicit true equals default old and action cards", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard())
		defer base.Close()
		calls, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		explicit := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(), ant.UploadShowRemoveIcon(true),
			ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer explicit.Close()
		if d := uiuxDiff(base.Image(), explicit.Image()); d != 0 {
			t.Errorf("旧卡片显式 true 与默认整图相差 %d 像素，want 0", d)
		}
		info := uploadIconsButton(t, explicit, uploadGuardRemoveLabel(seed.Name))
		if info.Bounds.W != 104 || info.Bounds.H != 104 {
			t.Fatalf("旧卡片显式 true bounds=%+v，want 104×104", info.Bounds)
		}
		uploadIconsClickButton(t, explicit, info)
		if calls != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("旧卡片显式 true 点击应移除：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}

		baseActionFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		baseAction := uploadActionsTester(420, 280, baseActionFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}), ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer baseAction.Close()
		actionFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		action := uploadActionsTester(420, 280, actionFiles, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(true),
			ant.UploadOnPreview(func(ant.UploadFile) {}), ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer action.Close()
		if d := uiuxDiff(baseAction.Image(), action.Image()); d != 0 {
			t.Errorf("操作卡片显式 true 与默认整图相差 %d 像素，want 0", d)
		}
		uploadIconsButton(t, action, uploadGuardRemoveLabel(seed.Name))
		uploadIconsButton(t, action, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, action, uploadGuardDownloadLabel(seed.Name))
	})
}

// TestUploadShowRemoveIconDisabledAndHidden：显式隐藏 / 显式 true / 自定义图标
// 与 UploadDisabled、UploadShowUploadList(false) 旧规则组合：禁用时不渲染任何
// 操作按钮、不可聚焦/点击、不回调；隐藏整个列表时文件行/文件格不渲染，显式
// true 或自定义图标都不能绕过这些旧规则；文件始终保留。
func TestUploadShowRemoveIconDisabledAndHidden(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	dl := ant.DefaultLocale()

	t.Run("disabled list ignores show remove and custom icons", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, ant.UploadDisabled())
		defer base.Close()
		measureFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		measure := uploadActionsTester(620, 280, measureFiles,
			ant.UploadOnPreview(func(ant.UploadFile) {}), ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer measure.Close()
		oldRemove := uploadIconsButton(t, measure, uploadGuardRemoveLabel(seed.Name)).Bounds

		for _, show := range []bool{false, true} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			calls, changes := 0, 0
			tt := uploadActionsTester(620, 280, files,
				ant.UploadDisabled(), ant.UploadShowRemoveIcon(show),
				ant.UploadRemoveIcon(uploadTestSquareSVG),
				ant.UploadPreviewIcon(uploadTestCircleSVG),
				ant.UploadDownloadIcon(uploadTestDiamondSVG),
				ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
				ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
				ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
				ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
			if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
				t.Errorf("禁用列表(showRemove=%v)+自定义图标与旧禁用画面相差 %d 像素，want 0", show, d)
			}
			for _, label := range []string{
				uploadGuardRemoveLabel(seed.Name), uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name),
			} {
				uploadIconsNoButton(t, tt, label)
			}
			tt.ClickAt(oldRemove.Center())
			tt.Frame()
			if calls != 0 || changes != 0 || len(files.Peek()) != 1 {
				t.Errorf("禁用列表(showRemove=%v)点击不应回调/移除：calls=%d changes=%d files=%v", show, calls, changes, files.Peek())
			}
			tt.Close()
		}
	})

	t.Run("disabled picture card ignores show remove and custom icons", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(), ant.UploadDisabled())
		defer base.Close()
		for _, show := range []bool{false, true} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			calls, changes := 0, 0
			tt := uploadActionsTester(420, 260, files,
				ant.UploadPictureCard(), ant.UploadDisabled(), ant.UploadShowRemoveIcon(show),
				ant.UploadRemoveIcon(uploadTestSquareSVG),
				ant.UploadPreviewIcon(uploadTestCircleSVG),
				ant.UploadDownloadIcon(uploadTestDiamondSVG),
				ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
				ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
				ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
				ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
			// 禁用卡片沿用旧规则/旧画面：本来就无操作按钮，显式 false/true 与
			// 自定义图标都不改变其像素、无障碍结构或回调。
			if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
				t.Errorf("禁用图片卡片(showRemove=%v)+自定义图标与旧禁用画面相差 %d 像素，want 0", show, d)
			}
			for _, label := range []string{
				uploadGuardRemoveLabel(seed.Name), uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name),
			} {
				uploadIconsNoButton(t, tt, label)
			}
			card := uploadIconsButton(t, tt, seed.Name)
			if !card.Disabled || card.Focusable {
				t.Errorf("禁用卡片本体应 Disabled 且不可聚焦：%+v", card)
			}
			tt.ClickAt(card.Bounds.Center())
			tt.Frame()
			if calls != 0 || changes != 0 || len(files.Peek()) != 1 {
				t.Errorf("禁用卡片(showRemove=%v)点击不应回调/移除：calls=%d changes=%d files=%v", show, calls, changes, files.Peek())
			}
			tt.Close()
		}
	})

	t.Run("show upload list false keeps files and hides rows", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, ant.UploadShowUploadList(false))
		defer base.Close()
		for _, show := range []bool{false, true} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			tt := uploadActionsTester(620, 280, files,
				ant.UploadShowUploadList(false), ant.UploadShowRemoveIcon(show),
				ant.UploadRemoveIcon(uploadTestSquareSVG),
				ant.UploadPreviewIcon(uploadTestCircleSVG),
				ant.UploadDownloadIcon(uploadTestDiamondSVG),
				ant.UploadOnPreview(func(ant.UploadFile) {}),
				ant.UploadOnDownload(func(ant.UploadFile) {}),
				ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
			if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
				t.Errorf("隐藏列表(showRemove=%v)+自定义图标与旧隐藏画面相差 %d 像素，want 0", show, d)
			}
			if tt.HasExactText(seed.Name) {
				t.Error("隐藏列表后不应渲染文件名")
			}
			uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
			uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
			uploadIconsButton(t, tt, dl.UploadHint)
			if len(files.Peek()) != 1 {
				t.Errorf("隐藏列表后文件应保留：%v", files.Peek())
			}
			tt.Close()
		}
	})

	t.Run("show upload list false picture card keeps add tile only", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(460, 300, baseFiles, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
		defer base.Close()
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(460, 300, files,
			ant.UploadPictureCard(), ant.UploadShowUploadList(false),
			ant.UploadShowRemoveIcon(false),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏图片卡片列表+自定义图标与旧隐藏画面相差 %d 像素，want 0", d)
		}
		for _, label := range []string{
			seed.Name, uploadGuardRemoveLabel(seed.Name), uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		uploadIconsButton(t, tt, dl.UploadClick)
		if len(files.Peek()) != 1 {
			t.Errorf("隐藏图片卡片列表后文件应保留：%v", files.Peek())
		}
	})
}

// TestUploadShowRemoveIconPictureCardActionRow：预览 / 下载操作行卡片隐藏移除：
// 预览与下载按钮仍可用，移除按钮不渲染、不占位（右对齐不留尾空）、不进入 Tab；
// 旧移除位置点击不触发 OnRemove；仅预览的卡片仍由卡片本体预览、移除消失；
// 仅下载的卡片本体不再走旧移除，Tab 直接到下载按钮。
func TestUploadShowRemoveIconPictureCardActionRow(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	dl := ant.DefaultLocale()

	t.Run("preview download card keeps actions without remove", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}), ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(seed.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var previews, downloads, removes, changes int
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		card := uploadIconsButton(t, tt, seed.Name)
		if card.Bounds.W != 104 || card.Bounds.H != 104 {
			t.Fatalf("预览卡片本体 bounds=%+v，want 104×104（朗读名用文件名）", card.Bounds)
		}
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if previewInfo.Bounds.W < 19.4 || previewInfo.Bounds.W > 20.6 ||
			downloadInfo.Bounds.W < 19.4 || downloadInfo.Bounds.W > 20.6 {
			t.Fatalf("操作按钮尺寸不符：preview=%+v download=%+v", previewInfo.Bounds, downloadInfo.Bounds)
		}
		// 不占位：卡片操作行居中，剩余两个按钮仍保持原来的 4 DIP 间距，
		// 整组重新居中（没有为被隐藏的移除按钮留出第三格；默认 remove 仍在）。
		basePreview := uploadIconsButton(t, base, uploadGuardPreviewLabel(seed.Name)).Bounds
		baseDownload := uploadIconsButton(t, base, uploadGuardDownloadLabel(seed.Name)).Bounds
		baseGap := baseDownload.X - (basePreview.X + basePreview.W)
		gap := downloadInfo.Bounds.X - (previewInfo.Bounds.X + previewInfo.Bounds.W)
		if math.Abs(float64(baseGap-gap)) > 0.6 {
			t.Errorf("隐藏移除后预览/下载间距 %.2f，want 原间距 %.2f", gap, baseGap)
		}
		groupCenter := (previewInfo.Bounds.X + downloadInfo.Bounds.X + downloadInfo.Bounds.W) / 2
		if math.Abs(float64(groupCenter-card.Bounds.Center().X)) > 1.0 {
			t.Errorf("隐藏移除后预览+下载组未在卡片内居中：groupCenter=%.2f cardCenter=%.2f", groupCenter, card.Bounds.Center().X)
		}
		if !(previewInfo.Bounds.X < downloadInfo.Bounds.X) {
			t.Errorf("预览/下载顺序不符：preview=%+v download=%+v", previewInfo.Bounds, downloadInfo.Bounds)
		}

		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("卡片预览/下载应可用且不触发移除：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
		tt.ClickAt(baseRemove.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("点击旧移除位置不应删除卡片：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}

		// Tab：卡片本体 → 预览 → 下载 → 「+」上传格（无移除按钮）。
		if err := tt.Focus(seed.Name); err != nil {
			t.Fatalf("聚焦卡片本体失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(seed.Name) {
			t.Fatal("卡片本体未获得焦点")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
			t.Error("Tab 应从卡片本体移到预览按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
			t.Error("Tab 应从预览移到下载按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("Tab 应从下载按钮直接到「+」上传格 %q", dl.UploadClick)
		}
	})

	t.Run("preview only card keeps card preview but no remove", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseRemove := uploadIconsButton(t, base, uploadGuardRemoveLabel(seed.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		previews, removes, changes := 0, 0, 0
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		card := uploadIconsButton(t, tt, seed.Name)
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsHover(t, tt, seed.Name)
		tt.ClickAt(card.Bounds.Center())
		tt.Frame()
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name)))
		if previews != 2 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("仅预览卡片隐藏移除后：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
		}
		tt.ClickAt(baseRemove.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("仅预览卡片点击旧移除位置不应移除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		if err := tt.Focus(seed.Name); err != nil {
			t.Fatalf("聚焦卡片本体失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
			t.Error("Tab 应从卡片本体移到预览按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("仅预览卡片隐藏移除后 Tab 应从预览直接到上传格 %q", dl.UploadClick)
		}
	})

	t.Run("download only card is not an old remove button", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(seed.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		downloads, removes, changes := 0, 0, 0
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		uploadIconsNoButton(t, tt, seed.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))

		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
			t.Errorf("仅下载卡片隐藏移除后首次 Tab 应到下载按钮，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("仅下载卡片本体不应再是可点击移除：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}
		if err := tt.Focus(uploadGuardDownloadLabel(seed.Name)); err != nil {
			t.Fatalf("聚焦下载按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsClickButton(t, tt, downloadInfo)
		if downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("仅下载卡片下载按钮应仍可用：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}
	})

	t.Run("uploading card hidden remove does not remove and done adds actions", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		done := up
		done.Status = ant.UploadDone
		done.Percent = 100
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}), ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(up.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		previews, downloads, removes, changes := 0, 0, 0, 0
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(up.Name))
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if removes != 0 || previews != 0 || downloads != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中隐藏移除后点击卡片本体不应删除/回调：removes=%d previews=%d downloads=%d changes=%d files=%v",
				removes, previews, downloads, changes, files.Peek())
		}
		files.Set([]ant.UploadFile{done})
		uploadActionsSettle(tt)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(done.Name))
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(done.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(done.Name))
		uploadIconsHover(t, tt, done.Name)
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Done 后预览/下载应出现并可用且无移除：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})
}

// TestUploadShowRemoveIconPictureCardOldCards：无预览/下载回调的旧图片卡片在
// 隐藏移除后不再有卡片本体移除按钮与「点击移除」占位，Tab 直接跳过文件卡片；
// 只有 Download 回调的卡片本体也不再是旧移除按钮（静态展示）；上传中仅移除的
// 旧卡片同样不可点击/聚焦；文件全部保留。
func TestUploadShowRemoveIconPictureCardOldCards(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	dl := ant.DefaultLocale()

	t.Run("pure remove old card hidden remove is static and not focusable", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(seed.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsNoButton(t, tt, seed.Name)
		if tt.HasText(dl.UploadRemove) {
			t.Errorf("隐藏移除后旧卡片不应渲染「点击移除」占位文字 %q", dl.UploadRemove)
		}
		tt.MoveTo(baseCard.Center())
		uploadActionsSettle(tt)
		if tt.HasText(dl.UploadRemove) {
			t.Errorf("悬停隐藏移除的旧卡片也不应出现占位文字 %q", dl.UploadRemove)
		}
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("隐藏移除后点击旧卡片中心不应删除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("隐藏移除的旧卡片不应进入 Tab，首次 Tab 应为上传格 %q，focused=%v", dl.UploadClick, uploadIconsFocusedNames(tt))
		}
	})

	t.Run("uploading pure remove card hidden is static", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(up.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, up.Name)
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中旧卡片隐藏移除后点击不应删除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})
}

// TestUploadCustomRemoveIconList：UploadRemoveIcon 有效 SVG 替换列表移除图标，
// 只在按钮 bounds 内产生差异；按钮角色/朗读名/20×20 命中区/焦点/悬停显示/
// 点击/Enter/Space 不变；Done 态 TextMuted、Error 态 Danger 的操作色过渡仍
// 生效；空串/非法 SVG 回落 Close 且整图与默认一致；OnRemove false 仍取消。
func TestUploadCustomRemoveIconList(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	removeLabel := uploadGuardRemoveLabel(seed.Name)

	t.Run("replaces default icon inside button and uses TextMuted", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles,
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, base, seed.Name)
		uploadIconsHover(t, tt, seed.Name)
		baseInfo := uploadIconsButton(t, base, removeLabel)
		info := uploadIconsButton(t, tt, removeLabel)
		uploadIconsSameRect(t, "自定义移除按钮 bounds", baseInfo.Bounds, info.Bounds)
		if info.Disabled || !info.Focusable {
			t.Errorf("自定义移除按钮应可用且可聚焦：%+v", info)
		}
		if info.Bounds.W < 19.4 || info.Bounds.W > 20.6 || info.Bounds.H < 19.4 || info.Bounds.H > 20.6 {
			t.Errorf("自定义移除按钮命中区=%+v，want 20×20", info.Bounds)
		}
		uploadIconsAssertDiffInsideRects(t, "列表移除图标", base.Image(), tt.Image(), []ui.Rect{info.Bounds})
		if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 240 || sum > 290 {
			t.Errorf("Done 态自定义移除图标 minRGBSum=%d，want 实心 currentColor TextMuted≈258", sum)
		}
		uploadIconsClickButton(t, tt, info)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("点击自定义移除按钮应移除一次：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("hover focus keyboard and OnRemove cancel", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		allow := false
		calls, changes := 0, 0
		tt := uploadActionsTester(620, 280, files,
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return allow }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		info := uploadIconsButton(t, tt, removeLabel)
		if hidden := uploadMinRGBSum(tt.Image(), info.Bounds); hidden < 740 {
			t.Errorf("未悬停/未聚焦的自定义移除按钮应透明：minSum=%d", hidden)
		}
		uploadIconsHover(t, tt, seed.Name)
		if shown := uploadMinRGBSum(tt.Image(), info.Bounds); shown >= 700 {
			t.Errorf("悬停行后自定义移除按钮应显现：minSum=%d", shown)
		}
		uploadIconsClickButton(t, tt, info)
		if calls != 1 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("OnRemove false 应取消：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}
		allow = true
		uploadIconsHover(t, tt, seed.Name)
		info = uploadIconsButton(t, tt, removeLabel)
		uploadIconsClickButton(t, tt, info)
		if calls != 2 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("OnRemove true 应移除一次：calls=%d changes=%d files=%v", calls, changes, files.Peek())
		}

		for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			calls, changes := 0, 0
			tt := uploadActionsTester(620, 280, files,
				ant.UploadRemoveIcon(uploadTestSquareSVG),
				ant.UploadOnRemove(func(ant.UploadFile) bool { calls++; return true }),
				ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
			if err := tt.Focus(removeLabel); err != nil {
				tt.Close()
				t.Fatalf("聚焦自定义移除按钮失败: %v", err)
			}
			uploadActionsSettle(tt)
			if !tt.Focused(removeLabel) {
				tt.Close()
				t.Fatal("自定义移除按钮聚焦后未获得焦点")
			}
			if got := uploadMinRGBSum(tt.Image(), uploadIconsButton(t, tt, removeLabel).Bounds); got >= 700 {
				t.Errorf("聚焦自定义移除按钮后未显现：minSum=%d", got)
			}
			tt.Key(0, key)
			tt.Frame()
			if calls != 1 || changes != 1 || len(files.Peek()) != 0 {
				t.Errorf("自定义移除按钮键盘 %v 应移除一次：calls=%d changes=%d files=%v", key, calls, changes, files.Peek())
			}
			tt.Close()
		}
	})

	t.Run("error state keeps Danger color", func(t *testing.T) {
		errFile := ant.UploadFile{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"}
		files := ui.NewSignalFunc([]ant.UploadFile{errFile}, slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		info := uploadIconsButton(t, tt, uploadGuardRemoveLabel(errFile.Name))
		if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 395 || sum > 430 {
			t.Errorf("Error 态自定义移除图标 minRGBSum=%d，want 实心 currentColor Danger≈411", sum)
		}
	})

	t.Run("empty invalid and default constant fall back pixel equal", func(t *testing.T) {
		common := []ant.UploadOption{
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
		}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, common...)
		defer base.Close()
		uploadIconsHover(t, base, seed.Name)
		want := uploadIconsHash(base.Image())
		for _, icon := range []string{"", "not svg", ant.Close} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			tt := uploadActionsTester(620, 280, files, append(append([]ant.UploadOption{}, common...), ant.UploadRemoveIcon(icon))...)
			uploadIconsHover(t, tt, seed.Name)
			if got := uploadIconsHash(tt.Image()); got != want {
				t.Errorf("UploadRemoveIcon(%q) 应回落默认图标，整图 hash=%s want=%s", icon, got, want)
			}
			tt.Close()
		}
		tt := uploadActionsTester(620, 280, ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal),
			ant.UploadRemoveIcon("not svg"))
		defer tt.Close()
		basePlain := uploadActionsTester(620, 280, ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal))
		defer basePlain.Close()
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsHover(t, basePlain, seed.Name)
		if d := uiuxDiff(basePlain.Image(), tt.Image()); d != 0 {
			t.Errorf("旧单移除按钮非法 SVG 回落与默认相差 %d 像素，want 0", d)
		}
	})
}

// TestUploadCustomPreviewIconList：UploadPreviewIcon 仅在预览按钮实际显示时
// 替换图标；有效 SVG 只改预览按钮 bounds 内像素，角色/朗读名/命中区/键盘/
// 点击与 Error 态颜色不变；空串/非法 SVG 回落 Eye；关闭/上传中/禁用/无回调时
// 与默认整图一致，不凭空显示按钮。
func TestUploadCustomPreviewIconList(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	previewLabel := uploadGuardPreviewLabel(seed.Name)

	t.Run("replaces only preview icon and keeps actions", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles,
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		previews := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		uploadIconsHover(t, base, seed.Name)
		uploadIconsHover(t, tt, seed.Name)
		basePreview := uploadIconsButton(t, base, previewLabel)
		info := uploadIconsButton(t, tt, previewLabel)
		uploadIconsSameRect(t, "自定义预览按钮 bounds", basePreview.Bounds, info.Bounds)
		if info.Disabled || !info.Focusable {
			t.Errorf("自定义预览按钮应可用且可聚焦：%+v", info)
		}
		uploadIconsAssertDiffInsideRects(t, "列表预览图标", base.Image(), tt.Image(), []ui.Rect{info.Bounds})
		if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 240 || sum > 290 {
			t.Errorf("Done 态自定义预览图标 minRGBSum=%d，want 实心 currentColor TextMuted≈258", sum)
		}
		uploadIconsClickButton(t, tt, info)
		if previews != 1 || len(files.Peek()) != 1 {
			t.Errorf("点击自定义预览按钮应只触发预览：previews=%d files=%v", previews, files.Peek())
		}
	})

	t.Run("keyboard and fallback empty invalid default", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		previews, downloads := 0, 0
		tt := uploadActionsTester(620, 280, files,
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }))
		defer tt.Close()
		if err := tt.Focus(previewLabel); err != nil {
			t.Fatalf("聚焦自定义预览按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(previewLabel) {
			t.Fatal("自定义预览按钮聚焦后未获得焦点")
		}
		if got := uploadMinRGBSum(tt.Image(), uploadIconsButton(t, tt, previewLabel).Bounds); got >= 700 {
			t.Errorf("聚焦自定义预览按钮后未显现：minSum=%d", got)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if previews != 1 || len(files.Peek()) != 1 {
			t.Errorf("Enter 自定义预览按钮应预览一次：previews=%d files=%v", previews, files.Peek())
		}

		common := []ant.UploadOption{
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
		}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, common...)
		defer base.Close()
		uploadIconsHover(t, base, seed.Name)
		want := uploadIconsHash(base.Image())
		for _, icon := range []string{"", "not svg", ant.Eye} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			tt := uploadActionsTester(620, 280, files, append(append([]ant.UploadOption{}, common...), ant.UploadPreviewIcon(icon))...)
			uploadIconsHover(t, tt, seed.Name)
			if got := uploadIconsHash(tt.Image()); got != want {
				t.Errorf("UploadPreviewIcon(%q) 应回落 Eye，整图 hash=%s want=%s", icon, got, want)
			}
			tt.Close()
		}
	})

	t.Run("hidden uploading disabled no callback and error rules", func(t *testing.T) {
		noop := func(ant.UploadFile) {}
		cases := []struct {
			name string
			file ant.UploadFile
			opts []ant.UploadOption
		}{
			{
				name: "show preview false",
				file: seed,
				opts: []ant.UploadOption{
					ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
					ant.UploadShowPreviewIcon(false),
				},
			},
			{
				name: "uploading",
				file: ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
				opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop)},
			},
			{
				name: "disabled",
				file: seed,
				opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop), ant.UploadDisabled()},
			},
			{
				name: "no callback",
				file: seed,
				opts: nil,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				baseFiles := ui.NewSignalFunc([]ant.UploadFile{tc.file}, slices.Equal)
				base := uploadActionsTester(620, 280, baseFiles, tc.opts...)
				defer base.Close()
				files := ui.NewSignalFunc([]ant.UploadFile{tc.file}, slices.Equal)
				tt := uploadActionsTester(620, 280, files,
					append(append([]ant.UploadOption{}, tc.opts...), ant.UploadPreviewIcon(uploadTestCircleSVG))...)
				defer tt.Close()
				if tc.name != "disabled" && tc.name != "no callback" {
					uploadIconsHover(t, base, tc.file.Name)
					uploadIconsHover(t, tt, tc.file.Name)
				}
				if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
					t.Errorf("UploadPreviewIcon 在 %s 下与默认相差 %d 像素，want 0", tc.name, d)
				}
				if tc.name != "no callback" {
					uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(tc.file.Name))
				}
				if len(files.Peek()) != 1 {
					t.Errorf("文件应保留：%v", files.Peek())
				}
			})
		}

		t.Run("error state preview stays visible in Danger", func(t *testing.T) {
			errFile := ant.UploadFile{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"}
			baseFiles := ui.NewSignalFunc([]ant.UploadFile{errFile}, slices.Equal)
			base := uploadActionsTester(620, 280, baseFiles, ant.UploadOnPreview(noop))
			defer base.Close()
			previews := 0
			files := ui.NewSignalFunc([]ant.UploadFile{errFile}, slices.Equal)
			tt := uploadActionsTester(620, 280, files,
				ant.UploadPreviewIcon(uploadTestCircleSVG),
				ant.UploadOnPreview(func(ant.UploadFile) { previews++ }))
			defer tt.Close()
			uploadIconsHover(t, base, errFile.Name)
			uploadIconsHover(t, tt, errFile.Name)
			info := uploadIconsButton(t, tt, uploadGuardPreviewLabel(errFile.Name))
			uploadIconsAssertDiffInsideRects(t, "Error 预览图标", base.Image(), tt.Image(), []ui.Rect{info.Bounds})
			if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 395 || sum > 430 {
				t.Errorf("Error 态自定义预览图标 minRGBSum=%d，want 实心 currentColor Danger≈411", sum)
			}
			uploadIconsClickButton(t, tt, info)
			if previews != 1 || len(files.Peek()) != 1 {
				t.Errorf("Error 态自定义预览仍应可点击：previews=%d files=%v", previews, files.Peek())
			}
		})
	})
}

// TestUploadCustomDownloadIconList：UploadDownloadIcon 仅在 Done 且下载按钮
// 显示时替换图标；Effective 差异仅限下载按钮 bounds 内；角色/朗读名/命中区/
// 点击/Space 不变；空串/非法 SVG 回落 Download；ShowDownloadIcon(false) /
// Uploading / Error / Disabled / 无回调时整图与默认一致。
func TestUploadCustomDownloadIconList(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	noop := func(ant.UploadFile) {}
	downloadLabel := uploadGuardDownloadLabel(seed.Name)

	t.Run("replaces only download icon and keeps actions", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles,
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		downloads := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 280, files,
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnPreview(noop),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		uploadIconsHover(t, base, seed.Name)
		uploadIconsHover(t, tt, seed.Name)
		baseInfo := uploadIconsButton(t, base, downloadLabel)
		info := uploadIconsButton(t, tt, downloadLabel)
		uploadIconsSameRect(t, "自定义下载按钮 bounds", baseInfo.Bounds, info.Bounds)
		if info.Disabled || !info.Focusable {
			t.Errorf("自定义下载按钮应可用且可聚焦：%+v", info)
		}
		uploadIconsAssertDiffInsideRects(t, "列表下载图标", base.Image(), tt.Image(), []ui.Rect{info.Bounds})
		if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 240 || sum > 290 {
			t.Errorf("Done 态自定义下载图标 minRGBSum=%d，want 实心 currentColor TextMuted≈258", sum)
		}
		uploadIconsClickButton(t, tt, info)
		if downloads != 1 || len(files.Peek()) != 1 {
			t.Errorf("点击自定义下载按钮应只触发下载：downloads=%d files=%v", downloads, files.Peek())
		}
	})

	t.Run("keyboard and fallback empty invalid default", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		downloads := 0
		tt := uploadActionsTester(620, 280, files,
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }))
		defer tt.Close()
		if err := tt.Focus(downloadLabel); err != nil {
			t.Fatalf("聚焦自定义下载按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(downloadLabel) {
			t.Fatal("自定义下载按钮聚焦后未获得焦点")
		}
		if got := uploadMinRGBSum(tt.Image(), uploadIconsButton(t, tt, downloadLabel).Bounds); got >= 700 {
			t.Errorf("聚焦自定义下载按钮后未显现：minSum=%d", got)
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if downloads != 1 || len(files.Peek()) != 1 {
			t.Errorf("Space 自定义下载按钮应下载一次：downloads=%d files=%v", downloads, files.Peek())
		}

		common := []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop)}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, common...)
		defer base.Close()
		uploadIconsHover(t, base, seed.Name)
		want := uploadIconsHash(base.Image())
		for _, icon := range []string{"", "not svg", ant.Download} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			tt := uploadActionsTester(620, 280, files, append(append([]ant.UploadOption{}, common...), ant.UploadDownloadIcon(icon))...)
			uploadIconsHover(t, tt, seed.Name)
			if got := uploadIconsHash(tt.Image()); got != want {
				t.Errorf("UploadDownloadIcon(%q) 应回落 Download，整图 hash=%s want=%s", icon, got, want)
			}
			tt.Close()
		}
	})

	t.Run("hidden uploading error disabled no callback rules", func(t *testing.T) {
		cases := []struct {
			name string
			file ant.UploadFile
			opts []ant.UploadOption
		}{
			{
				name: "show download false",
				file: seed,
				opts: []ant.UploadOption{
					ant.UploadOnDownload(noop),
					ant.UploadShowDownloadIcon(false),
				},
			},
			{
				name: "uploading",
				file: ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
				opts: []ant.UploadOption{ant.UploadOnDownload(noop)},
			},
			{
				name: "error",
				file: ant.UploadFile{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
				opts: []ant.UploadOption{ant.UploadOnDownload(noop)},
			},
			{
				name: "disabled",
				file: seed,
				opts: []ant.UploadOption{ant.UploadOnDownload(noop), ant.UploadDisabled()},
			},
			{
				name: "no callback",
				file: seed,
				opts: nil,
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				baseFiles := ui.NewSignalFunc([]ant.UploadFile{tc.file}, slices.Equal)
				base := uploadActionsTester(620, 280, baseFiles, tc.opts...)
				defer base.Close()
				files := ui.NewSignalFunc([]ant.UploadFile{tc.file}, slices.Equal)
				tt := uploadActionsTester(620, 280, files,
					append(append([]ant.UploadOption{}, tc.opts...), ant.UploadDownloadIcon(uploadTestDiamondSVG))...)
				defer tt.Close()
				if tc.name != "disabled" && tc.name != "no callback" {
					uploadIconsHover(t, base, tc.file.Name)
					uploadIconsHover(t, tt, tc.file.Name)
				}
				if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
					t.Errorf("UploadDownloadIcon 在 %s 下与默认相差 %d 像素，want 0", tc.name, d)
				}
				if tc.name != "no callback" {
					uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(tc.file.Name))
				}
				if len(files.Peek()) != 1 {
					t.Errorf("文件应保留：%v", files.Peek())
				}
			})
		}
	})
}

// TestUploadCustomActionIconsPictureCard：图片卡片操作行的三个自定义图标
// 各自只改自身按钮 bounds 内像素；按钮尺寸/角色/朗读名/点击仍有效；空串/非法
// SVG 回落内置图标整图一致；Error 态自定义预览与移除图标仍为 Danger 色、
// 下载仅在 Done 显示。
func TestUploadCustomActionIconsPictureCard(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	noop := func(ant.UploadFile) {}

	t.Run("replaces all three icons and keeps actions", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsHover(t, base, seed.Name)
		uploadIconsHover(t, tt, seed.Name)

		labels := []string{
			uploadGuardPreviewLabel(seed.Name),
			uploadGuardDownloadLabel(seed.Name),
			uploadGuardRemoveLabel(seed.Name),
		}
		var rects []ui.Rect
		for _, label := range labels {
			bi := uploadIconsButton(t, base, label)
			ci := uploadIconsButton(t, tt, label)
			uploadIconsSameRect(t, "卡片按钮 "+label+" bounds", bi.Bounds, ci.Bounds)
			if ci.Bounds.W < 19.4 || ci.Bounds.W > 20.6 || ci.Bounds.H < 19.4 || ci.Bounds.H > 20.6 {
				t.Errorf("卡片自定义按钮 %q 尺寸=%+v，want 20×20", label, ci.Bounds)
			}
			if ci.Disabled || !ci.Focusable {
				t.Errorf("卡片自定义按钮 %q 应可用且可聚焦：%+v", label, ci)
			}
			if n := uploadIconsDiffCountIn(base.Image(), tt.Image(), ci.Bounds); n == 0 {
				t.Errorf("卡片按钮 %q 自定义图标应产生差异像素", label)
			}
			rects = append(rects, ci.Bounds)
		}
		uploadIconsAssertDiffInsideRects(t, "图片卡片三自定义图标", base.Image(), tt.Image(), rects)

		previewInfo := uploadIconsButton(t, tt, labels[0])
		downloadInfo := uploadIconsButton(t, tt, labels[1])
		removeInfo := uploadIconsButton(t, tt, labels[2])
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("卡片预览/下载应只触发自身：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
		uploadIconsClickButton(t, tt, removeInfo)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("卡片自定义移除应移除一次：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("fallback empty invalid equals default hovered", func(t *testing.T) {
		common := []ant.UploadOption{
			ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }),
		}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, common...)
		defer base.Close()
		uploadIconsHover(t, base, seed.Name)
		want := uploadIconsHash(base.Image())
		for _, icons := range [][3]string{
			{"", "", ""},
			{"not svg", "bad", "<svg"},
			{ant.Close, ant.Eye, ant.Download},
		} {
			files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
			opts := append(append([]ant.UploadOption{}, common...),
				ant.UploadRemoveIcon(icons[0]), ant.UploadPreviewIcon(icons[1]), ant.UploadDownloadIcon(icons[2]))
			tt := uploadActionsTester(420, 280, files, opts...)
			uploadIconsHover(t, tt, seed.Name)
			if got := uploadIconsHash(tt.Image()); got != want {
				t.Errorf("卡片自定义图标回退%s hash=%s want=%s", icons, got, want)
			}
			tt.Close()
		}
	})

	t.Run("error state uses danger color and hides download", func(t *testing.T) {
		errFile := ant.UploadFile{Name: "bad.png", Path: "/tmp/bad.png", Status: ant.UploadError, Error: "网络中断"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{errFile}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		files := ui.NewSignalFunc([]ant.UploadFile{errFile}, slices.Equal)
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		uploadIconsHover(t, base, errFile.Name)
		uploadIconsHover(t, tt, errFile.Name)
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(errFile.Name))
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(errFile.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(errFile.Name))
		uploadIconsAssertDiffInsideRects(t, "Error 卡片自定义图标", base.Image(), tt.Image(),
			[]ui.Rect{previewInfo.Bounds, removeInfo.Bounds})
		for _, info := range []ui.AccessInfo{previewInfo, removeInfo} {
			if sum := uploadMinRGBSum(tt.Image(), info.Bounds); sum < 395 || sum > 430 {
				t.Errorf("Error 态卡片自定义操作图标 minRGBSum=%d，want 实心 currentColor Danger≈411（bounds=%+v）", sum, info.Bounds)
			}
		}
	})
}

// TestUploadCustomIconsKeepCardFocusRow：Round 10 的卡片聚焦操作行只由
// preview / download 决定——纯移除旧卡片传 UploadRemoveIcon 不产生操作行、
// 整图（初始与悬停）逐像素不变；显式关闭预览/下载后即使传三个自定义图标也
// 保持旧卡片；有预览/下载的卡片传自定义图标后 Tab 顺序与聚焦显形不变；
// ShowRemoveIcon(false)+自定义图标不会恢复任何按钮。
func TestUploadCustomIconsKeepCardFocusRow(t *testing.T) {
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	noop := func(ant.UploadFile) {}

	t.Run("pure remove card custom remove keeps old card pixels and structure", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("纯移除旧卡片传 UploadRemoveIcon 初始整图相差 %d 像素，want 0", d)
		}
		if partsCard, partsAction := uploadFocusButtonParts(tt, uploadGuardRemoveLabel(seed.Name)); len(partsCard) != 1 || len(partsAction) != 0 {
			t.Errorf("纯移除旧卡片不应因自定义移除图标出现操作行：card=%d action=%d", len(partsCard), len(partsAction))
		}
		uploadIconsHover(t, base, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, tt, uploadGuardRemoveLabel(seed.Name))
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("纯移除旧卡片悬停后整图相差 %d 像素，want 0", d)
		}
	})

	t.Run("cancelled preview download custom icons stay old card", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("显式关闭预览/下载后自定义图标应保持旧卡片，整图相差 %d 像素，want 0", d)
		}
		for _, label := range []string{uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name)} {
			uploadIconsNoButton(t, tt, label)
		}
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, base, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, tt, uploadGuardRemoveLabel(seed.Name))
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("显式关闭预览/下载后悬停整图相差 %d 像素，want 0", d)
		}
	})

	t.Run("custom icons keep focus row and Tab order", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnPreview(noop), ant.UploadOnDownload(noop),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		if hidden := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); hidden < 740 {
			t.Errorf("自定义图标操作行初始应透明：minSum=%d", hidden)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(seed.Name) {
			t.Fatalf("首次 Tab 应聚焦卡片本体，focused=%v", uploadIconsFocusedNames(tt))
		}
		if got := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); got >= 700 {
			t.Errorf("卡片本体聚焦后操作行未显现（自定义图标）：minSum=%d", got)
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
			t.Error("Tab 应从卡片本体移到预览按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardDownloadLabel(seed.Name)) {
			t.Error("Tab 应从预览移到下载按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardRemoveLabel(seed.Name)) {
			t.Error("Tab 应从下载移到移除按钮")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(ant.DefaultLocale().UploadClick) {
			t.Errorf("Tab 应从移除按钮到「+」上传格，focused=%v", uploadIconsFocusedNames(tt))
		}
	})

	t.Run("show remove false custom icons equal hidden default", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(420, 260, baseFiles, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(420, 260, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadPreviewIcon(uploadTestCircleSVG),
			ant.UploadDownloadIcon(uploadTestDiamondSVG),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer tt.Close()
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏移除+自定义图标与仅隐藏移除整图相差 %d 像素，want 0", d)
		}
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsNoButton(t, tt, seed.Name)
	})
}

// TestUploadShowRemoveIconKeepsFilesAndRebuild：隐藏移除只是隐藏入口——新增
// 文件仍写入 files 信号、UploadMaxCount 仍按全部文件计数；重建为默认 / 显式
// true 后已有文件仍显示且可正常移除（OnRemove nil 与回调都测）；再次隐藏后
// 文件仍在、移除入口仍不渲染。
func TestUploadShowRemoveIconKeepsFilesAndRebuild(t *testing.T) {
	dl := ant.DefaultLocale()

	t.Run("list add maxCount and rebuild remove", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.pdf", Path: "/tmp/a.pdf"}}, slices.Equal)
		picks, changes, removes := 0, 0, 0
		hidden := uploadActionsTester(620, 320, files,
			ant.UploadShowRemoveIcon(false), ant.UploadMaxCount(2),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/b.pdf"} }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }))
		uploadIconsNoButton(t, hidden, uploadGuardRemoveLabel("a.pdf"))
		uploadIconsHover(t, hidden, dl.UploadHint)
		uploadIconsClickButton(t, hidden, uploadIconsButton(t, hidden, dl.UploadHint))
		if picks != 1 || changes != 1 || len(files.Peek()) != 2 {
			t.Fatalf("隐藏移除后仍应可添加文件：picks=%d changes=%d files=%v", picks, changes, files.Peek())
		}
		if info, ok := hidden.AccessByRole(ui.RoleButton, dl.UploadHint); !ok || !info.Disabled {
			t.Errorf("达到 maxCount 后拖放区应禁用：ok=%v info=%+v", ok, info)
		}
		uploadIconsNoButton(t, hidden, uploadGuardRemoveLabel("b.pdf"))
		if removes != 0 || len(files.Peek()) != 2 {
			t.Errorf("隐藏移除期间不应移除或丢文件：removes=%d files=%v", removes, files.Peek())
		}
		hidden.Close()

		shown := uploadActionsTester(620, 320, files, ant.UploadShowRemoveIcon(true),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }))
		if !shown.HasExactText("a.pdf") || !shown.HasExactText("b.pdf") {
			t.Error("重建为显示后应呈现隐藏期间保留的全部文件")
		}
		uploadIconsHover(t, shown, "b.pdf")
		uploadIconsClickButton(t, shown, uploadIconsButton(t, shown, uploadGuardRemoveLabel("b.pdf")))
		if removes != 1 || changes != 2 || len(files.Peek()) != 1 || files.Peek()[0].Name != "a.pdf" {
			t.Errorf("重建显示后应可移除 b.pdf：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		shown.Close()

		again := uploadActionsTester(620, 320, files, ant.UploadShowRemoveIcon(false),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }))
		defer again.Close()
		uploadIconsNoButton(t, again, uploadGuardRemoveLabel("a.pdf"))
		if !again.HasExactText("a.pdf") || len(files.Peek()) != 1 {
			t.Errorf("再次隐藏后文件仍应保留并显示：files=%v", files.Peek())
		}
	})

	t.Run("list rebuild with explicit true and OnRemove nil removes", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.pdf", Path: "/tmp/a.pdf"}}, slices.Equal)
		changes := 0
		hidden := uploadActionsTester(620, 280, files, ant.UploadShowRemoveIcon(false))
		uploadIconsNoButton(t, hidden, uploadGuardRemoveLabel("a.pdf"))
		hidden.Close()

		shown := uploadActionsTester(620, 280, files, ant.UploadShowRemoveIcon(true),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer shown.Close()
		uploadIconsHover(t, shown, "a.pdf")
		uploadIconsClickButton(t, shown, uploadIconsButton(t, shown, uploadGuardRemoveLabel("a.pdf")))
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("重建显式 true 且 OnRemove nil 应直接移除：files=%v changes=%d", files.Peek(), changes)
		}
	})

	t.Run("picture card rebuild shows files and removes", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "cover.png", Path: "/tmp/cover.png"}}, slices.Equal)
		changes, removes := 0, 0
		hidden := uploadActionsTester(460, 300, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		uploadIconsNoButton(t, hidden, uploadGuardRemoveLabel("cover.png"))
		uploadIconsNoButton(t, hidden, "cover.png")
		if len(files.Peek()) != 1 {
			t.Errorf("隐藏移除图片卡片后文件应保留：%v", files.Peek())
		}
		hidden.Close()

		shown := uploadActionsTester(460, 300, files, ant.UploadPictureCard(),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer shown.Close()
		if !shown.HasText("cover.…") {
			t.Log("文件名以截断文本显示")
		}
		card := uploadIconsButton(t, shown, uploadGuardRemoveLabel("cover.png"))
		if card.Bounds.W != 104 || card.Bounds.H != 104 {
			t.Fatalf("重建后旧卡片 bounds=%+v，want 104×104", card.Bounds)
		}
		uploadIconsClickButton(t, shown, card)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("重建后旧卡片应可移除：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})
}

// TestUploadCustomIconsKeyboardAndTabOrderList：列表行三个自定义图标同时启用
// 时，初始透明、悬停显现、Tab 顺序仍为预览 → 下载 → 移除，Enter / Space /
// Enter 分别只触发预览 / 下载 / 移除一次并保持 20×20 命中区与朗读名。
func TestUploadCustomIconsKeyboardAndTabOrderList(t *testing.T) {
	seed := ant.UploadFile{Name: "a.pdf", Path: "/tmp/a.pdf"}
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	previews, downloads, removes, changes := 0, 0, 0, 0
	tt := uploadActionsTester(620, 300, files,
		ant.UploadRemoveIcon(uploadTestSquareSVG),
		ant.UploadPreviewIcon(uploadTestCircleSVG),
		ant.UploadDownloadIcon(uploadTestDiamondSVG),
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
			t.Errorf("按钮 %q 命中区=%+v，want 20×20", label, info.Bounds)
		}
		if !info.Focusable || info.Disabled {
			t.Errorf("按钮 %q 应可聚焦且可用：%+v", label, info)
		}
		if hidden := uploadMinRGBSum(tt.Image(), info.Bounds); hidden < 740 {
			t.Errorf("按钮 %q 初始应透明：minSum=%d", label, hidden)
		}
	}

	uploadIconsHover(t, tt, seed.Name)
	for _, label := range labels {
		info := uploadIconsButton(t, tt, label)
		if shown := uploadMinRGBSum(tt.Image(), info.Bounds); shown >= 700 {
			t.Errorf("悬停行后按钮 %q 未显现：minSum=%d", label, shown)
		}
	}

	if err := tt.Focus(labels[0]); err != nil {
		t.Fatalf("聚焦自定义预览按钮失败: %v", err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(labels[0]) {
		t.Fatal("自定义预览按钮未获得焦点")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("Enter 应只预览一次：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[1]) {
		t.Errorf("Tab 应从预览到下载，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if downloads != 1 || previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("Space 应只下载一次：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[2]) {
		t.Errorf("Tab 应从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if removes != 1 || changes != 1 || len(files.Peek()) != 0 || previews != 1 || downloads != 1 {
		t.Errorf("Enter 应只移除一次：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
}

// TestUploadShowRemoveIconPictureCardUploadingInteraction：Round 12 复查 R12-03
// ——隐藏移除 + OnPreview 时卡片本体的可交互性按文件状态收口：Uploading 时为
// 纯展示 Box（无按钮语义、不可聚焦/Tab、点击无动作，不因预览回调构造死按钮），
// Done / Error 且有预览时重建为可预览 ButtonBase（点击/Enter 预览、Tab 顺序
// 卡片本体 → 预览 → 上传格）；状态回到 Uploading 再次变回静态。显式 true /
// 自定义 RemoveIcon 的上传中旧移除本体保持原样；仅下载 + 隐藏移除在上传中与
// Done/Error 时卡片本体都保持静态（下载只在 Done 由操作按钮承担）。
func TestUploadShowRemoveIconPictureCardUploadingInteraction(t *testing.T) {
	dl := ant.DefaultLocale()
	up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
	done := up
	done.Status = ant.UploadDone
	done.Percent = 100
	failed := up
	failed.Status = ant.UploadError
	failed.Error = "网络中断"
	noopPreview := func(ant.UploadFile) {}

	t.Run("hidden remove uploading static then done error and uploading again", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noopPreview),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(up.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		previews, removes, changes := 0, 0, 0
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		// Uploading：没有可用的预览/移除动作，卡片本体不作为按钮存在。
		uploadIconsNoButton(t, tt, up.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(up.Name))
		if err := tt.Focus(up.Name); err == nil && tt.Focused(up.Name) {
			t.Error("上传中隐藏移除的卡片本体不应可聚焦")
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("上传中卡片本体不可 Tab，首次 Tab 应到上传格 %q，focused=%v",
				dl.UploadClick, uploadIconsFocusedNames(tt))
		}
		for _, name := range uploadIconsFocusedNames(tt) {
			if name == up.Name || name == uploadGuardRemoveLabel(up.Name) || name == uploadGuardPreviewLabel(up.Name) {
				t.Errorf("上传中隐藏移除的卡片不应获得焦点：%q", name)
			}
		}
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if previews != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中隐藏移除+预览卡片点击不应有动作：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}

		// Done：恢复为可预览的卡片本体 ButtonBase（104×104），点击 / Enter 预览。
		files.Set([]ant.UploadFile{done})
		uploadActionsSettle(tt)
		card := uploadIconsButton(t, tt, done.Name)
		if card.Bounds.W != 104 || card.Bounds.H != 104 {
			t.Fatalf("完成后卡片本体 bounds=%+v，want 104×104", card.Bounds)
		}
		if card.Disabled || !card.Focusable {
			t.Errorf("完成后预览卡片本体应可用且可聚焦：%+v", card)
		}
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(done.Name))
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(done.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(done.Name))

		uploadIconsClickButton(t, tt, card)
		if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("完成后点击卡片本体应预览一次：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}
		if err := tt.Focus(done.Name); err != nil {
			t.Fatalf("聚焦完成后卡片本体失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(done.Name) {
			t.Fatal("完成后卡片本体未获得焦点")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if previews != 2 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("完成后 Enter 卡片本体应预览：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}
		// Tab：卡片本体 → 预览按钮 → 上传格（无移除/下载按钮）。
		if err := tt.Focus(done.Name); err != nil {
			t.Fatalf("重新聚焦卡片本体失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(done.Name)) {
			t.Errorf("Tab 应从卡片本体到预览按钮，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("Tab 应从预览按钮到上传格 %q，focused=%v", dl.UploadClick, uploadIconsFocusedNames(tt))
		}
		uploadIconsHover(t, tt, done.Name)
		uploadIconsClickButton(t, tt, previewInfo)
		if previews != 3 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("完成后预览按钮应仍可点击：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}

		// Error：同样恢复预览按钮，点击卡片本体预览。
		files.Set([]ant.UploadFile{failed})
		uploadActionsSettle(tt)
		failedCard := uploadIconsButton(t, tt, failed.Name)
		if failedCard.Disabled || !failedCard.Focusable {
			t.Errorf("失败后预览卡片本体应可用且可聚焦：%+v", failedCard)
		}
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(failed.Name))
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(failed.Name))
		uploadIconsClickButton(t, tt, failedCard)
		if previews != 4 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("失败后点击卡片本体应恢复预览：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}

		// 状态回到 Uploading：本体再次变为纯展示，不再有按钮/焦点语义。
		files.Set([]ant.UploadFile{up})
		uploadActionsSettle(tt)
		uploadIconsNoButton(t, tt, up.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		tt.ClickAt(failedCard.Bounds.Center())
		tt.Frame()
		if previews != 4 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("状态回到上传中后卡片本体点击不应有动作：previews=%d removes=%d changes=%d files=%v",
				previews, removes, changes, files.Peek())
		}
	})

	t.Run("uploading explicit true and custom remove icon keep old remove body", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnPreview(noopPreview),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(true),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnPreview(noopPreview),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("上传中显式 true+自定义 RemoveIcon 与旧上传中卡片相差 %d 像素，want 0", d)
		}
		card := uploadIconsButton(t, tt, uploadGuardRemoveLabel(up.Name))
		if card.Bounds.W != 104 || card.Bounds.H != 104 {
			t.Fatalf("上传中旧移除卡片本体 bounds=%+v，want 104×104", card.Bounds)
		}
		if card.Disabled || !card.Focusable {
			t.Errorf("上传中显式 true 卡片本体应保留旧移除按钮语义：%+v", card)
		}
		uploadIconsNoButton(t, tt, up.Name)
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(up.Name))
		if err := tt.Focus(uploadGuardRemoveLabel(up.Name)); err != nil {
			t.Fatalf("聚焦上传中旧移除卡片本体失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardRemoveLabel(up.Name)) {
			t.Fatal("上传中旧移除卡片本体未获得焦点")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("上传中显式 true 的 Enter 旧移除应生效：removes=%d changes=%d files=%v",
				removes, changes, files.Peek())
		}

		// 鼠标点击同样保留旧移除路径（显式 true + 自定义 RemoveIcon）。
		files2 := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		removes2, changes2 := 0, 0
		tt2 := uploadActionsTester(420, 280, files2, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(true),
			ant.UploadRemoveIcon(uploadTestSquareSVG),
			ant.UploadOnPreview(noopPreview),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes2++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes2++ }))
		defer tt2.Close()
		uploadIconsHover(t, tt2, uploadGuardRemoveLabel(up.Name))
		uploadIconsClickButton(t, tt2, uploadIconsButton(t, tt2, uploadGuardRemoveLabel(up.Name)))
		if removes2 != 1 || changes2 != 1 || len(files2.Peek()) != 0 {
			t.Errorf("上传中显式 true 点击旧移除应生效：removes=%d changes=%d files=%v",
				removes2, changes2, files2.Peek())
		}
	})

	t.Run("uploading download only hidden stays static after done and error", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		base := uploadActionsTester(420, 280, baseFiles, ant.UploadPictureCard(),
			ant.UploadOnDownload(func(ant.UploadFile) {}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { return true }))
		defer base.Close()
		baseCard := uploadIconsButton(t, base, uploadGuardRemoveLabel(up.Name)).Bounds

		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		downloads, removes, changes := 0, 0, 0
		tt := uploadActionsTester(420, 280, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		uploadIconsNoButton(t, tt, up.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(up.Name))
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(dl.UploadClick) {
			t.Errorf("上传中仅下载+隐藏移除时卡片本体不可 Tab，首次 Tab 应到上传格 %q，focused=%v",
				dl.UploadClick, uploadIconsFocusedNames(tt))
		}
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中仅下载卡片本体点击不应有动作：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}

		// Done：操作行出现下载按钮，但卡片本体仍是纯展示（不会恢复为移除/预览按钮）。
		files.Set([]ant.UploadFile{done})
		uploadActionsSettle(tt)
		uploadIconsNoButton(t, tt, done.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(done.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(done.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(done.Name))
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Done 仅下载卡片本体点击不应有动作：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}
		if err := tt.Focus(uploadGuardDownloadLabel(done.Name)); err != nil {
			t.Fatalf("聚焦下载按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		uploadIconsClickButton(t, tt, downloadInfo)
		if downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Done 下载按钮应仍可用：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}

		// Error：下载按钮消失，卡片本体仍无按钮语义。
		files.Set([]ant.UploadFile{failed})
		uploadActionsSettle(tt)
		uploadIconsNoButton(t, tt, failed.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(failed.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(failed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(failed.Name))
		tt.ClickAt(baseCard.Center())
		tt.Frame()
		if downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Error 仅下载卡片本体点击不应有动作：downloads=%d removes=%d changes=%d files=%v",
				downloads, removes, changes, files.Peek())
		}
	})
}

package ant_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uploadItemRenderCall 记录一次 itemRender 调用收到的 origin / file / files 快照。
type uploadItemRenderCall struct {
	origin ui.Element
	file   ant.UploadFile
	files  []ant.UploadFile
}

func uploadItemRenderNames(files []ant.UploadFile) []string {
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, f.Name)
	}
	return out
}

func uploadItemRenderStatusName(status ant.UploadStatus) string {
	switch status {
	case ant.UploadUploading:
		return "uploading"
	case ant.UploadError:
		return "error"
	default:
		return "done"
	}
}

// uploadItemRenderListWrapper 列表用包装：标记文字在 origin 之上，随后由控件把
// origin 追加到 Column 末尾。Column 宽 Fill 保持旧行的横向布局；只把行往下推。
func uploadItemRenderListWrapper(marker string) ui.Element {
	w := ui.Column().Style(s.Width(s.Fill), s.Gap(4))
	w.Children(func() { ui.Text(marker) })
	return w
}

// uploadItemRenderCardWrapper 图片卡片用包装：不加 Width(Fill)（否则会占满
// 整行破坏卡片网格），标记文字在卡片格之上；宽度由内容（卡片 104）决定。
func uploadItemRenderCardWrapper(marker string) ui.Element {
	w := ui.Column().Style(s.Gap(4))
	w.Children(func() { ui.Text(marker) })
	return w
}

func uploadItemRenderRecorder(calls *[]uploadItemRenderCall) func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
	return func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
		*calls = append(*calls, uploadItemRenderCall{
			origin: origin,
			file:   file,
			files:  append([]ant.UploadFile(nil), files...),
		})
		return uploadItemRenderListWrapper("wrap:" + file.Name)
	}
}

func uploadItemRenderCardRecorder(calls *[]uploadItemRenderCall) func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
	return func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
		*calls = append(*calls, uploadItemRenderCall{
			origin: origin,
			file:   file,
			files:  append([]ant.UploadFile(nil), files...),
		})
		return uploadItemRenderCardWrapper("wrap:" + file.Name)
	}
}

// TestUploadItemRenderDefaultAndZeroFallback：未传 UploadItemRender、显式 nil
// fn、fn 每次返回零值 ui.Element 时整图 hash 与旧基线一致（列表 / 图片卡片
// 都测，旧 hash 锁定默认路径零变化）；最后一次调用生效：fn 后传 nil 禁用包装，
// nil 后传 fn 启用包装。
func TestUploadItemRenderDefaultAndZeroFallback(t *testing.T) {
	const (
		wantPlainListHash = "2c25cc94da698483fe96b1bbc4af81e0be90f7f8cf4e5f207fae9d57ec9a310b"
		wantPlainCardHash = "f3e4652585dede785c846671405bb10dee859ae173db55aaeff3067bdedda3fc"
	)
	seed := []ant.UploadFile{
		{Name: "done.pdf", Path: "/tmp/done.pdf"},
		{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40},
		{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"},
	}

	t.Run("list default nil and zero fallback hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(620, 420, baseFiles)
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainListHash {
			t.Errorf("默认列表整图 hash=%s，want 旧基线 %s", got, wantPlainListHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(620, 420, nilFiles, ant.UploadItemRender(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadItemRender(nil) 与默认列表相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(620, 420, zeroFiles, ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
			zeroCalls++
			if !origin.Valid() {
				t.Errorf("零值回落调用时 origin 应有效：%q", file.Name)
			}
			var zero ui.Element
			return zero
		}))
		defer zeroTT.Close()
		if zeroCalls != len(seed) {
			t.Errorf("零值回落 fn 调用次数=%d，want %d", zeroCalls, len(seed))
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("fn 返回零值回落 origin 与默认列表相差 %d 像素，want 0", d)
		}
	})

	t.Run("card default nil and zero fallback hash equal", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc(seed, slices.Equal)
		base := uploadActionsTester(420, 360, baseFiles, ant.UploadPictureCard())
		defer base.Close()
		if got := uploadIconsHash(base.Image()); got != wantPlainCardHash {
			t.Errorf("默认图片卡片整图 hash=%s，want 旧基线 %s", got, wantPlainCardHash)
		}
		nilFiles := ui.NewSignalFunc(seed, slices.Equal)
		nilTT := uploadActionsTester(420, 360, nilFiles, ant.UploadPictureCard(), ant.UploadItemRender(nil))
		defer nilTT.Close()
		if d := uiuxDiff(base.Image(), nilTT.Image()); d != 0 {
			t.Errorf("UploadItemRender(nil) 与默认图片卡片相差 %d 像素，want 0", d)
		}
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc(seed, slices.Equal)
		zeroTT := uploadActionsTester(420, 360, zeroFiles, ant.UploadPictureCard(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
		defer zeroTT.Close()
		if zeroCalls != len(seed) {
			t.Errorf("卡片零值回落 fn 调用次数=%d，want %d", zeroCalls, len(seed))
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("卡片 fn 返回零值回落 origin 与默认相差 %d 像素，want 0", d)
		}
	})

	t.Run("last option wins nil disables and nonnil enables", func(t *testing.T) {
		seedOne := []ant.UploadFile{{Name: "a.pdf", Path: "/tmp/a.pdf"}}
		baseFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		base := uploadActionsTester(620, 260, baseFiles)
		defer base.Close()
		disabledCalls := 0
		disabledFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		disabled := uploadActionsTester(620, 260, disabledFiles,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				disabledCalls++
				return uploadItemRenderListWrapper("should-not-show")
			}),
			ant.UploadItemRender(nil))
		defer disabled.Close()
		if disabledCalls != 0 {
			t.Errorf("fn 后传 nil 应禁用 itemRender，调用次数=%d，want 0", disabledCalls)
		}
		if disabled.HasExactText("should-not-show") {
			t.Error("fn 后传 nil 不应渲染包装标记")
		}
		if d := uiuxDiff(base.Image(), disabled.Image()); d != 0 {
			t.Errorf("fn 后传 nil 与默认相差 %d 像素，want 0", d)
		}
		enabledCalls := 0
		enabledFiles := ui.NewSignalFunc(seedOne, slices.Equal)
		enabled := uploadActionsTester(620, 260, enabledFiles,
			ant.UploadItemRender(nil),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				enabledCalls++
				return uploadItemRenderListWrapper("wrap:a.pdf")
			}))
		defer enabled.Close()
		if enabledCalls != 1 || !enabled.HasExactText("wrap:a.pdf") {
			t.Errorf("nil 后传 fn 应启用 itemRender：calls=%d marker=%v", enabledCalls, enabled.HasExactText("wrap:a.pdf"))
		}
	})
}

// TestUploadItemRenderListReceivesOriginAndFilesSnapshot：列表每行调用一次
// itemRender，按实际列表顺序收到有效的 origin、对应 file 值与独立的 files
// 当前快照；fn 内修改快照/切片不会污染文件信号，后续新行的调用能看到最新
// 列表；空列表不调用，首次添加后按实际文件调用。
func TestUploadItemRenderListReceivesOriginAndFilesSnapshot(t *testing.T) {
	t.Run("three statuses order file and snapshot", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "a.pdf", Path: "/tmp/a.pdf"},
			{Name: "b.pdf", Path: "/tmp/b.pdf", Status: ant.UploadUploading, Percent: 40},
			{Name: "c.pdf", Path: "/tmp/c.pdf", Status: ant.UploadError, Error: "网络中断"},
		}
		calls := []uploadItemRenderCall{}
		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := uploadActionsTester(620, 420, files, ant.UploadItemRender(uploadItemRenderRecorder(&calls)))
		defer tt.Close()
		if len(calls) != 3 {
			t.Fatalf("itemRender 调用次数=%d，want 3（每个实际显示行一次）", len(calls))
		}
		if got := uploadItemRenderNames(func() []ant.UploadFile {
			out := make([]ant.UploadFile, len(calls))
			for i := range calls {
				out[i] = calls[i].file
			}
			return out
		}()); !slices.Equal(got, uploadItemRenderNames(seed)) {
			t.Errorf("调用顺序 files=%v，want %v", got, uploadItemRenderNames(seed))
		}
		for i, call := range calls {
			if !call.origin.Valid() || call.origin.Bounds().W <= 0 {
				t.Errorf("第 %d 次调用 origin 应有效且有布局：valid=%v bounds=%+v", i, call.origin.Valid(), call.origin.Bounds())
			}
			if call.file != seed[i] {
				t.Errorf("第 %d 次 file=%+v，want %+v", i, call.file, seed[i])
			}
			if !slices.Equal(call.files, seed) {
				t.Errorf("第 %d 次 files 快照=%v，want %v", i, uploadItemRenderNames(call.files), uploadItemRenderNames(seed))
			}
			if !tt.HasExactText("wrap:" + seed[i].Name) {
				t.Errorf("缺第 %d 行包装标记 wrap:%s", i, seed[i].Name)
			}
			uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed[i].Name))
		}
		for _, text := range []string{"a.pdf", "40%", "网络中断"} {
			if !tt.HasText(text) {
				t.Errorf("origin 内文案 %q 未显示", text)
			}
		}
	})

	t.Run("snapshot mutation does not leak and new row sees current list", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "a.pdf", Path: "/tmp/a.pdf"},
			{Name: "b.pdf", Path: "/tmp/b.pdf"},
		}
		var recorded [][]ant.UploadFile
		callCount := 0
		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := uploadActionsTester(620, 360, files, ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
			callCount++
			recorded = append(recorded, append([]ant.UploadFile(nil), files...))
			// 故意修改快照与切片长度；信号本身必须不受影响。
			if len(files) > 0 {
				files[0].Name = "MUTATED"
				files[0].Status = ant.UploadError
				files[0].Error = "mutated"
			}
			files = append(files, ant.UploadFile{Name: "ghost.pdf", Path: "/tmp/ghost.pdf"})
			_ = files
			return uploadItemRenderListWrapper("wrap:" + file.Name)
		}))
		defer tt.Close()
		if callCount != 2 {
			t.Fatalf("初始调用次数=%d，want 2", callCount)
		}
		if got := files.Peek(); !slices.Equal(got, seed) {
			t.Errorf("fn 修改快照后信号被污染：%+v，want %+v", got, seed)
		}
		if tt.HasText("MUTATED") || tt.HasText("ghost.pdf") {
			t.Error("快照内改动不应出现在控件")
		}
		newSeed := []ant.UploadFile{
			{Name: "a.pdf", Path: "/tmp/a.pdf"},
			{Name: "b.pdf", Path: "/tmp/b.pdf"},
			{Name: "c.pdf", Path: "/tmp/c.pdf"},
		}
		files.Set(newSeed)
		uploadActionsSettle(tt)
		if callCount != 3 {
			t.Errorf("新增 c.pdf 后调用次数=%d，want 3（仅新行再调用）", callCount)
		}
		if len(recorded) != 3 || !slices.Equal(recorded[2], newSeed) {
			t.Errorf("新行收到的 files 快照=%v，want %v", uploadItemRenderNames(recorded[2]), uploadItemRenderNames(newSeed))
		}
		if got := files.Peek(); !slices.Equal(got, newSeed) {
			t.Errorf("再次修改快照后信号被污染：%+v，want %+v", got, newSeed)
		}
		if !tt.HasExactText("wrap:c.pdf") {
			t.Error("新增行缺包装标记")
		}
	})

	t.Run("empty list no call until first file added", func(t *testing.T) {
		var calls int
		files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		tt := uploadActionsTester(620, 300, files, ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
			calls++
			if len(files) != 1 || files[0] != file {
				t.Errorf("首次添加的 file/files 不符：file=%+v files=%+v", file, files)
			}
			return uploadItemRenderListWrapper("wrap:" + file.Name)
		}))
		defer tt.Close()
		if calls != 0 || tt.HasExactText("wrap:first.pdf") {
			t.Errorf("空列表不应调用 itemRender：calls=%d marker=%v", calls, tt.HasExactText("wrap:first.pdf"))
		}
		files.Set([]ant.UploadFile{{Name: "first.pdf", Path: "/tmp/first.pdf"}})
		uploadActionsSettle(tt)
		if calls != 1 || !tt.HasExactText("wrap:first.pdf") {
			t.Errorf("首次添加后应调用一次并显示包装：calls=%d marker=%v", calls, tt.HasExactText("wrap:first.pdf"))
		}
	})
}

// TestUploadItemRenderPictureCardWrapper：图片卡片两路径都包装（无操作的旧
// 卡片包 cell；有预览/下载的操作卡片包整张 card），包装标记在卡片格之上；
// Done / Uploading / Error 三种状态的卡片 file 快照正确、origin 内状态文案
// 保留；旧卡片移除与操作卡片预览/下载/移除继续有效。
func TestUploadItemRenderPictureCardWrapper(t *testing.T) {
	seed := ant.UploadFile{Name: "a.png", Path: "/tmp/a.png"}

	t.Run("old card without callbacks wraps cell and remove works", func(t *testing.T) {
		calls := []uploadItemRenderCall{}
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(520, 320, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 || calls[0].file != seed || !slices.Equal(calls[0].files, []ant.UploadFile{seed}) {
			t.Fatalf("旧卡片 itemRender 调用不符：calls=%+v", calls)
		}
		if !tt.HasExactText("wrap:a.png") {
			t.Error("旧卡片缺包装标记")
		}
		markerRect, ok := tt.Find("wrap:a.png")
		if !ok {
			t.Fatal("找不到旧卡片包装标记")
		}
		card := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if card.Bounds.W != 104 || card.Bounds.H != 104 {
			t.Fatalf("旧卡片本体 bounds=%+v，want 104×104", card.Bounds)
		}
		if markerRect.Y+markerRect.H > card.Bounds.Y+0.6 {
			t.Errorf("包装标记应在卡片本体之上：marker=%+v card=%+v", markerRect, card.Bounds)
		}
		uploadIconsClickButton(t, tt, card)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("包装后旧卡片点击移除应生效：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		if len(calls) != 1 {
			t.Errorf("移除不应再次调用 itemRender：calls=%d", len(calls))
		}
	})

	t.Run("action card wraps whole card and actions work", func(t *testing.T) {
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(520, 340, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("操作卡片 itemRender 调用次数=%d，want 1", len(calls))
		}
		markerRect, ok := tt.Find("wrap:a.png")
		if !ok {
			t.Fatal("操作卡片缺包装标记")
		}
		card := uploadIconsButton(t, tt, seed.Name)
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if markerRect.Y+markerRect.H > card.Bounds.Y+0.6 {
			t.Errorf("操作卡片包装标记应在卡片之上：marker=%+v card=%+v", markerRect, card.Bounds)
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("包装后操作卡片预览/下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
		uploadIconsClickButton(t, tt, card)
		if previews != 2 || removes != 0 || changes != 0 {
			t.Errorf("包装后操作卡片本体点击应仍预览：previews=%d removes=%d changes=%d", previews, removes, changes)
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, removeInfo)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("包装后操作卡片移除应生效：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("three status cards receive correct file snapshots", func(t *testing.T) {
		seed3 := []ant.UploadFile{
			{Name: "a.png", Path: "/tmp/a.png"},
			{Name: "b.png", Path: "/tmp/b.png", Status: ant.UploadUploading, Percent: 40},
			{Name: "c.png", Path: "/tmp/c.png", Status: ant.UploadError, Error: "网络中断"},
		}
		calls := []uploadItemRenderCall{}
		files := ui.NewSignalFunc(seed3, slices.Equal)
		tt := uploadActionsTester(620, 360, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)))
		defer tt.Close()
		if len(calls) != 3 {
			t.Fatalf("三状态卡片 itemRender 调用次数=%d，want 3", len(calls))
		}
		for i, call := range calls {
			if call.file != seed3[i] || !slices.Equal(call.files, seed3) || !call.origin.Valid() {
				t.Errorf("第 %d 张卡片快照不符：file=%+v files=%v originValid=%v", i, call.file, uploadItemRenderNames(call.files), call.origin.Valid())
			}
			if !tt.HasExactText("wrap:" + seed3[i].Name) {
				t.Errorf("缺第 %d 张卡片包装标记", i)
			}
		}
		for _, text := range []string{"a.png", "b.png", "40%", "c.png", "网络中断"} {
			if !tt.HasText(text) {
				t.Errorf("三状态卡片缺 origin 文案 %q", text)
			}
		}
	})

	t.Run("uploading hidden remove preview lifecycle stays wrapped", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		done := up
		done.Status = ant.UploadDone
		done.Percent = 100
		calls := []uploadItemRenderCall{}
		previews, removes, changes := 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		tt := uploadActionsTester(520, 340, files, ant.UploadPictureCard(),
			ant.UploadShowRemoveIcon(false),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 || !tt.HasExactText("wrap:up.png") {
			t.Fatalf("上传中卡片包装未生效：calls=%d marker=%v", len(calls), tt.HasExactText("wrap:up.png"))
		}
		uploadIconsNoButton(t, tt, up.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(up.Name))
		clickRect := calls[0].origin.Bounds()
		tt.ClickAt(clickRect.Center())
		tt.Frame()
		if previews != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("上传中包装卡片本体点击不应有动作：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
		}
		files.Set([]ant.UploadFile{done})
		uploadActionsSettle(tt)
		card := uploadIconsButton(t, tt, done.Name)
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(done.Name))
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(done.Name))
		uploadIconsClickButton(t, tt, card)
		if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
			t.Errorf("Done 后包装卡片本体应恢复预览：previews=%d removes=%d changes=%d files=%v calls=%d",
				previews, removes, changes, files.Peek(), len(calls))
		}
	})
}

// TestUploadItemRenderPercentUpdatePreservesIdentityAndEnter：列表入场动画仍
// 由 origin 播放（包装层不重播、不叠加），Percent 更新不再次调用 itemRender、
// 节点 ID 不变、不重播入场；卡片 Percent 更新保持焦点/包装身份；移除行仍保留
// 旧 300ms 退场动画（库外层只承担退场，不改变默认样式）。
func TestUploadItemRenderPercentUpdatePreservesIdentityAndEnter(t *testing.T) {
	t.Run("list enter once percent update no recall and no replay", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		calls := []uploadItemRenderCall{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
				ant.Upload(files, ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
					calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), fs...)})
					return uploadItemRenderListWrapper("wrap:" + file.Name)
				}))
			})
		}, 800, 320)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		files.Set([]ant.UploadFile{{Name: "anim.pdf", Path: "/tmp/anim.pdf", Status: ant.UploadUploading, Percent: 20}})
		tt.Frame()
		if len(calls) != 1 {
			t.Fatalf("首次添加文件后 itemRender 调用次数=%d，want 1", len(calls))
		}
		originID, origin := calls[0].origin.ID(), calls[0].origin
		nameRect, ok := tt.Find("anim.pdf")
		if !ok {
			t.Fatal("找不到入场中的文件名")
		}
		sampleRect := ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 80, H: nameRect.H}
		firstSum := uploadMinRGBSum(tt.Image(), sampleRect)
		if firstSum < 600 {
			t.Errorf("入场首帧文件名应处于淡入起点（接近白）：minSum=%d", firstSum)
		}
		samples := []int{firstSum}
		for i := 0; i < 80 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			nameRect, _ = tt.Find("anim.pdf")
			sampleRect = ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 80, H: nameRect.H}
			samples = append(samples, uploadMinRGBSum(tt.Image(), sampleRect))
		}
		if tt.FrameRequested() {
			t.Fatal("入场动画超过预期帧仍未停稳")
		}
		finalSum := samples[len(samples)-1]
		if finalSum > 160 {
			t.Errorf("入场终态文件名应完全显示：minSum=%d samples=%v", finalSum, samples)
		}
		if !slices.ContainsFunc(samples, func(v int) bool { return v > 250 && v < 700 }) {
			t.Errorf("入场应经过中间淡入值：samples=%v", samples)
		}
		if len(calls) != 1 || !origin.Valid() || origin.ID() != originID {
			t.Errorf("入场后 origin 身份应保持：calls=%d originID=%d/%d valid=%v", len(calls), origin.ID(), originID, origin.Valid())
		}
		// Percent 更新：包装层不重建/不重新调用 itemRender，不重播入场。
		files.Set([]ant.UploadFile{{Name: "anim.pdf", Path: "/tmp/anim.pdf", Status: ant.UploadUploading, Percent: 70}})
		tt.Frame()
		nameRect, _ = tt.Find("anim.pdf")
		sampleRect = ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 80, H: nameRect.H}
		if got := uploadMinRGBSum(tt.Image(), sampleRect); got > 220 {
			t.Errorf("Percent 更新首帧文件名不应退回淡入透明：minSum=%d", got)
		}
		uploadActionsSettle(tt)
		if len(calls) != 1 {
			t.Errorf("Percent 更新不应再次调用 itemRender：calls=%d", len(calls))
		}
		if origin.ID() != originID || !origin.Valid() {
			t.Errorf("Percent 更新后 origin 节点身份改变：ID=%d want %d valid=%v", origin.ID(), originID, origin.Valid())
		}
		if !tt.HasText("70%") || tt.HasText("20%") {
			t.Errorf("Percent 更新后 origin 内应显示 70%% 而非 20%%：70=%v 20=%v", tt.HasText("70%"), tt.HasText("20%"))
		}
		if !tt.HasExactText("wrap:anim.pdf") {
			t.Error("包装层在 Percent 更新后应保持")
		}
	})

	t.Run("card enter animation preserved around wrapper", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile(nil), slices.Equal)
		calls := []uploadItemRenderCall{}
		tt := ui.NewTester(func() {
			ant.Apply(ant.Light())
			ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
				ant.Upload(files, ant.UploadPictureCard(),
					ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
						calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), fs...)})
						return uploadItemRenderCardWrapper("wrap:" + file.Name)
					}))
			})
		}, 520, 340)
		defer tt.Close()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		files.Set([]ant.UploadFile{{Name: "a.png", Path: "/tmp/a.png", Status: ant.UploadUploading, Percent: 40}})
		tt.Frame()
		if len(calls) != 1 {
			t.Fatalf("卡片入场 itemRender 调用次数=%d，want 1", len(calls))
		}
		nameRect, ok := tt.Find("a.png")
		if !ok {
			t.Fatal("找不到入场中的卡片文件名")
		}
		sampleRect := ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 60, H: nameRect.H}
		firstSum := uploadMinRGBSum(tt.Image(), sampleRect)
		if firstSum < 600 {
			t.Errorf("卡片入场首帧文件名应接近白：minSum=%d", firstSum)
		}
		samples := []int{firstSum}
		for i := 0; i < 80 && tt.FrameRequested(); i++ {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
			nameRect, _ = tt.Find("a.png")
			sampleRect = ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 60, H: nameRect.H}
			samples = append(samples, uploadMinRGBSum(tt.Image(), sampleRect))
		}
		if tt.FrameRequested() {
			t.Fatal("卡片入场动画超过预期帧仍未停稳")
		}
		if final := samples[len(samples)-1]; final > 600 {
			t.Errorf("卡片入场终态文件名应完全显示：minSum=%d samples=%v", final, samples)
		}
		if !slices.ContainsFunc(samples, func(v int) bool { return v > 250 && v < 700 }) {
			t.Errorf("卡片入场应经过中间淡入值：samples=%v", samples)
		}
		if len(calls) != 1 || !calls[0].origin.Valid() {
			t.Errorf("卡片入场后 origin 应保持：calls=%d valid=%v", len(calls), calls[0].origin.Valid())
		}
	})

	t.Run("card percent update keeps focus and wrapper identity", func(t *testing.T) {
		up := ant.UploadFile{Name: "a.png", Path: "/tmp/a.png", Status: ant.UploadUploading, Percent: 40}
		calls := []uploadItemRenderCall{}
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		tt := uploadActionsTester(520, 340, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("卡片 itemRender 调用次数=%d，want 1", len(calls))
		}
		originID := calls[0].origin.ID()
		refocused := func() {
			if err := tt.Focus(uploadGuardRemoveLabel(up.Name)); err != nil {
				t.Fatalf("聚焦上传中卡片本体失败: %v", err)
			}
			uploadActionsSettle(tt)
			if !tt.Focused(uploadGuardRemoveLabel(up.Name)) {
				t.Fatal("上传中卡片本体未获得焦点")
			}
		}
		refocused()
		up75 := up
		up75.Percent = 75
		files.Set([]ant.UploadFile{up75})
		uploadActionsSettle(tt)
		if len(calls) != 1 || calls[0].origin.ID() != originID {
			t.Errorf("卡片 Percent 更新不应重建/重复调用：calls=%d originID=%d want %d", len(calls), calls[0].origin.ID(), originID)
		}
		if !tt.Focused(uploadGuardRemoveLabel(up.Name)) {
			t.Error("卡片 Percent 更新后 origin 焦点应保持")
		}
		if !tt.HasText("75%") || tt.HasText("40%") {
			t.Errorf("卡片 Percent 更新后应显示 75%% 而非 40%%：75=%v 40=%v", tt.HasText("75%"), tt.HasText("40%"))
		}
		if !tt.HasExactText("wrap:a.png") {
			t.Error("卡片 Percent 更新后包装标记应保持")
		}
		// 仍能点击旧移除卡片本体；包装不影响动作。
		uploadIconsHover(t, tt, uploadGuardRemoveLabel(up.Name))
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(up.Name)))
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("卡片 Percent 更新后移除应仍生效：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
	})

	t.Run("exit animation preserved around wrapper", func(t *testing.T) {
		seed := ant.UploadFile{Name: "exit.pdf", Path: "/tmp/exit.pdf"}
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(700, 300, files, ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
			return uploadItemRenderListWrapper("wrap:" + file.Name)
		}))
		defer tt.Close()
		nameRect, ok := tt.Find(seed.Name)
		if !ok {
			t.Fatal("找不到待退场文件名")
		}
		sample := ui.Rect{X: nameRect.X, Y: nameRect.Y, W: 80, H: nameRect.H}
		before := uploadMinRGBSum(tt.Image(), sample)
		files.Set([]ant.UploadFile{})
		tt.Frame()
		if !tt.FrameRequested() {
			t.Fatal("移除包装行应启动原 300ms 退场动画")
		}
		sawFade := false
		for i := 0; i < 40 && tt.FrameRequested(); i++ {
			sum := uploadMinRGBSum(tt.Image(), sample)
			if sum > before+50 && sum < 760 {
				sawFade = true
			}
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("退场动画超过预期帧仍未停稳")
		}
		if !sawFade {
			t.Error("包装行退场应经过淡出中间帧（不是立即消失）")
		}
		if tt.HasExactText(seed.Name) || tt.HasExactText("wrap:"+seed.Name) {
			t.Error("退场结束后文件名/包装标记应消失")
		}
	})
}

// TestUploadItemRenderStatusChangesUpdateOriginInPlace：已包装行/卡片的
// Done → Uploading → Error → Done 状态变化只更新 origin 内建内容（进度文案、
// 错误文案、操作按钮既有显隐规则），itemRender 不重新调用、origin 节点 ID
// 不变、包装标记保留首次快照文本；三态都按旧规则呈现。
func TestUploadItemRenderStatusChangesUpdateOriginInPlace(t *testing.T) {
	t.Run("list status transitions in place", func(t *testing.T) {
		seed := ant.UploadFile{Name: "state.pdf", Path: "/tmp/state.pdf"}
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 320, files,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
				calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), fs...)})
				return uploadItemRenderListWrapper("wrap:" + uploadItemRenderStatusName(file.Status))
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("初始 itemRender 调用次数=%d，want 1", len(calls))
		}
		origin := calls[0].origin
		originID := origin.ID()
		marker := "wrap:" + uploadItemRenderStatusName(calls[0].file.Status)
		if !tt.HasExactText(marker) {
			t.Errorf("缺初始包装标记 %q", marker)
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))

		up := seed
		up.Status = ant.UploadUploading
		up.Percent = 40
		files.Set([]ant.UploadFile{up})
		uploadActionsSettle(tt)
		if len(calls) != 1 || origin.ID() != originID || !origin.Valid() {
			t.Errorf("Done→Uploading 不应重建/重新调用：calls=%d originID=%d want %d valid=%v", len(calls), origin.ID(), originID, origin.Valid())
		}
		if !tt.HasText("40%") {
			t.Error("Uploading 态 origin 应显示 40%")
		}
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if !tt.HasExactText(marker) {
			t.Error("Uploading 更新后包装标记应保持首次快照")
		}

		bad := seed
		bad.Status = ant.UploadError
		bad.Error = "网络中断"
		files.Set([]ant.UploadFile{bad})
		uploadActionsSettle(tt)
		if len(calls) != 1 || origin.ID() != originID {
			t.Errorf("Uploading→Error 不应重建/重新调用：calls=%d originID=%d", len(calls), origin.ID())
		}
		if !tt.HasText("网络中断") {
			t.Error("Error 态 origin 应显示错误文案")
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name)))
		if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Error 态包装行预览应仍生效：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
		}

		files.Set([]ant.UploadFile{seed})
		uploadActionsSettle(tt)
		if len(calls) != 1 || origin.ID() != originID {
			t.Errorf("Error→Done 不应重建/重新调用：calls=%d originID=%d", len(calls), origin.ID())
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if !tt.HasExactText(marker) {
			t.Error("回到 Done 后包装标记应仍为首次快照")
		}
	})

	t.Run("card status transitions in place", func(t *testing.T) {
		seed := ant.UploadFile{Name: "card.png", Path: "/tmp/card.png"}
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(560, 360, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("卡片初始 itemRender 调用次数=%d，want 1", len(calls))
		}
		originID := calls[0].origin.ID()
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))

		up := seed
		up.Status = ant.UploadUploading
		up.Percent = 50
		files.Set([]ant.UploadFile{up})
		uploadActionsSettle(tt)
		if len(calls) != 1 || calls[0].origin.ID() != originID {
			t.Errorf("卡片 Done→Uploading 不应重建：calls=%d originID=%d want %d", len(calls), calls[0].origin.ID(), originID)
		}
		if !tt.HasText("50%") {
			t.Error("卡片 Uploading 态应显示 50%")
		}
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))

		bad := seed
		bad.Status = ant.UploadError
		bad.Error = "网络中断"
		files.Set([]ant.UploadFile{bad})
		uploadActionsSettle(tt)
		if len(calls) != 1 || calls[0].origin.ID() != originID {
			t.Errorf("卡片 Uploading→Error 不应重建：calls=%d originID=%d", len(calls), calls[0].origin.ID())
		}
		if !tt.HasText("网络中断") {
			t.Error("卡片 Error 态应显示错误文案")
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name)))
		if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("卡片 Error 态预览应生效：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
		}

		files.Set([]ant.UploadFile{seed})
		uploadActionsSettle(tt)
		if len(calls) != 1 || calls[0].origin.ID() != originID || !tt.HasExactText("wrap:card.png") {
			t.Errorf("卡片 Error→Done 应原位更新并保留包装：calls=%d originID=%d marker=%v",
				len(calls), calls[0].origin.ID(), tt.HasExactText("wrap:card.png"))
		}
		uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
	})
}

// TestUploadItemRenderOriginActionsStillWork：包装层只包 origin，不替换内置
// 动作：列表与卡片的预览 / 下载 / 移除按钮仍按原回调触发，移除仍走 OnRemove
// 与 OnChange（列表仅更新一次）；包装层不重复提供动作、点击 origin 内按钮
// 不会触发包装层逻辑。
func TestUploadItemRenderOriginActionsStillWork(t *testing.T) {
	t.Run("list preview download remove callbacks", func(t *testing.T) {
		seed := ant.UploadFile{Name: "act.pdf", Path: "/tmp/act.pdf"}
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 || !tt.HasExactText("wrap:act.pdf") {
			t.Fatalf("列表包装未生效：calls=%d marker=%v", len(calls), tt.HasExactText("wrap:act.pdf"))
		}
		uploadIconsHover(t, tt, seed.Name)
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		for _, info := range []ui.AccessInfo{previewInfo, downloadInfo, removeInfo} {
			if info.Bounds.W < 19.4 || info.Bounds.W > 20.6 || info.Bounds.H < 19.4 || info.Bounds.H > 20.6 {
				t.Errorf("包装后操作按钮命中区=%+v，want 20×20", info.Bounds)
			}
			if info.Disabled || !info.Focusable {
				t.Errorf("包装后操作按钮应可用可聚焦：%+v", info)
			}
		}
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
			t.Errorf("包装后预览/下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v calls=%d",
				previews, downloads, removes, changes, files.Peek(), len(calls))
		}
		uploadIconsClickButton(t, tt, removeInfo)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || len(calls) != 1 {
			t.Errorf("包装后移除异常：removes=%d changes=%d files=%v calls=%d", removes, changes, files.Peek(), len(calls))
		}
	})

	t.Run("card preview download remove callbacks", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(540, 340, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 || !tt.HasExactText("wrap:cover.png") {
			t.Fatalf("卡片包装未生效：calls=%d marker=%v", len(calls), tt.HasExactText("wrap:cover.png"))
		}
		uploadIconsHover(t, tt, seed.Name)
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
			t.Errorf("卡片包装后预览/下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v calls=%d",
				previews, downloads, removes, changes, files.Peek(), len(calls))
		}
		uploadIconsClickButton(t, tt, removeInfo)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || len(calls) != 1 {
			t.Errorf("卡片包装后移除异常：removes=%d changes=%d files=%v calls=%d", removes, changes, files.Peek(), len(calls))
		}
	})
}

// TestUploadItemRenderWrapperExtraButtonInteractive：包装容器里 origin 之外
// 的标记 / 自定义按钮仍可点击、可聚焦、Enter/Space 激活；它们不触发 origin
// 内动作或文件变化；焦点继续 Tab 进入 origin 的预览/下载/移除（列表）或卡片
// 本体；origin 内原动作仍通。
func TestUploadItemRenderWrapperExtraButtonInteractive(t *testing.T) {
	t.Run("list wrapper extra button click keyboard and Tab into origin", func(t *testing.T) {
		seed := ant.UploadFile{Name: "act.pdf", Path: "/tmp/act.pdf"}
		calls := []uploadItemRenderCall{}
		extraClicks, previews, downloads, removes, changes := 0, 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 340, files,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), files...)})
				w := ui.Column().Style(s.Width(s.Fill), s.Gap(4))
				w.Children(func() {
					ui.Text("wrap:" + file.Name)
					btn := ui.ButtonBase().Style(s.Width(140), s.Height(24)).Label("wrapbtn:" + file.Name)
					btn.OnClick(func() { extraClicks++ })
					btn.Children(func() { ui.Text("wrapbtn:" + file.Name) })
				})
				return w
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		wrapperInfo := uploadIconsButton(t, tt, "wrapbtn:act.pdf")
		uploadIconsClickButton(t, tt, wrapperInfo)
		if extraClicks != 1 || previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("点击包装层按钮应只触发自身：extra=%d previews=%d downloads=%d removes=%d changes=%d files=%v",
				extraClicks, previews, downloads, removes, changes, files.Peek())
		}
		if err := tt.Focus("wrapbtn:act.pdf"); err != nil {
			t.Fatalf("聚焦包装层按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused("wrapbtn:act.pdf") {
			t.Fatal("包装层按钮未获得焦点")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if extraClicks != 3 || previews != 0 || files.Peek()[0] != seed {
			t.Errorf("包装层按钮 Enter/Space 应各触发一次：extra=%d previews=%d files=%v", extraClicks, previews, files.Peek())
		}
		// Tab 从包装层按钮进入 origin 的第一个操作按钮（预览），Enter 仍预览。
		tt.Key(0, ui.KeyTab)
		uploadActionsSettle(tt)
		if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
			t.Errorf("Tab 应从包装层按钮进入 origin 预览按钮，focused=%v", uploadIconsFocusedNames(tt))
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if previews != 1 || extraClicks != 3 || removes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
			t.Errorf("包装层按钮 Tab 进入的 origin 预览应生效：previews=%d extra=%d removes=%d files=%v calls=%d",
				previews, extraClicks, removes, files.Peek(), len(calls))
		}
	})

	t.Run("card wrapper extra button click and origin body click", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
		calls := []uploadItemRenderCall{}
		extraClicks, previews, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(560, 380, files, ant.UploadPictureCard(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), files...)})
				w := ui.Column().Style(s.Gap(4))
				w.Children(func() {
					ui.Text("wrap:" + file.Name)
					btn := ui.ButtonBase().Style(s.Width(120), s.Height(24)).Label("wrapcardbtn:" + file.Name)
					btn.OnClick(func() { extraClicks++ })
					btn.Children(func() { ui.Text("wrapcardbtn:" + file.Name) })
				})
				return w
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, "wrapcardbtn:cover.png"))
		if extraClicks != 1 || previews != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("卡片包装层按钮点击应只触发自身：extra=%d previews=%d removes=%d changes=%d files=%v",
				extraClicks, previews, removes, changes, files.Peek())
		}
		card := uploadIconsButton(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, card)
		if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
			t.Errorf("卡片包装层外 origin 本体点击应仍预览：previews=%d removes=%d changes=%d files=%v calls=%d",
				previews, removes, changes, files.Peek(), len(calls))
		}
	})
}

// TestUploadItemRenderFocusTabOrderList：包装层（仅标记，无新增焦点元素）不
// 改变列表原有 Tab 顺序与键盘行为：预览 → 下载 → 移除，Enter 预览、Space
// 下载、Enter 移除；焦点环/悬停显形仍由 origin 内部驱动。
func TestUploadItemRenderFocusTabOrderList(t *testing.T) {
	seed := ant.UploadFile{Name: "tab.pdf", Path: "/tmp/tab.pdf"}
	calls := []uploadItemRenderCall{}
	previews, downloads, removes, changes := 0, 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(620, 320, files,
		ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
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
			t.Errorf("包装后按钮 %q 命中区=%+v，want 20×20", label, info.Bounds)
		}
	}
	if err := tt.Focus(labels[0]); err != nil {
		t.Fatalf("聚焦预览按钮失败: %v", err)
	}
	uploadActionsSettle(tt)
	if !tt.Focused(labels[0]) {
		t.Fatal("包装后预览按钮未获得焦点")
	}
	if got := uploadMinRGBSum(tt.Image(), uploadIconsButton(t, tt, labels[0]).Bounds); got >= 700 {
		t.Errorf("聚焦预览按钮后未显现：minSum=%d", got)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("Enter 应只预览：previews=%d downloads=%d removes=%d changes=%d files=%v",
			previews, downloads, removes, changes, files.Peek())
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[1]) {
		t.Errorf("Tab 应从预览到下载，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if downloads != 1 || previews != 1 || removes != 0 || len(files.Peek()) != 1 {
		t.Errorf("Space 应只下载：previews=%d downloads=%d removes=%d files=%v", previews, downloads, removes, files.Peek())
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(labels[2]) {
		t.Errorf("Tab 应从下载到移除，focused=%v", uploadIconsFocusedNames(tt))
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if removes != 1 || changes != 1 || len(files.Peek()) != 0 || previews != 1 || downloads != 1 || len(calls) != 1 {
		t.Errorf("Enter 应只移除：previews=%d downloads=%d removes=%d changes=%d files=%v calls=%d",
			previews, downloads, removes, changes, files.Peek(), len(calls))
	}
}

// TestUploadItemRenderFocusTabOrderCard：包装图片卡片后 Tab 顺序与 Round 10
// 聚焦行为仍保持：卡片本体 → 预览 → 下载 → 移除 → 「+」上传格；卡片本体聚焦
// 仍让底部操作行显现；Enter 仍预览；包装标记不进入焦点。
func TestUploadItemRenderFocusTabOrderCard(t *testing.T) {
	seed := ant.UploadFile{Name: "card.png", Path: "/tmp/card.png"}
	dl := ant.DefaultLocale()
	calls := []uploadItemRenderCall{}
	previews, downloads, removes, changes := 0, 0, 0, 0
	files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
	tt := uploadActionsTester(560, 380, files, ant.UploadPictureCard(),
		ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
		ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
		ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
		ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
		ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
	defer tt.Close()
	if len(calls) != 1 {
		t.Fatalf("卡片 itemRender 调用次数=%d，want 1", len(calls))
	}
	previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
	if hidden := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); hidden < 740 {
		t.Errorf("卡片操作行初始应透明：minSum=%d", hidden)
	}
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(seed.Name) {
		t.Fatalf("首次 Tab 应聚焦包装卡片本体，focused=%v", uploadIconsFocusedNames(tt))
	}
	if got := uploadMinRGBSum(tt.Image(), previewInfo.Bounds); got >= 700 {
		t.Errorf("包装卡片本体聚焦后操作行未显现：minSum=%d", got)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
		t.Errorf("卡片本体 Enter 应预览：previews=%d removes=%d changes=%d files=%v", previews, removes, changes, files.Peek())
	}
	if err := tt.Focus(seed.Name); err != nil {
		t.Fatalf("重新聚焦卡片本体失败: %v", err)
	}
	uploadActionsSettle(tt)
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(uploadGuardPreviewLabel(seed.Name)) {
		t.Errorf("Tab 应从卡片本体到预览，focused=%v", uploadIconsFocusedNames(tt))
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
	tt.Key(0, ui.KeyTab)
	uploadActionsSettle(tt)
	if !tt.Focused(dl.UploadClick) {
		t.Errorf("Tab 应从移除到上传格 %q，focused=%v", dl.UploadClick, uploadIconsFocusedNames(tt))
	}
	uploadIconsHover(t, tt, seed.Name)
	uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name)))
	if downloads != 1 || previews != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 {
		t.Errorf("包装卡片下载异常：previews=%d downloads=%d removes=%d changes=%d files=%v calls=%d",
			previews, downloads, removes, changes, files.Peek(), len(calls))
	}
}

// TestUploadItemRenderHiddenListSkipsCalls：UploadShowUploadList(false) 时不
// 构建文件行/卡片文件格，itemRender 不调用也不为包装做额外工作；画面与不传
// itemRender 的旧隐藏态逐像素一致；文件保留、仍可添加入信号但不渲染。
func TestUploadItemRenderHiddenListSkipsCalls(t *testing.T) {
	t.Run("hidden text list", func(t *testing.T) {
		dl := ant.DefaultLocale()
		seed := ant.UploadFile{Name: "hidden.pdf", Path: "/tmp/hidden.pdf"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 300, baseFiles, ant.UploadShowUploadList(false))
		defer base.Close()
		calls, changes, picks := 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadShowUploadList(false),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls++
				return uploadItemRenderListWrapper("should-not-show")
			}),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadOpenDialog(func() []string { picks++; return []string{"/tmp/new.pdf"} }))
		defer tt.Close()
		if calls != 0 {
			t.Errorf("隐藏列表时 itemRender 不应调用：calls=%d", calls)
		}
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏列表+itemRender 与旧隐藏画面相差 %d 像素，want 0", d)
		}
		if tt.HasExactText("should-not-show") || tt.HasExactText(seed.Name) {
			t.Error("隐藏列表不应渲染包装标记或文件行")
		}
		if len(files.Peek()) != 1 {
			t.Errorf("隐藏列表后文件应保留：%v", files.Peek())
		}
		uploadIconsHover(t, tt, dl.UploadHint)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, dl.UploadHint))
		if picks != 1 || changes != 1 || len(files.Peek()) != 2 || calls != 0 {
			t.Errorf("隐藏列表添加后 itemRender 仍不应调用：picks=%d changes=%d files=%v calls=%d", picks, changes, files.Peek(), calls)
		}
	})

	t.Run("hidden picture card", func(t *testing.T) {
		seed := ant.UploadFile{Name: "hidden.png", Path: "/tmp/hidden.png"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(460, 300, baseFiles, ant.UploadPictureCard(), ant.UploadShowUploadList(false))
		defer base.Close()
		calls := 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(460, 300, files, ant.UploadPictureCard(), ant.UploadShowUploadList(false),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls++
				return uploadItemRenderCardWrapper("should-not-show")
			}))
		defer tt.Close()
		if calls != 0 {
			t.Errorf("隐藏图片卡片列表时 itemRender 不应调用：calls=%d", calls)
		}
		if d := uiuxDiff(base.Image(), tt.Image()); d != 0 {
			t.Errorf("隐藏图片卡片+itemRender 与旧隐藏画面相差 %d 像素，want 0", d)
		}
		uploadIconsButton(t, tt, ant.DefaultLocale().UploadClick)
		if tt.HasExactText("should-not-show") || len(files.Peek()) != 1 {
			t.Error("隐藏图片卡片列表不应渲染包装或丢失文件")
		}
	})
}

// TestUploadItemRenderDisabledKeepsOldRules：UploadDisabled 时行/卡片仍显示
// 并被包装（fn 正常一次），但 origin 保持旧禁用规则：无操作按钮、卡片本体
// Disabled 不可聚焦、点击不回调/不删文件；fn 返回零值时禁用整图与旧禁用画面
// 逐像素一致。
func TestUploadItemRenderDisabledKeepsOldRules(t *testing.T) {
	seed := ant.UploadFile{Name: "dis.pdf", Path: "/tmp/dis.pdf"}

	t.Run("disabled list wraps but keeps disabled origin", func(t *testing.T) {
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		base := uploadActionsTester(620, 280, baseFiles, ant.UploadDisabled())
		defer base.Close()
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		zeroTT := uploadActionsTester(620, 280, zeroFiles, ant.UploadDisabled(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
		if zeroCalls != 1 {
			t.Fatalf("禁用列表零值回落 fn 调用次数=%d，want 1", zeroCalls)
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("禁用列表零值回落与旧禁用画面相差 %d 像素，want 0", d)
		}
		zeroTT.Close()
		calls := 0
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 280, files, ant.UploadDisabled(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls++
				return uploadItemRenderListWrapper("wrap:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if calls != 1 || !tt.HasExactText("wrap:"+seed.Name) {
			t.Errorf("禁用列表行仍应包装一次：calls=%d marker=%v", calls, tt.HasExactText("wrap:"+seed.Name))
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(seed.Name), uploadGuardDownloadLabel(seed.Name), uploadGuardRemoveLabel(seed.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		if rect, ok := tt.Find(seed.Name); ok {
			tt.ClickAt(rect.Center())
			tt.Frame()
		}
		if previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用列表包装后点击不应回调/移除：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})

	t.Run("disabled card wraps but keeps disabled origin", func(t *testing.T) {
		pic := ant.UploadFile{Name: "dis.png", Path: "/tmp/dis.png"}
		baseFiles := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
		base := uploadActionsTester(500, 300, baseFiles, ant.UploadPictureCard(), ant.UploadDisabled())
		defer base.Close()
		zeroCalls := 0
		zeroFiles := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
		zeroTT := uploadActionsTester(500, 300, zeroFiles, ant.UploadPictureCard(), ant.UploadDisabled(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				zeroCalls++
				return ui.Element{}
			}))
		if zeroCalls != 1 {
			t.Fatalf("禁用卡片零值回落 fn 调用次数=%d，want 1", zeroCalls)
		}
		if d := uiuxDiff(base.Image(), zeroTT.Image()); d != 0 {
			t.Errorf("禁用卡片零值回落与旧禁用画面相差 %d 像素，want 0", d)
		}
		zeroTT.Close()
		calls := 0
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{pic}, slices.Equal)
		tt := uploadActionsTester(500, 300, files, ant.UploadPictureCard(), ant.UploadDisabled(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, files []ant.UploadFile) ui.Element {
				calls++
				return uploadItemRenderCardWrapper("wrap:" + file.Name)
			}),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if calls != 1 || !tt.HasExactText("wrap:"+pic.Name) {
			t.Errorf("禁用卡片仍应包装一次：calls=%d marker=%v", calls, tt.HasExactText("wrap:"+pic.Name))
		}
		card := uploadIconsButton(t, tt, pic.Name)
		if !card.Disabled || card.Focusable {
			t.Errorf("禁用卡片本体应 Disabled 且不可聚焦：%+v", card)
		}
		for _, label := range []string{
			uploadGuardPreviewLabel(pic.Name), uploadGuardDownloadLabel(pic.Name), uploadGuardRemoveLabel(pic.Name),
		} {
			uploadIconsNoButton(t, tt, label)
		}
		uploadIconsClickButton(t, tt, card)
		if previews != 0 || downloads != 0 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用卡片包装后点击不应回调/移除：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})
}

// TestUploadItemRenderOldOptionPriorityAndInvalid：包装不改变既有 ShowRemoveIcon /
// ShowPreviewIcon / ShowDownloadIcon、自定义图标（含非法 SVG 回退）的优先级：
// 隐藏移除时无移除按钮、预览/下载仍通；显式 true + 非法 RemoveIcon 回退后
// 移除仍通；隐藏预览/下载时保留旧单移除按钮且回调不触发。
func TestUploadItemRenderOldOptionPriorityAndInvalid(t *testing.T) {
	seed := ant.UploadFile{Name: "opt.pdf", Path: "/tmp/opt.pdf"}

	t.Run("hide remove keeps preview download with wrapper", func(t *testing.T) {
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 320, files,
			ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
			ant.UploadShowRemoveIcon(false),
			ant.UploadRemoveIcon("not svg"),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("itemRender 调用次数=%d，want 1", len(calls))
		}
		uploadIconsNoButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsHover(t, tt, seed.Name)
		previewInfo := uploadIconsButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		downloadInfo := uploadIconsButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsClickButton(t, tt, previewInfo)
		uploadIconsClickButton(t, tt, downloadInfo)
		if previews != 1 || downloads != 1 || removes != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("隐藏移除+包装后预览/下载应通：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})

	t.Run("show remove true and invalid remove icon fallback still removes", func(t *testing.T) {
		calls := []uploadItemRenderCall{}
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
			ant.UploadShowRemoveIcon(true),
			ant.UploadRemoveIcon("not svg"),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("itemRender 调用次数=%d，want 1", len(calls))
		}
		uploadIconsHover(t, tt, seed.Name)
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		uploadIconsClickButton(t, tt, removeInfo)
		if removes != 1 || changes != 1 || len(files.Peek()) != 0 || len(calls) != 1 {
			t.Errorf("显式 true+非法图标回退后移除应生效：removes=%d changes=%d files=%v calls=%d", removes, changes, files.Peek(), len(calls))
		}
	})

	t.Run("hide preview download keeps old single remove and callbacks off", func(t *testing.T) {
		calls := []uploadItemRenderCall{}
		previews, downloads, removes, changes := 0, 0, 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
			ant.UploadOnPreview(func(ant.UploadFile) { previews++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { downloads++ }),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false),
			ant.UploadPreviewIcon("bad svg"), ant.UploadDownloadIcon("bad svg"))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("itemRender 调用次数=%d，want 1", len(calls))
		}
		uploadIconsNoButton(t, tt, uploadGuardPreviewLabel(seed.Name))
		uploadIconsNoButton(t, tt, uploadGuardDownloadLabel(seed.Name))
		uploadIconsHover(t, tt, seed.Name)
		removeInfo := uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name))
		if removeInfo.Bounds.W < 19.4 || removeInfo.Bounds.W > 20.6 {
			t.Errorf("旧单移除按钮 bounds=%+v，want 20×20", removeInfo.Bounds)
		}
		uploadIconsClickButton(t, tt, removeInfo)
		if previews != 0 || downloads != 0 || removes != 1 || changes != 1 || len(files.Peek()) != 0 {
			t.Errorf("隐藏预览/下载后应只允许旧移除：previews=%d downloads=%d removes=%d changes=%d files=%v",
				previews, downloads, removes, changes, files.Peek())
		}
	})
}

// TestUploadItemRenderDeleteThenNextCallSeesUpdatedFiles：删除已有行/卡片不
// 重新调用 itemRender（其余行保留）；随后新增文件只对新行调用一次并收到不含
// 已删项的最新 files 顺序快照（列表与卡片都测）。
func TestUploadItemRenderDeleteThenNextCallSeesUpdatedFiles(t *testing.T) {
	t.Run("list delete then add", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "a.pdf", Path: "/tmp/a.pdf"},
			{Name: "b.pdf", Path: "/tmp/b.pdf"},
		}
		var calls []uploadItemRenderCall
		perFile := map[string]int{}
		files := ui.NewSignalFunc(seed, slices.Equal)
		removes, changes := 0, 0
		tt := uploadActionsTester(620, 340, files,
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
				perFile[file.Name]++
				calls = append(calls, uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), fs...)})
				return uploadItemRenderListWrapper("wrap:" + file.Name)
			}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 2 || perFile["a.pdf"] != 1 || perFile["b.pdf"] != 1 {
			t.Fatalf("初始 itemRender 调用不符：calls=%d perFile=%v", len(calls), perFile)
		}
		uploadIconsHover(t, tt, "a.pdf")
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel("a.pdf")))
		uploadActionsSettle(tt)
		if removes != 1 || changes != 1 || len(files.Peek()) != 1 || files.Peek()[0].Name != "b.pdf" {
			t.Fatalf("删除 a.pdf 异常：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		if len(calls) != 2 || perFile["b.pdf"] != 1 {
			t.Errorf("删除不应重新调用其余行 itemRender：calls=%d perFile=%v", len(calls), perFile)
		}
		next := []ant.UploadFile{
			{Name: "b.pdf", Path: "/tmp/b.pdf"},
			{Name: "c.pdf", Path: "/tmp/c.pdf"},
		}
		files.Set(next)
		uploadActionsSettle(tt)
		if len(calls) != 3 || perFile["b.pdf"] != 1 || perFile["c.pdf"] != 1 {
			t.Errorf("新增 c.pdf 应只对新行调用 itemRender：calls=%d perFile=%v", len(calls), perFile)
		}
		last := calls[len(calls)-1]
		if last.file.Name != "c.pdf" || !slices.Equal(last.files, next) {
			t.Errorf("新行收到的 file/files=%+v %v，want c.pdf %v", last.file, uploadItemRenderNames(last.files), uploadItemRenderNames(next))
		}
		if !tt.HasExactText("wrap:c.pdf") || !tt.HasExactText("wrap:b.pdf") {
			t.Error("删除后新增行及保留行包装标记异常")
		}
	})

	t.Run("card delete then add", func(t *testing.T) {
		seed := []ant.UploadFile{
			{Name: "a.png", Path: "/tmp/a.png"},
			{Name: "b.png", Path: "/tmp/b.png"},
		}
		perFile := map[string]int{}
		var lastCall uploadItemRenderCall
		removes, changes := 0, 0
		files := ui.NewSignalFunc(seed, slices.Equal)
		tt := uploadActionsTester(560, 360, files, ant.UploadPictureCard(),
			ant.UploadItemRender(func(origin ui.Element, file ant.UploadFile, fs []ant.UploadFile) ui.Element {
				perFile[file.Name]++
				lastCall = uploadItemRenderCall{origin: origin, file: file, files: append([]ant.UploadFile(nil), fs...)}
				return uploadItemRenderCardWrapper("wrap:" + file.Name)
			}),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return true }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if perFile["a.png"] != 1 || perFile["b.png"] != 1 {
			t.Fatalf("初始卡片 itemRender 调用不符：%v", perFile)
		}
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel("a.png")))
		uploadActionsSettle(tt)
		if removes != 1 || changes != 1 || len(files.Peek()) != 1 || files.Peek()[0].Name != "b.png" {
			t.Fatalf("删除旧卡片 a.png 异常：removes=%d changes=%d files=%v", removes, changes, files.Peek())
		}
		if perFile["b.png"] != 1 {
			t.Errorf("删除卡片不应重复调用其余卡片 itemRender：%v", perFile)
		}
		next := []ant.UploadFile{
			{Name: "b.png", Path: "/tmp/b.png"},
			{Name: "c.png", Path: "/tmp/c.png"},
		}
		files.Set(next)
		uploadActionsSettle(tt)
		if perFile["b.png"] != 1 || perFile["c.png"] != 1 {
			t.Errorf("新增 c.png 应只调用新卡片：%v", perFile)
		}
		if lastCall.file.Name != "c.png" || !slices.Equal(lastCall.files, next) {
			t.Errorf("新卡片收到 file/files=%+v %v，want c.png %v", lastCall.file, uploadItemRenderNames(lastCall.files), uploadItemRenderNames(next))
		}
		if !tt.HasExactText("wrap:c.png") || !tt.HasExactText("wrap:b.png") {
			t.Error("删除后新增卡片及保留卡片包装标记异常")
		}
	})
}

// TestUploadItemRenderOnRemoveCancelRetry：包装后旧 OnRemove 取消/重试语义
// 不变——false 时保留文件、不触发 OnChange、不重调 itemRender、包装标记仍
// 在；允许后点击原移除按钮移除一次并触发一次 OnChange（列表/卡片）。
func TestUploadItemRenderOnRemoveCancelRetry(t *testing.T) {
	t.Run("list cancel and retry", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cancel.pdf", Path: "/tmp/cancel.pdf"}
		calls := []uploadItemRenderCall{}
		allow := false
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(620, 300, files,
			ant.UploadItemRender(uploadItemRenderRecorder(&calls)),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return allow }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if len(calls) != 1 {
			t.Fatalf("初始 itemRender 调用次数=%d，want 1", len(calls))
		}
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 1 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 || !tt.HasExactText("wrap:"+seed.Name) {
			t.Errorf("OnRemove false 应取消且保留包装：removes=%d changes=%d files=%v calls=%d marker=%v",
				removes, changes, files.Peek(), len(calls), tt.HasExactText("wrap:"+seed.Name))
		}
		allow = true
		uploadIconsHover(t, tt, seed.Name)
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 2 || changes != 1 || len(files.Peek()) != 0 || len(calls) != 1 {
			t.Errorf("允许后应移除一次且不重调 itemRender：removes=%d changes=%d files=%v calls=%d", removes, changes, files.Peek(), len(calls))
		}
	})

	t.Run("card cancel and retry", func(t *testing.T) {
		seed := ant.UploadFile{Name: "cancel.png", Path: "/tmp/cancel.png"}
		calls := []uploadItemRenderCall{}
		allow := false
		removes, changes := 0, 0
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		tt := uploadActionsTester(500, 300, files, ant.UploadPictureCard(),
			ant.UploadItemRender(uploadItemRenderCardRecorder(&calls)),
			ant.UploadOnRemove(func(ant.UploadFile) bool { removes++; return allow }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 1 || changes != 0 || len(files.Peek()) != 1 || len(calls) != 1 || !tt.HasExactText("wrap:"+seed.Name) {
			t.Errorf("卡片 OnRemove false 应取消：removes=%d changes=%d files=%v calls=%d marker=%v",
				removes, changes, files.Peek(), len(calls), tt.HasExactText("wrap:"+seed.Name))
		}
		allow = true
		uploadIconsClickButton(t, tt, uploadIconsButton(t, tt, uploadGuardRemoveLabel(seed.Name)))
		if removes != 2 || changes != 1 || len(files.Peek()) != 0 || len(calls) != 1 {
			t.Errorf("卡片允许后应移除一次且不重调 itemRender：removes=%d changes=%d files=%v calls=%d", removes, changes, files.Peek(), len(calls))
		}
	})
}

package ant_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

// uploadActionsTester 构建一个带 24 DIP 内边距的 Upload 画布，并推进到初始
// 动画停稳（列表 / 卡片的 300ms 入场不参与几何与像素断言）。
func uploadActionsTester(w, h float32, files *ui.Signal[[]ant.UploadFile], opts ...ant.UploadOption) *ui.Tester {
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			ant.Upload(files, opts...)
		})
	}, w, h)
	tt.SetLocale("zh-Hans")
	uploadActionsSettle(tt)
	return tt
}

// uploadActionsSettle 反复推进帧直到没有待播动画（最长 80 帧）。
func uploadActionsSettle(tt *ui.Tester) {
	for i := 0; i < 80; i++ {
		tt.Frame()
		if !tt.FrameRequested() {
			return
		}
		tt.Advance(16 * time.Millisecond)
	}
}

// TestUIUXUploadListPreviewDownloadActions：列表行新增预览 / 下载操作。
// 默认不传回调时整图与显式关闭 + nil 回调完全一致且不出现预览 / 下载按钮
// （旧基线零变化）；传回调后按「预览眼睛 → 下载 → 移除」顺序显示，键盘可达、
// 悬停 / 聚焦显形，点击与 Enter / Space 只触发对应回调一次，不触发删除 /
// UploadOnChange；移除仍只删一次。
func TestUIUXUploadListPreviewDownloadActions(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "report-final.pdf", Path: "/tmp/report-final.pdf", Percent: 37}
	previewLabel := fmt.Sprintf(dl.UploadPreviewFormat, seed.Name)
	downloadLabel := fmt.Sprintf(dl.UploadDownloadFormat, seed.Name)
	removeLabel := fmt.Sprintf(dl.UploadRemoveFormat, seed.Name)

	t.Run("default and explicit-off stay old", func(t *testing.T) {
		filesA := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttA := uploadActionsTester(620, 300, filesA)
		defer ttA.Close()
		filesB := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		ttB := uploadActionsTester(620, 300, filesB,
			ant.UploadOnPreview(nil), ant.UploadOnDownload(nil),
			ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false))
		defer ttB.Close()
		if d := uiuxDiff(ttA.Image(), ttB.Image()); d != 0 {
			t.Errorf("默认 Upload 与显式关闭/nil 回调的画面相差 %d 像素，want 0", d)
		}
		for _, label := range []string{previewLabel, downloadLabel} {
			if _, ok := ttA.AccessByRole(ui.RoleButton, label); ok {
				t.Errorf("无回调默认不应显示操作按钮 %q", label)
			}
		}
		if _, ok := ttA.AccessByRole(ui.RoleButton, removeLabel); !ok {
			t.Fatalf("无回调默认仍应有旧移除按钮 %q", removeLabel)
		}
		if ttA.FrameRequested() {
			t.Error("默认 Upload 静止时仍请求帧")
		}
	})

	t.Run("actions order hit keyboard and callbacks", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var previews, downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(620, 300, files,
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()

		previewInfo, ok := tt.AccessByRole(ui.RoleButton, previewLabel)
		if !ok {
			t.Fatalf("找不到预览按钮 %q", previewLabel)
		}
		downloadInfo, ok := tt.AccessByRole(ui.RoleButton, downloadLabel)
		if !ok {
			t.Fatalf("找不到下载按钮 %q", downloadLabel)
		}
		removeInfo, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Fatalf("找不到移除按钮 %q", removeLabel)
		}
		for _, item := range []struct {
			label string
			info  ui.AccessInfo
		}{
			{previewLabel, previewInfo},
			{downloadLabel, downloadInfo},
			{removeLabel, removeInfo},
		} {
			if item.info.Disabled {
				t.Errorf("按钮 %q 默认不应 Disabled", item.label)
			}
			if !item.info.Focusable {
				t.Errorf("按钮 %q 应可聚焦", item.label)
			}
			if d := item.info.Bounds.W - 20; d < -0.6 || d > 0.6 {
				t.Errorf("按钮 %q 宽度 %.2f，want 20（与旧移除按钮同尺寸）", item.label, item.info.Bounds.W)
			}
			if d := item.info.Bounds.H - 20; d < -0.6 || d > 0.6 {
				t.Errorf("按钮 %q 高度 %.2f，want 20", item.label, item.info.Bounds.H)
			}
		}
		// 顺序：预览眼睛 → 下载 → 移除（自左向右），互不重叠且在行内不溢出。
		pb, db, rb := previewInfo.Bounds, downloadInfo.Bounds, removeInfo.Bounds
		if !(pb.X < db.X && db.X < rb.X) {
			t.Errorf("操作顺序/位置不符：preview=%+v download=%+v remove=%+v", pb, db, rb)
		}
		if pb.X+pb.W > db.X+0.01 || db.X+db.W > rb.X+0.01 {
			t.Errorf("操作按钮重叠：preview=%+v download=%+v remove=%+v", pb, db, rb)
		}
		// Column 宽 620、左内边距 24：行右缘应 <= 596。
		if pb.X < 24-0.01 || rb.X+rb.W > 596+0.6 {
			t.Errorf("操作区溢出 Upload 行：preview.X=%.2f remove.right=%.2f", pb.X, rb.X+rb.W)
		}
		nameRect, ok := tt.Find(seed.Name)
		if !ok {
			t.Fatalf("找不到文件名 %q", seed.Name)
		}
		if nameRect.X+nameRect.W > pb.X+0.6 {
			t.Errorf("文件名右缘 %.2f 与预览按钮左缘 %.2f 重叠", nameRect.X+nameRect.W, pb.X)
		}

		// 未悬停 / 未聚焦时按钮透明但仍在无障碍树里；悬停行后显现。
		hidden := uploadMinRGBSum(tt.Image(), pb)
		if hidden < 740 {
			t.Errorf("初始未悬停的预览按钮不应可见，minSum=%d", hidden)
		}
		if err := tt.Hover(seed.Name); err != nil {
			t.Fatalf("悬停文件行失败: %v", err)
		}
		uploadActionsSettle(tt)
		shown := uploadMinRGBSum(tt.Image(), pb)
		if shown >= hidden-30 {
			t.Errorf("悬停行后预览按钮未显现：hidden=%d shown=%d", hidden, shown)
		}
		tt.MoveTo(ui.Point{X: 4, Y: 290})
		uploadActionsSettle(tt)
		if got := uploadMinRGBSum(tt.Image(), pb); got != hidden {
			t.Errorf("移出行后预览按钮未回到透明：got=%d want=%d", got, hidden)
		}

		// 键盘聚焦即可见且可操作：Enter 预览、Space 下载。
		if err := tt.Focus(previewLabel); err != nil {
			t.Fatalf("聚焦预览按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(previewLabel) {
			t.Fatal("预览按钮聚焦后未获得焦点")
		}
		if got := uploadMinRGBSum(tt.Image(), pb); got >= hidden-30 {
			t.Errorf("聚焦预览按钮后未显现：got=%d hidden=%d", got, hidden)
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) {
			t.Fatalf("Enter 预览回调 previews=%+v，want 1 次且为 %+v", previews, seed)
		}
		if len(downloads) != 0 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Enter 预览不应触发下载/删除/OnChange：downloads=%d changes=%d files=%v", len(downloads), changes, files.Peek())
		}
		// Tab 从预览移到下载：新增操作按钮进入自然焦点顺序。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused(downloadLabel) {
			t.Error("Tab 从预览按钮未移到下载按钮")
		}

		if err := tt.Focus(downloadLabel); err != nil {
			t.Fatalf("聚焦下载按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(downloadLabel) {
			t.Fatal("下载按钮聚焦后未获得焦点")
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if len(downloads) != 1 || !reflect.DeepEqual(downloads[0], seed) {
			t.Fatalf("Space 下载回调 downloads=%+v，want 1 次且为 %+v", downloads, seed)
		}
		if len(previews) != 1 || changes != 0 || len(files.Peek()) != 1 {
			t.Errorf("Space 下载不应触发预览/删除/OnChange：previews=%d changes=%d files=%v", len(previews), changes, files.Peek())
		}

		// 鼠标命中：悬停行后点击按钮中心，只触发自身回调一次。
		if err := tt.Hover(seed.Name); err != nil {
			t.Fatalf("悬停文件行失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.ClickAt(downloadInfo.Bounds.Center())
		tt.Frame()
		if len(downloads) != 2 || !reflect.DeepEqual(downloads[1], seed) {
			t.Fatalf("点击下载按钮 downloads=%+v，want 第 2 次且为 %+v", downloads, seed)
		}
		tt.ClickAt(previewInfo.Bounds.Center())
		tt.Frame()
		if len(previews) != 2 || !reflect.DeepEqual(previews[1], seed) {
			t.Fatalf("点击预览按钮 previews=%+v，want 第 2 次且为 %+v", previews, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("点击预览/下载后文件被改动或触发 OnChange：files=%v changes=%d", files.Peek(), changes)
		}

		// 移除仍只删一次、只触发一次 OnChange，且不重复触发预览/下载。
		tt.ClickAt(removeInfo.Bounds.Center())
		tt.Frame()
		if len(files.Peek()) != 0 {
			t.Errorf("点击移除后 files=%v，want 空", files.Peek())
		}
		if changes != 1 {
			t.Errorf("点击移除后 OnChange=%d，want 1", changes)
		}
		if len(previews) != 2 || len(downloads) != 2 {
			t.Errorf("点击移除额外触发了预览/下载：previews=%d downloads=%d", len(previews), len(downloads))
		}
	})
}

// TestUploadActionOptionOverrides：UploadShowPreviewIcon / UploadShowDownloadIcon
// 的 bool 覆盖：默认只在对应回调非 nil 时显示；显式 false 可隐藏已设回调的
// 图标；显式 true 也必须有回调才显示（本地没有无回调的内建预览 / 下载，不
// 渲染无操作按钮）。
func TestUploadActionOptionOverrides(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := []ant.UploadFile{{Name: "a.pdf", Path: "/a.pdf"}}
	previewLabel := fmt.Sprintf(dl.UploadPreviewFormat, "a.pdf")
	downloadLabel := fmt.Sprintf(dl.UploadDownloadFormat, "a.pdf")
	noop := func(ant.UploadFile) {}
	cases := []struct {
		name       string
		opts       []ant.UploadOption
		wantPrev   bool
		wantDown   bool
		wantRemove bool
	}{
		{name: "both callbacks default on", opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop)}, wantPrev: true, wantDown: true, wantRemove: true},
		{name: "preview only", opts: []ant.UploadOption{ant.UploadOnPreview(noop)}, wantPrev: true, wantRemove: true},
		{name: "download only", opts: []ant.UploadOption{ant.UploadOnDownload(noop)}, wantDown: true, wantRemove: true},
		{name: "hide preview override", opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop), ant.UploadShowPreviewIcon(false)}, wantDown: true, wantRemove: true},
		{name: "hide download override", opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop), ant.UploadShowDownloadIcon(false)}, wantPrev: true, wantRemove: true},
		{name: "hide both override", opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop), ant.UploadShowPreviewIcon(false), ant.UploadShowDownloadIcon(false)}, wantRemove: true},
		{name: "force true without callbacks still hidden", opts: []ant.UploadOption{ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true)}, wantRemove: true},
		{name: "nil callbacks hidden even with force true", opts: []ant.UploadOption{ant.UploadOnPreview(nil), ant.UploadOnDownload(nil), ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true)}, wantRemove: true},
		{name: "explicit true with callbacks keeps shown", opts: []ant.UploadOption{ant.UploadOnPreview(noop), ant.UploadOnDownload(noop), ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true)}, wantPrev: true, wantDown: true, wantRemove: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := ui.NewSignalFunc(seed, slices.Equal)
			tt := uploadActionsTester(620, 260, files, tc.opts...)
			defer tt.Close()
			for _, c := range []struct {
				label string
				want  bool
			}{
				{previewLabel, tc.wantPrev},
				{downloadLabel, tc.wantDown},
				{fmt.Sprintf(dl.UploadRemoveFormat, "a.pdf"), tc.wantRemove},
			} {
				if _, ok := tt.AccessByRole(ui.RoleButton, c.label); ok != c.want {
					t.Errorf("%s: role button %q 存在=%v，want %v", tc.name, c.label, ok, c.want)
				}
			}
		})
	}
}

// TestUploadActionStatusesAndDisabled：列表操作按钮随文件状态显隐——下载仅
// UploadDone（对齐 antd downloadIcon 仅 done），预览在 Done / Error 显示、
// 上传中不显示；状态恢复为 Done 后出现；UploadDisabled 时不渲染任何操作按钮、
// 不回调、不改文件。
func TestUploadActionStatusesAndDisabled(t *testing.T) {
	dl := ant.DefaultLocale()
	done := ant.UploadFile{Name: "done.pdf", Path: "/tmp/done.pdf"}
	uploading := ant.UploadFile{Name: "up.pdf", Path: "/tmp/up.pdf", Status: ant.UploadUploading, Percent: 40}
	bad := ant.UploadFile{Name: "bad.pdf", Path: "/tmp/bad.pdf", Status: ant.UploadError, Error: "网络中断"}
	label := func(format string, name string) string { return fmt.Sprintf(format, name) }
	hasButton := func(tt *ui.Tester, label string) bool {
		_, ok := tt.AccessByRole(ui.RoleButton, label)
		return ok
	}

	t.Run("list status gating", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{done, uploading, bad}, slices.Equal)
		var previews, downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(620, 420, files,
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }),
		)
		defer tt.Close()

		// Done：预览 + 下载 + 移除。
		for _, want := range []string{
			label(dl.UploadPreviewFormat, done.Name),
			label(dl.UploadDownloadFormat, done.Name),
			label(dl.UploadRemoveFormat, done.Name),
		} {
			if !hasButton(tt, want) {
				t.Errorf("Done 行缺少操作按钮 %q", want)
			}
		}
		// Uploading：无预览 / 下载，仍保留旧移除按钮。
		for _, not := range []string{
			label(dl.UploadPreviewFormat, uploading.Name),
			label(dl.UploadDownloadFormat, uploading.Name),
		} {
			if hasButton(tt, not) {
				t.Errorf("Uploading 行不应显示 %q", not)
			}
		}
		if !hasButton(tt, label(dl.UploadRemoveFormat, uploading.Name)) {
			t.Error("Uploading 行仍应保留移除按钮")
		}
		// Error：可预览、不能下载，移除常显。
		badPreview := label(dl.UploadPreviewFormat, bad.Name)
		if !hasButton(tt, badPreview) {
			t.Errorf("Error 行应显示预览按钮 %q", badPreview)
		}
		if hasButton(tt, label(dl.UploadDownloadFormat, bad.Name)) {
			t.Error("Error 行不应显示下载按钮")
		}
		if !hasButton(tt, label(dl.UploadRemoveFormat, bad.Name)) {
			t.Error("Error 行应保留移除按钮")
		}

		// 错误态预览能拿到准确文件且不改列表 / 不触发 OnChange。
		badPreviewInfo, _ := tt.AccessByRole(ui.RoleButton, badPreview)
		if err := tt.Hover(bad.Name); err != nil {
			t.Fatalf("悬停 Error 行失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.ClickAt(badPreviewInfo.Bounds.Center())
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], bad) {
			t.Fatalf("Error 预览回调 previews=%+v，want 1 次且为 %+v", previews, bad)
		}
		if len(files.Peek()) != 3 || changes != 0 || len(downloads) != 0 {
			t.Errorf("Error 预览不应改列表/触发下载/OnChange：files=%v changes=%d downloads=%d", files.Peek(), changes, len(downloads))
		}

		// Done 行下载同样拿准确文件。
		if err := tt.Hover(done.Name); err != nil {
			t.Fatalf("悬停 Done 行失败: %v", err)
		}
		uploadActionsSettle(tt)
		doneDownload, _ := tt.AccessByRole(ui.RoleButton, label(dl.UploadDownloadFormat, done.Name))
		tt.ClickAt(doneDownload.Bounds.Center())
		tt.Frame()
		if len(downloads) != 1 || !reflect.DeepEqual(downloads[0], done) {
			t.Fatalf("Done 下载回调 downloads=%+v，want 1 次且为 %+v", downloads, done)
		}
		if len(files.Peek()) != 3 || changes != 0 || len(previews) != 1 {
			t.Errorf("Done 下载不应改列表/触发预览/OnChange：files=%v changes=%d previews=%d", files.Peek(), changes, len(previews))
		}

		// 上传中 -> Done：新操作按钮出现，并传递更新后的确切文件。
		upDone := uploading
		upDone.Status = ant.UploadDone
		upDone.Percent = 100
		files.Set([]ant.UploadFile{done, upDone, bad})
		uploadActionsSettle(tt)
		if !hasButton(tt, label(dl.UploadPreviewFormat, upDone.Name)) ||
			!hasButton(tt, label(dl.UploadDownloadFormat, upDone.Name)) {
			t.Error("上传中 -> Done 后应出现预览与下载按钮")
		}
		if err := tt.Hover(upDone.Name); err != nil {
			t.Fatalf("悬停状态更新后的行失败: %v", err)
		}
		uploadActionsSettle(tt)
		upDownload, _ := tt.AccessByRole(ui.RoleButton, label(dl.UploadDownloadFormat, upDone.Name))
		tt.ClickAt(upDownload.Bounds.Center())
		tt.Frame()
		if len(downloads) != 2 || !reflect.DeepEqual(downloads[1], upDone) {
			t.Fatalf("状态更新后下载 downloads=%+v，want 第 2 次且为 %+v", downloads, upDone)
		}
		if len(files.Peek()) != 3 || changes != 0 {
			t.Errorf("状态更新后下载不应改列表/触发 OnChange：files=%v changes=%d", files.Peek(), changes)
		}
	})

	t.Run("disabled list", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{done}, slices.Equal)
		calls := 0
		tt := uploadActionsTester(620, 300, files,
			ant.UploadDisabled(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { calls++ }),
			ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true),
		)
		defer tt.Close()
		for _, gone := range []string{
			label(dl.UploadPreviewFormat, done.Name),
			label(dl.UploadDownloadFormat, done.Name),
			label(dl.UploadRemoveFormat, done.Name),
		} {
			if hasButton(tt, gone) {
				t.Errorf("UploadDisabled 不应渲染操作按钮 %q", gone)
			}
		}
		nameRect, ok := tt.Find(done.Name)
		if !ok {
			t.Fatal("禁用时文件名仍应显示")
		}
		tt.ClickAt(nameRect.Center())
		tt.Frame()
		if calls != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用时点击文件名不应回调或删文件：calls=%d files=%v", calls, files.Peek())
		}
	})
}

// TestUIUXUploadPictureCardActions：图片卡片新增预览 / 下载操作。无回调时
// 旧卡片（悬停「点击移除」、点卡片移除、点击出/入场动效）零变化；传预览
// 回调后卡片本体点击预览，悬停 / 聚焦时底部操作行显示预览、（Done 时的）
// 下载与移除图标，不遮挡文件名 / 错误文案且都在 104×104 卡片内；只传下载
// 回调时卡片本体仍移除（没有预览入口）；上传中不显示操作按钮；禁用时不
// 回调、不渲染操作按钮。
func TestUIUXUploadPictureCardActions(t *testing.T) {
	dl := ant.DefaultLocale()
	seed := ant.UploadFile{Name: "cover.png", Path: "/tmp/cover.png"}
	previewLabel := fmt.Sprintf(dl.UploadPreviewFormat, seed.Name)
	downloadLabel := fmt.Sprintf(dl.UploadDownloadFormat, seed.Name)
	removeLabel := fmt.Sprintf(dl.UploadRemoveFormat, seed.Name)
	hasButton := func(tt *ui.Tester, label string) bool {
		_, ok := tt.AccessByRole(ui.RoleButton, label)
		return ok
	}
	inside := func(inner, outer ui.Rect) bool {
		return inner.X >= outer.X-0.6 && inner.Y >= outer.Y-0.6 &&
			inner.X+inner.W <= outer.X+outer.W+0.6 &&
			inner.Y+inner.H <= outer.Y+outer.H+0.6
	}

	t.Run("old default card unchanged", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(), ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if hasButton(tt, previewLabel) || hasButton(tt, downloadLabel) {
			t.Error("无回调图片卡片不应显示预览/下载按钮")
		}
		cell, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Fatalf("旧图片卡片应以 %q 暴露卡片本体", removeLabel)
		}
		if cell.Bounds.W != 104 || cell.Bounds.H != 104 {
			t.Fatalf("旧图片卡片 bounds=%+v，want 104×104", cell.Bounds)
		}
		if !tt.HasText(dl.UploadRemove) {
			t.Error("旧图片卡片应保留「点击移除」占位文字")
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("旧图片卡片点击本体应移除文件一次：files=%v changes=%d", files.Peek(), changes)
		}
	})

	t.Run("preview only", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var previews, downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		cell, ok := tt.AccessByRole(ui.RoleButton, seed.Name)
		if !ok {
			t.Fatalf("有预览回调时卡片本体应以文件名 %q 暴露", seed.Name)
		}
		if cell.Bounds.W != 104 || cell.Bounds.H != 104 {
			t.Fatalf("卡片 bounds=%+v，want 104×104", cell.Bounds)
		}
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, previewLabel)
		if !ok {
			t.Fatalf("找不到图片卡片预览按钮 %q", previewLabel)
		}
		if hasButton(tt, downloadLabel) {
			t.Error("仅 OnPreview 时不应显示下载按钮")
		}
		removeInfo, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Fatalf("图片卡片应保留移除按钮 %q", removeLabel)
		}
		if tt.HasText(dl.UploadRemove) {
			t.Error("配置预览回调后卡片底部应换成操作图标行，不再是「点击移除」文字")
		}
		pb, rb := previewInfo.Bounds, removeInfo.Bounds
		if !inside(pb, cell.Bounds) || !inside(rb, cell.Bounds) {
			t.Errorf("卡片操作按钮超出 104×104 卡片：cell=%+v preview=%+v remove=%+v", cell.Bounds, pb, rb)
		}
		if !(pb.X < rb.X) || pb.X+pb.W > rb.X+0.01 {
			t.Errorf("卡片操作顺序应为预览在左、移除在右且不重叠：preview=%+v remove=%+v", pb, rb)
		}
		if pb.W < 19.4 || pb.W > 20.6 || rb.W < 19.4 || rb.W > 20.6 {
			t.Errorf("卡片操作按钮宽度 preview=%.2f remove=%.2f，want 20", pb.W, rb.W)
		}
		if d := pb.Y - rb.Y; d < -0.6 || d > 0.6 {
			t.Errorf("卡片操作按钮未在同一行：preview.Y=%.2f remove.Y=%.2f", pb.Y, rb.Y)
		}
		// 卡片本体的朗读名此时就是 cover.png，tt.Find 会先返回整张卡片；
		// 文件名视觉文本被 trimName 截成 "cover.…"，用截断文案定位文字行，
		// 确认底部操作行没有压住它。
		nameRect, ok := tt.Find("cover.…")
		if !ok {
			t.Fatalf("找不到卡片文件名 %q", seed.Name)
		}
		if pb.Y < nameRect.Y+nameRect.H-0.6 {
			t.Errorf("卡片操作行遮挡文件名：name=%+v preview=%+v", nameRect, pb)
		}

		hidden := uploadMinRGBSum(tt.Image(), pb)
		if hidden < 740 {
			t.Errorf("卡片操作行初始未悬停不应可见，minSum=%d", hidden)
		}
		if err := tt.Hover(seed.Name); err != nil {
			t.Fatalf("悬停图片卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		if shown := uploadMinRGBSum(tt.Image(), pb); shown >= hidden-30 {
			t.Errorf("悬停卡片后操作行未显现：hidden=%d shown=%d", hidden, shown)
		}

		// 预览按钮：鼠标只触发 onPreview 一次。
		tt.ClickAt(pb.Center())
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) {
			t.Fatalf("点击卡片预览按钮 previews=%+v，want 1 次且为 %+v", previews, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 || len(downloads) != 0 {
			t.Errorf("卡片预览不应移除/改列表/触发 OnChange：files=%v changes=%d", files.Peek(), changes)
		}
		// 点击卡片本体（缩略图区域 / 文件名）：有预览回调时走预览，不删除。
		if err := tt.Click(seed.Name); err != nil {
			t.Fatalf("点击卡片本体失败: %v", err)
		}
		tt.Frame()
		if len(previews) != 2 || !reflect.DeepEqual(previews[1], seed) {
			t.Fatalf("点击卡片本体 previews=%+v，want 第 2 次且为 %+v", previews, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("点击卡片本体不应移除文件：files=%v changes=%d", files.Peek(), changes)
		}
		// 键盘：聚焦显形、Enter 激活预览。
		if err := tt.Focus(previewLabel); err != nil {
			t.Fatalf("聚焦卡片预览按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !tt.Focused(previewLabel) {
			t.Fatal("卡片预览按钮聚焦后未获得焦点")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(previews) != 3 || !reflect.DeepEqual(previews[2], seed) {
			t.Fatalf("卡片预览按钮 Enter 后 previews=%+v，want 第 3 次", previews)
		}
		// Tab 从卡片预览移到移除按钮（卡片本体 → 预览 → 移除 / 下载的
		// 自然焦点顺序，操作按钮平级后不再被卡片 ButtonBase 吞掉）。
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if !tt.Focused(removeLabel) {
			t.Error("Tab 从卡片预览按钮未移到移除按钮")
		}
		// 移除按钮：只删一次、只触发一次 OnChange，不再触发预览。
		if err := tt.Hover(seed.Name); err != nil {
			t.Fatalf("再次悬停图片卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.ClickAt(removeInfo.Bounds.Center())
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("卡片移除按钮应只移除一次：files=%v changes=%d", files.Peek(), changes)
		}
		if len(previews) != 3 || len(downloads) != 0 {
			t.Errorf("卡片移除不应触发预览/下载：previews=%d downloads=%d", len(previews), len(downloads))
		}
	})

	t.Run("preview and download", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var previews, downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()

		cell, _ := tt.AccessByRole(ui.RoleButton, seed.Name)
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, previewLabel)
		if !ok {
			t.Fatalf("找不到预览按钮 %q", previewLabel)
		}
		downloadInfo, ok := tt.AccessByRole(ui.RoleButton, downloadLabel)
		if !ok {
			t.Fatalf("找不到下载按钮 %q", downloadLabel)
		}
		removeInfo, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Fatalf("找不到移除按钮 %q", removeLabel)
		}
		pb, db, rb := previewInfo.Bounds, downloadInfo.Bounds, removeInfo.Bounds
		for _, b := range []ui.Rect{pb, db, rb} {
			if !inside(b, cell.Bounds) {
				t.Errorf("操作按钮 %+v 超出卡片 %+v", b, cell.Bounds)
			}
			if b.W < 19.4 || b.W > 20.6 {
				t.Errorf("操作按钮宽度 %.2f，want 20", b.W)
			}
		}
		if !(pb.X < db.X && db.X < rb.X) ||
			pb.X+pb.W > db.X+0.01 || db.X+db.W > rb.X+0.01 {
			t.Errorf("卡片三按钮顺序/重叠不符：preview=%+v download=%+v remove=%+v", pb, db, rb)
		}
		if db.Y-pb.Y > 0.6 || pb.Y-db.Y > 0.6 || pb.Y-rb.Y > 0.6 || rb.Y-pb.Y > 0.6 {
			t.Errorf("卡片三按钮未在同一行：preview=%+v download=%+v remove=%+v", pb, db, rb)
		}
		hidden := uploadMinRGBSum(tt.Image(), pb)
		if err := tt.Hover(seed.Name); err != nil {
			t.Fatalf("悬停图片卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		if shown := uploadMinRGBSum(tt.Image(), pb); shown >= hidden-30 {
			t.Errorf("卡片预览按钮悬停后未显现：hidden=%d shown=%d", hidden, shown)
		}
		if shown := uploadMinRGBSum(tt.Image(), db); shown >= hidden-30 {
			t.Errorf("卡片下载按钮悬停后未显现：hidden=%d shown=%d", hidden, shown)
		}
		tt.ClickAt(db.Center())
		tt.Frame()
		if len(downloads) != 1 || !reflect.DeepEqual(downloads[0], seed) {
			t.Fatalf("卡片下载按钮 downloads=%+v，want 1 次且为 %+v", downloads, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 || len(previews) != 0 {
			t.Errorf("卡片下载不应移除/触发 OnChange/预览：files=%v changes=%d previews=%d", files.Peek(), changes, len(previews))
		}
		if err := tt.Focus(downloadLabel); err != nil {
			t.Fatalf("聚焦卡片下载按钮失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		if len(downloads) != 2 || !reflect.DeepEqual(downloads[1], seed) {
			t.Fatalf("卡片下载按钮 Enter 后 downloads=%+v，want 第 2 次", downloads)
		}
		tt.ClickAt(pb.Center())
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], seed) {
			t.Fatalf("卡片预览按钮 previews=%+v，want 1 次且为 %+v", previews, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("卡片预览不应移除文件：files=%v changes=%d", files.Peek(), changes)
		}
		tt.ClickAt(rb.Center())
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("卡片移除按钮应只移除一次：files=%v changes=%d", files.Peek(), changes)
		}
		if len(previews) != 1 || len(downloads) != 2 {
			t.Errorf("卡片移除不应触发预览/下载：previews=%d downloads=%d", len(previews), len(downloads))
		}
	})

	t.Run("download only keeps card click remove", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		var downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		if hasButton(tt, previewLabel) {
			t.Error("仅 OnDownload 时不应显示预览按钮")
		}
		cell, ok := tt.AccessByRole(ui.RoleButton, removeLabel)
		if !ok {
			t.Errorf("仅下载回调时卡片本体应保留旧移除朗读名 %q", removeLabel)
		}
		downloadInfo, ok := tt.AccessByRole(ui.RoleButton, downloadLabel)
		if !ok {
			t.Fatalf("找不到卡片下载按钮 %q", downloadLabel)
		}
		if err := tt.Hover(removeLabel); err != nil {
			t.Fatalf("悬停图片卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.ClickAt(downloadInfo.Bounds.Center())
		tt.Frame()
		if len(downloads) != 1 || !reflect.DeepEqual(downloads[0], seed) {
			t.Fatalf("卡片下载 downloads=%+v，want 1 次且为 %+v", downloads, seed)
		}
		if len(files.Peek()) != 1 || changes != 0 {
			t.Errorf("卡片下载不应移除文件：files=%v changes=%d", files.Peek(), changes)
		}
		// 没有 onPreview：点击卡片本体仍是旧行为移除。
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 {
			t.Errorf("仅下载回调时点击卡片本体仍应移除：files=%v changes=%d", files.Peek(), changes)
		}
		if len(downloads) != 1 {
			t.Errorf("点击卡片本体不应触发下载：downloads=%d", len(downloads))
		}
	})

	t.Run("error card preview", func(t *testing.T) {
		bad := ant.UploadFile{Name: "bad.png", Path: "/tmp/bad.png", Status: ant.UploadError, Error: "上传失败"}
		files := ui.NewSignalFunc([]ant.UploadFile{bad}, slices.Equal)
		var previews, downloads []ant.UploadFile
		changes := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(f ant.UploadFile) { previews = append(previews, f) }),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }),
			ant.UploadOnChange(func([]ant.UploadFile) { changes++ }))
		defer tt.Close()
		badPreviewLabel := fmt.Sprintf(dl.UploadPreviewFormat, bad.Name)
		badRemoveLabel := fmt.Sprintf(dl.UploadRemoveFormat, bad.Name)
		if hasButton(tt, fmt.Sprintf(dl.UploadDownloadFormat, bad.Name)) {
			t.Error("Error 卡片不应显示下载按钮")
		}
		cell, ok := tt.AccessByRole(ui.RoleButton, bad.Name)
		if !ok {
			t.Fatalf("Error 卡片本体应以文件名 %q 暴露", bad.Name)
		}
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, badPreviewLabel)
		if !ok {
			t.Fatalf("Error 卡片应显示预览按钮 %q", badPreviewLabel)
		}
		removeInfo, ok := tt.AccessByRole(ui.RoleButton, badRemoveLabel)
		if !ok {
			t.Fatalf("Error 卡片应保留移除按钮 %q", badRemoveLabel)
		}
		if err := tt.Hover(bad.Name); err != nil {
			t.Fatalf("悬停 Error 卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		if !inside(previewInfo.Bounds, cell.Bounds) || !inside(removeInfo.Bounds, cell.Bounds) {
			t.Errorf("Error 卡片操作按钮超出卡片：cell=%+v preview=%+v remove=%+v", cell.Bounds, previewInfo.Bounds, removeInfo.Bounds)
		}
		errRect, ok := tt.Find("上传失败")
		if !ok {
			t.Fatal("Error 卡片未显示错误文案")
		}
		if previewInfo.Bounds.Y < errRect.Y+errRect.H-0.6 {
			t.Errorf("Error 卡片操作行遮挡错误文案：err=%+v preview=%+v", errRect, previewInfo.Bounds)
		}
		tt.ClickAt(previewInfo.Bounds.Center())
		tt.Frame()
		if len(previews) != 1 || !reflect.DeepEqual(previews[0], bad) {
			t.Fatalf("Error 卡片预览 previews=%+v，want 1 次且为 %+v", previews, bad)
		}
		if len(files.Peek()) != 1 || changes != 0 || len(downloads) != 0 {
			t.Errorf("Error 卡片预览不应移除/触发 OnChange：files=%v changes=%d", files.Peek(), changes)
		}
		tt.ClickAt(removeInfo.Bounds.Center())
		tt.Frame()
		if len(files.Peek()) != 0 || changes != 1 || len(previews) != 1 {
			t.Errorf("Error 卡片移除应只删一次：files=%v changes=%d previews=%d", files.Peek(), changes, len(previews))
		}
	})

	t.Run("uploading hides actions", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 40}
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		calls := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { calls++ }))
		defer tt.Close()
		for _, gone := range []string{
			fmt.Sprintf(dl.UploadPreviewFormat, up.Name),
			fmt.Sprintf(dl.UploadDownloadFormat, up.Name),
		} {
			if hasButton(tt, gone) {
				t.Errorf("上传中卡片不应显示操作按钮 %q", gone)
			}
		}
		if !tt.HasText("40%") {
			t.Error("上传中卡片应继续显示百分比")
		}
		// 上传中没有预览入口：卡片本体点击仍走旧移除。
		if err := tt.Click(up.Name); err != nil {
			t.Fatalf("点击上传中卡片失败: %v", err)
		}
		tt.Frame()
		if len(files.Peek()) != 0 || calls != 1 {
			t.Errorf("上传中卡片点击本体应仍走旧移除：files=%v calls=%d", files.Peek(), calls)
		}
	})

	t.Run("uploading becomes done shows actions", func(t *testing.T) {
		up := ant.UploadFile{Name: "up.png", Path: "/tmp/up.png", Status: ant.UploadUploading, Percent: 70}
		files := ui.NewSignalFunc([]ant.UploadFile{up}, slices.Equal)
		var downloads []ant.UploadFile
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(),
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(f ant.UploadFile) { downloads = append(downloads, f) }))
		defer tt.Close()
		upPreviewLabel := fmt.Sprintf(dl.UploadPreviewFormat, up.Name)
		upDownloadLabel := fmt.Sprintf(dl.UploadDownloadFormat, up.Name)
		if hasButton(tt, upPreviewLabel) || hasButton(tt, upDownloadLabel) {
			t.Error("上传中卡片初始不应显示操作按钮")
		}
		upDone := up
		upDone.Status = ant.UploadDone
		upDone.Percent = 100
		files.Set([]ant.UploadFile{upDone})
		uploadActionsSettle(tt)
		cell, ok := tt.AccessByRole(ui.RoleButton, up.Name)
		if !ok {
			t.Fatalf("状态变 Done 后卡片本体应以文件名 %q 暴露", up.Name)
		}
		previewInfo, ok := tt.AccessByRole(ui.RoleButton, upPreviewLabel)
		if !ok {
			t.Fatalf("状态变 Done 后应出现预览按钮 %q", upPreviewLabel)
		}
		downloadInfo, ok := tt.AccessByRole(ui.RoleButton, upDownloadLabel)
		if !ok {
			t.Fatalf("状态变 Done 后应出现下载按钮 %q", upDownloadLabel)
		}
		if !inside(previewInfo.Bounds, cell.Bounds) || !inside(downloadInfo.Bounds, cell.Bounds) {
			t.Errorf("状态变 Done 后操作按钮超出卡片：cell=%+v preview=%+v download=%+v", cell.Bounds, previewInfo.Bounds, downloadInfo.Bounds)
		}
		if err := tt.Hover(up.Name); err != nil {
			t.Fatalf("悬停状态更新后的卡片失败: %v", err)
		}
		uploadActionsSettle(tt)
		tt.ClickAt(downloadInfo.Bounds.Center())
		tt.Frame()
		if len(downloads) != 1 || !reflect.DeepEqual(downloads[0], upDone) {
			t.Fatalf("状态更新后卡片下载 downloads=%+v，want 1 次且为 %+v", downloads, upDone)
		}
		if len(files.Peek()) != 1 {
			t.Errorf("状态更新后卡片下载不应移除文件：files=%v", files.Peek())
		}
	})

	t.Run("disabled card", func(t *testing.T) {
		files := ui.NewSignalFunc([]ant.UploadFile{seed}, slices.Equal)
		calls := 0
		tt := uploadActionsTester(420, 260, files,
			ant.UploadPictureCard(), ant.UploadDisabled(),
			ant.UploadOnPreview(func(ant.UploadFile) { calls++ }),
			ant.UploadOnDownload(func(ant.UploadFile) { calls++ }),
			ant.UploadOnChange(func([]ant.UploadFile) { calls++ }),
			ant.UploadShowPreviewIcon(true), ant.UploadShowDownloadIcon(true))
		defer tt.Close()
		for _, gone := range []string{previewLabel, downloadLabel, removeLabel} {
			if hasButton(tt, gone) {
				t.Errorf("禁用图片卡片不应渲染操作按钮 %q", gone)
			}
		}
		cell, ok := tt.AccessByRole(ui.RoleButton, seed.Name)
		if !ok {
			t.Fatal("禁用图片卡片本体仍应以文件名暴露")
		}
		if !cell.Disabled {
			t.Error("禁用图片卡片本体应报告 Disabled")
		}
		if !tt.HasText(dl.UploadRemove) {
			t.Error("禁用图片卡片应保留旧的「点击移除」占位文字")
		}
		tt.ClickAt(cell.Bounds.Center())
		tt.Frame()
		if calls != 0 || len(files.Peek()) != 1 {
			t.Errorf("禁用图片卡片点击不应回调/移除：calls=%d files=%v", calls, files.Peek())
		}
	})
}

// TestUploadActionsLocaleOverrideAndFallback：新增 Locale 字段（UploadPreview /
// UploadDownload + 两个含文件名的 Format）默认非空，SetLocale 覆盖后按钮朗读名
// 跟随，字段留空时回退 DefaultLocale，不出现空朗读名。
func TestUploadActionsLocaleOverrideAndFallback(t *testing.T) {
	dl := ant.DefaultLocale()
	if dl.UploadPreview == "" || dl.UploadDownload == "" ||
		dl.UploadPreviewFormat == "" || dl.UploadDownloadFormat == "" {
		t.Fatalf("DefaultLocale 的预览/下载文案不应为空：%+v", dl)
	}
	if got := fmt.Sprintf(dl.UploadPreviewFormat, "a.pdf"); got != "预览 a.pdf" {
		t.Errorf("默认预览朗读名=%q，want %q", got, "预览 a.pdf")
	}
	if got := fmt.Sprintf(dl.UploadDownloadFormat, "a.pdf"); got != "下载 a.pdf" {
		t.Errorf("默认下载朗读名=%q，want %q", got, "下载 a.pdf")
	}

	t.Run("custom locale labels", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.UploadPreview = "View"
		l.UploadDownload = "Save"
		l.UploadPreviewFormat = "View %s"
		l.UploadDownloadFormat = "Save %s"
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())

		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.pdf", Path: "/a.pdf"}}, slices.Equal)
		tt := uploadActionsTester(620, 260, files,
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()
		for _, want := range []string{"View a.pdf", "Save a.pdf"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
				t.Errorf("自定义 Locale 下找不到按钮 %q", want)
			}
		}
		if ant.CurrentLocale().UploadPreview != "View" || ant.CurrentLocale().UploadDownload != "Save" {
			t.Errorf("CurrentLocale 未反映自定义文案：%+v", ant.CurrentLocale())
		}
	})

	t.Run("empty fields fall back to default", func(t *testing.T) {
		l := ant.DefaultLocale()
		l.UploadPreview = ""
		l.UploadDownload = ""
		l.UploadPreviewFormat = ""
		l.UploadDownloadFormat = ""
		ant.SetLocale(l)
		defer ant.SetLocale(ant.DefaultLocale())

		files := ui.NewSignalFunc([]ant.UploadFile{{Name: "a.pdf", Path: "/a.pdf"}}, slices.Equal)
		tt := uploadActionsTester(620, 260, files,
			ant.UploadOnPreview(func(ant.UploadFile) {}),
			ant.UploadOnDownload(func(ant.UploadFile) {}))
		defer tt.Close()
		if ant.CurrentLocale().UploadPreviewFormat != "" {
			t.Fatal("测试前应已把 Locale 新字段清空")
		}
		for _, want := range []string{"预览 a.pdf", "下载 a.pdf"} {
			if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
				t.Errorf("空 Locale 字段应回退默认朗读名 %q", want)
			}
		}
	})
}

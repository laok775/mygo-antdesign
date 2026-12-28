package antmobile

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiux_imageuploader_remaining_test.go 覆盖 ImageUploader Round 11 的剩余可移植
// 能力：maxCount<=0 不限、OnCountExceed（迟到/一次一张/不超限不调）、
// DisableUpload（仅禁添加格）、BeforeAdd（拒绝/放行/迟到顺序/可重入快照）、
// OnDelete（同步否决，旧 OnRemove 通知模型保持）、RenderItem（替换最内层
// 图片、保留删除角标/预览/重试/上传遮罩/焦点）、UploadContent 与默认整图
// hash 不变。

// 默认整图 FNV-1a 64 位 hash（基线来自旧 uploader.go 的同场景整图；不传新选项
// 必须逐字节不变）。default 场景：300×220 Light，3 张（正常/失败/上传中）+ 添加格；
// empty 场景：300×100 Light，空列表 + 添加格。
const (
	uploaderRemainingHashDefault = uint64(0xe94bedcddb6302ef)
	uploaderRemainingHashEmpty   = uint64(0x5394f279d9ba48d5)
)

func uploaderRemainingHash(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(tt.Image().Pix)
	return h.Sum64()
}

func uploaderRemainingItems(n int) []ImageUploadItem {
	out := make([]ImageUploadItem, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, ImageUploadItem{ID: fmt.Sprintf("item-%02d", i), URL: uploaderActionsSVG})
	}
	return out
}

// TestUIUXMobileImageUploaderRemainingDefaultPixelsUnchanged 不传新选项（以及
// 显式传默认值/nil）时整图 hash、像素与首屏无障碍树保持旧行为。
func TestUIUXMobileImageUploaderRemainingDefaultPixelsUnchanged(t *testing.T) {
	newItems := func() *ui.Signal[[]ImageUploadItem] {
		return uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
			ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
			ImageUploadItem{ID: "c", URL: uploaderActionsSVG, Uploading: true},
		)
	}
	def := uploaderActionsTT(t, newItems(), 300, 220)
	usual := uploaderActionsTT(t, newItems(), 300, 220,
		ImageUploaderOnCountExceed(nil),
		ImageUploaderDisableUpload(false),
		ImageUploaderBeforeAdd(nil),
		ImageUploaderOnDelete(nil),
		ImageUploaderRenderItem(nil),
		ImageUploaderUploadContent(nil),
	)
	if !bytes.Equal(def.Image().Pix, usual.Image().Pix) {
		t.Fatal("显式 nil / false 的新选项应与未传默认整图逐字节一致")
	}
	if !reflect.DeepEqual(def.AccessAll(), usual.AccessAll()) {
		t.Fatalf("显式默认值的新选项不应改变可访问树：def=%+v usual=%+v", def.AccessAll(), usual.AccessAll())
	}
	if got := uploaderRemainingHash(def); got != uploaderRemainingHashDefault {
		t.Fatalf("默认 3 格整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashDefault)
	}

	emptyDef := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100)
	emptyZero := uploaderActionsTT(t, uploaderActionsSignal(), 300, 100,
		ImageUploaderOnCountExceed(nil),
		ImageUploaderDisableUpload(false),
		ImageUploaderBeforeAdd(nil),
		ImageUploaderOnDelete(nil),
		ImageUploaderRenderItem(nil),
		ImageUploaderUploadContent(nil),
	)
	if !bytes.Equal(emptyDef.Image().Pix, emptyZero.Image().Pix) || !reflect.DeepEqual(emptyDef.AccessAll(), emptyZero.AccessAll()) {
		t.Fatal("空列表显式默认值的新选项应与未传默认整图/可访问树一致")
	}
	if got := uploaderRemainingHash(emptyDef); got != uploaderRemainingHashEmpty {
		t.Fatalf("默认空列表整图 hash=%#x，want 旧默认 %#x", got, uploaderRemainingHashEmpty)
	}
}

// TestUIUXMobileImageUploaderMaxCountZeroAndNegativeUnlimited maxCount=0 与负数
// 均表示不限：已有 10 张（超过默认 9）仍显示添加格，可继续追加，永不触发
// OnCountExceed，每张加入 OnChange 一次。
func TestUIUXMobileImageUploaderMaxCountZeroAndNegativeUnlimited(t *testing.T) {
	for _, tc := range []struct {
		name     string
		maxCount int
	}{
		{name: "zero", maxCount: 0},
		{name: "negative", maxCount: -3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := uploaderActionsSignal(uploaderRemainingItems(10)...)
			sourceCalls, changes, exceeds := 0, 0, 0
			var last []ImageUploadItem
			nextURL := "new-1.jpg"
			tt := uploaderActionsTT(t, items, 600, 480,
				ImageUploaderMaxCount(tc.maxCount),
				ImageUploaderSource(func(pick func(string)) {
					sourceCalls++
					pick(nextURL)
				}),
				ImageUploaderOnChange(func(list []ImageUploadItem) {
					changes++
					last = list
				}),
				ImageUploaderOnCountExceed(func(int) { exceeds++ }),
			)
			// 10 张 > 默认 9：不限时添加格仍在第 11 格（row3 col1: x92,y276）。
			addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
			if !ok {
				t.Fatalf("MaxCount(%d) 已有 10 张时仍应暴露添加格", tc.maxCount)
			}
			if addInfo.Bounds != (ui.Rect{X: 92, Y: 276, W: 80, H: 80}) {
				t.Fatalf("10 张后添加格 bounds=%+v，want {92 276 80 80}", addInfo.Bounds)
			}
			if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
				t.Fatalf("click add with 10 items: %v", err)
			}
			tt.Frame()
			got := items.Get()
			if sourceCalls != 1 || changes != 1 || exceeds != 0 {
				t.Fatalf("追加第 11 张：source=%d change=%d exceed=%d，want 1/1/0", sourceCalls, changes, exceeds)
			}
			if len(got) != 11 || got[10].ID != "new-1.jpg" || got[10].URL != "new-1.jpg" || got[10].Uploading || got[10].Failed {
				t.Fatalf("items 应追加一项 {ID/URL=new-1.jpg}，got=%+v", got)
			}
			if len(last) != 11 || last[10].URL != "new-1.jpg" {
				t.Fatalf("OnChange 应收到追加后的 11 张当前集合，got=%+v", last)
			}
			// 11 张后添加格仍在第 12 格（row3 col2: x184,y276）。
			addInfo, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
			if !ok || addInfo.Bounds != (ui.Rect{X: 184, Y: 276, W: 80, H: 80}) {
				t.Fatalf("MaxCount(%d) 11 张后添加格应在 {184 276 80 80}，ok=%v bounds=%+v", tc.maxCount, ok, addInfo.Bounds)
			}
			nextURL = "new-2.jpg"
			if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
				t.Fatalf("click add with 11 items: %v", err)
			}
			tt.Frame()
			got = items.Get()
			if len(got) != 12 || got[11].URL != "new-2.jpg" {
				t.Fatalf("应追加第 12 张 new-2.jpg，got=%+v", got)
			}
			if sourceCalls != 2 || changes != 2 || exceeds != 0 {
				t.Fatalf("追加第 12 张：source=%d change=%d exceed=%d，want 2/2/0", sourceCalls, changes, exceeds)
			}
			// 12 张 + 添加格第 5 行（y368..447）仍在窗口内。
			addInfo, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
			if !ok || addInfo.Bounds != (ui.Rect{X: 0, Y: 368, W: 80, H: 80}) {
				t.Fatalf("MaxCount(%d) 12 张后添加格应在 {0 368 80 80}，ok=%v bounds=%+v", tc.maxCount, ok, addInfo.Bounds)
			}
		})
	}
}

// TestUIUXMobileImageUploaderMaxCountDefaultAndPositiveStillLimit 默认 9 与显式
// 正数仍限制张数：满额隐藏添加格、迟到的 source 结果被丢弃并调用
// OnCountExceed(1)（每次到达一次），不加入/不 OnChange。
func TestUIUXMobileImageUploaderMaxCountDefaultAndPositiveStillLimit(t *testing.T) {
	t.Run("default 9", func(t *testing.T) {
		items := uploaderActionsSignal(uploaderRemainingItems(8)...)
		var picks []func(string)
		changes, exceeds := 0, 0
		var exceedVals []int
		tt := uploaderActionsTT(t, items, 300, 320,
			ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
			ImageUploaderOnCountExceed(func(n int) {
				exceeds++
				exceedVals = append(exceedVals, n)
			}),
		)
		// 8 张：添加格在 index 8（row2 col2: x184,y184）。
		addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || addInfo.Bounds != (ui.Rect{X: 184, Y: 184, W: 80, H: 80}) {
			t.Fatalf("默认 8 张时添加格应在 {184 184 80 80}，ok=%v bounds=%+v", ok, addInfo.Bounds)
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add at 8 items: %v", err)
		}
		if len(picks) != 1 {
			t.Fatalf("第 1 次点击应捕获 1 个 source 回调，got=%d", len(picks))
		}
		// 未满（第 9 张）不触发 OnCountExceed。
		picks[0]("ninth.jpg")
		tt.Frame()
		got := items.Get()
		if len(got) != 9 || got[8].URL != "ninth.jpg" || changes != 1 || exceeds != 0 {
			t.Fatalf("第 9 张应正常加入且不超限：len=%d change=%d exceed=%d", len(got), changes, exceeds)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("默认 MaxCount=9 满 9 张后不应有添加格")
		}
		// 同一迟到闭包再交付第 10 张：丢弃 + OnCountExceed(1)，不加入/不改集合。
		picks[0]("tenth.jpg")
		tt.Frame()
		got = items.Get()
		if len(got) != 9 || got[8].URL != "ninth.jpg" {
			t.Fatalf("第 10 张不应加入，got=%+v", got)
		}
		if changes != 1 || exceeds != 1 || !reflect.DeepEqual(exceedVals, []int{1}) {
			t.Fatalf("第 10 张应调用 OnCountExceed(1) 一次、不调 OnChange：change=%d vals=%v", changes, exceedVals)
		}
	})
	t.Run("explicit 2", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: uploaderActionsSVG})
		var picks []func(string)
		changes, exceeds := 0, 0
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderMaxCount(2),
			ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
			ImageUploaderOnCountExceed(func(int) { exceeds++ }),
		)
		// 1 张：添加格在 index 1（x92,y0）；点击两次捕获两个回调。
		for i := 0; i < 2; i++ {
			if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
				t.Fatalf("click add %d: %v", i+1, err)
			}
		}
		if len(picks) != 2 {
			t.Fatalf("应捕获 2 个 source 回调，got=%d", len(picks))
		}
		picks[0]("b.jpg")
		tt.Frame()
		if got := items.Get(); len(got) != 2 || got[1].URL != "b.jpg" || changes != 1 || exceeds != 0 {
			t.Fatalf("MaxCount=2 第 2 张应入列且不超限：len=%d change=%d exceed=%d", len(got), changes, exceeds)
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("MaxCount=2 满 2 张后不应有添加格")
		}
		picks[1]("c.jpg")
		tt.Frame()
		if got := items.Get(); len(got) != 2 || got[1].URL != "b.jpg" {
			t.Fatalf("迟到第 3 张不应加入，got=%+v", got)
		}
		if changes != 1 || exceeds != 1 {
			t.Fatalf("迟到第 3 张：change=%d exceed=%d，want 1/1", changes, exceeds)
		}
	})
}

// TestUIUXMobileImageUploaderOnCountExceedLateOneAtATime 多个迟到的 source 回调
// 按到达顺序逐个判定、每个超限结果各调用一次 OnCountExceed(1)，恰好一张一张
// 追加，不修改 items、不调用 OnChange / OnRemove。
func TestUIUXMobileImageUploaderOnCountExceedLateOneAtATime(t *testing.T) {
	items := uploaderActionsSignal()
	var picks []func(string)
	changes, exceeds, removed := 0, 0, 0
	var vals []int
	tt := uploaderActionsTT(t, items, 300, 400,
		ImageUploaderMaxCount(2),
		ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		ImageUploaderOnCountExceed(func(n int) {
			exceeds++
			vals = append(vals, n)
		}),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
	)
	for i := 0; i < 3; i++ {
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add %d: %v", i+1, err)
		}
	}
	if len(picks) != 3 {
		t.Fatalf("3 次点击应捕获 3 个 source 回调，got=%d", len(picks))
	}
	picks[0]("a.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 1 || got[0].ID != "a.jpg" || got[0].URL != "a.jpg" || changes != 1 || exceeds != 0 {
		t.Fatalf("第 1 个迟到 a 应正常加入：got=%+v change=%d exceed=%d", got, changes, exceeds)
	}
	picks[1]("b.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 2 || got[1].ID != "b.jpg" || changes != 2 || exceeds != 0 {
		t.Fatalf("第 2 个迟到 b 应正常加入：got=%+v change=%d exceed=%d", got, changes, exceeds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("满 maxCount=2 后应隐藏添加格")
	}
	// 第 3 个迟到 c：恰满时加一张 → exceed=1 一次；不加入、不调 OnChange。
	picks[2]("c.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 2 || got[0].ID != "a.jpg" || got[1].ID != "b.jpg" {
		t.Fatalf("超限 c 不应加入，got=%+v", got)
	}
	if changes != 2 || exceeds != 1 || removed != 0 || !reflect.DeepEqual(vals, []int{1}) {
		t.Fatalf("第 1 次超限：change=%d exceeds=%d removed=%d vals=%v，want 2/1/0/[1]", changes, exceeds, removed, vals)
	}
	// 同一迟到闭包再次回调（d）：按到达顺序再判一次，各触发一次 OnCountExceed(1)。
	picks[2]("d.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 2 || changes != 2 || exceeds != 2 || !reflect.DeepEqual(vals, []int{1, 1}) {
		t.Fatalf("第 2 次超限应各自回调：len=%d change=%d exceeds=%d vals=%v", len(got), changes, exceeds, vals)
	}
}

// TestUIUXMobileImageUploaderOnCountExceedNotCalledWithinCap 未超限（含恰好达到
// maxCount）时 OnCountExceed 不调用；满额后添加格消失、Source 不再被调用。
func TestUIUXMobileImageUploaderOnCountExceedNotCalledWithinCap(t *testing.T) {
	items := uploaderActionsSignal()
	n, changes, exceeds := 0, 0, 0
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderMaxCount(3),
		ImageUploaderSource(func(pick func(string)) {
			pick(fmt.Sprintf("img-%d.jpg", n))
			n++
		}),
		ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		ImageUploaderOnCountExceed(func(int) { exceeds++ }),
	)
	for i := 0; i < 3; i++ {
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add %d: %v", i+1, err)
		}
		tt.Frame()
		if exceeds != 0 {
			t.Fatalf("第 %d 张未超限不应触发 OnCountExceed，got=%d", i+1, exceeds)
		}
	}
	got := items.Get()
	if len(got) != 3 || got[0].URL != "img-0.jpg" || got[2].URL != "img-2.jpg" {
		t.Fatalf("3 张内应正常追加，got=%+v", got)
	}
	if changes != 3 || n != 3 || exceeds != 0 {
		t.Fatalf("3 张内：change=%d source=%d exceed=%d，want 3/3/0", changes, n, exceeds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("满 maxCount=3 后应无添加格")
	}
	if err := tt.Click(DefaultLocale().ImageUploaderAdd); err == nil {
		t.Fatal("满额后不应还能点到添加格")
	}
	if n != 3 || changes != 3 || exceeds != 0 {
		t.Fatalf("满额后点击不应再调用 Source：source=%d change=%d exceed=%d", n, changes, exceeds)
	}
}

// TestUIUXMobileImageUploaderOnCountExceedOverageWhenAlreadyOverCap 若 items 已被
// 外部加到超过上限，exceed 报告这次添加将造成的全部超出张数
// （len(current)+1-maxCount），仍只回调一次、不加入、不 OnChange。
func TestUIUXMobileImageUploaderOnCountExceedOverageWhenAlreadyOverCap(t *testing.T) {
	items := uploaderActionsSignal()
	var pick func(string)
	changes := 0
	var vals []int
	tt := uploaderActionsTT(t, items, 400, 300,
		ImageUploaderMaxCount(2),
		ImageUploaderSource(func(p func(string)) { pick = p }),
		ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		ImageUploaderOnCountExceed(func(n int) { vals = append(vals, n) }),
	)
	if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
		t.Fatalf("click add: %v", err)
	}
	if pick == nil {
		t.Fatal("点击添加格应触发 Source 并给出 pick")
	}
	// 应用外部把 items 设成 4 张（maxCount=2，已超 2 张）。
	items.Set(uploaderRemainingItems(4))
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("已超上限时不应有添加格")
	}
	pick("late.jpg")
	tt.Frame()
	if got := items.Get(); len(got) != 4 || got[0].ID != "item-00" {
		t.Fatalf("超限迟到项不应加入/改写 items，got=%+v", got)
	}
	if changes != 0 {
		t.Fatalf("超限迟到项不应调用 OnChange，got=%d", changes)
	}
	// 4 + 1 - 2 = 3。
	if !reflect.DeepEqual(vals, []int{3}) {
		t.Fatalf("4 张 + 1 超 maxCount=2 应报 exceed=3 一次，got=%v", vals)
	}
}

// TestUIUXMobileImageUploaderDisableUploadOnlyAdd DisableUpload(true) 只禁添加格：
// 添加格仍在原位、RoleButton 读屏 Disabled、不可聚焦（Tab 跳过）、点击不调用
// Source；已选图预览/重试/删除仍工作。显式 false 等同默认。
func TestUIUXMobileImageUploaderDisableUploadOnlyAdd(t *testing.T) {
	t.Run("add cell disabled, no source, no focus", func(t *testing.T) {
		items := uploaderActionsSignal()
		sourceCalls, changes := 0, 0
		def := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100)
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderDisableUpload(true),
			ImageUploaderSource(func(pick func(string)) {
				sourceCalls++
				pick("late.jpg")
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		)
		addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok {
			t.Fatalf("DisableUpload(true) 添加格仍应可见并可读：%+v", tt.AccessAll())
		}
		if !addInfo.Disabled || addInfo.Focusable {
			t.Fatalf("禁用添加格应 Disabled=true、Focusable=false：%+v", addInfo)
		}
		if addInfo.Role != ui.RoleButton || addInfo.Name != DefaultLocale().ImageUploaderAdd {
			t.Fatalf("禁用添加格应保留 RoleButton/朗读名：%+v", addInfo)
		}
		if addInfo.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
			t.Fatalf("禁用添加格应留在原位 80×80，bounds=%+v", addInfo.Bounds)
		}
		if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("DisableUpload(true) 应让添加格呈现禁用淡化，整图应与默认不同")
		}
		if p, w := tt.Image().RGBAAt(40, 40), def.Image().RGBAAt(40, 40); p == w {
			t.Fatalf("禁用添加格中心应因禁用淡化而变化：(40,40)=%+v", p)
		}
		// 坐标点击与读屏名点击都不触发 Source / OnChange。
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		_ = tt.Click(DefaultLocale().ImageUploaderAdd)
		tt.Frame()
		if sourceCalls != 0 || changes != 0 || len(items.Get()) != 0 {
			t.Fatalf("禁用添加格点击不应触发：source=%d change=%d items=%d", sourceCalls, changes, len(items.Get()))
		}
		// Tab 跳过：空列表下没有其它可聚焦项，多次 Tab 也不应聚焦添加格。
		for i := 0; i < 4; i++ {
			tt.Key(0, ui.KeyTab)
			if tt.Focused(DefaultLocale().ImageUploaderAdd) {
				t.Fatalf("Tab 第 %d 次不应聚焦禁用的添加格", i+1)
			}
		}
		// 显式 false 与未传默认逐字节一致且添加可用。
		offItems := uploaderActionsSignal()
		offSource := 0
		off := uploaderActionsTT(t, offItems, 200, 100,
			ImageUploaderDisableUpload(false),
			ImageUploaderSource(func(pick func(string)) {
				offSource++
				pick("ok.jpg")
			}),
		)
		if !bytes.Equal(def.Image().Pix, off.Image().Pix) {
			t.Fatal("ImageUploaderDisableUpload(false) 应与未传默认整图一致")
		}
		if info, ok := off.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok || info.Disabled || !info.Focusable {
			t.Fatalf("DisableUpload(false) 添加格应可用：%+v", info)
		}
		if err := off.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add with DisableUpload(false): %v", err)
		}
		off.Frame()
		if offSource != 1 || len(offItems.Get()) != 1 || offItems.Get()[0].URL != "ok.jpg" {
			t.Fatalf("DisableUpload(false) 添加仍应触发 Source 并加入：source=%d items=%+v", offSource, offItems.Get())
		}
	})

	t.Run("selected preview retry delete still work and tab skips add", func(t *testing.T) {
		items := uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: uploaderActionsSVG},
			ImageUploadItem{ID: "b", URL: uploaderActionsSVG, Failed: true},
		)
		preview, retried, removed, changed := 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 300, 100,
			ImageUploaderDisableUpload(true),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retried++ }),
			ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		)
		addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !addInfo.Disabled || addInfo.Focusable {
			t.Fatalf("已有图时添加格仍应禁用状态：%+v ok=%v", addInfo, ok)
		}
		// 可聚焦按钮只有预览×2 + 重试×1 + 删除×2；添加格不计入 Tab。
		focusables := 0
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleButton && a.Focusable {
				focusables++
			}
		}
		if focusables != 5 {
			t.Fatalf("DisableUpload 下可聚焦按钮应仍为 5（预览2/重试1/删除2），got=%d", focusables)
		}
		// 无预览/重试回调的删除/焦点语义不变；添加格禁用不影响已选格命中。
		tt.ClickAt(ui.Point{X: 20, Y: 40})  // a 预览
		tt.ClickAt(ui.Point{X: 102, Y: 40}) // b 预览（重试 x117..148 左侧）
		tt.ClickAt(ui.Point{X: 132, Y: 40}) // b 重试
		tt.ClickAt(ui.Point{X: 165, Y: 7})  // b 删除角标
		tt.Frame()
		if preview != 2 || retried != 1 || removed != 1 || changed != 0 {
			t.Fatalf("禁用添加后已选图操作应照旧：preview=%d retry=%d remove=%d change=%d", preview, retried, removed, changed)
		}
		for i := 0; i < 8; i++ {
			tt.Key(0, ui.KeyTab)
			if tt.Focused(DefaultLocale().ImageUploaderAdd) {
				t.Fatalf("Tab 第 %d 次聚焦了禁用添加格", i+1)
			}
		}
		if err := tt.Focus(uploaderActionsPreviewName(0)); err != nil {
			t.Fatalf("focus preview while add disabled: %v", err)
		}
		tt.KeyPress(0, ui.KeyEnter)
		tt.KeyRelease(0, ui.KeyEnter)
		if preview != 3 || retried != 1 || removed != 1 {
			t.Fatalf("禁用添加后预览键盘激活应正常：preview=%d retry=%d remove=%d", preview, retried, removed)
		}
	})
}

// TestUIUXMobileImageUploaderDisableUploadCombines DisableUpload 与 ShowUpload /
// MaxCount 的组合：ShowUpload(false) 直接不渲染（像素与仅隐藏一致）；MaxCount(0)
// 时添加格仍被禁用；满额时本来就不渲染添加格。
func TestUIUXMobileImageUploaderDisableUploadCombines(t *testing.T) {
	t.Run("showUpload false hides add even when disabled", func(t *testing.T) {
		off := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100, ImageUploaderShowUpload(false))
		offDis := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100,
			ImageUploaderShowUpload(false), ImageUploaderDisableUpload(true))
		if !bytes.Equal(off.Image().Pix, offDis.Image().Pix) {
			t.Fatal("ShowUpload(false)+DisableUpload(true) 应与仅 ShowUpload(false) 整图一致")
		}
		if !reflect.DeepEqual(off.AccessAll(), offDis.AccessAll()) {
			t.Fatal("ShowUpload(false)+DisableUpload(true) 不应改变可访问树")
		}
		if _, ok := offDis.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("ShowUpload(false) 时不应渲染添加格（即使 DisableUpload）")
		}
	})

	t.Run("maxCount 0 unlimited add still disabled", func(t *testing.T) {
		items := uploaderActionsSignal()
		source, changes := 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderMaxCount(0), ImageUploaderDisableUpload(true),
			ImageUploaderSource(func(pick func(string)) {
				source++
				pick("x.jpg")
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		)
		addInfo, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !addInfo.Disabled || addInfo.Focusable {
			t.Fatalf("MaxCount(0)+DisableUpload(true) 添加格应显示但禁用：%+v ok=%v", addInfo, ok)
		}
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.Frame()
		if source != 0 || changes != 0 || len(items.Get()) != 0 {
			t.Fatalf("MaxCount(0)+DisableUpload(true) 点击添加不应触发：source=%d change=%d items=%d", source, changes, len(items.Get()))
		}
		// 外部加入 1 张后，不限模式仍显示禁用的添加格（index 1: x92,y0）。
		items.Set([]ImageUploadItem{{ID: "a", URL: uploaderActionsSVG}})
		tt.Frame()
		addInfo, ok = tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !addInfo.Disabled || addInfo.Focusable || addInfo.Bounds != (ui.Rect{X: 92, Y: 0, W: 80, H: 80}) {
			t.Fatalf("MaxCount(0)+Disable 后仍应显示禁用添加格于 {92 0 80 80}：%+v ok=%v", addInfo, ok)
		}
	})

	t.Run("maxCount full hides add regardless of disabled", func(t *testing.T) {
		items := uploaderActionsSignal(uploaderRemainingItems(2)...)
		tt := uploaderActionsTT(t, items, 220, 100, ImageUploaderMaxCount(2), ImageUploaderDisableUpload(true))
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
			t.Fatal("满 MaxCount(2) 时即使 DisableUpload 也不应渲染添加格")
		}
	})
}

// TestUIUXMobileImageUploaderBeforeAddRejectAllow BeforeAdd 返回 false 时：
// 不加入、不调 OnChange / OnRemove / OnCountExceed、不占 maxCount 名额（添加格
// 保留）；返回 true 时正常加入。候选 item 为 {ID:url, URL:url}（bool 均 false），
// 回调参数是副本，回调内改写不影响入列值。
func TestUIUXMobileImageUploaderBeforeAddRejectAllow(t *testing.T) {
	items := uploaderActionsSignal()
	urls := []string{"reject.jpg", "allow.jpg"}
	var seen []ImageUploadItem
	changes, removed, exceeds := 0, 0, 0
	var last []ImageUploadItem
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderMaxCount(1),
		ImageUploaderSource(func(pick func(string)) {
			if len(urls) == 0 {
				t.Error("unexpected extra Source call")
				return
			}
			u := urls[0]
			urls = urls[1:]
			pick(u)
		}),
		ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
			seen = append(seen, item)
			id := item.ID
			// 回调参数是副本：改写不应影响候选/已存 item。
			item.ID = "mutated"
			item.URL = "mutated"
			item.Uploading = true
			item.Failed = true
			return id == "allow.jpg"
		}),
		ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
		ImageUploaderOnChange(func(list []ImageUploadItem) {
			changes++
			last = list
		}),
		ImageUploaderOnCountExceed(func(int) { exceeds++ }),
	)

	// 1) reject：不加入、不回调、不占名额。
	if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
		t.Fatalf("click add (reject): %v", err)
	}
	tt.Frame()
	if len(seen) != 1 || seen[0] != (ImageUploadItem{ID: "reject.jpg", URL: "reject.jpg"}) {
		t.Fatalf("BeforeAdd 候选 item 应为 {ID:reject.jpg URL:reject.jpg 其余 false}，got=%+v", seen)
	}
	if len(items.Get()) != 0 || changes != 0 || removed != 0 || exceeds != 0 {
		t.Fatalf("BeforeAdd=false 不应加入或回调：items=%d change=%d remove=%d exceed=%d", len(items.Get()), changes, removed, exceeds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); !ok {
		t.Fatal("被 BeforeAdd 拒绝的结果不占 maxCount 名额，添加格应保留")
	}

	// 2) allow：加入候选值（不是回调内改写后的值），OnChange 一次。
	if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
		t.Fatalf("click add (allow): %v", err)
	}
	tt.Frame()
	if len(seen) != 2 || seen[1] != (ImageUploadItem{ID: "allow.jpg", URL: "allow.jpg"}) {
		t.Fatalf("第 2 次 BeforeAdd 候选应为 allow.jpg，got=%+v", seen)
	}
	want := ImageUploadItem{ID: "allow.jpg", URL: "allow.jpg"}
	got := items.Get()
	if len(got) != 1 || got[0] != want {
		t.Fatalf("允许项应加入为 %+v，got=%+v", want, got)
	}
	if changes != 1 || len(last) != 1 || last[0] != want || removed != 0 || exceeds != 0 {
		t.Fatalf("允许项：change=%d last=%+v remove=%d exceed=%d", changes, last, removed, exceeds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("达到 MaxCount=1 后添加格应消失")
	}
}

// TestUIUXMobileImageUploaderBeforeAddLateBeforeCapOrder 满额时迟到的结果顺序：
// 先 BeforeAdd，再检查上限。BeforeAdd=false 时即使已满也不触发 OnCountExceed；
// BeforeAdd=true 后才 OnCountExceed(1)，且不加入/不 OnChange。
func TestUIUXMobileImageUploaderBeforeAddLateBeforeCapOrder(t *testing.T) {
	items := uploaderActionsSignal()
	var picks []func(string)
	var trace []string
	allow := false
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderMaxCount(1),
		ImageUploaderSource(func(pick func(string)) { picks = append(picks, pick) }),
		ImageUploaderBeforeAdd(func(item ImageUploadItem) bool {
			trace = append(trace, "before:"+item.ID)
			return allow
		}),
		ImageUploaderOnCountExceed(func(n int) {
			trace = append(trace, fmt.Sprintf("exceed:%d", n))
		}),
		ImageUploaderOnChange(func([]ImageUploadItem) { trace = append(trace, "change") }),
	)
	// 空列表时点击两次，捕获两个 source 回调后再交付（模拟异步迟到）。
	for i := 0; i < 2; i++ {
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add %d: %v", i+1, err)
		}
	}
	if len(picks) != 2 {
		t.Fatalf("应捕获 2 个 source 回调，got=%d", len(picks))
	}
	// 交付前应用把列表设为满额（maxCount=1）→ 添加格隐藏。
	items.Set([]ImageUploadItem{{ID: "full", URL: uploaderActionsSVG}})
	tt.Frame()

	// 迟到 1：BeforeAdd=false → 不触发 OnCountExceed（不误报超限）。
	allow = false
	picks[0]("rejected.jpg")
	tt.Frame()
	if !reflect.DeepEqual(trace, []string{"before:rejected.jpg"}) {
		t.Fatalf("满额 + BeforeAdd 拒绝应只调用 BeforeAdd，不触发超限：trace=%v", trace)
	}
	if got := items.Get(); len(got) != 1 || got[0].ID != "full" {
		t.Fatalf("被拒绝的迟到项不应改动 items，got=%+v", got)
	}

	// 迟到 2：BeforeAdd=true → 再查上限 → OnCountExceed(1)，仍不加入、不 OnChange。
	trace = nil
	allow = true
	picks[1]("over.jpg")
	tt.Frame()
	if !reflect.DeepEqual(trace, []string{"before:over.jpg", "exceed:1"}) {
		t.Fatalf("满额 + BeforeAdd 放行应顺序为 before → exceed:1，got=%v", trace)
	}
	if got := items.Get(); len(got) != 1 || got[0].ID != "full" {
		t.Fatalf("超限迟到项不应改动 items，got=%+v", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd); ok {
		t.Fatal("满额时不应出现添加格")
	}
}

// TestUIUXMobileImageUploaderBeforeAddReentrantItems BeforeAdd 中可重入修改
// items：回调里 items.Peek() 是加入前的快照，items.Set(...) 后组件重新 Peek，
// 不会用旧快照覆盖，最终为新集合 + 候选 item，OnChange 收到两格。
func TestUIUXMobileImageUploaderBeforeAddReentrantItems(t *testing.T) {
	items := uploaderActionsSignal()
	seenLen := -1
	changes := 0
	var last []ImageUploadItem
	tt := uploaderActionsTT(t, items, 300, 200,
		ImageUploaderSource(func(pick func(string)) { pick("new.jpg") }),
		ImageUploaderBeforeAdd(func(ImageUploadItem) bool {
			seenLen = len(items.Peek())
			items.Set([]ImageUploadItem{{ID: "pre", URL: "pre.jpg"}})
			return true
		}),
		ImageUploaderOnChange(func(list []ImageUploadItem) {
			changes++
			last = list
		}),
	)
	if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
		t.Fatalf("click add: %v", err)
	}
	tt.Frame()
	if seenLen != 0 {
		t.Fatalf("BeforeAdd 中 items.Peek() 应为加入前的 0 张，got=%d", seenLen)
	}
	got := items.Get()
	if len(got) != 2 || got[0].ID != "pre" || got[1].ID != "new.jpg" || got[1].URL != "new.jpg" {
		t.Fatalf("重入 items.Set 后应保留 pre 并在新快照上追加 new.jpg，got=%+v", got)
	}
	if changes != 1 || len(last) != 2 || last[0].ID != "pre" || last[1].ID != "new.jpg" {
		t.Fatalf("OnChange 应收到含重入更新的 2 格新集合：change=%d last=%+v", changes, last)
	}
}

// TestUIUXMobileImageUploaderOnDeleteVetoAndAllowedOrder OnDelete 同步否决：
// false 不改 items、不调 OnRemove / OnChange；true/未传走旧路径（只调 OnRemove
// 通知）。顺序固定 OnDelete → OnRemove，各一次；组件不替应用摘除 items，应用在
// OnRemove 中自行 items.Set（并可自行 OnChange）仍可用。
func TestUIUXMobileImageUploaderOnDeleteVetoAndAllowedOrder(t *testing.T) {
	svg := uploaderActionsSVG
	two := func() *ui.Signal[[]ImageUploadItem] {
		return uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: svg},
			ImageUploadItem{ID: "b", URL: svg},
		)
	}
	aItem := ImageUploadItem{ID: "a", URL: svg}
	bItem := ImageUploadItem{ID: "b", URL: svg}

	t.Run("false vetoes without OnRemove OnChange or item change", func(t *testing.T) {
		items := two()
		var trace []string
		var deleted []ImageUploadItem
		removed, changed := 0, 0
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(item ImageUploadItem) bool {
				trace = append(trace, "delete:"+item.ID)
				deleted = append(deleted, item)
				// 回调参数为副本：改写不应影响信号或后续 OnRemove。
				item.ID = "mutated"
				item.URL = "mutated"
				return false
			}),
			ImageUploaderOnRemove(func(item ImageUploadItem) {
				trace = append(trace, "remove:"+item.ID)
				removed++
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		)
		tt.ClickAt(ui.Point{X: 73, Y: 7}) // a 的删除角标
		tt.Frame()
		if !reflect.DeepEqual(trace, []string{"delete:a"}) {
			t.Fatalf("OnDelete=false 应只调用 OnDelete 一次，trace=%v", trace)
		}
		if removed != 0 || changed != 0 {
			t.Fatalf("否决后不应调用 OnRemove/OnChange：remove=%d change=%d", removed, changed)
		}
		got := items.Get()
		if len(got) != 2 || got[0] != aItem || got[1] != bItem {
			t.Fatalf("否决不应改 items，got=%+v", got)
		}
		if len(deleted) != 1 || deleted[0] != aItem {
			t.Fatalf("OnDelete 应收到当前 item 值副本 %+v，got=%+v", aItem, deleted)
		}
		// 另一格 b 的角标同样先询问 OnDelete，仍否决。
		trace = nil
		tt.ClickAt(ui.Point{X: 165, Y: 7})
		tt.Frame()
		if !reflect.DeepEqual(trace, []string{"delete:b"}) || removed != 0 || changed != 0 {
			t.Fatalf("b 角标否决：trace=%v remove=%d change=%d", trace, removed, changed)
		}
	})

	t.Run("true calls OnRemove once after OnDelete and keeps app-driven items", func(t *testing.T) {
		items := two()
		var trace []string
		removed, changed := 0, 0
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(item ImageUploadItem) bool {
				trace = append(trace, "delete:"+item.ID)
				return true
			}),
			ImageUploaderOnRemove(func(item ImageUploadItem) {
				trace = append(trace, "remove:"+item.ID)
				removed++
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		)
		tt.ClickAt(ui.Point{X: 73, Y: 7})
		tt.Frame()
		if !reflect.DeepEqual(trace, []string{"delete:a", "remove:a"}) {
			t.Fatalf("放行应顺序 OnDelete → OnRemove 各一次，trace=%v", trace)
		}
		if removed != 1 || changed != 0 {
			t.Fatalf("放行：remove=%d change=%d，want 1/0（旧模型不自动 OnChange）", removed, changed)
		}
		if got := items.Get(); len(got) != 2 || got[0] != aItem || got[1] != bItem {
			t.Fatalf("组件不替应用摘除 items，got=%+v", got)
		}
		// 再次激活 b：每个角标点击各 OnDelete+OnRemove 一次。
		trace = nil
		tt.ClickAt(ui.Point{X: 165, Y: 7})
		tt.Frame()
		if !reflect.DeepEqual(trace, []string{"delete:b", "remove:b"}) || removed != 2 || changed != 0 {
			t.Fatalf("b 放行：trace=%v remove=%d change=%d", trace, removed, changed)
		}
	})

	t.Run("absent OnDelete keeps old OnRemove-only behavior", func(t *testing.T) {
		items := uploaderActionsSignal(aItem)
		removed, changed := 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnRemove(func(ImageUploadItem) { removed++ }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		)
		if err := tt.Click(DefaultLocale().ImageUploaderDelete); err != nil {
			t.Fatalf("click delete: %v", err)
		}
		tt.Frame()
		if removed != 1 || changed != 0 {
			t.Fatalf("未传 OnDelete 应保持旧行为：remove=%d change=%d，want 1/0", removed, changed)
		}
		if got := items.Get(); len(got) != 1 || got[0] != aItem {
			t.Fatalf("旧模型组件不改 items，got=%+v", got)
		}
	})

	t.Run("app updates items in OnRemove as before", func(t *testing.T) {
		items := two()
		removed, appChanges, componentChanges := 0, 0, 0
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(ImageUploadItem) bool { return true }),
			ImageUploaderOnRemove(func(item ImageUploadItem) {
				removed++
				next := make([]ImageUploadItem, 0, 1)
				for _, it := range items.Get() {
					if it.ID != item.ID {
						next = append(next, it)
					}
				}
				items.Set(next)
				appChanges++
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { componentChanges++ }),
		)
		tt.ClickAt(ui.Point{X: 73, Y: 7})
		tt.Frame()
		got := items.Get()
		if removed != 1 || appChanges != 1 || componentChanges != 0 {
			t.Fatalf("应用驱动删除：remove=%d appChange=%d componentChange=%d，want 1/1/0", removed, appChanges, componentChanges)
		}
		if len(got) != 1 || got[0] != bItem {
			t.Fatalf("应用在 OnRemove 中摘除 a 后应剩 [b]，got=%+v", got)
		}
	})
}

// TestUIUXMobileImageUploaderOnDeleteKeyboardUploadingDeletable OnDelete 的键盘/
// 上传中/预览重试/deletable 边界：Enter/Space 各激活一次，false 否决当次且下次
// 可恢复；上传中删除角标仍可用；预览/重试不调用 OnDelete；Deletable(false) 不
// 渲染角标因而不调用。
func TestUIUXMobileImageUploaderOnDeleteKeyboardUploadingDeletable(t *testing.T) {
	svg := uploaderActionsSVG
	t.Run("keyboard Enter and Space veto then allow", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg})
		allow := true
		deletes, removes, previews, changed := 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(ImageUploadItem) bool {
				deletes++
				return allow
			}),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { previews++ }),
			ImageUploaderOnChange(func([]ImageUploadItem) { changed++ }),
		)
		if err := tt.Focus(DefaultLocale().ImageUploaderDelete); err != nil {
			t.Fatalf("focus delete: %v", err)
		}
		tt.KeyPress(0, ui.KeyEnter)
		if deletes != 1 || removes != 1 {
			t.Fatalf("Enter 按下应 OnDelete+OnRemove 各一次：delete=%d remove=%d", deletes, removes)
		}
		tt.KeyRelease(0, ui.KeyEnter)
		if deletes != 1 || removes != 1 {
			t.Fatalf("Enter 释放不应重复：delete=%d remove=%d", deletes, removes)
		}
		tt.KeyPress(0, ui.KeySpace)
		if deletes != 1 || removes != 1 {
			t.Fatalf("Space 按下不应触发：delete=%d remove=%d", deletes, removes)
		}
		tt.KeyRelease(0, ui.KeySpace)
		if deletes != 2 || removes != 2 {
			t.Fatalf("Space 释放应再次 OnDelete+OnRemove：delete=%d remove=%d", deletes, removes)
		}
		// 否决：仅 OnDelete 计数，不调 OnRemove/OnChange、不动 items、下次可恢复。
		allow = false
		if err := tt.Focus(DefaultLocale().ImageUploaderDelete); err != nil {
			t.Fatalf("refocus delete: %v", err)
		}
		tt.KeyPress(0, ui.KeyEnter)
		tt.KeyRelease(0, ui.KeyEnter)
		tt.Frame()
		if deletes != 3 || removes != 2 || changed != 0 {
			t.Fatalf("Enter 否决：delete=%d remove=%d change=%d，want 3/2/0", deletes, removes, changed)
		}
		if got := items.Get(); len(got) != 1 || got[0].ID != "a" {
			t.Fatalf("否决不应改 items，got=%+v", got)
		}
		allow = true
		if err := tt.Focus(DefaultLocale().ImageUploaderDelete); err != nil {
			t.Fatalf("refocus delete after veto: %v", err)
		}
		tt.KeyPress(0, ui.KeySpace)
		tt.KeyRelease(0, ui.KeySpace)
		tt.Frame()
		if deletes != 4 || removes != 3 {
			t.Fatalf("false 只否决当次，后续允许应正常：delete=%d remove=%d，want 4/3", deletes, removes)
		}
		// 预览点击不调用 OnDelete。
		tt.ClickAt(ui.Point{X: 20, Y: 40})
		tt.Frame()
		if previews != 1 || deletes != 4 {
			t.Fatalf("预览不应调用 OnDelete：preview=%d delete=%d", previews, deletes)
		}
	})

	t.Run("preview and retry do not call OnDelete", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg, Failed: true})
		deletes, previews, retries := 0, 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(ImageUploadItem) bool {
				deletes++
				return true
			}),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { previews++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retries++ }),
		)
		tt.ClickAt(ui.Point{X: 40, Y: 40}) // 失败格中心：重试
		tt.ClickAt(ui.Point{X: 12, Y: 40}) // 重试左侧：预览
		tt.Frame()
		if previews != 1 || retries != 1 || deletes != 0 {
			t.Fatalf("预览/重试不应调用 OnDelete：preview=%d retry=%d delete=%d", previews, retries, deletes)
		}
	})

	t.Run("uploading still allows delete and ignores preview/retry", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg, Uploading: true})
		deletes, removes, previews, retries := 0, 0, 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnDelete(func(ImageUploadItem) bool {
				deletes++
				return true
			}),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { previews++ }),
			ImageUploaderOnRetry(func(int, ImageUploadItem) { retries++ }),
		)
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		if previews != 0 || retries != 0 || deletes != 0 {
			t.Fatalf("上传中格点击中心不应触发预览/重试/删除：preview=%d retry=%d delete=%d", previews, retries, deletes)
		}
		tt.ClickAt(ui.Point{X: 73, Y: 7}) // 上传中删除角标仍可点
		tt.Frame()
		if deletes != 1 || removes != 1 || previews != 0 || retries != 0 {
			t.Fatalf("上传中删除应仍可 OnDelete+OnRemove：delete=%d remove=%d preview=%d retry=%d", deletes, removes, previews, retries)
		}
	})

	t.Run("deletable false hides delete so OnDelete never called", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg})
		deletes, removes := 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderDeletable(false),
			ImageUploaderOnDelete(func(ImageUploadItem) bool {
				deletes++
				return true
			}),
			ImageUploaderOnRemove(func(ImageUploadItem) { removes++ }),
		)
		if _, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderDelete); ok {
			t.Fatal("Deletable(false) 不应暴露删除角标按钮")
		}
		tt.ClickAt(ui.Point{X: 73, Y: 7})
		tt.Frame()
		if deletes != 0 || removes != 0 {
			t.Fatalf("Deletable(false) 不应调用 OnDelete/OnRemove：delete=%d remove=%d", deletes, removes)
		}
	})
}

// TestUIUXMobileImageUploaderRenderItemReplacesImageKeepsActions RenderItem 只
// 替换最内层图片内容：自定义绿块铺满 80×80；失败红边、删除角标、预览/重试/
// 上传遮罩与焦点/边界保持；自定义节点不会截获预览/删除命中。
func TestUIUXMobileImageUploaderRenderItemReplacesImageKeepsActions(t *testing.T) {
	green := s.RGB(0, 200, 0)
	svg := uploaderActionsSVG

	t.Run("custom content replaces default image and fills the cell", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg})
		var seenIdx []int
		var seen []ImageUploadItem
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
				seenIdx = append(seenIdx, index)
				seen = append(seen, item)
				item.ID = "mutated"
				// 不显式设尺寸：组件应施加与原缩略图相同的 80×80 宽高。
				return ui.Box().Style(s.Background(green))
			}),
		)
		def := uploaderActionsTT(t, uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg}), 200, 100, ImageUploaderShowUpload(false))
		for _, pt := range [][2]int{{10, 10}, {40, 40}, {70, 70}, {75, 35}} {
			p := tt.Image().RGBAAt(pt[0], pt[1])
			if p.R != 0 || p.G != 200 || p.B != 0 || p.A != 255 {
				t.Fatalf("RenderItem 自定义绿块应铺满 80×80 格：(%d,%d)=%+v", pt[0], pt[1], p)
			}
			if q := def.Image().RGBAAt(pt[0], pt[1]); q.R == 0 && q.G == 200 && q.B == 0 {
				t.Fatalf("默认缩略图不应在 (%d,%d) 出现绿块", pt[0], pt[1])
			}
		}
		if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("RenderItem 应替换默认 Image，整图应变化")
		}
		if len(seenIdx) != 1 || seenIdx[0] != 0 || len(seen) != 1 || seen[0] != (ImageUploadItem{ID: "a", URL: svg}) {
			t.Fatalf("RenderItem 首次应以 index=0 与当前 item 副本调用一次：idx=%v items=%+v", seenIdx, seen)
		}
		if got := items.Get(); len(got) != 1 || got[0] != (ImageUploadItem{ID: "a", URL: svg}) {
			t.Fatalf("回调内改写 item 不应影响信号，got=%+v", got)
		}
	})

	t.Run("keeps action layers access focus and uploading mask", func(t *testing.T) {
		state := []ImageUploadItem{
			{ID: "a", URL: svg},
			{ID: "b", URL: svg, Failed: true},
			{ID: "c", URL: svg, Uploading: true},
		}
		newTT := func(render bool) (*ui.Tester, *ui.Signal[[]ImageUploadItem], map[string]int) {
			counts := map[string]int{}
			items := uploaderActionsSignal(state...)
			opts := []ImageUploaderOption{
				ImageUploaderShowUpload(false),
				ImageUploaderOnPreview(func(int, ImageUploadItem) { counts["preview"]++ }),
				ImageUploaderOnRetry(func(int, ImageUploadItem) { counts["retry"]++ }),
				ImageUploaderOnRemove(func(ImageUploadItem) { counts["remove"]++ }),
				ImageUploaderOnDelete(func(ImageUploadItem) bool {
					counts["delete"]++
					return true
				}),
			}
			if render {
				opts = append(opts, ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
					counts["render"]++
					return ui.Box().Style(s.Background(green))
				}))
			}
			return uploaderActionsTT(t, items, 300, 100, opts...), items, counts
		}
		control, _, _ := newTT(false)
		tt, items, counts := newTT(true)

		// 自定义内容是纯展示 Box：按钮角色/名称/边界/焦点语义应与无 RenderItem 一致。
		if !reflect.DeepEqual(control.AccessAll(), tt.AccessAll()) {
			t.Fatalf("RenderItem 不应改变可访问树：\ncontrol=%+v\nrender =%+v", control.AccessAll(), tt.AccessAll())
		}
		if counts["render"] != 3 {
			t.Fatalf("3 格应各调用 RenderItem 一次，got=%d", counts["render"])
		}
		// 正常格：透明预览层不改像素 → 整格绿。
		if p := tt.Image().RGBAAt(40, 40); p.R != 0 || p.G != 200 || p.B != 0 || p.A != 255 {
			t.Fatalf("正常格中心应显示自定义绿块，got=%+v", p)
		}
		// 失败格：旧 1px 红边保留（x92 左缘）；重试圆外（x102）仍是自定义绿。
		if p := tt.Image().RGBAAt(92, 40); p.R != 255 || p.G != 0 || p.B != 0 || p.A != 255 {
			t.Fatalf("失败格旧 1px 红边应保留在 (92,40)，got=%+v", p)
		}
		if p := tt.Image().RGBAAt(102, 40); p.R != 0 || p.G != 200 || p.B != 0 || p.A != 255 {
			t.Fatalf("失败格重试圆外的预览区域应仍显示自定义绿，got=%+v", p)
		}
		// 上传中格：遮罩仍在（文字可见、中心不是纯绿、无预览/重试按钮）。
		if !tt.HasText(DefaultLocale().ImageUploaderUploading) {
			t.Fatal("上传中遮罩文案应保留")
		}
		if p := tt.Image().RGBAAt(224, 40); p.R == 0 && p.G == 200 && p.B == 0 && p.A == 255 {
			t.Fatalf("上传中格中心不应仍是纯自定义绿（遮罩应盖在上面）：%+v", p)
		}
		uploaderActionsNoButton(t, tt, uploaderActionsPreviewName(2))
		uploaderActionsNoButton(t, tt, uploaderActionsRetryName(2))

		// 命中层级：操作层在自定义内容之上，互不误触；上传中格点击无响应。
		tt.ClickAt(ui.Point{X: 40, Y: 40})  // a 预览
		tt.ClickAt(ui.Point{X: 102, Y: 40}) // b 预览
		tt.ClickAt(ui.Point{X: 132, Y: 40}) // b 重试中心
		tt.ClickAt(ui.Point{X: 165, Y: 7})  // b 删除角标
		tt.ClickAt(ui.Point{X: 224, Y: 40}) // c 上传遮罩
		tt.Frame()
		if counts["preview"] != 2 || counts["retry"] != 1 || counts["delete"] != 1 || counts["remove"] != 1 {
			t.Fatalf("RenderItem 命中错误：preview=%d retry=%d delete=%d remove=%d", counts["preview"], counts["retry"], counts["delete"], counts["remove"])
		}
		if len(items.Get()) != 3 || items.Get()[0].ID != "a" {
			t.Fatalf("回调不应直接改 items（旧模型），got=%+v", items.Get())
		}
		if err := tt.Focus(uploaderActionsPreviewName(0)); err != nil {
			t.Fatalf("focus preview with RenderItem: %v", err)
		}
		tt.KeyPress(0, ui.KeyEnter)
		tt.KeyRelease(0, ui.KeyEnter)
		if counts["preview"] != 3 || counts["retry"] != 1 || counts["delete"] != 1 {
			t.Fatalf("RenderItem 下预览键盘激活应正常：preview=%d retry=%d delete=%d", counts["preview"], counts["retry"], counts["delete"])
		}
	})

	t.Run("custom interactive content cannot swallow preview hit", func(t *testing.T) {
		customClicks, preview := 0, 0
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg})
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderOnPreview(func(int, ImageUploadItem) { preview++ }),
			ImageUploaderRenderItem(func(int, ImageUploadItem) ui.Element {
				return ui.ButtonBase().Label("自定义格按钮").OnClick(func() { customClicks++ })
			}),
		)
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.Frame()
		if preview != 1 || customClicks != 0 {
			t.Fatalf("点击应命中上层预览透明层而非自定义内容：preview=%d custom=%d", preview, customClicks)
		}
		tt.ClickAt(ui.Point{X: 73, Y: 7})
		tt.Frame()
		if customClicks != 0 || preview != 1 {
			t.Fatalf("点击删除角标亦不应落入自定义内容：preview=%d custom=%d", preview, customClicks)
		}
	})
}

// TestUIUXMobileImageUploaderRenderItemZeroFallbackAndReactive nil/零值 Element 回退
// 默认 Image（整图/树与未传一致）；每格可独立回退；items 变化（重排/状态变化）
// 会重新调用 RenderItem，传入当前 0 基 index 与 item 副本并重建画面。
func TestUIUXMobileImageUploaderRenderItemZeroFallbackAndReactive(t *testing.T) {
	green := s.RGB(0, 200, 0)
	yellow := s.RGB(255, 220, 0)
	svg := uploaderActionsSVG
	state := []ImageUploadItem{
		{ID: "a", URL: svg},
		{ID: "b", URL: svg, Failed: true},
		{ID: "c", URL: svg, Uploading: true},
	}

	t.Run("nil and zero element fall back to default image", func(t *testing.T) {
		def := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 220)
		nilTT := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 220, ImageUploaderRenderItem(nil))
		zeroTT := uploaderActionsTT(t, uploaderActionsSignal(state...), 300, 220,
			ImageUploaderRenderItem(func(int, ImageUploadItem) ui.Element { return ui.Element{} }))
		if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) || !bytes.Equal(def.Image().Pix, zeroTT.Image().Pix) {
			t.Fatal("RenderItem(nil) / 返回零值 Element 应回退默认 Image 并与未传整图逐字节一致")
		}
		if !reflect.DeepEqual(def.AccessAll(), nilTT.AccessAll()) || !reflect.DeepEqual(def.AccessAll(), zeroTT.AccessAll()) {
			t.Fatal("RenderItem(nil) / 零值回退不应改变可访问树")
		}
	})

	t.Run("per-cell fallback when one returns zero", func(t *testing.T) {
		items := uploaderActionsSignal(ImageUploadItem{ID: "a", URL: svg}, ImageUploadItem{ID: "b", URL: svg})
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
				if index == 0 {
					return ui.Box().Style(s.Background(green))
				}
				return ui.Element{}
			}),
		)
		if p := tt.Image().RGBAAt(40, 40); p.R != 0 || p.G != 200 || p.B != 0 || p.A != 255 {
			t.Fatalf("index 0 自定义绿块应铺满，got=%+v", p)
		}
		// index 1 零值回退默认缩略图（80×40 SVG 下蓝上红 → y40 为蓝）。
		if p := tt.Image().RGBAAt(132, 40); p.R != 0 || p.G != 0 || p.B != 255 || p.A != 255 {
			t.Fatalf("index 1 零值应回退默认缩略图（蓝半部），got=%+v", p)
		}
	})

	t.Run("reactive to items changes and passes fresh index and item copy", func(t *testing.T) {
		items := uploaderActionsSignal(
			ImageUploadItem{ID: "a", URL: svg},
			ImageUploadItem{ID: "b", URL: svg},
		)
		type call struct {
			index int
			item  ImageUploadItem
		}
		var calls []call
		tt := uploaderActionsTT(t, items, 220, 100,
			ImageUploaderShowUpload(false),
			ImageUploaderRenderItem(func(index int, item ImageUploadItem) ui.Element {
				calls = append(calls, call{index: index, item: item})
				id := item.ID
				item.ID = "mutated"
				item.URL = "mutated"
				if id == "b" {
					return ui.Box().Style(s.Background(yellow))
				}
				if id == "a" {
					return ui.Box().Style(s.Background(green))
				}
				return ui.Box().Style(s.Background(green))
			}),
		)
		if len(calls) != 2 || calls[0].index != 0 || calls[0].item.ID != "a" || calls[1].index != 1 || calls[1].item.ID != "b" {
			t.Fatalf("初始两格应以 index 0=a / 1=b 各调用一次，got=%+v", calls)
		}
		if p := tt.Image().RGBAAt(20, 40); p.R != 0 || p.G != 200 || p.B != 0 {
			t.Fatalf("初始第 1 格应为绿（a），got=%+v", p)
		}
		if p := tt.Image().RGBAAt(112, 40); p.R != 255 || p.G != 220 || p.B != 0 {
			t.Fatalf("初始第 2 格应为黄（b），got=%+v", p)
		}
		if got := items.Get(); len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" || got[0].URL != svg {
			t.Fatalf("回调内改写 item 不应影响信号，got=%+v", got)
		}

		// 重排：b 前移为 index 0（黄），a 变 index 1（绿）；按新 index/item 重建。
		items.Set([]ImageUploadItem{
			{ID: "b", URL: svg},
			{ID: "a", URL: svg},
		})
		tt.Frame()
		if len(calls) != 4 || calls[2].index != 0 || calls[2].item.ID != "b" || calls[3].index != 1 || calls[3].item.ID != "a" {
			t.Fatalf("重排后应按新顺序以 index 0=b / 1=a 重新调用，got=%+v", calls)
		}
		if p := tt.Image().RGBAAt(20, 40); p.R != 255 || p.G != 220 || p.B != 0 {
			t.Fatalf("重排后第 1 格应为黄（b），got=%+v", p)
		}
		if p := tt.Image().RGBAAt(112, 40); p.R != 0 || p.G != 200 || p.B != 0 {
			t.Fatalf("重排后第 2 格应为绿（a），got=%+v", p)
		}

		// 状态变化 + 减少到 1 格（Failed=true）：再次重建；旧第 2 格移除。
		items.Set([]ImageUploadItem{{ID: "c", URL: svg, Failed: true}})
		tt.Frame()
		if len(calls) != 5 || calls[4].index != 0 || calls[4].item.ID != "c" || !calls[4].item.Failed {
			t.Fatalf("状态变化后应以 index 0/item c/Failed=true 再调用一次，got=%+v", calls)
		}
		if p := tt.Image().RGBAAt(20, 40); p.R != 0 || p.G != 200 || p.B != 0 {
			t.Fatalf("重排/状态变化后第 1 格仍应为自定义绿（c），got=%+v", p)
		}
		// 失败红边保留在左缘 (0,40)，旧第 2 格位置应回到空白（白）。
		if p := tt.Image().RGBAAt(0, 40); p.R != 255 || p.G != 0 || p.B != 0 {
			t.Fatalf("Failed 格旧 1px 红边应保留在 (0,40)，got=%+v", p)
		}
		if p := tt.Image().RGBAAt(112, 40); p.R != 255 || p.G != 255 || p.B != 255 || p.A != 255 {
			t.Fatalf("缩减到 1 格后原第 2 格位置应为空白，got=%+v", p)
		}
	})
}

// TestUIUXMobileImageUploaderUploadContent UploadContent 只替换添加格内图标：
// 外层 ButtonBase 的 Role/朗读名/80×80 命中/点击触发 Source/禁用仍由组件负责；
// nil 或零值回退默认 IconAddOutline；禁用时自定义内容随按钮禁用淡化且不可点。
func TestUIUXMobileImageUploaderUploadContent(t *testing.T) {
	green := s.RGB(0, 200, 0)

	t.Run("custom content replaces default icon and keeps button semantics", func(t *testing.T) {
		items := uploaderActionsSignal()
		sourceCalls, changes := 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderUploadContent(func() ui.Element {
				return ui.Box().Style(s.Width(32), s.Height(32), s.Background(green))
			}),
			ImageUploaderSource(func(pick func(string)) {
				sourceCalls++
				pick("x.jpg")
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		)
		def := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100)
		info, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || info.Role != ui.RoleButton || !info.Focusable || info.Disabled || info.Name != DefaultLocale().ImageUploaderAdd {
			t.Fatalf("UploadContent 外层添加按钮语义应保持：%+v ok=%v", info, ok)
		}
		if info.Bounds != (ui.Rect{X: 0, Y: 0, W: 80, H: 80}) {
			t.Fatalf("UploadContent 外层按钮命中区应为 80×80，bounds=%+v", info.Bounds)
		}
		if p := tt.Image().RGBAAt(40, 40); p.R != 0 || p.G != 200 || p.B != 0 || p.A != 255 {
			t.Fatalf("自定义添加内容中心应为绿，got=%+v", p)
		}
		if q := def.Image().RGBAAt(40, 40); q.R == 0 && q.G == 200 && q.B == 0 {
			t.Fatal("默认添加格中心不应为自定义绿")
		}
		if bytes.Equal(def.Image().Pix, tt.Image().Pix) {
			t.Fatal("UploadContent 应替换默认加号图标，整图应变化")
		}
		if err := tt.Click(DefaultLocale().ImageUploaderAdd); err != nil {
			t.Fatalf("click add with UploadContent: %v", err)
		}
		tt.Frame()
		if sourceCalls != 1 || changes != 1 {
			t.Fatalf("点击外层添加按钮仍应触发 Source 一次并 OnChange 一次：source=%d change=%d", sourceCalls, changes)
		}
		if got := items.Get(); len(got) != 1 || got[0].URL != "x.jpg" || got[0].ID != "x.jpg" {
			t.Fatalf("UploadContent 下选图仍应加入，got=%+v", got)
		}
	})

	t.Run("nil and zero return fall back to default icon", func(t *testing.T) {
		def := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100)
		nilTT := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100, ImageUploaderUploadContent(nil))
		zeroTT := uploaderActionsTT(t, uploaderActionsSignal(), 200, 100,
			ImageUploaderUploadContent(func() ui.Element { return ui.Element{} }))
		if !bytes.Equal(def.Image().Pix, nilTT.Image().Pix) || !bytes.Equal(def.Image().Pix, zeroTT.Image().Pix) {
			t.Fatal("UploadContent(nil) / 返回零值应回退默认加号图标并与未传整图逐字节一致")
		}
		if !reflect.DeepEqual(def.AccessAll(), nilTT.AccessAll()) || !reflect.DeepEqual(def.AccessAll(), zeroTT.AccessAll()) {
			t.Fatal("UploadContent(nil) / 零值回退不应改变可访问树")
		}
	})

	t.Run("disabled outer button still blocks custom content", func(t *testing.T) {
		items := uploaderActionsSignal()
		sourceCalls, changes := 0, 0
		tt := uploaderActionsTT(t, items, 200, 100,
			ImageUploaderDisableUpload(true),
			ImageUploaderUploadContent(func() ui.Element {
				return ui.Box().Style(s.Width(32), s.Height(32), s.Background(green))
			}),
			ImageUploaderSource(func(pick func(string)) {
				sourceCalls++
				pick("x.jpg")
			}),
			ImageUploaderOnChange(func([]ImageUploadItem) { changes++ }),
		)
		info, ok := tt.AccessByRole(ui.RoleButton, DefaultLocale().ImageUploaderAdd)
		if !ok || !info.Disabled || info.Focusable {
			t.Fatalf("UploadContent + DisableUpload 外层按钮应为 Disabled/不可聚焦：%+v ok=%v", info, ok)
		}
		if p := tt.Image().RGBAAt(40, 40); p.R == 0 && p.G == 200 && p.B == 0 && p.A == 255 {
			t.Fatalf("禁用时自定义内容应随外层按钮禁用淡化，不应仍是纯绿：%+v", p)
		}
		tt.ClickAt(ui.Point{X: 40, Y: 40})
		tt.Frame()
		if sourceCalls != 0 || changes != 0 || len(items.Get()) != 0 {
			t.Fatalf("禁用时自定义内容点击不应触发 Source/OnChange：source=%d change=%d items=%d", sourceCalls, changes, len(items.Get()))
		}
	})
}

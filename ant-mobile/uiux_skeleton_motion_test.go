package antmobile

import (
	"bytes"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// uiuxSkeletonCentroid 扫描一个 Skeleton 占位块的中行，按“比底色更暗”的
// 像素权重求高亮带重心。底色 rgba(190,190,190,.2) 叠白≈242，高光渐变
// rgba(129,129,129,.24) 让重心随 background-position 扫动而移动。
func uiuxSkeletonCentroid(tt *ui.Tester, r ui.Rect) (float32, int) {
	img := tt.Image()
	sumW, sumX := float32(0), float32(0)
	n := 0
	for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
		w := float32(242) - float32(img.RGBAAt(x, int(r.Y+r.H/2)).R)
		if w < 0 {
			w = 0
		}
		if w > 0 {
			n++
		}
		sumW += w
		sumX += w * float32(x)
	}
	if sumW == 0 {
		return -1, 0
	}
	return sumX / sumW, n
}

// uiuxSkeletonCentroidAt 按 skeleton.go 的扫光几何预测相位 phase 下高光
// 像素重心：bandW=.8W，渐变条中心随相位从 -0.4W 移到 1.6W，三角透明度
// 裁剪到块内。只用于把像素轨迹换算为相位是否按 ease 运行。
func uiuxSkeletonCentroidAt(phase float32, r ui.Rect) (float32, bool) {
	bandW := r.W * 0.8
	bx := r.X - bandW + phase*2*r.W
	sumW, sumX := float32(0), float32(0)
	for x := int(r.X) + 2; x < int(r.X+r.W)-2; x++ {
		u := (float32(x) + 0.5 - bx) / bandW
		alpha := float32(0)
		if u > 0 && u < 1 {
			if u <= 0.5 {
				alpha = 0.24 * (u / 0.5)
			} else {
				alpha = 0.24 * ((1 - u) / 0.5)
			}
		}
		w := 113 * alpha // 底色242-高亮色129
		sumW += w
		sumX += w * float32(x)
	}
	if sumW == 0 {
		return 0, false
	}
	return sumX / sumW, true
}

func uiuxSkeletonRender(t *testing.T) (*ui.Tester, ui.Element, *ui.Context) {
	t.Helper()
	var block ui.Element
	var clock *ui.Context
	tt := ui.NewTester(func() {
		Apply(Light())
		clock = ui.Current()
		ui.Box().Style(s.Width(260), s.Padding(12)).Children(func() {
			block = skeletonBlock(100, 18, true)
		})
	}, 300, 100)
	return tt, block, clock
}

// TestUIUXMobileSkeletonMotionEasing 对齐 antd-mobile skeleton.css:14
// `animation: adm-skeleton-loading 1.4s ease infinite`。ease 作用于每个
// 1.4s 周期，本地原先直接把取模相位当线性时间推进扫光；现先经
// easeCSS(.25,.1,.25,1) 再映射 background-position。测试在实测像素重心
// 上同时比对 ease 与旧线性两种几何预测，离开色块的帧不纳入误差。
func TestUIUXMobileSkeletonMotionEasing(t *testing.T) {
	tt, block, clock := uiuxSkeletonRender(t)
	defer tt.Close()
	var maxErrEase, maxErrLinear float64
	easeN, linearN := 0, 0
	for i := 0; i < 25; i++ {
		b := block.Bounds()
		raw := float32(clock.Now().UnixMilli()%1400) / 1400
		cx, pixels := uiuxSkeletonCentroid(tt, b)
		if pixels > 0 {
			if pred, ok := uiuxSkeletonCentroidAt(easeCSS(raw), b); ok {
				maxErrEase = math.Max(maxErrEase, math.Abs(float64(cx-pred)))
				easeN++
			}
			if pred, ok := uiuxSkeletonCentroidAt(raw, b); ok {
				maxErrLinear = math.Max(maxErrLinear, math.Abs(float64(cx-pred)))
				linearN++
			}
		}
		tt.Advance(65 * time.Millisecond)
	}
	if easeN < 8 || linearN < 8 {
		t.Fatalf("采样覆盖不足: ease=%d linear=%d", easeN, linearN)
	}
	if maxErrEase > 0.6 {
		t.Fatalf("Skeleton 扫光未逐段按 CSS ease 推进: 最大偏差 %.2fpx", maxErrEase)
	}
	if maxErrLinear < 50 {
		t.Fatalf("回归未能区分旧线性轨迹: maxErrLinear=%.2fpx", maxErrLinear)
	}
	t.Logf("samples ease=%d linear=%d maxErrEase=%.2fpx oldLinearErr=%.2fpx", easeN, linearN, maxErrEase, maxErrLinear)
}

// TestUIUXMobileSkeletonMotionPeriod 保持 1.4s 整周期与 ReduceMotion 静止。
func TestUIUXMobileSkeletonMotionPeriod(t *testing.T) {
	tt, _, clock := uiuxSkeletonRender(t)
	defer tt.Close()
	firstAt := clock.Now()
	first := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(1384 * time.Millisecond)
	if dt := clock.Now().Sub(firstAt); dt != 1400*time.Millisecond {
		t.Fatalf("虚拟时钟整周期采样偏移=%v want1.4s", dt)
	}
	if !bytes.Equal(first, tt.Image().Pix) {
		t.Error("Skeleton 扫光在1.4秒整周期后应逐字节回到初态")
	}

	tt.SetReduceMotion(true)
	tt.Frame()
	still := append([]byte(nil), tt.Image().Pix...)
	tt.Advance(350 * time.Millisecond)
	if !bytes.Equal(still, tt.Image().Pix) {
		t.Error("ReduceMotion 下 Skeleton 应保持静态底色")
	}
}

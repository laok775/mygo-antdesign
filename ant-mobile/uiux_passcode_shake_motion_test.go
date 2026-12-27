package antmobile

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var uiuxPasscodeShakeAtMS = []float64{0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
var uiuxPasscodeShakeAtValue = []float32{0, -4, 5, -1, 8, 0, -8, 1, -5, 4, 0}

func uiuxPasscodeShakeOffset(t time.Duration, ease bool) float32 {
	ms := float64((t % (100 * time.Millisecond)) / time.Millisecond)
	for i := 0; i+1 < len(uiuxPasscodeShakeAtMS); i++ {
		a, b := uiuxPasscodeShakeAtMS[i], uiuxPasscodeShakeAtMS[i+1]
		if ms < a || ms > b {
			continue
		}
		u := float32((ms - a) / (b - a))
		if ease {
			u = easeInOutCSS(u)
		}
		return uiuxPasscodeShakeAtValue[i] + (uiuxPasscodeShakeAtValue[i+1]-uiuxPasscodeShakeAtValue[i])*u
	}
	return 0
}

// TestUIUXMobilePasscodeShakeEasing 对齐 antd-mobile passcode-input.css:
// `animation:100ms ease-in-out 0s 3 normal adm-shake-horizontal`。位移
// 关键帧(10ms步进，值0,-4,5,-1,8,0,-8,1,-5,4,0)本地原本全部nil Ease→
// MyGo按Linear逐段插值；CSS的animation-timing-function会作用于每两个
// keyframe之间，故每个到达帧都要Ease=easeInOutCSS(.42,0,.58,1)。
// 用Tester虚拟时钟记录outer的真实Pose X；期望值按同一个CSS曲线逐段
// 计算并验证重复3轮到300ms结束。旧线性在采样点最大误差>1px。
func TestUIUXMobilePasscodeShakeEasing(t *testing.T) {
	code := ui.NewSignal("123")
	var outer ui.Element
	var c *ui.Context
	var origin time.Time
	tt := ui.NewTester(func() {
		Apply(Light())
		c = ui.Current()
		origin = c.Now()
		ui.Column().Style(s.Padding(24)).Children(func() {
			outer = PasscodeInput(code, PasscodeLength(6), PasscodeError(true))
		})
	}, 300, 120)
	defer tt.Close()
	type sample struct {
		t time.Duration
		x float32
	}
	var samples []sample
	for i := 0; i < 40; i++ {
		if !tt.Animating() {
			break
		}
		samples = append(samples, sample{t: c.Now().Sub(origin), x: outer.Bounds().X})
		tt.Frame()
	}
	if tt.Animating() {
		t.Fatal("PasscodeInput错误抖动未在300ms三次内结束")
	}
	stop := c.Now().Sub(origin)
	if stop < 300*time.Millisecond || stop > 340*time.Millisecond {
		t.Fatalf("3次×100ms抖动应在300ms附近结束: stop=%v samples=%d", stop, len(samples))
	}
	if len(samples) < 15 {
		t.Fatalf("抖动采样帧太少: %d", len(samples))
	}
	base := outer.Bounds().X
	maxErrEase, maxErrLinear := float64(0), float64(0)
	for _, sm := range samples {
		got := sm.x - base
		errEase := math.Abs(float64(got - uiuxPasscodeShakeOffset(sm.t, true)))
		errLinear := math.Abs(float64(got - uiuxPasscodeShakeOffset(sm.t, false)))
		if errEase > maxErrEase {
			maxErrEase = errEase
		}
		if errLinear > maxErrLinear {
			maxErrLinear = errLinear
		}
	}
	if maxErrEase > 0.12 {
		t.Fatalf("错误抖动未逐段按CSS ease-in-out运行: 最大偏差%.3fpx", maxErrEase)
	}
	if maxErrLinear < 0.5 {
		t.Fatalf("曲线回归未能区分旧Linear基线: maxErrLinear=%.3fpx", maxErrLinear)
	}
	t.Logf("stop=%v samples=%d baseX=%.2f maxErrEase=%.3fpx oldLinearErr=%.3fpx", stop, len(samples), base, maxErrEase, maxErrLinear)
}

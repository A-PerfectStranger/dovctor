package system

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/A-PerfectStranger/dovctor/internal/model"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

func Inspect(ctx context.Context) []model.Result {
	osResult := model.Result{ID: "system.os", Category: "SYSTEM", Name: "Operating system", Status: model.Pass, Detail: runtime.GOOS + " / " + runtime.GOARCH}
	if info, err := host.InfoWithContext(ctx); err == nil {
		osResult.Detail = strings.TrimSpace(info.Platform+" "+info.PlatformVersion) + " / " + runtime.GOARCH
	}
	ram := model.Result{ID: "system.memory", Category: "SYSTEM", Name: "Memory", Status: model.Warn, Detail: "Unable to read system memory"}
	if info, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		ram.Status = model.Pass
		ram.Detail = fmt.Sprintf("%.1f GB RAM", float64(info.Total)/(1<<30))
	}
	return []model.Result{osResult, ram}
}

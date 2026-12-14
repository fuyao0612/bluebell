// Package snowflake 封装 Sonyflake，为业务记录生成唯一 ID。
package snowflake

import (
	"fmt"
	"github.com/sony/sonyflake"
	"time"
)

var (
	// 应用启动时创建生成器，后续由请求处理流程共享。
	sonyFlake *sonyflake.Sonyflake
	// 部署多个实例时，机器编号用来区分各实例生成的 ID。
	sonyMachineID uint16
)

// getMachineID 是 Sonyflake 初始化时读取机器编号的回调。
func getMachineID() (uint16, error) {
	return sonyMachineID, nil
}

// Init 读取起始日期和机器编号，创建应用共享的 ID 生成器。
func Init(startTime string, machineId uint16) (err error) {
	sonyMachineID = machineId
	var st time.Time
	// Go 用参考日期 2006-01-02 表示年、月、日的解析格式。
	st, err = time.Parse("2006-01-02", startTime)
	if err != nil {
		return err
	}
	// 起始时间用于计算 ID 的时间部分，机器编号由回调提供。
	settings := sonyflake.Settings{
		StartTime: st,
		MachineID: getMachineID,
	}
	sonyFlake = sonyflake.NewSonyflake(settings)
	return
}

// GenID 从共享生成器获取一个 ID，并通过 error 报告失败。
func GenID() (int64, error) {
	// 启动时须先调用 Init，否则没有可用的生成器。
	if sonyFlake == nil {
		return 0, fmt.Errorf("sony flake not inited")
	}
	id, err := sonyFlake.NextID()
	if err != nil {
		return 0, err
	}
	// Sonyflake 的 ID 最多占 63 位，转换后仍在 int64 的范围内。
	return int64(id), nil
}

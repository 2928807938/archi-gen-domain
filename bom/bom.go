// Package bom (Bill of Materials) 用于统一管理项目中所有模块的依赖版本
// 这个包不包含任何实现代码，仅用于版本管理
package bom

import (
	_ "github.com/cloudwego/hertz/pkg/app/server"
	_ "github.com/cloudwego/kitex/pkg/klog"
	_ "github.com/google/uuid"
	_ "gorm.io/driver/mysql"
	_ "gorm.io/gorm"
)

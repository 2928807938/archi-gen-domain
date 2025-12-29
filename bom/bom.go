// Package bom (Bill of Materials) 用于统一管理项目中所有模块的依赖版本
// 这个包不包含任何实现代码，仅用于版本管理
package bom

import (
	_ "github.com/gin-gonic/gin"
	_ "github.com/google/uuid"
	_ "gorm.io/driver/mysql"
	_ "gorm.io/gorm"
)

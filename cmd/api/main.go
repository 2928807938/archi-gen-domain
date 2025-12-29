package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	userHttp "github.com/yourname/archi-gen-domain/api/user-api/http"
	userAppService "github.com/yourname/archi-gen-domain/api/user-api/service"
	domainService "github.com/yourname/archi-gen-domain/user/domain/service"
	"github.com/yourname/archi-gen-domain/user/infrastructure/repository"
)

func main() {
	// 初始化数据库连接
	db, err := initDB()
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// 依赖注入：从底层到上层
	// 1. 仓储层（基础设施）
	userRepo := repository.NewUserRepository(db)

	// 2. 领域服务层
	userDomainSvc := domainService.NewUserDomainService(userRepo)

	// 3. 应用服务层
	userAppSvc := userAppService.NewUserAppService(userDomainSvc)

	// 4. HTTP处理器
	userHandler := userHttp.NewUserHandler(userAppSvc)

	// 初始化Gin引擎
	r := gin.Default()

	// 注册路由
	userHandler.RegisterRoutes(r)

	// 启动服务
	log.Println("服务器启动在 :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("failed to start server:", err)
	}
}

// initDB 初始化数据库连接
func initDB() (*gorm.DB, error) {
	// 这里使用MySQL作为示例，实际使用时需要配置真实的DSN
	dsn := "user:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	// if err := db.AutoMigrate(&infraEntity.UserPO{}); err != nil {
	// 	return nil, err
	// }

	return db, nil
}

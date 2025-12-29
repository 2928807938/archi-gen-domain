module github.com/yourname/archi-gen-domain/cmd/api

go 1.24.11

require (
	github.com/cloudwego/hertz v0.9.3
	github.com/yourname/archi-gen-domain/api/user-api v0.0.0
	github.com/yourname/archi-gen-domain/user/domain v0.0.0
	github.com/yourname/archi-gen-domain/user/infrastructure v0.0.0
	gorm.io/driver/mysql v1.6.0
	gorm.io/gorm v1.31.1
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/bytedance/go-tagexpr/v2 v2.9.2 // indirect
	github.com/bytedance/gopkg v0.1.1 // indirect
	github.com/bytedance/sonic v1.14.0 // indirect
	github.com/bytedance/sonic/loader v0.3.0 // indirect
	github.com/cloudwego/base64x v0.1.6 // indirect
	github.com/cloudwego/netpoll v0.6.4 // indirect
	github.com/fsnotify/fsnotify v1.5.4 // indirect
	github.com/go-sql-driver/mysql v1.8.1 // indirect
	github.com/golang/protobuf v1.5.2 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/henrylee2cn/ameda v1.4.10 // indirect
	github.com/henrylee2cn/goutil v0.0.0-20210127050712-89660552f6f8 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/klauspost/cpuid/v2 v2.3.0 // indirect
	github.com/nyaruka/phonenumbers v1.0.55 // indirect
	github.com/tidwall/gjson v1.17.3 // indirect
	github.com/tidwall/match v1.1.1 // indirect
	github.com/tidwall/pretty v1.2.0 // indirect
	github.com/twitchyliquid64/golang-asm v0.15.1 // indirect
	github.com/yourname/archi-gen-domain/share v0.0.0 // indirect
	golang.org/x/arch v0.20.0 // indirect
	golang.org/x/sys v0.35.0 // indirect
	golang.org/x/text v0.27.0 // indirect
	google.golang.org/protobuf v1.36.9 // indirect
)

replace github.com/yourname/archi-gen-domain/bom => ../../bom

replace github.com/yourname/archi-gen-domain/share => ../../share

replace github.com/yourname/archi-gen-domain/api => ../../api

replace github.com/yourname/archi-gen-domain/api/user-api => ../../api/user-api

replace github.com/yourname/archi-gen-domain/user => ../../user

replace github.com/yourname/archi-gen-domain/user/domain => ../../user/domain

replace github.com/yourname/archi-gen-domain/user/infrastructure => ../../user/infrastructure

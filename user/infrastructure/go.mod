module github.com/yourname/archi-gen-domain/user/infrastructure

go 1.24.11

require (
	github.com/yourname/archi-gen-domain/user/domain v0.0.0
	gorm.io/gorm v1.31.1
)

require (
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/text v0.27.0 // indirect
)

replace github.com/yourname/archi-gen-domain/bom => ../../bom

replace github.com/yourname/archi-gen-domain/user/domain => ../domain

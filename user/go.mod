module github.com/yourname/archi-gen-domain/user

go 1.24.11

replace (
	github.com/yourname/archi-gen-domain/bom => ../bom
	github.com/yourname/archi-gen-domain/user/domain => ./domain
	github.com/yourname/archi-gen-domain/user/infrastructure => ./infrastructure
)

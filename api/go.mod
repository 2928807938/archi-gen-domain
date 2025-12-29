module github.com/yourname/archi-gen-domain/api

go 1.24.11

replace (
	github.com/yourname/archi-gen-domain/api/user-api => ./user-api
	github.com/yourname/archi-gen-domain/bom => ../bom
)

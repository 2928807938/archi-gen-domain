module github.com/yourname/archi-gen-domain/api

go 1.24.11

require (
	github.com/yourname/archi-gen-domain/api/user-api v0.0.0
)

replace (
	github.com/yourname/archi-gen-domain/bom => ../bom
	github.com/yourname/archi-gen-domain/api/user-api => ./user-api
)

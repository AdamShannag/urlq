module github.com/AdamShannag/urlq/adapters/urlqgoqu

go 1.27

toolchain go1.27.4

require (
	github.com/AdamShannag/urlq v0.1.1
	github.com/doug-martin/goqu/v9 v9.27.0
)

require github.com/go-sql-driver/mysql v1.11.0 // indirect

replace github.com/AdamShannag/urlq => ../..

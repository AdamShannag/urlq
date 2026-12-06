module github.com/AdamShannag/urlq/adapters/urlqjet

go 1.27

toolchain go1.27.4

require (
	github.com/AdamShannag/urlq v0.1.1
	github.com/go-jet/jet/v2 v2.16.1
)

require (
	github.com/google/uuid v1.6.0 // indirect
	github.com/lib/pq v1.12.3 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

replace github.com/AdamShannag/urlq => ../..

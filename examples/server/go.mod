module github.com/AdamShannag/urlq/examples/server

go 1.27

replace (
	github.com/AdamShannag/urlq => ../..
	github.com/AdamShannag/urlq/adapters/urlqbob => ../../adapters/urlqbob
	github.com/AdamShannag/urlq/adapters/urlqgoqu => ../../adapters/urlqgoqu
	github.com/AdamShannag/urlq/adapters/urlqjet => ../../adapters/urlqjet
)

require (
	github.com/AdamShannag/urlq v0.3.0
	github.com/AdamShannag/urlq/adapters/urlqbob v0.0.0
	github.com/AdamShannag/urlq/adapters/urlqgoqu v0.0.0
	github.com/AdamShannag/urlq/adapters/urlqjet v0.0.0
	github.com/doug-martin/goqu/v9 v9.27.0
	github.com/go-jet/jet/v2 v2.16.1
	github.com/jackc/pgx/v5 v5.13.0
	github.com/stephenafamo/bob v0.51.0
)

require (
	github.com/aarondl/opt v0.0.0-20250607033636-982744e1bd65 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.4 // indirect
	github.com/lib/pq v1.12.3 // indirect
	github.com/qdm12/reprint v0.0.0-20200326205758-722754a53494 // indirect
	github.com/stephenafamo/scan v0.9.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

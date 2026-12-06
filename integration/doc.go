// Package integration runs urlq against real databases, every adapter and
// several HTTP frameworks. It has no library code; see the _test.go files.
//
// The tests start PostgreSQL and MySQL with testcontainers, so they need
// Docker. SQLite runs in process. Override the images with
// URLQ_POSTGRES_IMAGE and URLQ_MYSQL_IMAGE.
//
//	cd integration && go test ./...
package integration

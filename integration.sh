set -e
go run . -search testdata -pkg tmp
cp integration_test.go.bak tmp/integration_test.go
go test ./...

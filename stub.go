package g

import _ "embed"

//go:embed cmd/migrate/main.go.stub
var MigrateMainStub []byte

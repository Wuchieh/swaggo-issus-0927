//go:generate swag fmt
//go:generate swag init -d internal/server/api/v2/frontend -g swag.go --parseDependency --parseInternal --requiredByDefault --md ./api_markdown/v2/frontend --output ./docs/v2/frontend --instanceName docsV2Frontend
package main

import (
	"log"
	"swaggo-issus/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}

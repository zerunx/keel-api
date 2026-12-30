package main

import (
	bootstrap "keel-api/bootstarp"
	_ "keel-api/internal/ent/runtime"
)

func main() {
	bootstrap.Boot()
}

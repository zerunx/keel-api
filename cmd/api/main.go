package main

import (
	bootstrap "nova-api/bootstarp"
	_ "nova-api/internal/ent/runtime"
)

func main() {
	bootstrap.Boot()
}

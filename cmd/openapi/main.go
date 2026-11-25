/*
 * Copyright (c) 2026 Brandon Miller-Mumford.
 * Licensed under the MIT License; see LICENSE.
 */

// Command openapi writes the OpenAPI document of every contract method a
// google.api.http rule maps, from the contracts this module compiles:
//
//	go run ./cmd/openapi [out]
//
// out defaults to openapi/contracts.openapi.json, the committed document the
// openapi package's test holds to what this command writes. Each rule the
// document leaves out is printed with its reason, as the document's
// x-orbtr-unstated lists it.
package main

import (
	"fmt"
	"os"

	"github.com/bbmumford/contracts/openapi"
)

func main() {
	out := "openapi/contracts.openapi.json"
	if len(os.Args) > 1 {
		out = os.Args[1]
	}
	doc, unstated, err := openapi.Document(openapi.ContractsInfo, openapi.Contracts())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, u := range unstated {
		fmt.Fprintf(os.Stderr, "left out %s: %s\n", u.Method, u.Reason)
	}
	if err := os.WriteFile(out, doc, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

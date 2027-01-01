//go:build !unit && !functional

package coreapi_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpicontract"
)

// schema has the keywords that the schemas of the Core API use, and no other.
type schema struct {
	Ref         string            `json:"$ref"`
	Type        string            `json:"type"`
	Required    []string          `json:"required"`
	Properties  map[string]schema `json:"properties"`
	Items       *schema           `json:"items"`
	Enum        []string          `json:"enum"`
	Pattern     string            `json:"pattern"`
	MinItems    int               `json:"minItems"`
	UniqueItems bool              `json:"uniqueItems"`
}

// contract has the schemas of ocpicontract by name.
type contract map[string]schema

func readContract(t *testing.T) contract {
	t.Helper()

	var document struct {
		Components map[string]json.RawMessage `json:"components"`
	}

	err := json.Unmarshal(ocpicontract.OpenAPI(), &document)
	if err != nil {
		t.Fatal(err)
	}

	var schemas contract

	err = json.Unmarshal(document.Components["schemas"], &schemas)
	if err != nil {
		t.Fatal(err)
	}

	return schemas
}

// faults returns what is wrong with the value. The path names its place.
func (c contract) faults(rule schema, path string, value any) []string {
	if rule.Ref != "" {
		name := strings.TrimPrefix(rule.Ref, "#/components/schemas/")

		return c.faults(c[name], path, value)
	}

	switch value := value.(type) {
	case map[string]any:
		return append(wantType(rule, path, "object"),
			c.objectFaults(rule, path, value)...)
	case []any:
		return append(wantType(rule, path, "array"),
			c.arrayFaults(rule, path, value)...)
	case string:
		return append(wantType(rule, path, "string"),
			textFaults(rule, path, value)...)
	case bool:
		return wantType(rule, path, "boolean")
	case float64:
		if value != math.Trunc(value) {
			return []string{path + ": a fraction"}
		}

		return wantType(rule, path, "integer")
	default:
		return []string{path + ": null"}
	}
}

func (c contract) objectFaults(
	rule schema, path string, object map[string]any,
) []string {
	var faults []string

	for _, name := range rule.Required {
		if _, isThere := object[name]; !isThere {
			faults = append(faults, path+": no "+name)
		}
	}

	for name, value := range object {
		property, isKnown := rule.Properties[name]
		if !isKnown {
			faults = append(faults, path+": unknown "+name)

			continue
		}

		faults = append(faults, c.faults(property, path+"."+name, value)...)
	}

	return faults
}

func (c contract) arrayFaults(rule schema, path string, list []any) []string {
	var faults []string

	if len(list) < rule.MinItems {
		faults = append(faults, path+": too few items")
	}

	for index, value := range list {
		isSame := func(other any) bool {
			return reflect.DeepEqual(value, other)
		}
		if rule.UniqueItems && slices.ContainsFunc(list[:index], isSame) {
			faults = append(faults, path+": an item is there twice")
		}

		faults = append(faults, c.faults(
			*rule.Items, fmt.Sprintf("%s[%d]", path, index), value,
		)...)
	}

	return faults
}

func textFaults(rule schema, path, text string) []string {
	isListed := rule.Enum == nil || slices.Contains(rule.Enum, text)
	if isListed && regexp.MustCompile(rule.Pattern).MatchString(text) {
		return nil
	}

	return []string{path + ": wrong text " + text}
}

func wantType(rule schema, path, got string) []string {
	if rule.Type == got {
		return nil
	}

	return []string{path + ": got " + got + ", want " + rule.Type}
}

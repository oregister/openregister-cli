// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/oregister/openregister-cli/internal/mocktest"
	"github.com/oregister/openregister-cli/internal/requestflag"
)

func TestSearchAutocompleteCompaniesV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "autocomplete-companies-v1",
			"--query", "query",
		)
	})
}

func TestSearchFindCompaniesV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-companies-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: status}",
			"--location", "{latitude: 0, longitude: 0, radius: 0}",
			"--pagination", "{page: 0, per_page: 0}",
			"--query", "{value: value}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(searchFindCompaniesV1)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-companies-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: status}",
			"--location.latitude", "0",
			"--location.longitude", "0",
			"--location.radius", "0",
			"--pagination.page", "0",
			"--pagination.per-page", "0",
			"--query.value", "value",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"filters:\n" +
			"  - keywords:\n" +
			"      - string\n" +
			"    max: max\n" +
			"    min: min\n" +
			"    value: value\n" +
			"    values:\n" +
			"      - string\n" +
			"    field: status\n" +
			"location:\n" +
			"  latitude: 0\n" +
			"  longitude: 0\n" +
			"  radius: 0\n" +
			"pagination:\n" +
			"  page: 0\n" +
			"  per_page: 0\n" +
			"query:\n" +
			"  value: value\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"search", "find-companies-v1",
		)
	})
}

func TestSearchFindInsolvenciesV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-insolvencies-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: debtor_kind}",
			"--pagination", "{page: 0, per_page: 0}",
			"--query", "{value: value}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(searchFindInsolvenciesV1)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-insolvencies-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: debtor_kind}",
			"--pagination.page", "0",
			"--pagination.per-page", "0",
			"--query.value", "value",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"filters:\n" +
			"  - keywords:\n" +
			"      - string\n" +
			"    max: max\n" +
			"    min: min\n" +
			"    value: value\n" +
			"    values:\n" +
			"      - string\n" +
			"    field: debtor_kind\n" +
			"pagination:\n" +
			"  page: 0\n" +
			"  per_page: 0\n" +
			"query:\n" +
			"  value: value\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"search", "find-insolvencies-v1",
		)
	})
}

func TestSearchFindPersonV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-person-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: date_of_birth}",
			"--pagination", "{page: 0, per_page: 0}",
			"--query", "{value: value}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(searchFindPersonV1)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "find-person-v1",
			"--filter", "{keywords: [string], max: max, min: min, value: value, values: [string], field: date_of_birth}",
			"--pagination.page", "0",
			"--pagination.per-page", "0",
			"--query.value", "value",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"filters:\n" +
			"  - keywords:\n" +
			"      - string\n" +
			"    max: max\n" +
			"    min: min\n" +
			"    value: value\n" +
			"    values:\n" +
			"      - string\n" +
			"    field: date_of_birth\n" +
			"pagination:\n" +
			"  page: 0\n" +
			"  per_page: 0\n" +
			"query:\n" +
			"  value: value\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"search", "find-person-v1",
		)
	})
}

func TestSearchLookupCompanyByURL(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "lookup-company-by-url",
			"--url", "https://example.com",
		)
	})
}

func TestSearchMatchCompanyV1(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "match-company-v1",
			"--address", "{city: city, street: street, text: text, zip: zip}",
			"--city", "city",
			"--lei", "lei",
			"--name", "name",
			"--options", "{limit: 0}",
			"--register", "{court: court, number: number, text: text, type: HRB}",
			"--vat-id", "vat_id",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(searchMatchCompanyV1)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"search", "match-company-v1",
			"--address.city", "city",
			"--address.street", "street",
			"--address.text", "text",
			"--address.zip", "zip",
			"--city", "city",
			"--lei", "lei",
			"--name", "name",
			"--options.limit", "0",
			"--register.court", "court",
			"--register.number", "number",
			"--register.text", "text",
			"--register.type", "HRB",
			"--vat-id", "vat_id",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"address:\n" +
			"  city: city\n" +
			"  street: street\n" +
			"  text: text\n" +
			"  zip: zip\n" +
			"city: city\n" +
			"lei: lei\n" +
			"name: name\n" +
			"options:\n" +
			"  limit: 0\n" +
			"register:\n" +
			"  court: court\n" +
			"  number: number\n" +
			"  text: text\n" +
			"  type: HRB\n" +
			"vat_id: vat_id\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"search", "match-company-v1",
		)
	})
}

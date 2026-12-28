/*
 * Copyright 2025 - 2026 Zigflow authors <https://github.com/zigflow/schema/graphs/contributors>
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func openAPIWorkflow(t *testing.T, task string) map[string]any {
	t.Helper()
	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{
		"document":{"dsl":"1.0.0","workflowType":"test","taskQueue":"test","version":"1.0.0"},
		"do":[{"step":`+task+`}]
	}`), &doc))
	return doc
}

func TestValidateDocumentOpenAPI(t *testing.T) {
	const document = `"document":{"endpoint":"https://example.invalid/openapi.yaml"}`
	for _, output := range []string{"raw", "content", "response"} {
		t.Run(output, func(t *testing.T) {
			doc := openAPIWorkflow(t, `{"call":"openapi","if":"${ true }","then":"end","with":{`+document+`,
				"operationId":"getPet","parameters":{"id":1,"filter":{"active":true},"tags":["pet"]},
				"redirect":false,"output":"`+output+`","authentication":{"bearer":{"token":"test"}}}}`)
			require.NoError(t, ValidateDocument(doc))
		})
	}

	for _, endpoint := range []string{
		`"https://example.invalid/openapi.yaml"`,
		`{"uri":"https://example.invalid/openapi.yaml"}`,
		`"${ $input.documentURL }"`,
	} {
		doc := openAPIWorkflow(t, `{"call":"openapi","with":{
			"document":{"endpoint":`+endpoint+`},"operationId":"getPet"}}`)
		require.NoError(t, ValidateDocument(doc))
	}
}

func TestValidateDocumentRejectsInvalidOpenAPI(t *testing.T) {
	const document = `"document":{"endpoint":"https://example.invalid/openapi.yaml"}`
	const required = document + `,"operationId":"getPet"`
	for _, tt := range []struct {
		name string
		task string
	}{
		{"missing with", `{"call":"openapi"}`},
		{"missing call", `{"with":{` + required + `}}`},
		{"unknown call", `{"call":"unknown","with":{` + required + `}}`},
		{"missing document", `{"call":"openapi","with":{"operationId":"getPet"}}`},
		{"missing operation", `{"call":"openapi","with":{` + document + `}}`},
		{"empty operation", `{"call":"openapi","with":{` + document + `,"operationId":""}}`},
		{"operation type", `{"call":"openapi","with":{` + document + `,"operationId":1}}`},
		{"document type", `{"call":"openapi","with":{"document":"url","operationId":"getPet"}}`},
		{"missing endpoint", `{"call":"openapi","with":{"document":{},"operationId":"getPet"}}`},
		{"endpoint type", `{"call":"openapi","with":{"document":{"endpoint":1},"operationId":"getPet"}}`},
		{"unknown task property", `{"call":"openapi","extra":true,"with":{` + required + `}}`},
		{"unknown argument", `{"call":"openapi","with":{` + required + `,"extra":true}}`},
		{"output enum", `{"call":"openapi","with":{` + required + `,"output":"json"}}`},
		{"output type", `{"call":"openapi","with":{` + required + `,"output":true}}`},
		{"redirect type", `{"call":"openapi","with":{` + required + `,"redirect":"true"}}`},
		{"parameters type", `{"call":"openapi","with":{` + required + `,"parameters":[]}}`},
		{"authentication type", `{"call":"openapi","with":{` + required + `,"authentication":"bearer"}}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, ValidateDocument(openAPIWorkflow(t, tt.task)))
		})
	}
}

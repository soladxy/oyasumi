package web

import (
	"encoding/json"
	"strings"
	"testing"
)

// schemaTestChild 用于验证嵌套对象属性的递归规范化。
type schemaTestChild struct {
	Name string `json:"name"`
}

// schemaTestResponse 覆盖 slice 和 pointer 两种会触发可空 type 数组的字段。
type schemaTestResponse struct {
	Items []string         `json:"items"`
	Child *schemaTestChild `json:"child"`
}

// TestOutputSchemaSplitsNullableTypes 验证可空字段不再输出 type 数组，
// 而是拆成 anyOf 分支，同时保留嵌套字段约束。
func TestOutputSchemaSplitsNullableTypes(t *testing.T) {
	body, err := json.Marshal(OutputSchema[schemaTestResponse]())
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	text := string(body)
	if strings.Contains(text, `"type":["`) {
		t.Fatalf("schema still contains type array: %s", text)
	}
	if !strings.Contains(text, `"anyOf"`) {
		t.Fatalf("expected anyOf branches: %s", text)
	}
}

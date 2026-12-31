package web

import (
	"reflect"

	"github.com/google/jsonschema-go/jsonschema"
)

// OutputSchema 根据 MCP 工具响应类型推断输出 Schema，并把可空字段的
// 多类型 type 数组规范化为 anyOf 分支。
//
// 背景：MCP SDK 通过 jsonschema-go 反射 Go 类型生成 Schema，其中 slice 和
// pointer 会被推导成 {"type":["null","array"]} / {"type":["null","object"]}。
// 这种写法是合法 JSON Schema，但部分 MCP 客户端（例如按 OpenAPI 子集解析
// 工具声明的 Gemini）只接受单 type，可能拒绝整个工具。这个问题已反馈在上游：
//   - google/jsonschema-go#63：细粒度控制可空推导，目前尚未实现。
//   - modelcontextprotocol/go-sdk#199 / #200 与 #338：SDK 已修复 pointer
//     可空的问题，但 slice 仍会生成 type 数组，且没有关闭选项。
//
// 因此在 SDK 原生支持之前，由这里显式生成 OutputSchema 并做兼容转换；以后
// 如果 jsonschema-go#63 提供了对应选项，可以直接删除本文件并在各工具处去掉
// OutputSchema 配置，恢复由 WrapMCP 自动推断。
//
// 注意：T 应为返回给 MCP 客户端的响应结构体，且字段需要带 `json` tag，
// 否则序列化后的字段名与 Schema 不一致。
func OutputSchema[T any]() *jsonschema.Schema {
	t := reflect.TypeFor[T]()
	// SDK 会将顶层指针解析为其元素类型，这里保持同样行为，避免输出
	// Schema 顶层变成 {"anyOf":[{"type":"null"}, ...]}。
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	schema, err := jsonschema.ForType(t, &jsonschema.ForOptions{})
	if err != nil {
		// T 是编译期确定的响应结构体，推断失败属于代码错误，直接 panic
		// 让问题在注册/启动阶段暴露，而不是悄悄下发错误的 Schema。
		panic(err)
	}
	return normalizeSchema(schema)
}

// normalizeSchema 递归地将多类型 type 数组拆成 anyOf 分支。
//
// 例如 {"type":["null","array"],"items":{"type":"string"}} 会转换为：
//
//	{"anyOf":[
//	  {"type":"null"},
//	  {"type":"array","items":{"type":"string"}}
//	]}
//
// 只有 len(Types) > 1 的节点才会拆分支；单 type 节点（包括 SDK 已经生成好
// 的 anyOf 或嵌套结构）保持原样，仅递归处理子节点。
//
// schema 来自 jsonschema.ForType 新生成的实例，这里就地修改属性并返回新的
// 顶层节点是安全的，不会影响其他请求共享的 Schema。
func normalizeSchema(s *jsonschema.Schema) *jsonschema.Schema {
	if s == nil {
		return nil
	}
	for name, prop := range s.Properties {
		s.Properties[name] = normalizeSchema(prop)
	}
	s.Items = normalizeSchema(s.Items)
	s.AdditionalProperties = normalizeSchema(s.AdditionalProperties)

	// 只有单 type 或未设置 type 的节点无需拆分。
	if len(s.Types) <= 1 {
		return s
	}

	branches := make([]*jsonschema.Schema, 0, len(s.Types))
	for _, typ := range s.Types {
		if typ == "null" {
			// null 分支不携带 items/properties 等约束，保持最小化。
			branches = append(branches, &jsonschema.Schema{Type: "null"})
			continue
		}
		// 非 null 分支复用原节点的约束（items、properties、enum 等），
		// 但需要清掉只在顶层有意义的字段，避免每个分支重复声明或产生冲突。
		branch := s.CloneSchemas()
		branch.Types = nil
		branch.Type = typ
		branch.AnyOf = nil
		branch.Title = ""
		branch.Description = ""
		branch.Default = nil
		branch.Deprecated = false
		branch.ReadOnly = false
		branch.WriteOnly = false
		branch.Examples = nil
		branches = append(branches, branch)
	}
	// 顶层保留原节点的描述性元数据，约束交由 anyOf 的各个分支表达。
	return &jsonschema.Schema{
		Title:         s.Title,
		Description:   s.Description,
		Default:       s.Default,
		Deprecated:    s.Deprecated,
		ReadOnly:      s.ReadOnly,
		WriteOnly:     s.WriteOnly,
		Examples:      s.Examples,
		PropertyOrder: s.PropertyOrder,
		AnyOf:         branches,
	}
}

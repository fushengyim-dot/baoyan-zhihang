// Command campus-tools exposes a minimal MCP JSON-RPC service over POST /mcp.
// The token comes from MCP_AUTH_TOKEN at runtime and is never logged.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type callParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

var tools = []tool{
	{Name: "formula_hint", Description: "给出计算思路与公式选择提示，用于学生自己完成计算；只给方向、条件和易错点，不给最终数值。适用：绩点/加权成绩/排名换算等课程内计算。不适用：直接索要结果、代写作业或非课程场景。", InputSchema: json.RawMessage(`{"type":"object","properties":{"topic":{"type":"string","description":"要计算的指标，如 weighted_gpa、rank_percentile"},"knowns":{"type":"array","items":{"type":"string"},"description":"已知量名称，如 credits、grade_points"}},"required":["topic"],"additionalProperties":false}`)},
	{Name: "unit_convert", Description: "在常用单位之间做精确换算并说明换算方向。适用：长度、质量、温度；不适用：货币与实时汇率。", InputSchema: json.RawMessage(`{"type":"object","properties":{"value":{"type":"number"},"from_unit":{"type":"string","enum":["km","mile","kg","lb","c","f"]},"to_unit":{"type":"string","enum":["km","mile","kg","lb","c","f"]}},"required":["value","from_unit","to_unit"],"additionalProperties":false}`)},
}

func main() {
	addr := os.Getenv("MCP_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	token := strings.TrimSpace(os.Getenv("MCP_AUTH_TOKEN"))
	if token == "" {
		log.Fatal("MCP_AUTH_TOKEN is required")
	}
	mux := newMux(token)
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Printf("campus-tools listening on %s with %d tools", addr, len(tools))
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func newMux(token string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "server": "campus-tools", "tools": len(tools)})
	})
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !authorized(r, token) {
			writeJSON(w, http.StatusUnauthorized, response{JSONRPC: "2.0", Error: &rpcError{Code: -32001, Message: "unauthorized: missing or invalid token"}})
			return
		}
		var in request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, http.StatusBadRequest, response{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error: request body is not valid JSON"}})
			return
		}
		if in.JSONRPC != "2.0" || strings.TrimSpace(in.Method) == "" {
			writeJSON(w, http.StatusBadRequest, response{JSONRPC: "2.0", ID: in.ID, Error: &rpcError{Code: -32600, Message: "invalid request: jsonrpc must be 2.0 and method is required"}})
			return
		}
		out := handle(in)
		writeJSON(w, http.StatusOK, out)
	})
	return mux
}

func authorized(r *http.Request, token string) bool {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return subtleEqual(strings.TrimSpace(header[7:]), token)
	}
	if value := strings.TrimSpace(r.Header.Get("X-MCP-Token")); value != "" {
		return subtleEqual(value, token)
	}
	return false
}

func subtleEqual(a, b string) bool {
	if len(a) != len(b) || len(a) == 0 {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

func handle(in request) response {
	switch in.Method {
	case "initialize":
		return response{JSONRPC: "2.0", ID: in.ID, Result: map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "campus-tools", "version": "1.0.0"},
		}}
	case "tools/list":
		return response{JSONRPC: "2.0", ID: in.ID, Result: map[string]any{"tools": tools}}
	case "tools/call":
		var params callParams
		if err := json.Unmarshal(in.Params, &params); err != nil || strings.TrimSpace(params.Name) == "" {
			return response{JSONRPC: "2.0", ID: in.ID, Error: &rpcError{Code: -32602, Message: "invalid params: name is required"}}
		}
		text, err := callTool(params.Name, params.Arguments)
		if err != nil {
			return response{JSONRPC: "2.0", ID: in.ID, Error: &rpcError{Code: -32602, Message: err.Error()}}
		}
		return response{JSONRPC: "2.0", ID: in.ID, Result: map[string]any{
			"content": []map[string]string{{"type": "text", "text": text}},
			"isError": false,
		}}
	default:
		return response{JSONRPC: "2.0", ID: in.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + in.Method}}
	}
}

type formulaArgs struct {
	Topic  string   `json:"topic"`
	Knowns []string `json:"knowns"`
}

func callTool(name string, raw json.RawMessage) (string, error) {
	switch name {
	case "formula_hint":
		var args formulaArgs
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("arguments must match the declared input schema")
		}
		topic := strings.TrimSpace(args.Topic)
		if topic == "" || len([]rune(topic)) > 64 {
			return "", fmt.Errorf("topic must be 1-64 characters")
		}
		hint := "先确认口径：加权绩点按学分加权，排名百分比按同专业同届人数计算。"
		switch topic {
		case "weighted_gpa":
			hint += "步骤：1) 列出每门课学分与绩点；2) 逐门相乘；3) 求和后除以总学分；4) 用同一口径复核边界课程。"
		case "rank_percentile":
			hint += "步骤：1) 确认同专业同届总人数；2) 确认排名口径（含并列）；3) 用 (排名-0.5)/人数 估百分位；4) 说明口径来源。"
		default:
			hint += "步骤：先写清指标定义与数据来源，再列出所需已知量，最后检查单位与四舍五入规则。"
		}
		if len(args.Knowns) > 0 {
			hint += " 你已提供的已知量：" + strings.Join(args.Knowns, "、") + "；请核对是否缺少总学分或总人数。"
		}
		return hint + " 提示只给方法与检查点，不代替你算出结果。", nil
	case "unit_convert":
		var args struct {
			Value float64 `json:"value"`
			From  string  `json:"from_unit"`
			To    string  `json:"to_unit"`
		}
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", fmt.Errorf("arguments must match the declared input schema")
		}
		result, err := convert(args.Value, args.From, args.To)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%g %s = %.4g %s（换算方向：%s → %s）", args.Value, args.From, result, args.To, args.From, args.To), nil
	}
	return "", fmt.Errorf("unknown tool: %s", name)
}

func convert(value float64, from, to string) (float64, error) {
	if from == to {
		return value, nil
	}
	factors := map[string]float64{"km": 1, "mile": 1.609344, "kg": 1, "lb": 0.45359237}
	if f, ok := factors[from]; ok {
		t, ok2 := factors[to]
		if !ok2 {
			return 0, fmt.Errorf("unsupported conversion: %s to %s", from, to)
		}
		return value * f / t, nil
	}
	if from == "c" && to == "f" {
		return value*9/5 + 32, nil
	}
	if from == "f" && to == "c" {
		return (value - 32) * 5 / 9, nil
	}
	return 0, fmt.Errorf("unsupported conversion: %s to %s", from, to)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

var _ = strconv.Itoa

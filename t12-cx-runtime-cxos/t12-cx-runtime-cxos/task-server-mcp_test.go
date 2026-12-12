package cxos

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"
)

// TestFunctionalTaskServerMCP runs a CX program and a program that does not
// compile through task_run, as an agent does over stdio.
func TestFunctionalTaskServerMCP(t *testing.T) {
	server, err := TaskServerNew(TaskServerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close(context.Background()) //nolint:errcheck
	requestReader, requestWriter := io.Pipe()
	responseReader, responseWriter := io.Pipe()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	go func() {
		server.MCPServe(ctx, requestReader, responseWriter) //nolint:errcheck
		responseWriter.Close()                              //nolint:errcheck
	}()
	responses := bufio.NewScanner(responseReader)
	responses.Buffer(make([]byte, 64<<10), 1<<20)
	call := func(request string) map[string]any {
		t.Helper()
		if _, err := io.WriteString(requestWriter, request+"\n"); err != nil {
			t.Fatal(err)
		}
		if !responses.Scan() {
			t.Fatalf("no response to %s: %v", request, responses.Err())
		}
		var response map[string]any
		if err := json.Unmarshal(responses.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}

	initialize := call(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`)
	if initialize["result"].(map[string]any)["serverInfo"].(map[string]any)["name"] != "cxos" {
		t.Fatalf("initialize: %v", initialize)
	}
	if _, err := io.WriteString(requestWriter, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
		t.Fatal(err)
	}
	tools := call(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if count := len(tools["result"].(map[string]any)["tools"].([]any)); count != 7 {
		t.Fatalf("tools/list gives %d tools, want 7", count)
	}

	sourceJSONText, err := json.Marshal(taskTestHelloSource)
	if err != nil {
		t.Fatal(err)
	}
	hello := call(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"task_run","arguments":{"source":` + string(sourceJSONText) + `}}}`)
	helloResult := hello["result"].(map[string]any)
	helloText := helloResult["content"].([]any)[0].(map[string]any)["text"].(string)
	if helloResult["isError"] != nil || !strings.Contains(helloText, `"stdout": "hello\n"`) || !strings.Contains(helloText, `"state": "exited"`) {
		t.Fatalf("task_run hello: %v", hello)
	}

	broken := call(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"task_run","arguments":{"source":"package main\nfunc main() { x := }"}}}`)
	brokenResult := broken["result"].(map[string]any)
	brokenText := brokenResult["content"].([]any)[0].(map[string]any)["text"].(string)
	if brokenResult["isError"] != true || !strings.Contains(brokenText, "syntax error") {
		t.Fatalf("task_run of a program that does not compile: %v", broken)
	}

	unknown := call(`{"jsonrpc":"2.0","id":5,"method":"resources/list"}`)
	if unknown["error"] == nil {
		t.Fatalf("an unknown method gives no error: %v", unknown)
	}
	requestWriter.Close() //nolint:errcheck
}

package network

import (
	"go-lisp/pkg/core"
	"io"
	"net/http"
	"strings"
)

type HttpGetFunction struct{}

func (f *HttpGetFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for http-get (url)")
	}

	url, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string URL for http-get")
	}

	resp, err := http.Get(url.Val)
	if err != nil {
		return nil, core.NewRuntimeError("HTTP GET failed: %s", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read response body: %s", err)
	}

	return &core.StringValue{Val: string(body)}, nil
}

type HttpPostFunction struct{}

func (f *HttpPostFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for http-post (url content-type body)")
	}

	url, ok1 := args[0].(*core.StringValue)
	ctype, ok2 := args[1].(*core.StringValue)
	data, ok3 := args[2].(*core.StringValue)

	if !ok1 || !ok2 || !ok3 {
		return nil, core.NewRuntimeError("Expected strings for http-post")
	}

	resp, err := http.Post(url.Val, ctype.Val, strings.NewReader(data.Val))
	if err != nil {
		return nil, core.NewRuntimeError("HTTP POST failed: %s", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read response body: %s", err)
	}

	return &core.StringValue{Val: string(body)}, nil
}

type HttpPutFunction struct{}

func (f *HttpPutFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for http-put (url content-type body)")
	}

	url, ok1 := args[0].(*core.StringValue)
	ctype, ok2 := args[1].(*core.StringValue)
	data, ok3 := args[2].(*core.StringValue)

	if !ok1 || !ok2 || !ok3 {
		return nil, core.NewRuntimeError("Expected strings for http-put")
	}

	req, err := http.NewRequest(http.MethodPut, url.Val, strings.NewReader(data.Val))
	if err != nil {
		return nil, core.NewRuntimeError("Failed to create HTTP PUT request: %s", err)
	}
	req.Header.Set("Content-Type", ctype.Val)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, core.NewRuntimeError("HTTP PUT failed: %s", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read response body: %s", err)
	}

	return &core.StringValue{Val: string(body)}, nil
}

type HttpDeleteFunction struct{}

func (f *HttpDeleteFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for http-delete (url)")
	}

	url, ok := args[0].(*core.StringValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected string URL for http-delete")
	}

	req, err := http.NewRequest(http.MethodDelete, url.Val, nil)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to create HTTP DELETE request: %s", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, core.NewRuntimeError("HTTP DELETE failed: %s", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, core.NewRuntimeError("Failed to read response body: %s", err)
	}

	return &core.StringValue{Val: string(body)}, nil
}

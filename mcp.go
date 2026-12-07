package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

const mcpTimeout = 10 * time.Second

// Client is a minimal MCP client for Editroom's stdio server (newline JSON-RPC).
type Client struct {
	mu   sync.Mutex
	cmd  *exec.Cmd
	in   io.WriteCloser
	rd   *bufio.Reader
	id   int
	open bool
}

func mcpPath() string {
	if p := os.Getenv("EDITROOM_MCP"); p != "" {
		return p
	}
	return "/Applications/Editroom.app/Contents/MacOS/Editroom"
}

type rpcResponse struct {
	ID     json.RawMessage `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) start() error {
	cmd := exec.Command(mcpPath(), "--mcp")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("не удалось запустить Editroom MCP: %w", err)
	}
	c.cmd, c.in, c.rd, c.open = cmd, stdin, bufio.NewReader(stdout), true

	if _, err := c.request("initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "srt2editroom", "version": "1.0"},
	}); err != nil {
		c.stop()
		return err
	}
	c.notify("notifications/initialized", nil)
	return nil
}

func (c *Client) stop() {
	if c.cmd != nil {
		if c.in != nil {
			c.in.Close()
		}
		c.cmd.Process.Kill()
		c.cmd.Wait()
	}
	c.cmd, c.in, c.rd, c.open = nil, nil, nil, false
}

// ensure (re)starts the server; caller must hold c.mu.
func (c *Client) ensure() error {
	if c.open {
		return nil
	}
	return c.start()
}

func (c *Client) notify(method string, params any) {
	msg := map[string]any{"jsonrpc": "2.0", "method": method}
	if params != nil {
		msg["params"] = params
	}
	b, _ := json.Marshal(msg)
	c.in.Write(append(b, '\n'))
}

// request sends one call and waits for the matching response; caller holds c.mu.
func (c *Client) request(method string, params any) (json.RawMessage, error) {
	c.id++
	id := c.id
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	if _, err := c.in.Write(append(b, '\n')); err != nil {
		return nil, err
	}

	type outcome struct {
		raw json.RawMessage
		err error
	}
	ch := make(chan outcome, 1)
	go func() {
		for {
			line, err := c.rd.ReadBytes('\n')
			if err != nil {
				ch <- outcome{nil, err}
				return
			}
			var resp rpcResponse
			if json.Unmarshal(line, &resp) != nil {
				continue // notification or noise
			}
			if len(resp.ID) == 0 {
				continue
			}
			var gotID int
			if json.Unmarshal(resp.ID, &gotID) != nil || gotID != id {
				continue
			}
			if resp.Error != nil {
				ch <- outcome{nil, errors.New(resp.Error.Message)}
				return
			}
			ch <- outcome{resp.Result, nil}
			return
		}
	}()

	select {
	case out := <-ch:
		if out.err != nil {
			c.stop() // next call reconnects
		}
		return out.raw, out.err
	case <-time.After(mcpTimeout):
		c.stop()
		return nil, errors.New("Editroom не ответил за 10 секунд")
	}
}

// callTool runs an MCP tool and returns the text of its first content item.
func (c *Client) callTool(name string, args any) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if err := c.ensure(); err != nil {
			lastErr = err
			continue
		}
		raw, err := c.request("tools/call", map[string]any{"name": name, "arguments": args})
		if err != nil {
			lastErr = err
			c.stop()
			continue
		}
		var result struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
			IsError bool `json:"isError"`
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			return "", err
		}
		text := ""
		if len(result.Content) > 0 {
			text = result.Content[0].Text
		}
		if result.IsError {
			return text, errors.New(text)
		}
		return text, nil
	}
	return "", lastErr
}

// toolJSON calls a tool and decodes its text payload into v.
func (c *Client) toolJSON(name string, args any, v any) error {
	text, err := c.callTool(name, args)
	if err != nil {
		return err
	}
	if v == nil || text == "" {
		return nil
	}
	return json.Unmarshal([]byte(text), v)
}

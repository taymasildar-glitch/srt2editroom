package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx    context.Context
	client *Client

	fontsOnce sync.Once
	fonts     []string
}

func NewApp() *App {
	return &App{client: &Client{}}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go func() {
		a.fontList()
		a.client.callTool("get_project", map[string]any{})
	}()
}

type Status struct {
	Connected bool    `json:"connected"`
	Project   string  `json:"project"`
	Width     int     `json:"width"`
	Height    int     `json:"height"`
	FPS       int     `json:"fps"`
	Duration  float64 `json:"duration"`
	Clips     int     `json:"clips"`
	Error     string  `json:"error"`
}

type ImportRequest struct {
	Path   string `json:"path"`
	Family string `json:"family"`
	Size   int    `json:"size"`
	Color  string `json:"color"`
}

type ImportResult struct {
	Track    string   `json:"track"`
	Count    int      `json:"count"`
	Start    float64  `json:"start"`
	End      float64  `json:"end"`
	Warnings []string `json:"warnings"`
}

type project struct {
	Name     string `json:"name"`
	Sequence struct {
		Duration float64 `json:"duration"`
		FPS      int     `json:"fps"`
		Width    int     `json:"width"`
		Height   int     `json:"height"`
	} `json:"sequence"`
	Tracks []struct {
		Name  string `json:"name"`
		Label string `json:"label"`
		Kind  string `json:"kind"`
	} `json:"tracks"`
	Clips []struct {
		Track string `json:"track"`
	} `json:"clips"`
}

func (a *App) fontList() []string {
	a.fontsOnce.Do(func() { a.fonts = installedFonts() })
	return a.fonts
}

func (a *App) Fonts() []string {
	return a.fontList()
}

// PickSRT opens the system file dialog and returns the chosen path.
func (a *App) PickSRT() (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите файл SRT",
		Filters: []runtime.FileFilter{
			{DisplayName: "Субтитры (*.srt)", Pattern: "*.srt"},
		},
	})
}

func (a *App) Status() Status {
	var p project
	if err := a.client.toolJSON("get_project", map[string]any{}, &p); err != nil {
		return Status{Error: err.Error()}
	}
	return Status{
		Connected: true,
		Project:   p.Name,
		Width:     p.Sequence.Width,
		Height:    p.Sequence.Height,
		FPS:       p.Sequence.FPS,
		Duration:  p.Sequence.Duration,
		Clips:     len(p.Clips),
	}
}

func (a *App) ImportSRT(req ImportRequest) (ImportResult, error) {
	var res ImportResult

	data, err := os.ReadFile(req.Path)
	if err != nil {
		return res, fmt.Errorf("не удалось прочитать файл: %w", err)
	}
	cues, err := ParseSRT(data)
	if err != nil {
		return res, err
	}

	var before project
	if err := a.client.toolJSON("get_project", map[string]any{}, &before); err != nil {
		return res, fmt.Errorf("Editroom недоступен: %w", err)
	}

	if _, err := a.client.callTool("add_track", map[string]any{"kind": "video"}); err != nil {
		return res, fmt.Errorf("не удалось добавить дорожку: %w", err)
	}
	var after project
	if err := a.client.toolJSON("get_project", map[string]any{}, &after); err != nil {
		return res, err
	}
	res.Track = topVideoTrack(after)
	if res.Track == "" {
		return res, fmt.Errorf("не нашёл дорожку для титров")
	}
	if _, err := a.client.callTool("set_track", map[string]any{"track": res.Track, "label": "SRT"}); err != nil {
		return res, err
	}

	ids := make([]string, 0, len(cues))
	for i, c := range cues {
		var added struct {
			Added struct {
				ID string `json:"id"`
			} `json:"added"`
		}
		err := a.client.toolJSON("add_title", map[string]any{
			"text":     c.Text,
			"start":    c.Start,
			"duration": c.End - c.Start,
			"track":    res.Track,
		}, &added)
		if err != nil {
			return res, fmt.Errorf("реплика %d: %w", i+1, err)
		}
		if added.Added.ID != "" {
			ids = append(ids, added.Added.ID)
		}
	}

	family := strings.TrimSpace(req.Family)
	if family != "" && len(a.fontList()) > 0 && !contains(a.fontList(), family) {
		res.Warnings = append(res.Warnings, fmt.Sprintf("шрифт %q не найден, поставил System", family))
		family = "System"
	}
	size := req.Size
	if size < 12 || size > 600 {
		size = 72
	}
	_, err = a.client.callTool("set_title_style", map[string]any{
		"clip_ids":        ids,
		"color":           normalizeColor(req.Color),
		"font":            family,
		"size":            size,
		"y":               0.78,
		"outline":         true,
		"outline_color":   "#000000",
		"outline_width":   8,
		"shadow":          true,
		"shadow_opacity":  0.7,
		"shadow_blur":     18,
		"shadow_distance": 6,
	})
	if err != nil {
		return res, fmt.Errorf("титры добавлены, но стиль не применился: %w", err)
	}

	res.Count = len(cues)
	res.Start = cues[0].Start
	res.End = cues[len(cues)-1].End
	if before.Sequence.Duration > 0 && res.End > before.Sequence.Duration {
		res.Warnings = append(res.Warnings,
			fmt.Sprintf("последняя реплика заканчивается на %.2f с, а проект длится %.2f с", res.End, before.Sequence.Duration))
	}
	return res, nil
}

func topVideoTrack(p project) string {
	best, bestN := "", -1
	for _, t := range p.Tracks {
		if t.Kind != "video" {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(t.Name, "V")); err == nil && n > bestN {
			best, bestN = t.Name, n
		}
	}
	return best
}

func normalizeColor(c string) string {
	c = strings.TrimSpace(c)
	if len(c) != 7 || c[0] != '#' {
		return "#FFD400"
	}
	for _, r := range c[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return "#FFD400"
		}
	}
	return strings.ToUpper(c)
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

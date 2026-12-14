// This file is part of NetraX.
// Repository: https://github.com/jigarvarma2k20/NetraX
//
// Copyright (c) 2026 NetraX Contributors
//
// SPDX-License-Identifier: GPL-3.0

package ui

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"fyne.io/fyne/v2/widget"

	"github.com/jigarvarma2k20/netrax/internal/core/domain"
)

func parseHeaders(headerData string) map[string][]string {
	headers := map[string][]string{}
	if strings.TrimSpace(headerData) == "" {
		return headers
	}
	if err := json.Unmarshal([]byte(headerData), &headers); err != nil {
		return map[string][]string{}
	}
	return headers
}

func formatHeaders(headers map[string][]string) string {
	if len(headers) == 0 {
		return ""
	}
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+": "+strings.Join(headers[k], ", "))
	}
	return strings.Join(lines, "\n")
}

func parseHeaderBlockToJSON(headerBlock string) map[string][]string {
	headers := map[string][]string{}
	for _, line := range strings.Split(headerBlock, "\n") {
		line = strings.TrimRight(line, "\r")
		idx := strings.Index(line, ":")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key == "" {
			continue
		}
		headers[key] = append(headers[key], val)
	}
	return headers
}

func parseRequestLine(line string) (method, url, proto string) {
	if line == "" {
		return "GET", "/", "HTTP/1.1"
	}
	parts := strings.SplitN(line, " ", 3)
	method = parts[0]
	if method == "" {
		method = "GET"
	}
	if len(parts) > 1 {
		url = parts[1]
	}
	proto = "HTTP/1.1"
	if len(parts) > 2 && parts[2] != "" {
		proto = parts[2]
	}
	return
}

func parseResponseLine(line string) (proto string, statusCode int, statusText string) {
	proto = "HTTP/1.1"
	if line == "" {
		return proto, 200, "OK"
	}
	first := strings.Index(line, " ")
	if first == -1 {
		return line, 0, ""
	}
	proto = line[:first]
	rest := line[first+1:]
	second := strings.Index(rest, " ")
	if second == -1 {
		fmt.Sscanf(rest, "%d", &statusCode)
		return proto, statusCode, ""
	}
	fmt.Sscanf(rest[:second], "%d", &statusCode)
	statusText = rest[second+1:]
	return
}

func splitMessage(raw string) (headerBlock, body string) {
	if idx := strings.Index(raw, "\n\n"); idx != -1 {
		return raw[:idx], raw[idx+2:]
	}
	if idx := strings.Index(raw, "\r\n\r\n"); idx != -1 {
		return raw[:idx], raw[idx+4:]
	}
	return raw, ""
}

func normalizeNewlines(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

func hexDump(str string) string {
	buf := []byte(str)
	var lines []string
	for i := 0; i < len(buf); i += 16 {
		end := i + 16
		if end > len(buf) {
			end = len(buf)
		}
		chunk := buf[i:end]
		var hexParts []string
		var ascii strings.Builder
		for _, b := range chunk {
			hexParts = append(hexParts, fmt.Sprintf("%02x", b))
			if b >= 32 && b <= 126 {
				ascii.WriteByte(b)
			} else {
				ascii.WriteByte('.')
			}
		}
		hexStr := strings.Join(hexParts, " ")
		hexStr += strings.Repeat(" ", 47-len(hexStr))
		lines = append(lines, fmt.Sprintf("%08x  %s  |%s|", i, hexStr, ascii.String()))
	}
	return strings.Join(lines, "\n")
}

func formatBytes(bytes int64) string {
	if bytes <= 0 {
		return "0 B"
	}
	k := 1024.0
	units := []string{"B", "KB", "MB", "GB", "TB"}
	i := int(math.Floor(math.Log(float64(bytes)) / math.Log(k)))
	if i >= len(units) {
		i = len(units) - 1
	}
	val := float64(bytes) / math.Pow(k, float64(i))
	if i == 0 {
		return fmt.Sprintf("%d B", bytes)
	}
	return fmt.Sprintf("%.2f %s", val, units[i])
}

func shellEscape(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'"'"'`) + "'"
}

func buildCurlFromRequest(req domain.HTTPRequestDTO) string {
	headers := parseHeaders(req.Header)
	parts := []string{"curl -X " + req.Method + " " + shellEscape(req.URL)}
	for k, vals := range headers {
		parts = append(parts, "  -H "+shellEscape(k+": "+strings.Join(vals, ", ")))
	}
	if req.Body != "" {
		parts = append(parts, "  --data-raw "+shellEscape(req.Body))
	}
	return strings.Join(parts, " \\\n")
}

func buildPythonRequestsFromRequest(req domain.HTTPRequestDTO) string {
	headers := map[string]string{}
	for k, vals := range parseHeaders(req.Header) {
		headers[k] = strings.Join(vals, ", ")
	}
	headerJSON, _ := json.MarshalIndent(headers, "", "  ")
	bodyJSON, _ := json.Marshal(req.Body)
	return strings.Join([]string{
		"import requests",
		"",
		"url = " + strconvQuote(req.URL),
		"headers = " + string(headerJSON),
		"data = " + string(bodyJSON),
		"",
		"response = requests.request(" + strconvQuote(req.Method) + ", url, headers=headers, data=data)",
		"print(response.status_code)",
		"print(response.text)",
	}, "\n")
}

func buildFetchFromRequest(req domain.HTTPRequestDTO) string {
	headers := map[string]string{}
	for k, vals := range parseHeaders(req.Header) {
		headers[k] = strings.Join(vals, ", ")
	}
	opts := map[string]any{
		"method":  req.Method,
		"headers": headers,
	}
	if req.Body != "" {
		opts["body"] = req.Body
	}
	optsJSON, _ := json.MarshalIndent(opts, "", "  ")
	return strings.Join([]string{
		"fetch(" + strconvQuote(req.URL) + ", " + string(optsJSON) + ")",
		"  .then((r) => r.text())",
		"  .then((res) => console.log(res))",
		"  .catch((e) => console.error(e));",
	}, "\n")
}

func strconvQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func statusImportance(code int) widget.Importance {
	switch {
	case code >= 200 && code < 300:
		return widget.SuccessImportance
	case code >= 300 && code < 400:
		return widget.WarningImportance
	case code >= 400:
		return widget.DangerImportance
	default:
		return widget.MediumImportance
	}
}

func methodImportance(method string) widget.Importance {
	switch strings.ToUpper(method) {
	case "GET":
		return widget.WarningImportance
	case "POST":
		return widget.SuccessImportance
	case "PUT", "PATCH":
		return widget.WarningImportance
	case "DELETE":
		return widget.DangerImportance
	default:
		return widget.MediumImportance
	}
}

func hostOf(req domain.HTTPRequestDTO) string {
	if req.Host != "" {
		return req.Host
	}
	if req.RemoteAddr != "" {
		return req.RemoteAddr
	}
	return "unknown host"
}

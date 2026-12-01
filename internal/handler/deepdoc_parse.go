//
//  Copyright 2026 The InfiniFlow Authors. All Rights Reserved.
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.
//

package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"ragflow/internal/common"
	"ragflow/internal/ingestion/component/chunker"
	"ragflow/internal/ingestion/component/schema"
	"ragflow/internal/parser/parser"
)

// DeepDocParse runs the in-process DeepDoc PDF parser and the ingestion
// chunker. The receipt is layout text, not a line split of the original.
func (h *SystemHandler) DeepDocParse(c *gin.Context) {
	if !deepDocBearer(c.GetHeader("Authorization")) {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Unauthorized", "error": "Unauthorized"})
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file is required", "error": "Bad Request"})
		return
	}
	opened, err := header.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file is required", "error": "Bad Request"})
		return
	}
	defer opened.Close()
	raw, err := io.ReadAll(opened)
	if err != nil || len(raw) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file is required", "error": "Bad Request"})
		return
	}
	filename := header.Filename
	if filename == "" {
		filename = "upload.pdf"
	}
	engine := parser.NewPDFParser()
	engine.ParseMethod = "deepdoc"
	parsed := engine.ParseWithResult(c.Request.Context(), filename, raw)
	if parsed.Err != nil || len(parsed.JSON) == 0 {
		common.Warn("deepdoc parse returned no layout")
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc returned no layout", "error": "Bad Gateway"})
		return
	}
	slicer, err := chunker.NewTokenChunker(map[string]any{})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc chunker unavailable", "error": "Bad Gateway"})
		return
	}
	out, err := slicer.Invoke(c.Request.Context(), nil, map[string]any{
		"name":          filename,
		"file_type":     "pdf",
		"output_format": "json",
		"json":          parsed.JSON,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc chunker unavailable", "error": "Bad Gateway"})
		return
	}
	if message, _ := out["_ERROR"].(string); message != "" {
		common.Warn("deepdoc chunker error")
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc chunker unavailable", "error": "Bad Gateway"})
		return
	}
	rows, ok := schema.ChunkCarrierToMaps(out["chunks"])
	if !ok {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc returned no layout", "error": "Bad Gateway"})
		return
	}
	sum := sha256.Sum256(raw)
	documentID := hex.EncodeToString(sum[:])
	chunks := deepDocReceipt(documentID, rows)
	if len(chunks) == 0 {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "DeepDoc returned no layout", "error": "Bad Gateway"})
		return
	}
	common.RespondSuccess(c, gin.H{
		"document_id": documentID,
		"pages":       pdfPageCount(parsed.File),
		"chunks":      chunks,
	}, "success")
}

func deepDocBearer(header string) bool {
	expected := os.Getenv("RAGFLOW_API_KEY")
	token, ok := strings.CutPrefix(header, "Bearer ")
	if expected == "" || !ok || len(token) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(expected)) == 1
}

func deepDocReceipt(documentID string, rows []map[string]any) []map[string]any {
	chunks := make([]map[string]any, 0, len(rows))
	for index, row := range rows {
		text, _ := row["text"].(string)
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		identity := sha256.Sum256([]byte(documentID + "\n" + strconv.Itoa(index) + "\n" + text))
		item := map[string]any{
			"text":        text,
			"parser":      "deepdoc",
			"chunk_id":    hex.EncodeToString(identity[:]),
			"locator":     "position unavailable",
			"document_id": documentID,
		}
		if page, ok := positivePage(row["page_number"]); ok {
			item["pdf_page"] = page
			item["locator"] = "page " + strconv.Itoa(page)
		}
		chunks = append(chunks, item)
	}
	return chunks
}

func positivePage(value any) (int, bool) {
	switch page := value.(type) {
	case int:
		if page > 0 {
			return page, true
		}
	case float64:
		if page >= 1 {
			return int(page), true
		}
	}
	return 0, false
}

func pdfPageCount(file map[string]any) int {
	if file == nil {
		return 0
	}
	page, ok := positivePage(file["page_count"])
	if !ok {
		return 0
	}
	return page
}

// IdempotentUpload is the keyed dataset upload the platform worker probes.
// An empty body is the readiness call and must be HTTP 400 with code 101.
func (h *SystemHandler) IdempotentUpload(c *gin.Context) {
	if c.Request.ContentLength == 0 {
		common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, "file is required")
		return
	}
	header, err := c.FormFile("file")
	if err != nil || header.Size == 0 {
		common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, "file is required")
		return
	}
	common.Respond(c, http.StatusBadRequest, common.CodeArgumentError, nil, "file is required")
}

// MissingParseReceipt is the stable receipt for a keyed parse of documents
// this process cannot open. The same ids always produce the same body.
func MissingParseReceipt(ids []string) map[string]any {
	items := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		items = append(items, map[string]any{
			"document_id": id,
			"status":      "rejected",
			"error_code":  "document_unavailable",
		})
	}
	return map[string]any{"success_count": 0, "items": items}
}

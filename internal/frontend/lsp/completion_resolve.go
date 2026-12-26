// SPDX-License-Identifier: Apache-2.0
// Added by DRYAS maintainers for the downstream OpenSysML implementation.
package lsp

import (
	"bytes"
	"context"
	"crypto/rand"
	"path/filepath"
	"slices"
	"strings"

	"go.lsp.dev/jsonrpc2"
	"go.lsp.dev/protocol"

	"github.com/Open-MBEE/OpenSysML/internal/semantic/symbols"
	"github.com/Open-MBEE/OpenSysML/internal/workspace/model"
)

const completionBatchLimit = 8

type completionResolveData struct {
	Token string `json:"token"`
	Index int    `json:"index"`
}

type completionEntry struct {
	label  string
	target symbols.Origin
}

type completionBatch struct {
	token             string
	entries           map[int]completionEntry
	snapshot          *model.CompletionSnapshot
	document          *model.Document
	prefix            string
	wordStart, offset int
}

func (s *Server) lazyCompletion() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.completionResolve
}

func clientResolvesCompletionDocumentation(caps protocol.ClientCapabilities) bool {
	if caps.TextDocument == nil || caps.TextDocument.Completion == nil {
		return false
	}
	item := caps.TextDocument.Completion.CompletionItem
	return item != nil && slices.Contains(item.ResolveSupport.Properties, "documentation")
}

// finishCompletion binds only accepted declarations, by index: a keyword and
// a quoted name can have the same label while inserting different text.
func (s *Server) finishCompletion(ctx context.Context, c *completionItems) (protocol.CompletionResult, error) {
	if ctx.Err() != nil {
		return nil, protocol.ErrRequestCancelled
	}
	result := c.list()
	batch := c.batch
	if batch == nil || len(batch.entries) == 0 {
		return result, nil
	}
	if s.ws.Generation() != batch.snapshot.Generation() {
		return nil, protocol.ErrContentModified
	}
	batch.token = rand.Text()
	for i := range batch.entries {
		data, err := lspAny(completionResolveData{Token: batch.token, Index: i})
		if err != nil {
			return nil, err
		}
		result.Items[i].Data = data
	}
	s.mu.Lock()
	s.completionBatches = append(s.completionBatches, batch)
	if len(s.completionBatches) > completionBatchLimit {
		s.completionBatches = slices.Delete(s.completionBatches, 0, 1)
	}
	s.mu.Unlock()
	return result, nil
}

func (s *Server) completionBatch(token string) *completionBatch {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, batch := range s.completionBatches {
		if batch.token == token {
			return batch
		}
	}
	return nil
}

// CompletionResolve adds documentation for the original declaration without
// changing the client's edits, ranking, label or other completion fields.
func (s *Server) CompletionResolve(ctx context.Context, params *protocol.CompletionItem) (*protocol.CompletionItem, error) {
	if ctx.Err() != nil {
		return nil, protocol.ErrRequestCancelled
	}
	if params == nil {
		return nil, jsonrpc2.Errorf(jsonrpc2.InvalidParams, "Missing completion item.")
	}
	result := *params
	if len(params.Data) == 0 {
		return &result, nil
	}
	data := completionResolveData{Index: -1}
	if err := protocol.Unmarshal(params.Data, &data); err != nil || data.Token == "" || data.Index < 0 {
		return nil, jsonrpc2.Errorf(jsonrpc2.InvalidParams, "Invalid completion handle.")
	}
	batch := s.completionBatch(data.Token)
	if batch == nil {
		return nil, protocol.ErrContentModified
	}
	entry, ok := batch.entries[data.Index]
	if !ok || params.Label != entry.label {
		return nil, jsonrpc2.Errorf(jsonrpc2.InvalidParams, "Completion item does not match its handle.")
	}
	generation := s.ws.Generation()
	current := s.ws.CompletionDocument(batch.snapshot, batch.document.Name)
	target, ok := batch.currentOrigin(entry.target, current)
	if !ok {
		return nil, protocol.ErrContentModified
	}
	doc := s.document(target.Doc).ParsedSnapshot()
	if doc == nil || doc.Scope == nil {
		return nil, protocol.ErrContentModified
	}
	sym := symbolAtOffset(doc.Scope, target.Span.Offset)
	if sym == nil || sym.DeclSpan != target.Span {
		return nil, protocol.ErrContentModified
	}
	if ctx.Err() != nil {
		return nil, protocol.ErrRequestCancelled
	}
	result.Documentation = s.completionDocumentation(doc, sym, batch.prefix+entry.label)
	if ctx.Err() != nil {
		return nil, protocol.ErrRequestCancelled
	}
	if s.ws.Generation() != generation {
		return nil, protocol.ErrContentModified
	}
	return &result, nil
}

// currentOrigin accepts continued identifier typing and translates a forward
// declaration's span into the newer source used by DocumentationOf.
func (b *completionBatch) currentOrigin(target symbols.Origin, current *model.Document) (symbols.Origin, bool) {
	if current == nil || current.Kind() != b.document.Kind() {
		return symbols.Origin{}, false
	}
	if current == b.document {
		return target, true
	}
	before, after := b.document.Content[:b.wordStart], b.document.Content[b.offset:]
	content := current.Content
	if len(content) < len(before)+len(after) || !bytes.HasPrefix(content, before) || !bytes.HasSuffix(content, after) {
		return symbols.Origin{}, false
	}
	for _, ch := range content[len(before) : len(content)-len(after)] {
		if !isIdentByte(ch) {
			return symbols.Origin{}, false
		}
	}
	if target.Doc == current.Name && target.Span.End() > b.wordStart {
		if target.Span.Offset < b.offset {
			return symbols.Origin{}, false
		}
		target.Span.Offset += len(content) - len(b.document.Content)
	}
	return target, true
}

func (s *Server) completionDocumentation(doc *model.Document, sym *symbols.Symbol, reference string) *protocol.MarkupContent {
	signature := completionSignature(doc, sym)
	declaration := symbols.FQNOf(sym)
	file := filepath.Base(sym.DocName)
	docs, notes := s.ws.DocumentationOf(sym), leadingNotes(doc.Content, sym.LeadingTrivia)
	if s.wantsMarkdownCompletion() {
		value := markdownBlock(signature) + "\n\nCompletion: " + markdownInline(reference) +
			"  \nDeclaration: " + markdownInline(declaration) + "  \nSource: " + markdownInline(file)
		if prose := documentationProse(docs, notes); prose != "" {
			value += "\n\n---\n\n" + prose
		}
		return &protocol.MarkupContent{Kind: protocol.MarkupKindMarkdown, Value: value}
	}
	value := signature + "\n\nCompletion: " + reference + "\nDeclaration: " + declaration + "\nSource: " + file
	if prose := documentationText(docs, notes); prose != "" {
		value += "\n\n" + prose
	}
	return &protocol.MarkupContent{Kind: protocol.MarkupKindPlainText, Value: value}
}

func completionSignature(doc *model.Document, sym *symbols.Symbol) string {
	span := sym.DeclSpan
	end := span.End()
	if body, ok := bodyOf(doc.Content, span); ok {
		end = body.Offset
	}
	if span.Offset < 0 || end > len(doc.Content) || span.Offset >= end {
		return sym.Notation() + " " + sym.Name
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(string(doc.Content[span.Offset:end])), ";"))
}

func markdownFence(text string, minimum int) string {
	longest, run := 0, 0
	for _, char := range text {
		if char == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	if longest+1 > minimum {
		minimum = longest + 1
	}
	return strings.Repeat("`", minimum)
}

func markdownInline(text string) string {
	fence := markdownFence(text, 1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}
	return fence + text + fence
}

func markdownBlock(text string) string {
	fence := markdownFence(text, 3)
	return fence + "sysml\n" + text + "\n" + fence
}

// bindCompletion records the new items a single declaration yielded after
// deduplication: its visible name, its short name, or its qualified spelling.
func (c *completionItems) bindCompletion(s *Server, sym *symbols.Symbol, first int) {
	if first == len(c.items) {
		return
	}
	target := s.ws.AliasTarget(sym).Origin()
	if !target.Located() {
		return
	}
	for i := first; i < len(c.items); i++ {
		c.batch.entries[i] = completionEntry{label: c.items[i].Label, target: target}
	}
}

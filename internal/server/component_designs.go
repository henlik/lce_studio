package server

import (
	"net/http"
	"software-studio/internal/componentdesign"
)

// These endpoints check an editable, self-contained document. They do not query
// installed catalogs or install artifacts; prepared execution uses the existing
// pure component evaluation API and its immutable evidence format.
func (s *Server) componentDesignsAPI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/component-designs/check" && r.URL.Path != "/api/component-designs/prepare" {
		fail(w, 404, "Component design route not found.", nil)
		return
	}
	if !method(w, r, http.MethodPost) {
		return
	}
	var document componentdesign.Document
	if !decode(w, r, &document) {
		return
	}
	ctx, done, ok := s.componentComputation(w, r)
	if !ok {
		return
	}
	defer done()
	if err := ctx.Err(); err != nil {
		componentExecutionError(w, ctx, err)
		return
	}
	result := componentdesign.Prepare(document)
	if err := ctx.Err(); err != nil {
		componentExecutionError(w, ctx, err)
		return
	}
	if r.URL.Path == "/api/component-designs/check" {
		result.Bundle = nil
	}
	respond(w, http.StatusOK, result)
}

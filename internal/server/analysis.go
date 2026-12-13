package server

import (
	"net/http"

	"software-studio/internal/model"
)

// Portable analysis models are offered without installing or replacing any draft.
func (s *Server) analysisExamples(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	respond(w, http.StatusOK, model.ExampleSchedulingAnalysisBundles())
}

package server

import (
	"net/http"

	"software-studio/internal/componentdesign"
	"software-studio/internal/model"
)

func (s *Server) collectionSchedulingComponents(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	examples := model.ExampleCollectionSchedulingBundles()
	examples = append(examples, model.ExampleCollectionSchedulingAnalysisBundles()...)
	respond(w, http.StatusOK, examples)
}

func (s *Server) collectionSchedulingStates(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	respond(w, http.StatusOK, model.ExampleCollectionSchedulingStates())
}

func (s *Server) collectionSchedulingWorkspace(w http.ResponseWriter, r *http.Request) {
	if !method(w, r, http.MethodGet) {
		return
	}
	examples := model.ExampleCollectionSchedulingStates()
	respond(w, http.StatusOK, componentdesign.CollectionSchedulingDocument(examples[0]))
}

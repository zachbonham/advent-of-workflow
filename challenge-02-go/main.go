package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dapr/durabletask-go/workflow"
	"github.com/dapr/go-sdk/client"
)

// defaultCrate is the challenge's fixed input. POST /start with no body uses it.
var defaultCrate = CrateOrder{
	CrateID: "CR-7",
	Toys:    []string{"TRAIN", "DOLL", "KITE", "ROBOT", "YOYO", "DRUM"},
}

type runResponse struct {
	InstanceID string         `json:"instanceId"`
	Status     string         `json:"status"`
	Output     *CrateManifest `json:"output"`
}

func main() {
	registry := workflow.NewRegistry()
	must(registry.AddWorkflow(AssemblyBayWorkflow))
	must(registry.AddActivity(ManufactureActivity))

	wfClient, err := client.NewWorkflowClient()
	must(err)

	ctx := context.Background()
	must(wfClient.StartWorker(ctx, registry))

	mux := http.NewServeMux()

	// Schedules one workflow instance, waits for it to finish and returns its output.
	mux.HandleFunc("POST /start", func(w http.ResponseWriter, r *http.Request) {
		crate := defaultCrate
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&crate); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}

		instanceID := "crate-" + crate.CrateID + "-" + shortID()
		if _, err := wfClient.ScheduleWorkflow(r.Context(), "AssemblyBayWorkflow",
			workflow.WithInstanceID(instanceID), workflow.WithInput(crate)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		waitCtx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		meta, err := wfClient.WaitForWorkflowCompletion(waitCtx, instanceID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusGatewayTimeout)
			return
		}
		writeJSON(w, toResponse(instanceID, meta))
	})

	mux.HandleFunc("GET /status/{instanceId}", func(w http.ResponseWriter, r *http.Request) {
		instanceID := r.PathValue("instanceId")
		meta, err := wfClient.FetchWorkflowMetadata(r.Context(), instanceID, workflow.WithFetchPayloads(true))
		if err != nil || meta == nil || meta.InstanceId == "" {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, toResponse(instanceID, meta))
	})

	addr := ":" + envOr("APP_PORT", "5202")
	log.Printf("Listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// toResponse shapes workflow metadata like the .NET version: { instanceId, status, output }.
func toResponse(instanceID string, meta *workflow.WorkflowMetadata) runResponse {
	resp := runResponse{InstanceID: instanceID, Status: titleCase(meta.String())}
	if meta.Output != nil && meta.Output.GetValue() != "" {
		var manifest CrateManifest
		if json.Unmarshal([]byte(meta.Output.GetValue()), &manifest) == nil {
			resp.Output = &manifest
		}
	}
	return resp
}

// titleCase turns "COMPLETED" into "Completed" to match the .NET status names.
func titleCase(s string) string {
	if s == "" {
		return s
	}
	return s[:1] + strings.ToLower(s[1:])
}

func shortID() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

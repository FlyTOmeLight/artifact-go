package sdk_test

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	frameworkerrors "github.com/FlyTOmeLight/server-go/errors"

	artifact "github.com/FlyTOmeLight/artifact-go/sdk/go/artifactv1"
	storage "github.com/FlyTOmeLight/artifact-go/sdk/go/storagev1"
)

func TestSDKBoundsLargeHTTPErrorBodies(t *testing.T) {
	for _, tc := range []struct {
		name       string
		compressed bool
		request    func(*testing.T, http.HandlerFunc) error
	}{
		{name: "artifact-text", request: func(t *testing.T, handler http.HandlerFunc) error {
			client := clientFor(t, handler, 3*time.Second)
			_, err := client.CreateArtifact(t.Context(), &artifact.CreateArtifactRequest{})
			return err
		}},
		{name: "storage-gzip", compressed: true, request: func(t *testing.T, handler http.HandlerFunc) error {
			client := storageClientFor(t, handler, 3*time.Second)
			_, err := client.CreateTenantBucket(t.Context(), &storage.CreateTenantBucketRequest{})
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			closed := make(chan struct{})
			err := tc.request(t, func(w http.ResponseWriter, r *http.Request) {
				defer close(closed)
				w.Header().Set("Content-Type", "text/html")
				w.Header().Set("Request-ID", "oversized-error")
				if tc.compressed {
					w.Header().Set("Content-Encoding", "gzip")
				}
				w.WriteHeader(http.StatusBadGateway)
				body := strings.Repeat("x", 128<<10)
				if tc.compressed {
					compressed := gzip.NewWriter(w)
					defer compressed.Close()
					_, _ = io.WriteString(compressed, body)
					_ = compressed.Flush()
				} else {
					_, _ = io.WriteString(w, body)
				}
				_ = http.NewResponseController(w).Flush()
				// Keep the stream open so reading all of it would hit the SDK timeout.
				<-r.Context().Done()
			})
			var detail *frameworkerrors.Error
			if !errors.As(err, &detail) || detail.Code != "HTTPError" ||
				detail.StatusCode != http.StatusBadGateway || detail.Status != http.StatusBadGateway ||
				detail.RequestID != "oversized-error" {
				t.Fatalf("expected bounded HTTP error with status and request ID, got %v", err)
			}
			select {
			case <-closed:
			case <-time.After(time.Second):
				t.Fatal("oversized error stream was left open")
			}
		})
	}
}

func TestSDKKeepsLargeSuccessfulResponses(t *testing.T) {
	t.Run("artifact version payload", func(t *testing.T) {
		payload := `{"data":"` + strings.Repeat("x", 192<<10) + `"}`
		client := clientFor(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":"v1","payload":%s}`, payload)
		}, 0)
		result, err := client.GetVersion(t.Context(), &artifact.GetVersionRequest{
			VersionPath: artifact.VersionPath{ArtifactID: "a1", VersionID: "v1"},
		})
		if err != nil || string(result.Payload) != payload {
			t.Fatalf("large version response failed: %v", err)
		}
	})
	t.Run("storage registration batch", func(t *testing.T) {
		const count = 1000
		items := make(storage.RegisterFilesRequest, count)
		response := make(storage.RegisterFilesResponse, count)
		size := int64(0)
		for i := range count {
			key := fmt.Sprintf("request-%d", i)
			items[i] = storage.RegisterFileItem{RequestKey: key, Size: &size}
			response[i] = storage.RegisterFileResult{
				RequestKey: key,
				FileResponse: &storage.FileResponse{
					FileID: fmt.Sprintf("file-%d", i),
					State:  storage.FileUploading,
				},
			}
		}
		client := storageClientFor(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(response); err != nil {
				t.Error(err)
			}
		}, 0)
		result, err := client.RegisterFiles(t.Context(), items)
		if err != nil || len(result) != count || result[count-1].RequestKey != items[count-1].RequestKey {
			t.Fatalf("large registration response: %d items, err %v", len(result), err)
		}
	})
}

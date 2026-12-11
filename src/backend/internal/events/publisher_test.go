package events

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ratthatummanoon/CS366-MissionProgress-Service/internal/repository"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
)

func TestPublishOutboxFallback(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		response  string
		wantSaved int
	}{
		{"accepted", 200, `{"FailedEntryCount":0,"Entries":[{"EventId":"accepted-id"}]}`, 0},
		{"api_error", 503, `{"__type":"ServiceUnavailableException","message":"unavailable"}`, 1},
		{"entry_rejected", 200, `{"FailedEntryCount":1,"Entries":[{"ErrorCode":"InternalFailure","ErrorMessage":"rejected"}]}`, 1},
		{"missing_result", 200, `{"FailedEntryCount":0,"Entries":[]}`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saved := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/x-amz-json-1.0")
				if strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".PutItem") {
					saved++
					fmt.Fprint(w, `{}`)
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.response)
			}))
			defer srv.Close()
			cfg := aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("fixture", "fixture", ""), RetryMaxAttempts: 1}
			ddb := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String(srv.URL) })
			eb := eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) { o.BaseEndpoint = aws.String(srv.URL) })
			p := NewPublisher(eb, repository.NewOutboxRepo(ddb, "fixture-outbox"))
			p.publish(context.Background(), "MissionStatusChanged", map[string]string{"mission_id": "MSN-REVIEW"})
			if saved != tc.wantSaved {
				t.Fatalf("outbox writes=%d want %d", saved, tc.wantSaved)
			}
		})
	}
}

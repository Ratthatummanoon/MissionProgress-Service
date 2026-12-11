package main

import (
	"context"
	"encoding/json"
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

func TestOutboxAcknowledgement(t *testing.T) {
	oldRepo, oldClient, oldBus := outboxRepo, ebClient, busName
	t.Cleanup(func() { outboxRepo, ebClient, busName = oldRepo, oldClient, oldBus })
	for _, tc := range []struct {
		name       string
		response   string
		retryCount int
		wantStatus string
		wantRetry  string
	}{
		{"accepted", `{"FailedEntryCount":0,"Entries":[{"EventId":"accepted-id"}]}`, 0, "SENT", "0"},
		{"rejected_retry", `{"FailedEntryCount":1,"Entries":[{"ErrorCode":"InternalFailure","ErrorMessage":"rejected"}]}`, 0, "PENDING", "1"},
		{"rejected_exhausted", `{"FailedEntryCount":1,"Entries":[{"ErrorCode":"InternalFailure","ErrorMessage":"rejected"}]}`, 4, "FAILED", "5"},
		{"missing_result", `{"FailedEntryCount":0,"Entries":[]}`, 0, "PENDING", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, retries, updates := "", "", 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/x-amz-json-1.0")
				switch {
				case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".Query"):
					fmt.Fprintf(w, `{"Items":[{"outbox_id":{"S":"review-id"},"event_type":{"S":"MissionStatusChanged"},"event_payload":{"S":"{}"},"status":{"S":"PENDING"},"retry_count":{"N":"%d"}}]}`, tc.retryCount)
				case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".UpdateItem"):
					var input struct {
						Values map[string]map[string]string `json:"ExpressionAttributeValues"`
					}
					if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
						t.Errorf("decode update: %v", err)
					}
					status, retries = input.Values[":status"]["S"], input.Values[":rc"]["N"]
					updates++
					fmt.Fprint(w, `{}`)
				default:
					fmt.Fprint(w, tc.response)
				}
			}))
			defer srv.Close()
			cfg := aws.Config{Region: "us-east-1", Credentials: credentials.NewStaticCredentialsProvider("fixture", "fixture", ""), RetryMaxAttempts: 1}
			outboxRepo = repository.NewOutboxRepo(dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) { o.BaseEndpoint = aws.String(srv.URL) }), "fixture-outbox")
			ebClient = eventbridge.NewFromConfig(cfg, func(o *eventbridge.Options) { o.BaseEndpoint = aws.String(srv.URL) })
			busName = "fixture-bus"
			if err := handler(context.Background()); err != nil {
				t.Fatal(err)
			}
			if updates != 1 || status != tc.wantStatus || retries != tc.wantRetry {
				t.Fatalf("updates=%d status=%s retries=%s; want 1 %s %s", updates, status, retries, tc.wantStatus, tc.wantRetry)
			}
		})
	}
}

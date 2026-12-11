package events

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
)

func TestValidatePutEventsResult(t *testing.T) {
	for _, tc := range []struct {
		name      string
		output    *eventbridge.PutEventsOutput
		wantError bool
	}{
		{"nil_result", nil, true},
		{"missing_entry", &eventbridge.PutEventsOutput{}, true},
		{"failed_count", &eventbridge.PutEventsOutput{FailedEntryCount: 1}, true},
		{"entry_error_without_count", &eventbridge.PutEventsOutput{Entries: []types.PutEventsResultEntry{{ErrorCode: aws.String("InternalFailure")}}}, true},
		{"missing_acknowledgement", &eventbridge.PutEventsOutput{Entries: []types.PutEventsResultEntry{{}}}, true},
		{"accepted", &eventbridge.PutEventsOutput{Entries: []types.PutEventsResultEntry{{EventId: aws.String("accepted-id")}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidatePutEventsResult(tc.output, 1); (err != nil) != tc.wantError {
				t.Fatalf("error=%v wantError=%v", err, tc.wantError)
			}
		})
	}
}

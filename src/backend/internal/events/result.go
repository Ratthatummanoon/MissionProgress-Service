package events

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
)

// ValidatePutEventsResult ตรวจผลรายรายการ เพราะ HTTP สำเร็จยังมี entry ที่ถูกปฏิเสธได้
// การยอมรับจาก EventBridge ไม่ได้ยืนยันว่าผู้รับปลายทางประมวลผลแล้ว
func ValidatePutEventsResult(output *eventbridge.PutEventsOutput, expectedEntries int) error {
	if output == nil {
		return fmt.Errorf("EventBridge returned no result")
	}
	if output.FailedEntryCount != 0 {
		return fmt.Errorf("EventBridge rejected %d entries", output.FailedEntryCount)
	}
	if len(output.Entries) != expectedEntries {
		return fmt.Errorf("EventBridge returned %d results for %d entries", len(output.Entries), expectedEntries)
	}
	for i, entry := range output.Entries {
		if aws.ToString(entry.ErrorCode) != "" || aws.ToString(entry.ErrorMessage) != "" {
			return fmt.Errorf("EventBridge rejected entry %d: %s %s", i, aws.ToString(entry.ErrorCode), aws.ToString(entry.ErrorMessage))
		}
		if aws.ToString(entry.EventId) == "" {
			return fmt.Errorf("EventBridge returned no event ID for entry %d", i)
		}
	}
	return nil
}

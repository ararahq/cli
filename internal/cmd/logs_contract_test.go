package cmd

import "testing"

func TestMessagesTableData_ReadsTheMessagesList(t *testing.T) {
	response := map[string]any{"messages": []any{map[string]any{"id": "ara_msg_1", "status": "SENT"}}}

	_, rows, found := messagesTableData(response)

	if !found || len(rows) != 1 || rows[0][0] != "ara_msg_1" {
		t.Errorf("found=%v rows=%v", found, rows)
	}
}

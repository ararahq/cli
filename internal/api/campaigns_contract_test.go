package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListCampaigns_ReadsEveryPageAndTheRealFailedCount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		id := "c" + request.URL.Query().Get("page")
		_, _ = writer.Write([]byte(`{"content":[{"id":"` + id + `","totalMessages":10,"sentCount":2,"failedCount":1}],"totalPages":2}`))
	}))
	t.Cleanup(server.Close)

	campaigns, err := NewClient(server.URL, "ara_live_x").ListCampaigns()

	if err != nil || len(campaigns) != 2 || campaigns[1].ID != "c1" {
		t.Fatalf("campaigns=%+v err=%v", campaigns, err)
	}
	// Still queued messages are not failures.
	if campaigns[0].FailedCount() != 1 {
		t.Errorf("failed = %d, want 1", campaigns[0].FailedCount())
	}
}

func TestEstimateCampaign_EscapesTheTemplateName(t *testing.T) {
	var name, count string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		name, count = request.URL.Query().Get("templateName"), request.URL.Query().Get("count")
		_, _ = writer.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	if _, err := NewClient(server.URL, "ara_live_x").EstimateCampaign("promo & cia", 3); err != nil {
		t.Fatal(err)
	}
	if name != "promo & cia" || count != "3" {
		t.Errorf("templateName=%q count=%q", name, count)
	}
}

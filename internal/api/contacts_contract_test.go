package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListContacts_EscapesTheQuery(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		got = request.URL.Query().Get("q")
		_, _ = writer.Write([]byte(`{"contacts":[]}`))
	}))
	t.Cleanup(server.Close)

	if _, err := NewClient(server.URL, "ara_live_x").ListContacts("+55 11 & co", 0, 20); err != nil {
		t.Fatal(err)
	}
	if got != "+55 11 & co" {
		t.Errorf("q = %q", got)
	}
}

func TestImportContacts_ReportsWhatWasNotImported(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte(`{"importId":"i1","created":1,"updated":2,"skipped":1,"errors":[{"index":3,"phone":null,"reason":"bad"}]}`))
	}))
	t.Cleanup(server.Close)

	result, err := NewClient(server.URL, "ara_live_x").ImportContacts([]ContactRequest{{Name: "a", Phone: "+551100000000"}})

	if err != nil || result.Created != 1 || result.Updated != 2 || result.Skipped != 1 || result.Errors[0].Index != 3 {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

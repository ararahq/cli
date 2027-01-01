package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListTemplates_ReadsEveryPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		page := request.URL.Query().Get("page")
		_, _ = writer.Write([]byte(`{"data":[{"id":"t` + page + `","name":"n","bodyPreview":"Oi {{1}}",` +
			`"providerStatus":"APPROVED","rejectionReason":null}],"pagination":{"page":` + page + `,"totalPages":2}}`))
	}))
	t.Cleanup(server.Close)

	templates, err := NewClient(server.URL, "ara_live_x").ListTemplates()

	if err != nil || len(templates) != 2 || templates[1].ID != "t1" || templates[0].Body != "Oi {{1}}" {
		t.Fatalf("templates=%+v err=%v", templates, err)
	}
}

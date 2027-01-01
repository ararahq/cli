package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSendMessage_OtherChannels(t *testing.T) {
	cases := map[string]struct {
		request SendMessageRequest
		want    string
	}{
		"email keeps the address": {
			SendMessageRequest{Receiver: "a@example.com", Channel: "email", Subject: "s", HTML: "<p>x</p>", ReplyToEmail: "b@example.com"},
			`{"receiver":"a@example.com","channel":"email","subject":"s","html":"\u003cp\u003ex\u003c/p\u003e","replyToEmail":"b@example.com"}`,
		},
		"sms has no whatsapp prefix": {
			SendMessageRequest{Receiver: "551100000000", Channel: "SMS", Body: "hi"},
			`{"receiver":"+551100000000","body":"hi","channel":"SMS"}`,
		},
		"whatsapp media and sender": {
			SendMessageRequest{Receiver: "+551100000000", Body: "hi", MediaURL: "https://x/a.png", Sender: "+551100000001"},
			`{"receiver":"whatsapp:+551100000000","body":"hi","media_url":"https://x/a.png","sender":"+551100000001"}`,
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			var got string
			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				body, _ := io.ReadAll(request.Body)
				got = string(body)
				_, _ = writer.Write([]byte(`{}`))
			}))
			t.Cleanup(server.Close)

			if _, err := NewClient(server.URL, "ara_live_x").SendMessage(testCase.request); err != nil {
				t.Fatal(err)
			}
			if got != testCase.want {
				t.Errorf("body = %s\nwant   %s", got, testCase.want)
			}
		})
	}
}

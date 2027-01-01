package cmd

import "testing"

func TestValidateSendFlags_ChannelsAndMedia(t *testing.T) {
	reset := func() {
		sendToFlag, sendTemplateFlag, sendBodyFlag, sendHTMLFlag, sendChannelFlag, sendMediaURLFlag = "", "", "", "", "", ""
	}
	t.Cleanup(reset)
	cases := []struct {
		name                                 string
		template, body, html, channel, media string
		valid                                bool
	}{
		{"html email", "", "", "<p>x</p>", "email", "", true},
		{"template and html", "t", "", "<p>x</p>", "email", "", false},
		{"unknown channel", "", "hi", "", "telegram", "", false},
		{"media with caption", "", "hi", "", "", "https://x/a.png", true},
		{"media without body", "t", "", "", "", "https://x/a.png", false},
	}
	for _, testCase := range cases {
		reset()
		sendToFlag = "+551100000000"
		sendTemplateFlag, sendBodyFlag, sendHTMLFlag = testCase.template, testCase.body, testCase.html
		sendChannelFlag, sendMediaURLFlag = testCase.channel, testCase.media
		if err := validateSendFlags(); (err == nil) != testCase.valid {
			t.Errorf("%s: err = %v", testCase.name, err)
		}
	}
}

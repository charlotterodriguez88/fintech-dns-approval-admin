package main

import "testing"

func TestAllowChangeRequiresApprovalAndKnownDNSRecord(t *testing.T) {
	tests := []struct {
		name  string
		input ChangeRequest
		want  bool
	}{
		{"approved TXT", ChangeRequest{Domain: "pay.example", Name: "_dmarc", RecordType: "TXT", Content: "v=DMARC1", Approved: true}, true},
		{"unapproved", ChangeRequest{Domain: "pay.example", Name: "api", RecordType: "A", Content: "192.0.2.10"}, false},
		{"unknown type", ChangeRequest{Domain: "pay.example", Name: "api", RecordType: "SPF", Content: "v=spf1", Approved: true}, false},
		{"empty content", ChangeRequest{Domain: "pay.example", Name: "api", RecordType: "A", Approved: true}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := allowChange(test.input); got != test.want {
				t.Fatalf("allowChange() = %v, want %v", got, test.want)
			}
		})
	}
}

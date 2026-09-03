package urns_test

import (
	"strings"
	"testing"

	"github.com/nyaruka/gocommon/urns"
	"github.com/stretchr/testify/assert"
)

func TestIsWhatsAppBSUID(t *testing.T) {
	assert.True(t, urns.IsWhatsAppBSUID("whatsapp:US.abc123"))
	assert.True(t, urns.IsWhatsAppBSUID("whatsapp:RW.1A2B3C"))

	assert.False(t, urns.IsWhatsAppBSUID("whatsapp:12065551212"))
	assert.False(t, urns.IsWhatsAppBSUID("whatsapp:us.abc123"))
	assert.False(t, urns.IsWhatsAppBSUID("tel:+12065551212"))
}

func TestWhatsAppBSUID(t *testing.T) {
	tcs := []struct {
		path    string
		valid   bool
		isBSUID bool
	}{
		{"5511987654321", true, false},
		{"250788123123", true, false},
		{"US.13491208655302741918", true, true},
		{"BR.abcDEF123", true, true},
		{"US." + strings.Repeat("a", 128), true, true},
		{"US." + strings.Repeat("a", 129), false, false},
		{"US.ENT.11815799212886844830", false, false},
		{"BRA.abc123", false, false},
		{"US.abc-123", false, false},
		{"US.", false, false},
	}

	for _, tc := range tcs {
		u, err := urns.New(urns.WhatsApp, tc.path)
		if tc.valid {
			assert.NoError(t, err, "expected to accept %s", tc.path)
			assert.Equal(t, tc.isBSUID, urns.IsWhatsAppBSUID(u), "IsWhatsAppBSUID for %s", tc.path)
		} else {
			assert.Error(t, err, "expected to reject %s", tc.path)
		}
	}

	assert.Equal(t, urns.URN("whatsapp:BR.abcDEF123"), urns.URN("whatsapp:br.abcDEF123").Normalize())
	assert.Equal(t, urns.URN("whatsapp:5511987654321"), urns.URN("whatsapp:5511987654321").Normalize())
}

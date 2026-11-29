package push

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidEndpoint(t *testing.T) {
	valid := []string{
		"https://fcm.googleapis.com/fcm/send/abc:def",
		"https://updates.push.services.mozilla.com/wpush/v2/gAAAA",
		"https://web.push.apple.com/QGuQyavXutnMH",
		"https://wns2-db5p.notify.windows.com/w/?token=abc",
		"https://FCM.googleapis.com/fcm/send/abc",
	}
	for _, e := range valid {
		assert.True(t, ValidEndpoint(e), e)
	}

	invalid := []string{
		"",
		"http://fcm.googleapis.com/fcm/send/abc",
		"https://localhost/push",
		"https://127.0.0.1/push",
		"https://169.254.169.254/latest/meta-data",
		"https://fcm.googleapis.com.evil.example/push",
		"https://evilfcm.googleapis.com.example/push",
		"https://notpush.apple.com.attacker.io/x",
		"https://user:pass@fcm.googleapis.com/fcm/send/abc",
		"https://fcm.googleapis.com:8443/fcm/send/abc",
		"https://xnotify.windows.com/x",
		"file:///etc/passwd",
		"https://fcm.googleapis.com/" + strings.Repeat("a", maxEndpointLength),
	}
	for _, e := range invalid {
		assert.False(t, ValidEndpoint(e), e)
	}
}

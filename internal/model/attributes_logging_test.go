package model

import (
	"fmt"
	"strings"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func captureLog(t *testing.T) *observer.ObservedLogs {
	t.Helper()
	core, logs := observer.New(zap.DebugLevel)
	previous := log
	log = zap.New(core)
	t.Cleanup(func() { log = previous })
	return logs
}

func TestSecretAttributeContentIsReadWithoutLoggingIt(t *testing.T) {
	const secret = "test-secret"
	tests := map[string]struct {
		content    string
		want       string
		wantLogged int
	}{
		"string":  {content: `{"data":"test-secret"}`, want: secret},
		"object":  {content: `{"data":{"secret":"test-secret"}}`, want: secret},
		"invalid": {content: `{"data":["test-secret"]}`, wantLogged: 1},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			logs := captureLog(t)

			content := unmarshalAttributeContent([]byte(tc.content), SECRET).(SecretAttributeContent)

			if content.Data.Secret != tc.want {
				t.Errorf("secret: got %q, want %q", content.Data.Secret, tc.want)
			}
			if logs.Len() != tc.wantLogged {
				t.Errorf("log entries: got %d, want %d", logs.Len(), tc.wantLogged)
			}
			for _, entry := range logs.All() {
				if logged := fmt.Sprint(entry.Message, entry.ContextMap()); strings.Contains(logged, secret) {
					t.Errorf("the log contains the secret: %s", logged)
				}
			}
		})
	}
}

func TestInvalidAttributePropertiesAreLoggedWithoutTheContent(t *testing.T) {
	logs := captureLog(t)

	UnmarshalAttributes([]byte(`[{"uuid":"` + AUTHORITY_ROLE_SECRET_ATTR + `","name":"role_secret","type":"data",` +
		`"contentType":"secret","content":[{"data":"test-secret"}],"properties":"invalid"}]`))

	if logs.Len() != 1 {
		t.Fatalf("log entries: got %d, want 1", logs.Len())
	}
	if logged := fmt.Sprint(logs.All()[0].ContextMap()); strings.Contains(logged, "test-secret") {
		t.Errorf("the log contains the secret: %s", logged)
	}
}

func TestOutOfRangeNumberIsNotLogged(t *testing.T) {
	const number = "987654321e999"
	tests := map[string]func(){
		"object content": func() {
			unmarshalAttributeContent([]byte(`{"data":{"token":`+number+`}}`), OBJECT)
		},
		"callback": func() {
			UnmarshalAttributes([]byte(`[{"name":"role_secret","type":"data","contentType":"secret",` +
				`"attributeCallback":{"mappings":[{"value":` + number + `}]}}]`))
		},
	}
	for name, read := range tests {
		t.Run(name, func(t *testing.T) {
			logs := captureLog(t)

			read()

			if logs.Len() != 1 {
				t.Fatalf("log entries: got %d, want 1", logs.Len())
			}
			entry := logs.All()[0]
			if logged := fmt.Sprint(entry.Message, entry.ContextMap()); strings.Contains(logged, number) {
				t.Errorf("the log contains the number: %s", logged)
			}
		})
	}
}

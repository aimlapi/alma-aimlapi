package app

import (
	"net/url"
	"testing"

	"github.com/yetone/alma/desktop-native/internal/api"
)

// The AI/ML API card is an OpenAI-compatible custom provider on its own
// host: the key the user pastes is sent to api.aimlapi.com and nowhere else.
func TestProvAIMLAPIPreset(t *testing.T) {
	d := provPredefByID("aimlapi")
	if d == nil {
		t.Fatal("no aimlapi preset")
	}
	if d.name != "AI/ML API" || d.typ != "custom" {
		t.Fatalf("preset = %q/%q, want AI/ML API/custom", d.name, d.typ)
	}
	u, err := url.Parse(d.baseURL)
	if err != nil || u.Scheme != "https" || u.Host != "api.aimlapi.com" || u.Path != "/v1" {
		t.Fatalf("baseURL = %q, want https://api.aimlapi.com/v1", d.baseURL)
	}
	if len(d.models) == 0 {
		t.Fatal("no starter models")
	}
	if provPredefOrder("aimlapi") != provPredefOrder("openrouter")+1 {
		t.Fatal("aimlapi should sit right after openrouter")
	}
	if l, ok := provAPIKeyLinks["aimlapi"]; !ok || l[0] != "https://aimlapi.com/app/keys" {
		t.Fatalf("key link = %v", l)
	}

	b := provPredefBody(d, "k-1")
	want := map[string]any{"id": "aimlapi", "type": "custom", "apiKey": "k-1", "baseURL": "https://api.aimlapi.com/v1", "apiFormat": "openai-chat"}
	for k, v := range want {
		if b[k] != v {
			t.Errorf("body[%s] = %v, want %v", k, b[k], v)
		}
	}
	if _, ok := b["icon"]; ok {
		t.Error("aimlapi borrows magpie's icon")
	}
	// magpie keeps what it sent before
	if m := provPredefBody(provPredefByID("magpie"), ""); m["apiFormat"] != "openai-chat" || m["icon"] != provMagpieIconID || m["apiKey"] != magpieGatewayAPIKey {
		t.Errorf("magpie body changed: %v", m)
	}
}

// Users' own custom providers stay custom: the card holds only its own
// record, not one with no address or one they added by hand.
func TestProvAIMLAPICardLeavesCustomProvidersAlone(t *testing.T) {
	d := provPredefByID("aimlapi")
	st := &provState{list: []api.ProvConfig{
		{ID: "c1", Name: "Mine", Type: "custom"},
		{ID: "c2", Name: "aiml by hand", Type: "custom", BaseURL: "https://api.aimlapi.com/v1"},
		{ID: "c3", Name: "Local", Type: "custom", BaseURL: "http://box:8000/v1"},
	}}
	if got := st.forPredef(d); got != nil {
		t.Fatalf("aimlapi card claims %v", got.ID)
	}
	if n := len(st.customList()); n != 3 {
		t.Fatalf("custom list has %d, want 3", n)
	}
	st.list = append(st.list, api.ProvConfig{ID: "aimlapi", Name: "AI/ML API", Type: "custom", BaseURL: "https://api.aimlapi.com/v1"})
	if got := st.forPredef(d); got == nil || got.ID != "aimlapi" {
		t.Fatalf("aimlapi card claims %v, want its own record", got)
	}
	if n := len(st.customList()); n != 3 {
		t.Fatalf("custom list has %d, want 3", n)
	}
}

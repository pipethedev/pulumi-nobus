package nobusapi

import (
	"encoding/json"
	"testing"
)

func TestStringOrIDUnmarshal(t *testing.T) {
	var a struct {
		Image stringOrID `json:"image"`
	}
	if err := json.Unmarshal([]byte(`{"image":"img-1"}`), &a); err != nil || string(a.Image) != "img-1" {
		t.Fatalf("%v %#v", err, a)
	}
	if err := json.Unmarshal([]byte(`{"image":{"id":"img-2"}}`), &a); err != nil || string(a.Image) != "img-2" {
		t.Fatalf("%v %#v", err, a)
	}
	if err := json.Unmarshal([]byte(`{"image":null}`), &a); err != nil || string(a.Image) != "" {
		t.Fatalf("%v %#v", err, a)
	}
	if err := json.Unmarshal([]byte(`{"image":1}`), &a); err == nil {
		t.Fatal("expected error for numeric image")
	}
}

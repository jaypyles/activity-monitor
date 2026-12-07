package api

import "testing"

func TestParseSendInputWrappedPayload(t *testing.T) {
	in, err := parseSendInput([]byte(`{"label":"x","payload":{"embeds":[{"title":"hi"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if in.Label != "x" {
		t.Fatalf("label=%q", in.Label)
	}
	if string(in.Payload) != `{"embeds":[{"title":"hi"}]}` {
		t.Fatalf("payload=%s", in.Payload)
	}
}

func TestParseSendInputFlatDiscordBody(t *testing.T) {
	in, err := parseSendInput([]byte(`{"content":"hello","embeds":[{"title":"e"}],"wait":true}`))
	if err != nil {
		t.Fatal(err)
	}
	if !in.Wait {
		t.Fatal("expected wait")
	}
	if string(in.Payload) != `{"content":"hello","embeds":[{"title":"e"}]}` {
		t.Fatalf("payload=%s", in.Payload)
	}
}

func TestParseSendInputNotifyFalse(t *testing.T) {
	in, err := parseSendInput([]byte(`{"notify":false,"label":"quiet","payload":{"content":"log"}}`))
	if err != nil {
		t.Fatal(err)
	}
	if !in.SkipNotify {
		t.Fatal("expected SkipNotify")
	}
}

func TestParseSendInputRejectsMetaOnly(t *testing.T) {
	_, err := parseSendInput([]byte(`{"label":"only"}`))
	if err == nil {
		t.Fatal("expected error")
	}
}
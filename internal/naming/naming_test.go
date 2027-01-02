package naming

import "testing"

func TestTagCodecAndNames(t *testing.T) {
	codec, err := NewTagCodec(DefaultSeed)
	if err != nil {
		t.Fatal(err)
	}
	if tag := codec.TagForSlot(1); tag != "DrFj" {
		t.Fatalf("TagForSlot(1) = %q, want DrFj", tag)
	}
	if slot, ok := codec.SlotForTag("DrFj"); !ok || slot != 1 {
		t.Fatalf("SlotForTag(DrFj) = %d, %v", slot, ok)
	}
	if got := LocaleIdentifierCode("zh-CN"); got != "CN" {
		t.Fatalf("LocaleIdentifierCode(zh-CN) = %q", got)
	}
	if got := MessageVarName("en-US", "Hello world", "DrFj"); got != "EN_DrFj_hello_world" {
		t.Fatalf("MessageVarName = %q", got)
	}
	if got := MessageVarName("zh-CN", "美好的一天", "eH3P"); got != "CN_eH3P_美好的一天" {
		t.Fatalf("MessageVarName unicode = %q", got)
	}
	if _, err := NewTagCodec("line\nbreak"); err == nil {
		t.Fatal("structured seed must be rejected")
	}
}

func TestDefaultSeedStable(t *testing.T) {
	if DefaultSeed != "ai18n" {
		t.Fatalf("DefaultSeed = %q, want %q (built-in default seed policy)", DefaultSeed, "ai18n")
	}
	codec, err := NewTagCodec(DefaultSeed)
	if err != nil {
		t.Fatalf("NewTagCodec(DefaultSeed): %v", err)
	}
	if slot, ok := codec.SlotForTag("DrFj"); !ok || slot != 1 {
		t.Fatalf("default-seed tag stability broken: SlotForTag(DrFj) = %d, %v", slot, ok)
	}
}

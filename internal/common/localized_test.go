package common

import (
	"testing"
)

func TestLangFromLCID_ChinesePrimary(t *testing.T) {
	// LANG_CHINESE = 0x04；PRIMARYLANGID(lcid) = lcid & 0x3FF
	cases := []struct {
		lcid uint32
		want string
	}{
		{0x0804, "zh"}, // zh-CN
		{0x0404, "zh"}, // zh-TW
		{0x0C04, "zh"}, // zh-HK
		{0x0004, "zh"}, // zh 中性
	}
	for _, c := range cases {
		if got := langFromLCID(c.lcid); got != c.want {
			t.Errorf("langFromLCID(0x%04X) = %q, want %q", c.lcid, got, c.want)
		}
	}
}

func TestLangFromLCID_NonChinesePrimary(t *testing.T) {
	cases := []struct {
		lcid uint32
		want string
	}{
		{0x0409, "en"}, // en-US
		{0x040C, "en"}, // fr-FR
		{0x0411, "en"}, // ja-JP
		{0x0000, "en"}, // neutral
	}
	for _, c := range cases {
		if got := langFromLCID(c.lcid); got != c.want {
			t.Errorf("langFromLCID(0x%04X) = %q, want %q", c.lcid, got, c.want)
		}
	}
}

func TestLCreatesBilingualText(t *testing.T) {
	lt := L("应急响应基础采集")

	if lt["zh"] != "应急响应基础采集" {
		t.Errorf(`L("...")["zh"] = %q, want original string`, lt["zh"])
	}
	if lt["en"] != "应急响应基础采集" {
		t.Errorf(`L("...")["en"] = %q, want original string`, lt["en"])
	}
	if len(lt) != 2 {
		t.Errorf("L should create exactly 2 entries, got %d", len(lt))
	}
}

func TestString_ReturnsZh(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.String(); got != "中文名" {
		t.Errorf("String() = %q, want %q", got, "中文名")
	}
}

func TestString_FallsBackToEn(t *testing.T) {
	lt := LocalizedText{"en": "english name"}
	if got := lt.String(); got != "english name" {
		t.Errorf("String() = %q, want %q", got, "english name")
	}
}

func TestString_Nil_ReturnsEmpty(t *testing.T) {
	var lt LocalizedText
	if got := lt.String(); got != "" {
		t.Errorf("String() on nil = %q, want %q", got, "")
	}
}

func TestPick_CP936_ReturnsZh(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.Pick(936); got != "中文名" {
		t.Errorf("Pick(936) = %q, want %q", got, "中文名")
	}
}

func TestPick_CP437_ReturnsEn(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.Pick(437); got != "english name" {
		t.Errorf("Pick(437) = %q, want %q", got, "english name")
	}
}

func TestPick_UnknownCP_FallsbackToEn(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.Pick(999); got != "english name" {
		t.Errorf("Pick(999) = %q, want %q", got, "english name")
	}
}

func TestPick_MissingEn_FallsbackToZh(t *testing.T) {
	lt := LocalizedText{"zh": "中文名"}
	if got := lt.Pick(437); got != "中文名" {
		t.Errorf("Pick(437) with no en = %q, want %q", got, "中文名")
	}
}

func TestPick_Nil_ReturnsEmpty(t *testing.T) {
	var lt LocalizedText
	if got := lt.Pick(65001); got != "" {
		t.Errorf("Pick(65001) on nil = %q, want %q", got, "")
	}
}

func TestPickLang_ExactLang(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.PickLang("zh"); got != "中文名" {
		t.Errorf("PickLang(zh) = %q, want %q", got, "中文名")
	}
	if got := lt.PickLang("en"); got != "english name" {
		t.Errorf("PickLang(en) = %q, want %q", got, "english name")
	}
}

func TestPickLang_MissingLang_FallsBackToEn(t *testing.T) {
	lt := LocalizedText{"zh": "中文名", "en": "english name"}
	if got := lt.PickLang("fr"); got != "english name" {
		t.Errorf("PickLang(fr) = %q, want %q", got, "english name")
	}
}

func TestPickLang_NoEn_FallsBackToZh(t *testing.T) {
	lt := LocalizedText{"zh": "中文名"}
	if got := lt.PickLang("en"); got != "中文名" {
		t.Errorf("PickLang(en) with no en = %q, want %q", got, "中文名")
	}
}

func TestPickLang_EmptyVariantSkipped(t *testing.T) {
	lt := LocalizedText{"zh": "", "en": "english name"}
	if got := lt.PickLang("zh"); got != "english name" {
		t.Errorf("PickLang(zh) with empty zh = %q, want %q", got, "english name")
	}
}

func TestPickLang_Nil_ReturnsEmpty(t *testing.T) {
	var lt LocalizedText
	if got := lt.PickLang("en"); got != "" {
		t.Errorf("PickLang(en) on nil = %q, want %q", got, "")
	}
}

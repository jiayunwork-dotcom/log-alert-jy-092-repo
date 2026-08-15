package services

import (
	"testing"

	"log-alert/models"
)

func TestParseLog_NilRuleMarksSuccess(t *testing.T) {
	_, ok := ParseLog("hello", nil)
	if !ok {
		t.Fatal("nil parse rule should still count as success")
	}
}

func TestParseLog_InvalidJSONFails(t *testing.T) {
	_, ok := ParseLog("not-json", &models.ParseRule{RuleType: "json"})
	if ok {
		t.Fatal("invalid JSON should not parse successfully")
	}
}

func TestParseLog_BadRegexFails(t *testing.T) {
	_, ok := ParseLog("x", &models.ParseRule{RuleType: "regex", Pattern: "("})
	if ok {
		t.Fatal("invalid regex pattern should not parse successfully")
	}
}

func TestParseLog_RegexNoMatchFails(t *testing.T) {
	_, ok := ParseLog("info ok", &models.ParseRule{RuleType: "regex", Pattern: `^ERROR`})
	if ok {
		t.Fatal("non-matching regex should not parse successfully")
	}
}

func TestParseLog_UnknownTypeStillSuccess(t *testing.T) {
	_, ok := ParseLog("hello", &models.ParseRule{RuleType: "unknown"})
	if !ok {
		t.Fatal("unknown rule type should count as success")
	}
}

package bot_management_test

import (
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/bot_management"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBotManagementUpdateFromAPIModelPreservesConfiguredFieldsMissingFromResponse(t *testing.T) {
	model := bot_management.BotManagementModel{
		BmCookieEnabled:  types.BoolValue(true),
		SBFMVerifiedBots: types.StringValue("allow"),
	}

	model.UpdateFromAPIModel(bot_management.BotManagementAPIModel{})

	if model.BmCookieEnabled.IsNull() || model.BmCookieEnabled.IsUnknown() {
		t.Fatal("expected bm_cookie_enabled to remain configured when API response omits it")
	}

	if !model.BmCookieEnabled.ValueBool() {
		t.Fatalf("expected bm_cookie_enabled to remain true, got %t", model.BmCookieEnabled.ValueBool())
	}

	if model.SBFMVerifiedBots.IsNull() || model.SBFMVerifiedBots.IsUnknown() {
		t.Fatal("expected sbfm_verified_bots to remain configured when API response omits it")
	}

	if got := model.SBFMVerifiedBots.ValueString(); got != "allow" {
		t.Fatalf("expected sbfm_verified_bots to remain allow, got %q", got)
	}
}

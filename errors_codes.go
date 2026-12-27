package warmbly

// More stable codes for [Error.HasCode], beside those declared in errors.go and
// next to the services that raise them. New codes may appear.
const (
	// ErrCodeLeadAlreadyHeld is a 409: the pause asked for a free lead
	// ([CampaignLeadPauseParams.OnlyIfUnheld] or an expected nil hold) and the
	// lead is held.
	ErrCodeLeadAlreadyHeld = "lead_already_held"
	// ErrCodeLeadHoldChanged is a 409: a different hold is live on the lead than
	// the expected one. Nothing changed.
	ErrCodeLeadHoldChanged = "lead_hold_changed"
	// ErrCodeLeadHoldNotResumable is a 409: the lead waits for review or for a
	// send to be confirmed, which a resume does not lift.
	ErrCodeLeadHoldNotResumable = "lead_hold_not_resumable"
	// ErrCodeCampaignSegmentsNotInitial is a 409 from
	// [CampaignService.LinkInitialSegments]: the campaign is not a draft without
	// linked segments.
	ErrCodeCampaignSegmentsNotInitial = "campaign_segments_not_initial"
	// ErrCodeTestAttachmentsChanged is a 409: the files a test email's step
	// sends are not the ones in [TestEmailParams.ExpectedAttachmentIDs]. Nothing
	// was sent.
	ErrCodeTestAttachmentsChanged = "test_attachments_changed"
	// ErrCodeContactImportDraftChanged is a 409: the import draft was saved
	// again since the revision named. Read it again before writing.
	ErrCodeContactImportDraftChanged = "contact_import_draft_changed"
	// ErrCodeAutomationChanged is a 409: the automation was saved again since
	// [AutomationTestParams.ExpectedUpdatedAt]. Nothing ran.
	ErrCodeAutomationChanged = "automation_changed"
	// ErrCodeDraftChanged is a 409 from
	// [UniboxService.ApproveReviewedAgentDraft]: the draft changed since it was
	// reviewed. Nothing was sent.
	ErrCodeDraftChanged = "draft_changed"
	// ErrCodeInvalidDraft is a 400: a thread draft, or a reviewed approval, with
	// a missing or oversized field.
	ErrCodeInvalidDraft = "invalid_draft"
	// ErrCodeApprovalNotPending is a 409 from [AssistantService.Approve]: the
	// session no longer waits on that call.
	ErrCodeApprovalNotPending = "approval_not_pending"
	// ErrCodeMailboxCredentialsMissing is a 409: the SMTP/IMAP mailbox has no
	// stored credentials, usually because it was imported without them. Update
	// its credentials to connect it again.
	ErrCodeMailboxCredentialsMissing = "mailbox_credentials_missing"
	// ErrCodeDNSRecordLimit is a 409: the domain holds as many DNS records as it
	// can.
	ErrCodeDNSRecordLimit = "dns_record_limit"
	// ErrCodeDNSRootCNAME is a 409: a CNAME at the domain's root, where its mail
	// records are. Set the domain's forwarding address instead.
	ErrCodeDNSRootCNAME = "dns_root_cname"
	// ErrCodeStoreChangeRefused is a 422: a domain or DNS change was refused for
	// a reason the workspace cannot act on. Retrying does not help.
	ErrCodeStoreChangeRefused = "store_change_refused"
	// ErrCodeEmailSignInDisabled is a 403: the deployment does not offer email
	// sign-in ([AuthConfig.EmailSignIn]).
	ErrCodeEmailSignInDisabled = "email_sign_in_disabled"
	// ErrCodeNoAccount is a 404 from [AuthService.VerifyEmailSignIn]: the
	// address is proven but has no account. Send the same code again with Create
	// set to open one.
	ErrCodeNoAccount = "no_account"
	// ErrCodeAgentSignInLimit is a 429: too many emailed agent sign-ins. Use the
	// browser approval, or try later.
	ErrCodeAgentSignInLimit = "agent_sign_in_limit"
	// ErrCodeAgentCodeInvalid is a 400: the emailed code is wrong. Check it with
	// the person and try again.
	ErrCodeAgentCodeInvalid = "agent_code_invalid"
	// ErrCodeAgentScopesUnavailable is a 400: an emailed code cannot give any of
	// the scopes requested. Ask for them through the browser approval.
	ErrCodeAgentScopesUnavailable = "agent_scopes_unavailable"
	// ErrCodeAgentApprovalRequired is a 409: the address already has an account,
	// so its owner approves the sign-in in the browser.
	ErrCodeAgentApprovalRequired = "agent_approval_required"
	// ErrCodePasswordChangeExpired is a 400: the initial-password step expired.
	// Sign in again.
	ErrCodePasswordChangeExpired = "password_change_expired"
	// ErrCodeTwoFACodeUsed is a 400: the authenticator code was already used.
	// Wait for the next one.
	ErrCodeTwoFACodeUsed = "two_fa_code_used"
	// ErrCodeIdentityNotFound is a 404: the sign-in provider is not linked to
	// the account.
	ErrCodeIdentityNotFound = "identity_not_found"
	// ErrCodeWorkspaceSubscriptionActive is a 409: an account deletion while a
	// workspace it owns still has a subscription. Cancel it first.
	ErrCodeWorkspaceSubscriptionActive = "workspace_subscription_active"
	// ErrCodeAccountHasSharedWork is a 409: an account deletion while the
	// account still has mailboxes, contacts, campaigns, keys or other work in
	// workspaces it does not own.
	ErrCodeAccountHasSharedWork = "account_has_shared_work"
	// ErrCodeAppNotListable is a 400: a disabled or self-registered app cannot
	// be listed in the community directory.
	ErrCodeAppNotListable = "app_not_listable"
	// ErrCodeAppSuspended is a 409: the OAuth app is suspended.
	ErrCodeAppSuspended = "app_suspended"
	// ErrCodeDeveloperAccessBlocked is a 403: the workspace may not publish
	// apps.
	ErrCodeDeveloperAccessBlocked = "developer_access_blocked"
	// ErrCodeInvalidListing is a 400: a community listing field is not
	// acceptable. The message names it.
	ErrCodeInvalidListing = "invalid_listing"
	// ErrCodeListingHidden is a 409: the listing was hidden by an operator.
	ErrCodeListingHidden = "listing_hidden"
	// ErrCodeListingSlugTaken is a 409: another app uses the listing's address.
	ErrCodeListingSlugTaken = "listing_slug_taken"
	// ErrCodeInvalidLogo is a 400: an app logo that is not a usable image.
	ErrCodeInvalidLogo = "invalid_logo"
	// ErrCodeInvalidWebsite is a 400: an app website that is not a usable
	// address.
	ErrCodeInvalidWebsite = "invalid_website"
	// ErrCodeInvalidAttachment is a 400: a campaign attachment that cannot be
	// accepted.
	ErrCodeInvalidAttachment = "invalid_attachment"
	// ErrCodeInvalidSocialStep is a 400: a social step whose action or settings
	// are not valid.
	ErrCodeInvalidSocialStep = "invalid_social_step"
	// ErrCodeSocialStepIncomplete is a 400: a campaign start found a social step
	// that is not finished.
	ErrCodeSocialStepIncomplete = "social_step_incomplete"
	// ErrCodeApolloEnrichTooMany is a 400: an Apollo enrichment over too many
	// contacts at once.
	ErrCodeApolloEnrichTooMany = "apollo_enrich_too_many"
	// ErrCodeApolloKeyForbidden is a 422: the Apollo API key may not do this. It
	// usually has to be a master key.
	ErrCodeApolloKeyForbidden = "apollo_key_forbidden"
	// ErrCodeApolloKeyMissing is a 422: the Apollo connection has no API key.
	ErrCodeApolloKeyMissing = "apollo_key_missing"
	// ErrCodeApolloKeyRejected is a 422: Apollo did not accept the API key.
	ErrCodeApolloKeyRejected = "apollo_key_rejected"
	// ErrCodeApolloRateLimited is a 429: Apollo is limiting requests. Retry
	// later.
	ErrCodeApolloRateLimited = "apollo_rate_limited"
	// ErrCodeClayWebhookMissing is a 400: the Clay connection has no table
	// webhook, which it needs before events can be sent to it.
	ErrCodeClayWebhookMissing = "clay_webhook_missing"
	// ErrCodeClayWebhookURL is a 400: the Clay webhook address is not one Clay
	// issues.
	ErrCodeClayWebhookURL = "clay_webhook_url"
	// ErrCodeLeadPersonExists is a 409: the lead already has that person.
	ErrCodeLeadPersonExists = "lead_person_exists"
	// ErrCodeLeadPersonNoDomain is a 400: the lead has no website domain to work
	// an address out from.
	ErrCodeLeadPersonNoDomain = "lead_person_no_domain"
	// ErrCodeLeadProviderKey is a 400: the lead finder's map provider did not
	// accept its key.
	ErrCodeLeadProviderKey = "lead_provider_key"
	// ErrCodeLeadProviderNotConnected is a 400: the lead finder's map provider
	// is not connected.
	ErrCodeLeadProviderNotConnected = "lead_provider_not_connected"
	// ErrCodeLeadProviderQuota is a 429: the map provider's quota is used up.
	ErrCodeLeadProviderQuota = "lead_provider_quota"
	// ErrCodeLeadProviderUnavailable is a 503: the map provider did not answer.
	ErrCodeLeadProviderUnavailable = "lead_provider_unavailable"
	// ErrCodeLeadSearchArea is a 400: the search area is missing or too large.
	ErrCodeLeadSearchArea = "lead_search_area"
	// ErrCodeLeadSearchEmpty is a 400: the search names nothing to look for.
	ErrCodeLeadSearchEmpty = "lead_search_empty"
	// ErrCodeSignedInAsOther is a 409: a mailbox sign-in was finished with a
	// different account than the mailbox's own.
	ErrCodeSignedInAsOther = "signed_in_as_other"
	// ErrCodeGooglePersonalAppPassword is a 400: a personal Gmail address
	// connects with an app password over IMAP and SMTP, not with Google sign-in.
	ErrCodeGooglePersonalAppPassword = "google_personal_app_password"
	// ErrCodeDuplicateRow is reported on a bulk row that repeats an earlier one.
	ErrCodeDuplicateRow = "duplicate_row"
	// ErrCodeCloudLinkUpgradeRequired is a 409: the Warmbly Cloud named does not
	// link one workspace at a time yet, so it has to be upgraded first.
	ErrCodeCloudLinkUpgradeRequired = "cloud_link_upgrade_required"
	// ErrCodeCloudLinkWorkspaceRequired is a 409: the link covers the whole
	// instance and has to be made again for one workspace.
	ErrCodeCloudLinkWorkspaceRequired = "cloud_link_workspace_required"
	// ErrCodePoolLinkWorkspaceRequired is a 409: the link covers the whole
	// instance, and the change needs one made for a single workspace. See
	// [PoolLinkStartParams.RemoteOrganizationID].
	ErrCodePoolLinkWorkspaceRequired = "pool_link_workspace_required"
	// ErrCodeSSOLinkExpired is a 400: the pending token from a link_required
	// single sign-on attempt is unknown, expired, used, or had three wrong
	// passwords. Start the provider sign-in again.
	ErrCodeSSOLinkExpired = "sso_link_expired"
	// ErrCodePasskeyUserVerificationRequired is a 400: a passkey sign-in came
	// from an authenticator that did not verify the user with a PIN or
	// biometric.
	ErrCodePasskeyUserVerificationRequired = "passkey_user_verification_required"
	// ErrCodeTwoFAInvalidCode is a 400: the authenticator or recovery code did
	// not match. The login challenge allows five attempts per pending session.
	ErrCodeTwoFAInvalidCode = "two_fa_invalid_code"
	// ErrCodeReauthLimited is a 400: too many failed confirmations within the
	// hour. A fresh sign-in counts as a confirmation for five minutes.
	ErrCodeReauthLimited = "reauth_limited"
	// ErrCodeReauthNoFactor is a 400: the account has neither a password nor
	// two-factor authentication, so there is nothing to confirm with.
	ErrCodeReauthNoFactor = "reauth_no_factor"
	// ErrCodeReauthIdentityMismatch is a 400: the Google, Apple or SSO account
	// verified during a confirmation is not the one linked to this account.
	ErrCodeReauthIdentityMismatch = "reauth_identity_mismatch"
	// ErrCodeReauthExpired is a 400: a confirmation's code or nonce expired or
	// was already used. Start the confirmation again.
	ErrCodeReauthExpired = "reauth_expired"
	// ErrCodeAppAttestFailed is a 400: the native app's App Attest proof (used
	// in place of the captcha) did not verify. Fetch a fresh challenge and prove
	// again.
	ErrCodeAppAttestFailed = "app_attest_failed"
	// ErrCodeAppAttestKeyUnknown is a 400: the App Attest key id was never
	// registered on this server. Register the key again, then retry.
	ErrCodeAppAttestKeyUnknown = "app_attest_key_unknown"
	// ErrCodeAppAttestUnavailable is a 404: the App Attest routes on an instance
	// that has App Attest turned off.
	ErrCodeAppAttestUnavailable = "app_attest_unavailable"
	// ErrCodePoolLinkMailboxConflict is a 409: enrollment into Warmbly Cloud
	// found the address already connected there without an association for this
	// local mailbox. Do not delete or re-enroll; contact support.
	ErrCodePoolLinkMailboxConflict = "pool_link_mailbox_conflict"
	// ErrCodePasswordChangedSignInAgain is a 409: the new password was stored
	// but the calling device could not be given a new session. Every earlier
	// token is invalid; sign in again.
	ErrCodePasswordChangedSignInAgain = "password_changed_sign_in_again"
	// ErrCodeInvalidSlug is a 400: a workspace slug that is not 2 to 80
	// lowercase letters, numbers or dashes starting and ending with a letter or
	// number.
	ErrCodeInvalidSlug = "invalid_slug"
	// ErrCodeInvalidSyncFolder is a 400: a mailbox sync folder selection the
	// sync cannot honor: a folder it always follows, an empty, over-long or
	// control-character name, more than 50 names, or a mailbox that is not IMAP.
	// The message names the entry refused.
	ErrCodeInvalidSyncFolder = "invalid_sync_folder"
	// ErrCodeInvalidMailHost is a 400: a contact filter mail_hosts entry that is
	// not a documented provider value.
	ErrCodeInvalidMailHost = "invalid_mail_host"
	// ErrCodeInvalidMessageID is a 400: an in_reply_to entry that is not one
	// Message-ID.
	ErrCodeInvalidMessageID = "invalid_message_id"
	// ErrCodeOAuthTokenNotAllowed is a 403: an OAuth access token called a route
	// that manages credentials (API keys and OAuth applications). Use an API key
	// or the dashboard.
	ErrCodeOAuthTokenNotAllowed = "oauth_token_not_allowed"
	// ErrCodeOrganizationCloudConnected is a 409: a workspace or account
	// deletion while the workspace, or one the account owns, is still connected
	// to Warmbly Cloud. Disconnect it first.
	ErrCodeOrganizationCloudConnected = "organization_cloud_connected"
	// ErrCodeMailboxGmailOauthDisabled is a 403: new Gmail mailboxes connect
	// with an app password on this deployment, not with Google sign-in.
	ErrCodeMailboxGmailOauthDisabled = "mailbox_gmail_oauth_disabled"
	// ErrCodeMailboxOAuthReturnOrigin is a 400: a mailbox OAuth connect named a
	// dashboard origin this deployment does not allow. Add the exact origin to
	// CORS_ALLOW_ORIGINS.
	ErrCodeMailboxOAuthReturnOrigin = "mailbox_oauth_return_origin"
	// ErrCodeMailboxReauthDelegated is a 409: a re-authorization of a mailbox
	// connected through an admin grant, which has no sign-in of its own.
	ErrCodeMailboxReauthDelegated = "mailbox_reauth_delegated"
	// ErrCodeMailboxValidationTimeout is a 400: the mailbox worker did not
	// report back in time, so the mail server was not tested and nothing was
	// saved. Retry.
	ErrCodeMailboxValidationTimeout = "mailbox_validation_timeout"
	// ErrCodeMailboxSendAsUnsupported is a 400: a send-as refresh or change on a
	// mailbox whose provider exposes no send-as list (only Gmail and Google
	// Workspace do).
	ErrCodeMailboxSendAsUnsupported = "mailbox_send_as_unsupported"
	// ErrCodeMailboxSendAsUnknown is a 400: a send_as_email the provider has not
	// verified for the mailbox.
	ErrCodeMailboxSendAsUnknown = "mailbox_send_as_unknown"
	// ErrCodeMailboxIdentityUnavailable is a 503: the worker holding the mailbox
	// could not be reached, so its sending addresses were not refreshed. Retry.
	ErrCodeMailboxIdentityUnavailable = "mailbox_identity_unavailable"
	// ErrCodeMailboxSignatureTooLarge is a 400: the provider signature is larger
	// than Warmbly stores.
	ErrCodeMailboxSignatureTooLarge = "mailbox_signature_too_large"
	// ErrCodeMailboxIsSeed is a 409: warmup was started or resumed on a
	// placement seed inbox.
	ErrCodeMailboxIsSeed = "mailbox_is_seed"
	// ErrCodePoolLinkRedirectNotFound is a 404: Warmbly Cloud serves no redirect
	// for the domain for the calling instance.
	ErrCodePoolLinkRedirectNotFound = "pool_link_redirect_not_found"
	// ErrCodeMailboxVendorDomainNotFound is a 404: a vendor forwarding or
	// tracking change on a domain none of the workspace's vendor accounts holds.
	ErrCodeMailboxVendorDomainNotFound = "mailbox_vendor_domain_not_found"
	// ErrCodeTrackingDomainTaken is a 409: another workspace on this instance
	// already uses the tracking domain. Choose a host on a domain the workspace
	// sends from.
	ErrCodeTrackingDomainTaken = "tracking_domain_taken"
	// ErrCodePlacementBatchEmpty is a 400: a placement batch resolved to no
	// sending mailbox.
	ErrCodePlacementBatchEmpty = "placement_batch_empty"
	// ErrCodePlacementBatchTooLarge is a 400: a placement batch would hold more
	// mailboxes than the instance allows.
	ErrCodePlacementBatchTooLarge = "placement_batch_too_large"
	// ErrCodePlacementBatchNotRunning is a 409: a cancel on a placement batch
	// that has already finished.
	ErrCodePlacementBatchNotRunning = "placement_batch_not_running"
	// ErrCodePlacementNotRunning is a 409: a cancel on a placement test that has
	// already finished.
	ErrCodePlacementNotRunning = "placement_not_running"
	// ErrCodePlacementInvalidSeeds is a 400: seed_ids names a mailbox that is
	// not a connected, running seed inbox of the workspace.
	ErrCodePlacementInvalidSeeds = "placement_invalid_seeds"
	// ErrCodePlacementInvalidTracking is a 400: tracking is on or compare for a
	// plain-text campaign.
	ErrCodePlacementInvalidTracking = "placement_invalid_tracking"
	// ErrCodePlacementNoSeeds is a 409: the panel has no usable seed inbox.
	ErrCodePlacementNoSeeds = "placement_no_seeds"
	// ErrCodePlacementPanelUnavailable is a 409: panel is cloud on an instance
	// that is not linked to Warmbly Cloud.
	ErrCodePlacementPanelUnavailable = "placement_panel_unavailable"
	// ErrCodePlacementSeedLimit is a 409: the workspace already has 50 seed
	// inboxes.
	ErrCodePlacementSeedLimit = "placement_seed_limit"
	// ErrCodePlacementSeedUnavailable is a 409: the mailbox cannot be marked as
	// a seed inbox right now.
	ErrCodePlacementSeedUnavailable = "placement_seed_unavailable"
	// ErrCodePlacementSenderBusy is a 409: the sending mailbox still has copies
	// of another test waiting to be sent.
	ErrCodePlacementSenderBusy = "placement_sender_busy"
	// ErrCodePlacementSenderUnavailable is a 409: the sending mailbox is not
	// connected and active, or is itself a seed inbox.
	ErrCodePlacementSenderUnavailable = "placement_sender_unavailable"
	// ErrCodeCRMNotConnected is a 409: a provider-mode call while the workspace
	// runs on Warmbly's own CRM. Connect HubSpot or Pipedrive and choose it with
	// CRM.UpdateSettings first. Some calls answer it as a 404 once the mode was
	// switched off.
	ErrCodeCRMNotConnected = "crm_not_connected"
	// ErrCodeCRMManagedExternally is a 409: an edit to something the connected
	// CRM owns, such as its pipelines or task types.
	ErrCodeCRMManagedExternally = "crm_managed_externally"
	// ErrCodeCRMReauthRequired is a 409: the provider connection was revoked or
	// lacks a permission. Reconnect it under Integrations.
	ErrCodeCRMReauthRequired = "crm_reauth_required"
	// ErrCodeCRMContactMissing is a 404: the provider does not have the contact
	// yet. CRM.LinkContactRecord finds or creates it.
	ErrCodeCRMContactMissing = "crm_contact_missing"
	// ErrCodeCRMRecordMissing is a 404: the record was deleted in the provider.
	ErrCodeCRMRecordMissing = "crm_record_missing"
	// ErrCodeCRMOptedOut is a 409: the contact unsubscribed in the provider.
	ErrCodeCRMOptedOut = "crm_opted_out"
	// ErrCodeCRMOwnerUnmapped is a 400: an owner id the provider does not know.
	ErrCodeCRMOwnerUnmapped = "crm_owner_unmapped"
	// ErrCodeCRMStageUnknown is a 400 or 409: a pipeline or stage the provider
	// does not have.
	ErrCodeCRMStageUnknown = "crm_stage_unknown"
	// ErrCodeCRMProviderRejected is a 422: the provider refused the change. The
	// message carries its reason.
	ErrCodeCRMProviderRejected = "crm_provider_rejected"
	// ErrCodeCRMUnavailable is a 503: the provider did not answer. Retry
	// shortly.
	ErrCodeCRMUnavailable = "crm_unavailable"
	// ErrCodeCRMSyncRunning is a 429: a sync was requested while one has just
	// started.
	ErrCodeCRMSyncRunning = "crm_sync_running"
	// ErrCodeSalesforceReconnectRequired is a 409: the Salesforce connection's
	// access expired or was revoked. Reconnect it.
	ErrCodeSalesforceReconnectRequired = "salesforce_reconnect_required"
	// ErrCodeSalesforceRateLimited is a 429: the Salesforce org has used its
	// daily API requests.
	ErrCodeSalesforceRateLimited = "salesforce_rate_limited"
	// ErrCodeSalesforceError is a 400: Salesforce refused the call. The message
	// carries its reason.
	ErrCodeSalesforceError = "salesforce_error"
	// ErrCodeSalesforceUnreachable is a 400: Salesforce did not answer. Retry
	// shortly.
	ErrCodeSalesforceUnreachable = "salesforce_unreachable"
	// ErrCodeSalesforceSyncOff is a 400: Salesforce.SyncNow while the
	// connection's sync is switched off.
	ErrCodeSalesforceSyncOff = "salesforce_sync_off"
	// ErrCodeInvalidSalesforceSettings is a 400: Salesforce sync settings the
	// sync cannot run. The message names the field.
	ErrCodeInvalidSalesforceSettings = "invalid_salesforce_settings"
	// ErrCodeInvalidSalesforceDomain is a 400: an OAuth start whose Salesforce
	// My Domain is not a usable login host.
	ErrCodeInvalidSalesforceDomain = "invalid_salesforce_domain"
	// ErrCodeImportRunning is a 409: a run of a Salesforce import source that is
	// already running.
	ErrCodeImportRunning = "import_running"
	// ErrCodeActionProviderMismatch is a 400: an event subscription or
	// automation step whose action belongs to another provider than the
	// connection it runs on.
	ErrCodeActionProviderMismatch = "action_provider_mismatch"
	// ErrCodeAINotConfigured is a 503: the deployment has no AI provider set up.
	// Not transient; retrying will not help.
	ErrCodeAINotConfigured = "ai_not_configured"
	// ErrCodeSessionEnded is a 401: the session behind the token was signed out,
	// revoked, or ended by a password change. Refreshing will not help; sign in
	// again.
	ErrCodeSessionEnded = "session_ended"
	// ErrCodeAttemptCheckUnavailable is a 503 with Retry-After: the attempt
	// budget of a password, code or sign-in check could not be read, so nothing
	// was compared and the attempt was not counted. Retry after
	// [Error.RetryAfter]. A CLI or Warmbly Cloud pairing-code lookup answers the
	// same code when its lookup budget cannot be read.
	ErrCodeAttemptCheckUnavailable = "attempt_check_unavailable"
	// ErrCodeCodeLookupLimited is a 429 with Retry-After: 60: too many
	// pairing-code lookups, approvals or denials for the signed-in member.
	ErrCodeCodeLookupLimited = "code_lookup_limited"
	// ErrCodeResetLinkInvalid is a 401: the reset link or reset session from
	// [AuthService.ResetPasswordSession] or the confirm step expired, was
	// already used, or was issued before the password last changed. Request a
	// new link.
	ErrCodeResetLinkInvalid = "reset_link_invalid"
	// ErrCodeCredentialRevokeUnsupported is a 400: revoke_api_credentials was
	// sent to a server that cannot honor it. The password was not changed; send
	// the request again without it.
	ErrCodeCredentialRevokeUnsupported = "api_credentials_revoke_unsupported"
	// ErrCodeSessionsNotEnded is a 503 with Retry-After: the other sessions
	// could not be signed out, so the password was not changed. Retry.
	ErrCodeSessionsNotEnded = "sessions_not_ended"
	// ErrCodeAccountSuspended is a 403: the account is suspended and cannot sign
	// in.
	ErrCodeAccountSuspended = "account_suspended"
	// ErrCodeAccountSendingSuspended is a 403: the account may not send mail; a
	// manual send is refused and nothing else is affected.
	ErrCodeAccountSendingSuspended = "account_sending_suspended"
	// ErrCodeAccountWorkspaceCreateSuspended is a 403: the account may not
	// create workspaces. It can still join one it is invited to.
	ErrCodeAccountWorkspaceCreateSuspended = "account_workspace_create_suspended"
	// ErrCodeWorkspaceSendingSuspended is a 403: sending is paused for the whole
	// workspace while it is under review.
	ErrCodeWorkspaceSendingSuspended = "workspace_sending_suspended"
	// ErrCodeInvalidTLSPin is a 400: a tls_pin that is not a SHA-256 fingerprint
	// (64 hexadecimal characters), or a certificate confirmation missing the
	// fingerprint of a server the mailbox trusts on its own certificate.
	ErrCodeInvalidTLSPin = "invalid_tls_pin"
	// ErrCodeMailboxCertificateNotPinned is a 400: a certificate confirmation on
	// a mailbox whose servers are both verified by a certificate authority, so
	// there is nothing to confirm.
	ErrCodeMailboxCertificateNotPinned = "mailbox_certificate_not_pinned"
	// ErrCodeInvitationExpired is a 400: accepting an invitation older than 48
	// hours. It stays on the team page, where it can be sent again.
	ErrCodeInvitationExpired = "invitation_expired"
	// ErrCodeInvitationUsedOrExpired is a 400: the invitation was accepted or
	// expired while the request was in flight.
	ErrCodeInvitationUsedOrExpired = "invitation_used_or_expired"
	// ErrCodeInvitationRolesRemoved is a 400: every role on the invitation was
	// deleted after it was sent. Ask for a new one.
	ErrCodeInvitationRolesRemoved = "invitation_roles_removed"
	// ErrCodeCLIAuthRequest is a 400: a CLI poll without a device_code.
	ErrCodeCLIAuthRequest = "cli_auth_request"
	// ErrCodeCLIAuthCodeNotFound is a 404: the code is unknown or has expired.
	ErrCodeCLIAuthCodeNotFound = "cli_auth_code_not_found"
	// ErrCodeCLIAuthCodeUsed is a 409: the code has already been used.
	ErrCodeCLIAuthCodeUsed = "cli_auth_code_used"
	// ErrCodeCLIAuthForbidden is a 403: approving a CLI sign-in needs the
	// manage-API-keys permission in the workspace, because it mints a key.
	ErrCodeCLIAuthForbidden = "cli_auth_forbidden"
	// ErrCodeCloudLinkConnected is a 409: the workspace is already connected to
	// Warmbly Cloud.
	ErrCodeCloudLinkConnected = "cloud_link_connected"
	// ErrCodeCloudLinkNotConnected is a 409: there is no connection to change or
	// disconnect.
	ErrCodeCloudLinkNotConnected = "cloud_link_not_connected"
	// ErrCodeCloudLinkNoKey is a 409: the instance has no
	// CREDENTIALS_ENCRYPTION_KEY, so it cannot store the Cloud token.
	ErrCodeCloudLinkNoKey = "cloud_link_no_key"
	// ErrCodeCloudLinkURL is a 400: the Cloud URL does not start with https://.
	ErrCodeCloudLinkURL = "cloud_link_url"
	// ErrCodeCloudLinkNoPending is a 404: no connection is in progress for the
	// workspace. Start it again.
	ErrCodeCloudLinkNoPending = "cloud_link_no_pending"
	// ErrCodeCloudLinkCodeExpired is a 404: the connection code expired before
	// it was approved in Warmbly Cloud.
	ErrCodeCloudLinkCodeExpired = "cloud_link_code_expired"
	// ErrCodeCloudLinkMailboxInactive is a 422: only active mailboxes can be
	// enrolled in Warmbly Cloud warmup.
	ErrCodeCloudLinkMailboxInactive = "cloud_link_mailbox_inactive"
	// ErrCodeCloudLinkOAuthMailbox is a 422: a Google or Microsoft mailbox
	// connected with the instance's own OAuth app cannot be warmed by Cloud,
	// because its refresh grant is bound to that app.
	ErrCodeCloudLinkOAuthMailbox = "cloud_link_oauth_mailbox"
	// ErrCodeCloudLinkLifecycle is a 400: a pause or resume request named an
	// action other than pause or resume.
	ErrCodeCloudLinkLifecycle = "cloud_link_lifecycle"
	// ErrCodeCloudLinkDisconnecting is a 409: the workspace is disconnecting
	// from Warmbly Cloud. Retry once it has finished.
	ErrCodeCloudLinkDisconnecting = "cloud_link_disconnecting"
	// ErrCodeCloudLinkUnreachable is a 503: Warmbly Cloud could not be reached.
	ErrCodeCloudLinkUnreachable = "cloud_link_unreachable"
	// ErrCodeCloudLinkBadResponse is a 503: Warmbly Cloud answered without the
	// mailbox's warmup settings.
	ErrCodeCloudLinkBadResponse = "cloud_link_bad_response"
	// ErrCodeCloudLinkSMTPAssociationProtocol is a 409: Cloud does not advertise
	// smtp_association_protocol 1. Nothing was changed.
	ErrCodeCloudLinkSMTPAssociationProtocol = "cloud_link_smtp_association_protocol"
	// ErrCodeCloudLinkSMTPAssociation is a 409: the selected existing Cloud
	// SMTP/IMAP mailbox could not be associated. Do not delete it or replace
	// passwords to repair the association.
	ErrCodeCloudLinkSMTPAssociation = "cloud_link_smtp_association"
	// ErrCodeCloudWarmupValueUnsupported is a 422: Warmbly Cloud does not take 0
	// from an instance for the starting volume, maximum, daily increase or reply
	// rate.
	ErrCodeCloudWarmupValueUnsupported = "cloud_warmup_value_unsupported"
	// ErrCodeCloudWarmupManaged is a 409: participation, the shared daily and
	// recipient limits, and stopping warmup are changed with the mailbox's
	// Warmbly Cloud controls, not on the mailbox.
	ErrCodeCloudWarmupManaged = "cloud_warmup_managed"
	// ErrCodePoolLinkRequest is a 400: the connection request is missing the
	// instance name.
	ErrCodePoolLinkRequest = "pool_link_request"
	// ErrCodePoolLinkCredential is a 400: enrolling a mailbox needs a credential
	// that matches its provider.
	ErrCodePoolLinkCredential = "pool_link_credential"
	// ErrCodePoolLinkCodeNotFound is a 404: the connection code is unknown or
	// has expired.
	ErrCodePoolLinkCodeNotFound = "pool_link_code_not_found"
	// ErrCodePoolLinkCodeUsed is a 409: the connection code was already used.
	ErrCodePoolLinkCodeUsed = "pool_link_code_used"
	// ErrCodePoolLinkDenied is a 403: the connection was declined in Cloud.
	ErrCodePoolLinkDenied = "pool_link_denied"
	// ErrCodePoolLinkRevoked is a 401: the instance's link was revoked.
	// Reconnect from the instance's settings.
	ErrCodePoolLinkRevoked = "pool_link_revoked"
	// ErrCodePoolLinkInstanceNotFound is a 404: the linked instance no longer
	// exists in Cloud.
	ErrCodePoolLinkInstanceNotFound = "pool_link_instance_not_found"
	// ErrCodePoolLinkMailboxNotFound is a 404: the mailbox is not enrolled.
	ErrCodePoolLinkMailboxNotFound = "pool_link_mailbox_not_found"
	// ErrCodePoolLinkAlreadyAdopted is a 409: the mailbox is already linked to
	// an instance.
	ErrCodePoolLinkAlreadyAdopted = "pool_link_already_adopted"
	// ErrCodePoolLinkNotAdoptable is a 422: the Cloud mailbox cannot be linked
	// (inactive, an unsupported provider, or a Microsoft whole-organization
	// grant).
	ErrCodePoolLinkNotAdoptable = "pool_link_not_adoptable"
	// ErrCodePoolLinkNotManaged is a 403: the credential is held by the
	// instance, not by Cloud, so Cloud cannot act on it.
	ErrCodePoolLinkNotManaged = "pool_link_not_managed"
	// ErrCodePoolLinkMailboxBlocked is a 403: Cloud blocked the mailbox for
	// hurting the pool; sending from it is suspended until reviewed.
	ErrCodePoolLinkMailboxBlocked = "pool_link_mailbox_blocked"
	// ErrCodePoolLinkMailboxInactive is a 403: the mailbox is not active in
	// Cloud. Reconnect it to keep sending.
	ErrCodePoolLinkMailboxInactive = "pool_link_mailbox_inactive"
	// ErrCodePoolLinkWarmupUnavailable is a 403: warmup is not available on the
	// Cloud workspace.
	ErrCodePoolLinkWarmupUnavailable = "pool_link_warmup_unavailable"
	// ErrCodePoolLinkOAuthPending is a 409: a mailbox sign-in started through
	// Cloud has not completed yet. Poll again.
	ErrCodePoolLinkOAuthPending = "pool_link_oauth_pending"
	// ErrCodePoolLinkOAuthSession is a 404: the mailbox sign-in session is
	// unknown or has expired.
	ErrCodePoolLinkOAuthSession = "pool_link_oauth_session"
)
